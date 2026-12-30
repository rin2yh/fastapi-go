//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p48"
	"unsafe"
)

func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var kD, b, ck, kE, cl, cm, dw, cn, dx, co, dy, cp, dz, kF, kG, dA int32
	var kH, dB, kI, dC, cq, dD, kJ, dE, kK, dF, cr, dG, kL, dH, kM, dI int32
	var cs, kN, bw, kO, kP, kQ, bx, dJ, dK, ar, by, dL, dM, bz, dN, dO int32
	var dP, bA, dQ, ct, cu, cv, cw, dR, kR, dS, kS, dT, cx, kT, dU, kU int32
	var dV, cy, kV, dW, kW, dX, B, V, bB, dY, C, kX, cz, kY, a0, dZ int32
	var as, kZ, d0, d1, d2, k0, k1, k2, bC, d3, d4, bD, d5, d6, bE, d7 int32
	var d8, d9, ea, k3, k4, k5, eb, L, k6, k7, cA, cB, ec, ed, ee, ef int32
	var a1, at, eg, eh, ei, i, ej, ek, el, em, k8, k9, la, cC, lb, en int32
	var eo, ep, eq, lc, a2, ld, le, lf, lg, er, es, et, eu, cD, ev, ew int32
	var cE, ex, ey, ez, eA, lh, N, eB, eC, eD, eE, li, lj, lk, ll, d int32
	var eF, eG, eH, lm, eI, eJ, ln, lo, lp, lq, eK, lr, eL, cF, cG, ls int32
	var lt, bF, lu, lv, a3, au, eM, eN, eO, lw, cH, lx, a4, eP, eQ, ly int32
	var lz, lA, eR, G, lB, lC, lD, eS, lE, lF, cI, cJ, D, cK, lG, eT int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, bG, eU, z, eV, cL int32
	var a5, a6, a7, bH, lS, eW, eX, eY, eZ, cM, lT, A, Y, e0, e1, lU int32
	var bI, bJ, cN, O, cO, e2, lV, e3, e4, cP, lW, a8, cQ, e5, lX, e6 int32
	var e7, lY, e8, bK, bL, cR, e9, lZ, fa, fb, l4, fc, l5, l6, l7, fd int32
	var fe, ff, fg, av, fh, fi, fj, fk, l8, l9, cS, cT, fl, fm, fn, fo int32
	var aw, Z, fp, fq, ma, mb, aa, fr, ab, fs, ft, fu, fv, fw, fx, fy int32
	var fz, cU, fA, fB, fC, fD, a9, fE, fF, fG, fH, bM, mc, md, ax, ba int32
	var me, mf, w, bb, fI, fJ, fK, fL, mg, mh, mi, mj, fM, fN, fO, cV int32
	var mk, fP, fQ, fR, ml, bc, mm, mn, mo, mp, fS, fT, fU, fV, cW, fW int32
	var fX, cX, fY, fZ, f0, f1, mq, P, f2, f3, f4, f5, mr, ms, mt, mu int32
	var j, f6, f7, f8, mv, mw, H, mx, my, mz, mA, f9, ga, gb, gc, gd int32
	var mB, bd, mC, mD, mE, mF, ge, gf, gg, cY, gh, gi, cZ, gj, gk, c0 int32
	var gl, gm, gn, gp, mG, Q, gq, gr, gs, gt, mH, mI, mJ, mK, v, gu int32
	var gv, gw, mL, mM, I, mN, mO, mP, mQ, gx, gy, gz, gA, gB, mR, be int32
	var mS, mT, mU, mV, gC, gD, gE, gF, gG, gH, c1, gI, gJ, c2, gK, gL int32
	var gM, gN, mW, R, gO, gP, gQ, gR, mX, mY, mZ, m0, k, gS, gT, m1 int32
	var m2, m3, m4, gU, gV, gW, m5, m6, m7, m8, gX, gY, m9, gZ, g0, g1 int32
	var c3, g2, y, na, g3, nb, g4, nc, nd, ne, bf, c4, g5, g6, nf, g7 int32
	var ng, nh, ni, nj, nk, g8, nl, g9, nm, bg, ha, hb, nn, hc, bN, hd int32
	var he, hf, hg, hh, no, np, nq, nr, ns, nt, nu, hi, hj, hk, S, nv int32
	var nw, nx, ny, hl, hm, hn, nz, bh, nA, nB, nC, nD, ho, hp, hq, hr int32
	var c5, hs, ht, c6, hu, hv, hw, hx, nE, ac, hy, ay, hz, hA, hB, bO int32
	var hC, hD, hE, hF, hG, hH, nF, bi, nG, nH, nI, nJ, hI, hJ, hK, hL int32
	var c7, hM, hN, c8, hO, hP, hQ, hR, nK, ad, hS, az, hT, hU, hV, bP int32
	var hW, hX, hY, hZ, bQ, h0, h1, h2, h3, h4, h5, f, c, g, h, nL int32
	var nM, J, nN, nO, nP, nQ, h6, h7, h8, h9, ia, nR, bj, nS, nT, nU int32
	var nV, ib, ic, id, ie, ig, c9, ih, ii, da, ij, ik, il, im, nW, T int32
	var in, io, ip, iq, nX, nY, nZ, n0, e, ir, is, it, n1, n2, K, n3 int32
	var n4, n5, n6, iu, iv, iw, ix, n7, bk, n8, n9, oa, ob, iy, iz, iA int32
	var iB, db, iC, iD, dc, iE, iF, iG, iH, oc, U, iI, iJ, iK, iL, od int32
	var oe, of, og, u, iM, iN, oh, iO, iP, oi, oj, ok, ol, iQ, dd, om int32
	var on, aA, oo, op, bR, iR, iS, iT, iU, oq, iV, iW, or, os, ot, ou int32
	var ov, iX, de, bS, iY, iZ, ow, i0, i1, ox, oy, oz, oA, oB, i2, df int32
	var bT, i3, i4, oC, oD, i5, i6, i7, oE, oF, bU, i8, i9, ja, jb, oG int32
	var oH, jc, jd, je, oI, oJ, bV, jf, jg, jh, ji, bW, jj, jk, aB, x int32
	var oK, jl, oL, jm, oM, oN, E, oO, jn, oP, jo, dg, oQ, oR, dh, jp int32
	var oS, oT, oU, oV, di, jq, W, jr, js, oW, jt, oX, ju, oY, oZ, F int32
	var jv, jw, o0, jx, o1, jy, dj, o2, o3, dk, jz, o4, o5, o6, o7, dl int32
	var jA, bX, jB, jC, jD, jE, jF, jG, aC, aD, aE, jH, jI, dm, dn, do int32
	var dp, dq, dr, aF, aG, aH, aI, aJ, aK, aL, jJ, ds, dt, du, dv, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, bY, bZ, b0, b1, b2, b3, b4, b5, aM int32
	var jS, jT, jU, b6, aN, aO, aP, aQ, aR, aS, aT, aU, jV, jW, bl, bm int32
	var bn, bo, bp, bq, br, ae, af, ag, ah, aV, aW, b7, b8, b9, ca, cb int32
	var cc, ai, cd, ce, cf, jX, jY, jZ, j0, j1, bs, j2, j3, j4, j5, bt int32
	var j6, j7, j8, j9, ka, kb, aX, aY, bu, kc, aZ, l, n, o, p, q int32
	var r, s, t, kd, aj, ak, al, am, an, ao, ap, aq, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, X, cg, ku, kv int32
	var ch, kw, kx, ci, ky, kz, cj, kA, kB, bv int32
	var kC, o8, o9 int64
	var pa, pb, pc, pd float64
	_, _, _, _ = kQ, kZ, k2, ns
	kD = m.G0
	b = kD - 128
	m.G0 = b
	kC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kC
	ck = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kE
	o8 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o9
	if l3 == 0 {
		goto Y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cl < 0 {
		goto s
	}
	if cl == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto b2
	default:
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 5006
	kZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto b4
	}
	d0 = as + 6718
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d0
	if l2 < 1 {
		goto b6
	}
	d1 = 4
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d1
	if l2 < 1 {
		goto b8
	}
	d2 = as + 27538
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d2
	k0 = m.G15
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, as+124398, b)
	a = m.M
k:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bC == 0 {
		goto t
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d3 {
		goto t
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = d4
	if d4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
t:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bD == 0 {
		goto u
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < d5 {
		goto u
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = d6
	if d6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
u:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bE == 0 {
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d7 {
		goto v
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = d8
	if d8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
v:
	d9 = m.G1
	Fn248(m, d9+4999, 255, d9+3496)
	a = m.M
	bv = 0
l:
	m.G0 = b + 128
	return bv
f:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cg == 0 {
		goto w
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ku {
		goto w
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kv
	if kv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
w:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ch == 0 {
		goto x
	}
	kw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kw {
		goto x
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kx
	if kx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
x:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ci == 0 {
		goto y
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ky {
		goto y
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kz
	if kz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
y:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cj == 0 {
		bv = X
		goto l
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kA {
		bv = X
		goto l
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kB
	if kB != 0 {
		bv = X
		goto l
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	bv = X
	goto l
m:
	ke = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ke {
		goto ad
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kf
	if kf != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	if ak == 0 {
		goto z
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kg {
		goto z
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kh
	if kh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
z:
	if an == 0 {
		goto A
	}
	ki = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ki {
		goto A
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kj
	if kj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
A:
	if aq == 0 {
		goto B
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kk {
		goto B
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kl
	if kl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
B:
	if am == 0 {
		goto C
	}
	km = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < km {
		goto C
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kn
	if kn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	if ap == 0 {
		goto D
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ko {
		goto D
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kp
	if kp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if al == 0 {
		goto E
	}
	kq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kq {
		goto E
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kr
	if kr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if ao == 0 {
		X = aj
		goto f
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ks {
		X = aj
		goto f
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kt
	if kt != 0 {
		X = aj
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	X = aj
	goto f
a:
	kd = m.G1
	Fn248(m, kd+4999, r, kd+3496)
	a = m.M
	aj = 0
	ak = l
	al = n
	am = o
	an = p
	ao = q
	ap = s
	aq = t
	goto m
ae:
	aZ = 0
	l = aZ
	n = aZ
	o = aZ
	p = aZ
	q = kc
	r = 261
	s = aZ
	t = aZ
	goto a
af:
	if eq == 0 {
		goto ag
	}
	lc = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[5])))
	ld = m.G18
	if a2 == ld {
		goto ah
	}
	le = m.G17
	if a2 == le {
		goto ah
	}
	lf = m.G5
	if a2 != lf {
		goto ca
	}
ah:
	lg = m.G18
	et = base.B2i32(a2 == lg)
cb:
	if et == 0 {
		goto ag
	}
	eu = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[5])))
	ev = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741824 <= ev {
		N = cD
		goto ai
	}
	ey = ev
	ez = cD
	eA = eu + 944488
cc:
	*(*int32)(unsafe.Add(a, uint32(ez))) = ey + 1
	lh = *(*int32)(unsafe.Add(a, uint32(eA)))
	N = lh
ai:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+52))
	eD = *(*int32)(unsafe.Add(a, uint32(eB)+56))
	if eD == 0 {
		goto aj
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if eE == 0 {
		goto aj
	}
	li = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, i, N)
	a = m.M
	d = li
ak:
	if d != 0 {
		goto cd
	}
	eF = 0
	fD = eF
	a9 = N
	fE = eF
	fF = 261
ce:
	if a9 == 0 {
		goto F
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fG {
		goto F
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fH
	if fH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
F:
	bM = 0
	bY = fD
	bZ = fE
	b0 = bM
	b1 = bM
	b2 = 0
	b3 = fF
	b4 = bM
	b5 = bM
al:
	aM = 0
	if bY == aM {
		j1 = aM
		bs = bZ
		j2 = b0
		j3 = b1
		j4 = b2
		j5 = b3
		bt = aM
		j6 = b4
		j7 = b5
		goto cf
	}
	aW = bY
	b7 = bZ
	b8 = b0
	b9 = b1
	ca = b2
	cb = aM
	cc = b3
	ai = aM
	cd = aM
	ce = b4
	cf = b5
G:
	jX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jX {
		goto am
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jY
	if jY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
am:
	if ai == 0 {
		goto H
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jZ {
		goto H
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j0
	if j0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	j1 = cb
	bs = b7
	j2 = b8
	j3 = b9
	j4 = ca
	j5 = cc
	bt = cd
	j6 = ce
	j7 = cf
cf:
	if bs == 0 {
		goto I
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < j8 {
		goto I
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = j9
	if j9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
I:
	if bt == 0 {
		goto J
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ka {
		goto J
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = kb
	if kb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
J:
	l = d
	n = j2
	o = j3
	p = j4
	q = j1
	r = j5
	s = j6
	t = j7
	goto a
K:
	ep = m.G1
	Fn248(m, ep+4999, 258, ep+3496)
	a = m.M
	X = 0
	goto f
L:
	k6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k7 = m.G12
	if k6 == k7 {
		goto cg
	}
	a1 = L
	at = 0
	eg = -2147483648
	eh = b + 84
ch:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	i = Fn252(m, a1, eh, eg)
	a = m.M
	if at == ei {
		goto M
	}
	ej = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ej {
		goto M
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ek
	if ek != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	el = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < el {
		goto an
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = em
	if em != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
an:
	if i == 0 {
		goto K
	}
	k8 = m.G5
	k9 = m.G17
	la = m.G18
	cC = base.B2i32(B == la) | (base.B2i32(B == k9) | base.B2i32(B == k8))
	if cC != 1 {
		goto ci
	}
	lb = m.G18
	eq = base.B2i32(B == lb)
	goto af
cj:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto ck
	}
	k3 = m.G22
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, ea, k4)
	a = m.M
	if k5 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eb = Fn268(m, cz)
	a = m.M
	if eb == 0 {
		goto K
	}
	L = eb
	goto L
n:
	dY = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kX = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[3])))
	cz = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[4])))
	kY = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kX, cz, kY)
	a = m.M
	if a0 == 0 {
		goto cj
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dZ {
		L = a0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dZ + 1
	L = a0
	goto L
Y:
	ar = 0
	switch l2 + -1 {
	case 0:
		ct = ar
		cu = ar
		cv = ar
		goto ao
	case 1:
		dO = ar
		dP = ar
		goto ap
	case 2:
		dM = ar
		goto aq
	case 3:
		goto cl
	default:
		goto b3
	}
s:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bx == 0 {
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto k
Z:
	kF = m.G1
	kG = Fn344(m, l3, l1+l2<<2, b+80, b+112, l2, cl, kF+5006)
	a = m.M
	if kG < 0 {
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dA != 0 {
		cq = dA
		goto cm
	}
	kH = m.G18
	dB = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < dB {
		goto cn
	}
	kI = m.G18
	*(*int32)(unsafe.Add(a, uint32(kI))) = dB + 1
cn:
	dC = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	cq = dC
cm:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dD != 0 {
		cr = dD
		goto co
	}
	kJ = m.G17
	dE = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < dE {
		goto cp
	}
	kK = m.G17
	*(*int32)(unsafe.Add(a, uint32(kK))) = dE + 1
cp:
	dF = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dF
	cr = dF
co:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dG != 0 {
		cs = dG
		goto cq
	}
	kL = m.G17
	dH = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < dH {
		goto cr
	}
	kM = m.G17
	*(*int32)(unsafe.Add(a, uint32(kM))) = dH + 1
cr:
	dI = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dI
	cs = dI
cq:
	if l2 != 0 {
		B = cs
		V = cq
		bB = cr
		goto n
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kN != 0 {
		B = cs
		V = cq
		bB = cr
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw + 5006
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw + 124857
	kO = m.G15
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, bw+124398, b+48)
	a = m.M
	goto s
aa:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dz {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dz + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp
	goto Z
ab:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dy {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dy + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	goto aa
ac:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dx {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dx + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	goto ab
b2:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dw {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dw + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	goto ac
ao:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dR {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dR + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cw
	if cu != 0 {
		cx = cu
		goto cx
	}
	kR = m.G18
	dS = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < dS {
		goto cy
	}
	kS = m.G18
	*(*int32)(unsafe.Add(a, uint32(kS))) = dS + 1
cy:
	dT = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	cx = dT
cx:
	if cv != 0 {
		cy = cv
		goto cz
	}
	kT = m.G17
	dU = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < dU {
		goto cA
	}
	kU = m.G17
	*(*int32)(unsafe.Add(a, uint32(kU))) = dU + 1
cA:
	dV = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dV
	cy = dV
cz:
	if ct != 0 {
		B = ct
		V = cx
		bB = cy
		goto n
	}
	kV = m.G17
	dW = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < dW {
		goto cB
	}
	kW = m.G17
	*(*int32)(unsafe.Add(a, uint32(kW))) = dW + 1
cB:
	dX = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dX
	B = dX
	V = cx
	bB = cy
	goto n
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dQ {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dQ + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	ct = dP
	cu = bA
	cv = dO
	goto ao
aq:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dN {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dN + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	dO = bz
	dP = dM
	goto ap
cl:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dL {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dL + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = by
	dM = by
	goto aq
b4:
	d0 = as + 7192
	goto b5
b6:
	d1 = 1
	goto b7
b8:
	d2 = as + 124857
	goto b9
cg:
	cA = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ec {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = ec + 1
cF:
	ed = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ed {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ed + 1
cG:
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto ar
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	a1 = cA
	at = cB
	eg = 1
	eh = b + 80
	goto ch
ci:
	en = 0
	eo = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if en <= eo {
		eq = eo
		goto af
	}
	kc = en
	goto ae
ag:
	ew = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[6])))
	ex = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ex {
		N = cE
		goto ai
	}
	ey = ex
	ez = cE
	eA = ew + 944096
	goto cc
ca:
	er = 0
	es = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if es < er {
		kc = er
		goto ae
	}
	et = es
	goto cb
aj:
	if eC == 0 {
		goto cH
	}
	lj = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	if lj != 0 {
		lk = Fn374(m, i, N)
		a = m.M
		d = lk
		goto ak
	}
cH:
	ll = Fn375(m, i, N)
	a = m.M
	d = ll
	goto ak
d:
	bu = 0
	l = d
	n = bu
	o = bu
	p = bu
	q = aX
	r = aY
	s = bu
	t = bu
	goto a
as:
	aX = 0
	aY = 266
	goto d
c:
	aV = 0
	aW = G
	b7 = ae
	b8 = aV
	b9 = aV
	ca = aV
	cb = aV
	cc = af
	ai = ag
	cd = ah
	ce = aV
	cf = aV
	goto G
g:
	l = d
	n = bl
	o = bm
	p = bn
	q = bo
	r = bp
	s = bq
	t = br
	goto a
o:
	jV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jV {
		bl = aO
		bm = aP
		bn = aQ
		bo = aR
		bp = aS
		bq = aT
		br = aU
		goto g
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jW
	if jW != 0 {
		bl = aO
		bm = aP
		bn = aQ
		bo = aR
		bp = aS
		bq = aT
		br = aU
		goto g
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	bl = aO
	bm = aP
	bn = aQ
	bo = aR
	bp = aS
	bq = aT
	br = aU
	goto g
at:
	b6 = 0
	l = d
	n = b6
	o = b6
	p = w
	q = jT
	r = jU
	s = b6
	t = b6
	goto a
au:
	jT = jS
	jU = 271
	goto at
cI:
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[7])))
	ax = m.Env.PyNumber_Add(m, md, ab)
	a = m.M
	if ax != 0 {
		goto cJ
	}
	ba = 0
	l = d
	n = ba
	o = ba
	p = ab
	q = ba
	r = 268
	s = ba
	t = ba
	goto a
cd:
	eG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eG {
		goto av
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eH
	if eH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	lm = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[8])))
	if d == eI {
		goto cK
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ln = m.G26
	if eJ != ln {
		goto cL
	}
	lo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lo&-6 != 8 {
		goto aw
	}
	lp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cF = base.B2i32(lp == 127)
ax:
	if cF == 0 {
		goto aw
	}
cK:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cG
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lt
	bF = 263
	lu = m.G9
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	a3 = Fn252(m, lv, b+84, -2147483647)
	a = m.M
	if a3 == cG {
		aX = cG
		aY = bF
		goto d
	}
	au = 0
	Fn293(m, a3, au, au, au)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eM {
		aX = au
		aY = bF
		goto d
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eN
	if eN != 0 {
		aX = au
		aY = bF
		goto d
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aX = au
	aY = bF
	goto d
aw:
	eO = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[3])))
	cH = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[10])))
	lx = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cH, lx)
	a = m.M
	if a4 == 0 {
		goto cM
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eP {
		G = a4
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = eP + 1
	G = a4
ay:
	lB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lC = m.G26
	if lB != lC {
		goto cN
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if lD&2 != 0 {
		goto cO
	}
	eS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eS {
		D = C
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eS + 1
	D = C
az:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lG = m.G27
	if cK != lG {
		goto cP
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eT {
		z = d
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eT + 1
	z = d
aA:
	eV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cL = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[11])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[12])))
	a7 = 266
	bH = 0
	lS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eW = 2
	eX = lS + eW
	eY = eV<<25>>31 + int32(uint32(eV)>>(uint(eW)%32))&7
	eZ = 4
	if eY < eZ {
		goto cQ
	}
	cM = eZ
cR:
	lT = *(*int32)(unsafe.Add(a, uint32(cL+144576+cM<<2)))
	A = m.Env.PyUnicode_New(m, eX, lT)
	a = m.M
	if A == 0 {
		ae = z
		af = a7
		ag = D
		ah = bH
		goto c
	}
	Y = cM >> 1
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if e0&32 == 0 {
		goto cS
	}
	if e0&64 != 0 {
		goto cT
	}
	e1 = 28
cU:
	bI = A + e1
cV:
	bJ = int32(base.Ui32(int32(2147483647)) >> (uint(Y) % 32))
	if bJ < eX {
		goto p
	}
	cN = int32(1) << (uint(Y) % 32)
	O = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if O == 0 {
		goto N
	}
	if bJ < O {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if cO&32 == 0 {
		goto cW
	}
	if cO&64 != 0 {
		goto cX
	}
	e2 = 28
cY:
	e3 = a6 + e2
cZ:
	if int32(uint32(cO)>>2)&7 != cN {
		goto c0
	}
	e4 = O << (uint(Y) % 32)
	if e4 == 0 {
		goto N
	}
	base.MemoryCopy(m, bI, e3, e4)
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if a8 == 0 {
		bK = O
		goto aB
	}
	if bJ-a8 < O {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if cQ&32 == 0 {
		goto c1
	}
	if cQ&64 != 0 {
		goto c2
	}
	e5 = 28
c3:
	e6 = z + e5
c4:
	if int32(uint32(cQ)>>2)&7 == cN {
		goto c5
	}
	e7 = 0
	lY = m.Env.PyUnicode_CopyCharacters(m, A, O, z, e7, a8)
	a = m.M
	if e7 <= lY {
		goto O
	}
P:
	fd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fd {
		ae = z
		af = a7
		ag = D
		ah = bH
		goto c
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fe
	if fe != 0 {
		ae = z
		af = a7
		ag = D
		ah = bH
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ae = z
	af = a7
	ag = D
	ah = bH
	goto c
cL:
	lq = m.G10
	if eJ == lq {
		pa = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cF = base.F64_eq(pa, float64(127))
		goto ax
	}
	eK = 0
	lr = m.Env.PyObject_RichCompare(m, d, eI, int32(2))
	a = m.M
	eL = Fn361(m, lr)
	a = m.M
	if eK <= eL {
		cF = eL
		goto ax
	}
	aX = eK
	aY = 262
	goto d
cM:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto c6
	}
	ly = m.G22
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, eQ, lz)
	a = m.M
	if lA == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c6:
	eR = Fn268(m, cH)
	a = m.M
	if eR == 0 {
		goto as
	}
	G = eR
	goto ay
aC:
	if cI != 0 {
		D = cI
		goto az
	}
	cJ = 0
	ae = cJ
	af = 266
	ag = cJ
	ah = cJ
	goto c
cN:
	lF = m.Env.PyNumber_Absolute(m, C)
	a = m.M
	cI = lF
	goto aC
cO:
	lE = Fn389(m, C)
	a = m.M
	cI = lE
	goto aC
cP:
	lH = m.G26
	if cK != lH {
		goto c7
	}
	lI = m.G26
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+44))
	lK = m.T0[lJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bG = lK
aD:
	if bG != 0 {
		z = bG
		goto aA
	}
	eU = 0
	ae = eU
	af = 266
	ag = D
	ah = eU
	goto c
c7:
	lL = m.G10
	if cK == lL {
		lM = m.G10
		lN = *(*int32)(unsafe.Add(a, uint32(lM)+44))
		lO = m.T0[lN].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bG = lO
		goto aD
	}
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[13])))
	lR = m.Env.PyObject_Format(m, d, lQ)
	a = m.M
	bG = lR
	goto aD
cQ:
	cM = eY
	goto cR
cS:
	lU = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bI = lU
	goto cV
cT:
	e1 = 20
	goto cU
q:
	ff = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ff {
		goto aE
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fg
	if fg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	av = m.Env.PyObject_Format(m, D, A)
	a = m.M
	if av != 0 {
		goto c8
	}
	ae = 0
	af = a7
	ag = D
	ah = A
	goto c
p:
	l5 = m.G1
	l6 = m.G34
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.Env.PyErr_SetString(m, l7, l5+55153)
	a = m.M
	goto P
cW:
	lV = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	e3 = lV
	goto cZ
cX:
	e2 = 20
	goto cY
c0:
	cP = 0
	lW = m.Env.PyUnicode_CopyCharacters(m, A, cP, a6, cP, O)
	a = m.M
	if lW < cP {
		goto P
	}
	goto N
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if bL == 0 {
		goto q
	}
	if bJ-bL < bK {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if cR&32 == 0 {
		goto c9
	}
	if cR&64 != 0 {
		goto da
	}
	e9 = 28
db:
	fa = a5 + e9
dc:
	if int32(uint32(cR)>>2)&7 == cN {
		goto dd
	}
	fb = 0
	l4 = m.Env.PyUnicode_CopyCharacters(m, A, bK, a5, fb, bL)
	a = m.M
	if l4 < fb {
		goto P
	}
	goto q
c1:
	lX = *(*int32)(unsafe.Add(a, uint32(z)+28))
	e6 = lX
	goto c4
c2:
	e5 = 20
	goto c3
O:
	bK = a8 + O
	goto aB
c5:
	e8 = a8 << (uint(Y) % 32)
	if e8 == 0 {
		goto O
	}
	base.MemoryCopy(m, int32(int64(bI)+int64(O<<(uint(Y)%32))), e6, e8)
	goto O
c9:
	lZ = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	fa = lZ
	goto dc
da:
	e9 = 20
	goto db
dd:
	fc = bL << (uint(Y) % 32)
	if fc == 0 {
		goto q
	}
	base.MemoryCopy(m, int32(int64(bI)+int64(bK<<(uint(Y)%32))), fa, fc)
	goto q
c8:
	fh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fh {
		goto aF
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fi
	if fi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aF:
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fj {
		goto aG
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fk
	if fk != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	l8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l9 = m.G12
	if l8 == l9 {
		goto de
	}
	aw = G
	Z = 0
	fp = -2147483646
	fq = b + 80 | 4
df:
	ma = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	mb = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[14])))
	if aa == 0 {
		fA = aw
		fB = Z
		fC = av
		goto dg
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fr {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fr + 1
dh:
	ab = m.Env.PyObject_Vectorcall(m, aw, fq, fp, aa)
	a = m.M
	if Z == 0 {
		goto Q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fs {
		goto Q
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ft
	if ft != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Q:
	fu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fu {
		goto aH
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fv
	if fv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	fw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fw {
		goto aI
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fx
	if fx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	fy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fy {
		goto aJ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fz
	if fz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aJ:
	if ab != 0 {
		goto cI
	}
	cU = 0
	fA = cU
	fB = cU
	fC = cU
dg:
	fD = fA
	a9 = fB
	fE = fC
	fF = 266
	goto ce
de:
	cS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fl {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fl + 1
di:
	fm = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fm {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fm + 1
dj:
	fn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fn {
		goto aK
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fo
	if fo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aK:
	aw = cS
	Z = cT
	fp = 3
	fq = b + 80
	goto df
cJ:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[15])))
	w = m.Env.PyNumber_Add(m, ax, mf)
	a = m.M
	if w == 0 {
		bb = 0
		aN = ax
		aO = bb
		aP = bb
		aQ = ab
		aR = bb
		aS = 268
		aT = bb
		aU = bb
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fI {
		goto aL
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fJ
	if fJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto aM
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fL
	if fL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aM:
	mg = m.G18
	if V == mg {
		goto aN
	}
	mh = m.G17
	if V == mh {
		goto aN
	}
	mi = m.G5
	if V != mi {
		goto dk
	}
aN:
	mj = m.G18
	fO = base.B2i32(V == mj)
dl:
	if fO != 0 {
		goto dm
	}
	cV = 0
	f = cV
	c = w
	g = cV
	h = cV
h:
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[16])))
	J = Fn390(m, C, nM)
	a = m.M
	if J != 0 {
		goto dn
	}
	id = 0
do:
	l = d
	n = 0
	o = f
	p = c
	q = id
	r = 282
	s = g
	t = h
	goto a
dk:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if fM <= fN {
		fO = fN
		goto dl
	}
	jT = fM
	jU = 270
	goto at
aO:
	bY = jL
	bZ = 0
	b0 = jM
	b1 = jN
	b2 = jO
	b3 = jP
	b4 = jQ
	b5 = jR
	goto al
R:
	jK = 0
	jL = ds
	jM = jK
	jN = dt
	jO = w
	jP = du
	jQ = jK
	jR = dv
	goto aO
i:
	jJ = 0
	if aF != 0 {
		aN = aF
		aO = aG
		aP = aH
		aQ = aI
		aR = jJ
		aS = aJ
		aT = aK
		aU = aL
		goto o
	}
	bl = aG
	bm = aH
	bn = aI
	bo = jJ
	bp = aJ
	bq = aK
	br = aL
	goto g
S:
	aF = dm
	aG = 0
	aH = dn
	aI = do
	aJ = dp
	aK = dq
	aL = dr
	goto i
aP:
	l = d
	n = 0
	o = v
	p = w
	q = jI
	r = 276
	s = k
	t = j
	goto a
dm:
	if cC == 0 {
		goto dp
	}
	mk = m.G18
	fR = base.B2i32(B == mk)
dq:
	if fR == 0 {
		goto aQ
	}
	ml = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[17])))
	mm = m.G18
	if bc == mm {
		goto aR
	}
	mn = m.G17
	if bc == mn {
		goto aR
	}
	mo = m.G5
	if bc != mo {
		goto dr
	}
aR:
	mp = m.G18
	fU = base.B2i32(bc == mp)
ds:
	if fU == 0 {
		goto aQ
	}
	fV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[17])))
	fW = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741824 <= fW {
		P = cW
		goto aS
	}
	fZ = cW
	f0 = fW
	f1 = fV + 944484
dt:
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f0 + 1
	mq = *(*int32)(unsafe.Add(a, uint32(f1)))
	P = mq
aS:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+52))
	f4 = *(*int32)(unsafe.Add(a, uint32(f2)+56))
	if f4 == 0 {
		goto aT
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	if f5 == 0 {
		goto aT
	}
	mr = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, i, P)
	a = m.M
	j = mr
aU:
	if j != 0 {
		goto du
	}
	f6 = 0
	ds = P
	dt = f6
	du = 271
	dv = f6
	goto R
dp:
	fP = 0
	fQ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if fQ < fP {
		jS = fP
		goto au
	}
	fR = fQ
	goto dq
aQ:
	fX = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[18])))
	fY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fY {
		P = cX
		goto aS
	}
	fZ = cX
	f0 = fY
	f1 = fX + 943288
	goto dt
dr:
	fS = 0
	fT = m.Env.PyObject_IsTrue(m, bc)
	a = m.M
	if fT < fS {
		jS = fS
		goto au
	}
	fU = fT
	goto ds
aT:
	if f3 == 0 {
		goto dv
	}
	ms = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	if ms != 0 {
		mt = Fn374(m, i, P)
		a = m.M
		j = mt
		goto aU
	}
dv:
	mu = Fn375(m, i, P)
	a = m.M
	j = mu
	goto aU
du:
	f7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f7 {
		goto aV
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f8
	if f8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[16])))
	H = Fn390(m, C, mw)
	a = m.M
	if H != 0 {
		goto dw
	}
	gg = 0
dx:
	cY = 0
	l = d
	n = cY
	o = cY
	p = w
	q = gg
	r = 272
	s = cY
	t = j
	goto a
T:
	gq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+52))
	gs = *(*int32)(unsafe.Add(a, uint32(gq)+56))
	if gs == 0 {
		goto aW
	}
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	if gt == 0 {
		goto aW
	}
	mH = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, i, Q)
	a = m.M
	v = mH
aX:
	if v != 0 {
		goto dy
	}
	gu = 0
	dm = Q
	dn = gu
	do = w
	dp = 272
	dq = gu
	dr = j
	goto S
aY:
	*(*int32)(unsafe.Add(a, uint32(gn))) = gm + 1
	mG = *(*int32)(unsafe.Add(a, uint32(gp)))
	Q = mG
	goto T
aZ:
	gk = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[19])))
	gl = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gl {
		Q = c0
		goto T
	}
	gm = gl
	gn = c0
	gp = gk + 945408
	goto aY
a0:
	if gh == 0 {
		goto aZ
	}
	gi = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[20])))
	gj = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741824 <= gj {
		Q = cZ
		goto T
	}
	gm = gj
	gn = cZ
	gp = gi + 945180
	goto aY
dw:
	mx = m.G18
	if H == mx {
		goto a1
	}
	my = m.G17
	if H == my {
		goto a1
	}
	mz = m.G5
	if H != mz {
		goto dz
	}
a1:
	mA = m.G18
	gb = base.B2i32(H == mA)
dA:
	gc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gc {
		goto a2
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gd
	if gd != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	if gb == 0 {
		goto aZ
	}
	mB = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[20])))
	mC = m.G18
	if bd == mC {
		goto a3
	}
	mD = m.G17
	if bd == mD {
		goto a3
	}
	mE = m.G5
	if bd != mE {
		goto dB
	}
a3:
	mF = m.G18
	gh = base.B2i32(bd == mF)
	goto a0
dz:
	f9 = 0
	ga = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if f9 <= ga {
		gb = ga
		goto dA
	}
	ds = H
	dt = f9
	du = 272
	dv = j
	goto R
dB:
	ge = 0
	gf = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	if ge <= gf {
		gh = gf
		goto a0
	}
	gg = ge
	goto dx
aW:
	if gr == 0 {
		goto dC
	}
	mI = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	if mI != 0 {
		mJ = Fn374(m, i, Q)
		a = m.M
		v = mJ
		goto aX
	}
dC:
	mK = Fn375(m, i, Q)
	a = m.M
	v = mK
	goto aX
dy:
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto a4
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a4:
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[16])))
	I = Fn390(m, C, mM)
	a = m.M
	if I != 0 {
		goto dD
	}
	gE = 0
dE:
	gF = 0
	l = d
	n = gF
	o = v
	p = w
	q = gE
	r = 273
	s = gF
	t = j
	goto a
U:
	gO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+52))
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)+56))
	if gQ == 0 {
		goto a5
	}
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	if gR == 0 {
		goto a5
	}
	mX = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, i, R)
	a = m.M
	k = mX
a6:
	if k != 0 {
		goto dF
	}
	ds = R
	dt = v
	du = 273
	dv = j
	goto R
a7:
	*(*int32)(unsafe.Add(a, uint32(gL))) = gM + 1
	mW = *(*int32)(unsafe.Add(a, uint32(gN)))
	R = mW
	goto U
a8:
	gJ = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[21])))
	gK = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gK {
		R = c2
		goto U
	}
	gL = c2
	gM = gK
	gN = gJ + 945412
	goto a7
a9:
	if gG == 0 {
		goto a8
	}
	gH = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[22])))
	gI = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= gI {
		R = c1
		goto U
	}
	gL = c1
	gM = gI
	gN = gH + 945184
	goto a7
dD:
	mN = m.G18
	if I == mN {
		goto ba
	}
	mO = m.G17
	if I == mO {
		goto ba
	}
	mP = m.G5
	if I != mP {
		goto dG
	}
ba:
	mQ = m.G18
	gz = base.B2i32(I == mQ)
dH:
	gA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gA {
		goto bb
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gB
	if gB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bb:
	if gz == 0 {
		goto a8
	}
	mR = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[22])))
	mS = m.G18
	if be == mS {
		goto bc
	}
	mT = m.G17
	if be == mT {
		goto bc
	}
	mU = m.G5
	if be != mU {
		goto dI
	}
bc:
	mV = m.G18
	gG = base.B2i32(be == mV)
	goto a9
dG:
	gx = 0
	gy = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if gx <= gy {
		gz = gy
		goto dH
	}
	dm = I
	dn = v
	do = w
	dp = 273
	dq = gx
	dr = j
	goto S
dI:
	gC = 0
	gD = m.Env.PyObject_IsTrue(m, be)
	a = m.M
	if gC <= gD {
		gG = gD
		goto a9
	}
	gE = gC
	goto dE
a5:
	if gP == 0 {
		goto dJ
	}
	mY = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	if mY != 0 {
		mZ = Fn374(m, i, R)
		a = m.M
		k = mZ
		goto a6
	}
dJ:
	m0 = Fn375(m, i, R)
	a = m.M
	k = m0
	goto a6
dF:
	gS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gS {
		goto bd
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gT
	if gT != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bd:
	m1 = m.G18
	if v == m1 {
		goto be
	}
	m2 = m.G17
	if v == m2 {
		goto be
	}
	m3 = m.G5
	if v != m3 {
		goto dK
	}
be:
	m4 = m.G18
	gW = base.B2i32(v == m4)
dL:
	if gW == 0 {
		goto dM
	}
	m5 = m.G18
	if k == m5 {
		goto bf
	}
	m6 = m.G17
	if k == m6 {
		goto bf
	}
	m7 = m.G5
	if k != m7 {
		goto dN
	}
bf:
	m8 = m.G18
	hH = base.B2i32(k == m8)
dO:
	if hH == 0 {
		goto bg
	}
	nF = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[23])))
	nG = m.G18
	if bi == nG {
		goto bh
	}
	nH = m.G17
	if bi == nH {
		goto bh
	}
	nI = m.G5
	if bi != nI {
		goto dP
	}
bh:
	nJ = m.G18
	hK = base.B2i32(bi == nJ)
dQ:
	if hK == 0 {
		goto bg
	}
	hL = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[23])))
	hM = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741824 <= hM {
		ad = c7
		goto bi
	}
	hP = hM
	hQ = c7
	hR = hL + 940348
dR:
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hP + 1
	nK = *(*int32)(unsafe.Add(a, uint32(hR)))
	ad = nK
bi:
	hS = 0
	az = Fn377(m, j, ad, hS)
	a = m.M
	if az != 0 {
		goto dS
	}
	aF = ad
	aG = hS
	aH = v
	aI = w
	aJ = 276
	aK = k
	aL = j
	goto i
dK:
	gU = 0
	gV = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gU <= gV {
		gW = gV
		goto dL
	}
	l = d
	n = 0
	o = v
	p = w
	q = gU
	r = 275
	s = k
	t = j
	goto a
bj:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = v
	c = h4
	g = k
	h = h5
	goto h
dT:
	h0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h0 {
		goto bk
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h1
	if h1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bk:
	h2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h2 {
		f = v
		c = bP
		g = k
		h = j
		goto h
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = h3
	if h3 != 0 {
		f = v
		c = bP
		g = k
		h = j
		goto h
	}
	h4 = bP
	h5 = j
	goto bj
bl:
	bQ = 0
	aW = hW
	b7 = hX
	b8 = bQ
	b9 = v
	ca = w
	cb = bQ
	cc = hY
	ai = bQ
	cd = bQ
	ce = k
	cf = hZ
	goto G
dM:
	if cC == 0 {
		goto dU
	}
	m9 = m.G18
	g1 = base.B2i32(B == m9)
dV:
	if g1 == 0 {
		S = j
		goto V
	}
	c3 = 0
	g2 = 1
	y = Fn376(m, j, -1, g2)
	a = m.M
	if y == c3 {
		g4 = c3
		goto bm
	}
	na = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[23])))
	if y == g3 {
		bN = g2
		goto W
	}
	nb = m.G5
	if y != nb {
		goto dW
	}
	bN = 0
W:
	hd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hd {
		goto bn
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = he
	if he != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bn:
	if bN == 0 {
		S = j
		goto V
	}
	hf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+56))
	if hg == 0 {
		goto dX
	}
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	if hh != 0 {
		goto dY
	}
dX:
	no = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = no
	np = m.G1
	nq = m.G15
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, np+65605, b+32)
	a = m.M
dZ:
	l = d
	n = 0
	o = v
	p = w
	q = c3
	r = 279
	s = k
	t = j
	goto a
dN:
	gX = 0
	gY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gX <= gY {
		hH = gY
		goto dO
	}
	jI = gX
	goto aP
V:
	nv = m.G18
	if k == nv {
		goto bo
	}
	nw = m.G17
	if k == nw {
		goto bo
	}
	nx = m.G5
	if k != nx {
		goto d0
	}
bo:
	ny = m.G18
	hn = base.B2i32(k == ny)
d1:
	if hn == 0 {
		goto bp
	}
	nz = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[23])))
	nA = m.G18
	if bh == nA {
		goto bq
	}
	nB = m.G17
	if bh == nB {
		goto bq
	}
	nC = m.G5
	if bh != nC {
		goto d2
	}
bq:
	nD = m.G18
	hq = base.B2i32(bh == nD)
d3:
	if hq == 0 {
		goto bp
	}
	hr = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[23])))
	hs = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741824 <= hs {
		ac = c5
		goto br
	}
	hv = hs
	hw = c5
	hx = hr + 940348
d4:
	*(*int32)(unsafe.Add(a, uint32(hw))) = hv + 1
	nE = *(*int32)(unsafe.Add(a, uint32(hx)))
	ac = nE
br:
	hy = 0
	ay = Fn377(m, w, ac, hy)
	a = m.M
	if ay != 0 {
		goto d5
	}
	aF = ac
	aG = hy
	aH = v
	aI = w
	aJ = 280
	aK = k
	aL = S
	goto i
dW:
	nc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	nd = m.G27
	if nc != nd {
		goto d6
	}
	ne = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ne != 1 {
		goto d7
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c4 = bf & 32
	g5 = int32(uint32(bf)>>2) & 7
	if g5 == 1 {
		goto d8
	}
	if g5 != 2 {
		goto d9
	}
	if c4 == 0 {
		goto ea
	}
	if bf&64 != 0 {
		goto eb
	}
	g6 = 28
ec:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(y+g6))))
	bg = nf
r:
	if bg == 32 {
		ha = 2
		goto ed
	}
d7:
	ha = 3
ed:
	bN = base.B2i32(2 == ha)
	goto W
bm:
	l = d
	n = 0
	o = v
	p = w
	q = g4
	r = 278
	s = k
	t = j
	goto a
dU:
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if g0 < gZ {
		g4 = gZ
		goto bm
	}
	g1 = g0
	goto dV
d6:
	hb = 0
	nn = m.Env.PyObject_RichCompare(m, y, g3, int32(2))
	a = m.M
	hc = Fn361(m, nn)
	a = m.M
	if hb <= hc {
		bN = hc
		goto W
	}
	aF = y
	aG = hb
	aH = v
	aI = w
	aJ = 278
	aK = k
	aL = j
	goto i
d9:
	if c4 == 0 {
		goto ee
	}
	if bf&64 != 0 {
		goto ef
	}
	g8 = 28
eg:
	g9 = y + g8
eh:
	nm = *(*int32)(unsafe.Add(a, uint32(g9)))
	bg = nm
	goto r
ea:
	nj = *(*int32)(unsafe.Add(a, uint32(y)+28))
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(nj))))
	bg = nk
	goto r
d8:
	if c4 == 0 {
		goto ei
	}
	if bf&64 != 0 {
		goto ej
	}
	g7 = 28
ek:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(y+g7))))
	bg = ng
	goto r
eb:
	g6 = 20
	goto ec
ei:
	nh = *(*int32)(unsafe.Add(a, uint32(y)+28))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh))))
	bg = ni
	goto r
ej:
	g7 = 20
	goto ek
ee:
	nl = *(*int32)(unsafe.Add(a, uint32(y)+28))
	g9 = nl
	goto eh
ef:
	g8 = 20
	goto eg
el:
	hj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hj {
		goto bs
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hk
	if hk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bs:
	S = hi
	goto V
dY:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[24])))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, j, nu)
	a = m.M
	if hi != 0 {
		goto el
	}
	goto dZ
bt:
	l = d
	n = 0
	o = v
	p = w
	q = hG
	r = 280
	s = k
	t = S
	goto a
d0:
	hl = 0
	hm = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if hm < hl {
		hG = hl
		goto bt
	}
	hn = hm
	goto d1
bp:
	ht = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[25])))
	hu = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hu {
		ac = c6
		goto br
	}
	hv = hu
	hw = c6
	hx = ht + 940344
	goto d4
d2:
	ho = 0
	hp = m.Env.PyObject_IsTrue(m, bh)
	a = m.M
	if hp < ho {
		hG = ho
		goto bt
	}
	hq = hp
	goto d3
d5:
	hz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hz {
		goto bu
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hA
	if hA != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bu:
	hB = 0
	bO = Fn377(m, ay, S, hB)
	a = m.M
	if bO == 0 {
		hW = ay
		hX = hB
		hY = 280
		hZ = S
		goto bl
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hC {
		goto bv
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hD
	if hD != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bv:
	hE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hE {
		f = v
		c = bO
		g = k
		h = S
		goto h
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hF
	if hF != 0 {
		f = v
		c = bO
		g = k
		h = S
		goto h
	}
	h4 = bO
	h5 = S
	goto bj
bg:
	hN = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[25])))
	hO = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hO {
		ad = c8
		goto bi
	}
	hP = hO
	hQ = c8
	hR = hN + 940344
	goto dR
dP:
	hI = 0
	hJ = m.Env.PyObject_IsTrue(m, bi)
	a = m.M
	if hJ < hI {
		jI = hI
		goto aP
	}
	hK = hJ
	goto dQ
dS:
	hT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hT {
		goto bw
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hU
	if hU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bw:
	hV = 0
	bP = Fn377(m, az, w, hV)
	a = m.M
	if bP != 0 {
		goto dT
	}
	hW = az
	hX = hV
	hY = 276
	hZ = j
	goto bl
X:
	in = *(*int32)(unsafe.Add(a, uint32(i)+4))
	io = *(*int32)(unsafe.Add(a, uint32(in)+52))
	ip = *(*int32)(unsafe.Add(a, uint32(in)+56))
	if ip == 0 {
		goto bx
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	if iq == 0 {
		goto bx
	}
	nX = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, i, T)
	a = m.M
	e = nX
by:
	if e != 0 {
		goto em
	}
	dm = T
	dn = f
	do = c
	dp = 282
	dq = g
	dr = h
	goto S
bz:
	*(*int32)(unsafe.Add(a, uint32(il))) = ik + 1
	nW = *(*int32)(unsafe.Add(a, uint32(im)))
	T = nW
	goto X
bA:
	ii = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[26])))
	ij = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ij {
		T = da
		goto X
	}
	ik = ij
	il = da
	im = ii + 945416
	goto bz
bB:
	if ie == 0 {
		goto bA
	}
	ig = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[27])))
	ih = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741824 <= ih {
		T = c9
		goto X
	}
	ik = ih
	il = c9
	im = ig + 945188
	goto bz
dn:
	nN = m.G18
	if J == nN {
		goto bC
	}
	nO = m.G17
	if J == nO {
		goto bC
	}
	nP = m.G5
	if J != nP {
		goto en
	}
bC:
	nQ = m.G18
	h8 = base.B2i32(J == nQ)
eo:
	h9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h9 {
		goto bD
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ia
	if ia != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bD:
	if h8 == 0 {
		goto bA
	}
	nR = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[27])))
	nS = m.G18
	if bj == nS {
		goto bE
	}
	nT = m.G17
	if bj == nT {
		goto bE
	}
	nU = m.G5
	if bj != nU {
		goto ep
	}
bE:
	nV = m.G18
	ie = base.B2i32(bj == nV)
	goto bB
en:
	h6 = 0
	h7 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if h6 <= h7 {
		h8 = h7
		goto eo
	}
	jL = J
	jM = h6
	jN = f
	jO = c
	jP = 282
	jQ = g
	jR = h
	goto aO
ep:
	ib = 0
	ic = m.Env.PyObject_IsTrue(m, bj)
	a = m.M
	if ib <= ic {
		ie = ic
		goto bB
	}
	id = ib
	goto do
bx:
	if io == 0 {
		goto eq
	}
	nY = *(*int32)(unsafe.Add(a, uint32(io)+12))
	if nY != 0 {
		nZ = Fn374(m, i, T)
		a = m.M
		e = nZ
		goto by
	}
eq:
	n0 = Fn375(m, i, T)
	a = m.M
	e = n0
	goto by
em:
	ir = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ir {
		goto bF
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = is
	if is != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bF:
	it = 283
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[16])))
	K = Fn390(m, C, n2)
	a = m.M
	if K == 0 {
		l = d
		n = e
		o = f
		p = c
		q = 0
		r = it
		s = g
		t = h
		goto a
	}
	n3 = m.G18
	if K == n3 {
		goto bG
	}
	n4 = m.G17
	if K == n4 {
		goto bG
	}
	n5 = m.G5
	if K != n5 {
		goto er
	}
bG:
	n6 = m.G18
	iv = base.B2i32(K == n6)
es:
	iw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iw {
		goto bH
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ix
	if ix != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bH:
	if iv == 0 {
		goto bI
	}
	n7 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[28])))
	n8 = m.G18
	if bk == n8 {
		goto bJ
	}
	n9 = m.G17
	if bk == n9 {
		goto bJ
	}
	oa = m.G5
	if bk != oa {
		goto et
	}
bJ:
	ob = m.G18
	iA = base.B2i32(bk == ob)
eu:
	if iA == 0 {
		goto bI
	}
	iB = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[28])))
	iC = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741824 <= iC {
		U = db
		goto bK
	}
	iF = db
	iG = iC
	iH = iB + 945236
ev:
	*(*int32)(unsafe.Add(a, uint32(iF))) = iG + 1
	oc = *(*int32)(unsafe.Add(a, uint32(iH)))
	U = oc
bK:
	iI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+52))
	iK = *(*int32)(unsafe.Add(a, uint32(iI)+56))
	if iK == 0 {
		goto bL
	}
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	if iL == 0 {
		goto bL
	}
	od = m.T0[iL].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	u = od
bM:
	if u != 0 {
		goto ew
	}
	bY = U
	bZ = 0
	b0 = e
	b1 = f
	b2 = c
	b3 = 283
	b4 = g
	b5 = h
	goto al
er:
	iu = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if 0 <= iu {
		iv = iu
		goto es
	}
	aF = K
	aG = e
	aH = f
	aI = c
	aJ = 283
	aK = g
	aL = h
	goto i
bI:
	iD = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[29])))
	iE = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iE {
		U = dc
		goto bK
	}
	iF = dc
	iG = iE
	iH = iD + 945520
	goto ev
et:
	iy = 0
	iz = m.Env.PyObject_IsTrue(m, bk)
	a = m.M
	if iz < iy {
		bl = e
		bm = f
		bn = c
		bo = iy
		bp = it
		bq = g
		br = h
		goto g
	}
	iA = iz
	goto eu
bL:
	if iJ == 0 {
		goto ex
	}
	oe = *(*int32)(unsafe.Add(a, uint32(iJ)+12))
	if oe != 0 {
		of = Fn374(m, i, U)
		a = m.M
		u = of
		goto bM
	}
ex:
	og = Fn375(m, i, U)
	a = m.M
	u = og
	goto bM
ew:
	iM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iM {
		goto bN
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iN
	if iN != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bN:
	oh = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[16])))
	if e == iO {
		goto ey
	}
	iP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oi = m.G26
	if iP != oi {
		goto ez
	}
	oj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dd = oj & 1
bO:
	if dd == 0 {
		goto eA
	}
ey:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[30])))
	aA = m.Env.PyNumber_Add(m, on, c)
	a = m.M
	if aA != 0 {
		goto eB
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 286
	s = g
	t = h
	goto a
b:
	oK = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[31])))
	oL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(oL)+72))
	if jm == 0 {
		goto eC
	}
	oM = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, x, jl)
	a = m.M
	E = oM
eD:
	if E != 0 {
		goto eE
	}
	l = d
	n = e
	o = f
	p = x
	q = u
	r = 300
	s = g
	t = h
	goto a
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = aB
	goto b
eA:
	oq = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[32])))
	if e == iV {
		goto eF
	}
	iW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	or = m.G26
	if iW != or {
		goto eG
	}
	os = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if os&-6 != 8 {
		goto bP
	}
	ot = *(*int32)(unsafe.Add(a, uint32(e)+12))
	de = base.B2i32(ot == 1)
bQ:
	if de == 0 {
		goto bP
	}
eF:
	bS = Fn377(m, u, c, 0)
	a = m.M
	if bS != 0 {
		goto eH
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 288
	s = g
	t = h
	goto a
ez:
	ok = m.G10
	if iP == ok {
		pb = *(*float64)(unsafe.Add(a, uint32(e)+8))
		dd = base.F64_eq(pb, float64(0))
		goto bO
	}
	ol = m.Env.PyObject_RichCompare(m, e, iO, int32(2))
	a = m.M
	iQ = Fn361(m, ol)
	a = m.M
	if 0 <= iQ {
		dd = iQ
		goto bO
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 285
	s = g
	t = h
	goto a
eB:
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[33])))
	bR = m.Env.PyNumber_Add(m, aA, op)
	a = m.M
	if bR == 0 {
		aN = aA
		aO = e
		aP = f
		aQ = c
		aR = u
		aS = 286
		aT = g
		aU = h
		goto o
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iR {
		goto bR
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iS
	if iS != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bR:
	iT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iT {
		x = bR
		goto b
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iU
	if iU == 0 {
		aB = bR
		goto e
	}
	x = bR
	goto b
bP:
	ow = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[34])))
	if e == i0 {
		goto eI
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ox = m.G26
	if i1 != ox {
		goto eJ
	}
	oy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if oy&-6 != 8 {
		goto bS
	}
	oz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	df = base.B2i32(oz == 2)
bT:
	if df == 0 {
		goto bS
	}
eI:
	bT = Fn377(m, c, u, 0)
	a = m.M
	if bT != 0 {
		goto eK
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 290
	s = g
	t = h
	goto a
eG:
	ou = m.G10
	if iW == ou {
		pc = *(*float64)(unsafe.Add(a, uint32(e)+8))
		de = base.F64_eq(pc, float64(1))
		goto bQ
	}
	ov = m.Env.PyObject_RichCompare(m, e, iV, int32(2))
	a = m.M
	iX = Fn361(m, ov)
	a = m.M
	if 0 <= iX {
		de = iX
		goto bQ
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 287
	s = g
	t = h
	goto a
eH:
	iY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iY {
		x = bS
		goto b
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iZ
	if iZ == 0 {
		aB = bS
		goto e
	}
	x = bS
	goto b
bS:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[35])))
	i5 = Fn372(m, e, oD, 3)
	a = m.M
	if 0 <= i5 {
		goto eL
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 291
	s = g
	t = h
	goto a
eJ:
	oA = m.G10
	if i1 == oA {
		pd = *(*float64)(unsafe.Add(a, uint32(e)+8))
		df = base.F64_eq(pd, float64(2))
		goto bT
	}
	oB = m.Env.PyObject_RichCompare(m, e, i0, int32(2))
	a = m.M
	i2 = Fn361(m, oB)
	a = m.M
	if 0 <= i2 {
		df = i2
		goto bT
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 289
	s = g
	t = h
	goto a
eK:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i3 {
		x = bT
		goto b
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i4
	if i4 == 0 {
		aB = bT
		goto e
	}
	x = bT
	goto b
eL:
	if i5 == 0 {
		goto eM
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i6 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i6 + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	i7 = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bU = m.Env.PyObject_VectorcallMethod(m, oF, b+80, int32(-2147483645), int32(0))
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i8 {
		goto bU
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i9
	if i9 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bU:
	if bU != 0 {
		goto eO
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 292
	s = g
	t = h
	goto a
eM:
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[36])))
	jc = Fn372(m, e, oH, 4)
	a = m.M
	if 0 <= jc {
		goto eP
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 293
	s = g
	t = h
	goto a
eO:
	ja = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ja {
		x = bU
		goto b
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jb
	if jb == 0 {
		aB = bU
		goto e
	}
	x = bU
	goto b
eP:
	if jc == 0 {
		goto eQ
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jd {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jd + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	je = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bV = m.Env.PyObject_VectorcallMethod(m, oJ, b+80, int32(-2147483645), int32(0))
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jf {
		goto bV
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jg
	if jg != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bV:
	if bV != 0 {
		goto eS
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 294
	s = g
	t = h
	goto a
eQ:
	bW = Fn377(m, u, c, 0)
	a = m.M
	if bW != 0 {
		goto eT
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 298
	s = g
	t = h
	goto a
eS:
	jh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jh {
		x = bV
		goto b
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ji
	if ji == 0 {
		aB = bV
		goto e
	}
	x = bV
	goto b
eT:
	jj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jj {
		x = bW
		goto b
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jk
	if jk != 0 {
		x = bW
		goto b
	}
	aB = bW
	goto e
eC:
	oN = m.Env.PyObject_GetAttr(m, x, jl)
	a = m.M
	E = oN
	goto eD
eE:
	oO = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[37])))
	oP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(oP)+64))
	if jo == 0 {
		goto eU
	}
	dg = 300
	oQ = m.G1
	oR = m.Env.Py_EnterRecursiveCall(m, oQ+12755)
	a = m.M
	if oR != 0 {
		jF = E
		jG = dg
		goto bW
	}
	dh = 0
	jp = m.T0[jo].(func(*base.Module, int32, int32, int32) int32)(m, E, jn, dh)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jp != 0 {
		W = jp
		goto bX
	}
	oS = m.Env.PyErr_Occurred(m)
	a = m.M
	if oS != 0 {
		aC = E
		aD = dh
		aE = dg
		goto j
	}
	oT = m.G1
	oU = m.G20
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	m.Env.PyErr_SetString(m, oV, oT+51292)
	a = m.M
	aC = E
	aD = dh
	aE = dg
j:
	jH = 0
	aW = aC
	b7 = aD
	b8 = e
	b9 = f
	ca = x
	cb = u
	cc = aE
	ai = jH
	cd = jH
	ce = g
	cf = h
	goto G
bW:
	aC = jF
	aD = 0
	aE = jG
	goto j
bY:
	aC = jD
	aD = jE
	aE = 300
	goto j
bX:
	jr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jr {
		goto bZ
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = js
	if js != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bZ:
	oW = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[31])))
	oX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if ju == 0 {
		goto eV
	}
	oY = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, W, jt)
	a = m.M
	F = oY
eW:
	if F != 0 {
		goto eX
	}
	aN = W
	aO = e
	aP = f
	aQ = x
	aR = u
	aS = 300
	aT = g
	aU = h
	goto o
eU:
	di = 0
	jq = m.Env.PyObject_Call(m, E, jn, di)
	a = m.M
	if jq == di {
		jD = E
		jE = di
		goto bY
	}
	W = jq
	goto bX
eV:
	oZ = m.Env.PyObject_GetAttr(m, W, jt)
	a = m.M
	F = oZ
	goto eW
eX:
	jv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jv {
		goto b0
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jw
	if jw != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b0:
	o0 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[38])))
	o1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(o1)+64))
	if jy == 0 {
		goto eY
	}
	dj = 300
	o2 = m.G1
	o3 = m.Env.Py_EnterRecursiveCall(m, o2+12755)
	a = m.M
	if o3 != 0 {
		jF = F
		jG = dj
		goto bW
	}
	dk = 0
	jz = m.T0[jy].(func(*base.Module, int32, int32, int32) int32)(m, F, jx, dk)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jz != 0 {
		bX = jz
		goto b1
	}
	o4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o4 != 0 {
		aC = F
		aD = dk
		aE = dj
		goto j
	}
	o5 = m.G1
	o6 = m.G20
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	m.Env.PyErr_SetString(m, o7, o5+51292)
	a = m.M
	aC = F
	aD = dk
	aE = dj
	goto j
b1:
	jB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jB {
		aj = bX
		ak = d
		al = e
		am = f
		an = x
		ao = u
		ap = g
		aq = h
		goto m
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jC
	if jC != 0 {
		aj = bX
		ak = d
		al = e
		am = f
		an = x
		ao = u
		ap = g
		aq = h
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aj = bX
	ak = d
	al = e
	am = f
	an = x
	ao = u
	ap = g
	aq = h
	goto m
eY:
	dl = 0
	jA = m.Env.PyObject_Call(m, F, jx, dl)
	a = m.M
	if jA == dl {
		jD = F
		jE = dl
		goto bY
	}
	bX = jA
	goto b1
}
func Fn3857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, dF, b, dG, aA, aB, bm, dH, dI, C, ai, dJ, dK, dL, aj, bn int32
	var aC, D, dM, aD, E, dN, bo, aE, ak, dO, dP, dQ, bp, bq, br, aF int32
	var bs, dR, F, i, j, bt, dS, aG, dT, N, bu, bv, dU, dV, dW, bw int32
	var o, dX, bx, dY, by, dZ, d0, r, al, bz, d1, d2, aH, aI, bA, bB int32
	var bC, bD, O, bE, J, bF, s, bG, bH, bI, bJ, d3, bK, d4, bL, d5 int32
	var d6, f, am, bM, h, d7, aJ, bN, d8, P, aK, bO, aL, bP, bQ, bR int32
	var bS, Q, bT, aM, aN, aO, d9, ea, aP, bU, eb, ec, ed, ee, aQ, bV int32
	var bW, bX, bY, ef, eg, R, bZ, an, S, b0, b1, b2, eh, b3, b4, aR int32
	var t, b5, T, w, b6, b7, b8, b9, ca, cb, cc, cd, aS, U, ei, G int32
	var x, ej, ce, ek, el, em, en, eo, aT, cf, cg, aU, ep, ch, aV, ci int32
	var eq, er, aW, es, ao, cj, ap, ck, cl, et, aX, cm, eu, ev, V, cn int32
	var aq, co, cp, cq, cr, cs, ct, cu, ar, cv, cw, cx, cy, cz, cA, cB int32
	var cC, c, k, cD, ew, aY, ex, W, cE, cF, ey, ez, eA, cG, p, eB int32
	var cH, eC, cI, eD, eE, d, as, cJ, X, eF, eG, e, cK, eH, eI, aZ int32
	var cL, eJ, cM, cN, a0, u, eK, eL, eM, eN, eO, at, cO, cP, eP, cQ int32
	var eQ, Y, a1, cR, a2, cS, cT, cU, cV, Z, a3, cW, a4, a5, a6, eR int32
	var eS, a7, cX, eT, eU, eV, eW, eX, cY, eY, eZ, cZ, e0, e1, e2, e3 int32
	var e4, c0, e5, e6, e7, e8, a8, v, e9, fa, fb, fc, fd, au, c1, c2 int32
	var y, c3, c4, c5, fe, ff, aa, c6, av, aw, g, c7, c8, c9, da, a9 int32
	var l, fg, ba, db, fh, ab, bb, dc, bc, dd, de, df, dg, ac, dh, bd int32
	var be, bf, fi, fj, bg, di, fk, fl, fm, fn, bh, fo, fp, ad, dj, ax int32
	var ae, dk, dl, dm, fq, dn, do, bi, z, dp, af, dq, dr, A, ds, dt int32
	var K, H, I, du, dv, dw, dx, dy, dz, B, dA, fr, bj, ay, bk, dB int32
	var q, n, az, dC, dD, dE, ag, ah int32
	var fs int64
	var ft, fu, L float64
	_, _ = dL, dQ
	bl = 0
	dF = m.G0
	b = dF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	dG = m.G1
	fs = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fs
	if l3 == bl {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto f
	}
	if aA == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 57919
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 124857
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, ak+124398, b)
	a = m.M
f:
	dE = m.G1
	Fn3777(m, dE+57907, 23, dE+1905)
	a = m.M
	ag = 0
	ah = b
k:
	m.G0 = ah + 64
	return ag
L:
	bt = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[40])))
	aG = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[41])))
	dT = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aG, dT)
	a = m.M
	if N == 0 {
		goto ap
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		o = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bu + 1
	o = N
M:
	dX = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[42])))
	dY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if by == 0 {
		goto aq
	}
	dZ = m.T0[by].(func(*base.Module, int32, int32) int32)(m, o, bx)
	a = m.M
	r = dZ
ar:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if r == 0 {
		goto as
	}
	if 1073741823 < al {
		goto N
	}
	bz = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = m.G12
	if d1 == d2 {
		goto at
	}
	O = r
	bE = -2147483647
	J = 0
	bF = b + 60
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	s = Fn3807(m, O, bF, bE)
	a = m.M
	if J == 0 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	if s == 0 {
		goto b
	}
	d3 = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[43])))
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bL == 0 {
		goto av
	}
	d5 = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, s, bK)
	a = m.M
	f = d5
aw:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if f == 0 {
		goto ax
	}
	if 1073741823 < am {
		goto P
	}
	bM = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	h = m.Env.PyLong_FromLong(m, int32(8388608))
	a = m.M
	if h == 0 {
		goto j
	}
	d7 = m.G5
	if h == d7 {
		goto Q
	}
	aJ = 0
	if h == f {
		S = aJ
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d8 = m.G26
	if bN != d8 {
		goto ay
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if P != aK {
		goto az
	}
	Q = int32(uint32(P) >> 3)
aA:
	if Q == 0 {
		S = aJ
		goto l
	}
	if Q == 1 {
		goto aB
	}
	bT = Q<<2 + 8
	aM = h + bT
	aN = Q
	aO = f + bT
aC:
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	ea = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = d9 - ea
	if uint32(aN) < 2 {
		R = aP
		goto R
	}
	bU = -4
	if aP == 0 {
		aM = aM + bU
		aN = aN + -1
		aO = aO + bU
		goto aC
	}
	R = aP
R:
	if R == 0 {
		S = aJ
		goto l
	}
	if P&2 != 0 {
		goto aD
	}
	bZ = R
aE:
	an = bZ
u:
	S = base.B2i32(0 < an)
l:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if S == 0 {
		goto aF
	}
	b2 = m.Env.PyLong_FromLong(m, int32(8388608))
	a = m.M
	if b2 == 0 {
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = eh
	t = b2
aG:
	if 1073741823 < aR {
		goto T
	}
	b5 = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		w = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
	if T == 1073741823 {
		w = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T != 0 {
		w = t
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	w = t
m:
	if i == 0 {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if F == 0 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	if j == 0 {
		c = w
		k = b
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		c = w
		k = b
		goto g
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		c = w
		k = b
		goto g
	}
	cC = w
aH:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = cC
	k = b
g:
	cD = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[40])))
	aY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[44])))
	ex = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aY, ex)
	a = m.M
	if W == 0 {
		goto aI
	}
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		p = W
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cE + 1
	p = W
U:
	eB = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[45])))
	eC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cI == 0 {
		goto aJ
	}
	eD = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, p, cH)
	a = m.M
	d = eD
aK:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
		goto aL
	}
	if 1073741823 < as {
		goto V
	}
	cJ = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eF = m.G10
	eG = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[46])))
	if X != eF {
		goto aM
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = m.G10
	if cK != eH {
		goto aN
	}
	ft = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fu = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_lt(ft, fu) == 0 {
		goto c
	}
	g = 1
a:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto W
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if g != 0 {
		goto aO
	}
	A = c
x:
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if ds <= 1073741823 {
		goto aP
	}
	q = A
	n = k
h:
	az = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if az == 0 {
		ag = q
		ah = n
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dC {
		ag = q
		ah = n
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dD
	if dD != 0 {
		ag = q
		ah = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ag = q
	ah = n
	goto k
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = br + 1
aR:
	aF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bs {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs + 1
aS:
	dR = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	F = E
	i = aF
	j = dR
	goto L
aT:
	if C == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto f
y:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aD = dM
aU:
	E = *(*int32)(unsafe.Add(a, uint32(aD)))
	if E == 0 {
		goto aV
	}
	dN = m.G5
	if E != dN {
		goto aQ
	}
aV:
	bo = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bo != 0 {
		aD = bo
		goto aU
	}
	aE = 0
	F = aE
	i = aE
	j = aE
	goto L
J:
	if l2 != 1 {
		goto ao
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bn {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	aC = aj
	goto y
K:
	dH = m.G1
	dI = Fn3858(m, l3, l1+l2<<2, b+56, b+52, l2, aA, dH+57919)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dI < 0 {
		goto aT
	}
	if l2 != 0 {
		aC = C
		goto y
	}
	if C != 0 {
		aC = C
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 57919
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 124857
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ai+124398, b+32)
	a = m.M
	goto f
an:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bm {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bm + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	goto K
b:
	U = *(*int32)(unsafe.Add(a, uint32(D)+88))
	ei = m.G42
	if U == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(U)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ei)))
	if G != x {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = 0
	ap = U
aZ:
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	et = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[47])))
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cm {
		V = aX
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cm + 1
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[47])))
	V = ev
a0:
	cn = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = F
	if aq == 0 {
		goto A
	}
	co = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < co {
		goto A
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cp
	if cp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	if i == 0 {
		goto B
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto B
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if j == 0 {
		c = V
		k = b
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		c = V
		k = b
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct == 0 {
		cC = V
		goto aH
	}
	c = V
	k = b
	goto g
ap:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto a1
	}
	dU = m.G22
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bv, dV)
	a = m.M
	if dW == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bw = Fn3789(m, aG)
	a = m.M
	if bw == 0 {
		goto b
	}
	o = bw
	goto M
aq:
	d0 = m.Env.PyObject_GetAttr(m, o, bx)
	a = m.M
	r = d0
	goto ar
C:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto b
j:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto b
	}
	aS = f
	goto C
aB:
	ef = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = ef - eg
	goto R
as:
	if 1073741823 < al {
		goto b
	}
	bY = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto b
	}
	aS = o
	goto C
at:
	aH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bA + 1
a2:
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bB {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bB + 1
a3:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto X
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	O = aH
	bE = 2
	J = aI
	bF = b + 56
	goto au
av:
	d6 = m.Env.PyObject_GetAttr(m, s, bK)
	a = m.M
	f = d6
	goto aw
a4:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto j
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
ax:
	if 1073741823 < am {
		goto b
	}
	bV = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV == 0 {
		aS = s
		goto C
	}
	goto b
Y:
	if aQ < 0 {
		goto a4
	}
	S = aQ
	goto l
Q:
	ed = m.Env.PyObject_RichCompare(m, h, f, int32(4))
	a = m.M
	ee = Fn3860(m, ed)
	a = m.M
	aQ = ee
	goto Y
ay:
	eb = m.G10
	if bN != eb {
		goto Q
	}
	ec = Fn3859(m, h, f)
	a = m.M
	aQ = ec
	goto Y
az:
	bO = 3
	aL = P & bO
	bP = aK & bO
	if !(uint32(aL) <= uint32(bP)) {
		an = -1
		goto u
	}
	if !(uint32(bP) <= uint32(aL)) {
		an = 1
		goto u
	}
	bQ = 3
	bR = int32(uint32(P) >> (uint(bQ) % 32))
	bS = (bR - int32(uint32(aK)>>(uint(bQ)%32))) * (1 - aL)
	if bS != 0 {
		an = bS
		goto u
	}
	Q = bR
	goto aA
aD:
	bZ = 0 - R
	goto aE
aF:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(b3 <= 1073741823) {
		w = f
		goto m
	}
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	aR = b4
	t = f
	goto aG
n:
	cu = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = F
	if ar == 0 {
		goto D
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cB = m.G1
	Fn3777(m, cB+57907, 32, cB+1905)
	a = m.M
	q = 0
	n = b
	goto h
aY:
	ej = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ej)+84))
	if ce&67108864 == 0 {
		goto a5
	}
	ek = Fn3783(m, G, x)
	a = m.M
	aW = ek
Z:
	if aW == 0 {
		goto n
	}
	es = *(*int32)(unsafe.Add(a, uint32(D)+88))
	ao = es
aa:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = cj
	if ao == cj {
		goto z
	}
	ap = ao
	goto aZ
a5:
	el = *(*int32)(unsafe.Add(a, uint32(G)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if -1 < em {
		goto o
	}
	if -1 < ce {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if en&1073741824 == 0 {
		goto o
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if eo&64 == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if aT == 0 {
		goto a6
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if cf < 1 {
		goto n
	}
	cg = cf
	aU = aT + 16
a7:
	ep = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ep == x {
		ao = U
		goto aa
	}
	ch = cg + -1
	if ch == 0 {
		goto n
	}
	cg = ch
	aU = aU + 4
	goto a7
o:
	er = m.Env.PyErr_GivenExceptionMatches(m, G, x)
	a = m.M
	aW = er
	goto Z
a6:
	aV = G
a8:
	if aV == 0 {
		goto a9
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aV)+128))
	if ci != x {
		aV = ci
		goto a8
	}
	ao = U
	goto aa
a9:
	eq = m.G24
	aW = base.B2i32(x == eq)
	goto Z
ab:
	if 1073741823 < bj {
		q = ay
		n = k
		goto h
	}
	dB = bj + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dB
	if dB != 0 {
		q = ay
		n = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	q = ay
	n = k
	goto h
d:
	dA = m.G1
	Fn3777(m, dA+57907, B, dA+1905)
	a = m.M
	if c != 0 {
		goto ba
	}
	q = 0
	n = k
	goto h
aI:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto ac
	}
	ey = m.G22
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cF, ez)
	a = m.M
	if eA != 0 {
		goto bb
	}
	B = 37
	goto d
ac:
	cG = Fn3789(m, aY)
	a = m.M
	if cG != 0 {
		p = cG
		goto U
	}
	B = 37
	goto d
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aJ:
	eE = m.Env.PyObject_GetAttr(m, p, cH)
	a = m.M
	d = eE
	goto aK
ad:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	B = dz
	goto d
p:
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		goto ae
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	if H == 0 {
		B = I
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dw {
		B = I
		goto d
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dx
	if dx != 0 {
		B = I
		goto d
	}
	dy = H
	dz = I
	goto ad
c:
	g = 0
	goto a
q:
	K = d
	H = aw
	I = 37
	goto p
r:
	g = int32(uint32(av) >> 31)
	goto a
G:
	if aa == 0 {
		g = a3
		goto a
	}
	if Y&2 != 0 {
		goto bc
	}
	c6 = aa
bd:
	av = c6
	goto r
be:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = fe - ff
	goto G
aL:
	if as <= 1073741823 {
		goto bf
	}
	B = 37
	goto d
af:
	g = int32(uint32(cY) >> 31)
	goto a
e:
	c3 = 0
	if y < c3 {
		aw = c3
		goto q
	}
	g = y
	goto a
i:
	a8 = 0
	v = m.Env.PyObject_RichCompare(m, d, e, a8)
	a = m.M
	if v == a8 {
		aw = a8
		goto q
	}
	e9 = m.G18
	if v == e9 {
		goto ag
	}
	fa = m.G17
	if v == fa {
		goto ag
	}
	fb = m.G5
	if v != fb {
		goto bg
	}
ag:
	fc = m.G18
	au = base.B2i32(v == fc)
bh:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c1 {
		y = au
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c2
	if c2 != 0 {
		y = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	y = au
	goto e
aM:
	eP = m.G26
	if X != eP {
		goto bi
	}
	if d == e {
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = m.G26
	if cQ != eQ {
		goto bj
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y != a1 {
		goto bk
	}
	Z = int32(uint32(Y) >> 3)
bl:
	a3 = 0
	if Z == a3 {
		g = a3
		goto a
	}
	if Z == 1 {
		goto be
	}
	cW = Z<<2 + 8
	a4 = Z
	a5 = e + cW
	a6 = d + cW
bm:
	eR = *(*int32)(unsafe.Add(a, uint32(a6)))
	eS = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = eR - eS
	if uint32(a4) < 2 {
		aa = a7
		goto G
	}
	cX = -4
	if a7 == 0 {
		a4 = a4 + -1
		a5 = a5 + cX
		a6 = a6 + cX
		goto bm
	}
	aa = a7
	goto G
aN:
	eI = m.G26
	if cK != eI {
		goto i
	}
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aZ) {
		goto bn
	}
	cL = 1
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_lt(L, base.F64_convert_i32_s(eJ*(cL-aZ&3))) != 0 {
		g = cL
		goto a
	}
	goto c
bn:
	if uint64(base.I64_reinterpret_f64(L)<<1) < 18437736874454810624 {
		goto bo
	}
	if base.F64_lt(L, float64(0)) == 0 {
		goto c
	}
	g = 1
	goto a
bo:
	cM = aZ & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto bp
	}
	cN = 1
	if uint32(cN) < uint32(cM) {
		goto c
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		g = cN
		goto a
	}
bq:
	a0 = 0
	u = m.Env.PyObject_RichCompare(m, d, e, a0)
	a = m.M
	if u == a0 {
		aw = a0
		goto q
	}
	eK = m.G18
	if u == eK {
		goto ah
	}
	eL = m.G17
	if u == eL {
		goto ah
	}
	eM = m.G5
	if u != eM {
		goto br
	}
ah:
	eN = m.G18
	at = base.B2i32(u == eN)
bs:
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		y = at
		goto e
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		y = at
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = at
	goto e
bp:
	if cM == 0 {
		g = 1
		goto a
	}
	if base.F64_gt(L, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto bq
br:
	eO = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	at = eO
	goto bs
bi:
	eV = m.G27
	if X != eV {
		goto bt
	}
	if d == e {
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eX = m.G27
	if eW != eX {
		goto i
	}
	cY = m.Env.PyUnicode_Compare(m, d, e)
	a = m.M
	if cY != -1 {
		goto af
	}
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto af
	}
	aw = 0
	goto q
bj:
	eT = m.G10
	if cQ != eT {
		goto i
	}
	eU = Fn3861(m, d, e)
	a = m.M
	y = eU
	goto e
bk:
	cR = 3
	a2 = Y & cR
	cS = a1 & cR
	if !(uint32(a2) <= uint32(cS)) {
		av = -1
		goto r
	}
	if !(uint32(cS) <= uint32(a2)) {
		av = 1
		goto r
	}
	cT = 3
	cU = int32(uint32(Y) >> (uint(cT) % 32))
	cV = (cU - int32(uint32(a1)>>(uint(cT)%32))) * (1 - a2)
	if cV != 0 {
		av = cV
		goto r
	}
	Z = cU
	goto bl
bt:
	eZ = m.G31
	if X != eZ {
		goto bu
	}
	if d == e {
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e0 = m.G31
	if cZ != e0 {
		goto bv
	}
	e1 = Fn3862(m, d, e)
	a = m.M
	g = e1
	goto a
bu:
	e4 = m.G32
	if X != e4 {
		goto i
	}
	if d == e {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e5 = m.G32
	if c0 != e5 {
		goto bw
	}
	e6 = Fn3864(m, d, e)
	a = m.M
	g = e6
	goto a
bv:
	e2 = m.G32
	if cZ != e2 {
		goto i
	}
	e3 = Fn3863(m, d, e)
	a = m.M
	g = e3
	goto a
bw:
	e7 = m.G31
	if c0 != e7 {
		goto i
	}
	e8 = Fn3865(m, d, e)
	a = m.M
	g = e8
	goto a
bg:
	fd = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	au = fd
	goto bh
bf:
	c4 = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	c5 = 37
	if c4 != 0 {
		B = c5
		goto d
	}
	dy = p
	dz = c5
	goto ad
bc:
	c6 = 0 - aa
	goto bd
aO:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
bx:
	da = 0
	a9 = 38
	l = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	if l == 0 {
		K = c
		H = da
		I = a9
		goto p
	}
	fg = m.G5
	if l == fg {
		goto ai
	}
	ba = 0
	if l == c {
		ae = ba
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G26
	if db != fh {
		goto by
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab != bb {
		goto bz
	}
	ac = int32(uint32(ab) >> 3)
bA:
	if ac == 0 {
		ae = ba
		goto s
	}
	if ac == 1 {
		goto bB
	}
	dh = ac<<2 + 8
	bd = ac
	be = l + dh
	bf = c + dh
bC:
	fi = *(*int32)(unsafe.Add(a, uint32(be)))
	fj = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = fi - fj
	if uint32(bd) < 2 {
		ad = bg
		goto aj
	}
	di = -4
	if bg == 0 {
		bd = bd + -1
		be = be + di
		bf = bf + di
		goto bC
	}
	ad = bg
aj:
	if ad == 0 {
		ae = ba
		goto s
	}
	if ab&2 != 0 {
		goto bD
	}
	dj = ad
bE:
	ax = dj
H:
	ae = int32(uint32(ax) >> 31)
s:
	dk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dk {
		goto ak
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dl
	if dl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	if ae == 0 {
		goto bF
	}
	dm = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	if dm == 0 {
		K = c
		H = da
		I = a9
		goto p
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = fq
	z = dm
bG:
	if 1073741823 < bi {
		goto al
	}
	dp = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	if dp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
	if af == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	if af != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		A = z
		goto x
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		A = z
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = z
	goto x
bB:
	fo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = fo - fp
	goto aj
am:
	if 0 <= bh {
		ae = bh
		goto s
	}
	K = c
	H = l
	I = a9
	goto p
ai:
	fm = m.Env.PyObject_RichCompare(m, l, c, int32(0))
	a = m.M
	fn = Fn3860(m, fm)
	a = m.M
	bh = fn
	goto am
by:
	fk = m.G10
	if db != fk {
		goto ai
	}
	fl = Fn3861(m, l, c)
	a = m.M
	bh = fl
	goto am
bz:
	dc = 3
	bc = ab & dc
	dd = bb & dc
	if !(uint32(bc) <= uint32(dd)) {
		ax = -1
		goto H
	}
	if !(uint32(dd) <= uint32(bc)) {
		ax = 1
		goto H
	}
	de = 3
	df = int32(uint32(ab) >> (uint(de) % 32))
	dg = (df - int32(uint32(bb)>>(uint(de)%32))) * (1 - bc)
	if dg != 0 {
		ax = dg
		goto H
	}
	ac = df
	goto bA
bD:
	dj = 0 - ad
	goto bE
bF:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(dn <= 1073741823) {
		q = c
		n = k
		goto h
	}
	do = dn + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	bi = do
	z = c
	goto bG
aP:
	dt = ds + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	bj = dt
	ay = A
	bk = A
	goto ab
ba:
	fr = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = fr
	ay = 0
	bk = c
	goto ab
}
func Fn4971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, iP, b, c, iQ, iR, bH, cQ, iS, iT, iU, bI, cR, iV, cS, bJ int32
	var iW, cT, iX, iY, F, cU, cV, cW, iZ, i0, i1, i2, i3, cX, i4, i5 int32
	var r, cY, cZ, c0, i6, i7, c1, c2, c3, a2, i8, c4, i9, a3, bK, a4 int32
	var a5, c5, d, a6, aA, c6, D, ja, jb, c7, jc, bL, c8, bM, c9, da int32
	var bN, bO, db, dc, jd, je, jf, dd, de, jg, df, jh, ji, dg, aB, a7 int32
	var dh, di, jj, dj, bP, jk, dk, jl, jm, q, bQ, bR, dl, an, dm, jn int32
	var jo, dn, do, dp, dq, dr, ds, dt, k, a8, du, dv, n, G, jp, dw int32
	var jq, jr, js, dx, jt, ju, dy, jv, jw, dz, dA, dB, Y, dC, dD, jx int32
	var jy, bS, bT, dE, dF, jz, S, ao, ap, dG, jA, jB, a9, jC, dH, dI int32
	var ba, jD, dJ, dK, dL, jE, dM, bU, jF, dN, jG, jH, Z, bV, dO, jI int32
	var bb, jJ, aC, dP, dQ, jK, jL, jM, jN, jO, jP, dR, jQ, jR, jS, jT int32
	var jU, dS, dT, dU, bc, dV, dW, dX, jV, jW, dY, y, bW, dZ, jX, d0 int32
	var bX, d1, jY, d2, aD, d3, bd, d4, jZ, j0, d5, d6, j, j1, d7, j2 int32
	var d8, j3, be, j4, d9, ea, bf, j5, eb, ec, bY, ed, j6, bZ, j7, aE int32
	var ee, ef, j8, j9, ka, eg, b0, eh, ei, T, ej, kb, b1, kc, aF, ek int32
	var el, kd, ke, kf, em, b2, aG, kg, en, b3, kh, eo, ki, kj, aq, ep int32
	var kk, kl, bg, bh, eq, er, es, et, aH, ar, eu, ev, b4, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, bi, eF, eG, b5, eH, km, b6, kn, aI, eI int32
	var eJ, ko, kp, kq, eK, H, kr, eL, ks, eM, kt, ku, E, eN, eO, eP int32
	var kv, kw, bj, bk, eQ, eR, eS, eT, aJ, as, eU, eV, kx, b7, eW, eX int32
	var eY, eZ, e0, bl, e1, e2, ky, e3, b8, kz, e4, kA, kB, aa, e5, e6 int32
	var kC, kD, e7, b9, kE, e8, kF, kG, U, e9, kH, fa, ca, kI, fb, kJ int32
	var kK, fc, fd, fe, kL, ff, cb, kM, fg, kN, kO, ab, fh, fi, kP, kQ int32
	var fj, cc, kR, fk, kS, kT, V, fl, kU, fm, cd, kV, fn, kW, kX, fo int32
	var fp, fq, kY, fr, ce, kZ, fs, k0, k1, ac, ft, fu, k2, k3, fv, cf int32
	var k4, fw, k5, k6, k7, k8, fx, k9, la, lb, lc, ad, fy, fz, fA, fB int32
	var fC, fD, ld, fE, cg, le, fF, lf, lg, I, fG, lh, fH, li, fI, lj int32
	var lk, ae, fJ, fK, fL, fM, ll, lm, fN, ch, ln, fO, lo, lp, J, fP int32
	var lq, fQ, lr, fR, ls, lt, af, fS, fT, fU, fV, lu, lv, fW, ci, lw int32
	var fX, lx, ly, K, fY, lz, fZ, lA, f0, lB, lC, ag, f1, f2, f3, f4 int32
	var lD, lE, f5, cj, lF, f6, lG, lH, L, f7, lI, f8, lJ, f9, lK, lL int32
	var ah, ga, gb, gc, gd, lM, lN, lO, lP, ai, W, N, ck, ge, gf, lQ int32
	var cl, lR, l, gg, gh, lS, lT, gi, gj, bm, gk, lU, gl, bn, gm, gn int32
	var aK, lV, lW, lX, lY, gp, gq, gr, lZ, l3, l4, aL, gs, aM, gt, aN int32
	var aO, gu, gv, s, gw, gx, l5, cm, at, aP, gy, l6, l7, gz, gA, gB int32
	var gC, gD, aQ, aR, l8, l9, cn, gE, ma, gF, gG, mb, mc, md, me, mf int32
	var aj, gH, gI, gJ, mg, mh, mi, bo, mj, gK, gL, bp, mk, gM, gN, gO int32
	var gP, ml, mm, mn, mo, gQ, gR, gS, mp, mq, co, gT, gU, mr, ms, mt int32
	var mu, mv, mw, au, gV, gW, gX, cp, gY, mx, gZ, g0, my, mz, mA, g1 int32
	var g2, O, P, mB, mC, mD, mE, ak, mF, mG, p, cq, g3, g4, mH, cr int32
	var mI, o, g5, g6, mJ, mK, g7, g8, bq, g9, mL, ha, br, hb, hc, aS int32
	var hd, mM, mN, mO, mP, he, hf, hg, mQ, mR, mS, cs, aT, hh, aU, hi int32
	var aV, aW, hj, hk, hl, t, hm, hn, mT, ct, av, aX, mU, mV, ho, hp int32
	var hq, hr, hs, al, aY, bs, ht, hu, bt, hv, hw, hx, mW, z, hy, mX int32
	var hz, hA, mY, mZ, m0, hB, m1, m2, hC, m3, m4, hD, hE, hF, am, cu int32
	var hG, hH, m5, m6, cv, cw, hI, hJ, m7, X, aw, hK, ax, hL, hM, m8 int32
	var m9, bu, na, hN, hO, bv, nb, hP, hQ, hR, hS, nc, nd, ne, nf, hT int32
	var hU, hV, hW, ng, nh, cx, hX, hY, hZ, h0, h1, h2, h3, cy, h4, ni int32
	var h5, h6, nj, nk, nl, cz, cA, cB, A, B, C, h7, h8, f, e, g int32
	var h, i, h9, ia, bw, bx, by, bz, ib, ic, Q, u, R, bA, id, ie int32
	var bB, ig, ih, bC, ii, ij, bD, ik, il, im, in, nm, io, ip, nn, v int32
	var no, w, np, nq, nr, ns, iq, nt, ir, cC, is, cD, cE, it, iu, cF int32
	var iv, nu, aZ, iw, cG, cH, ix, nv, iy, cI, ay, nw, nx, ny, bE, cJ int32
	var iz, cK, iA, nz, iB, cL, iC, nA, iD, a0, cM, nB, cN, bF, iE, iF int32
	var bG, iG, iH, iI, nC, nD, az, a1, iJ, iK, nE, nF, iL, iM, iN, iO int32
	var cO, cP int32
	_, _, _, _, _, _, _, _, _, _, _, _ = i3, js, jP, jU, lY, l4, md, mA, mP, mS, m0, nl
	x = 0
	iP = m.G0
	b = iP - 256
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = x
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch iQ {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
		cP = x
	}
T:
	m.G0 = b + 256
	return cP
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4885(m, l0)
	a = m.M
	cP = cO
	goto T
c:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bA == 0 {
		goto p
	}
	id = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < id {
		goto p
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ie
	if ie != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
p:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bB == 0 {
		goto q
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ig {
		goto q
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ih
	if ih != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
q:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bC == 0 {
		goto r
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ii {
		goto r
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ij
	if ij != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
r:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bD == 0 {
		goto s
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ik {
		goto s
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = il
	if il != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
s:
	if u == 0 {
		goto t
	}
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		goto t
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = in
	if in != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	nm = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	if nm == 0 {
		goto bd
	}
	io = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(io)+88))
	if ip != 0 {
		goto be
	}
	v = 0
bf:
	no = m.G25
	w = *(*int32)(unsafe.Add(a, uint32(no)))
	if v == w {
		goto bg
	}
	np = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(np)+84))
	if -1 < nq {
		goto u
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if nr&64 == 0 {
		goto u
	}
	ns = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(ns)+84))
	if -1 < iq {
		goto U
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if nt&64 == 0 {
		goto U
	}
	ir = 1
	if v == w {
		aZ = ir
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if cC == 0 {
		goto bh
	}
	is = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if 1 <= is {
		goto bi
	}
	iw = 0
bj:
	cN = iw
V:
	if cN == 0 {
		goto e
	}
bg:
	Fn4960(m, io, b+184, b+252, b+248)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bF == 0 {
		goto v
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iE {
		goto v
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = iF
	if iF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
v:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bG == 0 {
		goto w
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iG {
		goto w
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iH
	if iH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
w:
	iI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = iI + 48525
	nC = m.G6
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	az = m.Env.PyObject_CallFunction(m, nD, iI+27538, b)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if az != 0 {
		goto bk
	}
	if a1 == 0 {
		goto e
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iJ {
		goto e
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iK
	if iK == 0 {
		iN = a1
		goto W
	}
e:
	iO = m.G1
	Fn4873(m, iO+26424, R, iO+2233)
	a = m.M
bd:
	cO = 0
	goto o
X:
	ib = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ib {
		Q = bw
		u = by
		R = bz
		goto c
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ic
	if ic != 0 {
		Q = bw
		u = by
		R = bz
		goto c
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	Q = bw
	u = by
	R = bz
	goto c
a:
	h9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h9 {
		goto Y
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ia
	if ia != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	if g == 0 {
		Q = f
		u = h
		R = i
		goto c
	}
	bw = f
	bx = g
	by = h
	bz = i
	goto X
Z:
	h8 = 0
	f = l1
	e = h7
	g = h8
	h = h8
	i = 291
	goto a
b:
	f = l1
	e = A
	g = B
	h = 0
	i = C
	goto a
bc:
	if l2 != 0 {
		goto bl
	}
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = W
	Fn4855(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = W
	Fn4855(m, W)
	a = m.M
	Fn4855(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = W
	Fn4855(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = W
	Fn4963(m, ai, b+208, b+204, b+200)
	a = m.M
	Fn4960(m, ai, b+220, b+216, b+212)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		gf = ck
		goto bm
	}
	ge = ck + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ge
	gf = ge
bm:
	lQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if lQ < 1 {
		co = gf
		goto aa
	}
	cl = 0
bn:
	lR = *(*int32)(unsafe.Add(a, uint32(N)+12))
	l = *(*int32)(unsafe.Add(a, uint32(lR+cl<<2)))
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gg + 1
bo:
	gh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lS = m.G13
	if gh == lS {
		goto bp
	}
	lT = m.G14
	if gh != lT {
		goto bq
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gi != 2 {
		aK = gi
		goto ab
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gk {
		gl = gj
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gk + 1
	lU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gl = lU
br:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gm {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gm + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bn
	aN = bm
	aO = bn
ac:
	gu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gu {
		aQ = aN
		aR = aO
		goto k
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gv
	if gv == 0 {
		gB = l
		gC = aN
		gD = aO
		goto ad
	}
	aQ = aN
	aR = aO
k:
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aQ
	Fn4855(m, l8)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aR
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cn
	Fn4855(m, l9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cn
	gE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ma = m.G5
	if gE != ma {
		goto bt
	}
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gF
	gG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gG + 20011
	mb = m.G4
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_Format(m, mc, gG+124562, b+64)
	a = m.M
	O = gF
	P = 326
d:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4961(m, ai, mB, mC, mD)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn4855(m, mE)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ak
	mF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn4855(m, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ak
	mG = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn4855(m, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	f = ai
	e = N
	g = O
	h = ak
	i = P
	goto a
bb:
	iR = m.G5
	if l2 == iR {
		goto bu
	}
	bH = 0
	cQ = 234
	if l2 == bH {
		Q = l1
		u = bH
		R = cQ
		goto c
	}
	iS = m.G1
	iT = m.G15
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetString(m, iU, iS+36494)
	a = m.M
	Q = l1
	u = bH
	R = cQ
	goto c
bu:
	bI = 0
	cR = m.Env.PyList_New(m, bI)
	a = m.M
	if cR == 0 {
		Q = l1
		u = bI
		R = 289
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cR
	iV = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[48])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if cT == 0 {
		goto bv
	}
	iX = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, bJ, cS)
	a = m.M
	F = iX
bw:
	if F != 0 {
		goto bx
	}
	Q = l1
	u = bI
	R = 291
	goto c
bv:
	iY = m.Env.PyObject_GetAttr(m, bJ, cS)
	a = m.M
	F = iY
	goto bw
bx:
	cU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+56))
	if cV == 0 {
		goto by
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if cW != 0 {
		goto bz
	}
by:
	iZ = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iZ
	i0 = m.G1
	i1 = m.G15
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_Format(m, i2, i0+65605, b+16)
	a = m.M
	cX = 0
	f = l1
	e = F
	g = cX
	h = cX
	i = 291
	goto a
bz:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[49])))
	r = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, F, i5)
	a = m.M
	if r == 0 {
		h7 = F
		goto Z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cY {
		goto ae
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cZ
	if cZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i6 = m.G14
	if c0 == i6 {
		goto bA
	}
	i7 = m.G13
	if c0 != i7 {
		goto bB
	}
bA:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c1 <= 1073741823 {
		goto bC
	}
	d = r
	a6 = 0
	aA = 0
x:
	c6 = b + 188
	D = a6
l:
	if aA != 0 {
		goto bD
	}
	ja = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jb = m.G14
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ja != jb {
		goto bE
	}
	if c7 <= D {
		goto m
	}
	jc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(jc+D<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if c8 < 1073741824 {
		da = c8
		bN = bL
		goto af
	}
	bO = bL
ag:
	dg = bO
	aB = D + 1
bF:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dg
	if a7 == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	jj = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[50])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if dk == 0 {
		goto bG
	}
	jl = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, bP, dj)
	a = m.M
	q = jl
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = q
	bQ = 292
	bR = 0
	if q == bR {
		A = d
		B = bR
		C = bQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = q
	dl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dl {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dl + 1
bI:
	an = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = an
	if an == 0 {
		A = d
		B = bR
		C = bQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = an
	dm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q
	dn = m.Env.PyObject_VectorcallMethod(m, jo, b+184, int32(-2147483645), int32(0))
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto ai
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto aj
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k
	if dn != 0 {
		goto bJ
	}
	f = l1
	e = d
	g = 0
	h = k
	i = bQ
	goto a
ak:
	if 1073741823 < bK {
		d = a3
		a6 = a4
		aA = a5
		goto x
	}
	c5 = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	if c5 != 0 {
		d = a3
		a6 = a4
		aA = a5
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = a3
	a6 = a4
	aA = a5
	goto x
bB:
	a2 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if a2 != 0 {
		goto bK
	}
	bw = l1
	bx = r
	by = 0
	bz = 291
	goto X
bC:
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	c3 = 0
	a3 = r
	bK = c2
	a4 = c3
	a5 = c3
	goto ak
bK:
	i8 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(i8)+112))
	if c4 == 0 {
		f = l1
		e = a2
		g = r
		h = 0
		i = 291
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = a2
	bK = i9
	a4 = -1
	a5 = c4
	goto ak
bL:
	f = l1
	e = d
	g = n
	h = k
	i = 294
	goto a
m:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	jg = m.G5
	df = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < df {
		goto bM
	}
	jh = m.G5
	*(*int32)(unsafe.Add(a, uint32(jh))) = df + 1
bM:
	Fn4896(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ji = m.G5
	cP = ji
	goto T
bD:
	db = m.T0[aA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if db != 0 {
		dg = db
		aB = D
		goto bF
	}
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto m
	}
	jd = m.G25
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = Fn4897(m, dc, je)
	a = m.M
	if jf == 0 {
		h7 = d
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
af:
	*(*int32)(unsafe.Add(a, uint32(bN))) = da + 1
	bO = bN
	goto ag
bE:
	if c7 <= D {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c9 {
		bO = bM
		goto ag
	}
	da = c9
	bN = bM
	goto af
bG:
	jm = m.Env.PyObject_GetAttr(m, bP, dj)
	a = m.M
	q = jm
	goto bH
bJ:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dn
	if a8 == 0 {
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < du {
		goto z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dv
	if dv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		f = l1
		e = d
		g = 0
		h = k
		i = 293
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jp = m.G5
	if G == jp {
		dw = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = dw + 20011
		jq = m.G4
		jr = *(*int32)(unsafe.Add(a, uint32(jq)))
		js = m.Env.PyErr_Format(m, jr, dw+124562, b+32)
		a = m.M
		f = l1
		e = d
		g = n
		h = k
		i = 295
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jt = m.G16
	ju = m.G1
	if dx == jt {
		goto bN
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[53])))
	jv = m.G35
	if dx != jv {
		goto bO
	}
bN:
	jw = m.Env.PyDict_Size(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jw
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		S = G
		ao = 1
		goto h
	}
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = dz + dA
	S = G
	ao = dA
h:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = S
	if S != 0 {
		ap = S
		dG = ao
		goto am
	}
	f = l1
	e = d
	g = n
	h = k
	i = 295
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
A:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+228))
	jB = Fn4972(m, ap, jA, b+232, b+236, b+244, dG)
	a = m.M
	switch jB + 1 {
	case 0:
		f = l1
		e = d
		g = n
		h = k
		i = 295
		goto a
	case 1:
		goto bP
	default:
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jC
	if a9 == 0 {
		goto B
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dH {
		goto B
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dI
	if dI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jD
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dJ
	if ba == dJ {
		goto C
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dK {
		goto C
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dL
	if dL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	jE = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[54])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jF = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if dN == 0 {
		goto bQ
	}
	jG = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, bU, dM)
	a = m.M
	Z = jG
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Z
	bV = 296
	if Z == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = bV
		goto a
	}
	dO = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[55])))
	bb = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[56])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jI, bb, jJ)
	a = m.M
	if aC == 0 {
		goto bS
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dP {
		ad = aC
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dP + 1
	ad = aC
an:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ad
	fy = m.Env.PyObject_IsInstance(m, Z, ad)
	a = m.M
	if fy == -1 {
		f = l1
		e = d
		g = n
		h = k
		i = bV
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fz {
		goto ao
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fA
	if fA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fB {
		goto ap
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fC
	if fC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fD
	if fy == fD {
		goto A
	}
	ld = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[54])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	le = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if fF == 0 {
		goto bT
	}
	lf = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, cg, fE)
	a = m.M
	I = lf
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = I
	fG = 299
	if I == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fG
		goto a
	}
	lh = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[57])))
	li = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if fI == 0 {
		goto bV
	}
	lj = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, I, fH)
	a = m.M
	ae = lj
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ae
	if ae == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fG
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fJ {
		goto aq
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fK
	if fK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fL {
		goto ar
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fM
	if fM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	ll = m.G5
	if ae != ll {
		goto D
	}
	lm = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[54])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ln = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if fO == 0 {
		goto bX
	}
	lo = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, ch, fN)
	a = m.M
	J = lo
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = J
	fP = 300
	if J == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fP
		goto a
	}
	lq = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[58])))
	lr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if fR == 0 {
		goto bZ
	}
	ls = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, J, fQ)
	a = m.M
	af = ls
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = af
	if af == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fP
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fS {
		goto as
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fT
	if fT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fU {
		goto at
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fV
	if fV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	lu = m.G5
	if af != lu {
		goto D
	}
	lv = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[54])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lw = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fX == 0 {
		goto b1
	}
	lx = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, ci, fW)
	a = m.M
	K = lx
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = K
	fY = 301
	if K == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fY
		goto a
	}
	lz = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[59])))
	lA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if f0 == 0 {
		goto b3
	}
	lB = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, K, fZ)
	a = m.M
	ag = lB
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ag
	if ag == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fY
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f1 {
		goto au
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f2
	if f2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f3 {
		goto av
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f4
	if f4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	lD = m.G18
	if ag != lD {
		goto D
	}
	lE = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[54])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lF = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if f6 == 0 {
		goto b5
	}
	lG = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, cj, f5)
	a = m.M
	L = lG
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = L
	f7 = 302
	if L == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = f7
		goto a
	}
	lI = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[60])))
	lJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if f9 == 0 {
		goto b7
	}
	lK = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, L, f8)
	a = m.M
	ah = lK
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ah
	if ah == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = f7
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ga {
		goto aw
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gb
	if gb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gc {
		goto ax
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gd
	if gd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	lM = m.G17
	if ah != lM {
		goto A
	}
D:
	lN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lP = m.Env.PyDict_SetItem(m, n, lN, lO)
	a = m.M
	if lP == 0 {
		goto A
	}
	goto bL
ay:
	ap = Y
	dG = 0
	goto am
bO:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dB
	if dy == dB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = G
	Y = m.Env.PyObject_VectorcallMethod(m, dy, b+184, int32(-2147483647), int32(0))
	a = m.M
	if Y != 0 {
		goto ca
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dC
	f = l1
	e = d
	g = n
	h = dC
	i = 295
	goto a
b9:
	jz = m.Env.PyObject_GetIter(m, G)
	a = m.M
	S = jz
	ao = 0
	goto h
ca:
	dD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	jx = m.G13
	if dD == jx {
		goto ay
	}
	jy = m.G14
	if dD == jy {
		goto ay
	}
	bS = m.Env.PyObject_GetIter(m, Y)
	a = m.M
	bT = 0
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dE {
		S = bS
		ao = bT
		goto h
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dF
	if dF != 0 {
		S = bS
		ao = bT
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	S = bS
	ao = bT
	goto h
bP:
	dT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dT {
		goto az
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dU
	if dU != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dV
	if bc == dV {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dW {
		goto E
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dX
	if dX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
E:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	if jW == 0 {
		D = aB
		goto l
	}
	dY = 306
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y != 0 {
		goto cb
	}
	f = l1
	e = d
	g = 0
	h = k
	i = dY
	goto a
bQ:
	jH = m.Env.PyObject_GetAttr(m, bU, dM)
	a = m.M
	Z = jH
	goto bR
bS:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto cc
	}
	jK = m.G22
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, dQ, jL)
	a = m.M
	if jM == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[61])))
	jP = m.Env.PyObject_GetOptionalAttr(m, jO, bb, b+184)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dR != 0 {
		ad = dR
		goto an
	}
	jQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jQ != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	jR = m.G1
	jS = m.G11
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, jR+71259, b+48)
	a = m.M
aA:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dS
	f = l1
	e = d
	g = n
	h = dS
	i = bV
	goto a
cb:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dZ {
		d0 = bW
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dZ + 1
	jX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d0 = jX
cd:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = d0
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d1 {
		d2 = bX
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d1 + 1
	jY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d2 = jY
ce:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = d2
	aD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d3 = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if d3 <= bd {
		goto aB
	}
	if bd <= d3>>1 {
		goto aB
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = d4 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bd + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(jZ+bd<<2))) = y
cg:
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto aC
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j1 = m.Env.PyDict_Size(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = j1
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d7 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d7 + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
ci:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	d8 = 1
	j3 = Fn4972(m, j, j2, b+228, b+240, b+236, d8)
	a = m.M
	switch j3 + d8 {
	case 0:
		f = l1
		e = d
		g = j
		h = k
		i = 307
		goto a
	case 1:
		goto cj
	default:
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j4
	if be == 0 {
		goto F
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d9 {
		goto F
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ea
	if ea != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j5
	if bf == 0 {
		goto G
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eb {
		goto G
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ec
	if ec != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bY
	ed = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[55])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[62])))
	j7 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, j6, bZ, j7)
	a = m.M
	if aE == bY {
		goto ck
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ee {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aE
	T = aE
cm:
	ej = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[55])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[56])))
	kc = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, kb, b1, kc)
	a = m.M
	if aF == 0 {
		goto cn
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ek {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ek + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = aF
cp:
	kg = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[54])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kh = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if eo == 0 {
		goto cq
	}
	ki = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, b3, en)
	a = m.M
	aq = ki
cr:
	ep = 308
	if aq == 0 {
		f = l1
		e = d
		g = j
		h = k
		i = ep
		goto a
	}
	kk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kl = m.G12
	if kk == kl {
		goto cs
	}
	aH = T
	ar = 0
	eu = -2147483646
	ev = c6
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ar
	b4 = Fn4872(m, aH, ev, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b4
	if ar == 0 {
		goto H
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ew {
		goto H
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ex
	if ex != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eE
	if b4 == eE {
		A = d
		B = j
		C = ep
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b4
	if bi == 0 {
		goto I
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eF {
		goto I
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eG
	if eG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
I:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b5
	eH = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[55])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[63])))
	kn = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, km, b6, kn)
	a = m.M
	if aI == b5 {
		goto cu
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eI {
		H = aI
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eI + 1
	H = aI
aG:
	kr = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[63])))
	ks = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if eM == 0 {
		goto cv
	}
	kt = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, H, eL)
	a = m.M
	E = kt
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	eN = 311
	if E != 0 {
		goto cx
	}
	f = l1
	e = d
	g = j
	h = H
	i = eN
	goto a
aB:
	j0 = m.Env.PyList_Append(m, aD, y)
	a = m.M
	if j0 == -1 {
		f = l1
		e = d
		g = y
		h = k
		i = dY
		goto a
	}
	goto cg
cy:
	f = l1
	e = d
	g = j
	h = 0
	i = 311
	goto a
cj:
	eh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eh {
		D = aB
		goto l
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ei
	if ei != 0 {
		D = aB
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	D = aB
	goto l
ck:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto aH
	}
	j8 = m.G22
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, ef, j9)
	a = m.M
	if ka != 0 {
		goto cz
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eg
	f = l1
	e = d
	g = j
	h = eg
	i = 308
	goto a
aH:
	b0 = Fn4875(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b0
	if b0 != 0 {
		T = b0
		goto cm
	}
	f = l1
	e = d
	g = j
	h = k
	i = 308
	goto a
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cn:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto aI
	}
	kd = m.G22
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_GivenExceptionMatches(m, el, ke)
	a = m.M
	if kf != 0 {
		goto cA
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = em
	f = l1
	e = d
	g = j
	h = em
	i = 308
	goto a
aI:
	b2 = Fn4875(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b2
	if b2 != 0 {
		aG = b2
		goto cp
	}
	f = l1
	e = d
	g = j
	h = k
	i = 308
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cq:
	kj = m.Env.PyObject_GetAttr(m, b3, en)
	a = m.M
	aq = kj
	goto cr
cs:
	bg = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eq {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eq + 1
cB:
	er = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < er {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = er + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bh
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < es {
		goto aJ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = et
	if et != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	aH = bh
	ar = bg
	eu = 3
	ev = b + 184
	goto ct
aK:
	goto cy
cu:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cD
	}
	ko = m.G22
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_GivenExceptionMatches(m, eJ, kp)
	a = m.M
	if kq == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	eK = Fn4875(m, b6)
	a = m.M
	if eK == 0 {
		goto aK
	}
	H = eK
	goto aG
cv:
	ku = m.Env.PyObject_GetAttr(m, H, eL)
	a = m.M
	E = ku
	goto cw
cx:
	eO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eO {
		goto aL
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eP
	if eP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aL:
	kv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kw = m.G12
	if kv == kw {
		goto cE
	}
	aJ = E
	as = 0
	eU = -2147483647
	eV = c6
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	kx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kx
	b7 = Fn4872(m, aJ, eV, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b7
	if as == 0 {
		goto J
	}
	eW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eW {
		goto J
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eX
	if eX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aM:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e0
	if b7 == e0 {
		A = d
		B = j
		C = eN
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b7
	if bl == 0 {
		goto K
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e1 {
		goto K
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e2
	if e2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
K:
	ky = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[58])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kz = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if e4 == 0 {
		goto cG
	}
	kA = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, b8, e3)
	a = m.M
	aa = kA
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aa
	if aa != 0 {
		goto cI
	}
	f = l1
	e = d
	g = j
	h = 0
	i = 314
	goto a
cE:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eQ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eQ + 1
cJ:
	eR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eR {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eR + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bk
	eS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eS {
		goto aN
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eT
	if eT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aN:
	aJ = bk
	as = bj
	eU = 2
	eV = b + 184
	goto cF
cG:
	kB = m.Env.PyObject_GetAttr(m, b8, e3)
	a = m.M
	aa = kB
	goto cH
cI:
	e5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e5 {
		goto aO
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e6
	if e6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aO:
	kC = m.G5
	if aa == kC {
		goto L
	}
	kD = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[58])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kE = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if e8 == 0 {
		goto cL
	}
	kF = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, b9, e7)
	a = m.M
	U = kF
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = U
	e9 = 315
	if U == 0 {
		A = d
		B = j
		C = e9
		goto b
	}
	kH = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[58])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kI = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(kI)+76))
	if fb == 0 {
		goto cN
	}
	kJ = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, ca, fa, U)
	a = m.M
	fc = kJ
cO:
	if fc < 0 {
		A = d
		B = j
		C = e9
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fd {
		goto L
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fe
	if fe != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	kL = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[59])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kM = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if fg == 0 {
		goto cP
	}
	kN = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, cb, ff)
	a = m.M
	ab = kN
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ab
	if ab != 0 {
		goto cR
	}
	f = l1
	e = d
	g = j
	h = 0
	i = 316
	goto a
cL:
	kG = m.Env.PyObject_GetAttr(m, b9, e7)
	a = m.M
	U = kG
	goto cM
cN:
	kK = m.Env.PyObject_SetAttr(m, ca, fa, U)
	a = m.M
	fc = kK
	goto cO
cP:
	kO = m.Env.PyObject_GetAttr(m, cb, ff)
	a = m.M
	ab = kO
	goto cQ
cR:
	fh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fh {
		goto aP
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fi
	if fi != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aP:
	kP = m.G18
	if ab == kP {
		goto M
	}
	kQ = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[59])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kR = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if fk == 0 {
		goto cS
	}
	kS = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, cc, fj)
	a = m.M
	V = kS
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = V
	fl = 317
	if V == 0 {
		A = d
		B = j
		C = fl
		goto b
	}
	kU = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[59])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kV = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kV)+76))
	if fn == 0 {
		goto cU
	}
	kW = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, cd, fm, V)
	a = m.M
	fo = kW
cV:
	if fo < 0 {
		A = d
		B = j
		C = fl
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fp {
		goto M
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fq
	if fq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	kY = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[60])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kZ = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if fs == 0 {
		goto cW
	}
	k0 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, ce, fr)
	a = m.M
	ac = k0
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ac
	if ac != 0 {
		goto cY
	}
	f = l1
	e = d
	g = j
	h = 0
	i = 318
	goto a
cS:
	kT = m.Env.PyObject_GetAttr(m, cc, fj)
	a = m.M
	V = kT
	goto cT
cU:
	kX = m.Env.PyObject_SetAttr(m, cd, fm, V)
	a = m.M
	fo = kX
	goto cV
cW:
	k1 = m.Env.PyObject_GetAttr(m, ce, fr)
	a = m.M
	ac = k1
	goto cX
cY:
	ft = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ft {
		goto aQ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fu
	if fu != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	k2 = m.G17
	if ac != k2 {
		goto cZ
	}
	k3 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[60])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k4 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(k4)+76))
	if fw == 0 {
		goto c0
	}
	k5 = m.G17
	k6 = m.T0[fw].(func(*base.Module, int32, int32, int32) int32)(m, cf, fv, k5)
	a = m.M
	fx = k6
c1:
	if !(0 <= fx) {
		f = l1
		e = d
		g = j
		h = 0
		i = 319
		goto a
	}
cZ:
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	la = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lc = m.Env.PyObject_SetItem(m, k9, la, lb)
	a = m.M
	if 0 <= lc {
		goto ci
	}
	A = d
	B = j
	C = 320
	goto b
c0:
	k7 = m.G17
	k8 = m.Env.PyObject_SetAttr(m, cf, fv, k7)
	a = m.M
	fx = k8
	goto c1
bT:
	lg = m.Env.PyObject_GetAttr(m, cg, fE)
	a = m.M
	I = lg
	goto bU
bV:
	lk = m.Env.PyObject_GetAttr(m, I, fH)
	a = m.M
	ae = lk
	goto bW
bX:
	lp = m.Env.PyObject_GetAttr(m, ch, fN)
	a = m.M
	J = lp
	goto bY
bZ:
	lt = m.Env.PyObject_GetAttr(m, J, fQ)
	a = m.M
	af = lt
	goto b0
b1:
	ly = m.Env.PyObject_GetAttr(m, ci, fW)
	a = m.M
	K = ly
	goto b2
b3:
	lC = m.Env.PyObject_GetAttr(m, K, fZ)
	a = m.M
	ag = lC
	goto b4
b5:
	lH = m.Env.PyObject_GetAttr(m, cj, f5)
	a = m.M
	L = lH
	goto b6
b7:
	lL = m.Env.PyObject_GetAttr(m, L, f8)
	a = m.M
	ah = lL
	goto b8
bl:
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		g4 = cq
		goto c2
	}
	g3 = cq + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = g3
	g4 = g3
c2:
	mH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if mH < 1 {
		cx = g4
		goto aR
	}
	cr = 0
c3:
	mI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	o = *(*int32)(unsafe.Add(a, uint32(mI+cr<<2)))
	g5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g5 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = g5 + 1
c4:
	g6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mJ = m.G13
	if g6 == mJ {
		goto c5
	}
	mK = m.G14
	if g6 != mK {
		goto c6
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if g7 != 2 {
		aS = g7
		goto aS
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g9 {
		ha = g8
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = g9 + 1
	mL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ha = mL
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hb {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hb + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = br
	aV = br
	aW = bq
aT:
	hj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hj {
		al = aV
		aY = aW
		goto n
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hk
	if hk == 0 {
		hq = aV
		hr = o
		hs = aW
		goto aU
	}
	al = aV
	aY = aW
n:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aY
	if bs == 0 {
		goto N
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ht {
		goto N
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hu
	if hu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
N:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hv
	if bt == hv {
		z = al
		goto aV
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hw {
		z = al
		goto aV
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hx
	if hx != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
c9:
	mW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	z = mW
aV:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hy
	mX = m.G5
	if z != mX {
		goto da
	}
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hz
	hA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hA + 20011
	mY = m.G4
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, hA+124562, b+128)
	a = m.M
	hG = hz
db:
	f = l1
	e = p
	g = hG
	h = 0
	i = 326
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g2
	O = g1
	P = 325
	goto d
aX:
	gW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gW {
		goto aY
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gX
	if gX != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aY:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cp
	gY = 325
	mx = Fn4975(m)
	a = m.M
	if mx != 0 {
		O = cp
		P = gY
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gV
	gZ = m.G1
	if at != 0 {
		goto dc
	}
	g0 = 27538
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gZ + g0
	my = m.G9
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_Format(m, mz, gZ+52812, b+112)
	a = m.M
	O = cp
	P = gY
	goto d
aa:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gT
	if 1073741823 < co {
		goto aZ
	}
	gU = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gU
	if gU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aZ:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+204))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4961(m, ai, mr, ms, mt)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+216))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn4898(m, ai, mu, mv, mw)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = au
	Q = ai
	u = gT
	R = 323
	goto c
de:
	mq = *(*int32)(unsafe.Add(a, uint32(N)))
	co = mq
	goto aa
ad:
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	aQ = gC
	aR = gD
	goto k
bq:
	s = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if s != 0 {
		goto df
	}
	g1 = l
	g2 = 0
	goto aW
dg:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aL
	gs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gs {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gs + 1
dh:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aM
	gt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gt {
		aN = aL
		aO = aM
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gt + 1
	aN = aL
	aO = aM
	goto ac
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	if aK < 3 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	lV = m.G1
	lW = m.G9
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, lV+124482, b+80)
	a = m.M
	O = l
	P = 325
	goto d
bp:
	gn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gn == 2 {
		goto dg
	}
	aK = gn
	goto ab
di:
	gp = 325
	if aK < 0 {
		O = l
		P = gp
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	gq = m.G1
	if aK == 1 {
		goto dj
	}
	gr = 27538
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gq + gr
	lZ = m.G9
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l4 = m.Env.PyErr_Format(m, l3, gq+52812, b+96)
	a = m.M
	O = l
	P = gp
	goto d
dj:
	gr = 124857
	goto dk
df:
	gw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gw {
		goto a0
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gx
	if gx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a0:
	l5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l5)+112))
	at = m.T0[cm].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = at
	if at == 0 {
		gV = 0
		goto aX
	}
	aP = m.T0[cm].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aP
	if aP == 0 {
		gV = 1
		goto aX
	}
	gy = 0
	l6 = m.T0[cm].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	l7 = Fn4973(m, l6)
	a = m.M
	if l7 < gy {
		g1 = gy
		g2 = s
		goto aW
	}
	gz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gz {
		aQ = at
		aR = aP
		goto k
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gA
	if gA != 0 {
		aQ = at
		aR = aP
		goto k
	}
	gB = s
	gC = at
	gD = aP
	goto ad
bt:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[53])))
	aj = Fn4974(m, gE, 0, mf, b+232, b+196)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aj
	if aj == 0 {
		gH = 0
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = gH
		O = gH
		P = 326
		goto d
	}
	gI = cl + 1
	gJ = 0
	Fn4855(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gJ
	mg = *(*int32)(unsafe.Add(a, uint32(b)+196))
dl:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+232))
	mi = Fn4972(m, aj, mh, b+228, b+224, b+236, mg)
	a = m.M
	switch mi + 1 {
	case 0:
		gQ = 326
		goto dm
	case 1:
		goto dn
	default:
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mj
	if bo == 0 {
		goto O
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gK {
		goto O
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gL
	if gL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
O:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	mk = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mk
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gM
	if bp == gM {
		goto P
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gN {
		goto P
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gO
	if gO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
P:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gP
	ml = *(*int32)(unsafe.Add(a, uint32(c)+44))
	mm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	mo = m.Env.PyObject_SetItem(m, ml, mm, mn)
	a = m.M
	if gP <= mo {
		goto dl
	}
	gQ = 327
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	O = aj
	P = gQ
	goto d
dn:
	gR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gR {
		goto a1
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gS
	if gS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a1:
	mp = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if gI < mp {
		cl = gI
		goto bn
	}
	goto de
dc:
	g0 = 124857
	goto dd
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cB
	A = p
	B = cz
	C = cA
	goto b
a2:
	h2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h2 {
		goto a3
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h3
	if h3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a3:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cy
	h4 = 325
	ni = Fn4975(m)
	a = m.M
	if ni != 0 {
		A = p
		B = cy
		C = h4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h1
	h5 = m.G1
	if av != 0 {
		goto do
	}
	h6 = 27538
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h5 + h6
	nj = m.G9
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_Format(m, nk, h5+52812, b+176)
	a = m.M
	f = l1
	e = p
	g = cy
	h = 0
	i = h4
	goto a
aR:
	if 1073741823 < cx {
		goto a4
	}
	hX = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hX
	if hX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a4:
	hY = m.G5
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < hZ {
		cO = hY
		goto o
	}
	h0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h0))) = hZ + 1
	cO = h0
	goto o
dq:
	nh = *(*int32)(unsafe.Add(a, uint32(p)))
	cx = nh
	goto aR
aU:
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
	al = hq
	aY = hs
	goto n
c6:
	hl = 325
	t = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if t != 0 {
		goto dr
	}
	cz = o
	cA = hl
	cB = 0
	goto Q
ds:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aT
	hh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hh {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = hh + 1
dt:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aU
	hi = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hi {
		aV = aU
		aW = aT
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = hi + 1
	aV = aU
	aW = aT
	goto aT
aS:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hd
	if aS < 3 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	mM = m.G1
	mN = m.G9
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, mM+124482, b+144)
	a = m.M
	cs = 325
a5:
	f = l1
	e = p
	g = o
	h = hd
	i = cs
	goto a
c5:
	hc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hc == 2 {
		goto ds
	}
	aS = hc
	goto aS
du:
	he = 325
	if aS < 0 {
		cs = he
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aS
	hf = m.G1
	if aS == 1 {
		goto dv
	}
	hg = 27538
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hf + hg
	mQ = m.G9
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, hf+52812, b+160)
	a = m.M
	cs = he
	goto a5
dv:
	hg = 124857
	goto dw
dr:
	hm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hm {
		goto a6
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hn
	if hn != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a6:
	mT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(mT)+112))
	av = m.T0[ct].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = av
	if av == 0 {
		h1 = 0
		goto a2
	}
	aX = m.T0[ct].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aX
	if aX == 0 {
		h1 = 1
		goto a2
	}
	mU = m.T0[ct].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	mV = Fn4973(m, mU)
	a = m.M
	if !(0 <= mV) {
		cz = 0
		cA = hl
		cB = t
		goto Q
	}
	ho = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ho {
		al = aX
		aY = av
		goto n
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hp
	if hp != 0 {
		al = aX
		aY = av
		goto n
	}
	hq = aX
	hr = t
	hs = av
	goto aU
a7:
	hM = cr + 1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
dx:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	m9 = Fn4972(m, ax, m8, b+232, b+224, b+236, hL)
	a = m.M
	switch m9 + 1 {
	case 0:
		hT = 326
		goto dy
	case 1:
		goto dz
	default:
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	na = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = na
	if bu == 0 {
		goto R
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hN {
		goto R
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hO
	if hO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
R:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	nb = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nb
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hP
	if bv == hP {
		goto S
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hQ {
		goto S
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hR
	if hR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
S:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hS
	nc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ne = *(*int32)(unsafe.Add(a, uint32(c)+52))
	nf = m.Env.PyObject_SetItem(m, nc, nd, ne)
	a = m.M
	if hS <= nf {
		goto dx
	}
	hT = 327
dy:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hU
	f = l1
	e = p
	g = ax
	h = hU
	i = hT
	goto a
a8:
	ax = am
	hL = 0
	goto a7
f:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = X
	if X != 0 {
		ax = X
		hL = aw
		goto a7
	}
	hK = 0
	cz = hK
	cA = 326
	cB = hK
	goto Q
dA:
	m7 = m.Env.PyObject_GetIter(m, z)
	a = m.M
	X = m7
	aw = 0
	goto f
dB:
	hH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m5 = m.G13
	if hH == m5 {
		goto a8
	}
	m6 = m.G14
	if hH == m6 {
		goto a8
	}
	cv = m.Env.PyObject_GetIter(m, am)
	a = m.M
	cw = 0
	hI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hI {
		X = cv
		aw = cw
		goto f
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hJ
	if hJ != 0 {
		X = cv
		aw = cw
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	X = cv
	aw = cw
	goto f
da:
	hB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m1 = m.G16
	m2 = m.G1
	if hB == m1 {
		goto dC
	}
	hC = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[53])))
	m3 = m.G35
	if hB != m3 {
		goto dD
	}
dC:
	m4 = m.Env.PyDict_Size(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = m4
	hD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hD {
		X = z
		aw = 1
		goto f
	}
	hE = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = hD + hE
	X = z
	aw = hE
	goto f
dD:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hF
	if hC == hF {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = z
	am = m.Env.PyObject_VectorcallMethod(m, hC, b+184, int32(-2147483647), int32(0))
	a = m.M
	if am != 0 {
		goto dB
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cu
	hG = cu
	goto db
dz:
	hV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hV {
		goto a9
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hW
	if hW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a9:
	ng = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if hM < ng {
		cr = hM
		goto c3
	}
	goto dq
do:
	h6 = 124857
	goto dp
be:
	nn = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	v = nn
	goto bf
u:
	nB = m.Env.PyErr_GivenExceptionMatches(m, v, w)
	a = m.M
	cN = nB
	goto V
U:
	if iq&67108864 == 0 {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 1 <= cG {
		goto dE
	}
	cM = 0
ba:
	cN = cM
	goto V
g:
	iw = aZ
	goto bj
bh:
	cF = v
dF:
	if cF == 0 {
		goto dG
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cF)+128))
	if iv != w {
		cF = iv
		goto dF
	}
	aZ = ir
	goto g
bi:
	cD = cC + 16
	cE = is + -1
dH:
	it = *(*int32)(unsafe.Add(a, uint32(cD)))
	iu = base.B2i32(it == w)
	if it == w {
		aZ = iu
		goto g
	}
	if cE != 0 {
		cD = cD + 4
		cE = cE + -1
		goto dH
	}
	aZ = iu
	goto g
dG:
	nu = m.G24
	aZ = base.B2i32(w == nu)
	goto g
dE:
	cH = w + 16
	ix = cG
dI:
	nv = *(*int32)(unsafe.Add(a, uint32(cH)))
	if v == nv {
		goto dJ
	}
	iy = ix + -1
	if iy != 0 {
		cH = cH + 4
		ix = iy
		goto dI
	}
	cI = 0
dK:
	ay = *(*int32)(unsafe.Add(a, uint32(w+16+cI<<2)))
	nw = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+84))
	if -1 < nx {
		goto i
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if ny&64 == 0 {
		goto i
	}
	bE = 1
	if v == ay {
		a0 = bE
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if cJ == 0 {
		goto dL
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if iz < 1 {
		goto i
	}
	cK = cJ + 16
	iA = iz
dM:
	nz = *(*int32)(unsafe.Add(a, uint32(cK)))
	if nz == ay {
		a0 = bE
		goto j
	}
	iB = iA + -1
	if iB == 0 {
		goto i
	}
	cK = cK + 4
	iA = iB
	goto dM
dJ:
	cM = 1
	goto ba
j:
	cM = a0
	goto ba
dN:
	a0 = 0
	goto j
i:
	iD = cI + 1
	if iD != cG {
		cI = iD
		goto dK
	}
	goto dN
dL:
	cL = v
dO:
	if cL == 0 {
		goto dP
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if iC != ay {
		cL = iC
		goto dO
	}
	a0 = bE
	goto j
dP:
	nA = m.G24
	if ay == nA {
		a0 = bE
		goto j
	}
	goto i
W:
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
	goto e
bk:
	m.Env.PyException_SetCause(m, az, a1)
	a = m.M
	nE = m.G6
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	m.Env.PyErr_SetObject(m, nF, az)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iL {
		goto e
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iM
	if iM != 0 {
		goto e
	}
	iN = az
	goto W
}
func Fn5258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ip, b, cJ, iq, bd, cK, bG, cL, bH, cM, ir, is, bI, cN, bJ, cO int32
	var be, it, iu, iv, iw, ix, cP, bK, bL, cQ, iy, cR, cS, bM, au, av int32
	var iz, iA, iB, iC, cT, d, c, cU, cV, iD, iE, cW, iF, iG, iH, p int32
	var z, cX, iI, aN, iJ, iK, bN, iL, iM, iN, cY, G, iO, iP, iQ, iR int32
	var iS, bO, cZ, c0, c1, iT, aO, c2, c3, c4, iU, iV, c5, iW, iX, iY int32
	var R, c6, iZ, c7, i0, c8, i1, i2, Y, c9, da, db, dc, dd, de, df int32
	var i3, i4, H, dg, i5, i6, dh, i7, i8, i9, aw, bP, ja, jb, bf, bQ int32
	var di, dj, dk, dl, bR, aP, dm, dn, aQ, do, dp, dq, dr, ds, dt, bS int32
	var bT, du, dv, dw, dx, jc, jd, dy, je, jf, jg, q, dz, jh, aR, ji int32
	var jj, bU, jk, jl, jm, dA, I, jn, jo, jp, jq, jr, bV, dB, dC, dD int32
	var js, aS, dE, dF, jt, dG, ju, dH, jv, jw, jx, jy, dI, bW, dJ, dK int32
	var jz, jA, dL, jB, jC, jD, r, dM, jE, aT, jF, jG, bX, jH, jI, jJ int32
	var dN, J, jK, jL, jM, jN, jO, bY, dO, dP, dQ, jP, aU, dR, dS, dT int32
	var dU, jQ, jR, dV, jS, jT, jU, ax, dW, dX, jV, jW, bg, dY, dZ, d0 int32
	var d1, d2, d3, Z, d4, jX, jY, d5, jZ, j0, j1, s, d6, j2, aV, j3 int32
	var j4, bZ, j5, j6, j7, d7, K, j8, j9, ka, kb, kc, b0, d8, d9, ea int32
	var kd, aW, eb, ec, ke, ed, kf, ee, kg, kh, ki, kj, ef, eg, eh, ei int32
	var ej, kk, kl, ek, km, kn, ko, aa, b1, kp, kq, bh, el, em, en, eo int32
	var ep, eq, er, ab, es, kr, ks, et, kt, ku, kv, t, eu, kw, aX, kx int32
	var ky, b2, kz, kA, kB, ev, L, kC, kD, kE, kF, kG, b3, ew, ex, ey int32
	var kH, aY, ez, eA, kI, eB, kJ, eC, kK, kL, kM, kN, eD, eE, eF, eG int32
	var eH, kO, kP, eI, u, eJ, eK, aZ, eL, eM, eN, eO, eP, eQ, eR, kQ int32
	var kR, eS, bi, eT, eU, eV, eW, a0, eX, kS, kT, eY, kU, kV, kW, ac int32
	var eZ, e0, kX, kY, e1, e2, e3, a1, A, e4, kZ, k0, e5, k1, k2, k3 int32
	var ad, b4, b5, k4, k5, C, e6, e7, e8, k6, k7, e9, fa, b6, k8, fb int32
	var b7, fc, fd, ae, S, k9, la, fe, ay, lb, b8, ff, b9, fg, ca, fh int32
	var lc, cb, cc, fi, fj, ld, le, lf, fk, fl, fm, lg, fn, lh, fo, li int32
	var lj, B, fp, lk, ll, bj, fq, cd, fr, fs, ft, fu, fv, fw, a2, ce int32
	var D, fx, fy, lm, ln, fz, fA, fB, T, lo, cf, lp, cg, fC, fD, bk int32
	var fE, lq, lr, fF, ls, lt, lu, n, ch, fG, af, lv, lw, fH, fI, lx int32
	var ly, fJ, fK, lz, lA, fL, fM, lB, lC, fN, fO, lD, lE, fP, fQ, lF int32
	var lG, fR, fS, lH, lI, fT, fU, fV, lJ, lK, U, fW, fX, lL, fY, lM int32
	var fZ, lN, lO, N, f0, f1, f2, f3, lP, lQ, ci, cj, f4, f5, f6, f7 int32
	var a3, f8, ck, f9, E, ga, gb, cl, lR, lS, lT, lU, gc, gd, ge, gf int32
	var gg, gh, lV, lW, gi, lX, lY, lZ, V, gj, l4, gk, gl, bl, l5, l6 int32
	var l7, gm, W, gn, gp, gq, l8, l9, ma, gr, gs, gt, gu, gv, gw, gx int32
	var mb, mc, gy, md, me, mf, ag, cm, gz, mg, mh, gA, gB, gC, mi, mj int32
	var gD, cn, co, gE, gF, az, mk, bm, ml, mm, a4, gG, gH, gI, gJ, mn int32
	var mo, gK, mp, mq, mr, ah, gL, ms, mt, gM, gN, gO, gP, mu, mv, gQ int32
	var F, gR, gS, gT, gU, mw, mx, my, mz, gV, gW, gX, gY, gZ, g0, o int32
	var g1, g2, mA, mB, g3, mC, mD, mE, X, cp, cq, mF, g4, mG, mH, mI int32
	var mJ, mK, mL, ai, g5, g6, g7, mM, mN, O, mO, P, g8, g9, mP, mQ int32
	var mR, cr, ha, mS, hb, hc, mT, hd, mU, he, mV, mW, v, hf, mX, mY int32
	var a5, mZ, m0, bn, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, m1, hv, hw, m2, m3, aj, hx, m4, m5, aA, hy, hz, hA int32
	var hB, cs, hC, m6, m7, hD, bo, hE, hF, hG, hH, hI, bp, a6, a7, a8 int32
	var a9, ak, al, ct, hJ, w, x, y, hK, hL, hM, hN, hO, cu, bq, br int32
	var hP, aB, aC, hQ, bs, bt, hR, hS, hT, hU, cv, cw, hV, am, an, ao int32
	var ap, cx, hW, hX, aq, ar, as, at, i, j, k, l, hY, hZ, e, f int32
	var g, h, cy, cz, cA, cB, cC, bu, h0, h1, bv, bw, bx, by, bz, cD int32
	var h2, h3, aD, aE, aF, aG, aH, h4, cE, aI, cF, cG, cH, cI, h5, h6 int32
	var aJ, aK, Q, aL, aM, bA, h7, h8, h9, ia, ib, ic, id, ie, bB, ig int32
	var ih, bC, ii, ij, ba, bD, m8, m9, na, bE, ik, il, bF, im, in, io int32
	var bb, bc int32
	var nb int64
	_, _, _ = iv, mI, na
	ip = m.G0
	b = ip - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cJ = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iq
	nb = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nb
	if l3 == 0 {
		goto U
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto m
	}
	if bd == 0 {
		goto U
	}
	cK = l1 + l2<<2
	switch l2 {
	case 0:
		goto bc
	case 1:
		goto V
	case 2:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be + 68107
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be + 27538
	it = m.G15
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, be+124398, b+16)
	a = m.M
n:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bF == 0 {
		goto E
	}
	im = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < im {
		goto E
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = in
	if in != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
E:
	io = m.G1
	Fn5180(m, io+68039, 250, io+3137)
	a = m.M
	bb = b
	bc = 0
o:
	m.G0 = bb + 128
	return bc
m:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bE == 0 {
		goto n
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ik {
		goto n
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = il
	if il != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD + 68107
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bD + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD + 27538
	m8 = m.G15
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, bD+124398, b+48)
	a = m.M
	goto m
bf:
	ba = au + 2
	goto h
bg:
	ba = au + 3
	goto h
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iD = m.G16
	iE = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[66])))
	if cV == iD {
		goto bh
	}
	iF = m.G35
	if cV != iF {
		goto bi
	}
bh:
	iG = Fn5234(m, c, cW)
	a = m.M
	p = iG
bj:
	z = 0
	if p != 0 {
		goto bk
	}
	cX = 0
	e = cX
	f = z
	g = cX
	h = 261
a:
	cy = 0
	cz = e
	cA = f
	cB = g
	cC = h
bl:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bu == 0 {
		goto F
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h0 {
		goto F
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h1
	if h1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
F:
	if cz == 0 {
		goto bm
	}
	bv = cz
	bw = cy
	bx = cA
	by = cB
	bz = cC
bn:
	cD = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h2 {
		aD = cD
		aE = bw
		aF = bx
		aG = by
		aH = bz
		goto i
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = h3
	if h3 != 0 {
		aD = cD
		aE = bw
		aF = bx
		aG = by
		aH = bz
		goto i
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aD = cD
	aE = bw
	aF = bx
	aG = by
	aH = bz
i:
	h4 = m.G1
	Fn5180(m, h4+68039, aH, h4+3137)
	a = m.M
	cE = aD
	aI = aE
	cF = b
	cG = 0
	cH = aF
	cI = aG
W:
	if aI == 0 {
		goto G
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h5 {
		goto G
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h6
	if h6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
G:
	aJ = cE
	aK = cI
	Q = cF
	aL = cG
	aM = cH
X:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+124))
	if bA == 0 {
		goto H
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < h7 {
		goto H
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = h8
	if h8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
H:
	if aK == 0 {
		goto I
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h9 {
		goto I
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ia
	if ia != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
I:
	if aM == 0 {
		goto J
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ib {
		goto J
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ic
	if ic != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	if aJ == 0 {
		goto K
	}
	id = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < id {
		goto K
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ie
	if ie != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+80))
	if bB == 0 {
		goto L
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ig {
		goto L
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ih
	if ih != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
L:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if bC == 0 {
		bb = Q
		bc = aL
		goto o
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ii {
		bb = Q
		bc = aL
		goto o
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ij
	if ij != 0 {
		bb = Q
		bc = aL
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	bb = Q
	bc = aL
	goto o
Y:
	cP = (2 - l2) & 3
	if cP == 0 {
		bM = l2
		goto bo
	}
	bK = l2
	bL = b + 80 + l2<<2
	cQ = cP
bp:
	iy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if iy == 0 {
		ba = bK
		goto h
	}
	cR = bK + 1
	cS = cQ + -1
	if cS != 0 {
		bK = cR
		bL = bL + 4
		cQ = cS
		goto bp
	}
	bM = cR
bo:
	if uint32(l2+1) < 3 {
		goto p
	}
	au = bM
	av = b + 80 + bM<<2
bq:
	iz = *(*int32)(unsafe.Add(a, uint32(av)))
	if iz == 0 {
		ba = au
		goto h
	}
	iA = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if iA != 0 {
		goto br
	}
	ba = au + 1
	goto h
bc:
	iw = m.G1
	ix = Fn5221(m, l3, cK, b+104, b+80, l2, bd, iw+68107)
	a = m.M
	if ix < 0 {
		goto m
	}
	goto Y
U:
	if l2 != 2 {
		goto be
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cN + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cO + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	goto p
V:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cM {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cM + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	ir = m.G1
	is = Fn5221(m, l3, cK, b+104, b+80, l2, bd, ir+68107)
	a = m.M
	if is < 0 {
		goto m
	}
	if 1 < uint32(l2) {
		goto p
	}
	goto Y
bd:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cL {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cL + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	goto V
br:
	iB = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if iB == 0 {
		goto bf
	}
	iC = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if iC == 0 {
		goto bg
	}
	cT = au + 4
	if cT != 2 {
		au = cT
		av = av + 16
		goto bq
	}
	goto p
bi:
	iH = m.Env.PyObject_GetItem(m, c, cW)
	a = m.M
	p = iH
	goto bj
bm:
	aD = 0
	aE = cy
	aF = cA
	aG = cB
	aH = cC
	goto i
bk:
	iI = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[67])))
	iJ = m.G5
	if aN != iJ {
		goto bw
	}
	iK = m.G5
	if p != iK {
		goto q
	}
	aO = 1
r:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		goto Z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c3
	if c3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if aO == 0 {
		goto aa
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iU = m.G16
	iV = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[68])))
	if c4 == iU {
		goto bx
	}
	iW = m.G35
	if c4 != iW {
		goto by
	}
bx:
	iX = Fn5234(m, c, c5)
	a = m.M
	R = iX
bz:
	if R != 0 {
		goto bA
	}
	c6 = 0
	e = c6
	f = z
	g = c6
	h = 262
	goto a
b:
	hY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hY {
		e = j
		f = z
		g = k
		h = l
		goto a
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hZ
	if hZ != 0 {
		e = j
		f = z
		g = k
		h = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = j
	f = z
	g = k
	h = l
	goto a
e:
	if aq == 0 {
		e = ar
		f = z
		g = as
		h = at
		goto a
	}
	i = aq
	j = ar
	k = as
	l = at
	goto b
j:
	cx = 0
	hW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hW {
		aq = an
		ar = cx
		as = ao
		at = ap
		goto e
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hX
	if hX != 0 {
		aq = an
		ar = cx
		as = ao
		at = ap
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aq = an
	ar = cx
	as = ao
	at = ap
	goto e
M:
	hV = 0
	am = cv
	an = hV
	ao = hV
	ap = cw
	goto j
bB:
	iT = m.Env.PyUnicode_Equal(m, p, aN)
	a = m.M
	aO = base.B2i32(iT != 0)
	goto r
q:
	cY = 261
	G = m.Env.PyObject_RichCompare(m, p, aN, int32(2))
	a = m.M
	if G == 0 {
		cv = p
		cw = cY
		goto M
	}
	iO = m.G18
	if G == iO {
		goto ab
	}
	iP = m.G17
	if G == iP {
		goto ab
	}
	iQ = m.G5
	if G != iQ {
		goto bC
	}
ab:
	iR = m.G18
	bO = base.B2i32(G == iR)
bD:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto ac
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c0
	if c0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	c1 = 0
	if c1 <= bO {
		aO = bO
		goto r
	}
	am = p
	an = 0
	ao = c1
	ap = cY
	goto j
bw:
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iL = m.G10
	if bN == iL {
		goto q
	}
	iM = m.G26
	if bN != iM {
		goto bE
	}
	if p != aN {
		goto q
	}
	aO = 1
	goto r
bE:
	iN = m.G27
	if bN != iN {
		goto q
	}
	if p != aN {
		goto bB
	}
	aO = 1
	goto r
bC:
	iS = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	bO = iS
	goto bD
ad:
	hU = 0
	aD = hR
	aE = hU
	aF = hS
	aG = hU
	aH = hT
	goto i
s:
	hR = bs
	hS = 0
	hT = bt
	goto ad
f:
	hQ = 0
	e = aB
	f = hQ
	g = hQ
	h = aC
	goto a
aa:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jc = m.G16
	jd = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[66])))
	if dx == jc {
		goto bF
	}
	je = m.G35
	if dx != je {
		goto bG
	}
bF:
	jf = Fn5234(m, c, dy)
	a = m.M
	q = jf
bH:
	if q != 0 {
		goto bI
	}
	dz = 0
	e = dz
	f = z
	g = dz
	h = 265
	goto a
by:
	iY = m.Env.PyObject_GetItem(m, c, c5)
	a = m.M
	R = iY
	goto bz
bA:
	iZ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[69])))
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if c8 == 0 {
		goto bJ
	}
	i1 = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, d, c7)
	a = m.M
	Y = i1
bK:
	c9 = 262
	if Y == 0 {
		cv = R
		cw = c9
		goto M
	}
	da = 0
	db = m.Env.PySequence_Contains(m, Y, R)
	a = m.M
	if db < da {
		am = R
		an = Y
		ao = da
		ap = c9
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	de = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < de {
		goto af
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = df
	if df != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	if db != 0 {
		goto aa
	}
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[70])))
	H = Fn5173(m, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	if H != 0 {
		goto bL
	}
	dt = 0
bM:
	bs = dt
	bt = 263
	goto s
bJ:
	i2 = m.Env.PyObject_GetAttr(m, d, c7)
	a = m.M
	Y = i2
	goto bK
bN:
	Fn5231(m, aQ)
	a = m.M
	bS = 0
	bT = 263
	du = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < du {
		aB = bS
		aC = bT
		goto f
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dv
	if dv != 0 {
		aB = bS
		aC = bT
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	dw = 0
	e = bS
	f = dw
	g = dw
	h = bT
	goto a
bL:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i5 = m.G16
	i6 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[68])))
	if dg == i5 {
		goto bO
	}
	i7 = m.G35
	if dg != i7 {
		goto bP
	}
bO:
	i8 = Fn5234(m, c, dh)
	a = m.M
	aw = i8
bQ:
	if aw != 0 {
		goto bR
	}
	bP = 0
	e = bP
	f = bP
	g = bP
	h = 263
	goto a
bP:
	i9 = m.Env.PyObject_GetItem(m, c, dh)
	a = m.M
	aw = i9
	goto bQ
bR:
	ja = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jb = m.G12
	if ja == jb {
		goto bS
	}
	bR = 0
	aP = H
	dm = b + 108
	dn = -2147483647
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	aQ = Fn5183(m, aP, dm, dn)
	a = m.M
	Fn5164(m, bR)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ag:
	dq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ah:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ds
	if aQ != 0 {
		goto bN
	}
	dt = ds
	goto bM
bS:
	bf = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < di {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = di + 1
bU:
	dj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dj {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dj + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	dk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dk {
		goto ai
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dl
	if dl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ai:
	bR = bQ
	aP = bf
	dm = b + 104
	dn = 2
	goto bT
bG:
	jg = m.Env.PyObject_GetItem(m, c, dy)
	a = m.M
	q = jg
	goto bH
bI:
	jh = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[71])))
	ji = m.G5
	if aR != ji {
		goto bW
	}
	jj = m.G5
	if q != jj {
		goto t
	}
	aS = 1
u:
	dE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dE {
		goto aj
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	if aS == 0 {
		goto bX
	}
	jt = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[72])))
	ju = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ju)+76))
	if dH == 0 {
		goto bY
	}
	jv = m.G18
	jw = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, d, dG, jv)
	a = m.M
	dI = jw
bZ:
	bW = 0
	if bW <= dI {
		ct = bW
		goto N
	}
	dJ = 0
	e = bW
	f = dJ
	g = dJ
	h = 266
	goto a
v:
	hP = 0
	i = bq
	j = hP
	k = hP
	l = br
	goto b
b0:
	js = m.Env.PyUnicode_Equal(m, q, aR)
	a = m.M
	aS = base.B2i32(js != 0)
	goto u
t:
	dA = 265
	I = m.Env.PyObject_RichCompare(m, q, aR, int32(2))
	a = m.M
	if I == 0 {
		bq = q
		br = dA
		goto v
	}
	jn = m.G18
	if I == jn {
		goto ak
	}
	jo = m.G17
	if I == jo {
		goto ak
	}
	jp = m.G5
	if I != jp {
		goto b1
	}
ak:
	jq = m.G18
	bV = base.B2i32(I == jq)
b2:
	dB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	dD = 0
	if dD <= bV {
		aS = bV
		goto u
	}
	i = q
	j = dD
	k = 0
	l = dA
	goto b
bW:
	bU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jk = m.G10
	if bU == jk {
		goto t
	}
	jl = m.G26
	if bU != jl {
		goto b3
	}
	if q != aR {
		goto t
	}
	aS = 1
	goto u
b3:
	jm = m.G27
	if bU != jm {
		goto t
	}
	if q != aR {
		goto b0
	}
	aS = 1
	goto u
b1:
	jr = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	bV = jr
	goto b2
am:
	cu = 0
	e = cu
	f = cu
	g = cu
	h = hO
	goto a
c:
	hK = 0
	hL = m.G5
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	if hM <= 1073741823 {
		goto b4
	}
	cE = x
	aI = w
	cF = b
	cG = hL
	cH = y
	cI = hK
	goto W
N:
	hJ = 0
	w = hJ
	x = ct
	y = hJ
	goto c
bX:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jz = m.G16
	jA = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[66])))
	if dK == jz {
		goto b5
	}
	jB = m.G35
	if dK != jB {
		goto b6
	}
b5:
	jC = Fn5234(m, c, dL)
	a = m.M
	r = jC
b7:
	if r != 0 {
		goto b8
	}
	dM = 0
	e = dM
	f = z
	g = dM
	h = 267
	goto a
bY:
	jx = m.G18
	jy = m.Env.PyObject_SetAttr(m, d, dG, jx)
	a = m.M
	dI = jy
	goto bZ
b6:
	jD = m.Env.PyObject_GetItem(m, c, dL)
	a = m.M
	r = jD
	goto b7
b8:
	jE = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[69])))
	jF = m.G5
	if aT != jF {
		goto b9
	}
	jG = m.G5
	if r != jG {
		goto w
	}
	aU = 1
x:
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dR {
		goto an
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dS
	if dS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	if aU == 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dT + 1
cb:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jQ = m.G16
	jR = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[73])))
	if dU == jQ {
		goto cc
	}
	jS = m.G35
	if dU != jS {
		goto cd
	}
cc:
	jT = Fn5234(m, c, dV)
	a = m.M
	ax = jT
ce:
	dW = 268
	if ax != 0 {
		goto cf
	}
	dX = 0
	e = dX
	f = z
	g = dX
	h = dW
	goto a
cg:
	jP = m.Env.PyUnicode_Equal(m, r, aT)
	a = m.M
	aU = base.B2i32(jP != 0)
	goto x
w:
	dN = 267
	J = m.Env.PyObject_RichCompare(m, r, aT, int32(2))
	a = m.M
	if J == 0 {
		bq = r
		br = dN
		goto v
	}
	jK = m.G18
	if J == jK {
		goto ao
	}
	jL = m.G17
	if J == jL {
		goto ao
	}
	jM = m.G5
	if J != jM {
		goto ch
	}
ao:
	jN = m.G18
	bY = base.B2i32(J == jN)
ci:
	dO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dO {
		goto ap
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dP
	if dP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ap:
	dQ = 0
	if dQ <= bY {
		aU = bY
		goto x
	}
	i = r
	j = dQ
	k = 0
	l = dN
	goto b
b9:
	bX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jH = m.G10
	if bX == jH {
		goto w
	}
	jI = m.G26
	if bX != jI {
		goto cj
	}
	if r != aT {
		goto w
	}
	aU = 1
	goto x
cj:
	jJ = m.G27
	if bX != jJ {
		goto w
	}
	if r != aT {
		goto cg
	}
	aU = 1
	goto x
ch:
	jO = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	bY = jO
	goto ci
aq:
	ct = 0
	goto N
d:
	Fn5164(m, ak)
	a = m.M
	aq = A
	ar = al
	as = a1
	at = 278
	goto e
ar:
	ak = 0
	al = C
	goto d
k:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	w = a6
	x = a8
	y = a9
	goto c
ca:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jX = m.G16
	jY = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[66])))
	if d4 == jX {
		goto ck
	}
	jZ = m.G35
	if d4 != jZ {
		goto cl
	}
ck:
	j0 = Fn5234(m, c, d5)
	a = m.M
	s = j0
cm:
	if s != 0 {
		goto cn
	}
	d6 = 0
	e = d6
	f = z
	g = d6
	h = 269
	goto a
cd:
	jU = m.Env.PyObject_GetItem(m, c, dV)
	a = m.M
	ax = jU
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bg = m.Env.PyObject_VectorcallMethod(m, jW, b+104, int32(-2147483646), int32(0))
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dY {
		goto as
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
	if dZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d0 {
		goto at
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d1
	if d1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	if bg == 0 {
		hO = dW
		goto am
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d2 {
		goto aq
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = d3
	Z = 0
	if d3 == Z {
		a6 = Z
		a7 = bg
		a8 = Z
		a9 = Z
		goto k
	}
	w = Z
	x = Z
	y = Z
	goto c
cl:
	j1 = m.Env.PyObject_GetItem(m, c, d5)
	a = m.M
	s = j1
	goto cm
cn:
	j2 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[75])))
	j3 = m.G5
	if aV != j3 {
		goto co
	}
	j4 = m.G5
	if s != j4 {
		goto y
	}
	aW = 1
z:
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		goto au
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	if aW == 0 {
		goto cp
	}
	ke = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[72])))
	kf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(kf)+76))
	if ee == 0 {
		goto cq
	}
	kg = m.G18
	kh = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, d, ed, kg)
	a = m.M
	ef = kh
cr:
	eg = 0
	if eg <= ef {
		goto cs
	}
	eh = 0
	e = eg
	f = eh
	g = eh
	h = 270
	goto a
ct:
	kd = m.Env.PyUnicode_Equal(m, s, aV)
	a = m.M
	aW = base.B2i32(kd != 0)
	goto z
y:
	d7 = 269
	K = m.Env.PyObject_RichCompare(m, s, aV, int32(2))
	a = m.M
	if K == 0 {
		bq = s
		br = d7
		goto v
	}
	j8 = m.G18
	if K == j8 {
		goto av
	}
	j9 = m.G17
	if K == j9 {
		goto av
	}
	ka = m.G5
	if K != ka {
		goto cu
	}
av:
	kb = m.G18
	b0 = base.B2i32(K == kb)
cv:
	d8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d8 {
		goto aw
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d9
	if d9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	ea = 0
	if ea <= b0 {
		aW = b0
		goto z
	}
	i = s
	j = ea
	k = 0
	l = d7
	goto b
co:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j5 = m.G10
	if bZ == j5 {
		goto y
	}
	j6 = m.G26
	if bZ != j6 {
		goto cw
	}
	if s != aV {
		goto y
	}
	aW = 1
	goto z
cw:
	j7 = m.G27
	if bZ != j7 {
		goto y
	}
	if s != aV {
		goto ct
	}
	aW = 1
	goto z
cu:
	kc = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	b0 = kc
	goto cv
cp:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kr = m.G16
	ks = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[66])))
	if es == kr {
		goto cx
	}
	kt = m.G35
	if es != kt {
		goto cy
	}
cx:
	ku = Fn5234(m, c, et)
	a = m.M
	t = ku
cz:
	if t != 0 {
		goto cA
	}
	eu = 0
	e = eu
	f = z
	g = eu
	h = 272
	goto a
cq:
	ki = m.G18
	kj = m.Env.PyObject_SetAttr(m, d, ed, ki)
	a = m.M
	ef = kj
	goto cr
cs:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ei + 1
cB:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kk = m.G16
	kl = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[73])))
	if ej == kk {
		goto cC
	}
	km = m.G35
	if ej != km {
		goto cD
	}
cC:
	kn = Fn5234(m, c, ek)
	a = m.M
	aa = kn
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	if aa != 0 {
		goto cF
	}
	b1 = 0
	bv = d
	bw = b1
	bx = b1
	by = b1
	bz = 271
	goto bn
cD:
	ko = m.Env.PyObject_GetItem(m, c, ek)
	a = m.M
	aa = ko
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bh = m.Env.PyObject_VectorcallMethod(m, kq, b+104, int32(-2147483646), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		goto ax
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	en = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < en {
		goto ay
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ep
	if bh == 0 {
		bs = ep
		bt = 271
		goto s
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eq {
		goto aq
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = er
	ab = 0
	if er == ab {
		a6 = ab
		a7 = bh
		a8 = ab
		a9 = ab
		goto k
	}
	w = ab
	x = ab
	y = ab
	goto c
cy:
	kv = m.Env.PyObject_GetItem(m, c, et)
	a = m.M
	t = kv
	goto cz
cA:
	kw = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[76])))
	kx = m.G5
	if aX != kx {
		goto cG
	}
	ky = m.G5
	if t != ky {
		goto A
	}
	aY = 1
B:
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ez {
		goto az
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eA
	if eA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
az:
	if aY == 0 {
		goto cH
	}
	kI = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[77])))
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(kJ)+76))
	if eC == 0 {
		goto cI
	}
	kK = m.G18
	kL = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, d, eB, kK)
	a = m.M
	eD = kL
cJ:
	eE = 0
	if eE <= eD {
		goto cK
	}
	eF = 0
	e = eE
	f = eF
	g = eF
	h = 273
	goto a
cL:
	kH = m.Env.PyUnicode_Equal(m, t, aX)
	a = m.M
	aY = base.B2i32(kH != 0)
	goto B
A:
	ev = 272
	L = m.Env.PyObject_RichCompare(m, t, aX, int32(2))
	a = m.M
	if L == 0 {
		bq = t
		br = ev
		goto v
	}
	kC = m.G18
	if L == kC {
		goto aA
	}
	kD = m.G17
	if L == kD {
		goto aA
	}
	kE = m.G5
	if L != kE {
		goto cM
	}
aA:
	kF = m.G18
	b3 = base.B2i32(L == kF)
cN:
	ew = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ew {
		goto aB
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ex
	if ex != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aB:
	ey = 0
	if ey <= b3 {
		aY = b3
		goto B
	}
	i = t
	j = ey
	k = 0
	l = ev
	goto b
cG:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kz = m.G10
	if b2 == kz {
		goto A
	}
	kA = m.G26
	if b2 != kA {
		goto cO
	}
	if t != aX {
		goto A
	}
	aY = 1
	goto B
cO:
	kB = m.G27
	if b2 != kB {
		goto A
	}
	if t != aX {
		goto cL
	}
	aY = 1
	goto B
cM:
	kG = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	b3 = kG
	goto cN
cH:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kS = m.G16
	kT = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[66])))
	if eX == kS {
		goto cP
	}
	kU = m.G35
	if eX != kU {
		goto cQ
	}
cP:
	kV = Fn5234(m, c, eY)
	a = m.M
	ac = kV
cR:
	if ac != 0 {
		goto cS
	}
	eZ = 0
	e = eZ
	f = z
	g = eZ
	h = 276
	goto a
cI:
	kM = m.G18
	kN = m.Env.PyObject_SetAttr(m, d, eB, kM)
	a = m.M
	eD = kN
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eG + 1
cT:
	eH = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eI = 0
	u = m.Env.PyObject_VectorcallMethod(m, kP, b+104, int32(-2147483646), eI)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eJ {
		goto aC
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
	if eK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if u == 0 {
		bs = eI
		bt = 274
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aZ < 1073741824 {
		goto cU
	}
	eL = m.G5
	if u == eL {
		eM = 0
		w = eM
		x = eL
		y = eM
		goto c
	}
aD:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eR + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	eS = 0
	bi = m.Env.PyObject_VectorcallMethod(m, kR, b+104, int32(-2147483646), eS)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eT {
		goto aE
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eU
	if eU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if bi != 0 {
		goto cW
	}
	hR = u
	hS = eS
	hT = 275
	goto ad
cU:
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ + 1
	if aZ == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	eN = m.G5
	if u != eN {
		goto aD
	}
	eO = 0
	w = eO
	x = eN
	y = eO
	goto c
aF:
	eP = m.G5
	if u != eP {
		goto aD
	}
	eQ = 0
	w = eQ
	x = eP
	y = eQ
	goto c
cW:
	eV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eV {
		ct = u
		goto N
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eW
	a0 = 0
	if eW == a0 {
		a6 = a0
		a7 = bi
		a8 = u
		a9 = a0
		goto k
	}
	w = a0
	x = u
	y = a0
	goto c
cQ:
	kW = m.Env.PyObject_GetItem(m, c, eY)
	a = m.M
	ac = kW
	goto cR
cS:
	e0 = 0
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[79])))
	e1 = Fn5242(m, ac, kY)
	a = m.M
	if !(e0 <= e1) {
		i = ac
		j = e0
		k = 0
		l = 276
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aG:
	if e1 == 0 {
		goto cX
	}
	a1 = 0
	A = m.Env.PyList_New(m, a1)
	a = m.M
	if A == a1 {
		ak = a1
		al = a1
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kZ = m.G16
	k0 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[80])))
	if e4 == kZ {
		goto cY
	}
	k1 = m.G35
	if e4 != k1 {
		goto cZ
	}
cY:
	k2 = Fn5234(m, c, e5)
	a = m.M
	ad = k2
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	b4 = 0
	if ad == b4 {
		ak = b4
		al = b4
		goto d
	}
	b5 = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[81])))
	C = Fn5243(m, ad, k5)
	a = m.M
	if C == b5 {
		ak = b5
		al = b5
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e6 {
		goto aH
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e7
	if e7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aH:
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k6 = m.G14
	if e8 == k6 {
		goto c1
	}
	k7 = m.G13
	if e8 != k7 {
		goto c2
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	e9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e9 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = e9 + 1
c3:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fa
	b7 = fa
c4:
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto aI
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	ae = 0
c5:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b7 != 0 {
		goto c6
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	la = m.G14
	fe = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if k9 != la {
		goto c7
	}
	if fe <= ay {
		goto C
	}
	lb = *(*int32)(unsafe.Add(a, uint32(S)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(lb+ay<<2)))
	ff = *(*int32)(unsafe.Add(a, uint32(b8)))
	if ff < 1073741824 {
		ca = b8
		fh = ff
		goto aJ
	}
	cb = b8
	cc = ay
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cc + 1
	D = cb
c8:
	if ae == 0 {
		goto O
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fx {
		goto O
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fy
	if fy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	lm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(lm)+87)))
	if ln&4 == 0 {
		goto c9
	}
	fz = 0
	fA = Fn5241(m, D, fz, fz)
	a = m.M
	if fA != 0 {
		T = fA
		goto P
	}
	ak = D
	al = 0
	goto d
cX:
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lq = m.G16
	lr = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[66])))
	if fE == lq {
		goto da
	}
	ls = m.G35
	if fE != ls {
		goto db
	}
da:
	lt = Fn5234(m, c, fF)
	a = m.M
	n = lt
dc:
	if n != 0 {
		goto dd
	}
	ch = 0
	e = ch
	f = ch
	g = ch
	h = 280
	goto a
cZ:
	k3 = m.Env.PyObject_GetItem(m, c, e5)
	a = m.M
	ad = k3
	goto c0
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -1
	b6 = m.Env.PyObject_GetIter(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b6
	if b6 == 0 {
		goto ar
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(k8)+112))
	if fb == 0 {
		goto ar
	}
	b7 = fb
	goto c4
C:
	fk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fk {
		goto aL
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fl
	if fl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aL:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fm
	Fn5164(m, ae)
	a = m.M
	lg = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[82])))
	lh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(lh)+72))
	if fo == fm {
		goto de
	}
	li = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, d, fn)
	a = m.M
	B = li
df:
	if B == 0 {
		goto aM
	}
	fp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fp {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fp + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	bj = m.Env.PyObject_VectorcallMethod(m, ll, b+104, int32(-2147483646), int32(0))
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(B)))
	if fq < 1073741824 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
Q:
	if bj == 0 {
		goto aM
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fu <= 1073741823 {
		goto di
	}
	fv = 0
	w = A
	x = fv
	y = fv
	goto c
c6:
	fi = m.T0[b7].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if fi != 0 {
		D = fi
		goto c8
	}
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto C
	}
	ld = m.G25
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = Fn5237(m, fj, le)
	a = m.M
	if lf != 0 {
		goto dj
	}
	ak = ae
	al = 0
	goto d
aJ:
	*(*int32)(unsafe.Add(a, uint32(ca))) = fh + 1
	lc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cb = ca
	cc = lc
	goto aK
c7:
	if fe <= ay {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(S+ay<<2+16)))
	fg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fg {
		cb = b9
		cc = ay
		goto aK
	}
	ca = b9
	fh = fg
	goto aJ
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
de:
	lj = m.Env.PyObject_GetAttr(m, d, fn)
	a = m.M
	B = lj
	goto df
aM:
	ce = 0
	cy = A
	cz = ce
	cA = ce
	cB = ce
	cC = 279
	goto bl
dh:
	cd = fq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cd
	if cd == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fs = cd
dl:
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ft
	if ft != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto Q
dk:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fr {
		goto Q
	}
	fs = fr
	goto dl
di:
	fw = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fw
	a2 = 0
	if fw == a2 {
		a6 = A
		a7 = bj
		a8 = a2
		a9 = a2
		goto k
	}
	w = A
	x = a2
	y = a2
	goto c
P:
	lo = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lo <= cf {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cf + 1
	lp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(lp+cf<<2))) = T
	bk = 0
R:
	if bk == 0 {
		ae = D
		goto c5
	}
	ak = D
	al = T
	goto d
c9:
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fB {
		T = D
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fB + 1
	T = D
	goto P
dm:
	cg = m.Env.PyList_Append(m, A, T)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fC {
		bk = cg
		goto R
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fD
	if fD != 0 {
		bk = cg
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	bk = cg
	goto R
db:
	lu = m.Env.PyObject_GetItem(m, c, fF)
	a = m.M
	n = lu
	goto dc
dd:
	fG = 0
	af = 280
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[84])))
	fH = Fn5244(m, n, lw)
	a = m.M
	if !(fG <= fH) {
		i = n
		j = fG
		k = 0
		l = af
		goto b
	}
	if fH == 0 {
		goto g
	}
	fI = 0
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[85])))
	fJ = Fn5244(m, n, ly)
	a = m.M
	if fI <= fJ {
		goto dn
	}
	i = n
	j = fI
	k = 0
	l = af
	goto b
l:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mn = m.G16
	mo = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[66])))
	if gJ == mn {
		goto do
	}
	mp = m.G35
	if gJ != mp {
		goto dp
	}
do:
	mq = Fn5234(m, c, gK)
	a = m.M
	ah = mq
dq:
	if ah != 0 {
		goto dr
	}
	gT = 0
ds:
	gU = 0
	e = gT
	f = gU
	g = gU
	h = 298
	goto a
dt:
	lL = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[86])))
	lM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if fZ == 0 {
		goto du
	}
	lN = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, U, fY)
	a = m.M
	N = lN
dv:
	f0 = 288
	if N == 0 {
		hO = f0
		goto am
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f1 {
		goto aN
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f2
	if f2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aN:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f3
	lP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lQ = m.G12
	if lP == lQ {
		goto dw
	}
	a3 = N
	f8 = b + 108
	ck = f3
	f9 = -2147483647
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	E = Fn5183(m, a3, f8, f9)
	a = m.M
	Fn5164(m, ck)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ga {
		goto aO
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gb
	if gb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aO:
	cl = 0
	if E == cl {
		aB = cl
		aC = f0
		goto f
	}
	lR = m.G18
	if E == lR {
		goto aP
	}
	lS = m.G17
	if E == lS {
		goto aP
	}
	lT = m.G5
	if E != lT {
		goto dy
	}
aP:
	lU = m.G18
	ge = base.B2i32(E == lU)
dz:
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		goto aQ
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gg
	if gg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	if ge != 0 {
		goto l
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lV = m.G16
	lW = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[66])))
	if gh == lV {
		goto dA
	}
	lX = m.G35
	if gh != lX {
		goto dB
	}
dA:
	lY = Fn5234(m, c, gi)
	a = m.M
	V = lY
dC:
	if V != 0 {
		goto dD
	}
	gj = 0
	e = cl
	f = gj
	g = gj
	h = 290
	goto a
g:
	fW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fW {
		goto l
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fX
	if fX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto l
dn:
	if fJ == 0 {
		goto g
	}
	fK = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[87])))
	fL = Fn5244(m, n, lA)
	a = m.M
	if !(fK <= fL) {
		i = n
		j = fK
		k = 0
		l = af
		goto b
	}
	if fL == 0 {
		goto g
	}
	fM = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[88])))
	fN = Fn5244(m, n, lC)
	a = m.M
	if !(fM <= fN) {
		i = n
		j = fM
		k = 0
		l = af
		goto b
	}
	if fN == 0 {
		goto g
	}
	fO = 0
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[89])))
	fP = Fn5244(m, n, lE)
	a = m.M
	if !(fO <= fP) {
		i = n
		j = fO
		k = 0
		l = af
		goto b
	}
	if fP == 0 {
		goto g
	}
	fQ = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[90])))
	fR = Fn5244(m, n, lG)
	a = m.M
	if !(fQ <= fR) {
		i = n
		j = fQ
		k = 0
		l = af
		goto b
	}
	if fR == 0 {
		goto g
	}
	fS = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[67])))
	fT = Fn5244(m, n, lI)
	a = m.M
	if !(fS <= fT) {
		i = n
		j = fS
		k = 0
		l = af
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fU {
		goto aR
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fV
	if fV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aR:
	if fT == 0 {
		goto l
	}
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[91])))
	U = Fn5173(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	if U != 0 {
		goto dt
	}
	bs = 0
	bt = 288
	goto s
du:
	lO = m.Env.PyObject_GetAttr(m, U, fY)
	a = m.M
	N = lO
	goto dv
dw:
	ci = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < f4 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = f4 + 1
dE:
	f5 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < f5 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = f5 + 1
dF:
	f6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f6 {
		goto aS
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f7
	if f7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	a3 = ci
	f8 = b + 104
	ck = cj
	f9 = 2
	goto dx
dy:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if gc <= gd {
		ge = gd
		goto dz
	}
	aq = E
	ar = 0
	as = gc
	at = 288
	goto e
dB:
	lZ = m.Env.PyObject_GetItem(m, c, gi)
	a = m.M
	V = lZ
	goto dC
dD:
	l4 = m.G1
	gk = 0
	gl = 290
	bl = m.Env.PyObject_Repr(m, V)
	a = m.M
	if bl == 0 {
		i = V
		j = gk
		k = 0
		l = gl
		goto b
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[92])))
	l6 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	l7 = m.G27
	if l6 == l7 {
		W = bl
		goto aT
	}
	gm = Fn5222(m, bl, l5)
	a = m.M
	if gm != 0 {
		W = gm
		goto aT
	}
	i = V
	j = gk
	k = 0
	l = gl
	goto b
aT:
	gn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gn {
		goto aU
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gp
	if gp != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aU:
	gq = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	ma = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gr = ma + 65
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(W)+16))
	gt = gs<<25>>31 + int32(uint32(gs)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gt
	gu = Fn5259(m, b+104, 3, gr, gt)
	a = m.M
	if gu == 0 {
		cv = W
		cw = 290
		goto M
	}
	gv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gv {
		goto aV
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gw
	if gw != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gu
	gx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mb = m.G16
	mc = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[66])))
	if gx == mb {
		goto dG
	}
	md = m.G35
	if gx != md {
		goto dH
	}
dG:
	me = Fn5234(m, c, gy)
	a = m.M
	ag = me
dI:
	if ag != 0 {
		goto dJ
	}
	cm = 0
	e = cm
	f = cm
	g = cm
	h = 291
	goto a
dH:
	mf = m.Env.PyObject_GetItem(m, c, gy)
	a = m.M
	ag = mf
	goto dI
dJ:
	gz = 0
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[95])))
	gA = Fn5242(m, ag, mh)
	a = m.M
	if !(gz <= gA) {
		i = ag
		j = gz
		k = 0
		l = 291
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gB {
		goto aW
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gC
	if gC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	if gA == 0 {
		goto D
	}
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[96])))
	gD = Fn5260(m, b+124, mj)
	a = m.M
	if gD != 0 {
		goto dK
	}
	cn = 0
	e = cn
	f = cn
	g = cn
	h = 292
	goto a
D:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	mk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mk
	bm = 296
	ml = m.G15
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	a4 = Fn5183(m, mm, b+96, -2147483647)
	a = m.M
	if a4 == az {
		aB = az
		aC = bm
		goto f
	}
	Fn5231(m, a4)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gG {
		aB = az
		aC = bm
		goto f
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gH
	if gH != 0 {
		aB = az
		aC = bm
		goto f
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	gI = 0
	e = az
	f = gI
	g = gI
	h = bm
	goto a
dK:
	co = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gE {
		goto D
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = gF
	if gF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto D
dp:
	mr = m.Env.PyObject_GetItem(m, c, gK)
	a = m.M
	ah = mr
	goto dq
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hw {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hw + 1
dL:
	m2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = m2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	m3 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[97])))
	if aj == 0 {
		goto dM
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hx {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = hx + 1
dN:
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[98])))
	aA = m.Env.PyObject_VectorcallMethod(m, m5, b+104, int32(-2147483646), aj)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto aY
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hA {
		goto aZ
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hB
	if hB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aZ:
	if aA != 0 {
		goto dO
	}
dM:
	cs = 0
	e = cs
	f = cs
	g = cs
	h = 306
	goto a
dP:
	mw = m.G18
	if F == mw {
		goto a0
	}
	mx = m.G17
	if F == mx {
		goto a0
	}
	my = m.G5
	if F != my {
		goto dQ
	}
a0:
	mz = m.G18
	gX = base.B2i32(F == mz)
dR:
	gY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gY {
		goto a1
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gZ
	if gZ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a1:
	if gX == 0 {
		goto aX
	}
	g0 = 0
	o = m.Env.PyList_New(m, g0)
	a = m.M
	if o != 0 {
		goto dS
	}
	g1 = 0
	e = g0
	f = g1
	g = g1
	h = 301
	goto a
dr:
	gL = 0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[87])))
	gM = Fn5242(m, ah, mt)
	a = m.M
	if !(gL <= gM) {
		i = ah
		j = gL
		k = 0
		l = 298
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gN {
		goto a2
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gO
	if gO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a2:
	if gM == 0 {
		goto aX
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gP {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gP + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	gQ = 0
	F = m.Env.PyObject_VectorcallMethod(m, mv, b+104, int32(-2147483646), gQ)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gR {
		goto a3
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gS
	if gS != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	if F != 0 {
		goto dP
	}
	gT = gQ
	goto ds
dQ:
	gV = 0
	gW = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if gV <= gW {
		gX = gW
		goto dR
	}
	aq = F
	ar = 0
	as = gV
	at = 298
	goto e
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mA = m.G16
	mB = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[80])))
	if g2 == mA {
		goto dU
	}
	mC = m.G35
	if g2 != mC {
		goto dV
	}
dU:
	mD = Fn5234(m, c, g3)
	a = m.M
	X = mD
dW:
	cp = 0
	cq = 301
	if X != 0 {
		goto dX
	}
	i = o
	j = 0
	k = cp
	l = cq
	goto b
dV:
	mE = m.Env.PyObject_GetItem(m, c, g3)
	a = m.M
	X = mE
	goto dW
dX:
	mF = m.G5
	if X == mF {
		g4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = g4 + 22916
		mG = m.G4
		mH = *(*int32)(unsafe.Add(a, uint32(mG)))
		mI = m.Env.PyErr_Format(m, mH, g4+124562, b)
		a = m.M
		mJ = m.G5
		i = o
		j = mJ
		k = cp
		l = cq
		goto b
	}
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[100])))
	ai = Fn5261(m, X, mL, b+92, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	if ai == 0 {
		i = o
		j = X
		k = cp
		l = cq
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g5 {
		goto a4
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g6
	if g6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g7
	mM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = g7
S:
	mO = Fn5262(m, ai, mN, b+116, b+120, mM)
	a = m.M
	switch mO + 1 {
	case 0:
		hv = O
		goto a5
	case 1:
		goto dY
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto T
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g8 {
		goto T
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g9
	if g9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	mP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(mP)+87)))
	if mQ&17 != 0 {
		O = P
		goto S
	}
	mR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if mR <= cr {
		goto dZ
	}
	ha = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ha {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ha + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cr + 1
	mS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(mS+cr<<2))) = P
	O = P
	goto S
a5:
	Fn5164(m, hv)
	a = m.M
	am = ai
	an = o
	ao = 0
	ap = 301
	goto j
d1:
	hv = P
	goto a5
dZ:
	m1 = m.Env.PyList_Append(m, o, P)
	a = m.M
	if m1 == 0 {
		O = P
		goto S
	}
	goto d1
dY:
	hb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hb {
		goto a6
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hc
	if hc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a6:
	Fn5164(m, O)
	a = m.M
	mT = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[82])))
	mU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	he = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if he == 0 {
		goto d2
	}
	mV = m.T0[he].(func(*base.Module, int32, int32) int32)(m, d, hd)
	a = m.M
	v = mV
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	if v != 0 {
		goto d4
	}
	hn = 0
d5:
	ho = 0
	aD = hn
	aE = ho
	aF = ho
	aG = o
	aH = 303
	goto i
d2:
	mW = m.Env.PyObject_GetAttr(m, d, hd)
	a = m.M
	v = mW
	goto d3
d6:
	hp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hp {
		goto a7
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hq
	if hq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a7:
	hr = 0
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if ht <= 1073741823 {
		goto d7
	}
	aJ = 0
	aK = o
	Q = b
	aL = hs
	aM = hr
	goto X
d4:
	hf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hf {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = hf + 1
d8:
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[81])))
	a5 = Fn5243(m, o, mY)
	a = m.M
	if a5 == 0 {
		am = v
		an = 0
		ao = o
		ap = 303
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	bn = m.Env.PyObject_VectorcallMethod(m, m0, b+104, int32(-2147483646), int32(0))
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hg {
		goto a8
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hh
	if hh != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a8:
	hi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hi {
		goto a9
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hj
	if hj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a9:
	hk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hk {
		goto ba
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hl
	if hl != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ba:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hm
	if bn != 0 {
		goto d6
	}
	hn = hm
	goto d5
d7:
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	aJ = 0
	aK = o
	Q = b
	aL = hu
	aM = hr
	goto X
dO:
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hC {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hC + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	hD = 0
	bo = m.Env.PyObject_VectorcallMethod(m, m7, b+104, int32(-2147483645), hD)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hE {
		goto bb
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hF
	if hF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	if bo == 0 {
		e = hD
		f = aA
		g = 0
		h = 307
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if !(hG <= 1073741823) {
		hH = 0
		w = hH
		x = hH
		y = aA
		goto c
	}
	hI = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hI
	bp = 0
	if hI != 0 {
		w = bp
		x = bp
		y = aA
		goto c
	}
	a6 = bp
	a7 = bo
	a8 = bp
	a9 = aA
	goto k
b4:
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(hN))) = hM + 1
	cE = x
	aI = w
	cF = b
	cG = hN
	cH = y
	cI = hK
	goto W
}
func Fn6031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, in, b, cu, bh, cv, by, cw, bz, cx, bA, cy, io, ip, bB, cz int32
	var bC, cA, bD, cB, bi, iq, ir, is, it, iu, cC, cD, bE, bF, iv, bG int32
	var bH, aE, aF, iw, ix, iy, iz, cE, n, l, cF, cG, d, cH, iA, bI int32
	var iB, aN, cI, cJ, iC, iD, iE, cK, O, iF, cL, iG, cM, iH, iI, P int32
	var cN, cO, iJ, iK, bJ, bK, cP, cQ, cR, cS, cT, aO, aG, cU, E, cV int32
	var cW, cX, cY, aP, bL, iL, iM, iN, iO, cZ, c0, c1, c2, c3, c4, iP int32
	var bM, iQ, aQ, c5, c6, iR, iS, iT, c7, Q, iU, c8, iV, c9, iW, iX int32
	var R, da, db, dc, iY, iZ, bN, bO, dd, de, df, dg, dh, aR, aH, di int32
	var F, dj, dk, dl, dm, i0, i1, i2, i3, dn, do, dp, dq, dr, ds, i4 int32
	var bP, i5, aS, dt, du, i6, i7, i8, dv, S, i9, dw, ja, dx, jb, jc int32
	var T, dy, dz, dA, jd, je, bQ, bR, dB, dC, dD, dE, dF, aT, aI, dG int32
	var dH, dI, dJ, dK, dL, dM, jf, dN, jg, bS, jh, aU, dO, dP, ji, jj int32
	var jk, dQ, U, jl, dR, jm, dS, jn, jo, q, dT, dU, dV, dW, jp, jq int32
	var aV, jr, js, o, dX, dY, dZ, d0, d1, d2, bT, d3, d4, jt, ju, jv int32
	var jw, d5, d6, jx, bU, d7, d8, d9, ea, eb, jy, ec, jz, ed, ee, c int32
	var e, am, ab, jA, bV, an, jB, ef, bW, eg, bX, eh, jC, aW, aX, aY int32
	var jD, ei, jE, ej, jF, jG, w, ek, jH, jI, r, el, bY, em, en, eo int32
	var jJ, ep, jK, jL, aZ, a0, eq, er, bZ, b0, es, et, bj, ac, bk, ao int32
	var eu, ev, ew, ex, ey, b1, jM, b2, ez, ad, G, jN, eA, jO, jP, jQ int32
	var jR, jS, eB, b3, eC, b4, b5, eD, eE, b6, eF, jT, a1, eG, jU, b7 int32
	var eH, eI, bl, eJ, eK, jV, jW, f, eL, jX, b8, jY, a2, eM, eN, jZ int32
	var j0, j1, j2, j3, eO, eP, j4, j5, eQ, eR, eS, eT, V, j6, eU, j7 int32
	var eV, j8, j9, W, ka, eW, eX, kb, kc, b9, ca, eY, eZ, e0, e1, e2 int32
	var aJ, a3, e3, H, e4, e5, e6, e7, kd, ke, kf, kg, kh, e8, ki, e9 int32
	var fa, fb, fc, kj, kk, fd, fe, ff, fg, kl, km, kn, fh, ae, ko, kp int32
	var cb, cc, fi, fj, fk, fl, fm, cd, a4, fn, I, fo, fp, kq, kr, ks int32
	var kt, ku, fq, kv, fr, fs, ft, fu, kw, kx, ky, fv, fw, fx, fy, kz int32
	var kA, kB, af, kC, fz, kD, fA, kE, kF, X, kG, fB, fC, kH, kI, ce int32
	var cf, fD, fE, fF, fG, fH, cg, a5, fI, J, fJ, fK, kJ, fL, kK, kL int32
	var kM, kN, fM, kO, fN, fO, fP, kP, kQ, kR, aK, fQ, kS, fR, fS, fT int32
	var kT, kU, fU, fV, fW, fX, kV, kW, kX, ag, kY, fY, kZ, fZ, k0, k1 int32
	var Y, k2, f0, f1, k3, k4, ch, ci, f2, f3, f4, f5, f6, cj, a6, f7 int32
	var K, f8, f9, k5, k6, k7, k8, k9, ga, la, gb, gc, gd, ge, lb, lc int32
	var ld, gf, gg, gh, gi, le, lf, lg, ah, lh, gj, li, gk, lj, lk, Z int32
	var ll, gl, gm, lm, ln, ck, cl, gn, gp, gq, gr, gs, cm, a7, gt, L int32
	var gu, gv, lo, lp, lq, lr, ls, gw, lt, gx, gy, gz, gA, lu, gB, lv int32
	var gC, lw, lx, aL, ly, lz, lA, gD, gE, gF, gG, gH, gI, lB, lC, lD int32
	var ai, lE, gJ, lF, gK, lG, lH, ap, lI, gL, gM, gN, gO, lJ, gP, gQ int32
	var gR, lK, lL, gS, gT, gU, gV, lM, lN, lO, aM, gW, lP, gX, gY, gZ int32
	var lQ, lR, g0, g1, g2, g3, lS, lT, lU, aj, lV, g4, lW, g5, lX, lY int32
	var aa, lZ, g6, g7, l4, l5, cn, co, g8, g9, ha, hb, cp, hc, a8, hd int32
	var N, he, hf, l6, l7, l8, l9, ma, hg, hh, mb, hi, hj, hk, hl, mc int32
	var md, me, hm, hn, ho, hp, mf, hq, mg, hr, mh, mi, x, mj, mk, ml int32
	var mm, mn, hs, ht, mo, hu, hv, hw, bm, mp, mq, hx, hy, hz, hA, mr int32
	var ms, hB, hC, hD, hE, cq, cr, mt, hF, cs, hG, hH, hI, hJ, hK, hL int32
	var aq, ar, as, at, au, av, ak, hM, hN, aw, ax, ay, az, aA, aB, hO int32
	var hP, hQ, hR, y, z, A, B, C, D, hS, hT, hU, hV, hW, a9, ba int32
	var bb, bc, bd, be, hX, hY, hZ, g, h, i, j, k, h0, s, t, u int32
	var v, p, h1, h2, bn, bo, bp, bq, h3, h4, al, aC, aD, h5, h6, h7 int32
	var h8, br, h9, ia, bs, ib, ic, bt, id, ie, bf, bu, mu, mv, mw, bv int32
	var ig, ih, bw, ii, ij, bx, ik, il, im, bg int32
	var mx, my int64
	_, _ = is, mw
	ct = 0
	in = m.G0
	b = in - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cu = m.G1
	mx = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = my
	if l3 == ct {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto g
	}
	if bh == 0 {
		goto E
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto bg
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto bh
	default:
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 61528
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi + 27538
	iq = m.G15
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, bi+124398, b)
	a = m.M
h:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bw == 0 {
		goto n
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ii {
		goto n
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ij
	if ij != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
n:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bx == 0 {
		goto o
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ik {
		goto o
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = il
	if il != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
o:
	im = m.G1
	Fn5680(m, im+61477, 1183, im+3791)
	a = m.M
	bg = 0
i:
	m.G0 = b + 96
	return bg
g:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bv == 0 {
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ig {
		goto h
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ih
	if ih != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu + 61528
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu + 27538
	mu = m.G15
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_Format(m, mv, bu+124398, b+32)
	a = m.M
	goto g
bj:
	bf = aF + 2
	goto d
bk:
	bf = aF + 3
	goto d
bl:
	bf = l2 + bF
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cF + 1
bm:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cG + 1
bn:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cH = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[104])))
	bI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[105])))
	iB = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, iA, bI, iB)
	a = m.M
	if aN == 0 {
		goto bo
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cI {
		O = aN
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cI + 1
	O = aN
H:
	iF = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[106])))
	iG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if cM == 0 {
		goto bp
	}
	iH = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, O, cL)
	a = m.M
	P = iH
bq:
	if P != 0 {
		goto br
	}
	hU = O
	hV = 0
	hW = 1196
bs:
	a9 = hU
	ba = l
	bb = hV
	bc = n
	bd = 0
	be = hW
I:
	hX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hX {
		g = ba
		h = bb
		i = bc
		j = bd
		k = be
		goto a
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hY
	if hY != 0 {
		g = ba
		h = bb
		i = bc
		j = bd
		k = be
		goto a
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	g = ba
	h = bb
	i = bc
	j = bd
	k = be
a:
	h0 = m.G1
	Fn5680(m, h0+61477, k, h0+3791)
	a = m.M
	s = 0
	t = g
	u = h
	v = i
	p = j
b:
	if p == 0 {
		goto p
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < h1 {
		goto p
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = h2
	if h2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if u == 0 {
		al = s
		aC = t
		aD = v
		goto k
	}
	bn = s
	bo = t
	bp = u
	bq = v
bt:
	h3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < h3 {
		al = bn
		aC = bo
		aD = bq
		goto k
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = h4
	if h4 != 0 {
		al = bn
		aC = bo
		aD = bq
		goto k
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	al = bn
	aC = bo
	aD = bq
k:
	h5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h5 {
		goto J
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h6
	if h6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	h7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < h7 {
		goto K
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = h8
	if h8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if br == 0 {
		goto q
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h9 {
		goto q
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ia
	if ia != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bs == 0 {
		goto r
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ib {
		goto r
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ic
	if ic != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
r:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt == 0 {
		bg = al
		goto i
	}
	id = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < id {
		bg = al
		goto i
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ie
	if ie != 0 {
		bg = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	bg = al
	goto i
L:
	cC = 3
	cD = l2 & cC
	if cD == cC {
		bH = l2
		goto bu
	}
	bE = b + 80 + l2<<2
	bF = 0
bv:
	iv = *(*int32)(unsafe.Add(a, uint32(bE)))
	if iv == 0 {
		goto bl
	}
	bG = bF + 1
	if cD^bG != 3 {
		bE = bE + 4
		bF = bG
		goto bv
	}
	bH = l2 + bG
bu:
	if uint32(l2) < 3 {
		goto j
	}
	aE = b + 80 + bH<<2
	aF = bH
bw:
	iw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if iw == 0 {
		bf = aF
		goto d
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if ix != 0 {
		goto bx
	}
	bf = aF + 1
	goto d
bg:
	it = m.G1
	iu = Fn5882(m, l3, cv, b+64, b+80, l2, bh, it+61528)
	a = m.M
	if iu < 0 {
		goto g
	}
	goto L
E:
	if l2 != 3 {
		goto bi
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cz {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cz + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cA {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cA + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cB {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cB + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	goto j
F:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cy {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cy + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	io = m.G1
	ip = Fn5882(m, l3, cv, b+64, b+80, l2, bh, io+61528)
	a = m.M
	if ip < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto L
G:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cx {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cx + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	goto F
bh:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cw {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cw + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	goto G
bx:
	iy = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	if iy == 0 {
		goto bj
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if iz == 0 {
		goto bk
	}
	cE = aF + 4
	if cE != 3 {
		aE = aE + 16
		aF = cE
		goto bw
	}
	goto j
s:
	hZ = 0
	g = l
	h = hZ
	i = n
	j = hZ
	k = 1196
	goto a
bo:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bE
	}
	iC = m.G22
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, cJ, iD)
	a = m.M
	if iE == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cK = Fn5683(m, bI)
	a = m.M
	if cK == 0 {
		goto s
	}
	O = cK
	goto H
bp:
	iI = m.Env.PyObject_GetAttr(m, O, cL)
	a = m.M
	P = iI
	goto bq
br:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto M
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	iJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iK = m.G12
	if iJ == iK {
		goto bF
	}
	cT = b + 68
	aO = P
	aG = 0
	cU = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	E = Fn5667(m, aO, cT, cU)
	a = m.M
	if aG == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	cX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	aP = 0
	bL = 1196
	if E != 0 {
		goto bH
	}
	g = l
	h = aP
	i = n
	j = 0
	k = bL
	goto a
bF:
	bJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cP + 1
bI:
	cQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cQ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cQ + 1
bJ:
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		goto O
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	cT = b + 64
	aO = bJ
	aG = bK
	cU = 2
	goto bG
bH:
	iL = m.G18
	if E == iL {
		goto P
	}
	iM = m.G17
	if E == iM {
		goto P
	}
	iN = m.G5
	if E != iN {
		goto bK
	}
P:
	iO = m.G18
	c1 = base.B2i32(E == iO)
bL:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto Q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c3
	if c3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if c1 != 0 {
		goto R
	}
	c4 = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[104])))
	bM = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[105])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iP, bM, iQ)
	a = m.M
	if aQ == 0 {
		goto bM
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c5 {
		Q = aQ
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c5 + 1
	Q = aQ
S:
	iU = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[107])))
	iV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if c9 == 0 {
		goto bN
	}
	iW = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, Q, c8)
	a = m.M
	R = iW
bO:
	if R != 0 {
		goto bP
	}
	da = 0
	hG = l
	hH = da
	hI = n
	hJ = da
	hK = 1196
	hL = Q
bQ:
	aq = 0
	ar = hG
	as = hH
	at = hI
	au = hJ
	av = hK
	ak = hL
e:
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto T
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hN
	if hN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
T:
	if aq == 0 {
		g = ar
		h = as
		i = at
		j = au
		k = av
		goto a
	}
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = au
	aB = av
l:
	hO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hO {
		g = ax
		h = ay
		i = az
		j = aA
		k = aB
		goto a
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hP
	if hP != 0 {
		g = ax
		h = ay
		i = az
		j = aA
		k = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	g = ax
	h = ay
	i = az
	j = aA
	k = aB
	goto a
c:
	hS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hS {
		g = z
		h = A
		i = B
		j = C
		k = D
		goto a
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hT
	if hT != 0 {
		g = z
		h = A
		i = B
		j = C
		k = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
	h = A
	i = B
	j = C
	k = D
	goto a
U:
	y = hQ
	z = l
	A = 0
	B = n
	C = hR
	D = 1196
	goto c
bK:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if c0 < cZ {
		hQ = E
		hR = cZ
		goto U
	}
	c1 = c0
	goto bL
u:
	g = l
	h = cs
	i = n
	j = 0
	k = 1199
	goto a
bR:
	jf = m.G5
	if n != jf {
		goto bS
	}
	c = l
	e = 0
bT:
	am = b + 68
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bV = jA
bU:
	an = *(*int32)(unsafe.Add(a, uint32(bV)))
	if an == 0 {
		goto bV
	}
	jB = m.G5
	if an != jB {
		goto bW
	}
bV:
	ef = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if ef != 0 {
		bV = ef
		goto bU
	}
	bW = 0
	aW = bW
	aX = bW
	aY = bW
bX:
	jD = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[108])))
	jE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if ej == 0 {
		goto bY
	}
	jF = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, d, ei)
	a = m.M
	w = jF
bZ:
	if w == 0 {
		goto V
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ek + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	r = m.Env.PyObject_VectorcallMethod(m, jI, b+64, int32(-2147483646), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < el {
		goto v
	}
	bY = el + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	if bY != 0 {
		en = bY
		goto b1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < em {
		goto v
	}
	en = em
b1:
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eo
	if eo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if r == 0 {
		goto V
	}
	jJ = m.G5
	if r == jJ {
		goto b2
	}
	ep = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ep {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ep + 1
b3:
	jK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jL = m.G12
	if jK == jL {
		goto b4
	}
	bj = -2147483646
	ac = 0
	bk = am
	ao = r
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	eu = Fn5667(m, ao, bk, bj)
	a = m.M
	if ac == 0 {
		goto x
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ev {
		goto x
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ew
	if ew != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	ex = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ex {
		goto W
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ey
	if ey != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	if eu != 0 {
		goto b5
	}
	cq = r
	cr = 1216
X:
	Fn5994(m, ab, aX, aW, aY)
	a = m.M
	mt = m.G5
	g = c
	h = e
	i = mt
	j = cq
	k = cr
	goto a
R:
	ds = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[104])))
	bP = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[110])))
	i5 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, i4, bP, i5)
	a = m.M
	if aS == 0 {
		goto b6
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dt {
		S = aS
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dt + 1
	S = aS
Y:
	i9 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[111])))
	ja = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if dx == 0 {
		goto b7
	}
	jb = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, S, dw)
	a = m.M
	T = jb
b8:
	if T != 0 {
		goto b9
	}
	dy = 0
	aw = S
	ax = l
	ay = dy
	az = n
	aA = dy
	aB = 1199
	goto l
bM:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto Z
	}
	iR = m.G22
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, c6, iS)
	a = m.M
	if iT != 0 {
		goto ca
	}
	g = l
	h = aP
	i = n
	j = 0
	k = bL
	goto a
Z:
	c7 = Fn5683(m, bM)
	a = m.M
	if c7 != 0 {
		Q = c7
		goto S
	}
	g = l
	h = aP
	i = n
	j = 0
	k = bL
	goto a
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bN:
	iX = m.Env.PyObject_GetAttr(m, Q, c8)
	a = m.M
	R = iX
	goto bO
bP:
	db = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < db {
		goto aa
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dc
	if dc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	iY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iZ = m.G12
	if iY == iZ {
		goto cb
	}
	dh = b + 68
	aR = R
	aH = 0
	di = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	F = Fn5667(m, aR, dh, di)
	a = m.M
	if aH == 0 {
		goto y
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dj {
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk
	if dk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	dl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dl {
		goto ab
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dm
	if dm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	if F == 0 {
		goto s
	}
	i0 = m.G18
	if F == i0 {
		goto ac
	}
	i1 = m.G17
	if F == i1 {
		goto ac
	}
	i2 = m.G5
	if F != i2 {
		goto cd
	}
ac:
	i3 = m.G18
	dp = base.B2i32(F == i3)
ce:
	dq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dq {
		goto ad
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dr
	if dr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	if dp == 0 {
		goto bR
	}
	goto R
cb:
	bN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dd {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dd + 1
cf:
	de = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < de {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = de + 1
cg:
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	dh = b + 64
	aR = bN
	aH = bO
	di = 2
	goto cc
cd:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if do < dn {
		hQ = F
		hR = dn
		goto U
	}
	dp = do
	goto ce
b6:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto ch
	}
	i6 = m.G22
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_GivenExceptionMatches(m, du, i7)
	a = m.M
	if i8 == 0 {
		cs = aP
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	dv = Fn5683(m, bP)
	a = m.M
	if dv == 0 {
		cs = aP
		goto u
	}
	S = dv
	goto Y
b7:
	jc = m.Env.PyObject_GetAttr(m, S, dw)
	a = m.M
	T = jc
	goto b8
b9:
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto af
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	jd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	je = m.G12
	if jd == je {
		goto ci
	}
	dF = b + 68
	aT = T
	aI = 0
	dG = -2147483648
cj:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	dI = Fn5667(m, aT, dF, dG)
	a = m.M
	if aI == dH {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
z:
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		goto ag
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dM
	if dM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ag:
	if dI != 0 {
		al = dI
		aC = l
		aD = n
		goto k
	}
	cs = 0
	goto u
ci:
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dB {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dB + 1
ck:
	dC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dC {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dC + 1
cl:
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dD {
		goto ah
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dE
	if dE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	dF = b + 64
	aT = bQ
	aI = bR
	dG = 1
	goto cj
A:
	hF = 0
	g = l
	h = hF
	i = n
	j = hF
	k = 1201
	goto a
B:
	j6 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[112])))
	j7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if eV == 0 {
		goto cm
	}
	j8 = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, V, eU)
	a = m.M
	W = j8
cn:
	ka = m.G5
	if W != 0 {
		goto co
	}
	a9 = V
	ba = c
	bb = e
	bc = ka
	bd = f
	be = 1218
	goto I
cp:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eP + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	eQ = 0
	eR = m.Env.PyObject_VectorcallMethod(m, j5, b+64, int32(-2147483645), eQ)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto ai
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	if eT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if eR != 0 {
		bn = eR
		bo = l
		bp = o
		bq = n
		goto bt
	}
	g = l
	h = o
	i = n
	j = eQ
	k = 1240
	goto a
bS:
	dN = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[104])))
	bS = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[105])))
	jh = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jg, bS, jh)
	a = m.M
	if aU == 0 {
		goto cr
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dO {
		U = aU
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dO + 1
	U = aU
aj:
	jl = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[114])))
	jm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if dS == 0 {
		goto cs
	}
	jn = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, U, dR)
	a = m.M
	q = jn
ct:
	if q != 0 {
		goto cu
	}
	hU = U
	hV = 0
	hW = 1201
	goto bs
cr:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto cv
	}
	ji = m.G22
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, dP, jj)
	a = m.M
	if jk == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	dQ = Fn5683(m, bS)
	a = m.M
	if dQ == 0 {
		goto A
	}
	U = dQ
	goto aj
cs:
	jo = m.Env.PyObject_GetAttr(m, U, dR)
	a = m.M
	q = jo
	goto ct
cu:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dV {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dV + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dW
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[115])))
	aV = Fn5667(m, jq, b+68, -2147483647)
	a = m.M
	if aV == 0 {
		aq = q
		ar = l
		as = 0
		at = n
		au = dW
		av = 1201
		ak = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	o = m.Env.PyObject_VectorcallMethod(m, js, b+64, int32(-2147483646), int32(0))
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dX {
		goto al
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dY
	if dY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	dZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dZ {
		goto am
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d0
	if d0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
am:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	if o == 0 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		d4 = bT
		goto cx
	}
	d3 = bT + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	d4 = d3
cx:
	jt = m.G18
	if o == jt {
		goto ao
	}
	ju = m.G17
	if o == ju {
		goto ao
	}
	jv = m.G5
	if o != jv {
		goto cy
	}
ao:
	jw = m.G18
	bU = d4
	d7 = base.B2i32(o != jw)
cz:
	if 1073741823 < bU {
		goto ap
	}
	d8 = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	if d7 != 0 {
		goto cp
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d9 + 1
cA:
	ea = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	jy = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < ec {
		goto cB
	}
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(jz))) = ec + 1
cB:
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ed {
		goto ar
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ee
	if ee != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ar:
	c = o
	e = o
	goto bT
cy:
	d5 = 0
	d6 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if !(d5 <= d6) {
		y = o
		z = l
		A = o
		B = n
		C = d5
		D = 1201
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(o)))
	bU = jx
	d7 = base.B2i32(d6 == 0)
	goto cz
bW:
	eg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eg {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eg + 1
cC:
	bX = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eh {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eh + 1
cD:
	jC = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	aW = an
	aX = bX
	aY = jC
	goto bX
bY:
	jG = m.Env.PyObject_GetAttr(m, d, ei)
	a = m.M
	w = jG
	goto bZ
as:
	eL = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[104])))
	b8 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[105])))
	jY = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jX, b8, jY)
	a = m.M
	if a2 == 0 {
		goto cE
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eM {
		V = a2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eM + 1
	V = a2
	goto B
b2:
	Fn5630(m, aX)
	a = m.M
	Fn5630(m, aW)
	a = m.M
	Fn5630(m, aY)
	a = m.M
	jW = m.G5
	f = jW
	goto as
b5:
	Fn5994(m, ab, aX, aW, aY)
	a = m.M
	jV = m.G5
	s = eu
	t = c
	u = e
	v = jV
	p = r
	goto b
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	jM = m.G15
	b2 = 0
	ez = 1211
	if b1 == b2 {
		cq = b2
		cr = ez
		goto X
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(jM)))
	if ad != G {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = 0
	bl = b1
cG:
	eJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eJ {
		goto C
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eK
	if eK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
C:
	Fn5994(m, ab, aX, aW, aY)
	a = m.M
	f = 0
	goto as
b4:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eq {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eq + 1
cH:
	er = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < er {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = er + 1
cI:
	bZ = 3
	b0 = b + 64
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		bj = bZ
		ac = a0
		bk = b0
		ao = aZ
		goto w
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		bj = bZ
		ac = a0
		bk = b0
		ao = aZ
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bj = bZ
	ac = a0
	bk = b0
	ao = aZ
	goto w
cF:
	jN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jN)+84))
	if eA&67108864 == 0 {
		goto cJ
	}
	jO = Fn5989(m, ad, G)
	a = m.M
	b7 = jO
at:
	if b7 == 0 {
		cq = b2
		cr = ez
		goto X
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = eI
	if eH == eI {
		goto C
	}
	bl = eH
	goto cG
cJ:
	jP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if -1 < jQ {
		goto m
	}
	if -1 < eA {
		goto m
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if jR&1073741824 == 0 {
		goto m
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if jS&64 == 0 {
		goto m
	}
	eB = 1
	if ad == G {
		a1 = eB
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if b3 == 0 {
		goto cK
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if 1 <= eC {
		goto cL
	}
	eG = 0
cM:
	b7 = eG
	goto at
m:
	jU = m.Env.PyErr_GivenExceptionMatches(m, ad, G)
	a = m.M
	b7 = jU
	goto at
f:
	eG = a1
	goto cM
cK:
	b6 = ad
cN:
	if b6 == 0 {
		goto cO
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b6)+128))
	if eF != G {
		b6 = eF
		goto cN
	}
	a1 = eB
	goto f
cL:
	b4 = b3 + 16
	b5 = eC + -1
cP:
	eD = *(*int32)(unsafe.Add(a, uint32(b4)))
	eE = base.B2i32(eD == G)
	if eD == G {
		a1 = eE
		goto f
	}
	if b5 != 0 {
		b4 = b4 + 4
		b5 = b5 + -1
		goto cP
	}
	a1 = eE
	goto f
cO:
	jT = m.G24
	a1 = base.B2i32(G == jT)
	goto f
cE:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto au
	}
	jZ = m.G22
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.G5
	j2 = m.Env.PyErr_GivenExceptionMatches(m, eN, j0)
	a = m.M
	if j2 != 0 {
		goto cQ
	}
	g = c
	h = e
	i = j1
	j = f
	k = 1218
	goto a
au:
	j3 = m.G5
	eO = Fn5683(m, b8)
	a = m.M
	if eO != 0 {
		V = eO
		goto B
	}
	g = c
	h = e
	i = j3
	j = f
	k = 1218
	goto a
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cm:
	j9 = m.Env.PyObject_GetAttr(m, V, eU)
	a = m.M
	W = j9
	goto cn
co:
	eW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eW {
		goto av
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eX
	if eX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	kb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kc = m.G12
	if kb == kc {
		goto cR
	}
	e2 = -2147483647
	aJ = 0
	a3 = W
	e3 = am
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	H = Fn5667(m, a3, e3, e2)
	a = m.M
	if aJ == 0 {
		goto D
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e4 {
		goto D
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e5
	if e5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e6 {
		goto aw
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e7
	if e7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	kd = m.G5
	if H != 0 {
		goto cT
	}
	g = c
	h = e
	i = kd
	j = f
	k = 1218
	goto a
cR:
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eY {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eY + 1
cU:
	eZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eZ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eZ + 1
cV:
	e0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e0 {
		goto ax
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e1
	if e1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ax:
	e2 = 2
	aJ = ca
	a3 = b9
	e3 = b + 64
	goto cS
cT:
	ke = m.G18
	if H == ke {
		goto ay
	}
	kf = m.G17
	if H == kf {
		goto ay
	}
	kg = m.G5
	if H != kg {
		goto cW
	}
ay:
	kh = m.G18
	e9 = base.B2i32(H == kh)
cX:
	fa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fa {
		goto az
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fb
	if fb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	if e9 == 0 {
		goto cY
	}
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fc {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fc + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fd = m.Env.PyObject_VectorcallMethod(m, kk, b+64, int32(-2147483646), int32(0))
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fe {
		goto aA
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ff
	if ff != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	fg = m.G5
	if fd != 0 {
		s = fd
		t = c
		u = e
		v = fg
		p = f
		goto b
	}
	g = c
	h = e
	i = fg
	j = f
	k = 1219
	goto a
cW:
	e8 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	ki = m.G5
	if 0 <= e8 {
		e9 = e8
		goto cX
	}
	y = H
	z = c
	A = e
	B = ki
	C = f
	D = 1218
	goto c
cY:
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[117])))
	kn = m.G5
	fh = 1220
	ae = Fn5661(m, km)
	a = m.M
	if ae == 0 {
		g = c
		h = e
		i = kn
		j = f
		k = fh
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kp = m.G12
	if ko == kp {
		goto c0
	}
	fm = -2147483647
	cd = 0
	a4 = ae
	fn = am
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	I = Fn5667(m, a4, fn, fm)
	a = m.M
	Fn5630(m, cd)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fo {
		goto aB
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fp
	if fp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aB:
	kq = m.G5
	if I == 0 {
		g = c
		h = e
		i = kq
		j = f
		k = fh
		goto a
	}
	kr = m.G18
	if I == kr {
		goto aC
	}
	ks = m.G17
	if I == ks {
		goto aC
	}
	kt = m.G5
	if I != kt {
		goto c2
	}
aC:
	ku = m.G18
	fr = base.B2i32(I == ku)
c3:
	fs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fs {
		goto aD
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ft
	if ft != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	if fr == 0 {
		goto c4
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fu + 1
c5:
	kw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fv = m.Env.PyObject_VectorcallMethod(m, ky, b+64, int32(-2147483645), int32(0))
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fw {
		goto aE
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fx
	if fx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	fy = m.G5
	if fv != 0 {
		s = fv
		t = c
		u = e
		v = fy
		p = f
		goto b
	}
	g = c
	h = e
	i = fy
	j = f
	k = 1221
	goto a
c0:
	cb = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fi {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fi + 1
c6:
	fj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fj {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fj + 1
c7:
	fk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fk {
		goto aF
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fl
	if fl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	fm = 2
	cd = cc
	a4 = cb
	fn = b + 64
	goto c1
c2:
	fq = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	kv = m.G5
	if 0 <= fq {
		fr = fq
		goto c3
	}
	y = I
	z = c
	A = e
	B = kv
	C = f
	D = 1220
	goto c
c4:
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[119])))
	kB = m.G5
	af = Fn5661(m, kA)
	a = m.M
	if af == 0 {
		g = c
		h = e
		i = kB
		j = f
		k = 1222
		goto a
	}
	kC = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[120])))
	kD = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if fA == 0 {
		goto c8
	}
	kE = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, af, fz)
	a = m.M
	X = kE
c9:
	kG = m.G5
	if X != 0 {
		goto da
	}
	hG = c
	hH = e
	hI = kG
	hJ = f
	hK = 1222
	hL = af
	goto bQ
c8:
	kF = m.Env.PyObject_GetAttr(m, af, fz)
	a = m.M
	X = kF
	goto c9
da:
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto aG
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fC
	if fC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aG:
	kH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kI = m.G12
	if kH == kI {
		goto db
	}
	fH = -2147483647
	cg = 0
	a5 = X
	fI = am
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cg
	J = Fn5667(m, a5, fI, fH)
	a = m.M
	Fn5630(m, cg)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fJ {
		goto aH
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fK
	if fK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aH:
	kJ = m.G5
	fL = 1222
	if J == 0 {
		g = c
		h = e
		i = kJ
		j = f
		k = fL
		goto a
	}
	kK = m.G18
	if J == kK {
		goto aI
	}
	kL = m.G17
	if J == kL {
		goto aI
	}
	kM = m.G5
	if J != kM {
		goto dd
	}
aI:
	kN = m.G18
	fN = base.B2i32(J == kN)
de:
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto aJ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	if fN == 0 {
		goto aK
	}
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[121])))
	kR = m.G5
	aK = Fn5661(m, kQ)
	a = m.M
	if aK == 0 {
		g = c
		h = e
		i = kR
		j = f
		k = fL
		goto a
	}
	fQ = m.Env.PyObject_IsSubclass(m, c, aK)
	a = m.M
	kS = m.G5
	if fQ != -1 {
		goto df
	}
	y = aK
	z = c
	A = e
	B = kS
	C = f
	D = 1222
	goto c
db:
	ce = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fD {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fD + 1
dg:
	fE = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fE {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fE + 1
dh:
	fF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fF {
		goto aL
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fG
	if fG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aL:
	fH = 2
	cg = cf
	a5 = ce
	fI = b + 64
	goto dc
dd:
	fM = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	kO = m.G5
	if 0 <= fM {
		fN = fM
		goto de
	}
	y = J
	z = c
	A = e
	B = kO
	C = f
	D = 1222
	goto c
aK:
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[122])))
	kX = m.G5
	ag = Fn5661(m, kW)
	a = m.M
	if ag != 0 {
		goto di
	}
	g = c
	h = e
	i = kX
	j = f
	k = 1226
	goto a
df:
	fR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fR {
		goto aM
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fS
	if fS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aM:
	if fQ == 0 {
		goto aK
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fT {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fT + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fU = m.Env.PyObject_VectorcallMethod(m, kU, b+64, int32(-2147483646), int32(0))
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fV {
		goto aN
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fW
	if fW != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aN:
	fX = m.G5
	if fU != 0 {
		s = fU
		t = c
		u = e
		v = fX
		p = f
		goto b
	}
	g = c
	h = e
	i = fX
	j = f
	k = 1225
	goto a
di:
	kY = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[124])))
	kZ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if fZ == 0 {
		goto dk
	}
	k0 = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, ag, fY)
	a = m.M
	Y = k0
dl:
	k2 = m.G5
	if Y != 0 {
		goto dm
	}
	aw = ag
	ax = c
	ay = e
	az = k2
	aA = f
	aB = 1226
	goto l
dk:
	k1 = m.Env.PyObject_GetAttr(m, ag, fY)
	a = m.M
	Y = k1
	goto dl
dm:
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aO:
	k3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k4 = m.G12
	if k3 == k4 {
		goto dn
	}
	f6 = -2147483647
	cj = 0
	a6 = Y
	f7 = am
do:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	K = Fn5667(m, a6, f7, f6)
	a = m.M
	Fn5630(m, cj)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f8 {
		goto aP
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f9
	if f9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aP:
	k5 = m.G5
	if K != 0 {
		goto dp
	}
	g = c
	h = e
	i = k5
	j = f
	k = 1226
	goto a
dn:
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < f2 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = f2 + 1
dq:
	f3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < f3 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = f3 + 1
dr:
	f4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f4 {
		goto aQ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f5
	if f5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aQ:
	f6 = 2
	cj = ci
	a6 = ch
	f7 = b + 64
	goto do
dp:
	k6 = m.G18
	if K == k6 {
		goto aR
	}
	k7 = m.G17
	if K == k7 {
		goto aR
	}
	k8 = m.G5
	if K != k8 {
		goto ds
	}
aR:
	k9 = m.G18
	gb = base.B2i32(K == k9)
dt:
	gc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gc {
		goto aS
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gd
	if gd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	if gb == 0 {
		goto du
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ge {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ge + 1
dv:
	lb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gf = m.Env.PyObject_VectorcallMethod(m, ld, b+64, int32(-2147483645), int32(0))
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gg {
		goto aT
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gh
	if gh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	gi = m.G5
	if gf != 0 {
		s = gf
		t = c
		u = e
		v = gi
		p = f
		goto b
	}
	g = c
	h = e
	i = gi
	j = f
	k = 1227
	goto a
ds:
	ga = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	la = m.G5
	if 0 <= ga {
		gb = ga
		goto dt
	}
	y = K
	z = c
	A = e
	B = la
	C = f
	D = 1226
	goto c
du:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[105])))
	lg = m.G5
	ah = Fn5661(m, lf)
	a = m.M
	if ah == 0 {
		g = c
		h = e
		i = lg
		j = f
		k = 1228
		goto a
	}
	lh = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[126])))
	li = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if gk == 0 {
		goto dw
	}
	lj = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, ah, gj)
	a = m.M
	Z = lj
dx:
	ll = m.G5
	if Z != 0 {
		goto dy
	}
	a9 = ah
	ba = c
	bb = e
	bc = ll
	bd = f
	be = 1228
	goto I
dw:
	lk = m.Env.PyObject_GetAttr(m, ah, gj)
	a = m.M
	Z = lk
	goto dx
dy:
	gl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gl {
		goto aU
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gm
	if gm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	lm = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ln = m.G12
	if lm == ln {
		goto dz
	}
	gs = -2147483647
	cm = 0
	a7 = Z
	gt = am
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	L = Fn5667(m, a7, gt, gs)
	a = m.M
	Fn5630(m, cm)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gu {
		goto aV
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gv
	if gv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aV:
	lo = m.G5
	if L != 0 {
		goto dB
	}
	g = c
	h = e
	i = lo
	j = f
	k = 1228
	goto a
dz:
	ck = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gn {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gn + 1
dC:
	gp = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gp {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gp + 1
dD:
	gq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gq {
		goto aW
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gr
	if gr != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aW:
	gs = 2
	cm = cl
	a7 = ck
	gt = b + 64
	goto dA
dB:
	lp = m.G18
	if L == lp {
		goto aX
	}
	lq = m.G17
	if L == lq {
		goto aX
	}
	lr = m.G5
	if L != lr {
		goto dE
	}
aX:
	ls = m.G18
	gx = base.B2i32(L == ls)
dF:
	gy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gy {
		goto aY
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gz
	if gz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aY:
	if gx == 0 {
		goto dG
	}
	gA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gA {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gA + 1
dH:
	lu = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[127])))
	lv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if gC == 0 {
		goto dI
	}
	lw = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, c, gB)
	a = m.M
	aL = lw
dJ:
	ly = m.G5
	if aL != 0 {
		goto dK
	}
	aw = d
	ax = c
	ay = e
	az = ly
	aA = f
	aB = 1229
	goto l
dE:
	gw = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	lt = m.G5
	if 0 <= gw {
		gx = gw
		goto dF
	}
	y = L
	z = c
	A = e
	B = lt
	C = f
	D = 1228
	goto c
dG:
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[128])))
	lD = m.G5
	ai = Fn5661(m, lC)
	a = m.M
	if ai != 0 {
		goto dL
	}
	g = c
	h = e
	i = lD
	j = f
	k = 1230
	goto a
dI:
	lx = m.Env.PyObject_GetAttr(m, c, gB)
	a = m.M
	aL = lx
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gD = m.Env.PyObject_VectorcallMethod(m, lA, b+64, int32(-2147483646), int32(0))
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gE {
		goto aZ
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gF
	if gF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aZ:
	gG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gG {
		goto a0
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gH
	if gH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a0:
	gI = m.G5
	if gD != 0 {
		s = gD
		t = c
		u = e
		v = gI
		p = f
		goto b
	}
	g = c
	h = e
	i = gI
	j = f
	k = 1229
	goto a
dL:
	lE = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[130])))
	lF = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if gK == 0 {
		goto dM
	}
	lG = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, ai, gJ)
	a = m.M
	ap = lG
dN:
	lI = m.G5
	if ap != 0 {
		goto dO
	}
	y = ai
	z = c
	A = e
	B = lI
	C = f
	D = 1230
	goto c
dM:
	lH = m.Env.PyObject_GetAttr(m, ai, gJ)
	a = m.M
	ap = lH
	goto dN
dO:
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto a1
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a1:
	gN = m.Env.PyObject_IsInstance(m, c, ap)
	a = m.M
	gO = 0
	lJ = m.G5
	if gN == -1 {
		aq = gO
		ar = c
		as = e
		at = lJ
		au = f
		av = 1230
		ak = ap
		goto e
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gP {
		goto a2
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gQ
	if gQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a2:
	if gN == 0 {
		goto dP
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gR {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gR + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gS = m.Env.PyObject_VectorcallMethod(m, lL, b+64, int32(-2147483646), int32(0))
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gT {
		goto a3
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gU
	if gU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	gV = m.G5
	if gS != 0 {
		s = gS
		t = c
		u = e
		v = gV
		p = f
		goto b
	}
	g = c
	h = e
	i = gV
	j = f
	k = 1231
	goto a
dP:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[132])))
	lO = m.G5
	aM = Fn5661(m, lN)
	a = m.M
	if aM == 0 {
		g = c
		h = e
		i = lO
		j = f
		k = 1232
		goto a
	}
	gW = m.Env.PyObject_IsInstance(m, c, aM)
	a = m.M
	lP = m.G5
	if gW == -1 {
		aq = gO
		ar = c
		as = e
		at = lP
		au = f
		av = 1232
		ak = aM
		goto e
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gX {
		goto a4
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gY
	if gY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a4:
	if gW == 0 {
		goto dR
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gZ {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gZ + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	g0 = m.Env.PyObject_VectorcallMethod(m, lR, b+64, int32(-2147483646), int32(0))
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	g3 = m.G5
	if g0 != 0 {
		s = g0
		t = c
		u = e
		v = g3
		p = f
		goto b
	}
	g = c
	h = e
	i = g3
	j = f
	k = 1233
	goto a
dR:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[134])))
	lU = m.G5
	aj = Fn5661(m, lT)
	a = m.M
	if aj == 0 {
		g = c
		h = e
		i = lU
		j = f
		k = 1236
		goto a
	}
	lV = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[135])))
	lW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if g5 == 0 {
		goto dT
	}
	lX = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, aj, g4)
	a = m.M
	aa = lX
dU:
	lZ = m.G5
	if aa != 0 {
		goto dV
	}
	aw = aj
	ax = c
	ay = e
	az = lZ
	aA = f
	aB = 1236
	goto l
dT:
	lY = m.Env.PyObject_GetAttr(m, aj, g4)
	a = m.M
	aa = lY
	goto dU
dV:
	g6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g6 {
		goto a6
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g7
	if g7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	l4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	l5 = m.G12
	if l4 == l5 {
		goto dW
	}
	cp = 0
	hc = -2147483647
	a8 = aa
	hd = am
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	N = Fn5667(m, a8, hd, hc)
	a = m.M
	Fn5630(m, cp)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < he {
		goto a7
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hf
	if hf != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a7:
	l6 = m.G5
	if N != 0 {
		goto dY
	}
	g = c
	h = e
	i = l6
	j = f
	k = 1236
	goto a
dW:
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < g8 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = g8 + 1
dZ:
	g9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g9 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = g9 + 1
d0:
	ha = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ha {
		goto a8
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hb
	if hb != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a8:
	cp = co
	hc = 2
	a8 = cn
	hd = b + 64
	goto dX
dY:
	l7 = m.G18
	if N == l7 {
		goto a9
	}
	l8 = m.G17
	if N == l8 {
		goto a9
	}
	l9 = m.G5
	if N != l9 {
		goto d1
	}
a9:
	ma = m.G18
	hi = base.B2i32(N == ma)
d2:
	hj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hj {
		goto ba
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hk
	if hk != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ba:
	if hi == 0 {
		goto d3
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hl {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hl + 1
d4:
	mc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hm = m.Env.PyObject_VectorcallMethod(m, me, b+64, int32(-2147483645), int32(0))
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hn {
		goto bb
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ho
	if ho != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	hp = m.G5
	if hm != 0 {
		s = hm
		t = c
		u = e
		v = hp
		p = f
		goto b
	}
	g = c
	h = e
	i = hp
	j = f
	k = 1237
	goto a
d1:
	hg = 0
	hh = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	mb = m.G5
	if hg <= hh {
		hi = hh
		goto d2
	}
	aq = hg
	ar = c
	as = e
	at = mb
	au = f
	av = 1236
	ak = N
	goto e
d3:
	mf = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[137])))
	mg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if hr == 0 {
		goto d5
	}
	mh = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, d, hq)
	a = m.M
	x = mh
d6:
	mj = m.G5
	if x != 0 {
		goto d7
	}
	g = c
	h = e
	i = mj
	j = f
	k = 1242
	goto a
d5:
	mi = m.Env.PyObject_GetAttr(m, d, hq)
	a = m.M
	x = mi
	goto d6
d7:
	mk = m.G18
	if x == mk {
		goto bc
	}
	ml = m.G17
	if x == ml {
		goto bc
	}
	mm = m.G5
	if x != mm {
		goto d8
	}
bc:
	mn = m.G18
	hu = base.B2i32(x == mn)
d9:
	hv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hv {
		goto bd
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hw
	if hw != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bd:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if hu == 0 {
		goto ea
	}
	if 1073741823 < bm {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hx = m.Env.PyObject_VectorcallMethod(m, mq, b+64, int32(-2147483646), int32(0))
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto be
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
be:
	hA = m.G5
	if hx != 0 {
		s = hx
		t = c
		u = e
		v = hA
		p = f
		goto b
	}
	g = c
	h = e
	i = hA
	j = f
	k = 1243
	goto a
d8:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	mo = m.G5
	if hs <= ht {
		hu = ht
		goto d9
	}
	aq = hs
	ar = c
	as = e
	at = mo
	au = f
	av = 1242
	ak = x
	goto e
ea:
	if 1073741823 < bm {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hB = m.Env.PyObject_VectorcallMethod(m, ms, b+64, int32(-2147483646), int32(0))
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hC {
		goto bf
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hD
	if hD != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bf:
	hE = m.G5
	if hB != 0 {
		s = hB
		t = c
		u = e
		v = hE
		p = f
		goto b
	}
	g = c
	h = e
	i = hE
	j = f
	k = 1244
	goto a
}
func Fn6108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dC, jq, b, dD, be, dE, cr, dF, cs, dG, ct, dH, jr, js, cu, dI int32
	var cv, dJ, cw, dK, bf, jt, ju, jv, jw, jx, dL, dM, cx, cy, jy, cz int32
	var cA, aw, ax, jz, jA, jB, jC, dN, ao, i, w, n, dO, jD, jE, jF int32
	var jG, dP, dQ, dR, aM, dS, dT, jH, cB, jI, aN, dU, dV, jJ, jK, jL int32
	var dW, y, jM, jN, bg, cC, dX, dY, dZ, d0, d1, aO, d2, d3, e, bh int32
	var d4, d5, cD, d6, d7, d8, d9, ea, jO, jP, eb, jQ, jR, jS, l, jT int32
	var aP, jU, jV, cE, jW, jX, jY, ec, z, ed, jZ, j0, j1, j2, j3, cF int32
	var ee, ef, eg, j4, aQ, eh, ei, ej, j5, j6, ek, j7, j8, j9, ay, el int32
	var ka, kb, em, az, en, eo, ep, kc, kd, ke, eq, er, es, cG, kf, kg int32
	var et, kh, eu, ki, ev, kj, kk, o, ew, ex, ey, kl, km, ez, bi, eA int32
	var cH, eB, eC, eD, eE, eF, d, c, eG, eH, kn, cI, ko, aR, eI, eJ int32
	var kp, kq, kr, eK, r, ks, eL, kt, eM, ku, kv, bj, cJ, cK, kw, eN int32
	var kx, eO, ky, kz, A, kA, eP, kB, eQ, kC, kD, bk, aS, eR, eS, kE int32
	var kF, bl, cL, eT, eU, eV, eW, aT, eX, eY, eZ, j, bm, e0, e1, cM int32
	var e2, e3, cN, e4, e5, e6, e7, e8, e9, kG, kH, fa, fb, bn, fc, kI int32
	var fd, cO, fe, ff, aU, kJ, kK, kL, kM, cP, fg, fh, fi, kN, kO, kP int32
	var bo, fj, cQ, fk, fl, cR, fm, aV, aW, fn, fo, p, fp, fq, kQ, cS int32
	var bp, cT, fr, kR, kS, fs, ft, f, g, fu, kT, fv, kU, fw, kV, kW int32
	var B, kX, fx, kY, fy, kZ, k0, ap, fz, fA, fB, k1, cU, k2, aX, fC int32
	var fD, k3, k4, k5, fE, aA, fF, fG, fH, fI, k6, fJ, k7, fK, k8, k9 int32
	var C, la, fL, lb, fM, lc, ld, bq, fN, fO, br, bs, le, lf, U, lg int32
	var fP, lh, fQ, li, lj, x, fR, fS, lk, fT, ll, fU, lm, ln, V, lo int32
	var fV, lp, fW, lq, lr, D, ls, fX, lt, fY, lu, lv, aq, fZ, f0, lw int32
	var lx, bt, cV, f1, f2, f3, f4, aY, bu, f5, f6, ly, W, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, bv, lz, cW, lA, lB, lC, gi, h int32
	var gj, gk, lD, cX, lE, aZ, cY, gl, gm, lF, lG, lH, gn, bw, lI, bx int32
	var a0, gp, gq, gr, gs, gt, lJ, lK, gu, cZ, gv, gw, k, lL, gx, lM int32
	var gy, lN, lO, E, c0, c1, lP, gz, lQ, gA, lR, lS, ar, gB, gC, c2 int32
	var lT, lU, gD, gE, gF, F, gG, lV, lW, X, a1, lX, gH, lY, gI, lZ int32
	var l4, q, gJ, gK, l5, gL, l6, gM, l7, l8, by, l9, gN, ma, gO, mb int32
	var mc, G, gP, md, gQ, me, gR, mf, mg, as, gS, gT, mh, mi, bz, c3 int32
	var gU, gV, gW, gX, gY, gZ, aB, g0, mj, at, g1, mk, ml, c4, g2, g3 int32
	var g4, g5, g6, g7, g8, g9, a2, ha, hb, mm, mn, mo, hc, hd, mp, mq int32
	var mr, he, ms, hf, mt, mu, H, bA, mv, hg, mw, hh, mx, my, au, hi int32
	var hj, c5, mz, mA, hk, hl, hm, hn, ho, hp, hq, bB, mB, mC, aC, c6 int32
	var mD, mE, Y, mF, hr, mG, hs, mH, mI, s, ht, hu, mJ, hv, mK, hw int32
	var mL, mM, Z, mN, hx, mO, hy, mP, mQ, I, mR, hz, mS, hA, mT, mU int32
	var bC, hB, hC, mV, mW, bD, c7, hD, hE, hF, hG, aD, hH, hI, hJ, mX int32
	var a3, hK, aE, mY, hL, hM, c8, hN, hO, c9, hP, hQ, hR, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, mZ, m0, m1, h0, h1, aa, a4, a5, a6, a7, a8 int32
	var h2, da, db, dc, h3, J, K, h4, h5, dd, de, df, dg, dh, di, bE int32
	var m2, bF, m3, m4, m5, m6, m7, h6, av, h7, h8, m8, m9, ab, na, h9 int32
	var nb, ia, nc, nd, L, ib, ic, ne, nf, dj, dk, id, ie, ig, ih, a9 int32
	var ii, dl, ij, ba, ik, il, bb, im, in, io, aF, bG, ip, iq, ng, nh int32
	var ni, nj, nk, nl, aG, ir, nm, nn, no, is, it, dm, iu, iv, iw, ix int32
	var dn, iy, np, iz, iA, nq, nr, ns, do, dp, bH, bI, bJ, aH, aI, aJ int32
	var aK, aL, iB, iC, bK, iD, iE, iF, iG, iH, iI, iJ, bL, bM, bN, bO int32
	var bP, bQ, bR, dq, dr, bS, iK, ac, ad, ae, af, ds, bT, bU, bV, bW int32
	var bX, bY, bZ, dt, du, dv, dw, dx, dy, dz, dA, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, iL, N, O, t, P, Q, R, S, u, ag, T, v int32
	var b9, iM, iN, iO, iP, ca, iQ, iR, iS, iT, cb, iU, iV, iW, iX, iY int32
	var dB, cc, cd, ce, cf, cg, ch, ci, cj, iZ, i0, ah, ai, aj, ak, al int32
	var am, an, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, ck, jd int32
	var je, cl, jf, jg, cm, jh, ji, bc, cn, nt, nu, nv, co, jj, jk, cp int32
	var jl, jm, cq, jn, jo, jp, bd int32
	var nw, nx int64
	_, _, _, _, _ = jv, kM, kP, ns, nv
	dC = 0
	jq = m.G0
	b = jq - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	dD = m.G1
	nw = *(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nx
	if l3 == dC {
		goto T
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto g
	}
	if be == 0 {
		goto T
	}
	dE = l1 + l2<<2
	switch l2 {
	case 0:
		goto bn
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto bo
	default:
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf + 18200
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf + 27538
	jt = m.G15
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_Format(m, ju, bf+124398, b+48)
	a = m.M
h:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cp == 0 {
		goto s
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jl {
		goto s
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jm
	if jm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cq == 0 {
		goto t
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jn {
		goto t
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jo
	if jo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
t:
	jp = m.G1
	Fn5680(m, jp+18149, 2550, jp+3791)
	a = m.M
	bd = 0
i:
	m.G0 = b + 208
	return bd
g:
	co = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if co == 0 {
		goto h
	}
	jj = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jj {
		goto h
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jk
	if jk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cn + 18200
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn + 27538
	nt = m.G15
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_Format(m, nu, cn+124398, b+80)
	a = m.M
	goto g
bq:
	bc = ax + 2
	goto e
br:
	bc = ax + 3
	goto e
bs:
	bc = l2 + cy
	goto e
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dO + 1
bt:
	jD = m.G18
	if ao == jD {
		goto W
	}
	jE = m.G17
	if ao == jE {
		goto W
	}
	jF = m.G5
	if ao != jF {
		goto bu
	}
W:
	jG = m.G18
	dR = base.B2i32(ao == jG)
bv:
	if dR != 0 {
		goto bw
	}
	aM = 0
	aa = w
	a4 = aM
	a5 = aM
	a6 = aM
	a7 = aM
	a8 = aM
k:
	h2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < h2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = h2 + 1
bx:
	ah = aa
	ai = a4
	aj = aa
	ak = a8
	al = a5
	am = a6
	an = a7
l:
	if al == 0 {
		goto u
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i1 {
		goto u
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i2
	if i2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	if ak == 0 {
		goto v
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i3 {
		goto v
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = i4
	if i4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < i5 {
		goto w
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = i6
	if i6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	if am == 0 {
		goto x
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i7 {
		goto x
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i8
	if i8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
x:
	if ai == 0 {
		goto X
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i9 {
		goto X
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ja
	if ja != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
by:
	if ah == 0 {
		goto y
	}
X:
	jb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jb {
		goto y
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jc
	if jc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ck == 0 {
		goto z
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jd {
		goto z
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = je
	if je != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
z:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cl == 0 {
		goto A
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jf {
		goto A
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jg
	if jg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
A:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cm == 0 {
		bd = aj
		goto i
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jh {
		bd = aj
		goto i
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ji
	if ji != 0 {
		bd = aj
		goto i
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	bd = aj
	goto i
Y:
	dL = 3
	dM = l2 & dL
	if dM == dL {
		cA = l2
		goto bz
	}
	cx = b + 112 + l2<<2
	cy = 0
bA:
	jy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if jy == 0 {
		goto bs
	}
	cz = cy + 1
	if dM^cz != 3 {
		cx = cx + 4
		cy = cz
		goto bA
	}
	cA = l2 + cz
bz:
	if uint32(l2) < 3 {
		goto j
	}
	aw = b + 112 + cA<<2
	ax = cA
bB:
	jz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if jz == 0 {
		bc = ax
		goto e
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if jA != 0 {
		goto bC
	}
	bc = ax + 1
	goto e
bn:
	jw = m.G1
	jx = Fn5882(m, l3, dE, b+128, b+112, l2, be, jw+18200)
	a = m.M
	if jx < 0 {
		goto g
	}
	goto Y
T:
	if l2 != 3 {
		goto bp
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dI {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dI + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dJ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dJ + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dK {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dK + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cw
	goto j
U:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	dH = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dH {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dH + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct
	jr = m.G1
	js = Fn5882(m, l3, dE, b+128, b+112, l2, be, jr+18200)
	a = m.M
	if js < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto Y
V:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dG + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	goto U
bo:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dF + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cr
	goto V
bC:
	jB = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if jB == 0 {
		goto bq
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if jC == 0 {
		goto br
	}
	dN = ax + 4
	if dN != 3 {
		aw = aw + 16
		ax = dN
		goto bB
	}
	goto j
Z:
	iZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iZ {
		ah = cc
		ai = cd
		aj = ce
		ak = cf
		al = cg
		am = ch
		an = cj
		goto l
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = i0
	if i0 != 0 {
		ah = cc
		ai = cd
		aj = ce
		ak = cf
		al = cg
		am = ch
		an = cj
		goto l
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	ah = cc
	ai = cd
	aj = ce
	ak = cf
	al = cg
	am = ch
	an = cj
	goto l
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b9 == 0 {
		goto B
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iM {
		goto B
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = iN
	if iN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
B:
	if t == 0 {
		goto C
	}
	iO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iO {
		goto C
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iP
	if iP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ca == 0 {
		goto D
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iQ {
		goto D
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iR
	if iR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
D:
	if v == 0 {
		goto E
	}
	iS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iS {
		goto E
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iT
	if iT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cb == 0 {
		goto F
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iU {
		goto F
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iV
	if iV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
F:
	if u == 0 {
		goto G
	}
	iW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iW {
		goto G
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iX
	if iX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	iY = m.G1
	Fn5680(m, iY+18149, ag, iY+3791)
	a = m.M
	dB = 0
	if S == dB {
		ah = N
		ai = O
		aj = dB
		ak = P
		al = Q
		am = R
		an = T
		goto l
	}
	cc = N
	cd = O
	ce = dB
	cf = P
	cg = Q
	ch = R
	ci = S
	cj = T
	goto Z
m:
	iL = 0
	N = b0
	O = b1
	t = b2
	P = b3
	Q = b4
	R = b5
	S = b6
	u = iL
	ag = b7
	T = b8
	v = iL
	goto b
H:
	b0 = dt
	b1 = du
	b2 = 0
	b3 = dv
	b4 = dw
	b5 = dx
	b6 = dy
	b7 = dz
	b8 = dA
	goto m
n:
	dt = bT
	du = 0
	dv = bU
	dw = bV
	dx = bW
	dy = bX
	dz = bY
	dA = bZ
	goto H
c:
	ds = 0
	bT = ac
	bU = ds
	bV = ad
	bW = ds
	bX = ae
	bY = af
	bZ = ds
	goto n
bu:
	dP = 0
	dQ = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if dP <= dQ {
		dR = dQ
		goto bv
	}
	ac = w
	ad = 0
	ae = dP
	af = 2556
	goto c
aa:
	iK = 0
	ac = w
	ad = iK
	ae = iK
	af = 2557
	goto c
I:
	bS = 0
	bT = dq
	bU = bS
	bV = bS
	bW = cD
	bX = bS
	bY = dr
	bZ = bS
	goto n
o:
	bT = bL
	bU = bR
	bV = bM
	bW = bN
	bX = bO
	bY = bP
	bZ = bQ
	goto n
ab:
	iI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iI {
		goto ac
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iJ
	if iJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ac:
	bL = iC
	bM = iD
	bN = cD
	bO = iE
	bP = iF
	bQ = iG
	bR = iH
	goto o
d:
	iB = 0
	iC = aH
	bK = aI
	iD = aJ
	iE = aK
	iF = aL
	iG = iB
	iH = iB
	goto ab
ad:
	bJ = 0
	cc = e
	cd = bJ
	ce = e
	cf = bJ
	cg = 0
	ch = bJ
	ci = ay
	cj = bJ
	goto Z
ae:
	ac = d
	ad = c
	ae = 0
	af = 2567
	goto c
af:
	bI = 0
	b0 = d
	b1 = bI
	b2 = r
	b3 = bI
	b4 = c
	b5 = bI
	b6 = cK
	b7 = cJ
	b8 = bI
	goto m
J:
	bH = 0
	b0 = d
	b1 = bH
	b2 = bp
	b3 = bH
	b4 = c
	b5 = bH
	b6 = do
	b7 = dp
	b8 = bH
	goto m
ag:
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iw {
		goto ah
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ix
	if ix != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dn
	iy = 2567
	np = Fn5898(m)
	a = m.M
	if np != 0 {
		do = dn
		dp = iy
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iv
	iz = m.G1
	if bp != 0 {
		goto bJ
	}
	iA = 27538
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iz + iA
	nq = m.G9
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, iz+52812, b+32)
	a = m.M
	do = dn
	dp = iy
	goto J
K:
	iu = 0
	bT = d
	bU = g
	bV = c
	bW = iu
	bX = iu
	bY = dm
	bZ = f
	goto n
L:
	dm = 2569
	goto K
ai:
	iC = d
	bK = is
	iD = c
	iE = 0
	iF = it
	iG = f
	iH = g
	goto ab
M:
	Fn5630(m, di)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5630(m, m2)
	a = m.M
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	Fn5630(m, dg)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5630(m, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bF
	Fn5630(m, dh)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5630(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bF
	m5 = m.G11
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = Fn5992(m, br, m6)
	a = m.M
	if m7 == bF {
		ir = bE
		goto bL
	}
	h6 = m.G1
	Fn5680(m, h6+18149, bE, h6+3791)
	a = m.M
	Fn5990(m, br, b+196, b+200, b+204)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+200))
	h7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h7 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = h7 + 1
bM:
	h8 = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[142])))
	ab = Fn5661(m, m9)
	a = m.M
	if ab == h8 {
		aF = h8
		goto f
	}
	na = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[143])))
	nb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if ia == 0 {
		goto bN
	}
	nc = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, ab, h9)
	a = m.M
	L = nc
bO:
	if L != 0 {
		goto bP
	}
	aF = ab
f:
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	Fn5630(m, aF)
	a = m.M
	Fn5993(m, bG, b+168, b+164, b+160)
	a = m.M
	Fn5990(m, bG, b+180, b+176, b+172)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ip {
		goto aj
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iq
	if iq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	ng = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn5994(m, bG, ng, nh, ni)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	nk = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5705(m, bG, nj, nk, nl)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aG
	ir = 2580
bL:
	nm = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	no = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn5994(m, br, nm, nn, no)
	a = m.M
	dm = ir
	goto K
N:
	dg = dd
	dh = de
	di = 0
	bE = df
	goto M
ak:
	h5 = 0
	dd = h5
	de = h5
	df = h4
	goto N
al:
	dd = V
	de = 0
	df = 2577
	goto N
a:
	dt = d
	du = k
	dv = g
	dw = c
	dx = h
	dy = J
	dz = K
	dA = f
	goto H
O:
	h3 = 0
	N = d
	O = k
	t = da
	P = g
	Q = c
	R = h
	S = h3
	u = h3
	ag = db
	T = f
	v = dc
	goto b
am:
	N = d
	O = k
	t = s
	P = g
	Q = c
	R = h
	S = aC
	u = Z
	ag = 2602
	T = f
	v = 0
	goto b
bw:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dS
	dT = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[104])))
	cB = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[144])))
	jI = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jH, cB, jI)
	a = m.M
	if aN == dS {
		goto bQ
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dU {
		y = aN
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dU + 1
	y = aN
an:
	jM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jN = m.G12
	if jM == jN {
		goto bR
	}
	d1 = 0
	aO = y
	d2 = b + 132
	d3 = -2147483647
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d1
	e = Fn5667(m, aO, d2, d3)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bh == 0 {
		goto P
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d4 {
		goto P
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d5
	if d5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
P:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cD
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d6 {
		goto ao
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d7
	if d7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ao:
	if e != 0 {
		goto bT
	}
	dq = w
	dr = 2557
	goto I
bQ:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto bU
	}
	jJ = m.G22
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_GivenExceptionMatches(m, dV, jK)
	a = m.M
	if jL == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dW = Fn5683(m, cB)
	a = m.M
	if dW == 0 {
		goto aa
	}
	y = dW
	goto an
bR:
	bg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bg
	cC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dX {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dX + 1
bV:
	dY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dY {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dY + 1
bW:
	dZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dZ {
		goto ap
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d0
	if d0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	d1 = bg
	aO = cC
	d2 = b + 128
	d3 = 2
	goto bS
bT:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jO = m.G16
	jP = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[145])))
	if ea == jO {
		goto bX
	}
	jQ = m.G35
	if ea != jQ {
		goto bY
	}
bX:
	jR = Fn5666(m, e, eb)
	a = m.M
	l = jR
bZ:
	if l != 0 {
		goto b0
	}
	dq = e
	dr = 2558
	goto I
bY:
	jS = m.Env.PyObject_GetItem(m, e, eb)
	a = m.M
	l = jS
	goto bZ
b0:
	jT = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[146])))
	jU = m.G5
	if aP != jU {
		goto b1
	}
	jV = m.G5
	if l != jV {
		goto p
	}
	aQ = 1
q:
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eh {
		goto ar
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ei
	if ei != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	if aQ == 0 {
		goto b2
	}
	ej = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j5 = m.G16
	j6 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[147])))
	if ej == j5 {
		goto b3
	}
	j7 = m.G35
	if ej != j7 {
		goto b4
	}
b3:
	j8 = Fn5666(m, e, ek)
	a = m.M
	ay = j8
b5:
	if ay != 0 {
		goto b6
	}
	dq = e
	dr = 2559
	goto I
b7:
	j4 = m.Env.PyUnicode_Equal(m, l, aP)
	a = m.M
	aQ = base.B2i32(j4 != 0)
	goto q
p:
	ec = 2558
	z = m.Env.PyObject_RichCompare(m, l, aP, int32(2))
	a = m.M
	if z != 0 {
		goto b8
	}
	ed = 0
	aH = e
	aI = l
	aJ = ed
	aK = ed
	aL = ec
	goto d
b1:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jW = m.G10
	if cE == jW {
		goto p
	}
	jX = m.G26
	if cE != jX {
		goto b9
	}
	if l != aP {
		goto p
	}
	aQ = 1
	goto q
b9:
	jY = m.G27
	if cE != jY {
		goto p
	}
	if l != aP {
		goto b7
	}
	aQ = 1
	goto q
b8:
	jZ = m.G18
	if z == jZ {
		goto as
	}
	j0 = m.G17
	if z == j0 {
		goto as
	}
	j1 = m.G5
	if z != j1 {
		goto ca
	}
as:
	j2 = m.G18
	cF = base.B2i32(z == j2)
cb:
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	eg = 0
	if eg <= cF {
		aQ = cF
		goto q
	}
	aH = e
	aI = l
	aJ = 0
	aK = eg
	aL = ec
	goto d
ca:
	j3 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	cF = j3
	goto cb
b2:
	cG = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[148])))
	et = m.Env.PySequence_Contains(m, e, kg)
	a = m.M
	if cG <= et {
		goto cc
	}
	ex = 2562
cd:
	ac = e
	ad = 0
	ae = cG
	af = ex
	goto c
b4:
	j9 = m.Env.PyObject_GetItem(m, e, ek)
	a = m.M
	ay = j9
	goto b5
b6:
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = el + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	em = 0
	az = m.Env.PyObject_VectorcallMethod(m, kb, b+128, int32(-2147483645), em)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < en {
		goto au
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eo
	if eo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
au:
	if az == 0 {
		ac = e
		ad = em
		ae = ay
		af = 2560
		goto c
	}
	ep = 0
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[147])))
	ke = m.Env.PyObject_SetItem(m, e, kd, az)
	a = m.M
	if !(ep <= ke) {
		aH = e
		aI = az
		aJ = ep
		aK = ay
		aL = 2560
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eq {
		goto av
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = er
	if er != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
av:
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < es {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = es + 1
	goto ad
r:
	c = Fn5877(m, ao, -1, 1)
	a = m.M
	if c != 0 {
		goto cf
	}
	ac = d
	ad = 0
	ae = cG
	af = 2566
	goto c
cg:
	ey = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ey {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ey + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	ez = 0
	bi = m.Env.PyObject_VectorcallMethod(m, km, b+128, int32(-2147483646), ez)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eA {
		goto Q
	}
	cH = eA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		eC = cH
		goto ci
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eB {
		goto Q
	}
	eC = eB
ci:
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eD
	if eD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if bi != 0 {
		goto cj
	}
	ac = e
	ad = ez
	ae = 0
	af = ew
	goto c
cc:
	if et != 1 {
		d = e
		goto r
	}
	kh = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[151])))
	ki = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if ev == 0 {
		goto ck
	}
	kj = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, i, eu)
	a = m.M
	o = kj
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	ew = 2563
	if o != 0 {
		goto cg
	}
	ex = ew
	goto cd
ck:
	kk = m.Env.PyObject_GetAttr(m, i, eu)
	a = m.M
	o = kk
	goto cl
cj:
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		d = bi
		goto r
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eF
	if eF != 0 {
		d = bi
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = bi
	goto r
cf:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eG
	eH = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[104])))
	cI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[152])))
	ko = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kn, cI, ko)
	a = m.M
	if aR == eG {
		goto cm
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eI {
		r = aR
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eI + 1
	r = aR
aw:
	ks = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[153])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if eM == 0 {
		goto cn
	}
	ku = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, c, eL)
	a = m.M
	bj = ku
co:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bj
	cJ = 2567
	cK = 0
	if bj == cK {
		goto af
	}
	kw = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[154])))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if eO == 0 {
		goto cp
	}
	ky = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, c, eN)
	a = m.M
	A = ky
cq:
	if A == 0 {
		goto af
	}
	kA = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[155])))
	kB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if eQ == 0 {
		goto cr
	}
	kC = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, A, eP)
	a = m.M
	bk = kC
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bk
	if bk != 0 {
		goto ct
	}
	aS = 0
	N = d
	O = aS
	t = r
	P = aS
	Q = c
	R = aS
	S = cK
	u = aS
	ag = cJ
	T = aS
	v = A
	goto b
cm:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cu
	}
	kp = m.G22
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_GivenExceptionMatches(m, eJ, kq)
	a = m.M
	if kr == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	eK = Fn5683(m, cI)
	a = m.M
	if eK == 0 {
		goto ae
	}
	r = eK
	goto aw
cn:
	kv = m.Env.PyObject_GetAttr(m, c, eL)
	a = m.M
	bj = kv
	goto co
cp:
	kz = m.Env.PyObject_GetAttr(m, c, eN)
	a = m.M
	A = kz
	goto cq
cr:
	kD = m.Env.PyObject_GetAttr(m, A, eP)
	a = m.M
	bk = kD
	goto cs
ct:
	eR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	kE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kF = m.G12
	if kE == kF {
		goto cv
	}
	aT = r
	eX = 0
	eY = b + 132
	eZ = -2147483646
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eX
	j = Fn5667(m, aT, eY, eZ)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bm == 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	e2 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < e2 {
		goto ay
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = e3
	if e3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(b)+196))
	e4 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < e4 {
		goto az
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = e5
	if e5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
az:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e7 {
		goto aA
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	if j == 0 {
		ac = d
		ad = c
		ae = e6
		af = cJ
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kG = m.G13
	if e9 == kG {
		goto cx
	}
	kH = m.G14
	if e9 != kH {
		goto cy
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fa != 2 {
		aU = fa
		goto aB
	}
	fb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fc {
		fd = fb
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fc + 1
	kI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fd = kI
cz:
	cO = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fe <= 1073741823 {
		fl = fe
		cR = cO
		fm = bn
		goto aC
	}
	aV = cO
	aW = bn
aD:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		f = aV
		g = aW
		goto S
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		f = aV
		g = aW
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = aV
	g = aW
S:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fu
	kT = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[154])))
	kU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if fw == fu {
		goto cA
	}
	kV = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, c, fv)
	a = m.M
	B = kV
cB:
	if B == 0 {
		goto L
	}
	kX = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[156])))
	kY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fy == 0 {
		goto cC
	}
	kZ = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, B, fx)
	a = m.M
	ap = kZ
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ap
	if ap != 0 {
		goto cE
	}
	is = B
	it = 2569
	goto ai
cv:
	bl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bl
	cL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eT {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eT + 1
cF:
	eU = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eU {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = eU + 1
cG:
	eV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eV {
		goto aE
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eW
	if eW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aE:
	aT = cL
	eX = bl
	eY = b + 128
	eZ = 3
	goto cw
cH:
	fp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fp {
		goto aF
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fq
	if fq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	kQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(kQ)+112))
	bp = m.T0[cS].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if bp != 0 {
		goto cI
	}
	iv = 0
	goto ag
aG:
	aH = d
	aI = j
	aJ = c
	aK = 0
	aL = 2567
	goto d
cy:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	if p != 0 {
		goto cH
	}
	goto aG
aC:
	*(*int32)(unsafe.Add(a, uint32(cR))) = fl + 1
	aV = cR
	aW = fm
	goto aD
cJ:
	bo = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fj {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fj + 1
cK:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= fk {
		aV = cQ
		aW = bo
		goto aD
	}
	fl = fk
	cR = cQ
	fm = bo
	goto aC
aB:
	if aU < 3 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	kJ = m.G1
	kK = m.G9
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_Format(m, kL, kJ+124482, b)
	a = m.M
	goto aG
cx:
	ff = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ff == 2 {
		goto cJ
	}
	aU = ff
	goto aB
cL:
	cP = 0
	fg = 2567
	if !(cP <= aU) {
		aH = d
		aI = j
		aJ = c
		aK = cP
		aL = fg
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	fh = m.G1
	if aU == 1 {
		goto cM
	}
	fi = 27538
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fh + fi
	kN = m.G9
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_Format(m, kO, fh+52812, b+16)
	a = m.M
	aH = d
	aI = j
	aJ = c
	aK = cP
	aL = fg
	goto d
cM:
	fi = 124857
	goto cN
cI:
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cT
	if cT == 0 {
		iv = 1
		goto ag
	}
	fr = 0
	kR = m.T0[cS].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	kS = Fn5901(m, kR, 2)
	a = m.M
	if !(fr <= kS) {
		do = fr
		dp = 2567
		goto J
	}
	fs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fs {
		goto aH
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ft
	if ft != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	f = cT
	g = bp
	goto S
cA:
	kW = m.Env.PyObject_GetAttr(m, c, fv)
	a = m.M
	B = kW
	goto cB
cC:
	k0 = m.Env.PyObject_GetAttr(m, B, fx)
	a = m.M
	ap = k0
	goto cD
cE:
	fz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fz {
		goto aI
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fA
	if fA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	fB = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[104])))
	cU = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[157])))
	k2 = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, k1, cU, k2)
	a = m.M
	if aX == 0 {
		goto cO
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fC {
		aA = aX
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fC + 1
	aA = aX
aJ:
	fF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fF {
		goto aK
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fG
	if fG != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fH {
		goto aL
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fI
	if fI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aL:
	if ap == aA {
		goto cP
	}
	k6 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[154])))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if fK == 0 {
		goto cQ
	}
	k8 = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, fJ)
	a = m.M
	C = k8
cR:
	if C != 0 {
		goto cS
	}
	dm = 2570
	goto K
cO:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cT
	}
	k3 = m.G22
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, fD, k4)
	a = m.M
	if k5 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	fE = Fn5683(m, cU)
	a = m.M
	if fE == 0 {
		goto L
	}
	aA = fE
	goto aJ
aM:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	gk = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[104])))
	cX = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[157])))
	lE = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, lD, cX, lE)
	a = m.M
	if aZ == gj {
		goto cU
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cY {
		bx = cY
		a0 = aZ
		goto aN
	}
	gl = cY + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gl
	bx = gl
	a0 = aZ
aN:
	if 1073741823 < bx {
		goto aO
	}
	gp = bx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gp
	if gp != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aO:
	if h != a0 {
		goto cV
	}
	gq = m.G5
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < gr {
		k = gq
		goto aP
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = gr + 1
	k = gs
aP:
	lL = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[154])))
	lM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gy == 0 {
		goto cW
	}
	lN = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, c, gx)
	a = m.M
	E = lN
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = E
	c0 = 2587
	c1 = 0
	if E == c1 {
		J = c1
		K = c0
		goto a
	}
	lP = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[155])))
	lQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if gA == 0 {
		goto cY
	}
	lR = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, E, gz)
	a = m.M
	ar = lR
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ar
	if ar == 0 {
		J = c1
		K = c0
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gB {
		goto aQ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gC
	if gC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c2
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[158])))
	gD = Fn5894(m, ar, lU)
	a = m.M
	if gD < c2 {
		J = c2
		K = c0
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gE {
		goto aR
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gF
	if gF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aR:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = F
	if gD == F {
		goto c0
	}
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gG
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[110])))
	X = Fn5661(m, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = X
	a1 = 2588
	if X == gG {
		J = F
		K = a1
		goto a
	}
	lX = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[159])))
	lY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if gI == 0 {
		goto c1
	}
	lZ = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, X, gH)
	a = m.M
	q = lZ
c2:
	if q == 0 {
		J = F
		K = a1
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gJ {
		goto aS
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gK
	if gK != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	l5 = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[153])))
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if gM == 0 {
		goto c3
	}
	l7 = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, c, gL)
	a = m.M
	by = l7
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = by
	if by != 0 {
		goto c5
	}
	hl = F
	hm = 2589
	hn = q
c6:
	ho = 0
	N = d
	O = k
	t = ho
	P = g
	Q = c
	R = h
	S = hl
	u = ho
	ag = hm
	T = f
	v = hn
	goto b
cP:
	br = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5991(m, br, b+192, b+188, b+184)
	a = m.M
	bs = 2576
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[160])))
	U = Fn5661(m, lf)
	a = m.M
	if U == 0 {
		h4 = bs
		goto ak
	}
	lg = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[161])))
	lh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(lh)+72))
	if fQ == 0 {
		goto c7
	}
	li = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, U, fP)
	a = m.M
	x = li
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = x
	if x != 0 {
		goto c9
	}
	dd = U
	de = 0
	df = bs
	goto N
cQ:
	k9 = m.Env.PyObject_GetAttr(m, c, fJ)
	a = m.M
	C = k9
	goto cR
cS:
	la = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[156])))
	lb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if fM == 0 {
		goto da
	}
	lc = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, C, fL)
	a = m.M
	bq = lc
db:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	if bq != 0 {
		goto dc
	}
	is = C
	it = 2570
	goto ai
da:
	ld = m.Env.PyObject_GetAttr(m, C, fL)
	a = m.M
	bq = ld
	goto db
dc:
	fN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fN {
		goto aT
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fO
	if fO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aT:
	gi = b + 196
	h = bq
	goto aM
c7:
	lj = m.Env.PyObject_GetAttr(m, U, fP)
	a = m.M
	x = lj
	goto c8
c9:
	fR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fR {
		goto aU
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fS
	if fS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	lk = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[153])))
	ll = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if fU == 0 {
		goto dd
	}
	lm = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, c, fT)
	a = m.M
	V = lm
de:
	if V != 0 {
		goto df
	}
	h4 = 2577
	goto ak
dd:
	ln = m.Env.PyObject_GetAttr(m, c, fT)
	a = m.M
	V = ln
	goto de
df:
	lo = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[162])))
	lp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if fW == 0 {
		goto dg
	}
	lq = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, i, fV)
	a = m.M
	D = lq
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	if D == 0 {
		goto al
	}
	ls = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[163])))
	lt = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if fY == 0 {
		goto di
	}
	lu = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, D, fX)
	a = m.M
	aq = lu
dj:
	if aq == 0 {
		goto al
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fZ {
		goto aV
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f0
	if f0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aV:
	lw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lx = m.G12
	if lw == lx {
		goto dk
	}
	aY = x
	bu = 0
	f5 = b + 132
	f6 = -2147483647
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	ly = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = W
	if W == 0 {
		dg = V
		dh = aq
		di = bu
		bE = bs
		goto M
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f7 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = f7 + 1
dm:
	f8 = m.Env.PyObject_Vectorcall(m, aY, f5, f6, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f8
	Fn5630(m, bu)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f9 {
		goto aW
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ga
	if ga != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aW:
	gb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gb {
		goto aX
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gc
	if gc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aX:
	gd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gd {
		goto aY
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ge
	if ge != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aY:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gg {
		goto aZ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gh
	if gh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aZ:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bv
	if f8 == bv {
		dg = bv
		dh = gf
		di = bv
		bE = bs
		goto M
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cW
	lA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5630(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW
	lB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn5630(m, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cW
	lC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn5630(m, lC)
	a = m.M
	gi = b + 184
	h = lz
	goto aM
dg:
	lr = m.Env.PyObject_GetAttr(m, i, fV)
	a = m.M
	D = lr
	goto dh
di:
	lv = m.Env.PyObject_GetAttr(m, D, fX)
	a = m.M
	aq = lv
	goto dj
dk:
	bt = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < f1 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = f1 + 1
dn:
	f2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f2 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = f2 + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bt
	f3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f3 {
		goto a0
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f4
	if f4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a0:
	aY = bt
	bu = cV
	f5 = b + 128
	f6 = 2
	goto dl
cU:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto a1
	}
	lF = m.G22
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = m.Env.PyErr_GivenExceptionMatches(m, gm, lG)
	a = m.M
	if lH != 0 {
		goto dp
	}
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gn
	bL = d
	bM = c
	bN = h
	bO = gn
	bP = 2582
	bQ = f
	bR = g
	goto o
a1:
	bw = Fn5683(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bw
	if bw != 0 {
		goto dq
	}
	bL = d
	bM = c
	bN = h
	bO = 0
	bP = 2582
	bQ = f
	bR = g
	goto o
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
dq:
	lI = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = lI
	a0 = bw
	goto aN
cV:
	gt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gt {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gt + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	gu = 0
	cZ = m.Env.PyObject_VectorcallMethod(m, lK, b+128, int32(-2147483646), gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cZ
	gv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gv {
		goto a2
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gw
	if gw != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if cZ != 0 {
		k = cZ
		goto aP
	}
	bL = d
	bM = c
	bN = h
	bO = gu
	bP = 2585
	bQ = f
	bR = g
	goto o
cW:
	lO = m.Env.PyObject_GetAttr(m, c, gx)
	a = m.M
	E = lO
	goto cX
cY:
	lS = m.Env.PyObject_GetAttr(m, E, gz)
	a = m.M
	ar = lS
	goto cZ
a3:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aC
	c6 = 2597
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[110])))
	Y = Fn5661(m, mE)
	a = m.M
	if Y == aC {
		J = aC
		K = c6
		goto a
	}
	mF = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[165])))
	mG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if hs == 0 {
		goto ds
	}
	mH = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, Y, hr)
	a = m.M
	s = mH
dt:
	if s != 0 {
		goto du
	}
	hW = 0
	hX = aC
	hY = Y
dv:
	N = d
	O = k
	t = hW
	P = g
	Q = c
	R = h
	S = hX
	u = hY
	ag = c6
	T = f
	v = 0
	goto b
dw:
	hp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hp {
		goto a4
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hq
	if hq != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a4:
	if hk != 0 {
		goto a3
	}
	bB = 0
	mB = m.G57
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	Fn5715(m, mC, bB, bB, bB)
	a = m.M
	dt = d
	du = k
	dv = g
	dw = c
	dx = h
	dy = bB
	dz = bA
	dA = f
	goto H
c0:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[166])))
	if mq == 0 {
		goto a3
	}
	mr = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[154])))
	ms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if hf == 0 {
		goto dx
	}
	mt = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, c, he)
	a = m.M
	H = mt
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = H
	bA = 2596
	if H == 0 {
		J = F
		K = bA
		goto a
	}
	mv = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[155])))
	mw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mw)+72))
	if hh == 0 {
		goto dz
	}
	mx = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, H, hg)
	a = m.M
	au = mx
dA:
	if au == 0 {
		J = F
		K = bA
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hi {
		goto a5
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hj
	if hj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a5:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c5
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[167])))
	hk = Fn5894(m, au, mA)
	a = m.M
	if c5 <= hk {
		goto dw
	}
	hl = c5
	hm = bA
	hn = au
	goto c6
c1:
	l4 = m.Env.PyObject_GetAttr(m, X, gH)
	a = m.M
	q = l4
	goto c2
c3:
	l8 = m.Env.PyObject_GetAttr(m, c, gL)
	a = m.M
	by = l8
	goto c4
c5:
	l9 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[154])))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if gO == 0 {
		goto dB
	}
	mb = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, c, gN)
	a = m.M
	G = mb
dC:
	if G != 0 {
		goto dD
	}
	gP = 0
	N = d
	O = k
	t = gP
	P = g
	Q = c
	R = h
	S = F
	u = gP
	ag = 2593
	T = f
	v = q
	goto b
dB:
	mc = m.Env.PyObject_GetAttr(m, c, gN)
	a = m.M
	G = mc
	goto dC
dD:
	md = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[168])))
	me = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if gR == 0 {
		goto dE
	}
	mf = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, G, gQ)
	a = m.M
	as = mf
dF:
	if as != 0 {
		goto dG
	}
	N = d
	O = k
	t = 0
	P = g
	Q = c
	R = h
	S = F
	u = G
	ag = 2593
	T = f
	v = q
	goto b
dE:
	mg = m.Env.PyObject_GetAttr(m, G, gQ)
	a = m.M
	as = mg
	goto dF
dG:
	gS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gS {
		goto a6
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gT
	if gT != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a6:
	mh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mi = m.G12
	if mh == mi {
		goto dH
	}
	gY = 0
	gZ = b + 128 | 4
	aB = q
	g0 = -2147483647
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gY
	mj = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[169])))
	if at == 0 {
		da = as
		db = a1
		dc = aB
		goto O
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g1 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = g1 + 1
dJ:
	mk = m.Env.PyObject_Vectorcall(m, aB, gZ, g0, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5630(m, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	g2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < g2 {
		goto a7
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = g3
	if g3 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g4 {
		goto a8
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = g5
	if g5 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a8:
	g6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g6 {
		goto a9
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g7
	if g7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a9:
	g8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g8 {
		goto ba
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g9
	if g9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ba:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if a2 != 0 {
		goto dK
	}
	ha = 0
	da = ha
	db = a1
	dc = ha
	goto O
dH:
	bz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bz
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gU {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gU + 1
dL:
	gV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gV {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = gV + 1
dM:
	gW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gW {
		goto bb
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gX
	if gX != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bb:
	gY = bz
	gZ = b + 128
	aB = c3
	g0 = 2
	goto dI
dK:
	hb = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[170])))
	mo = m.Env.PyObject_SetItem(m, d, mn, a2)
	a = m.M
	if mo < hb {
		J = hb
		K = a1
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hc {
		goto bc
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hd
	if hd != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	aa = d
	a4 = k
	a5 = c
	a6 = h
	a7 = f
	a8 = g
	goto k
dx:
	mu = m.Env.PyObject_GetAttr(m, c, he)
	a = m.M
	H = mu
	goto dy
dz:
	my = m.Env.PyObject_GetAttr(m, H, hg)
	a = m.M
	au = my
	goto dA
ds:
	mI = m.Env.PyObject_GetAttr(m, Y, hr)
	a = m.M
	s = mI
	goto dt
dN:
	hZ = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[170])))
	m1 = m.Env.PyObject_SetItem(m, d, m0, aE)
	a = m.M
	if m1 < hZ {
		da = hZ
		db = c6
		dc = aE
		goto O
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h0 {
		aa = d
		a4 = k
		a5 = c
		a6 = h
		a7 = f
		a8 = g
		goto k
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h1
	if h1 != 0 {
		aa = d
		a4 = k
		a5 = c
		a6 = h
		a7 = f
		a8 = g
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aa = d
	a4 = k
	a5 = c
	a6 = h
	a7 = f
	a8 = g
	goto k
du:
	ht = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ht {
		goto bd
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hu
	if hu != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bd:
	mJ = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[153])))
	mK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if hw == 0 {
		goto dO
	}
	mL = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, c, hv)
	a = m.M
	Z = mL
dP:
	if Z != 0 {
		goto dQ
	}
	b0 = d
	b1 = k
	b2 = s
	b3 = g
	b4 = c
	b5 = h
	b6 = aC
	b7 = 2598
	b8 = f
	goto m
dO:
	mM = m.Env.PyObject_GetAttr(m, c, hv)
	a = m.M
	Z = mM
	goto dP
dQ:
	mN = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[154])))
	mO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if hy == 0 {
		goto dR
	}
	mP = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, c, hx)
	a = m.M
	I = mP
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = I
	if I == 0 {
		goto am
	}
	mR = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[168])))
	mS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if hA == 0 {
		goto dT
	}
	mT = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, I, hz)
	a = m.M
	bC = mT
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bC
	if bC == 0 {
		goto am
	}
	hB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hB {
		goto be
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hC
	if hC != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	mV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mW = m.G12
	if mV == mW {
		goto dV
	}
	aD = s
	hH = 0
	hI = b + 128 | 4
	hJ = -2147483647
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hH
	mX = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a3
	if a3 == 0 {
		hU = aD
		hV = Z
		goto dX
	}
	hK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hK {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = hK + 1
dY:
	aE = m.Env.PyObject_Vectorcall(m, aD, hI, hJ, a3)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5630(m, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hL {
		goto bf
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hM
	if hM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bf:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hN {
		goto bg
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = hO
	if hO != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	hP = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < hP {
		goto bh
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = hQ
	if hQ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hR {
		goto bi
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hS
	if hS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bi:
	if aE != 0 {
		goto dN
	}
	hT = 0
	hU = hT
	hV = hT
dX:
	hW = hU
	hX = 0
	hY = hV
	goto dv
dR:
	mQ = m.Env.PyObject_GetAttr(m, c, hx)
	a = m.M
	I = mQ
	goto dS
dT:
	mU = m.Env.PyObject_GetAttr(m, I, hz)
	a = m.M
	bC = mU
	goto dU
dV:
	bD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bD
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hD {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hD + 1
dZ:
	hE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hE {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hE + 1
d0:
	hF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bj:
	aD = c7
	hH = bD
	hI = b + 128
	hJ = 2
	goto dW
bN:
	nd = m.Env.PyObject_GetAttr(m, ab, h9)
	a = m.M
	L = nd
	goto bO
bP:
	ib = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ib {
		goto bk
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ic
	if ic != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bk:
	ne = *(*int32)(unsafe.Add(a, uint32(L)+4))
	nf = m.G12
	if ne == nf {
		goto d1
	}
	a9 = L
	ii = b + 132
	dl = 0
	ij = -2147483647
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dl
	ba = Fn5667(m, a9, ii, ij)
	a = m.M
	Fn5630(m, dl)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ik {
		goto bl
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = il
	if il != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bl:
	bb = 0
	if ba == bb {
		aF = bb
		goto f
	}
	im = 0
	Fn5715(m, ba, im, im, av)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < in {
		aF = bb
		goto f
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = io
	if io != 0 {
		aF = bb
		goto f
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aF = bb
	goto f
d1:
	dj = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	id = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < id {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = id + 1
d3:
	ie = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ie {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = ie + 1
d4:
	ig = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ig {
		goto bm
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ih
	if ih != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bm:
	a9 = dj
	ii = b + 128
	dl = dk
	ij = 2
	goto d2
bJ:
	iA = 124857
	goto bK
}
