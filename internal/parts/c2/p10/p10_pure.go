//go:build !arm64 && !amd64

package p10

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p9"
	"unsafe"
)

func Fn4404(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn4400(m, l0)
	return a
}
func Fn7735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7573(m, aZ)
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
	Fn7739(m)
	a = m.M
	Fn7562(m, gv+94949, s, gv+2283)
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
	gX = m.G28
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
	gA = m.G10
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	m.Env.PyErr_SetString(m, gB, gz+36199)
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
	gE = m.G13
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
	cA = Fn7565(m, bp)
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
	gQ = m.G28
	if cL == gQ {
		goto bj
	}
	gR = m.G29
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
	gZ = m.G18
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = Fn7585(m, c9, g0)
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
	dV = Fn7737(m, iC, iD)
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
	iI = m.G22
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
	d1 = Fn7737(m, iK, iL)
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
	iQ = m.G21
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
	d7 = Fn7737(m, iS, iT)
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
	hm = m.G22
	if B == hm {
		goto ae
	}
	hn = m.G21
	if B == hn {
		goto ae
	}
	ho = m.G5
	if B != ho {
		goto bA
	}
ae:
	hp = m.G22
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
	hy = m.G22
	if C == hy {
		goto ag
	}
	hz = m.G21
	if C == hz {
		goto ag
	}
	hA = m.G5
	if C != hA {
		goto bE
	}
ag:
	hB = m.G22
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
	hK = m.G22
	if D == hK {
		goto ai
	}
	hL = m.G21
	if D == hL {
		goto ai
	}
	hM = m.G5
	if D != hM {
		goto bI
	}
ai:
	hN = m.G22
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
	hW = m.G22
	if E == hW {
		goto ak
	}
	hX = m.G21
	if E == hX {
		goto ak
	}
	hY = m.G5
	if E != hY {
		goto bM
	}
ak:
	hZ = m.G22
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
	h8 = m.G22
	if F == h8 {
		goto am
	}
	h9 = m.G21
	if F == h9 {
		goto am
	}
	ia = m.G5
	if F != ia {
		goto bQ
	}
am:
	ib = m.G22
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
	dN = Fn7737(m, ir, is)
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
	ix = m.G22
	if t == ix {
		goto ap
	}
	iy = m.G21
	if t == iy {
		goto ap
	}
	iz = m.G5
	if t != iz {
		goto bW
	}
ap:
	iA = m.G22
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
	ha = m.G22
	if A == ha {
		goto aq
	}
	hb = m.G21
	if A == hb {
		goto aq
	}
	hc = m.G5
	if A != hc {
		goto bX
	}
aq:
	hd = m.G22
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
	g6 = m.G25
	if bB == g6 {
		goto o
	}
	g7 = m.G24
	if bB != g7 {
		goto bZ
	}
	if b == ax {
		goto a
	}
	goto o
bZ:
	g8 = m.G26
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
	hi = m.G25
	if bD == hi {
		goto B
	}
	hj = m.G24
	if bD != hj {
		goto b0
	}
	if b == ay {
		goto a
	}
	goto B
b0:
	hk = m.G26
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
	hu = m.G25
	if bF == hu {
		goto C
	}
	hv = m.G24
	if bF != hv {
		goto b1
	}
	if b == az {
		goto a
	}
	goto C
b1:
	hw = m.G26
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
	hG = m.G25
	if bH == hG {
		goto D
	}
	hH = m.G24
	if bH != hH {
		goto b2
	}
	if b == aA {
		goto a
	}
	goto D
b2:
	hI = m.G26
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
	hS = m.G25
	if bJ == hS {
		goto E
	}
	hT = m.G24
	if bJ != hT {
		goto b3
	}
	if b == aB {
		goto a
	}
	goto E
b3:
	hU = m.G26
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
	h4 = m.G25
	if bL == h4 {
		goto F
	}
	h5 = m.G24
	if bL != h5 {
		goto b4
	}
	if b == aC {
		goto a
	}
	goto F
b4:
	h6 = m.G26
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
	ik = m.G22
	if G == ik {
		goto as
	}
	il = m.G21
	if G == il {
		goto as
	}
	im = m.G5
	if G != im {
		goto b6
	}
as:
	in = m.G22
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
	ih = m.G25
	if bN == ih {
		goto q
	}
	ii = m.G24
	if bN != ii {
		goto b8
	}
	if b != aD {
		goto q
	}
	aE = 1
	goto r
b8:
	ij = m.G26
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
	ej = Fn7737(m, i3, i4)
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
	ed = Fn7738(m, N, V)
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
	eu = Fn7737(m, je, jf)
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
	aG = Fn7536(m, jl)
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
	eo = Fn7738(m, O, W)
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
	eG = Fn7737(m, ju, jv)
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
	I = Fn7536(m, jC)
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
	P = Fn7536(m, jI)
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
	Fn7584(m, l0+16)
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
	fc = Fn7712(m, jY, jZ)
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
	jS = m.G27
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
	aK = Fn7547(m, Y, bf, bg, 0)
	a = m.M
	Fn7518(m, aJ)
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
	jU = m.G27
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
	cb = Fn7547(m, Z, bh, bi, 0)
	a = m.M
	Fn7518(m, aN)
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
	Fn7584(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	af = e
	ag = bj
	goto i
cr:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fc
	Fn7518(m, j0)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j2 = m.G5
	if j1 == j2 {
		g = n
		goto e
	}
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[20])))
	aO = Fn7536(m, j4)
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
	Fn7584(m, l0+16)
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
	ke = m.G13
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_GivenExceptionMatches(m, ft, kf)
	a = m.M
	if kg == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	fu = Fn7565(m, cf)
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
	kq = m.G27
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
	aR = Fn7547(m, aQ, fF, fG, fH)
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
	ks = m.G27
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
	cn = Fn7547(m, aS, fT, fS, fU)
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
func Fn10954(m *base.Module, l0 int32) int32 {
	a := m.M
	var n9, acm, b, v1, acn, oa, aco, g8, v2, v3, acp, acq, acr, v4, ob, v5 int32
	var oc, acs, v6, act, v7, acu, acv, b1, km, kn, v8, acw, od, acx, g9, v9 int32
	var acy, wa, acz, acA, acB, wb, ha, ez, acC, acD, oe, hb, wc, wd, of, og int32
	var we, wf, ko, b2, kp, acE, wg, aU, wh, wi, wj, wk, wl, wm, oh, wn int32
	var wo, wp, acF, acG, acH, acI, wq, wr, aB, ws, wt, wu, c, acJ, wv, acK int32
	var ww, acL, acM, bg, acN, wx, acO, wy, acP, acQ, oi, as, wz, wA, acR, wB int32
	var wC, acS, wD, acT, acU, wE, wF, oj, wG, wH, wI, acV, wJ, acW, wK, acX int32
	var acY, acZ, ac0, wL, wM, wN, ac1, ok, ac2, hc, wO, wP, ac3, ac4, ac5, wQ int32
	var aC, ac6, wR, ac7, wS, ac8, ac9, b3, hd, wT, ada, ol, adb, he, wU, wV int32
	var adc, add, ade, wW, eA, adf, adg, om, on, wX, wY, wZ, w0, hf, eB, w1 int32
	var w2, w3, adh, w4, w5, w6, w7, w8, w9, xa, xb, cQ, adi, adj, adk, adl int32
	var at, xc, adm, xd, kq, xe, xf, xg, adn, oo, ado, hg, xh, xi, adp, adq int32
	var adr, xj, op, ads, xk, adt, xl, adu, adv, oq, hh, kr, xm, adw, or, adx int32
	var hi, xn, xo, ady, adz, adA, xp, cR, adB, xq, hj, os, xr, xs, xt, xu int32
	var adC, xv, adD, xw, adE, adF, bh, ot, ou, adG, xx, adH, xy, adI, adJ, ov int32
	var xz, xA, adK, eC, adL, adM, adN, au, xB, adO, ks, xC, xD, xE, adP, kt int32
	var adQ, ku, adR, adS, eD, ow, ox, adT, xF, adU, xG, adV, adW, b4, oy, xH int32
	var xI, xJ, adX, xK, adY, xL, adZ, ad0, xM, xN, xO, xP, ad1, ad2, bi, oz int32
	var oA, ad3, xQ, ad4, xR, ad5, ad6, oB, eE, xS, xT, ad7, eF, ad8, ad9, aea int32
	var av, xU, aeb, xV, kv, xW, xX, hk, aec, aed, xY, oC, aee, xZ, aef, x0 int32
	var aeg, aeh, bj, aei, x1, aej, x2, aek, ael, cS, eG, x3, x4, aem, cT, oD int32
	var x5, x6, x7, x8, aen, x9, aeo, ya, aep, aeq, yb, yc, yd, ye, yf, aer int32
	var aes, cU, aet, yg, aeu, yh, aev, aew, yi, yj, yk, yl, ym, aex, oE, aey int32
	var kw, yn, yo, aez, aeA, aeB, yp, yq, yr, aeC, ys, aeD, yt, aeE, aeF, eH int32
	var oF, oG, aeG, aeH, oH, hl, yu, yv, oI, oJ, yw, yx, kx, b5, ky, aeI int32
	var yy, aV, yz, yA, yB, yC, oK, yD, yE, oL, aeJ, aeK, aeL, aeM, yF, yG int32
	var hm, yH, yI, yJ, kz, kA, aeN, aeO, bk, aeP, yK, aeQ, yL, aeR, aeS, eI int32
	var hn, aeT, aeU, oM, oN, yM, yN, yO, yP, ho, yQ, yR, aeV, yS, cV, aeW int32
	var yT, yU, yV, yW, aeX, yX, aeY, yY, aeZ, ae0, yZ, y0, y1, y2, kB, oO int32
	var oP, oQ, hp, eJ, eK, eL, oR, ae1, y3, ae2, y4, ae3, ae4, y5, y6, oS int32
	var y7, y8, y9, ae5, za, ae6, zb, ae7, ae8, ae9, afa, zc, zd, afb, ze, afc int32
	var zf, afd, afe, b6, kC, zg, aff, oT, afg, hq, zh, zi, afh, afi, afj, zj int32
	var eM, zk, zl, zm, zn, afk, zo, afl, zp, afm, afn, eN, zq, afo, afp, zr int32
	var afq, zs, afr, zt, afs, aft, cW, zu, zv, afu, oU, afv, hr, zw, zx, afw int32
	var afx, afy, zy, afz, zz, afA, zA, afB, afC, b7, eO, zB, afD, oV, afE, hs int32
	var zC, zD, afF, afG, afH, zE, eP, zF, zG, zH, zI, afI, zJ, afJ, zK, afK int32
	var afL, b8, zL, afM, oW, afN, ht, zM, zN, afO, afP, afQ, zO, bl, afR, zP int32
	var afS, zQ, afT, afU, eQ, hu, zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0 int32
	var afV, oX, afW, hv, z1, z2, afX, afY, afZ, z3, aW, af0, z4, af1, z5, af2 int32
	var af3, oY, z6, af4, af5, oZ, o0, z7, z8, z9, Aa, eR, Ab, hw, Ac, af6 int32
	var Ad, aX, Ae, Af, o1, Ag, Ah, kD, Ai, Aj, af7, af8, af9, aga, Ak, Al int32
	var Am, An, Ao, Ap, Aq, Ar, agb, agc, As, o2, agd, At, age, Au, agf, agg int32
	var eS, o3, agh, agi, o4, hx, Av, Aw, o5, o6, Ax, Ay, kE, hy, kF, agj int32
	var aY, Az, AA, o7, AB, AC, am, agk, agl, agm, agn, AD, AE, AF, AG, AH int32
	var AI, AJ, AK, kG, o8, ago, agp, bm, agq, AL, agr, AM, ags, agt, eT, hz int32
	var agu, agv, o9, pa, AN, AO, AP, AQ, hA, AR, AS, agw, AT, aZ, agx, AU int32
	var AV, AW, AX, kH, agy, agz, agA, agB, AY, AZ, A0, A1, A2, agC, A3, agD int32
	var A4, agE, agF, agG, agH, A5, pb, agI, A6, agJ, A7, agK, agL, cX, agM, agN int32
	var hB, A8, A9, Ba, Bb, Bc, agO, agP, cY, agQ, Bd, agR, Be, agS, agT, Bf int32
	var Bg, eU, Bh, Bi, pc, hC, agU, agV, bn, agW, Bj, agX, Bk, agY, agZ, pd int32
	var eV, ag0, ag1, pe, pf, Bl, Bm, Bn, Bo, hD, Bp, pg, Bq, ag2, eW, ph int32
	var Br, Bs, Bt, Bu, Bv, pi, cZ, eX, Bw, Bx, ag3, By, ag4, Bz, ag5, ag6 int32
	var BA, BB, hE, BC, BD, BE, BF, pj, ag7, ag8, kI, BG, BH, BI, BJ, BK int32
	var ag9, aha, BL, pk, ahb, BM, ahc, BN, ahd, ahe, eY, pl, ahf, ahg, pm, hF int32
	var BO, BP, pn, po, BQ, BR, kJ, hG, kK, ahh, d, BS, BT, pp, BU, BV int32
	var hH, b9, kL, ahi, ahj, hI, BW, BX, pq, ahk, ahl, ca, ahm, ahn, pr, ps int32
	var BY, BZ, B0, B1, B2, B3, hJ, aho, kM, a0, ahp, B4, B5, ahq, ahr, ahs int32
	var aht, B6, hK, B7, B8, B9, ahu, ahv, Ca, hL, ahw, Cb, ahx, Cc, ahy, ahz int32
	var eZ, pt, ahA, ahB, pu, hM, Cd, Ce, pv, pw, Cf, Cg, hN, kN, kO, ahC int32
	var e0, Ch, Ci, px, Cj, Ck, Cl, Cm, Cn, hO, Co, Cp, ahD, Cq, Cr, ahE int32
	var Cs, ahF, ahG, Ct, py, Cu, Cv, Cw, Cx, Cy, ahH, ahI, ahJ, kP, Cz, CA int32
	var CB, CC, ahK, CD, ahL, CE, ahM, ahN, c0, kQ, CF, CG, kR, ahO, ahP, ahQ int32
	var cb, ahR, ahS, pz, pA, CH, CI, CJ, CK, hP, CL, pB, CM, ahT, CN, CO int32
	var c1, ahU, ahV, ahW, ahX, CP, ahY, kS, CQ, CR, CS, pC, pD, ahZ, ah0, ah1 int32
	var ah2, pE, kT, e1, pF, CT, CU, ah3, ah4, ah5, e2, CV, CW, CX, ah6, CY int32
	var ah7, CZ, ah8, ah9, c2, pG, aia, aib, C0, C1, pH, aic, C2, aid, C3, aie int32
	var aif, kU, aig, C4, pI, C5, C6, C7, aih, C8, aii, C9, aij, aik, ail, aim int32
	var Da, Db, Dc, Dd, De, ain, aio, e3, Df, Dg, Dh, Di, Dj, Dk, Dl, Dm int32
	var pJ, aip, aiq, cc, air, ais, pK, pL, Dn, Do, Dp, Dq, hQ, Dr, pM, Ds int32
	var ait, Dt, Du, c3, aiu, aiv, aiw, aix, Dv, aiy, kV, Dw, Dx, Dy, aw, n int32
	var kW, Dz, aiz, aiA, bo, aiB, DA, aiC, DB, aiD, aiE, e4, e5, aiF, aiG, pN int32
	var pO, DC, DD, DE, DF, hR, pP, DG, DH, aiH, DI, DJ, DK, DL, kX, e6 int32
	var DM, aiI, aiJ, DN, DO, kY, aiK, DP, e7, DQ, aiL, aiM, e8, DR, hS, DS int32
	var DT, aiN, aiO, bp, aiP, DU, aiQ, DV, aiR, aiS, pQ, aiT, aiU, pR, pS, DW int32
	var DX, DY, DZ, pT, D0, D1, hT, aiV, e, pU, D2, D3, kZ, D4, D5, aiW int32
	var aiX, aiY, aiZ, D6, D7, D8, ai0, ai1, e9, D9, k0, Ea, Eb, ai2, Ec, ai3 int32
	var Ed, ai4, ai5, c4, Ee, ai6, ai7, ai8, f, k1, Ef, Eg, ai9, aja, ajb, ajc int32
	var Eh, Ei, ajd, aje, fa, Ej, Ek, El, ajf, Em, ajg, En, ajh, aji, c5, Eo int32
	var ajj, ajk, ajl, l, Ep, Eq, ajm, ajn, ajo, ajp, Er, Es, ajq, ajr, pV, pW int32
	var Et, Eu, pX, Ev, Ew, cd, ajs, Ex, ajt, Ey, aju, ajv, k2, pY, Ez, ajw int32
	var ajx, ajy, g, pZ, EA, EB, ajz, ajA, ajB, ajC, EC, ED, EE, ajD, ajE, fb int32
	var EF, hU, EG, EH, ajF, ajG, EI, hV, ajH, EJ, ajI, EK, ajJ, ajK, fc, p0 int32
	var ajL, ajM, p1, hW, EL, EM, p2, p3, EN, EO, hX, k3, k4, ajN, fd, EP int32
	var EQ, p4, ER, ES, p5, p6, ET, hY, EU, EV, ajO, EW, EX, ajP, EY, ajQ int32
	var ajR, EZ, p7, E0, E1, p8, ajS, ajT, k5, E2, ajU, E3, ajV, E4, ajW, ajX int32
	var E5, p9, E6, E7, E8, ajY, ajZ, qa, E9, Fa, qb, Fb, Fc, ce, aj0, aj1 int32
	var bq, aj2, Fd, aj3, Fe, aj4, aj5, fe, aj6, aj7, qc, qd, Ff, Fg, Fh, Fi int32
	var Fj, qe, Fk, hZ, aj8, Fl, Fm, Fn, Fo, Fp, Fq, qf, c6, qg, Fr, Fs int32
	var Ft, aj9, Fu, aka, Fv, akb, akc, Fw, Fx, Fy, Fz, FA, FB, akd, ake, c7 int32
	var FC, akf, FD, akg, FE, akh, aki, FF, FG, qh, FH, FI, akj, akk, akl, h0 int32
	var FJ, FK, FL, cf, akm, akn, br, ako, FM, akp, FN, akq, akr, qi, qj, aks int32
	var akt, qk, ql, FO, FP, FQ, FR, h1, FS, qm, FT, aku, ff, qn, FU, FV int32
	var FW, FX, FY, qo, cg, c8, FZ, F0, akv, F1, akw, F2, akx, aky, c9, k6 int32
	var F3, akz, akA, F4, k7, F5, F6, akB, akC, akD, akE, da, F7, akF, akG, db int32
	var akH, F8, F9, qp, Ga, Gb, Gc, Gd, Ge, akI, Gf, akJ, Gg, akK, akL, Gh int32
	var Gi, Gj, Gk, akM, akN, Gl, qq, qr, akO, Gm, akP, Gn, akQ, akR, fg, qs int32
	var akS, akT, qt, h2, Go, Gp, qu, qv, Gq, Gr, k8, h3, k9, akU, fh, Gs int32
	var Gt, qw, Gu, Gv, Gw, Gx, Gy, Gz, GA, akV, GB, GC, akW, GD, akX, akY int32
	var GE, GF, qx, GG, GH, GI, akZ, ak0, la, GJ, ak1, GK, ak2, GL, ak3, ak4 int32
	var GM, qy, GN, GO, GP, ak5, ak6, qz, GQ, GR, qA, GS, GT, a1, GU, ak7 int32
	var ak8, GV, GW, qB, ak9, GX, ala, GY, alb, alc, fi, qC, ald, ale, qD, h4 int32
	var GZ, G2, qE, qF, G3, G4, lb, h5, lc, alf, fj, G6, G7, qG, G8, Ha int32
	var qH, qI, Hb, fk, Hc, Hd, alg, He, alh, Hf, ali, alj, dc, ld, alk, all int32
	var fl, qJ, Hg, Hh, alm, aln, alo, dd, Hi, alp, alq, alr, qK, Hj, Hk, Hl int32
	var Hm, Hn, Ho, qL, Hp, Hq, Hr, h6, als, Hs, alt, Ht, alu, alv, Hu, Hv int32
	var qM, Hw, Hx, le, h7, alw, alx, bs, aly, Hy, alz, Hz, alA, alB, qN, h8 int32
	var alC, alD, qO, qP, HA, HB, HC, HD, h9, HE, qQ, HF, alE, alF, qR, HG int32
	var HH, HI, HJ, HK, HL, qS, de, qT, HM, HN, HO, alG, HP, alH, HQ, alI int32
	var alJ, HR, ia, HS, HT, HU, alK, alL, df, alM, HV, alN, HW, alO, alP, HX int32
	var ib, qU, HY, HZ, H0, alQ, alR, fm, H1, lf, H2, H3, H4, alS, alT, bt int32
	var alU, H5, alV, H6, alW, alX, fn, alY, alZ, qV, qW, H7, H8, H9, Ia, Ib int32
	var qX, Ic, ic, al0, Id, Ie, If, Ig, Ih, Ii, qY, dg, qZ, Ij, Ik, Il int32
	var al1, Im, al2, In, al3, al4, lg, Io, al5, al6, fo, q0, Ip, Iq, al7, al8 int32
	var al9, id, Ir, ama, Is, amb, amc, dh, amd, It, Iu, Iv, Iw, q1, Ix, Iy int32
	var q2, Iz, IA, lh, ame, IB, amf, IC, amg, amh, ID, IE, li, IF, IG, ami int32
	var IH, amj, II, amk, aml, amm, amn, IJ, q3, IK, amo, amp, di, amq, IL, amr int32
	var IM, ams, amt, IN, ie, q4, IO, IP, IQ, amu, amv, fp, IR, lj, IS, IT int32
	var IU, amw, amx, IV, bu, amy, IW, amz, IX, amA, amB, fq, q5, amC, amD, q6 int32
	var ig, IY, IZ, q7, q8, I0, I1, lk, ih, ll, amE, fr, I2, I3, q9, I4 int32
	var I5, ra, rb, I6, dj, I7, I8, amF, I9, amG, Ja, amH, amI, dk, ii, amJ int32
	var amK, fs, ij, Jb, Jc, amL, amM, amN, amO, dl, Jd, amP, amQ, dm, amR, rc int32
	var Je, Jf, Jg, Jh, Ji, Jj, amS, Jk, amT, Jl, amU, amV, Jm, ik, Jn, Jo int32
	var rd, il, amW, amX, bv, amY, Jp, amZ, Jq, am0, am1, re, rf, am2, am3, rg int32
	var rh, Jr, Js, Jt, Ju, im, ri, Jv, Jw, am4, ft, rj, Jx, Jy, Jz, JA int32
	var JB, JC, dn, in, JD, JE, am5, JF, am6, JG, am7, am8, JH, rk, JI, JJ int32
	var JK, am9, ana, do, anb, JL, anc, JM, and, ane, JN, rl, rm, JO, JP, JQ int32
	var lm, anf, ang, fu, rn, JR, JS, ln, JT, JU, anh, ani, fv, lo, JV, lp int32
	var JW, JX, JY, JZ, dp, J0, anj, ank, fw, J1, lq, J2, J3, anl, anm, J4 int32
	var ro, io, ann, J5, ano, J6, anp, anq, fx, rp, anr, ans, rq, ip, J7, J8 int32
	var rr, rs, J9, Ka, iq, lr, ls, ant, fy, Kb, Kc, rt, Kd, Ke, ru, rv int32
	var Kf, rw, Kg, Kh, anu, Ki, Kj, anv, Kk, anw, anx, Kl, rx, Km, Kn, ry int32
	var anz, anA, lt, Ko, anB, Kp, anC, Kq, anD, anE, Kr, rz, Ks, Kt, Ku, anF int32
	var Kv, anG, Kw, anH, anI, dq, Kx, ir, rA, anJ, Ky, anK, Kz, anL, anM, ax int32
	var rB, anN, KA, anO, anP, anQ, anR, anS, anT, anU, anV, anW, anX, anY, lu, lv int32
	var KB, KC, KD, KE, KF, rC, rD, KG, lw, a2, anZ, an0, an1, an2, KH, an3 int32
	var KI, an4, an5, bw, an6, KJ, an7, KK, an8, an9, rE, lx, KL, KM, aoa, fz int32
	var aob, aoc, aod, KN, aoe, ly, KO, KP, KQ, aof, aog, lz, KR, aoh, KS, aoi int32
	var KT, aoj, aok, KU, rF, KV, KW, is, KX, KY, dr, aol, rG, KZ, aom, aon int32
	var lA, aoo, aop, K0, aoq, K1, aor, K2, aos, aot, fA, rH, aou, aov, rI, it int32
	var K3, K4, rJ, rK, K5, K6, lB, iu, lC, aow, a3, K7, K8, rL, K9, La int32
	var lD, Lb, aox, aoy, Lc, Ld, Le, Lf, rM, aoz, Lg, aoA, rN, lE, lF, Lh int32
	var lG, iv, Li, ds, rO, v, rP, lH, rQ, lI, rR, iw, aoB, aoC, Lj, aoD int32
	var rS, Lk, rT, Ll, Lm, rU, rV, Ln, Lo, aoE, aoF, aoG, rW, Lp, Lq, Lr int32
	var Ls, aoH, Lt, Lu, aoI, Lv, aoJ, aoK, Lw, Lx, rX, Ly, Lz, LA, aoL, LB int32
	var aoM, LC, aoN, aoO, LD, LE, LF, LG, LH, ch, LI, ix, aoP, aoQ, fB, LJ int32
	var LK, LL, lJ, LM, LN, LO, aoR, LP, aoS, LQ, aoT, aoU, an, lK, rY, aoV int32
	var LR, LS, aoW, aoX, aoY, aoZ, ao0, ao1, ao2, ao3, ao4, ao5, ao6, lL, rZ, ao7 int32
	var lM, r0, LT, a4, r1, ao8, LU, ao9, apa, apb, apc, apd, ape, apf, apg, aph int32
	var api, apj, lN, lO, bx, apk, apl, LV, apm, apn, LW, LX, LY, LZ, L0, iy int32
	var r2, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, apo, app, r3, Mj, Mk, lP int32
	var apq, apr, lQ, r4, aps, Ml, apt, apu, apv, apw, apx, apy, apz, apA, apB, apC int32
	var apD, by, r5, fC, Mm, apE, apF, apG, Mn, iz, r6, Mo, Mp, lR, apH, apI int32
	var Mq, Mr, Ms, apJ, r7, fD, r8, Mt, Mu, Mv, Mw, Mx, r9, lS, My, Mz int32
	var MA, MB, fE, sa, fF, MC, MD, ME, MF, MG, MH, MI, MJ, sb, sc, sd int32
	var se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, MK, ML int32
	var MM, MN, MO, MP, MQ, MR, MS, MT, MU, MV, MW, apK, apL, iA, ss, MX int32
	var MY, MZ, apM, apN, apO, M0, M1, M2, M3, st, apP, ci, apQ, apR, M4, apS int32
	var M5, apT, M6, apU, apV, M7, iB, su, M8, M9, iC, Na, Nb, Nc, Nd, Ne int32
	var lT, lU, iD, Nf, Ng, Nh, Ni, Nj, sv, sw, cj, ck, lV, fG, fH, fI int32
	var sx, sy, Nk, bz, bA, bB, Nl, dt, du, lW, w, x, lX, lY, lZ, l1 int32
	var l2, l3, l4, Nm, fJ, fK, fL, fM, fN, fO, fP, fQ, Nn, No, apW, Np int32
	var apX, Nq, apY, apZ, R, Nr, bC, ah, ap0, sz, Ns, ap1, ap2, l5, Nt, ap3 int32
	var ap4, sA, iE, Nu, Nv, sB, sC, Nw, Nx, iF, l6, l7, Ny, ap5, a5, sD int32
	var Nz, NA, l8, NB, ap6, ap7, NC, ND, NE, NF, sE, ap8, NG, ap9, sF, l9 int32
	var ma, NH, mb, iG, NI, bD, dv, h, dw, fR, dx, fS, dy, iH, aqa, aqb int32
	var NJ, aqc, sG, NK, sH, NL, NM, sI, sJ, NN, NO, aqd, aqe, aqf, mc, sK int32
	var NP, NQ, NR, NS, aqg, aqh, aqi, NT, md, aqj, NU, NV, NW, NX, NY, NZ int32
	var me, a6, N0, sL, aqk, aql, bE, sM, N1, N2, sN, aqm, N3, aqn, aqo, aqp int32
	var aqq, aqr, aqs, aqt, aqu, aqv, aqw, aqx, mf, sO, N4, N5, N6, N7, N8, dz int32
	var aqy, aqz, cl, mg, N9, Oa, aqA, aqB, cm, aqC, aqD, sP, sQ, Ob, Oc, Od int32
	var Oe, Of, Og, fT, mh, aqE, aqF, dA, Oh, fU, Oi, Oj, Ok, Ol, Om, On int32
	var Oo, aqG, Op, Oq, Or, Os, sR, sS, aqH, aqI, bF, aqJ, Ot, aqK, Ou, aqL int32
	var aqM, sT, iI, aqN, aqO, sU, sV, Ov, Ow, Ox, Oy, iJ, Oz, sW, OA, aqP int32
	var fV, sX, OB, OC, OD, OE, OF, sY, dB, fW, OG, OH, aqQ, OI, aqR, OJ int32
	var aqS, aqT, OK, fX, OL, OM, ON, aqU, aqV, dC, aqW, OO, aqX, OP, aqY, aqZ int32
	var OQ, fY, OR, OS, OT, fZ, OU, OV, OW, OX, OY, OZ, O0, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, O1, ga, O2, aq0, O3, aq1, O4, aq2, aq3 int32
	var G, O5, O6, iK, gb, aq4, sZ, O7, aq5, aq6, iL, O8, aq7, aq8, s0, iM int32
	var O9, Pa, s1, Pb, Pc, dD, mi, mj, gc, aq9, aD, ara, Pd, Pe, mk, Pf int32
	var Pg, Ph, Pi, Pj, Pk, Pl, arb, arc, Pm, Pn, Po, ml, mm, ard, Pp, mn int32
	var are, s2, mo, mp, mq, Pq, S, mr, iN, Pr, gd, dE, j, dF, ge, dG int32
	var bG, dH, arf, arg, Ps, arh, s3, Pt, s4, Pu, Pv, s5, s6, Pw, Px, ari int32
	var arj, ark, ms, Py, Pz, PA, PB, arl, arm, arn, mt, PC, PD, s7, PE, PF int32
	var PG, PH, PI, PJ, mu, bH, PK, s8, aro, arp, dI, mv, PL, PM, s9, arq int32
	var PN, arr, ars, art, aru, arv, arw, arx, ary, arz, arA, arB, mw, dJ, arC, arD int32
	var PO, PP, PQ, arE, arF, cn, arG, arH, ta, tb, PR, PS, PT, PU, gf, PV int32
	var PW, mx, arI, arJ, dK, PX, gg, PY, PZ, P0, P1, P2, P3, P4, P5, arK int32
	var arL, arM, tc, P6, P7, P8, P9, arN, arO, Qa, td, iO, arP, Qb, arQ, Qc int32
	var arR, arS, gh, te, arT, arU, tf, iP, Qd, Qe, tg, th, Qf, Qg, my, iQ int32
	var mz, arV, gi, Qh, Qi, ti, Qj, Qk, tj, tk, Ql, gj, Qm, Qn, arW, Qo int32
	var Qp, arX, Qq, arY, arZ, Qr, tl, Qs, Qt, tm, ar0, ar1, mA, Qu, ar2, Qv int32
	var ar3, Qw, ar4, ar5, Qx, tn, Qy, Qz, mB, mC, dL, to, tp, tq, tr, ts int32
	var tt, tu, tv, mD, QA, QB, tw, QC, QD, QE, QF, QG, QH, QI, QJ, iR int32
	var iS, iT, tx, QK, ar6, QL, ar7, QM, ar8, ar9, H, QN, a7, T, QO, QP int32
	var QQ, QR, gk, asa, ty, QS, asb, asc, iU, QT, asd, ase, iV, iW, QU, QV int32
	var tz, QW, QX, dM, iX, mE, mF, QY, asf, QZ, Q0, mG, gl, Q1, asg, ash int32
	var Q2, Q3, mH, asi, Q4, mI, ai, Q5, tA, tB, Q6, Q7, Q8, gm, dN, i int32
	var dO, gn, dP, bI, dQ, asj, ask, Q9, asl, tC, Ra, tD, Rb, Rc, tE, mJ int32
	var tF, Rd, asm, asn, aso, tG, Re, Rf, Rg, Rh, asp, asq, mK, Ri, Rj, Rk int32
	var Rl, tH, Rm, Rn, Ro, Rp, mL, a8, Rq, asr, ass, Rr, Rs, mM, Rt, Ru int32
	var dR, tI, ast, Rv, asu, asv, asw, asx, asy, asz, asA, asB, asC, asD, asE, iY int32
	var Rw, asF, asG, co, tJ, Rx, Ry, Rz, asH, asI, cp, asJ, asK, tK, tL, RA int32
	var RB, RC, RD, gp, RE, mN, RF, asL, asM, dS, RG, asN, RH, RI, RJ, RK int32
	var RL, RM, RN, RO, RP, asO, mO, RQ, RR, tM, RS, RT, RU, asP, asQ, bJ int32
	var asR, RV, asS, RW, asT, asU, gq, asV, asW, tN, tO, RX, RY, RZ, R0, R1 int32
	var R2, iZ, asX, R3, gr, asY, R4, R5, R6, R7, R8, R9, dT, gs, Sa, Sb int32
	var asZ, Sc, as0, Sd, as1, as2, Se, Sf, Sg, Sh, Si, Sj, as3, as4, dU, as5 int32
	var Sk, as6, Sl, as7, as8, Sm, Sn, So, Sp, Sq, Sr, k, Ss, as9, St, ata int32
	var Su, atb, atc, dV, i0, i1, atd, Sv, ate, Sw, atf, atg, mP, ath, ati, i2 int32
	var tP, Sx, Sy, Sz, atj, atk, atl, SA, SB, SC, SD, atm, cq, atn, ato, SE int32
	var atp, SF, atq, SG, atr, ats, SH, mQ, SI, SJ, SK, SL, SM, SN, mR, gt int32
	var gu, SO, SP, SQ, SR, gv, SS, ST, SU, SV, SW, SX, SY, SZ, S0, mS int32
	var S1, S2, S3, S4, S5, S6, S7, S8, S9, Ta, tQ, tR, tS, tT, tU, tV int32
	var tW, mT, Tb, Tc, Td, Te, Tf, Tg, Th, Ti, Tj, Tk, i3, i4, i5, i6 int32
	var i7, i8, i9, ja, jb, jc, jd, Tl, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, Tm, Tn, To, Tp, tX, Tq, Tr, Ts, Tt, Tu, Tv int32
	var Tw, Tx, mU, mV, tY, Ty, Tz, TA, TB, TC, TD, tZ, TE, TF, att, atu int32
	var dW, atv, TG, atw, TH, atx, aty, TI, dX, TJ, TK, TL, atz, atA, dY, atB int32
	var TM, atC, TN, atD, atE, TO, dZ, TP, TQ, TR, bK, atF, TS, je, TT, atG int32
	var atH, TU, mW, TV, d0, atI, TW, atJ, TX, atK, atL, TY, d1, TZ, T1, T2 int32
	var atM, atN, d2, atO, T3, atP, T4, atQ, atR, T5, d3, T6, T7, T8, mX, T9 int32
	var atS, Ua, atT, Ub, atU, atV, ay, t0, atW, Uc, atX, atY, atZ, at0, at1, at2 int32
	var at3, at4, at5, at6, at7, mY, jf, mZ, at8, at9, aua, Ud, aub, auc, az, Ue int32
	var aud, Uf, aue, Ug, auf, aug, Uh, Ui, Uj, Uk, auh, aui, d4, auj, Ul, auk int32
	var Um, aul, aum, Un, jg, Uo, Up, Uq, Ur, d5, bL, aun, Us, auo, Ut, aup int32
	var auq, Uu, Uv, Uw, Ux, Uy, aur, Uz, aus, UA, aut, auu, UB, UC, UD, m0 int32
	var t1, aE, d6, auv, t2, UE, auw, aux, t3, UF, auy, auz, UG, UH, UI, t4 int32
	var auA, UJ, t5, m1, UK, d7, t6, m2, t7, z, t8, m3, t9, jh, auB, auC int32
	var UL, auD, ua, UM, ub, UN, UO, uc, ud, UP, UQ, auE, auF, auG, ji, ue int32
	var UR, US, UT, UU, auH, UV, auI, UW, auJ, auK, UX, UY, m4, UZ, U0, U1 int32
	var gw, U2, uf, auL, auM, jj, jk, U3, U4, U5, auN, U6, auO, U7, auP, auQ int32
	var ao, ug, auR, U8, U9, auS, auT, auU, auV, auW, auX, auY, auZ, au0, au1, au2 int32
	var m5, jl, au3, uh, m6, Va, aG, ui, au4, Vb, au5, au6, au7, au8, au9, ava int32
	var avb, avc, avd, ave, avf, m7, m8, bM, avg, avh, Vc, avi, avj, Vd, Ve, Vf int32
	var Vg, Vh, jm, m9, Vi, Vj, Vk, Vl, Vm, Vn, Vo, Vp, Vq, Vr, avk, avl int32
	var avm, Vs, uj, avn, Vt, Vu, avo, gx, jn, Vv, Vw, Vx, Vy, Vz, VA, VB int32
	var VC, VD, VE, VF, VG, gy, uk, ul, um, un, uo, up, uq, ur, us, jo int32
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, VH, VI, jC int32
	var VJ, VK, avp, avq, jD, ut, VL, VM, VN, avr, avs, avt, uu, uv, VO, VP int32
	var VQ, VR, uw, ux, cr, gz, avu, avv, VS, avw, VT, avx, avy, VU, VV, VW int32
	var jE, VX, VY, na, VZ, V0, V1, V2, cs, ct, cu, V3, gA, V4, V5, V6 int32
	var V7, V8, V9, Wa, Wb, d8, Wc, Wd, We, Wf, Wg, Wh, Wi, Wj, Wk, Wl int32
	var uy, nb, nc, Wm, Wn, Wo, Wp, uz, Wq, Wr, Ws, Wt, Wu, Wv, Ww, Wx int32
	var Wy, Wz, WA, WB, WC, WD, WE, WF, WG, WH, WI, WJ, WK, WL, WM, WN int32
	var WO, WP, WQ, WR, WS, WT, WU, WV, WW, WX, WY, WZ, W0, W1, W2, W3 int32
	var W4, W5, W6, W7, W8, W9, aA, Xa, uA, uB, Xb, Xc, Xd, Xe, cv, cw int32
	var avz, avA, Xf, avB, uC, Xg, uD, Xh, uE, Xi, nd, uF, Xj, avC, avD, avE int32
	var uG, Xk, Xl, bN, avF, avG, cx, Xm, avH, Xn, avI, Xo, avJ, avK, Xp, Xq int32
	var Xr, Xs, avL, Xt, avM, Xu, avN, avO, cy, Xv, avP, Xw, avQ, Xx, avR, avS int32
	var Xy, cz, Xz, XA, XB, uH, avT, avU, ne, XC, XD, XE, bO, gB, XF, XG int32
	var uI, uJ, XH, XI, avV, avW, a9, XJ, XK, avX, XL, avY, XM, avZ, av0, ap int32
	var uK, jF, uL, av1, XN, XO, av2, av3, av4, av5, av6, av7, av8, av9, awa, awb int32
	var awc, nf, jG, awd, uM, ng, XP, aF, awe, awf, gC, nh, XQ, XR, XS, d9 int32
	var uN, awg, XT, awh, awi, awj, awk, awl, awm, awn, awo, awp, awq, awr, aws, jH int32
	var uO, cA, uP, XU, XV, uQ, awt, awu, XW, awv, aww, XX, XY, XZ, X0, X1 int32
	var X2, X3, X4, X5, X6, awx, awy, awz, awA, X7, uR, awB, uS, X8, X9, uT int32
	var uU, awC, Ya, Yb, awD, Yc, awE, Yd, awF, awG, Ye, Yf, Yg, Yh, awH, Yi int32
	var awI, Yj, awJ, awK, gD, Yk, Yl, awL, Ym, uV, awM, awN, ni, Yn, Yo, Yp int32
	var Yq, Yr, Ys, Yt, Yu, Yv, Yw, Yx, Yy, Yz, YA, YB, YC, YD, YE, YF int32
	var YG, nj, YH, YI, nk, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, u8, u9, va, vb, vc, YJ, nl, nm, gE, YK, YL, YM, YN, YO, YP int32
	var YQ, YR, YS, vd, YT, YU, YV, YW, YX, YY, YZ, Y0, Y1, aH, ve, vf int32
	var awO, awP, cB, awQ, awR, vg, vh, Y2, Y3, Y4, Y5, jI, vi, Y6, Y7, awS int32
	var Y8, Y9, jJ, ea, awT, awU, awV, awW, Za, Zb, awX, nn, Zc, Zd, Ze, Zf int32
	var awY, awZ, gF, Zg, Zh, aw0, aw1, aw2, Zi, aw3, Zj, aw4, aw5, vj, aw6, aw7 int32
	var jK, no, Zk, Zl, Zm, Zn, aw8, Zo, aw9, Zp, axa, axb, axc, axd, Zq, Zr int32
	var Zs, Zt, Zu, axe, Zv, axf, Zw, axg, axh, axi, axj, Zx, Zy, Zz, np, axk int32
	var axl, cC, axm, axn, vk, jL, ZA, ZB, vl, ZC, ZD, eb, nq, nr, axo, ZE int32
	var ba, axp, ZF, ZG, axq, axr, axs, axt, ZH, ec, ZI, ZJ, ZK, axu, ZL, ZM int32
	var ZN, ZO, ZP, ZQ, ZR, ZS, ZT, ZU, ZV, ZW, ZX, ZY, ZZ, vm, vn, vo int32
	var vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, ns, nt, nu int32
	var nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, Z0, Z1, Z2 int32
	var Z3, Z4, Z5, jM, Z6, gG, gH, ed, vC, ee, vD, vE, vF, vG, vH, vI int32
	var vJ, vK, Z7, vL, vM, gI, jN, Z8, Z9, aaa, aab, gJ, aac, aI, aad, aj int32
	var ak, al, aae, aaf, aag, aah, jO, jP, jQ, jR, jS, gK, gL, gM, gN, gO int32
	var gP, I, J, K, L, N, O, P, Q, jT, jU, jV, jW, jX, jY, jZ int32
	var j0, j1, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, ef, eg, aai, aaj int32
	var aak, aal, aam, aan, aao, aap, aaq, vN, nI, nJ, nK, nL, nM, nN, nO, nP int32
	var aar, vO, vP, bb, vQ, vR, vS, aas, aat, aau, aav, aaw, vT, aax, aay, aaz int32
	var aaA, aaB, aaC, aaD, aaE, aaF, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, aaG, vU, vV, vW, nQ, aaH, aaI, aaJ, aaK, aaL, aaM, aaN, aaO, aaP int32
	var aaQ, aaR, aaS, aaT, aaU, aaV, aaW, aaX, aaY, aaZ, aa0, aa1, aa2, aa3, aa4, aa5 int32
	var aa6, aa7, aa8, aa9, aba, abb, abc, abd, abe, abf, abg, vX, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, abh, abi, eh, g5, g6 int32
	var g7, abj, abk, abl, abm, axv, abn, axw, abo, axx, axy, axz, axA, abp, abq, axB int32
	var abr, axC, abs, axD, axE, axF, axG, abt, abu, abv, abw, abx, vY, aby, abz, abA int32
	var abB, aJ, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int32
	var kg, abC, abD, bc, bd, ei, nR, vZ, ej, kh, ki, kj, kk, be, bf, abE int32
	var abF, abG, abH, abI, nS, aK, aL, cN, cO, cP, kl, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, ek, el, em, en, eo, ep, eq, er, es, abJ, abK, abL, abM int32
	var abN, abO, abP, abQ, abR, abS, v0, y, o, p, q, A, r, B, s, t int32
	var u, C, D, E, F, nT, abT, abU, abV, abW, abX, abY, abZ, ab0, nU, ab1 int32
	var ab2, ab3, ab4, ab5, ab6, ab7, ab8, ab9, aca, acb, nV, nW, nX, nY, nZ, n0 int32
	var n1, n2, n3, n4, n5, n6, n7, n8, acc, acd, et, eu, ev, ew, ex, ey int32
	var ace, acf, acg, ach, aci, acj, ack, acl, aq, ar int32
	n9 = 0
	acm = m.G0
	b = acm - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n9
	v1 = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[23])))
	oa = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[24])))
	aco = *(*int32)(unsafe.Add(a, uint32(oa)+12))
	g8 = m.Env.X_PyDict_GetItem_KnownHash(m, acn, oa, aco)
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
	acs = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[25])))
	act = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(act)+72))
	if v7 == 0 {
		goto in
	}
	acu = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, l0, v6)
	a = m.M
	b1 = acu
io:
	km = 0
	kn = 583
	if b1 == km {
		be = km
		bf = kn
		goto j
	}
	v8 = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[23])))
	od = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[26])))
	acx = *(*int32)(unsafe.Add(a, uint32(od)+12))
	g9 = m.Env.X_PyDict_GetItem_KnownHash(m, acw, od, acx)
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
	acy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ha = acy
	ez = g9
bq:
	acC = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	acD = m.G27
	if acC == acD {
		goto iq
	}
	ko = b + 4
	b2 = 0
	kp = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	acE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wg = 0
	aU = Fn10758(m, acE, ko, kp, wg)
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
	acF = m.G22
	if aU == acF {
		goto bu
	}
	acG = m.G21
	if aU == acG {
		goto bu
	}
	acH = m.G5
	if aU != acH {
		goto ir
	}
bu:
	acI = m.G22
	ws = base.B2i32(aU == acI)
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
	acJ = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(acJ)+uint32(_consts[25])))
	acK = *(*int32)(unsafe.Add(a, uint32(c)))
	ww = *(*int32)(unsafe.Add(a, uint32(acK)+72))
	if ww == 0 {
		goto iu
	}
	acL = m.T0[ww].(func(*base.Module, int32, int32) int32)(m, l0, wv)
	a = m.M
	bg = acL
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
	abJ = ek
	abK = el
	abL = em
	abM = en
	abN = eo
	abO = ep
	abP = eq
	abQ = er
	abR = es
	abS = 0
ix:
	v0 = 0
	y = b
	o = abJ
	p = abK
	q = abL
	A = abM
	r = abN
	B = abO
	s = abP
	t = abQ
	u = abR
	C = abS
	D = v0
	E = v0
	F = v0
c:
	nT = *(*int32)(unsafe.Add(a, uint32(y)+44))
	if nT == 0 {
		goto an
	}
	abT = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < abT {
		goto an
	}
	abU = abT + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = abU
	if abU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
an:
	if o == 0 {
		goto ao
	}
	abV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < abV {
		goto ao
	}
	abW = abV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = abW
	if abW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	if p == 0 {
		goto ap
	}
	abX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < abX {
		goto ap
	}
	abY = abX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = abY
	if abY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	if u == 0 {
		goto aq
	}
	abZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < abZ {
		goto aq
	}
	ab0 = abZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ab0
	if ab0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	nU = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if nU == 0 {
		goto ar
	}
	ab1 = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < ab1 {
		goto ar
	}
	ab2 = ab1 + -1
	*(*int32)(unsafe.Add(a, uint32(nU))) = ab2
	if ab2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, nU)
	a = m.M
ar:
	if t == 0 {
		goto as
	}
	ab3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab3 {
		goto as
	}
	ab4 = ab3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab4
	if ab4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	if s == 0 {
		goto at
	}
	ab5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab5 {
		goto at
	}
	ab6 = ab5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab6
	if ab6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	if r == 0 {
		goto au
	}
	ab7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab7 {
		goto au
	}
	ab8 = ab7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab8
	if ab8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	if q == 0 {
		goto av
	}
	ab9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab9 {
		goto av
	}
	aca = ab9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aca
	if aca != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	acb = m.G1
	Fn10771(m, acb+21104, A, acb+2309)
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
	acc = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < acc {
		et = n2
		eu = n3
		ev = n4
		ew = n5
		ex = n6
		ey = n7
		goto aw
	}
	acd = acc + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = acd
	if acd != 0 {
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
	ace = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ace {
		goto ax
	}
	acf = ace + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = acf
	if acf != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
ax:
	if ex == 0 {
		goto ay
	}
	acg = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < acg {
		goto ay
	}
	ach = acg + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ach
	if ach != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
ay:
	if ew == 0 {
		goto az
	}
	aci = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < aci {
		goto az
	}
	acj = aci + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = acj
	if acj != 0 {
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
	ack = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ack {
		aq = et
		ar = eu
		goto g
	}
	acl = ack + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = acl
	if acl != 0 {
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
	acp = m.G13
	acq = *(*int32)(unsafe.Add(a, uint32(acp)))
	acr = m.Env.PyErr_GivenExceptionMatches(m, v3, acq)
	a = m.M
	if acr != 0 {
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
	ob = Fn10774(m, oa)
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
	acv = m.Env.PyObject_GetAttr(m, l0, v6)
	a = m.M
	b1 = acv
	goto io
by:
	nS = 0
	aM = nS
	aN = abF
	aO = abG
	aP = abH
	aQ = abI
	aR = nS
	aS = nS
	aT = nS
	goto l
j:
	abE = 0
	abF = be
	abG = abE
	abH = bf
	abI = abE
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
	acz = m.G13
	acA = *(*int32)(unsafe.Add(a, uint32(acz)))
	acB = m.Env.PyErr_GivenExceptionMatches(m, wa, acA)
	a = m.M
	if acB == 0 {
		kh = b1
		ki = km
		kj = kn
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iB:
	wb = Fn10774(m, od)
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
	abC = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < abC {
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
	abD = abC + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = abD
	if abD != 0 {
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
	j6 = abz
	j7 = abA
	j8 = aJ
	j9 = aJ
	ka = aJ
	kb = aJ
	kc = abB
	kd = aJ
	ke = aJ
	kf = aJ
	kg = aJ
	goto aA
aB:
	aby = 0
	cN = aby
	cO = vY
	cP = aby
	goto t
aC:
	abj = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < abj {
		goto bB
	}
	abk = abj + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = abk
	if abk != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bB:
	abl = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < abl {
		goto bC
	}
	abm = abl + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = abm
	if abm != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
bC:
	if cW != g7 {
		goto bD
	}
	axv = m.G1
	abn = *(*int32)(unsafe.Add(a, uint32(axv)+uint32(_consts[27])))
	axw = *(*int32)(unsafe.Add(a, uint32(c)))
	abo = *(*int32)(unsafe.Add(a, uint32(axw)+76))
	if abo == 0 {
		goto iE
	}
	axx = m.G21
	axy = m.T0[abo].(func(*base.Module, int32, int32, int32) int32)(m, l0, abn, axx)
	a = m.M
	abp = axy
iF:
	abq = 0
	if abq <= abp {
		goto bD
	}
	cN = 0
	cO = 601
	cP = abq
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
	en = abh
	eo = eh
	ep = abi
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
	gR = aa6
	gS = aa7
	gT = vX
	gU = aa8
	gV = vX
	gW = aa9
	gX = vX
	gY = aba
	gZ = abb
	g0 = abc
	g1 = abd
	g2 = abe
	g3 = abf
	g4 = abg
	goto H
bJ:
	aa5 = 0
	aa6 = aaW
	aa7 = aaX
	aa8 = aaY
	aa9 = aaZ
	aba = aa5
	abb = aa5
	abc = aa0
	abd = aa1
	abe = aa2
	abf = aa3
	abg = aa4
	goto bI
bK:
	aaW = aaO
	aaX = 0
	aaY = aaP
	aaZ = aaQ
	aa0 = aaR
	aa1 = aaS
	aa2 = aaT
	aa3 = aaU
	aa4 = aaV
	goto bJ
bL:
	aaO = 0
	aaP = aaH
	aaQ = aaI
	aaR = aaJ
	aaS = aaK
	aaT = aaL
	aaU = aaM
	aaV = aaN
	goto bK
aD:
	nQ = 0
	aaH = vU
	aaI = nQ
	aaJ = vV
	aaK = nQ
	aaL = nQ
	aaM = nQ
	aaN = vW
	goto bL
n:
	aaG = 0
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
	D = aaG
	E = aaG
	F = b0
	goto c
bM:
	aaF = 0
	bP = b
	bQ = aaF
	bR = aax
	bS = aay
	bT = aaz
	bU = aaA
	bV = aaF
	bW = aaB
	bX = aaC
	bY = aaD
	bZ = aaE
	b0 = d
	goto n
bN:
	vT = 0
	aax = vT
	aay = aas
	aaz = aat
	aaA = aau
	aaB = aav
	aaC = vT
	aaD = vT
	aaE = aaw
	goto bM
aE:
	vS = 0
	aas = vS
	aat = vQ
	aau = vS
	aav = vS
	aaw = vR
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
	aar = 0
	bP = b
	bQ = aar
	bR = nI
	bS = nJ
	bT = nK
	bU = nL
	bV = aar
	bW = nM
	bX = nN
	bY = nO
	bZ = nP
	b0 = d
	goto n
bO:
	vN = 0
	nI = vN
	nJ = aam
	nK = aan
	nL = aao
	nM = aap
	nN = vN
	nO = vN
	nP = aaq
	goto Q
bP:
	aal = 0
	aam = aai
	aan = aaj
	aao = aal
	aap = aal
	aaq = aak
	goto bO
u:
	aai = 0
	aaj = ef
	aak = eg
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
	jO = aae
	jP = aaf
	jQ = aag
	jR = aah
	jS = 0
	goto J
f:
	aae = aj
	aaf = ak
	aag = al
	aah = 0
	goto bQ
i:
	aad = 0
	aj = aad
	ak = aI
	al = aad
	goto f
y:
	aac = 0
	aj = aac
	ak = gJ
	al = aac
	goto f
bR:
	aj = 0
	ak = aaa
	al = aab
	goto f
bS:
	Z9 = 0
	aj = Z9
	ak = Z8
	al = Z9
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
	Z7 = 0
	y = b
	o = vD
	p = vE
	q = vF
	A = Dz
	r = vG
	B = Z7
	s = vH
	t = vI
	u = vJ
	C = vK
	D = Z7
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
	gH = Z6
	goto z
bU:
	jM = 0
	y = b
	o = aA
	p = jM
	q = Z2
	A = Z3
	r = Z4
	B = jM
	s = Z5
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
	Z0 = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < Z0 {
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
	Z1 = Z0 + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = Z1
	if Z1 != 0 {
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
	afb = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(afb)+uint32(_consts[25])))
	afc = *(*int32)(unsafe.Add(a, uint32(c)))
	zf = *(*int32)(unsafe.Add(a, uint32(afc)+72))
	if zf == 0 {
		goto iG
	}
	afd = m.T0[zf].(func(*base.Module, int32, int32) int32)(m, l0, ze)
	a = m.M
	b6 = afd
iH:
	kC = 599
	if b6 == 0 {
		nR = kC
		goto P
	}
	zg = m.G1
	aff = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[23])))
	oT = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[28])))
	afg = *(*int32)(unsafe.Add(a, uint32(oT)+12))
	hq = m.Env.X_PyDict_GetItem_KnownHash(m, aff, oT, afg)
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
	afk = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(afk)+uint32(_consts[25])))
	afl = *(*int32)(unsafe.Add(a, uint32(c)))
	zp = *(*int32)(unsafe.Add(a, uint32(afl)+72))
	if zp == 0 {
		goto iK
	}
	afm = m.T0[zp].(func(*base.Module, int32, int32) int32)(m, l0, zo)
	a = m.M
	eN = afm
iL:
	if eN == 0 {
		vZ = kC
		goto am
	}
	zq = *(*int32)(unsafe.Add(a, uint32(eN)))
	afo = m.G1
	afp = *(*int32)(unsafe.Add(a, uint32(afo)+uint32(_consts[29])))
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
	if eN != afp {
		goto iM
	}
iJ:
	afq = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[27])))
	afr = *(*int32)(unsafe.Add(a, uint32(c)))
	zt = *(*int32)(unsafe.Add(a, uint32(afr)+72))
	if zt == 0 {
		goto iN
	}
	afs = m.T0[zt].(func(*base.Module, int32, int32) int32)(m, l0, zs)
	a = m.M
	cW = afs
iO:
	zu = 600
	if cW == 0 {
		vZ = zu
		goto am
	}
	zv = m.G1
	afu = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[23])))
	oU = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[30])))
	afv = *(*int32)(unsafe.Add(a, uint32(oU)+12))
	hr = m.Env.X_PyDict_GetItem_KnownHash(m, afu, oU, afv)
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
	ac1 = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[23])))
	ok = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[24])))
	ac2 = *(*int32)(unsafe.Add(a, uint32(ok)+12))
	hc = m.Env.X_PyDict_GetItem_KnownHash(m, ac1, ok, ac2)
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
	ac6 = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(ac6)+uint32(_consts[25])))
	ac7 = *(*int32)(unsafe.Add(a, uint32(c)))
	wS = *(*int32)(unsafe.Add(a, uint32(ac7)+72))
	if wS == 0 {
		goto iR
	}
	ac8 = m.T0[wS].(func(*base.Module, int32, int32) int32)(m, l0, wR)
	a = m.M
	b3 = ac8
iS:
	hd = 586
	if b3 == 0 {
		be = aC
		bf = hd
		goto j
	}
	wT = m.G1
	ada = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[23])))
	ol = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[31])))
	adb = *(*int32)(unsafe.Add(a, uint32(ol)+12))
	he = m.Env.X_PyDict_GetItem_KnownHash(m, ada, ol, adb)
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
	adf = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	adg = m.G27
	if adf == adg {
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
	adh = Fn10758(m, hf, w1, w2, w3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = adh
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
	adi = m.G22
	if cQ == adi {
		goto b7
	}
	adj = m.G21
	if cQ == adj {
		goto b7
	}
	adk = m.G5
	if cQ != adk {
		goto iW
	}
b7:
	adl = m.G22
	xd = base.B2i32(cQ != adl)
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
	adn = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[23])))
	oo = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[28])))
	ado = *(*int32)(unsafe.Add(a, uint32(oo)+12))
	hg = m.Env.X_PyDict_GetItem_KnownHash(m, adn, oo, ado)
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
	ae1 = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(ae1)+uint32(_consts[25])))
	ae2 = *(*int32)(unsafe.Add(a, uint32(c)))
	y4 = *(*int32)(unsafe.Add(a, uint32(ae2)+76))
	if y4 == 0 {
		goto i2
	}
	ae3 = m.T0[y4].(func(*base.Module, int32, int32, int32) int32)(m, l0, y3, oR)
	a = m.M
	y5 = ae3
i3:
	y6 = 0
	if y6 <= y5 {
		goto i4
	}
	aK = y6
	aL = 587
	goto k
iu:
	acM = m.Env.PyObject_GetAttr(m, l0, wv)
	a = m.M
	bg = acM
	goto iv
iw:
	acN = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(acN)+uint32(_consts[32])))
	acO = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	wy = *(*int32)(unsafe.Add(a, uint32(acO)+72))
	if wy == 0 {
		goto i5
	}
	acP = m.T0[wy].(func(*base.Module, int32, int32) int32)(m, bg, wx)
	a = m.M
	oi = acP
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
	acQ = m.Env.PyObject_GetAttr(m, bg, wx)
	a = m.M
	oi = acQ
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
	acR = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(acR)+uint32(_consts[25])))
	wC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	acS = *(*int32)(unsafe.Add(a, uint32(c)))
	wD = *(*int32)(unsafe.Add(a, uint32(acS)+76))
	if wD == 0 {
		goto i8
	}
	acT = m.T0[wD].(func(*base.Module, int32, int32, int32) int32)(m, l0, wB, wC)
	a = m.M
	wE = acT
i9:
	wF = 0
	if wF <= wE {
		goto ja
	}
	aK = wF
	aL = 584
	goto k
i8:
	acU = m.Env.PyObject_SetAttr(m, l0, wB, wC)
	a = m.M
	wE = acU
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
	acV = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(acV)+uint32(_consts[33])))
	acW = *(*int32)(unsafe.Add(a, uint32(c)))
	wK = *(*int32)(unsafe.Add(a, uint32(acW)+76))
	if wK == wI {
		goto jb
	}
	acX = m.G22
	acY = m.T0[wK].(func(*base.Module, int32, int32, int32) int32)(m, l0, wJ, acX)
	a = m.M
	wL = acY
jc:
	wM = 0
	if wM <= wL {
		goto h
	}
	aK = wM
	aL = 585
	goto k
jb:
	acZ = m.G22
	ac0 = m.Env.PyObject_SetAttr(m, l0, wJ, acZ)
	a = m.M
	wL = ac0
	goto jc
iQ:
	wP = m.Env.PyErr_Occurred(m)
	a = m.M
	if wP == 0 {
		goto jd
	}
	ac3 = m.G13
	ac4 = *(*int32)(unsafe.Add(a, uint32(ac3)))
	ac5 = m.Env.PyErr_GivenExceptionMatches(m, wP, ac4)
	a = m.M
	if ac5 == 0 {
		goto bz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jd:
	wQ = Fn10774(m, ok)
	a = m.M
	if wQ == 0 {
		goto bz
	}
	aC = wQ
	goto b2
iR:
	ac9 = m.Env.PyObject_GetAttr(m, l0, wR)
	a = m.M
	b3 = ac9
	goto iS
iT:
	wV = m.Env.PyErr_Occurred(m)
	a = m.M
	if wV == 0 {
		goto je
	}
	adc = m.G13
	add = *(*int32)(unsafe.Add(a, uint32(adc)))
	ade = m.Env.PyErr_GivenExceptionMatches(m, wV, add)
	a = m.M
	if ade == 0 {
		kh = b3
		ki = aC
		kj = hd
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
je:
	wW = Fn10774(m, ol)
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
	adm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xd = base.B2i32(xc == 0)
	kq = adm
	goto iX
iY:
	ads = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[25])))
	adt = *(*int32)(unsafe.Add(a, uint32(c)))
	xl = *(*int32)(unsafe.Add(a, uint32(adt)+72))
	if xl == 0 {
		goto jh
	}
	adu = m.T0[xl].(func(*base.Module, int32, int32) int32)(m, l0, xk)
	a = m.M
	oq = adu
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
	adw = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[23])))
	or = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[34])))
	adx = *(*int32)(unsafe.Add(a, uint32(or)+12))
	hi = m.Env.X_PyDict_GetItem_KnownHash(m, adw, or, adx)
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
	adB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xq = m.Env.PyObject_IsInstance(m, adB, cR)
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
	adp = m.G13
	adq = *(*int32)(unsafe.Add(a, uint32(adp)))
	adr = m.Env.PyErr_GivenExceptionMatches(m, xi, adq)
	a = m.M
	if adr != 0 {
		goto jl
	}
	xj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xj
	aK = xj
	aL = 587
	goto k
cd:
	op = Fn10774(m, oo)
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
	adv = m.Env.PyObject_GetAttr(m, l0, xk)
	a = m.M
	oq = adv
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
	ady = m.G13
	adz = *(*int32)(unsafe.Add(a, uint32(ady)))
	adA = m.Env.PyErr_GivenExceptionMatches(m, xo, adz)
	a = m.M
	if adA == 0 {
		eJ = hh
		eK = kr
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jm:
	xp = Fn10774(m, or)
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
	adC = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(adC)+uint32(_consts[25])))
	adD = *(*int32)(unsafe.Add(a, uint32(c)))
	xw = *(*int32)(unsafe.Add(a, uint32(adD)+72))
	if xw == 0 {
		goto jo
	}
	adE = m.T0[xw].(func(*base.Module, int32, int32) int32)(m, l0, xv)
	a = m.M
	bh = adE
jp:
	ot = 0
	ou = 590
	if bh == ot {
		eJ = ot
		eK = ou
		goto A
	}
	adG = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(adG)+uint32(_consts[35])))
	adH = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	xy = *(*int32)(unsafe.Add(a, uint32(adH)+72))
	if xy == 0 {
		goto jq
	}
	adI = m.T0[xy].(func(*base.Module, int32, int32) int32)(m, bh, xx)
	a = m.M
	ov = adI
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
	adK = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if adK == eC {
		goto ch
	}
	adL = m.G21
	if eC == adL {
		goto ch
	}
	adM = m.G5
	if eC != adM {
		goto js
	}
ch:
	adN = m.G22
	ks = eC
	xC = base.B2i32(eC != adN)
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
	adP = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(adP)+uint32(_consts[25])))
	adQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ku = *(*int32)(unsafe.Add(a, uint32(adQ)+72))
	if xC != 0 {
		goto ju
	}
	if ku == 0 {
		goto jv
	}
	adR = m.T0[ku].(func(*base.Module, int32, int32) int32)(m, l0, kt)
	a = m.M
	eD = adR
jw:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eD
	ow = 0
	ox = 591
	if eD == ow {
		eJ = ow
		eK = ox
		goto A
	}
	adT = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(adT)+uint32(_consts[35])))
	adU = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	xG = *(*int32)(unsafe.Add(a, uint32(adU)+72))
	if xG == 0 {
		goto jx
	}
	adV = m.T0[xG].(func(*base.Module, int32, int32) int32)(m, eD, xF)
	a = m.M
	b4 = adV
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
	adX = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(adX)+uint32(_consts[25])))
	adY = *(*int32)(unsafe.Add(a, uint32(c)))
	xL = *(*int32)(unsafe.Add(a, uint32(adY)+76))
	if xL == xJ {
		goto jz
	}
	adZ = m.T0[xL].(func(*base.Module, int32, int32, int32) int32)(m, l0, xK, b4)
	a = m.M
	xM = adZ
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
	aex = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[23])))
	oE = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[36])))
	aey = *(*int32)(unsafe.Add(a, uint32(oE)+12))
	kw = m.Env.X_PyDict_GetItem_KnownHash(m, aex, oE, aey)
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
	aeC = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(aeC)+uint32(_consts[25])))
	aeD = *(*int32)(unsafe.Add(a, uint32(c)))
	yt = *(*int32)(unsafe.Add(a, uint32(aeD)+72))
	if yt == 0 {
		goto jE
	}
	aeE = m.T0[yt].(func(*base.Module, int32, int32) int32)(m, l0, ys)
	a = m.M
	eH = aeE
jF:
	oF = 596
	if eH == 0 {
		vY = oF
		goto aB
	}
	oG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aeG = *(*int32)(unsafe.Add(a, uint32(oG)+4))
	aeH = m.G27
	if aeG == aeH {
		goto jG
	}
	kx = b + 4
	b5 = 0
	ky = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	aeI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yy = 0
	aV = Fn10758(m, aeI, kx, ky, yy)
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
	aeJ = m.G22
	if aV == aeJ {
		goto cm
	}
	aeK = m.G21
	if aV == aeK {
		goto cm
	}
	aeL = m.G5
	if aV != aeL {
		goto jH
	}
cm:
	aeM = m.G22
	yH = base.B2i32(aV == aeM)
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
	aeN = m.G1
	aeO = *(*int32)(unsafe.Add(a, uint32(aeN)+uint32(_consts[37])))
	bk = Fn10757(m, aeO)
	a = m.M
	if bk == kz {
		be = kz
		bf = kA
		goto j
	}
	aeP = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(aeP)+uint32(_consts[25])))
	aeQ = *(*int32)(unsafe.Add(a, uint32(c)))
	yL = *(*int32)(unsafe.Add(a, uint32(aeQ)+72))
	if yL == 0 {
		goto jJ
	}
	aeR = m.T0[yL].(func(*base.Module, int32, int32) int32)(m, l0, yK)
	a = m.M
	eI = aeR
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
	adF = m.Env.PyObject_GetAttr(m, l0, xv)
	a = m.M
	bh = adF
	goto jp
jq:
	adJ = m.Env.PyObject_GetAttr(m, bh, xx)
	a = m.M
	ov = adJ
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
	adO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ks = adO
	xC = base.B2i32(xB == 0)
	goto jt
ju:
	if ku == 0 {
		goto jM
	}
	ad1 = m.T0[ku].(func(*base.Module, int32, int32) int32)(m, l0, kt)
	a = m.M
	bi = ad1
jN:
	oz = 0
	oA = 592
	if bi == oz {
		bc = oA
		bd = oz
		goto m
	}
	ad3 = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(ad3)+uint32(_consts[38])))
	ad4 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	xR = *(*int32)(unsafe.Add(a, uint32(ad4)+72))
	if xR == 0 {
		goto jO
	}
	ad5 = m.T0[xR].(func(*base.Module, int32, int32) int32)(m, bi, xQ)
	a = m.M
	oB = ad5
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
	adS = m.Env.PyObject_GetAttr(m, l0, kt)
	a = m.M
	eD = adS
	goto jw
jx:
	adW = m.Env.PyObject_GetAttr(m, eD, xF)
	a = m.M
	b4 = adW
	goto jy
jz:
	ad0 = m.Env.PyObject_SetAttr(m, l0, xK, b4)
	a = m.M
	xM = ad0
	goto jA
jM:
	ad2 = m.Env.PyObject_GetAttr(m, l0, kt)
	a = m.M
	bi = ad2
	goto jN
jO:
	ad6 = m.Env.PyObject_GetAttr(m, bi, xQ)
	a = m.M
	oB = ad6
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
	ad7 = m.G22
	eF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ad7 == eF {
		goto cp
	}
	ad8 = m.G21
	if eF == ad8 {
		goto cp
	}
	ad9 = m.G5
	if eF != ad9 {
		goto jR
	}
cp:
	aea = m.G22
	xV = base.B2i32(eF != aea)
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
	aec = m.G1
	aed = *(*int32)(unsafe.Add(a, uint32(aec)+uint32(_consts[39])))
	xY = Fn10757(m, aed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xY
	oC = 593
	if xY == 0 {
		bc = oC
		bd = hk
		goto m
	}
	aee = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(aee)+uint32(_consts[25])))
	aef = *(*int32)(unsafe.Add(a, uint32(c)))
	x0 = *(*int32)(unsafe.Add(a, uint32(aef)+72))
	if x0 == 0 {
		goto jU
	}
	aeg = m.T0[x0].(func(*base.Module, int32, int32) int32)(m, l0, xZ)
	a = m.M
	bj = aeg
jV:
	if bj == 0 {
		bc = oC
		bd = hk
		goto m
	}
	aei = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(aei)+uint32(_consts[38])))
	aej = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	x2 = *(*int32)(unsafe.Add(a, uint32(aej)+72))
	if x2 == 0 {
		goto jW
	}
	aek = m.T0[x2].(func(*base.Module, int32, int32) int32)(m, bj, x1)
	a = m.M
	cS = aek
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
	aeb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xV = base.B2i32(xU == 0)
	kv = aeb
	goto jS
jT:
	yf = 595
	aer = m.G1
	aes = *(*int32)(unsafe.Add(a, uint32(aer)+uint32(_consts[28])))
	cU = Fn10757(m, aes)
	a = m.M
	if cU == 0 {
		bc = yf
		bd = hk
		goto m
	}
	aet = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(aet)+uint32(_consts[25])))
	aeu = *(*int32)(unsafe.Add(a, uint32(c)))
	yh = *(*int32)(unsafe.Add(a, uint32(aeu)+76))
	if yh == 0 {
		goto jZ
	}
	aev = m.T0[yh].(func(*base.Module, int32, int32, int32) int32)(m, l0, yg, cU)
	a = m.M
	yi = aev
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
	aeh = m.Env.PyObject_GetAttr(m, l0, xZ)
	a = m.M
	bj = aeh
	goto jV
jW:
	ael = m.Env.PyObject_GetAttr(m, bj, x1)
	a = m.M
	cS = ael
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
	aem = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cT = Fn10762(m, aem, cS)
	a = m.M
	if cT == 0 {
		abz = 593
		abA = 0
		abB = cS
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
	aen = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(aen)+uint32(_consts[25])))
	aeo = *(*int32)(unsafe.Add(a, uint32(c)))
	ya = *(*int32)(unsafe.Add(a, uint32(aeo)+76))
	if ya == 0 {
		goto j1
	}
	aep = m.T0[ya].(func(*base.Module, int32, int32, int32) int32)(m, l0, x9, cT)
	a = m.M
	yb = aep
j2:
	yc = 0
	if yc <= yb {
		goto j3
	}
	abF = cT
	abG = 0
	abH = 593
	abI = yc
	goto by
j1:
	aeq = m.Env.PyObject_SetAttr(m, l0, x9, cT)
	a = m.M
	yb = aeq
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
	aew = m.Env.PyObject_SetAttr(m, l0, yg, cU)
	a = m.M
	yi = aew
	goto j0
jB:
	yo = m.Env.PyErr_Occurred(m)
	a = m.M
	if yo == 0 {
		goto cu
	}
	aez = m.G13
	aeA = *(*int32)(unsafe.Add(a, uint32(aez)))
	aeB = m.Env.PyErr_GivenExceptionMatches(m, yo, aeA)
	a = m.M
	if aeB != 0 {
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
	yq = Fn10774(m, oE)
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
	aeF = m.Env.PyObject_GetAttr(m, l0, ys)
	a = m.M
	eH = aeF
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
	aeS = m.Env.PyObject_GetAttr(m, l0, yK)
	a = m.M
	eI = aeS
	goto jK
jL:
	aeT = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	aeU = m.G27
	if aeT == aeU {
		goto j8
	}
	ho = bk
	yQ = b + 4
	yR = -2147483647
j9:
	aeV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = aeV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	yS = 0
	cV = Fn10758(m, ho, yQ, yR, yS)
	a = m.M
	aeW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10740(m, aeW)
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
	aeX = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[25])))
	aeY = *(*int32)(unsafe.Add(a, uint32(c)))
	yY = *(*int32)(unsafe.Add(a, uint32(aeY)+76))
	if yY == 0 {
		goto ka
	}
	aeZ = m.T0[yY].(func(*base.Module, int32, int32, int32) int32)(m, l0, yX, cV)
	a = m.M
	yZ = aeZ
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
	ae0 = m.Env.PyObject_SetAttr(m, l0, yX, cV)
	a = m.M
	yZ = ae0
	goto kb
i2:
	ae4 = m.Env.PyObject_SetAttr(m, l0, y3, oR)
	a = m.M
	y5 = ae4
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
	ae5 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(ae5)+uint32(_consts[33])))
	ae6 = *(*int32)(unsafe.Add(a, uint32(c)))
	zb = *(*int32)(unsafe.Add(a, uint32(ae6)+76))
	if zb == y9 {
		goto ke
	}
	ae7 = m.G22
	ae8 = m.T0[zb].(func(*base.Module, int32, int32, int32) int32)(m, l0, za, ae7)
	a = m.M
	zc = ae8
kf:
	zd = 0
	if zd <= zc {
		goto h
	}
	aK = zd
	aL = 588
	goto k
ke:
	ae9 = m.G22
	afa = m.Env.PyObject_SetAttr(m, l0, za, ae9)
	a = m.M
	zc = afa
	goto kf
iG:
	afe = m.Env.PyObject_GetAttr(m, l0, ze)
	a = m.M
	b6 = afe
	goto iH
iI:
	zi = m.Env.PyErr_Occurred(m)
	a = m.M
	if zi == 0 {
		goto kg
	}
	afh = m.G13
	afi = *(*int32)(unsafe.Add(a, uint32(afh)))
	afj = m.Env.PyErr_GivenExceptionMatches(m, zi, afi)
	a = m.M
	if afj == 0 {
		be = b6
		bf = kC
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kg:
	zj = Fn10774(m, oT)
	a = m.M
	if zj == 0 {
		be = b6
		bf = kC
		goto j
	}
	eM = zj
	goto bY
iM:
	afz = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[25])))
	afA = *(*int32)(unsafe.Add(a, uint32(c)))
	zA = *(*int32)(unsafe.Add(a, uint32(afA)+72))
	if zA == 0 {
		goto kh
	}
	afB = m.T0[zA].(func(*base.Module, int32, int32) int32)(m, l0, zz)
	a = m.M
	b7 = afB
ki:
	eO = 604
	if b7 == 0 {
		nR = eO
		goto P
	}
	zB = m.G1
	afD = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[23])))
	oV = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[40])))
	afE = *(*int32)(unsafe.Add(a, uint32(oV)+12))
	hs = m.Env.X_PyDict_GetItem_KnownHash(m, afD, oV, afE)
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
	afI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(afI)+uint32(_consts[25])))
	afJ = *(*int32)(unsafe.Add(a, uint32(c)))
	zK = *(*int32)(unsafe.Add(a, uint32(afJ)+72))
	if zK == 0 {
		goto kk
	}
	afK = m.T0[zK].(func(*base.Module, int32, int32) int32)(m, l0, zJ)
	a = m.M
	b8 = afK
kl:
	if b8 == 0 {
		nR = eO
		goto P
	}
	zL = m.G1
	afM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[23])))
	oW = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[41])))
	afN = *(*int32)(unsafe.Add(a, uint32(oW)+12))
	ht = m.Env.X_PyDict_GetItem_KnownHash(m, afM, oW, afN)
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
	afR = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(afR)+uint32(_consts[40])))
	afS = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	zQ = *(*int32)(unsafe.Add(a, uint32(afS)+72))
	if zQ == 0 {
		goto kn
	}
	afT = m.T0[zQ].(func(*base.Module, int32, int32) int32)(m, bl, zP)
	a = m.M
	eQ = afT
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
	afn = m.Env.PyObject_GetAttr(m, l0, zo)
	a = m.M
	eN = afn
	goto iL
iN:
	aft = m.Env.PyObject_GetAttr(m, l0, zs)
	a = m.M
	cW = aft
	goto iO
iP:
	zx = m.Env.PyErr_Occurred(m)
	a = m.M
	if zx == 0 {
		goto kq
	}
	afw = m.G13
	afx = *(*int32)(unsafe.Add(a, uint32(afw)))
	afy = m.Env.PyErr_GivenExceptionMatches(m, zx, afx)
	a = m.M
	if afy == 0 {
		goto bE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kq:
	zy = Fn10774(m, oU)
	a = m.M
	if zy != 0 {
		g7 = zy
		goto aC
	}
	goto bE
kh:
	afC = m.Env.PyObject_GetAttr(m, l0, zz)
	a = m.M
	b7 = afC
	goto ki
kj:
	zD = m.Env.PyErr_Occurred(m)
	a = m.M
	if zD == 0 {
		goto kr
	}
	afF = m.G13
	afG = *(*int32)(unsafe.Add(a, uint32(afF)))
	afH = m.Env.PyErr_GivenExceptionMatches(m, zD, afG)
	a = m.M
	if afH == 0 {
		be = b7
		bf = eO
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kr:
	zE = Fn10774(m, oV)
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
	afV = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[23])))
	oX = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[42])))
	afW = *(*int32)(unsafe.Add(a, uint32(oX)+12))
	hv = m.Env.X_PyDict_GetItem_KnownHash(m, afV, oX, afW)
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
	af0 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(af0)+uint32(_consts[25])))
	af1 = *(*int32)(unsafe.Add(a, uint32(c)))
	z5 = *(*int32)(unsafe.Add(a, uint32(af1)+72))
	if z5 == 0 {
		goto ku
	}
	af2 = m.T0[z5].(func(*base.Module, int32, int32) int32)(m, l0, z4)
	a = m.M
	oY = af2
kv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oY
	z6 = 607
	if oY == 0 {
		be = aW
		bf = z6
		goto j
	}
	af4 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	af5 = m.G27
	if af4 == af5 {
		goto kw
	}
	eR = 0
	Ab = b + 4
	hw = aW
	Ac = -2147483647
kx:
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	af6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af6
	Ad = 0
	aX = Fn10758(m, hw, Ab, Ac, Ad)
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
		abh = z6
		abi = kD
		goto bH
	}
	af7 = m.G22
	if aX == af7 {
		goto cH
	}
	af8 = m.G21
	if aX == af8 {
		goto cH
	}
	af9 = m.G5
	if aX != af9 {
		goto ky
	}
cH:
	aga = m.G22
	Am = base.B2i32(aX == aga)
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
	afL = m.Env.PyObject_GetAttr(m, l0, zJ)
	a = m.M
	b8 = afL
	goto kl
km:
	zN = m.Env.PyErr_Occurred(m)
	a = m.M
	if zN == 0 {
		goto kB
	}
	afO = m.G13
	afP = *(*int32)(unsafe.Add(a, uint32(afO)))
	afQ = m.Env.PyErr_GivenExceptionMatches(m, zN, afP)
	a = m.M
	if afQ == 0 {
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kB:
	zO = Fn10774(m, oW)
	a = m.M
	if zO == 0 {
		goto bF
	}
	bl = zO
	goto cD
kn:
	afU = m.Env.PyObject_GetAttr(m, bl, zP)
	a = m.M
	eQ = afU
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
	afX = m.G13
	afY = *(*int32)(unsafe.Add(a, uint32(afX)))
	afZ = m.Env.PyErr_GivenExceptionMatches(m, z2, afY)
	a = m.M
	if afZ == 0 {
		goto bG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kC:
	z3 = Fn10774(m, oX)
	a = m.M
	if z3 == 0 {
		goto bG
	}
	aW = z3
	goto cE
ku:
	af3 = m.Env.PyObject_GetAttr(m, l0, z4)
	a = m.M
	oY = af3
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
	agb = m.G1
	agc = *(*int32)(unsafe.Add(a, uint32(agb)+uint32(_consts[43])))
	As = Fn10757(m, agc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = As
	o2 = 609
	if As == 0 {
		bc = o2
		bd = kD
		goto m
	}
	agd = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(agd)+uint32(_consts[25])))
	age = *(*int32)(unsafe.Add(a, uint32(c)))
	Au = *(*int32)(unsafe.Add(a, uint32(age)+72))
	if Au == 0 {
		goto kF
	}
	agf = m.T0[Au].(func(*base.Module, int32, int32) int32)(m, l0, At)
	a = m.M
	eS = agf
kG:
	if eS == 0 {
		bc = o2
		bd = kD
		goto m
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	agh = *(*int32)(unsafe.Add(a, uint32(o3)+4))
	agi = m.G27
	if agh == agi {
		goto kH
	}
	kE = b + 4
	hy = 0
	kF = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	agj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aY = Fn10758(m, agj, kE, kF, 0)
	a = m.M
	Fn10740(m, hy)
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
	agk = m.G22
	if aY == agk {
		goto cP
	}
	agl = m.G21
	if aY == agl {
		goto cP
	}
	agm = m.G5
	if aY != agm {
		goto kI
	}
cP:
	agn = m.G22
	AF = base.B2i32(aY == agn)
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
	agg = m.Env.PyObject_GetAttr(m, l0, At)
	a = m.M
	eS = agg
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
	ago = m.G1
	agp = *(*int32)(unsafe.Add(a, uint32(ago)+uint32(_consts[44])))
	bm = Fn10757(m, agp)
	a = m.M
	if bm == kG {
		be = kG
		bf = o8
		goto j
	}
	agq = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(agq)+uint32(_consts[25])))
	agr = *(*int32)(unsafe.Add(a, uint32(c)))
	AM = *(*int32)(unsafe.Add(a, uint32(agr)+72))
	if AM == 0 {
		goto kN
	}
	ags = m.T0[AM].(func(*base.Module, int32, int32) int32)(m, l0, AL)
	a = m.M
	eT = ags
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
	agt = m.Env.PyObject_GetAttr(m, l0, AL)
	a = m.M
	eT = agt
	goto kO
kP:
	agu = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	agv = m.G27
	if agu == agv {
		goto kQ
	}
	hA = bm
	AR = b + 4
	AS = -2147483647
kR:
	agw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = agw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eT
	AT = 0
	aZ = Fn10758(m, hA, AR, AS, AT)
	a = m.M
	agx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10740(m, agx)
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
		abh = o8
		abi = kH
		goto bH
	}
	agy = m.G22
	if aZ == agy {
		goto cT
	}
	agz = m.G21
	if aZ == agz {
		goto cT
	}
	agA = m.G5
	if aZ != agA {
		goto kS
	}
cT:
	agB = m.G22
	A0 = base.B2i32(aZ == agB)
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
	agC = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(agC)+uint32(_consts[45])))
	agD = *(*int32)(unsafe.Add(a, uint32(c)))
	A4 = *(*int32)(unsafe.Add(a, uint32(agD)+76))
	if A4 == 0 {
		goto kV
	}
	agE = m.G22
	agF = m.T0[A4].(func(*base.Module, int32, int32, int32) int32)(m, l0, A3, agE)
	a = m.M
	A5 = agF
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
	ag9 = m.G1
	aha = *(*int32)(unsafe.Add(a, uint32(ag9)+uint32(_consts[46])))
	BL = Fn10757(m, aha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = BL
	pk = 623
	if BL == 0 {
		bc = pk
		bd = kH
		goto m
	}
	ahb = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(ahb)+uint32(_consts[25])))
	ahc = *(*int32)(unsafe.Add(a, uint32(c)))
	BN = *(*int32)(unsafe.Add(a, uint32(ahc)+72))
	if BN == 0 {
		goto k0
	}
	ahd = m.T0[BN].(func(*base.Module, int32, int32) int32)(m, l0, BM)
	a = m.M
	eY = ahd
k1:
	if eY == 0 {
		bc = pk
		bd = kH
		goto m
	}
	pl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahf = *(*int32)(unsafe.Add(a, uint32(pl)+4))
	ahg = m.G27
	if ahf == ahg {
		goto k2
	}
	kJ = b + 4
	hG = 0
	kK = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b))) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eY
	ahh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = Fn10758(m, ahh, kJ, kK, 0)
	a = m.M
	Fn10740(m, hG)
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
	abJ = b9
	abK = b9
	abL = b9
	abM = pk
	abN = b9
	abO = b9
	abP = b9
	abQ = b9
	abR = b9
	abS = hH
	goto ix
kV:
	agG = m.G22
	agH = m.Env.PyObject_SetAttr(m, l0, A3, agG)
	a = m.M
	A5 = agH
	goto kW
kX:
	agI = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(agI)+uint32(_consts[25])))
	agJ = *(*int32)(unsafe.Add(a, uint32(c)))
	A7 = *(*int32)(unsafe.Add(a, uint32(agJ)+72))
	if A7 == 0 {
		goto k4
	}
	agK = m.T0[A7].(func(*base.Module, int32, int32) int32)(m, l0, A6)
	a = m.M
	cX = agK
k5:
	if cX != 0 {
		goto k6
	}
	cN = 0
	cO = 615
	cP = pb
	goto t
k4:
	agL = m.Env.PyObject_GetAttr(m, l0, A6)
	a = m.M
	cX = agL
	goto k5
k6:
	agM = m.G1
	agN = *(*int32)(unsafe.Add(a, uint32(agM)+uint32(_consts[47])))
	hB = Fn10757(m, agN)
	a = m.M
	if hB == 0 {
		abz = 615
		abA = 0
		abB = cX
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
	agO = m.G1
	agP = *(*int32)(unsafe.Add(a, uint32(agO)+uint32(_consts[28])))
	cY = Fn10757(m, agP)
	a = m.M
	if cY == 0 {
		vY = Bc
		goto aB
	}
	agQ = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(agQ)+uint32(_consts[25])))
	agR = *(*int32)(unsafe.Add(a, uint32(c)))
	Be = *(*int32)(unsafe.Add(a, uint32(agR)+76))
	if Be == 0 {
		goto k8
	}
	agS = m.T0[Be].(func(*base.Module, int32, int32, int32) int32)(m, l0, Bd, cY)
	a = m.M
	Bf = agS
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
	ag7 = m.G1
	ag8 = *(*int32)(unsafe.Add(a, uint32(ag7)+uint32(_consts[48])))
	kI = m.Env.PyObject_VectorcallMethod(m, ag8, b, int32(-2147483647), pj)
	a = m.M
	Fn10740(m, l0)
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
	agU = m.G1
	agV = *(*int32)(unsafe.Add(a, uint32(agU)+uint32(_consts[49])))
	bn = Fn10757(m, agV)
	a = m.M
	if bn == pc {
		bc = hC
		bd = pc
		goto m
	}
	agW = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(agW)+uint32(_consts[25])))
	agX = *(*int32)(unsafe.Add(a, uint32(c)))
	Bk = *(*int32)(unsafe.Add(a, uint32(agX)+72))
	if Bk == 0 {
		goto ld
	}
	agY = m.T0[Bk].(func(*base.Module, int32, int32) int32)(m, l0, Bj)
	a = m.M
	pd = agY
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
	agT = m.Env.PyObject_SetAttr(m, l0, Bd, cY)
	a = m.M
	Bf = agT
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
	agZ = m.Env.PyObject_GetAttr(m, l0, Bj)
	a = m.M
	pd = agZ
	goto le
lf:
	ag0 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ag1 = m.G27
	if ag0 == ag1 {
		goto lg
	}
	hD = bn
	Bp = b + 4
	pg = 0
	Bq = -2147483647
lh:
	*(*int32)(unsafe.Add(a, uint32(b))) = pg
	ag2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag2
	eW = Fn10758(m, hD, Bp, Bq, 0)
	a = m.M
	Fn10740(m, pg)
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
	cZ = Fn10899(m, eW, pi, pi)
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
	ag3 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(ag3)+uint32(_consts[25])))
	ag4 = *(*int32)(unsafe.Add(a, uint32(c)))
	Bz = *(*int32)(unsafe.Add(a, uint32(ag4)+76))
	if Bz == 0 {
		goto ll
	}
	ag5 = m.T0[Bz].(func(*base.Module, int32, int32, int32) int32)(m, l0, By, cZ)
	a = m.M
	BA = ag5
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
	ag6 = m.Env.PyObject_SetAttr(m, l0, By, cZ)
	a = m.M
	BA = ag6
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
	ahe = m.Env.PyObject_GetAttr(m, l0, BM)
	a = m.M
	eY = ahe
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
	ahi = m.G1
	ahj = *(*int32)(unsafe.Add(a, uint32(ahi)+uint32(_consts[50])))
	hI = Fn10757(m, ahj)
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
	ahk = m.G1
	ahl = *(*int32)(unsafe.Add(a, uint32(ahk)+uint32(_consts[51])))
	ca = Fn10757(m, ahl)
	a = m.M
	if ca == pq {
		vO = kL
		vP = pq
		goto aF
	}
	ahm = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	ahn = m.G27
	if ahm == ahn {
		goto lr
	}
	B2 = b + 4
	B3 = -2147483647
	hJ = ca
ls:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	aho = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = aho
	kM = 0
	a0 = Fn10758(m, hJ, B2, B3, kM)
	a = m.M
	ahp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10740(m, ahp)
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
	ahq = m.G22
	if a0 == ahq {
		goto c8
	}
	ahr = m.G21
	if a0 == ahr {
		goto c8
	}
	ahs = m.G5
	if a0 != ahs {
		goto lt
	}
c8:
	aht = m.G22
	B7 = base.B2i32(a0 == aht)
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
	ahu = m.G1
	ahv = *(*int32)(unsafe.Add(a, uint32(ahu)+uint32(_consts[49])))
	Ca = Fn10757(m, ahv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Ca
	hL = 626
	if Ca == 0 {
		ef = hL
		eg = hH
		goto u
	}
	ahw = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(ahw)+uint32(_consts[25])))
	ahx = *(*int32)(unsafe.Add(a, uint32(c)))
	Cc = *(*int32)(unsafe.Add(a, uint32(ahx)+72))
	if Cc == 0 {
		goto lw
	}
	ahy = m.T0[Cc].(func(*base.Module, int32, int32) int32)(m, l0, Cb)
	a = m.M
	eZ = ahy
lx:
	if eZ == 0 {
		ef = hL
		eg = hH
		goto u
	}
	pt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahA = *(*int32)(unsafe.Add(a, uint32(pt)+4))
	ahB = m.G27
	if ahA == ahB {
		goto ly
	}
	hN = 0
	kN = b + 4
	kO = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	ahC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e0 = Fn10758(m, ahC, kN, kO, 0)
	a = m.M
	Fn10740(m, hN)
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
	Cn = Fn10899(m, e0, Cm, Cm)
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
	Fn10740(m, ZZ)
	a = m.M
	vm = b
	vn = ZL
	vo = ZM
	vp = ZN
	vq = ZO
	vr = ZP
	vs = ZQ
	vt = ZR
	vu = ZS
	vv = ZT
	vw = ZU
	vx = ZV
	vy = ZW
	vz = ZX
	vA = ZY
	vB = d
	goto bX
dd:
	uB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Xb = *(*int32)(unsafe.Add(a, uint32(uB)))
	if 1073741823 < Xb {
		goto de
	}
	Xc = Xb + -1
	*(*int32)(unsafe.Add(a, uint32(uB))) = Xc
	if Xc != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, uB)
	a = m.M
de:
	Xd = b + 4
	Xe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Xe
	cv = Xa
	cw = Xe
df:
	if uA != 0 {
		goto lA
	}
	avz = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	avA = m.G28
	Xf = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if avz != avA {
		goto lB
	}
	if Xf <= cv {
		goto S
	}
	avB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	uC = *(*int32)(unsafe.Add(a, uint32(avB+cv<<2)))
	Xg = *(*int32)(unsafe.Add(a, uint32(uC)))
	if Xg < 1073741824 {
		uE = uC
		Xi = Xg
		goto dg
	}
	nd = uC
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nd
	aH = nd
	ve = cv + 1
lC:
	Fn10740(m, cw)
	a = m.M
	vf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vf
	awO = m.G1
	awP = *(*int32)(unsafe.Add(a, uint32(awO)+uint32(_consts[52])))
	cB = Fn10757(m, awP)
	a = m.M
	if cB == vf {
		Z6 = vf
		goto bT
	}
	awQ = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	awR = m.G27
	if awQ == awR {
		goto lD
	}
	jI = cB
	vi = 0
	Y6 = -2147483647
	Y7 = Xd
lE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(b))) = vi
	awS = Fn10758(m, jI, Y7, Y6, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = awS
	Fn10740(m, vi)
	a = m.M
	Y8 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < Y8 {
		goto di
	}
	Y9 = Y8 + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = Y9
	if Y9 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
di:
	jJ = 0
	ea = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ea == jJ {
		Z6 = jJ
		goto bT
	}
	awT = m.G22
	if ea == awT {
		goto dj
	}
	awU = m.G21
	if ea == awU {
		goto dj
	}
	awV = m.G5
	if ea != awV {
		goto lF
	}
dj:
	awW = m.G22
	nn = ea
	Zc = base.B2i32(ea != awW)
lG:
	Zd = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < Zd {
		goto dk
	}
	Ze = Zd + -1
	*(*int32)(unsafe.Add(a, uint32(nn))) = Ze
	if Ze != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, nn)
	a = m.M
dk:
	Zf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Zf
	if Zc == Zf {
		goto aR
	}
	awY = m.G1
	awZ = *(*int32)(unsafe.Add(a, uint32(awY)+uint32(_consts[28])))
	gF = Fn10757(m, awZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gF
	if gF != 0 {
		goto lH
	}
	gG = 645
	gH = jJ
	goto z
dl:
	W9 = 0
	j2 = b
	j3 = WY
	j4 = WZ
	j5 = W0
	j6 = W1
	j7 = W2
	j8 = W3
	j9 = W4
	ka = W5
	kb = W6
	kc = W7
	kd = W8
	ke = W9
	kf = W9
	kg = d
	goto aA
dm:
	WY = WO
	WZ = WP
	W0 = WQ
	W1 = WR
	W2 = WS
	W3 = WT
	W4 = WU
	W5 = WV
	W6 = WW
	W7 = WX
	W8 = 0
	goto dl
dn:
	WO = WF
	WP = WG
	WQ = WH
	WR = WI
	WS = WJ
	WT = 0
	WU = WK
	WV = WL
	WW = WM
	WX = WN
	goto dm
do:
	WF = 0
	WG = Wx
	WH = Wy
	WI = Wz
	WJ = WA
	WK = WB
	WL = WC
	WM = WD
	WN = WE
	goto dn
dp:
	Ww = 0
	Wx = Ww
	Wy = Wq
	Wz = Wr
	WA = Ws
	WB = Wt
	WC = Wu
	WD = Ww
	WE = Wv
	goto do
dq:
	uz = 0
	Wq = uz
	Wr = Wn
	Ws = uz
	Wt = Wo
	Wu = uz
	Wv = Wp
	goto dp
T:
	Wm = 0
	aas = Wm
	aat = nb
	aau = Wm
	aav = nc
	aaw = e
	goto bN
aS:
	nb = uy
	nc = 0
	goto T
dr:
	Wl = 0
	y = b
	o = Wc
	p = Wd
	q = We
	A = Wf
	r = Wg
	B = Wl
	s = Wh
	t = Wi
	u = Wj
	C = e
	D = Wk
	E = Wl
	F = d
	goto c
ds:
	d8 = 0
	Wc = d8
	Wd = d8
	We = d8
	Wf = Wa
	Wg = d8
	Wh = d8
	Wi = d8
	Wj = d8
	Wk = Wb
	goto dr
dt:
	WY = mX
	WZ = V4
	W0 = V5
	W1 = 675
	W2 = V6
	W3 = 0
	W4 = V7
	W5 = V8
	W6 = V9
	W7 = l0
	W8 = e
	goto dl
aT:
	gA = 0
	V4 = gA
	V5 = gA
	V6 = gA
	V7 = gA
	V8 = gA
	V9 = gA
	goto dt
r:
	V3 = 0
	nV = b
	nW = cs
	nX = ct
	nY = cu
	nZ = V3
	n0 = V3
	n1 = d
	goto bw
o:
	VZ = 0
	V0 = m.G5
	V1 = *(*int32)(unsafe.Add(a, uint32(V0)))
	if 1073741823 < V1 {
		cs = V0
		ct = VZ
		cu = e
		goto r
	}
	V2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(V2))) = V1 + 1
	cs = V2
	ct = VZ
	cu = e
	goto r
U:
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
	goto o
lI:
	VX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < VX {
		goto o
	}
	VY = VX + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = VY
	if VY != 0 {
		goto o
	}
	na = cr
	goto U
du:
	jE = 0
	nI = VW
	nJ = jE
	nK = VV
	nL = jE
	nM = jE
	nN = jE
	nO = jE
	nP = e
	goto Q
dv:
	VJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < VJ {
		goto dw
	}
	VK = VJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = VK
	if VK != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
dw:
	avp = m.G1
	avq = *(*int32)(unsafe.Add(a, uint32(avp)+uint32(_consts[53])))
	jD = Fn10958(m, b+44, avq)
	a = m.M
	if jD == 0 {
		goto aT
	}
	ut = *(*int32)(unsafe.Add(a, uint32(b)+44))
	VL = *(*int32)(unsafe.Add(a, uint32(ut)))
	if 1073741823 < VL {
		goto dx
	}
	VM = VL + -1
	*(*int32)(unsafe.Add(a, uint32(ut))) = VM
	if VM != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, ut)
	a = m.M
dx:
	VN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = VN
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jD
	avr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = avr
	avs = m.G1
	avt = *(*int32)(unsafe.Add(a, uint32(avs)+uint32(_consts[54])))
	uu = m.Env.PyObject_VectorcallMethod(m, avt, b, int32(-2147483645), VN)
	a = m.M
	Fn10740(m, l0)
	a = m.M
	uv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	VO = *(*int32)(unsafe.Add(a, uint32(uv)))
	if 1073741823 < VO {
		goto dy
	}
	VP = VO + -1
	*(*int32)(unsafe.Add(a, uint32(uv))) = VP
	if VP != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, uv)
	a = m.M
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	VQ = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < VQ {
		goto dz
	}
	VR = VQ + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = VR
	if VR != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
dz:
	uw = 0
	ux = 675
	if uu == uw {
		Wa = ux
		Wb = uw
		goto ds
	}
	cr = m.Env.PyList_New(m, int32(1))
	a = m.M
	if cr != 0 {
		goto lJ
	}
	gz = 0
	Wc = uu
	Wd = gz
	We = gz
	Wf = ux
	Wg = gz
	Wh = gz
	Wi = gz
	Wj = gz
	Wk = uw
	goto dr
dA:
	jC = 0
	nI = az
	nJ = jC
	nK = VI
	nL = jC
	nM = jC
	nN = jC
	nO = jC
	nP = e
	goto Q
M:
	Fn10740(m, jA)
	a = m.M
	VH = 0
	ZL = jo
	ZM = jp
	ZN = jq
	ZO = jr
	ZP = js
	ZQ = jt
	ZR = ju
	ZS = jv
	ZT = jw
	ZU = jx
	ZV = jy
	ZW = jz
	ZX = VH
	ZY = VH
	ZZ = jB
	goto dc
dB:
	if TE != 0 {
		goto lK
	}
	TF = 670
	att = m.G1
	atu = *(*int32)(unsafe.Add(a, uint32(att)+uint32(_consts[28])))
	dW = Fn10757(m, atu)
	a = m.M
	if dW == 0 {
		aai = kZ
		aaj = TF
		aak = e
		goto bP
	}
	atv = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(atv)+uint32(_consts[25])))
	atw = *(*int32)(unsafe.Add(a, uint32(c)))
	TH = *(*int32)(unsafe.Add(a, uint32(atw)+76))
	if TH == 0 {
		goto lL
	}
	atx = m.T0[TH].(func(*base.Module, int32, int32, int32) int32)(m, l0, TG, dW)
	a = m.M
	TI = atx
lM:
	if 0 <= TI {
		goto lN
	}
	dX = 0
	bP = b
	bQ = dW
	bR = dX
	bS = dX
	bT = TF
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
	cF = Ty
	cG = Tz
	cH = TA
	cI = TB
	cJ = TC
	cK = TD
	cL = tZ
	cM = d
	goto q
V:
	tY = 0
	Ty = tY
	Tz = mU
	TA = tY
	TB = f
	TC = mV
	TD = tY
	goto dC
dD:
	Tx = 0
	cD = Tx
	cE = Tx
	cF = Tq
	cG = Tr
	cH = Ts
	cI = Tt
	cJ = Tu
	cK = Tv
	cL = Tw
	cM = d
	goto q
dE:
	tX = 0
	Tq = Tm
	Tr = Tn
	Ts = To
	Tt = Tp
	Tu = tX
	Tv = tX
	Tw = tX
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
	Tl = 0
	U = Tl
	V = Tl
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
	i3 = Tb
	i4 = Tc
	i5 = Td
	i6 = Te
	i7 = Tf
	i8 = Tg
	i9 = Th
	ja = 0
	jb = Ti
	jc = Tj
	jd = Tk
	goto N
aU:
	mT = 0
	Tb = tR
	Tc = mT
	Td = tS
	Te = mT
	Tf = tT
	Tg = mT
	Th = tU
	Ti = tV
	Tj = tW
	Tk = mT
	goto dF
dG:
	tQ = 0
	U = S1
	V = S2
	W = S3
	X = tQ
	Y = S4
	Z = tQ
	aa = S5
	ab = tQ
	ac = S6
	ad = S7
	ae = S8
	af = S9
	ag = Ta
	goto e
dH:
	mS = 0
	U = SS
	V = mS
	W = ST
	X = mS
	Y = SU
	Z = mS
	aa = SV
	ab = mS
	ac = SW
	ad = SX
	ae = SY
	af = SZ
	ag = S0
	goto e
dI:
	gv = 0
	WO = gv
	WP = gv
	WQ = gv
	WR = SP
	WS = gv
	WT = f
	WU = SQ
	WV = gv
	WW = gv
	WX = SR
	goto dm
B:
	SO = 0
	Tm = SO
	Tn = gt
	To = SO
	Tp = gu
	goto dE
b:
	Ss = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Ss {
		goto lO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Ss + 1
lO:
	as9 = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(as9)+uint32(_consts[25])))
	ata = *(*int32)(unsafe.Add(a, uint32(c)))
	Su = *(*int32)(unsafe.Add(a, uint32(ata)+72))
	if Su == 0 {
		goto lP
	}
	atb = m.T0[Su].(func(*base.Module, int32, int32) int32)(m, l0, St)
	a = m.M
	dV = atb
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
	m.Env.X_Py_Dealloc(m, Sr)
	a = m.M
	k = Sq
	goto b
W:
	RU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = RU
	asP = m.G1
	asQ = *(*int32)(unsafe.Add(a, uint32(asP)+uint32(_consts[49])))
	bJ = Fn10757(m, asQ)
	a = m.M
	if bJ != 0 {
		goto lS
	}
	mU = 692
	mV = RU
	goto V
lT:
	asa = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(asa)+uint32(_consts[55])))
	QS = *(*int32)(unsafe.Add(a, uint32(ty)))
	if QS <= 1073741823 {
		goto lU
	}
	iU = ty
lV:
	QT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < QT {
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = QT + 1
lW:
	asd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ase = m.G27
	if asd == ase {
		goto lX
	}
	dM = f
	iX = 0
	mE = b + 4
	mF = -2147483648
aV:
	QY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = QY
	*(*int32)(unsafe.Add(a, uint32(b))) = iX
	asf = Fn10758(m, dM, mE, mF, QY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = asf
	Fn10740(m, iX)
	a = m.M
	QZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < QZ {
		goto dK
	}
	Q0 = QZ + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = Q0
	if Q0 != 0 {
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
	Q1 = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	asg = m.G28
	if Q1 == asg {
		goto lY
	}
	ash = m.G29
	if Q1 != ash {
		goto lZ
	}
lY:
	Q2 = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < Q2 {
		Q3 = 0
		goto l0
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = Q2 + 1
	Q3 = 0
l0:
	ai = gl
	Q5 = 0
	tA = Q3
l1:
	tB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Q6 = *(*int32)(unsafe.Add(a, uint32(tB)))
	if 1073741823 < Q6 {
		goto dL
	}
	Q7 = Q6 + -1
	*(*int32)(unsafe.Add(a, uint32(tB))) = Q7
	if Q7 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, tB)
	a = m.M
dL:
	Q8 = 0
	dN = Q8
	dO = iU
	dP = Q8
	dQ = Q5
	gm = dN
	i = dO
	gn = dP
	bI = dQ
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if tA != 0 {
		goto l2
	}
	asj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ask = m.G28
	Q9 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if asj != ask {
		goto l3
	}
	if Q9 <= bI {
		goto X
	}
	asl = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	tC = *(*int32)(unsafe.Add(a, uint32(asl+bI<<2)))
	Ra = *(*int32)(unsafe.Add(a, uint32(tC)))
	if Ra < 1073741824 {
		Rc = Ra
		tE = tC
		goto dM
	}
	mJ = tC
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mJ
	mL = bI + 1
	a8 = mJ
l4:
	Fn10740(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Rq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Rq {
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Rq + 1
l5:
	Fn10740(m, gn)
	a = m.M
	asr = m.G1
	ass = *(*int32)(unsafe.Add(a, uint32(asr)+uint32(_consts[56])))
	Rr = Fn10957(m, i, ass)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Rr
	Rs = 0
	if Rr != 0 {
		goto l6
	}
	mM = 0
	U = Rs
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
	Tb = QO
	Tc = gk
	Td = QP
	Te = gk
	Tf = QQ
	Tg = gk
	Th = gk
	Ti = QR
	Tj = gk
	Tk = gk
	goto dF
dP:
	if QK == 0 {
		goto W
	}
	ar6 = m.G1
	QL = *(*int32)(unsafe.Add(a, uint32(ar6)+uint32(_consts[57])))
	ar7 = *(*int32)(unsafe.Add(a, uint32(c)))
	QM = *(*int32)(unsafe.Add(a, uint32(ar7)+72))
	if QM == 0 {
		goto l7
	}
	ar8 = m.T0[QM].(func(*base.Module, int32, int32) int32)(m, l0, QL)
	a = m.M
	H = ar8
l8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	if H != 0 {
		goto l9
	}
	Tm = 0
	Tn = 688
	To = aw
	Tp = f
	goto dE
O:
	tx = 0
	Ty = tx
	Tz = iR
	TA = tx
	TB = iS
	TC = tx
	TD = iT
	goto dC
dQ:
	if O2 == 0 {
		goto Y
	}
	aq0 = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(aq0)+uint32(_consts[57])))
	aq1 = *(*int32)(unsafe.Add(a, uint32(c)))
	O4 = *(*int32)(unsafe.Add(a, uint32(aq1)+72))
	if O4 == 0 {
		goto ma
	}
	aq2 = m.T0[O4].(func(*base.Module, int32, int32) int32)(m, l0, O3)
	a = m.M
	G = aq2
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
	O1 = 0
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
	C = O1
	D = f9
	E = O1
	F = d
	goto c
dT:
	if No == 0 {
		goto Z
	}
	apW = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(apW)+uint32(_consts[57])))
	apX = *(*int32)(unsafe.Add(a, uint32(c)))
	Nq = *(*int32)(unsafe.Add(a, uint32(apX)+72))
	if Nq == 0 {
		goto md
	}
	apY = m.T0[Nq].(func(*base.Module, int32, int32) int32)(m, l0, Np)
	a = m.M
	R = apY
me:
	if R == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	Nr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Nr {
		goto mf
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Nr + 1
mf:
	bC = 709
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		QO = ah
		QP = bC
		QQ = g
		QR = R
		goto dO
	}
	ap0 = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(ap0)+uint32(_consts[55])))
	Ns = *(*int32)(unsafe.Add(a, uint32(sz)))
	if Ns <= 1073741823 {
		goto mg
	}
	l5 = sz
mh:
	Nt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Nt {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Nt + 1
mi:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	ap3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap4 = m.G27
	if ap3 == ap4 {
		goto mj
	}
	iF = 0
	l6 = b + 4
	l7 = -2147483648
aX:
	Ny = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Ny
	*(*int32)(unsafe.Add(a, uint32(b))) = iF
	ap5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a5 = Fn10758(m, ap5, l6, l7, Ny)
	a = m.M
	Fn10740(m, iF)
	a = m.M
	sD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Nz = *(*int32)(unsafe.Add(a, uint32(sD)))
	if 1073741823 < Nz {
		goto dU
	}
	NA = Nz + -1
	*(*int32)(unsafe.Add(a, uint32(sD))) = NA
	if NA != 0 {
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
	NB = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ap6 = m.G28
	if NB == ap6 {
		goto mk
	}
	ap7 = m.G29
	if NB != ap7 {
		goto ml
	}
mk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	NC = 0
	ND = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ND {
		mb = NC
		iG = NC
		goto aY
	}
	NE = ND + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = NE
	NF = 0
	sF = NE
	l9 = NF
	ma = NF
mm:
	if 1073741823 < sF {
		mb = l9
		iG = ma
		goto aY
	}
	NH = sF + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = NH
	if NH != 0 {
		mb = l9
		iG = ma
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	mb = l9
	iG = ma
aY:
	NI = 0
	dv = mb
	dw = l5
	dx = NI
	dy = NI
	bD = dv
	h = dw
	fR = dx
	fS = dy
aZ:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if iG != 0 {
		goto mn
	}
	aqa = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	aqb = m.G28
	NJ = *(*int32)(unsafe.Add(a, uint32(iH)+8))
	if aqa != aqb {
		goto mo
	}
	if NJ <= bD {
		goto aa
	}
	aqc = *(*int32)(unsafe.Add(a, uint32(iH)+12))
	sG = *(*int32)(unsafe.Add(a, uint32(aqc+bD<<2)))
	NK = *(*int32)(unsafe.Add(a, uint32(sG)))
	if NK < 1073741824 {
		NM = NK
		sI = sG
		goto dV
	}
	sJ = sG
dW:
	me = bD + 1
	a6 = sJ
mp:
	Fn10740(m, fS)
	a = m.M
	N0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N0 {
		goto mq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N0 + 1
mq:
	Fn10740(m, fR)
	a = m.M
	sL = 0
	aqk = m.G1
	aql = *(*int32)(unsafe.Add(a, uint32(aqk)+uint32(_consts[56])))
	bE = Fn10957(m, h, aql)
	a = m.M
	if bE != 0 {
		goto mr
	}
	sM = 0
	N4 = sM
	N5 = sM
	N6 = sM
	N7 = h
ms:
	N8 = 0
	U = sL
	V = N8
	W = ah
	X = N4
	Y = bC
	Z = N5
	aa = g
	ab = N6
	ac = N7
	ad = N8
	ae = R
	af = h
	ag = a6
	goto e
D:
	Nn = 0
	f0 = Nn
	f1 = fJ
	f2 = fK
	f3 = fL
	f4 = fM
	f5 = Nn
	f6 = fN
	f7 = fO
	f8 = fP
	f9 = fQ
	goto C
ab:
	Nm = 0
	fJ = Nm
	fK = lY
	fL = lZ
	fM = l1
	fN = l2
	fO = l3
	fP = Nm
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
	Nl = 0
	jO = bz
	jP = bA
	jQ = Nl
	jR = Nl
	jS = bB
	goto J
a0:
	Nk = 0
	bz = Nk
	bA = sy
	bB = Nk
	goto p
E:
	sx = 0
	Wq = sx
	Wr = fG
	Ws = sx
	Wt = sx
	Wu = fH
	Wv = fI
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
	aaH = GW
	aaI = sw
	aaJ = l0
	aaK = sw
	aaL = sw
	aaM = sv
	aaN = d
	goto bL
dX:
	Nj = 0
	WF = 0
	WG = Nj
	WH = Nf
	WI = 726
	WJ = Ng
	WK = Nh
	WL = Ni
	WM = Nj
	WN = l0
	goto dn
dY:
	iD = 0
	Wx = Io
	Wy = iD
	Wz = 730
	WA = iD
	WB = iD
	WC = iD
	WD = iD
	WE = dg
	goto do
ac:
	aj = lT
	ak = lU
	al = 0
	goto f
dZ:
	f0 = dq
	f1 = Na
	f2 = Nb
	f3 = ir
	f4 = Nc
	f5 = 0
	f6 = Nd
	f7 = l0
	f8 = Ne
	f9 = Kx
	goto C
d0:
	iC = 0
	Na = iC
	Nb = iC
	Nc = iC
	Nd = iC
	Ne = iC
	goto dZ
d1:
	MV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < MV {
		goto d2
	}
	MW = MV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = MW
	if MW != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
d2:
	apK = m.G1
	apL = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[58])))
	iA = Fn10958(m, b+40, apL)
	a = m.M
	if iA == 0 {
		goto d0
	}
	ss = *(*int32)(unsafe.Add(a, uint32(b)+40))
	MX = *(*int32)(unsafe.Add(a, uint32(ss)))
	if 1073741823 < MX {
		goto d3
	}
	MY = MX + -1
	*(*int32)(unsafe.Add(a, uint32(ss))) = MY
	if MY != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, ss)
	a = m.M
d3:
	MZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = MZ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iA
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	apM = m.G1
	apN = *(*int32)(unsafe.Add(a, uint32(apM)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	apO = m.Env.PyObject_VectorcallMethod(m, apN, b, int32(-2147483645), MZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = apO
	Fn10740(m, l0)
	a = m.M
	M0 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < M0 {
		goto d4
	}
	M1 = M0 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = M1
	if M1 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
d4:
	M2 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < M2 {
		goto d5
	}
	M3 = M2 + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = M3
	if M3 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
d5:
	st = 0
	apP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if apP == st {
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
	apQ = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	apR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(apQ))) = apR
	M4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = M4
	apS = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(apS)+uint32(_consts[59])))
	apT = *(*int32)(unsafe.Add(a, uint32(c)))
	M6 = *(*int32)(unsafe.Add(a, uint32(apT)+76))
	if M6 == M4 {
		goto mt
	}
	apU = m.T0[M6].(func(*base.Module, int32, int32, int32) int32)(m, l0, M5, ci)
	a = m.M
	M7 = apU
mu:
	if 0 <= M7 {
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
	MU = 0
	U = MK
	V = MU
	W = ML
	X = MM
	Y = KY
	Z = MN
	aa = MU
	ab = MO
	ac = MP
	ad = MQ
	ae = MR
	af = MS
	ag = MT
	goto e
a2:
	MK = sj
	ML = sk
	MM = sl
	MN = sm
	MO = sn
	MP = so
	MQ = sp
	MR = 0
	MS = sq
	MT = sr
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
	sb = MH
	sc = MC
	sd = MD
	se = ME
	sf = MF
	sg = MG
	sh = MI
	si = MJ
	goto a3
a4:
	fF = 0
	MC = fF
	MD = fF
	ME = fF
	MF = fF
	MG = fF
	MH = lA
	MI = sa
	MJ = fF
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
	MK = 0
	ML = fB
	MM = My
	MN = Mz
	MO = MA
	MP = MB
	MQ = ix
	MR = l0
	MS = v
	MT = ch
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
	Mx = m.G5
	*(*int32)(unsafe.Add(a, uint32(Mx))) = Mw + 1
	r9 = Mx
	goto a5
lv:
	ahK = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(ahK)+uint32(_consts[60])))
	ahL = *(*int32)(unsafe.Add(a, uint32(c)))
	CE = *(*int32)(unsafe.Add(a, uint32(ahL)+72))
	if CE == 0 {
		goto mw
	}
	ahM = m.T0[CE].(func(*base.Module, int32, int32) int32)(m, l0, CD)
	a = m.M
	c0 = ahM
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
	ahO = m.G5
	if c0 == ahO {
		goto ec
	}
	ahP = m.G1
	ahQ = *(*int32)(unsafe.Add(a, uint32(ahP)+uint32(_consts[61])))
	cb = Fn10757(m, ahQ)
	a = m.M
	if cb == 0 {
		aaa = kQ
		aab = kR
		goto bR
	}
	ahR = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ahS = m.G27
	if ahR == ahS {
		goto my
	}
	hP = cb
	CL = b + 4
	pB = 0
	CM = -2147483647
mz:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = pB
	ahT = Fn10758(m, hP, CL, CM, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ahT
	Fn10740(m, pB)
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
		Z8 = kQ
		goto bS
	}
	ahU = m.G22
	if c1 == ahU {
		goto ee
	}
	ahV = m.G21
	if c1 == ahV {
		goto ee
	}
	ahW = m.G5
	if c1 != ahW {
		goto mA
	}
ee:
	ahX = m.G22
	kS = c1
	CQ = base.B2i32(c1 != ahX)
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
	ahZ = m.G1
	ah0 = *(*int32)(unsafe.Add(a, uint32(ahZ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah0
	ah1 = m.G10
	ah2 = *(*int32)(unsafe.Add(a, uint32(ah1)))
	pE = Fn10758(m, ah2, b+4, -2147483647, pD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pE
	kT = 631
	if pE == pD {
		vQ = kT
		vR = pC
		goto aE
	}
	e1 = 0
	Fn10806(m, pE, e1, e1, e1)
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
	ahz = m.Env.PyObject_GetAttr(m, l0, Cb)
	a = m.M
	eZ = ahz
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
	ahD = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(ahD)+uint32(_consts[25])))
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ahE = *(*int32)(unsafe.Add(a, uint32(c)))
	Cs = *(*int32)(unsafe.Add(a, uint32(ahE)+76))
	if Cs == 0 {
		goto mG
	}
	ahF = m.T0[Cs].(func(*base.Module, int32, int32, int32) int32)(m, l0, Cq, Cr)
	a = m.M
	Ct = ahF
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
	ahH = m.G1
	ahI = *(*int32)(unsafe.Add(a, uint32(ahH)+uint32(_consts[48])))
	ahJ = m.Env.PyObject_VectorcallMethod(m, ahI, b, int32(-2147483647), Cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ahJ
	Fn10740(m, l0)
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
	ahG = m.Env.PyObject_SetAttr(m, l0, Cq, Cr)
	a = m.M
	Ct = ahG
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
		Mw = CC
		goto ea
	}
	r9 = CB
	goto a5
mw:
	ahN = m.Env.PyObject_GetAttr(m, l0, CD)
	a = m.M
	c0 = ahN
	goto mx
ec:
	ah3 = m.G5
	if d == ah3 {
		goto ek
	}
	ah4 = m.G1
	ah5 = *(*int32)(unsafe.Add(a, uint32(ah4)+uint32(_consts[63])))
	e2 = Fn10757(m, ah5)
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
	ahY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kS = ahY
	CQ = base.B2i32(CP == 0)
	goto mB
mN:
	lw = 745
	a2 = 0
	anZ = m.G1
	an0 = *(*int32)(unsafe.Add(a, uint32(anZ)+uint32(_consts[64])))
	an1 = m.Env.PyObject_HasAttrWithError(m, d, an0)
	a = m.M
	switch an1 + 1 {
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
	aof = m.G1
	aog = *(*int32)(unsafe.Add(a, uint32(aof)+uint32(_consts[65])))
	lz = Fn10757(m, aog)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lz
	KR = 748
	if lz == 0 {
		lT = dp
		lU = KR
		goto ac
	}
	aoh = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(aoh)+uint32(_consts[66])))
	aoi = *(*int32)(unsafe.Add(a, uint32(c)))
	KT = *(*int32)(unsafe.Add(a, uint32(aoi)+76))
	if KT == 0 {
		goto mQ
	}
	aoj = m.T0[KT].(func(*base.Module, int32, int32, int32) int32)(m, l0, KS, lz)
	a = m.M
	KU = aoj
mR:
	if KU < 0 {
		gJ = KR
		goto y
	}
	rF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	KV = *(*int32)(unsafe.Add(a, uint32(rF)))
	if 1073741823 < KV {
		goto em
	}
	KW = KV + -1
	*(*int32)(unsafe.Add(a, uint32(rF))) = KW
	if KW != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, rF)
	a = m.M
em:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = is
	KX = m.Env.PyList_New(m, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = KX
	KY = 749
	if KX != 0 {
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
	KG = m.G5
	*(*int32)(unsafe.Add(a, uint32(KG))) = KF + 1
	cs = KG
	ct = KD
	cu = 0
	goto r
a6:
	cs = rC
	ct = rD
	cu = 0
	goto r
mU:
	ain = m.G1
	aio = *(*int32)(unsafe.Add(a, uint32(ain)+uint32(_consts[67])))
	e3 = Fn10757(m, aio)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e3
	if e3 != 0 {
		goto mV
	}
	Df = 0
	aae = Df
	aaf = 640
	aag = Df
	aah = CX
	goto bQ
ek:
	ah6 = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(ah6)+uint32(_consts[25])))
	ah7 = *(*int32)(unsafe.Add(a, uint32(c)))
	CZ = *(*int32)(unsafe.Add(a, uint32(ah7)+72))
	if CZ == 0 {
		goto mW
	}
	ah8 = m.T0[CZ].(func(*base.Module, int32, int32) int32)(m, l0, CY)
	a = m.M
	c2 = ah8
mX:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c2
	pG = 637
	if c2 == 0 {
		vL = pG
		vM = kR
		goto aG
	}
	aia = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	aib = *(*int32)(unsafe.Add(a, uint32(aia)+84))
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
	if -1 < aib {
		goto a7
	}
	aic = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(aic)+uint32(_consts[25])))
	aid = *(*int32)(unsafe.Add(a, uint32(c)))
	C3 = *(*int32)(unsafe.Add(a, uint32(aid)+72))
	if C3 == 0 {
		goto mY
	}
	aie = m.T0[C3].(func(*base.Module, int32, int32) int32)(m, l0, C2)
	a = m.M
	kU = aie
mZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kU
	if kU == 0 {
		aI = pG
		goto i
	}
	aig = m.G5
	C4 = m.Env.PyObject_IsInstance(m, aig, kU)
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
	aih = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(aih)+uint32(_consts[68])))
	aii = *(*int32)(unsafe.Add(a, uint32(c)))
	C9 = *(*int32)(unsafe.Add(a, uint32(aii)+76))
	if C9 == 0 {
		goto m0
	}
	aij = m.G22
	aik = m.T0[C9].(func(*base.Module, int32, int32, int32) int32)(m, l0, C8, aij)
	a = m.M
	Da = aik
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
	ah9 = m.Env.PyObject_GetAttr(m, l0, CY)
	a = m.M
	c2 = ah9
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
	aif = m.Env.PyObject_GetAttr(m, l0, C2)
	a = m.M
	kU = aif
	goto mZ
m0:
	ail = m.G22
	aim = m.Env.PyObject_SetAttr(m, l0, C8, ail)
	a = m.M
	Da = aim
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
	aip = m.G1
	aiq = *(*int32)(unsafe.Add(a, uint32(aip)+uint32(_consts[61])))
	cc = Fn10757(m, aiq)
	a = m.M
	if cc == 0 {
		vQ = pJ
		vR = Di
		goto aE
	}
	air = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	ais = m.G27
	if air == ais {
		goto m3
	}
	hQ = cc
	Dr = b + 4
	pM = 0
	Ds = -2147483647
m4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = pM
	ait = Fn10758(m, hQ, Dr, Ds, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ait
	Fn10740(m, pM)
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
		Z8 = pJ
		goto bS
	}
	aiu = m.G22
	if c3 == aiu {
		goto es
	}
	aiv = m.G21
	if c3 == aiv {
		goto es
	}
	aiw = m.G5
	if c3 != aiw {
		goto m5
	}
es:
	aix = m.G22
	kV = c3
	Dw = base.B2i32(c3 != aix)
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
	aiy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kV = aiy
	Dw = base.B2i32(Dv == 0)
	goto m6
m7:
	DQ = 666
	aiL = m.G1
	aiM = *(*int32)(unsafe.Add(a, uint32(aiL)+uint32(_consts[69])))
	e8 = Fn10757(m, aiM)
	a = m.M
	if e8 == 0 {
		aaa = DQ
		aab = aw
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
	aiz = m.G1
	aiA = *(*int32)(unsafe.Add(a, uint32(aiz)+uint32(_consts[49])))
	bo = Fn10757(m, aiA)
	a = m.M
	if bo == kW {
		vC = kW
		goto aI
	}
	aiB = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(aiB)+uint32(_consts[25])))
	aiC = *(*int32)(unsafe.Add(a, uint32(c)))
	DB = *(*int32)(unsafe.Add(a, uint32(aiC)+72))
	if DB == 0 {
		goto nc
	}
	aiD = m.T0[DB].(func(*base.Module, int32, int32) int32)(m, l0, DA)
	a = m.M
	e4 = aiD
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
	aiE = m.Env.PyObject_GetAttr(m, l0, DA)
	a = m.M
	e4 = aiE
	goto nd
ne:
	aiF = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aiG = m.G27
	if aiF == aiG {
		goto nf
	}
	hR = bo
	pP = 0
	DG = b + 4
	DH = -2147483647
ng:
	*(*int32)(unsafe.Add(a, uint32(b))) = pP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e4
	aiH = Fn10758(m, hR, DG, DH, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aiH
	Fn10740(m, pP)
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
	aiI = m.G28
	if DM == aiI {
		goto nh
	}
	aiJ = m.G29
	if DM != aiJ {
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
	Xa = 0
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
	aiK = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	DP = *(*int32)(unsafe.Add(a, uint32(aiK)+112))
	if DP != 0 {
		aA = kY
		Xa = -1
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
	aiN = m.G1
	aiO = *(*int32)(unsafe.Add(a, uint32(aiN)+uint32(_consts[49])))
	bp = Fn10757(m, aiO)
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
	ai0 = m.G1
	ai1 = *(*int32)(unsafe.Add(a, uint32(ai0)+uint32(_consts[70])))
	e9 = Fn10757(m, ai1)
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
	aiP = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(aiP)+uint32(_consts[25])))
	aiQ = *(*int32)(unsafe.Add(a, uint32(c)))
	DV = *(*int32)(unsafe.Add(a, uint32(aiQ)+72))
	if DV == 0 {
		goto np
	}
	aiR = m.T0[DV].(func(*base.Module, int32, int32) int32)(m, l0, DU)
	a = m.M
	pQ = aiR
nq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pQ
	if pQ != 0 {
		goto nr
	}
	Wn = 668
	Wo = 0
	Wp = bp
	goto dq
np:
	aiS = m.Env.PyObject_GetAttr(m, l0, DU)
	a = m.M
	pQ = aiS
	goto nq
nr:
	aiT = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	aiU = m.G27
	if aiT == aiU {
		goto ns
	}
	pT = 0
	D0 = -2147483647
	D1 = b + 4
	hT = bp
nt:
	*(*int32)(unsafe.Add(a, uint32(b))) = pT
	aiV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aiV
	e = Fn10758(m, hT, D1, D0, 0)
	a = m.M
	Fn10740(m, pT)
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
	aiW = m.G22
	if e == aiW {
		goto eC
	}
	aiX = m.G21
	if e == aiX {
		goto eC
	}
	aiY = m.G5
	if e != aiY {
		goto nx
	}
eC:
	aiZ = m.G22
	TE = base.B2i32(e == aiZ)
	goto dB
nx:
	D6 = 0
	D7 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if D6 <= D7 {
		TE = D7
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
	ai2 = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(ai2)+uint32(_consts[25])))
	ai3 = *(*int32)(unsafe.Add(a, uint32(c)))
	Ed = *(*int32)(unsafe.Add(a, uint32(ai3)+72))
	if Ed == 0 {
		goto nz
	}
	ai4 = m.T0[Ed].(func(*base.Module, int32, int32) int32)(m, l0, Ec)
	a = m.M
	c4 = ai4
nA:
	Ee = 686
	if c4 == 0 {
		vL = Ee
		vM = aw
		goto aG
	}
	ai6 = m.G1
	ai7 = *(*int32)(unsafe.Add(a, uint32(ai6)+uint32(_consts[64])))
	ai8 = m.G5
	f = Fn10955(m, c4, ai7, ai8)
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
	ajd = m.G1
	aje = *(*int32)(unsafe.Add(a, uint32(ajd)+uint32(_consts[71])))
	fa = Fn10757(m, aje)
	a = m.M
	if fa != 0 {
		goto nC
	}
	aj = 0
	ak = 694
	al = aw
	goto f
nz:
	ai5 = m.Env.PyObject_GetAttr(m, l0, Ec)
	a = m.M
	c4 = ai5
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
	ai9 = m.G22
	if f == ai9 {
		goto eF
	}
	aja = m.G21
	if f == aja {
		goto eF
	}
	ajb = m.G5
	if f != ajb {
		goto nD
	}
eF:
	ajc = m.G22
	QK = base.B2i32(f == ajc)
	goto dP
nD:
	Eh = 0
	Ei = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if Eh <= Ei {
		QK = Ei
		goto dP
	}
	mU = 687
	mV = Eh
	goto V
nC:
	Ej = m.Env.PyObject_IsSubclass(m, d, fa)
	a = m.M
	if Ej == -1 {
		Wn = 694
		Wo = 0
		Wp = fa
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
	ajf = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(ajf)+uint32(_consts[25])))
	ajg = *(*int32)(unsafe.Add(a, uint32(c)))
	En = *(*int32)(unsafe.Add(a, uint32(ajg)+72))
	if En == 0 {
		goto nF
	}
	ajh = m.T0[En].(func(*base.Module, int32, int32) int32)(m, l0, Em)
	a = m.M
	c5 = ajh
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
	ajq = m.G1
	ajr = *(*int32)(unsafe.Add(a, uint32(ajq)+uint32(_consts[72])))
	pV = Fn10757(m, ajr)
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
	ajs = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(ajs)+uint32(_consts[25])))
	ajt = *(*int32)(unsafe.Add(a, uint32(c)))
	Ey = *(*int32)(unsafe.Add(a, uint32(ajt)+72))
	if Ey == 0 {
		goto nJ
	}
	aju = m.T0[Ey].(func(*base.Module, int32, int32) int32)(m, l0, Ex)
	a = m.M
	k2 = aju
nK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k2
	pY = 0
	Ez = 706
	if k2 == pY {
		ef = Ez
		eg = pY
		goto u
	}
	ajw = m.G1
	ajx = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[64])))
	ajy = m.G5
	g = Fn10955(m, k2, ajx, ajy)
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
	ajz = m.G22
	if g == ajz {
		goto eJ
	}
	ajA = m.G21
	if g == ajA {
		goto eJ
	}
	ajB = m.G5
	if g != ajB {
		goto nL
	}
eJ:
	ajC = m.G22
	No = base.B2i32(g == ajC)
	goto dT
nF:
	aji = m.Env.PyObject_GetAttr(m, l0, Em)
	a = m.M
	c5 = aji
	goto nG
nH:
	ajj = m.G1
	ajk = *(*int32)(unsafe.Add(a, uint32(ajj)+uint32(_consts[64])))
	ajl = m.G5
	l = Fn10955(m, c5, ajk, ajl)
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
	ajm = m.G22
	if l == ajm {
		goto eL
	}
	ajn = m.G21
	if l == ajn {
		goto eL
	}
	ajo = m.G5
	if l != ajo {
		goto nM
	}
eL:
	ajp = m.G22
	O2 = base.B2i32(l == ajp)
	goto dQ
nM:
	Er = 0
	Es = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if Er <= Es {
		O2 = Es
		goto dQ
	}
	iR = 697
	iS = l
	iT = Er
	goto O
nI:
	EE = 714
	ajD = m.G1
	ajE = *(*int32)(unsafe.Add(a, uint32(ajD)+uint32(_consts[73])))
	fb = Fn10757(m, ajE)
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
	ajv = m.Env.PyObject_GetAttr(m, l0, Ex)
	a = m.M
	k2 = ajv
	goto nK
nL:
	EC = 0
	ED = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if EC <= ED {
		No = ED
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
	ajF = m.G1
	ajG = *(*int32)(unsafe.Add(a, uint32(ajF)+uint32(_consts[49])))
	EI = Fn10757(m, ajG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = EI
	hV = 715
	if EI == 0 {
		w = hV
		x = cd
		goto a
	}
	ajH = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[25])))
	ajI = *(*int32)(unsafe.Add(a, uint32(c)))
	EK = *(*int32)(unsafe.Add(a, uint32(ajI)+72))
	if EK == 0 {
		goto nP
	}
	ajJ = m.T0[EK].(func(*base.Module, int32, int32) int32)(m, l0, EJ)
	a = m.M
	fc = ajJ
nQ:
	if fc == 0 {
		w = hV
		x = cd
		goto a
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ajL = *(*int32)(unsafe.Add(a, uint32(p0)+4))
	ajM = m.G27
	if ajL == ajM {
		goto nR
	}
	hX = 0
	k3 = b + 4
	k4 = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b))) = hX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fc
	ajN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fd = Fn10758(m, ajN, k3, k4, 0)
	a = m.M
	Fn10740(m, hX)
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
	ET = Fn10899(m, fd, p6, p6)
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
	ajY = m.G1
	ajZ = *(*int32)(unsafe.Add(a, uint32(ajY)+uint32(_consts[74])))
	qa = Fn10757(m, ajZ)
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
	aj0 = m.G1
	aj1 = *(*int32)(unsafe.Add(a, uint32(aj0)+uint32(_consts[49])))
	bq = Fn10757(m, aj1)
	a = m.M
	if bq != 0 {
		goto nU
	}
	dt = 718
	du = ce
	goto v
nP:
	ajK = m.Env.PyObject_GetAttr(m, l0, EJ)
	a = m.M
	fc = ajK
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
	ajO = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(ajO)+uint32(_consts[25])))
	EX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ajP = *(*int32)(unsafe.Add(a, uint32(c)))
	EY = *(*int32)(unsafe.Add(a, uint32(ajP)+76))
	if EY == 0 {
		goto nX
	}
	ajQ = m.T0[EY].(func(*base.Module, int32, int32, int32) int32)(m, l0, EW, EX)
	a = m.M
	EZ = ajQ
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
	ajS = m.G1
	ajT = *(*int32)(unsafe.Add(a, uint32(ajS)+uint32(_consts[75])))
	k5 = Fn10757(m, ajT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k5
	E2 = 716
	if k5 == p8 {
		w = E2
		x = p8
		goto a
	}
	ajU = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(ajU)+uint32(_consts[66])))
	ajV = *(*int32)(unsafe.Add(a, uint32(c)))
	E4 = *(*int32)(unsafe.Add(a, uint32(ajV)+76))
	if E4 == 0 {
		goto nZ
	}
	ajW = m.T0[E4].(func(*base.Module, int32, int32, int32) int32)(m, l0, E3, k5)
	a = m.M
	E5 = ajW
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
	ajR = m.Env.PyObject_SetAttr(m, l0, EW, EX)
	a = m.M
	EZ = ajR
	goto nY
nZ:
	ajX = m.Env.PyObject_SetAttr(m, l0, E3, k5)
	a = m.M
	E5 = ajX
	goto n0
nT:
	akj = m.G9
	if d == akj {
		goto eT
	}
	akk = m.G1
	akl = *(*int32)(unsafe.Add(a, uint32(akk)+uint32(_consts[76])))
	h0 = Fn10757(m, akl)
	a = m.M
	if h0 != 0 {
		goto n1
	}
	dt = 721
	du = ce
	goto v
nU:
	aj2 = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(aj2)+uint32(_consts[25])))
	aj3 = *(*int32)(unsafe.Add(a, uint32(c)))
	Fe = *(*int32)(unsafe.Add(a, uint32(aj3)+72))
	if Fe == 0 {
		goto n2
	}
	aj4 = m.T0[Fe].(func(*base.Module, int32, int32) int32)(m, l0, Fd)
	a = m.M
	fe = aj4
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
	aj5 = m.Env.PyObject_GetAttr(m, l0, Fd)
	a = m.M
	fe = aj5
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
	akd = m.G1
	ake = *(*int32)(unsafe.Add(a, uint32(akd)+uint32(_consts[77])))
	c7 = Fn10757(m, ake)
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
	aj6 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aj7 = m.G27
	if aj6 == aj7 {
		goto n8
	}
	Fj = b + 4
	qe = 0
	Fk = -2147483647
	hZ = bq
n9:
	*(*int32)(unsafe.Add(a, uint32(b))) = qe
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fe
	aj8 = Fn10758(m, hZ, Fj, Fk, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj8
	Fn10740(m, qe)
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
	c6 = Fn10899(m, Fq, qf, qf)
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
	aj9 = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(aj9)+uint32(_consts[25])))
	aka = *(*int32)(unsafe.Add(a, uint32(c)))
	Fv = *(*int32)(unsafe.Add(a, uint32(aka)+76))
	if Fv == Ft {
		goto oa
	}
	akb = m.T0[Fv].(func(*base.Module, int32, int32, int32) int32)(m, l0, Fu, c6)
	a = m.M
	Fw = akb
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
	akc = m.Env.PyObject_SetAttr(m, l0, Fu, c6)
	a = m.M
	Fw = akc
	goto ob
n7:
	akf = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(akf)+uint32(_consts[66])))
	akg = *(*int32)(unsafe.Add(a, uint32(c)))
	FE = *(*int32)(unsafe.Add(a, uint32(akg)+76))
	if FE == 0 {
		goto oe
	}
	akh = m.T0[FE].(func(*base.Module, int32, int32, int32) int32)(m, l0, FD, c7)
	a = m.M
	FF = akh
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
	aki = m.Env.PyObject_SetAttr(m, l0, FD, c7)
	a = m.M
	FF = aki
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
		Sq = qh
		Sr = c7
		goto dJ
	}
	k = qh
	goto b
oh:
	ak5 = m.G1
	ak6 = *(*int32)(unsafe.Add(a, uint32(ak5)+uint32(_consts[78])))
	qz = Fn10757(m, ak6)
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
	ak7 = m.G1
	ak8 = *(*int32)(unsafe.Add(a, uint32(ak7)+uint32(_consts[49])))
	GV = Fn10757(m, ak8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = GV
	GW = 726
	qB = 0
	if GV == qB {
		sv = qB
		goto a1
	}
	ak9 = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(ak9)+uint32(_consts[25])))
	ala = *(*int32)(unsafe.Add(a, uint32(c)))
	GY = *(*int32)(unsafe.Add(a, uint32(ala)+72))
	if GY == 0 {
		goto ok
	}
	alb = m.T0[GY].(func(*base.Module, int32, int32) int32)(m, l0, GX)
	a = m.M
	fi = alb
ol:
	if fi == 0 {
		sv = qB
		goto a1
	}
	qC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ald = *(*int32)(unsafe.Add(a, uint32(qC)+4))
	ale = m.G27
	if ald == ale {
		goto om
	}
	lb = b + 4
	h5 = 0
	lc = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fi
	alf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fj = Fn10758(m, alf, lb, lc, 0)
	a = m.M
	Fn10740(m, h5)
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
	Ha = G8 + -1
	*(*int32)(unsafe.Add(a, uint32(qG))) = Ha
	if Ha != 0 {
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
	Hb = Fn10899(m, fj, qI, qI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Hb
	if Hb != 0 {
		goto on
	}
	fk = 0
	aa6 = fk
	aa7 = fk
	aa8 = GW
	aa9 = fk
	aba = fj
	abb = fk
	abc = l0
	abd = fk
	abe = fk
	abf = qI
	abg = d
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
	akm = m.G1
	akn = *(*int32)(unsafe.Add(a, uint32(akm)+uint32(_consts[49])))
	br = Fn10757(m, akn)
	a = m.M
	if br == 0 {
		cj = cf
		ck = ce
		goto s
	}
	ako = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(ako)+uint32(_consts[25])))
	akp = *(*int32)(unsafe.Add(a, uint32(c)))
	FN = *(*int32)(unsafe.Add(a, uint32(akp)+72))
	if FN == 0 {
		goto op
	}
	akq = m.T0[FN].(func(*base.Module, int32, int32) int32)(m, l0, FM)
	a = m.M
	qi = akq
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
	akr = m.Env.PyObject_GetAttr(m, l0, FM)
	a = m.M
	qi = akr
	goto oq
or:
	aks = *(*int32)(unsafe.Add(a, uint32(br)+4))
	akt = m.G27
	if aks == akt {
		goto os
	}
	h1 = br
	FS = b + 4
	qm = 0
	FT = -2147483647
ot:
	*(*int32)(unsafe.Add(a, uint32(b))) = qm
	aku = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aku
	ff = Fn10758(m, h1, FS, FT, 0)
	a = m.M
	Fn10740(m, qm)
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
	cg = Fn10899(m, ff, qo, qo)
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
	akv = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(akv)+uint32(_consts[79])))
	akw = *(*int32)(unsafe.Add(a, uint32(c)))
	F2 = *(*int32)(unsafe.Add(a, uint32(akw)+72))
	if F2 == 0 {
		goto ox
	}
	akx = m.T0[F2].(func(*base.Module, int32, int32) int32)(m, l0, F1)
	a = m.M
	c9 = akx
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
	aky = m.Env.PyObject_GetAttr(m, l0, F1)
	a = m.M
	c9 = aky
	goto oy
oz:
	akz = m.G1
	akA = *(*int32)(unsafe.Add(a, uint32(akz)+uint32(_consts[80])))
	F4 = m.Env.PyNumber_Add(m, akA, c9)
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
	akB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b))) = akB
	akC = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = akC
	akD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = akD
	akE = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[81])))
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
	akF = m.G1
	akG = *(*int32)(unsafe.Add(a, uint32(akF)+uint32(_consts[54])))
	db = m.Env.PyObject_VectorcallMethod(m, akG, b, int32(-2147483645), da)
	a = m.M
	akH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10740(m, akH)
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
	akI = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(akI)+uint32(_consts[82])))
	akJ = *(*int32)(unsafe.Add(a, uint32(c)))
	Gg = *(*int32)(unsafe.Add(a, uint32(akJ)+76))
	if Gg == 0 {
		goto oB
	}
	akK = m.T0[Gg].(func(*base.Module, int32, int32, int32) int32)(m, l0, Gf, db)
	a = m.M
	Gh = akK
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
	akL = m.Env.PyObject_SetAttr(m, l0, Gf, db)
	a = m.M
	Gh = akL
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
	akM = m.G1
	akN = *(*int32)(unsafe.Add(a, uint32(akM)+uint32(_consts[49])))
	Gl = Fn10757(m, akN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Gl
	qq = 0
	qr = 723
	if Gl == qq {
		w = qr
		x = qq
		goto a
	}
	akO = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(akO)+uint32(_consts[25])))
	akP = *(*int32)(unsafe.Add(a, uint32(c)))
	Gn = *(*int32)(unsafe.Add(a, uint32(akP)+72))
	if Gn == 0 {
		goto oE
	}
	akQ = m.T0[Gn].(func(*base.Module, int32, int32) int32)(m, l0, Gm)
	a = m.M
	fg = akQ
oF:
	if fg == 0 {
		w = qr
		x = qq
		goto a
	}
	qs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	akS = *(*int32)(unsafe.Add(a, uint32(qs)+4))
	akT = m.G27
	if akS == akT {
		goto oG
	}
	k8 = b + 4
	h3 = 0
	k9 = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(b))) = h3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fg
	akU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fh = Fn10758(m, akU, k8, k9, 0)
	a = m.M
	Fn10740(m, h3)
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
	Gy = Fn10899(m, fh, 1, Gx)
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
	akR = m.Env.PyObject_GetAttr(m, l0, Gm)
	a = m.M
	fg = akR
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
	akV = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(akV)+uint32(_consts[25])))
	GC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	akW = *(*int32)(unsafe.Add(a, uint32(c)))
	GD = *(*int32)(unsafe.Add(a, uint32(akW)+76))
	if GD == 0 {
		goto oK
	}
	akX = m.T0[GD].(func(*base.Module, int32, int32, int32) int32)(m, l0, GB, GC)
	a = m.M
	GE = akX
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
	akY = m.Env.PyObject_SetAttr(m, l0, GB, GC)
	a = m.M
	GE = akY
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
	akZ = m.G1
	ak0 = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[83])))
	la = Fn10757(m, ak0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = la
	GJ = 724
	if la == GI {
		aI = GJ
		goto i
	}
	ak1 = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(ak1)+uint32(_consts[66])))
	ak2 = *(*int32)(unsafe.Add(a, uint32(c)))
	GL = *(*int32)(unsafe.Add(a, uint32(ak2)+76))
	if GL == 0 {
		goto oN
	}
	ak3 = m.T0[GL].(func(*base.Module, int32, int32, int32) int32)(m, l0, GK, la)
	a = m.M
	GM = ak3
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
	ak4 = m.Env.PyObject_SetAttr(m, l0, GK, la)
	a = m.M
	GM = ak4
	goto oO
oi:
	H0 = 729
	alQ = m.G1
	alR = *(*int32)(unsafe.Add(a, uint32(alQ)+uint32(_consts[84])))
	fm = Fn10757(m, alR)
	a = m.M
	if fm == 0 {
		cj = H0
		ck = a1
		goto s
	}
	H1 = m.Env.PyObject_IsSubclass(m, d, fm)
	a = m.M
	if H1 != -1 {
		goto oP
	}
	lf = 0
	I = fm
	J = lf
	K = H0
	L = lf
	N = lf
	O = lf
	P = a1
	Q = d
	goto d
ok:
	alc = m.Env.PyObject_GetAttr(m, l0, GX)
	a = m.M
	fi = alc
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
	Hc = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < Hc {
		goto fh
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = Hd
	if Hd != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
fh:
	alg = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(alg)+uint32(_consts[79])))
	alh = *(*int32)(unsafe.Add(a, uint32(c)))
	Hf = *(*int32)(unsafe.Add(a, uint32(alh)+72))
	if Hf == 0 {
		goto oS
	}
	ali = m.T0[Hf].(func(*base.Module, int32, int32) int32)(m, l0, He)
	a = m.M
	dc = ali
oT:
	if dc != 0 {
		goto oU
	}
	ld = 0
	Nf = ld
	Ng = ld
	Nh = ld
	Ni = ld
	goto dX
oS:
	alj = m.Env.PyObject_GetAttr(m, l0, He)
	a = m.M
	dc = alj
	goto oT
oU:
	alk = m.G1
	all = *(*int32)(unsafe.Add(a, uint32(alk)+uint32(_consts[80])))
	fl = m.Env.PyNumber_Add(m, all, dc)
	a = m.M
	if fl == 0 {
		qJ = 0
		Nf = qJ
		Ng = qJ
		Nh = qJ
		Ni = dc
		goto dX
	}
	Hg = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < Hg {
		goto fi
	}
	Hh = Hg + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = Hh
	if Hh != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
fi:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	alm = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = alm
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fl
	aln = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aln
	alo = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(alo)+uint32(_consts[81])))
	if dd != 0 {
		goto oV
	}
	Hq = fl
	Hr = l0
oW:
	h6 = 0
	aaW = h6
	aaX = Hq
	aaY = 726
	aaZ = h6
	aa0 = Hr
	aa1 = h6
	aa2 = h6
	aa3 = h6
	aa4 = d
	goto bJ
oX:
	als = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(als)+uint32(_consts[82])))
	alt = *(*int32)(unsafe.Add(a, uint32(c)))
	Ht = *(*int32)(unsafe.Add(a, uint32(alt)+76))
	if Ht == 0 {
		goto oY
	}
	alu = m.T0[Ht].(func(*base.Module, int32, int32, int32) int32)(m, l0, Hs, qL)
	a = m.M
	Hu = alu
oZ:
	Hv = 0
	if Hv <= Hu {
		goto o0
	}
	bz = 0
	bA = 726
	bB = Hv
	goto p
oV:
	Hi = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < Hi {
		goto o1
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = Hi + 1
o1:
	alp = m.G1
	alq = *(*int32)(unsafe.Add(a, uint32(alp)+uint32(_consts[54])))
	alr = m.Env.PyObject_VectorcallMethod(m, alq, b, int32(-2147483645), dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = alr
	Fn10740(m, l0)
	a = m.M
	qK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Hj = *(*int32)(unsafe.Add(a, uint32(qK)))
	if 1073741823 < Hj {
		goto fj
	}
	Hk = Hj + -1
	*(*int32)(unsafe.Add(a, uint32(qK))) = Hk
	if Hk != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, qK)
	a = m.M
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Hl = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Hl {
		goto fk
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = Hm
	if Hm != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
fk:
	Hn = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < Hn {
		goto fl
	}
	Ho = Hn + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = Ho
	if Ho != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
fl:
	qL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if qL != 0 {
		goto oX
	}
	Hp = 0
	Hq = Hp
	Hr = Hp
	goto oW
oY:
	alv = m.Env.PyObject_SetAttr(m, l0, Hs, qL)
	a = m.M
	Hu = alv
	goto oZ
o0:
	qM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Hw = *(*int32)(unsafe.Add(a, uint32(qM)))
	if 1073741823 < Hw {
		goto fm
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(qM))) = Hx
	if Hx != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, qM)
	a = m.M
fm:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = le
	h7 = 727
	alw = m.G1
	alx = *(*int32)(unsafe.Add(a, uint32(alw)+uint32(_consts[49])))
	bs = Fn10757(m, alx)
	a = m.M
	if bs == le {
		w = h7
		x = le
		goto a
	}
	aly = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(aly)+uint32(_consts[25])))
	alz = *(*int32)(unsafe.Add(a, uint32(c)))
	Hz = *(*int32)(unsafe.Add(a, uint32(alz)+72))
	if Hz == 0 {
		goto o2
	}
	alA = m.T0[Hz].(func(*base.Module, int32, int32) int32)(m, l0, Hy)
	a = m.M
	qN = alA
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
	alB = m.Env.PyObject_GetAttr(m, l0, Hy)
	a = m.M
	qN = alB
	goto o3
o4:
	alC = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	alD = m.G27
	if alC == alD {
		goto o5
	}
	h9 = bs
	HE = b + 4
	qQ = 0
	HF = -2147483647
o6:
	*(*int32)(unsafe.Add(a, uint32(b))) = qQ
	alE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = alE
	alF = Fn10758(m, h9, HE, HF, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = alF
	Fn10740(m, qQ)
	a = m.M
	qR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	HG = *(*int32)(unsafe.Add(a, uint32(qR)))
	if 1073741823 < HG {
		goto fn
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(qR))) = HH
	if HH != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, qR)
	a = m.M
fn:
	HI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = HI
	HJ = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < HJ {
		goto fo
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = HK
	if HK != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
fo:
	HL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if HL == 0 {
		w = h7
		x = HI
		goto a
	}
	qS = 0
	de = Fn10899(m, HL, 1, qS)
	a = m.M
	if de == qS {
		w = h7
		x = qS
		goto a
	}
	qT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	HM = *(*int32)(unsafe.Add(a, uint32(qT)))
	if 1073741823 < HM {
		goto fp
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(qT))) = HN
	if HN != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, qT)
	a = m.M
fp:
	HO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = HO
	alG = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(alG)+uint32(_consts[25])))
	alH = *(*int32)(unsafe.Add(a, uint32(c)))
	HQ = *(*int32)(unsafe.Add(a, uint32(alH)+76))
	if HQ == HO {
		goto o7
	}
	alI = m.T0[HQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, HP, de)
	a = m.M
	HR = alI
o8:
	if 0 <= HR {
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
	HA = *(*int32)(unsafe.Add(a, uint32(qP)))
	if 1073741823 < HA {
		goto pa
	}
	*(*int32)(unsafe.Add(a, uint32(qP))) = HA + 1
pa:
	HB = *(*int32)(unsafe.Add(a, uint32(qO)))
	if 1073741823 < HB {
		goto pb
	}
	*(*int32)(unsafe.Add(a, uint32(qO))) = HB + 1
pb:
	HC = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < HC {
		goto fq
	}
	HD = HC + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = HD
	if HD != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
fq:
	h9 = qO
	HE = b
	qQ = qP
	HF = 2
	goto o6
o7:
	alJ = m.Env.PyObject_SetAttr(m, l0, HP, de)
	a = m.M
	HR = alJ
	goto o8
o9:
	HS = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < HS {
		goto fr
	}
	HT = HS + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = HT
	if HT != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
fr:
	HU = 728
	alK = m.G1
	alL = *(*int32)(unsafe.Add(a, uint32(alK)+uint32(_consts[85])))
	df = Fn10757(m, alL)
	a = m.M
	if df == 0 {
		sy = HU
		goto a0
	}
	alM = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[66])))
	alN = *(*int32)(unsafe.Add(a, uint32(c)))
	HW = *(*int32)(unsafe.Add(a, uint32(alN)+76))
	if HW == 0 {
		goto pc
	}
	alO = m.T0[HW].(func(*base.Module, int32, int32, int32) int32)(m, l0, HV, df)
	a = m.M
	HX = alO
pd:
	if 0 <= HX {
		goto pe
	}
	ib = 0
	I = df
	J = ib
	K = HU
	L = ib
	N = ib
	O = ib
	P = ib
	Q = d
	goto d
pc:
	alP = m.Env.PyObject_SetAttr(m, l0, HV, df)
	a = m.M
	HX = alP
	goto pd
pe:
	qU = 0
	HY = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < HY {
		k = qU
		goto b
	}
	HZ = HY + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = HZ
	if HZ != 0 {
		k = qU
		goto b
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	k = qU
	goto b
oP:
	H2 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < H2 {
		goto fs
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = H3
	if H3 != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
fs:
	if H1 == 0 {
		goto pf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	H4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < H4 {
		goto pg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = H4 + 1
pg:
	alS = m.G1
	alT = *(*int32)(unsafe.Add(a, uint32(alS)+uint32(_consts[49])))
	bt = Fn10757(m, alT)
	a = m.M
	if bt != 0 {
		goto ph
	}
	dt = 730
	du = a1
	goto v
pf:
	IQ = 733
	amu = m.G1
	amv = *(*int32)(unsafe.Add(a, uint32(amu)+uint32(_consts[86])))
	fp = Fn10757(m, amv)
	a = m.M
	if fp == 0 {
		cj = IQ
		ck = a1
		goto s
	}
	IR = m.Env.PyObject_IsSubclass(m, d, fp)
	a = m.M
	if IR != -1 {
		goto pi
	}
	lj = 0
	I = fp
	J = lj
	K = IQ
	L = lj
	N = lj
	O = lj
	P = a1
	Q = d
	goto d
ph:
	alU = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(alU)+uint32(_consts[25])))
	alV = *(*int32)(unsafe.Add(a, uint32(c)))
	H6 = *(*int32)(unsafe.Add(a, uint32(alV)+72))
	if H6 == 0 {
		goto pj
	}
	alW = m.T0[H6].(func(*base.Module, int32, int32) int32)(m, l0, H5)
	a = m.M
	fn = alW
pk:
	if fn != 0 {
		goto pl
	}
	fG = 730
	fH = 0
	fI = bt
	goto E
pj:
	alX = m.Env.PyObject_GetAttr(m, l0, H5)
	a = m.M
	fn = alX
	goto pk
pl:
	alY = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	alZ = m.G27
	if alY == alZ {
		goto pm
	}
	Ib = b + 4
	qX = 0
	Ic = -2147483647
	ic = bt
pn:
	*(*int32)(unsafe.Add(a, uint32(b))) = qX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fn
	al0 = Fn10758(m, ic, Ib, Ic, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al0
	Fn10740(m, qX)
	a = m.M
	Id = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Id {
		goto ft
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = Ie
	if Ie != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ft:
	If = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < If {
		goto fu
	}
	Ig = If + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = Ig
	if Ig != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
fu:
	Ih = 730
	Ii = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Ii == 0 {
		sy = Ih
		goto a0
	}
	qY = 0
	dg = Fn10899(m, Ii, qY, qY)
	a = m.M
	if dg == qY {
		aI = Ih
		goto i
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ij = *(*int32)(unsafe.Add(a, uint32(qZ)))
	if 1073741823 < Ij {
		goto fv
	}
	Ik = Ij + -1
	*(*int32)(unsafe.Add(a, uint32(qZ))) = Ik
	if Ik != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, qZ)
	a = m.M
fv:
	Il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Il
	al1 = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(al1)+uint32(_consts[79])))
	al2 = *(*int32)(unsafe.Add(a, uint32(c)))
	In = *(*int32)(unsafe.Add(a, uint32(al2)+72))
	if In == Il {
		goto po
	}
	al3 = m.T0[In].(func(*base.Module, int32, int32) int32)(m, l0, Im)
	a = m.M
	lg = al3
pp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lg
	Io = 0
	if lg == Io {
		goto dY
	}
	al5 = m.G1
	al6 = *(*int32)(unsafe.Add(a, uint32(al5)+uint32(_consts[80])))
	fo = m.Env.PyNumber_Add(m, al6, lg)
	a = m.M
	if fo == 0 {
		goto dY
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ip = *(*int32)(unsafe.Add(a, uint32(q0)))
	if 1073741823 < Ip {
		goto fw
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(q0))) = Iq
	if Iq != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, q0)
	a = m.M
fw:
	al7 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
	al8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = al8
	al9 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(al9)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = id
	if id == 0 {
		Iz = fo
		IA = dg
		goto pq
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < Ir {
		Is = id
		goto pr
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = Ir + 1
	ama = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Is = ama
pr:
	amb = m.G1
	amc = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[54])))
	dh = m.Env.PyObject_VectorcallMethod(m, amc, b, int32(-2147483645), Is)
	a = m.M
	amd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10740(m, amd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	It = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < It {
		goto fx
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = Iu
	if Iu != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
fx:
	Iv = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < Iv {
		goto fy
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = Iw
	if Iw != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
fy:
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ix = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < Ix {
		goto fz
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = Iy
	if Iy != 0 {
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
	Iz = q2
	IA = q2
pq:
	lh = 0
	aaO = Iz
	aaP = 730
	aaQ = lh
	aaR = IA
	aaS = lh
	aaT = lh
	aaU = lh
	aaV = d
	goto bK
pm:
	qV = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	qW = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	H7 = *(*int32)(unsafe.Add(a, uint32(qW)))
	if 1073741823 < H7 {
		goto pt
	}
	*(*int32)(unsafe.Add(a, uint32(qW))) = H7 + 1
pt:
	H8 = *(*int32)(unsafe.Add(a, uint32(qV)))
	if 1073741823 < H8 {
		goto pu
	}
	*(*int32)(unsafe.Add(a, uint32(qV))) = H8 + 1
pu:
	H9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < H9 {
		goto fA
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = Ia
	if Ia != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
fA:
	Ib = b
	qX = qW
	Ic = 2
	ic = qV
	goto pn
po:
	al4 = m.Env.PyObject_GetAttr(m, l0, Im)
	a = m.M
	lg = al4
	goto pp
ps:
	ame = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(ame)+uint32(_consts[82])))
	amf = *(*int32)(unsafe.Add(a, uint32(c)))
	IC = *(*int32)(unsafe.Add(a, uint32(amf)+76))
	if IC == 0 {
		goto pv
	}
	amg = m.T0[IC].(func(*base.Module, int32, int32, int32) int32)(m, l0, IB, dh)
	a = m.M
	ID = amg
pw:
	IE = 0
	if IE <= ID {
		goto px
	}
	li = 0
	I = dh
	J = li
	K = 730
	L = li
	N = li
	O = IE
	P = li
	Q = d
	goto d
pv:
	amh = m.Env.PyObject_SetAttr(m, l0, IB, dh)
	a = m.M
	ID = amh
	goto pw
px:
	IF = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < IF {
		goto fB
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = IG
	if IG != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
fB:
	ami = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(ami)+uint32(_consts[25])))
	amj = *(*int32)(unsafe.Add(a, uint32(c)))
	II = *(*int32)(unsafe.Add(a, uint32(amj)+76))
	if II == 0 {
		goto py
	}
	amk = m.G24
	aml = m.T0[II].(func(*base.Module, int32, int32, int32) int32)(m, l0, IH, amk)
	a = m.M
	IJ = aml
pz:
	q3 = 0
	if q3 <= IJ {
		goto pA
	}
	dt = 731
	du = q3
	goto v
py:
	amm = m.G24
	amn = m.Env.PyObject_SetAttr(m, l0, IH, amm)
	a = m.M
	IJ = amn
	goto pz
pA:
	IK = 732
	amo = m.G1
	amp = *(*int32)(unsafe.Add(a, uint32(amo)+uint32(_consts[87])))
	di = Fn10757(m, amp)
	a = m.M
	if di == 0 {
		cj = IK
		ck = q3
		goto s
	}
	amq = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(amq)+uint32(_consts[66])))
	amr = *(*int32)(unsafe.Add(a, uint32(c)))
	IM = *(*int32)(unsafe.Add(a, uint32(amr)+76))
	if IM == 0 {
		goto pB
	}
	ams = m.T0[IM].(func(*base.Module, int32, int32, int32) int32)(m, l0, IL, di)
	a = m.M
	IN = ams
pC:
	if 0 <= IN {
		goto pD
	}
	ie = 0
	I = di
	J = ie
	K = IK
	L = ie
	N = ie
	O = ie
	P = ie
	Q = d
	goto d
pB:
	amt = m.Env.PyObject_SetAttr(m, l0, IL, di)
	a = m.M
	IN = amt
	goto pC
pD:
	q4 = 0
	IO = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < IO {
		k = q4
		goto b
	}
	IP = IO + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = IP
	if IP != 0 {
		k = q4
		goto b
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	k = q4
	goto b
pi:
	IS = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < IS {
		goto fC
	}
	IT = IS + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = IT
	if IT != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
fC:
	if IR == 0 {
		goto pE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	IU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < IU {
		goto pF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = IU + 1
pF:
	amw = m.G1
	amx = *(*int32)(unsafe.Add(a, uint32(amw)+uint32(_consts[49])))
	IV = Fn10757(m, amx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = IV
	bu = 734
	if IV == 0 {
		cj = bu
		ck = a1
		goto s
	}
	amy = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(amy)+uint32(_consts[25])))
	amz = *(*int32)(unsafe.Add(a, uint32(c)))
	IX = *(*int32)(unsafe.Add(a, uint32(amz)+72))
	if IX == 0 {
		goto pG
	}
	amA = m.T0[IX].(func(*base.Module, int32, int32) int32)(m, l0, IW)
	a = m.M
	fq = amA
pH:
	if fq == 0 {
		cj = bu
		ck = a1
		goto s
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	amC = *(*int32)(unsafe.Add(a, uint32(q5)+4))
	amD = m.G27
	if amC == amD {
		goto pI
	}
	lk = b + 4
	ih = 0
	ll = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b))) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fq
	amE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fr = Fn10758(m, amE, lk, ll, 0)
	a = m.M
	Fn10740(m, ih)
	a = m.M
	I2 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < I2 {
		goto fD
	}
	I3 = I2 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = I3
	if I3 != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
fD:
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I4 = *(*int32)(unsafe.Add(a, uint32(q9)))
	if 1073741823 < I4 {
		goto fE
	}
	I5 = I4 + -1
	*(*int32)(unsafe.Add(a, uint32(q9))) = I5
	if I5 != 0 {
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
	I6 = Fn10899(m, fr, rb, rb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I6
	if I6 != 0 {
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
	JQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < JQ {
		goto pK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = JQ + 1
pK:
	lm = 739
	anf = m.G1
	ang = *(*int32)(unsafe.Add(a, uint32(anf)+uint32(_consts[88])))
	fu = Fn10757(m, ang)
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
	amB = m.Env.PyObject_GetAttr(m, l0, IW)
	a = m.M
	fq = amB
	goto pH
pI:
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(q5)+12))
	IY = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < IY {
		goto pM
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = IY + 1
pM:
	IZ = *(*int32)(unsafe.Add(a, uint32(q6)))
	if 1073741823 < IZ {
		goto pN
	}
	*(*int32)(unsafe.Add(a, uint32(q6))) = IZ + 1
pN:
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q6
	q8 = 2
	I0 = *(*int32)(unsafe.Add(a, uint32(q7)))
	if 1073741823 < I0 {
		lk = b
		ih = ig
		ll = q8
		goto bb
	}
	I1 = I0 + -1
	*(*int32)(unsafe.Add(a, uint32(q7))) = I1
	if I1 != 0 {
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
	I7 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < I7 {
		goto fF
	}
	I8 = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = I8
	if I8 != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
fF:
	amF = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(amF)+uint32(_consts[79])))
	amG = *(*int32)(unsafe.Add(a, uint32(c)))
	Ja = *(*int32)(unsafe.Add(a, uint32(amG)+72))
	if Ja == 0 {
		goto pO
	}
	amH = m.T0[Ja].(func(*base.Module, int32, int32) int32)(m, l0, I9)
	a = m.M
	dk = amH
pP:
	ii = 0
	if dk == ii {
		lT = ii
		lU = bu
		goto ac
	}
	amJ = m.G1
	amK = *(*int32)(unsafe.Add(a, uint32(amJ)+uint32(_consts[80])))
	fs = m.Env.PyNumber_Add(m, amK, dk)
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
	amI = m.Env.PyObject_GetAttr(m, l0, I9)
	a = m.M
	dk = amI
	goto pP
pQ:
	Jb = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Jb {
		goto fG
	}
	Jc = Jb + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Jc
	if Jc != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
fG:
	amL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b))) = amL
	amM = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = amM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fs
	amN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = amN
	amO = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(amO)+uint32(_consts[81])))
	if dl == 0 {
		bz = ii
		bA = bu
		bB = fs
		goto p
	}
	Jd = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Jd {
		goto pR
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = Jd + 1
pR:
	amP = m.G1
	amQ = *(*int32)(unsafe.Add(a, uint32(amP)+uint32(_consts[54])))
	dm = m.Env.PyObject_VectorcallMethod(m, amQ, b, int32(-2147483645), dl)
	a = m.M
	amR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10740(m, amR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	rc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Je = *(*int32)(unsafe.Add(a, uint32(rc)))
	if 1073741823 < Je {
		goto fH
	}
	Jf = Je + -1
	*(*int32)(unsafe.Add(a, uint32(rc))) = Jf
	if Jf != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, rc)
	a = m.M
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Jg = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < Jg {
		goto fI
	}
	Jh = Jg + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = Jh
	if Jh != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
fI:
	Ji = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Ji {
		goto fJ
	}
	Jj = Ji + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Jj
	if Jj != 0 {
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
	amS = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(amS)+uint32(_consts[82])))
	amT = *(*int32)(unsafe.Add(a, uint32(c)))
	Jl = *(*int32)(unsafe.Add(a, uint32(amT)+76))
	if Jl == 0 {
		goto pS
	}
	amU = m.T0[Jl].(func(*base.Module, int32, int32, int32) int32)(m, l0, Jk, dm)
	a = m.M
	Jm = amU
pT:
	if 0 <= Jm {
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
	amV = m.Env.PyObject_SetAttr(m, l0, Jk, dm)
	a = m.M
	Jm = amV
	goto pT
pU:
	Jn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Jn {
		goto fK
	}
	Jo = Jn + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = Jo
	if Jo != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
fK:
	rd = 0
	il = 735
	amW = m.G1
	amX = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[49])))
	bv = Fn10757(m, amX)
	a = m.M
	if bv == rd {
		w = il
		x = rd
		goto a
	}
	amY = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[25])))
	amZ = *(*int32)(unsafe.Add(a, uint32(c)))
	Jq = *(*int32)(unsafe.Add(a, uint32(amZ)+72))
	if Jq == 0 {
		goto pV
	}
	am0 = m.T0[Jq].(func(*base.Module, int32, int32) int32)(m, l0, Jp)
	a = m.M
	re = am0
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
	am1 = m.Env.PyObject_GetAttr(m, l0, Jp)
	a = m.M
	re = am1
	goto pW
pX:
	am2 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	am3 = m.G27
	if am2 == am3 {
		goto pY
	}
	im = bv
	ri = 0
	Jv = b + 4
	Jw = -2147483647
pZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = ri
	am4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am4
	ft = Fn10758(m, im, Jv, Jw, 0)
	a = m.M
	Fn10740(m, ri)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Jx = *(*int32)(unsafe.Add(a, uint32(rj)))
	if 1073741823 < Jx {
		goto fL
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(rj))) = Jy
	if Jy != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, rj)
	a = m.M
fL:
	Jz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Jz
	JA = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < JA {
		goto fM
	}
	JB = JA + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = JB
	if JB != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
fM:
	if ft == 0 {
		w = il
		x = Jz
		goto a
	}
	JC = 0
	dn = Fn10899(m, ft, 1, JC)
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
	fQ = JC
	goto D
pY:
	rg = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	rh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Jr = *(*int32)(unsafe.Add(a, uint32(rh)))
	if 1073741823 < Jr {
		goto p1
	}
	*(*int32)(unsafe.Add(a, uint32(rh))) = Jr + 1
p1:
	Js = *(*int32)(unsafe.Add(a, uint32(rg)))
	if 1073741823 < Js {
		goto p2
	}
	*(*int32)(unsafe.Add(a, uint32(rg))) = Js + 1
p2:
	Jt = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Jt {
		goto fN
	}
	Ju = Jt + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = Ju
	if Ju != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
fN:
	im = rg
	ri = rh
	Jv = b
	Jw = 2
	goto pZ
p0:
	JD = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < JD {
		goto fO
	}
	JE = JD + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = JE
	if JE != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
fO:
	am5 = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(am5)+uint32(_consts[25])))
	am6 = *(*int32)(unsafe.Add(a, uint32(c)))
	JG = *(*int32)(unsafe.Add(a, uint32(am6)+76))
	if JG == 0 {
		goto p3
	}
	am7 = m.T0[JG].(func(*base.Module, int32, int32, int32) int32)(m, l0, JF, dn)
	a = m.M
	JH = am7
p4:
	if 0 <= JH {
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
	am8 = m.Env.PyObject_SetAttr(m, l0, JF, dn)
	a = m.M
	JH = am8
	goto p4
p5:
	JI = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < JI {
		goto fP
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = JJ
	if JJ != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
fP:
	JK = 736
	am9 = m.G1
	ana = *(*int32)(unsafe.Add(a, uint32(am9)+uint32(_consts[89])))
	do = Fn10757(m, ana)
	a = m.M
	if do == 0 {
		dt = JK
		du = 0
		goto v
	}
	anb = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(anb)+uint32(_consts[66])))
	anc = *(*int32)(unsafe.Add(a, uint32(c)))
	JM = *(*int32)(unsafe.Add(a, uint32(anc)+76))
	if JM == 0 {
		goto p6
	}
	and = m.T0[JM].(func(*base.Module, int32, int32, int32) int32)(m, l0, JL, do)
	a = m.M
	JN = and
p7:
	if 0 <= JN {
		goto p8
	}
	rl = 0
	jO = rl
	jP = JK
	jQ = rl
	jR = rl
	jS = do
	goto J
p6:
	ane = m.Env.PyObject_SetAttr(m, l0, JL, do)
	a = m.M
	JN = ane
	goto p7
p8:
	rm = 0
	JO = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < JO {
		k = rm
		goto b
	}
	JP = JO + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = JP
	if JP != 0 {
		k = rm
		goto b
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	k = rm
	goto b
pL:
	JR = 0
	JS = Fn10956(m, d, fu)
	a = m.M
	if !(JR <= JS) {
		ln = 0
		fJ = fu
		fK = ln
		fL = lm
		fM = ln
		fN = ln
		fO = d
		fP = ln
		fQ = JR
		goto D
	}
	JT = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < JT {
		goto fQ
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = JU
	if JU != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
fQ:
	if JS != 0 {
		goto p9
	}
	anh = m.G1
	ani = *(*int32)(unsafe.Add(a, uint32(anh)+uint32(_consts[90])))
	fv = Fn10757(m, ani)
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
	KB = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < KB {
		goto fR
	}
	KC = KB + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = KC
	if KC != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
fR:
	if J1 == 0 {
		goto mN
	}
	KD = 0
	KE = m.G5
	KF = *(*int32)(unsafe.Add(a, uint32(KE)))
	if KF <= 1073741823 {
		goto mT
	}
	rC = KE
	rD = KD
	goto a6
ad:
	anl = m.G1
	anm = *(*int32)(unsafe.Add(a, uint32(anl)+uint32(_consts[49])))
	J4 = Fn10757(m, anm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J4
	ro = 0
	io = 740
	if J4 == ro {
		w = io
		x = ro
		goto a
	}
	ann = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(ann)+uint32(_consts[25])))
	ano = *(*int32)(unsafe.Add(a, uint32(c)))
	J6 = *(*int32)(unsafe.Add(a, uint32(ano)+72))
	if J6 == 0 {
		goto qc
	}
	anp = m.T0[J6].(func(*base.Module, int32, int32) int32)(m, l0, J5)
	a = m.M
	fx = anp
qd:
	if fx == 0 {
		w = io
		x = ro
		goto a
	}
	rp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	anr = *(*int32)(unsafe.Add(a, uint32(rp)+4))
	ans = m.G27
	if anr == ans {
		goto qe
	}
	iq = 0
	lr = b + 4
	ls = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fx
	ant = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fy = Fn10758(m, ant, lr, ls, 0)
	a = m.M
	Fn10740(m, iq)
	a = m.M
	Kb = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < Kb {
		goto fS
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = Kc
	if Kc != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
fS:
	rt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Kd = *(*int32)(unsafe.Add(a, uint32(rt)))
	if 1073741823 < Kd {
		goto fT
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(rt))) = Ke
	if Ke != 0 {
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
	Kf = Fn10899(m, fy, rv, rv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Kf
	if Kf != 0 {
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
	J2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J2 {
		goto ad
	}
	J3 = J2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J3
	if J3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto ad
qa:
	JV = Fn10956(m, d, fv)
	a = m.M
	if !(0 <= JV) {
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
	JW = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < JW {
		goto fU
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = JX
	if JX != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
fU:
	JY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < JY {
		goto fV
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = JZ
	if JZ != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
fV:
	if JV != 0 {
		goto ad
	}
	dp = 0
	J0 = 743
	anj = m.G1
	ank = *(*int32)(unsafe.Add(a, uint32(anj)+uint32(_consts[91])))
	fw = Fn10757(m, ank)
	a = m.M
	if fw == dp {
		lT = dp
		lU = J0
		goto ac
	}
	J1 = m.Env.PyObject_IsSubclass(m, d, fw)
	a = m.M
	if J1 != -1 {
		goto qb
	}
	lq = 0
	I = fw
	J = dp
	K = J0
	L = lq
	N = lq
	O = lq
	P = lq
	Q = d
	goto d
qc:
	anq = m.Env.PyObject_GetAttr(m, l0, J5)
	a = m.M
	fx = anq
	goto qd
qe:
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(rp)+12))
	J7 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < J7 {
		goto qg
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = J7 + 1
qg:
	J8 = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < J8 {
		goto qh
	}
	*(*int32)(unsafe.Add(a, uint32(rq))) = J8 + 1
qh:
	rr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rq
	rs = 2
	J9 = *(*int32)(unsafe.Add(a, uint32(rr)))
	if 1073741823 < J9 {
		iq = ip
		lr = b
		ls = rs
		goto bc
	}
	Ka = J9 + -1
	*(*int32)(unsafe.Add(a, uint32(rr))) = Ka
	if Ka != 0 {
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
	Kg = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < Kg {
		goto fW
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = Kh
	if Kh != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
fW:
	anu = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(anu)+uint32(_consts[25])))
	Kj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	anv = *(*int32)(unsafe.Add(a, uint32(c)))
	Kk = *(*int32)(unsafe.Add(a, uint32(anv)+76))
	if Kk == 0 {
		goto qi
	}
	anw = m.T0[Kk].(func(*base.Module, int32, int32, int32) int32)(m, l0, Ki, Kj)
	a = m.M
	Kl = anw
qj:
	if Kl < 0 {
		aI = io
		goto i
	}
	rx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Km = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 1073741823 < Km {
		goto fX
	}
	Kn = Km + -1
	*(*int32)(unsafe.Add(a, uint32(rx))) = Kn
	if Kn != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, rx)
	a = m.M
fX:
	ry = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ry
	anz = m.G1
	anA = *(*int32)(unsafe.Add(a, uint32(anz)+uint32(_consts[92])))
	lt = Fn10757(m, anA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lt
	Ko = 741
	if lt == ry {
		w = Ko
		x = ry
		goto a
	}
	anB = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(anB)+uint32(_consts[66])))
	anC = *(*int32)(unsafe.Add(a, uint32(c)))
	Kq = *(*int32)(unsafe.Add(a, uint32(anC)+76))
	if Kq == 0 {
		goto qk
	}
	anD = m.T0[Kq].(func(*base.Module, int32, int32, int32) int32)(m, l0, Kp, lt)
	a = m.M
	Kr = anD
ql:
	if Kr < 0 {
		aI = Ko
		goto i
	}
	rz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ks = *(*int32)(unsafe.Add(a, uint32(rz)))
	if 1073741823 < Ks {
		goto fY
	}
	Kt = Ks + -1
	*(*int32)(unsafe.Add(a, uint32(rz))) = Kt
	if Kt != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, rz)
	a = m.M
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Ku = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Ku {
		goto qm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Ku + 1
qm:
	anF = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(anF)+uint32(_consts[25])))
	anG = *(*int32)(unsafe.Add(a, uint32(c)))
	Kw = *(*int32)(unsafe.Add(a, uint32(anG)+72))
	if Kw == 0 {
		goto qn
	}
	anH = m.T0[Kw].(func(*base.Module, int32, int32) int32)(m, l0, Kv)
	a = m.M
	dq = anH
qo:
	Kx = 0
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
	l4 = Kx
	goto ab
qi:
	anx = m.Env.PyObject_SetAttr(m, l0, Ki, Kj)
	a = m.M
	Kl = anx
	goto qj
qk:
	anE = m.Env.PyObject_SetAttr(m, l0, Kp, lt)
	a = m.M
	Kr = anE
	goto ql
qn:
	anI = m.Env.PyObject_GetAttr(m, l0, Kv)
	a = m.M
	dq = anI
	goto qo
qp:
	anJ = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(anJ)+uint32(_consts[79])))
	anK = *(*int32)(unsafe.Add(a, uint32(c)))
	Kz = *(*int32)(unsafe.Add(a, uint32(anK)+72))
	if Kz == 0 {
		goto qq
	}
	anL = m.T0[Kz].(func(*base.Module, int32, int32) int32)(m, l0, Ky)
	a = m.M
	ax = anL
qr:
	if ax == 0 {
		goto d0
	}
	rB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	anN = m.G26
	if rB != anN {
		goto qs
	}
	KA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < KA {
		goto qt
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = KA + 1
qt:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	goto d1
qq:
	anM = m.Env.PyObject_GetAttr(m, l0, Ky)
	a = m.M
	ax = anM
	goto qr
qs:
	anO = m.G24
	if rB != anO {
		goto qu
	}
	anP = m.G24
	anQ = *(*int32)(unsafe.Add(a, uint32(anP)+44))
	anR = m.T0[anQ].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	lu = anR
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lu
	if lu != 0 {
		goto d1
	}
	lv = 0
	Na = ax
	Nb = lv
	Nc = lv
	Nd = lv
	Ne = lv
	goto dZ
qu:
	anS = m.G25
	if rB == anS {
		anT = m.G25
		anU = *(*int32)(unsafe.Add(a, uint32(anT)+44))
		anV = m.T0[anU].(func(*base.Module, int32) int32)(m, ax)
		a = m.M
		lu = anV
		goto fZ
	}
	anW = m.G1
	anX = *(*int32)(unsafe.Add(a, uint32(anW)+uint32(_consts[93])))
	anY = m.Env.PyObject_Format(m, ax, anX)
	a = m.M
	lu = anY
	goto fZ
qv:
	r4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aps = m.G26
	if r4 != aps {
		goto qw
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Ml {
		by = d
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Ml + 1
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
	Mm = m.G1
	apE = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = apE
	apF = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = apF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	apG = *(*int32)(unsafe.Add(a, uint32(by)+8))
	Mn = *(*int32)(unsafe.Add(a, uint32(by)+16))
	iz = Fn10952(m, b, 3, apG+36, Mn<<25>>31+int32(uint32(Mn)>>2)&7)
	a = m.M
	if iz == 0 {
		w = fC
		x = r5
		goto a
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Mo = *(*int32)(unsafe.Add(a, uint32(r6)))
	if 1073741823 < Mo {
		goto f0
	}
	Mp = Mo + -1
	*(*int32)(unsafe.Add(a, uint32(r6))) = Mp
	if Mp != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, r6)
	a = m.M
f0:
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iz
	apH = m.G10
	apI = *(*int32)(unsafe.Add(a, uint32(apH)))
	Mq = Fn10758(m, apI, b+32, -2147483647, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Mq
	Mr = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < Mr {
		r7 = Mq
		goto qx
	}
	Ms = Mr + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = Ms
	if Ms != 0 {
		goto qy
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
qy:
	apJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r7 = apJ
qx:
	if r7 == 0 {
		w = fC
		x = lR
		goto a
	}
	fD = 0
	Fn10806(m, r7, fD, fD, fD)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Mt = *(*int32)(unsafe.Add(a, uint32(r8)))
	if 1073741823 < Mt {
		gI = fD
		jN = fC
		goto K
	}
	Mu = Mt + -1
	*(*int32)(unsafe.Add(a, uint32(r8))) = Mu
	if Mu != 0 {
		gI = fD
		jN = fC
		goto K
	}
	m.Env.X_Py_Dealloc(m, r8)
	a = m.M
	Mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Mv
	aj = fD
	ak = fC
	al = Mv
	goto f
mO:
	an2 = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(an2)+uint32(_consts[96])))
	an3 = *(*int32)(unsafe.Add(a, uint32(c)))
	KI = *(*int32)(unsafe.Add(a, uint32(an3)+72))
	if KI == 0 {
		goto qz
	}
	an4 = m.T0[KI].(func(*base.Module, int32, int32) int32)(m, l0, KH)
	a = m.M
	bw = an4
qA:
	if bw == 0 {
		lT = dp
		lU = lw
		goto ac
	}
	an6 = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(an6)+uint32(_consts[97])))
	an7 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	KK = *(*int32)(unsafe.Add(a, uint32(an7)+72))
	if KK == 0 {
		goto qB
	}
	an8 = m.T0[KK].(func(*base.Module, int32, int32) int32)(m, bw, KJ)
	a = m.M
	rE = an8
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
	an5 = m.Env.PyObject_GetAttr(m, l0, KH)
	a = m.M
	bw = an5
	goto qA
qB:
	an9 = m.Env.PyObject_GetAttr(m, bw, KJ)
	a = m.M
	rE = an9
	goto qC
qD:
	KL = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < KL {
		goto f1
	}
	KM = KL + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = KM
	if KM != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
f1:
	aoa = m.G22
	fz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aoa == fz {
		goto f2
	}
	aob = m.G21
	if fz == aob {
		goto f2
	}
	aoc = m.G5
	if fz != aoc {
		goto qE
	}
f2:
	aod = m.G22
	ly = fz
	KO = base.B2i32(fz != aod)
qF:
	KP = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < KP {
		goto f3
	}
	KQ = KP + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = KQ
	if KQ != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if KO != 0 {
		goto qv
	}
	goto mP
qE:
	KN = m.Env.PyObject_IsTrue(m, fz)
	a = m.M
	if KN < 0 {
		gJ = lw
		goto y
	}
	aoe = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ly = aoe
	KO = base.B2i32(KN == 0)
	goto qF
mQ:
	aok = m.Env.PyObject_SetAttr(m, l0, KS, lz)
	a = m.M
	KU = aok
	goto mR
mS:
	aol = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(aol)+uint32(_consts[55])))
	KZ = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < KZ {
		lA = rG
		goto qG
	}
	*(*int32)(unsafe.Add(a, uint32(rG))) = KZ + 1
	aom = m.G1
	aon = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[55])))
	lA = aon
qG:
	aoo = m.G1
	aop = *(*int32)(unsafe.Add(a, uint32(aoo)+uint32(_consts[49])))
	K0 = Fn10757(m, aop)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K0
	if K0 == 0 {
		sa = is
		goto a4
	}
	aoq = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(aoq)+uint32(_consts[25])))
	aor = *(*int32)(unsafe.Add(a, uint32(c)))
	K2 = *(*int32)(unsafe.Add(a, uint32(aor)+72))
	if K2 == 0 {
		goto qH
	}
	aos = m.T0[K2].(func(*base.Module, int32, int32) int32)(m, l0, K1)
	a = m.M
	fA = aos
qI:
	if fA == 0 {
		sa = is
		goto a4
	}
	rH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aou = *(*int32)(unsafe.Add(a, uint32(rH)+4))
	aov = m.G27
	if aou == aov {
		goto qJ
	}
	lB = b + 4
	iu = 0
	lC = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b))) = iu
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fA
	aow = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3 = Fn10758(m, aow, lB, lC, 0)
	a = m.M
	Fn10740(m, iu)
	a = m.M
	K7 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < K7 {
		goto f4
	}
	K8 = K7 + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = K8
	if K8 != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
f4:
	rL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K9 = *(*int32)(unsafe.Add(a, uint32(rL)))
	if 1073741823 < K9 {
		goto f5
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(rL))) = La
	if La != 0 {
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
	Lb = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	aox = m.G28
	if Lb == aox {
		goto qK
	}
	aoy = m.G29
	if Lb != aoy {
		goto qL
	}
qK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	Lc = 0
	Ld = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Ld {
		lG = Lc
		iv = Lc
		goto be
	}
	Le = Ld + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Le
	Lf = 0
	rN = Le
	lE = Lf
	lF = Lf
qM:
	if 1073741823 < rN {
		lG = lE
		iv = lF
		goto be
	}
	Lh = rN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Lh
	if Lh != 0 {
		lG = lE
		iv = lF
		goto be
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	lG = lE
	iv = lF
be:
	Li = 0
	rO = lG
	rP = lA
	rQ = Li
	rR = Li
	ds = rO
	v = rP
	lH = rQ
	lI = rR
qN:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if iv != 0 {
		goto qO
	}
	aoB = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	aoC = m.G28
	Lj = *(*int32)(unsafe.Add(a, uint32(iw)+8))
	if aoB != aoC {
		goto qP
	}
	if Lj <= ds {
		goto af
	}
	aoD = *(*int32)(unsafe.Add(a, uint32(iw)+12))
	rS = *(*int32)(unsafe.Add(a, uint32(aoD+ds<<2)))
	Lk = *(*int32)(unsafe.Add(a, uint32(rS)))
	if Lk < 1073741824 {
		Lm = Lk
		rU = rS
		goto f6
	}
	rV = rS
f7:
	LH = ds + 1
	ch = rV
qQ:
	Fn10740(m, lI)
	a = m.M
	LI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < LI {
		goto qR
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = LI + 1
qR:
	Fn10740(m, lH)
	a = m.M
	ix = 0
	aoP = m.G1
	aoQ = *(*int32)(unsafe.Add(a, uint32(aoP)+uint32(_consts[56])))
	fB = Fn10957(m, v, aoQ)
	a = m.M
	if fB != 0 {
		goto qS
	}
	LJ = ix
	LK = v
	LL = ch
qT:
	lJ = 0
	sb = v
	sc = lJ
	sd = lJ
	se = lJ
	sf = lJ
	sg = LJ
	sh = LK
	si = LL
	goto a3
qH:
	aot = m.Env.PyObject_GetAttr(m, l0, K1)
	a = m.M
	fA = aot
	goto qI
qJ:
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+8))
	it = *(*int32)(unsafe.Add(a, uint32(rH)+12))
	K3 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < K3 {
		goto qU
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = K3 + 1
qU:
	K4 = *(*int32)(unsafe.Add(a, uint32(rI)))
	if 1073741823 < K4 {
		goto qV
	}
	*(*int32)(unsafe.Add(a, uint32(rI))) = K4 + 1
qV:
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rI
	rK = 2
	K5 = *(*int32)(unsafe.Add(a, uint32(rJ)))
	if 1073741823 < K5 {
		lB = b
		iu = it
		lC = rK
		goto bd
	}
	K6 = K5 + -1
	*(*int32)(unsafe.Add(a, uint32(rJ))) = K6
	if K6 != 0 {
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
	aoz = *(*int32)(unsafe.Add(a, uint32(rM)+4))
	Lg = *(*int32)(unsafe.Add(a, uint32(aoz)+112))
	if Lg == 0 {
		goto d8
	}
	aoA = *(*int32)(unsafe.Add(a, uint32(a3)))
	rN = aoA
	lE = -1
	lF = Lg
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
	LM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < LM {
		goto f8
	}
	LN = LM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = LN
	if LN != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f8:
	LO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < LO {
		goto qX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = LO + 1
qX:
	aoR = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(aoR)+uint32(_consts[79])))
	aoS = *(*int32)(unsafe.Add(a, uint32(c)))
	LQ = *(*int32)(unsafe.Add(a, uint32(aoS)+72))
	if LQ == 0 {
		goto qY
	}
	aoT = m.T0[LQ].(func(*base.Module, int32, int32) int32)(m, l0, LP)
	a = m.M
	an = aoT
qZ:
	if an != 0 {
		goto q0
	}
	lK = 0
	My = lK
	Mz = lK
	MA = lK
	MB = lK
	goto d9
af:
	rW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Lp = *(*int32)(unsafe.Add(a, uint32(rW)))
	if 1073741823 < Lp {
		goto f9
	}
	Lq = Lp + -1
	*(*int32)(unsafe.Add(a, uint32(rW))) = Lq
	if Lq != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, rW)
	a = m.M
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Lr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Lr {
		goto ga
	}
	Ls = Lr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Ls
	if Ls != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ga:
	Fn10740(m, lH)
	a = m.M
	Fn10740(m, lI)
	a = m.M
	aoH = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(aoH)+uint32(_consts[59])))
	Lu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aoI = *(*int32)(unsafe.Add(a, uint32(c)))
	Lv = *(*int32)(unsafe.Add(a, uint32(aoI)+76))
	if Lv == 0 {
		goto q1
	}
	aoJ = m.T0[Lv].(func(*base.Module, int32, int32, int32) int32)(m, l0, Lt, Lu)
	a = m.M
	Lw = aoJ
q2:
	Lx = 0
	if Lx <= Lw {
		goto q3
	}
	dt = 749
	du = Lx
	goto v
qO:
	Ln = m.T0[iv].(func(*base.Module, int32) int32)(m, iw)
	a = m.M
	if Ln != 0 {
		LH = ds
		ch = Ln
		goto qQ
	}
	Lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if Lo == 0 {
		goto af
	}
	aoE = m.G18
	aoF = *(*int32)(unsafe.Add(a, uint32(aoE)))
	aoG = Fn10795(m, Lo, aoF)
	a = m.M
	if aoG != 0 {
		goto q4
	}
	LJ = 0
	LK = lH
	LL = lI
	goto qT
f6:
	*(*int32)(unsafe.Add(a, uint32(rU))) = Lm + 1
	rV = rU
	goto f7
qP:
	if Lj <= ds {
		goto af
	}
	rT = *(*int32)(unsafe.Add(a, uint32(iw+ds<<2+16)))
	Ll = *(*int32)(unsafe.Add(a, uint32(rT)))
	if 1073741823 < Ll {
		rV = rT
		goto f7
	}
	Lm = Ll
	rU = rT
	goto f6
q4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
q1:
	aoK = m.Env.PyObject_SetAttr(m, l0, Lt, Lu)
	a = m.M
	Lw = aoK
	goto q2
q3:
	rX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ly = *(*int32)(unsafe.Add(a, uint32(rX)))
	if 1073741823 < Ly {
		goto gb
	}
	Lz = Ly + -1
	*(*int32)(unsafe.Add(a, uint32(rX))) = Lz
	if Lz != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, rX)
	a = m.M
gb:
	LA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = LA
	aoL = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(aoL)+uint32(_consts[25])))
	aoM = *(*int32)(unsafe.Add(a, uint32(c)))
	LC = *(*int32)(unsafe.Add(a, uint32(aoM)+76))
	if LC == LA {
		goto q5
	}
	aoN = m.T0[LC].(func(*base.Module, int32, int32, int32) int32)(m, l0, LB, d)
	a = m.M
	LD = aoN
q6:
	LE = 0
	if LE <= LD {
		goto q7
	}
	dt = 750
	du = LE
	goto v
q5:
	aoO = m.Env.PyObject_SetAttr(m, l0, LB, d)
	a = m.M
	LD = aoO
	goto q6
q7:
	LF = m.G5
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	if 1073741824 <= LG {
		r9 = LF
		goto a5
	}
	Mw = LG
	goto ea
qY:
	aoU = m.Env.PyObject_GetAttr(m, l0, LP)
	a = m.M
	an = aoU
	goto qZ
q0:
	rY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aoV = m.G26
	if rY != aoV {
		goto q8
	}
	LR = *(*int32)(unsafe.Add(a, uint32(an)))
	if LR <= 1073741823 {
		goto q9
	}
	a4 = an
bf:
	r1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ao8 = m.G26
	if r1 != ao8 {
		goto ra
	}
	LU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < LU {
		bx = v
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = LU + 1
	bx = v
gc:
	apk = m.G1
	apl = *(*int32)(unsafe.Add(a, uint32(apk)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = apl
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	LV = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	apm = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	apn = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	LW = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	LX = 25
	LY = 31
	LZ = 2
	L0 = 7
	iy = Fn10952(m, b, 3, apm+apn+1, LW<<(uint(LX)%32)>>(uint(LY)%32)+int32(uint32(LW)>>(uint(LZ)%32))&L0|(LV<<(uint(LX)%32)>>(uint(LY)%32)+int32(uint32(LV)>>(uint(LZ)%32))&L0))
	a = m.M
	if iy != 0 {
		goto rb
	}
	r2 = 0
	Ma = r2
	Mb = r2
	Mc = r2
	Md = bx
rc:
	Me = 0
	U = Me
	V = a4
	W = fB
	X = Ma
	Y = KY
	Z = Mb
	aa = Me
	ab = Mc
	ac = Md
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
	LT = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = LT
	if LT != 0 {
		a4 = lM
		goto bf
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	a4 = lM
	goto bf
q8:
	aoW = m.G24
	if rY != aoW {
		goto rd
	}
	aoX = m.G24
	aoY = *(*int32)(unsafe.Add(a, uint32(aoX)+44))
	aoZ = m.T0[aoY].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	lL = aoZ
ge:
	if lL != 0 {
		goto re
	}
	rZ = 0
	My = rZ
	Mz = rZ
	MA = rZ
	MB = an
	goto d9
q9:
	LS = LR + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = LS
	lM = an
	r0 = LS
	goto gd
rd:
	ao0 = m.G25
	if rY == ao0 {
		ao1 = m.G25
		ao2 = *(*int32)(unsafe.Add(a, uint32(ao1)+44))
		ao3 = m.T0[ao2].(func(*base.Module, int32) int32)(m, an)
		a = m.M
		lL = ao3
		goto ge
	}
	ao4 = m.G1
	ao5 = *(*int32)(unsafe.Add(a, uint32(ao4)+uint32(_consts[93])))
	ao6 = m.Env.PyObject_Format(m, an, ao5)
	a = m.M
	lL = ao6
	goto ge
re:
	ao7 = *(*int32)(unsafe.Add(a, uint32(an)))
	lM = lL
	r0 = ao7
	goto gd
rb:
	Mf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Mf {
		goto gf
	}
	Mg = Mf + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Mg
	if Mg != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
gf:
	Mh = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < Mh {
		goto gg
	}
	Mi = Mh + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = Mi
	if Mi != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	apo = m.G1
	app = *(*int32)(unsafe.Add(a, uint32(apo)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iy
	r3 = m.Env.PyObject_VectorcallMethod(m, app, b+28, int32(-2147483645), int32(0))
	a = m.M
	Fn10740(m, l0)
	a = m.M
	Mj = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < Mj {
		goto gh
	}
	Mk = Mj + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = Mk
	if Mk != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
gh:
	if r3 != 0 {
		goto rf
	}
	lP = 0
	MC = lP
	MD = lP
	ME = lP
	MF = lP
	MG = ix
	MH = fB
	MI = v
	MJ = ch
	goto d7
ra:
	ao9 = m.G24
	if r1 != ao9 {
		goto rg
	}
	apa = m.G24
	apb = *(*int32)(unsafe.Add(a, uint32(apa)+44))
	apc = m.T0[apb].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	lN = apc
gi:
	if lN != 0 {
		bx = lN
		goto gc
	}
	lO = 0
	Ma = lO
	Mb = lO
	Mc = lO
	Md = lO
	goto rc
rg:
	apd = m.G25
	if r1 == apd {
		ape = m.G25
		apf = *(*int32)(unsafe.Add(a, uint32(ape)+44))
		apg = m.T0[apf].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		lN = apg
		goto gi
	}
	aph = m.G1
	api = *(*int32)(unsafe.Add(a, uint32(aph)+uint32(_consts[93])))
	apj = m.Env.PyObject_Format(m, v, api)
	a = m.M
	lN = apj
	goto gi
rf:
	apq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	apr = Fn10915(m, apq, r3)
	a = m.M
	if apr == 0 {
		rO = LH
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
	apt = m.G24
	if r4 == apt {
		apu = m.G24
		apv = *(*int32)(unsafe.Add(a, uint32(apu)+44))
		apw = m.T0[apv].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		by = apw
		goto ae
	}
	apx = m.G25
	if r4 == apx {
		apy = m.G25
		apz = *(*int32)(unsafe.Add(a, uint32(apy)+44))
		apA = m.T0[apz].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		by = apA
		goto ae
	}
	apB = m.G1
	apC = *(*int32)(unsafe.Add(a, uint32(apB)+uint32(_consts[93])))
	apD = m.Env.PyObject_Format(m, d, apC)
	a = m.M
	by = apD
	goto ae
mt:
	apV = m.Env.PyObject_SetAttr(m, l0, M5, ci)
	a = m.M
	M7 = apV
	goto mu
mv:
	su = 0
	M8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < M8 {
		k = su
		goto b
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = M9
	if M9 != 0 {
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
	aqH = m.G1
	aqI = *(*int32)(unsafe.Add(a, uint32(aqH)+uint32(_consts[49])))
	bF = Fn10757(m, aqI)
	a = m.M
	if bF == sR {
		OT = sR
		goto gj
	}
	aqJ = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(aqJ)+uint32(_consts[25])))
	aqK = *(*int32)(unsafe.Add(a, uint32(c)))
	Ou = *(*int32)(unsafe.Add(a, uint32(aqK)+72))
	if Ou == 0 {
		goto rh
	}
	aqL = m.T0[Ou].(func(*base.Module, int32, int32) int32)(m, l0, Ot)
	a = m.M
	sT = aqL
ri:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sT
	if sT != 0 {
		goto rj
	}
	iI = 0
	OU = bF
	OV = iI
	OW = iI
	OX = iI
	OY = iI
	OZ = iI
	O0 = sR
rk:
	f0 = 0
	f1 = OU
	f2 = OV
	f3 = sS
	f4 = OW
	f5 = g
	f6 = OX
	f7 = OY
	f8 = OZ
	f9 = O0
	goto C
md:
	apZ = m.Env.PyObject_GetAttr(m, l0, Np)
	a = m.M
	R = apZ
	goto me
mg:
	*(*int32)(unsafe.Add(a, uint32(sz))) = Ns + 1
	ap1 = m.G1
	ap2 = *(*int32)(unsafe.Add(a, uint32(ap1)+uint32(_consts[55])))
	l5 = ap2
	goto mh
mj:
	sA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Nu = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < Nu {
		goto rl
	}
	*(*int32)(unsafe.Add(a, uint32(iE))) = Nu + 1
rl:
	Nv = *(*int32)(unsafe.Add(a, uint32(sA)))
	if 1073741823 < Nv {
		goto rm
	}
	*(*int32)(unsafe.Add(a, uint32(sA))) = Nv + 1
rm:
	sB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sA
	sC = 1
	Nw = *(*int32)(unsafe.Add(a, uint32(sB)))
	if 1073741823 < Nw {
		iF = iE
		l6 = b
		l7 = sC
		goto aX
	}
	Nx = Nw + -1
	*(*int32)(unsafe.Add(a, uint32(sB))) = Nx
	if Nx != 0 {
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
	ap8 = *(*int32)(unsafe.Add(a, uint32(sE)+4))
	NG = *(*int32)(unsafe.Add(a, uint32(ap8)+112))
	if NG == 0 {
		goto dS
	}
	ap9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	sF = ap9
	l9 = -1
	ma = NG
	goto mm
aa:
	sK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	NP = *(*int32)(unsafe.Add(a, uint32(sK)))
	if 1073741823 < NP {
		goto gk
	}
	NQ = NP + -1
	*(*int32)(unsafe.Add(a, uint32(sK))) = NQ
	if NQ != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, sK)
	a = m.M
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	NR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < NR {
		goto gl
	}
	NS = NR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = NS
	if NS != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
gl:
	Fn10740(m, fR)
	a = m.M
	Fn10740(m, fS)
	a = m.M
	aqg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b))) = aqg
	aqh = m.G1
	aqi = *(*int32)(unsafe.Add(a, uint32(aqh)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	NT = 0
	md = m.Env.PyObject_VectorcallMethod(m, aqi, b, int32(-2147483646), NT)
	a = m.M
	aqj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10740(m, aqj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = NT
	NU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < NU {
		goto gm
	}
	NV = NU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = NV
	if NV != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
gm:
	NW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < NW {
		goto gn
	}
	NX = NW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = NX
	if NX != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
gn:
	if md == 0 {
		goto dR
	}
	NY = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < NY {
		goto Z
	}
	NZ = NY + -1
	*(*int32)(unsafe.Add(a, uint32(md))) = NZ
	if NZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, md)
	a = m.M
	goto Z
mn:
	NN = m.T0[iG].(func(*base.Module, int32) int32)(m, iH)
	a = m.M
	if NN != 0 {
		me = bD
		a6 = NN
		goto mp
	}
	NO = m.Env.PyErr_Occurred(m)
	a = m.M
	if NO == 0 {
		goto aa
	}
	aqd = m.G18
	aqe = *(*int32)(unsafe.Add(a, uint32(aqd)))
	aqf = Fn10795(m, NO, aqe)
	a = m.M
	if aqf != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(sI))) = NM + 1
	sJ = sI
	goto dW
mo:
	if NJ <= bD {
		goto aa
	}
	sH = *(*int32)(unsafe.Add(a, uint32(iH+bD<<2+16)))
	NL = *(*int32)(unsafe.Add(a, uint32(sH)))
	if 1073741823 < NL {
		sJ = sH
		goto dW
	}
	NM = NL
	sI = sH
	goto dV
rn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bg:
	aqy = m.G1
	aqz = *(*int32)(unsafe.Add(a, uint32(aqy)+uint32(_consts[100])))
	cl = m.Env.PyUnicode_Concat(m, aqz, dz)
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
	N1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N1 {
		goto gp
	}
	N2 = N1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N2
	if N2 != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
gp:
	sN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aqm = m.G26
	if sN != aqm {
		goto rp
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N3 {
		dz = h
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N3 + 1
	dz = h
	goto bg
rp:
	aqn = m.G24
	if sN != aqn {
		goto rq
	}
	aqo = m.G24
	aqp = *(*int32)(unsafe.Add(a, uint32(aqo)+44))
	aqq = m.T0[aqp].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	mf = aqq
gq:
	if mf != 0 {
		dz = mf
		goto bg
	}
	sO = 0
	N4 = sO
	N5 = sO
	N6 = sO
	N7 = bE
	goto ms
rq:
	aqr = m.G25
	if sN == aqr {
		aqs = m.G25
		aqt = *(*int32)(unsafe.Add(a, uint32(aqs)+44))
		aqu = m.T0[aqt].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		mf = aqu
		goto gq
	}
	aqv = m.G1
	aqw = *(*int32)(unsafe.Add(a, uint32(aqv)+uint32(_consts[93])))
	aqx = m.Env.PyObject_Format(m, h, aqw)
	a = m.M
	mf = aqx
	goto gq
ro:
	N9 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < N9 {
		goto gr
	}
	Oa = N9 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Oa
	if Oa != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
gr:
	aqA = m.G1
	aqB = *(*int32)(unsafe.Add(a, uint32(aqA)+uint32(_consts[101])))
	cm = Fn10757(m, aqB)
	a = m.M
	if cm == 0 {
		SS = sL
		ST = ah
		SU = bC
		SV = g
		SW = bE
		SX = cl
		SY = R
		SZ = h
		S0 = a6
		goto dH
	}
	aqC = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aqD = m.G27
	if aqC == aqD {
		goto rr
	}
	Of = -2147483647
	Og = b + 4
	fT = cm
	mh = 0
rs:
	aqE = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aqE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(b))) = mh
	aqF = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(aqF)+uint32(_consts[102])))
	if dA != 0 {
		goto rt
	}
	On = mh
	Oo = fT
ru:
	i3 = ah
	i4 = On
	i5 = bC
	i6 = 0
	i7 = g
	i8 = Oo
	i9 = bE
	ja = cl
	jb = R
	jc = h
	jd = a6
	goto N
rr:
	sP = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	sQ = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	Ob = *(*int32)(unsafe.Add(a, uint32(sQ)))
	if 1073741823 < Ob {
		goto rv
	}
	*(*int32)(unsafe.Add(a, uint32(sQ))) = Ob + 1
rv:
	Oc = *(*int32)(unsafe.Add(a, uint32(sP)))
	if 1073741823 < Oc {
		goto rw
	}
	*(*int32)(unsafe.Add(a, uint32(sP))) = Oc + 1
rw:
	Od = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < Od {
		goto gs
	}
	Oe = Od + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = Oe
	if Oe != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
gs:
	Of = 2
	Og = b
	fT = sP
	mh = sQ
	goto rs
rx:
	aqG = m.Env.PyDict_SetItem(m, ah, cl, fU)
	a = m.M
	if aqG == 0 {
		goto ry
	}
	S1 = 0
	S2 = fU
	S3 = ah
	S4 = bC
	S5 = g
	S6 = bE
	S7 = cl
	S8 = R
	S9 = h
	Ta = a6
	goto dG
rt:
	Oh = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Oh {
		goto rz
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = Oh + 1
rz:
	fU = m.Env.PyObject_Vectorcall(m, fT, Og, Of, dA)
	a = m.M
	Fn10740(m, mh)
	a = m.M
	Oi = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Oi {
		goto gt
	}
	Oj = Oi + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Oj
	if Oj != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
gt:
	Ok = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < Ok {
		goto gu
	}
	Ol = Ok + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = Ol
	if Ol != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
gu:
	if fU != 0 {
		goto rx
	}
	Om = 0
	On = Om
	Oo = Om
	goto ru
ry:
	Op = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < Op {
		goto gv
	}
	Oq = Op + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = Oq
	if Oq != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
gv:
	Or = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < Or {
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
	Os = Or + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = Os
	if Os != 0 {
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
	OU = fZ
	OV = fZ
	OW = fZ
	OX = fZ
	OY = fZ
	OZ = fZ
	O0 = OT
	goto rk
rh:
	aqM = m.Env.PyObject_GetAttr(m, l0, Ot)
	a = m.M
	sT = aqM
	goto ri
rj:
	aqN = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aqO = m.G27
	if aqN == aqO {
		goto rA
	}
	iJ = bF
	Oz = b + 4
	sW = 0
	OA = -2147483647
rB:
	*(*int32)(unsafe.Add(a, uint32(b))) = sW
	aqP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aqP
	fV = Fn10758(m, iJ, Oz, OA, 0)
	a = m.M
	Fn10740(m, sW)
	a = m.M
	sX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	OB = *(*int32)(unsafe.Add(a, uint32(sX)))
	if 1073741823 < OB {
		goto gw
	}
	OC = OB + -1
	*(*int32)(unsafe.Add(a, uint32(sX))) = OC
	if OC != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, sX)
	a = m.M
gw:
	OD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = OD
	OE = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < OE {
		goto gx
	}
	OF = OE + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = OF
	if OF != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
gx:
	if fV == 0 {
		OT = OD
		goto gj
	}
	sY = 0
	dB = Fn10899(m, fV, sY, sY)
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
	Ov = *(*int32)(unsafe.Add(a, uint32(sV)))
	if 1073741823 < Ov {
		goto rD
	}
	*(*int32)(unsafe.Add(a, uint32(sV))) = Ov + 1
rD:
	Ow = *(*int32)(unsafe.Add(a, uint32(sU)))
	if 1073741823 < Ow {
		goto rE
	}
	*(*int32)(unsafe.Add(a, uint32(sU))) = Ow + 1
rE:
	Ox = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < Ox {
		goto gy
	}
	Oy = Ox + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = Oy
	if Oy != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
gy:
	iJ = sU
	Oz = b
	sW = sV
	OA = 2
	goto rB
rC:
	OG = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < OG {
		goto gz
	}
	OH = OG + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = OH
	if OH != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
gz:
	aqQ = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(aqQ)+uint32(_consts[25])))
	aqR = *(*int32)(unsafe.Add(a, uint32(c)))
	OJ = *(*int32)(unsafe.Add(a, uint32(aqR)+76))
	if OJ == 0 {
		goto rF
	}
	aqS = m.T0[OJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, OI, dB)
	a = m.M
	OK = aqS
rG:
	if 0 <= OK {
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
	aqT = m.Env.PyObject_SetAttr(m, l0, OI, dB)
	a = m.M
	OK = aqT
	goto rG
rH:
	OL = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < OL {
		goto gA
	}
	OM = OL + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = OM
	if OM != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
gA:
	ON = 713
	aqU = m.G1
	aqV = *(*int32)(unsafe.Add(a, uint32(aqU)+uint32(_consts[103])))
	dC = Fn10757(m, aqV)
	a = m.M
	if dC == 0 {
		iR = ON
		iS = g
		iT = 0
		goto O
	}
	aqW = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(aqW)+uint32(_consts[66])))
	aqX = *(*int32)(unsafe.Add(a, uint32(c)))
	OP = *(*int32)(unsafe.Add(a, uint32(aqX)+76))
	if OP == 0 {
		goto rI
	}
	aqY = m.T0[OP].(func(*base.Module, int32, int32, int32) int32)(m, l0, OO, dC)
	a = m.M
	OQ = aqY
rJ:
	if 0 <= OQ {
		goto rK
	}
	fY = 0
	cD = fY
	cE = dC
	cF = fY
	cG = ON
	cH = fY
	cI = g
	cJ = fY
	cK = fY
	cL = fY
	cM = d
	goto q
rI:
	aqZ = m.Env.PyObject_SetAttr(m, l0, OO, dC)
	a = m.M
	OQ = aqZ
	goto rJ
rK:
	OR = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < OR {
		k = g
		goto b
	}
	OS = OR + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = OS
	if OS != 0 {
		k = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	k = g
	goto b
gB:
	QJ = 0
	U = QJ
	V = QJ
	W = G
	X = QC
	Y = iK
	Z = QD
	aa = l
	ab = QE
	ac = QF
	ad = QG
	ae = G
	af = QH
	ag = QI
	goto e
gC:
	tw = 0
	U = QA
	V = S
	W = G
	X = tw
	Y = iK
	Z = tw
	aa = l
	ab = tw
	ac = dI
	ad = QB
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
	arN = m.G1
	arO = *(*int32)(unsafe.Add(a, uint32(arN)+uint32(_consts[49])))
	Qa = Fn10757(m, arO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Qa
	td = 0
	iO = 702
	if Qa == td {
		mB = iO
		mC = td
		goto ag
	}
	arP = m.G1
	Qb = *(*int32)(unsafe.Add(a, uint32(arP)+uint32(_consts[25])))
	arQ = *(*int32)(unsafe.Add(a, uint32(c)))
	Qc = *(*int32)(unsafe.Add(a, uint32(arQ)+72))
	if Qc == 0 {
		goto rL
	}
	arR = m.T0[Qc].(func(*base.Module, int32, int32) int32)(m, l0, Qb)
	a = m.M
	gh = arR
rM:
	if gh == 0 {
		mB = iO
		mC = td
		goto ag
	}
	te = *(*int32)(unsafe.Add(a, uint32(b)+40))
	arT = *(*int32)(unsafe.Add(a, uint32(te)+4))
	arU = m.G27
	if arT == arU {
		goto rN
	}
	my = b + 4
	iQ = 0
	mz = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b))) = iQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	arV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gi = Fn10758(m, arV, my, mz, 0)
	a = m.M
	Fn10740(m, iQ)
	a = m.M
	Qh = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < Qh {
		goto gE
	}
	Qi = Qh + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = Qi
	if Qi != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
gE:
	ti = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qj = *(*int32)(unsafe.Add(a, uint32(ti)))
	if 1073741823 < Qj {
		goto gF
	}
	Qk = Qj + -1
	*(*int32)(unsafe.Add(a, uint32(ti))) = Qk
	if Qk != 0 {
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
	Ql = Fn10899(m, gi, tk, tk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ql
	if Ql != 0 {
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
	aq3 = m.Env.PyObject_GetAttr(m, l0, O3)
	a = m.M
	G = aq3
	goto mb
mc:
	O5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < O5 {
		goto rP
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = O5 + 1
rP:
	O6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O6
	iK = 699
	if O6 != 0 {
		goto rQ
	}
	gb = 0
	Pf = gb
	Pg = gb
	Ph = gb
	Pi = gb
	Pj = gb
	Pk = gb
rR:
	QC = Pf
	QD = Pg
	QE = Ph
	QF = Pi
	QG = 0
	QH = Pj
	QI = Pk
	goto gB
rS:
	Pl = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	arb = m.G28
	if Pl == arb {
		goto rT
	}
	arc = m.G29
	if Pl != arc {
		goto rU
	}
rT:
	Pm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if Pm <= 1073741823 {
		goto rV
	}
	S = aD
	mr = 0
	iN = 0
bj:
	Pr = 0
	dE = Pr
	dF = iL
	dG = Pr
	dH = mr
	gd = dE
	j = dF
	ge = dG
	bG = dH
bk:
	if iN != 0 {
		goto rW
	}
	arf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	arg = m.G28
	Ps = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if arf != arg {
		goto rX
	}
	if Ps <= bG {
		goto ah
	}
	arh = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s3 = *(*int32)(unsafe.Add(a, uint32(arh+bG<<2)))
	Pt = *(*int32)(unsafe.Add(a, uint32(s3)))
	if Pt < 1073741824 {
		Pv = Pt
		s5 = s3
		goto gG
	}
	s6 = s3
gH:
	mu = bG + 1
	bH = s6
rY:
	Fn10740(m, gd)
	a = m.M
	PK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < PK {
		goto rZ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = PK + 1
rZ:
	Fn10740(m, ge)
	a = m.M
	s8 = 0
	aro = m.G1
	arp = *(*int32)(unsafe.Add(a, uint32(aro)+uint32(_consts[56])))
	dI = Fn10957(m, j, arp)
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
	aq4 = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(aq4)+uint32(_consts[55])))
	O7 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	if O7 <= 1073741823 {
		goto r1
	}
	iL = sZ
r2:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	O8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O8 {
		goto r3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O8 + 1
r3:
	aq7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aq8 = m.G27
	if aq7 == aq8 {
		goto r4
	}
	dD = l
	mi = b + 4
	mj = -2147483648
bl:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gc
	aq9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq9
	aD = Fn10758(m, dD, mi, mj, gc)
	a = m.M
	ara = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10740(m, ara)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gc
	Pd = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Pd {
		goto gI
	}
	Pe = Pd + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = Pe
	if Pe != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
gI:
	if aD != 0 {
		goto rS
	}
	mk = 0
	Pf = mk
	Pg = mk
	Ph = mk
	Pi = iL
	Pj = gc
	Pk = mk
	goto rR
r1:
	*(*int32)(unsafe.Add(a, uint32(sZ))) = O7 + 1
	aq5 = m.G1
	aq6 = *(*int32)(unsafe.Add(a, uint32(aq5)+uint32(_consts[55])))
	iL = aq6
	goto r2
r4:
	s0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s0
	iM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O9 = *(*int32)(unsafe.Add(a, uint32(s0)))
	if 1073741823 < O9 {
		goto r5
	}
	*(*int32)(unsafe.Add(a, uint32(s0))) = O9 + 1
r5:
	Pa = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < Pa {
		goto r6
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = Pa + 1
r6:
	s1 = 1
	Pb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Pb {
		dD = iM
		mi = b
		mj = s1
		goto bl
	}
	Pc = Pb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Pc
	if Pc != 0 {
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
	Pq = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Pq
	if Pq != 0 {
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
	QC = mm
	QD = mm
	QE = mm
	QF = iL
	QG = aD
	QH = gc
	QI = mm
	goto gB
rV:
	Pn = Pm + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Pn
	Po = 0
	s2 = Pn
	mo = aD
	mp = Po
	mq = Po
	goto gJ
r7:
	ard = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	Pp = *(*int32)(unsafe.Add(a, uint32(ard)+112))
	if Pp == 0 {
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
	are = *(*int32)(unsafe.Add(a, uint32(aD)))
	s2 = are
	mo = ml
	mp = -1
	mq = Pp
	goto gJ
ah:
	Py = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Py {
		goto gK
	}
	Pz = Py + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = Pz
	if Pz != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
gK:
	PA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < PA {
		goto gL
	}
	PB = PA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = PB
	if PB != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
gL:
	Fn10740(m, ge)
	a = m.M
	Fn10740(m, gd)
	a = m.M
	arl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = arl
	arm = m.G1
	arn = *(*int32)(unsafe.Add(a, uint32(arm)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	mt = m.Env.PyObject_VectorcallMethod(m, arn, b, int32(-2147483646), int32(0))
	a = m.M
	PC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < PC {
		goto gM
	}
	PD = PC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = PD
	if PD != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
gM:
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	PE = *(*int32)(unsafe.Add(a, uint32(s7)))
	if 1073741823 < PE {
		goto gN
	}
	PF = PE + -1
	*(*int32)(unsafe.Add(a, uint32(s7))) = PF
	if PF != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, s7)
	a = m.M
gN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	PG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < PG {
		goto gO
	}
	PH = PG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = PH
	if PH != 0 {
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
	Pw = m.T0[iN].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if Pw != 0 {
		mu = bG
		bH = Pw
		goto rY
	}
	Px = m.Env.PyErr_Occurred(m)
	a = m.M
	if Px == 0 {
		goto ah
	}
	ari = m.G18
	arj = *(*int32)(unsafe.Add(a, uint32(ari)))
	ark = Fn10795(m, Px, arj)
	a = m.M
	if ark != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(s5))) = Pv + 1
	s6 = s5
	goto gH
rX:
	if Ps <= bG {
		goto ah
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(S+16+bG<<2)))
	Pu = *(*int32)(unsafe.Add(a, uint32(s4)))
	if 1073741823 < Pu {
		s6 = s4
		goto gH
	}
	Pv = Pu
	s5 = s4
	goto gG
r9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
r8:
	PI = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < PI {
		goto Y
	}
	PJ = PI + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = PJ
	if PJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
	goto Y
r0:
	PL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < PL {
		goto gP
	}
	PM = PL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = PM
	if PM != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
gP:
	s9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	arq = m.G26
	if s9 != arq {
		goto sa
	}
	PN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < PN {
		dJ = j
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = PN + 1
	dJ = j
gQ:
	arC = m.G1
	arD = *(*int32)(unsafe.Add(a, uint32(arC)+uint32(_consts[104])))
	PO = m.Env.PyUnicode_Concat(m, arD, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = PO
	if PO == 0 {
		QA = s8
		QB = dJ
		goto gC
	}
	PP = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < PP {
		goto gR
	}
	PQ = PP + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = PQ
	if PQ != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
gR:
	arE = m.G1
	arF = *(*int32)(unsafe.Add(a, uint32(arE)+uint32(_consts[101])))
	cn = Fn10757(m, arF)
	a = m.M
	if cn == 0 {
		goto gD
	}
	arG = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	arH = m.G27
	if arG == arH {
		goto sb
	}
	gf = cn
	PV = b + 4
	PW = -2147483647
	mx = 0
sc:
	arI = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = arI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(b))) = mx
	arJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(arJ)+uint32(_consts[102])))
	if dK != 0 {
		goto sd
	}
	P3 = gf
	P4 = mx
se:
	P5 = 0
	to = S
	tp = P3
	tq = P4
	tr = P5
	ts = dI
	tt = P5
	tu = j
	tv = bH
	goto bh
sa:
	arr = m.G24
	if s9 != arr {
		goto sf
	}
	ars = m.G24
	art = *(*int32)(unsafe.Add(a, uint32(ars)+44))
	aru = m.T0[art].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	mw = aru
gS:
	if mw == 0 {
		goto gD
	}
	dJ = mw
	goto gQ
sf:
	arv = m.G25
	if s9 == arv {
		arw = m.G25
		arx = *(*int32)(unsafe.Add(a, uint32(arw)+44))
		ary = m.T0[arx].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		mw = ary
		goto gS
	}
	arz = m.G1
	arA = *(*int32)(unsafe.Add(a, uint32(arz)+uint32(_consts[93])))
	arB = m.Env.PyObject_Format(m, j, arA)
	a = m.M
	mw = arB
	goto gS
sb:
	ta = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	tb = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	PR = *(*int32)(unsafe.Add(a, uint32(tb)))
	if 1073741823 < PR {
		goto sg
	}
	*(*int32)(unsafe.Add(a, uint32(tb))) = PR + 1
sg:
	PS = *(*int32)(unsafe.Add(a, uint32(ta)))
	if 1073741823 < PS {
		goto sh
	}
	*(*int32)(unsafe.Add(a, uint32(ta))) = PS + 1
sh:
	PT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < PT {
		goto gT
	}
	PU = PT + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = PU
	if PU != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
gT:
	gf = ta
	PV = b
	PW = 2
	mx = tb
	goto sc
si:
	arK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	arL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	arM = m.Env.PyDict_SetItem(m, arK, arL, gg)
	a = m.M
	if arM == 0 {
		goto sj
	}
	QA = 0
	QB = gg
	goto gC
sd:
	PX = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < PX {
		goto sk
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = PX + 1
sk:
	gg = m.Env.PyObject_Vectorcall(m, gf, PV, PW, dK)
	a = m.M
	Fn10740(m, mx)
	a = m.M
	PY = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < PY {
		goto gU
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = PZ
	if PZ != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
gU:
	P0 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < P0 {
		goto gV
	}
	P1 = P0 + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = P1
	if P1 != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
gV:
	if gg != 0 {
		goto si
	}
	P2 = 0
	P3 = P2
	P4 = P2
	goto se
sj:
	tc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	P6 = *(*int32)(unsafe.Add(a, uint32(tc)))
	if 1073741823 < P6 {
		goto gW
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(tc))) = P7
	if P7 != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, tc)
	a = m.M
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	P8 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < P8 {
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
	P9 = P8 + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = P9
	if P9 != 0 {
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
	arS = m.Env.PyObject_GetAttr(m, l0, Qb)
	a = m.M
	gh = arS
	goto rM
rN:
	tf = *(*int32)(unsafe.Add(a, uint32(te)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(te)+12))
	Qd = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < Qd {
		goto sl
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = Qd + 1
sl:
	Qe = *(*int32)(unsafe.Add(a, uint32(tf)))
	if 1073741823 < Qe {
		goto sm
	}
	*(*int32)(unsafe.Add(a, uint32(tf))) = Qe + 1
sm:
	tg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tf
	th = 2
	Qf = *(*int32)(unsafe.Add(a, uint32(tg)))
	if 1073741823 < Qf {
		my = b
		iQ = iP
		mz = th
		goto bi
	}
	Qg = Qf + -1
	*(*int32)(unsafe.Add(a, uint32(tg))) = Qg
	if Qg != 0 {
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
	Qm = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < Qm {
		goto gX
	}
	Qn = Qm + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = Qn
	if Qn != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
gX:
	arW = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(arW)+uint32(_consts[25])))
	Qp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	arX = *(*int32)(unsafe.Add(a, uint32(c)))
	Qq = *(*int32)(unsafe.Add(a, uint32(arX)+76))
	if Qq == 0 {
		goto sn
	}
	arY = m.T0[Qq].(func(*base.Module, int32, int32, int32) int32)(m, l0, Qo, Qp)
	a = m.M
	Qr = arY
so:
	if Qr < 0 {
		gt = iO
		gu = l
		goto B
	}
	tl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qs = *(*int32)(unsafe.Add(a, uint32(tl)))
	if 1073741823 < Qs {
		goto gY
	}
	Qt = Qs + -1
	*(*int32)(unsafe.Add(a, uint32(tl))) = Qt
	if Qt != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, tl)
	a = m.M
gY:
	tm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tm
	ar0 = m.G1
	ar1 = *(*int32)(unsafe.Add(a, uint32(ar0)+uint32(_consts[105])))
	mA = Fn10757(m, ar1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mA
	Qu = 703
	if mA == tm {
		mB = Qu
		mC = tm
		goto ag
	}
	ar2 = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(ar2)+uint32(_consts[66])))
	ar3 = *(*int32)(unsafe.Add(a, uint32(c)))
	Qw = *(*int32)(unsafe.Add(a, uint32(ar3)+76))
	if Qw == 0 {
		goto sp
	}
	ar4 = m.T0[Qw].(func(*base.Module, int32, int32, int32) int32)(m, l0, Qv, mA)
	a = m.M
	Qx = ar4
sq:
	if Qx < 0 {
		gt = Qu
		gu = l
		goto B
	}
	tn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qy = *(*int32)(unsafe.Add(a, uint32(tn)))
	if 1073741823 < Qy {
		goto gZ
	}
	Qz = Qy + -1
	*(*int32)(unsafe.Add(a, uint32(tn))) = Qz
	if Qz != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, tn)
	a = m.M
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	k = l
	goto b
sn:
	arZ = m.Env.PyObject_SetAttr(m, l0, Qo, Qp)
	a = m.M
	Qr = arZ
	goto so
sp:
	ar5 = m.Env.PyObject_SetAttr(m, l0, Qv, mA)
	a = m.M
	Qx = ar5
	goto sq
l7:
	ar9 = m.Env.PyObject_GetAttr(m, l0, QL)
	a = m.M
	H = ar9
	goto l8
l9:
	QN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < QN {
		goto sr
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = QN + 1
sr:
	a7 = 689
	T = m.Env.PyDict_New(m)
	a = m.M
	if T != 0 {
		goto lT
	}
	QO = H
	QP = a7
	QQ = f
	QR = T
	goto dO
lU:
	*(*int32)(unsafe.Add(a, uint32(ty))) = QS + 1
	asb = m.G1
	asc = *(*int32)(unsafe.Add(a, uint32(asb)+uint32(_consts[55])))
	iU = asc
	goto lV
lX:
	iV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	QU = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < QU {
		goto ss
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = QU + 1
ss:
	QV = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < QV {
		goto st
	}
	*(*int32)(unsafe.Add(a, uint32(iV))) = QV + 1
st:
	tz = 1
	QW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < QW {
		dM = iV
		iX = iW
		mE = b
		mF = tz
		goto aV
	}
	QX = QW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = QX
	if QX != 0 {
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
	asi = *(*int32)(unsafe.Add(a, uint32(mH)+4))
	Q4 = *(*int32)(unsafe.Add(a, uint32(asi)+112))
	if Q4 != 0 {
		ai = mH
		Q5 = -1
		tA = Q4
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
	Re = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Re {
		goto g0
	}
	Rf = Re + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Rf
	if Rf != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
g0:
	Rg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Rg {
		goto g1
	}
	Rh = Rg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Rh
	if Rh != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g1:
	Fn10740(m, gn)
	a = m.M
	Fn10740(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	asp = m.G1
	asq = *(*int32)(unsafe.Add(a, uint32(asp)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	mK = m.Env.PyObject_VectorcallMethod(m, asq, b, int32(-2147483646), int32(0))
	a = m.M
	Ri = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Ri {
		goto g2
	}
	Rj = Ri + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = Rj
	if Rj != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g2:
	Rk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < Rk {
		goto g3
	}
	Rl = Rk + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Rl
	if Rl != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g3:
	tH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Rm = *(*int32)(unsafe.Add(a, uint32(tH)))
	if 1073741823 < Rm {
		goto g4
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(tH))) = Rn
	if Rn != 0 {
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
	Rd = m.Env.PyErr_Occurred(m)
	a = m.M
	if Rd == 0 {
		goto X
	}
	asm = m.G18
	asn = *(*int32)(unsafe.Add(a, uint32(asm)))
	aso = Fn10795(m, Rd, asn)
	a = m.M
	if aso != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(tE))) = Rc + 1
	mJ = tE
	goto dN
l3:
	if Q9 <= bI {
		goto X
	}
	tD = *(*int32)(unsafe.Add(a, uint32(ai+16+bI<<2)))
	Rb = *(*int32)(unsafe.Add(a, uint32(tD)))
	if 1073741823 < Rb {
		mJ = tD
		goto dN
	}
	Rc = Rb
	tE = tD
	goto dM
sv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
su:
	Ro = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < Ro {
		goto W
	}
	Rp = Ro + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = Rp
	if Rp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
	goto W
l6:
	Rt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Rt {
		goto g5
	}
	Ru = Rt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Ru
	if Ru != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g5:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	tI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ast = m.G26
	if tI != ast {
		goto sw
	}
	Rv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Rv {
		goto sx
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Rv + 1
sx:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	Rw = i
sy:
	asF = m.G1
	asG = *(*int32)(unsafe.Add(a, uint32(asF)+uint32(_consts[106])))
	co = m.Env.PyUnicode_Concat(m, asG, Rw)
	a = m.M
	if co == 0 {
		goto g6
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Rx = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if 1073741823 < Rx {
		goto g7
	}
	Ry = Rx + -1
	*(*int32)(unsafe.Add(a, uint32(tJ))) = Ry
	if Ry != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, tJ)
	a = m.M
g7:
	Rz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Rz
	asH = m.G1
	asI = *(*int32)(unsafe.Add(a, uint32(asH)+uint32(_consts[101])))
	cp = Fn10757(m, asI)
	a = m.M
	if cp == 0 {
		S1 = Rz
		S2 = co
		S3 = H
		S4 = a7
		S5 = f
		S6 = dR
		S7 = ai
		S8 = T
		S9 = i
		Ta = a8
		goto dG
	}
	asJ = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	asK = m.G27
	if asJ == asK {
		goto sz
	}
	gp = cp
	RE = -2147483647
	mN = 0
	RF = b + 4
sA:
	asL = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = asL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(b))) = mN
	asM = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(asM)+uint32(_consts[102])))
	if dS != 0 {
		goto sB
	}
	RN = gp
	RO = mN
sC:
	RP = 0
	U = RP
	V = co
	W = H
	X = RP
	Y = a7
	Z = RN
	aa = f
	ab = RO
	ac = dR
	ad = ai
	ae = T
	af = i
	ag = a8
	goto e
g6:
	SS = Rs
	ST = H
	SU = a7
	SV = f
	SW = dR
	SX = ai
	SY = T
	SZ = i
	S0 = a8
	goto dH
sw:
	asu = m.G24
	if tI != asu {
		goto sD
	}
	asv = m.G24
	asw = *(*int32)(unsafe.Add(a, uint32(asv)+44))
	asx = m.T0[asw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	iY = asx
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iY
	if iY == 0 {
		goto g6
	}
	Rw = iY
	goto sy
sD:
	asy = m.G25
	if tI == asy {
		asz = m.G25
		asA = *(*int32)(unsafe.Add(a, uint32(asz)+44))
		asB = m.T0[asA].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		iY = asB
		goto g8
	}
	asC = m.G1
	asD = *(*int32)(unsafe.Add(a, uint32(asC)+uint32(_consts[93])))
	asE = m.Env.PyObject_Format(m, i, asD)
	a = m.M
	iY = asE
	goto g8
sz:
	tK = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	tL = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	RA = *(*int32)(unsafe.Add(a, uint32(tL)))
	if 1073741823 < RA {
		goto sE
	}
	*(*int32)(unsafe.Add(a, uint32(tL))) = RA + 1
sE:
	RB = *(*int32)(unsafe.Add(a, uint32(tK)))
	if 1073741823 < RB {
		goto sF
	}
	*(*int32)(unsafe.Add(a, uint32(tK))) = RB + 1
sF:
	RC = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < RC {
		goto g9
	}
	RD = RC + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = RD
	if RD != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
g9:
	gp = tK
	RE = 2
	mN = tL
	RF = b
	goto sA
sG:
	asO = m.Env.PyDict_SetItem(m, T, co, RL)
	a = m.M
	if asO == 0 {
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
	RG = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < RG {
		goto sI
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = RG + 1
sI:
	asN = m.Env.PyObject_Vectorcall(m, gp, RF, RE, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = asN
	Fn10740(m, mN)
	a = m.M
	RH = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < RH {
		goto ha
	}
	RI = RH + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = RI
	if RI != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
ha:
	RJ = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < RJ {
		goto hb
	}
	RK = RJ + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = RK
	if RK != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
hb:
	RL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if RL != 0 {
		goto sG
	}
	RM = 0
	RN = RM
	RO = RM
	goto sC
sH:
	RQ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < RQ {
		goto hc
	}
	RR = RQ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = RR
	if RR != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
hc:
	tM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	RS = *(*int32)(unsafe.Add(a, uint32(tM)))
	if 1073741823 < RS {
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
	RT = RS + -1
	*(*int32)(unsafe.Add(a, uint32(tM))) = RT
	if RT != 0 {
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
	asR = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(asR)+uint32(_consts[25])))
	asS = *(*int32)(unsafe.Add(a, uint32(c)))
	RW = *(*int32)(unsafe.Add(a, uint32(asS)+72))
	if RW == 0 {
		goto sJ
	}
	asT = m.T0[RW].(func(*base.Module, int32, int32) int32)(m, l0, RV)
	a = m.M
	gq = asT
sK:
	if gq != 0 {
		goto sL
	}
	Sg = 0
	Sh = bJ
sM:
	SP = 692
	SQ = Sg
	SR = Sh
	goto dI
sJ:
	asU = m.Env.PyObject_GetAttr(m, l0, RV)
	a = m.M
	gq = asU
	goto sK
sN:
	Si = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Si {
		goto hd
	}
	Sj = Si + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = Sj
	if Sj != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
hd:
	as3 = m.G1
	as4 = *(*int32)(unsafe.Add(a, uint32(as3)+uint32(_consts[107])))
	dU = Fn10757(m, as4)
	a = m.M
	if dU != 0 {
		goto sO
	}
	mU = 693
	mV = 0
	goto V
sL:
	asV = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	asW = m.G27
	if asV == asW {
		goto sP
	}
	R1 = -2147483647
	R2 = b + 4
	iZ = bJ
sQ:
	asX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b))) = asX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gq
	R3 = 0
	gr = Fn10758(m, iZ, R2, R1, R3)
	a = m.M
	asY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10740(m, asY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R3
	R4 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < R4 {
		goto he
	}
	R5 = R4 + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = R5
	if R5 != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
he:
	R6 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < R6 {
		goto hf
	}
	R7 = R6 + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = R7
	if R7 != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
hf:
	R8 = 692
	if gr != 0 {
		goto sR
	}
	mU = R8
	mV = 0
	goto V
sP:
	tN = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tN
	tO = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	RX = *(*int32)(unsafe.Add(a, uint32(tN)))
	if 1073741823 < RX {
		goto sS
	}
	*(*int32)(unsafe.Add(a, uint32(tN))) = RX + 1
sS:
	RY = *(*int32)(unsafe.Add(a, uint32(tO)))
	if 1073741823 < RY {
		goto sT
	}
	*(*int32)(unsafe.Add(a, uint32(tO))) = RY + 1
sT:
	RZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < RZ {
		goto hg
	}
	R0 = RZ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = R0
	if R0 != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
hg:
	R1 = 2
	R2 = b
	iZ = tO
	goto sQ
sR:
	R9 = 0
	dT = Fn10899(m, gr, R9, R9)
	a = m.M
	if dT == 0 {
		gs = 0
		cD = gr
		cE = gs
		cF = gs
		cG = R8
		cH = gs
		cI = f
		cJ = gs
		cK = gs
		cL = gs
		cM = d
		goto q
	}
	Sa = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < Sa {
		goto hh
	}
	Sb = Sa + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = Sb
	if Sb != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
hh:
	asZ = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(asZ)+uint32(_consts[25])))
	as0 = *(*int32)(unsafe.Add(a, uint32(c)))
	Sd = *(*int32)(unsafe.Add(a, uint32(as0)+76))
	if Sd == 0 {
		goto sU
	}
	as1 = m.T0[Sd].(func(*base.Module, int32, int32, int32) int32)(m, l0, Sc, dT)
	a = m.M
	Se = as1
sV:
	Sf = 0
	if Sf <= Se {
		goto sN
	}
	Sg = Sf
	Sh = dT
	goto sM
sU:
	as2 = m.Env.PyObject_SetAttr(m, l0, Sc, dT)
	a = m.M
	Se = as2
	goto sV
sO:
	as5 = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(as5)+uint32(_consts[66])))
	as6 = *(*int32)(unsafe.Add(a, uint32(c)))
	Sl = *(*int32)(unsafe.Add(a, uint32(as6)+76))
	if Sl == 0 {
		goto sW
	}
	as7 = m.T0[Sl].(func(*base.Module, int32, int32, int32) int32)(m, l0, Sk, dU)
	a = m.M
	Sm = as7
sX:
	Sn = 0
	if Sn <= Sm {
		goto sY
	}
	SP = 693
	SQ = Sn
	SR = dU
	goto dI
sW:
	as8 = m.Env.PyObject_SetAttr(m, l0, Sk, dU)
	a = m.M
	Sm = as8
	goto sX
sY:
	So = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < So {
		k = f
		goto b
	}
	Sp = So + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = Sp
	if Sp != 0 {
		k = f
		goto b
	}
	Sq = f
	Sr = dU
	goto dJ
lP:
	atc = m.Env.PyObject_GetAttr(m, l0, St)
	a = m.M
	dV = atc
	goto lQ
lR:
	atd = m.G1
	Sv = *(*int32)(unsafe.Add(a, uint32(atd)+uint32(_consts[79])))
	ate = *(*int32)(unsafe.Add(a, uint32(c)))
	Sw = *(*int32)(unsafe.Add(a, uint32(ate)+72))
	if Sw == 0 {
		goto sZ
	}
	atf = m.T0[Sw].(func(*base.Module, int32, int32) int32)(m, l0, Sv)
	a = m.M
	mP = atf
s0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mP
	if mP == 0 {
		goto hi
	}
	ath = m.G1
	ati = *(*int32)(unsafe.Add(a, uint32(ath)+uint32(_consts[98])))
	i2 = m.Env.PyNumber_Add(m, ati, mP)
	a = m.M
	if i2 == 0 {
		goto hi
	}
	tP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Sx = *(*int32)(unsafe.Add(a, uint32(tP)))
	if 1073741823 < Sx {
		goto hj
	}
	Sy = Sx + -1
	*(*int32)(unsafe.Add(a, uint32(tP))) = Sy
	if Sy != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, tP)
	a = m.M
hj:
	Sz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Sz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i2
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	atj = m.G1
	atk = *(*int32)(unsafe.Add(a, uint32(atj)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dV
	atl = m.Env.PyObject_VectorcallMethod(m, atk, b, int32(-2147483645), Sz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = atl
	Fn10740(m, l0)
	a = m.M
	SA = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < SA {
		goto hk
	}
	SB = SA + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = SB
	if SB != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
hk:
	SC = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < SC {
		goto hl
	}
	SD = SC + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = SD
	if SD != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
hl:
	atm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if atm == 0 {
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
	atn = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	ato = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(atn))) = ato
	SE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = SE
	atp = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(atp)+uint32(_consts[59])))
	atq = *(*int32)(unsafe.Add(a, uint32(c)))
	SG = *(*int32)(unsafe.Add(a, uint32(atq)+76))
	if SG == SE {
		goto s1
	}
	atr = m.T0[SG].(func(*base.Module, int32, int32, int32) int32)(m, l0, SF, cq)
	a = m.M
	SH = atr
s2:
	if 0 <= SH {
		goto s3
	}
	mQ = 0
	Tq = mQ
	Tr = i0
	Ts = mQ
	Tt = k
	Tu = mQ
	Tv = mQ
	Tw = cq
	goto dD
sZ:
	atg = m.Env.PyObject_GetAttr(m, l0, Sv)
	a = m.M
	mP = atg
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
	ats = m.Env.PyObject_SetAttr(m, l0, SF, cq)
	a = m.M
	SH = ats
	goto s2
s3:
	SI = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < SI {
		goto hm
	}
	SJ = SI + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = SJ
	if SJ != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
hm:
	SK = 0
	SL = m.G5
	SM = *(*int32)(unsafe.Add(a, uint32(SL)))
	if 1073741823 < SM {
		cs = SL
		ct = k
		cu = SK
		goto r
	}
	SN = m.G5
	*(*int32)(unsafe.Add(a, uint32(SN))) = SM + 1
	cs = SN
	ct = k
	cu = SK
	goto r
lK:
	TR = 672
	bK = 0
	atF = m.Env.PyObject_Size(m, e)
	a = m.M
	switch atF + 1 {
	case 0:
		y = b
		o = bK
		p = bK
		q = kZ
		A = TR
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
	at8 = m.G1
	at9 = *(*int32)(unsafe.Add(a, uint32(at8)+uint32(_consts[108])))
	aua = m.Env.PyObject_RichCompare(m, e, at9, int32(2))
	a = m.M
	Ud = Fn10918(m, aua)
	a = m.M
	if mZ <= Ud {
		goto s6
	}
	nb = 676
	nc = mZ
	goto T
lL:
	aty = m.Env.PyObject_SetAttr(m, l0, TG, dW)
	a = m.M
	TI = aty
	goto lM
lN:
	TJ = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < TJ {
		goto hn
	}
	TK = TJ + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = TK
	if TK != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
hn:
	TL = 671
	atz = m.G1
	atA = *(*int32)(unsafe.Add(a, uint32(atz)+uint32(_consts[109])))
	dY = Fn10757(m, atA)
	a = m.M
	if dY == 0 {
		uy = TL
		goto aS
	}
	atB = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(atB)+uint32(_consts[66])))
	atC = *(*int32)(unsafe.Add(a, uint32(c)))
	TN = *(*int32)(unsafe.Add(a, uint32(atC)+76))
	if TN == 0 {
		goto s7
	}
	atD = m.T0[TN].(func(*base.Module, int32, int32, int32) int32)(m, l0, TM, dY)
	a = m.M
	TO = atD
s8:
	if 0 <= TO {
		goto s9
	}
	dZ = 0
	bP = b
	bQ = dY
	bR = dZ
	bS = dZ
	bT = TL
	bU = dZ
	bV = dZ
	bW = dZ
	bX = dZ
	bY = dZ
	bZ = e
	b0 = d
	goto n
s7:
	atE = m.Env.PyObject_SetAttr(m, l0, TM, dY)
	a = m.M
	TO = atE
	goto s8
s9:
	TP = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < TP {
		goto o
	}
	TQ = TP + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = TQ
	if TQ == 0 {
		na = dY
		goto U
	}
	goto o
s4:
	TS = 0
	je = Fn10899(m, e, 1, TS)
	a = m.M
	if je == TS {
		ef = TR
		eg = e
		goto u
	}
	TT = *(*int32)(unsafe.Add(a, uint32(je)))
	atG = m.G1
	atH = *(*int32)(unsafe.Add(a, uint32(atG)+uint32(_consts[110])))
	if 1073741823 < TT {
		goto ho
	}
	TU = TT + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = TU
	if TU != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
ho:
	if je != atH {
		goto s5
	}
	mW = 0
	TV = 673
	d0 = Fn10899(m, e, mW, mW)
	a = m.M
	if d0 == mW {
		Wa = TV
		Wb = mW
		goto ds
	}
	atI = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(atI)+uint32(_consts[25])))
	atJ = *(*int32)(unsafe.Add(a, uint32(c)))
	TX = *(*int32)(unsafe.Add(a, uint32(atJ)+76))
	if TX == 0 {
		goto ta
	}
	atK = m.T0[TX].(func(*base.Module, int32, int32, int32) int32)(m, l0, TW, d0)
	a = m.M
	TY = atK
tb:
	if 0 <= TY {
		goto tc
	}
	d1 = 0
	bP = b
	bQ = d0
	bR = d1
	bS = d1
	bT = TV
	bU = d1
	bV = d1
	bW = d1
	bX = d1
	bY = d1
	bZ = e
	b0 = d
	goto n
ta:
	atL = m.Env.PyObject_SetAttr(m, l0, TW, d0)
	a = m.M
	TY = atL
	goto tb
tc:
	TZ = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < TZ {
		goto hp
	}
	T1 = TZ + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = T1
	if T1 != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
hp:
	T2 = 674
	atM = m.G1
	atN = *(*int32)(unsafe.Add(a, uint32(atM)+uint32(_consts[109])))
	d2 = Fn10757(m, atN)
	a = m.M
	if d2 == 0 {
		uy = T2
		goto aS
	}
	atO = m.G1
	T3 = *(*int32)(unsafe.Add(a, uint32(atO)+uint32(_consts[66])))
	atP = *(*int32)(unsafe.Add(a, uint32(c)))
	T4 = *(*int32)(unsafe.Add(a, uint32(atP)+76))
	if T4 == 0 {
		goto td
	}
	atQ = m.T0[T4].(func(*base.Module, int32, int32, int32) int32)(m, l0, T3, d2)
	a = m.M
	T5 = atQ
te:
	if 0 <= T5 {
		goto tf
	}
	d3 = 0
	bP = b
	bQ = d2
	bR = d3
	bS = d3
	bT = T2
	bU = d3
	bV = d3
	bW = d3
	bX = d3
	bY = d3
	bZ = e
	b0 = d
	goto n
td:
	atR = m.Env.PyObject_SetAttr(m, l0, T3, d2)
	a = m.M
	T5 = atR
	goto te
tf:
	T6 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < T6 {
		goto hq
	}
	T7 = T6 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = T7
	if T7 != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
hq:
	T8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < T8 {
		goto tg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T8 + 1
tg:
	mX = 0
	T9 = Fn10899(m, e, mX, mX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T9
	if T9 == mX {
		goto aT
	}
	atS = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(atS)+uint32(_consts[79])))
	atT = *(*int32)(unsafe.Add(a, uint32(c)))
	Ub = *(*int32)(unsafe.Add(a, uint32(atT)+72))
	if Ub == 0 {
		goto th
	}
	atU = m.T0[Ub].(func(*base.Module, int32, int32) int32)(m, l0, Ua)
	a = m.M
	ay = atU
ti:
	if ay == 0 {
		goto aT
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	atW = m.G26
	if t0 != atW {
		goto tj
	}
	Uc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Uc {
		goto tk
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = Uc + 1
tk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	goto dv
th:
	atV = m.Env.PyObject_GetAttr(m, l0, Ua)
	a = m.M
	ay = atV
	goto ti
tj:
	atX = m.G24
	if t0 != atX {
		goto tl
	}
	atY = m.G24
	atZ = *(*int32)(unsafe.Add(a, uint32(atY)+44))
	at0 = m.T0[atZ].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	mY = at0
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mY
	if mY != 0 {
		goto dv
	}
	jf = 0
	V4 = ay
	V5 = jf
	V6 = jf
	V7 = jf
	V8 = jf
	V9 = jf
	goto dt
tl:
	at1 = m.G25
	if t0 == at1 {
		at2 = m.G25
		at3 = *(*int32)(unsafe.Add(a, uint32(at2)+44))
		at4 = m.T0[at3].(func(*base.Module, int32) int32)(m, ay)
		a = m.M
		mY = at4
		goto hr
	}
	at5 = m.G1
	at6 = *(*int32)(unsafe.Add(a, uint32(at5)+uint32(_consts[93])))
	at7 = m.Env.PyObject_Format(m, ay, at6)
	a = m.M
	mY = at7
	goto hr
s6:
	aub = m.G1
	auc = *(*int32)(unsafe.Add(a, uint32(aub)+uint32(_consts[111])))
	az = Fn10757(m, auc)
	a = m.M
	if Ud == 0 {
		goto tm
	}
	Ue = 677
	if az == 0 {
		nb = Ue
		nc = mZ
		goto T
	}
	aud = m.G1
	Uf = *(*int32)(unsafe.Add(a, uint32(aud)+uint32(_consts[66])))
	aue = *(*int32)(unsafe.Add(a, uint32(c)))
	Ug = *(*int32)(unsafe.Add(a, uint32(aue)+76))
	if Ug == 0 {
		goto tn
	}
	auf = m.T0[Ug].(func(*base.Module, int32, int32, int32) int32)(m, l0, Uf, az)
	a = m.M
	Uh = auf
to:
	if Uh < 0 {
		VI = Ue
		goto dA
	}
	Ui = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Ui {
		goto hs
	}
	Uj = Ui + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Uj
	if Uj != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
hs:
	Uk = 678
	auh = m.G1
	aui = *(*int32)(unsafe.Add(a, uint32(auh)+uint32(_consts[28])))
	d4 = Fn10757(m, aui)
	a = m.M
	if d4 == 0 {
		uy = Uk
		goto aS
	}
	auj = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(auj)+uint32(_consts[25])))
	auk = *(*int32)(unsafe.Add(a, uint32(c)))
	Um = *(*int32)(unsafe.Add(a, uint32(auk)+76))
	if Um == 0 {
		goto tp
	}
	aul = m.T0[Um].(func(*base.Module, int32, int32, int32) int32)(m, l0, Ul, d4)
	a = m.M
	Un = aul
tq:
	if 0 <= Un {
		goto tr
	}
	jg = 0
	nI = d4
	nJ = jg
	nK = Uk
	nL = jg
	nM = jg
	nN = jg
	nO = jg
	nP = e
	goto Q
tm:
	Ux = 681
	if az != 0 {
		goto ts
	}
	Uy = 0
	aam = Uy
	aan = Ux
	aao = Uy
	aap = mZ
	aaq = e
	goto bO
tn:
	aug = m.Env.PyObject_SetAttr(m, l0, Uf, az)
	a = m.M
	Uh = aug
	goto to
tp:
	aum = m.Env.PyObject_SetAttr(m, l0, Ul, d4)
	a = m.M
	Un = aum
	goto tq
tr:
	Uo = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Uo {
		goto ht
	}
	Up = Uo + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Up
	if Up != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
ht:
	Uq = 0
	Ur = 679
	d5 = m.Env.PyList_New(m, Uq)
	a = m.M
	if d5 == 0 {
		bL = 0
		y = b
		o = bL
		p = bL
		q = bL
		A = Ur
		r = bL
		B = bL
		s = bL
		t = bL
		u = bL
		C = e
		D = Uq
		E = bL
		F = d
		goto c
	}
	aun = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(aun)+uint32(_consts[59])))
	auo = *(*int32)(unsafe.Add(a, uint32(c)))
	Ut = *(*int32)(unsafe.Add(a, uint32(auo)+76))
	if Ut == 0 {
		goto tt
	}
	aup = m.T0[Ut].(func(*base.Module, int32, int32, int32) int32)(m, l0, Us, d5)
	a = m.M
	Uu = aup
tu:
	if Uu < 0 {
		VV = Ur
		VW = d5
		goto du
	}
	Uv = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < Uv {
		goto o
	}
	Uw = Uv + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = Uw
	if Uw == 0 {
		na = d5
		goto U
	}
	goto o
tt:
	auq = m.Env.PyObject_SetAttr(m, l0, Us, d5)
	a = m.M
	Uu = auq
	goto tu
ts:
	aur = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(aur)+uint32(_consts[66])))
	aus = *(*int32)(unsafe.Add(a, uint32(c)))
	UA = *(*int32)(unsafe.Add(a, uint32(aus)+76))
	if UA == 0 {
		goto tv
	}
	aut = m.T0[UA].(func(*base.Module, int32, int32, int32) int32)(m, l0, Uz, az)
	a = m.M
	UB = aut
tw:
	if UB < 0 {
		VI = Ux
		goto dA
	}
	UC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < UC {
		goto hu
	}
	UD = UC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = UD
	if UD != 0 {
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
	auu = m.Env.PyObject_SetAttr(m, l0, Uz, az)
	a = m.M
	UB = auu
	goto tw
tx:
	auv = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(auv)+uint32(_consts[55])))
	UE = *(*int32)(unsafe.Add(a, uint32(t2)))
	if 1073741823 < UE {
		t3 = t2
		goto ty
	}
	*(*int32)(unsafe.Add(a, uint32(t2))) = UE + 1
	auw = m.G1
	aux = *(*int32)(unsafe.Add(a, uint32(auw)+uint32(_consts[55])))
	t3 = aux
ty:
	UF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	auy = m.G28
	if UF == auy {
		goto tz
	}
	auz = m.G29
	if UF != auz {
		goto tA
	}
tz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	UG = 0
	UH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < UH {
		t5 = UG
		m1 = UG
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = UH + 1
	UI = 0
	t5 = UI
	m1 = UI
hw:
	UK = 0
	t6 = t5
	t7 = UK
	t8 = t3
	t9 = UK
	d7 = t6
	m2 = t7
	z = t8
	m3 = t9
tB:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if m1 != 0 {
		goto tC
	}
	auB = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	auC = m.G28
	UL = *(*int32)(unsafe.Add(a, uint32(jh)+8))
	if auB != auC {
		goto tD
	}
	if UL <= d7 {
		goto ai
	}
	auD = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	ua = *(*int32)(unsafe.Add(a, uint32(auD+d7<<2)))
	UM = *(*int32)(unsafe.Add(a, uint32(ua)))
	if UM < 1073741824 {
		UO = UM
		uc = ua
		goto hx
	}
	ud = ua
hy:
	U1 = d7 + 1
	gw = ud
tE:
	Fn10740(m, m3)
	a = m.M
	U2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U2 {
		goto tF
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U2 + 1
tF:
	Fn10740(m, m2)
	a = m.M
	uf = 0
	auL = m.G1
	auM = *(*int32)(unsafe.Add(a, uint32(auL)+uint32(_consts[56])))
	jj = Fn10957(m, z, auM)
	a = m.M
	if jj != 0 {
		goto tG
	}
	jk = 0
	VA = z
	VB = jk
	VC = jk
	VD = jk
	VE = jk
	VF = jk
tH:
	VG = 0
	jo = VA
	jp = VG
	jq = aE
	jr = VB
	js = m0
	jt = VC
	ju = uf
	jv = VD
	jw = VE
	jx = VF
	jy = VG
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
	auA = *(*int32)(unsafe.Add(a, uint32(t4)+4))
	UJ = *(*int32)(unsafe.Add(a, uint32(auA)+112))
	if UJ == 0 {
		goto hz
	}
	t5 = -1
	m1 = UJ
	goto hw
hA:
	VA = jj
	VB = Vv
	VC = Vw
	VD = Vx
	VE = Vy
	VF = Vz
	goto tH
hB:
	jn = 0
	Vv = jn
	Vw = jn
	Vx = jn
	Vy = jn
	Vz = jn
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
	UR = *(*int32)(unsafe.Add(a, uint32(ue)))
	if 1073741823 < UR {
		goto hC
	}
	US = UR + -1
	*(*int32)(unsafe.Add(a, uint32(ue))) = US
	if US != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, ue)
	a = m.M
hC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	UT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < UT {
		goto hD
	}
	UU = UT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = UU
	if UU != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
hD:
	Fn10740(m, m2)
	a = m.M
	Fn10740(m, m3)
	a = m.M
	auH = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(auH)+uint32(_consts[59])))
	auI = *(*int32)(unsafe.Add(a, uint32(c)))
	UW = *(*int32)(unsafe.Add(a, uint32(auI)+76))
	if UW == 0 {
		goto tJ
	}
	auJ = m.T0[UW].(func(*base.Module, int32, int32, int32) int32)(m, l0, UV, aE)
	a = m.M
	UX = auJ
tK:
	UY = 0
	if UY <= UX {
		goto tL
	}
	m4 = 0
	aax = aE
	aay = m4
	aaz = 682
	aaA = m4
	aaB = UY
	aaC = m4
	aaD = m4
	aaE = e
	goto bM
tC:
	UP = m.T0[m1].(func(*base.Module, int32) int32)(m, jh)
	a = m.M
	if UP != 0 {
		U1 = d7
		gw = UP
		goto tE
	}
	UQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if UQ == 0 {
		goto ai
	}
	auE = m.G18
	auF = *(*int32)(unsafe.Add(a, uint32(auE)))
	auG = Fn10795(m, UQ, auF)
	a = m.M
	if auG != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(uc))) = UO + 1
	ud = uc
	goto hy
tD:
	if UL <= d7 {
		goto ai
	}
	ub = *(*int32)(unsafe.Add(a, uint32(jh+d7<<2+16)))
	UN = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < UN {
		ud = ub
		goto hy
	}
	UO = UN
	uc = ub
	goto hx
tM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
tJ:
	auK = m.Env.PyObject_SetAttr(m, l0, UV, aE)
	a = m.M
	UX = auK
	goto tK
tL:
	UZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < UZ {
		goto o
	}
	U0 = UZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = U0
	if U0 != 0 {
		goto o
	}
	na = aE
	goto U
tG:
	U3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U3 {
		goto hE
	}
	U4 = U3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = U4
	if U4 != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	U5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U5 {
		goto tN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U5 + 1
tN:
	auN = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(auN)+uint32(_consts[79])))
	auO = *(*int32)(unsafe.Add(a, uint32(c)))
	U7 = *(*int32)(unsafe.Add(a, uint32(auO)+72))
	if U7 == 0 {
		goto tO
	}
	auP = m.T0[U7].(func(*base.Module, int32, int32) int32)(m, l0, U6)
	a = m.M
	ao = auP
tP:
	if ao == 0 {
		goto hB
	}
	ug = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	auR = m.G26
	if ug != auR {
		goto tQ
	}
	U8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if U8 <= 1073741823 {
		goto tR
	}
	aG = ao
bm:
	ui = *(*int32)(unsafe.Add(a, uint32(z)+4))
	au4 = m.G26
	if ui != au4 {
		goto tS
	}
	Vb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Vb {
		bM = z
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Vb + 1
	bM = z
hF:
	avg = m.G1
	avh = *(*int32)(unsafe.Add(a, uint32(avg)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = avh
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	Vc = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	avi = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	avj = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	Vd = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	Ve = 25
	Vf = 31
	Vg = 2
	Vh = 7
	jm = Fn10952(m, b, 3, avi+avj+1, Vd<<(uint(Ve)%32)>>(uint(Vf)%32)+int32(uint32(Vd)>>(uint(Vg)%32))&Vh|(Vc<<(uint(Ve)%32)>>(uint(Vf)%32)+int32(uint32(Vc)>>(uint(Vg)%32))&Vh))
	a = m.M
	if jm != 0 {
		goto tT
	}
	m9 = 0
	Vi = bM
	Vj = m9
	Vk = m9
	Vl = m9
	Vm = m9
	Vn = aG
tU:
	jo = jj
	jp = Vi
	jq = aE
	jr = Vj
	js = m0
	jt = Vk
	ju = uf
	jv = Vl
	jw = Vm
	jx = Vn
	jy = 0
	jz = e
	jA = z
	jB = gw
	goto M
tO:
	auQ = m.Env.PyObject_GetAttr(m, l0, U6)
	a = m.M
	ao = auQ
	goto tP
tT:
	Vo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Vo {
		goto hG
	}
	Vp = Vo + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Vp
	if Vp != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
hG:
	Vq = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Vq {
		goto hH
	}
	Vr = Vq + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Vr
	if Vr != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gw
	avk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = avk
	avl = m.G1
	avm = *(*int32)(unsafe.Add(a, uint32(avl)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jm
	Vs = 0
	uj = m.Env.PyObject_VectorcallMethod(m, avm, b+28, int32(-2147483645), Vs)
	a = m.M
	avn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10740(m, avn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Vs
	Vt = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < Vt {
		goto hI
	}
	Vu = Vt + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = Vu
	if Vu != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
hI:
	if uj == 0 {
		goto hB
	}
	avo = Fn10915(m, aE, uj)
	a = m.M
	if avo == 0 {
		t6 = U1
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
	Va = uh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Va
	if Va != 0 {
		aG = m6
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aG = m6
	goto bm
tQ:
	auS = m.G24
	if ug != auS {
		goto tV
	}
	auT = m.G24
	auU = *(*int32)(unsafe.Add(a, uint32(auT)+44))
	auV = m.T0[auU].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	m5 = auV
hK:
	if m5 != 0 {
		goto tW
	}
	jl = 0
	Vi = ao
	Vj = jl
	Vk = jl
	Vl = jl
	Vm = jl
	Vn = jl
	goto tU
tR:
	U9 = U8 + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = U9
	uh = U9
	m6 = ao
	goto hJ
tV:
	auW = m.G25
	if ug == auW {
		auX = m.G25
		auY = *(*int32)(unsafe.Add(a, uint32(auX)+44))
		auZ = m.T0[auY].(func(*base.Module, int32) int32)(m, ao)
		a = m.M
		m5 = auZ
		goto hK
	}
	au0 = m.G1
	au1 = *(*int32)(unsafe.Add(a, uint32(au0)+uint32(_consts[93])))
	au2 = m.Env.PyObject_Format(m, ao, au1)
	a = m.M
	m5 = au2
	goto hK
tW:
	au3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	uh = au3
	m6 = m5
	goto hJ
tS:
	au5 = m.G24
	if ui != au5 {
		goto tX
	}
	au6 = m.G24
	au7 = *(*int32)(unsafe.Add(a, uint32(au6)+44))
	au8 = m.T0[au7].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	m7 = au8
hL:
	if m7 != 0 {
		bM = m7
		goto hF
	}
	m8 = 0
	Vv = m8
	Vw = m8
	Vx = m8
	Vy = m8
	Vz = aG
	goto hA
tX:
	au9 = m.G25
	if ui == au9 {
		ava = m.G25
		avb = *(*int32)(unsafe.Add(a, uint32(ava)+44))
		avc = m.T0[avb].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		m7 = avc
		goto hL
	}
	avd = m.G1
	ave = *(*int32)(unsafe.Add(a, uint32(avd)+uint32(_consts[93])))
	avf = m.Env.PyObject_Format(m, z, ave)
	a = m.M
	m7 = avf
	goto hL
lJ:
	avu = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(avu))) = uu
	avv = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(avv)+uint32(_consts[59])))
	avw = *(*int32)(unsafe.Add(a, uint32(c)))
	VT = *(*int32)(unsafe.Add(a, uint32(avw)+76))
	if VT == 0 {
		goto tY
	}
	avx = m.T0[VT].(func(*base.Module, int32, int32, int32) int32)(m, l0, VS, cr)
	a = m.M
	VU = avx
tZ:
	if 0 <= VU {
		goto lI
	}
	VV = ux
	VW = cr
	goto du
tY:
	avy = m.Env.PyObject_SetAttr(m, l0, VS, cr)
	a = m.M
	VU = avy
	goto tZ
t0:
	gG = 651
	gH = np
	goto z
hM:
	Y1 = 0
	y = b
	o = YT
	p = YU
	q = YV
	A = YW
	r = YX
	B = Y1
	s = YY
	t = YZ
	u = Y0
	C = Y1
	D = cw
	E = n
	F = d
	goto c
hN:
	vd = 0
	YT = YO
	YU = vd
	YV = YP
	YW = YQ
	YX = YR
	YY = YS
	YZ = vd
	Y0 = vd
	goto hM
S:
	Xk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Xk {
		goto hO
	}
	Xl = Xk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Xl
	if Xl != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
hO:
	bN = 0
	avF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	switch avF + 1 {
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
	XE = 0
	bO = m.Env.PyList_New(m, XE)
	a = m.M
	if bO != 0 {
		goto t2
	}
	gB = 0
	Yy = gB
	Yz = gB
	YA = gB
	YB = gB
	YC = gB
	YD = gB
	YE = XE
t3:
	uW = Yy
	uX = Yz
	uY = YA
	uZ = YB
	u0 = YC
	u1 = YD
	u2 = 0
	u3 = YE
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
	YJ = 0
	ZL = bO
	ZM = u4
	ZN = u5
	ZO = u6
	ZP = 661
	ZQ = u7
	ZR = YJ
	ZS = u8
	ZT = u9
	ZU = va
	ZV = vb
	ZW = YJ
	ZX = cw
	ZY = n
	ZZ = vc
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
	Xj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Xj == 0 {
		goto S
	}
	avC = m.G18
	avD = *(*int32)(unsafe.Add(a, uint32(avC)))
	avE = Fn10795(m, Xj, avD)
	a = m.M
	if avE != 0 {
		goto t4
	}
	uG = 0
	YO = aA
	YP = uG
	YQ = Dz
	YR = uG
	YS = uG
	goto hN
dg:
	*(*int32)(unsafe.Add(a, uint32(uE))) = Xi + 1
	nd = uE
	goto dh
lB:
	if Xf <= cv {
		goto S
	}
	uD = *(*int32)(unsafe.Add(a, uint32(aA+16+cv<<2)))
	Xh = *(*int32)(unsafe.Add(a, uint32(uD)))
	if 1073741823 < Xh {
		nd = uD
		goto dh
	}
	uE = uD
	Xi = Xh
	goto dg
t4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
hR:
	YN = 0
	YO = YK
	YP = YN
	YQ = YL
	YR = YN
	YS = YM
	goto hN
aj:
	gE = 0
	YT = gE
	YU = gE
	YV = gE
	YW = nl
	YX = gE
	YY = nm
	YZ = gE
	Y0 = gE
	goto hM
hS:
	nk = 0
	uW = n
	uX = nk
	uY = nk
	uZ = nk
	u0 = nk
	u1 = YH
	u2 = YI
	u3 = a9
	goto hP
hT:
	nj = 0
	u4 = YF
	u5 = n
	u6 = nj
	u7 = nj
	u8 = nj
	u9 = nj
	va = aF
	vb = YG
	vc = a9
	goto hQ
hU:
	Yy = n
	Yz = Yu
	YA = Yv
	YB = Yw
	YC = 0
	YD = Yx
	YE = a9
	goto t3
F:
	Yq = m.G5
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq)))
	if 1073741823 < Yr {
		Yt = Yq
		goto t5
	}
	Ys = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ys))) = Yr + 1
	Yt = Ys
t5:
	nV = b
	nW = Yt
	nX = 0
	nY = 0
	nZ = cw
	n0 = n
	n1 = d
	goto bw
hV:
	m.Env.X_Py_Dealloc(m, Yp)
	a = m.M
	goto F
t1:
	avG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(avG)))
	Xm = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Xm {
		goto t6
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = Xm + 1
t6:
	avH = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(avH)+uint32(_consts[25])))
	avI = *(*int32)(unsafe.Add(a, uint32(c)))
	Xo = *(*int32)(unsafe.Add(a, uint32(avI)+76))
	if Xo == 0 {
		goto t7
	}
	avJ = m.T0[Xo].(func(*base.Module, int32, int32, int32) int32)(m, l0, Xn, cx)
	a = m.M
	Xp = avJ
t8:
	Xq = 0
	if Xq <= Xp {
		goto t9
	}
	YK = cx
	YL = 655
	YM = Xq
	goto hR
t7:
	avK = m.Env.PyObject_SetAttr(m, l0, Xn, cx)
	a = m.M
	Xp = avK
	goto t8
t9:
	Xr = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Xr {
		goto hW
	}
	Xs = Xr + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = Xs
	if Xs != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
hW:
	avL = m.G1
	Xt = *(*int32)(unsafe.Add(a, uint32(avL)+uint32(_consts[25])))
	avM = *(*int32)(unsafe.Add(a, uint32(c)))
	Xu = *(*int32)(unsafe.Add(a, uint32(avM)+72))
	if Xu == 0 {
		goto ua
	}
	avN = m.T0[Xu].(func(*base.Module, int32, int32) int32)(m, l0, Xt)
	a = m.M
	cy = avN
ub:
	Xv = 657
	if cy != 0 {
		goto uc
	}
	nl = Xv
	nm = 0
	goto aj
ua:
	avO = m.Env.PyObject_GetAttr(m, l0, Xt)
	a = m.M
	cy = avO
	goto ub
uc:
	avP = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(avP)+uint32(_consts[112])))
	avQ = *(*int32)(unsafe.Add(a, uint32(c)))
	Xx = *(*int32)(unsafe.Add(a, uint32(avQ)+76))
	if Xx == 0 {
		goto ud
	}
	avR = m.T0[Xx].(func(*base.Module, int32, int32, int32) int32)(m, l0, Xw, cy)
	a = m.M
	Xy = avR
ue:
	if 0 <= Xy {
		goto uf
	}
	cz = 0
	y = b
	o = cy
	p = cz
	q = cz
	A = Xv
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
	avS = m.Env.PyObject_SetAttr(m, l0, Xw, cy)
	a = m.M
	Xy = avS
	goto ue
uf:
	Xz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < Xz {
		goto hX
	}
	XA = Xz + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = XA
	if XA != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
hX:
	XB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < XB {
		goto ug
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = XB + 1
ug:
	uH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uH
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	avT = m.G1
	avU = *(*int32)(unsafe.Add(a, uint32(avT)+uint32(_consts[48])))
	ne = m.Env.PyObject_VectorcallMethod(m, avU, b, int32(-2147483647), uH)
	a = m.M
	Fn10740(m, l0)
	a = m.M
	if ne == 0 {
		nl = 659
		nm = uH
		goto aj
	}
	XC = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < XC {
		goto F
	}
	XD = XC + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = XD
	if XD == 0 {
		Yp = ne
		goto hV
	}
	goto F
t2:
	XF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < XF {
		goto uh
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = XF + 1
uh:
	XG = 0
	uI = XG
	uJ = XG
	XH = -1
ui:
	XI = XH + 1
	avV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if avV <= XI {
		goto uj
	}
	avW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(avW+uJ)))
	XJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < XJ {
		goto uk
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = XJ + 1
uk:
	Fn10740(m, uI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	XK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < XK {
		goto ul
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = XK + 1
ul:
	avX = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(avX)+uint32(_consts[79])))
	avY = *(*int32)(unsafe.Add(a, uint32(c)))
	XM = *(*int32)(unsafe.Add(a, uint32(avY)+72))
	if XM == 0 {
		goto um
	}
	avZ = m.T0[XM].(func(*base.Module, int32, int32) int32)(m, l0, XL)
	a = m.M
	ap = avZ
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
	Ya = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Ya {
		goto hY
	}
	Yb = Ya + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Yb
	if Yb != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
hY:
	Fn10740(m, uI)
	a = m.M
	awD = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(awD)+uint32(_consts[59])))
	awE = *(*int32)(unsafe.Add(a, uint32(c)))
	Yd = *(*int32)(unsafe.Add(a, uint32(awE)+76))
	if Yd == 0 {
		goto up
	}
	awF = m.T0[Yd].(func(*base.Module, int32, int32, int32) int32)(m, l0, Yc, bO)
	a = m.M
	Ye = awF
uq:
	Yf = 0
	if Yf <= Ye {
		goto ur
	}
	YK = bO
	YL = 661
	YM = Yf
	goto hR
um:
	av0 = m.Env.PyObject_GetAttr(m, l0, XL)
	a = m.M
	ap = av0
	goto un
uo:
	uL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	av1 = m.G26
	if uL != av1 {
		goto us
	}
	XN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if XN <= 1073741823 {
		goto ut
	}
	aF = ap
bn:
	awe = m.G1
	awf = *(*int32)(unsafe.Add(a, uint32(awe)+uint32(_consts[113])))
	gC = Fn10757(m, awf)
	a = m.M
	if gC == 0 {
		YH = aF
		YI = uK
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9
	nh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nh
	XQ = Fn10758(m, gC, b+32, -2147483647, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = XQ
	if XQ == nh {
		YF = gC
		YG = nh
		goto hT
	}
	XR = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < XR {
		goto hZ
	}
	XS = XR + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = XS
	if XS != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
hZ:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uN = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	awg = m.G26
	if uN != awg {
		goto uu
	}
	XT = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < XT {
		cA = d9
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = XT + 1
	awh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jH = awh
bo:
	if jH != 0 {
		cA = jH
		goto h0
	}
	uO = 0
	Yu = uO
	Yv = uO
	Yw = uO
	Yx = aF
	goto hU
h1:
	if 1073741823 < uM {
		aF = ng
		goto bn
	}
	XP = uM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = XP
	if XP != 0 {
		aF = ng
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aF = ng
	goto bn
us:
	av2 = m.G24
	if uL != av2 {
		goto uv
	}
	av3 = m.G24
	av4 = *(*int32)(unsafe.Add(a, uint32(av3)+44))
	av5 = m.T0[av4].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	nf = av5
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
	XO = XN + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = XO
	uM = XO
	ng = ap
	goto h1
uv:
	av6 = m.G25
	if uL == av6 {
		av7 = m.G25
		av8 = *(*int32)(unsafe.Add(a, uint32(av7)+44))
		av9 = m.T0[av8].(func(*base.Module, int32) int32)(m, ap)
		a = m.M
		nf = av9
		goto h2
	}
	awa = m.G1
	awb = *(*int32)(unsafe.Add(a, uint32(awa)+uint32(_consts[93])))
	awc = m.Env.PyObject_Format(m, ap, awb)
	a = m.M
	nf = awc
	goto h2
uw:
	awd = *(*int32)(unsafe.Add(a, uint32(ap)))
	uM = awd
	ng = nf
	goto h1
h0:
	uP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	XU = *(*int32)(unsafe.Add(a, uint32(uP)))
	if 1073741823 < XU {
		goto h3
	}
	XV = XU + -1
	*(*int32)(unsafe.Add(a, uint32(uP))) = XV
	if XV != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, uP)
	a = m.M
h3:
	uQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uQ
	awt = m.G1
	awu = *(*int32)(unsafe.Add(a, uint32(awt)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = awu
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	XW = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA
	awv = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aww = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	XX = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	XY = 25
	XZ = 31
	X0 = 2
	X1 = 7
	X2 = Fn10952(m, b, 3, awv+aww+1, XX<<(uint(XY)%32)>>(uint(XZ)%32)+int32(uint32(XX)>>(uint(X0)%32))&X1|(XW<<(uint(XY)%32)>>(uint(XZ)%32)+int32(uint32(XW)>>(uint(X0)%32))&X1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X2
	if X2 == uQ {
		YF = cA
		YG = uQ
		goto hT
	}
	X3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < X3 {
		goto h4
	}
	X4 = X3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = X4
	if X4 != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
h4:
	X5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < X5 {
		goto h5
	}
	X6 = X5 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = X6
	if X6 != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
h5:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9
	awx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = awx
	awy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = awy
	awz = m.G1
	awA = *(*int32)(unsafe.Add(a, uint32(awz)+uint32(_consts[54])))
	X7 = 0
	uR = m.Env.PyObject_VectorcallMethod(m, awA, b+28, int32(-2147483645), X7)
	a = m.M
	awB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10740(m, awB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X7
	uS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X8 = *(*int32)(unsafe.Add(a, uint32(uS)))
	if 1073741823 < X8 {
		goto h6
	}
	X9 = X8 + -1
	*(*int32)(unsafe.Add(a, uint32(uS))) = X9
	if X9 != 0 {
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
	Yu = uU
	Yv = uU
	Yw = uU
	Yx = uT
	goto hU
uu:
	awi = m.G24
	if uN == awi {
		awj = m.G24
		awk = *(*int32)(unsafe.Add(a, uint32(awj)+44))
		awl = m.T0[awk].(func(*base.Module, int32) int32)(m, d9)
		a = m.M
		jH = awl
		goto bo
	}
	awm = m.G25
	if uN == awm {
		awn = m.G25
		awo = *(*int32)(unsafe.Add(a, uint32(awn)+44))
		awp = m.T0[awo].(func(*base.Module, int32) int32)(m, d9)
		a = m.M
		jH = awp
		goto bo
	}
	awq = m.G1
	awr = *(*int32)(unsafe.Add(a, uint32(awq)+uint32(_consts[93])))
	aws = m.Env.PyObject_Format(m, d9, awr)
	a = m.M
	jH = aws
	goto bo
ux:
	awC = Fn10915(m, bO, uR)
	a = m.M
	if awC == 0 {
		uI = a9
		uJ = uJ + 4
		XH = XI
		goto ui
	}
	YH = uT
	YI = uR
	goto hS
up:
	awG = m.Env.PyObject_SetAttr(m, l0, Yc, bO)
	a = m.M
	Ye = awG
	goto uq
ur:
	Yg = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Yg {
		goto h7
	}
	Yh = Yg + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Yh
	if Yh != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
h7:
	awH = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(awH)+uint32(_consts[60])))
	awI = *(*int32)(unsafe.Add(a, uint32(c)))
	Yj = *(*int32)(unsafe.Add(a, uint32(awI)+72))
	if Yj == 0 {
		goto uy
	}
	awJ = m.T0[Yj].(func(*base.Module, int32, int32) int32)(m, l0, Yi)
	a = m.M
	gD = awJ
uz:
	if gD != 0 {
		goto uA
	}
	nl = 663
	nm = 0
	goto aj
uy:
	awK = m.Env.PyObject_GetAttr(m, l0, Yi)
	a = m.M
	gD = awK
	goto uz
uA:
	Yk = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < Yk {
		goto h8
	}
	Yl = Yk + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = Yl
	if Yl != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
h8:
	awL = m.G5
	if gD == awL {
		goto F
	}
	Ym = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Ym {
		goto uB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Ym + 1
uB:
	uV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = uV
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	awM = m.G1
	awN = *(*int32)(unsafe.Add(a, uint32(awM)+uint32(_consts[114])))
	ni = m.Env.PyObject_VectorcallMethod(m, awN, b+28, int32(-2147483647), uV)
	a = m.M
	Fn10740(m, l0)
	a = m.M
	if ni == 0 {
		nl = 664
		nm = uV
		goto aj
	}
	Yn = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < Yn {
		goto F
	}
	Yo = Yn + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = Yo
	if Yo != 0 {
		goto F
	}
	Yp = ni
	goto hV
lD:
	vg = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	vh = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	Y2 = *(*int32)(unsafe.Add(a, uint32(vh)))
	if 1073741823 < Y2 {
		goto uC
	}
	*(*int32)(unsafe.Add(a, uint32(vh))) = Y2 + 1
uC:
	Y3 = *(*int32)(unsafe.Add(a, uint32(vg)))
	if 1073741823 < Y3 {
		goto uD
	}
	*(*int32)(unsafe.Add(a, uint32(vg))) = Y3 + 1
uD:
	Y4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < Y4 {
		goto h9
	}
	Y5 = Y4 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = Y5
	if Y5 != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
h9:
	jI = vg
	vi = vh
	Y6 = 2
	Y7 = b
	goto lE
ia:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = np
	axk = m.G1
	axl = *(*int32)(unsafe.Add(a, uint32(axk)+uint32(_consts[52])))
	cC = Fn10757(m, axl)
	a = m.M
	if cC == np {
		goto bV
	}
	axm = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	axn = m.G27
	if axm == axn {
		goto uE
	}
	eb = cC
	nq = -2147483647
	nr = Xd
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	axo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = axo
	ZE = 0
	ba = Fn10758(m, eb, nr, nq, ZE)
	a = m.M
	axp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10740(m, axp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ZE
	ZF = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ZF {
		goto ib
	}
	ZG = ZF + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ZG
	if ZG != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
ib:
	if ba == 0 {
		goto bV
	}
	axq = m.G22
	if ba == axq {
		goto ic
	}
	axr = m.G21
	if ba == axr {
		goto ic
	}
	axs = m.G5
	if ba != axs {
		goto uF
	}
ic:
	axt = m.G22
	ZI = base.B2i32(ba == axt)
uG:
	ZJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ZJ {
		goto id
	}
	ZK = ZJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ZK
	if ZK != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
id:
	if ZI != 0 {
		cv = ve
		cw = aH
		goto df
	}
	axu = Fn10959(m, n, aH)
	a = m.M
	if axu != -1 {
		cv = ve
		cw = aH
		goto df
	}
	goto t0
ie:
	axe = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(axe)+uint32(_consts[68])))
	axf = *(*int32)(unsafe.Add(a, uint32(c)))
	Zw = *(*int32)(unsafe.Add(a, uint32(axf)+76))
	if Zw == 0 {
		goto uH
	}
	axg = m.G22
	axh = m.T0[Zw].(func(*base.Module, int32, int32, int32) int32)(m, l0, Zv, axg)
	a = m.M
	Zx = axh
uI:
	Zy = 0
	if Zy <= Zx {
		goto ia
	}
	Zz = 0
	Z2 = Zz
	Z3 = 648
	Z4 = Zz
	Z5 = Zy
	goto bU
ig:
	Z2 = Zs
	Z3 = Zt
	Z4 = Zu
	Z5 = 0
	goto bU
lF:
	Za = m.Env.PyObject_IsTrue(m, ea)
	a = m.M
	if !(0 <= Za) {
		Zb = 0
		Zs = Zb
		Zt = 645
		Zu = Zb
		goto ig
	}
	awX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nn = awX
	Zc = base.B2i32(Za == 0)
	goto lG
aR:
	aw2 = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(aw2)+uint32(_consts[27])))
	aw3 = *(*int32)(unsafe.Add(a, uint32(c)))
	Zj = *(*int32)(unsafe.Add(a, uint32(aw3)+72))
	if Zj == 0 {
		goto uJ
	}
	aw4 = m.T0[Zj].(func(*base.Module, int32, int32) int32)(m, l0, Zi)
	a = m.M
	vj = aw4
uK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vj
	if vj != 0 {
		goto uL
	}
	gG = 646
	gH = jJ
	goto z
lH:
	Zg = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < Zg {
		goto ih
	}
	Zh = Zg + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = Zh
	if Zh != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aw0 = m.G1
	if aH == gF {
		goto aR
	}
	aw1 = *(*int32)(unsafe.Add(a, uint32(aw0)+uint32(_consts[29])))
	if aH != aw1 {
		goto ia
	}
	goto aR
uJ:
	aw5 = m.Env.PyObject_GetAttr(m, l0, Zi)
	a = m.M
	vj = aw5
	goto uK
uL:
	aw6 = m.G1
	aw7 = *(*int32)(unsafe.Add(a, uint32(aw6)+uint32(_consts[30])))
	jK = Fn10757(m, aw7)
	a = m.M
	if jK == 0 {
		gG = 646
		gH = jJ
		goto z
	}
	no = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Zk = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < Zk {
		goto ii
	}
	Zl = Zk + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = Zl
	if Zl != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
ii:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Zm = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < Zm {
		goto ij
	}
	Zn = Zm + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = Zn
	if Zn != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
ij:
	if no != jK {
		goto ie
	}
	aw8 = m.G1
	Zo = *(*int32)(unsafe.Add(a, uint32(aw8)+uint32(_consts[27])))
	aw9 = *(*int32)(unsafe.Add(a, uint32(c)))
	Zp = *(*int32)(unsafe.Add(a, uint32(aw9)+76))
	if Zp == 0 {
		goto uM
	}
	axa = m.G21
	axb = m.T0[Zp].(func(*base.Module, int32, int32, int32) int32)(m, l0, Zo, axa)
	a = m.M
	Zq = axb
uN:
	Zr = 0
	if Zr <= Zq {
		goto ie
	}
	Zs = 0
	Zt = 647
	Zu = Zr
	goto ig
uM:
	axc = m.G21
	axd = m.Env.PyObject_SetAttr(m, l0, Zo, axc)
	a = m.M
	Zq = axd
	goto uN
uH:
	axi = m.G22
	axj = m.Env.PyObject_SetAttr(m, l0, Zv, axi)
	a = m.M
	Zx = axj
	goto uI
uE:
	vk = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vk
	jL = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	ZA = *(*int32)(unsafe.Add(a, uint32(vk)))
	if 1073741823 < ZA {
		goto uO
	}
	*(*int32)(unsafe.Add(a, uint32(vk))) = ZA + 1
uO:
	ZB = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < ZB {
		goto uP
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = ZB + 1
uP:
	vl = 2
	ZC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ZC {
		eb = jL
		nq = vl
		nr = b
		goto bp
	}
	ZD = ZC + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ZD
	if ZD != 0 {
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
	ZH = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	if 0 <= ZH {
		ZI = ZH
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
	axB = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(axB)+uint32(_consts[68])))
	axC = *(*int32)(unsafe.Add(a, uint32(c)))
	abs = *(*int32)(unsafe.Add(a, uint32(axC)+76))
	if abs == 0 {
		goto uQ
	}
	axD = m.G22
	axE = m.T0[abs].(func(*base.Module, int32, int32, int32) int32)(m, l0, abr, axD)
	a = m.M
	abt = axE
uR:
	abu = 0
	if abu <= abt {
		goto uS
	}
	cN = 0
	cO = 602
	cP = abu
	goto t
iE:
	axz = m.G21
	axA = m.Env.PyObject_SetAttr(m, l0, abn, axz)
	a = m.M
	abp = axA
	goto iF
uQ:
	axF = m.G22
	axG = m.Env.PyObject_SetAttr(m, l0, abr, axF)
	a = m.M
	abt = axG
	goto uR
uS:
	abv = m.G5
	abw = *(*int32)(unsafe.Add(a, uint32(abv)))
	if 1073741823 < abw {
		aq = b
		ar = abv
		goto g
	}
	abx = m.G5
	*(*int32)(unsafe.Add(a, uint32(abx))) = abw + 1
	aq = b
	ar = abx
	goto g
}
