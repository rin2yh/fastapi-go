//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p37"
	"unsafe"
)

func Fn349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var mL, b, bB, mM, fe, dj, dk, ff, dl, fg, dm, fh, dn, fi, do, fj int32
	var dp, fk, dq, fl, dr, mN, mO, mP, mQ, fm, mR, mS, mT, mU, fn, mV int32
	var mW, mX, mY, fo, mZ, m0, fp, ca, fq, ba, m1, ds, m2, dt, m3, du int32
	var m4, dv, fr, dw, fs, dx, ft, dy, fu, dz, fv, dA, fw, dB, fx, m5 int32
	var m6, fy, m7, m8, m9, na, fz, nb, nc, nd, ne, fA, nf, ng, fB, cb int32
	var fC, bC, nh, fD, fE, ni, nj, nk, c, D, E, F, dC, S, nl, h int32
	var fF, fG, nm, nn, no, g, fH, np, nq, nr, ns, nt, fI, fJ, fK, bD int32
	var fL, cc, fM, nu, nv, fN, fO, dD, nw, fP, dE, T, ai, nx, ny, fQ int32
	var bb, nz, dF, fR, dG, fS, dH, fT, nA, dI, dJ, fU, fV, nB, nC, nD int32
	var fW, fX, fY, fZ, f0, nE, f1, f2, f3, bE, f4, f5, f6, nF, nG, bF int32
	var bG, f7, f8, dK, dL, f9, ga, aj, aH, cd, ce, gb, aI, gc, gd, ge int32
	var gf, bH, nH, dM, nI, dN, gg, gh, cf, bI, bJ, dO, gi, gj, cg, ch int32
	var e, nJ, nK, gk, dP, dQ, nL, gl, nM, nN, gm, nO, nP, nQ, nR, gn int32
	var gp, dR, d, dS, gq, gr, gs, nS, ci, nT, nU, bc, gt, gu, nV, gv int32
	var gw, gx, nW, gy, nX, nY, bd, bK, gz, gA, dT, dU, gB, gC, cj, aJ int32
	var ak, ck, gD, dV, gE, gF, gG, gH, gI, gJ, gK, nZ, dW, gL, gM, gN int32
	var al, dX, am, dY, f, aK, n0, n1, n2, gO, n3, n4, gP, bL, gQ, gR int32
	var gS, gT, cl, n5, n6, gU, aL, gV, n7, n8, gW, gX, cm, gY, n9, gZ int32
	var cn, g0, g1, bM, oa, ob, oc, od, dZ, g2, g3, g4, oe, of, og, co int32
	var g5, cp, g6, L, cq, oh, d0, cr, d1, g7, oi, oj, g8, g9, bN, bO int32
	var ha, hb, hc, hd, he, U, n, ok, ol, hf, om, hg, on, oo, N, hh int32
	var hi, op, oq, cs, hj, d2, hk, hl, hm, d3, hn, ho, hp, hq, hr, or int32
	var os, hs, ot, ht, hu, hv, hw, aM, hx, hy, ou, ov, d4, d5, hz, hA int32
	var ow, ct, cu, bP, d6, d7, aN, hB, hC, cv, aa, ab, hD, ox, d8, hE int32
	var hF, hG, d9, hH, hI, hJ, oy, hK, hL, hM, aO, aP, aQ, aR, oz, oA int32
	var an, ao, ap, aq, hN, oB, oC, hO, hP, cw, oD, hQ, hR, V, ea, hS int32
	var oE, oF, G, be, W, aS, oG, oH, hT, oI, eb, hU, ec, hV, ed, hW int32
	var ee, hX, ef, hY, oJ, oK, oL, hZ, h0, bf, bg, h1, h2, h3, oM, oN int32
	var bQ, bR, h4, h5, eg, eh, h6, h7, cx, aT, cy, ar, h8, O, h9, ia int32
	var ib, ic, id, ie, oO, oP, ig, cz, ih, oQ, ii, ei, oR, oS, oT, ij int32
	var cA, cB, ik, il, im, in, ej, as, at, au, av, io, oU, oV, ip, iq int32
	var cC, oW, ir, is, it, iu, iv, iw, ix, ek, iy, iz, iA, iB, iC, cD int32
	var iD, X, el, iE, oX, H, Y, bh, oY, oZ, iF, o0, em, iG, en, iH int32
	var eo, iI, ep, iJ, eq, iK, o1, o2, o3, iL, iM, P, bi, iN, iO, o4 int32
	var o5, iP, cE, iQ, o6, o7, o8, iR, cF, er, iS, iT, iU, o9, iV, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, aw, ax, ay int32
	var az, aA, pa, pb, A, cG, cH, B, C, ja, pc, pd, jb, jc, jd, cI int32
	var pe, je, jf, o, es, jg, aU, I, J, pf, pg, jh, ph, et, ji, eu int32
	var jj, ev, jk, cJ, ew, jl, pi, pj, pk, jm, jn, jo, y, jp, pl, pm int32
	var jq, jr, ex, js, pn, jt, ey, ju, jv, bS, po, pp, pq, pr, ez, jw int32
	var jx, jy, ps, pt, pu, cK, jz, eA, jA, eB, jB, jC, jD, Q, jE, jF int32
	var eC, pv, eD, bj, jG, jH, jI, jJ, eE, pw, px, py, jK, jL, aB, jM int32
	var jN, bk, jO, jP, jQ, pz, pA, bl, bT, jR, jS, eF, eG, jT, jU, aC int32
	var aV, cL, cM, jV, bm, jW, jX, jY, jZ, j0, j1, j2, j3, pB, pC, bn int32
	var bU, j4, j5, eH, eI, j6, j7, aD, cN, aW, cO, j8, bV, j9, ka, kb int32
	var kc, kd, ke, kf, eJ, pD, kg, kh, pE, pF, pG, aE, cP, cQ, aF, aG int32
	var ki, pH, pI, kj, kk, kl, cR, pJ, km, kn, Z, eK, aX, ac, ad, pK int32
	var pL, ko, pM, eL, kp, eM, kq, eN, kr, cS, eO, ks, pN, pO, pP, kt int32
	var ku, z, kv, kw, pQ, pR, kx, ky, eP, kz, pS, kA, eQ, kB, kC, bW int32
	var pT, pU, pV, pW, eR, kD, kE, kF, pX, pY, pZ, eS, kG, eT, kH, kI int32
	var eU, eV, kJ, kK, p0, cT, R, kL, kM, eW, p1, eX, bo, bX, kN, kO int32
	var kP, eY, p2, p3, p4, kQ, kR, bp, bq, kS, kT, kU, kV, kW, kX, p5 int32
	var kY, kZ, p6, p7, p8, k0, k1, k2, k3, k4, k5, eZ, e0, e1, e2, e3 int32
	var ae, br, bs, bt, bu, bv, bw, bx, by, k6, bz, bA, k7, k8, k9, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, la, lb, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, lc, ld, le, lf, lg, lh, fc, li, lj, lk, ll, lm, ln, lo int32
	var lp, cU, cV, bY, lq, lr, ls, fd, p9, lt, lu, qa, qb, qc, lv, lw int32
	var af, ag, ah, lx, ly, lz, lA, lB, lC, cW, a7, a8, a9, lD, lE, lF int32
	var lG, lH, lI, bZ, p, q, l, i, r, s, t, j, u, v, k, w int32
	var x, cX, lJ, lK, cY, lL, lM, lN, lO, lP, lQ, lR, lS, lT, b0, b1 int32
	var b2, K, b3, b4, b5, b6, cZ, b7, lU, lV, lW, lX, lY, lZ, l4, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, md, c0, me, mf, c1, mg, mh, c2, mi int32
	var mj, c3, mk, ml, c4, mm, mn, c5, mo, mp, c6, mq, mr, c7, ms, mt int32
	var c8, c9, qd, qe, qf, da, mu, mv, db, mw, mx, dc, my, mz, dd, mA int32
	var mB, de, mC, mD, df, mE, mF, dg, mG, mH, dh, mI, mJ, mK, b8, b9 int32
	var di, qg, qh, qi, qj int64
	_, _, _, _, _, _, _, _, _, _, _, _ = nh, nk, od, og, pr, pu, pG, pW, pZ, p8, qc, qf
	mL = m.G0
	b = mL - 304
	m.G0 = b
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = di
	bB = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mM
	qg = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qj
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto aB
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dj < 0 {
		goto v
	}
	if dj == 0 {
		goto aB
	}
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 7:
		goto bY
	default:
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bC + 12296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC + 26280
	nh = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto b0
	}
	fD = bC + 7019
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fD
	if l2 < 4 {
		goto b2
	}
	fE = 7
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fE
	ni = m.G26
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, bC+98397, b)
	a = m.M
l:
	db = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if db == 0 {
		goto w
	}
	mw = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mw {
		goto w
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mx
	if mx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
w:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dc == 0 {
		goto x
	}
	my = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < my {
		goto x
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = mz
	if mz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
x:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dd == 0 {
		goto y
	}
	mA = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mA {
		goto y
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mB
	if mB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
y:
	de = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if de == 0 {
		goto z
	}
	mC = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < mC {
		goto z
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = mD
	if mD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
z:
	df = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if df == 0 {
		goto A
	}
	mE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < mE {
		goto A
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = mF
	if mF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
A:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dg == 0 {
		goto B
	}
	mG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mG {
		goto B
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mH
	if mH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
B:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dh == 0 {
		goto C
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mI {
		goto C
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mJ
	if mJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
C:
	mK = m.G1
	Fn268(m, mK+12246, 242, mK+874)
	a = m.M
	b8 = 0
	b9 = b
m:
	m.G0 = b9 + 304
	return b8
v:
	da = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if da == 0 {
		goto l
	}
	mu = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < mu {
		goto l
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mv
	if mv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 4
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c9 + 12296
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c9 + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c9 + 26280
	qd = m.G26
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_Format(m, qe, c9+98397, b+176)
	a = m.M
	goto v
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+280))
	E = *(*int32)(unsafe.Add(a, uint32(b)+276))
	F = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	S = *(*int32)(unsafe.Add(a, uint32(b)+260))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+256))
	h = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fF {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fF + 1
b4:
	fG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fG {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fG + 1
b5:
	nm = m.G5
	nn = m.G33
	no = m.G34
	if S == nm {
		goto b6
	}
	g = nn
b7:
	fH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fH {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fH + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	np = m.G5
	if S == np {
		e = h
		goto D
	}
	nq = m.G33
	if h == nq {
		goto aJ
	}
	nr = m.G34
	if h == nr {
		goto aJ
	}
	ns = m.G5
	if h != ns {
		goto b9
	}
aJ:
	nt = m.G33
	fK = base.B2i32(h == nt)
ca:
	if fK == 0 {
		e = h
		goto D
	}
	bD = 0
	fL = m.Env.PyList_New(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fL
	cc = 247
	if fL == bD {
		a7 = h
		a8 = bD
		a9 = cc
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nu = m.G22
	if fM == nu {
		goto cb
	}
	nv = m.G16
	if fM != nv {
		goto cc
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h
	fN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fN {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fN + 1
cd:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fO
	dE = fO
ce:
	T = 0
cf:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dE != 0 {
		goto cg
	}
	nx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ny = m.G22
	fQ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if nx != ny {
		goto ch
	}
	if fQ <= bb {
		goto o
	}
	nz = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(nz+bb<<2)))
	fR = *(*int32)(unsafe.Add(a, uint32(dF)))
	if fR < 1073741824 {
		dH = dF
		fT = fR
		goto aK
	}
	dI = dF
	dJ = bb
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dJ + 1
	bE = dI
ci:
	if T == 0 {
		goto E
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f4 {
		goto E
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f5
	if f5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f6 + 1
cj:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G32
	if nF == nG {
		goto ck
	}
	aj = 0
	aH = c
	cd = -2147483646
	ce = b + 212
F:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aj
	gb = 0
	aI = Fn270(m, aH, ce, cd, gb)
	a = m.M
	if aj == gb {
		goto G
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gc {
		goto G
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gd
	if gd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	ge = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ge {
		goto aM
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gf
	if gf != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aM:
	if aI != 0 {
		goto cl
	}
	bI = bE
	bJ = 0
aN:
	dO = 0
	gi = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gi {
		cg = bJ
		ch = dO
		goto H
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gj
	if gj != 0 {
		cg = bJ
		ch = dO
		goto H
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	cg = bJ
	ch = dO
H:
	lE = cg
	lF = 0
	lG = h
	lH = ch
	lI = cc
cm:
	bZ = 0
	p = bZ
	q = bZ
	l = b
	i = lE
	r = bZ
	s = bZ
	t = F
	j = lF
	u = lG
	v = g
	k = lH
	w = lI
	x = bZ
a:
	cX = *(*int32)(unsafe.Add(a, uint32(l)+300))
	if cX == 0 {
		goto I
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lJ {
		goto I
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lK
	if lK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(l)+296))
	if cY == 0 {
		goto J
	}
	lL = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lL {
		goto J
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = lM
	if lM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
J:
	if i == 0 {
		goto K
	}
	lN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lN {
		goto K
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lO
	if lO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	lP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lP {
		goto L
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lQ
	if lQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if k == 0 {
		goto M
	}
	lR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lR {
		goto M
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lS
	if lS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	lT = m.G1
	Fn268(m, lT+12246, w, lT+874)
	a = m.M
	b0 = 0
	b1 = p
	b2 = q
	K = l
	b3 = r
	b4 = s
	b5 = t
	b6 = u
	cZ = v
	b7 = x
cn:
	lU = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lU {
		goto aO
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lV
	if lV != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aO:
	if b1 == 0 {
		goto N
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lW {
		goto N
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = lX
	if lX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
N:
	if b7 == 0 {
		goto O
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lY {
		goto O
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lZ
	if lZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
O:
	if b4 == 0 {
		goto P
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < l4 {
		goto P
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = l5
	if l5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
P:
	if b3 == 0 {
		goto Q
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < l6 {
		goto Q
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = l7
	if l7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
Q:
	if b2 == 0 {
		goto R
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < l8 {
		goto R
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = l9
	if l9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
R:
	if b6 == 0 {
		goto S
	}
	ma = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ma {
		goto S
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = mb
	if mb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
S:
	if b5 == 0 {
		goto T
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < mc {
		goto T
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = md
	if md != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
T:
	c0 = *(*int32)(unsafe.Add(a, uint32(K)+256))
	if c0 == 0 {
		goto U
	}
	me = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < me {
		goto U
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = mf
	if mf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(K)+260))
	if c1 == 0 {
		goto V
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mg {
		goto V
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = mh
	if mh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
V:
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+264))
	if c2 == 0 {
		goto W
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < mi {
		goto W
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = mj
	if mj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
W:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)+268))
	if c3 == 0 {
		goto X
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mk {
		goto X
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ml
	if ml != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
X:
	c4 = *(*int32)(unsafe.Add(a, uint32(K)+272))
	if c4 == 0 {
		goto Y
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < mm {
		goto Y
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = mn
	if mn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
Y:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)+276))
	if c5 == 0 {
		goto Z
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mo {
		goto Z
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = mp
	if mp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
Z:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+280))
	if c6 == 0 {
		goto aa
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < mq {
		goto aa
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = mr
	if mr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aa:
	c7 = *(*int32)(unsafe.Add(a, uint32(K)+284))
	if c7 == 0 {
		b8 = b0
		b9 = K
		goto m
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ms {
		b8 = b0
		b9 = K
		goto m
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mt
	if mt != 0 {
		b8 = b0
		b9 = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	b8 = b0
	b9 = K
	goto m
aB:
	switch l2 + -4 {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto co
	default:
		goto bZ
	}
aC:
	dr = 0
	mN = m.G1
	mO = Fn316(m, l3, l1+l2<<2, b+208, dr, b+256, l2, dj, mN+12296, dr)
	a = m.M
	if mO < dr {
		goto v
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if mP != 0 {
		goto cp
	}
	mQ = m.G5
	fm = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < fm {
		goto cq
	}
	mR = m.G5
	*(*int32)(unsafe.Add(a, uint32(mR))) = fm + 1
cq:
	mS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mS
cp:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if mT != 0 {
		goto cr
	}
	mU = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < fn {
		goto cs
	}
	mV = m.G5
	*(*int32)(unsafe.Add(a, uint32(mV))) = fn + 1
cs:
	mW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mW
cr:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if mX != 0 {
		goto ct
	}
	mY = m.G5
	fo = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < fo {
		goto cu
	}
	mZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(mZ))) = fo + 1
cu:
	m0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = m0
ct:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if fp != 0 {
		ba = fp
		goto cv
	}
	ca = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fq {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fq + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ca
	ba = ca
cv:
	if 3 < uint32(l2) {
		c = ba
		goto c
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b+256+l2<<2)))
	if m1 != 0 {
		goto cx
	}
	c8 = l2
	goto n
aD:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	fl = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < fl {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = fl + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dq
	goto aC
aE:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fk {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = fk + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dp
	goto aD
aF:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fj {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fj + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = do
	goto aE
aG:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < fi {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = fi + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dn
	goto aF
aH:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < fh {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = fh + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dm
	goto aG
aI:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fg = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < fg {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = fg + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dl
	goto aH
bY:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ff = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ff {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = ff + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dk
	goto aI
cx:
	ds = l2 + 1
	if ds == 4 {
		c = ba
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(b+256+ds<<2)))
	if m2 == 0 {
		c8 = ds
		goto n
	}
	dt = l2 + 2
	if dt == 4 {
		c = ba
		goto c
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b+256+dt<<2)))
	if m3 == 0 {
		c8 = dt
		goto n
	}
	du = l2 + 3
	if du == 4 {
		c = ba
		goto c
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(b+256+du<<2)))
	if m4 == 0 {
		c8 = du
		goto n
	}
	c = ba
	goto c
aP:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < fu {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = fu + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < fv {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = fv + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < fw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = fw + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	fx = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fx {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fx + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dB
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if m5 != 0 {
		goto cJ
	}
	m6 = m.G5
	fy = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < fy {
		goto cK
	}
	m7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m7))) = fy + 1
cK:
	m8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = m8
cJ:
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if m9 != 0 {
		goto cL
	}
	na = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < fz {
		goto cM
	}
	nb = m.G5
	*(*int32)(unsafe.Add(a, uint32(nb))) = fz + 1
cM:
	nc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = nc
cL:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if nd != 0 {
		goto cN
	}
	ne = m.G5
	fA = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < fA {
		goto cO
	}
	nf = m.G5
	*(*int32)(unsafe.Add(a, uint32(nf))) = fA + 1
cO:
	ng = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ng
cN:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if fB != 0 {
		c = fB
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fC {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fC + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cb
	c = cb
	goto c
aQ:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ft {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = ft + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dx
	goto aP
aR:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < fs {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = fs + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dw
	goto aQ
co:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < fr {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = fr + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dv
	goto aR
b0:
	fD = bC + 7679
	goto b1
b2:
	fE = 4
	goto b3
b6:
	g = no
	goto b7
d:
	lD = 0
	lE = lD
	lF = lD
	lG = a7
	lH = a8
	lI = a9
	goto cm
D:
	nJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nK = m.G16
	if nJ != nK {
		goto cT
	}
	gk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gk {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gk + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	dQ = e
cV:
	nL = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(nL)+64))
	if gl == 0 {
		goto cW
	}
	nM = m.G1
	nN = m.Env.Py_EnterRecursiveCall(m, nM+12836)
	a = m.M
	if nN != 0 {
		goto aS
	}
	gm = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, dC, dQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gm != 0 {
		d = gm
		goto aT
	}
	nO = m.Env.PyErr_Occurred(m)
	a = m.M
	if nO != 0 {
		goto aS
	}
	nP = m.G1
	nQ = m.G28
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	m.Env.PyErr_SetString(m, nR, nP+47128)
	a = m.M
aS:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gn
	a7 = e
	a8 = gn
	a9 = 248
	goto d
b9:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fI <= fJ {
		fK = fJ
		goto ca
	}
	a7 = h
	a8 = fI
	a9 = 246
	goto d
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = -1
	dD = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dD
	if dD == 0 {
		a7 = h
		a8 = bD
		a9 = cc
		goto d
	}
	nw = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(nw)+112))
	if fP == 0 {
		a7 = h
		a8 = bD
		a9 = cc
		goto d
	}
	dE = fP
	goto ce
cX:
	bI = bE
	bJ = aI
	goto aN
cY:
	f3 = 0
	if T != 0 {
		bI = T
		bJ = f3
		goto aN
	}
	cg = f3
	ch = 0
	goto H
o:
	fW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fW {
		goto aU
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fX
	if fX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fY
	if T == fY {
		goto ab
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fZ {
		goto ab
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f0
	if f0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ab:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	f1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f1 {
		goto aV
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f2
	if f2 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aV:
	e = nE
	goto D
cg:
	fU = m.T0[dE].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	if fU != 0 {
		bE = fU
		goto ci
	}
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto o
	}
	nB = m.G37
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = Fn332(m, fV, nC)
	a = m.M
	if nD == 0 {
		goto cY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aK:
	*(*int32)(unsafe.Add(a, uint32(dH))) = fT + 1
	nA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dI = dH
	dJ = nA
	goto aL
ch:
	if fQ <= bb {
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ai+bb<<2+16)))
	fS = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < fS {
		dI = dG
		dJ = bb
		goto aL
	}
	dH = dG
	fT = fS
	goto aK
ck:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f7 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f7 + 1
cZ:
	f8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f8 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = f8 + 1
c0:
	dK = 3
	dL = b + 208
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f9 {
		aj = bG
		aH = bF
		cd = dK
		ce = dL
		goto F
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ga
	if ga != 0 {
		aj = bG
		aH = bF
		cd = dK
		ce = dL
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = bG
	aH = bF
	cd = dK
	ce = dL
	goto F
cl:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+300))
	nH = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if nH <= dM {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = dM + 1
	nI = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	*(*int32)(unsafe.Add(a, uint32(nI+dM<<2))) = aI
	cf = 0
ac:
	if cf == 0 {
		T = bE
		goto cf
	}
	goto cX
c1:
	dN = m.Env.PyList_Append(m, bH, aI)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gg {
		cf = dN
		goto ac
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gh
	if gh != 0 {
		cf = dN
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	cf = dN
	goto ac
cT:
	dP = m.Env.PySequence_Tuple(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dP
	if dP != 0 {
		dQ = dP
		goto cV
	}
	a7 = e
	a8 = 0
	a9 = 248
	goto d
aT:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	gq = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < gq {
		goto aW
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = gr
	if gr != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
aW:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gs
	nS = m.G5
	if S == nS {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nl
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ci
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[5])))
	bc = Fn270(m, nU, b+212, -2147483647, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bc
	gt = 250
	if bc == ci {
		lv = F
		lw = gt
		goto aX
	}
	gu = 0
	nV = m.Env.PyObject_SetItem(m, S, bc, d)
	a = m.M
	if nV < gu {
		af = F
		ag = gu
		ah = gt
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gv {
		goto aY
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gw
	if gw != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aY:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gx
	nW = m.G5
	if F == nW {
		goto c3
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gy + 1
c4:
	nX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nY = m.G32
	if nX == nY {
		goto c5
	}
	cj = b + 212
	aJ = c
	ak = 0
	ck = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ak
	gD = 0
	dV = Fn270(m, aJ, cj, ck, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dV
	if ak == gD {
		goto ae
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gE {
		goto ae
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gF
	if gF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ae:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gH {
		goto aZ
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gI
	if gI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aZ:
	if dV != 0 {
		goto c6
	}
	af = F
	ag = gG
	ah = 254
b:
	lx = 0
	ly = lx
	lz = af
	lA = lx
	lB = ag
	lC = ah
c7:
	cW = 0
	p = d
	q = cW
	l = b
	i = ly
	r = cW
	s = cW
	t = lz
	j = lA
	u = e
	v = g
	k = lB
	w = lC
	x = cW
	goto a
cW:
	gp = 0
	dR = m.Env.PyObject_Call(m, dC, dQ, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dR
	if dR != 0 {
		d = dR
		goto aT
	}
	a7 = e
	a8 = gp
	a9 = 248
	goto d
aX:
	af = lv
	ag = 0
	ah = lw
	goto b
a0:
	lr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lr {
		goto a1
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ls
	if ls != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a1:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fd
	p9 = Fn338(m)
	a = m.M
	if p9 != 0 {
		af = f
		ag = fd
		ah = cq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lq
	lt = m.G1
	if cr != 0 {
		goto c8
	}
	lu = 26280
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lt + lu
	qa = m.G39
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = m.Env.PyErr_Format(m, qb, lt+49410, b+160)
	a = m.M
	af = f
	ag = fd
	ah = cq
	goto b
p:
	bY = 0
	p = d
	q = bY
	l = b
	i = bY
	r = bY
	s = bY
	t = U
	j = bY
	u = e
	v = g
	k = cU
	w = cV
	x = n
	goto a
a2:
	p = d
	q = li
	l = b
	i = lj
	r = lk
	s = ll
	t = lm
	j = 0
	u = e
	v = g
	k = ln
	w = lo
	x = lp
	goto a
a3:
	fc = 0
	p = d
	q = lc
	l = b
	i = fc
	r = ld
	s = le
	t = lf
	j = fc
	u = e
	v = g
	k = fc
	w = lg
	x = lh
	goto a
e:
	p = d
	q = aY
	l = b
	i = a1
	r = aZ
	s = a0
	t = a2
	j = a3
	u = e
	v = g
	k = a4
	w = a5
	x = a6
	goto a
a4:
	lb = 0
	aY = A
	aZ = I
	a0 = J
	a1 = o
	a2 = B
	a3 = lb
	a4 = lb
	a5 = 278
	a6 = C
	goto e
af:
	la = 0
	aY = e5
	aZ = e6
	a0 = e7
	a1 = e8
	a2 = e9
	a3 = la
	a4 = la
	a5 = fa
	a6 = fb
	goto e
ag:
	aY = A
	aZ = I
	a0 = J
	a1 = o
	a2 = B
	a3 = e4
	a4 = bj
	a5 = jD
	a6 = C
	goto e
a5:
	p = d
	q = aE
	l = b
	i = Z
	r = ac
	s = ad
	t = aF
	j = k7
	u = e
	v = g
	k = k8
	w = k9
	x = aG
	goto a
f:
	k7 = 0
	k8 = bz
	k9 = bA
	goto a5
a6:
	bz = 0
	bA = 283
	goto f
g:
	k6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < k6 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = k6 + 1
da:
	b0 = ae
	b1 = ae
	b2 = br
	K = bs
	b3 = bx
	b4 = bu
	b5 = bt
	b6 = bv
	cZ = bw
	b7 = by
	goto cn
ah:
	ae = d
	br = eZ
	bs = b
	bt = e2
	bu = e1
	bv = e
	bw = g
	bx = e0
	by = e3
	goto g
a7:
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
	eZ = k0
	e0 = k1
	e1 = k2
	e2 = k4
	e3 = k5
	goto ah
a8:
	ki = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pH = m.G22
	if ki == pH {
		goto db
	}
	pI = m.G16
	if ki != pI {
		goto dc
	}
db:
	kj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kj {
		kk = 0
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = kj + 1
	kk = 0
dd:
	kn = kk
	Z = D
	eK = 0
de:
	aX = kn
	ac = cP
	ad = cQ
df:
	if eK != 0 {
		goto dg
	}
	pK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	pL = m.G22
	ko = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if pK != pL {
		goto dh
	}
	if ko <= aX {
		goto q
	}
	pM = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(pM+aX<<2)))
	kp = *(*int32)(unsafe.Add(a, uint32(eL)))
	if kp < 1073741824 {
		eN = eL
		kr = kp
		goto a9
	}
	cS = eL
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cS
	z = cS
	kv = aX + 1
di:
	kw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pQ = m.G16
	if kw == pQ {
		goto dj
	}
	pR = m.G22
	if kw != pR {
		goto dk
	}
	kx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if kx != 2 {
		bW = kx
		goto bb
	}
	ky = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < kz {
		kA = ky
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = kz + 1
	pS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	kA = pS
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if kB <= 1073741823 {
		kI = kB
		eU = eQ
		goto bc
	}
	eV = eQ
bd:
	kJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kJ {
		goto be
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kK
	if kK != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bp = eV
	bq = p0
ai:
	if ad == 0 {
		goto aj
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kS {
		goto aj
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kT
	if kT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kU
	if ac == kU {
		goto ak
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kV {
		goto ak
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kW
	if kW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	kX = 0
	p5 = m.Env.PyObject_SetItem(m, d, bq, bp)
	a = m.M
	if kX <= p5 {
		aX = kv
		ac = bp
		ad = bq
		goto df
	}
	aY = aE
	aZ = bp
	a0 = bq
	a1 = Z
	a2 = aF
	a3 = 0
	a4 = kX
	a5 = 284
	a6 = aG
	goto e
bf:
	ja = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pc = m.G22
	if ja == pc {
		goto dm
	}
	pd = m.G16
	if ja != pd {
		goto dn
	}
dm:
	jb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jb {
		jc = 0
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = jb + 1
	jc = 0
do:
	jf = jc
	o = D
	es = 0
dp:
	jg = b + 212
	aU = jf
	I = cG
	J = cH
dq:
	if es != 0 {
		goto dr
	}
	pf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pg = m.G22
	jh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if pf != pg {
		goto ds
	}
	if jh <= aU {
		goto r
	}
	ph = *(*int32)(unsafe.Add(a, uint32(o)+12))
	et = *(*int32)(unsafe.Add(a, uint32(ph+aU<<2)))
	ji = *(*int32)(unsafe.Add(a, uint32(et)))
	if ji < 1073741824 {
		ev = et
		jk = ji
		goto bg
	}
	cJ = et
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cJ
	jo = aU + 1
	y = cJ
dt:
	jp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	pl = m.G16
	if jp == pl {
		goto du
	}
	pm = m.G22
	if jp != pm {
		goto dv
	}
	jq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if jq != 2 {
		bS = jq
		goto bi
	}
	jr = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < js {
		jt = jr
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = js + 1
	pn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jt = pn
dw:
	ey = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ju {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ju + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ey
	eB = ex
bj:
	jB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jB {
		goto bk
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jC
	if jC != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	aB = eB
al:
	if J == 0 {
		goto am
	}
	jM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jM {
		goto am
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jN
	if jN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if I == 0 {
		goto an
	}
	jO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jO {
		goto an
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jP
	if jP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jQ {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jQ + 1
dy:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pA = m.G32
	if pz == pA {
		goto dz
	}
	aC = 0
	aV = c
	cL = -2147483646
	cM = jg
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aC
	jV = 0
	bm = Fn270(m, aV, cM, cL, jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bm
	if aC == jV {
		goto ap
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jW {
		goto ap
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jX
	if jX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jY {
		goto bl
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jZ
	if jZ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bl:
	if bm != 0 {
		goto dA
	}
	j0 = 0
	p = d
	q = A
	l = b
	i = o
	r = bk
	s = aB
	t = B
	j = j0
	u = e
	v = g
	k = j0
	w = 279
	x = C
	goto a
h:
	pa = m.G5
	if D == pa {
		eZ = aw
		e0 = ax
		e1 = ay
		e2 = az
		e3 = aA
		goto ah
	}
	pb = m.G5
	if S == pb {
		aE = aw
		cP = ax
		cQ = ay
		aF = az
		aG = aA
		goto a8
	}
	A = aw
	cG = ax
	cH = ay
	B = az
	C = aA
	goto bf
bm:
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
	aw = i4
	ax = i6
	ay = i7
	az = i8
	aA = i9
	goto h
bn:
	p = d
	q = iW
	l = b
	i = iX
	r = iY
	s = iZ
	t = i0
	j = 0
	u = e
	v = g
	k = i1
	w = i2
	x = i3
	goto a
bo:
	oX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	H = 0
	Y = iE
	bh = oX
i:
	if el != 0 {
		goto dB
	}
	oY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	oZ = m.G22
	iF = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if oY != oZ {
		goto dC
	}
	if iF <= Y {
		goto bp
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	em = *(*int32)(unsafe.Add(a, uint32(o0+Y<<2)))
	iG = *(*int32)(unsafe.Add(a, uint32(em)))
	if iG < 1073741824 {
		eo = em
		iI = iG
		goto bq
	}
	ep = em
br:
	P = ep
	bi = Y + 1
dD:
	if H == 0 {
		goto aq
	}
	iN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iN {
		goto aq
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iO
	if iO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	o4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o5 = m.G22
	if o4 != o5 {
		goto dE
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iP <= cE {
		goto bs
	}
	if cE <= iP>>1 {
		goto bs
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iQ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = iQ + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cE + 1
	o6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(o6+cE<<2))) = P
	H = P
	Y = bi
	bh = 0
	goto i
bt:
	X = E
	el = 0
	iE = iD
	goto bo
bu:
	cD = 0
	p = d
	q = cD
	l = b
	i = cD
	r = iy
	s = iz
	t = iA
	j = cD
	u = e
	v = g
	k = cD
	w = iB
	x = iC
	goto a
bv:
	ek = 0
	p = d
	q = ek
	l = b
	i = is
	r = it
	s = iu
	t = iv
	j = ek
	u = e
	v = g
	k = ek
	w = iw
	x = ix
	goto a
bw:
	io = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oU = m.G22
	if io == oU {
		goto dG
	}
	oV = m.G16
	if io != oV {
		goto dH
	}
dG:
	ip = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ip {
		iD = 0
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ip + 1
	iD = 0
	goto bt
bx:
	hN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oB = m.G22
	if hN == oB {
		goto dI
	}
	oC = m.G16
	if hN != oC {
		goto dJ
	}
dI:
	hO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hO {
		hR = 0
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hO + 1
	hR = 0
dK:
	V = E
	ea = 0
	hS = hR
dL:
	oE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	G = 0
	be = oF
	W = hS
	aS = oE
j:
	if ea != 0 {
		goto dM
	}
	oG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	oH = m.G22
	hT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if oG != oH {
		goto dN
	}
	if hT <= W {
		goto by
	}
	oI = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(oI+W<<2)))
	hU = *(*int32)(unsafe.Add(a, uint32(eb)))
	if hU < 1073741824 {
		ed = eb
		hW = hU
		goto bz
	}
	ee = eb
bA:
	bf = ee
	bg = W + 1
dO:
	if G == 0 {
		goto ar
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < h1 {
		goto ar
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = h2
	if h2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	h3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h3 + 1
dP:
	oM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oN = m.G32
	if oM == oN {
		goto dQ
	}
	cx = -2147483646
	aT = c
	cy = b + 212
	ar = 0
as:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ar
	h8 = 0
	O = Fn270(m, aT, cy, cx, h8)
	a = m.M
	if ar == h8 {
		goto at
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h9 {
		goto at
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ia
	if ia != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	ib = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ib {
		goto bB
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ic
	if ic != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bB:
	if O != 0 {
		goto dR
	}
	im = bf
	in = 271
dS:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ej
	iW = im
	iX = V
	iY = an
	iZ = ao
	i0 = ap
	i1 = ej
	i2 = in
	i3 = aq
	goto bn
bC:
	aK = 0
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[6])))
	n2 = m.Env.PyObject_HasAttrWithError(m, d, n1)
	a = m.M
	switch n2 + 1 {
	case 0:
		p = d
		q = aK
		l = b
		i = aK
		r = aK
		s = aK
		t = f
		j = aK
		u = e
		v = g
		k = aK
		w = 255
		x = aK
		goto a
	case 1:
		goto dT
	default:
	}
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gO {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gO + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	gP = 0
	bL = m.Env.PyObject_VectorcallMethod(m, n4, b+208, int32(-2147483646), gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bL
	gQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gQ {
		goto bD
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gR
	if gR != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bD:
	if bL != 0 {
		goto dV
	}
	af = f
	ag = gP
	ah = 256
	goto b
dW:
	am = 0
	dY = m.G5
	if D == dY {
		ae = d
		br = am
		bs = b
		bt = dY
		bu = am
		bv = e
		bw = g
		bx = am
		by = am
		goto g
	}
	aE = am
	cP = am
	cQ = am
	aF = dY
	aG = am
	goto a8
c3:
	gM = 0
	gN = m.G5
	if E != gN {
		an = gx
		ao = gM
		ap = gN
		aq = gM
		goto bx
	}
	al = 0
	dX = m.G5
	if D == dX {
		ae = d
		br = al
		bs = b
		bt = dX
		bu = al
		bv = e
		bw = g
		bx = al
		by = al
		goto g
	}
	A = al
	cG = al
	cH = al
	B = dX
	C = al
	goto bf
c2:
	nZ = m.G5
	if F != nZ {
		f = F
		goto bC
	}
	dW = 0
	gL = m.G5
	if E == gL {
		goto dW
	}
	as = dW
	at = dW
	au = gL
	av = dW
	goto bw
c5:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bd
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gz {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gz + 1
dX:
	gA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gA {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = gA + 1
dY:
	dT = 3
	dU = b + 208
	gB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gB {
		cj = dU
		aJ = bK
		ak = bd
		ck = dT
		goto ad
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gC
	if gC != 0 {
		cj = dU
		aJ = bK
		ak = bd
		ck = dT
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cj = dU
	aJ = bK
	ak = bd
	ck = dT
	goto ad
c6:
	gJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gJ {
		goto bE
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gK
	if gK != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	f = dV
	goto bC
k:
	oz = m.G5
	if E != oz {
		goto dZ
	}
	aw = 0
	ax = aO
	ay = aP
	az = aQ
	aA = aR
	goto h
dT:
	n5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5)+87)))
	if n6&4 == 0 {
		goto d0
	}
	gU = m.Env.PyObject_Size(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gU
	aL = 0
	switch gU + 1 {
	case 0:
		p = d
		q = aL
		l = b
		i = aL
		r = aL
		s = aL
		t = f
		j = aL
		u = e
		v = g
		k = aL
		w = 258
		x = aL
		goto a
	default:
	case 3:
		goto d1
	}
d0:
	hc = m.G5
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < hd {
		U = f
		n = hc
		goto bF
	}
	he = m.G5
	*(*int32)(unsafe.Add(a, uint32(he))) = hd + 1
	U = f
	n = he
bF:
	ok = m.G5
	if U == ok {
		goto s
	}
	ol = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[7])))
	om = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if hg == 0 {
		goto d2
	}
	on = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, d, hf)
	a = m.M
	N = on
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = N
	hh = 263
	if N != 0 {
		goto d4
	}
	cU = 0
	cV = hh
	goto p
dV:
	gS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gS {
		goto bG
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gT
	if gT != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bG:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cl
	aO = cl
	aP = cl
	aQ = f
	aR = cl
	goto k
d1:
	gV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n7 = m.G16
	if gV == n7 {
		goto d5
	}
	n8 = m.G22
	if gV != n8 {
		goto d6
	}
	gW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gW != 2 {
		bM = gW
		goto bH
	}
	gX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gY {
		gZ = gX
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gY + 1
	n9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gZ = n9
d7:
	cn = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g0 {
		bN = cm
		bO = cn
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = g0 + 1
	bN = cm
	bO = cn
t:
	ha = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ha {
		goto bI
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hb
	if hb != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	U = bN
	n = bO
	goto bF
d6:
	L = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = L
	cq = 259
	if L == 0 {
		lv = f
		lw = cq
		goto aX
	}
	oh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(oh)+112))
	cr = m.T0[d0].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cr
	if cr != 0 {
		goto d8
	}
	lq = 0
	goto a0
d9:
	co = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < g5 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = g5 + 1
ea:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < g6 {
		bN = co
		bO = cp
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = g6 + 1
	bN = co
	bO = cp
	goto t
bH:
	if bM < 3 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	oa = m.G1
	ob = m.G39
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = m.Env.PyErr_Format(m, oc, oa+98481, b+128)
	a = m.M
	af = f
	ag = 0
	ah = 259
	goto b
d5:
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g1 == 2 {
		goto d9
	}
	bM = g1
	goto bH
eb:
	dZ = 0
	g2 = 259
	if bM < dZ {
		af = f
		ag = dZ
		ah = g2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM
	g3 = m.G1
	if bM == 1 {
		goto ec
	}
	g4 = 26280
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g3 + g4
	oe = m.G39
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = m.Env.PyErr_Format(m, of, g3+49410, b+144)
	a = m.M
	af = f
	ag = dZ
	ah = g2
	goto b
ec:
	g4 = 99017
	goto ed
d8:
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if d1 == 0 {
		lq = 1
		goto a0
	}
	g7 = 0
	oi = m.T0[d0].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	oj = Fn337(m, oi)
	a = m.M
	if !(g7 <= oj) {
		ly = d1
		lz = f
		lA = 0
		lB = g7
		lC = cq
		goto c7
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g8 {
		goto bJ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g9
	if g9 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	bN = cr
	bO = d1
	goto t
s:
	hp = m.G5
	if n != hp {
		goto ee
	}
	hq = 0
	aO = hq
	aP = hq
	aQ = U
	aR = hp
	goto k
d2:
	oo = m.Env.PyObject_GetAttr(m, d, hf)
	a = m.M
	N = oo
	goto d3
d4:
	hi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hi {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hi + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = U
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = N
	cs = m.Env.PyObject_VectorcallMethod(m, oq, b+208, int32(-2147483646), int32(0))
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(N)))
	if hj < 1073741824 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
au:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d3
	if cs == d3 {
		cU = d3
		cV = hh
		goto p
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hn {
		goto s
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ho
	if ho != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	goto s
eg:
	d2 = hj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d2
	if d2 == 0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	hl = d2
ei:
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hm
	if hm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto au
eh:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	hk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hk {
		goto au
	}
	hl = hk
	goto ei
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	hr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	or = m.G23
	os = m.G1
	if hr == or {
		goto ej
	}
	hs = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[9])))
	ot = m.G18
	if hr != ot {
		goto ek
	}
ej:
	ht = m.Env.PyDict_Size(m, n)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(n)))
	if hu <= 1073741823 {
		goto el
	}
	bP = n
	d6 = 1
	d7 = ht
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bP
	if bP != 0 {
		aN = bP
		hB = d6
		hC = d7
		goto bL
	}
	cU = 0
	cV = 265
	goto p
bL:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cv
	aa = cv
	ab = cv
em:
	hD = 0
	ox = Fn343(m, aN, hC, b+292, b+300, b+296, hB)
	a = m.M
	switch ox + 1 {
	case 0:
		p = d
		q = hD
		l = b
		i = aN
		r = aa
		s = ab
		t = U
		j = hD
		u = e
		v = g
		k = cv
		w = 265
		x = n
		goto a
	case 1:
		goto en
	default:
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ab == 0 {
		goto av
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hE {
		goto av
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hF
	if hF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
av:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hG
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aa == hG {
		goto aw
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hH {
		goto aw
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hI
	if hI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hJ
	oy = m.Env.PyObject_SetAttr(m, d, d8, d9)
	a = m.M
	if oy != -1 {
		aa = d9
		ab = d8
		goto em
	}
	hK = 0
	p = d
	q = hK
	l = b
	i = aN
	r = d9
	s = d8
	t = U
	j = hJ
	u = e
	v = g
	k = hK
	w = 266
	x = n
	goto a
bM:
	aN = aM
	hB = hw
	hC = 0
	goto bL
ek:
	if hs == 0 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	hw = 0
	aM = m.Env.PyObject_VectorcallMethod(m, hs, b+208, int32(-2147483647), hw)
	a = m.M
	if aM != 0 {
		goto ep
	}
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hx
	cU = hx
	cV = 265
	goto p
el:
	hv = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = hu + hv
	bP = n
	d6 = hv
	d7 = ht
	goto bK
u:
	bP = ct
	d6 = 0
	d7 = cu
	goto bK
eo:
	ow = m.Env.PyObject_GetIter(m, n)
	a = m.M
	ct = ow
	cu = 0
	goto u
ep:
	hy = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ou = m.G16
	if hy == ou {
		goto bM
	}
	ov = m.G22
	if hy == ov {
		goto bM
	}
	d4 = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	d5 = 0
	hz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hz {
		ct = d4
		cu = d5
		goto u
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hA
	if hA != 0 {
		ct = d4
		cu = d5
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ct = d4
	cu = d5
	goto u
en:
	hL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hL {
		aO = aa
		aP = ab
		aQ = U
		aR = n
		goto k
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hM
	if hM != 0 {
		aO = aa
		aP = ab
		aQ = U
		aR = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aO = aa
	aP = ab
	aQ = U
	aR = n
	goto k
dZ:
	oA = m.G5
	if S == oA {
		as = aO
		at = aP
		au = aQ
		av = aR
		goto bw
	}
	an = aO
	ao = aP
	ap = aQ
	aq = aR
	goto bx
dJ:
	hP = 270
	cw = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if cw == 0 {
		iy = an
		iz = ao
		iA = ap
		iB = hP
		iC = aq
		goto bu
	}
	oD = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(oD)+112))
	if hQ != 0 {
		V = cw
		ea = hQ
		hS = -1
		goto dL
	}
	is = cw
	it = an
	iu = ao
	iv = ap
	iw = hP
	ix = aq
	goto bv
eq:
	im = O
	in = 272
	goto dS
ax:
	hZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hZ {
		aw = G
		ax = an
		ay = ao
		az = ap
		aA = aq
		goto h
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h0
	if h0 == 0 {
		i4 = G
		i5 = V
		i6 = an
		i7 = ao
		i8 = ap
		i9 = aq
		goto bm
	}
	aw = G
	ax = an
	ay = ao
	az = ap
	aA = aq
	goto h
by:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = be
	goto ax
dM:
	hX = m.T0[ea].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if hX != 0 {
		bf = hX
		bg = W
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aS
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ef
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == ef {
		goto ax
	}
	oJ = m.G37
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = Fn332(m, hY, oK)
	a = m.M
	if oL != 0 {
		goto er
	}
	li = G
	lj = V
	lk = an
	ll = ao
	lm = ap
	ln = ef
	lo = 270
	lp = aq
	goto a2
bz:
	*(*int32)(unsafe.Add(a, uint32(ed))) = hW + 1
	ee = ed
	goto bA
dN:
	if hT <= W {
		goto by
	}
	ec = *(*int32)(unsafe.Add(a, uint32(V+16+W<<2)))
	hV = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hV {
		ee = ec
		goto bA
	}
	ed = ec
	hW = hV
	goto bz
er:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
dQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h4 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = h4 + 1
es:
	h5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h5 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h5 + 1
et:
	eg = 3
	eh = b + 208
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		cx = eg
		aT = bQ
		cy = eh
		ar = bR
		goto as
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h7
	if h7 != 0 {
		cx = eg
		aT = bQ
		cy = eh
		ar = bR
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cx = eg
	aT = bQ
	cy = eh
	ar = bR
	goto as
dR:
	id = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < id {
		goto bN
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ie
	if ie != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bN:
	oO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oP = m.G22
	if oO != oP {
		goto eu
	}
	ig = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ig <= cz {
		goto bO
	}
	if cz <= ig>>1 {
		goto bO
	}
	ih = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ih {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ih + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cz + 1
	oQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(oQ+cz<<2))) = O
	ii = 0
	G = O
	be = ii
	W = bg
	aS = ii
	goto j
bP:
	goto eq
eu:
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	ij = 0
	cA = m.Env.PyObject_VectorcallMethod(m, oT, b+208, int32(-2147483646), ij)
	a = m.M
	if cA == ij {
		goto bP
	}
	cB = 0
	ik = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ik {
		G = O
		be = cB
		W = bg
		aS = cB
		goto j
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = il
	if il != 0 {
		G = O
		be = 0
		W = bg
		aS = cB
		goto j
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	G = O
	be = 0
	W = bg
	aS = cB
	goto j
bO:
	ei = 0
	oR = m.Env.PyList_Append(m, d, O)
	a = m.M
	if ei <= oR {
		G = O
		be = ei
		W = bg
		aS = ei
		goto j
	}
	goto bP
dH:
	iq = 274
	cC = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if cC == 0 {
		iy = as
		iz = at
		iA = au
		iB = iq
		iC = av
		goto bu
	}
	oW = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(oW)+112))
	if ir != 0 {
		X = cC
		el = ir
		iE = -1
		goto bo
	}
	is = cC
	it = as
	iu = at
	iv = au
	iw = iq
	ix = av
	goto bv
ew:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iV
	iW = P
	iX = X
	iY = as
	iZ = at
	i0 = au
	i1 = iV
	i2 = 275
	i3 = av
	goto bn
ay:
	iL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iL {
		aw = H
		ax = as
		ay = at
		az = au
		aA = av
		goto h
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iM
	if iM != 0 {
		aw = H
		ax = as
		ay = at
		az = au
		aA = av
		goto h
	}
	i4 = H
	i5 = X
	i6 = as
	i7 = at
	i8 = au
	i9 = av
	goto bm
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bh
	goto ay
dB:
	iJ = m.T0[el].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if iJ != 0 {
		P = iJ
		bi = Y
		goto dD
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eq
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == eq {
		goto ay
	}
	o1 = m.G37
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = Fn332(m, iK, o2)
	a = m.M
	if o3 != 0 {
		goto ex
	}
	li = H
	lj = X
	lk = as
	ll = at
	lm = au
	ln = eq
	lo = 274
	lp = av
	goto a2
bq:
	*(*int32)(unsafe.Add(a, uint32(eo))) = iI + 1
	ep = eo
	goto br
dC:
	if iF <= Y {
		goto bp
	}
	en = *(*int32)(unsafe.Add(a, uint32(X+16+Y<<2)))
	iH = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < iH {
		ep = en
		goto br
	}
	eo = en
	iI = iH
	goto bq
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bQ:
	goto ew
bs:
	iU = 0
	o9 = m.Env.PyList_Append(m, d, P)
	a = m.M
	if iU <= o9 {
		H = P
		Y = bi
		bh = iU
		goto i
	}
	goto bQ
dE:
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	iR = 0
	cF = m.Env.PyObject_VectorcallMethod(m, o8, b+208, int32(-2147483646), iR)
	a = m.M
	if cF == iR {
		goto bQ
	}
	er = 0
	iS = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < iS {
		H = P
		Y = bi
		bh = er
		goto i
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = iT
	if iT != 0 {
		H = P
		Y = bi
		bh = er
		goto i
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	H = P
	Y = bi
	bh = er
	goto i
dn:
	jd = 278
	cI = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if cI == 0 {
		lc = A
		ld = cG
		le = cH
		lf = B
		lg = jd
		lh = C
		goto a3
	}
	pe = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	je = *(*int32)(unsafe.Add(a, uint32(pe)+112))
	if je == 0 {
		e5 = A
		e6 = cG
		e7 = cH
		e8 = cI
		e9 = B
		fa = jd
		fb = C
		goto af
	}
	jf = -1
	o = cI
	es = je
	goto dp
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jH
	kg = m.G1
	if bj != 0 {
		goto ez
	}
	kh = 26280
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kg + kh
	pE = m.G39
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = m.Env.PyErr_Format(m, pF, kg+49410, b+112)
	a = m.M
	e4 = eE
	goto ag
eB:
	aY = A
	aZ = bV
	a0 = bm
	a1 = o
	a2 = B
	a3 = 0
	a4 = eJ
	a5 = 281
	a6 = C
	goto e
r:
	jm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jm {
		eZ = A
		e0 = I
		e1 = J
		e2 = B
		e3 = C
		goto ah
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jn
	if jn == 0 {
		k0 = A
		k1 = I
		k2 = J
		k3 = o
		k4 = B
		k5 = C
		goto a7
	}
	ae = d
	br = A
	bs = b
	bt = B
	bu = J
	bv = e
	bw = g
	bx = I
	by = C
	goto g
dr:
	ew = m.T0[es].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ew
	if ew != 0 {
		jo = aU
		y = ew
		goto dt
	}
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl == 0 {
		goto r
	}
	pi = m.G37
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = Fn332(m, jl, pj)
	a = m.M
	if pk == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bg:
	*(*int32)(unsafe.Add(a, uint32(ev))) = jk + 1
	cJ = ev
	goto bh
ds:
	if jh <= aU {
		goto r
	}
	eu = *(*int32)(unsafe.Add(a, uint32(o+16+aU<<2)))
	jj = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < jj {
		cJ = eu
		goto bh
	}
	ev = eu
	jk = jj
	goto bg
dv:
	jD = 278
	Q = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if Q == 0 {
		e5 = A
		e6 = I
		e7 = J
		e8 = o
		e9 = B
		fa = jD
		fb = C
		goto af
	}
	jE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jE {
		goto bR
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jF
	if jF != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bR:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eC
	pv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(pv)+112))
	bj = m.T0[eD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if bj == eC {
		jH = eC
		goto eC
	}
	jG = m.T0[eD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jG
	if jG != 0 {
		goto eD
	}
	jH = 1
eC:
	jI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jI {
		goto bS
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jJ
	if jJ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bS:
	eE = 0
	pw = Fn338(m)
	a = m.M
	if pw == eE {
		goto ey
	}
	e4 = eE
	goto ag
eE:
	cK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	jz = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jz {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = jz + 1
eF:
	eA = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eA
	jA = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jA {
		eB = cK
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = jA + 1
	eB = cK
	goto bj
bi:
	if bS < 3 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	po = m.G1
	pp = m.G39
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_Format(m, pq, po+98481, b+80)
	a = m.M
	goto a4
du:
	jv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if jv == 2 {
		goto eE
	}
	bS = jv
	goto bi
eG:
	ez = 0
	jw = 278
	if !(ez <= bS) {
		aY = A
		aZ = I
		a0 = J
		a1 = o
		a2 = B
		a3 = 0
		a4 = ez
		a5 = jw
		a6 = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	jx = m.G1
	if bS == 1 {
		goto eH
	}
	jy = 26280
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jx + jy
	ps = m.G39
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = m.Env.PyErr_Format(m, pt, jx+49410, b+96)
	a = m.M
	aY = A
	aZ = I
	a0 = J
	a1 = o
	a2 = B
	a3 = 0
	a4 = ez
	a5 = jw
	a6 = C
	goto e
eH:
	jy = 99017
	goto eI
eD:
	px = m.T0[eD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	py = Fn337(m, px)
	a = m.M
	if py < 0 {
		e4 = Q
		goto ag
	}
	jK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jK {
		aB = bj
		goto al
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jL
	if jL != 0 {
		aB = bj
		goto al
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aB = bj
	goto al
dz:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bl
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jR {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = jR + 1
eJ:
	jS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jS {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = jS + 1
eK:
	eF = 3
	eG = b + 208
	jT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jT {
		aC = bl
		aV = bT
		cL = eF
		cM = eG
		goto ao
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jU
	if jU != 0 {
		aC = bl
		aV = bT
		cL = eF
		cM = eG
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = bl
	aV = bT
	cL = eF
	cM = eG
	goto ao
dA:
	j1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j1 {
		goto bT
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j2
	if j2 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bT:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j3 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j3 + 1
eL:
	pB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pC = m.G32
	if pB == pC {
		goto eM
	}
	aD = 0
	cN = -2147483646
	aW = c
	cO = jg
az:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aD
	j8 = 0
	bV = Fn270(m, aW, cO, cN, j8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bV
	if aD == j8 {
		goto aA
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j9 {
		goto aA
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ka
	if ka != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aA:
	kb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kb {
		goto bU
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kc
	if kc != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bU:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kd
	if bV != 0 {
		goto eN
	}
	p = d
	q = A
	l = b
	i = o
	r = bk
	s = bm
	t = B
	j = 0
	u = e
	v = g
	k = kd
	w = 280
	x = C
	goto a
eM:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < j4 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = j4 + 1
eO:
	j5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < j5 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = j5 + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bn
	eH = 3
	eI = b + 208
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j6 {
		aD = bU
		cN = eH
		aW = bn
		cO = eI
		goto az
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j7
	if j7 != 0 {
		aD = bU
		cN = eH
		aW = bn
		cO = eI
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aD = bU
	cN = eH
	aW = bn
	cO = eI
	goto az
eN:
	ke = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ke {
		goto bV
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kf
	if kf != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bV:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eJ
	pD = m.Env.PyObject_SetItem(m, d, bm, bV)
	a = m.M
	if eJ <= pD {
		aU = jo
		I = bV
		J = bm
		goto dq
	}
	goto eB
ez:
	kh = 99017
	goto eA
dc:
	kl = 283
	cR = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if cR == 0 {
		lc = aE
		ld = cP
		le = cQ
		lf = aF
		lg = kl
		lh = aG
		goto a3
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	km = *(*int32)(unsafe.Add(a, uint32(pJ)+112))
	if km == 0 {
		e5 = aE
		e6 = cP
		e7 = cQ
		e8 = cR
		e9 = aF
		fa = kl
		fb = aG
		goto af
	}
	kn = -1
	Z = cR
	eK = km
	goto de
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kN
	kY = m.G1
	if bo != 0 {
		goto eR
	}
	kZ = 26280
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kY + kZ
	p6 = m.G39
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = m.Env.PyErr_Format(m, p7, kY+49410, b+64)
	a = m.M
	bz = eY
	bA = cT
	goto f
q:
	kt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if kt <= 1073741823 {
		goto eT
	}
	ae = d
	br = aE
	bs = b
	bt = aF
	bu = ad
	bv = e
	bw = g
	bx = ac
	by = aG
	goto g
dg:
	eO = m.T0[eK].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eO
	if eO != 0 {
		z = eO
		kv = aX
		goto di
	}
	ks = m.Env.PyErr_Occurred(m)
	a = m.M
	if ks == 0 {
		goto q
	}
	pN = m.G37
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = Fn332(m, ks, pO)
	a = m.M
	if pP == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
a9:
	*(*int32)(unsafe.Add(a, uint32(eN))) = kr + 1
	cS = eN
	goto ba
dh:
	if ko <= aX {
		goto q
	}
	eM = *(*int32)(unsafe.Add(a, uint32(Z+16+aX<<2)))
	kq = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kq {
		cS = eM
		goto ba
	}
	eN = eM
	kr = kq
	goto a9
eT:
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ku
	if ku != 0 {
		ae = d
		br = aE
		bs = b
		bt = aF
		bu = ad
		bv = e
		bw = g
		bx = ac
		by = aG
		goto g
	}
	k0 = aE
	k1 = ac
	k2 = ad
	k3 = Z
	k4 = aF
	k5 = aG
	goto a7
dk:
	cT = 283
	R = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if R != 0 {
		goto eU
	}
	bz = 0
	bA = cT
	goto f
bc:
	*(*int32)(unsafe.Add(a, uint32(eU))) = kI + 1
	eV = eU
	goto bd
eV:
	eS = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eS
	kG = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < kG {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = kG + 1
eW:
	eT = *(*int32)(unsafe.Add(a, uint32(z)+20))
	kH = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741824 <= kH {
		eV = eT
		goto bd
	}
	kI = kH
	eU = eT
	goto bc
bb:
	if bW < 3 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	pT = m.G1
	pU = m.G39
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_Format(m, pV, pT+98481, b+32)
	a = m.M
	goto a6
dj:
	kC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if kC == 2 {
		goto eV
	}
	bW = kC
	goto bb
eX:
	eR = 0
	kD = 283
	if bW < eR {
		bz = eR
		bA = kD
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
	kE = m.G1
	if bW == 1 {
		goto eY
	}
	kF = 26280
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kE + kF
	pX = m.G39
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = m.Env.PyErr_Format(m, pY, kE+49410, b+48)
	a = m.M
	bz = eR
	bA = kD
	goto f
eY:
	kF = 99017
	goto eZ
eU:
	kL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kL {
		goto bW
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kM
	if kM != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bW:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eW
	p1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(p1)+112))
	bo = m.T0[eX].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bo
	if bo == eW {
		kN = eW
		goto e0
	}
	bX = m.T0[eX].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if bX != 0 {
		goto e1
	}
	kN = 1
e0:
	kO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kO {
		goto bX
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kP
	if kP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bX:
	eY = 0
	p2 = Fn338(m)
	a = m.M
	if p2 == eY {
		goto eQ
	}
	bz = eY
	bA = cT
	goto f
e1:
	p3 = m.T0[eX].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	p4 = Fn337(m, p3)
	a = m.M
	if !(0 <= p4) {
		k7 = R
		k8 = bX
		k9 = cT
		goto a5
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kQ {
		bp = bX
		bq = bo
		goto ai
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kR
	if kR != 0 {
		bp = bX
		bq = bo
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bp = bX
	bq = bo
	goto ai
eR:
	kZ = 99017
	goto eS
c8:
	lu = 99017
	goto c9
}
func Fn890(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G34
	d = m.G33
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1309(m *base.Module, l0 int32) int32 {
	a := m.M
	var nj, b, ff, fg, nk, dC, nl, bh, fh, fi, nm, nn, no, fj, Z, np int32
	var nq, dD, dE, fk, fl, fm, fn, bi, aB, fo, fp, fq, d, fr, fs, ft int32
	var fu, an, cr, c, f, g, h, e, nr, ns, nt, nu, fv, fw, fx, as int32
	var fy, nv, dF, nw, bj, fz, fA, nx, ny, nz, fB, at, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, nA, dG, nB, bk, fK, fL, nC, nD, nE, fM, fN, fO int32
	var nF, nG, Q, fP, fQ, nH, nI, nJ, nK, fR, fS, fT, fU, fV, fW, fX int32
	var A, nL, dH, au, nM, fY, dI, fZ, dJ, f0, nN, cs, B, C, f1, nO int32
	var dK, nP, bl, f2, f3, nQ, nR, nS, f4, aa, nT, nU, dL, dM, f5, f6 int32
	var f7, f8, aC, bm, f9, ga, nV, nW, k, gb, gc, gd, ge, gf, nX, nY int32
	var gg, gh, ct, gi, nZ, gj, dN, gk, gl, bn, n0, n1, n2, n3, gm, gn int32
	var n4, n5, n6, cu, gp, dO, gq, dP, gr, gs, bo, bp, gt, gu, J, gv int32
	var gw, n7, dQ, ab, av, n8, n9, gx, gy, gz, gA, gB, R, y, gC, gD int32
	var gE, gF, ao, gG, cv, ap, oa, gH, ob, gI, oc, od, D, gJ, gK, oe int32
	var bq, of, og, dR, oh, oi, oj, ac, ok, ol, om, on, oo, dS, gL, gM int32
	var gN, op, br, gO, gP, oq, gQ, or, gR, os, ot, l, aD, gS, ou, dT int32
	var ov, bs, gT, gU, ow, ox, oy, gV, ad, oz, gW, oA, gX, oB, oC, ae int32
	var gY, gZ, oD, oE, dU, dV, g0, g1, g2, g3, g4, bt, aE, g5, oF, oG int32
	var S, g6, g7, g8, g9, ha, oH, oI, hb, cw, hc, oJ, hd, oK, oL, oM int32
	var he, cx, hf, hg, hh, hi, hj, hk, hl, hm, cy, aq, oN, hn, oO, ho int32
	var oP, oQ, E, hp, hq, oR, bu, oS, oT, dW, oU, oV, oW, af, oX, oY int32
	var oZ, o0, o1, dX, hr, hs, ht, o2, bv, hu, hv, hw, o3, dY, o4, bw int32
	var hx, hy, o5, o6, o7, hz, T, bx, o8, o9, dZ, d0, hA, hB, hC, hD int32
	var hE, aF, by, hF, pa, pb, aG, hG, hH, hI, hJ, hK, hL, hM, hN, pc int32
	var hO, hP, hQ, pd, pe, hR, cz, hS, pf, hT, pg, ph, pi, d1, cA, hU int32
	var hV, hW, cB, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, cC int32
	var cD, h9, ia, ib, ic, id, ie, ig, ih, d2, aw, ax, ay, bz, bA, bB int32
	var bC, ii, ij, ik, il, im, in, io, ip, pj, iq, ir, pk, pl, pm, is int32
	var bD, it, iu, iv, iw, ix, iy, iz, ar, iA, bE, iB, bF, iC, U, j int32
	var iD, pn, d3, po, bG, iE, iF, pp, pq, pr, iG, n, ps, pt, pu, pv int32
	var iH, pw, iI, d4, iJ, d5, d6, iK, iL, d7, iM, px, bH, iN, d8, d9 int32
	var iO, py, iP, ea, aH, pz, pA, pB, cE, eb, iQ, ec, iR, pC, iS, ed int32
	var iT, pD, iU, bI, ee, pE, cF, iV, iW, pF, pG, cG, iX, iY, iZ, i0 int32
	var i1, i2, F, i3, ef, i4, i5, i6, i7, bJ, i8, bK, i9, i, N, ja int32
	var pH, eg, pI, bL, jb, jc, pJ, pK, pL, jd, ag, pM, je, pN, jf, pO int32
	var pP, o, jg, jh, pQ, pR, pS, pT, ji, pU, jj, eh, jk, ei, ej, jl int32
	var jm, ek, jn, pV, bM, jo, el, em, jp, pW, jq, en, aI, pX, pY, pZ int32
	var cH, eo, jr, ep, js, p0, jt, eq, ju, p1, jv, bN, er, p2, cI, jw int32
	var jx, p3, p4, cJ, jy, jz, jA, jB, jC, jD, bO, cK, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, V, jM, cL, jN, jO, jP, jQ, jR, jS, bP, jT, p5 int32
	var es, p6, bQ, jU, jV, p7, p8, p9, jW, ah, qa, qb, et, eu, jX, jY int32
	var jZ, j0, j1, bR, aJ, j2, qc, qd, aK, j3, j4, j5, j6, O, j7, j8 int32
	var qe, qf, K, W, j9, ka, kb, ev, kc, kd, qg, qh, qi, cM, ke, kf int32
	var kg, kh, qj, qk, ql, ki, kj, kk, kl, km, kn, ko, qm, ew, qn, bS int32
	var kp, kq, qo, qp, qq, kr, ai, qr, ks, qs, kt, qt, qu, aj, ex, ku int32
	var kv, qv, qw, ey, ez, kw, kx, ky, kz, kA, bT, aL, kB, X, kC, kD int32
	var kE, kF, qx, qy, qz, qA, kG, kH, eA, kI, kJ, kK, kL, kM, qB, qC int32
	var aM, kN, kO, P, kP, kQ, kR, qD, qE, bU, cN, kS, kT, eB, kU, kV int32
	var qF, qG, qH, cO, kW, kX, kY, kZ, qI, qJ, qK, k0, k1, k2, k3, k4 int32
	var k5, eC, G, H, k6, qL, eD, qM, bV, k7, k8, qN, qO, qP, k9, ak int32
	var qQ, qR, eE, eF, la, lb, lc, ld, bW, le, aN, lf, qS, qT, I, lg int32
	var lh, li, lj, lk, ll, lm, qU, eG, qV, bX, ln, lo, qW, qX, qY, lp int32
	var al, qZ, q0, eH, eI, lq, lr, ls, lt, bY, aO, lu, lv, cP, lw, lx int32
	var ly, lz, lA, lB, q1, q2, lC, cQ, lD, q3, q4, q5, q6, lE, cR, lF int32
	var lG, q7, q8, cS, lH, lI, lJ, cT, cU, cV, cW, cX, cY, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, lK, cZ, lL, lM, lN, lO, lP, lQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, am, q9, ra, e1, e2, lR, lS, lT, lU int32
	var bZ, lV, aP, lW, q, lX, lY, lZ, l1, l2, rb, rc, l3, l4, c0, l5 int32
	var rd, l6, e3, l7, l8, b0, re, rf, rg, rh, e4, l9, ma, mb, ri, rj int32
	var rk, c1, mc, e5, md, e6, me, mf, b1, b2, mg, mh, L, mi, mj, rl int32
	var e7, az, b3, mk, rm, rn, ml, mm, mn, mo, mp, Y, z, mq, mr, ms int32
	var mt, ro, rp, mu, c2, mv, rq, rr, rs, rt, mw, c3, mx, my, mz, mA int32
	var mB, mC, ru, mD, mE, rv, rw, rx, mF, e8, e9, mG, mH, mI, mJ, mK int32
	var mL, mM, mN, mO, mP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, mQ int32
	var mR, a0, a1, a2, a3, a4, a5, a6, a7, a8, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, mS, mT, a9, ba, bb, bc, bd, be, bf, bg, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, mU, mV, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, df, dg, dh, di, dj, dk, dl, dm, dn, do, mW, mX int32
	var dp, dq, dr, aA, ds, dt, du, dv, dw, mY, mZ, r, s, p, t, u int32
	var v, w, x, m0, ry, fa, m1, m2, m3, fb, m4, m5, m6, m7, m8, fc int32
	var fd, fe, cn, co, cp, cq, m9, na, nb, nc, nd, ne, nf, ng, dx, dy int32
	var dz, nh, ni, dA, dB int32
	_, _, _, _, _, _, _, _, _, _ = n3, n6, pm, pG, p4, ql, qK, rh, rk, rx
	nj = m.G0
	b = nj - 144
	m.G0 = b
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ff {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ff + 1
cx:
	fg = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[11])))
	dC = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[12])))
	nl = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, nk, dC, nl)
	a = m.M
	if bh == 0 {
		goto cy
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fh {
		Z = bh
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fh + 1
	Z = bh
aF:
	np = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nq = m.G32
	if np == nq {
		goto cz
	}
	bi = Z
	aB = 0
	fo = b + 136
	fp = -2147483648
cA:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	d = Fn1001(m, bi, fo, fp)
	a = m.M
	if aB == fq {
		goto J
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fr {
		goto J
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fs
	if fs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	ft = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ft {
		goto aG
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fu
	if fu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aG:
	if d == 0 {
		goto K
	}
	an = b + 136
	cr = 0
	c = l0
	f = cr
	g = cr
	h = cr
	e = cr
b:
	nr = m.G33
	if c == nr {
		goto aH
	}
	ns = m.G34
	if c == ns {
		goto aH
	}
	nt = m.G5
	if c != nt {
		goto cB
	}
aH:
	nu = m.G33
	fw = base.B2i32(c == nu)
cC:
	if fw == 0 {
		goto cD
	}
	fx = 0
	as = Fn1176(m, c, fx, fx)
	a = m.M
	if as != 0 {
		goto cE
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1154
a:
	m0 = m.G1
	Fn1009(m, m0+68462, x, m0+2354)
	a = m.M
	ry = *(*int32)(unsafe.Add(a, uint32(p)))
	fa = ry
	m1 = r
	m2 = 0
	m3 = s
	fb = p
	m4 = t
	m5 = u
	m6 = v
	m7 = w
cF:
	if 1073741823 < fa {
		goto aI
	}
	m8 = fa + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = m8
	if m8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
aI:
	fc = m3
	fd = m1
	fe = m2
	cn = m4
	co = m5
	cp = m6
	cq = m7
cG:
	if cq == 0 {
		goto L
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < m9 {
		goto L
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = na
	if na != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
L:
	if cp == 0 {
		goto M
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < nb {
		goto M
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = nc
	if nc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
M:
	if co == 0 {
		goto N
	}
	nd = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < nd {
		goto N
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ne
	if ne != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
N:
	if cn == 0 {
		goto O
	}
	nf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nf {
		goto O
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ng
	if ng != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
O:
	if fc == 0 {
		dA = fd
		dB = fe
		goto P
	}
	dx = fc
	dy = fd
	dz = fe
cH:
	nh = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < nh {
		dA = dy
		dB = dz
		goto P
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = ni
	if ni != 0 {
		dA = dy
		dB = dz
		goto P
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	dA = dy
	dB = dz
P:
	m.G0 = dA + 144
	return dB
r:
	if aA == 0 {
		goto Q
	}
	mY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mY {
		goto Q
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mZ
	if mZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Q:
	r = dp
	s = dq
	p = dr
	t = ds
	u = dt
	v = dw
	w = du
	x = dv
	goto a
aJ:
	mW = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < mW {
		dp = df
		dq = dg
		dr = dh
		aA = di
		ds = dj
		dt = dk
		du = dl
		dv = dm
		dw = dn
		goto r
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mX
	if mX != 0 {
		dp = df
		dq = dg
		dr = dh
		aA = di
		ds = dj
		dt = dk
		du = dl
		dv = dm
		dw = dn
		goto r
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	dp = df
	dq = dg
	dr = dh
	aA = di
	ds = dj
	dt = dk
	du = dl
	dv = dm
	dw = dn
	goto r
s:
	if cm == 0 {
		dp = cd
		dq = ce
		dr = cf
		aA = cg
		ds = ch
		dt = ci
		du = cj
		dv = ck
		dw = cl
		goto r
	}
	df = cd
	dg = ce
	dh = cf
	di = cg
	dj = ch
	dk = ci
	dl = cj
	dm = ck
	dn = cl
	do = cm
	goto aJ
aK:
	mU = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mU {
		cd = c4
		ce = c6
		cf = c7
		cg = c8
		ch = c9
		ci = da
		cj = db
		ck = dc
		cl = dd
		cm = de
		goto s
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = mV
	if mV != 0 {
		cd = c4
		ce = c6
		cf = c7
		cg = c8
		ch = c9
		ci = da
		cj = db
		ck = dc
		cl = dd
		cm = de
		goto s
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	cd = c4
	ce = c6
	cf = c7
	cg = c8
	ch = c9
	ci = da
	cj = db
	ck = dc
	cl = dd
	cm = de
	goto s
g:
	if a9 == 0 {
		cd = b
		ce = ba
		cf = d
		cg = bb
		ch = f
		ci = bc
		cj = bd
		ck = be
		cl = bf
		cm = bg
		goto s
	}
	c4 = b
	c5 = a9
	c6 = ba
	c7 = d
	c8 = bb
	c9 = f
	da = bc
	db = bd
	dc = be
	dd = bf
	de = bg
	goto aK
R:
	mS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mS {
		a9 = b4
		ba = b5
		bb = b6
		bc = b8
		bd = b9
		be = ca
		bf = cb
		bg = cc
		goto g
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mT
	if mT != 0 {
		a9 = b4
		ba = b5
		bb = b6
		bc = b8
		bd = b9
		be = ca
		bf = cb
		bg = cc
		goto g
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	a9 = b4
	ba = b5
	bb = b6
	bc = b8
	bd = b9
	be = ca
	bf = cb
	bg = cc
	goto g
h:
	if a3 == 0 {
		a9 = a0
		ba = a1
		bb = a2
		bc = a4
		bd = a5
		be = a6
		bf = a7
		bg = a8
		goto g
	}
	b4 = a0
	b5 = a1
	b6 = a2
	b7 = a3
	b8 = a4
	b9 = a5
	ca = a6
	cb = a7
	cc = a8
	goto R
t:
	mQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mQ {
		a0 = aR
		a1 = aS
		a2 = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		goto h
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mR
	if mR != 0 {
		a0 = aR
		a1 = aS
		a2 = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	a0 = aR
	a1 = aS
	a2 = aT
	a3 = aU
	a4 = aV
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aZ
	goto h
aL:
	mP = 0
	aQ = mJ
	aR = mP
	aS = c
	aT = mK
	aU = mL
	aV = mM
	aW = e
	aX = mN
	aY = mO
	aZ = mP
	goto t
aM:
	mI = 0
	mJ = mG
	mK = mI
	mL = mI
	mM = g
	mN = mH
	mO = h
	goto aL
aN:
	mG = as
	mH = 1154
	goto aM
S:
	c4 = b
	c5 = q
	c6 = c
	c7 = d
	c8 = e8
	c9 = f
	da = g
	db = e
	dc = e9
	dd = h
	de = 0
	goto aK
aO:
	mB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < mB {
		goto aP
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mC
	if mC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	ru = Fn1263(m)
	a = m.M
	if ru != 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mA
	mD = m.G1
	if az != 0 {
		goto cJ
	}
	mE = 26280
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mD + mE
	rv = m.G39
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_Format(m, rw, mD+49410, b+32)
	a = m.M
cI:
	mF = 0
	a0 = mF
	a1 = c
	a2 = 0
	a3 = az
	a4 = g
	a5 = e
	a6 = 1155
	a7 = h
	a8 = mF
	goto h
aQ:
	r = b
	s = Y
	p = d
	t = f
	u = g
	v = h
	w = z
	x = 1156
	goto a
K:
	mz = m.G1
	Fn1009(m, mz+68462, 1152, mz+2354)
	a = m.M
	dx = l0
	dy = b
	dz = 0
	goto cH
cy:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cL
	}
	nm = m.G8
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, fi, nn)
	a = m.M
	if no == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	fj = Fn1012(m, dC)
	a = m.M
	if fj == 0 {
		goto K
	}
	Z = fj
	goto aF
cz:
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < fk {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = fk + 1
cM:
	fl = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < fl {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = fl + 1
cN:
	fm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fm {
		goto aR
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fn
	if fn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	bi = dD
	aB = dE
	fo = b + 132
	fp = 1
	goto cA
cB:
	fv = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= fv {
		fw = fv
		goto cC
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1153
	goto a
T:
	q9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ra = m.G32
	if q9 == ra {
		goto cO
	}
	bZ = am
	lV = -2147483647
	aP = 0
	lW = an
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	q = Fn1001(m, bZ, lW, lV)
	a = m.M
	if aP == 0 {
		goto U
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lX {
		goto U
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lY
	if lY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
U:
	lZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lZ {
		goto aS
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = l1
	if l1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aS:
	if q != 0 {
		goto cQ
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1155
	goto a
aT:
	fW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fW {
		goto aU
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fX
	if fX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	if fV != 0 {
		goto cR
	}
	bP = 1
u:
	jT = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[11])))
	es = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[13])))
	p6 = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, p5, es, p6)
	a = m.M
	if bQ == 0 {
		goto cS
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jU {
		ah = bQ
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jU + 1
	ah = bQ
aV:
	qa = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	qb = m.G32
	if qa == qb {
		goto cT
	}
	j1 = -2147483646
	bR = ah
	aJ = 0
	j2 = an
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qd
	aK = Fn1001(m, bR, j2, j1)
	a = m.M
	if aJ == 0 {
		goto V
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < j3 {
		goto V
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j4
	if j4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	j5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < j5 {
		goto aW
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = j6
	if j6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aW:
	if aK == 0 {
		goto i
	}
	O = m.Env.PyObject_GetIter(m, aK)
	a = m.M
	if O != 0 {
		goto cV
	}
	mG = aK
	mH = 1181
	goto aM
cD:
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if fT <= 1073741823 {
		goto cW
	}
	fc = c
	fd = b
	fe = d
	cn = f
	co = g
	cp = h
	cq = e
	goto cG
cE:
	fy = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[11])))
	dF = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[15])))
	nw = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, nv, dF, nw)
	a = m.M
	if bj == 0 {
		goto cX
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fz {
		at = bj
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fz + 1
	at = bj
aX:
	fC = 0
	fD = m.Env.PySequence_Contains(m, at, as)
	a = m.M
	if fC <= fD {
		goto cY
	}
	fE = 0
	aQ = as
	aR = at
	aS = c
	aT = fC
	aU = fE
	aV = g
	aW = e
	aX = 1154
	aY = h
	aZ = fE
	goto t
cX:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto cZ
	}
	nx = m.G8
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_GivenExceptionMatches(m, fA, ny)
	a = m.M
	if nz == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fB = Fn1012(m, dF)
	a = m.M
	if fB == 0 {
		goto aN
	}
	at = fB
	goto aX
cY:
	fF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fF {
		goto aY
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fG
	if fG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aY:
	fH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fH {
		goto aZ
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fI
	if fI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aZ:
	if fD != 1 {
		goto c0
	}
	fJ = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[11])))
	dG = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[16])))
	nB = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, nA, dG, nB)
	a = m.M
	if bk == 0 {
		goto c1
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fK {
		am = bk
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fK + 1
	am = bk
	goto T
c0:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
c2:
	fO = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, nG, b+132, int32(-2147483646), int32(0))
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fP {
		goto a0
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fQ
	if fQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	if Q != 0 {
		goto c3
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1159
	goto a
c1:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto a1
	}
	nC = m.G8
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = m.Env.PyErr_GivenExceptionMatches(m, fL, nD)
	a = m.M
	if nE != 0 {
		goto c4
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1155
	goto a
a1:
	fM = Fn1012(m, dG)
	a = m.M
	if fM != 0 {
		am = fM
		goto T
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1155
	goto a
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
c3:
	nH = m.G33
	if Q == nH {
		goto a2
	}
	nI = m.G34
	if Q == nI {
		goto a2
	}
	nJ = m.G5
	if Q != nJ {
		goto c5
	}
a2:
	nK = m.G33
	fV = base.B2i32(Q == nK)
	goto aT
c5:
	fR = 0
	fS = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if fR <= fS {
		fV = fS
		goto aT
	}
	a9 = Q
	ba = c
	bb = 0
	bc = g
	bd = e
	be = 1159
	bf = h
	bg = fR
	goto g
cW:
	fU = fT + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fU
	fa = fU
	m1 = b
	m2 = d
	m3 = c
	fb = d
	m4 = f
	m5 = g
	m6 = h
	m7 = e
	goto cF
a3:
	if eR == 0 {
		a0 = eS
		a1 = eT
		a2 = eU
		a3 = eV
		a4 = eW
		a5 = eX
		a6 = eY
		a7 = eZ
		a8 = e0
		goto h
	}
	aQ = eR
	aR = eS
	aS = eT
	aT = eU
	aU = eV
	aV = eW
	aW = eX
	aX = eY
	aY = eZ
	aZ = e0
	goto t
W:
	lK = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cZ = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = cs
	if cZ == 0 {
		goto X
	}
	lL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lL {
		goto X
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lM
	if lM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
X:
	if B == 0 {
		goto Y
	}
	lN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lN {
		goto Y
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lO
	if lO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	if C == 0 {
		goto Z
	}
	lP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lP {
		goto Z
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lQ
	if lQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	eR = eP
	eS = eJ
	eT = eK
	eU = eL
	eV = eM
	eW = g
	eX = eQ
	eY = eN
	eZ = h
	e0 = eO
	goto a3
v:
	eJ = cT
	eK = c
	eL = cU
	eM = cV
	eN = cW
	eO = cX
	eP = cY
	eQ = e
	goto W
a4:
	lJ = 0
	cT = lJ
	cU = ar
	cV = U
	cW = 1162
	cX = lJ
	cY = j
	goto v
cR:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(A)+92))
	dH = nL
c6:
	au = *(*int32)(unsafe.Add(a, uint32(dH)))
	if au == 0 {
		goto c7
	}
	nM = m.G5
	if au != nM {
		goto c8
	}
c7:
	fY = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if fY != 0 {
		dH = fY
		goto c6
	}
	dI = 0
	cs = dI
	B = dI
	C = dI
c9:
	f1 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[11])))
	dK = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[19])))
	nP = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, nO, dK, nP)
	a = m.M
	if bl == 0 {
		goto da
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f2 {
		aa = bl
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f2 + 1
	aa = bl
a5:
	nT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	nU = m.G32
	if nT == nU {
		goto db
	}
	aC = 0
	bm = aa
	f9 = -2147483646
	ga = an
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nW
	k = Fn1001(m, bm, ga, f9)
	a = m.M
	if aC == 0 {
		goto aa
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gb {
		goto aa
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gc
	if gc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	gd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gd {
		goto a6
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ge
	if ge != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a6:
	if k == 0 {
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nX = m.G16
	if gf == nX {
		goto dd
	}
	nY = m.G22
	if gf != nY {
		goto de
	}
	gg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gg != 2 {
		bn = gg
		goto a7
	}
	gh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gi {
		gj = gh
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = gi + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gj = nZ
df:
	dN = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(dN)))
	if gk <= 1073741823 {
		dP = dN
		gr = gk
		gs = ct
		goto a8
	}
	bo = dN
	bp = ct
a9:
	gt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gt {
		R = bo
		y = bp
		goto w
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gu
	if gu == 0 {
		gz = bo
		gA = k
		gB = bp
		goto ba
	}
	R = bo
	y = bp
w:
	if e == 0 {
		goto ab
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gC {
		goto ab
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gD
	if gD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto bb
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bb:
	ao = 0
	gG = m.Env.PyObject_Size(m, d)
	a = m.M
	if gG != -1 {
		goto dg
	}
	aw = 0
	ax = ao
	ay = 1170
e:
	bz = aw
	bA = ax
	bB = ay
	bC = 0
x:
	ii = bz
	ij = bA
	ik = bB
	il = 0
	im = bC
dh:
	eJ = 0
	eK = R
	eL = ii
	eM = ij
	eN = ik
	eO = il
	eP = im
	eQ = y
	goto W
c8:
	fZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fZ {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fZ + 1
di:
	dJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < f0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = f0 + 1
dj:
	nN = m.Env.PyException_GetTraceback(m, au)
	a = m.M
	cs = au
	B = dJ
	C = nN
	goto c9
c:
	ar = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	if ar != 0 {
		goto dk
	}
	iA = 0
	U = iA
	j = iA
ac:
	iD = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[11])))
	d3 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[21])))
	po = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, pn, d3, po)
	a = m.M
	if bG == 0 {
		goto dl
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iE {
		n = bG
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = iE + 1
	n = bG
bc:
	if j == n {
		cF = 1
		goto ad
	}
	ps = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+84))
	if -1 < pt {
		goto ae
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if pu&64 == 0 {
		goto ae
	}
	pv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if -1 < iH {
		goto bd
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if pw&64 == 0 {
		goto bd
	}
	iI = 1
	if j == n {
		bH = iI
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if d4 == 0 {
		goto dm
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if 1 <= iJ {
		goto dn
	}
	iN = 0
do:
	cF = iN
ad:
	iV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iV {
		goto be
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iW
	if iW != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
be:
	if ar == 0 {
		goto bf
	}
	pF = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if pF == U {
		goto bf
	}
	pG = m.Env.PyException_SetTraceback(m, ar, U)
	a = m.M
bf:
	cG = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = ar
	if cG == 0 {
		goto af
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < iX {
		goto af
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = iY
	if iY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
af:
	if j == 0 {
		goto ag
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iZ {
		goto ag
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = i0
	if i0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	if U == 0 {
		goto ah
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i1 {
		goto ah
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i2
	if i2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	F = *(*int32)(unsafe.Add(a, uint32(A)+88))
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = i3
	if cF == i3 {
		goto dp
	}
	ef = 0
	if F == ef {
		V = ef
		goto f
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i4 {
		V = ef
		goto f
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i5
	i6 = 0
	if i5 != 0 {
		V = i6
		goto f
	}
	jK = F
	jL = i6
dq:
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
	V = jL
f:
	jM = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cL = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = cs
	if cL == 0 {
		goto ai
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jN {
		goto ai
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jO
	if jO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ai:
	if B == 0 {
		goto aj
	}
	jP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jP {
		goto aj
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jQ
	if jQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	if C == 0 {
		bP = V
		goto u
	}
	jR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jR {
		bP = V
		goto u
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jS
	if jS != 0 {
		bP = V
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bP = V
	goto u
da:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto dr
	}
	nQ = m.G8
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_GivenExceptionMatches(m, f3, nR)
	a = m.M
	if nS == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	f4 = Fn1012(m, dK)
	a = m.M
	if f4 == 0 {
		goto c
	}
	aa = f4
	goto a5
db:
	dL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < f5 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = f5 + 1
ds:
	f6 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < f6 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = f6 + 1
dt:
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f7 {
		goto bg
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f8
	if f8 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bg:
	aC = dM
	bm = dL
	f9 = 3
	ga = b + 132
	goto dc
bh:
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
	goto c
y:
	ix = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ix {
		goto c
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iy
	if iy != 0 {
		goto c
	}
	iz = k
	goto bh
bi:
	it = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < it {
		goto bj
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iu
	if iu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bj:
	if bD == 0 {
		goto c
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iv {
		goto c
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iw
	if iw != 0 {
		goto c
	}
	iz = bD
	goto bh
bk:
	io = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < io {
		goto bl
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ip
	if ip != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bl:
	pj = Fn1263(m)
	a = m.M
	if pj != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = in
	iq = m.G1
	if ab != 0 {
		goto dv
	}
	ir = 26280
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iq + ir
	pk = m.G39
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = m.Env.PyErr_Format(m, pl, iq+49410, b+112)
	a = m.M
du:
	is = 0
	if ab == is {
		goto c
	}
	bD = is
	goto bi
ak:
	aw = 0
	ax = ao
	ay = d2
	goto e
bm:
	eJ = ic
	eK = R
	eL = id
	eM = ie
	eN = ig
	eO = 0
	eP = ih
	eQ = y
	goto W
bn:
	ib = 0
	ic = h9
	id = ib
	ie = ao
	ig = ia
	ih = ib
	goto bm
z:
	bz = 0
	bA = ao
	bB = cC
	bC = cD
	goto x
bo:
	bz = h6
	bA = 0
	bB = h7
	bC = h8
	goto x
bp:
	aw = 0
	ax = ao
	ay = 1177
	goto e
bq:
	aw = h5
	ax = 0
	ay = 1179
	goto e
dx:
	h3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h3 {
		goto br
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = h4
	if h4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
br:
	bD = J
	goto bi
ba:
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
	R = gz
	y = gB
	goto w
de:
	J = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if J == 0 {
		goto y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gv {
		goto bs
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gw
	if gw != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bs:
	n7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(n7)+112))
	ab = m.T0[dQ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if ab != 0 {
		goto dy
	}
	in = 0
	goto bk
a8:
	*(*int32)(unsafe.Add(a, uint32(dP))) = gr + 1
	bo = dP
	bp = gs
	goto a9
dz:
	cu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < gp {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = gp + 1
dA:
	dO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gq = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741824 <= gq {
		bo = dO
		bp = cu
		goto a9
	}
	dP = dO
	gr = gq
	gs = cu
	goto a8
a7:
	if bn < 3 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	n0 = m.G1
	n1 = m.G39
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.Env.PyErr_Format(m, n2, n0+98481, b+80)
	a = m.M
	goto y
dd:
	gl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gl == 2 {
		goto dz
	}
	bn = gl
	goto a7
dB:
	if bn < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	gm = m.G1
	if bn == 1 {
		goto dC
	}
	gn = 26280
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gm + gn
	n4 = m.G39
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, gm+49410, b+96)
	a = m.M
	goto y
dC:
	gn = 99017
	goto dD
dy:
	av = m.T0[dQ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if av == 0 {
		in = 1
		goto bk
	}
	n8 = m.T0[dQ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	n9 = Fn1266(m, n8, 2)
	a = m.M
	if n9 < 0 {
		goto dx
	}
	gx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gx {
		R = av
		y = ab
		goto w
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gy
	if gy != 0 {
		R = av
		y = ab
		goto w
	}
	gz = av
	gA = J
	gB = ab
	goto ba
dg:
	if gG < 1 {
		goto bt
	}
	cv = 1171
	ap = Fn1176(m, d, -1, 1)
	a = m.M
	if ap == 0 {
		d2 = cv
		goto ak
	}
	oa = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[22])))
	ob = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if gI == 0 {
		goto dE
	}
	oc = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, ap, gH)
	a = m.M
	D = oc
dF:
	if D == 0 {
		h9 = ap
		ia = cv
		goto bn
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gJ {
		goto bu
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gK
	if gK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bu:
	oe = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[23])))
	of = m.G5
	if bq != of {
		goto dG
	}
	og = m.G5
	if D != og {
		goto A
	}
	br = 0
B:
	gO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gO {
		goto bv
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gP
	if gP != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bv:
	if br == 0 {
		goto bt
	}
	oq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[24])))
	or = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gR == 0 {
		goto dH
	}
	os = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, d, gQ)
	a = m.M
	l = os
dI:
	aD = 1172
	if l == 0 {
		d2 = aD
		goto ak
	}
	gS = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[11])))
	dT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[25])))
	ov = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, ou, dT, ov)
	a = m.M
	if bs == 0 {
		goto dJ
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gT {
		ad = bs
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gT + 1
	ad = bs
bw:
	oz = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[26])))
	oA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if gX == 0 {
		goto dK
	}
	oB = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, ad, gW)
	a = m.M
	ae = oB
dL:
	if ae != 0 {
		goto dM
	}
	ii = 0
	ij = ao
	ik = aD
	il = ad
	im = l
	goto dh
d:
	pd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pe = m.G22
	if pd != pe {
		goto dN
	}
	hR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hR <= cz {
		goto bx
	}
	if cz <= hR>>1 {
		goto bx
	}
	hS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hS {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hS + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cz + 1
	pf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(pf+cz<<2))) = y
C:
	hW = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = cs
	if cB == 0 {
		goto al
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hX {
		goto al
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = hY
	if hY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
al:
	if B == 0 {
		goto am
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hZ {
		goto am
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h0
	if h0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
am:
	if C == 0 {
		c = R
		e = y
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h1 {
		c = R
		e = y
		goto b
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h2
	if h2 != 0 {
		c = R
		e = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = R
	e = y
	goto b
by:
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	goto d
bt:
	hm = m.Env.PyObject_Size(m, d)
	a = m.M
	if hm != -1 {
		goto dP
	}
	aw = 0
	ax = ao
	ay = 1175
	goto e
dE:
	od = m.Env.PyObject_GetAttr(m, ap, gH)
	a = m.M
	D = od
	goto dF
dQ:
	op = m.Env.PyUnicode_Equal(m, D, bq)
	a = m.M
	br = base.B2i32(op == 0)
	goto B
A:
	ac = m.Env.PyObject_RichCompare(m, D, bq, int32(3))
	a = m.M
	if ac == 0 {
		cC = cv
		cD = D
		goto z
	}
	ok = m.G33
	if ac == ok {
		goto bz
	}
	ol = m.G34
	if ac == ol {
		goto bz
	}
	om = m.G5
	if ac != om {
		goto dR
	}
bz:
	on = m.G33
	dS = base.B2i32(ac == on)
dS:
	gL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gL {
		goto bA
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gM
	if gM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bA:
	gN = 0
	if gN <= dS {
		br = dS
		goto B
	}
	h6 = gN
	h7 = cv
	h8 = D
	goto bo
dG:
	dR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	oh = m.G12
	if dR == oh {
		goto A
	}
	oi = m.G11
	if dR != oi {
		goto dT
	}
	if D != bq {
		goto A
	}
	br = 0
	goto B
dT:
	oj = m.G15
	if dR != oj {
		goto A
	}
	if D != bq {
		goto dQ
	}
	br = 0
	goto B
dR:
	oo = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	dS = oo
	goto dS
dH:
	ot = m.Env.PyObject_GetAttr(m, d, gQ)
	a = m.M
	l = ot
	goto dI
dJ:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto dU
	}
	ow = m.G8
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_GivenExceptionMatches(m, gU, ox)
	a = m.M
	if oy == 0 {
		cC = aD
		cD = l
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	gV = Fn1012(m, dT)
	a = m.M
	if gV == 0 {
		cC = aD
		cD = l
		goto z
	}
	ad = gV
	goto bw
dK:
	oC = m.Env.PyObject_GetAttr(m, ad, gW)
	a = m.M
	ae = oC
	goto dL
dM:
	gY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gY {
		goto bB
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gZ
	if gZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bB:
	oD = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	oE = m.G32
	if oD == oE {
		goto dV
	}
	g4 = -2147483647
	bt = ae
	aE = 0
	g5 = an
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oG
	S = Fn1001(m, bt, g5, g4)
	a = m.M
	if aE == 0 {
		goto an
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g6 {
		goto an
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g7
	if g7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
an:
	g8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g8 {
		goto bC
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g9
	if g9 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bC:
	if S != 0 {
		goto dX
	}
	ha = 0
	bz = ha
	bA = ha
	bB = aD
	bC = l
	goto x
dV:
	dU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < g0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = g0 + 1
dY:
	g1 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < g1 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = g1 + 1
dZ:
	g2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g2 {
		goto bD
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g3
	if g3 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bD:
	g4 = 2
	bt = dU
	aE = dV
	g5 = b + 132
	goto dW
dX:
	oH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oI = m.G22
	if oH != oI {
		goto d0
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hb <= cw {
		goto bE
	}
	if cw <= hb>>1 {
		goto bE
	}
	hc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hc {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hc + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cw + 1
	oJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(oJ+cw<<2))) = S
D:
	hi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hi {
		goto bF
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hj
	if hj != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bF:
	hk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hk {
		goto d
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hl
	if hl == 0 {
		hQ = S
		goto by
	}
	goto d
d2:
	hg = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hg {
		goto D
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hh
	if hh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	goto D
bG:
	ic = S
	id = hf
	ie = 0
	ig = aD
	ih = l
	goto bm
d0:
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	he = 0
	cx = m.Env.PyObject_VectorcallMethod(m, oM, b+132, int32(-2147483646), he)
	a = m.M
	if cx != 0 {
		goto d2
	}
	hf = he
	goto bG
bE:
	hd = 0
	oK = m.Env.PyList_Append(m, l, S)
	a = m.M
	if oK < hd {
		hf = hd
		goto bG
	}
	goto D
dP:
	if hm < 2 {
		goto d
	}
	cy = 1176
	aq = Fn1176(m, d, -2, 1)
	a = m.M
	if aq == 0 {
		d2 = cy
		goto ak
	}
	oN = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[22])))
	oO = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if ho == 0 {
		goto d3
	}
	oP = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, aq, hn)
	a = m.M
	E = oP
d4:
	if E == 0 {
		h9 = aq
		ia = cy
		goto bn
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hp {
		goto bH
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hq
	if hq != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bH:
	oR = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[29])))
	oS = m.G5
	if bu != oS {
		goto d5
	}
	oT = m.G5
	if E != oT {
		goto E
	}
	bv = 1
F:
	hu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hu {
		goto bI
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hv
	if hv != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bI:
	if bv == 0 {
		goto d
	}
	hw = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[11])))
	dY = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[30])))
	o4 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, o3, dY, o4)
	a = m.M
	if bw == 0 {
		goto d6
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hx {
		T = bw
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hx + 1
	T = bw
bJ:
	bx = Fn1176(m, d, -1, 1)
	a = m.M
	if bx != 0 {
		goto d7
	}
	aw = T
	ax = ao
	ay = 1178
	goto e
d3:
	oQ = m.Env.PyObject_GetAttr(m, aq, hn)
	a = m.M
	E = oQ
	goto d4
d8:
	o2 = m.Env.PyUnicode_Equal(m, E, bu)
	a = m.M
	bv = base.B2i32(o2 != 0)
	goto F
E:
	af = m.Env.PyObject_RichCompare(m, E, bu, int32(2))
	a = m.M
	if af == 0 {
		cC = cy
		cD = E
		goto z
	}
	oX = m.G33
	if af == oX {
		goto bK
	}
	oY = m.G34
	if af == oY {
		goto bK
	}
	oZ = m.G5
	if af != oZ {
		goto d9
	}
bK:
	o0 = m.G33
	dX = base.B2i32(af == o0)
ea:
	hr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hr {
		goto bL
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hs
	if hs != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bL:
	ht = 0
	if dX < ht {
		h6 = ht
		h7 = cy
		h8 = E
		goto bo
	}
	bv = dX
	goto F
d5:
	dW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oU = m.G12
	if dW == oU {
		goto E
	}
	oV = m.G11
	if dW != oV {
		goto eb
	}
	if E != bu {
		goto E
	}
	bv = 1
	goto F
eb:
	oW = m.G15
	if dW != oW {
		goto E
	}
	if E != bu {
		goto d8
	}
	bv = 1
	goto F
d9:
	o1 = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	dX = o1
	goto ea
d6:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy == 0 {
		goto ec
	}
	o5 = m.G8
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = m.Env.PyErr_GivenExceptionMatches(m, hy, o6)
	a = m.M
	if o7 == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	hz = Fn1012(m, dY)
	a = m.M
	if hz == 0 {
		goto bp
	}
	T = hz
	goto bJ
d7:
	o8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o9 = m.G32
	if o8 == o9 {
		goto ed
	}
	hE = -2147483646
	aF = 0
	by = T
	hF = an
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pb
	aG = Fn1001(m, by, hF, hE)
	a = m.M
	if aF == 0 {
		goto ao
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hG {
		goto ao
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hH
	if hH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ao:
	hI = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hI {
		goto bM
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hJ
	if hJ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bM:
	hK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hK {
		goto bN
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hL
	if hL != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bN:
	hM = 1177
	hN = 0
	if aG != 0 {
		goto ef
	}
	aw = hN
	ax = 0
	ay = hM
	goto e
ed:
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < hA {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = hA + 1
eg:
	hB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < hB {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hB + 1
eh:
	hC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hC {
		goto bO
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hD
	if hD != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bO:
	hE = 3
	aF = d0
	by = dZ
	hF = b + 132
	goto ee
ef:
	pc = Fn1244(m, d, -1, aG, 1)
	a = m.M
	if !(0 <= pc) {
		bz = hN
		bA = 0
		bB = hM
		bC = aG
		goto x
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hO {
		goto d
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hP
	if hP != 0 {
		goto d
	}
	hQ = aG
	goto by
dN:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	d1 = 0
	cA = m.Env.PyObject_VectorcallMethod(m, pi, b+132, int32(-2147483646), d1)
	a = m.M
	if cA == d1 {
		h5 = d1
		goto bq
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hU {
		goto C
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hV
	if hV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto C
bx:
	hT = 0
	pg = m.Env.PyList_Append(m, d, y)
	a = m.M
	if hT <= pg {
		goto C
	}
	h5 = hT
	goto bq
dv:
	ir = 99017
	goto dw
dk:
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iB {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = iB + 1
ei:
	bF = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if bF == 0 {
		U = 0
		j = bE
		goto ac
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iC {
		U = bF
		j = bE
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iC + 1
	U = bF
	j = bE
	goto ac
dl:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto ej
	}
	pp = m.G8
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_GivenExceptionMatches(m, iF, pq)
	a = m.M
	if pr == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	iG = Fn1012(m, d3)
	a = m.M
	if iG == 0 {
		goto a4
	}
	n = iG
	goto bc
ae:
	pE = m.Env.PyErr_GivenExceptionMatches(m, j, n)
	a = m.M
	cF = pE
	goto ad
bd:
	if iH&67108864 == 0 {
		goto ae
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= d8 {
		goto ek
	}
	ee = 0
bP:
	cF = ee
	goto ad
j:
	iN = bH
	goto do
dm:
	d7 = j
el:
	if d7 == 0 {
		goto em
	}
	iM = *(*int32)(unsafe.Add(a, uint32(d7)+128))
	if iM != n {
		d7 = iM
		goto el
	}
	bH = iI
	goto j
dn:
	d5 = d4 + 16
	d6 = iJ + -1
en:
	iK = *(*int32)(unsafe.Add(a, uint32(d5)))
	iL = base.B2i32(iK == n)
	if iK == n {
		bH = iL
		goto j
	}
	if d6 != 0 {
		d5 = d5 + 4
		d6 = d6 + -1
		goto en
	}
	bH = iL
	goto j
em:
	px = m.G30
	bH = base.B2i32(n == px)
	goto j
ek:
	d9 = n + 16
	iO = d8
eo:
	py = *(*int32)(unsafe.Add(a, uint32(d9)))
	if j == py {
		goto ep
	}
	iP = iO + -1
	if iP != 0 {
		d9 = d9 + 4
		iO = iP
		goto eo
	}
	ea = 0
eq:
	aH = *(*int32)(unsafe.Add(a, uint32(n+16+ea<<2)))
	pz = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+84))
	if -1 < pA {
		goto k
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+87)))
	if pB&64 == 0 {
		goto k
	}
	cE = 1
	if j == aH {
		bI = cE
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if eb == 0 {
		goto er
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if iQ < 1 {
		goto k
	}
	ec = eb + 16
	iR = iQ
es:
	pC = *(*int32)(unsafe.Add(a, uint32(ec)))
	if pC == aH {
		bI = cE
		goto l
	}
	iS = iR + -1
	if iS == 0 {
		goto k
	}
	ec = ec + 4
	iR = iS
	goto es
ep:
	ee = 1
	goto bP
l:
	ee = bI
	goto bP
et:
	bI = 0
	goto l
k:
	iU = ea + 1
	if iU != d8 {
		ea = iU
		goto eq
	}
	goto et
er:
	ed = j
eu:
	if ed == 0 {
		goto ev
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ed)+128))
	if iT != aH {
		ed = iT
		goto eu
	}
	bI = cE
	goto l
ev:
	pD = m.G30
	if aH == pD {
		bI = cE
		goto l
	}
	goto k
dp:
	if F != 0 {
		goto ew
	}
	i7 = 0
	i = i7
	N = i7
ap:
	ja = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[11])))
	eg = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[25])))
	pI = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, pH, eg, pI)
	a = m.M
	if bL == 0 {
		goto ex
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jb {
		ag = bL
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jb + 1
	ag = bL
bQ:
	pM = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[31])))
	pN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(pN)+72))
	if jf == 0 {
		goto ey
	}
	pO = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, ag, je)
	a = m.M
	o = pO
ez:
	if o != 0 {
		goto eA
	}
	cT = ag
	cU = F
	cV = i
	cW = 1164
	cX = 0
	cY = N
	goto v
ew:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < i8 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = i8 + 1
eB:
	bK = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bK == 0 {
		i = bJ
		N = 0
		goto ap
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < i9 {
		i = bJ
		N = bK
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = i9 + 1
	i = bJ
	N = bK
	goto ap
bR:
	jJ = 0
	cT = jJ
	cU = F
	cV = i
	cW = 1164
	cX = jJ
	cY = N
	goto v
ex:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc == 0 {
		goto eC
	}
	pJ = m.G8
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = m.Env.PyErr_GivenExceptionMatches(m, jc, pK)
	a = m.M
	if pL == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	jd = Fn1012(m, eg)
	a = m.M
	if jd == 0 {
		goto bR
	}
	ag = jd
	goto bQ
ey:
	pP = m.Env.PyObject_GetAttr(m, ag, je)
	a = m.M
	o = pP
	goto ez
eA:
	jg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jg {
		goto bS
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jh
	if jh != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bS:
	if i == o {
		cI = 1
		goto aq
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+84))
	if -1 < pR {
		goto ar
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if pS&64 == 0 {
		goto ar
	}
	pT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(pT)+84))
	if -1 < ji {
		goto bT
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if pU&64 == 0 {
		goto bT
	}
	jj = 1
	if i == o {
		bM = jj
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eh == 0 {
		goto eD
	}
	jk = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if 1 <= jk {
		goto eE
	}
	jo = 0
eF:
	cI = jo
aq:
	jw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jw {
		goto bU
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jx
	if jx != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bU:
	if F == 0 {
		goto bV
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if p3 == N {
		goto bV
	}
	p4 = m.Env.PyException_SetTraceback(m, F, N)
	a = m.M
bV:
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = F
	if cJ == 0 {
		goto as
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jy {
		goto as
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jz
	if jz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
as:
	if i == 0 {
		goto at
	}
	jA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jA {
		goto at
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jB
	if jB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	if N == 0 {
		goto au
	}
	jC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jC {
		goto au
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jD
	if jD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	if cI != 0 {
		goto eG
	}
	bO = 0
	cT = bO
	cU = bO
	cV = bO
	cW = 1161
	cX = bO
	cY = bO
	goto v
ar:
	p2 = m.Env.PyErr_GivenExceptionMatches(m, i, o)
	a = m.M
	cI = p2
	goto aq
bT:
	if ji&67108864 == 0 {
		goto ar
	}
	el = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= el {
		goto eH
	}
	er = 0
bW:
	cI = er
	goto aq
m:
	jo = bM
	goto eF
eD:
	ek = i
eI:
	if ek == 0 {
		goto eJ
	}
	jn = *(*int32)(unsafe.Add(a, uint32(ek)+128))
	if jn != o {
		ek = jn
		goto eI
	}
	bM = jj
	goto m
eE:
	ei = eh + 16
	ej = jk + -1
eK:
	jl = *(*int32)(unsafe.Add(a, uint32(ei)))
	jm = base.B2i32(jl == o)
	if jl == o {
		bM = jm
		goto m
	}
	if ej != 0 {
		ei = ei + 4
		ej = ej + -1
		goto eK
	}
	bM = jm
	goto m
eJ:
	pV = m.G30
	bM = base.B2i32(o == pV)
	goto m
eH:
	em = o + 16
	jp = el
eL:
	pW = *(*int32)(unsafe.Add(a, uint32(em)))
	if i == pW {
		goto eM
	}
	jq = jp + -1
	if jq != 0 {
		em = em + 4
		jp = jq
		goto eL
	}
	en = 0
eN:
	aI = *(*int32)(unsafe.Add(a, uint32(o+16+en<<2)))
	pX = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+84))
	if -1 < pY {
		goto n
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if pZ&64 == 0 {
		goto n
	}
	cH = 1
	if i == aI {
		bN = cH
		goto o
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eo == 0 {
		goto eO
	}
	jr = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if jr < 1 {
		goto n
	}
	ep = eo + 16
	js = jr
eP:
	p0 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if p0 == aI {
		bN = cH
		goto o
	}
	jt = js + -1
	if jt == 0 {
		goto n
	}
	ep = ep + 4
	js = jt
	goto eP
eM:
	er = 1
	goto bW
o:
	er = bN
	goto bW
eQ:
	bN = 0
	goto o
n:
	jv = en + 1
	if jv != el {
		en = jv
		goto eN
	}
	goto eQ
eO:
	eq = i
eR:
	if eq == 0 {
		goto eS
	}
	ju = *(*int32)(unsafe.Add(a, uint32(eq)+128))
	if ju != aI {
		eq = ju
		goto eR
	}
	bN = cH
	goto o
eS:
	p1 = m.G30
	if aI == p1 {
		bN = cH
		goto o
	}
	goto n
eG:
	cK = *(*int32)(unsafe.Add(a, uint32(A)+88))
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = jE
	jF = 1
	if cK == jE {
		V = jF
		goto f
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jG {
		V = jF
		goto f
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jH
	jI = 1
	if jH == 0 {
		jK = cK
		jL = jI
		goto dq
	}
	V = jI
	goto f
eT:
	ki = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ki {
		goto bX
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kj
	if kj != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bX:
	if h == 0 {
		goto av
	}
	kk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kk {
		goto av
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kl
	if kl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	if g == 0 {
		goto aw
	}
	km = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < km {
		goto aw
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kn
	if kn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	if bP == 0 {
		goto bY
	}
	ko = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[11])))
	ew = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[32])))
	qn = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, qm, ew, qn)
	a = m.M
	if bS == 0 {
		goto eU
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kp {
		ai = bS
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = kp + 1
	ai = bS
bZ:
	qr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[33])))
	qs = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if kt == 0 {
		goto eV
	}
	qt = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, ai, ks)
	a = m.M
	aj = qt
eW:
	if aj != 0 {
		goto eX
	}
	ex = 0
	b4 = ex
	b5 = c
	b6 = ex
	b7 = ai
	b8 = W
	b9 = e
	ca = 1188
	cb = K
	cc = ex
	goto R
i:
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1181
	goto a
cS:
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV == 0 {
		goto eY
	}
	p7 = m.G8
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = m.Env.PyErr_GivenExceptionMatches(m, jV, p8)
	a = m.M
	if p9 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	jW = Fn1012(m, es)
	a = m.M
	if jW == 0 {
		goto i
	}
	ah = jW
	goto aV
cT:
	et = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < jX {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = jX + 1
eZ:
	jY = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < jY {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = jY + 1
e0:
	jZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jZ {
		goto b0
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = j0
	if j0 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b0:
	j1 = 3
	bR = et
	aJ = eu
	j2 = b + 132
	goto cU
cV:
	j7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j7 {
		goto b1
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = j8
	if j8 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
b1:
	qe = *(*int32)(unsafe.Add(a, uint32(O)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+112))
	K = m.T0[qf].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if K == 0 {
		goto e1
	}
	W = m.Env.PySequence_List(m, O)
	a = m.M
	if W != 0 {
		goto eT
	}
	j9 = 0
	b4 = j9
	b5 = c
	b6 = O
	b7 = K
	b8 = g
	b9 = e
	ca = 1181
	cb = h
	cc = j9
	goto R
e1:
	ka = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ka {
		goto b2
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kb
	if kb != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b2:
	ev = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(ev)+88))
	if kc == 0 {
		goto p
	}
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	if kd == 0 {
		goto p
	}
	qg = m.G37
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = Fn1033(m, kd, qh)
	a = m.M
	if qi == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ev)+88))
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(ev)+88)) = ke
	if cM == ke {
		goto p
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kf {
		goto p
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kg
	if kg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kh + 26280
	qj = m.G39
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, kh+49410, b+48)
	a = m.M
	goto i
G:
	k6 = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[11])))
	eD = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[34])))
	qM = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, qL, eD, qM)
	a = m.M
	if bV == 0 {
		goto e2
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < k7 {
		ak = bV
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = k7 + 1
	ak = bV
b3:
	qQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	qR = m.G32
	if qQ == qR {
		goto e3
	}
	bW = ak
	le = -2147483646
	aN = 0
	lf = an
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qT
	I = Fn1001(m, bW, lf, le)
	a = m.M
	if aN == 0 {
		goto ax
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lg {
		goto ax
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lh
	if lh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ax:
	li = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < li {
		goto b4
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lj
	if lj != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
b4:
	if I != 0 {
		goto e5
	}
	r = b
	s = c
	p = d
	t = f
	u = G
	v = H
	w = e
	x = 1190
	goto a
bY:
	G = W
	H = K
	goto G
ay:
	r = b
	s = c
	p = d
	t = f
	u = W
	v = K
	w = e
	x = eC
	goto a
az:
	eC = 1188
	goto ay
eU:
	kq = m.Env.PyErr_Occurred(m)
	a = m.M
	if kq == 0 {
		goto e6
	}
	qo = m.G8
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.Env.PyErr_GivenExceptionMatches(m, kq, qp)
	a = m.M
	if qq == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e6:
	kr = Fn1012(m, ew)
	a = m.M
	if kr == 0 {
		goto az
	}
	ai = kr
	goto bZ
eV:
	qu = m.Env.PyObject_GetAttr(m, ai, ks)
	a = m.M
	aj = qu
	goto eW
eX:
	ku = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ku {
		goto b5
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kv
	if kv != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
b5:
	qv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	qw = m.G32
	if qv == qw {
		goto e7
	}
	kA = -2147483647
	bT = aj
	aL = 0
	kB = an
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	X = Fn1001(m, bT, kB, kA)
	a = m.M
	if aL == 0 {
		goto aA
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kC {
		goto aA
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kD
	if kD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aA:
	kE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kE {
		goto b6
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kF
	if kF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
b6:
	if X == 0 {
		goto az
	}
	qx = m.G33
	if X == qx {
		goto b7
	}
	qy = m.G34
	if X == qy {
		goto b7
	}
	qz = m.G5
	if X != qz {
		goto e9
	}
b7:
	qA = m.G33
	kI = base.B2i32(X == qA)
fa:
	kJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kJ {
		goto b8
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kK
	if kK != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b8:
	if kI == 0 {
		goto bY
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kL {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kL + 1
fb:
	kM = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	aM = m.Env.PyObject_VectorcallMethod(m, qC, b+132, int32(-2147483646), int32(0))
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kN {
		goto b9
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kO
	if kO != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b9:
	if aM == 0 {
		goto ca
	}
	P = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	if P != 0 {
		goto fc
	}
	kP = 0
	mJ = aM
	mK = kP
	mL = kP
	mM = W
	mN = 1189
	mO = K
	goto aL
e7:
	ey = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kw {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = kw + 1
fd:
	kx = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kx {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = kx + 1
fe:
	ky = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ky {
		goto cb
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kz
	if kz != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cb:
	kA = 2
	bT = ey
	aL = ez
	kB = b + 132
	goto e8
e9:
	kG = 0
	kH = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if kG <= kH {
		kI = kH
		goto fa
	}
	eA = 0
	eR = X
	eS = eA
	eT = c
	eU = kG
	eV = eA
	eW = W
	eX = e
	eY = 1188
	eZ = K
	e0 = eA
	goto a3
ca:
	eC = 1189
	goto ay
fc:
	kQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kQ {
		goto cc
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kR
	if kR != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cc:
	qD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+112))
	bU = m.T0[qE].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if bU == 0 {
		goto ff
	}
	cN = m.Env.PySequence_List(m, P)
	a = m.M
	if cN == 0 {
		df = b
		dg = c
		dh = d
		di = bU
		dj = f
		dk = W
		dl = e
		dm = 1189
		dn = K
		do = P
		goto aJ
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < k0 {
		goto cd
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = k1
	if k1 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cd:
	k2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < k2 {
		goto ce
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = k3
	if k3 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ce:
	k4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k4 {
		G = cN
		H = bU
		goto G
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k5
	if k5 != 0 {
		G = cN
		H = bU
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	G = cN
	H = bU
	goto G
ff:
	kS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kS {
		goto cf
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kT
	if kT != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cf:
	eB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(eB)+88))
	if kU == 0 {
		goto q
	}
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	if kV == 0 {
		goto q
	}
	qF = m.G37
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = Fn1033(m, kV, qG)
	a = m.M
	if qH == 0 {
		goto ca
	}
	cO = *(*int32)(unsafe.Add(a, uint32(eB)+88))
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(eB)+88)) = kW
	if cO == kW {
		goto q
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kX {
		goto q
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kY
	if kY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	kZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kZ + 26280
	qI = m.G39
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_Format(m, qJ, kZ+49410, b+64)
	a = m.M
	eC = 1189
	goto ay
e2:
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 == 0 {
		goto cg
	}
	qN = m.G8
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = m.Env.PyErr_GivenExceptionMatches(m, k8, qO)
	a = m.M
	if qP != 0 {
		goto fg
	}
	r = b
	s = c
	p = d
	t = f
	u = G
	v = H
	w = e
	x = 1190
	goto a
cg:
	k9 = Fn1012(m, eD)
	a = m.M
	if k9 != 0 {
		ak = k9
		goto b3
	}
	r = b
	s = c
	p = d
	t = f
	u = G
	v = H
	w = e
	x = 1190
	goto a
fg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cg
e3:
	eE = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	la = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < la {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = la + 1
fh:
	lb = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < lb {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = lb + 1
fi:
	lc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lc {
		goto ch
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ld
	if ld != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ch:
	bW = eE
	le = 3
	aN = eF
	lf = b + 132
	goto e4
e5:
	if f == 0 {
		goto aB
	}
	lk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lk {
		goto aB
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ll
	if ll != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	lm = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[11])))
	eG = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[36])))
	qV = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, qU, eG, qV)
	a = m.M
	if bX == 0 {
		goto fj
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ln {
		al = bX
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ln + 1
	al = bX
ci:
	qZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	q0 = m.G32
	if qZ == q0 {
		goto fk
	}
	bY = al
	aO = 0
	lu = -2147483647
	lv = an
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	cP = Fn1001(m, bY, lv, lu)
	a = m.M
	if aO == 0 {
		goto aC
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lw {
		goto aC
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lx
	if lx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aC:
	ly = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ly {
		goto cj
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lz
	if lz != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cj:
	if cP == 0 {
		goto aD
	}
	lA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lA {
		goto ck
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lB
	if lB != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ck:
	q1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q2 = m.G22
	if q1 != q2 {
		goto fm
	}
	lC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lC <= cQ {
		goto cl
	}
	if cQ <= lC>>1 {
		goto cl
	}
	lD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lD {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = lD + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cQ + 1
	q3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q3+cQ<<2))) = I
H:
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[37])))
	cS = m.Env.PyUnicode_Join(m, q8, G)
	a = m.M
	if cS != 0 {
		goto fo
	}
	r = b
	s = c
	p = d
	t = I
	u = G
	v = H
	w = e
	x = 1193
	goto a
aD:
	r = b
	s = c
	p = d
	t = I
	u = G
	v = H
	w = e
	x = 1191
	goto a
fj:
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo == 0 {
		goto fp
	}
	qW = m.G8
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qY = m.Env.PyErr_GivenExceptionMatches(m, lo, qX)
	a = m.M
	if qY == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fp:
	lp = Fn1012(m, eG)
	a = m.M
	if lp == 0 {
		goto aD
	}
	al = lp
	goto ci
fk:
	eH = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(al)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < lq {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = lq + 1
fq:
	lr = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < lr {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = lr + 1
fr:
	ls = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ls {
		goto cm
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lt
	if lt != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cm:
	bY = eH
	aO = eI
	lu = 2
	lv = b + 132
	goto fl
cn:
	r = b
	s = c
	p = d
	t = I
	u = G
	v = H
	w = e
	x = 1192
	goto a
fm:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	lE = 0
	cR = m.Env.PyObject_VectorcallMethod(m, q6, b+132, int32(-2147483646), lE)
	a = m.M
	if cR == lE {
		goto cn
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lF {
		goto H
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lG
	if lG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto H
cl:
	q4 = m.Env.PyList_Append(m, d, I)
	a = m.M
	if 0 <= q4 {
		goto H
	}
	goto cn
fo:
	lH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lH {
		c = cS
		f = I
		g = G
		h = H
		goto b
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lI
	if lI != 0 {
		c = cS
		f = I
		g = G
		h = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = cS
	f = I
	g = G
	h = H
	goto b
cO:
	e1 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lR {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = lR + 1
fs:
	lS = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < lS {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = lS + 1
ft:
	lT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lT {
		goto co
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lU
	if lU != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
co:
	bZ = e1
	lV = 2
	aP = e2
	lW = b + 132
	goto cP
cQ:
	l2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	rb = m.G16
	if l2 == rb {
		goto fu
	}
	rc = m.G22
	if l2 != rc {
		goto fv
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if l3 != 2 {
		b0 = l3
		goto cp
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < l5 {
		l6 = l4
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = l5 + 1
	rd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	l6 = rd
fw:
	e3 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if l7 <= 1073741823 {
		e6 = e3
		me = l7
		mf = c0
		goto cq
	}
	b1 = e3
	b2 = c0
cr:
	mg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mg {
		Y = b1
		z = b2
		goto I
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mh
	if mh == 0 {
		mn = b1
		mo = q
		mp = b2
		goto cs
	}
	Y = b1
	z = b2
I:
	if e == 0 {
		goto aE
	}
	mq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mq {
		goto aE
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mr
	if mr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aE:
	ms = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ms {
		goto ct
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mt
	if mt != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ct:
	ro = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rp = m.G22
	if ro != rp {
		goto fx
	}
	mu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mu <= c2 {
		goto cu
	}
	if c2 <= mu>>1 {
		goto cu
	}
	mv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mv {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mv + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c2 + 1
	rq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(rq+c2<<2))) = z
	c = Y
	e = z
	goto b
cs:
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
	Y = mn
	z = mp
	goto I
fz:
	mi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mi {
		goto cv
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mj
	if mj != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cv:
	rl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(rl)+112))
	az = m.T0[e7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if az != 0 {
		goto fA
	}
	mA = 0
	goto aO
cw:
	e8 = 0
	e9 = 1155
	goto S
fv:
	L = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if L != 0 {
		goto fz
	}
	goto cw
cq:
	*(*int32)(unsafe.Add(a, uint32(e6))) = me + 1
	b1 = e6
	b2 = mf
	goto cr
fB:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	mc = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mc {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = mc + 1
fC:
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	md = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741824 <= md {
		b1 = e5
		b2 = c1
		goto cr
	}
	e6 = e5
	me = md
	mf = c1
	goto cq
cp:
	if b0 < 3 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	re = m.G1
	rf = m.G39
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = m.Env.PyErr_Format(m, rg, re+98481, b)
	a = m.M
	goto cw
fu:
	l8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if l8 == 2 {
		goto fB
	}
	b0 = l8
	goto cp
fD:
	e4 = 0
	l9 = 1155
	if b0 < e4 {
		e8 = e4
		e9 = l9
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b0
	ma = m.G1
	if b0 == 1 {
		goto fE
	}
	mb = 26280
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ma + mb
	ri = m.G39
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = m.Env.PyErr_Format(m, rj, ma+49410, b+16)
	a = m.M
	e8 = e4
	e9 = l9
	goto S
fE:
	mb = 99017
	goto fF
fA:
	b3 = m.T0[e7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if b3 == 0 {
		mA = 1
		goto aO
	}
	mk = 0
	rm = m.T0[e7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	rn = Fn1266(m, rm, 2)
	a = m.M
	if !(mk <= rn) {
		aQ = b3
		aR = 0
		aS = c
		aT = mk
		aU = az
		aV = g
		aW = e
		aX = 1155
		aY = h
		aZ = L
		goto t
	}
	ml = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ml {
		Y = b3
		z = az
		goto I
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mm
	if mm != 0 {
		Y = b3
		z = az
		goto I
	}
	mn = b3
	mo = L
	mp = az
	goto cs
fx:
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	mw = 0
	c3 = m.Env.PyObject_VectorcallMethod(m, rt, b+132, int32(-2147483646), mw)
	a = m.M
	if c3 == mw {
		goto aQ
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mx {
		c = Y
		e = z
		goto b
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = my
	if my != 0 {
		c = Y
		e = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	c = Y
	e = z
	goto b
cu:
	rr = m.Env.PyList_Append(m, d, z)
	a = m.M
	if 0 <= rr {
		c = Y
		e = z
		goto b
	}
	goto aQ
cJ:
	mE = 99017
	goto cK
}
func Fn1408(m *base.Module, l0 int32) int32 {
	a := m.M
	var gm, c, gn, bN, gp, gq, gr, bO, bP, aV, bf, bQ, bR, bS, bT, bU int32
	var bV, bg, gs, gt, gu, gv, bh, bW, bi, bX, gw, bY, bj, gx, bZ, gy int32
	var b0, b1, b2, b3, b4, b5, b6, bk, A, aq, b7, b8, bl, gz, gA, aj int32
	var aW, Y, gB, gC, b9, ca, gD, cb, cc, bm, ar, gE, gF, bn, aX, bo int32
	var bp, aY, aZ, bq, br, a0, bs, gG, gH, cd, ce, a1, gI, a2, cf, cg int32
	var gJ, ch, ci, bt, a3, cj, gK, ck, cl, bu, bv, cm, cn, co, cp, cq int32
	var bw, gL, gM, gN, cr, cs, a4, bx, by, gO, gP, gQ, ct, cu, cv, gR int32
	var gS, cw, as, cx, cy, cz, cA, gT, gU, cB, gV, gW, gX, gY, bz, gZ int32
	var g0, g1, g2, bA, g3, g4, cC, g5, g6, C, g7, bB, cD, g8, g9, u int32
	var ha, bC, hb, hc, ak, cE, cF, hd, he, hf, cG, cH, hg, hh, al, cI int32
	var cJ, hi, hj, hk, cK, cL, bD, hl, hm, hn, ho, bE, hp, hq, hr, hs int32
	var bF, ht, hu, hv, hw, o, hx, hy, hz, hA, cM, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, am, cN, cO int32
	var hT, hU, hV, cP, cQ, Z, hW, hX, hY, hZ, h0, h1, h2, an, cR, cS int32
	var h3, h4, h5, cT, cU, g, cV, z, cW, h6, h7, h8, cX, cY, h9, ia int32
	var ib, cZ, c0, ic, id, ie, c1, c2, ig, ih, ii, c3, c4, ij, ik, il int32
	var c5, c6, im, in, io, c7, c8, ip, iq, ir, c9, da, is, it, iu, db int32
	var dc, iv, iw, ix, dd, de, iy, iz, iA, df, dg, iB, iC, iD, dh, di int32
	var iE, iF, iG, dj, dk, iH, iI, iJ, dl, dm, iK, iL, iM, dn, do, iN int32
	var iO, iP, dp, dq, at, iQ, iR, iS, iT, aa, iU, dr, ds, iV, iW, iX int32
	var dt, du, au, iY, iZ, i0, i1, ab, i2, dv, dw, i3, i4, i5, dx, dy int32
	var av, i6, i7, i8, i9, ac, ja, dz, dA, jb, jc, jd, dB, dC, aw, je int32
	var jf, jg, jh, ad, ji, dD, dE, jj, jk, jl, dF, dG, ax, jm, jn, jo int32
	var jp, ae, jq, dH, dI, jr, js, jt, dJ, dK, dL, a5, ju, dM, jv, jw int32
	var b, dN, ay, jx, jy, jz, jA, F, jB, jC, jD, jE, dO, jF, jG, dP int32
	var dQ, dR, dS, dT, az, jH, jI, jJ, jK, G, jL, jM, jN, jO, dU, jP int32
	var jQ, dV, dW, dX, dY, dZ, aA, jR, jS, jT, jU, H, jV, jW, jX, jY int32
	var d0, jZ, j0, d1, d2, d3, d4, d5, aB, j1, j2, j3, j4, I, j5, j6 int32
	var j7, j8, d6, j9, ka, d7, d8, d9, ea, eb, aC, kb, kc, kd, ke, J int32
	var kf, kg, kh, ki, ec, kj, kk, ed, ee, ef, eg, eh, aD, kl, km, kn int32
	var ko, K, kp, kq, kr, ks, ei, kt, ku, ej, ek, el, em, en, aE, kv int32
	var kw, kx, ky, L, kz, kA, kB, kC, eo, kD, kE, ep, eq, er, es, et int32
	var aF, kF, kG, kH, kI, D, kJ, kK, bG, eu, kL, kM, kN, ev, kO, kP int32
	var ew, ex, ey, ez, eA, aG, kQ, kR, kS, kT, N, kU, kV, kW, kX, eB int32
	var kY, kZ, eC, eD, eE, eF, eG, aH, k0, k1, k2, k3, O, k4, k5, k6 int32
	var k7, eH, k8, k9, eI, eJ, eK, eL, eM, aI, la, lb, lc, ld, P, le int32
	var lf, lg, lh, eN, li, lj, eO, eP, eQ, eR, eS, aJ, lk, ll, lm, ln int32
	var E, lo, lp, bH, eT, lq, lr, ls, eU, lt, lu, eV, eW, eX, eY, eZ int32
	var aK, lv, lw, lx, ly, Q, lz, lA, lB, lC, e0, lD, lE, e1, e2, e3 int32
	var e4, e5, lF, lG, e6, lH, af, lI, e7, e8, lJ, lK, lL, e9, fa, fb int32
	var fc, lM, lN, ao, fd, fe, v, ff, fg, fh, fi, h, fj, fk, n, a6 int32
	var bI, fl, lO, lP, d, lQ, lR, fm, fn, aL, lS, lT, lU, lV, R, lW int32
	var lX, lY, lZ, fo, l1, l2, fp, fq, fr, aM, l3, l4, l5, l6, S, l7 int32
	var l8, l9, ma, fs, mb, mc, ft, fu, fv, aN, md, me, mf, mg, T, mh int32
	var mi, mj, mk, fw, ml, mm, fx, fy, fz, aO, mn, mo, mp, mq, U, mr int32
	var ms, mt, mu, fA, mv, mw, fB, fC, fD, aP, mx, my, mz, mA, V, mB int32
	var mC, mD, mE, fE, mF, mG, fF, fG, fH, aQ, mH, mI, mJ, mK, W, mL int32
	var mM, mN, mO, fI, mP, mQ, fJ, fK, fL, aR, mR, mS, mT, mU, X, mV int32
	var mW, mX, mY, fM, mZ, m0, fN, fO, fP, m1, m2, ag, m3, fQ, m4, m5 int32
	var m6, fR, fS, fT, fU, fV, fW, fX, fY, ap, fZ, f0, m7, m8, m9, f1 int32
	var f2, B, f3, w, x, y, i, j, k, l, q, p, r, s, t, f4 int32
	var f5, a7, a8, a9, ba, f6, f7, aS, aT, aU, bb, bc, bd, f8, f9, ah int32
	var ai, ga, gb, gc, na, nb, nc, bJ, bK, gd, ge, gf, gg, e, f, nd int32
	var gh, ne, nf, bL, gi, be, ng, gj, gk, nh, ni, nj, nk, nl, nm, gl int32
	var bM int32
	var nn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, iU, i2, ja, ji, jq, jB, jL, jV, j5, kf, kp, kz, kJ, kU, k4
	_, _, _, _, _, _, _, _, _, _, _, _ = le, lo, lz, lI, lW, l7, mh, mr, mB, mL, mV, m3
	gm = m.G0
	c = gm - 256
	m.G0 = c
	gn = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[38])))
	if bN == 0 {
		goto ae
	}
	if bN != l0 {
		goto af
	}
	bM = 0
k:
	m.G0 = c + 256
	return bM
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bO + 1
ag:
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[38]))) = l0
	aV = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[39]))) = aV
	bf = 0
	if aV != 0 {
		goto ah
	}
	e = bf
	f = 1
a:
	nd = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[38])))
	if gh == 0 {
		goto ai
	}
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[39])))
	if e^1|base.B2i32(nf == 0) != 0 {
		be = gh
		goto aj
	}
	bL = m.G1
	Fn1421(m, bL+40453, f, bL+2539)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[38])))
	if gi == 0 {
		goto f
	}
	be = gi
aj:
	ng = m.G1
	*(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[38]))) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gj {
		goto f
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gk
	if gk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
f:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[38])))
	if nm != 0 {
		goto ak
	}
	gl = -1
al:
	bM = gl
	goto k
af:
	gp = m.G1
	gq = m.G6
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	m.Env.PyErr_SetString(m, gr, gp+95282)
	a = m.M
	bM = -1
	goto k
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bQ + 1
am:
	bR = m.G1
	bS = m.Env.PyImport_AddModuleRef(m, bR+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[40]))) = bS
	if bS == 0 {
		e = bf
		f = 1
		goto a
	}
	bT = m.G1
	bU = m.Env.PyImport_AddModuleRef(m, bT+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[41]))) = bU
	if bU == 0 {
		e = bf
		f = 1
		goto a
	}
	bV = 0
	bg = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[38])))
	gt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[40])))
	gu = m.Env.PyObject_SetAttrString(m, gs, bg+79331, gt)
	a = m.M
	if !(bV <= gu) {
		e = bV
		f = 1
		goto a
	}
	gv = m.G7
	bh = *(*int32)(unsafe.Add(a, uint32(gv)))
	if bh&-65536 == 51314688 {
		goto an
	}
	bW = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(bh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(bh)>>(uint(bW)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi + 40458
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bi + 50919
	bX = c + 48
	gw = m.Env.PyOS_snprintf(m, bX, int32(200), bi+70480, c+bW)
	a = m.M
	bY = 1
	bj = 0
	gx = m.Env.PyErr_WarnEx(m, bj, bX, bY)
	a = m.M
	if gx < bj {
		e = bj
		f = bY
		goto a
	}
an:
	bZ = 0
	gy = m.G1
	b0 = m.Env.PyTuple_New(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[42]))) = b0
	if b0 == 0 {
		e = bZ
		f = 1
		goto a
	}
	b1 = 0
	b2 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, b2+99017, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[43]))) = b3
	if b3 == 0 {
		e = b1
		f = 1
		goto a
	}
	b4 = 0
	b5 = m.G1
	b6 = m.Env.PyUnicode_FromStringAndSize(m, b5+99017, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[44]))) = b6
	if b6 == 0 {
		e = b4
		f = 1
		goto a
	}
	bk = 0
	A = m.Env.PyBytes_FromStringAndSize(m, bk, int32(5305))
	a = m.M
	if A == bk {
		e = bk
		f = 1
		goto a
	}
	aq = A + 16
	b7 = 0
	b8 = b7
	bl = b7
ao:
	gz = m.G1
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz+166736+bl))))
	aj = b8
	aW = gA | 65280
	Y = bl + 1
ap:
	if aW&1 == 0 {
		goto aq
	}
	gB = m.G1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+166736+Y))))
	*(*uint8)(unsafe.Add(a, uint32(aq+aj))) = uint8(gC)
	b9 = 1
	aY = aj + b9
	aZ = Y + b9
ar:
	if 5305 <= uint32(aY) {
		goto as
	}
	if aW&512 == 0 {
		b8 = aY
		bl = aZ
		goto ao
	}
	aj = aY
	aW = int32(uint32(aW) >> 1)
	Y = aZ
	goto ap
as:
	if aZ != 3418 {
		goto at
	}
	bq = 0
	br = bq
	a0 = bq
	bs = bq
au:
	gG = m.G1
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG+165744+a0))))
	cd = gH & 511
	ce = 0
	a1 = m.Env.PyUnicode_DecodeUTF8(m, aq+br, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a1
	if a1 == ce {
		a2 = a1
		goto l
	}
	if uint32(bs) < 35 {
		a2 = a1
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a2 = gI
l:
	if a2 != 0 {
		goto av
	}
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cg
	if cg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	e = 0
	f = 1
	goto a
aq:
	ca = Y + 2
	gD = m.G1
	cb = gD + 166736 + Y
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	bm = cc & 255
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(cb+1))))
	if cc <= -1 {
		goto aw
	}
	bn = ca
	aX = ar
	bo = bm
m:
	bp = aX + 3
	if bp == 0 {
		goto ax
	}
	base.MemoryCopy(m, aq+aj, aq+(aj-(bo+aX))+-3, bp)
ax:
	aY = bp + aj
	aZ = bn
	goto ar
aw:
	if !(base.I32_extend8_s(ar) < 0) {
		bn = ca
		aX = ar & 31
		bo = ar<<2&384 + bm
		goto m
	}
	gE = m.G1
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE+166736+Y+2))))
	bn = Y + 3
	aX = gF
	bo = ar<<7&16256 + bm
	goto m
n:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = gf
	f = gg
	goto a
at:
	na = m.G1
	nb = m.G6
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	m.Env.PyErr_SetString(m, nc, na+69012)
	a = m.M
	bJ = 0
	bK = 1
	gd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gd {
		e = bJ
		f = bK
		goto a
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ge
	if ge != 0 {
		e = bJ
		f = bK
		goto a
	}
	gf = bJ
	gg = bK
	goto n
ay:
	bt = ch
	a3 = -96
az:
	cj = m.G1
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(cj+166640+a3+96))))
	ck = gK & 1023
	cl = m.Env.PyBytes_FromStringAndSize(m, aq+bt, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj+888916+a3+1264))) = cl
	if cl != 0 {
		goto aA
	}
	bu = 0
	bv = 1
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		e = bu
		f = bv
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn == 0 {
		gf = bu
		gg = bv
		goto n
	}
	e = bu
	f = bv
	goto a
av:
	gJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(gJ+888916+a0+272))) = a2
	ch = br + cd
	ci = bs + 1
	if ci != 224 {
		br = ch
		a0 = a0 + 4
		bs = ci
		goto au
	}
	goto ay
aB:
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bw = 272
aC:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL+888916+bw)))
	gN = m.Env.PyObject_Hash(m, gM)
	a = m.M
	if gN == -1 {
		goto h
	}
	cr = bw + 4
	if cr != 1264 {
		bw = cr
		goto aC
	}
	cs = m.G1
	a4 = 0
	bx = cs + 890180
	by = cs + 170154
aD:
	if 10 < uint32(a4) {
		goto aE
	}
	gO = m.G1
	gP = int32(*(*int8)(unsafe.Add(a, uint32(gO+170155+a4))))
	ct = gP
aF:
	cu = m.Env.PyLong_FromLong(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx))) = cu
	if cu == 0 {
		goto h
	}
	cv = a4 + 1
	if cv != 20 {
		a4 = cv
		bx = bx + 4
		by = by + 2
		goto aD
	}
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR != 0 {
		goto g
	}
	gS = m.G10
	*(*int32)(unsafe.Add(a, uint32(c))) = gS
	cw = 1
	as = m.Env.PyTuple_Pack(m, cw, c)
	a = m.M
	if as == 0 {
		goto aG
	}
	cx = m.G1
	cy = Fn1409(m, 0, cx+709248, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[45]))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cz {
		cB = cy
		goto aH
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cA
	if cA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aI:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[45])))
	cB = gU
aH:
	if cB != 0 {
		goto p
	}
aG:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto p
	}
	e = 1
	f = cw
	goto a
aA:
	co = a3 + 4
	if co != 0 {
		bt = bt + ck
		a3 = co
		goto az
	}
	goto aB
aE:
	gQ = int32(*(*int16)(unsafe.Add(a, uint32(by))))
	ct = gQ
	goto aF
g:
	gc = 1
	e = gc
	f = gc
	goto a
p:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW != 0 {
		goto g
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[46])))
	if gY == 0 {
		goto aJ
	}
	bz = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[38])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[47])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[48])))
	g2 = m.Env.PyObject_SetAttr(m, gZ, g0, g1)
	a = m.M
	if g2 < 0 {
		goto g
	}
aJ:
	bA = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bA == 0 {
		goto g
	}
	g3 = m.G1
	g4 = m.Env.PyDict_GetItemString(m, bA, g3+40458)
	a = m.M
	if g4 != 0 {
		goto aK
	}
	cC = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[38])))
	g6 = m.Env.PyDict_SetItemString(m, bA, cC+40458, g5)
	a = m.M
	if g6 < 0 {
		goto g
	}
aK:
	C = m.G1
	g7 = m.G22
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49]))) = g7
	bB = m.G23
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[50]))) = bB
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[51]))) = bB
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[52]))) = bB
	cD = C + 889904
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53]))) = cD
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54]))) = C + 890060
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[55]))) = cD
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[56]))) = C + 889792
	g8 = Fn1410(m)
	a = m.M
	if g8 < 0 {
		goto g
	}
	g9 = Fn1411(m)
	a = m.M
	if g9 < 0 {
		goto g
	}
	u = 1
	ha = Fn1412(m)
	a = m.M
	if !(0 <= ha) {
		e = u
		f = 1
		goto a
	}
	bC = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hb
	nn = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = nn
	hc = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hc
	ak = Fn1413(m, c+48, 4)
	a = m.M
	if ak == 0 {
		e = u
		f = 9
		goto a
	}
	cE = 0
	cF = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[39])))
	he = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[60])))
	hf = m.Env.PyDict_SetItem(m, hd, he, ak)
	a = m.M
	if cE <= hf {
		goto aL
	}
	i = 9
	j = ak
	k = cE
	l = 0
b:
	q = i
	p = j
	r = k
	s = l
	t = 0
c:
	f4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f4 {
		goto q
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f5
	if f5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if r == 0 {
		aS = q
		aT = s
		aU = t
		goto i
	}
	a7 = q
	a8 = r
	a9 = s
	ba = t
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f6 {
		aS = a7
		aT = a9
		aU = ba
		goto i
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f7
	if f7 != 0 {
		aS = a7
		aT = a9
		aU = ba
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aS = a7
	aT = a9
	aU = ba
i:
	if aT == 0 {
		ah = aS
		ai = aU
		goto j
	}
	bb = aS
	bc = aT
	bd = aU
aN:
	f8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f8 {
		ah = bb
		ai = bd
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f9
	if f9 != 0 {
		ah = bb
		ai = bd
		goto j
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	ah = bb
	ai = bd
j:
	if ai == 0 {
		e = u
		f = ah
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ga {
		e = u
		f = ah
		goto a
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gb
	if gb != 0 {
		e = u
		f = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = u
	f = ah
	goto a
aL:
	cG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cH
	if cH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[61])))
	al = Fn1414(m, hh)
	a = m.M
	if al == 0 {
		e = u
		f = 16
		goto a
	}
	cI = 0
	cJ = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[39])))
	hj = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[61])))
	hk = m.Env.PyDict_SetItem(m, hi, hj, al)
	a = m.M
	if !(cI <= hk) {
		i = 16
		j = al
		k = cI
		l = 0
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	bD = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[39])))
	hm = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[62])))
	hn = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[63])))
	ho = m.Env.PyDict_SetItem(m, hl, hm, hn)
	a = m.M
	if !(0 <= ho) {
		e = u
		f = 18
		goto a
	}
	bE = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[39])))
	hq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[64])))
	hr = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[65])))
	hs = m.Env.PyDict_SetItem(m, hp, hq, hr)
	a = m.M
	if !(0 <= hs) {
		e = u
		f = 19
		goto a
	}
	bF = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[39])))
	hu = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[66])))
	hv = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[67])))
	hw = m.Env.PyDict_SetItem(m, ht, hu, hv)
	a = m.M
	if !(0 <= hw) {
		e = u
		f = 20
		goto a
	}
	o = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hA
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cM
	hB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hE
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cM
	hF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = hS
	am = Fn1413(m, c+48, 24)
	a = m.M
	if am == 0 {
		e = u
		f = 23
		goto a
	}
	cN = 0
	cO = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[39])))
	hU = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[91])))
	hV = m.Env.PyDict_SetItem(m, hT, hU, am)
	a = m.M
	if !(cN <= hV) {
		i = 23
		j = am
		k = cN
		l = 0
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	Z = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h2
	an = Fn1413(m, c+48, 7)
	a = m.M
	if an == 0 {
		e = u
		f = 28
		goto a
	}
	cR = 0
	cS = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[39])))
	h4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[99])))
	h5 = m.Env.PyDict_SetItem(m, h3, h4, an)
	a = m.M
	if !(cR <= h5) {
		i = 28
		j = an
		k = cR
		l = 0
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	g = m.Env.X_PyDict_NewPresized(m, int32(14))
	a = m.M
	if g == 0 {
		e = u
		f = 36
		goto a
	}
	cV = 0
	z = 36
	cW = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[100])))
	h7 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[101])))
	h8 = m.Env.PyDict_SetItem(m, g, h6, h7)
	a = m.M
	if h8 < cV {
		w = z
		x = g
		y = cV
		goto d
	}
	cX = 0
	cY = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[102])))
	ia = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[101])))
	ib = m.Env.PyDict_SetItem(m, g, h9, ia)
	a = m.M
	if ib < cX {
		w = z
		x = g
		y = cX
		goto d
	}
	cZ = 0
	c0 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[103])))
	id = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[101])))
	ie = m.Env.PyDict_SetItem(m, g, ic, id)
	a = m.M
	if ie < cZ {
		w = z
		x = g
		y = cZ
		goto d
	}
	c1 = 0
	c2 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[104])))
	ih = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[101])))
	ii = m.Env.PyDict_SetItem(m, g, ig, ih)
	a = m.M
	if ii < c1 {
		w = z
		x = g
		y = c1
		goto d
	}
	c3 = 0
	c4 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[105])))
	ik = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[106])))
	il = m.Env.PyDict_SetItem(m, g, ij, ik)
	a = m.M
	if il < c3 {
		w = z
		x = g
		y = c3
		goto d
	}
	c5 = 0
	c6 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[107])))
	in = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[108])))
	io = m.Env.PyDict_SetItem(m, g, im, in)
	a = m.M
	if io < c5 {
		w = z
		x = g
		y = c5
		goto d
	}
	c7 = 0
	c8 = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[109])))
	iq = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[110])))
	ir = m.Env.PyDict_SetItem(m, g, ip, iq)
	a = m.M
	if ir < c7 {
		w = z
		x = g
		y = c7
		goto d
	}
	c9 = 0
	da = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[111])))
	it = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[106])))
	iu = m.Env.PyDict_SetItem(m, g, is, it)
	a = m.M
	if iu < c9 {
		w = z
		x = g
		y = c9
		goto d
	}
	db = 0
	dc = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[112])))
	iw = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[113])))
	ix = m.Env.PyDict_SetItem(m, g, iv, iw)
	a = m.M
	if ix < db {
		w = z
		x = g
		y = db
		goto d
	}
	dd = 0
	de = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[114])))
	iz = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[110])))
	iA = m.Env.PyDict_SetItem(m, g, iy, iz)
	a = m.M
	if iA < dd {
		w = z
		x = g
		y = dd
		goto d
	}
	df = 0
	dg = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[115])))
	iC = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[116])))
	iD = m.Env.PyDict_SetItem(m, g, iB, iC)
	a = m.M
	if iD < df {
		w = z
		x = g
		y = df
		goto d
	}
	dh = 0
	di = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[117])))
	iF = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[113])))
	iG = m.Env.PyDict_SetItem(m, g, iE, iF)
	a = m.M
	if iG < dh {
		w = z
		x = g
		y = dh
		goto d
	}
	dj = 0
	dk = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[118])))
	iI = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[119])))
	iJ = m.Env.PyDict_SetItem(m, g, iH, iI)
	a = m.M
	if iJ < dj {
		w = z
		x = g
		y = dj
		goto d
	}
	dl = 0
	dm = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[120])))
	iL = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[116])))
	iM = m.Env.PyDict_SetItem(m, g, iK, iL)
	a = m.M
	if iM < dl {
		w = z
		x = g
		y = dl
		goto d
	}
	dn = 0
	do = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[39])))
	iO = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[121])))
	iP = m.Env.PyDict_SetItem(m, iN, iO, g)
	a = m.M
	if iP < dn {
		w = z
		x = g
		y = dn
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto v
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	at = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[122])))
	iR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[123])))
	iS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[39])))
	iT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[124])))
	aa = Fn1415(m, at+708848, iQ, iR, iS, iT)
	a = m.M
	if aa != 0 {
		goto aO
	}
	e = u
	f = 45
	goto a
d:
	i = w
	j = x
	k = y
	l = 0
	goto b
aO:
	iU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	dr = 0
	ds = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[39])))
	iW = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[122])))
	iX = m.Env.PyDict_SetItem(m, iV, iW, aa)
	a = m.M
	if !(dr <= iX) {
		i = 45
		j = aa
		k = dr
		l = 0
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dt {
		goto w
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = du
	if du != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	au = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[125])))
	iZ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[123])))
	i0 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[39])))
	i1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[126])))
	ab = Fn1415(m, au+708864, iY, iZ, i0, i1)
	a = m.M
	if ab == 0 {
		e = u
		f = 57
		goto a
	}
	i2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	dv = 0
	dw = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[39])))
	i4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[125])))
	i5 = m.Env.PyDict_SetItem(m, i3, i4, ab)
	a = m.M
	if !(dv <= i5) {
		i = 57
		j = ab
		k = dv
		l = 0
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dx {
		goto x
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dy
	if dy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	av = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[58])))
	i7 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[123])))
	i8 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[39])))
	i9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[127])))
	ac = Fn1415(m, av+708880, i6, i7, i8, i9)
	a = m.M
	if ac == 0 {
		e = u
		f = 183
		goto a
	}
	ja = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	dz = 0
	dA = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[39])))
	jc = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[58])))
	jd = m.Env.PyDict_SetItem(m, jb, jc, ac)
	a = m.M
	if !(dz <= jd) {
		i = 183
		j = ac
		k = dz
		l = 0
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dB {
		goto y
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dC
	if dC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	aw = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[57])))
	jf = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[123])))
	jg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[39])))
	jh = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[128])))
	ad = Fn1415(m, aw+708896, je, jf, jg, jh)
	a = m.M
	if ad == 0 {
		e = u
		f = 192
		goto a
	}
	ji = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	dD = 0
	dE = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[39])))
	jk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[57])))
	jl = m.Env.PyDict_SetItem(m, jj, jk, ad)
	a = m.M
	if !(dD <= jl) {
		i = 192
		j = ad
		k = dD
		l = 0
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		goto z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	ax = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[59])))
	jn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[123])))
	jo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
	jp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[129])))
	ae = Fn1415(m, ax+708912, jm, jn, jo, jp)
	a = m.M
	if ae == 0 {
		e = u
		f = 205
		goto a
	}
	jq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	dH = 0
	dI = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[39])))
	js = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[59])))
	jt = m.Env.PyDict_SetItem(m, jr, js, ae)
	a = m.M
	if !(dH <= jt) {
		i = 205
		j = ae
		k = dH
		l = 0
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dJ {
		goto A
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dK
	if dK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	dL = 0
	a5 = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[42])))
	dM = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[130])))
	jv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[123])))
	jw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[131])))
	b = Fn1416(m, dL, ju, dM, dM, jv, jw)
	a = m.M
	if b == 0 {
		e = u
		f = 215
		goto a
	}
	dN = 225
	ay = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[132])))
	jy = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[123])))
	jz = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[39])))
	jA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[133])))
	F = Fn1415(m, ay+708928, jx, jy, jz, jA)
	a = m.M
	if F == 0 {
		w = dN
		x = b
		y = dL
		goto d
	}
	jB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jD = m.G23
	jE = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[134])))
	if jC != jD {
		goto aP
	}
	jF = m.Env.PyDict_SetItem(m, b, dO, F)
	a = m.M
	dP = jF
aQ:
	dQ = 0
	if dQ <= dP {
		goto aR
	}
	i = dN
	j = b
	k = F
	l = dQ
	goto b
aP:
	jG = m.Env.PyObject_SetItem(m, b, dO, F)
	a = m.M
	dP = jG
	goto aQ
aR:
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto B
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	dT = 246
	az = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[135])))
	jI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[123])))
	jJ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[39])))
	jK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[136])))
	G = Fn1415(m, az+708944, jH, jI, jJ, jK)
	a = m.M
	if G == 0 {
		B = dT
		goto e
	}
	jL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jN = m.G23
	jO = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[137])))
	if jM != jN {
		goto aS
	}
	jP = m.Env.PyDict_SetItem(m, b, dU, G)
	a = m.M
	dV = jP
aT:
	dW = 0
	if dV < dW {
		i = dT
		j = b
		k = G
		l = dW
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto C
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	if dY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	dZ = 260
	aA = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[138])))
	jS = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[123])))
	jT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[39])))
	jU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[139])))
	H = Fn1415(m, aA+708960, jR, jS, jT, jU)
	a = m.M
	if H == 0 {
		B = dZ
		goto e
	}
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jX = m.G23
	jY = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[140])))
	if jW != jX {
		goto aU
	}
	jZ = m.Env.PyDict_SetItem(m, b, d0, H)
	a = m.M
	d1 = jZ
aV:
	d2 = 0
	if d1 < d2 {
		i = dZ
		j = b
		k = H
		l = d2
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d3 {
		goto D
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d4
	if d4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	d5 = 274
	aB = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[141])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[123])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[39])))
	j4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[142])))
	I = Fn1415(m, aB+708976, j1, j2, j3, j4)
	a = m.M
	if I == 0 {
		B = d5
		goto e
	}
	j5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j7 = m.G23
	j8 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[143])))
	if j6 != j7 {
		goto aW
	}
	j9 = m.Env.PyDict_SetItem(m, b, d6, I)
	a = m.M
	d7 = j9
aX:
	d8 = 0
	if d7 < d8 {
		i = d5
		j = b
		k = I
		l = d8
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d9 {
		goto E
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ea
	if ea != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	eb = 333
	aC = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[144])))
	kc = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[123])))
	kd = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[39])))
	ke = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[145])))
	J = Fn1415(m, aC+708992, kb, kc, kd, ke)
	a = m.M
	if J == 0 {
		B = eb
		goto e
	}
	kf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kh = m.G23
	ki = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[146])))
	if kg != kh {
		goto aY
	}
	kj = m.Env.PyDict_SetItem(m, b, ec, J)
	a = m.M
	ed = kj
aZ:
	ee = 0
	if ed < ee {
		i = eb
		j = b
		k = J
		l = ee
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto F
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	eh = 365
	aD = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[147])))
	km = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[123])))
	kn = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[39])))
	ko = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[148])))
	K = Fn1415(m, aD+709008, kl, km, kn, ko)
	a = m.M
	if K == 0 {
		B = eh
		goto e
	}
	kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kr = m.G23
	ks = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[149])))
	if kq != kr {
		goto a0
	}
	kt = m.Env.PyDict_SetItem(m, b, ei, K)
	a = m.M
	ej = kt
a1:
	ek = 0
	if ej < ek {
		i = eh
		j = b
		k = K
		l = ek
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < el {
		goto G
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = em
	if em != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	en = 403
	aE = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[150])))
	kw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[123])))
	kx = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[39])))
	ky = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[151])))
	L = Fn1415(m, aE+709024, kv, kw, kx, ky)
	a = m.M
	if L == 0 {
		B = en
		goto e
	}
	kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kB = m.G23
	kC = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[152])))
	if kA != kB {
		goto a2
	}
	kD = m.Env.PyDict_SetItem(m, b, eo, L)
	a = m.M
	ep = kD
a3:
	eq = 0
	if ep < eq {
		i = en
		j = b
		k = L
		l = eq
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < er {
		goto H
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = es
	if es != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	et = 426
	aF = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[153])))
	kG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[123])))
	kH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[39])))
	kI = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[154])))
	D = Fn1415(m, aF+709040, kF, kG, kH, kI)
	a = m.M
	if D == 0 {
		B = et
		goto e
	}
	kJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	kK = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = bG
	eu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eu {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eu + 1
a4:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kM = m.G23
	kN = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[156])))
	if kL != kM {
		goto a5
	}
	kO = m.Env.PyDict_SetItem(m, b, ev, D)
	a = m.M
	ew = kO
a6:
	ex = 0
	if ew < ex {
		i = et
		j = b
		k = D
		l = ex
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ey {
		goto I
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ez
	if ez != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	eA = 463
	aG = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[157])))
	kR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[123])))
	kS = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[39])))
	kT = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[158])))
	N = Fn1415(m, aG+709056, kQ, kR, kS, kT)
	a = m.M
	if N == 0 {
		B = eA
		goto e
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kW = m.G23
	kX = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[159])))
	if kV != kW {
		goto a7
	}
	kY = m.Env.PyDict_SetItem(m, b, eB, N)
	a = m.M
	eC = kY
a8:
	eD = 0
	if eC < eD {
		i = eA
		j = b
		k = N
		l = eD
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eE {
		goto J
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eF
	if eF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	eG = 467
	aH = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[160])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[123])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[39])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[161])))
	O = Fn1415(m, aH+709072, k0, k1, k2, k3)
	a = m.M
	if O == 0 {
		B = eG
		goto e
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k6 = m.G23
	k7 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[162])))
	if k5 != k6 {
		goto a9
	}
	k8 = m.Env.PyDict_SetItem(m, b, eH, O)
	a = m.M
	eI = k8
ba:
	eJ = 0
	if eI < eJ {
		i = eG
		j = b
		k = O
		l = eJ
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eK {
		goto K
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eL
	if eL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	eM = 471
	aI = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[163])))
	lb = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[123])))
	lc = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[39])))
	ld = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[164])))
	P = Fn1415(m, aI+709088, la, lb, lc, ld)
	a = m.M
	if P == 0 {
		B = eM
		goto e
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lg = m.G23
	lh = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[165])))
	if lf != lg {
		goto bb
	}
	li = m.Env.PyDict_SetItem(m, b, eN, P)
	a = m.M
	eO = li
bc:
	eP = 0
	if eO < eP {
		i = eM
		j = b
		k = P
		l = eP
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eQ {
		goto L
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eR
	if eR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	eS = 475
	aJ = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[166])))
	ll = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[123])))
	lm = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[39])))
	ln = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[167])))
	E = Fn1415(m, aJ+709104, lk, ll, lm, ln)
	a = m.M
	if E == 0 {
		B = eS
		goto e
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	lp = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bH
	eT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eT + 1
bd:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lr = m.G23
	ls = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[169])))
	if lq != lr {
		goto be
	}
	lt = m.Env.PyDict_SetItem(m, b, eU, E)
	a = m.M
	eV = lt
bf:
	eW = 0
	if eV < eW {
		i = eS
		j = b
		k = E
		l = eW
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto M
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	eZ = 495
	aK = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[170])))
	lw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[123])))
	lx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[39])))
	ly = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[171])))
	Q = Fn1415(m, aK+709120, lv, lw, lx, ly)
	a = m.M
	if Q == 0 {
		B = eZ
		goto e
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lB = m.G23
	lC = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[172])))
	if lA != lB {
		goto bg
	}
	lD = m.Env.PyDict_SetItem(m, b, e0, Q)
	a = m.M
	e1 = lD
bh:
	e2 = 0
	if e1 < e2 {
		i = eZ
		j = b
		k = Q
		l = e2
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto N
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	e5 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[42])))
	lG = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[130])))
	e6 = 215
	lH = m.G10
	af = Fn1417(m, lH, lG, lF, b)
	a = m.M
	if af == 0 {
		B = e6
		goto e
	}
	lI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	e7 = 0
	e8 = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[39])))
	lK = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[130])))
	lL = m.Env.PyDict_SetItem(m, lJ, lK, af)
	a = m.M
	if lL < e7 {
		i = e6
		j = b
		k = af
		l = e7
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e9 {
		goto O
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fa
	if fa != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	fb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fb {
		goto P
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fc
	if fc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
P:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[130])))
	ao = Fn1418(m, lN)
	a = m.M
	if ao != 0 {
		goto bi
	}
	e = u
	f = 518
	goto a
e:
	f3 = 0
	i = B
	j = b
	k = f3
	l = f3
	goto b
aS:
	jQ = m.Env.PyObject_SetItem(m, b, dU, G)
	a = m.M
	dV = jQ
	goto aT
aU:
	j0 = m.Env.PyObject_SetItem(m, b, d0, H)
	a = m.M
	d1 = j0
	goto aV
aW:
	ka = m.Env.PyObject_SetItem(m, b, d6, I)
	a = m.M
	d7 = ka
	goto aX
aY:
	kk = m.Env.PyObject_SetItem(m, b, ec, J)
	a = m.M
	ed = kk
	goto aZ
a0:
	ku = m.Env.PyObject_SetItem(m, b, ei, K)
	a = m.M
	ej = ku
	goto a1
a2:
	kE = m.Env.PyObject_SetItem(m, b, eo, L)
	a = m.M
	ep = kE
	goto a3
a5:
	kP = m.Env.PyObject_SetItem(m, b, ev, D)
	a = m.M
	ew = kP
	goto a6
a7:
	kZ = m.Env.PyObject_SetItem(m, b, eB, N)
	a = m.M
	eC = kZ
	goto a8
a9:
	k9 = m.Env.PyObject_SetItem(m, b, eH, O)
	a = m.M
	eI = k9
	goto ba
bb:
	lj = m.Env.PyObject_SetItem(m, b, eN, P)
	a = m.M
	eO = lj
	goto bc
be:
	lu = m.Env.PyObject_SetItem(m, b, eU, E)
	a = m.M
	eV = lu
	goto bf
bg:
	lE = m.Env.PyObject_SetItem(m, b, e0, Q)
	a = m.M
	e1 = lE
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ao
	fd = 518
	fe = 0
	v = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if v == 0 {
		ff = 0
		q = fd
		p = ao
		r = ff
		s = ff
		t = fe
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fg {
		goto Q
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fh
	if fh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fi {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fi + 1
bj:
	h = Fn1419(m, v)
	a = m.M
	if h == 0 {
		q = fd
		p = v
		r = v
		s = 0
		t = fe
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fj {
		goto R
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fk
	if fk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	n = Fn1420(m, h)
	a = m.M
	if n == 0 {
		a7 = 518
		a8 = v
		a9 = h
		ba = 0
		goto aM
	}
	a6 = 518
	bI = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[173])))
	lO = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[123])))
	lP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[174])))
	d = Fn1416(m, n, h, fl, fl, lO, lP)
	a = m.M
	if d == 0 {
		i = a6
		j = n
		k = v
		l = h
		goto b
	}
	if h == v {
		goto bk
	}
	lQ = m.G1
	lR = m.Env.PyDict_SetItemString(m, d, lQ+79663, v)
	a = m.M
	if lR < 0 {
		q = a6
		p = n
		r = v
		s = h
		t = d
		goto c
	}
bk:
	fm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fm {
		goto S
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fn
	if fn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	aL = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[175])))
	lT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[123])))
	lU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[39])))
	lV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[176])))
	R = Fn1415(m, aL+709136, lS, lT, lU, lV)
	a = m.M
	if R == 0 {
		q = 520
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	lW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lY = m.G23
	lZ = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[134])))
	if lX != lY {
		goto bl
	}
	l1 = m.Env.PyDict_SetItem(m, d, fo, R)
	a = m.M
	fp = l1
bm:
	if 0 <= fp {
		goto bn
	}
	q = 520
	p = n
	r = R
	s = h
	t = d
	goto c
bl:
	l2 = m.Env.PyObject_SetItem(m, d, fo, R)
	a = m.M
	fp = l2
	goto bm
bn:
	fq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fq {
		goto T
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fr
	if fr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	aM = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[177])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[123])))
	l5 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[39])))
	l6 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[178])))
	S = Fn1415(m, aM+709152, l3, l4, l5, l6)
	a = m.M
	if S == 0 {
		q = 527
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	l7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l9 = m.G23
	ma = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[179])))
	if l8 != l9 {
		goto bo
	}
	mb = m.Env.PyDict_SetItem(m, d, fs, S)
	a = m.M
	ft = mb
bp:
	if 0 <= ft {
		goto bq
	}
	q = 527
	p = n
	r = S
	s = h
	t = d
	goto c
bo:
	mc = m.Env.PyObject_SetItem(m, d, fs, S)
	a = m.M
	ft = mc
	goto bp
bq:
	fu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fu {
		goto U
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fv
	if fv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	aN = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[180])))
	me = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[123])))
	mf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[39])))
	mg = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[181])))
	T = Fn1415(m, aN+709168, md, me, mf, mg)
	a = m.M
	if T == 0 {
		q = 530
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mj = m.G23
	mk = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[182])))
	if mi != mj {
		goto br
	}
	ml = m.Env.PyDict_SetItem(m, d, fw, T)
	a = m.M
	fx = ml
bs:
	if 0 <= fx {
		goto bt
	}
	q = 530
	p = n
	r = T
	s = h
	t = d
	goto c
br:
	mm = m.Env.PyObject_SetItem(m, d, fw, T)
	a = m.M
	fx = mm
	goto bs
bt:
	fy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	aO = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[183])))
	mo = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[123])))
	mp = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[39])))
	mq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[184])))
	U = Fn1415(m, aO+709184, mn, mo, mp, mq)
	a = m.M
	if U == 0 {
		q = 539
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mt = m.G23
	mu = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[185])))
	if ms != mt {
		goto bu
	}
	mv = m.Env.PyDict_SetItem(m, d, fA, U)
	a = m.M
	fB = mv
bv:
	if 0 <= fB {
		goto bw
	}
	q = 539
	p = n
	r = U
	s = h
	t = d
	goto c
bu:
	mw = m.Env.PyObject_SetItem(m, d, fA, U)
	a = m.M
	fB = mw
	goto bv
bw:
	fC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	aP = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[186])))
	my = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[123])))
	mz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[39])))
	mA = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[187])))
	V = Fn1415(m, aP+709200, mx, my, mz, mA)
	a = m.M
	if V == 0 {
		q = 546
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mD = m.G23
	mE = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[188])))
	if mC != mD {
		goto bx
	}
	mF = m.Env.PyDict_SetItem(m, d, fE, V)
	a = m.M
	fF = mF
by:
	if 0 <= fF {
		goto bz
	}
	q = 546
	p = n
	r = V
	s = h
	t = d
	goto c
bx:
	mG = m.Env.PyObject_SetItem(m, d, fE, V)
	a = m.M
	fF = mG
	goto by
bz:
	fG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fG {
		goto X
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fH
	if fH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
X:
	aQ = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[189])))
	mI = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[123])))
	mJ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[39])))
	mK = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[190])))
	W = Fn1415(m, aQ+709216, mH, mI, mJ, mK)
	a = m.M
	if W == 0 {
		q = 554
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mN = m.G23
	mO = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[191])))
	if mM != mN {
		goto bA
	}
	mP = m.Env.PyDict_SetItem(m, d, fI, W)
	a = m.M
	fJ = mP
bB:
	if 0 <= fJ {
		goto bC
	}
	q = 554
	p = n
	r = W
	s = h
	t = d
	goto c
bA:
	mQ = m.Env.PyObject_SetItem(m, d, fI, W)
	a = m.M
	fJ = mQ
	goto bB
bC:
	fK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fK {
		goto Y
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fL
	if fL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	aR = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[192])))
	mS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[123])))
	mT = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[39])))
	mU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[193])))
	X = Fn1415(m, aR+709232, mR, mS, mT, mU)
	a = m.M
	if X == 0 {
		q = 561
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mX = m.G23
	mY = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[194])))
	if mW != mX {
		goto bD
	}
	mZ = m.Env.PyDict_SetItem(m, d, fM, X)
	a = m.M
	fN = mZ
bE:
	if 0 <= fN {
		goto bF
	}
	q = 561
	p = n
	r = X
	s = h
	t = d
	goto c
bD:
	m0 = m.Env.PyObject_SetItem(m, d, fM, X)
	a = m.M
	fN = m0
	goto bE
bF:
	fO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fO {
		goto Z
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fP
	if fP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[173])))
	ag = Fn1417(m, n, m2, h, d)
	a = m.M
	if ag == 0 {
		q = a6
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	m3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	fQ = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[39])))
	m5 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[173])))
	m6 = m.Env.PyDict_SetItem(m, m4, m5, ag)
	a = m.M
	if m6 < 0 {
		q = a6
		p = n
		r = ag
		s = h
		t = d
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fR {
		goto aa
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fS
	if fS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aa:
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fT {
		goto ab
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fU
	if fU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	fV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fV {
		goto ac
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fW
	if fW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	fX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fX {
		goto ad
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fY
	if fY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		goto g
	}
	fZ = 0
	f0 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[39])))
	m8 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[195])))
	m9 = m.Env.PyDict_SetItem(m, m7, m8, ap)
	a = m.M
	if !(fZ <= m9) {
		bb = 1
		bc = ap
		bd = fZ
		goto aN
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto f
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
ai:
	nh = m.Env.PyErr_Occurred(m)
	a = m.M
	if nh != 0 {
		goto f
	}
	ni = m.G1
	nj = m.G3
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	m.Env.PyErr_SetString(m, nk, ni+40453)
	a = m.M
	goto f
ak:
	gl = 0
	goto al
}
func Fn11597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cD, kH, b, d, cE, al, aS, kI, cF, P, kJ, d8, cG, d9, cH, ea int32
	var kK, Q, R, S, eb, ec, ed, ee, kL, kM, kN, kO, c, bO, kP, kQ int32
	var kR, ef, eg, eh, ei, ej, ek, el, kS, em, kT, kU, kV, kW, aT, cI int32
	var en, eo, kX, ep, eq, kY, kZ, aU, k0, er, es, et, k1, k2, k3, k4 int32
	var k5, eu, k6, ev, k7, aV, ew, k8, ex, ey, bP, ez, k9, la, lb, eA int32
	var lc, z, eB, ld, le, am, cJ, eC, eD, eE, lf, lg, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, eF, eG, ly int32
	var an, T, lz, eH, lA, lB, lC, lD, lE, bQ, bR, eI, eJ, eK, eL, ao int32
	var eM, aW, eN, lF, cK, eO, eP, eQ, eR, eS, eT, bS, lG, eU, lH, lI int32
	var lJ, aX, cL, eV, eW, lK, eX, lL, lM, lN, lO, lP, eY, lQ, eZ, lR int32
	var aY, e0, lS, e1, e2, bT, e3, lT, lU, lV, e4, lW, p, e5, lX, lY int32
	var ap, cM, e6, e7, e8, lZ, l3, l4, l5, l6, l7, l8, l9, e9, fa, ma int32
	var U, fb, cN, A, fc, fd, mb, fe, mc, md, me, cO, cP, ff, mf, fg int32
	var mg, mh, mi, mj, fh, mk, ml, mm, mn, fi, mo, mp, mq, mr, fj, ms int32
	var mt, mu, mv, mw, bU, cQ, fk, fl, fm, fn, fo, aq, fp, aZ, mx, my int32
	var mz, cR, fq, fr, fs, ft, fu, fv, cS, mA, fw, mB, mC, mD, a0, cT int32
	var fx, fy, mE, fz, mF, mG, mH, mI, mJ, fA, mK, fB, mL, a1, fC, mM int32
	var fD, bV, fE, mN, mO, mP, fF, mQ, u, fG, mR, mS, ar, cU, fH, fI int32
	var fJ, mT, mU, mV, mW, mX, mY, mZ, m0, fK, fL, m1, V, fM, K, bW int32
	var fN, fO, m2, fP, m3, m4, m5, fQ, m6, fR, m7, m8, m9, na, nb, cV int32
	var cW, fS, fT, fU, fV, fW, as, fX, a2, nc, nd, cX, fY, fZ, f0, f1 int32
	var cY, f2, f3, f4, f5, ne, f6, nf, ng, nh, a3, cZ, f7, f8, ni, f9 int32
	var nj, nk, nl, nm, nn, ga, no, gb, np, a4, gc, gd, nq, ge, gf, nr int32
	var gg, ns, nt, a5, c0, c1, at, gh, gi, c2, nu, nv, gj, gk, gl, gm int32
	var c3, nw, nx, c4, a6, ny, gn, nz, nA, nB, gp, nC, gq, nD, nE, nF int32
	var a7, c5, gr, gs, nG, gt, nH, nI, nJ, nK, nL, gu, nM, gv, nN, a8 int32
	var gw, gx, nO, gy, gz, nP, gA, nQ, nR, a9, c6, c7, au, gB, gC, c8 int32
	var nS, nT, gD, gE, gF, gG, c9, nU, nV, da, ba, nW, gH, nX, nY, nZ int32
	var gI, n0, gJ, n1, n2, n3, bb, db, gK, gL, n4, gM, n5, n6, n7, n8 int32
	var n9, gN, oa, gO, ob, bc, gP, gQ, oc, gR, gS, od, oe, of, og, bd int32
	var dc, dd, av, gT, gU, de, oh, oi, gV, gW, gX, gY, df, oj, ok, dg int32
	var be, ol, gZ, om, on, bX, g0, oo, op, oq, g1, or, B, os, ot, bY int32
	var dh, g2, g3, g4, g5, g6, bf, di, g7, g, g8, g9, ha, ou, hb, W int32
	var ov, ow, l, L, hc, ox, oy, hd, he, bg, hf, oz, dj, bZ, hg, oA int32
	var hh, dk, hi, hj, bh, oB, oC, oD, oE, dl, hk, hl, oF, oG, oH, bi int32
	var hm, b0, hn, dm, ho, hp, hq, dn, hr, bj, bk, bl, hs, o, ht, hu int32
	var do, oI, b1, bm, oJ, oK, aw, oL, bn, hv, oM, oN, hw, hx, hy, hz int32
	var hA, hB, hC, hD, hE, hF, bo, n, h, C, ax, oO, oP, oQ, hG, oR int32
	var hH, hI, oS, hJ, oT, oU, oV, oW, bp, dp, hK, hL, oX, hM, oY, oZ int32
	var o0, o1, o2, hN, o3, hO, o4, bq, hP, hQ, o5, hR, o6, o7, o8, o9 int32
	var hS, pa, pb, ay, pc, dq, dr, az, pd, hT, hU, D, pe, pf, hV, pg int32
	var hW, hX, hY, b2, hZ, ph, pi, pj, pk, h0, pl, N, pm, pn, aA, br int32
	var h1, h2, ds, dt, h3, h4, bs, X, b3, b4, po, pp, du, h5, h6, pq int32
	var dv, b5, pr, ps, pt, dw, bt, pu, h7, pv, pw, h8, px, h9, py, ia int32
	var pz, pA, pB, bu, dx, ib, ic, pC, id, pD, pE, pF, pG, pH, ie, pI int32
	var ig, pJ, bv, ih, ii, pK, ij, pL, pM, pN, ik, pO, il, pP, pQ, aB int32
	var pR, dy, dz, pS, aC, im, in, dA, pT, pU, io, pV, ip, iq, ir, b6 int32
	var is, pW, pX, pY, pZ, it, p0, E, p1, p2, aD, aE, iu, iv, dB, dC int32
	var iw, ix, bw, Y, b7, b8, p3, p4, b9, iy, iz, bx, p5, dD, p6, p7 int32
	var dE, p8, by, p9, iA, qa, qb, iB, qc, iC, qd, qe, qf, bz, dF, iD int32
	var iE, qg, iF, qh, qi, qj, qk, ql, iG, qm, iH, qn, bA, iI, iJ, qo int32
	var iK, qp, iL, qq, qr, aF, qs, dG, dH, aG, qt, iM, iN, F, qu, qv int32
	var iO, qw, iP, iQ, iR, ca, iS, qx, qy, qz, qA, dI, qB, qC, aH, qD int32
	var iT, iU, iV, iW, qE, iX, qF, O, qG, qH, aI, bB, iY, iZ, dJ, dK int32
	var i0, i1, bC, Z, cb, cc, qI, qJ, dL, i2, i3, qK, dM, cd, qL, qM int32
	var qN, dN, bD, qO, i4, qP, i, j, k, dO, dP, dQ, i5, qQ, qR, qS int32
	var qT, i6, i7, i8, ce, i9, qU, qV, qW, ja, jb, qX, v, qY, jc, jd int32
	var cf, je, qZ, q0, q1, jf, q2, G, q3, q4, cg, dR, jg, jh, ji, jj int32
	var jk, dS, jl, bE, jm, jn, jo, jp, jq, jr, js, jt, q5, dT, ju, q6 int32
	var q7, bF, jv, dU, dV, jw, jx, q8, q9, ra, rb, jy, jz, jA, jB, rc int32
	var dW, jC, rd, re, bG, rf, aJ, dX, jD, jE, jF, dY, jG, jH, rg, rh int32
	var bH, bI, jI, jJ, dZ, d0, jK, jL, ch, bJ, aa, ci, jM, jN, jO, jP int32
	var jQ, jR, jS, bK, bL, ri, rj, d1, bM, jT, jU, d2, d3, jV, jW, aK int32
	var aL, aM, aN, d4, d5, cj, jX, jY, d6, rk, rl, rm, rn, ro, q, r int32
	var s, t, jZ, j0, j1, j2, j3, ck, e, f, w, x, y, cl, cm, cn int32
	var co, bN, ab, ac, ad, ae, H, I, af, J, aO, cp, j4, j5, cq, j6 int32
	var j7, cr, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, aP, aQ, aR, cs int32
	var ct, cu, cv, d7, ki, kj, kk, kl, km, kn, ko, cw, cx, cy, cz, cA int32
	var cB, kp, kq, cC, ag, ah, ai, aj, ak, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA int32
	var rp, rq, kB, kC, rr, rs, kD, kE, rt, ru, rv, kF, kG int64
	var rw, rx, ry float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lb, lC, lV, me, mi, mm, mq, mu, mP, m5, m9, oq, oE, oH, pj, pY
	_, _, _, _ = qz, qW, q1, ro
	cD = 0
	kH = m.G0
	b = kH - 368
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cD
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cE = b + 320 | 4
	al = b + 324
	aS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	cF = kI
bn:
	P = *(*int32)(unsafe.Add(a, uint32(cF)))
	if P == 0 {
		goto bo
	}
	kJ = m.G5
	if P != kJ {
		goto bp
	}
bo:
	d8 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if d8 != 0 {
		cF = d8
		goto bn
	}
	cG = 0
	Q = cG
	R = cG
	S = cG
bq:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	if ed == 0 {
		goto ao
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if ee == 0 {
		goto ao
	}
	kL = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = kL
ap:
	if c != 0 {
		goto br
	}
	bO = 0
	Fn11524(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bO
	kP = m.G36
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn11533(m, aS, kQ)
	a = m.M
	if kR != 0 {
		goto bs
	}
	Fn11536(m, aS, R, Q, S)
	a = m.M
	e = bO
	f = 31
a:
	w = 0
	x = e
	y = f
d:
	cl = 0
	cm = w
	cn = x
	co = y
D:
	bN = 0
	ab = bN
	ac = bN
	ad = bN
	ae = bN
	H = cl
	I = cm
	af = bN
	J = cn
	aO = co
g:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cp == 0 {
		goto E
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < j4 {
		goto E
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = j5
	if j5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
E:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if cq == 0 {
		goto F
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j6 {
		goto F
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j7
	if j7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
F:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if cr == 0 {
		goto G
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j8 {
		goto G
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j9
	if j9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
G:
	if H == 0 {
		goto H
	}
	ka = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ka {
		goto H
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kb
	if kb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	if I == 0 {
		goto I
	}
	kc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kc {
		goto I
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kd
	if kd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	if J == 0 {
		goto J
	}
	ke = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ke {
		goto J
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kf
	if kf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	kg = m.G1
	Fn11534(m, kg+65265, aO, kg+2414)
	a = m.M
	kh = 0
	if c != 0 {
		cw = kh
		cx = ab
		cy = ac
		cz = ad
		cA = ae
		cB = af
		goto aq
	}
	cC = kh
	ag = ab
	ah = ac
	ai = ad
	aj = ae
	ak = af
K:
	if ak == 0 {
		goto L
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kr {
		goto L
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ks
	if ks != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	if ai == 0 {
		goto M
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kt {
		goto M
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ku
	if ku != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
M:
	if ag == 0 {
		goto N
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kv {
		goto N
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kw
	if kw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	if ah == 0 {
		goto O
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kx {
		goto O
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ky
	if ky != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	if aj == 0 {
		goto P
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kz {
		goto P
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kA
	if kA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
P:
	m.G0 = b + 368
	return cC
bp:
	d9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d9 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = d9 + 1
bt:
	cH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ea {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ea + 1
bu:
	kK = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Q = P
	R = cH
	S = kK
	goto bq
ao:
	if ec == 0 {
		goto bv
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if kM != 0 {
		kN = Fn11598(m, l1, l2)
		a = m.M
		c = kN
		goto ap
	}
bv:
	kO = Fn11599(m, l1, l2)
	a = m.M
	c = kO
	goto ap
aq:
	kp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kp {
		cC = cw
		ag = cx
		ah = cy
		ai = cz
		aj = cA
		ak = cB
		goto K
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kq
	if kq != 0 {
		cC = cw
		ag = cx
		ah = cy
		ai = cz
		aj = cA
		ak = cB
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cC = cw
	ag = cx
	ah = cy
	ai = cz
	aj = cA
	ak = cB
	goto K
ar:
	*(*int32)(unsafe.Add(a, uint32(kn))) = 0
	cw = ki
	cx = kj
	cy = kk
	cz = kl
	cA = km
	cB = ko
	goto aq
l:
	d7 = 0
	ki = cs
	kj = d7
	kk = d7
	kl = ct
	km = d7
	kn = cu
	ko = cv
	goto ar
e:
	cs = aP
	ct = 0
	cu = aQ
	cv = aR
	goto l
as:
	ck = 0
	ab = ck
	ac = ck
	ad = ck
	ae = ck
	H = jZ
	I = j0
	af = j1
	J = j2
	aO = j3
	goto g
c:
	jZ = 0
	j0 = q
	j1 = r
	j2 = s
	j3 = t
	goto as
Q:
	jX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jX {
		goto at
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jY
	if jY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d6
	rk = Fn11608(m)
	a = m.M
	if rk != 0 {
		q = cj
		r = g
		s = d6
		t = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d5
	rl = m.G1
	rm = m.G39
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = m.Env.PyErr_Format(m, rn, rl+49410, b+304)
	a = m.M
	q = cj
	r = g
	s = d6
	t = L
	goto c
f:
	ab = n
	ac = h
	ad = C
	ae = 0
	H = aK
	I = aL
	af = g
	J = aM
	aO = aN
	goto g
au:
	if i5 != 0 {
		goto bw
	}
	qQ = m.G33
	if h == qQ {
		goto av
	}
	qR = m.G34
	if h == qR {
		goto av
	}
	qS = m.G5
	if h != qS {
		goto bx
	}
av:
	qT = m.G33
	i8 = base.B2i32(h == qT)
by:
	if i8 == 0 {
		goto bz
	}
bw:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ce != 0 {
		goto bA
	}
	i9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = i9 + 13226
	qU = m.G9
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = m.Env.PyErr_Format(m, qV, i9+59457, b+256)
	a = m.M
	ja = 0
	aK = ja
	aL = ja
	aM = ax
	aN = 53
	goto f
R:
	q = dO
	r = dP
	s = 0
	t = dQ
	goto c
b:
	q = 0
	r = i
	s = j
	t = k
	goto c
m:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bX != 0 {
		goto bB
	}
	g0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g0 + 40373
	oo = m.G9
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, g0+59457, b+176)
	a = m.M
	e = 0
	f = 49
	goto a
n:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[196])))
	bd = Fn11603(m, l2, og, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bd
	dc = 46
	dd = 0
	if bd == dd {
		e = dd
		f = dc
		goto a
	}
	av = Fn11604(m, l1, b+364, b+352)
	a = m.M
	if av == 0 {
		e = dd
		f = dc
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gT {
		goto aw
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gU
	if gU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aw:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = de
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[197])))
	gV = Fn11605(m, av, oi)
	a = m.M
	if gV < de {
		w = av
		x = de
		y = dc
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gW {
		goto ax
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gX
	if gX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	if gV == 0 {
		goto m
	}
	gY = 47
	df = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[196])))
	dg = Fn11603(m, l2, ok, 5)
	a = m.M
	if dg == df {
		e = df
		f = gY
		goto a
	}
	be = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = be
	if be == 0 {
		w = dg
		x = df
		y = gY
		goto d
	}
	ol = m.G34
	gZ = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < gZ {
		goto bC
	}
	om = m.G34
	*(*int32)(unsafe.Add(a, uint32(om))) = gZ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = dg
	on = m.G34
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = on
	aP = be
	aQ = b + 352
	aR = 0
	goto e
ay:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[198])))
	if c != oe {
		goto m
	}
	goto n
az:
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n2 = m.G15
	if n1 != n2 {
		goto bD
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n3 != 1 {
		goto bE
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	db = bb & 32
	gK = int32(uint32(bb)>>2) & 7
	if gK == 1 {
		goto bF
	}
	if gK != 2 {
		goto bG
	}
	if db == 0 {
		goto bH
	}
	if bb&64 != 0 {
		goto bI
	}
	gL = 28
bJ:
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+gL))))
	bc = n4
o:
	if bc == 102 {
		gP = 1
		goto bK
	}
bE:
	gP = 0
bK:
	gS = gP
bL:
	if gS == 0 {
		goto m
	}
	goto n
p:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[199])))
	a9 = Fn11603(m, l2, nR, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a9
	c6 = 44
	c7 = 0
	if a9 == c7 {
		e = c7
		f = c6
		goto a
	}
	au = Fn11604(m, l1, b+364, b+352)
	a = m.M
	if au == 0 {
		e = c7
		f = c6
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gB {
		goto aA
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gC
	if gC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aA:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c8
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[200])))
	gD = Fn11605(m, au, nT)
	a = m.M
	if gD < c8 {
		w = au
		x = c8
		y = c6
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gE {
		goto aB
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gF
	if gF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aB:
	if gD == 0 {
		goto bM
	}
	gG = 45
	c9 = 0
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[199])))
	da = Fn11603(m, l2, nV, 4)
	a = m.M
	if da == c9 {
		e = c9
		f = gG
		goto a
	}
	ba = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ba
	if ba == 0 {
		w = da
		x = c9
		y = gG
		goto d
	}
	nW = m.G33
	gH = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < gH {
		goto bN
	}
	nX = m.G33
	*(*int32)(unsafe.Add(a, uint32(nX))) = gH + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = da
	nY = m.G33
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = nY
	aP = ba
	aQ = b + 352
	aR = 0
	goto e
aC:
	nD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nE = m.G15
	if nD != nE {
		goto bO
	}
	nF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nF != 1 {
		goto bP
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c5 = a7 & 32
	gr = int32(uint32(a7)>>2) & 7
	if gr == 1 {
		goto bQ
	}
	if gr != 2 {
		goto bR
	}
	if c5 == 0 {
		goto bS
	}
	if a7&64 != 0 {
		goto bT
	}
	gs = 28
bU:
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(c+gs))))
	a8 = nG
q:
	if a8 == 116 {
		gw = 1
		goto bV
	}
bP:
	gw = 0
bV:
	gz = gw
bW:
	if gz != 0 {
		goto p
	}
	nP = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[198])))
	if c != gA {
		gJ = gA
		goto az
	}
	goto n
S:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[199])))
	a5 = Fn11603(m, l2, nt, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a5
	c0 = 42
	c1 = 0
	if a5 == c1 {
		e = c1
		f = c0
		goto a
	}
	at = Fn11604(m, l1, b+364, b+352)
	a = m.M
	if at == 0 {
		e = c1
		f = c0
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gh {
		goto aD
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gi
	if gi != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aD:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c2
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[201])))
	gj = Fn11605(m, at, nv)
	a = m.M
	if gj < c2 {
		w = at
		x = c2
		y = c0
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gk {
		goto aE
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gl
	if gl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aE:
	if gj == 0 {
		goto bX
	}
	gm = 43
	c3 = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[199])))
	c4 = Fn11603(m, l2, nx, 4)
	a = m.M
	if c4 == c3 {
		e = c3
		f = gm
		goto a
	}
	a6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a6
	if a6 == 0 {
		w = c4
		x = c3
		y = gm
		goto d
	}
	ny = m.G5
	gn = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < gn {
		goto bY
	}
	nz = m.G5
	*(*int32)(unsafe.Add(a, uint32(nz))) = gn + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = c4
	nA = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = nA
	aP = a6
	aQ = b + 352
	aR = 0
	goto e
T:
	ne = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[202])))
	if c == f6 {
		goto S
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ng = m.G15
	if nf != ng {
		goto bZ
	}
	nh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nh != 1 {
		goto b0
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cZ = a3 & 32
	f7 = int32(uint32(a3)>>2) & 7
	if f7 == 1 {
		goto b1
	}
	if f7 != 2 {
		goto b2
	}
	if cZ == 0 {
		goto b3
	}
	if a3&64 != 0 {
		goto b4
	}
	f8 = 28
b5:
	ni = int32(*(*uint16)(unsafe.Add(a, uint32(c+f8))))
	a4 = ni
r:
	if a4 == 110 {
		gc = 1
		goto b6
	}
b0:
	gc = 0
b6:
	gf = gc
b7:
	if gf != 0 {
		goto S
	}
	nr = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[203])))
	if c != gg {
		gq = gg
		goto aC
	}
	goto p
b8:
	aP = cX
	aQ = b + 352
	aR = cY
	goto e
aF:
	i = f4
	j = 0
	k = f5
	goto b
s:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bV != 0 {
		goto b9
	}
	fE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fE + 4848
	mN = m.G9
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, fE+59457, b+128)
	a = m.M
	e = 0
	f = 41
	goto a
U:
	mA = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[204])))
	if c == fw {
		goto s
	}
	mB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mC = m.G15
	if mB != mC {
		goto ca
	}
	mD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mD != 1 {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cT = a0 & 32
	fx = int32(uint32(a0)>>2) & 7
	if fx == 1 {
		goto cb
	}
	if fx != 2 {
		goto cc
	}
	if cT == 0 {
		goto cd
	}
	if a0&64 != 0 {
		goto ce
	}
	fy = 28
cf:
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(c+fy))))
	a1 = mE
t:
	if a1 == 91 {
		goto s
	}
	goto T
cg:
	mf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mf != 0 {
		goto ch
	}
	fg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fg + 65294
	mg = m.G9
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, fg+59457, b+64)
	a = m.M
V:
	cl = p
	cm = A
	cn = 0
	co = 39
	goto D
W:
	ff = 0
	cl = cO
	cm = ff
	cn = ff
	co = cP
	goto D
u:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e2
	bT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bT != 0 {
		goto ci
	}
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e3 + 12713
	lT = m.G9
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, e3+59457, b+32)
	a = m.M
	e = e2
	f = 38
	goto a
X:
	lG = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[205])))
	if c == eU {
		goto u
	}
	lH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lI = m.G15
	if lH != lI {
		goto cj
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lJ != 1 {
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = aX & 32
	eV = int32(uint32(aX)>>2) & 7
	if eV == 1 {
		goto ck
	}
	if eV != 2 {
		goto cl
	}
	if cL == 0 {
		goto cm
	}
	if aX&64 != 0 {
		goto cn
	}
	eW = 28
co:
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(c+eW))))
	aY = lK
v:
	if aY == 123 {
		goto u
	}
	goto U
Y:
	lz = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if lz != 0 {
		goto cp
	}
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eH + 12309
	lA = m.G9
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, eH+59457, b+16)
	a = m.M
	cO = T
	cP = 36
	goto W
h:
	if an != 0 {
		T = an
		goto Y
	}
	e = 0
	f = 36
	goto a
cq:
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if eD != 0 {
		goto cr
	}
	eG = eF
cs:
	ly = m.Env.PyLong_FromLong(m, eG+1)
	a = m.M
	an = ly
	goto h
ct:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[205])))
	lp = m.G5
	if lo == lp {
		goto u
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[204])))
	if c == lr {
		goto s
	}
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[202])))
	lu = m.G5
	if lt == lu {
		goto S
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[203])))
	lx = m.G5
	if lw == lx {
		goto p
	}
	goto ay
Z:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ey
	bP = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bP != 0 {
		goto cu
	}
	ez = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ez + 51725
	k9 = m.G9
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, ez+59457, b)
	a = m.M
	e = ey
	f = 36
	goto a
cv:
	ew = 0
	k8 = m.Env.PyObject_RichCompare(m, c, em, int32(2))
	a = m.M
	ex = Fn11601(m, k8)
	a = m.M
	if ew <= ex {
		goto cw
	}
	e = ew
	f = 35
	goto a
i:
	if aV == 34 {
		goto Z
	}
	goto X
cx:
	if cI == 0 {
		goto cy
	}
	if aT&64 != 0 {
		goto cz
	}
	eu = 28
cA:
	ev = c + eu
cB:
	k7 = *(*int32)(unsafe.Add(a, uint32(ev)))
	aV = k7
	goto i
cC:
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(k4))))
	aV = k5
	goto i
cD:
	if cI == 0 {
		goto cE
	}
	if aT&64 != 0 {
		goto cF
	}
	et = 28
cG:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+et))))
	aV = k1
	goto i
bs:
	ep = m.G1
	Fn11534(m, ep+65265, 31, ep+2414)
	a = m.M
	Fn11535(m, aS, b+360, b+356, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l2
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eq
	kY = m.G37
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	aU = Fn11539(m, kZ, b+324, -2147483647)
	a = m.M
	if aU == eq {
		goto aa
	}
	k0 = m.G5
	Fn11600(m, aU, k0)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < er {
		goto aa
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = es
	if es != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aa:
	Fn11536(m, aS, R, Q, S)
	a = m.M
	e = bO
	f = 33
	goto a
br:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ef
	if R == ef {
		goto ab
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto ab
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	if Q == 0 {
		goto ac
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto ac
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	if S == 0 {
		goto ad
	}
	ek = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ek {
		goto ad
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = el
	if el != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	kS = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[206])))
	if c == em {
		goto Z
	}
	kT = m.G5
	if c == kT {
		goto ct
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kV = m.G15
	if kU != kV {
		goto cv
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kW != 1 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = aT & 32
	en = int32(uint32(aT)>>2) & 7
	if en == 1 {
		goto cD
	}
	if en != 2 {
		goto cx
	}
	if cI == 0 {
		goto cC
	}
	if aT&64 != 0 {
		goto cH
	}
	eo = 28
cI:
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(c+eo))))
	aV = kX
	goto i
cH:
	eo = 20
	goto cI
cE:
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	aV = k3
	goto i
cF:
	et = 20
	goto cG
cy:
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ev = k6
	goto cB
cz:
	eu = 20
	goto cA
cw:
	if ex == 0 {
		goto X
	}
	goto Z
cu:
	eA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eA {
		z = bP
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eA + 1
	lc = *(*int32)(unsafe.Add(a, uint32(d)+52))
	z = lc
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = z
	eB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ld = m.G11
	le = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[207])))
	if eB != ld {
		goto cK
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cJ&1 == 0 {
		goto cL
	}
	eC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eC {
		T = am
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eC + 1
	T = am
	goto Y
cK:
	lk = m.G12
	if eB != lk {
		goto cM
	}
	rw = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	ll = m.Env.PyFloat_FromDouble(m, base.F64_add(rw, float64(1)))
	a = m.M
	an = ll
	goto h
cL:
	eD = cJ & 2
	eE = int32(uint32(cJ) >> 3)
	if eE == 1 {
		goto cq
	}
	if eE != 2 {
		goto cN
	}
	rp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	rq = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	kB = rp<<30 | rq
	if eD != 0 {
		goto cO
	}
	kC = kB
cP:
	lf = m.Env.PyLong_FromLongLong(m, kC+1)
	a = m.M
	an = lf
	goto h
cN:
	lg = m.G11
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+48))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.T0[li].(func(*base.Module, int32, int32) int32)(m, l2, am)
	a = m.M
	an = lj
	goto h
cO:
	kC = 0 - kB
	goto cP
cM:
	lm = m.Env.PyNumber_Add(m, l2, am)
	a = m.M
	an = lm
	goto h
cr:
	eG = 0 - eF
	goto cs
cp:
	lD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lE = m.G32
	if lD == lE {
		goto cQ
	}
	ao = 0
	eM = cE
	aW = z
	eN = -2147483645
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ao
	lF = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lF
	cK = Fn11539(m, aW, eM, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cK
	if ao == 0 {
		goto ae
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eO {
		goto ae
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eP
	if eP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eQ {
		goto aG
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eR
	if eR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aG:
	eS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eS {
		goto aH
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eT
	if eT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aH:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bS
	if cK == bS {
		goto cS
	}
	aP = cK
	aQ = b + 352
	aR = bS
	goto e
cQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eI {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eI + 1
cT:
	eJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eJ {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eJ + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bR
	eK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eK {
		goto aI
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eL
	if eL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	ao = bQ
	eM = b + 320
	aW = bR
	eN = 4
	goto cR
cS:
	i = bS
	j = 0
	k = 36
	goto b
cj:
	e0 = 0
	lS = m.Env.PyObject_RichCompare(m, c, eU, int32(2))
	a = m.M
	e1 = Fn11601(m, lS)
	a = m.M
	if e0 <= e1 {
		goto cV
	}
	e = e0
	f = 37
	goto a
cl:
	if cL == 0 {
		goto cW
	}
	if aX&64 != 0 {
		goto cX
	}
	eY = 28
cY:
	eZ = c + eY
cZ:
	lR = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aY = lR
	goto v
cm:
	lO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(lO))))
	aY = lP
	goto v
ck:
	if cL == 0 {
		goto c0
	}
	if aX&64 != 0 {
		goto c1
	}
	eX = 28
c2:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(c+eX))))
	aY = lL
	goto v
cn:
	eW = 20
	goto co
c0:
	lM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(lM))))
	aY = lN
	goto v
c1:
	eX = 20
	goto c2
cW:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eZ = lQ
	goto cZ
cX:
	eY = 20
	goto cY
cV:
	if e1 == 0 {
		goto U
	}
	goto u
ci:
	e4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < e4 {
		p = bT
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = e4 + 1
	lW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	p = lW
c3:
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lX = m.G11
	lY = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[207])))
	if e5 != lX {
		goto c4
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cM&1 == 0 {
		goto c5
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e6 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = e6 + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ap
	fb = ap
c7:
	cN = 38
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		cO = p
		cP = cN
		goto W
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fc {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fc + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = fb
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l1
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fd
	mb = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if mb != 0 {
		goto cg
	}
	fe = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fe + 12309
	mc = m.G9
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, fe+59457, b+48)
	a = m.M
	cl = p
	cm = A
	cn = fd
	co = cN
	goto D
j:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = U
	if U != 0 {
		fb = U
		goto c7
	}
	cO = p
	cP = 38
	goto W
c9:
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if e7 != 0 {
		goto da
	}
	fa = e9
db:
	ma = m.Env.PyLong_FromLong(m, fa+1)
	a = m.M
	U = ma
	goto j
c4:
	l7 = m.G12
	if e5 != l7 {
		goto dc
	}
	rx = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	l8 = m.Env.PyFloat_FromDouble(m, base.F64_add(rx, float64(1)))
	a = m.M
	U = l8
	goto j
c5:
	e7 = cM & 2
	e8 = int32(uint32(cM) >> 3)
	if e8 == 1 {
		goto c9
	}
	if e8 != 2 {
		goto dd
	}
	rr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	rs = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	kD = rr<<30 | rs
	if e7 != 0 {
		goto de
	}
	kE = kD
df:
	lZ = m.Env.PyLong_FromLongLong(m, kE+1)
	a = m.M
	U = lZ
	goto j
dd:
	l3 = m.G11
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l2, ap)
	a = m.M
	U = l6
	goto j
de:
	kE = 0 - kD
	goto df
dc:
	l9 = m.Env.PyNumber_Add(m, l2, ap)
	a = m.M
	U = l9
	goto j
da:
	fa = 0 - e9
	goto db
ch:
	mj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if mj == 0 {
		fh = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = fh + 49113
		mk = m.G9
		ml = *(*int32)(unsafe.Add(a, uint32(mk)))
		mm = m.Env.PyErr_Format(m, ml, fh+59457, b+80)
		a = m.M
		goto V
	}
	mn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if mn == 0 {
		fi = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = fi + 49125
		mo = m.G9
		mp = *(*int32)(unsafe.Add(a, uint32(mo)))
		mq = m.Env.PyErr_Format(m, mp, fi+59457, b+96)
		a = m.M
		goto V
	}
	mr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mr == 0 {
		fj = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = fj + 41841
		ms = m.G9
		mt = *(*int32)(unsafe.Add(a, uint32(ms)))
		mu = m.Env.PyErr_Format(m, mt, fj+59457, b+112)
		a = m.M
		goto V
	}
	mv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mw = m.G32
	if mv == mw {
		goto dg
	}
	fo = -2147483642
	aq = 0
	fp = cE
	aZ = p
dh:
	mx = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(d)+8))
	rt = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rt
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = mz
	cR = Fn11539(m, aZ, fp, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cR
	if aq == 0 {
		goto af
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fs {
		goto aJ
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ft
	if ft != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aK:
	cS = 0
	if cR == cS {
		f4 = cS
		f5 = cN
		goto aF
	}
	aP = cR
	aQ = b + 352
	aR = cS
	goto e
dg:
	bU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bU
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fk {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fk + 1
di:
	fl = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fl {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fl + 1
dj:
	fm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fm {
		goto aL
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fn
	if fn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	fo = 7
	aq = bU
	fp = b + 320
	aZ = cQ
	goto dh
ca:
	fC = 0
	mM = m.Env.PyObject_RichCompare(m, c, fw, int32(2))
	a = m.M
	fD = Fn11601(m, mM)
	a = m.M
	if fC <= fD {
		goto dk
	}
	e = fC
	f = 40
	goto a
cc:
	if cT == 0 {
		goto dl
	}
	if a0&64 != 0 {
		goto dm
	}
	fA = 28
dn:
	fB = c + fA
do:
	mL = *(*int32)(unsafe.Add(a, uint32(fB)))
	a1 = mL
	goto t
cd:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(mI))))
	a1 = mJ
	goto t
cb:
	if cT == 0 {
		goto dp
	}
	if a0&64 != 0 {
		goto dq
	}
	fz = 28
dr:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(c+fz))))
	a1 = mF
	goto t
ce:
	fy = 20
	goto cf
dp:
	mG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	a1 = mH
	goto t
dq:
	fz = 20
	goto dr
dl:
	mK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fB = mK
	goto do
dm:
	fA = 20
	goto dn
dk:
	if fD == 0 {
		goto T
	}
	goto s
b9:
	fF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fF {
		u = bV
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fF + 1
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	u = mQ
ds:
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mR = m.G11
	mS = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[207])))
	if fG != mR {
		goto dt
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cU&1 == 0 {
		goto du
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fH {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fH + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ar
	fM = ar
dw:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = K
	bW = 41
	if K == 0 {
		fQ = bW
		goto aM
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fN {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fN + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = fM
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = l1
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fO
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if m2 == 0 {
		fP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = fP + 65294
		m3 = m.G9
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
		m5 = m.Env.PyErr_Format(m, m4, fP+59457, b+144)
		a = m.M
		w = u
		x = fO
		y = bW
		goto d
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if m6 != 0 {
		goto dy
	}
	fR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fR + 49102
	m7 = m.G9
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, fR+59457, b+160)
	a = m.M
	w = u
	x = 0
	y = bW
	goto d
aM:
	w = u
	x = 0
	y = fQ
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = V
	if V != 0 {
		fM = V
		goto dw
	}
	fQ = 41
	goto aM
dz:
	fK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if fI != 0 {
		goto dA
	}
	fL = fK
dB:
	m1 = m.Env.PyLong_FromLong(m, fL+1)
	a = m.M
	V = m1
	goto k
dt:
	mY = m.G12
	if fG != mY {
		goto dC
	}
	ry = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	mZ = m.Env.PyFloat_FromDouble(m, base.F64_add(ry, float64(1)))
	a = m.M
	V = mZ
	goto k
du:
	fI = cU & 2
	fJ = int32(uint32(cU) >> 3)
	if fJ == 1 {
		goto dz
	}
	if fJ != 2 {
		goto dD
	}
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	rv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	kF = ru<<30 | rv
	if fI != 0 {
		goto dE
	}
	kG = kF
dF:
	mT = m.Env.PyLong_FromLongLong(m, kG+1)
	a = m.M
	V = mT
	goto k
dD:
	mU = m.G11
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+48))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.T0[mW].(func(*base.Module, int32, int32) int32)(m, l2, ar)
	a = m.M
	V = mX
	goto k
dE:
	kG = 0 - kF
	goto dF
dC:
	m0 = m.Env.PyNumber_Add(m, l2, ar)
	a = m.M
	V = m0
	goto k
dA:
	fL = 0 - fK
	goto dB
dy:
	na = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nb = m.G32
	if na == nb {
		goto dG
	}
	fW = -2147483645
	as = 0
	fX = cE
	a2 = u
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = as
	nc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nd
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nc
	cX = Fn11539(m, a2, fX, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cX
	if as == 0 {
		goto ag
	}
	fY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fY {
		goto ag
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fZ
	if fZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f0 {
		goto aN
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f1
	if f1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aN:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cY
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f2 {
		goto aO
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f3
	if f3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aO:
	if cX != 0 {
		goto b8
	}
	f4 = cY
	f5 = bW
	goto aF
dG:
	cV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fS {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fS + 1
dI:
	fT = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fT {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fT + 1
dJ:
	fU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fU {
		goto aP
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fV
	if fV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	fW = 4
	as = cW
	fX = b + 320
	a2 = cV
	goto dH
bZ:
	gd = 0
	nq = m.Env.PyObject_RichCompare(m, c, f6, int32(2))
	a = m.M
	ge = Fn11601(m, nq)
	a = m.M
	if gd <= ge {
		gf = ge
		goto b7
	}
	e = gd
	f = 42
	goto a
b2:
	if cZ == 0 {
		goto dK
	}
	if a3&64 != 0 {
		goto dL
	}
	ga = 28
dM:
	gb = c + ga
dN:
	np = *(*int32)(unsafe.Add(a, uint32(gb)))
	a4 = np
	goto r
b3:
	nm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(nm))))
	a4 = nn
	goto r
b1:
	if cZ == 0 {
		goto dO
	}
	if a3&64 != 0 {
		goto dP
	}
	f9 = 28
dQ:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(c+f9))))
	a4 = nj
	goto r
b4:
	f8 = 20
	goto b5
dO:
	nk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk))))
	a4 = nl
	goto r
dP:
	f9 = 20
	goto dQ
dK:
	no = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gb = no
	goto dN
dL:
	ga = 20
	goto dM
bX:
	nB = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[203])))
	if c == gp {
		goto p
	}
	nC = m.G5
	if c == nC {
		goto ay
	}
	gq = gp
	goto aC
bO:
	gx = 0
	nO = m.Env.PyObject_RichCompare(m, c, gq, int32(2))
	a = m.M
	gy = Fn11601(m, nO)
	a = m.M
	if gx <= gy {
		gz = gy
		goto bW
	}
	e = gx
	f = 44
	goto a
bR:
	if c5 == 0 {
		goto dR
	}
	if a7&64 != 0 {
		goto dS
	}
	gu = 28
dT:
	gv = c + gu
dU:
	nN = *(*int32)(unsafe.Add(a, uint32(gv)))
	a8 = nN
	goto q
bS:
	nK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(nK))))
	a8 = nL
	goto q
bQ:
	if c5 == 0 {
		goto dV
	}
	if a7&64 != 0 {
		goto dW
	}
	gt = 28
dX:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(c+gt))))
	a8 = nH
	goto q
bT:
	gs = 20
	goto bU
dV:
	nI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(nI))))
	a8 = nJ
	goto q
dW:
	gt = 20
	goto dX
dR:
	nM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gv = nM
	goto dU
dS:
	gu = 20
	goto dT
bM:
	nZ = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[198])))
	if c == gI {
		goto n
	}
	n0 = m.G5
	if c == n0 {
		goto m
	}
	gJ = gI
	goto az
bD:
	gQ = 0
	oc = m.Env.PyObject_RichCompare(m, c, gJ, int32(2))
	a = m.M
	gR = Fn11601(m, oc)
	a = m.M
	if gQ <= gR {
		gS = gR
		goto bL
	}
	e = gQ
	f = 46
	goto a
bG:
	if db == 0 {
		goto dY
	}
	if bb&64 != 0 {
		goto dZ
	}
	gN = 28
d0:
	gO = c + gN
d1:
	ob = *(*int32)(unsafe.Add(a, uint32(gO)))
	bc = ob
	goto o
bH:
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(n8))))
	bc = n9
	goto o
bF:
	if db == 0 {
		goto d2
	}
	if bb&64 != 0 {
		goto d3
	}
	gM = 28
d4:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+gM))))
	bc = n5
	goto o
bI:
	gL = 20
	goto bJ
d2:
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(n6))))
	bc = n7
	goto o
d3:
	gM = 20
	goto d4
dY:
	oa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gO = oa
	goto d1
dZ:
	gN = 20
	goto d0
bB:
	g1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g1 {
		B = bX
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = g1 + 1
	or = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = or
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = B
	os = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ot = m.G32
	if os == ot {
		goto d6
	}
	g6 = al
	bf = B
	di = 0
	g7 = -2147483646
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = di
	g = Fn11539(m, bf, g6, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g
	Fn11524(m, di)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g8 {
		goto aQ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g9
	if g9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aQ:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ha
	if g != 0 {
		goto d8
	}
	e = ha
	f = 49
	goto a
d6:
	bY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < g2 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = g2 + 1
d9:
	g3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < g3 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = g3 + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bY
	g4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g4 {
		goto aR
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g5
	if g5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aR:
	g6 = b + 320
	bf = bY
	di = dh
	g7 = 3
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	ou = m.G5
	if g == ou {
		goto eb
	}
	hb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hb {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hb + 1
ec:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = g
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[208])))
	l = m.Env.PyObject_VectorcallMethod(m, ow, b+320, int32(-2147483647), W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l
	Fn11524(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = W
	L = 51
	if l == W {
		i = g
		j = W
		k = L
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ox = m.G16
	if hc == ox {
		goto ed
	}
	oy = m.G22
	if hc != oy {
		goto ee
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hd != 3 {
		bh = hd
		goto aS
	}
	he = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hf {
		dj = he
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hf + 1
	oz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dj = oz
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bg
	bZ = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hg {
		hh = dj
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hg + 1
	oA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hh = oA
eg:
	dk = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(dk)))
	if hi <= 1073741823 {
		hp = hi
		hq = bZ
		dn = dk
		hr = bg
		goto aT
	}
	bj = bZ
	bk = dk
	bl = bg
aU:
	hs = *(*int32)(unsafe.Add(a, uint32(l)))
	if hs <= 1073741823 {
		goto eh
	}
	bo = b + 352
	n = bj
	h = bk
	C = bl
w:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ax
	oO = m.G5
	oP = m.G34
	oQ = m.G33
	hG = base.B2i32(n == oQ) | (base.B2i32(n == oP) | base.B2i32(n == oO))
	if hG != 1 {
		goto ei
	}
	oR = m.G33
	i5 = base.B2i32(n == oR)
	goto au
eb:
	oS = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[209])))
	if c == hJ {
		goto ej
	}
	oT = m.G5
	if c == oT {
		goto ek
	}
	oU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oV = m.G15
	if oU != oV {
		goto el
	}
	oW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oW != 1 {
		goto em
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dp = bp & 32
	hK = int32(uint32(bp)>>2) & 7
	if hK == 1 {
		goto en
	}
	if hK != 2 {
		goto eo
	}
	if dp == 0 {
		goto ep
	}
	if bp&64 != 0 {
		goto eq
	}
	hL = 28
er:
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(c+hL))))
	bq = oX
x:
	if bq == 78 {
		hP = 1
		goto es
	}
em:
	hP = 0
es:
	hS = hP
et:
	if hS == 0 {
		goto eu
	}
ej:
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[210])))
	ay = Fn11603(m, l2, pb, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ay
	pc = m.G5
	dq = 57
	dr = 0
	if ay == dr {
		dO = dr
		dP = pc
		dQ = dq
		goto R
	}
	az = Fn11604(m, l1, b+364, b+348)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = az
	pd = m.G5
	if az == 0 {
		q = dr
		r = pd
		s = ay
		t = dq
		goto c
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hT {
		goto aV
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hU
	if hU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aV:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = D
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[211])))
	hV = Fn11605(m, az, pf)
	a = m.M
	pg = m.G5
	if hV < D {
		ab = D
		ac = D
		ad = D
		ae = D
		H = D
		I = D
		af = pg
		J = D
		aO = dq
		goto g
	}
	hW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hW {
		goto aW
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hX
	if hX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aW:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hY
	if hV == hY {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if b2 != 0 {
		goto ew
	}
	hZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hZ + 9985
	ph = m.G9
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_Format(m, pi, hZ+59457, b+224)
	a = m.M
	pk = m.G5
	i = pk
	j = 0
	k = 58
	goto b
aX:
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
	bo = hB
	n = hC
	h = hD
	C = hE
	goto w
eh:
	hz = hs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hz
	hA = b + 352
	if hz != 0 {
		bo = hA
		n = bj
		h = bk
		C = bl
		goto w
	}
	hB = hA
	hC = bj
	hD = bk
	hE = bl
	hF = l
	goto aX
ee:
	o = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = o
	if o == 0 {
		i = g
		j = W
		k = L
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ht {
		goto aY
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hu
	if hu != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aY:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = do
	oI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(oI)+112))
	bm = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bm
	oJ = m.G1
	if bm != 0 {
		goto ex
	}
	d4 = 0
	d5 = oJ + 26280
	cj = do
	goto Q
aT:
	*(*int32)(unsafe.Add(a, uint32(dn))) = hp + 1
	bj = hq
	bk = dn
	bl = hr
	goto aU
ey:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bi
	hm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hm {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hm + 1
ez:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hn {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = hn + 1
eA:
	dm = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741824 <= ho {
		bj = b0
		bk = dm
		bl = bi
		goto aU
	}
	hp = ho
	hq = b0
	dn = dm
	hr = bi
	goto aT
aS:
	if bh < 4 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 3
	oB = m.G1
	oC = m.G39
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, oB+98481, b+272)
	a = m.M
	i = g
	j = W
	k = L
	goto b
ed:
	hj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hj == 3 {
		goto ey
	}
	bh = hj
	goto aS
eB:
	dl = 0
	if bh < dl {
		i = g
		j = dl
		k = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bh
	hk = m.G1
	if bh == 1 {
		goto eC
	}
	hl = 26280
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hk + hl
	oF = m.G39
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, hk+49410, b+288)
	a = m.M
	i = g
	j = dl
	k = L
	goto b
eC:
	hl = 99017
	goto eD
ex:
	oK = m.G1
	aw = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aw == 0 {
		d4 = 1
		d5 = oK + 99017
		cj = do
		goto Q
	}
	oL = m.G1
	bn = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if bn == 0 {
		d4 = 2
		d5 = oL + 26280
		cj = aw
		goto Q
	}
	hv = 0
	oM = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	oN = Fn11606(m, oM)
	a = m.M
	if !(hv <= oN) {
		jZ = bn
		j0 = aw
		j1 = g
		j2 = hv
		j3 = L
		goto as
	}
	hw = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(hw <= 1073741823) {
		bo = b + 360
		n = aw
		h = bn
		C = bm
		goto w
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hx
	hy = b + 360
	if hx == 0 {
		hB = hy
		hC = aw
		hD = bn
		hE = bm
		hF = o
		goto aX
	}
	bo = hy
	n = aw
	h = bn
	C = bm
	goto w
ei:
	hH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= hH {
		i5 = hH
		goto au
	}
	hI = 0
	aK = hI
	aL = hI
	aM = ax
	aN = 52
	goto f
eE:
	iX = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iX {
		O = ca
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = iX + 1
	qF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	O = qF
eF:
	qG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	qH = m.G32
	if qG == qH {
		goto eG
	}
	bC = 0
	Z = O
	cb = al
	cc = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bC
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = qJ
	dL = Fn11539(m, Z, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dL
	Fn11524(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i2 {
		goto aZ
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i3
	if i3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aZ:
	qK = m.G5
	dM = 62
	cd = 0
	if dL == cd {
		i = qK
		j = cd
		k = dM
		goto b
	}
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[213])))
	qN = m.G5
	dN = Fn11603(m, l2, qM, 9)
	a = m.M
	if dN == 0 {
		i = qN
		j = cd
		k = dM
		goto b
	}
	bD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bD
	qO = m.G5
	if bD == 0 {
		q = dN
		r = qO
		s = cd
		t = dM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+20)) = dN
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = dL
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = i4
	qP = m.G5
	cs = bD
	ct = i4
	cu = b + 348
	cv = qP
	goto l
y:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l2
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dI
	qB = m.G37
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	aH = Fn11539(m, qC, b+324, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aH
	qD = m.G5
	iT = 64
	if aH == dI {
		i = qD
		j = dI
		k = iT
		goto b
	}
	iU = 0
	Fn11600(m, aH, iU)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iV {
		goto a0
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iW
	if iW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	qE = m.G5
	i = qE
	j = iU
	k = iT
	goto b
z:
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[213])))
	aF = Fn11603(m, l2, qr, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aF
	qs = m.G5
	dG = 61
	dH = 0
	if aF == dH {
		dO = dH
		dP = qs
		dQ = dG
		goto R
	}
	aG = Fn11604(m, l1, b+364, b+348)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aG
	qt = m.G5
	if aG == 0 {
		q = dH
		r = qt
		s = aF
		t = dG
		goto c
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iM {
		goto a1
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iN
	if iN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a1:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[212])))
	iO = Fn11605(m, aG, qv)
	a = m.M
	qw = m.G5
	if iO < F {
		ab = F
		ac = F
		ad = F
		ae = F
		H = F
		I = F
		af = qw
		J = F
		aO = dG
		goto g
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iP {
		goto a2
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iQ
	if iQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a2:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iR
	if iO == iR {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ca != 0 {
		goto eE
	}
	iS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iS + 9985
	qx = m.G9
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_Format(m, qy, iS+59457, b+192)
	a = m.M
	qA = m.G5
	i = qA
	j = 0
	k = 62
	goto b
a3:
	qd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qe = m.G15
	if qd != qe {
		goto eH
	}
	qf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qf != 1 {
		goto eI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dF = bz & 32
	iD = int32(uint32(bz)>>2) & 7
	if iD == 1 {
		goto eJ
	}
	if iD != 2 {
		goto eK
	}
	if dF == 0 {
		goto eL
	}
	if bz&64 != 0 {
		goto eM
	}
	iE = 28
eN:
	qg = int32(*(*uint16)(unsafe.Add(a, uint32(c+iE))))
	bA = qg
A:
	if bA == 45 {
		iI = 1
		goto eO
	}
eI:
	iI = 0
eO:
	iL = iI
eP:
	if iL == 0 {
		goto y
	}
	goto z
B:
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[214])))
	aB = Fn11603(m, l2, pQ, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aB
	pR = m.G5
	dy = 59
	dz = 0
	if aB == dz {
		dO = dz
		dP = pR
		dQ = dy
		goto R
	}
	pS = m.G5
	aC = Fn11604(m, l1, b+364, b+348)
	a = m.M
	if aC == 0 {
		q = dz
		r = pS
		s = aB
		t = dy
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < im {
		goto a4
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = in
	if in != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a4:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dA
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[215])))
	io = Fn11605(m, aC, pU)
	a = m.M
	pV = m.G5
	if dA <= io {
		goto eQ
	}
	q = aC
	r = pV
	s = dA
	t = dy
	goto c
a5:
	if ik != 0 {
		goto B
	}
	pO = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[216])))
	if c != il {
		iC = il
		goto a3
	}
	goto z
a6:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[216])))
	if c == pN {
		goto z
	}
	goto y
a7:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pA = m.G15
	if pz != pA {
		goto eR
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pB != 1 {
		goto eS
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dx = bu & 32
	ib = int32(uint32(bu)>>2) & 7
	if ib == 1 {
		goto eT
	}
	if ib != 2 {
		goto eU
	}
	if dx == 0 {
		goto eV
	}
	if bu&64 != 0 {
		goto eW
	}
	ic = 28
eX:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(c+ic))))
	bv = pC
C:
	if bv == 73 {
		ih = 1
		goto eY
	}
eS:
	ih = 0
eY:
	ik = ih
	goto a5
ev:
	px = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[217])))
	if c == h9 {
		goto B
	}
	py = m.G5
	if c == py {
		goto a6
	}
	ia = h9
	goto a7
eu:
	pw = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[217])))
	if c != h8 {
		ia = h8
		goto a7
	}
	goto B
ek:
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[217])))
	o9 = m.G5
	if o8 == o9 {
		goto B
	}
	goto a6
el:
	hQ = 0
	o5 = m.Env.PyObject_RichCompare(m, c, hJ, int32(2))
	a = m.M
	hR = Fn11601(m, o5)
	a = m.M
	o6 = m.G5
	if hQ <= hR {
		hS = hR
		goto et
	}
	i = o6
	j = hQ
	k = 57
	goto b
eo:
	if dp == 0 {
		goto eZ
	}
	if bp&64 != 0 {
		goto e0
	}
	hN = 28
e1:
	hO = c + hN
e2:
	o4 = *(*int32)(unsafe.Add(a, uint32(hO)))
	bq = o4
	goto x
ep:
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(o1))))
	bq = o2
	goto x
en:
	if dp == 0 {
		goto e3
	}
	if bp&64 != 0 {
		goto e4
	}
	hM = 28
e5:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(c+hM))))
	bq = oY
	goto x
eq:
	hL = 20
	goto er
e3:
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(oZ))))
	bq = o0
	goto x
e4:
	hM = 20
	goto e5
eZ:
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hO = o3
	goto e2
e0:
	hN = 20
	goto e1
ew:
	h0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h0 {
		N = b2
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = h0 + 1
	pl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	N = pl
e6:
	pm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	pn = m.G32
	if pm == pn {
		goto e7
	}
	bs = 0
	X = N
	b3 = al
	b4 = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bs
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = pp
	du = Fn11539(m, X, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = du
	Fn11524(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h5 {
		goto a8
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h6
	if h6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a8:
	pq = m.G5
	dv = 58
	b5 = 0
	if du == b5 {
		i = pq
		j = b5
		k = dv
		goto b
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[210])))
	pt = m.G5
	dw = Fn11603(m, l2, ps, 3)
	a = m.M
	if dw == 0 {
		i = pt
		j = b5
		k = dv
		goto b
	}
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bt
	pu = m.G5
	if bt == 0 {
		q = dw
		r = pu
		s = b5
		t = dv
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = dw
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = du
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = h7
	pv = m.G5
	cs = bt
	ct = h7
	cu = b + 348
	cv = pv
	goto l
e7:
	aA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aA
	br = *(*int32)(unsafe.Add(a, uint32(N)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h1 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = h1 + 1
e8:
	h2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h2 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = h2 + 1
e9:
	ds = 2
	dt = b + 320
	h3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < h3 {
		bs = aA
		X = br
		b3 = dt
		b4 = ds
		goto ai
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = h4
	if h4 != 0 {
		bs = aA
		X = br
		b3 = dt
		b4 = ds
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	bs = aA
	X = br
	b3 = dt
	b4 = ds
	goto ai
eR:
	ii = 0
	pK = m.Env.PyObject_RichCompare(m, c, ia, int32(2))
	a = m.M
	ij = Fn11601(m, pK)
	a = m.M
	pL = m.G5
	if ii <= ij {
		ik = ij
		goto a5
	}
	i = pL
	j = ii
	k = 59
	goto b
eU:
	if dx == 0 {
		goto fa
	}
	if bu&64 != 0 {
		goto fb
	}
	ie = 28
fc:
	ig = c + ie
fd:
	pJ = *(*int32)(unsafe.Add(a, uint32(ig)))
	bv = pJ
	goto C
eV:
	pG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(pG))))
	bv = pH
	goto C
eT:
	if dx == 0 {
		goto fe
	}
	if bu&64 != 0 {
		goto ff
	}
	id = 28
fg:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(c+id))))
	bv = pD
	goto C
eW:
	ic = 20
	goto eX
fe:
	pE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(pE))))
	bv = pF
	goto C
ff:
	id = 20
	goto fg
fa:
	pI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ig = pI
	goto fd
fb:
	ie = 20
	goto fc
eQ:
	ip = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ip {
		goto a9
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iq
	if iq != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a9:
	if io == 0 {
		goto fh
	}
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ir
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if b6 != 0 {
		goto fi
	}
	is = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = is + 9985
	pW = m.G9
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, is+59457, b+208)
	a = m.M
	pZ = m.G5
	i = pZ
	j = ir
	k = 60
	goto b
fh:
	qb = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[216])))
	if c == iB {
		goto z
	}
	qc = m.G5
	if c == qc {
		goto y
	}
	iC = iB
	goto a3
fi:
	it = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < it {
		E = b6
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = it + 1
	p0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	E = p0
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = E
	p1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p2 = m.G32
	if p1 == p2 {
		goto fk
	}
	bw = 0
	Y = E
	b7 = al
	b8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bw
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = p4
	b9 = Fn11539(m, Y, b7, b8)
	a = m.M
	Fn11524(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iy {
		goto ba
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iz
	if iz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ba:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bx
	p5 = m.G5
	dD = 60
	if b9 == bx {
		i = p5
		j = bx
		k = dD
		goto b
	}
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[214])))
	dE = Fn11603(m, l2, p7, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dE
	p8 = m.G5
	if dE == 0 {
		q = b9
		r = p8
		s = bx
		t = dD
		goto c
	}
	by = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = by
	p9 = m.G5
	if by == 0 {
		q = b9
		r = p9
		s = bx
		t = dD
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = b9
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iA
	qa = m.G5
	cs = by
	ct = iA
	cu = b + 348
	cv = qa
	goto l
fk:
	aD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iu {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iu + 1
fl:
	iv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iv {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = iv + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aE
	dB = 2
	dC = b + 320
	iw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iw {
		bw = aD
		Y = aE
		b7 = dC
		b8 = dB
		goto aj
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ix
	if ix != 0 {
		bw = aD
		Y = aE
		b7 = dC
		b8 = dB
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bw = aD
	Y = aE
	b7 = dC
	b8 = dB
	goto aj
eH:
	iJ = 0
	qo = m.Env.PyObject_RichCompare(m, c, iC, int32(2))
	a = m.M
	iK = Fn11601(m, qo)
	a = m.M
	qp = m.G5
	if iJ <= iK {
		iL = iK
		goto eP
	}
	i = qp
	j = iJ
	k = 61
	goto b
eK:
	if dF == 0 {
		goto fn
	}
	if bz&64 != 0 {
		goto fo
	}
	iG = 28
fp:
	iH = c + iG
fq:
	qn = *(*int32)(unsafe.Add(a, uint32(iH)))
	bA = qn
	goto A
eL:
	qk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(qk))))
	bA = ql
	goto A
eJ:
	if dF == 0 {
		goto fr
	}
	if bz&64 != 0 {
		goto fs
	}
	iF = 28
ft:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(c+iF))))
	bA = qh
	goto A
eM:
	iE = 20
	goto eN
fr:
	qi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(qi))))
	bA = qj
	goto A
fs:
	iF = 20
	goto ft
fn:
	qm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iH = qm
	goto fq
fo:
	iG = 20
	goto fp
eG:
	aI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aI
	bB = *(*int32)(unsafe.Add(a, uint32(O)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iY {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = iY + 1
fu:
	iZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iZ {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iZ + 1
fv:
	dJ = 2
	dK = b + 320
	i0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i0 {
		bC = aI
		Z = bB
		cb = dK
		cc = dJ
		goto ah
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i1
	if i1 != 0 {
		bC = aI
		Z = bB
		cb = dK
		cc = dJ
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	bC = aI
	Z = bB
	cb = dK
	cc = dJ
	goto ah
bb:
	aK = 0
	aL = v
	aM = jW
	aN = dU
	goto f
ak:
	jV = 0
	aK = jV
	aL = d2
	aM = jV
	aN = d3
	goto f
bc:
	jS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jS {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jS + 1
fw:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = g
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[218])))
	d1 = m.Env.PyObject_VectorcallMethod(m, rj, b+320, int32(-2147483647), bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d1
	Fn11524(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bL
	if d1 == bL {
		goto bd
	}
	bM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bM
	if bM == 0 {
		goto bd
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jT {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jT + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = d1
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	ki = bM
	kj = n
	kk = h
	kl = C
	km = bK
	kn = b + 348
	ko = g
	goto ar
be:
	if js == 0 {
		goto fy
	}
	jt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jt {
		bF = n
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = jt + 1
	bF = n
al:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bF
	jv = Fn11607(m, C, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jv
	dU = 53
	if jv == 0 {
		jW = ax
		goto bb
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+356))
	jw = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < jw {
		goto bf
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = jx
	if jx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	q8 = m.G33
	if h == q8 {
		goto bg
	}
	q9 = m.G34
	if h == q9 {
		goto bg
	}
	ra = m.G5
	if h != ra {
		goto fz
	}
bg:
	rb = m.G33
	jA = base.B2i32(h == rb)
fA:
	if jA == 0 {
		goto fB
	}
	jB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jB {
		bG = h
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jB + 1
	bG = h
am:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bG
	rf = *(*int32)(unsafe.Add(a, uint32(b)+360))
	aJ = Fn11607(m, rf, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aJ
	if aJ == 0 {
		d2 = v
		d3 = dU
		goto ak
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+360))
	jD = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < jD {
		goto bh
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = jE
	if jE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bh:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jF
	dY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	jG = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jG {
		goto bi
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = jH
	if jH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	rg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	rh = m.G32
	if rg == rh {
		goto fC
	}
	ch = -2147483647
	bJ = jF
	aa = v
	ci = al
an:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aJ
	jM = Fn11539(m, aa, ci, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jM
	Fn11524(m, bJ)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jN {
		goto bj
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jO
	if jO != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bj:
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jQ {
		goto bk
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jR
	if jR != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bk:
	if jM == 0 {
		d2 = jP
		d3 = dU
		goto ak
	}
	goto bc
bz:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cf != 0 {
		goto fD
	}
	je = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = je + 8675
	qZ = m.G9
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = m.Env.PyErr_Format(m, q0, je+59457, b+240)
	a = m.M
	jq = ax
fE:
	jr = 0
	aK = jr
	aL = jr
	aM = jq
	aN = 55
	goto f
bx:
	i6 = 0
	i7 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if i6 <= i7 {
		i8 = i7
		goto by
	}
	d2 = i6
	d3 = 52
	goto ak
bA:
	jb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jb {
		v = ce
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jb + 1
	qX = *(*int32)(unsafe.Add(a, uint32(d)+40))
	v = qX
fF:
	if hG != 0 {
		qY = m.G33
		js = base.B2i32(n == qY)
		goto be
	}
	jc = 0
	jd = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if jc <= jd {
		js = jd
		goto be
	}
	aK = jc
	aL = v
	aM = 0
	aN = 53
	goto f
fD:
	jf = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jf {
		G = cf
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = jf + 1
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	G = q2
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = G
	q3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q4 = m.G32
	if q3 == q4 {
		goto fH
	}
	jk = -2147483647
	dS = 0
	jl = al
	bE = G
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dS
	jm = Fn11539(m, bE, jl, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jm
	Fn11524(m, dS)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jn {
		goto bl
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jo
	if jo != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bl:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jp
	if jm != 0 {
		goto bc
	}
	jq = jp
	goto fE
fH:
	cg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(G)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jg {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jg + 1
fJ:
	jh = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jh {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = jh + 1
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cg
	ji = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ji {
		goto bm
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jj
	if jj != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bm:
	jk = 2
	dS = dR
	jl = b + 320
	bE = cg
	goto fI
fy:
	q5 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[219])))
	ju = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ju {
		bF = dT
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = ju + 1
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[219])))
	bF = q7
	goto al
fz:
	jy = 0
	jz = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if jz < jy {
		jW = jy
		goto bb
	}
	jA = jz
	goto fA
fB:
	rc = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[219])))
	jC = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < jC {
		bG = dW
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = jC + 1
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[219])))
	bG = re
	goto am
fC:
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	jI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jI {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = jI + 1
fL:
	jJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jJ {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jJ + 1
fM:
	dZ = 2
	d0 = b + 320
	jK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jK {
		ch = dZ
		bJ = bI
		aa = bH
		ci = d0
		goto an
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jL
	if jL != 0 {
		ch = dZ
		bJ = bI
		aa = bH
		ci = d0
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ch = dZ
	bJ = bI
	aa = bH
	ci = d0
	goto an
bd:
	jU = 0
	ab = n
	ac = h
	ad = C
	ae = bK
	H = jU
	I = jU
	af = g
	J = bL
	aO = 56
	goto g
}
func Fn11960(m *base.Module, l0 int32) int32 {
	a := m.M
	var a2, md, c, bI, me, mf, mg, mh, a3, dD, eD, mi, dE, mj, bJ, eE int32
	var eF, mk, ml, mm, eG, Z, mn, eH, mo, eI, mp, mq, U, dF, aa, eJ int32
	var eK, eL, mr, dG, ms, bK, eM, eN, mt, mu, mv, eO, ab, mw, eP, mx int32
	var eQ, my, mz, aD, eR, eS, mA, mB, cc, cd, eT, eU, eV, eW, a4, bL int32
	var eX, eY, mC, mD, ac, eZ, e0, e1, e2, e3, e4, bM, mE, e5, e6, aE int32
	var mF, e7, e8, mG, mH, e9, at, fa, mI, fb, fc, aF, fd, fe, ff, ce int32
	var mJ, aG, fg, mK, cf, cg, fh, fi, fj, fk, bN, a5, fl, fm, fn, a6 int32
	var fo, fp, fq, fr, fs, ft, fu, ch, ci, mL, dH, aH, mM, fv, dI, fw int32
	var dJ, fx, mN, cj, ck, cl, D, fy, fz, mO, mP, fA, fB, fC, fD, dK int32
	var bO, mQ, fE, fF, dL, mR, dM, cm, cn, fG, co, cp, bP, E, b, s int32
	var ad, a7, d, ae, z, H, V, cq, cr, cs, ct, bQ, af, ag, cu, bR int32
	var e, i, au, mS, mT, fH, mU, dN, fI, dO, fJ, fK, dP, cv, dQ, fL int32
	var mV, mW, mX, fM, fN, fO, fP, fQ, fR, fS, fT, fU, mY, fV, mZ, fW int32
	var m0, m1, m2, fX, m3, m4, m5, m6, a8, fY, fZ, f0, f1, l, ah, f2 int32
	var f3, bS, m7, dR, aI, m8, f4, dS, f5, dT, f6, m9, aJ, A, F, f7 int32
	var f8, na, dU, nb, bT, f9, ga, nc, nd, ne, dV, aK, nf, gb, ng, gc int32
	var nh, ni, ai, gd, ge, gf, nj, nk, a9, bU, gg, gh, dW, dX, gi, gj int32
	var aL, cw, cx, cy, nl, cz, gk, gl, gm, gn, av, nm, gp, gq, aM, nn int32
	var gr, gs, gt, k, gu, no, gv, gw, aN, gx, gy, gz, cA, np, aO, gA int32
	var nq, cB, cC, gB, gC, gD, gE, bV, ba, gF, gG, gH, y, gI, gJ, gK int32
	var gL, gM, gN, gO, bW, nr, dY, aP, ns, gP, dZ, gQ, d0, gR, nt, aw int32
	var n, o, gS, gT, gU, gV, nu, nv, W, gW, gX, nw, nx, ny, nz, gY int32
	var gZ, nA, nB, g0, g1, nC, nD, g2, g3, g4, g5, g6, g7, nE, d1, nF int32
	var bX, g8, g9, nG, nH, nI, ha, aj, nJ, hb, nK, hc, nL, nM, X, ak int32
	var hd, he, nN, nO, cD, cE, hf, hg, hh, hi, bY, bb, hj, hk, nP, nQ int32
	var t, hl, hm, hn, ho, al, hp, nR, nS, hq, hr, cF, hs, nT, ht, d2 int32
	var hu, hv, bZ, nU, nV, nW, nX, d3, hw, hx, nY, nZ, n0, b0, hy, d4 int32
	var hz, d5, hA, hB, G, hC, hD, d6, n1, d7, bc, hE, hF, hG, hH, hI int32
	var n2, hJ, hK, n3, n4, n5, n6, n7, hL, hM, I, hN, hO, hP, h, hQ int32
	var hR, hS, hT, n8, d8, n9, b1, hU, hV, oa, ob, oc, hW, d9, aQ, od int32
	var hX, oe, hY, of, og, g, hZ, h0, b2, oh, h1, oi, oj, ea, h2, ok int32
	var eb, h3, ec, am, ol, om, on, oo, op, cG, h4, h5, oq, h6, or, cH int32
	var ed, h7, h8, h9, ia, ib, b3, ic, id, ee, ef, eg, os, ot, ie, ig int32
	var ou, eh, ih, ov, ei, ii, ej, an, ow, ox, oy, oz, oA, cI, ij, ik int32
	var oB, oC, oD, oE, oF, il, oG, oH, oI, oJ, oK, im, oL, oM, oN, oO int32
	var ao, oP, oQ, oR, oS, oT, cJ, in, io, ek, el, ax, ip, oU, oV, j int32
	var iq, ir, is, em, en, it, cK, iu, iv, iw, ix, iy, iz, oW, iA, oX int32
	var iB, oY, iC, oZ, o0, bd, be, iD, iE, eo, ep, iF, iG, ay, cL, cM int32
	var aR, b4, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var o1, iV, o2, iW, o3, o4, o5, iX, o6, o7, o8, o9, bf, iY, iZ, i0 int32
	var pa, pb, i1, pc, pd, pe, pf, bg, i2, i3, i4, i5, i6, bh, i7, i8 int32
	var u, v, w, x, cN, i9, ja, jb, jc, jd, B, C, bi, cO, je, jf int32
	var cP, jg, jh, ji, bj, bk, bl, bm, pg, jj, ph, pi, pj, jk, pk, pl int32
	var pm, pn, J, jl, jm, jn, jo, po, pp, pq, pr, ps, eq, jp, jq, pt int32
	var er, jr, js, jt, ju, jv, jw, jx, jy, jz, cQ, jA, jB, jC, jD, jE int32
	var jF, jG, jH, jI, jJ, ap, aq, jK, jL, jM, jN, jO, jP, jQ, cR, jR int32
	var jS, jT, jU, jV, jW, p, q, r, cS, jX, jY, bn, bo, bp, jZ, cT int32
	var j0, j1, j2, cU, j3, j4, j5, j6, pu, aS, az, pv, j7, pw, px, py int32
	var pz, pA, es, j8, et, j9, pB, ka, eu, kb, pC, pD, ev, kc, ew, kd int32
	var ke, ex, kf, kg, kh, cV, ki, kj, b5, b6, b7, kk, cW, kl, km, kn int32
	var ko, kp, kq, kr, cX, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, pE, pF, ey, kU, kV, bq, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, kW, kX, kY, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, kZ, k0, f, K, L, aT, N, b8 int32
	var ar, O, br, P, Q, ds, R, S, dt, k1, k2, du, k3, k4, k5, bs int32
	var bt, bu, aU, pG, k6, pH, pI, pJ, k7, pK, pL, pM, pN, T, k8, k9 int32
	var la, lb, lc, pO, pP, pQ, pR, pS, ez, ld, le, pT, eA, lf, dv, lg int32
	var lh, li, lj, b9, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, dw int32
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, aV int32
	var aW, aX, aY, aZ, a0, a1, lK, lL, lM, dx, lN, lO, aA, aB, aC, dy int32
	var Y, as, bv, bw, bx, by, bz, bA, bB, dz, lP, lQ, dA, lR, lS, lT int32
	var lU, dB, lV, lW, dC, lX, lY, lZ, eB, eC, bC, bD, bE, bF, bG, bH int32
	var l1, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc int32
	var pU, pV, ca, cb float64
	_, _, _ = nX, n0, n5
	a2 = 0
	md = m.G0
	c = md - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a2
	bI = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[220])))
	mf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[221])))
	mg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[222])))
	mh = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[223])))
	a3 = Fn11831(m, bI+872212, a2, me, a2, mf, mg, mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a3
	if a3 != 0 {
		goto b0
	}
	aA = a2
	aB = 302
	aC = 0
d:
	dy = 0
	Y = c
	as = aA
	bv = dy
	bw = a3
	bx = aB
	by = aC
	bz = dy
	bA = dy
	bB = dy
l:
	dz = *(*int32)(unsafe.Add(a, uint32(Y)+76))
	if dz == 0 {
		goto t
	}
	lP = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lP {
		goto t
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lQ
	if lQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
t:
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if dA == 0 {
		goto u
	}
	lR = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lR {
		goto u
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lS
	if lS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	lT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lT {
		goto v
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lU
	if lU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	dB = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	if dB == 0 {
		goto w
	}
	lV = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < lV {
		goto w
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = lW
	if lW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
w:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+64))
	if dC == 0 {
		goto x
	}
	lX = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < lX {
		goto x
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = lY
	if lY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
x:
	lZ = m.G1
	Fn11824(m, lZ+262, bx, lZ+2174)
	a = m.M
	eB = Y
	eC = 0
	bC = bv
	bD = bw
	bE = by
	bF = bz
	bG = bA
	bH = bB
aM:
	if bD == 0 {
		goto y
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < l1 {
		goto y
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = l2
	if l2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
y:
	if bF == 0 {
		goto z
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < l3 {
		goto z
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = l4
	if l4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
z:
	if bC == 0 {
		goto A
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < l5 {
		goto A
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = l6
	if l6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
A:
	if bH == 0 {
		goto B
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < l7 {
		goto B
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = l8
	if l8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
B:
	if bG == 0 {
		goto C
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < l9 {
		goto C
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ma
	if ma != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	if bE == 0 {
		goto D
	}
	mb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mb {
		goto D
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mc
	if mc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
D:
	m.G0 = eB + 80
	return eC
b0:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dD
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dD
	eD = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[222])))
	dE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[224])))
	mj = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, mi, dE, mj)
	a = m.M
	if bJ == dD {
		goto b1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eE {
		Z = bJ
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eE + 1
	Z = bJ
aN:
	mn = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[225])))
	mo = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(mo)+72))
	if eI == 0 {
		goto b2
	}
	mp = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, Z, eH)
	a = m.M
	U = mp
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	dF = 0
	aa = 314
	if U == dF {
		aA = Z
		aB = aa
		aC = dF
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eJ {
		goto aO
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eK
	if eK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aO:
	eL = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[222])))
	dG = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[224])))
	ms = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, mr, dG, ms)
	a = m.M
	if bK == 0 {
		goto b4
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eM {
		ab = bK
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eM + 1
	ab = bK
aP:
	mw = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[226])))
	mx = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if eQ == 0 {
		goto b5
	}
	my = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, ab, eP)
	a = m.M
	aD = my
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aD
	if aD == 0 {
		aA = ab
		aB = aa
		aC = dF
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eR {
		goto aQ
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eS
	if eS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aQ:
	mA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	mB = m.G32
	if mA == mB {
		goto b7
	}
	a4 = 0
	bL = U
	eX = c + 56
	eY = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a4
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mD
	ac = Fn11834(m, bL, eX, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ac
	if a4 == 0 {
		goto E
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eZ {
		goto E
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e0
	if e0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e1 {
		goto aR
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e2
	if e2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e3 {
		goto aS
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = e4
	if e4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aS:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bM
	if ac == bM {
		dx = bM
		goto n
	}
	mE = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[228])))
	aE = m.Env.X_PyType_Lookup(m, e5, e6)
	a = m.M
	if aE == 0 {
		goto b9
	}
	mF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(mF)+136))
	if e7 != 0 {
		goto ca
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e8 {
		at = aE
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = e8 + 1
	at = aE
aT:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fa
	mI = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[229])))
	aF = m.Env.X_PyType_Lookup(m, fb, fc)
	a = m.M
	if aF == fa {
		goto cb
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+136))
	if fe != 0 {
		goto cc
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ff {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ff + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aF
	aG = aF
	fg = fd
ce:
	mK = m.G32
	if fg == mK {
		goto cf
	}
	bN = aG
	a5 = 0
	fl = c + 56
	fm = -2147483648
cg:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fn
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a5
	a6 = Fn11834(m, bN, fl, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a6
	if a5 == fn {
		goto F
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fo {
		goto F
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fp
	if fp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fq {
		goto aU
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fr
	if fr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aU:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fs
	if a6 == fs {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ft {
		goto aV
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fu
	if fu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aV:
	ch = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	ci = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(ci)+92))
	dH = mL
ch:
	aH = *(*int32)(unsafe.Add(a, uint32(dH)))
	if aH == 0 {
		goto ci
	}
	mM = m.G5
	if aH != mM {
		goto cj
	}
ci:
	fv = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if fv != 0 {
		dH = fv
		goto ch
	}
	dI = 0
	cj = dI
	ck = dI
	cl = dI
ck:
	D = Fn11961(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = D
	fy = 315
	if D != 0 {
		goto cl
	}
	fF = 0
cm:
	dL = 0
	bq = c
	cY = fF
	cZ = dL
	c0 = a3
	c1 = aa
	c2 = 0
	c3 = cj
	c4 = at
	c5 = a6
	c6 = ci
	c7 = ck
	c8 = cl
	c9 = fy
	da = dL
	db = dL
aW:
	dc = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if dc == 0 {
		goto H
	}
	kW = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < kW {
		goto H
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = kX
	if kX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
H:
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = kY
	if cY == kY {
		f = bq
		K = cZ
		L = c0
		aT = c1
		N = c2
		b8 = c3
		ar = c4
		O = c5
		br = c6
		P = c7
		Q = c8
		ds = c9
		R = da
		S = db
		goto I
	}
	dd = bq
	de = cY
	df = cZ
	dg = c0
	dh = c1
	di = c2
	dj = c3
	dk = c4
	dl = c5
	dm = c6
	dn = c7
	do = c8
	dp = c9
	dq = da
	dr = db
cn:
	kZ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kZ {
		f = dd
		K = df
		L = dg
		aT = dh
		N = di
		b8 = dj
		ar = dk
		O = dl
		br = dm
		P = dn
		Q = do
		ds = dp
		R = dq
		S = dr
		goto I
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = k0
	if k0 != 0 {
		f = dd
		K = df
		L = dg
		aT = dh
		N = di
		b8 = dj
		ar = dk
		O = dl
		br = dm
		P = dn
		Q = do
		ds = dp
		R = dq
		S = dr
		goto I
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	f = dd
	K = df
	L = dg
	aT = dh
	N = di
	b8 = dj
	ar = dk
	O = dl
	br = dm
	P = dn
	Q = do
	ds = dp
	R = dq
	S = dr
I:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if dt == 0 {
		goto J
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < k1 {
		goto J
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = k2
	if k2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
J:
	du = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if du == 0 {
		goto K
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < k3 {
		goto K
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = k4
	if k4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
K:
	k5 = m.G1
	Fn11824(m, k5+262, ds, k5+2174)
	a = m.M
	Fn11825(m, br, f+76, f+72, f+68)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bu
	aU = m.Env.PyTuple_FromArray(m, f+52, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aU
	if aU == 0 {
		goto L
	}
	pG = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(pG)+64))
	if k6 != 0 {
		goto co
	}
	pH = m.Env.PyObject_Call(m, ar, aU, int32(0))
	a = m.M
	T = pH
aX:
	k8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < k8 {
		goto aY
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = k9
	if k9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aY:
	la = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < la {
		goto aZ
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lb
	if lb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aZ:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = lc
	if T == lc {
		goto L
	}
	pO = m.G33
	if T == pO {
		goto a0
	}
	pP = m.G34
	if T == pP {
		goto a0
	}
	pQ = m.G5
	if T != pQ {
		goto cp
	}
a0:
	pR = m.G33
	ez = base.B2i32(T == pR)
cq:
	ld = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ld {
		goto a1
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = le
	if le != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a1:
	if ez < 0 {
		goto L
	}
	if ez != 0 {
		goto cr
	}
	pT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11863(m, pT, bs, bt, bu)
	a = m.M
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = eA
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = eA
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = eA
L:
	lf = *(*int32)(unsafe.Add(a, uint32(br)+92))
	dv = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = b8
	if dv == 0 {
		goto M
	}
	lg = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lg {
		goto M
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lh
	if lh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
M:
	if Q == 0 {
		goto N
	}
	li = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < li {
		goto N
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lj
	if lj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	b9 = 0
	if P == b9 {
		Y = f
		as = b9
		bv = K
		bw = L
		bx = aT
		by = N
		bz = O
		bA = R
		bB = S
		goto l
	}
	lk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lk {
		Y = f
		as = b9
		bv = K
		bw = L
		bx = aT
		by = N
		bz = O
		bA = R
		bB = S
		goto l
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ll
	if ll != 0 {
		Y = f
		as = b9
		bv = K
		bw = L
		bx = aT
		by = N
		bz = O
		bA = R
		bB = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	Y = f
	as = b9
	bv = K
	bw = L
	bx = aT
	by = N
	bz = O
	bA = R
	bB = S
	goto l
a2:
	lO = 0
	aA = lO
	aB = 314
	aC = lO
	goto d
b1:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto cs
	}
	mk = m.G8
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, eF, ml)
	a = m.M
	if mm == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	eG = Fn11841(m, dE)
	a = m.M
	if eG == 0 {
		goto a2
	}
	Z = eG
	goto aN
b2:
	mq = m.Env.PyObject_GetAttr(m, Z, eH)
	a = m.M
	U = mq
	goto b3
a3:
	lN = 0
	aA = lN
	aB = aa
	aC = lN
	goto d
b4:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto ct
	}
	mt = m.G8
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, eN, mu)
	a = m.M
	if mv == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	eO = Fn11841(m, dG)
	a = m.M
	if eO == 0 {
		goto a3
	}
	ab = eO
	goto aP
b5:
	mz = m.Env.PyObject_GetAttr(m, ab, eP)
	a = m.M
	aD = mz
	goto b6
b7:
	cc = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eT {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eT + 1
cu:
	eU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eU {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eU + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cd
	eV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eV {
		goto a4
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eW
	if eW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a4:
	a4 = cc
	bL = cd
	eX = c + 52
	eY = 3
	goto b8
n:
	aA = dx
	aB = aa
	aC = 0
	goto d
ca:
	e9 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, aE, ac, e5)
	a = m.M
	if e9 == 0 {
		dx = bM
		goto n
	}
	at = e9
	goto aT
b9:
	mG = m.G4
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	m.Env.PyErr_SetObject(m, mH, e6)
	a = m.M
	aA = bM
	aB = aa
	aC = 0
	goto d
h:
	lK = m.G5
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < lL {
		eB = aV
		eC = lK
		bC = aW
		bD = aX
		bE = aY
		bF = aZ
		bG = a0
		bH = a1
		goto aM
	}
	lM = m.G5
	*(*int32)(unsafe.Add(a, uint32(lM))) = lL + 1
	eB = aV
	eC = lM
	bC = aW
	bD = aX
	bE = aY
	bF = aZ
	bG = a0
	bH = a1
	goto aM
a5:
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
	aV = lC
	aW = lD
	aX = lE
	aY = lF
	aZ = lG
	a0 = lI
	a1 = lJ
	goto h
G:
	ey = 0
	kU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kU {
		dx = ey
		goto n
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kV
	if kV != 0 {
		dx = ey
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aA = ey
	aB = aa
	aC = 0
	goto d
cb:
	pE = m.G4
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	m.Env.PyErr_SetObject(m, pF, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto G
cc:
	ce = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, aF, ac, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ce
	if ce == 0 {
		goto G
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aG = ce
	fg = mJ
	goto ce
cf:
	cf = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fh {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fh + 1
cw:
	fi = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fi {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fi + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cg
	fj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fj {
		goto a6
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fk
	if fk != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a6:
	bN = cg
	a5 = cf
	fl = c + 52
	fm = 1
	goto cg
cj:
	fw = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fw {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fw + 1
cy:
	dJ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < fx {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = fx + 1
cz:
	mN = m.Env.PyException_GetTraceback(m, aH)
	a = m.M
	cj = aH
	ck = mN
	cl = dJ
	goto ck
o:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bP
	E = l0
	b = c
	s = bP
	ad = a3
	a7 = aa
	d = bP
	ae = cj
	z = co
	H = at
	V = a6
	cq = ch
	cr = ch
	cs = ch
	ct = ch
	bQ = ci
	af = ck
	ag = cl
	cu = fy
	bR = cp
	e = bP
	i = bP
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bR != 0 {
		goto cA
	}
	mS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	mT = m.G22
	fH = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if mS != mT {
		goto cB
	}
	if fH <= z {
		goto p
	}
	mU = *(*int32)(unsafe.Add(a, uint32(au)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(mU+z<<2)))
	fI = *(*int32)(unsafe.Add(a, uint32(dN)))
	if fI < 1073741824 {
		fK = fI
		dP = dN
		goto a7
	}
	cv = dN
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	l = cv
	ah = z + 1
cC:
	if s == 0 {
		goto O
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f2 {
		goto O
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f3
	if f3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(bS)+92))
	dR = m7
cD:
	aI = *(*int32)(unsafe.Add(a, uint32(dR)))
	if aI == 0 {
		goto cE
	}
	m8 = m.G5
	if aI != m8 {
		goto cF
	}
cE:
	f4 = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if f4 != 0 {
		dR = f4
		goto cD
	}
	dS = 0
	aJ = dS
	A = dS
	F = dS
cG:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	f8 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[222])))
	dU = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[224])))
	nb = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, na, dU, nb)
	a = m.M
	if bT == f7 {
		goto cH
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < f9 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = f9 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	aK = bT
cJ:
	nf = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[225])))
	ng = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if gc == 0 {
		goto cK
	}
	nh = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, aK, gb)
	a = m.M
	ai = nh
cL:
	if ai == 0 {
		p = d
		q = e
		r = i
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gd {
		goto a9
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ge
	if ge != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a9:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gf
	nj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	nk = m.G32
	if nj == nk {
		goto cM
	}
	aL = ai
	cw = gf
	cx = -2147483646
	cy = cq
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	nl = Fn11834(m, aL, cy, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nl
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cz == 0 {
		goto Q
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gk {
		goto Q
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gl
	if gl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gm {
		goto ba
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gn
	if gn != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ba:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		bn = d
		bo = e
		bp = i
		goto q
	}
	nm = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[228])))
	aM = m.Env.X_PyType_Lookup(m, gp, gq)
	a = m.M
	if aM == 0 {
		goto cN
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nn)+136))
	if gr != 0 {
		goto cO
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gs {
		k = aM
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gs + 1
	k = aM
bb:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gu
	no = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[229])))
	aN = m.Env.X_PyType_Lookup(m, gv, gw)
	a = m.M
	if aN == gu {
		goto cP
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+136))
	if gy != 0 {
		goto cQ
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gz {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gz + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = aN
	gA = gx
cS:
	nq = m.G32
	if gA == nq {
		goto cT
	}
	bV = aO
	ba = 0
	gF = -2147483648
	gG = cr
cU:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	y = Fn11834(m, bV, gG, gF)
	a = m.M
	if ba == gH {
		goto R
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gI {
		goto R
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gJ
	if gJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gK {
		goto bc
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gL
	if gL != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bc:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gM
	if y == gM {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	gN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gN {
		goto bd
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gO
	if gO != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	dY = nr
cV:
	aP = *(*int32)(unsafe.Add(a, uint32(dY)))
	if aP == 0 {
		goto cW
	}
	ns = m.G5
	if aP != ns {
		goto cX
	}
cW:
	gP = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if gP != 0 {
		dY = gP
		goto cV
	}
	dZ = 0
	aw = dZ
	n = dZ
	o = dZ
cY:
	if i == 0 {
		goto T
	}
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gS {
		goto T
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gT
	if gT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	gU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gU {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gU + 1
cZ:
	gV = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	W = m.Env.PyObject_VectorcallMethod(m, nv, b+52, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	gW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gW {
		goto be
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gX
	if gX != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if W != 0 {
		goto c0
	}
	B = d
	C = e
	bi = 319
m:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cO == 0 {
		goto U
	}
	je = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < je {
		goto U
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jf
	if jf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
U:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cP == 0 {
		goto V
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jg {
		goto V
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jh
	if jh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
V:
	ji = m.G1
	Fn11824(m, ji+262, bi, ji+2174)
	a = m.M
	Fn11825(m, bW, b+72, b+68, b+64)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	bm = m.Env.PyTuple_FromArray(m, b+52, int32(3))
	a = m.M
	if bm == 0 {
		goto W
	}
	pg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(pg)+64))
	if jj != 0 {
		goto c1
	}
	ph = m.Env.PyObject_Call(m, k, bm, int32(0))
	a = m.M
	J = ph
bf:
	jl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jl {
		goto bg
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jm
	if jm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bg:
	jn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jn {
		goto bh
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jo
	if jo != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bh:
	if J == 0 {
		goto W
	}
	po = m.G33
	if J == po {
		goto bi
	}
	pp = m.G34
	if J == pp {
		goto bi
	}
	pq = m.G5
	if J != pq {
		goto c2
	}
bi:
	pr = m.G33
	eq = base.B2i32(J == pr)
c3:
	jp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jp {
		goto bj
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jq
	if jq != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bj:
	if eq < 0 {
		goto W
	}
	if eq != 0 {
		goto c4
	}
	pt = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11863(m, pt, bj, bk, bl)
	a = m.M
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = er
W:
	jQ = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	cR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = aw
	if cR == 0 {
		goto X
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jR {
		goto X
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = jS
	if jS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
X:
	if o == 0 {
		goto Y
	}
	jT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jT {
		goto Y
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jU
	if jU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if n != 0 {
		goto c5
	}
	p = B
	q = C
	r = y
b:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cS == 0 {
		bn = p
		bo = q
		bp = r
		goto q
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jX {
		bn = p
		bo = q
		bp = r
		goto q
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jY
	if jY != 0 {
		bn = p
		bo = q
		bp = r
		goto q
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	bn = p
	bo = q
	bp = r
q:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jZ
	cT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cT == jZ {
		goto Z
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < j0 {
		goto Z
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = j1
	if j1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
Z:
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j2
	cU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cU == j2 {
		goto aa
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < j3 {
		goto aa
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = j4
	if j4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aa:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	pu = m.G74
	if j6 == j5 {
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	az = *(*int32)(unsafe.Add(a, uint32(pu)))
	if aS == az {
		goto ab
	}
	pv = *(*int32)(unsafe.Add(a, uint32(az)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if j7&67108864 == 0 {
		goto c6
	}
	pw = Fn11839(m, aS, az)
	a = m.M
	ev = pw
bk:
	if ev == 0 {
		goto r
	}
ab:
	kc = m.G1
	Fn11824(m, kc+262, 317, kc+2174)
	a = m.M
	Fn11825(m, bS, b+64, b+68, b+72)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kd = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kd {
		goto bl
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ke
	if ke != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kf = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kf {
		goto bm
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = kg
	if kg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bm:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kh
	cV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cV == kh {
		goto ac
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ki {
		goto ac
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kj
	if kj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	b5 = bn
	b6 = bo
	b7 = bp
c7:
	kk = *(*int32)(unsafe.Add(a, uint32(bS)+92))
	cW = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = aJ
	if cW == 0 {
		goto ad
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kl {
		goto ad
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = km
	if km != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ad:
	if A == 0 {
		goto ae
	}
	kn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kn {
		goto ae
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ko
	if ko != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	if F == 0 {
		s = l
		d = b5
		z = ah
		e = b6
		i = b7
		goto e
	}
	kp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kp {
		s = l
		d = b5
		z = ah
		e = b6
		i = b7
		goto e
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kq
	if kq != 0 {
		s = l
		d = b5
		z = ah
		e = b6
		i = b7
		goto e
	}
	kz = E
	kA = b
	kB = ad
	kC = a7
	kD = b5
	kE = ae
	kF = l
	kG = ah
	kH = H
	kI = V
	kJ = cq
	kK = cr
	kL = cs
	kM = ct
	kN = bQ
	kO = af
	kP = ag
	kQ = cu
	kR = bR
	kS = b6
	kT = b7
c8:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	E = kz
	b = kA
	s = kF
	ad = kB
	a7 = kC
	d = kD
	ae = kE
	z = kG
	H = kH
	V = kI
	cq = kJ
	cr = kK
	cs = kL
	ct = kM
	bQ = kN
	af = kO
	ag = kP
	cu = kQ
	bR = kR
	e = kS
	i = kT
	goto e
bn:
	if 1073741823 < dM {
		co = cm
		cp = cn
		goto o
	}
	fG = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fG
	if fG != 0 {
		co = cm
		cp = cn
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	co = cm
	cp = cn
	goto o
c9:
	mR = *(*int32)(unsafe.Add(a, uint32(D)))
	dM = mR
	cm = -1
	cn = fE
	goto bn
cl:
	fz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mO = m.G22
	if fz == mO {
		goto da
	}
	mP = m.G16
	if fz != mP {
		goto db
	}
da:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	fA = 0
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fB {
		co = fA
		cp = fA
		goto o
	}
	fC = fB + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = fC
	fD = 0
	dM = fC
	cm = fD
	cn = fD
	goto bn
db:
	dK = m.Env.PyObject_GetIter(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dK
	if dK == 0 {
		bO = 0
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = bO
		dd = c
		de = D
		df = bO
		dg = a3
		dh = aa
		di = bO
		dj = cj
		dk = at
		dl = a6
		dm = ci
		dn = ck
		do = cl
		dp = 315
		dq = bO
		dr = bO
		goto cn
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(mQ)+112))
	if fE != 0 {
		goto c9
	}
	fF = D
	goto cm
p:
	fM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fM {
		goto bo
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fN
	if fN != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bo:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fO
	if ag == fO {
		goto af
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fP {
		goto af
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fQ
	if fQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
af:
	if ae == 0 {
		goto ag
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fR {
		goto ag
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fS
	if fS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	if af == 0 {
		goto ah
	}
	fT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fT {
		goto ah
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fU
	if fU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	mY = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[232])))
	mZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(mZ)+64))
	if fW != 0 {
		goto dc
	}
	m0 = m.Env.PyObject_Call(m, H, fV, int32(0))
	a = m.M
	a8 = m0
bp:
	fY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fY {
		goto bq
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fZ
	if fZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bq:
	if a8 != 0 {
		goto dd
	}
	Y = b
	as = 0
	bv = s
	bw = ad
	bx = a7
	by = d
	bz = V
	bA = e
	bB = i
	goto l
cA:
	dQ = m.T0[bR].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dQ
	if dQ != 0 {
		l = dQ
		ah = z
		goto cC
	}
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto p
	}
	mV = m.G37
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = Fn11862(m, fL, mW)
	a = m.M
	if mX != 0 {
		goto de
	}
	bq = b
	cY = 0
	cZ = s
	c0 = ad
	c1 = a7
	c2 = d
	c3 = ae
	c4 = H
	c5 = V
	c6 = bQ
	c7 = af
	c8 = ag
	c9 = cu
	da = e
	db = i
	goto aW
a7:
	*(*int32)(unsafe.Add(a, uint32(dP))) = fK + 1
	cv = dP
	goto a8
cB:
	if fH <= z {
		goto p
	}
	dO = *(*int32)(unsafe.Add(a, uint32(au+z<<2+16)))
	fJ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < fJ {
		cv = dO
		goto a8
	}
	fK = fJ
	dP = dO
	goto a7
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
dc:
	m1 = m.G1
	m2 = m.Env.Py_EnterRecursiveCall(m, m1+12836)
	a = m.M
	if m2 != 0 {
		goto br
	}
	fX = m.T0[fW].(func(*base.Module, int32, int32, int32) int32)(m, H, fV, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fX != 0 {
		a8 = fX
		goto bp
	}
	m3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m3 != 0 {
		goto br
	}
	m4 = m.G1
	m5 = m.G28
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m.Env.PyErr_SetString(m, m6, m4+47128)
	a = m.M
br:
	a8 = 0
	goto bp
dd:
	f0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f0 {
		aV = b
		aW = s
		aX = ad
		aY = d
		aZ = V
		a0 = e
		a1 = i
		goto h
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f1
	if f1 != 0 {
		aV = b
		aW = s
		aX = ad
		aY = d
		aZ = V
		a0 = e
		a1 = i
		goto h
	}
	lC = b
	lD = s
	lE = ad
	lF = d
	lG = V
	lH = a8
	lI = e
	lJ = i
	goto a5
cF:
	f5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f5 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = f5 + 1
df:
	dT = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < f6 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = f6 + 1
dg:
	m9 = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aJ = aI
	A = dT
	F = m9
	goto cG
r:
	kr = *(*int32)(unsafe.Add(a, uint32(bS)+92))
	cX = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = aJ
	if cX == 0 {
		goto ai
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ks {
		goto ai
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kt
	if kt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ai:
	if A == 0 {
		goto aj
	}
	ku = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ku {
		goto aj
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kv
	if kv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	kw = 0
	if F == kw {
		goto ak
	}
	kx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kx {
		goto ak
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ky
	if ky != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	bq = b
	cY = kw
	cZ = l
	c0 = ad
	c1 = a7
	c2 = bn
	c3 = ae
	c4 = H
	c5 = V
	c6 = bQ
	c7 = af
	c8 = ag
	c9 = 317
	da = bo
	db = bp
	goto aW
cH:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto bs
	}
	nc = m.G8
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, ga, nd)
	a = m.M
	if ne != 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	p = d
	q = e
	r = i
	goto b
bs:
	dV = Fn11841(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dV
	if dV == 0 {
		p = d
		q = e
		r = i
		goto b
	}
	aK = dV
	goto cJ
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
cK:
	ni = m.Env.PyObject_GetAttr(m, aK, gb)
	a = m.M
	ai = ni
	goto cL
cM:
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	bU = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gg {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gg + 1
di:
	gh = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gh {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gh + 1
dj:
	dW = 3
	dX = b + 52
	gi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gi {
		aL = bU
		cw = a9
		cx = dW
		cy = dX
		goto P
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gj
	if gj != 0 {
		aL = bU
		cw = a9
		cx = dW
		cy = dX
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aL = bU
	cw = a9
	cx = dW
	cy = dX
	goto P
i:
	if A == 0 {
		goto al
	}
	jK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jK {
		goto al
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jL
	if jL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	if aJ == 0 {
		goto am
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jM {
		goto am
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jN
	if jN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	if F == 0 {
		s = l
		d = ap
		z = ah
		e = aq
		i = y
		goto e
	}
	jO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jO {
		s = l
		d = ap
		z = ah
		e = aq
		i = y
		goto e
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jP
	if jP != 0 {
		s = l
		d = ap
		z = ah
		e = aq
		i = y
		goto e
	}
	kz = E
	kA = b
	kB = ad
	kC = a7
	kD = ap
	kE = ae
	kF = l
	kG = ah
	kH = H
	kI = V
	kJ = cq
	kK = cr
	kL = cs
	kM = ct
	kN = bQ
	kO = af
	kP = ag
	kQ = cu
	kR = bR
	kS = aq
	kT = y
	goto c8
bt:
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
	ap = jH
	aq = jI
	goto i
c:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN == 0 {
		goto an
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < i9 {
		goto an
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ja
	if ja != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
an:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jb
	if w == jb {
		B = u
		C = v
		bi = x
		goto m
	}
	jc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jc {
		B = u
		C = v
		bi = x
		goto m
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jd
	if jd != 0 {
		B = u
		C = v
		bi = x
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	B = u
	C = v
	bi = x
	goto m
bu:
	g3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g3 {
		goto bv
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g4
	if g4 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bv:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g5
	if g2 == g5 {
		em = d
		en = e
		goto bw
	}
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g6
	g7 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[222])))
	d1 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[224])))
	nF = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, nE, d1, nF)
	a = m.M
	if bX == g6 {
		goto dk
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g8 {
		aj = bX
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = g8 + 1
	aj = bX
bx:
	nJ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[233])))
	nK = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if hc == 0 {
		goto dl
	}
	nL = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, aj, hb)
	a = m.M
	X = nL
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	ak = 322
	if X == 0 {
		u = d
		v = e
		w = aj
		x = ak
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hd {
		goto by
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = he
	if he != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
by:
	nN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nO = m.G32
	if nN == nO {
		goto dn
	}
	bY = X
	bb = 0
	hj = -2147483646
	hk = cs
do:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nQ
	t = Fn11834(m, bY, hk, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	if bb == 0 {
		goto ao
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hl {
		goto ao
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hm
	if hm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hn {
		goto bz
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ho
	if ho != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bz:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	if t == al {
		u = d
		v = e
		w = al
		x = ak
		goto c
	}
	hp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	nR = m.G16
	if hp == nR {
		goto dp
	}
	nS = m.G22
	if hp != nS {
		goto dq
	}
	hq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hq != 2 {
		bZ = hq
		goto bA
	}
	hr = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hs {
		ht = hr
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hs + 1
	nT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ht = nT
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	d2 = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < hu {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = hu + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d2
	d5 = cF
bB:
	hA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hA {
		goto bC
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hB
	if hB != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	I = d5
ap:
	if e == 0 {
		goto aq
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hN {
		goto aq
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hO
	if hO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hP
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d == hP {
		goto ar
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hQ {
		goto ar
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hR
	if hR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hS
	hT = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[222])))
	d8 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[224])))
	n9 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, n8, d8, n9)
	a = m.M
	if b1 == hS {
		goto dt
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hU {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hU + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	aQ = b1
dv:
	od = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[235])))
	oe = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if hY == 0 {
		goto dw
	}
	of = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, aQ, hX)
	a = m.M
	g = of
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	if g != 0 {
		goto dy
	}
	B = h
	C = I
	bi = 324
	goto m
cN:
	nC = m.G4
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	m.Env.PyErr_SetObject(m, nD, gq)
	a = m.M
	p = d
	q = e
	r = i
	goto b
cO:
	gt = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, aM, av, gp)
	a = m.M
	if gt == 0 {
		p = d
		q = e
		r = i
		goto b
	}
	k = gt
	goto bb
S:
	g0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g0 {
		p = d
		q = e
		r = i
		goto b
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g1
	if g1 != 0 {
		p = d
		q = e
		r = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = d
	q = e
	r = i
	goto b
cP:
	nA = m.G4
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	m.Env.PyErr_SetObject(m, nB, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto S
cQ:
	cA = m.T0[gy].(func(*base.Module, int32, int32, int32) int32)(m, aN, av, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	if cA == 0 {
		goto S
	}
	np = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aO = cA
	gA = np
	goto cS
cT:
	cB = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gB {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gB + 1
dz:
	gC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gC {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gC + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	gD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gD {
		goto bD
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gE
	if gE != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bD:
	bV = cC
	ba = cB
	gF = 1
	gG = b + 52
	goto cU
cX:
	gQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gQ {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gQ + 1
dB:
	d0 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < gR {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = gR + 1
dC:
	nt = m.Env.PyException_GetTraceback(m, aP)
	a = m.M
	aw = aP
	n = nt
	o = d0
	goto cY
c0:
	nw = m.G33
	if W == nw {
		goto bE
	}
	nx = m.G34
	if W == nx {
		goto bE
	}
	ny = m.G5
	if W != ny {
		goto dD
	}
bE:
	nz = m.G33
	g2 = base.B2i32(W == nz)
	goto bu
dD:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if gY <= gZ {
		g2 = gZ
		goto bu
	}
	u = d
	v = e
	w = gY
	x = 319
	goto c
bF:
	u = d
	v = e
	w = 0
	x = 322
	goto c
bG:
	u = h
	v = I
	w = i7
	x = i8
	goto c
j:
	i7 = bh
	i8 = 324
	goto bG
dE:
	i6 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = i6
	if i6 != 0 {
		ap = h
		aq = I
		goto i
	}
	jH = h
	jI = I
	jJ = bf
	goto bt
as:
	i2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i2 {
		goto bH
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i3
	if i3 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bH:
	if bg != 0 {
		goto dF
	}
	p = em
	q = en
	r = y
	goto b
dG:
	pa = m.G1
	pb = m.Env.Py_EnterRecursiveCall(m, pa+12836)
	a = m.M
	if pb != 0 {
		goto bI
	}
	i1 = m.T0[iB].(func(*base.Module, int32, int32, int32) int32)(m, k, iA, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if i1 != 0 {
		bg = i1
		goto as
	}
	pc = m.Env.PyErr_Occurred(m)
	a = m.M
	if pc != 0 {
		goto bI
	}
	pd = m.G1
	pe = m.G28
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	m.Env.PyErr_SetString(m, pf, pd+47128)
	a = m.M
bI:
	bg = 0
	goto as
dH:
	iC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iC {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iC + 1
dI:
	oZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	o0 = m.G32
	if oZ == o0 {
		goto dJ
	}
	ay = 0
	cL = -2147483646
	cM = ct
	aR = E
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	b4 = Fn11834(m, aR, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	if ay == 0 {
		goto au
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iH {
		goto au
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iI
	if iI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iJ {
		goto bJ
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iK
	if iK != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bJ:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iL
	if b4 != 0 {
		goto dK
	}
	i7 = iL
	i8 = 326
	goto bG
bw:
	it = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	cK = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(it))) = aw
	if cK == 0 {
		goto av
	}
	iu = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iu {
		goto av
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iv
	if iv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
av:
	if o == 0 {
		goto aw
	}
	iw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iw {
		goto aw
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ix
	if ix != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	if n == 0 {
		goto ax
	}
	iy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iy {
		goto ax
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iz
	if iz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	oW = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[232])))
	oX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(oX)+64))
	if iB != 0 {
		goto dG
	}
	oY = m.Env.PyObject_Call(m, k, iA, int32(0))
	a = m.M
	bg = oY
	goto as
dk:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dL
	}
	nG = m.G8
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = m.Env.PyErr_GivenExceptionMatches(m, g9, nH)
	a = m.M
	if nI == 0 {
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	ha = Fn11841(m, d1)
	a = m.M
	if ha == 0 {
		goto bF
	}
	aj = ha
	goto bx
dl:
	nM = m.Env.PyObject_GetAttr(m, aj, hb)
	a = m.M
	X = nM
	goto dm
dn:
	cD = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < hf {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = hf + 1
dM:
	hg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hg {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = hg + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	hh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hh {
		goto bK
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hi
	if hi != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bK:
	bY = cE
	bb = cD
	hj = 3
	hk = b + 52
	goto do
dq:
	G = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if G == 0 {
		u = d
		v = e
		w = al
		x = ak
		goto c
	}
	hC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hC {
		goto bL
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hD
	if hD != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bL:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d6
	n1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(n1)+112))
	bc = m.T0[d7].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	if bc == d6 {
		hF = d6
		goto dO
	}
	hE = m.T0[d7].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hE
	if hE != 0 {
		goto dP
	}
	hF = 1
dO:
	hG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hG {
		goto bM
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hH
	if hH != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bM:
	hI = 0
	n2 = Fn11935(m)
	a = m.M
	if n2 != 0 {
		u = d
		v = e
		w = hI
		x = ak
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hF
	hJ = m.G1
	if bc != 0 {
		goto dQ
	}
	hK = 26280
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hJ + hK
	n3 = m.G39
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_Format(m, n4, hJ+49410, b+32)
	a = m.M
	u = d
	v = e
	w = hI
	x = ak
	goto c
dS:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	hy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hy {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = hy + 1
dT:
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	hz = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hz {
		d5 = b0
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = hz + 1
	d5 = b0
	goto bB
bA:
	if bZ < 3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	nU = m.G1
	nV = m.G39
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_Format(m, nW, nU+98481, b)
	a = m.M
	u = d
	v = e
	w = al
	x = ak
	goto c
dp:
	hv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hv == 2 {
		goto dS
	}
	bZ = hv
	goto bA
dU:
	d3 = 0
	if bZ < d3 {
		u = d
		v = e
		w = d3
		x = ak
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bZ
	hw = m.G1
	if bZ == 1 {
		goto dV
	}
	hx = 26280
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hw + hx
	nY = m.G39
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_Format(m, nZ, hw+49410, b+16)
	a = m.M
	u = d
	v = e
	w = d3
	x = ak
	goto c
dV:
	hx = 99017
	goto dW
dP:
	n6 = m.T0[d7].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	n7 = Fn11938(m, n6)
	a = m.M
	if 0 <= n7 {
		goto dX
	}
	u = d
	v = e
	w = G
	x = ak
	goto c
dQ:
	hK = 99017
	goto dR
dX:
	hL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hL {
		I = bc
		goto ap
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hM
	if hM != 0 {
		I = bc
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	I = bc
	goto ap
dt:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto bN
	}
	oa = m.G8
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = m.Env.PyErr_GivenExceptionMatches(m, hV, ob)
	a = m.M
	if oc != 0 {
		goto dY
	}
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hW
	bh = hW
	goto j
bN:
	d9 = Fn11841(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d9
	if d9 == 0 {
		bh = al
		goto j
	}
	aQ = d9
	goto dv
dY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bN
dw:
	og = m.Env.PyObject_GetAttr(m, aQ, hX)
	a = m.M
	g = og
	goto dx
dy:
	hZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hZ {
		goto bO
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h0
	if h0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	oh = m.G12
	if b2 != oh {
		goto dZ
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oi = m.G12
	if h1 != oi {
		goto d0
	}
	pU = *(*float64)(unsafe.Add(a, uint32(h)+8))
	pV = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_eq(pU, pV) != 0 {
		goto f
	}
	j = 1
a:
	iq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iq {
		goto bP
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ir
	if ir != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bP:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = is
	if j == is {
		goto dH
	}
	em = h
	en = I
	goto bw
f:
	j = 0
	goto a
d1:
	oU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	oV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = base.B2i32(oU-oV != 0)
	goto a
g:
	ip = 0
	if ax < ip {
		bh = ip
		goto j
	}
	j = ax
	goto a
ay:
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	ax = el
	goto g
k:
	ao = m.Env.PyObject_RichCompare(m, h, g, int32(3))
	a = m.M
	if ao == 0 {
		bh = al
		goto j
	}
	oP = m.G33
	if ao == oP {
		goto bQ
	}
	oQ = m.G34
	if ao == oQ {
		goto bQ
	}
	oR = m.G5
	if ao != oR {
		goto d2
	}
bQ:
	oS = m.G33
	cJ = base.B2i32(ao == oS)
d3:
	in = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < in {
		ax = cJ
		goto g
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = io
	if io != 0 {
		ax = cJ
		goto g
	}
	ek = ao
	el = cJ
	goto ay
dZ:
	oq = m.G11
	if b2 != oq {
		goto d4
	}
	if h == g {
		goto f
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	or = m.G11
	if h6 != or {
		goto d5
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cH != ed {
		goto d6
	}
	b3 = int32(uint32(cH) >> 3)
d7:
	if b3 != 0 {
		goto d8
	}
	j = 0
	goto a
d0:
	oj = m.G11
	if h1 != oj {
		goto k
	}
	ca = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(ea) {
		goto d9
	}
	h2 = 1
	ok = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_eq(ca, base.F64_convert_i32_s(ok*(h2-ea&3))) != 0 {
		goto f
	}
	j = h2
	goto a
d9:
	eb = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ca)<<1) {
		j = eb
		goto a
	}
	h3 = ea & 3
	if base.F64_ge(ca, float64(0)) == 0 {
		goto ea
	}
	ec = 1
	if uint32(ec) < uint32(h3) {
		j = ec
		goto a
	}
	if base.F64_lt(ca, float64(1.073741824e+09)) != 0 {
		j = ec
		goto a
	}
eb:
	am = m.Env.PyObject_RichCompare(m, h, g, int32(3))
	a = m.M
	if am == 0 {
		bh = al
		goto j
	}
	ol = m.G33
	if am == ol {
		goto bR
	}
	om = m.G34
	if am == om {
		goto bR
	}
	on = m.G5
	if am != on {
		goto ec
	}
bR:
	oo = m.G33
	cG = base.B2i32(am == oo)
ed:
	h4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < h4 {
		ax = cG
		goto g
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h5
	if h5 == 0 {
		ek = am
		el = cG
		goto ay
	}
	ax = cG
	goto g
ea:
	if h3 == 0 {
		j = eb
		goto a
	}
	if base.F64_gt(ca, float64(-1.073741824e+09)) != 0 {
		j = eb
		goto a
	}
	goto eb
ec:
	op = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	cG = op
	goto ed
d4:
	oB = m.G15
	if b2 != oB {
		goto ee
	}
	if h == g {
		goto f
	}
	oC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oD = m.G15
	if oC != oD {
		goto k
	}
	oE = m.Env.PyUnicode_Equal(m, h, g)
	a = m.M
	j = base.B2i32(oE == 0)
	goto a
d5:
	ou = m.G12
	if h6 != ou {
		goto k
	}
	cb = *(*float64)(unsafe.Add(a, uint32(g)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(eh) {
		goto ef
	}
	ih = 1
	ov = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_ne(cb, base.F64_convert_i32_s(ov*(ih-eh&3))) != 0 {
		j = ih
		goto a
	}
	goto f
d6:
	h7 = 3
	h8 = cH & h7
	if h8 != ed&h7 {
		j = 1
		goto a
	}
	h9 = 1
	ia = 3
	ib = int32(uint32(cH) >> (uint(ia) % 32))
	if base.B2i32(ib-int32(uint32(ed)>>(uint(ia)%32)) != 0)&base.B2i32(h8 != h9) != 0 {
		j = h9
		goto a
	}
	b3 = ib
	goto d7
d8:
	if b3 == 1 {
		goto d1
	}
	ic = b3 << 2
	id = 8
	ee = b3
	ef = g + ic + id
	eg = h + ic + id
eg:
	os = *(*int32)(unsafe.Add(a, uint32(eg)))
	ot = *(*int32)(unsafe.Add(a, uint32(ef)))
	ie = os - ot
	if uint32(ee) < 2 {
		goto eh
	}
	ig = -4
	if ie == 0 {
		ee = ee + -1
		ef = ef + ig
		eg = eg + ig
		goto eg
	}
eh:
	j = base.B2i32(ie != 0)
	goto a
ef:
	ei = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(cb)<<1) {
		j = ei
		goto a
	}
	ii = eh & 3
	if base.F64_ge(cb, float64(0)) == 0 {
		goto ei
	}
	ej = 1
	if uint32(ej) < uint32(ii) {
		j = ej
		goto a
	}
	if base.F64_lt(cb, float64(1.073741824e+09)) != 0 {
		j = ej
		goto a
	}
ej:
	an = m.Env.PyObject_RichCompare(m, h, g, int32(3))
	a = m.M
	if an == 0 {
		bh = al
		goto j
	}
	ow = m.G33
	if an == ow {
		goto bS
	}
	ox = m.G34
	if an == ox {
		goto bS
	}
	oy = m.G5
	if an != oy {
		goto ek
	}
bS:
	oz = m.G33
	cI = base.B2i32(an == oz)
el:
	ij = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ij {
		ax = cI
		goto g
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ik
	if ik == 0 {
		ek = an
		el = cI
		goto ay
	}
	ax = cI
	goto g
ei:
	if ii == 0 {
		j = ei
		goto a
	}
	if base.F64_gt(cb, float64(-1.073741824e+09)) != 0 {
		j = ei
		goto a
	}
	goto ej
ek:
	oA = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	cI = oA
	goto el
ee:
	oF = m.G17
	if b2 != oF {
		goto em
	}
	if h == g {
		goto f
	}
	il = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oG = m.G17
	if il != oG {
		goto en
	}
	oH = Fn11962(m, h, g)
	a = m.M
	j = oH
	goto a
em:
	oK = m.G25
	if b2 != oK {
		goto k
	}
	if h == g {
		goto f
	}
	im = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oL = m.G25
	if im != oL {
		goto eo
	}
	oM = Fn11964(m, h, g)
	a = m.M
	j = oM
	goto a
en:
	oI = m.G25
	if il != oI {
		goto k
	}
	oJ = Fn11963(m, h, g)
	a = m.M
	j = oJ
	goto a
eo:
	oN = m.G17
	if im != oN {
		goto k
	}
	oO = Fn11965(m, h, g)
	a = m.M
	j = oO
	goto a
d2:
	oT = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	cJ = oT
	goto d3
dJ:
	bd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iD {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = iD + 1
ep:
	iE = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iE {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = iE + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	eo = 3
	ep = b + 52
	iF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iF {
		ay = bd
		cL = eo
		cM = ep
		aR = be
		goto at
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iG
	if iG != 0 {
		ay = bd
		cL = eo
		cM = ep
		aR = be
		goto at
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ay = bd
	cL = eo
	cM = ep
	aR = be
	goto at
dK:
	iM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iM {
		goto bT
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iN
	if iN != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bT:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iO
	if o == iO {
		goto az
	}
	iP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iP {
		goto az
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iQ
	if iQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	if aw == 0 {
		goto aA
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iR {
		goto aA
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iS
	if iS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aA:
	if n == 0 {
		goto aB
	}
	iT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iT {
		goto aB
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iU
	if iU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aB:
	o1 = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[232])))
	o2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(o2)+64))
	if iW != 0 {
		goto er
	}
	o3 = m.Env.PyObject_Call(m, k, iV, int32(0))
	a = m.M
	bf = o3
bU:
	iY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iY {
		goto bV
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iZ
	if iZ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bV:
	if bf != 0 {
		goto es
	}
	p = h
	q = I
	r = y
	goto b
er:
	o4 = m.G1
	o5 = m.Env.Py_EnterRecursiveCall(m, o4+12836)
	a = m.M
	if o5 != 0 {
		goto bW
	}
	iX = m.T0[iW].(func(*base.Module, int32, int32, int32) int32)(m, k, iV, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iX != 0 {
		bf = iX
		goto bU
	}
	o6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o6 != 0 {
		goto bW
	}
	o7 = m.G1
	o8 = m.G28
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	m.Env.PyErr_SetString(m, o9, o7+47128)
	a = m.M
bW:
	bf = 0
	goto bU
es:
	i0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if i0 <= 1073741823 {
		goto dE
	}
	ap = h
	aq = I
	goto i
dF:
	i4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < i4 {
		goto bX
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = i5
	if i5 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bX:
	b5 = em
	b6 = en
	b7 = y
	goto c7
c1:
	pi = m.G1
	pj = m.Env.Py_EnterRecursiveCall(m, pi+12836)
	a = m.M
	if pj != 0 {
		goto bY
	}
	jk = m.T0[jj].(func(*base.Module, int32, int32, int32) int32)(m, k, bm, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jk != 0 {
		J = jk
		goto bf
	}
	pk = m.Env.PyErr_Occurred(m)
	a = m.M
	if pk != 0 {
		goto bY
	}
	pl = m.G1
	pm = m.G28
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	m.Env.PyErr_SetString(m, pn, pl+47128)
	a = m.M
bY:
	J = 0
	goto bf
c2:
	ps = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	eq = ps
	goto c3
c4:
	if bj == 0 {
		goto aC
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jr {
		goto aC
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = js
	if js != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aC:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jt
	if bk == jt {
		goto aD
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ju {
		goto aD
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jv
	if jv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aD:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jw
	if bl == jw {
		goto aE
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jx {
		goto aE
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jy
	if jy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aE:
	jz = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	cQ = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = aw
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jA
	if cQ == jA {
		goto aF
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jB {
		goto aF
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jC
	if jC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aF:
	if o == 0 {
		goto aG
	}
	jD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jD {
		goto aG
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jE
	if jE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	if n == 0 {
		ap = B
		aq = C
		goto i
	}
	jF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jF {
		ap = B
		aq = C
		goto i
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jG
	if jG != 0 {
		ap = B
		aq = C
		goto i
	}
	jH = B
	jI = C
	jJ = n
	goto bt
c5:
	jV = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(jV <= 1073741823) {
		p = B
		q = C
		r = y
		goto b
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jW
	if jW != 0 {
		p = B
		q = C
		r = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = B
	q = C
	r = y
	goto b
c6:
	px = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	py = *(*int32)(unsafe.Add(a, uint32(px)+84))
	if -1 < py {
		goto s
	}
	if -1 < j7 {
		goto s
	}
	pz = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if pz&1073741824 == 0 {
		goto s
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if pA&64 == 0 {
		goto s
	}
	es = *(*int32)(unsafe.Add(a, uint32(aS)+172))
	if es == 0 {
		goto et
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if j8 < 1 {
		goto r
	}
	et = es + 16
	j9 = j8
eu:
	pB = *(*int32)(unsafe.Add(a, uint32(et)))
	if pB == az {
		goto ab
	}
	ka = j9 + -1
	if ka == 0 {
		goto r
	}
	et = et + 4
	j9 = ka
	goto eu
s:
	pD = m.Env.PyErr_GivenExceptionMatches(m, aS, az)
	a = m.M
	ev = pD
	goto bk
et:
	eu = aS
ev:
	if eu == 0 {
		goto ew
	}
	kb = *(*int32)(unsafe.Add(a, uint32(eu)+128))
	if kb != az {
		eu = kb
		goto ev
	}
	goto ab
ew:
	pC = m.G30
	ev = base.B2i32(az == pC)
	goto bk
cr:
	if bs == 0 {
		goto aH
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lm {
		goto aH
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ln
	if ln != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aH:
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = lo
	if bt == lo {
		goto aI
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lp {
		goto aI
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lq
	if lq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aI:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = lr
	if bu == lr {
		goto aJ
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ls {
		goto aJ
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lt
	if lt != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aJ:
	lu = *(*int32)(unsafe.Add(a, uint32(br)+92))
	dw = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = b8
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = lv
	if dw == lv {
		goto aK
	}
	lw = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lw {
		goto aK
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lx
	if lx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aK:
	if Q == 0 {
		goto aL
	}
	ly = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ly {
		goto aL
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lz
	if lz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	if P == 0 {
		aV = f
		aW = K
		aX = L
		aY = N
		aZ = O
		a0 = R
		a1 = S
		goto h
	}
	lA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lA {
		aV = f
		aW = K
		aX = L
		aY = N
		aZ = O
		a0 = R
		a1 = S
		goto h
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lB
	if lB != 0 {
		aV = f
		aW = K
		aX = L
		aY = N
		aZ = O
		a0 = R
		a1 = S
		goto h
	}
	lC = f
	lD = K
	lE = L
	lF = N
	lG = O
	lH = P
	lI = R
	lJ = S
	goto a5
co:
	pI = m.G1
	pJ = m.Env.Py_EnterRecursiveCall(m, pI+12836)
	a = m.M
	if pJ != 0 {
		goto bZ
	}
	k7 = m.T0[k6].(func(*base.Module, int32, int32, int32) int32)(m, ar, aU, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if k7 != 0 {
		T = k7
		goto aX
	}
	pK = m.Env.PyErr_Occurred(m)
	a = m.M
	if pK != 0 {
		goto bZ
	}
	pL = m.G1
	pM = m.G28
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	m.Env.PyErr_SetString(m, pN, pL+47128)
	a = m.M
bZ:
	T = 0
	goto aX
cp:
	pS = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	ez = pS
	goto cq
}
