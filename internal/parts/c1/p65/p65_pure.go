//go:build !arm64 && !amd64

package p65

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p64"
	"unsafe"
)

func Fn433(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(uint32(b) >> 3)
	switch c {
	case 0:
		f = c
		goto a
	case 1:
		goto b
	default:
	}
	g = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	f = g
a:
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto c
	}
	e = d
d:
	return e
c:
	e = 0 - d
	goto d
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bd + 74245
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bd + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd + 106951
	gF = m.G16
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, bd+106331, b+176)
	a = m.M
b:
	gx = m.G1
	Fn780(m, gx+74218, 1413, gx+2244)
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
	Fn780(m, gn+74218, h, gn+2244)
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
	E = Fn948(m, i, bt, bt)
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
	gB = Fn927(m, l3, l1+l2<<2, b+232, bs, b+228, l2, bq, gA+74245, bs)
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
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bb + 74245
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bb + 106951
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, bb+106331, b+208)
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
	gK = m.G20
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cy, gL)
	a = m.M
	if gM == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cz = Fn783(m, bu)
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
	n = Fn772(m, ap, cO, cP)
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
	gU = m.G13
	if cU == gU {
		goto a1
	}
	gV = m.G11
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
	g7 = m.G26
	if c == g7 {
		goto U
	}
	g8 = m.G14
	if c == g8 {
		goto U
	}
	g9 = m.G5
	if c != g9 {
		goto a4
	}
U:
	ha = m.G26
	dp = base.B2i32(c == ha)
a5:
	if dp != 0 {
		goto a6
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[6])))
	y = Fn769(m, hc)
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
	iS = Fn1035(m)
	a = m.M
	if iS != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f6
	f9 = m.G1
	if G != 0 {
		goto a9
	}
	ga = 29040
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f9 + ga
	iT = m.G34
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, f9+55460, b+160)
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
	gP = m.G20
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_GivenExceptionMatches(m, cI, gQ)
	a = m.M
	if gR == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cJ = Fn783(m, bv)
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
	gY = m.G34
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, gX+106415, b+128)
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
	c3 = 29040
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2 + c3
	g1 = m.G34
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, c2+55460, b+144)
	a = m.M
	b6 = bz
	b7 = c1
	goto x
bj:
	c3 = 106951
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
	g6 = Fn1038(m, g5, 2)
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
	l = Fn948(m, c, ay, ay)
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
	ax = Fn772(m, aw, dy, dz)
	a = m.M
	Fn746(m, bF)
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
	Fn815(m, ax, dD, dD)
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
	ho = m.G33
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
	k = Fn772(m, aM, fj, fk)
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
	dO = Fn963(m, hy)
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
	iO = Fn1035(m)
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
	f5 = 29040
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f4 + f5
	iP = m.G34
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, f4+55460, b+112)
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
	H = Fn948(m, c, bL, bL)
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
	hB = m.G20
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
	dU = Fn783(m, bK)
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
	hG = m.G20
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, dX, hH)
	a = m.M
	if hI == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dY = Fn783(m, bM)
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
	z = Fn769(m, hK)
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
	j = Fn772(m, aH, eD, eE)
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
	h7 = m.G13
	if eJ == h7 {
		goto bY
	}
	h8 = m.G11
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
	hS = m.G33
	if ed == hS {
		goto b5
	}
	hT = m.G5
	if A != hT {
		ee = m.G1
		hU = *(*int32)(unsafe.Add(a, uint32(ed)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ee + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = hU
		hV = m.G16
		hW = *(*int32)(unsafe.Add(a, uint32(hV)))
		hX = m.Env.PyErr_Format(m, hW, ee+28805, b)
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
	aF = Fn772(m, aE, ej, ek)
	a = m.M
	Fn746(m, bP)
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
	Fn815(m, aF, eq, eq)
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
	h2 = m.G20
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, ex, h3)
	a = m.M
	if h4 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	ey = Fn783(m, bR)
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
	il = Fn1035(m)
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
	fe = 29040
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fd + fe
	im = m.G34
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, fd+55460, b+64)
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
	ib = m.G34
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, ia+106415, b+32)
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
	eS = 29040
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR + eS
	ie = m.G34
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, eR+55460, b+48)
	a = m.M
	V = bV
	W = c
	X = j
	Y = d
	Z = eQ
	goto h
ck:
	eS = 106951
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
	ik = Fn1038(m, ij, 2)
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
	fe = 106951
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
	ir = m.G13
	if fp == ir {
		goto co
	}
	is = m.G11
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
	iv = m.G34
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_Format(m, iw, iu+106415, b+80)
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
	fy = 29040
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fx + fy
	iy = m.G34
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, fx+55460, b+96)
	a = m.M
	bm = k
	bn = b2
	bo = fw
	goto l
cw:
	fy = 106951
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
	iD = Fn1038(m, iC, 2)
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
	iI = m.G16
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, iH+10588, b+16)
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
	f5 = 106951
	goto bM
a9:
	ga = 106951
	goto ba
}
func Fn1135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, gO, b, gP, bC, bD, ck, bE, gQ, gR, E, a5, gS, gT, gU, a6 int32
	var cl, e, cm, cn, gV, bF, gW, ah, co, a7, gX, gY, gZ, cp, cq, cr int32
	var g0, g1, g2, cs, v, g3, g4, bG, bH, ct, cu, cv, cw, cx, ai, S int32
	var cy, cz, d, cA, cB, cC, cD, g5, g6, g7, g8, cE, cF, cG, cH, a8 int32
	var F, cI, g9, bI, ha, aj, cJ, cK, hb, hc, hd, cL, G, cM, cN, cO int32
	var cP, cQ, cR, cS, he, bJ, hf, ak, cT, cU, hg, hh, hi, cV, w, hj int32
	var hk, bK, bL, cW, cX, cY, cZ, al, c0, T, c1, i, c2, c3, c4, c5 int32
	var c6, hl, hm, c7, c8, a9, c9, hn, da, bM, db, dc, am, ho, hp, hq int32
	var hr, bN, dd, de, df, hs, ht, hu, ba, dg, bO, dh, bP, di, dj, an int32
	var ao, dk, dl, o, dm, dn, hv, bQ, H, ap, do, hw, hx, dp, dq, dr int32
	var ds, dt, s, l, du, dv, hy, hz, dw, bb, dx, hA, hB, hC, hD, dy int32
	var bc, dz, dA, dB, dC, dD, hE, dE, dF, hF, hG, hH, dG, bR, bS, dH int32
	var c, f, hI, hJ, hK, hL, dI, dJ, bT, I, dK, hM, bU, hN, aq, dL int32
	var dM, hO, hP, hQ, dN, J, dO, dP, dQ, dR, dS, dT, hR, hS, z, hT int32
	var dU, hU, dV, hV, hW, r, dW, dX, dY, hX, U, dZ, hY, hZ, A, d0 int32
	var d1, d2, h0, h1, d3, h2, h3, h4, h5, h6, h7, bV, bW, d4, d5, d6 int32
	var d7, d8, bX, d9, ar, as, ea, eb, ec, ed, bd, ee, ef, eg, eh, h8 int32
	var bY, h9, at, ei, ej, ia, ib, ic, ek, x, id, ie, bZ, b0, el, em int32
	var en, eo, au, V, ep, eq, j, er, es, et, eu, ev, ig, ih, ew, ex int32
	var be, ey, ii, ez, b1, eA, eB, av, ij, ik, il, im, b2, eC, eD, eE int32
	var in, io, ip, bf, eF, b3, eG, eH, b4, eI, aw, ax, eJ, eK, p, eL int32
	var eM, iq, b5, K, ay, ir, is, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var g, h, eW, eX, eY, eZ, it, iu, e0, bg, e1, iv, iw, ix, iy, e2 int32
	var bh, e3, e4, iz, iA, iB, iC, e5, e6, b6, L, e7, iD, b7, iE, az int32
	var e8, e9, iF, iG, iH, fa, N, fb, fc, fd, fe, ff, fg, fh, iI, b8 int32
	var iJ, aA, fi, fj, iK, iL, iM, fk, y, iN, iO, b9, ca, fl, fm, fn int32
	var fo, W, aB, fp, fq, k, fr, fs, ft, fu, fv, iP, iQ, fw, fx, bi int32
	var fy, iR, fz, cb, fA, fB, aC, iS, iT, iU, iV, fC, fD, fE, iW, iX int32
	var iY, bj, fF, cc, fG, fH, cd, fI, aD, aE, fJ, fK, q, fL, fM, iZ int32
	var ce, O, aF, fN, i0, i1, fO, fP, fQ, fR, fS, t, n, fT, fU, fV int32
	var fW, i2, i3, fX, bk, fY, i4, i5, i6, i7, fZ, bl, f0, f1, f2, f3 int32
	var f4, i8, f5, f6, i9, ja, jb, bm, f7, f8, f9, ga, cf, u, P, bn int32
	var gb, gc, cg, gd, ge, gf, jc, gg, gh, jd, je, jf, ch, ci, B, C int32
	var D, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, Q, aG, aH int32
	var aI, aJ, aK, aL, gv, gw, X, Y, Z, aa, ab, ac, bo, bp, bq, br int32
	var bs, bt, gx, gy, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, gz, gA int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, gB, gC, bu, bv, bw, gD, ad, ae int32
	var af, gE, bx, by, ag, gF, gG, gH, gI, bz, bA, gJ, gK, R, bB, gL int32
	var gM, gN, a4 int32
	var jg int64
	_, _, _, _, _, _, _, _, _, _, _, _ = gU, gZ, hr, hu, hH, h5, im, ip, iV, iY, jb, jf
	cj = 0
	gO = m.G0
	b = gO - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cj
	gP = m.G1
	jg = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jg
	if l3 == cj {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto b
	}
	if bC == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 62481
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 106951
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+106331, b+160)
	a = m.M
b:
	gN = m.G1
	Fn780(m, gN+62454, 2379, gN+2244)
	a = m.M
	a4 = 0
i:
	m.G0 = b + 224
	return a4
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bB == 0 {
		a4 = R
		goto i
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gL {
		a4 = R
		goto i
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gM
	if gM != 0 {
		a4 = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a4 = R
	goto i
L:
	gJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gJ {
		R = bz
		goto j
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gK
	if gK != 0 {
		R = bz
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	R = bz
	goto j
r:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto M
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if ag == 0 {
		goto s
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gH {
		goto s
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gI
	if gI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	if by == 0 {
		R = bx
		goto j
	}
	bz = bx
	bA = by
	goto L
c:
	gE = m.G1
	Fn780(m, gE+62454, ae, gE+2244)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn780(m, gD+62454, bw, gD+2244)
	a = m.M
	bx = 0
	by = bu
	ag = bv
	goto r
t:
	gB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gB {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gC
	if gC != 0 {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bu = a0
	bv = a1
	bw = a2
	goto k
l:
	if aZ == 0 {
		bu = aW
		bv = aX
		bw = aY
		goto k
	}
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = aZ
	goto t
u:
	gz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gz {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gA
	if gA != 0 {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aW = aR
	aX = aT
	aY = aU
	aZ = aV
	goto l
m:
	if aN == 0 {
		aW = aM
		aX = aO
		aY = aP
		aZ = aQ
		goto l
	}
	aR = aM
	aS = aN
	aT = aO
	aU = aP
	aV = aQ
	goto u
N:
	gx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gx {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gy
	if gy != 0 {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = bo
	aN = bp
	aO = bq
	aP = bs
	aQ = bt
	goto m
f:
	if aa == 0 {
		aM = X
		aN = Y
		aO = Z
		aP = ab
		aQ = ac
		goto m
	}
	bo = X
	bp = Y
	bq = Z
	br = aa
	bs = ab
	bt = ac
	goto N
g:
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto O
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	X = aI
	Y = aG
	Z = aJ
	aa = aH
	ab = aK
	ac = aL
	goto f
P:
	gu = 0
	Q = gp
	aG = gq
	aH = gu
	aI = gr
	aJ = gs
	aK = gt
	aL = gu
	goto g
Q:
	Q = gi
	aG = 0
	aH = gj
	aI = gk
	aJ = gl
	aK = gm
	aL = gn
	goto g
R:
	aR = c
	aS = I
	aT = f
	aU = 2392
	aV = 0
	goto u
a:
	ad = B
	ae = C
	af = D
	goto c
v:
	B = c
	C = 2395
	D = f
	goto a
w:
	gp = j
	gq = ch
	gr = c
	gs = f
	gt = ci
	goto P
S:
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	jc = Fn1035(m)
	a = m.M
	if jc != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	gg = m.G1
	if K != 0 {
		goto bf
	}
	gh = 29040
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G34
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+55460, b+80)
	a = m.M
be:
	X = c
	Y = 0
	Z = f
	aa = K
	ab = 2395
	ac = 0
	goto f
x:
	ad = g
	ae = cg
	af = h
	goto c
U:
	cg = 2396
	goto x
d:
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto bh
	}
	ad = u
	ae = 2400
	af = P
	goto c
V:
	u = g
	P = h
	goto d
W:
	cg = 2397
	goto x
X:
	cf = 0
	Q = f7
	aG = cf
	aH = cf
	aI = f8
	aJ = f9
	aK = ga
	aL = cf
	goto g
e:
	hI = m.G26
	if c == hI {
		goto Y
	}
	hJ = m.G14
	if c == hJ {
		goto Y
	}
	hK = m.G5
	if c != hK {
		goto bi
	}
Y:
	hL = m.G26
	dJ = base.B2i32(c == hL)
bj:
	if dJ == 0 {
		goto Z
	}
	bT = 0
	I = Fn948(m, c, bT, bT)
	a = m.M
	if I == bT {
		goto aa
	}
	dK = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	bU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[15])))
	hN = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bU, hN)
	a = m.M
	if aq == 0 {
		goto bk
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		J = aq
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL + 1
	J = aq
ab:
	dO = 0
	dP = m.Env.PySequence_Contains(m, J, I)
	a = m.M
	if dO <= dP {
		goto bl
	}
	Q = J
	aG = I
	aH = 0
	aI = c
	aJ = f
	aK = 2392
	aL = dO
	goto g
ac:
	c = e
	f = 0
	goto e
ad:
	ad = e
	ae = 2389
	af = dH
	goto c
ae:
	if cH == 0 {
		goto ac
	}
	a8 = 0
	F = Fn948(m, e, a8, a8)
	a = m.M
	if F == a8 {
		dH = a8
		goto ad
	}
	cI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	bI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[2])))
	ha = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bI, ha)
	a = m.M
	if aj == 0 {
		goto bm
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		G = aj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
	G = aj
af:
	cM = 0
	cN = m.Env.PySequence_Contains(m, G, F)
	a = m.M
	if cM <= cN {
		goto bn
	}
	gp = F
	gq = G
	gr = e
	gs = cM
	gt = 2389
	goto P
y:
	cG = m.G1
	Fn780(m, cG+62454, 2388, cG+2244)
	a = m.M
	bz = 0
	bA = e
	goto L
z:
	g3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g4 = m.G32
	if g3 == g4 {
		goto bo
	}
	cx = b + 220
	ai = v
	S = 0
	cy = -2147483648
bp:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	d = Fn772(m, ai, cx, cy)
	a = m.M
	if S == cz {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	if d == 0 {
		goto y
	}
	g5 = m.G26
	if e == g5 {
		goto ah
	}
	g6 = m.G14
	if e == g6 {
		goto ah
	}
	g7 = m.G5
	if e != g7 {
		goto bq
	}
ah:
	g8 = m.G26
	cH = base.B2i32(e == g8)
	goto ae
br:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bs
	}
	g0 = m.G20
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cr, g1)
	a = m.M
	if g2 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cs = Fn783(m, bF)
	a = m.M
	if cs == 0 {
		goto y
	}
	v = cs
	goto z
bt:
	if E == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
B:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
bu:
	cn = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	bF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[14])))
	gW = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bF, gW)
	a = m.M
	if ah == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		v = ah
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = co + 1
	v = ah
	goto z
J:
	if l2 != 1 {
		goto bd
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cl {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a6
	e = a6
	goto B
K:
	bE = 0
	gQ = m.G1
	gR = Fn927(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+62481, bE)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if gR < bE {
		goto bt
	}
	if l2 != 0 {
		e = E
		goto B
	}
	if E != 0 {
		e = E
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 62481
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 106951
	gS = m.G16
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+106331, b+192)
	a = m.M
	goto b
bc:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ck {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ck + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bD
	goto K
bo:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ct {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ct + 1
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
by:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	cx = b + 216
	ai = bG
	S = bH
	cy = 1
	goto bp
bq:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cE <= cF {
		cH = cF
		goto ae
	}
	dH = cE
	goto ad
aj:
	f7 = F
	f8 = e
	f9 = 0
	ga = 2389
	goto X
bm:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bz
	}
	hb = m.G20
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cK, hc)
	a = m.M
	if hd == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cL = Fn783(m, bI)
	a = m.M
	if cL == 0 {
		goto aj
	}
	G = cL
	goto af
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto al
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	if cN != 1 {
		goto ac
	}
	cS = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[5])))
	hf = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, he, bJ, hf)
	a = m.M
	if ak == 0 {
		goto bA
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		w = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cT + 1
	w = ak
am:
	hj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hk = m.G32
	if hj == hk {
		goto bB
	}
	al = w
	c0 = b + 220
	T = 0
	c1 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	i = Fn772(m, al, c0, c1)
	a = m.M
	if T == 0 {
		goto C
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	if i == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hl = m.G13
	if c6 == hl {
		goto bD
	}
	hm = m.G11
	if c6 != hm {
		goto bE
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c7 != 2 {
		am = c7
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c9 {
		da = c8
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c9 + 1
	hn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = hn
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bM)))
	if db <= 1073741823 {
		bP = bM
		di = db
		dj = a9
		goto ap
	}
	an = bM
	ao = a9
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		s = an
		l = ao
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	if dl == 0 {
		dr = an
		ds = i
		dt = ao
		goto ar
	}
	s = an
	l = ao
n:
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hz = m.G11
	if hy != hz {
		goto bG
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw <= bb {
		goto at
	}
	if bb <= dw>>1 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dx + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb + 1
	hA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+bb<<2))) = l
	c = s
	f = l
	goto e
D:
	ad = e
	ae = 2390
	af = 0
	goto c
bA:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bI
	}
	hg = m.G20
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, cU, hh)
	a = m.M
	if hi == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cV = Fn783(m, bJ)
	a = m.M
	if cV == 0 {
		goto D
	}
	w = cV
	goto am
bB:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cW + 1
bJ:
	cX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cX {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cX + 1
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	al = bK
	c0 = b + 216
	T = bL
	c1 = 2
	goto bC
E:
	aR = e
	aS = i
	aT = bR
	aU = bS
	aV = 0
	goto u
av:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	hE = Fn1035(m)
	a = m.M
	if hE != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dE = m.G1
	if H != 0 {
		goto bM
	}
	dF = 29040
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G34
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+55460, b+144)
	a = m.M
bL:
	dG = 0
	X = e
	Y = dG
	Z = 0
	aa = H
	ab = 2390
	ac = dG
	goto f
ar:
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	s = dr
	l = dt
	goto n
bO:
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dm {
		goto ax
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dn
	if dn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	hv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	H = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if H != 0 {
		goto bP
	}
	dB = 0
	goto av
ay:
	bR = 0
	bS = 2390
	goto E
bE:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto bO
	}
	goto ay
ap:
	*(*int32)(unsafe.Add(a, uint32(bP))) = di + 1
	an = bP
	ao = dj
	goto aq
bQ:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dg + 1
bR:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= dh {
		an = bO
		ao = ba
		goto aq
	}
	bP = bO
	di = dh
	dj = ba
	goto ap
ao:
	if am < 3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	ho = m.G1
	hp = m.G34
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+106415, b+112)
	a = m.M
	goto ay
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dc == 2 {
		goto bQ
	}
	am = dc
	goto ao
bS:
	bN = 0
	dd = 2390
	if am < bN {
		bR = bN
		bS = dd
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	de = m.G1
	if am == 1 {
		goto bT
	}
	df = 29040
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G34
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+55460, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 106951
	goto bU
bP:
	ap = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ap == 0 {
		dB = 1
		goto av
	}
	do = 0
	hw = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hx = Fn1038(m, hw, 2)
	a = m.M
	if !(do <= hx) {
		gi = ap
		gj = H
		gk = e
		gl = do
		gm = 2390
		gn = o
		goto Q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		s = ap
		l = H
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		s = ap
		l = H
		goto n
	}
	dr = ap
	ds = o
	dt = H
	goto ar
az:
	B = s
	C = 2391
	D = l
	goto a
bG:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	dy = 0
	bc = m.Env.PyObject_VectorcallMethod(m, hD, b+216, int32(-2147483646), dy)
	a = m.M
	if bc == dy {
		goto az
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dz {
		c = s
		f = l
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dA
	if dA != 0 {
		c = s
		f = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	c = s
	f = l
	goto e
at:
	hB = m.Env.PyList_Append(m, d, l)
	a = m.M
	if 0 <= hB {
		c = s
		f = l
		goto e
	}
	goto az
bM:
	dF = 106951
	goto bN
h:
	if f == 0 {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eW {
		goto F
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eX
	if eX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	it = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iu = m.G11
	if it != iu {
		goto bV
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e0 <= bg {
		goto aB
	}
	if bg <= e0>>1 {
		goto aB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e1 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg + 1
	iv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+bg<<2))) = h
o:
	iz = m.G26
	if g == iz {
		goto aC
	}
	iA = m.G14
	if g == iA {
		goto aC
	}
	iB = m.G5
	if g != iB {
		goto bX
	}
aC:
	iC = m.G26
	e6 = base.B2i32(g == iC)
bY:
	if e6 == 0 {
		goto V
	}
	b6 = 0
	L = Fn948(m, g, b6, b6)
	a = m.M
	if L == b6 {
		goto W
	}
	e7 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[2])))
	iE = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b7, iE)
	a = m.M
	if az == 0 {
		goto bZ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e8 {
		N = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = e8 + 1
	N = az
aD:
	fb = 0
	fc = m.Env.PySequence_Contains(m, N, L)
	a = m.M
	if fb <= fc {
		goto b0
	}
	gi = L
	gj = fb
	gk = g
	gl = h
	gm = 2397
	gn = N
	goto Q
aE:
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	g = eU
	h = eV
	goto h
b1:
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eR {
		g = ay
		h = K
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eS
	if eS != 0 {
		g = ay
		h = K
		goto h
	}
	eT = p
	eU = ay
	eV = K
	goto aE
aF:
	bo = c
	bp = eN
	bq = f
	br = eO
	bs = eP
	bt = eQ
	goto N
Z:
	eh = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[17])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, h8, bY, h9)
	a = m.M
	if at == 0 {
		goto b2
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		x = at
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ei + 1
	x = at
aG:
	id = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ie = m.G32
	if id == ie {
		goto b3
	}
	au = x
	V = 0
	ep = b + 220
	eq = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	j = Fn772(m, au, ep, eq)
	a = m.M
	if V == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	if j == 0 {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ig = m.G13
	if ev == ig {
		goto b5
	}
	ih = m.G11
	if ev != ih {
		goto b6
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != 2 {
		av = ew
		goto aI
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		ez = ex
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ey + 1
	ii = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ez = ii
b7:
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if eA <= 1073741823 {
		eH = eA
		b4 = b1
		eI = be
		goto aJ
	}
	aw = b1
	ax = be
aK:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eJ {
		g = aw
		h = ax
		goto h
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eK
	if eK == 0 {
		eT = j
		eU = aw
		eV = ax
		goto aE
	}
	g = aw
	h = ax
	goto h
bk:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto b8
	}
	hO = m.G20
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dM, hP)
	a = m.M
	if hQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dN = Fn783(m, bU)
	a = m.M
	if dN == 0 {
		goto R
	}
	J = dN
	goto ab
aa:
	B = c
	C = 2392
	D = f
	goto a
bi:
	dI = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dI < 0 {
		goto aa
	}
	dJ = dI
	goto bj
bl:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto aL
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto aM
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aM:
	if dP != 1 {
		goto Z
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[6])))
	z = Fn769(m, hS)
	a = m.M
	if z == 0 {
		B = c
		C = 2393
		D = f
		goto a
	}
	hT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[7])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dV == 0 {
		goto b9
	}
	hV = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, z, dU)
	a = m.M
	r = hV
ca:
	if r != 0 {
		goto cb
	}
	dW = 0
	eN = dW
	eO = z
	eP = 2393
	eQ = dW
	goto aF
b9:
	hW = m.Env.PyObject_GetAttr(m, z, dU)
	a = m.M
	r = hW
	goto ca
cb:
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto aN
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	hX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[18])))
	dZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	A = m.Env.PyObject_VectorcallMethod(m, hZ, b+216, int32(-2147483646), int32(0))
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	if A == 0 {
		a0 = c
		a1 = f
		a2 = 2394
		a3 = r
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h0 = m.G33
	if d2 == h0 {
		goto cd
	}
	h1 = m.G5
	if A != h1 {
		d3 = m.G1
		h2 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G16
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+28805, b+96)
		a = m.M
		X = c
		Y = 0
		Z = f
		aa = A
		ab = 2394
		ac = r
		goto f
	}
cd:
	h6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h7 = m.G32
	if h6 == h7 {
		goto ce
	}
	d8 = b + 220
	bX = 0
	d9 = -2147483647
	ar = r
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	as = Fn772(m, ar, d8, d9)
	a = m.M
	Fn746(m, bX)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto aP
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		goto aQ
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	bd = 2393
	if as == 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	ee = 0
	Fn815(m, as, ee, ee)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		B = c
		C = bd
		D = f
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eg
	if eg != 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	B = c
	C = bd
	D = f
	goto a
ce:
	bV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d4 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d4 + 1
cg:
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d5 + 1
ch:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto aR
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	d8 = b + 216
	bX = bW
	d9 = 2
	ar = bV
	goto cf
b2:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto ci
	}
	ia = m.G20
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ej, ib)
	a = m.M
	if ic == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ek = Fn783(m, bY)
	a = m.M
	if ek == 0 {
		goto v
	}
	x = ek
	goto aG
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < el {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = el + 1
cj:
	em = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < em {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = em + 1
ck:
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto aS
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	au = bZ
	V = b0
	ep = b + 216
	eq = 2
	goto b4
cl:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aT
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aT:
	iq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(iq)+112))
	K = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if K != 0 {
		goto cm
	}
	gd = 0
	goto S
aU:
	ch = 0
	ci = 2395
	goto w
b6:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p != 0 {
		goto cl
	}
	goto aU
aJ:
	*(*int32)(unsafe.Add(a, uint32(b4))) = eH + 1
	aw = b4
	ax = eI
	goto aK
cn:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eF + 1
co:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= eG {
		aw = b3
		ax = bf
		goto aK
	}
	eH = eG
	b4 = b3
	eI = bf
	goto aJ
aI:
	if av < 3 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ij = m.G1
	ik = m.G34
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, ij+106415, b+48)
	a = m.M
	goto aU
b5:
	eB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eB == 2 {
		goto cn
	}
	av = eB
	goto aI
cp:
	b2 = 0
	eC = 2395
	if av < b2 {
		ch = b2
		ci = eC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	eD = m.G1
	if av == 1 {
		goto cq
	}
	eE = 29040
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G34
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+55460, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 106951
	goto cr
cm:
	ay = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ay == 0 {
		gd = 1
		goto S
	}
	ir = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	is = Fn1038(m, ir, 2)
	a = m.M
	if 0 <= is {
		goto b1
	}
	eN = p
	eO = K
	eP = 2395
	eQ = ay
	goto aF
bV:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	e2 = 0
	bh = m.Env.PyObject_VectorcallMethod(m, iy, b+216, int32(-2147483646), e2)
	a = m.M
	if bh == e2 {
		goto U
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto o
aB:
	iw = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= iw {
		goto o
	}
	goto U
bX:
	e5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if e5 < 0 {
		goto W
	}
	e6 = e5
	goto bY
aV:
	f7 = L
	f8 = g
	f9 = h
	ga = 2397
	goto X
bZ:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cs
	}
	iF = m.G20
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, e9, iG)
	a = m.M
	if iH == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fa = Fn783(m, b7)
	a = m.M
	if fa == 0 {
		goto aV
	}
	N = fa
	goto aD
b0:
	fd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fd {
		goto aW
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fe
	if fe != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	ff = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ff {
		goto aX
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fg
	if fg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	if fc != 1 {
		goto V
	}
	fh = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[1])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[5])))
	iJ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iI, b8, iJ)
	a = m.M
	if aA == 0 {
		goto ct
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		y = aA
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi + 1
	y = aA
aY:
	iN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iO = m.G32
	if iN == iO {
		goto cu
	}
	W = 0
	aB = y
	fp = b + 220
	fq = -2147483647
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = W
	k = Fn772(m, aB, fp, fq)
	a = m.M
	if W == 0 {
		goto H
	}
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fr {
		goto H
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fs
	if fs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ft {
		goto aZ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fu
	if fu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	if k == 0 {
		goto I
	}
	fv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iP = m.G13
	if fv == iP {
		goto cw
	}
	iQ = m.G11
	if fv != iQ {
		goto cx
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw != 2 {
		aC = fw
		goto a0
	}
	fx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fy {
		fz = fx
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fy + 1
	iR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fz = iR
cy:
	cb = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if fA <= 1073741823 {
		fH = fA
		cd = cb
		fI = bi
		goto a1
	}
	aD = cb
	aE = bi
a2:
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		t = aD
		n = aE
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fK
	if fK == 0 {
		fQ = aD
		fR = aE
		fS = k
		goto a3
	}
	t = aD
	n = aE
p:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto a4
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fU
	if fU != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a5:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i3 = m.G11
	if i2 != i3 {
		goto cz
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fX <= bk {
		goto a6
	}
	if bk <= fX>>1 {
		goto a6
	}
	fY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fY + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+bk<<2))) = n
	u = t
	P = n
	goto d
I:
	cg = 2398
	goto x
ct:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cB
	}
	iK = m.G20
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, fj, iL)
	a = m.M
	if iM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fk = Fn783(m, b8)
	a = m.M
	if fk == 0 {
		goto I
	}
	y = fk
	goto aY
cu:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fl {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fl + 1
cC:
	fm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fm {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fm + 1
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		goto a7
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	if fo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	W = ca
	aB = b9
	fp = b + 216
	fq = 2
	goto cv
q:
	a0 = g
	a1 = h
	a2 = bm
	a3 = k
	goto t
a8:
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		goto a9
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a9:
	i8 = Fn1035(m)
	a = m.M
	if i8 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f5 = m.G1
	if O != 0 {
		goto cF
	}
	f6 = 29040
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G34
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+55460, b+32)
	a = m.M
cE:
	X = g
	Y = 0
	Z = h
	aa = O
	ab = 2398
	ac = 0
	goto f
a3:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	t = fQ
	n = fR
	goto p
cx:
	q = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if q != 0 {
		goto cH
	}
	bm = 2398
	goto q
a1:
	*(*int32)(unsafe.Add(a, uint32(cd))) = fH + 1
	aD = cd
	aE = fI
	goto a2
cI:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fF {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fF + 1
cJ:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= fG {
		aD = cc
		aE = bj
		goto a2
	}
	fH = fG
	cd = cc
	fI = bj
	goto a1
a0:
	if aC < 3 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iS = m.G1
	iT = m.G34
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+106415, b)
	a = m.M
	bm = 2398
	goto q
cw:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fB == 2 {
		goto cI
	}
	aC = fB
	goto a0
cK:
	fC = 2398
	if aC < 0 {
		bm = fC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	fD = m.G1
	if aC == 1 {
		goto cL
	}
	fE = 29040
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G34
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+55460, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 106951
	goto cM
cH:
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fL {
		goto ba
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fM
	if fM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	iZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(iZ)+112))
	O = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if O == 0 {
		f2 = 0
		goto a8
	}
	aF = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aF == 0 {
		f2 = 1
		goto a8
	}
	fN = 0
	i0 = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	i1 = Fn1038(m, i0, 2)
	a = m.M
	if !(fN <= i1) {
		Q = aF
		aG = q
		aH = O
		aI = g
		aJ = h
		aK = 2398
		aL = fN
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		t = aF
		n = O
		goto p
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		t = aF
		n = O
		goto p
	}
	fQ = aF
	fR = O
	fS = q
	goto a3
bb:
	ad = t
	ae = 2399
	af = n
	goto c
cz:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	fZ = 0
	bl = m.Env.PyObject_VectorcallMethod(m, i7, b+216, int32(-2147483646), fZ)
	a = m.M
	if bl == fZ {
		goto bb
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f0 {
		u = t
		P = n
		goto d
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f1
	if f1 != 0 {
		u = t
		P = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	u = t
	P = n
	goto d
a6:
	i5 = m.Env.PyList_Append(m, d, n)
	a = m.M
	if 0 <= i5 {
		u = t
		P = n
		goto d
	}
	goto bb
cF:
	f6 = 106951
	goto cG
bh:
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = d
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gc {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gc + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = u
	bx = bn
	by = u
	ag = P
	goto r
bf:
	gh = 106951
	goto bg
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, gO, b, gP, bC, bD, ck, bE, gQ, gR, E, a5, gS, gT, gU, a6 int32
	var cl, e, cm, cn, gV, bF, gW, ah, co, a7, gX, gY, gZ, cp, cq, cr int32
	var g0, g1, g2, cs, v, g3, g4, bG, bH, ct, cu, cv, cw, cx, ai, S int32
	var cy, cz, d, cA, cB, cC, cD, g5, g6, g7, g8, cE, cF, cG, cH, a8 int32
	var F, cI, g9, bI, ha, aj, cJ, cK, hb, hc, hd, cL, G, cM, cN, cO int32
	var cP, cQ, cR, cS, he, bJ, hf, ak, cT, cU, hg, hh, hi, cV, w, hj int32
	var hk, bK, bL, cW, cX, cY, cZ, al, c0, T, c1, i, c2, c3, c4, c5 int32
	var c6, hl, hm, c7, c8, a9, c9, hn, da, bM, db, dc, am, ho, hp, hq int32
	var hr, bN, dd, de, df, hs, ht, hu, ba, dg, bO, dh, bP, di, dj, an int32
	var ao, dk, dl, o, dm, dn, hv, bQ, H, ap, do, hw, hx, dp, dq, dr int32
	var ds, dt, s, l, du, dv, hy, hz, dw, bb, dx, hA, hB, hC, hD, dy int32
	var bc, dz, dA, dB, dC, dD, hE, dE, dF, hF, hG, hH, dG, bR, bS, dH int32
	var c, f, hI, hJ, hK, hL, dI, dJ, bT, I, dK, hM, bU, hN, aq, dL int32
	var dM, hO, hP, hQ, dN, J, dO, dP, dQ, dR, dS, dT, hR, hS, z, hT int32
	var dU, hU, dV, hV, hW, r, dW, dX, dY, hX, U, dZ, hY, hZ, A, d0 int32
	var d1, d2, h0, h1, d3, h2, h3, h4, h5, h6, h7, bV, bW, d4, d5, d6 int32
	var d7, d8, bX, d9, ar, as, ea, eb, ec, ed, bd, ee, ef, eg, eh, h8 int32
	var bY, h9, at, ei, ej, ia, ib, ic, ek, x, id, ie, bZ, b0, el, em int32
	var en, eo, au, V, ep, eq, j, er, es, et, eu, ev, ig, ih, ew, ex int32
	var be, ey, ii, ez, b1, eA, eB, av, ij, ik, il, im, b2, eC, eD, eE int32
	var in, io, ip, bf, eF, b3, eG, eH, b4, eI, aw, ax, eJ, eK, p, eL int32
	var eM, iq, b5, K, ay, ir, is, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var g, h, eW, eX, eY, eZ, it, iu, e0, bg, e1, iv, iw, ix, iy, e2 int32
	var bh, e3, e4, iz, iA, iB, iC, e5, e6, b6, L, e7, iD, b7, iE, az int32
	var e8, e9, iF, iG, iH, fa, N, fb, fc, fd, fe, ff, fg, fh, iI, b8 int32
	var iJ, aA, fi, fj, iK, iL, iM, fk, y, iN, iO, b9, ca, fl, fm, fn int32
	var fo, W, aB, fp, fq, k, fr, fs, ft, fu, fv, iP, iQ, fw, fx, bi int32
	var fy, iR, fz, cb, fA, fB, aC, iS, iT, iU, iV, fC, fD, fE, iW, iX int32
	var iY, bj, fF, cc, fG, fH, cd, fI, aD, aE, fJ, fK, q, fL, fM, iZ int32
	var ce, O, aF, fN, i0, i1, fO, fP, fQ, fR, fS, t, n, fT, fU, fV int32
	var fW, i2, i3, fX, bk, fY, i4, i5, i6, i7, fZ, bl, f0, f1, f2, f3 int32
	var f4, i8, f5, f6, i9, ja, jb, bm, f7, f8, f9, ga, cf, u, P, bn int32
	var gb, gc, cg, gd, ge, gf, jc, gg, gh, jd, je, jf, ch, ci, B, C int32
	var D, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, Q, aG, aH int32
	var aI, aJ, aK, aL, gv, gw, X, Y, Z, aa, ab, ac, bo, bp, bq, br int32
	var bs, bt, gx, gy, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, gz, gA int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, gB, gC, bu, bv, bw, gD, ad, ae int32
	var af, gE, bx, by, ag, gF, gG, gH, gI, bz, bA, gJ, gK, R, bB, gL int32
	var gM, gN, a4 int32
	var jg int64
	_, _, _, _, _, _, _, _, _, _, _, _ = gU, gZ, hr, hu, hH, h5, im, ip, iV, iY, jb, jf
	cj = 0
	gO = m.G0
	b = gO - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cj
	gP = m.G1
	jg = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jg
	if l3 == cj {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto b
	}
	if bC == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 62522
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 106951
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+106331, b+160)
	a = m.M
b:
	gN = m.G1
	Fn780(m, gN+62495, 2420, gN+2244)
	a = m.M
	a4 = 0
i:
	m.G0 = b + 224
	return a4
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bB == 0 {
		a4 = R
		goto i
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gL {
		a4 = R
		goto i
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gM
	if gM != 0 {
		a4 = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a4 = R
	goto i
L:
	gJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gJ {
		R = bz
		goto j
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gK
	if gK != 0 {
		R = bz
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	R = bz
	goto j
r:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto M
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if ag == 0 {
		goto s
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gH {
		goto s
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gI
	if gI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	if by == 0 {
		R = bx
		goto j
	}
	bz = bx
	bA = by
	goto L
c:
	gE = m.G1
	Fn780(m, gE+62495, ae, gE+2244)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn780(m, gD+62495, bw, gD+2244)
	a = m.M
	bx = 0
	by = bu
	ag = bv
	goto r
t:
	gB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gB {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gC
	if gC != 0 {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bu = a0
	bv = a1
	bw = a2
	goto k
l:
	if aZ == 0 {
		bu = aW
		bv = aX
		bw = aY
		goto k
	}
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = aZ
	goto t
u:
	gz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gz {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gA
	if gA != 0 {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aW = aR
	aX = aT
	aY = aU
	aZ = aV
	goto l
m:
	if aN == 0 {
		aW = aM
		aX = aO
		aY = aP
		aZ = aQ
		goto l
	}
	aR = aM
	aS = aN
	aT = aO
	aU = aP
	aV = aQ
	goto u
N:
	gx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gx {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gy
	if gy != 0 {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = bo
	aN = bp
	aO = bq
	aP = bs
	aQ = bt
	goto m
f:
	if aa == 0 {
		aM = X
		aN = Y
		aO = Z
		aP = ab
		aQ = ac
		goto m
	}
	bo = X
	bp = Y
	bq = Z
	br = aa
	bs = ab
	bt = ac
	goto N
g:
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto O
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	X = aI
	Y = aG
	Z = aJ
	aa = aH
	ab = aK
	ac = aL
	goto f
P:
	gu = 0
	Q = gp
	aG = gq
	aH = gu
	aI = gr
	aJ = gs
	aK = gt
	aL = gu
	goto g
Q:
	Q = gi
	aG = 0
	aH = gj
	aI = gk
	aJ = gl
	aK = gm
	aL = gn
	goto g
R:
	aR = c
	aS = I
	aT = f
	aU = 2432
	aV = 0
	goto u
a:
	ad = B
	ae = C
	af = D
	goto c
v:
	B = c
	C = 2435
	D = f
	goto a
w:
	gp = j
	gq = ch
	gr = c
	gs = f
	gt = ci
	goto P
S:
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	jc = Fn1035(m)
	a = m.M
	if jc != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	gg = m.G1
	if K != 0 {
		goto bf
	}
	gh = 29040
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G34
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+55460, b+80)
	a = m.M
be:
	X = c
	Y = 0
	Z = f
	aa = K
	ab = 2435
	ac = 0
	goto f
x:
	ad = g
	ae = cg
	af = h
	goto c
U:
	cg = 2436
	goto x
d:
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto bh
	}
	ad = u
	ae = 2440
	af = P
	goto c
V:
	u = g
	P = h
	goto d
W:
	cg = 2437
	goto x
X:
	cf = 0
	Q = f7
	aG = cf
	aH = cf
	aI = f8
	aJ = f9
	aK = ga
	aL = cf
	goto g
e:
	hI = m.G26
	if c == hI {
		goto Y
	}
	hJ = m.G14
	if c == hJ {
		goto Y
	}
	hK = m.G5
	if c != hK {
		goto bi
	}
Y:
	hL = m.G26
	dJ = base.B2i32(c == hL)
bj:
	if dJ == 0 {
		goto Z
	}
	bT = 0
	I = Fn948(m, c, bT, bT)
	a = m.M
	if I == bT {
		goto aa
	}
	dK = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	bU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[19])))
	hN = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bU, hN)
	a = m.M
	if aq == 0 {
		goto bk
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		J = aq
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL + 1
	J = aq
ab:
	dO = 0
	dP = m.Env.PySequence_Contains(m, J, I)
	a = m.M
	if dO <= dP {
		goto bl
	}
	Q = J
	aG = I
	aH = 0
	aI = c
	aJ = f
	aK = 2432
	aL = dO
	goto g
ac:
	c = e
	f = 0
	goto e
ad:
	ad = e
	ae = 2429
	af = dH
	goto c
ae:
	if cH == 0 {
		goto ac
	}
	a8 = 0
	F = Fn948(m, e, a8, a8)
	a = m.M
	if F == a8 {
		dH = a8
		goto ad
	}
	cI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	bI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[2])))
	ha = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bI, ha)
	a = m.M
	if aj == 0 {
		goto bm
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		G = aj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
	G = aj
af:
	cM = 0
	cN = m.Env.PySequence_Contains(m, G, F)
	a = m.M
	if cM <= cN {
		goto bn
	}
	gp = F
	gq = G
	gr = e
	gs = cM
	gt = 2429
	goto P
y:
	cG = m.G1
	Fn780(m, cG+62495, 2428, cG+2244)
	a = m.M
	bz = 0
	bA = e
	goto L
z:
	g3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g4 = m.G32
	if g3 == g4 {
		goto bo
	}
	cx = b + 220
	ai = v
	S = 0
	cy = -2147483648
bp:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	d = Fn772(m, ai, cx, cy)
	a = m.M
	if S == cz {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	if d == 0 {
		goto y
	}
	g5 = m.G26
	if e == g5 {
		goto ah
	}
	g6 = m.G14
	if e == g6 {
		goto ah
	}
	g7 = m.G5
	if e != g7 {
		goto bq
	}
ah:
	g8 = m.G26
	cH = base.B2i32(e == g8)
	goto ae
br:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bs
	}
	g0 = m.G20
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cr, g1)
	a = m.M
	if g2 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cs = Fn783(m, bF)
	a = m.M
	if cs == 0 {
		goto y
	}
	v = cs
	goto z
bt:
	if E == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
B:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
bu:
	cn = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	bF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[14])))
	gW = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bF, gW)
	a = m.M
	if ah == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		v = ah
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = co + 1
	v = ah
	goto z
J:
	if l2 != 1 {
		goto bd
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cl {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a6
	e = a6
	goto B
K:
	bE = 0
	gQ = m.G1
	gR = Fn927(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+62522, bE)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if gR < bE {
		goto bt
	}
	if l2 != 0 {
		e = E
		goto B
	}
	if E != 0 {
		e = E
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 62522
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 106951
	gS = m.G16
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+106331, b+192)
	a = m.M
	goto b
bc:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ck {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ck + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bD
	goto K
bo:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ct {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ct + 1
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
by:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	cx = b + 216
	ai = bG
	S = bH
	cy = 1
	goto bp
bq:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cE <= cF {
		cH = cF
		goto ae
	}
	dH = cE
	goto ad
aj:
	f7 = F
	f8 = e
	f9 = 0
	ga = 2429
	goto X
bm:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bz
	}
	hb = m.G20
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cK, hc)
	a = m.M
	if hd == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cL = Fn783(m, bI)
	a = m.M
	if cL == 0 {
		goto aj
	}
	G = cL
	goto af
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto al
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	if cN != 1 {
		goto ac
	}
	cS = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[5])))
	hf = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, he, bJ, hf)
	a = m.M
	if ak == 0 {
		goto bA
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		w = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cT + 1
	w = ak
am:
	hj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hk = m.G32
	if hj == hk {
		goto bB
	}
	al = w
	c0 = b + 220
	T = 0
	c1 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	i = Fn772(m, al, c0, c1)
	a = m.M
	if T == 0 {
		goto C
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	if i == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hl = m.G13
	if c6 == hl {
		goto bD
	}
	hm = m.G11
	if c6 != hm {
		goto bE
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c7 != 2 {
		am = c7
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c9 {
		da = c8
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c9 + 1
	hn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = hn
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bM)))
	if db <= 1073741823 {
		bP = bM
		di = db
		dj = a9
		goto ap
	}
	an = bM
	ao = a9
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		s = an
		l = ao
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	if dl == 0 {
		dr = an
		ds = i
		dt = ao
		goto ar
	}
	s = an
	l = ao
n:
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hz = m.G11
	if hy != hz {
		goto bG
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw <= bb {
		goto at
	}
	if bb <= dw>>1 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dx + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb + 1
	hA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+bb<<2))) = l
	c = s
	f = l
	goto e
D:
	ad = e
	ae = 2430
	af = 0
	goto c
bA:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bI
	}
	hg = m.G20
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, cU, hh)
	a = m.M
	if hi == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cV = Fn783(m, bJ)
	a = m.M
	if cV == 0 {
		goto D
	}
	w = cV
	goto am
bB:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cW + 1
bJ:
	cX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cX {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cX + 1
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	al = bK
	c0 = b + 216
	T = bL
	c1 = 2
	goto bC
E:
	aR = e
	aS = i
	aT = bR
	aU = bS
	aV = 0
	goto u
av:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	hE = Fn1035(m)
	a = m.M
	if hE != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dE = m.G1
	if H != 0 {
		goto bM
	}
	dF = 29040
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G34
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+55460, b+144)
	a = m.M
bL:
	dG = 0
	X = e
	Y = dG
	Z = 0
	aa = H
	ab = 2430
	ac = dG
	goto f
ar:
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	s = dr
	l = dt
	goto n
bO:
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dm {
		goto ax
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dn
	if dn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	hv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	H = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if H != 0 {
		goto bP
	}
	dB = 0
	goto av
ay:
	bR = 0
	bS = 2430
	goto E
bE:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto bO
	}
	goto ay
ap:
	*(*int32)(unsafe.Add(a, uint32(bP))) = di + 1
	an = bP
	ao = dj
	goto aq
bQ:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dg + 1
bR:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= dh {
		an = bO
		ao = ba
		goto aq
	}
	bP = bO
	di = dh
	dj = ba
	goto ap
ao:
	if am < 3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	ho = m.G1
	hp = m.G34
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+106415, b+112)
	a = m.M
	goto ay
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dc == 2 {
		goto bQ
	}
	am = dc
	goto ao
bS:
	bN = 0
	dd = 2430
	if am < bN {
		bR = bN
		bS = dd
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	de = m.G1
	if am == 1 {
		goto bT
	}
	df = 29040
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G34
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+55460, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 106951
	goto bU
bP:
	ap = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ap == 0 {
		dB = 1
		goto av
	}
	do = 0
	hw = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hx = Fn1038(m, hw, 2)
	a = m.M
	if !(do <= hx) {
		gi = ap
		gj = H
		gk = e
		gl = do
		gm = 2430
		gn = o
		goto Q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		s = ap
		l = H
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		s = ap
		l = H
		goto n
	}
	dr = ap
	ds = o
	dt = H
	goto ar
az:
	B = s
	C = 2431
	D = l
	goto a
bG:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	dy = 0
	bc = m.Env.PyObject_VectorcallMethod(m, hD, b+216, int32(-2147483646), dy)
	a = m.M
	if bc == dy {
		goto az
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dz {
		c = s
		f = l
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dA
	if dA != 0 {
		c = s
		f = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	c = s
	f = l
	goto e
at:
	hB = m.Env.PyList_Append(m, d, l)
	a = m.M
	if 0 <= hB {
		c = s
		f = l
		goto e
	}
	goto az
bM:
	dF = 106951
	goto bN
h:
	if f == 0 {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eW {
		goto F
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eX
	if eX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	it = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iu = m.G11
	if it != iu {
		goto bV
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e0 <= bg {
		goto aB
	}
	if bg <= e0>>1 {
		goto aB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e1 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg + 1
	iv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+bg<<2))) = h
o:
	iz = m.G26
	if g == iz {
		goto aC
	}
	iA = m.G14
	if g == iA {
		goto aC
	}
	iB = m.G5
	if g != iB {
		goto bX
	}
aC:
	iC = m.G26
	e6 = base.B2i32(g == iC)
bY:
	if e6 == 0 {
		goto V
	}
	b6 = 0
	L = Fn948(m, g, b6, b6)
	a = m.M
	if L == b6 {
		goto W
	}
	e7 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[2])))
	iE = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b7, iE)
	a = m.M
	if az == 0 {
		goto bZ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e8 {
		N = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = e8 + 1
	N = az
aD:
	fb = 0
	fc = m.Env.PySequence_Contains(m, N, L)
	a = m.M
	if fb <= fc {
		goto b0
	}
	gi = L
	gj = fb
	gk = g
	gl = h
	gm = 2437
	gn = N
	goto Q
aE:
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	g = eU
	h = eV
	goto h
b1:
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eR {
		g = ay
		h = K
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eS
	if eS != 0 {
		g = ay
		h = K
		goto h
	}
	eT = p
	eU = ay
	eV = K
	goto aE
aF:
	bo = c
	bp = eN
	bq = f
	br = eO
	bs = eP
	bt = eQ
	goto N
Z:
	eh = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[20])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, h8, bY, h9)
	a = m.M
	if at == 0 {
		goto b2
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		x = at
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ei + 1
	x = at
aG:
	id = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ie = m.G32
	if id == ie {
		goto b3
	}
	au = x
	V = 0
	ep = b + 220
	eq = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	j = Fn772(m, au, ep, eq)
	a = m.M
	if V == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	if j == 0 {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ig = m.G13
	if ev == ig {
		goto b5
	}
	ih = m.G11
	if ev != ih {
		goto b6
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != 2 {
		av = ew
		goto aI
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		ez = ex
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ey + 1
	ii = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ez = ii
b7:
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if eA <= 1073741823 {
		eH = eA
		b4 = b1
		eI = be
		goto aJ
	}
	aw = b1
	ax = be
aK:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eJ {
		g = aw
		h = ax
		goto h
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eK
	if eK == 0 {
		eT = j
		eU = aw
		eV = ax
		goto aE
	}
	g = aw
	h = ax
	goto h
bk:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto b8
	}
	hO = m.G20
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dM, hP)
	a = m.M
	if hQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dN = Fn783(m, bU)
	a = m.M
	if dN == 0 {
		goto R
	}
	J = dN
	goto ab
aa:
	B = c
	C = 2432
	D = f
	goto a
bi:
	dI = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dI < 0 {
		goto aa
	}
	dJ = dI
	goto bj
bl:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto aL
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto aM
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aM:
	if dP != 1 {
		goto Z
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[6])))
	z = Fn769(m, hS)
	a = m.M
	if z == 0 {
		B = c
		C = 2433
		D = f
		goto a
	}
	hT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[7])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dV == 0 {
		goto b9
	}
	hV = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, z, dU)
	a = m.M
	r = hV
ca:
	if r != 0 {
		goto cb
	}
	dW = 0
	eN = dW
	eO = z
	eP = 2433
	eQ = dW
	goto aF
b9:
	hW = m.Env.PyObject_GetAttr(m, z, dU)
	a = m.M
	r = hW
	goto ca
cb:
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto aN
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	hX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[18])))
	dZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	A = m.Env.PyObject_VectorcallMethod(m, hZ, b+216, int32(-2147483646), int32(0))
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	if A == 0 {
		a0 = c
		a1 = f
		a2 = 2434
		a3 = r
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h0 = m.G33
	if d2 == h0 {
		goto cd
	}
	h1 = m.G5
	if A != h1 {
		d3 = m.G1
		h2 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G16
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+28805, b+96)
		a = m.M
		X = c
		Y = 0
		Z = f
		aa = A
		ab = 2434
		ac = r
		goto f
	}
cd:
	h6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h7 = m.G32
	if h6 == h7 {
		goto ce
	}
	d8 = b + 220
	bX = 0
	d9 = -2147483647
	ar = r
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	as = Fn772(m, ar, d8, d9)
	a = m.M
	Fn746(m, bX)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto aP
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		goto aQ
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	bd = 2433
	if as == 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	ee = 0
	Fn815(m, as, ee, ee)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		B = c
		C = bd
		D = f
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eg
	if eg != 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	B = c
	C = bd
	D = f
	goto a
ce:
	bV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d4 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d4 + 1
cg:
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d5 + 1
ch:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto aR
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	d8 = b + 216
	bX = bW
	d9 = 2
	ar = bV
	goto cf
b2:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto ci
	}
	ia = m.G20
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ej, ib)
	a = m.M
	if ic == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ek = Fn783(m, bY)
	a = m.M
	if ek == 0 {
		goto v
	}
	x = ek
	goto aG
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < el {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = el + 1
cj:
	em = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < em {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = em + 1
ck:
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto aS
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	au = bZ
	V = b0
	ep = b + 216
	eq = 2
	goto b4
cl:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aT
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aT:
	iq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(iq)+112))
	K = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if K != 0 {
		goto cm
	}
	gd = 0
	goto S
aU:
	ch = 0
	ci = 2435
	goto w
b6:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p != 0 {
		goto cl
	}
	goto aU
aJ:
	*(*int32)(unsafe.Add(a, uint32(b4))) = eH + 1
	aw = b4
	ax = eI
	goto aK
cn:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eF + 1
co:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= eG {
		aw = b3
		ax = bf
		goto aK
	}
	eH = eG
	b4 = b3
	eI = bf
	goto aJ
aI:
	if av < 3 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ij = m.G1
	ik = m.G34
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, ij+106415, b+48)
	a = m.M
	goto aU
b5:
	eB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eB == 2 {
		goto cn
	}
	av = eB
	goto aI
cp:
	b2 = 0
	eC = 2435
	if av < b2 {
		ch = b2
		ci = eC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	eD = m.G1
	if av == 1 {
		goto cq
	}
	eE = 29040
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G34
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+55460, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 106951
	goto cr
cm:
	ay = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ay == 0 {
		gd = 1
		goto S
	}
	ir = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	is = Fn1038(m, ir, 2)
	a = m.M
	if 0 <= is {
		goto b1
	}
	eN = p
	eO = K
	eP = 2435
	eQ = ay
	goto aF
bV:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	e2 = 0
	bh = m.Env.PyObject_VectorcallMethod(m, iy, b+216, int32(-2147483646), e2)
	a = m.M
	if bh == e2 {
		goto U
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto o
aB:
	iw = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= iw {
		goto o
	}
	goto U
bX:
	e5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if e5 < 0 {
		goto W
	}
	e6 = e5
	goto bY
aV:
	f7 = L
	f8 = g
	f9 = h
	ga = 2437
	goto X
bZ:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cs
	}
	iF = m.G20
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, e9, iG)
	a = m.M
	if iH == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fa = Fn783(m, b7)
	a = m.M
	if fa == 0 {
		goto aV
	}
	N = fa
	goto aD
b0:
	fd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fd {
		goto aW
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fe
	if fe != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	ff = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ff {
		goto aX
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fg
	if fg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	if fc != 1 {
		goto V
	}
	fh = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[1])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[5])))
	iJ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iI, b8, iJ)
	a = m.M
	if aA == 0 {
		goto ct
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		y = aA
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi + 1
	y = aA
aY:
	iN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iO = m.G32
	if iN == iO {
		goto cu
	}
	W = 0
	aB = y
	fp = b + 220
	fq = -2147483647
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = W
	k = Fn772(m, aB, fp, fq)
	a = m.M
	if W == 0 {
		goto H
	}
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fr {
		goto H
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fs
	if fs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ft {
		goto aZ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fu
	if fu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	if k == 0 {
		goto I
	}
	fv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iP = m.G13
	if fv == iP {
		goto cw
	}
	iQ = m.G11
	if fv != iQ {
		goto cx
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw != 2 {
		aC = fw
		goto a0
	}
	fx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fy {
		fz = fx
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fy + 1
	iR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fz = iR
cy:
	cb = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if fA <= 1073741823 {
		fH = fA
		cd = cb
		fI = bi
		goto a1
	}
	aD = cb
	aE = bi
a2:
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		t = aD
		n = aE
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fK
	if fK == 0 {
		fQ = aD
		fR = aE
		fS = k
		goto a3
	}
	t = aD
	n = aE
p:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto a4
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fU
	if fU != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a5:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i3 = m.G11
	if i2 != i3 {
		goto cz
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fX <= bk {
		goto a6
	}
	if bk <= fX>>1 {
		goto a6
	}
	fY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fY + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+bk<<2))) = n
	u = t
	P = n
	goto d
I:
	cg = 2438
	goto x
ct:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cB
	}
	iK = m.G20
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, fj, iL)
	a = m.M
	if iM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fk = Fn783(m, b8)
	a = m.M
	if fk == 0 {
		goto I
	}
	y = fk
	goto aY
cu:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fl {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fl + 1
cC:
	fm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fm {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fm + 1
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		goto a7
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	if fo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	W = ca
	aB = b9
	fp = b + 216
	fq = 2
	goto cv
q:
	a0 = g
	a1 = h
	a2 = bm
	a3 = k
	goto t
a8:
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		goto a9
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a9:
	i8 = Fn1035(m)
	a = m.M
	if i8 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f5 = m.G1
	if O != 0 {
		goto cF
	}
	f6 = 29040
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G34
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+55460, b+32)
	a = m.M
cE:
	X = g
	Y = 0
	Z = h
	aa = O
	ab = 2438
	ac = 0
	goto f
a3:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	t = fQ
	n = fR
	goto p
cx:
	q = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if q != 0 {
		goto cH
	}
	bm = 2438
	goto q
a1:
	*(*int32)(unsafe.Add(a, uint32(cd))) = fH + 1
	aD = cd
	aE = fI
	goto a2
cI:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fF {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fF + 1
cJ:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= fG {
		aD = cc
		aE = bj
		goto a2
	}
	fH = fG
	cd = cc
	fI = bj
	goto a1
a0:
	if aC < 3 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iS = m.G1
	iT = m.G34
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+106415, b)
	a = m.M
	bm = 2438
	goto q
cw:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fB == 2 {
		goto cI
	}
	aC = fB
	goto a0
cK:
	fC = 2438
	if aC < 0 {
		bm = fC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	fD = m.G1
	if aC == 1 {
		goto cL
	}
	fE = 29040
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G34
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+55460, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 106951
	goto cM
cH:
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fL {
		goto ba
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fM
	if fM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	iZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(iZ)+112))
	O = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if O == 0 {
		f2 = 0
		goto a8
	}
	aF = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aF == 0 {
		f2 = 1
		goto a8
	}
	fN = 0
	i0 = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	i1 = Fn1038(m, i0, 2)
	a = m.M
	if !(fN <= i1) {
		Q = aF
		aG = q
		aH = O
		aI = g
		aJ = h
		aK = 2438
		aL = fN
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		t = aF
		n = O
		goto p
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		t = aF
		n = O
		goto p
	}
	fQ = aF
	fR = O
	fS = q
	goto a3
bb:
	ad = t
	ae = 2439
	af = n
	goto c
cz:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	fZ = 0
	bl = m.Env.PyObject_VectorcallMethod(m, i7, b+216, int32(-2147483646), fZ)
	a = m.M
	if bl == fZ {
		goto bb
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f0 {
		u = t
		P = n
		goto d
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f1
	if f1 != 0 {
		u = t
		P = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	u = t
	P = n
	goto d
a6:
	i5 = m.Env.PyList_Append(m, d, n)
	a = m.M
	if 0 <= i5 {
		u = t
		P = n
		goto d
	}
	goto bb
cF:
	f6 = 106951
	goto cG
bh:
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = d
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gc {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gc + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = u
	bx = bn
	by = u
	ag = P
	goto r
bf:
	gh = 106951
	goto bg
}
func Fn1295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, e0, c, e1, aO, aP, a2, e2, e3, T, au, e4, e5, e6, av, a3 int32
	var b, d, aw, e7, e8, e9, a4, a5, fa, a6, fb, a7, fc, fd, y, fe int32
	var a8, ff, a9, fg, fh, U, ax, aQ, ba, bb, bc, Z, bd, be, bf, bg int32
	var bh, bi, fi, bj, fj, bk, fk, fl, r, fm, bl, fn, bm, fo, fp, B int32
	var bn, bo, bp, bq, fq, fr, fs, ft, C, br, bs, bt, bu, fu, bv, fv int32
	var bw, fw, fx, V, aR, bx, by, bz, bA, bB, fy, ay, fz, bC, fA, fB int32
	var p, bD, fC, fD, aa, aS, bE, bF, bG, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, bH, fN, fO, s, fP, bI, fQ, bJ, fR, fS, D, bK, bL, bM int32
	var bN, fT, fU, fV, fW, f, bO, bP, bQ, bR, bS, fX, bT, fY, fZ, f0 int32
	var f1, ag, aT, bU, bV, f2, bW, f3, f4, f5, f6, f7, bX, f8, bY, f9 int32
	var ah, bZ, ga, b0, b1, b2, gb, az, b3, b4, gc, aA, gd, b5, ge, gf int32
	var o, b6, b7, gg, gh, t, b8, b9, gi, gj, ca, aB, cb, gk, cc, gl int32
	var gm, gn, cd, aC, ce, cf, cg, ch, ci, cj, gp, ck, gq, gr, u, gs int32
	var cl, gt, cm, gu, gv, E, cn, co, cp, cq, cr, gw, gx, gy, gz, g int32
	var cs, ct, cu, cv, cw, gA, cx, gB, gC, gD, gE, ai, aU, cy, cz, gF int32
	var cA, gG, gH, gI, gJ, gK, cB, gL, cC, gM, aj, gN, cD, aD, cE, cF int32
	var cG, cH, gO, gP, F, cI, cJ, cK, aE, cL, gQ, gR, gS, cM, gT, cN int32
	var gU, gV, v, gW, cO, gX, cP, gY, gZ, G, cQ, cR, cS, cT, g0, g1 int32
	var g2, g3, h, cU, cV, cW, cX, cY, g4, cZ, g5, g6, g7, g8, ak, aV int32
	var c0, c1, g9, c2, ha, hb, hc, hd, he, c3, hf, c4, hg, al, c5, hh int32
	var c6, aF, c7, c8, hi, aG, hj, c9, hk, hl, q, da, hm, hn, ab, aW int32
	var db, dc, dd, ho, hp, hq, hr, hs, ht, hu, hv, hw, de, hx, hy, w int32
	var hz, df, hA, dg, hB, hC, H, dh, di, dj, dk, hD, hE, hF, hG, i int32
	var dl, dm, dn, do, dp, hH, dq, hI, hJ, hK, hL, am, aX, dr, ds, hM int32
	var dt, hN, hO, hP, hQ, hR, du, hS, dv, hT, an, hU, dw, dx, dy, hV int32
	var aH, dz, dA, hW, hX, dB, hY, dC, hZ, dD, h0, h1, x, h2, dE, h3 int32
	var dF, h4, h5, I, dG, dH, dI, dJ, h6, h7, h8, h9, J, dK, dL, dM int32
	var dN, ia, dO, ib, dP, ic, id, W, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var ie, ig, K, dY, dZ, d0, aI, d1, ih, ii, d2, ij, aY, ik, ao, d3 int32
	var d4, il, im, in, d5, L, io, d6, ip, d7, iq, ir, N, d8, d9, is int32
	var it, aZ, a0, ea, eb, ec, ed, ac, ap, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, ad, R, en, eo, iu, ep, iv, eq, iw, ix, er, es, et, eu int32
	var ev, aJ, iy, aK, ew, iz, iA, ex, ey, ae, aL, aM, ez, S, eA, eB int32
	var iB, eC, iC, eD, iD, iE, eE, eF, eG, eH, eI, eJ, j, k, l, n int32
	var eK, eL, aq, ar, as, O, P, Q, eM, eN, X, Y, z, A, eO, eP int32
	var e, eQ, af, eR, eS, aN, eT, eU, eV, at int32
	var iF, iG, iH, eW, eX, iI, iJ, eY, eZ int64
	var iK, iL float64
	_, _ = e6, e9
	a1 = 0
	e0 = m.G0
	c = e0 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	e1 = m.G1
	iF = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = iF
	if l3 == a1 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto f
	}
	if aO == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 50006
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw + 106951
	e7 = m.G16
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, aw+106331, c)
	a = m.M
f:
	eV = m.G1
	Fn1193(m, eV+49975, 403, eV+2429)
	a = m.M
	at = 0
j:
	m.G0 = c + 64
	return at
t:
	if d == 0 {
		goto u
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto u
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eS
	if eS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aN == 0 {
		at = af
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eT {
		at = af
		goto j
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU
	if eU != 0 {
		at = af
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	at = af
	goto j
a:
	eQ = m.G1
	Fn1193(m, eQ+49975, e, eQ+2429)
	a = m.M
	af = 0
	goto t
b:
	fa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[22])))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if a7 == 0 {
		goto aM
	}
	fc = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, b, a6)
	a = m.M
	y = fc
aN:
	if y != 0 {
		goto aO
	}
	e = 406
	goto a
aP:
	if T == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto f
v:
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d != 0 {
		goto b
	}
	e = 405
	goto a
C:
	if l2 != 1 {
		goto aL
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	b = av
	goto v
D:
	e2 = m.G1
	e3 = Fn1234(m, l3, l1+l2<<2, c+56, c+52, l2, aO, e2+50006)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if e3 < 0 {
		goto aP
	}
	if l2 != 0 {
		b = T
		goto v
	}
	if T != 0 {
		b = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au + 50006
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = au + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au + 106951
	e4 = m.G16
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, au+106331, c+32)
	a = m.M
	goto f
aK:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < a2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = a2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aP
	goto D
d:
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eO {
		e = A
		goto a
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eP
	if eP != 0 {
		e = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = A
	goto a
g:
	if X == 0 {
		e = Y
		goto a
	}
	z = X
	A = Y
	goto d
e:
	eM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eM {
		X = P
		Y = Q
		goto g
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eN
	if eN != 0 {
		X = P
		Y = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	X = P
	Y = Q
	goto g
k:
	if aq == 0 {
		X = ar
		Y = as
		goto g
	}
	O = aq
	P = ar
	Q = as
	goto e
c:
	eK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eK {
		aq = j
		ar = l
		as = n
		goto k
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eL
	if eL != 0 {
		aq = j
		ar = l
		as = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aq = j
	ar = l
	as = n
	goto k
aS:
	j = eH
	k = eI
	l = eJ
	n = 407
	goto c
aM:
	fd = m.Env.PyObject_GetAttr(m, b, a6)
	a = m.M
	y = fd
	goto aN
aO:
	fe = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[23])))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if a9 == 0 {
		goto aT
	}
	fg = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, b, a8)
	a = m.M
	U = fg
aU:
	ax = 406
	aQ = 0
	if U != 0 {
		goto aV
	}
	j = 0
	k = y
	l = aQ
	n = ax
	goto c
aT:
	fh = m.Env.PyObject_GetAttr(m, b, a8)
	a = m.M
	U = fh
	goto aU
aV:
	ba = m.Env.PyObject_Size(m, U)
	a = m.M
	if ba == -1 {
		j = U
		k = y
		l = aQ
		n = ax
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	Z = m.Env.PyLong_FromSsize_t(m, ba)
	a = m.M
	if Z == 0 {
		j = 0
		k = y
		l = aQ
		n = ax
		goto c
	}
	bd = 0
	be = Fn1263(m, y, Z)
	a = m.M
	if be < bd {
		j = Z
		k = y
		l = bd
		n = ax
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	if be == 0 {
		goto H
	}
	fi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[23])))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if bk == 0 {
		goto aW
	}
	fk = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, b, bj)
	a = m.M
	r = fk
aX:
	if r != 0 {
		goto aY
	}
	e = 407
	goto a
I:
	goto aS
w:
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	iB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[22])))
	iC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(iC)+76))
	if eD == 0 {
		goto aZ
	}
	iD = m.T0[eD].(func(*base.Module, int32, int32, int32) int32)(m, b, eC, S)
	a = m.M
	eE = iD
a0:
	if 0 <= eE {
		goto a1
	}
	z = S
	A = 408
	goto d
l:
	ez = 0
	j = ez
	k = aL
	l = ez
	n = aM
	goto c
h:
	if ae != 0 {
		S = ae
		goto w
	}
	aL = p
	aM = 408
	goto l
K:
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ex {
		goto b
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	if ey != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
x:
	en = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	iu = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[22])))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iv)+76))
	if eq == 0 {
		goto a2
	}
	iw = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, b, ep, R)
	a = m.M
	er = iw
a3:
	es = 0
	if es <= er {
		goto a4
	}
	O = R
	P = es
	Q = 414
	goto e
i:
	if ad != 0 {
		R = ad
		goto x
	}
	aL = q
	aM = 414
	goto l
M:
	el = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < el {
		goto b
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = em
	if em != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
H:
	d2 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[24])))
	aY = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[25])))
	ik = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ij, aY, ik)
	a = m.M
	if ao == 0 {
		goto a5
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d3 {
		L = ao
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d3 + 1
	L = ao
N:
	io = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[26])))
	ip = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if d7 == 0 {
		goto a6
	}
	iq = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, L, d6)
	a = m.M
	N = iq
a7:
	if N != 0 {
		goto a8
	}
	z = L
	A = 424
	goto d
aW:
	fl = m.Env.PyObject_GetAttr(m, b, bj)
	a = m.M
	r = fl
	goto aX
aY:
	fm = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[22])))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if bm == 0 {
		goto a9
	}
	fo = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, b, bl)
	a = m.M
	B = fo
ba:
	if B != 0 {
		goto bb
	}
	O = r
	P = 0
	Q = 407
	goto e
a9:
	fp = m.Env.PyObject_GetAttr(m, b, bl)
	a = m.M
	B = fp
	goto ba
bb:
	bn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	if bp == 0 {
		goto O
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bq == 0 {
		goto O
	}
	fq = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, r, B)
	a = m.M
	C = fq
P:
	if C != 0 {
		goto bc
	}
	eH = r
	eI = B
	eJ = 0
	goto I
O:
	if bo == 0 {
		goto bd
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if fr != 0 {
		fs = Fn1275(m, r, B)
		a = m.M
		C = fs
		goto P
	}
bd:
	ft = Fn1276(m, r, B)
	a = m.M
	C = ft
	goto P
bc:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	fu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[27])))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if bw == 0 {
		goto be
	}
	fw = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, b, bv)
	a = m.M
	V = fw
bf:
	if V != 0 {
		goto bg
	}
	z = C
	A = 407
	goto d
be:
	fx = m.Env.PyObject_GetAttr(m, b, bv)
	a = m.M
	V = fx
	goto bf
bg:
	aR = 0
	bx = m.Env.PySequence_Contains(m, V, C)
	a = m.M
	if bx < aR {
		eH = aR
		eI = V
		eJ = C
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto S
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		goto T
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bB
	if bB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if bx != 1 {
		goto bh
	}
	fz = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[22])))
	if ay == 0 {
		goto bi
	}
	fA = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, b, bC)
	a = m.M
	p = fA
bj:
	if p != 0 {
		goto bk
	}
	e = 408
	goto a
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if az == 0 {
		goto bl
	}
	gd = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[28])))
	if aA == 0 {
		goto bm
	}
	ge = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, b, b5)
	a = m.M
	o = ge
bn:
	if o != 0 {
		goto bo
	}
	e = 410
	goto a
bp:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bF != 0 {
		goto bq
	}
	b2 = b1
br:
	gb = m.Env.PyLong_FromLong(m, b2+1)
	a = m.M
	ae = gb
	goto h
bh:
	fM = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[23])))
	if ay == 0 {
		goto bs
	}
	fN = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, b, bH)
	a = m.M
	s = fN
bt:
	if s != 0 {
		goto bu
	}
	e = 409
	goto a
bi:
	fB = m.Env.PyObject_GetAttr(m, b, bC)
	a = m.M
	p = fB
	goto bj
bk:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fC = m.G27
	fD = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[29])))
	if bD != fC {
		goto bv
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aS&1 == 0 {
		goto bw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bE {
		S = aa
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bE + 1
	S = aa
	goto w
bv:
	fJ = m.G25
	if bD != fJ {
		goto bx
	}
	iK = *(*float64)(unsafe.Add(a, uint32(p)+8))
	fK = m.Env.PyFloat_FromDouble(m, base.F64_add(iK, float64(1)))
	a = m.M
	ae = fK
	goto h
bw:
	bF = aS & 2
	bG = int32(uint32(aS) >> 3)
	if bG == 1 {
		goto bp
	}
	if bG != 2 {
		goto by
	}
	iG = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	iH = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	eW = iG<<30 | iH
	if bF != 0 {
		goto bz
	}
	eX = eW
bA:
	fE = m.Env.PyLong_FromLongLong(m, eX+1)
	a = m.M
	ae = fE
	goto h
by:
	fF = m.G27
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+48))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, p, aa)
	a = m.M
	ae = fI
	goto h
bz:
	eX = 0 - eW
	goto bA
bx:
	fL = m.Env.PyNumber_InPlaceAdd(m, p, aa)
	a = m.M
	ae = fL
	goto h
bs:
	fO = m.Env.PyObject_GetAttr(m, b, bH)
	a = m.M
	s = fO
	goto bt
bu:
	fP = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[22])))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if bJ == 0 {
		goto bB
	}
	fR = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, b, bI)
	a = m.M
	D = fR
bC:
	if D != 0 {
		goto bD
	}
	z = s
	A = 409
	goto d
bB:
	fS = m.Env.PyObject_GetAttr(m, b, bI)
	a = m.M
	D = fS
	goto bC
bD:
	bK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+52))
	bM = *(*int32)(unsafe.Add(a, uint32(bK)+56))
	if bM == 0 {
		goto V
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto V
	}
	fT = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, s, D)
	a = m.M
	f = fT
W:
	if f != 0 {
		goto bE
	}
	j = aR
	k = D
	l = s
	n = 409
	goto c
V:
	if bL == 0 {
		goto bF
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if fU != 0 {
		fV = Fn1275(m, s, D)
		a = m.M
		f = fV
		goto W
	}
bF:
	fW = Fn1276(m, s, D)
	a = m.M
	f = fW
	goto W
bE:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto Y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	bS = 1
	fX = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[30])))
	if f == bT {
		az = bS
		goto m
	}
	fY = m.G5
	if f == fY {
		goto Z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f0 = m.G33
	if fZ != f0 {
		goto bG
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if f1 != 1 {
		goto Z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = ag & 32
	bU = int32(uint32(ag)>>2) & 7
	if bU == 1 {
		goto bH
	}
	if bU != 2 {
		goto bI
	}
	if aT == 0 {
		goto bJ
	}
	if ag&64 != 0 {
		goto bK
	}
	bV = 28
bL:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(f+bV))))
	ah = f2
n:
	if ah == 40 {
		az = bS
		goto m
	}
Z:
	az = 0
	goto m
bG:
	bZ = 0
	ga = m.Env.PyObject_RichCompare(m, f, bT, int32(2))
	a = m.M
	b0 = Fn1252(m, ga)
	a = m.M
	if bZ <= b0 {
		az = b0
		goto m
	}
	aq = f
	ar = bZ
	as = 409
	goto k
bI:
	if aT == 0 {
		goto bM
	}
	if ag&64 != 0 {
		goto bN
	}
	bX = 28
bO:
	bY = f + bX
bP:
	f9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	ah = f9
	goto n
bJ:
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f6))))
	ah = f7
	goto n
bH:
	if aT == 0 {
		goto bQ
	}
	if ag&64 != 0 {
		goto bR
	}
	bW = 28
bS:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bW))))
	ah = f3
	goto n
bK:
	bV = 20
	goto bL
bQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	ah = f5
	goto n
bR:
	bW = 20
	goto bS
bM:
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bY = f8
	goto bP
bN:
	bX = 20
	goto bO
bq:
	b2 = 0 - b1
	goto br
bl:
	gp = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[23])))
	if aA == 0 {
		goto bT
	}
	gq = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, b, ck)
	a = m.M
	u = gq
bU:
	if u != 0 {
		goto bV
	}
	e = 411
	goto a
bm:
	gf = m.Env.PyObject_GetAttr(m, b, b5)
	a = m.M
	o = gf
	goto bn
bo:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b6 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b6 + 1
bW:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b7
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	t = m.Env.PyObject_VectorcallMethod(m, gh, c+56, int32(-2147483647), b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aa:
	if t == 0 {
		O = o
		P = 0
		Q = 410
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gj = m.G11
	if gi != gj {
		goto bX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ca <= aB {
		goto ab
	}
	if aB <= ca>>1 {
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cb + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aB + 1
	gk = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(gk+aB<<2))) = t
o:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
bX:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	cd = 0
	aC = m.Env.PyObject_VectorcallMethod(m, gn, c+56, int32(-2147483646), cd)
	a = m.M
	if aC != 0 {
		goto bZ
	}
	j = o
	k = t
	l = cd
	n = 410
	goto c
ab:
	cc = 0
	gl = m.Env.PyList_Append(m, o, t)
	a = m.M
	if cc <= gl {
		goto o
	}
	j = o
	k = t
	l = cc
	n = 410
	goto c
bZ:
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto o
bT:
	gr = m.Env.PyObject_GetAttr(m, b, ck)
	a = m.M
	u = gr
	goto bU
bV:
	gs = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[22])))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if cm == 0 {
		goto b0
	}
	gu = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, b, cl)
	a = m.M
	E = gu
b1:
	cn = 411
	if E == 0 {
		aL = u
		aM = cn
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+52))
	cq = *(*int32)(unsafe.Add(a, uint32(co)+56))
	if cq == 0 {
		goto ad
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		goto ad
	}
	gw = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, u, E)
	a = m.M
	g = gw
ae:
	if g != 0 {
		goto b2
	}
	j = E
	k = u
	l = 0
	n = cn
	goto c
b0:
	gv = m.Env.PyObject_GetAttr(m, b, cl)
	a = m.M
	E = gv
	goto b1
ad:
	if cp == 0 {
		goto b3
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if gx != 0 {
		gy = Fn1275(m, u, E)
		a = m.M
		g = gy
		goto ae
	}
b3:
	gz = Fn1276(m, u, E)
	a = m.M
	g = gz
	goto ae
b2:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto af
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cu {
		goto ag
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cv
	if cv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	cw = 1
	gA = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[33])))
	if g == cx {
		aD = cw
		goto y
	}
	gB = m.G5
	if g == gB {
		goto ah
	}
	gC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gD = m.G33
	if gC != gD {
		goto b4
	}
	gE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gE != 1 {
		goto ah
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = ai & 32
	cy = int32(uint32(ai)>>2) & 7
	if cy == 1 {
		goto b5
	}
	if cy != 2 {
		goto b6
	}
	if aU == 0 {
		goto b7
	}
	if ai&64 != 0 {
		goto b8
	}
	cz = 28
b9:
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(g+cz))))
	aj = gF
p:
	if aj == 91 {
		aD = cw
		goto y
	}
ah:
	aD = 0
y:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto ai
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	if aD == 0 {
		goto ca
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cG {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cG + 1
cb:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cH
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	F = m.Env.PyObject_VectorcallMethod(m, gP, c+56, int32(-2147483647), cH)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cI {
		goto aj
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	if cJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aj:
	if F != 0 {
		goto cc
	}
	e = 412
	goto a
b4:
	gN = m.Env.PyObject_RichCompare(m, g, cx, int32(2))
	a = m.M
	cD = Fn1252(m, gN)
	a = m.M
	if 0 <= cD {
		aD = cD
		goto y
	}
	X = g
	Y = 411
	goto g
b6:
	if aU == 0 {
		goto cd
	}
	if ai&64 != 0 {
		goto ce
	}
	cB = 28
cf:
	cC = g + cB
cg:
	gM = *(*int32)(unsafe.Add(a, uint32(cC)))
	aj = gM
	goto p
b7:
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(gJ))))
	aj = gK
	goto p
b5:
	if aU == 0 {
		goto ch
	}
	if ai&64 != 0 {
		goto ci
	}
	cA = 28
cj:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(g+cA))))
	aj = gG
	goto p
b8:
	cz = 20
	goto b9
ch:
	gH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	aj = gI
	goto p
ci:
	cA = 20
	goto cj
cd:
	gL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cC = gL
	goto cg
ce:
	cB = 20
	goto cf
ca:
	gS = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[23])))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if cN == 0 {
		goto ck
	}
	gU = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, b, cM)
	a = m.M
	v = gU
cl:
	if v != 0 {
		goto cm
	}
	e = 413
	goto a
cc:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cK <= aE {
		goto ak
	}
	if aE <= cK>>1 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cL + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gQ+aE<<2))) = F
	goto K
ak:
	gR = m.Env.PyList_Append(m, d, F)
	a = m.M
	if gR != -1 {
		goto K
	}
	z = F
	A = 412
	goto d
ck:
	gV = m.Env.PyObject_GetAttr(m, b, cM)
	a = m.M
	v = gV
	goto cl
cm:
	gW = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[22])))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cP == 0 {
		goto co
	}
	gY = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, b, cO)
	a = m.M
	G = gY
cp:
	if G != 0 {
		goto cq
	}
	z = v
	A = 413
	goto d
co:
	gZ = m.Env.PyObject_GetAttr(m, b, cO)
	a = m.M
	G = gZ
	goto cp
cq:
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+52))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ)+56))
	if cS == 0 {
		goto al
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if cT == 0 {
		goto al
	}
	g0 = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, v, G)
	a = m.M
	h = g0
am:
	if h != 0 {
		goto cr
	}
	O = G
	P = v
	Q = 413
	goto e
al:
	if cR == 0 {
		goto cs
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if g1 != 0 {
		g2 = Fn1275(m, v, G)
		a = m.M
		h = g2
		goto am
	}
cs:
	g3 = Fn1276(m, v, G)
	a = m.M
	h = g3
	goto am
cr:
	cU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cU {
		goto an
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cV
	if cV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cW {
		goto ao
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	if cX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	cY = 1
	g4 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[35])))
	if h == cZ {
		aF = cY
		goto z
	}
	g5 = m.G5
	if h == g5 {
		goto ap
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g7 = m.G33
	if g6 != g7 {
		goto ct
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g8 != 1 {
		goto ap
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = ak & 32
	c0 = int32(uint32(ak)>>2) & 7
	if c0 == 1 {
		goto cu
	}
	if c0 != 2 {
		goto cv
	}
	if aV == 0 {
		goto cw
	}
	if ak&64 != 0 {
		goto cx
	}
	c1 = 28
cy:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(h+c1))))
	al = g9
q:
	if al == 46 {
		aF = cY
		goto z
	}
ap:
	aF = 0
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c7 {
		goto aq
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c8
	if c8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if aF == 0 {
		goto cz
	}
	hj = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[22])))
	if aG == 0 {
		goto cA
	}
	hk = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, c9)
	a = m.M
	q = hk
cB:
	if q != 0 {
		goto cC
	}
	e = 414
	goto a
ct:
	c5 = 0
	hh = m.Env.PyObject_RichCompare(m, h, cZ, int32(2))
	a = m.M
	c6 = Fn1252(m, hh)
	a = m.M
	if c5 <= c6 {
		aF = c6
		goto z
	}
	j = c5
	k = h
	l = 0
	n = 413
	goto c
cv:
	if aV == 0 {
		goto cD
	}
	if ak&64 != 0 {
		goto cE
	}
	c3 = 28
cF:
	c4 = h + c3
cG:
	hg = *(*int32)(unsafe.Add(a, uint32(c4)))
	al = hg
	goto q
cw:
	hd = *(*int32)(unsafe.Add(a, uint32(h)+28))
	he = int32(*(*uint16)(unsafe.Add(a, uint32(hd))))
	al = he
	goto q
cu:
	if aV == 0 {
		goto cH
	}
	if ak&64 != 0 {
		goto cI
	}
	c2 = 28
cJ:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(h+c2))))
	al = ha
	goto q
cx:
	c1 = 20
	goto cy
cH:
	hb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	al = hc
	goto q
cI:
	c2 = 20
	goto cJ
cD:
	hf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c4 = hf
	goto cG
cE:
	c3 = 20
	goto cF
r:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dz {
		goto ar
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	if dA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if aH == 0 {
		goto cK
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[25])))
	dB = Fn1190(m, hX)
	a = m.M
	if dB != 0 {
		af = dB
		goto t
	}
	e = 419
	goto a
cL:
	dx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dc != 0 {
		goto cM
	}
	dy = dx
cN:
	hV = m.Env.PyLong_FromLong(m, dy+1)
	a = m.M
	ad = hV
	goto i
cz:
	hw = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[23])))
	if aG == 0 {
		goto cO
	}
	hx = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, de)
	a = m.M
	w = hx
cP:
	if w != 0 {
		goto cQ
	}
	e = 416
	goto a
cA:
	hl = m.Env.PyObject_GetAttr(m, b, c9)
	a = m.M
	q = hl
	goto cB
cC:
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hm = m.G27
	hn = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[29])))
	if da != hm {
		goto cR
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aW&1 == 0 {
		goto cS
	}
	db = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < db {
		R = ab
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = db + 1
	R = ab
	goto x
cR:
	ht = m.G25
	if da != ht {
		goto cT
	}
	iL = *(*float64)(unsafe.Add(a, uint32(q)+8))
	hu = m.Env.PyFloat_FromDouble(m, base.F64_add(iL, float64(1)))
	a = m.M
	ad = hu
	goto i
cS:
	dc = aW & 2
	dd = int32(uint32(aW) >> 3)
	if dd == 1 {
		goto cL
	}
	if dd != 2 {
		goto cU
	}
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	iJ = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	eY = iI<<30 | iJ
	if dc != 0 {
		goto cV
	}
	eZ = eY
cW:
	ho = m.Env.PyLong_FromLongLong(m, eZ+1)
	a = m.M
	ad = ho
	goto i
cU:
	hp = m.G27
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+48))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, q, ab)
	a = m.M
	ad = hs
	goto i
cV:
	eZ = 0 - eY
	goto cW
cT:
	hv = m.Env.PyNumber_InPlaceAdd(m, q, ab)
	a = m.M
	ad = hv
	goto i
cO:
	hy = m.Env.PyObject_GetAttr(m, b, de)
	a = m.M
	w = hy
	goto cP
cQ:
	hz = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[22])))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dg == 0 {
		goto cX
	}
	hB = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, b, df)
	a = m.M
	H = hB
cY:
	if H != 0 {
		goto cZ
	}
	O = w
	P = 0
	Q = 416
	goto e
cX:
	hC = m.Env.PyObject_GetAttr(m, b, df)
	a = m.M
	H = hC
	goto cY
cZ:
	dh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+52))
	dj = *(*int32)(unsafe.Add(a, uint32(dh)+56))
	if dj == 0 {
		goto as
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if dk == 0 {
		goto as
	}
	hD = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, w, H)
	a = m.M
	i = hD
at:
	if i != 0 {
		goto c0
	}
	j = w
	k = H
	l = 0
	n = 416
	goto c
as:
	if di == 0 {
		goto c1
	}
	hE = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if hE != 0 {
		hF = Fn1275(m, w, H)
		a = m.M
		i = hF
		goto at
	}
c1:
	hG = Fn1276(m, w, H)
	a = m.M
	i = hG
	goto at
c0:
	dl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dl {
		goto au
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dm
	if dm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	dn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dn {
		goto av
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = do
	if do != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	dp = 1
	hH = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[36])))
	if i == dq {
		aH = dp
		goto r
	}
	hI = m.G5
	if i == hI {
		goto aw
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hK = m.G33
	if hJ != hK {
		goto c2
	}
	hL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hL != 1 {
		goto aw
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aX = am & 32
	dr = int32(uint32(am)>>2) & 7
	if dr == 1 {
		goto c3
	}
	if dr != 2 {
		goto c4
	}
	if aX == 0 {
		goto c5
	}
	if am&64 != 0 {
		goto c6
	}
	ds = 28
c7:
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(i+ds))))
	an = hM
s:
	if an == 64 {
		aH = dp
		goto r
	}
aw:
	aH = 0
	goto r
c2:
	hU = m.Env.PyObject_RichCompare(m, i, dq, int32(2))
	a = m.M
	dw = Fn1252(m, hU)
	a = m.M
	if 0 <= dw {
		aH = dw
		goto r
	}
	X = i
	Y = 416
	goto g
c4:
	if aX == 0 {
		goto c8
	}
	if am&64 != 0 {
		goto c9
	}
	du = 28
da:
	dv = i + du
db:
	hT = *(*int32)(unsafe.Add(a, uint32(dv)))
	an = hT
	goto s
c5:
	hQ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(hQ))))
	an = hR
	goto s
c3:
	if aX == 0 {
		goto dc
	}
	if am&64 != 0 {
		goto dd
	}
	dt = 28
de:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(i+dt))))
	an = hN
	goto s
c6:
	ds = 20
	goto c7
dc:
	hO = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO))))
	an = hP
	goto s
dd:
	dt = 20
	goto de
c8:
	hS = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dv = hS
	goto db
c9:
	du = 20
	goto da
cM:
	dy = 0 - dx
	goto cN
cK:
	hY = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[23])))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dD == 0 {
		goto df
	}
	h0 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, b, dC)
	a = m.M
	x = h0
dg:
	if x != 0 {
		goto dh
	}
	e = 420
	goto a
df:
	h1 = m.Env.PyObject_GetAttr(m, b, dC)
	a = m.M
	x = h1
	goto dg
dh:
	h2 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[22])))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dF == 0 {
		goto di
	}
	h4 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, b, dE)
	a = m.M
	I = h4
dj:
	if I != 0 {
		goto dk
	}
	z = x
	A = 420
	goto d
di:
	h5 = m.Env.PyObject_GetAttr(m, b, dE)
	a = m.M
	I = h5
	goto dj
dk:
	dG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+56))
	if dI == 0 {
		goto ax
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto ax
	}
	h6 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, x, I)
	a = m.M
	J = h6
ay:
	if J != 0 {
		goto dl
	}
	j = 0
	k = I
	l = x
	n = 420
	goto c
ax:
	if dH == 0 {
		goto dm
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if h7 != 0 {
		h8 = Fn1275(m, x, I)
		a = m.M
		J = h8
		goto ay
	}
dm:
	h9 = Fn1276(m, x, I)
	a = m.M
	J = h9
	goto ay
dl:
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	ia = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[37])))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dP == 0 {
		goto dn
	}
	ic = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, b, dO)
	a = m.M
	W = ic
do:
	if W != 0 {
		goto dp
	}
	O = J
	P = 0
	Q = 420
	goto e
dn:
	id = m.Env.PyObject_GetAttr(m, b, dO)
	a = m.M
	W = id
	goto do
dp:
	dQ = 0
	dR = m.Env.PySequence_Contains(m, W, J)
	a = m.M
	if !(dQ <= dR) {
		j = J
		k = W
		l = dQ
		n = 420
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto aB
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dU {
		goto aC
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dV
	if dV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	if dR == 1 {
		goto H
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dW {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dW + 1
dq:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dX
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	K = m.Env.PyObject_VectorcallMethod(m, ig, c+56, int32(-2147483647), dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dY {
		goto aD
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dZ
	if dZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aD:
	if K == 0 {
		e = 423
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d0 <= aI {
		goto aE
	}
	if aI <= d0>>1 {
		goto aE
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d1 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d1 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI + 1
	ih = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ih+aI<<2))) = K
	goto M
aE:
	ii = m.Env.PyList_Append(m, d, K)
	a = m.M
	if ii != -1 {
		goto M
	}
	aL = K
	aM = 423
	goto l
A:
	e = 424
	goto a
a5:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto ds
	}
	il = m.G20
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, d4, im)
	a = m.M
	if in == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	d5 = Fn1199(m, aY)
	a = m.M
	if d5 == 0 {
		goto A
	}
	L = d5
	goto N
a6:
	ir = m.Env.PyObject_GetAttr(m, L, d6)
	a = m.M
	N = ir
	goto a7
a8:
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto aF
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d9
	if d9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aF:
	is = *(*int32)(unsafe.Add(a, uint32(N)+4))
	it = m.G32
	if is == it {
		goto dt
	}
	ac = 0
	ap = N
	ee = -2147483647
	ef = c + 60
du:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ac
	eg = Fn1200(m, ap, ef, ee)
	a = m.M
	if ac == 0 {
		goto B
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eh {
		goto B
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ei
	if ei != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	ej = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ej {
		goto aG
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ek
	if ek != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	if eg != 0 {
		af = eg
		goto t
	}
	goto A
dt:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ea {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ea + 1
dv:
	eb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eb {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eb + 1
dw:
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ec {
		goto aH
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ed
	if ed != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	ac = a0
	ap = aZ
	ee = 2
	ef = c + 56
	goto du
a2:
	ix = m.Env.PyObject_SetAttr(m, b, ep, R)
	a = m.M
	er = ix
	goto a3
a4:
	et = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < et {
		goto aI
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eu
	if eu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aI:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iy = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[35])))
	if ev <= aJ {
		goto aJ
	}
	if aJ <= ev>>1 {
		goto aJ
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ew {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ew + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ + 1
	iz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iz+aJ<<2))) = aK
	goto b
aJ:
	iA = m.Env.PyList_Append(m, d, aK)
	a = m.M
	if iA != -1 {
		goto b
	}
	e = 415
	goto a
aZ:
	iE = m.Env.PyObject_SetAttr(m, b, eC, S)
	a = m.M
	eE = iE
	goto a0
a1:
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto b
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
}
func Fn2825(m *base.Module, l0 int32) int32 {
	a := m.M
	var e9, c, fa, bz, fb, fc, fd, bA, bB, aF, aW, bC, bD, bE, bF, bG int32
	var bH, aX, fe, ff, fg, fh, aY, bI, aZ, bJ, fi, bK, a0, fj, bL, fk int32
	var bM, bN, bO, bP, bQ, bR, bS, a1, u, an, bT, bU, a2, fl, fm, Z int32
	var aG, N, fn, fo, bV, bW, fp, bX, bY, a3, ao, fq, fr, a4, aH, a5 int32
	var a6, aI, aJ, a7, a8, aK, a9, fs, ft, bZ, b0, aL, fu, aM, b1, b2 int32
	var fv, b3, b4, ba, aN, b5, fw, b6, b7, bb, bc, b8, b9, ca, cb, cc int32
	var bd, cd, ce, fx, fy, fz, cf, fA, cg, fB, ch, ap, ci, cj, ck, cl int32
	var fC, fD, cm, fE, fF, fG, fH, be, fI, fJ, fK, fL, bf, fM, fN, cn int32
	var fO, fP, y, bg, fQ, fR, fS, H, fT, aa, fU, fV, fW, fX, fY, fZ int32
	var ab, bh, co, f0, f1, f2, cp, cq, cr, f3, w, cs, ct, aO, cu, ac int32
	var cv, f4, f5, f6, cw, cx, ad, cy, f7, f8, f9, cz, cA, cB, cC, bi int32
	var ga, gb, gc, x, cD, cE, aP, cF, ae, cG, gd, ge, gf, cH, cI, af int32
	var cJ, gg, gh, gi, cK, cL, cM, cN, cO, gj, gk, O, cP, gl, cQ, ag int32
	var cR, gm, gn, gp, cS, cT, cU, cV, cW, bj, gq, cX, gr, j, aQ, aq int32
	var gs, gt, gu, gv, v, gw, bk, gx, gy, cY, gz, gA, cZ, gB, gC, gD int32
	var gE, gF, c0, gG, gH, c1, c2, c3, c4, c5, ar, gI, gJ, gK, gL, z int32
	var gM, gN, bl, c6, gO, gP, gQ, c7, gR, gS, c8, c9, da, db, dc, as int32
	var gT, gU, gV, gW, A, gX, gY, bm, dd, gZ, g0, g1, de, g2, g3, df int32
	var dg, dh, di, dj, g4, g5, dk, g6, P, g7, dl, dm, g8, g9, ha, dn int32
	var do, dp, dq, hb, hc, ah, bn, dr, o, ds, dt, du, p, dv, dw, s int32
	var aR, dx, dy, hd, l, he, hf, dz, dA, at, hg, hh, hi, hj, B, hk int32
	var hl, bo, dB, hm, hn, ho, dC, hp, hq, dD, dE, dF, au, hr, hs, ht int32
	var hu, C, hv, hw, bp, dG, hx, hy, hz, dH, hA, hB, dI, dJ, dK, hC int32
	var hD, Q, hE, dL, hF, hG, hH, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var bq, hI, dV, hJ, k, av, hK, hL, hM, hN, I, hO, hP, hQ, hR, dW int32
	var hS, hT, dX, dY, dZ, d0, aw, hU, hV, hW, hX, D, hY, hZ, br, d1 int32
	var h0, h1, h2, d2, h3, h4, d3, d4, d5, d6, ax, h5, h6, h7, h8, E int32
	var h9, ia, bs, d7, ib, ic, id, d8, ie, ig, d9, ea, eb, ec, ed, ih int32
	var ii, ij, R, ik, ee, ef, il, im, in, eg, eh, ei, ej, io, ip, ai int32
	var q, ek, el, em, aS, r, en, eo, ep, t, eq, er, iq, n, ir, is int32
	var es, et, ay, it, iu, iv, iw, F, ix, iy, bt, eu, iz, iA, iB, ev int32
	var iC, iD, ew, ex, ey, az, iE, iF, iG, iH, G, iI, iJ, bu, ez, iK int32
	var iL, iM, eA, iN, iO, eB, eC, eD, iP, iQ, S, iR, eE, iS, iT, iU int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, aj, eN, iV, iW, iX, eO, eP, T int32
	var U, ak, al, am, eQ, b, d, e, f, g, eR, eS, V, W, X, Y int32
	var eT, eU, aA, aB, aC, J, K, L, eV, eW, aD, aE, aT, aU, eX, eY int32
	var eZ, iY, iZ, i0, bv, bw, e0, e1, e2, e3, h, i, i1, e4, i2, i3 int32
	var bx, e5, aV, i4, e6, e7, i5, i6, i7, i8, i9, ja, e8, by int32
	var jb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fi, gw, gM, gX, g7, hk, hv, hE, hO, hY, h9, ik, ix, iI, iR
	e9 = m.G0
	c = e9 - 256
	m.G0 = c
	fa = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[39])))
	if bz == 0 {
		goto ad
	}
	if bz != l0 {
		goto ae
	}
	by = 0
k:
	m.G0 = c + 256
	return by
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bA + 1
af:
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[39]))) = l0
	aF = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[40]))) = aF
	aW = 0
	if aF != 0 {
		goto ag
	}
	h = aW
	i = 1
a:
	i1 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[39])))
	if e4 == 0 {
		goto ah
	}
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[40])))
	if h^1|base.B2i32(i3 == 0) != 0 {
		aV = e4
		goto ai
	}
	bx = m.G1
	Fn2841(m, bx+41225, i, bx+2281)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[39])))
	if e5 == 0 {
		goto c
	}
	aV = e5
ai:
	i4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[39]))) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e6 {
		goto c
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e7
	if e7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c:
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[39])))
	if ja != 0 {
		goto aj
	}
	e8 = -1
ak:
	by = e8
	goto k
ae:
	fb = m.G1
	fc = m.G6
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetString(m, fd, fb+103051)
	a = m.M
	by = -1
	goto k
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bC + 1
al:
	bD = m.G1
	bE = m.Env.PyImport_AddModuleRef(m, bD+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[41]))) = bE
	if bE == 0 {
		h = aW
		i = 1
		goto a
	}
	bF = m.G1
	bG = m.Env.PyImport_AddModuleRef(m, bF+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[42]))) = bG
	if bG == 0 {
		h = aW
		i = 1
		goto a
	}
	bH = 0
	aX = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[39])))
	ff = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[41])))
	fg = m.Env.PyObject_SetAttrString(m, fe, aX+88099, ff)
	a = m.M
	if !(bH <= fg) {
		h = bH
		i = 1
		goto a
	}
	fh = m.G7
	aY = *(*int32)(unsafe.Add(a, uint32(fh)))
	if aY&-65536 == 51314688 {
		goto am
	}
	bI = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(aY) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(aY)>>(uint(bI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aZ + 41230
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ + 57703
	bJ = c + 48
	fi = m.Env.PyOS_snprintf(m, bJ, int32(200), aZ+79118, c+bI)
	a = m.M
	bK = 1
	a0 = 0
	fj = m.Env.PyErr_WarnEx(m, a0, bJ, bK)
	a = m.M
	if fj < a0 {
		h = a0
		i = bK
		goto a
	}
am:
	bL = 0
	fk = m.G1
	bM = m.Env.PyTuple_New(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[43]))) = bM
	if bM == 0 {
		h = bL
		i = 1
		goto a
	}
	bN = 0
	bO = m.G1
	bP = m.Env.PyBytes_FromStringAndSize(m, bO+106951, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[44]))) = bP
	if bP == 0 {
		h = bN
		i = 1
		goto a
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyUnicode_FromStringAndSize(m, bR+106951, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[45]))) = bS
	if bS == 0 {
		h = bQ
		i = 1
		goto a
	}
	a1 = 0
	u = m.Env.PyBytes_FromStringAndSize(m, a1, int32(1075))
	a = m.M
	if u == a1 {
		h = a1
		i = 1
		goto a
	}
	an = u + 16
	bT = 0
	bU = bT
	a2 = bT
an:
	fl = m.G1
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl+254448+a2))))
	Z = bU
	aG = fm | 65280
	N = a2 + 1
ao:
	if aG&1 == 0 {
		goto ap
	}
	fn = m.G1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn+254448+N))))
	*(*uint8)(unsafe.Add(a, uint32(an+Z))) = uint8(fo)
	bV = 1
	aI = Z + bV
	aJ = N + bV
aq:
	if 1075 <= uint32(aI) {
		goto ar
	}
	if aG&512 == 0 {
		bU = aI
		a2 = aJ
		goto an
	}
	Z = aI
	aG = int32(uint32(aG) >> 1)
	N = aJ
	goto ao
ar:
	if aJ != 783 {
		goto as
	}
	a7 = 0
	a8 = a7
	aK = a7
	a9 = a7
at:
	fs = m.G1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs+254096+aK))))
	bZ = ft & 31
	b0 = 0
	aL = m.Env.PyUnicode_DecodeUTF8(m, an+a8, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aL
	if aL == b0 {
		aM = aL
		goto l
	}
	if uint32(a9) < 7 {
		aM = aL
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aM = fu
l:
	if aM != 0 {
		goto au
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	h = 0
	i = 1
	goto a
ap:
	bW = N + 2
	fp = m.G1
	bX = fp + 254448 + N
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	a3 = bY & 255
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bX+1))))
	if bY <= -1 {
		goto av
	}
	a4 = bW
	aH = ao
	a5 = a3
n:
	a6 = aH + 3
	if a6 == 0 {
		goto aw
	}
	base.MemoryCopy(m, an+Z, an+(Z-(a5+aH))+-3, a6)
aw:
	aI = a6 + Z
	aJ = a4
	goto aq
av:
	if !(base.I32_extend8_s(ao) < 0) {
		a4 = bW
		aH = ao & 31
		a5 = ao<<2&384 + a3
		goto n
	}
	fq = m.G1
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq+254448+N+2))))
	a4 = N + 3
	aH = fr
	a5 = ao<<7&16256 + a3
	goto n
o:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = e2
	i = e3
	goto a
as:
	iY = m.G1
	iZ = m.G6
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	m.Env.PyErr_SetString(m, i0, iY+77622)
	a = m.M
	bv = 0
	bw = 1
	e0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e0 {
		h = bv
		i = bw
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e1
	if e1 != 0 {
		h = bv
		i = bw
		goto a
	}
	e2 = bv
	e3 = bw
	goto o
ax:
	ba = b3
	aN = -40
ay:
	b5 = m.G1
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b5+254400+aN+40))))
	b6 = fw & 127
	b7 = m.Env.PyBytes_FromStringAndSize(m, an+ba, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5+929204+aN+504))) = b7
	if b7 != 0 {
		goto az
	}
	bb = 0
	bc = 1
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		h = bb
		i = bc
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 == 0 {
		e2 = bb
		e3 = bc
		goto o
	}
	h = bb
	i = bc
	goto a
au:
	fv = m.G1
	*(*int32)(unsafe.Add(a, uint32(fv+929204+aK+160))) = aM
	b3 = a8 + bZ
	b4 = a9 + 1
	if b4 != 76 {
		a8 = b3
		aK = aK + 4
		a9 = b4
		goto at
	}
	goto ax
aA:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bd = 160
aB:
	cd = 0
	ce = 1
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx+929204+bd)))
	fz = m.Env.PyObject_Hash(m, fy)
	a = m.M
	if fz == -1 {
		h = cd
		i = ce
		goto a
	}
	cf = bd + 4
	if cf != 504 {
		bd = cf
		goto aB
	}
	fA = m.G1
	cg = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[46]))) = cg
	if cg == 0 {
		h = cd
		i = ce
		goto a
	}
	fB = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	ch = 1
	ap = m.Env.PyTuple_Pack(m, ch, c)
	a = m.M
	if ap == 0 {
		goto aC
	}
	ci = m.G1
	cj = Fn2826(m, 0, ci+742880, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[47]))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		cm = cj
		goto aD
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cl
	if cl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aE:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[47])))
	cm = fD
aD:
	if cm != 0 {
		goto q
	}
aC:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto q
	}
	h = 1
	i = ch
	goto a
az:
	ca = aN + 4
	if ca != 0 {
		ba = ba + b6
		aN = ca
		goto ay
	}
	goto aA
q:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF != 0 {
		goto d
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[48])))
	if fH == 0 {
		goto aF
	}
	be = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[39])))
	fJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[49])))
	fK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[50])))
	fL = m.Env.PyObject_SetAttr(m, fI, fJ, fK)
	a = m.M
	if fL < 0 {
		goto d
	}
aF:
	bf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bf == 0 {
		goto d
	}
	fM = m.G1
	fN = m.Env.PyDict_GetItemString(m, bf, fM+41230)
	a = m.M
	if fN != 0 {
		goto aG
	}
	cn = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[39])))
	fP = m.Env.PyDict_SetItemString(m, bf, cn+41230, fO)
	a = m.M
	if fP < 0 {
		goto d
	}
aG:
	y = m.G1
	bg = m.G9
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[51]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54]))) = y + 929664
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55]))) = y + 929640
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56]))) = y + 929612
	fQ = Fn2827(m)
	a = m.M
	if fQ < 0 {
		goto d
	}
	fR = Fn2828(m)
	a = m.M
	if fR < 0 {
		goto d
	}
	fS = Fn2829(m)
	a = m.M
	if fS < 0 {
		goto d
	}
	H = 1
	fT = Fn2830(m)
	a = m.M
	if 0 <= fT {
		goto aH
	}
	h = H
	i = 1
	goto a
d:
	eZ = 1
	h = eZ
	i = eZ
	goto a
aH:
	aa = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fZ
	ab = Fn2831(m, c+48, 6)
	a = m.M
	if ab == 0 {
		h = H
		i = 7
		goto a
	}
	bh = 0
	co = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[40])))
	f1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[63])))
	f2 = m.Env.PyDict_SetItem(m, f0, f1, ab)
	a = m.M
	if bh <= f2 {
		goto aI
	}
	ak = ab
	al = 7
	am = bh
f:
	eQ = 0
	b = ak
	d = al
	e = eQ
	f = am
	g = eQ
b:
	eR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eR {
		goto r
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eS
	if eS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if e == 0 {
		aA = d
		aB = f
		aC = g
		goto i
	}
	V = d
	W = e
	X = f
	Y = g
h:
	eT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eT {
		aA = V
		aB = X
		aC = Y
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eU
	if eU != 0 {
		aA = V
		aB = X
		aC = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aA = V
	aB = X
	aC = Y
i:
	if aC == 0 {
		aD = aA
		aE = aB
		goto j
	}
	J = aA
	K = aB
	L = aC
g:
	eV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eV {
		aD = J
		aE = K
		goto j
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eW
	if eW != 0 {
		aD = J
		aE = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aD = J
	aE = K
j:
	if aE == 0 {
		h = H
		i = aD
		goto a
	}
	aT = aD
	aU = aE
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eX {
		h = H
		i = aT
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eY
	if eY != 0 {
		h = H
		i = aT
		goto a
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	h = H
	i = aT
	goto a
aI:
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	cr = m.G1
	jb = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = jb
	f3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[65])))
	w = Fn2832(m, f3, c+48, 2)
	a = m.M
	if w == 0 {
		h = H
		i = 10
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[66])))
	aO = 10
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[64])))
	ac = Fn2833(m, w, cu)
	a = m.M
	if ac == 0 {
		ak = w
		al = aO
		am = bh
		goto f
	}
	cv = 0
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[40])))
	f6 = m.Env.PyDict_SetItem(m, f5, cu, ac)
	a = m.M
	if !(cv <= f6) {
		b = w
		d = aO
		e = ac
		f = cv
		g = 0
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		goto t
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	ad = Fn2833(m, w, ct)
	a = m.M
	if ad == 0 {
		T = w
		U = aO
		goto e
	}
	cy = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[40])))
	f9 = m.Env.PyDict_SetItem(m, f8, ct, ad)
	a = m.M
	if cy <= f9 {
		goto aK
	}
	b = w
	d = aO
	e = ad
	f = cy
	g = 0
	goto b
e:
	ak = T
	al = U
	am = 0
	goto f
aK:
	cz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cz {
		goto u
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cA
	if cA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		goto v
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	bi = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[67])))
	x = Fn2832(m, gc, c+48, 2)
	a = m.M
	if x == 0 {
		h = H
		i = 12
		goto a
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[62])))
	aP = 12
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[61])))
	ae = Fn2833(m, x, cF)
	a = m.M
	if ae == 0 {
		T = x
		U = aP
		goto e
	}
	cG = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[40])))
	gf = m.Env.PyDict_SetItem(m, ge, cF, ae)
	a = m.M
	if !(cG <= gf) {
		b = x
		d = aP
		e = ae
		f = cG
		g = 0
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	af = Fn2833(m, x, cE)
	a = m.M
	if af == 0 {
		T = x
		U = aP
		goto e
	}
	cJ = 0
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[40])))
	gi = m.Env.PyDict_SetItem(m, gh, cE, af)
	a = m.M
	if !(cJ <= gi) {
		b = x
		d = aP
		e = af
		f = cJ
		g = 0
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	cO = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[69])))
	O = Fn2832(m, gk, c+48, 1)
	a = m.M
	if O == 0 {
		h = 1
		i = 13
		goto a
	}
	cP = 13
	gl = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[68])))
	ag = Fn2833(m, O, cQ)
	a = m.M
	if ag == 0 {
		T = O
		U = cP
		goto e
	}
	cR = 0
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[40])))
	gp = m.Env.PyDict_SetItem(m, gn, cQ, ag)
	a = m.M
	if !(cR <= gp) {
		b = O
		d = cP
		e = ag
		f = cR
		g = 0
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		goto z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cT
	if cT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		goto A
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	cW = 0
	bj = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[43])))
	cX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[57])))
	gr = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[70])))
	j = Fn2834(m, cW, gq, cX, cX, gr)
	a = m.M
	if j == 0 {
		h = 1
		i = 16
		goto a
	}
	aQ = 17
	aq = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[71])))
	gt = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[70])))
	gu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[40])))
	gv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[72])))
	v = Fn2835(m, aq+742720, gs, gt, gu, gv)
	a = m.M
	if v == 0 {
		ak = j
		al = aQ
		am = cW
		goto f
	}
	gw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	bk = 0
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[73])))
	cY = m.Env.PyObject_CallObject(m, gy, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = cY
	if cY == 0 {
		b = j
		d = aQ
		e = v
		f = bk
		g = 0
		goto b
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[68])))
	cZ = Fn2836(m, gA)
	a = m.M
	if cZ == 0 {
		b = j
		d = aQ
		e = v
		f = bk
		g = 0
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(gB)+8)) = cZ
	gC = m.G2
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = gC + 1439
	gD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gE = m.G9
	gF = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[74])))
	if gD != gE {
		goto aL
	}
	gG = m.Env.PyDict_SetItem(m, j, c0, v)
	a = m.M
	c1 = gG
aM:
	c2 = 0
	if c2 <= c1 {
		goto aN
	}
	b = j
	d = aQ
	e = v
	f = c2
	g = 0
	goto b
aL:
	gH = m.Env.PyObject_SetItem(m, j, c0, v)
	a = m.M
	c1 = gH
	goto aM
aN:
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	c5 = 41
	ar = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[75])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[70])))
	gK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[40])))
	gL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[76])))
	z = Fn2835(m, ar+742736, gI, gJ, gK, gL)
	a = m.M
	if z == 0 {
		T = j
		U = c5
		goto e
	}
	gM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	gN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = bl
	c6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c6 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c6 + 1
aO:
	gO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gP = m.G9
	gQ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[78])))
	if gO != gP {
		goto aP
	}
	gR = m.Env.PyDict_SetItem(m, j, c7, z)
	a = m.M
	c8 = gR
aQ:
	c9 = 0
	if c9 <= c8 {
		goto aR
	}
	b = j
	d = c5
	e = z
	f = c9
	g = 0
	goto b
aP:
	gS = m.Env.PyObject_SetItem(m, j, c7, z)
	a = m.M
	c8 = gS
	goto aQ
aR:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	dc = 56
	as = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[79])))
	gU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[70])))
	gV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[40])))
	gW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[80])))
	A = Fn2835(m, as+742752, gT, gU, gV, gW)
	a = m.M
	if A == 0 {
		T = j
		U = dc
		goto e
	}
	gX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	gY = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = bm
	dd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dd {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dd + 1
aS:
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g0 = m.G9
	g1 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[81])))
	if gZ != g0 {
		goto aT
	}
	g2 = m.Env.PyDict_SetItem(m, j, de, A)
	a = m.M
	df = g2
aU:
	dg = 0
	if dg <= df {
		goto aV
	}
	b = j
	d = dc
	e = A
	f = dg
	g = 0
	goto b
aT:
	g3 = m.Env.PyObject_SetItem(m, j, de, A)
	a = m.M
	df = g3
	goto aU
aV:
	dh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dh {
		goto D
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = di
	if di != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	dj = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[43])))
	g5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[57])))
	dk = 16
	g6 = m.G8
	P = Fn2838(m, g6, g5, g4, j)
	a = m.M
	if P == 0 {
		T = j
		U = dk
		goto e
	}
	g7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	dl = 0
	dm = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[40])))
	g9 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[57])))
	ha = m.Env.PyDict_SetItem(m, g8, g9, P)
	a = m.M
	if !(dl <= ha) {
		b = j
		d = dk
		e = P
		f = dl
		g = 0
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[57])))
	ah = Fn2836(m, hc)
	a = m.M
	if ah == 0 {
		h = 1
		i = 67
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	bn = 0
	dr = 67
	o = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if o == bn {
		ak = ah
		al = dr
		am = bn
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		goto G
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dt
	if dt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = du + 1
aW:
	p = Fn2839(m, o)
	a = m.M
	if p == 0 {
		b = o
		d = dr
		e = o
		f = bn
		g = 0
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	s = Fn2840(m, p)
	a = m.M
	if s == 0 {
		V = 67
		W = o
		X = 0
		Y = p
		goto h
	}
	aR = 67
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[58])))
	hd = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[70])))
	l = Fn2834(m, s, p, dy, dy, hd)
	a = m.M
	if l == 0 {
		b = s
		d = aR
		e = o
		f = 0
		g = p
		goto b
	}
	if p == o {
		goto aX
	}
	he = m.G1
	hf = m.Env.PyDict_SetItemString(m, l, he+88431, o)
	a = m.M
	if hf < 0 {
		b = s
		d = aR
		e = o
		f = l
		g = p
		goto b
	}
aX:
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto I
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	at = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[82])))
	hh = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[70])))
	hi = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[40])))
	hj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[83])))
	B = Fn2835(m, at+742768, hg, hh, hi, hj)
	a = m.M
	if B == 0 {
		b = s
		d = 68
		e = 0
		f = l
		g = p
		goto b
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	hl = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bo
	dB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dB {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dB + 1
aY:
	hm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hn = m.G9
	ho = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[78])))
	if hm != hn {
		goto aZ
	}
	hp = m.Env.PyDict_SetItem(m, l, dC, B)
	a = m.M
	dD = hp
a0:
	if 0 <= dD {
		goto a1
	}
	b = s
	d = 68
	e = B
	f = l
	g = p
	goto b
aZ:
	hq = m.Env.PyObject_SetItem(m, l, dC, B)
	a = m.M
	dD = hq
	goto a0
a1:
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	au = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[85])))
	hs = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[70])))
	ht = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[40])))
	hu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[86])))
	C = Fn2835(m, au+742784, hr, hs, ht, hu)
	a = m.M
	if C == 0 {
		b = s
		d = 71
		e = 0
		f = l
		g = p
		goto b
	}
	hv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	hw = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = bp
	dG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dG {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dG + 1
a2:
	hx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hy = m.G9
	hz = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[81])))
	if hx != hy {
		goto a3
	}
	hA = m.Env.PyDict_SetItem(m, l, dH, C)
	a = m.M
	dI = hA
a4:
	if 0 <= dI {
		goto a5
	}
	b = s
	d = 71
	e = C
	f = l
	g = p
	goto b
a3:
	hB = m.Env.PyObject_SetItem(m, l, dH, C)
	a = m.M
	dI = hB
	goto a4
a5:
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto K
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[58])))
	Q = Fn2838(m, s, hD, p, l)
	a = m.M
	if Q == 0 {
		b = s
		d = aR
		e = 0
		f = l
		g = p
		goto b
	}
	hE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	dL = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[40])))
	hG = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[58])))
	hH = m.Env.PyDict_SetItem(m, hF, hG, Q)
	a = m.M
	if hH < 0 {
		b = s
		d = aR
		e = Q
		f = l
		g = p
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto L
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	dU = 0
	bq = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[43])))
	dV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[59])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[70])))
	k = Fn2834(m, dU, hI, dV, dV, hJ)
	a = m.M
	if k == 0 {
		h = 1
		i = 75
		goto a
	}
	av = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[87])))
	hL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
	hM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[40])))
	hN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[88])))
	I = Fn2835(m, av+742800, hK, hL, hM, hN)
	a = m.M
	if I == 0 {
		J = 77
		K = dU
		L = k
		goto g
	}
	hO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hQ = m.G9
	hR = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[74])))
	if hP != hQ {
		goto a6
	}
	hS = m.Env.PyDict_SetItem(m, k, dW, I)
	a = m.M
	dX = hS
a7:
	dY = 0
	if dY <= dX {
		goto a8
	}
	b = I
	d = 77
	e = 0
	f = dY
	g = k
	goto b
a6:
	hT = m.Env.PyObject_SetItem(m, k, dW, I)
	a = m.M
	dX = hT
	goto a7
a8:
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	aw = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[89])))
	hV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[70])))
	hW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[40])))
	hX = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[90])))
	D = Fn2835(m, aw+742816, hU, hV, hW, hX)
	a = m.M
	if D == 0 {
		J = 95
		K = 0
		L = k
		goto g
	}
	hY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	hZ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = br
	d1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = d1 + 1
a9:
	h0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h1 = m.G9
	h2 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[78])))
	if h0 != h1 {
		goto ba
	}
	h3 = m.Env.PyDict_SetItem(m, k, d2, D)
	a = m.M
	d3 = h3
bb:
	d4 = 0
	if d4 <= d3 {
		goto bc
	}
	b = D
	d = 95
	e = 0
	f = d4
	g = k
	goto b
ba:
	h4 = m.Env.PyObject_SetItem(m, k, d2, D)
	a = m.M
	d3 = h4
	goto bb
bc:
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d5 {
		goto Q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if d6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	ax = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[91])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[70])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[40])))
	h8 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[92])))
	E = Fn2835(m, ax+742832, h5, h6, h7, h8)
	a = m.M
	if E == 0 {
		J = 110
		K = 0
		L = k
		goto g
	}
	h9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	ia = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bs
	d7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < d7 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = d7 + 1
bd:
	ib = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ic = m.G9
	id = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[93])))
	if ib != ic {
		goto be
	}
	ie = m.Env.PyDict_SetItem(m, k, d8, E)
	a = m.M
	d9 = ie
bf:
	ea = 0
	if ea <= d9 {
		goto bg
	}
	b = E
	d = 110
	e = 0
	f = ea
	g = k
	goto b
be:
	ig = m.Env.PyObject_SetItem(m, k, d8, E)
	a = m.M
	d9 = ig
	goto bf
bg:
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eb {
		goto R
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ec
	if ec != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	ed = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[43])))
	ii = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[59])))
	ij = m.G8
	R = Fn2838(m, ij, ii, ih, k)
	a = m.M
	if R == 0 {
		J = 75
		K = 0
		L = k
		goto g
	}
	ik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	ee = 0
	ef = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[40])))
	im = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[59])))
	in = m.Env.PyDict_SetItem(m, il, im, R)
	a = m.M
	if !(ee <= in) {
		b = R
		d = 75
		e = 0
		f = ee
		g = k
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto S
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[59])))
	ai = Fn2836(m, ip)
	a = m.M
	if ai == 0 {
		h = 1
		i = 122
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	q = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if q == 0 {
		J = 122
		K = 0
		L = ai
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ek {
		goto U
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = el
	if el != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
U:
	em = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < em {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = em + 1
bh:
	aS = 122
	r = Fn2839(m, q)
	a = m.M
	if r == 0 {
		en = 0
		b = q
		d = aS
		e = en
		f = en
		g = q
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eo {
		goto V
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ep
	if ep != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	t = Fn2840(m, r)
	a = m.M
	if t == 0 {
		ak = q
		al = aS
		am = r
		goto f
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[60])))
	iq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[70])))
	n = Fn2834(m, t, r, er, er, iq)
	a = m.M
	if n == 0 {
		b = q
		d = aS
		e = 0
		f = r
		g = t
		goto b
	}
	if r == q {
		goto bi
	}
	ir = m.G1
	is = m.Env.PyDict_SetItemString(m, n, ir+88431, q)
	a = m.M
	if is < 0 {
		b = q
		d = aS
		e = n
		f = r
		g = t
		goto b
	}
bi:
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	ay = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[94])))
	iu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[70])))
	iv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[40])))
	iw = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[95])))
	F = Fn2835(m, ay+742848, it, iu, iv, iw)
	a = m.M
	if F == 0 {
		V = 123
		W = n
		X = r
		Y = t
		goto h
	}
	ix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	iy = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bt
	eu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eu {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eu + 1
bj:
	iz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iA = m.G9
	iB = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[78])))
	if iz != iA {
		goto bk
	}
	iC = m.Env.PyDict_SetItem(m, n, ev, F)
	a = m.M
	ew = iC
bl:
	if 0 <= ew {
		goto bm
	}
	b = F
	d = 123
	e = n
	f = r
	g = t
	goto b
bk:
	iD = m.Env.PyObject_SetItem(m, n, ev, F)
	a = m.M
	ew = iD
	goto bl
bm:
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ex {
		goto X
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	if ey != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	az = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[96])))
	iF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[70])))
	iG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[40])))
	iH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[97])))
	G = Fn2835(m, az+742864, iE, iF, iG, iH)
	a = m.M
	if G == 0 {
		V = 126
		W = n
		X = r
		Y = t
		goto h
	}
	iI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	iJ = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = bu
	ez = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ez {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ez + 1
bn:
	iK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iL = m.G9
	iM = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[93])))
	if iK != iL {
		goto bo
	}
	iN = m.Env.PyDict_SetItem(m, n, eA, G)
	a = m.M
	eB = iN
bp:
	if 0 <= eB {
		goto bq
	}
	b = G
	d = 126
	e = n
	f = r
	g = t
	goto b
bo:
	iO = m.Env.PyObject_SetItem(m, n, eA, G)
	a = m.M
	eB = iO
	goto bp
bq:
	eC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eC {
		goto Y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eD
	if eD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[60])))
	S = Fn2838(m, t, iQ, r, n)
	a = m.M
	if S == 0 {
		V = 122
		W = n
		X = r
		Y = t
		goto h
	}
	iR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eE = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[40])))
	iT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[60])))
	iU = m.Env.PyDict_SetItem(m, iS, iT, S)
	a = m.M
	if !(0 <= iU) {
		b = S
		d = 122
		e = n
		f = r
		g = t
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto Z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eH {
		goto aa
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eI
	if eI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	eJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eJ {
		goto ab
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eK
	if eK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	eL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eL {
		goto ac
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eM
	if eM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		goto d
	}
	eN = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[40])))
	iW = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[98])))
	iX = m.Env.PyDict_SetItem(m, iV, iW, aj)
	a = m.M
	if !(0 <= iX) {
		aT = 1
		aU = aj
		goto aJ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eO {
		goto c
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eP
	if eP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto c
ah:
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 != 0 {
		goto c
	}
	i6 = m.G1
	i7 = m.G3
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	m.Env.PyErr_SetString(m, i8, i6+41225)
	a = m.M
	goto c
aj:
	e8 = 0
	goto ak
}
func Fn6934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, hq, b, c, hr, hs, cY, ht, hu, hv, hw, hx, hy, hz, hA, b3 int32
	var hB, cZ, c0, hC, bq, hD, br, b4, hE, c1, hF, c2, hG, bs, c3, c4 int32
	var hH, c5, c6, c7, c8, hI, hJ, c9, hK, da, hL, db, hM, dc, dd, hN int32
	var de, df, dg, hO, b5, hP, aW, dh, di, hQ, hR, hS, dj, b6, b7, dk int32
	var dl, dm, dn, do, aX, aY, aZ, a0, dp, dq, dr, ds, dt, du, dv, hT int32
	var b8, hU, b9, ca, hV, dw, dx, dy, H, hW, hX, cb, cc, dz, dA, dB int32
	var dC, aF, a1, dD, dE, cd, hY, dF, dG, dH, dI, aG, hZ, dJ, dK, af int32
	var h0, dL, dM, dN, R, h1, dO, dP, ag, dQ, dR, dS, bt, h2, ah, dT int32
	var h3, bu, ce, dU, dV, dW, dX, a2, aH, dY, dZ, cf, a3, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, h4, h5, v, a4, h, d8, d9, ea, h6, cg, ai int32
	var h7, eb, ch, ec, ci, ed, h8, k, l, n, ee, h9, ef, cj, ia, eg int32
	var ib, ic, aI, id, ie, a5, eh, ei, ej, ek, el, em, en, eo, ig, ck int32
	var ih, a6, ep, eq, ii, ij, ik, cl, il, im, aj, cm, er, es, in, io int32
	var a7, et, ip, cn, iq, a8, eu, ev, ir, is, it, ew, w, aJ, ex, bv int32
	var iu, iv, p, ey, ez, eA, iw, ix, iy, eB, eC, eD, iz, co, bw, eE int32
	var S, iA, iB, cp, cq, eF, eG, eH, eI, aK, eJ, eK, ak, iC, a9, eL int32
	var al, eM, eN, eO, eP, cr, eQ, eR, eS, eT, cs, iD, eU, eV, eW, eX int32
	var eY, iE, eZ, ct, iF, e0, iG, iH, am, T, bx, iI, iJ, aL, ba, e1 int32
	var e2, cu, e3, e4, U, aM, by, bz, iK, iL, iM, iN, iO, V, e5, aN int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, bA, ff, fg, fh, fi, fj, bB int32
	var bC, bD, bE, bF, bG, bH, fk, fl, fm, cv, fn, fo, x, y, z, A int32
	var bI, cw, fp, iP, cx, iQ, bb, fq, fr, iR, iS, iT, cy, an, W, fs int32
	var cz, ft, iU, fu, cA, fv, iV, fw, fx, iW, fy, fz, fA, fB, fC, iX int32
	var iY, aO, cB, fD, iZ, cC, i0, bc, fE, fF, i1, i2, i3, cD, aP, fG int32
	var i4, i5, fH, fI, fJ, fK, fL, X, bJ, fM, fN, i6, fO, fP, fQ, fR int32
	var i7, i8, fS, cE, fT, fU, bK, q, r, s, t, u, bL, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, fV, fW, fX, fY int32
	var fZ, f0, f1, bM, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, f2 int32
	var f3, ao, ap, aq, ar, as, at, au, av, aw, ax, f4, f5, f6, f7, f8 int32
	var I, J, B, K, bo, Y, Z, aa, bN, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, bO, gi, gj, gk, i9, ja, jb, aQ, jc, gl, jd, je, jf, gm int32
	var jg, jh, ji, jj, ay, gn, gp, gq, gr, gs, gt, gu, jk, gv, gw, jl int32
	var jm, jn, C, ab, bp, aR, ac, jo, jp, jq, jr, js, cU, gx, gy, jt int32
	var ju, jv, jw, cV, L, D, N, O, aS, P, gz, bP, gA, gB, gC, gD int32
	var bQ, gE, gF, bR, gG, gH, gI, bS, gJ, gK, gL, bT, gM, gN, gO, bU int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, i, ad, j int32
	var az, o, jx, g2, jy, g3, jz, jA, jB, g4, jC, jD, jE, jF, aA, g5 int32
	var g6, g7, g8, g9, ha, hb, jG, bV, hc, hd, bW, cW, bX, cX, he, aT int32
	var aB, hf, hg, jH, e, f, d, g, bY, hh, hi, ae, aC, E, aD, bZ int32
	var hj, hk, b0, hl, hm, jI, hn, aE, aU, aV, jJ, b1, jK, F, G int32
	var ho, hp, b2 int64
	Q = 0
	hq = m.G0
	b = hq - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hr {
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
	case 6:
		goto aV
	default:
		F = b
		G = Q
	}
c:
	m.G0 = F + 48
	return G
T:
	jK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = jK
	m.Env.PyObject_GC_Track(m, b1)
	a = m.M
	F = b
	G = b1
	goto c
h:
	jJ = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	F = aV
	G = jJ
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(aE)+56)) = -1
	Fn6268(m, aE)
	a = m.M
	aV = aU
	goto h
d:
	bZ = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if bZ == 0 {
		goto o
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hj {
		goto o
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hk
	if hk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if b0 == 0 {
		goto p
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hl {
		goto p
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hm
	if hm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
p:
	jI = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	if jI == 0 {
		aE = ae
		aU = E
		goto f
	}
	Fn6696(m, 1)
	a = m.M
	hn = m.G1
	Fn6255(m, hn+26671, aD, hn+2714)
	a = m.M
	aE = ae
	aU = E
	goto f
a:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bY == 0 {
		ae = e
		aC = f
		E = d
		aD = g
		goto d
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hh {
		ae = e
		aC = f
		E = d
		aD = g
		goto d
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hi
	if hi != 0 {
		ae = e
		aC = f
		E = d
		aD = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	ae = e
	aC = f
	E = d
	aD = g
	goto d
i:
	hf = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB)+44)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < hg {
		aE = aT
		aU = aB
		goto f
	}
	jH = m.G5
	*(*int32)(unsafe.Add(a, uint32(jH))) = hg + 1
	aE = aT
	aU = aB
	goto f
U:
	if 1073741823 < cX {
		aT = bW
		aB = bX
		goto i
	}
	he = cX + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = he
	if he != 0 {
		aT = bW
		aB = bX
		goto i
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	aT = bW
	aB = bX
	goto i
e:
	if o == 0 {
		aT = i
		aB = j
		goto i
	}
	jx = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[99])))
	jy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(jy)+64))
	if g3 != 0 {
		goto aW
	}
	jz = m.Env.PyObject_Call(m, o, g2, int32(0))
	a = m.M
	aA = jz
V:
	g5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g5 {
		goto W
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g6
	if g6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	g7 = 2999
	if aA == 0 {
		e = i
		f = ad
		d = j
		g = g7
		goto a
	}
	g8 = Fn6701(m, i, aA, j+44)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g9 {
		goto X
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ha
	if ha != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
X:
	if g8 == 1 {
		goto aX
	}
	if g8 != 0 {
		e = i
		f = ad
		d = j
		g = g7
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 0
	jG = *(*int32)(unsafe.Add(a, uint32(hb)))
	bW = i
	cW = hb
	bX = j
	cX = jG
	goto U
Y:
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	i = gW
	ad = gX
	j = gY
	az = gZ
	o = g0
	goto e
aY:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bR == 0 {
		goto q
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gG {
		goto q
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gH
	if gH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
q:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gI
	bS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bS == gI {
		goto r
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gJ {
		goto r
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gK
	if gK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
r:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gL
	bT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bT == gL {
		goto s
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gM {
		goto s
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gN
	if gN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
s:
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = bp
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gP
	if bU == gP {
		goto t
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gQ {
		goto t
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gR
	if gR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
t:
	if ab == 0 {
		goto u
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gS {
		goto u
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gT
	if gT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	if ac == 0 {
		i = l0
		ad = l1
		j = b
		az = c
		o = aR
		goto e
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gU {
		i = l0
		ad = l1
		j = b
		az = c
		o = aR
		goto e
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gV
	if gV != 0 {
		i = l0
		ad = l1
		j = b
		az = c
		o = aR
		goto e
	}
	gW = l0
	gX = l1
	gY = b
	gZ = c
	g0 = aR
	g1 = ac
	goto Y
g:
	gz = *(*int32)(unsafe.Add(a, uint32(D)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = aS
	if bP == 0 {
		goto v
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gA {
		goto v
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gB
	if gB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
v:
	if O == 0 {
		goto w
	}
	gC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gC {
		goto w
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gD
	if gD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	bQ = 2999
	if P == 0 {
		e = L
		f = D
		d = N
		g = bQ
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gE {
		e = L
		f = D
		d = N
		g = bQ
		goto a
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gF
	if gF != 0 {
		e = L
		f = D
		d = N
		g = bQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	e = L
	f = D
	d = N
	g = bQ
	goto a
x:
	jo = m.G26
	if C == jo {
		goto Z
	}
	jp = m.G14
	if C == jp {
		goto Z
	}
	jq = m.G5
	if C != jq {
		goto aZ
	}
Z:
	jr = m.G26
	cU = base.B2i32(C == jr)
a0:
	gx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gx {
		goto aa
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gy
	if gy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	if cU < 0 {
		L = l0
		D = l1
		N = b
		O = ab
		aS = bp
		P = ac
		goto g
	}
	if cU != 0 {
		goto aY
	}
	jt = m.Env.PyThreadState_Get(m)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6286(m, jt, ju, jv, jw)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	L = l0
	D = l1
	N = b
	O = ab
	aS = bp
	P = ac
	goto g
j:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bN == 0 {
		goto y
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < f9 {
		goto y
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ga
	if ga != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
y:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gb
	if aa == gb {
		goto z
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gc {
		goto z
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gd
	if gd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if Y == 0 {
		goto A
	}
	ge = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ge {
		goto A
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gf
	if gf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	if Z == 0 {
		goto B
	}
	gg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gg {
		goto B
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gh
	if gh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bO == 0 {
		goto C
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gi {
		goto C
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gj
	if gj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
C:
	gk = m.G1
	Fn6255(m, gk+26645, bo, gk+2714)
	a = m.M
	Fn6697(m, l1, b+36, b+32, b+40)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b))) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jb
	aQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aQ == 0 {
		L = l0
		D = l1
		N = b
		O = I
		aS = J
		P = K
		goto g
	}
	jc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(jc)+64))
	if gl != 0 {
		goto a1
	}
	jd = m.Env.PyObject_Call(m, B, aQ, int32(0))
	a = m.M
	ay = jd
ab:
	gn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gn {
		goto ac
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gp
	if gp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	gq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gq {
		goto ad
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gr
	if gr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ad:
	if ay == 0 {
		L = l0
		D = l1
		N = b
		O = I
		aS = J
		P = K
		goto g
	}
	gs = Fn6701(m, l0, ay, b+44)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gt {
		goto ae
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gu
	if gu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ae:
	if gs == 1 {
		goto a2
	}
	if gs != 0 {
		L = l0
		D = l1
		N = b
		O = I
		aS = J
		P = K
		goto g
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gv
	C = jk
	ab = I
	bp = J
	aR = gv
	ac = K
	goto x
n:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f4
	if ax == f4 {
		goto D
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f5 {
		goto D
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = f6
	if f6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	if at == 0 {
		I = ao
		J = ap
		B = aq
		K = ar
		bo = as
		Y = au
		Z = av
		aa = aw
		goto j
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f7 {
		I = ao
		J = ap
		B = aq
		K = ar
		bo = as
		Y = au
		Z = av
		aa = aw
		goto j
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f8
	if f8 != 0 {
		I = ao
		J = ap
		B = aq
		K = ar
		bo = as
		Y = au
		Z = av
		aa = aw
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	I = ao
	J = ap
	B = aq
	K = ar
	bo = as
	Y = au
	Z = av
	aa = aw
	goto j
E:
	f2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f2 {
		ao = be
		ap = bf
		aq = bg
		ar = bh
		as = bi
		at = bj
		au = bk
		av = bl
		aw = bm
		ax = bn
		goto n
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f3
	if f3 != 0 {
		ao = be
		ap = bf
		aq = bg
		ar = bh
		as = bi
		at = bj
		au = bk
		av = bl
		aw = bm
		ax = bn
		goto n
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	ao = be
	ap = bf
	aq = bg
	ar = bh
	as = bi
	at = bj
	au = bk
	av = bl
	aw = bm
	ax = bn
	goto n
af:
	bM = 0
	bd = fV
	be = fW
	bf = fX
	bg = fY
	bh = fZ
	bi = f0
	bj = bM
	bk = f1
	bl = bM
	bm = bM
	bn = bM
	goto E
F:
	fV = cO
	fW = cP
	fX = cQ
	fY = cR
	fZ = cS
	f0 = cT
	f1 = 0
	goto af
ag:
	cO = a7
	cP = k
	cQ = l
	cR = h
	cS = n
	cT = 3003
	goto F
G:
	cN = 0
	bd = cF
	be = cG
	bf = cH
	bg = cI
	bh = cJ
	bi = cK
	bj = cL
	bk = cM
	bl = cN
	bm = cN
	bn = cN
	goto E
b:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	I = q
	J = r
	B = s
	K = t
	bo = u
	Y = bL
	Z = bL
	aa = bL
	goto j
ah:
	bI = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	cw = 3010
	if bI == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cw
		goto b
	}
	fp = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[100])))
	cx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[101])))
	iQ = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, iP, cx, iQ)
	a = m.M
	if bb == 0 {
		goto a3
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fq + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	an = bb
a5:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	fs = 3010
	if W == 0 {
		cO = an
		cP = x
		cQ = y
		cR = z
		cS = A
		cT = fs
		goto F
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ft {
		fu = cz
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = ft + 1
	iU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fu = iU
a6:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = fu
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fv {
		fw = cA
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fv + 1
	iV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fw = iV
a7:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = fw
	fx = 0
	iW = m.Env.PyDict_SetItem(m, bI, an, W)
	a = m.M
	if fx <= iW {
		goto a8
	}
	cF = an
	cG = x
	cH = y
	cI = z
	cJ = A
	cK = fs
	cL = fx
	cM = 0
	goto G
ai:
	et = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[100])))
	cn = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[102])))
	iq = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, ip, cn, iq)
	a = m.M
	if a8 == 0 {
		goto a9
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eu {
		w = a8
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eu + 1
	w = a8
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ex {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ex + 1
ba:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	p = m.Env.PyObject_VectorcallMethod(m, iv, b, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto ak
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	eA = 3003
	if p == 0 {
		cF = a7
		cG = k
		cH = l
		cI = h
		cJ = n
		cK = eA
		cL = w
		cM = bv
		goto G
	}
	iw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ix = m.G11
	if iw != ix {
		goto al
	}
	iy = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, p)
	a = m.M
	if iy == 0 {
		goto al
	}
	eB = *(*int32)(unsafe.Add(a, uint32(p)))
	if eB <= 1073741823 {
		goto bb
	}
	S = p
H:
	iA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iB = m.G32
	if iA == iB {
		goto bc
	}
	aK = w
	eJ = -2147483648
	eK = b + ea
	ak = 0
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	iC = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9
	if a9 == 0 {
		eU = a7
		eV = aK
		eW = S
		eX = ak
		goto be
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eL {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eL + 1
bf:
	al = m.Env.PyObject_Vectorcall(m, aK, eK, eJ, a9)
	a = m.M
	if ak == 0 {
		goto I
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eM {
		goto I
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eN
	if eN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	eO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eO {
		goto am
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eP
	if eP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
am:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eQ {
		goto an
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = eR
	if eR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eS {
		goto ao
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	if eT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ao:
	if al != 0 {
		goto bg
	}
	cs = 0
	iD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eU = iD
	eV = cs
	eW = cs
	eX = cs
be:
	eY = 0
	bB = eU
	bC = 3003
	bD = eV
	bE = eY
	bF = eY
	bG = eW
	bH = eX
ap:
	if bB == 0 {
		ao = k
		ap = l
		aq = h
		ar = n
		as = bC
		at = bD
		au = bE
		av = bF
		aw = bG
		ax = bH
		goto n
	}
	bd = bB
	be = k
	bf = l
	bg = h
	bh = n
	bi = bC
	bj = bD
	bk = bE
	bl = bF
	bm = bG
	bn = bH
	goto E
k:
	e = l0
	f = l1
	d = b
	g = 2999
	goto a
bh:
	in = m.G4
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	m.Env.PyErr_SetObject(m, io, dK)
	a = m.M
	goto k
l:
	cm = 2999
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		e = l0
		f = l1
		d = b
		g = cm
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	if es != 0 {
		e = l0
		f = l1
		d = b
		g = cm
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = l0
	f = l1
	d = b
	g = cm
	goto a
bi:
	il = m.G4
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	m.Env.PyErr_SetObject(m, im, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aj = R
	goto l
J:
	d8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aq:
	ea = 4
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cg = h6
bj:
	ai = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ai == 0 {
		goto bk
	}
	h7 = m.G5
	if ai != h7 {
		goto bl
	}
bk:
	eb = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if eb != 0 {
		cg = eb
		goto bj
	}
	ch = 0
	k = ch
	l = ch
	n = ch
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ee + 1
bn:
	h9 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[105])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if eg == 0 {
		goto bo
	}
	ib = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, cj, ef)
	a = m.M
	aI = ib
bp:
	if aI != 0 {
		goto bq
	}
	cO = v
	cP = k
	cQ = l
	cR = h
	cS = n
	cT = 3000
	goto F
K:
	hW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hX = m.G32
	if hW == hX {
		goto br
	}
	aF = 0
	a1 = H
	dD = b + 4
	dE = -2147483648
bs:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	hY = Fn6235(m, a1, dD, dE, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hY
	if aF == cd {
		goto L
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dF {
		goto L
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dG
	if dG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	dH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ar:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aG != 0 {
		goto bt
	}
	ae = l0
	aC = l1
	E = b
	aD = 2999
	goto d
aV:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 == 0 {
		goto k
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dx {
		aT = l0
		aB = b
		goto i
	}
	dy = dx + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dy
	bW = l0
	cW = l2
	bX = b
	cX = dy
	goto U
aU:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = b2
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = b2
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = b2
	hV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hV
	if l2 == 0 {
		L = l0
		D = l1
		N = b
		O = b8
		aS = ca
		P = b9
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dw {
		C = l2
		ab = b8
		bp = ca
		aR = dv
		ac = b9
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dw + 1
	C = l2
	ab = b8
	bp = ca
	aR = dv
	ac = b9
	goto x
aT:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hp = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = hp
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = hp
	if l2 != 0 {
		goto bu
	}
	q = aX
	r = a0
	s = aY
	t = aZ
	u = 3011
	goto b
aS:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ho = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ho
	dn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	do = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = ho
	if l2 != 0 {
		x = dl
		y = do
		z = dm
		A = dn
		goto ah
	}
	q = dl
	r = do
	s = dm
	t = dn
	u = 3001
	goto b
aR:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b7
	if l2 == 0 {
		aj = b6
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dk {
		v = l2
		a4 = b7
		h = b6
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dk + 1
	v = l2
	a4 = b7
	h = b6
	goto J
bv:
	de = m.Env.PyDict_New(m)
	a = m.M
	if de != 0 {
		goto bw
	}
	ae = l0
	aC = l1
	E = b
	aD = 2998
	goto d
aQ:
	if l2 != 0 {
		goto bx
	}
	e = l0
	f = l1
	d = b
	g = 2996
	goto a
aP:
	hs = m.G5
	if l2 == hs {
		goto by
	}
	cY = 2990
	if l2 == 0 {
		e = l0
		f = l1
		d = b
		g = cY
		goto a
	}
	ht = m.G1
	hu = m.G16
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	m.Env.PyErr_SetString(m, hv, ht+38789)
	a = m.M
	e = l0
	f = l1
	d = b
	g = cY
	goto a
by:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[106])))
	hz = m.Env.PyObject_GetOptionalAttr(m, hx, hy, b)
	a = m.M
	if hz != 0 {
		goto bz
	}
	hA = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < b3 {
		c0 = b3
		goto bA
	}
	hB = m.G5
	cZ = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(hB))) = cZ
	c0 = cZ
bA:
	hC = m.G5
	br = hC
	b4 = c0
bB:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 1073741823 < b4 {
		goto as
	}
	c1 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = c1
	if c1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
as:
	if br == hE {
		goto bv
	}
	hF = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < c2 {
		goto bC
	}
	hG = m.G5
	*(*int32)(unsafe.Add(a, uint32(hG))) = c2 + 1
bC:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bs == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	hH = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[107])))
	if c5 == 0 {
		goto bD
	}
	c6 = m.G1
	c7 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[107]))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c6+958820+c7<<2)+uint32(_consts[108])))
	m.Env.X_Py_NewReference(m, c8)
	a = m.M
	b1 = c8
	goto T
bz:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	if bq == 0 {
		ae = l0
		aC = l1
		E = b
		aD = 2995
		goto d
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = bq
	b4 = hD
	goto bB
bD:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[109])))
	c9 = m.Env.X_PyObject_GC_New(m, hJ)
	a = m.M
	if c9 != 0 {
		b1 = c9
		goto T
	}
	hK = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < da {
		F = b
		G = Q
		goto c
	}
	hL = m.G5
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = db
	if db != 0 {
		F = b
		G = Q
		goto c
	}
	hM = m.G5
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
	F = b
	G = Q
	goto c
bx:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < dd {
		aE = l0
		aU = b
		goto f
	}
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(hN))) = dd + 1
	aE = l0
	aU = b
	goto f
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = de
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = df
	dg = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[100])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[110])))
	hP = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, hO, b5, hP)
	a = m.M
	if aW == df {
		goto bE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dh {
		H = aW
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dh + 1
	H = aW
	goto K
bE:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bF
	}
	hQ = m.G20
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, di, hR)
	a = m.M
	if hS == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dj = Fn6258(m, b5)
	a = m.M
	if dj != 0 {
		H = dj
		goto K
	}
	goto k
bu:
	if aX == 0 {
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dp {
		goto N
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dq
	if dq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
N:
	if a0 == 0 {
		goto O
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dr {
		goto O
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ds
	if ds != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
O:
	if aZ == 0 {
		i = l0
		ad = l1
		j = b
		az = c
		o = aY
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dt {
		i = l0
		ad = l1
		j = b
		az = c
		o = aY
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = du
	if du == 0 {
		gW = l0
		gX = l1
		gY = b
		gZ = c
		g0 = aY
		g1 = aZ
		goto Y
	}
	i = l0
	ad = l1
	j = b
	az = c
	o = aY
	goto e
br:
	cb = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dz + 1
bG:
	dA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dA + 1
bH:
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dB {
		goto at
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dC
	if dC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	aF = cc
	a1 = cb
	dD = b
	dE = 1
	goto bs
bt:
	hZ = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[111])))
	af = m.Env.X_PyType_Lookup(m, dJ, dK)
	a = m.M
	if af == 0 {
		goto bh
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(h0)+136))
	if dL != 0 {
		goto bI
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		R = af
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM + 1
	R = af
au:
	h1 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[112])))
	ag = m.Env.X_PyType_Lookup(m, dO, dP)
	a = m.M
	if ag == 0 {
		goto bi
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+136))
	if dR != 0 {
		goto bJ
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dS {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dS + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	ah = ag
	dT = dQ
bL:
	h3 = m.G32
	if dT == h3 {
		goto bM
	}
	a2 = ah
	aH = 0
	dY = b + 4
	dZ = -2147483648
bN:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	a3 = Fn6235(m, a2, dY, dZ, cf)
	a = m.M
	if aH == cf {
		goto P
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d0 {
		goto P
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d1
	if d1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	d2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
av:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d4
	if a3 == d4 {
		aj = R
		goto l
	}
	d5 = Fn6701(m, l0, a3, b+44)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	if d5 == 1 {
		goto bO
	}
	if d5 != 0 {
		aj = R
		goto l
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = h4
	a4 = h5
	h = R
	goto J
bI:
	dN = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, af, aG, dJ)
	a = m.M
	if dN == 0 {
		goto k
	}
	R = dN
	goto au
bJ:
	bt = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, ag, aG, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt
	if bt == 0 {
		aj = R
		goto l
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ah = bt
	dT = h2
	goto bL
bM:
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dU {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dU + 1
bP:
	dV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dV {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dV + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	dW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dW {
		goto ax
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dX
	if dX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	a2 = bu
	aH = ce
	dY = b
	dZ = 1
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aG
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aV = b
	goto h
bl:
	ec = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ec {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ec + 1
bR:
	ci = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ed {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ed + 1
bS:
	h8 = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	k = ci
	l = ai
	n = h8
	goto bm
bo:
	ic = m.Env.PyObject_GetAttr(m, cj, ef)
	a = m.M
	aI = ic
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	a5 = m.Env.PyObject_VectorcallMethod(m, ie, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ay:
	ej = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ej {
		goto az
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ek
	if ek != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	if a5 == 0 {
		q = k
		r = l
		s = h
		t = n
		u = 3000
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < el {
		goto aA
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = em
	if em != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aA:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = en
	eo = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[100])))
	ck = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[114])))
	ih = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, ig, ck, ih)
	a = m.M
	if a6 == en {
		goto bT
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ep {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ep + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a6
	a7 = a6
	goto ai
bT:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto aB
	}
	ii = m.G20
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, eq, ij)
	a = m.M
	if ik != 0 {
		goto bV
	}
	q = k
	r = l
	s = h
	t = n
	u = 3001
	goto b
aB:
	cl = Fn6258(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	if cl != 0 {
		a7 = cl
		goto ai
	}
	q = k
	r = l
	s = h
	t = n
	u = 3001
	goto b
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
a9:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto bW
	}
	ir = m.G20
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, ev, is)
	a = m.M
	if it == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ew = Fn6258(m, cn)
	a = m.M
	if ew == 0 {
		goto ag
	}
	w = ew
	goto aj
aC:
	if 1073741823 < co {
		S = bw
		goto H
	}
	eE = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eE
	if eE != 0 {
		S = bw
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	S = bw
	goto H
al:
	eD = m.Env.PySequence_List(m, p)
	a = m.M
	if eD == 0 {
		cF = a7
		cG = k
		cH = l
		cI = h
		cJ = n
		cK = eA
		cL = w
		cM = bv
		goto G
	}
	iz = *(*int32)(unsafe.Add(a, uint32(p)))
	co = iz
	bw = eD
	goto aC
bb:
	eC = eB + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eC
	co = eC
	bw = p
	goto aC
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eF {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eF + 1
bX:
	eG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eG {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eG + 1
bY:
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto aD
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	aK = cp
	eJ = 1
	eK = b
	ak = cq
	goto bd
bZ:
	fk = Fn6701(m, l0, aN, b+44)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fl {
		goto aE
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fm
	if fm != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if fk == 1 {
		goto b0
	}
	if fk == 0 {
		goto b1
	}
	q = k
	r = l
	s = h
	t = n
	u = 3001
	goto b
bg:
	iE = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[115])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if e0 == 0 {
		goto b2
	}
	iG = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, ct, eZ)
	a = m.M
	am = iG
b3:
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if am != 0 {
		goto b4
	}
	bx = 0
	bB = T
	bC = 3004
	bD = bx
	bE = al
	bF = bx
	bG = bx
	bH = bx
	goto ap
b2:
	iH = m.Env.PyObject_GetAttr(m, ct, eZ)
	a = m.M
	am = iH
	goto b3
b4:
	iI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	iJ = m.G32
	if iI == iJ {
		goto b5
	}
	U = T
	aM = 0
	by = b | ea
	bz = -2147483648
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	iK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iK
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	iL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iN = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iM
	iO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	if V != 0 {
		goto b6
	}
	ff = U
	fg = am
	fh = al
	fi = aM
b7:
	fj = 0
	bB = ff
	bC = 3001
	bD = fg
	bE = fh
	bF = fi
	bG = fj
	bH = fj
	goto ap
b5:
	aL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e1 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = e1 + 1
b8:
	e2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e2 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e2 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	cu = 1
	e3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e3 {
		U = aL
		aM = ba
		by = b
		bz = cu
		goto Q
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e4
	if e4 != 0 {
		U = aL
		aM = ba
		by = b
		bz = cu
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	U = aL
	aM = ba
	by = b
	bz = cu
	goto Q
b6:
	e5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e5 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = e5 + 1
ca:
	aN = m.Env.PyObject_Vectorcall(m, U, by, bz, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	Fn6160(m, aM)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e6 {
		goto aF
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e7
	if e7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aF:
	e8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e8 {
		goto aG
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e9
	if e9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aG:
	fa = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fa {
		goto aH
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fb
	if fb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aH:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fd {
		goto aI
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fe
	if fe != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bA
	if aN != 0 {
		goto bZ
	}
	ff = fc
	fg = bA
	fh = bA
	fi = bA
	goto b7
b1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fn = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fn {
		goto aJ
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fo
	if fo != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	x = k
	y = l
	z = h
	A = n
	goto ah
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aV = b
	goto h
a3:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto cb
	}
	iR = m.G20
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, fr, iS)
	a = m.M
	if iT == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cw
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	cy = Fn6258(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cy
	if cy == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cw
		goto b
	}
	an = cy
	goto a5
a8:
	fy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aK:
	fA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bI
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fC
	iX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+8))
	if iY == fC {
		goto cc
	}
	aO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	cB = 3011
	if aO == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cB
		goto b
	}
	fD = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[100])))
	cC = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[117])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, iZ, cC, i0)
	a = m.M
	if bc == 0 {
		goto cd
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fE + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	aP = bc
cf:
	fG = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i5 = m.Env.PyDict_SetItem(m, aO, aP, i4)
	a = m.M
	if fG <= i5 {
		goto cg
	}
	fV = aP
	fW = x
	fX = y
	fY = z
	fZ = A
	f0 = 3011
	f1 = fG
	goto af
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bJ == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fM {
		goto R
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fN
	if fN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	i6 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[107])))
	if fO == 0 {
		goto ch
	}
	fP = m.G1
	fQ = fO + -1
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[107]))) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(fP+958820+fQ<<2)+uint32(_consts[108])))
	m.Env.X_Py_NewReference(m, fR)
	a = m.M
	bK = fR
ci:
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = X
	m.Env.PyObject_GC_Track(m, bK)
	a = m.M
	F = b
	G = bK
	goto c
cc:
	fJ = m.G5
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < fK {
		X = fJ
		goto m
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = fK + 1
	X = fL
	goto m
cd:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto aM
	}
	i1 = m.G20
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_GivenExceptionMatches(m, fF, i2)
	a = m.M
	if i3 != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	q = x
	r = y
	s = z
	t = A
	u = cB
	goto b
aM:
	cD = Fn6258(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cD
	if cD == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cB
		goto b
	}
	aP = cD
	goto cf
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cg:
	fH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fH {
		X = aO
		goto m
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fI
	if fI != 0 {
		X = aO
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	X = aO
	goto m
ch:
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[109])))
	fS = m.Env.X_PyObject_GC_New(m, i8)
	a = m.M
	if fS != 0 {
		bK = fS
		goto ci
	}
	cE = 0
	fT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fT {
		F = b
		G = cE
		goto c
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fU
	if fU != 0 {
		F = b
		G = cE
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = b
	G = cE
	goto c
a1:
	je = m.G1
	jf = m.Env.Py_EnterRecursiveCall(m, je+14034)
	a = m.M
	if jf != 0 {
		goto aN
	}
	gm = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, B, aQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gm != 0 {
		ay = gm
		goto ab
	}
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg != 0 {
		goto aN
	}
	jh = m.G1
	ji = m.G24
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	m.Env.PyErr_SetString(m, jj, jh+53150)
	a = m.M
aN:
	ay = 0
	goto ab
a2:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gw
	jl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jl
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	jm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jm
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gw
	jn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jn
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	aV = b
	goto h
aZ:
	js = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	cU = js
	goto a0
aW:
	jA = m.G1
	jB = m.Env.Py_EnterRecursiveCall(m, jA+14034)
	a = m.M
	if jB != 0 {
		goto aO
	}
	g4 = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, o, g2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g4 != 0 {
		aA = g4
		goto V
	}
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC != 0 {
		goto aO
	}
	jD = m.G1
	jE = m.G24
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	m.Env.PyErr_SetString(m, jF, jD+53150)
	a = m.M
aO:
	aA = 0
	goto V
aX:
	*(*int64)(unsafe.Add(a, uint32(az)+28)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bV == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hc {
		goto S
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hd
	if hd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 6
	aV = j
	goto h
}
func Fn8370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, fv, b, c, fw, fx, by, fy, fz, fA, fB, a2, y, fC, bz, U int32
	var bA, aj, bB, fD, bC, a3, a4, fE, p, bD, fF, fG, fH, bE, l, bF int32
	var fI, fJ, fK, F, bG, fL, fM, fN, fO, fP, fQ, bH, bI, fR, fS, ak int32
	var fT, bJ, fU, bK, fV, fW, G, fX, fY, fZ, bL, bM, f0, f1, al, f2 int32
	var bN, f3, bO, f4, f5, H, f6, f7, bP, f8, f9, P, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, a5, b0, b1, am, b2, b3, b4, ga, gb, V int32
	var b5, b6, an, b7, b8, ao, b9, ca, a6, gc, gd, ge, gf, cb, cc, cd int32
	var ce, cf, ap, cg, ch, ci, cj, gg, aq, I, z, gh, ck, gi, gj, gk int32
	var gl, gm, a7, cl, cm, a8, gn, cn, a9, co, gp, gq, ba, cp, bb, cq int32
	var gr, J, cr, gs, gt, gu, cs, ar, gv, gw, q, ct, cu, W, gx, gy int32
	var gz, gA, cv, cw, cx, cy, gB, K, cz, gC, gD, gE, cA, cB, gF, gG int32
	var r, cC, cD, gH, gI, gJ, gK, cE, cF, cG, cH, cI, gL, cJ, gM, bc int32
	var gN, cK, gO, gP, f, L, bd, gQ, cL, cM, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, g1, as, g2, be, at, cN, d, N, bf, g3, cO, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, X, e, cP, cQ, cR int32
	var Y, hg, hh, bg, cS, cT, cU, cV, cW, cX, bh, hi, n, O, cY, cZ int32
	var hj, au, av, bi, s, bj, c0, hk, c1, c2, bk, hl, Z, bl, c3, hm int32
	var c4, c5, hn, c6, aw, ax, bm, c7, ho, c8, c9, hp, da, hq, hr, hs int32
	var db, dc, dd, de, df, dg, dh, ay, di, dj, bn, dk, g, o, h, Q int32
	var az, dl, dm, dn, do, dp, t, bo, ht, dq, dr, bp, ds, aa, dt, bq int32
	var du, ab, ac, dv, br, dw, dx, dy, dz, aA, dA, dB, dC, dD, dE, dF int32
	var R, aB, aC, hu, hv, aD, dG, dH, dI, dJ, dK, dL, bs, ad, A, dM int32
	var aE, hw, aF, aG, dN, dO, dP, dQ, dR, dS, i, aH, aI, dT, dU, dV int32
	var aJ, dW, dX, dY, aK, dZ, d0, d1, u, bt, hx, d2, d3, d4, bu, d5 int32
	var ae, d6, bv, d7, v, bw, w, hy, hz, B, d8, d9, hA, hB, af, ea int32
	var eb, ec, ed, hC, hD, C, ee, ef, hE, hF, ag, eg, eh, ei, ej, ek int32
	var aL, el, em, en, eo, ep, eq, er, S, aM, aN, hG, hH, aO, es, et int32
	var eu, ev, ew, ex, ey, ez, hI, hJ, hK, hL, T, eA, aP, eB, eC, eD int32
	var eE, eF, eG, aQ, eH, eI, aR, eJ, eK, aS, eL, eM, bx, eN, eO, eP int32
	var aT, eQ, eR, eS, aU, eT, eU, eV, aV, eW, eX, eY, aW, hM, eZ, aX int32
	var aY, e0, e1, e2, e3, e4, e5, e6, hN, D, e7, hO, hP, hQ, e8, e9 int32
	var hR, hS, ah, fa, fb, fc, fd, hT, E, fe, hU, hV, hW, ff, fg, hX int32
	var hY, ai, fh, fi, fj, fk, fl, fm, hZ, j, k, aZ, fn, fo, a0, fp int32
	var fq, a1, fr, fs, h0, ft, h1, fu int32
	_, _, _, _, _, _, _, _, _ = fH, gf, gu, gE, hv, hH, hL, hQ, hW
	x = 0
	fv = m.G0
	b = fv - 176
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fw {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
		fu = x
	}
aV:
	m.G0 = b + 176
	return fu
af:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fu = h1
	goto aV
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8170(m, l0)
	a = m.M
	goto af
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aZ == 0 {
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fn {
		goto l
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fo
	if fo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 == 0 {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fp {
		goto m
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fq
	if fq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a1 == 0 {
		goto n
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fr {
		goto n
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fs
	if fs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
n:
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if h0 == 0 {
		goto g
	}
	ft = m.G1
	Fn8350(m)
	a = m.M
	Fn8159(m, ft+50504, k, ft+1010)
	a = m.M
	goto g
d:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(hN)+24))
	if D != 0 {
		goto aW
	}
	e7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e7 + 4489
	hO = m.G17
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, e7+67398, b+32)
	a = m.M
	j = l1
	k = 217
	goto a
ag:
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	goto d
e:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ap == cf {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gg = m.G20
	aq = 212
	if cj == ci {
		ad = l1
		A = aq
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	z = *(*int32)(unsafe.Add(a, uint32(gg)))
	if I == z {
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(gh)+84))
	if ck&67108864 == 0 {
		goto aX
	}
	gi = Fn8334(m, I, z)
	a = m.M
	ba = gi
ah:
	if ba == 0 {
		ad = l1
		A = aq
		goto h
	}
p:
	cp = m.G1
	Fn8159(m, cp+50472, 212, cp+1010)
	a = m.M
	Fn8335(m, l1, b+156, b+148, b+152)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cq {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cq + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	gr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(gr)+16))
	if J != 0 {
		goto aZ
	}
	cr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr + 4667
	gs = m.G17
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, cr+67398, b+16)
	a = m.M
	bn = 214
ai:
	dk = 0
	g = dk
	o = bn
	h = dk
b:
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	if h == az {
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		goto q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto r
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	t = *(*int32)(unsafe.Add(a, uint32(dp)))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(dp))) = bo
	if t == bo {
		goto a0
	}
	ht = m.G5
	if t != ht {
		goto a1
	}
a0:
	if t == 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	du = 0
	ab = du
	ac = du
	dv = bo
a2:
	Fn8335(m, Q, b+144, b+140, b+136)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = dx
	if dx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aj:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dv
	if aA == dy {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dA {
		goto t
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dB
	if dB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if ac == 0 {
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto u
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	if ab == 0 {
		goto v
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dE {
		goto v
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dF
	if dF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	R = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aC == 0 {
		goto ak
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if hu == R {
		goto ak
	}
	hv = m.Env.PyException_SetTraceback(m, aC, R)
	a = m.M
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = aC
	if aD == 0 {
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dH
	if dH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	if aB == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	ad = Q
	A = o
h:
	dM = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(dM)))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(dM))) = hw
	aF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aE == 0 {
		goto z
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		goto z
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dO
	if dO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
z:
	if aG == 0 {
		goto A
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		goto A
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
A:
	if aF == 0 {
		goto B
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dR {
		goto B
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dS
	if dS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aI == aH {
		goto C
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dT {
		goto C
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dU
	if dU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dV
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aJ == dV {
		goto D
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dW {
		goto D
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dX
	if dX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dY
	aK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aK == dY {
		goto E
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dZ {
		goto E
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d0
	if d0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
E:
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	u = *(*int32)(unsafe.Add(a, uint32(d1)))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(d1))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	if u == bt {
		goto a3
	}
	hx = m.G5
	if u != hx {
		goto a4
	}
a3:
	d2 = 0
	if u == d2 {
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto F
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	d7 = 0
	v = d7
	bw = d2
	w = d7
a5:
	Fn8335(m, i, b+160, b+164, b+168)
	a = m.M
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(hz)+24))
	if B != 0 {
		goto a6
	}
	ey = hy + 4489
	ez = 217
a7:
	*(*int32)(unsafe.Add(a, uint32(b))) = ey
	hI = m.G1
	hJ = m.G17
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, hI+67398, b)
	a = m.M
	T = ez
al:
	eA = *(*int32)(unsafe.Add(a, uint32(i)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bw
	if aP == 0 {
		goto G
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto G
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eC
	if eC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	if w == 0 {
		goto H
	}
	eD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eD {
		goto H
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eE
	if eE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if v == 0 {
		goto I
	}
	eF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eF {
		goto I
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eG
	if eG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aQ == 0 {
		goto J
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eH {
		goto J
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eI
	if eI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aR == 0 {
		goto K
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eJ {
		goto K
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eK
	if eK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
K:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aS == 0 {
		j = i
		k = T
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eL {
		j = i
		k = T
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eM
	if eM != 0 {
		j = i
		k = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	j = i
	k = T
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto am
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	if l == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	gc = m.G1
	gd = m.G17
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+67398, b+96)
	a = m.M
	goto c
an:
	if V == 0 {
		goto M
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	an = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if an == 0 {
		goto N
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao == 0 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b9 {
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ca
	if ca != 0 {
		goto d
	}
	e6 = ao
	goto ag
O:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto e
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	ga = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ga
	if l2 != 0 {
		V = b4
		goto an
	}
	goto O
aT:
	fx = m.G5
	if l2 == fx {
		goto a8
	}
	by = 209
	if l2 == 0 {
		j = l1
		k = by
		goto a
	}
	fy = m.G1
	fz = m.G16
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.Env.PyErr_SetString(m, fA, fy+67988)
	a = m.M
	j = l1
	k = by
	goto a
a8:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a2 = fB
a9:
	y = *(*int32)(unsafe.Add(a, uint32(a2)))
	if y == 0 {
		goto ba
	}
	fC = m.G5
	if y != fC {
		goto bb
	}
ba:
	bz = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if bz != 0 {
		a2 = bz
		goto a9
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	bC = U
	a3 = U
	a4 = U
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a4
	fE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(fE)+28))
	if p != 0 {
		goto bd
	}
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD + 59139
	fF = m.G17
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, bD+67398, b+80)
	a = m.M
	goto O
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bA + 1
be:
	aj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB + 1
bf:
	fD = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	bC = y
	a3 = aj
	a4 = fD
	goto bc
bd:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bE + 1
bg:
	l = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	if l == 0 {
		goto c
	}
	bF = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[118])))
	fJ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[119])))
	fK = m.Env.PyDict_SetItem(m, l, fI, fJ)
	a = m.M
	if fK < 0 {
		goto c
	}
	F = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	if F == 0 {
		goto c
	}
	bG = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[120])))
	fM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[121])))
	fN = m.Env.PyDict_SetItem(m, F, fL, fM)
	a = m.M
	if fN < 0 {
		goto c
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[122])))
	fQ = m.Env.PyDict_SetItem(m, l, fP, F)
	a = m.M
	if fQ < 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto ao
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(fS)+28))
	if ak == 0 {
		a6 = fR + 59139
		goto L
	}
	fT = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[123])))
	fU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if bK == 0 {
		goto bh
	}
	fV = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, ak, bJ)
	a = m.M
	G = fV
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = G
	if G == 0 {
		goto c
	}
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[123])))
	fZ = m.Env.PyDict_SetItem(m, l, fY, G)
	a = m.M
	if fZ < 0 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bL {
		goto ap
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bM
	if bM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f1)+16))
	if al != 0 {
		goto bj
	}
	a6 = f0 + 4667
	goto L
bh:
	fW = m.Env.PyObject_GetAttr(m, ak, bJ)
	a = m.M
	G = fW
	goto bi
bj:
	f2 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[124])))
	f3 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if bO == 0 {
		goto bk
	}
	f4 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, al, bN)
	a = m.M
	H = f4
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	if H == 0 {
		goto c
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(f7)+32))
	if bP != 0 {
		goto bm
	}
	a6 = f6 + 75213
	goto L
bk:
	f5 = m.Env.PyObject_GetAttr(m, al, bN)
	a = m.M
	H = f5
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	P = m.Env.PyObject_VectorcallMethod(m, f9, b+112, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = P
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto aq
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto ar
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		goto as
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	if P == bW {
		goto O
	}
	bX = Fn8349(m, l0, P, b+172)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto at
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if bX == 1 {
		goto bn
	}
	if bX != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	b0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b0 {
		goto au
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = b1
	if b1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	V = a3
	goto an
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto af
f:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eN {
		goto av
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eO
	if eO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
av:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eP
	aT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aT == eP {
		goto Q
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eQ {
		goto Q
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eR
	if eR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	aU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aU == eS {
		goto R
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eT {
		goto R
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eU
	if eU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
R:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eV
	aV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aV == eV {
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto S
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
S:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(eY)))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(eY))) = hM
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eZ
	aX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aW == eZ {
		goto T
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e0 {
		goto T
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e1
	if e1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
T:
	if aY == 0 {
		goto U
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e2 {
		goto U
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e3
	if e3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
U:
	if aX == 0 {
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e4 {
		goto d
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e5
	if e5 != 0 {
		goto d
	}
	e6 = aX
	goto ag
aX:
	gj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+84))
	if -1 < gk {
		goto i
	}
	if -1 < ck {
		goto i
	}
	gl = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if gl&1073741824 == 0 {
		goto i
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if gm&64 == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if a7 == 0 {
		goto bo
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if cl < 1 {
		ad = l1
		A = aq
		goto h
	}
	cm = cl
	a8 = a7 + 16
bp:
	gn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if gn == z {
		goto p
	}
	cn = cm + -1
	if cn == 0 {
		ad = l1
		A = aq
		goto h
	}
	cm = cn
	a8 = a8 + 4
	goto bp
i:
	gq = m.Env.PyErr_GivenExceptionMatches(m, I, z)
	a = m.M
	ba = gq
	goto ah
bo:
	a9 = I
bq:
	if a9 == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if co != z {
		a9 = co
		goto bq
	}
	goto p
br:
	gp = m.G23
	ba = base.B2i32(z == gp)
	goto ah
aZ:
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cs {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cs + 1
bs:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	q = m.Env.PyObject_VectorcallMethod(m, gw, b+112, int32(-2147483647), ar)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ct {
		goto aw
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cu
	if cu != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aw:
	W = 214
	if q == 0 {
		g = 0
		o = W
		h = ar
		goto b
	}
	gx = m.G26
	if q == gx {
		goto ax
	}
	gy = m.G14
	if q == gy {
		goto ax
	}
	gz = m.G5
	if q != gz {
		goto bt
	}
ax:
	gA = m.G26
	cw = base.B2i32(q == gA)
bu:
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto ay
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ay:
	if cw == 0 {
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(gB)+24))
	if K != 0 {
		goto bv
	}
	cz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz + 4489
	gC = m.G17
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, cz+67398, b+64)
	a = m.M
	g = 0
	o = W
	h = ar
	goto b
bt:
	cv = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cv {
		cw = cv
		goto bu
	}
	g = q
	o = W
	h = 0
	goto b
bv:
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cA + 1
bw:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cB
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	r = m.Env.PyObject_VectorcallMethod(m, gG, b+112, int32(-2147483647), cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cC {
		goto az
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cD
	if cD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
az:
	if r == 0 {
		bn = W
		goto ai
	}
	gH = m.G26
	if r == gH {
		goto aA
	}
	gI = m.G14
	if r == gI {
		goto aA
	}
	gJ = m.G5
	if r != gJ {
		goto bx
	}
aA:
	gK = m.G26
	cG = base.B2i32(r == gK)
by:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto aB
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	if cG != 0 {
		goto f
	}
	gL = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[128])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if cK == 0 {
		goto bz
	}
	gO = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, bc, cJ)
	a = m.M
	f = gO
bA:
	L = 215
	if f == 0 {
		bn = L
		goto ai
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gQ = m.G33
	if bd != gQ {
		goto bB
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if cL <= 1073741823 {
		goto bC
	}
	d = f
V:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g3 = m.G33
	if bf != g3 {
		goto bD
	}
	cO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cO {
		e = N
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cO + 1
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = g4
W:
	if X != 0 {
		e = X
		goto aC
	}
	g = 0
	o = L
	h = d
	goto b
bx:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cF < cE {
		g = r
		o = W
		h = cE
		goto b
	}
	cG = cF
	goto by
bz:
	gP = m.Env.PyObject_GetAttr(m, bc, cJ)
	a = m.M
	f = gP
	goto bA
aD:
	if 1073741823 < be {
		d = at
		goto V
	}
	cN = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		d = at
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = at
	goto V
bB:
	gR = m.G27
	if bd != gR {
		goto bE
	}
	gS = m.G27
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+44))
	gU = m.T0[gT].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	as = gU
aE:
	if as != 0 {
		goto bF
	}
	g = f
	o = L
	h = 0
	goto b
bC:
	cM = cL + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	be = cM
	at = f
	goto aD
bE:
	gV = m.G25
	if bd == gV {
		gW = m.G25
		gX = *(*int32)(unsafe.Add(a, uint32(gW)+44))
		gY = m.T0[gX].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		as = gY
		goto aE
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[129])))
	g1 = m.Env.PyObject_Format(m, f, g0)
	a = m.M
	as = g1
	goto aE
bF:
	g2 = *(*int32)(unsafe.Add(a, uint32(f)))
	be = g2
	at = as
	goto aD
aC:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[130])))
	hg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = 2
	cS = hg + hh + bg
	cT = 25
	cU = 31
	cV = 7
	cW = cQ<<(uint(cT)%32)>>(uint(cU)%32) + int32(uint32(cQ)>>(uint(bg)%32))&cV | (cP<<(uint(cT)%32)>>(uint(cU)%32) + int32(uint32(cP)>>(uint(bg)%32))&cV)
	cX = 4
	if cW < cX {
		goto bG
	}
	bh = cX
bH:
	hi = *(*int32)(unsafe.Add(a, uint32(cR+456160+bh<<2)))
	n = m.Env.PyUnicode_New(m, cS, hi)
	a = m.M
	if n == 0 {
		g = e
		o = L
		h = d
		goto b
	}
	O = bh >> 1
	cY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cY&32 == 0 {
		goto bI
	}
	if cY&64 != 0 {
		goto bJ
	}
	cZ = 28
bK:
	au = n + cZ
bL:
	av = int32(base.Ui32(int32(2147483647)) >> (uint(O) % 32))
	if av < cS {
		goto j
	}
	bi = int32(1) << (uint(O) % 32)
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		goto X
	}
	if av < s {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bj&32 == 0 {
		goto bM
	}
	if bj&64 != 0 {
		goto bN
	}
	c0 = 28
bO:
	c1 = d + c0
bP:
	if int32(uint32(bj)>>2)&7 != bi {
		goto bQ
	}
	c2 = s << (uint(O) % 32)
	if c2 == 0 {
		goto X
	}
	base.MemoryCopy(m, au, c1, c2)
X:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z == 0 {
		aw = s
		goto aF
	}
	if av-Z < s {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if bl&32 == 0 {
		goto bR
	}
	if bl&64 != 0 {
		goto bS
	}
	c3 = 28
bT:
	c4 = Y + c3
bU:
	if int32(uint32(bl)>>2)&7 == bi {
		goto bV
	}
	c5 = 0
	hn = m.Env.PyUnicode_CopyCharacters(m, n, s, Y, c5, Z)
	a = m.M
	if c5 <= hn {
		goto Y
	}
Z:
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		g = e
		o = L
		h = d
		goto b
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dc
	if dc != 0 {
		g = e
		o = L
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = e
	o = L
	h = d
	goto b
bD:
	g5 = m.G27
	if bf == g5 {
		g6 = m.G27
		g7 = *(*int32)(unsafe.Add(a, uint32(g6)+44))
		g8 = m.T0[g7].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		X = g8
		goto W
	}
	g9 = m.G25
	if bf == g9 {
		ha = m.G25
		hb = *(*int32)(unsafe.Add(a, uint32(ha)+44))
		hc = m.T0[hb].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		X = hc
		goto W
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[129])))
	hf = m.Env.PyObject_Format(m, N, he)
	a = m.M
	X = hf
	goto W
bG:
	bh = cW
	goto bH
bI:
	hj = *(*int32)(unsafe.Add(a, uint32(n)+28))
	au = hj
	goto bL
bJ:
	cZ = 20
	goto bK
k:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto aG
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		goto aH
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dg
	if dg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aH:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = n
	if ay == 0 {
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < di {
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dj
	if dj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
j:
	hq = m.G1
	hr = m.G40
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.Env.PyErr_SetString(m, hs, hq+58617)
	a = m.M
	goto Z
bM:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c1 = hk
	goto bP
bN:
	c0 = 20
	goto bO
bQ:
	bk = 0
	hl = m.Env.PyUnicode_CopyCharacters(m, n, bk, d, bk, s)
	a = m.M
	if hl < bk {
		goto Z
	}
	goto X
aF:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax == 0 {
		goto k
	}
	if av-ax < aw {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bm&32 == 0 {
		goto bW
	}
	if bm&64 != 0 {
		goto bX
	}
	c7 = 28
bY:
	c8 = e + c7
bZ:
	if int32(uint32(bm)>>2)&7 == bi {
		goto b0
	}
	c9 = 0
	hp = m.Env.PyUnicode_CopyCharacters(m, n, aw, e, c9, ax)
	a = m.M
	if hp < c9 {
		goto Z
	}
	goto k
bR:
	hm = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	c4 = hm
	goto bU
bS:
	c3 = 20
	goto bT
Y:
	aw = Z + s
	goto aF
bV:
	c6 = Z << (uint(O) % 32)
	if c6 == 0 {
		goto Y
	}
	base.MemoryCopy(m, int32(int64(au)+int64(s<<(uint(O)%32))), c4, c6)
	goto Y
bW:
	ho = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c8 = ho
	goto bZ
bX:
	c7 = 20
	goto bY
b0:
	da = ax << (uint(O) % 32)
	if da == 0 {
		goto k
	}
	base.MemoryCopy(m, int32(int64(au)+int64(aw<<(uint(O)%32))), c8, da)
	goto k
a1:
	bp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ds {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ds + 1
b1:
	aa = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aa != 0 {
		goto b2
	}
	bq = 0
aI:
	ab = bq
	ac = bp
	dv = t
	goto a2
b2:
	dt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dt {
		bq = aa
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dt + 1
	bq = aa
	goto aI
a4:
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d5 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d5 + 1
b3:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ae != 0 {
		goto b4
	}
	bv = 0
aJ:
	v = bv
	bw = u
	w = bu
	goto a5
b4:
	d6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d6 {
		bv = ae
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = d6 + 1
	bv = ae
	goto aJ
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d8 + 1
b5:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d9
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	af = m.Env.PyObject_VectorcallMethod(m, hB, b+112, int32(-2147483647), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = af
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ea {
		goto aK
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eb
	if eb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if af == 0 {
		T = 217
		goto al
	}
	ec = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ec {
		goto aL
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ed
	if ed != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	if C == 0 {
		ey = hC + 78576
		ez = 218
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	ee = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ee {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ee + 1
b6:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ef
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	ag = m.Env.PyObject_VectorcallMethod(m, hF, b+112, int32(-2147483647), ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	eg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eg {
		goto aM
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eh
	if eh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if ag == 0 {
		T = 218
		goto al
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ei {
		goto aN
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ej
	if ej != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aN:
	ek = *(*int32)(unsafe.Add(a, uint32(i)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bw
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = el
	if aL == el {
		goto aa
	}
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto aa
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = en
	if en != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aa:
	if w == 0 {
		goto ab
	}
	eo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eo {
		goto ab
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ep
	if ep != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	if v == 0 {
		goto ac
	}
	eq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eq {
		goto ac
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = er
	if er != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	S = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aN == 0 {
		goto aO
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if hG == S {
		goto aO
	}
	hH = m.Env.PyException_SetTraceback(m, aN, S)
	a = m.M
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aN
	if aO == 0 {
		goto ad
	}
	es = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < es {
		goto ad
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = et
	if et != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ad:
	if aM == 0 {
		goto ae
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eu {
		goto ae
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ev
	if ev != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ae:
	if S == 0 {
		j = i
		k = A
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ew {
		j = i
		k = A
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ex
	if ex != 0 {
		j = i
		k = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	j = i
	k = A
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = D
	e8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e8 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = e8 + 1
b7:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e9
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	ah = m.Env.PyObject_VectorcallMethod(m, hS, b+112, int32(-2147483647), e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	fa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fa {
		goto aP
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fb
	if fb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if ah == 0 {
		j = l1
		k = 217
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fc {
		goto aQ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fd
	if fd != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	if E == 0 {
		fe = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = fe + 78576
		hU = m.G17
		hV = *(*int32)(unsafe.Add(a, uint32(hU)))
		hW = m.Env.PyErr_Format(m, hV, fe+67398, b+48)
		a = m.M
		j = l1
		k = 218
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	ff = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ff {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ff + 1
b8:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fg
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	ai = m.Env.PyObject_VectorcallMethod(m, hY, b+112, int32(-2147483647), fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ai
	fh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fh {
		goto aR
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fi
	if fi != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if ai == 0 {
		j = l1
		k = 218
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fj {
		goto aS
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fk
	if fk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aS:
	fl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < fm {
		goto g
	}
	hZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hZ))) = fm + 1
	goto g
}
func Fn12090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g6, b, c5, g7, ba, c6, bZ, c7, b0, c8, g8, g9, b1, c9, b2, da int32
	var bb, ha, hb, hc, hd, he, db, b3, b4, dc, hf, dd, de, b5, ab, ac int32
	var hg, hh, hi, hj, df, hk, i, F, hl, hm, hn, dg, dh, di, aF, dj int32
	var u, ho, dk, hp, hq, hr, hs, aG, b6, dl, dm, ht, dn, do, hu, hv int32
	var hw, hx, hy, dp, hz, dq, hA, aH, dr, hB, ds, dt, aI, du, dv, hC int32
	var hD, dw, dx, dy, hE, b7, hF, aJ, dz, hG, dA, dB, hH, hI, hJ, b8 int32
	var hK, aK, b9, dC, hL, hM, ca, hN, hO, y, dD, dE, hP, hQ, dF, ad int32
	var dG, dH, dI, dJ, hR, hS, hT, U, dK, dL, f, dM, hU, cb, hV, aL int32
	var dN, dO, hW, hX, hY, dP, G, hZ, dQ, h0, dR, h1, h2, H, V, dS int32
	var dT, h3, h4, cc, cd, dU, dV, dW, dX, dY, aM, ae, dZ, c, d0, d1 int32
	var d2, d3, ce, h5, h6, h7, h8, d4, d5, d6, W, h9, ia, ib, d7, d8 int32
	var d9, bc, cf, ic, id, ie, ea, eb, ig, ih, z, ec, ed, ee, ef, ii int32
	var ij, cg, eg, eh, ch, ei, ej, ek, X, el, af, ik, il, t, em, en int32
	var eo, im, in, ep, eq, bd, er, io, ci, be, es, ip, et, cj, eu, ev int32
	var aN, iq, ir, is, it, ck, ew, ex, ey, iu, iv, iw, bf, ez, bg, eA int32
	var cl, eB, eC, eD, cm, eE, aO, aP, aQ, eF, eG, v, eH, eI, ix, iy int32
	var bh, ag, eJ, iz, ah, iA, aR, eK, iB, iC, bi, eL, eM, eN, eO, eP int32
	var eQ, d, g, e, iD, eR, iE, iF, iG, iH, aS, cn, eS, eT, iI, eU int32
	var iJ, iK, iL, iM, iN, eV, iO, eW, iP, aT, eX, iQ, eY, iR, iS, co int32
	var eZ, iT, e0, iU, e1, iV, iW, Y, e2, iX, iY, e3, e4, e5, iZ, cp int32
	var e6, i0, i1, bj, e7, e8, i2, cq, e9, i3, i4, bk, fa, fb, fc, j int32
	var i5, fd, fe, i6, i7, i8, aU, cr, ff, fg, i9, fh, ja, jb, jc, jd int32
	var je, fi, jf, fj, jg, aV, fk, jh, fl, fm, bl, ji, fn, jj, fo, jk int32
	var jl, cs, Z, jm, fp, jn, fq, jo, jp, aa, jq, jr, bm, fr, fs, w int32
	var h, js, jt, ju, jv, ft, fu, jw, jx, ai, fv, jy, jz, aj, fw, fx int32
	var bn, ct, fy, fz, fA, fB, B, jA, jB, jC, jD, fC, fD, jE, jF, bo int32
	var fE, fF, k, jG, jH, fG, fH, C, cu, jI, fI, jJ, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, bp, A, cv, jU, fJ, jV, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, bq, fK, D, cw, j6, fL, j7, j8, j9, ka int32
	var kb, kc, kd, ke, kf, kg, kh, br, cx, cy, cz, cA, cB, cC, I, cD int32
	var ki, fM, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, bs, J, ku int32
	var kv, fN, fO, kw, kx, ky, kz, bt, bu, bv, bw, fP, fQ, ak, fR, fS int32
	var fT, fU, fV, fW, fX, fY, bx, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, cE, f9, ga, gb, gc, gd, ge, gf, cF, cG, cH, gg, gh, kA, kB int32
	var kC, kD, kE, cI, cJ, cK, cL, cM, x, cN, cO, al, cP, cQ, gi, gj int32
	var gk, gl, cR, gm, gn, gp, gq, cS, am, by, E, gr, gs, aW, an, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, gt, gu, bz, bA, bB, ao, bC int32
	var bD, bE, bF, bG, bH, bI, gv, gw, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, gx, gy, ap, aq int32
	var ar, as, at, L, au, av, aw, gz, gA, ax, a7, ay, az, aA, aB, aC int32
	var aD, aE, gB, gC, gD, gE, c3, c4, gF, gG, gH, bT, l, n, o, p int32
	var q, r, s, gI, N, O, P, Q, R, S, T, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, K, bU, gX, gY, bV, gZ, g0 int32
	var a8, bW, kF, kG, kH, bX, g1, g2, bY, g3, g4, g5, a9 int32
	var kI int64
	_, _, _, _, _ = hc, it, iw, kE, kH
	g6 = m.G0
	b = g6 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	c5 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g7
	kI = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kI
	if l3 == 0 {
		goto O
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto f
	}
	if ba == 0 {
		goto O
	}
	c6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto P
	case 2:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb + 87195
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb + 29040
	ha = m.G16
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, bb+106331, b+48)
	a = m.M
g:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY == 0 {
		goto q
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < g3 {
		goto q
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = g4
	if g4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
q:
	g5 = m.G1
	Fn11782(m, g5+87142, 613, g5+1278)
	a = m.M
	a9 = 0
h:
	m.G0 = b + 144
	return a9
f:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bX == 0 {
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g1 {
		goto g
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = g2
	if g2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW + 87195
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW + 29040
	kF = m.G16
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, bW+106331, b+80)
	a = m.M
	goto f
aW:
	a8 = ab + 2
	goto b
aX:
	a8 = ab + 3
	goto b
i:
	hk = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hk == F {
		goto Q
	}
	hl = m.G14
	if F == hl {
		goto Q
	}
	hm = m.G5
	if F != hm {
		goto aY
	}
Q:
	hn = m.G26
	di = base.B2i32(F == hn)
aZ:
	if di == 0 {
		goto a0
	}
	aF = 0
	dj = 1
	u = Fn12064(m, F, -1, dj)
	a = m.M
	if u == aF {
		dn = aF
		goto R
	}
	ho = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[134])))
	if u == dk {
		aI = dj
		goto j
	}
	hp = m.G5
	if u == hp {
		aI = 0
		goto j
	}
	hq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hr = m.G33
	if hq != hr {
		goto a1
	}
	hs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hs != 1 {
		goto a2
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b6 = aG & 32
	dl = int32(uint32(aG)>>2) & 7
	if dl == 1 {
		goto a3
	}
	if dl != 2 {
		goto a4
	}
	if b6 == 0 {
		goto a5
	}
	if aG&64 != 0 {
		goto a6
	}
	dm = 28
a7:
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(u+dm))))
	aH = ht
k:
	if aH == 115 {
		aI = 1
		goto j
	}
a2:
	aI = 0
j:
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if aI == 0 {
		goto a8
	}
a0:
	hC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = m.G33
	if hC != hD {
		goto a9
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dw {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dw + 1
ba:
	am = i
bb:
	by = m.Env.PyObject_Format(m, am, F)
	a = m.M
	if by != 0 {
		goto bc
	}
	E = 0
	aW = E
	an = am
	aX = E
	aY = E
	aZ = E
	a0 = 628
	a1 = E
	a2 = E
	a3 = E
	a4 = E
	a5 = E
	a6 = E
r:
	gt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gt {
		goto T
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gu
	if gu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
T:
	if aZ == 0 {
		cT = a5
		cU = aX
		cV = aW
		cW = aY
		cX = a4
		cY = a0
		cZ = a1
		c0 = a2
		c1 = a6
		c2 = a3
		goto bd
	}
	bz = aW
	bA = aX
	bB = aY
	ao = aZ
	bC = a0
	bD = a1
	bE = a2
	bF = a3
	bG = a4
	bH = a5
	bI = a6
s:
	gv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gv {
		goto U
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gw
	if gw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	cT = bH
	cU = bA
	cV = bz
	cW = bB
	cX = bG
	cY = bC
	cZ = bD
	c0 = bE
	c1 = bI
	c2 = bF
bd:
	if cW == 0 {
		ap = cT
		aq = cU
		ar = cV
		as = cX
		at = cY
		L = cZ
		au = c0
		av = c1
		aw = c2
		goto l
	}
	bJ = cT
	bK = cU
	bL = cV
	bM = cW
	bN = cX
	bO = cY
	bP = cZ
	bQ = c0
	bR = c1
	bS = c2
be:
	gx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gx {
		ap = bJ
		aq = bK
		ar = bL
		as = bN
		at = bO
		L = bP
		au = bQ
		av = bR
		aw = bS
		goto l
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gy
	if gy != 0 {
		ap = bJ
		aq = bK
		ar = bL
		as = bN
		at = bO
		L = bP
		au = bQ
		av = bR
		aw = bS
		goto l
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	ap = bJ
	aq = bK
	ar = bL
	as = bN
	at = bO
	L = bP
	au = bQ
	av = bR
	aw = bS
l:
	if L == 0 {
		goto t
	}
	gz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gz {
		goto t
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gA
	if gA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if aq != 0 {
		goto bf
	}
	l = ap
	n = ar
	o = aw
	p = as
	q = at
	r = au
	s = av
a:
	gI = m.G1
	Fn11782(m, gI+87142, q, gI+1278)
	a = m.M
	N = l
	O = 0
	P = n
	Q = o
	R = p
	S = r
	T = s
m:
	if S == 0 {
		goto u
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gJ {
		goto u
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gK
	if gK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	if P == 0 {
		goto v
	}
	gL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gL {
		goto v
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gM
	if gM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if T == 0 {
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gN {
		goto w
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gO
	if gO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	gP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gP {
		goto x
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gQ
	if gQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	gR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gR {
		goto y
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gS
	if gS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	if Q == 0 {
		K = O
		goto c
	}
	gT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gT {
		K = O
		goto c
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gU
	if gU != 0 {
		K = O
		goto c
	}
	gV = O
	gW = Q
bg:
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	K = gV
c:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU == 0 {
		goto z
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gX {
		goto z
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gY
	if gY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bV == 0 {
		a9 = K
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gZ {
		a9 = K
		goto h
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = g0
	if g0 != 0 {
		a9 = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	a9 = K
	goto h
V:
	db = (2 - l2) & 3
	if db == 0 {
		b5 = l2
		goto bh
	}
	b3 = l2
	b4 = b + 104 + l2<<2
	dc = db
bi:
	hf = *(*int32)(unsafe.Add(a, uint32(b4)))
	if hf == 0 {
		a8 = b3
		goto b
	}
	dd = b3 + 1
	de = dc + -1
	if de != 0 {
		b3 = dd
		b4 = b4 + 4
		dc = de
		goto bi
	}
	b5 = dd
bh:
	if uint32(l2+1) < 3 {
		goto i
	}
	ab = b5
	ac = b + 104 + b5<<2
bj:
	hg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hg == 0 {
		a8 = ab
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if hh != 0 {
		goto bk
	}
	a8 = ab + 1
	goto b
aT:
	hd = m.G1
	he = Fn11968(m, l3, c6, b+112, b+104, l2, ba, hd+87195)
	a = m.M
	if he < 0 {
		goto f
	}
	goto V
O:
	if l2 != 2 {
		goto aV
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c9 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	da = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < da {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = da + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	goto i
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c8 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c8 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	g8 = m.G1
	g9 = Fn11968(m, l3, c6, b+112, b+104, l2, ba, g8+87195)
	a = m.M
	if g9 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto V
aU:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < c7 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c7 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	goto P
bk:
	hi = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if hi == 0 {
		goto aW
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if hj == 0 {
		goto aX
	}
	df = ab + 4
	if df != 2 {
		ab = df
		ac = ac + 16
		goto bj
	}
	goto i
W:
	bT = 0
	l = bT
	n = bT
	o = gF
	p = gG
	q = gH
	r = bT
	s = bT
	goto a
A:
	gF = c3
	gG = 0
	gH = c4
	goto W
B:
	gB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gB {
		goto X
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gC
	if gC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
X:
	if aD == 0 {
		l = ax
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aE
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gD {
		l = ax
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aE
		goto a
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gE
	if gE != 0 {
		l = ax
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	l = ax
	n = ay
	o = az
	p = aA
	q = aB
	r = aC
	s = aE
	goto a
Y:
	c3 = aF
	c4 = 632
	goto A
Z:
	cS = 0
	l = cS
	n = cS
	o = gm
	p = gn
	q = gp
	r = gq
	s = cS
	goto a
C:
	gm = cR
	gn = 0
	gp = 636
	gq = f
	goto Z
aa:
	gl = 0
	l = gl
	n = c
	o = gi
	p = gj
	q = gk
	r = f
	s = gl
	goto a
D:
	gi = cP
	gj = 0
	gk = cQ
	goto aa
E:
	al = 0
	bz = c
	bA = al
	bB = cN
	ao = t
	bC = cO
	bD = al
	bE = f
	bF = al
	bG = al
	bH = al
	bI = al
	goto s
ab:
	x = 0
	if cJ == x {
		ap = x
		aq = x
		ar = cI
		as = x
		at = cK
		L = cL
		au = cM
		av = x
		aw = x
		goto l
	}
	aW = cI
	an = cJ
	aX = x
	aY = x
	aZ = x
	a0 = cK
	a1 = cL
	a2 = cM
	a3 = x
	a4 = x
	a5 = x
	a6 = x
	goto r
a8:
	dy = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[135])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[136])))
	hF = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hE, b7, hF)
	a = m.M
	if aJ == 0 {
		goto bp
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dz < 1073741824 {
		goto bq
	}
	hG = m.G5
	if aJ == hG {
		goto F
	}
	f = 0
d:
	dM = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[135])))
	cb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[136])))
	hV = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hU, cb, hV)
	a = m.M
	if aL == 0 {
		goto br
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dN {
		G = aL
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dN + 1
	G = aL
ac:
	hZ = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[137])))
	h0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dR == 0 {
		goto bs
	}
	h1 = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, G, dQ)
	a = m.M
	H = h1
bt:
	if H != 0 {
		goto bu
	}
	V = 0
	bJ = V
	bK = V
	bL = V
	bM = G
	bN = V
	bO = 636
	bP = V
	bQ = f
	bR = V
	bS = V
	goto be
a1:
	dr = 0
	hB = m.Env.PyObject_RichCompare(m, u, dk, int32(2))
	a = m.M
	ds = Fn11997(m, hB)
	a = m.M
	if dr <= ds {
		aI = ds
		goto j
	}
	dt = 0
	cI = dt
	cJ = u
	cK = 627
	cL = dr
	cM = dt
	goto ab
a4:
	if b6 == 0 {
		goto bv
	}
	if aG&64 != 0 {
		goto bw
	}
	dp = 28
bx:
	dq = u + dp
by:
	hA = *(*int32)(unsafe.Add(a, uint32(dq)))
	aH = hA
	goto k
a5:
	hx = *(*int32)(unsafe.Add(a, uint32(u)+28))
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(hx))))
	aH = hy
	goto k
a3:
	if b6 == 0 {
		goto bz
	}
	if aG&64 != 0 {
		goto bA
	}
	do = 28
bB:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(u+do))))
	aH = hu
	goto k
R:
	c3 = dn
	c4 = 627
	goto A
aY:
	dg = 0
	dh = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if dh < dg {
		dn = dg
		goto R
	}
	di = dh
	goto aZ
a6:
	dm = 20
	goto a7
bz:
	hv = *(*int32)(unsafe.Add(a, uint32(u)+28))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	aH = hw
	goto k
bA:
	do = 20
	goto bB
bv:
	hz = *(*int32)(unsafe.Add(a, uint32(u)+28))
	dq = hz
	goto by
bw:
	dp = 20
	goto bx
a9:
	dx = m.Env.PyObject_Str(m, i)
	a = m.M
	if dx != 0 {
		am = dx
		goto bb
	}
	c3 = 0
	c4 = 628
	goto A
F:
	ca = 0
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[138])))
	y = Fn11769(m, hO, ca, ca)
	a = m.M
	if y != 0 {
		goto bC
	}
	gF = 0
	gG = ca
	gH = 633
	goto W
ad:
	if 1073741823 < b9 {
		goto ae
	}
	dC = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	hL = m.G5
	if aK == hL {
		goto F
	}
	f = 0
	goto d
bp:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bD
	}
	hH = m.G20
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, dB, hI)
	a = m.M
	if hJ == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	b8 = Fn11789(m, b7)
	a = m.M
	if b8 == 0 {
		goto Y
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b8)))
	aK = b8
	b9 = hK
	goto ad
bq:
	dA = dz + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dA
	aK = aJ
	b9 = dA
	goto ad
ae:
	hM = m.G5
	if aK == hM {
		goto F
	}
	f = 0
	goto d
bC:
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dD + 1
bE:
	dE = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	dF = 0
	ad = m.Env.PyObject_VectorcallMethod(m, hQ, b+112, int32(-2147483646), dF)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dG {
		goto af
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dH
	if dH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	if ad == 0 {
		gm = 0
		gn = dF
		gp = 634
		gq = y
		goto Z
	}
	dI = 0
	dJ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[135])))
	hS = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[136])))
	hT = m.Env.PyDict_SetItem(m, hR, hS, ad)
	a = m.M
	if !(dI <= hT) {
		U = 0
		bz = U
		bA = U
		bB = dI
		ao = ad
		bC = 634
		bD = U
		bE = y
		bF = U
		bG = U
		bH = U
		bI = U
		goto s
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dK {
		f = y
		goto d
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dL
	if dL != 0 {
		f = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = y
	goto d
br:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bF
	}
	hW = m.G20
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dO, hX)
	a = m.M
	if hY == 0 {
		cR = aF
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dP = Fn11789(m, cb)
	a = m.M
	if dP == 0 {
		cR = aF
		goto C
	}
	G = dP
	goto ac
bs:
	h2 = m.Env.PyObject_GetAttr(m, G, dQ)
	a = m.M
	H = h2
	goto bt
bu:
	dS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dS {
		goto ag
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	h3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h4 = m.G32
	if h3 == h4 {
		goto bG
	}
	dY = b + 116
	aM = H
	ae = 0
	dZ = -2147483647
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	c = Fn11775(m, aM, dY, dZ)
	a = m.M
	if ae == 0 {
		goto G
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d0 {
		goto G
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d1
	if d1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d2 {
		goto ah
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d3
	if d3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ah:
	ce = 0
	if c == ce {
		cR = ce
		goto C
	}
	h5 = m.G26
	if c == h5 {
		goto ai
	}
	h6 = m.G14
	if c == h6 {
		goto ai
	}
	h7 = m.G5
	if c != h7 {
		goto bI
	}
ai:
	h8 = m.G26
	d6 = base.B2i32(c == h8)
bJ:
	if d6 != 0 {
		goto bK
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 0 {
		goto bL
	}
	h9 = m.G1
	ia = m.G6
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	m.Env.PyErr_SetString(m, ib, h9+52997)
	a = m.M
	cP = ce
	cQ = 638
	goto D
bG:
	cc = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dU {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dU + 1
bM:
	dV = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dV {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dV + 1
bN:
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto aj
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	dY = b + 112
	aM = cc
	ae = cd
	dZ = 2
	goto bH
bI:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto bJ
	}
	gi = 0
	gj = d4
	gk = 637
	goto aa
bK:
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
bO:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	t = m.Env.PyObject_VectorcallMethod(m, il, b+112, int32(-2147483647), af)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto ak
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	if t != 0 {
		goto bP
	}
	cP = af
	cQ = 640
	goto D
bL:
	d7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d7 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = d7 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	d8 = b + 116
	d9 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[142])))
	cf = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[143])))
	if cf != ic {
		goto bR
	}
	ea = 24
bS:
	eb = *(*int32)(unsafe.Add(a, uint32(bc+ea)))
	if eb == 0 {
		goto al
	}
	ig = m.T0[eb].(func(*base.Module, int32, int32, int32, int32) int32)(m, bc, d8, -2147483646, 0)
	a = m.M
	z = ig
bT:
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto am
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	ee = 638
	if z != 0 {
		goto bU
	}
	cP = 0
	cQ = ee
	goto D
al:
	ih = m.Env.PyObject_VectorcallDict(m, bc, d8, int32(-2147483646), int32(0))
	a = m.M
	z = ih
	goto bT
bR:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+85)))
	if id&8 == 0 {
		goto al
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cf)+28))
	ea = ie
	goto bS
bU:
	ef = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ef {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ef + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	cg = 0
	eg = m.Env.PyObject_VectorcallMethod(m, ij, b+112, int32(-2147483646), cg)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto H
	}
	ch = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		ej = ch
		goto bW
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ei {
		goto H
	}
	ej = ei
bW:
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ek
	if ek != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	X = 0
	if eg == X {
		l = X
		n = c
		o = cg
		p = X
		q = ee
		r = f
		s = X
		goto a
	}
	N = X
	O = eg
	P = c
	Q = cg
	R = X
	S = f
	T = X
	goto m
bP:
	eo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	im = m.G13
	if eo == im {
		goto bX
	}
	in = m.G11
	if eo != in {
		goto bY
	}
	ep = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ep != 3 {
		aN = ep
		goto an
	}
	eq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < er {
		ci = eq
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = er + 1
	io = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ci = io
bZ:
	be = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	es = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < es {
		et = ci
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = es + 1
	ip = *(*int32)(unsafe.Add(a, uint32(t)+12))
	et = ip
b0:
	cj = *(*int32)(unsafe.Add(a, uint32(et)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if eu <= 1073741823 {
		eC = be
		eD = eu
		cm = cj
		eE = bd
		goto ao
	}
	aO = be
	aP = cj
	aQ = bd
ap:
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		d = aO
		g = aP
		e = aQ
		goto n
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eG
	if eG == 0 {
		eN = aO
		eO = t
		eP = aP
		eQ = aQ
		goto aq
	}
	d = aO
	g = aP
	e = aQ
n:
	iD = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[145])))
	if g == eR {
		goto ar
	}
	iE = m.G5
	if g == iE {
		goto b1
	}
	iF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iG = m.G33
	if iF != iG {
		goto b2
	}
	iH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iH != 1 {
		goto b3
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cn = aS & 32
	eS = int32(uint32(aS)>>2) & 7
	if eS == 1 {
		goto b4
	}
	if eS != 2 {
		goto b5
	}
	if cn == 0 {
		goto b6
	}
	if aS&64 != 0 {
		goto b7
	}
	eT = 28
b8:
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(g+eT))))
	aT = iI
o:
	if aT == 110 {
		eX = 2
		goto b9
	}
b3:
	eX = 3
b9:
	eZ = base.B2i32(2 == eX)
ca:
	if eZ != 0 {
		goto ar
	}
	j = g
e:
	i5 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[146])))
	if j == fd {
		bl = j
		goto as
	}
	fe = m.G5
	if j == fe {
		Z = fe
		goto I
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i7 = m.G33
	if i6 != i7 {
		goto cb
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i8 != 1 {
		goto cc
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cr = aU & 32
	ff = int32(uint32(aU)>>2) & 7
	if ff == 1 {
		goto cd
	}
	if ff != 2 {
		goto ce
	}
	if cr == 0 {
		goto cf
	}
	if aU&64 != 0 {
		goto cg
	}
	fg = 28
ch:
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(j+fg))))
	aV = i9
p:
	if aV == 98 {
		fk = 2
		goto ci
	}
cc:
	fk = 3
ci:
	fm = base.B2i32(2 == fk)
cj:
	if fm == 0 {
		Z = j
		goto I
	}
	bl = j
as:
	ji = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[147])))
	jj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if fo == 0 {
		goto ck
	}
	jk = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, i, fn)
	a = m.M
	cs = jk
cl:
	if cs == 0 {
		goto cm
	}
	w = cs
	h = bl
J:
	js = m.G26
	if d == js {
		goto at
	}
	jt = m.G14
	if d == jt {
		goto at
	}
	ju = m.G5
	if d != ju {
		goto cn
	}
at:
	jv = m.G26
	fu = base.B2i32(d == jv)
co:
	if fu != 0 {
		goto cp
	}
	B = w
K:
	jA = m.G26
	if e == jA {
		goto au
	}
	jB = m.G14
	if e == jB {
		goto au
	}
	jC = m.G5
	if e != jC {
		goto cq
	}
au:
	jD = m.G26
	fD = base.B2i32(e == jD)
cr:
	if fD != 0 {
		goto cs
	}
	k = B
L:
	jG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jH = m.G27
	if jG != jH {
		goto ct
	}
	fG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fG {
		C = i
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fG + 1
	C = i
av:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jI = m.G33
	if cu != jI {
		goto cu
	}
	fI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fI {
		A = e
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fI + 1
	A = e
aw:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jU = m.G33
	if cv != jU {
		goto cv
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		D = k
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fJ + 1
	D = k
ax:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j6 = m.G33
	if cw != j6 {
		goto cw
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		I = d
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fL + 1
	I = d
ay:
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ki = m.G33
	if cD != ki {
		goto cx
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fM {
		J = h
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fM + 1
	J = h
az:
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	fN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	fO = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	kw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(I)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bt = 25
	bu = 31
	bv = 2
	bw = 7
	fP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ak = Fn12012(m, b+112, 5, kw+kx+ky+kz+1, fO<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fO)>>(uint(bv)%32))&bw|(fN<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fN)>>(uint(bv)%32))&bw)|(fP<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fP)>>(uint(bv)%32))&bw)|(fQ<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fQ)>>(uint(bv)%32))&bw))
	a = m.M
	if ak == 0 {
		f0 = J
		goto aA
	}
	fR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fR {
		goto aB
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fS
	if fS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aB:
	fT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	fV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fV {
		goto aD
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fW
	if fW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	fX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fX {
		goto aE
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fY
	if fY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aE:
	bx = m.Env.PyObject_Format(m, C, ak)
	a = m.M
	if bx != 0 {
		goto cy
	}
	fZ = ak
cz:
	ax = d
	a7 = C
	ay = c
	az = k
	aA = h
	aB = 660
	aC = f
	aD = fZ
	aE = e
	goto B
M:
	gg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gg {
		goto aF
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gh
	if gh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aF:
	kA = Fn12043(m)
	a = m.M
	if kA != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG
	kB = m.G1
	kC = m.G34
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, kB+55460, b+32)
	a = m.M
cA:
	cI = c
	cJ = ag
	cK = 640
	cL = cF
	cM = f
	goto ab
aq:
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	d = eN
	g = eP
	e = eQ
	goto n
cB:
	eH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eH {
		goto aG
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eI
	if eI != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(iy)+112))
	ag = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ag != 0 {
		goto cC
	}
	eJ = 0
	cF = eJ
	cG = ix + 29040
	cH = eJ
	goto M
aH:
	cN = 0
	cO = 640
	goto E
bY:
	v = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if v != 0 {
		goto cB
	}
	goto aH
ao:
	*(*int32)(unsafe.Add(a, uint32(cm))) = eD + 1
	aO = eC
	aP = cm
	aQ = eE
	goto ap
cD:
	bf = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ez {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ez + 1
cE:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eA {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eA + 1
cF:
	cl = *(*int32)(unsafe.Add(a, uint32(t)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= eB {
		aO = bg
		aP = cl
		aQ = bf
		goto ap
	}
	eC = bg
	eD = eB
	cm = cl
	eE = bf
	goto ao
an:
	if aN < 4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iq = m.G1
	ir = m.G34
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, iq+106415, b)
	a = m.M
	goto aH
bX:
	ev = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ev == 3 {
		goto cD
	}
	aN = ev
	goto an
cG:
	ck = 0
	ew = 640
	if aN < ck {
		cN = ck
		cO = ew
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	ex = m.G1
	if aN == 1 {
		goto cH
	}
	ey = 29040
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ex + ey
	iu = m.G34
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_Format(m, iv, ex+55460, b+16)
	a = m.M
	cN = ck
	cO = ew
	goto E
cH:
	ey = 106951
	goto cI
cC:
	iz = m.G1
	ah = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ah == 0 {
		cF = 0
		cG = iz + 106951
		cH = 1
		goto M
	}
	iA = m.G1
	aR = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aR == 0 {
		cF = ah
		cG = iA + 29040
		cH = 2
		goto M
	}
	eK = 0
	iB = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	iC = Fn12044(m, iB, 3)
	a = m.M
	if !(eK <= iC) {
		bi = 0
		aW = c
		an = ag
		aX = aR
		aY = v
		aZ = bi
		a0 = 640
		a1 = ah
		a2 = f
		a3 = bi
		a4 = bi
		a5 = bi
		a6 = eK
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eL {
		d = ah
		g = aR
		e = ag
		goto n
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eM
	if eM != 0 {
		d = ah
		g = aR
		e = ag
		goto n
	}
	eN = ah
	eO = v
	eP = aR
	eQ = ag
	goto aq
aI:
	bz = c
	bA = f9
	bB = ga
	ao = gb
	bC = gd
	bD = ge
	bE = f
	bF = gf
	bG = gc
	bH = d
	bI = e
	goto s
aJ:
	cE = 0
	f9 = cE
	ga = f5
	gb = f6
	gc = f7
	gd = f8
	ge = cE
	gf = cE
	goto aI
I:
	jm = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[147])))
	jn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if fq == 0 {
		goto cJ
	}
	jo = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, i, fp)
	a = m.M
	aa = jo
cK:
	if aa != 0 {
		goto cL
	}
	l = d
	n = c
	o = af
	p = Z
	q = 652
	r = f
	s = e
	goto a
ar:
	iT = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[149])))
	iU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if e1 == 0 {
		goto cM
	}
	iV = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, i, e0)
	a = m.M
	Y = iV
cN:
	if Y != 0 {
		goto cO
	}
	l = d
	n = c
	o = af
	p = g
	q = 644
	r = f
	s = e
	goto a
b1:
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[146])))
	co = m.G5
	if iS == co {
		bl = co
		goto as
	}
	Z = co
	goto I
b2:
	iQ = m.Env.PyObject_RichCompare(m, g, eR, int32(2))
	a = m.M
	eY = Fn11997(m, iQ)
	a = m.M
	if 0 <= eY {
		eZ = eY
		goto ca
	}
	l = d
	n = c
	o = 0
	p = g
	q = 643
	r = f
	s = e
	goto a
b5:
	if cn == 0 {
		goto cP
	}
	if aS&64 != 0 {
		goto cQ
	}
	eV = 28
cR:
	eW = g + eV
cS:
	iP = *(*int32)(unsafe.Add(a, uint32(eW)))
	aT = iP
	goto o
b6:
	iM = *(*int32)(unsafe.Add(a, uint32(g)+28))
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(iM))))
	aT = iN
	goto o
b4:
	if cn == 0 {
		goto cT
	}
	if aS&64 != 0 {
		goto cU
	}
	eU = 28
cV:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+eU))))
	aT = iJ
	goto o
b7:
	eT = 20
	goto b8
cT:
	iK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(iK))))
	aT = iL
	goto o
cU:
	eU = 20
	goto cV
cP:
	iO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eW = iO
	goto cS
cQ:
	eV = 20
	goto cR
cM:
	iW = m.Env.PyObject_GetAttr(m, i, e0)
	a = m.M
	Y = iW
	goto cN
cO:
	e2 = 0
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[150])))
	e3 = Fn12001(m, Y, iY, 4)
	a = m.M
	if !(e2 <= e3) {
		f5 = e2
		f6 = Y
		f7 = g
		f8 = 644
		goto aJ
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e4 {
		goto aK
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e5
	if e5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	if e3 == 0 {
		goto cW
	}
	iZ = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[146])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e6 {
		bj = cp
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e6 + 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[146])))
	bj = i1
cX:
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e7 {
		j = bj
		goto e
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e8
	if e8 == 0 {
		fc = bj
		goto aL
	}
	j = bj
	goto e
aL:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = fc
	goto e
cW:
	i2 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[151])))
	e9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e9 {
		bk = cq
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e9 + 1
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[151])))
	bk = i4
cY:
	fa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fa {
		j = bk
		goto e
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fb
	if fb != 0 {
		j = bk
		goto e
	}
	fc = bk
	goto aL
cb:
	jh = m.Env.PyObject_RichCompare(m, j, fd, int32(2))
	a = m.M
	fl = Fn11997(m, jh)
	a = m.M
	if 0 <= fl {
		fm = fl
		goto cj
	}
	l = d
	n = c
	o = 0
	p = j
	q = 649
	r = f
	s = e
	goto a
ce:
	if cr == 0 {
		goto cZ
	}
	if aU&64 != 0 {
		goto c0
	}
	fi = 28
c1:
	fj = j + fi
c2:
	jg = *(*int32)(unsafe.Add(a, uint32(fj)))
	aV = jg
	goto p
cf:
	jd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	je = int32(*(*uint16)(unsafe.Add(a, uint32(jd))))
	aV = je
	goto p
cd:
	if cr == 0 {
		goto c3
	}
	if aU&64 != 0 {
		goto c4
	}
	fh = 28
c5:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(j+fh))))
	aV = ja
	goto p
cg:
	fg = 20
	goto ch
c3:
	jb = *(*int32)(unsafe.Add(a, uint32(j)+28))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	aV = jc
	goto p
c4:
	fh = 20
	goto c5
cZ:
	jf = *(*int32)(unsafe.Add(a, uint32(j)+28))
	fj = jf
	goto c2
c0:
	fi = 20
	goto c1
ck:
	jl = m.Env.PyObject_GetAttr(m, i, fn)
	a = m.M
	cs = jl
	goto cl
cm:
	l = d
	n = c
	o = af
	p = bl
	q = 650
	r = f
	s = e
	goto a
cJ:
	jp = m.Env.PyObject_GetAttr(m, i, fp)
	a = m.M
	aa = jp
	goto cK
cL:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[150])))
	bm = Fn12058(m, aa, jr, 4)
	a = m.M
	if bm == 0 {
		f5 = 0
		f6 = aa
		f7 = Z
		f8 = 652
		goto aJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fr {
		w = bm
		h = Z
		goto J
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fs
	if fs != 0 {
		w = bm
		h = Z
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	w = bm
	h = Z
	goto J
cn:
	ft = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ft {
		fu = ft
		goto co
	}
	l = d
	n = c
	o = w
	p = h
	q = 654
	r = f
	s = e
	goto a
cy:
	f1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f1 {
		goto aM
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f2
	if f2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	f3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f3 {
		N = d
		O = bx
		P = c
		Q = k
		R = h
		S = f
		T = e
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f4
	if f4 != 0 {
		N = d
		O = bx
		P = c
		Q = k
		R = h
		S = f
		T = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	N = d
	O = bx
	P = c
	Q = k
	R = h
	S = f
	T = e
	goto m
aA:
	aW = c
	an = I
	aX = C
	aY = f0
	aZ = A
	a0 = 660
	a1 = D
	a2 = f
	a3 = k
	a4 = h
	a5 = d
	a6 = e
	goto r
N:
	f9 = cy
	ga = cz
	gb = cA
	gc = h
	gd = cB
	ge = cC
	gf = cx
	goto aI
cp:
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[150])))
	ai = Fn12058(m, w, jx, 4)
	a = m.M
	if ai == 0 {
		l = d
		n = c
		o = w
		p = h
		q = 655
		r = f
		s = e
		goto a
	}
	fv = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[152])))
	aj = Fn11780(m, ai, jz, fv)
	a = m.M
	if aj == 0 {
		ax = d
		a7 = ai
		ay = c
		az = w
		aA = h
		aB = 655
		aC = f
		aD = fv
		aE = e
		goto B
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fw {
		goto aN
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fx
	if fx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aN:
	bn = Fn12010(m, w, aj, 1)
	a = m.M
	if bn == 0 {
		ct = 0
		cx = w
		cy = ct
		cz = ct
		cA = aj
		cB = 655
		cC = ct
		goto N
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fy {
		goto aO
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fz
	if fz != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aO:
	fA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fA {
		B = bn
		goto K
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fB
	if fB != 0 {
		B = bn
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	B = bn
	goto K
cq:
	fC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= fC {
		fD = fC
		goto cr
	}
	l = d
	n = c
	o = B
	p = h
	q = 657
	r = f
	s = e
	goto a
cs:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[153])))
	bo = Fn11991(m, B, jF, 2, 1)
	a = m.M
	if bo == 0 {
		l = d
		n = c
		o = B
		p = h
		q = 658
		r = f
		s = e
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fE {
		k = bo
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fF
	if fF != 0 {
		k = bo
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = bo
	goto L
ct:
	fH = m.Env.PyNumber_Long(m, i)
	a = m.M
	if fH != 0 {
		C = fH
		goto av
	}
	l = d
	n = c
	o = k
	p = h
	q = 660
	r = f
	s = e
	goto a
cu:
	jJ = m.G27
	if cu != jJ {
		goto c6
	}
	jK = m.G27
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+44))
	jM = m.T0[jL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bp = jM
aP:
	if bp != 0 {
		A = bp
		goto aw
	}
	fZ = 0
	goto cz
c6:
	jN = m.G25
	if cu == jN {
		jO = m.G25
		jP = *(*int32)(unsafe.Add(a, uint32(jO)+44))
		jQ = m.T0[jP].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bp = jQ
		goto aP
	}
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[154])))
	jT = m.Env.PyObject_Format(m, e, jS)
	a = m.M
	bp = jT
	goto aP
cv:
	jV = m.G27
	if cv != jV {
		goto c7
	}
	jW = m.G27
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+44))
	jY = m.T0[jX].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bq = jY
aQ:
	if bq != 0 {
		D = bq
		goto ax
	}
	fK = 0
	cx = k
	cy = C
	cz = fK
	cA = A
	cB = 660
	cC = fK
	goto N
c7:
	jZ = m.G25
	if cv == jZ {
		j0 = m.G25
		j1 = *(*int32)(unsafe.Add(a, uint32(j0)+44))
		j2 = m.T0[j1].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bq = j2
		goto aQ
	}
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[154])))
	j5 = m.Env.PyObject_Format(m, k, j4)
	a = m.M
	bq = j5
	goto aQ
cw:
	j7 = m.G27
	if cw != j7 {
		goto c8
	}
	j8 = m.G27
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+44))
	ka = m.T0[j9].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	br = ka
aR:
	if br != 0 {
		I = br
		goto ay
	}
	cx = k
	cy = C
	cz = 0
	cA = A
	cB = 660
	cC = D
	goto N
c8:
	kb = m.G25
	if cw == kb {
		kc = m.G25
		kd = *(*int32)(unsafe.Add(a, uint32(kc)+44))
		ke = m.T0[kd].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		br = ke
		goto aR
	}
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[154])))
	kh = m.Env.PyObject_Format(m, d, kg)
	a = m.M
	br = kh
	goto aR
cx:
	kj = m.G27
	if cD != kj {
		goto c9
	}
	kk = m.G27
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+44))
	km = m.T0[kl].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bs = km
aS:
	if bs != 0 {
		J = bs
		goto az
	}
	f0 = 0
	goto aA
c9:
	kn = m.G25
	if cD == kn {
		ko = m.G25
		kp = *(*int32)(unsafe.Add(a, uint32(ko)+44))
		kq = m.T0[kp].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bs = kq
		goto aS
	}
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[154])))
	kt = m.Env.PyObject_Format(m, h, ks)
	a = m.M
	bs = kt
	goto aS
bc:
	gr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gr {
		K = by
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gs
	if gs == 0 {
		gV = by
		gW = am
		goto bg
	}
	K = by
	goto c
bf:
	ax = ap
	a7 = aq
	ay = ar
	az = aw
	aA = as
	aB = at
	aC = au
	aD = 0
	aE = av
	goto B
}
