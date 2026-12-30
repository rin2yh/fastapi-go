//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p60"
	"unsafe"
)

func Fn414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn408(m, a+53, l0, l1, l2)
	return b
}
func Fn4232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fJ, b, a2, fK, a3, a4, bR, a5, bS, a6, bT, a7, bU, fL, fM, bV int32
	var fN, bW, fO, bX, ae, fP, a8, fQ, a9, fR, aw, bY, ba, bb, bZ, bc int32
	var b0, bd, b1, fS, b2, fT, b3, af, fU, b4, b5, fV, fW, fX, J, ax int32
	var be, d, b6, ay, fY, bf, K, fZ, b7, bg, b8, bh, b9, f0, X, v int32
	var w, f1, ca, f2, cb, f3, f4, k, cc, f5, f6, l, cd, ce, cf, cg int32
	var ch, ci, cj, f7, f8, f9, ga, c, ck, cl, cm, cn, bi, co, cp, cq int32
	var cr, cs, ct, gb, cu, gc, cv, gd, cw, cx, cy, cz, cA, bj, cB, ge int32
	var az, L, C, gf, cC, gg, gh, gi, gj, gk, bk, cD, bl, cE, gl, cF int32
	var bm, cG, gm, gn, bn, bo, ag, gp, gq, gr, bp, q, gs, x, aA, cH int32
	var aB, cI, bq, cJ, gt, gu, gv, gw, gx, gy, gz, br, gA, gB, cK, cL int32
	var cM, cN, gC, gD, cO, gE, bs, cP, gF, gG, bt, gH, D, cQ, bu, cR int32
	var cS, bv, cT, gI, bw, gJ, ah, cU, cV, gK, gL, gM, cW, bx, cX, ai int32
	var h, by, cY, cZ, gN, gO, gP, gQ, c0, c1, c2, N, c3, gR, c4, gS int32
	var c5, gT, gU, n, aj, bz, r, c6, c7, gV, bA, gW, ak, c8, c9, gX int32
	var gY, gZ, da, bB, al, i, bC, db, dc, g0, g1, g2, g3, dd, de, df int32
	var O, dg, g4, dh, g5, di, g6, g7, o, am, bD, t, dj, E, dk, dl int32
	var dm, dn, do, bE, g8, bF, P, g9, dp, bG, dq, bH, dr, ha, Y, y int32
	var z, hb, ds, hc, dt, hd, he, j, du, hf, dv, hg, dw, hh, hi, Q int32
	var hj, hk, an, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, A, hl, dO, hm, dP, hn, ho, R, dQ, dR, dS, dT int32
	var dU, hp, F, dV, hq, hr, u, dW, dX, dY, dZ, d0, d1, hs, d2, ht int32
	var d3, hu, hv, S, bI, hw, d4, hx, d5, hy, hz, T, hA, d6, d7, d8 int32
	var d9, Z, ea, eb, aa, aC, ec, ed, ee, ef, eg, aD, eh, ei, aE, ej int32
	var ek, el, aF, em, en, eo, U, hB, hC, hD, ep, hE, eq, er, es, aG int32
	var bJ, hF, hG, hH, et, eu, hI, hJ, s, aH, ev, ew, ex, ey, ez, eA int32
	var hK, hL, ao, eB, bK, eC, eD, eE, eF, eG, eH, eI, ab, aI, aJ, hM int32
	var hN, aK, eJ, eK, eL, eM, eN, eO, bL, V, eP, aL, eQ, eR, eS, eT int32
	var eU, eV, G, bM, eW, eX, bN, hO, hP, eY, eZ, e0, hQ, ac, e1, hR int32
	var e2, e3, B, e4, aM, e5, e6, e7, e8, e9, fa, fb, e, f, g, fc int32
	var ap, aq, ar, as, fd, fe, W, ad, at, aN, ff, fg, aO, fh, fi, aP int32
	var fj, fk, aQ, fl, fm, fn, hS, bO, aR, bP, aS, fo, H, p, I, fp int32
	var fq, aT, fr, fs, aU, ft, fu, aV, fv, fw, aW, fx, fy, bQ, aX, hT int32
	var hU, hV, aY, fz, fA, aZ, fB, fC, a0, fD, fE, a1, fF, fG, fH, au int32
	var av int32
	var fI, hW, hX int64
	_, _, _, _ = fU, fX, hN, hV
	fJ = m.G0
	b = fJ - 144
	m.G0 = b
	fI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fI
	a2 = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fK
	hW = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hX
	if l3 == 0 {
		goto Z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto n
	}
	if a3 == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 3128
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 21592
	fU = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aX
	}
	b4 = af + 4913
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	if l2 < 3 {
		goto aZ
	}
	b5 = 4
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	fV = m.G15
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, af+102398, b)
	a = m.M
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aZ == 0 {
		goto o
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fB {
		goto o
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fC
	if fC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 == 0 {
		goto p
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fD {
		goto p
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fE
	if fE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fF {
		goto q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fG
	if fG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	fH = m.G1
	Fn4131(m, fH+3065, 361, fH+1148)
	a = m.M
	au = 0
	av = b
i:
	m.G0 = av + 144
	return au
n:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aY == 0 {
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fz {
		goto h
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fA
	if fA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto h
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 3128
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 21592
	hT = m.G15
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, aX+102398, b+32)
	a = m.M
	goto n
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bf = fY
a1:
	K = *(*int32)(unsafe.Add(a, uint32(bf)))
	if K == 0 {
		goto a2
	}
	fZ = m.G5
	if K != fZ {
		goto a3
	}
a2:
	b7 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if b7 != 0 {
		bf = b7
		goto a1
	}
	bg = 0
	X = bg
	v = bg
	w = bg
a4:
	f1 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[3])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cb == 0 {
		goto a5
	}
	f3 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, d, ca)
	a = m.M
	k = f3
a6:
	if k != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
j:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	ge = m.G31
	az = 363
	if cB == bj {
		B = az
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ge)))
	if L == C {
		goto s
	}
	gf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gf)+84))
	if cC&67108864 == 0 {
		goto a8
	}
	gg = Fn4172(m, L, C)
	a = m.M
	bn = gg
ae:
	if bn == 0 {
		B = az
		goto b
	}
s:
	bo = m.G1
	Fn4131(m, bo+3065, 363, bo+1148)
	a = m.M
	Fn4174(m, ay, b+132, b+136, b+140)
	a = m.M
	ag = m.Env.PyObject_Repr(m, be)
	a = m.M
	if ag != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
t:
	B = 365
b:
	e4 = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = X
	if aM == 0 {
		goto u
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e5 {
		goto u
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e6
	if e6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if v == 0 {
		goto v
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	e9 = 0
	if w == e9 {
		goto w
	}
	fa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fa {
		goto w
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fb
	if fb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	e = 0
	f = e9
	g = B
a:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fc == 0 {
		W = e
		ad = f
		at = g
		goto k
	}
	ap = fc
	aq = e
	ar = f
	as = g
af:
	fd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fd {
		W = aq
		ad = ar
		at = as
		goto k
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fe
	if fe != 0 {
		W = aq
		ad = ar
		at = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	W = aq
	ad = ar
	at = as
k:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN == 0 {
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ff {
		goto x
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fg
	if fg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aO == 0 {
		goto y
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aP == 0 {
		goto z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fj {
		goto z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fk
	if fk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aQ == 0 {
		goto A
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fl {
		goto A
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fm
	if fm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	fn = m.G1
	Fn4131(m, fn+3065, at, fn+1148)
	a = m.M
	if W != 0 {
		goto ba
	}
	H = 0
	p = b
	I = ad
l:
	if I == 0 {
		goto B
	}
	fp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fp {
		goto B
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fq
	if fq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if aT == 0 {
		goto C
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fr {
		goto C
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fs
	if fs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if aU == 0 {
		goto D
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ft {
		goto D
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fu
	if fu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
D:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if aV == 0 {
		goto E
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fv {
		goto E
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fw
	if fw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if aW == 0 {
		au = H
		av = p
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fx {
		au = H
		av = p
		goto i
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fy
	if fy != 0 {
		au = H
		av = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	au = H
	av = p
	goto i
Z:
	switch l2 + -3 {
	case 0:
		ba = 0
		goto ag
	case 1:
		goto bb
	default:
		goto aW
	}
aa:
	fL = m.G1
	fM = Fn4171(m, l3, l1+l2<<2, b+64, b+96, l2, a3, fL+3128)
	a = m.M
	if fM < 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bV != 0 {
		ae = bV
		goto bc
	}
	fN = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < bW {
		goto bd
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = bW + 1
bd:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	ae = bX
bc:
	if 2 < uint32(l2) {
		J = ae
		goto f
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fP != 0 {
		goto be
	}
	bQ = l2
	goto r
ab:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bU {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bU + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	goto aa
ac:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bT {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bT + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	goto ab
ad:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bS {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bS + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	goto ac
aV:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bR {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bR + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	goto ad
be:
	a8 = l2 + 1
	if a8 == 3 {
		J = ae
		goto f
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b+96+a8<<2)))
	if fQ == 0 {
		bQ = a8
		goto r
	}
	a9 = l2 + 2
	if a9 == 3 {
		J = ae
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b+96+a9<<2)))
	if fR == 0 {
		bQ = a9
		goto r
	}
	J = ae
	goto f
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bZ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bZ + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b0 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b1 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	if ba != 0 {
		J = ba
		goto f
	}
	fS = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < b2 {
		goto bm
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = b2 + 1
bm:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b3
	J = b3
	goto f
bb:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bY + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	ba = aw
	goto ag
aX:
	b4 = af + 5666
	goto aY
aZ:
	b5 = 3
	goto a0
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b8 + 1
bo:
	bh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b9 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b9 + 1
bp:
	f0 = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	X = K
	v = bh
	w = f0
	goto a4
a5:
	f4 = m.Env.PyObject_GetAttr(m, d, ca)
	a = m.M
	k = f4
	goto a6
ah:
	if 1073741823 < bP {
		H = aR
		p = b
		I = aS
		goto l
	}
	fo = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fo
	if fo != 0 {
		H = aR
		p = b
		I = aS
		goto l
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	H = aR
	p = b
	I = aS
	goto l
g:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ai:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	hO = m.G31
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	eY = Fn4124(m, hP, b+68, -2147483647, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		ac = eY
		goto bq
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
br:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ac = hQ
bq:
	e1 = 365
	if ac == 0 {
		B = e1
		goto b
	}
	hR = m.G5
	Fn4175(m, ac, hR)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e2 {
		goto aj
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e3
	if e3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	B = e1
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	if D != 0 {
		goto bs
	}
	W = c
	ad = 0
	at = 368
	goto k
bt:
	gH = m.Env.PyObject_GetAttr(m, c, cu)
	a = m.M
	D = gH
	goto ak
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	l = m.Env.PyObject_VectorcallMethod(m, f6, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto al
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	if l == cf {
		goto am
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(cg)+56))
	if ci == 0 {
		goto an
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj == 0 {
		goto an
	}
	f7 = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, k, l)
	a = m.M
	c = f7
ao:
	if c == 0 {
		goto am
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto ap
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto aq
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	if v == bi {
		goto F
	}
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if X == 0 {
		goto G
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	if w == 0 {
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cs {
		goto H
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ct
	if ct != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	gb = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[5])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cv == 0 {
		goto bt
	}
	gd = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	D = gd
	goto ak
am:
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto ar
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	if l == cy {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto j
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto j
an:
	if ch == 0 {
		goto bv
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if f8 != 0 {
		f9 = Fn4196(m, k, l)
		a = m.M
		c = f9
		goto ao
	}
bv:
	ga = Fn4197(m, k, l)
	a = m.M
	c = ga
	goto ao
a8:
	gh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+84))
	if -1 < gi {
		goto m
	}
	if -1 < cC {
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if gj&1073741824 == 0 {
		goto m
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if gk&64 == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bk == 0 {
		goto bw
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if cD < 1 {
		B = az
		goto b
	}
	bl = bk + 16
	cE = cD
bx:
	gl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if gl == C {
		goto s
	}
	cF = cE + -1
	if cF == 0 {
		B = az
		goto b
	}
	bl = bl + 4
	cE = cF
	goto bx
m:
	gn = m.Env.PyErr_GivenExceptionMatches(m, L, C)
	a = m.M
	bn = gn
	goto ae
bw:
	bm = L
by:
	if bm == 0 {
		goto bz
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if cG != C {
		bm = cG
		goto by
	}
	goto s
bz:
	gm = m.G20
	bn = base.B2i32(C == gm)
	goto ae
a9:
	gp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
	gq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gr = m.G11
	if gq != gr {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	q = ag
bB:
	gs = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[7])))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aA != 0 {
		goto bC
	}
	cH = *(*int32)(unsafe.Add(a, uint32(x)))
	if cH < 1073741824 {
		bq = x
		cJ = cH
		goto as
	}
	G = x
	goto g
bA:
	bp = Fn4233(m, ag, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	if bp == 0 {
		goto t
	}
	q = bp
	goto bB
bD:
	if aA <= aB^2147483647 {
		goto bE
	}
	gt = m.G1
	gu = m.G32
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	m.Env.PyErr_SetString(m, gv, gt+11322)
	a = m.M
	goto t
as:
	*(*int32)(unsafe.Add(a, uint32(bq))) = cJ + 1
	G = bq
	goto g
bC:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aB != 0 {
		goto bD
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= cI {
		G = q
		goto g
	}
	bq = q
	cJ = cI
	goto as
bE:
	if q == x {
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(q)))
	if gw != 1 {
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if gx != -1 {
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gz = m.G11
	if gy != gz {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if br&3 != 0 {
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gB = m.G11
	if gA != gB {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cL = 2
	cM = 7
	if uint32(int32(uint32(br)>>(uint(cL)%32))&cM) < uint32(int32(uint32(cK)>>(uint(cL)%32))&cM) {
		goto c
	}
	if br&64 == 0 {
		goto bF
	}
	if cK&64 == 0 {
		goto c
	}
bF:
	cN = 365
	gC = m.Env.PyUnicode_Resize(m, b+124, aB+aA)
	a = m.M
	if gC != 0 {
		B = cN
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cO = 0
	gE = m.Env.PyUnicode_CopyCharacters(m, gD, aA, x, cO, aB)
	a = m.M
	if gE < cO {
		B = cN
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cP {
		G = bs
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cP + 1
	gF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bt = gF
bG:
	if bt != 0 {
		G = bt
		goto g
	}
	goto t
c:
	gG = m.Env.PyUnicode_Concat(m, q, x)
	a = m.M
	bt = gG
	goto bG
bs:
	cQ = 0
	bu = Fn4215(m, ax, D)
	a = m.M
	if !(cQ <= bu) {
		ap = D
		aq = c
		ar = cQ
		as = 368
		goto af
	}
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cR {
		goto at
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cS
	if cS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	if bu == bv {
		A = bv
		goto au
	}
	cT = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[8])))
	bw = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[9])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bw, gJ)
	a = m.M
	if ah == 0 {
		goto bH
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = ah
bJ:
	h = Fn4211(m, ax, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	by = 369
	if h != 0 {
		goto bK
	}
	e = c
	f = 0
	g = by
	goto a
I:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aC == 0 {
		goto J
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ec {
		goto J
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ed
	if ed != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ee
	if aa == ee {
		goto K
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aD == 0 {
		goto L
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		goto L
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
L:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aE == 0 {
		goto M
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		goto M
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ek
	if ek != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
M:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aF == el {
		goto N
	}
	em = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < em {
		goto N
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = en
	if en != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
N:
	eo = m.G1
	Fn4131(m, eo+3065, 372, eo+1148)
	a = m.M
	Fn4174(m, bE, b+128, b+140, b+136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 0 {
		goto bL
	}
	hB = m.G1
	hC = m.G6
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	m.Env.PyErr_SetString(m, hD, hB+42410)
	a = m.M
	V = 374
O:
	eP = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = Y
	if aL == 0 {
		goto P
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eQ {
		goto P
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eR
	if eR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
P:
	if y == 0 {
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eS {
		goto Q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eT
	if eT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	if z != 0 {
		goto bM
	}
	e = c
	f = E
	g = V
	goto a
au:
	hl = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[10])))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dP == 0 {
		goto bN
	}
	hn = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, dO)
	a = m.M
	R = hn
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	dQ = 377
	if R == 0 {
		e = c
		f = A
		g = dQ
		goto a
	}
	dR = Fn4215(m, J, R)
	a = m.M
	if dR < 0 {
		e = c
		f = A
		g = dQ
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if dR|bu != 0 {
		goto bP
	}
	Z = c
bQ:
	ea = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ea <= 1073741823 {
		goto bR
	}
	H = Z
	p = b
	I = A
	goto l
bH:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto aw
	}
	gK = m.G17
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cV, gL)
	a = m.M
	if gM != 0 {
		goto bS
	}
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = cW
bT:
	e = c
	f = cX
	g = 369
	goto a
aw:
	bx = Fn4137(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	if bx != 0 {
		ai = bx
		goto bJ
	}
	cX = 0
	goto bT
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		goto ax
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gN = m.G23
	if h == gN {
		goto ay
	}
	gO = m.G24
	if h == gO {
		goto ay
	}
	gP = m.G5
	if h != gP {
		goto bU
	}
ay:
	gQ = m.G23
	c2 = base.B2i32(h == gQ)
bV:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if c2 == 0 {
		goto bW
	}
	if 1073741823 < N {
		goto az
	}
	c3 = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
az:
	gR = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[11])))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if c5 == 0 {
		goto bX
	}
	gT = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, d, c4)
	a = m.M
	n = gT
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	if n != 0 {
		goto bZ
	}
	e = c
	f = 0
	g = by
	goto a
bU:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if c1 < c0 {
		e = c
		f = c0
		g = by
		goto a
	}
	c2 = c1
	goto bV
d:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[8])))
	bA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[12])))
	gW = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bA, gW)
	a = m.M
	if ak == c6 {
		goto b0
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c8 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
	al = ak
b2:
	i = Fn4211(m, ax, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	bC = 370
	if i != 0 {
		goto b3
	}
	e = c
	f = 0
	g = bC
	goto a
aA:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	r = bz
	goto d
bZ:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj < 1073741824 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	r = n
	goto d
bW:
	if N < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	r = h
	goto d
bX:
	gU = m.Env.PyObject_GetAttr(m, d, c4)
	a = m.M
	n = gU
	goto bY
b5:
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	if N == 1073741823 {
		r = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N == 0 {
		bz = h
		goto aA
	}
	r = h
	goto d
b4:
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if aj == 1073741823 {
		r = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		r = n
		goto d
	}
	bz = n
	goto aA
b0:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto aB
	}
	gX = m.G17
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, c9, gY)
	a = m.M
	if gZ != 0 {
		goto b6
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	e = c
	f = da
	g = 370
	goto a
aB:
	bB = Fn4137(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
	if bB != 0 {
		al = bB
		goto b2
	}
	e = c
	f = 0
	g = 370
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
b3:
	db = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < db {
		goto aC
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dc
	if dc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	g0 = m.G23
	if i == g0 {
		goto aD
	}
	g1 = m.G24
	if i == g1 {
		goto aD
	}
	g2 = m.G5
	if i != g2 {
		goto b7
	}
aD:
	g3 = m.G23
	df = base.B2i32(i == g3)
b8:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if df == 0 {
		goto b9
	}
	if 1073741823 < O {
		goto aE
	}
	dg = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	g4 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[13])))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if di == 0 {
		goto ca
	}
	g6 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, d, dh)
	a = m.M
	o = g6
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	if o != 0 {
		goto cc
	}
	e = c
	f = 0
	g = bC
	goto a
b7:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if de < dd {
		e = c
		f = dd
		g = bC
		goto a
	}
	df = de
	goto b8
e:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dj
	E = Fn4210(m, r, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	if E != 0 {
		goto cd
	}
	ap = r
	aq = c
	ar = dj
	as = 370
	goto af
aF:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	t = bD
	goto e
cc:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if am < 1073741824 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	t = o
	goto e
b9:
	if O < 1073741824 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	t = i
	goto e
ca:
	g7 = m.Env.PyObject_GetAttr(m, d, dh)
	a = m.M
	o = g7
	goto cb
cf:
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	if O == 1073741823 {
		t = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O == 0 {
		bD = i
		goto aF
	}
	t = i
	goto e
ce:
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	if am == 1073741823 {
		t = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		t = o
		goto e
	}
	bD = o
	goto aF
cd:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto aG
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dm {
		goto aH
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	bE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	bF = g8
cg:
	P = *(*int32)(unsafe.Add(a, uint32(bF)))
	if P == 0 {
		goto ch
	}
	g9 = m.G5
	if P != g9 {
		goto ci
	}
ch:
	dp = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if dp != 0 {
		bF = dp
		goto cg
	}
	bG = 0
	Y = bG
	y = bG
	z = bG
cj:
	hb = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[14])))
	hc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if dt == 0 {
		goto ck
	}
	hd = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, d, ds)
	a = m.M
	j = hd
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	if j != 0 {
		goto cm
	}
	aa = 0
	goto I
ci:
	dq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dq {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dq + 1
cn:
	bH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dr {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dr + 1
co:
	ha = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Y = P
	y = bH
	z = ha
	goto cj
ck:
	he = m.Env.PyObject_GetAttr(m, d, ds)
	a = m.M
	j = he
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = du + 1
cp:
	hf = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[15])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if dw == 0 {
		goto cq
	}
	hh = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, c, dv)
	a = m.M
	Q = hh
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	if Q != 0 {
		goto cs
	}
	aa = j
	goto I
cq:
	hi = m.Env.PyObject_GetAttr(m, c, dv)
	a = m.M
	Q = hi
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	an = m.Env.PyObject_VectorcallMethod(m, hk, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto aI
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dz {
		goto aJ
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dA
	if dA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto aK
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aK:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dE
	if an == dE {
		aa = dB
		goto I
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aL:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dH
	if y == dH {
		goto R
	}
	dI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dI {
		goto R
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dJ
	if dJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	if Y == 0 {
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dK {
		goto S
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dL
	if dL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
S:
	if z == 0 {
		goto T
	}
	dM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dM {
		goto T
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	if dN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	A = E
	goto au
bN:
	ho = m.Env.PyObject_GetAttr(m, c, dO)
	a = m.M
	R = ho
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dU + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	hp = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	if F == 0 {
		goto cu
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dV + 1
cv:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[18])))
	u = m.Env.PyObject_VectorcallMethod(m, hr, b+64, int32(-2147483647), F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto aM
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	if dX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if u != 0 {
		goto cw
	}
cu:
	e = c
	f = A
	g = 381
	goto a
cw:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	hs = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[3])))
	ht = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if d3 == 0 {
		goto cx
	}
	hu = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, d, d2)
	a = m.M
	S = hu
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	bI = 382
	if S != 0 {
		goto cz
	}
	e = u
	f = A
	g = bI
	goto a
cx:
	hv = m.Env.PyObject_GetAttr(m, d, d2)
	a = m.M
	S = hv
	goto cy
cz:
	hw = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[15])))
	hx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if d5 == 0 {
		goto cA
	}
	hy = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, u, d4)
	a = m.M
	T = hy
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	if T != 0 {
		goto cC
	}
	e = u
	f = A
	g = bI
	goto a
cA:
	hz = m.Env.PyObject_GetAttr(m, u, d4)
	a = m.M
	T = hz
	goto cB
cC:
	hA = m.Env.PyObject_SetItem(m, S, T, u)
	a = m.M
	if !(0 <= hA) {
		e = u
		f = A
		g = bI
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d6 {
		goto aP
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d7
	if d7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d8 {
		goto aQ
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d9
	if d9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Z = u
	goto bQ
bR:
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eb
	bO = Z
	aR = Z
	bP = eb
	aS = A
	goto ah
bL:
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ep {
		eq = 0
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ep + 1
	hE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eq = hE
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eq
	er = b + 68
	es = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[19])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[20])))
	if bJ != hF {
		goto cE
	}
	et = 24
cF:
	eu = *(*int32)(unsafe.Add(a, uint32(aG+et)))
	if eu == 0 {
		goto aR
	}
	hI = m.T0[eu].(func(*base.Module, int32, int32, int32, int32) int32)(m, aG, er, -2147483646, 0)
	a = m.M
	s = hI
cG:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH == 0 {
		goto U
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		goto U
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ex {
		goto aS
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ey
	if ey != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	ez = 374
	if s == 0 {
		V = ez
		goto O
	}
	eA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eA + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	ao = m.Env.PyObject_VectorcallMethod(m, hL, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		goto V
	}
	bK = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		eD = bK
		goto cI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eC {
		goto V
	}
	eD = eC
cI:
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eE
	if eE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if ao == 0 {
		V = ez
		goto O
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eF {
		goto aT
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eG
	if eG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aT:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eH
	eI = m.Env.PyThreadState_Get(m)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aJ == eH {
		goto aU
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if hM == ab {
		goto aU
	}
	hN = m.Env.PyException_SetTraceback(m, aJ, ab)
	a = m.M
aU:
	aK = *(*int32)(unsafe.Add(a, uint32(eI)+88))
	*(*int32)(unsafe.Add(a, uint32(eI)+88)) = aJ
	if aK == 0 {
		goto W
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eJ {
		goto W
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eK
	if eK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
W:
	if aI == 0 {
		goto X
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eL {
		goto X
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eM
	if eM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
X:
	if ab == 0 {
		goto Y
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eN {
		goto Y
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eO
	if eO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	V = 375
	goto O
aR:
	hJ = m.Env.PyObject_VectorcallDict(m, aG, er, int32(-2147483646), int32(0))
	a = m.M
	s = hJ
	goto cG
cE:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+85)))
	if hG&8 == 0 {
		goto aR
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bJ)+28))
	et = hH
	goto cF
bM:
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(eU <= 1073741823) {
		e = c
		f = E
		g = V
		goto a
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eV
	if eV != 0 {
		e = c
		f = E
		g = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = c
	f = E
	g = V
	goto a
ba:
	hS = *(*int32)(unsafe.Add(a, uint32(W)))
	bO = W
	aR = 0
	bP = hS
	aS = ad
	goto ah
}
func Fn4239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ij, b, dZ, ik, cL, cM, d0, cN, d1, il, im, d2, in, d3, io, d4 int32
	var cO, ip, bX, iq, ir, is, bY, d5, d6, bZ, d7, cP, cQ, d8, it, d9 int32
	var iu, ea, e, F, eb, iv, iw, cR, ec, ix, iy, b0, iz, ed, ee, ef int32
	var a2, iA, eg, eh, ei, iB, iC, iD, b1, ej, ek, el, iE, iF, em, iG int32
	var cS, en, iH, iI, b2, eo, ep, eq, iJ, cT, iK, a9, er, es, iL, iM int32
	var iN, et, G, iO, eu, iP, ev, iQ, iR, C, H, ew, ex, ey, iS, iT int32
	var b3, iU, iV, iW, iX, iY, iZ, U, V, i0, i1, cU, cV, ez, eA, eB int32
	var eC, a3, ba, eD, eE, eF, D, eG, eH, eI, eJ, eK, eL, eM, i2, i3 int32
	var b4, i4, i5, i6, i7, i8, i9, Y, A, eN, eO, eP, eQ, cW, cX, d int32
	var ja, eR, jb, eS, jc, jd, Z, cY, W, eT, eU, c, eV, eW, aa, je int32
	var cZ, ab, jf, eX, c0, eY, c1, eZ, jg, ac, t, u, jh, e0, ji, e1 int32
	var jj, jk, n, e2, bb, jl, jm, g, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, jn, ff, jo, fg, jp, fh, c2, fi, fj, fk, bc, jq int32
	var ad, X, jr, fl, js, jt, ju, jv, jw, c3, fm, fn, c4, jx, fo, c5 int32
	var fp, jy, jz, c6, jA, b5, fq, b6, fr, fs, ft, fu, b7, fv, fw, fx int32
	var fy, fz, fA, fB, fC, b8, fD, fE, fF, fG, fH, fI, fJ, fK, x, jB int32
	var h, fL, fM, jC, jD, fN, fO, fP, b9, jE, fQ, bd, c7, i, ca, cb int32
	var E, v, w, s, j, jF, jG, fR, jH, c8, fS, c9, fT, da, fU, db int32
	var fV, fW, jI, jJ, jK, fX, fY, fZ, o, be, f0, jL, jM, f1, f2, cc int32
	var f3, jN, f4, dc, f5, f6, bf, jO, jP, jQ, jR, dd, f7, f8, f9, jS int32
	var jT, jU, cd, ga, de, gb, gc, gd, df, bg, bh, ge, gf, y, gg, gh int32
	var jV, dg, ae, bi, gi, jW, jX, gj, gk, gl, gm, gn, l, k, gp, gq int32
	var gr, gs, gt, jY, jZ, f, gu, gv, dh, gw, gx, j0, j1, j2, j3, gy int32
	var gz, gA, j4, di, j5, bj, gB, gC, j6, j7, j8, gD, af, gE, p, gF int32
	var gG, gH, j9, ka, kb, kc, gI, gJ, gK, ag, gL, gM, kd, dj, ke, bk int32
	var gN, gO, gP, kf, kg, kh, dk, ki, a4, ah, dl, r, gQ, kj, dm, kk int32
	var bl, gR, gS, kl, km, kn, gT, ai, q, gU, gV, ko, kp, kq, kr, gW int32
	var gX, aj, gY, gZ, ks, dn, kt, bm, g0, g1, g2, ku, kv, kw, do, kx int32
	var a5, ak, dp, z, al, g3, g4, g5, g6, g7, g8, ky, g9, kz, ha, kA int32
	var kB, am, hb, dq, hc, hd, B, he, hf, hg, ce, hh, kC, kD, hi, hj int32
	var dr, ds, hk, hl, hm, hn, ho, dt, hp, hq, hr, kE, hs, ht, kF, kG int32
	var kH, hu, hv, hw, hx, hy, hz, du, dv, hA, dw, dx, dy, dz, dA, bn int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, a6, hB, hC int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, hD, hE, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, hF, hG, I, J, K, L, N, O, P, Q, R, S int32
	var T, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, hH, hI, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, hU, hV, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var bA, bB, bC, bD, bE, bF, bG, cF, bH, bI, hW, dY, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, hX, hY, aV, aW, cG, cH, aX, aY, aZ, cI int32
	var a0, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, a7, a8, ib int32
	var bT, a1, bU, ic, id, cJ, ie, ig, cK, ih, ii, bV, bW int32
	var kI int64
	var kJ, kK, kL, kM float64
	_, _, _, _, _, _ = is, iA, iD, jR, jU, kH
	ij = m.G0
	b = ij - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	dZ = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ik
	kI = *(*int64)(unsafe.Add(a, uint32(dZ)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kI
	if l3 == 0 {
		goto ab
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cL < 0 {
		goto x
	}
	if cL == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto a3
	default:
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 10505
	iA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a5
	}
	eg = a2 + 4913
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eg
	if l2 < 1 {
		goto a7
	}
	eh = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eh
	if l2 < 1 {
		goto a9
	}
	ei = a2 + 21592
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ei
	iB = m.G15
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, a2+102398, b)
	a = m.M
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 == 0 {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ej {
		goto y
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ek
	if ek != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
y:
	el = m.G1
	Fn4131(m, el+10384, 435, el+1148)
	a = m.M
	bV = 0
	bW = b
j:
	m.G0 = bW + 128
	return bV
ae:
	if bU == 0 {
		goto z
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ic {
		goto z
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = id
	if id != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(a1)+104))
	if cJ == 0 {
		goto A
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ie {
		goto A
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ig
	if ig != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
A:
	cK = *(*int32)(unsafe.Add(a, uint32(a1)+108))
	if cK == 0 {
		bV = bT
		bW = a1
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ih {
		bV = bT
		bW = a1
		goto j
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ii
	if ii != 0 {
		bV = bT
		bW = a1
		goto j
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	bV = bT
	bW = a1
	goto j
e:
	ib = m.G1
	Fn4131(m, ib+10384, a7, ib+1148)
	a = m.M
	bT = 0
	a1 = b
	bU = a8
	goto ae
k:
	if a0 == 0 {
		goto B
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hZ {
		goto B
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h0
	if h0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
B:
	if aV == 0 {
		goto C
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < h1 {
		goto C
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = h2
	if h2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
C:
	if aW == 0 {
		goto D
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h3 {
		goto D
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h4
	if h4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
D:
	if aX == 0 {
		goto E
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < h5 {
		goto E
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = h6
	if h6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
E:
	if aY == 0 {
		goto F
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < h7 {
		goto F
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = h8
	if h8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aZ == 0 {
		goto G
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h9 {
		goto G
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ia
	if ia != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
G:
	bT = cG
	a1 = cH
	bU = cI
	goto ae
H:
	hX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hX {
		aV = bJ
		aW = bK
		cG = bL
		cH = bM
		aX = bN
		aY = bO
		aZ = bP
		cI = bQ
		a0 = bS
		goto k
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hY
	if hY != 0 {
		aV = bJ
		aW = bK
		cG = bL
		cH = bM
		aX = bN
		aY = bO
		aZ = bP
		cI = bQ
		a0 = bS
		goto k
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	aV = bJ
	aW = bK
	cG = bL
	cH = bM
	aX = bN
	aY = bO
	aZ = bP
	cI = bQ
	a0 = bS
	goto k
l:
	hW = m.G1
	Fn4131(m, hW+10384, cF, hW+1148)
	a = m.M
	dY = 0
	if bH == dY {
		aV = bA
		aW = bB
		cG = dY
		cH = bC
		aX = bD
		aY = bE
		aZ = bF
		cI = bG
		a0 = bI
		goto k
	}
	bJ = bA
	bK = bB
	bL = dY
	bM = bC
	bN = bD
	bO = bE
	bP = bF
	bQ = bG
	bR = bH
	bS = bI
	goto H
I:
	bA = dT
	bB = dU
	bC = dO
	bD = dV
	bE = dW
	bF = dX
	bG = dP
	cF = dQ
	bH = dR
	bI = dS
	goto l
af:
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
	dO = hL
	dP = hM
	dQ = hN
	dR = hO
	dS = hP
	dT = hQ
	dU = hR
	dV = hS
	dW = hT
	dX = hU
	goto I
m:
	if aU == 0 {
		dO = aK
		dP = aL
		dQ = aM
		dR = aN
		dS = aO
		dT = aP
		dU = aQ
		dV = aR
		dW = aS
		dX = aT
		goto I
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hJ {
		dO = aK
		dP = aL
		dQ = aM
		dR = aN
		dS = aO
		dT = aP
		dU = aQ
		dV = aR
		dW = aS
		dX = aT
		goto I
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hK
	if hK != 0 {
		bA = aP
		bB = aQ
		bC = aK
		bD = aR
		bE = aS
		bF = aT
		bG = aL
		cF = aM
		bH = aN
		bI = aO
		goto l
	}
	hL = aK
	hM = aL
	hN = aM
	hO = aN
	hP = aO
	hQ = aP
	hR = aQ
	hS = aR
	hT = aS
	hU = aT
	hV = aU
	goto af
g:
	hH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hH {
		aK = b
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aE
		aQ = aF
		aR = aG
		aS = aH
		aT = aI
		aU = aJ
		goto m
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hI
	if hI != 0 {
		aK = b
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aE
		aQ = aF
		aR = aG
		aS = aH
		aT = aI
		aU = aJ
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aK = b
	aL = aA
	aM = aB
	aN = aC
	aO = aD
	aP = aE
	aQ = aF
	aR = aG
	aS = aH
	aT = aI
	aU = aJ
	goto m
a:
	if I == 0 {
		aK = b
		aL = J
		aM = K
		aN = L
		aO = N
		aP = O
		aQ = P
		aR = Q
		aS = R
		aT = S
		aU = T
		goto m
	}
	az = I
	aA = J
	aB = K
	aC = L
	aD = N
	aE = O
	aF = P
	aG = Q
	aH = R
	aI = S
	aJ = T
	goto g
h:
	hF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hF {
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = au
		Q = av
		R = aw
		S = ax
		T = ay
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hG
	if hG != 0 {
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = au
		Q = av
		R = aw
		S = ax
		T = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	I = ao
	J = ap
	K = aq
	L = ar
	N = as
	O = at
	P = au
	Q = av
	R = aw
	S = ax
	T = ay
	goto a
n:
	if bo == 0 {
		I = bp
		J = bq
		K = br
		L = bs
		N = bt
		O = bu
		P = bv
		Q = bw
		R = bx
		S = by
		T = bz
		goto a
	}
	an = bo
	ao = bp
	ap = bq
	aq = br
	ar = bs
	as = bt
	at = bu
	au = bv
	av = bw
	aw = bx
	ax = by
	ay = bz
	goto h
ag:
	hD = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hD {
		bo = cs
		bp = ct
		bq = cu
		br = cv
		bs = cw
		bt = cx
		bu = cy
		bv = cz
		bw = cA
		bx = cB
		by = cC
		bz = cD
		goto n
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hE
	if hE != 0 {
		bo = cs
		bp = ct
		bq = cu
		br = cv
		bs = cw
		bt = cx
		bu = cy
		bv = cz
		bw = cA
		bx = cB
		by = cC
		bz = cD
		goto n
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	bo = cs
	bp = ct
	bq = cu
	br = cv
	bs = cw
	bt = cx
	bu = cy
	bv = cz
	bw = cA
	bx = cB
	by = cC
	bz = cD
	goto n
ah:
	if dN == 0 {
		bo = dB
		bp = dC
		bq = dD
		br = dE
		bs = dF
		bt = dG
		bu = dH
		bv = dI
		bw = dJ
		bx = dK
		by = dL
		bz = dM
		goto n
	}
	cs = dB
	ct = dC
	cu = dD
	cv = dE
	cw = dF
	cx = dG
	cy = dH
	cz = dI
	cA = dJ
	cB = dK
	cC = dL
	cD = dM
	cE = dN
	goto ag
o:
	hB = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hB {
		goto ai
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hC
	if hC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ai:
	dB = cg
	dC = ci
	dD = ch
	dE = ck
	dF = cl
	dG = cm
	dH = cf
	dI = cn
	dJ = co
	dK = cp
	dL = cq
	dM = cr
	dN = cj
	goto ah
b:
	ja = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[3])))
	jb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if eS == 0 {
		goto bb
	}
	jc = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, F, eR)
	a = m.M
	Z = jc
bc:
	if Z != 0 {
		goto bd
	}
	a7 = 448
	a8 = d
	goto e
J:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	d = cX
	goto b
be:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[24])))
	em = Fn4235(m, e, iF)
	a = m.M
	if 0 <= em {
		goto bf
	}
	a7 = 438
	a8 = e
	goto e
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eb {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eb + 1
bg:
	iv = m.G5
	if e != iv {
		goto be
	}
	iw = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[25])))
	ec = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ec {
		b0 = cR
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ec + 1
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[25])))
	b0 = iy
bh:
	iz = m.G5
	ed = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < ed {
		d = b0
		goto b
	}
	ee = m.G5
	ef = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	if ef == 0 {
		cW = ee
		cX = b0
		goto J
	}
	d = b0
	goto b
ab:
	switch l2 + -1 {
	case 0:
		cP = 0
		goto aj
	case 1:
		goto bi
	default:
		goto a4
	}
x:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bY == 0 {
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < d5 {
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = d6
	if d6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto i
ac:
	il = m.G1
	im = Fn4171(m, l3, l1+l2<<2, b+112, b+104, l2, cL, il+10505)
	a = m.M
	if im < 0 {
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d2 != 0 {
		cO = d2
		goto bj
	}
	in = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < d3 {
		goto bk
	}
	io = m.G5
	*(*int32)(unsafe.Add(a, uint32(io))) = d3 + 1
bk:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d4
	cO = d4
bj:
	if l2 != 0 {
		e = cO
		goto p
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ip != 0 {
		e = cO
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX + 10505
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX + 102944
	iq = m.G15
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, bX+102398, b+80)
	a = m.M
	goto x
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < d1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = d1 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cN
	goto ac
a3:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d0 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	goto ad
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	d8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < d8 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = d8 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	if cP != 0 {
		e = cP
		goto p
	}
	it = m.G5
	d9 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < d9 {
		goto bo
	}
	iu = m.G5
	*(*int32)(unsafe.Add(a, uint32(iu))) = d9 + 1
bo:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ea
	e = ea
	goto p
bi:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d7 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d7 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	cP = bZ
	goto aj
a5:
	eg = a2 + 5666
	goto a6
a7:
	eh = 1
	goto a8
a9:
	ei = a2 + 102944
	goto ba
bf:
	if em == 0 {
		goto bq
	}
	iG = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[24])))
	en = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < en {
		b2 = cS
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = en + 1
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[24])))
	b2 = iI
br:
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eo {
		d = b2
		goto b
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ep
	if ep == 0 {
		cW = e
		cX = b2
		goto J
	}
	d = b2
	goto b
bq:
	eq = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[8])))
	cT = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[26])))
	iK = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, cT, iK)
	a = m.M
	if a9 == 0 {
		goto bs
	}
	er = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < er {
		G = a9
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = er + 1
	G = a9
ak:
	iO = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[27])))
	iP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if ev == 0 {
		goto bt
	}
	iQ = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, G, eu)
	a = m.M
	C = iQ
bu:
	if C != 0 {
		goto bv
	}
	H = 0
	an = G
	ao = H
	ap = e
	aq = 443
	ar = H
	as = H
	at = H
	au = H
	av = H
	aw = H
	ax = H
	ay = H
	goto h
bs:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto al
	}
	iL = m.G17
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, es, iM)
	a = m.M
	if iN != 0 {
		goto bw
	}
	a7 = 443
	a8 = e
	goto e
al:
	et = Fn4137(m, cT)
	a = m.M
	if et != 0 {
		G = et
		goto ak
	}
	a7 = 443
	a8 = e
	goto e
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bt:
	iR = m.Env.PyObject_GetAttr(m, G, eu)
	a = m.M
	C = iR
	goto bu
bv:
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ew {
		goto am
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	if ex != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
am:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iS = m.G22
	iT = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[28])))
	if ey != iS {
		goto bx
	}
	iU = m.G5
	if b3 == iU {
		goto by
	}
	kJ = *(*float64)(unsafe.Add(a, uint32(b3)+8))
	kK = *(*float64)(unsafe.Add(a, uint32(e)+8))
	iV = m.Env.PyFloat_FromDouble(m, base.F64_mul(kJ, kK))
	a = m.M
	U = iV
K:
	if U != 0 {
		goto bz
	}
	V = 0
	az = C
	aA = e
	aB = 443
	aC = V
	aD = V
	aE = V
	aF = V
	aG = V
	aH = V
	aI = V
	aJ = V
	goto g
bx:
	iX = m.G25
	if ey != iX {
		goto bA
	}
	iY = Fn4237(m, e, b3)
	a = m.M
	U = iY
	goto K
by:
	iW = Fn4236(m, e)
	a = m.M
	U = iW
	goto K
bA:
	iZ = m.Env.PyNumber_Multiply(m, e, b3)
	a = m.M
	U = iZ
	goto K
bz:
	i0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i1 = m.G28
	if i0 == i1 {
		goto bB
	}
	a3 = 0
	ba = C
	eD = b + 116
	eE = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	eF = 0
	D = Fn4124(m, ba, eD, eE, eF)
	a = m.M
	if a3 == eF {
		goto L
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eH
	if eH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
L:
	eI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eI {
		goto an
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eJ
	if eJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	eK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eK {
		goto ao
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eL
	if eL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ao:
	if D != 0 {
		goto bD
	}
	a7 = 443
	a8 = e
	goto e
bB:
	cU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ez {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ez + 1
bE:
	eA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = eA + 1
bF:
	eB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eC
	if eC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	a3 = cV
	ba = cU
	eD = b + 112
	eE = 2
	goto bC
bD:
	eM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i2 = m.G22
	i3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[29])))
	if eM != i2 {
		goto bG
	}
	i4 = m.G5
	if b4 == i4 {
		goto bH
	}
	kL = *(*float64)(unsafe.Add(a, uint32(b4)+8))
	kM = *(*float64)(unsafe.Add(a, uint32(D)+8))
	i5 = m.Env.PyFloat_FromDouble(m, base.F64_mul(kL, kM))
	a = m.M
	Y = i5
M:
	if Y != 0 {
		goto bI
	}
	A = 0
	cf = A
	cg = A
	ch = e
	ci = A
	cj = A
	ck = 443
	cl = A
	cm = A
	cn = A
	co = A
	cp = A
	cq = A
	cr = A
	a6 = D
	goto o
bG:
	i7 = m.G25
	if eM != i7 {
		goto bJ
	}
	i8 = Fn4237(m, D, b4)
	a = m.M
	Y = i8
	goto M
bH:
	i6 = Fn4236(m, D)
	a = m.M
	Y = i6
	goto M
bJ:
	i9 = m.Env.PyNumber_Multiply(m, D, b4)
	a = m.M
	Y = i9
	goto M
bI:
	eN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eN {
		goto aq
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eO
	if eO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		d = Y
		goto b
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	if eQ != 0 {
		d = Y
		goto b
	}
	cW = e
	cX = Y
	goto J
bb:
	jd = m.Env.PyObject_GetAttr(m, F, eR)
	a = m.M
	Z = jd
	goto bc
bd:
	cY = m.Env.PyObject_Size(m, Z)
	a = m.M
	if cY == -1 {
		W = 0
		az = Z
		aA = d
		aB = 448
		aC = W
		aD = W
		aE = W
		aF = W
		aG = W
		aH = W
		aI = W
		aJ = W
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eT {
		goto ar
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eU
	if eU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c == 0 {
		a7 = 450
		a8 = d
		goto e
	}
	eV = 1
	if uint32(eV) < uint32(cY) {
		goto bK
	}
	eW = eV
bL:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	cZ = je
bM:
	ab = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ab == 0 {
		goto bN
	}
	jf = m.G5
	if ab != jf {
		goto bO
	}
bN:
	eX = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if eX != 0 {
		cZ = eX
		goto bM
	}
	c0 = 0
	ac = c0
	t = c0
	u = c0
bP:
	jh = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[14])))
	ji = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if e1 == 0 {
		goto bQ
	}
	jj = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, F, e0)
	a = m.M
	n = jj
bR:
	if n == 0 {
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e2 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e2 + 1
bS:
	bb = m.Env.PyLong_FromSsize_t(m, eW)
	a = m.M
	if bb == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	g = m.Env.PyObject_VectorcallMethod(m, jm, b+112, int32(-2147483645), int32(0))
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e3 {
		goto as
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	if e4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	e5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e5 {
		goto at
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e6
	if e6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
at:
	e7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e7 {
		goto au
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e8
	if e8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	if g == 0 {
		goto f
	}
	if t == 0 {
		goto N
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e9 {
		goto N
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fa
	if fa != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if ac == 0 {
		goto O
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fb {
		goto O
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fc
	if fc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	if u == 0 {
		goto P
	}
	fd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fd {
		goto P
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fe
	if fe != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	jn = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[3])))
	jo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if fg == 0 {
		goto bU
	}
	jp = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, F, ff)
	a = m.M
	h = jp
bV:
	fL = 0
	if h != 0 {
		goto bW
	}
	dw = 0
	dx = fL
	dy = 456
	dz = g
av:
	dA = 0
	bA = dw
	bB = dx
	bC = b
	bD = dA
	bE = dA
	bF = dA
	bG = d
	cF = dy
	bH = c
	bI = dz
	goto l
bK:
	eW = cY
	goto bL
bO:
	eY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eY {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eY + 1
bX:
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eZ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eZ + 1
bY:
	jg = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	ac = ab
	t = c1
	u = jg
	goto bP
bQ:
	jk = m.Env.PyObject_GetAttr(m, F, e0)
	a = m.M
	n = jk
	goto bR
q:
	bn = 0
	bJ = bn
	bK = bn
	bL = c
	bM = b
	bN = bn
	bO = bn
	bP = bn
	bQ = d
	bR = c
	bS = fz
	goto H
aw:
	hA = 0
	dw = hA
	dx = hA
	dy = 452
	dz = fH
	goto av
bU:
	jB = m.Env.PyObject_GetAttr(m, F, ff)
	a = m.M
	h = jB
	goto bV
f:
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	jq = m.G61
	if bc == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	X = *(*int32)(unsafe.Add(a, uint32(jq)))
	if ad != X {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = 0
	b6 = bc
b0:
	fr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fr {
		goto Q
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = fs
	if fs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
Q:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ft + 1
b1:
	fu = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = ac
	if b7 == 0 {
		goto R
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fv {
		goto R
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = fw
	if fw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
R:
	if t == 0 {
		goto S
	}
	fx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fx {
		goto S
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fy
	if fy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	fz = 0
	if u == fz {
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fA {
		goto q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fB
	if fB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto q
bT:
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fh {
		goto f
	}
	c2 = fh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		fj = c2
		goto b2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fi {
		goto f
	}
	fj = fi
b2:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fk
	if fk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
r:
	fC = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = ac
	if b8 == 0 {
		goto T
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fD {
		goto T
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fE
	if fE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
T:
	if t == 0 {
		goto U
	}
	fF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fF {
		goto U
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fG
	if fG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	fH = 0
	if u == fH {
		goto aw
	}
	fI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fI {
		goto aw
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fJ
	fK = 452
	x = 0
	if fJ != 0 {
		bA = x
		bB = x
		bC = b
		bD = x
		bE = x
		bF = x
		bG = d
		cF = fK
		bH = c
		bI = x
		goto l
	}
	hL = b
	hM = d
	hN = fK
	hO = c
	hP = x
	hQ = x
	hR = x
	hS = x
	hT = x
	hU = x
	hV = u
	goto af
bZ:
	jr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jr)+84))
	if fl&67108864 == 0 {
		goto b3
	}
	js = Fn4172(m, ad, X)
	a = m.M
	c6 = js
ax:
	if c6 == 0 {
		goto r
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	b5 = jA
ay:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = fq
	if b5 == fq {
		goto Q
	}
	b6 = b5
	goto b0
b3:
	jt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+84))
	if -1 < ju {
		goto s
	}
	if -1 < fl {
		goto s
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if jv&1073741824 == 0 {
		goto s
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if jw&64 == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if c3 == 0 {
		goto b4
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if fm < 1 {
		goto r
	}
	fn = fm
	c4 = c3 + 16
b5:
	jx = *(*int32)(unsafe.Add(a, uint32(c4)))
	if jx == X {
		b5 = bc
		goto ay
	}
	fo = fn + -1
	if fo == 0 {
		goto r
	}
	fn = fo
	c4 = c4 + 4
	goto b5
s:
	jz = m.Env.PyErr_GivenExceptionMatches(m, ad, X)
	a = m.M
	c6 = jz
	goto ax
b4:
	c5 = ad
b6:
	if c5 == 0 {
		goto b7
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c5)+128))
	if fp != X {
		c5 = fp
		goto b6
	}
	b5 = bc
	goto ay
b7:
	jy = m.G20
	c6 = base.B2i32(X == jy)
	goto ax
bW:
	fM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jC = m.G12
	if fM == jC {
		goto b8
	}
	jD = m.G29
	if fM != jD {
		goto b9
	}
b8:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fO {
		c7 = fN
		i = g
		ca = fN
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fO + 1
	fP = 0
	c7 = fP
	i = g
	ca = fP
az:
	cb = 0
	E = c7
	v = cb
	w = cb
	s = cb
	j = cb
t:
	if ca != 0 {
		goto ca
	}
	jF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jG = m.G12
	fR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jF != jG {
		goto cb
	}
	if fR <= E {
		goto u
	}
	jH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(jH+E<<2)))
	fS = *(*int32)(unsafe.Add(a, uint32(c8)))
	if fS < 1073741824 {
		da = c8
		fU = fS
		goto aA
	}
	db = c8
aB:
	o = db
	be = E + 1
cc:
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jL = m.G29
	if f0 == jL {
		goto cd
	}
	jM = m.G12
	if f0 != jM {
		goto ce
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f1 != 2 {
		bf = f1
		goto aC
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < f3 {
		f4 = f2
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = f3 + 1
	jN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f4 = jN
cf:
	dc = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if f5 <= 1073741823 {
		gc = f5
		gd = cc
		df = dc
		goto aD
	}
	bg = cc
	bh = dc
aE:
	ge = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ge {
		l = bg
		k = bh
		goto v
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gf
	if gf == 0 {
		gl = o
		gm = bg
		gn = bh
		goto aF
	}
	l = bg
	k = bh
v:
	if v == 0 {
		goto V
	}
	gp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gp {
		goto V
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gq
	if gq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if w == 0 {
		goto W
	}
	gr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gr {
		goto W
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gs
	if gs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	gt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gt {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gt + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	f = m.Env.PyObject_VectorcallMethod(m, jZ, b+112, int32(-2147483646), int32(0))
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gu {
		goto aG
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gv
	if gv != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aG:
	dh = 0
	if f != 0 {
		goto ch
	}
	I = i
	J = d
	K = 458
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = s
	S = j
	T = dh
	goto a
b9:
	b9 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if b9 == 0 {
		dw = h
		dx = fL
		dy = 457
		dz = g
		goto av
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jE)+112))
	if fQ != 0 {
		c7 = -1
		i = b9
		ca = fQ
		goto az
	}
	bd = 0
	az = b9
	aA = d
	aB = 457
	aC = c
	aD = g
	aE = h
	aF = bd
	aG = bd
	aH = bd
	aI = bd
	aJ = bd
	goto g
X:
	an = o
	ao = i
	ap = d
	aq = du
	ar = c
	as = g
	at = h
	au = v
	av = w
	aw = s
	ax = j
	ay = dv
	goto h
aH:
	dB = hu
	dC = i
	dD = d
	dE = hv
	dF = c
	dG = g
	dH = h
	dI = hw
	dJ = hx
	dK = hy
	dL = j
	dM = 0
	dN = hz
	goto ah
aI:
	hq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hq {
		goto aJ
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hr
	if hr != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aJ:
	kE = Fn4206(m)
	a = m.M
	if kE != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hp
	hs = m.G1
	if ae != 0 {
		goto cj
	}
	ht = 21592
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hs + ht
	kF = m.G35
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, hs+44210, b+64)
	a = m.M
ci:
	hu = 0
	hv = 457
	hw = v
	hx = w
	hy = s
	hz = ae
	goto aH
Y:
	I = i
	J = d
	K = 460
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = f
	S = j
	T = dt
	goto a
w:
	an = r
	ao = i
	ap = d
	aq = 461
	ar = c
	as = g
	at = h
	au = l
	av = k
	aw = f
	ax = j
	ay = 0
	goto h
aK:
	cs = hk
	ct = i
	cu = d
	cv = hl
	cw = c
	cx = g
	cy = h
	cz = l
	cA = k
	cB = f
	cC = hm
	cD = hn
	cE = ho
	goto ag
cl:
	I = i
	J = d
	K = dr
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = f
	S = al
	T = ds
	goto a
u:
	fX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fX {
		goto aL
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fY
	if fY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aL:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fZ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fZ + 1
cm:
	bJ = h
	bK = v
	bL = c
	bM = b
	bN = w
	bO = s
	bP = j
	bQ = d
	bR = c
	bS = g
	goto H
ca:
	fV = m.T0[ca].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if fV != 0 {
		o = fV
		be = E
		goto cc
	}
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto u
	}
	jI = m.G30
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = Fn4184(m, fW, jJ)
	a = m.M
	if jK != 0 {
		goto cn
	}
	az = i
	aA = d
	aB = 457
	aC = c
	aD = g
	aE = h
	aF = v
	aG = w
	aH = s
	aI = j
	aJ = 0
	goto g
aA:
	*(*int32)(unsafe.Add(a, uint32(da))) = fU + 1
	db = da
	goto aB
cb:
	if fR <= E {
		goto u
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i+16+E<<2)))
	fT = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fT {
		db = c9
		goto aB
	}
	da = c9
	fU = fT
	goto aA
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aF:
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	l = gm
	k = gn
	goto v
co:
	gg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gg {
		goto aM
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gh
	if gh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	jV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(jV)+112))
	ae = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ae != 0 {
		goto cp
	}
	hp = 0
	goto aI
aN:
	du = 457
	dv = 0
	goto X
ce:
	y = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if y != 0 {
		goto co
	}
	goto aN
aD:
	*(*int32)(unsafe.Add(a, uint32(df))) = gc + 1
	bg = gd
	bh = df
	goto aE
cq:
	cd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ga {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ga + 1
cr:
	de = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741824 <= gb {
		bg = cd
		bh = de
		goto aE
	}
	gc = gb
	gd = cd
	df = de
	goto aD
aC:
	if bf < 3 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jO = m.G1
	jP = m.G35
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_Format(m, jQ, jO+102482, b+32)
	a = m.M
	goto aN
cd:
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f6 == 2 {
		goto cq
	}
	bf = f6
	goto aC
cs:
	dd = 0
	f7 = 457
	if bf < dd {
		du = f7
		dv = dd
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	f8 = m.G1
	if bf == 1 {
		goto ct
	}
	f9 = 21592
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f8 + f9
	jS = m.G35
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, f8+44210, b+48)
	a = m.M
	du = f7
	dv = dd
	goto X
ct:
	f9 = 102944
	goto cu
cp:
	bi = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bi == 0 {
		hp = 1
		goto aI
	}
	gi = 0
	jW = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	jX = Fn4208(m, jW, 2)
	a = m.M
	if !(gi <= jX) {
		cf = h
		cg = gi
		ch = d
		ci = i
		cj = ae
		ck = 457
		cl = c
		cm = g
		cn = v
		co = w
		cp = s
		cq = j
		cr = y
		a6 = bi
		goto o
	}
	gj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gj {
		l = ae
		k = bi
		goto v
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gk
	if gk != 0 {
		l = ae
		k = bi
		goto v
	}
	gl = y
	gm = ae
	gn = bi
	goto aF
ch:
	if s == 0 {
		goto Z
	}
	gw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gw {
		goto Z
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gx
	if gx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	j0 = m.G23
	if f == j0 {
		goto aO
	}
	j1 = m.G24
	if f == j1 {
		goto aO
	}
	j2 = m.G5
	if f != j2 {
		goto cv
	}
aO:
	j3 = m.G23
	gz = base.B2i32(f == j3)
cw:
	if gz == 0 {
		E = be
		v = l
		w = k
		s = f
		goto t
	}
	gA = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[8])))
	di = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[32])))
	j5 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, j4, di, j5)
	a = m.M
	if bj == 0 {
		goto cx
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gB {
		af = bj
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gB + 1
	af = bj
aP:
	gE = 0
	p = Fn4211(m, k, af)
	a = m.M
	if p != 0 {
		goto cy
	}
	gF = 0
	cf = h
	cg = gF
	ch = d
	ci = i
	cj = gF
	ck = 460
	cl = c
	cm = g
	cn = l
	co = k
	cp = f
	cq = j
	cr = gE
	a6 = af
	goto o
cv:
	gy = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= gy {
		gz = gy
		goto cw
	}
	I = i
	J = d
	K = 459
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = f
	S = j
	T = 0
	goto a
cx:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto cz
	}
	j6 = m.G17
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_GivenExceptionMatches(m, gC, j7)
	a = m.M
	if j8 == 0 {
		dt = dh
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	gD = Fn4137(m, di)
	a = m.M
	if gD == 0 {
		dt = dh
		goto Y
	}
	af = gD
	goto aP
cy:
	gG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gG {
		goto aQ
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gH
	if gH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aQ:
	j9 = m.G23
	if p == j9 {
		goto aR
	}
	ka = m.G24
	if p == ka {
		goto aR
	}
	kb = m.G5
	if p != kb {
		goto cA
	}
aR:
	kc = m.G23
	gK = base.B2i32(p == kc)
cB:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if gK == 0 {
		goto cC
	}
	if 1073741823 < ag {
		goto aS
	}
	gL = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gL
	if gL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	gM = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[8])))
	dj = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[12])))
	ke = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kd, dj, ke)
	a = m.M
	if bk == 0 {
		goto cD
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gN {
		r = bk
		goto c
	}
	gO = gN + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gO
	a4 = gO
	ah = bk
cE:
	if 1073741823 < a4 {
		r = ah
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4 + 1
	if a4 == 1073741823 {
		r = ah
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4
	if a4 != 0 {
		r = ah
		goto c
	}
	dl = ah
cF:
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	r = dl
c:
	gQ = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[8])))
	dm = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[33])))
	kk = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, kj, dm, kk)
	a = m.M
	if bl == 0 {
		goto cG
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gR {
		ai = bl
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gR + 1
	ai = bl
aT:
	q = Fn4211(m, k, ai)
	a = m.M
	if q != 0 {
		goto cH
	}
	cf = h
	cg = r
	ch = d
	ci = i
	cj = 0
	ck = 461
	cl = c
	cm = g
	cn = l
	co = k
	cp = f
	cq = j
	cr = gE
	a6 = ai
	goto o
cA:
	gI = 0
	gJ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if gI <= gJ {
		gK = gJ
		goto cB
	}
	hu = gI
	hv = 460
	hw = l
	hx = k
	hy = f
	hz = p
	goto aH
aU:
	dt = 0
	goto Y
cC:
	if 1073741823 < ag {
		r = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	if ag == 1073741823 {
		r = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		r = p
		goto c
	}
	dl = p
	goto cF
cD:
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == 0 {
		goto cI
	}
	kf = m.G17
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_GivenExceptionMatches(m, gP, kg)
	a = m.M
	if kh == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	dk = Fn4137(m, dj)
	a = m.M
	if dk == 0 {
		goto aU
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dk)))
	a4 = ki
	ah = dk
	goto cE
cG:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto cJ
	}
	kl = m.G17
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, gS, km)
	a = m.M
	if kn == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	gT = Fn4137(m, dm)
	a = m.M
	if gT == 0 {
		goto w
	}
	ai = gT
	goto aT
cH:
	gU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gU {
		goto aV
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gV
	if gV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	ko = m.G23
	if q == ko {
		goto aW
	}
	kp = m.G24
	if q == kp {
		goto aW
	}
	kq = m.G5
	if q != kq {
		goto cK
	}
aW:
	kr = m.G23
	gX = base.B2i32(q == kr)
cL:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if gX == 0 {
		goto cM
	}
	if 1073741823 < aj {
		goto aX
	}
	gY = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gY
	if gY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aX:
	gZ = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[8])))
	dn = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[9])))
	kt = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, ks, dn, kt)
	a = m.M
	if bm == 0 {
		goto cN
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g0 {
		z = bm
		goto d
	}
	g1 = g0 + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g1
	a5 = g1
	ak = bm
cO:
	if 1073741823 < a5 {
		z = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + 1
	if a5 == 1073741823 {
		z = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5
	if a5 != 0 {
		z = ak
		goto d
	}
	dp = ak
cP:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	z = dp
d:
	al = Fn4210(m, r, z)
	a = m.M
	if al != 0 {
		goto cQ
	}
	hk = r
	hl = 461
	hm = j
	hn = 0
	ho = z
	goto aK
cK:
	gW = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= gW {
		gX = gW
		goto cL
	}
	an = r
	ao = i
	ap = d
	aq = 461
	ar = c
	as = g
	at = h
	au = l
	av = k
	aw = f
	ax = j
	ay = q
	goto h
cM:
	if 1073741823 < aj {
		z = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
	if aj == 1073741823 {
		z = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		z = q
		goto d
	}
	dp = q
	goto cP
cN:
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 == 0 {
		goto cR
	}
	ku = m.G17
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_GivenExceptionMatches(m, g2, kv)
	a = m.M
	if kw == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	do = Fn4137(m, dn)
	a = m.M
	if do == 0 {
		goto w
	}
	kx = *(*int32)(unsafe.Add(a, uint32(do)))
	a5 = kx
	ak = do
	goto cO
cQ:
	g3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g3 {
		goto aY
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g4
	if g4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aY:
	g5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g5 {
		goto aZ
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g6
	if g6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aZ:
	if j == 0 {
		goto aa
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g7 {
		goto aa
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g8
	if g8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	ky = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[5])))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if ha == 0 {
		goto cS
	}
	kA = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, f, g9)
	a = m.M
	am = kA
cT:
	hb = 462
	if am != 0 {
		goto cU
	}
	dr = hb
	ds = 0
a0:
	goto cl
cS:
	kB = m.Env.PyObject_GetAttr(m, f, g9)
	a = m.M
	am = kB
	goto cT
cU:
	dq = Fn4211(m, al, am)
	a = m.M
	if dq == 0 {
		dr = hb
		ds = am
		goto a0
	}
	hc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hc {
		goto a1
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hd
	if hd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a1:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		he = 0
		hk = he
		hl = 462
		hm = al
		hn = he
		ho = dq
		goto aK
	}
	hf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hf {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hf + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = dq
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = f
	hg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hg <= ce {
		goto a2
	}
	if ce <= hg>>1 {
		goto a2
	}
	hh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hh {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = hh + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ce + 1
	kC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kC+ce<<2))) = B
cX:
	hi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hi {
		E = be
		v = l
		w = k
		s = f
		j = al
		goto t
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hj
	if hj != 0 {
		E = be
		v = l
		w = k
		s = f
		j = al
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	E = be
	v = l
	w = k
	s = f
	j = al
	goto t
a2:
	kD = m.Env.PyList_Append(m, c, B)
	a = m.M
	if kD != -1 {
		goto cX
	}
	dr = 462
	ds = B
	goto a0
cj:
	ht = 102944
	goto ck
}
func Fn8009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, fN, b, ag, a9, ba, bN, bb, bO, bc, bP, bd, bQ, be, bR, bf int32
	var bS, bg, bT, bh, bU, bi, bV, fO, fP, fQ, fR, bj, bW, fS, fT, bX int32
	var fU, fV, fW, fX, bY, fY, fZ, f0, f1, bZ, f2, f3, f4, f5, b0, f6 int32
	var f7, f8, f9, b1, ga, gb, b2, gc, av, b3, aw, gd, bk, ge, bl, b4 int32
	var bm, b5, bn, b6, bo, b7, bp, b8, bq, b9, br, ca, bs, cb, bt, cc int32
	var gf, gg, bu, cd, gh, gi, ce, gj, gk, gl, gm, cf, gn, gp, gq, gr int32
	var cg, gs, gt, gu, gv, ch, gw, gx, gy, gz, ci, gA, gB, cj, gC, ax int32
	var ck, ah, gD, cl, cm, gE, gF, gG, f, ay, q, cn, gH, co, ai, c int32
	var E, cp, gI, cq, gJ, cr, gK, gL, cs, ct, gM, cu, gN, cv, gO, gP int32
	var cw, cx, gQ, cy, gR, cz, gS, gT, cA, az, gU, cB, gV, bv, gW, aj int32
	var cC, cD, gX, gY, gZ, g0, g1, cE, r, g2, g3, g4, g5, cF, g6, cG int32
	var cH, cI, cJ, bw, K, g7, g8, bx, by, cK, cL, cM, cN, cO, L, ak int32
	var cP, N, cQ, cR, cS, cT, cU, cV, g9, ha, bz, g, cW, cX, hb, hc int32
	var hd, he, cY, hf, cZ, F, c0, hg, bA, c1, hh, hi, O, hj, c2, hk int32
	var c3, hl, d, hm, c4, hn, c5, ho, hp, c6, c7, hq, c8, hr, c9, hs int32
	var ht, da, db, dc, hu, hv, bB, aA, dd, de, df, dg, hw, dh, hx, di int32
	var hy, hz, y, hA, dj, hB, dk, hC, hD, i, bC, dl, dm, hE, dn, hF int32
	var do, bD, hG, hH, dp, hI, hJ, hK, hL, dq, aB, dr, ds, dt, du, hM int32
	var dv, hN, dw, hO, hP, P, dx, dy, hQ, dz, dA, hR, bE, hS, al, dB int32
	var dC, hT, hU, hV, dD, s, hW, dE, hX, dF, hY, hZ, Q, dG, h0, h1 int32
	var bF, bG, dH, dI, dJ, dK, dL, R, dM, am, e, dN, dO, dP, dQ, dR int32
	var dS, dT, h2, dU, h3, dV, h4, h5, G, aC, dW, dX, dY, S, h6, dZ int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, aD, ij, d0, ik, il int32
	var im, in, io, ip, iq, ir, is, it, iu, aE, o, iv, d1, iw, d2, ix int32
	var iy, h, bH, iz, d3, d4, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, aF, iL, bI, d5, d6, A, d7, iM, iN, d8, iO, iP, d9, ea, eb int32
	var ec, ed, aG, ee, ef, eg, eh, t, bJ, iQ, ei, iR, iS, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, aH, z, i2, i3, ej, i4, i5, ek, el, em int32
	var en, eo, aI, ep, eq, er, es, et, eu, u, i6, ev, i7, ew, i8, i9 int32
	var p, ex, ey, ez, ja, jb, aJ, eA, bK, eB, eC, eD, eE, eF, H, I int32
	var jc, eG, jd, eH, je, jf, eI, jg, eJ, jh, ji, aK, eK, eL, eM, eN int32
	var eO, eP, eQ, B, C, D, eR, eS, bL, T, U, J, V, W, eT, eU int32
	var X, Y, Z, aa, ab, eV, eW, an, ao, ap, aq, aL, aM, aN, aO, eX int32
	var eY, eZ, e0, e1, e2, ar, as, at, e3, v, w, x, j, k, l, n int32
	var e4, ac, ad, ae, af, e5, e6, e7, e8, e9, fa, aP, fb, fc, aQ, fd int32
	var fe, aR, ff, fg, aS, fh, fi, aT, fj, fk, aU, fl, fm, aV, fn, fo int32
	var aW, fp, fq, aX, fr, fs, ft, aY, jj, jk, jl, aZ, fu, fv, a0, fw int32
	var fx, a1, fy, fz, a2, fA, fB, a3, fC, fD, a4, fE, fF, a5, fG, fH int32
	var a6, fI, fJ, a7, fK, fL, fM, au int32
	var a8, jm, jn, jo, jp, jq int64
	_, _, _ = gD, gG, jl
	bM = 0
	fN = m.G0
	b = fN - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	ag = m.G1
	jm = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jq
	if l3 == bM {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto n
	}
	if a9 == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 21592
	gD = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aV
	}
	cl = ah + 4913
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	if l2 < 2 {
		goto aX
	}
	cm = 9
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	gE = m.G15
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, ah+102398, b)
	a = m.M
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fw {
		goto o
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fx
	if fx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a1 == 0 {
		goto p
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fy {
		goto p
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fz
	if fz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a2 == 0 {
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fA {
		goto q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fB
	if fB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a3 == 0 {
		goto r
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fC {
		goto r
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fD
	if fD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a4 == 0 {
		goto s
	}
	fE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fE {
		goto s
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fF
	if fF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a5 == 0 {
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fG {
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fH
	if fH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a6 == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a7 == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
v:
	fM = m.G1
	Fn7741(m, fM+76847, 327, fM+1683)
	a = m.M
	au = 0
j:
	m.G0 = b + 160
	return au
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fu {
		goto i
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv
	if fv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY + 21592
	jj = m.G15
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, aY+102398, b+32)
	a = m.M
	goto n
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	co = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cp + 1
aZ:
	gI = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[41])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(gJ)+76))
	if cr == 0 {
		goto a0
	}
	gK = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, c, cq, ai)
	a = m.M
	cs = gK
a1:
	ct = 0
	if ct <= cs {
		goto a2
	}
	v = 0
	w = E
	x = 338
b:
	j = v
	k = 0
	l = w
	n = x
a:
	e4 = m.G1
	Fn7741(m, e4+76847, n, e4+1683)
	a = m.M
	ac = j
	ad = k
	ae = l
	af = ct
W:
	if ad == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if ac == 0 {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e9 {
		goto y
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fa
	if fa != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aP == 0 {
		goto z
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fb {
		goto z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fc
	if fc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		goto A
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fd {
		goto A
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fe
	if fe != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR == 0 {
		goto B
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ff {
		goto B
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fg
	if fg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aS == 0 {
		goto C
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fh {
		goto C
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fi
	if fi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aT == 0 {
		goto D
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fj {
		goto D
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fk
	if fk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto E
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fl {
		goto E
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fm
	if fm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aV == 0 {
		goto F
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fn {
		goto F
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fo
	if fo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW == 0 {
		goto G
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fp {
		goto G
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fq
	if fq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
G:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aX == 0 {
		au = af
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fr {
		au = af
		goto j
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fs
	if fs != 0 {
		au = af
		goto j
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	au = af
	goto j
L:
	switch l2 + -2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto a3
	default:
		goto aU
	}
M:
	fO = m.G1
	fP = Fn7951(m, l3, l1+l2<<2, b+64, b+112, l2, a9, fO+78734)
	a = m.M
	if fP < 0 {
		goto n
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fQ != 0 {
		goto a4
	}
	fR = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[39])))
	bW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
a4:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if fS != 0 {
		goto a6
	}
	fT = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < bX {
		goto a7
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = bX + 1
a7:
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fV
a6:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fW != 0 {
		goto a8
	}
	fX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < bY {
		goto a9
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(fY))) = bY + 1
a9:
	fZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fZ
a8:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if f0 != 0 {
		goto ba
	}
	f1 = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < bZ {
		goto bb
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = bZ + 1
bb:
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f3
ba:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f4 != 0 {
		goto bc
	}
	f5 = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < b0 {
		goto bd
	}
	f6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f6))) = b0 + 1
bd:
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f7
bc:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if f8 != 0 {
		goto be
	}
	f9 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < b1 {
		goto bf
	}
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(ga))) = b1 + 1
bf:
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gb
be:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b2 != 0 {
		aw = b2
		goto bg
	}
	gc = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[40])))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b3 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = av
	aw = av
bg:
	if 1 < uint32(l2) {
		f = aw
		goto d
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if gd == 0 {
		ft = l2
		goto V
	}
	bk = l2 + 1
	if bk == 2 {
		f = aw
		goto d
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b+112+bk<<2)))
	if ge == 0 {
		ft = bk
		goto V
	}
	f = aw
	goto d
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bV {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bV + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	goto M
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bU + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	goto N
P:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bT {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bT + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	goto O
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bS {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bS + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	goto P
R:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bR {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bR + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	goto Q
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bQ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bd
	goto R
T:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bP {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bP + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	goto S
U:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bO + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bb
	goto T
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bN {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bN + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	goto U
X:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cb {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cb + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cc {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cc + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	gf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gf != 0 {
		goto bt
	}
	gg = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[39])))
	cd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cd {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cd + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
bt:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gh != 0 {
		goto bv
	}
	gi = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < ce {
		goto bw
	}
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(gj))) = ce + 1
bw:
	gk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gk
bv:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gl != 0 {
		goto bx
	}
	gm = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < cf {
		goto by
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = cf + 1
by:
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gp
bx:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gq != 0 {
		goto bz
	}
	gr = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < cg {
		goto bA
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = cg + 1
bA:
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gt
bz:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gu != 0 {
		goto bB
	}
	gv = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ch {
		goto bC
	}
	gw = m.G5
	*(*int32)(unsafe.Add(a, uint32(gw))) = ch + 1
bC:
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gx
bB:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gy != 0 {
		goto bD
	}
	gz = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < ci {
		goto bE
	}
	gA = m.G5
	*(*int32)(unsafe.Add(a, uint32(gA))) = ci + 1
bE:
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gB
bD:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cj != 0 {
		f = cj
		goto d
	}
	gC = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[40])))
	ck = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ck {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ck + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	f = ax
	goto d
Y:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ca {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ca + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	goto X
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b9 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b9 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	goto Y
aa:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b8 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b8 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	goto Z
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b7 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b7 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	goto aa
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b6 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b6 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	goto ab
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b5 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b5 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
	goto ac
a3:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b4 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b4 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bl
	goto ad
aV:
	cl = ah + 5666
	goto aW
aX:
	cm = 2
	goto aY
a0:
	gL = m.Env.PyObject_SetAttr(m, c, cq, ai)
	a = m.M
	cs = gL
	goto a1
a2:
	gM = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[42])))
	gN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(gN)+76))
	if cv == 0 {
		goto bN
	}
	gO = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, c, cu, co)
	a = m.M
	cw = gO
bO:
	cx = 0
	if cx <= cw {
		goto bP
	}
	v = cx
	w = E
	x = 339
	goto b
bN:
	gP = m.Env.PyObject_SetAttr(m, c, cu, co)
	a = m.M
	cw = gP
	goto bO
bP:
	gQ = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[43])))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gR)+76))
	if cz == 0 {
		goto bQ
	}
	gS = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, c, cy, q)
	a = m.M
	cA = gS
bR:
	az = 0
	if az <= cA {
		goto bS
	}
	j = 0
	k = az
	l = E
	n = 340
	goto a
bQ:
	gT = m.Env.PyObject_SetAttr(m, c, cy, q)
	a = m.M
	cA = gT
	goto bR
bS:
	gU = m.G5
	if E != gU {
		d = E
		goto ae
	}
	cB = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[50])))
	bv = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[55])))
	gW = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bv, gW)
	a = m.M
	if aj == 0 {
		goto bT
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cC {
		r = aj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cC + 1
	r = aj
af:
	g2 = m.G23
	if q == g2 {
		goto ag
	}
	g3 = m.G24
	if q == g3 {
		goto ag
	}
	g4 = m.G5
	if q != g4 {
		goto bU
	}
ag:
	g5 = m.G23
	cG = base.B2i32(q == g5)
bV:
	if cG == 0 {
		goto bW
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if cH < 1073741824 {
		cJ = cH
		bw = q
		goto ah
	}
	K = q
ai:
	g7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g8 = m.G28
	if g7 == g8 {
		goto bX
	}
	cO = b + 68
	L = 0
	ak = r
	cP = -2147483647
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	N = Fn7732(m, ak, cO, cP)
	a = m.M
	if L == 0 {
		goto H
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto H
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		goto aj
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	cU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cV
	if cV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ak:
	g9 = m.G5
	if N != 0 {
		goto bZ
	}
	v = 0
	w = g9
	x = 342
	goto b
al:
	j = 0
	k = az
	l = e3
	n = 342
	goto a
e:
	j = 0
	k = ar
	l = as
	n = at
	goto a
am:
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	ar = eZ
	as = e0
	at = e1
	goto e
an:
	eX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eX {
		ar = aL
		as = aM
		at = aN
		goto e
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eY
	if eY != 0 {
		ar = aL
		as = aM
		at = aN
		goto e
	}
	eZ = aL
	e0 = aM
	e1 = aN
	e2 = aO
	goto am
k:
	if aq == 0 {
		ar = an
		as = ao
		at = ap
		goto e
	}
	aL = an
	aM = ao
	aN = ap
	aO = aq
	goto an
l:
	eV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eV {
		an = X
		ao = Y
		ap = Z
		aq = aa
		goto k
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eW
	if eW != 0 {
		an = X
		ao = Y
		ap = Z
		aq = aa
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	an = X
	ao = Y
	ap = Z
	aq = aa
	goto k
f:
	eT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eT {
		goto ao
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eU
	if eU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ao:
	if W == 0 {
		an = T
		ao = d
		ap = U
		aq = V
		goto k
	}
	X = T
	Y = d
	Z = U
	aa = V
	ab = W
	goto l
c:
	eR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eR {
		ar = az
		as = B
		at = C
		goto e
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	bL = 0
	if eS != 0 {
		j = bL
		k = bL
		l = B
		n = C
		goto a
	}
	eZ = bL
	e0 = B
	e1 = C
	e2 = D
	goto am
ae:
	hm = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[44])))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(hn)+76))
	if c5 == 0 {
		goto b0
	}
	ho = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, c, c4, d)
	a = m.M
	c6 = ho
b1:
	c7 = 0
	if c7 <= c6 {
		goto b2
	}
	v = c7
	w = d
	x = 343
	goto b
bT:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto b3
	}
	gX = m.G17
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.G5
	g0 = m.Env.PyErr_GivenExceptionMatches(m, cD, gY)
	a = m.M
	if g0 == 0 {
		e3 = gZ
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	g1 = m.G5
	cE = Fn7748(m, bv)
	a = m.M
	if cE == 0 {
		e3 = g1
		goto al
	}
	r = cE
	goto af
bU:
	cF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	g6 = m.G5
	if 0 <= cF {
		cG = cF
		goto bV
	}
	B = g6
	C = 342
	D = r
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cJ + 1
	K = bw
	goto ai
bW:
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		K = ai
		goto ai
	}
	cJ = cI
	bw = ai
	goto ah
bX:
	bx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	by = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cK {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cK + 1
b4:
	cL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cL {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cL + 1
b5:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto ap
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	cO = b + 64
	L = by
	ak = bx
	cP = 2
	goto bY
bZ:
	ha = m.G5
	bz = 0
	g = Fn7959(m, N, bz, bz)
	a = m.M
	if g == 0 {
		X = 0
		Y = ha
		Z = 342
		aa = bz
		ab = N
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cW {
		goto aq
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cX
	if cX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	hb = m.G23
	if g == hb {
		goto ar
	}
	hc = m.G24
	if g == hc {
		goto ar
	}
	hd = m.G5
	if g != hd {
		goto b6
	}
ar:
	he = m.G23
	cZ = base.B2i32(g == he)
b7:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if cZ != 0 {
		goto b8
	}
	if 1073741823 < F {
		goto as
	}
	c0 = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	hg = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[56])))
	c1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c1 {
		O = bA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c1 + 1
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[56])))
	O = hi
g:
	hj = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < c2 {
		goto at
	}
	hk = m.G5
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = c3
	if c3 != 0 {
		goto at
	}
	hl = m.G5
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
at:
	d = O
	goto ae
b6:
	cY = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	hf = m.G5
	if 0 <= cY {
		cZ = cY
		goto b7
	}
	B = hf
	C = 342
	D = g
	goto c
b8:
	if 1073741823 < F {
		O = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
	if F == 1073741823 {
		O = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		O = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	O = g
	goto g
b0:
	hp = m.Env.PyObject_SetAttr(m, c, c4, d)
	a = m.M
	c6 = hp
	goto b1
b2:
	hq = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[45])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if c9 == 0 {
		goto b9
	}
	hs = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, c, c8, cn)
	a = m.M
	da = hs
ca:
	db = 0
	if db <= da {
		goto cb
	}
	v = db
	w = d
	x = 344
	goto b
b9:
	ht = m.Env.PyObject_SetAttr(m, c, c8, cn)
	a = m.M
	da = ht
	goto ca
cb:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gH
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bB = 0
	aA = m.Env.PyObject_VectorcallMethod(m, hv, b+64, int32(-2147483646), bB)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto au
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if aA == 0 {
		v = bB
		w = d
		x = 345
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < df {
		goto av
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dg
	if dg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	hw = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[47])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if di == 0 {
		goto cd
	}
	hy = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	y = hy
ce:
	if y != 0 {
		goto cf
	}
	v = bB
	w = d
	x = 346
	goto b
cd:
	hz = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	y = hz
	goto ce
cf:
	hA = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[48])))
	hB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if dk == 0 {
		goto cg
	}
	hC = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, y, dj)
	a = m.M
	i = hC
ch:
	if i != 0 {
		goto ci
	}
	bC = 0
	T = bC
	U = 346
	J = y
	V = bC
	W = bC
	goto f
cg:
	hD = m.Env.PyObject_GetAttr(m, y, dj)
	a = m.M
	i = hD
	goto ch
ci:
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dl {
		goto aw
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dm
	if dm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	hE = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[49])))
	hF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hF)+64))
	if do == 0 {
		goto cj
	}
	bD = 346
	hG = m.G1
	hH = m.Env.Py_EnterRecursiveCall(m, hG+10679)
	a = m.M
	if hH != 0 {
		B = d
		C = bD
		D = i
		goto c
	}
	dp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, i, dn, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dp != 0 {
		aB = dp
		goto ax
	}
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI != 0 {
		B = d
		C = bD
		D = i
		goto c
	}
	hJ = m.G1
	hK = m.G16
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	m.Env.PyErr_SetString(m, hL, hJ+42561)
	a = m.M
	B = d
	C = bD
	D = i
	goto c
ax:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto ay
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	dt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dt {
		goto az
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = du
	if du != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	hM = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[43])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if dw == 0 {
		goto ck
	}
	hO = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, c, dv)
	a = m.M
	P = hO
cl:
	if P != 0 {
		goto cm
	}
	v = 0
	w = d
	x = 347
	goto b
cj:
	dq = m.Env.PyObject_Call(m, i, dn, int32(0))
	a = m.M
	if dq != 0 {
		aB = dq
		goto ax
	}
	B = d
	C = 346
	D = i
	goto c
ck:
	hP = m.Env.PyObject_GetAttr(m, c, dv)
	a = m.M
	P = hP
	goto cl
cm:
	dx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dx {
		goto aA
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dy
	if dy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	hQ = m.G5
	if P != hQ {
		goto cn
	}
	dz = 0
	H = dz
	I = dz
I:
	jc = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[57])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jd)+76))
	if eH == 0 {
		goto co
	}
	je = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, ay)
	a = m.M
	eI = je
cp:
	if 0 <= eI {
		goto cq
	}
	j = H
	k = I
	l = d
	n = 354
	goto a
aB:
	v = 0
	w = d
	x = 348
	goto b
cn:
	dA = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[50])))
	bE = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[51])))
	hS = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bE, hS)
	a = m.M
	if al == 0 {
		goto cr
	}
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dB {
		s = al
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dB + 1
	s = al
aC:
	hW = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[43])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if dF == 0 {
		goto cs
	}
	hY = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	Q = hY
ct:
	if Q != 0 {
		goto cu
	}
	dG = 0
	X = dG
	Y = d
	Z = 348
	aa = dG
	ab = s
	goto l
cr:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto cv
	}
	hT = m.G17
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dC, hU)
	a = m.M
	if hV == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	dD = Fn7748(m, bE)
	a = m.M
	if dD == 0 {
		goto aB
	}
	s = dD
	goto aC
cs:
	hZ = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	Q = hZ
	goto ct
cu:
	h0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h1 = m.G28
	if h0 == h1 {
		goto cw
	}
	dL = b + 68
	R = 0
	dM = -2147483647
	am = s
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	e = Fn7732(m, am, dL, dM)
	a = m.M
	if R == 0 {
		goto J
	}
	dN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dN {
		goto J
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dO
	if dO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	dP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dP {
		goto aD
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dQ
	if dQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	dR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dR {
		goto aE
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dS
	if dS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	dT = 0
	if e != 0 {
		goto cy
	}
	v = dT
	w = d
	x = 348
	goto b
cw:
	bF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dH {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dH + 1
cz:
	dI = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dI {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dI + 1
cA:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto aF
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aF:
	dL = b + 64
	R = bG
	dM = 2
	am = bF
	goto cx
cy:
	h2 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[43])))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dV == 0 {
		goto cB
	}
	h4 = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	G = h4
cC:
	if G != 0 {
		goto cD
	}
	j = dT
	k = e
	l = d
	n = 349
	goto a
cB:
	h5 = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	G = h5
	goto cC
cD:
	aC = 0
	dW = Fn8010(m, e, G)
	a = m.M
	if !(aC <= dW) {
		T = e
		U = 349
		J = G
		V = aC
		W = 0
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto aG
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	if dY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aG:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dW == 0 {
		goto cE
	}
	h6 = m.G11
	if S != h6 {
		goto cF
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dZ {
		t = f
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dZ + 1
	t = f
aH:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iQ = m.G11
	if bJ != iQ {
		goto cG
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ei {
		z = e
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ei + 1
	z = e
aI:
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	ej = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	i4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(z)+16))
	el = 25
	em = 31
	en = 2
	eo = 7
	aI = Fn8008(m, b+64, 3, i4+i5+19, ek<<(uint(el)%32)>>(uint(em)%32)+int32(uint32(ek)>>(uint(en)%32))&eo|(ej<<(uint(el)%32)>>(uint(em)%32)+int32(uint32(ej)>>(uint(en)%32))&eo))
	a = m.M
	if aI != 0 {
		goto cH
	}
	T = e
	U = 350
	J = t
	V = aC
	W = z
	goto f
h:
	i6 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[47])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if ew == 0 {
		goto cI
	}
	i8 = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, c, ev)
	a = m.M
	p = i8
cJ:
	ex = 353
	if p == 0 {
		j = u
		k = e
		l = d
		n = ex
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ey {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ey + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	ez = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	aJ = m.Env.PyObject_VectorcallMethod(m, jb, b+148, int32(-2147483645), int32(0))
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eA {
		goto K
	}
	bK = eA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		eC = bK
		goto cL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eB {
		goto K
	}
	eC = eB
cL:
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eD
	if eD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	if aJ == 0 {
		j = u
		k = e
		l = d
		n = ex
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eE {
		H = u
		I = e
		goto I
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eF
	if eF != 0 {
		H = u
		I = e
		goto I
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	H = u
	I = e
	goto I
aJ:
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	u = et
	goto h
cE:
	ij = m.G11
	if S != ij {
		goto cM
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d0 {
		o = f
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d0 + 1
	o = f
aK:
	iv = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[43])))
	iw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if d2 == 0 {
		goto cN
	}
	ix = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, c, d1)
	a = m.M
	h = ix
cO:
	if h != 0 {
		goto cP
	}
	aL = e
	aM = d
	aN = 352
	aO = o
	goto an
cF:
	h7 = m.G25
	if S != h7 {
		goto cQ
	}
	h8 = m.G25
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+44))
	ia = m.T0[h9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aD = ia
aL:
	if aD != 0 {
		t = aD
		goto aH
	}
	j = 0
	k = e
	l = d
	n = 350
	goto a
cQ:
	ib = m.G22
	if S == ib {
		ic = m.G22
		id = *(*int32)(unsafe.Add(a, uint32(ic)+44))
		ie = m.T0[id].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aD = ie
		goto aL
	}
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[52])))
	ii = m.Env.PyObject_Format(m, f, ih)
	a = m.M
	aD = ii
	goto aL
cM:
	ik = m.G25
	if S != ik {
		goto cR
	}
	il = m.G25
	im = *(*int32)(unsafe.Add(a, uint32(il)+44))
	in = m.T0[im].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aE = in
aM:
	if aE != 0 {
		o = aE
		goto aK
	}
	j = 0
	k = e
	l = d
	n = 352
	goto a
cR:
	io = m.G22
	if S == io {
		ip = m.G22
		iq = *(*int32)(unsafe.Add(a, uint32(ip)+44))
		ir = m.T0[iq].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aE = ir
		goto aM
	}
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[52])))
	iu = m.Env.PyObject_Format(m, f, it)
	a = m.M
	aE = iu
	goto aM
cN:
	iy = m.Env.PyObject_GetAttr(m, c, d1)
	a = m.M
	h = iy
	goto cO
cP:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iz = m.G11
	if bH != iz {
		goto cS
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d3 {
		A = h
		goto cT
	}
	d4 = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = d4
	bI = d4
	d5 = h
cU:
	if 1073741823 < bI {
		goto aN
	}
	d6 = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d6
	if d6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	A = d5
cT:
	d7 = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	d8 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	iO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ea = 25
	eb = 31
	ec = 2
	ed = 7
	aG = Fn8008(m, b+64, 4, iO+iP+13, d9<<(uint(ea)%32)>>(uint(eb)%32)+int32(uint32(d9)>>(uint(ec)%32))&ed|(d8<<(uint(ea)%32)>>(uint(eb)%32)+int32(uint32(d8)>>(uint(ec)%32))&ed))
	a = m.M
	if aG != 0 {
		goto cV
	}
	T = e
	U = 352
	J = A
	V = o
	W = 0
	goto f
cS:
	iA = m.G25
	if bH != iA {
		goto cW
	}
	iB = m.G25
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+44))
	iD = m.T0[iC].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aF = iD
aO:
	if aF != 0 {
		goto cX
	}
	X = e
	Y = d
	Z = 352
	aa = o
	ab = h
	goto l
cW:
	iE = m.G22
	if bH == iE {
		iF = m.G22
		iG = *(*int32)(unsafe.Add(a, uint32(iF)+44))
		iH = m.T0[iG].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aF = iH
		goto aO
	}
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[52])))
	iK = m.Env.PyObject_Format(m, h, iJ)
	a = m.M
	aF = iK
	goto aO
cX:
	iL = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = iL
	d5 = aF
	goto cU
cV:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto aP
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	eg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eg {
		u = aG
		goto h
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eh
	if eh != 0 {
		u = aG
		goto h
	}
	et = aG
	eu = A
	goto aJ
cG:
	iR = m.G25
	if bJ != iR {
		goto cY
	}
	iS = m.G25
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+44))
	iU = m.T0[iT].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aH = iU
aQ:
	if aH != 0 {
		z = aH
		goto aI
	}
	T = e
	U = 350
	J = t
	V = aC
	W = 0
	goto f
cY:
	iV = m.G22
	if bJ == iV {
		iW = m.G22
		iX = *(*int32)(unsafe.Add(a, uint32(iW)+44))
		iY = m.T0[iX].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		aH = iY
		goto aQ
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[52])))
	i1 = m.Env.PyObject_Format(m, e, i0)
	a = m.M
	aH = i1
	goto aQ
cH:
	ep = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ep {
		goto aR
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eq
	if eq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		u = aI
		goto h
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		u = aI
		goto h
	}
	et = aI
	eu = z
	goto aJ
cI:
	i9 = m.Env.PyObject_GetAttr(m, c, ev)
	a = m.M
	p = i9
	goto cJ
co:
	jf = m.Env.PyObject_SetAttr(m, c, eG, ay)
	a = m.M
	eI = jf
	goto cp
cq:
	jg = m.G5
	if ay == jg {
		goto m
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eJ {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eJ + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	aK = m.Env.PyObject_VectorcallMethod(m, ji, b+148, int32(-2147483646), int32(0))
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eK {
		goto aS
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eL
	if eL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	if aK != 0 {
		goto c0
	}
	j = H
	k = I
	l = d
	n = 356
	goto a
m:
	eO = m.G5
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < eP {
		ac = H
		ad = I
		ae = d
		af = eO
		goto W
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eP + 1
	ac = H
	ad = I
	ae = d
	af = eQ
	goto W
c0:
	eM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eM {
		goto m
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eN
	if eN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto m
}
func Fn8029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bc, gU, b, l, gV, gW, cR, gX, gY, gZ, cS, g0, bG, g1, aT, cT int32
	var cU, g2, g3, g4, cV, cW, y, g5, cX, bH, g6, cY, g7, g8, s, cZ int32
	var c0, g9, ha, hb, c1, c2, c3, hc, bd, bI, c4, R, hd, he, bJ, bK int32
	var c5, c6, c7, c8, az, am, c9, da, hf, an, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, bL, dl, dm, dn, ao, bM, hg, do, hh, hi, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, aU, z, S, dp, ht, hu, dq, bN int32
	var hv, dr, ds, hw, hx, hy, hz, hA, hB, hC, hD, dt, du, hE, o, be int32
	var aV, bO, hF, dv, dw, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var bf, hR, bP, bg, dx, A, ap, bQ, hS, dy, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, h3, h4, aW, T, bR, h5, h6, h7, dz, h8, h9, ia int32
	var dA, bS, bT, bU, bV, dB, aA, dC, dD, dE, dF, dG, dH, ib, ic, id int32
	var ie, dI, dJ, ig, ih, B, ii, ij, dK, dL, dM, ik, bh, bW, dN, U int32
	var il, dO, im, in, io, dP, dQ, bX, dR, ip, t, v, dS, bi, dT, iq int32
	var ir, is, bY, dU, it, iu, iv, iw, dV, bZ, ix, dW, iy, iz, aq, dX int32
	var iA, iB, iC, dY, dZ, iD, iE, b0, b1, d0, d1, d2, d3, d4, b2, d5 int32
	var aX, aY, d6, d7, d8, d9, ea, eb, ec, ed, b3, ee, ef, ar, iF, b4 int32
	var eg, iG, w, bj, C, eh, ei, iH, iI, iJ, ej, ek, iK, iL, iM, el int32
	var iN, iO, iP, iQ, iR, iS, b5, b6, em, en, eo, ep, b7, eq, aZ, er int32
	var a0, es, et, eu, ev, ew, ex, ey, ez, b8, eA, eB, eC, iT, iU, iV int32
	var a1, eD, eE, eF, eG, eH, eI, b9, eJ, eK, iW, eL, iX, eM, bk, eN int32
	var eO, ca, cb, h, i, eP, c, k, bl, iY, aB, iZ, i0, i1, i2, eQ int32
	var eR, G, eS, cc, cd, i3, i4, F, i5, eT, ce, i6, eU, i7, i8, D int32
	var eV, eW, eX, eY, i9, eZ, e0, cf, bm, e1, as, e2, e3, ja, jb, a2 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, jc, bn, fc, fd, jd, fe, je, ff int32
	var aC, fg, jf, fh, fi, fj, cg, fk, fl, fm, jg, fn, u, jh, fo, ch int32
	var ji, fp, jj, jk, r, jl, jm, jn, jo, fq, jp, bo, ci, fr, fs, ft int32
	var fu, a3, jq, fv, cj, ck, cl, jr, js, cm, fw, jt, ju, jv, cn, jw int32
	var jx, jy, co, jz, jA, aD, fx, n, fy, fz, fA, fB, jB, jC, jD, jE int32
	var fC, fD, at, fE, p, a4, jF, j, fF, jG, jH, jI, cp, jJ, jK, jL int32
	var fG, jM, jN, jO, fH, jP, a5, cq, jQ, fI, cr, fJ, fK, fL, fM, a6 int32
	var fN, cs, ct, cu, jR, jS, cv, fO, jT, cw, jU, jV, jW, fP, jX, jY int32
	var jZ, j0, j1, fQ, j2, j3, fR, j4, j5, j6, j7, j8, j9, fS, ka, kb int32
	var kc, fT, kd, ke, kf, fU, q, kg, kh, ki, a7, fV, fW, kj, kk, aE int32
	var fX, fY, aF, au, cx, V, cy, fZ, f0, cz, f1, kl, x, bp, E, f2 int32
	var f3, km, kn, ko, f4, kp, kq, kr, ks, f5, kt, ku, kv, kw, kx, ky int32
	var a8, a9, f6, f7, cA, cB, f8, f9, bq, br, W, av, ba, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, cC, gk, gl, bs, gm, gn, aG, aw, gp int32
	var gq, kz, gr, gs, gt, gu, gv, gw, X, Y, Z, aa, ab, ac, ad, bt int32
	var bu, bv, bw, bx, gx, gy, gz, gA, gB, gC, gD, cD, cE, cF, cG, cH int32
	var cI, cJ, gE, H, I, J, K, L, N, O, P, Q, gF, gG, by, bz int32
	var bA, bB, bC, bD, ax, bE, gH, gI, cK, cL, cM, cN, cO, cP, cQ, ae int32
	var af, ag, ah, ai, aj, ak, gJ, gK, aH, aI, aJ, aK, aL, al, gL, gM int32
	var aM, aN, aO, aP, aQ, gN, gO, d, f, e, g, kA, gP, bb, bF, ay int32
	var kB, gQ, gR int32
	var kC, kD, gS, gT int64
	var kE, kF, kG, aR, aS float64
	bc = 0
	gU = m.G0
	b = gU - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gV {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto aS
	case 4:
		goto aT
	case 5:
		goto aU
	default:
		gQ = b
		gR = bc
	}
aV:
	m.G0 = gQ + 48
	return gR
h:
	kB = *(*int32)(unsafe.Add(a, uint32(ay)+44))
	gQ = ay
	gR = kB
	goto aV
n:
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = -1
	Fn7754(m, bb)
	a = m.M
	ay = bF
	goto h
a:
	kA = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if kA == 0 {
		bb = d
		bF = e
		goto n
	}
	Fn7981(m, 0)
	a = m.M
	gP = m.G1
	Fn7741(m, gP+60613, g, gP+1683)
	a = m.M
	bb = d
	bF = e
	goto n
o:
	gN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gN {
		d = aM
		f = aN
		e = aO
		g = aP
		goto a
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gO
	if gO != 0 {
		d = aM
		f = aN
		e = aO
		g = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	d = aM
	f = aN
	e = aO
	g = aP
	goto a
j:
	if al == 0 {
		goto s
	}
	gL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gL {
		goto s
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gM
	if gM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if aL == 0 {
		d = aH
		f = aI
		e = aJ
		g = aK
		goto a
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
	goto o
i:
	gJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gJ {
		aH = ae
		aI = af
		aJ = ag
		aK = ai
		aL = aj
		al = ak
		goto j
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gK
	if gK != 0 {
		aH = ae
		aI = af
		aJ = ag
		aK = ai
		aL = aj
		al = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aH = ae
	aI = af
	aJ = ag
	aK = ai
	aL = aj
	al = ak
	goto j
P:
	if cN == 0 {
		aH = cK
		aI = cL
		aJ = cM
		aK = cO
		aL = cP
		al = cQ
		goto j
	}
	ae = cK
	af = cL
	ag = cM
	ah = cN
	ai = cO
	aj = cP
	ak = cQ
	goto i
p:
	if ax == 0 {
		goto t
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gH {
		goto t
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gI
	if gI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	cK = by
	cL = bz
	cM = bA
	cN = bB
	cO = bC
	cP = bD
	cQ = bE
	goto P
e:
	gF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gF {
		by = H
		bz = I
		bA = J
		bB = K
		bC = L
		bD = N
		ax = P
		bE = Q
		goto p
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gG
	if gG != 0 {
		by = H
		bz = I
		bA = J
		bB = K
		bC = L
		bD = N
		ax = P
		bE = Q
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	by = H
	bz = I
	bA = J
	bB = K
	bC = L
	bD = N
	ax = P
	bE = Q
	goto p
u:
	gE = 0
	H = cD
	I = cE
	J = cF
	K = cG
	L = cH
	N = gE
	O = cI
	P = cJ
	Q = gE
	goto e
Q:
	cD = gy
	cE = gz
	cF = gA
	cG = 0
	cH = gB
	cI = gC
	cJ = gD
	goto u
q:
	gx = 0
	H = l0
	I = l1
	J = b
	K = gx
	L = bu
	N = gx
	O = bv
	P = bw
	Q = bx
	goto e
f:
	bt = 0
	if ad == bt {
		cK = X
		cL = Y
		cM = Z
		cN = aa
		cO = ab
		cP = ac
		cQ = bt
		goto P
	}
	H = X
	I = Y
	J = Z
	K = aa
	L = ab
	N = ac
	O = ad
	P = bt
	Q = bt
	goto e
R:
	gw = 0
	X = gr
	Y = gs
	Z = gt
	aa = gw
	ab = gu
	ac = gw
	ad = gv
	goto f
k:
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw)+44)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < gq {
		bb = aG
		bF = aw
		goto n
	}
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(kz))) = gq + 1
	bb = aG
	bF = aw
	goto n
v:
	h = l0
	i = l1
	eP = l2
	c = b
	k = l
	bl = ca
	iY = b + 12
	aB = cb
w:
	switch bl {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	jw = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bl = 0
	aB = jw
	goto w
aY:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bk == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eN {
		goto x
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eO
	if eO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ay = b
	goto h
S:
	iW = m.G23
	eL = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < eL {
		goto aZ
	}
	iX = m.G23
	*(*int32)(unsafe.Add(a, uint32(iX))) = eL + 1
aZ:
	eM = m.G23
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = eM
	ca = 0
	cb = eM
	goto v
a0:
	eC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eC {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC + 1
a1:
	iT = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iT
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	a1 = m.Env.PyObject_VectorcallMethod(m, iV, b+8, int32(-2147483646), int32(0))
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
T:
	eF = 491
	if a1 == 0 {
		d = l0
		f = l1
		e = b
		g = eF
		goto a
	}
	eG = Fn7980(m, l0, a1, b+44)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eH {
		goto U
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eI
	if eI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
U:
	if eG == 1 {
		goto aY
	}
	if eG != 0 {
		d = l0
		f = l1
		e = b
		g = eF
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eJ {
		goto V
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = eK
	if eK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto S
a2:
	eh = 0
	ei = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[62])))
	iI = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[63])))
	iJ = m.Env.PyDict_SetItem(m, C, iH, iI)
	a = m.M
	if iJ < eh {
		X = l0
		Y = l1
		Z = b
		aa = eh
		ab = bj
		ac = C
		ad = w
		goto f
	}
	ej = 0
	ek = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[64])))
	iL = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[65])))
	iM = m.Env.PyDict_SetItem(m, C, iK, iL)
	a = m.M
	if iM < ej {
		X = l0
		Y = l1
		Z = b
		aa = ej
		ab = bj
		ac = C
		ad = w
		goto f
	}
	el = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[66])))
	iP = m.G24
	iQ = m.Env.PyDict_SetItem(m, C, iO, iP)
	a = m.M
	if iQ < el {
		X = l0
		Y = l1
		Z = b
		aa = el
		ab = bj
		ac = C
		ad = w
		goto f
	}
	iR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iS = m.G28
	if iR == iS {
		goto a3
	}
	b7 = 0
	eq = b + 12
	aZ = w
	er = -2147483647
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	a0 = Fn7732(m, aZ, eq, er)
	a = m.M
	Fn7703(m, b7)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	eu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eu {
		goto X
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ev
	if ev != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
X:
	ew = 489
	if a0 == 0 {
		d = l0
		f = l1
		e = b
		g = ew
		goto a
	}
	ex = Fn7980(m, l0, a0, b+44)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ey {
		goto Y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ez
	if ez != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Y:
	if ex == 1 {
		goto a5
	}
	if ex != 0 {
		d = l0
		f = l1
		e = b
		g = ew
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eA = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eA {
		aG = l0
		aw = b
		goto k
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = eB
	if eB != 0 {
		aG = l0
		aw = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	aG = l0
	aw = b
	goto k
a6:
	Fn7765(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ay = b
	goto h
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(l)+16))
	iF = m.G5
	if ar != iF {
		goto a0
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	eg = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eg {
		w = b4
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eg + 1
	iG = *(*int32)(unsafe.Add(a, uint32(l)+36))
	w = iG
a7:
	bj = 489
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto a2
	}
	gr = l0
	gs = l1
	gt = b
	gu = bj
	gv = w
	goto R
y:
	g5 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[67])))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+32))
	g6 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if cY == 0 {
		goto a8
	}
	g7 = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, bH, cX)
	a = m.M
	s = g7
a9:
	cZ = 484
	if s != 0 {
		goto ba
	}
	c0 = 0
	ae = l0
	af = l1
	ag = b
	ah = y
	ai = cZ
	aj = c0
	ak = c0
	goto i
aU:
	if l2 != 0 {
		goto bb
	}
	d = l0
	f = l1
	e = b
	g = 497
	goto a
aT:
	if l2 != 0 {
		goto bc
	}
	d = l0
	f = l1
	e = b
	g = 494
	goto a
aS:
	if l2 != 0 {
		goto S
	}
	d = l0
	f = l1
	e = b
	g = 491
	goto a
aR:
	if l2 != 0 {
		aG = l0
		aw = b
		goto k
	}
	d = l0
	f = l1
	e = b
	g = 489
	goto a
aQ:
	if l2 != 0 {
		goto Z
	}
	d = l0
	f = l1
	e = b
	g = 487
	goto a
aP:
	gW = m.G5
	if l2 == gW {
		goto bd
	}
	cR = 476
	if l2 == 0 {
		d = l0
		f = l1
		e = b
		g = cR
		goto a
	}
	gX = m.G1
	gY = m.G15
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+56199)
	a = m.M
	d = l0
	f = l1
	e = b
	g = cR
	goto a
bd:
	cS = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[50])))
	bG = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[68])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bG, g1)
	a = m.M
	if aT == 0 {
		goto be
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cT {
		y = aT
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cT + 1
	y = aT
	goto y
be:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto aa
	}
	g2 = m.G17
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, cU, g3)
	a = m.M
	if g4 != 0 {
		goto bf
	}
	d = l0
	f = l1
	e = b
	g = 484
	goto a
aa:
	cV = Fn7748(m, bG)
	a = m.M
	if cV != 0 {
		y = cV
		goto y
	}
	d = l0
	f = l1
	e = b
	g = 484
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bc:
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cW + 1
bg:
	ca = 1
	cb = bc
	goto v
bb:
	ca = 2
	cb = bc
	goto v
a8:
	g8 = m.Env.PyObject_GetAttr(m, bH, cX)
	a = m.M
	s = g8
	goto a9
ba:
	g9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ha = m.G12
	if g9 != ha {
		goto ab
	}
	hb = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, s)
	a = m.M
	if hb == 0 {
		goto ab
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c1 <= 1073741823 {
		goto bh
	}
	R = s
z:
	hd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	he = m.G28
	if hd == he {
		goto bi
	}
	az = y
	am = 0
	c9 = b + 20
	da = -2147483648
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	hf = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[69])))
	if an == 0 {
		dl = az
		dm = R
		dn = am
		goto bk
	}
	db = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < db {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = db + 1
bl:
	dc = m.Env.PyObject_Vectorcall(m, az, c9, da, an)
	a = m.M
	if am == 0 {
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dd {
		goto A
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = de
	if de != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	dh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dh {
		goto ad
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = di
	if di != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	dj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dj {
		goto ae
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dk
	if dk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ae:
	if dc != 0 {
		goto bm
	}
	bL = 0
	dl = bL
	dm = bL
	dn = bL
bk:
	by = l0
	bz = l1
	bA = b
	bB = dl
	bC = 484
	bD = dm
	ax = dn
	bE = 0
	goto p
af:
	if 1073741823 < bI {
		R = bd
		goto z
	}
	c4 = bI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		R = bd
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	R = bd
	goto z
ab:
	c3 = m.Env.PySequence_List(m, s)
	a = m.M
	if c3 != 0 {
		goto bn
	}
	ae = l0
	af = l1
	ag = b
	ah = y
	ai = cZ
	aj = 0
	ak = s
	goto i
bh:
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	bd = s
	bI = c2
	goto af
bn:
	hc = *(*int32)(unsafe.Add(a, uint32(s)))
	bd = c3
	bI = hc
	goto af
bi:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < c5 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = c5 + 1
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c6 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c6 + 1
bp:
	c7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	az = bJ
	am = bK
	c9 = b + 16
	da = 1
	goto bj
bm:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = dc
	ao = *(*int32)(unsafe.Add(a, uint32(l)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hg = m.G11
	if bM != hg {
		goto bq
	}
	do = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < do {
		z = ao
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = do + 1
	hh = *(*int32)(unsafe.Add(a, uint32(l)+40))
	aU = hh
B:
	if aU != 0 {
		z = aU
		goto ah
	}
	d = l0
	f = l1
	e = b
	g = 485
	goto a
ah:
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ht = m.G25
	hu = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[70])))
	if dp != ht {
		goto br
	}
	bN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bN&1 == 0 {
		goto bs
	}
	hv = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	o = hv
l:
	be = 485
	aV = 0
	if o == aV {
		gy = l0
		gz = l1
		gA = b
		gB = be
		gC = z
		gD = aV
		goto Q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hF = m.G11
	if bO != hF {
		goto bt
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if dv <= 1073741823 {
		goto bu
	}
	A = o
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hS = m.G11
	if bQ != hS {
		goto bv
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		T = ap
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy + 1
	hT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aW = hT
D:
	if aW == 0 {
		bu = be
		bv = z
		bw = aV
		bx = A
		goto q
	}
	T = aW
bw:
	bR = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	dz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	h8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bS = 25
	bT = 31
	bU = 2
	bV = 7
	dB = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aA = Fn8008(m, b+16, 6, h8+h9+ia+8, dA<<(uint(bS)%32)>>(uint(bT)%32)+int32(uint32(dA)>>(uint(bU)%32))&bV|(dz<<(uint(bS)%32)>>(uint(bT)%32)+int32(uint32(dz)>>(uint(bU)%32))&bV)|(dB<<(uint(bS)%32)>>(uint(bT)%32)+int32(uint32(dB)>>(uint(bU)%32))&bV))
	a = m.M
	if aA != 0 {
		goto bx
	}
	H = l0
	I = l1
	J = b
	K = T
	L = be
	N = 0
	O = z
	P = aV
	Q = A
	goto e
bq:
	hi = m.G25
	if bM == hi {
		hj = m.G25
		hk = *(*int32)(unsafe.Add(a, uint32(hj)+44))
		hl = m.T0[hk].(func(*base.Module, int32) int32)(m, ao)
		a = m.M
		aU = hl
		goto B
	}
	hm = m.G22
	if bM == hm {
		hn = m.G22
		ho = *(*int32)(unsafe.Add(a, uint32(hn)+44))
		hp = m.T0[ho].(func(*base.Module, int32) int32)(m, ao)
		a = m.M
		aU = hp
		goto B
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[52])))
	hs = m.Env.PyObject_Format(m, ao, hr)
	a = m.M
	aU = hs
	goto B
by:
	dt = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if dr != 0 {
		goto bz
	}
	du = dt
bA:
	hE = m.Env.PyLong_FromLong(m, du+-1)
	a = m.M
	o = hE
	goto l
br:
	hB = m.G22
	if dp != hB {
		goto bB
	}
	kE = *(*float64)(unsafe.Add(a, uint32(S)+8))
	hC = m.Env.PyFloat_FromDouble(m, base.F64_add(kE, float64(-1)))
	a = m.M
	o = hC
	goto l
bs:
	dr = bN & 2
	ds = int32(uint32(bN) >> 3)
	if ds == 1 {
		goto by
	}
	if ds != 2 {
		goto bC
	}
	kC = int64(*(*uint32)(unsafe.Add(a, uint32(S)+16)))
	kD = int64(*(*uint32)(unsafe.Add(a, uint32(S)+12)))
	gS = kC<<30 | kD
	if dr != 0 {
		goto bD
	}
	gT = gS
bE:
	hw = m.Env.PyLong_FromLongLong(m, gT+-1)
	a = m.M
	o = hw
	goto l
bC:
	hx = m.G25
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+48))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	hA = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, S, dq)
	a = m.M
	o = hA
	goto l
bD:
	gT = 0 - gS
	goto bE
bB:
	hD = m.Env.PyNumber_Subtract(m, S, dq)
	a = m.M
	o = hD
	goto l
bz:
	du = 0 - dt
	goto bA
ai:
	if 1073741823 < bP {
		A = bg
		goto C
	}
	dx = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		A = bg
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	A = bg
	goto C
bt:
	hG = m.G25
	if bO != hG {
		goto bF
	}
	hH = m.G25
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+44))
	hJ = m.T0[hI].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bf = hJ
aj:
	if bf == 0 {
		cD = l0
		cE = l1
		cF = b
		cG = o
		cH = be
		cI = z
		cJ = aV
		goto u
	}
	hR = *(*int32)(unsafe.Add(a, uint32(o)))
	bP = hR
	bg = bf
	goto ai
bu:
	dw = dv + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	bP = dw
	bg = o
	goto ai
bF:
	hK = m.G22
	if bO == hK {
		hL = m.G22
		hM = *(*int32)(unsafe.Add(a, uint32(hL)+44))
		hN = m.T0[hM].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bf = hN
		goto aj
	}
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[52])))
	hQ = m.Env.PyObject_Format(m, o, hP)
	a = m.M
	bf = hQ
	goto aj
bv:
	hU = m.G25
	if bQ == hU {
		hV = m.G25
		hW = *(*int32)(unsafe.Add(a, uint32(hV)+44))
		hX = m.T0[hW].(func(*base.Module, int32) int32)(m, ap)
		a = m.M
		aW = hX
		goto D
	}
	hY = m.G22
	if bQ == hY {
		hZ = m.G22
		h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+44))
		h1 = m.T0[h0].(func(*base.Module, int32) int32)(m, ap)
		a = m.M
		aW = h1
		goto D
	}
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[52])))
	h4 = m.Env.PyObject_Format(m, ap, h3)
	a = m.M
	aW = h4
	goto D
bx:
	dC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dC {
		goto ak
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dD
	if dD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto al
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dG {
		goto am
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dH
	if dH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(l)+24))
	id = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[74])))
	ie = m.Env.PyObject_SetItem(m, ic, id, aA)
	a = m.M
	if !(0 <= ie) {
		aM = l0
		aN = l1
		aO = b
		aP = 485
		aQ = aA
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dI {
		goto an
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dJ
	if dJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	ig = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(l)+40))
	B = Fn8030(m, ig, ih)
	a = m.M
	if B == 0 {
		d = l0
		f = l1
		e = b
		g = 486
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ij = m.G11
	if ii != ij {
		goto bG
	}
	dK = *(*int32)(unsafe.Add(a, uint32(B)))
	if dK <= 1073741823 {
		goto bH
	}
	U = B
E:
	il = m.G1
	dO = 0
	im = *(*int32)(unsafe.Add(a, uint32(l)+24))
	in = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[75])))
	io = m.Env.PyObject_SetItem(m, im, in, U)
	a = m.M
	if dO <= io {
		goto bI
	}
	ae = l0
	af = l1
	ag = b
	ah = U
	ai = 486
	aj = 0
	ak = dO
	goto i
ao:
	if 1073741823 < bW {
		U = bh
		goto E
	}
	dN = bW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dN
	if dN != 0 {
		U = bh
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	U = bh
	goto E
bG:
	dM = m.Env.PyObject_Str(m, B)
	a = m.M
	if dM != 0 {
		goto bJ
	}
	aM = l0
	aN = l1
	aO = b
	aP = 486
	aQ = B
	goto o
bH:
	dL = dK + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = dL
	bh = B
	bW = dL
	goto ao
bJ:
	ik = *(*int32)(unsafe.Add(a, uint32(B)))
	bh = dM
	bW = ik
	goto ao
bI:
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dP {
		goto ap
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ
	if dQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	bX = *(*int32)(unsafe.Add(a, uint32(l)+36))
	dR = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dR {
		t = bX
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dR + 1
	ip = *(*int32)(unsafe.Add(a, uint32(l)+36))
	t = ip
bK:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		aH = l0
		aI = l1
		aJ = b
		aK = 487
		aL = 0
		al = t
		goto j
	}
	dS = 0
	bi = 487
	dT = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[62])))
	ir = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[76])))
	is = m.Env.PyDict_SetItem(m, v, iq, ir)
	a = m.M
	if is < dS {
		bu = bi
		bv = v
		bw = dS
		bx = t
		goto q
	}
	bY = 0
	dU = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[77])))
	iu = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[78])))
	iv = m.Env.PyDict_SetItem(m, v, it, iu)
	a = m.M
	if iv < bY {
		bu = bi
		bv = v
		bw = bY
		bx = t
		goto q
	}
	iw = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[79])))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ix = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if dW == 0 {
		goto bL
	}
	iy = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, bZ, dV)
	a = m.M
	aq = iy
bM:
	if aq == 0 {
		bu = bi
		bv = v
		bw = bY
		bx = t
		goto q
	}
	dX = 0
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[47])))
	iC = m.Env.PyDict_SetItem(m, v, iB, aq)
	a = m.M
	if dX <= iC {
		goto bN
	}
	H = l0
	I = l1
	J = b
	K = dX
	L = bi
	N = 0
	O = v
	P = aq
	Q = t
	goto e
bL:
	iz = m.Env.PyObject_GetAttr(m, bZ, dV)
	a = m.M
	aq = iz
	goto bM
bN:
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		goto aq
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ
	if dZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	iD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iE = m.G28
	if iD == iE {
		goto bO
	}
	d4 = b + 12
	b2 = 0
	d5 = -2147483647
	aX = t
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	aY = Fn7732(m, aX, d4, d5)
	a = m.M
	Fn7703(m, b2)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d7
	if d7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	d8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
as:
	ea = 487
	if aY == 0 {
		d = l0
		f = l1
		e = b
		g = ea
		goto a
	}
	eb = Fn7980(m, l0, aY, b+44)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
at:
	if eb == 1 {
		goto a6
	}
	if eb != 0 {
		d = l0
		f = l1
		e = b
		g = ea
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ee = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto Z
bO:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < d0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = d0 + 1
bQ:
	d1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < d1 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = d1 + 1
bR:
	d2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	d4 = b + 8
	b2 = b1
	d5 = 2
	aX = b0
	goto bP
a3:
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	em = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < em {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = em + 1
bS:
	en = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < en {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = en + 1
bT:
	eo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eo {
		goto aw
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ep
	if ep != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	b7 = b6
	eq = b + 8
	aZ = b5
	er = 2
	goto a4
a5:
	Fn7765(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ay = b
	goto h
bU:
	eP = jc
	bl = 1
	goto w
m:
	fy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fy {
		goto ax
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fz
	if fz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	fA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fA {
		goto ay
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fB
	if fB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ay:
	jB = m.G23
	if n == jB {
		goto az
	}
	jC = m.G24
	if n == jC {
		goto az
	}
	jD = m.G5
	if n != jD {
		goto bV
	}
az:
	jE = m.G23
	fD = base.B2i32(n == jE)
bW:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if fD == 0 {
		goto bX
	}
	if 1073741823 < at {
		goto aA
	}
	fE = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fE
	if fE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aA:
	p = *(*int32)(unsafe.Add(a, uint32(k)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jF = m.G22
	j = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a4 != jF {
		goto bY
	}
	fF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jG = m.G22
	if fF != jG {
		goto bZ
	}
	kF = *(*float64)(unsafe.Add(a, uint32(j)+8))
	kG = *(*float64)(unsafe.Add(a, uint32(p)+8))
	jH = m.G23
	if base.F64_lt(kG, kF) == 0 {
		goto c
	}
	q = jH
b:
	kg = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = kg
	au = q
b0:
	if 1073741823 < aF {
		V = au
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aF + 1
	if aF == 1073741823 {
		V = au
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aF
	if aF != 0 {
		V = au
		goto g
	}
	cx = au
b1:
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	V = cx
g:
	cy = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = V
	fZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fZ {
		goto aB
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = f0
	if f0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aB:
	cz = *(*int32)(unsafe.Add(a, uint32(k)+36))
	f1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < f1 {
		x = cz
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = f1 + 1
	kl = *(*int32)(unsafe.Add(a, uint32(k)+36))
	x = kl
b2:
	bp = 497
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		gr = h
		gs = i
		gt = c
		gu = bp
		gv = x
		goto R
	}
	f2 = 0
	f3 = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[62])))
	kn = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[63])))
	ko = m.Env.PyDict_SetItem(m, E, km, kn)
	a = m.M
	if ko < f2 {
		X = h
		Y = i
		Z = c
		aa = E
		ab = bp
		ac = f2
		ad = x
		goto f
	}
	f4 = 0
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[64])))
	kr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ks = m.Env.PyDict_SetItem(m, E, kq, kr)
	a = m.M
	if ks < f4 {
		X = h
		Y = i
		Z = c
		aa = E
		ab = bp
		ac = f4
		ad = x
		goto f
	}
	f5 = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[66])))
	kv = *(*int32)(unsafe.Add(a, uint32(k)+28))
	kw = m.Env.PyDict_SetItem(m, E, ku, kv)
	a = m.M
	if kw < f5 {
		X = h
		Y = i
		Z = c
		aa = E
		ab = bp
		ac = f5
		ad = x
		goto f
	}
	kx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ky = m.G28
	if kx == ky {
		goto b3
	}
	bq = iY
	br = -2147483647
	W = 0
	av = x
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	ba = Fn7732(m, av, bq, br)
	a = m.M
	if W == 0 {
		goto G
	}
	ga = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ga {
		goto G
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gb
	if gb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	gc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gc {
		goto aC
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gd
	if gd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	ge = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ge {
		goto aD
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gf
	if gf != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	gg = 497
	if ba == 0 {
		d = h
		f = i
		e = c
		g = gg
		goto a
	}
	gh = Fn7980(m, h, ba, c+44)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gi {
		goto aE
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gj
	if gj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aE:
	if gh == 1 {
		goto b4
	}
	if gh != 0 {
		d = h
		f = i
		e = c
		g = gg
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gk {
		goto aF
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gl
	if gl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	bl = 2
	goto w
H:
	fx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fx {
		n = aD
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fx + 1
	n = aD
	goto m
I:
	jA = m.G24
	aD = jA
	goto H
J:
	jz = m.G23
	if co == 0 {
		aD = jz
		goto H
	}
	goto I
b5:
	jx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(r)+12))
	co = jx - jy
	goto J
aX:
	jd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eP
	Fn7703(m, jd)
	a = m.M
	fe = 495
	je = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ff = m.Env.PyObject_Size(m, je)
	a = m.M
	if ff == -1 {
		d = h
		f = i
		e = c
		g = fe
		goto a
	}
	aC = m.Env.PyLong_FromSsize_t(m, ff)
	a = m.M
	if aC == 0 {
		d = h
		f = i
		e = c
		g = fe
		goto a
	}
	fg = 0
	jf = *(*int32)(unsafe.Add(a, uint32(k)+40))
	fh = Fn8032(m, jf, aC, 1)
	a = m.M
	if fh != 0 {
		goto b6
	}
	ae = h
	af = i
	ag = c
	ah = aC
	ai = 495
	aj = 0
	ak = fg
	goto i
aW:
	iZ = m.G23
	if aB == iZ {
		goto aG
	}
	i0 = m.G24
	if aB == i0 {
		goto aG
	}
	i1 = m.G5
	if aB != i1 {
		goto b7
	}
aG:
	i2 = m.G23
	eR = base.B2i32(aB == i2)
b8:
	if eR == 0 {
		aG = h
		aw = c
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eS {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = eS + 1
b9:
	cc = 494
	cd = 0
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	F = Fn8030(m, i3, i4)
	a = m.M
	if F == cd {
		gy = h
		gz = i
		gA = c
		gB = cc
		gC = G
		gD = cd
		goto Q
	}
	i5 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[80])))
	ce = *(*int32)(unsafe.Add(a, uint32(k)+32))
	i6 = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if eU == 0 {
		goto ca
	}
	i7 = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, ce, eT)
	a = m.M
	D = i7
cb:
	if D != 0 {
		goto cc
	}
	eV = 0
	H = h
	I = i
	J = c
	K = eV
	L = cc
	N = F
	O = G
	P = cd
	Q = eV
	goto e
ca:
	i8 = m.Env.PyObject_GetAttr(m, ce, eT)
	a = m.M
	D = i8
	goto cb
cd:
	d = h
	f = i
	e = c
	g = 493
	goto a
b7:
	eQ = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	if eQ < 0 {
		goto cd
	}
	eR = eQ
	goto b8
cc:
	eW = 0
	eX = Fn8031(m, F, D)
	a = m.M
	if !(eW <= eX) {
		H = h
		I = i
		J = c
		K = 0
		L = cc
		N = F
		O = G
		P = eW
		Q = D
		goto e
	}
	if eX == 0 {
		goto ce
	}
	eY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eY {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eY + 1
cf:
	i9 = *(*int32)(unsafe.Add(a, uint32(D)))
	cf = i9
	bm = F
cg:
	if 1073741823 < cf {
		as = bm
		goto K
	}
	e1 = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e1
	if e1 != 0 {
		as = bm
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	as = bm
K:
	e2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e2 {
		goto aH
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e3
	if e3 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	a2 = m.Env.PyObject_VectorcallMethod(m, jb, c+8, int32(-2147483646), int32(0))
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e4 {
		goto aI
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e5
	if e5 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	e6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e6 {
		goto aJ
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e7
	if e7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aJ:
	e8 = 494
	if a2 == 0 {
		d = h
		f = i
		e = c
		g = e8
		goto a
	}
	e9 = Fn7980(m, h, a2, c+44)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fa {
		goto aK
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fb
	if fb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aK:
	if e9 == 1 {
		goto ch
	}
	if e9 != 0 {
		d = h
		f = i
		e = c
		g = e8
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto bU
ce:
	eZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(eZ <= 1073741823) {
		as = D
		goto K
	}
	e0 = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = e0
	cf = e0
	bm = D
	goto cg
ch:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bn == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fc {
		goto L
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fd
	if fd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 4
	ay = c
	goto h
b6:
	fi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fi {
		goto aL
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fj
	if fj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aL:
	cg = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = fh
	fk = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fk {
		goto aM
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = fl
	if fl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aM:
	fm = 496
	jg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fn = m.Env.PyObject_Size(m, jg)
	a = m.M
	if fn == -1 {
		d = h
		f = i
		e = c
		g = fm
		goto a
	}
	u = m.Env.PyLong_FromSsize_t(m, fn)
	a = m.M
	if u == 0 {
		d = h
		f = i
		e = c
		g = fm
		goto a
	}
	jh = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[80])))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ji = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if fp == 0 {
		goto ci
	}
	jj = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, ch, fo)
	a = m.M
	r = jj
cj:
	if r != 0 {
		goto ck
	}
	ae = h
	af = i
	ag = c
	ah = u
	ai = 496
	aj = 0
	ak = fg
	goto i
ci:
	jk = m.Env.PyObject_GetAttr(m, ch, fo)
	a = m.M
	r = jk
	goto cj
ck:
	jl = m.G5
	if u != jl {
		goto cl
	}
	jm = m.G5
	jn = m.G23
	if r == jm {
		n = jn
		goto m
	}
cm:
	ju = m.Env.PyObject_RichCompare(m, u, r, int32(2))
	a = m.M
	cn = ju
cn:
	if cn != 0 {
		n = cn
		goto m
	}
	cD = h
	cE = i
	cF = c
	cG = u
	cH = 496
	cI = r
	cJ = 0
	goto u
co:
	jv = Fn8027(m, u, r)
	a = m.M
	cn = jv
	goto cn
cl:
	jo = m.G23
	if u == r {
		n = jo
		goto m
	}
	fq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jp = m.G25
	if fq != jp {
		goto cp
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bo != ci {
		goto cq
	}
	a3 = int32(uint32(bo) >> 3)
cr:
	jq = m.G23
	if a3 == 0 {
		aD = jq
		goto H
	}
	if a3 == 1 {
		goto b5
	}
	fv = a3<<2 + 8
	cj = u + fv
	ck = a3
	cl = r + fv
cs:
	jr = *(*int32)(unsafe.Add(a, uint32(cj)))
	js = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = jr - js
	if uint32(ck) < 2 {
		co = cm
		goto J
	}
	fw = -4
	if cm == 0 {
		cj = cj + fw
		ck = ck + -1
		cl = cl + fw
		goto cs
	}
	co = cm
	goto J
cp:
	jt = m.G22
	if fq == jt {
		goto co
	}
	goto cm
cq:
	fr = 3
	fs = bo & fr
	if fs != ci&fr {
		goto I
	}
	ft = 3
	fu = int32(uint32(bo) >> (uint(ft) % 32))
	if base.B2i32(fu-int32(uint32(ci)>>(uint(ft)%32)) != 0)&base.B2i32(fs != 1) != 0 {
		goto I
	}
	a3 = fu
	goto cr
M:
	fX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fX {
		V = aE
		goto g
	}
	fY = fX + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fY
	aF = fY
	au = aE
	goto b0
r:
	kk = m.G24
	aE = kk
	goto M
aN:
	kj = m.G23
	if fW < 0 {
		aE = kj
		goto M
	}
	goto r
N:
	if a7 == 0 {
		goto r
	}
	if a5&2 != 0 {
		goto ct
	}
	fV = a7
cu:
	fW = fV
	goto aN
cv:
	kh = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = kh - ki
	goto N
aO:
	ke = m.G24
	kf = m.G23
	if fQ < 0 {
		goto cw
	}
	fU = ke
cx:
	q = fU
	goto b
bX:
	if 1073741823 < at {
		V = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
	if at == 1073741823 {
		V = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at == 0 {
		cx = n
		goto b1
	}
	V = n
	goto g
cy:
	kd = Fn8036(m, p, j)
	a = m.M
	q = kd
	goto b
d:
	fT = m.Env.PyObject_RichCompare(m, p, j, int32(0))
	a = m.M
	if fT != 0 {
		q = fT
		goto b
	}
	d = h
	f = i
	e = c
	g = 496
	goto a
cz:
	fS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ka = m.G26
	if fS != ka {
		goto cA
	}
	kb = Fn8035(m, p, j)
	a = m.M
	q = kb
	goto b
c:
	j9 = m.G24
	q = j9
	goto b
bY:
	jO = m.G25
	if a4 != jO {
		goto cB
	}
	if p == j {
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jP = m.G25
	if fH != jP {
		goto cC
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a5 != cq {
		goto cD
	}
	a6 = int32(uint32(a5) >> 3)
cE:
	if a6 == 0 {
		goto r
	}
	if a6 == 1 {
		goto cv
	}
	fN = a6<<2 + 8
	cs = a6
	ct = p + fN
	cu = j + fN
cF:
	jR = *(*int32)(unsafe.Add(a, uint32(ct)))
	jS = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = jR - jS
	if uint32(cs) < 2 {
		a7 = cv
		goto N
	}
	fO = -4
	if cv == 0 {
		cs = cs + -1
		ct = ct + fO
		cu = cu + fO
		goto cF
	}
	a7 = cv
	goto N
bZ:
	jI = m.G25
	if fF != jI {
		goto d
	}
	aR = *(*float64)(unsafe.Add(a, uint32(p)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(cp) {
		goto cG
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	jK = m.G23
	if base.F64_lt(aR, base.F64_convert_i32_s(jJ*(1-cp&3))) == 0 {
		goto c
	}
	q = jK
	goto b
cH:
	aM = h
	aN = i
	aO = c
	aP = 496
	aQ = n
	goto o
bV:
	fC = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if fC < 0 {
		goto cH
	}
	fD = fC
	goto bW
cG:
	if uint64(base.I64_reinterpret_f64(aR)<<1) < 18437736874454810624 {
		goto cI
	}
	jL = m.G23
	if base.F64_lt(aR, float64(0)) == 0 {
		goto c
	}
	q = jL
	goto b
cI:
	fG = cp & 3
	if base.F64_ge(aR, float64(0)) == 0 {
		goto cJ
	}
	if 1 < uint32(fG) {
		goto c
	}
	jM = m.G23
	if base.F64_lt(aR, float64(1.073741824e+09)) == 0 {
		goto d
	}
	q = jM
	goto b
cJ:
	jN = m.G23
	if fG == 0 {
		q = jN
		goto b
	}
	if base.F64_gt(aR, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto d
cB:
	jZ = m.G11
	if a4 != jZ {
		goto cK
	}
	if p == j {
		goto c
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j1 = m.G11
	if j0 != j1 {
		goto d
	}
	fQ = m.Env.PyUnicode_Compare(m, p, j)
	a = m.M
	if fQ != -1 {
		goto aO
	}
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 == 0 {
		goto aO
	}
	d = h
	f = i
	e = c
	g = 496
	goto a
cC:
	jT = m.G22
	if fH != jT {
		goto d
	}
	aS = *(*float64)(unsafe.Add(a, uint32(j)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 15 < uint32(cw) {
		goto cL
	}
	jU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	jV = m.G23
	if base.F64_gt(aS, base.F64_convert_i32_s(jU*(1-cw&3))) != 0 {
		q = jV
		goto b
	}
	goto c
cD:
	jQ = m.G23
	fI = 3
	cr = a5 & fI
	fJ = cq & fI
	if uint32(fJ) < uint32(cr) {
		aE = jQ
		goto M
	}
	if uint32(cr) < uint32(fJ) {
		goto r
	}
	fK = 3
	fL = int32(uint32(a5) >> (uint(fK) % 32))
	fM = (fL - int32(uint32(cq)>>(uint(fK)%32))) * (1 - cr)
	if fM != 0 {
		fW = fM
		goto aN
	}
	a6 = fL
	goto cE
cL:
	if uint64(base.I64_reinterpret_f64(aS)<<1) < 18437736874454810624 {
		goto cM
	}
	jW = m.G23
	if base.F64_gt(aS, float64(0)) == 0 {
		goto c
	}
	q = jW
	goto b
cM:
	fP = cw & 3
	if base.F64_ge(aS, float64(0)) == 0 {
		goto cN
	}
	jX = m.G23
	if 1 < uint32(fP) {
		q = jX
		goto b
	}
	if base.F64_lt(aS, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto d
cN:
	if fP == 0 {
		goto c
	}
	jY = m.G23
	if base.F64_gt(aS, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	q = jY
	goto b
cK:
	j3 = m.G10
	if a4 != j3 {
		goto cO
	}
	if p == j {
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j4 = m.G10
	if fR != j4 {
		goto cP
	}
	j5 = Fn8033(m, p, j)
	a = m.M
	q = j5
	goto b
cO:
	j8 = m.G26
	if a4 != j8 {
		goto d
	}
	if p != j {
		goto cz
	}
	goto c
cP:
	j6 = m.G26
	if fR != j6 {
		goto d
	}
	j7 = Fn8034(m, p, j)
	a = m.M
	q = j7
	goto b
cA:
	kc = m.G10
	if fS == kc {
		goto cy
	}
	goto d
cw:
	fU = kf
	goto cx
ct:
	fV = 0 - a7
	goto cu
b3:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f6 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = f6 + 1
cQ:
	f7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f7 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = f7 + 1
cR:
	cA = 2
	cB = c + 8
	f8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f8 {
		bq = cB
		br = cA
		W = a9
		av = a8
		goto F
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f9
	if f9 != 0 {
		bq = cB
		br = cA
		W = a9
		av = a8
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bq = cB
	br = cA
	W = a9
	av = a8
	goto F
b4:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bs == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gm {
		goto O
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gn
	if gn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 5
	ay = c
	goto h
}
func Fn8067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dv, b, aJ, ai, be, aK, bf, aL, bg, aM, bh, aN, bi, aO, bj int32
	var dw, dx, aP, bk, aQ, bl, aR, bm, aS, bn, aT, bo, aj, dy, dz, dA int32
	var dB, dC, bp, aU, bq, aV, dD, br, bs, aW, E, F, dE, dF, dG, dH int32
	var bt, aX, aY, aZ, a0, bu, ak, bv, dI, bw, bx, G, dJ, dK, by, bz int32
	var bA, bB, bC, bD, c, bE, bF, bG, q, bH, bI, al, bJ, bK, bL, Q int32
	var bM, a1, a2, a3, dL, dM, dN, dO, bN, dP, r, a4, bO, dQ, dR, bP int32
	var e, H, R, a5, bQ, bR, bS, dS, dT, dU, dV, dW, dX, dY, dZ, bT int32
	var bU, d0, I, s, S, bV, bW, d, T, bX, t, bY, U, bZ, b0, b1 int32
	var J, f, b2, b3, b4, b5, K, d1, d2, b6, b7, u, b8, b9, ca, L int32
	var a6, cb, cc, cd, ce, cf, am, cg, d3, ch, ci, g, d4, d5, cj, ck int32
	var cl, cm, h, cn, co, d6, V, d7, d8, d9, ea, eb, W, cp, cq, a7 int32
	var ec, ed, N, cr, cs, X, an, ct, a8, cu, cv, cw, ee, ef, O, a9 int32
	var cx, cy, cz, eg, eh, ei, ej, ek, el, em, en, cA, cB, eo, P, v int32
	var cC, w, cD, cE, cF, cG, Y, ep, eq, er, es, ba, ao, cH, cI, cJ int32
	var cK, cL, x, y, cM, cN, cO, cP, cQ, cR, i, j, k, l, n, o int32
	var ap, cS, cT, aq, ar, as, at, au, av, cU, cV, z, Z, aa, ab, aw int32
	var cW, cX, cY, bb, ac, ad, ae, af, cZ, c0, A, B, C, c1, c2, p int32
	var D, c3, c4, ax, c5, c6, ay, c7, c8, az, c9, da, aA, db, dc, aB int32
	var dd, de, ag, aC, et, eu, ev, aD, df, dg, aE, dh, di, aF, dj, dk int32
	var aG, dl, dm, aH, dn, do, dp, ah int32
	var dq, ew, ex, ey, bc, ez, eA, dr, ds, aI, eB, eC, dt, du int64
	var eD, eE float64
	_, _, _, _ = dA, dJ, d4, ev
	bd = 0
	dq = 0
	dv = m.G0
	b = dv - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dq
	aJ = m.G1
	ew = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ey
	if l3 == bd {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto f
	}
	if ai == 0 {
		goto z
	}
	be = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 6626
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 21592
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, aj+102398, b)
	a = m.M
g:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE == 0 {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dh {
		goto m
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = di
	if di != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF == 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dj {
		goto n
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dk
	if dk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
n:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dm
	if dm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH == 0 {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dn {
		goto p
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = do
	if do != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
p:
	dp = m.G1
	Fn7741(m, dp+6593, 612, dp+1683)
	a = m.M
	ah = 0
h:
	m.G0 = b + 128
	return ah
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD == 0 {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < df {
		goto g
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dg
	if dg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 6626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 21592
	et = m.G15
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, aC+102398, b+32)
	a = m.M
	goto f
ac:
	ag = F + 2
	goto c
ad:
	ag = F + 3
	goto c
i:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bu = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[85])))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[86])))
	if bv < 1 {
		goto E
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if dI != 24 {
		goto E
	}
	bw = m.G1
	bx = bv + -1
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[86]))) = bx
	G = *(*int32)(unsafe.Add(a, uint32(bw+927092+bx<<2)+2872))
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(G))) = bc
	dJ = m.Env.PyObject_Init(m, G, ak)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	c = G
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	bE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aY
	bF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	bG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bG + 1
ah:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bH + 1
ai:
	bI = 636
	al = 0
	bJ = m.Env.PyObject_Size(m, q)
	a = m.M
	if bJ == -1 {
		a1 = c
		a2 = al
		a3 = bI
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	Q = m.Env.PyLong_FromSsize_t(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	if Q != 0 {
		goto aj
	}
	bM = m.G1
	Fn7741(m, bM+6593, 636, bM+1683)
	a = m.M
	p = 0
	D = c
j:
	c3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c3 {
		goto G
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c4
	if c4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax == 0 {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c5 {
		goto r
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c6
	if c6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ay == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		ah = p
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dd {
		ah = p
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = de
	if de != 0 {
		ah = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ah = p
	goto h
H:
	bp = (1 - l2) & 3
	if bp == 0 {
		aW = l2
		goto ak
	}
	aU = b + 96 + l2<<2
	bq = bp
	aV = l2
al:
	dD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if dD == 0 {
		ag = aV
		goto c
	}
	br = aV + 1
	bs = bq + -1
	if bs != 0 {
		aU = aU + 4
		bq = bs
		aV = br
		goto al
	}
	aW = br
ak:
	if uint32(l2+-2) < 3 {
		goto i
	}
	E = b + 96 + aW<<2
	F = aW
am:
	dE = *(*int32)(unsafe.Add(a, uint32(E)))
	if dE == 0 {
		ag = F
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dF != 0 {
		goto an
	}
	ag = F + 1
	goto c
Z:
	dB = m.G1
	dC = Fn7951(m, l3, be, b+64, b+96, l2, ai, dB+6626)
	a = m.M
	if dC < 0 {
		goto f
	}
	goto H
z:
	if l2 != 5 {
		goto ab
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bk {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bk + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bl {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bl + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bm {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bm + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bn {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bn + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bo {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bo + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	goto i
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bj {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bj + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	dw = m.G1
	dx = Fn7951(m, l3, be, b+64, b+96, l2, ai, dw+6626)
	a = m.M
	if dx < 0 {
		goto f
	}
	if 4 < uint32(l2) {
		goto i
	}
	goto H
B:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bi {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bi + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	goto A
C:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bh + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	goto B
D:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bg + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	goto C
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bf + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	goto D
an:
	dG = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dG == 0 {
		goto ac
	}
	dH = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if dH == 0 {
		goto ad
	}
	bt = F + 4
	if bt != 5 {
		E = E + 16
		F = bt
		goto am
	}
	goto i
k:
	if C == 0 {
		p = A
		D = B
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c1 {
		p = A
		D = B
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c2
	if c2 != 0 {
		p = A
		D = B
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = A
	D = B
	goto j
v:
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		A = ac
		B = ae
		C = af
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		A = ac
		B = ae
		C = af
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	A = ac
	B = ae
	C = af
	goto k
l:
	if z == 0 {
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		goto w
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cX
	if cX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	cY = m.G1
	Fn7741(m, cY+6593, aw, cY+1683)
	a = m.M
	bb = 0
	if Z == bb {
		A = bb
		B = aa
		C = ab
		goto k
	}
	ac = bb
	ad = Z
	ae = aa
	af = ab
	goto v
I:
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cU {
		z = ar
		Z = as
		aa = at
		ab = au
		aw = av
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cV
	if cV != 0 {
		z = ar
		Z = as
		aa = at
		ab = au
		aw = av
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	z = ar
	Z = as
	aa = at
	ab = au
	aw = av
	goto l
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap == 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	if i == 0 {
		z = j
		Z = k
		aa = l
		ab = n
		aw = o
		goto l
	}
	aq = i
	ar = j
	as = k
	at = l
	au = n
	av = o
	goto I
J:
	cR = 0
	i = cN
	j = cR
	k = cR
	l = cO
	n = cP
	o = cQ
	goto a
aj:
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dM = m.G25
	if dL != dM {
		goto ay
	}
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[87])))
	e = Q
	H = dO
	R = Q + 4
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5&1 == 0 {
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	d = e
	T = H
	bX = R
aC:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bY + 1
aD:
	U = 637
	bZ = m.Env.PyObject_Size(m, t)
	a = m.M
	if bZ != -1 {
		goto aE
	}
	i = t
	j = 0
	k = d
	l = c
	n = al
	o = U
	goto a
q:
	cN = 0
	cO = a1
	cP = a2
	cQ = a3
	goto J
E:
	dK = *(*int32)(unsafe.Add(a, uint32(ak)+152))
	by = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, ak, 0)
	a = m.M
	if by != 0 {
		c = by
		goto ae
	}
	bz = 612
	bA = 0
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		a1 = bB
		a2 = bA
		a3 = bz
		goto q
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	a1 = bD
	a2 = bA
	a3 = bz
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	if s != 0 {
		d = I
		T = s
		bX = S
		goto aC
	}
	bV = m.G1
	Fn7741(m, bV+6593, 637, bV+1683)
	a = m.M
	bW = 0
	ac = bW
	ad = I
	ae = c
	af = bW
	goto v
aF:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bR != 0 {
		goto aG
	}
	bU = bT
aH:
	d0 = m.Env.PyLong_FromLong(m, bU+49)
	a = m.M
	I = e
	s = d0
	S = R
	goto d
aI:
	dX = m.G22
	if bO != dX {
		goto aJ
	}
	eD = *(*float64)(unsafe.Add(a, uint32(r)+8))
	dY = m.Env.PyFloat_FromDouble(m, base.F64_add(eD, float64(49)))
	a = m.M
	I = r
	s = dY
	S = a4
	goto d
ay:
	bN = 0
	dP = Fn8068(m, b+124)
	a = m.M
	if !(bN <= dP) {
		cN = bN
		cO = c
		cP = 0
		cQ = bI
		goto J
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a4 = r + 4
	bO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dQ = m.G25
	dR = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[87])))
	if bO != dQ {
		goto aI
	}
	e = r
	H = bP
	R = a4
	goto az
aA:
	bR = a5 & 2
	bS = int32(uint32(a5) >> 3)
	if bS == 1 {
		goto aF
	}
	if bS != 2 {
		goto aK
	}
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	dr = ez<<30 | eA
	if bR != 0 {
		goto aL
	}
	ds = dr
aM:
	dS = m.Env.PyLong_FromLongLong(m, ds+49)
	a = m.M
	I = e
	s = dS
	S = R
	goto d
aK:
	dT = m.G25
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+48))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, H, e)
	a = m.M
	I = e
	s = dW
	S = R
	goto d
aL:
	ds = 0 - dr
	goto aM
aJ:
	dZ = m.Env.PyNumber_Add(m, bP, r)
	a = m.M
	I = r
	s = dZ
	S = a4
	goto d
aG:
	bU = 0 - bT
	goto aH
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	J = m.Env.PyLong_FromSsize_t(m, bZ)
	a = m.M
	if J == 0 {
		x = al
		y = U
		goto b
	}
	f = Fn8069(m, T, J)
	a = m.M
	if f != 0 {
		goto aN
	}
	i = J
	j = 0
	k = d
	l = c
	n = al
	o = U
	goto a
b:
	cM = 0
	i = cM
	j = cM
	k = d
	l = c
	n = x
	o = y
	goto a
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto L
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b4 {
		goto M
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b5
	if b5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d2 = m.G11
	if d1 != d2 {
		goto aO
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b6 {
		u = K
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b6 + 1
	u = K
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if b8 == -1 {
		cJ = u
		cK = f
		cL = U
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	L = m.Env.PyLong_FromSsize_t(m, b8)
	a = m.M
	if L == 0 {
		goto Q
	}
	a6 = Fn8069(m, f, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	if a6 != 0 {
		goto aP
	}
	aq = L
	ar = f
	as = d
	at = c
	au = 0
	av = 637
	goto I
O:
	i = cJ
	j = cK
	k = d
	l = c
	n = 0
	o = cL
	goto a
Q:
	cI = 0
	i = cI
	j = f
	k = d
	l = c
	n = cI
	o = U
	goto a
aO:
	b7 = m.Env.PyObject_Str(m, K)
	a = m.M
	if b7 == 0 {
		goto Q
	}
	u = b7
	goto N
aP:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto R
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cf = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[88])))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[89])))
	if cg < 1 {
		goto T
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if d3 != 36 {
		goto T
	}
	ch = m.G1
	ci = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[89]))) = ci
	g = *(*int32)(unsafe.Add(a, uint32(ch+927092+ci<<2)+2908))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(g))) = aI
	d4 = m.Env.PyObject_Init(m, g, am)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	h = g
aQ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a0
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < co {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = co + 1
aS:
	d6 = m.G2
	V = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[90])))
	d8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	d9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[92])))
	ea = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[93])))
	eb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[94])))
	W = Fn7978(m, d7, d6+4272, d8, h, d9, ea, eb)
	a = m.M
	if W == 0 {
		X = h
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	N = Fn7732(m, ed, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
V:
	if N == 0 {
		x = a7
		y = 638
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bX)))
	ee = m.G25
	ef = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[96])))
	if cw != ee {
		goto aT
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9&1 == 0 {
		goto aU
	}
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cx {
		v = O
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cx + 1
	v = O
W:
	cC = 0
	w = Fn8032(m, N, v, cC)
	a = m.M
	if w != 0 {
		goto aV
	}
	cJ = cC
	cK = v
	cL = 642
	goto O
y:
	an = 640
	ct = m.G1
	Fn7741(m, ct+24261, an, ct+1683)
	a = m.M
	a8 = 0
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		x = a8
		y = an
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cv
	if cv != 0 {
		x = a8
		y = an
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	x = a8
	y = an
	goto b
T:
	d5 = *(*int32)(unsafe.Add(a, uint32(am)+152))
	cj = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, am, 0)
	a = m.M
	if cj != 0 {
		h = cj
		goto aQ
	}
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		X = ck
		goto y
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	X = cm
	goto y
e:
	if P != 0 {
		v = P
		goto W
	}
	x = a7
	y = 643
	goto b
aW:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cy != 0 {
		goto aX
	}
	cB = cA
aY:
	eo = m.Env.PyLong_FromLong(m, cB+4)
	a = m.M
	P = eo
	goto e
aT:
	el = m.G22
	if cw != el {
		goto aZ
	}
	eE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	em = m.Env.PyFloat_FromDouble(m, base.F64_add(eE, float64(4)))
	a = m.M
	P = em
	goto e
aU:
	cy = a9 & 2
	cz = int32(uint32(a9) >> 3)
	if cz == 1 {
		goto aW
	}
	if cz != 2 {
		goto a0
	}
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dt = eB<<30 | eC
	if cy != 0 {
		goto a1
	}
	du = dt
a2:
	eg = m.Env.PyLong_FromLongLong(m, du+4)
	a = m.M
	P = eg
	goto e
a0:
	eh = m.G25
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+48))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, O, d)
	a = m.M
	P = ek
	goto e
a1:
	du = 0 - dt
	goto a2
aZ:
	en = m.Env.PyNumber_Add(m, O, d)
	a = m.M
	P = en
	goto e
aX:
	cB = 0 - cA
	goto aY
aV:
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto Y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	Y = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[97])))
	eq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[94])))
	er = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[50])))
	es = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[98])))
	ba = Fn7731(m, Y+794872, 0, ep, c, eq, er, es)
	a = m.M
	if ba == 0 {
		x = w
		y = 647
		goto b
	}
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ao == 0 {
		i = ba
		j = 0
		k = d
		l = c
		n = w
		o = 646
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cH + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = w
	ac = ao
	ad = d
	ae = c
	af = w
	goto v
}
func Fn9898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, b, bp, fR, aV, aW, bq, aX, br, aY, fS, fT, bs, fU, bt, fV int32
	var bu, aZ, fW, ak, fX, fY, fZ, al, bv, bw, am, bx, a0, a1, by, f0 int32
	var bz, f1, bA, w, c, V, bB, f2, f3, bC, f4, bD, f5, G, f6, bE int32
	var bF, bG, f7, f8, f9, an, bH, bI, bJ, ga, H, gb, gc, bK, gd, bL int32
	var ge, v, gf, bM, gg, bN, gh, gi, q, gj, bO, bP, x, gk, bQ, bR int32
	var bS, e, gl, bT, bU, y, bV, bW, bX, ao, gm, z, bY, gn, ap, a2 int32
	var bZ, b0, b1, b2, W, I, b3, b4, b5, X, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, Y, gp, a3, A, gq, cf, a4, cg, a5, ch, gr, aq, i int32
	var j, ci, a6, gs, gt, Z, cj, ck, cl, cm, gu, cn, gv, co, gw, gx int32
	var d, gy, cp, gz, cq, gA, gB, f, cr, gC, gD, J, a7, cs, ct, cu int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, cv, cw, gM, B, gN, gO, a8, cx int32
	var cy, gP, gQ, K, cz, cA, cB, gR, cC, gS, cD, gT, gU, cE, gV, cF int32
	var cG, cH, gW, gX, L, a9, cI, cJ, cK, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, cL, cM, g6, C, aa, g7, cN, g8, cO, g9, ha, D, cP, cQ, cR int32
	var cS, cT, ar, cU, hb, hc, ab, cV, cW, cX, cY, hd, he, ac, cZ, c0 int32
	var c1, c2, c3, c4, hf, c5, hg, c6, hh, hi, h, c7, hj, hk, c8, ba int32
	var hl, c9, da, hm, hn, ho, hp, hq, hr, hs, ht, db, dc, hu, k, dd int32
	var de, df, hv, dg, hw, dh, hx, hy, di, dj, dk, dl, dm, hz, hA, ad int32
	var dn, do, dp, dq, dr, as, ds, dt, du, dv, dw, dx, dy, hB, dz, hC int32
	var dA, hD, hE, hF, dB, hG, hH, hI, hJ, N, dC, dD, dE, dF, bb, hK int32
	var ae, dG, O, at, dH, dI, dJ, au, dK, dL, dM, av, dN, dO, dP, r int32
	var bc, hL, dQ, dR, dS, bd, dT, af, dU, be, dV, bf, s, t, hM, dW int32
	var hN, dX, hO, hP, g, bg, dY, hQ, hR, dZ, bh, hS, d0, d1, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, d2, d3, h1, l, d4, d5, d6, h2, d7, h3 int32
	var d8, h4, h5, d9, ea, eb, ec, ed, bi, h6, h7, ag, ee, ef, eg, eh int32
	var ei, aw, ej, ek, el, em, en, eo, ep, P, ax, ay, h8, h9, az, eq int32
	var er, es, et, eu, ev, bj, aA, aB, ew, aC, ex, ey, ez, eA, eB, eC int32
	var aD, eD, eE, eF, aE, eG, eH, eI, aF, eJ, eK, bk, bl, ah, bm, eL int32
	var eM, u, aG, eN, eO, n, E, aH, eP, eQ, eR, Q, R, S, T, ia int32
	var eS, ib, ic, id, eT, ie, ig, ih, ii, p, eU, eV, eW, eX, ij, ik int32
	var il, im, in, bn, eY, eZ, io, bo, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, aI, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, aJ, fk, fl int32
	var fm, fn, fo, fp, o, aK, fq, fr, ai, fs, ft, fu, aL, fv, fw, aM int32
	var fx, fy, fz, aN, aO, aP, aQ, aR, aS, fA, fB, F, U, fC, fD, aT int32
	var fE, fF, aU, fG, fH, aj int32
	var ip, iq, ir, fI, fJ, is, it, fK, fL, iu, iv, fM, fN, iw, ix, fO int64
	var fP int64
	var iy, iz, iA, iB float64
	_, _, _, _ = fZ, f6, f9, h9
	fQ = m.G0
	b = fQ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bp = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fR
	ip = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ip
	if l3 == 0 {
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto o
	}
	if aV == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 9214
	f6 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aY
	}
	bE = G + 4913
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	if l2 < 1 {
		goto a0
	}
	bF = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bF
	if l2 < 1 {
		goto a2
	}
	bG = G + 21592
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	f7 = m.G15
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, G+102398, b)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	bJ = m.G1
	Fn9710(m, bJ+9171, 714, bJ+2355)
	a = m.M
	aj = 0
j:
	m.G0 = b + 112
	return aj
k:
	fC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fC {
		goto af
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fD
	if fD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT == 0 {
		goto q
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fE {
		goto q
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fF
	if fF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aU == 0 {
		aj = F
		goto j
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fG {
		aj = F
		goto j
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fH
	if fH != 0 {
		aj = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aj = F
	goto j
ag:
	fA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fA {
		F = aQ
		U = aR
		goto k
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fB
	if fB != 0 {
		F = aQ
		U = aR
		goto k
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	F = aQ
	U = aR
	goto k
r:
	if aP == 0 {
		F = aN
		U = aO
		goto k
	}
	aQ = aN
	aR = aO
	aS = aP
	goto ag
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fw
	if fw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
s:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
t:
	fz = m.G1
	Fn9710(m, fz+9171, fu, fz+2355)
	a = m.M
	aN = 0
	aO = fs
	aP = ft
	goto r
l:
	gf = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[101])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if bN == 0 {
		goto a4
	}
	gh = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	q = gh
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	if q != 0 {
		goto a6
	}
	ai = 0
m:
	fs = v
	ft = ai
	fu = 725
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	gb = m.G5
	if H != 0 {
		goto a7
	}
	fs = gb
	ft = 0
	fu = 724
	goto ah
a8:
	ga = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	H = ga
	goto ai
n:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bB + 1
a9:
	f2 = m.G5
	if w != f2 {
		v = w
		goto l
	}
	f3 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[102])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if bD == 0 {
		goto a8
	}
	f5 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	H = f5
	goto ai
ac:
	switch l2 + -1 {
	case 0:
		a0 = 0
		goto aj
	case 1:
		goto ba
	default:
		goto aX
	}
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto i
ad:
	aY = 0
	fS = m.G1
	fT = Fn9802(m, l3, l1+l2<<2, b+72, aY, b+64, l2, aV, fS+9214, aY)
	a = m.M
	if fT < aY {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bs != 0 {
		aZ = bs
		goto bb
	}
	fU = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < bt {
		goto bc
	}
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(fV))) = bt + 1
bc:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	aZ = bu
bb:
	if l2 != 0 {
		w = aZ
		goto n
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fW != 0 {
		w = aZ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 9214
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 102944
	fX = m.G15
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, ak+102398, b+32)
	a = m.M
	goto o
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < br {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = br + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	goto ad
aW:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bq {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bq + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	goto ae
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < by {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = by + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	if a0 != 0 {
		w = a0
		goto n
	}
	f0 = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < bz {
		goto bg
	}
	f1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f1))) = bz + 1
bg:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	w = bA
	goto n
ba:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bx {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bx + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	a0 = am
	goto aj
aY:
	bE = G + 5666
	goto aZ
a0:
	bF = 1
	goto a1
a2:
	bG = G + 102944
	goto a3
a7:
	gc = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < bK {
		v = H
		goto l
	}
	gd = m.G5
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = bL
	if bL != 0 {
		v = H
		goto l
	}
	ge = m.G5
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	v = H
	goto l
a4:
	gi = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	q = gi
	goto a5
a6:
	gj = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[103])))
	x = m.Env.X_PyType_Lookup(m, bO, bP)
	a = m.M
	if x == 0 {
		goto bi
	}
	gk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(gk)+136))
	if bQ != 0 {
		goto bj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bR {
		e = x
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bR + 1
	e = x
ak:
	gl = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[104])))
	y = m.Env.X_PyType_Lookup(m, bT, bU)
	a = m.M
	if y == 0 {
		goto bk
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+136))
	if bW != 0 {
		goto bl
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bX + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	z = y
	bY = bV
bn:
	gn = m.G28
	if bY == gn {
		goto bo
	}
	W = z
	I = 0
	b3 = b + 76
	b4 = -2147483648
bp:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	X = Fn9722(m, W, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	if I == b5 {
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b8 {
		goto al
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b9
	if b9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	if X == ca {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto am
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	if cc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
am:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto an
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	a3 = gp
bq:
	A = *(*int32)(unsafe.Add(a, uint32(a3)))
	if A == 0 {
		goto br
	}
	gq = m.G5
	if A != gq {
		goto bs
	}
br:
	cf = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if cf != 0 {
		a3 = cf
		goto bq
	}
	a4 = 0
	aq = a4
	i = a4
	j = a4
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
bu:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, gt, b+72, int32(-2147483647), a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto ao
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if Z != 0 {
		goto bv
	}
	n = a6
	E = 726
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto w
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eP {
		goto w
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eQ
	if eQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	eR = m.G1
	Fn9710(m, eR+9171, E, eR+2355)
	a = m.M
	Fn9711(m, Y, b+108, b+104, b+100)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if T == 0 {
		goto x
	}
	ia = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ia)+64))
	if eS != 0 {
		goto bw
	}
	ib = m.Env.PyObject_Call(m, e, T, int32(0))
	a = m.M
	p = ib
ap:
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eU {
		goto aq
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eV
	if eV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto ar
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	if p == 0 {
		goto x
	}
	ij = m.G23
	if p == ij {
		goto as
	}
	ik = m.G24
	if p == ik {
		goto as
	}
	il = m.G5
	if p != il {
		goto bx
	}
as:
	im = m.G23
	bn = base.B2i32(p == im)
by:
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eY {
		goto at
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eZ
	if eZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	if bn < 0 {
		goto x
	}
	if bn != 0 {
		goto bz
	}
	io = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9800(m, io, Q, R, S)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
x:
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aq
	if aJ == 0 {
		goto y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fk {
		goto y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fl
	if fl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fm {
		goto z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fn
	if fn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j == 0 {
		o = n
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fo {
		o = n
		goto a
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fp
	if fp != 0 {
		o = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = n
a:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aK == 0 {
		ai = o
		goto m
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fq {
		ai = o
		goto m
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fr
	if fr != 0 {
		ai = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ai = o
	goto m
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG == 0 {
		n = d
		E = u
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eN {
		n = d
		E = u
		goto b
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eO
	if eO != 0 {
		n = d
		E = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	n = d
	E = u
	goto b
A:
	eL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eL {
		goto au
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eM
	if eM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
au:
	u = bm
	goto c
av:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto aw
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	gR = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[106])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if cD == cB {
		goto bA
	}
	gT = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, c, cC, K)
	a = m.M
	cE = gT
bB:
	if -1 < cE {
		goto bC
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bk = gV
	bl = 728
bD:
	if bk == 0 {
		u = bl
		goto c
	}
	ah = bk
	bm = bl
	goto A
ax:
	o = 0
	goto a
bi:
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetObject(m, gQ, bP)
	a = m.M
	goto ax
bj:
	bS = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, x, q, bO)
	a = m.M
	if bS == 0 {
		goto ax
	}
	e = bS
	goto ak
v:
	a8 = 0
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		o = a8
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		o = a8
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = a8
	goto a
bk:
	gN = m.G4
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	m.Env.PyErr_SetObject(m, gO, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto v
bl:
	ao = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, y, q, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	if ao == 0 {
		goto v
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	z = ao
	bY = gm
	goto bn
bo:
	ap = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bZ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bZ + 1
bE:
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = b0 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto ay
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	W = ap
	I = a2
	b3 = b + 72
	b4 = 1
	goto bp
bs:
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cg + 1
bG:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ch {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ch + 1
bH:
	gr = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	aq = A
	i = a5
	j = gr
	goto bt
bv:
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto az
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
az:
	gu = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[106])))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if co == 0 {
		goto bI
	}
	gw = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	d = gw
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto bK
	}
	u = 727
	goto c
bI:
	gx = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	d = gx
	goto bJ
bK:
	gy = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[106])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if cq == 0 {
		goto bL
	}
	gA = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	f = gA
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	if f != 0 {
		goto bN
	}
	u = 728
	goto c
bL:
	gB = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	f = gB
	goto bM
bN:
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gC = m.G25
	gD = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[107])))
	if cr != gC {
		goto bO
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a7&1 == 0 {
		goto bP
	}
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cs {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cs + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = J
	goto av
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	if B != 0 {
		K = B
		goto av
	}
	ah = f
	bm = 728
	goto A
bR:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ct != 0 {
		goto bS
	}
	cw = cv
bT:
	gM = m.Env.PyLong_FromLong(m, cw+1)
	a = m.M
	B = gM
	goto d
bO:
	gJ = m.G22
	if cr != gJ {
		goto bU
	}
	iy = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gK = m.Env.PyFloat_FromDouble(m, base.F64_add(iy, float64(1)))
	a = m.M
	B = gK
	goto d
bP:
	ct = a7 & 2
	cu = int32(uint32(a7) >> 3)
	if cu == 1 {
		goto bR
	}
	if cu != 2 {
		goto bV
	}
	iq = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	fI = iq<<30 | ir
	if ct != 0 {
		goto bW
	}
	fJ = fI
bX:
	gE = m.Env.PyLong_FromLongLong(m, fJ+1)
	a = m.M
	B = gE
	goto d
bV:
	gF = m.G25
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+48))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	B = gI
	goto d
bW:
	fJ = 0 - fI
	goto bX
bU:
	gL = m.Env.PyNumber_InPlaceAdd(m, f, J)
	a = m.M
	B = gL
	goto d
bS:
	cw = 0 - cv
	goto bT
bA:
	gU = m.Env.PyObject_SetAttr(m, c, cC, K)
	a = m.M
	cE = gU
	goto bB
bC:
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cF {
		goto aA
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aA:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gW = m.G25
	gX = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[107])))
	if cH != gW {
		goto bY
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9&1 == 0 {
		goto bZ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cI + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	aa = L
b1:
	g7 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[108])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if cO == 0 {
		goto b2
	}
	g9 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	D = g9
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	if D != 0 {
		goto b4
	}
	ae = 0
	dG = 730
b5:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	if ae == at {
		goto B
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dH {
		goto B
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dI
	if dI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dJ
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == dJ {
		goto C
	}
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dK {
		goto C
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dL
	if dL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dM
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == dM {
		goto D
	}
	dN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dN {
		goto D
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dO
	if dO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
D:
	dP = *(*int32)(unsafe.Add(a, uint32(O)+92))
	r = *(*int32)(unsafe.Add(a, uint32(dP)))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(dP))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	if r == bc {
		goto b6
	}
	hL = m.G5
	if r != hL {
		goto b7
	}
b6:
	dQ = 0
	if r == dQ {
		goto E
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dR {
		goto E
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dS
	if dS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	dV = 0
	bf = dQ
	s = dV
	t = dV
b8:
	Fn9711(m, O, b+96, b+92, b+88)
	a = m.M
	hM = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[106])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if dX == 0 {
		goto b9
	}
	hO = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	g = hO
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	bg = 738
	if g != 0 {
		goto cb
	}
	aA = 0
	aB = bg
F:
	ew = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bf
	if aC == 0 {
		goto G
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ex {
		goto G
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ey
	if ey != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	ez = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ez {
		goto H
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eA
	if eA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if t == 0 {
		goto I
	}
	eB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eB {
		goto I
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eC
	if eC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD == 0 {
		goto J
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eD {
		goto J
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eE
	if eE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
J:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eF
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE == eF {
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eG {
		goto K
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eH
	if eH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
K:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eI
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == eI {
		goto L
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eJ {
		goto L
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eK
	if eK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bk = aA
	bl = aB
	goto bD
M:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ae = hK
	dG = bb
	goto b5
aB:
	bb = 730
	goto M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	if C == 0 {
		goto aB
	}
	aa = C
	goto b1
cc:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cJ != 0 {
		goto cd
	}
	cM = cL
ce:
	g6 = m.Env.PyLong_FromLong(m, cM+1)
	a = m.M
	C = g6
	goto e
bY:
	g3 = m.G22
	if cH != g3 {
		goto cf
	}
	iz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	g4 = m.Env.PyFloat_FromDouble(m, base.F64_add(iz, float64(1)))
	a = m.M
	C = g4
	goto e
bZ:
	cJ = a9 & 2
	cK = int32(uint32(a9) >> 3)
	if cK == 1 {
		goto cc
	}
	if cK != 2 {
		goto cg
	}
	is = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	it = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	fK = is<<30 | it
	if cJ != 0 {
		goto ch
	}
	fL = fK
ci:
	gY = m.Env.PyLong_FromLongLong(m, fL+1)
	a = m.M
	C = gY
	goto e
cg:
	gZ = m.G25
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+48))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	C = g2
	goto e
ch:
	fL = 0 - fK
	goto ci
cf:
	g5 = m.Env.PyNumber_Add(m, d, L)
	a = m.M
	C = g5
	goto e
cd:
	cM = 0 - cL
	goto ce
b2:
	ha = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	D = ha
	goto b3
b4:
	cP = Fn9828(m, aa, D)
	a = m.M
	if cP < 0 {
		goto aB
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto aC
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aC:
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cS {
		goto aD
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cT
	if cT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if cP == 0 {
		goto cj
	}
	if 1073741823 < ar {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
ck:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cU
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, hc, b+72, int32(-2147483647), cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto aE
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	if cW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ab != 0 {
		goto cl
	}
	bb = 732
	goto M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c4 + 1
cm:
	hf = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[106])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if c6 == 0 {
		goto cn
	}
	hh = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	h = hh
co:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if h != 0 {
		goto cp
	}
	n = d
	E = 738
	goto b
aF:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto f
cj:
	if 1073741823 < ar {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, he, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		goto aG
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ac != 0 {
		goto cr
	}
	bb = 735
	goto M
cl:
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY == 0 {
		c3 = ab
		goto aF
	}
	goto f
cr:
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2
	if c2 != 0 {
		goto f
	}
	c3 = ac
	goto aF
cn:
	hi = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	h = hi
	goto co
cp:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hj = m.G25
	hk = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[107])))
	if c7 != hj {
		goto cs
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ba&1 == 0 {
		goto ct
	}
	hl = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	k = hl
g:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if k != 0 {
		goto cu
	}
	u = 738
	goto c
cv:
	db = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c9 != 0 {
		goto cw
	}
	dc = db
cx:
	hu = m.Env.PyLong_FromLong(m, dc+-1)
	a = m.M
	k = hu
	goto g
cs:
	hr = m.G22
	if c7 != hr {
		goto cy
	}
	iA = *(*float64)(unsafe.Add(a, uint32(h)+8))
	hs = m.Env.PyFloat_FromDouble(m, base.F64_add(iA, float64(-1)))
	a = m.M
	k = hs
	goto g
ct:
	c9 = ba & 2
	da = int32(uint32(ba) >> 3)
	if da == 1 {
		goto cv
	}
	if da != 2 {
		goto cz
	}
	iu = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	fM = iu<<30 | iv
	if c9 != 0 {
		goto cA
	}
	fN = fM
cB:
	hm = m.Env.PyLong_FromLongLong(m, fN+-1)
	a = m.M
	k = hm
	goto g
cz:
	hn = m.G25
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+48))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	hq = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, h, c8)
	a = m.M
	k = hq
	goto g
cA:
	fN = 0 - fM
	goto cB
cy:
	ht = m.Env.PyNumber_InPlaceSubtract(m, h, c8)
	a = m.M
	k = ht
	goto g
cw:
	dc = 0 - db
	goto cx
cu:
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto aH
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	if de != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aH:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	hv = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[106])))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hw)+76))
	if dh == df {
		goto cC
	}
	hx = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, c, dg, k)
	a = m.M
	di = hx
cD:
	if 0 <= di {
		goto cE
	}
	ah = k
	bm = 738
	goto A
cC:
	hy = m.Env.PyObject_SetAttr(m, c, dg, k)
	a = m.M
	di = hy
	goto cD
cE:
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto aI
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dk
	if dk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dl + 1
cF:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dm
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, hA, b+72, int32(-2147483647), dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto aJ
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	if do != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ad == 0 {
		n = d
		E = 740
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		goto aK
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq
	if dq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	as = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aq
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	if as == ds {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	if i == 0 {
		goto O
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		goto O
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	if dw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if j == 0 {
		goto P
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	hB = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[112])))
	hC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hC)+64))
	if dA != 0 {
		goto cG
	}
	hD = m.Env.PyObject_Call(m, e, dz, int32(0))
	a = m.M
	N = hD
aL:
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		goto aM
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	if N == 0 {
		o = d
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dE {
		goto aN
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dF
	if dF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aN:
	aQ = d
	aR = v
	aS = d
	goto ag
cG:
	hE = m.G1
	hF = m.Env.Py_EnterRecursiveCall(m, hE+10679)
	a = m.M
	if hF != 0 {
		goto aO
	}
	dB = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, e, dz, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dB != 0 {
		N = dB
		goto aL
	}
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG != 0 {
		goto aO
	}
	hH = m.G1
	hI = m.G16
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	m.Env.PyErr_SetString(m, hJ, hH+42561)
	a = m.M
aO:
	N = 0
	goto aL
b7:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dT {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dT + 1
cH:
	af = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if af != 0 {
		goto cI
	}
	be = 0
aP:
	bf = r
	s = bd
	t = be
	goto b8
cI:
	dU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dU {
		be = af
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dU + 1
	be = af
	goto aP
b9:
	hP = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	g = hP
	goto ca
cb:
	dY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hQ = m.G25
	hR = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[107])))
	if dY != hQ {
		goto cJ
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bh&1 == 0 {
		goto cK
	}
	hS = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = hS
h:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	if l == 0 {
		aA = g
		aB = bg
		goto F
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d4 {
		goto aQ
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d5
	if d5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aQ:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d6
	h2 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[106])))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(h3)+76))
	if d8 == d6 {
		goto cL
	}
	h4 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, c, d7, l)
	a = m.M
	d9 = h4
cM:
	ea = 0
	if d9 < ea {
		aA = ea
		aB = bg
		goto F
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto aR
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ed {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ed + 1
cN:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, h7, b+72, int32(-2147483647), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ee {
		goto aS
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ef
	if ef != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if ag != 0 {
		goto cO
	}
	aA = bi
	aB = 740
	goto F
cP:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d0 != 0 {
		goto cQ
	}
	d3 = d2
cR:
	h1 = m.Env.PyLong_FromLong(m, d3+-1)
	a = m.M
	l = h1
	goto h
cJ:
	hY = m.G22
	if dY != hY {
		goto cS
	}
	iB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hZ = m.Env.PyFloat_FromDouble(m, base.F64_add(iB, float64(-1)))
	a = m.M
	l = hZ
	goto h
cK:
	d0 = bh & 2
	d1 = int32(uint32(bh) >> 3)
	if d1 == 1 {
		goto cP
	}
	if d1 != 2 {
		goto cT
	}
	iw = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	ix = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	fO = iw<<30 | ix
	if d0 != 0 {
		goto cU
	}
	fP = fO
cV:
	hT = m.Env.PyLong_FromLongLong(m, fP+-1)
	a = m.M
	l = hT
	goto h
cT:
	hU = m.G25
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+48))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	hX = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, g, dZ)
	a = m.M
	l = hX
	goto h
cU:
	fP = 0 - fO
	goto cV
cS:
	h0 = m.Env.PyNumber_InPlaceSubtract(m, g, dZ)
	a = m.M
	l = h0
	goto h
cQ:
	d3 = 0 - d2
	goto cR
cL:
	h5 = m.Env.PyObject_SetAttr(m, c, d7, l)
	a = m.M
	d9 = h5
	goto cM
cO:
	eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eg {
		goto aT
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eh
	if eh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	ei = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bf
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ej
	if aw == ej {
		goto Q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ek {
		goto Q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = el
	if el != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	if s == 0 {
		goto R
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < em {
		goto R
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = en
	if en != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if t == 0 {
		goto S
	}
	eo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eo {
		goto S
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ep
	if ep != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay == 0 {
		goto aU
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if h8 == P {
		goto aU
	}
	h9 = m.Env.PyException_SetTraceback(m, ay, P)
	a = m.M
aU:
	az = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = ay
	if az == 0 {
		goto T
	}
	eq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eq {
		goto T
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = er
	if er != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
T:
	if ax == 0 {
		goto U
	}
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto U
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
U:
	if P == 0 {
		goto V
	}
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	u = dG
	goto c
bw:
	ic = m.G1
	id = m.Env.Py_EnterRecursiveCall(m, ic+10679)
	a = m.M
	if id != 0 {
		goto aV
	}
	eT = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, e, T, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eT != 0 {
		p = eT
		goto ap
	}
	ie = m.Env.PyErr_Occurred(m)
	a = m.M
	if ie != 0 {
		goto aV
	}
	ig = m.G1
	ih = m.G16
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	m.Env.PyErr_SetString(m, ii, ig+42561)
	a = m.M
aV:
	p = 0
	goto ap
bx:
	in = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bn = in
	goto by
bz:
	if Q == 0 {
		goto W
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e0 {
		goto W
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e1
	if e1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e2
	if R == e2 {
		goto X
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e5
	if S == e5 {
		goto Y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e6 {
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e7
	if e7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	e8 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aq
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e9
	if aI == e9 {
		goto Z
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fa {
		goto Z
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fb
	if fb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	if i == 0 {
		goto aa
	}
	fc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fc {
		goto aa
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fd
	if fd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	if j == 0 {
		goto ab
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fe {
		goto ab
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ff
	if ff != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	fg = m.G5
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if !(fh <= 1073741823) {
		aN = fg
		aO = v
		aP = n
		goto r
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(fi))) = fh + 1
	aN = fi
	aO = v
	aP = n
	goto r
}
func Fn11526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, i9, b, ea, dq, dr, eb, ds, ec, dt, ed, ja, jb, ee, jc, b4 int32
	var ef, b5, jd, du, je, b6, eg, dv, dw, eh, dx, ei, jf, b7, ej, aF int32
	var jg, ek, el, jh, ji, jj, aG, c, e, em, jk, en, jl, eo, jm, jn int32
	var Q, f, ep, eq, er, jo, jp, es, jq, et, jr, js, D, R, eu, ev int32
	var ew, ex, jt, ey, ju, ez, jv, jw, eA, eB, eC, eD, jx, eE, jy, eF int32
	var jz, jA, S, eG, eH, eI, jB, dy, eJ, jC, jD, eK, eL, jE, dz, jF int32
	var aH, eM, eN, jG, jH, jI, eO, y, jJ, eP, jK, eQ, jL, jM, u, eR int32
	var eS, eT, jN, eU, jO, eV, jP, jQ, E, aI, eW, eX, eY, jR, jS, jT int32
	var jU, jV, jW, jX, aJ, eZ, e0, e1, e2, aK, e3, e4, jY, jZ, b8, dA int32
	var e5, e6, e7, e8, e9, an, aL, fa, j0, j1, h, fb, fc, fd, fe, ff int32
	var fg, fh, fi, j2, j3, fj, j4, dB, fk, fl, dC, j5, j6, j7, j8, fm int32
	var fn, fo, fp, fq, j9, ka, kb, dD, fr, fs, dE, aM, ft, fu, v, fv int32
	var fw, kc, fx, aN, fy, kd, ke, dF, fz, fA, fB, fC, fD, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, kf, dG, fO, kg, kh, ki, d, kj, fP int32
	var kk, fQ, kl, km, T, fR, fS, fT, fU, r, fV, kn, ko, ao, dH, fW int32
	var fX, fY, kp, kq, kr, ks, kt, ku, kv, kw, fZ, f0, kx, ap, s, ky int32
	var f1, f2, kz, aO, dI, f3, dJ, f4, f5, f6, f7, aP, f8, dK, dL, dM int32
	var kA, kB, dN, f9, kC, kD, kE, kF, dO, ga, aQ, kG, kH, aR, gb, b9 int32
	var aS, gc, gd, ge, gf, gg, kI, dP, gh, kJ, kK, kL, kM, F, kN, gi int32
	var kO, gj, kP, kQ, g, gk, gl, gm, ca, G, kR, kS, H, gn, gp, gq int32
	var gr, gs, kT, gt, kU, gu, kV, kW, p, gv, gw, gx, kX, kY, I, kZ int32
	var gy, k0, gz, k1, k2, q, cb, gA, gB, k3, k4, J, gC, k5, gD, k6 int32
	var gE, k7, k8, z, dQ, gF, gG, k9, gH, la, gI, lb, lc, K, gJ, ld int32
	var le, aq, gK, aT, aU, gL, gM, gN, gO, gP, gQ, lf, lg, dR, dS, gR int32
	var gS, gT, gU, dT, gV, aV, gW, dU, gX, gY, gZ, g0, g1, g2, dV, U int32
	var lh, li, lj, cc, dW, g3, g4, g5, g6, cd, ar, g7, g8, lk, V, g9 int32
	var W, ha, hb, hc, hd, he, hf, hg, hh, hi, ll, hj, lm, hk, ln, lo int32
	var hl, hm, hn, ho, lp, hp, lq, hq, lr, ls, L, lt, lu, as, X, dX int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, lv, hD, lw, hE int32
	var lx, ly, hF, hG, A, N, lz, hH, lA, hI, lB, lC, w, hJ, hK, lD int32
	var lE, x, hL, dY, hM, hN, hO, lF, hP, lG, hQ, lH, lI, B, lJ, hR int32
	var lK, hS, lL, lM, O, hT, hU, hV, hW, hX, hY, dZ, hZ, h0, lN, h1 int32
	var lO, h2, lP, lQ, h3, h4, ce, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, aW, ij, ik, cf, cg, ch, ci, cj, ck, cl, il, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, im, in, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, io, Y, ba, ip, cN, cO, cP, iq, ir, is, it, iu, iv, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, iw, ix, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, iy, iz, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, d9, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, iA, iB, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, iC, iD, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, iE, iF, iG, iH, iI, iJ, iK, iL, i, j, k int32
	var l, n, o, iM, dd, de, df, dg, dh, bX, bY, bZ, b0, b1, iN, iO int32
	var aj, ak, al, am, iP, iQ, P, t, C, iR, iS, di, iT, iU, dj, iV int32
	var iW, dk, iX, iY, iZ, dl, lR, lS, lT, dm, i0, i1, dn, i2, i3, do int32
	var i4, i5, i6, b2, b3 int32
	var lU, lV, lW, lX, i7, i8 int64
	var lY float64
	_, _, _, _, _, _, _ = jg, jj, jV, j8, kb, ki, lT
	dp = 0
	i9 = m.G0
	b = i9 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	ea = m.G1
	lU = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lV
	if l3 == dp {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dq < 0 {
		goto t
	}
	if dq == 0 {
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
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 13991
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF + 21592
	jg = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aW
	}
	ek = aF + 4913
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ek
	if l2 < 2 {
		goto aY
	}
	el = 3
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = el
	jh = m.G15
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, aF+102398, b)
	a = m.M
f:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dn == 0 {
		goto u
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < i2 {
		goto u
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = i3
	if i3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
u:
	do = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if do == 0 {
		goto v
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < i4 {
		goto v
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = i5
	if i5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
v:
	i6 = m.G1
	Fn11252(m, i6+13966, 798, i6+2891)
	a = m.M
	b2 = b
	b3 = 0
g:
	m.G0 = b2 + 176
	return b3
t:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dm == 0 {
		goto f
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < i0 {
		goto f
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = i1
	if i1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dl + 13991
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dl + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl + 21592
	lR = m.G15
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_Format(m, lS, dl+102398, b+96)
	a = m.M
	goto t
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = em + 1
a0:
	jk = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[115])))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if eo == 0 {
		goto a1
	}
	jm = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, c, en)
	a = m.M
	Q = jm
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	f = 0
	if Q != 0 {
		goto a3
	}
	ba = 799
h:
	ip = 0
	i = e
	j = b
	k = ip
	l = f
	n = ba
	o = ip
a:
	iM = m.G1
	Fn11252(m, iM+13966, n, iM+2891)
	a = m.M
	dd = i
	de = j
	df = k
	dg = l
	dh = o
L:
	if dh == 0 {
		aj = dd
		ak = de
		al = df
		am = dg
		goto w
	}
	bX = dd
	bY = de
	bZ = df
	b0 = dg
	b1 = dh
M:
	iN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iN {
		aj = bX
		ak = bY
		al = bZ
		am = b0
		goto w
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iO
	if iO != 0 {
		aj = bX
		ak = bY
		al = bZ
		am = b0
		goto w
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	aj = bX
	ak = bY
	al = bZ
	am = b0
w:
	if al == 0 {
		P = aj
		t = ak
		C = am
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iP {
		P = aj
		t = ak
		C = am
		goto c
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iQ
	if iQ != 0 {
		P = aj
		t = ak
		C = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	P = aj
	t = ak
	C = am
c:
	iR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iR {
		goto N
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iS
	if iS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	di = *(*int32)(unsafe.Add(a, uint32(t)+152))
	if di == 0 {
		goto x
	}
	iT = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < iT {
		goto x
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = iU
	if iU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
x:
	dj = *(*int32)(unsafe.Add(a, uint32(t)+156))
	if dj == 0 {
		goto y
	}
	iV = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iV {
		goto y
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = iW
	if iW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
y:
	dk = *(*int32)(unsafe.Add(a, uint32(t)+160))
	if dk == 0 {
		b2 = t
		b3 = C
		goto g
	}
	iX = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < iX {
		b2 = t
		b3 = C
		goto g
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = iY
	if iY != 0 {
		b2 = t
		b3 = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	b2 = t
	b3 = C
	goto g
G:
	switch l2 + -2 {
	case 0:
		dv = dp
		goto O
	case 1:
		goto a4
	default:
		goto aV
	}
H:
	ja = m.G1
	jb = Fn11405(m, l3, l1+l2<<2, b+128, b+152, l2, dq, ja+13991)
	a = m.M
	if jb < 0 {
		goto t
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ee != 0 {
		b5 = ee
		goto a5
	}
	jc = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[116])))
	ef = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ef {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ef + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = b4
a5:
	if 1 < uint32(l2) {
		aG = b5
		goto b
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b+152+l2<<2)))
	if jd == 0 {
		iZ = l2
		goto K
	}
	du = l2 + 1
	if du == 2 {
		aG = b5
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(b+152+du<<2)))
	if je == 0 {
		iZ = du
		goto K
	}
	aG = b5
	goto b
I:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ed = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ed {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = ed + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dt
	goto H
J:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ec {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ec + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	goto I
aU:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < eb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = eb + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dr
	goto J
O:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < eh {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = eh + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ei = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ei {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = ei + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dx
	if dv != 0 {
		aG = dv
		goto b
	}
	jf = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[116])))
	ej = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ej {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ej + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	aG = b7
	goto b
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eg {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eg + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	dv = b6
	goto O
aW:
	ek = aF + 5666
	goto aX
aY:
	el = 2
	goto aZ
a1:
	jn = m.Env.PyObject_GetAttr(m, c, en)
	a = m.M
	Q = jn
	goto a2
i:
	if ag == 0 {
		goto z
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iE {
		goto z
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iF
	if iF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	if ah == 0 {
		goto A
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iG {
		goto A
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iH
	if iH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if ai == 0 {
		goto B
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iI {
		goto B
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iJ
	if iJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if af == 0 {
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iK {
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		goto a
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iL
	if iL != 0 {
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	i = Z
	j = aa
	k = ab
	l = ac
	n = ad
	o = ae
	goto a
P:
	iC = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iC {
		Z = c2
		aa = c3
		ab = c4
		ac = c5
		ad = c6
		ae = c7
		af = c8
		ag = c9
		ah = da
		ai = db
		goto i
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = iD
	if iD != 0 {
		Z = c2
		aa = c3
		ab = c4
		ac = c5
		ad = c6
		ae = c7
		af = c8
		ag = c9
		ah = da
		ai = db
		goto i
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	Z = c2
	aa = c3
	ab = c4
	ac = c5
	ad = c6
	ae = c7
	af = c8
	ag = c9
	ah = da
	ai = db
	goto i
j:
	if bW == 0 {
		Z = bM
		aa = bN
		ab = bO
		ac = bP
		ad = bQ
		ae = bR
		af = bS
		ag = bT
		ah = bU
		ai = bV
		goto i
	}
	c2 = bM
	c3 = bN
	c4 = bO
	c5 = bP
	c6 = bQ
	c7 = bR
	c8 = bS
	c9 = bT
	da = bU
	db = bV
	dc = bW
	goto P
k:
	iA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iA {
		bM = at
		bN = au
		bO = av
		bP = ax
		bQ = ay
		bR = az
		bS = aA
		bT = aB
		bU = aC
		bV = aD
		bW = aE
		goto j
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iB
	if iB != 0 {
		bM = at
		bN = au
		bO = av
		bP = ax
		bQ = ay
		bR = az
		bS = aA
		bT = aB
		bU = aC
		bV = aD
		bW = aE
		goto j
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	bM = at
	bN = au
	bO = av
	bP = ax
	bQ = ay
	bR = az
	bS = aA
	bT = aB
	bU = aC
	bV = aD
	bW = aE
	goto j
l:
	d9 = 0
	if bD == d9 {
		bM = bB
		bN = bC
		bO = d9
		bP = bE
		bQ = bF
		bR = bG
		bS = bH
		bT = bI
		bU = bJ
		bV = bK
		bW = bL
		goto j
	}
	at = bB
	au = bC
	av = d9
	aw = bD
	ax = bE
	ay = bF
	az = bG
	aA = bH
	aB = bI
	aC = bJ
	aD = bK
	aE = bL
	goto k
Q:
	iy = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iy {
		bB = cQ
		bC = cR
		bD = cS
		bE = cT
		bF = cU
		bG = cV
		bH = cW
		bI = cY
		bJ = cZ
		bK = c0
		bL = c1
		goto l
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iz
	if iz != 0 {
		bB = cQ
		bC = cR
		bD = cS
		bE = cT
		bF = cU
		bG = cV
		bH = cW
		bI = cY
		bJ = cZ
		bK = c0
		bL = c1
		goto l
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	bB = cQ
	bC = cR
	bD = cS
	bE = cT
	bF = cU
	bG = cV
	bH = cW
	bI = cY
	bJ = cZ
	bK = c0
	bL = c1
	goto l
m:
	if bw == 0 {
		bB = bp
		bC = bq
		bD = br
		bE = bs
		bF = bt
		bG = bu
		bH = bv
		bI = bx
		bJ = by
		bK = bz
		bL = bA
		goto l
	}
	cQ = bp
	cR = bq
	cS = br
	cT = bs
	cU = bt
	cV = bu
	cW = bv
	cX = bw
	cY = bx
	cZ = by
	c0 = bz
	c1 = bA
	goto Q
C:
	iw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iw {
		bp = bd
		bq = be
		br = bf
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		bw = bk
		bx = bl
		by = bm
		bz = bn
		bA = bo
		goto m
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ix
	if ix != 0 {
		bp = bd
		bq = be
		br = bf
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		bw = bk
		bx = bl
		by = bm
		bz = bn
		bA = bo
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bp = bd
	bq = be
	br = bf
	bs = bg
	bt = bh
	bu = bi
	bv = bj
	bw = bk
	bx = bl
	by = bm
	bz = bn
	bA = bo
	goto m
R:
	bb = 0
	bc = ir
	bd = e
	be = b
	bf = bb
	bg = f
	bh = is
	bi = bb
	bj = it
	bk = bb
	bl = iu
	bm = iv
	bn = bb
	bo = bb
	goto C
n:
	iq = 0
	ir = cN
	is = cO
	it = cP
	iu = iq
	iv = iq
	goto R
a3:
	ep = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ep {
		goto S
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eq
	if eq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = er
	jo = m.G5
	if Q != jo {
		A = e
		N = er
		goto T
	}
	jp = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[117])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if et == 0 {
		goto be
	}
	jr = m.T0[et].(func(*base.Module, int32, int32) int32)(m, c, es)
	a = m.M
	D = jr
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	if D != 0 {
		goto bg
	}
	ba = 800
	goto h
U:
	ba = 803
	goto h
V:
	Y = 0
	bc = io
	bd = e
	be = b
	bf = Y
	bg = f
	bh = 804
	bi = d
	bj = Y
	bk = Y
	bl = Y
	bm = Y
	bn = Y
	bo = Y
	goto C
o:
	if aX == 0 {
		bp = aY
		bq = aZ
		br = a0
		bs = a1
		bt = a2
		bu = a3
		bv = a4
		bw = a5
		bx = a6
		by = a7
		bz = a8
		bA = a9
		goto m
	}
	bc = aX
	bd = aY
	be = aZ
	bf = a0
	bg = a1
	bh = a2
	bi = a3
	bj = a4
	bk = a5
	bl = a6
	bm = a7
	bn = a8
	bo = a9
	goto C
W:
	im = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < im {
		aX = cz
		aY = cA
		aZ = cB
		a0 = cD
		a1 = cE
		a2 = cF
		a3 = cG
		a4 = cH
		a5 = cI
		a6 = cJ
		a7 = cK
		a8 = cL
		a9 = cM
		goto o
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = in
	if in != 0 {
		aX = cz
		aY = cA
		aZ = cB
		a0 = cD
		a1 = cE
		a2 = cF
		a3 = cG
		a4 = cH
		a5 = cI
		a6 = cJ
		a7 = cK
		a8 = cL
		a9 = cM
		goto o
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	aX = cz
	aY = cA
	aZ = cB
	a0 = cD
	a1 = cE
	a2 = cF
	a3 = cG
	a4 = cH
	a5 = cI
	a6 = cJ
	a7 = cK
	a8 = cL
	a9 = cM
	goto o
p:
	cz = cm
	cA = cn
	cB = co
	cC = cp
	cD = cq
	cE = cr
	cF = cs
	cG = ct
	cH = 0
	cI = cu
	cJ = cv
	cK = cw
	cL = cx
	cM = cy
	goto W
D:
	cm = d0
	cn = e
	co = b
	cp = d1
	cq = d2
	cr = f
	cs = d3
	ct = d4
	cu = d5
	cv = 0
	cw = d6
	cx = d7
	cy = d8
	goto p
q:
	il = 0
	d0 = cf
	d1 = cg
	d2 = ch
	d3 = ci
	d4 = cj
	d5 = ck
	d6 = il
	d7 = il
	d8 = cl
	goto D
X:
	ik = 0
	cf = ij
	cg = g
	ch = ik
	ci = 808
	cj = d
	ck = p
	cl = ik
	goto q
Y:
	aW = 0
	at = e
	au = b
	av = aW
	aw = ig
	ax = f
	ay = ih
	az = d
	aA = ii
	aB = aW
	aC = aW
	aD = aW
	aE = aW
	goto k
bh:
	i = dX
	j = b
	k = hG
	l = f
	n = 812
	o = d
	goto a
Z:
	d0 = h9
	d1 = ia
	d2 = ib
	d3 = ic
	d4 = d
	d5 = p
	d6 = id
	d7 = 0
	d8 = ie
	goto D
bi:
	h8 = 0
	h9 = cd
	ia = ar
	ib = h8
	ic = ca
	id = U
	ie = h8
	goto Z
bj:
	hZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hZ {
		goto aa
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h0
	if h0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	lN = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[118])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(lO)+76))
	if h2 == 0 {
		goto bk
	}
	lP = m.T0[h2].(func(*base.Module, int32, int32, int32) int32)(m, c, h1, O)
	a = m.M
	h3 = lP
bl:
	h4 = 0
	if h4 <= h3 {
		goto bm
	}
	ce = 0
	at = A
	au = b
	av = x
	aw = O
	ax = f
	ay = 815
	az = N
	aA = h4
	aB = ce
	aC = ce
	aD = ce
	aE = ce
	goto k
ab:
	dZ = 0
	c2 = hT
	c3 = b
	c4 = hU
	c5 = f
	c6 = hV
	c7 = hW
	c8 = dZ
	c9 = dZ
	da = dZ
	db = hX
	dc = hY
	goto P
T:
	lz = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[115])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if hI == 0 {
		goto bn
	}
	lB = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, c, hH)
	a = m.M
	w = lB
bo:
	hJ = 814
	if w != 0 {
		goto bp
	}
	i = A
	j = b
	k = 0
	l = f
	n = hJ
	o = N
	goto a
be:
	js = m.Env.PyObject_GetAttr(m, c, es)
	a = m.M
	D = js
	goto bf
bg:
	R = Fn11452(m, D, e, 1)
	a = m.M
	if R != 0 {
		goto bq
	}
	eu = 0
	gn = eu
	gp = D
	gq = 800
	gr = eu
br:
	gs = 0
	hr = gn
	hs = gp
	ht = gs
	hu = gq
	hv = gr
	hw = gs
bs:
	cf = hr
	cg = hs
	ch = ht
	ci = hu
	cj = hv
	ck = hw
	cl = 0
	goto q
bt:
	hx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hx {
		goto ac
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hy
	if hy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	hz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hz {
		goto ad
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hA
	if hA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hB {
		goto ae
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hC
	if hC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	lv = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[117])))
	lw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(lw)+76))
	if hE == 0 {
		goto bu
	}
	lx = m.T0[hE].(func(*base.Module, int32, int32, int32) int32)(m, c, hD, 0)
	a = m.M
	hF = lx
bv:
	hG = 0
	if hF < hG {
		goto bh
	}
	A = dX
	N = d
	goto T
bw:
	kT = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[119])))
	kU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if gu == 0 {
		goto bx
	}
	kV = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, H, gt)
	a = m.M
	p = kV
by:
	if p != 0 {
		goto bz
	}
	gv = 0
	cf = G
	cg = g
	ch = gv
	ci = ca
	cj = d
	ck = gv
	cl = H
	goto q
bq:
	ev = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ev {
		goto af
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ew
	if ew != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ex
	jt = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[117])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ju)+76))
	if ez == ex {
		goto bA
	}
	jv = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, c, ey, R)
	a = m.M
	eA = jv
bB:
	eB = 0
	if eB <= eA {
		goto bC
	}
	cN = R
	cO = 800
	cP = eB
	goto n
bA:
	jw = m.Env.PyObject_SetAttr(m, c, ey, R)
	a = m.M
	eA = jw
	goto bB
bC:
	eC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eC {
		goto ag
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eD
	if eD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	jx = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[117])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if eF == 0 {
		goto bD
	}
	jz = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	S = jz
bE:
	if S != 0 {
		goto bF
	}
	ba = 801
	goto h
bD:
	jA = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	S = jA
	goto bE
bF:
	eG = m.Env.PyObject_Size(m, S)
	a = m.M
	if eG == -1 {
		cN = S
		cO = 801
		cP = 0
		goto n
	}
	eH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eH {
		goto ah
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eI
	if eI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	if 4 < eG {
		goto bG
	}
	jB = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[120])))
	eJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < eJ {
		P = e
		t = b
		C = dy
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = eJ + 1
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[120])))
	P = e
	t = b
	C = jD
	goto c
bG:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eK
	eL = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[121])))
	dz = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[122])))
	jF = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jE, dz, jF)
	a = m.M
	if aH == eK {
		goto bH
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eM {
		y = aH
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eM + 1
	y = aH
ai:
	jJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[123])))
	jK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if eQ == 0 {
		goto bI
	}
	jL = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, y, eP)
	a = m.M
	u = jL
bJ:
	if u != 0 {
		goto bK
	}
	eR = 0
	eZ = eR
	e0 = 803
	e1 = eR
	e2 = y
bL:
	aK = 0
	cQ = e
	cR = b
	cS = eZ
	cT = f
	cU = e0
	cV = e1
	cW = aK
	cX = e2
	cY = aK
	cZ = aK
	c0 = aK
	c1 = aK
	goto Q
bH:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto bM
	}
	jG = m.G17
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, eN, jH)
	a = m.M
	if jI == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	eO = Fn11271(m, dz)
	a = m.M
	if eO == 0 {
		goto U
	}
	y = eO
	goto ai
bI:
	jM = m.Env.PyObject_GetAttr(m, y, eP)
	a = m.M
	u = jM
	goto bJ
d:
	kj = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[117])))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if fQ == 0 {
		goto bN
	}
	kl = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, c, fP)
	a = m.M
	T = kl
bO:
	if T != 0 {
		goto bP
	}
	i = e
	j = b
	k = fh
	l = f
	n = 804
	o = d
	goto a
bQ:
	fL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fL {
		goto aj
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fM
	if fM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	fN = 803
	kf = Fn11413(m)
	a = m.M
	if kf != 0 {
		ba = fN
		goto h
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dG
	fO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO + 21592
	kg = m.G35
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, fO+44210, b+80)
	a = m.M
	i = e
	j = b
	k = dG
	l = f
	n = fN
	o = dG
	goto a
ak:
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	d = fK
	goto d
bR:
	fH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fH {
		d = aN
		goto d
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fI
	if fI != 0 {
		d = aN
		goto d
	}
	fJ = v
	fK = aN
	goto ak
al:
	fG = 0
	at = e
	au = b
	av = fG
	aw = fz
	ax = f
	ay = fA
	az = fG
	aA = fB
	aB = fC
	aC = fD
	aD = fE
	aE = fF
	goto k
bS:
	e3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e3 {
		goto am
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e4
	if e4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	jY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jZ = m.G28
	if jY == jZ {
		goto bT
	}
	e9 = b + 132
	an = 0
	aL = u
	fa = -2147483646
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j1
	h = Fn11261(m, aL, e9, fa)
	a = m.M
	if an == 0 {
		goto E
	}
	fb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fb {
		goto E
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fc
	if fc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fd {
		goto an
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fe
	if fe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	ff = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ff {
		goto ao
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fg
	if fg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ao:
	fh = 0
	if h != 0 {
		goto bV
	}
	i = e
	j = b
	k = fh
	l = f
	n = 803
	o = 0
	goto a
bK:
	eS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eS {
		goto ap
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eT
	if eT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	jN = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[117])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if eV == 0 {
		goto bW
	}
	jP = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, c, eU)
	a = m.M
	E = jP
bX:
	if E != 0 {
		goto bY
	}
	aI = 0
	fz = u
	fA = 803
	fB = aI
	fC = aI
	fD = aI
	fE = aI
	fF = aI
	goto al
bW:
	jQ = m.Env.PyObject_GetAttr(m, c, eU)
	a = m.M
	E = jQ
	goto bX
bY:
	eW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+56))
	if eX == 0 {
		goto bZ
	}
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	if eY != 0 {
		goto b0
	}
bZ:
	jR = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jR
	jS = m.G1
	jT = m.G15
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_Format(m, jU, jS+60018, b+32)
	a = m.M
b1:
	eZ = u
	e0 = 803
	e1 = 0
	e2 = E
	goto bL
b0:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[125])))
	aJ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, E, jX)
	a = m.M
	if aJ != 0 {
		goto bS
	}
	goto b1
bT:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	dA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e5 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = e5 + 1
b2:
	e6 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < e6 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = e6 + 1
b3:
	e7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e7 {
		goto aq
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e8
	if e8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	e9 = b + 128
	an = b8
	aL = dA
	fa = 3
	goto bU
bV:
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j2 = m.G29
	if fi == j2 {
		goto b4
	}
	j3 = m.G12
	if fi != j3 {
		goto b5
	}
	fj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fj != 1 {
		dC = fj
		goto ar
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(j4)))
	fk = *(*int32)(unsafe.Add(a, uint32(dB)))
	if fk <= 1073741823 {
		fs = fk
		dE = dB
		goto as
	}
	aM = dB
at:
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ft {
		d = aM
		goto d
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fu
	if fu == 0 {
		fJ = h
		fK = aM
		goto ak
	}
	d = aM
	goto d
b6:
	fv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fv {
		goto au
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fw
	if fw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	kc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kc)+112))
	aN = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aN == 0 {
		goto bQ
	}
	fy = 0
	kd = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ke = Fn11412(m, kd, 1)
	a = m.M
	if fy <= ke {
		goto bR
	}
	dF = 0
	fz = aN
	fA = 803
	fB = fy
	fC = dF
	fD = dF
	fE = dF
	fF = v
	goto al
av:
	cN = h
	cO = 803
	cP = 0
	goto n
b5:
	v = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if v != 0 {
		goto b6
	}
	goto av
as:
	*(*int32)(unsafe.Add(a, uint32(dE))) = fs + 1
	aM = dE
	goto at
b7:
	dD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741824 <= fr {
		aM = dD
		goto at
	}
	fs = fr
	dE = dD
	goto as
ar:
	if dC < 2 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	j5 = m.G1
	j6 = m.G35
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_Format(m, j7, j5+102482, b+48)
	a = m.M
	goto av
b4:
	fl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fl == 1 {
		goto b7
	}
	dC = fl
	goto ar
b8:
	fm = 0
	fn = 803
	if !(fm <= dC) {
		fo = 0
		ir = h
		is = fn
		it = fo
		iu = fo
		iv = fm
		goto R
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fp
	fq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fq + 21592
	j9 = m.G35
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, fq+44210, b+64)
	a = m.M
	cN = h
	cO = fn
	cP = fp
	goto n
bN:
	km = m.Env.PyObject_GetAttr(m, c, fP)
	a = m.M
	T = km
	goto bO
bP:
	fR = m.Env.PyObject_Size(m, T)
	a = m.M
	if fR == -1 {
		io = T
		goto V
	}
	fS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fS {
		goto aw
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fT
	if fT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aw:
	fU = 0
	r = m.Env.PyLong_FromSsize_t(m, fR)
	a = m.M
	if r == 0 {
		i = e
		j = b
		k = fU
		l = f
		n = 804
		o = d
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kn = m.G25
	ko = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[126])))
	if fV != kn {
		goto b9
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dH&1 == 0 {
		goto ca
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fW {
		s = ao
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fW + 1
	s = ao
ax:
	ky = m.G5
	if r == ky {
		goto ay
	}
	f1 = 1
	if r == s {
		aS = f1
		goto r
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kz = m.G25
	if f2 != kz {
		goto cb
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aO != dI {
		goto cc
	}
	aP = int32(uint32(aO) >> 3)
cd:
	if aP == 0 {
		aS = f1
		goto r
	}
	if aP == 1 {
		goto ce
	}
	f8 = aP<<2 + 8
	dK = s + f8
	dL = r + f8
	dM = aP
cf:
	kA = *(*int32)(unsafe.Add(a, uint32(dL)))
	kB = *(*int32)(unsafe.Add(a, uint32(dK)))
	dN = kA - kB
	if uint32(dM) < 2 {
		aR = dN
		goto az
	}
	f9 = -4
	if dN == 0 {
		dK = dK + f9
		dL = dL + f9
		dM = dM + -1
		goto cf
	}
	aR = dN
az:
	if aR != 0 {
		goto cg
	}
	aS = 1
r:
	gc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gc {
		goto aA
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gd
	if gd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	ge = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ge {
		goto aB
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gf
	if gf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	if aS == 0 {
		goto ch
	}
	gg = 0
	kI = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[120])))
	gh = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < gh {
		bX = e
		bY = b
		bZ = gg
		b0 = dP
		b1 = d
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = gh + 1
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[120])))
	bX = e
	bY = b
	bZ = gg
	b0 = kK
	b1 = d
	goto M
e:
	if ap == 0 {
		io = r
		goto V
	}
	s = ap
	goto ax
ci:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fX != 0 {
		goto cj
	}
	f0 = fZ
ck:
	kx = m.Env.PyLong_FromLong(m, f0+4)
	a = m.M
	ap = kx
	goto e
b9:
	ku = m.G22
	if fV != ku {
		goto cl
	}
	lY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	kv = m.Env.PyFloat_FromDouble(m, base.F64_add(lY, float64(4)))
	a = m.M
	ap = kv
	goto e
ca:
	fX = dH & 2
	fY = int32(uint32(dH) >> 3)
	if fY == 1 {
		goto ci
	}
	if fY != 2 {
		goto cm
	}
	lW = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	lX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	i7 = lW<<30 | lX
	if fX != 0 {
		goto cn
	}
	i8 = i7
co:
	kp = m.Env.PyLong_FromLongLong(m, i8+4)
	a = m.M
	ap = kp
	goto e
cm:
	kq = m.G25
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+48))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, ao, d)
	a = m.M
	ap = kt
	goto e
cn:
	i8 = 0 - i7
	goto co
cl:
	kw = m.Env.PyNumber_Add(m, ao, d)
	a = m.M
	ap = kw
	goto e
cj:
	f0 = 0 - fZ
	goto ck
s:
	aS = base.B2i32(b9 < 1)
	goto r
ce:
	kG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	kH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aR = kG - kH
	goto az
aC:
	ga = 0
	if ga <= dO {
		aS = dO
		goto r
	}
	aQ = 0
	aX = r
	aY = e
	aZ = b
	a0 = s
	a1 = f
	a2 = 804
	a3 = d
	a4 = aQ
	a5 = ga
	a6 = aQ
	a7 = aQ
	a8 = aQ
	a9 = aQ
	goto o
ay:
	kE = m.Env.PyObject_RichCompare(m, r, s, int32(1))
	a = m.M
	kF = Fn11425(m, kE)
	a = m.M
	dO = kF
	goto aC
cb:
	kC = m.G22
	if f2 != kC {
		goto ay
	}
	kD = Fn11527(m, r, s)
	a = m.M
	dO = kD
	goto aC
cc:
	f3 = 3
	dJ = aO & f3
	f4 = dI & f3
	if !(uint32(dJ) <= uint32(f4)) {
		b9 = -1
		goto s
	}
	if !(uint32(f4) <= uint32(dJ)) {
		b9 = 1
		goto s
	}
	f5 = 3
	f6 = int32(uint32(aO) >> (uint(f5) % 32))
	f7 = (f6 - int32(uint32(dI)>>(uint(f5)%32))) * (1 - dJ)
	if f7 != 0 {
		b9 = f7
		goto s
	}
	aP = f6
	goto cd
cg:
	if aO&2 != 0 {
		goto cp
	}
	gb = aR
cq:
	b9 = gb
	goto s
cp:
	gb = 0 - aR
	goto cq
ch:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[127])))
	F = Fn11250(m, kM)
	a = m.M
	if F == 0 {
		i = e
		j = b
		k = fU
		l = f
		n = 807
		o = d
		goto a
	}
	kN = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[128])))
	kO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gj == 0 {
		goto cr
	}
	kP = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, F, gi)
	a = m.M
	g = kP
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	if g != 0 {
		goto ct
	}
	gk = 0
	hT = e
	hU = gk
	hV = 807
	hW = d
	hX = gk
	hY = F
	goto ab
cr:
	kQ = m.Env.PyObject_GetAttr(m, F, gi)
	a = m.M
	g = kQ
	goto cs
ct:
	gl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gl {
		goto aD
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gm
	if gm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aD:
	ca = 807
	G = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[127])))
	H = Fn11250(m, kS)
	a = m.M
	if H != 0 {
		goto bw
	}
	gn = G
	gp = g
	gq = ca
	gr = d
	goto br
bx:
	kW = m.Env.PyObject_GetAttr(m, H, gt)
	a = m.M
	p = kW
	goto by
bz:
	gw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gw {
		goto aE
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gx
	if gx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[127])))
	I = Fn11250(m, kY)
	a = m.M
	if I == 0 {
		ij = G
		goto X
	}
	kZ = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[129])))
	k0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if gz == 0 {
		goto cu
	}
	k1 = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, I, gy)
	a = m.M
	q = k1
cv:
	if q != 0 {
		goto cw
	}
	cb = 0
	cm = G
	cn = e
	co = b
	cp = g
	cq = cb
	cr = f
	cs = 808
	ct = d
	cu = p
	cv = I
	cw = cb
	cx = cb
	cy = cb
	goto p
cu:
	k2 = m.Env.PyObject_GetAttr(m, I, gy)
	a = m.M
	q = k2
	goto cv
cw:
	gA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gA {
		goto aF
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gB
	if gB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[127])))
	J = Fn11250(m, k4)
	a = m.M
	if J == 0 {
		gC = 0
		h9 = G
		ia = g
		ib = gC
		ic = 808
		id = q
		ie = gC
		goto Z
	}
	k5 = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[130])))
	k6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if gE == 0 {
		goto cx
	}
	k7 = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, J, gD)
	a = m.M
	z = k7
cy:
	if z != 0 {
		goto cz
	}
	dQ = 0
	cm = G
	cn = e
	co = b
	cp = g
	cq = dQ
	cr = f
	cs = 808
	ct = d
	cu = p
	cv = J
	cw = q
	cx = dQ
	cy = dQ
	goto p
cx:
	k8 = m.Env.PyObject_GetAttr(m, J, gD)
	a = m.M
	z = k8
	goto cy
cz:
	gF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gF {
		goto aG
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gG
	if gG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	k9 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[117])))
	la = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if gI == 0 {
		goto cA
	}
	lb = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, c, gH)
	a = m.M
	K = lb
cB:
	if K != 0 {
		goto cC
	}
	gJ = 0
	d0 = G
	d1 = g
	d2 = gJ
	d3 = 809
	d4 = d
	d5 = p
	d6 = q
	d7 = z
	d8 = gJ
	goto D
cA:
	lc = m.Env.PyObject_GetAttr(m, c, gH)
	a = m.M
	K = lc
	goto cB
cC:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[126])))
	aq = Fn11415(m, le, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	if aq == 0 {
		gK = 0
		cm = G
		cn = e
		co = b
		cp = g
		cq = gK
		cr = f
		cs = 809
		ct = d
		cu = p
		cv = K
		cw = q
		cx = z
		cy = gK
		goto p
	}
	aT = 0
	aU = Fn11414(m, K, 4, aT, aT, b+168, aT, 1, aT)
	a = m.M
	if aU == 0 {
		gL = 0
		cz = aT
		cA = e
		cB = b
		cC = g
		cD = gL
		cE = f
		cF = 809
		cG = d
		cH = aq
		cI = p
		cJ = K
		cK = q
		cL = z
		cM = gL
		goto W
	}
	gM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gM {
		goto aH
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gN
	if gN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aH:
	gO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gO {
		goto aI
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gP
	if gP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aI:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gQ
	lf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lg = m.G28
	if lf == lg {
		goto cD
	}
	dT = gQ
	gV = -2147483646
	aV = q
	gW = b + 132
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	dU = Fn11261(m, aV, gW, gV)
	a = m.M
	Fn11230(m, dT)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gX {
		goto aJ
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gY
	if gY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	gZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gZ {
		goto aK
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = g0
	if g0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aK:
	g1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g1 {
		goto aL
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g2
	if g2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aL:
	dV = 0
	if dU == dV {
		ij = dV
		goto X
	}
	U = m.Env.PyList_New(m, int32(1))
	a = m.M
	if U != 0 {
		goto cF
	}
	cf = dV
	cg = g
	ch = 0
	ci = ca
	cj = d
	ck = p
	cl = dU
	goto q
cD:
	dR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < gR {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = gR + 1
cG:
	gS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < gS {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = gS + 1
cH:
	gT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gT {
		goto aM
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gU
	if gU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	dT = dS
	gV = 3
	aV = dR
	gW = b + 128
	goto cE
cF:
	lh = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(lh))) = dU
	li = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lj = m.G28
	if li == lj {
		goto cI
	}
	cd = 0
	ar = g
	g7 = b + 132
	g8 = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
	lk = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[131])))
	if V == 0 {
		goto bi
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < g9 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = g9 + 1
cK:
	W = m.Env.PyObject_Vectorcall(m, ar, g7, g8, V)
	a = m.M
	Fn11230(m, cd)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ha {
		goto aN
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hb
	if hb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aN:
	hc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hc {
		goto aO
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hd
	if hd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	he = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < he {
		goto aP
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hf
	if hf != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	hg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hg {
		goto aQ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hh
	if hh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hi
	if W != 0 {
		goto cL
	}
	i = e
	j = b
	k = hi
	l = f
	n = 807
	o = d
	goto a
cI:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < g3 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = g3 + 1
cM:
	g4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g4 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = g4 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cc
	g5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g5 {
		goto aR
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g6
	if g6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aR:
	cd = dW
	ar = cc
	g7 = b + 128
	g8 = 2
	goto cJ
cL:
	ll = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[115])))
	lm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(lm)+76))
	if hk == 0 {
		goto cO
	}
	ln = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, c, hj, W)
	a = m.M
	hl = ln
cP:
	hm = 0
	if hm <= hl {
		goto cQ
	}
	ig = W
	ih = 807
	ii = hm
	goto Y
cO:
	lo = m.Env.PyObject_SetAttr(m, c, hj, W)
	a = m.M
	hl = lo
	goto cP
cQ:
	hn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hn {
		goto aS
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ho
	if ho != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	lp = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[117])))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if hq == 0 {
		goto cR
	}
	lr = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, c, hp)
	a = m.M
	L = lr
cS:
	if L != 0 {
		goto cT
	}
	i = e
	j = b
	k = 0
	l = f
	n = 811
	o = d
	goto a
cR:
	ls = m.Env.PyObject_GetAttr(m, c, hp)
	a = m.M
	L = ls
	goto cS
cT:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[126])))
	as = Fn11415(m, lu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	if as == 0 {
		ig = L
		ih = 811
		ii = 0
		goto Y
	}
	X = 0
	dX = Fn11414(m, L, X, X, b+172, X, X, X, X)
	a = m.M
	if dX != 0 {
		goto bt
	}
	hr = X
	hs = as
	ht = L
	hu = 811
	hv = d
	hw = 0
	goto bs
bu:
	ly = m.Env.PyObject_SetAttr(m, c, hD, int32(0))
	a = m.M
	hF = ly
	goto bv
bn:
	lC = m.Env.PyObject_GetAttr(m, c, hH)
	a = m.M
	w = lC
	goto bo
bp:
	hK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hK {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hK + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	x = m.Env.PyObject_VectorcallMethod(m, lE, b+128, int32(-2147483645), int32(0))
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(w)))
	if hL < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
F:
	if x != 0 {
		goto cW
	}
	i = A
	j = b
	k = 0
	l = f
	n = hJ
	o = N
	goto a
cV:
	dY = hL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dY
	if dY == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hN = dY
cY:
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hO
	if hO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto F
cX:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hM {
		goto F
	}
	hN = hM
	goto cY
cW:
	lF = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[115])))
	lG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if hQ == 0 {
		goto cZ
	}
	lH = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, c, hP)
	a = m.M
	B = lH
c0:
	if B != 0 {
		goto c1
	}
	i = A
	j = b
	k = x
	l = f
	n = 815
	o = N
	goto a
cZ:
	lI = m.Env.PyObject_GetAttr(m, c, hP)
	a = m.M
	B = lI
	goto c0
c1:
	lJ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[118])))
	lK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if hS == 0 {
		goto c2
	}
	lL = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, B, hR)
	a = m.M
	O = lL
c3:
	if O != 0 {
		goto bj
	}
	hT = A
	hU = x
	hV = 815
	hW = N
	hX = 0
	hY = B
	goto ab
c2:
	lM = m.Env.PyObject_GetAttr(m, B, hR)
	a = m.M
	O = lM
	goto c3
bk:
	lQ = m.Env.PyObject_SetAttr(m, c, h1, O)
	a = m.M
	h3 = lQ
	goto bl
bm:
	h5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h5 {
		goto aT
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h6
	if h6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	h7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if !(h7 <= 1073741823) {
		dd = A
		de = b
		df = x
		dg = x
		dh = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h7 + 1
	dd = A
	de = b
	df = x
	dg = x
	dh = N
	goto L
}
func Fn11627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, gF, b, cu, a5, cv, bD, cw, bE, cx, bF, cy, gG, gH, bG, cz int32
	var bH, cA, bI, cB, a6, gI, gJ, gK, gL, gM, cC, cD, bJ, bK, gN, bL int32
	var bM, al, am, gO, gP, gQ, gR, cE, an, cF, bN, C, gS, gT, av, D int32
	var O, gU, gV, e, G, cG, cH, gW, gX, f, H, gY, gZ, j, K, cI int32
	var cJ, g0, bO, g1, aw, cK, cL, g2, g3, g4, cM, L, g5, cN, g6, cO int32
	var g7, g8, B, bP, a7, cP, cQ, cR, g9, ha, cS, ao, cT, bQ, cU, cV int32
	var cW, cX, bR, k, cY, cZ, bS, hb, c0, hc, c1, hd, he, E, c2, c3 int32
	var hf, hg, c, c4, bT, c5, c6, c7, c8, hh, hi, c9, l, da, db, ap int32
	var ax, hj, bU, U, hk, dc, bV, dd, bW, de, hl, V, I, J, hm, df int32
	var hn, dg, ho, hp, n, hq, hr, hs, ht, dh, di, dj, dk, bX, hu, dl int32
	var a8, bY, hv, hw, hx, dm, dn, hy, hz, ay, do, dp, dq, hA, hB, aq int32
	var dr, ds, dt, hC, hD, du, o, dv, dw, dx, hE, dy, hF, dz, hG, hH int32
	var i, dA, a9, dB, dC, hI, hJ, dD, hK, hL, hM, W, dE, hN, hO, dF int32
	var hP, hQ, hR, X, hS, hT, bZ, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, b0, dY, dZ, b1, b2, b3, d0 int32
	var d1, ar, b4, d2, hU, Y, P, hV, d3, hW, hX, hY, hZ, h0, b5, d4 int32
	var b6, d5, h1, d6, b7, d7, h2, h3, b8, d8, p, d9, ea, h4, h5, eb int32
	var Z, ec, ed, h6, h7, d, ee, az, ef, eg, eh, h8, h9, aA, aB, ei int32
	var ej, b9, ca, ek, el, aa, ba, bb, aC, ia, Q, em, en, cb, cc, ib int32
	var eo, ic, ep, id, ie, as, eq, er, cd, ig, ih, bc, es, et, eu, ev int32
	var bd, ii, ij, R, ik, ew, il, ex, im, in, F, ey, ez, eA, io, ip int32
	var eB, at, eC, ce, eD, eE, eF, cf, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var iq, eO, eP, eQ, cg, ir, be, ab, bf, bg, ac, is, it, iu, iv, eR int32
	var eS, eT, iw, aD, eU, ix, iy, iz, ch, ad, iA, aE, eV, iB, iC, iD int32
	var ci, ae, iE, iF, eW, iG, iH, eX, eY, eZ, e0, e1, aF, e2, e3, e4 int32
	var e5, e6, e7, S, cj, e8, e9, iI, bh, fa, bi, bj, fb, ck, cl, cm int32
	var aG, aH, aI, aJ, aK, fc, aL, fd, aM, aN, bk, fe, ff, fg, fh, fi int32
	var fj, fk, N, cn, iJ, fl, fm, co, fn, aO, fo, cp, fp, fq, aP, aQ int32
	var fr, fs, ft, bl, fu, fv, fw, fx, fy, fz, au, bm, bn, iK, iL, bo int32
	var fA, fB, fC, fD, fE, fF, bp, fG, fH, fI, cq, af, ag, ah, ai, aj int32
	var ak, fJ, bq, fK, fL, fM, fN, aR, fO, fP, T, cr, cs, br, fQ, fR int32
	var fS, fT, fU, fV, bs, g, q, r, s, t, u, h, v, w, x, y int32
	var z, A, bt, fW, fX, fY, fZ, f0, f1, bu, f2, f3, bv, f4, f5, f6 int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, bw int32
	var gs, gt, bx, gu, gv, by, gw, gx, a3, bz, iM, iN, iO, bA, gy, gz int32
	var bB, gA, gB, bC, gC, gD, gE, a4 int32
	var iP, iQ int64
	_, _, _ = gK, iL, iO
	ct = 0
	gF = m.G0
	b = gF - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = m.G1
	iP = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iQ
	if l3 == ct {
		goto ae
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 < 0 {
		goto c
	}
	if a5 == 0 {
		goto ae
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto aU
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 61772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 21592
	gI = m.G15
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, a6+102398, b)
	a = m.M
d:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bB == 0 {
		goto l
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gA {
		goto l
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gB
	if gB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
l:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bC == 0 {
		goto m
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gC {
		goto m
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gD
	if gD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
m:
	gE = m.G1
	Fn11252(m, gE+61754, 2328, gE+2891)
	a = m.M
	a4 = 0
e:
	m.G0 = b + 128
	return a4
c:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bA == 0 {
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gy {
		goto d
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gz
	if gz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bz + 61772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bz + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bz + 21592
	iM = m.G15
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_Format(m, iN, bz+102398, b+32)
	a = m.M
	goto c
aX:
	a3 = am + 2
	goto b
aY:
	a3 = am + 3
	goto b
aZ:
	a3 = l2 + bK
	goto b
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[135])))
	av = Fn11248(m, gT, C, C, C, C)
	a = m.M
	if av != 0 {
		goto a0
	}
	D = 0
	g = D
	q = C
	r = D
	s = D
	t = D
	u = D
	h = D
	v = 2335
	w = D
	x = D
	y = D
	z = D
	A = D
a:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bt == 0 {
		goto n
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fW {
		goto n
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fX
	if fX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fY {
		goto o
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fZ
	if fZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f0 {
		goto p
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f1
	if f1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bu == 0 {
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f2 {
		goto q
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f3
	if f3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
q:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv == 0 {
		goto r
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f4 {
		goto r
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f5
	if f5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	f6 = m.G1
	Fn11252(m, f6+61754, v, f6+2891)
	a = m.M
	aS = 0
	aT = q
	aU = r
	aV = s
	aW = t
	aX = u
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
a1:
	if aX == 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	if aV == 0 {
		goto t
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f9 {
		goto t
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ga
	if ga != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	if aW == 0 {
		goto u
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gb {
		goto u
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gc
	if gc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	if a2 == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gd {
		goto v
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ge
	if ge != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	if aU == 0 {
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gf {
		goto w
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gg
	if gg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
w:
	if a1 == 0 {
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gh {
		goto x
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gi
	if gi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
x:
	if a0 == 0 {
		goto y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gj {
		goto y
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gk
	if gk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
y:
	if aT == 0 {
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		goto z
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gm
	if gm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
z:
	if aY == 0 {
		goto A
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gn {
		goto A
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gp
	if gp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gq {
		goto B
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gr
	if gr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw == 0 {
		goto C
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gs {
		goto C
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gt
	if gt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
C:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx == 0 {
		goto D
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gu {
		goto D
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gv
	if gv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
D:
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == 0 {
		a4 = aS
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gw {
		a4 = aS
		goto e
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gx
	if gx != 0 {
		a4 = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	a4 = aS
	goto e
ah:
	cC = 3
	cD = l2 & cC
	if cD == cC {
		bM = l2
		goto a2
	}
	bJ = b + 64 + l2<<2
	bK = 0
a3:
	gN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if gN == 0 {
		goto aZ
	}
	bL = bK + 1
	if cD^bL != 3 {
		bJ = bJ + 4
		bK = bL
		goto a3
	}
	bM = l2 + bL
a2:
	if uint32(l2) < 3 {
		goto f
	}
	al = b + 64 + bM<<2
	am = bM
a4:
	gO = *(*int32)(unsafe.Add(a, uint32(al)))
	if gO == 0 {
		a3 = am
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if gP != 0 {
		goto a5
	}
	a3 = am + 1
	goto b
aU:
	gL = m.G1
	gM = Fn11405(m, l3, cv, b+80, b+64, l2, a5, gL+61772)
	a = m.M
	if gM < 0 {
		goto c
	}
	goto ah
ae:
	if l2 != 3 {
		goto aW
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cz {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cz + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cA + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cB {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cB + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	goto f
af:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cy {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cy + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	gG = m.G1
	gH = Fn11405(m, l3, cv, b+80, b+64, l2, a5, gG+61772)
	a = m.M
	if gH < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto ah
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cx {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cx + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	goto af
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cw {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cw + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	goto ag
a5:
	gQ = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if gQ == 0 {
		goto aX
	}
	gR = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if gR == 0 {
		goto aY
	}
	cE = am + 4
	if cE != 3 {
		al = al + 16
		am = cE
		goto a4
	}
	goto f
a0:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[136])))
	e = Fn11248(m, gV, O, O, O, O)
	a = m.M
	if e == 0 {
		G = 0
		g = G
		q = O
		r = G
		s = G
		t = G
		u = av
		h = G
		v = 2336
		w = G
		x = G
		y = G
		z = G
		A = G
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cG {
		goto ai
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cH
	if cH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ai:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[137])))
	f = m.Env.PyNumber_Add(m, cF, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	if f == 0 {
		H = 0
		g = H
		q = O
		r = H
		s = H
		t = H
		u = e
		h = H
		v = 2338
		w = H
		x = H
		y = H
		z = H
		A = H
		goto a
	}
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[138])))
	j = m.Env.PyNumber_Add(m, cF, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	if j == 0 {
		K = 0
		g = K
		q = O
		r = K
		s = f
		t = K
		u = e
		h = K
		v = 2339
		w = K
		x = K
		y = K
		z = K
		A = K
		goto a
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cI
	cJ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[121])))
	bO = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[139])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bO, g1)
	a = m.M
	if aw == cI {
		goto bc
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cK {
		L = aw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cK + 1
	L = aw
aj:
	g5 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[140])))
	g6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if cO == 0 {
		goto bd
	}
	g7 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, L, cN)
	a = m.M
	B = g7
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	bP = 2340
	if B != 0 {
		goto bf
	}
	a7 = 0
	fQ = L
	fR = a7
	fS = a7
	fT = bP
	fU = a7
	fV = a7
bg:
	bs = 0
	g = fQ
	q = fR
	r = bs
	s = f
	t = j
	u = e
	h = fS
	v = fT
	w = fU
	x = fV
	y = bs
	z = bs
	A = bs
	goto a
E:
	br = 0
	fQ = br
	fR = cr
	fS = br
	fT = cs
	fU = br
	fV = br
	goto bg
ak:
	cr = 0
	cs = 2340
	goto E
bc:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bh
	}
	g2 = m.G17
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, cL, g3)
	a = m.M
	if g4 == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cM = Fn11271(m, bO)
	a = m.M
	if cM == 0 {
		goto ak
	}
	L = cM
	goto aj
bd:
	g8 = m.Env.PyObject_GetAttr(m, L, cN)
	a = m.M
	B = g8
	goto be
bf:
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cP {
		goto al
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	if cQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cR + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	cS = 0
	ao = m.Env.PyObject_VectorcallMethod(m, ha, b+80, int32(-2147483646), cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto F
	}
	bQ = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		cV = bQ
		goto bj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU
bj:
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	if cW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cX
	if ao == cX {
		cr = cS
		cs = bP
		goto E
	}
	bR = 0
	k = Fn11442(m, ao, 1, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	if k == bR {
		cr = bR
		cs = bP
		goto E
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cY {
		goto am
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cZ
	if cZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bS
	hb = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[142])))
	hc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if c1 == bS {
		goto bk
	}
	hd = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, e, c0)
	a = m.M
	E = hd
bl:
	if E == 0 {
		goto an
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = c2 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	c3 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	c = m.Env.PyObject_VectorcallMethod(m, hg, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c4 < 1073741824 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
G:
	if c == 0 {
		goto an
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c8 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	c9 = 0
	l = m.Env.PyObject_VectorcallMethod(m, hi, b+80, int32(-2147483646), c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if l != 0 {
		goto bp
	}
	ap = 0
	g = ap
	q = c9
	r = c
	s = f
	t = j
	u = e
	h = ap
	v = 2343
	w = ap
	x = ap
	y = ap
	z = ap
	A = k
	goto a
bk:
	he = m.Env.PyObject_GetAttr(m, e, c0)
	a = m.M
	E = he
	goto bl
an:
	T = 0
	g = T
	q = T
	r = T
	s = f
	t = j
	u = e
	h = T
	v = 2342
	w = T
	x = T
	y = T
	z = T
	A = k
	goto a
bn:
	bT = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c6 = bT
br:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c7
	if c7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto G
bq:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c5 {
		goto G
	}
	c6 = c5
	goto br
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bU = hj
bs:
	U = *(*int32)(unsafe.Add(a, uint32(bU)))
	if U == 0 {
		goto bt
	}
	hk = m.G5
	if U != hk {
		goto bu
	}
bt:
	dc = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if dc != 0 {
		bU = dc
		goto bs
	}
	bV = 0
	V = bV
	I = bV
	J = bV
bv:
	hm = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[146])))
	hn = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if dg == 0 {
		goto bw
	}
	ho = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, bN, df)
	a = m.M
	n = ho
bx:
	if n != 0 {
		goto by
	}
	d1 = 2345
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ar = d1
g:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	hU = m.G17
	if d2 == b4 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(hU)))
	if Y == P {
		goto H
	}
	hV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hV)+84))
	if d3&67108864 == 0 {
		goto bA
	}
	hW = Fn11272(m, Y, P)
	a = m.M
	b8 = hW
ap:
	if b8 == 0 {
		goto h
	}
H:
	d8 = m.G1
	Fn11252(m, d8+61754, ar, d8+2891)
	a = m.M
	Fn11253(m, ax, b+120, b+124, b+116)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d9 + 1
bB:
	ea = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[148])))
	eb = 0
	Z = Fn11248(m, h5, b+80, 1, eb, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	ec = 2351
	if Z != 0 {
		goto bC
	}
	ed = 0
	ck = ed
	cl = ec
	cm = ed
aq:
	aG = 0
	aH = ck
	aI = cl
	aJ = cm
i:
	aK = aG
	fc = aH
	aL = 0
	fd = aI
	aM = aJ
bD:
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	if aL == bk {
		goto I
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fe {
		goto I
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ff
	if ff != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	if aM == 0 {
		goto J
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fg {
		goto J
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh
	if fh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	if aK == 0 {
		goto K
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		goto K
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fj
	if fj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	fk = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	N = *(*int32)(unsafe.Add(a, uint32(fk)))
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(fk))) = cn
	if N == cn {
		goto bE
	}
	iJ = m.G5
	if N != iJ {
		goto bF
	}
bE:
	if N == 0 {
		goto L
	}
	fl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fl {
		goto L
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fm
	if fm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	fp = 0
	fq = cn
	aP = fp
	aQ = fp
bG:
	Fn11253(m, aN, b+112, b+108, b+104)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fr {
		goto ar
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fs
	if fs != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	ft = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fq
	if bl == 0 {
		goto M
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fu {
		goto M
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fv
	if fv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
M:
	if aQ == 0 {
		goto N
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fw {
		goto N
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fx
	if fx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
N:
	if aP == 0 {
		goto O
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fy {
		goto O
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fz
	if fz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
O:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn == 0 {
		goto as
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if iK == au {
		goto as
	}
	iL = m.Env.PyException_SetTraceback(m, bn, au)
	a = m.M
as:
	bo = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = bn
	if bo == 0 {
		goto P
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fA {
		goto P
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fB
	if fB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
P:
	if bm == 0 {
		goto Q
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fC {
		goto Q
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fD
	if fD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Q:
	if au == 0 {
		goto R
	}
	fE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fE {
		goto R
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fF
	if fF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	fG = fc
	fH = fd
	fI = bp
bH:
	cq = 0
	af = cq
	ag = fG
	ah = cq
	ai = fH
	aj = fI
	ak = cq
S:
	fJ = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = V
	if bq == 0 {
		goto T
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fK {
		goto T
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fL
	if fL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
T:
	if I == 0 {
		goto U
	}
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fM {
		goto U
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fN
	if fN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	aR = 0
	if J == aR {
		g = af
		q = ag
		r = c
		s = f
		t = j
		u = e
		h = ah
		v = ai
		w = aR
		x = aj
		y = ak
		z = l
		A = k
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		g = af
		q = ag
		r = c
		s = f
		t = j
		u = e
		h = ah
		v = ai
		w = aR
		x = aj
		y = ak
		z = l
		A = k
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		g = af
		q = ag
		r = c
		s = f
		t = j
		u = e
		h = ah
		v = ai
		w = aR
		x = aj
		y = ak
		z = l
		A = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = af
	q = ag
	r = c
	s = f
	t = j
	u = e
	h = ah
	v = ai
	w = aR
	x = aj
	y = ak
	z = l
	A = k
	goto a
bu:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dd + 1
bI:
	bW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < de {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = de + 1
bJ:
	hl = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	V = U
	I = bW
	J = hl
	goto bv
bw:
	hp = m.Env.PyObject_GetAttr(m, bN, df)
	a = m.M
	n = hp
	goto bx
h:
	fG = b4
	fH = ar
	fI = 0
	goto bH
at:
	aG = cd
	aH = d
	aI = fb
	aJ = 0
	goto i
au:
	is = m.G23
	if an == is {
		goto av
	}
	it = m.G24
	if an == it {
		goto av
	}
	iu = m.G5
	if an != iu {
		goto bK
	}
av:
	iv = m.G23
	eT = base.B2i32(an == iv)
bL:
	if eT != 0 {
		goto bM
	}
	S = ac
V:
	cj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cj
	if cj != 0 {
		goto bN
	}
	e8 = 0
	g = e8
	q = be
	r = c
	s = f
	t = j
	u = e
	h = e8
	v = 2366
	w = ab
	x = bf
	y = bg
	z = l
	A = S
	goto a
by:
	hq = m.G23
	if n == hq {
		goto aw
	}
	hr = m.G24
	if n == hr {
		goto aw
	}
	hs = m.G5
	if n != hs {
		goto bO
	}
aw:
	ht = m.G23
	di = base.B2i32(n == ht)
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto ax
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	if di == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bX = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hu
	dl = b + 84
	a8 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[150])))
	bY = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[151])))
	if bY != hv {
		goto bQ
	}
	dm = 24
bR:
	dn = *(*int32)(unsafe.Add(a, uint32(a8+dm)))
	if dn == 0 {
		goto az
	}
	hy = m.T0[dn].(func(*base.Module, int32, int32, int32, int32) int32)(m, a8, dl, -2147483646, 0)
	a = m.M
	ay = hy
bS:
	if ay != 0 {
		goto bT
	}
	d1 = 2346
	goto bz
W:
	d0 = 0
	af = d0
	ag = b1
	ah = d0
	ai = b2
	aj = b3
	ak = aq
	goto S
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b0 = 2345
	dY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dY {
		ar = b0
		goto g
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dZ
	if dZ != 0 {
		ar = b0
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ar = b0
	goto g
bO:
	dh = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dh < 0 {
		goto bU
	}
	di = dh
	goto bP
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hB, b+80, int32(-2147483645), int32(0))
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto aA
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if aq != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ar = 2347
	goto g
az:
	hz = m.Env.PyObject_VectorcallDict(m, a8, dl, int32(-2147483646), int32(0))
	a = m.M
	ay = hz
	goto bS
bQ:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+85)))
	if hw&8 == 0 {
		goto az
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bY)+28))
	dm = hx
	goto bR
bT:
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto aB
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ay
bW:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	du = 0
	o = m.Env.PyObject_VectorcallMethod(m, hD, b+80, int32(-2147483646), du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aC
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	if o == 0 {
		b1 = du
		b2 = 2359
		b3 = 0
		goto W
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	hE = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[154])))
	hF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if dz == dx {
		goto bY
	}
	hG = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, e, dy)
	a = m.M
	i = hG
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	dA = 2360
	a9 = 0
	if i == a9 {
		b1 = a9
		b2 = dA
		b3 = o
		goto W
	}
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dB + 1
b0:
	dC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hI = m.G9
	hJ = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[155])))
	if dC == hI {
		goto b1
	}
	hK = m.G33
	if dC != hK {
		goto b2
	}
b1:
	hL = Fn11577(m, o, dD)
	a = m.M
	W = hL
b3:
	if W != 0 {
		goto b4
	}
	af = 0
	ag = a9
	ah = i
	ai = 2361
	aj = o
	ak = aq
	goto S
bY:
	hH = m.Env.PyObject_GetAttr(m, e, dy)
	a = m.M
	i = hH
	goto bZ
b2:
	hM = m.Env.PyObject_GetItem(m, o, dD)
	a = m.M
	W = hM
	goto b3
b4:
	dE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hN = m.G9
	hO = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[156])))
	if dE == hN {
		goto b5
	}
	hP = m.G33
	if dE != hP {
		goto b6
	}
b5:
	hQ = Fn11577(m, o, dF)
	a = m.M
	X = hQ
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	if X != 0 {
		goto b8
	}
	af = W
	ag = a9
	ah = i
	ai = 2361
	aj = o
	ak = aq
	goto S
b6:
	hR = m.Env.PyObject_GetItem(m, o, dF)
	a = m.M
	X = hR
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bZ = m.Env.PyObject_VectorcallMethod(m, hT, b+80, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto aD
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dH
	if dH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	dI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dI {
		goto aE
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dJ
	if dJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aE:
	dK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dK {
		goto aF
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dL
	if dL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto aG
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aG:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dP
	if bZ == dP {
		b1 = dM
		b2 = dA
		b3 = o
		goto W
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dQ
	if I == dQ {
		goto X
	}
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	if V == 0 {
		goto Y
	}
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto Y
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	dV = 0
	if J == dV {
		goto Z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dW {
		goto Z
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dX
	if dX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	be = dV
	ab = bZ
	bf = o
	bg = aq
	ac = k
	goto au
bA:
	hX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+84))
	if -1 < hY {
		goto j
	}
	if -1 < d3 {
		goto j
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if hZ&1073741824 == 0 {
		goto j
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if h0&64 == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if b5 == 0 {
		goto b9
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if d4 < 1 {
		goto h
	}
	b6 = b5 + 16
	d5 = d4
ca:
	h1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if h1 == P {
		goto H
	}
	d6 = d5 + -1
	if d6 == 0 {
		goto h
	}
	b6 = b6 + 4
	d5 = d6
	goto ca
j:
	h3 = m.Env.PyErr_GivenExceptionMatches(m, Y, P)
	a = m.M
	b8 = h3
	goto ap
b9:
	b7 = Y
cb:
	if b7 == 0 {
		goto cc
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	if d7 != P {
		b7 = d7
		goto cb
	}
	goto H
cc:
	h2 = m.G20
	b8 = base.B2i32(P == h2)
	goto ap
bC:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[147])))
	d = Fn11255(m, Z, h7)
	a = m.M
	if d == 0 {
		ee = 0
		aG = Z
		aH = ee
		aI = ec
		aJ = ee
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
	if az == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	ef = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ef {
		goto aH
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eg
	if eg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eh + 1
cd:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h9 = m.G28
	if h8 == h9 {
		goto ce
	}
	aa = d
	ba = -2147483645
	bb = b + 80 | 4
	aC = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	ia = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ia
	Q = Fn11261(m, aa, bb, ba)
	a = m.M
	Fn11230(m, aC)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < em {
		goto aI
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = en
	if en != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	cb = 2352
	cc = 0
	if Q == cc {
		ck = d
		cl = cb
		cm = cc
		goto aq
	}
	ib = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[158])))
	ic = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if ep == 0 {
		goto cf
	}
	id = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, Q, eo)
	a = m.M
	as = id
cg:
	if as != 0 {
		goto ch
	}
	aK = 0
	fc = d
	aL = Q
	fd = cb
	aM = cc
	goto bD
ce:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ei {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ei + 1
ci:
	ej = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ej {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ej + 1
cj:
	b9 = 4
	ca = b + 80
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		aa = aA
		ba = b9
		bb = ca
		aC = aB
		goto ab
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		aa = aA
		ba = b9
		bb = ca
		aC = aB
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aa = aA
	ba = b9
	bb = ca
	aC = aB
	goto ab
cf:
	ie = m.Env.PyObject_GetAttr(m, Q, eo)
	a = m.M
	as = ie
	goto cg
ch:
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eq {
		goto aJ
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	if er != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	bc = Fn11261(m, ih, b+84, -2147483647)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < es {
		goto aK
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = et
	if et != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aK:
	if bc == 0 {
		fb = cb
		goto at
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eu {
		goto aL
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ev
	if ev != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aL:
	bd = 2354
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[139])))
	R = Fn11250(m, ij)
	a = m.M
	if R == 0 {
		fb = bd
		goto at
	}
	ik = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[140])))
	il = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if ex == 0 {
		goto ck
	}
	im = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, R, ew)
	a = m.M
	F = im
cl:
	if F == 0 {
		aG = cd
		aH = d
		aI = bd
		aJ = R
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ey {
		goto aM
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ez
	if ez != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aM:
	eA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eA {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eA + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	eB = 0
	at = m.Env.PyObject_VectorcallMethod(m, ip, b+80, int32(-2147483646), eB)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eC {
		goto ac
	}
	ce = eC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ce
	if ce != 0 {
		eE = ce
		goto cn
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eD {
		goto ac
	}
	eE = eD
cn:
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eF
	if eF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	if at == 0 {
		ck = d
		cl = bd
		cm = eB
		goto aq
	}
	cf = 0
	eG = Fn11442(m, at, 1, cf)
	a = m.M
	if eG == cf {
		aG = at
		aH = d
		aI = bd
		aJ = cf
		goto i
	}
	eH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eH {
		goto aN
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eI
	if eI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eJ {
		goto aO
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eK
	if eK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aO:
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eL + 1
co:
	eM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eM {
		goto aP
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eN
	if eN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aP:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11230(m, iq)
	a = m.M
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eP {
		goto aQ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eQ
	if eQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aQ:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ir = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11230(m, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg
	Fn11254(m, ax, I, V, J)
	a = m.M
	be = d
	ab = l
	bf = eO
	bg = cg
	ac = eG
	goto au
ck:
	in = m.Env.PyObject_GetAttr(m, R, ew)
	a = m.M
	F = in
	goto cl
k:
	g = 0
	q = be
	r = c
	s = f
	t = j
	u = e
	h = bi
	v = bj
	w = ab
	x = bf
	y = bg
	z = l
	A = ac
	goto a
bK:
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if eR <= eS {
		eT = eS
		goto bL
	}
	bi = eR
	bj = 2363
	goto k
ad:
	bi = 0
	bj = 2364
	goto k
bM:
	iw = m.G1
	aD = m.Env.PyObject_Str(m, an)
	a = m.M
	if aD == 0 {
		eU = 0
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = eU
		bi = eU
		bj = 2364
		goto k
	}
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[159])))
	iy = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	iz = m.G11
	if iy != iz {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	ad = aD
cq:
	iA = m.G1
	aE = m.Env.PyObject_Str(m, ac)
	a = m.M
	if aE != 0 {
		goto cr
	}
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eV
	bi = eV
	bj = 2364
	goto k
cp:
	ch = Fn11487(m, aD, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	if ch == 0 {
		goto ad
	}
	ad = ch
	goto cq
cr:
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[159])))
	iC = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	iD = m.G11
	if iC != iD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	ae = aE
ct:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	eW = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	iG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eY = 25
	eZ = 31
	e0 = 2
	e1 = 7
	aF = Fn11488(m, b+80, 3, iG+iH+1, eX<<(uint(eY)%32)>>(uint(eZ)%32)+int32(uint32(eX)>>(uint(e0)%32))&e1|(eW<<(uint(eY)%32)>>(uint(eZ)%32)+int32(uint32(eW)>>(uint(e0)%32))&e1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	if aF == 0 {
		goto ad
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e2 {
		goto aR
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e3
	if e3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e4 {
		goto aS
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e5
	if e5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e6 {
		S = aF
		goto V
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e7
	if e7 != 0 {
		S = aF
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	S = aF
	goto V
cs:
	ci = Fn11487(m, aE, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	if ci == 0 {
		goto ad
	}
	ae = ci
	goto ct
bN:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		bh = cj
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e9 + 1
	iI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bh = iI
cu:
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = S
	fa = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fa {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = fa + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aS = bh
	aT = be
	aU = c
	aV = f
	aW = j
	aX = e
	aY = ab
	aZ = bf
	a0 = bg
	a1 = l
	a2 = S
	goto a1
bF:
	co = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fn {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fn + 1
cw:
	aO = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aO != 0 {
		goto cx
	}
	cp = 0
aT:
	fq = N
	aP = cp
	aQ = co
	goto bG
cx:
	fo = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fo {
		cp = aO
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fo + 1
	cp = aO
	goto aT
}
