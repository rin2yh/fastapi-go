//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p49"
	"unsafe"
)

func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var kT, c, b, kU, kV, eA, kW, kX, kY, eB, kZ, cJ, k0, a5, eC, eD int32
	var k1, k2, k3, eE, eF, eG, k4, N, eH, k5, k6, eI, k7, k8, k9, cK int32
	var cL, eJ, eK, la, eL, cM, lb, eM, lc, ld, cN, le, eN, cO, lf, eO int32
	var lg, lh, cP, i, eP, li, cQ, lj, a6, eQ, eR, lk, ll, lm, eS, K int32
	var ln, eT, cR, lo, eU, lp, lq, aK, eV, lr, ls, cS, cT, eW, eX, eY int32
	var eZ, e0, a7, aL, e1, e2, z, e3, e4, e5, e6, e7, e8, e9, lt, lu int32
	var fa, fb, fc, fd, fe, bV, lv, ff, lw, cU, bW, bX, bY, fg, j, bZ int32
	var a8, O, lx, ly, fh, lz, cV, fi, cW, fj, fk, cX, cY, fl, fm, lA int32
	var lB, lC, fn, fo, lD, cZ, fp, lE, lF, lG, a9, c0, fq, fr, h, b0 int32
	var fs, lH, lI, ft, fu, b1, fv, lJ, c1, b2, fw, lK, c2, b3, fx, lL int32
	var fy, c3, fz, fA, ba, lM, lN, lO, lP, c4, fB, fC, fD, lQ, lR, lS int32
	var b4, fE, b5, fF, b6, fG, c5, fH, fI, fJ, fK, c6, fL, bb, bc, bd int32
	var be, fM, fN, s, fO, fP, lT, lU, bf, aa, c7, lV, fQ, ab, lW, aM int32
	var lX, bg, lY, lZ, fR, fS, fT, fU, fV, fW, fX, bh, bi, bj, bk, b7 int32
	var fY, fZ, c8, f0, f1, b8, f2, f3, b9, f4, f5, f6, l3, c9, l4, bl int32
	var f7, f8, l5, l6, l7, f9, d, g, bm, l8, ga, l9, ma, da, gb, mb int32
	var db, gc, dc, P, mc, md, me, mf, mg, ca, gd, ge, mh, gf, mi, cb int32
	var dd, gg, gh, gi, gj, gk, bn, gl, gm, de, df, dg, mj, mk, gn, gp int32
	var ml, dh, gq, mm, di, gr, dj, Q, mn, mo, mp, mq, mr, cc, gs, gt int32
	var ms, mt, mu, mv, mw, gu, mx, dk, dl, my, mz, mA, gv, mB, mC, dm int32
	var dn, mD, mE, gw, mF, mG, mH, gx, mI, do, cd, mJ, gy, mK, gz, mL int32
	var mM, mN, dp, ce, mO, gA, mP, gB, mQ, mR, R, mS, mT, mU, mV, mW int32
	var cf, gC, gD, dq, dr, U, gE, mX, mY, e, gF, gG, S, ds, gH, mZ int32
	var gI, dt, gJ, m0, gK, m1, du, m2, m3, gL, gM, k, dv, dw, gN, f int32
	var ac, m4, m5, l, gO, gP, m6, m7, gQ, gR, cg, gS, m8, gT, dx, gU int32
	var gV, bo, m9, na, nb, nc, dy, gW, gX, gY, nd, ne, nf, ch, gZ, dz int32
	var g0, dA, g1, g2, bp, bq, g3, g4, A, g5, g6, ng, dB, ad, br, g7 int32
	var nh, ni, g8, g9, ha, hb, hc, bs, bt, ci, hd, he, cj, hf, hg, hh int32
	var ck, hi, hj, hk, nj, nk, aN, dC, hl, hm, hn, nl, nm, nn, no, np int32
	var nq, nr, ns, ho, hp, hq, hr, hs, ht, hu, hv, hw, nt, aO, B, hx int32
	var hy, dD, hz, nu, nv, hA, bu, nw, ae, nx, L, hB, ny, nz, nA, bv int32
	var dE, hC, dF, hD, hE, hF, hG, bw, hH, hI, dG, dH, dI, nB, nC, dJ int32
	var hJ, nD, nE, dK, hK, nF, nG, bx, hL, cl, hM, nH, E, hN, nI, nJ int32
	var hO, dL, nK, hP, hQ, nL, nM, nN, nO, nP, nQ, nR, nS, hR, hS, nT int32
	var x, hT, cm, hU, hV, hW, hX, nU, nV, nW, nX, cn, hY, hZ, co, h0 int32
	var h1, V, h2, nY, nZ, h3, dM, n0, h4, h5, n1, n2, n3, n4, n5, n6 int32
	var n7, n8, h6, h7, n9, y, h8, dN, cp, h9, ia, ib, ic, oa, ob, oc int32
	var od, cq, id, ie, cr, ig, ih, dO, oe, af, ii, ij, of, dP, og, by int32
	var ik, il, oh, oi, oj, im, ag, in, io, ip, iq, ir, dQ, aP, ok, W int32
	var is, ol, dR, om, bz, it, iu, on, oo, op, iv, ah, iw, ix, iy, iz int32
	var iA, cs, oq, ai, iB, iC, or, dS, os, bA, iD, iE, ot, ou, ov, iF int32
	var aj, iG, iH, iI, iJ, iK, dT, aQ, ow, X, iL, ox, dU, oy, bB, iM int32
	var iN, oz, oA, oB, iO, ak, iP, iQ, iR, iS, iT, dV, oC, al, iU, iV int32
	var oD, dW, oE, bC, iW, iX, oF, oG, oH, iY, am, iZ, i0, i1, i2, i3 int32
	var i4, oI, dX, oJ, bD, i5, i6, oK, oL, oM, i7, F, dY, dZ, oN, aR int32
	var i8, i9, oO, bE, oP, oQ, bF, bG, ja, jb, d0, d1, jc, jd, an, Y int32
	var ct, cu, oR, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, d2, cv, jo int32
	var jp, jq, oS, d3, oT, bH, jr, js, oU, oV, oW, jt, G, d4, d5, oX int32
	var aS, ju, oY, bI, oZ, o0, bJ, bK, jv, jw, d6, d7, jx, jy, Z, ao int32
	var cw, cx, o1, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, bL, cy, jJ int32
	var jK, H, o2, o3, o4, jL, d8, jM, jN, jO, o5, o6, o7, o8, o9, jP int32
	var d9, pa, pb, bM, jQ, T, cz, jR, jS, jT, jU, pc, pd, pe, pf, bN int32
	var jV, jW, jX, bO, ea, jY, pg, jZ, eb, j0, ph, j1, cA, j2, j3, j4 int32
	var j5, ec, ed, ee, ef, eg, j6, j7, j8, eh, ei, ej, j9, ka, cB, cC int32
	var cD, cE, kb, t, u, v, w, ek, el, em, en, eo, kc, kd, ke, pi int32
	var kf, kg, pj, pk, pl, ep, cF, cG, bP, bQ, kh, ki, kj, eq, pm, pn int32
	var po, pp, pq, er, o, n, p, q, r, kk, kl, es, et, eu, ev, km int32
	var kn, ko, kp, kq, kr, ks, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, kt, ku, kv, bR, kw, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, kx, ky, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, kz, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, C, I, D, J, ew, pr int32
	var kL, bS, cH, cI, ex, ey int32
	var ps, pt, bT, bU, pu, pv, pw float64
	var px, py, kM, kN, pz, pA, kO, kP, pB, pC, kQ, kR, pD, pE, kS, ez int64
	_, _, _, _, _, _ = lP, lS, nc, nf, pl, pq
	kT = m.G0
	c = kT - 112
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch kU {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
		ex = c
		ey = 0
	}
ah:
	m.G0 = ex + 112
	return ey
l:
	*(*int32)(unsafe.Add(a, uint32(bS)+56)) = -1
	Fn294(m, bS)
	a = m.M
	ex = cH
	ey = cI
	goto ah
e:
	ew = 0
	pr = *(*int32)(unsafe.Add(a, uint32(I)+88))
	if pr == ew {
		bS = C
		cH = D
		cI = ew
		goto l
	}
	kL = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, kL+16014, J, kL+2009)
	a = m.M
	bS = C
	cH = D
	cI = ew
	goto l
m:
	if aJ == 0 {
		goto x
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kz {
		goto x
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kA
	if kA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	if aF == 0 {
		goto y
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kB {
		goto y
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kC
	if kC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
y:
	if aH == 0 {
		goto z
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kD {
		goto z
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kE
	if kE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	kF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kF {
		goto A
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kG
	if kG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aI == 0 {
		goto B
	}
	kH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kH {
		goto B
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kI
	if kI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
B:
	if aG == 0 {
		C = aA
		I = aB
		D = aD
		J = aE
		goto e
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kJ {
		C = aA
		I = aB
		D = aD
		J = aE
		goto e
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kK
	if kK != 0 {
		C = aA
		I = aB
		D = aD
		J = aE
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	C = aA
	I = aB
	D = aD
	J = aE
	goto e
n:
	kx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kx {
		aA = aU
		aB = aV
		aC = aW
		aD = aX
		aE = aY
		aF = aZ
		aG = a1
		aH = a2
		aI = a3
		aJ = a4
		goto m
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ky
	if ky != 0 {
		aA = aU
		aB = aV
		aC = aW
		aD = aX
		aE = aY
		aF = aZ
		aG = a1
		aH = a2
		aI = a3
		aJ = a4
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aA = aU
	aB = aV
	aC = aW
	aD = aX
	aE = aY
	aF = aZ
	aG = a1
	aH = a2
	aI = a3
	aJ = a4
	goto m
ai:
	aT = 0
	aU = l0
	aV = l1
	aW = aT
	aX = c
	aY = kw
	aZ = aT
	a0 = i
	a1 = aT
	a2 = aT
	a3 = aT
	a4 = aT
	goto n
aj:
	kw = 1018
	goto ai
ak:
	bR = 0
	aU = l0
	aV = l1
	aW = bR
	aX = c
	aY = kt
	aZ = ku
	a0 = kv
	a1 = bR
	a2 = bR
	a3 = bR
	a4 = bR
	goto n
g:
	if av == 0 {
		aA = ap
		aB = aq
		aC = ar
		aD = as
		aE = at
		aF = au
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		goto m
	}
	aU = ap
	aV = aq
	aW = ar
	aX = as
	aY = at
	aZ = au
	a0 = av
	a1 = aw
	a2 = ax
	a3 = ay
	a4 = az
	goto n
al:
	ks = 0
	ap = l0
	aq = l1
	ar = km
	as = c
	at = kn
	au = ko
	av = kp
	aw = ks
	ax = kq
	ay = ks
	az = kr
	goto g
C:
	ev = 0
	km = ev
	kn = es
	ko = et
	kp = eu
	kq = ev
	kr = ev
	goto al
am:
	es = 1018
	et = j
	eu = i
	goto C
c:
	kk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kk {
		goto an
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kl
	if kl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	km = o
	kn = p
	ko = q
	kp = r
	kq = 0
	kr = 0
	goto al
D:
	o = 0
	n = er
	p = 1018
	q = j
	r = i
	goto c
o:
	kh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kh {
		goto ao
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ki
	if ki != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	kj = 1018
	eq = 0
	pm = Fn281(m)
	a = m.M
	if pm == eq {
		goto bG
	}
	ap = l0
	aq = l1
	ar = bQ
	as = c
	at = kj
	au = j
	av = i
	aw = 0
	ax = aa
	ay = eq
	az = bP
	goto g
ap:
	es = 1019
	et = j
	eu = i
	goto C
E:
	o = 0
	n = d
	p = 1019
	q = j
	r = i
	goto c
F:
	gN = c + 96 | 4
	f = dv
	ac = dw
p:
	m4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if m4 <= ac {
		goto bH
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = *(*int32)(unsafe.Add(a, uint32(m5+ac<<2)))
	gO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gO {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gO + 1
bI:
	gP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m6 = m.G13
	if gP == m6 {
		goto bJ
	}
	m7 = m.G11
	if gP != m7 {
		goto bK
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gQ != 2 {
		bo = gQ
		goto aq
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gS {
		gT = gR
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gS + 1
	m8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gT = m8
bL:
	dx = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(dx)))
	if gU <= 1073741823 {
		dA = dx
		g1 = gU
		g2 = cg
		goto ar
	}
	bp = dx
	bq = cg
as:
	g3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g3 {
		bs = bp
		bt = bq
		goto q
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	if g4 == 0 {
		ha = bp
		hb = l
		hc = bq
		goto at
	}
	bs = bp
	bt = bq
q:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	if ci == 0 {
		goto G
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hd {
		goto G
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = he
	if he != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
G:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	if cj == 0 {
		goto H
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hf {
		goto H
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hg
	if hg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
H:
	hh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hh {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hh + 1
bM:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if ck == 0 {
		goto I
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hi {
		goto I
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hj
	if hj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
I:
	hk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nj = m.G27
	nk = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[0])))
	if hk != nj {
		goto bN
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dC&1 == 0 {
		goto bO
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hl {
		B = aN
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hl + 1
	B = aN
au:
	hx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hx {
		goto av
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hy
	if hy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	dD = 0
	hz = 1021
	nu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hA = Fn440(m, nu, nv)
	a = m.M
	if hA < dD {
		cD = hz
		cE = dD
		goto r
	}
	bu = ac + 1
	if hA == 0 {
		f = B
		ac = bu
		goto p
	}
	nw = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[1])))
	nx = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ae == nx {
		goto aw
	}
	if L == ae {
		E = L
		goto J
	}
	hB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ny = m.G25
	if hB != ny {
		goto bP
	}
	nz = Fn517(m, L, ae)
	a = m.M
	dK = nz
bQ:
	hK = 0
	if dK < hK {
		ef = hz
		eg = hK
		goto K
	}
	hM = dK
bR:
	if hM == 0 {
		f = B
		ac = bu
		goto p
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = nH
J:
	hN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nI = m.G27
	nJ = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[0])))
	if hN != nI {
		goto bS
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dL&1 == 0 {
		goto bT
	}
	nK = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = nK
i:
	if x != 0 {
		goto bU
	}
	hT = 0
	t = hT
	u = 1022
	v = dD
	w = hT
d:
	ek = t
	el = u
	em = v
	en = 0
	eo = w
ax:
	aU = l0
	aV = l1
	aW = ek
	aX = c
	aY = el
	aZ = k
	a0 = B
	a1 = 0
	a2 = em
	a3 = en
	a4 = eo
	goto n
L:
	eH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	k5 = m.G9
	k6 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[2])))
	if eH == k5 {
		goto bV
	}
	k7 = m.G10
	if eH != k7 {
		goto bW
	}
bV:
	k8 = Fn260(m, N, eI)
	a = m.M
	cK = k8
bX:
	if cK != 0 {
		goto bY
	}
	cL = 0
	o = cL
	n = N
	p = 1014
	q = cL
	r = cL
	goto c
bF:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	if l2 == 0 {
		goto bZ
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = eF
	dv = eG
	dw = k4
	goto F
bE:
	kV = m.G5
	if l2 == kV {
		goto b0
	}
	eA = 1007
	if l2 == 0 {
		C = l0
		I = l1
		D = c
		J = eA
		goto e
	}
	kW = m.G1
	kX = m.G16
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	m.Env.PyErr_SetString(m, kY, kW+38944)
	a = m.M
	C = l0
	I = l1
	D = c
	J = eA
	goto e
b0:
	eB = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[3])))
	cJ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[4])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cJ, k0)
	a = m.M
	if a5 == 0 {
		goto b1
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eC {
		N = a5
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eC + 1
	N = a5
	goto L
b1:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto ay
	}
	k1 = m.G20
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, eD, k2)
	a = m.M
	if k3 != 0 {
		goto b2
	}
	C = l0
	I = l1
	D = c
	J = 1014
	goto e
ay:
	eE = Fn278(m, cJ)
	a = m.M
	if eE != 0 {
		N = eE
		goto L
	}
	C = l0
	I = l1
	D = c
	J = 1014
	goto e
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bZ:
	es = 1031
	et = eF
	eu = eG
	goto C
bW:
	k9 = m.Env.PyObject_GetItem(m, N, eI)
	a = m.M
	cK = k9
	goto bX
bY:
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eJ {
		goto az
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eK
	if eK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cK
	la = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[5])))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lb = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if eM == 0 {
		goto b3
	}
	lc = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, cM, eL)
	a = m.M
	cN = lc
b4:
	if cN != 0 {
		goto b5
	}
	C = l0
	I = l1
	D = c
	J = 1016
	goto e
b3:
	ld = m.Env.PyObject_GetAttr(m, cM, eL)
	a = m.M
	cN = ld
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	le = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[6])))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lf = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eO == 0 {
		goto b6
	}
	lg = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, cO, eN)
	a = m.M
	cP = lg
b7:
	if cP != 0 {
		goto b8
	}
	C = l0
	I = l1
	D = c
	J = 1017
	goto e
b6:
	lh = m.Env.PyObject_GetAttr(m, cO, eN)
	a = m.M
	cP = lh
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i == 0 {
		C = l0
		I = l1
		D = c
		J = 1018
		goto e
	}
	eP = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[3])))
	cQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[7])))
	lj = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, li, cQ, lj)
	a = m.M
	if a6 == 0 {
		goto b9
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eQ {
		K = a6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eQ + 1
	K = a6
aA:
	ln = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[8])))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lo = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if eU == 0 {
		goto ca
	}
	lp = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, cR, eT)
	a = m.M
	aK = lp
cb:
	eV = 1018
	if aK == 0 {
		kt = eV
		ku = K
		kv = i
		goto ak
	}
	lr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ls = m.G32
	if lr == ls {
		goto cc
	}
	e0 = c + 100
	a7 = K
	aL = 0
	e1 = -2147483647
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aL
	e2 = 0
	z = Fn261(m, a7, e0, e1, e2)
	a = m.M
	if aL == e2 {
		goto M
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e3 {
		goto M
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e4
	if e4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
M:
	e5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e5 {
		goto aB
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e6
	if e6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aB:
	e7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e7 {
		goto aC
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e8
	if e8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	if z == 0 {
		kw = eV
		goto ai
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lt = m.G11
	if e9 == lt {
		goto ce
	}
	lu = m.G13
	if e9 != lu {
		goto cf
	}
ce:
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if fa <= 1073741823 {
		goto cg
	}
	j = z
	bZ = 0
	a8 = 0
N:
	O = bZ
O:
	if a8 != 0 {
		goto ch
	}
	lx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ly = m.G11
	fh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lx != ly {
		goto ci
	}
	if fh <= O {
		goto s
	}
	lz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(lz+O<<2)))
	fi = *(*int32)(unsafe.Add(a, uint32(cV)))
	if fi < 1073741824 {
		fk = fi
		cX = cV
		goto aD
	}
	cY = cV
aE:
	h = cY
	b0 = O + 1
cj:
	fs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lH = m.G13
	if fs == lH {
		goto ck
	}
	lI = m.G11
	if fs != lI {
		goto cl
	}
	ft = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ft != 4 {
		ba = ft
		goto aF
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fv {
		c1 = fu
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fv + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c1 = lJ
cm:
	b2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fw {
		c2 = c1
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fw + 1
	lK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c2 = lK
cn:
	b3 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fx {
		fy = c2
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fx + 1
	lL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fy = lL
co:
	c3 = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(c3)))
	if fz <= 1073741823 {
		fI = b3
		fJ = fz
		fK = b1
		c6 = c3
		fL = b2
		goto aG
	}
	bb = b3
	bc = b1
	bd = c3
	be = b2
aH:
	fM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fM {
		bh = bb
		bi = bc
		bj = bd
		bk = be
		goto t
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fN
	if fN == 0 {
		fT = bb
		fU = h
		fV = bc
		fW = bd
		fX = be
		goto aI
	}
	bh = bb
	bi = bc
	bj = bd
	bk = be
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	if b7 == 0 {
		goto P
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fY {
		goto P
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = fZ
	if fZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	f0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < f0 {
		goto aJ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = f1
	if f1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh
	if b8 == 0 {
		goto Q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < f2 {
		goto Q
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = f3
	if f3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
Q:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	if b9 == 0 {
		goto R
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < f4 {
		goto R
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = f5
	if f5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
R:
	f6 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[3])))
	c9 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[9])))
	l4 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, l3, c9, l4)
	a = m.M
	if bl == 0 {
		goto cp
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f7 {
		d = bl
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f7 + 1
	d = bl
aK:
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l8 = m.G25
	if bm != l8 {
		goto cq
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l9 = m.G25
	if ga != l9 {
		goto cr
	}
	ps = *(*float64)(unsafe.Add(a, uint32(g)+8))
	pt = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(ps, pt) != 0 {
		goto b
	}
	e = 1
a:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto aL
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	if e == 0 {
		O = b0
		goto O
	}
	S = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if S == 0 {
		goto am
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gH {
		gI = ds
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gH + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gI = mZ
cs:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = gI
	dt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gJ {
		gK = dt
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = gJ + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gK = m0
ct:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = gK
	m1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	du = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if m1 <= du {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = du + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(m2+du<<2))) = S
	O = b0
	goto O
b9:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto cv
	}
	lk = m.G20
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, eR, ll)
	a = m.M
	if lm == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	eS = Fn278(m, cQ)
	a = m.M
	if eS == 0 {
		goto aj
	}
	K = eS
	goto aA
ca:
	lq = m.Env.PyObject_GetAttr(m, cR, eT)
	a = m.M
	aK = lq
	goto cb
cc:
	cS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eW {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = eW + 1
cw:
	eX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eX {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eX + 1
cx:
	eY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aM:
	e0 = c + 96
	a7 = cS
	aL = cT
	e1 = 2
	goto cd
aN:
	if 1073741823 < cU {
		j = bW
		bZ = bX
		a8 = bY
		goto N
	}
	fg = cU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fg
	if fg != 0 {
		j = bW
		bZ = bX
		a8 = bY
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = bW
	bZ = bX
	a8 = bY
	goto N
cf:
	fd = 1018
	fe = 0
	bV = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if bV != 0 {
		goto cy
	}
	o = fe
	n = z
	p = fd
	q = 0
	r = i
	goto c
cg:
	fb = fa + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	fc = 0
	cU = fb
	bW = z
	bX = fc
	bY = fc
	goto aN
cy:
	lv = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(lv)+112))
	if ff == 0 {
		o = fe
		n = z
		p = fd
		q = bV
		r = i
		goto c
	}
	lw = *(*int32)(unsafe.Add(a, uint32(z)))
	cU = lw
	bW = bV
	bX = -1
	bY = ff
	goto aN
s:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		goto aO
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	lD = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[10])))
	fp = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if fp <= 1073741823 {
		goto cz
	}
	a9 = i
	c0 = cZ
cA:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fr {
		k = a9
		dv = c0
		dw = fq
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fr + 1
	k = a9
	dv = c0
	dw = fq
	goto F
ch:
	fl = m.T0[a8].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if fl != 0 {
		h = fl
		b0 = O
		goto cj
	}
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto s
	}
	lA = m.G15
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = Fn276(m, fm, lB)
	a = m.M
	if lC == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
aD:
	*(*int32)(unsafe.Add(a, uint32(cX))) = fk + 1
	cY = cX
	goto aE
ci:
	if fh <= O {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j+16+O<<2)))
	fj = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fj {
		cY = cW
		goto aE
	}
	fk = fj
	cX = cW
	goto aD
cz:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fp + 1
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[10])))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a9 = lG
	c0 = lF
	goto cA
aI:
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	bh = fT
	bi = fV
	bj = fW
	bk = fX
	goto t
cl:
	s = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if s == 0 {
		er = h
		goto D
	}
	fO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fO {
		goto aP
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fP
	if fP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aP:
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(lU)+112))
	aa = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aa != 0 {
		goto cB
	}
	c7 = 0
	cF = lT + 29282
	cG = c7
	bP = c7
	bQ = c7
	goto o
aG:
	*(*int32)(unsafe.Add(a, uint32(c6))) = fJ + 1
	bb = fI
	bc = fK
	bd = c6
	be = fL
	goto aH
cC:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fE {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fE + 1
cD:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fF {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fF + 1
cE:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fG {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fG + 1
cF:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fH = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741824 <= fH {
		bb = b6
		bc = b4
		bd = c5
		be = b5
		goto aH
	}
	fI = b6
	fJ = fH
	fK = b4
	c6 = c5
	fL = b5
	goto aG
aF:
	if ba < 5 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	lM = m.G1
	lN = m.G34
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_Format(m, lO, lM+107293, c)
	a = m.M
	er = h
	goto D
ck:
	fA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fA == 4 {
		goto cC
	}
	ba = fA
	goto aF
cG:
	c4 = 0
	fB = 1018
	if ba < c4 {
		o = c4
		n = h
		p = fB
		q = j
		r = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	fC = m.G1
	if ba == 1 {
		goto cH
	}
	fD = 29282
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fC + fD
	lQ = m.G34
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, fC+56032, c+16)
	a = m.M
	o = c4
	n = h
	p = fB
	q = j
	r = i
	goto c
cH:
	fD = 107829
	goto cI
cB:
	lV = m.G1
	fQ = 0
	ab = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ab == 0 {
		cF = lV + 107829
		cG = 1
		bP = 0
		bQ = fQ
		goto o
	}
	lW = m.G1
	aM = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aM == 0 {
		cF = lW + 29282
		cG = 2
		bP = ab
		bQ = fQ
		goto o
	}
	lX = m.G1
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bg == 0 {
		cF = lX + 29282
		cG = 3
		bP = ab
		bQ = aM
		goto o
	}
	lY = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	lZ = Fn409(m, lY, 4)
	a = m.M
	if !(0 <= lZ) {
		ap = l0
		aq = l1
		ar = aM
		as = c
		at = 1018
		au = j
		av = i
		aw = s
		ax = aa
		ay = bg
		az = ab
		goto g
	}
	fR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fR {
		bh = aM
		bi = aa
		bj = bg
		bk = ab
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fS
	if fS != 0 {
		bh = aM
		bi = aa
		bj = bg
		bk = ab
		goto t
	}
	fT = aM
	fU = s
	fV = aa
	fW = bg
	fX = ab
	goto aI
cp:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto cJ
	}
	l5 = m.G20
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_GivenExceptionMatches(m, f8, l6)
	a = m.M
	if l7 == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	f9 = Fn278(m, c9)
	a = m.M
	if f9 == 0 {
		goto ap
	}
	d = f9
	goto aK
cK:
	mX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	mY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = base.B2i32(mX-mY != 0)
	goto a
f:
	gE = 0
	if gE <= U {
		e = U
		goto a
	}
	o = gE
	n = d
	p = 1019
	q = j
	r = i
	goto c
S:
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	U = dr
	goto f
h:
	R = m.Env.PyObject_RichCompare(m, g, d, int32(3))
	a = m.M
	if R == 0 {
		goto E
	}
	mS = m.G26
	if R == mS {
		goto aQ
	}
	mT = m.G14
	if R == mT {
		goto aQ
	}
	mU = m.G5
	if R != mU {
		goto cL
	}
aQ:
	mV = m.G26
	cf = base.B2i32(R == mV)
cM:
	gC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gC {
		U = cf
		goto f
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gD
	if gD != 0 {
		U = cf
		goto f
	}
	dq = R
	dr = cf
	goto S
b:
	e = 0
	goto a
cq:
	mh = m.G27
	if bm != mh {
		goto cN
	}
	if g == d {
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mi = m.G27
	if gf != mi {
		goto cO
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cb != dd {
		goto cP
	}
	bn = int32(uint32(cb) >> 3)
cQ:
	if bn != 0 {
		goto cR
	}
	e = 0
	goto a
cr:
	ma = m.G27
	if ga != ma {
		goto h
	}
	bT = *(*float64)(unsafe.Add(a, uint32(g)+8))
	da = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(da) {
		goto cS
	}
	gb = 1
	mb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(bT, base.F64_convert_i32_s(mb*(gb-da&3))) != 0 {
		e = gb
		goto a
	}
	goto b
cS:
	db = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bT)<<1) {
		e = db
		goto a
	}
	gc = da & 3
	if base.F64_ge(bT, float64(0)) == 0 {
		goto cT
	}
	dc = 1
	if uint32(dc) < uint32(gc) {
		e = dc
		goto a
	}
	if base.F64_lt(bT, float64(1.073741824e+09)) != 0 {
		e = dc
		goto a
	}
cU:
	P = m.Env.PyObject_RichCompare(m, g, d, int32(3))
	a = m.M
	if P == 0 {
		goto E
	}
	mc = m.G26
	if P == mc {
		goto aR
	}
	md = m.G14
	if P == md {
		goto aR
	}
	me = m.G5
	if P != me {
		goto cV
	}
aR:
	mf = m.G26
	ca = base.B2i32(P == mf)
cW:
	gd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gd {
		U = ca
		goto f
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ge
	if ge == 0 {
		dq = P
		dr = ca
		goto S
	}
	U = ca
	goto f
cT:
	if gc == 0 {
		e = db
		goto a
	}
	if base.F64_gt(bT, float64(-1.073741824e+09)) != 0 {
		e = db
		goto a
	}
	goto cU
cV:
	mg = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	ca = mg
	goto cW
cN:
	ms = m.G33
	if bm != ms {
		goto cX
	}
	if g == d {
		goto b
	}
	mt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mu = m.G33
	if mt != mu {
		goto h
	}
	mv = m.Env.PyUnicode_Equal(m, g, d)
	a = m.M
	e = base.B2i32(mv == 0)
	goto a
cO:
	ml = m.G25
	if gf != ml {
		goto h
	}
	bU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dh) {
		goto cY
	}
	gq = 1
	mm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_ne(bU, base.F64_convert_i32_s(mm*(gq-dh&3))) != 0 {
		e = gq
		goto a
	}
	goto b
cP:
	gg = 3
	gh = cb & gg
	if gh != dd&gg {
		e = 1
		goto a
	}
	gi = 1
	gj = 3
	gk = int32(uint32(cb) >> (uint(gj) % 32))
	if base.B2i32(gk-int32(uint32(dd)>>(uint(gj)%32)) != 0)&base.B2i32(gh != gi) != 0 {
		e = gi
		goto a
	}
	bn = gk
	goto cQ
cR:
	if bn == 1 {
		goto cK
	}
	gl = bn << 2
	gm = 8
	de = g + gl + gm
	df = d + gl + gm
	dg = bn
cZ:
	mj = *(*int32)(unsafe.Add(a, uint32(de)))
	mk = *(*int32)(unsafe.Add(a, uint32(df)))
	gn = mj - mk
	if uint32(dg) < 2 {
		goto c0
	}
	gp = -4
	if gn == 0 {
		de = de + gp
		df = df + gp
		dg = dg + -1
		goto cZ
	}
c0:
	e = base.B2i32(gn != 0)
	goto a
cY:
	di = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bU)<<1) {
		e = di
		goto a
	}
	gr = dh & 3
	if base.F64_ge(bU, float64(0)) == 0 {
		goto c1
	}
	dj = 1
	if uint32(dj) < uint32(gr) {
		e = dj
		goto a
	}
	if base.F64_lt(bU, float64(1.073741824e+09)) != 0 {
		e = dj
		goto a
	}
c2:
	Q = m.Env.PyObject_RichCompare(m, g, d, int32(3))
	a = m.M
	if Q == 0 {
		goto E
	}
	mn = m.G26
	if Q == mn {
		goto aS
	}
	mo = m.G14
	if Q == mo {
		goto aS
	}
	mp = m.G5
	if Q != mp {
		goto c3
	}
aS:
	mq = m.G26
	cc = base.B2i32(Q == mq)
c4:
	gs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gs {
		U = cc
		goto f
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gt
	if gt == 0 {
		dq = Q
		dr = cc
		goto S
	}
	U = cc
	goto f
c1:
	if gr == 0 {
		e = di
		goto a
	}
	if base.F64_gt(bU, float64(-1.073741824e+09)) != 0 {
		e = di
		goto a
	}
	goto c2
c3:
	mr = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	cc = mr
	goto c4
cX:
	mw = m.G42
	if bm != mw {
		goto c5
	}
	if g == d {
		goto b
	}
	gu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mx = m.G42
	if gu != mx {
		goto c6
	}
	dk = 1
	dl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	my = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dl != my {
		e = dk
		goto a
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if mz != mA {
		e = dk
		goto a
	}
	if dl == 1 {
		goto b
	}
	gv = 16
	mB = m.Env.Memcmp(m, g+gv, d+gv, dl)
	a = m.M
	if mB != 0 {
		e = dk
		goto a
	}
	goto b
c5:
	mH = m.G38
	if bm != mH {
		goto h
	}
	if g == d {
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mI = m.G38
	if gx != mI {
		goto c7
	}
	do = 1
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cd != mJ {
		e = do
		goto a
	}
	if cd == 0 {
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	gz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if mK != mL {
		e = do
		goto a
	}
	if cd == 1 {
		goto b
	}
	mM = m.Env.Memcmp(m, gy, gz, cd)
	a = m.M
	if mM == 0 {
		goto b
	}
	e = do
	goto a
c6:
	mC = m.G38
	if gu != mC {
		goto h
	}
	dm = 1
	dn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dn != mD {
		e = dm
		goto a
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	gw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if mE != mF {
		e = dm
		goto a
	}
	if dn == 1 {
		goto b
	}
	mG = m.Env.Memcmp(m, g+16, gw, dn)
	a = m.M
	if mG != 0 {
		e = dm
		goto a
	}
	goto b
c7:
	mN = m.G42
	if gx != mN {
		goto h
	}
	dp = 1
	ce = *(*int32)(unsafe.Add(a, uint32(g)+8))
	mO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce != mO {
		e = dp
		goto a
	}
	if ce == 0 {
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	gB = d + 16
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if mP != mQ {
		e = dp
		goto a
	}
	if ce == 1 {
		goto b
	}
	mR = m.Env.Memcmp(m, gA, gB, ce)
	a = m.M
	if mR != 0 {
		e = dp
		goto a
	}
	goto b
cL:
	mW = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	cf = mW
	goto cM
cu:
	m3 = m.Env.PyList_Append(m, i, S)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gL {
		goto aT
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gM
	if gM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aT:
	if m3 == 0 {
		O = b0
		goto O
	}
	er = S
	goto D
aU:
	kd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kd {
		goto aV
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ke
	if ke != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aV:
	pi = Fn281(m)
	a = m.M
	if pi != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kc
	kf = m.G1
	if ad != 0 {
		goto c9
	}
	kg = 29282
da:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = kf + kg
	pj = m.G34
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = m.Env.PyErr_Format(m, pk, kf+56032, c+80)
	a = m.M
c8:
	ep = 0
	ap = l0
	aq = l1
	ar = ep
	as = c
	at = 1020
	au = k
	av = f
	aw = ep
	ax = 0
	ay = ad
	az = ep
	goto g
r:
	kb = 0
	t = kb
	u = cD
	v = cE
	w = kb
	goto d
u:
	o = 0
	n = cB
	p = cC
	q = k
	r = B
	goto c
aW:
	cB = af
	cC = 1024
	goto u
aX:
	o = j9
	n = ka
	p = 1024
	q = k
	r = B
	goto c
T:
	t = eh
	u = ei
	v = ej
	w = 0
	goto d
aY:
	cB = ai
	cC = 1025
	goto u
aZ:
	o = j7
	n = j8
	p = 1025
	q = k
	r = B
	goto c
K:
	j6 = 0
	t = j6
	u = ef
	v = j6
	w = eg
	goto d
U:
	t = ec
	u = ed
	v = 0
	w = ee
	goto d
a0:
	cB = al
	cC = 1026
	goto u
db:
	i4 = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[3])))
	dX = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[11])))
	oJ = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, oI, dX, oJ)
	a = m.M
	if bD == 0 {
		goto dc
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i5 {
		F = bD
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = i5 + 1
	F = bD
a1:
	dY = 1027
	dZ = 0
	oN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = Fn434(m, oN, dZ, dZ)
	a = m.M
	if aR != 0 {
		goto dd
	}
	i8 = 0
	ek = i8
	el = dY
	em = dZ
	en = F
	eo = i8
	goto ax
j:
	if aO != 0 {
		B = aO
		goto au
	}
	kt = 1020
	ku = k
	kv = f
	goto ak
de:
	hv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if hm != 0 {
		goto df
	}
	hw = hv
dg:
	nt = m.Env.PyLong_FromLong(m, hw+1)
	a = m.M
	aO = nt
	goto j
bH:
	ho = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ho {
		goto a2
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hp
	if hp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	hq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hq {
		goto a3
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hr
	if hr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a3:
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < ht {
		bS = l0
		cH = c
		cI = hs
		goto l
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	bS = l0
	cH = c
	cI = hu
	goto l
at:
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
	bs = ha
	bt = hc
	goto q
dh:
	g5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g5 {
		goto a4
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g6
	if g6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a4:
	ng = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(ng)+112))
	ad = m.T0[dB].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ad != 0 {
		goto di
	}
	kc = 0
	goto aU
a5:
	o = 0
	n = l
	p = 1020
	q = k
	r = f
	goto c
bK:
	A = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if A != 0 {
		goto dh
	}
	goto a5
ar:
	*(*int32)(unsafe.Add(a, uint32(dA))) = g1 + 1
	bp = dA
	bq = g2
	goto as
dj:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gZ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gZ + 1
dk:
	dz = *(*int32)(unsafe.Add(a, uint32(l)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741824 <= g0 {
		bp = dz
		bq = ch
		goto as
	}
	dA = dz
	g1 = g0
	g2 = ch
	goto ar
aq:
	if bo < 3 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	m9 = m.G1
	na = m.G34
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = m.Env.PyErr_Format(m, nb, m9+107293, c+48)
	a = m.M
	goto a5
bJ:
	gV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gV == 2 {
		goto dj
	}
	bo = gV
	goto aq
dl:
	dy = 0
	gW = 1020
	if bo < dy {
		o = dy
		n = l
		p = gW
		q = k
		r = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bo
	gX = m.G1
	if bo == 1 {
		goto dm
	}
	gY = 29282
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gX + gY
	nd = m.G34
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_Format(m, ne, gX+56032, c+64)
	a = m.M
	o = dy
	n = l
	p = gW
	q = k
	r = f
	goto c
dm:
	gY = 107829
	goto dn
di:
	br = m.T0[dB].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if br == 0 {
		kc = 1
		goto aU
	}
	g7 = 0
	nh = m.T0[dB].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	ni = Fn409(m, nh, 2)
	a = m.M
	if !(g7 <= ni) {
		ap = l0
		aq = l1
		ar = br
		as = c
		at = 1020
		au = k
		av = f
		aw = 0
		ax = g7
		ay = ad
		az = A
		goto g
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g8 {
		bs = br
		bt = ad
		goto q
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g9
	if g9 != 0 {
		bs = br
		bt = ad
		goto q
	}
	ha = br
	hb = A
	hc = ad
	goto at
bN:
	nq = m.G25
	if hk != nq {
		goto do
	}
	pu = *(*float64)(unsafe.Add(a, uint32(f)+8))
	nr = m.Env.PyFloat_FromDouble(m, base.F64_add(pu, float64(1)))
	a = m.M
	aO = nr
	goto j
bO:
	hm = dC & 2
	hn = int32(uint32(dC) >> 3)
	if hn == 1 {
		goto de
	}
	if hn != 2 {
		goto dp
	}
	px = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	py = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	kM = px<<30 | py
	if hm != 0 {
		goto dq
	}
	kN = kM
dr:
	nl = m.Env.PyLong_FromLongLong(m, kN+1)
	a = m.M
	aO = nl
	goto j
dp:
	nm = m.G27
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+48))
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.T0[no].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	aO = np
	goto j
dq:
	kN = 0 - kM
	goto dr
do:
	ns = m.Env.PyNumber_Add(m, f, aN)
	a = m.M
	aO = ns
	goto j
df:
	hw = 0 - hv
	goto dg
v:
	hM = int32(uint32(cl^-1) >> 31)
	goto bR
V:
	if bx == 0 {
		E = L
		goto J
	}
	if bv&2 != 0 {
		goto ds
	}
	hL = bx
dt:
	cl = hL
	goto v
du:
	nF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	nG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bx = nF - nG
	goto V
aw:
	nD = m.Env.PyObject_RichCompare(m, L, ae, int32(5))
	a = m.M
	nE = Fn284(m, nD)
	a = m.M
	dK = nE
	goto bQ
bP:
	nA = m.G27
	if hB != nA {
		goto aw
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if bv != dE {
		goto dv
	}
	bw = int32(uint32(bv) >> 3)
dw:
	if bw == 0 {
		E = L
		goto J
	}
	if bw == 1 {
		goto du
	}
	hH = bw << 2
	hI = 8
	dG = L + hH + hI
	dH = bw
	dI = ae + hH + hI
dx:
	nB = *(*int32)(unsafe.Add(a, uint32(dG)))
	nC = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = nB - nC
	if uint32(dH) < 2 {
		bx = dJ
		goto V
	}
	hJ = -4
	if dJ == 0 {
		dG = dG + hJ
		dH = dH + -1
		dI = dI + hJ
		goto dx
	}
	bx = dJ
	goto V
dv:
	hC = 3
	dF = bv & hC
	hD = dE & hC
	if !(uint32(dF) <= uint32(hD)) {
		cl = -1
		goto v
	}
	if !(uint32(hD) <= uint32(dF)) {
		cl = 1
		goto v
	}
	hE = 3
	hF = int32(uint32(bv) >> (uint(hE) % 32))
	hG = (hF - int32(uint32(dE)>>(uint(hE)%32))) * (1 - dF)
	if hG != 0 {
		cl = hG
		goto v
	}
	bw = hF
	goto dw
ds:
	hL = 0 - bx
	goto dt
dy:
	hR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if hP != 0 {
		goto dz
	}
	hS = hR
dA:
	nT = m.Env.PyLong_FromLong(m, hS+-1)
	a = m.M
	x = nT
	goto i
bS:
	nQ = m.G25
	if hN != nQ {
		goto dB
	}
	pv = *(*float64)(unsafe.Add(a, uint32(E)+8))
	nR = m.Env.PyFloat_FromDouble(m, base.F64_add(pv, float64(-1)))
	a = m.M
	x = nR
	goto i
bT:
	hP = dL & 2
	hQ = int32(uint32(dL) >> 3)
	if hQ == 1 {
		goto dy
	}
	if hQ != 2 {
		goto dC
	}
	pz = int64(*(*uint32)(unsafe.Add(a, uint32(E)+16)))
	pA = int64(*(*uint32)(unsafe.Add(a, uint32(E)+12)))
	kO = pz<<30 | pA
	if hP != 0 {
		goto dD
	}
	kP = kO
dE:
	nL = m.Env.PyLong_FromLongLong(m, kP+-1)
	a = m.M
	x = nL
	goto i
dC:
	nM = m.G27
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+48))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+4))
	nP = m.T0[nO].(func(*base.Module, int32, int32) int32)(m, E, hO)
	a = m.M
	x = nP
	goto i
dD:
	kP = 0 - kO
	goto dE
dB:
	nS = m.Env.PyNumber_Subtract(m, E, hO)
	a = m.M
	x = nS
	goto i
dz:
	hS = 0 - hR
	goto dA
bU:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hU = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+52))
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+56))
	if hW == 0 {
		goto a6
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	if hX == 0 {
		goto a6
	}
	nU = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, cm, x)
	a = m.M
	cn = nU
a7:
	if cn != 0 {
		goto dF
	}
	cB = x
	cC = 1022
	goto u
a6:
	if hV == 0 {
		goto dG
	}
	nV = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	if nV != 0 {
		nW = Fn430(m, cm, x)
		a = m.M
		cn = nW
		goto a7
	}
dG:
	nX = Fn431(m, cm, x)
	a = m.M
	cn = nX
	goto a7
dF:
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto a8
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hZ
	if hZ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a8:
	co = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn
	if co == 0 {
		goto W
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h0 {
		goto W
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = h1
	if h1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
W:
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nY = m.G27
	nZ = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[1])))
	if h2 != nY {
		goto dH
	}
	dM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if dM&1 == 0 {
		goto dI
	}
	n0 = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	y = n0
k:
	h8 = 1023
	dN = 0
	if y == dN {
		cD = h8
		cE = dN
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h9 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+52))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+56))
	if ib == 0 {
		goto a9
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	if ic == 0 {
		goto a9
	}
	oa = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, cp, y)
	a = m.M
	cq = oa
ba:
	if cq == 0 {
		eh = y
		ei = h8
		ej = dN
		goto T
	}
	id = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < id {
		goto bb
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ie
	if ie != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bb:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	if cr == 0 {
		goto X
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ig {
		goto X
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ih
	if ih != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
X:
	dO = 0
	oe = *(*int32)(unsafe.Add(a, uint32(b)+28))
	af = Fn434(m, oe, dO, dO)
	a = m.M
	if af != 0 {
		goto dJ
	}
	ii = 0
	t = ii
	u = 1024
	v = dO
	w = ii
	goto d
dK:
	h6 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if h4 != 0 {
		goto dL
	}
	h7 = h6
dM:
	n9 = m.Env.PyLong_FromLong(m, h7+-2)
	a = m.M
	y = n9
	goto k
dH:
	n6 = m.G25
	if h2 != n6 {
		goto dN
	}
	pw = *(*float64)(unsafe.Add(a, uint32(V)+8))
	n7 = m.Env.PyFloat_FromDouble(m, base.F64_add(pw, float64(-2)))
	a = m.M
	y = n7
	goto k
dI:
	h4 = dM & 2
	h5 = int32(uint32(dM) >> 3)
	if h5 == 1 {
		goto dK
	}
	if h5 != 2 {
		goto dO
	}
	pB = int64(*(*uint32)(unsafe.Add(a, uint32(V)+16)))
	pC = int64(*(*uint32)(unsafe.Add(a, uint32(V)+12)))
	kQ = pB<<30 | pC
	if h4 != 0 {
		goto dP
	}
	kR = kQ
dQ:
	n1 = m.Env.PyLong_FromLongLong(m, kR+-2)
	a = m.M
	y = n1
	goto k
dO:
	n2 = m.G27
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+48))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+4))
	n5 = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, V, h3)
	a = m.M
	y = n5
	goto k
dP:
	kR = 0 - kQ
	goto dQ
dN:
	n8 = m.Env.PyNumber_Subtract(m, V, h3)
	a = m.M
	y = n8
	goto k
dL:
	h7 = 0 - h6
	goto dM
a9:
	if ia == 0 {
		goto dR
	}
	ob = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	if ob != 0 {
		oc = Fn430(m, cp, y)
		a = m.M
		cq = oc
		goto ba
	}
dR:
	od = Fn431(m, cp, y)
	a = m.M
	cq = od
	goto ba
dJ:
	ij = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[3])))
	dP = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[12])))
	og = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, of, dP, og)
	a = m.M
	if by == 0 {
		goto dS
	}
	ik = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ik {
		ag = by
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ik + 1
	ag = by
bc:
	in = m.Env.PySequence_Contains(m, ag, af)
	a = m.M
	if in < 0 {
		j9 = ag
		ka = af
		goto aX
	}
	io = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < io {
		goto bd
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ip
	if ip != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bd:
	iq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iq {
		goto be
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ir
	if ir != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
be:
	if in == 1 {
		goto dT
	}
	dQ = 1024
	aP = 0
	ok = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = Fn434(m, ok, aP, aP)
	a = m.M
	if W == aP {
		cD = dQ
		cE = aP
		goto r
	}
	is = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[3])))
	dR = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[13])))
	om = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, ol, dR, om)
	a = m.M
	if bz == 0 {
		goto dU
	}
	it = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < it {
		ah = bz
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = it + 1
	ah = bz
bf:
	iw = Fn440(m, W, ah)
	a = m.M
	if iw < 0 {
		j9 = W
		ka = ah
		goto aX
	}
	ix = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ix {
		goto bg
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iy
	if iy != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	iz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iz {
		goto bh
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iA
	if iA != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	if iw == 0 {
		f = B
		ac = bu
		goto p
	}
dT:
	cs = 0
	oq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ai = Fn434(m, oq, cs, cs)
	a = m.M
	if ai != 0 {
		goto dV
	}
	iB = 0
	t = iB
	u = 1025
	v = cs
	w = iB
	goto d
dS:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto dW
	}
	oh = m.G20
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_GivenExceptionMatches(m, il, oi)
	a = m.M
	if oj == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	im = Fn278(m, dP)
	a = m.M
	if im == 0 {
		goto aW
	}
	ag = im
	goto bc
dU:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto dX
	}
	on = m.G20
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_GivenExceptionMatches(m, iu, oo)
	a = m.M
	if op == 0 {
		eh = W
		ei = dQ
		ej = aP
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	iv = Fn278(m, dR)
	a = m.M
	if iv == 0 {
		eh = W
		ei = dQ
		ej = aP
		goto T
	}
	ah = iv
	goto bf
dV:
	iC = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[3])))
	dS = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[12])))
	os = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, or, dS, os)
	a = m.M
	if bA == 0 {
		goto dY
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iD {
		aj = bA
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iD + 1
	aj = bA
bi:
	iG = m.Env.PySequence_Contains(m, aj, ai)
	a = m.M
	if iG < 0 {
		j7 = aj
		j8 = ai
		goto aZ
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iH {
		goto bj
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iI
	if iI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bj:
	iJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iJ {
		goto bk
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iK
	if iK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bk:
	if iG == 1 {
		goto Y
	}
	dT = 1025
	aQ = 0
	ow = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = Fn434(m, ow, aQ, aQ)
	a = m.M
	if X == aQ {
		ef = dT
		eg = aQ
		goto K
	}
	iL = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[3])))
	dU = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[14])))
	oy = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, ox, dU, oy)
	a = m.M
	if bB == 0 {
		goto dZ
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iM {
		ak = bB
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iM + 1
	ak = bB
bl:
	iP = Fn440(m, X, ak)
	a = m.M
	if iP < 0 {
		j7 = X
		j8 = ak
		goto aZ
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iQ {
		goto bm
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iR
	if iR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bm:
	iS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iS {
		goto bn
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iT
	if iT != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bn:
	if iP != 0 {
		goto Y
	}
	dV = 0
	oC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = Fn434(m, oC, dV, dV)
	a = m.M
	if al != 0 {
		goto d0
	}
	iU = 0
	t = iU
	u = 1026
	v = iU
	w = dV
	goto d
dY:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto d1
	}
	ot = m.G20
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_GivenExceptionMatches(m, iE, ou)
	a = m.M
	if ov == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d1:
	iF = Fn278(m, dS)
	a = m.M
	if iF == 0 {
		goto aY
	}
	aj = iF
	goto bi
Y:
	goto db
dZ:
	iN = m.Env.PyErr_Occurred(m)
	a = m.M
	if iN == 0 {
		goto d2
	}
	oz = m.G20
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_GivenExceptionMatches(m, iN, oA)
	a = m.M
	if oB == 0 {
		ec = X
		ed = dT
		ee = aQ
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	iO = Fn278(m, dU)
	a = m.M
	if iO == 0 {
		ec = X
		ed = dT
		ee = aQ
		goto U
	}
	ak = iO
	goto bl
d0:
	iV = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[3])))
	dW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[13])))
	oE = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, oD, dW, oE)
	a = m.M
	if bC == 0 {
		goto d3
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iW {
		am = bC
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = iW + 1
	am = bC
bo:
	iZ = Fn440(m, al, am)
	a = m.M
	if 0 <= iZ {
		goto d4
	}
	o = am
	n = al
	p = 1026
	q = k
	r = B
	goto c
d3:
	iX = m.Env.PyErr_Occurred(m)
	a = m.M
	if iX == 0 {
		goto d5
	}
	oF = m.G20
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_GivenExceptionMatches(m, iX, oG)
	a = m.M
	if oH == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	iY = Fn278(m, dW)
	a = m.M
	if iY == 0 {
		goto a0
	}
	am = iY
	goto bo
d4:
	i0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i0 {
		goto bp
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i1
	if i1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bp:
	i2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i2 {
		goto bq
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i3
	if i3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bq:
	if iZ == 0 {
		f = B
		ac = bu
		goto p
	}
	goto Y
br:
	j5 = 0
	t = j5
	u = 1027
	v = cs
	w = j5
	goto d
dc:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto d6
	}
	oK = m.G20
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, i6, oL)
	a = m.M
	if oM == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	i7 = Fn278(m, dX)
	a = m.M
	if i7 == 0 {
		goto br
	}
	F = i7
	goto a1
dd:
	i9 = 0
	oO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = Fn434(m, oO, 1, i9)
	a = m.M
	if bE == 0 {
		ek = 0
		el = dY
		em = i9
		en = F
		eo = aR
		goto ax
	}
	oP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	oQ = m.G32
	if oP == oQ {
		goto d7
	}
	an = F
	Y = 0
	ct = -2147483645
	cu = gN
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Y
	oR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = oR
	je = 0
	jf = Fn261(m, an, cu, ct, je)
	a = m.M
	if Y == je {
		goto aa
	}
	jg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jg {
		goto aa
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jh
	if jh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aa:
	ji = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ji {
		goto bs
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jj
	if jj != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bs:
	jk = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jk {
		goto bt
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jl
	if jl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bt:
	jm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jm {
		goto bu
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jn
	if jn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bu:
	d2 = 0
	if jf == d2 {
		cD = dY
		cE = d2
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jf
	if cv == 0 {
		goto ab
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jo {
		goto ab
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jp
	if jp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ab:
	jq = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[3])))
	d3 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[11])))
	oT = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, oS, d3, oT)
	a = m.M
	if bH == 0 {
		goto d8
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jr {
		G = bH
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jr + 1
	G = bH
bv:
	d4 = 1028
	d5 = 0
	oX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = Fn434(m, oX, d5, d5)
	a = m.M
	if aS != 0 {
		goto d9
	}
	t = 0
	u = d4
	v = G
	w = d5
	goto d
d7:
	bF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ja {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ja + 1
ea:
	jb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jb {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = jb + 1
eb:
	d0 = 4
	d1 = c + 96
	jc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jc {
		an = bF
		Y = bG
		ct = d0
		cu = d1
		goto Z
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jd
	if jd != 0 {
		an = bF
		Y = bG
		ct = d0
		cu = d1
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	an = bF
	Y = bG
	ct = d0
	cu = d1
	goto Z
bw:
	j4 = 0
	t = j4
	u = 1028
	v = d2
	w = j4
	goto d
d8:
	js = m.Env.PyErr_Occurred(m)
	a = m.M
	if js == 0 {
		goto ec
	}
	oU = m.G20
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, js, oV)
	a = m.M
	if oW == 0 {
		goto bw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	jt = Fn278(m, d3)
	a = m.M
	if jt == 0 {
		goto bw
	}
	G = jt
	goto bv
d9:
	ju = 0
	oY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = Fn434(m, oY, 1, ju)
	a = m.M
	if bI == 0 {
		t = ju
		u = d4
		v = G
		w = aS
		goto d
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o0 = m.G32
	if oZ == o0 {
		goto ed
	}
	Z = 0
	ao = G
	cw = -2147483645
	cx = gN
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Z
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = o1
	jz = 0
	jA = Fn261(m, ao, cx, cw, jz)
	a = m.M
	if Z == jz {
		goto ad
	}
	jB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jB {
		goto ad
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jC
	if jC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ad:
	jD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jD {
		goto bx
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jE
	if jE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bx:
	jF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jF {
		goto by
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jG
	if jG != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
by:
	jH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jH {
		goto bz
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jI
	if jI != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bz:
	bL = 0
	if jA == bL {
		ef = d4
		eg = bL
		goto K
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jA
	if cy == 0 {
		goto ae
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jJ {
		goto ae
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jK
	if jK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ae:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	o3 = m.G27
	o4 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[1])))
	if o2 != o3 {
		goto af
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if d8&1 == 0 {
		goto ee
	}
	jM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jM {
		T = H
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = jM + 1
	T = H
bA:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jR = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+52))
	jT = *(*int32)(unsafe.Add(a, uint32(jR)+56))
	if jT == 0 {
		goto bB
	}
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	if jU == 0 {
		goto bB
	}
	pc = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, cz, T)
	a = m.M
	bN = pc
bC:
	jV = 1031
	if bN == 0 {
		ec = T
		ed = jV
		ee = bL
		goto U
	}
	jW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jW {
		goto bD
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jX
	if jX != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bD:
	bO = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if bO != 0 {
		goto ef
	}
	t = 0
	u = jV
	v = bN
	w = bL
	goto d
ed:
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jv {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jv + 1
eg:
	jw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jw {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jw + 1
eh:
	d6 = 4
	d7 = c + 96
	jx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jx {
		Z = bK
		ao = bJ
		cw = d6
		cx = d7
		goto ac
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jy
	if jy != 0 {
		Z = bK
		ao = bJ
		cw = d6
		cx = d7
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	Z = bK
	ao = bJ
	cw = d6
	cx = d7
	goto ac
w:
	if bM != 0 {
		T = bM
		goto bA
	}
	jQ = 0
	t = jQ
	u = 1031
	v = jQ
	w = bL
	goto d
ei:
	pb = m.Env.PyLong_FromLong(m, int32(uint32(d9)>>2))
	a = m.M
	bM = pb
	goto w
af:
	pa = m.Env.PyNumber_Rshift(m, H, jL)
	a = m.M
	bM = pa
	goto w
ee:
	jN = d8 & 2
	jO = int32(uint32(d8) >> 3)
	if jO == 1 {
		goto ej
	}
	if jO != 2 {
		goto ek
	}
	pD = int64(*(*uint32)(unsafe.Add(a, uint32(H)+16)))
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(H)+12)))
	kS = pD<<30 | pE
	if jN != 0 {
		goto el
	}
	ez = kS
em:
	if ez < 0 {
		goto af
	}
	o5 = m.Env.PyLong_FromLongLong(m, int64(uint64(ez)>>2))
	a = m.M
	bM = o5
	goto w
ej:
	jP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if jN != 0 {
		goto en
	}
	d9 = jP
eo:
	if 0 <= d9 {
		goto ei
	}
	goto af
ek:
	o6 = m.G27
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+48))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+48))
	o9 = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, H, jL)
	a = m.M
	bM = o9
	goto w
el:
	ez = 0 - kS
	goto em
en:
	d9 = 0 - jP
	goto eo
bB:
	if jS == 0 {
		goto ep
	}
	pd = *(*int32)(unsafe.Add(a, uint32(jS)+12))
	if pd != 0 {
		pe = Fn430(m, cz, T)
		a = m.M
		bN = pe
		goto bC
	}
ep:
	pf = Fn431(m, cz, T)
	a = m.M
	bN = pf
	goto bC
ef:
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = bN
	ea = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jY = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < jY {
		jZ = ea
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = jY + 1
	pg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jZ = pg
eq:
	*(*int32)(unsafe.Add(a, uint32(bO)+20)) = jZ
	eb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j0 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < j0 {
		j1 = eb
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = j0 + 1
	ph = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j1 = ph
er:
	*(*int32)(unsafe.Add(a, uint32(bO)+24)) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cA == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < j2 {
		goto ag
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = j3
	if j3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ex = c
	ey = bO
	goto ah
c9:
	kg = 107829
	goto da
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cF
	pn = m.G1
	po = m.G34
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, pn+56032, c+32)
	a = m.M
	ap = l0
	aq = l1
	ar = bQ
	as = c
	at = kj
	au = j
	av = i
	aw = 0
	ax = aa
	ay = eq
	az = bP
	goto g
}
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, iR, b, cs, bA, dj, ct, dk, cu, dl, cv, dm, cw, dn, cx, iS int32
	var iT, cy, iU, iV, iW, iX, bB, iY, iZ, i0, cz, i1, i2, do, dp, dq int32
	var cA, cB, i3, dr, ds, cC, az, aA, i4, i5, i6, i7, dt, du, bC, dv int32
	var i8, i9, ja, jb, jc, jd, dw, h, je, cD, aR, jf, Y, dx, jg, cE int32
	var dy, aB, aC, ah, d, f, e, dz, dA, dB, jh, c, aS, dC, dD, ji int32
	var jj, dE, cF, jk, aT, g, dF, dG, aU, jl, cG, ai, jm, dH, cH, dI int32
	var cI, dJ, jn, aj, r, E, dK, jo, jp, aD, dL, dM, bD, jq, bE, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, R, jr, dW, js, dX, ak, ad, jt int32
	var dY, ju, jv, jw, jx, jy, cJ, jz, dZ, cK, d0, jA, d1, cL, d2, jB int32
	var jC, cM, d3, d4, jD, d5, jE, jF, K, jG, d6, bF, d7, jH, d8, d9 int32
	var aV, jI, jJ, ea, eb, ec, ed, al, ee, jK, aW, jL, jM, jN, jO, jP int32
	var S, ef, eg, eh, ei, jQ, jR, ej, ek, jS, jT, aX, bG, el, em, en int32
	var eo, jU, jV, jW, jX, ep, jY, eq, T, er, es, jZ, j0, j1, j2, j3 int32
	var et, eu, ev, ew, ex, j4, ey, j5, ez, j6, j7, L, j8, am, eA, j9 int32
	var ka, kb, kc, kd, eB, eC, bH, eD, eE, eF, bI, eG, eH, eI, bJ, eJ int32
	var eK, eL, bK, eM, eN, eO, eP, eQ, eR, eS, ke, eT, eU, aE, kf, aF int32
	var kg, kh, eV, eW, eX, aG, ki, aH, kj, eY, eZ, N, kk, e0, e1, e2 int32
	var e3, e4, e5, aI, kl, cN, aJ, km, e6, e7, cO, kn, ko, e8, e9, fa int32
	var kp, fb, kq, fc, kr, ks, O, kt, fd, ku, kv, kw, kx, ky, fe, ff int32
	var fg, fh, fi, fj, kz, cP, fk, aK, kA, kB, cQ, fl, fm, fn, fo, fp int32
	var fq, kC, cR, kD, aY, fr, fs, kE, kF, kG, ft, kH, cS, kI, ae, kJ int32
	var kK, bL, bM, fu, fv, fw, fx, aZ, aL, fy, fz, s, fA, fB, fC, fD int32
	var cT, kL, fE, fF, kM, kN, kO, kP, kQ, fG, fH, fI, fJ, fK, kR, kS int32
	var U, fL, fM, fN, kT, fO, kU, kV, kW, kX, kY, fP, fQ, fR, fS, fT int32
	var i, fU, bN, kZ, k0, V, k1, k2, k3, fV, bO, fW, k4, k5, fX, k6 int32
	var fY, k7, fZ, bP, f0, f1, f2, f3, f4, an, k8, f5, f6, f7, a0, k9 int32
	var bQ, f8, f9, ga, gb, gc, la, cU, lb, a1, gd, ge, lc, ld, le, gf int32
	var lf, cV, lg, af, lh, li, bR, bS, gg, gh, gi, gj, a2, aM, gk, gl int32
	var j, gm, gn, gp, gq, cW, lj, gr, gs, lk, ll, lm, ln, lo, gt, gu int32
	var gv, gw, gx, lp, lq, W, gy, gz, bT, lr, gA, ls, lt, lu, lv, lw int32
	var gB, gC, gD, gE, gF, gG, X, lx, cX, ly, lz, gH, bU, gI, lA, lB int32
	var gJ, lC, gK, lD, gL, bV, gM, gN, gO, gP, gQ, aN, lE, cY, aO, lF int32
	var gR, gS, cZ, lG, lH, gT, gU, gV, a3, a4, a5, a6, a7, P, t, F int32
	var G, lI, c0, c1, c2, c3, c4, gW, gX, gY, bW, bX, bY, a8, a9, ba int32
	var bb, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, c5, c6, c7, ha int32
	var hb, hc, hd, he, hf, hg, hh, hi, aP, u, v, w, x, bZ, b0, b1 int32
	var b2, b3, c8, hj, hk, hl, lJ, lK, lL, lM, b4, lN, aQ, hm, lO, ag int32
	var lP, hn, lQ, ho, lR, lS, y, lT, hp, hq, hr, lU, hs, lV, ht, lW int32
	var lX, q, lY, hu, c9, lZ, hv, hw, l4, l5, l6, l7, l8, l9, ma, mb int32
	var mc, md, me, b5, mf, mg, da, b6, hx, Q, db, mh, hy, mi, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, b7, mt, Z, b8, mu, mv, mw, hz int32
	var mx, my, hA, hB, hC, hD, hE, bc, hF, hG, hH, hI, mz, mA, dc, dd int32
	var hJ, hK, hL, hM, hN, de, bd, hO, be, hP, hQ, hR, hS, mB, bf, mC int32
	var hT, hU, mD, mE, b9, ca, cb, cc, hV, bg, bh, bi, bj, df, aa, ab int32
	var ac, dg, ao, ap, aq, ar, as, at, bk, bl, bm, bn, bo, bp, bq, hW int32
	var cd, hX, hY, hZ, h0, h1, h2, z, A, k, l, B, n, H, I, o int32
	var p, C, D, ce, h3, h4, cf, h5, h6, cg, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, mF, dh, br, bs, bt, bu, bv, bw, ik, il int32
	var au, av, aw, J, ax, ay, im, in, io, ip, iq, ir, is, it, ch, iu int32
	var iv, ci, iw, ix, cj, iy, iz, ck, iA, iB, cl, iC, iD, bx, cm, mG int32
	var mH, mI, cn, iE, iF, co, iG, iH, cp, iI, iJ, cq, iK, iL, cr, iM int32
	var iN, iO, by, bz int32
	var iP, mJ, mK, mL, iQ int64
	_, _, _, _, _, _ = iX, i0, jc, jI, jX, mI
	di = 0
	iR = m.G0
	b = iR - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	iP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iP
	cs = m.G1
	mJ = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mL
	if l3 == di {
		goto al
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto f
	}
	if bA == 0 {
		goto al
	}
	dj = l1 + l2<<2
	switch l2 {
	case 0:
		goto bm
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto bn
	default:
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB + 5450
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB + 29282
	iY = m.G16
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, bB+107209, b+16)
	a = m.M
m:
	co = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if co == 0 {
		goto u
	}
	iG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iG {
		goto u
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iH
	if iH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
u:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cp == 0 {
		goto v
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iI {
		goto v
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iJ
	if iJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
v:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cq == 0 {
		goto w
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iK {
		goto w
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = iL
	if iL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
w:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cr == 0 {
		goto x
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iM {
		goto x
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iN
	if iN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
x:
	iO = m.G1
	Fn780(m, iO+5423, 2858, iO+2244)
	a = m.M
	by = 0
	bz = b
n:
	m.G0 = bz + 176
	return by
f:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cn == 0 {
		goto m
	}
	iE = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iE {
		goto m
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iF
	if iF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm + 5450
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm + 29282
	mG = m.G16
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_Format(m, mH, cm+107209, b+64)
	a = m.M
	goto f
bp:
	bx = aA + 2
	goto i
bq:
	bx = aA + 3
	goto i
y:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bC != 0 {
		goto br
	}
	dv = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dv + 5450
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i9
	ja = m.G16
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_Format(m, jb, dv+97321, b+48)
	a = m.M
	goto f
ap:
	do = 0
	dp = (do - l2) & 3
	if dp == do {
		cC = l2
		goto bs
	}
	dq = dp
	cA = b + 128 + l2<<2
	cB = l2
bt:
	i3 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if i3 == 0 {
		bx = cB
		goto i
	}
	dr = cB + 1
	ds = dq + -1
	if ds != 0 {
		dq = ds
		cA = cA + 4
		cB = dr
		goto bt
	}
	cC = dr
bs:
	if uint32(l2+-1) < 3 {
		goto y
	}
	az = b + 128 + cC<<2
	aA = cC
bu:
	i4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if i4 == 0 {
		bx = aA
		goto i
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if i5 != 0 {
		goto bv
	}
	bx = aA + 1
	goto i
bm:
	cz = 0
	i1 = m.G1
	i2 = Fn927(m, l3, dj, b+96, cz, b+128, l2, bA, i1+5450, cz)
	a = m.M
	if i2 < cz {
		goto f
	}
	goto ap
al:
	if l2 != 4 {
		goto bo
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cy + 5450
	iU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iU
	iV = m.G16
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, cy+97321, b)
	a = m.M
	goto f
am:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dn + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = 0
	iS = m.G1
	iT = Fn927(m, l3, dj, b+96, cx, b+128, l2, bA, iS+5450, cx)
	a = m.M
	if iT < cx {
		goto f
	}
	if 3 < uint32(l2) {
		goto y
	}
	goto ap
an:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dm {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dm + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	goto am
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dl {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dl + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cu
	goto an
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dk {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dk + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	goto ao
bv:
	i6 = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if i6 == 0 {
		goto bp
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if i7 == 0 {
		goto bq
	}
	dt = 4
	du = aA + dt
	if du != dt {
		az = az + 16
		aA = du
		goto bu
	}
	goto y
br:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	h = *(*int32)(unsafe.Add(a, uint32(b)+132))
	je = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	aR = m.Env.PySequence_List(m, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	jf = m.G1
	if aR != 0 {
		goto bA
	}
	Y = 0
	z = Y
	A = Y
	k = Y
	l = Y
	B = Y
	n = cD
	H = jf + 2244
	I = 2859
	o = Y
	p = Y
	C = Y
	D = Y
b:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ce == 0 {
		goto z
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h3 {
		goto z
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h4
	if h4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
z:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cf == 0 {
		goto A
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h5 {
		goto A
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = h6
	if h6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
A:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cg == 0 {
		goto B
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < h7 {
		goto B
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = h8
	if h8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
B:
	if k == 0 {
		goto C
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h9 {
		goto C
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ia
	if ia != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ib {
		goto D
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ic
	if ic != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	id = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < id {
		goto E
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ie
	if ie != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	ig = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ig {
		goto F
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ih
	if ih != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if n == 0 {
		goto G
	}
	ii = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ii {
		goto G
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ij
	if ij != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	mF = m.G1
	Fn780(m, mF+5423, I, H)
	a = m.M
	dh = 0
	if B == dh {
		au = z
		av = A
		aw = dh
		J = b
		ax = C
		ay = D
		goto H
	}
	br = z
	bs = A
	bt = dh
	bu = B
	bv = C
	bw = D
aq:
	ik = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ik {
		au = br
		av = bs
		aw = bt
		J = b
		ax = bv
		ay = bw
		goto H
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = il
	if il != 0 {
		au = br
		av = bs
		aw = bt
		J = b
		ax = bv
		ay = bw
		goto H
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	au = br
	av = bs
	aw = bt
	J = b
	ax = bv
	ay = bw
H:
	if au == 0 {
		goto I
	}
	im = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < im {
		goto I
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = in
	if in != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	if av == 0 {
		goto J
	}
	io = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < io {
		goto J
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ip
	if ip != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
J:
	if ay == 0 {
		goto K
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iq {
		goto K
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ir
	if ir != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	if ax == 0 {
		goto L
	}
	is = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < is {
		goto L
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = it
	if it != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
L:
	ch = *(*int32)(unsafe.Add(a, uint32(J)+128))
	if ch == 0 {
		goto M
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iu {
		goto M
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iv
	if iv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
M:
	ci = *(*int32)(unsafe.Add(a, uint32(J)+132))
	if ci == 0 {
		goto N
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iw {
		goto N
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ix
	if ix != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
N:
	cj = *(*int32)(unsafe.Add(a, uint32(J)+136))
	if cj == 0 {
		goto O
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iy {
		goto O
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iz
	if iz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
O:
	ck = *(*int32)(unsafe.Add(a, uint32(J)+140))
	if ck == 0 {
		goto P
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iA {
		goto P
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iB
	if iB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
P:
	cl = *(*int32)(unsafe.Add(a, uint32(J)+144))
	if cl == 0 {
		by = aw
		bz = J
		goto n
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iC {
		by = aw
		bz = J
		goto n
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iD
	if iD != 0 {
		by = aw
		bz = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	by = aw
	bz = J
	goto n
bA:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dx
	jg = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if jg != 0 {
		goto bB
	}
	cE = 0
	c0 = cE
	c1 = cE
	c2 = aR
	c3 = dx
	c4 = cE
bC:
	gW = m.G5
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < gX {
		br = c0
		bs = c1
		bt = gW
		bu = c2
		bv = c3
		bw = c4
		goto aq
	}
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(gY))) = gX + 1
	br = c0
	bs = c1
	bt = gY
	bu = c2
	bv = c3
	bw = c4
	goto aq
ar:
	hW = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = aj
	if cd == 0 {
		goto Q
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hX {
		goto Q
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hY
	if hY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
Q:
	if r == 0 {
		goto R
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hZ {
		goto R
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h0
	if h0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	if E == 0 {
		z = c
		A = g
		k = bk
		l = bl
		B = d
		n = bm
		H = bn
		I = bo
		o = bp
		p = bq
		C = f
		D = e
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h1 {
		z = c
		A = g
		k = bk
		l = bl
		B = d
		n = bm
		H = bn
		I = bo
		o = bp
		p = bq
		C = f
		D = e
		goto b
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h2
	if h2 != 0 {
		z = c
		A = g
		k = bk
		l = bl
		B = d
		n = bm
		H = bn
		I = bo
		o = bp
		p = bq
		C = f
		D = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	z = c
	A = g
	k = bk
	l = bl
	B = d
	n = bm
	H = bn
	I = bo
	o = bp
	p = bq
	C = f
	D = e
	goto b
e:
	bk = 0
	bl = ao
	bm = ap
	bn = aq
	bo = ar
	bp = as
	bq = at
	goto ar
d:
	dg = 0
	ao = dg
	ap = aa
	aq = ab
	ar = ac
	as = dg
	at = dg
	goto e
as:
	aa = R
	ab = bE
	ac = bD
	goto d
j:
	df = 0
	bk = bg
	bl = df
	bm = bh
	bn = bi
	bo = bj
	bp = df
	bq = df
	goto ar
o:
	hV = 0
	ao = b9
	ap = ca
	aq = cb
	ar = cc
	as = hV
	at = hV
	goto e
at:
	hk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hk {
		goto au
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hl
	if hl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	if hj == 0 {
		goto bD
	}
	lJ = m.Env.PyThreadState_Get(m)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn805(m, lJ, lK, lL, lM)
	a = m.M
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	lN = m.G1
	aa = b4
	ab = lN + 2244
	ac = 2873
	goto d
p:
	c8 = 0
	z = c
	A = g
	k = c8
	l = c8
	B = d
	n = bZ
	H = b0
	I = b1
	o = b2
	p = c8
	C = f
	D = b3
	goto b
a:
	bZ = u
	b0 = v
	b1 = w
	b2 = 0
	b3 = x
	goto p
g:
	u = 0
	v = aP
	w = eT
	x = e
	goto a
av:
	bZ = 0
	b0 = hh
	b1 = 2887
	b2 = hi
	b3 = e
	goto p
aw:
	hg = 0
	z = c
	A = g
	k = hg
	l = hg
	B = d
	n = hb
	H = hc
	I = hd
	o = he
	p = hf
	C = f
	D = s
	goto b
S:
	ha = 0
	hb = ha
	hc = c5
	hd = c6
	he = ha
	hf = c7
	goto aw
ax:
	hb = g7
	hc = g8
	hd = 2889
	he = g9
	hf = 0
	goto aw
ay:
	g7 = g5
	g8 = g6
	g9 = 0
	goto ax
az:
	g4 = 0
	z = c
	A = g
	k = g4
	l = g4
	B = d
	n = gZ
	H = g0
	I = g1
	o = g2
	p = g3
	C = f
	D = j
	goto b
k:
	gZ = a8
	g0 = a9
	g1 = ba
	g2 = bb
	g3 = 0
	goto az
q:
	a8 = 0
	a9 = bW
	ba = bX
	bb = bY
	goto k
bB:
	dy = b + 100
	aB = 0
	aC = aB
	ah = aB
	d = aR
	f = aB
	e = aB
	dz = aB
	dA = aB
bE:
	dB = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[19])))
	c = Fn1014(m, d, jh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto bF
	}
	aS = 0
	z = aC
	A = ah
	k = aS
	l = aS
	B = d
	n = aS
	H = dB + 2244
	I = 2861
	o = aS
	p = aS
	C = f
	D = e
	goto b
bG:
	c0 = c
	c1 = g
	c2 = t
	c3 = F
	c4 = G
	goto bC
bF:
	if aC == 0 {
		goto T
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto T
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
T:
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jj = m.G33
	if ji != jj {
		goto bH
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	g = c
bJ:
	if ah == 0 {
		goto U
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dF {
		goto U
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG
	if dG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	cG = jl
bK:
	ai = *(*int32)(unsafe.Add(a, uint32(cG)))
	if ai == 0 {
		goto bL
	}
	jm = m.G5
	if ai != jm {
		goto bM
	}
bL:
	dH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if dH != 0 {
		cG = dH
		goto bK
	}
	cH = 0
	aj = cH
	r = cH
	E = cH
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dK {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dK + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jd
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	aD = m.Env.PyObject_VectorcallMethod(m, jp, b+96, int32(-2147483646), int32(0))
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto aA
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if aD != 0 {
		goto bP
	}
	bD = 2864
bQ:
	jq = m.G1
	if aD != 0 {
		goto bR
	}
	bE = jq + 2244
bS:
	if aD == 0 {
		goto bT
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dN {
		goto aB
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO
	if dO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aB:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP
	if r == dP {
		goto V
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dQ {
		goto V
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dR
	if dR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	if aj == 0 {
		goto W
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dS {
		goto W
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dT
	if dT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	if E == 0 {
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dU {
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dV
	if dV == 0 {
		goto aC
	}
h:
	ke = m.G1
	eT = 2879
	eU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eU != -1 {
		goto bU
	}
	aP = ke + 2244
	goto g
bH:
	cF = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	jk = m.G1
	if cF != 0 {
		g = cF
		goto bJ
	}
	aT = 0
	z = c
	A = ah
	k = aT
	l = aT
	B = d
	n = aT
	H = jk + 2244
	I = 2862
	o = aT
	p = aT
	C = f
	D = e
	goto b
bM:
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dI {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dI + 1
bV:
	cI = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dJ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dJ + 1
bW:
	jn = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aj = ai
	r = cI
	E = jn
	goto bN
bP:
	bD = dA
	goto bQ
bR:
	bE = dz
	goto bS
aC:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto h
bT:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	jr = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	js = m.G51
	dX = 2864
	if dW == 0 {
		aa = R
		ab = jr + 2244
		ac = dX
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(js)))
	if ak == ad {
		goto X
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(jt)+84))
	if dY&67108864 == 0 {
		goto bX
	}
	ju = Fn1041(m, ak, ad)
	a = m.M
	cM = ju
aD:
	if cM == 0 {
		goto as
	}
X:
	d3 = m.G1
	Fn780(m, d3+5423, bD, bE)
	a = m.M
	Fn941(m, aU, b+172, b+168, b+164)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[21])))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if d5 == 0 {
		goto bY
	}
	jE = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, c, d4)
	a = m.M
	K = jE
bZ:
	jG = m.G1
	if K != 0 {
		goto b0
	}
	aa = R
	ab = jG + 2244
	ac = 2867
	goto d
bX:
	jv = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+84))
	if -1 < jw {
		goto r
	}
	if -1 < dY {
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	if jx&1073741824 == 0 {
		goto r
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if jy&64 == 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if cJ == 0 {
		goto b1
	}
	jz = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if 1 <= dZ {
		goto b2
	}
	aa = R
	ab = jz + 2244
	ac = dX
	goto d
r:
	jC = m.Env.PyErr_GivenExceptionMatches(m, ak, ad)
	a = m.M
	cM = jC
	goto aD
b1:
	cL = ak
b3:
	if cL == 0 {
		goto b4
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if d2 != ad {
		cL = d2
		goto b3
	}
	goto X
b2:
	cK = cJ + 16
	d0 = dZ
b5:
	jA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if jA == ad {
		goto X
	}
	d1 = d0 + -1
	if d1 != 0 {
		cK = cK + 4
		d0 = d1
		goto b5
	}
	goto as
b4:
	jB = m.G23
	cM = base.B2i32(ad == jB)
	goto aD
bY:
	jF = m.Env.PyObject_GetAttr(m, c, d4)
	a = m.M
	K = jF
	goto bZ
b0:
	d6 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[22])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[23])))
	if d7 < 1 {
		goto aE
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if jH != 16 {
		goto aE
	}
	d8 = m.G1
	d9 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[23]))) = d9
	aV = *(*int32)(unsafe.Add(a, uint32(d8+914564+d9<<2)+uint32(_consts[24])))
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = iQ
	*(*int64)(unsafe.Add(a, uint32(aV))) = iQ
	jI = m.Env.PyObject_Init(m, aV, bF)
	a = m.M
	m.Env.PyObject_GC_Track(m, aV)
	a = m.M
	al = aV
b6:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = K
	ee = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ee {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ee + 1
b7:
	jK = m.G2
	aW = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[25])))
	jM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[26])))
	jN = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[27])))
	jO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[28])))
	jP = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[29])))
	S = Fn939(m, jL, jK+322, jM, al, jN, jO, jP)
	a = m.M
	if S == 0 {
		aX = al
		goto Y
	}
	ef = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ef {
		goto aF
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eg
	if eg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aF:
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto aG
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aG:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+60)))
	jR = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+60)) = uint8(jR)
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ej
	if jQ != ej {
		ek = m.G1
		jS = m.G34
		jT = *(*int32)(unsafe.Add(a, uint32(jS)))
		m.Env.PyErr_SetString(m, jT, ek+58629)
		a = m.M
		b9 = S
		ca = R
		cb = ek + 2244
		cc = 2866
		goto o
	}
	jW = m.G5
	jX = Fn796(m, S, jW, b+96)
	a = m.M
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+60)) = uint8(ep)
	jY = m.G1
	eq = 2866
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T != 0 {
		goto b8
	}
	b9 = S
	ca = ep
	cb = jY + 2244
	cc = eq
	goto o
Y:
	bG = 2866
	el = m.G1
	em = el + 2244
	Fn780(m, el+33877, bG, em)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < en {
		bg = K
		bh = R
		bi = em
		bj = bG
		goto j
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eo
	jU = m.G1
	if eo == 0 {
		goto b9
	}
	bg = K
	bh = R
	bi = jU + 2244
	bj = bG
	goto j
aE:
	jJ = *(*int32)(unsafe.Add(a, uint32(bF)+152))
	ea = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, bF, 0)
	a = m.M
	if ea != 0 {
		al = ea
		goto b6
	}
	eb = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ec {
		aX = eb
		goto Y
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = ec + 1
	aX = ed
	goto Y
b9:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	jV = m.G1
	bg = K
	bh = R
	bi = jV + 2244
	bj = bG
	goto j
b8:
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < er {
		goto aH
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = es
	if es != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aH:
	jZ = m.G26
	if T == jZ {
		goto aI
	}
	j0 = m.G14
	if T == j0 {
		goto aI
	}
	j1 = m.G5
	if T != j1 {
		goto ca
	}
aI:
	j2 = m.G26
	ev = base.B2i32(T == j2)
cb:
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ew {
		goto aJ
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ex
	if ex != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	if ev != 0 {
		goto cc
	}
	j4 = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[30])))
	j5 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if ez == 0 {
		goto cd
	}
	j6 = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, bC, ey)
	a = m.M
	L = j6
ce:
	j8 = m.G1
	am = 0
	eA = 2871
	if L != 0 {
		goto cf
	}
	b9 = am
	ca = 0
	cb = j8 + 2244
	cc = eA
	goto o
ca:
	j3 = m.G1
	et = 0
	eu = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if et <= eu {
		ev = eu
		goto cb
	}
	bg = T
	bh = et
	bi = j3 + 2244
	bj = eq
	goto j
cc:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bH == 0 {
		goto Z
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eD {
		goto Z
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = eE
	if eE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
Z:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eF
	bI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bI == eF {
		goto aa
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eG {
		goto aa
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eH
	if eH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aa:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eI
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bJ == eI {
		goto ab
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eJ {
		goto ab
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eK
	if eK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ab:
	eL = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aj
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eM
	if bK == eM {
		goto ac
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eN {
		goto ac
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eO
	if eO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ac:
	if r == 0 {
		goto ad
	}
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eP {
		goto ad
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if E == 0 {
		goto h
	}
	eR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eR {
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eS
	if eS != 0 {
		goto h
	}
	goto aC
cd:
	j7 = m.Env.PyObject_GetAttr(m, bC, ey)
	a = m.M
	L = j7
	goto ce
cf:
	j9 = m.G26
	if L == j9 {
		goto aK
	}
	ka = m.G14
	if L == ka {
		goto aK
	}
	kb = m.G5
	if L != kb {
		goto cg
	}
aK:
	kc = m.G26
	hj = base.B2i32(L == kc)
	goto at
cg:
	kd = m.G1
	eB = 0
	eC = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if eB <= eC {
		hj = eC
		goto at
	}
	bg = L
	bh = eB
	bi = kd + 2244
	bj = eA
	goto j
bU:
	aE = m.Env.PyLong_FromSsize_t(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	kf = m.G1
	if aE == 0 {
		aP = kf + 2244
		goto g
	}
	aF = Fn948(m, h, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	kg = m.G1
	if aF == 0 {
		aP = kg + 2244
		goto g
	}
	kh = m.G1
	eV = m.Env.PyObject_Size(m, aF)
	a = m.M
	if eV == -1 {
		aP = kh + 2244
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eW {
		goto aL
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eX
	if eX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aL:
	aG = m.Env.PyLong_FromSsize_t(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aG
	ki = m.G1
	if aG == 0 {
		aP = ki + 2244
		goto g
	}
	aH = Fn1156(m, dw, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	kj = m.G1
	if aH == 0 {
		aP = kj + 2244
		goto g
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aM:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	kk = m.G1
	e0 = Fn1157(m, aE, aH)
	a = m.M
	if !(N <= e0) {
		u = N
		v = kk + 2244
		w = eT
		x = e
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e1 {
		goto aN
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e2
	if e2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e3 {
		goto aO
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e4
	if e4 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aO:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e5
	if e0 == e5 {
		goto ch
	}
	aI = Fn948(m, h, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aI
	kl = m.G1
	cN = 2880
	if aI != 0 {
		goto ci
	}
	u = N
	v = kl + 2244
	w = cN
	x = e
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if lI != 0 {
		aC = c
		ah = g
		d = t
		f = F
		e = G
		dz = bE
		dA = bD
		goto bE
	}
	goto bG
l:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	P = a4
	t = a5
	F = a6
	G = a7
	goto c
ch:
	kp = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[31])))
	kq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if fc == 0 {
		goto cj
	}
	kr = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	O = kr
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	kt = m.G1
	fd = 2885
	if O != 0 {
		goto cl
	}
	u = N
	v = kt + 2244
	w = fd
	x = e
	goto a
ci:
	aJ = m.Env.PyNumber_InPlaceAdd(m, aI, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	km = m.G1
	if aJ == 0 {
		u = N
		v = km + 2244
		w = cN
		x = e
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e6 {
		goto aP
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e7
	if e7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aP:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cO
	kn = Fn1016(m, h, -1, aJ, 1)
	a = m.M
	ko = m.G1
	if !(cO <= kn) {
		u = cO
		v = ko + 2244
		w = cN
		x = e
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if !(e8 <= 1073741823) {
		P = b + 164
		t = d
		F = f
		G = e
		goto c
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e9
	fa = b + 164
	if e9 == 0 {
		a3 = aJ
		a4 = fa
		a5 = d
		a6 = f
		a7 = e
		goto l
	}
	P = fa
	t = d
	F = f
	G = e
	goto c
cj:
	ks = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	O = ks
	goto ck
cl:
	ku = m.G26
	if O == ku {
		goto aQ
	}
	kv = m.G14
	if O == kv {
		goto aQ
	}
	kw = m.G5
	if O != kw {
		goto cm
	}
aQ:
	kx = m.G26
	fg = base.B2i32(O == kx)
cn:
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fh {
		goto aR
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	if fi != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aR:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fj
	if fg == fj {
		i = e
		goto ae
	}
	kz = m.G1
	cP = 2886
	fk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fk != -1 {
		goto co
	}
	u = N
	v = kz + 2244
	w = cP
	x = e
	goto a
cm:
	ky = m.G1
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if fe <= ff {
		fg = ff
		goto cn
	}
	bZ = 0
	b0 = ky + 2244
	b1 = fd
	b2 = fe
	b3 = e
	goto p
cp:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gb
	gc = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[32])))
	cU = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[33])))
	lb = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, la, cU, lb)
	a = m.M
	if a1 == gb {
		goto cq
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gd {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gd + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	af = a1
cs:
	lh = *(*int32)(unsafe.Add(a, uint32(af)+4))
	li = m.G32
	if lh == li {
		goto ct
	}
	a2 = af
	aM = 0
	gk = -2147483647
	gl = dy
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	j = Fn772(m, a2, gl, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	if aM == 0 {
		goto af
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gm {
		goto af
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gn
	if gn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gp {
		goto aS
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gq
	if gq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aS:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	lj = m.G1
	if j != 0 {
		goto cv
	}
	u = cW
	v = lj + 2244
	w = 2897
	x = i
	goto a
cw:
	an = m.Env.PySequence_List(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = an
	k8 = m.G1
	if an != 0 {
		goto cx
	}
	u = N
	v = k8 + 2244
	w = 2893
	x = i
	goto a
aT:
	V = m.Env.PyNumber_Add(m, s, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = V
	k1 = m.G1
	if V != 0 {
		goto cy
	}
	g7 = 0
	g8 = k1 + 2244
	g9 = cT
	goto ax
ae:
	fU = m.G1
	bN = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[20])))
	k0 = m.Env.PyObject_HasAttrWithError(m, c, kZ)
	a = m.M
	switch k0 + 1 {
	case 0:
		z = c
		A = g
		k = bN
		l = bN
		B = d
		n = N
		H = fU + 2244
		I = 2891
		o = bN
		p = bN
		C = f
		D = i
		goto b
	case 1:
		goto cw
	default:
		goto cp
	}
co:
	aK = m.Env.PyLong_FromSsize_t(m, fk+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aK
	kA = m.G1
	if aK == 0 {
		u = N
		v = kA + 2244
		w = cP
		x = e
		goto a
	}
	kB = m.G1
	cQ = 0
	fl = Fn1157(m, aK, dw)
	a = m.M
	if !(cQ <= fl) {
		bZ = 0
		b0 = kB + 2244
		b1 = cP
		b2 = cQ
		b3 = e
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fm {
		goto aU
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fn
	if fn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aU:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fo
	if fl == fo {
		i = e
		goto ae
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fp
	fq = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[32])))
	cR = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[33])))
	kD = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cR, kD)
	a = m.M
	if aY == fp {
		goto cz
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fr {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fr + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
	ae = aY
cB:
	kJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kK = m.G32
	if kJ == kK {
		goto cC
	}
	aZ = ae
	aL = 0
	fy = -2147483647
	fz = dy
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	s = Fn772(m, aZ, fz, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s
	if aL == 0 {
		goto ag
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fA {
		goto ag
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fB
	if fB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fC {
		goto aV
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fD
	if fD != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aV:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cT
	kL = m.G1
	if s != 0 {
		goto cE
	}
	hh = kL + 2244
	hi = cT
	goto av
cz:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto aW
	}
	kE = m.G20
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, fs, kF)
	a = m.M
	if kG != 0 {
		goto cF
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ft
	kH = m.G1
	u = ft
	v = kH + 2244
	w = 2887
	x = e
	goto a
aW:
	cS = Fn783(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	kI = m.G1
	if cS != 0 {
		ae = cS
		goto cB
	}
	hh = kI + 2244
	hi = cQ
	goto av
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
cC:
	bL = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fu {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fu + 1
cG:
	fv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fv {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fv + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	fw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fw {
		goto aX
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fx
	if fx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aX:
	aZ = bM
	aL = bL
	fy = 2
	fz = b + 96
	goto cD
cE:
	if e == 0 {
		goto ah
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fE {
		goto ah
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fF
	if fF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	kM = m.G26
	if s == kM {
		goto aY
	}
	kN = m.G14
	if s == kN {
		goto aY
	}
	kO = m.G5
	if s != kO {
		goto cI
	}
aY:
	kP = m.G26
	fI = base.B2i32(s == kP)
cJ:
	if fI != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fJ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fJ + 1
cK:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fK
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	U = m.Env.PyObject_VectorcallMethod(m, kS, b+96, int32(-2147483647), fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		goto aZ
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fN
	kT = m.G1
	fO = 2888
	if U != 0 {
		goto cL
	}
	c5 = kT + 2244
	c6 = fO
	c7 = fN
	goto S
cI:
	kQ = m.G1
	fG = 0
	fH = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if fG <= fH {
		fI = fH
		goto cJ
	}
	c5 = kQ + 2244
	c6 = 2888
	c7 = fG
	goto S
cL:
	kU = m.G26
	if U == kU {
		goto a0
	}
	kV = m.G14
	if U == kV {
		goto a0
	}
	kW = m.G5
	if U != kW {
		goto cM
	}
a0:
	kX = m.G26
	fR = base.B2i32(U == kX)
cN:
	fS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fS {
		goto a1
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fT
	if fT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if fR != 0 {
		goto aT
	}
	i = s
	goto ae
cM:
	kY = m.G1
	fP = 0
	fQ = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if fP <= fQ {
		fR = fQ
		goto cN
	}
	c5 = kY + 2244
	c6 = fO
	c7 = fP
	goto S
cy:
	k2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k3 = m.G11
	if k2 != k3 {
		goto cO
	}
	fV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fV <= bO {
		goto a2
	}
	if bO <= fV>>1 {
		goto a2
	}
	fW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fW {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fW + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bO + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(k4+bO<<2))) = V
s:
	f2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if f2 <= 1073741823 {
		goto cQ
	}
	P = b + 164
	t = d
	F = f
	G = s
	goto c
cO:
	fY = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	fZ = 0
	bP = m.Env.PyObject_VectorcallMethod(m, k7, b+96, int32(-2147483646), fZ)
	a = m.M
	if bP != 0 {
		goto cR
	}
	g5 = fZ
	g6 = fY + 2244
	goto ay
a2:
	k5 = m.G1
	fX = 0
	k6 = m.Env.PyList_Append(m, h, V)
	a = m.M
	if fX <= k6 {
		goto s
	}
	g5 = fX
	g6 = k5 + 2244
	goto ay
cR:
	f0 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f0 {
		goto s
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f1
	if f1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto s
cQ:
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f3
	f4 = b + 164
	if f3 == 0 {
		a3 = V
		a4 = f4
		a5 = d
		a6 = f
		a7 = s
		goto l
	}
	P = f4
	t = d
	F = f
	G = s
	goto c
cx:
	if f == 0 {
		goto ai
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto ai
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f6
	if f6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f7
	a0 = m.Env.PyNumber_Add(m, an, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	k9 = m.G1
	if a0 == 0 {
		bQ = 0
		z = c
		A = g
		k = bQ
		l = bQ
		B = d
		n = f7
		H = k9 + 2244
		I = 2894
		o = bQ
		p = bQ
		C = an
		D = i
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(f8 <= 1073741823) {
		P = b + 164
		t = a0
		F = an
		G = i
		goto c
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f9
	ga = b + 164
	if f9 == 0 {
		a3 = d
		a4 = ga
		a5 = a0
		a6 = an
		a7 = i
		goto l
	}
	P = ga
	t = a0
	F = an
	G = i
	goto c
cq:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto a3
	}
	lc = m.G20
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_GivenExceptionMatches(m, ge, ld)
	a = m.M
	if le != 0 {
		goto cS
	}
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gf
	lf = m.G1
	u = gf
	v = lf + 2244
	w = 2897
	x = i
	goto a
a3:
	cV = Fn783(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cV
	lg = m.G1
	if cV != 0 {
		af = cV
		goto cs
	}
	u = N
	v = lg + 2244
	w = 2897
	x = i
	goto a
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
ct:
	bR = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gg {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gg + 1
cT:
	gh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gh {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gh + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bS
	gi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gi {
		goto a4
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gj
	if gj != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a4:
	a2 = bS
	aM = bR
	gk = 2
	gl = b + 96
	goto cu
cv:
	if i == 0 {
		goto aj
	}
	gr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gr {
		goto aj
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gs
	if gs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	lk = m.G26
	if j == lk {
		goto a5
	}
	ll = m.G14
	if j == ll {
		goto a5
	}
	lm = m.G5
	if j != lm {
		goto cV
	}
a5:
	ln = m.G26
	gv = base.B2i32(j == ln)
cW:
	if gv != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gw {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gw + 1
cX:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gx
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	W = m.Env.PyObject_VectorcallMethod(m, lq, b+96, int32(-2147483647), gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = W
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto a7
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gz
	if gz != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	lr = m.G1
	gA = 2898
	if W != 0 {
		goto cY
	}
	bW = lr + 2244
	bX = gA
	bY = bT
	goto q
cV:
	lo = m.G1
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gt <= gu {
		gv = gu
		goto cW
	}
	bW = lo + 2244
	bX = 2898
	bY = gt
	goto q
cZ:
	aN = Fn948(m, h, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aN
	lE = m.G1
	cY = 2902
	if aN != 0 {
		goto c0
	}
	bW = lE + 2244
	bX = cY
	bY = bT
	goto q
a6:
	X = m.Env.PyNumber_Add(m, j, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
	lx = m.G1
	cX = 2899
	if X != 0 {
		goto c1
	}
	a8 = cW
	a9 = lx + 2244
	ba = cX
	bb = 0
	goto k
cY:
	ls = m.G26
	if W == ls {
		goto a8
	}
	lt = m.G14
	if W == lt {
		goto a8
	}
	lu = m.G5
	if W != lu {
		goto c2
	}
a8:
	lv = m.G26
	gE = base.B2i32(W == lv)
c3:
	gF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gF {
		goto a9
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gG
	if gG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a9:
	if gE == 0 {
		goto cZ
	}
	goto a6
c2:
	lw = m.G1
	gB = 0
	gC = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if gB <= gC {
		gE = gC
		goto c3
	}
	gD = 0
	gZ = gD
	g0 = lw + 2244
	g1 = gA
	g2 = gD
	g3 = gB
	goto az
c1:
	ly = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lz = m.G11
	if ly != lz {
		goto c4
	}
	gH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gH <= bU {
		goto ba
	}
	if bU <= gH>>1 {
		goto ba
	}
	gI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gI {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gI + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bU + 1
	lA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(lA+bU<<2))) = X
t:
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if gO <= 1073741823 {
		goto c6
	}
	P = b + 164
	t = d
	F = f
	G = j
	goto c
c4:
	gK = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	gL = 0
	bV = m.Env.PyObject_VectorcallMethod(m, lD, b+96, int32(-2147483646), gL)
	a = m.M
	if bV != 0 {
		goto c7
	}
	a8 = gL
	a9 = gK + 2244
	ba = cX
	bb = 0
	goto k
ba:
	lB = m.G1
	gJ = 0
	lC = m.Env.PyList_Append(m, h, X)
	a = m.M
	if gJ <= lC {
		goto t
	}
	a8 = gJ
	a9 = lB + 2244
	ba = cX
	bb = 0
	goto k
c7:
	gM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gM {
		goto t
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gN
	if gN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto t
c6:
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	gQ = b + 164
	if gP == 0 {
		a3 = X
		a4 = gQ
		a5 = d
		a6 = f
		a7 = j
		goto l
	}
	P = gQ
	t = d
	F = f
	G = j
	goto c
c0:
	aO = m.Env.PyNumber_InPlaceAdd(m, aN, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	lF = m.G1
	if aO == 0 {
		bW = lF + 2244
		bX = cY
		bY = bT
		goto q
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gR {
		goto bb
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gS
	if gS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bb:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cZ
	lG = Fn1016(m, h, -1, aO, 1)
	a = m.M
	lH = m.G1
	if !(cZ <= lG) {
		a8 = cZ
		a9 = lH + 2244
		ba = cY
		bb = 0
		goto k
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if !(gT <= 1073741823) {
		P = b + 172
		t = d
		F = f
		G = j
		goto c
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gU
	gV = b + 172
	if gU != 0 {
		P = gV
		t = d
		F = f
		G = j
		goto c
	}
	a3 = aO
	a4 = gV
	a5 = d
	a6 = f
	a7 = j
	goto l
bD:
	aQ = 2875
	hm = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[36])))
	ag = Fn769(m, lO)
	a = m.M
	if ag == 0 {
		b9 = am
		ca = 0
		cb = hm + 2244
		cc = aQ
		goto o
	}
	lP = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[37])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if ho == 0 {
		goto c8
	}
	lR = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, ag, hn)
	a = m.M
	y = lR
c9:
	lT = m.G1
	if y != 0 {
		goto da
	}
	hp = 0
	ao = am
	ap = hp
	aq = lT + 2244
	ar = aQ
	as = hp
	at = ag
	goto e
c8:
	lS = m.Env.PyObject_GetAttr(m, ag, hn)
	a = m.M
	y = lS
	goto c9
da:
	hq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hq {
		goto bc
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hr
	if hr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bc:
	lU = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[38])))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if ht == 0 {
		goto db
	}
	lW = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, c, hs)
	a = m.M
	q = lW
dc:
	lY = m.G1
	if q != 0 {
		goto dd
	}
	hu = 0
	ao = am
	ap = hu
	aq = lY + 2244
	ar = 2876
	as = y
	at = hu
	goto e
db:
	lX = m.Env.PyObject_GetAttr(m, c, hs)
	a = m.M
	q = lX
	goto dc
dd:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lZ = m.G33
	if c9 != lZ {
		goto de
	}
	hv = *(*int32)(unsafe.Add(a, uint32(q)))
	if hv <= 1073741823 {
		goto df
	}
	Q = q
ak:
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mh = m.G33
	if db != mh {
		goto dg
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hy {
		Z = c
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hy + 1
	Z = c
bd:
	b8 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	hz = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	mx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	my = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	hB = 25
	hC = 31
	hD = 2
	hE = 7
	bc = Fn935(m, b+96, 5, mx+my+66, hA<<(uint(hB)%32)>>(uint(hC)%32)+int32(uint32(hA)>>(uint(hD)%32))&hE|(hz<<(uint(hB)%32)>>(uint(hC)%32)+int32(uint32(hz)>>(uint(hD)%32))&hE))
	a = m.M
	if bc != 0 {
		goto dh
	}
	ao = am
	ap = Q
	aq = b8 + 2244
	ar = 2876
	as = y
	at = Z
	goto e
be:
	if 1073741823 < da {
		Q = b6
		goto ak
	}
	hx = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hx
	if hx != 0 {
		Q = b6
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Q = b6
	goto ak
de:
	l4 = m.G27
	if c9 != l4 {
		goto di
	}
	l5 = m.G27
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	l7 = m.T0[l6].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b5 = l7
bf:
	mf = m.G1
	if b5 != 0 {
		goto dj
	}
	ao = am
	ap = 0
	aq = mf + 2244
	ar = 2876
	as = y
	at = q
	goto e
df:
	hw = hv + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hw
	da = hw
	b6 = q
	goto be
di:
	l8 = m.G25
	if c9 == l8 {
		l9 = m.G25
		ma = *(*int32)(unsafe.Add(a, uint32(l9)+44))
		mb = m.T0[ma].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		b5 = mb
		goto bf
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[42])))
	me = m.Env.PyObject_Format(m, q, md)
	a = m.M
	b5 = me
	goto bf
dj:
	mg = *(*int32)(unsafe.Add(a, uint32(q)))
	da = mg
	b6 = b5
	goto be
dg:
	mi = m.G27
	if db != mi {
		goto dk
	}
	mj = m.G27
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+44))
	ml = m.T0[mk].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b7 = ml
bg:
	mt = m.G1
	if b7 != 0 {
		Z = b7
		goto bd
	}
	ao = am
	ap = Q
	aq = mt + 2244
	ar = 2876
	as = y
	at = 0
	goto e
dk:
	mm = m.G25
	if db == mm {
		mn = m.G25
		mo = *(*int32)(unsafe.Add(a, uint32(mn)+44))
		mp = m.T0[mo].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		b7 = mp
		goto bg
	}
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[42])))
	ms = m.Env.PyObject_Format(m, c, mr)
	a = m.M
	b7 = ms
	goto bg
dh:
	hF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hF {
		goto bh
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hG
	if hG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bh:
	hH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hH {
		goto bi
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hI
	if hI != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bi:
	mz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mA = m.G32
	if mz == mA {
		goto dl
	}
	hN = -2147483647
	de = 0
	bd = y
	hO = b + 160
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	be = Fn772(m, bd, hO, hN)
	a = m.M
	Fn746(m, de)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hP {
		goto bj
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hQ
	if hQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bj:
	hR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hR {
		goto bk
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hS
	if hS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bk:
	mB = m.G1
	if be != 0 {
		goto dn
	}
	aa = 0
	ab = mB + 2244
	ac = aQ
	goto d
dl:
	dc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hJ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = hJ + 1
do:
	hK = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hK {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = hK + 1
dp:
	hL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hL {
		goto bl
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hM
	if hM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bl:
	hN = 2
	de = dd
	bd = dc
	hO = b + 156
	goto dm
dn:
	bf = 0
	Fn815(m, be, bf, bf)
	a = m.M
	mC = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(be)))
	if !(hT <= 1073741823) {
		aa = bf
		ab = mC + 2244
		ac = aQ
		goto d
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hU
	mD = m.G1
	if hU != 0 {
		aa = bf
		ab = mD + 2244
		ac = aQ
		goto d
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	mE = m.G1
	aa = bf
	ab = mE + 2244
	ac = aQ
	goto d
}
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k3, b, eq, k4, er, c7, c8, es, c9, et, k5, k6, eu, b8, ev, da int32
	var k7, b9, k8, k9, la, ca, ew, ex, cb, ey, db, dc, ez, cc, eA, i int32
	var d, eB, aj, ak, lb, dd, al, lc, eC, de, aG, ld, eD, eE, eF, le int32
	var lf, lg, cd, eG, eH, eI, eJ, df, eK, lh, aH, J, K, li, lj, eL int32
	var eM, lk, ll, ce, eN, eO, eP, eQ, eR, lm, eS, ln, lo, dg, lp, lq int32
	var eT, lr, eU, ls, lt, lu, lv, a7, eV, eW, eX, eY, u, eZ, e0, e1 int32
	var e2, e3, e4, e5, cf, lw, lx, j, e6, e7, e8, e9, fa, ly, dh, lz int32
	var a8, fb, fc, lA, lB, lC, fd, am, fe, ff, fg, fh, fi, lD, di, lE int32
	var a9, fj, fk, lF, lG, lH, fl, G, fm, fn, fo, fp, lI, lJ, lK, lL int32
	var aI, fq, fr, fs, ft, dj, an, lM, dk, ao, lN, fu, dl, fv, dm, fw int32
	var lO, ap, v, w, fx, lP, dn, lQ, ba, fy, fz, lR, lS, lT, fA, H int32
	var lU, fB, lV, fC, lW, lX, L, cg, fD, lY, lZ, do, dp, fE, fF, fG int32
	var fH, bb, fI, aJ, fJ, N, fK, fL, fM, fN, l4, fO, l5, fP, l6, l7 int32
	var I, ch, fQ, fR, l8, dq, l9, bc, fS, fT, ma, mb, mc, fU, O, md int32
	var fV, me, fW, mf, mg, P, fX, fY, fZ, mh, mi, dr, ds, f0, f1, f2 int32
	var f3, f4, aK, bd, f5, be, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, bf, mj, ci, cj, aq, X, mk, gl, ml, mm, mn int32
	var mo, mp, dt, gm, du, gn, mq, gp, dv, gq, mr, ms, dw, gr, mt, ck int32
	var gs, cl, gt, gu, gv, cm, gw, gx, gy, gz, gA, gB, gC, gD, dx, dy int32
	var dz, c, e, mu, gE, mv, gF, mw, mx, gG, dA, gH, my, dB, mz, bg int32
	var gI, gJ, mA, mB, mC, gK, Q, mD, gL, mE, gM, mF, mG, x, gN, gO int32
	var gP, mH, gQ, mI, gR, mJ, mK, R, gS, mL, dC, mM, bh, gT, gU, mN int32
	var mO, mP, gV, bi, gW, mQ, dD, mR, bj, gX, gY, mS, mT, mU, gZ, cn int32
	var Y, mV, g0, mW, mX, mY, mZ, dE, dF, g1, g2, g3, g4, bk, g5, aL int32
	var g6, k, g7, g8, g9, ha, hb, hc, hd, he, hf, m0, m1, hg, hh, co int32
	var hi, m2, dG, cp, hj, m3, hk, dH, hl, hm, bl, m4, m5, m6, m7, dI int32
	var hn, ho, hp, m8, m9, na, cq, hq, cr, hr, dJ, hs, dK, ht, hu, hv int32
	var bm, bn, bo, hw, hx, y, hy, hz, nb, nc, cs, aM, hA, nd, aN, ne int32
	var bp, hB, nf, ng, hC, hD, hE, hF, hG, hH, hI, t, f, g, nh, ni int32
	var nj, nk, hJ, hK, nl, hL, nm, hM, nn, no, bq, hN, hO, h, np, hP int32
	var nq, hQ, nr, ns, hR, nt, hS, nu, hT, nv, nw, hU, nx, ny, Z, nz int32
	var hV, nA, hW, nB, nC, S, hX, hY, nD, nE, dL, dM, hZ, h0, h1, h2 int32
	var dN, br, h3, h4, ar, h5, h6, nF, h7, nG, h8, nH, nI, h9, ia, ib int32
	var nJ, nK, aa, nL, ic, nM, id, nN, nO, B, ie, ig, nP, ih, nQ, ii int32
	var nR, nS, as, nT, ij, nU, ik, nV, nW, aO, dO, nX, nY, dP, dQ, il int32
	var im, in, io, ip, bs, iq, dR, at, ir, is, it, iu, iv, iw, nZ, ix int32
	var n0, iy, n1, n2, iz, iA, iB, n3, n4, ab, n5, iC, n6, iD, n7, n8 int32
	var C, dS, iE, iF, n9, iG, oa, iH, ob, oc, au, od, iI, oe, iJ, of int32
	var og, aP, iK, oh, oi, dT, dU, iL, iM, iN, iO, bt, iP, dV, iQ, av int32
	var iR, iS, iT, iU, iV, iW, oj, iX, ok, iY, ol, om, iZ, i0, i1, i2 int32
	var i3, i4, i5, i6, ct, dW, dX, dY, i7, i8, on, oo, op, oq, or, cu int32
	var dZ, d0, i9, aQ, aR, aS, aT, aU, ja, jb, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, d1, jr, aV, aW, aX, js, cv int32
	var jt, ju, jv, jw, jx, jy, jz, bu, jA, jB, jC, jD, jE, jF, aY, cw int32
	var cx, cy, d2, d3, d4, d5, d6, jG, d7, jH, os, jI, aw, ac, ot, jJ int32
	var ou, ov, ow, ox, oy, d8, jK, jL, d9, oz, jM, ea, jN, oA, oB, eb int32
	var jO, z, jP, jQ, oC, jR, A, jS, D, jT, jU, jV, jW, bv, jX, jY int32
	var jZ, j0, E, T, F, j1, j2, j3, oD, ec, oE, bw, j4, j5, oF, oG int32
	var oH, j6, U, oI, j7, oJ, j8, oK, oL, V, bx, j9, ka, oM, oN, ed int32
	var ee, kb, kc, kd, ke, by, kf, kg, aZ, bz, kh, ki, kj, kk, bA, kl int32
	var km, ef, ad, ae, af, ag, ah, kn, cz, ko, kp, kq, kr, ks, kt, W int32
	var cA, cB, cC, cD, cE, cF, cG, a0, cH, cI, ku, kv, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, bB, cJ, a1, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, kw, kx, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, ky, kz, bN, bO, bP int32
	var bQ, bR, bS, ax, bT, bU, bV, kA, kB, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, kC, kD, ay, az, aA, aB, aC, aD, aE, aF, kE, kF, kG, kH int32
	var kI, kJ, kK, kL, kM, kN, l, n, o, p, q, r, s, kO, b5, a2 int32
	var a3, ai, a4, a5, a6, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, c5 int32
	var kZ, k0, c6, k1, k2, b6, b7 int32
	var oO int64
	_, _, _, _, _, _ = la, ld, lg, m7, na, or
	k3 = m.G0
	b = k3 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	eq = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k4
	oO = *(*int64)(unsafe.Add(a, uint32(eq)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oO
	er = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ab
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 < 0 {
		goto p
	}
	if c7 == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto bv
	default:
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 87686
	ld = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bx
	}
	eD = aG + 7868
by:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eD
	if l2 < 1 {
		goto bz
	}
	eE = 2
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE
	if l2 < 1 {
		goto bB
	}
	eF = aG + 29282
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eF
	le = m.G16
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, aG+107209, b)
	a = m.M
h:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cd == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eG {
		goto q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = eH
	if eH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
q:
	eI = m.G1
	Fn1541(m, eI+83896, 239, eI+1088)
	a = m.M
	b6 = 0
	b7 = b
i:
	m.G0 = b7 + 128
	return b6
ae:
	li = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li)+87)))
	if lj&16 == 0 {
		goto bD
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eL + 1
bE:
	eM = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	ce = m.Env.PyObject_VectorcallMethod(m, ll, b+112, int32(-2147483646), int32(0))
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto af
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eO
	if eO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	if ce != 0 {
		goto bF
	}
	d7 = 246
bG:
	jH = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	os = m.G56
	jI = 0
	if jH == jI {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(os)))
	if aw == ac {
		goto r
	}
	ot = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(ot)+84))
	if jJ&67108864 == 0 {
		goto bH
	}
	ou = Fn1605(m, aw, ac)
	a = m.M
	eb = ou
ag:
	if eb == 0 {
		goto j
	}
r:
	jO = m.G1
	Fn1541(m, jO+83896, d7, jO+1088)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = jP
	if z != 0 {
		goto bI
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	oC = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jR
	E = jR
	T = oC
	F = jP
f:
	if T == 0 {
		goto s
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j1 {
		goto s
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j2
	if j2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	j3 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[47])))
	ec = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[48])))
	oE = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, oD, ec, oE)
	a = m.M
	if bw == 0 {
		goto bJ
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < j4 {
		U = bw
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = j4 + 1
	U = bw
ah:
	oI = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[49])))
	oJ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(oJ)+72))
	if j8 == 0 {
		goto bK
	}
	oK = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, U, j7)
	a = m.M
	V = oK
bL:
	bx = 250
	if V == 0 {
		ad = z
		ae = E
		af = F
		ag = U
		ah = bx
		goto d
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j9 {
		goto ai
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ka
	if ka != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	oM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	oN = m.G32
	if oM == oN {
		goto bM
	}
	by = V
	kf = -2147483647
	kg = aj
	aZ = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	bz = Fn1568(m, by, kg, kf)
	a = m.M
	if aZ == 0 {
		goto t
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kh {
		goto t
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ki
	if ki != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	kj = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kj {
		goto aj
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kk
	if kk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aj:
	bA = 0
	if bz == bA {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	Fn1590(m, bz)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kl {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = km
	if km != 0 {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	ad = z
	ae = E
	af = F
	ag = bA
	ah = bx
d:
	kn = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = aH
	if cz == 0 {
		goto u
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ko {
		goto u
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kp
	if kp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
u:
	if J == 0 {
		goto v
	}
	kq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kq {
		goto v
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kr
	if kr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if K == 0 {
		goto w
	}
	ks = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ks {
		goto w
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kt
	if kt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	W = 0
	if af == W {
		eg = i
		eh = ad
		ei = ae
		ej = W
		ek = b
		el = W
		em = W
		en = ag
		eo = W
		ep = ah
		goto bO
	}
	cA = i
	cB = ad
	cC = ae
	cD = W
	cE = W
	cF = W
	cG = W
	a0 = af
	cH = ag
	cI = ah
x:
	ku = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ku {
		goto ak
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kv
	if kv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ak:
	eg = cA
	eh = cB
	ei = cC
	ej = cE
	ek = b
	el = cD
	em = cG
	en = cH
	eo = cF
	ep = cI
bO:
	bB = 0
	if eh == bB {
		bC = eg
		bD = ei
		bE = ej
		bF = ek
		bG = el
		bH = bB
		bI = em
		bJ = bB
		bK = en
		bL = eo
		bM = ep
		goto y
	}
	cJ = eg
	a1 = eh
	cK = ei
	cL = ej
	cM = ek
	cN = el
	cO = bB
	cP = em
	cQ = bB
	cR = en
	cS = eo
	cT = ep
z:
	kw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kw {
		goto al
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kx
	if kx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
al:
	bC = cJ
	bD = cK
	bE = cL
	bF = cM
	bG = cN
	bH = cO
	bI = cP
	bJ = cQ
	bK = cR
	bL = cS
	bM = cT
y:
	if bD == 0 {
		bN = bC
		bO = bE
		bP = bF
		bQ = bG
		bR = bH
		bS = bI
		ax = bJ
		bT = bK
		bU = bL
		bV = bM
		goto A
	}
	cU = bC
	cV = bD
	cW = bE
	cX = bF
	cY = bG
	cZ = bH
	c0 = bI
	c1 = bJ
	c2 = bK
	c3 = bL
	c4 = bM
bP:
	ky = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ky {
		bN = cU
		bO = cW
		bP = cX
		bQ = cY
		bR = cZ
		bS = c0
		ax = c1
		bT = c2
		bU = c3
		bV = c4
		goto A
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kz
	if kz != 0 {
		bN = cU
		bO = cW
		bP = cX
		bQ = cY
		bR = cZ
		bS = c0
		ax = c1
		bT = c2
		bU = c3
		bV = c4
		goto A
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	bN = cU
	bO = cW
	bP = cX
	bQ = cY
	bR = cZ
	bS = c0
	ax = c1
	bT = c2
	bU = c3
	bV = c4
A:
	if ax == 0 {
		goto B
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kA {
		goto B
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kB
	if kB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if bT == 0 {
		ay = bN
		az = bO
		aA = bP
		aB = bQ
		aC = bR
		aD = bS
		aE = bU
		aF = bV
		goto C
	}
	bW = bN
	bX = bO
	bY = bP
	bZ = bQ
	b0 = bR
	b1 = bS
	b2 = bT
	b3 = bU
	b4 = bV
am:
	kC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kC {
		ay = bW
		az = bX
		aA = bY
		aB = bZ
		aC = b0
		aD = b1
		aE = b3
		aF = b4
		goto C
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kD
	if kD != 0 {
		ay = bW
		az = bX
		aA = bY
		aB = bZ
		aC = b0
		aD = b1
		aE = b3
		aF = b4
		goto C
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	ay = bW
	az = bX
	aA = bY
	aB = bZ
	aC = b0
	aD = b1
	aE = b3
	aF = b4
C:
	if aC == 0 {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kE {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kF
	if kF != 0 {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kG = ay
	kH = az
	kI = aA
	kJ = aB
	kK = aC
	kL = aD
	kM = aE
	kN = aF
bQ:
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
	l = kG
	n = kH
	o = kI
	p = kJ
	q = kL
	r = kM
	s = kN
a:
	kO = m.G1
	Fn1541(m, kO+83896, s, kO+1088)
	a = m.M
	b5 = l
	a2 = 0
	a3 = n
	ai = o
	a4 = p
	a5 = q
	a6 = r
an:
	if a4 == 0 {
		goto D
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kP {
		goto D
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kQ
	if kQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	if a3 == 0 {
		goto E
	}
	kR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kR {
		goto E
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kS
	if kS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
E:
	if a6 == 0 {
		goto F
	}
	kT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kT {
		goto F
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kU
	if kU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	if a5 == 0 {
		goto G
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kV {
		goto G
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kW
	if kW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
G:
	kX = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < kX {
		goto ao
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kY
	if kY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ao:
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	if c5 == 0 {
		goto H
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kZ {
		goto H
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = k0
	if k0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
H:
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+108))
	if c6 == 0 {
		b6 = a2
		b7 = ai
		goto i
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < k1 {
		b6 = a2
		b7 = ai
		goto i
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = k2
	if k2 != 0 {
		b6 = a2
		b7 = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	b6 = a2
	b7 = ai
	goto i
bR:
	eJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eJ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eJ + 1
bS:
	df = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < eK {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = eK + 1
bT:
	lh = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	aH = al
	J = df
	K = lh
	goto ae
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eB + 1
bU:
	aj = b + 116
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	dd = lb
bV:
	al = *(*int32)(unsafe.Add(a, uint32(dd)))
	if al == 0 {
		goto bW
	}
	lc = m.G5
	if al != lc {
		goto bR
	}
bW:
	eC = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if eC != 0 {
		dd = eC
		goto bV
	}
	de = 0
	aH = de
	J = de
	K = de
	goto ae
ab:
	switch l2 + -1 {
	case 0:
		db = 0
		goto ap
	case 1:
		goto bX
	default:
		goto bw
	}
p:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ca == 0 {
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ew {
		goto h
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ex
	if ex != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto h
ac:
	k5 = m.G1
	k6 = Fn1588(m, l3, l1+l2<<2, b+112, b+104, l2, c7, k5+87686)
	a = m.M
	if k6 < 0 {
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eu != 0 {
		da = eu
		goto bY
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ev {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ev + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b8
	da = b8
bY:
	if l2 != 0 {
		i = da
		goto k
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k7 != 0 {
		i = da
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9 + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9 + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b9 + 107829
	k8 = m.G16
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_Format(m, k9, b9+107209, b+80)
	a = m.M
	goto p
ad:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	et = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < et {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = et + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	goto ac
bv:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	es = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < es {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = es + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	goto ad
ap:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	ez = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ez {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ez + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dc
	if db != 0 {
		i = db
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(er)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eA {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eA + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	i = cc
	goto k
bX:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ey {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ey + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	db = cb
	goto ap
bx:
	eD = aG + 8549
	goto by
bz:
	eE = 1
	goto bA
bB:
	eF = aG + 107829
	goto bC
g:
	if J == 0 {
		goto I
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto I
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	if aH == 0 {
		goto J
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e1 {
		goto J
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e2
	if e2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if K == 0 {
		goto K
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e3 {
		goto K
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e4
	if e4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	e5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e5 + 1
b5:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	j = m.Env.PyObject_VectorcallMethod(m, lx, b+112, int32(-2147483647), cf)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e6 {
		goto aq
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e7
	if e7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	if j != 0 {
		goto b6
	}
	cw = u
	cx = cf
	cy = 251
L:
	d2 = cw
	d3 = 0
	d4 = b
	d5 = cx
	d6 = cy
ar:
	jG = 0
	l = d2
	n = d3
	o = d4
	p = d5
	q = jG
	r = jG
	s = d6
	goto a
as:
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
	u = eX
	goto g
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eR = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lm
	eS = b + 116
	ln = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[51])))
	lo = m.G33
	dg = *(*int32)(unsafe.Add(a, uint32(lo)+4))
	if ln != dg {
		goto b7
	}
	eT = 24
b8:
	lr = m.G33
	eU = *(*int32)(unsafe.Add(a, uint32(lr+eT)))
	if eU == 0 {
		goto at
	}
	ls = m.G33
	lt = m.T0[eU].(func(*base.Module, int32, int32, int32, int32) int32)(m, ls, eS, -2147483646, 0)
	a = m.M
	a7 = lt
b9:
	if a7 != 0 {
		goto ca
	}
	d7 = 248
	goto bG
bF:
	eP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eP {
		u = i
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = eQ
	if eQ == 0 {
		eX = i
		eY = ce
		goto as
	}
	u = i
	goto g
at:
	lu = m.G33
	lv = m.Env.PyObject_VectorcallDict(m, lu, eS, int32(-2147483646), int32(0))
	a = m.M
	a7 = lv
	goto b9
b7:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+85)))
	if lp&8 == 0 {
		goto at
	}
	lq = *(*int32)(unsafe.Add(a, uint32(dg)+28))
	eT = lq
	goto b8
ca:
	eV = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(eV <= 1073741823) {
		u = a7
		goto g
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eW
	if eW != 0 {
		u = a7
		goto g
	}
	eX = a7
	eY = i
	goto as
b6:
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		goto au
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	fa = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[47])))
	dh = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[52])))
	lz = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, ly, dh, lz)
	a = m.M
	if a8 == 0 {
		goto cb
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fb {
		am = a8
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fb + 1
	am = a8
av:
	fe = 0
	ff = m.Env.PySequence_Contains(m, am, j)
	a = m.M
	if fe <= ff {
		goto cc
	}
	jA = am
	jB = 255
cd:
	jC = j
	jD = jA
	jE = fe
	jF = jB
ce:
	aY = 0
	cU = jC
	cV = jD
	cW = aY
	cX = b
	cY = jE
	cZ = aY
	c0 = aY
	c1 = aY
	c2 = aY
	c3 = aY
	c4 = jF
	goto bP
aw:
	cw = j
	cx = cf
	cy = 255
	goto L
cb:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cf
	}
	lA = m.G20
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_GivenExceptionMatches(m, fc, lB)
	a = m.M
	if lC == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	fd = Fn1543(m, dh)
	a = m.M
	if fd == 0 {
		goto aw
	}
	am = fd
	goto av
cc:
	fg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fg {
		goto ax
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fh
	if fh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	if ff != 1 {
		goto cg
	}
	fi = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[47])))
	di = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[52])))
	lE = *(*int32)(unsafe.Add(a, uint32(di)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lD, di, lE)
	a = m.M
	if a9 == 0 {
		goto ch
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fj {
		G = a9
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fj + 1
	G = a9
ay:
	fm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+52))
	fo = *(*int32)(unsafe.Add(a, uint32(fm)+56))
	if fo == 0 {
		goto az
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if fp == 0 {
		goto az
	}
	lI = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, G, j)
	a = m.M
	aI = lI
aA:
	if aI != 0 {
		goto ci
	}
	jA = G
	jB = 256
	goto cd
aB:
	cw = j
	cx = 0
	cy = 256
	goto L
e:
	js = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ap
	if cv == 0 {
		goto M
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jt {
		goto M
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ju
	if ju != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
M:
	if w == 0 {
		goto N
	}
	jv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jv {
		goto N
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jw
	if jw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	jx = 0
	if v == jx {
		goto O
	}
	jy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jy {
		goto O
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jz
	if jz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	bu = 0
	bC = j
	bD = aV
	bE = bu
	bF = b
	bG = aW
	bH = jx
	bI = bu
	bJ = bu
	bK = bu
	bL = bu
	bM = aX
	goto y
aC:
	aV = 0
	aW = I
	aX = jr
	goto e
aD:
	jr = 263
	goto aC
b:
	mu = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[53])))
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mv)+76))
	if gF == 0 {
		goto cj
	}
	mw = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, d, gE, c)
	a = m.M
	gG = mw
ck:
	dA = 0
	if dA <= gG {
		goto cl
	}
	d2 = c
	d3 = dA
	d4 = b
	d5 = e
	d6 = 264
	goto ar
P:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	c = dx
	e = dy
	goto b
cg:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(an)+92))
	dk = lM
cm:
	ao = *(*int32)(unsafe.Add(a, uint32(dk)))
	if ao == 0 {
		goto cn
	}
	lN = m.G5
	if ao != lN {
		goto co
	}
cn:
	fu = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if fu != 0 {
		dk = fu
		goto cm
	}
	dl = 0
	ap = dl
	v = dl
	w = dl
cp:
	fx = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[47])))
	dn = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[54])))
	lQ = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, lP, dn, lQ)
	a = m.M
	if ba == 0 {
		goto cq
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		H = ba
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fy + 1
	H = ba
aE:
	lU = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[55])))
	lV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if fC == 0 {
		goto cr
	}
	lW = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, H, fB)
	a = m.M
	L = lW
cs:
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if L == 0 {
		goto ct
	}
	if 1073741823 < cg {
		goto aF
	}
	fD = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fD
	if fD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	lY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lZ = m.G32
	if lY == lZ {
		goto cu
	}
	bb = L
	fI = -2147483647
	aJ = 0
	fJ = aj
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	N = Fn1568(m, bb, fJ, fI)
	a = m.M
	if aJ == 0 {
		goto Q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fK {
		goto Q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fL
	if fL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	fM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fM {
		goto aG
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fN
	if fN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aG:
	if N == 0 {
		goto c
	}
	l4 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[56])))
	l5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fP == 0 {
		goto cw
	}
	l6 = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, N, fO)
	a = m.M
	I = l6
cx:
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if I == 0 {
		goto cy
	}
	if 1073741823 < ch {
		goto aH
	}
	fQ = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fQ
	if fQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	fR = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[47])))
	dq = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[52])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, l8, dq, l9)
	a = m.M
	if bc == 0 {
		goto cz
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fS {
		O = bc
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fS + 1
	O = bc
aI:
	md = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[57])))
	me = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if fW == 0 {
		goto cA
	}
	mf = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, O, fV)
	a = m.M
	P = mf
cB:
	fX = 263
	if P == 0 {
		aV = O
		aW = I
		aX = fX
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fY {
		goto aJ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fZ
	if fZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aJ:
	mh = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mi = m.G32
	if mh == mi {
		goto cC
	}
	f4 = -2147483646
	aK = 0
	bd = P
	f5 = aj
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	be = Fn1568(m, bd, f5, f4)
	a = m.M
	if aK == 0 {
		goto R
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f6 {
		goto R
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f7
	if f7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f8 {
		goto aK
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f9
	if f9 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aK:
	if be == 0 {
		jr = fX
		goto aC
	}
	ga = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ga {
		goto aL
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gb
	if gb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	if w == 0 {
		goto S
	}
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		goto S
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gd
	if gd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if ap == 0 {
		goto T
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	if v == 0 {
		c = be
		e = I
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gg {
		c = be
		e = I
		goto b
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gh
	if gh == 0 {
		dx = be
		dy = I
		dz = v
		goto P
	}
	c = be
	e = I
	goto b
ch:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cE
	}
	lF = m.G20
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = m.Env.PyErr_GivenExceptionMatches(m, fk, lG)
	a = m.M
	if lH == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fl = Fn1543(m, di)
	a = m.M
	if fl == 0 {
		goto aB
	}
	G = fl
	goto ay
az:
	if fn == 0 {
		goto cF
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if lJ != 0 {
		lK = Fn1603(m, G, j)
		a = m.M
		aI = lK
		goto aA
	}
cF:
	lL = Fn1604(m, G, j)
	a = m.M
	aI = lL
	goto aA
ci:
	fq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fq {
		goto aM
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fr
	if fr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	fs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fs {
		c = aI
		e = 0
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ft
	dj = 0
	if ft == dj {
		dx = aI
		dy = dj
		dz = j
		goto P
	}
	c = aI
	e = dj
	goto b
co:
	fv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fv {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fv + 1
cG:
	dm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < fw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = fw + 1
cH:
	lO = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	ap = ao
	v = lO
	w = dm
	goto cp
c:
	bf = *(*int32)(unsafe.Add(a, uint32(an)+88))
	mj = m.G52
	ci = 259
	cj = 0
	if bf != 0 {
		goto cI
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
cq:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto cJ
	}
	lR = m.G20
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, fz, lS)
	a = m.M
	if lT == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fA = Fn1543(m, dn)
	a = m.M
	if fA == 0 {
		goto c
	}
	H = fA
	goto aE
cr:
	lX = m.Env.PyObject_GetAttr(m, H, fB)
	a = m.M
	L = lX
	goto cs
aN:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	goto c
cy:
	if 1073741823 < ch {
		goto c
	}
	gj = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gj
	if gj != 0 {
		goto c
	}
	gk = N
	goto aN
ct:
	if 1073741823 < cg {
		goto c
	}
	gi = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gi
	if gi == 0 {
		gk = H
		goto aN
	}
	goto c
cu:
	do = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fE {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = fE + 1
cK:
	fF = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fF {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fF + 1
cL:
	fG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fG {
		goto aO
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fH
	if fH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	bb = do
	fI = 2
	aJ = dp
	fJ = b + 112
	goto cv
cw:
	l7 = m.Env.PyObject_GetAttr(m, N, fO)
	a = m.M
	I = l7
	goto cx
cz:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto cM
	}
	ma = m.G20
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, fT, mb)
	a = m.M
	if mc == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fU = Fn1543(m, dq)
	a = m.M
	if fU == 0 {
		goto aD
	}
	O = fU
	goto aI
cA:
	mg = m.Env.PyObject_GetAttr(m, O, fV)
	a = m.M
	P = mg
	goto cB
cC:
	dr = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(P)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < f0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = f0 + 1
cN:
	f1 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < f1 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = f1 + 1
cO:
	f2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f2 {
		goto aP
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f3
	if f3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aP:
	f4 = 3
	aK = ds
	bd = dr
	f5 = b + 112
	goto cD
cI:
	aq = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	X = *(*int32)(unsafe.Add(a, uint32(mj)))
	if aq != X {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = 0
	cl = bf
cQ:
	gt = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gt {
		goto U
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gu
	if gu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
U:
	gv = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = ap
	if cm == 0 {
		goto V
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gw {
		goto V
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gx
	if gx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
V:
	if w == 0 {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gy {
		goto W
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gz
	if gz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	gA = 0
	if v != 0 {
		goto cR
	}
	c = j
	e = gA
	goto b
cP:
	mk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(mk)+84))
	if gl&67108864 == 0 {
		goto cS
	}
	ml = Fn1605(m, aq, X)
	a = m.M
	dw = ml
aQ:
	gr = 0
	if dw == gr {
		aV = cj
		aW = gr
		aX = ci
		goto e
	}
	mt = *(*int32)(unsafe.Add(a, uint32(an)+88))
	ck = mt
aR:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = gs
	if ck == gs {
		goto U
	}
	cl = ck
	goto cQ
cS:
	mm = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+84))
	if -1 < mn {
		goto l
	}
	if -1 < gl {
		goto l
	}
	mo = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if mo&1073741824 == 0 {
		goto l
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if mp&64 == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if dt == 0 {
		goto cT
	}
	gm = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if 1 <= gm {
		goto cU
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
l:
	ms = m.Env.PyErr_GivenExceptionMatches(m, aq, X)
	a = m.M
	dw = ms
	goto aQ
cT:
	dv = aq
cV:
	if dv == 0 {
		goto cW
	}
	gq = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if gq != X {
		dv = gq
		goto cV
	}
	ck = bf
	goto aR
cU:
	du = dt + 16
	gn = gm
cX:
	mq = *(*int32)(unsafe.Add(a, uint32(du)))
	if mq == X {
		ck = bf
		goto aR
	}
	gp = gn + -1
	if gp != 0 {
		du = du + 4
		gn = gp
		goto cX
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
cW:
	mr = m.G23
	dw = base.B2i32(X == mr)
	goto aQ
cR:
	gB = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(gB <= 1073741823) {
		c = j
		e = gA
		goto b
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gC
	gD = 0
	if gC != 0 {
		c = j
		e = gD
		goto b
	}
	dx = j
	dy = gD
	dz = v
	goto P
cj:
	mx = m.Env.PyObject_SetAttr(m, d, gE, c)
	a = m.M
	gG = mx
	goto ck
cl:
	gH = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[47])))
	dB = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[58])))
	mz = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, my, dB, mz)
	a = m.M
	if bg == 0 {
		goto cY
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gI {
		Q = bg
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gI + 1
	Q = bg
aS:
	mD = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[57])))
	mE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gM == 0 {
		goto cZ
	}
	mF = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, Q, gL)
	a = m.M
	x = mF
c0:
	if x != 0 {
		goto c1
	}
	gN = 0
	jc = Q
	jd = gN
	je = gN
	jf = 268
c2:
	jg = jc
	jh = jd
	ji = je
	jj = 0
	jk = jf
c3:
	jl = jg
	jm = jh
	jn = ji
	jo = 0
	jp = jj
	jq = jk
c4:
	d1 = 0
	cJ = c
	a1 = jl
	cK = jm
	cL = d1
	cM = b
	cN = e
	cO = jn
	cP = d1
	cQ = jo
	cR = jp
	cS = d1
	cT = jq
	goto z
aT:
	d2 = c
	d3 = dA
	d4 = b
	d5 = e
	d6 = 268
	goto ar
cY:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto c5
	}
	mA = m.G20
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, gJ, mB)
	a = m.M
	if mC == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	gK = Fn1543(m, dB)
	a = m.M
	if gK == 0 {
		goto aT
	}
	Q = gK
	goto aS
cZ:
	mG = m.Env.PyObject_GetAttr(m, Q, gL)
	a = m.M
	x = mG
	goto c0
c1:
	gO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gO {
		goto aU
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gP
	if gP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	mH = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[53])))
	mI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if gR == 0 {
		goto c6
	}
	mJ = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, d, gQ)
	a = m.M
	R = mJ
c7:
	if R != 0 {
		goto c8
	}
	jC = c
	jD = x
	jE = e
	jF = 268
	goto ce
c6:
	mK = m.Env.PyObject_GetAttr(m, d, gQ)
	a = m.M
	R = mK
	goto c7
c8:
	gS = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[47])))
	dC = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[59])))
	mM = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mL, dC, mM)
	a = m.M
	if bh == 0 {
		goto c9
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gT {
		bi = bh
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gT + 1
	bi = bh
aV:
	gW = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[47])))
	dD = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[60])))
	mR = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, mQ, dD, mR)
	a = m.M
	if bj == 0 {
		goto da
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gX {
		cn = bj
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gX + 1
	cn = bj
aW:
	Y = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Y != 0 {
		goto db
	}
	jl = R
	jm = x
	jn = bi
	jo = cn
	jp = 0
	jq = 269
	goto c4
aX:
	jc = R
	jd = x
	je = 0
	jf = 269
	goto c2
c9:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto dc
	}
	mN = m.G20
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, gU, mO)
	a = m.M
	if mP == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	gV = Fn1543(m, dC)
	a = m.M
	if gV == 0 {
		goto aX
	}
	bi = gV
	goto aV
aY:
	jg = R
	jh = x
	ji = bi
	jj = 0
	jk = 269
	goto c3
da:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto dd
	}
	mS = m.G20
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_GivenExceptionMatches(m, gY, mT)
	a = m.M
	if mU == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	gZ = Fn1543(m, dD)
	a = m.M
	if gZ == 0 {
		goto aY
	}
	cn = gZ
	goto aW
db:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bi
	mV = m.G5
	g0 = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < g0 {
		goto de
	}
	mW = m.G5
	*(*int32)(unsafe.Add(a, uint32(mW))) = g0 + 1
de:
	mX = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mZ = m.G32
	if mY == mZ {
		goto df
	}
	bk = x
	g5 = -2147483646
	aL = 0
	g6 = aj
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	k = Fn1568(m, bk, g6, g5)
	a = m.M
	if aL == 0 {
		goto X
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < g7 {
		goto X
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = g8
	if g8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	g9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g9 {
		goto aZ
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ha
	if ha != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	hb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hb {
		goto a0
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hc
	if hc != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a0:
	hd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hd {
		goto a1
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = he
	if he != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a1:
	if k != 0 {
		goto dh
	}
	cw = c
	cx = e
	cy = 268
	goto L
df:
	dE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < g1 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = g1 + 1
di:
	g2 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < g2 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = g2 + 1
dj:
	g3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g3 {
		goto a2
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g4
	if g4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a2:
	bk = dE
	g5 = 3
	aL = dF
	g6 = b + 112
	goto dg
dh:
	hf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m0 = m.G13
	if hf == m0 {
		goto dk
	}
	m1 = m.G11
	if hf != m1 {
		goto dl
	}
	hg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hg != 3 {
		bl = hg
		goto a3
	}
	hh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	co = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hi {
		dG = hh
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = hi + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dG = m2
dm:
	cp = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hj {
		hk = dG
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = hj + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hk = m3
dn:
	dH = *(*int32)(unsafe.Add(a, uint32(hk)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(dH)))
	if hl <= 1073741823 {
		dK = dH
		ht = hl
		hu = co
		hv = cp
		goto a4
	}
	bm = dH
	bn = co
	bo = cp
a5:
	hw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hw {
		t = bm
		f = bn
		g = bo
		goto m
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hx
	if hx == 0 {
		hF = bm
		hG = bn
		hH = k
		hI = bo
		goto a6
	}
	t = bm
	f = bn
	g = bo
m:
	nh = m.G26
	if t == nh {
		goto a7
	}
	ni = m.G14
	if t == ni {
		goto a7
	}
	nj = m.G5
	if t != nj {
		goto do
	}
a7:
	nk = m.G26
	hK = base.B2i32(t == nk)
dp:
	if hK == 0 {
		goto dq
	}
	h = t
Y:
	np = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[61])))
	nq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(nq)+76))
	if hQ == 0 {
		goto dr
	}
	nr = m.T0[hQ].(func(*base.Module, int32, int32, int32) int32)(m, d, hP, f)
	a = m.M
	hR = nr
ds:
	if 0 <= hR {
		goto dt
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 273
	goto a
n:
	ja = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ja {
		l = c
		n = aQ
		o = b
		p = e
		q = aS
		r = aT
		s = aU
		goto a
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jb
	if jb != 0 {
		l = c
		n = aQ
		o = b
		p = e
		q = aS
		r = aT
		s = aU
		goto a
	}
	kG = c
	kH = aQ
	kI = b
	kJ = e
	kK = aR
	kL = aS
	kM = aT
	kN = aU
	goto bQ
Z:
	i9 = 0
	aQ = i9
	aR = k
	aS = dZ
	aT = i9
	aU = d0
	goto n
aa:
	i7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i7 {
		goto a8
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i8
	if i8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	on = Fn1607(m)
	a = m.M
	if on != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	oo = m.G1
	op = m.G34
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_Format(m, oq, oo+56032, b+64)
	a = m.M
du:
	cu = 0
	bC = c
	bD = aM
	bE = cu
	bF = b
	bG = e
	bH = 0
	bI = cu
	bJ = cu
	bK = dY
	bL = cu
	bM = 268
	goto y
a6:
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	t = hF
	f = hG
	g = hI
	goto m
dv:
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hy {
		goto a9
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hz
	if hz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a9:
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(nc)+112))
	aM = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aM != 0 {
		goto dw
	}
	hA = 0
	dW = nb + 29282
	dX = hA
	dY = hA
	goto aa
ba:
	dZ = 0
	d0 = 268
	goto Z
dl:
	y = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if y != 0 {
		goto dv
	}
	goto ba
a4:
	*(*int32)(unsafe.Add(a, uint32(dK))) = ht + 1
	bm = dK
	bn = hu
	bo = hv
	goto a5
dx:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hq {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = hq + 1
dy:
	cr = *(*int32)(unsafe.Add(a, uint32(k)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hr {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hr + 1
dz:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	hs = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741824 <= hs {
		bm = dJ
		bn = cq
		bo = cr
		goto a5
	}
	dK = dJ
	ht = hs
	hu = cq
	hv = cr
	goto a4
a3:
	if bl < 4 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	m4 = m.G1
	m5 = m.G34
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_Format(m, m6, m4+107293, b+32)
	a = m.M
	goto ba
dk:
	hm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hm == 3 {
		goto dx
	}
	bl = hm
	goto a3
dA:
	dI = 0
	hn = 268
	if bl < dI {
		dZ = dI
		d0 = hn
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	ho = m.G1
	if bl == 1 {
		goto dB
	}
	hp = 29282
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ho + hp
	m8 = m.G34
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, ho+56032, b+48)
	a = m.M
	dZ = dI
	d0 = hn
	goto Z
dB:
	hp = 107829
	goto dC
dw:
	nd = m.G1
	aN = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aN == 0 {
		dW = nd + 107829
		dX = 1
		dY = 0
		goto aa
	}
	ne = m.G1
	bp = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bp == 0 {
		dW = ne + 29282
		dX = 2
		dY = aN
		goto aa
	}
	hB = 0
	nf = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ng = Fn1606(m, nf)
	a = m.M
	if !(hB <= ng) {
		hC = 0
		cA = c
		cB = bp
		cC = aM
		cD = e
		cE = hB
		cF = hC
		cG = hC
		a0 = y
		cH = aN
		cI = 268
		goto x
	}
	hD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hD {
		t = bp
		f = aM
		g = aN
		goto m
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hE
	if hE != 0 {
		t = bp
		f = aM
		g = aN
		goto m
	}
	hF = bp
	hG = aM
	hH = y
	hI = aN
	goto a6
do:
	hJ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= hJ {
		hK = hJ
		goto dp
	}
	l = c
	n = f
	o = b
	p = e
	q = t
	r = g
	s = 270
	goto a
dq:
	nl = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[53])))
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hM == 0 {
		goto dD
	}
	nn = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, d, hL)
	a = m.M
	bq = nn
dE:
	if bq != 0 {
		goto dF
	}
	l = c
	n = f
	o = b
	p = e
	q = t
	r = g
	s = 271
	goto a
dD:
	no = m.Env.PyObject_GetAttr(m, d, hL)
	a = m.M
	bq = no
	goto dE
dF:
	hN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hN {
		h = bq
		goto Y
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hO
	if hO != 0 {
		h = bq
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = bq
	goto Y
dr:
	ns = m.Env.PyObject_SetAttr(m, d, hP, f)
	a = m.M
	hR = ns
	goto ds
dt:
	nt = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[62])))
	nu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(nu)+76))
	if hT == 0 {
		goto dG
	}
	nv = m.T0[hT].(func(*base.Module, int32, int32, int32) int32)(m, d, hS, g)
	a = m.M
	hU = nv
dH:
	if 0 <= hU {
		goto dI
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 274
	goto a
dG:
	nw = m.Env.PyObject_SetAttr(m, d, hS, g)
	a = m.M
	hU = nw
	goto dH
dI:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[52])))
	Z = Fn1536(m, ny)
	a = m.M
	if Z == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 275
		goto a
	}
	nz = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[57])))
	nA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if hW == 0 {
		goto dJ
	}
	nB = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, Z, hV)
	a = m.M
	S = nB
dK:
	if S != 0 {
		goto dL
	}
	bW = c
	bX = f
	bY = b
	bZ = e
	b0 = 0
	b1 = h
	b2 = Z
	b3 = g
	b4 = 275
	goto am
dJ:
	nC = m.Env.PyObject_GetAttr(m, Z, hV)
	a = m.M
	S = nC
	goto dK
dL:
	hX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hX {
		goto bb
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hY
	if hY != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bb:
	nD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	nE = m.G32
	if nD == nE {
		goto dM
	}
	dN = 0
	br = S
	h3 = -2147483646
	h4 = aj
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dN
	ar = Fn1568(m, br, h4, h3)
	a = m.M
	Fn1526(m, dN)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h5 {
		goto bc
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h6
	if h6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bc:
	if ar != 0 {
		goto dO
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 275
	goto a
dM:
	dL = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hZ {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hZ + 1
dP:
	h0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < h0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = h0 + 1
dQ:
	h1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h1 {
		goto bd
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h2
	if h2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	dN = dM
	br = dL
	h3 = 3
	h4 = b + 112
	goto dN
dO:
	nF = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[63])))
	nG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(nG)+76))
	if h8 == 0 {
		goto dR
	}
	nH = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, d, h7, ar)
	a = m.M
	h9 = nH
dS:
	if 0 <= h9 {
		goto dT
	}
	aQ = f
	aR = ar
	aS = h
	aT = g
	aU = 275
	goto n
dR:
	nI = m.Env.PyObject_SetAttr(m, d, h7, ar)
	a = m.M
	h9 = nI
	goto dS
dT:
	ia = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ia {
		goto be
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ib
	if ib != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
be:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[64])))
	aa = Fn1536(m, nK)
	a = m.M
	if aa == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 278
		goto a
	}
	nL = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[57])))
	nM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	id = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if id == 0 {
		goto dU
	}
	nN = m.T0[id].(func(*base.Module, int32, int32) int32)(m, aa, ic)
	a = m.M
	B = nN
dV:
	if B != 0 {
		goto dW
	}
	i5 = aa
	i6 = 278
dX:
	ct = 0
	cJ = c
	a1 = i5
	cK = ct
	cL = f
	cM = b
	cN = e
	cO = ct
	cP = h
	cQ = ct
	cR = ct
	cS = g
	cT = i6
	goto z
dU:
	nO = m.Env.PyObject_GetAttr(m, aa, ic)
	a = m.M
	B = nO
	goto dV
dW:
	ie = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ie {
		goto bf
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ig
	if ig != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bf:
	nP = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[53])))
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if ii == 0 {
		goto dY
	}
	nR = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, d, ih)
	a = m.M
	as = nR
dZ:
	if as != 0 {
		goto d0
	}
	bW = c
	bX = f
	bY = b
	bZ = e
	b0 = 0
	b1 = h
	b2 = B
	b3 = g
	b4 = 278
	goto am
dY:
	nS = m.Env.PyObject_GetAttr(m, d, ih)
	a = m.M
	as = nS
	goto dZ
d0:
	nT = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[53])))
	nU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if ik == 0 {
		goto d1
	}
	nV = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, d, ij)
	a = m.M
	aO = nV
d2:
	if aO != 0 {
		goto d3
	}
	dO = 0
	cJ = c
	a1 = as
	cK = dO
	cL = f
	cM = b
	cN = e
	cO = dO
	cP = h
	cQ = dO
	cR = B
	cS = g
	cT = 279
	goto z
d1:
	nW = m.Env.PyObject_GetAttr(m, d, ij)
	a = m.M
	aO = nW
	goto d2
d3:
	nX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nY = m.G32
	if nX == nY {
		goto d4
	}
	ip = -2147483646
	bs = B
	iq = aj
	dR = 0
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	at = Fn1568(m, bs, iq, ip)
	a = m.M
	Fn1526(m, dR)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ir {
		goto bg
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = is
	if is != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bg:
	it = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < it {
		goto bh
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iu
	if iu != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bh:
	iv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iv {
		goto bi
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iw
	if iw != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bi:
	if at != 0 {
		goto d6
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 278
	goto a
d4:
	dP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	il = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < il {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = il + 1
d7:
	im = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < im {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = im + 1
d8:
	in = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < in {
		goto bj
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = io
	if io != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bj:
	ip = 3
	bs = dP
	iq = b + 112
	dR = dQ
	goto d5
d6:
	nZ = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[65])))
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(n0)+76))
	if iy == 0 {
		goto d9
	}
	n1 = m.T0[iy].(func(*base.Module, int32, int32, int32) int32)(m, d, ix, at)
	a = m.M
	iz = n1
ea:
	if 0 <= iz {
		goto eb
	}
	aQ = f
	aR = at
	aS = h
	aT = g
	aU = 278
	goto n
d9:
	n2 = m.Env.PyObject_SetAttr(m, d, ix, at)
	a = m.M
	iz = n2
	goto ea
eb:
	iA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iA {
		goto bk
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iB
	if iB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bk:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[64])))
	ab = Fn1536(m, n4)
	a = m.M
	if ab == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 280
		goto a
	}
	n5 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[57])))
	n6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if iD == 0 {
		goto ec
	}
	n7 = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, ab, iC)
	a = m.M
	C = n7
ed:
	if C != 0 {
		goto ee
	}
	dS = 0
	cA = c
	cB = dS
	cC = dS
	cD = e
	cE = f
	cF = g
	cG = h
	a0 = ab
	cH = dS
	cI = 280
	goto x
ec:
	n8 = m.Env.PyObject_GetAttr(m, ab, iC)
	a = m.M
	C = n8
	goto ed
ee:
	iE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iE {
		goto bl
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iF
	if iF != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bl:
	n9 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[63])))
	oa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if iH == 0 {
		goto ef
	}
	ob = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, d, iG)
	a = m.M
	au = ob
eg:
	if au != 0 {
		goto eh
	}
	i5 = C
	i6 = 280
	goto dX
ef:
	oc = m.Env.PyObject_GetAttr(m, d, iG)
	a = m.M
	au = oc
	goto eg
eh:
	od = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[63])))
	oe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if iJ == 0 {
		goto ei
	}
	of = m.T0[iJ].(func(*base.Module, int32, int32) int32)(m, d, iI)
	a = m.M
	aP = of
ej:
	if aP != 0 {
		goto ek
	}
	iK = 0
	cA = c
	cB = C
	cC = iK
	cD = e
	cE = f
	cF = g
	cG = h
	a0 = au
	cH = iK
	cI = 281
	goto x
ei:
	og = m.Env.PyObject_GetAttr(m, d, iI)
	a = m.M
	aP = og
	goto ej
ek:
	oh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oi = m.G32
	if oh == oi {
		goto el
	}
	bt = C
	iP = -2147483646
	dV = 0
	iQ = aj
em:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	av = Fn1568(m, bt, iQ, iP)
	a = m.M
	Fn1526(m, dV)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iR {
		goto bm
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iS
	if iS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bm:
	iT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iT {
		goto bn
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iU
	if iU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bn:
	iV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iV {
		goto bo
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iW
	if iW != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bo:
	if av != 0 {
		goto en
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 280
	goto a
el:
	dT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iL {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = iL + 1
eo:
	iM = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iM {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = iM + 1
ep:
	iN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iN {
		goto bp
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iO
	if iO != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bp:
	bt = dT
	iP = 3
	dV = dU
	iQ = b + 112
	goto em
en:
	oj = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[66])))
	ok = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(ok)+76))
	if iY == 0 {
		goto eq
	}
	ol = m.T0[iY].(func(*base.Module, int32, int32, int32) int32)(m, d, iX, av)
	a = m.M
	iZ = ol
er:
	if 0 <= iZ {
		goto es
	}
	aQ = f
	aR = av
	aS = h
	aT = g
	aU = 280
	goto n
eq:
	om = m.Env.PyObject_SetAttr(m, d, iX, av)
	a = m.M
	iZ = om
	goto er
es:
	i0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i0 {
		goto bq
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i1
	if i1 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bq:
	i2 = m.G5
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < i3 {
		b5 = c
		a2 = i2
		a3 = f
		ai = b
		a4 = e
		a5 = h
		a6 = g
		goto an
	}
	i4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i4))) = i3 + 1
	b5 = c
	a2 = i4
	a3 = f
	ai = b
	a4 = e
	a5 = h
	a6 = g
	goto an
j:
	ef = 0
	ad = ef
	ae = ef
	af = jI
	ag = ef
	ah = d7
	goto d
bH:
	ov = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+84))
	if -1 < ow {
		goto o
	}
	if -1 < jJ {
		goto o
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if ox&1073741824 == 0 {
		goto o
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if oy&64 == 0 {
		goto o
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)+172))
	if d8 == 0 {
		goto et
	}
	jK = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if jK < 1 {
		goto j
	}
	jL = jK
	d9 = d8 + 16
eu:
	oz = *(*int32)(unsafe.Add(a, uint32(d9)))
	if oz == ac {
		goto r
	}
	jM = jL + -1
	if jM == 0 {
		goto j
	}
	jL = jM
	d9 = d9 + 4
	goto eu
o:
	oB = m.Env.PyErr_GivenExceptionMatches(m, aw, ac)
	a = m.M
	eb = oB
	goto ag
et:
	ea = aw
ev:
	if ea == 0 {
		goto ew
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ea)+128))
	if jN != ac {
		ea = jN
		goto ev
	}
	goto r
ew:
	oA = m.G23
	eb = base.B2i32(ac == oA)
	goto ag
bI:
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jS {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jS + 1
ex:
	D = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	if D == 0 {
		goto br
	}
	jT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = jT + 1
br:
	jU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jU {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jU + 1
ey:
	jV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jV {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = jV + 1
ez:
	jW = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = z
	jX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jX {
		goto bs
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jY
	if jY != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	if D == 0 {
		E = 0
		T = bv
		F = A
		goto f
	}
eA:
	jZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jZ {
		E = D
		T = bv
		F = A
		goto f
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = j0
	if j0 != 0 {
		E = D
		T = bv
		F = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = D
	T = bv
	F = A
	goto f
bs:
	if D != 0 {
		goto eA
	}
	E = 0
	T = bv
	F = A
	goto f
bt:
	ad = z
	ae = E
	af = F
	ag = 0
	ah = 250
	goto d
bJ:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 == 0 {
		goto eB
	}
	oF = m.G20
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_GivenExceptionMatches(m, j5, oG)
	a = m.M
	if oH == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	j6 = Fn1543(m, ec)
	a = m.M
	if j6 == 0 {
		goto bt
	}
	U = j6
	goto ah
bK:
	oL = m.Env.PyObject_GetAttr(m, U, j7)
	a = m.M
	V = oL
	goto bL
bM:
	ed = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(V)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < kb {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = kb + 1
eC:
	kc = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < kc {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = kc + 1
eD:
	kd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kd {
		goto bu
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ke
	if ke != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bu:
	by = ed
	kf = 2
	kg = b + 112
	aZ = ee
	goto bN
}
func Fn8459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l6, b, fn, l7, cJ, fo, dx, fp, dy, fq, l8, l9, dz, fr, dA, fs int32
	var cK, ma, mb, mc, md, me, ft, dB, dC, fu, mf, fv, fw, dD, aW, aX int32
	var mg, mh, mi, mj, fx, fy, fz, fA, fB, mk, dE, ml, bF, fC, fD, mm int32
	var mn, mo, fE, p, cL, C, dF, mp, mq, mr, fF, ms, dG, mt, bG, fG int32
	var fH, mu, mv, mw, fI, D, mx, fJ, my, fK, mz, mA, E, F, fL, fM int32
	var mB, mC, dH, dI, fN, fO, fP, fQ, aY, fR, ag, fS, mD, mE, ah, fT int32
	var aZ, fU, fV, fW, fX, fY, fZ, f0, f1, f2, t, mF, mG, dJ, dK, f3 int32
	var f4, f5, f6, f7, bH, a0, f8, f9, mH, mI, ga, cM, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, mJ, dL, mK, bI, gm, gn, mL, mM, mN int32
	var dM, L, mO, gp, mP, gq, mQ, mR, G, N, gr, gs, mS, mT, dN, dO int32
	var gt, gu, gv, gw, a1, gx, bJ, gy, mU, mV, gz, g, gA, gB, gC, gD int32
	var gE, mW, dP, mX, bK, gF, gG, mY, mZ, m0, gH, H, m1, gI, m2, gJ int32
	var m3, m4, x, gK, gL, m5, m6, cN, dQ, gM, gN, gO, gP, bL, gQ, a2 int32
	var gR, gS, a3, gT, gU, gV, gW, dR, gX, d, O, gY, gZ, g0, g1, m7 int32
	var dS, m8, bM, g2, g3, m9, na, nb, g4, I, nc, g5, nd, g6, ne, nf int32
	var o, u, g7, g8, g9, ng, nh, a4, dT, ha, hb, hc, ni, nj, nk, nl int32
	var nm, nn, no, np, hd, he, nq, a5, y, hf, dU, nr, dV, cO, bN, ns int32
	var bO, hg, hh, nt, bP, hi, hj, hk, hl, nu, nv, dW, dX, hm, hn, ho int32
	var hp, a6, hq, bQ, hr, hs, c, ht, hu, hv, hw, hx, hy, hz, hA, nw int32
	var nx, dY, q, hB, hC, bR, ny, nz, nA, dZ, nB, nC, P, nD, nE, d0 int32
	var d1, hD, hE, hF, hG, bS, d2, hH, hI, nF, nG, a7, hJ, hK, d3, hL int32
	var hM, hN, nH, nI, nJ, nK, nL, hO, hP, nM, nN, d4, e, hQ, hR, nO int32
	var bT, nP, nQ, nR, h, nS, hS, nT, nU, hT, hU, hV, bU, nV, nW, hW int32
	var nX, hX, i, cP, d5, d6, d7, v, n, l, Q, nY, nZ, hY, n0, d8 int32
	var hZ, d9, h0, h1, ea, eb, h2, h3, n1, n2, n3, n4, h4, h5, n5, n6 int32
	var n7, R, n8, h6, n9, h7, oa, ob, w, oc, cQ, h8, h9, ia, od, oe int32
	var a8, ib, ec, ic, id, ie, of, ig, ih, ii, ij, og, f, ed, ik, il int32
	var oh, j, im, oi, oj, in, ok, ol, om, r, on, io, cR, ip, oo, op int32
	var iq, ir, oq, is, or, ee, cS, it, S, os, ot, ou, ov, iu, iv, iw int32
	var ow, ef, ox, bV, ix, iy, oy, oz, oA, oB, oC, iz, z, iA, oD, oE int32
	var iB, oF, oG, oH, a9, oI, iC, oJ, oK, eg, eh, iD, iE, iF, iG, bW int32
	var iH, ba, iI, iJ, bb, iK, iL, iM, iN, iO, iP, oL, ei, oM, oN, oO int32
	var oP, iQ, iR, iS, iT, iU, iV, oQ, oR, k, iW, iX, oS, ej, iY, iZ int32
	var i0, i1, oT, oU, oV, oW, i2, oX, i3, i4, i5, i6, oY, ek, oZ, bX int32
	var i7, i8, o0, o1, o2, o3, o4, i9, J, o5, ja, o6, jb, o7, o8, A int32
	var o9, el, jc, jd, je, pa, pb, jf, pc, pd, pe, bc, pf, jg, pg, ph int32
	var em, en, jh, ji, jj, jk, bY, jl, jm, bd, jn, be, jo, jp, jq, jr int32
	var js, jt, pi, ju, pj, pk, pl, pm, jv, jw, jx, pn, ai, jy, po, eo int32
	var K, jz, pp, pq, jA, pr, ps, pt, bf, pu, jB, pv, pw, bg, jC, jD int32
	var px, jE, py, pz, pA, pB, jF, jG, jH, pC, pD, pE, pF, jI, jJ, jK int32
	var pG, pH, pI, pJ, jL, jM, jN, jO, cT, jP, pK, pL, pM, ep, eq, jQ int32
	var jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, er, es, et int32
	var eu, ev, ew, ex, j4, j5, j6, j7, j8, j9, ka, kb, bZ, b0, b1, b2 int32
	var b3, pN, kc, pO, kd, pP, pQ, T, ke, pR, pS, kf, kg, ey, kh, ki int32
	var kj, pT, pU, bh, pV, kk, pW, b4, ez, kl, km, b5, pX, kn, ko, kp int32
	var kq, kr, eA, ks, b6, b7, kt, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI int32
	var kJ, kK, kL, kM, kN, kO, kP, kQ, kR, b8, b9, ca, cU, cb, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, kS, kT, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, cc, cd, ce, cf, bi, cg, ch, ci, cj, ck int32
	var cl, cm, cn, kU, kV, co, kW, cV, bj, bk, bl, bm, bn, bo, kX, cW int32
	var kY, cp, cq, cr, cs, ct, cu, U, kZ, k0, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, ld, cX, le, lf, lg, lh, li, lj, lk, ll int32
	var s, cY, cZ, bp, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, lm, ln, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, lo, lp, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var lq, lr, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var ls, lt, lu, lv, lw, lx, V, W, aL, X, Y, Z, aa, ab, ac, ad int32
	var ae, ly, fm, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, lz, lA int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, lB, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, af, B, ds, lR, lS, dt int32
	var lT, lU, cG, du, pY, pZ, p0, dv, lV, lW, dw, lX, lY, lZ, cH, cI int32
	var p1, p2, p3, l4, l5 int64
	var p4 float64
	_, _, _ = mc, nL, p0
	l6 = m.G0
	b = l6 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	fn = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l7
	p1 = *(*int64)(unsafe.Add(a, uint32(fn)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p1
	if l3 == 0 {
		goto ab
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cJ < 0 {
		goto j
	}
	if cJ == 0 {
		goto ab
	}
	fo = l1 + l2<<2
	switch l2 {
	case 0:
		goto by
	case 1:
		goto ac
	case 2:
		goto bz
	default:
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	cK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK + 47220
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cK + 29282
	ma = m.G16
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_Format(m, mb, cK+107209, b+16)
	a = m.M
k:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dw == 0 {
		goto r
	}
	lX = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lX {
		goto r
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lY
	if lY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
r:
	lZ = m.G1
	Fn8166(m, lZ+47204, 396, lZ+1010)
	a = m.M
	cH = 0
	cI = b
l:
	m.G0 = cI + 112
	return cH
j:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dv == 0 {
		goto k
	}
	lV = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lV {
		goto k
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lW
	if lW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	du = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du + 47220
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = du + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = du + 29282
	pY = m.G16
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	p0 = m.Env.PyErr_Format(m, pZ, du+107209, b+48)
	a = m.M
	goto j
bB:
	cG = aW + 2
	goto c
bC:
	cG = aW + 3
	goto c
m:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fA
	fB = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[69])))
	dE = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[70])))
	ml = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, mk, dE, ml)
	a = m.M
	if bF == fA {
		goto bD
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fC {
		p = bF
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fC + 1
	p = bF
ad:
	cL = 398
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto bE
	}
	lf = p
	lg = 0
	lh = cL
bF:
	li = lf
	lj = lg
	lk = lh
	ll = 0
bG:
	s = 0
	cY = s
	cZ = s
	bp = li
	c0 = s
	c1 = s
	c2 = s
	c3 = lj
	c4 = lk
	c5 = ll
	c6 = s
	c7 = s
	c8 = s
	c9 = s
	da = s
	db = s
	dc = s
s:
	lm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lm {
		goto ae
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ln
	if ln != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ae:
	e7 = cY
	e8 = c0
	e9 = c1
	fa = c2
	fb = c3
	fc = c4
	fd = c5
	fe = c6
	ff = c7
	fg = c8
	fh = c9
	fi = da
	fj = db
	fk = dc
	fl = cZ
bH:
	if e7 == 0 {
		aj = e8
		ak = e9
		al = fa
		am = fb
		an = fc
		ao = fd
		ap = fe
		aq = ff
		ar = fg
		as = fh
		at = fi
		au = fj
		av = fk
		aw = fl
		goto d
	}
	bq = e7
	br = e8
	bs = e9
	bt = fa
	bu = fb
	bv = fc
	bw = fd
	bx = fe
	by = ff
	bz = fg
	bA = fh
	bB = fi
	bC = fj
	bD = fk
	bE = fl
t:
	lo = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lo {
		aj = br
		ak = bs
		al = bt
		am = bu
		an = bv
		ao = bw
		ap = bx
		aq = by
		ar = bz
		as = bA
		at = bB
		au = bC
		av = bD
		aw = bE
		goto d
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lp
	if lp != 0 {
		aj = br
		ak = bs
		al = bt
		am = bu
		an = bv
		ao = bw
		ap = bx
		aq = by
		ar = bz
		as = bA
		at = bB
		au = bC
		av = bD
		aw = bE
		goto d
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aj = br
	ak = bs
	al = bt
	am = bu
	an = bv
	ao = bw
	ap = bx
	aq = by
	ar = bz
	as = bA
	at = bB
	au = bC
	av = bD
	aw = bE
d:
	if ak == 0 {
		ax = b
		ay = aj
		az = al
		aA = am
		aB = an
		aC = ao
		aD = ap
		aE = aq
		aF = ar
		aG = as
		aH = at
		aI = au
		aJ = av
		aK = aw
		goto u
	}
	dd = b
	de = aj
	df = ak
	dg = al
	dh = am
	di = an
	dj = ao
	dk = ap
	dl = aq
	dm = ar
	dn = as
	do = at
	dp = au
	dq = av
	dr = aw
bI:
	lq = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < lq {
		ax = dd
		ay = de
		az = dg
		aA = dh
		aB = di
		aC = dj
		aD = dk
		aE = dl
		aF = dm
		aG = dn
		aH = do
		aI = dp
		aJ = dq
		aK = dr
		goto u
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = lr
	if lr != 0 {
		ax = dd
		ay = de
		az = dg
		aA = dh
		aB = di
		aC = dj
		aD = dk
		aE = dl
		aF = dm
		aG = dn
		aH = do
		aI = dp
		aJ = dq
		aK = dr
		goto u
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	ax = dd
	ay = de
	az = dg
	aA = dh
	aB = di
	aC = dj
	aD = dk
	aE = dl
	aF = dm
	aG = dn
	aH = do
	aI = dp
	aJ = dq
	aK = dr
u:
	if az == 0 {
		goto v
	}
	ls = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ls {
		goto v
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lt
	if lt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	if aK == 0 {
		goto w
	}
	lu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lu {
		goto w
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lv
	if lv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
w:
	if ay == 0 {
		V = ax
		W = aA
		aL = aB
		X = aC
		Y = aD
		Z = aE
		aa = aF
		ab = aG
		ac = aH
		ad = aI
		ae = aJ
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lw {
		V = ax
		W = aA
		aL = aB
		X = aC
		Y = aD
		Z = aE
		aa = aF
		ab = aG
		ac = aH
		ad = aI
		ae = aJ
		goto a
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lx
	if lx != 0 {
		V = ax
		W = aA
		aL = aB
		X = aC
		Y = aD
		Z = aE
		aa = aF
		ab = aG
		ac = aH
		ad = aI
		ae = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	V = ax
	W = aA
	aL = aB
	X = aC
	Y = aD
	Z = aE
	aa = aF
	ab = aG
	ac = aH
	ad = aI
	ae = aJ
a:
	ly = m.G1
	Fn8166(m, ly+47204, aL, ly+1010)
	a = m.M
	fm = 0
	if W == fm {
		aM = fm
		aN = V
		aO = X
		aP = Y
		aQ = Z
		aR = aa
		aS = ab
		aT = ac
		aU = ad
		aV = ae
		goto x
	}
	cv = fm
	cw = V
	cx = W
	cy = X
	cz = Y
	cA = Z
	cB = aa
	cC = ab
	cD = ac
	cE = ad
	cF = ae
af:
	lz = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lz {
		aM = cv
		aN = cw
		aO = cy
		aP = cz
		aQ = cA
		aR = cB
		aS = cC
		aT = cD
		aU = cE
		aV = cF
		goto x
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lA
	if lA != 0 {
		aM = cv
		aN = cw
		aO = cy
		aP = cz
		aQ = cA
		aR = cB
		aS = cC
		aT = cD
		aU = cE
		aV = cF
		goto x
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	aM = cv
	aN = cw
	aO = cy
	aP = cz
	aQ = cA
	aR = cB
	aS = cC
	aT = cD
	aU = cE
	aV = cF
x:
	if aO == 0 {
		goto y
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lB {
		goto y
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lC
	if lC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	if aP == 0 {
		goto z
	}
	lD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lD {
		goto z
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lE
	if lE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	if aQ == 0 {
		goto A
	}
	lF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lF {
		goto A
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lG
	if lG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	if aR == 0 {
		goto B
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lH {
		goto B
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lI
	if lI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	if aS == 0 {
		goto C
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < lJ {
		goto C
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = lK
	if lK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
C:
	if aT == 0 {
		goto D
	}
	lL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lL {
		goto D
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lM
	if lM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
D:
	if aU == 0 {
		goto E
	}
	lN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lN {
		goto E
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lO
	if lO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	if aV == 0 {
		af = aM
		B = aN
		goto n
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lP {
		af = aM
		B = aN
		goto n
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = lQ
	if lQ != 0 {
		af = aM
		B = aN
		goto n
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	af = aM
	B = aN
n:
	ds = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if ds == 0 {
		goto F
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lR {
		goto F
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lS
	if lS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
F:
	dt = *(*int32)(unsafe.Add(a, uint32(B)+76))
	if dt == 0 {
		cH = af
		cI = B
		goto l
	}
	lT = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lT {
		cH = af
		cI = B
		goto l
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = lU
	if lU != 0 {
		cH = af
		cI = B
		goto l
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	cH = af
	cI = B
	goto l
ag:
	ft = (2 - l2) & 3
	if ft == 0 {
		dD = l2
		goto bJ
	}
	dB = l2
	dC = b + 72 + l2<<2
	fu = ft
bK:
	mf = *(*int32)(unsafe.Add(a, uint32(dC)))
	if mf == 0 {
		cG = dB
		goto c
	}
	fv = dB + 1
	fw = fu + -1
	if fw != 0 {
		dB = fv
		dC = dC + 4
		fu = fw
		goto bK
	}
	dD = fv
bJ:
	if uint32(l2+1) < 3 {
		goto m
	}
	aW = dD
	aX = b + 72 + dD<<2
bL:
	mg = *(*int32)(unsafe.Add(a, uint32(aX)))
	if mg == 0 {
		cG = aW
		goto c
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	if mh != 0 {
		goto bM
	}
	cG = aW + 1
	goto c
by:
	md = m.G1
	me = Fn8371(m, l3, fo, b+80, b+72, l2, cJ, md+47220)
	a = m.M
	if me < 0 {
		goto j
	}
	goto ag
ab:
	if l2 != 2 {
		goto bA
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	fr = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < fr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = fr + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < fs {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = fs + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dA
	goto m
ac:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	fq = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < fq {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = fq + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dy
	l8 = m.G1
	l9 = Fn8371(m, l3, fo, b+80, b+72, l2, cJ, l8+47220)
	a = m.M
	if l9 < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto ag
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < fp {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = fp + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dx
	goto ac
bM:
	mi = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	if mi == 0 {
		goto bB
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	if mj == 0 {
		goto bC
	}
	fx = aW + 4
	if fx != 2 {
		aW = fx
		aX = aX + 16
		goto bL
	}
	goto m
o:
	le = m.G1
	Fn8166(m, le+47204, cX, le+1010)
	a = m.M
	af = 0
	B = b
	goto n
G:
	cX = 398
	goto o
bD:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto bR
	}
	mm = m.G20
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_GivenExceptionMatches(m, fD, mn)
	a = m.M
	if mo == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	fE = Fn8169(m, dE)
	a = m.M
	if fE == 0 {
		goto G
	}
	p = fE
	goto ad
bE:
	dF = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[71])))
	mr = m.Env.PyDict_SetItem(m, C, mq, fz)
	a = m.M
	if mr < dF {
		goto H
	}
	fF = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[69])))
	dG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[72])))
	mt = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, ms, dG, mt)
	a = m.M
	if bG == 0 {
		goto bS
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fG {
		D = bG
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fG + 1
	D = bG
ah:
	mx = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[73])))
	my = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if fK == 0 {
		goto bT
	}
	mz = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, D, fJ)
	a = m.M
	E = mz
bU:
	if E != 0 {
		goto bV
	}
	F = 0
	kZ = C
	k0 = D
	k1 = p
	k2 = F
	k3 = dF
	k4 = cL
	k5 = F
	k6 = F
	k7 = F
	k8 = F
	k9 = F
	la = F
	lb = F
	lc = F
bW:
	ld = 0
	cY = kZ
	cZ = k0
	bp = k1
	c0 = ld
	c1 = ld
	c2 = k2
	c3 = k3
	c4 = k4
	c5 = k5
	c6 = k6
	c7 = k7
	c8 = k8
	c9 = k9
	da = la
	db = lb
	dc = lc
	goto s
e:
	U = 0
	kZ = cp
	k0 = U
	k1 = cq
	k2 = U
	k3 = cr
	k4 = cs
	k5 = ct
	k6 = cu
	k7 = U
	k8 = U
	k9 = U
	la = U
	lb = U
	lc = U
	goto bW
H:
	kY = 0
	cp = C
	cq = p
	cr = dF
	cs = cL
	ct = kY
	cu = kY
	goto e
bS:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto bX
	}
	mu = m.G20
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_GivenExceptionMatches(m, fH, mv)
	a = m.M
	if mw == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	fI = Fn8169(m, dG)
	a = m.M
	if fI == 0 {
		goto H
	}
	D = fI
	goto ah
bT:
	mA = m.Env.PyObject_GetAttr(m, D, fJ)
	a = m.M
	E = mA
	goto bU
bV:
	fL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fL {
		goto ai
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fM
	if fM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	mB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	mC = m.G32
	if mB == mC {
		goto bY
	}
	aY = E
	fR = b + 84
	ag = 0
	fS = -2147483647
bZ:
	mD = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	mE = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[74])))
	if ah == 0 {
		f1 = aY
		f2 = ag
		goto b0
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fT {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fT + 1
b1:
	aZ = m.Env.PyObject_Vectorcall(m, aY, fR, fS, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	if ag == 0 {
		goto I
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fU {
		goto I
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fV
	if fV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	fW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fW {
		goto aj
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fX
	if fX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aj:
	fY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fY {
		goto ak
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fZ
	if fZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ak:
	if aZ != 0 {
		goto b2
	}
	f0 = 0
	f1 = f0
	f2 = f0
b0:
	t = 0
	cY = C
	cZ = t
	bp = p
	c0 = f1
	c1 = t
	c2 = f2
	c3 = t
	c4 = cL
	c5 = t
	c6 = t
	c7 = t
	c8 = t
	c9 = t
	da = t
	db = t
	dc = t
	goto s
bY:
	dH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < fN {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = fN + 1
b3:
	fO = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < fO {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = fO + 1
b4:
	fP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fP {
		goto al
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fQ
	if fQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	aY = dH
	fR = b + 80
	ag = dI
	fS = 2
	goto bZ
b2:
	mF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mG = m.G32
	if mF == mG {
		goto b5
	}
	f7 = b + 80 | 4
	bH = p
	a0 = 0
	f8 = -2147483644
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	f9 = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mI
	ga = 0
	cM = Fn8159(m, bH, f7, f8, ga)
	a = m.M
	if a0 == ga {
		goto J
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gb {
		goto J
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gc
	if gc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
J:
	gd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gd {
		goto am
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ge
	if ge != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
am:
	gf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gf {
		goto an
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gg
	if gg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gh {
		goto ao
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gi
	if gi != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ao:
	if cM == 0 {
		goto G
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gj {
		goto ap
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = gk
	if gk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ap:
	gl = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[69])))
	dL = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[77])))
	mK = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, dL, mK)
	a = m.M
	if bI == 0 {
		goto b7
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gm {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gm + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	L = bI
b9:
	mO = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[78])))
	mP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if gq == 0 {
		goto ca
	}
	mQ = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, L, gp)
	a = m.M
	G = mQ
cb:
	if G != 0 {
		goto cc
	}
	N = 0
	eB = L
	eC = N
	eD = 399
	eE = N
	eF = N
	eG = N
	eH = N
	eI = N
	eJ = N
	eK = N
aq:
	ku = eB
	kv = eC
	kw = eD
	kx = eE
	ky = eF
	kz = eG
	kA = eH
	kB = eI
	kC = eJ
	kD = eK
	kE = 0
cd:
	kF = ku
	kG = 0
	kH = kv
	kI = kw
	kJ = kx
	kK = ky
	kL = kz
	kM = kA
	kN = kB
	kO = kC
	kP = kD
	kQ = kE
ce:
	kR = 0
	dd = b
	de = kR
	df = kF
	dg = kG
	dh = kH
	di = kI
	dj = kJ
	dk = kK
	dl = kL
	dm = kM
	dn = kN
	do = kO
	dp = kP
	dq = kQ
	dr = kR
	goto bI
b5:
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < f3 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = f3 + 1
cf:
	f4 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < f4 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = f4 + 1
cg:
	f5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f5 {
		goto ar
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f6
	if f6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	f7 = b + 80
	bH = dJ
	a0 = dK
	f8 = 5
	goto b6
b7:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto as
	}
	mL = m.G20
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_GivenExceptionMatches(m, gn, mM)
	a = m.M
	if mN != 0 {
		goto ch
	}
	cX = 399
	goto o
as:
	dM = Fn8169(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dM
	if dM != 0 {
		L = dM
		goto b9
	}
	cX = 399
	goto o
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
ca:
	mR = m.Env.PyObject_GetAttr(m, L, gp)
	a = m.M
	G = mR
	goto cb
b:
	kX = m.G1
	Fn8166(m, kX+47204, bj, kX+1010)
	a = m.M
	cW = 0
	cv = cW
	cw = b
	cx = g
	cy = bk
	cz = bl
	cA = bm
	cB = cW
	cC = cW
	cD = bn
	cE = bo
	cF = cW
	goto af
at:
	cV = 0
	bj = 400
	bk = cV
	bl = cV
	bm = cV
	bn = cV
	bo = kW
	goto b
au:
	kW = 0
	goto at
p:
	kU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kU {
		goto av
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kV
	if kV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
av:
	co = 0
	if cd == co {
		e7 = cc
		e8 = ce
		e9 = cf
		fa = co
		fb = g
		fc = cg
		fd = d
		fe = ch
		ff = ci
		fg = cj
		fh = ck
		fi = cl
		fj = cm
		fk = cn
		fl = co
		goto bH
	}
	cY = cc
	cZ = co
	bp = cd
	c0 = ce
	c1 = cf
	c2 = co
	c3 = g
	c4 = cg
	c5 = d
	c6 = ch
	c7 = ci
	c8 = cj
	c9 = ck
	da = cl
	db = cm
	dc = cn
	goto s
aw:
	e5 = 0
	if eW != 0 {
		cc = e5
		cd = e5
		ce = e5
		cf = eV
		bi = eW
		cg = eX
		ch = eY
		ci = eZ
		cj = e0
		ck = e1
		cl = e2
		cm = e3
		cn = e4
		goto p
	}
	e6 = 0
	aj = e6
	ak = eV
	al = e6
	am = g
	an = eX
	ao = d
	ap = eY
	aq = eZ
	ar = e0
	as = e1
	at = e2
	au = e3
	av = e4
	aw = e6
	goto d
K:
	kS = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kS {
		goto ax
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kT
	if kT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ax:
	eV = eL
	eW = eT
	eX = eM
	eY = eN
	eZ = eO
	e0 = eU
	e1 = eP
	e2 = eQ
	e3 = eR
	e4 = eS
	goto aw
L:
	cU = 0
	bj = 401
	bk = d
	bl = cU
	bm = cU
	bn = cU
	bo = cU
	goto b
f:
	bj = b8
	bk = d
	bl = c
	bm = 0
	bn = b9
	bo = ca
	goto b
cc:
	gr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gr {
		goto ay
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gs
	if gs != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	mS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mT = m.G32
	if mS == mT {
		goto ci
	}
	a1 = 0
	gx = -2147483647
	bJ = G
	gy = b + 84
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mV
	gz = 0
	g = Fn8159(m, bJ, gy, gx, gz)
	a = m.M
	if a1 == gz {
		goto M
	}
	gA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gA {
		goto M
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gB
	if gB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
M:
	gC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gC {
		goto az
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gD
	if gD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
az:
	if g != 0 {
		goto ck
	}
	cX = 399
	goto o
ci:
	dN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < gt {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = gt + 1
cl:
	gu = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < gu {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = gu + 1
cm:
	gv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gv {
		goto aA
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gw
	if gw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	a1 = dO
	gx = 2
	bJ = dN
	gy = b + 80
	goto cj
ck:
	gE = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[69])))
	dP = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[79])))
	mX = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, mW, dP, mX)
	a = m.M
	if bK == 0 {
		goto cn
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gF {
		H = bK
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = gF + 1
	H = bK
aB:
	m1 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[80])))
	m2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if gJ == 0 {
		goto co
	}
	m3 = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, H, gI)
	a = m.M
	x = m3
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	if x != 0 {
		goto cq
	}
	lf = H
	lg = g
	lh = 400
	goto bF
cn:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto cr
	}
	mY = m.G20
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_GivenExceptionMatches(m, gG, mZ)
	a = m.M
	if m0 == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	gH = Fn8169(m, dP)
	a = m.M
	if gH == 0 {
		goto au
	}
	H = gH
	goto aB
co:
	m4 = m.Env.PyObject_GetAttr(m, H, gI)
	a = m.M
	x = m4
	goto cp
cq:
	gK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gK {
		goto aC
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gL
	if gL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aC:
	m5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m6 = m.G32
	if m5 == m6 {
		goto cs
	}
	bL = x
	gQ = -2147483647
	a2 = 0
	gR = b + 84
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	gS = 0
	a3 = Fn8159(m, bL, gR, gQ, gS)
	a = m.M
	if a2 == gS {
		goto N
	}
	gT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gT {
		goto N
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gU
	if gU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
N:
	gV = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gV {
		goto aD
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gW
	if gW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aD:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dR
	if a3 == dR {
		kW = dR
		goto at
	}
	gX = 0
	d = Fn8452(m, a3, 2, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto cu
	}
	O = 0
	cb = a3
	eL = gX
	eM = 400
	eN = O
	eO = O
	eP = O
	eQ = O
	eR = O
	eS = O
	eT = O
	eU = O
	goto K
cs:
	cN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gM {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gM + 1
cv:
	gN = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gN {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gN + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	gO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gO {
		goto aE
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gP
	if gP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	bL = cN
	gQ = 2
	a2 = dQ
	gR = b + 80
	goto ct
cu:
	gY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gY {
		goto aF
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gZ
	if gZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aF:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g0
	g1 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[69])))
	dS = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[81])))
	m8 = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, m7, dS, m8)
	a = m.M
	if bM == g0 {
		goto cx
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g2 {
		I = bM
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = g2 + 1
	I = bM
aG:
	nc = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[82])))
	nd = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if g6 == 0 {
		goto cy
	}
	ne = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, I, g5)
	a = m.M
	o = ne
cz:
	if o != 0 {
		goto cA
	}
	u = 0
	bq = I
	br = u
	bs = u
	bt = u
	bu = g
	bv = 401
	bw = d
	bx = u
	by = u
	bz = u
	bA = u
	bB = u
	bC = u
	bD = u
	bE = u
	goto t
cx:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto cB
	}
	m9 = m.G20
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, g3, na)
	a = m.M
	if nb == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	g4 = Fn8169(m, dS)
	a = m.M
	if g4 == 0 {
		goto L
	}
	I = g4
	goto aG
cy:
	nf = m.Env.PyObject_GetAttr(m, I, g5)
	a = m.M
	o = nf
	goto cz
cA:
	g7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < g7 {
		goto aH
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = g8
	if g8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aH:
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ng = m.G27
	nh = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[83])))
	if g9 != ng {
		goto cC
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dT&1 == 0 {
		goto cD
	}
	ha = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ha {
		y = a4
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ha + 1
	y = a4
aI:
	hf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hf)+56))
	if dU == 0 {
		goto aJ
	}
	nr = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	if nr == 0 {
		goto aJ
	}
	dV = 401
	cO = 0
	bN = m.Env.PyLong_FromSsize_t(m, int32(9))
	a = m.M
	if bN == cO {
		cp = y
		cq = o
		cr = g
		cs = dV
		ct = d
		cu = cO
		goto e
	}
	ns = m.G5
	bO = m.Env.PySlice_New(m, bN, y, ns)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hg {
		goto aK
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hh
	if hh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aK:
	if bO == 0 {
		cp = y
		cq = o
		cr = g
		cs = dV
		ct = d
		cu = cO
		goto e
	}
	nt = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	bP = m.T0[nt].(func(*base.Module, int32, int32) int32)(m, g, bO)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hi {
		goto aL
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hj
	if hj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aL:
	if bP == 0 {
		cp = y
		cq = o
		cr = g
		cs = dV
		ct = d
		cu = cO
		goto e
	}
	hk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hk {
		goto aM
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hl
	if hl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aM:
	nu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nv = m.G32
	if nu == nv {
		goto cE
	}
	a6 = 0
	hq = b + 84
	bQ = o
	hr = -2147483647
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	hs = 0
	c = Fn8159(m, bQ, hq, hr, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	if a6 == hs {
		goto O
	}
	ht = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ht {
		goto O
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hu
	if hu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
O:
	hv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hv {
		goto aN
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hw
	if hw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aN:
	hx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hx {
		goto aO
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hy
	if hy != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aO:
	if c == 0 {
		goto L
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hz {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hz + 1
cG:
	hA = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	dY = 0
	q = m.Env.PyObject_VectorcallMethod(m, nx, b+80, int32(-2147483646), dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	hB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hB {
		goto aP
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hC
	if hC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	if q != 0 {
		goto cH
	}
	b8 = 402
	b9 = 0
	ca = dY
	goto f
g:
	if a5 != 0 {
		y = a5
		goto aI
	}
	li = o
	lj = g
	lk = 401
	ll = d
	goto bG
cI:
	hd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if hb != 0 {
		goto cJ
	}
	he = hd
cK:
	nq = m.Env.PyLong_FromLong(m, he+9)
	a = m.M
	a5 = nq
	goto g
cC:
	nn = m.G25
	if g9 != nn {
		goto cL
	}
	p4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	no = m.Env.PyFloat_FromDouble(m, base.F64_add(p4, float64(9)))
	a = m.M
	a5 = no
	goto g
cD:
	hb = dT & 2
	hc = int32(uint32(dT) >> 3)
	if hc == 1 {
		goto cI
	}
	if hc != 2 {
		goto cM
	}
	p2 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	p3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	l4 = p2<<30 | p3
	if hb != 0 {
		goto cN
	}
	l5 = l4
cO:
	ni = m.Env.PyLong_FromLongLong(m, l5+9)
	a = m.M
	a5 = ni
	goto g
cM:
	nj = m.G27
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+48))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, a4, d)
	a = m.M
	a5 = nm
	goto g
cN:
	l5 = 0 - l4
	goto cO
cL:
	np = m.Env.PyNumber_Add(m, a4, d)
	a = m.M
	a5 = np
	goto g
cJ:
	he = 0 - hd
	goto cK
P:
	hO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hO {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hO + 1
cP:
	hP = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d4 = 0
	e = m.Env.PyObject_VectorcallMethod(m, nN, b+80, int32(-2147483646), d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	hQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hQ {
		goto aQ
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hR
	if hR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	nO = m.G5
	if e != 0 {
		goto cQ
	}
	bj = 404
	bk = d
	bl = c
	bm = d4
	bn = nO
	bo = 0
	goto b
aJ:
	nH = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nH
	nI = m.G1
	nJ = m.G16
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_Format(m, nK, nI+72129, b)
	a = m.M
	cp = y
	cq = o
	cr = g
	cs = 401
	ct = d
	cu = 0
	goto e
cE:
	dW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < hm {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = hm + 1
cR:
	hn = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < hn {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = hn + 1
cS:
	ho = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ho {
		goto aR
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hp
	if hp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aR:
	a6 = dX
	hq = b + 80
	bQ = dW
	hr = 2
	goto cF
cH:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if bR < 1073741824 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ny = m.G5
	if q == ny {
		goto P
	}
aS:
	dZ = 403
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[87])))
	P = Fn8158(m, nC)
	a = m.M
	if P == 0 {
		b8 = dZ
		b9 = q
		ca = dY
		goto f
	}
	nD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	nE = m.G32
	if nD == nE {
		goto cU
	}
	bS = P
	d2 = 0
	hH = b + 84
	hI = -2147483646
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nG
	a7 = Fn8159(m, bS, hH, hI, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	Fn8127(m, d2)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hJ {
		goto aT
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hK
	if hK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aT:
	d3 = 0
	if a7 == d3 {
		b8 = dZ
		b9 = q
		ca = d3
		goto f
	}
	hL = 0
	Fn8199(m, a7, hL, hL)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hM {
		goto aU
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hN
	if hN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b8 = dZ
	b9 = q
	ca = d3
	goto f
cT:
	*(*int32)(unsafe.Add(a, uint32(q))) = bR + 1
	if bR == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	if bR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	nz = m.G5
	if q == nz {
		goto P
	}
	goto aS
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	nA = m.G5
	if q == nA {
		goto P
	}
	goto aS
cU:
	d0 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hD {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hD + 1
cW:
	hE = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < hE {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = hE + 1
cX:
	hF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hF {
		goto aW
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hG
	if hG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aW:
	bS = d0
	d2 = d1
	hH = b + 80
	hI = 3
	goto cV
cQ:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if bT < 1073741824 {
		goto cY
	}
	nP = m.G5
	if e != nP {
		goto Q
	}
aX:
	pN = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[85])))
	pO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if kd == 0 {
		goto cZ
	}
	pP = m.T0[kd].(func(*base.Module, int32, int32) int32)(m, c, kc)
	a = m.M
	T = pP
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	ke = m.G5
	if T != 0 {
		goto c1
	}
	bj = 414
	bk = d
	bl = c
	bm = d4
	bn = ke
	bo = ke
	goto b
Q:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	nS = m.G5
	if h != 0 {
		goto c2
	}
	b8 = 405
	b9 = nS
	ca = e
	goto f
cY:
	*(*int32)(unsafe.Add(a, uint32(e))) = bT + 1
	if bT == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	nQ = m.G5
	if e == nQ {
		goto aX
	}
	goto Q
aY:
	nR = m.G5
	if e == nR {
		goto aX
	}
	goto Q
c2:
	hS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nT = m.G11
	if hS == nT {
		goto c3
	}
	nU = m.G13
	if hS != nU {
		goto c4
	}
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	hT = 0
	hU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hU {
		i = e
		cP = hT
		d5 = hT
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hU + 1
	hV = 0
	i = e
	cP = hV
	d5 = hV
aZ:
	d6 = b + 84
	d7 = 0
	v = d7
	n = d7
	l = d7
	Q = d5
a0:
	if cP != 0 {
		goto c5
	}
	nY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nZ = m.G11
	hY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if nY != nZ {
		goto c6
	}
	if hY <= Q {
		goto q
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(n0+Q<<2)))
	hZ = *(*int32)(unsafe.Add(a, uint32(d8)))
	if hZ < 1073741824 {
		h1 = hZ
		ea = d8
		goto a1
	}
	eb = d8
a2:
	f = eb
	ed = Q + 1
c7:
	if v == 0 {
		goto R
	}
	ik = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ik {
		goto R
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = il
	if il != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	oh = m.G5
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto c8
	}
	kF = i
	kG = 0
	kH = g
	kI = 407
	kJ = d
	kK = c
	kL = h
	kM = f
	kN = n
	kO = oh
	kP = e
	kQ = l
	goto ce
c4:
	bU = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bU
	nV = m.G5
	if bU == 0 {
		bj = 406
		bk = d
		bl = c
		bm = h
		bn = nV
		bo = e
		goto b
	}
	nW = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nW)+112))
	nX = m.G5
	if hW != 0 {
		i = bU
		cP = hW
		d5 = -1
		goto aZ
	}
	hX = 0
	eB = bU
	eC = g
	eD = 406
	eE = d
	eF = c
	eG = h
	eH = hX
	eI = hX
	eJ = nX
	eK = e
	goto aq
h:
	cc = bZ
	cd = b0
	ce = b1
	cf = i
	bi = j
	cg = b2
	ch = c
	ci = h
	cj = f
	ck = n
	cl = b3
	cm = e
	cn = l
	goto p
a3:
	kb = 0
	bZ = kb
	b0 = kb
	b1 = cR
	b2 = 407
	b3 = ka
	goto h
a4:
	aj = j4
	ak = i
	al = j5
	am = g
	an = j6
	ao = d
	ap = c
	aq = h
	ar = f
	as = j
	at = j7
	au = e
	av = j8
	aw = j9
	goto d
S:
	j4 = eu
	j5 = 0
	j6 = ev
	j7 = ew
	j8 = k
	j9 = ex
	goto a4
T:
	eu = er
	ev = es
	ew = et
	ex = 0
	goto S
a5:
	er = ej
	es = 409
	et = j3
	goto T
a6:
	cc = jX
	cd = jY
	ce = jZ
	cf = i
	bi = j0
	cg = j1
	ch = c
	ci = h
	cj = f
	ck = j
	cl = j2
	cm = e
	cn = k
	goto p
a7:
	jX = jT
	jY = jU
	jZ = jV
	j0 = ai
	j1 = 411
	j2 = jW
	goto a6
a8:
	jT = jQ
	jU = 0
	jV = jR
	jW = jS
	goto a7
c9:
	jQ = ep
	jR = K
	jS = eq
	goto a8
q:
	h4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h4 {
		goto a9
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h5
	if h5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[72])))
	n7 = m.G5
	R = Fn8158(m, n6)
	a = m.M
	if R != 0 {
		goto da
	}
	V = b
	W = g
	aL = 413
	X = d
	Y = c
	Z = h
	aa = v
	ab = n
	ac = n7
	ad = e
	ae = l
	goto a
c5:
	h2 = m.T0[cP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if h2 != 0 {
		f = h2
		ed = Q
		goto c7
	}
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 == 0 {
		goto q
	}
	n1 = m.G15
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.G5
	n4 = Fn8200(m, h3, n2)
	a = m.M
	if n4 != 0 {
		goto db
	}
	ku = i
	kv = g
	kw = 406
	kx = d
	ky = c
	kz = h
	kA = v
	kB = n
	kC = n3
	kD = e
	kE = l
	goto cd
a1:
	*(*int32)(unsafe.Add(a, uint32(ea))) = h1 + 1
	eb = ea
	goto a2
c6:
	if hY <= Q {
		goto q
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(i+16+Q<<2)))
	h0 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < h0 {
		eb = d9
		goto a2
	}
	h1 = h0
	ea = d9
	goto a1
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
da:
	n8 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[88])))
	n9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if h7 == 0 {
		goto dc
	}
	oa = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, R, h6)
	a = m.M
	w = oa
dd:
	oc = m.G5
	if w != 0 {
		goto de
	}
	cQ = 0
	cc = cQ
	cd = cQ
	ce = cQ
	cf = cQ
	bi = R
	cg = 413
	ch = c
	ci = h
	cj = v
	ck = n
	cl = oc
	cm = e
	cn = l
	goto p
dc:
	ob = m.Env.PyObject_GetAttr(m, R, h6)
	a = m.M
	w = ob
	goto dd
de:
	h8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h8 {
		goto ba
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h9
	if h9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ba:
	ia = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ia {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ia + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fz
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	a8 = m.Env.PyObject_VectorcallMethod(m, oe, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	ib = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ib {
		goto U
	}
	ec = ib + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ec
	if ec != 0 {
		id = ec
		goto dg
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ic {
		goto U
	}
	id = ic
dg:
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ie
	if ie != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	of = m.G5
	ig = 413
	if a8 == 0 {
		V = b
		W = g
		aL = ig
		X = d
		Y = c
		Z = h
		aa = v
		ab = n
		ac = of
		ad = e
		ae = l
		goto a
	}
	ih = 0
	Fn8199(m, a8, ih, ih)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ii {
		goto bb
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ij
	if ij != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	og = m.G5
	V = b
	W = g
	aL = ig
	X = d
	Y = c
	Z = h
	aa = v
	ab = n
	ac = og
	ad = e
	ae = l
	goto a
c8:
	im = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oi = m.G9
	oj = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[90])))
	if im == oi {
		goto dh
	}
	ok = m.G10
	if im != ok {
		goto di
	}
dh:
	ol = Fn8403(m, f, in)
	a = m.M
	r = ol
dj:
	on = m.G5
	io = 407
	cR = 0
	if r != 0 {
		goto dk
	}
	ip = 0
	bZ = ip
	b0 = ip
	b1 = cR
	b2 = io
	b3 = on
	goto h
di:
	om = m.Env.PyObject_GetItem(m, f, in)
	a = m.M
	r = om
	goto dj
dk:
	oo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	op = m.G13
	if oo != op {
		goto dl
	}
	iq = *(*int32)(unsafe.Add(a, uint32(r)))
	if iq <= 1073741823 {
		goto dm
	}
	S = r
V:
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[90])))
	ou = m.Env.PyDict_SetItem(m, j, ot, S)
	a = m.M
	ov = m.G5
	if 0 <= ou {
		goto dn
	}
	cb = S
	eL = i
	eM = 407
	eN = c
	eO = h
	eP = n
	eQ = ov
	eR = e
	eS = l
	eT = j
	eU = f
	goto K
bc:
	if 1073741823 < ee {
		S = cS
		goto V
	}
	it = ee + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = it
	if it != 0 {
		S = cS
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	S = cS
	goto V
dl:
	oq = m.G5
	is = m.Env.PySequence_Tuple(m, r)
	a = m.M
	if is != 0 {
		goto do
	}
	bZ = 0
	b0 = r
	b1 = cR
	b2 = io
	b3 = oq
	goto h
dm:
	ir = iq + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ir
	ee = ir
	cS = r
	goto bc
do:
	or = *(*int32)(unsafe.Add(a, uint32(r)))
	ee = or
	cS = is
	goto bc
dn:
	iu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iu {
		goto bd
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iv
	if iv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	iw = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[69])))
	ef = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[91])))
	ox = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, ow, ef, ox)
	a = m.M
	if bV == 0 {
		goto dp
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ix {
		z = bV
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ix + 1
	z = bV
be:
	iA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oD = m.G9
	oE = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[90])))
	if iA == oD {
		goto dq
	}
	oF = m.G10
	if iA != oF {
		goto dr
	}
dq:
	oG = Fn8403(m, f, iB)
	a = m.M
	a9 = oG
ds:
	oI = m.G5
	iC = 407
	if a9 != 0 {
		goto dt
	}
	bZ = z
	b0 = 0
	b1 = cR
	b2 = iC
	b3 = oI
	goto h
dp:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto du
	}
	oy = m.G20
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = m.G5
	oB = m.Env.PyErr_GivenExceptionMatches(m, iy, oz)
	a = m.M
	if oB == 0 {
		ka = oA
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	oC = m.G5
	iz = Fn8169(m, ef)
	a = m.M
	if iz == 0 {
		ka = oC
		goto a3
	}
	z = iz
	goto be
dr:
	oH = m.Env.PyObject_GetItem(m, f, iB)
	a = m.M
	a9 = oH
	goto ds
dt:
	oJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	oK = m.G32
	if oJ == oK {
		goto dv
	}
	bW = z
	iH = -2147483646
	ba = 0
	iI = d6
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	iJ = 0
	bb = Fn8159(m, bW, iI, iH, iJ)
	a = m.M
	if ba == iJ {
		goto W
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iK {
		goto W
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iL
	if iL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
W:
	iM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iM {
		goto bf
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iN
	if iN != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bf:
	iO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iO {
		goto bg
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iP
	if iP != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bg:
	oL = m.G5
	if bb != 0 {
		goto dx
	}
	ei = 0
	bZ = ei
	b0 = ei
	b1 = ei
	b2 = iC
	b3 = oL
	goto h
dv:
	eg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < iD {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = iD + 1
dy:
	iE = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < iE {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = iE + 1
dz:
	iF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iF {
		goto bh
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iG
	if iG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bh:
	bW = eg
	iH = 3
	ba = eh
	iI = b + 80
	goto dw
dx:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[92])))
	oO = m.Env.PyDict_SetItem(m, j, oN, bb)
	a = m.M
	oP = m.G5
	if !(0 <= oO) {
		cb = bb
		eL = i
		eM = 407
		eN = c
		eO = h
		eP = n
		eQ = oP
		eR = e
		eS = l
		eT = j
		eU = f
		goto K
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iQ {
		goto bi
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iR
	if iR != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bi:
	if n == 0 {
		goto X
	}
	iS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iS {
		goto X
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iT
	if iT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	iU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iU {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = iU + 1
dA:
	iV = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	k = m.Env.PyObject_VectorcallMethod(m, oR, b+80, int32(-2147483646), int32(0))
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iW {
		goto bj
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iX
	if iX != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bj:
	oS = m.G5
	ej = 0
	if k == 0 {
		iY = 0
		j4 = ej
		j5 = iY
		j6 = 408
		j7 = oS
		j8 = l
		j9 = iY
		goto a4
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iZ {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iZ + 1
dB:
	if l == 0 {
		goto Y
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i0 {
		goto Y
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i1
	if i1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	oT = m.G26
	if k == oT {
		goto bk
	}
	oU = m.G14
	if k == oU {
		goto bk
	}
	oV = m.G5
	if k != oV {
		goto dC
	}
bk:
	oW = m.G26
	i3 = base.B2i32(k == oW)
dD:
	i4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i4 {
		goto bl
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i5
	if i5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bl:
	if i3 == 0 {
		goto dE
	}
	i6 = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[69])))
	ek = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[72])))
	oZ = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, oY, ek, oZ)
	a = m.M
	if bX == 0 {
		goto dF
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < i7 {
		J = bX
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = i7 + 1
	J = bX
bm:
	o5 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[94])))
	o6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if jb == 0 {
		goto dG
	}
	o7 = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, J, ja)
	a = m.M
	A = o7
dH:
	o9 = m.G5
	if A != 0 {
		goto dI
	}
	el = 0
	bq = J
	br = el
	bs = i
	bt = el
	bu = g
	bv = 409
	bw = d
	bx = c
	by = h
	bz = f
	bA = j
	bB = o9
	bC = e
	bD = k
	bE = el
	goto t
dC:
	i2 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	oX = m.G5
	if 0 <= i2 {
		i3 = i2
		goto dD
	}
	eV = i
	eW = k
	eX = 408
	eY = c
	eZ = h
	e0 = f
	e1 = j
	e2 = oX
	e3 = e
	e4 = k
	goto aw
Z:
	goto c9
i:
	jO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jO <= cT {
		goto bn
	}
	if cT <= jO>>1 {
		goto bn
	}
	jP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jP {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = jP + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cT + 1
	pK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(pK+cT<<2))) = j
	v = f
	n = j
	l = k
	Q = ed
	goto a0
bo:
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
	goto i
dE:
	pn = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[95])))
	jy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jy {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = jy + 1
dK:
	po = m.G5
	eo = 0
	K = m.Env.PyDict_New(m)
	a = m.M
	if K != 0 {
		goto dL
	}
	jQ = eo
	jR = 0
	jS = po
	goto a8
dF:
	i8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i8 == 0 {
		goto dM
	}
	o0 = m.G20
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = m.G5
	o3 = m.Env.PyErr_GivenExceptionMatches(m, i8, o1)
	a = m.M
	if o3 == 0 {
		j3 = o2
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dM:
	o4 = m.G5
	i9 = Fn8169(m, ek)
	a = m.M
	if i9 == 0 {
		j3 = o4
		goto a5
	}
	J = i9
	goto bm
dG:
	o8 = m.Env.PyObject_GetAttr(m, J, ja)
	a = m.M
	A = o8
	goto dH
dI:
	jc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jc {
		goto bp
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jd
	if jd != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bp:
	je = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pa = m.G9
	pb = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[96])))
	if je == pa {
		goto dN
	}
	pc = m.G10
	if je != pc {
		goto dO
	}
dN:
	pd = Fn8403(m, f, jf)
	a = m.M
	bc = pd
dP:
	pf = m.G5
	jg = 409
	if bc != 0 {
		goto dQ
	}
	eu = A
	ev = jg
	ew = pf
	ex = 0
	goto S
dO:
	pe = m.Env.PyObject_GetItem(m, f, jf)
	a = m.M
	bc = pe
	goto dP
dQ:
	pg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ph = m.G32
	if pg == ph {
		goto dR
	}
	bY = A
	jl = -2147483646
	jm = d6
	bd = 0
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	jn = 0
	be = Fn8159(m, bY, jm, jl, jn)
	a = m.M
	if bd == jn {
		goto aa
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jo {
		goto aa
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jp
	if jp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	jq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jq {
		goto bq
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jr
	if jr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bq:
	js = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < js {
		goto br
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jt
	if jt != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
br:
	pi = m.G5
	if be != 0 {
		goto dT
	}
	er = 0
	es = jg
	et = pi
	goto T
dR:
	em = *(*int32)(unsafe.Add(a, uint32(A)+8))
	en = *(*int32)(unsafe.Add(a, uint32(A)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jh {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = jh + 1
dU:
	ji = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < ji {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = ji + 1
dV:
	jj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jj {
		goto bs
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jk
	if jk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bs:
	bY = em
	jl = 3
	jm = b + 80
	bd = en
	goto dS
dT:
	ju = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[93])))
	pl = m.Env.PyDict_SetItem(m, j, pk, be)
	a = m.M
	pm = m.G5
	if !(ju <= pl) {
		jv = 0
		jX = ju
		jY = jv
		jZ = jv
		j0 = be
		j1 = 409
		j2 = pm
		goto a6
	}
	jw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jw {
		goto i
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jx
	if jx == 0 {
		jN = be
		goto bo
	}
	goto i
dL:
	jz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pp = m.G9
	pq = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[96])))
	if jz == pp {
		goto dW
	}
	pr = m.G10
	if jz != pr {
		goto dX
	}
dW:
	ps = Fn8403(m, f, jA)
	a = m.M
	bf = ps
dY:
	pu = m.G5
	if bf == 0 {
		ep = eo
		eq = pu
		goto Z
	}
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	pv = m.G34
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	bg = Fn8159(m, pw, d6, -2147483647, jB)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jC {
		goto bt
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jD
	if jD != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bt:
	px = m.G5
	if bg == 0 {
		ep = eo
		eq = px
		goto Z
	}
	jE = 0
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[84])))
	pA = m.Env.PyDict_SetItem(m, K, pz, bg)
	a = m.M
	pB = m.G5
	if jE <= pA {
		goto dZ
	}
	jT = bg
	jU = jE
	jV = K
	jW = pB
	goto a7
dX:
	pt = m.Env.PyObject_GetItem(m, f, jA)
	a = m.M
	bf = pt
	goto dY
dZ:
	jF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jF {
		goto bu
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jG
	if jG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bu:
	jH = 0
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[93])))
	pE = m.Env.PyDict_SetItem(m, j, pD, ai)
	a = m.M
	pF = m.G5
	if pE < jH {
		ep = jH
		eq = pF
		goto Z
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jI {
		goto bv
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jJ
	if jJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bv:
	jK = 0
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[97])))
	pI = m.Env.PyDict_SetItem(m, j, pH, K)
	a = m.M
	pJ = m.G5
	if !(jK <= pI) {
		eu = K
		ev = 411
		ew = pJ
		ex = jK
		goto S
	}
	jL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jL {
		goto i
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jM
	if jM != 0 {
		goto i
	}
	jN = K
	goto bo
bn:
	pL = m.Env.PyList_Append(m, h, j)
	a = m.M
	pM = m.G5
	if pL != -1 {
		v = f
		n = j
		l = k
		Q = ed
		goto a0
	}
	er = ej
	es = 412
	et = pM
	goto T
cZ:
	pQ = m.Env.PyObject_GetAttr(m, c, kc)
	a = m.M
	T = pQ
	goto c0
c1:
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[98])))
	kf = m.G5
	kg = 0
	ey = Fn8201(m, T, pS, kg)
	a = m.M
	if ey == 0 {
		kh = 0
		eB = T
		eC = g
		eD = 414
		eE = d
		eF = c
		eG = kg
		eH = kh
		eI = kh
		eJ = kf
		eK = kf
		goto aq
	}
	ki = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ki {
		goto bw
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kj
	if kj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bw:
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[83])))
	bh = Fn8405(m, pU, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	pV = m.G5
	if bh != 0 {
		goto d0
	}
	kk = 0
	kn = kk
	ko = kk
	kp = pV
d1:
	kq = kn
	kr = ko
	eA = kp
	ks = 0
d2:
	b6 = 0
	bq = ey
	br = kq
	bs = kr
	bt = b6
	bu = g
	bv = 414
	bw = d
	bx = c
	by = b6
	bz = b6
	bA = b6
	bB = eA
	bC = eA
	bD = b6
	bE = ks
	goto t
d3:
	*(*int32)(unsafe.Add(a, uint32(b5)+20)) = ez
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = ey
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	kt = m.G5
	cv = b5
	cw = b
	cx = g
	cy = d
	cz = c
	cA = b7
	cB = b7
	cC = b7
	cD = kt
	cE = kt
	cF = b7
	goto af
d0:
	pW = m.G5
	b4 = 0
	ez = Fn8406(m, g, b4, b+108, b4, b4, b4)
	a = m.M
	if ez == 0 {
		kq = 0
		kr = bh
		eA = pW
		ks = b4
		goto d2
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kl {
		goto bx
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = km
	if km != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bx:
	b5 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	pX = m.G5
	if b5 != 0 {
		goto d3
	}
	kn = ez
	ko = 0
	kp = pX
	goto d1
}
func Fn9231(m *base.Module) int32 {
	a := m.M
	var aW, b, V, c, e, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, W, J, bc, bd, be, bf, bg, X, o, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, Y, f, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, Z, g, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, aa, B, bO, bP, bQ, bR, bS, bT, ab, C, bU, bV, bW, bX int32
	var bY, bZ, ac, t, b0, b1, b2, b3, b4, b5, ad, p, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, ae, h, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, af, z, cq, cr, cs, ct, cu, cv, cw, ag, K, cx, cy, cz int32
	var cA, cB, ah, q, cC, cD, cE, cF, cG, cH, cI, cJ, cK, ai, j, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aj, k, cW, cX, cY, cZ int32
	var c0, c1, ak, c2, c3, c4, c5, al, r, c6, c7, c8, c9, da, db, dc int32
	var dd, de, am, u, df, dg, dh, di, dj, dk, dl, dm, an, D, dn, do int32
	var dp, dq, dr, ds, ao, A, dt, du, dv, dw, dx, dy, dz, ap, E, dA int32
	var dB, dC, dD, dE, dF, aq, F, dG, dH, dI, dJ, dK, dL, ar, L, dM int32
	var dN, dO, dP, dQ, as, N, dR, dS, dT, dU, dV, at, G, dW, dX, dY int32
	var dZ, d0, d1, au, d, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, av, l, el, em, en, eo, ep, eq int32
	var er, es, et, eu, aw, s, ev, ew, ex, ey, ez, eA, eB, eC, eD, ax int32
	var O, eE, eF, eG, eH, eI, ay, P, eJ, eK, eL, eM, eN, az, H, eO int32
	var eP, eQ, eR, eS, eT, aA, Q, eU, eV, eW, eX, eY, aB, v, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, aC, I, e7, aD, e8, e9, fa, aE, w, fb int32
	var fc, aF, fd, fe, ff, fg, aG, x, fh, fi, aH, fj, fk, fl, fm, aI int32
	var n, fn, fo, fp, fq, aJ, fr, fs, ft, fu, aK, i, fv, fw, fx, fy int32
	var fz, aL, aM, fA, fB, fC, fD, aN, y, fE, fF, fG, aO, fH, fI, fJ int32
	var fK, aP, R, fL, fM, fN, fO, fP, aQ, aR, aS, T, aT, U, aU, aV int32
	var S int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY int64
	aW = m.G0
	b = aW - 240
	m.G0 = b
	V = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		S = V
		goto b
	}
	e = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	W = Fn9259(m, b+156, b+160, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = W
	if W == 0 {
		goto a
	}
	J = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[111])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[117])))
	bg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[118])))
	X = Fn9259(m, b+152, b+160, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[119]))) = X
	if X == 0 {
		goto a
	}
	o = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	Y = Fn9259(m, b+148, b+160, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124]))) = Y
	if Y == 0 {
		goto a
	}
	f = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	Z = Fn9259(m, b+144, b+160, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))) = Z
	if Z == 0 {
		goto a
	}
	g = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	aa = Fn9259(m, b+140, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140]))) = aa
	if aa == 0 {
		goto a
	}
	B = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[111])))
	bS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[143])))
	bT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[144])))
	ab = Fn9259(m, b+136, b+160, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[145]))) = ab
	if ab == 0 {
		goto a
	}
	C = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[147])))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[148])))
	ac = Fn9259(m, b+132, b+160, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[149]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b1
	fQ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fR
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111])))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[153])))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[154])))
	ad = Fn9259(m, b+128, b+160, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[155]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	ae = Fn9259(m, b+124, b+160, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162]))) = ae
	if ae == 0 {
		goto a
	}
	h = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	fS = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = fS
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cp
	af = Fn9259(m, b+120, b+160, co, cn, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170]))) = af
	if af == 0 {
		goto a
	}
	z = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[111])))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[174])))
	ag = Fn9259(m, b+116, b+160, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[175]))) = ag
	if ag == 0 {
		goto a
	}
	K = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	cB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
	ah = Fn9259(m, b+112, b+160, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[177]))) = ah
	if ah == 0 {
		goto a
	}
	q = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[179])))
	cK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[180])))
	ai = Fn9259(m, b+108, b+160, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[181]))) = ai
	if ai == 0 {
		goto a
	}
	j = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	aj = Fn9259(m, b+104, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186]))) = aj
	if aj == 0 {
		goto a
	}
	k = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c1
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ak
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	al = Fn9259(m, b+100, b+160, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[111])))
	dd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192])))
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193])))
	am = Fn9259(m, b+96, b+160, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194]))) = am
	if am == 0 {
		goto a
	}
	u = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111])))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196])))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	an = Fn9259(m, b+92, b+160, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198]))) = an
	if an == 0 {
		goto a
	}
	D = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[111])))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[200])))
	ds = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[201])))
	ao = Fn9259(m, b+88, b+160, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[202]))) = ao
	if ao == 0 {
		goto a
	}
	A = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[111])))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[205])))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[206])))
	ap = Fn9259(m, b+84, b+160, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[207]))) = ap
	if ap == 0 {
		goto a
	}
	E = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[111])))
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[209])))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[210])))
	aq = Fn9259(m, b+80, b+160, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[211]))) = aq
	if aq == 0 {
		goto a
	}
	F = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[111])))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[214])))
	dL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[215])))
	ar = Fn9259(m, b+76, b+160, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[216]))) = ar
	if ar == 0 {
		goto a
	}
	L = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[111])))
	dP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[218])))
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[219])))
	as = Fn9259(m, b+72, b+160, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[220]))) = as
	if as == 0 {
		goto a
	}
	N = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[111])))
	dU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[222])))
	dV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[223])))
	at = Fn9259(m, b+68, b+160, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[224]))) = at
	if at == 0 {
		goto a
	}
	G = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[111])))
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[227])))
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[228])))
	au = Fn9259(m, b+64, b+160, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[229]))) = au
	if au == 0 {
		goto a
	}
	d = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d8
	fT = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = fT
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	av = Fn9259(m, b+60, b+160, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247]))) = av
	if av == 0 {
		goto a
	}
	l = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[252])))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[253])))
	aw = Fn9259(m, b+56, b+160, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[254]))) = aw
	if aw == 0 {
		goto a
	}
	s = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[258])))
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[259])))
	ax = Fn9259(m, b+52, b+160, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[260]))) = ax
	if ax == 0 {
		goto a
	}
	O = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[111])))
	eH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[262])))
	eI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[263])))
	ay = Fn9259(m, b+48, b+160, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[264]))) = ay
	if ay == 0 {
		goto a
	}
	P = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[111])))
	eM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[266])))
	eN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[263])))
	az = Fn9259(m, b+44, b+160, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[267]))) = az
	if az == 0 {
		goto a
	}
	H = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[111])))
	eS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[270])))
	eT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[263])))
	aA = Fn9259(m, b+40, b+160, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[271]))) = aA
	if aA == 0 {
		goto a
	}
	Q = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[111])))
	eX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[273])))
	eY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[263])))
	aB = Fn9259(m, b+36, b+160, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[274]))) = aB
	if aB == 0 {
		goto a
	}
	v = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[111])))
	e5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[277])))
	e6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[278])))
	aC = Fn9259(m, b+32, b+160, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[279]))) = aC
	if aC == 0 {
		goto a
	}
	I = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e7
	aD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	e8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e8
	fU = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(fU, int64(32))
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[111])))
	fa = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[282])))
	aE = Fn9259(m, b+28, b+160, e9, aD, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[283]))) = aE
	if aE == 0 {
		goto a
	}
	w = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fb
	fV = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fV
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fc
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aF
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[111])))
	ff = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[286])))
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[287])))
	aG = Fn9259(m, b+24, b+160, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[288]))) = aG
	if aG == 0 {
		goto a
	}
	x = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fh
	fW = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fW
	fi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fi
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aH
	fj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[290])))
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[291])))
	aI = Fn9259(m, b+20, b+160, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[292]))) = aI
	if aI == 0 {
		goto a
	}
	n = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fn
	fX = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fX
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fq
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aJ
	fr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	ft = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[295])))
	fu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[296])))
	aK = Fn9259(m, b+16, b+160, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[297]))) = aK
	if aK == 0 {
		goto a
	}
	i = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fv
	fY = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fY
	fw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fz
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aM
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	aN = Fn9259(m, b+12, b+160, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302]))) = aN
	if aN == 0 {
		goto a
	}
	y = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fG
	aO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	fH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[266])))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[305])))
	aP = Fn9259(m, b+8, b+160, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[306]))) = aP
	if aP == 0 {
		goto a
	}
	R = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[111])))
	fO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[273])))
	fP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[308])))
	aQ = Fn9259(m, b+4, b+160, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[309]))) = aQ
	if aQ == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		S = 0
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	T = 0
	if aS == T {
		aV = T
		goto c
	}
	S = T
b:
	m.G0 = b + 240
	return S
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = aV
	goto b
a:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		S = V
		goto b
	}
	U = -1
	aU = aT + U
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		S = U
		goto b
	}
	aV = U
	goto c
}
func Fn11637(m *base.Module, l0 int32) int32 {
	a := m.M
	var i1, c, i2, dL, i3, i4, i5, dM, dN, ck, cQ, dO, dP, dQ, dR, dS int32
	var dT, cR, i6, i7, i8, i9, cS, dU, cT, dV, ja, dW, cU, jb, dX, jc int32
	var dY, dZ, d0, d1, d2, d3, d4, cV, A, bm, d5, d6, cW, jd, je, aX int32
	var cl, aC, jf, jg, d7, d8, jh, d9, ea, cX, bn, ji, jj, cY, cm, cZ int32
	var c0, cn, co, c1, c2, cp, c3, jk, jl, eb, ec, cq, jm, cr, ed, ee int32
	var jn, ef, eg, c4, cs, eh, jo, ei, ej, c5, c6, ek, el, em, en, eo int32
	var c7, jp, jq, jr, ep, js, eq, bo, er, es, et, eu, jt, ju, ev, jv int32
	var jw, jx, jy, c8, jz, jA, jB, jC, c9, jD, jE, ew, jF, jG, jH, jI int32
	var ex, jJ, ey, jK, aY, jL, ct, jM, jN, aZ, ez, jO, jP, jQ, eA, eB int32
	var eC, jR, jS, aD, eD, jT, eE, a0, eF, jU, jV, jW, eG, eH, eI, eJ int32
	var bp, jX, jY, jZ, j0, j1, B, cu, eK, eL, eM, bq, eN, a1, eO, j2 int32
	var j3, j4, eP, eQ, a2, eR, j5, j6, j7, eS, eT, a3, eU, j8, j9, ka int32
	var eV, eW, a4, eX, kb, kc, kd, eY, eZ, e0, e1, e2, ke, kf, br, kg int32
	var kh, a5, e3, e4, cv, e5, ki, kj, kk, e6, e7, kl, km, a6, e8, r int32
	var e9, fa, fb, e, bs, fc, fd, f, da, fe, ff, fg, kn, b, cw, fh int32
	var ko, kp, fi, fj, cx, W, db, fk, kq, kr, ks, bt, kt, ku, kv, kw int32
	var X, kx, bu, ky, kz, kA, fl, kB, kC, fm, fn, fo, fp, bv, L, fq int32
	var fr, kD, kE, kF, dc, fs, kG, kH, kI, bw, kJ, kK, kL, kM, Y, kN int32
	var bx, kO, kP, kQ, ft, kR, kS, fu, fv, fw, fx, by, N, fy, fz, kT int32
	var kU, kV, dd, fA, kW, kX, kY, bz, kZ, k0, k1, k2, Z, k3, bA, k4 int32
	var k5, k6, fB, k7, k8, fC, fD, fE, fF, cy, aa, de, fG, k9, la, lb int32
	var bB, lc, ld, le, lf, ab, lg, bC, lh, li, lj, fH, lk, ll, fI, fJ int32
	var fK, fL, df, au, lm, ln, Q, C, fM, fN, lo, lp, lq, fO, fP, lr int32
	var ls, lt, dg, fQ, lu, lv, lw, bD, lx, ly, lz, lA, av, lB, lC, dh int32
	var fR, bE, aE, fS, fT, fU, fV, lD, lE, lF, fW, lG, lH, fX, fY, fZ int32
	var f0, f1, aw, lI, lJ, R, f2, D, f3, f4, lK, lL, lM, f5, f6, lN int32
	var lO, lP, di, f7, lQ, lR, lS, bF, lT, lU, lV, lW, aF, lX, bG, aG int32
	var f8, f9, ga, gb, lY, lZ, l1, gc, l2, l3, gd, ge, gf, gg, dj, ax int32
	var l4, l5, S, E, gh, gi, l6, l7, l8, gj, gk, l9, ma, mb, dk, gl int32
	var mc, md, me, bH, mf, mg, mh, mi, ay, mj, mk, dl, gm, bI, aH, gn int32
	var gp, gq, gr, ml, mm, mn, gs, mo, mp, gt, gu, gv, gw, dm, bJ, mq int32
	var mr, aI, T, gx, gy, ms, mt, mu, gz, gA, mv, mw, mx, dn, gB, my int32
	var mz, mA, bK, mB, mC, mD, mE, aJ, mF, bL, aK, gC, gD, gE, gF, mG int32
	var mH, mI, gG, mJ, mK, gH, gI, gJ, gK, bM, ac, do, gL, mL, mM, mN int32
	var bN, mO, mP, mQ, mR, aL, mS, bO, gM, mT, mU, aM, gN, gO, mV, mW int32
	var mX, gP, mY, mZ, gQ, gR, gS, gT, m0, m1, aN, dp, m2, gU, gV, m3 int32
	var m4, m5, gW, gX, gY, gZ, g0, g1, g2, g3, m6, m7, a7, s, cz, g4 int32
	var g5, g6, cA, g, a8, g7, g8, g9, h, dq, dr, ha, m8, m9, d, hb int32
	var na, nb, hc, hd, O, he, hf, ds, hg, nc, nd, ne, dt, hh, nf, ng int32
	var nh, bP, ni, nj, nk, nl, ad, nm, bQ, nn, no, np, hi, nq, nr, hj int32
	var hk, hl, hm, cB, P, hn, ho, ns, nt, nu, du, hp, nv, nw, nx, bR int32
	var ny, nz, nA, nB, ae, nC, bS, nD, nE, nF, hq, nG, nH, hr, hs, ht int32
	var hu, cC, af, dv, hv, nI, nJ, nK, bT, nL, nM, nN, nO, aO, nP, bU int32
	var hw, nQ, nR, aP, hx, hy, nS, nT, nU, hz, nV, nW, hA, hB, hC, hD int32
	var ag, hE, dw, hF, hG, nX, nY, nZ, bV, n0, n1, n2, n3, U, n4, n5 int32
	var dx, hH, bW, n6, n7, n8, hI, n9, oa, hJ, hK, hL, hM, dy, ah, dz int32
	var hN, ob, oc, od, bX, oe, of, og, oh, ai, oi, bY, oj, ok, ol, hO int32
	var om, on, hP, hQ, hR, hS, aj, hT, dA, hU, hV, oo, op, oq, bZ, or int32
	var os, ot, ou, ak, ov, b0, ow, ox, oy, hW, oz, oA, hX, hY, hZ, h0 int32
	var h1, oB, oC, aQ, oD, h2, h3, oE, oF, oG, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, ic, a9, id, ie, oH, oI, oJ, dB, ig, ih, cD, cE, cF, ii int32
	var cG, ij, F, G, H, I, J, K, ik, cH, il, im, in, dC, dD, dE int32
	var b1, b2, b3, b4, b5, io, az, aA, aB, ba, bb, bc, bd, ip, al, dF int32
	var t, u, v, w, x, y, z, iq, ir, is, k, l, n, o, p, q int32
	var dG, b6, b7, b8, b9, ca, cb, cc, cd, cI, it, iu, iv, iw, ix, iy int32
	var iz, iA, am, V, an, ao, ap, aq, ar, as, at, iB, iC, be, bf, bg int32
	var bh, bi, bj, bk, bl, iD, iE, ce, cf, cg, ch, aR, ci, cj, iF, iG int32
	var cJ, cK, cL, cM, cN, cO, iH, iI, aS, aT, aU, aV, aW, iJ, iK, iL int32
	var iM, iN, iO, iP, iQ, iR, oK, oL, oM, dH, dI, iS, iT, iU, iV, i int32
	var j, oN, iW, oO, oP, dJ, iX, cP, oQ, iY, iZ, oR, oS, oT, oU, oV int32
	var oW, i0, dK int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ja, kx, kN, k3, lg, lB, lX, mj, mF, mS, m2, nm, nC, nP, n4, oi
	_, _ = ov, oD
	i1 = m.G0
	c = i1 - 256
	m.G0 = c
	i2 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[310])))
	if dL == 0 {
		goto aV
	}
	if dL != l0 {
		goto aW
	}
	dK = 0
P:
	m.G0 = c + 256
	return dK
aV:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dM {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dM + 1
aX:
	dN = m.G1
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[310]))) = l0
	ck = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[311]))) = ck
	cQ = 0
	if ck != 0 {
		goto aY
	}
	i = cQ
	j = 1
a:
	oN = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[310])))
	if iW == 0 {
		goto aZ
	}
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[311])))
	if i^1|base.B2i32(oP == 0) != 0 {
		cP = iW
		goto a0
	}
	dJ = m.G1
	Fn11651(m, dJ+80999, j, dJ+3087)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[310])))
	if iX == 0 {
		goto f
	}
	cP = iX
a0:
	oQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[310]))) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < iY {
		goto f
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = iZ
	if iZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
f:
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[310])))
	if oW != 0 {
		goto a1
	}
	i0 = -1
a2:
	dK = i0
	goto P
aW:
	i3 = m.G1
	i4 = m.G6
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetString(m, i5, i3+106808)
	a = m.M
	dK = -1
	goto P
aY:
	dO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dO {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dO + 1
a3:
	dP = m.G1
	dQ = m.Env.PyImport_AddModuleRef(m, dP+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[312]))) = dQ
	if dQ == 0 {
		i = cQ
		j = 1
		goto a
	}
	dR = m.G1
	dS = m.Env.PyImport_AddModuleRef(m, dR+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[313]))) = dS
	if dS == 0 {
		i = cQ
		j = 1
		goto a
	}
	dT = 0
	cR = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[310])))
	i7 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[312])))
	i8 = m.Env.PyObject_SetAttrString(m, i6, cR+88977, i7)
	a = m.M
	if !(dT <= i8) {
		i = dT
		j = 1
		goto a
	}
	i9 = m.G7
	cS = *(*int32)(unsafe.Add(a, uint32(i9)))
	if cS&-65536 == 51314688 {
		goto a4
	}
	dU = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(cS) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(cS)>>(uint(dU)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cT + 81004
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cT + 58431
	dV = c + 48
	ja = m.Env.PyOS_snprintf(m, dV, int32(200), cT+79963, c+dU)
	a = m.M
	dW = 1
	cU = 0
	jb = m.Env.PyErr_WarnEx(m, cU, dV, dW)
	a = m.M
	if jb < cU {
		i = cU
		j = dW
		goto a
	}
a4:
	dX = 0
	jc = m.G1
	dY = m.Env.PyTuple_New(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[314]))) = dY
	if dY == 0 {
		i = dX
		j = 1
		goto a
	}
	dZ = 0
	d0 = m.G1
	d1 = m.Env.PyBytes_FromStringAndSize(m, d0+107829, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[315]))) = d1
	if d1 == 0 {
		i = dZ
		j = 1
		goto a
	}
	d2 = 0
	d3 = m.G1
	d4 = m.Env.PyUnicode_FromStringAndSize(m, d3+107829, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[316]))) = d4
	if d4 == 0 {
		i = d2
		j = 1
		goto a
	}
	cV = 0
	A = m.Env.PyBytes_FromStringAndSize(m, cV, int32(1066))
	a = m.M
	if A == cV {
		i = cV
		j = 1
		goto a
	}
	bm = A + 16
	d5 = 0
	d6 = d5
	cW = d5
a5:
	jd = m.G1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(jd+642304+cW))))
	aX = d6
	cl = je | 65280
	aC = cW + 1
a6:
	if cl&1 == 0 {
		goto a7
	}
	jf = m.G1
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf+642304+aC))))
	*(*uint8)(unsafe.Add(a, uint32(bm+aX))) = uint8(jg)
	d7 = 1
	cn = aX + d7
	co = aC + d7
a8:
	if 1066 <= uint32(cn) {
		goto a9
	}
	if cl&512 == 0 {
		d6 = cn
		cW = co
		goto a5
	}
	aX = cn
	cl = int32(uint32(cl) >> 1)
	aC = co
	goto a6
a9:
	if co != 748 {
		goto ba
	}
	c1 = 0
	c2 = c1
	cp = c1
	c3 = c1
bb:
	jk = m.G1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk+641904+cp))))
	eb = jl & 127
	ec = 0
	cq = m.Env.PyUnicode_DecodeUTF8(m, bm+c2, eb, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cq
	if cq == ec {
		cr = cq
		goto Q
	}
	if uint32(c3) < 11 {
		cr = cq
		goto Q
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cr = jm
Q:
	if cr != 0 {
		goto bc
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ee
	if ee != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	i = 0
	j = 1
	goto a
a7:
	d8 = aC + 2
	jh = m.G1
	d9 = jh + 642304 + aC
	ea = int32(*(*int8)(unsafe.Add(a, uint32(d9))))
	cX = ea & 255
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d9+1))))
	if ea <= -1 {
		goto bd
	}
	cY = d8
	cm = bn
	cZ = cX
R:
	c0 = cm + 3
	if c0 == 0 {
		goto be
	}
	base.MemoryCopy(m, bm+aX, bm+(aX-(cZ+cm))+-3, c0)
be:
	cn = c0 + aX
	co = cY
	goto a8
bd:
	if !(base.I32_extend8_s(bn) < 0) {
		cY = d8
		cm = bn & 31
		cZ = bn<<2&384 + cX
		goto R
	}
	ji = m.G1
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji+642304+aC+2))))
	cY = aC + 3
	cm = jj
	cZ = bn<<7&16256 + cX
	goto R
S:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = iU
	j = iV
	goto a
ba:
	oK = m.G1
	oL = m.G6
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	m.Env.PyErr_SetString(m, oM, oK+78467)
	a = m.M
	dH = 0
	dI = 1
	iS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iS {
		i = dH
		j = dI
		goto a
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iT
	if iT != 0 {
		i = dH
		j = dI
		goto a
	}
	iU = dH
	iV = dI
	goto S
bf:
	c4 = ef
	cs = -52
bg:
	eh = m.G1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(eh+642240+cs+52))))
	ei = jo & 15
	ej = m.Env.PyBytes_FromStringAndSize(m, bm+c4, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh+1028788+cs+528))) = ej
	if ej != 0 {
		goto bh
	}
	c5 = 0
	c6 = 1
	ek = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ek {
		i = c5
		j = c6
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = el
	if el == 0 {
		iU = c5
		iV = c6
		goto S
	}
	i = c5
	j = c6
	goto a
bc:
	jn = m.G1
	*(*int32)(unsafe.Add(a, uint32(jn+1028788+cp+148))) = cr
	ef = c2 + eb
	eg = c3 + 1
	if eg != 82 {
		c2 = ef
		cp = cp + 4
		c3 = eg
		goto bb
	}
	goto bf
bi:
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto T
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	c7 = 148
bj:
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp+1028788+c7)))
	jr = m.Env.PyObject_Hash(m, jq)
	a = m.M
	if jr == -1 {
		goto q
	}
	ep = c7 + 4
	if ep != 528 {
		c7 = ep
		goto bj
	}
	js = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = js
	eq = 1
	bo = m.Env.PyTuple_Pack(m, eq, c)
	a = m.M
	if bo == 0 {
		goto bk
	}
	er = m.G1
	es = Fn11638(m, 0, er+895760, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[317]))) = es
	et = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < et {
		ev = es
		goto bl
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eu
	if eu != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bm:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[317])))
	ev = ju
bl:
	if ev != 0 {
		goto U
	}
bk:
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv == 0 {
		goto U
	}
	i = 1
	j = eq
	goto a
bh:
	em = cs + 4
	if em != 0 {
		c4 = c4 + ei
		cs = em
		goto bg
	}
	goto bi
U:
	jw = m.Env.PyErr_Occurred(m)
	a = m.M
	if jw != 0 {
		goto h
	}
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[318])))
	if jy == 0 {
		goto bn
	}
	c8 = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[310])))
	jA = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[319])))
	jB = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[320])))
	jC = m.Env.PyObject_SetAttr(m, jz, jA, jB)
	a = m.M
	if jC < 0 {
		goto h
	}
bn:
	c9 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c9 == 0 {
		goto h
	}
	jD = m.G1
	jE = m.Env.PyDict_GetItemString(m, c9, jD+81004)
	a = m.M
	if jE != 0 {
		goto bo
	}
	ew = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[310])))
	jG = m.Env.PyDict_SetItemString(m, c9, ew+81004, jF)
	a = m.M
	if jG < 0 {
		goto h
	}
bo:
	jH = Fn11639(m)
	a = m.M
	if jH < 0 {
		goto h
	}
	jI = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jI
	ex = 1
	jJ = m.G1
	ey = m.Env.PyTuple_FromArray(m, c+48, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[321]))) = ey
	if ey != 0 {
		goto bp
	}
	i = 1
	j = ex
	goto a
h:
	iR = 1
	i = iR
	j = iR
	goto a
bp:
	jK = Fn11640(m)
	a = m.M
	if jK < 0 {
		goto h
	}
	aY = 1
	jL = Fn11641(m)
	a = m.M
	if !(0 <= jL) {
		i = aY
		j = 1
		goto a
	}
	ct = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[322])))
	aZ = Fn11642(m, jN, ct, ct)
	a = m.M
	if aZ == 0 {
		i = aY
		j = 3
		goto a
	}
	ez = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[311])))
	jP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[322])))
	jQ = m.Env.PyDict_SetItem(m, jO, jP, aZ)
	a = m.M
	if 0 <= jQ {
		goto bq
	}
	cb = 3
	cc = aZ
	cd = ct
m:
	cI = 0
	it = cb
	iu = cc
	iv = cI
	iw = cI
	ix = cd
	iy = cI
	iz = cI
br:
	iA = 0
	am = it
	V = iu
	an = iv
	ao = iA
	ap = iw
	aq = ix
	ar = iA
	as = iy
	at = iz
i:
	iB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iB {
		goto V
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iC
	if iC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	if ao == 0 {
		ce = am
		cf = an
		cg = ap
		ch = aq
		aR = ar
		ci = as
		cj = at
		goto r
	}
	be = am
	bf = an
	bg = ao
	bh = ap
	bi = aq
	bj = ar
	bk = as
	bl = at
s:
	iD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iD {
		ce = be
		cf = bf
		cg = bh
		ch = bi
		aR = bj
		ci = bk
		cj = bl
		goto r
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iE
	if iE != 0 {
		ce = be
		cf = bf
		cg = bh
		ch = bi
		aR = bj
		ci = bk
		cj = bl
		goto r
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	ce = be
	cf = bf
	cg = bh
	ch = bi
	aR = bj
	ci = bk
	cj = bl
r:
	if aR == 0 {
		goto t
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iF {
		goto t
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iG
	if iG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	if cg == 0 {
		aS = ce
		aT = cf
		aU = ch
		aV = ci
		aW = cj
		goto u
	}
	cJ = ce
	cK = cf
	cL = cg
	cM = ch
	cN = ci
	cO = cj
bs:
	iH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iH {
		aS = cJ
		aT = cK
		aU = cM
		aV = cN
		aW = cO
		goto u
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = iI
	if iI != 0 {
		aS = cJ
		aT = cK
		aU = cM
		aV = cN
		aW = cO
		goto u
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	aS = cJ
	aT = cK
	aU = cM
	aV = cN
	aW = cO
u:
	if aV == 0 {
		goto v
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iJ {
		goto v
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iK
	if iK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
v:
	if aW == 0 {
		goto w
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iL {
		goto w
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iM
	if iM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
w:
	if aT == 0 {
		goto x
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iN {
		goto x
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iO
	if iO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
x:
	if aU == 0 {
		i = aY
		j = aS
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iP {
		i = aY
		j = aS
		goto a
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iQ
	if iQ != 0 {
		i = aY
		j = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	i = aY
	j = aS
	goto a
bq:
	eA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
W:
	eC = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[324])))
	aD = Fn11642(m, jS, c+48, 1)
	a = m.M
	if aD == 0 {
		i = 1
		j = 4
		goto a
	}
	eD = 4
	jT = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[323])))
	a0 = Fn11643(m, aD, eE)
	a = m.M
	if a0 == 0 {
		cb = eD
		cc = aD
		cd = ct
		goto m
	}
	eF = 0
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[311])))
	jW = m.Env.PyDict_SetItem(m, jV, eE, a0)
	a = m.M
	if jW < eF {
		b6 = eD
		b7 = aD
		b8 = a0
		b9 = eF
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eG {
		goto X
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eH
	if eH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
X:
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Y:
	bp = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[329])))
	B = Fn11642(m, j1, c+48, 4)
	a = m.M
	if B != 0 {
		goto bt
	}
	i = 1
	j = 5
	goto a
n:
	cb = bq
	cc = B
	cd = 0
	goto m
k:
	ca = 0
	am = b6
	V = b7
	an = ca
	ao = b8
	ap = ca
	aq = b9
	ar = ca
	as = ca
	at = ca
	goto i
bt:
	cu = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[328])))
	eL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[327])))
	eM = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[326])))
	bq = 5
	eN = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[325])))
	a1 = Fn11643(m, B, eN)
	a = m.M
	if a1 == 0 {
		goto n
	}
	eO = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[311])))
	j4 = m.Env.PyDict_SetItem(m, j3, eN, a1)
	a = m.M
	if j4 < eO {
		b6 = bq
		b7 = B
		b8 = a1
		b9 = eO
		goto k
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eP {
		goto Z
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eQ
	if eQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Z:
	a2 = Fn11643(m, B, eM)
	a = m.M
	if a2 == 0 {
		goto n
	}
	eR = 0
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[311])))
	j7 = m.Env.PyDict_SetItem(m, j6, eM, a2)
	a = m.M
	if j7 < eR {
		b6 = bq
		b7 = B
		b8 = a2
		b9 = eR
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eS {
		goto aa
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eT
	if eT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aa:
	a3 = Fn11643(m, B, eL)
	a = m.M
	if a3 == 0 {
		goto n
	}
	eU = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[311])))
	ka = m.Env.PyDict_SetItem(m, j9, eL, a3)
	a = m.M
	if ka < eU {
		b6 = bq
		b7 = B
		b8 = a3
		b9 = eU
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eV {
		goto ab
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eW
	if eW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ab:
	a4 = Fn11643(m, B, eK)
	a = m.M
	if a4 == 0 {
		goto n
	}
	eX = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[311])))
	kd = m.Env.PyDict_SetItem(m, kc, eK, a4)
	a = m.M
	if kd < eX {
		b6 = bq
		b7 = B
		b8 = a4
		b9 = eX
		goto k
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ac:
	e0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e0 {
		goto ad
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e1
	if e1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	e2 = 12
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[327])))
	br = Fn11644(m, kf)
	a = m.M
	if br == 0 {
		i = 1
		j = e2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kh
	a5 = Fn11645(m, br, c+52, -2147483647)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < e3 {
		goto ae
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = e4
	if e4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ae:
	if a5 == 0 {
		i = 1
		j = e2
		goto a
	}
	cv = 0
	e5 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[311])))
	kj = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[330])))
	kk = m.Env.PyDict_SetItem(m, ki, kj, a5)
	a = m.M
	if !(cv <= kk) {
		cb = 12
		cc = a5
		cd = cv
		goto m
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e6 {
		goto af
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e7
	if e7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
af:
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[326])))
	a6 = Fn11644(m, km)
	a = m.M
	if a6 == 0 {
		i = 1
		j = 15
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a6
	e8 = 15
	r = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if r == 0 {
		cb = e8
		cc = a6
		cd = cv
		goto m
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e9 {
		goto ag
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fa
	if fa != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ag:
	fb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fb {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fb + 1
bu:
	e = Fn11646(m, r)
	a = m.M
	if e == 0 {
		bs = 0
		am = e8
		V = r
		an = bs
		ao = bs
		ap = bs
		aq = cv
		ar = r
		as = bs
		at = bs
		goto i
	}
	fc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fc {
		goto ah
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fd
	if fd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	f = Fn11647(m, e)
	a = m.M
	if f != 0 {
		goto bv
	}
	da = 0
	F = 15
	G = e
	H = da
	I = r
	J = da
	K = da
d:
	ik = 0
	be = F
	bf = ik
	bg = G
	bh = H
	bi = ik
	bj = I
	bk = J
	bl = K
	goto s
b:
	dG = 0
	am = k
	V = l
	an = dG
	ao = n
	ap = o
	aq = p
	ar = q
	as = dG
	at = dG
	goto i
ai:
	k = 15
	l = f
	n = e
	o = b
	p = ir
	q = is
	goto b
c:
	iq = 0
	am = t
	V = u
	an = v
	ao = w
	ap = x
	aq = y
	ar = iq
	as = iq
	at = z
	goto i
e:
	dF = 0
	t = al
	u = f
	v = dF
	w = e
	x = b
	y = dF
	z = dF
	goto c
j:
	ip = 0
	am = ba
	V = f
	an = bb
	ao = e
	ap = b
	aq = bc
	ar = ip
	as = bd
	at = ip
	goto i
g:
	ba = az
	bb = 0
	bc = aA
	bd = aB
	goto j
l:
	io = 0
	t = b1
	u = b2
	v = io
	w = b3
	x = b4
	y = b5
	z = io
	goto c
y:
	t = dC
	u = f
	v = 0
	w = e
	x = b
	y = dD
	z = dE
	goto c
aj:
	t = il
	u = f
	v = im
	w = e
	x = b
	y = in
	z = 0
	goto c
o:
	ba = bJ
	bb = cH
	bc = T
	bd = aI
	goto j
bv:
	fe = 0
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[331])))
	kn = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[332])))
	b = Fn11648(m, f, e, fg, fg, kn, fe)
	a = m.M
	if b == 0 {
		cw = 0
		am = 15
		V = f
		an = cw
		ao = e
		ap = cw
		aq = fe
		ar = r
		as = cw
		at = cw
		goto i
	}
	if e == r {
		goto bw
	}
	fh = 0
	ko = m.G1
	kp = m.Env.PyDict_SetItemString(m, b, ko+89309, r)
	a = m.M
	if kp < fh {
		ir = fh
		is = r
		goto ai
	}
bw:
	fi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fi {
		goto ak
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fj
	if fj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	cx = 16
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		al = cx
		goto e
	}
	db = 0
	fk = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[333])))
	kr = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[334])))
	ks = m.Env.PyDict_SetItem(m, W, kq, kr)
	a = m.M
	if ks < db {
		k = cx
		l = f
		n = e
		o = b
		p = db
		q = W
		goto b
	}
	bt = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[335])))
	ku = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[332])))
	kv = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[311])))
	kw = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[336])))
	X = Fn11649(m, bt+895520, kt, ku, kv, kw)
	a = m.M
	if X == 0 {
		k = cx
		l = f
		n = e
		o = b
		p = db
		q = W
		goto b
	}
	kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bu {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu + 1
	if bu == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kz = m.G9
	kA = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[337])))
	if ky != kz {
		goto bx
	}
	kB = m.Env.PyDict_SetItem(m, b, fl, X)
	a = m.M
	fm = kB
by:
	fn = 0
	if fm < fn {
		az = cx
		aA = fn
		aB = X
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fo {
		goto al
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fp
	if fp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	bv = 18
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		al = bv
		goto e
	}
	fq = 0
	fr = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[338])))
	kE = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[339])))
	kF = m.Env.PyDict_SetItem(m, L, kD, kE)
	a = m.M
	if kF < fq {
		az = bv
		aA = fq
		aB = L
		goto g
	}
	dc = 0
	fs = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[333])))
	kH = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[340])))
	kI = m.Env.PyDict_SetItem(m, L, kG, kH)
	a = m.M
	if kI < dc {
		az = bv
		aA = dc
		aB = L
		goto g
	}
	bw = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[341])))
	kK = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[332])))
	kL = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[311])))
	kM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[342])))
	Y = Fn11649(m, bw+895536, kJ, kK, kL, kM)
	a = m.M
	if Y == 0 {
		az = bv
		aA = dc
		aB = L
		goto g
	}
	kN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = L
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bx + 1
	if bx == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kP = m.G9
	kQ = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[343])))
	if kO != kP {
		goto bz
	}
	kR = m.Env.PyDict_SetItem(m, b, ft, Y)
	a = m.M
	fu = kR
bA:
	fv = 0
	if fu < fv {
		k = bv
		l = f
		n = e
		o = b
		p = fv
		q = Y
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fw {
		goto am
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fx
	if fx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	by = 20
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		al = by
		goto e
	}
	fy = 0
	fz = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[344])))
	kU = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[339])))
	kV = m.Env.PyDict_SetItem(m, N, kT, kU)
	a = m.M
	if kV < fy {
		k = by
		l = f
		n = e
		o = b
		p = fy
		q = N
		goto b
	}
	dd = 0
	fA = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[333])))
	kX = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[339])))
	kY = m.Env.PyDict_SetItem(m, N, kW, kX)
	a = m.M
	if kY < dd {
		k = by
		l = f
		n = e
		o = b
		p = dd
		q = N
		goto b
	}
	bz = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[345])))
	k0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[332])))
	k1 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[311])))
	k2 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[346])))
	Z = Fn11649(m, bz+895552, kZ, k0, k1, k2)
	a = m.M
	if Z == 0 {
		k = by
		l = f
		n = e
		o = b
		p = dd
		q = N
		goto b
	}
	k3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = N
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bA + 1
	if bA == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
B:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k5 = m.G9
	k6 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[347])))
	if k4 != k5 {
		goto bB
	}
	k7 = m.Env.PyDict_SetItem(m, b, fB, Z)
	a = m.M
	fC = k7
bC:
	fD = 0
	if fC < fD {
		az = by
		aA = fD
		aB = Z
		goto g
	}
	fE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fE {
		goto an
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fF
	if fF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	cy = 22
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		al = cy
		goto e
	}
	de = 0
	fG = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[333])))
	la = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[348])))
	lb = m.Env.PyDict_SetItem(m, aa, k9, la)
	a = m.M
	if lb < de {
		az = cy
		aA = de
		aB = aa
		goto g
	}
	bB = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[349])))
	ld = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[332])))
	le = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[311])))
	lf = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[350])))
	ab = Fn11649(m, bB+895568, lc, ld, le, lf)
	a = m.M
	if ab == 0 {
		az = cy
		aA = de
		aB = aa
		goto g
	}
	lg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = aa
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC + 1
	if bC == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	li = m.G9
	lj = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[351])))
	if lh != li {
		goto bD
	}
	lk = m.Env.PyDict_SetItem(m, b, fH, ab)
	a = m.M
	fI = lk
bE:
	fJ = 0
	if fI < fJ {
		k = cy
		l = f
		n = e
		o = b
		p = fJ
		q = ab
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto ao
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fL
	if fL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	df = 0
	au = 24
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[328])))
	Q = Fn11644(m, ln)
	a = m.M
	if Q == df {
		b1 = au
		b2 = f
		b3 = e
		b4 = b
		b5 = df
		goto l
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		dC = au
		dD = df
		dE = Q
		goto y
	}
	fM = 0
	fN = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[352])))
	lp = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[339])))
	lq = m.Env.PyDict_SetItem(m, C, lo, lp)
	a = m.M
	if lq < fM {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = fM
		z = Q
		goto c
	}
	fO = 0
	fP = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[353])))
	ls = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[354])))
	lt = m.Env.PyDict_SetItem(m, C, lr, ls)
	a = m.M
	if lt < fO {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = fO
		z = Q
		goto c
	}
	dg = 0
	fQ = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[333])))
	lv = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[355])))
	lw = m.Env.PyDict_SetItem(m, C, lu, lv)
	a = m.M
	if lw < dg {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = dg
		z = Q
		goto c
	}
	bD = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[356])))
	ly = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[332])))
	lz = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[311])))
	lA = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[357])))
	av = Fn11649(m, bD+895584, lx, ly, lz, lA)
	a = m.M
	if av == 0 {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = dg
		z = Q
		goto c
	}
	lB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	lC = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(av)+64)) = dh
	fR = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < fR {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = fR + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = C
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bE + 1
	if bE == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	aE = Fn11645(m, Q, c+52, -2147483647)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fS {
		goto ap
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fT
	if fT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	fU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fU {
		goto aq
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fV
	if fV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	if aE == 0 {
		al = au
		goto e
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G9
	lF = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[358])))
	if lD != lE {
		goto bG
	}
	lG = m.Env.PyDict_SetItem(m, b, fW, aE)
	a = m.M
	fX = lG
bH:
	fY = 0
	if fX < fY {
		k = au
		l = f
		n = e
		o = b
		p = fY
		q = aE
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fZ {
		goto ar
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f0
	if f0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ar:
	f1 = 0
	aw = 29
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[328])))
	R = Fn11644(m, lJ)
	a = m.M
	if R != 0 {
		goto bI
	}
	f2 = 0
	t = aw
	u = f
	v = f1
	w = e
	x = b
	y = f2
	z = f2
	goto c
bx:
	kC = m.Env.PyObject_SetItem(m, b, fl, X)
	a = m.M
	fm = kC
	goto by
bz:
	kS = m.Env.PyObject_SetItem(m, b, ft, Y)
	a = m.M
	fu = kS
	goto bA
bB:
	k8 = m.Env.PyObject_SetItem(m, b, fB, Z)
	a = m.M
	fC = k8
	goto bC
bD:
	ll = m.Env.PyObject_SetItem(m, b, fH, ab)
	a = m.M
	fI = ll
	goto bE
bG:
	lH = m.Env.PyObject_SetItem(m, b, fW, aE)
	a = m.M
	fX = lH
	goto bH
bI:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		il = aw
		im = f1
		in = R
		goto aj
	}
	f3 = 0
	f4 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[352])))
	lL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[339])))
	lM = m.Env.PyDict_SetItem(m, D, lK, lL)
	a = m.M
	if lM < f3 {
		ba = aw
		bb = f3
		bc = R
		bd = D
		goto j
	}
	f5 = 0
	f6 = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[353])))
	lO = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[330])))
	lP = m.Env.PyDict_SetItem(m, D, lN, lO)
	a = m.M
	if lP < f5 {
		ba = aw
		bb = f5
		bc = R
		bd = D
		goto j
	}
	di = 0
	f7 = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[333])))
	lR = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[359])))
	lS = m.Env.PyDict_SetItem(m, D, lQ, lR)
	a = m.M
	if lS < di {
		ba = aw
		bb = di
		bc = R
		bd = D
		goto j
	}
	bF = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[356])))
	lU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[332])))
	lV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[311])))
	lW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[360])))
	aF = Fn11649(m, bF+895600, lT, lU, lV, lW)
	a = m.M
	if aF == 0 {
		ba = aw
		bb = di
		bc = R
		bd = D
		goto j
	}
	lX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = D
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bG + 1
	if bG == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
	aG = Fn11645(m, R, c+52, -2147483647)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f8 {
		goto as
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f9
	if f9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
as:
	ga = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ga {
		goto at
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gb
	if gb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	if aG == 0 {
		al = aw
		goto e
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lZ = m.G9
	l1 = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[358])))
	if lY != lZ {
		goto bJ
	}
	l2 = m.Env.PyDict_SetItem(m, b, gc, aG)
	a = m.M
	gd = l2
bK:
	ge = 0
	if gd < ge {
		k = aw
		l = f
		n = e
		o = b
		p = ge
		q = aG
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gf {
		goto au
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gg
	if gg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
au:
	dj = 0
	ax = 33
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[328])))
	S = Fn11644(m, l5)
	a = m.M
	if S == dj {
		b1 = ax
		b2 = f
		b3 = e
		b4 = b
		b5 = dj
		goto l
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		il = ax
		im = S
		in = dj
		goto aj
	}
	gh = 0
	gi = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[352])))
	l7 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[339])))
	l8 = m.Env.PyDict_SetItem(m, E, l6, l7)
	a = m.M
	if l8 < gh {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = gh
		z = E
		goto c
	}
	gj = 0
	gk = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[353])))
	ma = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[354])))
	mb = m.Env.PyDict_SetItem(m, E, l9, ma)
	a = m.M
	if mb < gj {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = gj
		z = E
		goto c
	}
	dk = 0
	gl = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[333])))
	md = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[361])))
	me = m.Env.PyDict_SetItem(m, E, mc, md)
	a = m.M
	if me < dk {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = dk
		z = E
		goto c
	}
	bH = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[362])))
	mg = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[332])))
	mh = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[311])))
	mi = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[363])))
	ay = Fn11649(m, bH+895616, mf, mg, mh, mi)
	a = m.M
	if ay == 0 {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = dk
		z = E
		goto c
	}
	mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	mk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = dl
	gm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gm {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gm + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = E
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bI + 1
	if bI == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	aH = Fn11645(m, S, c+52, -2147483647)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gn {
		goto av
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gp
	if gp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
av:
	gq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gq {
		goto aw
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gr
	if gr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	if aH == 0 {
		al = ax
		goto e
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mm = m.G9
	mn = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[364])))
	if ml != mm {
		goto bM
	}
	mo = m.Env.PyDict_SetItem(m, b, gs, aH)
	a = m.M
	gt = mo
bN:
	gu = 0
	if gt < gu {
		k = ax
		l = f
		n = e
		o = b
		p = gu
		q = aH
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gv {
		goto ax
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gw
	if gw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ax:
	dm = 0
	bJ = 38
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[328])))
	aI = Fn11644(m, mr)
	a = m.M
	if aI == dm {
		b1 = bJ
		b2 = f
		b3 = e
		b4 = b
		b5 = dm
		goto l
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		az = bJ
		aA = dm
		aB = aI
		goto g
	}
	gx = 0
	gy = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[352])))
	mt = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[339])))
	mu = m.Env.PyDict_SetItem(m, T, ms, mt)
	a = m.M
	if mu < gx {
		cH = gx
		goto o
	}
	gz = 0
	gA = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[353])))
	mw = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[330])))
	mx = m.Env.PyDict_SetItem(m, T, mv, mw)
	a = m.M
	if mx < gz {
		cH = gz
		goto o
	}
	dn = 0
	gB = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[333])))
	mz = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[365])))
	mA = m.Env.PyDict_SetItem(m, T, my, mz)
	a = m.M
	if mA < dn {
		cH = dn
		goto o
	}
	bK = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[362])))
	mC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[332])))
	mD = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[311])))
	mE = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[366])))
	aJ = Fn11649(m, bK+895632, mB, mC, mD, mE)
	a = m.M
	if aJ == 0 {
		cH = dn
		goto o
	}
	mF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = T
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bL + 1
	if bL == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aJ
	aK = Fn11645(m, aI, c+52, -2147483647)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gC {
		goto ay
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gD
	if gD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ay:
	gE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gE {
		goto az
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gF
	if gF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	if aK == 0 {
		al = bJ
		goto e
	}
	mG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mH = m.G9
	mI = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[364])))
	if mG != mH {
		goto bO
	}
	mJ = m.Env.PyDict_SetItem(m, b, gG, aK)
	a = m.M
	gH = mJ
bP:
	gI = 0
	if gH < gI {
		k = bJ
		l = f
		n = e
		o = b
		p = gI
		q = aK
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gJ {
		goto aA
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gK
	if gK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aA:
	bM = 44
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		al = bM
		goto e
	}
	do = 0
	gL = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[333])))
	mM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[367])))
	mN = m.Env.PyDict_SetItem(m, ac, mL, mM)
	a = m.M
	if mN < do {
		dC = bM
		dD = do
		dE = ac
		goto y
	}
	bN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[368])))
	mP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[332])))
	mQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[311])))
	mR = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[369])))
	aL = Fn11649(m, bN+895648, mO, mP, mQ, mR)
	a = m.M
	if aL == 0 {
		dC = bM
		dD = do
		dE = ac
		goto y
	}
	mS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = ac
	bO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bO {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO + 1
	if bO == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gM
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aL
	aM = Fn11645(m, mU, c+52, -2147483647)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gN {
		goto aB
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gO
	if gO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aB:
	if aM == 0 {
		b1 = bM
		b2 = f
		b3 = e
		b4 = b
		b5 = gM
		goto l
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mW = m.G9
	mX = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[371])))
	if mV != mW {
		goto bQ
	}
	mY = m.Env.PyDict_SetItem(m, b, gP, aM)
	a = m.M
	gQ = mY
bR:
	gR = 0
	if gQ < gR {
		k = bM
		l = f
		n = e
		o = b
		p = gR
		q = aM
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gS {
		goto aC
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gT
	if gT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[331])))
	aN = Fn11650(m, f, m1, e, b)
	a = m.M
	if aN != 0 {
		goto bS
	}
	dp = 0
	t = 15
	u = f
	v = dp
	w = e
	x = b
	y = dp
	z = dp
	goto c
bJ:
	l3 = m.Env.PyObject_SetItem(m, b, gc, aG)
	a = m.M
	gd = l3
	goto bK
bM:
	mp = m.Env.PyObject_SetItem(m, b, gs, aH)
	a = m.M
	gt = mp
	goto bN
bO:
	mK = m.Env.PyObject_SetItem(m, b, gG, aK)
	a = m.M
	gH = mK
	goto bP
bQ:
	mZ = m.Env.PyObject_SetItem(m, b, gP, aM)
	a = m.M
	gQ = mZ
	goto bR
bS:
	m2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	gU = 0
	gV = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[311])))
	m4 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[331])))
	m5 = m.Env.PyDict_SetItem(m, m3, m4, aN)
	a = m.M
	if m5 < gU {
		ir = gU
		is = aN
		goto ai
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gW {
		goto aD
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gX
	if gX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aD:
	gY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gY {
		goto aE
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gZ
	if gZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aE:
	g0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g0 {
		goto aF
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g1
	if g1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	g2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g2 {
		goto aG
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g3
	if g3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[326])))
	a7 = Fn11644(m, m7)
	a = m.M
	if a7 == 0 {
		i = 1
		j = 51
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a7
	s = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if s == 0 {
		cz = 0
		F = 51
		G = a7
		H = cz
		I = cz
		J = cz
		K = cz
		goto d
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g4 {
		goto aH
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g5
	if g5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aH:
	g6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g6 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = g6 + 1
bT:
	cA = 51
	g = Fn11646(m, s)
	a = m.M
	if g == 0 {
		a8 = 0
		am = cA
		V = s
		an = a8
		ao = s
		ap = a8
		aq = a8
		ar = a8
		as = a8
		at = a8
		goto i
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g7 {
		goto aI
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g8
	if g8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	g9 = 0
	h = Fn11647(m, g)
	a = m.M
	if h == 0 {
		dq = 0
		it = cA
		iu = s
		iv = dq
		iw = g
		ix = g9
		iy = dq
		iz = dq
		goto br
	}
	dr = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[372])))
	m8 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[332])))
	m9 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[373])))
	d = Fn11648(m, h, g, ha, ha, m8, m9)
	a = m.M
	if d == 0 {
		b1 = cA
		b2 = s
		b3 = h
		b4 = g
		b5 = g9
		goto l
	}
	if g == s {
		goto bU
	}
	hb = 0
	na = m.G1
	nb = m.Env.PyDict_SetItemString(m, d, na+89309, s)
	a = m.M
	if nb < hb {
		k = cA
		l = s
		n = h
		o = g
		p = hb
		q = d
		goto b
	}
bU:
	hc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hc {
		goto aJ
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hd
	if hd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aJ:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		he = 0
		F = 56
		G = h
		H = g
		I = d
		J = he
		K = he
		goto d
	}
	hf = 0
	ds = 56
	hg = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[374])))
	nd = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[375])))
	ne = m.Env.PyDict_SetItem(m, O, nc, nd)
	a = m.M
	if ne < hf {
		k = ds
		l = O
		n = h
		o = g
		p = hf
		q = d
		goto b
	}
	dt = 0
	hh = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[333])))
	ng = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[372])))
	nh = m.Env.PyDict_SetItem(m, O, nf, ng)
	a = m.M
	if nh < dt {
		k = ds
		l = O
		n = h
		o = g
		p = dt
		q = d
		goto b
	}
	bP = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[376])))
	nj = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[332])))
	nk = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[311])))
	nl = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[377])))
	ad = Fn11649(m, bP+895664, ni, nj, nk, nl)
	a = m.M
	if ad == 0 {
		k = ds
		l = O
		n = h
		o = g
		p = dt
		q = d
		goto b
	}
	nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = O
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ + 1
	if bQ == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	nn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	no = m.G9
	np = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[378])))
	if nn != no {
		goto bV
	}
	nq = m.Env.PyDict_SetItem(m, d, hi, ad)
	a = m.M
	hj = nq
bW:
	hk = 0
	if hk <= hj {
		goto bX
	}
	cD = 56
	cE = ad
	cF = hk
J:
	ii = 0
	be = cD
	bf = cE
	bg = h
	bh = g
	bi = ii
	bj = d
	bk = cF
	bl = ii
	goto s
bV:
	nr = m.Env.PyObject_SetItem(m, d, hi, ad)
	a = m.M
	hj = nr
	goto bW
p:
	ij = 0
	F = cG
	G = h
	H = g
	I = d
	J = ij
	K = ij
	goto d
bX:
	hl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hl {
		goto aK
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hm
	if hm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	cB = 60
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		cG = cB
		goto p
	}
	hn = 0
	ho = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[374])))
	nt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[375])))
	nu = m.Env.PyDict_SetItem(m, P, ns, nt)
	a = m.M
	if nu < hn {
		cD = cB
		cE = P
		cF = hn
		goto J
	}
	du = 0
	hp = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[333])))
	nw = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[372])))
	nx = m.Env.PyDict_SetItem(m, P, nv, nw)
	a = m.M
	if nx < du {
		cD = cB
		cE = P
		cF = du
		goto J
	}
	bR = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[379])))
	nz = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[332])))
	nA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[311])))
	nB = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[380])))
	ae = Fn11649(m, bR+895680, ny, nz, nA, nB)
	a = m.M
	if ae == 0 {
		cD = cB
		cE = P
		cF = du
		goto J
	}
	nC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = P
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bS + 1
	if bS == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	nD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nE = m.G9
	nF = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[381])))
	if nD != nE {
		goto bY
	}
	nG = m.Env.PyDict_SetItem(m, d, hq, ae)
	a = m.M
	hr = nG
bZ:
	hs = 0
	if hs <= hr {
		goto b0
	}
	k = 60
	l = ae
	n = h
	o = g
	p = hs
	q = d
	goto b
bY:
	nH = m.Env.PyObject_SetItem(m, d, hq, ae)
	a = m.M
	hr = nH
	goto bZ
b0:
	ht = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ht {
		goto aL
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hu
	if hu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aL:
	cC = 64
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		cG = cC
		goto p
	}
	dv = 0
	hv = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[333])))
	nJ = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[372])))
	nK = m.Env.PyDict_SetItem(m, af, nI, nJ)
	a = m.M
	if nK < dv {
		F = cC
		G = h
		H = g
		I = d
		J = af
		K = dv
		goto d
	}
	bT = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[382])))
	nM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[332])))
	nN = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[311])))
	nO = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[383])))
	aO = Fn11649(m, bT+895696, nL, nM, nN, nO)
	a = m.M
	if aO == 0 {
		F = cC
		G = h
		H = g
		I = d
		J = af
		K = dv
		goto d
	}
	nP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = af
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU + 1
	if bU == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hw
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	aP = Fn11645(m, nR, c+52, -2147483647)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hx {
		goto aM
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hy
	if hy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aM:
	if aP == 0 {
		F = cC
		G = h
		H = g
		I = d
		J = hw
		K = 0
		goto d
	}
	nS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nT = m.G9
	nU = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[384])))
	if nS != nT {
		goto b1
	}
	nV = m.Env.PyDict_SetItem(m, d, hz, aP)
	a = m.M
	hA = nV
b2:
	hB = 0
	if hB <= hA {
		goto b3
	}
	k = 64
	l = aP
	n = h
	o = g
	p = hB
	q = d
	goto b
b1:
	nW = m.Env.PyObject_SetItem(m, d, hz, aP)
	a = m.M
	hA = nW
	goto b2
b3:
	hC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hC {
		goto aN
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hD
	if hD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		hE = 0
		F = 67
		G = h
		H = g
		I = d
		J = hE
		K = hE
		goto d
	}
	dw = 0
	hF = 67
	hG = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[333])))
	nY = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[339])))
	nZ = m.Env.PyDict_SetItem(m, ag, nX, nY)
	a = m.M
	if nZ < dw {
		k = hF
		l = ag
		n = h
		o = g
		p = dw
		q = d
		goto b
	}
	bV = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[385])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[332])))
	n2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[311])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[386])))
	U = Fn11649(m, bV+895712, n0, n1, n2, n3)
	a = m.M
	if U == 0 {
		k = hF
		l = ag
		n = h
		o = g
		p = dw
		q = d
		goto b
	}
	n4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	n5 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = dx
	hH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hH {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hH + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = ag
	bW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bW {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW + 1
	if bW == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	n6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n7 = m.G9
	n8 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[387])))
	if n6 != n7 {
		goto b5
	}
	n9 = m.Env.PyDict_SetItem(m, d, hI, U)
	a = m.M
	hJ = n9
b6:
	hK = 0
	if hK <= hJ {
		goto b7
	}
	F = 67
	G = h
	H = g
	I = d
	J = hK
	K = U
	goto d
b5:
	oa = m.Env.PyObject_SetItem(m, d, hI, U)
	a = m.M
	hJ = oa
	goto b6
b7:
	hL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hL {
		goto aO
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hM
	if hM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	dy = 69
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		cG = dy
		goto p
	}
	dz = 0
	hN = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[333])))
	oc = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[388])))
	od = m.Env.PyDict_SetItem(m, ah, ob, oc)
	a = m.M
	if od < dz {
		F = dy
		G = h
		H = g
		I = d
		J = dz
		K = ah
		goto d
	}
	bX = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[389])))
	of = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[332])))
	og = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[311])))
	oh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[390])))
	ai = Fn11649(m, bX+895728, oe, of, og, oh)
	a = m.M
	if ai == 0 {
		F = dy
		G = h
		H = g
		I = d
		J = dz
		K = ah
		goto d
	}
	oi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = ah
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bY {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY + 1
	if bY == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	oj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ok = m.G9
	ol = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[391])))
	if oj != ok {
		goto b8
	}
	om = m.Env.PyDict_SetItem(m, d, hO, ai)
	a = m.M
	hP = om
b9:
	hQ = 0
	if hQ <= hP {
		goto ca
	}
	k = 69
	l = ai
	n = h
	o = g
	p = hQ
	q = d
	goto b
b8:
	on = m.Env.PyObject_SetItem(m, d, hO, ai)
	a = m.M
	hP = on
	goto b9
ca:
	hR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hR {
		goto aP
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hS
	if hS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aP:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		hT = 0
		F = 71
		G = h
		H = g
		I = d
		J = hT
		K = hT
		goto d
	}
	dA = 0
	hU = 71
	hV = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[333])))
	op = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[340])))
	oq = m.Env.PyDict_SetItem(m, aj, oo, op)
	a = m.M
	if oq < dA {
		k = hU
		l = aj
		n = h
		o = g
		p = dA
		q = d
		goto b
	}
	bZ = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[392])))
	os = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[332])))
	ot = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[311])))
	ou = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[393])))
	ak = Fn11649(m, bZ+895744, or, os, ot, ou)
	a = m.M
	if ak == 0 {
		k = hU
		l = aj
		n = h
		o = g
		p = dA
		q = d
		goto b
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = aj
	b0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0 + 1
	if b0 == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
O:
	ow = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ox = m.G9
	oy = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[394])))
	if ow != ox {
		goto cb
	}
	oz = m.Env.PyDict_SetItem(m, d, hW, ak)
	a = m.M
	hX = oz
cc:
	hY = 0
	if hY <= hX {
		goto cd
	}
	F = 71
	G = h
	H = g
	I = d
	J = hY
	K = ak
	goto d
cb:
	oA = m.Env.PyObject_SetItem(m, d, hW, ak)
	a = m.M
	hX = oA
	goto cc
cd:
	hZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hZ {
		goto aQ
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h0
	if h0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aQ:
	h1 = 51
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[372])))
	aQ = Fn11650(m, h, oC, g, d)
	a = m.M
	if aQ == 0 {
		cG = h1
		goto p
	}
	oD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	h2 = 0
	h3 = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[311])))
	oF = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[372])))
	oG = m.Env.PyDict_SetItem(m, oE, oF, aQ)
	a = m.M
	if !(h2 <= oG) {
		h4 = 0
		be = h1
		bf = h4
		bg = h
		bh = g
		bi = h2
		bj = d
		bk = h4
		bl = aQ
		goto s
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h7 {
		goto aS
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h8
	if h8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	h9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h9 {
		goto aT
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ia
	if ia != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	ib = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ib {
		goto aU
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ic
	if ic != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aU:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		goto h
	}
	id = 0
	ie = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[311])))
	oI = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[395])))
	oJ = m.Env.PyDict_SetItem(m, oH, oI, a9)
	a = m.M
	if !(id <= oJ) {
		dB = 0
		cJ = 1
		cK = dB
		cL = a9
		cM = dB
		cN = id
		cO = dB
		goto bs
	}
	ig = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ig {
		goto f
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ih
	if ih != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto f
aZ:
	oR = m.Env.PyErr_Occurred(m)
	a = m.M
	if oR != 0 {
		goto f
	}
	oS = m.G1
	oT = m.G3
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	m.Env.PyErr_SetString(m, oU, oS+80999)
	a = m.M
	goto f
a1:
	i0 = 0
	goto a2
}
