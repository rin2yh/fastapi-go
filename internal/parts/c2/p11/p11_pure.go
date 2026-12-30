//go:build !arm64 && !amd64

package p11

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p10"
	"unsafe"
)

func Fn5140(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn5136(m, l0)
	return a
}
func Fn8471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cu, gw, e, cv, c, gx, gy, cw, gz, gA, gB, cx, gC, bp, gD, aw int32
	var cy, cz, gE, gF, gG, cA, ah, cB, cC, gH, gI, bq, cD, cE, a0, gJ int32
	var br, cF, gK, gL, cG, a1, cH, cI, gM, cJ, bs, gN, cK, gO, gP, f int32
	var cL, gQ, gR, cM, cN, cO, cP, cQ, a2, gS, cR, gT, a3, bt, a4, a5 int32
	var cS, cT, cU, cV, cW, cX, cY, bu, gU, gV, a6, a7, a8, a9, cZ, c0 int32
	var c1, d, ai, c2, bv, c3, g, gW, gX, c4, gY, bw, c5, bx, c6, by int32
	var c7, bz, c8, c9, gZ, g0, g1, da, db, dc, dd, de, n, df, ba, dg int32
	var dh, bA, di, g2, b, g3, ax, g4, g5, bB, g6, g7, g8, g9, dj, A int32
	var ha, hb, hc, hd, he, bC, dk, dl, dm, hf, ay, hg, hh, bD, hi, hj int32
	var hk, hl, dn, B, hm, hn, ho, hp, hq, bE, do, dp, dq, hr, az, hs int32
	var ht, bF, hu, hv, hw, hx, dr, C, hy, hz, hA, hB, hC, bG, ds, dt int32
	var du, hD, aA, hE, hF, bH, hG, hH, hI, hJ, dv, D, hK, hL, hM, hN int32
	var hO, bI, dw, dx, dy, hP, aB, hQ, hR, bJ, hS, hT, hU, hV, dz, E int32
	var hW, hX, hY, hZ, h0, bK, dA, dB, dC, h1, aC, h2, h3, bL, h4, h5 int32
	var h6, h7, dD, F, h8, h9, ia, ib, ic, bM, dE, dF, dG, id, aD, ie int32
	var ig, bN, ih, ii, ij, dH, G, ik, il, im, in, io, bO, dI, dJ, ip int32
	var aE, dK, dL, iq, bP, dM, ir, is, dN, it, dO, bQ, iu, dP, iv, iw int32
	var t, ix, iy, iz, iA, dQ, h, i, aF, dR, dS, dT, iB, bR, dU, iC int32
	var iD, dV, iE, dW, bS, iF, dX, iG, iH, aj, dY, dZ, iI, iJ, bT, d0 int32
	var iK, iL, d1, iM, d2, bU, iN, d3, iO, iP, ak, d4, d5, iQ, iR, bV int32
	var d6, iS, iT, d7, iU, d8, bW, iV, d9, iW, iX, N, iY, ea, bX, iZ int32
	var eb, i0, i1, V, ec, ed, ee, ef, eg, eh, i2, bY, ei, i3, i4, ej int32
	var i5, ek, bZ, i6, el, i7, i8, O, i9, em, b0, ja, en, jb, jc, W int32
	var eo, ep, eq, er, es, jd, b1, et, je, jf, eu, jg, ev, b2, jh, ew int32
	var ji, jj, X, jk, jl, aG, ex, ey, ez, eA, jm, eB, b3, jn, eC, jo int32
	var jp, bb, bc, jq, b4, eD, jr, js, eE, jt, bd, eF, ju, jv, eG, jw int32
	var eH, b5, jx, eI, jy, jz, al, eJ, eK, jA, H, jB, jC, I, jD, eL int32
	var jE, eM, jF, jG, q, be, eN, jH, jI, P, jJ, eO, jK, eP, jL, jM int32
	var v, eQ, eR, jN, eS, b6, jO, eT, jP, jQ, am, jR, jS, aH, aI, eU int32
	var eV, b7, b8, eW, eX, bf, Y, bg, aJ, aK, eY, eZ, e0, e1, jT, jU int32
	var aL, aM, e2, e3, b9, ca, e4, e5, aN, bh, bi, Z, cb, e6, e7, e8 int32
	var e9, bj, jV, cc, fa, jW, jX, fb, jY, jZ, fc, j0, j1, j2, j3, j4 int32
	var aO, j5, fd, fe, bk, cd, ff, j6, fg, ce, fh, j7, fi, fj, J, fk int32
	var fl, fm, K, j8, fn, j9, fo, ka, kb, r, fp, fq, fr, kc, cf, kd int32
	var aP, fs, ft, ke, kf, kg, fu, L, kh, fv, ki, fw, kj, kk, w, cg int32
	var ch, fx, fy, kl, fz, ci, km, fA, kn, ko, an, kp, kq, cj, ck, fB int32
	var fC, fD, fE, ao, fF, aQ, fG, fH, aR, fI, fJ, fK, fL, fM, fN, kr int32
	var ks, cl, cm, fO, fP, fQ, fR, ap, fS, fT, aS, fU, cn, fV, fW, fX int32
	var fY, fZ, f0, bl, f1, kt, co, f2, ku, kv, f3, bm, f4, f5, x, u int32
	var y, z, f6, f7, f8, f9, j, k, l, ga, cp, cq, gb, gc, gd, ge int32
	var gf, gg, aq, ar, as, cr, gh, gi, at, au, av, gj, Q, R, S, T int32
	var U, cs, aT, aU, aV, aW, aX, aY, gk, gl, aa, ab, ac, ad, ae, gm int32
	var gn, gp, gq, gr, gs, gt, gu, o, p, s, ct, kw, gv, aZ, bn, bo int32
	var af, ag int32
	cu = 0
	gw = m.G0
	e = gw - 16
	m.G0 = e
	cv = e + 12
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gx {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	case 4:
		goto aY
	case 5:
		goto aZ
	default:
		af = e
		ag = cu
	}
i:
	m.G0 = af + 16
	return ag
k:
	*(*int32)(unsafe.Add(a, uint32(aZ)+56)) = -1
	Fn8309(m, aZ)
	a = m.M
	af = bn
	ag = bo
	goto i
d:
	ct = 0
	kw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if kw == ct {
		aZ = o
		bn = p
		bo = ct
		goto k
	}
	gv = m.G1
	Fn8475(m)
	a = m.M
	Fn8298(m, gv+96454, s, gv+2515)
	a = m.M
	aZ = o
	bn = p
	bo = ct
	goto k
l:
	if ad == 0 {
		goto s
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gm {
		goto s
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gn
	if gn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	if ac == 0 {
		goto t
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gp {
		goto t
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gq
	if gq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	if aa == 0 {
		goto u
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gr {
		goto u
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gs
	if gs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	if ae == 0 {
		o = l0
		p = e
		s = ab
		goto d
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gt {
		o = l0
		p = e
		s = ab
		goto d
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gu
	if gu != 0 {
		o = l0
		p = e
		s = ab
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	o = l0
	p = e
	s = ab
	goto d
v:
	gk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gk {
		aa = aT
		ab = aU
		ac = aV
		ad = aW
		ae = aY
		goto l
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gl
	if gl != 0 {
		aa = aT
		ab = aU
		ac = aV
		ad = aW
		ae = aY
		goto l
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aa = aT
	ab = aU
	ac = aV
	ad = aW
	ae = aY
	goto l
h:
	cs = 0
	if T == cs {
		aa = Q
		ab = R
		ac = cs
		ad = S
		ae = U
		goto l
	}
	aT = Q
	aU = R
	aV = cs
	aW = S
	aX = T
	aY = U
	goto v
j:
	gj = 0
	Q = at
	R = au
	S = gj
	T = av
	U = gj
	goto h
m:
	cr = 0
	gh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gh {
		at = cr
		au = aq
		av = as
		goto j
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gi
	if gi != 0 {
		at = cr
		au = aq
		av = as
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	at = cr
	au = aq
	av = as
	goto j
L:
	gg = 0
	aT = gc
	aU = gd
	aV = gg
	aW = gg
	aX = ge
	aY = gf
	goto v
w:
	gb = 0
	gc = gb
	gd = cp
	ge = cq
	gf = gb
	goto L
M:
	cp = 1013
	cq = r
	goto w
b:
	ga = 0
	Q = ga
	R = j
	S = k
	T = l
	U = ga
	goto h
N:
	j = f8
	k = 0
	l = f9
	goto b
f:
	f6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f6 {
		goto O
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f7
	if f7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if y != 0 {
		aq = x
		ar = y
		as = z
		goto m
	}
	f8 = x
	f9 = z
	goto N
x:
	j8 = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[0])))
	j9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if fo == 0 {
		goto a0
	}
	ka = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, K, fn)
	a = m.M
	r = ka
a1:
	if r != 0 {
		goto a2
	}
	aq = 1013
	ar = K
	as = 0
	goto m
P:
	c2 = cZ
	bv = c0
	c3 = c1
Q:
	switch bv {
	case 0:
		goto a3
	default:
	}
	g = c2
e:
	if ai != 0 {
		goto a4
	}
	gW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = m.G14
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gW != gX {
		goto a5
	}
	if c4 <= g {
		goto n
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(gY+g<<2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if c5 < 1073741824 {
		by = bw
		c7 = c5
		goto R
	}
	bz = bw
S:
	n = g + 1
	df = bz
a6:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = df
	if ba == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dg {
		goto y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dh
	if dh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
y:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	di = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < di {
		b = bA
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = di + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = g2
a7:
	g3 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[1])))
	g4 = m.G5
	if ax != g4 {
		goto a8
	}
	g5 = m.G5
	if b != g5 {
		goto o
	}
a:
	fl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fl {
		g = n
		goto e
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fm
	if fm != 0 {
		g = n
		goto e
	}
	c2 = n
	bv = 0
	c3 = b
	goto Q
p:
	cZ = a6
	c0 = 1
	c1 = a7
	d = a8
	ai = a9
	goto P
z:
	gU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = gV
	a7 = cu
	a8 = bu
	a9 = gU
	goto p
aZ:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cY
	if l2 != 0 {
		bu = cX
		goto z
	}
	j = 1046
	k = cY
	l = cX
	goto b
aY:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cW
	if l2 != 0 {
		bu = cV
		goto z
	}
	j = 1042
	k = cW
	l = cV
	goto b
aX:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cU
	if l2 != 0 {
		bu = cT
		goto z
	}
	j = 1040
	k = cU
	l = cT
	goto b
aW:
	if l2 != 0 {
		goto a9
	}
	o = l0
	p = e
	s = 1014
	goto d
aV:
	if l2 != 0 {
		goto ba
	}
	o = l0
	p = e
	s = 1013
	goto d
aU:
	gy = m.G5
	if l2 == gy {
		goto bb
	}
	cw = 1012
	if l2 == 0 {
		o = l0
		p = e
		s = cw
		goto d
	}
	gz = m.G1
	gA = m.G15
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	m.Env.PyErr_SetString(m, gB, gz+36494)
	a = m.M
	o = l0
	p = e
	s = cw
	goto d
bb:
	cx = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[2])))
	bp = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[3])))
	gD = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bp, gD)
	a = m.M
	if aw == 0 {
		goto bc
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cy {
		K = aw
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cy + 1
	K = aw
	goto x
bc:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto T
	}
	gE = m.G22
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cz, gF)
	a = m.M
	if gG != 0 {
		goto bd
	}
	o = l0
	p = e
	s = 1013
	goto d
T:
	cA = Fn8301(m, bp)
	a = m.M
	if cA != 0 {
		K = cA
		goto x
	}
	o = l0
	p = e
	s = 1013
	goto d
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
ba:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB + 1
be:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cC
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
	bq = m.Env.PyObject_VectorcallMethod(m, gI, e+8, int32(-2147483647), cC)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cD {
		goto U
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	if cE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	if bq == 0 {
		o = l0
		p = e
		s = 1014
		goto d
	}
	a0 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a0 == 0 {
		cp = 1014
		cq = bq
		goto w
	}
	gJ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[5])))
	cF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cF {
		cG = br
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cF + 1
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[5])))
	cG = gL
bf:
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = cG
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a1 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cH {
		goto A
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cI
	if cI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	af = e
	ag = a0
	goto i
a9:
	gM = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[6])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if cK == 0 {
		goto bg
	}
	gO = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, bs, cJ)
	a = m.M
	f = gO
bh:
	if f != 0 {
		goto bi
	}
	o = l0
	p = e
	s = 1016
	goto d
bg:
	gP = m.Env.PyObject_GetAttr(m, bs, cJ)
	a = m.M
	f = gP
	goto bh
bi:
	cL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gQ = m.G14
	if cL == gQ {
		goto bj
	}
	gR = m.G13
	if cL != gR {
		goto bk
	}
bj:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if cM <= 1073741823 {
		goto bl
	}
	a6 = 0
	a7 = f
	a8 = f
	a9 = 0
	goto p
V:
	if 1073741823 < bt {
		a6 = a3
		a7 = f
		a8 = a4
		a9 = a5
		goto p
	}
	cS = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		a6 = a3
		a7 = f
		a8 = a4
		a9 = a5
		goto p
	}
	cZ = a3
	c0 = 0
	c1 = f
	d = a4
	ai = a5
	goto P
bk:
	cP = 1016
	cQ = 0
	a2 = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if a2 != 0 {
		goto bm
	}
	x = cP
	u = f
	y = cQ
	z = 0
	goto f
bl:
	cN = cM + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	cO = 0
	a3 = cO
	bt = cN
	a4 = f
	a5 = cO
	goto V
bm:
	gS = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gS)+112))
	if cR == 0 {
		x = cP
		u = f
		y = cQ
		z = a2
		goto f
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = -1
	bt = gT
	a4 = a2
	a5 = cR
	goto V
a3:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	bv = 1
	goto Q
n:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto W
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	dc = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < dd {
		aZ = l0
		bn = e
		bo = dc
		goto k
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = dd + 1
	aZ = l0
	bn = e
	bo = de
	goto k
a4:
	c8 = m.T0[ai].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if c8 != 0 {
		n = g
		df = c8
		goto a6
	}
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto n
	}
	gZ = m.G25
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = Fn8321(m, c9, g0)
	a = m.M
	if g1 != 0 {
		goto bn
	}
	j = 1016
	k = 0
	l = d
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(by))) = c7 + 1
	bz = by
	goto S
a5:
	if c4 <= g {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < c6 {
		bz = bx
		goto S
	}
	by = bx
	c7 = c6
	goto R
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
X:
	iB = m.G1
	bR = 0
	dU = 1031
	iC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[7])))
	dV = Fn8473(m, iC, iD)
	a = m.M
	if dV < bR {
		j = dU
		k = bR
		l = d
		goto b
	}
	if dV == 0 {
		goto bo
	}
	iE = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[7])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if dX == 0 {
		goto bp
	}
	iG = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, bS, dW)
	a = m.M
	aj = iG
bq:
	if aj == 0 {
		j = dU
		k = bR
		l = d
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dY {
		goto Y
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dZ
	if dZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	iI = m.G18
	if aj == iI {
		g = n
		goto e
	}
bo:
	iJ = m.G1
	bT = 0
	d0 = 1033
	iK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[8])))
	d1 = Fn8473(m, iK, iL)
	a = m.M
	if d1 < bT {
		j = d0
		k = bT
		l = d
		goto b
	}
	if d1 == 0 {
		goto br
	}
	iM = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[8])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if d3 == 0 {
		goto bs
	}
	iO = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, bU, d2)
	a = m.M
	ak = iO
bt:
	if ak == 0 {
		j = d0
		k = bT
		l = d
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d4 {
		goto Z
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d5
	if d5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	iQ = m.G17
	if ak == iQ {
		g = n
		goto e
	}
br:
	iR = m.G1
	bV = 0
	d6 = 1035
	iS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[9])))
	d7 = Fn8473(m, iS, iT)
	a = m.M
	if d7 < bV {
		j = d6
		k = bV
		l = d
		goto b
	}
	if d7 == 0 {
		goto aa
	}
	iU = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[9])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if d9 == 0 {
		goto bu
	}
	iW = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, bW, d8)
	a = m.M
	N = iW
bv:
	if N == 0 {
		j = d6
		k = bV
		l = d
		goto b
	}
	iY = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[10])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eb == 0 {
		goto bw
	}
	i0 = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, bX, ea)
	a = m.M
	V = i0
bx:
	ec = 1035
	if V != 0 {
		goto by
	}
	x = ec
	u = N
	y = 0
	z = d
	goto f
ab:
	dS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dS {
		goto ac
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dT
	if dT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	if dR == 0 {
		g = n
		goto e
	}
	goto X
c:
	aF = 0
	if i == aF {
		Q = aF
		R = h
		S = aF
		T = d
		U = aF
		goto h
	}
	x = h
	u = i
	y = aF
	z = d
	goto f
ad:
	if dm != 0 {
		goto a
	}
	hf = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[11])))
	hg = m.G5
	if ay != hg {
		goto bz
	}
	hh = m.G5
	if b == hh {
		goto a
	}
B:
	dn = 1019
	B = m.Env.PyObject_RichCompare(m, b, ay, int32(2))
	a = m.M
	if B == 0 {
		h = dn
		i = b
		goto c
	}
	hm = m.G18
	if B == hm {
		goto ae
	}
	hn = m.G17
	if B == hn {
		goto ae
	}
	ho = m.G5
	if B != ho {
		goto bA
	}
ae:
	hp = m.G18
	bE = base.B2i32(B == hp)
bB:
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		goto af
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dp
	if dp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	if bE < 0 {
		h = dn
		i = b
		goto c
	}
	dq = bE
bC:
	if dq != 0 {
		goto a
	}
	hr = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[12])))
	hs = m.G5
	if az != hs {
		goto bD
	}
	ht = m.G5
	if b == ht {
		goto a
	}
C:
	dr = 1019
	C = m.Env.PyObject_RichCompare(m, b, az, int32(2))
	a = m.M
	if C == 0 {
		h = dr
		i = b
		goto c
	}
	hy = m.G18
	if C == hy {
		goto ag
	}
	hz = m.G17
	if C == hz {
		goto ag
	}
	hA = m.G5
	if C != hA {
		goto bE
	}
ag:
	hB = m.G18
	bG = base.B2i32(C == hB)
bF:
	ds = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ds {
		goto ah
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dt
	if dt != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	if bG < 0 {
		h = dr
		i = b
		goto c
	}
	du = bG
bG:
	if du != 0 {
		goto a
	}
	hD = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[13])))
	hE = m.G5
	if aA != hE {
		goto bH
	}
	hF = m.G5
	if b == hF {
		goto a
	}
D:
	dv = 1019
	D = m.Env.PyObject_RichCompare(m, b, aA, int32(2))
	a = m.M
	if D == 0 {
		h = dv
		i = b
		goto c
	}
	hK = m.G18
	if D == hK {
		goto ai
	}
	hL = m.G17
	if D == hL {
		goto ai
	}
	hM = m.G5
	if D != hM {
		goto bI
	}
ai:
	hN = m.G18
	bI = base.B2i32(D == hN)
bJ:
	dw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dx
	if dx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	if bI < 0 {
		h = dv
		i = b
		goto c
	}
	dy = bI
bK:
	if dy != 0 {
		goto a
	}
	hP = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[14])))
	hQ = m.G5
	if aB != hQ {
		goto bL
	}
	hR = m.G5
	if b == hR {
		goto a
	}
E:
	dz = 1019
	E = m.Env.PyObject_RichCompare(m, b, aB, int32(2))
	a = m.M
	if E == 0 {
		h = dz
		i = b
		goto c
	}
	hW = m.G18
	if E == hW {
		goto ak
	}
	hX = m.G17
	if E == hX {
		goto ak
	}
	hY = m.G5
	if E != hY {
		goto bM
	}
ak:
	hZ = m.G18
	bK = base.B2i32(E == hZ)
bN:
	dA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dA {
		goto al
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dB
	if dB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	if bK < 0 {
		h = dz
		i = b
		goto c
	}
	dC = bK
bO:
	if dC != 0 {
		goto a
	}
	h1 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[15])))
	h2 = m.G5
	if aC != h2 {
		goto bP
	}
	h3 = m.G5
	if b == h3 {
		goto a
	}
F:
	dD = 1019
	F = m.Env.PyObject_RichCompare(m, b, aC, int32(2))
	a = m.M
	if F == 0 {
		h = dD
		i = b
		goto c
	}
	h8 = m.G18
	if F == h8 {
		goto am
	}
	h9 = m.G17
	if F == h9 {
		goto am
	}
	ia = m.G5
	if F != ia {
		goto bQ
	}
am:
	ib = m.G18
	bM = base.B2i32(F == ib)
bR:
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	if bM < 0 {
		h = dD
		i = b
		goto c
	}
	dG = bM
bS:
	if dG != 0 {
		goto a
	}
	id = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[16])))
	ie = m.G5
	if aD != ie {
		goto bT
	}
	ig = m.G5
	if b != ig {
		goto q
	}
	aE = 1
r:
	dK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ao:
	if aE != 0 {
		g = n
		goto e
	}
	iq = m.G1
	bP = 0
	dM = 1029
	ir = *(*int32)(unsafe.Add(a, uint32(c)+8))
	is = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[17])))
	dN = Fn8473(m, ir, is)
	a = m.M
	if dN < bP {
		j = dM
		k = bP
		l = d
		goto b
	}
	if dN == 0 {
		goto X
	}
	it = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[17])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iu)+72))
	if dP == 0 {
		goto bU
	}
	iv = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, bQ, dO)
	a = m.M
	t = iv
bV:
	if t == 0 {
		j = dM
		k = bP
		l = d
		goto b
	}
	ix = m.G18
	if t == ix {
		goto ap
	}
	iy = m.G17
	if t == iy {
		goto ap
	}
	iz = m.G5
	if t != iz {
		goto bW
	}
ap:
	iA = m.G18
	dR = base.B2i32(t == iA)
	goto ab
o:
	dj = 1019
	A = m.Env.PyObject_RichCompare(m, b, ax, int32(2))
	a = m.M
	if A == 0 {
		h = dj
		i = b
		goto c
	}
	ha = m.G18
	if A == ha {
		goto aq
	}
	hb = m.G17
	if A == hb {
		goto aq
	}
	hc = m.G5
	if A != hc {
		goto bX
	}
aq:
	hd = m.G18
	bC = base.B2i32(A == hd)
bY:
	dk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dk {
		goto ar
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dl
	if dl != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	if bC < 0 {
		h = dj
		i = b
		goto c
	}
	dm = bC
	goto ad
a8:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g6 = m.G10
	if bB == g6 {
		goto o
	}
	g7 = m.G26
	if bB != g7 {
		goto bZ
	}
	if b == ax {
		goto a
	}
	goto o
bZ:
	g8 = m.G27
	if bB != g8 {
		goto o
	}
	if b == ax {
		goto a
	}
	g9 = m.Env.PyUnicode_Equal(m, b, ax)
	a = m.M
	dm = base.B2i32(g9 != 0)
	goto ad
bX:
	he = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bC = he
	goto bY
bz:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hi = m.G10
	if bD == hi {
		goto B
	}
	hj = m.G26
	if bD != hj {
		goto b0
	}
	if b == ay {
		goto a
	}
	goto B
b0:
	hk = m.G27
	if bD != hk {
		goto B
	}
	if b == ay {
		goto a
	}
	hl = m.Env.PyUnicode_Equal(m, b, ay)
	a = m.M
	dq = base.B2i32(hl != 0)
	goto bC
bA:
	hq = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bE = hq
	goto bB
bD:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hu = m.G10
	if bF == hu {
		goto C
	}
	hv = m.G26
	if bF != hv {
		goto b1
	}
	if b == az {
		goto a
	}
	goto C
b1:
	hw = m.G27
	if bF != hw {
		goto C
	}
	if b == az {
		goto a
	}
	hx = m.Env.PyUnicode_Equal(m, b, az)
	a = m.M
	du = base.B2i32(hx != 0)
	goto bG
bE:
	hC = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bG = hC
	goto bF
bH:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hG = m.G10
	if bH == hG {
		goto D
	}
	hH = m.G26
	if bH != hH {
		goto b2
	}
	if b == aA {
		goto a
	}
	goto D
b2:
	hI = m.G27
	if bH != hI {
		goto D
	}
	if b == aA {
		goto a
	}
	hJ = m.Env.PyUnicode_Equal(m, b, aA)
	a = m.M
	dy = base.B2i32(hJ != 0)
	goto bK
bI:
	hO = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	bI = hO
	goto bJ
bL:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hS = m.G10
	if bJ == hS {
		goto E
	}
	hT = m.G26
	if bJ != hT {
		goto b3
	}
	if b == aB {
		goto a
	}
	goto E
b3:
	hU = m.G27
	if bJ != hU {
		goto E
	}
	if b == aB {
		goto a
	}
	hV = m.Env.PyUnicode_Equal(m, b, aB)
	a = m.M
	dC = base.B2i32(hV != 0)
	goto bO
bM:
	h0 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bK = h0
	goto bN
bP:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h4 = m.G10
	if bL == h4 {
		goto F
	}
	h5 = m.G26
	if bL != h5 {
		goto b4
	}
	if b == aC {
		goto a
	}
	goto F
b4:
	h6 = m.G27
	if bL != h6 {
		goto F
	}
	if b == aC {
		goto a
	}
	h7 = m.Env.PyUnicode_Equal(m, b, aC)
	a = m.M
	dG = base.B2i32(h7 != 0)
	goto bS
bQ:
	ic = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	bM = ic
	goto bR
b5:
	ip = m.Env.PyUnicode_Equal(m, b, aD)
	a = m.M
	aE = base.B2i32(ip != 0)
	goto r
q:
	dH = 1019
	G = m.Env.PyObject_RichCompare(m, b, aD, int32(2))
	a = m.M
	if G == 0 {
		h = dH
		i = b
		goto c
	}
	ik = m.G18
	if G == ik {
		goto as
	}
	il = m.G17
	if G == il {
		goto as
	}
	im = m.G5
	if G != im {
		goto b6
	}
as:
	in = m.G18
	bO = base.B2i32(G == in)
b7:
	dI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	if 0 <= bO {
		aE = bO
		goto r
	}
	h = dH
	i = b
	goto c
bT:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ih = m.G10
	if bN == ih {
		goto q
	}
	ii = m.G26
	if bN != ii {
		goto b8
	}
	if b != aD {
		goto q
	}
	aE = 1
	goto r
b8:
	ij = m.G27
	if bN != ij {
		goto q
	}
	if b != aD {
		goto b5
	}
	aE = 1
	goto r
b6:
	io = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	bO = io
	goto b7
bU:
	iw = m.Env.PyObject_GetAttr(m, bQ, dO)
	a = m.M
	t = iw
	goto bV
bW:
	dQ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= dQ {
		dR = dQ
		goto ab
	}
	h = 1029
	i = t
	goto c
bp:
	iH = m.Env.PyObject_GetAttr(m, bS, dW)
	a = m.M
	aj = iH
	goto bq
bs:
	iP = m.Env.PyObject_GetAttr(m, bU, d2)
	a = m.M
	ak = iP
	goto bt
aa:
	i2 = m.G1
	bY = 0
	ei = 1037
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[18])))
	ej = Fn8473(m, i3, i4)
	a = m.M
	if ej < bY {
		at = bY
		au = ei
		av = d
		goto j
	}
	if ej == 0 {
		goto au
	}
	i5 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[18])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	el = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if el == 0 {
		goto b9
	}
	i7 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, bZ, ek)
	a = m.M
	O = i7
ca:
	if O == 0 {
		at = bY
		au = ei
		av = d
		goto j
	}
	i9 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[10])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if en == 0 {
		goto cb
	}
	jb = m.T0[en].(func(*base.Module, int32, int32) int32)(m, b0, em)
	a = m.M
	W = jb
cc:
	if W != 0 {
		goto cd
	}
	aq = 1037
	ar = O
	as = d
	goto m
bu:
	iX = m.Env.PyObject_GetAttr(m, bW, d8)
	a = m.M
	N = iX
	goto bv
bw:
	i1 = m.Env.PyObject_GetAttr(m, bX, ea)
	a = m.M
	V = i1
	goto bx
by:
	ed = Fn8474(m, N, V)
	a = m.M
	if ed < 0 {
		x = ec
		u = N
		y = V
		z = d
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ee {
		goto av
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ef
	if ef != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	eg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eg {
		goto aw
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eh
	if eh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	if ed != 0 {
		g = n
		goto e
	}
	goto aa
au:
	jd = m.G1
	b1 = 0
	et = 1039
	je = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[19])))
	eu = Fn8473(m, je, jf)
	a = m.M
	if eu < b1 {
		j = et
		k = b1
		l = d
		goto b
	}
	if eu == 0 {
		goto ax
	}
	jg = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[19])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jh)+72))
	if ew == 0 {
		goto ce
	}
	ji = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, b2, ev)
	a = m.M
	X = ji
cf:
	if X == 0 {
		j = et
		k = b1
		l = d
		goto b
	}
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[20])))
	aG = Fn8272(m, jl)
	a = m.M
	if aG != 0 {
		goto cg
	}
	x = 1039
	u = X
	y = 0
	z = d
	goto f
b9:
	i8 = m.Env.PyObject_GetAttr(m, bZ, ek)
	a = m.M
	O = i8
	goto ca
cb:
	jc = m.Env.PyObject_GetAttr(m, b0, em)
	a = m.M
	W = jc
	goto cc
cd:
	eo = Fn8474(m, O, W)
	a = m.M
	if !(0 <= eo) {
		x = 1037
		u = W
		y = O
		z = d
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ep {
		goto ay
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eq
	if eq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	er = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < er {
		goto az
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = es
	if es != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
az:
	if eo != 0 {
		g = n
		goto e
	}
	goto au
ax:
	jt = m.G1
	bd = 0
	eF = 1041
	ju = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[21])))
	eG = Fn8473(m, ju, jv)
	a = m.M
	if eG < bd {
		J = eF
		goto g
	}
	if eG == 0 {
		goto aA
	}
	jw = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[21])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if eI == 0 {
		goto ch
	}
	jy = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, b5, eH)
	a = m.M
	al = jy
ci:
	if al == 0 {
		J = eF
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eJ {
		goto aB
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eK
	if eK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aB:
	jA = m.G5
	if al == jA {
		goto aA
	}
	H = 1042
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[3])))
	I = Fn8272(m, jC)
	a = m.M
	if I == 0 {
		J = H
		goto g
	}
	jD = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[0])))
	jE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eM == 0 {
		goto cj
	}
	jF = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, I, eL)
	a = m.M
	q = jF
ck:
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if q == 0 {
		goto cl
	}
	if 1073741823 < be {
		goto aC
	}
	eN = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eN
	if eN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[3])))
	P = Fn8272(m, jI)
	a = m.M
	if P != 0 {
		goto cm
	}
	Q = q
	R = H
	S = 0
	T = d
	U = bd
	goto h
ce:
	jj = m.Env.PyObject_GetAttr(m, b2, ev)
	a = m.M
	X = jj
	goto cf
cg:
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	ez = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ez {
		goto aE
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eA
	if eA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aE:
	if X == aG {
		goto ax
	}
	jm = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[19])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jn = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if eC == 0 {
		goto cn
	}
	jo = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, b3, eB)
	a = m.M
	bb = jo
co:
	if bb != 0 {
		goto cp
	}
	j = 1040
	k = 0
	l = d
	goto b
cn:
	jp = m.Env.PyObject_GetAttr(m, b3, eB)
	a = m.M
	bb = jp
	goto co
cp:
	bc = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bc == 0 {
		aq = 1040
		ar = bb
		as = d
		goto m
	}
	jq = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[19])))
	eD = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eD {
		eE = b4
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eD + 1
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[19])))
	eE = js
cq:
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = eE
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	Fn8320(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	af = e
	ag = bc
	goto i
g:
	fk = 0
	Q = fk
	R = J
	S = fk
	T = d
	U = bd
	goto h
cl:
	if 1073741823 < be {
		J = H
		goto g
	}
	fj = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fj
	if fj != 0 {
		J = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = H
	goto g
aA:
	jY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fc = Fn8448(m, jY, jZ)
	a = m.M
	if fc != 0 {
		goto cr
	}
	J = 1044
	goto g
ch:
	jz = m.Env.PyObject_GetAttr(m, b5, eH)
	a = m.M
	al = jz
	goto ci
cj:
	jG = m.Env.PyObject_GetAttr(m, I, eL)
	a = m.M
	q = jG
	goto ck
cm:
	jJ = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[22])))
	jK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if eP == 0 {
		goto cs
	}
	jL = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, P, eO)
	a = m.M
	v = jL
ct:
	if v == 0 {
		Q = q
		R = H
		S = P
		T = d
		U = bd
		goto h
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eQ {
		goto aF
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eR
	if eR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aF:
	jN = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[21])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jO = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if eT == 0 {
		goto cu
	}
	jP = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, b6, eS)
	a = m.M
	am = jP
cv:
	if am != 0 {
		goto cw
	}
	Q = q
	R = H
	S = 0
	T = d
	U = v
	goto h
cs:
	jM = m.Env.PyObject_GetAttr(m, P, eO)
	a = m.M
	v = jM
	goto ct
cu:
	jQ = m.Env.PyObject_GetAttr(m, b6, eS)
	a = m.M
	am = jQ
	goto cv
cw:
	jR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jS = m.G12
	if jR == jS {
		goto cx
	}
	bf = cv
	Y = v
	bg = -2147483647
	aJ = 0
G:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	aK = Fn8283(m, Y, bf, bg, 0)
	a = m.M
	Fn8254(m, aJ)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eY {
		goto aG
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eZ
	if eZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aG:
	e0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e0 {
		goto aH
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e1
	if e1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	if aK == 0 {
		at = q
		au = H
		av = d
		goto j
	}
	jT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jU = m.G12
	if jT == jU {
		goto cy
	}
	aN = 0
	bh = cv
	bi = -2147483647
	Z = q
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aK
	cb = Fn8283(m, Z, bh, bi, 0)
	a = m.M
	Fn8254(m, aN)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e6 {
		goto aI
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e7
	if e7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aI:
	e8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aJ:
	if cb == 0 {
		f8 = H
		f9 = d
		goto N
	}
	bj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bj != 0 {
		goto cz
	}
	x = 1042
	u = cb
	y = 0
	z = d
	goto f
cx:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eU {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eU + 1
cA:
	eV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eV {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV + 1
cB:
	b7 = 2
	b8 = e + 8
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		bf = b8
		Y = aH
		bg = b7
		aJ = aI
		goto G
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eX
	if eX != 0 {
		bf = b8
		Y = aH
		bg = b7
		aJ = aI
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	bf = b8
	Y = aH
	bg = b7
	aJ = aI
	goto G
cy:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e2 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = e2 + 1
cC:
	e3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e3 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e3 + 1
cD:
	b9 = 2
	ca = e + 8
	e4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e4 {
		aN = aM
		bh = ca
		bi = b9
		Z = aL
		goto H
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e5
	if e5 != 0 {
		aN = aM
		bh = ca
		bi = b9
		Z = aL
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aN = aM
	bh = ca
	bi = b9
	Z = aL
	goto H
cz:
	jV = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[21])))
	fa = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fa {
		fb = cc
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fa + 1
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[21])))
	fb = jX
cE:
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = cb
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = fb
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	Fn8320(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	af = e
	ag = bj
	goto i
cr:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fc
	Fn8254(m, j0)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j2 = m.G5
	if j1 == j2 {
		g = n
		goto e
	}
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[20])))
	aO = Fn8272(m, j4)
	a = m.M
	if aO == 0 {
		J = 1045
		goto g
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fd {
		goto aK
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fe
	if fe != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aK:
	if j5 == aO {
		g = n
		goto e
	}
	bk = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bk == 0 {
		J = 1046
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ff {
		fg = cd
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ff + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fg = j6
cF:
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = fg
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fh {
		fi = ce
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fh + 1
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fi = j7
cG:
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = fi
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	Fn8320(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	af = e
	ag = bk
	goto i
a0:
	kb = m.Env.PyObject_GetAttr(m, K, fn)
	a = m.M
	r = kb
	goto a1
a2:
	fp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fp {
		goto aL
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fq
	if fq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aL:
	fr = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[2])))
	cf = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[3])))
	kd = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, kc, cf, kd)
	a = m.M
	if aP == 0 {
		goto cH
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fs {
		L = aP
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fs + 1
	L = aP
aM:
	kh = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[22])))
	ki = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fw == 0 {
		goto cI
	}
	kj = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, L, fv)
	a = m.M
	w = kj
cJ:
	cg = 1013
	if w != 0 {
		goto cK
	}
	ch = 0
	aT = ch
	aU = cg
	aV = L
	aW = ch
	aX = r
	aY = ch
	goto v
cH:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto cL
	}
	ke = m.G22
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_GivenExceptionMatches(m, ft, kf)
	a = m.M
	if kg == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	fu = Fn8301(m, cf)
	a = m.M
	if fu == 0 {
		goto M
	}
	L = fu
	goto aM
cI:
	kk = m.Env.PyObject_GetAttr(m, L, fv)
	a = m.M
	w = kk
	goto cJ
cK:
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fx {
		goto aN
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fy
	if fy != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aN:
	kl = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[1])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	km = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(km)+72))
	if fA == 0 {
		goto cM
	}
	kn = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, ci, fz)
	a = m.M
	an = kn
cN:
	if an != 0 {
		goto cO
	}
	gc = w
	gd = cg
	ge = r
	gf = 0
	goto L
cM:
	ko = m.Env.PyObject_GetAttr(m, ci, fz)
	a = m.M
	an = ko
	goto cN
cO:
	kp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kq = m.G12
	if kp == kq {
		goto cP
	}
	ao = 0
	fF = e + 12
	aQ = w
	fG = -2147483647
cQ:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	fH = 0
	aR = Fn8283(m, aQ, fF, fG, fH)
	a = m.M
	if ao == fH {
		goto I
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fI {
		goto I
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fJ
	if fJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fK {
		goto aO
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fL
	if fL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aO:
	fM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fM {
		goto aP
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fN
	if fN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aP:
	if aR == 0 {
		cp = cg
		cq = r
		goto w
	}
	kr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ks = m.G12
	if kr == ks {
		goto cR
	}
	ap = 0
	fS = -2147483647
	fT = e + 12
	aS = r
cS:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	fU = 0
	cn = Fn8283(m, aS, fT, fS, fU)
	a = m.M
	if ap == fU {
		goto J
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fV {
		goto J
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fW
	if fW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
J:
	fX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fX {
		goto aQ
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fY
	if fY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fZ {
		goto aR
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = f0
	if f0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aR:
	if cn != 0 {
		goto cT
	}
	o = l0
	p = e
	s = 1013
	goto d
cP:
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fB {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fB + 1
cU:
	fC = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fC {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fC + 1
cV:
	fD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fD {
		goto aS
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fE
	if fE != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aS:
	ao = ck
	fF = e + 8
	aQ = cj
	fG = 2
	goto cQ
cR:
	cl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fO {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fO + 1
cW:
	fP = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < fP {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = fP + 1
cX:
	fQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fQ {
		goto aT
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fR
	if fR != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aT:
	ap = cm
	fS = 2
	fT = e + 8
	aS = cl
	goto cS
cT:
	bl = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bl == 0 {
		f1 = 0
		x = 1013
		u = cn
		y = f1
		z = f1
		goto f
	}
	kt = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[1])))
	f2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < f2 {
		f3 = co
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = f2 + 1
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[1])))
	f3 = kv
cY:
	*(*int32)(unsafe.Add(a, uint32(bl)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = f3
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bm == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < f4 {
		goto K
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = f5
	if f5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	af = e
	ag = bl
	goto i
}
func Fn11690(m *base.Module, l0 int32) int32 {
	a := m.M
	var n9, acl, b, v1, acm, oa, acn, g8, v2, v3, aco, acp, acq, v4, ob, v5 int32
	var oc, acr, v6, acs, v7, act, acu, b1, km, kn, v8, acv, od, acw, g9, v9 int32
	var acx, wa, acy, acz, acA, wb, ha, ez, acB, acC, oe, hb, wc, wd, of, og int32
	var we, wf, ko, b2, kp, acD, wg, aU, wh, wi, wj, wk, wl, wm, oh, wn int32
	var wo, wp, acE, acF, acG, acH, wq, wr, aB, ws, wt, wu, c, acI, wv, acJ int32
	var ww, acK, acL, bg, acM, wx, acN, wy, acO, acP, oi, as, wz, wA, acQ, wB int32
	var wC, acR, wD, acS, acT, wE, wF, oj, wG, wH, wI, acU, wJ, acV, wK, acW int32
	var acX, acY, acZ, wL, wM, wN, ac0, ok, ac1, hc, wO, wP, ac2, ac3, ac4, wQ int32
	var aC, ac5, wR, ac6, wS, ac7, ac8, b3, hd, wT, ac9, ol, ada, he, wU, wV int32
	var adb, adc, add, wW, eA, ade, adf, om, on, wX, wY, wZ, w0, hf, eB, w1 int32
	var w2, w3, adg, w4, w5, w6, w7, w8, w9, xa, xb, cQ, adh, adi, adj, adk int32
	var at, xc, adl, xd, kq, xe, xf, xg, adm, oo, adn, hg, xh, xi, ado, adp int32
	var adq, xj, op, adr, xk, ads, xl, adt, adu, oq, hh, kr, xm, adv, or, adw int32
	var hi, xn, xo, adx, ady, adz, xp, cR, adA, xq, hj, os, xr, xs, xt, xu int32
	var adB, xv, adC, xw, adD, adE, bh, ot, ou, adF, xx, adG, xy, adH, adI, ov int32
	var xz, xA, adJ, eC, adK, adL, adM, au, xB, adN, ks, xC, xD, xE, adO, kt int32
	var adP, ku, adQ, adR, eD, ow, ox, adS, xF, adT, xG, adU, adV, b4, oy, xH int32
	var xI, xJ, adW, xK, adX, xL, adY, adZ, xM, xN, xO, xP, ad0, ad1, bi, oz int32
	var oA, ad2, xQ, ad3, xR, ad4, ad5, oB, eE, xS, xT, ad6, eF, ad7, ad8, ad9 int32
	var av, xU, aea, xV, kv, xW, xX, hk, aeb, aec, xY, oC, aed, xZ, aee, x0 int32
	var aef, aeg, bj, aeh, x1, aei, x2, aej, aek, cS, eG, x3, x4, ael, cT, oD int32
	var x5, x6, x7, x8, aem, x9, aen, ya, aeo, aep, yb, yc, yd, ye, yf, aeq int32
	var aer, cU, aes, yg, aet, yh, aeu, aev, yi, yj, yk, yl, ym, aew, oE, aex int32
	var kw, yn, yo, aey, aez, aeA, yp, yq, yr, aeB, ys, aeC, yt, aeD, aeE, eH int32
	var oF, oG, aeF, aeG, oH, hl, yu, yv, oI, oJ, yw, yx, kx, b5, ky, aeH int32
	var yy, aV, yz, yA, yB, yC, oK, yD, yE, oL, aeI, aeJ, aeK, aeL, yF, yG int32
	var hm, yH, yI, yJ, kz, kA, aeM, aeN, bk, aeO, yK, aeP, yL, aeQ, aeR, eI int32
	var hn, aeS, aeT, oM, oN, yM, yN, yO, yP, ho, yQ, yR, aeU, yS, cV, aeV int32
	var yT, yU, yV, yW, aeW, yX, aeX, yY, aeY, aeZ, yZ, y0, y1, y2, kB, oO int32
	var oP, oQ, hp, eJ, eK, eL, oR, ae0, y3, ae1, y4, ae2, ae3, y5, y6, oS int32
	var y7, y8, y9, ae4, za, ae5, zb, ae6, ae7, ae8, ae9, zc, zd, afa, ze, afb int32
	var zf, afc, afd, b6, kC, zg, afe, oT, aff, hq, zh, zi, afg, afh, afi, zj int32
	var eM, zk, zl, zm, zn, afj, zo, afk, zp, afl, afm, eN, zq, afn, afo, zr int32
	var afp, zs, afq, zt, afr, afs, cW, zu, zv, aft, oU, afu, hr, zw, zx, afv int32
	var afw, afx, zy, afy, zz, afz, zA, afA, afB, b7, eO, zB, afC, oV, afD, hs int32
	var zC, zD, afE, afF, afG, zE, eP, zF, zG, zH, zI, afH, zJ, afI, zK, afJ int32
	var afK, b8, zL, afL, oW, afM, ht, zM, zN, afN, afO, afP, zO, bl, afQ, zP int32
	var afR, zQ, afS, afT, eQ, hu, zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0 int32
	var afU, oX, afV, hv, z1, z2, afW, afX, afY, z3, aW, afZ, z4, af0, z5, af1 int32
	var af2, oY, z6, af3, af4, oZ, o0, z7, z8, z9, Aa, eR, Ab, hw, Ac, af5 int32
	var Ad, aX, Ae, Af, o1, Ag, Ah, kD, Ai, Aj, af6, af7, af8, af9, Ak, Al int32
	var Am, An, Ao, Ap, Aq, Ar, aga, agb, As, o2, agc, At, agd, Au, age, agf int32
	var eS, o3, agg, agh, o4, hx, Av, Aw, o5, o6, Ax, Ay, kE, hy, kF, agi int32
	var aY, Az, AA, o7, AB, AC, am, agj, agk, agl, agm, AD, AE, AF, AG, AH int32
	var AI, AJ, AK, kG, o8, agn, ago, bm, agp, AL, agq, AM, agr, ags, eT, hz int32
	var agt, agu, o9, pa, AN, AO, AP, AQ, hA, AR, AS, agv, AT, aZ, agw, AU int32
	var AV, AW, AX, kH, agx, agy, agz, agA, AY, AZ, A0, A1, A2, agB, A3, agC int32
	var A4, agD, agE, agF, agG, A5, pb, agH, A6, agI, A7, agJ, agK, cX, agL, agM int32
	var hB, A8, A9, Ba, Bb, Bc, agN, agO, cY, agP, Bd, agQ, Be, agR, agS, Bf int32
	var Bg, eU, Bh, Bi, pc, hC, agT, agU, bn, agV, Bj, agW, Bk, agX, agY, pd int32
	var eV, agZ, ag0, pe, pf, Bl, Bm, Bn, Bo, hD, Bp, pg, Bq, ag1, eW, ph int32
	var Br, Bs, Bt, Bu, Bv, pi, cZ, eX, Bw, Bx, ag2, By, ag3, Bz, ag4, ag5 int32
	var BA, BB, hE, BC, BD, BE, BF, pj, ag6, ag7, kI, BG, BH, BI, BJ, BK int32
	var ag8, ag9, BL, pk, aha, BM, ahb, BN, ahc, ahd, eY, pl, ahe, ahf, pm, hF int32
	var BO, BP, pn, po, BQ, BR, kJ, hG, kK, ahg, d, BS, BT, pp, BU, BV int32
	var hH, b9, kL, ahh, ahi, hI, BW, BX, pq, ahj, ahk, ca, ahl, ahm, pr, ps int32
	var BY, BZ, B0, B1, B2, B3, hJ, ahn, kM, a0, aho, B4, B5, ahp, ahq, ahr int32
	var ahs, B6, hK, B7, B8, B9, aht, ahu, Ca, hL, ahv, Cb, ahw, Cc, ahx, ahy int32
	var eZ, pt, ahz, ahA, pu, hM, Cd, Ce, pv, pw, Cf, Cg, hN, kN, kO, ahB int32
	var e0, Ch, Ci, px, Cj, Ck, Cl, Cm, Cn, hO, Co, Cp, ahC, Cq, Cr, ahD int32
	var Cs, ahE, ahF, Ct, py, Cu, Cv, Cw, Cx, Cy, ahG, ahH, ahI, kP, Cz, CA int32
	var CB, CC, ahJ, CD, ahK, CE, ahL, ahM, c0, kQ, CF, CG, kR, ahN, ahO, ahP int32
	var cb, ahQ, ahR, pz, pA, CH, CI, CJ, CK, hP, CL, pB, CM, ahS, CN, CO int32
	var c1, ahT, ahU, ahV, ahW, CP, ahX, kS, CQ, CR, CS, pC, pD, ahY, ahZ, ah0 int32
	var ah1, pE, kT, e1, pF, CT, CU, ah2, ah3, ah4, e2, CV, CW, CX, ah5, CY int32
	var ah6, CZ, ah7, ah8, c2, pG, ah9, aia, C0, C1, pH, aib, C2, aic, C3, aid int32
	var aie, kU, aif, C4, pI, C5, C6, C7, aig, C8, aih, C9, aii, aij, aik, ail int32
	var Da, Db, Dc, Dd, De, aim, ain, e3, Df, Dg, Dh, Di, Dj, Dk, Dl, Dm int32
	var pJ, aio, aip, cc, aiq, air, pK, pL, Dn, Do, Dp, Dq, hQ, Dr, pM, Ds int32
	var ais, Dt, Du, c3, ait, aiu, aiv, aiw, Dv, aix, kV, Dw, Dx, Dy, aw, n int32
	var kW, Dz, aiy, aiz, bo, aiA, DA, aiB, DB, aiC, aiD, e4, e5, aiE, aiF, pN int32
	var pO, DC, DD, DE, DF, hR, pP, DG, DH, aiG, DI, DJ, DK, DL, kX, e6 int32
	var DM, aiH, aiI, DN, DO, kY, aiJ, DP, e7, DQ, aiK, aiL, e8, DR, hS, DS int32
	var DT, aiM, aiN, bp, aiO, DU, aiP, DV, aiQ, aiR, pQ, aiS, aiT, pR, pS, DW int32
	var DX, DY, DZ, pT, D0, D1, hT, aiU, e, pU, D2, D3, kZ, D4, D5, aiV int32
	var aiW, aiX, aiY, D6, D7, D8, aiZ, ai0, e9, D9, k0, Ea, Eb, ai1, Ec, ai2 int32
	var Ed, ai3, ai4, c4, Ee, ai5, ai6, ai7, f, k1, Ef, Eg, ai8, ai9, aja, ajb int32
	var Eh, Ei, ajc, ajd, fa, Ej, Ek, El, aje, Em, ajf, En, ajg, ajh, c5, Eo int32
	var aji, ajj, ajk, l, Ep, Eq, ajl, ajm, ajn, ajo, Er, Es, ajp, ajq, pV, pW int32
	var Et, Eu, pX, Ev, Ew, cd, ajr, Ex, ajs, Ey, ajt, aju, k2, pY, Ez, ajv int32
	var ajw, ajx, g, pZ, EA, EB, ajy, ajz, ajA, ajB, EC, ED, EE, ajC, ajD, fb int32
	var EF, hU, EG, EH, ajE, ajF, EI, hV, ajG, EJ, ajH, EK, ajI, ajJ, fc, p0 int32
	var ajK, ajL, p1, hW, EL, EM, p2, p3, EN, EO, hX, k3, k4, ajM, fd, EP int32
	var EQ, p4, ER, ES, p5, p6, ET, hY, EU, EV, ajN, EW, EX, ajO, EY, ajP int32
	var ajQ, EZ, p7, E0, E1, p8, ajR, ajS, k5, E2, ajT, E3, ajU, E4, ajV, ajW int32
	var E5, p9, E6, E7, E8, ajX, ajY, qa, E9, Fa, qb, Fb, Fc, ce, ajZ, aj0 int32
	var bq, aj1, Fd, aj2, Fe, aj3, aj4, fe, aj5, aj6, qc, qd, Ff, Fg, Fh, Fi int32
	var Fj, qe, Fk, hZ, aj7, Fl, Fm, Fn, Fo, Fp, Fq, qf, c6, qg, Fr, Fs int32
	var Ft, aj8, Fu, aj9, Fv, aka, akb, Fw, Fx, Fy, Fz, FA, FB, akc, akd, c7 int32
	var FC, ake, FD, akf, FE, akg, akh, FF, FG, qh, FH, FI, aki, akj, akk, h0 int32
	var FJ, FK, FL, cf, akl, akm, br, akn, FM, ako, FN, akp, akq, qi, qj, akr int32
	var aks, qk, ql, FO, FP, FQ, FR, h1, FS, qm, FT, akt, ff, qn, FU, FV int32
	var FW, FX, FY, qo, cg, c8, FZ, F0, aku, F1, akv, F2, akw, akx, c9, k6 int32
	var F3, aky, akz, F4, k7, F5, F6, akA, akB, akC, akD, da, F7, akE, akF, db int32
	var akG, F8, F9, qp, Ga, Gb, Gc, Gd, Ge, akH, Gf, akI, Gg, akJ, akK, Gh int32
	var Gi, Gj, Gk, akL, akM, Gl, qq, qr, akN, Gm, akO, Gn, akP, akQ, fg, qs int32
	var akR, akS, qt, h2, Go, Gp, qu, qv, Gq, Gr, k8, h3, k9, akT, fh, Gs int32
	var Gt, qw, Gu, Gv, Gw, Gx, Gy, Gz, GA, akU, GB, GC, akV, GD, akW, akX int32
	var GE, GF, qx, GG, GH, GI, akY, akZ, la, GJ, ak0, GK, ak1, GL, ak2, ak3 int32
	var GM, qy, GN, GO, GP, ak4, ak5, qz, GQ, GR, qA, GS, GT, a1, GU, ak6 int32
	var ak7, GV, GW, qB, ak8, GX, ak9, GY, ala, alb, fi, qC, alc, ald, qD, h4 int32
	var GZ, G2, qE, qF, G3, G4, lb, h5, lc, ale, fj, G6, G7, qG, G8, G9 int32
	var qH, qI, Ha, fk, Hb, Hc, alf, Hd, alg, He, alh, ali, dc, ld, alj, alk int32
	var fl, qJ, Hf, Hg, all, alm, aln, dd, Hh, alo, alp, alq, qK, Hi, Hj, Hk int32
	var Hl, Hm, Hn, qL, Ho, Hp, Hq, h6, alr, Hr, als, Hs, alt, alu, Ht, Hu int32
	var qM, Hv, Hw, le, h7, alv, alw, bs, alx, Hx, aly, Hy, alz, alA, qN, h8 int32
	var alB, alC, qO, qP, Hz, HA, HB, HC, h9, HD, qQ, HE, alD, alE, qR, HF int32
	var HG, HH, HI, HJ, HK, qS, de, qT, HL, HM, HN, alF, HO, alG, HP, alH int32
	var alI, HQ, ia, HR, HS, HT, alJ, alK, df, alL, HU, alM, HV, alN, alO, HW int32
	var ib, qU, HX, HY, HZ, alP, alQ, fm, H0, lf, H1, H2, H3, alR, alS, bt int32
	var alT, H4, alU, H5, alV, alW, fn, alX, alY, qV, qW, H6, H7, H8, H9, Ia int32
	var qX, Ib, ic, alZ, Ic, Id, Ie, If, Ig, Ih, qY, dg, qZ, Ii, Ij, Ik int32
	var al0, Il, al1, Im, al2, al3, lg, In, al4, al5, fo, q0, Io, Ip, al6, al7 int32
	var al8, id, Iq, al9, Ir, ama, amb, dh, amc, Is, It, Iu, Iv, q1, Iw, Ix int32
	var q2, Iy, Iz, lh, amd, IA, ame, IB, amf, amg, IC, ID, li, IE, IF, amh int32
	var IG, ami, IH, amj, amk, aml, amm, II, q3, IJ, amn, amo, di, amp, IK, amq int32
	var IL, amr, ams, IM, ie, q4, IN, IO, IP, amt, amu, fp, IQ, lj, IR, IS int32
	var IT, amv, amw, IU, bu, amx, IV, amy, IW, amz, amA, fq, q5, amB, amC, q6 int32
	var ig, IX, IY, q7, q8, IZ, I0, lk, ih, ll, amD, fr, I1, I2, q9, I3 int32
	var I4, ra, rb, I5, dj, I6, I7, amE, I8, amF, I9, amG, amH, dk, ii, amI int32
	var amJ, fs, ij, Ja, Jb, amK, amL, amM, amN, dl, Jc, amO, amP, dm, amQ, rc int32
	var Jd, Je, Jf, Jg, Jh, Ji, amR, Jj, amS, Jk, amT, amU, Jl, ik, Jm, Jn int32
	var rd, il, amV, amW, bv, amX, Jo, amY, Jp, amZ, am0, re, rf, am1, am2, rg int32
	var rh, Jq, Jr, Js, Jt, im, ri, Ju, Jv, am3, ft, rj, Jw, Jx, Jy, Jz int32
	var JA, JB, dn, in, JC, JD, am4, JE, am5, JF, am6, am7, JG, rk, JH, JI int32
	var JJ, am8, am9, do, ana, JK, anb, JL, anc, and, JM, rl, rm, JN, JO, JP int32
	var lm, ane, anf, fu, rn, JQ, JR, ln, JS, JT, ang, anh, fv, lo, JU, lp int32
	var JV, JW, JX, JY, dp, JZ, ani, anj, fw, J0, lq, J1, J2, ank, anl, J3 int32
	var ro, io, anm, J4, ann, J5, ano, anp, fx, rp, anq, anr, rq, ip, J6, J7 int32
	var rr, rs, J8, J9, iq, lr, ls, ans, fy, Ka, Kb, rt, Kc, Kd, ru, rv int32
	var Ke, rw, Kf, Kg, ant, Kh, Ki, anu, Kj, anv, anw, Kk, rx, Kl, Km, ry int32
	var anx, anz, lt, Kn, anA, Ko, anB, Kp, anC, anD, Kq, rz, Kr, Ks, Kt, anE int32
	var Ku, anF, Kv, anG, anH, dq, Kw, ir, rA, anI, Kx, anJ, Ky, anK, anL, ax int32
	var rB, anM, Kz, anN, anO, anP, anQ, anR, anS, anT, anU, anV, anW, anX, lu, lv int32
	var KA, KB, KC, KD, KE, rC, rD, KF, lw, a2, anY, anZ, an0, an1, KG, an2 int32
	var KH, an3, an4, bw, an5, KI, an6, KJ, an7, an8, rE, lx, KK, KL, an9, fz int32
	var aoa, aob, aoc, KM, aod, ly, KN, KO, KP, aoe, aof, lz, KQ, aog, KR, aoh int32
	var KS, aoi, aoj, KT, rF, KU, KV, is, KW, KX, dr, aok, rG, KY, aol, aom int32
	var lA, aon, aoo, KZ, aop, K0, aoq, K1, aor, aos, fA, rH, aot, aou, rI, it int32
	var K2, K3, rJ, rK, K4, K5, lB, iu, lC, aov, a3, K6, K7, rL, K8, K9 int32
	var lD, La, aow, aox, Lb, Lc, Ld, Le, rM, aoy, Lf, aoz, rN, lE, lF, Lg int32
	var lG, iv, Lh, ds, rO, v, rP, lH, rQ, lI, rR, iw, aoA, aoB, Li, aoC int32
	var rS, Lj, rT, Lk, Ll, rU, rV, Lm, Ln, aoD, aoE, aoF, rW, Lo, Lp, Lq int32
	var Lr, aoG, Ls, Lt, aoH, Lu, aoI, aoJ, Lv, Lw, rX, Lx, Ly, Lz, aoK, LA int32
	var aoL, LB, aoM, aoN, LC, LD, LE, LF, LG, ch, LH, ix, aoO, aoP, fB, LI int32
	var LJ, LK, lJ, LL, LM, LN, aoQ, LO, aoR, LP, aoS, aoT, an, lK, rY, aoU int32
	var LQ, LR, aoV, aoW, aoX, aoY, aoZ, ao0, ao1, ao2, ao3, ao4, ao5, lL, rZ, ao6 int32
	var lM, r0, LS, a4, r1, ao7, LT, ao8, ao9, apa, apb, apc, apd, ape, apf, apg int32
	var aph, api, lN, lO, bx, apj, apk, LU, apl, apm, LV, LW, LX, LY, LZ, iy int32
	var r2, L0, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, apn, apo, r3, Mi, Mj, lP int32
	var app, apq, lQ, r4, apr, Mk, aps, apt, apu, apv, apw, apx, apy, apz, apA, apB int32
	var apC, by, r5, fC, Ml, apD, apE, apF, Mm, iz, r6, Mn, Mo, lR, apG, apH int32
	var Mp, Mq, Mr, apI, r7, fD, r8, Ms, Mt, Mu, Mv, Mw, r9, lS, Mx, My int32
	var Mz, MA, fE, sa, fF, MB, MC, MD, ME, MF, MG, MH, MI, sb, sc, sd int32
	var se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, MJ, MK int32
	var ML, MM, MN, MO, MP, MQ, MR, MS, MT, MU, MV, apJ, apK, iA, ss, MW int32
	var MX, MY, apL, apM, apN, MZ, M0, M1, M2, st, apO, ci, apP, apQ, M3, apR int32
	var M4, apS, M5, apT, apU, M6, iB, su, M7, M8, iC, M9, Na, Nb, Nc, Nd int32
	var lT, lU, iD, Ne, Nf, Ng, Nh, Ni, sv, sw, cj, ck, lV, fG, fH, fI int32
	var sx, sy, Nj, bz, bA, bB, Nk, dt, du, lW, w, x, lX, lY, lZ, l1 int32
	var l2, l3, l4, Nl, fJ, fK, fL, fM, fN, fO, fP, fQ, Nm, Nn, apV, No int32
	var apW, Np, apX, apY, R, Nq, bC, ah, apZ, sz, Nr, ap0, ap1, l5, Ns, ap2 int32
	var ap3, sA, iE, Nt, Nu, sB, sC, Nv, Nw, iF, l6, l7, Nx, ap4, a5, sD int32
	var Ny, Nz, l8, NA, ap5, ap6, NB, NC, ND, NE, sE, ap7, NF, ap8, sF, l9 int32
	var ma, NG, mb, iG, NH, bD, dv, h, dw, fR, dx, fS, dy, iH, ap9, aqa int32
	var NI, aqb, sG, NJ, sH, NK, NL, sI, sJ, NM, NN, aqc, aqd, aqe, mc, sK int32
	var NO, NP, NQ, NR, aqf, aqg, aqh, NS, md, aqi, NT, NU, NV, NW, NX, NY int32
	var me, a6, NZ, sL, aqj, aqk, bE, sM, N0, N1, sN, aql, N2, aqm, aqn, aqo int32
	var aqp, aqq, aqr, aqs, aqt, aqu, aqv, aqw, mf, sO, N3, N4, N5, N6, N7, dz int32
	var aqx, aqy, cl, mg, N8, N9, aqz, aqA, cm, aqB, aqC, sP, sQ, Oa, Ob, Oc int32
	var Od, Oe, Of, fT, mh, aqD, aqE, dA, Og, fU, Oh, Oi, Oj, Ok, Ol, Om int32
	var On, aqF, Oo, Op, Oq, Or, sR, sS, aqG, aqH, bF, aqI, Os, aqJ, Ot, aqK int32
	var aqL, sT, iI, aqM, aqN, sU, sV, Ou, Ov, Ow, Ox, iJ, Oy, sW, Oz, aqO int32
	var fV, sX, OA, OB, OC, OD, OE, sY, dB, fW, OF, OG, aqP, OH, aqQ, OI int32
	var aqR, aqS, OJ, fX, OK, OL, OM, aqT, aqU, dC, aqV, ON, aqW, OO, aqX, aqY int32
	var OP, fY, OQ, OR, OS, fZ, OT, OU, OV, OW, OX, OY, OZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, O0, ga, O1, aqZ, O2, aq0, O3, aq1, aq2 int32
	var G, O4, O5, iK, gb, aq3, sZ, O6, aq4, aq5, iL, O7, aq6, aq7, s0, iM int32
	var O8, O9, s1, Pa, Pb, dD, mi, mj, gc, aq8, aD, aq9, Pc, Pd, mk, Pe int32
	var Pf, Pg, Ph, Pi, Pj, Pk, ara, arb, Pl, Pm, Pn, ml, mm, arc, Po, mn int32
	var ard, s2, mo, mp, mq, Pp, S, mr, iN, Pq, gd, dE, j, dF, ge, dG int32
	var bG, dH, are, arf, Pr, arg, s3, Ps, s4, Pt, Pu, s5, s6, Pv, Pw, arh int32
	var ari, arj, ms, Px, Py, Pz, PA, ark, arl, arm, mt, PB, PC, s7, PD, PE int32
	var PF, PG, PH, PI, mu, bH, PJ, s8, arn, aro, dI, mv, PK, PL, s9, arp int32
	var PM, arq, arr, ars, art, aru, arv, arw, arx, ary, arz, arA, mw, dJ, arB, arC int32
	var PN, PO, PP, arD, arE, cn, arF, arG, ta, tb, PQ, PR, PS, PT, gf, PU int32
	var PV, mx, arH, arI, dK, PW, gg, PX, PY, PZ, P0, P1, P2, P3, P4, arJ int32
	var arK, arL, tc, P5, P6, P7, P8, arM, arN, P9, td, iO, arO, Qa, arP, Qb int32
	var arQ, arR, gh, te, arS, arT, tf, iP, Qc, Qd, tg, th, Qe, Qf, my, iQ int32
	var mz, arU, gi, Qg, Qh, ti, Qi, Qj, tj, tk, Qk, gj, Ql, Qm, arV, Qn int32
	var Qo, arW, Qp, arX, arY, Qq, tl, Qr, Qs, tm, arZ, ar0, mA, Qt, ar1, Qu int32
	var ar2, Qv, ar3, ar4, Qw, tn, Qx, Qy, mB, mC, dL, to, tp, tq, tr, ts int32
	var tt, tu, tv, mD, Qz, QA, tw, QB, QC, QD, QE, QF, QG, QH, QI, iR int32
	var iS, iT, tx, QJ, ar5, QK, ar6, QL, ar7, ar8, H, QM, a7, T, QN, QO int32
	var QP, QQ, gk, ar9, ty, QR, asa, asb, iU, QS, asc, asd, iV, iW, QT, QU int32
	var tz, QV, QW, dM, iX, mE, mF, QX, ase, QY, QZ, mG, gl, Q0, asf, asg int32
	var Q1, Q2, mH, ash, Q3, mI, ai, Q4, tA, tB, Q5, Q6, Q7, gm, dN, i int32
	var dO, gn, dP, bI, dQ, asi, asj, Q8, ask, tC, Q9, tD, Ra, Rb, tE, mJ int32
	var tF, Rc, asl, asm, asn, tG, Rd, Re, Rf, Rg, aso, asp, mK, Rh, Ri, Rj int32
	var Rk, tH, Rl, Rm, Rn, Ro, mL, a8, Rp, asq, asr, Rq, Rr, mM, Rs, Rt int32
	var dR, tI, ass, Ru, ast, asu, asv, asw, asx, asy, asz, asA, asB, asC, asD, iY int32
	var Rv, asE, asF, co, tJ, Rw, Rx, Ry, asG, asH, cp, asI, asJ, tK, tL, Rz int32
	var RA, RB, RC, gp, RD, mN, RE, asK, asL, dS, RF, asM, RG, RH, RI, RJ int32
	var RK, RL, RM, RN, RO, asN, mO, RP, RQ, tM, RR, RS, RT, asO, asP, bJ int32
	var asQ, RU, asR, RV, asS, asT, gq, asU, asV, tN, tO, RW, RX, RY, RZ, R0 int32
	var R1, iZ, asW, R2, gr, asX, R3, R4, R5, R6, R7, R8, dT, gs, R9, Sa int32
	var asY, Sb, asZ, Sc, as0, as1, Sd, Se, Sf, Sg, Sh, Si, as2, as3, dU, as4 int32
	var Sj, as5, Sk, as6, as7, Sl, Sm, Sn, So, Sp, Sq, k, Sr, as8, Ss, as9 int32
	var St, ata, atb, dV, i0, i1, atc, Su, atd, Sv, ate, atf, mP, atg, ath, i2 int32
	var tP, Sw, Sx, Sy, ati, atj, atk, Sz, SA, SB, SC, atl, cq, atm, atn, SD int32
	var ato, SE, atp, SF, atq, atr, SG, mQ, SH, SI, SJ, SK, SL, SM, mR, gt int32
	var gu, SN, SO, SP, SQ, gv, SR, SS, ST, SU, SV, SW, SX, SY, SZ, mS int32
	var S0, S1, S2, S3, S4, S5, S6, S7, S8, S9, tQ, tR, tS, tT, tU, tV int32
	var tW, mT, Ta, Tb, Tc, Td, Te, Tf, Tg, Th, Ti, Tj, i3, i4, i5, i6 int32
	var i7, i8, i9, ja, jb, jc, jd, Tk, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, Tl, Tm, Tn, To, tX, Tp, Tq, Tr, Ts, Tt, Tu int32
	var Tv, Tw, mU, mV, tY, Tx, Ty, Tz, TA, TB, TC, tZ, TD, TE, ats, att int32
	var dW, atu, TF, atv, TG, atw, atx, TH, dX, TI, TJ, TK, aty, atz, dY, atA int32
	var TL, atB, TM, atC, atD, TN, dZ, TO, TP, TQ, bK, atE, TR, je, TS, atF int32
	var atG, TT, mW, TU, d0, atH, TV, atI, TW, atJ, atK, TX, d1, TY, TZ, T1 int32
	var atL, atM, d2, atN, T2, atO, T3, atP, atQ, T4, d3, T5, T6, T7, mX, T8 int32
	var atR, T9, atS, Ua, atT, atU, ay, t0, atV, Ub, atW, atX, atY, atZ, at0, at1 int32
	var at2, at3, at4, at5, at6, mY, jf, mZ, at7, at8, at9, Uc, aua, aub, az, Ud int32
	var auc, Ue, aud, Uf, aue, auf, Ug, Uh, Ui, Uj, aug, auh, d4, aui, Uk, auj int32
	var Ul, auk, aul, Um, jg, Un, Uo, Up, Uq, d5, bL, aum, Ur, aun, Us, auo int32
	var aup, Ut, Uu, Uv, Uw, Ux, auq, Uy, aur, Uz, aus, aut, UA, UB, UC, m0 int32
	var t1, aE, d6, auu, t2, UD, auv, auw, t3, UE, aux, auy, UF, UG, UH, t4 int32
	var auz, UI, t5, m1, UJ, d7, t6, m2, t7, z, t8, m3, t9, jh, auA, auB int32
	var UK, auC, ua, UL, ub, UM, UN, uc, ud, UO, UP, auD, auE, auF, ji, ue int32
	var UQ, UR, US, UT, auG, UU, auH, UV, auI, auJ, UW, UX, m4, UY, UZ, U0 int32
	var gw, U1, uf, auK, auL, jj, jk, U2, U3, U4, auM, U5, auN, U6, auO, auP int32
	var ao, ug, auQ, U7, U8, auR, auS, auT, auU, auV, auW, auX, auY, auZ, au0, au1 int32
	var m5, jl, au2, uh, m6, U9, aG, ui, au3, Va, au4, au5, au6, au7, au8, au9 int32
	var ava, avb, avc, avd, ave, m7, m8, bM, avf, avg, Vb, avh, avi, Vc, Vd, Ve int32
	var Vf, Vg, jm, m9, Vh, Vi, Vj, Vk, Vl, Vm, Vn, Vo, Vp, Vq, avj, avk int32
	var avl, Vr, uj, avm, Vs, Vt, avn, gx, jn, Vu, Vv, Vw, Vx, Vy, Vz, VA int32
	var VB, VC, VD, VE, VF, gy, uk, ul, um, un, uo, up, uq, ur, us, jo int32
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, VG, VH, jC int32
	var VI, VJ, avo, avp, jD, ut, VK, VL, VM, avq, avr, avs, uu, uv, VN, VO int32
	var VP, VQ, uw, ux, cr, gz, avt, avu, VR, avv, VS, avw, avx, VT, VU, VV int32
	var jE, VW, VX, na, VY, VZ, V0, V1, cs, ct, cu, V2, gA, V3, V4, V5 int32
	var V6, V7, V8, V9, Wa, d8, Wb, Wc, Wd, We, Wf, Wg, Wh, Wi, Wj, Wk int32
	var uy, nb, nc, Wl, Wm, Wn, Wo, uz, Wp, Wq, Wr, Ws, Wt, Wu, Wv, Ww int32
	var Wx, Wy, Wz, WA, WB, WC, WD, WE, WF, WG, WH, WI, WJ, WK, WL, WM int32
	var WN, WO, WP, WQ, WR, WS, WT, WU, WV, WW, WX, WY, WZ, W0, W1, W2 int32
	var W3, W4, W5, W6, W7, W8, aA, W9, uA, uB, Xa, Xb, Xc, Xd, cv, cw int32
	var avy, avz, Xe, avA, uC, Xf, uD, Xg, uE, Xh, nd, uF, Xi, avB, avC, avD int32
	var uG, Xj, Xk, bN, avE, avF, cx, Xl, avG, Xm, avH, Xn, avI, avJ, Xo, Xp int32
	var Xq, Xr, avK, Xs, avL, Xt, avM, avN, cy, Xu, avO, Xv, avP, Xw, avQ, avR int32
	var Xx, cz, Xy, Xz, XA, uH, avS, avT, ne, XB, XC, XD, bO, gB, XE, XF int32
	var uI, uJ, XG, XH, avU, avV, a9, XI, XJ, avW, XK, avX, XL, avY, avZ, ap int32
	var uK, jF, uL, av0, XM, XN, av1, av2, av3, av4, av5, av6, av7, av8, av9, awa int32
	var awb, nf, jG, awc, uM, ng, XO, aF, awd, awe, gC, nh, XP, XQ, XR, d9 int32
	var uN, awf, XS, awg, awh, awi, awj, awk, awl, awm, awn, awo, awp, awq, awr, jH int32
	var uO, cA, uP, XT, XU, uQ, aws, awt, XV, awu, awv, XW, XX, XY, XZ, X0 int32
	var X1, X2, X3, X4, X5, aww, awx, awy, awz, X6, uR, awA, uS, X7, X8, uT int32
	var uU, awB, X9, Ya, awC, Yb, awD, Yc, awE, awF, Yd, Ye, Yf, Yg, awG, Yh int32
	var awH, Yi, awI, awJ, gD, Yj, Yk, awK, Yl, uV, awL, awM, ni, Ym, Yn, Yo int32
	var Yp, Yq, Yr, Ys, Yt, Yu, Yv, Yw, Yx, Yy, Yz, YA, YB, YC, YD, YE int32
	var YF, nj, YG, YH, nk, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, u8, u9, va, vb, vc, YI, nl, nm, gE, YJ, YK, YL, YM, YN, YO int32
	var YP, YQ, YR, vd, YS, YT, YU, YV, YW, YX, YY, YZ, Y0, aH, ve, vf int32
	var awN, awO, cB, awP, awQ, vg, vh, Y1, Y2, Y3, Y4, jI, vi, Y5, Y6, awR int32
	var Y7, Y8, jJ, ea, awS, awT, awU, awV, Y9, Za, awW, nn, Zb, Zc, Zd, Ze int32
	var awX, awY, gF, Zf, Zg, awZ, aw0, aw1, Zh, aw2, Zi, aw3, aw4, vj, aw5, aw6 int32
	var jK, no, Zj, Zk, Zl, Zm, aw7, Zn, aw8, Zo, aw9, axa, axb, axc, Zp, Zq int32
	var Zr, Zs, Zt, axd, Zu, axe, Zv, axf, axg, axh, axi, Zw, Zx, Zy, np, axj int32
	var axk, cC, axl, axm, vk, jL, Zz, ZA, vl, ZB, ZC, eb, nq, nr, axn, ZD int32
	var ba, axo, ZE, ZF, axp, axq, axr, axs, ZG, ec, ZH, ZI, ZJ, axt, ZK, ZL int32
	var ZM, ZN, ZO, ZP, ZQ, ZR, ZS, ZT, ZU, ZV, ZW, ZX, ZY, vm, vn, vo int32
	var vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, ns, nt, nu int32
	var nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, ZZ, Z0, Z1 int32
	var Z2, Z3, Z4, jM, Z5, gG, gH, ed, vC, ee, vD, vE, vF, vG, vH, vI int32
	var vJ, vK, Z6, vL, vM, gI, jN, Z7, Z8, Z9, aaa, gJ, aab, aI, aac, aj int32
	var ak, al, aad, aae, aaf, aag, jO, jP, jQ, jR, jS, gK, gL, gM, gN, gO int32
	var gP, I, J, K, L, N, O, P, Q, jT, jU, jV, jW, jX, jY, jZ int32
	var j0, j1, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, ef, eg, aah, aai int32
	var aaj, aak, aal, aam, aan, aao, aap, vN, nI, nJ, nK, nL, nM, nN, nO, nP int32
	var aaq, vO, vP, bb, vQ, vR, vS, aar, aas, aat, aau, aav, vT, aaw, aax, aay int32
	var aaz, aaA, aaB, aaC, aaD, aaE, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, aaF, vU, vV, vW, nQ, aaG, aaH, aaI, aaJ, aaK, aaL, aaM, aaN, aaO int32
	var aaP, aaQ, aaR, aaS, aaT, aaU, aaV, aaW, aaX, aaY, aaZ, aa0, aa1, aa2, aa3, aa4 int32
	var aa5, aa6, aa7, aa8, aa9, aba, abb, abc, abd, abe, abf, vX, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, abg, abh, eh, g5, g6 int32
	var g7, abi, abj, abk, abl, axu, abm, axv, abn, axw, axx, axy, axz, abo, abp, axA int32
	var abq, axB, abr, axC, axD, axE, axF, abs, abt, abu, abv, abw, vY, abx, aby, abz int32
	var abA, aJ, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int32
	var kg, abB, abC, bc, bd, ei, nR, vZ, ej, kh, ki, kj, kk, be, bf, abD int32
	var abE, abF, abG, abH, nS, aK, aL, cN, cO, cP, kl, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, ek, el, em, en, eo, ep, eq, er, es, abI, abJ, abK, abL int32
	var abM, abN, abO, abP, abQ, abR, v0, y, o, p, q, A, r, B, s, t int32
	var u, C, D, E, F, nT, abS, abT, abU, abV, abW, abX, abY, abZ, nU, ab0 int32
	var ab1, ab2, ab3, ab4, ab5, ab6, ab7, ab8, ab9, aca, nV, nW, nX, nY, nZ, n0 int32
	var n1, n2, n3, n4, n5, n6, n7, n8, acb, acc, et, eu, ev, ew, ex, ey int32
	var acd, ace, acf, acg, ach, aci, acj, ack, aq, ar int32
	n9 = 0
	acl = m.G0
	b = acl - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n9
	v1 = m.G1
	acm = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[23])))
	oa = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[24])))
	acn = *(*int32)(unsafe.Add(a, uint32(oa)+12))
	g8 = m.Env.X_PyDict_GetItem_KnownHash(m, acm, oa, acn)
	a = m.M
	if g8 == n9 {
		goto ik
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < v2 {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = v2 + 1
il:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g8
	oc = g8
im:
	acr = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(acr)+uint32(_consts[25])))
	acs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(acs)+72))
	if v7 == 0 {
		goto in
	}
	act = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, l0, v6)
	a = m.M
	b1 = act
io:
	km = 0
	kn = 583
	if b1 == km {
		be = km
		bf = kn
		goto j
	}
	v8 = m.G1
	acv = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[23])))
	od = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[26])))
	acw = *(*int32)(unsafe.Add(a, uint32(od)+12))
	g9 = m.Env.X_PyDict_GetItem_KnownHash(m, acv, od, acw)
	a = m.M
	if g9 == 0 {
		goto ip
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < v9 {
		ha = oc
		ez = g9
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = v9 + 1
	acx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ha = acx
	ez = g9
bq:
	acB = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	acC = m.G12
	if acB == acC {
		goto iq
	}
	ko = b + 4
	b2 = 0
	kp = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	acD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wg = 0
	aU = Fn11494(m, acD, ko, kp, wg)
	a = m.M
	if b2 == wg {
		goto al
	}
	wh = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < wh {
		goto al
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = wi
	if wi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
al:
	wj = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < wj {
		goto br
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = wk
	if wk != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
br:
	wl = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < wl {
		goto bs
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = wm
	if wm != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bs:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wn = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < wn {
		goto bt
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = wo
	if wo != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
bt:
	wp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = wp
	if aU == wp {
		vZ = kn
		goto am
	}
	acE = m.G18
	if aU == acE {
		goto bu
	}
	acF = m.G17
	if aU == acF {
		goto bu
	}
	acG = m.G5
	if aU != acG {
		goto ir
	}
bu:
	acH = m.G18
	ws = base.B2i32(aU == acH)
is:
	wt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < wt {
		goto bv
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = wu
	if wu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bv:
	c = l0 + 4
	if ws == 0 {
		goto it
	}
	acI = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(acI)+uint32(_consts[25])))
	acJ = *(*int32)(unsafe.Add(a, uint32(c)))
	ww = *(*int32)(unsafe.Add(a, uint32(acJ)+72))
	if ww == 0 {
		goto iu
	}
	acK = m.T0[ww].(func(*base.Module, int32, int32) int32)(m, l0, wv)
	a = m.M
	bg = acK
iv:
	if bg != 0 {
		goto iw
	}
	aK = 0
	aL = 584
k:
	cN = aK
	cO = aL
	cP = 0
t:
	kl = 0
	aM = kl
	aN = kl
	aO = cN
	aP = cO
	aQ = cP
	aR = kl
	aS = kl
	aT = kl
l:
	ek = aM
	el = aN
	em = aO
	en = aP
	eo = aQ
	ep = 0
	eq = aR
	er = aS
	es = aT
w:
	abI = ek
	abJ = el
	abK = em
	abL = en
	abM = eo
	abN = ep
	abO = eq
	abP = er
	abQ = es
	abR = 0
ix:
	v0 = 0
	y = b
	o = abI
	p = abJ
	q = abK
	A = abL
	r = abM
	B = abN
	s = abO
	t = abP
	u = abQ
	C = abR
	D = v0
	E = v0
	F = v0
c:
	nT = *(*int32)(unsafe.Add(a, uint32(y)+44))
	if nT == 0 {
		goto an
	}
	abS = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < abS {
		goto an
	}
	abT = abS + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = abT
	if abT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
an:
	if o == 0 {
		goto ao
	}
	abU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < abU {
		goto ao
	}
	abV = abU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = abV
	if abV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	if p == 0 {
		goto ap
	}
	abW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < abW {
		goto ap
	}
	abX = abW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = abX
	if abX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	if u == 0 {
		goto aq
	}
	abY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < abY {
		goto aq
	}
	abZ = abY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = abZ
	if abZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	nU = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if nU == 0 {
		goto ar
	}
	ab0 = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < ab0 {
		goto ar
	}
	ab1 = ab0 + -1
	*(*int32)(unsafe.Add(a, uint32(nU))) = ab1
	if ab1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, nU)
	a = m.M
ar:
	if t == 0 {
		goto as
	}
	ab2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab2 {
		goto as
	}
	ab3 = ab2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab3
	if ab3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	if s == 0 {
		goto at
	}
	ab4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab4 {
		goto at
	}
	ab5 = ab4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab5
	if ab5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	if r == 0 {
		goto au
	}
	ab6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab6 {
		goto au
	}
	ab7 = ab6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab7
	if ab7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	if q == 0 {
		goto av
	}
	ab8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab8 {
		goto av
	}
	ab9 = ab8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab9
	if ab9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	aca = m.G1
	Fn11507(m, aca+21372, A, aca+2541)
	a = m.M
	nV = y
	nW = 0
	nX = B
	nY = C
	nZ = D
	n0 = E
	n1 = F
bw:
	if n1 == 0 {
		et = nV
		eu = nW
		ev = nX
		ew = nY
		ex = nZ
		ey = n0
		goto aw
	}
	n2 = nV
	n3 = nW
	n4 = nX
	n5 = nY
	n6 = nZ
	n7 = n0
	n8 = n1
iy:
	acb = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < acb {
		et = n2
		eu = n3
		ev = n4
		ew = n5
		ex = n6
		ey = n7
		goto aw
	}
	acc = acb + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = acc
	if acc != 0 {
		et = n2
		eu = n3
		ev = n4
		ew = n5
		ex = n6
		ey = n7
		goto aw
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
	et = n2
	eu = n3
	ev = n4
	ew = n5
	ex = n6
	ey = n7
aw:
	if ey == 0 {
		goto ax
	}
	acd = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < acd {
		goto ax
	}
	ace = acd + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = ace
	if ace != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
ax:
	if ex == 0 {
		goto ay
	}
	acf = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < acf {
		goto ay
	}
	acg = acf + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = acg
	if acg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
ay:
	if ew == 0 {
		goto az
	}
	ach = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ach {
		goto az
	}
	aci = ach + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = aci
	if aci != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
az:
	if ev == 0 {
		aq = et
		ar = eu
		goto g
	}
	acj = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < acj {
		aq = et
		ar = eu
		goto g
	}
	ack = acj + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ack
	if ack != 0 {
		aq = et
		ar = eu
		goto g
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	aq = et
	ar = eu
g:
	m.G0 = aq + 48
	return ar
ik:
	v3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v3 == 0 {
		goto bx
	}
	aco = m.G22
	acp = *(*int32)(unsafe.Add(a, uint32(aco)))
	acq = m.Env.PyErr_GivenExceptionMatches(m, v3, acp)
	a = m.M
	if acq != 0 {
		goto iz
	}
	v4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v4
	v5 = v4
iA:
	aK = v5
	aL = 583
	goto k
bx:
	ob = Fn11510(m, oa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ob
	if ob != 0 {
		oc = ob
		goto im
	}
	v5 = 0
	goto iA
iz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
in:
	acu = m.Env.PyObject_GetAttr(m, l0, v6)
	a = m.M
	b1 = acu
	goto io
by:
	nS = 0
	aM = nS
	aN = abE
	aO = abF
	aP = abG
	aQ = abH
	aR = nS
	aS = nS
	aT = nS
	goto l
j:
	abD = 0
	abE = be
	abF = abD
	abG = bf
	abH = abD
	goto by
G:
	kk = 0
	aM = kh
	aN = ki
	aO = kk
	aP = kj
	aQ = kk
	aR = kk
	aS = kk
	aT = kk
	goto l
ip:
	wa = m.Env.PyErr_Occurred(m)
	a = m.M
	if wa == 0 {
		goto iB
	}
	acy = m.G22
	acz = *(*int32)(unsafe.Add(a, uint32(acy)))
	acA = m.Env.PyErr_GivenExceptionMatches(m, wa, acz)
	a = m.M
	if acA == 0 {
		kh = b1
		ki = km
		kj = kn
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iB:
	wb = Fn11510(m, od)
	a = m.M
	if wb == 0 {
		kh = b1
		ki = km
		kj = kn
		goto G
	}
	ha = oc
	ez = wb
	goto bq
iq:
	oe = *(*int32)(unsafe.Add(a, uint32(ha)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	wc = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < wc {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = wc + 1
iC:
	wd = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < wd {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(oe))) = wd + 1
iD:
	of = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oe
	og = 3
	we = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < we {
		ko = b
		b2 = hb
		kp = og
		goto ak
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(of))) = wf
	if wf != 0 {
		ko = b
		b2 = hb
		kp = og
		goto ak
	}
	m.Env.X_Py_Dealloc(m, of)
	a = m.M
	ko = b
	b2 = hb
	kp = og
	goto ak
am:
	ej = 0
	aM = ej
	aN = ej
	aO = ej
	aP = vZ
	aQ = ej
	aR = ej
	aS = ej
	aT = ej
	goto l
bz:
	aK = 0
	aL = 586
	goto k
P:
	aK = 0
	aL = nR
	goto k
m:
	ei = 0
	ek = ei
	el = ei
	em = ei
	en = bc
	eo = ei
	ep = bd
	eq = ei
	er = ei
	es = ei
	goto w
aA:
	abB = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < abB {
		y = j2
		o = j3
		p = j4
		q = j5
		A = j6
		r = j7
		B = j8
		s = j9
		t = ka
		u = kb
		C = kd
		D = ke
		E = kf
		F = kg
		goto c
	}
	abC = abB + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = abC
	if abC != 0 {
		y = j2
		o = j3
		p = j4
		q = j5
		A = j6
		r = j7
		B = j8
		s = j9
		t = ka
		u = kb
		C = kd
		D = ke
		E = kf
		F = kg
		goto c
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
	y = j2
	o = j3
	p = j4
	q = j5
	A = j6
	r = j7
	B = j8
	s = j9
	t = ka
	u = kb
	C = kd
	D = ke
	E = kf
	F = kg
	goto c
bA:
	aJ = 0
	j2 = b
	j3 = aJ
	j4 = aJ
	j5 = aJ
	j6 = aby
	j7 = abz
	j8 = aJ
	j9 = aJ
	ka = aJ
	kb = aJ
	kc = abA
	kd = aJ
	ke = aJ
	kf = aJ
	kg = aJ
	goto aA
aB:
	abx = 0
	cN = abx
	cO = vY
	cP = abx
	goto t
aC:
	abi = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < abi {
		goto bB
	}
	abj = abi + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = abj
	if abj != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bB:
	abk = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < abk {
		goto bC
	}
	abl = abk + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = abl
	if abl != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
bC:
	if cW != g7 {
		goto bD
	}
	axu = m.G1
	abm = *(*int32)(unsafe.Add(a, uint32(axu)+uint32(_consts[27])))
	axv = *(*int32)(unsafe.Add(a, uint32(c)))
	abn = *(*int32)(unsafe.Add(a, uint32(axv)+76))
	if abn == 0 {
		goto iE
	}
	axw = m.G17
	axx = m.T0[abn].(func(*base.Module, int32, int32, int32) int32)(m, l0, abm, axw)
	a = m.M
	abo = axx
iF:
	abp = 0
	if abp <= abo {
		goto bD
	}
	cN = 0
	cO = 601
	cP = abp
	goto t
bE:
	g6 = 0
	aM = cW
	aN = g6
	aO = g6
	aP = zu
	aQ = g6
	aR = g6
	aS = g6
	aT = g6
	goto l
bF:
	g5 = 0
	aM = b8
	aN = g5
	aO = g5
	aP = eO
	aQ = g5
	aR = g5
	aS = g5
	aT = g5
	goto l
bG:
	aK = 0
	aL = 607
	goto k
bH:
	eh = 0
	ek = eh
	el = eh
	em = eh
	en = abg
	eo = eh
	ep = abh
	eq = eh
	er = eh
	es = eh
	goto w
H:
	if g0 == 0 {
		y = gQ
		o = gR
		p = gS
		q = gT
		A = gU
		r = gV
		B = gW
		s = gX
		t = gY
		u = gZ
		C = g1
		D = g2
		E = g3
		F = g4
		goto c
	}
	j2 = gQ
	j3 = gR
	j4 = gS
	j5 = gT
	j6 = gU
	j7 = gV
	j8 = gW
	j9 = gX
	ka = gY
	kb = gZ
	kc = g0
	kd = g1
	ke = g2
	kf = g3
	kg = g4
	goto aA
bI:
	vX = 0
	gQ = b
	gR = aa5
	gS = aa6
	gT = vX
	gU = aa7
	gV = vX
	gW = aa8
	gX = vX
	gY = aa9
	gZ = aba
	g0 = abb
	g1 = abc
	g2 = abd
	g3 = abe
	g4 = abf
	goto H
bJ:
	aa4 = 0
	aa5 = aaV
	aa6 = aaW
	aa7 = aaX
	aa8 = aaY
	aa9 = aa4
	aba = aa4
	abb = aaZ
	abc = aa0
	abd = aa1
	abe = aa2
	abf = aa3
	goto bI
bK:
	aaV = aaN
	aaW = 0
	aaX = aaO
	aaY = aaP
	aaZ = aaQ
	aa0 = aaR
	aa1 = aaS
	aa2 = aaT
	aa3 = aaU
	goto bJ
bL:
	aaN = 0
	aaO = aaG
	aaP = aaH
	aaQ = aaI
	aaR = aaJ
	aaS = aaK
	aaT = aaL
	aaU = aaM
	goto bK
aD:
	nQ = 0
	aaG = vU
	aaH = nQ
	aaI = vV
	aaJ = nQ
	aaK = nQ
	aaL = nQ
	aaM = vW
	goto bL
n:
	aaF = 0
	y = bP
	o = bQ
	p = bR
	q = bS
	A = bT
	r = bU
	B = bV
	s = bW
	t = bX
	u = bY
	C = bZ
	D = aaF
	E = aaF
	F = b0
	goto c
bM:
	aaE = 0
	bP = b
	bQ = aaE
	bR = aaw
	bS = aax
	bT = aay
	bU = aaz
	bV = aaE
	bW = aaA
	bX = aaB
	bY = aaC
	bZ = aaD
	b0 = d
	goto n
bN:
	vT = 0
	aaw = vT
	aax = aar
	aay = aas
	aaz = aat
	aaA = aau
	aaB = vT
	aaC = vT
	aaD = aav
	goto bM
aE:
	vS = 0
	aar = vS
	aas = vQ
	aat = vS
	aau = vS
	aav = vR
	goto bN
aF:
	bb = 0
	y = b
	o = bb
	p = bb
	q = bb
	A = vO
	r = bb
	B = bb
	s = bb
	t = bb
	u = bb
	C = bb
	D = vP
	E = bb
	F = d
	goto c
Q:
	aaq = 0
	bP = b
	bQ = aaq
	bR = nI
	bS = nJ
	bT = nK
	bU = nL
	bV = aaq
	bW = nM
	bX = nN
	bY = nO
	bZ = nP
	b0 = d
	goto n
bO:
	vN = 0
	nI = vN
	nJ = aal
	nK = aam
	nL = aan
	nM = aao
	nN = vN
	nO = vN
	nP = aap
	goto Q
bP:
	aak = 0
	aal = aah
	aam = aai
	aan = aak
	aao = aak
	aap = aaj
	goto bO
u:
	aah = 0
	aai = ef
	aaj = eg
	goto bP
q:
	bP = b
	bQ = cD
	bR = cE
	bS = cF
	bT = cG
	bU = cH
	bV = cI
	bW = cJ
	bX = cK
	bY = cL
	bZ = 0
	b0 = cM
	goto n
I:
	cD = jT
	cE = jU
	cF = jV
	cG = jW
	cH = jX
	cI = 0
	cJ = jY
	cK = jZ
	cL = j0
	cM = j1
	goto q
d:
	jT = 0
	jU = I
	jV = J
	jW = K
	jX = L
	jY = N
	jZ = O
	j0 = P
	j1 = Q
	goto I
x:
	I = 0
	J = gK
	K = gL
	L = gM
	N = gN
	O = gO
	P = gP
	Q = d
	goto d
J:
	gK = jO
	gL = jP
	gM = jQ
	gN = jR
	gO = jS
	gP = 0
	goto x
bQ:
	jO = aad
	jP = aae
	jQ = aaf
	jR = aag
	jS = 0
	goto J
f:
	aad = aj
	aae = ak
	aaf = al
	aag = 0
	goto bQ
i:
	aac = 0
	aj = aac
	ak = aI
	al = aac
	goto f
y:
	aab = 0
	aj = aab
	ak = gJ
	al = aab
	goto f
bR:
	aj = 0
	ak = Z9
	al = aaa
	goto f
bS:
	Z8 = 0
	aj = Z8
	ak = Z7
	al = Z8
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gI
	aj = gI
	ak = jN
	al = 0
	goto f
aG:
	aj = 0
	ak = vL
	al = vM
	goto f
aH:
	Z6 = 0
	y = b
	o = vD
	p = vE
	q = vF
	A = Dz
	r = vG
	B = Z6
	s = vH
	t = vI
	u = vJ
	C = vK
	D = Z6
	E = n
	F = d
	goto c
aI:
	ee = 0
	vD = ee
	vE = ee
	vF = ee
	vG = ee
	vH = ee
	vI = ee
	vJ = ee
	vK = vC
	goto aH
z:
	ed = 0
	y = b
	o = aA
	p = ed
	q = ed
	A = gG
	r = ed
	B = ed
	s = ed
	t = ed
	u = ed
	C = gH
	D = aH
	E = n
	F = d
	goto c
bT:
	gG = 645
	gH = Z5
	goto z
bU:
	jM = 0
	y = b
	o = aA
	p = jM
	q = Z1
	A = Z2
	r = Z3
	B = jM
	s = Z4
	t = jM
	u = jM
	C = jM
	D = aH
	E = n
	F = d
	goto c
bV:
	gG = 649
	gH = np
	goto z
bW:
	ZZ = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < ZZ {
		gQ = ns
		gR = nt
		gS = nv
		gT = nw
		gU = nx
		gV = ny
		gW = nz
		gX = nA
		gY = nB
		gZ = nC
		g0 = nD
		g1 = nE
		g2 = nF
		g3 = nG
		g4 = nH
		goto H
	}
	Z0 = ZZ + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = Z0
	if Z0 != 0 {
		gQ = ns
		gR = nt
		gS = nv
		gT = nw
		gU = nx
		gV = ny
		gW = nz
		gX = nA
		gY = nB
		gZ = nC
		g0 = nD
		g1 = nE
		g2 = nF
		g3 = nG
		g4 = nH
		goto H
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
	gQ = ns
	gR = nt
	gS = nv
	gT = nw
	gU = nx
	gV = ny
	gW = nz
	gX = nA
	gY = nB
	gZ = nC
	g0 = nD
	g1 = nE
	g2 = nF
	g3 = nG
	g4 = nH
	goto H
bX:
	if vo == 0 {
		gQ = vm
		gR = vn
		gS = vp
		gT = vq
		gU = vr
		gV = vs
		gW = vt
		gX = vu
		gY = vv
		gZ = vw
		g0 = vx
		g1 = vy
		g2 = vz
		g3 = vA
		g4 = vB
		goto H
	}
	ns = vm
	nt = vn
	nu = vo
	nv = vp
	nw = vq
	nx = vr
	ny = vs
	nz = vt
	nA = vu
	nB = vv
	nC = vw
	nD = vx
	nE = vy
	nF = vz
	nG = vA
	nH = vB
	goto bW
ir:
	wq = 0
	wr = m.Env.PyObject_IsTrue(m, aU)
	a = m.M
	if wq <= wr {
		ws = wr
		goto is
	}
	aB = 0
	vm = b
	vn = aB
	vo = aU
	vp = aB
	vq = wq
	vr = 583
	vs = aB
	vt = aB
	vu = aB
	vv = aB
	vw = aB
	vx = aB
	vy = aB
	vz = aB
	vA = aB
	vB = aB
	goto bX
h:
	afa = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(afa)+uint32(_consts[25])))
	afb = *(*int32)(unsafe.Add(a, uint32(c)))
	zf = *(*int32)(unsafe.Add(a, uint32(afb)+72))
	if zf == 0 {
		goto iG
	}
	afc = m.T0[zf].(func(*base.Module, int32, int32) int32)(m, l0, ze)
	a = m.M
	b6 = afc
iH:
	kC = 599
	if b6 == 0 {
		nR = kC
		goto P
	}
	zg = m.G1
	afe = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[23])))
	oT = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[28])))
	aff = *(*int32)(unsafe.Add(a, uint32(oT)+12))
	hq = m.Env.X_PyDict_GetItem_KnownHash(m, afe, oT, aff)
	a = m.M
	if hq == 0 {
		goto iI
	}
	zh = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < zh {
		eM = hq
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(hq))) = zh + 1
	eM = hq
bY:
	zk = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < zk {
		goto bZ
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = zl
	if zl != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bZ:
	zm = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < zm {
		goto b0
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = zn
	if zn != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
b0:
	if b6 == eM {
		goto iJ
	}
	afj = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(afj)+uint32(_consts[25])))
	afk = *(*int32)(unsafe.Add(a, uint32(c)))
	zp = *(*int32)(unsafe.Add(a, uint32(afk)+72))
	if zp == 0 {
		goto iK
	}
	afl = m.T0[zp].(func(*base.Module, int32, int32) int32)(m, l0, zo)
	a = m.M
	eN = afl
iL:
	if eN == 0 {
		vZ = kC
		goto am
	}
	zq = *(*int32)(unsafe.Add(a, uint32(eN)))
	afn = m.G1
	afo = *(*int32)(unsafe.Add(a, uint32(afn)+uint32(_consts[29])))
	if 1073741823 < zq {
		goto b1
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = zr
	if zr != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
b1:
	if eN != afo {
		goto iM
	}
iJ:
	afp = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[27])))
	afq = *(*int32)(unsafe.Add(a, uint32(c)))
	zt = *(*int32)(unsafe.Add(a, uint32(afq)+72))
	if zt == 0 {
		goto iN
	}
	afr = m.T0[zt].(func(*base.Module, int32, int32) int32)(m, l0, zs)
	a = m.M
	cW = afr
iO:
	zu = 600
	if cW == 0 {
		vZ = zu
		goto am
	}
	zv = m.G1
	aft = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[23])))
	oU = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[30])))
	afu = *(*int32)(unsafe.Add(a, uint32(oU)+12))
	hr = m.Env.X_PyDict_GetItem_KnownHash(m, aft, oU, afu)
	a = m.M
	if hr == 0 {
		goto iP
	}
	zw = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < zw {
		g7 = hr
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = zw + 1
	g7 = hr
	goto aC
it:
	wN = m.G1
	ac0 = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[23])))
	ok = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[24])))
	ac1 = *(*int32)(unsafe.Add(a, uint32(ok)+12))
	hc = m.Env.X_PyDict_GetItem_KnownHash(m, ac0, ok, ac1)
	a = m.M
	if hc == 0 {
		goto iQ
	}
	wO = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < wO {
		aC = hc
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = wO + 1
	aC = hc
b2:
	ac5 = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(ac5)+uint32(_consts[25])))
	ac6 = *(*int32)(unsafe.Add(a, uint32(c)))
	wS = *(*int32)(unsafe.Add(a, uint32(ac6)+72))
	if wS == 0 {
		goto iR
	}
	ac7 = m.T0[wS].(func(*base.Module, int32, int32) int32)(m, l0, wR)
	a = m.M
	b3 = ac7
iS:
	hd = 586
	if b3 == 0 {
		be = aC
		bf = hd
		goto j
	}
	wT = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[23])))
	ol = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[31])))
	ada = *(*int32)(unsafe.Add(a, uint32(ol)+12))
	he = m.Env.X_PyDict_GetItem_KnownHash(m, ac9, ol, ada)
	a = m.M
	if he == 0 {
		goto iT
	}
	wU = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < wU {
		eA = he
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = wU + 1
	eA = he
b3:
	ade = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	adf = m.G12
	if ade == adf {
		goto iU
	}
	hf = aC
	eB = 0
	w1 = b + 4
	w2 = -2147483646
iV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	w3 = 0
	adg = Fn11494(m, hf, w1, w2, w3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = adg
	if eB == w3 {
		goto aJ
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < w4 {
		goto aJ
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = w5
	if w5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
aJ:
	w6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < w6 {
		goto b4
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = w7
	if w7 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
b4:
	w8 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < w8 {
		goto b5
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = w9
	if w9 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
b5:
	xa = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < xa {
		goto b6
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = xb
	if xb != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
b6:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cQ == 0 {
		nR = hd
		goto P
	}
	adh = m.G18
	if cQ == adh {
		goto b7
	}
	adi = m.G17
	if cQ == adi {
		goto b7
	}
	adj = m.G5
	if cQ != adj {
		goto iW
	}
b7:
	adk = m.G18
	xd = base.B2i32(cQ != adk)
	kq = cQ
iX:
	xe = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < xe {
		goto b8
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = xf
	if xf != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if xd != 0 {
		goto iY
	}
	xg = m.G1
	adm = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[23])))
	oo = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[28])))
	adn = *(*int32)(unsafe.Add(a, uint32(oo)+12))
	hg = m.Env.X_PyDict_GetItem_KnownHash(m, adm, oo, adn)
	a = m.M
	if hg == 0 {
		goto iZ
	}
	xh = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < xh {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = xh + 1
i0:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hg
	oR = hg
i1:
	ae0 = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(ae0)+uint32(_consts[25])))
	ae1 = *(*int32)(unsafe.Add(a, uint32(c)))
	y4 = *(*int32)(unsafe.Add(a, uint32(ae1)+76))
	if y4 == 0 {
		goto i2
	}
	ae2 = m.T0[y4].(func(*base.Module, int32, int32, int32) int32)(m, l0, y3, oR)
	a = m.M
	y5 = ae2
i3:
	y6 = 0
	if y6 <= y5 {
		goto i4
	}
	aK = y6
	aL = 587
	goto k
iu:
	acL = m.Env.PyObject_GetAttr(m, l0, wv)
	a = m.M
	bg = acL
	goto iv
iw:
	acM = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(acM)+uint32(_consts[32])))
	acN = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	wy = *(*int32)(unsafe.Add(a, uint32(acN)+72))
	if wy == 0 {
		goto i5
	}
	acO = m.T0[wy].(func(*base.Module, int32, int32) int32)(m, bg, wx)
	a = m.M
	oi = acO
i6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oi
	if oi != 0 {
		goto i7
	}
	as = 0
	ns = b
	nt = as
	nu = bg
	nv = as
	nw = as
	nx = 584
	ny = as
	nz = as
	nA = as
	nB = as
	nC = as
	nD = as
	nE = as
	nF = as
	nG = as
	nH = as
	goto bW
i5:
	acP = m.Env.PyObject_GetAttr(m, bg, wx)
	a = m.M
	oi = acP
	goto i6
i7:
	wz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < wz {
		goto b9
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = wA
	if wA != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
b9:
	acQ = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(acQ)+uint32(_consts[25])))
	wC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	acR = *(*int32)(unsafe.Add(a, uint32(c)))
	wD = *(*int32)(unsafe.Add(a, uint32(acR)+76))
	if wD == 0 {
		goto i8
	}
	acS = m.T0[wD].(func(*base.Module, int32, int32, int32) int32)(m, l0, wB, wC)
	a = m.M
	wE = acS
i9:
	wF = 0
	if wF <= wE {
		goto ja
	}
	aK = wF
	aL = 584
	goto k
i8:
	acT = m.Env.PyObject_SetAttr(m, l0, wB, wC)
	a = m.M
	wE = acT
	goto i9
ja:
	oj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wG = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < wG {
		goto ca
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(oj))) = wH
	if wH != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, oj)
	a = m.M
ca:
	wI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = wI
	acU = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(acU)+uint32(_consts[33])))
	acV = *(*int32)(unsafe.Add(a, uint32(c)))
	wK = *(*int32)(unsafe.Add(a, uint32(acV)+76))
	if wK == wI {
		goto jb
	}
	acW = m.G18
	acX = m.T0[wK].(func(*base.Module, int32, int32, int32) int32)(m, l0, wJ, acW)
	a = m.M
	wL = acX
jc:
	wM = 0
	if wM <= wL {
		goto h
	}
	aK = wM
	aL = 585
	goto k
jb:
	acY = m.G18
	acZ = m.Env.PyObject_SetAttr(m, l0, wJ, acY)
	a = m.M
	wL = acZ
	goto jc
iQ:
	wP = m.Env.PyErr_Occurred(m)
	a = m.M
	if wP == 0 {
		goto jd
	}
	ac2 = m.G22
	ac3 = *(*int32)(unsafe.Add(a, uint32(ac2)))
	ac4 = m.Env.PyErr_GivenExceptionMatches(m, wP, ac3)
	a = m.M
	if ac4 == 0 {
		goto bz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jd:
	wQ = Fn11510(m, ok)
	a = m.M
	if wQ == 0 {
		goto bz
	}
	aC = wQ
	goto b2
iR:
	ac8 = m.Env.PyObject_GetAttr(m, l0, wR)
	a = m.M
	b3 = ac8
	goto iS
iT:
	wV = m.Env.PyErr_Occurred(m)
	a = m.M
	if wV == 0 {
		goto je
	}
	adb = m.G22
	adc = *(*int32)(unsafe.Add(a, uint32(adb)))
	add = m.Env.PyErr_GivenExceptionMatches(m, wV, adc)
	a = m.M
	if add == 0 {
		kh = b3
		ki = aC
		kj = hd
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
je:
	wW = Fn11510(m, ol)
	a = m.M
	if wW == 0 {
		kh = b3
		ki = aC
		kj = hd
		goto G
	}
	eA = wW
	goto b3
iU:
	om = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	on = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	wX = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < wX {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(on))) = wX + 1
jf:
	wY = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < wY {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(om))) = wY + 1
jg:
	wZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < wZ {
		goto cb
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = w0
	if w0 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cb:
	hf = om
	eB = on
	w1 = b
	w2 = 3
	goto iV
iW:
	at = 0
	xc = m.Env.PyObject_IsTrue(m, cQ)
	a = m.M
	if xc < at {
		y = b
		o = at
		p = at
		q = at
		A = hd
		r = at
		B = at
		s = at
		t = at
		u = at
		C = at
		D = at
		E = at
		F = at
		goto c
	}
	adl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xd = base.B2i32(xc == 0)
	kq = adl
	goto iX
iY:
	adr = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(adr)+uint32(_consts[25])))
	ads = *(*int32)(unsafe.Add(a, uint32(c)))
	xl = *(*int32)(unsafe.Add(a, uint32(ads)+72))
	if xl == 0 {
		goto jh
	}
	adt = m.T0[xl].(func(*base.Module, int32, int32) int32)(m, l0, xk)
	a = m.M
	oq = adt
ji:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oq
	hh = 0
	kr = 589
	if oq == hh {
		eJ = hh
		eK = kr
		goto A
	}
	xm = m.G1
	adv = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[23])))
	or = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[34])))
	adw = *(*int32)(unsafe.Add(a, uint32(or)+12))
	hi = m.Env.X_PyDict_GetItem_KnownHash(m, adv, or, adw)
	a = m.M
	if hi == 0 {
		goto jj
	}
	xn = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < xn {
		cR = hi
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = xn + 1
	cR = hi
cc:
	adA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xq = m.Env.PyObject_IsInstance(m, adA, cR)
	a = m.M
	if xq != -1 {
		goto jk
	}
	hj = 0
	aM = hh
	aN = cR
	aO = hj
	aP = kr
	aQ = hj
	aR = hj
	aS = hj
	aT = hj
	goto l
iZ:
	xi = m.Env.PyErr_Occurred(m)
	a = m.M
	if xi == 0 {
		goto cd
	}
	ado = m.G22
	adp = *(*int32)(unsafe.Add(a, uint32(ado)))
	adq = m.Env.PyErr_GivenExceptionMatches(m, xi, adp)
	a = m.M
	if adq != 0 {
		goto jl
	}
	xj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xj
	aK = xj
	aL = 587
	goto k
cd:
	op = Fn11510(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = op
	if op != 0 {
		oR = op
		goto i1
	}
	aK = 0
	aL = 587
	goto k
jl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cd
jh:
	adu = m.Env.PyObject_GetAttr(m, l0, xk)
	a = m.M
	oq = adu
	goto ji
A:
	eL = 0
	aM = eJ
	aN = eL
	aO = eL
	aP = eK
	aQ = eL
	aR = eL
	aS = eL
	aT = eL
	goto l
jj:
	xo = m.Env.PyErr_Occurred(m)
	a = m.M
	if xo == 0 {
		goto jm
	}
	adx = m.G22
	ady = *(*int32)(unsafe.Add(a, uint32(adx)))
	adz = m.Env.PyErr_GivenExceptionMatches(m, xo, ady)
	a = m.M
	if adz == 0 {
		eJ = hh
		eK = kr
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jm:
	xp = Fn11510(m, or)
	a = m.M
	if xp == 0 {
		eJ = hh
		eK = kr
		goto A
	}
	cR = xp
	goto cc
jk:
	os = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xr = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < xr {
		goto ce
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = xs
	if xs != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	xt = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < xt {
		goto cf
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = xu
	if xu != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
cf:
	if xq == 0 {
		goto jn
	}
	adB = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[25])))
	adC = *(*int32)(unsafe.Add(a, uint32(c)))
	xw = *(*int32)(unsafe.Add(a, uint32(adC)+72))
	if xw == 0 {
		goto jo
	}
	adD = m.T0[xw].(func(*base.Module, int32, int32) int32)(m, l0, xv)
	a = m.M
	bh = adD
jp:
	ot = 0
	ou = 590
	if bh == ot {
		eJ = ot
		eK = ou
		goto A
	}
	adF = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(adF)+uint32(_consts[35])))
	adG = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	xy = *(*int32)(unsafe.Add(a, uint32(adG)+72))
	if xy == 0 {
		goto jq
	}
	adH = m.T0[xy].(func(*base.Module, int32, int32) int32)(m, bh, xx)
	a = m.M
	ov = adH
jr:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ov
	if ov == 0 {
		kh = ot
		ki = bh
		kj = ou
		goto G
	}
	xz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < xz {
		goto cg
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = xA
	if xA != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cg:
	adJ = m.G18
	eC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if adJ == eC {
		goto ch
	}
	adK = m.G17
	if eC == adK {
		goto ch
	}
	adL = m.G5
	if eC != adL {
		goto js
	}
ch:
	adM = m.G18
	ks = eC
	xC = base.B2i32(eC != adM)
jt:
	xD = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < xD {
		goto ci
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = xE
	if xE != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	adO = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(adO)+uint32(_consts[25])))
	adP = *(*int32)(unsafe.Add(a, uint32(c)))
	ku = *(*int32)(unsafe.Add(a, uint32(adP)+72))
	if xC != 0 {
		goto ju
	}
	if ku == 0 {
		goto jv
	}
	adQ = m.T0[ku].(func(*base.Module, int32, int32) int32)(m, l0, kt)
	a = m.M
	eD = adQ
jw:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eD
	ow = 0
	ox = 591
	if eD == ow {
		eJ = ow
		eK = ox
		goto A
	}
	adS = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(adS)+uint32(_consts[35])))
	adT = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	xG = *(*int32)(unsafe.Add(a, uint32(adT)+72))
	if xG == 0 {
		goto jx
	}
	adU = m.T0[xG].(func(*base.Module, int32, int32) int32)(m, eD, xF)
	a = m.M
	b4 = adU
jy:
	if b4 == 0 {
		eJ = ow
		eK = ox
		goto A
	}
	oy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xH = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < xH {
		goto cj
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(oy))) = xI
	if xI != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, oy)
	a = m.M
cj:
	xJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xJ
	adW = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(adW)+uint32(_consts[25])))
	adX = *(*int32)(unsafe.Add(a, uint32(c)))
	xL = *(*int32)(unsafe.Add(a, uint32(adX)+76))
	if xL == xJ {
		goto jz
	}
	adY = m.T0[xL].(func(*base.Module, int32, int32, int32) int32)(m, l0, xK, b4)
	a = m.M
	xM = adY
jA:
	xN = 0
	if xM < xN {
		oO = b4
		oP = ox
		oQ = xN
		goto aK
	}
	xO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < xO {
		goto h
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = xP
	if xP == 0 {
		kB = b4
		goto R
	}
	goto h
aK:
	hp = 0
	I = oO
	J = hp
	K = oP
	L = hp
	N = hp
	O = hp
	P = hp
	Q = oQ
	goto d
R:
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
	goto h
jn:
	ym = m.G1
	aew = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[23])))
	oE = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[36])))
	aex = *(*int32)(unsafe.Add(a, uint32(oE)+12))
	kw = m.Env.X_PyDict_GetItem_KnownHash(m, aew, oE, aex)
	a = m.M
	if kw == 0 {
		goto jB
	}
	yn = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < yn {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(kw))) = yn + 1
jC:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kw
jD:
	aeB = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(aeB)+uint32(_consts[25])))
	aeC = *(*int32)(unsafe.Add(a, uint32(c)))
	yt = *(*int32)(unsafe.Add(a, uint32(aeC)+72))
	if yt == 0 {
		goto jE
	}
	aeD = m.T0[yt].(func(*base.Module, int32, int32) int32)(m, l0, ys)
	a = m.M
	eH = aeD
jF:
	oF = 596
	if eH == 0 {
		vY = oF
		goto aB
	}
	oG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aeF = *(*int32)(unsafe.Add(a, uint32(oG)+4))
	aeG = m.G12
	if aeF == aeG {
		goto jG
	}
	kx = b + 4
	b5 = 0
	ky = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	aeH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yy = 0
	aV = Fn11494(m, aeH, kx, ky, yy)
	a = m.M
	if b5 == yy {
		goto aM
	}
	yz = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < yz {
		goto aM
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = yA
	if yA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aM:
	yB = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < yB {
		goto ck
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = yC
	if yC != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
ck:
	oK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yD = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < yD {
		goto cl
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(oK))) = yE
	if yE != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, oK)
	a = m.M
cl:
	oL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oL
	if aV == oL {
		be = oL
		bf = oF
		goto j
	}
	aeI = m.G18
	if aV == aeI {
		goto cm
	}
	aeJ = m.G17
	if aV == aeJ {
		goto cm
	}
	aeK = m.G5
	if aV != aeK {
		goto jH
	}
cm:
	aeL = m.G18
	yH = base.B2i32(aV == aeL)
jI:
	yI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < yI {
		goto cn
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = yJ
	if yJ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cn:
	if yH == 0 {
		goto h
	}
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kz
	kA = 597
	aeM = m.G1
	aeN = *(*int32)(unsafe.Add(a, uint32(aeM)+uint32(_consts[37])))
	bk = Fn11493(m, aeN)
	a = m.M
	if bk == kz {
		be = kz
		bf = kA
		goto j
	}
	aeO = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(aeO)+uint32(_consts[25])))
	aeP = *(*int32)(unsafe.Add(a, uint32(c)))
	yL = *(*int32)(unsafe.Add(a, uint32(aeP)+72))
	if yL == 0 {
		goto jJ
	}
	aeQ = m.T0[yL].(func(*base.Module, int32, int32) int32)(m, l0, yK)
	a = m.M
	eI = aeQ
jK:
	if eI != 0 {
		goto jL
	}
	hn = 0
	aM = bk
	aN = kz
	aO = hn
	aP = kA
	aQ = hn
	aR = hn
	aS = hn
	aT = hn
	goto l
jo:
	adE = m.Env.PyObject_GetAttr(m, l0, xv)
	a = m.M
	bh = adE
	goto jp
jq:
	adI = m.Env.PyObject_GetAttr(m, bh, xx)
	a = m.M
	ov = adI
	goto jr
js:
	au = 0
	xB = m.Env.PyObject_IsTrue(m, eC)
	a = m.M
	if xB < au {
		y = b
		o = au
		p = au
		q = au
		A = ou
		r = au
		B = au
		s = au
		t = au
		u = au
		C = au
		D = au
		E = au
		F = au
		goto c
	}
	adN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ks = adN
	xC = base.B2i32(xB == 0)
	goto jt
ju:
	if ku == 0 {
		goto jM
	}
	ad0 = m.T0[ku].(func(*base.Module, int32, int32) int32)(m, l0, kt)
	a = m.M
	bi = ad0
jN:
	oz = 0
	oA = 592
	if bi == oz {
		bc = oA
		bd = oz
		goto m
	}
	ad2 = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(ad2)+uint32(_consts[38])))
	ad3 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	xR = *(*int32)(unsafe.Add(a, uint32(ad3)+72))
	if xR == 0 {
		goto jO
	}
	ad4 = m.T0[xR].(func(*base.Module, int32, int32) int32)(m, bi, xQ)
	a = m.M
	oB = ad4
jP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oB
	if oB != 0 {
		goto jQ
	}
	eE = 0
	ek = eE
	el = bi
	em = eE
	en = oA
	eo = eE
	ep = oz
	eq = eE
	er = eE
	es = eE
	goto w
jv:
	adR = m.Env.PyObject_GetAttr(m, l0, kt)
	a = m.M
	eD = adR
	goto jw
jx:
	adV = m.Env.PyObject_GetAttr(m, eD, xF)
	a = m.M
	b4 = adV
	goto jy
jz:
	adZ = m.Env.PyObject_SetAttr(m, l0, xK, b4)
	a = m.M
	xM = adZ
	goto jA
jM:
	ad1 = m.Env.PyObject_GetAttr(m, l0, kt)
	a = m.M
	bi = ad1
	goto jN
jO:
	ad5 = m.Env.PyObject_GetAttr(m, bi, xQ)
	a = m.M
	oB = ad5
	goto jP
jQ:
	xS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < xS {
		goto co
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = xT
	if xT != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
co:
	ad6 = m.G18
	eF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ad6 == eF {
		goto cp
	}
	ad7 = m.G17
	if eF == ad7 {
		goto cp
	}
	ad8 = m.G5
	if eF != ad8 {
		goto jR
	}
cp:
	ad9 = m.G18
	xV = base.B2i32(eF != ad9)
	kv = eF
jS:
	xW = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < xW {
		goto cq
	}
	xX = xW + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = xX
	if xX != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
cq:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hk
	if xV != 0 {
		goto jT
	}
	aeb = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(aeb)+uint32(_consts[39])))
	xY = Fn11493(m, aec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xY
	oC = 593
	if xY == 0 {
		bc = oC
		bd = hk
		goto m
	}
	aed = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(aed)+uint32(_consts[25])))
	aee = *(*int32)(unsafe.Add(a, uint32(c)))
	x0 = *(*int32)(unsafe.Add(a, uint32(aee)+72))
	if x0 == 0 {
		goto jU
	}
	aef = m.T0[x0].(func(*base.Module, int32, int32) int32)(m, l0, xZ)
	a = m.M
	bj = aef
jV:
	if bj == 0 {
		bc = oC
		bd = hk
		goto m
	}
	aeh = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(aeh)+uint32(_consts[38])))
	aei = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	x2 = *(*int32)(unsafe.Add(a, uint32(aei)+72))
	if x2 == 0 {
		goto jW
	}
	aej = m.T0[x2].(func(*base.Module, int32, int32) int32)(m, bj, x1)
	a = m.M
	cS = aej
jX:
	if cS != 0 {
		goto jY
	}
	eG = 0
	ek = eG
	el = bj
	em = eG
	en = oC
	eo = eG
	ep = hk
	eq = eG
	er = eG
	es = eG
	goto w
jR:
	av = 0
	xU = m.Env.PyObject_IsTrue(m, eF)
	a = m.M
	if xU < av {
		y = b
		o = av
		p = av
		q = av
		A = oA
		r = av
		B = av
		s = av
		t = av
		u = av
		C = av
		D = av
		E = av
		F = av
		goto c
	}
	aea = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xV = base.B2i32(xU == 0)
	kv = aea
	goto jS
jT:
	yf = 595
	aeq = m.G1
	aer = *(*int32)(unsafe.Add(a, uint32(aeq)+uint32(_consts[28])))
	cU = Fn11493(m, aer)
	a = m.M
	if cU == 0 {
		bc = yf
		bd = hk
		goto m
	}
	aes = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(aes)+uint32(_consts[25])))
	aet = *(*int32)(unsafe.Add(a, uint32(c)))
	yh = *(*int32)(unsafe.Add(a, uint32(aet)+76))
	if yh == 0 {
		goto jZ
	}
	aeu = m.T0[yh].(func(*base.Module, int32, int32, int32) int32)(m, l0, yg, cU)
	a = m.M
	yi = aeu
j0:
	yj = 0
	if yi < yj {
		oO = cU
		oP = yf
		oQ = yj
		goto aK
	}
	yk = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < yk {
		goto h
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = yl
	if yl == 0 {
		kB = cU
		goto R
	}
	goto h
jU:
	aeg = m.Env.PyObject_GetAttr(m, l0, xZ)
	a = m.M
	bj = aeg
	goto jV
jW:
	aek = m.Env.PyObject_GetAttr(m, bj, x1)
	a = m.M
	cS = aek
	goto jX
jY:
	x3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < x3 {
		goto cr
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = x4
	if x4 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cr:
	ael = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cT = Fn11498(m, ael, cS)
	a = m.M
	if cT == 0 {
		aby = 593
		abz = 0
		abA = cS
		goto bA
	}
	oD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x5 = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < x5 {
		goto cs
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = x6
	if x6 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	x7 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < x7 {
		goto ct
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = x8
	if x8 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
ct:
	aem = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(aem)+uint32(_consts[25])))
	aen = *(*int32)(unsafe.Add(a, uint32(c)))
	ya = *(*int32)(unsafe.Add(a, uint32(aen)+76))
	if ya == 0 {
		goto j1
	}
	aeo = m.T0[ya].(func(*base.Module, int32, int32, int32) int32)(m, l0, x9, cT)
	a = m.M
	yb = aeo
j2:
	yc = 0
	if yc <= yb {
		goto j3
	}
	abE = cT
	abF = 0
	abG = 593
	abH = yc
	goto by
j1:
	aep = m.Env.PyObject_SetAttr(m, l0, x9, cT)
	a = m.M
	yb = aep
	goto j2
j3:
	yd = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < yd {
		goto h
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = ye
	if ye == 0 {
		kB = cT
		goto R
	}
	goto h
jZ:
	aev = m.Env.PyObject_SetAttr(m, l0, yg, cU)
	a = m.M
	yi = aev
	goto j0
jB:
	yo = m.Env.PyErr_Occurred(m)
	a = m.M
	if yo == 0 {
		goto cu
	}
	aey = m.G22
	aez = *(*int32)(unsafe.Add(a, uint32(aey)))
	aeA = m.Env.PyErr_GivenExceptionMatches(m, yo, aez)
	a = m.M
	if aeA != 0 {
		goto j4
	}
	yp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yp
	yr = yp
j5:
	cN = 0
	cO = 596
	cP = yr
	goto t
cu:
	yq = Fn11510(m, oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yq
	if yq != 0 {
		goto jD
	}
	yr = 0
	goto j5
j4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cu
jE:
	aeE = m.Env.PyObject_GetAttr(m, l0, ys)
	a = m.M
	eH = aeE
	goto jF
jG:
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(oG)+12))
	yu = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < yu {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(hl))) = yu + 1
j6:
	yv = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < yv {
		goto j7
	}
	*(*int32)(unsafe.Add(a, uint32(oH))) = yv + 1
j7:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oH
	oJ = 2
	yw = *(*int32)(unsafe.Add(a, uint32(oI)))
	if 1073741823 < yw {
		kx = b
		b5 = hl
		ky = oJ
		goto aL
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = yx
	if yx != 0 {
		kx = b
		b5 = hl
		ky = oJ
		goto aL
	}
	m.Env.X_Py_Dealloc(m, oI)
	a = m.M
	kx = b
	b5 = hl
	ky = oJ
	goto aL
jH:
	yF = 0
	yG = m.Env.PyObject_IsTrue(m, aV)
	a = m.M
	if yF <= yG {
		yH = yG
		goto jI
	}
	hm = 0
	I = aV
	J = hm
	K = oF
	L = hm
	N = hm
	O = hm
	P = hm
	Q = yF
	goto d
jJ:
	aeR = m.Env.PyObject_GetAttr(m, l0, yK)
	a = m.M
	eI = aeR
	goto jK
jL:
	aeS = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	aeT = m.G12
	if aeS == aeT {
		goto j8
	}
	ho = bk
	yQ = b + 4
	yR = -2147483647
j9:
	aeU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = aeU
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	yS = 0
	cV = Fn11494(m, ho, yQ, yR, yS)
	a = m.M
	aeV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11476(m, aeV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = yS
	yT = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < yT {
		goto cv
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = yU
	if yU != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
cv:
	yV = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < yV {
		goto cw
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = yW
	if yW != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
cw:
	if cV == 0 {
		vY = kA
		goto aB
	}
	aeW = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(aeW)+uint32(_consts[25])))
	aeX = *(*int32)(unsafe.Add(a, uint32(c)))
	yY = *(*int32)(unsafe.Add(a, uint32(aeX)+76))
	if yY == 0 {
		goto ka
	}
	aeY = m.T0[yY].(func(*base.Module, int32, int32, int32) int32)(m, l0, yX, cV)
	a = m.M
	yZ = aeY
kb:
	y0 = 0
	if yZ < y0 {
		oO = cV
		oP = kA
		oQ = y0
		goto aK
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < y1 {
		goto h
	}
	y2 = y1 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = y2
	if y2 != 0 {
		goto h
	}
	kB = cV
	goto R
j8:
	oM = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	yM = *(*int32)(unsafe.Add(a, uint32(oM)))
	if 1073741823 < yM {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(oM))) = yM + 1
kc:
	yN = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < yN {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(oN))) = yN + 1
kd:
	yO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < yO {
		goto cx
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = yP
	if yP != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cx:
	ho = oN
	yQ = b
	yR = 2
	goto j9
ka:
	aeZ = m.Env.PyObject_SetAttr(m, l0, yX, cV)
	a = m.M
	yZ = aeZ
	goto kb
i2:
	ae3 = m.Env.PyObject_SetAttr(m, l0, y3, oR)
	a = m.M
	y5 = ae3
	goto i3
i4:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y7 = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < y7 {
		goto cy
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = y8
	if y8 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
cy:
	y9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y9
	ae4 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(ae4)+uint32(_consts[33])))
	ae5 = *(*int32)(unsafe.Add(a, uint32(c)))
	zb = *(*int32)(unsafe.Add(a, uint32(ae5)+76))
	if zb == y9 {
		goto ke
	}
	ae6 = m.G18
	ae7 = m.T0[zb].(func(*base.Module, int32, int32, int32) int32)(m, l0, za, ae6)
	a = m.M
	zc = ae7
kf:
	zd = 0
	if zd <= zc {
		goto h
	}
	aK = zd
	aL = 588
	goto k
ke:
	ae8 = m.G18
	ae9 = m.Env.PyObject_SetAttr(m, l0, za, ae8)
	a = m.M
	zc = ae9
	goto kf
iG:
	afd = m.Env.PyObject_GetAttr(m, l0, ze)
	a = m.M
	b6 = afd
	goto iH
iI:
	zi = m.Env.PyErr_Occurred(m)
	a = m.M
	if zi == 0 {
		goto kg
	}
	afg = m.G22
	afh = *(*int32)(unsafe.Add(a, uint32(afg)))
	afi = m.Env.PyErr_GivenExceptionMatches(m, zi, afh)
	a = m.M
	if afi == 0 {
		be = b6
		bf = kC
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kg:
	zj = Fn11510(m, oT)
	a = m.M
	if zj == 0 {
		be = b6
		bf = kC
		goto j
	}
	eM = zj
	goto bY
iM:
	afy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(afy)+uint32(_consts[25])))
	afz = *(*int32)(unsafe.Add(a, uint32(c)))
	zA = *(*int32)(unsafe.Add(a, uint32(afz)+72))
	if zA == 0 {
		goto kh
	}
	afA = m.T0[zA].(func(*base.Module, int32, int32) int32)(m, l0, zz)
	a = m.M
	b7 = afA
ki:
	eO = 604
	if b7 == 0 {
		nR = eO
		goto P
	}
	zB = m.G1
	afC = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[23])))
	oV = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[40])))
	afD = *(*int32)(unsafe.Add(a, uint32(oV)+12))
	hs = m.Env.X_PyDict_GetItem_KnownHash(m, afC, oV, afD)
	a = m.M
	if hs == 0 {
		goto kj
	}
	zC = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < zC {
		eP = hs
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(hs))) = zC + 1
	eP = hs
cz:
	zF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < zF {
		goto cA
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = zG
	if zG != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cA:
	zH = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < zH {
		goto cB
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = zI
	if zI != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
cB:
	if b7 == eP {
		goto cC
	}
	afH = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(afH)+uint32(_consts[25])))
	afI = *(*int32)(unsafe.Add(a, uint32(c)))
	zK = *(*int32)(unsafe.Add(a, uint32(afI)+72))
	if zK == 0 {
		goto kk
	}
	afJ = m.T0[zK].(func(*base.Module, int32, int32) int32)(m, l0, zJ)
	a = m.M
	b8 = afJ
kl:
	if b8 == 0 {
		nR = eO
		goto P
	}
	zL = m.G1
	afL = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[23])))
	oW = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[41])))
	afM = *(*int32)(unsafe.Add(a, uint32(oW)+12))
	ht = m.Env.X_PyDict_GetItem_KnownHash(m, afL, oW, afM)
	a = m.M
	if ht == 0 {
		goto km
	}
	zM = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < zM {
		bl = ht
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ht))) = zM + 1
	bl = ht
cD:
	afQ = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(afQ)+uint32(_consts[40])))
	afR = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	zQ = *(*int32)(unsafe.Add(a, uint32(afR)+72))
	if zQ == 0 {
		goto kn
	}
	afS = m.T0[zQ].(func(*base.Module, int32, int32) int32)(m, bl, zP)
	a = m.M
	eQ = afS
ko:
	if eQ != 0 {
		goto kp
	}
	hu = 0
	aM = b8
	aN = bl
	aO = hu
	aP = eO
	aQ = hu
	aR = hu
	aS = hu
	aT = hu
	goto l
iK:
	afm = m.Env.PyObject_GetAttr(m, l0, zo)
	a = m.M
	eN = afm
	goto iL
iN:
	afs = m.Env.PyObject_GetAttr(m, l0, zs)
	a = m.M
	cW = afs
	goto iO
iP:
	zx = m.Env.PyErr_Occurred(m)
	a = m.M
	if zx == 0 {
		goto kq
	}
	afv = m.G22
	afw = *(*int32)(unsafe.Add(a, uint32(afv)))
	afx = m.Env.PyErr_GivenExceptionMatches(m, zx, afw)
	a = m.M
	if afx == 0 {
		goto bE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kq:
	zy = Fn11510(m, oU)
	a = m.M
	if zy != 0 {
		g7 = zy
		goto aC
	}
	goto bE
kh:
	afB = m.Env.PyObject_GetAttr(m, l0, zz)
	a = m.M
	b7 = afB
	goto ki
kj:
	zD = m.Env.PyErr_Occurred(m)
	a = m.M
	if zD == 0 {
		goto kr
	}
	afE = m.G22
	afF = *(*int32)(unsafe.Add(a, uint32(afE)))
	afG = m.Env.PyErr_GivenExceptionMatches(m, zD, afF)
	a = m.M
	if afG == 0 {
		be = b7
		bf = eO
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kr:
	zE = Fn11510(m, oV)
	a = m.M
	if zE == 0 {
		be = b7
		bf = eO
		goto j
	}
	eP = zE
	goto cz
ks:
	z0 = m.G1
	afU = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[23])))
	oX = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[42])))
	afV = *(*int32)(unsafe.Add(a, uint32(oX)+12))
	hv = m.Env.X_PyDict_GetItem_KnownHash(m, afU, oX, afV)
	a = m.M
	if hv == 0 {
		goto kt
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < z1 {
		aW = hv
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(hv))) = z1 + 1
	aW = hv
cE:
	afZ = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(afZ)+uint32(_consts[25])))
	af0 = *(*int32)(unsafe.Add(a, uint32(c)))
	z5 = *(*int32)(unsafe.Add(a, uint32(af0)+72))
	if z5 == 0 {
		goto ku
	}
	af1 = m.T0[z5].(func(*base.Module, int32, int32) int32)(m, l0, z4)
	a = m.M
	oY = af1
kv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oY
	z6 = 607
	if oY == 0 {
		be = aW
		bf = z6
		goto j
	}
	af3 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	af4 = m.G12
	if af3 == af4 {
		goto kw
	}
	eR = 0
	Ab = b + 4
	hw = aW
	Ac = -2147483647
kx:
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	af5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af5
	Ad = 0
	aX = Fn11494(m, hw, Ab, Ac, Ad)
	a = m.M
	if eR == Ad {
		goto aN
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < Ae {
		goto aN
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = Af
	if Af != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
aN:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ag = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < Ag {
		goto cF
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(o1))) = Ah
	if Ah != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
cF:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kD
	Ai = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < Ai {
		goto cG
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = Aj
	if Aj != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
cG:
	if aX == 0 {
		abg = z6
		abh = kD
		goto bH
	}
	af6 = m.G18
	if aX == af6 {
		goto cH
	}
	af7 = m.G17
	if aX == af7 {
		goto cH
	}
	af8 = m.G5
	if aX != af8 {
		goto ky
	}
cH:
	af9 = m.G18
	Am = base.B2i32(aX == af9)
kz:
	An = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < An {
		goto cI
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = Ao
	if Ao != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cI:
	if Am == 0 {
		goto kA
	}
	Ap = m.G5
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	if 1073741823 < Aq {
		aq = b
		ar = Ap
		goto g
	}
	Ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ar))) = Aq + 1
	aq = b
	ar = Ar
	goto g
cC:
	zX = m.G5
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	if 1073741823 < zY {
		aq = b
		ar = zX
		goto g
	}
	zZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(zZ))) = zY + 1
	aq = b
	ar = zZ
	goto g
kk:
	afK = m.Env.PyObject_GetAttr(m, l0, zJ)
	a = m.M
	b8 = afK
	goto kl
km:
	zN = m.Env.PyErr_Occurred(m)
	a = m.M
	if zN == 0 {
		goto kB
	}
	afN = m.G22
	afO = *(*int32)(unsafe.Add(a, uint32(afN)))
	afP = m.Env.PyErr_GivenExceptionMatches(m, zN, afO)
	a = m.M
	if afP == 0 {
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kB:
	zO = Fn11510(m, oW)
	a = m.M
	if zO == 0 {
		goto bF
	}
	bl = zO
	goto cD
kn:
	afT = m.Env.PyObject_GetAttr(m, bl, zP)
	a = m.M
	eQ = afT
	goto ko
kp:
	zR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < zR {
		goto cJ
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = zS
	if zS != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cJ:
	zT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < zT {
		goto cK
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = zU
	if zU != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cK:
	zV = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < zV {
		goto cL
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = zW
	if zW != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
cL:
	if b8 != eQ {
		goto ks
	}
	goto cC
kt:
	z2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if z2 == 0 {
		goto kC
	}
	afW = m.G22
	afX = *(*int32)(unsafe.Add(a, uint32(afW)))
	afY = m.Env.PyErr_GivenExceptionMatches(m, z2, afX)
	a = m.M
	if afY == 0 {
		goto bG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kC:
	z3 = Fn11510(m, oX)
	a = m.M
	if z3 == 0 {
		goto bG
	}
	aW = z3
	goto cE
ku:
	af2 = m.Env.PyObject_GetAttr(m, l0, z4)
	a = m.M
	oY = af2
	goto kv
kw:
	oZ = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	o0 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	z7 = *(*int32)(unsafe.Add(a, uint32(o0)))
	if 1073741823 < z7 {
		goto kD
	}
	*(*int32)(unsafe.Add(a, uint32(o0))) = z7 + 1
kD:
	z8 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < z8 {
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(oZ))) = z8 + 1
kE:
	z9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < z9 {
		goto cM
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = Aa
	if Aa != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cM:
	eR = o0
	Ab = b
	hw = oZ
	Ac = 2
	goto kx
ky:
	Ak = 0
	Al = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if Ak <= Al {
		Am = Al
		goto kz
	}
	vU = 607
	vV = aX
	vW = Ak
	goto aD
kA:
	aga = m.G1
	agb = *(*int32)(unsafe.Add(a, uint32(aga)+uint32(_consts[43])))
	As = Fn11493(m, agb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = As
	o2 = 609
	if As == 0 {
		bc = o2
		bd = kD
		goto m
	}
	agc = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(agc)+uint32(_consts[25])))
	agd = *(*int32)(unsafe.Add(a, uint32(c)))
	Au = *(*int32)(unsafe.Add(a, uint32(agd)+72))
	if Au == 0 {
		goto kF
	}
	age = m.T0[Au].(func(*base.Module, int32, int32) int32)(m, l0, At)
	a = m.M
	eS = age
kG:
	if eS == 0 {
		bc = o2
		bd = kD
		goto m
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agg = *(*int32)(unsafe.Add(a, uint32(o3)+4))
	agh = m.G12
	if agg == agh {
		goto kH
	}
	kE = b + 4
	hy = 0
	kF = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	agi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aY = Fn11494(m, agi, kE, kF, 0)
	a = m.M
	Fn11476(m, hy)
	a = m.M
	Az = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < Az {
		goto cN
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = AA
	if AA != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
cN:
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	AB = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < AB {
		goto cO
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(o7))) = AC
	if AC != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, o7)
	a = m.M
cO:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	if aY == am {
		y = b
		o = am
		p = am
		q = am
		A = o2
		r = am
		B = am
		s = am
		t = am
		u = am
		C = am
		D = am
		E = am
		F = am
		goto c
	}
	agj = m.G18
	if aY == agj {
		goto cP
	}
	agk = m.G17
	if aY == agk {
		goto cP
	}
	agl = m.G5
	if aY != agl {
		goto kI
	}
cP:
	agm = m.G18
	AF = base.B2i32(aY == agm)
kJ:
	AG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < AG {
		goto cQ
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = AH
	if AH != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cQ:
	if AF == 0 {
		goto kK
	}
	AI = m.G5
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	if 1073741823 < AJ {
		aq = b
		ar = AI
		goto g
	}
	AK = m.G5
	*(*int32)(unsafe.Add(a, uint32(AK))) = AJ + 1
	aq = b
	ar = AK
	goto g
kF:
	agf = m.Env.PyObject_GetAttr(m, l0, At)
	a = m.M
	eS = agf
	goto kG
kH:
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(o3)+12))
	Av = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < Av {
		goto kL
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = Av + 1
kL:
	Aw = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < Aw {
		goto kM
	}
	*(*int32)(unsafe.Add(a, uint32(o4))) = Aw + 1
kM:
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o4
	o6 = 2
	Ax = *(*int32)(unsafe.Add(a, uint32(o5)))
	if 1073741823 < Ax {
		kE = b
		hy = hx
		kF = o6
		goto aO
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = Ay
	if Ay != 0 {
		kE = b
		hy = hx
		kF = o6
		goto aO
	}
	m.Env.X_Py_Dealloc(m, o5)
	a = m.M
	kE = b
	hy = hx
	kF = o6
	goto aO
kI:
	AD = 0
	AE = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	if AD <= AE {
		AF = AE
		goto kJ
	}
	vU = 609
	vV = aY
	vW = AD
	goto aD
kK:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kG
	o8 = 612
	agn = m.G1
	ago = *(*int32)(unsafe.Add(a, uint32(agn)+uint32(_consts[44])))
	bm = Fn11493(m, ago)
	a = m.M
	if bm == kG {
		be = kG
		bf = o8
		goto j
	}
	agp = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(agp)+uint32(_consts[25])))
	agq = *(*int32)(unsafe.Add(a, uint32(c)))
	AM = *(*int32)(unsafe.Add(a, uint32(agq)+72))
	if AM == 0 {
		goto kN
	}
	agr = m.T0[AM].(func(*base.Module, int32, int32) int32)(m, l0, AL)
	a = m.M
	eT = agr
kO:
	if eT != 0 {
		goto kP
	}
	hz = 0
	aM = bm
	aN = kG
	aO = hz
	aP = o8
	aQ = hz
	aR = hz
	aS = hz
	aT = hz
	goto l
kN:
	ags = m.Env.PyObject_GetAttr(m, l0, AL)
	a = m.M
	eT = ags
	goto kO
kP:
	agt = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	agu = m.G12
	if agt == agu {
		goto kQ
	}
	hA = bm
	AR = b + 4
	AS = -2147483647
kR:
	agv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = agv
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eT
	AT = 0
	aZ = Fn11494(m, hA, AR, AS, AT)
	a = m.M
	agw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11476(m, agw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = AT
	AU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < AU {
		goto cR
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = AV
	if AV != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
cR:
	AW = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < AW {
		goto cS
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = AX
	if AX != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
cS:
	kH = 0
	if aZ == kH {
		abg = o8
		abh = kH
		goto bH
	}
	agx = m.G18
	if aZ == agx {
		goto cT
	}
	agy = m.G17
	if aZ == agy {
		goto cT
	}
	agz = m.G5
	if aZ != agz {
		goto kS
	}
cT:
	agA = m.G18
	A0 = base.B2i32(aZ == agA)
kT:
	A1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < A1 {
		goto cU
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = A2
	if A2 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cU:
	if A0 == 0 {
		goto kU
	}
	agB = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(agB)+uint32(_consts[45])))
	agC = *(*int32)(unsafe.Add(a, uint32(c)))
	A4 = *(*int32)(unsafe.Add(a, uint32(agC)+76))
	if A4 == 0 {
		goto kV
	}
	agD = m.G18
	agE = m.T0[A4].(func(*base.Module, int32, int32, int32) int32)(m, l0, A3, agD)
	a = m.M
	A5 = agE
kW:
	pb = 0
	if pb <= A5 {
		goto kX
	}
	cN = 0
	cO = 613
	cP = pb
	goto t
kQ:
	o9 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	AN = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < AN {
		goto kY
	}
	*(*int32)(unsafe.Add(a, uint32(o9))) = AN + 1
kY:
	AO = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < AO {
		goto kZ
	}
	*(*int32)(unsafe.Add(a, uint32(pa))) = AO + 1
kZ:
	AP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < AP {
		goto cV
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = AQ
	if AQ != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cV:
	hA = pa
	AR = b
	AS = 2
	goto kR
kS:
	AY = 0
	AZ = m.Env.PyObject_IsTrue(m, aZ)
	a = m.M
	if AY <= AZ {
		A0 = AZ
		goto kT
	}
	vU = 612
	vV = aZ
	vW = AY
	goto aD
kU:
	ag8 = m.G1
	ag9 = *(*int32)(unsafe.Add(a, uint32(ag8)+uint32(_consts[46])))
	BL = Fn11493(m, ag9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BL
	pk = 623
	if BL == 0 {
		bc = pk
		bd = kH
		goto m
	}
	aha = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(aha)+uint32(_consts[25])))
	ahb = *(*int32)(unsafe.Add(a, uint32(c)))
	BN = *(*int32)(unsafe.Add(a, uint32(ahb)+72))
	if BN == 0 {
		goto k0
	}
	ahc = m.T0[BN].(func(*base.Module, int32, int32) int32)(m, l0, BM)
	a = m.M
	eY = ahc
k1:
	if eY == 0 {
		bc = pk
		bd = kH
		goto m
	}
	pl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahe = *(*int32)(unsafe.Add(a, uint32(pl)+4))
	ahf = m.G12
	if ahe == ahf {
		goto k2
	}
	kJ = b + 4
	hG = 0
	kK = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b))) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eY
	ahg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = Fn11494(m, ahg, kJ, kK, 0)
	a = m.M
	Fn11476(m, hG)
	a = m.M
	BS = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < BS {
		goto cW
	}
	BT = BS + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = BT
	if BT != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
cW:
	pp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	BU = *(*int32)(unsafe.Add(a, uint32(pp)))
	if 1073741823 < BU {
		goto cX
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(pp))) = BV
	if BV != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, pp)
	a = m.M
cX:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hH
	if d != 0 {
		goto k3
	}
	b9 = 0
	abI = b9
	abJ = b9
	abK = b9
	abL = pk
	abM = b9
	abN = b9
	abO = b9
	abP = b9
	abQ = b9
	abR = hH
	goto ix
kV:
	agF = m.G18
	agG = m.Env.PyObject_SetAttr(m, l0, A3, agF)
	a = m.M
	A5 = agG
	goto kW
kX:
	agH = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(agH)+uint32(_consts[25])))
	agI = *(*int32)(unsafe.Add(a, uint32(c)))
	A7 = *(*int32)(unsafe.Add(a, uint32(agI)+72))
	if A7 == 0 {
		goto k4
	}
	agJ = m.T0[A7].(func(*base.Module, int32, int32) int32)(m, l0, A6)
	a = m.M
	cX = agJ
k5:
	if cX != 0 {
		goto k6
	}
	cN = 0
	cO = 615
	cP = pb
	goto t
k4:
	agK = m.Env.PyObject_GetAttr(m, l0, A6)
	a = m.M
	cX = agK
	goto k5
k6:
	agL = m.G1
	agM = *(*int32)(unsafe.Add(a, uint32(agL)+uint32(_consts[47])))
	hB = Fn11493(m, agM)
	a = m.M
	if hB == 0 {
		aby = 615
		abz = 0
		abA = cX
		goto bA
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < A8 {
		goto cY
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = A9
	if A9 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
cY:
	Ba = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < Ba {
		goto cZ
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = Bb
	if Bb != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
cZ:
	if cX != hB {
		goto k7
	}
	Bc = 616
	agN = m.G1
	agO = *(*int32)(unsafe.Add(a, uint32(agN)+uint32(_consts[28])))
	cY = Fn11493(m, agO)
	a = m.M
	if cY == 0 {
		vY = Bc
		goto aB
	}
	agP = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(agP)+uint32(_consts[25])))
	agQ = *(*int32)(unsafe.Add(a, uint32(c)))
	Be = *(*int32)(unsafe.Add(a, uint32(agQ)+76))
	if Be == 0 {
		goto k8
	}
	agR = m.T0[Be].(func(*base.Module, int32, int32, int32) int32)(m, l0, Bd, cY)
	a = m.M
	Bf = agR
k9:
	Bg = 0
	if Bg <= Bf {
		goto la
	}
	eU = 0
	jT = cY
	jU = eU
	jV = eU
	jW = Bc
	jX = eU
	jY = eU
	jZ = eU
	j0 = eU
	j1 = Bg
	goto I
L:
	BF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < BF {
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = BF + 1
lb:
	pj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pj
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	ag6 = m.G1
	ag7 = *(*int32)(unsafe.Add(a, uint32(ag6)+uint32(_consts[48])))
	kI = m.Env.PyObject_VectorcallMethod(m, ag7, b, int32(-2147483647), pj)
	a = m.M
	Fn11476(m, l0)
	a = m.M
	if kI != 0 {
		goto lc
	}
	cN = 0
	cO = 620
	cP = pj
	goto t
c0:
	m.Env.X_Py_Dealloc(m, BE)
	a = m.M
	goto L
k7:
	pc = 0
	hC = 618
	agT = m.G1
	agU = *(*int32)(unsafe.Add(a, uint32(agT)+uint32(_consts[49])))
	bn = Fn11493(m, agU)
	a = m.M
	if bn == pc {
		bc = hC
		bd = pc
		goto m
	}
	agV = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(agV)+uint32(_consts[25])))
	agW = *(*int32)(unsafe.Add(a, uint32(c)))
	Bk = *(*int32)(unsafe.Add(a, uint32(agW)+72))
	if Bk == 0 {
		goto ld
	}
	agX = m.T0[Bk].(func(*base.Module, int32, int32) int32)(m, l0, Bj)
	a = m.M
	pd = agX
le:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pd
	if pd != 0 {
		goto lf
	}
	eV = 0
	ek = eV
	el = bn
	em = eV
	en = hC
	eo = eV
	ep = pc
	eq = eV
	er = eV
	es = eV
	goto w
k8:
	agS = m.Env.PyObject_SetAttr(m, l0, Bd, cY)
	a = m.M
	Bf = agS
	goto k9
la:
	Bh = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < Bh {
		goto L
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = Bi
	if Bi == 0 {
		BE = cY
		goto c0
	}
	goto L
ld:
	agY = m.Env.PyObject_GetAttr(m, l0, Bj)
	a = m.M
	pd = agY
	goto le
lf:
	agZ = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ag0 = m.G12
	if agZ == ag0 {
		goto lg
	}
	hD = bn
	Bp = b + 4
	pg = 0
	Bq = -2147483647
lh:
	*(*int32)(unsafe.Add(a, uint32(b))) = pg
	ag1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag1
	eW = Fn11494(m, hD, Bp, Bq, 0)
	a = m.M
	Fn11476(m, pg)
	a = m.M
	ph = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Br = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < Br {
		goto c1
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(ph))) = Bs
	if Bs != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, ph)
	a = m.M
c1:
	Bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Bt
	Bu = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < Bu {
		goto c2
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = Bv
	if Bv != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
c2:
	if eW == 0 {
		bc = hC
		bd = Bt
		goto m
	}
	pi = 0
	cZ = Fn11635(m, eW, pi, pi)
	a = m.M
	if cZ != 0 {
		goto li
	}
	eX = 0
	ek = eW
	el = eX
	em = eX
	en = hC
	eo = eX
	ep = pi
	eq = eX
	er = eX
	es = eX
	goto w
lg:
	pe = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	pf = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Bl = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < Bl {
		goto lj
	}
	*(*int32)(unsafe.Add(a, uint32(pf))) = Bl + 1
lj:
	Bm = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < Bm {
		goto lk
	}
	*(*int32)(unsafe.Add(a, uint32(pe))) = Bm + 1
lk:
	Bn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Bn {
		goto c3
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Bo
	if Bo != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
c3:
	hD = pe
	Bp = b
	pg = pf
	Bq = 2
	goto lh
li:
	Bw = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Bw {
		goto c4
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Bx
	if Bx != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
c4:
	ag2 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(ag2)+uint32(_consts[25])))
	ag3 = *(*int32)(unsafe.Add(a, uint32(c)))
	Bz = *(*int32)(unsafe.Add(a, uint32(ag3)+76))
	if Bz == 0 {
		goto ll
	}
	ag4 = m.T0[Bz].(func(*base.Module, int32, int32, int32) int32)(m, l0, By, cZ)
	a = m.M
	BA = ag4
lm:
	BB = 0
	if BB <= BA {
		goto ln
	}
	hE = 0
	I = cZ
	J = hE
	K = hC
	L = hE
	N = hE
	O = hE
	P = hE
	Q = BB
	goto d
ll:
	ag5 = m.Env.PyObject_SetAttr(m, l0, By, cZ)
	a = m.M
	BA = ag5
	goto lm
ln:
	BC = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < BC {
		goto L
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = BD
	if BD != 0 {
		goto L
	}
	BE = cZ
	goto c0
lc:
	BG = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < BG {
		goto c5
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = BH
	if BH != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
c5:
	BI = m.G5
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	if 1073741823 < BJ {
		aq = b
		ar = BI
		goto g
	}
	BK = m.G5
	*(*int32)(unsafe.Add(a, uint32(BK))) = BJ + 1
	aq = b
	ar = BK
	goto g
k0:
	ahd = m.Env.PyObject_GetAttr(m, l0, BM)
	a = m.M
	eY = ahd
	goto k1
k2:
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(pl)+12))
	BO = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < BO {
		goto lo
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = BO + 1
lo:
	BP = *(*int32)(unsafe.Add(a, uint32(pm)))
	if 1073741823 < BP {
		goto lp
	}
	*(*int32)(unsafe.Add(a, uint32(pm))) = BP + 1
lp:
	pn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pm
	po = 2
	BQ = *(*int32)(unsafe.Add(a, uint32(pn)))
	if 1073741823 < BQ {
		kJ = b
		hG = hF
		kK = po
		goto aP
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(pn))) = BR
	if BR != 0 {
		kJ = b
		hG = hF
		kK = po
		goto aP
	}
	m.Env.X_Py_Dealloc(m, pn)
	a = m.M
	kJ = b
	hG = hF
	kK = po
	goto aP
k3:
	kL = 625
	ahh = m.G1
	ahi = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[50])))
	hI = Fn11493(m, ahi)
	a = m.M
	if hI == 0 {
		vQ = kL
		vR = hH
		goto aE
	}
	BW = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < BW {
		goto c6
	}
	BX = BW + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = BX
	if BX != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
c6:
	if d == hI {
		goto lq
	}
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pq
	ahj = m.G1
	ahk = *(*int32)(unsafe.Add(a, uint32(ahj)+uint32(_consts[51])))
	ca = Fn11493(m, ahk)
	a = m.M
	if ca == pq {
		vO = kL
		vP = pq
		goto aF
	}
	ahl = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	ahm = m.G12
	if ahl == ahm {
		goto lr
	}
	B2 = b + 4
	B3 = -2147483647
	hJ = ca
ls:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	ahn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = ahn
	kM = 0
	a0 = Fn11494(m, hJ, B2, B3, kM)
	a = m.M
	aho = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11476(m, aho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kM
	B4 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < B4 {
		goto c7
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = B5
	if B5 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
c7:
	if a0 == 0 {
		vO = kL
		vP = kM
		goto aF
	}
	ahp = m.G18
	if a0 == ahp {
		goto c8
	}
	ahq = m.G17
	if a0 == ahq {
		goto c8
	}
	ahr = m.G5
	if a0 != ahr {
		goto lt
	}
c8:
	ahs = m.G18
	B7 = base.B2i32(a0 == ahs)
lu:
	B8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < B8 {
		goto c9
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = B9
	if B9 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
c9:
	if B7 == 0 {
		goto lv
	}
lq:
	aht = m.G1
	ahu = *(*int32)(unsafe.Add(a, uint32(aht)+uint32(_consts[49])))
	Ca = Fn11493(m, ahu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ca
	hL = 626
	if Ca == 0 {
		ef = hL
		eg = hH
		goto u
	}
	ahv = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(ahv)+uint32(_consts[25])))
	ahw = *(*int32)(unsafe.Add(a, uint32(c)))
	Cc = *(*int32)(unsafe.Add(a, uint32(ahw)+72))
	if Cc == 0 {
		goto lw
	}
	ahx = m.T0[Cc].(func(*base.Module, int32, int32) int32)(m, l0, Cb)
	a = m.M
	eZ = ahx
lx:
	if eZ == 0 {
		ef = hL
		eg = hH
		goto u
	}
	pt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahz = *(*int32)(unsafe.Add(a, uint32(pt)+4))
	ahA = m.G12
	if ahz == ahA {
		goto ly
	}
	hN = 0
	kN = b + 4
	kO = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	ahB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e0 = Fn11494(m, ahB, kN, kO, 0)
	a = m.M
	Fn11476(m, hN)
	a = m.M
	Ch = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Ch {
		goto da
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Ci
	if Ci != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
da:
	px = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Cj = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < Cj {
		goto db
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(px))) = Ck
	if Ck != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, px)
	a = m.M
db:
	Cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Cl
	if e0 == Cl {
		aI = hL
		goto i
	}
	Cm = 0
	Cn = Fn11635(m, e0, Cm, Cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Cn
	if Cn != 0 {
		goto lz
	}
	hO = 0
	I = e0
	J = hO
	K = hL
	L = hO
	N = hO
	O = hO
	P = hO
	Q = d
	goto d
dc:
	Fn11476(m, ZY)
	a = m.M
	vm = b
	vn = ZK
	vo = ZL
	vp = ZM
	vq = ZN
	vr = ZO
	vs = ZP
	vt = ZQ
	vu = ZR
	vv = ZS
	vw = ZT
	vx = ZU
	vy = ZV
	vz = ZW
	vA = ZX
	vB = d
	goto bX
dd:
	uB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Xa = *(*int32)(unsafe.Add(a, uint32(uB)))
	if 1073741823 < Xa {
		goto de
	}
	Xb = Xa + -1
	*(*int32)(unsafe.Add(a, uint32(uB))) = Xb
	if Xb != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, uB)
	a = m.M
de:
	Xc = b + 4
	Xd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Xd
	cv = W9
	cw = Xd
df:
	if uA != 0 {
		goto lA
	}
	avy = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	avz = m.G14
	Xe = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if avy != avz {
		goto lB
	}
	if Xe <= cv {
		goto S
	}
	avA = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	uC = *(*int32)(unsafe.Add(a, uint32(avA+cv<<2)))
	Xf = *(*int32)(unsafe.Add(a, uint32(uC)))
	if Xf < 1073741824 {
		uE = uC
		Xh = Xf
		goto dg
	}
	nd = uC
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nd
	aH = nd
	ve = cv + 1
lC:
	Fn11476(m, cw)
	a = m.M
	vf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vf
	awN = m.G1
	awO = *(*int32)(unsafe.Add(a, uint32(awN)+uint32(_consts[52])))
	cB = Fn11493(m, awO)
	a = m.M
	if cB == vf {
		Z5 = vf
		goto bT
	}
	awP = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	awQ = m.G12
	if awP == awQ {
		goto lD
	}
	jI = cB
	vi = 0
	Y5 = -2147483647
	Y6 = Xc
lE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(b))) = vi
	awR = Fn11494(m, jI, Y6, Y5, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = awR
	Fn11476(m, vi)
	a = m.M
	Y7 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < Y7 {
		goto di
	}
	Y8 = Y7 + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = Y8
	if Y8 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
di:
	jJ = 0
	ea = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ea == jJ {
		Z5 = jJ
		goto bT
	}
	awS = m.G18
	if ea == awS {
		goto dj
	}
	awT = m.G17
	if ea == awT {
		goto dj
	}
	awU = m.G5
	if ea != awU {
		goto lF
	}
dj:
	awV = m.G18
	nn = ea
	Zb = base.B2i32(ea != awV)
lG:
	Zc = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < Zc {
		goto dk
	}
	Zd = Zc + -1
	*(*int32)(unsafe.Add(a, uint32(nn))) = Zd
	if Zd != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, nn)
	a = m.M
dk:
	Ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ze
	if Zb == Ze {
		goto aR
	}
	awX = m.G1
	awY = *(*int32)(unsafe.Add(a, uint32(awX)+uint32(_consts[28])))
	gF = Fn11493(m, awY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gF
	if gF != 0 {
		goto lH
	}
	gG = 645
	gH = jJ
	goto z
dl:
	W8 = 0
	j2 = b
	j3 = WX
	j4 = WY
	j5 = WZ
	j6 = W0
	j7 = W1
	j8 = W2
	j9 = W3
	ka = W4
	kb = W5
	kc = W6
	kd = W7
	ke = W8
	kf = W8
	kg = d
	goto aA
dm:
	WX = WN
	WY = WO
	WZ = WP
	W0 = WQ
	W1 = WR
	W2 = WS
	W3 = WT
	W4 = WU
	W5 = WV
	W6 = WW
	W7 = 0
	goto dl
dn:
	WN = WE
	WO = WF
	WP = WG
	WQ = WH
	WR = WI
	WS = 0
	WT = WJ
	WU = WK
	WV = WL
	WW = WM
	goto dm
do:
	WE = 0
	WF = Ww
	WG = Wx
	WH = Wy
	WI = Wz
	WJ = WA
	WK = WB
	WL = WC
	WM = WD
	goto dn
dp:
	Wv = 0
	Ww = Wv
	Wx = Wp
	Wy = Wq
	Wz = Wr
	WA = Ws
	WB = Wt
	WC = Wv
	WD = Wu
	goto do
dq:
	uz = 0
	Wp = uz
	Wq = Wm
	Wr = uz
	Ws = Wn
	Wt = uz
	Wu = Wo
	goto dp
T:
	Wl = 0
	aar = Wl
	aas = nb
	aat = Wl
	aau = nc
	aav = e
	goto bN
aS:
	nb = uy
	nc = 0
	goto T
dr:
	Wk = 0
	y = b
	o = Wb
	p = Wc
	q = Wd
	A = We
	r = Wf
	B = Wk
	s = Wg
	t = Wh
	u = Wi
	C = e
	D = Wj
	E = Wk
	F = d
	goto c
ds:
	d8 = 0
	Wb = d8
	Wc = d8
	Wd = d8
	We = V9
	Wf = d8
	Wg = d8
	Wh = d8
	Wi = d8
	Wj = Wa
	goto dr
dt:
	WX = mX
	WY = V3
	WZ = V4
	W0 = 675
	W1 = V5
	W2 = 0
	W3 = V6
	W4 = V7
	W5 = V8
	W6 = l0
	W7 = e
	goto dl
aT:
	gA = 0
	V3 = gA
	V4 = gA
	V5 = gA
	V6 = gA
	V7 = gA
	V8 = gA
	goto dt
r:
	V2 = 0
	nV = b
	nW = cs
	nX = ct
	nY = cu
	nZ = V2
	n0 = V2
	n1 = d
	goto bw
o:
	VY = 0
	VZ = m.G5
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)))
	if 1073741823 < V0 {
		cs = VZ
		ct = VY
		cu = e
		goto r
	}
	V1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(V1))) = V0 + 1
	cs = V1
	ct = VY
	cu = e
	goto r
U:
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
	goto o
lI:
	VW = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < VW {
		goto o
	}
	VX = VW + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = VX
	if VX != 0 {
		goto o
	}
	na = cr
	goto U
du:
	jE = 0
	nI = VV
	nJ = jE
	nK = VU
	nL = jE
	nM = jE
	nN = jE
	nO = jE
	nP = e
	goto Q
dv:
	VI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < VI {
		goto dw
	}
	VJ = VI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = VJ
	if VJ != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
dw:
	avo = m.G1
	avp = *(*int32)(unsafe.Add(a, uint32(avo)+uint32(_consts[53])))
	jD = Fn11694(m, b+44, avp)
	a = m.M
	if jD == 0 {
		goto aT
	}
	ut = *(*int32)(unsafe.Add(a, uint32(b)+44))
	VK = *(*int32)(unsafe.Add(a, uint32(ut)))
	if 1073741823 < VK {
		goto dx
	}
	VL = VK + -1
	*(*int32)(unsafe.Add(a, uint32(ut))) = VL
	if VL != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, ut)
	a = m.M
dx:
	VM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = VM
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jD
	avq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = avq
	avr = m.G1
	avs = *(*int32)(unsafe.Add(a, uint32(avr)+uint32(_consts[54])))
	uu = m.Env.PyObject_VectorcallMethod(m, avs, b, int32(-2147483645), VM)
	a = m.M
	Fn11476(m, l0)
	a = m.M
	uv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	VN = *(*int32)(unsafe.Add(a, uint32(uv)))
	if 1073741823 < VN {
		goto dy
	}
	VO = VN + -1
	*(*int32)(unsafe.Add(a, uint32(uv))) = VO
	if VO != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, uv)
	a = m.M
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	VP = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < VP {
		goto dz
	}
	VQ = VP + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = VQ
	if VQ != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
dz:
	uw = 0
	ux = 675
	if uu == uw {
		V9 = ux
		Wa = uw
		goto ds
	}
	cr = m.Env.PyList_New(m, int32(1))
	a = m.M
	if cr != 0 {
		goto lJ
	}
	gz = 0
	Wb = uu
	Wc = gz
	Wd = gz
	We = ux
	Wf = gz
	Wg = gz
	Wh = gz
	Wi = gz
	Wj = uw
	goto dr
dA:
	jC = 0
	nI = az
	nJ = jC
	nK = VH
	nL = jC
	nM = jC
	nN = jC
	nO = jC
	nP = e
	goto Q
M:
	Fn11476(m, jA)
	a = m.M
	VG = 0
	ZK = jo
	ZL = jp
	ZM = jq
	ZN = jr
	ZO = js
	ZP = jt
	ZQ = ju
	ZR = jv
	ZS = jw
	ZT = jx
	ZU = jy
	ZV = jz
	ZW = VG
	ZX = VG
	ZY = jB
	goto dc
dB:
	if TD != 0 {
		goto lK
	}
	TE = 670
	ats = m.G1
	att = *(*int32)(unsafe.Add(a, uint32(ats)+uint32(_consts[28])))
	dW = Fn11493(m, att)
	a = m.M
	if dW == 0 {
		aah = kZ
		aai = TE
		aaj = e
		goto bP
	}
	atu = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(atu)+uint32(_consts[25])))
	atv = *(*int32)(unsafe.Add(a, uint32(c)))
	TG = *(*int32)(unsafe.Add(a, uint32(atv)+76))
	if TG == 0 {
		goto lL
	}
	atw = m.T0[TG].(func(*base.Module, int32, int32, int32) int32)(m, l0, TF, dW)
	a = m.M
	TH = atw
lM:
	if 0 <= TH {
		goto lN
	}
	dX = 0
	bP = b
	bQ = dW
	bR = dX
	bS = dX
	bT = TE
	bU = dX
	bV = dX
	bW = dX
	bX = dX
	bY = dX
	bZ = e
	b0 = d
	goto n
dC:
	tZ = 0
	cD = tZ
	cE = tZ
	cF = Tx
	cG = Ty
	cH = Tz
	cI = TA
	cJ = TB
	cK = TC
	cL = tZ
	cM = d
	goto q
V:
	tY = 0
	Tx = tY
	Ty = mU
	Tz = tY
	TA = f
	TB = mV
	TC = tY
	goto dC
dD:
	Tw = 0
	cD = Tw
	cE = Tw
	cF = Tp
	cG = Tq
	cH = Tr
	cI = Ts
	cJ = Tt
	cK = Tu
	cL = Tv
	cM = d
	goto q
dE:
	tX = 0
	Tp = Tl
	Tq = Tm
	Tr = Tn
	Ts = To
	Tt = tX
	Tu = tX
	Tv = tX
	goto dD
e:
	jo = U
	jp = V
	jq = W
	jr = X
	js = Y
	jt = Z
	ju = aa
	jv = ab
	jw = ac
	jx = ad
	jy = ae
	jz = 0
	jA = af
	jB = ag
	goto M
N:
	Tk = 0
	U = Tk
	V = Tk
	W = i3
	X = i4
	Y = i5
	Z = i6
	aa = i7
	ab = i8
	ac = i9
	ad = ja
	ae = jb
	af = jc
	ag = jd
	goto e
dF:
	i3 = Ta
	i4 = Tb
	i5 = Tc
	i6 = Td
	i7 = Te
	i8 = Tf
	i9 = Tg
	ja = 0
	jb = Th
	jc = Ti
	jd = Tj
	goto N
aU:
	mT = 0
	Ta = tR
	Tb = mT
	Tc = tS
	Td = mT
	Te = tT
	Tf = mT
	Tg = tU
	Th = tV
	Ti = tW
	Tj = mT
	goto dF
dG:
	tQ = 0
	U = S0
	V = S1
	W = S2
	X = tQ
	Y = S3
	Z = tQ
	aa = S4
	ab = tQ
	ac = S5
	ad = S6
	ae = S7
	af = S8
	ag = S9
	goto e
dH:
	mS = 0
	U = SR
	V = mS
	W = SS
	X = mS
	Y = ST
	Z = mS
	aa = SU
	ab = mS
	ac = SV
	ad = SW
	ae = SX
	af = SY
	ag = SZ
	goto e
dI:
	gv = 0
	WN = gv
	WO = gv
	WP = gv
	WQ = SO
	WR = gv
	WS = f
	WT = SP
	WU = gv
	WV = gv
	WW = SQ
	goto dm
B:
	SN = 0
	Tl = SN
	Tm = gt
	Tn = SN
	To = gu
	goto dE
b:
	Sr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Sr {
		goto lO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Sr + 1
lO:
	as8 = m.G1
	Ss = *(*int32)(unsafe.Add(a, uint32(as8)+uint32(_consts[25])))
	as9 = *(*int32)(unsafe.Add(a, uint32(c)))
	St = *(*int32)(unsafe.Add(a, uint32(as9)+72))
	if St == 0 {
		goto lP
	}
	ata = m.T0[St].(func(*base.Module, int32, int32) int32)(m, l0, Ss)
	a = m.M
	dV = ata
lQ:
	i0 = 756
	if dV != 0 {
		goto lR
	}
	i1 = 0
	cD = l0
	cE = i1
	cF = i1
	cG = i0
	cH = aw
	cI = k
	cJ = i1
	cK = i1
	cL = i1
	cM = d
	goto q
dJ:
	m.Env.X_Py_Dealloc(m, Sq)
	a = m.M
	k = Sp
	goto b
W:
	RT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = RT
	asO = m.G1
	asP = *(*int32)(unsafe.Add(a, uint32(asO)+uint32(_consts[49])))
	bJ = Fn11493(m, asP)
	a = m.M
	if bJ != 0 {
		goto lS
	}
	mU = 692
	mV = RT
	goto V
lT:
	ar9 = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(ar9)+uint32(_consts[55])))
	QR = *(*int32)(unsafe.Add(a, uint32(ty)))
	if QR <= 1073741823 {
		goto lU
	}
	iU = ty
lV:
	QS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < QS {
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = QS + 1
lW:
	asc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	asd = m.G12
	if asc == asd {
		goto lX
	}
	dM = f
	iX = 0
	mE = b + 4
	mF = -2147483648
aV:
	QX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = QX
	*(*int32)(unsafe.Add(a, uint32(b))) = iX
	ase = Fn11494(m, dM, mE, mF, QX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ase
	Fn11476(m, iX)
	a = m.M
	QY = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < QY {
		goto dK
	}
	QZ = QY + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = QZ
	if QZ != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
dK:
	mG = 0
	gl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if gl == mG {
		tR = H
		tS = a7
		tT = f
		tU = iU
		tV = T
		tW = mG
		goto aU
	}
	Q0 = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	asf = m.G14
	if Q0 == asf {
		goto lY
	}
	asg = m.G13
	if Q0 != asg {
		goto lZ
	}
lY:
	Q1 = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < Q1 {
		Q2 = 0
		goto l0
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = Q1 + 1
	Q2 = 0
l0:
	ai = gl
	Q4 = 0
	tA = Q2
l1:
	tB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Q5 = *(*int32)(unsafe.Add(a, uint32(tB)))
	if 1073741823 < Q5 {
		goto dL
	}
	Q6 = Q5 + -1
	*(*int32)(unsafe.Add(a, uint32(tB))) = Q6
	if Q6 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, tB)
	a = m.M
dL:
	Q7 = 0
	dN = Q7
	dO = iU
	dP = Q7
	dQ = Q4
	gm = dN
	i = dO
	gn = dP
	bI = dQ
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if tA != 0 {
		goto l2
	}
	asi = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	asj = m.G14
	Q8 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if asi != asj {
		goto l3
	}
	if Q8 <= bI {
		goto X
	}
	ask = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	tC = *(*int32)(unsafe.Add(a, uint32(ask+bI<<2)))
	Q9 = *(*int32)(unsafe.Add(a, uint32(tC)))
	if Q9 < 1073741824 {
		Rb = Q9
		tE = tC
		goto dM
	}
	mJ = tC
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mJ
	mL = bI + 1
	a8 = mJ
l4:
	Fn11476(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Rp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Rp {
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Rp + 1
l5:
	Fn11476(m, gn)
	a = m.M
	asq = m.G1
	asr = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[56])))
	Rq = Fn11693(m, i, asr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Rq
	Rr = 0
	if Rq != 0 {
		goto l6
	}
	mM = 0
	U = Rr
	V = mM
	W = H
	X = mM
	Y = a7
	Z = mM
	aa = f
	ab = mM
	ac = i
	ad = ai
	ae = T
	af = i
	ag = a8
	goto e
dO:
	gk = 0
	Ta = QN
	Tb = gk
	Tc = QO
	Td = gk
	Te = QP
	Tf = gk
	Tg = gk
	Th = QQ
	Ti = gk
	Tj = gk
	goto dF
dP:
	if QJ == 0 {
		goto W
	}
	ar5 = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(ar5)+uint32(_consts[57])))
	ar6 = *(*int32)(unsafe.Add(a, uint32(c)))
	QL = *(*int32)(unsafe.Add(a, uint32(ar6)+72))
	if QL == 0 {
		goto l7
	}
	ar7 = m.T0[QL].(func(*base.Module, int32, int32) int32)(m, l0, QK)
	a = m.M
	H = ar7
l8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	if H != 0 {
		goto l9
	}
	Tl = 0
	Tm = 688
	Tn = aw
	To = f
	goto dE
O:
	tx = 0
	Tx = tx
	Ty = iR
	Tz = tx
	TA = iS
	TB = tx
	TC = iT
	goto dC
dQ:
	if O1 == 0 {
		goto Y
	}
	aqZ = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(aqZ)+uint32(_consts[57])))
	aq0 = *(*int32)(unsafe.Add(a, uint32(c)))
	O3 = *(*int32)(unsafe.Add(a, uint32(aq0)+72))
	if O3 == 0 {
		goto ma
	}
	aq1 = m.T0[O3].(func(*base.Module, int32, int32) int32)(m, l0, O2)
	a = m.M
	G = aq1
mb:
	if G != 0 {
		goto mc
	}
	iR = 698
	iS = l
	iT = 0
	goto O
dR:
	iR = 708
	iS = g
	iT = 0
	goto O
dS:
	ga = 0
	U = ga
	V = a5
	W = ah
	X = ga
	Y = bC
	Z = ga
	aa = g
	ab = ga
	ac = l5
	ad = ga
	ae = R
	af = l8
	ag = ga
	goto e
C:
	O0 = 0
	y = b
	o = f0
	p = f1
	q = f2
	A = f3
	r = f4
	B = f5
	s = f6
	t = f7
	u = f8
	C = O0
	D = f9
	E = O0
	F = d
	goto c
dT:
	if Nn == 0 {
		goto Z
	}
	apV = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(apV)+uint32(_consts[57])))
	apW = *(*int32)(unsafe.Add(a, uint32(c)))
	Np = *(*int32)(unsafe.Add(a, uint32(apW)+72))
	if Np == 0 {
		goto md
	}
	apX = m.T0[Np].(func(*base.Module, int32, int32) int32)(m, l0, No)
	a = m.M
	R = apX
me:
	if R == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	Nq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Nq {
		goto mf
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Nq + 1
mf:
	bC = 709
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		QN = ah
		QO = bC
		QP = g
		QQ = R
		goto dO
	}
	apZ = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(apZ)+uint32(_consts[55])))
	Nr = *(*int32)(unsafe.Add(a, uint32(sz)))
	if Nr <= 1073741823 {
		goto mg
	}
	l5 = sz
mh:
	Ns = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Ns {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Ns + 1
mi:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	ap2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap3 = m.G12
	if ap2 == ap3 {
		goto mj
	}
	iF = 0
	l6 = b + 4
	l7 = -2147483648
aX:
	Nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Nx
	*(*int32)(unsafe.Add(a, uint32(b))) = iF
	ap4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a5 = Fn11494(m, ap4, l6, l7, Nx)
	a = m.M
	Fn11476(m, iF)
	a = m.M
	sD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ny = *(*int32)(unsafe.Add(a, uint32(sD)))
	if 1073741823 < Ny {
		goto dU
	}
	Nz = Ny + -1
	*(*int32)(unsafe.Add(a, uint32(sD))) = Nz
	if Nz != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, sD)
	a = m.M
dU:
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l8
	if a5 == l8 {
		tR = ah
		tS = bC
		tT = g
		tU = l5
		tV = R
		tW = l8
		goto aU
	}
	NA = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ap5 = m.G14
	if NA == ap5 {
		goto mk
	}
	ap6 = m.G13
	if NA != ap6 {
		goto ml
	}
mk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	NB = 0
	NC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < NC {
		mb = NB
		iG = NB
		goto aY
	}
	ND = NC + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ND
	NE = 0
	sF = ND
	l9 = NE
	ma = NE
mm:
	if 1073741823 < sF {
		mb = l9
		iG = ma
		goto aY
	}
	NG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = NG
	if NG != 0 {
		mb = l9
		iG = ma
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	mb = l9
	iG = ma
aY:
	NH = 0
	dv = mb
	dw = l5
	dx = NH
	dy = NH
	bD = dv
	h = dw
	fR = dx
	fS = dy
aZ:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if iG != 0 {
		goto mn
	}
	ap9 = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	aqa = m.G14
	NI = *(*int32)(unsafe.Add(a, uint32(iH)+8))
	if ap9 != aqa {
		goto mo
	}
	if NI <= bD {
		goto aa
	}
	aqb = *(*int32)(unsafe.Add(a, uint32(iH)+12))
	sG = *(*int32)(unsafe.Add(a, uint32(aqb+bD<<2)))
	NJ = *(*int32)(unsafe.Add(a, uint32(sG)))
	if NJ < 1073741824 {
		NL = NJ
		sI = sG
		goto dV
	}
	sJ = sG
dW:
	me = bD + 1
	a6 = sJ
mp:
	Fn11476(m, fS)
	a = m.M
	NZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < NZ {
		goto mq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = NZ + 1
mq:
	Fn11476(m, fR)
	a = m.M
	sL = 0
	aqj = m.G1
	aqk = *(*int32)(unsafe.Add(a, uint32(aqj)+uint32(_consts[56])))
	bE = Fn11693(m, h, aqk)
	a = m.M
	if bE != 0 {
		goto mr
	}
	sM = 0
	N3 = sM
	N4 = sM
	N5 = sM
	N6 = h
ms:
	N7 = 0
	U = sL
	V = N7
	W = ah
	X = N3
	Y = bC
	Z = N4
	aa = g
	ab = N5
	ac = N6
	ad = N7
	ae = R
	af = h
	ag = a6
	goto e
D:
	Nm = 0
	f0 = Nm
	f1 = fJ
	f2 = fK
	f3 = fL
	f4 = fM
	f5 = Nm
	f6 = fN
	f7 = fO
	f8 = fP
	f9 = fQ
	goto C
ab:
	Nl = 0
	fJ = Nl
	fK = lY
	fL = lZ
	fM = l1
	fN = l2
	fO = l3
	fP = Nl
	fQ = l4
	goto D
a:
	lX = 0
	lY = lX
	lZ = w
	l1 = lX
	l2 = lX
	l3 = lX
	l4 = x
	goto ab
v:
	lW = 0
	gK = lW
	gL = dt
	gM = lW
	gN = lW
	gO = lW
	gP = du
	goto x
p:
	Nk = 0
	jO = bz
	jP = bA
	jQ = Nk
	jR = Nk
	jS = bB
	goto J
a0:
	Nj = 0
	bz = Nj
	bA = sy
	bB = Nj
	goto p
E:
	sx = 0
	Wp = sx
	Wq = fG
	Wr = sx
	Ws = sx
	Wt = fH
	Wu = fI
	goto dp
s:
	lV = 0
	gK = lV
	gL = cj
	gM = lV
	gN = lV
	gO = lV
	gP = ck
	goto x
a1:
	sw = 0
	aaG = GW
	aaH = sw
	aaI = l0
	aaJ = sw
	aaK = sw
	aaL = sv
	aaM = d
	goto bL
dX:
	Ni = 0
	WE = 0
	WF = Ni
	WG = Ne
	WH = 726
	WI = Nf
	WJ = Ng
	WK = Nh
	WL = Ni
	WM = l0
	goto dn
dY:
	iD = 0
	Ww = In
	Wx = iD
	Wy = 730
	Wz = iD
	WA = iD
	WB = iD
	WC = iD
	WD = dg
	goto do
ac:
	aj = lT
	ak = lU
	al = 0
	goto f
dZ:
	f0 = dq
	f1 = M9
	f2 = Na
	f3 = ir
	f4 = Nb
	f5 = 0
	f6 = Nc
	f7 = l0
	f8 = Nd
	f9 = Kw
	goto C
d0:
	iC = 0
	M9 = iC
	Na = iC
	Nb = iC
	Nc = iC
	Nd = iC
	goto dZ
d1:
	MU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < MU {
		goto d2
	}
	MV = MU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = MV
	if MV != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
d2:
	apJ = m.G1
	apK = *(*int32)(unsafe.Add(a, uint32(apJ)+uint32(_consts[58])))
	iA = Fn11694(m, b+40, apK)
	a = m.M
	if iA == 0 {
		goto d0
	}
	ss = *(*int32)(unsafe.Add(a, uint32(b)+40))
	MW = *(*int32)(unsafe.Add(a, uint32(ss)))
	if 1073741823 < MW {
		goto d3
	}
	MX = MW + -1
	*(*int32)(unsafe.Add(a, uint32(ss))) = MX
	if MX != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, ss)
	a = m.M
d3:
	MY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = MY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iA
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	apL = m.G1
	apM = *(*int32)(unsafe.Add(a, uint32(apL)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	apN = m.Env.PyObject_VectorcallMethod(m, apM, b, int32(-2147483645), MY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = apN
	Fn11476(m, l0)
	a = m.M
	MZ = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < MZ {
		goto d4
	}
	M0 = MZ + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = M0
	if M0 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
d4:
	M1 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < M1 {
		goto d5
	}
	M2 = M1 + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = M2
	if M2 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
d5:
	st = 0
	apO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if apO == st {
		w = ir
		x = st
		goto a
	}
	ci = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ci == 0 {
		w = ir
		x = st
		goto a
	}
	apP = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	apQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(apP))) = apQ
	M3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = M3
	apR = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(apR)+uint32(_consts[59])))
	apS = *(*int32)(unsafe.Add(a, uint32(c)))
	M5 = *(*int32)(unsafe.Add(a, uint32(apS)+76))
	if M5 == M3 {
		goto mt
	}
	apT = m.T0[M5].(func(*base.Module, int32, int32, int32) int32)(m, l0, M4, ci)
	a = m.M
	M6 = apT
mu:
	if 0 <= M6 {
		goto mv
	}
	iB = 0
	I = ci
	J = iB
	K = ir
	L = iB
	N = iB
	O = iB
	P = iB
	Q = d
	goto d
d6:
	MT = 0
	U = MJ
	V = MT
	W = MK
	X = ML
	Y = KX
	Z = MM
	aa = MT
	ab = MN
	ac = MO
	ad = MP
	ae = MQ
	af = MR
	ag = MS
	goto e
a2:
	MJ = sj
	MK = sk
	ML = sl
	MM = sm
	MN = sn
	MO = so
	MP = sp
	MQ = 0
	MR = sq
	MS = sr
	goto d6
a3:
	sj = 0
	sk = sb
	sl = sc
	sm = sd
	sn = se
	so = sf
	sp = sg
	sq = sh
	sr = si
	goto a2
d7:
	sb = MG
	sc = MB
	sd = MC
	se = MD
	sf = ME
	sg = MF
	sh = MH
	si = MI
	goto a3
a4:
	fF = 0
	MB = fF
	MC = fF
	MD = fF
	ME = fF
	MF = fF
	MG = lA
	MH = sa
	MI = fF
	goto d7
d8:
	fE = 0
	sj = a3
	sk = lA
	sl = fE
	sm = fE
	sn = fE
	so = fE
	sp = fE
	sq = lD
	sr = fE
	goto a2
d9:
	MJ = 0
	MK = fB
	ML = Mx
	MM = My
	MN = Mz
	MO = MA
	MP = ix
	MQ = l0
	MR = v
	MS = ch
	goto d6
a5:
	lS = 0
	n2 = b
	n3 = r9
	n4 = lS
	n5 = lS
	n6 = lS
	n7 = lS
	n8 = d
	goto iy
ea:
	Mw = m.G5
	*(*int32)(unsafe.Add(a, uint32(Mw))) = Mv + 1
	r9 = Mw
	goto a5
lv:
	ahJ = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(ahJ)+uint32(_consts[60])))
	ahK = *(*int32)(unsafe.Add(a, uint32(c)))
	CE = *(*int32)(unsafe.Add(a, uint32(ahK)+72))
	if CE == 0 {
		goto mw
	}
	ahL = m.T0[CE].(func(*base.Module, int32, int32) int32)(m, l0, CD)
	a = m.M
	c0 = ahL
mx:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c0
	kQ = 630
	if c0 == 0 {
		vO = kQ
		vP = kM
		goto aF
	}
	CF = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < CF {
		goto eb
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = CG
	if CG != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
eb:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kR
	ahN = m.G5
	if c0 == ahN {
		goto ec
	}
	ahO = m.G1
	ahP = *(*int32)(unsafe.Add(a, uint32(ahO)+uint32(_consts[61])))
	cb = Fn11493(m, ahP)
	a = m.M
	if cb == 0 {
		Z9 = kQ
		aaa = kR
		goto bR
	}
	ahQ = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ahR = m.G12
	if ahQ == ahR {
		goto my
	}
	hP = cb
	CL = b + 4
	pB = 0
	CM = -2147483647
mz:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = pB
	ahS = Fn11494(m, hP, CL, CM, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ahS
	Fn11476(m, pB)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < CN {
		goto ed
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = CO
	if CO != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
ed:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c1 == 0 {
		Z7 = kQ
		goto bS
	}
	ahT = m.G18
	if c1 == ahT {
		goto ee
	}
	ahU = m.G17
	if c1 == ahU {
		goto ee
	}
	ahV = m.G5
	if c1 != ahV {
		goto mA
	}
ee:
	ahW = m.G18
	kS = c1
	CQ = base.B2i32(c1 != ahW)
mB:
	CR = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < CR {
		goto ef
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = CS
	if CS != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
ef:
	pC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pC
	if CQ == pC {
		goto ec
	}
	pD = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = pD
	ahY = m.G1
	ahZ = *(*int32)(unsafe.Add(a, uint32(ahY)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ahZ
	ah0 = m.G15
	ah1 = *(*int32)(unsafe.Add(a, uint32(ah0)))
	pE = Fn11494(m, ah1, b+4, -2147483647, pD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pE
	kT = 631
	if pE == pD {
		vQ = kT
		vR = pC
		goto aE
	}
	e1 = 0
	Fn11542(m, pE, e1, e1, e1)
	a = m.M
	pF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	CT = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < CT {
		gI = e1
		jN = kT
		goto K
	}
	CU = CT + -1
	*(*int32)(unsafe.Add(a, uint32(pF))) = CU
	if CU != 0 {
		gI = e1
		jN = kT
		goto K
	}
	m.Env.X_Py_Dealloc(m, pF)
	a = m.M
	gI = e1
	jN = kT
	goto K
lr:
	pr = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	BY = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < BY {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(pr))) = BY + 1
mC:
	BZ = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < BZ {
		goto mD
	}
	*(*int32)(unsafe.Add(a, uint32(ps))) = BZ + 1
mD:
	B0 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < B0 {
		goto eg
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = B1
	if B1 != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
eg:
	B2 = b
	B3 = 2
	hJ = ps
	goto ls
lt:
	B6 = m.Env.PyObject_IsTrue(m, a0)
	a = m.M
	if 0 <= B6 {
		B7 = B6
		goto lu
	}
	hK = 0
	I = a0
	J = hK
	K = kL
	L = hK
	N = hK
	O = hK
	P = hK
	Q = d
	goto d
lw:
	ahy = m.Env.PyObject_GetAttr(m, l0, Cb)
	a = m.M
	eZ = ahy
	goto lx
ly:
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(pt)+12))
	Cd = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < Cd {
		goto mE
	}
	*(*int32)(unsafe.Add(a, uint32(hM))) = Cd + 1
mE:
	Ce = *(*int32)(unsafe.Add(a, uint32(pu)))
	if 1073741823 < Ce {
		goto mF
	}
	*(*int32)(unsafe.Add(a, uint32(pu))) = Ce + 1
mF:
	pv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pu
	pw = 2
	Cf = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < Cf {
		hN = hM
		kN = b
		kO = pw
		goto aQ
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(pv))) = Cg
	if Cg != 0 {
		hN = hM
		kN = b
		kO = pw
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
	hN = hM
	kN = b
	kO = pw
	goto aQ
lz:
	Co = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < Co {
		goto eh
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = Cp
	if Cp != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
eh:
	ahC = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(ahC)+uint32(_consts[25])))
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahD = *(*int32)(unsafe.Add(a, uint32(c)))
	Cs = *(*int32)(unsafe.Add(a, uint32(ahD)+76))
	if Cs == 0 {
		goto mG
	}
	ahE = m.T0[Cs].(func(*base.Module, int32, int32, int32) int32)(m, l0, Cq, Cr)
	a = m.M
	Ct = ahE
mH:
	if Ct < 0 {
		gJ = hL
		goto y
	}
	py = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Cu = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < Cu {
		goto ei
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(py))) = Cv
	if Cv != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, py)
	a = m.M
ei:
	Cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Cw
	Cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Cx {
		goto mI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Cx + 1
mI:
	Cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Cy
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	ahG = m.G1
	ahH = *(*int32)(unsafe.Add(a, uint32(ahG)+uint32(_consts[48])))
	ahI = m.Env.PyObject_VectorcallMethod(m, ahH, b, int32(-2147483647), Cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ahI
	Fn11476(m, l0)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if kP != 0 {
		goto mJ
	}
	aj = 0
	ak = 627
	al = Cw
	goto f
mG:
	ahF = m.Env.PyObject_SetAttr(m, l0, Cq, Cr)
	a = m.M
	Ct = ahF
	goto mH
mJ:
	Cz = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < Cz {
		goto ej
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = CA
	if CA != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	CB = m.G5
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	if CC < 1073741824 {
		Mv = CC
		goto ea
	}
	r9 = CB
	goto a5
mw:
	ahM = m.Env.PyObject_GetAttr(m, l0, CD)
	a = m.M
	c0 = ahM
	goto mx
ec:
	ah2 = m.G5
	if d == ah2 {
		goto ek
	}
	ah3 = m.G1
	ah4 = *(*int32)(unsafe.Add(a, uint32(ah3)+uint32(_consts[63])))
	e2 = Fn11493(m, ah4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e2
	if e2 != 0 {
		goto mK
	}
	aj = 0
	ak = 634
	al = kR
	goto f
my:
	pz = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	pA = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	CH = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < CH {
		goto mL
	}
	*(*int32)(unsafe.Add(a, uint32(pA))) = CH + 1
mL:
	CI = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < CI {
		goto mM
	}
	*(*int32)(unsafe.Add(a, uint32(pz))) = CI + 1
mM:
	CJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < CJ {
		goto el
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = CK
	if CK != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
el:
	hP = pz
	CL = b
	pB = pA
	CM = 2
	goto mz
mA:
	CP = m.Env.PyObject_IsTrue(m, c1)
	a = m.M
	if CP < 0 {
		aI = kQ
		goto i
	}
	ahX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kS = ahX
	CQ = base.B2i32(CP == 0)
	goto mB
mN:
	lw = 745
	a2 = 0
	anY = m.G1
	anZ = *(*int32)(unsafe.Add(a, uint32(anY)+uint32(_consts[64])))
	an0 = m.Env.PyObject_HasAttrWithError(m, d, anZ)
	a = m.M
	switch an0 + 1 {
	case 0:
		y = b
		o = a2
		p = a2
		q = dp
		A = lw
		r = a2
		B = a2
		s = a2
		t = a2
		u = a2
		C = a2
		D = a2
		E = a2
		F = d
		goto c
	case 1:
		goto mO
	default:
	}
mP:
	aoe = m.G1
	aof = *(*int32)(unsafe.Add(a, uint32(aoe)+uint32(_consts[65])))
	lz = Fn11493(m, aof)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lz
	KQ = 748
	if lz == 0 {
		lT = dp
		lU = KQ
		goto ac
	}
	aog = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(aog)+uint32(_consts[66])))
	aoh = *(*int32)(unsafe.Add(a, uint32(c)))
	KS = *(*int32)(unsafe.Add(a, uint32(aoh)+76))
	if KS == 0 {
		goto mQ
	}
	aoi = m.T0[KS].(func(*base.Module, int32, int32, int32) int32)(m, l0, KR, lz)
	a = m.M
	KT = aoi
mR:
	if KT < 0 {
		gJ = KQ
		goto y
	}
	rF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	KU = *(*int32)(unsafe.Add(a, uint32(rF)))
	if 1073741823 < KU {
		goto em
	}
	KV = KU + -1
	*(*int32)(unsafe.Add(a, uint32(rF))) = KV
	if KV != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, rF)
	a = m.M
em:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = is
	KW = m.Env.PyList_New(m, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = KW
	KX = 749
	if KW != 0 {
		goto mS
	}
	dr = 0
	sb = dr
	sc = dr
	sd = dr
	se = dr
	sf = dr
	sg = dr
	sh = is
	si = dr
	goto a3
mT:
	KF = m.G5
	*(*int32)(unsafe.Add(a, uint32(KF))) = KE + 1
	cs = KF
	ct = KC
	cu = 0
	goto r
a6:
	cs = rC
	ct = rD
	cu = 0
	goto r
mU:
	aim = m.G1
	ain = *(*int32)(unsafe.Add(a, uint32(aim)+uint32(_consts[67])))
	e3 = Fn11493(m, ain)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e3
	if e3 != 0 {
		goto mV
	}
	Df = 0
	aad = Df
	aae = 640
	aaf = Df
	aag = CX
	goto bQ
ek:
	ah5 = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(ah5)+uint32(_consts[25])))
	ah6 = *(*int32)(unsafe.Add(a, uint32(c)))
	CZ = *(*int32)(unsafe.Add(a, uint32(ah6)+72))
	if CZ == 0 {
		goto mW
	}
	ah7 = m.T0[CZ].(func(*base.Module, int32, int32) int32)(m, l0, CY)
	a = m.M
	c2 = ah7
mX:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c2
	pG = 637
	if c2 == 0 {
		vL = pG
		vM = kR
		goto aG
	}
	ah9 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	aia = *(*int32)(unsafe.Add(a, uint32(ah9)+84))
	C0 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < C0 {
		goto en
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = C1
	if C1 != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
en:
	pH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pH
	if -1 < aia {
		goto a7
	}
	aib = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(aib)+uint32(_consts[25])))
	aic = *(*int32)(unsafe.Add(a, uint32(c)))
	C3 = *(*int32)(unsafe.Add(a, uint32(aic)+72))
	if C3 == 0 {
		goto mY
	}
	aid = m.T0[C3].(func(*base.Module, int32, int32) int32)(m, l0, C2)
	a = m.M
	kU = aid
mZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kU
	if kU == 0 {
		aI = pG
		goto i
	}
	aif = m.G5
	C4 = m.Env.PyObject_IsInstance(m, aif, kU)
	a = m.M
	if C4 == -1 {
		gJ = pG
		goto y
	}
	pI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C5 = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < C5 {
		goto eo
	}
	C6 = C5 + -1
	*(*int32)(unsafe.Add(a, uint32(pI))) = C6
	if C6 != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, pI)
	a = m.M
eo:
	C7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C7
	if C4 == C7 {
		goto a7
	}
	aig = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[68])))
	aih = *(*int32)(unsafe.Add(a, uint32(c)))
	C9 = *(*int32)(unsafe.Add(a, uint32(aih)+76))
	if C9 == 0 {
		goto m0
	}
	aii = m.G18
	aij = m.T0[C9].(func(*base.Module, int32, int32, int32) int32)(m, l0, C8, aii)
	a = m.M
	Da = aij
m1:
	Db = 0
	if Db <= Da {
		goto a7
	}
	aj = 0
	ak = 638
	al = Db
	goto f
mK:
	CV = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < CV {
		goto ep
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = CW
	if CW != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
ep:
	CX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CX
	if d != e2 {
		goto mU
	}
	goto ek
mW:
	ah8 = m.Env.PyObject_GetAttr(m, l0, CY)
	a = m.M
	c2 = ah8
	goto mX
a7:
	Dc = m.G5
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)))
	if 1073741823 < Dd {
		rC = Dc
		rD = pH
		goto a6
	}
	De = m.G5
	*(*int32)(unsafe.Add(a, uint32(De))) = Dd + 1
	cs = De
	ct = pH
	cu = 0
	goto r
mY:
	aie = m.Env.PyObject_GetAttr(m, l0, C2)
	a = m.M
	kU = aie
	goto mZ
m0:
	aik = m.G18
	ail = m.Env.PyObject_SetAttr(m, l0, C8, aik)
	a = m.M
	Da = ail
	goto m1
mV:
	Dg = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < Dg {
		goto eq
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = Dh
	if Dh != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
eq:
	Di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Di
	if d != e3 {
		goto m2
	}
	Dj = 0
	Dk = m.G5
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)))
	if 1073741823 < Dl {
		rC = Dk
		rD = Dj
		goto a6
	}
	Dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(Dm))) = Dl + 1
	cs = Dm
	ct = Dj
	cu = 0
	goto r
m2:
	pJ = 642
	aio = m.G1
	aip = *(*int32)(unsafe.Add(a, uint32(aio)+uint32(_consts[61])))
	cc = Fn11493(m, aip)
	a = m.M
	if cc == 0 {
		vQ = pJ
		vR = Di
		goto aE
	}
	aiq = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	air = m.G12
	if aiq == air {
		goto m3
	}
	hQ = cc
	Dr = b + 4
	pM = 0
	Ds = -2147483647
m4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = pM
	ais = Fn11494(m, hQ, Dr, Ds, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ais
	Fn11476(m, pM)
	a = m.M
	Dt = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < Dt {
		goto er
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = Du
	if Du != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
er:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c3 == 0 {
		Z7 = pJ
		goto bS
	}
	ait = m.G18
	if c3 == ait {
		goto es
	}
	aiu = m.G17
	if c3 == aiu {
		goto es
	}
	aiv = m.G5
	if c3 != aiv {
		goto m5
	}
es:
	aiw = m.G18
	kV = c3
	Dw = base.B2i32(c3 != aiw)
m6:
	Dx = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < Dx {
		goto et
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = Dy
	if Dy != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
et:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	if Dw != 0 {
		goto m7
	}
	n = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	if n != 0 {
		goto m8
	}
	aj = 0
	ak = 643
	al = aw
	goto f
m3:
	pK = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	pL = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	Dn = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < Dn {
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(pL))) = Dn + 1
m9:
	Do = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < Do {
		goto na
	}
	*(*int32)(unsafe.Add(a, uint32(pK))) = Do + 1
na:
	Dp = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Dp {
		goto eu
	}
	Dq = Dp + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Dq
	if Dq != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
eu:
	hQ = pK
	Dr = b
	pM = pL
	Ds = 2
	goto m4
m5:
	Dv = m.Env.PyObject_IsTrue(m, c3)
	a = m.M
	if Dv < 0 {
		aI = pJ
		goto i
	}
	aix = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kV = aix
	Dw = base.B2i32(Dv == 0)
	goto m6
m7:
	DQ = 666
	aiK = m.G1
	aiL = *(*int32)(unsafe.Add(a, uint32(aiK)+uint32(_consts[69])))
	e8 = Fn11493(m, aiL)
	a = m.M
	if e8 == 0 {
		Z9 = DQ
		aaa = aw
		goto bR
	}
	DR = m.Env.PyObject_IsSubclass(m, d, e8)
	a = m.M
	if DR != -1 {
		goto nb
	}
	hS = 0
	jT = e8
	jU = hS
	jV = hS
	jW = DQ
	jX = aw
	jY = hS
	jZ = hS
	j0 = hS
	j1 = d
	goto I
m8:
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kW
	Dz = 644
	aiy = m.G1
	aiz = *(*int32)(unsafe.Add(a, uint32(aiy)+uint32(_consts[49])))
	bo = Fn11493(m, aiz)
	a = m.M
	if bo == kW {
		vC = kW
		goto aI
	}
	aiA = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[25])))
	aiB = *(*int32)(unsafe.Add(a, uint32(c)))
	DB = *(*int32)(unsafe.Add(a, uint32(aiB)+72))
	if DB == 0 {
		goto nc
	}
	aiC = m.T0[DB].(func(*base.Module, int32, int32) int32)(m, l0, DA)
	a = m.M
	e4 = aiC
nd:
	if e4 != 0 {
		goto ne
	}
	e5 = 0
	vD = bo
	vE = e5
	vF = e5
	vG = e5
	vH = e5
	vI = e5
	vJ = e5
	vK = kW
	goto aH
nc:
	aiD = m.Env.PyObject_GetAttr(m, l0, DA)
	a = m.M
	e4 = aiD
	goto nd
ne:
	aiE = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aiF = m.G12
	if aiE == aiF {
		goto nf
	}
	hR = bo
	pP = 0
	DG = b + 4
	DH = -2147483647
ng:
	*(*int32)(unsafe.Add(a, uint32(b))) = pP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e4
	aiG = Fn11494(m, hR, DG, DH, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aiG
	Fn11476(m, pP)
	a = m.M
	DI = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < DI {
		goto ev
	}
	DJ = DI + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = DJ
	if DJ != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
ev:
	DK = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < DK {
		goto ew
	}
	DL = DK + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = DL
	if DL != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
ew:
	kX = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e6 == kX {
		vC = kX
		goto aI
	}
	DM = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	aiH = m.G14
	if DM == aiH {
		goto nh
	}
	aiI = m.G13
	if DM != aiI {
		goto ni
	}
nh:
	DN = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < DN {
		DO = 0
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = DN + 1
	DO = 0
nj:
	aA = e6
	W9 = 0
	uA = DO
	goto dd
nf:
	pN = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	pO = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	DC = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < DC {
		goto nk
	}
	*(*int32)(unsafe.Add(a, uint32(pO))) = DC + 1
nk:
	DD = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < DD {
		goto nl
	}
	*(*int32)(unsafe.Add(a, uint32(pN))) = DD + 1
nl:
	DE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < DE {
		goto ex
	}
	DF = DE + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = DF
	if DF != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ex:
	hR = pN
	pP = pO
	DG = b
	DH = 2
	goto ng
ni:
	kY = m.Env.PyObject_GetIter(m, e6)
	a = m.M
	if kY == 0 {
		vC = kX
		goto aI
	}
	aiJ = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	DP = *(*int32)(unsafe.Add(a, uint32(aiJ)+112))
	if DP != 0 {
		aA = kY
		W9 = -1
		uA = DP
		goto dd
	}
	e7 = 0
	vD = kY
	vE = e7
	vF = e7
	vG = e7
	vH = e7
	vI = e7
	vJ = e7
	vK = kX
	goto aH
nb:
	DS = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < DS {
		goto ey
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = DT
	if DT != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
ey:
	if DR == 0 {
		goto nm
	}
	aiM = m.G1
	aiN = *(*int32)(unsafe.Add(a, uint32(aiM)+uint32(_consts[49])))
	bp = Fn11493(m, aiN)
	a = m.M
	if bp != 0 {
		goto nn
	}
	aj = 0
	ak = 668
	al = aw
	goto f
nm:
	D8 = 684
	aiZ = m.G1
	ai0 = *(*int32)(unsafe.Add(a, uint32(aiZ)+uint32(_consts[70])))
	e9 = Fn11493(m, ai0)
	a = m.M
	if e9 == 0 {
		vL = D8
		vM = aw
		goto aG
	}
	D9 = m.Env.PyObject_IsSubclass(m, d, e9)
	a = m.M
	if D9 != -1 {
		goto no
	}
	k0 = 0
	I = e9
	J = k0
	K = D8
	L = aw
	N = k0
	O = k0
	P = k0
	Q = d
	goto d
nn:
	aiO = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(aiO)+uint32(_consts[25])))
	aiP = *(*int32)(unsafe.Add(a, uint32(c)))
	DV = *(*int32)(unsafe.Add(a, uint32(aiP)+72))
	if DV == 0 {
		goto np
	}
	aiQ = m.T0[DV].(func(*base.Module, int32, int32) int32)(m, l0, DU)
	a = m.M
	pQ = aiQ
nq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pQ
	if pQ != 0 {
		goto nr
	}
	Wm = 668
	Wn = 0
	Wo = bp
	goto dq
np:
	aiR = m.Env.PyObject_GetAttr(m, l0, DU)
	a = m.M
	pQ = aiR
	goto nq
nr:
	aiS = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	aiT = m.G12
	if aiS == aiT {
		goto ns
	}
	pT = 0
	D0 = -2147483647
	D1 = b + 4
	hT = bp
nt:
	*(*int32)(unsafe.Add(a, uint32(b))) = pT
	aiU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aiU
	e = Fn11494(m, hT, D1, D0, 0)
	a = m.M
	Fn11476(m, pT)
	a = m.M
	pU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	D2 = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < D2 {
		goto ez
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = D3
	if D3 != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
ez:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kZ
	D4 = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < D4 {
		goto eA
	}
	D5 = D4 + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = D5
	if D5 != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
eA:
	if e != 0 {
		goto nu
	}
	aj = kZ
	ak = 668
	al = 0
	goto f
ns:
	pR = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	pS = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	DW = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < DW {
		goto nv
	}
	*(*int32)(unsafe.Add(a, uint32(pS))) = DW + 1
nv:
	DX = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < DX {
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(pR))) = DX + 1
nw:
	DY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < DY {
		goto eB
	}
	DZ = DY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = DZ
	if DZ != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
eB:
	pT = pS
	D0 = 2
	D1 = b
	hT = pR
	goto nt
nu:
	aiV = m.G18
	if e == aiV {
		goto eC
	}
	aiW = m.G17
	if e == aiW {
		goto eC
	}
	aiX = m.G5
	if e != aiX {
		goto nx
	}
eC:
	aiY = m.G18
	TD = base.B2i32(e == aiY)
	goto dB
nx:
	D6 = 0
	D7 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if D6 <= D7 {
		TD = D7
		goto dB
	}
	nb = 669
	nc = D6
	goto T
no:
	Ea = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < Ea {
		goto eD
	}
	Eb = Ea + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = Eb
	if Eb != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
eD:
	if D9 == 0 {
		goto ny
	}
	ai1 = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(ai1)+uint32(_consts[25])))
	ai2 = *(*int32)(unsafe.Add(a, uint32(c)))
	Ed = *(*int32)(unsafe.Add(a, uint32(ai2)+72))
	if Ed == 0 {
		goto nz
	}
	ai3 = m.T0[Ed].(func(*base.Module, int32, int32) int32)(m, l0, Ec)
	a = m.M
	c4 = ai3
nA:
	Ee = 686
	if c4 == 0 {
		vL = Ee
		vM = aw
		goto aG
	}
	ai5 = m.G1
	ai6 = *(*int32)(unsafe.Add(a, uint32(ai5)+uint32(_consts[64])))
	ai7 = m.G5
	f = Fn11691(m, c4, ai6, ai7)
	a = m.M
	if f != 0 {
		goto nB
	}
	k1 = 0
	I = c4
	J = k1
	K = Ee
	L = aw
	N = k1
	O = k1
	P = k1
	Q = d
	goto d
ny:
	ajc = m.G1
	ajd = *(*int32)(unsafe.Add(a, uint32(ajc)+uint32(_consts[71])))
	fa = Fn11493(m, ajd)
	a = m.M
	if fa != 0 {
		goto nC
	}
	aj = 0
	ak = 694
	al = aw
	goto f
nz:
	ai4 = m.Env.PyObject_GetAttr(m, l0, Ec)
	a = m.M
	c4 = ai4
	goto nA
nB:
	Ef = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < Ef {
		goto eE
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Eg
	if Eg != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
eE:
	ai8 = m.G18
	if f == ai8 {
		goto eF
	}
	ai9 = m.G17
	if f == ai9 {
		goto eF
	}
	aja = m.G5
	if f != aja {
		goto nD
	}
eF:
	ajb = m.G18
	QJ = base.B2i32(f == ajb)
	goto dP
nD:
	Eh = 0
	Ei = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if Eh <= Ei {
		QJ = Ei
		goto dP
	}
	mU = 687
	mV = Eh
	goto V
nC:
	Ej = m.Env.PyObject_IsSubclass(m, d, fa)
	a = m.M
	if Ej == -1 {
		Wm = 694
		Wn = 0
		Wo = fa
		goto dq
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < Ek {
		goto eG
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = El
	if El != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
eG:
	if Ej == 0 {
		goto nE
	}
	aje = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(aje)+uint32(_consts[25])))
	ajf = *(*int32)(unsafe.Add(a, uint32(c)))
	En = *(*int32)(unsafe.Add(a, uint32(ajf)+72))
	if En == 0 {
		goto nF
	}
	ajg = m.T0[En].(func(*base.Module, int32, int32) int32)(m, l0, Em)
	a = m.M
	c5 = ajg
nG:
	if c5 != 0 {
		goto nH
	}
	Eo = 0
	bz = Eo
	bA = 696
	bB = Eo
	goto p
nE:
	ajp = m.G1
	ajq = *(*int32)(unsafe.Add(a, uint32(ajp)+uint32(_consts[72])))
	pV = Fn11493(m, ajq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pV
	pW = 0
	Et = 704
	if pV == pW {
		ef = Et
		eg = pW
		goto u
	}
	Eu = m.Env.PyObject_IsSubclass(m, d, pV)
	a = m.M
	if Eu == -1 {
		ef = Et
		eg = pW
		goto u
	}
	pX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ev = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < Ev {
		goto eH
	}
	Ew = Ev + -1
	*(*int32)(unsafe.Add(a, uint32(pX))) = Ew
	if Ew != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, pX)
	a = m.M
eH:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
	if Eu == cd {
		goto nI
	}
	ajr = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(ajr)+uint32(_consts[25])))
	ajs = *(*int32)(unsafe.Add(a, uint32(c)))
	Ey = *(*int32)(unsafe.Add(a, uint32(ajs)+72))
	if Ey == 0 {
		goto nJ
	}
	ajt = m.T0[Ey].(func(*base.Module, int32, int32) int32)(m, l0, Ex)
	a = m.M
	k2 = ajt
nK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k2
	pY = 0
	Ez = 706
	if k2 == pY {
		ef = Ez
		eg = pY
		goto u
	}
	ajv = m.G1
	ajw = *(*int32)(unsafe.Add(a, uint32(ajv)+uint32(_consts[64])))
	ajx = m.G5
	g = Fn11691(m, k2, ajw, ajx)
	a = m.M
	if g == 0 {
		ef = Ez
		eg = pY
		goto u
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	EA = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if 1073741823 < EA {
		goto eI
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(pZ))) = EB
	if EB != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, pZ)
	a = m.M
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ajy = m.G18
	if g == ajy {
		goto eJ
	}
	ajz = m.G17
	if g == ajz {
		goto eJ
	}
	ajA = m.G5
	if g != ajA {
		goto nL
	}
eJ:
	ajB = m.G18
	Nn = base.B2i32(g == ajB)
	goto dT
nF:
	ajh = m.Env.PyObject_GetAttr(m, l0, Em)
	a = m.M
	c5 = ajh
	goto nG
nH:
	aji = m.G1
	ajj = *(*int32)(unsafe.Add(a, uint32(aji)+uint32(_consts[64])))
	ajk = m.G5
	l = Fn11691(m, c5, ajj, ajk)
	a = m.M
	if l == 0 {
		fG = 696
		fH = 0
		fI = c5
		goto E
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Ep {
		goto eK
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = Eq
	if Eq != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
eK:
	ajl = m.G18
	if l == ajl {
		goto eL
	}
	ajm = m.G17
	if l == ajm {
		goto eL
	}
	ajn = m.G5
	if l != ajn {
		goto nM
	}
eL:
	ajo = m.G18
	O1 = base.B2i32(l == ajo)
	goto dQ
nM:
	Er = 0
	Es = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if Er <= Es {
		O1 = Es
		goto dQ
	}
	iR = 697
	iS = l
	iT = Er
	goto O
nI:
	EE = 714
	ajC = m.G1
	ajD = *(*int32)(unsafe.Add(a, uint32(ajC)+uint32(_consts[73])))
	fb = Fn11493(m, ajD)
	a = m.M
	if fb == 0 {
		w = EE
		x = cd
		goto a
	}
	EF = m.Env.PyObject_IsSubclass(m, d, fb)
	a = m.M
	if EF != -1 {
		goto nN
	}
	hU = 0
	fJ = fb
	fK = hU
	fL = EE
	fM = hU
	fN = hU
	fO = hU
	fP = hU
	fQ = cd
	goto D
nJ:
	aju = m.Env.PyObject_GetAttr(m, l0, Ex)
	a = m.M
	k2 = aju
	goto nK
nL:
	EC = 0
	ED = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if EC <= ED {
		Nn = ED
		goto dT
	}
	iR = 707
	iS = g
	iT = EC
	goto O
nN:
	EG = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < EG {
		goto eM
	}
	EH = EG + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = EH
	if EH != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
eM:
	if EF == 0 {
		goto nO
	}
	ajE = m.G1
	ajF = *(*int32)(unsafe.Add(a, uint32(ajE)+uint32(_consts[49])))
	EI = Fn11493(m, ajF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = EI
	hV = 715
	if EI == 0 {
		w = hV
		x = cd
		goto a
	}
	ajG = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(ajG)+uint32(_consts[25])))
	ajH = *(*int32)(unsafe.Add(a, uint32(c)))
	EK = *(*int32)(unsafe.Add(a, uint32(ajH)+72))
	if EK == 0 {
		goto nP
	}
	ajI = m.T0[EK].(func(*base.Module, int32, int32) int32)(m, l0, EJ)
	a = m.M
	fc = ajI
nQ:
	if fc == 0 {
		w = hV
		x = cd
		goto a
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ajK = *(*int32)(unsafe.Add(a, uint32(p0)+4))
	ajL = m.G12
	if ajK == ajL {
		goto nR
	}
	hX = 0
	k3 = b + 4
	k4 = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b))) = hX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fc
	ajM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fd = Fn11494(m, ajM, k3, k4, 0)
	a = m.M
	Fn11476(m, hX)
	a = m.M
	EP = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < EP {
		goto eN
	}
	EQ = EP + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = EQ
	if EQ != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
eN:
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ER = *(*int32)(unsafe.Add(a, uint32(p4)))
	if 1073741823 < ER {
		goto eO
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(p4))) = ES
	if ES != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, p4)
	a = m.M
eO:
	p5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p5
	if fd == p5 {
		w = hV
		x = p5
		goto a
	}
	p6 = 0
	ET = Fn11635(m, fd, p6, p6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ET
	if ET != 0 {
		goto nS
	}
	hY = 0
	fJ = fd
	fK = hY
	fL = hV
	fM = hY
	fN = hY
	fO = hY
	fP = hY
	fQ = p6
	goto D
nO:
	ajX = m.G1
	ajY = *(*int32)(unsafe.Add(a, uint32(ajX)+uint32(_consts[74])))
	qa = Fn11493(m, ajY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qa
	E9 = 717
	if qa == 0 {
		w = E9
		x = cd
		goto a
	}
	Fa = m.Env.PyObject_IsSubclass(m, d, qa)
	a = m.M
	if Fa == -1 {
		w = E9
		x = cd
		goto a
	}
	qb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fb = *(*int32)(unsafe.Add(a, uint32(qb)))
	if 1073741823 < Fb {
		goto eP
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(qb))) = Fc
	if Fc != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, qb)
	a = m.M
eP:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ce
	if Fa == ce {
		goto nT
	}
	ajZ = m.G1
	aj0 = *(*int32)(unsafe.Add(a, uint32(ajZ)+uint32(_consts[49])))
	bq = Fn11493(m, aj0)
	a = m.M
	if bq != 0 {
		goto nU
	}
	dt = 718
	du = ce
	goto v
nP:
	ajJ = m.Env.PyObject_GetAttr(m, l0, EJ)
	a = m.M
	fc = ajJ
	goto nQ
nR:
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(p0)+12))
	EL = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < EL {
		goto nV
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = EL + 1
nV:
	EM = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < EM {
		goto nW
	}
	*(*int32)(unsafe.Add(a, uint32(p1))) = EM + 1
nW:
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p1
	p3 = 2
	EN = *(*int32)(unsafe.Add(a, uint32(p2)))
	if 1073741823 < EN {
		hX = hW
		k3 = b
		k4 = p3
		goto a8
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(p2))) = EO
	if EO != 0 {
		hX = hW
		k3 = b
		k4 = p3
		goto a8
	}
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
	hX = hW
	k3 = b
	k4 = p3
	goto a8
nS:
	EU = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < EU {
		goto eQ
	}
	EV = EU + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = EV
	if EV != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
eQ:
	ajN = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(ajN)+uint32(_consts[25])))
	EX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ajO = *(*int32)(unsafe.Add(a, uint32(c)))
	EY = *(*int32)(unsafe.Add(a, uint32(ajO)+76))
	if EY == 0 {
		goto nX
	}
	ajP = m.T0[EY].(func(*base.Module, int32, int32, int32) int32)(m, l0, EW, EX)
	a = m.M
	EZ = ajP
nY:
	if EZ < 0 {
		aI = hV
		goto i
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E0 = *(*int32)(unsafe.Add(a, uint32(p7)))
	if 1073741823 < E0 {
		goto eR
	}
	E1 = E0 + -1
	*(*int32)(unsafe.Add(a, uint32(p7))) = E1
	if E1 != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, p7)
	a = m.M
eR:
	p8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p8
	ajR = m.G1
	ajS = *(*int32)(unsafe.Add(a, uint32(ajR)+uint32(_consts[75])))
	k5 = Fn11493(m, ajS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k5
	E2 = 716
	if k5 == p8 {
		w = E2
		x = p8
		goto a
	}
	ajT = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(ajT)+uint32(_consts[66])))
	ajU = *(*int32)(unsafe.Add(a, uint32(c)))
	E4 = *(*int32)(unsafe.Add(a, uint32(ajU)+76))
	if E4 == 0 {
		goto nZ
	}
	ajV = m.T0[E4].(func(*base.Module, int32, int32, int32) int32)(m, l0, E3, k5)
	a = m.M
	E5 = ajV
n0:
	if E5 < 0 {
		aI = E2
		goto i
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E6 = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741823 < E6 {
		goto eS
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(p9))) = E7
	if E7 != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, p9)
	a = m.M
eS:
	E8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E8
	k = E8
	goto b
nX:
	ajQ = m.Env.PyObject_SetAttr(m, l0, EW, EX)
	a = m.M
	EZ = ajQ
	goto nY
nZ:
	ajW = m.Env.PyObject_SetAttr(m, l0, E3, k5)
	a = m.M
	E5 = ajW
	goto n0
nT:
	aki = m.G16
	if d == aki {
		goto eT
	}
	akj = m.G1
	akk = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[76])))
	h0 = Fn11493(m, akk)
	a = m.M
	if h0 != 0 {
		goto n1
	}
	dt = 721
	du = ce
	goto v
nU:
	aj1 = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(aj1)+uint32(_consts[25])))
	aj2 = *(*int32)(unsafe.Add(a, uint32(c)))
	Fe = *(*int32)(unsafe.Add(a, uint32(aj2)+72))
	if Fe == 0 {
		goto n2
	}
	aj3 = m.T0[Fe].(func(*base.Module, int32, int32) int32)(m, l0, Fd)
	a = m.M
	fe = aj3
n3:
	if fe != 0 {
		goto n4
	}
	Fy = 0
	Fz = bq
n5:
	fG = 718
	fH = Fy
	fI = Fz
	goto E
n2:
	aj4 = m.Env.PyObject_GetAttr(m, l0, Fd)
	a = m.M
	fe = aj4
	goto n3
n6:
	FA = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < FA {
		goto eU
	}
	FB = FA + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = FB
	if FB != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
eU:
	akc = m.G1
	akd = *(*int32)(unsafe.Add(a, uint32(akc)+uint32(_consts[77])))
	c7 = Fn11493(m, akd)
	a = m.M
	if c7 != 0 {
		goto n7
	}
	FC = 0
	bz = FC
	bA = 719
	bB = FC
	goto p
n4:
	aj5 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aj6 = m.G12
	if aj5 == aj6 {
		goto n8
	}
	Fj = b + 4
	qe = 0
	Fk = -2147483647
	hZ = bq
n9:
	*(*int32)(unsafe.Add(a, uint32(b))) = qe
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fe
	aj7 = Fn11494(m, hZ, Fj, Fk, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj7
	Fn11476(m, qe)
	a = m.M
	Fl = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < Fl {
		goto eV
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = Fm
	if Fm != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
eV:
	Fn = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < Fn {
		goto eW
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = Fo
	if Fo != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
eW:
	Fp = 718
	Fq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Fq == 0 {
		sy = Fp
		goto a0
	}
	qf = 0
	c6 = Fn11635(m, Fq, qf, qf)
	a = m.M
	if c6 == qf {
		aI = Fp
		goto i
	}
	qg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fr = *(*int32)(unsafe.Add(a, uint32(qg)))
	if 1073741823 < Fr {
		goto eX
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(qg))) = Fs
	if Fs != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, qg)
	a = m.M
eX:
	Ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ft
	aj8 = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(aj8)+uint32(_consts[25])))
	aj9 = *(*int32)(unsafe.Add(a, uint32(c)))
	Fv = *(*int32)(unsafe.Add(a, uint32(aj9)+76))
	if Fv == Ft {
		goto oa
	}
	aka = m.T0[Fv].(func(*base.Module, int32, int32, int32) int32)(m, l0, Fu, c6)
	a = m.M
	Fw = aka
ob:
	Fx = 0
	if Fx <= Fw {
		goto n6
	}
	Fy = Fx
	Fz = c6
	goto n5
n8:
	qc = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	qd = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Ff = *(*int32)(unsafe.Add(a, uint32(qd)))
	if 1073741823 < Ff {
		goto oc
	}
	*(*int32)(unsafe.Add(a, uint32(qd))) = Ff + 1
oc:
	Fg = *(*int32)(unsafe.Add(a, uint32(qc)))
	if 1073741823 < Fg {
		goto od
	}
	*(*int32)(unsafe.Add(a, uint32(qc))) = Fg + 1
od:
	Fh = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Fh {
		goto eY
	}
	Fi = Fh + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Fi
	if Fi != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
eY:
	Fj = b
	qe = qd
	Fk = 2
	hZ = qc
	goto n9
oa:
	akb = m.Env.PyObject_SetAttr(m, l0, Fu, c6)
	a = m.M
	Fw = akb
	goto ob
n7:
	ake = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(ake)+uint32(_consts[66])))
	akf = *(*int32)(unsafe.Add(a, uint32(c)))
	FE = *(*int32)(unsafe.Add(a, uint32(akf)+76))
	if FE == 0 {
		goto oe
	}
	akg = m.T0[FE].(func(*base.Module, int32, int32, int32) int32)(m, l0, FD, c7)
	a = m.M
	FF = akg
of:
	FG = 0
	if FG <= FF {
		goto og
	}
	fG = 719
	fH = FG
	fI = c7
	goto E
oe:
	akh = m.Env.PyObject_SetAttr(m, l0, FD, c7)
	a = m.M
	FF = akh
	goto of
og:
	qh = 0
	FH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < FH {
		k = qh
		goto b
	}
	FI = FH + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = FI
	if FI == 0 {
		Sp = qh
		Sq = c7
		goto dJ
	}
	k = qh
	goto b
oh:
	ak4 = m.G1
	ak5 = *(*int32)(unsafe.Add(a, uint32(ak4)+uint32(_consts[78])))
	qz = Fn11493(m, ak5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qz
	GQ = 725
	if qz == 0 {
		cj = GQ
		ck = ce
		goto s
	}
	GR = m.Env.PyObject_IsSubclass(m, d, qz)
	a = m.M
	if GR == -1 {
		cj = GQ
		ck = ce
		goto s
	}
	qA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	GS = *(*int32)(unsafe.Add(a, uint32(qA)))
	if 1073741823 < GS {
		goto eZ
	}
	GT = GS + -1
	*(*int32)(unsafe.Add(a, uint32(qA))) = GT
	if GT != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, qA)
	a = m.M
eZ:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	if GR == a1 {
		goto oi
	}
	GU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < GU {
		goto oj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = GU + 1
oj:
	ak6 = m.G1
	ak7 = *(*int32)(unsafe.Add(a, uint32(ak6)+uint32(_consts[49])))
	GV = Fn11493(m, ak7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = GV
	GW = 726
	qB = 0
	if GV == qB {
		sv = qB
		goto a1
	}
	ak8 = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(ak8)+uint32(_consts[25])))
	ak9 = *(*int32)(unsafe.Add(a, uint32(c)))
	GY = *(*int32)(unsafe.Add(a, uint32(ak9)+72))
	if GY == 0 {
		goto ok
	}
	ala = m.T0[GY].(func(*base.Module, int32, int32) int32)(m, l0, GX)
	a = m.M
	fi = ala
ol:
	if fi == 0 {
		sv = qB
		goto a1
	}
	qC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	alc = *(*int32)(unsafe.Add(a, uint32(qC)+4))
	ald = m.G12
	if alc == ald {
		goto om
	}
	lb = b + 4
	h5 = 0
	lc = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fi
	ale = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fj = Fn11494(m, ale, lb, lc, 0)
	a = m.M
	Fn11476(m, h5)
	a = m.M
	G6 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < G6 {
		goto e0
	}
	G7 = G6 + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = G7
	if G7 != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
e0:
	qG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	G8 = *(*int32)(unsafe.Add(a, uint32(qG)))
	if 1073741823 < G8 {
		goto e1
	}
	G9 = G8 + -1
	*(*int32)(unsafe.Add(a, uint32(qG))) = G9
	if G9 != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, qG)
	a = m.M
e1:
	qH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qH
	if fj == qH {
		sv = qH
		goto a1
	}
	qI = 0
	Ha = Fn11635(m, fj, qI, qI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ha
	if Ha != 0 {
		goto on
	}
	fk = 0
	aa5 = fk
	aa6 = fk
	aa7 = GW
	aa8 = fk
	aa9 = fj
	aba = fk
	abb = l0
	abc = fk
	abd = fk
	abe = qI
	abf = d
	goto bI
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	FL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < FL {
		goto oo
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = FL + 1
oo:
	cf = 722
	akl = m.G1
	akm = *(*int32)(unsafe.Add(a, uint32(akl)+uint32(_consts[49])))
	br = Fn11493(m, akm)
	a = m.M
	if br == 0 {
		cj = cf
		ck = ce
		goto s
	}
	akn = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(akn)+uint32(_consts[25])))
	ako = *(*int32)(unsafe.Add(a, uint32(c)))
	FN = *(*int32)(unsafe.Add(a, uint32(ako)+72))
	if FN == 0 {
		goto op
	}
	akp = m.T0[FN].(func(*base.Module, int32, int32) int32)(m, l0, FM)
	a = m.M
	qi = akp
oq:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qi
	if qi != 0 {
		goto or
	}
	qj = 0
	gK = qj
	gL = cf
	gM = qj
	gN = qj
	gO = br
	gP = ce
	goto x
n1:
	FJ = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < FJ {
		goto e2
	}
	FK = FJ + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = FK
	if FK != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
e2:
	if d != h0 {
		goto oh
	}
	goto eT
op:
	akq = m.Env.PyObject_GetAttr(m, l0, FM)
	a = m.M
	qi = akq
	goto oq
or:
	akr = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aks = m.G12
	if akr == aks {
		goto os
	}
	h1 = br
	FS = b + 4
	qm = 0
	FT = -2147483647
ot:
	*(*int32)(unsafe.Add(a, uint32(b))) = qm
	akt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = akt
	ff = Fn11494(m, h1, FS, FT, 0)
	a = m.M
	Fn11476(m, qm)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	FU = *(*int32)(unsafe.Add(a, uint32(qn)))
	if 1073741823 < FU {
		goto e3
	}
	FV = FU + -1
	*(*int32)(unsafe.Add(a, uint32(qn))) = FV
	if FV != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, qn)
	a = m.M
e3:
	FW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = FW
	FX = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < FX {
		goto e4
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = FY
	if FY != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
e4:
	if ff == 0 {
		w = cf
		x = FW
		goto a
	}
	qo = 0
	cg = Fn11635(m, ff, qo, qo)
	a = m.M
	if cg != 0 {
		goto ou
	}
	c8 = 0
	f0 = ff
	f1 = c8
	f2 = c8
	f3 = cf
	f4 = c8
	f5 = c8
	f6 = c8
	f7 = c8
	f8 = c8
	f9 = qo
	goto C
os:
	qk = *(*int32)(unsafe.Add(a, uint32(br)+8))
	ql = *(*int32)(unsafe.Add(a, uint32(br)+12))
	FO = *(*int32)(unsafe.Add(a, uint32(ql)))
	if 1073741823 < FO {
		goto ov
	}
	*(*int32)(unsafe.Add(a, uint32(ql))) = FO + 1
ov:
	FP = *(*int32)(unsafe.Add(a, uint32(qk)))
	if 1073741823 < FP {
		goto ow
	}
	*(*int32)(unsafe.Add(a, uint32(qk))) = FP + 1
ow:
	FQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < FQ {
		goto e5
	}
	FR = FQ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = FR
	if FR != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
e5:
	h1 = qk
	FS = b
	qm = ql
	FT = 2
	goto ot
ou:
	FZ = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < FZ {
		goto e6
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = F0
	if F0 != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
e6:
	aku = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(aku)+uint32(_consts[79])))
	akv = *(*int32)(unsafe.Add(a, uint32(c)))
	F2 = *(*int32)(unsafe.Add(a, uint32(akv)+72))
	if F2 == 0 {
		goto ox
	}
	akw = m.T0[F2].(func(*base.Module, int32, int32) int32)(m, l0, F1)
	a = m.M
	c9 = akw
oy:
	k6 = 0
	if c9 != 0 {
		goto oz
	}
	F3 = 0
	jO = k6
	jP = cf
	jQ = F3
	jR = F3
	jS = cg
	goto J
ox:
	akx = m.Env.PyObject_GetAttr(m, l0, F1)
	a = m.M
	c9 = akx
	goto oy
oz:
	aky = m.G1
	akz = *(*int32)(unsafe.Add(a, uint32(aky)+uint32(_consts[80])))
	F4 = m.Env.PyNumber_Add(m, akz, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F4
	if F4 == 0 {
		k7 = 0
		jT = c9
		jU = k7
		jV = k6
		jW = cf
		jX = k7
		jY = k7
		jZ = cg
		j0 = k7
		j1 = d
		goto I
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < F5 {
		goto e7
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = F6
	if F6 != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	akA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b))) = akA
	akB = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = akB
	akC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = akC
	akD = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(akD)+uint32(_consts[81])))
	if da == 0 {
		bz = k6
		bA = cf
		bB = cg
		goto p
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < F7 {
		goto oA
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = F7 + 1
oA:
	akE = m.G1
	akF = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[54])))
	db = m.Env.PyObject_VectorcallMethod(m, akF, b, int32(-2147483645), da)
	a = m.M
	akG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11476(m, akG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	F8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < F8 {
		goto e8
	}
	F9 = F8 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = F9
	if F9 != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
e8:
	qp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ga = *(*int32)(unsafe.Add(a, uint32(qp)))
	if 1073741823 < Ga {
		goto e9
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(qp))) = Gb
	if Gb != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, qp)
	a = m.M
e9:
	Gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Gc
	Gd = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < Gd {
		goto fa
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = Ge
	if Ge != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
fa:
	if db == 0 {
		bz = k6
		bA = cf
		bB = Gc
		goto p
	}
	akH = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(akH)+uint32(_consts[82])))
	akI = *(*int32)(unsafe.Add(a, uint32(c)))
	Gg = *(*int32)(unsafe.Add(a, uint32(akI)+76))
	if Gg == 0 {
		goto oB
	}
	akJ = m.T0[Gg].(func(*base.Module, int32, int32, int32) int32)(m, l0, Gf, db)
	a = m.M
	Gh = akJ
oC:
	Gi = 0
	if Gi <= Gh {
		goto oD
	}
	fG = 722
	fH = Gi
	fI = db
	goto E
oB:
	akK = m.Env.PyObject_SetAttr(m, l0, Gf, db)
	a = m.M
	Gh = akK
	goto oC
oD:
	Gj = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < Gj {
		goto fb
	}
	Gk = Gj + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = Gk
	if Gk != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
fb:
	akL = m.G1
	akM = *(*int32)(unsafe.Add(a, uint32(akL)+uint32(_consts[49])))
	Gl = Fn11493(m, akM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Gl
	qq = 0
	qr = 723
	if Gl == qq {
		w = qr
		x = qq
		goto a
	}
	akN = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(akN)+uint32(_consts[25])))
	akO = *(*int32)(unsafe.Add(a, uint32(c)))
	Gn = *(*int32)(unsafe.Add(a, uint32(akO)+72))
	if Gn == 0 {
		goto oE
	}
	akP = m.T0[Gn].(func(*base.Module, int32, int32) int32)(m, l0, Gm)
	a = m.M
	fg = akP
oF:
	if fg == 0 {
		w = qr
		x = qq
		goto a
	}
	qs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	akR = *(*int32)(unsafe.Add(a, uint32(qs)+4))
	akS = m.G12
	if akR == akS {
		goto oG
	}
	k8 = b + 4
	h3 = 0
	k9 = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(b))) = h3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fg
	akT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fh = Fn11494(m, akT, k8, k9, 0)
	a = m.M
	Fn11476(m, h3)
	a = m.M
	Gs = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < Gs {
		goto fc
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = Gt
	if Gt != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
fc:
	qw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Gu = *(*int32)(unsafe.Add(a, uint32(qw)))
	if 1073741823 < Gu {
		goto fd
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(qw))) = Gv
	if Gv != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, qw)
	a = m.M
fd:
	Gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Gw
	if fh == Gw {
		gJ = qr
		goto y
	}
	Gx = 0
	Gy = Fn11635(m, fh, 1, Gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Gy
	if Gy != 0 {
		goto oH
	}
	fG = 723
	fH = Gx
	fI = fh
	goto E
oE:
	akQ = m.Env.PyObject_GetAttr(m, l0, Gm)
	a = m.M
	fg = akQ
	goto oF
oG:
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(qs)+12))
	Go = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < Go {
		goto oI
	}
	*(*int32)(unsafe.Add(a, uint32(h2))) = Go + 1
oI:
	Gp = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < Gp {
		goto oJ
	}
	*(*int32)(unsafe.Add(a, uint32(qt))) = Gp + 1
oJ:
	qu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qt
	qv = 2
	Gq = *(*int32)(unsafe.Add(a, uint32(qu)))
	if 1073741823 < Gq {
		k8 = b
		h3 = h2
		k9 = qv
		goto ba
	}
	Gr = Gq + -1
	*(*int32)(unsafe.Add(a, uint32(qu))) = Gr
	if Gr != 0 {
		k8 = b
		h3 = h2
		k9 = qv
		goto ba
	}
	m.Env.X_Py_Dealloc(m, qu)
	a = m.M
	k8 = b
	h3 = h2
	k9 = qv
	goto ba
oH:
	Gz = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < Gz {
		goto fe
	}
	GA = Gz + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = GA
	if GA != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
fe:
	akU = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(akU)+uint32(_consts[25])))
	GC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	akV = *(*int32)(unsafe.Add(a, uint32(c)))
	GD = *(*int32)(unsafe.Add(a, uint32(akV)+76))
	if GD == 0 {
		goto oK
	}
	akW = m.T0[GD].(func(*base.Module, int32, int32, int32) int32)(m, l0, GB, GC)
	a = m.M
	GE = akW
oL:
	GF = 0
	if GF <= GE {
		goto oM
	}
	bz = 0
	bA = 723
	bB = GF
	goto p
oK:
	akX = m.Env.PyObject_SetAttr(m, l0, GB, GC)
	a = m.M
	GE = akX
	goto oL
oM:
	qx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	GG = *(*int32)(unsafe.Add(a, uint32(qx)))
	if 1073741823 < GG {
		goto ff
	}
	GH = GG + -1
	*(*int32)(unsafe.Add(a, uint32(qx))) = GH
	if GH != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, qx)
	a = m.M
ff:
	GI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = GI
	akY = m.G1
	akZ = *(*int32)(unsafe.Add(a, uint32(akY)+uint32(_consts[83])))
	la = Fn11493(m, akZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = la
	GJ = 724
	if la == GI {
		aI = GJ
		goto i
	}
	ak0 = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(ak0)+uint32(_consts[66])))
	ak1 = *(*int32)(unsafe.Add(a, uint32(c)))
	GL = *(*int32)(unsafe.Add(a, uint32(ak1)+76))
	if GL == 0 {
		goto oN
	}
	ak2 = m.T0[GL].(func(*base.Module, int32, int32, int32) int32)(m, l0, GK, la)
	a = m.M
	GM = ak2
oO:
	if GM < 0 {
		gJ = GJ
		goto y
	}
	qy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	GN = *(*int32)(unsafe.Add(a, uint32(qy)))
	if 1073741823 < GN {
		goto fg
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(qy))) = GO
	if GO != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, qy)
	a = m.M
fg:
	GP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = GP
	k = GP
	goto b
oN:
	ak3 = m.Env.PyObject_SetAttr(m, l0, GK, la)
	a = m.M
	GM = ak3
	goto oO
oi:
	HZ = 729
	alP = m.G1
	alQ = *(*int32)(unsafe.Add(a, uint32(alP)+uint32(_consts[84])))
	fm = Fn11493(m, alQ)
	a = m.M
	if fm == 0 {
		cj = HZ
		ck = a1
		goto s
	}
	H0 = m.Env.PyObject_IsSubclass(m, d, fm)
	a = m.M
	if H0 != -1 {
		goto oP
	}
	lf = 0
	I = fm
	J = lf
	K = HZ
	L = lf
	N = lf
	O = lf
	P = a1
	Q = d
	goto d
ok:
	alb = m.Env.PyObject_GetAttr(m, l0, GX)
	a = m.M
	fi = alb
	goto ol
om:
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(qC)+12))
	GZ = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < GZ {
		goto oQ
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = GZ + 1
oQ:
	G2 = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < G2 {
		goto oR
	}
	*(*int32)(unsafe.Add(a, uint32(qD))) = G2 + 1
oR:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qD
	qF = 2
	G3 = *(*int32)(unsafe.Add(a, uint32(qE)))
	if 1073741823 < G3 {
		lb = b
		h5 = h4
		lc = qF
		goto a9
	}
	G4 = G3 + -1
	*(*int32)(unsafe.Add(a, uint32(qE))) = G4
	if G4 != 0 {
		lb = b
		h5 = h4
		lc = qF
		goto a9
	}
	m.Env.X_Py_Dealloc(m, qE)
	a = m.M
	lb = b
	h5 = h4
	lc = qF
	goto a9
on:
	Hb = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < Hb {
		goto fh
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = Hc
	if Hc != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
fh:
	alf = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(alf)+uint32(_consts[79])))
	alg = *(*int32)(unsafe.Add(a, uint32(c)))
	He = *(*int32)(unsafe.Add(a, uint32(alg)+72))
	if He == 0 {
		goto oS
	}
	alh = m.T0[He].(func(*base.Module, int32, int32) int32)(m, l0, Hd)
	a = m.M
	dc = alh
oT:
	if dc != 0 {
		goto oU
	}
	ld = 0
	Ne = ld
	Nf = ld
	Ng = ld
	Nh = ld
	goto dX
oS:
	ali = m.Env.PyObject_GetAttr(m, l0, Hd)
	a = m.M
	dc = ali
	goto oT
oU:
	alj = m.G1
	alk = *(*int32)(unsafe.Add(a, uint32(alj)+uint32(_consts[80])))
	fl = m.Env.PyNumber_Add(m, alk, dc)
	a = m.M
	if fl == 0 {
		qJ = 0
		Ne = qJ
		Nf = qJ
		Ng = qJ
		Nh = dc
		goto dX
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < Hf {
		goto fi
	}
	Hg = Hf + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = Hg
	if Hg != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
fi:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	all = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = all
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fl
	alm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = alm
	aln = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aln)+uint32(_consts[81])))
	if dd != 0 {
		goto oV
	}
	Hp = fl
	Hq = l0
oW:
	h6 = 0
	aaV = h6
	aaW = Hp
	aaX = 726
	aaY = h6
	aaZ = Hq
	aa0 = h6
	aa1 = h6
	aa2 = h6
	aa3 = d
	goto bJ
oX:
	alr = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(alr)+uint32(_consts[82])))
	als = *(*int32)(unsafe.Add(a, uint32(c)))
	Hs = *(*int32)(unsafe.Add(a, uint32(als)+76))
	if Hs == 0 {
		goto oY
	}
	alt = m.T0[Hs].(func(*base.Module, int32, int32, int32) int32)(m, l0, Hr, qL)
	a = m.M
	Ht = alt
oZ:
	Hu = 0
	if Hu <= Ht {
		goto o0
	}
	bz = 0
	bA = 726
	bB = Hu
	goto p
oV:
	Hh = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < Hh {
		goto o1
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = Hh + 1
o1:
	alo = m.G1
	alp = *(*int32)(unsafe.Add(a, uint32(alo)+uint32(_consts[54])))
	alq = m.Env.PyObject_VectorcallMethod(m, alp, b, int32(-2147483645), dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = alq
	Fn11476(m, l0)
	a = m.M
	qK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Hi = *(*int32)(unsafe.Add(a, uint32(qK)))
	if 1073741823 < Hi {
		goto fj
	}
	Hj = Hi + -1
	*(*int32)(unsafe.Add(a, uint32(qK))) = Hj
	if Hj != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, qK)
	a = m.M
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Hk = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Hk {
		goto fk
	}
	Hl = Hk + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = Hl
	if Hl != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
fk:
	Hm = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < Hm {
		goto fl
	}
	Hn = Hm + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = Hn
	if Hn != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
fl:
	qL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if qL != 0 {
		goto oX
	}
	Ho = 0
	Hp = Ho
	Hq = Ho
	goto oW
oY:
	alu = m.Env.PyObject_SetAttr(m, l0, Hr, qL)
	a = m.M
	Ht = alu
	goto oZ
o0:
	qM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Hv = *(*int32)(unsafe.Add(a, uint32(qM)))
	if 1073741823 < Hv {
		goto fm
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(qM))) = Hw
	if Hw != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, qM)
	a = m.M
fm:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = le
	h7 = 727
	alv = m.G1
	alw = *(*int32)(unsafe.Add(a, uint32(alv)+uint32(_consts[49])))
	bs = Fn11493(m, alw)
	a = m.M
	if bs == le {
		w = h7
		x = le
		goto a
	}
	alx = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(alx)+uint32(_consts[25])))
	aly = *(*int32)(unsafe.Add(a, uint32(c)))
	Hy = *(*int32)(unsafe.Add(a, uint32(aly)+72))
	if Hy == 0 {
		goto o2
	}
	alz = m.T0[Hy].(func(*base.Module, int32, int32) int32)(m, l0, Hx)
	a = m.M
	qN = alz
o3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qN
	if qN != 0 {
		goto o4
	}
	h8 = 0
	fJ = bs
	fK = h8
	fL = h7
	fM = h8
	fN = h8
	fO = h8
	fP = h8
	fQ = le
	goto D
o2:
	alA = m.Env.PyObject_GetAttr(m, l0, Hx)
	a = m.M
	qN = alA
	goto o3
o4:
	alB = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	alC = m.G12
	if alB == alC {
		goto o5
	}
	h9 = bs
	HD = b + 4
	qQ = 0
	HE = -2147483647
o6:
	*(*int32)(unsafe.Add(a, uint32(b))) = qQ
	alD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = alD
	alE = Fn11494(m, h9, HD, HE, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = alE
	Fn11476(m, qQ)
	a = m.M
	qR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	HF = *(*int32)(unsafe.Add(a, uint32(qR)))
	if 1073741823 < HF {
		goto fn
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(qR))) = HG
	if HG != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, qR)
	a = m.M
fn:
	HH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = HH
	HI = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < HI {
		goto fo
	}
	HJ = HI + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = HJ
	if HJ != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
fo:
	HK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if HK == 0 {
		w = h7
		x = HH
		goto a
	}
	qS = 0
	de = Fn11635(m, HK, 1, qS)
	a = m.M
	if de == qS {
		w = h7
		x = qS
		goto a
	}
	qT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	HL = *(*int32)(unsafe.Add(a, uint32(qT)))
	if 1073741823 < HL {
		goto fp
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(qT))) = HM
	if HM != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, qT)
	a = m.M
fp:
	HN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = HN
	alF = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(alF)+uint32(_consts[25])))
	alG = *(*int32)(unsafe.Add(a, uint32(c)))
	HP = *(*int32)(unsafe.Add(a, uint32(alG)+76))
	if HP == HN {
		goto o7
	}
	alH = m.T0[HP].(func(*base.Module, int32, int32, int32) int32)(m, l0, HO, de)
	a = m.M
	HQ = alH
o8:
	if 0 <= HQ {
		goto o9
	}
	ia = 0
	I = de
	J = ia
	K = h7
	L = ia
	N = ia
	O = ia
	P = ia
	Q = d
	goto d
o5:
	qO = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	qP = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Hz = *(*int32)(unsafe.Add(a, uint32(qP)))
	if 1073741823 < Hz {
		goto pa
	}
	*(*int32)(unsafe.Add(a, uint32(qP))) = Hz + 1
pa:
	HA = *(*int32)(unsafe.Add(a, uint32(qO)))
	if 1073741823 < HA {
		goto pb
	}
	*(*int32)(unsafe.Add(a, uint32(qO))) = HA + 1
pb:
	HB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < HB {
		goto fq
	}
	HC = HB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = HC
	if HC != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
fq:
	h9 = qO
	HD = b
	qQ = qP
	HE = 2
	goto o6
o7:
	alI = m.Env.PyObject_SetAttr(m, l0, HO, de)
	a = m.M
	HQ = alI
	goto o8
o9:
	HR = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < HR {
		goto fr
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = HS
	if HS != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
fr:
	HT = 728
	alJ = m.G1
	alK = *(*int32)(unsafe.Add(a, uint32(alJ)+uint32(_consts[85])))
	df = Fn11493(m, alK)
	a = m.M
	if df == 0 {
		sy = HT
		goto a0
	}
	alL = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(alL)+uint32(_consts[66])))
	alM = *(*int32)(unsafe.Add(a, uint32(c)))
	HV = *(*int32)(unsafe.Add(a, uint32(alM)+76))
	if HV == 0 {
		goto pc
	}
	alN = m.T0[HV].(func(*base.Module, int32, int32, int32) int32)(m, l0, HU, df)
	a = m.M
	HW = alN
pd:
	if 0 <= HW {
		goto pe
	}
	ib = 0
	I = df
	J = ib
	K = HT
	L = ib
	N = ib
	O = ib
	P = ib
	Q = d
	goto d
pc:
	alO = m.Env.PyObject_SetAttr(m, l0, HU, df)
	a = m.M
	HW = alO
	goto pd
pe:
	qU = 0
	HX = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < HX {
		k = qU
		goto b
	}
	HY = HX + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = HY
	if HY != 0 {
		k = qU
		goto b
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	k = qU
	goto b
oP:
	H1 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < H1 {
		goto fs
	}
	H2 = H1 + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = H2
	if H2 != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
fs:
	if H0 == 0 {
		goto pf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	H3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < H3 {
		goto pg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = H3 + 1
pg:
	alR = m.G1
	alS = *(*int32)(unsafe.Add(a, uint32(alR)+uint32(_consts[49])))
	bt = Fn11493(m, alS)
	a = m.M
	if bt != 0 {
		goto ph
	}
	dt = 730
	du = a1
	goto v
pf:
	IP = 733
	amt = m.G1
	amu = *(*int32)(unsafe.Add(a, uint32(amt)+uint32(_consts[86])))
	fp = Fn11493(m, amu)
	a = m.M
	if fp == 0 {
		cj = IP
		ck = a1
		goto s
	}
	IQ = m.Env.PyObject_IsSubclass(m, d, fp)
	a = m.M
	if IQ != -1 {
		goto pi
	}
	lj = 0
	I = fp
	J = lj
	K = IP
	L = lj
	N = lj
	O = lj
	P = a1
	Q = d
	goto d
ph:
	alT = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(alT)+uint32(_consts[25])))
	alU = *(*int32)(unsafe.Add(a, uint32(c)))
	H5 = *(*int32)(unsafe.Add(a, uint32(alU)+72))
	if H5 == 0 {
		goto pj
	}
	alV = m.T0[H5].(func(*base.Module, int32, int32) int32)(m, l0, H4)
	a = m.M
	fn = alV
pk:
	if fn != 0 {
		goto pl
	}
	fG = 730
	fH = 0
	fI = bt
	goto E
pj:
	alW = m.Env.PyObject_GetAttr(m, l0, H4)
	a = m.M
	fn = alW
	goto pk
pl:
	alX = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	alY = m.G12
	if alX == alY {
		goto pm
	}
	Ia = b + 4
	qX = 0
	Ib = -2147483647
	ic = bt
pn:
	*(*int32)(unsafe.Add(a, uint32(b))) = qX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fn
	alZ = Fn11494(m, ic, Ia, Ib, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = alZ
	Fn11476(m, qX)
	a = m.M
	Ic = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Ic {
		goto ft
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = Id
	if Id != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ft:
	Ie = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < Ie {
		goto fu
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = If
	if If != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
fu:
	Ig = 730
	Ih = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Ih == 0 {
		sy = Ig
		goto a0
	}
	qY = 0
	dg = Fn11635(m, Ih, qY, qY)
	a = m.M
	if dg == qY {
		aI = Ig
		goto i
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ii = *(*int32)(unsafe.Add(a, uint32(qZ)))
	if 1073741823 < Ii {
		goto fv
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(qZ))) = Ij
	if Ij != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, qZ)
	a = m.M
fv:
	Ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ik
	al0 = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(al0)+uint32(_consts[79])))
	al1 = *(*int32)(unsafe.Add(a, uint32(c)))
	Im = *(*int32)(unsafe.Add(a, uint32(al1)+72))
	if Im == Ik {
		goto po
	}
	al2 = m.T0[Im].(func(*base.Module, int32, int32) int32)(m, l0, Il)
	a = m.M
	lg = al2
pp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lg
	In = 0
	if lg == In {
		goto dY
	}
	al4 = m.G1
	al5 = *(*int32)(unsafe.Add(a, uint32(al4)+uint32(_consts[80])))
	fo = m.Env.PyNumber_Add(m, al5, lg)
	a = m.M
	if fo == 0 {
		goto dY
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Io = *(*int32)(unsafe.Add(a, uint32(q0)))
	if 1073741823 < Io {
		goto fw
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(q0))) = Ip
	if Ip != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, q0)
	a = m.M
fw:
	al6 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
	al7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = al7
	al8 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(al8)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = id
	if id == 0 {
		Iy = fo
		Iz = dg
		goto pq
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < Iq {
		Ir = id
		goto pr
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = Iq + 1
	al9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ir = al9
pr:
	ama = m.G1
	amb = *(*int32)(unsafe.Add(a, uint32(ama)+uint32(_consts[54])))
	dh = m.Env.PyObject_VectorcallMethod(m, amb, b, int32(-2147483645), Ir)
	a = m.M
	amc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11476(m, amc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Is = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < Is {
		goto fx
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = It
	if It != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
fx:
	Iu = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < Iu {
		goto fy
	}
	Iv = Iu + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = Iv
	if Iv != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
fy:
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Iw = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < Iw {
		goto fz
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = Ix
	if Ix != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, q1)
	a = m.M
fz:
	q2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q2
	if dh != 0 {
		goto ps
	}
	Iy = q2
	Iz = q2
pq:
	lh = 0
	aaN = Iy
	aaO = 730
	aaP = lh
	aaQ = Iz
	aaR = lh
	aaS = lh
	aaT = lh
	aaU = d
	goto bK
pm:
	qV = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	qW = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	H6 = *(*int32)(unsafe.Add(a, uint32(qW)))
	if 1073741823 < H6 {
		goto pt
	}
	*(*int32)(unsafe.Add(a, uint32(qW))) = H6 + 1
pt:
	H7 = *(*int32)(unsafe.Add(a, uint32(qV)))
	if 1073741823 < H7 {
		goto pu
	}
	*(*int32)(unsafe.Add(a, uint32(qV))) = H7 + 1
pu:
	H8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < H8 {
		goto fA
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = H9
	if H9 != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
fA:
	Ia = b
	qX = qW
	Ib = 2
	ic = qV
	goto pn
po:
	al3 = m.Env.PyObject_GetAttr(m, l0, Il)
	a = m.M
	lg = al3
	goto pp
ps:
	amd = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(amd)+uint32(_consts[82])))
	ame = *(*int32)(unsafe.Add(a, uint32(c)))
	IB = *(*int32)(unsafe.Add(a, uint32(ame)+76))
	if IB == 0 {
		goto pv
	}
	amf = m.T0[IB].(func(*base.Module, int32, int32, int32) int32)(m, l0, IA, dh)
	a = m.M
	IC = amf
pw:
	ID = 0
	if ID <= IC {
		goto px
	}
	li = 0
	I = dh
	J = li
	K = 730
	L = li
	N = li
	O = ID
	P = li
	Q = d
	goto d
pv:
	amg = m.Env.PyObject_SetAttr(m, l0, IA, dh)
	a = m.M
	IC = amg
	goto pw
px:
	IE = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < IE {
		goto fB
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = IF
	if IF != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
fB:
	amh = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(amh)+uint32(_consts[25])))
	ami = *(*int32)(unsafe.Add(a, uint32(c)))
	IH = *(*int32)(unsafe.Add(a, uint32(ami)+76))
	if IH == 0 {
		goto py
	}
	amj = m.G26
	amk = m.T0[IH].(func(*base.Module, int32, int32, int32) int32)(m, l0, IG, amj)
	a = m.M
	II = amk
pz:
	q3 = 0
	if q3 <= II {
		goto pA
	}
	dt = 731
	du = q3
	goto v
py:
	aml = m.G26
	amm = m.Env.PyObject_SetAttr(m, l0, IG, aml)
	a = m.M
	II = amm
	goto pz
pA:
	IJ = 732
	amn = m.G1
	amo = *(*int32)(unsafe.Add(a, uint32(amn)+uint32(_consts[87])))
	di = Fn11493(m, amo)
	a = m.M
	if di == 0 {
		cj = IJ
		ck = q3
		goto s
	}
	amp = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(amp)+uint32(_consts[66])))
	amq = *(*int32)(unsafe.Add(a, uint32(c)))
	IL = *(*int32)(unsafe.Add(a, uint32(amq)+76))
	if IL == 0 {
		goto pB
	}
	amr = m.T0[IL].(func(*base.Module, int32, int32, int32) int32)(m, l0, IK, di)
	a = m.M
	IM = amr
pC:
	if 0 <= IM {
		goto pD
	}
	ie = 0
	I = di
	J = ie
	K = IJ
	L = ie
	N = ie
	O = ie
	P = ie
	Q = d
	goto d
pB:
	ams = m.Env.PyObject_SetAttr(m, l0, IK, di)
	a = m.M
	IM = ams
	goto pC
pD:
	q4 = 0
	IN = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < IN {
		k = q4
		goto b
	}
	IO = IN + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = IO
	if IO != 0 {
		k = q4
		goto b
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	k = q4
	goto b
pi:
	IR = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < IR {
		goto fC
	}
	IS = IR + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = IS
	if IS != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
fC:
	if IQ == 0 {
		goto pE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	IT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < IT {
		goto pF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = IT + 1
pF:
	amv = m.G1
	amw = *(*int32)(unsafe.Add(a, uint32(amv)+uint32(_consts[49])))
	IU = Fn11493(m, amw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = IU
	bu = 734
	if IU == 0 {
		cj = bu
		ck = a1
		goto s
	}
	amx = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(amx)+uint32(_consts[25])))
	amy = *(*int32)(unsafe.Add(a, uint32(c)))
	IW = *(*int32)(unsafe.Add(a, uint32(amy)+72))
	if IW == 0 {
		goto pG
	}
	amz = m.T0[IW].(func(*base.Module, int32, int32) int32)(m, l0, IV)
	a = m.M
	fq = amz
pH:
	if fq == 0 {
		cj = bu
		ck = a1
		goto s
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	amB = *(*int32)(unsafe.Add(a, uint32(q5)+4))
	amC = m.G12
	if amB == amC {
		goto pI
	}
	lk = b + 4
	ih = 0
	ll = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b))) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fq
	amD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fr = Fn11494(m, amD, lk, ll, 0)
	a = m.M
	Fn11476(m, ih)
	a = m.M
	I1 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < I1 {
		goto fD
	}
	I2 = I1 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = I2
	if I2 != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
fD:
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I3 = *(*int32)(unsafe.Add(a, uint32(q9)))
	if 1073741823 < I3 {
		goto fE
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(q9))) = I4
	if I4 != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, q9)
	a = m.M
fE:
	ra = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ra
	if fr == ra {
		w = bu
		x = ra
		goto a
	}
	rb = 0
	I5 = Fn11635(m, fr, rb, rb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I5
	if I5 != 0 {
		goto pJ
	}
	dj = 0
	f0 = fr
	f1 = dj
	f2 = dj
	f3 = bu
	f4 = dj
	f5 = dj
	f6 = dj
	f7 = dj
	f8 = dj
	f9 = rb
	goto C
pE:
	JP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < JP {
		goto pK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = JP + 1
pK:
	lm = 739
	ane = m.G1
	anf = *(*int32)(unsafe.Add(a, uint32(ane)+uint32(_consts[88])))
	fu = Fn11493(m, anf)
	a = m.M
	if fu != 0 {
		goto pL
	}
	rn = 0
	gK = rn
	gL = lm
	gM = rn
	gN = rn
	gO = d
	gP = a1
	goto x
pG:
	amA = m.Env.PyObject_GetAttr(m, l0, IV)
	a = m.M
	fq = amA
	goto pH
pI:
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(q5)+12))
	IX = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < IX {
		goto pM
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = IX + 1
pM:
	IY = *(*int32)(unsafe.Add(a, uint32(q6)))
	if 1073741823 < IY {
		goto pN
	}
	*(*int32)(unsafe.Add(a, uint32(q6))) = IY + 1
pN:
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q6
	q8 = 2
	IZ = *(*int32)(unsafe.Add(a, uint32(q7)))
	if 1073741823 < IZ {
		lk = b
		ih = ig
		ll = q8
		goto bb
	}
	I0 = IZ + -1
	*(*int32)(unsafe.Add(a, uint32(q7))) = I0
	if I0 != 0 {
		lk = b
		ih = ig
		ll = q8
		goto bb
	}
	m.Env.X_Py_Dealloc(m, q7)
	a = m.M
	lk = b
	ih = ig
	ll = q8
	goto bb
pJ:
	I6 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < I6 {
		goto fF
	}
	I7 = I6 + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = I7
	if I7 != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
fF:
	amE = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(amE)+uint32(_consts[79])))
	amF = *(*int32)(unsafe.Add(a, uint32(c)))
	I9 = *(*int32)(unsafe.Add(a, uint32(amF)+72))
	if I9 == 0 {
		goto pO
	}
	amG = m.T0[I9].(func(*base.Module, int32, int32) int32)(m, l0, I8)
	a = m.M
	dk = amG
pP:
	ii = 0
	if dk == ii {
		lT = ii
		lU = bu
		goto ac
	}
	amI = m.G1
	amJ = *(*int32)(unsafe.Add(a, uint32(amI)+uint32(_consts[80])))
	fs = m.Env.PyNumber_Add(m, amJ, dk)
	a = m.M
	if fs != 0 {
		goto pQ
	}
	ij = 0
	jT = dk
	jU = ij
	jV = ii
	jW = bu
	jX = ij
	jY = ij
	jZ = ij
	j0 = ij
	j1 = d
	goto I
pO:
	amH = m.Env.PyObject_GetAttr(m, l0, I8)
	a = m.M
	dk = amH
	goto pP
pQ:
	Ja = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Ja {
		goto fG
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Jb
	if Jb != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
fG:
	amK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b))) = amK
	amL = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = amL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fs
	amM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = amM
	amN = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(amN)+uint32(_consts[81])))
	if dl == 0 {
		bz = ii
		bA = bu
		bB = fs
		goto p
	}
	Jc = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Jc {
		goto pR
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = Jc + 1
pR:
	amO = m.G1
	amP = *(*int32)(unsafe.Add(a, uint32(amO)+uint32(_consts[54])))
	dm = m.Env.PyObject_VectorcallMethod(m, amP, b, int32(-2147483645), dl)
	a = m.M
	amQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11476(m, amQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	rc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Jd = *(*int32)(unsafe.Add(a, uint32(rc)))
	if 1073741823 < Jd {
		goto fH
	}
	Je = Jd + -1
	*(*int32)(unsafe.Add(a, uint32(rc))) = Je
	if Je != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, rc)
	a = m.M
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Jf = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < Jf {
		goto fI
	}
	Jg = Jf + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = Jg
	if Jg != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
fI:
	Jh = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Jh {
		goto fJ
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Ji
	if Ji != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
fJ:
	if dm == 0 {
		bz = ii
		bA = bu
		bB = 0
		goto p
	}
	amR = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(amR)+uint32(_consts[82])))
	amS = *(*int32)(unsafe.Add(a, uint32(c)))
	Jk = *(*int32)(unsafe.Add(a, uint32(amS)+76))
	if Jk == 0 {
		goto pS
	}
	amT = m.T0[Jk].(func(*base.Module, int32, int32, int32) int32)(m, l0, Jj, dm)
	a = m.M
	Jl = amT
pT:
	if 0 <= Jl {
		goto pU
	}
	ik = 0
	I = dm
	J = ik
	K = bu
	L = ik
	N = ik
	O = ik
	P = ik
	Q = d
	goto d
pS:
	amU = m.Env.PyObject_SetAttr(m, l0, Jj, dm)
	a = m.M
	Jl = amU
	goto pT
pU:
	Jm = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Jm {
		goto fK
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = Jn
	if Jn != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
fK:
	rd = 0
	il = 735
	amV = m.G1
	amW = *(*int32)(unsafe.Add(a, uint32(amV)+uint32(_consts[49])))
	bv = Fn11493(m, amW)
	a = m.M
	if bv == rd {
		w = il
		x = rd
		goto a
	}
	amX = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(amX)+uint32(_consts[25])))
	amY = *(*int32)(unsafe.Add(a, uint32(c)))
	Jp = *(*int32)(unsafe.Add(a, uint32(amY)+72))
	if Jp == 0 {
		goto pV
	}
	amZ = m.T0[Jp].(func(*base.Module, int32, int32) int32)(m, l0, Jo)
	a = m.M
	re = amZ
pW:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = re
	if re != 0 {
		goto pX
	}
	rf = 0
	lY = rf
	lZ = il
	l1 = rf
	l2 = rf
	l3 = bv
	l4 = rd
	goto ab
pV:
	am0 = m.Env.PyObject_GetAttr(m, l0, Jo)
	a = m.M
	re = am0
	goto pW
pX:
	am1 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	am2 = m.G12
	if am1 == am2 {
		goto pY
	}
	im = bv
	ri = 0
	Ju = b + 4
	Jv = -2147483647
pZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = ri
	am3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am3
	ft = Fn11494(m, im, Ju, Jv, 0)
	a = m.M
	Fn11476(m, ri)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Jw = *(*int32)(unsafe.Add(a, uint32(rj)))
	if 1073741823 < Jw {
		goto fL
	}
	Jx = Jw + -1
	*(*int32)(unsafe.Add(a, uint32(rj))) = Jx
	if Jx != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, rj)
	a = m.M
fL:
	Jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Jy
	Jz = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < Jz {
		goto fM
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = JA
	if JA != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
fM:
	if ft == 0 {
		w = il
		x = Jy
		goto a
	}
	JB = 0
	dn = Fn11635(m, ft, 1, JB)
	a = m.M
	if dn != 0 {
		goto p0
	}
	in = 0
	fJ = ft
	fK = in
	fL = il
	fM = in
	fN = in
	fO = in
	fP = in
	fQ = JB
	goto D
pY:
	rg = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	rh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Jq = *(*int32)(unsafe.Add(a, uint32(rh)))
	if 1073741823 < Jq {
		goto p1
	}
	*(*int32)(unsafe.Add(a, uint32(rh))) = Jq + 1
p1:
	Jr = *(*int32)(unsafe.Add(a, uint32(rg)))
	if 1073741823 < Jr {
		goto p2
	}
	*(*int32)(unsafe.Add(a, uint32(rg))) = Jr + 1
p2:
	Js = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Js {
		goto fN
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = Jt
	if Jt != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
fN:
	im = rg
	ri = rh
	Ju = b
	Jv = 2
	goto pZ
p0:
	JC = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < JC {
		goto fO
	}
	JD = JC + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = JD
	if JD != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
fO:
	am4 = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(am4)+uint32(_consts[25])))
	am5 = *(*int32)(unsafe.Add(a, uint32(c)))
	JF = *(*int32)(unsafe.Add(a, uint32(am5)+76))
	if JF == 0 {
		goto p3
	}
	am6 = m.T0[JF].(func(*base.Module, int32, int32, int32) int32)(m, l0, JE, dn)
	a = m.M
	JG = am6
p4:
	if 0 <= JG {
		goto p5
	}
	rk = 0
	jO = rk
	jP = il
	jQ = rk
	jR = rk
	jS = dn
	goto J
p3:
	am7 = m.Env.PyObject_SetAttr(m, l0, JE, dn)
	a = m.M
	JG = am7
	goto p4
p5:
	JH = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < JH {
		goto fP
	}
	JI = JH + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = JI
	if JI != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
fP:
	JJ = 736
	am8 = m.G1
	am9 = *(*int32)(unsafe.Add(a, uint32(am8)+uint32(_consts[89])))
	do = Fn11493(m, am9)
	a = m.M
	if do == 0 {
		dt = JJ
		du = 0
		goto v
	}
	ana = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(ana)+uint32(_consts[66])))
	anb = *(*int32)(unsafe.Add(a, uint32(c)))
	JL = *(*int32)(unsafe.Add(a, uint32(anb)+76))
	if JL == 0 {
		goto p6
	}
	anc = m.T0[JL].(func(*base.Module, int32, int32, int32) int32)(m, l0, JK, do)
	a = m.M
	JM = anc
p7:
	if 0 <= JM {
		goto p8
	}
	rl = 0
	jO = rl
	jP = JJ
	jQ = rl
	jR = rl
	jS = do
	goto J
p6:
	and = m.Env.PyObject_SetAttr(m, l0, JK, do)
	a = m.M
	JM = and
	goto p7
p8:
	rm = 0
	JN = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < JN {
		k = rm
		goto b
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = JO
	if JO != 0 {
		k = rm
		goto b
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	k = rm
	goto b
pL:
	JQ = 0
	JR = Fn11692(m, d, fu)
	a = m.M
	if !(JQ <= JR) {
		ln = 0
		fJ = fu
		fK = ln
		fL = lm
		fM = ln
		fN = ln
		fO = d
		fP = ln
		fQ = JQ
		goto D
	}
	JS = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < JS {
		goto fQ
	}
	JT = JS + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = JT
	if JT != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
fQ:
	if JR != 0 {
		goto p9
	}
	ang = m.G1
	anh = *(*int32)(unsafe.Add(a, uint32(ang)+uint32(_consts[90])))
	fv = Fn11493(m, anh)
	a = m.M
	if fv != 0 {
		goto qa
	}
	lo = 0
	gK = lo
	gL = lm
	gM = lo
	gN = lo
	gO = d
	gP = lo
	goto x
qb:
	KA = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < KA {
		goto fR
	}
	KB = KA + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = KB
	if KB != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
fR:
	if J0 == 0 {
		goto mN
	}
	KC = 0
	KD = m.G5
	KE = *(*int32)(unsafe.Add(a, uint32(KD)))
	if KE <= 1073741823 {
		goto mT
	}
	rC = KD
	rD = KC
	goto a6
ad:
	ank = m.G1
	anl = *(*int32)(unsafe.Add(a, uint32(ank)+uint32(_consts[49])))
	J3 = Fn11493(m, anl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J3
	ro = 0
	io = 740
	if J3 == ro {
		w = io
		x = ro
		goto a
	}
	anm = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(anm)+uint32(_consts[25])))
	ann = *(*int32)(unsafe.Add(a, uint32(c)))
	J5 = *(*int32)(unsafe.Add(a, uint32(ann)+72))
	if J5 == 0 {
		goto qc
	}
	ano = m.T0[J5].(func(*base.Module, int32, int32) int32)(m, l0, J4)
	a = m.M
	fx = ano
qd:
	if fx == 0 {
		w = io
		x = ro
		goto a
	}
	rp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	anq = *(*int32)(unsafe.Add(a, uint32(rp)+4))
	anr = m.G12
	if anq == anr {
		goto qe
	}
	iq = 0
	lr = b + 4
	ls = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fx
	ans = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fy = Fn11494(m, ans, lr, ls, 0)
	a = m.M
	Fn11476(m, iq)
	a = m.M
	Ka = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < Ka {
		goto fS
	}
	Kb = Ka + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = Kb
	if Kb != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
fS:
	rt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Kc = *(*int32)(unsafe.Add(a, uint32(rt)))
	if 1073741823 < Kc {
		goto fT
	}
	Kd = Kc + -1
	*(*int32)(unsafe.Add(a, uint32(rt))) = Kd
	if Kd != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, rt)
	a = m.M
fT:
	ru = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ru
	if fy == ru {
		w = io
		x = ru
		goto a
	}
	rv = 0
	Ke = Fn11635(m, fy, rv, rv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ke
	if Ke != 0 {
		goto qf
	}
	rw = 0
	lY = rw
	lZ = io
	l1 = rw
	l2 = rw
	l3 = fy
	l4 = rv
	goto ab
p9:
	J1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J1 {
		goto ad
	}
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J2
	if J2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto ad
qa:
	JU = Fn11692(m, d, fv)
	a = m.M
	if !(0 <= JU) {
		lp = 0
		I = fv
		J = lp
		K = lm
		L = lp
		N = lp
		O = d
		P = lp
		Q = d
		goto d
	}
	JV = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < JV {
		goto fU
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = JW
	if JW != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
fU:
	JX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < JX {
		goto fV
	}
	JY = JX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = JY
	if JY != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
fV:
	if JU != 0 {
		goto ad
	}
	dp = 0
	JZ = 743
	ani = m.G1
	anj = *(*int32)(unsafe.Add(a, uint32(ani)+uint32(_consts[91])))
	fw = Fn11493(m, anj)
	a = m.M
	if fw == dp {
		lT = dp
		lU = JZ
		goto ac
	}
	J0 = m.Env.PyObject_IsSubclass(m, d, fw)
	a = m.M
	if J0 != -1 {
		goto qb
	}
	lq = 0
	I = fw
	J = dp
	K = JZ
	L = lq
	N = lq
	O = lq
	P = lq
	Q = d
	goto d
qc:
	anp = m.Env.PyObject_GetAttr(m, l0, J4)
	a = m.M
	fx = anp
	goto qd
qe:
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(rp)+12))
	J6 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < J6 {
		goto qg
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = J6 + 1
qg:
	J7 = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < J7 {
		goto qh
	}
	*(*int32)(unsafe.Add(a, uint32(rq))) = J7 + 1
qh:
	rr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rq
	rs = 2
	J8 = *(*int32)(unsafe.Add(a, uint32(rr)))
	if 1073741823 < J8 {
		iq = ip
		lr = b
		ls = rs
		goto bc
	}
	J9 = J8 + -1
	*(*int32)(unsafe.Add(a, uint32(rr))) = J9
	if J9 != 0 {
		iq = ip
		lr = b
		ls = rs
		goto bc
	}
	m.Env.X_Py_Dealloc(m, rr)
	a = m.M
	iq = ip
	lr = b
	ls = rs
	goto bc
qf:
	Kf = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < Kf {
		goto fW
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = Kg
	if Kg != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
fW:
	ant = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(ant)+uint32(_consts[25])))
	Ki = *(*int32)(unsafe.Add(a, uint32(b)+44))
	anu = *(*int32)(unsafe.Add(a, uint32(c)))
	Kj = *(*int32)(unsafe.Add(a, uint32(anu)+76))
	if Kj == 0 {
		goto qi
	}
	anv = m.T0[Kj].(func(*base.Module, int32, int32, int32) int32)(m, l0, Kh, Ki)
	a = m.M
	Kk = anv
qj:
	if Kk < 0 {
		aI = io
		goto i
	}
	rx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Kl = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 1073741823 < Kl {
		goto fX
	}
	Km = Kl + -1
	*(*int32)(unsafe.Add(a, uint32(rx))) = Km
	if Km != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, rx)
	a = m.M
fX:
	ry = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ry
	anx = m.G1
	anz = *(*int32)(unsafe.Add(a, uint32(anx)+uint32(_consts[92])))
	lt = Fn11493(m, anz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lt
	Kn = 741
	if lt == ry {
		w = Kn
		x = ry
		goto a
	}
	anA = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(anA)+uint32(_consts[66])))
	anB = *(*int32)(unsafe.Add(a, uint32(c)))
	Kp = *(*int32)(unsafe.Add(a, uint32(anB)+76))
	if Kp == 0 {
		goto qk
	}
	anC = m.T0[Kp].(func(*base.Module, int32, int32, int32) int32)(m, l0, Ko, lt)
	a = m.M
	Kq = anC
ql:
	if Kq < 0 {
		aI = Kn
		goto i
	}
	rz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Kr = *(*int32)(unsafe.Add(a, uint32(rz)))
	if 1073741823 < Kr {
		goto fY
	}
	Ks = Kr + -1
	*(*int32)(unsafe.Add(a, uint32(rz))) = Ks
	if Ks != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, rz)
	a = m.M
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Kt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Kt {
		goto qm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Kt + 1
qm:
	anE = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(anE)+uint32(_consts[25])))
	anF = *(*int32)(unsafe.Add(a, uint32(c)))
	Kv = *(*int32)(unsafe.Add(a, uint32(anF)+72))
	if Kv == 0 {
		goto qn
	}
	anG = m.T0[Kv].(func(*base.Module, int32, int32) int32)(m, l0, Ku)
	a = m.M
	dq = anG
qo:
	Kw = 0
	ir = 742
	if dq != 0 {
		goto qp
	}
	rA = 0
	lY = rA
	lZ = ir
	l1 = rA
	l2 = rA
	l3 = l0
	l4 = Kw
	goto ab
qi:
	anw = m.Env.PyObject_SetAttr(m, l0, Kh, Ki)
	a = m.M
	Kk = anw
	goto qj
qk:
	anD = m.Env.PyObject_SetAttr(m, l0, Ko, lt)
	a = m.M
	Kq = anD
	goto ql
qn:
	anH = m.Env.PyObject_GetAttr(m, l0, Ku)
	a = m.M
	dq = anH
	goto qo
qp:
	anI = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(anI)+uint32(_consts[79])))
	anJ = *(*int32)(unsafe.Add(a, uint32(c)))
	Ky = *(*int32)(unsafe.Add(a, uint32(anJ)+72))
	if Ky == 0 {
		goto qq
	}
	anK = m.T0[Ky].(func(*base.Module, int32, int32) int32)(m, l0, Kx)
	a = m.M
	ax = anK
qr:
	if ax == 0 {
		goto d0
	}
	rB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	anM = m.G27
	if rB != anM {
		goto qs
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Kz {
		goto qt
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = Kz + 1
qt:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	goto d1
qq:
	anL = m.Env.PyObject_GetAttr(m, l0, Kx)
	a = m.M
	ax = anL
	goto qr
qs:
	anN = m.G26
	if rB != anN {
		goto qu
	}
	anO = m.G26
	anP = *(*int32)(unsafe.Add(a, uint32(anO)+44))
	anQ = m.T0[anP].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	lu = anQ
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lu
	if lu != 0 {
		goto d1
	}
	lv = 0
	M9 = ax
	Na = lv
	Nb = lv
	Nc = lv
	Nd = lv
	goto dZ
qu:
	anR = m.G10
	if rB == anR {
		anS = m.G10
		anT = *(*int32)(unsafe.Add(a, uint32(anS)+44))
		anU = m.T0[anT].(func(*base.Module, int32) int32)(m, ax)
		a = m.M
		lu = anU
		goto fZ
	}
	anV = m.G1
	anW = *(*int32)(unsafe.Add(a, uint32(anV)+uint32(_consts[93])))
	anX = m.Env.PyObject_Format(m, ax, anW)
	a = m.M
	lu = anX
	goto fZ
qv:
	r4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	apr = m.G27
	if r4 != apr {
		goto qw
	}
	Mk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Mk {
		by = d
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Mk + 1
	by = d
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	r5 = 0
	fC = 753
	if by == r5 {
		w = fC
		x = r5
		goto a
	}
	Ml = m.G1
	apD = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = apD
	apE = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = apE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	apF = *(*int32)(unsafe.Add(a, uint32(by)+8))
	Mm = *(*int32)(unsafe.Add(a, uint32(by)+16))
	iz = Fn11688(m, b, 3, apF+36, Mm<<25>>31+int32(uint32(Mm)>>2)&7)
	a = m.M
	if iz == 0 {
		w = fC
		x = r5
		goto a
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Mn = *(*int32)(unsafe.Add(a, uint32(r6)))
	if 1073741823 < Mn {
		goto f0
	}
	Mo = Mn + -1
	*(*int32)(unsafe.Add(a, uint32(r6))) = Mo
	if Mo != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, r6)
	a = m.M
f0:
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iz
	apG = m.G15
	apH = *(*int32)(unsafe.Add(a, uint32(apG)))
	Mp = Fn11494(m, apH, b+32, -2147483647, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Mp
	Mq = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < Mq {
		r7 = Mp
		goto qx
	}
	Mr = Mq + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = Mr
	if Mr != 0 {
		goto qy
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
qy:
	apI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r7 = apI
qx:
	if r7 == 0 {
		w = fC
		x = lR
		goto a
	}
	fD = 0
	Fn11542(m, r7, fD, fD, fD)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ms = *(*int32)(unsafe.Add(a, uint32(r8)))
	if 1073741823 < Ms {
		gI = fD
		jN = fC
		goto K
	}
	Mt = Ms + -1
	*(*int32)(unsafe.Add(a, uint32(r8))) = Mt
	if Mt != 0 {
		gI = fD
		jN = fC
		goto K
	}
	m.Env.X_Py_Dealloc(m, r8)
	a = m.M
	Mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Mu
	aj = fD
	ak = fC
	al = Mu
	goto f
mO:
	an1 = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(an1)+uint32(_consts[96])))
	an2 = *(*int32)(unsafe.Add(a, uint32(c)))
	KH = *(*int32)(unsafe.Add(a, uint32(an2)+72))
	if KH == 0 {
		goto qz
	}
	an3 = m.T0[KH].(func(*base.Module, int32, int32) int32)(m, l0, KG)
	a = m.M
	bw = an3
qA:
	if bw == 0 {
		lT = dp
		lU = lw
		goto ac
	}
	an5 = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(an5)+uint32(_consts[97])))
	an6 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	KJ = *(*int32)(unsafe.Add(a, uint32(an6)+72))
	if KJ == 0 {
		goto qB
	}
	an7 = m.T0[KJ].(func(*base.Module, int32, int32) int32)(m, bw, KI)
	a = m.M
	rE = an7
qC:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rE
	if rE != 0 {
		goto qD
	}
	lx = 0
	I = bw
	J = dp
	K = lw
	L = lx
	N = lx
	O = lx
	P = lx
	Q = d
	goto d
qz:
	an4 = m.Env.PyObject_GetAttr(m, l0, KG)
	a = m.M
	bw = an4
	goto qA
qB:
	an8 = m.Env.PyObject_GetAttr(m, bw, KI)
	a = m.M
	rE = an8
	goto qC
qD:
	KK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < KK {
		goto f1
	}
	KL = KK + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = KL
	if KL != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
f1:
	an9 = m.G18
	fz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if an9 == fz {
		goto f2
	}
	aoa = m.G17
	if fz == aoa {
		goto f2
	}
	aob = m.G5
	if fz != aob {
		goto qE
	}
f2:
	aoc = m.G18
	ly = fz
	KN = base.B2i32(fz != aoc)
qF:
	KO = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < KO {
		goto f3
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = KP
	if KP != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if KN != 0 {
		goto qv
	}
	goto mP
qE:
	KM = m.Env.PyObject_IsTrue(m, fz)
	a = m.M
	if KM < 0 {
		gJ = lw
		goto y
	}
	aod = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ly = aod
	KN = base.B2i32(KM == 0)
	goto qF
mQ:
	aoj = m.Env.PyObject_SetAttr(m, l0, KR, lz)
	a = m.M
	KT = aoj
	goto mR
mS:
	aok = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(aok)+uint32(_consts[55])))
	KY = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < KY {
		lA = rG
		goto qG
	}
	*(*int32)(unsafe.Add(a, uint32(rG))) = KY + 1
	aol = m.G1
	aom = *(*int32)(unsafe.Add(a, uint32(aol)+uint32(_consts[55])))
	lA = aom
qG:
	aon = m.G1
	aoo = *(*int32)(unsafe.Add(a, uint32(aon)+uint32(_consts[49])))
	KZ = Fn11493(m, aoo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = KZ
	if KZ == 0 {
		sa = is
		goto a4
	}
	aop = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(aop)+uint32(_consts[25])))
	aoq = *(*int32)(unsafe.Add(a, uint32(c)))
	K1 = *(*int32)(unsafe.Add(a, uint32(aoq)+72))
	if K1 == 0 {
		goto qH
	}
	aor = m.T0[K1].(func(*base.Module, int32, int32) int32)(m, l0, K0)
	a = m.M
	fA = aor
qI:
	if fA == 0 {
		sa = is
		goto a4
	}
	rH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aot = *(*int32)(unsafe.Add(a, uint32(rH)+4))
	aou = m.G12
	if aot == aou {
		goto qJ
	}
	lB = b + 4
	iu = 0
	lC = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b))) = iu
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fA
	aov = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3 = Fn11494(m, aov, lB, lC, 0)
	a = m.M
	Fn11476(m, iu)
	a = m.M
	K6 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < K6 {
		goto f4
	}
	K7 = K6 + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = K7
	if K7 != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
f4:
	rL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K8 = *(*int32)(unsafe.Add(a, uint32(rL)))
	if 1073741823 < K8 {
		goto f5
	}
	K9 = K8 + -1
	*(*int32)(unsafe.Add(a, uint32(rL))) = K9
	if K9 != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, rL)
	a = m.M
f5:
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lD
	if a3 == lD {
		sa = lD
		goto a4
	}
	La = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	aow = m.G14
	if La == aow {
		goto qK
	}
	aox = m.G13
	if La != aox {
		goto qL
	}
qK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	Lb = 0
	Lc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Lc {
		lG = Lb
		iv = Lb
		goto be
	}
	Ld = Lc + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Ld
	Le = 0
	rN = Ld
	lE = Le
	lF = Le
qM:
	if 1073741823 < rN {
		lG = lE
		iv = lF
		goto be
	}
	Lg = rN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Lg
	if Lg != 0 {
		lG = lE
		iv = lF
		goto be
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	lG = lE
	iv = lF
be:
	Lh = 0
	rO = lG
	rP = lA
	rQ = Lh
	rR = Lh
	ds = rO
	v = rP
	lH = rQ
	lI = rR
qN:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if iv != 0 {
		goto qO
	}
	aoA = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	aoB = m.G14
	Li = *(*int32)(unsafe.Add(a, uint32(iw)+8))
	if aoA != aoB {
		goto qP
	}
	if Li <= ds {
		goto af
	}
	aoC = *(*int32)(unsafe.Add(a, uint32(iw)+12))
	rS = *(*int32)(unsafe.Add(a, uint32(aoC+ds<<2)))
	Lj = *(*int32)(unsafe.Add(a, uint32(rS)))
	if Lj < 1073741824 {
		Ll = Lj
		rU = rS
		goto f6
	}
	rV = rS
f7:
	LG = ds + 1
	ch = rV
qQ:
	Fn11476(m, lI)
	a = m.M
	LH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < LH {
		goto qR
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = LH + 1
qR:
	Fn11476(m, lH)
	a = m.M
	ix = 0
	aoO = m.G1
	aoP = *(*int32)(unsafe.Add(a, uint32(aoO)+uint32(_consts[56])))
	fB = Fn11693(m, v, aoP)
	a = m.M
	if fB != 0 {
		goto qS
	}
	LI = ix
	LJ = v
	LK = ch
qT:
	lJ = 0
	sb = v
	sc = lJ
	sd = lJ
	se = lJ
	sf = lJ
	sg = LI
	sh = LJ
	si = LK
	goto a3
qH:
	aos = m.Env.PyObject_GetAttr(m, l0, K0)
	a = m.M
	fA = aos
	goto qI
qJ:
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+8))
	it = *(*int32)(unsafe.Add(a, uint32(rH)+12))
	K2 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < K2 {
		goto qU
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = K2 + 1
qU:
	K3 = *(*int32)(unsafe.Add(a, uint32(rI)))
	if 1073741823 < K3 {
		goto qV
	}
	*(*int32)(unsafe.Add(a, uint32(rI))) = K3 + 1
qV:
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rI
	rK = 2
	K4 = *(*int32)(unsafe.Add(a, uint32(rJ)))
	if 1073741823 < K4 {
		lB = b
		iu = it
		lC = rK
		goto bd
	}
	K5 = K4 + -1
	*(*int32)(unsafe.Add(a, uint32(rJ))) = K5
	if K5 != 0 {
		lB = b
		iu = it
		lC = rK
		goto bd
	}
	m.Env.X_Py_Dealloc(m, rJ)
	a = m.M
	lB = b
	iu = it
	lC = rK
	goto bd
qL:
	rM = m.Env.PyObject_GetIter(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rM
	if rM == 0 {
		goto d8
	}
	aoy = *(*int32)(unsafe.Add(a, uint32(rM)+4))
	Lf = *(*int32)(unsafe.Add(a, uint32(aoy)+112))
	if Lf == 0 {
		goto d8
	}
	aoz = *(*int32)(unsafe.Add(a, uint32(a3)))
	rN = aoz
	lE = -1
	lF = Lf
	goto qM
qW:
	lQ = 0
	sj = r3
	sk = fB
	sl = lQ
	sm = lQ
	sn = lQ
	so = lQ
	sp = ix
	sq = v
	sr = ch
	goto a2
qS:
	LL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < LL {
		goto f8
	}
	LM = LL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = LM
	if LM != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f8:
	LN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < LN {
		goto qX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = LN + 1
qX:
	aoQ = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(aoQ)+uint32(_consts[79])))
	aoR = *(*int32)(unsafe.Add(a, uint32(c)))
	LP = *(*int32)(unsafe.Add(a, uint32(aoR)+72))
	if LP == 0 {
		goto qY
	}
	aoS = m.T0[LP].(func(*base.Module, int32, int32) int32)(m, l0, LO)
	a = m.M
	an = aoS
qZ:
	if an != 0 {
		goto q0
	}
	lK = 0
	Mx = lK
	My = lK
	Mz = lK
	MA = lK
	goto d9
af:
	rW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Lo = *(*int32)(unsafe.Add(a, uint32(rW)))
	if 1073741823 < Lo {
		goto f9
	}
	Lp = Lo + -1
	*(*int32)(unsafe.Add(a, uint32(rW))) = Lp
	if Lp != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, rW)
	a = m.M
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Lq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Lq {
		goto ga
	}
	Lr = Lq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Lr
	if Lr != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ga:
	Fn11476(m, lH)
	a = m.M
	Fn11476(m, lI)
	a = m.M
	aoG = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(aoG)+uint32(_consts[59])))
	Lt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aoH = *(*int32)(unsafe.Add(a, uint32(c)))
	Lu = *(*int32)(unsafe.Add(a, uint32(aoH)+76))
	if Lu == 0 {
		goto q1
	}
	aoI = m.T0[Lu].(func(*base.Module, int32, int32, int32) int32)(m, l0, Ls, Lt)
	a = m.M
	Lv = aoI
q2:
	Lw = 0
	if Lw <= Lv {
		goto q3
	}
	dt = 749
	du = Lw
	goto v
qO:
	Lm = m.T0[iv].(func(*base.Module, int32) int32)(m, iw)
	a = m.M
	if Lm != 0 {
		LG = ds
		ch = Lm
		goto qQ
	}
	Ln = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ln == 0 {
		goto af
	}
	aoD = m.G25
	aoE = *(*int32)(unsafe.Add(a, uint32(aoD)))
	aoF = Fn11531(m, Ln, aoE)
	a = m.M
	if aoF != 0 {
		goto q4
	}
	LI = 0
	LJ = lH
	LK = lI
	goto qT
f6:
	*(*int32)(unsafe.Add(a, uint32(rU))) = Ll + 1
	rV = rU
	goto f7
qP:
	if Li <= ds {
		goto af
	}
	rT = *(*int32)(unsafe.Add(a, uint32(iw+ds<<2+16)))
	Lk = *(*int32)(unsafe.Add(a, uint32(rT)))
	if 1073741823 < Lk {
		rV = rT
		goto f7
	}
	Ll = Lk
	rU = rT
	goto f6
q4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
q1:
	aoJ = m.Env.PyObject_SetAttr(m, l0, Ls, Lt)
	a = m.M
	Lv = aoJ
	goto q2
q3:
	rX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Lx = *(*int32)(unsafe.Add(a, uint32(rX)))
	if 1073741823 < Lx {
		goto gb
	}
	Ly = Lx + -1
	*(*int32)(unsafe.Add(a, uint32(rX))) = Ly
	if Ly != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, rX)
	a = m.M
gb:
	Lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Lz
	aoK = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(aoK)+uint32(_consts[25])))
	aoL = *(*int32)(unsafe.Add(a, uint32(c)))
	LB = *(*int32)(unsafe.Add(a, uint32(aoL)+76))
	if LB == Lz {
		goto q5
	}
	aoM = m.T0[LB].(func(*base.Module, int32, int32, int32) int32)(m, l0, LA, d)
	a = m.M
	LC = aoM
q6:
	LD = 0
	if LD <= LC {
		goto q7
	}
	dt = 750
	du = LD
	goto v
q5:
	aoN = m.Env.PyObject_SetAttr(m, l0, LA, d)
	a = m.M
	LC = aoN
	goto q6
q7:
	LE = m.G5
	LF = *(*int32)(unsafe.Add(a, uint32(LE)))
	if 1073741824 <= LF {
		r9 = LE
		goto a5
	}
	Mv = LF
	goto ea
qY:
	aoT = m.Env.PyObject_GetAttr(m, l0, LO)
	a = m.M
	an = aoT
	goto qZ
q0:
	rY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aoU = m.G27
	if rY != aoU {
		goto q8
	}
	LQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if LQ <= 1073741823 {
		goto q9
	}
	a4 = an
bf:
	r1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ao7 = m.G27
	if r1 != ao7 {
		goto ra
	}
	LT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < LT {
		bx = v
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = LT + 1
	bx = v
gc:
	apj = m.G1
	apk = *(*int32)(unsafe.Add(a, uint32(apj)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = apk
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	LU = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	apl = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	apm = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	LV = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	LW = 25
	LX = 31
	LY = 2
	LZ = 7
	iy = Fn11688(m, b, 3, apl+apm+1, LV<<(uint(LW)%32)>>(uint(LX)%32)+int32(uint32(LV)>>(uint(LY)%32))&LZ|(LU<<(uint(LW)%32)>>(uint(LX)%32)+int32(uint32(LU)>>(uint(LY)%32))&LZ))
	a = m.M
	if iy != 0 {
		goto rb
	}
	r2 = 0
	L0 = r2
	Ma = r2
	Mb = r2
	Mc = bx
rc:
	Md = 0
	U = Md
	V = a4
	W = fB
	X = L0
	Y = KX
	Z = Ma
	aa = Md
	ab = Mb
	ac = Mc
	ad = ix
	ae = l0
	af = v
	ag = ch
	goto e
gd:
	if 1073741823 < r0 {
		a4 = lM
		goto bf
	}
	LS = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = LS
	if LS != 0 {
		a4 = lM
		goto bf
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	a4 = lM
	goto bf
q8:
	aoV = m.G26
	if rY != aoV {
		goto rd
	}
	aoW = m.G26
	aoX = *(*int32)(unsafe.Add(a, uint32(aoW)+44))
	aoY = m.T0[aoX].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	lL = aoY
ge:
	if lL != 0 {
		goto re
	}
	rZ = 0
	Mx = rZ
	My = rZ
	Mz = rZ
	MA = an
	goto d9
q9:
	LR = LQ + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = LR
	lM = an
	r0 = LR
	goto gd
rd:
	aoZ = m.G10
	if rY == aoZ {
		ao0 = m.G10
		ao1 = *(*int32)(unsafe.Add(a, uint32(ao0)+44))
		ao2 = m.T0[ao1].(func(*base.Module, int32) int32)(m, an)
		a = m.M
		lL = ao2
		goto ge
	}
	ao3 = m.G1
	ao4 = *(*int32)(unsafe.Add(a, uint32(ao3)+uint32(_consts[93])))
	ao5 = m.Env.PyObject_Format(m, an, ao4)
	a = m.M
	lL = ao5
	goto ge
re:
	ao6 = *(*int32)(unsafe.Add(a, uint32(an)))
	lM = lL
	r0 = ao6
	goto gd
rb:
	Me = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Me {
		goto gf
	}
	Mf = Me + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Mf
	if Mf != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
gf:
	Mg = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < Mg {
		goto gg
	}
	Mh = Mg + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = Mh
	if Mh != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	apn = m.G1
	apo = *(*int32)(unsafe.Add(a, uint32(apn)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iy
	r3 = m.Env.PyObject_VectorcallMethod(m, apo, b+28, int32(-2147483645), int32(0))
	a = m.M
	Fn11476(m, l0)
	a = m.M
	Mi = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < Mi {
		goto gh
	}
	Mj = Mi + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = Mj
	if Mj != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
gh:
	if r3 != 0 {
		goto rf
	}
	lP = 0
	MB = lP
	MC = lP
	MD = lP
	ME = lP
	MF = ix
	MG = fB
	MH = v
	MI = ch
	goto d7
ra:
	ao8 = m.G26
	if r1 != ao8 {
		goto rg
	}
	ao9 = m.G26
	apa = *(*int32)(unsafe.Add(a, uint32(ao9)+44))
	apb = m.T0[apa].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	lN = apb
gi:
	if lN != 0 {
		bx = lN
		goto gc
	}
	lO = 0
	L0 = lO
	Ma = lO
	Mb = lO
	Mc = lO
	goto rc
rg:
	apc = m.G10
	if r1 == apc {
		apd = m.G10
		ape = *(*int32)(unsafe.Add(a, uint32(apd)+44))
		apf = m.T0[ape].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		lN = apf
		goto gi
	}
	apg = m.G1
	aph = *(*int32)(unsafe.Add(a, uint32(apg)+uint32(_consts[93])))
	api = m.Env.PyObject_Format(m, v, aph)
	a = m.M
	lN = api
	goto gi
rf:
	app = *(*int32)(unsafe.Add(a, uint32(b)+44))
	apq = Fn11651(m, app, r3)
	a = m.M
	if apq == 0 {
		rO = LG
		rP = fB
		rQ = v
		rR = ch
		ds = rO
		v = rP
		lH = rQ
		lI = rR
		goto qN
	}
	goto qW
qw:
	aps = m.G26
	if r4 == aps {
		apt = m.G26
		apu = *(*int32)(unsafe.Add(a, uint32(apt)+44))
		apv = m.T0[apu].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		by = apv
		goto ae
	}
	apw = m.G10
	if r4 == apw {
		apx = m.G10
		apy = *(*int32)(unsafe.Add(a, uint32(apx)+44))
		apz = m.T0[apy].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		by = apz
		goto ae
	}
	apA = m.G1
	apB = *(*int32)(unsafe.Add(a, uint32(apA)+uint32(_consts[93])))
	apC = m.Env.PyObject_Format(m, d, apB)
	a = m.M
	by = apC
	goto ae
mt:
	apU = m.Env.PyObject_SetAttr(m, l0, M4, ci)
	a = m.M
	M6 = apU
	goto mu
mv:
	su = 0
	M7 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < M7 {
		k = su
		goto b
	}
	M8 = M7 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = M8
	if M8 != 0 {
		k = su
		goto b
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	k = su
	goto b
Z:
	sR = 0
	sS = 712
	aqG = m.G1
	aqH = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[49])))
	bF = Fn11493(m, aqH)
	a = m.M
	if bF == sR {
		OS = sR
		goto gj
	}
	aqI = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(aqI)+uint32(_consts[25])))
	aqJ = *(*int32)(unsafe.Add(a, uint32(c)))
	Ot = *(*int32)(unsafe.Add(a, uint32(aqJ)+72))
	if Ot == 0 {
		goto rh
	}
	aqK = m.T0[Ot].(func(*base.Module, int32, int32) int32)(m, l0, Os)
	a = m.M
	sT = aqK
ri:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sT
	if sT != 0 {
		goto rj
	}
	iI = 0
	OT = bF
	OU = iI
	OV = iI
	OW = iI
	OX = iI
	OY = iI
	OZ = sR
rk:
	f0 = 0
	f1 = OT
	f2 = OU
	f3 = sS
	f4 = OV
	f5 = g
	f6 = OW
	f7 = OX
	f8 = OY
	f9 = OZ
	goto C
md:
	apY = m.Env.PyObject_GetAttr(m, l0, No)
	a = m.M
	R = apY
	goto me
mg:
	*(*int32)(unsafe.Add(a, uint32(sz))) = Nr + 1
	ap0 = m.G1
	ap1 = *(*int32)(unsafe.Add(a, uint32(ap0)+uint32(_consts[55])))
	l5 = ap1
	goto mh
mj:
	sA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Nt = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < Nt {
		goto rl
	}
	*(*int32)(unsafe.Add(a, uint32(iE))) = Nt + 1
rl:
	Nu = *(*int32)(unsafe.Add(a, uint32(sA)))
	if 1073741823 < Nu {
		goto rm
	}
	*(*int32)(unsafe.Add(a, uint32(sA))) = Nu + 1
rm:
	sB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sA
	sC = 1
	Nv = *(*int32)(unsafe.Add(a, uint32(sB)))
	if 1073741823 < Nv {
		iF = iE
		l6 = b
		l7 = sC
		goto aX
	}
	Nw = Nv + -1
	*(*int32)(unsafe.Add(a, uint32(sB))) = Nw
	if Nw != 0 {
		iF = iE
		l6 = b
		l7 = sC
		goto aX
	}
	m.Env.X_Py_Dealloc(m, sB)
	a = m.M
	iF = iE
	l6 = b
	l7 = sC
	goto aX
ml:
	sE = m.Env.PyObject_GetIter(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sE
	if sE == 0 {
		goto dS
	}
	ap7 = *(*int32)(unsafe.Add(a, uint32(sE)+4))
	NF = *(*int32)(unsafe.Add(a, uint32(ap7)+112))
	if NF == 0 {
		goto dS
	}
	ap8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	sF = ap8
	l9 = -1
	ma = NF
	goto mm
aa:
	sK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	NO = *(*int32)(unsafe.Add(a, uint32(sK)))
	if 1073741823 < NO {
		goto gk
	}
	NP = NO + -1
	*(*int32)(unsafe.Add(a, uint32(sK))) = NP
	if NP != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, sK)
	a = m.M
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	NQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < NQ {
		goto gl
	}
	NR = NQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = NR
	if NR != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
gl:
	Fn11476(m, fR)
	a = m.M
	Fn11476(m, fS)
	a = m.M
	aqf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b))) = aqf
	aqg = m.G1
	aqh = *(*int32)(unsafe.Add(a, uint32(aqg)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	NS = 0
	md = m.Env.PyObject_VectorcallMethod(m, aqh, b, int32(-2147483646), NS)
	a = m.M
	aqi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11476(m, aqi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = NS
	NT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < NT {
		goto gm
	}
	NU = NT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = NU
	if NU != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
gm:
	NV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < NV {
		goto gn
	}
	NW = NV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = NW
	if NW != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
gn:
	if md == 0 {
		goto dR
	}
	NX = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < NX {
		goto Z
	}
	NY = NX + -1
	*(*int32)(unsafe.Add(a, uint32(md))) = NY
	if NY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, md)
	a = m.M
	goto Z
mn:
	NM = m.T0[iG].(func(*base.Module, int32) int32)(m, iH)
	a = m.M
	if NM != 0 {
		me = bD
		a6 = NM
		goto mp
	}
	NN = m.Env.PyErr_Occurred(m)
	a = m.M
	if NN == 0 {
		goto aa
	}
	aqc = m.G25
	aqd = *(*int32)(unsafe.Add(a, uint32(aqc)))
	aqe = Fn11531(m, NN, aqd)
	a = m.M
	if aqe != 0 {
		goto rn
	}
	mc = 0
	i3 = ah
	i4 = mc
	i5 = bC
	i6 = mc
	i7 = g
	i8 = mc
	i9 = h
	ja = mc
	jb = R
	jc = fR
	jd = fS
	goto N
dV:
	*(*int32)(unsafe.Add(a, uint32(sI))) = NL + 1
	sJ = sI
	goto dW
mo:
	if NI <= bD {
		goto aa
	}
	sH = *(*int32)(unsafe.Add(a, uint32(iH+bD<<2+16)))
	NK = *(*int32)(unsafe.Add(a, uint32(sH)))
	if 1073741823 < NK {
		sJ = sH
		goto dW
	}
	NL = NK
	sI = sH
	goto dV
rn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bg:
	aqx = m.G1
	aqy = *(*int32)(unsafe.Add(a, uint32(aqx)+uint32(_consts[100])))
	cl = m.Env.PyUnicode_Concat(m, aqy, dz)
	a = m.M
	if cl != 0 {
		goto ro
	}
	mg = 0
	U = sL
	V = dz
	W = ah
	X = mg
	Y = bC
	Z = mg
	aa = g
	ab = mg
	ac = bE
	ad = mg
	ae = R
	af = h
	ag = a6
	goto e
mr:
	N0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N0 {
		goto gp
	}
	N1 = N0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N1
	if N1 != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
gp:
	sN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aql = m.G27
	if sN != aql {
		goto rp
	}
	N2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N2 {
		dz = h
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N2 + 1
	dz = h
	goto bg
rp:
	aqm = m.G26
	if sN != aqm {
		goto rq
	}
	aqn = m.G26
	aqo = *(*int32)(unsafe.Add(a, uint32(aqn)+44))
	aqp = m.T0[aqo].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	mf = aqp
gq:
	if mf != 0 {
		dz = mf
		goto bg
	}
	sO = 0
	N3 = sO
	N4 = sO
	N5 = sO
	N6 = bE
	goto ms
rq:
	aqq = m.G10
	if sN == aqq {
		aqr = m.G10
		aqs = *(*int32)(unsafe.Add(a, uint32(aqr)+44))
		aqt = m.T0[aqs].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		mf = aqt
		goto gq
	}
	aqu = m.G1
	aqv = *(*int32)(unsafe.Add(a, uint32(aqu)+uint32(_consts[93])))
	aqw = m.Env.PyObject_Format(m, h, aqv)
	a = m.M
	mf = aqw
	goto gq
ro:
	N8 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < N8 {
		goto gr
	}
	N9 = N8 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = N9
	if N9 != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
gr:
	aqz = m.G1
	aqA = *(*int32)(unsafe.Add(a, uint32(aqz)+uint32(_consts[101])))
	cm = Fn11493(m, aqA)
	a = m.M
	if cm == 0 {
		SR = sL
		SS = ah
		ST = bC
		SU = g
		SV = bE
		SW = cl
		SX = R
		SY = h
		SZ = a6
		goto dH
	}
	aqB = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aqC = m.G12
	if aqB == aqC {
		goto rr
	}
	Oe = -2147483647
	Of = b + 4
	fT = cm
	mh = 0
rs:
	aqD = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aqD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(b))) = mh
	aqE = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(aqE)+uint32(_consts[102])))
	if dA != 0 {
		goto rt
	}
	Om = mh
	On = fT
ru:
	i3 = ah
	i4 = Om
	i5 = bC
	i6 = 0
	i7 = g
	i8 = On
	i9 = bE
	ja = cl
	jb = R
	jc = h
	jd = a6
	goto N
rr:
	sP = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	sQ = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	Oa = *(*int32)(unsafe.Add(a, uint32(sQ)))
	if 1073741823 < Oa {
		goto rv
	}
	*(*int32)(unsafe.Add(a, uint32(sQ))) = Oa + 1
rv:
	Ob = *(*int32)(unsafe.Add(a, uint32(sP)))
	if 1073741823 < Ob {
		goto rw
	}
	*(*int32)(unsafe.Add(a, uint32(sP))) = Ob + 1
rw:
	Oc = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < Oc {
		goto gs
	}
	Od = Oc + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = Od
	if Od != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
gs:
	Oe = 2
	Of = b
	fT = sP
	mh = sQ
	goto rs
rx:
	aqF = m.Env.PyDict_SetItem(m, ah, cl, fU)
	a = m.M
	if aqF == 0 {
		goto ry
	}
	S0 = 0
	S1 = fU
	S2 = ah
	S3 = bC
	S4 = g
	S5 = bE
	S6 = cl
	S7 = R
	S8 = h
	S9 = a6
	goto dG
rt:
	Og = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Og {
		goto rz
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = Og + 1
rz:
	fU = m.Env.PyObject_Vectorcall(m, fT, Of, Oe, dA)
	a = m.M
	Fn11476(m, mh)
	a = m.M
	Oh = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Oh {
		goto gt
	}
	Oi = Oh + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Oi
	if Oi != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
gt:
	Oj = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < Oj {
		goto gu
	}
	Ok = Oj + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = Ok
	if Ok != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
gu:
	if fU != 0 {
		goto rx
	}
	Ol = 0
	Om = Ol
	On = Ol
	goto ru
ry:
	Oo = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < Oo {
		goto gv
	}
	Op = Oo + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = Op
	if Op != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
gv:
	Oq = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < Oq {
		dv = me
		dw = bE
		dx = h
		dy = a6
		bD = dv
		h = dw
		fR = dx
		fS = dy
		goto aZ
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = Or
	if Or != 0 {
		dv = me
		dw = bE
		dx = h
		dy = a6
		bD = dv
		h = dw
		fR = dx
		fS = dy
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	dv = me
	dw = bE
	dx = h
	dy = a6
	bD = dv
	h = dw
	fR = dx
	fS = dy
	goto aZ
gj:
	fZ = 0
	OT = fZ
	OU = fZ
	OV = fZ
	OW = fZ
	OX = fZ
	OY = fZ
	OZ = OS
	goto rk
rh:
	aqL = m.Env.PyObject_GetAttr(m, l0, Os)
	a = m.M
	sT = aqL
	goto ri
rj:
	aqM = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aqN = m.G12
	if aqM == aqN {
		goto rA
	}
	iJ = bF
	Oy = b + 4
	sW = 0
	Oz = -2147483647
rB:
	*(*int32)(unsafe.Add(a, uint32(b))) = sW
	aqO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aqO
	fV = Fn11494(m, iJ, Oy, Oz, 0)
	a = m.M
	Fn11476(m, sW)
	a = m.M
	sX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	OA = *(*int32)(unsafe.Add(a, uint32(sX)))
	if 1073741823 < OA {
		goto gw
	}
	OB = OA + -1
	*(*int32)(unsafe.Add(a, uint32(sX))) = OB
	if OB != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, sX)
	a = m.M
gw:
	OC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = OC
	OD = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < OD {
		goto gx
	}
	OE = OD + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = OE
	if OE != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
gx:
	if fV == 0 {
		OS = OC
		goto gj
	}
	sY = 0
	dB = Fn11635(m, fV, sY, sY)
	a = m.M
	if dB != 0 {
		goto rC
	}
	fW = 0
	f0 = fV
	f1 = fW
	f2 = fW
	f3 = sS
	f4 = fW
	f5 = g
	f6 = fW
	f7 = fW
	f8 = fW
	f9 = sY
	goto C
rA:
	sU = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	sV = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	Ou = *(*int32)(unsafe.Add(a, uint32(sV)))
	if 1073741823 < Ou {
		goto rD
	}
	*(*int32)(unsafe.Add(a, uint32(sV))) = Ou + 1
rD:
	Ov = *(*int32)(unsafe.Add(a, uint32(sU)))
	if 1073741823 < Ov {
		goto rE
	}
	*(*int32)(unsafe.Add(a, uint32(sU))) = Ov + 1
rE:
	Ow = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < Ow {
		goto gy
	}
	Ox = Ow + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = Ox
	if Ox != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
gy:
	iJ = sU
	Oy = b
	sW = sV
	Oz = 2
	goto rB
rC:
	OF = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < OF {
		goto gz
	}
	OG = OF + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = OG
	if OG != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
gz:
	aqP = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(aqP)+uint32(_consts[25])))
	aqQ = *(*int32)(unsafe.Add(a, uint32(c)))
	OI = *(*int32)(unsafe.Add(a, uint32(aqQ)+76))
	if OI == 0 {
		goto rF
	}
	aqR = m.T0[OI].(func(*base.Module, int32, int32, int32) int32)(m, l0, OH, dB)
	a = m.M
	OJ = aqR
rG:
	if 0 <= OJ {
		goto rH
	}
	fX = 0
	cD = fX
	cE = dB
	cF = fX
	cG = sS
	cH = fX
	cI = g
	cJ = fX
	cK = fX
	cL = fX
	cM = d
	goto q
rF:
	aqS = m.Env.PyObject_SetAttr(m, l0, OH, dB)
	a = m.M
	OJ = aqS
	goto rG
rH:
	OK = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < OK {
		goto gA
	}
	OL = OK + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = OL
	if OL != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
gA:
	OM = 713
	aqT = m.G1
	aqU = *(*int32)(unsafe.Add(a, uint32(aqT)+uint32(_consts[103])))
	dC = Fn11493(m, aqU)
	a = m.M
	if dC == 0 {
		iR = OM
		iS = g
		iT = 0
		goto O
	}
	aqV = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(aqV)+uint32(_consts[66])))
	aqW = *(*int32)(unsafe.Add(a, uint32(c)))
	OO = *(*int32)(unsafe.Add(a, uint32(aqW)+76))
	if OO == 0 {
		goto rI
	}
	aqX = m.T0[OO].(func(*base.Module, int32, int32, int32) int32)(m, l0, ON, dC)
	a = m.M
	OP = aqX
rJ:
	if 0 <= OP {
		goto rK
	}
	fY = 0
	cD = fY
	cE = dC
	cF = fY
	cG = OM
	cH = fY
	cI = g
	cJ = fY
	cK = fY
	cL = fY
	cM = d
	goto q
rI:
	aqY = m.Env.PyObject_SetAttr(m, l0, ON, dC)
	a = m.M
	OP = aqY
	goto rJ
rK:
	OQ = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < OQ {
		k = g
		goto b
	}
	OR = OQ + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = OR
	if OR != 0 {
		k = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	k = g
	goto b
gB:
	QI = 0
	U = QI
	V = QI
	W = G
	X = QB
	Y = iK
	Z = QC
	aa = l
	ab = QD
	ac = QE
	ad = QF
	ae = G
	af = QG
	ag = QH
	goto e
gC:
	tw = 0
	U = Qz
	V = S
	W = G
	X = tw
	Y = iK
	Z = tw
	aa = l
	ab = tw
	ac = dI
	ad = QA
	ae = G
	af = j
	ag = bH
	goto e
gD:
	mD = 0
	U = s8
	V = S
	W = G
	X = mD
	Y = iK
	Z = mD
	aa = l
	ab = mD
	ac = dI
	ad = mD
	ae = G
	af = j
	ag = bH
	goto e
bh:
	U = 0
	V = to
	W = G
	X = tp
	Y = iK
	Z = tq
	aa = l
	ab = tr
	ac = ts
	ad = tt
	ae = G
	af = tu
	ag = tv
	goto e
Y:
	arM = m.G1
	arN = *(*int32)(unsafe.Add(a, uint32(arM)+uint32(_consts[49])))
	P9 = Fn11493(m, arN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P9
	td = 0
	iO = 702
	if P9 == td {
		mB = iO
		mC = td
		goto ag
	}
	arO = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(arO)+uint32(_consts[25])))
	arP = *(*int32)(unsafe.Add(a, uint32(c)))
	Qb = *(*int32)(unsafe.Add(a, uint32(arP)+72))
	if Qb == 0 {
		goto rL
	}
	arQ = m.T0[Qb].(func(*base.Module, int32, int32) int32)(m, l0, Qa)
	a = m.M
	gh = arQ
rM:
	if gh == 0 {
		mB = iO
		mC = td
		goto ag
	}
	te = *(*int32)(unsafe.Add(a, uint32(b)+40))
	arS = *(*int32)(unsafe.Add(a, uint32(te)+4))
	arT = m.G12
	if arS == arT {
		goto rN
	}
	my = b + 4
	iQ = 0
	mz = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b))) = iQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	arU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gi = Fn11494(m, arU, my, mz, 0)
	a = m.M
	Fn11476(m, iQ)
	a = m.M
	Qg = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < Qg {
		goto gE
	}
	Qh = Qg + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = Qh
	if Qh != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
gE:
	ti = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qi = *(*int32)(unsafe.Add(a, uint32(ti)))
	if 1073741823 < Qi {
		goto gF
	}
	Qj = Qi + -1
	*(*int32)(unsafe.Add(a, uint32(ti))) = Qj
	if Qj != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, ti)
	a = m.M
gF:
	tj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tj
	if gi == tj {
		mB = iO
		mC = tj
		goto ag
	}
	tk = 0
	Qk = Fn11635(m, gi, tk, tk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Qk
	if Qk != 0 {
		goto rO
	}
	gj = 0
	bP = b
	bQ = gi
	bR = gj
	bS = gj
	bT = iO
	bU = gj
	bV = l
	bW = gj
	bX = gj
	bY = gj
	bZ = tk
	b0 = d
	goto n
ma:
	aq2 = m.Env.PyObject_GetAttr(m, l0, O2)
	a = m.M
	G = aq2
	goto mb
mc:
	O4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < O4 {
		goto rP
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = O4 + 1
rP:
	O5 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O5
	iK = 699
	if O5 != 0 {
		goto rQ
	}
	gb = 0
	Pe = gb
	Pf = gb
	Pg = gb
	Ph = gb
	Pi = gb
	Pj = gb
rR:
	QB = Pe
	QC = Pf
	QD = Pg
	QE = Ph
	QF = 0
	QG = Pi
	QH = Pj
	goto gB
rS:
	Pk = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ara = m.G14
	if Pk == ara {
		goto rT
	}
	arb = m.G13
	if Pk != arb {
		goto rU
	}
rT:
	Pl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if Pl <= 1073741823 {
		goto rV
	}
	S = aD
	mr = 0
	iN = 0
bj:
	Pq = 0
	dE = Pq
	dF = iL
	dG = Pq
	dH = mr
	gd = dE
	j = dF
	ge = dG
	bG = dH
bk:
	if iN != 0 {
		goto rW
	}
	are = *(*int32)(unsafe.Add(a, uint32(S)+4))
	arf = m.G14
	Pr = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if are != arf {
		goto rX
	}
	if Pr <= bG {
		goto ah
	}
	arg = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s3 = *(*int32)(unsafe.Add(a, uint32(arg+bG<<2)))
	Ps = *(*int32)(unsafe.Add(a, uint32(s3)))
	if Ps < 1073741824 {
		Pu = Ps
		s5 = s3
		goto gG
	}
	s6 = s3
gH:
	mu = bG + 1
	bH = s6
rY:
	Fn11476(m, gd)
	a = m.M
	PJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < PJ {
		goto rZ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = PJ + 1
rZ:
	Fn11476(m, ge)
	a = m.M
	s8 = 0
	arn = m.G1
	aro = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[56])))
	dI = Fn11693(m, j, aro)
	a = m.M
	if dI != 0 {
		goto r0
	}
	mv = 0
	U = s8
	V = S
	W = G
	X = mv
	Y = iK
	Z = mv
	aa = l
	ab = mv
	ac = j
	ad = mv
	ae = G
	af = j
	ag = bH
	goto e
rQ:
	aq3 = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(aq3)+uint32(_consts[55])))
	O6 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	if O6 <= 1073741823 {
		goto r1
	}
	iL = sZ
r2:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	O7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O7 {
		goto r3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O7 + 1
r3:
	aq6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aq7 = m.G12
	if aq6 == aq7 {
		goto r4
	}
	dD = l
	mi = b + 4
	mj = -2147483648
bl:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gc
	aq8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq8
	aD = Fn11494(m, dD, mi, mj, gc)
	a = m.M
	aq9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11476(m, aq9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gc
	Pc = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Pc {
		goto gI
	}
	Pd = Pc + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = Pd
	if Pd != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
gI:
	if aD != 0 {
		goto rS
	}
	mk = 0
	Pe = mk
	Pf = mk
	Pg = mk
	Ph = iL
	Pi = gc
	Pj = mk
	goto rR
r1:
	*(*int32)(unsafe.Add(a, uint32(sZ))) = O6 + 1
	aq4 = m.G1
	aq5 = *(*int32)(unsafe.Add(a, uint32(aq4)+uint32(_consts[55])))
	iL = aq5
	goto r2
r4:
	s0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s0
	iM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O8 = *(*int32)(unsafe.Add(a, uint32(s0)))
	if 1073741823 < O8 {
		goto r5
	}
	*(*int32)(unsafe.Add(a, uint32(s0))) = O8 + 1
r5:
	O9 = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < O9 {
		goto r6
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = O9 + 1
r6:
	s1 = 1
	Pa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Pa {
		dD = iM
		mi = b
		mj = s1
		goto bl
	}
	Pb = Pa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Pb
	if Pb != 0 {
		dD = iM
		mi = b
		mj = s1
		goto bl
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	dD = iM
	mi = b
	mj = s1
	goto bl
gJ:
	if 1073741823 < s2 {
		S = mo
		mr = mp
		iN = mq
		goto bj
	}
	Pp = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Pp
	if Pp != 0 {
		S = mo
		mr = mp
		iN = mq
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	S = mo
	mr = mp
	iN = mq
	goto bj
rU:
	ml = m.Env.PyObject_GetIter(m, aD)
	a = m.M
	if ml != 0 {
		goto r7
	}
	mm = 0
	QB = mm
	QC = mm
	QD = mm
	QE = iL
	QF = aD
	QG = gc
	QH = mm
	goto gB
rV:
	Pm = Pl + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Pm
	Pn = 0
	s2 = Pm
	mo = aD
	mp = Pn
	mq = Pn
	goto gJ
r7:
	arc = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	Po = *(*int32)(unsafe.Add(a, uint32(arc)+112))
	if Po == 0 {
		mn = 0
		to = ml
		tp = mn
		tq = mn
		tr = mn
		ts = iL
		tt = aD
		tu = gc
		tv = mn
		goto bh
	}
	ard = *(*int32)(unsafe.Add(a, uint32(aD)))
	s2 = ard
	mo = ml
	mp = -1
	mq = Po
	goto gJ
ah:
	Px = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Px {
		goto gK
	}
	Py = Px + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = Py
	if Py != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
gK:
	Pz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Pz {
		goto gL
	}
	PA = Pz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = PA
	if PA != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
gL:
	Fn11476(m, ge)
	a = m.M
	Fn11476(m, gd)
	a = m.M
	ark = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ark
	arl = m.G1
	arm = *(*int32)(unsafe.Add(a, uint32(arl)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	mt = m.Env.PyObject_VectorcallMethod(m, arm, b, int32(-2147483646), int32(0))
	a = m.M
	PB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < PB {
		goto gM
	}
	PC = PB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = PC
	if PC != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
gM:
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	PD = *(*int32)(unsafe.Add(a, uint32(s7)))
	if 1073741823 < PD {
		goto gN
	}
	PE = PD + -1
	*(*int32)(unsafe.Add(a, uint32(s7))) = PE
	if PE != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, s7)
	a = m.M
gN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	PF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < PF {
		goto gO
	}
	PG = PF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = PG
	if PG != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
gO:
	if mt != 0 {
		goto r8
	}
	gt = 698
	gu = l
	goto B
rW:
	Pv = m.T0[iN].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if Pv != 0 {
		mu = bG
		bH = Pv
		goto rY
	}
	Pw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Pw == 0 {
		goto ah
	}
	arh = m.G25
	ari = *(*int32)(unsafe.Add(a, uint32(arh)))
	arj = Fn11531(m, Pw, ari)
	a = m.M
	if arj != 0 {
		goto r9
	}
	ms = 0
	to = S
	tp = ms
	tq = ms
	tr = ms
	ts = j
	tt = ms
	tu = ge
	tv = gd
	goto bh
gG:
	*(*int32)(unsafe.Add(a, uint32(s5))) = Pu + 1
	s6 = s5
	goto gH
rX:
	if Pr <= bG {
		goto ah
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(S+16+bG<<2)))
	Pt = *(*int32)(unsafe.Add(a, uint32(s4)))
	if 1073741823 < Pt {
		s6 = s4
		goto gH
	}
	Pu = Pt
	s5 = s4
	goto gG
r9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
r8:
	PH = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < PH {
		goto Y
	}
	PI = PH + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = PI
	if PI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
	goto Y
r0:
	PK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < PK {
		goto gP
	}
	PL = PK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = PL
	if PL != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
gP:
	s9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	arp = m.G27
	if s9 != arp {
		goto sa
	}
	PM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < PM {
		dJ = j
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = PM + 1
	dJ = j
gQ:
	arB = m.G1
	arC = *(*int32)(unsafe.Add(a, uint32(arB)+uint32(_consts[104])))
	PN = m.Env.PyUnicode_Concat(m, arC, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = PN
	if PN == 0 {
		Qz = s8
		QA = dJ
		goto gC
	}
	PO = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < PO {
		goto gR
	}
	PP = PO + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = PP
	if PP != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
gR:
	arD = m.G1
	arE = *(*int32)(unsafe.Add(a, uint32(arD)+uint32(_consts[101])))
	cn = Fn11493(m, arE)
	a = m.M
	if cn == 0 {
		goto gD
	}
	arF = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	arG = m.G12
	if arF == arG {
		goto sb
	}
	gf = cn
	PU = b + 4
	PV = -2147483647
	mx = 0
sc:
	arH = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = arH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(b))) = mx
	arI = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(arI)+uint32(_consts[102])))
	if dK != 0 {
		goto sd
	}
	P2 = gf
	P3 = mx
se:
	P4 = 0
	to = S
	tp = P2
	tq = P3
	tr = P4
	ts = dI
	tt = P4
	tu = j
	tv = bH
	goto bh
sa:
	arq = m.G26
	if s9 != arq {
		goto sf
	}
	arr = m.G26
	ars = *(*int32)(unsafe.Add(a, uint32(arr)+44))
	art = m.T0[ars].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	mw = art
gS:
	if mw == 0 {
		goto gD
	}
	dJ = mw
	goto gQ
sf:
	aru = m.G10
	if s9 == aru {
		arv = m.G10
		arw = *(*int32)(unsafe.Add(a, uint32(arv)+44))
		arx = m.T0[arw].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		mw = arx
		goto gS
	}
	ary = m.G1
	arz = *(*int32)(unsafe.Add(a, uint32(ary)+uint32(_consts[93])))
	arA = m.Env.PyObject_Format(m, j, arz)
	a = m.M
	mw = arA
	goto gS
sb:
	ta = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	tb = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	PQ = *(*int32)(unsafe.Add(a, uint32(tb)))
	if 1073741823 < PQ {
		goto sg
	}
	*(*int32)(unsafe.Add(a, uint32(tb))) = PQ + 1
sg:
	PR = *(*int32)(unsafe.Add(a, uint32(ta)))
	if 1073741823 < PR {
		goto sh
	}
	*(*int32)(unsafe.Add(a, uint32(ta))) = PR + 1
sh:
	PS = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < PS {
		goto gT
	}
	PT = PS + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = PT
	if PT != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
gT:
	gf = ta
	PU = b
	PV = 2
	mx = tb
	goto sc
si:
	arJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	arK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	arL = m.Env.PyDict_SetItem(m, arJ, arK, gg)
	a = m.M
	if arL == 0 {
		goto sj
	}
	Qz = 0
	QA = gg
	goto gC
sd:
	PW = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < PW {
		goto sk
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = PW + 1
sk:
	gg = m.Env.PyObject_Vectorcall(m, gf, PU, PV, dK)
	a = m.M
	Fn11476(m, mx)
	a = m.M
	PX = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < PX {
		goto gU
	}
	PY = PX + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = PY
	if PY != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
gU:
	PZ = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < PZ {
		goto gV
	}
	P0 = PZ + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = P0
	if P0 != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
gV:
	if gg != 0 {
		goto si
	}
	P1 = 0
	P2 = P1
	P3 = P1
	goto se
sj:
	tc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	P5 = *(*int32)(unsafe.Add(a, uint32(tc)))
	if 1073741823 < P5 {
		goto gW
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(tc))) = P6
	if P6 != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, tc)
	a = m.M
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	P7 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < P7 {
		dE = bH
		dF = dI
		dG = j
		dH = mu
		gd = dE
		j = dF
		ge = dG
		bG = dH
		goto bk
	}
	P8 = P7 + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = P8
	if P8 != 0 {
		dE = bH
		dF = dI
		dG = j
		dH = mu
		gd = dE
		j = dF
		ge = dG
		bG = dH
		goto bk
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
	dE = bH
	dF = dI
	dG = j
	dH = mu
	gd = dE
	j = dF
	ge = dG
	bG = dH
	goto bk
ag:
	dL = 0
	bP = b
	bQ = dL
	bR = dL
	bS = dL
	bT = mB
	bU = dL
	bV = l
	bW = dL
	bX = dL
	bY = dL
	bZ = mC
	b0 = d
	goto n
rL:
	arR = m.Env.PyObject_GetAttr(m, l0, Qa)
	a = m.M
	gh = arR
	goto rM
rN:
	tf = *(*int32)(unsafe.Add(a, uint32(te)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(te)+12))
	Qc = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < Qc {
		goto sl
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = Qc + 1
sl:
	Qd = *(*int32)(unsafe.Add(a, uint32(tf)))
	if 1073741823 < Qd {
		goto sm
	}
	*(*int32)(unsafe.Add(a, uint32(tf))) = Qd + 1
sm:
	tg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tf
	th = 2
	Qe = *(*int32)(unsafe.Add(a, uint32(tg)))
	if 1073741823 < Qe {
		my = b
		iQ = iP
		mz = th
		goto bi
	}
	Qf = Qe + -1
	*(*int32)(unsafe.Add(a, uint32(tg))) = Qf
	if Qf != 0 {
		my = b
		iQ = iP
		mz = th
		goto bi
	}
	m.Env.X_Py_Dealloc(m, tg)
	a = m.M
	my = b
	iQ = iP
	mz = th
	goto bi
rO:
	Ql = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < Ql {
		goto gX
	}
	Qm = Ql + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = Qm
	if Qm != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
gX:
	arV = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(arV)+uint32(_consts[25])))
	Qo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	arW = *(*int32)(unsafe.Add(a, uint32(c)))
	Qp = *(*int32)(unsafe.Add(a, uint32(arW)+76))
	if Qp == 0 {
		goto sn
	}
	arX = m.T0[Qp].(func(*base.Module, int32, int32, int32) int32)(m, l0, Qn, Qo)
	a = m.M
	Qq = arX
so:
	if Qq < 0 {
		gt = iO
		gu = l
		goto B
	}
	tl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qr = *(*int32)(unsafe.Add(a, uint32(tl)))
	if 1073741823 < Qr {
		goto gY
	}
	Qs = Qr + -1
	*(*int32)(unsafe.Add(a, uint32(tl))) = Qs
	if Qs != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, tl)
	a = m.M
gY:
	tm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tm
	arZ = m.G1
	ar0 = *(*int32)(unsafe.Add(a, uint32(arZ)+uint32(_consts[105])))
	mA = Fn11493(m, ar0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mA
	Qt = 703
	if mA == tm {
		mB = Qt
		mC = tm
		goto ag
	}
	ar1 = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(ar1)+uint32(_consts[66])))
	ar2 = *(*int32)(unsafe.Add(a, uint32(c)))
	Qv = *(*int32)(unsafe.Add(a, uint32(ar2)+76))
	if Qv == 0 {
		goto sp
	}
	ar3 = m.T0[Qv].(func(*base.Module, int32, int32, int32) int32)(m, l0, Qu, mA)
	a = m.M
	Qw = ar3
sq:
	if Qw < 0 {
		gt = Qt
		gu = l
		goto B
	}
	tn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qx = *(*int32)(unsafe.Add(a, uint32(tn)))
	if 1073741823 < Qx {
		goto gZ
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(tn))) = Qy
	if Qy != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, tn)
	a = m.M
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	k = l
	goto b
sn:
	arY = m.Env.PyObject_SetAttr(m, l0, Qn, Qo)
	a = m.M
	Qq = arY
	goto so
sp:
	ar4 = m.Env.PyObject_SetAttr(m, l0, Qu, mA)
	a = m.M
	Qw = ar4
	goto sq
l7:
	ar8 = m.Env.PyObject_GetAttr(m, l0, QK)
	a = m.M
	H = ar8
	goto l8
l9:
	QM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < QM {
		goto sr
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = QM + 1
sr:
	a7 = 689
	T = m.Env.PyDict_New(m)
	a = m.M
	if T != 0 {
		goto lT
	}
	QN = H
	QO = a7
	QP = f
	QQ = T
	goto dO
lU:
	*(*int32)(unsafe.Add(a, uint32(ty))) = QR + 1
	asa = m.G1
	asb = *(*int32)(unsafe.Add(a, uint32(asa)+uint32(_consts[55])))
	iU = asb
	goto lV
lX:
	iV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	QT = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < QT {
		goto ss
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = QT + 1
ss:
	QU = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < QU {
		goto st
	}
	*(*int32)(unsafe.Add(a, uint32(iV))) = QU + 1
st:
	tz = 1
	QV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < QV {
		dM = iV
		iX = iW
		mE = b
		mF = tz
		goto aV
	}
	QW = QV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = QW
	if QW != 0 {
		dM = iV
		iX = iW
		mE = b
		mF = tz
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	dM = iV
	iX = iW
	mE = b
	mF = tz
	goto aV
lZ:
	mH = m.Env.PyObject_GetIter(m, gl)
	a = m.M
	if mH == 0 {
		tR = H
		tS = a7
		tT = f
		tU = iU
		tV = T
		tW = mG
		goto aU
	}
	ash = *(*int32)(unsafe.Add(a, uint32(mH)+4))
	Q3 = *(*int32)(unsafe.Add(a, uint32(ash)+112))
	if Q3 != 0 {
		ai = mH
		Q4 = -1
		tA = Q3
		goto l1
	}
	mI = 0
	i3 = H
	i4 = mI
	i5 = a7
	i6 = mI
	i7 = f
	i8 = mI
	i9 = iU
	ja = mH
	jb = T
	jc = mG
	jd = mI
	goto N
X:
	Rd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Rd {
		goto g0
	}
	Re = Rd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Re
	if Re != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
g0:
	Rf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Rf {
		goto g1
	}
	Rg = Rf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Rg
	if Rg != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g1:
	Fn11476(m, gn)
	a = m.M
	Fn11476(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	aso = m.G1
	asp = *(*int32)(unsafe.Add(a, uint32(aso)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	mK = m.Env.PyObject_VectorcallMethod(m, asp, b, int32(-2147483646), int32(0))
	a = m.M
	Rh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Rh {
		goto g2
	}
	Ri = Rh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = Ri
	if Ri != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g2:
	Rj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < Rj {
		goto g3
	}
	Rk = Rj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Rk
	if Rk != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g3:
	tH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Rl = *(*int32)(unsafe.Add(a, uint32(tH)))
	if 1073741823 < Rl {
		goto g4
	}
	Rm = Rl + -1
	*(*int32)(unsafe.Add(a, uint32(tH))) = Rm
	if Rm != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, tH)
	a = m.M
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if mK != 0 {
		goto su
	}
	gt = 688
	gu = f
	goto B
l2:
	tF = m.T0[tA].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = tF
	if tF != 0 {
		mL = bI
		a8 = tF
		goto l4
	}
	Rc = m.Env.PyErr_Occurred(m)
	a = m.M
	if Rc == 0 {
		goto X
	}
	asl = m.G25
	asm = *(*int32)(unsafe.Add(a, uint32(asl)))
	asn = Fn11531(m, Rc, asm)
	a = m.M
	if asn != 0 {
		goto sv
	}
	tG = 0
	i3 = H
	i4 = tG
	i5 = a7
	i6 = tG
	i7 = f
	i8 = tG
	i9 = i
	ja = ai
	jb = T
	jc = gn
	jd = gm
	goto N
dM:
	*(*int32)(unsafe.Add(a, uint32(tE))) = Rb + 1
	mJ = tE
	goto dN
l3:
	if Q8 <= bI {
		goto X
	}
	tD = *(*int32)(unsafe.Add(a, uint32(ai+16+bI<<2)))
	Ra = *(*int32)(unsafe.Add(a, uint32(tD)))
	if 1073741823 < Ra {
		mJ = tD
		goto dN
	}
	Rb = Ra
	tE = tD
	goto dM
sv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
su:
	Rn = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < Rn {
		goto W
	}
	Ro = Rn + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = Ro
	if Ro != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
	goto W
l6:
	Rs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Rs {
		goto g5
	}
	Rt = Rs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Rt
	if Rt != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g5:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	tI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ass = m.G27
	if tI != ass {
		goto sw
	}
	Ru = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Ru {
		goto sx
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Ru + 1
sx:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	Rv = i
sy:
	asE = m.G1
	asF = *(*int32)(unsafe.Add(a, uint32(asE)+uint32(_consts[106])))
	co = m.Env.PyUnicode_Concat(m, asF, Rv)
	a = m.M
	if co == 0 {
		goto g6
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Rw = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if 1073741823 < Rw {
		goto g7
	}
	Rx = Rw + -1
	*(*int32)(unsafe.Add(a, uint32(tJ))) = Rx
	if Rx != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, tJ)
	a = m.M
g7:
	Ry = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ry
	asG = m.G1
	asH = *(*int32)(unsafe.Add(a, uint32(asG)+uint32(_consts[101])))
	cp = Fn11493(m, asH)
	a = m.M
	if cp == 0 {
		S0 = Ry
		S1 = co
		S2 = H
		S3 = a7
		S4 = f
		S5 = dR
		S6 = ai
		S7 = T
		S8 = i
		S9 = a8
		goto dG
	}
	asI = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	asJ = m.G12
	if asI == asJ {
		goto sz
	}
	gp = cp
	RD = -2147483647
	mN = 0
	RE = b + 4
sA:
	asK = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = asK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(b))) = mN
	asL = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(asL)+uint32(_consts[102])))
	if dS != 0 {
		goto sB
	}
	RM = gp
	RN = mN
sC:
	RO = 0
	U = RO
	V = co
	W = H
	X = RO
	Y = a7
	Z = RM
	aa = f
	ab = RN
	ac = dR
	ad = ai
	ae = T
	af = i
	ag = a8
	goto e
g6:
	SR = Rr
	SS = H
	ST = a7
	SU = f
	SV = dR
	SW = ai
	SX = T
	SY = i
	SZ = a8
	goto dH
sw:
	ast = m.G26
	if tI != ast {
		goto sD
	}
	asu = m.G26
	asv = *(*int32)(unsafe.Add(a, uint32(asu)+44))
	asw = m.T0[asv].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	iY = asw
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iY
	if iY == 0 {
		goto g6
	}
	Rv = iY
	goto sy
sD:
	asx = m.G10
	if tI == asx {
		asy = m.G10
		asz = *(*int32)(unsafe.Add(a, uint32(asy)+44))
		asA = m.T0[asz].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		iY = asA
		goto g8
	}
	asB = m.G1
	asC = *(*int32)(unsafe.Add(a, uint32(asB)+uint32(_consts[93])))
	asD = m.Env.PyObject_Format(m, i, asC)
	a = m.M
	iY = asD
	goto g8
sz:
	tK = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	tL = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	Rz = *(*int32)(unsafe.Add(a, uint32(tL)))
	if 1073741823 < Rz {
		goto sE
	}
	*(*int32)(unsafe.Add(a, uint32(tL))) = Rz + 1
sE:
	RA = *(*int32)(unsafe.Add(a, uint32(tK)))
	if 1073741823 < RA {
		goto sF
	}
	*(*int32)(unsafe.Add(a, uint32(tK))) = RA + 1
sF:
	RB = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < RB {
		goto g9
	}
	RC = RB + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = RC
	if RC != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
g9:
	gp = tK
	RD = 2
	mN = tL
	RE = b
	goto sA
sG:
	asN = m.Env.PyDict_SetItem(m, T, co, RK)
	a = m.M
	if asN == 0 {
		goto sH
	}
	mO = 0
	U = mO
	V = co
	W = H
	X = mO
	Y = a7
	Z = mO
	aa = f
	ab = mO
	ac = dR
	ad = ai
	ae = T
	af = i
	ag = a8
	goto e
sB:
	RF = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < RF {
		goto sI
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = RF + 1
sI:
	asM = m.Env.PyObject_Vectorcall(m, gp, RE, RD, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = asM
	Fn11476(m, mN)
	a = m.M
	RG = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < RG {
		goto ha
	}
	RH = RG + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = RH
	if RH != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
ha:
	RI = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < RI {
		goto hb
	}
	RJ = RI + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = RJ
	if RJ != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
hb:
	RK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if RK != 0 {
		goto sG
	}
	RL = 0
	RM = RL
	RN = RL
	goto sC
sH:
	RP = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < RP {
		goto hc
	}
	RQ = RP + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = RQ
	if RQ != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
hc:
	tM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	RR = *(*int32)(unsafe.Add(a, uint32(tM)))
	if 1073741823 < RR {
		dN = a8
		dO = dR
		dP = i
		dQ = mL
		gm = dN
		i = dO
		gn = dP
		bI = dQ
		goto aW
	}
	RS = RR + -1
	*(*int32)(unsafe.Add(a, uint32(tM))) = RS
	if RS != 0 {
		dN = a8
		dO = dR
		dP = i
		dQ = mL
		gm = dN
		i = dO
		gn = dP
		bI = dQ
		goto aW
	}
	m.Env.X_Py_Dealloc(m, tM)
	a = m.M
	dN = a8
	dO = dR
	dP = i
	dQ = mL
	gm = dN
	i = dO
	gn = dP
	bI = dQ
	goto aW
lS:
	asQ = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(asQ)+uint32(_consts[25])))
	asR = *(*int32)(unsafe.Add(a, uint32(c)))
	RV = *(*int32)(unsafe.Add(a, uint32(asR)+72))
	if RV == 0 {
		goto sJ
	}
	asS = m.T0[RV].(func(*base.Module, int32, int32) int32)(m, l0, RU)
	a = m.M
	gq = asS
sK:
	if gq != 0 {
		goto sL
	}
	Sf = 0
	Sg = bJ
sM:
	SO = 692
	SP = Sf
	SQ = Sg
	goto dI
sJ:
	asT = m.Env.PyObject_GetAttr(m, l0, RU)
	a = m.M
	gq = asT
	goto sK
sN:
	Sh = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Sh {
		goto hd
	}
	Si = Sh + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = Si
	if Si != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
hd:
	as2 = m.G1
	as3 = *(*int32)(unsafe.Add(a, uint32(as2)+uint32(_consts[107])))
	dU = Fn11493(m, as3)
	a = m.M
	if dU != 0 {
		goto sO
	}
	mU = 693
	mV = 0
	goto V
sL:
	asU = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	asV = m.G12
	if asU == asV {
		goto sP
	}
	R0 = -2147483647
	R1 = b + 4
	iZ = bJ
sQ:
	asW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b))) = asW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gq
	R2 = 0
	gr = Fn11494(m, iZ, R1, R0, R2)
	a = m.M
	asX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11476(m, asX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R2
	R3 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < R3 {
		goto he
	}
	R4 = R3 + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = R4
	if R4 != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
he:
	R5 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < R5 {
		goto hf
	}
	R6 = R5 + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = R6
	if R6 != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
hf:
	R7 = 692
	if gr != 0 {
		goto sR
	}
	mU = R7
	mV = 0
	goto V
sP:
	tN = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tN
	tO = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	RW = *(*int32)(unsafe.Add(a, uint32(tN)))
	if 1073741823 < RW {
		goto sS
	}
	*(*int32)(unsafe.Add(a, uint32(tN))) = RW + 1
sS:
	RX = *(*int32)(unsafe.Add(a, uint32(tO)))
	if 1073741823 < RX {
		goto sT
	}
	*(*int32)(unsafe.Add(a, uint32(tO))) = RX + 1
sT:
	RY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < RY {
		goto hg
	}
	RZ = RY + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = RZ
	if RZ != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
hg:
	R0 = 2
	R1 = b
	iZ = tO
	goto sQ
sR:
	R8 = 0
	dT = Fn11635(m, gr, R8, R8)
	a = m.M
	if dT == 0 {
		gs = 0
		cD = gr
		cE = gs
		cF = gs
		cG = R7
		cH = gs
		cI = f
		cJ = gs
		cK = gs
		cL = gs
		cM = d
		goto q
	}
	R9 = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < R9 {
		goto hh
	}
	Sa = R9 + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = Sa
	if Sa != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
hh:
	asY = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(asY)+uint32(_consts[25])))
	asZ = *(*int32)(unsafe.Add(a, uint32(c)))
	Sc = *(*int32)(unsafe.Add(a, uint32(asZ)+76))
	if Sc == 0 {
		goto sU
	}
	as0 = m.T0[Sc].(func(*base.Module, int32, int32, int32) int32)(m, l0, Sb, dT)
	a = m.M
	Sd = as0
sV:
	Se = 0
	if Se <= Sd {
		goto sN
	}
	Sf = Se
	Sg = dT
	goto sM
sU:
	as1 = m.Env.PyObject_SetAttr(m, l0, Sb, dT)
	a = m.M
	Sd = as1
	goto sV
sO:
	as4 = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(as4)+uint32(_consts[66])))
	as5 = *(*int32)(unsafe.Add(a, uint32(c)))
	Sk = *(*int32)(unsafe.Add(a, uint32(as5)+76))
	if Sk == 0 {
		goto sW
	}
	as6 = m.T0[Sk].(func(*base.Module, int32, int32, int32) int32)(m, l0, Sj, dU)
	a = m.M
	Sl = as6
sX:
	Sm = 0
	if Sm <= Sl {
		goto sY
	}
	SO = 693
	SP = Sm
	SQ = dU
	goto dI
sW:
	as7 = m.Env.PyObject_SetAttr(m, l0, Sj, dU)
	a = m.M
	Sl = as7
	goto sX
sY:
	Sn = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Sn {
		k = f
		goto b
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = So
	if So != 0 {
		k = f
		goto b
	}
	Sp = f
	Sq = dU
	goto dJ
lP:
	atb = m.Env.PyObject_GetAttr(m, l0, Ss)
	a = m.M
	dV = atb
	goto lQ
lR:
	atc = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(atc)+uint32(_consts[79])))
	atd = *(*int32)(unsafe.Add(a, uint32(c)))
	Sv = *(*int32)(unsafe.Add(a, uint32(atd)+72))
	if Sv == 0 {
		goto sZ
	}
	ate = m.T0[Sv].(func(*base.Module, int32, int32) int32)(m, l0, Su)
	a = m.M
	mP = ate
s0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mP
	if mP == 0 {
		goto hi
	}
	atg = m.G1
	ath = *(*int32)(unsafe.Add(a, uint32(atg)+uint32(_consts[98])))
	i2 = m.Env.PyNumber_Add(m, ath, mP)
	a = m.M
	if i2 == 0 {
		goto hi
	}
	tP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Sw = *(*int32)(unsafe.Add(a, uint32(tP)))
	if 1073741823 < Sw {
		goto hj
	}
	Sx = Sw + -1
	*(*int32)(unsafe.Add(a, uint32(tP))) = Sx
	if Sx != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, tP)
	a = m.M
hj:
	Sy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Sy
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i2
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	ati = m.G1
	atj = *(*int32)(unsafe.Add(a, uint32(ati)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dV
	atk = m.Env.PyObject_VectorcallMethod(m, atj, b, int32(-2147483645), Sy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = atk
	Fn11476(m, l0)
	a = m.M
	Sz = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < Sz {
		goto hk
	}
	SA = Sz + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = SA
	if SA != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
hk:
	SB = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < SB {
		goto hl
	}
	SC = SB + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = SC
	if SC != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
hl:
	atl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if atl == 0 {
		gt = i0
		gu = k
		goto B
	}
	cq = m.Env.PyList_New(m, int32(1))
	a = m.M
	if cq == 0 {
		gt = i0
		gu = k
		goto B
	}
	atm = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	atn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(atm))) = atn
	SD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = SD
	ato = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(ato)+uint32(_consts[59])))
	atp = *(*int32)(unsafe.Add(a, uint32(c)))
	SF = *(*int32)(unsafe.Add(a, uint32(atp)+76))
	if SF == SD {
		goto s1
	}
	atq = m.T0[SF].(func(*base.Module, int32, int32, int32) int32)(m, l0, SE, cq)
	a = m.M
	SG = atq
s2:
	if 0 <= SG {
		goto s3
	}
	mQ = 0
	Tp = mQ
	Tq = i0
	Tr = mQ
	Ts = k
	Tt = mQ
	Tu = mQ
	Tv = cq
	goto dD
sZ:
	atf = m.Env.PyObject_GetAttr(m, l0, Su)
	a = m.M
	mP = atf
	goto s0
hi:
	mR = 0
	cD = l0
	cE = dV
	cF = mR
	cG = i0
	cH = aw
	cI = k
	cJ = mR
	cK = mR
	cL = mR
	cM = d
	goto q
s1:
	atr = m.Env.PyObject_SetAttr(m, l0, SE, cq)
	a = m.M
	SG = atr
	goto s2
s3:
	SH = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < SH {
		goto hm
	}
	SI = SH + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = SI
	if SI != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
hm:
	SJ = 0
	SK = m.G5
	SL = *(*int32)(unsafe.Add(a, uint32(SK)))
	if 1073741823 < SL {
		cs = SK
		ct = k
		cu = SJ
		goto r
	}
	SM = m.G5
	*(*int32)(unsafe.Add(a, uint32(SM))) = SL + 1
	cs = SM
	ct = k
	cu = SJ
	goto r
lK:
	TQ = 672
	bK = 0
	atE = m.Env.PyObject_Size(m, e)
	a = m.M
	switch atE + 1 {
	case 0:
		y = b
		o = bK
		p = bK
		q = kZ
		A = TQ
		r = bK
		B = bK
		s = bK
		t = bK
		u = bK
		C = e
		D = bK
		E = bK
		F = d
		goto c
	default:
	case 3:
		goto s4
	}
s5:
	mZ = 0
	at7 = m.G1
	at8 = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[108])))
	at9 = m.Env.PyObject_RichCompare(m, e, at8, int32(2))
	a = m.M
	Uc = Fn11654(m, at9)
	a = m.M
	if mZ <= Uc {
		goto s6
	}
	nb = 676
	nc = mZ
	goto T
lL:
	atx = m.Env.PyObject_SetAttr(m, l0, TF, dW)
	a = m.M
	TH = atx
	goto lM
lN:
	TI = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < TI {
		goto hn
	}
	TJ = TI + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = TJ
	if TJ != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
hn:
	TK = 671
	aty = m.G1
	atz = *(*int32)(unsafe.Add(a, uint32(aty)+uint32(_consts[109])))
	dY = Fn11493(m, atz)
	a = m.M
	if dY == 0 {
		uy = TK
		goto aS
	}
	atA = m.G1
	TL = *(*int32)(unsafe.Add(a, uint32(atA)+uint32(_consts[66])))
	atB = *(*int32)(unsafe.Add(a, uint32(c)))
	TM = *(*int32)(unsafe.Add(a, uint32(atB)+76))
	if TM == 0 {
		goto s7
	}
	atC = m.T0[TM].(func(*base.Module, int32, int32, int32) int32)(m, l0, TL, dY)
	a = m.M
	TN = atC
s8:
	if 0 <= TN {
		goto s9
	}
	dZ = 0
	bP = b
	bQ = dY
	bR = dZ
	bS = dZ
	bT = TK
	bU = dZ
	bV = dZ
	bW = dZ
	bX = dZ
	bY = dZ
	bZ = e
	b0 = d
	goto n
s7:
	atD = m.Env.PyObject_SetAttr(m, l0, TL, dY)
	a = m.M
	TN = atD
	goto s8
s9:
	TO = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < TO {
		goto o
	}
	TP = TO + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = TP
	if TP == 0 {
		na = dY
		goto U
	}
	goto o
s4:
	TR = 0
	je = Fn11635(m, e, 1, TR)
	a = m.M
	if je == TR {
		ef = TQ
		eg = e
		goto u
	}
	TS = *(*int32)(unsafe.Add(a, uint32(je)))
	atF = m.G1
	atG = *(*int32)(unsafe.Add(a, uint32(atF)+uint32(_consts[110])))
	if 1073741823 < TS {
		goto ho
	}
	TT = TS + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = TT
	if TT != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
ho:
	if je != atG {
		goto s5
	}
	mW = 0
	TU = 673
	d0 = Fn11635(m, e, mW, mW)
	a = m.M
	if d0 == mW {
		V9 = TU
		Wa = mW
		goto ds
	}
	atH = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(atH)+uint32(_consts[25])))
	atI = *(*int32)(unsafe.Add(a, uint32(c)))
	TW = *(*int32)(unsafe.Add(a, uint32(atI)+76))
	if TW == 0 {
		goto ta
	}
	atJ = m.T0[TW].(func(*base.Module, int32, int32, int32) int32)(m, l0, TV, d0)
	a = m.M
	TX = atJ
tb:
	if 0 <= TX {
		goto tc
	}
	d1 = 0
	bP = b
	bQ = d0
	bR = d1
	bS = d1
	bT = TU
	bU = d1
	bV = d1
	bW = d1
	bX = d1
	bY = d1
	bZ = e
	b0 = d
	goto n
ta:
	atK = m.Env.PyObject_SetAttr(m, l0, TV, d0)
	a = m.M
	TX = atK
	goto tb
tc:
	TY = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < TY {
		goto hp
	}
	TZ = TY + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = TZ
	if TZ != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
hp:
	T1 = 674
	atL = m.G1
	atM = *(*int32)(unsafe.Add(a, uint32(atL)+uint32(_consts[109])))
	d2 = Fn11493(m, atM)
	a = m.M
	if d2 == 0 {
		uy = T1
		goto aS
	}
	atN = m.G1
	T2 = *(*int32)(unsafe.Add(a, uint32(atN)+uint32(_consts[66])))
	atO = *(*int32)(unsafe.Add(a, uint32(c)))
	T3 = *(*int32)(unsafe.Add(a, uint32(atO)+76))
	if T3 == 0 {
		goto td
	}
	atP = m.T0[T3].(func(*base.Module, int32, int32, int32) int32)(m, l0, T2, d2)
	a = m.M
	T4 = atP
te:
	if 0 <= T4 {
		goto tf
	}
	d3 = 0
	bP = b
	bQ = d2
	bR = d3
	bS = d3
	bT = T1
	bU = d3
	bV = d3
	bW = d3
	bX = d3
	bY = d3
	bZ = e
	b0 = d
	goto n
td:
	atQ = m.Env.PyObject_SetAttr(m, l0, T2, d2)
	a = m.M
	T4 = atQ
	goto te
tf:
	T5 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < T5 {
		goto hq
	}
	T6 = T5 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = T6
	if T6 != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
hq:
	T7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < T7 {
		goto tg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T7 + 1
tg:
	mX = 0
	T8 = Fn11635(m, e, mX, mX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T8
	if T8 == mX {
		goto aT
	}
	atR = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(atR)+uint32(_consts[79])))
	atS = *(*int32)(unsafe.Add(a, uint32(c)))
	Ua = *(*int32)(unsafe.Add(a, uint32(atS)+72))
	if Ua == 0 {
		goto th
	}
	atT = m.T0[Ua].(func(*base.Module, int32, int32) int32)(m, l0, T9)
	a = m.M
	ay = atT
ti:
	if ay == 0 {
		goto aT
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	atV = m.G27
	if t0 != atV {
		goto tj
	}
	Ub = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Ub {
		goto tk
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = Ub + 1
tk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	goto dv
th:
	atU = m.Env.PyObject_GetAttr(m, l0, T9)
	a = m.M
	ay = atU
	goto ti
tj:
	atW = m.G26
	if t0 != atW {
		goto tl
	}
	atX = m.G26
	atY = *(*int32)(unsafe.Add(a, uint32(atX)+44))
	atZ = m.T0[atY].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	mY = atZ
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mY
	if mY != 0 {
		goto dv
	}
	jf = 0
	V3 = ay
	V4 = jf
	V5 = jf
	V6 = jf
	V7 = jf
	V8 = jf
	goto dt
tl:
	at0 = m.G10
	if t0 == at0 {
		at1 = m.G10
		at2 = *(*int32)(unsafe.Add(a, uint32(at1)+44))
		at3 = m.T0[at2].(func(*base.Module, int32) int32)(m, ay)
		a = m.M
		mY = at3
		goto hr
	}
	at4 = m.G1
	at5 = *(*int32)(unsafe.Add(a, uint32(at4)+uint32(_consts[93])))
	at6 = m.Env.PyObject_Format(m, ay, at5)
	a = m.M
	mY = at6
	goto hr
s6:
	aua = m.G1
	aub = *(*int32)(unsafe.Add(a, uint32(aua)+uint32(_consts[111])))
	az = Fn11493(m, aub)
	a = m.M
	if Uc == 0 {
		goto tm
	}
	Ud = 677
	if az == 0 {
		nb = Ud
		nc = mZ
		goto T
	}
	auc = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(auc)+uint32(_consts[66])))
	aud = *(*int32)(unsafe.Add(a, uint32(c)))
	Uf = *(*int32)(unsafe.Add(a, uint32(aud)+76))
	if Uf == 0 {
		goto tn
	}
	aue = m.T0[Uf].(func(*base.Module, int32, int32, int32) int32)(m, l0, Ue, az)
	a = m.M
	Ug = aue
to:
	if Ug < 0 {
		VH = Ud
		goto dA
	}
	Uh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Uh {
		goto hs
	}
	Ui = Uh + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Ui
	if Ui != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
hs:
	Uj = 678
	aug = m.G1
	auh = *(*int32)(unsafe.Add(a, uint32(aug)+uint32(_consts[28])))
	d4 = Fn11493(m, auh)
	a = m.M
	if d4 == 0 {
		uy = Uj
		goto aS
	}
	aui = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(aui)+uint32(_consts[25])))
	auj = *(*int32)(unsafe.Add(a, uint32(c)))
	Ul = *(*int32)(unsafe.Add(a, uint32(auj)+76))
	if Ul == 0 {
		goto tp
	}
	auk = m.T0[Ul].(func(*base.Module, int32, int32, int32) int32)(m, l0, Uk, d4)
	a = m.M
	Um = auk
tq:
	if 0 <= Um {
		goto tr
	}
	jg = 0
	nI = d4
	nJ = jg
	nK = Uj
	nL = jg
	nM = jg
	nN = jg
	nO = jg
	nP = e
	goto Q
tm:
	Uw = 681
	if az != 0 {
		goto ts
	}
	Ux = 0
	aal = Ux
	aam = Uw
	aan = Ux
	aao = mZ
	aap = e
	goto bO
tn:
	auf = m.Env.PyObject_SetAttr(m, l0, Ue, az)
	a = m.M
	Ug = auf
	goto to
tp:
	aul = m.Env.PyObject_SetAttr(m, l0, Uk, d4)
	a = m.M
	Um = aul
	goto tq
tr:
	Un = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Un {
		goto ht
	}
	Uo = Un + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Uo
	if Uo != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
ht:
	Up = 0
	Uq = 679
	d5 = m.Env.PyList_New(m, Up)
	a = m.M
	if d5 == 0 {
		bL = 0
		y = b
		o = bL
		p = bL
		q = bL
		A = Uq
		r = bL
		B = bL
		s = bL
		t = bL
		u = bL
		C = e
		D = Up
		E = bL
		F = d
		goto c
	}
	aum = m.G1
	Ur = *(*int32)(unsafe.Add(a, uint32(aum)+uint32(_consts[59])))
	aun = *(*int32)(unsafe.Add(a, uint32(c)))
	Us = *(*int32)(unsafe.Add(a, uint32(aun)+76))
	if Us == 0 {
		goto tt
	}
	auo = m.T0[Us].(func(*base.Module, int32, int32, int32) int32)(m, l0, Ur, d5)
	a = m.M
	Ut = auo
tu:
	if Ut < 0 {
		VU = Uq
		VV = d5
		goto du
	}
	Uu = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < Uu {
		goto o
	}
	Uv = Uu + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = Uv
	if Uv == 0 {
		na = d5
		goto U
	}
	goto o
tt:
	aup = m.Env.PyObject_SetAttr(m, l0, Ur, d5)
	a = m.M
	Ut = aup
	goto tu
ts:
	auq = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(auq)+uint32(_consts[66])))
	aur = *(*int32)(unsafe.Add(a, uint32(c)))
	Uz = *(*int32)(unsafe.Add(a, uint32(aur)+76))
	if Uz == 0 {
		goto tv
	}
	aus = m.T0[Uz].(func(*base.Module, int32, int32, int32) int32)(m, l0, Uy, az)
	a = m.M
	UA = aus
tw:
	if UA < 0 {
		VH = Uw
		goto dA
	}
	UB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < UB {
		goto hu
	}
	UC = UB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = UC
	if UC != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
hu:
	m0 = 682
	t1 = 0
	aE = m.Env.PyList_New(m, t1)
	a = m.M
	if aE != 0 {
		goto tx
	}
	d6 = 0
	uk = d6
	ul = d6
	um = d6
	un = d6
	uo = d6
	up = d6
	uq = t1
	ur = d6
hv:
	us = 0
	jo = uk
	jp = us
	jq = aE
	jr = ul
	js = m0
	jt = um
	ju = us
	jv = un
	jw = uo
	jx = up
	jy = us
	jz = e
	jA = uq
	jB = ur
	goto M
tv:
	aut = m.Env.PyObject_SetAttr(m, l0, Uy, az)
	a = m.M
	UA = aut
	goto tw
tx:
	auu = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(auu)+uint32(_consts[55])))
	UD = *(*int32)(unsafe.Add(a, uint32(t2)))
	if 1073741823 < UD {
		t3 = t2
		goto ty
	}
	*(*int32)(unsafe.Add(a, uint32(t2))) = UD + 1
	auv = m.G1
	auw = *(*int32)(unsafe.Add(a, uint32(auv)+uint32(_consts[55])))
	t3 = auw
ty:
	UE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aux = m.G14
	if UE == aux {
		goto tz
	}
	auy = m.G13
	if UE != auy {
		goto tA
	}
tz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	UF = 0
	UG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < UG {
		t5 = UF
		m1 = UF
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = UG + 1
	UH = 0
	t5 = UH
	m1 = UH
hw:
	UJ = 0
	t6 = t5
	t7 = UJ
	t8 = t3
	t9 = UJ
	d7 = t6
	m2 = t7
	z = t8
	m3 = t9
tB:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if m1 != 0 {
		goto tC
	}
	auA = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	auB = m.G14
	UK = *(*int32)(unsafe.Add(a, uint32(jh)+8))
	if auA != auB {
		goto tD
	}
	if UK <= d7 {
		goto ai
	}
	auC = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	ua = *(*int32)(unsafe.Add(a, uint32(auC+d7<<2)))
	UL = *(*int32)(unsafe.Add(a, uint32(ua)))
	if UL < 1073741824 {
		UN = UL
		uc = ua
		goto hx
	}
	ud = ua
hy:
	U0 = d7 + 1
	gw = ud
tE:
	Fn11476(m, m3)
	a = m.M
	U1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U1 {
		goto tF
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U1 + 1
tF:
	Fn11476(m, m2)
	a = m.M
	uf = 0
	auK = m.G1
	auL = *(*int32)(unsafe.Add(a, uint32(auK)+uint32(_consts[56])))
	jj = Fn11693(m, z, auL)
	a = m.M
	if jj != 0 {
		goto tG
	}
	jk = 0
	Vz = z
	VA = jk
	VB = jk
	VC = jk
	VD = jk
	VE = jk
tH:
	VF = 0
	jo = Vz
	jp = VF
	jq = aE
	jr = VA
	js = m0
	jt = VB
	ju = uf
	jv = VC
	jw = VD
	jx = VE
	jy = VF
	jz = e
	jA = z
	jB = gw
	goto M
hz:
	gy = 0
	uk = t3
	ul = gy
	um = gy
	un = gy
	uo = gy
	up = gy
	uq = t1
	ur = gy
	goto hv
tA:
	t4 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t4
	if t4 == 0 {
		goto hz
	}
	auz = *(*int32)(unsafe.Add(a, uint32(t4)+4))
	UI = *(*int32)(unsafe.Add(a, uint32(auz)+112))
	if UI == 0 {
		goto hz
	}
	t5 = -1
	m1 = UI
	goto hw
hA:
	Vz = jj
	VA = Vu
	VB = Vv
	VC = Vw
	VD = Vx
	VE = Vy
	goto tH
hB:
	jn = 0
	Vu = jn
	Vv = jn
	Vw = jn
	Vx = jn
	Vy = jn
	goto hA
tI:
	gx = 0
	jo = jj
	jp = gx
	jq = aE
	jr = gx
	js = m0
	jt = gx
	ju = uf
	jv = gx
	jw = gx
	jx = gx
	jy = uj
	jz = e
	jA = z
	jB = gw
	goto M
ai:
	ue = *(*int32)(unsafe.Add(a, uint32(b)+40))
	UQ = *(*int32)(unsafe.Add(a, uint32(ue)))
	if 1073741823 < UQ {
		goto hC
	}
	UR = UQ + -1
	*(*int32)(unsafe.Add(a, uint32(ue))) = UR
	if UR != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, ue)
	a = m.M
hC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	US = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < US {
		goto hD
	}
	UT = US + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = UT
	if UT != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
hD:
	Fn11476(m, m2)
	a = m.M
	Fn11476(m, m3)
	a = m.M
	auG = m.G1
	UU = *(*int32)(unsafe.Add(a, uint32(auG)+uint32(_consts[59])))
	auH = *(*int32)(unsafe.Add(a, uint32(c)))
	UV = *(*int32)(unsafe.Add(a, uint32(auH)+76))
	if UV == 0 {
		goto tJ
	}
	auI = m.T0[UV].(func(*base.Module, int32, int32, int32) int32)(m, l0, UU, aE)
	a = m.M
	UW = auI
tK:
	UX = 0
	if UX <= UW {
		goto tL
	}
	m4 = 0
	aaw = aE
	aax = m4
	aay = 682
	aaz = m4
	aaA = UX
	aaB = m4
	aaC = m4
	aaD = e
	goto bM
tC:
	UO = m.T0[m1].(func(*base.Module, int32) int32)(m, jh)
	a = m.M
	if UO != 0 {
		U0 = d7
		gw = UO
		goto tE
	}
	UP = m.Env.PyErr_Occurred(m)
	a = m.M
	if UP == 0 {
		goto ai
	}
	auD = m.G25
	auE = *(*int32)(unsafe.Add(a, uint32(auD)))
	auF = Fn11531(m, UP, auE)
	a = m.M
	if auF != 0 {
		goto tM
	}
	ji = 0
	uk = z
	ul = ji
	um = ji
	un = ji
	uo = ji
	up = ji
	uq = m2
	ur = m3
	goto hv
hx:
	*(*int32)(unsafe.Add(a, uint32(uc))) = UN + 1
	ud = uc
	goto hy
tD:
	if UK <= d7 {
		goto ai
	}
	ub = *(*int32)(unsafe.Add(a, uint32(jh+d7<<2+16)))
	UM = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < UM {
		ud = ub
		goto hy
	}
	UN = UM
	uc = ub
	goto hx
tM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
tJ:
	auJ = m.Env.PyObject_SetAttr(m, l0, UU, aE)
	a = m.M
	UW = auJ
	goto tK
tL:
	UY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < UY {
		goto o
	}
	UZ = UY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = UZ
	if UZ != 0 {
		goto o
	}
	na = aE
	goto U
tG:
	U2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U2 {
		goto hE
	}
	U3 = U2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = U3
	if U3 != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	U4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U4 {
		goto tN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U4 + 1
tN:
	auM = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(auM)+uint32(_consts[79])))
	auN = *(*int32)(unsafe.Add(a, uint32(c)))
	U6 = *(*int32)(unsafe.Add(a, uint32(auN)+72))
	if U6 == 0 {
		goto tO
	}
	auO = m.T0[U6].(func(*base.Module, int32, int32) int32)(m, l0, U5)
	a = m.M
	ao = auO
tP:
	if ao == 0 {
		goto hB
	}
	ug = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	auQ = m.G27
	if ug != auQ {
		goto tQ
	}
	U7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if U7 <= 1073741823 {
		goto tR
	}
	aG = ao
bm:
	ui = *(*int32)(unsafe.Add(a, uint32(z)+4))
	au3 = m.G27
	if ui != au3 {
		goto tS
	}
	Va = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Va {
		bM = z
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Va + 1
	bM = z
hF:
	avf = m.G1
	avg = *(*int32)(unsafe.Add(a, uint32(avf)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = avg
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	Vb = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	avh = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	avi = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	Vc = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	Vd = 25
	Ve = 31
	Vf = 2
	Vg = 7
	jm = Fn11688(m, b, 3, avh+avi+1, Vc<<(uint(Vd)%32)>>(uint(Ve)%32)+int32(uint32(Vc)>>(uint(Vf)%32))&Vg|(Vb<<(uint(Vd)%32)>>(uint(Ve)%32)+int32(uint32(Vb)>>(uint(Vf)%32))&Vg))
	a = m.M
	if jm != 0 {
		goto tT
	}
	m9 = 0
	Vh = bM
	Vi = m9
	Vj = m9
	Vk = m9
	Vl = m9
	Vm = aG
tU:
	jo = jj
	jp = Vh
	jq = aE
	jr = Vi
	js = m0
	jt = Vj
	ju = uf
	jv = Vk
	jw = Vl
	jx = Vm
	jy = 0
	jz = e
	jA = z
	jB = gw
	goto M
tO:
	auP = m.Env.PyObject_GetAttr(m, l0, U5)
	a = m.M
	ao = auP
	goto tP
tT:
	Vn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Vn {
		goto hG
	}
	Vo = Vn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Vo
	if Vo != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
hG:
	Vp = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Vp {
		goto hH
	}
	Vq = Vp + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Vq
	if Vq != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gw
	avj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = avj
	avk = m.G1
	avl = *(*int32)(unsafe.Add(a, uint32(avk)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jm
	Vr = 0
	uj = m.Env.PyObject_VectorcallMethod(m, avl, b+28, int32(-2147483645), Vr)
	a = m.M
	avm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11476(m, avm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Vr
	Vs = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < Vs {
		goto hI
	}
	Vt = Vs + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = Vt
	if Vt != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
hI:
	if uj == 0 {
		goto hB
	}
	avn = Fn11651(m, aE, uj)
	a = m.M
	if avn == 0 {
		t6 = U0
		t7 = z
		t8 = jj
		t9 = gw
		d7 = t6
		m2 = t7
		z = t8
		m3 = t9
		goto tB
	}
	goto tI
hJ:
	if 1073741823 < uh {
		aG = m6
		goto bm
	}
	U9 = uh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = U9
	if U9 != 0 {
		aG = m6
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aG = m6
	goto bm
tQ:
	auR = m.G26
	if ug != auR {
		goto tV
	}
	auS = m.G26
	auT = *(*int32)(unsafe.Add(a, uint32(auS)+44))
	auU = m.T0[auT].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	m5 = auU
hK:
	if m5 != 0 {
		goto tW
	}
	jl = 0
	Vh = ao
	Vi = jl
	Vj = jl
	Vk = jl
	Vl = jl
	Vm = jl
	goto tU
tR:
	U8 = U7 + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = U8
	uh = U8
	m6 = ao
	goto hJ
tV:
	auV = m.G10
	if ug == auV {
		auW = m.G10
		auX = *(*int32)(unsafe.Add(a, uint32(auW)+44))
		auY = m.T0[auX].(func(*base.Module, int32) int32)(m, ao)
		a = m.M
		m5 = auY
		goto hK
	}
	auZ = m.G1
	au0 = *(*int32)(unsafe.Add(a, uint32(auZ)+uint32(_consts[93])))
	au1 = m.Env.PyObject_Format(m, ao, au0)
	a = m.M
	m5 = au1
	goto hK
tW:
	au2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	uh = au2
	m6 = m5
	goto hJ
tS:
	au4 = m.G26
	if ui != au4 {
		goto tX
	}
	au5 = m.G26
	au6 = *(*int32)(unsafe.Add(a, uint32(au5)+44))
	au7 = m.T0[au6].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	m7 = au7
hL:
	if m7 != 0 {
		bM = m7
		goto hF
	}
	m8 = 0
	Vu = m8
	Vv = m8
	Vw = m8
	Vx = m8
	Vy = aG
	goto hA
tX:
	au8 = m.G10
	if ui == au8 {
		au9 = m.G10
		ava = *(*int32)(unsafe.Add(a, uint32(au9)+44))
		avb = m.T0[ava].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		m7 = avb
		goto hL
	}
	avc = m.G1
	avd = *(*int32)(unsafe.Add(a, uint32(avc)+uint32(_consts[93])))
	ave = m.Env.PyObject_Format(m, z, avd)
	a = m.M
	m7 = ave
	goto hL
lJ:
	avt = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(avt))) = uu
	avu = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(avu)+uint32(_consts[59])))
	avv = *(*int32)(unsafe.Add(a, uint32(c)))
	VS = *(*int32)(unsafe.Add(a, uint32(avv)+76))
	if VS == 0 {
		goto tY
	}
	avw = m.T0[VS].(func(*base.Module, int32, int32, int32) int32)(m, l0, VR, cr)
	a = m.M
	VT = avw
tZ:
	if 0 <= VT {
		goto lI
	}
	VU = ux
	VV = cr
	goto du
tY:
	avx = m.Env.PyObject_SetAttr(m, l0, VR, cr)
	a = m.M
	VT = avx
	goto tZ
t0:
	gG = 651
	gH = np
	goto z
hM:
	Y0 = 0
	y = b
	o = YS
	p = YT
	q = YU
	A = YV
	r = YW
	B = Y0
	s = YX
	t = YY
	u = YZ
	C = Y0
	D = cw
	E = n
	F = d
	goto c
hN:
	vd = 0
	YS = YN
	YT = vd
	YU = YO
	YV = YP
	YW = YQ
	YX = YR
	YY = vd
	YZ = vd
	goto hM
S:
	Xj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Xj {
		goto hO
	}
	Xk = Xj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Xk
	if Xk != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
hO:
	bN = 0
	avE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	switch avE + 1 {
	case 0:
		y = b
		o = bN
		p = bN
		q = bN
		A = 653
		r = bN
		B = bN
		s = bN
		t = bN
		u = bN
		C = bN
		D = cw
		E = n
		F = d
		goto c
	default:
	case 2:
		goto t1
	}
	XD = 0
	bO = m.Env.PyList_New(m, XD)
	a = m.M
	if bO != 0 {
		goto t2
	}
	gB = 0
	Yx = gB
	Yy = gB
	Yz = gB
	YA = gB
	YB = gB
	YC = gB
	YD = XD
t3:
	uW = Yx
	uX = Yy
	uY = Yz
	uZ = YA
	u0 = YB
	u1 = YC
	u2 = 0
	u3 = YD
hP:
	u4 = 0
	u5 = uW
	u6 = uX
	u7 = uY
	u8 = uZ
	u9 = u0
	va = u1
	vb = u2
	vc = u3
hQ:
	YI = 0
	ZK = bO
	ZL = u4
	ZM = u5
	ZN = u6
	ZO = 661
	ZP = u7
	ZQ = YI
	ZR = u8
	ZS = u9
	ZT = va
	ZU = vb
	ZV = YI
	ZW = cw
	ZX = n
	ZY = vc
	goto dc
lA:
	uF = m.T0[uA].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uF
	if uF != 0 {
		aH = uF
		ve = cv
		goto lC
	}
	Xi = m.Env.PyErr_Occurred(m)
	a = m.M
	if Xi == 0 {
		goto S
	}
	avB = m.G25
	avC = *(*int32)(unsafe.Add(a, uint32(avB)))
	avD = Fn11531(m, Xi, avC)
	a = m.M
	if avD != 0 {
		goto t4
	}
	uG = 0
	YN = aA
	YO = uG
	YP = Dz
	YQ = uG
	YR = uG
	goto hN
dg:
	*(*int32)(unsafe.Add(a, uint32(uE))) = Xh + 1
	nd = uE
	goto dh
lB:
	if Xe <= cv {
		goto S
	}
	uD = *(*int32)(unsafe.Add(a, uint32(aA+16+cv<<2)))
	Xg = *(*int32)(unsafe.Add(a, uint32(uD)))
	if 1073741823 < Xg {
		nd = uD
		goto dh
	}
	uE = uD
	Xh = Xg
	goto dg
t4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
hR:
	YM = 0
	YN = YJ
	YO = YM
	YP = YK
	YQ = YM
	YR = YL
	goto hN
aj:
	gE = 0
	YS = gE
	YT = gE
	YU = gE
	YV = nl
	YW = gE
	YX = nm
	YY = gE
	YZ = gE
	goto hM
hS:
	nk = 0
	uW = n
	uX = nk
	uY = nk
	uZ = nk
	u0 = nk
	u1 = YG
	u2 = YH
	u3 = a9
	goto hP
hT:
	nj = 0
	u4 = YE
	u5 = n
	u6 = nj
	u7 = nj
	u8 = nj
	u9 = nj
	va = aF
	vb = YF
	vc = a9
	goto hQ
hU:
	Yx = n
	Yy = Yt
	Yz = Yu
	YA = Yv
	YB = 0
	YC = Yw
	YD = a9
	goto t3
F:
	Yp = m.G5
	Yq = *(*int32)(unsafe.Add(a, uint32(Yp)))
	if 1073741823 < Yq {
		Ys = Yp
		goto t5
	}
	Yr = m.G5
	*(*int32)(unsafe.Add(a, uint32(Yr))) = Yq + 1
	Ys = Yr
t5:
	nV = b
	nW = Ys
	nX = 0
	nY = 0
	nZ = cw
	n0 = n
	n1 = d
	goto bw
hV:
	m.Env.X_Py_Dealloc(m, Yo)
	a = m.M
	goto F
t1:
	avF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(avF)))
	Xl = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Xl {
		goto t6
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = Xl + 1
t6:
	avG = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(avG)+uint32(_consts[25])))
	avH = *(*int32)(unsafe.Add(a, uint32(c)))
	Xn = *(*int32)(unsafe.Add(a, uint32(avH)+76))
	if Xn == 0 {
		goto t7
	}
	avI = m.T0[Xn].(func(*base.Module, int32, int32, int32) int32)(m, l0, Xm, cx)
	a = m.M
	Xo = avI
t8:
	Xp = 0
	if Xp <= Xo {
		goto t9
	}
	YJ = cx
	YK = 655
	YL = Xp
	goto hR
t7:
	avJ = m.Env.PyObject_SetAttr(m, l0, Xm, cx)
	a = m.M
	Xo = avJ
	goto t8
t9:
	Xq = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Xq {
		goto hW
	}
	Xr = Xq + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = Xr
	if Xr != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
hW:
	avK = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(avK)+uint32(_consts[25])))
	avL = *(*int32)(unsafe.Add(a, uint32(c)))
	Xt = *(*int32)(unsafe.Add(a, uint32(avL)+72))
	if Xt == 0 {
		goto ua
	}
	avM = m.T0[Xt].(func(*base.Module, int32, int32) int32)(m, l0, Xs)
	a = m.M
	cy = avM
ub:
	Xu = 657
	if cy != 0 {
		goto uc
	}
	nl = Xu
	nm = 0
	goto aj
ua:
	avN = m.Env.PyObject_GetAttr(m, l0, Xs)
	a = m.M
	cy = avN
	goto ub
uc:
	avO = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(avO)+uint32(_consts[112])))
	avP = *(*int32)(unsafe.Add(a, uint32(c)))
	Xw = *(*int32)(unsafe.Add(a, uint32(avP)+76))
	if Xw == 0 {
		goto ud
	}
	avQ = m.T0[Xw].(func(*base.Module, int32, int32, int32) int32)(m, l0, Xv, cy)
	a = m.M
	Xx = avQ
ue:
	if 0 <= Xx {
		goto uf
	}
	cz = 0
	y = b
	o = cy
	p = cz
	q = cz
	A = Xu
	r = cz
	B = cz
	s = cz
	t = cz
	u = cz
	C = cz
	D = cw
	E = n
	F = d
	goto c
ud:
	avR = m.Env.PyObject_SetAttr(m, l0, Xv, cy)
	a = m.M
	Xx = avR
	goto ue
uf:
	Xy = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < Xy {
		goto hX
	}
	Xz = Xy + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = Xz
	if Xz != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
hX:
	XA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < XA {
		goto ug
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = XA + 1
ug:
	uH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uH
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	avS = m.G1
	avT = *(*int32)(unsafe.Add(a, uint32(avS)+uint32(_consts[48])))
	ne = m.Env.PyObject_VectorcallMethod(m, avT, b, int32(-2147483647), uH)
	a = m.M
	Fn11476(m, l0)
	a = m.M
	if ne == 0 {
		nl = 659
		nm = uH
		goto aj
	}
	XB = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < XB {
		goto F
	}
	XC = XB + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = XC
	if XC == 0 {
		Yo = ne
		goto hV
	}
	goto F
t2:
	XE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < XE {
		goto uh
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = XE + 1
uh:
	XF = 0
	uI = XF
	uJ = XF
	XG = -1
ui:
	XH = XG + 1
	avU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if avU <= XH {
		goto uj
	}
	avV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(avV+uJ)))
	XI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < XI {
		goto uk
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = XI + 1
uk:
	Fn11476(m, uI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	XJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < XJ {
		goto ul
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = XJ + 1
ul:
	avW = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(avW)+uint32(_consts[79])))
	avX = *(*int32)(unsafe.Add(a, uint32(c)))
	XL = *(*int32)(unsafe.Add(a, uint32(avX)+72))
	if XL == 0 {
		goto um
	}
	avY = m.T0[XL].(func(*base.Module, int32, int32) int32)(m, l0, XK)
	a = m.M
	ap = avY
un:
	uK = 0
	if ap != 0 {
		goto uo
	}
	jF = 0
	uW = n
	uX = jF
	uY = jF
	uZ = jF
	u0 = jF
	u1 = jF
	u2 = uK
	u3 = a9
	goto hP
uj:
	X9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X9 {
		goto hY
	}
	Ya = X9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Ya
	if Ya != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
hY:
	Fn11476(m, uI)
	a = m.M
	awC = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(awC)+uint32(_consts[59])))
	awD = *(*int32)(unsafe.Add(a, uint32(c)))
	Yc = *(*int32)(unsafe.Add(a, uint32(awD)+76))
	if Yc == 0 {
		goto up
	}
	awE = m.T0[Yc].(func(*base.Module, int32, int32, int32) int32)(m, l0, Yb, bO)
	a = m.M
	Yd = awE
uq:
	Ye = 0
	if Ye <= Yd {
		goto ur
	}
	YJ = bO
	YK = 661
	YL = Ye
	goto hR
um:
	avZ = m.Env.PyObject_GetAttr(m, l0, XK)
	a = m.M
	ap = avZ
	goto un
uo:
	uL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	av0 = m.G27
	if uL != av0 {
		goto us
	}
	XM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if XM <= 1073741823 {
		goto ut
	}
	aF = ap
bn:
	awd = m.G1
	awe = *(*int32)(unsafe.Add(a, uint32(awd)+uint32(_consts[113])))
	gC = Fn11493(m, awe)
	a = m.M
	if gC == 0 {
		YG = aF
		YH = uK
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9
	nh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nh
	XP = Fn11494(m, gC, b+32, -2147483647, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = XP
	if XP == nh {
		YE = gC
		YF = nh
		goto hT
	}
	XQ = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < XQ {
		goto hZ
	}
	XR = XQ + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = XR
	if XR != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
hZ:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uN = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	awf = m.G27
	if uN != awf {
		goto uu
	}
	XS = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < XS {
		cA = d9
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = XS + 1
	awg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jH = awg
bo:
	if jH != 0 {
		cA = jH
		goto h0
	}
	uO = 0
	Yt = uO
	Yu = uO
	Yv = uO
	Yw = aF
	goto hU
h1:
	if 1073741823 < uM {
		aF = ng
		goto bn
	}
	XO = uM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = XO
	if XO != 0 {
		aF = ng
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aF = ng
	goto bn
us:
	av1 = m.G26
	if uL != av1 {
		goto uv
	}
	av2 = m.G26
	av3 = *(*int32)(unsafe.Add(a, uint32(av2)+44))
	av4 = m.T0[av3].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	nf = av4
h2:
	if nf != 0 {
		goto uw
	}
	jG = 0
	u4 = ap
	u5 = n
	u6 = jG
	u7 = jG
	u8 = jG
	u9 = jG
	va = jG
	vb = uK
	vc = a9
	goto hQ
ut:
	XN = XM + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = XN
	uM = XN
	ng = ap
	goto h1
uv:
	av5 = m.G10
	if uL == av5 {
		av6 = m.G10
		av7 = *(*int32)(unsafe.Add(a, uint32(av6)+44))
		av8 = m.T0[av7].(func(*base.Module, int32) int32)(m, ap)
		a = m.M
		nf = av8
		goto h2
	}
	av9 = m.G1
	awa = *(*int32)(unsafe.Add(a, uint32(av9)+uint32(_consts[93])))
	awb = m.Env.PyObject_Format(m, ap, awa)
	a = m.M
	nf = awb
	goto h2
uw:
	awc = *(*int32)(unsafe.Add(a, uint32(ap)))
	uM = awc
	ng = nf
	goto h1
h0:
	uP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	XT = *(*int32)(unsafe.Add(a, uint32(uP)))
	if 1073741823 < XT {
		goto h3
	}
	XU = XT + -1
	*(*int32)(unsafe.Add(a, uint32(uP))) = XU
	if XU != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, uP)
	a = m.M
h3:
	uQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uQ
	aws = m.G1
	awt = *(*int32)(unsafe.Add(a, uint32(aws)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = awt
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	XV = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA
	awu = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	awv = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	XW = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	XX = 25
	XY = 31
	XZ = 2
	X0 = 7
	X1 = Fn11688(m, b, 3, awu+awv+1, XW<<(uint(XX)%32)>>(uint(XY)%32)+int32(uint32(XW)>>(uint(XZ)%32))&X0|(XV<<(uint(XX)%32)>>(uint(XY)%32)+int32(uint32(XV)>>(uint(XZ)%32))&X0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X1
	if X1 == uQ {
		YE = cA
		YF = uQ
		goto hT
	}
	X2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < X2 {
		goto h4
	}
	X3 = X2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = X3
	if X3 != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
h4:
	X4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < X4 {
		goto h5
	}
	X5 = X4 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = X5
	if X5 != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
h5:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9
	aww = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aww
	awx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = awx
	awy = m.G1
	awz = *(*int32)(unsafe.Add(a, uint32(awy)+uint32(_consts[54])))
	X6 = 0
	uR = m.Env.PyObject_VectorcallMethod(m, awz, b+28, int32(-2147483645), X6)
	a = m.M
	awA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11476(m, awA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X6
	uS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X7 = *(*int32)(unsafe.Add(a, uint32(uS)))
	if 1073741823 < X7 {
		goto h6
	}
	X8 = X7 + -1
	*(*int32)(unsafe.Add(a, uint32(uS))) = X8
	if X8 != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, uS)
	a = m.M
h6:
	uT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uT
	if uR != 0 {
		goto ux
	}
	uU = 0
	Yt = uU
	Yu = uU
	Yv = uU
	Yw = uT
	goto hU
uu:
	awh = m.G26
	if uN == awh {
		awi = m.G26
		awj = *(*int32)(unsafe.Add(a, uint32(awi)+44))
		awk = m.T0[awj].(func(*base.Module, int32) int32)(m, d9)
		a = m.M
		jH = awk
		goto bo
	}
	awl = m.G10
	if uN == awl {
		awm = m.G10
		awn = *(*int32)(unsafe.Add(a, uint32(awm)+44))
		awo = m.T0[awn].(func(*base.Module, int32) int32)(m, d9)
		a = m.M
		jH = awo
		goto bo
	}
	awp = m.G1
	awq = *(*int32)(unsafe.Add(a, uint32(awp)+uint32(_consts[93])))
	awr = m.Env.PyObject_Format(m, d9, awq)
	a = m.M
	jH = awr
	goto bo
ux:
	awB = Fn11651(m, bO, uR)
	a = m.M
	if awB == 0 {
		uI = a9
		uJ = uJ + 4
		XG = XH
		goto ui
	}
	YG = uT
	YH = uR
	goto hS
up:
	awF = m.Env.PyObject_SetAttr(m, l0, Yb, bO)
	a = m.M
	Yd = awF
	goto uq
ur:
	Yf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Yf {
		goto h7
	}
	Yg = Yf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Yg
	if Yg != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
h7:
	awG = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(awG)+uint32(_consts[60])))
	awH = *(*int32)(unsafe.Add(a, uint32(c)))
	Yi = *(*int32)(unsafe.Add(a, uint32(awH)+72))
	if Yi == 0 {
		goto uy
	}
	awI = m.T0[Yi].(func(*base.Module, int32, int32) int32)(m, l0, Yh)
	a = m.M
	gD = awI
uz:
	if gD != 0 {
		goto uA
	}
	nl = 663
	nm = 0
	goto aj
uy:
	awJ = m.Env.PyObject_GetAttr(m, l0, Yh)
	a = m.M
	gD = awJ
	goto uz
uA:
	Yj = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < Yj {
		goto h8
	}
	Yk = Yj + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = Yk
	if Yk != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
h8:
	awK = m.G5
	if gD == awK {
		goto F
	}
	Yl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Yl {
		goto uB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Yl + 1
uB:
	uV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = uV
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	awL = m.G1
	awM = *(*int32)(unsafe.Add(a, uint32(awL)+uint32(_consts[114])))
	ni = m.Env.PyObject_VectorcallMethod(m, awM, b+28, int32(-2147483647), uV)
	a = m.M
	Fn11476(m, l0)
	a = m.M
	if ni == 0 {
		nl = 664
		nm = uV
		goto aj
	}
	Ym = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < Ym {
		goto F
	}
	Yn = Ym + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = Yn
	if Yn != 0 {
		goto F
	}
	Yo = ni
	goto hV
lD:
	vg = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	vh = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	Y1 = *(*int32)(unsafe.Add(a, uint32(vh)))
	if 1073741823 < Y1 {
		goto uC
	}
	*(*int32)(unsafe.Add(a, uint32(vh))) = Y1 + 1
uC:
	Y2 = *(*int32)(unsafe.Add(a, uint32(vg)))
	if 1073741823 < Y2 {
		goto uD
	}
	*(*int32)(unsafe.Add(a, uint32(vg))) = Y2 + 1
uD:
	Y3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < Y3 {
		goto h9
	}
	Y4 = Y3 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = Y4
	if Y4 != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
h9:
	jI = vg
	vi = vh
	Y5 = 2
	Y6 = b
	goto lE
ia:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = np
	axj = m.G1
	axk = *(*int32)(unsafe.Add(a, uint32(axj)+uint32(_consts[52])))
	cC = Fn11493(m, axk)
	a = m.M
	if cC == np {
		goto bV
	}
	axl = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	axm = m.G12
	if axl == axm {
		goto uE
	}
	eb = cC
	nq = -2147483647
	nr = Xc
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	axn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = axn
	ZD = 0
	ba = Fn11494(m, eb, nr, nq, ZD)
	a = m.M
	axo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11476(m, axo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ZD
	ZE = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ZE {
		goto ib
	}
	ZF = ZE + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ZF
	if ZF != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
ib:
	if ba == 0 {
		goto bV
	}
	axp = m.G18
	if ba == axp {
		goto ic
	}
	axq = m.G17
	if ba == axq {
		goto ic
	}
	axr = m.G5
	if ba != axr {
		goto uF
	}
ic:
	axs = m.G18
	ZH = base.B2i32(ba == axs)
uG:
	ZI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ZI {
		goto id
	}
	ZJ = ZI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ZJ
	if ZJ != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
id:
	if ZH != 0 {
		cv = ve
		cw = aH
		goto df
	}
	axt = Fn11695(m, n, aH)
	a = m.M
	if axt != -1 {
		cv = ve
		cw = aH
		goto df
	}
	goto t0
ie:
	axd = m.G1
	Zu = *(*int32)(unsafe.Add(a, uint32(axd)+uint32(_consts[68])))
	axe = *(*int32)(unsafe.Add(a, uint32(c)))
	Zv = *(*int32)(unsafe.Add(a, uint32(axe)+76))
	if Zv == 0 {
		goto uH
	}
	axf = m.G18
	axg = m.T0[Zv].(func(*base.Module, int32, int32, int32) int32)(m, l0, Zu, axf)
	a = m.M
	Zw = axg
uI:
	Zx = 0
	if Zx <= Zw {
		goto ia
	}
	Zy = 0
	Z1 = Zy
	Z2 = 648
	Z3 = Zy
	Z4 = Zx
	goto bU
ig:
	Z1 = Zr
	Z2 = Zs
	Z3 = Zt
	Z4 = 0
	goto bU
lF:
	Y9 = m.Env.PyObject_IsTrue(m, ea)
	a = m.M
	if !(0 <= Y9) {
		Za = 0
		Zr = Za
		Zs = 645
		Zt = Za
		goto ig
	}
	awW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nn = awW
	Zb = base.B2i32(Y9 == 0)
	goto lG
aR:
	aw1 = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(aw1)+uint32(_consts[27])))
	aw2 = *(*int32)(unsafe.Add(a, uint32(c)))
	Zi = *(*int32)(unsafe.Add(a, uint32(aw2)+72))
	if Zi == 0 {
		goto uJ
	}
	aw3 = m.T0[Zi].(func(*base.Module, int32, int32) int32)(m, l0, Zh)
	a = m.M
	vj = aw3
uK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vj
	if vj != 0 {
		goto uL
	}
	gG = 646
	gH = jJ
	goto z
lH:
	Zf = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < Zf {
		goto ih
	}
	Zg = Zf + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = Zg
	if Zg != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	awZ = m.G1
	if aH == gF {
		goto aR
	}
	aw0 = *(*int32)(unsafe.Add(a, uint32(awZ)+uint32(_consts[29])))
	if aH != aw0 {
		goto ia
	}
	goto aR
uJ:
	aw4 = m.Env.PyObject_GetAttr(m, l0, Zh)
	a = m.M
	vj = aw4
	goto uK
uL:
	aw5 = m.G1
	aw6 = *(*int32)(unsafe.Add(a, uint32(aw5)+uint32(_consts[30])))
	jK = Fn11493(m, aw6)
	a = m.M
	if jK == 0 {
		gG = 646
		gH = jJ
		goto z
	}
	no = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Zj = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < Zj {
		goto ii
	}
	Zk = Zj + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = Zk
	if Zk != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
ii:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Zl = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < Zl {
		goto ij
	}
	Zm = Zl + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = Zm
	if Zm != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
ij:
	if no != jK {
		goto ie
	}
	aw7 = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(aw7)+uint32(_consts[27])))
	aw8 = *(*int32)(unsafe.Add(a, uint32(c)))
	Zo = *(*int32)(unsafe.Add(a, uint32(aw8)+76))
	if Zo == 0 {
		goto uM
	}
	aw9 = m.G17
	axa = m.T0[Zo].(func(*base.Module, int32, int32, int32) int32)(m, l0, Zn, aw9)
	a = m.M
	Zp = axa
uN:
	Zq = 0
	if Zq <= Zp {
		goto ie
	}
	Zr = 0
	Zs = 647
	Zt = Zq
	goto ig
uM:
	axb = m.G17
	axc = m.Env.PyObject_SetAttr(m, l0, Zn, axb)
	a = m.M
	Zp = axc
	goto uN
uH:
	axh = m.G18
	axi = m.Env.PyObject_SetAttr(m, l0, Zu, axh)
	a = m.M
	Zw = axi
	goto uI
uE:
	vk = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vk
	jL = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	Zz = *(*int32)(unsafe.Add(a, uint32(vk)))
	if 1073741823 < Zz {
		goto uO
	}
	*(*int32)(unsafe.Add(a, uint32(vk))) = Zz + 1
uO:
	ZA = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < ZA {
		goto uP
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = ZA + 1
uP:
	vl = 2
	ZB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ZB {
		eb = jL
		nq = vl
		nr = b
		goto bp
	}
	ZC = ZB + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ZC
	if ZC != 0 {
		eb = jL
		nq = vl
		nr = b
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	eb = jL
	nq = vl
	nr = b
	goto bp
uF:
	ZG = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	if 0 <= ZG {
		ZH = ZG
		goto uG
	}
	ec = 0
	y = b
	o = aA
	p = ba
	q = ec
	A = 649
	r = ec
	B = ec
	s = ec
	t = ec
	u = ec
	C = ec
	D = aH
	E = n
	F = d
	goto c
bD:
	axA = m.G1
	abq = *(*int32)(unsafe.Add(a, uint32(axA)+uint32(_consts[68])))
	axB = *(*int32)(unsafe.Add(a, uint32(c)))
	abr = *(*int32)(unsafe.Add(a, uint32(axB)+76))
	if abr == 0 {
		goto uQ
	}
	axC = m.G18
	axD = m.T0[abr].(func(*base.Module, int32, int32, int32) int32)(m, l0, abq, axC)
	a = m.M
	abs = axD
uR:
	abt = 0
	if abt <= abs {
		goto uS
	}
	cN = 0
	cO = 602
	cP = abt
	goto t
iE:
	axy = m.G17
	axz = m.Env.PyObject_SetAttr(m, l0, abm, axy)
	a = m.M
	abo = axz
	goto iF
uQ:
	axE = m.G18
	axF = m.Env.PyObject_SetAttr(m, l0, abq, axE)
	a = m.M
	abs = axF
	goto uR
uS:
	abu = m.G5
	abv = *(*int32)(unsafe.Add(a, uint32(abu)))
	if 1073741823 < abv {
		aq = b
		ar = abu
		goto g
	}
	abw = m.G5
	*(*int32)(unsafe.Add(a, uint32(abw))) = abv + 1
	aq = b
	ar = abw
	goto g
}
