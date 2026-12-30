//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p46"
	"unsafe"
)

func Fn3273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3044(m, az)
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
	Fn3213(m)
	a = m.M
	Fn3033(m, hh+13557, aM, hh+1449)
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
	gW = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[0])))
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
	g2 = Fn3212(m, l0, am, b+44)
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
	Fn3061(m, jV, jW, jX, jY)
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
	Fn3033(m, gk+13476, E, gk+1449)
	a = m.M
	Fn3215(m, r, b+40, b+36, b+32)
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
	gs = Fn3212(m, l0, ak, b+44)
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
	Fn3215(m, H, b+28, b+24, b+20)
	a = m.M
	jd = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[1])))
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
	en = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[1])))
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
	er = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[2])))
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
	ez = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[1])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[1])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[3])))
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
	cY = Fn3212(m, l0, ap, b+44)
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
	m.Env.PyErr_SetString(m, hA, hy+64609)
	a = m.M
	i = l1
	j = cf
	goto a
bD:
	hB = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[4])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[5])))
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
	co = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[6])))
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
	ao = Fn3032(m, aA, cx, cy)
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
	cF = Fn3212(m, l0, ao, b+44)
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
	dt = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[1])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[2])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[1])))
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
	as = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[2])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[7])))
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
	dS = Fn3274(m, aE, ag)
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
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[8])))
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
	d2 = Fn3212(m, l0, at, b+44)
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
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[9])))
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
	ee = Fn3212(m, l0, au, b+44)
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
	Fn3054(m, l0+16)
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
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[10])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[0])))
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
	eZ = Fn3212(m, l0, ai, b+44)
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
	i6 = m.Env.Py_EnterRecursiveCall(m, i5+15237)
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
	m.Env.PyErr_SetString(m, ja, i8+46857)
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
	fo = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[2])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[1])))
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
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[10])))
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
	jH = m.Env.Py_EnterRecursiveCall(m, jG+15237)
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
	m.Env.PyErr_SetString(m, jL, jJ+46857)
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
	j3 = m.Env.Py_EnterRecursiveCall(m, j2+15237)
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
	m.Env.PyErr_SetString(m, j7, j5+46857)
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
func Fn4068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gL
	j9 = *(*int64)(unsafe.Add(a, uint32(bX)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 58697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 24710
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, aN+98279, b)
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
	Fn3792(m, gH+58513, 1060, gH+969)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 58697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 24710
	j6 = m.G10
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_Format(m, j7, bd+98279, b+32)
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
	g2 = m.G79
	if aO == g2 {
		goto n
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	g3 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[13])))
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
	Fn3792(m, gu+58513, a8, gu+969)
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
	gS = Fn3958(m, l3, bY, b+64, b+56, l2, aM, gR+58697)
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
	gN = Fn3958(m, l3, bY, b+64, b+56, l2, aM, gM+58697)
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
	cm = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[14])))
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
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[15])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[16])))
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
	bq = Fn3996(m, as, g8)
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
	ac = Fn3797(m, he, b+68, -2147483647)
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
	Fn3842(m, ac, aQ, aQ, aQ)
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
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ho
	hp = m.G6
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	ad = Fn3797(m, hq, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	aR = 1065
	if ad == br {
		I = br
		J = aR
		goto c
	}
	ae = 0
	Fn3842(m, ad, ae, ae, ae)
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
	cw = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[18])))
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
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hx
	hy = m.G6
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	af = Fn3797(m, hz, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	aS = 1067
	if af == cA {
		I = bs
		J = aS
		goto c
	}
	ag = 0
	Fn3842(m, af, ag, ag, ag)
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
	cJ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[20])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[20])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[20])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[21])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[22])))
	bt = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[23])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[24])))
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
	cV = Fn3813(m, bt)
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
	c2 = Fn4069(m, R, S)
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
	hZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[22])))
	bu = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[25])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[26])))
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
	dv = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[20])))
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
	dc = Fn3813(m, bu)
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
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ib
	ay = Fn3797(m, ax, dm, dn)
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
	ai = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[28])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[21])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[29])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[30])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[31])))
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
	Fn3794(m, x, n, P, o)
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
	iS = m.G77
	V = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = m.G76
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
	bD = Fn4070(m, az)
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
	i5 = m.G65
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.G64
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = Fn3846(m, ev, i8, i6)
	a = m.M
	if i9 == 0 {
		goto cN
	}
	ew = m.G1
	Fn3792(m, ew+58513, 1080, ew+969)
	a = m.M
	ex = b + 108
	ey = b + 100
	ez = b + 104
	Fn3793(m, x, ex, ey, ez)
	a = m.M
	ja = m.Env.PyThreadState_Get(m)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3838(m, ja, jb, jc, jd)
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
	je = m.G71
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = Fn3791(m, x, jf)
	a = m.M
	if jg == 0 {
		al = d
		am = 0
		an = 1080
		goto f
	}
	eA = m.G1
	Fn3792(m, eA+58513, 1080, eA+969)
	a = m.M
	Fn3793(m, x, b+104, b+100, b+108)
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
	jh = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[33])))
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
	Fn3987(m, a1, b+84, b+80, b+76)
	a = m.M
	Fn3793(m, a1, b+96, b+92, b+88)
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
	Fn3794(m, a1, jl, jm, jn)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn3838(m, a1, jo, jp, jq)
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
	fl = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[34])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[35])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[36])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[37])))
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
	Y = Fn4071(m, aG, ap)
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
	fN = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[36])))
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
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[38])))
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
func Fn4077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	kM = *(*int64)(unsafe.Add(a, uint32(hz)+uint32(_consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 51105
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS + 98896
	hK = m.G10
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, aS+98279, b)
	a = m.M
g:
	hx = m.G1
	Fn3792(m, hx+51056, 1103, hx+969)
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
	Fn3792(m, hs+51056, hj, hs+969)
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
	cl = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[20])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[40])))
	if hG == W {
		goto ac
	}
	hH = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[21])))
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
	hB = Fn3958(m, l3, l1+l2<<2, b+56, b+52, l2, bn, hA+51105)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 51105
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ + 98896
	hC = m.G10
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_Format(m, hD, aQ+98279, b+32)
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
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[41])))
	bp = 0
	hU = m.G23
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	Fn3842(m, hV, hT, bp, bp)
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
	cy = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[29])))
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
	it = m.G77
	Z = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = m.G76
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
	fD = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[42])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[31])))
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
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[43])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[44])))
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
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[45])))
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
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[46])))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[21])))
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
	Fn3793(m, aE, b+80, b+76, b+72)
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
	iG = m.G64
	ab = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = m.G65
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
	Fn3792(m, dB+51056, y, dB+969)
	a = m.M
	Fn3793(m, K, b+92, b+88, b+84)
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
	iS = m.G71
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
	iU = Fn3811(m, ac, S)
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
	Fn3792(m, dX+51056, y, dX+969)
	a = m.M
	Fn3793(m, K, b+84, b+88, b+92)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dY {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dY + 1
ch:
	i2 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[42])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[31])))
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
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[47])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[21])))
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
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[48])))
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
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[49])))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[36])))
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
	jl = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[33])))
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
	ey = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[18])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[18])))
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
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[50])))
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
	Fn3770(m, jy)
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
	Fn3770(m, jz)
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
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[47])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[18])))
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
	fV = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[18])))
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
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[51])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[52])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[20])))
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
	gh = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[20])))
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
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[28])))
	aj = Fn3974(m, ai, kk, 1)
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
	gy = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[14])))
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
	gH = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[29])))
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
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[53])))
	T = Fn3796(m, kF)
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
	gl = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[20])))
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
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[54])))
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
	gK = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[55])))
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
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[56])))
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
func Fn4965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hp = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hp
	kt = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 50212
	hz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a5
	}
	c5 = al + 5792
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
	c7 = al + 24710
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c7
	hA = m.G10
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, al+98279, b)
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
	Fn4709(m, da+50191, 838, da+1425)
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
	Fn4709(m, g9+50191, x, g9+1425)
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
	hP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[59])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[60])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[61])))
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
	am = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c4 + 73891
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, c4+63452, b+32)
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
	hr = Fn4877(m, l3, l1+l2<<2, b+256, b1, b+248, l2, bY, hq+50212, b1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a6 + 50212
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a6 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a6 + 98896
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, a6+98279, b+224)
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
	c5 = al + 6863
	goto a6
a7:
	c6 = 1
	goto a8
a9:
	c7 = al + 98896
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE + 31653
	h0 = m.G15
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, dE+63452, b+48)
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
	dm = Fn4712(m, b7)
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
	bc = Fn4697(m, ax, dv, dw, dx)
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[63])))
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
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS + 20218
	ih = m.G15
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, dS+63452, b+64)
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
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[65])))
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
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fc + 43449
	jh = m.G15
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, fc+63452, b+96)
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
	jg = Fn4896(m, jf)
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
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e4 + 43449
	i8 = m.G15
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, e4+63452, b+192)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY + 16533
	i0 = m.G15
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, eY+63452, b+80)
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
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[66])))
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
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[64])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[59])))
	cc = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[67])))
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
	bf = Fn4697(m, az, ef, eg, eh)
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
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eo + 31653
	iF = m.G15
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, eo+63452, b+208)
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
	ea = Fn4712(m, cc)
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
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[68])))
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
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[67])))
	I = Fn4696(m, iN)
	a = m.M
	if I == 0 {
		gO = bh
		goto aj
	}
	iO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iO == 0 {
		eC = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC + 43449
		iP = m.G15
		iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
		iR = m.Env.PyErr_Format(m, iQ, eC+63452, b+160)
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
	bi = Fn4697(m, aA, eH, eI, 0)
	a = m.M
	Fn4672(m, cj)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eN + 31653
	iV = m.G15
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, eN+63452, b+176)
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
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[68])))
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
		i6 = Fn4891(m, P, O)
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
		m.Env.PyErr_SetString(m, jn, jl+67271)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gi + 31653
	j4 = m.G15
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_Format(m, j5, gi+63452, b+112)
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
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[65])))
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
	jw = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[59])))
	cx = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[69])))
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
	fx = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[70])))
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
	aF = Fn4697(m, aE, f1, f0, f2)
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
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[64])))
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
	fw = Fn4712(m, cx)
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
	fC = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[71])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[72])))
	fG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fG {
		as = cy
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fG + 1
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[72])))
	as = jM
	goto H
cQ:
	jN = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[71])))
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
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[73])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[74])))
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
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gB + 31653
	km = m.G15
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, gB+63452, b+128)
	a = m.M
	s = g
	t = b
	u = p
	v = e
	w = f
	x = 897
	goto b
c3:
	Fn4672(m, f)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if V != 0 {
		goto c5
	}
	gv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gv + 31653
	kh = m.G15
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, gv+63452, b+144)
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
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[68])))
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
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[75])))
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
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, hq, b, hr, bt, bu, cp, bv, hs, ht, V, aR, hu, hv, hw, aS int32
	var cq, c, ak, hx, hy, aT, hz, hA, hB, cr, cs, hC, ct, hD, cu, hE int32
	var hF, v, cv, hG, hH, hI, hJ, cw, cx, cy, cz, cA, cB, hK, hL, hM int32
	var hN, cC, cD, cE, w, hO, bw, W, hP, cF, bx, cG, by, cH, hQ, J int32
	var i, j, cI, hR, bz, hS, aq, cJ, cK, hT, hU, hV, bA, K, hW, cL int32
	var hX, cM, hY, hZ, x, cN, cO, h0, cP, h1, cQ, h2, h3, ar, h4, cR int32
	var h5, cS, h6, h7, aU, h8, h9, as, at, cT, cU, bB, bC, cV, cW, L int32
	var aV, aW, X, cX, ia, cY, cZ, bD, c0, c1, bE, c2, c3, c4, c5, d int32
	var ib, c6, ic, c7, id, ie, Y, aX, aY, c8, c9, da, q, ig, ih, db int32
	var ii, ij, ik, aZ, bF, dc, dd, de, df, dg, au, dh, bG, bH, bI, il int32
	var im, di, dj, in, io, bJ, dk, dl, dm, dn, a0, a1, do, dp, ip, iq int32
	var N, dq, dr, al, ir, ds, is, dt, it, iu, r, du, dv, bK, iv, iw int32
	var av, dw, bL, dx, dy, dz, dA, dB, dC, dD, ix, dE, iy, dF, iz, iA int32
	var n, bM, dG, iB, dH, iC, dI, iD, iE, Z, iF, iG, aw, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, a2, iH, iI, ax, dS, dT, dU, dV, iJ, dW int32
	var iK, dX, iL, iM, y, dY, iN, iO, iP, iQ, dZ, d0, d1, d2, d3, d4 int32
	var iR, d5, iS, d6, iT, iU, o, bN, d7, iV, d8, iW, d9, iX, iY, aa int32
	var iZ, i0, ay, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, i1, i2, i3 int32
	var ek, az, el, em, en, eo, i4, ep, i5, eq, a3, er, es, et, eu, i6 int32
	var ev, i7, ew, i8, i9, ja, jb, ex, jc, ey, jd, ez, je, jf, O, a4 int32
	var eA, bO, jg, eB, aA, eC, jh, ji, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, jj, jk, jl, jm, jn, eN, ab, eO, eP, eQ, a5, eR, eS, bP int32
	var aB, jo, k, jp, ac, jq, z, jr, js, jt, aC, bQ, bR, eT, eU, bS int32
	var bT, eV, bU, ju, bV, eW, jv, eX, bW, eY, bX, bY, eZ, e0, bZ, e1 int32
	var jw, s, a6, jx, jy, jz, jA, a7, e2, ad, e3, e4, e5, jB, l, jC int32
	var ae, jD, A, jE, jF, jG, aD, b0, b1, e6, e7, b2, b3, e8, b4, jH int32
	var b5, e9, jI, fa, b6, fb, b7, b8, fc, fd, b9, fe, jJ, t, a8, jK int32
	var jL, ff, fg, fh, am, a9, ba, jM, jN, bb, fi, fj, fk, fl, fm, fn int32
	var bc, fo, jO, bd, aE, af, P, jP, fp, jQ, jR, jS, jT, jU, ca, fq int32
	var cb, fr, jV, fs, cc, ft, jW, jX, cd, fu, fv, G, fw, jY, fx, jZ int32
	var fy, j0, j1, B, fz, fA, H, j2, j3, be, fB, ce, fC, fD, fE, fF int32
	var fG, j4, fH, j5, fI, j6, j7, h, ag, fJ, j8, j9, an, cf, fK, fL int32
	var fM, fN, ka, kb, kc, fO, kd, fP, fQ, fR, fS, fT, u, fU, fV, ke int32
	var fW, kf, fX, kg, kh, fY, fZ, f0, f1, ki, f2, kj, f3, kk, kl, p int32
	var cg, ch, f4, km, f5, kn, f6, ko, kp, ao, kq, kr, bf, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, ks, kt, gi, bg, gj, gk, gl, gm int32
	var gn, gp, ku, ci, kv, kw, gq, bh, gr, gs, gt, gu, cj, gv, gw, ck int32
	var aF, aG, ah, ai, aj, aH, aI, gx, aJ, aK, bi, gy, gz, gA, gB, gC int32
	var gD, gE, I, cl, kx, gF, gG, cm, gH, aL, gI, cn, gJ, aM, gK, aN int32
	var gL, gM, gN, bj, gO, gP, gQ, gR, gS, gT, ap, bk, bl, ky, kz, bm int32
	var gU, gV, gW, gX, gY, gZ, bn, C, D, e, f, g, g0, bo, g1, g2 int32
	var g3, g4, g5, g6, Q, R, S, bp, g7, g8, T, aO, aP, bq, g9, ha int32
	var hb, hc, br, hd, he, hf, hg, U, hh, hi, hj, E, F, hk, hl, bs int32
	var hm, hn, aQ int32
	var kA, kB, kC, ho, hp int64
	var kD float64
	_, _, _, _, _ = hw, hB, jn, jN, kz
	co = 0
	hq = m.G0
	b = hq - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	hr = m.G1
	kA = *(*int64)(unsafe.Add(a, uint32(hr)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kA
	if l3 == co {
		goto ac
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt < 0 {
		goto i
	}
	if bt == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 3139
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 98896
	hz = m.G10
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, aT+98279, b+16)
	a = m.M
i:
	cE = m.G1
	Fn5456(m, cE+3095, 753, cE+939)
	a = m.M
	aQ = 0
o:
	m.G0 = b + 112
	return aQ
e:
	if F == 0 {
		goto s
	}
	hk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hk {
		goto s
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hl
	if hl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bs == 0 {
		aQ = E
		goto o
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hm {
		aQ = E
		goto o
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hn
	if hn != 0 {
		aQ = E
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aQ = E
	goto o
f:
	hh = m.G5
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < hi {
		E = hh
		F = U
		goto e
	}
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(hj))) = hi + 1
	E = hj
	F = U
	goto e
ae:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	U = hg
	goto f
k:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bq == 0 {
		goto t
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g9 {
		goto t
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ha
	if ha != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
t:
	if T == 0 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hb {
		goto u
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hc
	if hc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if br == 0 {
		goto v
	}
	hd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hd {
		goto v
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = he
	if he != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	hf = m.G1
	Fn5456(m, hf+3095, aP, hf+939)
	a = m.M
	E = 0
	F = aO
	goto e
l:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp == 0 {
		T = Q
		aO = R
		aP = S
		goto k
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g7 {
		T = Q
		aO = R
		aP = S
		goto k
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g8
	if g8 != 0 {
		T = Q
		aO = R
		aP = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	T = Q
	aO = R
	aP = S
	goto k
af:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bw = hO
a8:
	W = *(*int32)(unsafe.Add(a, uint32(bw)))
	if W == 0 {
		goto a9
	}
	hP = m.G5
	if W != hP {
		goto ba
	}
a9:
	cF = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if cF != 0 {
		bw = cF
		goto a8
	}
	bx = 0
	J = bx
	i = bx
	j = bx
bb:
	cI = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[77])))
	bz = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[78])))
	hS = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bz, hS)
	a = m.M
	if aq == 0 {
		goto bc
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cJ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cJ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	K = aq
be:
	hW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[79])))
	hX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if cM == 0 {
		goto bf
	}
	hY = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, K, cL)
	a = m.M
	x = hY
bg:
	if x == 0 {
		dl = K
		goto ag
	}
	cN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ah:
	h0 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[80])))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if cQ == 0 {
		goto bh
	}
	h2 = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	ar = h2
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar == 0 {
		eN = x
		goto ai
	}
	h4 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[81])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if cS == 0 {
		goto bj
	}
	h6 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	aU = h6
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	if aU == 0 {
		dl = ar
		goto ag
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h9 = m.G43
	if h8 == h9 {
		goto bl
	}
	L = 0
	aV = b + 76
	aW = -2147483646
	X = x
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	cX = 0
	ia = Fn5445(m, X, aV, aW, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ia
	if L == cX {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d == 0 {
		goto bm
	}
	ib = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[81])))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if c7 == 0 {
		goto bn
	}
	id = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	Y = id
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	aX = 770
	aY = 0
	if Y == aY {
		e = aY
		f = d
		g = aX
		goto a
	}
	c8 = m.Env.PyObject_Size(m, Y)
	a = m.M
	if c8 == -1 {
		e = aY
		f = d
		g = aX
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c9 {
		goto am
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = da
	if da != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	q = m.Env.PyLong_FromSsize_t(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	if q == 0 {
		e = aY
		f = d
		g = aX
		goto a
	}
	ig = m.G5
	if q != ig {
		goto bp
	}
	ih = m.G5
	if d != ih {
		goto an
	}
	N = 1
g:
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		goto ao
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if N == al {
		goto bq
	}
	ir = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[81])))
	is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if dt == 0 {
		goto br
	}
	it = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	r = it
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	du = 771
	if r == 0 {
		C = d
		D = du
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dv {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dv + 1
bt:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	av = m.Env.PyObject_VectorcallMethod(m, iw, b+72, int32(-2147483647), bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto y
	}
	bL = dw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		dy = bL
		goto bu
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		goto y
	}
	dy = dx
bu:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	if av == dA {
		e = bK
		f = d
		g = du
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto ap
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	ix = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[83])))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dF == dD {
		goto bv
	}
	iz = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	n = iz
bw:
	bM = 772
	if n == 0 {
		C = d
		D = bM
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dG + 1
bx:
	iB = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[80])))
	iC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if dI == 0 {
		goto by
	}
	iD = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	Z = iD
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if Z == 0 {
		e = n
		f = d
		g = bM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	aw = m.Env.PyObject_VectorcallMethod(m, iG, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto aq
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK
	if dK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dL {
		goto ar
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dM
	if dM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dN {
		goto as
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dO
	if dO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	if aw == 0 {
		C = d
		D = bM
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dP {
		goto at
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dQ
	if dQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dR + 1
bA:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, iI, b+72, int32(-2147483647), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto au
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if ax != 0 {
		goto bB
	}
	e = a2
	f = d
	g = 773
a:
	g0 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = J
	if bo == 0 {
		goto z
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g1 {
		goto z
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g2
	if g2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
z:
	if i == 0 {
		goto A
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g3 {
		goto A
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g4
	if g4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if j == 0 {
		Q = e
		R = f
		S = g
		goto l
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g5 {
		Q = e
		R = f
		S = g
		goto l
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g6
	if g6 != 0 {
		Q = e
		R = f
		S = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	Q = e
	R = f
	S = g
	goto l
bC:
	hC = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[81])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if cu == 0 {
		goto bD
	}
	hE = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	v = hE
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if v != 0 {
		goto bF
	}
	cv = 0
	T = cv
	aO = cv
	aP = 754
	goto k
bG:
	if V == 0 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cr {
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cs
	if cs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto i
B:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[86])))
	if hy != 0 {
		goto bC
	}
	goto af
ac:
	if l2 != 1 {
		goto a7
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cq {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cq + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	c = aS
	goto B
ad:
	bv = 0
	hs = m.G1
	ht = Fn5575(m, l3, l1+l2<<2, b+72, bv, b+68, l2, bt, hs+3139, bv)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ht < bv {
		goto bG
	}
	if l2 != 0 {
		c = V
		goto B
	}
	if V != 0 {
		c = V
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 3139
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR + 98896
	hu = m.G10
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, aR+98279, b+48)
	a = m.M
	goto i
a6:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	goto ad
bD:
	hF = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	v = hF
	goto bE
bF:
	hG = m.G31
	if v == hG {
		goto av
	}
	hH = m.G30
	if v == hH {
		goto av
	}
	hI = m.G5
	if v != hI {
		goto bJ
	}
av:
	hJ = m.G31
	cy = base.B2i32(v == hJ)
bK:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto aw
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	if cy != 0 {
		goto af
	}
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[87])))
	hM = m.G23
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	cC = 0
	Fn5446(m, hN, hL, cC, cC)
	a = m.M
	cD = cB
bL:
	Q = 0
	R = cD
	S = 754
	goto l
bJ:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cx < cw {
		cD = cw
		goto bL
	}
	cy = cx
	goto bK
ba:
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cG {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cG + 1
bM:
	by = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cH {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cH + 1
bN:
	hQ = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	J = W
	i = by
	j = hQ
	goto bb
d:
	e = 0
	f = C
	g = D
	goto a
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a5 == 0 {
		goto C
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eR {
		goto C
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eS
	if eS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	aB = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if aB == bP {
		k = bP
		goto bO
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	k = jo
bO:
	jp = m.G77
	ac = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = m.G76
	if k == ac {
		ad = aB
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(jq)))
	if k == z {
		ad = aB
		goto D
	}
	jr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+84))
	if -1 < js {
		goto ax
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if jt&64 == 0 {
		goto ax
	}
	if ac == 0 {
		goto bP
	}
	aC = 1
	if k == ac {
		s = aC
		goto b
	}
	if k == z {
		s = aC
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bQ != 0 {
		goto bQ
	}
	bR = k
bR:
	if bR == 0 {
		goto bS
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if eT != ac {
		bR = eT
		goto bR
	}
	s = aC
b:
	a6 = s
E:
	a7 = aB
	e2 = a6
bT:
	if e2 == 0 {
		goto bU
	}
	ad = a7
D:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = e3
	if ad == e3 {
		goto p
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e4 {
		goto p
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e5
	if e5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	gq = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = J
	if bh == 0 {
		goto F
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gr {
		goto F
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gs
	if gs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	gt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gt {
		goto G
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gu
	if gu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cj = 0
	if j == cj {
		U = cj
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gv {
		U = cj
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gw
	ck = 0
	if gw == ck {
		hg = ck
		goto ae
	}
	U = ck
	goto f
q:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eO
	if ab == eO {
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eP {
		goto m
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eQ
	if eQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ab = eN
	goto q
ay:
	eN = 0
	goto ai
bc:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bV
	}
	hT = m.G11
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, cK, hU)
	a = m.M
	if hV == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	bA = Fn5459(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if bA == 0 {
		goto ay
	}
	K = bA
	goto be
bf:
	hZ = m.Env.PyObject_GetAttr(m, K, cL)
	a = m.M
	x = hZ
	goto bg
bW:
	ip = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	N = base.B2i32(ip-iq == 0)
	goto g
az:
	do = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < do {
		ab = a1
		goto q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dp
	if dp != 0 {
		ab = a1
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ab = a1
	goto q
bm:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dn == dm {
		goto m
	}
	a0 = dn
	a1 = dm
	goto az
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a0 = dl
	a1 = x
	goto az
bh:
	h3 = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	ar = h3
	goto bi
bj:
	h7 = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	aU = h7
	goto bk
bl:
	as = *(*int32)(unsafe.Add(a, uint32(x)+8))
	at = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cT {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cT + 1
bX:
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cU + 1
bY:
	bB = 3
	bC = b + 72
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		L = at
		aV = bC
		aW = bB
		X = as
		goto w
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		L = at
		aV = bC
		aW = bB
		X = as
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	L = at
	aV = bC
	aW = bB
	X = as
	goto w
bn:
	ie = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	Y = ie
	goto bo
aA:
	dk = 0
	if bJ < dk {
		e = dk
		f = d
		g = aX
		goto a
	}
	N = bJ
	goto g
an:
	in = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	io = Fn5573(m, in)
	a = m.M
	bJ = io
	goto aA
bp:
	if d == q {
		N = 1
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = m.G35
	if db == ii {
		ij = Fn5596(m, d, q)
		a = m.M
		bJ = ij
		goto aA
	}
	ik = m.G36
	if db != ik {
		goto an
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aZ != bF {
		goto bZ
	}
	au = int32(uint32(aZ) >> 3)
b0:
	if au == 0 {
		N = 1
		goto g
	}
	if au == 1 {
		goto bW
	}
	dh = au<<2 + 8
	bG = au
	bH = d + dh
	bI = q + dh
b1:
	il = *(*int32)(unsafe.Add(a, uint32(bH)))
	im = *(*int32)(unsafe.Add(a, uint32(bI)))
	di = il - im
	if uint32(bG) < 2 {
		goto b2
	}
	dj = -4
	if di == 0 {
		bG = bG + -1
		bH = bH + dj
		bI = bI + dj
		goto b1
	}
b2:
	N = base.B2i32(di == 0)
	goto g
bZ:
	dc = 3
	dd = aZ & dc
	if dd != bF&dc {
		N = 0
		goto g
	}
	de = 0
	df = 3
	dg = int32(uint32(aZ) >> (uint(df) % 32))
	if base.B2i32(dg-int32(uint32(bF)>>(uint(df)%32)) != de)&base.B2i32(dd != 1) != 0 {
		N = de
		goto g
	}
	au = dg
	goto b0
bq:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[88])))
	ex = Fn5675(m, d, jb)
	a = m.M
	if 0 <= ex {
		goto b3
	}
	e = al
	f = d
	g = 778
	goto a
br:
	iu = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	r = iu
	goto bs
bv:
	iA = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	n = iA
	goto bw
by:
	iE = m.Env.PyObject_GetAttr(m, c, dH)
	a = m.M
	Z = iE
	goto bz
bB:
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		goto aB
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aB:
	iJ = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[89])))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if dX == 0 {
		goto b4
	}
	iL = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	y = iL
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	dY = 774
	if y == 0 {
		e = a2
		f = d
		g = dY
		goto a
	}
	iN = m.G31
	if y == iN {
		goto aC
	}
	iO = m.G30
	if y == iO {
		goto aC
	}
	iP = m.G5
	if y != iP {
		goto b6
	}
aC:
	iQ = m.G31
	d1 = base.B2i32(y == iQ)
b7:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d2 {
		goto aD
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d3
	if d3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d4
	if d1 == d4 {
		goto aE
	}
	iR = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[83])))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if d6 == 0 {
		goto b8
	}
	iT = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	o = iT
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	bN = 775
	if o == 0 {
		C = d
		D = bN
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d7 + 1
ca:
	iV = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[80])))
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if d9 == 0 {
		goto cb
	}
	iX = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	aa = iX
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	if aa == 0 {
		e = o
		f = d
		g = bN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	ay = m.Env.PyObject_VectorcallMethod(m, i0, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		goto aF
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eb
	if eb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	ec = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ec {
		goto aG
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ed
	if ed != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto aH
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aH:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	if ay == eg {
		C = d
		D = bN
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eh {
		goto aI
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ei
	if ei != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ej + 1
cd:
	i1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i1
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ek = 0
	az = m.Env.PyObject_VectorcallMethod(m, i3, b+72, int32(-2147483646), ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto aJ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = em
	if em != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if az != 0 {
		goto ce
	}
	e = ek
	f = d
	g = 776
	goto a
b4:
	iM = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	y = iM
	goto b5
b6:
	dZ = 0
	d0 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if d0 < dZ {
		e = dZ
		f = d
		g = dY
		goto a
	}
	d1 = d0
	goto b7
aE:
	i4 = m.G5
	ep = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < ep {
		goto cf
	}
	i5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i5))) = ep + 1
cf:
	eq = *(*int32)(unsafe.Add(a, uint32(w)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = J
	if a3 == 0 {
		goto H
	}
	er = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < er {
		goto H
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = es
	if es != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
H:
	if i == 0 {
		goto I
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < et {
		goto I
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eu
	if eu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	i6 = m.G5
	if j == 0 {
		E = i6
		F = d
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	i7 = m.G5
	if 1073741823 < ev {
		E = i7
		F = d
		goto e
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ew
	i8 = m.G5
	if ew != 0 {
		E = i8
		F = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i9 = m.G5
	E = i9
	F = d
	goto e
b8:
	iU = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	o = iU
	goto b9
cb:
	iY = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	aa = iY
	goto cc
ce:
	en = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < en {
		goto aK
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eo
	if eo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto aE
b3:
	if ex == 0 {
		goto cg
	}
	jc = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[81])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if ez == 0 {
		goto ch
	}
	je = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, c, ey)
	a = m.M
	O = je
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	a4 = 779
	if O == 0 {
		e = al
		f = d
		g = a4
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eA)+56))
	if bO == 0 {
		goto aL
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if jg == 0 {
		goto aL
	}
	eB = m.G5
	aA = m.Env.PySlice_New(m, eB, d, eB)
	a = m.M
	if aA == 0 {
		e = al
		f = d
		g = a4
		goto a
	}
	eC = 0
	jh = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	ji = m.T0[jh].(func(*base.Module, int32, int32, int32) int32)(m, O, aA, eC)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eD {
		goto aM
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eE
	if eE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	if ji < 0 {
		e = eC
		f = d
		g = a4
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eF {
		goto aN
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eG
	if eG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
cg:
	if i == 0 {
		goto J
	}
	eH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eH {
		goto J
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eI
	if eI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if J == 0 {
		goto K
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eJ {
		goto K
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eK
	if eK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if j == 0 {
		U = d
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		U = d
		goto f
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		U = d
		goto f
	}
	hg = d
	goto ae
aL:
	jj = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = jj
	jk = m.G1
	jl = m.G10
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, jk+41347, b)
	a = m.M
	e = al
	f = d
	g = a4
	goto a
ch:
	jf = m.Env.PyObject_GetAttr(m, c, ey)
	a = m.M
	O = jf
	goto ci
aO:
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	if aI == bi {
		goto L
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gy {
		goto L
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gz
	if gz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	if aJ == 0 {
		goto M
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gA {
		goto M
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gB
	if gB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
M:
	if aH == 0 {
		goto N
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
N:
	gE = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	I = *(*int32)(unsafe.Add(a, uint32(gE)))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(gE))) = cl
	if I == cl {
		goto cj
	}
	kx = m.G5
	if I != kx {
		goto ck
	}
cj:
	if I == 0 {
		goto O
	}
	gF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gF {
		goto O
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gG
	if gG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	gJ = 0
	aM = gJ
	gK = cl
	aN = gJ
cl:
	Fn5593(m, aK, b+96, b+92, b+88)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gL {
		goto aP
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gM
	if gM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aP:
	gN = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gK
	if bj == 0 {
		goto P
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gO {
		goto P
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gP
	if gP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
P:
	if aN == 0 {
		goto Q
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gQ {
		goto Q
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gR
	if gR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	if aM == 0 {
		goto R
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gS {
		goto R
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gT
	if gT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bl == 0 {
		goto aQ
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if ky == ap {
		goto aQ
	}
	kz = m.Env.PyException_SetTraceback(m, bl, ap)
	a = m.M
aQ:
	bm = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = bl
	if bm == 0 {
		goto S
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gU {
		goto S
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gV
	if gV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
S:
	if bk == 0 {
		goto T
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gW {
		goto T
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gX
	if gX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
T:
	if ap == 0 {
		goto U
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gY {
		goto U
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gZ
	if gZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
U:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	C = bn
	D = gx
	goto d
h:
	aH = ah
	aI = ai
	gx = aj
	aJ = 0
	goto aO
n:
	ah = 0
	ai = aF
	aj = aG
	goto h
bU:
	if a7 != 0 {
		goto cm
	}
	l = 0
cn:
	jC = m.G64
	ae = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = m.G65
	if l == ae {
		goto V
	}
	A = *(*int32)(unsafe.Add(a, uint32(jD)))
	if l == A {
		goto V
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+84))
	if -1 < jF {
		goto aR
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if jG&64 == 0 {
		goto aR
	}
	if ae == 0 {
		goto co
	}
	aD = 1
	if l == ae {
		t = aD
		goto c
	}
	if l == A {
		t = aD
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if b0 != 0 {
		goto cp
	}
	b1 = l
cq:
	if b1 == 0 {
		goto cr
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	if e6 != ae {
		b1 = e6
		goto cq
	}
	t = aD
c:
	a8 = t
W:
	ff = a8
cs:
	if ff == 0 {
		goto ct
	}
V:
	fg = m.G1
	Fn5456(m, fg+3095, 757, fg+939)
	a = m.M
	Fn5593(m, w, b+108, b+104, b+100)
	a = m.M
	fh = m.Env.PyThreadState_Get(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto aS
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if jM == am {
		goto aS
	}
	jN = m.Env.PyException_SetTraceback(m, ba, am)
	a = m.M
aS:
	bb = *(*int32)(unsafe.Add(a, uint32(fh)+88))
	*(*int32)(unsafe.Add(a, uint32(fh)+88)) = ba
	if bb == 0 {
		goto X
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fi {
		goto X
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fj
	if fj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
X:
	if a9 == 0 {
		goto Y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fk {
		goto Y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fl
	if fl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Y:
	if am == 0 {
		goto Z
	}
	fm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fm {
		goto Z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fn
	if fn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	C = bc
	D = 761
	goto d
ax:
	jx = m.Env.PyErr_GivenExceptionMatches(m, k, ac)
	a = m.M
	if jx == 0 {
		goto cu
	}
	jy = *(*int32)(unsafe.Add(a, uint32(w)+88))
	ad = jy
	goto D
bP:
	eX = 1
	if k == z {
		s = eX
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bW == 0 {
		goto cv
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if 1 <= eY {
		goto cw
	}
	a6 = 0
	goto E
bS:
	ju = m.G14
	if ac == ju {
		s = aC
		goto b
	}
	bV = k
cx:
	if bV == 0 {
		goto cy
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	if eW != z {
		bV = eW
		goto cx
	}
	s = aC
	goto b
bQ:
	eU = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if !(1 <= eU) {
		a6 = 0
		goto E
	}
	bS = bQ + 16
	bT = eU + -1
cz:
	eV = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = base.B2i32(eV == ac) | base.B2i32(eV == z)
	if bU != 0 {
		s = bU
		goto b
	}
	if bT != 0 {
		bS = bS + 4
		bT = bT + -1
		goto cz
	}
	s = bU
	goto b
cy:
	jv = m.G14
	a6 = base.B2i32(z == jv)
	goto E
cv:
	bZ = k
cA:
	if bZ == 0 {
		goto cB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if e1 != z {
		bZ = e1
		goto cA
	}
	s = eX
	goto b
cw:
	bX = bW + 16
	bY = eY + -1
cC:
	eZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	e0 = base.B2i32(eZ == z)
	if eZ == z {
		s = e0
		goto b
	}
	if bY != 0 {
		bX = bX + 4
		bY = bY + -1
		goto cC
	}
	s = e0
	goto b
cB:
	jw = m.G14
	s = base.B2i32(z == jw)
	goto b
cu:
	jz = m.Env.PyErr_GivenExceptionMatches(m, k, z)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(w)+88))
	a7 = jA
	e2 = jz
	goto bT
cm:
	jB = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	l = jB
	goto cn
ct:
	fo = *(*int32)(unsafe.Add(a, uint32(w)+88))
	jO = m.G71
	bd = 757
	aE = 0
	if fo == aE {
		C = aE
		D = bd
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	P = *(*int32)(unsafe.Add(a, uint32(jO)))
	if af == P {
		goto aa
	}
	jP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if fp&67108864 == 0 {
		goto cD
	}
	jQ = Fn5582(m, af, P)
	a = m.M
	cd = jQ
aT:
	fu = 0
	if cd == fu {
		e = fu
		f = aE
		g = bd
		goto a
	}
aa:
	fv = m.G1
	Fn5456(m, fv+3095, 757, fv+939)
	a = m.M
	Fn5593(m, w, b+100, b+104, b+108)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fw {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fw + 1
cE:
	jY = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[81])))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if fy == 0 {
		goto cF
	}
	j0 = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	B = j0
cG:
	fz = 763
	if B == 0 {
		gd = fz
		goto aU
	}
	fA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fA + 1
cH:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	be = m.Env.PyObject_VectorcallMethod(m, j3, b+72, int32(-2147483647), H)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fB {
		goto ab
	}
	ce = fB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		fD = ce
		goto cI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fC {
		goto ab
	}
	fD = fC
cI:
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fE
	if fE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	if be == 0 {
		aF = H
		aG = fz
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fF {
		goto aV
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fG
	if fG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aV:
	j4 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[92])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if fI == 0 {
		goto cJ
	}
	j6 = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, c, fH)
	a = m.M
	h = j6
cK:
	ag = 764
	if h == 0 {
		aF = H
		aG = ag
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j8 = m.G36
	j9 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[93])))
	if fJ != j8 {
		goto cL
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cf&1 == 0 {
		goto cM
	}
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fK {
		u = an
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fK + 1
	u = an
j:
	fU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fU {
		goto aW
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fV
	if fV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	ke = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[92])))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(kf)+76))
	if fX == 0 {
		goto cN
	}
	kg = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, c, fW, u)
	a = m.M
	fY = kg
cO:
	fZ = 0
	if fZ <= fY {
		goto cP
	}
	ah = fZ
	ai = u
	aj = ag
	goto h
aR:
	jK = m.Env.PyErr_GivenExceptionMatches(m, l, ae)
	a = m.M
	if jK != 0 {
		goto V
	}
	jL = m.Env.PyErr_GivenExceptionMatches(m, l, A)
	a = m.M
	ff = jL
	goto cs
co:
	fa = 1
	if l == A {
		t = fa
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if b6 == 0 {
		goto cQ
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if 1 <= fb {
		goto cR
	}
	a8 = 0
	goto W
cr:
	jH = m.G14
	if ae == jH {
		t = aD
		goto c
	}
	b5 = l
cS:
	if b5 == 0 {
		goto cT
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b5)+128))
	if e9 != A {
		b5 = e9
		goto cS
	}
	t = aD
	goto c
cp:
	e7 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if !(1 <= e7) {
		a8 = 0
		goto W
	}
	b2 = b0 + 16
	b3 = e7 + -1
cU:
	e8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = base.B2i32(e8 == ae) | base.B2i32(e8 == A)
	if b4 != 0 {
		t = b4
		goto c
	}
	if b3 != 0 {
		b2 = b2 + 4
		b3 = b3 + -1
		goto cU
	}
	t = b4
	goto c
cT:
	jI = m.G14
	a8 = base.B2i32(A == jI)
	goto W
cQ:
	b9 = l
cV:
	if b9 == 0 {
		goto cW
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	if fe != A {
		b9 = fe
		goto cV
	}
	t = fa
	goto c
cR:
	b7 = b6 + 16
	b8 = fb + -1
cX:
	fc = *(*int32)(unsafe.Add(a, uint32(b7)))
	fd = base.B2i32(fc == A)
	if fc == A {
		t = fd
		goto c
	}
	if b8 != 0 {
		b7 = b7 + 4
		b8 = b8 + -1
		goto cX
	}
	t = fd
	goto c
cW:
	jJ = m.G14
	t = base.B2i32(A == jJ)
	goto c
cD:
	jR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+84))
	if -1 < jS {
		goto r
	}
	if -1 < fp {
		goto r
	}
	jT = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if jT&1073741824 == 0 {
		goto r
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if jU&64 == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if ca == 0 {
		goto cY
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if fq < 1 {
		C = aE
		D = bd
		goto d
	}
	cb = ca + 16
	fr = fq
cZ:
	jV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if jV == P {
		goto aa
	}
	fs = fr + -1
	if fs == 0 {
		C = aE
		D = bd
		goto d
	}
	cb = cb + 4
	fr = fs
	goto cZ
r:
	jX = m.Env.PyErr_GivenExceptionMatches(m, af, P)
	a = m.M
	cd = jX
	goto aT
cY:
	cc = af
c0:
	if cc == 0 {
		goto c1
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if ft != P {
		cc = ft
		goto c0
	}
	goto aa
c1:
	jW = m.G14
	cd = base.B2i32(P == jW)
	goto aT
cF:
	j1 = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	B = j1
	goto cG
c2:
	ge = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ge {
		goto aX
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gf
	if gf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aX:
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gg {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gg + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	gh = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	gi = 0
	bg = m.Env.PyObject_VectorcallMethod(m, kt, b+72, int32(-2147483645), gi)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto aY
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gk
	if gk != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if bg != 0 {
		goto c4
	}
	aF = gi
	aG = 768
	goto n
aU:
	aF = 0
	aG = gd
	goto n
cJ:
	j7 = m.Env.PyObject_GetAttr(m, c, fH)
	a = m.M
	h = j7
	goto cK
c5:
	fR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fL != 0 {
		goto c6
	}
	fS = fR
c7:
	fT = m.Env.PyLong_FromLong(m, fS+1)
	a = m.M
	if fT == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fT
	goto j
cL:
	kd = m.G35
	if fJ != kd {
		goto c8
	}
	kD = *(*float64)(unsafe.Add(a, uint32(h)+8))
	fP = m.Env.PyFloat_FromDouble(m, base.F64_add(kD, float64(1)))
	a = m.M
	if fP == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fP
	goto j
cM:
	fL = cf & 2
	fM = int32(uint32(cf) >> 3)
	if fM == 1 {
		goto c5
	}
	if fM != 2 {
		goto c9
	}
	kB = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	kC = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	ho = kB<<30 | kC
	if fL != 0 {
		goto da
	}
	hp = ho
db:
	fN = m.Env.PyLong_FromLongLong(m, hp+1)
	a = m.M
	if fN == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fN
	goto j
c9:
	ka = m.G36
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+48))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	fO = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, h, an)
	a = m.M
	if fO == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fO
	goto j
da:
	hp = 0 - ho
	goto db
c8:
	fQ = m.Env.PyNumber_InPlaceAdd(m, h, an)
	a = m.M
	if fQ == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fQ
	goto j
c6:
	fS = 0 - fR
	goto c7
cN:
	kh = m.Env.PyObject_SetAttr(m, c, fW, u)
	a = m.M
	fY = kh
	goto cO
cP:
	f0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f0 {
		goto aZ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f1
	if f1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aZ:
	ki = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[83])))
	kj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if f3 == 0 {
		goto dc
	}
	kk = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, c, f2)
	a = m.M
	p = kk
dd:
	cg = 767
	ch = 0
	if p == ch {
		aF = ch
		aG = cg
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f4 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f4 + 1
de:
	km = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[80])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if f6 == 0 {
		goto df
	}
	ko = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, c, f5)
	a = m.M
	ao = ko
dg:
	if ao != 0 {
		goto dh
	}
	aH = p
	aI = ch
	gx = cg
	aJ = p
	goto aO
dc:
	kl = m.Env.PyObject_GetAttr(m, c, f2)
	a = m.M
	p = kl
	goto dd
df:
	kp = m.Env.PyObject_GetAttr(m, c, f5)
	a = m.M
	ao = kp
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	bf = m.Env.PyObject_VectorcallMethod(m, kr, b+72, int32(-2147483646), int32(0))
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f7 {
		goto a0
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f8
	if f8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a0:
	f9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < f9 {
		goto a1
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ga
	if ga != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a1:
	gb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gb {
		goto a2
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gc
	if gc != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	if bf != 0 {
		goto c2
	}
	gd = cg
	goto aU
c4:
	gl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gl {
		goto a3
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gm
	if gm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a3:
	gn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gn {
		goto a4
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gp
	if gp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a4:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5428(m, ku)
	a = m.M
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	kv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5428(m, kv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	kw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn5428(m, kw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	goto p
ck:
	cm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gH {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gH + 1
di:
	aL = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aL != 0 {
		goto dj
	}
	cn = 0
a5:
	aM = cn
	gK = I
	aN = cm
	goto cl
dj:
	gI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gI {
		cn = aL
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gI + 1
	cn = aL
	goto a5
}
func Fn8480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	iF = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 42795
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw + 98896
	e7 = m.G10
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, aw+98279, c)
	a = m.M
f:
	eV = m.G1
	Fn8378(m, eV+42764, 403, eV+1789)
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
	Fn8378(m, eQ+42764, e, eQ+1789)
	a = m.M
	af = 0
	goto t
b:
	fa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[97])))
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
	e3 = Fn8419(m, l3, l1+l2<<2, c+56, c+52, l2, aO, e2+42795)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au + 42795
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = au + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au + 98896
	e4 = m.G10
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, au+98279, c+32)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[98])))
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
	be = Fn8448(m, y, Z)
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
	bj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[98])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[97])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[97])))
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
	ij = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[99])))
	aY = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[100])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[101])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[97])))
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
		fs = Fn8460(m, r, B)
		a = m.M
		C = fs
		goto P
	}
bd:
	ft = Fn8461(m, r, B)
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
	bv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[102])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[97])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[103])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[98])))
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
	fC = m.G36
	fD = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[104])))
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
	fJ = m.G35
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
	fF = m.G36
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
	bI = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[97])))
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
		fV = Fn8460(m, s, D)
		a = m.M
		f = fV
		goto W
	}
bF:
	fW = Fn8461(m, s, D)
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
	bT = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[105])))
	if f == bT {
		az = bS
		goto m
	}
	fY = m.G5
	if f == fY {
		goto Z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f0 = m.G17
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
	b0 = Fn8437(m, ga)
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
	ck = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[98])))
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
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[106])))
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
	gj = m.G20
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
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[107])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[97])))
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
		gy = Fn8460(m, u, E)
		a = m.M
		g = gy
		goto ae
	}
b3:
	gz = Fn8461(m, u, E)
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
	cx = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[108])))
	if g == cx {
		aD = cw
		goto y
	}
	gB = m.G5
	if g == gB {
		goto ah
	}
	gC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gD = m.G17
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
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[109])))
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
	cD = Fn8437(m, gN)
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
	cM = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[98])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[97])))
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
		g2 = Fn8460(m, v, G)
		a = m.M
		h = g2
		goto am
	}
cs:
	g3 = Fn8461(m, v, G)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[110])))
	if h == cZ {
		aF = cY
		goto z
	}
	g5 = m.G5
	if h == g5 {
		goto ap
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g7 = m.G17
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
	c9 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[97])))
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
	c6 = Fn8437(m, hh)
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
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[100])))
	dB = Fn8375(m, hX)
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
	de = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[98])))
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
	hm = m.G36
	hn = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[104])))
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
	ht = m.G35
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
	hp = m.G36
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
	df = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[97])))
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
		hF = Fn8460(m, w, H)
		a = m.M
		i = hF
		goto at
	}
c1:
	hG = Fn8461(m, w, H)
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
	dq = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[111])))
	if i == dq {
		aH = dp
		goto r
	}
	hI = m.G5
	if i == hI {
		goto aw
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hK = m.G17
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
	dw = Fn8437(m, hU)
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
	dC = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[98])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[97])))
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
		h8 = Fn8460(m, x, I)
		a = m.M
		J = h8
		goto ay
	}
dm:
	h9 = Fn8461(m, x, I)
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
	dO = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[112])))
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
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[113])))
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
	il = m.G11
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, d4, im)
	a = m.M
	if in == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	d5 = Fn8384(m, aY)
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
	it = m.G43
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
	eg = Fn8385(m, ap, ef, ee)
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
	aK = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[110])))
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
func Fn8481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, gy, gz, gA, gB, b3, b4, gC, gD, b5, b6, gE, gF, b7, b8 int64
	var gG, b, bl, gH, bm, bn, b9, bo, ca, bp, cb, bq, cc, gI, gJ, cd int32
	var gK, ce, gL, cf, au, gM, br, gN, bs, gO, aV, cg, bt, bu, ch, bv int32
	var ci, bw, cj, gP, ck, gQ, cl, av, gR, cm, cn, gS, gT, gU, L, gV int32
	var co, gW, f, c, gX, cp, gY, gZ, x, h, g0, cq, g1, cr, g2, g3 int32
	var N, cs, bx, ct, cu, cv, cw, g4, g5, g6, g7, e, cx, cy, cz, cA int32
	var aw, g8, cB, g9, ha, by, cC, hb, bz, cD, bA, O, hc, hd, he, hf int32
	var hg, aW, cE, cF, hh, cG, hi, aX, bB, cH, cI, cJ, cK, cL, ax, cM int32
	var bC, bD, bE, hj, hk, bF, cN, hl, bG, cO, hm, bH, cP, bI, P, hn int32
	var ho, hp, hq, hr, aY, cQ, cR, hs, ht, hu, hv, hw, cS, hx, cT, bJ int32
	var hy, hz, hA, cU, cV, hB, hC, hD, hE, cW, hF, hG, hH, hI, Q, hJ int32
	var hK, hL, hM, hN, aZ, cX, cY, bK, bL, aa, cZ, hO, hP, bM, g, c0 int32
	var c1, hQ, bN, c2, hR, hS, d, hT, bO, c3, hU, hV, c4, hW, hX, c5 int32
	var hY, c6, hZ, h0, t, c7, h1, h2, al, bP, c8, c9, da, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, db, dc, ib, am, ab, dd, de, ic, df, id, dg int32
	var ie, ig, dh, di, dj, dk, ih, ii, ij, dl, an, ik, dm, il, dn, im int32
	var in, F, io, do, ip, dp, iq, ir, ak, a0, bQ, dq, dr, ds, ao, dt int32
	var du, dv, dw, dx, is, a1, it, a2, iu, iv, y, iw, dy, ix, dz, iy int32
	var iz, R, dA, dB, dC, dD, iA, iB, iC, iD, z, dE, dF, dG, dH, dI int32
	var a3, dJ, iE, iF, iG, iH, A, iI, dK, iJ, dL, iK, iL, S, dM, dN int32
	var dO, dP, dQ, iM, iN, iO, iP, ac, dR, dS, dT, dU, dV, dW, dX, iQ int32
	var dY, iR, dZ, iS, iT, u, d0, iU, iV, ap, bR, d1, d2, d3, iW, iX int32
	var iY, iZ, i0, i1, i2, i3, d4, d5, i4, d6, i5, d7, i6, i7, B, i8 int32
	var d8, i9, d9, ja, jb, T, ea, eb, ec, ed, ee, jc, jd, je, jf, i int32
	var ef, eg, eh, ei, ej, jg, ek, jh, ji, jj, jk, ay, bS, el, em, jl int32
	var en, jm, jn, jo, jp, jq, eo, jr, ep, js, az, eq, jt, er, es, et int32
	var ju, a4, eu, ev, ew, ex, jv, jw, U, ey, ez, eA, a5, eB, jx, jy int32
	var jz, eC, jA, eD, jB, jC, C, jD, eE, jE, eF, jF, jG, V, eG, eH int32
	var eI, eJ, eK, jH, jI, jJ, jK, j, eL, eM, eN, eO, eP, jL, eQ, jM int32
	var jN, jO, jP, aA, bT, eR, eS, jQ, eT, jR, jS, jT, jU, jV, eU, jW int32
	var eV, jX, aB, eW, jY, eX, aC, eY, eZ, jZ, e0, j0, e1, j1, j2, D int32
	var j3, e2, j4, e3, j5, j6, W, e4, e5, e6, e7, e8, j7, j8, j9, ka int32
	var E, e9, fa, fb, fc, fd, a6, fe, kb, kc, ff, fg, fh, fi, fj, fk int32
	var aq, ad, fl, fm, kd, fn, ke, fo, kf, kg, fp, fq, fr, fs, ft, kh int32
	var bU, ki, aD, fu, fv, kj, kk, kl, fw, X, km, fx, kn, fy, ko, kp int32
	var Y, fz, fA, kq, kr, bV, bW, fB, fC, fD, fE, aE, ar, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, ae, ks, fQ, kt, fR, ku, kv, v int32
	var fS, kw, kx, as, bX, fT, fU, fV, ky, kz, kA, kB, kC, kD, kE, kF int32
	var fW, fX, kG, at, af, fY, fZ, kH, f0, kI, f1, kJ, kK, f2, f3, f4 int32
	var f5, f6, bY, bZ, b0, ag, ah, ai, aj, a7, a8, a9, ba, bb, f7, f8 int32
	var aF, aG, aH, aI, p, q, r, s, f9, ga, aJ, aK, aL, aM, aN, G int32
	var H, I, J, K, gb, gc, k, l, n, o, gd, aO, aP, aQ, ge, gf int32
	var w, Z, bc, gg, gh, bd, gi, gj, be, gk, gl, bf, gm, gn, b1, bg int32
	var kL, kM, kN, bh, gp, gq, bi, gr, gs, bj, gt, gu, bk, gv, gw, gx int32
	var aR, aS int32
	var kO, kP, aT, aU, kQ, kR, kS float64
	_, _, _ = gR, gU, kN
	b2 = 0
	gG = m.G0
	b = gG - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	bl = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gH
	gy = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gz
	if l3 == 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto y
	}
	if bm == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 72502
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 24710
	gR = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aZ
	}
	cm = av + 5792
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	if l2 < 3 {
		goto a1
	}
	cn = 4
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, av+98279, b)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bi == 0 {
		goto z
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gr {
		goto z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gs
	if gs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bj == 0 {
		goto A
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gt {
		goto A
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gu
	if gu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
A:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bk == 0 {
		goto B
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gv {
		goto B
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gw
	if gw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	gx = m.G1
	Fn8378(m, gx+72471, 426, gx+1789)
	a = m.M
	aR = b
	aS = 0
q:
	m.G0 = aR + 112
	return aS
y:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bh == 0 {
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gp {
		goto p
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gq
	if gq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto p
C:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg + 72502
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bg + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg + 24710
	kL = m.G10
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, bg+98279, b+32)
	a = m.M
	goto y
h:
	gV = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[98])))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cp == 0 {
		goto a3
	}
	gY = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	x = gY
a4:
	h = 0
	if x != 0 {
		goto a5
	}
	k = b
	l = 0
	n = 439
	o = h
b:
	gd = m.G1
	Fn8378(m, gd+72471, n, gd+1789)
	a = m.M
	aO = k
	aP = l
	aQ = o
a6:
	if aP == 0 {
		w = aO
		Z = aQ
		goto k
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ge {
		w = aO
		Z = aQ
		goto k
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gf
	if gf != 0 {
		w = aO
		Z = aQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	w = aO
	Z = aQ
k:
	bc = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if bc == 0 {
		goto D
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gg {
		goto D
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gh
	if gh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
D:
	bd = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if bd == 0 {
		goto E
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gi {
		goto E
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gj
	if gj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if be == 0 {
		goto F
	}
	gk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gk {
		goto F
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gl
	if gl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if bf == 0 {
		aR = w
		aS = Z
		goto q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gm {
		aR = w
		aS = Z
		goto q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gn
	if gn != 0 {
		aR = w
		aS = Z
		goto q
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aR = w
	aS = Z
	goto q
N:
	switch l2 + -3 {
	case 0:
		bt = 0
		goto S
	case 1:
		goto a7
	default:
		goto aY
	}
O:
	gI = m.G1
	gJ = Fn8419(m, l3, l1+l2<<2, b+64, b+96, l2, bm, gI+72502)
	a = m.M
	if gJ < 0 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cd != 0 {
		au = cd
		goto a8
	}
	gK = m.G31
	ce = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ce {
		goto a9
	}
	gL = m.G31
	*(*int32)(unsafe.Add(a, uint32(gL))) = ce + 1
a9:
	cf = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	au = cf
a8:
	if 2 < uint32(l2) {
		L = au
		goto h
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gM != 0 {
		goto ba
	}
	b1 = l2
	goto C
P:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cc + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	goto O
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cb {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	goto P
R:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ca + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	goto Q
aX:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b9 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b9 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	goto R
ba:
	br = l2 + 1
	if br == 3 {
		L = au
		goto h
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b+96+br<<2)))
	if gN == 0 {
		b1 = br
		goto C
	}
	bs = l2 + 2
	if bs == 3 {
		L = au
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b+96+bs<<2)))
	if gO == 0 {
		b1 = bs
		goto C
	}
	L = au
	goto h
S:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ch {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ch + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ci {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ci + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cj {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cj + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	if bt != 0 {
		L = bt
		goto h
	}
	gP = m.G31
	ck = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < ck {
		goto bi
	}
	gQ = m.G31
	*(*int32)(unsafe.Add(a, uint32(gQ))) = ck + 1
bi:
	cl = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	L = cl
	goto h
a7:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cg {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cg + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	bt = aV
	goto S
aZ:
	cm = av + 6863
	goto a0
a1:
	cn = 3
	goto a2
a3:
	gZ = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	x = gZ
	goto a4
a5:
	g0 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[97])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cr == 0 {
		goto bk
	}
	g2 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	N = g2
bl:
	cs = 439
	bx = 0
	if N == bx {
		bY = x
		bZ = bx
		b0 = cs
		goto G
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(ct)+56))
	if cv == 0 {
		goto T
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw == 0 {
		goto T
	}
	g4 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, x, N)
	a = m.M
	e = g4
U:
	if e == 0 {
		ag = x
		ah = N
		ai = bx
		aj = cs
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g8 = m.G35
	if aw != g8 {
		goto bm
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g9 = m.G35
	if cB != g9 {
		goto bn
	}
	kO = *(*float64)(unsafe.Add(a, uint32(e)+8))
	kP = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_eq(kO, kP) != 0 {
		goto d
	}
	g = 1
a:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		goto X
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	if g == 0 {
		goto bo
	}
	hQ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[117])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < c2 {
		w = b
		Z = bN
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = c2 + 1
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[117])))
	w = b
	Z = hS
	goto k
bk:
	g3 = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	N = g3
	goto bl
f:
	gb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gb {
		k = H
		l = I
		n = J
		o = K
		goto b
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gc
	if gc != 0 {
		k = H
		l = I
		n = J
		o = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = H
	l = I
	n = J
	o = K
	goto b
r:
	if aJ == 0 {
		k = aK
		l = aL
		n = aM
		o = aN
		goto b
	}
	G = aJ
	H = aK
	I = aL
	J = aM
	K = aN
	goto f
c:
	f9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f9 {
		aJ = p
		aK = b
		aL = r
		aM = s
		aN = h
		goto r
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ga
	if ga != 0 {
		aJ = p
		aK = b
		aL = r
		aM = s
		aN = h
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aJ = p
	aK = b
	aL = r
	aM = s
	aN = h
	goto r
s:
	if aG == 0 {
		aJ = aF
		aK = b
		aL = aH
		aM = aI
		aN = h
		goto r
	}
	p = aF
	q = aG
	r = aH
	s = aI
	goto c
Y:
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f7 {
		aF = a8
		aG = a9
		aH = ba
		aI = bb
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f8
	if f8 != 0 {
		aF = a8
		aG = a9
		aH = ba
		aI = bb
		goto s
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aF = a8
	aG = a9
	aH = ba
	aI = bb
	goto s
e:
	a7 = ag
	a8 = 0
	a9 = ah
	ba = ai
	bb = aj
	goto Y
G:
	ag = bY
	ah = 0
	ai = bZ
	aj = b0
	goto e
T:
	if cu == 0 {
		goto bp
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if g5 != 0 {
		g6 = Fn8460(m, x, N)
		a = m.M
		e = g6
		goto U
	}
bp:
	g7 = Fn8461(m, x, N)
	a = m.M
	e = g7
	goto U
H:
	G = e
	H = b
	I = 0
	J = 439
	K = h
	goto f
I:
	g = base.B2i32(bM != 0)
	goto a
d:
	g = 0
	goto a
bq:
	hO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bM = hO - hP
	goto I
g:
	cZ = 0
	if cZ <= aa {
		g = aa
		goto a
	}
	G = e
	H = b
	I = cZ
	J = 439
	K = h
	goto f
J:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	aa = bL
	goto g
i:
	Q = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if Q == 0 {
		goto H
	}
	hJ = m.G31
	if Q == hJ {
		goto Z
	}
	hK = m.G30
	if Q == hK {
		goto Z
	}
	hL = m.G5
	if Q != hL {
		goto br
	}
Z:
	hM = m.G31
	aZ = base.B2i32(Q == hM)
bs:
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		aa = aZ
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY
	if cY != 0 {
		aa = aZ
		goto g
	}
	bK = Q
	bL = aZ
	goto J
bm:
	hh = m.G36
	if aw != hh {
		goto bt
	}
	if e == f {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hi = m.G36
	if cG != hi {
		goto bu
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aX != bB {
		goto bv
	}
	ax = int32(uint32(aX) >> 3)
bw:
	if ax != 0 {
		goto bx
	}
	g = 0
	goto a
bn:
	ha = m.G36
	if cB != ha {
		goto i
	}
	aT = *(*float64)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(by) {
		goto by
	}
	cC = 1
	hb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_eq(aT, base.F64_convert_i32_s(hb*(cC-by&3))) != 0 {
		goto d
	}
	g = cC
	goto a
by:
	bz = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aT)<<1) {
		g = bz
		goto a
	}
	cD = by & 3
	if base.F64_ge(aT, float64(0)) == 0 {
		goto bz
	}
	bA = 1
	if uint32(bA) < uint32(cD) {
		g = bA
		goto a
	}
	if base.F64_lt(aT, float64(1.073741824e+09)) != 0 {
		g = bA
		goto a
	}
bA:
	O = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if O == 0 {
		goto H
	}
	hc = m.G31
	if O == hc {
		goto aa
	}
	hd = m.G30
	if O == hd {
		goto aa
	}
	he = m.G5
	if O != he {
		goto bB
	}
aa:
	hf = m.G31
	aW = base.B2i32(O == hf)
bC:
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cE {
		aa = aW
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cF
	if cF == 0 {
		bK = O
		bL = aW
		goto J
	}
	aa = aW
	goto g
bz:
	if cD == 0 {
		g = bz
		goto a
	}
	if base.F64_gt(aT, float64(-1.073741824e+09)) != 0 {
		g = bz
		goto a
	}
	goto bA
bB:
	hg = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	aW = hg
	goto bC
bt:
	hs = m.G17
	if aw != hs {
		goto bD
	}
	if e == f {
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hu = m.G17
	if ht != hu {
		goto i
	}
	hv = m.Env.PyUnicode_Equal(m, e, f)
	a = m.M
	g = base.B2i32(hv == 0)
	goto a
bu:
	hl = m.G35
	if cG != hl {
		goto i
	}
	aU = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bG) {
		goto bE
	}
	cO = 1
	hm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_eq(aU, base.F64_convert_i32_s(hm*(cO-bG&3))) != 0 {
		goto d
	}
	g = cO
	goto a
bv:
	cH = 3
	cI = aX & cH
	if cI != bB&cH {
		g = 1
		goto a
	}
	cJ = 1
	cK = 3
	cL = int32(uint32(aX) >> (uint(cK) % 32))
	if base.B2i32(cL-int32(uint32(bB)>>(uint(cK)%32)) != 0)&base.B2i32(cI != cJ) != 0 {
		g = cJ
		goto a
	}
	ax = cL
	goto bw
bx:
	if ax == 1 {
		goto bq
	}
	cM = ax<<2 + 8
	bC = ax
	bD = e + cM
	bE = f + cM
bF:
	hj = *(*int32)(unsafe.Add(a, uint32(bD)))
	hk = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = hj - hk
	if uint32(bC) < 2 {
		bM = bF
		goto I
	}
	cN = -4
	if bF == 0 {
		bC = bC + -1
		bD = bD + cN
		bE = bE + cN
		goto bF
	}
	bM = bF
	goto I
bE:
	bH = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aU)<<1) {
		g = bH
		goto a
	}
	cP = bG & 3
	if base.F64_ge(aU, float64(0)) == 0 {
		goto bG
	}
	bI = 1
	if uint32(bI) < uint32(cP) {
		g = bI
		goto a
	}
	if base.F64_lt(aU, float64(1.073741824e+09)) != 0 {
		g = bI
		goto a
	}
bH:
	P = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if P == 0 {
		goto H
	}
	hn = m.G31
	if P == hn {
		goto ab
	}
	ho = m.G30
	if P == ho {
		goto ab
	}
	hp = m.G5
	if P != hp {
		goto bI
	}
ab:
	hq = m.G31
	aY = base.B2i32(P == hq)
bJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cQ {
		aa = aY
		goto g
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cR
	if cR == 0 {
		bK = P
		bL = aY
		goto J
	}
	aa = aY
	goto g
bG:
	if cP == 0 {
		g = bH
		goto a
	}
	if base.F64_gt(aU, float64(-1.073741824e+09)) != 0 {
		g = bH
		goto a
	}
	goto bH
bI:
	hr = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	aY = hr
	goto bJ
bD:
	hw = m.G37
	if aw != hw {
		goto bK
	}
	if e == f {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hx = m.G37
	if cS != hx {
		goto bL
	}
	cT = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bJ != hy {
		g = cT
		goto a
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if hz != hA {
		g = cT
		goto a
	}
	cU = 1
	if bJ == cU {
		goto d
	}
	cV = 16
	hB = m.Env.Memcmp(m, e+cV, f+cV, bJ)
	a = m.M
	if hB != 0 {
		g = cU
		goto a
	}
	goto d
bK:
	hE = m.G38
	if aw != hE {
		goto i
	}
	if e == f {
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hF = m.G38
	if cW != hF {
		goto bM
	}
	hG = Fn8483(m, e, f)
	a = m.M
	g = hG
	goto a
bL:
	hC = m.G38
	if cS != hC {
		goto i
	}
	hD = Fn8482(m, e, f)
	a = m.M
	g = hD
	goto a
bM:
	hH = m.G37
	if cW != hH {
		goto i
	}
	hI = Fn8484(m, e, f)
	a = m.M
	g = hI
	goto a
br:
	hN = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	aZ = hN
	goto bs
bo:
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		k = b
		l = 0
		n = 442
		o = h
		goto b
	}
	hT = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[117])))
	c3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c3 {
		c4 = bO
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c3 + 1
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[117])))
	c4 = hV
bN:
	hW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hW))) = c4
	hX = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[97])))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if c6 == 0 {
		goto bO
	}
	hZ = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	t = hZ
bP:
	if t != 0 {
		goto bQ
	}
	k = b
	l = d
	n = 444
	o = h
	goto b
bO:
	h0 = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	t = h0
	goto bP
bQ:
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h1 = m.G36
	h2 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[104])))
	if c7 != h1 {
		goto bR
	}
	bP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bP&1 == 0 {
		goto bS
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		ab = al
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c8 + 1
	ab = al
ac:
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dd {
		goto ad
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	ic = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[97])))
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(id)+76))
	if dg == 0 {
		goto bT
	}
	ie = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, c, df, ab)
	a = m.M
	dh = ie
bU:
	di = 0
	if di <= dh {
		goto bV
	}
	p = di
	q = ab
	r = d
	s = 444
	goto c
l:
	if am != 0 {
		ab = am
		goto ac
	}
	G = t
	H = b
	I = d
	J = 444
	K = h
	goto f
bW:
	db = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if c9 != 0 {
		goto bX
	}
	dc = db
bY:
	ib = m.Env.PyLong_FromLong(m, dc+1)
	a = m.M
	am = ib
	goto l
bR:
	h8 = m.G35
	if c7 != h8 {
		goto bZ
	}
	kQ = *(*float64)(unsafe.Add(a, uint32(t)+8))
	h9 = m.Env.PyFloat_FromDouble(m, base.F64_add(kQ, float64(1)))
	a = m.M
	am = h9
	goto l
bS:
	c9 = bP & 2
	da = int32(uint32(bP) >> 3)
	if da == 1 {
		goto bW
	}
	if da != 2 {
		goto b0
	}
	gA = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	gB = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	b3 = gA<<30 | gB
	if c9 != 0 {
		goto b1
	}
	b4 = b3
b2:
	h3 = m.Env.PyLong_FromLongLong(m, b4+1)
	a = m.M
	am = h3
	goto l
b0:
	h4 = m.G36
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+48))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, t, al)
	a = m.M
	am = h7
	goto l
b1:
	b4 = 0 - b3
	goto b2
bZ:
	ia = m.Env.PyNumber_InPlaceAdd(m, t, al)
	a = m.M
	am = ia
	goto l
bX:
	dc = 0 - db
	goto bY
bT:
	ig = m.Env.PyObject_SetAttr(m, c, df, ab)
	a = m.M
	dh = ig
	goto bU
bV:
	dj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dj {
		goto ae
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dk
	if dk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	ih = m.G5
	ii = m.G30
	ij = m.G31
	dl = base.B2i32(L == ij)
	an = 0
m:
	ik = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[97])))
	il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if dn == 0 {
		goto b3
	}
	im = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, c, dm)
	a = m.M
	F = im
b4:
	if F != 0 {
		goto b5
	}
	k = b
	l = d
	n = 445
	o = h
	goto b
b3:
	in = m.Env.PyObject_GetAttr(m, c, dm)
	a = m.M
	F = in
	goto b4
b5:
	io = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[98])))
	ip = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if dp == 0 {
		goto b6
	}
	iq = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, do)
	a = m.M
	ak = iq
b7:
	a0 = 445
	bQ = 0
	if ak == bQ {
		p = bQ
		q = F
		r = d
		s = a0
		goto c
	}
	dq = m.Env.PyObject_Size(m, ak)
	a = m.M
	if dq != -1 {
		goto b8
	}
	p = ak
	q = F
	r = d
	s = a0
	goto c
b6:
	ir = m.Env.PyObject_GetAttr(m, c, do)
	a = m.M
	ak = ir
	goto b7
b8:
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dr {
		goto af
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ds
	if ds != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	ao = m.Env.PyLong_FromSsize_t(m, dq)
	a = m.M
	if ao == 0 {
		p = bQ
		q = F
		r = d
		s = a0
		goto c
	}
	dt = Fn8448(m, F, ao)
	a = m.M
	if !(0 <= dt) {
		p = ao
		q = F
		r = d
		s = a0
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto ag
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ag:
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto ah
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ah:
	if dt == 0 {
		goto t
	}
	is = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[98])))
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if an == 0 {
		goto b9
	}
	if a2 == 0 {
		goto ca
	}
	iu = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	y = iu
cb:
	if y != 0 {
		goto cc
	}
	k = b
	l = d
	n = 447
	o = h
	goto b
ai:
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
	an = f6
	goto m
j:
	ks = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[97])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fR == 0 {
		goto cd
	}
	ku = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, c, fQ)
	a = m.M
	v = ku
ce:
	if v != 0 {
		goto cf
	}
	k = b
	l = d
	n = 459
	o = h
	goto b
aj:
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
	ae = 0
	goto j
ak:
	fM = 0
	fN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fN {
		ae = fM
		goto j
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fO
	if fO != 0 {
		ae = fM
		goto j
	}
	fP = z
	goto aj
t:
	ft = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[99])))
	bU = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[100])))
	ki = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, kh, bU, ki)
	a = m.M
	if aD == 0 {
		goto cg
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fu {
		X = aD
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fu + 1
	X = aD
al:
	km = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[101])))
	kn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fy == 0 {
		goto ch
	}
	ko = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, X, fx)
	a = m.M
	Y = ko
ci:
	if Y != 0 {
		goto cj
	}
	p = 0
	q = X
	r = d
	s = 461
	goto c
b9:
	if a2 == 0 {
		goto ck
	}
	iG = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	A = iG
cl:
	if A != 0 {
		goto cm
	}
	k = b
	l = d
	n = 449
	o = h
	goto b
ca:
	iv = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	y = iv
	goto cb
cc:
	iw = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[97])))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if dz == 0 {
		goto cn
	}
	iy = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	R = iy
co:
	if R != 0 {
		goto cp
	}
	G = y
	H = b
	I = d
	J = 447
	K = h
	goto f
cn:
	iz = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	R = iz
	goto co
cp:
	dA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if dC == 0 {
		goto am
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if dD == 0 {
		goto am
	}
	iA = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, y, R)
	a = m.M
	z = iA
an:
	if z != 0 {
		goto cq
	}
	p = y
	q = R
	r = d
	s = 447
	goto c
am:
	if dB == 0 {
		goto cr
	}
	iB = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if iB != 0 {
		iC = Fn8460(m, y, R)
		a = m.M
		z = iC
		goto an
	}
cr:
	iD = Fn8461(m, y, R)
	a = m.M
	z = iD
	goto an
cq:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto ap
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dI <= a3 {
		goto aq
	}
	if a3 <= dI>>1 {
		goto aq
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dJ + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3 + 1
	iE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iE+a3<<2))) = z
	goto ak
aq:
	iF = m.Env.PyList_Append(m, d, z)
	a = m.M
	if iF != -1 {
		goto ak
	}
	ag = z
	ah = 0
	ai = d
	aj = 447
	goto e
ck:
	iH = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	A = iH
	goto cl
cm:
	iI = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[97])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if dL == 0 {
		goto ct
	}
	iK = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	S = iK
cu:
	dM = 449
	if S == 0 {
		bY = A
		bZ = d
		b0 = dM
		goto G
	}
	dN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+52))
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+56))
	if dP == 0 {
		goto ar
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if dQ == 0 {
		goto ar
	}
	iM = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	ac = iM
as:
	if ac == 0 {
		ag = A
		ah = S
		ai = d
		aj = dM
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dR {
		goto at
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dS
	if dS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		goto au
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dU
	if dU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	dV = m.Env.PySequence_Contains(m, gW, ac)
	a = m.M
	if 0 <= dV {
		goto cv
	}
	G = ac
	H = b
	I = d
	J = 449
	K = h
	goto f
ct:
	iL = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	S = iL
	goto cu
ar:
	if dO == 0 {
		goto cw
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	if iN != 0 {
		iO = Fn8460(m, A, S)
		a = m.M
		ac = iO
		goto as
	}
cw:
	iP = Fn8461(m, A, S)
	a = m.M
	ac = iP
	goto as
cv:
	dW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	if dV != 1 {
		goto cx
	}
	iQ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[97])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if dZ == 0 {
		goto cy
	}
	iS = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, c, dY)
	a = m.M
	u = iS
cz:
	if u != 0 {
		goto cA
	}
	k = b
	l = d
	n = 450
	o = h
	goto b
K:
	fl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fl {
		goto aw
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fm
	if fm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	kd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[97])))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(ke)+76))
	if fo == 0 {
		goto cB
	}
	kf = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, c, fn, ad)
	a = m.M
	fp = kf
cC:
	fq = 0
	if fq <= fp {
		goto cD
	}
	p = fq
	q = ad
	r = d
	s = 450
	goto c
n:
	if aq != 0 {
		ad = aq
		goto K
	}
	G = u
	H = b
	I = d
	J = 450
	K = h
	goto f
ax:
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fi {
		an = 0
		goto m
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fj
	fk = 0
	if fj != 0 {
		an = fk
		goto m
	}
	f5 = U
	f6 = fk
	goto ai
ay:
	jz = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[98])))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if eD == 0 {
		goto cE
	}
	jB = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, c, eC)
	a = m.M
	C = jB
cF:
	if C != 0 {
		goto cG
	}
	k = b
	l = d
	n = 455
	o = h
	goto b
u:
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		goto az
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ev
	if ev != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	if a4 == 0 {
		goto ay
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ew + 1
cH:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ex
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, jw, b+64, int32(-2147483647), ex)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if U != 0 {
		goto cI
	}
	k = b
	l = d
	n = 453
	o = h
	goto b
cJ:
	es = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if d2 != 0 {
		goto cK
	}
	et = es
cL:
	ju = m.Env.PyLong_FromLong(m, et+1)
	a = m.M
	aq = ju
	goto n
cx:
	if dl|(base.B2i32(L == ii)|base.B2i32(L == ih)) != 0 {
		d5 = dl
		goto aB
	}
	d4 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= d4 {
		d5 = d4
		goto aB
	}
	k = b
	l = d
	n = 452
	o = h
	goto b
cy:
	iT = m.Env.PyObject_GetAttr(m, c, dY)
	a = m.M
	u = iT
	goto cz
cA:
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iU = m.G36
	iV = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[104])))
	if d0 != iU {
		goto cM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bR&1 == 0 {
		goto cN
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		ad = ap
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d1 + 1
	ad = ap
	goto K
cM:
	i1 = m.G35
	if d0 != i1 {
		goto cO
	}
	kR = *(*float64)(unsafe.Add(a, uint32(u)+8))
	i2 = m.Env.PyFloat_FromDouble(m, base.F64_add(kR, float64(1)))
	a = m.M
	aq = i2
	goto n
cN:
	d2 = bR & 2
	d3 = int32(uint32(bR) >> 3)
	if d3 == 1 {
		goto cJ
	}
	if d3 != 2 {
		goto cP
	}
	gC = int64(*(*uint32)(unsafe.Add(a, uint32(u)+16)))
	gD = int64(*(*uint32)(unsafe.Add(a, uint32(u)+12)))
	b5 = gC<<30 | gD
	if d2 != 0 {
		goto cQ
	}
	b6 = b5
cR:
	iW = m.Env.PyLong_FromLongLong(m, b6+1)
	a = m.M
	aq = iW
	goto n
cP:
	iX = m.G36
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+48))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, u, ap)
	a = m.M
	aq = i0
	goto n
cQ:
	b6 = 0 - b5
	goto cR
cO:
	i3 = m.Env.PyNumber_InPlaceAdd(m, u, ap)
	a = m.M
	aq = i3
	goto n
aB:
	if d5 == 0 {
		goto ay
	}
	i4 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[98])))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if d7 == 0 {
		goto cS
	}
	i6 = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	B = i6
cT:
	if B != 0 {
		goto cU
	}
	k = b
	l = d
	n = 452
	o = h
	goto b
cS:
	i7 = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	B = i7
	goto cT
cU:
	i8 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[97])))
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if d9 == 0 {
		goto cV
	}
	ja = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	T = ja
cW:
	ea = 452
	if T != 0 {
		goto cX
	}
	p = 0
	q = B
	r = d
	s = ea
	goto c
cV:
	jb = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	T = jb
	goto cW
cX:
	eb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	if ed == 0 {
		goto aC
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if ee == 0 {
		goto aC
	}
	jc = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, B, T)
	a = m.M
	i = jc
aD:
	if i == 0 {
		p = T
		q = B
		r = d
		s = ea
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		goto aE
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	eh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eh {
		goto aF
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ei
	if ei != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aF:
	ej = 1
	jg = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[105])))
	if i == ek {
		a4 = ej
		goto u
	}
	jh = m.G5
	if i == jh {
		goto aG
	}
	ji = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jj = m.G17
	if ji != jj {
		goto cY
	}
	jk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jk != 1 {
		goto aG
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bS = ay & 32
	el = int32(uint32(ay)>>2) & 7
	if el == 1 {
		goto cZ
	}
	if el != 2 {
		goto c0
	}
	if bS == 0 {
		goto c1
	}
	if ay&64 != 0 {
		goto c2
	}
	em = 28
c3:
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(i+em))))
	az = jl
v:
	if az == 40 {
		a4 = ej
		goto u
	}
aG:
	a4 = 0
	goto u
aC:
	if ec == 0 {
		goto c4
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if jd != 0 {
		je = Fn8460(m, B, T)
		a = m.M
		i = je
		goto aD
	}
c4:
	jf = Fn8461(m, B, T)
	a = m.M
	i = jf
	goto aD
cY:
	eq = 0
	jt = m.Env.PyObject_RichCompare(m, i, ek, int32(2))
	a = m.M
	er = Fn8437(m, jt)
	a = m.M
	if eq <= er {
		a4 = er
		goto u
	}
	ag = i
	ah = eq
	ai = d
	aj = 452
	goto e
c0:
	if bS == 0 {
		goto c5
	}
	if ay&64 != 0 {
		goto c6
	}
	eo = 28
c7:
	ep = i + eo
c8:
	js = *(*int32)(unsafe.Add(a, uint32(ep)))
	az = js
	goto v
c1:
	jp = *(*int32)(unsafe.Add(a, uint32(i)+28))
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(jp))))
	az = jq
	goto v
cZ:
	if bS == 0 {
		goto c9
	}
	if ay&64 != 0 {
		goto da
	}
	en = 28
db:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(i+en))))
	az = jm
	goto v
c2:
	em = 20
	goto c3
c9:
	jn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	az = jo
	goto v
da:
	en = 20
	goto db
c5:
	jr = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ep = jr
	goto c8
c6:
	eo = 20
	goto c7
cK:
	et = 0 - es
	goto cL
cI:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eA <= a5 {
		goto aH
	}
	if a5 <= eA>>1 {
		goto aH
	}
	eB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eB {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eB + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5 + 1
	jx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jx+a5<<2))) = U
	goto ax
aH:
	jy = m.Env.PyList_Append(m, d, U)
	a = m.M
	if jy != -1 {
		goto ax
	}
	ag = U
	ah = 0
	ai = d
	aj = 453
	goto e
cE:
	jC = m.Env.PyObject_GetAttr(m, c, eC)
	a = m.M
	C = jC
	goto cF
cG:
	jD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[97])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eF == 0 {
		goto dd
	}
	jF = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	V = jF
de:
	eG = 455
	if V == 0 {
		bY = C
		bZ = d
		b0 = eG
		goto G
	}
	eH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+52))
	eJ = *(*int32)(unsafe.Add(a, uint32(eH)+56))
	if eJ == 0 {
		goto aI
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK == 0 {
		goto aI
	}
	jH = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, C, V)
	a = m.M
	j = jH
aJ:
	if j != 0 {
		goto df
	}
	a7 = C
	a8 = V
	a9 = 0
	ba = d
	bb = eG
	goto Y
dd:
	jG = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	V = jG
	goto de
aI:
	if eI == 0 {
		goto dg
	}
	jI = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	if jI != 0 {
		jJ = Fn8460(m, C, V)
		a = m.M
		j = jJ
		goto aJ
	}
dg:
	jK = Fn8461(m, C, V)
	a = m.M
	j = jK
	goto aJ
df:
	eL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eL {
		goto aK
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eM
	if eM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	eN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eN {
		goto aL
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eO
	if eO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aL:
	eP = 1
	jL = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[118])))
	if j == eQ {
		aC = eP
		goto w
	}
	jM = m.G5
	if j != jM {
		goto dh
	}
	aC = 0
w:
	eY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aM:
	if aC != 0 {
		ae = 1
		goto j
	}
	jZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[98])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if e1 == 0 {
		goto di
	}
	j1 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, c, e0)
	a = m.M
	D = j1
dj:
	if D != 0 {
		goto dk
	}
	k = b
	l = d
	n = 458
	o = h
	goto b
dh:
	jN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jO = m.G17
	if jN != jO {
		goto dl
	}
	jP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jP != 1 {
		goto dm
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bT = aA & 32
	eR = int32(uint32(aA)>>2) & 7
	if eR == 1 {
		goto dn
	}
	if eR != 2 {
		goto do
	}
	if bT == 0 {
		goto dp
	}
	if aA&64 != 0 {
		goto dq
	}
	eS = 28
dr:
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(j+eS))))
	aB = jQ
x:
	if aB == 92 {
		aC = eP
		goto w
	}
dm:
	aC = 0
	goto w
dl:
	eW = 0
	jY = m.Env.PyObject_RichCompare(m, j, eQ, int32(2))
	a = m.M
	eX = Fn8437(m, jY)
	a = m.M
	if eX < eW {
		aF = eW
		aG = j
		aH = d
		aI = 455
		goto s
	}
	aC = eX
	goto w
do:
	if bT == 0 {
		goto ds
	}
	if aA&64 != 0 {
		goto dt
	}
	eU = 28
du:
	eV = j + eU
dv:
	jX = *(*int32)(unsafe.Add(a, uint32(eV)))
	aB = jX
	goto x
dp:
	jU = *(*int32)(unsafe.Add(a, uint32(j)+28))
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	aB = jV
	goto x
dn:
	if bT == 0 {
		goto dw
	}
	if aA&64 != 0 {
		goto dx
	}
	eT = 28
dy:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(j+eT))))
	aB = jR
	goto x
dq:
	eS = 20
	goto dr
dw:
	jS = *(*int32)(unsafe.Add(a, uint32(j)+28))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	aB = jT
	goto x
dx:
	eT = 20
	goto dy
ds:
	jW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	eV = jW
	goto dv
dt:
	eU = 20
	goto du
di:
	j2 = m.Env.PyObject_GetAttr(m, c, e0)
	a = m.M
	D = j2
	goto dj
dk:
	j3 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[97])))
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if e3 == 0 {
		goto dz
	}
	j5 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	W = j5
dA:
	e4 = 458
	if W != 0 {
		goto dB
	}
	p = 0
	q = D
	r = d
	s = e4
	goto c
dz:
	j6 = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	W = j6
	goto dA
dB:
	e5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+52))
	e7 = *(*int32)(unsafe.Add(a, uint32(e5)+56))
	if e7 == 0 {
		goto aN
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if e8 == 0 {
		goto aN
	}
	j7 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	E = j7
aO:
	if E == 0 {
		p = W
		q = D
		r = d
		s = e4
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e9 {
		goto aP
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fa
	if fa != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aP:
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto aQ
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aQ:
	fd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fd <= a6 {
		goto aR
	}
	if a6 <= fd>>1 {
		goto aR
	}
	fe = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fe {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fe + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a6 + 1
	kb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kb+a6<<2))) = E
dD:
	ff = 0
	fg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fg {
		ae = ff
		goto j
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fh
	if fh == 0 {
		fP = E
		goto aj
	}
	ae = ff
	goto j
aN:
	if e6 == 0 {
		goto dE
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	if j8 != 0 {
		j9 = Fn8460(m, D, W)
		a = m.M
		E = j9
		goto aO
	}
dE:
	ka = Fn8461(m, D, W)
	a = m.M
	E = ka
	goto aO
aR:
	kc = m.Env.PyList_Append(m, d, E)
	a = m.M
	if kc != -1 {
		goto dD
	}
	ag = E
	ah = 0
	ai = d
	aj = 458
	goto e
cB:
	kg = m.Env.PyObject_SetAttr(m, c, fn, ad)
	a = m.M
	fp = kg
	goto cC
cD:
	fr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fr {
		goto t
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fs
	if fs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto t
L:
	k = b
	l = d
	n = 461
	o = h
	goto b
cg:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto dF
	}
	kj = m.G11
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, fv, kk)
	a = m.M
	if kl == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	fw = Fn8384(m, bU)
	a = m.M
	if fw == 0 {
		goto L
	}
	X = fw
	goto al
ch:
	kp = m.Env.PyObject_GetAttr(m, X, fx)
	a = m.M
	Y = kp
	goto ci
cj:
	fz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fz {
		goto aS
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fA
	if fA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	kq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kr = m.G43
	if kq == kr {
		goto dG
	}
	aE = Y
	ar = 0
	fF = -2147483647
	fG = b + 68
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	fH = Fn8385(m, aE, fG, fF)
	a = m.M
	if ar == 0 {
		goto M
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fI {
		goto M
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fJ
	if fJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	fK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fK {
		goto aT
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fL
	if fL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aT:
	if fH == 0 {
		goto L
	}
	aO = b
	aP = d
	aQ = fH
	goto a6
dG:
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fB {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fB + 1
dI:
	fC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fC {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fC + 1
dJ:
	fD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fD {
		goto aU
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fE
	if fE != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aU:
	aE = bV
	ar = bW
	fF = 2
	fG = b + 64
	goto dH
cd:
	kv = m.Env.PyObject_GetAttr(m, c, fQ)
	a = m.M
	v = kv
	goto ce
cf:
	fS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kw = m.G36
	kx = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[104])))
	if fS != kw {
		goto dK
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bX&1 == 0 {
		goto dL
	}
	fT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fT {
		af = as
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fT + 1
	af = as
aV:
	fY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fY {
		goto aW
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fZ
	if fZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	kH = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[97])))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(kI)+76))
	if f1 == 0 {
		goto dM
	}
	kJ = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, c, f0, af)
	a = m.M
	f2 = kJ
dN:
	if 0 <= f2 {
		goto dO
	}
	G = af
	H = b
	I = d
	J = 459
	K = h
	goto f
o:
	if at != 0 {
		af = at
		goto aV
	}
	ag = v
	ah = 0
	ai = d
	aj = 459
	goto e
dP:
	fW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if fU != 0 {
		goto dQ
	}
	fX = fW
dR:
	kG = m.Env.PyLong_FromLong(m, fX+1)
	a = m.M
	at = kG
	goto o
dK:
	kD = m.G35
	if fS != kD {
		goto dS
	}
	kS = *(*float64)(unsafe.Add(a, uint32(v)+8))
	kE = m.Env.PyFloat_FromDouble(m, base.F64_add(kS, float64(1)))
	a = m.M
	at = kE
	goto o
dL:
	fU = bX & 2
	fV = int32(uint32(bX) >> 3)
	if fV == 1 {
		goto dP
	}
	if fV != 2 {
		goto dT
	}
	gE = int64(*(*uint32)(unsafe.Add(a, uint32(v)+16)))
	gF = int64(*(*uint32)(unsafe.Add(a, uint32(v)+12)))
	b7 = gE<<30 | gF
	if fU != 0 {
		goto dU
	}
	b8 = b7
dV:
	ky = m.Env.PyLong_FromLongLong(m, b8+1)
	a = m.M
	at = ky
	goto o
dT:
	kz = m.G36
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+48))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, v, as)
	a = m.M
	at = kC
	goto o
dU:
	b8 = 0 - b7
	goto dV
dS:
	kF = m.Env.PyNumber_InPlaceAdd(m, v, as)
	a = m.M
	at = kF
	goto o
dQ:
	fX = 0 - fW
	goto dR
dM:
	kK = m.Env.PyObject_SetAttr(m, c, f0, af)
	a = m.M
	f2 = kK
	goto dN
dO:
	f3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f3 {
		an = ae
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f4
	if f4 != 0 {
		an = ae
		goto m
	}
	f5 = af
	f6 = ae
	goto ai
}
