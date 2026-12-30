//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p55"
	"unsafe"
)

func Fn299(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G17
	d = m.G18
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn4308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hH = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hH
	jN = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a5 + 10922
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5 + 27538
	hK = m.G15
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, a5+124398, b)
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
	Fn4106(m, hF+10906, 1137, hF+3479)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ + 10922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bQ + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bQ + 27538
	jK = m.G15
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_Format(m, jL, bQ+124398, b+32)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[2])))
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
	Fn4106(m, hq+10906, av, hq+3479)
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
	hO = Fn4198(m, l3, cQ, b+80, b+64, l2, a4, hN+10922)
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
	hJ = Fn4198(m, l3, cQ, b+80, b+64, l2, a4, hI+10922)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[3])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[4])))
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
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[5])))
	c9 = Fn4223(m, K, h7)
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
	z = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[6])))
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
	ic = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[7])))
	b3 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[8])))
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
	ij = m.G12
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
	aC = Fn4115(m, N, a7, a8)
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
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[9])))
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
	ie = m.G22
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, dw, ig)
	a = m.M
	if ih == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	dx = Fn4119(m, b3)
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
	in = m.G14
	if dO == in {
		goto bU
	}
	io = m.G13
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
	is = m.G14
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
	i7 = m.G12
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
	bn = Fn4115(m, T, bm, bl)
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
	i8 = m.G58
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
	ja = Fn4120(m, U, F)
	a = m.M
	cy = ja
aC:
	if cy == 0 {
		G = q
		goto l
	}
I:
	fY = m.G1
	Fn4106(m, fY+10906, q, fY+3479)
	a = m.M
	Fn4107(m, a9, b+124, b+116, b+120)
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
	ji = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[7])))
	cz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[10])))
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
	i = Fn4115(m, V, b+84, -2147483647)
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
	jn = m.G27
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
	jA = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	jC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ga = 25
	gb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aQ = Fn4245(m, b+80, 3, jC+ga, gb<<(uint(ga)%32)>>31+int32(uint32(gb)>>2)&7)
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
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[13])))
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
	Fn4107(m, aR, b+112, b+108, b+104)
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
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[14])))
	ah = Fn4115(m, iy, b+84, -2147483647)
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
	d9 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[15])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[7])))
	ch = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[16])))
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
	en = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[15])))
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
	iu = m.G25
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = Fn4144(m, dZ, iv)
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
	iW = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[7])))
	cm = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[17])))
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
	i2 = m.G12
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
	i3 = Fn4115(m, S, bh, bg)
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
	iF = m.G22
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, ek, iG)
	a = m.M
	if iH == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	el = Fn4119(m, ch)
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
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[18])))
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
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[14])))
	B = Fn4115(m, iN, b+84, -2147483647)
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
	aG = Fn4116(m, C, ci, ci)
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
		iQ = Fn4243(m, j, B)
		a = m.M
		C = iQ
		goto a1
	}
cB:
	iR = Fn4244(m, j, B)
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
	iV = m.G12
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
	aJ = Fn4115(m, R, be, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	Fn4091(m, aI)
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
	aH = Fn4217(m, p, ai, 0)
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
	iY = m.G22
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
	cn = Fn4119(m, cm)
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
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[19])))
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
	jg = m.G24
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
	jk = m.G22
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, f1, jl)
	a = m.M
	if jm == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	f2 = Fn4119(m, cz)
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
	jo = m.G26
	if cB != jo {
		goto cS
	}
	jp = m.G26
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
	js = m.G10
	if cB == js {
		jt = m.G10
		ju = *(*int32)(unsafe.Add(a, uint32(jt)+44))
		jv = m.T0[ju].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		br = jv
		goto be
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[20])))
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
func Fn7712(m *base.Module, l0 int32) int32 {
	a := m.M
	var gW, d, gX, cj, gY, gZ, g0, ck, cl, a6, br, cm, cn, co, cp, cq int32
	var cr, bs, g1, g2, g3, g4, bt, cs, bu, ct, g5, cu, bv, g6, cv, g7 int32
	var cw, cx, cy, cz, cA, cB, cC, bw, r, aG, cD, cE, bx, g8, g9, an int32
	var a7, ac, ha, hb, cF, cG, hc, cH, cI, by, aH, hd, he, bz, a8, bA int32
	var bB, a9, ba, bC, bb, bD, bE, hf, hg, cJ, cK, bc, hh, bd, cL, cM int32
	var hi, cN, cO, hj, ad, cP, hk, cQ, hl, cR, hm, cS, hn, cT, ho, cU int32
	var hp, cV, cW, cX, bF, hq, hr, hs, cY, ht, hu, cZ, aI, c0, c1, c2 int32
	var c3, hv, hw, c4, hx, hy, hz, hA, bG, hB, hC, hD, hE, bH, hF, hG int32
	var c5, hH, hI, E, bI, hJ, hK, ao, hL, hM, hN, c6, ap, bJ, c7, hO int32
	var hP, hQ, c8, c9, da, hR, hS, ae, db, hT, dc, aq, dd, hU, hV, hW int32
	var de, df, dg, dh, bK, hX, hY, hZ, C, di, dj, be, dk, ar, dl, h0 int32
	var h1, h2, dm, dn, as, do, h3, h4, h5, dp, dq, dr, ds, dt, h6, h7 int32
	var af, du, h8, dv, at, dw, h9, ia, ib, dx, dy, dz, dA, bL, ic, id int32
	var ie, ig, bM, ih, ii, ij, c, R, dB, dC, ik, il, im, in, io, ip int32
	var dD, iq, ir, dE, dF, dG, dH, au, s, dI, dJ, is, it, iu, dK, dL int32
	var iv, iw, ix, bN, dM, iy, iz, iA, aJ, iB, iC, iD, iE, F, iF, aK int32
	var iG, iH, iI, dN, iJ, iK, dO, dP, dQ, dR, bf, G, bO, dS, iL, iM int32
	var iN, aL, iO, iP, iQ, iR, H, iS, aM, iT, iU, iV, dT, iW, iX, dU int32
	var dV, dW, dX, aN, A, dY, dZ, iY, iZ, i0, bP, d0, i1, i2, i3, aO int32
	var i4, i5, i6, i7, I, i8, aP, i9, ja, jb, d1, jc, jd, d2, d3, d4 int32
	var d5, bQ, d6, je, jf, u, jg, aQ, jh, ji, S, jj, d7, jk, d8, jl int32
	var jm, ag, d9, ea, jn, bg, jo, ah, eb, aR, ec, ed, ee, ef, eg, av int32
	var eh, ei, ej, ek, jp, jq, jr, el, em, en, eo, ep, eq, bR, js, jt int32
	var ju, e, T, er, es, jv, jw, jx, jy, jz, jA, et, jB, jC, eu, ev int32
	var ew, ex, aw, t, ey, ez, jD, jE, jF, eA, eB, jG, jH, jI, bS, eC int32
	var jJ, jK, jL, aS, jM, jN, jO, jP, J, jQ, aT, jR, jS, jT, eD, jU int32
	var jV, eE, eF, eG, eH, bh, K, bT, eI, jW, jX, jY, aU, jZ, j0, j1 int32
	var j2, L, j3, aV, j4, j5, j6, eJ, j7, j8, eK, eL, eM, eN, bU, eO int32
	var j9, ka, v, kb, aW, kc, kd, U, ke, eP, kf, eQ, kg, kh, ai, eR int32
	var eS, ki, bi, kj, aj, eT, aX, eU, eV, eW, eX, eY, ax, eZ, e0, e1 int32
	var e2, kk, kl, km, e3, e4, e5, e6, e7, e8, bV, kn, ko, kp, b, D int32
	var e9, fa, kq, kr, ks, fb, fc, kt, ku, kv, fd, fe, kw, kx, ky, kz int32
	var kA, kB, ff, kC, kD, fg, fh, fi, fj, kE, kF, kG, fk, kH, kI, kJ int32
	var kK, fl, fm, kL, kM, kN, fn, kO, kP, kQ, kR, fo, fp, kS, kT, kU int32
	var fq, kV, kW, kX, kY, fr, bW, ak, q, fs, ft, kZ, k0, k1, fu, fv int32
	var k2, k3, k4, fw, fx, k5, k6, k7, bX, fy, k8, k9, la, aY, lb, lc int32
	var ld, le, N, lf, aZ, lg, lh, li, fz, lj, lk, fA, fB, fC, fD, a0 int32
	var B, fE, fF, ll, lm, ln, bY, fG, lo, lp, lq, a1, lr, ls, lt, lu int32
	var O, lv, a2, lw, lx, ly, fH, lz, lA, fI, fJ, fK, fL, bZ, fM, lB int32
	var lC, w, lD, a3, lE, lF, V, lG, fN, lH, fO, lI, lJ, al, fP, fQ int32
	var lK, bj, lL, am, fR, a4, fS, fT, fU, fV, fW, ay, fX, fY, fZ, f0 int32
	var lM, lN, lO, f1, f2, f3, f4, f5, f6, az, f7, f8, lP, lQ, lR, f9 int32
	var ga, bk, gb, gc, gd, b0, b1, b2, b3, b4, ge, gf, gg, gh, gi, bl int32
	var bm, bn, bo, bp, gj, gk, gl, gm, gn, gp, gq, gr, gs, b5, b6, b7 int32
	var b8, b9, gt, gu, gv, ca, l, n, o, p, gw, gx, h, i, j, k int32
	var cb, P, Q, x, y, z, cc, W, X, Y, Z, aa, ab, aA, a5, aB int32
	var aC, aD, aE, aF, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, cd, ce, gL, gM, lS, lT, lU, cf, cg, gN, gO, gP, gQ, f, g int32
	var lV, gR, lW, lX, ch, gS, bq, lY, gT, gU, lZ, l1, l2, l3, l4, l5 int32
	var gV, ci int32
	_, _, _, _, _, _, _, _, _, _, _ = g5, iF, iS, i8, jg, jQ, j3, kb, lf, lv, lD
	gW = m.G0
	d = gW - 256
	m.G0 = d
	gX = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[21])))
	if cj == 0 {
		goto az
	}
	if cj != l0 {
		goto aA
	}
	ci = 0
y:
	m.G0 = d + 256
	return ci
az:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ck {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ck + 1
aB:
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[21]))) = l0
	a6 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[22]))) = a6
	br = 0
	if a6 != 0 {
		goto aC
	}
	f = br
	g = 1
a:
	lV = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[21])))
	if gR == 0 {
		goto aD
	}
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[22])))
	if f^1|base.B2i32(lX == 0) != 0 {
		bq = gR
		goto aE
	}
	ch = m.G1
	Fn7724(m, ch+24149, g, ch+2309)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[21])))
	if gS == 0 {
		goto f
	}
	bq = gS
aE:
	lY = m.G1
	*(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[21]))) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gT {
		goto f
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gU
	if gU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
f:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[21])))
	if l5 != 0 {
		goto aF
	}
	gV = -1
aG:
	ci = gV
	goto y
aA:
	gY = m.G1
	gZ = m.G6
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	m.Env.PyErr_SetString(m, g0, gY+120273)
	a = m.M
	ci = -1
	goto y
aC:
	cm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cm + 1
aH:
	cn = m.G1
	co = m.Env.PyImport_AddModuleRef(m, cn+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[23]))) = co
	if co == 0 {
		f = br
		g = 1
		goto a
	}
	cp = m.G1
	cq = m.Env.PyImport_AddModuleRef(m, cp+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[24]))) = cq
	if cq == 0 {
		f = br
		g = 1
		goto a
	}
	cr = 0
	bs = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[21])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[23])))
	g3 = m.Env.PyObject_SetAttrString(m, g1, bs+95542, g2)
	a = m.M
	if !(cr <= g3) {
		f = cr
		g = 1
		goto a
	}
	g4 = m.G7
	bt = *(*int32)(unsafe.Add(a, uint32(g4)))
	if bt&-65536 == 51314688 {
		goto aI
	}
	cs = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bt) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bt)>>(uint(cs)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bu + 24154
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bu + 54148
	ct = d + 48
	g5 = m.Env.PyOS_snprintf(m, ct, int32(200), bu+72410, d+cs)
	a = m.M
	cu = 1
	bv = 0
	g6 = m.Env.PyErr_WarnEx(m, bv, ct, cu)
	a = m.M
	if g6 < bv {
		f = bv
		g = cu
		goto a
	}
aI:
	cv = 0
	g7 = m.G1
	cw = m.Env.PyTuple_New(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[25]))) = cw
	if cw == 0 {
		f = cv
		g = 1
		goto a
	}
	cx = 0
	cy = m.G1
	cz = m.Env.PyBytes_FromStringAndSize(m, cy+124857, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[26]))) = cz
	if cz == 0 {
		f = cx
		g = 1
		goto a
	}
	cA = 0
	cB = m.G1
	cC = m.Env.PyUnicode_FromStringAndSize(m, cB+124857, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[27]))) = cC
	if cC == 0 {
		f = cA
		g = 1
		goto a
	}
	bw = 0
	r = m.Env.PyBytes_FromStringAndSize(m, bw, int32(2727))
	a = m.M
	if r == bw {
		f = bw
		g = 1
		goto a
	}
	aG = r + 16
	cD = 0
	cE = cD
	bx = cD
aJ:
	g8 = m.G1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8+504560+bx))))
	an = cE
	a7 = g9 | 65280
	ac = bx + 1
aK:
	if a7&1 == 0 {
		goto aL
	}
	ha = m.G1
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha+504560+ac))))
	*(*uint8)(unsafe.Add(a, uint32(aG+an))) = uint8(hb)
	cF = 1
	a9 = an + cF
	ba = ac + cF
aM:
	if 2727 <= uint32(a9) {
		goto aN
	}
	if a7&512 == 0 {
		cE = a9
		bx = ba
		goto aJ
	}
	an = a9
	a7 = int32(uint32(a7) >> 1)
	ac = ba
	goto aK
aN:
	if ba != 1443 {
		goto aO
	}
	bC = 0
	bb = bC
	bD = bC
	bE = bC
aP:
	hf = m.G1
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(hf+504192+bb))))
	cJ = hg & 511
	cK = 0
	bc = m.Env.PyUnicode_DecodeUTF8(m, aG+bD, cJ, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bc
	if bc == cK {
		bd = bc
		goto z
	}
	if uint32(bE) < 22 {
		bd = bc
		goto z
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bd = hh
z:
	if bd != 0 {
		goto aQ
	}
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cL {
		goto l
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	if cM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	f = 0
	g = 1
	goto a
aL:
	cG = ac + 2
	hc = m.G1
	cH = hc + 504560 + ac
	cI = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	by = cI & 255
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(cH+1))))
	if cI <= -1 {
		goto aR
	}
	bz = cG
	a8 = aH
	bA = by
A:
	bB = a8 + 3
	if bB == 0 {
		goto aS
	}
	base.MemoryCopy(m, aG+an, aG+(an-(bA+a8))+-3, bB)
aS:
	a9 = bB + an
	ba = bz
	goto aM
aR:
	if !(base.I32_extend8_s(aH) < 0) {
		bz = cG
		a8 = aH & 31
		bA = aH<<2&384 + by
		goto A
	}
	hd = m.G1
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd+504560+ac+2))))
	bz = ac + 3
	a8 = he
	bA = aH<<7&16256 + by
	goto A
B:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = gP
	g = gQ
	goto a
aO:
	lS = m.G1
	lT = m.G6
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	m.Env.PyErr_SetString(m, lU, lS+71391)
	a = m.M
	cf = 0
	cg = 1
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gN {
		f = cf
		g = cg
		goto a
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gO
	if gO != 0 {
		f = cf
		g = cg
		goto a
	}
	gP = cf
	gQ = cg
	goto B
aT:
	hj = m.G1
	ad = aG + cN
	cP = m.Env.PyBytes_FromStringAndSize(m, ad, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[28]))) = cP
	if cP == 0 {
		goto h
	}
	hk = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, ad+103, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[29]))) = cQ
	if cQ == 0 {
		goto h
	}
	hl = m.G1
	cR = m.Env.PyBytes_FromStringAndSize(m, ad+128, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[30]))) = cR
	if cR == 0 {
		goto h
	}
	hm = m.G1
	cS = m.Env.PyBytes_FromStringAndSize(m, ad+142, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[31]))) = cS
	if cS == 0 {
		goto h
	}
	hn = m.G1
	cT = m.Env.PyBytes_FromStringAndSize(m, ad+204, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[32]))) = cT
	if cT == 0 {
		goto h
	}
	ho = m.G1
	cU = m.Env.PyBytes_FromStringAndSize(m, ad+230, int32(68))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[33]))) = cU
	if cU == 0 {
		goto h
	}
	hp = m.G1
	cV = m.Env.PyBytes_FromStringAndSize(m, ad+298, int32(76))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[34]))) = cV
	if cV == 0 {
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	bF = 120
aU:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq+1017572+bF)))
	hs = m.Env.PyObject_Hash(m, hr)
	a = m.M
	if hs == -1 {
		goto l
	}
	cY = bF + 4
	if cY != 512 {
		bF = cY
		goto aU
	}
	ht = m.Env.PyErr_Occurred(m)
	a = m.M
	if ht != 0 {
		goto g
	}
	hu = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = hu
	cZ = 1
	aI = m.Env.PyTuple_Pack(m, cZ, d)
	a = m.M
	if aI == 0 {
		goto aV
	}
	c0 = m.G1
	c1 = Fn7713(m, 0, c0+877808, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[35]))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c2 {
		c4 = c1
		goto aW
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = c3
	if c3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aX:
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[35])))
	c4 = hw
aW:
	if c4 != 0 {
		goto D
	}
aV:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx == 0 {
		goto D
	}
	f = 1
	g = cZ
	goto a
aQ:
	hi = m.G1
	*(*int32)(unsafe.Add(a, uint32(hi+1017572+bb+120))) = bd
	cN = bD + cJ
	cO = bE + 1
	if cO != 91 {
		bb = bb + 4
		bD = cN
		bE = cO
		goto aP
	}
	goto aT
h:
	cd = 0
	ce = 1
	gL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gL {
		f = cd
		g = ce
		goto a
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gM
	if gM == 0 {
		gP = cd
		gQ = ce
		goto B
	}
	f = cd
	g = ce
	goto a
g:
	gK = 1
	f = gK
	g = gK
	goto a
D:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto g
	}
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[36])))
	if hA == 0 {
		goto aY
	}
	bG = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[21])))
	hC = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[37])))
	hD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[38])))
	hE = m.Env.PyObject_SetAttr(m, hB, hC, hD)
	a = m.M
	if hE < 0 {
		goto g
	}
aY:
	bH = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bH == 0 {
		goto g
	}
	hF = m.G1
	hG = m.Env.PyDict_GetItemString(m, bH, hF+24154)
	a = m.M
	if hG != 0 {
		goto aZ
	}
	c5 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[21])))
	hI = m.Env.PyDict_SetItemString(m, bH, c5+24154, hH)
	a = m.M
	if hI < 0 {
		goto g
	}
aZ:
	E = m.G1
	bI = m.G16
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39]))) = bI
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[40]))) = bI
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[41]))) = bI
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[42]))) = E + 1018052
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[43]))) = E + 1018000
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44]))) = E + 1017988
	hJ = Fn7714(m)
	a = m.M
	if hJ < 0 {
		goto g
	}
	hK = Fn7715(m)
	a = m.M
	if hK < 0 {
		goto g
	}
	ao = 1
	hL = Fn7716(m)
	a = m.M
	if !(0 <= hL) {
		f = ao
		g = 1
		goto a
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[45])))
	c6 = 0
	ap = Fn7717(m, hN, c6, c6)
	a = m.M
	if ap == 0 {
		f = ao
		g = 5
		goto a
	}
	bJ = 0
	c7 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[22])))
	hP = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[45])))
	hQ = m.Env.PyDict_SetItem(m, hO, hP, ap)
	a = m.M
	if bJ <= hQ {
		goto a0
	}
	x = 5
	y = ap
	z = bJ
d:
	cc = 0
	W = x
	X = y
	Y = z
	Z = cc
	aa = cc
	ab = cc
i:
	aA = W
	a5 = X
	aB = Y
	aC = Z
	aD = 0
	aE = aa
	aF = ab
E:
	gy = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gy {
		goto F
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gz
	if gz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	if aD == 0 {
		goto m
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gA {
		goto m
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gB
	if gB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	if aE == 0 {
		goto n
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gC {
		goto n
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gD
	if gD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	if aC == 0 {
		goto o
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gE {
		goto o
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gF
	if gF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	if aF == 0 {
		goto p
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gG {
		goto p
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gH
	if gH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	if aB == 0 {
		f = ao
		g = aA
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gI {
		f = ao
		g = aA
		goto a
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gJ
	if gJ != 0 {
		f = ao
		g = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	f = ao
	g = aA
	goto a
a0:
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto G
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
G:
	da = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[47])))
	ae = Fn7717(m, hS, d+48, 1)
	a = m.M
	if ae == 0 {
		f = 1
		g = 6
		goto a
	}
	db = 6
	hT = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[46])))
	aq = Fn7718(m, ae, dc)
	a = m.M
	if aq == 0 {
		x = db
		y = ae
		z = bJ
		goto d
	}
	dd = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[22])))
	hW = m.Env.PyDict_SetItem(m, hV, dc, aq)
	a = m.M
	if hW < dd {
		h = db
		i = ae
		j = dd
		k = aq
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		goto H
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	dg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dg {
		goto I
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dh
	if dh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	bK = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[50])))
	C = Fn7717(m, hZ, d+48, 2)
	a = m.M
	if C != 0 {
		goto a1
	}
	f = 1
	g = 7
	goto a
e:
	x = P
	y = Q
	z = 0
	goto d
b:
	cb = 0
	aA = h
	a5 = i
	aB = j
	aC = cb
	aD = k
	aE = cb
	aF = cb
	goto E
a1:
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[49])))
	be = 7
	dk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[48])))
	ar = Fn7718(m, C, dk)
	a = m.M
	if ar == 0 {
		P = be
		Q = C
		goto e
	}
	dl = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[22])))
	h2 = m.Env.PyDict_SetItem(m, h1, dk, ar)
	a = m.M
	if h2 < dl {
		h = be
		i = C
		j = dl
		k = ar
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dm {
		goto J
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dn
	if dn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	as = Fn7718(m, C, dj)
	a = m.M
	if as == 0 {
		P = be
		Q = C
		goto e
	}
	do = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[22])))
	h5 = m.Env.PyDict_SetItem(m, h4, dj, as)
	a = m.M
	if h5 < do {
		h = be
		i = C
		j = do
		k = as
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dp {
		goto K
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dq
	if dq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		goto L
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	dt = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[52])))
	af = Fn7717(m, h7, d+48, 1)
	a = m.M
	if af == 0 {
		f = 1
		g = 9
		goto a
	}
	du = 9
	h8 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[51])))
	at = Fn7718(m, af, dv)
	a = m.M
	if at == 0 {
		P = du
		Q = af
		goto e
	}
	dw = 0
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[22])))
	ib = m.Env.PyDict_SetItem(m, ia, dv, at)
	a = m.M
	if ib < dw {
		h = du
		i = af
		j = dw
		k = at
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dx {
		goto M
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dy
	if dy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	dz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dz {
		goto N
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dA
	if dA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	bL = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[22])))
	id = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[53])))
	ie = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[54])))
	ig = m.Env.PyDict_SetItem(m, ic, id, ie)
	a = m.M
	if !(0 <= ig) {
		f = 1
		g = 11
		goto a
	}
	bM = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[55])))
	ii = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[56])))
	ij = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[57])))
	c = Fn7719(m, ih, ii, ij)
	a = m.M
	if c == 0 {
		f = 1
		g = 15
		goto a
	}
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		x = 15
		y = c
		z = 0
		goto d
	}
	dB = 0
	dC = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[58])))
	il = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[59])))
	im = m.Env.PyDict_SetItem(m, R, ik, il)
	a = m.M
	if im < dB {
		gx = dB
		goto O
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)+4))
	io = m.G16
	ip = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[60])))
	if in != io {
		goto a2
	}
	iq = m.Env.PyDict_SetItem(m, c, dD, R)
	a = m.M
	dE = iq
a3:
	dF = 0
	if dE < dF {
		gx = dF
		goto O
	}
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto P
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	au = 27
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		P = au
		Q = c
		goto e
	}
	dI = 0
	dJ = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[61])))
	it = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[62])))
	iu = m.Env.PyDict_SetItem(m, s, is, it)
	a = m.M
	if iu < dI {
		h = au
		i = c
		j = dI
		k = s
		goto b
	}
	dK = 0
	dL = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[63])))
	iw = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[64])))
	ix = m.Env.PyDict_SetItem(m, s, iv, iw)
	a = m.M
	if ix < dK {
		h = au
		i = c
		j = dK
		k = s
		goto b
	}
	bN = 0
	dM = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[65])))
	iz = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[66])))
	iA = m.Env.PyDict_SetItem(m, s, iy, iz)
	a = m.M
	if iA < bN {
		h = au
		i = c
		j = bN
		k = s
		goto b
	}
	aJ = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[67])))
	iC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[56])))
	iD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[22])))
	iE = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[68])))
	F = Fn7720(m, aJ+877696, iB, iC, iD, iE)
	a = m.M
	if F == 0 {
		h = au
		i = c
		j = bN
		k = s
		goto b
	}
	iF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = s
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aK + 1
	if aK == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iH = m.G16
	iI = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[69])))
	if iG != iH {
		goto a4
	}
	iJ = m.Env.PyDict_SetItem(m, c, dN, F)
	a = m.M
	dO = iJ
a5:
	dP = 0
	if dO < dP {
		l = au
		n = c
		o = dP
		p = F
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bf = 30
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		P = bf
		Q = c
		goto e
	}
	bO = 0
	dS = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[65])))
	iM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[70])))
	iN = m.Env.PyDict_SetItem(m, G, iL, iM)
	a = m.M
	if iN < bO {
		l = bf
		n = c
		o = bO
		p = G
		goto c
	}
	aL = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71])))
	iP = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[56])))
	iQ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[22])))
	iR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[72])))
	H = Fn7720(m, aL+877712, iO, iP, iQ, iR)
	a = m.M
	if H == 0 {
		l = bf
		n = c
		o = bO
		p = G
		goto c
	}
	iS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = G
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM + 1
	if aM == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	iT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iU = m.G16
	iV = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[73])))
	if iT != iU {
		goto a6
	}
	iW = m.Env.PyDict_SetItem(m, c, dT, H)
	a = m.M
	dU = iW
a7:
	dV = 0
	if dU < dV {
		h = bf
		i = c
		j = dV
		k = H
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto R
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	aN = 38
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		P = aN
		Q = c
		goto e
	}
	dY = 0
	dZ = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[74])))
	iZ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[75])))
	i0 = m.Env.PyDict_SetItem(m, A, iY, iZ)
	a = m.M
	if i0 < dY {
		h = aN
		i = c
		j = dY
		k = A
		goto b
	}
	bP = 0
	d0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[65])))
	i2 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[48])))
	i3 = m.Env.PyDict_SetItem(m, A, i1, i2)
	a = m.M
	if i3 < bP {
		h = aN
		i = c
		j = bP
		k = A
		goto b
	}
	aO = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[76])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[56])))
	i6 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[22])))
	i7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[77])))
	I = Fn7720(m, aO+877728, i4, i5, i6, i7)
	a = m.M
	if I == 0 {
		h = aN
		i = c
		j = bP
		k = A
		goto b
	}
	i8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = A
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ja = m.G16
	jb = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[78])))
	if i9 != ja {
		goto a8
	}
	jc = m.Env.PyDict_SetItem(m, c, d1, I)
	a = m.M
	d2 = jc
a9:
	d3 = 0
	if d2 < d3 {
		l = aN
		n = c
		o = d3
		p = I
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d4 {
		goto S
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d5
	if d5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	bQ = 0
	d6 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[55])))
	jf = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[25])))
	u = Fn7721(m, je, jf, c)
	a = m.M
	if u != 0 {
		goto ba
	}
	gt = 15
	gu = c
	gv = bQ
bb:
	ca = 0
	W = gt
	X = gu
	Y = ca
	Z = gv
	aa = ca
	ab = ca
	goto i
O:
	h = 15
	i = c
	j = gx
	k = R
	goto b
a2:
	ir = m.Env.PyObject_SetItem(m, c, dD, R)
	a = m.M
	dE = ir
	goto a3
a4:
	iK = m.Env.PyObject_SetItem(m, c, dN, F)
	a = m.M
	dO = iK
	goto a5
c:
	gw = 0
	W = l
	X = n
	Y = o
	Z = gw
	aa = p
	ab = gw
	goto i
a6:
	iX = m.Env.PyObject_SetItem(m, c, dT, H)
	a = m.M
	dU = iX
	goto a7
a8:
	jd = m.Env.PyObject_SetItem(m, c, d1, I)
	a = m.M
	d2 = jd
	goto a9
ba:
	jg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	aQ = 14
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[45])))
	S = Fn7722(m, ji)
	a = m.M
	if S == 0 {
		gp = aQ
		gq = c
		gr = bQ
		gs = u
		goto T
	}
	jj = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[79])))
	jk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if d8 == 0 {
		goto bc
	}
	jl = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, S, d7)
	a = m.M
	ag = jl
bd:
	if ag == 0 {
		gj = aQ
		gk = c
		gl = bQ
		gm = u
		gn = S
		goto U
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d9 {
		goto V
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ea
	if ea != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	jn = m.G18
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jn
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bg
	jo = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[80])))
	if ah == bg {
		bl = aQ
		bm = c
		bn = ag
		bo = u
		bp = bg
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eb {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eb + 1
be:
	aR = m.Env.PyObject_Vectorcall(m, ag, d+52, int32(-2147483648), ah)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ec {
		goto W
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ed
	if ed != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
W:
	ee = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ee {
		goto X
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ef
	if ef != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	if aR == 0 {
		gf = aQ
		gg = c
		gh = u
		gi = bg
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = u
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eg
	av = Fn7723(m, aR, d+52, -2147483647)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eh {
		goto Z
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ei
	if ei != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Z:
	if av == 0 {
		l = aQ
		n = c
		o = eg
		p = u
		goto c
	}
	ej = 0
	ek = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[22])))
	jq = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[55])))
	jr = m.Env.PyDict_SetItem(m, jp, jq, av)
	a = m.M
	if ej <= jr {
		goto bf
	}
	b0 = 15
	b1 = c
	b2 = ej
	b3 = av
	b4 = u
aa:
	ge = 0
	aA = b0
	a5 = b1
	aB = b2
	aC = ge
	aD = b3
	aE = b4
	aF = ge
	goto E
t:
	W = b5
	X = b6
	Y = b7
	Z = b8
	aa = b9
	ab = 0
	goto i
T:
	b5 = gp
	b6 = gq
	b7 = 0
	b8 = gr
	b9 = gs
	goto t
bc:
	jm = m.Env.PyObject_GetAttr(m, S, d7)
	a = m.M
	ag = jm
	goto bd
U:
	W = gj
	X = gk
	Y = 0
	Z = gl
	aa = gm
	ab = gn
	goto i
j:
	W = bl
	X = bm
	Y = bn
	Z = 0
	aa = bo
	ab = bp
	goto i
Y:
	bl = gf
	bm = gg
	bn = 0
	bo = gh
	bp = gi
	goto j
bf:
	el = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < el {
		goto ab
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = em
	if em != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ab:
	en = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < en {
		goto ac
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eo
	if eo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto ad
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eq
	if eq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	bR = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[81])))
	jt = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[56])))
	ju = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[82])))
	e = Fn7719(m, js, jt, ju)
	a = m.M
	if e == 0 {
		f = 1
		g = 57
		goto a
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		x = 57
		y = e
		z = 0
		goto d
	}
	er = 0
	es = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[83])))
	jw = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[84])))
	jx = m.Env.PyDict_SetItem(m, T, jv, jw)
	a = m.M
	if jx < er {
		gc = er
		goto ae
	}
	jy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jz = m.G16
	jA = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[60])))
	if jy != jz {
		goto bg
	}
	jB = m.Env.PyDict_SetItem(m, e, et, T)
	a = m.M
	eu = jB
bh:
	ev = 0
	if eu < ev {
		gc = ev
		goto ae
	}
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ew {
		goto af
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ex
	if ex != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	aw = 69
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		P = aw
		Q = e
		goto e
	}
	ey = 0
	ez = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[85])))
	jE = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[86])))
	jF = m.Env.PyDict_SetItem(m, t, jD, jE)
	a = m.M
	if jF < ey {
		l = aw
		n = e
		o = ey
		p = t
		goto c
	}
	eA = 0
	eB = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[83])))
	jH = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[86])))
	jI = m.Env.PyDict_SetItem(m, t, jG, jH)
	a = m.M
	if jI < eA {
		l = aw
		n = e
		o = eA
		p = t
		goto c
	}
	bS = 0
	eC = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[65])))
	jK = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[66])))
	jL = m.Env.PyDict_SetItem(m, t, jJ, jK)
	a = m.M
	if jL < bS {
		l = aw
		n = e
		o = bS
		p = t
		goto c
	}
	aS = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[87])))
	jN = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[56])))
	jO = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[22])))
	jP = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[88])))
	J = Fn7720(m, aS+877744, jM, jN, jO, jP)
	a = m.M
	if J == 0 {
		l = aw
		n = e
		o = bS
		p = t
		goto c
	}
	jQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = t
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aT + 1
	if aT == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	jR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jS = m.G16
	jT = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[69])))
	if jR != jS {
		goto bi
	}
	jU = m.Env.PyDict_SetItem(m, e, eD, J)
	a = m.M
	eE = jU
bj:
	eF = 0
	if eE < eF {
		h = aw
		i = e
		j = eF
		k = J
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eG {
		goto ag
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eH
	if eH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	bh = 72
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		P = bh
		Q = e
		goto e
	}
	bT = 0
	eI = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[65])))
	jX = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[89])))
	jY = m.Env.PyDict_SetItem(m, K, jW, jX)
	a = m.M
	if jY < bT {
		h = bh
		i = e
		j = bT
		k = K
		goto b
	}
	aU = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[90])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[56])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[22])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[91])))
	L = Fn7720(m, aU+877760, jZ, j0, j1, j2)
	a = m.M
	if L == 0 {
		h = bh
		i = e
		j = bT
		k = K
		goto b
	}
	j3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = K
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
	if aV == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j5 = m.G16
	j6 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[73])))
	if j4 != j5 {
		goto bk
	}
	j7 = m.Env.PyDict_SetItem(m, e, eJ, L)
	a = m.M
	eK = j7
bl:
	eL = 0
	if eK < eL {
		l = bh
		n = e
		o = eL
		p = L
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eM {
		goto ah
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eN
	if eN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ah:
	bU = 0
	eO = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[81])))
	ka = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[25])))
	v = Fn7721(m, j9, ka, e)
	a = m.M
	if v != 0 {
		goto bm
	}
	x = 57
	y = e
	z = bU
	goto d
ae:
	gd = 0
	W = 57
	X = e
	Y = gc
	Z = gd
	aa = T
	ab = gd
	goto i
bg:
	jC = m.Env.PyObject_SetItem(m, e, et, T)
	a = m.M
	eu = jC
	goto bh
bi:
	jV = m.Env.PyObject_SetItem(m, e, eD, J)
	a = m.M
	eE = jV
	goto bj
bk:
	j8 = m.Env.PyObject_SetItem(m, e, eJ, L)
	a = m.M
	eK = j8
	goto bl
bm:
	kb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	aW = 56
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[45])))
	U = Fn7722(m, kd)
	a = m.M
	if U == 0 {
		l = aW
		n = e
		o = bU
		p = v
		goto c
	}
	ke = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[79])))
	kf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if eQ == 0 {
		goto bn
	}
	kg = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, U, eP)
	a = m.M
	ai = kg
bo:
	if ai == 0 {
		bl = aW
		bm = e
		bn = bU
		bo = v
		bp = U
		goto j
	}
	eR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eR {
		goto ai
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eS
	if eS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	ki = m.G18
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ki
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi
	kj = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[80])))
	if aj == bi {
		b5 = aW
		b6 = e
		b7 = bi
		b8 = ai
		b9 = v
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eT {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eT + 1
bp:
	aX = m.Env.PyObject_Vectorcall(m, ai, d+52, int32(-2147483648), aj)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eU {
		goto aj
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eV
	if eV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aj:
	eW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eW {
		goto ak
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eX
	if eX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	if aX != 0 {
		goto bq
	}
	b5 = aW
	b6 = e
	b7 = bi
	b8 = 0
	b9 = v
	goto t
bn:
	kh = m.Env.PyObject_GetAttr(m, U, eP)
	a = m.M
	ai = kh
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = v
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eY
	ax = Fn7723(m, aX, d+52, -2147483647)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eZ {
		goto al
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e0
	if e0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
al:
	if ax == 0 {
		l = aW
		n = e
		o = eY
		p = v
		goto c
	}
	e1 = 0
	e2 = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[22])))
	kl = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[81])))
	km = m.Env.PyDict_SetItem(m, kk, kl, ax)
	a = m.M
	if !(e1 <= km) {
		b0 = 57
		b1 = e
		b2 = e1
		b3 = ax
		b4 = v
		goto aa
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e3 {
		goto am
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e4
	if e4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	e5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e5 {
		goto an
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e6
	if e6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		goto ao
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e8
	if e8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	bV = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[92])))
	ko = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[56])))
	kp = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[93])))
	b = Fn7719(m, kn, ko, kp)
	a = m.M
	if b == 0 {
		f = 1
		g = 88
		goto a
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		x = 88
		y = b
		z = 0
		goto d
	}
	e9 = 0
	fa = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[94])))
	kr = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[95])))
	ks = m.Env.PyDict_SetItem(m, D, kq, kr)
	a = m.M
	if ks < e9 {
		bk = e9
		goto k
	}
	fb = 0
	fc = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[96])))
	ku = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[97])))
	kv = m.Env.PyDict_SetItem(m, D, kt, ku)
	a = m.M
	if kv < fb {
		bk = fb
		goto k
	}
	fd = 0
	fe = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[98])))
	kx = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[95])))
	ky = m.Env.PyDict_SetItem(m, D, kw, kx)
	a = m.M
	if ky < fd {
		bk = fd
		goto k
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kA = m.G16
	kB = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[60])))
	if kz != kA {
		goto br
	}
	kC = m.Env.PyDict_SetItem(m, b, ff, D)
	a = m.M
	fg = kC
bs:
	fh = 0
	if fg < fh {
		bk = fh
		goto k
	}
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fi {
		goto ap
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fj
	if fj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ap:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kF = m.G16
	kG = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[94])))
	if kE != kF {
		goto bt
	}
	kH = m.G5
	kI = m.Env.PyDict_SetItem(m, b, fk, kH)
	a = m.M
	fl = kI
bu:
	fm = 0
	if fm <= fl {
		goto bv
	}
	x = 100
	y = b
	z = fm
	goto d
k:
	gb = 0
	W = 88
	X = b
	Y = bk
	Z = gb
	aa = D
	ab = gb
	goto i
br:
	kD = m.Env.PyObject_SetItem(m, b, ff, D)
	a = m.M
	fg = kD
	goto bs
bt:
	kJ = m.G5
	kK = m.Env.PyObject_SetItem(m, b, fk, kJ)
	a = m.M
	fl = kK
	goto bu
bv:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kM = m.G16
	kN = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[96])))
	if kL != kM {
		goto bw
	}
	kO = m.G5
	kP = m.Env.PyDict_SetItem(m, b, fn, kO)
	a = m.M
	fo = kP
bx:
	fp = 0
	if fp <= fo {
		goto by
	}
	x = 101
	y = b
	z = fp
	goto d
bw:
	kQ = m.G5
	kR = m.Env.PyObject_SetItem(m, b, fn, kQ)
	a = m.M
	fo = kR
	goto bx
by:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kT = m.G16
	kU = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[98])))
	if kS != kT {
		goto bz
	}
	kV = m.G5
	kW = m.Env.PyDict_SetItem(m, b, fq, kV)
	a = m.M
	fr = kW
bA:
	bW = 0
	if bW <= fr {
		goto bB
	}
	x = 102
	y = b
	z = bW
	goto d
bz:
	kX = m.G5
	kY = m.Env.PyObject_SetItem(m, b, fq, kX)
	a = m.M
	fr = kY
	goto bA
bB:
	ak = 104
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		x = ak
		y = b
		z = bW
		goto d
	}
	fs = 0
	ft = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[99])))
	k0 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[100])))
	k1 = m.Env.PyDict_SetItem(m, q, kZ, k0)
	a = m.M
	if k1 < fs {
		l = ak
		n = b
		o = fs
		p = q
		goto c
	}
	fu = 0
	fv = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[101])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[102])))
	k4 = m.Env.PyDict_SetItem(m, q, k2, k3)
	a = m.M
	if k4 < fu {
		l = ak
		n = b
		o = fu
		p = q
		goto c
	}
	fw = 0
	fx = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[103])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[62])))
	k7 = m.Env.PyDict_SetItem(m, q, k5, k6)
	a = m.M
	if k7 < fw {
		l = ak
		n = b
		o = fw
		p = q
		goto c
	}
	bX = 0
	fy = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[65])))
	k9 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[104])))
	la = m.Env.PyDict_SetItem(m, q, k8, k9)
	a = m.M
	if la < bX {
		l = ak
		n = b
		o = bX
		p = q
		goto c
	}
	aY = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[105])))
	lc = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[56])))
	ld = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[22])))
	le = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[106])))
	N = Fn7720(m, aY+877776, lb, lc, ld, le)
	a = m.M
	if N == 0 {
		l = ak
		n = b
		o = bX
		p = q
		goto c
	}
	lf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = q
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
	if aZ == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lh = m.G16
	li = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[107])))
	if lg != lh {
		goto bC
	}
	lj = m.Env.PyDict_SetItem(m, b, fz, N)
	a = m.M
	fA = lj
bD:
	fB = 0
	if fA < fB {
		h = ak
		i = b
		j = fB
		k = N
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fC {
		goto aq
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fD
	if fD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	a0 = 126
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		P = a0
		Q = b
		goto e
	}
	fE = 0
	fF = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[103])))
	lm = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[62])))
	ln = m.Env.PyDict_SetItem(m, B, ll, lm)
	a = m.M
	if ln < fE {
		h = a0
		i = b
		j = fE
		k = B
		goto b
	}
	bY = 0
	fG = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[65])))
	lp = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[108])))
	lq = m.Env.PyDict_SetItem(m, B, lo, lp)
	a = m.M
	if lq < bY {
		h = a0
		i = b
		j = bY
		k = B
		goto b
	}
	a1 = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[109])))
	ls = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[56])))
	lt = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[22])))
	lu = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[110])))
	O = Fn7720(m, a1+877792, lr, ls, lt, lu)
	a = m.M
	if O == 0 {
		h = a0
		i = b
		j = bY
		k = B
		goto b
	}
	lv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = B
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2 + 1
	if a2 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lx = m.G16
	ly = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[111])))
	if lw != lx {
		goto bE
	}
	lz = m.Env.PyDict_SetItem(m, b, fH, O)
	a = m.M
	fI = lz
bF:
	fJ = 0
	if fI < fJ {
		l = a0
		n = b
		o = fJ
		p = O
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fK {
		goto ar
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fL
	if fL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	bZ = 0
	fM = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[92])))
	lC = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[25])))
	w = Fn7721(m, lB, lC, b)
	a = m.M
	if w != 0 {
		goto bG
	}
	gt = 88
	gu = b
	gv = bZ
	goto bb
bC:
	lk = m.Env.PyObject_SetItem(m, b, fz, N)
	a = m.M
	fA = lk
	goto bD
bE:
	lA = m.Env.PyObject_SetItem(m, b, fH, O)
	a = m.M
	fI = lA
	goto bF
bG:
	lD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	a3 = 87
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[45])))
	V = Fn7722(m, lF)
	a = m.M
	if V == 0 {
		gp = a3
		gq = b
		gr = bZ
		gs = w
		goto T
	}
	lG = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[79])))
	lH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(lH)+72))
	if fO == 0 {
		goto bH
	}
	lI = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, V, fN)
	a = m.M
	al = lI
bI:
	if al == 0 {
		gj = a3
		gk = b
		gl = bZ
		gm = w
		gn = V
		goto U
	}
	fP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fP {
		goto as
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fQ
	if fQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	lK = m.G18
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = lK
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bj
	lL = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[80])))
	if am == bj {
		bl = a3
		bm = b
		bn = al
		bo = w
		bp = bj
		goto j
	}
	fR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fR {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = fR + 1
bJ:
	a4 = m.Env.PyObject_Vectorcall(m, al, d+52, int32(-2147483648), am)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fS {
		goto at
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fT
	if fT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
at:
	fU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fU {
		goto au
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fV
	if fV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
au:
	if a4 == 0 {
		gf = a3
		gg = b
		gh = w
		gi = bj
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = w
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fW
	ay = Fn7723(m, a4, d+52, -2147483647)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fX {
		goto av
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fY
	if fY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
av:
	if ay == 0 {
		l = a3
		n = b
		o = fW
		p = w
		goto c
	}
	fZ = 0
	f0 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[22])))
	lN = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[92])))
	lO = m.Env.PyDict_SetItem(m, lM, lN, ay)
	a = m.M
	if fZ <= lO {
		goto bK
	}
	b0 = 88
	b1 = b
	b2 = fZ
	b3 = ay
	b4 = w
	goto aa
bH:
	lJ = m.Env.PyObject_GetAttr(m, V, fN)
	a = m.M
	al = lJ
	goto bI
bK:
	f1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f1 {
		goto aw
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f2
	if f2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aw:
	f3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f3 {
		goto ax
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f4
	if f4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f5 {
		goto ay
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f6
	if f6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ay:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		goto g
	}
	f7 = 0
	f8 = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[22])))
	lQ = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[112])))
	lR = m.Env.PyDict_SetItem(m, lP, lQ, az)
	a = m.M
	if !(f7 <= lR) {
		x = 1
		y = az
		z = f7
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f9 {
		goto f
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ga
	if ga != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto f
aD:
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ != 0 {
		goto f
	}
	l1 = m.G1
	l2 = m.G3
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.Env.PyErr_SetString(m, l3, l1+24149)
	a = m.M
	goto f
aF:
	gV = 0
	goto aG
}
func Fn8442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fG, b, b1, fH, b2, be, bf, b3, bg, fI, fJ, b4, aC, b5, bh, fK int32
	var aD, fL, fM, fN, aE, b6, b7, bi, b8, aF, b9, bj, ca, ac, cb, I int32
	var fO, bk, J, fP, cc, bl, aG, fQ, fR, fS, aH, cd, ce, cf, cg, bm int32
	var ch, fT, W, x, y, ci, fU, bn, fV, ad, cj, ck, fW, fX, fY, bo int32
	var B, fZ, f0, aI, bp, cl, cm, cn, co, s, C, cp, cq, cr, f1, D int32
	var cs, ct, cu, cv, cw, cx, cy, cz, c, cA, cB, cC, cD, cE, cF, cG int32
	var f2, cH, f3, cI, f4, cJ, cK, cL, cM, cN, cO, cP, aJ, cQ, cR, E int32
	var bq, cS, X, cT, Y, cU, z, d, cV, f5, br, f6, ae, cW, cX, f7 int32
	var f8, f9, cY, ga, K, aK, bs, cZ, gb, bt, gc, af, c0, c1, gd, ge int32
	var gf, bu, ag, c2, c3, c4, c5, c6, gg, bv, gh, ah, c7, c8, gi, gj int32
	var gk, gl, gm, c9, gn, da, gp, gq, ai, f, db, gr, dc, gs, dd, gt int32
	var gu, L, aL, gv, gw, bw, de, aM, df, dg, gx, gy, j, dh, gz, di int32
	var gA, dj, gB, gC, i, bx, by, dk, gD, gE, gF, t, dl, gG, gH, dm int32
	var gI, dn, do, gJ, bz, gK, aj, dp, dq, gL, gM, gN, dr, bA, N, gO int32
	var ds, gP, dt, gQ, gR, u, bB, du, dv, dw, bC, gS, gT, aN, bD, dx int32
	var dy, dz, dA, ak, dB, dC, dD, gU, aO, dE, dF, bE, dG, dH, dI, dJ int32
	var bF, g, gV, dK, gW, dL, gX, gY, F, dM, gZ, dN, g0, dO, g1, g2 int32
	var dP, dQ, dR, dS, dT, g3, dU, g4, dV, g5, g6, g7, g8, dW, dX, dY int32
	var bG, bH, dZ, d0, d1, e, g9, ha, hb, hc, d2, hd, d3, bI, d4, bJ int32
	var bK, d5, d6, bL, d7, he, al, d8, bM, bN, d9, hf, ea, bO, Z, hg int32
	var hh, hi, aP, bP, eb, bQ, ec, hj, ed, bR, ee, hk, ef, am, bS, hl int32
	var aQ, eg, eh, hm, hn, aR, ei, ej, ek, el, em, en, bT, eo, G, ep int32
	var eq, ho, bU, hp, an, er, es, hq, hr, hs, et, v, ht, eu, hu, ev int32
	var hv, hw, aa, hx, hy, ao, ap, ew, ex, bV, bW, ey, ez, H, aS, aT int32
	var O, eA, aq, eB, eC, eD, eE, eF, eG, ar, eH, eI, eJ, w, as, aU int32
	var eK, eL, eM, A, eN, hz, eO, eP, eQ, bX, eR, at, eS, bY, eT, au int32
	var av, eU, eV, eW, eX, aV, eY, eZ, e0, e1, e2, e3, ab, aW, aX, hA int32
	var hB, aY, e4, e5, e6, e7, e8, e9, bZ, P, fa, aZ, fb, fc, fd, fe int32
	var aw, ff, fg, a0, a1, ax, ay, az, aA, k, l, h, n, o, r, p int32
	var q, a2, fh, fi, fj, fk, a3, fl, fm, a4, fn, fo, fp, b0, a5, a6 int32
	var a7, a8, a9, ba, bb, fq, fr, Q, R, S, T, U, V, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, bc, fC, fD, bd, fE, fF, aB int32
	var hC int64
	_, _, _, _ = fN, fS, hn, hB
	fG = m.G0
	b = fG - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	b1 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fH
	hC = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hC
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ab
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto l
	}
	if be == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 48184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG + 124857
	fQ = m.G15
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, aG+124398, b)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cd {
		goto m
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ce
	if ce != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	cf = m.G1
	Fn8298(m, cf+48158, 490, cf+2515)
	a = m.M
	aB = 0
i:
	m.G0 = b + 112
	return aB
ad:
	ci = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[115])))
	bn = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[116])))
	fV = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fU, bn, fV)
	a = m.M
	if ad == 0 {
		goto aJ
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	B = ad
aL:
	fZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f0 = m.G12
	if fZ == f0 {
		goto aM
	}
	s = 0
	C = B
	cp = b + 64 | 4
	cq = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	cr = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f1
	D = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	if D == 0 {
		goto aO
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cs + 1
aP:
	ct = m.Env.PyObject_Vectorcall(m, C, cp, cq, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	if s == 0 {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
af:
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ct == 0 {
		goto aQ
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	if x == cA {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if y == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto q
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	if cG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	f2 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[119])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cI == 0 {
		goto aR
	}
	f4 = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	K = f4
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	aK = 538
	bs = 0
	if K == bs {
		ax = bs
		ay = c
		az = aK
		goto d
	}
	cZ = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[115])))
	bt = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[120])))
	gc = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gb, bt, gc)
	a = m.M
	if af == 0 {
		goto aT
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c0 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	ag = af
aV:
	c2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c2 {
		goto ag
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c3
	if c3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		goto ah
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c5
	if c5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	if K != ag {
		goto aW
	}
	c6 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[115])))
	bv = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[121])))
	gh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bv, gh)
	a = m.M
	if ah == 0 {
		goto aX
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		f = ah
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c7 + 1
	f = ah
ai:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = db
	gr = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[122])))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if dd == db {
		goto aY
	}
	gt = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	L = gt
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if L != 0 {
		goto a0
	}
	de = 0
a1:
	aM = 0
	k = aM
	l = f
	h = de
	n = c
	o = aM
	r = 539
	p = aM
	q = aM
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 == 0 {
		goto r
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fh {
		goto r
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fi
	if fi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fj {
		goto s
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fk
	if fk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == 0 {
		goto t
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fl {
		goto t
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fm
	if fm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a4 == 0 {
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fn {
		goto u
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fo
	if fo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	fp = m.G1
	Fn8298(m, fp+48158, r, fp+2515)
	a = m.M
	b0 = 0
	if n == b0 {
		Q = k
		R = l
		S = b0
		T = o
		U = p
		V = q
		goto v
	}
	a5 = k
	a6 = l
	a7 = b0
	a8 = n
	a9 = o
	ba = p
	bb = q
a2:
	fq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fq {
		Q = a5
		R = a6
		S = a7
		T = a9
		U = ba
		V = bb
		goto v
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fr
	if fr != 0 {
		Q = a5
		R = a6
		S = a7
		T = a9
		U = ba
		V = bb
		goto v
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	Q = a5
	R = a6
	S = a7
	T = a9
	U = ba
	V = bb
v:
	if R == 0 {
		goto w
	}
	fs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fs {
		goto w
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ft
	if ft != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	if V == 0 {
		goto x
	}
	fu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fu {
		goto x
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fv
	if fv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	if Q == 0 {
		goto y
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fw {
		goto y
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fx
	if fx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if U == 0 {
		goto z
	}
	fy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fy {
		goto z
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fz
	if fz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	if T == 0 {
		goto A
	}
	fA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fA {
		goto A
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fB
	if fB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc == 0 {
		goto B
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fC {
		goto B
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fD
	if fD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
B:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd == 0 {
		aB = S
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fE {
		aB = S
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fF
	if fF != 0 {
		aB = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aB = S
	goto i
a3:
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cg + 1
a4:
	bm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ch {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ch + 1
a5:
	fT = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	W = J
	x = bm
	y = fT
	goto ad
C:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	cb = b + 68
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(I)+92))
	bk = fO
a6:
	J = *(*int32)(unsafe.Add(a, uint32(bk)))
	if J == 0 {
		goto a7
	}
	fP = m.G5
	if J != fP {
		goto a3
	}
a7:
	cc = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if cc != 0 {
		bk = cc
		goto a6
	}
	bl = 0
	W = bl
	x = bl
	y = bl
	goto ad
ab:
	if l2 != 1 {
		goto aI
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b8 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b8 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b9 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	bj = aF
	goto C
l:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b6 {
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b7
	if b7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto h
ac:
	bg = 0
	fI = m.G1
	fJ = Fn8423(m, l3, l1+l2<<2, b+64, bg, b+56, l2, be, fI+48184, bg)
	a = m.M
	if fJ < bg {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b4 != 0 {
		bh = b4
		goto ba
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b5 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b5 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	bh = aC
ba:
	if l2 != 0 {
		bj = bh
		goto C
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fK != 0 {
		bj = bh
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 48184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 124857
	fL = m.G15
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, aD+124398, b+32)
	a = m.M
	goto l
aH:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b3 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	goto ac
d:
	aA = 0
	k = aA
	l = aA
	h = ax
	n = ay
	o = aA
	r = az
	p = aA
	q = aA
	goto a
j:
	ax = 0
	ay = a0
	az = a1
	goto d
k:
	fa = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = W
	if aZ == 0 {
		goto D
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fb {
		goto D
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fc
	if fc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
D:
	if x == 0 {
		goto E
	}
	fd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fd {
		goto E
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fe
	if fe != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	aw = 0
	if y == aw {
		a0 = aw
		a1 = P
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		a0 = aw
		a1 = P
		goto j
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		a0 = aw
		a1 = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ax = 0
	ay = aw
	az = P
	goto d
F:
	if d == e {
		aQ = 1
		goto G
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+84))
	if -1 < ha {
		goto H
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if hb&64 == 0 {
		goto H
	}
	hc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hc)+84))
	if -1 < d2 {
		goto aj
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if hd&64 == 0 {
		goto aj
	}
	d3 = 1
	if d == e {
		al = d3
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bI == 0 {
		goto bd
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if 1 <= d4 {
		goto be
	}
	d8 = 0
bf:
	aQ = d8
G:
	eg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eg {
		goto ak
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eh
	if eh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	if E == 0 {
		goto al
	}
	hm = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if hm == z {
		goto al
	}
	hn = m.Env.PyException_SetTraceback(m, E, z)
	a = m.M
al:
	aR = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = E
	if aR == 0 {
		goto I
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ei {
		goto I
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ej
	if ej != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
I:
	if d == 0 {
		goto J
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto J
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if z == 0 {
		goto K
	}
	em = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < em {
		goto K
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = en
	if en != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	if aQ != 0 {
		goto bg
	}
	P = 525
	goto k
aR:
	ga = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	K = ga
	goto aS
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ == 0 {
		goto L
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cQ {
		goto L
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cR
	if cR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	E = *(*int32)(unsafe.Add(a, uint32(I)+88))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	if E != 0 {
		goto bh
	}
	cS = 0
	z = cS
	d = cS
M:
	cV = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[115])))
	br = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[123])))
	f6 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f5, br, f6)
	a = m.M
	if ae == 0 {
		goto bi
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cW {
		e = ae
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cW + 1
	e = ae
	goto F
aJ:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bj
	}
	fW = m.G22
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_GivenExceptionMatches(m, ck, fX)
	a = m.M
	if fY == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	bo = Fn8301(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	if bo == 0 {
		goto b
	}
	B = bo
	goto aL
aM:
	aI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cl {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cl + 1
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cm {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cm + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cn {
		goto am
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = co
	if co != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
am:
	s = bp
	C = aI
	cp = b + 64
	cq = 2
	goto aN
an:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	goto b
aO:
	if s == 0 {
		goto N
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		goto N
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	if cM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto b
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto b
	}
	cP = C
	goto an
aQ:
	if c == 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto b
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK == 0 {
		cP = c
		goto an
	}
	goto b
bh:
	X = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cT + 1
bm:
	Y = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	if Y == 0 {
		z = 0
		d = X
		goto M
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cU {
		z = Y
		d = X
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cU + 1
	z = Y
	d = X
	goto M
bi:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto ao
	}
	f7 = m.G22
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cX, f8)
	a = m.M
	if f9 != 0 {
		goto bn
	}
	P = 530
	goto k
ao:
	cY = Fn8301(m, br)
	a = m.M
	if cY != 0 {
		e = cY
		goto F
	}
	P = 530
	goto k
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
ap:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d1
	ax = d1
	ay = c
	az = aK
	goto d
aT:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto bo
	}
	gd = m.G22
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_GivenExceptionMatches(m, c1, ge)
	a = m.M
	if gf == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	bu = Fn8301(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	if bu == 0 {
		ax = bs
		ay = c
		az = aK
		goto d
	}
	ag = bu
	goto aV
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	if ai == 0 {
		a0 = c
		a1 = aK
		goto j
	}
	f = ai
	goto ai
aW:
	gm = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[119])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if da == 0 {
		goto bp
	}
	gp = m.T0[da].(func(*base.Module, int32, int32) int32)(m, c, c9)
	a = m.M
	ai = gp
	goto O
aX:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bq
	}
	gi = m.G22
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, c8, gj)
	a = m.M
	if gk == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	gl = Fn8301(m, bv)
	a = m.M
	ai = gl
	goto O
bp:
	gq = m.Env.PyObject_GetAttr(m, c, c9)
	a = m.M
	ai = gq
	goto O
aY:
	gu = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	L = gu
	goto aZ
br:
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < df {
		goto aq
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dg
	if dg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	gx = m.G17
	gy = m.G18
	if bw == 1 {
		goto bs
	}
	j = gx
bt:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
bu:
	gz = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[124])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if dj == 0 {
		goto bv
	}
	gB = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, c, di)
	a = m.M
	i = gB
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	if i != 0 {
		goto bx
	}
	bx = 0
	k = bx
	l = f
	h = aL
	n = c
	o = bx
	r = 540
	p = bx
	q = j
	goto a
a0:
	aL = 0
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[125])))
	bw = m.Env.PySequence_Contains(m, L, gw)
	a = m.M
	if aL <= bw {
		goto br
	}
	de = aL
	goto a1
bs:
	j = gy
	goto bt
bv:
	gC = m.Env.PyObject_GetAttr(m, c, di)
	a = m.M
	i = gC
	goto bw
bx:
	by = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	if by == 0 {
		dZ = aL
		goto ar
	}
	dk = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[126])))
	gF = m.Env.PyDict_SetItem(m, by, gE, f)
	a = m.M
	if gF < dk {
		dZ = dk
		goto ar
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
	if bw != 1 {
		goto as
	}
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[127])))
	dm = m.G18
	gI = m.Env.PyDict_SetItem(m, t, gH, dm)
	a = m.M
	if 0 <= gI {
		goto as
	}
	k = i
	l = f
	h = dl
	n = c
	o = 0
	r = 544
	p = t
	q = dm
	goto a
ar:
	d0 = 0
	k = i
	l = f
	h = dZ
	n = c
	o = d0
	r = 542
	p = d0
	q = j
	goto a
as:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dn
	do = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[115])))
	bz = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[128])))
	gK = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, bz, gK)
	a = m.M
	if aj == dn {
		goto by
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dp {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dp + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	N = aj
bA:
	gO = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[129])))
	gP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if dt == 0 {
		goto bB
	}
	gQ = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, N, ds)
	a = m.M
	u = gQ
bC:
	bB = 545
	du = 0
	if u != 0 {
		goto bD
	}
	k = i
	l = f
	h = 0
	n = c
	o = du
	r = bB
	p = t
	q = j
	goto a
P:
	k = i
	l = f
	h = bG
	n = c
	o = 0
	r = bH
	p = t
	q = j
	goto a
by:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto at
	}
	gL = m.G22
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, dq, gM)
	a = m.M
	if gN != 0 {
		goto bE
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dr
	bG = dr
	bH = 545
	goto P
at:
	bA = Fn8301(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if bA != 0 {
		N = bA
		goto bA
	}
	bG = 0
	bH = 545
	goto P
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bB:
	gR = m.Env.PyObject_GetAttr(m, N, ds)
	a = m.M
	u = gR
	goto bC
bD:
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	bC = m.Env.PyDict_Copy(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	if bC == 0 {
		k = i
		l = f
		h = u
		n = c
		o = du
		r = bB
		p = t
		q = j
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gT = m.G12
	if gS == gT {
		goto bF
	}
	ak = u
	dB = 0
	dC = cb
	dD = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dB
	gU = m.Env.PyObject_VectorcallDict(m, ak, dC, dD, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gU
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aO == 0 {
		goto Q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dE {
		goto Q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dF
	if dF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dG {
		goto av
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dH
	if dH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto aw
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dJ
	if dJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	bF = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g == bF {
		bG = bF
		bH = bB
		goto P
	}
	gV = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[122])))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dL == 0 {
		goto bH
	}
	gX = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	F = gX
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	dM = 546
	if F == 0 {
		k = i
		l = f
		h = bF
		n = c
		o = g
		r = dM
		p = t
		q = j
		goto a
	}
	gZ = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[130])))
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(g0)+76))
	if dO == 0 {
		goto bJ
	}
	g1 = m.T0[dO].(func(*base.Module, int32, int32, int32) int32)(m, g, dN, F)
	a = m.M
	dP = g1
bK:
	dQ = 0
	if dP < dQ {
		k = i
		l = f
		h = dQ
		n = c
		o = g
		r = dM
		p = t
		q = j
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto ax
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dT
	g3 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[131])))
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(g4)+76))
	if dV == dT {
		goto bL
	}
	g5 = m.G18
	g6 = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, g, dU, g5)
	a = m.M
	dW = g6
bM:
	dX = 0
	if dX <= dW {
		goto bN
	}
	k = i
	l = f
	h = dX
	n = c
	o = g
	r = 547
	p = t
	q = j
	goto a
bF:
	aN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dx {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dx + 1
bO:
	dy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dy {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dy + 1
bP:
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dz {
		goto ay
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dA
	if dA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	ak = bD
	dB = aN
	dC = b + 64
	dD = 2
	goto bG
bH:
	gY = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	F = gY
	goto bI
bJ:
	g2 = m.Env.PyObject_SetAttr(m, g, dN, F)
	a = m.M
	dP = g2
	goto bK
bL:
	g7 = m.G18
	g8 = m.Env.PyObject_SetAttr(m, g, dU, g7)
	a = m.M
	dW = g8
	goto bM
bN:
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dY {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dY + 1
bQ:
	a5 = i
	a6 = f
	a7 = g
	a8 = c
	a9 = g
	ba = t
	bb = j
	goto a2
H:
	hl = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	aQ = hl
	goto G
aj:
	if d2&67108864 == 0 {
		goto H
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= bM {
		goto bR
	}
	bS = 0
az:
	aQ = bS
	goto G
e:
	d8 = al
	goto bf
bd:
	bL = d
bS:
	if bL == 0 {
		goto bT
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if d7 != e {
		bL = d7
		goto bS
	}
	al = d3
	goto e
be:
	bJ = bI + 16
	bK = d4 + -1
bU:
	d5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d6 = base.B2i32(d5 == e)
	if d5 == e {
		al = d6
		goto e
	}
	if bK != 0 {
		bJ = bJ + 4
		bK = bK + -1
		goto bU
	}
	al = d6
	goto e
bT:
	he = m.G24
	al = base.B2i32(e == he)
	goto e
bR:
	bN = e + 16
	d9 = bM
bV:
	hf = *(*int32)(unsafe.Add(a, uint32(bN)))
	if d == hf {
		goto bW
	}
	ea = d9 + -1
	if ea != 0 {
		bN = bN + 4
		d9 = ea
		goto bV
	}
	bO = 0
bX:
	Z = *(*int32)(unsafe.Add(a, uint32(e+16+bO<<2)))
	hg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+84))
	if -1 < hh {
		goto f
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if hi&64 == 0 {
		goto f
	}
	aP = 1
	if d == Z {
		am = aP
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bP == 0 {
		goto bY
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if eb < 1 {
		goto f
	}
	bQ = bP + 16
	ec = eb
bZ:
	hj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if hj == Z {
		am = aP
		goto g
	}
	ed = ec + -1
	if ed == 0 {
		goto f
	}
	bQ = bQ + 4
	ec = ed
	goto bZ
bW:
	bS = 1
	goto az
g:
	bS = am
	goto az
b0:
	am = 0
	goto g
f:
	ef = bO + 1
	if ef != bM {
		bO = ef
		goto bX
	}
	goto b0
bY:
	bR = d
b1:
	if bR == 0 {
		goto b2
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if ee != Z {
		bR = ee
		goto b1
	}
	am = aP
	goto g
b2:
	hk = m.G24
	if Z == hk {
		am = aP
		goto g
	}
	goto f
bg:
	eo = m.G1
	Fn8298(m, eo+48158, 525, eo+2515)
	a = m.M
	Fn8443(m, I, b+100, b+104, b+108)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ep = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ep {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ep + 1
b3:
	eq = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[115])))
	bU = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[132])))
	hp = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bU, hp)
	a = m.M
	if an == 0 {
		goto b4
	}
	er = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < er {
		v = an
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = er + 1
	v = an
aA:
	ht = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[133])))
	hu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if ev == 0 {
		goto b5
	}
	hv = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, G, eu)
	a = m.M
	aa = hv
b6:
	if aa == 0 {
		w = v
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hy = m.G12
	if hx == hy {
		goto b7
	}
	H = 0
	aS = cb
	aT = -2147483646
	O = v
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	eA = 0
	aq = Fn8283(m, O, aS, aT, eA)
	a = m.M
	if H == eA {
		goto S
	}
	eB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	eD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eD {
		goto aB
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eE
	if eE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	ar = 0
	if aq == ar {
		w = ar
		goto c
	}
	eH = 0
	Fn8332(m, aq, eH, eH)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eI {
		w = ar
		goto c
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eJ
	if eJ != 0 {
		w = ar
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	w = ar
c:
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	if w == aU {
		goto T
	}
	eK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eK {
		goto T
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eL
	if eL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	eM = *(*int32)(unsafe.Add(a, uint32(as)+92))
	A = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	if A == eN {
		goto b8
	}
	hz = m.G5
	if A != hz {
		goto b9
	}
b8:
	eO = 0
	if A == eO {
		goto U
	}
	eP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eP {
		goto U
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eQ
	if eQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	eT = 0
	au = eT
	av = eT
	eU = eO
ca:
	Fn8443(m, as, b+96, b+92, b+88)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eV {
		goto aD
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eW
	if eW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	eX = *(*int32)(unsafe.Add(a, uint32(as)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eU
	if aV == 0 {
		goto V
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eY {
		goto V
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eZ
	if eZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
V:
	if av == 0 {
		goto W
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e0 {
		goto W
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e1
	if e1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
W:
	if au == 0 {
		goto X
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e2 {
		goto X
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e3
	if e3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
X:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aX == 0 {
		goto aE
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if hA == ab {
		goto aE
	}
	hB = m.Env.PyException_SetTraceback(m, aX, ab)
	a = m.M
aE:
	aY = *(*int32)(unsafe.Add(a, uint32(as)+88))
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = aX
	if aY == 0 {
		goto Y
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e4 {
		goto Y
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e5
	if e5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Y:
	if aW == 0 {
		goto Z
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e6 {
		goto Z
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e7
	if e7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Z:
	if ab == 0 {
		goto aa
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e8 {
		goto aa
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e9
	if e9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	P = 531
	goto k
b4:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto aF
	}
	hq = m.G22
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, es, hr)
	a = m.M
	if hs != 0 {
		goto cb
	}
	w = 0
	goto c
aF:
	et = Fn8301(m, bU)
	a = m.M
	if et != 0 {
		v = et
		goto aA
	}
	w = 0
	goto c
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
b5:
	hw = m.Env.PyObject_GetAttr(m, G, eu)
	a = m.M
	aa = hw
	goto b6
b7:
	ao = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ew {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ew + 1
cc:
	ex = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ex {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ex + 1
cd:
	bV = 3
	bW = b + 64
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ey {
		H = ap
		aS = bW
		aT = bV
		O = ao
		goto R
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		H = ap
		aS = bW
		aT = bV
		O = ao
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	H = ap
	aS = bW
	aT = bV
	O = ao
	goto R
b9:
	bX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eR {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eR + 1
ce:
	at = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if at != 0 {
		goto cf
	}
	bY = 0
aG:
	au = bY
	av = bX
	eU = A
	goto ca
cf:
	eS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eS {
		bY = at
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eS + 1
	bY = at
	goto aG
}
func Fn8993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ic, b, c0, id, aS, c1, bN, c2, bO, c3, ie, ig, bP, c4, bQ, c5 int32
	var aT, ih, ii, ij, ik, il, c6, bR, bS, c7, im, c8, c9, bT, Z, aa int32
	var in, io, ip, iq, da, aU, f, C, h, db, ir, is, dc, it, iu, iv int32
	var o, at, iw, dd, ix, iy, iz, de, iA, iB, df, iC, iD, dg, dh, bU int32
	var L, bV, di, iE, iF, bW, bX, dj, dk, iG, D, ab, dl, E, dm, dn int32
	var do, F, d, e, dp, iH, iI, g, dq, dr, ds, s, dt, du, dv, iJ int32
	var bY, iK, au, dw, dx, iL, iM, iN, dy, bZ, dz, dA, dB, iO, iP, w int32
	var dC, ac, dD, iQ, iR, ad, ae, dE, dF, b0, b1, dG, dH, N, aV, aW int32
	var av, x, dI, dJ, b2, dK, dL, u, dM, iS, iT, iU, dN, iV, iW, dO int32
	var af, dP, dQ, iX, G, dR, dS, iY, iZ, i0, O, dT, dU, dV, dW, i1 int32
	var dX, dY, i2, b3, i3, dZ, aw, ax, b4, d0, i4, ag, b5, d1, i5, t int32
	var d2, d3, d4, d5, d6, d7, i6, i7, ah, d8, d9, i8, ea, eb, i9, ja int32
	var jb, ec, ed, ee, ef, eg, eh, jc, jd, je, ei, ej, jf, jg, ek, jh int32
	var el, em, en, ji, jj, jk, b6, b7, aX, eo, ep, eq, ay, er, es, et int32
	var eu, jl, ev, jm, ew, jn, b8, jo, aY, ex, ey, jp, jq, jr, js, jt int32
	var ju, ez, eA, eB, jv, jw, b9, eC, jx, jy, aZ, jz, eD, jA, eE, jB int32
	var eF, eG, ca, eH, eI, cb, eJ, eK, eL, eM, jC, cc, eN, eO, c, q int32
	var jD, cd, P, jE, eP, ce, eQ, cf, eR, jF, H, k, p, eS, jG, jH int32
	var v, eT, eU, eV, eW, eX, jI, jJ, eY, eZ, cg, e0, e1, e2, e3, jK int32
	var jL, e4, ch, e5, jM, jN, Q, e6, e7, ci, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, a0, fj, fk, fl, a1, fm, fn, a2, fo, fp, I int32
	var cj, fq, ai, fr, aj, fs, y, i, ft, jO, ck, jP, az, fu, fv, jQ int32
	var jR, jS, cl, l, jT, jU, jV, jW, fw, jX, fx, cm, fy, cn, co, fz int32
	var fA, cp, fB, jY, aA, fC, cq, cr, fD, jZ, fE, cs, ak, j0, j1, j2 int32
	var a3, ct, fF, cu, fG, j3, fH, cv, fI, j4, fJ, aB, cw, j5, a4, fK int32
	var fL, fM, j6, j7, a5, fN, fO, fP, fQ, fR, fS, fT, fU, cx, fV, fW int32
	var cy, fX, fY, fZ, a6, f0, f1, f2, a7, f3, f4, f5, f6, f7, f8, f9 int32
	var J, ga, gb, al, gc, am, gd, z, j, ge, j8, cz, j9, aC, gf, gg int32
	var ka, kb, kc, cA, n, kd, ke, kf, kg, gh, kh, gi, cB, gj, cC, cD int32
	var gk, gl, cE, gm, ki, aD, gn, cF, cG, gp, kj, gq, cH, an, kk, kl int32
	var km, a8, cI, gr, cJ, gs, kn, gt, cK, gu, ko, gv, aE, cL, kp, a9 int32
	var gw, gx, gy, kq, kr, ba, gz, gA, gB, gC, gD, gE, cM, gF, r, gG int32
	var gH, ks, gI, kt, gJ, ku, kv, ao, gK, kw, kx, bb, gL, gM, gN, gO int32
	var ky, gP, gQ, gR, gS, bc, gT, gU, gV, gW, gX, bd, gY, gZ, g0, be int32
	var g1, g2, g3, g4, g5, g6, g7, cN, g8, g9, K, ha, A, cO, kz, hb int32
	var hc, cP, hd, aF, he, cQ, hf, aG, hg, aH, hh, hi, hj, bf, hk, hl int32
	var hm, hn, ho, hp, ap, bg, bh, kA, kB, bi, hq, hr, hs, ht, hu, hv int32
	var hw, cR, cS, R, hx, bj, hy, hz, hA, hB, aI, hC, hD, aq, ar, as int32
	var hE, aJ, aK, aL, S, aM, aN, aO, hF, hG, bk, bl, bm, hH, cT, cU int32
	var cV, cW, cX, bn, bo, bp, bq, br, bs, bt, hI, hJ, bu, bv, bw, cY int32
	var bx, by, bz, hK, hL, bA, hM, hN, bB, hO, hP, hQ, cZ, bC, bD, bE int32
	var bF, bG, bH, hR, hS, T, U, B, V, W, X, Y, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, bI, h3, h4, bJ, h5, h6, aP, bK, kC, kD int32
	var kE, bL, h7, h8, bM, h9, ia, ib, aQ, aR int32
	var kF int64
	_, _, _, _, _, _ = ij, iz, j7, kr, kB, kE
	ic = m.G0
	b = ic - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	c0 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = id
	kF = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kF
	if l3 == 0 {
		goto az
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto n
	}
	if aS == 0 {
		goto az
	}
	c1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto bn
	case 1:
		goto aA
	case 2:
		goto bo
	default:
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 79813
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 27538
	ih = m.G15
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, aT+124398, b+16)
	a = m.M
o:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bM == 0 {
		goto u
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < h9 {
		goto u
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ia
	if ia != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
u:
	ib = m.G1
	Fn8736(m, ib+79773, 1467, ib+3760)
	a = m.M
	aQ = 0
	aR = b
p:
	m.G0 = aR + 144
	return aQ
n:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bL == 0 {
		goto o
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h7 {
		goto o
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h8
	if h8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK + 79813
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK + 27538
	kC = m.G15
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, bK+124398, b+48)
	a = m.M
	goto n
bq:
	aP = Z + 2
	goto d
br:
	aP = Z + 3
	goto d
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto bs
	}
	bk = 0
	bl = C
	bm = 1478
v:
	hH = 0
	cT = bk
	cU = hH
	cV = bl
	cW = bm
	cX = hH
aB:
	bn = cT
	bo = cU
	bp = cV
	bq = 0
	br = cW
	bs = cX
w:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bt == 0 {
		goto x
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hI {
		goto x
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hJ
	if hJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
x:
	bu = bn
	bv = bp
	bw = bq
	cY = br
	bx = bo
	by = bs
aC:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bz == 0 {
		goto y
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hK {
		goto y
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hL
	if hL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
y:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bA == 0 {
		goto z
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hM {
		goto z
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hN
	if hN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
z:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bB == 0 {
		goto A
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hO {
		goto A
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hP
	if hP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
A:
	hQ = m.G1
	Fn8736(m, hQ+79773, cY, hQ+3760)
	a = m.M
	cZ = 0
	if h == cZ {
		T = bu
		U = cZ
		B = b
		V = bv
		W = bw
		X = bx
		Y = by
		goto B
	}
	bC = bu
	bD = cZ
	bE = bv
	bF = bw
	bG = bx
	bH = by
bt:
	hR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hR {
		T = bC
		U = bD
		B = b
		V = bE
		W = bF
		X = bG
		Y = bH
		goto B
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hS
	if hS != 0 {
		T = bC
		U = bD
		B = b
		V = bE
		W = bF
		X = bG
		Y = bH
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	T = bC
	U = bD
	B = b
	V = bE
	W = bF
	X = bG
	Y = bH
B:
	if V == 0 {
		goto C
	}
	hT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hT {
		goto C
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hU
	if hU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if T == 0 {
		goto D
	}
	hV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hV {
		goto D
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hW
	if hW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	if Y == 0 {
		goto E
	}
	hX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hX {
		goto E
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hY
	if hY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	if X == 0 {
		goto F
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hZ {
		goto F
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h0
	if h0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if W == 0 {
		goto G
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h1 {
		goto G
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h2
	if h2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	bI = *(*int32)(unsafe.Add(a, uint32(B)+80))
	if bI == 0 {
		goto H
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < h3 {
		goto H
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = h4
	if h4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
H:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if bJ == 0 {
		aQ = U
		aR = B
		goto p
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < h5 {
		aQ = U
		aR = B
		goto p
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = h6
	if h6 != 0 {
		aQ = U
		aR = B
		goto p
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	aQ = U
	aR = B
	goto p
aD:
	c6 = (2 - l2) & 3
	if c6 == 0 {
		bT = l2
		goto bu
	}
	bR = l2
	bS = b + 80 + l2<<2
	c7 = c6
bv:
	im = *(*int32)(unsafe.Add(a, uint32(bS)))
	if im == 0 {
		aP = bR
		goto d
	}
	c8 = bR + 1
	c9 = c7 + -1
	if c9 != 0 {
		bR = c8
		bS = bS + 4
		c7 = c9
		goto bv
	}
	bT = c8
bu:
	if uint32(l2+1) < 3 {
		goto q
	}
	Z = bT
	aa = b + 80 + bT<<2
bw:
	in = *(*int32)(unsafe.Add(a, uint32(aa)))
	if in == 0 {
		aP = Z
		goto d
	}
	io = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if io != 0 {
		goto bx
	}
	aP = Z + 1
	goto d
bn:
	ik = m.G1
	il = Fn8873(m, l3, c1, b+88, b+80, l2, aS, ik+79813)
	a = m.M
	if il < 0 {
		goto n
	}
	goto aD
az:
	if l2 != 2 {
		goto bp
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < c4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = c4 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < c5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c5 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bQ
	goto q
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c3 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	ie = m.G1
	ig = Fn8873(m, l3, c1, b+88, b+80, l2, aS, ie+79813)
	a = m.M
	if ig < 0 {
		goto n
	}
	if 1 < uint32(l2) {
		goto q
	}
	goto aD
bo:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < c2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = c2 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	goto aA
bx:
	ip = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if ip == 0 {
		goto bq
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if iq == 0 {
		goto br
	}
	da = Z + 4
	if da != 2 {
		Z = da
		aa = aa + 16
		goto bw
	}
	goto q
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ir = m.G16
	is = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[136])))
	if db == ir {
		goto bC
	}
	it = m.G35
	if db != it {
		goto bD
	}
bC:
	iu = Fn8894(m, aU, dc)
	a = m.M
	o = iu
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	if o != 0 {
		goto bF
	}
	at = 0
	bu = at
	bv = at
	bw = at
	cY = 1479
	bx = at
	by = at
	goto aC
bD:
	iv = m.Env.PyObject_GetItem(m, aU, dc)
	a = m.M
	o = iv
	goto bE
bF:
	iw = m.G5
	if o != iw {
		goto bG
	}
	dd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dd + 20011
	ix = m.G4
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_Format(m, iy, dd+124562, b)
	a = m.M
bH:
	dl = 0
	bk = dl
	bl = dl
	bm = 1479
	goto v
aE:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto aF
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	if do != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	d = F
	e = F
a:
	dp = 0
	iH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iI = Fn8893(m, E, iH, b+136, b+124, b+128, dm)
	a = m.M
	switch iI + 1 {
	case 0:
		aJ = d
		aK = dp
		aL = e
		S = E
		aM = dp
		aN = 1479
		aO = F
		goto r
	case 1:
		goto bI
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if e == 0 {
		goto I
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto I
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ds
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d == ds {
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto J
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	dv = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[137])))
	bY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[138])))
	iK = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, bY, iK)
	a = m.M
	if au == 0 {
		goto bJ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dw {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dw + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	ay = au
bL:
	er = m.Env.PyObject_IsInstance(m, g, ay)
	a = m.M
	if er == -1 {
		b8 = F
		goto K
	}
	es = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < es {
		goto aG
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = et
	if et != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eu
	if er == eu {
		goto bM
	}
	jl = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[139])))
	jm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if ew == 0 {
		goto bN
	}
	jn = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, g, ev)
	a = m.M
	aY = jn
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	if aY != 0 {
		goto bP
	}
	aq = g
	ar = 1481
	as = F
e:
	hE = 0
	aJ = s
	aK = hE
	aL = aq
	S = E
	aM = hE
	aN = ar
	aO = as
r:
	hF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hF {
		goto aH
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hG
	if hG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aH:
	bn = aJ
	bo = aK
	bp = aL
	bq = aM
	br = aN
	bs = aO
	goto w
aI:
	E = L
	dm = 0
	goto aE
bG:
	de = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iA = m.G16
	iB = m.G1
	if de == iA {
		goto bQ
	}
	df = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[140])))
	iC = m.G35
	if de != iC {
		goto bR
	}
bQ:
	iD = m.Env.PyDict_Size(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iD
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		D = o
		ab = 1
		goto f
	}
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dg + dh
	D = o
	ab = dh
f:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	if D != 0 {
		E = D
		dm = ab
		goto aE
	}
	goto bH
bR:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	if df == bU {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	L = m.Env.PyObject_VectorcallMethod(m, df, b+88, int32(-2147483647), int32(0))
	a = m.M
	if L != 0 {
		goto bT
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	bk = bV
	bl = bV
	bm = 1479
	goto v
bS:
	iG = m.Env.PyObject_GetIter(m, o)
	a = m.M
	D = iG
	ab = bU
	goto f
bT:
	di = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iE = m.G13
	if di == iE {
		goto aI
	}
	iF = m.G14
	if di == iF {
		goto aI
	}
	bW = m.Env.PyObject_GetIter(m, L)
	a = m.M
	bX = 0
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		D = bW
		ab = bX
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	if dk != 0 {
		D = bW
		ab = bX
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	D = bW
	ab = bX
	goto f
L:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = s
	e = c
	goto a
b:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(q)+92))
	cd = jD
bU:
	P = *(*int32)(unsafe.Add(a, uint32(cd)))
	if P == 0 {
		goto bV
	}
	jE = m.G5
	if P != jE {
		goto bW
	}
bV:
	eP = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if eP != 0 {
		cd = eP
		goto bU
	}
	ce = 0
	H = ce
	k = ce
	p = ce
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	eS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eS {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eS + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	v = m.Env.PyObject_VectorcallMethod(m, jH, b+88, int32(-2147483646), int32(0))
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eT {
		goto aJ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eU
	if eU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eV
	if v == eV {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eW + 1
bZ:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eX
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	eY = m.Env.PyObject_VectorcallMethod(m, jJ, b+88, int32(-2147483647), eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if eZ < 1073741824 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
M:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e3
	if eY == e3 {
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jL = m.G27
	if jK != jL {
		goto b1
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e4 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	e5 = c
b3:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	jN = m.Env.PyDict_SetItem(m, h, e5, jM)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if jN < 0 {
		goto b4
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e6 {
		goto aK
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e7
	if e7 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	e8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < e8 {
		goto aL
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = e9
	if e9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aL:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fa
	if k == fa {
		goto N
	}
	fb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fb {
		goto N
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fc
	if fc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if H == 0 {
		goto O
	}
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fd {
		goto O
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fe
	if fe != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	if p == 0 {
		d = s
		e = c
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ff {
		d = s
		e = c
		goto a
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fg
	if fg != 0 {
		d = s
		e = c
		goto a
	}
	goto L
bM:
	jp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jq = m.G47
	if jp != jq {
		goto b5
	}
	jr = m.G18
	if g == jr {
		goto aM
	}
	js = m.G17
	if g == js {
		goto aM
	}
	jt = m.G5
	if g != jt {
		goto b6
	}
aM:
	ju = m.G18
	eF = base.B2i32(g == ju)
b7:
	if eF == 0 {
		goto b8
	}
	eG = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[143])))
	eH = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741824 <= eH {
		cc = ca
		goto aN
	}
	eK = eG + 1033344
	eL = eH
	eM = ca
b9:
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL + 1
	jC = *(*int32)(unsafe.Add(a, uint32(eK)))
	cc = jC
aN:
	eN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eN {
		goto aO
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eO
	if eO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	c = cc
	goto b
bN:
	jo = m.Env.PyObject_GetAttr(m, g, ev)
	a = m.M
	aY = jo
	goto bO
K:
	aq = g
	ar = 1480
	as = b8
	goto e
bI:
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dz {
		goto aP
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	if dA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aP:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dB
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[144])))
	w = Fn8723(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	if w != 0 {
		goto ca
	}
	dC = 0
	bu = d
	bv = e
	bw = dB
	cY = 1497
	bx = dC
	by = dC
	goto aC
bJ:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto aQ
	}
	iL = m.G22
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, dx, iM)
	a = m.M
	if iN != 0 {
		goto cb
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dy
	b8 = dy
	goto K
aQ:
	bZ = Fn8739(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	if bZ != 0 {
		ay = bZ
		goto bL
	}
	b8 = F
	goto K
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
ca:
	ac = Fn8994(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	dD = 1497
	if ac == 0 {
		bk = d
		bl = e
		bm = dD
		goto v
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iR = m.G12
	if iQ == iR {
		goto cc
	}
	N = w
	aV = -2147483647
	aW = b + 92
	av = 0
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	x = Fn8729(m, N, aW, aV)
	a = m.M
	Fn8704(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dI {
		goto aR
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dJ
	if dJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aR:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dK {
		goto aS
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	if dL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if x != 0 {
		goto cd
	}
	cT = d
	cU = b2
	cV = e
	cW = dD
	cX = 0
	goto aB
cc:
	ad = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dE + 1
ce:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dF + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	b0 = 2
	b1 = b + 88
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		N = ae
		aV = b0
		aW = b1
		av = ad
		goto P
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dH
	if dH != 0 {
		N = ae
		aV = b0
		aW = b1
		av = ad
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	N = ae
	aV = b0
	aW = b1
	av = ad
	goto P
cd:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		cT = d
		cU = b2
		cV = e
		cW = 1498
		cX = x
		goto aB
	}
	dM = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[145])))
	iU = m.Env.PyDict_SetItem(m, u, iT, x)
	a = m.M
	if !(dM <= iU) {
		aJ = d
		aK = dM
		aL = e
		S = u
		aM = 0
		aN = 1498
		aO = x
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dN + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	dO = 0
	af = m.Env.PyObject_VectorcallMethod(m, iW, b+88, int32(-2147483645), dO)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dP {
		goto aT
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
	if dQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if af == 0 {
		bn = d
		bo = u
		bp = e
		bq = dO
		br = 1501
		bs = x
		goto w
	}
	iX = m.G5
	if af == iX {
		goto s
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto ch
	}
	bn = d
	bo = u
	bp = e
	bq = af
	br = 1504
	bs = x
	goto w
s:
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eq + 1
ci:
	bC = d
	bD = u
	bE = e
	bF = af
	bG = u
	bH = x
	goto bt
ch:
	dR = 0
	dS = 1504
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[147])))
	i0 = m.Env.PyDict_SetItem(m, G, iZ, af)
	a = m.M
	if i0 < dR {
		aX = dS
		goto Q
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	dT = 0
	if O == dT {
		b6 = dR
		b7 = dT
		goto aU
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dU
	dV = m.Env.PyDict_Size(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		dX = dV
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dW + 1
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dX = i1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	dY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	i2 = m.Env.PyDict_Size(m, h)
	a = m.M
	if dX == i2 {
		goto ck
	}
	el = dU
	em = dY
	en = 0
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ji = m.G1
	jj = m.G6
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	m.Env.PyErr_SetString(m, jk, ji+48484)
	a = m.M
	b6 = el
	b7 = en
aU:
	Fn8704(m, b7)
	a = m.M
	Fn8704(m, b6)
	a = m.M
	aX = 1505
Q:
	aJ = d
	aK = u
	aL = e
	S = G
	aM = af
	aN = aX
	aO = x
	goto r
cm:
	eo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eo {
		goto s
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ep
	if ep != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto s
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	b6 = t
	b7 = ag
	goto aU
ck:
	b3 = 0
	i3 = m.Env.PyDict_Next(m, h, b+132, b+88, b+140)
	a = m.M
	if i3 == b3 {
		ec = b3
		ed = dY
		ee = b3
		goto cn
	}
	dZ = 0
	aw = dZ
	ax = dZ
co:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d0 {
		ag = b4
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = d0 + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ag = i4
cp:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	d1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < d1 {
		t = b5
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = d1 + 1
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	t = i5
cq:
	if ax == 0 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
R:
	if aw == 0 {
		goto S
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		goto S
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d6 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d6 + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	d7 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[149])))
	ah = m.Env.PyObject_VectorcallMethod(m, i7, b+88, int32(-2147483645), int32(0))
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d8 {
		goto aW
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d9
	if d9 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	if ah == 0 {
		goto aV
	}
	i8 = m.Env.PyDict_SetItem(m, O, ag, ah)
	a = m.M
	if i8 != 0 {
		goto aV
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ea {
		goto aX
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eb
	if eb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aX:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ja = m.Env.PyDict_Size(m, h)
	a = m.M
	if i9 != ja {
		goto cs
	}
	jb = m.Env.PyDict_Next(m, h, b+132, b+88, b+140)
	a = m.M
	if jb != 0 {
		aw = t
		ax = ag
		goto co
	}
	ec = t
	ed = 0
	ee = ag
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		goto aY
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eg
	if eg != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aY:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eh
	Fn8704(m, ee)
	a = m.M
	Fn8704(m, ec)
	a = m.M
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[150])))
	je = m.Env.PyDict_SetItem(m, G, jd, O)
	a = m.M
	if je < eh {
		aX = dS
		goto Q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ei {
		goto aZ
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ej
	if ej != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aZ:
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[151])))
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ek
	jh = m.Env.PyDict_SetItem(m, u, jg, G)
	a = m.M
	if ek <= jh {
		goto cm
	}
	aX = 1503
	goto Q
cs:
	el = t
	em = 0
	en = ag
	goto cl
bP:
	ex = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ex {
		goto a0
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ey
	if ey != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	c = aY
	goto b
b5:
	jv = m.G5
	if g != jv {
		c = g
		goto b
	}
	jw = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[152])))
	eC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eC {
		aZ = b9
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eC + 1
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[152])))
	aZ = jy
ct:
	jz = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < eD {
		c = aZ
		goto b
	}
	jA = m.G5
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = eE
	if eE != 0 {
		c = aZ
		goto b
	}
	jB = m.G5
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
	c = aZ
	goto b
b6:
	ez = 0
	eA = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ez <= eA {
		eF = eA
		goto b7
	}
	eB = 0
	aJ = s
	aK = ez
	aL = g
	S = E
	aM = eB
	aN = 1485
	aO = eB
	goto r
b8:
	eI = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[153])))
	eJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eJ {
		cc = cb
		goto aN
	}
	eK = eI + 1032096
	eL = eJ
	eM = cb
	goto b9
bW:
	eQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eQ {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eQ + 1
cu:
	cf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eR {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = eR + 1
cv:
	jF = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	H = P
	k = cf
	p = jF
	goto bX
g:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fl
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a1 == fl {
		goto T
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fm {
		goto T
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fn
	if fn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a2 == 0 {
		goto U
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fo {
		goto U
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fp
	if fp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
U:
	I = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	if I != 0 {
		goto cw
	}
	fq = 0
	y = fq
	i = fq
V:
	ft = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[137])))
	ck = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[154])))
	jP = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jO, ck, jP)
	a = m.M
	if az == 0 {
		goto cx
	}
	fu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fu {
		l = az
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fu + 1
	l = az
a1:
	if i == l {
		a4 = 1
		goto W
	}
	jT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+84))
	if -1 < jU {
		goto X
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jV&64 == 0 {
		goto X
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(jW)+84))
	if -1 < fw {
		goto a2
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if jX&64 == 0 {
		goto a2
	}
	fx = 1
	if i == l {
		aA = fx
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cm == 0 {
		goto cy
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if 1 <= fy {
		goto cz
	}
	fC = 0
cA:
	a4 = fC
W:
	fK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fK {
		goto a3
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fL
	if fL != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fM
	if I == fM {
		goto a4
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if j6 == y {
		goto a4
	}
	j7 = m.Env.PyException_SetTraceback(m, I, y)
	a = m.M
a4:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = I
	if a5 == 0 {
		goto Y
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fN {
		goto Y
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fO
	if fO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Y:
	if i == 0 {
		goto Z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fP {
		goto Z
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fQ
	if fQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	if y == 0 {
		goto aa
	}
	fR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fR {
		goto aa
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fS
	if fS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fT
	if a4 == fT {
		goto cB
	}
	fU = m.G1
	Fn8736(m, fU+79773, 1491, fU+3760)
	a = m.M
	Fn8888(m, q, b+124, b+120, b+128)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fX = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fX {
		goto a6
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = fY
	if fY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
a6:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fZ
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a6 == fZ {
		goto ab
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f0 {
		goto ab
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f1
	if f1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ab:
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = H
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f3
	if a7 == f3 {
		goto ac
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f4 {
		goto ac
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f5
	if f5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ac:
	if k == 0 {
		goto ad
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f6 {
		goto ad
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f7
	if f7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if p == 0 {
		d = s
		e = c
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f8 {
		d = s
		e = c
		goto a
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f9
	if f9 != 0 {
		d = s
		e = c
		goto a
	}
	goto L
b0:
	cg = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e1 = cg
cD:
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e2
	if e2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto M
cC:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto M
	}
	e1 = e0
	goto cD
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		goto g
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fj {
		goto g
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fk
	if fk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto g
b1:
	ch = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ch
	if ch == 0 {
		goto c
	}
	e5 = ch
	goto b3
b4:
	if Q == 0 {
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fh {
		goto c
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fi
	if fi != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
cw:
	ai = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	fr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fr {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fr + 1
cE:
	aj = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	if aj == 0 {
		y = 0
		i = ai
		goto V
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fs {
		y = aj
		i = ai
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs + 1
	y = aj
	i = ai
	goto V
t:
	hx = *(*int32)(unsafe.Add(a, uint32(q)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = H
	if bj == 0 {
		goto ae
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hy {
		goto ae
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hz
	if hz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ae:
	if k == 0 {
		goto af
	}
	hA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hA {
		goto af
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hB
	if hB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	aI = 0
	if p == aI {
		aq = c
		ar = R
		as = aI
		goto e
	}
	hC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hC {
		aq = c
		ar = R
		as = aI
		goto e
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hD
	if hD != 0 {
		aq = c
		ar = R
		as = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aq = c
	ar = R
	as = aI
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	R = cS
	goto t
cx:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto a7
	}
	jQ = m.G22
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, fv, jR)
	a = m.M
	if jS != 0 {
		goto cF
	}
	cR = b + 116
	cS = 1492
	goto ag
a7:
	cl = Fn8739(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	if cl != 0 {
		l = cl
		goto a1
	}
	R = 1492
	goto t
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
X:
	j5 = m.Env.PyErr_GivenExceptionMatches(m, i, l)
	a = m.M
	a4 = j5
	goto W
a2:
	if fw&67108864 == 0 {
		goto X
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= cq {
		goto cG
	}
	cw = 0
a8:
	a4 = cw
	goto W
h:
	fC = aA
	goto cA
cy:
	cp = i
cH:
	if cp == 0 {
		goto cI
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cp)+128))
	if fB != l {
		cp = fB
		goto cH
	}
	aA = fx
	goto h
cz:
	cn = cm + 16
	co = fy + -1
cJ:
	fz = *(*int32)(unsafe.Add(a, uint32(cn)))
	fA = base.B2i32(fz == l)
	if fz == l {
		aA = fA
		goto h
	}
	if co != 0 {
		cn = cn + 4
		co = co + -1
		goto cJ
	}
	aA = fA
	goto h
cI:
	jY = m.G24
	aA = base.B2i32(l == jY)
	goto h
cG:
	cr = l + 16
	fD = cq
cK:
	jZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if i == jZ {
		goto cL
	}
	fE = fD + -1
	if fE != 0 {
		cr = cr + 4
		fD = fE
		goto cK
	}
	cs = 0
cM:
	ak = *(*int32)(unsafe.Add(a, uint32(l+16+cs<<2)))
	j0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+84))
	if -1 < j1 {
		goto i
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+87)))
	if j2&64 == 0 {
		goto i
	}
	a3 = 1
	if i == ak {
		aB = a3
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ct == 0 {
		goto cN
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if fF < 1 {
		goto i
	}
	cu = ct + 16
	fG = fF
cO:
	j3 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if j3 == ak {
		aB = a3
		goto j
	}
	fH = fG + -1
	if fH == 0 {
		goto i
	}
	cu = cu + 4
	fG = fH
	goto cO
cL:
	cw = 1
	goto a8
j:
	cw = aB
	goto a8
cP:
	aB = 0
	goto j
i:
	fJ = cs + 1
	if fJ != cq {
		cs = fJ
		goto cM
	}
	goto cP
cN:
	cv = i
cQ:
	if cv == 0 {
		goto cR
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cv)+128))
	if fI != ak {
		cv = fI
		goto cQ
	}
	aB = a3
	goto j
cR:
	j4 = m.G24
	if ak == j4 {
		aB = a3
		goto j
	}
	goto i
cB:
	J = *(*int32)(unsafe.Add(a, uint32(q)+88))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	if J != 0 {
		goto cS
	}
	gb = 0
	z = gb
	j = gb
ah:
	ge = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[137])))
	cz = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[155])))
	j9 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, j8, cz, j9)
	a = m.M
	if aC == 0 {
		goto cT
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gf {
		n = aC
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gf + 1
	n = aC
a9:
	if j == n {
		a9 = 1
		goto ai
	}
	kd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+84))
	if -1 < ke {
		goto aj
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if kf&64 == 0 {
		goto aj
	}
	kg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(kg)+84))
	if -1 < gh {
		goto ba
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if kh&64 == 0 {
		goto ba
	}
	gi = 1
	if j == n {
		aD = gi
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if cB == 0 {
		goto cU
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if 1 <= gj {
		goto cV
	}
	gn = 0
cW:
	a9 = gn
ai:
	gw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gw {
		goto bb
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gx
	if gx != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bb:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gy
	if J == gy {
		goto bc
	}
	kq = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if kq == z {
		goto bc
	}
	kr = m.Env.PyException_SetTraceback(m, J, z)
	a = m.M
bc:
	ba = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = J
	if ba == 0 {
		goto ak
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gz {
		goto ak
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gA
	if gA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ak:
	if j == 0 {
		goto al
	}
	gB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gB {
		goto al
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gC
	if gC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	if z == 0 {
		goto am
	}
	gD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gD {
		goto am
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gE
	if gE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cM
	if a9 != 0 {
		goto cX
	}
	R = 1491
	goto t
cS:
	al = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
	gc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gc {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gc + 1
cY:
	am = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	if am == 0 {
		z = 0
		j = al
		goto ah
	}
	gd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gd {
		z = am
		j = al
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = gd + 1
	z = am
	j = al
	goto ah
cT:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto bd
	}
	ka = m.G22
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, gg, kb)
	a = m.M
	if kc != 0 {
		goto cZ
	}
	cR = b + 116
	cS = 1494
	goto ag
bd:
	cA = Fn8739(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cA
	if cA != 0 {
		n = cA
		goto a9
	}
	R = 1494
	goto t
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
aj:
	kp = m.Env.PyErr_GivenExceptionMatches(m, j, n)
	a = m.M
	a9 = kp
	goto ai
ba:
	if gh&67108864 == 0 {
		goto aj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= cF {
		goto c0
	}
	cL = 0
be:
	a9 = cL
	goto ai
k:
	gn = aD
	goto cW
cU:
	cE = j
c1:
	if cE == 0 {
		goto c2
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cE)+128))
	if gm != n {
		cE = gm
		goto c1
	}
	aD = gi
	goto k
cV:
	cC = cB + 16
	cD = gj + -1
c3:
	gk = *(*int32)(unsafe.Add(a, uint32(cC)))
	gl = base.B2i32(gk == n)
	if gk == n {
		aD = gl
		goto k
	}
	if cD != 0 {
		cC = cC + 4
		cD = cD + -1
		goto c3
	}
	aD = gl
	goto k
c2:
	ki = m.G24
	aD = base.B2i32(n == ki)
	goto k
c0:
	cG = n + 16
	gp = cF
c4:
	kj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if j == kj {
		goto c5
	}
	gq = gp + -1
	if gq != 0 {
		cG = cG + 4
		gp = gq
		goto c4
	}
	cH = 0
c6:
	an = *(*int32)(unsafe.Add(a, uint32(n+16+cH<<2)))
	kk = *(*int32)(unsafe.Add(a, uint32(an)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+84))
	if -1 < kl {
		goto l
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if km&64 == 0 {
		goto l
	}
	a8 = 1
	if j == an {
		aE = a8
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if cI == 0 {
		goto c7
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if gr < 1 {
		goto l
	}
	cJ = cI + 16
	gs = gr
c8:
	kn = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if kn == an {
		aE = a8
		goto m
	}
	gt = gs + -1
	if gt == 0 {
		goto l
	}
	cJ = cJ + 4
	gs = gt
	goto c8
c5:
	cL = 1
	goto be
m:
	cL = aE
	goto be
c9:
	aE = 0
	goto m
l:
	gv = cH + 1
	if gv != cF {
		cH = gv
		goto c6
	}
	goto c9
c7:
	cK = j
da:
	if cK == 0 {
		goto db
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cK)+128))
	if gu != an {
		cK = gu
		goto da
	}
	aE = a8
	goto m
db:
	ko = m.G24
	if an == ko {
		aE = a8
		goto m
	}
	goto l
cX:
	gF = m.G1
	Fn8736(m, gF+79773, 1491, gF+3760)
	a = m.M
	Fn8888(m, q, b+124, b+120, b+128)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gG {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gG + 1
dc:
	gH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gH {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gH + 1
dd:
	ks = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[156])))
	kt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if gJ == 0 {
		goto de
	}
	ku = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, r, gI)
	a = m.M
	ao = ku
df:
	if ao == 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	gK = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bb = m.Env.PyObject_VectorcallMethod(m, kx, b+88, int32(-2147483645), int32(0))
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gL {
		goto bf
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gM
	if gM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bf:
	gN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gN {
		goto bg
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gO
	if gO != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bg:
	if bb != 0 {
		goto dh
	}
	ky = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	K = ky
an:
	ha = *(*int32)(unsafe.Add(a, uint32(K)+92))
	A = *(*int32)(unsafe.Add(a, uint32(ha)))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(ha))) = cO
	if A == cO {
		goto di
	}
	kz = m.G5
	if A != kz {
		goto dj
	}
di:
	if A == 0 {
		goto ao
	}
	hb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hb {
		goto ao
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hc
	if hc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ao:
	hf = 0
	aG = hf
	hg = cO
	aH = hf
dk:
	Fn8888(m, K, b+112, b+108, b+104)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hh {
		goto bh
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hi
	if hi != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bh:
	hj = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hg
	if bf == 0 {
		goto ap
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hk {
		goto ap
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hl
	if hl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ap:
	if aG == 0 {
		goto aq
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hm {
		goto aq
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hn
	if hn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aq:
	if aH == 0 {
		goto ar
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ho {
		goto ar
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hp
	if hp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh == 0 {
		goto bi
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if kA == ap {
		goto bi
	}
	kB = m.Env.PyException_SetTraceback(m, bh, ap)
	a = m.M
bi:
	bi = *(*int32)(unsafe.Add(a, uint32(K)+88))
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = bh
	if bi == 0 {
		goto as
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hq {
		goto as
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hr
	if hr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
as:
	if bg == 0 {
		goto at
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hs {
		goto at
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ht
	if ht != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
at:
	if ap == 0 {
		goto au
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hu {
		goto au
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hv
	if hv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hw
	cR = b + 104
	cS = 1495
	goto ag
de:
	kv = m.Env.PyObject_GetAttr(m, r, gI)
	a = m.M
	ao = kv
	goto df
dg:
	cN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g8 {
		K = cN
		goto an
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g9
	if g9 != 0 {
		K = cN
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = cN
	goto an
dh:
	gP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gP {
		goto bj
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gQ
	if gQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gR {
		goto bk
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gS
	if gS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bk:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bc == 0 {
		goto av
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gT {
		goto av
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gU
	if gU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gV {
		goto bl
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gW
	if gW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bl:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gX
	bd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bd == gX {
		goto aw
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gY {
		goto aw
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gZ
	if gZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aw:
	g0 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	be = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = H
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g1
	if be == g1 {
		goto ax
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g2 {
		goto ax
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g3
	if g3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ax:
	if k == 0 {
		goto ay
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g4 {
		goto ay
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g5
	if g5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	if p == 0 {
		d = s
		e = c
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g6 {
		d = s
		e = c
		goto a
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g7
	if g7 != 0 {
		d = s
		e = c
		goto a
	}
	goto L
dj:
	cP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hd {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hd + 1
dl:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aF != 0 {
		goto dm
	}
	cQ = 0
bm:
	aG = cP
	hg = A
	aH = cQ
	goto dk
dm:
	he = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < he {
		cQ = aF
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = he + 1
	cQ = aF
	goto bm
}
func Fn9047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hx = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hx
	ki = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[160])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh + 9871
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh + 27538
	hA = m.G15
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, bh+124398, b+16)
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
	Fn8736(m, hv+9831, 2540, hv+3760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bX + 9871
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX + 27538
	kf = m.G15
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, bX+124398, b+48)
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
	hK = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[163])))
	hN = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[164])))
	as = Fn8721(m, hM, b+80, 2, hN, 1)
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
	Fn8736(m, hg+9831, aH, hg+3760)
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
	hE = Fn8873(m, l3, c1, b+80, b+72, l2, bg, hD+9871)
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
	hz = Fn8873(m, l3, c1, b+80, b+72, l2, bg, hy+9871)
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
	je = m.G12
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
	jg = Fn8729(m, ab, bz, by)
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
	jD = m.G22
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
	jF = Fn8912(m, ad, X)
	a = m.M
	cP = jF
at:
	if cP == 0 {
		aB = z
		goto n
	}
O:
	f5 = m.G1
	Fn8736(m, f5+9831, z, f5+3760)
	a = m.M
	Fn8888(m, aU, b+120, b+116, b+112)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f6 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = f6 + 1
bD:
	f7 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[137])))
	cQ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[165])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[166])))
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
	Fn8888(m, a9, b+104, b+100, b+96)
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
	iC = Fn8893(m, H, dZ, b+124, b+112, b+108, d0)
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
	aO = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[167])))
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
	hO = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hP
	dd = bk
	aI = bk
	aJ = bk
bQ:
	hQ = *(*int32)(unsafe.Add(a, uint32(b+80+dd<<2)))
	E = Fn8722(m, as, hQ)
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
	do = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[168])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[169])))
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
	du = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[170])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[171])))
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
	ib = m.G18
	if G == ib {
		goto aG
	}
	ic = m.G17
	if G == ic {
		goto aG
	}
	id = m.G5
	if G != id {
		goto ca
	}
aG:
	ie = m.G18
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
	h8 = m.G10
	if cb == h8 {
		goto p
	}
	h9 = m.G26
	if cb != h9 {
		goto cc
	}
	if p != aK {
		goto p
	}
	aL = 1
	goto q
cc:
	ia = m.G27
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
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[167])))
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[172])))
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
	im = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[137])))
	cd = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = dM + 20011
	is = m.G4
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, dM+124562, b)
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
	io = m.G22
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, dI, ip)
	a = m.M
	if iq == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	dJ = Fn8739(m, cd)
	a = m.M
	if dJ == 0 {
		goto ar
	}
	g = dJ
	goto aI
cf:
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iw = m.G16
	ix = m.G1
	if dN == iw {
		goto ch
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[140])))
	iy = m.G35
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
	iz = m.G13
	if dU == iz {
		goto az
	}
	iA = m.G14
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
	iQ = m.G18
	if I == iQ {
		goto aO
	}
	iR = m.G17
	if I == iR {
		goto aO
	}
	iS = m.G5
	if I != iS {
		goto cn
	}
aO:
	iT = m.G18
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
	iL = m.G12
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
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iO
	iP = Fn8729(m, aP, ej, ei)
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
	iG = m.G10
	if ck == iG {
		goto o
	}
	iH = m.G26
	if ck != iH {
		goto cs
	}
	if f == aO {
		aT = bw
		goto ae
	}
	goto o
cs:
	iI = m.G27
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
	aQ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[172])))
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
	i2 = m.G18
	if J == i2 {
		goto aW
	}
	i3 = m.G17
	if J == i3 {
		goto aW
	}
	i4 = m.G5
	if J != i4 {
		goto cx
	}
aW:
	i5 = m.G18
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
	iZ = m.G10
	if cp == iZ {
		goto t
	}
	i0 = m.G26
	if cp != i0 {
		goto cz
	}
	if f != aQ {
		goto t
	}
	aR = 0
	goto u
cz:
	i1 = m.G27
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
	jh = m.G18
	if O == jh {
		goto aY
	}
	ji = m.G17
	if O == ji {
		goto aY
	}
	jj = m.G5
	if O != jj {
		goto cE
	}
aY:
	jk = m.G18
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
	jl = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[137])))
	cB = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[175])))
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
	js = m.G12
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
	a0 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[176])))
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
	jn = m.G22
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, e3, jo)
	a = m.M
	if jp == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	e4 = Fn8739(m, cB)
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
	fm = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[177])))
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
	jA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jA
	W = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[179])))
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
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[180])))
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
	jL = m.G24
	cP = base.B2i32(X == jL)
	goto at
bE:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto a9
	}
	jP = m.G22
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
	cR = Fn8739(m, cQ)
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
	jW = m.G27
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
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[181])))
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
	kb = m.G12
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
	a7 = Fn8729(m, af, bI, bH)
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
	Fn8771(m, a7, gu, gu, az)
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
	jX = m.G26
	if cS != jX {
		goto c8
	}
	jY = m.G26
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
	j1 = m.G10
	if cS == j1 {
		j2 = m.G10
		j3 = *(*int32)(unsafe.Add(a, uint32(j2)+44))
		j4 = m.T0[j3].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		a2 = j4
		goto be
	}
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[182])))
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
func Fn9449(m *base.Module, l0 int32) int32 {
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
	ca = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[183])))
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
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[183]))) = l0
	a8 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[184]))) = a8
	bw = 0
	if a8 != 0 {
		goto ax
	}
	d = bw
	e = 1
a:
	l3 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[183])))
	if gM == 0 {
		goto ay
	}
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[184])))
	if d^1|base.B2i32(l5 == 0) != 0 {
		bv = gM
		goto az
	}
	b8 = m.G1
	Fn9468(m, b8+38811, e, b8+2696)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[183])))
	if gN == 0 {
		goto h
	}
	bv = gN
az:
	l6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[183]))) = 0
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
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[183])))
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
	m.Env.PyErr_SetString(m, gV, gT+121258)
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
	cf = m.Env.PyImport_AddModuleRef(m, ce+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[185]))) = cf
	if cf == 0 {
		d = bw
		e = 1
		goto a
	}
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[186]))) = ch
	if ch == 0 {
		d = bw
		e = 1
		goto a
	}
	ci = 0
	bx = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[183])))
	gX = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[185])))
	gY = m.Env.PyObject_SetAttrString(m, gW, bx+95542, gX)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz + 38816
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bz + 54148
	ck = b + 48
	g0 = m.Env.PyOS_snprintf(m, ck, int32(200), bz+72410, b+cj)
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
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[187]))) = cn
	if cn == 0 {
		d = cm
		e = 1
		goto a
	}
	co = 0
	cp = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, cp+124857, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[188]))) = cq
	if cq == 0 {
		d = co
		e = 1
		goto a
	}
	cr = 0
	cs = m.G1
	ct = m.Env.PyUnicode_FromStringAndSize(m, cs+124857, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[189]))) = ct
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
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3+660528+bC))))
	ag = cv
	a9 = g4 | 65280
	Z = bC + 1
aF:
	if a9&1 == 0 {
		goto aG
	}
	g5 = m.G1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g5+660528+Z))))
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
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha+659872+bd))))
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
	cy = g7 + 660528 + Z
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
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8+660528+Z+2))))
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
	m.Env.PyErr_SetString(m, l2, lZ+71391)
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
	he = int32(*(*uint16)(unsafe.Add(a, uint32(cG+660480+bg+40))))
	cH = he & 511
	cI = m.Env.PyBytes_FromStringAndSize(m, aC+bK, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG+1038212+bg+824))) = cI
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
	*(*int32)(unsafe.Add(a, uint32(hd+1038212+bd+188))) = bf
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
	hg = *(*int32)(unsafe.Add(a, uint32(hf+1038212+bN)))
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
	cR = Fn9450(m, 0, cQ+905168, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[190]))) = cR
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
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[190])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[190])))
	cV = Fn9450(m, ho, bO+905256, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[191]))) = cV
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
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[192])))
	if hr == 0 {
		goto aX
	}
	bP = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[183])))
	ht = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[193])))
	hu = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[194])))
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
	hx = m.Env.PyDict_GetItemString(m, bQ, hw+38816)
	a = m.M
	if hx != 0 {
		goto aY
	}
	cW = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[183])))
	hz = m.Env.PyDict_SetItemString(m, bQ, cW+38816, hy)
	a = m.M
	if hz < 0 {
		goto c
	}
aY:
	hA = Fn9451(m)
	a = m.M
	if hA < 0 {
		goto c
	}
	hB = Fn9452(m)
	a = m.M
	if hB < 0 {
		goto c
	}
	hC = Fn9453(m)
	a = m.M
	if hC < 0 {
		goto c
	}
	hD = Fn9454(m)
	a = m.M
	if hD < 0 {
		goto c
	}
	hE = Fn9455(m)
	a = m.M
	if hE < 0 {
		goto c
	}
	hF = Fn9456(m)
	a = m.M
	if hF < 0 {
		goto c
	}
	hG = Fn9457(m)
	a = m.M
	if hG < 0 {
		goto c
	}
	hH = Fn9458(m)
	a = m.M
	if hH < 0 {
		goto c
	}
	hI = Fn9459(m)
	a = m.M
	if hI < 0 {
		goto c
	}
	P = 1
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[195])))
	bh = 0
	ah = Fn9460(m, hK, bh, bh, bh, bh)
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
	hL = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[184])))
	hM = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[195])))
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
	hO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hP
	bS = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[198])))
	E = Fn9460(m, hQ, b+48, 2, bS, bS)
	a = m.M
	if E == 0 {
		d = P
		e = 6
		goto a
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[197])))
	bi = 6
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[196])))
	ai = Fn9461(m, E, c3)
	a = m.M
	if ai == 0 {
		L = E
		N = bi
		O = bS
		goto g
	}
	c4 = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[184])))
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
	aj = Fn9461(m, E, c2)
	a = m.M
	if aj == 0 {
		t = E
		u = bi
		goto e
	}
	c7 = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[184])))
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
	hX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h0
	bT = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[203])))
	q = Fn9460(m, h1, b+48, 4, bT, bT)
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
	dc = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[202])))
	dd = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[201])))
	de = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[200])))
	Q = 7
	df = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[199])))
	ak = Fn9461(m, q, df)
	a = m.M
	if ak == 0 {
		L = q
		N = Q
		O = bT
		goto g
	}
	dg = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[184])))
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
	al = Fn9461(m, q, de)
	a = m.M
	if al == 0 {
		t = q
		u = Q
		goto e
	}
	dj = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[184])))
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
	am = Fn9461(m, q, dd)
	a = m.M
	if am == 0 {
		t = q
		u = Q
		goto e
	}
	dm = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[184])))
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
	an = Fn9461(m, q, dc)
	a = m.M
	if an == 0 {
		t = q
		u = Q
		goto e
	}
	dp = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[184])))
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
	md = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = md
	ie = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ig
	bU = 0
	ih = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[207])))
	r = Fn9460(m, ih, b+48, 4, bU, bU)
	a = m.M
	if r == 0 {
		d = P
		e = 9
		goto a
	}
	bl = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[206])))
	dv = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[205])))
	dw = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[208])))
	R = 9
	dx = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[204])))
	ao = Fn9461(m, r, dx)
	a = m.M
	if ao == 0 {
		L = r
		N = R
		O = bU
		goto g
	}
	dy = 0
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[184])))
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
	ap = Fn9461(m, r, dw)
	a = m.M
	if ap == 0 {
		t = r
		u = R
		goto e
	}
	dB = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[184])))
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
	aq = Fn9461(m, r, dv)
	a = m.M
	if aq == 0 {
		t = r
		u = R
		goto e
	}
	dE = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[184])))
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
	ar = Fn9461(m, r, du)
	a = m.M
	if ar == 0 {
		t = r
		u = R
		goto e
	}
	dH = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[184])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iu
	bV = 0
	iv = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[210])))
	aa = Fn9460(m, iv, b+48, 1, bV, bV)
	a = m.M
	if aa == 0 {
		d = 1
		e = 10
		goto a
	}
	dN = 10
	iw = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[209])))
	as = Fn9461(m, aa, dO)
	a = m.M
	if as == 0 {
		L = aa
		N = dN
		O = bV
		goto g
	}
	dP = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[184])))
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
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[199])))
	F = Fn9462(m, iB)
	a = m.M
	if F == 0 {
		d = 1
		e = 12
		goto a
	}
	iC = m.G18
	if F == iC {
		goto V
	}
	iD = m.G17
	if F == iD {
		goto V
	}
	iE = m.G5
	if F != iE {
		goto a2
	}
V:
	iF = m.G18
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
	iG = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iH
	me = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = me
	iI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[214])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[215])))
	s = Fn9460(m, iI, b+48, 4, iJ, 1)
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
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[209])))
	aH = Fn9462(m, iX)
	a = m.M
	if aH != 0 {
		goto a5
	}
	d = 1
	e = eh
	goto a
a4:
	bm = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[216])))
	d0 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[213])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[212])))
	S = 13
	d2 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[211])))
	at = Fn9461(m, s, d2)
	a = m.M
	if at == 0 {
		t = s
		u = S
		goto e
	}
	d3 = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[184])))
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
	au = Fn9461(m, s, d1)
	a = m.M
	if au == 0 {
		t = s
		u = S
		goto e
	}
	d6 = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[184])))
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
	av = Fn9461(m, s, d0)
	a = m.M
	if av == 0 {
		t = s
		u = S
		goto e
	}
	d9 = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[184])))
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
	aw = Fn9461(m, s, dZ)
	a = m.M
	if aw == 0 {
		t = s
		u = S
		goto e
	}
	ec = 0
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[184])))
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
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iZ
	ax = Fn9463(m, aH, b+52, -2147483647)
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
	i0 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[184])))
	i1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[217])))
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
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[202])))
	aI = Fn9462(m, i4)
	a = m.M
	if aI == 0 {
		d = 1
		e = eo
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i6
	ay = Fn9463(m, aI, b+52, -2147483647)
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
	i7 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[184])))
	i8 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[218])))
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
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[201])))
	az = Fn9462(m, jb)
	a = m.M
	if az == 0 {
		d = 1
		e = 18
		goto a
	}
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[219])))
	aA = Fn9464(m, az, jd)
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
	je = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[184])))
	jf = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[220])))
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
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[220])))
	T = Fn9462(m, ji)
	a = m.M
	if T == 0 {
		d = 1
		e = 19
		goto a
	}
	jj = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[221])))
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
	jo = m.G14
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
	jr = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[184])))
	js = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[222])))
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
	ju = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[223])))
	jv = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[208])))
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
	jx = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[224])))
	jy = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[200])))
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
	jA = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[225])))
	jB = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[226])))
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
	jD = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[227])))
	jE = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[226])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[228])))
	jH = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[213])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[229])))
	jK = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[230])))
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
	jM = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[231])))
	jN = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[232])))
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
	jP = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[233])))
	jQ = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[234])))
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
	jS = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[235])))
	jT = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[236])))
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
	jV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[237])))
	jW = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[238])))
	jX = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[184])))
	jY = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[239])))
	I = Fn9465(m, aJ+905072, jV, e5, jW, jX, jY)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[240])))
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
	j1 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[184])))
	j2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[237])))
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
	j4 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[241])))
	j5 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[238])))
	j6 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[242])))
	c = Fn9466(m, j4, j5, j6)
	a = m.M
	if c == 0 {
		d = 1
		e = 56
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j8 = m.G16
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[243])))
	fe = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[244])))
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
	kb = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[223])))
	kc = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[208])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[224])))
	kf = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[200])))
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
	kh = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[245])))
	ki = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[216])))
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
	kk = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[228])))
	kl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[213])))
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
	kn = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[229])))
	ko = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[230])))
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
	kq = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[246])))
	kr = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[247])))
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
	kt = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[231])))
	ku = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[248])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[233])))
	kx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[234])))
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
	kz = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[235])))
	kA = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[249])))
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
	kC = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[250])))
	kD = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[238])))
	kE = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[184])))
	kF = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[251])))
	H = Fn9465(m, aL+905088, kC, b2, kD, kE, kF)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[252])))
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
	kJ = m.G16
	kK = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[253])))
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
	kN = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[235])))
	kO = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[205])))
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
	kQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[254])))
	kR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[238])))
	kS = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[184])))
	kT = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[255])))
	ab = Fn9465(m, aO+905104, kQ, b4, kR, kS, kT)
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
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = Fn9463(m, kW, b+52, -2147483647)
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
	kY = m.G16
	kZ = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[257])))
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
	k2 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[258])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[226])))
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
	k5 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[235])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[200])))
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
	k8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[259])))
	k9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[238])))
	la = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[184])))
	lb = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[260])))
	K = Fn9465(m, aR+905120, k8, b5, k9, la, lb)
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
	le = m.G16
	lf = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[261])))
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
	li = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[241])))
	lj = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[187])))
	ad = Fn9467(m, li, lj, c)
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
	ll = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[184])))
	lm = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[241])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[262])))
	lp = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[263])))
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
	lr = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[264])))
	ls = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[265])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[235])))
	lv = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[263])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[266])))
	ly = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[238])))
	lz = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[184])))
	lA = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[267])))
	V = Fn9465(m, aT+905136, lx, gb, ly, lz, lA)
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
	lC = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[184])))
	lD = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[266])))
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
	lF = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[268])))
	lG = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[211])))
	lH = m.Env.PyDict_SetItem(m, y, lF, lG)
	a = m.M
	if lH < 0 {
		X = bp
		Y = y
		goto i
	}
	gg = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[269])))
	lJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[226])))
	lK = m.Env.PyDict_SetItem(m, y, lI, lJ)
	a = m.M
	if lK < 0 {
		X = bp
		Y = y
		goto i
	}
	gh = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[235])))
	lM = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[234])))
	lN = m.Env.PyDict_SetItem(m, y, lL, lM)
	a = m.M
	if lN < 0 {
		X = bp
		Y = y
		goto i
	}
	aV = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[270])))
	gi = 0
	lP = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[238])))
	lQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[184])))
	lR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[271])))
	W = Fn9465(m, aV+905152, lO, gi, lP, lQ, lR)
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
	lT = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[184])))
	lU = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[270])))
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
	lW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[184])))
	lX = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[272])))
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
	m.Env.PyErr_SetString(m, ma, l8+38811)
	a = m.M
	goto h
aA:
	gQ = 0
	goto aB
}
func Fn11723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cr, hy, b, hz, bP, bQ, cs, bR, hA, hB, Q, bn, hC, hD, hE, bo int32
	var ct, d, cu, hF, bS, hG, ax, cv, bp, hH, hI, hJ, cw, cx, cy, hK int32
	var hL, hM, cz, s, hN, cA, hO, cB, hP, hQ, ag, hR, hS, bT, bU, cC int32
	var cD, cE, cF, ay, cG, ah, cH, cI, c, cJ, cK, cL, cM, cN, cO, hT int32
	var cP, hU, cQ, hV, hW, L, cR, hX, bV, hY, az, cS, cT, hZ, h0, h1 int32
	var cU, R, cV, cW, cX, cY, cZ, c0, c1, h2, bW, h3, aA, c2, c3, h4 int32
	var h5, h6, c4, h7, c5, h8, c6, h9, ia, N, c7, ib, bX, ic, aB, c8 int32
	var c9, id, ie, ig, da, S, db, dc, dd, de, df, dg, ih, j, dh, ii int32
	var di, ij, dj, ik, il, l, bq, dk, dl, br, dm, im, dn, do, aC, in int32
	var io, dp, dq, dr, ds, ip, dt, iq, du, ir, is, O, dv, it, bY, iu int32
	var aD, dw, dx, iv, iw, ix, dy, T, dz, dA, dB, dC, dD, dE, iy, iz int32
	var iA, dF, iB, dG, iC, iD, n, dH, iE, iF, iG, iH, dI, dJ, iI, dK int32
	var iJ, dL, iK, iL, U, dM, iM, bZ, iN, aE, dN, dO, iO, iP, iQ, dP int32
	var V, dQ, dR, dS, dT, dU, dV, dW, iR, b0, iS, aF, dX, dY, iT, iU int32
	var iV, dZ, o, iW, d0, iX, d1, iY, iZ, w, d2, d3, d4, d5, i0, i1 int32
	var i2, i3, k, d6, d7, d8, d9, ea, i4, i5, bs, eb, b1, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, i6, i7, b2, i8, h, ep int32
	var eq, i9, b3, ja, aG, er, es, jb, jc, jd, et, t, je, eu, jf, ev int32
	var jg, jh, ai, aH, b4, ji, jj, b5, b6, ew, ex, ey, ez, eA, aI, aj int32
	var eB, eC, u, eD, eE, eF, eG, eH, eI, aJ, jk, eJ, jl, eK, jm, jn int32
	var v, eL, bt, eM, jo, eN, eO, aK, jp, jq, eP, eQ, eR, eS, W, eT int32
	var jr, aL, js, jt, ju, jv, jw, x, eU, eV, eW, eX, jx, jy, b7, jz int32
	var jA, jB, aM, b8, eY, eZ, e0, jC, jD, e1, ak, e2, e3, e4, e5, jE int32
	var jF, aN, e6, e7, e8, jG, jH, X, e9, fa, fb, fc, fd, fe, ff, jI int32
	var jJ, fg, jK, jL, jM, jN, fh, fi, fj, fk, fl, b9, Y, fm, jO, aO int32
	var jP, jQ, jR, jS, jT, y, fn, fo, fp, fq, jU, jV, ca, jW, jX, jY int32
	var aP, bu, fr, fs, ft, jZ, j0, fu, al, fv, fw, fx, fy, j1, j2, aQ int32
	var fz, fA, j3, j4, Z, fB, fC, fD, fE, fF, j5, j6, fG, fH, fI, j7 int32
	var j8, j9, ka, z, kb, fJ, kc, fK, kd, ke, A, bv, bw, bx, fL, fM int32
	var fN, fO, fP, kf, fQ, kg, fR, kh, ki, aa, fS, fT, cb, i, fU, fV int32
	var fW, fX, cc, kj, fY, fZ, kk, kl, km, kn, ko, kp, kq, kr, ks, kt int32
	var ku, by, kv, cd, bz, f0, p, ce, kw, f1, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, bA, f2, B, cf, kI, kJ, kK, f3, kL, kM, f4 int32
	var f5, f6, f7, f8, bB, f9, ga, gb, gc, gd, ge, gf, bC, e, kN, gg int32
	var kO, gh, kP, kQ, q, gi, kR, kS, kT, kU, gj, gk, gl, gm, kV, gn int32
	var kW, gp, kX, kY, P, gq, kZ, cg, k0, aR, gr, gs, k1, k2, k3, gt int32
	var ab, gu, gv, gw, gx, gy, k4, gz, k5, gA, k6, k7, r, k8, k9, la int32
	var lb, gB, gC, gD, gE, gF, ch, lc, gG, ld, le, lf, lg, lh, li, lj int32
	var lk, ll, lm, ln, bD, C, gH, lo, lp, lq, gI, bE, gJ, gK, gL, gM int32
	var D, gN, lr, ci, ls, aS, gO, gP, lt, lu, lv, gQ, E, lw, lx, cj int32
	var ck, gR, gS, gT, gU, am, aT, gV, gW, gX, gY, gZ, g0, g1, g2, an int32
	var ao, ap, ac, ad, ae, af, g3, g4, g5, g6, g7, aU, aV, aW, aX, aY int32
	var aZ, bF, g8, g9, ha, hb, hc, hd, he, hf, cl, cm, cn, co, cp, cq int32
	var a0, a1, a2, a3, a4, a5, hg, hh, a6, a7, a8, a9, ba, F, G, H int32
	var I, J, K, hi, hj, bb, bc, bd, be, bf, bG, bH, bI, bJ, bK, hk int32
	var hl, aq, ar, as, at, bg, bh, bi, bj, hm, hn, au, av, aw, bL, bM int32
	var bN, ho, hp, f, g, hq, bk, bl, hr, hs, bO, ht, hu, hv, bm int32
	var ly, hw, hx int64
	_, _, _, _, _, _, _, _ = hE, hJ, in, jp, jD, jN, j0, ka
	cr = 0
	hy = m.G0
	b = hy - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	hz = m.G1
	ly = *(*int64)(unsafe.Add(a, uint32(hz)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ly
	if l3 == cr {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bP < 0 {
		goto d
	}
	if bP == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bp + 5107
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp + 124857
	hH = m.G15
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, bp+124398, b+32)
	a = m.M
d:
	hv = m.G1
	Fn11507(m, hv+5077, 1171, hv+2541)
	a = m.M
	bm = 0
h:
	m.G0 = b + 144
	return bm
D:
	if bl == 0 {
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hr {
		goto n
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hs
	if hs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
n:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bO == 0 {
		bm = bk
		goto h
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ht {
		bm = bk
		goto h
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hu
	if hu != 0 {
		bm = bk
		goto h
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bm = bk
	goto h
a:
	hq = m.G1
	Fn11507(m, hq+5077, g, hq+2541)
	a = m.M
	bk = 0
	bl = f
	goto D
o:
	f = 0
	g = 1172
	goto a
p:
	hN = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[276])))
	hO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if cB == 0 {
		goto bb
	}
	hP = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	ag = hP
bc:
	if ag != 0 {
		goto bd
	}
	bv = s
	bw = 0
	bx = 1172
q:
	fL = bv
	fM = bw
	fN = bx
	fO = 0
be:
	fP = 0
	F = fL
	G = fM
	H = fP
	I = fP
	J = fN
	K = fO
e:
	hi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hi {
		bb = G
		bc = H
		bd = I
		be = J
		bf = K
		goto r
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hj
	if hj != 0 {
		bb = G
		bc = H
		bd = I
		be = J
		bf = K
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bb = G
	bc = H
	bd = I
	be = J
	bf = K
r:
	if bf == 0 {
		aq = bb
		ar = bc
		as = bd
		at = be
		goto i
	}
	bG = bb
	bH = bc
	bI = bd
	bJ = be
	bK = bf
bf:
	hk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hk {
		aq = bG
		ar = bH
		as = bI
		at = bJ
		goto i
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hl
	if hl != 0 {
		aq = bG
		ar = bH
		as = bI
		at = bJ
		goto i
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	aq = bG
	ar = bH
	as = bI
	at = bJ
i:
	if as == 0 {
		au = aq
		av = ar
		aw = at
		goto j
	}
	bg = aq
	bh = ar
	bi = as
	bj = at
E:
	hm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hm {
		au = bg
		av = bh
		aw = bj
		goto j
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hn
	if hn != 0 {
		au = bg
		av = bh
		aw = bj
		goto j
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	au = bg
	av = bh
	aw = bj
j:
	if av == 0 {
		f = au
		g = aw
		goto a
	}
	bL = au
	bM = av
	bN = aw
bg:
	ho = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ho {
		f = bL
		g = bN
		goto a
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hp
	if hp != 0 {
		f = bL
		g = bN
		goto a
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	f = bL
	g = bN
	goto a
bh:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto bi
	}
	hK = m.G22
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, cy, hL)
	a = m.M
	if hM == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cz = Fn11510(m, bS)
	a = m.M
	if cz == 0 {
		goto o
	}
	s = cz
	goto p
bj:
	if Q == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
s:
	cu = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[274])))
	bS = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[275])))
	hG = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hF, bS, hG)
	a = m.M
	if ax == 0 {
		goto bh
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cv {
		s = ax
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cv + 1
	s = ax
	goto p
B:
	if l2 != 1 {
		goto ba
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ct {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ct + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	d = bo
	goto s
C:
	bR = 0
	hA = m.G1
	hB = Fn11625(m, l3, l1+l2<<2, b+112, bR, b+88, l2, bP, hA+5107, bR)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if hB < bR {
		goto bj
	}
	if l2 != 0 {
		d = Q
		goto s
	}
	if Q != 0 {
		d = Q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn + 5107
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn + 124857
	hC = m.G15
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_Format(m, hD, bn+124398, b+64)
	a = m.M
	goto d
a9:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cs {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cs + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	goto C
bb:
	hQ = m.Env.PyObject_GetAttr(m, d, cA)
	a = m.M
	ag = hQ
	goto bc
k:
	if a6 == 0 {
		bb = c
		bc = a7
		bd = a8
		be = a9
		bf = ba
		goto r
	}
	F = a6
	G = c
	H = a7
	I = a8
	J = a9
	K = ba
	goto e
t:
	hg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hg {
		a6 = a0
		a7 = a1
		a8 = a2
		a9 = a3
		ba = a4
		goto k
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hh
	if hh != 0 {
		a6 = a0
		a7 = a1
		a8 = a2
		a9 = a3
		ba = a4
		goto k
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	a6 = a0
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
	goto k
F:
	if cq == 0 {
		a6 = cl
		a7 = cm
		a8 = cn
		a9 = co
		ba = cp
		goto k
	}
	a0 = cl
	a1 = cm
	a2 = cn
	a3 = co
	a4 = cp
	a5 = cq
	goto t
G:
	he = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < he {
		goto H
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hf
	if hf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
H:
	cl = g8
	cm = g9
	cn = ha
	co = hb
	cp = hc
	cq = hd
	goto F
g:
	bF = aU
	g8 = aV
	g9 = 0
	ha = aW
	hb = aX
	hc = aY
	hd = aZ
	goto G
I:
	aU = g3
	aV = g4
	aW = 0
	aX = g5
	aY = g6
	aZ = g7
	goto g
c:
	g3 = ac
	g4 = ad
	g5 = ae
	g6 = 0
	g7 = af
	goto I
f:
	ac = an
	ad = 0
	ae = ao
	af = ap
	goto c
J:
	an = L
	ao = 1174
	ap = 0
	goto f
b:
	kN = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[277])))
	kO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gh == 0 {
		goto bm
	}
	kP = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, d, gg)
	a = m.M
	q = kP
bn:
	gi = 1186
	if q != 0 {
		goto bo
	}
	f = e
	g = gi
	goto a
l:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = bC
	goto b
bp:
	kf = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[276])))
	kg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if fR == 0 {
		goto bq
	}
	kh = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, A, fQ)
	a = m.M
	aa = kh
br:
	if aa != 0 {
		goto bs
	}
	ac = A
	ad = z
	ae = 1175
	af = 0
	goto c
bd:
	hR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hS = m.G12
	if hR == hS {
		goto bt
	}
	ay = s
	cG = b + 116
	ah = 0
	cH = -2147483647
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	cI = 0
	c = Fn11494(m, ay, cG, cH, cI)
	a = m.M
	if ah == cI {
		goto u
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		goto u
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto K
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM
	if cM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	cN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cN {
		goto L
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	if c == 0 {
		goto o
	}
	hT = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[278])))
	hU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if cQ == 0 {
		goto bv
	}
	hV = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, d, cP)
	a = m.M
	L = hV
bw:
	if L != 0 {
		goto bx
	}
	f = c
	g = 1174
	goto a
bt:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cC {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cC + 1
by:
	cD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cD + 1
bz:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		goto M
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	ay = bT
	cG = b + 112
	ah = bU
	cH = 2
	goto bu
bv:
	hW = m.Env.PyObject_GetAttr(m, d, cP)
	a = m.M
	L = hW
	goto bw
bx:
	cR = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[274])))
	bV = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[279])))
	hY = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hX, bV, hY)
	a = m.M
	if az == 0 {
		goto bA
	}
	cS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cS {
		R = az
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cS + 1
	R = az
N:
	cV = 0
	cW = m.Env.PySequence_Contains(m, R, L)
	a = m.M
	if cV <= cW {
		goto bB
	}
	ac = L
	ad = R
	ae = 1174
	af = cV
	goto c
bA:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bC
	}
	hZ = m.G22
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_GivenExceptionMatches(m, cT, h0)
	a = m.M
	if h1 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	cU = Fn11510(m, bV)
	a = m.M
	if cU == 0 {
		goto J
	}
	R = cU
	goto N
bB:
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		goto O
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	cZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cZ {
		goto P
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c0
	if c0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	if cW != 1 {
		goto bD
	}
	c1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[274])))
	bW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[275])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bW, h3)
	a = m.M
	if aA == 0 {
		goto bE
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c2 {
		z = aA
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c2 + 1
	z = aA
Q:
	kb = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[280])))
	kc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if fK == 0 {
		goto bF
	}
	kd = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, d, fJ)
	a = m.M
	A = kd
bG:
	if A != 0 {
		goto bp
	}
	bv = z
	bw = c
	bx = 1175
	goto q
bD:
	h7 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[278])))
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if c6 == 0 {
		goto bH
	}
	h9 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	N = h9
bI:
	if N != 0 {
		goto bJ
	}
	f = c
	g = 1176
	goto a
bE:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto R
	}
	h4 = m.G22
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, c3, h5)
	a = m.M
	if h6 != 0 {
		goto bK
	}
	f = c
	g = 1175
	goto a
R:
	c4 = Fn11510(m, bW)
	a = m.M
	if c4 != 0 {
		z = c4
		goto Q
	}
	f = c
	g = 1175
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
bH:
	ia = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	N = ia
	goto bI
bJ:
	c7 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[274])))
	bX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[281])))
	ic = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ib, bX, ic)
	a = m.M
	if aB == 0 {
		goto bL
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c8 {
		S = aB
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c8 + 1
	S = aB
S:
	db = 0
	dc = Fn11692(m, N, S)
	a = m.M
	if db <= dc {
		goto bM
	}
	ac = S
	ad = N
	ae = 1176
	af = db
	goto c
T:
	bv = N
	bw = c
	bx = 1176
	goto q
bL:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto bN
	}
	id = m.G22
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, c9, ie)
	a = m.M
	if ig == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	da = Fn11510(m, bX)
	a = m.M
	if da == 0 {
		goto T
	}
	S = da
	goto S
bM:
	dd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = de
	if de != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	df = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < df {
		goto V
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dg
	if dg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	if dc == 0 {
		goto bO
	}
	ih = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[282])))
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
bP:
	ii = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[283])))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if dj == 0 {
		goto bQ
	}
	ik = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, d, di)
	a = m.M
	l = ik
bR:
	bq = 0
	if l != 0 {
		goto bS
	}
	dk = 0
	F = j
	G = c
	H = dk
	I = bq
	J = 1177
	K = dk
	goto e
bT:
	fx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fx {
		goto W
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fy
	if fy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[284])))
	aQ = m.Env.PyUnicode_Join(m, j2, al)
	a = m.M
	if aQ != 0 {
		goto bU
	}
	fL = j
	fM = c
	fN = 1177
	fO = al
	goto be
X:
	fw = 0
	a0 = j
	a1 = fv
	a2 = fw
	a3 = 1177
	a4 = fw
	a5 = y
	goto t
bV:
	jZ = m.G5
	j0 = Fn11525(m, y, jZ, b+112)
	a = m.M
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(fu)
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al != 0 {
		goto bT
	}
	fv = fu
	goto X
v:
	bu = 1177
	fr = m.G1
	Fn11507(m, fr+32509, bu, fr+2541)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if fs <= 1073741823 {
		goto bW
	}
	F = j
	G = c
	H = 0
	I = bq
	J = bu
	K = l
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l
	fm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fm {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fm + 1
bX:
	jO = m.G2
	aO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[285])))
	jQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[286])))
	jR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[287])))
	jS = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[288])))
	jT = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[289])))
	y = Fn11643(m, jP, jO+6326, jQ, Y, jR, jS, jT)
	a = m.M
	if y == 0 {
		aP = Y
		goto v
	}
	fn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fn {
		goto Z
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fo
	if fo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Z:
	fp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fp {
		goto aa
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fq
	if fq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+60)))
	jV = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(jV)
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	if jU == ca {
		goto bV
	}
	jW = m.G1
	jX = m.G9
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	m.Env.PyErr_SetString(m, jY, jW+54673)
	a = m.M
	fv = ca
	goto X
bO:
	ip = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[278])))
	iq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if du == 0 {
		goto bY
	}
	ir = m.T0[du].(func(*base.Module, int32, int32) int32)(m, d, dt)
	a = m.M
	O = ir
bZ:
	if O != 0 {
		goto b0
	}
	f = c
	g = 1178
	goto a
bQ:
	il = m.Env.PyObject_GetAttr(m, d, di)
	a = m.M
	l = il
	goto bR
bS:
	dl = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[290])))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[291])))
	if dm < 1 {
		goto b1
	}
	im = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if im == 16 {
		dn = m.G1
		do = dm + -1
		*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[291]))) = do
		aC = *(*int32)(unsafe.Add(a, uint32(dn+1059076+do<<2)+2644))
		hw = 0
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = hw
		*(*int64)(unsafe.Add(a, uint32(aC))) = hw
		in = m.Env.PyObject_Init(m, aC, br)
		a = m.M
		m.Env.PyObject_GC_Track(m, aC)
		a = m.M
		Y = aC
		goto Y
	}
b1:
	io = *(*int32)(unsafe.Add(a, uint32(br)+152))
	dp = m.T0[io].(func(*base.Module, int32, int32) int32)(m, br, 0)
	a = m.M
	if dp != 0 {
		Y = dp
		goto Y
	}
	dq = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < dr {
		aP = dq
		goto v
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr + 1
	aP = ds
	goto v
bY:
	is = m.Env.PyObject_GetAttr(m, d, dt)
	a = m.M
	O = is
	goto bZ
b0:
	dv = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[274])))
	bY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[292])))
	iu = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, it, bY, iu)
	a = m.M
	if aD == 0 {
		goto b2
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dw {
		T = aD
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dw + 1
	T = aD
ab:
	dz = 0
	dA = Fn11692(m, O, T)
	a = m.M
	if dz <= dA {
		goto b3
	}
	ac = O
	ad = dz
	ae = 1178
	af = T
	goto c
ac:
	an = O
	ao = 1178
	ap = 0
	goto f
b2:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto b4
	}
	iv = m.G22
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_GivenExceptionMatches(m, dx, iw)
	a = m.M
	if ix == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	dy = Fn11510(m, bY)
	a = m.M
	if dy == 0 {
		goto ac
	}
	T = dy
	goto ab
b3:
	dB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dB {
		goto ad
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dC
	if dC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ad:
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dD {
		goto ae
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dE
	if dE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ae:
	if dA == 0 {
		goto b5
	}
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[293])))
	if iz == 0 {
		goto af
	}
	iA = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[283])))
	iB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if dG == 0 {
		goto b6
	}
	iC = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, d, dF)
	a = m.M
	n = iC
b7:
	dH = 1179
	if n == 0 {
		f = c
		g = dH
		goto a
	}
	iE = m.G18
	if n == iE {
		goto ag
	}
	iF = m.G17
	if n == iF {
		goto ag
	}
	iG = m.G5
	if n != iG {
		goto b8
	}
ag:
	iH = m.G18
	em = base.B2i32(n == iH)
b9:
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < en {
		goto ah
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eo
	if eo != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	if em != 0 {
		goto af
	}
	i6 = m.G57
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	b2 = 0
	Fn11542(m, i7, b2, b2, b2)
	a = m.M
	f = c
	g = dH
	goto a
ai:
	b9 = 0
	cl = fj
	cm = b9
	cn = b9
	co = fk
	cp = b9
	cq = fl
	goto F
af:
	i8 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[294])))
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ep {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ep + 1
ca:
	eq = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[274])))
	b3 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[275])))
	ja = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, i9, b3, ja)
	a = m.M
	if aG == 0 {
		goto cb
	}
	er = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < er {
		t = aG
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = er + 1
	t = aG
aj:
	je = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[276])))
	jf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if ev == 0 {
		goto cc
	}
	jg = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, d, eu)
	a = m.M
	ai = jg
cd:
	aH = 1181
	if ai != 0 {
		goto ce
	}
	b4 = 0
	aU = h
	aV = b4
	aW = t
	aX = aH
	aY = b4
	aZ = b4
	goto g
b5:
	iI = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[278])))
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if dL == 0 {
		goto cf
	}
	iK = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, d, dK)
	a = m.M
	U = iK
cg:
	if U != 0 {
		goto ch
	}
	f = c
	g = 1183
	goto a
b6:
	iD = m.Env.PyObject_GetAttr(m, d, dF)
	a = m.M
	n = iD
	goto b7
b8:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dI <= dJ {
		em = dJ
		goto b9
	}
	fj = dI
	fk = 1179
	fl = n
	goto ai
cf:
	iL = m.Env.PyObject_GetAttr(m, d, dK)
	a = m.M
	U = iL
	goto cg
ch:
	dM = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[274])))
	bZ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[295])))
	iN = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iM, bZ, iN)
	a = m.M
	if aE == 0 {
		goto ci
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		V = aE
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dN + 1
	V = aE
ak:
	dQ = 0
	dR = Fn11645(m, U, V)
	a = m.M
	if dQ <= dR {
		goto cj
	}
	ei = V
	ej = dQ
	ek = 1183
ck:
	el = 0
	a0 = el
	a1 = ei
	a2 = ej
	a3 = ek
	a4 = el
	a5 = U
	goto t
al:
	eh = 0
	ei = eh
	ej = eh
	ek = 1183
	goto ck
ci:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto cl
	}
	iO = m.G22
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_GivenExceptionMatches(m, dO, iP)
	a = m.M
	if iQ == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	dP = Fn11510(m, bZ)
	a = m.M
	if dP == 0 {
		goto al
	}
	V = dP
	goto ak
cj:
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto am
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	dU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dU {
		goto an
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dV
	if dV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	if dR == 0 {
		e = c
		goto b
	}
	dW = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[274])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[296])))
	iS = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iR, b0, iS)
	a = m.M
	if aF == 0 {
		goto cm
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dX {
		o = aF
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX + 1
	o = aF
ao:
	iW = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[278])))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if d1 == 0 {
		goto cn
	}
	iY = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, d, d0)
	a = m.M
	w = iY
co:
	if w != 0 {
		goto cp
	}
	bv = o
	bw = c
	bx = 1184
	goto q
cm:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto ap
	}
	iT = m.G22
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_GivenExceptionMatches(m, dY, iU)
	a = m.M
	if iV != 0 {
		goto cq
	}
	f = c
	g = 1184
	goto a
ap:
	dZ = Fn11510(m, b0)
	a = m.M
	if dZ != 0 {
		o = dZ
		goto ao
	}
	f = c
	g = 1184
	goto a
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
cn:
	iZ = m.Env.PyObject_GetAttr(m, d, d0)
	a = m.M
	w = iZ
	goto co
cp:
	d2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+52))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)+56))
	if d4 == 0 {
		goto aq
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if d5 == 0 {
		goto aq
	}
	i0 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, o, w)
	a = m.M
	k = i0
ar:
	if k != 0 {
		goto cr
	}
	ac = w
	ad = o
	ae = 1184
	af = 0
	goto c
aq:
	if d3 == 0 {
		goto cs
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	if i1 != 0 {
		i2 = Fn11515(m, o, w)
		a = m.M
		k = i2
		goto ar
	}
cs:
	i3 = Fn11516(m, o, w)
	a = m.M
	k = i3
	goto ar
cr:
	d6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d6 {
		goto as
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d7
	if d7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto at
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	ea = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ea {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ea + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	bs = m.Env.PyObject_VectorcallMethod(m, i5, b+112, int32(-2147483646), int32(0))
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eb {
		goto w
	}
	b1 = eb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		ed = b1
		goto cu
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec
cu:
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	if ee != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if bs == 0 {
		f = c
		g = 1184
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ef {
		e = bs
		goto b
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	if eg != 0 {
		e = bs
		goto b
	}
	bC = bs
	goto l
au:
	an = h
	ao = 1181
	ap = 0
	goto f
cb:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto cv
	}
	jb = m.G22
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, es, jc)
	a = m.M
	if jd == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	et = Fn11510(m, b3)
	a = m.M
	if et == 0 {
		goto au
	}
	t = et
	goto aj
cc:
	jh = m.Env.PyObject_GetAttr(m, d, eu)
	a = m.M
	ai = jh
	goto cd
ce:
	ji = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jj = m.G12
	if ji == jj {
		goto cw
	}
	eA = b + 116
	aI = t
	aj = 0
	eB = -2147483647
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	eC = 0
	u = Fn11494(m, aI, eA, eB, eC)
	a = m.M
	if aj == eC {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	eF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eF {
		goto av
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eG
	if eG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	eH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eH {
		goto aw
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eI
	if eI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aw:
	aJ = 0
	if u == aJ {
		an = h
		ao = aH
		ap = aJ
		goto f
	}
	jk = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[283])))
	jl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if eK == 0 {
		goto cy
	}
	jm = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, d, eJ)
	a = m.M
	v = jm
cz:
	if v == 0 {
		ac = h
		ad = u
		ae = aH
		af = aJ
		goto c
	}
	eL = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[298])))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[299])))
	if eM < 1 {
		goto ax
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if jo != 16 {
		goto ax
	}
	eN = m.G1
	eO = eM + -1
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[299]))) = eO
	aK = *(*int32)(unsafe.Add(a, uint32(eN+1059076+eO<<2)+2680))
	hx = 0
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = hx
	*(*int64)(unsafe.Add(a, uint32(aK))) = hx
	jp = m.Env.PyObject_Init(m, aK, bt)
	a = m.M
	m.Env.PyObject_GC_Track(m, aK)
	a = m.M
	W = aK
cA:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = v
	eT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eT {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eT + 1
cB:
	jr = m.G2
	aL = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[285])))
	jt = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[300])))
	ju = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[287])))
	jv = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[288])))
	jw = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[289])))
	x = Fn11643(m, js, jr+6325, jt, W, ju, jv, jw)
	a = m.M
	if x == 0 {
		aM = W
		goto y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eU {
		goto ay
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eV
	if eV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		goto az
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eX
	if eX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+60)))
	jy = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(jy)
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	if jx == b7 {
		goto cC
	}
	jz = m.G1
	jA = m.G9
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	m.Env.PyErr_SetString(m, jB, jz+54673)
	a = m.M
	e2 = b7
cD:
	e3 = 0
	bF = h
	g8 = u
	g9 = x
	ha = e3
	hb = aH
	hc = e3
	hd = e2
	goto G
cw:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ew {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ew + 1
cE:
	ex = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ex {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = ex + 1
cF:
	ey = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	eA = b + 112
	aI = b5
	aj = b6
	eB = 2
	goto cx
cy:
	jn = m.Env.PyObject_GetAttr(m, d, eJ)
	a = m.M
	v = jn
	goto cz
aB:
	aU = h
	aV = u
	aW = v
	aX = b8
	aY = 0
	aZ = aJ
	goto g
cG:
	e4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e4 {
		goto aC
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e5
	if e5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[284])))
	aN = m.Env.PyUnicode_Join(m, jF, ak)
	a = m.M
	if aN != 0 {
		goto cH
	}
	e6 = 0
	aU = h
	aV = u
	aW = ak
	aX = aH
	aY = e6
	aZ = e6
	goto g
cC:
	jC = m.G5
	jD = Fn11525(m, x, jC, b+112)
	a = m.M
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(e1)
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak != 0 {
		goto cG
	}
	e2 = e1
	goto cD
y:
	b8 = 1181
	eY = m.G1
	Fn11507(m, eY+32509, b8, eY+2541)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eZ {
		goto aB
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e0
	if e0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aU = h
	aV = u
	aW = v
	aX = b8
	aY = 0
	aZ = aJ
	goto g
ax:
	jq = *(*int32)(unsafe.Add(a, uint32(bt)+152))
	eP = m.T0[jq].(func(*base.Module, int32, int32) int32)(m, bt, 0)
	a = m.M
	if eP != 0 {
		W = eP
		goto cA
	}
	eQ = m.G5
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < eR {
		aM = eQ
		goto y
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = eR + 1
	aM = eS
	goto y
cH:
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e7 {
		goto aD
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e8
	if e8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	X = m.Env.PyObject_VectorcallMethod(m, jH, b+112, int32(-2147483645), int32(0))
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e9 {
		goto aE
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fa
	if fa != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	fb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fb {
		goto aF
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fc
	if fc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	fd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fd {
		goto aG
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fe
	if fe != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aG:
	if X == 0 {
		f = c
		g = 1180
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jI = m.G27
	if ff == jI {
		goto cI
	}
	jJ = m.G5
	if X != jJ {
		fg = m.G1
		jK = *(*int32)(unsafe.Add(a, uint32(ff)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = fg + 27978
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = jK
		jL = m.G15
		jM = *(*int32)(unsafe.Add(a, uint32(jL)))
		jN = m.Env.PyErr_Format(m, jM, fg+27439, b)
		a = m.M
		fj = 0
		fk = 1180
		fl = X
		goto ai
	}
cI:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		e = X
		goto b
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fi
	if fi == 0 {
		bC = X
		goto l
	}
	e = X
	goto b
bW:
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ft
	if ft != 0 {
		F = j
		G = c
		H = 0
		I = bq
		J = bu
		K = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	F = j
	G = c
	H = 0
	I = bq
	J = bu
	K = l
	goto e
bU:
	fz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fz {
		goto aH
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fA
	if fA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	Z = m.Env.PyObject_VectorcallMethod(m, j4, b+112, int32(-2147483646), int32(0))
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fB {
		goto aI
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fC
	if fC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto aJ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aJ:
	if Z == 0 {
		f = c
		g = 1177
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	j5 = m.G27
	if fF == j5 {
		goto cJ
	}
	j6 = m.G5
	if Z != j6 {
		goto cK
	}
cJ:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		e = Z
		goto b
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	if fH == 0 {
		bC = Z
		goto l
	}
	e = Z
	goto b
cK:
	fI = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fI + 27978
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j7
	j8 = m.G15
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, fI+27439, b+16)
	a = m.M
	an = Z
	ao = 1177
	ap = 0
	goto f
bF:
	ke = m.Env.PyObject_GetAttr(m, d, fJ)
	a = m.M
	A = ke
	goto bG
bq:
	ki = m.Env.PyObject_GetAttr(m, A, fQ)
	a = m.M
	aa = ki
	goto br
bs:
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fS {
		goto aK
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fT
	if fT != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	i = Fn11494(m, z, b+116, -2147483647, cb)
	a = m.M
	if i == 0 {
		F = z
		G = c
		H = 0
		I = cb
		J = 1175
		K = aa
		goto e
	}
	fU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fU {
		goto aL
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fV
	if fV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aL:
	fW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fW {
		goto aM
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fX
	if fX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aM:
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kj = m.G27
	if cc != kj {
		goto cL
	}
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if fY <= 1073741823 {
		goto cM
	}
	p = i
z:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kw = m.G27
	if ce != kw {
		goto cN
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f1 {
		B = c
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f1 + 1
	B = c
aN:
	cf = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kK
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	kL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	f5 = 25
	f6 = 31
	f7 = 2
	f8 = 7
	bB = Fn11688(m, b+112, 5, kL+kM+11, f4<<(uint(f5)%32)>>(uint(f6)%32)+int32(uint32(f4)>>(uint(f7)%32))&f8|(f3<<(uint(f5)%32)>>(uint(f6)%32)+int32(uint32(f3)>>(uint(f7)%32))&f8))
	a = m.M
	if bB != 0 {
		goto cO
	}
	f9 = 0
	g3 = B
	g4 = f9
	g5 = 1175
	g6 = p
	g7 = f9
	goto I
aO:
	if 1073741823 < cd {
		p = bz
		goto z
	}
	f0 = cd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f0
	if f0 != 0 {
		p = bz
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = bz
	goto z
cL:
	kk = m.G26
	if cc != kk {
		goto cP
	}
	kl = m.G26
	km = *(*int32)(unsafe.Add(a, uint32(kl)+44))
	kn = m.T0[km].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	by = kn
aP:
	if by != 0 {
		goto cQ
	}
	an = i
	ao = 1175
	ap = 0
	goto f
cM:
	fZ = fY + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fZ
	cd = fZ
	bz = i
	goto aO
cP:
	ko = m.G10
	if cc == ko {
		kp = m.G10
		kq = *(*int32)(unsafe.Add(a, uint32(kp)+44))
		kr = m.T0[kq].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		by = kr
		goto aP
	}
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[303])))
	ku = m.Env.PyObject_Format(m, i, kt)
	a = m.M
	by = ku
	goto aP
cQ:
	kv = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = kv
	bz = by
	goto aO
cN:
	kx = m.G26
	if ce != kx {
		goto cR
	}
	ky = m.G26
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+44))
	kA = m.T0[kz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bA = kA
aQ:
	if bA != 0 {
		B = bA
		goto aN
	}
	f2 = 0
	bG = c
	bH = f2
	bI = f2
	bJ = 1175
	bK = p
	goto bf
cR:
	kB = m.G10
	if ce == kB {
		kC = m.G10
		kD = *(*int32)(unsafe.Add(a, uint32(kC)+44))
		kE = m.T0[kD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bA = kE
		goto aQ
	}
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[303])))
	kH = m.Env.PyObject_Format(m, c, kG)
	a = m.M
	bA = kH
	goto aQ
cO:
	ga = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ga {
		goto aR
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gb
	if gb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	gc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gc {
		goto aS
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gd
	if gd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ge {
		e = bB
		goto b
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	if gf != 0 {
		e = bB
		goto b
	}
	bC = bB
	goto l
bm:
	kQ = m.Env.PyObject_GetAttr(m, d, gg)
	a = m.M
	q = kQ
	goto bn
bo:
	kR = m.G18
	if q == kR {
		goto aT
	}
	kS = m.G17
	if q == kS {
		goto aT
	}
	kT = m.G5
	if q != kT {
		goto cS
	}
aT:
	kU = m.G18
	gk = base.B2i32(q == kU)
cT:
	gl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gl {
		goto aU
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gm
	if gm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aU:
	if gk != 0 {
		goto cU
	}
	D = e
m:
	gN = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[274])))
	ci = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[304])))
	ls = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, lr, ci, ls)
	a = m.M
	if aS == 0 {
		goto cV
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gO {
		E = aS
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gO + 1
	E = aS
aV:
	lw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lx = m.G12
	if lw == lx {
		goto cW
	}
	am = 0
	aT = E
	gV = b + 96
	gW = -2147483647
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	gX = 0
	gY = Fn11494(m, aT, gV, gW, gX)
	a = m.M
	if am == gX {
		goto A
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gZ {
		goto A
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g0
	if g0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	g1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g1 {
		goto aW
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g2
	if g2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aW:
	if gY != 0 {
		bk = gY
		bl = D
		goto D
	}
	f = D
	g = 1188
	goto a
cS:
	gj = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= gj {
		gk = gj
		goto cT
	}
	au = e
	av = q
	aw = 1186
	goto j
aX:
	bL = e
	bM = P
	bN = 1186
	goto bg
cU:
	kV = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[278])))
	kW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if gp == 0 {
		goto cY
	}
	kX = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, d, gn)
	a = m.M
	P = kX
cZ:
	if P != 0 {
		goto c0
	}
	f = e
	g = gi
	goto a
cY:
	kY = m.Env.PyObject_GetAttr(m, d, gn)
	a = m.M
	P = kY
	goto cZ
c0:
	gq = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[274])))
	cg = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[295])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cg, k0)
	a = m.M
	if aR == 0 {
		goto c1
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gr {
		ab = aR
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gr + 1
	ab = aR
aY:
	gu = Fn11645(m, P, ab)
	a = m.M
	if 0 <= gu {
		goto c2
	}
	bg = e
	bh = P
	bi = ab
	bj = 1186
	goto E
c1:
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs == 0 {
		goto c3
	}
	k1 = m.G22
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, gs, k2)
	a = m.M
	if k3 == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	gt = Fn11510(m, cg)
	a = m.M
	if gt == 0 {
		goto aX
	}
	ab = gt
	goto aY
c2:
	gv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gv {
		goto aZ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aZ:
	gx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gx {
		goto a0
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gy
	if gy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	if gu != 0 {
		goto a1
	}
	k4 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[283])))
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(k5)+72))
	if gA == 0 {
		goto c4
	}
	k6 = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, d, gz)
	a = m.M
	r = k6
c5:
	if r != 0 {
		goto c6
	}
	f = e
	g = 1186
	goto a
a1:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lc = m.G27
	if ch != lc {
		goto c7
	}
	gG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gG {
		C = e
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gG + 1
	C = e
a2:
	gH = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lp
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	lq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bE = Fn11688(m, b+100, 3, lq+10, gI<<25>>31+int32(uint32(gI)>>2)&7)
	a = m.M
	if bE != 0 {
		goto c8
	}
	bg = e
	bh = 0
	bi = C
	bj = 1187
	goto E
c4:
	k7 = m.Env.PyObject_GetAttr(m, d, gz)
	a = m.M
	r = k7
	goto c5
c6:
	k8 = m.G18
	if r == k8 {
		goto a3
	}
	k9 = m.G17
	if r == k9 {
		goto a3
	}
	la = m.G5
	if r != la {
		goto c9
	}
a3:
	lb = m.G18
	gD = base.B2i32(r == lb)
da:
	gE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gE {
		goto a4
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gF
	if gF != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a4:
	if gD == 0 {
		goto a1
	}
	D = e
	goto m
c9:
	gB = 0
	gC = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if gB <= gC {
		gD = gC
		goto da
	}
	aq = e
	ar = gB
	as = r
	at = 1186
	goto i
c7:
	ld = m.G26
	if ch != ld {
		goto db
	}
	le = m.G26
	lf = *(*int32)(unsafe.Add(a, uint32(le)+44))
	lg = m.T0[lf].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bD = lg
a5:
	if bD != 0 {
		C = bD
		goto a2
	}
	f = e
	g = 1187
	goto a
db:
	lh = m.G10
	if ch == lh {
		li = m.G10
		lj = *(*int32)(unsafe.Add(a, uint32(li)+44))
		lk = m.T0[lj].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bD = lk
		goto a5
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[303])))
	ln = m.Env.PyObject_Format(m, e, lm)
	a = m.M
	bD = ln
	goto a5
c8:
	gJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gJ {
		goto a6
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gK
	if gK != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	gL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gL {
		D = bE
		goto m
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gM
	if gM != 0 {
		D = bE
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	D = bE
	goto m
cV:
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == 0 {
		goto a7
	}
	lt = m.G22
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_GivenExceptionMatches(m, gP, lu)
	a = m.M
	if lv != 0 {
		goto dc
	}
	f = D
	g = 1188
	goto a
a7:
	gQ = Fn11510(m, ci)
	a = m.M
	if gQ != 0 {
		E = gQ
		goto aV
	}
	f = D
	g = 1188
	goto a
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cW:
	cj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gR {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gR + 1
dd:
	gS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gS {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gS + 1
de:
	gT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gT {
		goto a8
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gU
	if gU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a8:
	am = ck
	aT = cj
	gV = b + 92
	gW = 2
	goto cX
}
