//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p63"
	"unsafe"
)

func Fn1322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, gy, b, gz, bq, br, cq, bs, gA, gB, D, bb, gC, gD, gE, bc int32
	var cr, i, cs, bt, E, ct, bd, gF, gG, gH, cu, cv, cw, gI, bu, gJ int32
	var an, cx, cy, gK, gL, gM, cz, F, cA, cB, cC, cD, cE, cF, cG, gN int32
	var bv, gO, ao, cH, cI, gP, gQ, gR, cJ, u, gS, gT, bw, bx, cK, cL int32
	var cM, cN, ap, cO, aa, cP, n, cQ, cR, cS, cT, cU, gU, gV, cV, cW int32
	var be, cX, gW, cY, by, cZ, c0, aq, gX, gY, gZ, g0, bz, c1, c2, c3 int32
	var g1, g2, g3, bf, c4, bA, c5, bB, c6, c7, ar, as, c8, c9, p, da int32
	var db, g4, bC, G, at, dc, g5, g6, dd, de, df, dg, dh, au, av, di int32
	var dj, dk, dl, dm, c, d, g7, g8, g9, ha, dn, do, dp, hb, hc, y int32
	var hd, dq, he, dr, hf, hg, v, ds, dt, hh, hi, bD, bE, du, dv, dw int32
	var dx, bF, aw, dy, dz, hj, hk, ax, dA, dB, dC, bG, dD, dE, dF, bH int32
	var dG, ay, l, hl, dH, bI, hm, hn, ho, hp, az, bJ, dI, dJ, hq, dK int32
	var hr, hs, ht, hu, hv, dL, hw, dM, hx, aA, dN, hy, dO, aB, dP, dQ int32
	var dR, hz, bK, hA, aC, dS, dT, hB, hC, hD, dU, bL, H, dV, hE, bM int32
	var hF, aD, dW, dX, hG, hH, hI, dY, I, dZ, d0, d1, d2, d3, d4, hJ int32
	var hK, z, hL, d5, hM, d6, hN, hO, s, d7, d8, hP, ab, d9, hQ, hR int32
	var ea, A, eb, ec, ed, hS, hT, ee, hU, hV, hW, hX, hY, hZ, bN, bO int32
	var ef, eg, eh, ei, bP, ej, ek, aE, aF, el, em, en, eo, ep, bQ, eq int32
	var er, es, et, eu, ev, h0, bR, h1, aG, ew, ex, h2, h3, h4, ey, w int32
	var h5, h6, bS, bT, ez, eA, eB, eC, ac, aH, eD, eE, j, eF, eG, eH int32
	var eI, eJ, h7, h8, eK, eL, bg, eM, h9, eN, bU, eO, eP, aI, ia, ib int32
	var ic, id, bV, eQ, eR, eS, ie, ig, ih, bh, eT, bW, eU, eV, eW, bX int32
	var aJ, aK, eX, eY, q, eZ, e0, ii, bY, B, aL, ij, ik, e1, e2, e3 int32
	var e4, e5, J, K, e6, e7, e8, e9, fa, fb, fc, il, fd, fe, im, in int32
	var io, x, ip, iq, bZ, b0, ff, fg, fh, fi, ad, fj, aM, fk, k, fl int32
	var fm, fn, fo, fp, ir, is, fq, fr, bi, fs, it, ft, b1, fu, fv, aN int32
	var iu, iv, iw, ix, b2, fw, fx, fy, iy, iz, iA, bj, fz, b3, fA, fB int32
	var fC, b4, aO, aP, fD, fE, r, fF, fG, iB, b5, C, aQ, fH, iC, iD int32
	var fI, fJ, fK, fL, fM, L, N, fN, fO, fP, fQ, o, t, iE, O, fR int32
	var iF, fS, fT, fU, iG, iH, iI, iJ, iK, iL, iM, iN, fV, fW, bk, fX int32
	var fY, fZ, f0, f1, f2, f3, iO, f4, f5, iP, iQ, iR, ae, af, ag, bl int32
	var bm, bn, bo, f6, f7, f8, iS, f9, ga, iT, iU, iV, b6, b7, gb, gc int32
	var gd, b8, b9, ca, cb, cc, ge, P, aR, aS, aT, aU, aV, aW, gf, gg int32
	var cd, ce, cf, cg, ch, ci, ah, ai, aj, ak, al, am, gh, gi, Q, R int32
	var S, T, U, aX, aY, aZ, a0, a1, gj, gk, a2, a3, a4, a5, cj, V int32
	var W, X, Y, Z, gl, gm, ck, cl, cm, cn, co, e, f, g, h, gn int32
	var a6, a7, a8, a9, gp, gq, gr, gs, gt, gu, bp, gv, gw, gx, ba int32
	var iW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = gE, gH, g0, g3, hX, id, ih, io, ix, iA, iK, iR, iV
	cp = 0
	gy = m.G0
	b = gy - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cp
	gz = m.G1
	iW = *(*int64)(unsafe.Add(a, uint32(gz)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iW
	if l3 == cp {
		goto B
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto b
	}
	if bq == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bd + 65834
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bd + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd + 99017
	gF = m.G26
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, bd+98397, b+176)
	a = m.M
b:
	gx = m.G1
	Fn1009(m, gx+65807, 1413, gx+2354)
	a = m.M
	ba = 0
f:
	m.G0 = b + 240
	return ba
D:
	if a8 == 0 {
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gp {
		goto p
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gq
	if gq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
p:
	if a6 == 0 {
		goto q
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gr {
		goto q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gs
	if gs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	if a7 == 0 {
		goto r
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gt {
		goto r
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gu
	if gu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bp == 0 {
		ba = a9
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gv {
		ba = a9
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gw
	if gw != 0 {
		ba = a9
		goto f
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	ba = a9
	goto f
a:
	gn = m.G1
	Fn1009(m, gn+65807, h, gn+2354)
	a = m.M
	a6 = e
	a7 = f
	a8 = g
	a9 = bt
	goto D
aO:
	cw = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[2])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bu, gJ)
	a = m.M
	if an == 0 {
		goto aP
	}
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cx {
		F = an
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cx + 1
	F = an
E:
	cA = 0
	cB = m.Env.PySequence_Contains(m, F, E)
	a = m.M
	if cA <= cB {
		goto aQ
	}
	b8 = E
	b9 = i
	ca = F
	cb = cA
	cc = 1429
F:
	ge = 0
	P = b8
	aR = b9
	aS = ca
	aT = cb
	aU = cc
	aV = ge
	aW = ge
g:
	gf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gf {
		goto G
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gg
	if gg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	cd = aS
	ce = aR
	cf = aV
	cg = aT
	ch = aU
	ci = aW
aR:
	if cd == 0 {
		Q = ce
		R = cf
		S = cg
		T = ch
		U = ci
		goto c
	}
	ah = cd
	ai = ce
	aj = cf
	ak = cg
	al = ch
	am = ci
s:
	gh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gh {
		Q = ai
		R = aj
		S = ak
		T = al
		U = am
		goto c
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gi
	if gi != 0 {
		Q = ai
		R = aj
		S = ak
		T = al
		U = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = ai
	R = aj
	S = ak
	T = al
	U = am
c:
	if U == 0 {
		a2 = Q
		a3 = R
		a4 = S
		a5 = T
		goto t
	}
	aX = Q
	aY = R
	aZ = S
	a0 = T
	a1 = U
H:
	gj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gj {
		a2 = aX
		a3 = aY
		a4 = aZ
		a5 = a0
		goto t
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gk
	if gk != 0 {
		a2 = aX
		a3 = aY
		a4 = aZ
		a5 = a0
		goto t
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	a2 = aX
	a3 = aY
	a4 = aZ
	a5 = a0
t:
	cj = 0
	if a3 == cj {
		e = cj
		f = a2
		g = a4
		h = a5
		goto a
	}
	V = cj
	W = a2
	X = a3
	Y = a4
	Z = a5
h:
	gl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gl {
		e = V
		f = W
		g = Y
		h = Z
		goto a
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gm
	if gm != 0 {
		e = V
		f = W
		g = Y
		h = Z
		goto a
	}
	ck = V
	cl = W
	cm = X
	cn = Y
	co = Z
I:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	e = ck
	f = cl
	g = cn
	h = co
	goto a
aS:
	if D == 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
u:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cs + 1
aT:
	bt = 0
	E = Fn1176(m, i, bt, bt)
	a = m.M
	if E != 0 {
		goto aO
	}
	ct = 0
	e = ct
	f = i
	g = ct
	h = 1429
	goto a
B:
	if l2 != 1 {
		goto aN
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cr {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cr + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bc
	i = bc
	goto u
C:
	bs = 0
	gA = m.G1
	gB = Fn1155(m, l3, l1+l2<<2, b+232, bs, b+228, l2, bq, gA+65834, bs)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if gB < bs {
		goto aS
	}
	if l2 != 0 {
		i = D
		goto u
	}
	if D != 0 {
		i = D
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+224))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bb + 65834
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bb + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bb + 99017
	gC = m.G26
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, bb+98397, b+208)
	a = m.M
	goto b
aM:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cq + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = br
	goto C
J:
	gd = 0
	b8 = E
	b9 = i
	ca = gd
	cb = gd
	cc = 1429
	goto F
aP:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto aW
	}
	gK = m.G8
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cy, gL)
	a = m.M
	if gM == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cz = Fn1012(m, bu)
	a = m.M
	if cz == 0 {
		goto J
	}
	F = cz
	goto E
aQ:
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cC {
		goto K
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cD
	if cD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto L
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	if cB != 1 {
		goto aX
	}
	cG = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[1])))
	bv = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[5])))
	gO = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gN, bv, gO)
	a = m.M
	if ao == 0 {
		goto aY
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		u = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cH + 1
	u = ao
M:
	gS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gT = m.G32
	if gS == gT {
		goto aZ
	}
	ap = u
	cO = b + 236
	aa = 0
	cP = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aa
	n = Fn1001(m, ap, cO, cP)
	a = m.M
	if aa == 0 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto N
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	if n == 0 {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gU = m.G16
	if cU == gU {
		goto a1
	}
	gV = m.G22
	if cU != gV {
		goto a2
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cV != 2 {
		aq = cV
		goto O
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	be = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cX {
		cY = cW
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cX + 1
	gW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cY = gW
a3:
	by = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if cZ <= 1073741823 {
		bB = by
		c6 = cZ
		c7 = be
		goto P
	}
	ar = by
	as = be
Q:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		au = ar
		av = as
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 == 0 {
		df = ar
		dg = n
		dh = as
		goto R
	}
	au = ar
	av = as
i:
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto S
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	c = au
	d = av
T:
	g7 = m.G33
	if c == g7 {
		goto U
	}
	g8 = m.G34
	if c == g8 {
		goto U
	}
	g9 = m.G5
	if c != g9 {
		goto a4
	}
U:
	ha = m.G33
	dp = base.B2i32(c == ha)
a5:
	if dp != 0 {
		goto a6
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[6])))
	y = Fn998(m, hc)
	a = m.M
	if y != 0 {
		goto a7
	}
	e = 0
	f = c
	g = d
	h = 1434
	goto a
w:
	gc = 0
	e = gc
	f = i
	g = gc
	h = 1430
	goto a
x:
	gb = 0
	ah = n
	ai = i
	aj = b6
	ak = gb
	al = b7
	am = gb
	goto s
V:
	f7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f7 {
		goto W
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f8
	if f8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	iS = Fn1263(m)
	a = m.M
	if iS != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f6
	f9 = m.G1
	if G != 0 {
		goto a9
	}
	ga = 26280
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f9 + ga
	iT = m.G39
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, f9+49410, b+160)
	a = m.M
a8:
	Q = i
	R = 0
	S = 0
	T = 1430
	U = G
	goto c
aX:
	dk = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		c = i
		d = dk
		goto T
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	c = i
	d = dm
	goto T
aY:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bb
	}
	gP = m.G8
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_GivenExceptionMatches(m, cI, gQ)
	a = m.M
	if gR == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cJ = Fn1012(m, bv)
	a = m.M
	if cJ == 0 {
		goto w
	}
	u = cJ
	goto M
aZ:
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cK {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cK + 1
bc:
	cL = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cL {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cL + 1
bd:
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto X
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	ap = bw
	cO = b + 232
	aa = bx
	cP = 2
	goto a0
R:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	au = df
	av = dh
	goto i
be:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto Y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	g4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(g4)+112))
	G = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if G != 0 {
		goto bf
	}
	f6 = 0
	goto V
Z:
	b6 = 0
	b7 = 1430
	goto x
a2:
	p = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if p != 0 {
		goto be
	}
	goto Z
P:
	*(*int32)(unsafe.Add(a, uint32(bB))) = c6 + 1
	ar = bB
	as = c7
	goto Q
bg:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c4 + 1
bh:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741824 <= c5 {
		ar = bA
		as = bf
		goto Q
	}
	bB = bA
	c6 = c5
	c7 = bf
	goto P
O:
	if aq < 3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	gX = m.G1
	gY = m.G39
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, gX+98481, b+128)
	a = m.M
	goto Z
a1:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c0 == 2 {
		goto bg
	}
	aq = c0
	goto O
bi:
	bz = 0
	c1 = 1430
	if aq < bz {
		b6 = bz
		b7 = c1
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	c2 = m.G1
	if aq == 1 {
		goto bj
	}
	c3 = 26280
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2 + c3
	g1 = m.G39
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, c2+49410, b+144)
	a = m.M
	b6 = bz
	b7 = c1
	goto x
bj:
	c3 = 99017
	goto bk
bf:
	at = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if at == 0 {
		f6 = 1
		goto V
	}
	dc = 0
	g5 = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	g6 = Fn1266(m, g5, 2)
	a = m.M
	if !(dc <= g6) {
		P = at
		aR = i
		aS = 0
		aT = dc
		aU = 1430
		aV = p
		aW = G
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		au = at
		av = G
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		au = at
		av = G
		goto i
	}
	df = at
	dg = p
	dh = G
	goto R
a4:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dn <= do {
		dp = do
		goto a5
	}
	e = dn
	f = c
	g = d
	h = 1433
	goto a
a6:
	ay = 0
	l = Fn1176(m, c, ay, ay)
	a = m.M
	if l != 0 {
		goto bl
	}
	e = ay
	f = c
	g = d
	h = 1436
	goto a
a7:
	hd = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[7])))
	he = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dr == 0 {
		goto bm
	}
	hf = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, y, dq)
	a = m.M
	v = hf
bn:
	if v != 0 {
		goto bo
	}
	aX = c
	aY = 0
	aZ = d
	a0 = 1434
	a1 = y
	goto H
bm:
	hg = m.Env.PyObject_GetAttr(m, y, dq)
	a = m.M
	v = hg
	goto bn
bo:
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ds {
		goto aa
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dt
	if dt != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	hh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hi = m.G32
	if hh == hi {
		goto bp
	}
	bF = 0
	aw = v
	dy = b + 236
	dz = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bF
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hk
	ax = Fn1001(m, aw, dy, dz)
	a = m.M
	Fn975(m, bF)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dA {
		goto ab
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	if dB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ab:
	dC = 1434
	bG = 0
	if ax == bG {
		e = bG
		f = c
		g = d
		h = dC
		goto a
	}
	dD = 0
	Fn1044(m, ax, dD, dD)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dE {
		e = bG
		f = c
		g = d
		h = dC
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dF
	bH = 0
	dG = 1434
	if dF == bH {
		ck = bH
		cl = c
		cm = ax
		cn = d
		co = dG
		goto I
	}
	e = bH
	f = c
	g = d
	h = dG
	goto a
bp:
	bD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < du {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = du + 1
br:
	dv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dv {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dv + 1
bs:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto ac
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	bF = bE
	aw = bD
	dy = b + 232
	dz = 2
	goto bq
bl:
	hl = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[3])))
	if l == dH {
		goto ad
	}
	bI = 0
	hm = m.G5
	if l == hm {
		aB = bI
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ho = m.G15
	if hn != ho {
		goto bt
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hp != 1 {
		aB = bI
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bJ = az & 32
	dI = int32(uint32(az)>>2) & 7
	if dI == 1 {
		goto bu
	}
	if dI != 2 {
		goto bv
	}
	if bJ == 0 {
		goto bw
	}
	if az&64 != 0 {
		goto bx
	}
	dJ = 28
by:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(l+dJ))))
	aA = hq
k:
	if aA == 34 {
		goto ad
	}
	aB = bI
j:
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		goto ae
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dQ
	if dQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	if aB == 0 {
		goto bz
	}
	dR = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	bK = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[9])))
	hA = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hz, bK, hA)
	a = m.M
	if aC == 0 {
		goto bA
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		x = aC
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dS + 1
	x = aC
af:
	ip = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iq = m.G32
	if ip == iq {
		goto bB
	}
	ad = 0
	fj = b + 236
	aM = x
	fk = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ad
	k = Fn1001(m, aM, fj, fk)
	a = m.M
	if ad == 0 {
		goto y
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fl {
		goto y
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fm
	if fm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	fn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fn {
		goto ag
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fo
	if fo != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	if k != 0 {
		goto bD
	}
	e = 0
	f = c
	g = d
	h = 1437
	goto a
ad:
	aB = 1
	goto j
bt:
	dN = 0
	hy = m.Env.PyObject_RichCompare(m, l, dH, int32(2))
	a = m.M
	dO = Fn1191(m, hy)
	a = m.M
	if dN <= dO {
		aB = dO
		goto j
	}
	cd = l
	ce = c
	cf = 0
	cg = d
	ch = 1436
	ci = dN
	goto aR
bv:
	if bJ == 0 {
		goto bE
	}
	if az&64 != 0 {
		goto bF
	}
	dL = 28
bG:
	dM = l + dL
bH:
	hx = *(*int32)(unsafe.Add(a, uint32(dM)))
	aA = hx
	goto k
bw:
	hu = *(*int32)(unsafe.Add(a, uint32(l)+28))
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(hu))))
	aA = hv
	goto k
bu:
	if bJ == 0 {
		goto bI
	}
	if az&64 != 0 {
		goto bJ
	}
	dK = 28
bK:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(l+dK))))
	aA = hr
	goto k
bx:
	dJ = 20
	goto by
bI:
	hs = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	aA = ht
	goto k
bJ:
	dK = 20
	goto bK
bE:
	hw = *(*int32)(unsafe.Add(a, uint32(l)+28))
	dM = hw
	goto bH
bF:
	dL = 20
	goto bG
l:
	ah = bm
	ai = c
	aj = bn
	ak = d
	al = bo
	am = 0
	goto s
d:
	bl = 0
	if ae == bl {
		Q = c
		R = bl
		S = d
		T = af
		U = ag
		goto c
	}
	P = ae
	aR = c
	aS = bl
	aT = d
	aU = af
	aV = bl
	aW = ag
	goto g
ah:
	f0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f0 {
		goto ai
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f1
	if f1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	f2 = 0
	f3 = 1437
	iO = Fn1263(m)
	a = m.M
	if iO != 0 {
		ae = C
		af = f3
		ag = f2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fZ
	f4 = m.G1
	if C != 0 {
		goto bL
	}
	f5 = 26280
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f4 + f5
	iP = m.G39
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, f4+49410, b+112)
	a = m.M
	ae = C
	af = f3
	ag = f2
	goto d
e:
	iE = m.G5
	if d == iE {
		goto m
	}
	O = m.Env.PyList_New(m, int32(1))
	a = m.M
	if O != 0 {
		goto bN
	}
	e = o
	f = t
	g = d
	h = 1444
	goto a
aj:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = fP
	t = fQ
	goto e
bz:
	bL = 0
	H = Fn1176(m, c, bL, bL)
	a = m.M
	if H != 0 {
		goto bO
	}
	e = bL
	f = c
	g = d
	h = 1438
	goto a
bA:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto ak
	}
	hB = m.G8
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, dT, hC)
	a = m.M
	if hD != 0 {
		goto bP
	}
	e = ay
	f = c
	g = d
	h = 1437
	goto a
ak:
	dU = Fn1012(m, bK)
	a = m.M
	if dU != 0 {
		x = dU
		goto af
	}
	e = ay
	f = c
	g = d
	h = 1437
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bO:
	dV = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	bM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[4])))
	hF = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bM, hF)
	a = m.M
	if aD == 0 {
		goto bQ
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		I = aD
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dW + 1
	I = aD
al:
	dZ = 0
	d0 = m.Env.PySequence_Contains(m, I, H)
	a = m.M
	if dZ <= d0 {
		goto bR
	}
	ah = H
	ai = c
	aj = I
	ak = d
	al = 1438
	am = dZ
	goto s
am:
	bm = H
	bn = 0
	bo = 1438
	goto l
bQ:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto bS
	}
	hG = m.G8
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, dX, hH)
	a = m.M
	if hI == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dY = Fn1012(m, bM)
	a = m.M
	if dY == 0 {
		goto am
	}
	I = dY
	goto al
bR:
	d1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d3 {
		goto ao
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	if d4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	if d0 != 1 {
		goto bT
	}
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[6])))
	z = Fn998(m, hK)
	a = m.M
	if z != 0 {
		goto bU
	}
	e = 0
	f = c
	g = d
	h = 1439
	goto a
bT:
	ev = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	bR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[10])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bR, h1)
	a = m.M
	if aG == 0 {
		goto bV
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ew {
		w = aG
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ew + 1
	w = aG
ap:
	h5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h6 = m.G32
	if h5 == h6 {
		goto bW
	}
	ac = 0
	aH = w
	eD = b + 236
	eE = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ac
	j = Fn1001(m, aH, eD, eE)
	a = m.M
	if ac == 0 {
		goto z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eF {
		goto z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eG
	if eG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	eH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eH {
		goto aq
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eI
	if eI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aq:
	if j == 0 {
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h7 = m.G16
	if eJ == h7 {
		goto bY
	}
	h8 = m.G22
	if eJ != h8 {
		goto bZ
	}
	eK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eK != 2 {
		aI = eK
		goto ar
	}
	eL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eM {
		eN = eL
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eM + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eN = h9
b0:
	bU = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if eO <= 1073741823 {
		eV = bg
		eW = eO
		bX = bU
		goto as
	}
	aJ = bg
	aK = bU
at:
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eX {
		J = aJ
		K = aK
		goto n
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eY
	if eY == 0 {
		e3 = aJ
		e4 = j
		e5 = aK
		goto au
	}
	J = aJ
	K = aK
n:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e6 {
		o = J
		t = K
		goto e
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e7
	if e7 != 0 {
		o = J
		t = K
		goto e
	}
	fP = J
	fQ = K
	goto aj
bU:
	hL = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[7])))
	hM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if d6 == 0 {
		goto b1
	}
	hN = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, z, d5)
	a = m.M
	s = hN
b2:
	if s != 0 {
		goto b3
	}
	b8 = z
	b9 = c
	ca = 0
	cb = d
	cc = 1439
	goto F
b1:
	hO = m.Env.PyObject_GetAttr(m, z, d5)
	a = m.M
	s = hO
	goto b2
b3:
	d7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d7 {
		goto av
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d8
	if d8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	hP = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[11])))
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = d9 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ab
	ea = 0
	A = m.Env.PyObject_VectorcallMethod(m, hR, b+232, int32(-2147483646), ea)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aw:
	if A == 0 {
		aX = c
		aY = ea
		aZ = d
		a0 = 1440
		a1 = s
		goto H
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hS = m.G15
	if ed == hS {
		goto b5
	}
	hT = m.G5
	if A != hT {
		ee = m.G1
		hU = *(*int32)(unsafe.Add(a, uint32(ed)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ee + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = hU
		hV = m.G26
		hW = *(*int32)(unsafe.Add(a, uint32(hV)))
		hX = m.Env.PyErr_Format(m, hW, ee+26051, b)
		a = m.M
		ae = A
		af = 1440
		ag = s
		goto d
	}
b5:
	hY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hZ = m.G32
	if hY == hZ {
		goto b6
	}
	bP = 0
	ej = b + 236
	ek = -2147483647
	aE = s
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
	aF = Fn1001(m, aE, ej, ek)
	a = m.M
	Fn975(m, bP)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < el {
		goto ax
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = em
	if em != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	en = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < en {
		goto ay
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ay:
	ep = 1439
	bQ = 0
	if aF == bQ {
		e = bQ
		f = c
		g = d
		h = ep
		goto a
	}
	eq = 0
	Fn1044(m, aF, eq, eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < er {
		e = bQ
		f = c
		g = d
		h = ep
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = es
	et = 0
	eu = 1439
	if es != 0 {
		e = et
		f = c
		g = d
		h = eu
		goto a
	}
	ck = et
	cl = c
	cm = aF
	cn = d
	co = eu
	goto I
b6:
	bN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ef {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ef + 1
b8:
	eg = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eg {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eg + 1
b9:
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eh {
		goto az
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	if ei != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	bP = bO
	ej = b + 232
	ek = 2
	aE = bN
	goto b7
A:
	e = 0
	f = c
	g = d
	h = 1442
	goto a
bV:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto ca
	}
	h2 = m.G8
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, ex, h3)
	a = m.M
	if h4 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	ey = Fn1012(m, bR)
	a = m.M
	if ey == 0 {
		goto A
	}
	w = ey
	goto ap
bW:
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ez {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ez + 1
cb:
	eA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eA {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eA + 1
cc:
	eB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eB {
		goto aA
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eC
	if eC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	ac = bT
	aH = bS
	eD = b + 232
	eE = 2
	goto bX
aB:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e9 {
		goto aC
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fa
	if fa != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aC:
	fb = 0
	fc = 1442
	il = Fn1263(m)
	a = m.M
	if il != 0 {
		ae = B
		af = fc
		ag = fb
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e8
	fd = m.G1
	if B != 0 {
		goto cd
	}
	fe = 26280
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fd + fe
	im = m.G39
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, fd+49410, b+64)
	a = m.M
	ae = B
	af = fc
	ag = fb
	goto d
au:
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
	J = e3
	K = e5
	goto n
cf:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eZ {
		goto aD
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e0
	if e0 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aD:
	ii = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ii)+112))
	B = m.T0[bY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if B != 0 {
		goto cg
	}
	e8 = 0
	goto aB
aE:
	V = 0
	W = c
	X = j
	Y = d
	Z = 1442
	goto h
bZ:
	q = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if q != 0 {
		goto cf
	}
	goto aE
as:
	*(*int32)(unsafe.Add(a, uint32(bX))) = eW + 1
	aJ = eV
	aK = bX
	goto at
ch:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eT {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eT + 1
ci:
	bW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741824 <= eU {
		aJ = bh
		aK = bW
		goto at
	}
	eV = bh
	eW = eU
	bX = bW
	goto as
ar:
	if aI < 3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ia = m.G1
	ib = m.G39
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, ia+98481, b+32)
	a = m.M
	goto aE
bY:
	eP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eP == 2 {
		goto ch
	}
	aI = eP
	goto ar
cj:
	bV = 0
	eQ = 1442
	if aI < bV {
		V = bV
		W = c
		X = j
		Y = d
		Z = eQ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	eR = m.G1
	if aI == 1 {
		goto ck
	}
	eS = 26280
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR + eS
	ie = m.G39
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, eR+49410, b+48)
	a = m.M
	V = bV
	W = c
	X = j
	Y = d
	Z = eQ
	goto h
ck:
	eS = 99017
	goto cl
cg:
	aL = m.T0[bY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aL == 0 {
		e8 = 1
		goto aB
	}
	ij = m.T0[bY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ik = Fn1266(m, ij, 2)
	a = m.M
	if !(0 <= ik) {
		P = B
		aR = c
		aS = q
		aT = d
		aU = 1442
		aV = 0
		aW = aL
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e1 {
		J = B
		K = aL
		goto n
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e2
	if e2 != 0 {
		J = B
		K = aL
		goto n
	}
	e3 = B
	e4 = q
	e5 = aL
	goto au
cd:
	fe = 99017
	goto ce
bB:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ff {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ff + 1
cm:
	fg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fg {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fg + 1
cn:
	fh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fh {
		goto aF
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fi
	if fi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	ad = b0
	fj = b + 232
	aM = bZ
	fk = 2
	goto bC
bD:
	fp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ir = m.G16
	if fp == ir {
		goto co
	}
	is = m.G22
	if fp != is {
		goto cp
	}
	fq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fq != 2 {
		aN = fq
		goto aG
	}
	fr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fs {
		ft = fr
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fs + 1
	it = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ft = it
cq:
	b1 = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(b1)))
	if fu <= 1073741823 {
		fB = bi
		fC = fu
		b4 = b1
		goto aH
	}
	aO = bi
	aP = b1
aI:
	fD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fD {
		L = aO
		N = aP
		goto o
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fE
	if fE == 0 {
		fK = aO
		fL = k
		fM = aP
		goto aJ
	}
	L = aO
	N = aP
o:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		o = L
		t = N
		goto e
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		o = L
		t = N
		goto e
	}
	fP = L
	fQ = N
	goto aj
aJ:
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
	L = fK
	N = fM
	goto o
cr:
	fF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fF {
		goto aK
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fG
	if fG != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	iB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(iB)+112))
	C = m.T0[b5].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if C != 0 {
		goto cs
	}
	fZ = 0
	goto ah
aL:
	bm = k
	bn = 0
	bo = 1437
	goto l
cp:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r != 0 {
		goto cr
	}
	goto aL
aH:
	*(*int32)(unsafe.Add(a, uint32(b4))) = fC + 1
	aO = fB
	aP = b4
	goto aI
ct:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fz {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fz + 1
cu:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= fA {
		aO = bj
		aP = b3
		goto aI
	}
	fB = bj
	fC = fA
	b4 = b3
	goto aH
aG:
	if aN < 3 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	iu = m.G1
	iv = m.G39
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_Format(m, iw, iu+98481, b+80)
	a = m.M
	goto aL
co:
	fv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fv == 2 {
		goto ct
	}
	aN = fv
	goto aG
cv:
	b2 = 0
	fw = 1437
	if aN < b2 {
		bm = k
		bn = b2
		bo = fw
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	fx = m.G1
	if aN == 1 {
		goto cw
	}
	fy = 26280
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fx + fy
	iy = m.G39
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, fx+49410, b+96)
	a = m.M
	bm = k
	bn = b2
	bo = fw
	goto l
cw:
	fy = 99017
	goto cx
cs:
	aQ = m.T0[b5].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aQ == 0 {
		fZ = 1
		goto ah
	}
	fH = 0
	iC = m.T0[b5].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	iD = Fn1266(m, iC, 2)
	a = m.M
	if !(fH <= iD) {
		P = C
		aR = c
		aS = fH
		aT = d
		aU = 1437
		aV = aQ
		aW = r
		goto g
	}
	fI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fI {
		L = C
		N = aQ
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fJ
	if fJ != 0 {
		L = C
		N = aQ
		goto o
	}
	fK = C
	fL = r
	fM = aQ
	goto aJ
m:
	bk = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bk != 0 {
		goto cy
	}
	e = o
	f = t
	g = d
	h = 1445
	goto a
bN:
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fR {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fR + 1
cz:
	iF = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(iF))) = d
	fS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+56))
	if fT == 0 {
		goto cA
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	if fU != 0 {
		goto cB
	}
cA:
	iG = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iG
	iH = m.G1
	iI = m.G26
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, iH+9702, b+16)
	a = m.M
cC:
	V = o
	W = t
	X = O
	Y = d
	Z = 1444
	goto h
cD:
	fV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fV {
		goto m
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW
	if fW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto m
cB:
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[13])))
	iN = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, o, iM, O)
	a = m.M
	if 0 <= iN {
		goto cD
	}
	goto cC
cy:
	fX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fX {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fX + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = o
	fY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fY {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fY + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = t
	a6 = o
	a7 = t
	a8 = d
	a9 = bk
	goto D
bL:
	f5 = 99017
	goto bM
a9:
	ga = 99017
	goto ba
}
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, gy, b, gz, bC, bD, cC, gA, gB, O, a8, gC, gD, gE, a9, cD int32
	var i, cE, cF, gF, bE, gG, am, cG, ba, gH, gI, gJ, cH, cI, cJ, gK int32
	var gL, gM, cK, u, gN, cL, gO, cM, gP, gQ, n, bb, cN, cO, bF, an int32
	var gR, gS, gT, gU, aa, cP, gV, gW, bG, bH, cQ, cR, cS, cT, ab, cU int32
	var P, cV, gX, Q, cW, c, cX, cY, cZ, c0, c1, c2, c3, c4, bI, c5 int32
	var c6, c7, bJ, c8, c9, da, gY, bK, gZ, ao, db, dc, g0, g1, g2, dd int32
	var v, g3, de, g4, df, g5, g6, w, dg, dh, g7, g8, bL, bM, di, dj int32
	var dk, dl, dm, ac, ap, dn, do, o, dp, dq, dr, ds, bc, g9, ha, hb int32
	var hc, dt, du, dv, dw, dx, hd, dy, he, dz, hf, hg, bN, hh, hi, hj int32
	var hk, bO, hl, dA, dB, hm, bP, hn, bQ, bd, dC, ho, dD, dE, hp, bR int32
	var hq, aq, dF, dG, hr, hs, ht, dH, R, dI, dJ, dK, dL, hu, bS, hv int32
	var ar, dM, dN, hw, hx, hy, dO, p, hz, dP, hA, dQ, hB, hC, ad, hD int32
	var hE, bT, bU, dR, dS, dT, dU, ae, dV, as, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, hF, hG, E, hH, d5, hI, d6, hJ, hK, x, d7, d8, hL int32
	var hM, bV, bW, d9, ea, eb, ec, ed, bX, at, ee, q, ef, eg, eh, hN int32
	var hO, hP, hQ, ei, ej, ek, el, em, en, hR, hS, F, hT, eo, hU, ep int32
	var hV, hW, y, eq, er, hX, hY, bY, bZ, es, et, eu, ev, ew, b0, au int32
	var ex, r, ey, ez, hZ, h0, h1, h2, eA, eB, eC, eD, eE, h3, eF, b1 int32
	var h4, eG, h5, h6, S, h7, eH, h8, h9, eI, ia, ib, ic, id, af, eJ int32
	var eK, eL, eM, ie, eN, ig, eO, ih, ii, g, eP, ij, ik, eQ, eR, eS int32
	var be, il, eT, eU, im, bf, b2, bg, bh, eV, d, bi, av, b3, eW, G int32
	var z, A, in, io, eX, ip, b4, eY, b5, eZ, e0, b6, b7, e1, e2, iq int32
	var ir, is, e3, e4, f, bj, it, e, e5, h, e6, e7, iu, iv, b8, bk int32
	var iw, ix, ag, e8, e9, fa, fb, j, fc, fd, iy, iz, fe, ff, b9, iA int32
	var iB, ah, fg, fh, fi, fj, ai, ca, cb, iC, iD, B, aw, iE, iF, ax int32
	var ay, fk, fl, cc, cd, fm, fn, T, az, bl, bm, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var iG, iH, iI, iJ, fJ, fK, fL, fM, aj, ak, iK, iL, C, iM, fN, ce int32
	var iN, fO, iO, iP, al, fP, iQ, iR, cf, cg, fQ, fR, fS, fT, ch, aA int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, ci, aB, aC, aD, f5 int32
	var f6, f7, f8, f9, ga, gb, s, H, I, J, K, L, N, gc, gd, cj int32
	var ck, ge, k, l, cl, cm, cn, co, aE, cp, cq, cr, gf, gg, aF, aG int32
	var aH, aI, aJ, aK, aL, gh, gi, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, gj, gk, aY, aZ, a0, a1, a2, bn, bo, bp, bq, br, bs int32
	var gl, gm, gn, U, V, W, X, Y, gp, cs, ct, cu, cv, cw, bt, bu int32
	var bv, bw, bx, gq, gr, a3, a4, a5, Z, gs, gt, by, cx, cy, iS, cz int32
	var cA, bz, bA, gu, t, D, bB, gv, gw, gx, a6, a7 int32
	var iT int64
	_, _, _ = gE, gJ, iJ
	cB = 0
	gy = m.G0
	b = gy - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	gz = m.G1
	iT = *(*int64)(unsafe.Add(a, uint32(gz)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iT
	if l3 == cB {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto d
	}
	if bC == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba + 38298
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba + 99017
	gH = m.G26
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, ba+98397, b+16)
	a = m.M
d:
	gx = m.G1
	Fn4607(m, gx+38271, 348, gx+1913)
	a = m.M
	a6 = b
	a7 = 0
g:
	m.G0 = a6 + 96
	return a7
e:
	bB = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if bB == 0 {
		a6 = t
		a7 = D
		goto g
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gv {
		a6 = t
		a7 = D
		goto g
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gw
	if gw != 0 {
		a6 = t
		a7 = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a6 = t
	a7 = D
	goto g
A:
	if 1073741823 < cA {
		t = bz
		D = bA
		goto e
	}
	gu = cA + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gu
	if gu != 0 {
		t = bz
		D = bA
		goto e
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	t = bz
	D = bA
	goto e
k:
	iS = *(*int32)(unsafe.Add(a, uint32(by)))
	cz = by
	cA = iS
	bz = cx
	bA = cy
	goto A
h:
	if Z == 0 {
		goto l
	}
	gs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gs {
		goto l
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gt
	if gt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	if a3 == 0 {
		t = a4
		D = a5
		goto e
	}
	by = a3
	cx = a4
	cy = a5
	goto k
B:
	gq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gq {
		a3 = bt
		a4 = bu
		a5 = bv
		Z = bx
		goto h
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gr
	if gr != 0 {
		a3 = bt
		a4 = bu
		a5 = bv
		Z = bx
		goto h
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	a3 = bt
	a4 = bu
	a5 = bv
	Z = bx
	goto h
C:
	if cv == 0 {
		a3 = cs
		a4 = ct
		a5 = cu
		Z = cw
		goto h
	}
	bt = cs
	bu = ct
	bv = cu
	bw = cv
	bx = cw
	goto B
c:
	gp = m.G1
	Fn4607(m, gp+38271, W, gp+1913)
	a = m.M
	cs = U
	ct = V
	cu = 0
	cv = X
	cw = Y
	goto C
D:
	gn = 0
	U = i
	V = b
	W = 350
	X = gn
	Y = gn
	goto c
m:
	gN = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[15])))
	gO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if cM == 0 {
		goto aL
	}
	gP = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, u, cL)
	a = m.M
	n = gP
aM:
	if n != 0 {
		goto aN
	}
	bb = 0
	aF = i
	aG = bb
	aH = u
	aI = bb
	aJ = 350
	aK = bb
	aL = bb
E:
	gh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gh {
		aM = aF
		aN = aG
		aO = aI
		aP = aJ
		aQ = aK
		aR = aL
		goto n
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gi
	if gi != 0 {
		aM = aF
		aN = aG
		aO = aI
		aP = aJ
		aQ = aK
		aR = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aM = aF
	aN = aG
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
n:
	if aO == 0 {
		aY = aM
		aZ = aN
		a0 = aP
		a1 = aQ
		a2 = aR
		goto o
	}
	aS = aM
	aT = aN
	aU = aO
	aV = aP
	aW = aQ
	aX = aR
F:
	gj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gj {
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		a2 = aX
		goto o
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gk
	if gk != 0 {
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		a2 = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aY = aS
	aZ = aT
	a0 = aV
	a1 = aW
	a2 = aX
o:
	if aZ == 0 {
		U = aY
		V = b
		W = a0
		X = a1
		Y = a2
		goto c
	}
	bn = aY
	bo = aZ
	bp = b
	bq = a0
	br = a1
	bs = a2
aO:
	gl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gl {
		U = bn
		V = bp
		W = bq
		X = br
		Y = bs
		goto c
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gm
	if gm != 0 {
		U = bn
		V = bp
		W = bq
		X = br
		Y = bs
		goto c
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	U = bn
	V = bp
	W = bq
	X = br
	Y = bs
	goto c
aP:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto aQ
	}
	gK = m.G8
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cJ, gL)
	a = m.M
	if gM == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	cK = Fn4614(m, bE)
	a = m.M
	if cK == 0 {
		goto D
	}
	u = cK
	goto m
aR:
	if O == 0 {
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
p:
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cE + 1
aS:
	cF = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[16])))
	bE = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[17])))
	gG = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gF, bE, gG)
	a = m.M
	if am == 0 {
		goto aP
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		u = am
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cG + 1
	u = am
	goto m
y:
	if l2 != 1 {
		goto aK
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cD + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	i = a9
	goto p
z:
	gA = m.G1
	gB = Fn4873(m, l3, l1+l2<<2, b+80, b+76, l2, bC, gA+38298)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if gB < 0 {
		goto aR
	}
	if l2 != 0 {
		i = O
		goto p
	}
	if O != 0 {
		i = O
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8 + 38298
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8 + 99017
	gC = m.G26
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, a8+98397, b+48)
	a = m.M
	goto d
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cC {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cC + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	goto z
aL:
	gQ = m.Env.PyObject_GetAttr(m, u, cL)
	a = m.M
	n = gQ
	goto aM
aN:
	cN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	bF = 0
	an = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[18])))
	gS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[19])))
	gT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[16])))
	gU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20])))
	aa = Fn4601(m, an+764792, bF, gR, bF, gS, gT, gU)
	a = m.M
	if aa == 0 {
		cP = 0
		aS = i
		aT = bF
		aU = n
		aV = 350
		aW = cP
		aX = cP
		goto F
	}
	gV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gW = m.G32
	if gV == gW {
		goto aV
	}
	ab = n
	cU = b + 84
	P = 0
	cV = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	gX = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[21])))
	if Q == 0 {
		c5 = aa
		c6 = ab
		c7 = P
		goto aX
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cW {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW + 1
aY:
	c = m.Env.PyObject_Vectorcall(m, ab, cU, cV, Q)
	a = m.M
	if P == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		goto H
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	if c0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto I
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
J:
	if c != 0 {
		goto aZ
	}
	bI = 0
	c5 = bI
	c6 = bI
	c7 = bI
aX:
	bJ = 0
	cl = i
	cm = bJ
	cn = c5
	co = c6
	aE = c7
	cp = 350
	cq = bJ
	cr = bJ
a0:
	if aE == 0 {
		goto r
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gf {
		goto r
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gg
	if gg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	if cn == 0 {
		aM = cl
		aN = cm
		aO = co
		aP = cp
		aQ = cq
		aR = cr
		goto n
	}
	aF = cl
	aG = cm
	aH = cn
	aI = co
	aJ = cp
	aK = cq
	aL = cr
	goto E
aV:
	bG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cQ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cQ + 1
a1:
	cR = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cR {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cR + 1
a2:
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cT
	if cT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	ab = bG
	cU = b + 80
	P = bH
	cV = 2
	goto aW
aZ:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c8 {
		goto L
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c9
	if c9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	da = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[16])))
	bK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[17])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gY, bK, gZ)
	a = m.M
	if ao == 0 {
		goto a3
	}
	db = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < db {
		v = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = db + 1
	v = ao
M:
	g3 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[22])))
	g4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	df = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if df == 0 {
		goto a4
	}
	g5 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, v, de)
	a = m.M
	w = g5
a5:
	if w != 0 {
		goto a6
	}
	cj = v
	ck = 351
N:
	ge = 0
	bn = c
	bo = cj
	bp = b
	bq = ck
	br = ge
	bs = ge
	goto aO
a:
	U = c
	V = b
	W = k
	X = l
	Y = 0
	goto c
O:
	k = 351
	l = 0
	goto a
a3:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto a7
	}
	g0 = m.G8
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, dc, g1)
	a = m.M
	if g2 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	dd = Fn4614(m, bK)
	a = m.M
	if dd == 0 {
		goto O
	}
	v = dd
	goto M
a4:
	g6 = m.Env.PyObject_GetAttr(m, v, de)
	a = m.M
	w = g6
	goto a5
a6:
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	g7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g8 = m.G32
	if g7 == g8 {
		goto a8
	}
	dm = b + 84
	ac = 0
	ap = w
	dn = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	do = 0
	o = Fn4603(m, ap, dm, dn, do)
	a = m.M
	if ac == do {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dp {
		goto s
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dq
	if dq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto Q
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Q:
	bc = 0
	if o != 0 {
		goto ba
	}
	k = 351
	l = bc
	goto a
a8:
	bL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < di {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = di + 1
bb:
	dj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dj {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dj + 1
bc:
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto R
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	dm = b + 80
	ac = bM
	ap = bL
	dn = 2
	goto a9
ba:
	g9 = m.G33
	if o == g9 {
		goto S
	}
	ha = m.G34
	if o == ha {
		goto S
	}
	hb = m.G5
	if o != hb {
		goto bd
	}
S:
	hc = m.G33
	dv = base.B2i32(o == hc)
be:
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		goto T
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	if dv == 0 {
		goto bf
	}
	hd = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[23])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dz == 0 {
		goto bg
	}
	hf = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	bN = hf
bh:
	if bN == 0 {
		goto bi
	}
	by = c
	cx = b
	cy = bN
	goto k
b:
	gc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gc {
		goto U
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gd
	if gd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	cl = c
	cm = H
	cn = I
	co = 0
	aE = J
	cp = K
	cq = N
	cr = L
	goto a0
V:
	gb = 0
	s = f6
	H = gb
	I = gb
	J = f7
	K = f8
	L = f9
	N = ga
	goto b
f:
	f5 = 0
	f6 = aB
	f7 = f5
	f8 = aC
	f9 = f5
	ga = aD
	goto V
bd:
	dt = 0
	du = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dt <= du {
		dv = du
		goto be
	}
	aB = o
	aC = 351
	aD = dt
	goto f
bf:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[24])))
	hj = m.Env.PyObject_GetOptionalAttr(m, c, hi, b+80)
	a = m.M
	if hj != 0 {
		goto bj
	}
	hk = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < bO {
		dB = bO
		goto bk
	}
	hl = m.G5
	dA = bO + 1
	*(*int32)(unsafe.Add(a, uint32(hl))) = dA
	dB = dA
bk:
	hm = m.G5
	bQ = dB
	bd = hm
bl:
	if 1073741823 < bQ {
		goto W
	}
	dC = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dC
	if dC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	ho = m.G5
	if bd == ho {
		goto bm
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if dD <= 1073741823 {
		goto bn
	}
	t = b
	D = c
	goto e
bg:
	hg = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	bN = hg
	goto bh
bi:
	k = 352
	l = bc
	goto a
bj:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP == 0 {
		k = 353
		l = bc
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = hn
	bd = bP
	goto bl
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	cz = c
	cA = ci
	bz = b
	bA = c
	goto A
bm:
	dE = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[16])))
	bR = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[25])))
	hq = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hp, bR, hq)
	a = m.M
	if aq == 0 {
		goto bo
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dF {
		R = aq
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dF + 1
	R = aq
Y:
	dI = m.Env.PyObject_IsInstance(m, c, R)
	a = m.M
	if dI != -1 {
		goto bp
	}
	aB = R
	aC = 355
	aD = 0
	goto f
bn:
	ci = dD + 1
	goto X
Z:
	k = 355
	l = bc
	goto a
bo:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto bq
	}
	hr = m.G8
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dG, hs)
	a = m.M
	if ht == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dH = Fn4614(m, bR)
	a = m.M
	if dH == 0 {
		goto Z
	}
	R = dH
	goto Y
bp:
	dJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dJ {
		goto aa
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dK
	if dK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	if dI == 0 {
		goto br
	}
	dL = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[16])))
	bS = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[26])))
	hv = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bS, hv)
	a = m.M
	if ar == 0 {
		goto bs
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dM {
		p = ar
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dM + 1
	p = ar
ab:
	hz = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[27])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dQ == 0 {
		goto bt
	}
	hB = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	ad = hB
bu:
	if ad != 0 {
		goto bv
	}
	f1 = 0
	f2 = p
	f3 = 356
bw:
	f4 = 0
	aS = c
	aT = f1
	aU = f2
	aV = f3
	aW = f4
	aX = f4
	goto F
t:
	k = 356
	l = 0
	goto a
br:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[17])))
	E = Fn4602(m, hG)
	a = m.M
	if E != 0 {
		goto bx
	}
	k = 357
	l = 0
	goto a
bs:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto by
	}
	hw = m.G8
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, dN, hx)
	a = m.M
	if hy == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dO = Fn4614(m, bS)
	a = m.M
	if dO == 0 {
		goto t
	}
	p = dO
	goto ab
bt:
	hC = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	ad = hC
	goto bu
bv:
	hD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hE = m.G32
	if hD == hE {
		goto bz
	}
	ae = 0
	dV = b + 84
	as = p
	dW = -2147483647
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	dX = 0
	dY = Fn4603(m, as, dV, dW, dX)
	a = m.M
	if ae == dX {
		goto u
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dZ {
		goto u
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d0
	if d0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ac:
	d3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d3 {
		goto ad
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d4
	if d4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	if dY == 0 {
		goto t
	}
	by = c
	cx = b
	cy = dY
	goto k
bz:
	bT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dR {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dR + 1
bB:
	dS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dS {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dS + 1
bC:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto ae
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	ae = bU
	dV = b + 80
	as = bT
	dW = 2
	goto bA
bx:
	hH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[28])))
	hI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if d6 == 0 {
		goto bD
	}
	hJ = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, E, d5)
	a = m.M
	x = hJ
bE:
	if x != 0 {
		goto bF
	}
	cj = E
	ck = 357
	goto N
bD:
	hK = m.Env.PyObject_GetAttr(m, E, d5)
	a = m.M
	x = hK
	goto bE
bF:
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto af
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	hL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hM = m.G32
	if hL == hM {
		goto bG
	}
	ed = b + 84
	bX = 0
	at = x
	ee = -2147483647
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	q = Fn4603(m, at, ed, ee, 0)
	a = m.M
	Fn4564(m, bX)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ef {
		goto ag
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eg
	if eg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ag:
	eh = 0
	if q != 0 {
		goto bI
	}
	k = 357
	l = eh
	goto a
bG:
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d9 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d9 + 1
bJ:
	ea = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ea {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ea + 1
bK:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto ah
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	ed = b + 80
	bX = bW
	at = bV
	ee = 2
	goto bH
bI:
	hN = m.G33
	if q == hN {
		goto ai
	}
	hO = m.G34
	if q == hO {
		goto ai
	}
	hP = m.G5
	if q != hP {
		goto bL
	}
ai:
	hQ = m.G33
	ek = base.B2i32(q == hQ)
bM:
	el = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < el {
		goto aj
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = em
	if em != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	if ek == 0 {
		goto bN
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if en <= 1073741823 {
		goto bO
	}
	t = b
	D = c
	goto e
bL:
	ei = 0
	ej = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if ei <= ej {
		ek = ej
		goto bM
	}
	aB = q
	aC = 357
	aD = ei
	goto f
bN:
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[17])))
	F = Fn4602(m, hS)
	a = m.M
	if F != 0 {
		goto bP
	}
	k = 359
	l = eh
	goto a
bO:
	ci = en + 1
	goto X
bP:
	hT = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[29])))
	hU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if ep == 0 {
		goto bQ
	}
	hV = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, F, eo)
	a = m.M
	y = hV
bR:
	if y != 0 {
		goto bS
	}
	f1 = 0
	f2 = F
	f3 = 359
	goto bw
bQ:
	hW = m.Env.PyObject_GetAttr(m, F, eo)
	a = m.M
	y = hW
	goto bR
bS:
	eq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eq {
		goto ak
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = er
	if er != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	hX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hY = m.G32
	if hX == hY {
		goto bT
	}
	ew = b + 84
	b0 = 0
	au = y
	ex = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b0
	r = Fn4603(m, au, ew, ex, 0)
	a = m.M
	Fn4564(m, b0)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ey {
		goto al
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ez
	if ez != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
al:
	if r == 0 {
		goto am
	}
	hZ = m.G33
	if r == hZ {
		goto an
	}
	h0 = m.G34
	if r == h0 {
		goto an
	}
	h1 = m.G5
	if r != h1 {
		goto bV
	}
an:
	h2 = m.G33
	eC = base.B2i32(r == h2)
bW:
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eD {
		goto ao
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eE
	if eE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	if eC == 0 {
		goto ap
	}
	h3 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[30])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if eG == 0 {
		goto bX
	}
	h5 = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, b1, eF)
	a = m.M
	S = h5
bY:
	if S == 0 {
		goto am
	}
	h7 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[30])))
	h8 = m.G10
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if eI == 0 {
		goto bZ
	}
	ia = m.G10
	ib = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, ia, eH)
	a = m.M
	af = ib
b0:
	if af != 0 {
		goto b1
	}
	aB = S
	aC = 359
	aD = 0
	goto f
bT:
	bY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < es {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = es + 1
b2:
	et = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < et {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = et + 1
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eu {
		goto aq
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ev
	if ev != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	ew = b + 80
	b0 = bZ
	au = bY
	ex = 2
	goto bU
am:
	k = 359
	l = 0
	goto a
bV:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if eA <= eB {
		eC = eB
		goto bW
	}
	aB = r
	aC = 359
	aD = eA
	goto f
i:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[26])))
	C = Fn4602(m, iL)
	a = m.M
	if C == 0 {
		goto ar
	}
	iM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[30])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if fO == 0 {
		goto b4
	}
	iO = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, ce, fN)
	a = m.M
	al = iO
b5:
	if al != 0 {
		goto b6
	}
	fP = 0
	aF = c
	aG = fP
	aH = C
	aI = fP
	aJ = 365
	aK = aj
	aL = ak
	goto E
ap:
	fM = 0
	aj = fM
	ak = fM
	goto i
bX:
	h6 = m.Env.PyObject_GetAttr(m, b1, eF)
	a = m.M
	S = h6
	goto bY
bZ:
	ic = m.G10
	id = m.Env.PyObject_GetAttr(m, ic, eH)
	a = m.M
	af = id
	goto b0
b1:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto as
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	eL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eL {
		goto at
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eM
	if eM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
at:
	if S != af {
		goto ap
	}
	ie = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[31])))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if eO == 0 {
		goto b7
	}
	ih = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, c, eN)
	a = m.M
	g = ih
b8:
	if g != 0 {
		goto b9
	}
	k = 361
	l = 0
	goto a
b7:
	ii = m.Env.PyObject_GetAttr(m, c, eN)
	a = m.M
	g = ii
	goto b8
b9:
	eP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ij = m.G22
	if eP == ij {
		goto ca
	}
	ik = m.G16
	if eP != ik {
		goto cb
	}
ca:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if eQ <= 1073741823 {
		goto cc
	}
	d = g
	bi = 0
	av = 0
v:
	b3 = b + 84
	eW = 0
	G = eW
	z = eW
	A = bi
w:
	if av != 0 {
		goto cd
	}
	in = *(*int32)(unsafe.Add(a, uint32(d)+4))
	io = m.G22
	eX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if in != io {
		goto ce
	}
	if eX <= A {
		goto j
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(ip+A<<2)))
	eY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if eY < 1073741824 {
		e0 = eY
		b6 = b4
		goto au
	}
	b7 = b4
av:
	f = b7
	bj = A + 1
cf:
	Fn4564(m, G)
	a = m.M
	it = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[32])))
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e5 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e5 + 1
cg:
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e6 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e6 + 1
ch:
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iu = m.G15
	if e7 == iu {
		goto aw
	}
	iv = m.G5
	if h == iv {
		goto aw
	}
	fF = h
	fG = e7
	fH = z
ci:
	fI = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iG
	iH = m.G26
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_Format(m, iI, fI+26051, b)
	a = m.M
	fJ = fF
	fK = 362
	fL = fH
cj:
	s = d
	H = e
	I = fJ
	J = 0
	K = fK
	L = fL
	N = f
	goto b
ax:
	fE = 0
	s = fz
	H = fA
	I = fE
	J = fE
	K = fB
	L = fC
	N = fD
	goto b
ay:
	if 1073741823 < b2 {
		d = bf
		bi = bg
		av = bh
		goto v
	}
	eV = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eV
	if eV != 0 {
		d = bf
		bi = bg
		av = bh
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = bf
	bi = bg
	av = bh
	goto v
cb:
	be = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if be != 0 {
		goto ck
	}
	cj = g
	ck = 361
	goto N
cc:
	eR = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	eS = 0
	bf = g
	b2 = eR
	bg = eS
	bh = eS
	goto ay
ck:
	il = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(il)+112))
	if eT == 0 {
		eU = 0
		fz = be
		fA = g
		fB = 361
		fC = eU
		fD = eU
		goto ax
	}
	im = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = be
	b2 = im
	bg = -1
	bh = eT
	goto ay
cl:
	bt = c
	bu = b
	bv = fo
	bw = f
	bx = ai
	goto B
j:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		aj = G
		ak = z
		goto i
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e4
	if e4 != 0 {
		aj = G
		ak = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aj = G
	ak = z
	goto i
cd:
	e1 = m.T0[av].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if e1 != 0 {
		f = e1
		bj = A
		goto cf
	}
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto j
	}
	iq = m.G37
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = Fn4642(m, e2, ir)
	a = m.M
	if is != 0 {
		goto cm
	}
	f6 = d
	f7 = 0
	f8 = 361
	f9 = z
	ga = G
	goto V
au:
	*(*int32)(unsafe.Add(a, uint32(b6))) = e0 + 1
	b7 = b6
	goto av
ce:
	if eX <= A {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eZ {
		b7 = b5
		goto av
	}
	e0 = eZ
	b6 = b5
	goto au
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aw:
	Fn4564(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	bk = 363
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[33])))
	ag = Fn4603(m, ix, b3, -2147483647, b8)
	a = m.M
	if ag == 0 {
		s = d
		H = e
		I = 0
		J = b8
		K = bk
		L = h
		N = f
		goto b
	}
	e8 = 0
	e9 = m.Env.PySequence_Contains(m, ag, h)
	a = m.M
	if !(e8 <= e9) {
		s = d
		H = e
		I = ag
		J = e8
		K = bk
		L = h
		N = f
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fa {
		goto az
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fb
	if fb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	if e9 != 1 {
		goto cn
	}
	ai = h
co:
	ca = 364
	cb = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[26])))
	B = Fn4602(m, iD)
	a = m.M
	if B == cb {
		fJ = cb
		fK = ca
		fL = ai
		goto cj
	}
	aw = Fn4917(m, f, ai)
	a = m.M
	if aw == 0 {
		s = d
		H = e
		I = cb
		J = B
		K = ca
		L = ai
		N = f
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iF = m.G32
	if iE == iF {
		goto cp
	}
	T = B
	az = 0
	bl = -2147483647
	bm = b3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	fo = Fn4603(m, T, bm, bl, 0)
	a = m.M
	Fn4564(m, az)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fp {
		goto aA
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fq
	if fq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aA:
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fr {
		goto aB
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fs
	if fs != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aB:
	if fo == 0 {
		fz = d
		fA = e
		fB = ca
		fC = ai
		fD = f
		goto ax
	}
	ft = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ft {
		goto aC
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fu
	if fu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	fv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fv {
		goto aD
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fw
	if fw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	goto cl
cq:
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fx {
		G = f
		z = j
		A = bj
		goto w
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fy
	if fy != 0 {
		G = f
		z = j
		A = bj
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	G = f
	z = j
	A = bj
	goto w
cn:
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fc {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fc + 1
cr:
	fd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iy = m.G15
	if fd == iy {
		goto cs
	}
	iz = m.G5
	if j != iz {
		fF = j
		fG = fd
		fH = h
		goto ci
	}
cs:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fe {
		goto aE
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[33])))
	ah = Fn4603(m, iB, b3, -2147483647, b9)
	a = m.M
	if ah == 0 {
		s = d
		H = e
		I = 0
		J = b9
		K = bk
		L = j
		N = f
		goto b
	}
	fg = 0
	fh = m.Env.PySequence_Contains(m, ah, j)
	a = m.M
	if fh < fg {
		s = d
		H = e
		I = ah
		J = fg
		K = bk
		L = j
		N = f
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fi {
		goto aF
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fj
	if fj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aF:
	if fh != 1 {
		goto cq
	}
	ai = j
	goto co
cp:
	ax = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fk {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fk + 1
ct:
	fl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fl {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fl + 1
cu:
	cc = 2
	cd = b + 80
	fm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fm {
		T = ax
		az = ay
		bl = cc
		bm = cd
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fn
	if fn != 0 {
		T = ax
		az = ay
		bl = cc
		bm = cd
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	T = ax
	az = ay
	bl = cc
	bm = cd
	goto x
ar:
	U = c
	V = b
	W = 365
	X = aj
	Y = ak
	goto c
b4:
	iP = m.Env.PyObject_GetAttr(m, ce, fN)
	a = m.M
	al = iP
	goto b5
b6:
	iQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iR = m.G32
	if iQ == iR {
		goto cv
	}
	ch = 0
	aA = C
	fU = b + 84
	fV = -2147483647
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	fW = Fn4603(m, aA, fU, fV, 0)
	a = m.M
	Fn4564(m, ch)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fX {
		goto aG
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fY
	if fY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	fZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fZ {
		goto aH
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f0
	if f0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aH:
	if fW == 0 {
		goto ar
	}
	cs = c
	ct = b
	cu = fW
	cv = aj
	cw = ak
	goto C
cv:
	cf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fQ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fQ + 1
cx:
	fR = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fR {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fR + 1
cy:
	fS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fS {
		goto aI
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fT
	if fT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	ch = cg
	aA = cf
	fU = b + 80
	fV = 2
	goto cw
}
func Fn7506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, ga, b, ag, b3, ah, gb, bj, J, gc, b4, bk, b5, bl, b6, gd int32
	var K, e, g, b7, ge, bm, gf, ai, b8, b9, gg, gh, gi, ca, bn, L int32
	var gj, cb, gk, cc, gl, gm, k, cd, ce, cf, gn, gp, V, aj, cg, ch int32
	var bo, bp, ci, cj, aM, y, N, aN, gq, gr, ck, f, cl, cm, cn, co int32
	var aO, bq, cp, gs, br, gt, ak, cq, cr, gu, gv, gw, cs, c, ct, gx int32
	var bs, gy, al, cu, cv, gz, gA, gB, cw, h, cx, gC, bt, gD, am, cy int32
	var cz, gE, gF, gG, cA, s, gH, cB, gI, cC, gJ, gK, i, cD, cE, cF int32
	var cG, cH, gL, gM, gN, gO, gP, gQ, gR, an, gS, gT, ao, ap, cI, cJ int32
	var bu, bv, cK, cL, aP, z, O, aQ, cM, aq, cN, cO, cP, cQ, cR, cS int32
	var gU, gV, ar, as, cT, cU, bw, bx, cV, cW, aR, aS, A, P, cX, l int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, gW, gX, by, c7, bz, c8, c9 int32
	var da, gY, gZ, g0, aT, bA, db, dc, dd, de, df, at, dg, dh, di, g1 int32
	var aU, dj, dk, bB, dl, dm, dn, do, au, dp, dq, g2, g3, g4, dr, ds int32
	var dt, du, g5, bC, g6, av, dv, dw, g7, g8, g9, dx, bD, B, Q, bE int32
	var dy, ha, hb, hc, hd, he, hf, W, aw, dz, dA, bF, bG, dB, dC, aV int32
	var C, R, aW, dD, hg, hh, dE, ax, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, bH, ay, az, dW, dX, dY, dZ int32
	var aX, d0, d1, D, E, bI, bJ, bK, bL, t, X, Y, aY, d2, d3, d4 int32
	var d5, d6, Z, aa, aZ, d7, d8, d9, a0, ea, eb, ec, ed, hi, S, F int32
	var hj, ee, hk, hl, hm, hn, ho, bM, ef, bN, eg, hp, eh, bO, ei, hq int32
	var hr, bP, ej, u, ek, el, hs, bQ, ht, aA, em, en, hu, hv, hw, eo int32
	var d, bR, j, bS, ep, hx, bT, hy, aB, eq, er, hz, hA, hB, es, v int32
	var hC, et, hD, eu, hE, hF, w, ev, ew, hG, hH, aC, aD, ex, ey, bU int32
	var bV, ez, eA, a1, G, T, a2, eB, ab, eC, eD, eE, eF, eG, eH, hI int32
	var hJ, ac, eI, eJ, eK, hK, hL, hM, eL, eM, hN, hO, aE, aF, eN, eO int32
	var bW, bX, eP, eQ, a3, H, U, a4, eR, hP, hQ, eS, a5, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, a6, e3, e4, e5, a7, e6, e7, e8, a8 int32
	var e9, fa, fb, a9, fc, fd, fe, ff, fg, fh, fi, fj, aG, n, o, p int32
	var q, r, aH, ba, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, x int32
	var bY, hR, fv, fw, bZ, fx, aI, fy, b0, fz, aJ, fA, aK, fB, fC, fD int32
	var bb, fE, fF, fG, fH, fI, fJ, ad, bc, bd, hS, hT, be, fK, fL, fM int32
	var fN, fO, fP, b1, aL, fQ, bf, fR, fS, fT, fU, fV, fW, bg, fX, fY int32
	var bh, fZ, f0, bi, f1, f2, f3, f4, I, f5, f6, f7, ae, b2, f8, f9 int32
	_, _ = gP, hT
	af = 0
	ga = m.G0
	b = ga - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	ag = b + 20
	b3 = b + 16 | 4
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	bj = gb
aS:
	J = *(*int32)(unsafe.Add(a, uint32(bj)))
	if J == 0 {
		goto aT
	}
	gc = m.G5
	if J != gc {
		goto aU
	}
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if b4 != 0 {
		bj = b4
		goto aS
	}
	bk = 0
	K = bk
	e = bk
	g = bk
aV:
	b7 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[34])))
	bm = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[35])))
	gf = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bm, gf)
	a = m.M
	if ai == 0 {
		goto aW
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b8 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b8 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	L = ai
aY:
	gj = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[36])))
	gk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cc == 0 {
		goto aZ
	}
	gl = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, L, cb)
	a = m.M
	k = gl
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	cd = 374
	if k != 0 {
		goto a1
	}
	bK = 0
	bL = cd
af:
	t = 0
	X = bK
	Y = bL
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aY == 0 {
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d2 {
		goto g
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d3
	if d3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
g:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d4
	if t == d4 {
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d5 {
		goto h
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d6
	if d6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	Z = X
	aa = Y
a2:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aZ == 0 {
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < d7 {
		goto i
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d8
	if d8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
i:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 == d9 {
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ea {
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eb
	if eb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
j:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	hi = m.G8
	if ed == ec {
		aL = aa
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	F = *(*int32)(unsafe.Add(a, uint32(hi)))
	if S == F {
		goto k
	}
	hj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hj)+84))
	if ee&67108864 == 0 {
		goto a3
	}
	hk = Fn7433(m, S, F)
	a = m.M
	bP = hk
ag:
	if bP == 0 {
		aL = aa
		goto e
	}
k:
	ej = m.G1
	Fn7271(m, ej+67210, aa, ej+1091)
	a = m.M
	Fn7434(m, ah, b+60, b+56, b+52)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
a4:
	el = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[34])))
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[37])))
	ht = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hs, bQ, ht)
	a = m.M
	if aA == 0 {
		goto a5
	}
	em = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < em {
		d = aA
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = em + 1
	d = aA
ah:
	bR = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto a6
	}
	bS = 0
	n = bS
	o = bS
	p = bR
	q = d
	r = bS
c:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	if r == ba {
		goto l
	}
	fk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fk {
		goto l
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fl
	if fl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	fm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fm {
		goto m
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fn
	if fn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fo {
		goto n
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fp
	if fp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fq {
		goto o
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fr
	if fr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if q == 0 {
		goto p
	}
	fs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fs {
		goto p
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ft
	if ft != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	fu = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	x = *(*int32)(unsafe.Add(a, uint32(fu)))
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(fu))) = bY
	if x == bY {
		goto a7
	}
	hR = m.G5
	if x != hR {
		goto a8
	}
a7:
	if x == 0 {
		goto q
	}
	fv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fv {
		goto q
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fw
	if fw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	fz = 0
	aJ = fz
	fA = bY
	aK = fz
a9:
	Fn7434(m, aH, b+48, b+44, b+40)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fB {
		goto ai
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fC
	if fC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	fD = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fA
	if bb == 0 {
		goto r
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fE {
		goto r
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fF
	if fF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
r:
	if aK == 0 {
		goto s
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fG {
		goto s
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fH
	if fH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	if aJ == 0 {
		goto t
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fI {
		goto t
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fJ
	if fJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bd == 0 {
		goto aj
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if hS == ad {
		goto aj
	}
	hT = m.Env.PyException_SetTraceback(m, bd, ad)
	a = m.M
aj:
	be = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = bd
	if be == 0 {
		goto u
	}
	fK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fK {
		goto u
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fL
	if fL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
u:
	if bc == 0 {
		goto v
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fM {
		goto v
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fN
	if fN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	if ad == 0 {
		goto w
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fO {
		goto w
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fP
	if fP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	aL = 378
e:
	fQ = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = K
	if bf == 0 {
		goto x
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fR {
		goto x
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fS
	if fS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fT {
		goto y
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto z
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto A
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fX {
		goto A
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fY
	if fY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
A:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bh == 0 {
		goto B
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fZ {
		goto B
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f0
	if f0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi == 0 {
		goto C
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f1 {
		goto C
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f2
	if f2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
C:
	f3 = m.G1
	Fn7271(m, f3+67210, aL, f3+1091)
	a = m.M
	ae = Z
	b2 = 0
ak:
	if ae == 0 {
		goto D
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f8 {
		goto D
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f9
	if f9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	m.G0 = b + 64
	return b2
aU:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b5 + 1
ba:
	bl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b6 + 1
bb:
	gd = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	K = J
	e = bl
	g = gd
	goto aV
a:
	f5 = m.G5
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < f6 {
		ae = I
		b2 = f5
		goto ak
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = f6 + 1
	ae = I
	b2 = f7
	goto ak
al:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	I = f4
	goto a
aW:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto am
	}
	gg = m.G8
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, b9, gh)
	a = m.M
	if gi != 0 {
		goto bc
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	bK = ca
	bL = 374
	goto af
am:
	bn = Fn7274(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	if bn != 0 {
		L = bn
		goto aY
	}
	bK = 0
	bL = 374
	goto af
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
aZ:
	gm = m.Env.PyObject_GetAttr(m, L, cb)
	a = m.M
	k = gm
	goto a0
a1:
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto an
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gp = m.G32
	if gn == gp {
		goto bd
	}
	aM = ag
	y = 0
	N = k
	aN = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gr
	ck = 0
	f = Fn7264(m, N, aM, aN, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if y == ck {
		goto F
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto F
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto ao
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = co
	if co != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ao:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	if f == aO {
		t = aO
		X = aO
		Y = cd
		goto d
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	cp = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[34])))
	br = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[39])))
	gt = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gs, br, gt)
	a = m.M
	if ak == bq {
		goto be
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cq {
		c = ak
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cq + 1
	c = ak
ap:
	ct = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[34])))
	bs = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[40])))
	gy = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gx, bs, gy)
	a = m.M
	if al == 0 {
		goto bf
	}
	cu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cu {
		h = al
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cu + 1
	h = al
aq:
	cx = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[34])))
	bt = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[41])))
	gD = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bt, gD)
	a = m.M
	if am == 0 {
		goto bg
	}
	cy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cy {
		s = am
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cy + 1
	s = am
ar:
	gH = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[42])))
	gI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cC == 0 {
		goto bh
	}
	gJ = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, s, cB)
	a = m.M
	i = gJ
bi:
	if i != 0 {
		goto bj
	}
	ay = s
	az = 0
bk:
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		goto as
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	if dX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	if ay == 0 {
		goto G
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dY {
		goto G
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dZ
	if dZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	aX = 375
	if az == 0 {
		D = c
		E = aX
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d0 {
		D = c
		E = aX
		goto b
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d1
	if d1 != 0 {
		D = c
		E = aX
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	D = c
	E = aX
b:
	t = D
	X = f
	Y = E
	goto d
bd:
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cg {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cg + 1
bl:
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	bo = 2
	bp = b + 16
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		aM = bp
		y = aj
		N = V
		aN = bo
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		aM = bp
		y = aj
		N = V
		aN = bo
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aM = bp
	y = aj
	N = V
	aN = bo
	goto E
H:
	t = 0
	X = f
	Y = bJ
	goto d
at:
	bJ = 375
	goto H
be:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bn
	}
	gu = m.G8
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, cr, gv)
	a = m.M
	if gw == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cs = Fn7274(m, br)
	a = m.M
	if cs == 0 {
		goto at
	}
	c = cs
	goto ap
I:
	t = bI
	X = f
	Y = 375
	goto d
bf:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bo
	}
	gz = m.G8
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_GivenExceptionMatches(m, cv, gA)
	a = m.M
	if gB == 0 {
		bI = c
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cw = Fn7274(m, bs)
	a = m.M
	if cw == 0 {
		bI = c
		goto I
	}
	h = cw
	goto aq
J:
	ay = 0
	az = bH
	goto bk
K:
	bH = 0
	goto J
bg:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bp
	}
	gE = m.G8
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cz, gF)
	a = m.M
	if gG == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cA = Fn7274(m, bt)
	a = m.M
	if cA == 0 {
		goto K
	}
	s = cA
	goto ar
bh:
	gK = m.Env.PyObject_GetAttr(m, s, cB)
	a = m.M
	i = gK
	goto bi
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto au
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+56))
	if cG == 0 {
		goto bq
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if cH != 0 {
		goto br
	}
bq:
	gL = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gL
	gM = m.G1
	gN = m.G26
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, gM+62991, b)
	a = m.M
	bH = i
	goto J
br:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[43])))
	an = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, f, gR)
	a = m.M
	if an == 0 {
		bH = i
		goto J
	}
	gS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gT = m.G32
	if gS == gT {
		goto bs
	}
	aP = ag
	z = 0
	O = i
	aQ = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	cM = 0
	aq = Fn7264(m, O, aP, aQ, cM)
	a = m.M
	if z == cM {
		goto M
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cN {
		goto M
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cO
	if cO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto av
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cQ
	if cQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
av:
	cR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cR {
		goto aw
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cS
	if cS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aw:
	if aq == 0 {
		goto K
	}
	gU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gV = m.G32
	if gU == gV {
		goto bt
	}
	aR = ag
	aS = -2147483647
	A = 0
	P = h
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	cX = 0
	l = Fn7264(m, P, aR, aS, cX)
	a = m.M
	if A == cX {
		goto O
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto O
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c0 {
		goto ax
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c1
	if c1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ax:
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c2 {
		goto ay
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c3
	if c3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ay:
	c4 = 375
	if l == 0 {
		D = c
		E = c4
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c5 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c5 + 1
bu:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c6
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	by = m.Env.PyObject_VectorcallMethod(m, gX, b+16, int32(-2147483647), c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		goto P
	}
	bz = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		c9 = bz
		goto bv
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c8 {
		goto P
	}
	c9 = c8
bv:
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	if by == 0 {
		D = c
		E = c4
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = m.G32
	if gY == gZ {
		goto bw
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	df = ag
	at = c
	dg = g0
	dh = -2147483647
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	di = 0
	g1 = Fn7264(m, at, df, dh, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU == di {
		goto Q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dj {
		goto Q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dk
	if dk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dl = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dl {
		goto az
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dm
	if dm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dn {
		goto aA
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = do
	if do != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aA:
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au != 0 {
		goto by
	}
	Z = f
	aa = 375
	goto a2
bs:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cI {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cI + 1
bz:
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ + 1
bA:
	bu = 2
	bv = b + 16
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		aP = bv
		z = ap
		O = ao
		aQ = bu
		goto L
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		aP = bv
		z = ap
		O = ao
		aQ = bu
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aP = bv
	z = ap
	O = ao
	aQ = bu
	goto L
bt:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cT {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cT + 1
bB:
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cU + 1
bC:
	bw = 2
	bx = b + 16
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		aR = bx
		aS = bw
		A = as
		P = ar
		goto N
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		aR = bx
		aS = bw
		A = as
		P = ar
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aR = bx
	aS = bw
	A = as
	P = ar
	goto N
bw:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < db {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = db + 1
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dc {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dc + 1
bE:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto aB
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	df = b + 16
	at = bA
	dg = aT
	dh = 2
	goto bx
by:
	dp = 0
	dq = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[34])))
	g3 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[45])))
	g4 = m.Env.PyDict_SetItem(m, g2, g3, au)
	a = m.M
	if g4 < dp {
		bI = dp
		goto I
	}
	dr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dr {
		goto aC
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ds
	if ds != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dt
	du = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[34])))
	bC = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[37])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bC, g6)
	a = m.M
	if av == dt {
		goto bF
	}
	dv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dv {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dv + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	B = av
bH:
	Q = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	bE = 376
	if Q == 0 {
		bJ = bE
		goto H
	}
	dy = 0
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[46])))
	hc = m.G5
	hd = m.Env.PyDict_SetItem(m, Q, hb, hc)
	a = m.M
	if hd < dy {
		D = dy
		E = bE
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hf = m.G32
	if he == hf {
		goto bI
	}
	aV = b3
	C = 0
	R = B
	aW = -2147483645
R:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	dD = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hh
	dE = 0
	ax = Fn7264(m, R, aV, aW, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	if C == dE {
		goto S
	}
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto S
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	if dG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	dH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dH {
		goto aD
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dI
	if dI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto aE
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dL
	if dL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dM
	if ax == dM {
		D = dJ
		E = bE
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dN {
		goto aF
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dO
	if dO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dP
	if e == dP {
		goto T
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if K == 0 {
		goto U
	}
	dS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dS {
		goto U
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dT
	if dT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	if g == 0 {
		I = f
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dU {
		I = f
		goto a
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	if dV != 0 {
		I = f
		goto a
	}
	f4 = f
	goto al
bF:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto aG
	}
	g7 = m.G8
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, dw, g8)
	a = m.M
	if g9 != 0 {
		goto bJ
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	t = dx
	X = f
	Y = 376
	goto d
aG:
	bD = Fn7274(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	if bD != 0 {
		B = bD
		goto bH
	}
	bJ = 376
	goto H
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bI:
	W = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dz {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dz + 1
bK:
	dA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dA + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	bF = 4
	bG = b + 16
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dB {
		aV = bG
		C = aw
		R = W
		aW = bF
		goto R
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dC
	if dC != 0 {
		aV = bG
		C = aw
		R = W
		aW = bF
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aV = bG
	C = aw
	R = W
	aW = bF
	goto R
a3:
	hl = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+84))
	if -1 < hm {
		goto f
	}
	if -1 < ee {
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if hn&1073741824 == 0 {
		goto f
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if ho&64 == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if bM == 0 {
		goto bM
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if ef < 1 {
		aL = aa
		goto e
	}
	bN = bM + 16
	eg = ef
bN:
	hp = *(*int32)(unsafe.Add(a, uint32(bN)))
	if hp == F {
		goto k
	}
	eh = eg + -1
	if eh == 0 {
		aL = aa
		goto e
	}
	bN = bN + 4
	eg = eh
	goto bN
f:
	hr = m.Env.PyErr_GivenExceptionMatches(m, S, F)
	a = m.M
	bP = hr
	goto ag
bM:
	bO = S
bO:
	if bO == 0 {
		goto bP
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bO)+128))
	if ei != F {
		bO = ei
		goto bO
	}
	goto k
bP:
	hq = m.G30
	bP = base.B2i32(F == hq)
	goto ag
V:
	aG = 0
	n = aG
	o = aG
	p = aG
	q = aG
	r = aG
	goto c
a5:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto bQ
	}
	hu = m.G8
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, en, hv)
	a = m.M
	if hw == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eo = Fn7274(m, bQ)
	a = m.M
	if eo == 0 {
		goto V
	}
	d = eo
	goto ah
a6:
	ep = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[34])))
	bT = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[49])))
	hy = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bT, hy)
	a = m.M
	if aB == 0 {
		goto bR
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eq {
		v = aB
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eq + 1
	v = aB
aH:
	hC = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[50])))
	hD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if eu == 0 {
		goto bS
	}
	hE = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, v, et)
	a = m.M
	w = hE
bT:
	if w != 0 {
		goto bU
	}
	n = v
	o = 0
	p = bR
	q = d
	r = j
	goto c
aI:
	fj = 0
	n = fj
	o = fj
	p = bR
	q = d
	r = j
	goto c
bR:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto bV
	}
	hz = m.G8
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, er, hA)
	a = m.M
	if hB == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	es = Fn7274(m, bT)
	a = m.M
	if es == 0 {
		goto aI
	}
	v = es
	goto aH
bS:
	hF = m.Env.PyObject_GetAttr(m, v, et)
	a = m.M
	w = hF
	goto bT
bU:
	ev = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ev {
		goto aJ
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ew
	if ew != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	hG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hH = m.G32
	if hG == hH {
		goto bW
	}
	a1 = ag
	G = 0
	T = w
	a2 = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	eB = 0
	ab = Fn7264(m, T, a1, a2, eB)
	a = m.M
	if G == eB {
		goto X
	}
	eC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	eE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eE {
		goto aK
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eF
	if eF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	eG = 0
	if ab != 0 {
		goto bX
	}
	eH = 0
	n = eG
	o = eH
	p = eH
	q = d
	r = j
	goto c
bW:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ex {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ex + 1
bY:
	ey = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ey {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ey + 1
bZ:
	bU = 2
	bV = b + 16
	ez = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ez {
		a1 = bV
		G = aD
		T = aC
		a2 = bU
		goto W
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eA
	if eA != 0 {
		a1 = bV
		G = aD
		T = aC
		a2 = bU
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	a1 = bV
	G = aD
	T = aC
	a2 = bU
	goto W
bX:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[51])))
	ac = m.Env.PyUnicode_Join(m, hJ, ab)
	a = m.M
	if ac == 0 {
		n = eG
		o = ab
		p = 0
		q = d
		r = j
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eI {
		goto aL
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eJ
	if eJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	eK = 0
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[46])))
	hM = m.Env.PyDict_SetItem(m, j, hL, ac)
	a = m.M
	if !(eK <= hM) {
		n = eK
		o = 0
		p = ac
		q = d
		r = j
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eL {
		goto aM
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eM
	if eM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	hN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hO = m.G32
	if hN == hO {
		goto b0
	}
	a3 = b3
	H = 0
	U = d
	a4 = -2147483645
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	eR = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hQ
	eS = 0
	a5 = Fn7264(m, U, a3, a4, eS)
	a = m.M
	if H == eS {
		goto Z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eT {
		goto Z
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eU
	if eU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eV {
		goto aN
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eW
	if eW != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aN:
	eX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eX {
		goto aO
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eY
	if eY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	if a5 == 0 {
		goto V
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eZ {
		goto aP
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e0
	if e0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aP:
	e1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e1 {
		goto aQ
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e2
	if e2 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aQ:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 == 0 {
		goto aa
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e3 {
		goto aa
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e4
	if e4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aa:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e5
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a7 == e5 {
		goto ab
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e6 {
		goto ab
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e7
	if e7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ab:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e8
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a8 == e8 {
		goto ac
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e9 {
		goto ac
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fa
	if fa != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ac:
	fb = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = K
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fc
	if a9 == fc {
		goto ad
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fd {
		goto ad
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fe
	if fe != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ad:
	if e == 0 {
		goto ae
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ff {
		goto ae
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fg
	if fg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	if g == 0 {
		I = Z
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fh {
		I = Z
		goto a
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fi
	if fi == 0 {
		f4 = Z
		goto al
	}
	I = Z
	goto a
b0:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eN {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eN + 1
b1:
	eO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eO {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eO + 1
b2:
	bW = 4
	bX = b + 16
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		a3 = bX
		H = aF
		U = aE
		a4 = bW
		goto Y
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		a3 = bX
		H = aF
		U = aE
		a4 = bW
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a3 = bX
	H = aF
	U = aE
	a4 = bW
	goto Y
a8:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fx {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fx + 1
b3:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aI != 0 {
		goto b4
	}
	b0 = 0
aR:
	aJ = b0
	fA = x
	aK = bZ
	goto a9
b4:
	fy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fy {
		b0 = aI
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fy + 1
	b0 = aI
	goto aR
}
func Fn8505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cn, gI, j, k, co, gJ, gK, cp, gL, gM, gN, ae, gO, gP, cq, gQ int32
	var cr, gR, gS, gT, gU, aW, gV, bs, af, gW, cs, bt, ct, bu, cu, gX int32
	var ay, S, T, gY, ag, cv, gZ, g0, g1, cw, g2, g3, g4, U, cx, cy int32
	var cz, g5, g6, cA, cB, bv, cC, aX, az, g7, cD, bw, bx, by, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, g8, g9, cQ, cR, cS, cT int32
	var cU, cV, cW, d, f, b, c, bz, ha, hb, g, h, i, e, aY, cX int32
	var ah, hc, hd, cY, he, bA, cZ, bB, c0, c1, bC, bD, c2, c3, hf, hg int32
	var hh, c4, c5, c6, c7, c8, c9, da, db, l, aA, dc, hi, hj, dd, de int32
	var aZ, df, hk, bE, a0, dg, hl, dh, bF, di, dj, aB, hm, hn, ho, hp int32
	var bG, dk, dl, dm, hq, hr, hs, a1, dn, a2, do, bH, dp, bI, dq, dr int32
	var ds, aC, aD, aE, dt, du, bJ, w, dv, dw, ht, dx, hu, a3, at, hv int32
	var au, hw, aF, dy, hx, hy, dz, dA, dB, dC, dD, dE, aG, aH, aI, a4 int32
	var dF, dG, a5, dH, dI, a6, dJ, dK, hz, bK, ai, hA, dL, bL, dM, bM int32
	var dN, hB, aj, x, y, C, dO, hC, dP, dQ, hD, hE, hF, hG, ak, dR int32
	var hH, hI, z, dS, dT, dU, dV, hJ, hK, hL, hM, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, bN, hN, al, V, hO, eb int32
	var hP, hQ, hR, hS, hT, bO, ec, bP, ed, hU, ee, bQ, ef, hV, hW, bR int32
	var eg, eh, a7, ei, ej, ek, a8, el, em, en, eo, ep, eq, er, a9, es int32
	var et, eu, ev, aJ, ba, ew, ex, ey, hX, hY, am, ez, hZ, h0, h1, eA int32
	var h2, h3, h4, av, eB, eC, eD, bb, eE, eF, eG, h5, D, eH, h6, h7 int32
	var h8, eI, h9, eJ, eK, ia, ib, ic, bc, id, eL, ie, eM, ig, ih, aw int32
	var eN, eO, ii, ij, ik, eP, eQ, eR, eS, eT, bS, eU, eV, eW, aK, eX int32
	var il, im, in, io, eY, ip, iq, W, ir, is, aL, aM, eZ, e0, bT, bU int32
	var e1, e2, X, bd, an, be, it, iu, A, e3, e4, e5, e6, e7, iv, iw int32
	var ix, iy, e8, e9, fa, fb, fc, iz, bV, iA, bf, fd, iB, iC, iD, fe int32
	var iE, iF, Y, iG, iH, aN, aO, ff, fg, bW, bX, fh, fi, Z, E, bg int32
	var bh, iI, iJ, iK, ao, fj, aP, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, bi, fw, fx, bY, fy, fz, bZ, fA, iL, fB, iM, ap, iN int32
	var iO, aQ, fC, bj, fD, iP, fE, iQ, iR, iS, b0, bk, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, n, o, p, q, r, s, t, u, v int32
	var fQ, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, fR, cc, cd, ce int32
	var fS, fT, iT, iU, iV, iW, iX, fU, bl, bm, fV, fW, fX, fY, fZ, cf int32
	var iY, aR, bn, aq, aa, iZ, f0, i0, i1, i2, i3, i4, cg, f1, f2, ch int32
	var i5, f3, ci, f4, i6, i7, cj, f5, f6, bo, f7, f8, f9, bp, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, ab, F, gj, gk, i8, aS, aT, aU, G int32
	var B, H, I, J, K, ax, L, N, O, P, Q, R, gl, bq, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var ac, ar, ad, as, i9, gF, aV, br, ck, ja, cl, cm int32
	var gG, gH int64
	_, _, _, _, _, _, _, _, _, _ = g1, hp, hs, hF, h1, h8, ic, in, iD, iX
	cn = 0
	gI = m.G0
	j = gI - 176
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+172)) = cn
	co = j + 164
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gJ {
	case 0:
		goto aO
	case 1:
		goto aP
	case 2:
		goto aQ
	default:
		cl = j
		cm = cn
	}
V:
	m.G0 = cl + 176
	return cm
W:
	ja = *(*int32)(unsafe.Add(a, uint32(ck)+172))
	cl = ck
	cm = ja
	goto V
i:
	*(*int32)(unsafe.Add(a, uint32(aV)+56)) = -1
	Fn8289(m, aV)
	a = m.M
	ck = br
	goto W
b:
	i9 = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	if i9 == 0 {
		aV = ac
		br = ad
		goto i
	}
	gF = m.G1
	Fn8445(m)
	a = m.M
	Fn8278(m, gF+41508, as, gF+3209)
	a = m.M
	aV = ac
	br = ad
	goto i
d:
	gl = *(*int32)(unsafe.Add(a, uint32(B)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = ax
	if bq == 0 {
		goto q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gm {
		goto q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gn
	if gn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
q:
	if L == 0 {
		goto r
	}
	gp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gp {
		goto r
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gq
	if gq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	if N == 0 {
		goto s
	}
	gr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gr {
		goto s
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gs
	if gs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	if O == 0 {
		goto t
	}
	gt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gt {
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gu
	if gu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	gv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gv {
		goto u
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gw
	if gw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if R == 0 {
		goto v
	}
	gx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gx {
		goto v
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gy
	if gy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gz {
		goto w
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gA
	if gA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	gB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gB {
		goto x
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gC
	if gC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if P == 0 {
		ac = G
		ar = B
		ad = I
		as = K
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gD {
		ac = G
		ar = B
		ad = I
		as = K
		goto b
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gE
	if gE != 0 {
		ac = G
		ar = B
		ad = I
		as = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ac = G
	ar = B
	ad = I
	as = K
	goto b
f:
	aU = 0
	G = l0
	B = l1
	H = aU
	I = j
	J = aU
	K = aS
	ax = ay
	L = S
	N = T
	O = aU
	P = aT
	Q = aU
	R = aU
	goto d
c:
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(F)+172)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < gk {
		aV = ab
		br = F
		goto i
	}
	i8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i8))) = gk + 1
	aV = ab
	br = F
	goto i
X:
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
	ab = gg
	F = gh
	goto c
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	iY = m.G74
	aR = 0
	bn = 498
	if cf == aR {
		aS = bn
		aT = aR
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(iY)))
	if aq != aa {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	bo = cf
aS:
	f7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f7 {
		goto y
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = f8
	if f8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
y:
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = ay
	if bp == 0 {
		goto z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ga {
		goto z
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gb
	if gb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	if S == 0 {
		goto A
	}
	gc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gc {
		goto A
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gd
	if gd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if T == 0 {
		ab = l0
		F = j
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ge {
		ab = l0
		F = j
		goto c
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gf
	if gf != 0 {
		ab = l0
		F = j
		goto c
	}
	gg = l0
	gh = j
	gi = T
	goto X
Z:
	fZ = 0
	G = d
	B = f
	H = fV
	I = b
	J = fW
	K = fX
	ax = g
	L = h
	N = i
	O = e
	P = fY
	Q = fZ
	R = fZ
	goto d
j:
	fV = 0
	fW = l
	fX = bl
	fY = bm
	goto Z
B:
	fS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fS {
		goto aa
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fT
	if fT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	iT = Fn8444(m)
	a = m.M
	if iT != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cc
	iU = m.G1
	iV = m.G39
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, iU+49410, b+144)
	a = m.M
aT:
	fU = 0
	G = d
	B = f
	H = fU
	I = b
	J = fU
	K = bJ
	ax = g
	L = h
	N = i
	O = e
	P = 0
	Q = ce
	R = at
	goto d
C:
	fR = 0
	G = b1
	B = b2
	H = b3
	I = b4
	J = fR
	K = b5
	ax = b6
	L = b7
	N = b8
	O = b9
	P = ca
	Q = cb
	R = fR
	goto d
a:
	fQ = 0
	b1 = n
	b2 = o
	b3 = fQ
	b4 = p
	b5 = q
	b6 = r
	b7 = s
	b8 = t
	b9 = u
	ca = v
	cb = fQ
	goto C
ab:
	n = d
	o = f
	p = b
	q = fP
	r = g
	s = h
	t = i
	u = e
	v = 0
	goto a
ac:
	n = fI
	o = fJ
	p = fK
	q = 516
	r = fL
	s = fM
	t = fN
	u = fO
	v = 0
	goto a
ad:
	d = l0
	f = l1
	b = j
	c = k
	bz = cQ
	ha = co
	hb = co
	g = cR
	h = cS
	i = cT
	e = cU
	aY = cV
	cX = cW
ae:
	switch bz {
	case 0:
		goto aU
	default:
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if iM == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iO = m.G22
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if iN != iO {
		goto aV
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if fC <= bj {
		goto af
	}
	if bj <= fC>>1 {
		goto af
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fD + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bj + 1
	iP = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(iP+bj<<2))) = aQ
g:
	bz = 0
	goto ae
ag:
	g8 = *(*int32)(unsafe.Add(a, uint32(k)+68))
	g9 = *(*int32)(unsafe.Add(a, uint32(k)+64))
	cQ = 1
	cR = cM
	cS = cN
	cT = cO
	cU = cP
	cV = g8
	cW = g9
	goto ad
aQ:
	cI = *(*int32)(unsafe.Add(a, uint32(k)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+48))
	gH = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = gH
	cK = *(*int32)(unsafe.Add(a, uint32(k)+60))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = gH
	if l2 != 0 {
		cM = cL
		cN = cI
		cO = cK
		cP = cJ
		goto ag
	}
	n = l0
	o = l1
	p = j
	q = 520
	r = cL
	s = cI
	t = cK
	u = cJ
	v = 0
	goto a
aP:
	cE = *(*int32)(unsafe.Add(a, uint32(k)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+48))
	gG = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = gG
	cG = *(*int32)(unsafe.Add(a, uint32(k)+60))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = gG
	if l2 == 0 {
		fI = l0
		fJ = l1
		fK = j
		fL = cH
		fM = cE
		fN = cG
		fO = cF
		goto ac
	}
	cM = cH
	cN = cE
	cO = cG
	cP = cF
	goto ag
aO:
	gK = m.G5
	if l2 == gK {
		goto aX
	}
	cp = 495
	if l2 == 0 {
		ac = l0
		ar = l1
		ad = j
		as = cp
		goto b
	}
	gL = m.G1
	gM = m.G26
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.Env.PyErr_SetString(m, gN, gL+35711)
	a = m.M
	ac = l0
	ar = l1
	ad = j
	as = cp
	goto b
aX:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+44))
	gO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gP = m.G22
	if gO != gP {
		goto aY
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if cq <= gQ>>1 {
		goto aZ
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cr
	gR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(gR+cr<<2)))
	aW = gS
ah:
	if aW != 0 {
		goto a0
	}
	ac = l0
	ar = l1
	ad = j
	as = 496
	goto b
aY:
	gU = Fn8490(m, ae)
	a = m.M
	aW = gU
	goto ah
aZ:
	gT = Fn8489(m, ae)
	a = m.M
	aW = gT
	goto ah
a0:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = aW
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bs = gV
a1:
	af = *(*int32)(unsafe.Add(a, uint32(bs)))
	if af == 0 {
		goto a2
	}
	gW = m.G5
	if af != gW {
		goto a3
	}
a2:
	cs = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if cs != 0 {
		bs = cs
		goto a1
	}
	bt = 0
	ay = bt
	S = bt
	T = bt
a4:
	gY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(gY)+28))
	if ag != 0 {
		goto a5
	}
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = cv + 52513
	gZ = m.G9
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, cv+59457, j)
	a = m.M
	goto Y
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ct + 1
a6:
	bu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cu + 1
a7:
	gX = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	ay = af
	S = bu
	T = gX
	goto a4
a5:
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw + 1
a8:
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+164)) = g2
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = ag
	U = m.Env.PyObject_VectorcallMethod(m, g4, j+160, int32(-2147483646), int32(0))
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto ai
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	if U == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	cz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g5 = m.G22
	if cz == g5 {
		goto a9
	}
	g6 = m.G16
	if cz != g6 {
		goto ba
	}
a9:
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if cA <= 1073741823 {
		goto bb
	}
	bw = U
	bx = 0
	by = 0
aj:
	cQ = 0
	cR = ay
	cS = S
	cT = T
	cU = bw
	cV = bx
	cW = by
	goto ad
ba:
	bv = 0
	cC = 502
	aX = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if aX == bv {
		aS = cC
		aT = bv
		goto f
	}
	az = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(g7)+112))
	if cD == az {
		G = l0
		B = l1
		H = az
		I = j
		J = az
		K = cC
		ax = ay
		L = S
		N = T
		O = aX
		P = bv
		Q = az
		R = az
		goto d
	}
	bw = aX
	bx = cD
	by = -1
	goto aj
bb:
	*(*int32)(unsafe.Add(a, uint32(U))) = cA + 1
	cB = 0
	bw = U
	bx = cB
	by = cB
	goto aj
bc:
	n = d
	o = f
	p = b
	q = 522
	r = g
	s = h
	t = i
	u = e
	v = fH
	goto a
aU:
	ah = cX
bd:
	if aY != 0 {
		goto be
	}
	hc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hd = m.G22
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hc != hd {
		goto bf
	}
	if cY <= ah {
		goto k
	}
	he = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(he+ah<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if cZ < 1073741824 {
		c1 = cZ
		bC = bA
		goto ak
	}
	bD = bA
al:
	l = bD
	aA = ah + 1
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hi = m.G16
	if dc == hi {
		goto bh
	}
	hj = m.G22
	if dc != hj {
		goto bi
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dd != 3 {
		aB = dd
		goto am
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < df {
		bE = de
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = df + 1
	hk = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = hk
bj:
	a0 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dg {
		dh = bE
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dg + 1
	hl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dh = hl
bk:
	bF = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	di = *(*int32)(unsafe.Add(a, uint32(bF)))
	if di <= 1073741823 {
		bI = bF
		dq = di
		dr = aZ
		ds = a0
		goto an
	}
	aC = bF
	aD = aZ
	aE = a0
ao:
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dt {
		aG = aC
		aH = aD
		aI = aE
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	if du == 0 {
		dB = aC
		dC = l
		dD = aD
		dE = aE
		goto ap
	}
	aG = aC
	aH = aD
	aI = aE
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	if a4 == 0 {
		goto D
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dF {
		goto D
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dG
	if dG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	if a5 == 0 {
		goto E
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dH {
		goto E
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dI
	if dI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	if a6 == 0 {
		goto F
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dJ {
		goto F
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dK
	if dK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(f)+92))
	bK = hz
bl:
	ai = *(*int32)(unsafe.Add(a, uint32(bK)))
	if ai == 0 {
		goto bm
	}
	hA = m.G5
	if ai != hA {
		goto bn
	}
bm:
	dL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if dL != 0 {
		bK = dL
		goto bl
	}
	bL = 0
	aj = bL
	x = bL
	y = bL
bo:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dO + 1
bp:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	if dP != 0 {
		goto bq
	}
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dQ + 20431
	hD = m.G9
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, dQ+59457, b+96)
	a = m.M
br:
	d8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d8 {
		goto h
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d9
	if d9 != 0 {
		goto h
	}
	ea = C
bs:
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
h:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+88))
	hN = m.G74
	if bN == 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	V = *(*int32)(unsafe.Add(a, uint32(hN)))
	if al != V {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	a7 = bN
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
G:
	ek = *(*int32)(unsafe.Add(a, uint32(f)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aj
	if a8 == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
H:
	if x == 0 {
		goto I
	}
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto I
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if y == 0 {
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ep {
		goto e
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eq
	if eq == 0 {
		goto aq
	}
e:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if hX != 0 {
		goto bv
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if hY != 0 {
		ah = aA
		goto bd
	}
bv:
	am = *(*int32)(unsafe.Add(a, uint32(ey)+28))
	if am != 0 {
		goto bw
	}
	ez = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ez + 52513
	hZ = m.G9
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, ez+59457, b+16)
	a = m.M
	n = d
	o = f
	p = b
	q = 511
	r = g
	s = h
	t = i
	u = e
	v = 0
	goto a
k:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto ar
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	if h == 0 {
		goto J
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if g == 0 {
		goto K
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		goto K
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if i == 0 {
		ab = d
		F = b
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		ab = d
		F = b
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = db
	if db == 0 {
		gg = d
		gh = b
		gi = i
		goto X
	}
	ab = d
	F = b
	goto c
be:
	c2 = m.T0[aY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if c2 != 0 {
		l = c2
		aA = ah
		goto bg
	}
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto k
	}
	hf = m.G37
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = Fn8302(m, c3, hg)
	a = m.M
	if hh != 0 {
		goto bx
	}
	n = d
	o = f
	p = b
	q = 502
	r = g
	s = h
	t = i
	u = e
	v = 0
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(bC))) = c1 + 1
	bD = bC
	goto al
bf:
	if cY <= ah {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+16+ah<<2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < c0 {
		bD = bB
		goto al
	}
	c1 = c0
	bC = bB
	goto ak
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ap:
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	aG = dB
	aH = dD
	aI = dE
	goto l
bi:
	bJ = 502
	w = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if w != 0 {
		goto by
	}
	bl = bJ
	bm = 0
	goto j
an:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dq + 1
	aC = bI
	aD = dr
	aE = ds
	goto ao
bz:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dn + 1
bA:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	do = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < do {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = do + 1
bB:
	bH = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= dp {
		aC = bH
		aD = a1
		aE = a2
		goto ao
	}
	bI = bH
	dq = dp
	dr = a1
	ds = a2
	goto an
am:
	if aB < 4 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	hm = m.G1
	hn = m.G39
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_Format(m, ho, hm+98481, b+112)
	a = m.M
	bl = 502
	bm = 0
	goto j
bh:
	dj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dj == 3 {
		goto bz
	}
	aB = dj
	goto am
bC:
	bG = 0
	dk = 502
	if aB < bG {
		bl = dk
		bm = bG
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	dl = m.G1
	if aB == 1 {
		goto bD
	}
	dm = 26280
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl + dm
	hq = m.G39
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, dl+49410, b+128)
	a = m.M
	bl = dk
	bm = bG
	goto j
bD:
	dm = 99017
	goto bE
by:
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	ht = m.G1
	dx = 0
	hu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(hu)+112))
	at = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if at == 0 {
		cc = ht + 26280
		cd = 0
		ce = dx
		goto B
	}
	hv = m.G1
	au = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if au == 0 {
		cc = hv + 99017
		cd = 1
		ce = dx
		goto B
	}
	hw = m.G1
	aF = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aF == 0 {
		cc = hw + 26280
		cd = 2
		ce = au
		goto B
	}
	dy = 0
	hx = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	hy = Fn8441(m, hx, 3)
	a = m.M
	if !(dy <= hy) {
		G = d
		B = f
		H = aF
		I = b
		J = dy
		K = bJ
		ax = g
		L = h
		N = i
		O = e
		P = w
		Q = au
		R = at
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dz {
		aG = aF
		aH = at
		aI = au
		goto l
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dA
	if dA != 0 {
		aG = aF
		aH = at
		aI = au
		goto l
	}
	dB = aF
	dC = w
	dD = at
	dE = au
	goto ap
bn:
	dM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dM {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dM + 1
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dN {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dN + 1
bG:
	hB = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aj = ai
	x = bM
	y = hB
	goto bo
aq:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = C
	hG = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[53])))
	if ak == 0 {
		goto br
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dR + 1
bH:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[54])))
	z = m.Env.PyObject_VectorcallMethod(m, hI, b+160, int32(-2147483647), ak)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		goto at
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	dU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dU {
		goto au
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dV
	if dV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
au:
	if z == 0 {
		goto h
	}
	hJ = m.G33
	if z == hJ {
		goto av
	}
	hK = m.G34
	if z == hK {
		goto av
	}
	hL = m.G5
	if z != hL {
		goto bI
	}
av:
	hM = m.G33
	dX = base.B2i32(z == hM)
bJ:
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dY {
		goto aw
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dZ
	if dZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aw:
	if dX == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
bK:
	if x == 0 {
		goto L
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d0 {
		goto L
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d1
	if d1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	if aj == 0 {
		goto M
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d2 {
		goto M
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d3
	if d3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
M:
	if y == 0 {
		goto e
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		goto e
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d5
	if d5 != 0 {
		goto e
	}
	goto aq
bL:
	d6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d6 {
		goto h
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d7
	if d7 != 0 {
		goto h
	}
	ea = z
	goto bs
bI:
	dW = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if dW < 0 {
		goto bL
	}
	dX = dW
	goto bJ
m:
	er = *(*int32)(unsafe.Add(a, uint32(f)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = aj
	if a9 == 0 {
		goto N
	}
	es = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < es {
		goto N
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = et
	if et != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
N:
	if x == 0 {
		goto O
	}
	eu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eu {
		goto O
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ev
	if ev != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	aJ = 0
	ba = 505
	if y == aJ {
		n = d
		o = f
		p = b
		q = ba
		r = g
		s = h
		t = i
		u = e
		v = aJ
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ew {
		n = d
		o = f
		p = b
		q = ba
		r = g
		s = h
		t = i
		u = e
		v = aJ
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ex
	if ex != 0 {
		n = d
		o = f
		p = b
		q = ba
		r = g
		s = h
		t = i
		u = e
		v = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = d
	o = f
	p = b
	q = ba
	r = g
	s = h
	t = i
	u = e
	v = aJ
	goto a
bt:
	hO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hO)+84))
	if eb&67108864 == 0 {
		goto bM
	}
	hP = Fn8437(m, al, V)
	a = m.M
	bR = hP
ax:
	if bR == 0 {
		goto m
	}
ay:
	eg = *(*int32)(unsafe.Add(a, uint32(f)+88))
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = eh
	if eg == eh {
		goto G
	}
	a7 = eg
	goto bu
bM:
	hQ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+84))
	if -1 < hR {
		goto n
	}
	if -1 < eb {
		goto n
	}
	hS = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if hS&1073741824 == 0 {
		goto n
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if hT&64 == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(al)+172))
	if bO == 0 {
		goto bN
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if ec < 1 {
		goto m
	}
	bP = bO + 16
	ed = ec
bO:
	hU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if hU == V {
		goto ay
	}
	ee = ed + -1
	if ee == 0 {
		goto m
	}
	bP = bP + 4
	ed = ee
	goto bO
n:
	hW = m.Env.PyErr_GivenExceptionMatches(m, al, V)
	a = m.M
	bR = hW
	goto ax
bN:
	bQ = al
bP:
	if bQ == 0 {
		goto bQ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bQ)+128))
	if ef != V {
		bQ = ef
		goto bP
	}
	goto ay
bQ:
	hV = m.G30
	bR = base.B2i32(V == hV)
	goto ax
bw:
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eA {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eA + 1
bR:
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h2
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	av = 0
	eB = m.Env.PyObject_VectorcallMethod(m, h4, b+160, int32(-2147483646), av)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eC {
		goto az
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eD
	if eD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
az:
	if eB == 0 {
		n = d
		o = f
		p = b
		q = 511
		r = g
		s = h
		t = i
		u = e
		v = av
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eB
	if bb == 0 {
		goto P
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	if h5 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(eG)+28))
	if D != 0 {
		goto bS
	}
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eH + 52513
	h6 = m.G9
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, eH+59457, b+64)
	a = m.M
	n = d
	o = f
	p = b
	q = 513
	r = g
	s = h
	t = i
	u = e
	v = av
	goto a
o:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	if aK != 0 {
		goto bT
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eX + 50928
	il = m.G9
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, eX+59457, b+32)
	a = m.M
	n = d
	o = f
	p = b
	q = 514
	r = g
	s = h
	t = i
	u = e
	v = av
	goto a
bS:
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		bc = D
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eI + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(h9)+28))
	if eJ != 0 {
		bc = eJ
		goto aA
	}
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eK + 52513
	ia = m.G9
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, eK+59457, b+80)
	a = m.M
	eO = 513
bU:
	b1 = d
	b2 = f
	b3 = 0
	b4 = b
	b5 = eO
	b6 = g
	b7 = h
	b8 = i
	b9 = e
	ca = av
	cb = D
	goto C
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	ii = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ii
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = D
	eP = m.Env.PyObject_VectorcallMethod(m, ik, b+160, int32(-2147483645), int32(0))
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eQ {
		goto aB
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eR
	if eR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	eS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eS {
		goto aC
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aC:
	if eP == 0 {
		fP = eN
		goto ab
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eP
	eU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eU {
		goto o
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = eV
	if eV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto o
aA:
	id = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[57])))
	ie = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if eM == 0 {
		goto bW
	}
	ig = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, bc, eL)
	a = m.M
	aw = ig
bX:
	eN = 513
	if aw != 0 {
		goto bV
	}
	eO = eN
	goto bU
bW:
	ih = m.Env.PyObject_GetAttr(m, bc, eL)
	a = m.M
	aw = ih
	goto bX
bT:
	io = m.G5
	if aK == io {
		bV = eW
		goto bY
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eY {
		W = aK
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eY + 1
	ip = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+16))
	W = iq
bZ:
	ir = *(*int32)(unsafe.Add(a, uint32(W)+4))
	is = m.G32
	if ir == is {
		goto b0
	}
	X = 0
	bd = ha
	an = W
	be = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	it = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iu
	A = Fn8271(m, an, bd, be)
	a = m.M
	if X == 0 {
		goto R
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e3 {
		goto R
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e4
	if e4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto aD
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aD:
	e7 = 514
	if A == 0 {
		fP = e7
		goto ab
	}
	iv = m.G33
	if A == iv {
		goto aE
	}
	iw = m.G34
	if A == iw {
		goto aE
	}
	ix = m.G5
	if A != ix {
		goto b1
	}
aE:
	iy = m.G33
	fa = base.B2i32(A == iy)
b2:
	fb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fb {
		goto aF
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fc
	if fc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	if fa == 0 {
		goto aG
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = iz
bY:
	iA = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if iA == 0 {
		goto b3
	}
	bf = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	if bf != 0 {
		goto b4
	}
	fd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fd + 6703
	iB = m.G9
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, fd+59457, b+48)
	a = m.M
	n = d
	o = f
	p = b
	q = 516
	r = g
	s = h
	t = i
	u = e
	v = av
	goto a
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fA {
		fB = bZ
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fA + 1
	iL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fB = iL
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	Fn8300(m, d+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 2
	cl = b
	cm = fB
	goto V
aG:
	bz = 1
	cX = aA
	goto ae
b4:
	fe = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fe {
		Y = bf
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fe + 1
	iE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+20))
	Y = iF
b6:
	iG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iH = m.G32
	if iG == iH {
		goto b7
	}
	Z = Y
	E = 0
	bg = -2147483647
	bh = hb
S:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
	iI = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iJ
	iK = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[58])))
	if ao == 0 {
		fr = Z
		fs = E
		goto b8
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fj {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fj + 1
b9:
	aP = m.Env.PyObject_Vectorcall(m, Z, bh, bg, ao)
	a = m.M
	if E == 0 {
		goto T
	}
	fk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fk {
		goto T
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fl
	if fl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	fm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fm {
		goto aH
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fn
	if fn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aH:
	fo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fo {
		goto aI
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fp
	if fp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aI:
	if aP != 0 {
		goto ca
	}
	fq = 0
	fr = fq
	fs = fq
b8:
	b1 = d
	b2 = f
	b3 = fr
	b4 = b
	b5 = 516
	b6 = g
	b7 = h
	b8 = i
	b9 = e
	ca = 0
	cb = fs
	goto C
cb:
	fV = e8
	fW = A
	fX = e7
	fY = 0
	goto Z
b0:
	aL = *(*int32)(unsafe.Add(a, uint32(W)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eZ + 1
cc:
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e0 + 1
cd:
	bT = 3
	bU = b + 160
	e1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e1 {
		X = aM
		bd = bU
		an = aL
		be = bT
		goto Q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e2
	if e2 != 0 {
		X = aM
		bd = bU
		an = aL
		be = bT
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	X = aM
	bd = bU
	an = aL
	be = bT
	goto Q
b1:
	e8 = 0
	e9 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if e9 < e8 {
		goto cb
	}
	fa = e9
	goto b2
b7:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ff {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ff + 1
ce:
	fg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fg {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fg + 1
cf:
	bW = 2
	bX = b + 160
	fh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fh {
		Z = aN
		E = aO
		bg = bW
		bh = bX
		goto S
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fi
	if fi != 0 {
		Z = aN
		E = aO
		bg = bW
		bh = bX
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Z = aN
	E = aO
	bg = bW
	bh = bX
	goto S
ca:
	ft = Fn8443(m, d, aP, b+172)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fu {
		goto aJ
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fv
	if fv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aJ:
	if ft == 1 {
		goto cg
	}
	if ft != 0 {
		fI = d
		fJ = f
		fK = b
		fL = g
		fM = h
		fN = i
		fO = e
		goto ac
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto aG
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aA
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bi == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 1
	ck = b
	goto W
aL:
	goto bc
aV:
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ap
	b0 = 0
	bk = m.Env.PyObject_VectorcallMethod(m, iS, b+160, int32(-2147483646), b0)
	a = m.M
	if bk == b0 {
		fH = b0
		goto aL
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fF {
		goto g
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fG
	if fG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto g
af:
	fE = 0
	iQ = m.Env.PyList_Append(m, ap, aQ)
	a = m.M
	if fE <= iQ {
		goto g
	}
	fH = fE
	goto aL
aR:
	iZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(iZ)+84))
	if f0&67108864 == 0 {
		goto ch
	}
	i0 = Fn8437(m, aq, aa)
	a = m.M
	cj = i0
aM:
	if cj == 0 {
		aS = bn
		aT = aR
		goto f
	}
aN:
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = f6
	if f5 == f6 {
		goto y
	}
	bo = f5
	goto aS
ch:
	i1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+84))
	if -1 < i2 {
		goto p
	}
	if -1 < f0 {
		goto p
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if i3&1073741824 == 0 {
		goto p
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if i4&64 == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if cg == 0 {
		goto ci
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if f1 < 1 {
		aS = bn
		aT = aR
		goto f
	}
	f2 = f1
	ch = cg + 16
cj:
	i5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if i5 == aa {
		goto aN
	}
	f3 = f2 + -1
	if f3 == 0 {
		aS = bn
		aT = aR
		goto f
	}
	f2 = f3
	ch = ch + 4
	goto cj
p:
	i7 = m.Env.PyErr_GivenExceptionMatches(m, aq, aa)
	a = m.M
	cj = i7
	goto aM
ci:
	ci = aq
ck:
	if ci == 0 {
		goto cl
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ci)+128))
	if f4 != aa {
		ci = f4
		goto ck
	}
	goto aN
cl:
	i6 = m.G30
	cj = base.B2i32(aa == i6)
	goto aM
}
func Fn9340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fj, b, ay, fk, az, bQ, a3, bR, a4, bS, a5, bT, a6, bU, a7, bV int32
	var a8, bW, a9, fl, fm, ba, bX, bb, bY, bc, bZ, bd, b0, be, b1, bf int32
	var b2, aA, fn, fo, fp, bg, fq, fr, b3, bh, b4, bi, fs, b5, b6, bj int32
	var N, O, ft, fu, fv, fw, b7, i, r, fx, b8, c, g, b9, ca, cb int32
	var cc, aB, cd, fy, ce, cf, G, fz, fA, cg, ch, ci, cj, H, ck, fB int32
	var ai, fC, fD, fE, fF, fG, s, cl, cm, fH, fI, cn, aj, aC, co, bk int32
	var cp, cq, cr, bl, bm, bn, aD, cs, d, e, bo, fJ, fK, ct, cu, cv int32
	var fL, fM, fN, aE, fO, fP, cw, cx, cy, fQ, fR, fS, fT, cz, fU, cA int32
	var fV, fW, A, ak, fX, fY, aF, bp, cB, cC, cD, cE, al, P, cF, cG int32
	var am, cH, cI, cJ, cK, cL, cM, bq, cN, cO, br, fZ, f0, cP, cQ, f1 int32
	var f2, cR, f3, cS, f4, cT, cU, cV, f5, f6, cW, j, cX, cY, f7, f8 int32
	var cZ, f9, ga, c0, gb, c1, gc, gd, I, c2, ge, gf, c3, gg, gh, c4 int32
	var gi, gj, c5, c6, c7, gk, bs, gl, c8, gm, gn, gp, gq, Q, c9, gr int32
	var gs, aG, gt, gu, an, da, db, gv, gw, dc, dd, gx, de, gy, gz, df int32
	var gA, dg, gB, gC, dh, gD, di, gE, gF, B, ao, bt, gG, gH, gI, dj int32
	var gJ, dk, gK, gL, gM, gN, bu, dl, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var bv, gW, gX, dm, aH, dn, do, dp, gY, gZ, dq, dr, ds, dt, g0, g1 int32
	var du, g2, E, dv, g3, dw, g4, g5, aI, dx, dy, dz, dA, bw, g6, dB int32
	var g7, dC, dD, g8, dE, g9, dF, ha, dG, dH, dI, bx, by, bz, h, f int32
	var dJ, hb, dK, hc, hd, he, dL, hf, hg, dM, hh, dN, dO, dP, dQ, J int32
	var dR, dS, hi, hj, bA, bB, dT, dU, hk, aJ, aK, ap, bC, bD, bE, bF int32
	var dV, R, S, dW, dX, dY, K, dZ, d0, bG, t, u, hl, bH, d1, d2 int32
	var bI, d3, d4, d5, hm, hn, aq, d6, d7, d8, d9, ea, eb, ho, hp, bJ int32
	var hq, hr, C, ec, hs, ht, T, ar, ed, ee, bK, bL, ef, eg, L, aL int32
	var as, aM, hu, hv, eh, ei, ej, ek, bM, el, em, at, en, hw, F, eo int32
	var hx, hy, aN, ep, eq, er, es, et, eu, ev, ew, ex, bN, v, w, x int32
	var y, z, k, l, n, o, p, q, ey, U, V, D, W, X, Y, Z int32
	var aa, ab, aO, ez, eA, aP, eB, eC, eD, eE, eF, ac, ad, ae, af, ag int32
	var au, av, ah, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, aQ, eU, eV, aR, eW, eX, aS, eY, eZ, aT, e0, e1, aU, e2, e3 int32
	var aV, e4, e5, aw, aW, hz, hA, hB, aX, e6, e7, aY, e8, e9, aZ, fa int32
	var fb, a0, fc, fd, a1, fe, ff, a2, fg, fh, fi, ax int32
	var bO, hC, hD, hE, bP int64
	_, _, _, _ = fp, fz, he, hB
	fj = m.G0
	b = fj - 160
	m.G0 = b
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	ay = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fk
	hC = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hE
	if l3 == 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto g
	}
	if az == 0 {
		goto M
	}
	bQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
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
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 7496
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 26280
	fn = m.G26
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aA+98397, b+16)
	a = m.M
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aY == 0 {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e8 {
		goto l
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e9
	if e9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ == 0 {
		goto m
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fa {
		goto m
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fb
	if fb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a0 == 0 {
		goto n
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fc {
		goto n
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fd
	if fd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a1 == 0 {
		goto o
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fe {
		goto o
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ff
	if ff != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a2 == 0 {
		goto p
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fg {
		goto p
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fh
	if fh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
p:
	fi = m.G1
	Fn9099(m, fi+7469, 1400, fi+1117)
	a = m.M
	ax = 0
i:
	m.G0 = b + 160
	return ax
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aX == 0 {
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e6 {
		goto h
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e7
	if e7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 6
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW + 7496
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW + 26280
	hz = m.G26
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, aW+98397, b+48)
	a = m.M
	goto g
aC:
	aw = O + 2
	goto e
aD:
	aw = O + 3
	goto e
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+132))
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ca + 1
aE:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cb + 1
aF:
	cc = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[64])))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[65])))
	if cd < 1 {
		goto S
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if fy != 28 {
		goto S
	}
	ce = m.G1
	cf = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[65]))) = cf
	G = *(*int32)(unsafe.Add(a, uint32(ce+971332+cf<<2)+2852))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 0
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bP
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(G))) = bP
	fz = m.Env.PyObject_Init(m, G, aB)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	H = G
aG:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = r
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ck + 1
aH:
	fB = m.G2
	ai = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[66])))
	fD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[67])))
	fE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[68])))
	fF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[69])))
	fG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[70])))
	s = Fn9308(m, fC, fB+4931, fD, H, fE, fF, fG)
	a = m.M
	if s == 0 {
		aj = H
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto T
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	fH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fI = m.G19
	if fH != fI {
		goto aI
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if cn <= 1073741823 {
		goto aJ
	}
	d = s
r:
	e = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	if e != 0 {
		goto aK
	}
	dW = d
	dX = 0
	dY = 1403
aL:
	v = 0
	w = dW
	x = dX
	y = dY
	z = i
b:
	k = 0
	l = v
	n = w
	o = x
	p = y
	q = z
a:
	ey = 0
	U = k
	V = l
	D = ey
	W = n
	X = o
	Y = g
	Z = p
	aa = q
	ab = ey
f:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aO == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
s:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aP == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	if D == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	eF = m.G1
	Fn9099(m, eF+7469, Z, eF+1117)
	a = m.M
	ac = U
	ad = V
	ae = 0
	af = W
	ag = X
	au = Y
	av = aa
	ah = ab
U:
	if af == 0 {
		goto v
	}
	eG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eG {
		goto v
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eH
	if eH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	if ag == 0 {
		goto w
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eI {
		goto w
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eJ
	if eJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eK {
		goto x
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eL
	if eL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if ac == 0 {
		goto y
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eM {
		goto y
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eN
	if eN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if ah == 0 {
		goto z
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eO {
		goto z
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eP
	if eP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	eQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eQ {
		goto V
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eR
	if eR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
V:
	eS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eS {
		goto W
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eT
	if eT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ == 0 {
		goto A
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eU {
		goto A
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eV
	if eV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR == 0 {
		goto B
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eW {
		goto B
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eX
	if eX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS == 0 {
		goto C
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eY {
		goto C
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eZ
	if eZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aT == 0 {
		goto D
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e0 {
		goto D
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e1
	if e1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == 0 {
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e2 {
		goto E
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e3
	if e3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aV == 0 {
		ax = ae
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e4 {
		ax = ae
		goto i
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e5
	if e5 != 0 {
		ax = ae
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ax = ae
	goto i
X:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bj = l2
		goto aM
	}
	bh = b + 112 + l2<<2
	b4 = b3
	bi = l2
aN:
	fs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if fs == 0 {
		aw = bi
		goto e
	}
	b5 = bi + 1
	b6 = b4 + -1
	if b6 != 0 {
		bh = bh + 4
		b4 = b6
		bi = b5
		goto aN
	}
	bj = b5
aM:
	if uint32(l2+-3) < 3 {
		goto j
	}
	N = b + 112 + bj<<2
	O = bj
aO:
	ft = *(*int32)(unsafe.Add(a, uint32(N)))
	if ft == 0 {
		aw = O
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if fu != 0 {
		goto aP
	}
	aw = O + 1
	goto e
az:
	bg = 0
	fq = m.G1
	fr = Fn9199(m, l3, bQ, b+80, bg, b+112, l2, az, fq+7496, bg)
	a = m.M
	if fr < bg {
		goto g
	}
	goto X
M:
	if l2 != 6 {
		goto aB
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bX + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bY + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bZ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b0 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b1 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b1 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b2 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b2 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	goto j
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bW + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = 0
	fl = m.G1
	fm = Fn9199(m, l3, bQ, b+80, a9, b+112, l2, az, fl+7496, a9)
	a = m.M
	if fm < a9 {
		goto g
	}
	if 5 < uint32(l2) {
		goto j
	}
	goto X
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bV + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	goto N
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	goto O
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	goto P
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bS {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bS + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	goto Q
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bR {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bR + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	goto R
aP:
	fv = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if fv == 0 {
		goto aC
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if fw == 0 {
		goto aD
	}
	b7 = O + 4
	if b7 != 6 {
		N = N + 16
		O = b7
		goto aO
	}
	goto j
F:
	v = bN
	w = d
	x = e
	y = 1409
	z = i
	goto b
Y:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	t = bG
	u = bG
a2:
	hl = Fn9082(m, K, d0, b+148, b+152, b+156, dZ)
	a = m.M
	switch hl + 1 {
	case 0:
		U = t
		V = h
		D = K
		W = d
		X = e
		Y = g
		Z = 1438
		aa = f
		ab = u
		goto f
	case 1:
		goto a3
	default:
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if t == 0 {
		goto G
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d2
	if d2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if u == 0 {
		goto H
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto H
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d5 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hn, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto Z
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aq != 0 {
		goto a5
	}
	U = bH
	V = h
	D = K
	W = d
	X = e
	Y = g
	Z = 1439
	aa = f
	ab = bI
	goto f
aa:
	K = J
	dZ = dQ
	d0 = 0
	goto Y
d:
	dW = R
	dX = 0
	dY = S
	goto aL
a6:
	bE = 1402
	bF = 0
	if 1073741823 < bm {
		R = bF
		S = bE
		goto d
	}
	dV = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		R = bF
		S = bE
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	R = bF
	S = bE
	goto d
ab:
	if 1073741823 < bn {
		d = aD
		goto r
	}
	cs = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		d = aD
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = aD
	goto r
aI:
	bl = m.Env.PyFrozenSet_New(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if bl == 0 {
		goto a6
	}
	bn = bm
	aD = bl
	goto ab
aJ:
	cr = cn + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = cr
	bn = cr
	aD = s
	goto ab
q:
	aC = 1402
	co = m.G1
	Fn9099(m, co+31178, aC, co+1117)
	a = m.M
	bk = 0
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cp {
		R = bk
		S = aC
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		R = bk
		S = aC
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	R = bk
	S = aC
	goto d
S:
	fA = *(*int32)(unsafe.Add(a, uint32(aB)+152))
	cg = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, aB, 0)
	a = m.M
	if cg != 0 {
		H = cg
		goto aG
	}
	ch = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ci {
		aj = ch
		goto q
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci + 1
	aj = cj
	goto q
aK:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bo
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[72])))
	ct = m.Env.PySequence_Contains(m, d, fK)
	a = m.M
	if !(bo <= ct) {
		v = bo
		w = d
		x = e
		y = 1404
		z = i
		goto b
	}
	if ct != 1 {
		goto a7
	}
	cu = 0
	cv = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[73])))
	fM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[74])))
	fN = m.Env.PyDict_SetItem(m, e, fL, fM)
	a = m.M
	if !(cu <= fN) {
		v = cu
		w = d
		x = e
		y = 1405
		z = i
		goto b
	}
a7:
	aE = 0
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[75])))
	cw = m.Env.PySequence_Contains(m, d, fP)
	a = m.M
	if !(aE <= cw) {
		v = aE
		w = d
		x = e
		y = 1406
		z = i
		goto b
	}
	if cw != 1 {
		goto a8
	}
	cx = 0
	cy = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[76])))
	fR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[74])))
	fS = m.Env.PyDict_SetItem(m, e, fQ, fR)
	a = m.M
	if !(cx <= fS) {
		k = cx
		l = 0
		n = d
		o = e
		p = 1407
		q = i
		goto a
	}
a8:
	fT = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[77])))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if cA == 0 {
		goto a9
	}
	fV = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	A = fV
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	if A == 0 {
		bN = aE
		goto F
	}
	ak = m.Env.PyDict_Copy(m, e)
	a = m.M
	if ak == 0 {
		bN = aE
		goto F
	}
	fX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fY = m.G32
	if fX == fY {
		goto bb
	}
	al = A
	P = 0
	cF = b + 84
	cG = -2147483646
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	am = m.Env.PyObject_VectorcallDict(m, al, cF, cG, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	if P == 0 {
		goto I
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		goto I
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	if cI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cJ {
		goto ac
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cK
	if cK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cL {
		goto ad
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	if cM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ad:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	if am == bq {
		bN = bq
		goto F
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ae:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = br
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[78])))
	cP = m.Env.PySequence_Contains(m, d, f0)
	a = m.M
	if br <= cP {
		goto bd
	}
	v = br
	w = d
	x = e
	y = 1418
	z = i
	goto b
a9:
	fW = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	A = fW
	goto ba
bb:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cB + 1
be:
	cC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cC {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cC + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto af
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	al = aF
	P = bp
	cF = b + 80
	cG = 3
	goto bc
bd:
	if cP != 0 {
		goto bg
	}
	cQ = 0
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[79])))
	cR = m.Env.PySequence_Contains(m, d, f2)
	a = m.M
	if cQ <= cR {
		goto bh
	}
	v = cQ
	w = d
	x = e
	y = 1422
	z = i
	goto b
c:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dJ
	hb = m.G5
	if r != hb {
		goto bi
	}
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dK + 19215
	hc = m.G4
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, dK+98657, b)
	a = m.M
	k = dJ
	l = h
	n = d
	o = e
	p = 1438
	q = f
	goto a
J:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	h = bx
	f = bz
	goto c
bg:
	g8 = m.G34
	dE = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < dE {
		goto bj
	}
	g9 = m.G34
	*(*int32)(unsafe.Add(a, uint32(g9))) = dE + 1
bj:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	ha = m.G34
	if dF <= 1073741823 {
		goto bk
	}
	h = 0
	f = ha
	goto c
bh:
	if cR != 0 {
		h = 0
		f = i
		goto c
	}
	f3 = m.G34
	cS = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < cS {
		goto bl
	}
	f4 = m.G34
	*(*int32)(unsafe.Add(a, uint32(f4))) = cS + 1
bl:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cW = 0
	j = m.Env.PyObject_VectorcallMethod(m, f6, b+80, int32(-2147483645), cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	f7 = m.G34
	if j == 0 {
		k = cW
		l = 0
		n = d
		o = e
		p = 1426
		q = f7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f8 = m.G5
	if j != f8 {
		goto bn
	}
	cZ = m.G5
	f9 = m.G34
	if g == cZ {
		h = cZ
		f = f9
		goto c
	}
	ga = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[81])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if c1 == 0 {
		goto bo
	}
	gc = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, c0)
	a = m.M
	I = gc
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	c2 = 1429
	ge = m.G5
	gf = m.G34
	if I == 0 {
		v = ge
		w = d
		x = e
		y = c2
		z = gf
		goto b
	}
	c3 = 0
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[82])))
	c4 = Fn9228(m, I, gh)
	a = m.M
	gi = m.G5
	gj = m.G34
	if c4 < c3 {
		k = c3
		l = gi
		n = d
		o = e
		p = c2
		q = gj
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c5 {
		goto ai
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c6
	if c6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c7
	if c4 == c7 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gk = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[83])))
	gl = m.G5
	if bs == gl {
		goto bq
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(c8)+84))
	gn = m.G15
	if c8 == gn {
		goto aj
	}
	if gm&268435456 == 0 {
		goto aj
	}
bq:
	gp = m.Env.PyNumber_Remainder(m, bs, g)
	a = m.M
	Q = gp
br:
	c9 = 1430
	gr = m.G5
	gs = m.G34
	if Q == 0 {
		v = gr
		w = d
		x = e
		y = c9
		z = gs
		goto b
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	an = Fn9083(m, gu, b+84, -2147483647, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = an
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < da {
		goto ak
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = db
	if db != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	gv = m.G5
	gw = m.G34
	if an == 0 {
		k = aG
		l = gv
		n = d
		o = e
		p = c9
		q = gw
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto K
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
K:
	gx = m.G33
	de = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < de {
		goto bs
	}
	gy = m.G33
	*(*int32)(unsafe.Add(a, uint32(gy))) = de + 1
bs:
	gz = m.G34
	df = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < df {
		goto al
	}
	gA = m.G34
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = dg
	if dg != 0 {
		goto al
	}
	gB = m.G34
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
al:
	gC = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[71])))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if di == 0 {
		goto bt
	}
	gE = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	B = gE
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	ao = 1432
	bt = 0
	gG = m.G5
	gH = m.G33
	if B == bt {
		k = bt
		l = gG
		n = d
		o = e
		p = ao
		q = gH
		goto a
	}
	gI = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[85])))
	gJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gJ)+64))
	if dk == 0 {
		goto bv
	}
	gK = m.G1
	gL = m.G5
	gM = m.G33
	gN = m.Env.Py_EnterRecursiveCall(m, gK+12836)
	a = m.M
	if gN != 0 {
		k = bt
		l = gL
		n = d
		o = e
		p = ao
		q = gM
		goto a
	}
	bu = 0
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, B, dj, bu)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dl != 0 {
		aH = dl
		goto am
	}
	gO = m.G5
	gP = m.G33
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ != 0 {
		k = bu
		l = gO
		n = d
		o = e
		p = ao
		q = gP
		goto a
	}
	gR = m.G1
	gS = m.G28
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	m.Env.PyErr_SetString(m, gT, gR+47128)
	a = m.M
	gU = m.G5
	gV = m.G33
	k = bu
	l = gU
	n = d
	o = e
	p = ao
	q = gV
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bw:
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g1 = m.G15
	if g0 != g1 {
		goto bx
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		E = j
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = du + 1
	E = j
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = E
	dv = 1434
	g3 = m.G34
	if E == 0 {
		v = j
		w = d
		x = e
		y = dv
		z = g3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	dw = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, g5, b+80, int32(-2147483645), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto ao
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	if dy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dz {
		goto ap
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	if dA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bw
	g6 = m.G34
	if aI == bw {
		k = bw
		l = j
		n = d
		o = e
		p = dv
		q = g6
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	g7 = m.G34
	if 1073741823 < dB {
		h = j
		f = g7
		goto c
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	dD = m.G34
	if dC == 0 {
		bx = j
		by = aI
		bz = dD
		goto J
	}
	h = j
	f = dD
	goto c
bo:
	gd = m.Env.PyObject_GetAttr(m, c, c0)
	a = m.M
	I = gd
	goto bp
aj:
	gq = m.Env.PyUnicode_Format(m, bs, g)
	a = m.M
	Q = gq
	goto br
bt:
	gF = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	B = gF
	goto bu
am:
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto aq
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(aH)))
	gY = m.G33
	gZ = m.G5
	if 1073741823 < dp {
		h = gZ
		f = gY
		goto c
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dq
	dr = m.G33
	ds = m.G5
	if dq == 0 {
		bx = ds
		by = aH
		bz = dr
		goto J
	}
	h = ds
	f = dr
	goto c
bv:
	bv = 0
	gW = m.G5
	gX = m.G33
	dm = m.Env.PyObject_Call(m, B, dj, bv)
	a = m.M
	if dm == bv {
		k = bv
		l = gW
		n = d
		o = e
		p = ao
		q = gX
		goto a
	}
	aH = dm
	goto am
bx:
	g2 = m.Env.PyObject_Str(m, j)
	a = m.M
	E = g2
	goto an
bk:
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dG
	dH = m.G34
	dI = 0
	if dG != 0 {
		h = dI
		f = dH
		goto c
	}
	bx = dI
	by = i
	bz = dH
	goto J
bi:
	dL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hf = m.G23
	hg = m.G1
	if dL == hf {
		goto by
	}
	dM = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[87])))
	hh = m.G18
	if dL != hh {
		goto bz
	}
by:
	dN = m.Env.PyDict_Size(m, r)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		ap = r
		bC = 1
		bD = dN
		goto ar
	}
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dO + dP
	ap = r
	bC = dP
	bD = dN
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	if ap != 0 {
		K = ap
		dZ = bC
		d0 = bD
		goto Y
	}
	v = h
	w = d
	x = e
	y = 1438
	z = f
	goto b
bz:
	if dM == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	dQ = 0
	J = m.Env.PyObject_VectorcallMethod(m, dM, b+80, int32(-2147483647), dQ)
	a = m.M
	if J != 0 {
		goto bB
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dR
	k = dR
	l = h
	n = d
	o = e
	p = 1438
	q = f
	goto a
k:
	ap = aJ
	bC = 0
	bD = aK
	goto ar
bA:
	hk = m.Env.PyObject_GetIter(m, r)
	a = m.M
	aJ = hk
	aK = 0
	goto k
bB:
	dS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hi = m.G16
	if dS == hi {
		goto aa
	}
	hj = m.G22
	if dS == hj {
		goto aa
	}
	bA = m.Env.PyObject_GetIter(m, J)
	a = m.M
	bB = 0
	dT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dT {
		aJ = bA
		aK = bB
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dU
	if dU != 0 {
		aJ = bA
		aK = bB
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aJ = bA
	aK = bB
	goto k
a3:
	ea = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ea {
		goto as
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eb
	if eb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+87)))
	if hp&16 == 0 {
		at = g
		goto bC
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bJ
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[88])))
	C = Fn9080(m, hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	ec = 1443
	if C == bJ {
		U = t
		V = h
		D = bJ
		W = d
		X = e
		Y = g
		Z = ec
		aa = f
		ab = u
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ht = m.G32
	if hs == ht {
		goto bD
	}
	L = C
	aL = -2147483646
	as = 0
	aM = b + 84
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hv
	eh = 0
	ei = Fn9083(m, L, aM, aL, eh)
	a = m.M
	Fn9066(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eh
	ej = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bM
	if ei == bM {
		U = t
		V = h
		D = bM
		W = d
		X = e
		Y = g
		Z = ec
		aa = f
		ab = u
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	at = ei
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	hw = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	if F == 0 {
		goto bF
	}
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eo {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eo + 1
bG:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[91])))
	aN = m.Env.PyObject_VectorcallMethod(m, hy, b+80, int32(-2147483646), F)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto av
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eq
	if eq != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if aN != 0 {
		goto bH
	}
bF:
	U = t
	V = h
	D = 0
	W = d
	X = e
	Y = at
	Z = 1444
	aa = f
	ab = u
	goto f
a5:
	d8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	t = bH
	u = bI
	goto a2
bD:
	T = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ed {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed + 1
bI:
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ee {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ee + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	bK = 3
	bL = b + 80
	ef = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ef {
		L = T
		aL = bK
		as = ar
		aM = bL
		goto L
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eg
	if eg != 0 {
		L = T
		aL = bK
		as = ar
		aM = bL
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	L = T
	aL = bK
	as = ar
	aM = bL
	goto L
bH:
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto ay
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ay:
	ev = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ew {
		ac = t
		ad = h
		ae = ev
		af = d
		ag = e
		au = at
		av = f
		ah = u
		goto U
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = ew + 1
	ac = t
	ad = h
	ae = ex
	af = d
	ag = e
	au = at
	av = f
	ah = u
	goto U
}
func Fn11256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, gC, b, cg, bw, bx, ch, by, ci, bz, cj, gD, gE, ck, gF, cl int32
	var gG, cm, aU, gH, bA, gI, aV, cn, bB, bC, co, bD, cp, gJ, cq, gK int32
	var cr, am, gL, cs, ct, gM, gN, gO, E, cu, aW, gP, c, cv, gQ, cw int32
	var cx, an, gR, gS, cy, cz, cA, cB, cC, F, cD, gT, gU, f, cE, cF int32
	var bE, bF, cG, cH, gV, gW, cI, cJ, aX, cK, gX, cL, bG, cM, cN, ao int32
	var gY, gZ, g0, g1, bH, cO, bI, cP, cQ, g2, g3, g4, bJ, aY, cR, bK int32
	var cS, cT, cU, bL, ap, aq, cV, cW, h, aZ, cX, cY, g5, bM, J, ar int32
	var g6, g7, cZ, c0, c1, c2, c3, as, e, c4, g8, bN, g9, at, c5, c6 int32
	var ha, hb, hc, c7, G, hd, he, bO, bP, c8, c9, da, db, dc, au, aa int32
	var dd, hf, R, de, df, dg, dh, hg, di, hh, dj, hi, hj, dk, dl, dm int32
	var dn, do, dp, hk, hl, dq, g, dr, ds, dt, hm, hn, du, dv, a0, dw int32
	var ho, dx, bQ, dy, dz, av, hp, hq, hr, hs, bR, dA, dB, dC, dD, ht int32
	var hu, hv, dE, a1, dF, bS, dG, dH, bT, dI, aw, ax, dJ, dK, i, bU int32
	var dL, dM, hw, bV, K, ay, hx, hy, dN, dO, dP, dQ, dR, t, v, hz int32
	var dS, hA, dT, hB, hC, dU, dV, dW, dX, hD, dY, hE, dZ, hF, hG, d0 int32
	var d1, d2, d3, d4, hH, d5, hI, d6, hJ, hK, j, hL, hM, d7, d8, d9 int32
	var bW, hN, bX, a2, ea, d, hO, eb, hP, ec, hQ, hR, k, hS, hT, ed int32
	var ee, ef, eg, hU, a3, bY, eh, L, a4, H, ei, ej, hV, hW, ek, hX int32
	var a5, bZ, el, em, en, eo, ep, az, eq, b0, b1, b2, hY, hZ, b3, er int32
	var a6, h0, h1, b4, b5, es, et, h2, h3, h4, h5, eu, ev, h6, b6, h7 int32
	var ew, h8, h9, ia, ib, ab, ic, id, aA, ex, ey, b7, ez, eA, ie, ig int32
	var u, ih, eB, ii, eC, ij, ik, l, eD, il, im, eE, eF, eG, in, a7 int32
	var b8, eH, N, aB, eI, eJ, io, ip, b9, ca, eK, eL, eM, eN, aC, cb int32
	var eO, eP, S, eQ, eR, eS, eT, iq, eU, ir, eV, is, it, eW, eX, eY int32
	var eZ, iu, e0, iv, e1, iw, ix, I, iy, e2, iz, e3, iA, iB, T, e4 int32
	var e5, iC, iD, ac, e6, e7, e8, e9, fa, fb, fc, fd, iE, a8, iF, fe int32
	var iG, iH, O, iI, ff, iJ, fg, iK, iL, fh, fi, fj, fk, iM, fl, iN int32
	var iO, P, iP, fm, iQ, fn, iR, iS, U, fo, fp, fq, fr, fs, ft, aD int32
	var iT, iU, iV, iW, V, iX, fu, iY, fv, iZ, i0, fw, fx, fy, fz, fA int32
	var fB, fC, fD, n, o, p, q, r, s, a9, ba, bb, bc, bd, be, bf int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, i1, fN, w, x, fO, fP, fQ int32
	var fR, cc, fS, i2, fT, fU, fV, fW, fX, fY, fZ, i3, i4, i5, bg, bh int32
	var bi, bj, aE, aF, aG, aH, aI, f0, f1, bk, f2, f3, f4, f5, f6, f7 int32
	var f8, ad, ae, af, ag, ah, ai, y, z, A, B, C, D, f9, ga, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, gb, gc, W, bl, bm, bn, gd int32
	var ge, cd, ce, gf, gg, cf, aj, ak, al, gh, gi, X, Y, gj, gk, Q int32
	var Z, gl, gm, bo, gn, gp, bp, gq, gr, bq, gs, gt, gu, br, i6, i7 int32
	var i8, bs, gv, gw, bt, gx, gy, bu, gz, gA, gB, aT int32
	var i9, ja int64
	_, _, _, _, _, _, _, _, _ = gL, gO, gR, g1, g4, hs, hv, i5, i8
	bv = 0
	gC = m.G0
	b = gC - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	cg = m.G1
	i9 = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ja
	if l3 == bv {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto o
	}
	if bw == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 26280
	gL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aP
	}
	cs = am + 7019
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 2 {
		goto aR
	}
	ct = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gM = m.G26
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, am+98397, b)
	a = m.M
f:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bt == 0 {
		goto p
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gx {
		goto p
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gy
	if gy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bu == 0 {
		goto q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gz {
		goto q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gA
	if gA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
q:
	gB = m.G1
	Fn10864(m, gB+76599, 1499, gB+1359)
	a = m.M
	aT = 0
g:
	m.G0 = b + 176
	return aT
o:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bs == 0 {
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gv {
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gw
	if gw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br + 26280
	i6 = m.G26
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, br+98397, b+112)
	a = m.M
	goto o
e:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[94])))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[95])))
	if cv < 1 {
		goto M
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if gQ != 12 {
		goto M
	}
	cw = m.G1
	cx = cv + -1
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[95]))) = cx
	an = *(*int32)(unsafe.Add(a, uint32(cw+985892+cx<<2)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	gR = m.Env.PyObject_Init(m, an, aW)
	a = m.M
	m.Env.PyObject_GC_Track(m, an)
	a = m.M
	F = an
aT:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gP
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	f = m.Env.PyObject_VectorcallMethod(m, gU, b+144, int32(-2147483646), int32(0))
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto N
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if f != 0 {
		goto aV
	}
	bE = 1534
	bF = F
O:
	cG = m.G1
	Fn10864(m, cG+76599, bE, cG+1359)
	a = m.M
	Q = 0
	Z = bF
h:
	gl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gl {
		goto P
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gm
	if gm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
P:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bo == 0 {
		goto r
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gn {
		goto r
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gp
	if gp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bp == 0 {
		goto s
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gq {
		goto s
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gr
	if gr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
s:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bq == 0 {
		aT = Q
		goto g
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gs {
		aT = Q
		goto g
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gt
	if gt != 0 {
		aT = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aT = Q
	goto g
H:
	switch l2 + -2 {
	case 0:
		bB = bv
		goto Q
	case 1:
		goto aW
	default:
		goto aO
	}
I:
	gD = m.G1
	gE = Fn11049(m, l3, l1+l2<<2, b+144, b+160, l2, bw, gD+77850)
	a = m.M
	if gE < 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ck != 0 {
		aU = ck
		goto aX
	}
	gF = m.G33
	cl = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < cl {
		goto aY
	}
	gG = m.G33
	*(*int32)(unsafe.Add(a, uint32(gG))) = cl + 1
aY:
	cm = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cm
	aU = cm
aX:
	if 1 < uint32(l2) {
		E = aU
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if gH == 0 {
		gu = l2
		goto L
	}
	bA = l2 + 1
	if bA == 2 {
		E = aU
		goto e
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b+160+bA<<2)))
	if gI == 0 {
		gu = bA
		goto L
	}
	E = aU
	goto e
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cj + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	goto I
K:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ci {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ci + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	goto J
aN:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ch + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	goto K
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = co + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bD
	if bB != 0 {
		E = bB
		goto e
	}
	gJ = m.G33
	cq = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < cq {
		goto a4
	}
	gK = m.G33
	*(*int32)(unsafe.Add(a, uint32(gK))) = cq + 1
a4:
	cr = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cr
	E = cr
	goto e
aW:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aV
	bB = aV
	goto Q
aP:
	cs = am + 7679
	goto aQ
aR:
	ct = 2
	goto aS
aV:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = m.G16
	if cH == gV {
		goto a6
	}
	gW = m.G22
	if cH != gW {
		goto a7
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cI != 2 {
		ao = cI
		goto R
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cK {
		cL = cJ
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
	gX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cL = gX
a8:
	bG = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if cM <= 1073741823 {
		cT = cM
		cU = aX
		bL = bG
		goto S
	}
	ap = aX
	aq = bG
T:
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		as = ap
		e = aq
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cW
	if cW == 0 {
		c1 = f
		c2 = ap
		c3 = aq
		goto U
	}
	as = ap
	e = aq
i:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = as
	c4 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[98])))
	bN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[99])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bN, g9)
	a = m.M
	if at == 0 {
		goto a9
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c5 {
		G = at
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c5 + 1
	G = at
V:
	hd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	he = m.G32
	if hd == he {
		goto ba
	}
	dc = b + 148
	au = G
	aa = 0
	dd = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	hf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hf
	R = Fn10857(m, au, dc, dd)
	a = m.M
	if aa == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		goto W
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dh
	if dh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
W:
	if R == 0 {
		goto u
	}
	hg = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[100])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if dj == 0 {
		goto bc
	}
	hi = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, c, di, R)
	a = m.M
	dk = hi
bd:
	dl = 0
	if dl <= dk {
		goto be
	}
	dm = 0
	n = R
	o = dm
	p = dm
	q = dl
	r = e
	s = 1536
a:
	a9 = n
	ba = o
	bb = 0
	bc = p
	bd = q
	be = r
	bf = s
bf:
	fE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fE {
		ad = ba
		ae = bb
		af = bc
		ag = bd
		ah = be
		ai = bf
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fF
	if fF == 0 {
		f2 = a9
		f3 = ba
		f4 = bb
		f5 = bc
		f6 = bd
		f7 = be
		f8 = bf
		goto X
	}
	ad = ba
	ae = bb
	af = bc
	ag = bd
	ah = be
	ai = bf
j:
	if af == 0 {
		aJ = ad
		aK = ae
		aL = ag
		aM = ah
		aN = ai
		goto v
	}
	y = ad
	z = ae
	A = af
	B = ag
	C = ah
	D = ai
c:
	f9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f9 {
		aJ = y
		aK = z
		aL = B
		aM = C
		aN = D
		goto v
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ga
	if ga != 0 {
		aJ = y
		aK = z
		aL = B
		aM = C
		aN = D
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aJ = y
	aK = z
	aL = B
	aM = C
	aN = D
v:
	if aK == 0 {
		W = aJ
		bl = aL
		bm = aM
		bn = aN
		goto w
	}
	aO = aJ
	aP = aK
	aQ = aL
	aR = aM
	aS = aN
Y:
	gb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gb {
		W = aO
		bl = aQ
		bm = aR
		bn = aS
		goto w
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gc
	if gc != 0 {
		W = aO
		bl = aQ
		bm = aR
		bn = aS
		goto w
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	W = aO
	bl = aQ
	bm = aR
	bn = aS
w:
	if W == 0 {
		goto x
	}
	gd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gd {
		goto x
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ge
	if ge != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	cd = bl
	ce = bm
	gf = bn
bg:
	gg = m.G1
	Fn10864(m, gg+76599, gf, gg+1359)
	a = m.M
	cf = 0
	if ce == cf {
		X = cf
		Y = cd
		goto y
	}
	aj = cf
	ak = cd
	al = ce
z:
	gh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gh {
		X = aj
		Y = ak
		goto y
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gi
	if gi != 0 {
		X = aj
		Y = ak
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	X = aj
	Y = ak
y:
	if Y == 0 {
		Q = X
		Z = F
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gj {
		Q = X
		Z = F
		goto h
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gk
	if gk != 0 {
		Q = X
		Z = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Q = X
	Z = F
	goto h
M:
	gS = *(*int32)(unsafe.Add(a, uint32(aW)+152))
	cy = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, aW, 0)
	a = m.M
	if cy != 0 {
		F = cy
		goto aT
	}
	cz = 1499
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		bE = cz
		bF = cA
		goto O
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	bE = cz
	bF = cC
	goto O
X:
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
	ad = f3
	ae = f4
	af = f5
	ag = f6
	ah = f7
	ai = f8
	goto j
A:
	f0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if f0 <= 1073741823 {
		goto bh
	}
	ad = 0
	ae = aF
	af = aG
	ag = 0
	ah = aH
	ai = aI
	goto j
B:
	bj = 0
	if bg == bj {
		cd = bj
		ce = bh
		gf = bi
		goto bg
	}
	aE = bg
	aF = bj
	aG = bj
	aH = bh
	aI = bi
	goto A
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fT
	fY = m.G1
	if fV != 0 {
		goto bi
	}
	fZ = 99017
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fY + fZ
	i3 = m.G39
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, fY+49410, b+64)
	a = m.M
	bg = fU
	bh = fW
	bi = fX
	goto B
aa:
	fQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cc = 0
	fS = 1534
	i2 = Fn11124(m)
	a = m.M
	if i2 == cc {
		goto bk
	}
	bg = J
	bh = cc
	bi = fS
	goto B
b:
	fO = m.G1
	Fn10864(m, fO+76599, w, fO+1359)
	a = m.M
	aj = 0
	ak = x
	al = e
	goto z
ac:
	w = fN
	x = 0
	goto b
u:
	fN = 1536
	goto ac
ad:
	fK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fK {
		goto ae
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fL
	if fL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	fM = 1537
	i1 = Fn11124(m)
	a = m.M
	if i1 == 0 {
		goto bl
	}
	bg = K
	bh = e
	bi = fM
	goto B
af:
	aE = fI
	aF = fG
	aG = fH
	aH = e
	aI = 1537
	goto A
ag:
	w = 1543
	x = d
	goto b
U:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	as = c2
	e = c3
	goto i
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(g5)+112))
	J = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if J != 0 {
		goto bn
	}
	fP = 0
	goto aa
ai:
	aZ = 0
	n = f
	o = aZ
	p = aZ
	q = aZ
	r = aZ
	s = 1534
	goto a
a7:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h != 0 {
		goto bm
	}
	goto ai
S:
	*(*int32)(unsafe.Add(a, uint32(bL))) = cT + 1
	ap = cU
	aq = bL
	goto T
bo:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cR + 1
bp:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= cS {
		ap = aY
		aq = bK
		goto T
	}
	cT = cS
	cU = aY
	bL = bK
	goto S
R:
	if ao < 3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	gY = m.G1
	gZ = m.G39
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+98481, b+80)
	a = m.M
	goto ai
a6:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cN == 2 {
		goto bo
	}
	ao = cN
	goto R
bq:
	bH = 0
	cO = 1534
	if !(bH <= ao) {
		bI = 0
		n = f
		o = bI
		p = bI
		q = bI
		r = bH
		s = cO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	cP = m.G1
	if ao == 1 {
		goto br
	}
	cQ = 26280
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP + cQ
	g2 = m.G39
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, cP+49410, b+96)
	a = m.M
	bJ = 0
	n = f
	o = bJ
	p = bJ
	q = bJ
	r = bH
	s = cO
	goto a
br:
	cQ = 99017
	goto bs
bn:
	ar = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ar == 0 {
		fP = 1
		goto aa
	}
	g6 = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	g7 = Fn11125(m, g6, 2)
	a = m.M
	if !(0 <= g7) {
		aE = J
		aF = h
		aG = ar
		aH = 0
		aI = 1534
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		as = J
		e = ar
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		as = J
		e = ar
		goto i
	}
	c1 = h
	c2 = J
	c3 = ar
	goto U
a9:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bt
	}
	ha = m.G8
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, c6, hb)
	a = m.M
	if hc == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	c7 = Fn10871(m, bN)
	a = m.M
	if c7 == 0 {
		goto u
	}
	G = c7
	goto V
ba:
	bO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < c8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = c8 + 1
bu:
	c9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c9 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c9 + 1
bv:
	da = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	dc = b + 144
	au = bO
	aa = bP
	dd = 2
	goto bb
bc:
	hj = m.Env.PyObject_SetAttr(m, c, di, R)
	a = m.M
	dk = hj
	goto bd
be:
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	dq = 0
	g = m.Env.PyObject_VectorcallMethod(m, hl, b+144, int32(-2147483646), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if g == 0 {
		w = 1537
		x = dq
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hm = m.G16
	if dt == hm {
		goto bx
	}
	hn = m.G22
	if dt != hn {
		goto by
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if du != 2 {
		av = du
		goto am
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dw {
		dx = dv
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dw + 1
	ho = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dx = ho
bz:
	bQ = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dy <= 1073741823 {
		dH = dy
		bT = bQ
		dI = a0
		goto an
	}
	aw = bQ
	ax = a0
ao:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dJ {
		t = aw
		v = ax
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	if dK == 0 {
		dP = g
		dQ = aw
		dR = ax
		goto ap
	}
	t = aw
	v = ax
k:
	hz = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[102])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hA)+76))
	if dT == 0 {
		goto bA
	}
	hB = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, c, dS, v)
	a = m.M
	dU = hB
bB:
	dV = 0
	if dU < dV {
		fG = dV
		fH = t
		fI = v
		goto af
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto aq
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	hD = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[103])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if dZ == 0 {
		goto bC
	}
	hF = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, c, dY, t)
	a = m.M
	d0 = hF
bD:
	d1 = 0
	if d1 <= d0 {
		goto bE
	}
	d2 = 0
	y = d2
	z = d2
	A = t
	B = d1
	C = e
	D = 1537
	goto c
ap:
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	t = dQ
	v = dR
	goto k
bF:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto ar
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	hw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	K = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K != 0 {
		goto bG
	}
	fJ = 0
	goto ad
as:
	bU = 0
	n = g
	o = bU
	p = bU
	q = bU
	r = e
	s = 1537
	goto a
by:
	i = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if i != 0 {
		goto bF
	}
	goto as
an:
	*(*int32)(unsafe.Add(a, uint32(bT))) = dH + 1
	aw = bT
	ax = dI
	goto ao
bH:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dF + 1
bI:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= dG {
		aw = bS
		ax = a1
		goto ao
	}
	dH = dG
	bT = bS
	dI = a1
	goto an
am:
	if av < 3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hp = m.G1
	hq = m.G39
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+98481, b+32)
	a = m.M
	goto as
bx:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dz == 2 {
		goto bH
	}
	av = dz
	goto am
bJ:
	bR = 0
	dA = 1537
	if !(bR <= av) {
		dB = 0
		n = g
		o = dB
		p = dB
		q = bR
		r = e
		s = dA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	dC = m.G1
	if av == 1 {
		goto bK
	}
	dD = 26280
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC + dD
	ht = m.G39
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dC+49410, b+48)
	a = m.M
	dE = 0
	n = g
	o = dE
	p = dE
	q = bR
	r = e
	s = dA
	goto a
bK:
	dD = 99017
	goto bL
bG:
	ay = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ay == 0 {
		fJ = 1
		goto ad
	}
	hx = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hy = Fn11125(m, hx, 2)
	a = m.M
	if hy < 0 {
		fG = i
		fH = ay
		fI = K
		goto af
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		t = ay
		v = K
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		t = ay
		v = K
		goto k
	}
	dP = i
	dQ = ay
	dR = K
	goto ap
bA:
	hC = m.Env.PyObject_SetAttr(m, c, dS, v)
	a = m.M
	dU = hC
	goto bB
bC:
	hG = m.Env.PyObject_SetAttr(m, c, dY, t)
	a = m.M
	d0 = hG
	goto bD
bE:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	hH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[100])))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if d6 == 0 {
		goto bM
	}
	hJ = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	j = hJ
bN:
	if j != 0 {
		goto bO
	}
	fN = 1538
	goto ac
bM:
	hK = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	j = hK
	goto bN
bO:
	hL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hM = m.G11
	if hL != hM {
		goto bP
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d7 <= 1073741823 {
		goto bQ
	}
	d = j
C:
	hO = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[102])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if ec == 0 {
		goto bR
	}
	hQ = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, c, eb)
	a = m.M
	k = hQ
bS:
	if k != 0 {
		goto bT
	}
	w = 1539
	x = d
	goto b
au:
	if 1073741823 < bX {
		d = a2
		goto C
	}
	ea = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ea
	if ea != 0 {
		d = a2
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = a2
	goto C
bP:
	d9 = m.Env.PyNumber_Long(m, j)
	a = m.M
	if d9 != 0 {
		goto bU
	}
	bW = 0
	n = j
	o = bW
	p = bW
	q = bW
	r = e
	s = 1538
	goto a
bQ:
	d8 = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = d8
	bX = d8
	a2 = j
	goto au
bU:
	hN = *(*int32)(unsafe.Add(a, uint32(j)))
	bX = hN
	a2 = d9
	goto au
bR:
	hR = m.Env.PyObject_GetAttr(m, c, eb)
	a = m.M
	k = hR
	goto bS
bT:
	hS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hT = m.G11
	if hS != hT {
		goto bV
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if ed <= 1073741823 {
		goto bW
	}
	L = k
D:
	a4 = 0
	H = Fn11257(m, d, L)
	a = m.M
	if H != 0 {
		goto bX
	}
	n = L
	o = 0
	p = a4
	q = d
	r = e
	s = 1539
	goto a
av:
	if 1073741823 < bY {
		L = a3
		goto D
	}
	eh = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eh
	if eh != 0 {
		L = a3
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	L = a3
	goto D
bV:
	ef = m.Env.PyNumber_Long(m, k)
	a = m.M
	if ef != 0 {
		goto bY
	}
	eg = 0
	y = eg
	z = eg
	A = k
	B = d
	C = e
	D = 1539
	goto c
bW:
	ee = ed + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	a3 = k
	bY = ee
	goto av
bY:
	hU = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = ef
	bY = hU
	goto av
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto aw
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	if ej != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	hV = m.G5
	if H != hV {
		goto bZ
	}
	hW = m.G5
	if d == hW {
		goto E
	}
	b5 = 1
ax:
	es = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	if b5 == 0 {
		goto l
	}
	h2 = m.G33
	if E == h2 {
		goto az
	}
	h3 = m.G34
	if E == h3 {
		goto az
	}
	h4 = m.G5
	if E != h4 {
		goto b0
	}
az:
	h5 = m.G33
	ev = base.B2i32(E == h5)
b1:
	if ev == 0 {
		goto b2
	}
	h6 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[104])))
	h7 = m.G5
	if b6 == h7 {
		goto b3
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(ew)+84))
	h9 = m.G15
	if ew == h9 {
		goto aA
	}
	if h8&268435456 == 0 {
		goto aA
	}
b3:
	ia = m.Env.PyNumber_Remainder(m, b6, c)
	a = m.M
	ab = ia
b4:
	if ab == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	ic = m.G39
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aA = Fn10857(m, id, b+148, -2147483647)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ex {
		goto aB
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ey
	if ey != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	if aA == 0 {
		goto m
	}
	b7 = 0
	Fn10898(m, aA, b7, b7, b7)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ez {
		goto m
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eA
	if eA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	w = 1541
	x = d
	goto b
F:
	b5 = base.B2i32(b4 != 0)
	goto ax
b5:
	h0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = h0 - h1
	goto F
n:
	b5 = a6
	goto ax
E:
	a6 = 0
	goto n
bZ:
	ek = 1
	hX = m.G5
	if d == hX {
		a6 = ek
		goto n
	}
	if H == d {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a5 != bZ {
		goto b6
	}
	az = int32(uint32(a5) >> 3)
b7:
	if az == 0 {
		goto E
	}
	if az == 1 {
		goto b5
	}
	eq = az<<2 + 8
	b0 = H + eq
	b1 = d + eq
	b2 = az
b8:
	hY = *(*int32)(unsafe.Add(a, uint32(b0)))
	hZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = hY - hZ
	if uint32(b2) < 2 {
		b4 = b3
		goto F
	}
	er = -4
	if b3 == 0 {
		b0 = b0 + er
		b1 = b1 + er
		b2 = b2 + -1
		goto b8
	}
	b4 = b3
	goto F
b6:
	el = 3
	em = a5 & el
	if em != bZ&el {
		a6 = ek
		goto n
	}
	en = 1
	eo = 3
	ep = int32(uint32(a5) >> (uint(eo) % 32))
	if base.B2i32(ep-int32(uint32(bZ)>>(uint(eo)%32)) != 0)&base.B2i32(em != en) != 0 {
		a6 = en
		goto n
	}
	az = ep
	goto b7
l:
	iu = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[103])))
	iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if e1 == 0 {
		goto b9
	}
	iw = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, c, e0)
	a = m.M
	I = iw
ca:
	if I != 0 {
		goto cb
	}
	w = 1546
	x = d
	goto b
b0:
	eu = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= eu {
		ev = eu
		goto b1
	}
	w = 1540
	x = d
	goto b
b2:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[99])))
	u = Fn10859(m, ig)
	a = m.M
	if u == 0 {
		goto ag
	}
	ih = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[102])))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if eC == 0 {
		goto cc
	}
	ij = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, c, eB)
	a = m.M
	l = ij
cd:
	eD = 1544
	if l != 0 {
		goto ce
	}
	n = u
	o = 0
	p = a4
	q = d
	r = e
	s = eD
	goto a
aA:
	ib = m.Env.PyUnicode_Format(m, b6, c)
	a = m.M
	ab = ib
	goto b4
cc:
	ik = m.Env.PyObject_GetAttr(m, c, eB)
	a = m.M
	l = ik
	goto cd
ce:
	il = *(*int32)(unsafe.Add(a, uint32(l)+4))
	im = m.G11
	if il != im {
		goto cf
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l)))
	if eE <= 1073741823 {
		goto cg
	}
	N = l
G:
	aB = Fn11257(m, d, N)
	a = m.M
	if aB != 0 {
		goto ch
	}
	n = u
	o = N
	p = a4
	q = d
	r = e
	s = 1543
	goto a
aC:
	if 1073741823 < b8 {
		N = a7
		goto G
	}
	eH = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eH
	if eH != 0 {
		N = a7
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	N = a7
	goto G
cf:
	eG = m.Env.PyNumber_Long(m, l)
	a = m.M
	if eG != 0 {
		goto ci
	}
	a9 = u
	ba = 0
	bb = l
	bc = a4
	bd = d
	be = e
	bf = eD
	goto bf
cg:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = eF
	a7 = l
	b8 = eF
	goto aC
ci:
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = eG
	b8 = in
	goto aC
ch:
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto aD
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eJ
	if eJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	io = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ip = m.G32
	if io == ip {
		goto cj
	}
	aC = u
	cb = 0
	eO = b + 148
	eP = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB
	S = Fn10857(m, aC, eO, eP)
	a = m.M
	Fn10823(m, cb)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aE:
	eS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	if S == 0 {
		goto ag
	}
	iq = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[100])))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(ir)+76))
	if eV == 0 {
		goto cl
	}
	is = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, c, eU, S)
	a = m.M
	eW = is
cm:
	eX = 0
	if eX <= eW {
		goto cn
	}
	y = eX
	z = 0
	A = S
	B = d
	C = e
	D = 1543
	goto c
cj:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eK {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eK + 1
co:
	eL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eL {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eL + 1
cp:
	eM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eM {
		goto aG
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eN
	if eN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	aC = b9
	cb = ca
	eO = b + 144
	eP = 2
	goto ck
cl:
	it = m.Env.PyObject_SetAttr(m, c, eU, S)
	a = m.M
	eW = it
	goto cm
cn:
	eY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eY {
		goto l
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eZ
	if eZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto l
b9:
	ix = m.Env.PyObject_GetAttr(m, c, e0)
	a = m.M
	I = ix
	goto ca
cb:
	iy = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[105])))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if e3 == 0 {
		goto cq
	}
	iA = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	T = iA
cr:
	if T != 0 {
		goto cs
	}
	e4 = 0
	y = e4
	z = e4
	A = I
	B = d
	C = e
	D = 1546
	goto c
cq:
	iB = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	T = iB
	goto cr
cs:
	e5 = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[106])))
	ac = Fn10862(m, T, iD, e5)
	a = m.M
	if ac == 0 {
		n = T
		o = e5
		p = I
		q = d
		r = e
		s = 1546
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto aH
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aH:
	e8 = 0
	e9 = Fn11092(m, I, ac)
	a = m.M
	if !(e8 <= e9) {
		y = e8
		z = ac
		A = I
		B = d
		C = e
		D = 1546
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto aI
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if e9 == 0 {
		goto ct
	}
	iF = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[107])))
	if a8 == 0 {
		goto cu
	}
	iG = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, fe)
	a = m.M
	O = iG
cv:
	if O != 0 {
		goto cw
	}
	w = 1547
	x = d
	goto b
d:
	fB = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if fC <= 1073741823 {
		goto cx
	}
	aj = fB
	ak = d
	al = e
	goto z
aK:
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
	goto d
ct:
	iM = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[103])))
	if a8 == 0 {
		goto cy
	}
	iN = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, fl)
	a = m.M
	P = iN
cz:
	if P != 0 {
		goto cA
	}
	w = 1548
	x = d
	goto b
cu:
	iH = m.Env.PyObject_GetAttr(m, c, fe)
	a = m.M
	O = iH
	goto cv
cw:
	iI = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[108])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	if fg == 0 {
		goto cB
	}
	iK = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, c, ff, O)
	a = m.M
	fh = iK
cC:
	fi = 0
	if fi <= fh {
		goto cD
	}
	aO = fi
	aP = O
	aQ = d
	aR = e
	aS = 1547
	goto Y
cB:
	iL = m.Env.PyObject_SetAttr(m, c, ff, O)
	a = m.M
	fh = iL
	goto cC
cD:
	fj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fj {
		goto d
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fk
	if fk == 0 {
		fA = O
		goto aK
	}
	goto d
cy:
	iO = m.Env.PyObject_GetAttr(m, c, fl)
	a = m.M
	P = iO
	goto cz
cA:
	iP = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[105])))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if fn == 0 {
		goto cE
	}
	iR = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	U = iR
cF:
	if U != 0 {
		goto cG
	}
	aO = 0
	aP = P
	aQ = d
	aR = e
	aS = 1548
	goto Y
cE:
	iS = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	U = iS
	goto cF
cG:
	fo = 0
	fp = Fn11092(m, P, U)
	a = m.M
	if !(fo <= fp) {
		y = fo
		z = P
		A = U
		B = d
		C = e
		D = 1548
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto aL
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aL:
	fs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fs {
		goto aM
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ft
	if ft != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	if fp == 0 {
		goto d
	}
	aD = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[109])))
	iU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[110])))
	iV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[98])))
	iW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[111])))
	V = Fn10856(m, aD+863288, 0, iT, F, iU, iV, iW)
	a = m.M
	if V == 0 {
		w = 1549
		x = d
		goto b
	}
	iX = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[108])))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(iY)+76))
	if fv == 0 {
		goto cH
	}
	iZ = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, c, fu, V)
	a = m.M
	fw = iZ
cI:
	fx = 0
	if fx <= fw {
		goto cJ
	}
	y = fx
	z = 0
	A = V
	B = d
	C = e
	D = 1549
	goto c
cH:
	i0 = m.Env.PyObject_SetAttr(m, c, fu, V)
	a = m.M
	fw = i0
	goto cI
cJ:
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fy {
		goto d
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fz
	if fz != 0 {
		goto d
	}
	fA = V
	goto aK
cx:
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC + 1
	aj = fD
	ak = d
	al = e
	goto z
bl:
	fT = fJ
	fU = K
	fV = base.B2i32(K == 0)
	fW = e
	fX = fM
	goto Z
bk:
	fT = fP
	fU = J
	fV = base.B2i32(J == 0)
	fW = cc
	fX = fS
	goto Z
bi:
	fZ = 26280
	goto bj
bh:
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f1
	bk = 0
	if f1 != 0 {
		ad = bk
		ae = aF
		af = aG
		ag = bk
		ah = aH
		ai = aI
		goto j
	}
	f2 = aE
	f3 = bk
	f4 = aF
	f5 = aG
	f6 = bk
	f7 = aH
	f8 = aI
	goto X
}
func Fn11274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cU, b, aB, cV, O, aC, ai, aD, aj, aE, cW, cX, ak, aF, al, aG int32
	var P, cY, cZ, c0, c1, c2, aH, am, an, aI, c3, aJ, aK, ao, B, C int32
	var c4, c5, c6, c7, aL, c, g, aM, aN, aO, c8, c9, Q, aP, aQ, aR int32
	var aS, da, aT, db, aU, dc, dd, aV, de, aW, df, aX, dg, dh, di, dj int32
	var aY, aZ, a0, a1, a2, a3, dk, dl, R, a4, a5, a6, a7, dm, a8, dn int32
	var a9, do, dp, ba, u, bb, dq, bc, dr, ds, bd, dt, be, du, dv, bf int32
	var bg, bh, bi, dw, bj, dx, bk, dy, dz, dA, dB, bl, bm, bn, bo, dC int32
	var bp, bq, d, br, dD, dE, bs, dF, dG, i, dH, ap, aq, S, dI, dJ int32
	var dK, bt, D, dL, dM, F, bu, bv, dN, dO, ar, as, bw, bx, by, bz int32
	var bA, at, bB, G, H, bC, bD, bE, bF, T, au, bG, bH, bI, dP, dQ int32
	var e, bJ, bK, bL, dR, dS, bM, bN, U, bO, dT, bP, av, bQ, bR, I int32
	var dU, dV, dW, dX, bS, bT, bU, dY, dZ, d0, V, bV, aw, bW, ax, bX int32
	var bY, J, K, bZ, b0, f, b1, b2, d1, ay, j, v, W, d2, d3, X int32
	var b3, b4, b5, b6, k, l, b7, b8, d4, b9, d5, ca, d6, d7, cb, cc int32
	var cd, ce, d8, d9, w, cf, cg, ea, ch, eb, ci, ec, ed, cj, ck, cl int32
	var cm, cn, co, az, cp, cq, cr, cs, ee, ct, cu, ef, eg, eh, aA, cv int32
	var n, r, s, o, cw, cx, cy, cz, Y, Z, aa, cA, cB, ab, ac, cC int32
	var t, x, E, cD, cE, cF, cG, p, q, cH, y, z, cI, cJ, A, cK int32
	var h, ad, cL, cM, ae, cN, cO, L, af, ei, ej, ek, ag, cP, cQ, ah int32
	var cR, cS, cT, N int32
	var el int64
	_, _, _, _, _ = c0, dX, d0, eh, ek
	cU = m.G0
	b = cU - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aB = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	el = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = el
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto h
	}
	if O == 0 {
		goto q
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto r
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 26280
	cY = m.G26
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, P+98397, b+48)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	cT = m.G1
	Fn10864(m, cT+74781, 1921, cT+1359)
	a = m.M
	N = 0
j:
	m.G0 = b + 128
	return N
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af + 26280
	ei = m.G26
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, af+98397, b+80)
	a = m.M
	goto h
X:
	L = B + 2
	goto f
Y:
	L = B + 3
	goto f
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if aN&16777216 == 0 {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, c9, b+112, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if Q != 0 {
		goto ab
	}
	A = 1940
d:
	cK = m.G1
	Fn10864(m, cK+74781, A, cK+1359)
	a = m.M
	h = 0
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		N = h
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		N = h
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		N = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = h
	goto j
t:
	aH = (2 - l2) & 3
	if aH == 0 {
		ao = l2
		goto ac
	}
	am = l2
	an = b + 104 + l2<<2
	aI = aH
ad:
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if c3 == 0 {
		L = am
		goto f
	}
	aJ = am + 1
	aK = aI + -1
	if aK != 0 {
		am = aJ
		an = an + 4
		aI = aK
		goto ad
	}
	ao = aJ
ac:
	if uint32(l2+1) < 3 {
		goto k
	}
	B = ao
	C = b + 104 + ao<<2
ae:
	c4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c4 == 0 {
		L = B
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if c5 != 0 {
		goto af
	}
	L = B + 1
	goto f
U:
	c1 = m.G1
	c2 = Fn11049(m, l3, aC, b+112, b+104, l2, O, c1+77850)
	a = m.M
	if c2 < 0 {
		goto h
	}
	goto t
q:
	if l2 != 2 {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	goto k
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	cW = m.G1
	cX = Fn11049(m, l3, aC, b+112, b+104, l2, O, cW+77850)
	a = m.M
	if cX < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto t
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	goto r
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if c6 == 0 {
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if c7 == 0 {
		goto Y
	}
	aL = B + 4
	if aL != 2 {
		B = aL
		C = C + 16
		goto ae
	}
	goto k
Z:
	if aN&134217728 == 0 {
		goto ak
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	a3 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	R = m.Env.PyObject_VectorcallMethod(m, dl, b+112, int32(-2147483645), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if R != 0 {
		goto am
	}
	A = 1947
	goto d
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	da = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[117])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(db)+76))
	if aU == 0 {
		goto an
	}
	dc = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, g)
	a = m.M
	aV = dc
ao:
	if 0 <= aV {
		goto ap
	}
	A = 1941
	goto d
an:
	dd = m.Env.PyObject_SetAttr(m, c, aT, g)
	a = m.M
	aV = dd
	goto ao
ap:
	de = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[118])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if aX == 0 {
		goto aq
	}
	dg = m.G5
	dh = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, dg)
	a = m.M
	aY = dh
ar:
	if 0 <= aY {
		goto as
	}
	A = 1942
	goto d
aq:
	di = m.G5
	dj = m.Env.PyObject_SetAttr(m, c, aW, di)
	a = m.M
	aY = dj
	goto ar
as:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		h = aZ
		goto b
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	h = a1
	goto b
g:
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cI {
		h = z
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cJ
	if cJ != 0 {
		h = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = z
	goto b
a:
	cH = m.G1
	Fn10864(m, cH+74781, q, cH+1359)
	a = m.M
	y = p
	z = br
	goto g
e:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto w
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	cF = m.G1
	Fn10864(m, cF+74781, E, cF+1359)
	a = m.M
	cG = 0
	if x != 0 {
		y = x
		z = cG
		goto g
	}
	h = cG
	goto b
ak:
	dC = m.G15
	if aM != dC {
		goto at
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		d = g
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
	d = g
x:
	br = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[119])))
	bs = m.Env.PySequence_Contains(m, d, dE)
	a = m.M
	if br <= bs {
		goto au
	}
	p = d
	q = 1955
	goto a
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	dm = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < a8 {
		goto av
	}
	dn = m.G11
	*(*int32)(unsafe.Add(a, uint32(dn))) = a8 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	a9 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[121])))
	ba = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	u = m.Env.PyObject_VectorcallMethod(m, dp, b+112, int32(-2147483645), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		goto z
	}
	dq = m.G11
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = bc
	if bc != 0 {
		goto z
	}
	dr = m.G11
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
z:
	if u == 0 {
		A = 1948
		goto d
	}
	ds = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[117])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	if be == 0 {
		goto aw
	}
	du = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, u)
	a = m.M
	bf = du
ax:
	bg = 0
	if bg <= bf {
		goto ay
	}
	t = u
	x = bg
	E = 1948
	goto e
aw:
	dv = m.Env.PyObject_SetAttr(m, c, bd, u)
	a = m.M
	bf = dv
	goto ax
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	dw = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[118])))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dx)+76))
	if bk == 0 {
		goto az
	}
	dy = m.G5
	dz = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, dy)
	a = m.M
	bl = dz
aA:
	if 0 <= bl {
		goto aB
	}
	A = 1949
	goto d
az:
	dA = m.G5
	dB = m.Env.PyObject_SetAttr(m, c, bj, dA)
	a = m.M
	bl = dB
	goto aA
aB:
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		h = bm
		goto b
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	h = bo
	goto b
at:
	bq = m.Env.PyObject_Str(m, g)
	a = m.M
	if bq != 0 {
		d = bq
		goto x
	}
	A = 1954
	goto d
au:
	if bs != 1 {
		goto aC
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[122])))
	i = Fn10859(m, dG)
	a = m.M
	if i != 0 {
		goto aD
	}
	p = d
	q = 1956
	goto a
l:
	cC = m.G1
	Fn10864(m, cC+74781, ac, cC+1359)
	a = m.M
	y = ab
	z = 0
	goto g
B:
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		ab = Y
		ac = Z
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cB
	if cB != 0 {
		ab = Y
		ac = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ab = Y
	ac = Z
	goto l
c:
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if n == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if s == 0 {
		ab = d
		ac = r
		goto l
	}
	Y = d
	Z = r
	aa = s
	goto B
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dQ, b+112, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if e != 0 {
		goto aF
	}
	p = d
	q = 1957
	goto a
aD:
	dH = m.G1
	ap = 0
	aq = 1956
	S = m.Env.PyObject_Repr(m, g)
	a = m.M
	if S == 0 {
		n = 0
		r = aq
		s = ap
		o = i
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[124])))
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dK = m.G15
	if dJ == dK {
		D = S
		goto E
	}
	bt = Fn11050(m, S, dI)
	a = m.M
	if bt != 0 {
		D = bt
		goto E
	}
	n = 0
	r = aq
	s = ap
	o = i
	goto c
E:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[125])))
	F = m.Env.PyUnicode_Concat(m, dM, D)
	a = m.M
	if F == 0 {
		n = D
		r = aq
		s = ap
		o = i
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dO = m.G32
	if dN == dO {
		goto aG
	}
	bA = b + 116
	at = 0
	bB = -2147483647
	G = i
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	H = Fn10857(m, G, bA, bB)
	a = m.M
	Fn10823(m, at)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	T = 1956
	if H == 0 {
		p = d
		q = T
		goto a
	}
	au = 0
	Fn10898(m, H, au, au, au)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		p = d
		q = T
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		p = d
		q = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	p = d
	q = T
	goto a
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bA = b + 112
	at = as
	bB = 2
	G = ar
	goto aH
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G16
	if bL == dR {
		goto aK
	}
	dS = m.G22
	if bL != dS {
		goto aL
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bM != 2 {
		I = bM
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		bP = bN
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bO + 1
	dT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = dT
aM:
	av = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if bQ <= 1073741823 {
		ax = av
		bX = U
		bY = bQ
		goto K
	}
	J = av
	K = U
L:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		k = J
		l = K
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 == 0 {
		b4 = e
		b5 = J
		b6 = K
		goto M
	}
	k = J
	l = K
m:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	d4 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[118])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if ca == 0 {
		goto aN
	}
	d6 = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, c, b9, k)
	a = m.M
	cb = d6
aO:
	if 0 <= cb {
		goto aP
	}
	Y = l
	Z = 1957
	aa = k
	goto B
O:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto P
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	ee = Fn11124(m)
	a = m.M
	if ee != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq
	ct = m.G1
	if j != 0 {
		goto aR
	}
	cu = 26280
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct + cu
	ef = m.G39
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, ct+49410, b+32)
	a = m.M
aQ:
	aA = 0
	cv = 1957
	if j == aA {
		p = d
		q = cv
		goto a
	}
	n = aA
	r = cv
	s = aA
	o = j
	goto c
aT:
	az = 1957
	if 1073741823 < X {
		n = W
		r = az
		s = v
		o = j
		goto c
	}
	cp = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		n = W
		r = az
		s = v
		o = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = W
	r = az
	s = v
	o = j
	goto c
M:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	k = b5
	l = b6
	goto m
aL:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto aU
	}
	t = e
	x = d
	E = 1957
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bY + 1
	J = ax
	K = bX
	goto L
aV:
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV + 1
aW:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741824 <= bW {
		J = aw
		K = V
		goto L
	}
	ax = aw
	bX = V
	bY = bW
	goto K
J:
	if I < 3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dU = m.G1
	dV = m.G39
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, dU+98481, b)
	a = m.M
	t = e
	x = d
	E = 1957
	goto e
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bR == 2 {
		goto aV
	}
	I = bR
	goto J
aX:
	bS = 1957
	if I < 0 {
		t = e
		x = d
		E = bS
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	bT = m.G1
	if I == 1 {
		goto aY
	}
	bU = 26280
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT + bU
	dY = m.G39
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, bT+49410, b+16)
	a = m.M
	t = e
	x = d
	E = bS
	goto e
aY:
	bU = 99017
	goto aZ
aU:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(d1)+112))
	j = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j == 0 {
		cq = 0
		goto O
	}
	v = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if v == 0 {
		cq = 1
		goto O
	}
	W = 0
	d2 = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	d3 = Fn11125(m, d2, 2)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if d3 < W {
		goto aT
	}
	if 1073741823 < X {
		k = v
		l = j
		goto m
	}
	b3 = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		k = v
		l = j
		goto m
	}
	b4 = f
	b5 = v
	b6 = j
	goto M
aN:
	d7 = m.Env.PyObject_SetAttr(m, c, b9, k)
	a = m.M
	cb = d7
	goto aO
aP:
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	w = m.Env.PyObject_VectorcallMethod(m, d9, b+112, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto S
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if w == 0 {
		p = l
		q = 1959
		goto a
	}
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[117])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+76))
	if ci == 0 {
		goto a1
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, c, ch, w)
	a = m.M
	cj = ec
a2:
	if 0 <= cj {
		goto a3
	}
	t = w
	x = l
	E = 1959
	goto e
a1:
	ed = m.Env.PyObject_SetAttr(m, c, ch, w)
	a = m.M
	cj = ed
	goto a2
a3:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if !(cn <= 1073741823) {
		y = l
		z = cm
		goto g
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	y = l
	z = co
	goto g
aR:
	cu = 99017
	goto aS
}
func Fn11311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, gC, b, cg, bw, bx, ch, by, ci, bz, cj, gD, gE, ck, gF, cl int32
	var gG, cm, aU, gH, bA, gI, aV, cn, bB, bC, co, bD, cp, gJ, cq, gK int32
	var cr, am, gL, cs, ct, gM, gN, gO, E, cu, aW, gP, c, cv, gQ, cw int32
	var cx, an, gR, gS, cy, cz, cA, cB, cC, F, cD, gT, gU, f, cE, cF int32
	var bE, bF, cG, cH, gV, gW, cI, cJ, aX, cK, gX, cL, bG, cM, cN, ao int32
	var gY, gZ, g0, g1, bH, cO, bI, cP, cQ, g2, g3, g4, bJ, aY, cR, bK int32
	var cS, cT, cU, bL, ap, aq, cV, cW, h, aZ, cX, cY, g5, bM, J, ar int32
	var g6, g7, cZ, c0, c1, c2, c3, as, e, c4, g8, bN, g9, at, c5, c6 int32
	var ha, hb, hc, c7, G, hd, he, bO, bP, c8, c9, da, db, dc, au, aa int32
	var dd, hf, R, de, df, dg, dh, hg, di, hh, dj, hi, hj, dk, dl, dm int32
	var dn, do, dp, hk, hl, dq, g, dr, ds, dt, hm, hn, du, dv, a0, dw int32
	var ho, dx, bQ, dy, dz, av, hp, hq, hr, hs, bR, dA, dB, dC, dD, ht int32
	var hu, hv, dE, a1, dF, bS, dG, dH, bT, dI, aw, ax, dJ, dK, i, bU int32
	var dL, dM, hw, bV, K, ay, hx, hy, dN, dO, dP, dQ, dR, t, v, hz int32
	var dS, hA, dT, hB, hC, dU, dV, dW, dX, hD, dY, hE, dZ, hF, hG, d0 int32
	var d1, d2, d3, d4, hH, d5, hI, d6, hJ, hK, j, hL, hM, d7, d8, d9 int32
	var bW, hN, bX, a2, ea, d, hO, eb, hP, ec, hQ, hR, k, hS, hT, ed int32
	var ee, ef, eg, hU, a3, bY, eh, L, a4, H, ei, ej, hV, hW, ek, hX int32
	var a5, bZ, el, em, en, eo, ep, az, eq, b0, b1, b2, hY, hZ, b3, er int32
	var a6, h0, h1, b4, b5, es, et, h2, h3, h4, h5, eu, ev, h6, b6, h7 int32
	var ew, h8, h9, ia, ib, ab, ic, id, aA, ex, ey, b7, ez, eA, ie, ig int32
	var u, ih, eB, ii, eC, ij, ik, l, eD, il, im, eE, eF, eG, in, a7 int32
	var b8, eH, N, aB, eI, eJ, io, ip, b9, ca, eK, eL, eM, eN, aC, cb int32
	var eO, eP, S, eQ, eR, eS, eT, iq, eU, ir, eV, is, it, eW, eX, eY int32
	var eZ, iu, e0, iv, e1, iw, ix, I, iy, e2, iz, e3, iA, iB, T, e4 int32
	var e5, iC, iD, ac, e6, e7, e8, e9, fa, fb, fc, fd, iE, a8, iF, fe int32
	var iG, iH, O, iI, ff, iJ, fg, iK, iL, fh, fi, fj, fk, iM, fl, iN int32
	var iO, P, iP, fm, iQ, fn, iR, iS, U, fo, fp, fq, fr, fs, ft, aD int32
	var iT, iU, iV, iW, V, iX, fu, iY, fv, iZ, i0, fw, fx, fy, fz, fA int32
	var fB, fC, fD, n, o, p, q, r, s, a9, ba, bb, bc, bd, be, bf int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, i1, fN, w, x, fO, fP, fQ int32
	var fR, cc, fS, i2, fT, fU, fV, fW, fX, fY, fZ, i3, i4, i5, bg, bh int32
	var bi, bj, aE, aF, aG, aH, aI, f0, f1, bk, f2, f3, f4, f5, f6, f7 int32
	var f8, ad, ae, af, ag, ah, ai, y, z, A, B, C, D, f9, ga, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, gb, gc, W, bl, bm, bn, gd int32
	var ge, cd, ce, gf, gg, cf, aj, ak, al, gh, gi, X, Y, gj, gk, Q int32
	var Z, gl, gm, bo, gn, gp, bp, gq, gr, bq, gs, gt, gu, br, i6, i7 int32
	var i8, bs, gv, gw, bt, gx, gy, bu, gz, gA, gB, aT int32
	var i9, ja int64
	_, _, _, _, _, _, _, _, _ = gL, gO, gR, g1, g4, hs, hv, i5, i8
	bv = 0
	gC = m.G0
	b = gC - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	cg = m.G1
	i9 = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ja
	if l3 == bv {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto o
	}
	if bw == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 26280
	gL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aP
	}
	cs = am + 7019
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 2 {
		goto aR
	}
	ct = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gM = m.G26
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, am+98397, b)
	a = m.M
f:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bt == 0 {
		goto p
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gx {
		goto p
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gy
	if gy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bu == 0 {
		goto q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gz {
		goto q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gA
	if gA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
q:
	gB = m.G1
	Fn10864(m, gB+76568, 2298, gB+1359)
	a = m.M
	aT = 0
g:
	m.G0 = b + 176
	return aT
o:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bs == 0 {
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gv {
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gw
	if gw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br + 26280
	i6 = m.G26
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, br+98397, b+112)
	a = m.M
	goto o
e:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[127])))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[128])))
	if cv < 1 {
		goto M
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if gQ != 12 {
		goto M
	}
	cw = m.G1
	cx = cv + -1
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[128]))) = cx
	an = *(*int32)(unsafe.Add(a, uint32(cw+985892+cx<<2)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	gR = m.Env.PyObject_Init(m, an, aW)
	a = m.M
	m.Env.PyObject_GC_Track(m, an)
	a = m.M
	F = an
aT:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gP
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	f = m.Env.PyObject_VectorcallMethod(m, gU, b+144, int32(-2147483646), int32(0))
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto N
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if f != 0 {
		goto aV
	}
	bE = 2329
	bF = F
O:
	cG = m.G1
	Fn10864(m, cG+76568, bE, cG+1359)
	a = m.M
	Q = 0
	Z = bF
h:
	gl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gl {
		goto P
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gm
	if gm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
P:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bo == 0 {
		goto r
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gn {
		goto r
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gp
	if gp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bp == 0 {
		goto s
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gq {
		goto s
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gr
	if gr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
s:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bq == 0 {
		aT = Q
		goto g
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gs {
		aT = Q
		goto g
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gt
	if gt != 0 {
		aT = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aT = Q
	goto g
H:
	switch l2 + -2 {
	case 0:
		bB = bv
		goto Q
	case 1:
		goto aW
	default:
		goto aO
	}
I:
	gD = m.G1
	gE = Fn11049(m, l3, l1+l2<<2, b+144, b+160, l2, bw, gD+77850)
	a = m.M
	if gE < 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ck != 0 {
		aU = ck
		goto aX
	}
	gF = m.G33
	cl = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < cl {
		goto aY
	}
	gG = m.G33
	*(*int32)(unsafe.Add(a, uint32(gG))) = cl + 1
aY:
	cm = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cm
	aU = cm
aX:
	if 1 < uint32(l2) {
		E = aU
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if gH == 0 {
		gu = l2
		goto L
	}
	bA = l2 + 1
	if bA == 2 {
		E = aU
		goto e
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b+160+bA<<2)))
	if gI == 0 {
		gu = bA
		goto L
	}
	E = aU
	goto e
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cj + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	goto I
K:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ci {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ci + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	goto J
aN:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ch + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	goto K
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = co + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bD
	if bB != 0 {
		E = bB
		goto e
	}
	gJ = m.G33
	cq = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < cq {
		goto a4
	}
	gK = m.G33
	*(*int32)(unsafe.Add(a, uint32(gK))) = cq + 1
a4:
	cr = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cr
	E = cr
	goto e
aW:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aV
	bB = aV
	goto Q
aP:
	cs = am + 7679
	goto aQ
aR:
	ct = 2
	goto aS
aV:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = m.G16
	if cH == gV {
		goto a6
	}
	gW = m.G22
	if cH != gW {
		goto a7
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cI != 2 {
		ao = cI
		goto R
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cK {
		cL = cJ
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
	gX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cL = gX
a8:
	bG = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if cM <= 1073741823 {
		cT = cM
		cU = aX
		bL = bG
		goto S
	}
	ap = aX
	aq = bG
T:
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		as = ap
		e = aq
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cW
	if cW == 0 {
		c1 = f
		c2 = ap
		c3 = aq
		goto U
	}
	as = ap
	e = aq
i:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = as
	c4 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[98])))
	bN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[130])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bN, g9)
	a = m.M
	if at == 0 {
		goto a9
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c5 {
		G = at
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c5 + 1
	G = at
V:
	hd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	he = m.G32
	if hd == he {
		goto ba
	}
	dc = b + 148
	au = G
	aa = 0
	dd = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	hf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hf
	R = Fn10857(m, au, dc, dd)
	a = m.M
	if aa == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		goto W
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dh
	if dh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
W:
	if R == 0 {
		goto u
	}
	hg = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[100])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if dj == 0 {
		goto bc
	}
	hi = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, c, di, R)
	a = m.M
	dk = hi
bd:
	dl = 0
	if dl <= dk {
		goto be
	}
	dm = 0
	n = R
	o = dm
	p = dm
	q = dl
	r = e
	s = 2331
a:
	a9 = n
	ba = o
	bb = 0
	bc = p
	bd = q
	be = r
	bf = s
bf:
	fE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fE {
		ad = ba
		ae = bb
		af = bc
		ag = bd
		ah = be
		ai = bf
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fF
	if fF == 0 {
		f2 = a9
		f3 = ba
		f4 = bb
		f5 = bc
		f6 = bd
		f7 = be
		f8 = bf
		goto X
	}
	ad = ba
	ae = bb
	af = bc
	ag = bd
	ah = be
	ai = bf
j:
	if af == 0 {
		aJ = ad
		aK = ae
		aL = ag
		aM = ah
		aN = ai
		goto v
	}
	y = ad
	z = ae
	A = af
	B = ag
	C = ah
	D = ai
c:
	f9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f9 {
		aJ = y
		aK = z
		aL = B
		aM = C
		aN = D
		goto v
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ga
	if ga != 0 {
		aJ = y
		aK = z
		aL = B
		aM = C
		aN = D
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aJ = y
	aK = z
	aL = B
	aM = C
	aN = D
v:
	if aK == 0 {
		W = aJ
		bl = aL
		bm = aM
		bn = aN
		goto w
	}
	aO = aJ
	aP = aK
	aQ = aL
	aR = aM
	aS = aN
Y:
	gb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gb {
		W = aO
		bl = aQ
		bm = aR
		bn = aS
		goto w
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gc
	if gc != 0 {
		W = aO
		bl = aQ
		bm = aR
		bn = aS
		goto w
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	W = aO
	bl = aQ
	bm = aR
	bn = aS
w:
	if W == 0 {
		goto x
	}
	gd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gd {
		goto x
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ge
	if ge != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	cd = bl
	ce = bm
	gf = bn
bg:
	gg = m.G1
	Fn10864(m, gg+76568, gf, gg+1359)
	a = m.M
	cf = 0
	if ce == cf {
		X = cf
		Y = cd
		goto y
	}
	aj = cf
	ak = cd
	al = ce
z:
	gh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gh {
		X = aj
		Y = ak
		goto y
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gi
	if gi != 0 {
		X = aj
		Y = ak
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	X = aj
	Y = ak
y:
	if Y == 0 {
		Q = X
		Z = F
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gj {
		Q = X
		Z = F
		goto h
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gk
	if gk != 0 {
		Q = X
		Z = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Q = X
	Z = F
	goto h
M:
	gS = *(*int32)(unsafe.Add(a, uint32(aW)+152))
	cy = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, aW, 0)
	a = m.M
	if cy != 0 {
		F = cy
		goto aT
	}
	cz = 2298
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		bE = cz
		bF = cA
		goto O
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	bE = cz
	bF = cC
	goto O
X:
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
	ad = f3
	ae = f4
	af = f5
	ag = f6
	ah = f7
	ai = f8
	goto j
A:
	f0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if f0 <= 1073741823 {
		goto bh
	}
	ad = 0
	ae = aF
	af = aG
	ag = 0
	ah = aH
	ai = aI
	goto j
B:
	bj = 0
	if bg == bj {
		cd = bj
		ce = bh
		gf = bi
		goto bg
	}
	aE = bg
	aF = bj
	aG = bj
	aH = bh
	aI = bi
	goto A
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fT
	fY = m.G1
	if fV != 0 {
		goto bi
	}
	fZ = 99017
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fY + fZ
	i3 = m.G39
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, fY+49410, b+64)
	a = m.M
	bg = fU
	bh = fW
	bi = fX
	goto B
aa:
	fQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cc = 0
	fS = 2329
	i2 = Fn11124(m)
	a = m.M
	if i2 == cc {
		goto bk
	}
	bg = J
	bh = cc
	bi = fS
	goto B
b:
	fO = m.G1
	Fn10864(m, fO+76568, w, fO+1359)
	a = m.M
	aj = 0
	ak = x
	al = e
	goto z
ac:
	w = fN
	x = 0
	goto b
u:
	fN = 2331
	goto ac
ad:
	fK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fK {
		goto ae
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fL
	if fL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	fM = 2332
	i1 = Fn11124(m)
	a = m.M
	if i1 == 0 {
		goto bl
	}
	bg = K
	bh = e
	bi = fM
	goto B
af:
	aE = fI
	aF = fG
	aG = fH
	aH = e
	aI = 2332
	goto A
ag:
	w = 2338
	x = d
	goto b
U:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	as = c2
	e = c3
	goto i
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(g5)+112))
	J = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if J != 0 {
		goto bn
	}
	fP = 0
	goto aa
ai:
	aZ = 0
	n = f
	o = aZ
	p = aZ
	q = aZ
	r = aZ
	s = 2329
	goto a
a7:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h != 0 {
		goto bm
	}
	goto ai
S:
	*(*int32)(unsafe.Add(a, uint32(bL))) = cT + 1
	ap = cU
	aq = bL
	goto T
bo:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cR + 1
bp:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= cS {
		ap = aY
		aq = bK
		goto T
	}
	cT = cS
	cU = aY
	bL = bK
	goto S
R:
	if ao < 3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	gY = m.G1
	gZ = m.G39
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+98481, b+80)
	a = m.M
	goto ai
a6:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cN == 2 {
		goto bo
	}
	ao = cN
	goto R
bq:
	bH = 0
	cO = 2329
	if !(bH <= ao) {
		bI = 0
		n = f
		o = bI
		p = bI
		q = bI
		r = bH
		s = cO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	cP = m.G1
	if ao == 1 {
		goto br
	}
	cQ = 26280
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP + cQ
	g2 = m.G39
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, cP+49410, b+96)
	a = m.M
	bJ = 0
	n = f
	o = bJ
	p = bJ
	q = bJ
	r = bH
	s = cO
	goto a
br:
	cQ = 99017
	goto bs
bn:
	ar = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ar == 0 {
		fP = 1
		goto aa
	}
	g6 = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	g7 = Fn11125(m, g6, 2)
	a = m.M
	if !(0 <= g7) {
		aE = J
		aF = h
		aG = ar
		aH = 0
		aI = 2329
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		as = J
		e = ar
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		as = J
		e = ar
		goto i
	}
	c1 = h
	c2 = J
	c3 = ar
	goto U
a9:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bt
	}
	ha = m.G8
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, c6, hb)
	a = m.M
	if hc == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	c7 = Fn10871(m, bN)
	a = m.M
	if c7 == 0 {
		goto u
	}
	G = c7
	goto V
ba:
	bO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < c8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = c8 + 1
bu:
	c9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c9 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c9 + 1
bv:
	da = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	dc = b + 144
	au = bO
	aa = bP
	dd = 2
	goto bb
bc:
	hj = m.Env.PyObject_SetAttr(m, c, di, R)
	a = m.M
	dk = hj
	goto bd
be:
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	dq = 0
	g = m.Env.PyObject_VectorcallMethod(m, hl, b+144, int32(-2147483646), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if g == 0 {
		w = 2332
		x = dq
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hm = m.G16
	if dt == hm {
		goto bx
	}
	hn = m.G22
	if dt != hn {
		goto by
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if du != 2 {
		av = du
		goto am
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dw {
		dx = dv
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dw + 1
	ho = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dx = ho
bz:
	bQ = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dy <= 1073741823 {
		dH = dy
		bT = bQ
		dI = a0
		goto an
	}
	aw = bQ
	ax = a0
ao:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dJ {
		t = aw
		v = ax
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	if dK == 0 {
		dP = g
		dQ = aw
		dR = ax
		goto ap
	}
	t = aw
	v = ax
k:
	hz = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[102])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hA)+76))
	if dT == 0 {
		goto bA
	}
	hB = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, c, dS, v)
	a = m.M
	dU = hB
bB:
	dV = 0
	if dU < dV {
		fG = dV
		fH = t
		fI = v
		goto af
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto aq
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	hD = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[103])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if dZ == 0 {
		goto bC
	}
	hF = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, c, dY, t)
	a = m.M
	d0 = hF
bD:
	d1 = 0
	if d1 <= d0 {
		goto bE
	}
	d2 = 0
	y = d2
	z = d2
	A = t
	B = d1
	C = e
	D = 2332
	goto c
ap:
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	t = dQ
	v = dR
	goto k
bF:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto ar
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	hw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	K = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K != 0 {
		goto bG
	}
	fJ = 0
	goto ad
as:
	bU = 0
	n = g
	o = bU
	p = bU
	q = bU
	r = e
	s = 2332
	goto a
by:
	i = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if i != 0 {
		goto bF
	}
	goto as
an:
	*(*int32)(unsafe.Add(a, uint32(bT))) = dH + 1
	aw = bT
	ax = dI
	goto ao
bH:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dF + 1
bI:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= dG {
		aw = bS
		ax = a1
		goto ao
	}
	dH = dG
	bT = bS
	dI = a1
	goto an
am:
	if av < 3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hp = m.G1
	hq = m.G39
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+98481, b+32)
	a = m.M
	goto as
bx:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dz == 2 {
		goto bH
	}
	av = dz
	goto am
bJ:
	bR = 0
	dA = 2332
	if !(bR <= av) {
		dB = 0
		n = g
		o = dB
		p = dB
		q = bR
		r = e
		s = dA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	dC = m.G1
	if av == 1 {
		goto bK
	}
	dD = 26280
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC + dD
	ht = m.G39
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dC+49410, b+48)
	a = m.M
	dE = 0
	n = g
	o = dE
	p = dE
	q = bR
	r = e
	s = dA
	goto a
bK:
	dD = 99017
	goto bL
bG:
	ay = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ay == 0 {
		fJ = 1
		goto ad
	}
	hx = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hy = Fn11125(m, hx, 2)
	a = m.M
	if hy < 0 {
		fG = i
		fH = ay
		fI = K
		goto af
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		t = ay
		v = K
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		t = ay
		v = K
		goto k
	}
	dP = i
	dQ = ay
	dR = K
	goto ap
bA:
	hC = m.Env.PyObject_SetAttr(m, c, dS, v)
	a = m.M
	dU = hC
	goto bB
bC:
	hG = m.Env.PyObject_SetAttr(m, c, dY, t)
	a = m.M
	d0 = hG
	goto bD
bE:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	hH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[100])))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if d6 == 0 {
		goto bM
	}
	hJ = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	j = hJ
bN:
	if j != 0 {
		goto bO
	}
	fN = 2333
	goto ac
bM:
	hK = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	j = hK
	goto bN
bO:
	hL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hM = m.G11
	if hL != hM {
		goto bP
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d7 <= 1073741823 {
		goto bQ
	}
	d = j
C:
	hO = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[102])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if ec == 0 {
		goto bR
	}
	hQ = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, c, eb)
	a = m.M
	k = hQ
bS:
	if k != 0 {
		goto bT
	}
	w = 2334
	x = d
	goto b
au:
	if 1073741823 < bX {
		d = a2
		goto C
	}
	ea = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ea
	if ea != 0 {
		d = a2
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = a2
	goto C
bP:
	d9 = m.Env.PyNumber_Long(m, j)
	a = m.M
	if d9 != 0 {
		goto bU
	}
	bW = 0
	n = j
	o = bW
	p = bW
	q = bW
	r = e
	s = 2333
	goto a
bQ:
	d8 = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = d8
	bX = d8
	a2 = j
	goto au
bU:
	hN = *(*int32)(unsafe.Add(a, uint32(j)))
	bX = hN
	a2 = d9
	goto au
bR:
	hR = m.Env.PyObject_GetAttr(m, c, eb)
	a = m.M
	k = hR
	goto bS
bT:
	hS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hT = m.G11
	if hS != hT {
		goto bV
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if ed <= 1073741823 {
		goto bW
	}
	L = k
D:
	a4 = 0
	H = Fn11257(m, d, L)
	a = m.M
	if H != 0 {
		goto bX
	}
	n = L
	o = 0
	p = a4
	q = d
	r = e
	s = 2334
	goto a
av:
	if 1073741823 < bY {
		L = a3
		goto D
	}
	eh = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eh
	if eh != 0 {
		L = a3
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	L = a3
	goto D
bV:
	ef = m.Env.PyNumber_Long(m, k)
	a = m.M
	if ef != 0 {
		goto bY
	}
	eg = 0
	y = eg
	z = eg
	A = k
	B = d
	C = e
	D = 2334
	goto c
bW:
	ee = ed + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	a3 = k
	bY = ee
	goto av
bY:
	hU = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = ef
	bY = hU
	goto av
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto aw
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	if ej != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	hV = m.G5
	if H != hV {
		goto bZ
	}
	hW = m.G5
	if d == hW {
		goto E
	}
	b5 = 1
ax:
	es = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	if b5 == 0 {
		goto l
	}
	h2 = m.G33
	if E == h2 {
		goto az
	}
	h3 = m.G34
	if E == h3 {
		goto az
	}
	h4 = m.G5
	if E != h4 {
		goto b0
	}
az:
	h5 = m.G33
	ev = base.B2i32(E == h5)
b1:
	if ev == 0 {
		goto b2
	}
	h6 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[104])))
	h7 = m.G5
	if b6 == h7 {
		goto b3
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(ew)+84))
	h9 = m.G15
	if ew == h9 {
		goto aA
	}
	if h8&268435456 == 0 {
		goto aA
	}
b3:
	ia = m.Env.PyNumber_Remainder(m, b6, c)
	a = m.M
	ab = ia
b4:
	if ab == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	ic = m.G39
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aA = Fn10857(m, id, b+148, -2147483647)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ex {
		goto aB
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ey
	if ey != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	if aA == 0 {
		goto m
	}
	b7 = 0
	Fn10898(m, aA, b7, b7, b7)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ez {
		goto m
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eA
	if eA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	w = 2336
	x = d
	goto b
F:
	b5 = base.B2i32(b4 != 0)
	goto ax
b5:
	h0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = h0 - h1
	goto F
n:
	b5 = a6
	goto ax
E:
	a6 = 0
	goto n
bZ:
	ek = 1
	hX = m.G5
	if d == hX {
		a6 = ek
		goto n
	}
	if H == d {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a5 != bZ {
		goto b6
	}
	az = int32(uint32(a5) >> 3)
b7:
	if az == 0 {
		goto E
	}
	if az == 1 {
		goto b5
	}
	eq = az<<2 + 8
	b0 = H + eq
	b1 = d + eq
	b2 = az
b8:
	hY = *(*int32)(unsafe.Add(a, uint32(b0)))
	hZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = hY - hZ
	if uint32(b2) < 2 {
		b4 = b3
		goto F
	}
	er = -4
	if b3 == 0 {
		b0 = b0 + er
		b1 = b1 + er
		b2 = b2 + -1
		goto b8
	}
	b4 = b3
	goto F
b6:
	el = 3
	em = a5 & el
	if em != bZ&el {
		a6 = ek
		goto n
	}
	en = 1
	eo = 3
	ep = int32(uint32(a5) >> (uint(eo) % 32))
	if base.B2i32(ep-int32(uint32(bZ)>>(uint(eo)%32)) != 0)&base.B2i32(em != en) != 0 {
		a6 = en
		goto n
	}
	az = ep
	goto b7
l:
	iu = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[103])))
	iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if e1 == 0 {
		goto b9
	}
	iw = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, c, e0)
	a = m.M
	I = iw
ca:
	if I != 0 {
		goto cb
	}
	w = 2341
	x = d
	goto b
b0:
	eu = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= eu {
		ev = eu
		goto b1
	}
	w = 2335
	x = d
	goto b
b2:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[130])))
	u = Fn10859(m, ig)
	a = m.M
	if u == 0 {
		goto ag
	}
	ih = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[102])))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if eC == 0 {
		goto cc
	}
	ij = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, c, eB)
	a = m.M
	l = ij
cd:
	eD = 2339
	if l != 0 {
		goto ce
	}
	n = u
	o = 0
	p = a4
	q = d
	r = e
	s = eD
	goto a
aA:
	ib = m.Env.PyUnicode_Format(m, b6, c)
	a = m.M
	ab = ib
	goto b4
cc:
	ik = m.Env.PyObject_GetAttr(m, c, eB)
	a = m.M
	l = ik
	goto cd
ce:
	il = *(*int32)(unsafe.Add(a, uint32(l)+4))
	im = m.G11
	if il != im {
		goto cf
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l)))
	if eE <= 1073741823 {
		goto cg
	}
	N = l
G:
	aB = Fn11257(m, d, N)
	a = m.M
	if aB != 0 {
		goto ch
	}
	n = u
	o = N
	p = a4
	q = d
	r = e
	s = 2338
	goto a
aC:
	if 1073741823 < b8 {
		N = a7
		goto G
	}
	eH = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eH
	if eH != 0 {
		N = a7
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	N = a7
	goto G
cf:
	eG = m.Env.PyNumber_Long(m, l)
	a = m.M
	if eG != 0 {
		goto ci
	}
	a9 = u
	ba = 0
	bb = l
	bc = a4
	bd = d
	be = e
	bf = eD
	goto bf
cg:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = eF
	a7 = l
	b8 = eF
	goto aC
ci:
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = eG
	b8 = in
	goto aC
ch:
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto aD
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eJ
	if eJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	io = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ip = m.G32
	if io == ip {
		goto cj
	}
	aC = u
	cb = 0
	eO = b + 148
	eP = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB
	S = Fn10857(m, aC, eO, eP)
	a = m.M
	Fn10823(m, cb)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aE:
	eS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	if S == 0 {
		goto ag
	}
	iq = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[100])))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(ir)+76))
	if eV == 0 {
		goto cl
	}
	is = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, c, eU, S)
	a = m.M
	eW = is
cm:
	eX = 0
	if eX <= eW {
		goto cn
	}
	y = eX
	z = 0
	A = S
	B = d
	C = e
	D = 2338
	goto c
cj:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eK {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eK + 1
co:
	eL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eL {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eL + 1
cp:
	eM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eM {
		goto aG
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eN
	if eN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	aC = b9
	cb = ca
	eO = b + 144
	eP = 2
	goto ck
cl:
	it = m.Env.PyObject_SetAttr(m, c, eU, S)
	a = m.M
	eW = it
	goto cm
cn:
	eY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eY {
		goto l
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eZ
	if eZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto l
b9:
	ix = m.Env.PyObject_GetAttr(m, c, e0)
	a = m.M
	I = ix
	goto ca
cb:
	iy = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[105])))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if e3 == 0 {
		goto cq
	}
	iA = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	T = iA
cr:
	if T != 0 {
		goto cs
	}
	e4 = 0
	y = e4
	z = e4
	A = I
	B = d
	C = e
	D = 2341
	goto c
cq:
	iB = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	T = iB
	goto cr
cs:
	e5 = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[106])))
	ac = Fn10862(m, T, iD, e5)
	a = m.M
	if ac == 0 {
		n = T
		o = e5
		p = I
		q = d
		r = e
		s = 2341
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto aH
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aH:
	e8 = 0
	e9 = Fn11092(m, I, ac)
	a = m.M
	if !(e8 <= e9) {
		y = e8
		z = ac
		A = I
		B = d
		C = e
		D = 2341
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto aI
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if e9 == 0 {
		goto ct
	}
	iF = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[107])))
	if a8 == 0 {
		goto cu
	}
	iG = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, fe)
	a = m.M
	O = iG
cv:
	if O != 0 {
		goto cw
	}
	w = 2342
	x = d
	goto b
d:
	fB = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if fC <= 1073741823 {
		goto cx
	}
	aj = fB
	ak = d
	al = e
	goto z
aK:
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
	goto d
ct:
	iM = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[103])))
	if a8 == 0 {
		goto cy
	}
	iN = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, fl)
	a = m.M
	P = iN
cz:
	if P != 0 {
		goto cA
	}
	w = 2343
	x = d
	goto b
cu:
	iH = m.Env.PyObject_GetAttr(m, c, fe)
	a = m.M
	O = iH
	goto cv
cw:
	iI = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[108])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	if fg == 0 {
		goto cB
	}
	iK = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, c, ff, O)
	a = m.M
	fh = iK
cC:
	fi = 0
	if fi <= fh {
		goto cD
	}
	aO = fi
	aP = O
	aQ = d
	aR = e
	aS = 2342
	goto Y
cB:
	iL = m.Env.PyObject_SetAttr(m, c, ff, O)
	a = m.M
	fh = iL
	goto cC
cD:
	fj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fj {
		goto d
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fk
	if fk == 0 {
		fA = O
		goto aK
	}
	goto d
cy:
	iO = m.Env.PyObject_GetAttr(m, c, fl)
	a = m.M
	P = iO
	goto cz
cA:
	iP = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[105])))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if fn == 0 {
		goto cE
	}
	iR = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	U = iR
cF:
	if U != 0 {
		goto cG
	}
	aO = 0
	aP = P
	aQ = d
	aR = e
	aS = 2343
	goto Y
cE:
	iS = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	U = iS
	goto cF
cG:
	fo = 0
	fp = Fn11092(m, P, U)
	a = m.M
	if !(fo <= fp) {
		y = fo
		z = P
		A = U
		B = d
		C = e
		D = 2343
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto aL
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aL:
	fs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fs {
		goto aM
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ft
	if ft != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	if fp == 0 {
		goto d
	}
	aD = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[131])))
	iU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[110])))
	iV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[98])))
	iW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[132])))
	V = Fn10856(m, aD+863424, 0, iT, F, iU, iV, iW)
	a = m.M
	if V == 0 {
		w = 2344
		x = d
		goto b
	}
	iX = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[108])))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(iY)+76))
	if fv == 0 {
		goto cH
	}
	iZ = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, c, fu, V)
	a = m.M
	fw = iZ
cI:
	fx = 0
	if fx <= fw {
		goto cJ
	}
	y = fx
	z = 0
	A = V
	B = d
	C = e
	D = 2344
	goto c
cH:
	i0 = m.Env.PyObject_SetAttr(m, c, fu, V)
	a = m.M
	fw = i0
	goto cI
cJ:
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fy {
		goto d
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fz
	if fz != 0 {
		goto d
	}
	fA = V
	goto aK
cx:
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC + 1
	aj = fD
	ak = d
	al = e
	goto z
bl:
	fT = fJ
	fU = K
	fV = base.B2i32(K == 0)
	fW = e
	fX = fM
	goto Z
bk:
	fT = fP
	fU = J
	fV = base.B2i32(J == 0)
	fW = cc
	fX = fS
	goto Z
bi:
	fZ = 26280
	goto bj
bh:
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f1
	bk = 0
	if f1 != 0 {
		ad = bk
		ae = aF
		af = aG
		ag = bk
		ah = aH
		ai = aI
		goto j
	}
	f2 = aE
	f3 = bk
	f4 = aF
	f5 = aG
	f6 = bk
	f7 = aH
	f8 = aI
	goto X
}
func Fn11927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, fJ, b, bZ, a2, a3, b0, a4, b1, a5, b2, fK, fL, b3, fM, au int32
	var b4, a6, b5, fN, b6, fO, b7, a7, fP, av, fQ, fR, fS, aw, b8, b9 int32
	var ax, ca, cb, ay, cc, a8, a9, ba, cd, fT, az, ce, bb, fU, cf, fV int32
	var cg, af, d, c, bc, ch, fW, bd, fX, ag, ci, O, fY, cj, ck, cl int32
	var fZ, f0, f1, aA, cm, cn, aB, co, cp, cq, cr, f2, f3, f4, cs, h int32
	var f5, f6, f7, f8, ct, cu, cv, cw, cx, cy, cz, f9, be, ga, ah, cA int32
	var cB, gb, gc, gd, cC, n, ge, gf, aC, bf, cD, cE, cF, cG, cH, ai int32
	var cI, cJ, cK, aD, aE, cL, cM, cN, cO, cP, cQ, cR, cS, gg, bg, gh int32
	var aj, cT, cU, gi, gj, gk, cV, bh, C, gl, cW, gm, cX, gn, gp, i int32
	var cY, cZ, c0, gq, gr, aF, bi, c1, c2, c3, c4, P, c5, ak, c6, c7 int32
	var D, c8, c9, da, db, al, gs, dc, gt, dd, gu, gv, de, df, dg, dh int32
	var di, dj, gw, bj, gx, am, dk, dl, gy, gz, gA, dm, j, gB, dn, gC int32
	var do, gD, gE, k, aG, dp, gF, gG, aH, aI, dq, dr, ds, dt, an, du int32
	var Q, dv, dw, E, dx, dy, dz, dA, dB, gH, dC, gI, dD, gJ, gK, dE int32
	var dF, dG, dH, aJ, bk, dI, bl, o, dJ, gL, dK, gM, dL, gN, gO, dM int32
	var bm, dN, dO, bn, aK, p, bo, bp, gP, dP, gQ, dQ, gR, gS, dR, dS int32
	var dT, dU, dV, dW, gT, bq, gU, ao, dX, dY, gV, gW, gX, dZ, br, bs int32
	var bt, d0, q, r, d1, e, gY, d2, gZ, g0, g1, bu, g2, g3, d3, d4 int32
	var g4, bv, F, bw, g5, d5, d6, d7, g6, g7, bx, by, d8, d9, g8, R int32
	var u, ea, G, eb, ec, ap, ed, s, t, g9, ha, bz, ee, ef, bA, eg int32
	var eh, ei, hb, hc, hd, aq, ej, ek, el, em, he, en, eo, ep, hf, hg int32
	var H, hh, eq, hi, hj, hk, hl, hm, v, er, es, bB, f, g, hn, ho int32
	var hp, bC, et, eu, ev, bD, ew, ex, ey, hq, hr, hs, ar, ez, eA, eB int32
	var eC, eD, eE, bE, ht, hu, eF, bF, eG, hv, eH, eI, eJ, eK, bG, eL int32
	var w, hw, bH, bI, hx, eM, eN, hy, bJ, eO, bK, eP, eQ, hz, bL, bM int32
	var aL, I, eR, eS, eT, eU, eV, hA, hB, aM, eW, eX, eY, eZ, x, hC int32
	var hD, e0, S, hE, bN, e1, bO, e2, bP, e3, hF, bQ, bR, e4, T, e5 int32
	var e6, e7, hG, hH, aN, e8, e9, fa, fb, bS, fc, bT, fd, fe, hI, hJ int32
	var hK, ff, bU, bV, bW, bX, bY, aO, fg, fh, fi, fj, fk, fl, fm, U int32
	var V, W, fn, l, y, z, A, B, fo, fp, J, fq, K, L, N, aP int32
	var aQ, aR, aS, fr, aT, aU, aV, aW, aX, fs, ft, X, Y, Z, aa, aY int32
	var fu, fv, fw, ab, ac, ad, ae, fx, fy, fz, fA, fB, fC, aZ, fD, fE int32
	var a0, fF, fG, a1, fH, fI, as int32
	var hL, hM int64
	_, _, _, _, _ = fS, fY, f1, g1, hk
	at = 0
	fJ = m.G0
	b = fJ - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bZ = m.G1
	hL = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hM
	if l3 == at {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 < 0 {
		goto l
	}
	if a2 == 0 {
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
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 77850
	fY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aK
	}
	cj = O + 7019
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	if l2 < 1 {
		goto aM
	}
	ck = 3
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	if l2 < 1 {
		goto aO
	}
	cl = O + 26280
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	fZ = m.G26
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, O+98397, b)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < co {
		goto n
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cp
	if cp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	cq = m.G1
	Fn11824(m, cq+74973, 75, cq+2174)
	a = m.M
	as = 0
i:
	m.G0 = b + 160
	return as
o:
	if ad == 0 {
		goto p
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fx {
		goto p
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fy
	if fy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	if ae == 0 {
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fz {
		goto q
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fA
	if fA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	if ab == 0 {
		goto r
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fB {
		goto r
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fC
	if fC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aZ == 0 {
		goto s
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fD {
		goto s
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fE
	if fE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto t
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fF {
		goto t
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fG
	if fG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a1 == 0 {
		as = ac
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fH {
		as = ac
		goto i
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fI
	if fI != 0 {
		as = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	as = ac
	goto i
e:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aY == 0 {
		goto u
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fu {
		goto u
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fv
	if fv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
u:
	fw = m.G1
	Fn11824(m, fw+74973, aa, fw+2174)
	a = m.M
	ab = X
	ac = 0
	ad = Y
	ae = Z
	goto o
K:
	fs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fs {
		X = aT
		Y = aU
		Z = aV
		aa = aW
		goto e
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ft
	if ft != 0 {
		X = aT
		Y = aU
		Z = aV
		aa = aW
		goto e
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	X = aT
	Y = aU
	Z = aV
	aa = aW
	goto e
v:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fr == 0 {
		X = aP
		Y = aQ
		Z = aR
		aa = aS
		goto e
	}
	aT = aP
	aU = aQ
	aV = aR
	aW = aS
	aX = fr
	goto K
c:
	aP = 0
	aQ = K
	aR = L
	aS = N
	goto v
d:
	fq = 0
	K = fq
	L = fq
	N = J
	goto c
L:
	J = 76
	goto d
w:
	f5 = m.G33
	if h == f5 {
		goto M
	}
	f6 = m.G34
	if h == f6 {
		goto M
	}
	f7 = m.G5
	if h != f7 {
		goto aQ
	}
M:
	f8 = m.G33
	cv = base.B2i32(h == f8)
aR:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto N
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if cv != 0 {
		goto j
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	cz = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[135])))
	be = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[136])))
	ga = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f9, be, ga)
	a = m.M
	if ah == cy {
		goto aS
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		n = ah
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cA + 1
	n = ah
O:
	ge = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gf = m.G32
	if ge == gf {
		goto aT
	}
	cH = b + 116
	ai = n
	cI = 0
	cJ = -2147483648
aU:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cI
	aD = Fn11834(m, ai, cH, cJ)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aE == cK {
		goto x
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cL {
		goto x
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM
	if cM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
x:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		goto P
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
P:
	if aD != 0 {
		goto aV
	}
	K = cN
	L = 0
	N = 77
	goto c
aW:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto aX
	}
	f2 = m.G8
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cr, f3)
	a = m.M
	if f4 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cs = Fn11841(m, bd)
	a = m.M
	if cs == 0 {
		goto L
	}
	h = cs
	goto w
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bc
	ch = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[135])))
	bd = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[137])))
	fX = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bd, fX)
	a = m.M
	if ag == bc {
		goto aW
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ci {
		h = ag
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci + 1
	h = ag
	goto w
G:
	switch l2 + -1 {
	case 0:
		a8 = at
		a9 = 0
		goto Q
	case 1:
		cb = at
		goto R
	case 2:
		goto aY
	default:
		goto aJ
	}
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b9
	if b9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto h
H:
	fK = m.G1
	fL = Fn11928(m, l3, l1+l2<<2, b+112, b+96, l2, a2, fK+77850)
	a = m.M
	if fL < 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b3 != 0 {
		a6 = b3
		goto aZ
	}
	fM = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[138])))
	b4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b4 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	a6 = au
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b5 != 0 {
		a7 = b5
		goto a1
	}
	fN = m.G33
	b6 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < b6 {
		goto a2
	}
	fO = m.G33
	*(*int32)(unsafe.Add(a, uint32(fO))) = b6 + 1
a2:
	b7 = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	a7 = b7
a1:
	if l2 != 0 {
		af = a7
		d = a6
		goto k
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fP != 0 {
		af = a7
		d = a6
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av + 99017
	fQ = m.G26
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, av+98397, b+64)
	a = m.M
	goto l
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b2 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	goto H
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b1 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	goto I
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b0 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	goto J
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cd {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cd + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	if a9 != 0 {
		bb = a9
		goto a7
	}
	fT = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[138])))
	ce = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ce {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ce + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	bb = az
a7:
	if a8 != 0 {
		af = a8
		d = bb
		goto k
	}
	fU = m.G33
	cf = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < cf {
		goto a9
	}
	fV = m.G33
	*(*int32)(unsafe.Add(a, uint32(fV))) = cf + 1
a9:
	cg = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	af = cg
	d = bb
	goto k
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cc {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cc + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	a8 = cb
	a9 = ay
	goto Q
aY:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ca {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ca + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	cb = ax
	goto R
aK:
	cj = O + 7679
	goto aL
aM:
	ck = 1
	goto aN
aO:
	cl = O + 99017
	goto aP
S:
	J = 77
	goto d
T:
	J = 79
	goto d
b:
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fo {
		goto U
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fp
	if fp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	aP = B
	aQ = y
	aR = z
	aS = A
	goto v
f:
	fn = 0
	l = U
	y = V
	z = fn
	A = W
	B = fn
	goto b
aQ:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ct <= cu {
		cv = cu
		goto aR
	}
	U = h
	V = ct
	W = 76
	goto f
j:
	cS = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[135])))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[139])))
	gh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bg, gh)
	a = m.M
	if aj == 0 {
		goto bc
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cT + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	C = aj
be:
	gl = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[140])))
	gm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cX == 0 {
		goto bf
	}
	gn = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, C, cW)
	a = m.M
	i = gn
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	cY = 78
	if i == 0 {
		J = cY
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cZ {
		goto V
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	if c0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gr = m.G32
	if gq == gr {
		goto bh
	}
	P = 0
	c5 = b + 116
	ak = i
	c6 = -2147483648
bi:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	D = Fn11834(m, ak, c5, c6)
	a = m.M
	if P == c7 {
		goto y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c8 {
		goto y
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c9
	if c9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	da = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < da {
		goto W
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = db
	if db != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	if D == al {
		aP = al
		aQ = al
		aR = al
		aS = cY
		goto v
	}
	gs = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[141])))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gt)+76))
	if dd == 0 {
		goto bj
	}
	gu = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, c, dc, D)
	a = m.M
	de = gu
bk:
	df = 0
	if df <= de {
		goto bl
	}
	U = D
	V = df
	W = 78
	goto f
aS:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bm
	}
	gb = m.G8
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, cB, gc)
	a = m.M
	if gd == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cC = Fn11841(m, be)
	a = m.M
	if cC == 0 {
		goto S
	}
	n = cC
	goto O
aT:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aC
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cD {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD + 1
bn:
	cE = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cE {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cE + 1
bo:
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		goto X
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	if cG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	cH = b + 112
	ai = bf
	cI = aC
	cJ = 1
	goto aU
aV:
	cQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto j
Y:
	gY = m.G5
	if e != gY {
		goto bp
	}
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2 + 19215
	gZ = m.G4
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, d2+98657, b+32)
	a = m.M
	J = 82
	goto d
a:
	d1 = 0
	X = d1
	Y = q
	Z = d1
	aa = r
	goto e
bc:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto Z
	}
	gi = m.G8
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, cU, gj)
	a = m.M
	if gk != 0 {
		goto bq
	}
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cV
	q = cV
	r = 78
	goto a
Z:
	bh = Fn11841(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	if bh != 0 {
		C = bh
		goto be
	}
	q = 0
	r = 78
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bf:
	gp = m.Env.PyObject_GetAttr(m, C, cW)
	a = m.M
	i = gp
	goto bg
bh:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c1 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c1 + 1
br:
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c2 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = c2 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto aa
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	P = bi
	c5 = b + 112
	ak = aF
	c6 = 1
	goto bi
bj:
	gv = m.Env.PyObject_SetAttr(m, c, dc, D)
	a = m.M
	de = gv
	goto bk
bl:
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dg {
		goto ab
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if dh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = di
	dj = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[135])))
	bj = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[142])))
	gx = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bj, gx)
	a = m.M
	if am == di {
		goto bt
	}
	dk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dk {
		j = am
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dk + 1
	j = am
ac:
	gB = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[140])))
	gC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if do == 0 {
		goto bu
	}
	gD = m.T0[do].(func(*base.Module, int32, int32) int32)(m, j, dn)
	a = m.M
	k = gD
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto bw
	}
	if 1073741823 < aG {
		goto ad
	}
	dp = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	gF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gG = m.G32
	if gF == gG {
		goto bx
	}
	an = k
	du = b + 116
	Q = 0
	dv = -2147483648
by:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	E = Fn11834(m, an, du, dv)
	a = m.M
	if Q == dw {
		goto z
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dx {
		goto z
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dy
	if dy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dA {
		goto ae
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dB
	if dB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if E != 0 {
		goto bz
	}
	q = dz
	r = 79
	goto a
bt:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bA
	}
	gy = m.G8
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, dl, gz)
	a = m.M
	if gA == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	dm = Fn11841(m, bj)
	a = m.M
	if dm == 0 {
		goto T
	}
	j = dm
	goto ac
bu:
	gE = m.Env.PyObject_GetAttr(m, j, dn)
	a = m.M
	k = gE
	goto bv
bw:
	bs = 79
	bt = 0
	if 1073741823 < aG {
		q = bt
		r = bs
		goto a
	}
	d0 = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d0
	if d0 != 0 {
		q = bt
		r = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = bt
	r = bs
	goto a
bx:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dq {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dq + 1
bB:
	dr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dr {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dr + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto af
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	an = aI
	du = b + 112
	Q = aH
	dv = 1
	goto by
bz:
	gH = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[143])))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gI)+76))
	if dD == 0 {
		goto bD
	}
	gJ = m.T0[dD].(func(*base.Module, int32, int32, int32) int32)(m, c, dC, E)
	a = m.M
	dE = gJ
bE:
	dF = 0
	if dF <= dE {
		goto bF
	}
	U = E
	V = dF
	W = 79
	goto f
bD:
	gK = m.Env.PyObject_SetAttr(m, c, dC, E)
	a = m.M
	dE = gK
	goto bE
bF:
	dG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		J = 80
		goto d
	}
	bk = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bk
	dI = 80
	bl = 0
	if bk == bl {
		U = aJ
		V = bl
		W = dI
		goto f
	}
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	if o == 0 {
		U = aJ
		V = bl
		W = dI
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aJ
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dJ
	gL = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[144])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gM)+76))
	if dL == dJ {
		goto bG
	}
	gN = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, c, dK, o)
	a = m.M
	dM = gN
bH:
	bm = 0
	if bm <= dM {
		goto bI
	}
	K = bm
	L = 0
	N = 80
	goto c
bG:
	gO = m.Env.PyObject_SetAttr(m, c, dK, o)
	a = m.M
	dM = gO
	goto bH
bI:
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dN {
		goto ah
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	if dO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	bn = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bn
	if bn == 0 {
		K = bm
		L = 0
		N = 81
		goto c
	}
	aK = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	if aK == 0 {
		q = 0
		r = 81
		goto a
	}
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		bo = 0
		aT = bo
		aU = bo
		aV = bo
		aW = 81
		aX = aK
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bn
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	gP = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[145])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gQ)+76))
	if dQ == bp {
		goto bJ
	}
	gR = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, p)
	a = m.M
	dR = gR
bK:
	dS = 0
	if dS <= dR {
		goto bL
	}
	U = p
	V = dS
	W = 81
	goto f
bJ:
	gS = m.Env.PyObject_SetAttr(m, c, dP, p)
	a = m.M
	dR = gS
	goto bK
bL:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto ai
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	dW = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[135])))
	bq = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[146])))
	gU = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bq, gU)
	a = m.M
	if ao == dV {
		goto bM
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dX {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dX + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	e = ao
	goto Y
bM:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto aj
	}
	gV = m.G8
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, dY, gW)
	a = m.M
	if gX != 0 {
		goto bO
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	q = dZ
	r = 82
	goto a
aj:
	br = Fn11841(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = br
	if br != 0 {
		e = br
		goto Y
	}
	q = 0
	r = 82
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bp:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g2 = m.G23
	g3 = m.G1
	if bu == g2 {
		goto bP
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[147])))
	d4 = m.G18
	g4 = base.B2i32(bu == d4)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g4
	if bu == d4 {
		goto ak
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	if d3 == bv {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	F = m.Env.PyObject_VectorcallMethod(m, d3, b+112, int32(-2147483647), int32(0))
	a = m.M
	if F != 0 {
		goto bR
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bw
	K = bw
	L = bw
	N = 82
	goto c
al:
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ap
	ed = ea
	s = ap
	t = ap
bS:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ha = Fn11929(m, G, g9, b+148, b+152, b+156, ed)
	a = m.M
	switch ha + 1 {
	case 0:
		l = G
		y = s
		z = t
		A = 82
		B = ap
		goto b
	case 1:
		goto bT
	default:
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if s == 0 {
		goto A
	}
	ee = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ee {
		goto A
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ef
	if ef != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if t == 0 {
		goto B
	}
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto B
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ei {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ei + 1
bU:
	hb = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hd, b+112, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto an
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	if ek != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aq != 0 {
		goto bV
	}
	l = G
	y = bz
	z = bA
	A = 83
	B = 0
	goto b
ao:
	ea = 0
	G = F
	goto al
g:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	if u != 0 {
		ea = R
		G = u
		goto al
	}
	J = 82
	goto d
bQ:
	g8 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	R = bv
	u = g8
	goto g
bR:
	d7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g6 = m.G16
	if d7 == g6 {
		goto ao
	}
	g7 = m.G22
	if d7 == g7 {
		goto ao
	}
	bx = m.Env.PyObject_GetIter(m, F)
	a = m.M
	by = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d8 {
		R = by
		u = bx
		goto g
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d9
	if d9 != 0 {
		R = by
		u = bx
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	R = by
	u = bx
	goto g
ak:
	g5 = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g5
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d5 {
		R = 1
		u = e
		goto g
	}
	d6 = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = d5 + d6
	R = d6
	u = e
	goto g
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 1
	goto ak
bT:
	en = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < en {
		goto ap
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	if eo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ep
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[149])))
	H = Fn11828(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	if H != 0 {
		goto bW
	}
	X = ep
	Y = s
	Z = t
	aa = 84
	goto e
bV:
	el = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < el {
		goto aq
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = em
	if em != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ed = he
	s = bz
	t = bA
	goto bS
bW:
	hh = m.G5
	if H != hh {
		goto bX
	}
	eq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq + 19215
	hi = m.G4
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, eq+98657, b+48)
	a = m.M
bY:
	K = s
	L = t
	N = 84
	goto c
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < er {
		goto ar
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = es
	if es != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	f = s
	g = t
b0:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hp = Fn11929(m, v, hn, b+144, b+152, b+156, ho)
	a = m.M
	switch hp + 1 {
	case 0:
		l = v
		y = f
		z = g
		A = 84
		B = bB
		goto b
	case 1:
		goto b1
	default:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if f == 0 {
		goto C
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < et {
		goto C
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eu
	if eu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ev
	bD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if g == ev {
		goto D
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ew {
		goto D
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ex
	if ex != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ey + 1
b2:
	hq = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	ar = m.Env.PyObject_VectorcallMethod(m, hs, b+112, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ez {
		goto as
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eA
	if eA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if ar != 0 {
		goto b3
	}
	l = v
	y = bC
	z = bD
	A = 85
	B = 0
	goto b
bX:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[147])))
	v = Fn11930(m, H, hm, b+148, b+140)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	if v != 0 {
		goto bZ
	}
	goto bY
b1:
	eD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eD {
		goto at
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eE
	if eE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
at:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ht = m.G22
	if bE == ht {
		goto b4
	}
	hu = m.G16
	if bE != hu {
		goto b5
	}
b4:
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
b6:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	eG = d + 12
	hv = m.G22
	eH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bE == hv {
		goto b7
	}
	eK = 1
	if eH < eK {
		bU = bF
		bV = d
		bW = eI
		bX = eJ
		goto E
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if eL < 1073741824 {
		bK = bG
		eP = eL
		goto au
	}
	bL = bG
	bM = eK
av:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bM
	aL = bL
	I = d
	eR = 1
	eS = eG
	eT = 0
	eU = d + 8
b8:
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eV + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aM = m.Env.PyObject_VectorcallMethod(m, hB, b+112, int32(-2147483645), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eW {
		goto aw
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eX
	if eX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if aM != 0 {
		goto ca
	}
	fl = aL
cb:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fm
	l = I
	y = f
	z = g
	A = 87
	B = fl
	goto b
b3:
	eB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eB {
		goto ax
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC
	if eC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f = bC
	g = bD
	goto b0
ay:
	fg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fg {
		goto az
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fh
	if fh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
az:
	fi = m.G5
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < fj {
		ab = bY
		ac = fi
		ad = f
		ae = g
		goto o
	}
	fk = m.G5
	*(*int32)(unsafe.Add(a, uint32(fk))) = fj + 1
	ab = bY
	ac = fk
	ad = f
	ae = g
	goto o
E:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	bY = bU
	aO = bV
	goto ay
aA:
	ff = 0
	bU = x
	bV = I
	bW = ff
	bX = ff
	goto E
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fc
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fd
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == fd {
		goto aC
	}
	hI = m.G37
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = Fn11862(m, fe, hJ)
	a = m.M
	if hK != 0 {
		goto cc
	}
	l = bS
	y = f
	z = g
	A = 86
	B = bT
	goto b
au:
	eQ = 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eP + eQ
	hz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bL = bK
	bM = hz + eQ
	goto av
b7:
	eN = 1
	if eH < eN {
		bU = bF
		bV = d
		bW = eI
		bX = eJ
		goto E
	}
	hy = *(*int32)(unsafe.Add(a, uint32(eG)))
	bJ = *(*int32)(unsafe.Add(a, uint32(hy)))
	eO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eO {
		bL = bJ
		bM = eN
		goto av
	}
	bK = bJ
	eP = eO
	goto au
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = -1
	w = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if w == 0 {
		K = f
		L = g
		N = 86
		goto c
	}
	hw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	if bH == 0 {
		l = w
		y = f
		z = g
		A = 86
		B = 0
		goto b
	}
	bI = 0
	hx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eM = m.T0[bH].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if eM == bI {
		bS = w
		fc = hx
		bT = bI
		goto aB
	}
	aL = eM
	I = w
	eR = bI
	eS = w + 12
	eT = bH
	eU = w + 8
	goto b8
ca:
	eY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eY {
		goto aD
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eZ
	if eZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	x = aL
F:
	if eR == 0 {
		goto cd
	}
	hC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hD = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eU)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if hC != hD {
		goto ce
	}
	if e0 <= S {
		goto aA
	}
	hE = *(*int32)(unsafe.Add(a, uint32(eS)))
	bN = *(*int32)(unsafe.Add(a, uint32(hE+S<<2)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if e1 < 1073741824 {
		bP = bN
		e3 = e1
		goto aE
	}
	bQ = S
	bR = bN
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bQ + 1
	T = bR
cf:
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		goto aG
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aG:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, hH, b+112, int32(-2147483645), int32(0))
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	if aN != 0 {
		goto ch
	}
	fl = T
	goto cb
cd:
	e4 = m.T0[eT].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if e4 != 0 {
		T = e4
		goto cf
	}
	bS = I
	fc = 0
	bT = x
	goto aB
aE:
	*(*int32)(unsafe.Add(a, uint32(bP))) = e3 + 1
	hF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bQ = hF
	bR = bP
	goto aF
ce:
	if e0 <= S {
		goto aA
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I+16+S<<2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < e2 {
		bQ = S
		bR = bO
		goto aF
	}
	bP = bO
	e3 = e2
	goto aE
ch:
	fa = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fa {
		x = T
		goto F
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fb
	if fb != 0 {
		x = T
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	x = T
	goto F
aC:
	bY = bT
	aO = bS
	goto ay
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
}
