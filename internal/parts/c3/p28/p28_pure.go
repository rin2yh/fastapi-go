//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p27"
	"unsafe"
)

func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, my, b, c, mz, mA, cI, eX, mB, mC, mD, cJ, mE, mF, mG, bH int32
	var bI, cK, eY, mH, mI, aj, eZ, e0, e1, aT, mJ, ak, e2, e3, e4, cL int32
	var e5, e6, e7, mK, mL, aB, mM, e8, e9, mN, bJ, mO, fa, fb, mP, mQ int32
	var fc, mR, fd, mS, mT, bK, cM, mU, mV, cN, fe, mW, ff, cO, fg, fh int32
	var fi, mX, mY, cP, fj, mZ, fk, cQ, fl, fm, cR, fn, fo, m0, m1, m2 int32
	var aU, m3, m4, cS, aV, fp, fq, cT, cU, cV, fr, fs, bL, aW, bM, m5 int32
	var m6, m7, cW, ft, fu, fv, al, m8, m9, na, nb, fw, fx, nc, fy, bN int32
	var fz, fA, cX, nd, ne, cY, fB, fC, nf, ng, nh, aC, fD, ni, fE, fF int32
	var fG, nj, nk, aX, bO, nl, fH, nm, fI, nn, no, cZ, c0, fJ, fK, np int32
	var bP, fL, fM, nq, nr, c1, fN, fO, ns, nt, nu, aD, fP, nv, fQ, fR int32
	var c2, nw, nx, aE, ny, fS, fT, fU, nz, nA, c3, fV, fW, nB, c4, nC int32
	var nD, Q, nE, nF, c5, c6, fX, fY, fZ, f0, f1, aY, f2, nG, nH, nI int32
	var nJ, f3, f4, f5, am, nK, nL, nM, nN, aF, f6, nO, f7, bQ, f8, f9 int32
	var ga, nP, nQ, c7, gb, gc, nR, nS, nT, aZ, nU, nV, c8, a0, gd, ge int32
	var c9, da, db, gf, gg, bR, a1, bS, nW, nX, nY, dc, gh, gi, gj, an int32
	var nZ, n0, n1, n2, gk, gl, n3, gm, bT, gn, gp, gq, gr, gs, n4, n5 int32
	var R, n6, n7, dd, de, gt, gu, gv, gw, gx, a2, gy, n8, n9, oa, ob int32
	var gz, gA, gB, a3, gC, gD, gE, oc, df, gF, od, a4, oe, of, dg, a5 int32
	var gG, gH, dh, di, dj, gI, gJ, bU, a6, bV, og, oh, oi, dk, gK, gL int32
	var gM, ao, oj, ok, ol, om, gN, gO, on, gP, bW, gQ, gR, gS, dl, gT int32
	var oo, S, op, oq, dm, dn, gU, gV, gW, gX, gY, a7, gZ, or, os, ot int32
	var ou, ov, g0, g1, g2, g3, g4, g5, do, g6, g7, g8, bX, dp, g9, ha int32
	var ow, ox, aG, oy, hb, hc, dq, oz, oA, dr, hd, he, oB, oC, oD, aH int32
	var oE, hf, hg, hh, oF, oG, ds, hi, hj, oH, oI, oJ, a8, oK, oL, dt int32
	var a9, hk, hl, du, dv, dw, hm, hn, bY, ba, bZ, oM, oN, oO, dx, ho int32
	var hp, hq, ap, oP, oQ, oR, oS, hr, hs, oT, ht, b0, hu, hv, hw, oU int32
	var oV, dy, hx, hy, oW, dz, oX, bb, hz, hA, oY, oZ, o0, hB, F, o1 int32
	var o2, dA, dB, hC, hD, hE, hF, hG, bc, hH, o3, o4, o5, o6, b1, hI int32
	var hJ, hK, hL, hM, hN, hO, b2, hP, hQ, hR, hS, o7, o8, o9, bd, pa int32
	var pb, dC, be, hT, hU, dD, dE, dF, hV, hW, b3, bf, b4, pc, pd, pe int32
	var dG, hX, hY, hZ, aq, pf, pg, ph, pi, h0, h1, pj, h2, b5, h3, h4 int32
	var h5, h6, h7, pk, pl, T, pm, pn, dH, dI, h8, h9, ia, ib, ic, bg int32
	var id, po, pp, pq, pr, ps, ie, ig, ih, bh, ii, ij, ik, pt, pu, pv int32
	var bi, pw, px, dJ, bj, il, im, dK, dL, dM, in, io, b6, bk, b7, py int32
	var pz, pA, dN, ip, iq, ir, dO, bl, pB, pC, pD, aI, pE, is, it, iu int32
	var pF, pG, pH, dP, iv, pI, pJ, U, pK, pL, dQ, dR, iw, ix, iy, iz int32
	var iA, bm, iB, pM, pN, pO, pP, iC, iD, iE, bn, iF, pQ, pR, dS, iG int32
	var iH, pS, pT, pU, ar, b8, iI, pV, pW, iJ, iK, b9, pX, iL, pY, iM int32
	var iN, pZ, p0, p1, p2, iO, iP, p3, p4, p5, iQ, iR, p6, iS, p7, p8 int32
	var p9, qa, g, aJ, iT, dT, iU, iV, qb, aK, as, qc, qd, iW, qe, dU int32
	var iX, dV, iY, dW, iZ, ca, dX, i0, qf, qg, qh, i1, i2, qi, i3, dY int32
	var qj, i4, qk, ql, x, dZ, i5, qm, qn, qo, qp, i6, i7, i8, i9, ja int32
	var d0, qq, qr, G, jb, qs, qt, d1, aL, jc, jd, d2, d3, je, jf, at int32
	var cb, cc, qu, qv, jg, qw, jh, ji, jj, aM, jk, qx, cd, qy, qz, qA int32
	var d4, qB, qC, jl, qD, jm, d5, qE, jn, qF, qG, z, d6, d7, d8, qH int32
	var jo, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, bo, V, d9 int32
	var jp, jq, jr, js, qU, qV, qW, jt, ju, ea, jv, jw, eb, qX, qY, qZ int32
	var aN, ec, jx, jy, ed, ee, ef, jz, jA, bp, ce, cf, q0, q1, q2, q3 int32
	var cg, eg, jB, jC, eh, jD, jE, ei, jF, jG, W, ej, q4, jH, q5, q6 int32
	var q7, q8, q9, ra, rb, rc, rd, re, rf, rg, aO, ch, jI, rh, ri, jJ int32
	var rj, jK, aP, bq, ek, jL, jM, el, rk, rl, rm, br, rn, jN, jO, jP int32
	var bs, jQ, jR, jS, H, bt, jT, ro, rp, jU, jV, em, jW, rq, jX, en int32
	var jY, jZ, bu, rr, rs, rt, ru, eo, j0, j1, rv, rw, rx, ep, j2, eq int32
	var j3, er, j4, es, et, j5, j6, v, eu, j7, j8, ev, ry, ew, ex, bv int32
	var j9, ka, kb, kc, kd, rz, ke, kf, rA, rB, rC, rD, rE, kg, kh, ci int32
	var rF, rG, rH, rI, rJ, rK, ki, bw, kj, rL, rM, kk, kl, ey, km, ez int32
	var rN, kn, rO, cj, rP, rQ, ko, eA, ck, au, q, bx, by, rR, av, eB int32
	var bz, rS, rT, kp, rU, eC, kq, eD, kr, eE, ks, eF, cl, kt, rV, rW int32
	var rX, eG, ku, kv, cm, kw, kx, rY, ky, kz, kA, kB, kC, cn, rZ, co int32
	var cp, kD, kE, kF, kG, kH, kI, kJ, cq, kK, cr, kL, kM, kN, r0, eH int32
	var r1, bA, kO, kP, r2, r3, r4, eI, I, r5, kQ, kR, kS, aw, kT, r6 int32
	var kU, r7, r8, r9, kV, w, cs, kW, kX, sa, sb, sc, sd, kY, kZ, se int32
	var k0, sf, sg, sh, si, ct, k1, k2, k3, k4, k5, k6, k7, sj, k8, eJ int32
	var sk, k9, sl, sm, cu, sn, so, sp, sq, cv, la, lb, lc, ld, le, r int32
	var s, t, cw, lf, lg, lh, li, lj, ax, X, ay, cx, lk, ll, lm, ln int32
	var sr, Y, A, ss, lo, st, su, sv, sw, sx, lp, eK, lq, eL, eM, lr int32
	var ls, eN, lt, sy, bB, lu, sz, eO, eP, B, sA, cy, sB, sC, sD, lv int32
	var y, sE, sF, aQ, sG, cz, u, lw, lx, eQ, sH, ly, lz, sI, sJ, sK int32
	var sL, sM, sN, sO, sP, sQ, sR, sS, cA, sT, cB, eR, lA, C, eS, sU int32
	var sV, sW, lB, sX, sY, lC, lD, lE, lF, lG, bC, lH, lI, lJ, lK, lL int32
	var sZ, s0, bD, lM, lN, bE, lO, lP, Z, aa, lQ, ab, ac, ad, ae, lR int32
	var cC, s1, cD, cE, lS, lT, lU, lV, bF, lW, lX, az, aA, lY, lZ, l3 int32
	var l4, l5, l6, l7, s2, l8, aR, aS, eT, l9, ma, mb, D, E, eU, d int32
	var e, mc, md, me, eV, h, i, j, k, l, n, cF, mf, mg, mh, mi int32
	var J, K, L, N, O, cG, mj, mk, af, ag, bG, ah, ai, cH, ml, mm int32
	var mn, mo, mp, mq, mr, ms, mt, mu, s3, mv, f, eW, s4, o, p int32
	var mw, mx int64
	_, _, _ = ru, rx, rC
	P = 0
	my = m.G0
	b = my - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch mz {
	case 0:
		goto bM
	case 1:
		goto bN
	case 2:
		goto bO
	case 3:
		goto bP
	case 4:
		goto bQ
	case 5:
		goto bR
	case 6:
		goto bS
	case 7:
		goto bT
	case 8:
		goto bU
	case 9:
		goto bV
	case 10:
		goto bW
	case 11:
		goto bX
	case 12:
		goto bY
	case 13:
		goto bZ
	case 14:
		goto b0
	case 15:
		goto b1
	case 16:
		goto b2
	default:
		o = b
		p = P
	}
c:
	m.G0 = o + 112
	return p
aa:
	s4 = *(*int32)(unsafe.Add(a, uint32(eW)+108))
	o = eW
	p = s4
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1240(m, l0)
	a = m.M
	eW = f
	goto aa
k:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cH == 0 {
		goto t
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ml {
		goto t
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mm
	if mm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
t:
	if ai == 0 {
		goto u
	}
	mn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mn {
		goto u
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mo
	if mo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	if af == 0 {
		goto v
	}
	mp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mp {
		goto v
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mq
	if mq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	if ah == 0 {
		goto w
	}
	mr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mr {
		goto w
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ms
	if ms != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	if ag == 0 {
		goto x
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mt {
		goto x
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mu
	if mu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	s3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if s3 == 0 {
		f = b
		goto b
	}
	mv = m.G1
	Fn1456(m)
	a = m.M
	Fn1227(m, mv+12183, bG, mv+1069)
	a = m.M
	f = b
	goto b
i:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cG == 0 {
		af = J
		ag = K
		bG = L
		ah = N
		ai = O
		goto k
	}
	mj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mj {
		af = J
		ag = K
		bG = L
		ah = N
		ai = O
		goto k
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mk
	if mk != 0 {
		af = J
		ag = K
		bG = L
		ah = N
		ai = O
		goto k
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	af = J
	ag = K
	bG = L
	ah = N
	ai = O
	goto k
d:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cF == 0 {
		goto y
	}
	mf = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < mf {
		goto y
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = mg
	if mg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
y:
	if n == 0 {
		J = h
		K = i
		L = j
		N = k
		O = l
		goto i
	}
	mh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mh {
		J = h
		K = i
		L = j
		N = k
		O = l
		goto i
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mi
	if mi != 0 {
		J = h
		K = i
		L = j
		N = k
		O = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	J = h
	K = i
	L = j
	N = k
	O = l
	goto i
ab:
	eV = 0
	h = eV
	i = mc
	j = md
	k = me
	l = eV
	n = eV
	goto d
a:
	mc = d
	md = e
	me = 0
	goto ab
e:
	eU = 0
	J = eU
	K = D
	L = E
	N = eU
	O = eU
	goto i
ac:
	D = mb
	E = 707
	goto e
ad:
	d = ma
	e = 707
	goto a
ae:
	d = l9
	e = 710
	goto a
j:
	eT = 0
	af = eT
	ag = eT
	bG = aR
	ah = eT
	ai = aS
	goto k
af:
	d = 0
	e = 714
	goto a
ag:
	d = 0
	e = l8
	goto a
n:
	l6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < l7 {
		f = b
		goto b
	}
	s2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(s2))) = l7 + 1
	f = b
	goto b
ah:
	d = 0
	e = 732
	goto a
z:
	d = 0
	e = 736
	goto a
ai:
	l5 = 0
	h = l5
	i = lY
	j = lZ
	k = l3
	l = l5
	n = l4
	goto d
h:
	lY = az
	lZ = b8
	l3 = 0
	l4 = aA
	goto ai
l:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	cx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cx == ay {
		goto A
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lk {
		goto A
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ll
	if ll != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
A:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	sr = m.G13
	if ln == lm {
		Z = ay
		aa = ax
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	A = *(*int32)(unsafe.Add(a, uint32(sr)))
	if Y == A {
		goto b3
	}
	ss = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(ss)+84))
	if lo&67108864 == 0 {
		goto b4
	}
	st = Fn1367(m, Y, A)
	a = m.M
	eO = st
aj:
	if eO == 0 {
		Z = ay
		aa = ax
		goto g
	}
b3:
	eP = m.G1
	Fn1227(m, eP+12160, ax, eP+1069)
	a = m.M
	Fn1364(m, l1, b+96, b+92, b+104)
	a = m.M
	B = 761
	sA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cy = m.Env.PyObject_Repr(m, sA)
	a = m.M
	if cy == 0 {
		Z = ay
		aa = B
		goto g
	}
	sB = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[0])))
	sC = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	sD = m.G10
	if sC == sD {
		y = cy
		goto b5
	}
	lv = Fn1464(m, cy, sB)
	a = m.M
	if lv == 0 {
		Z = ay
		aa = B
		goto g
	}
	y = lv
b5:
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[1])))
	aQ = Fn1220(m, sF)
	a = m.M
	if aQ != 0 {
		goto b6
	}
	ab = y
	ac = ay
	ad = B
	ae = 0
o:
	lR = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cC = *(*int32)(unsafe.Add(a, uint32(lR)))
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(lR))) = s1
	cD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cC == 0 {
		goto B
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < lS {
		goto B
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = lT
	if lT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
B:
	if cE == 0 {
		goto C
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < lU {
		goto C
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = lV
	if lV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
C:
	bF = 0
	if cD == bF {
		h = ab
		i = ac
		j = ad
		k = ae
		l = bF
		n = X
		goto d
	}
	lW = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lW {
		h = ab
		i = ac
		j = ad
		k = ae
		l = bF
		n = X
		goto d
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = lX
	if lX != 0 {
		h = ab
		i = ac
		j = ad
		k = ae
		l = bF
		n = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	h = ab
	i = ac
	j = ad
	k = ae
	l = bF
	n = X
	goto d
f:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cw == 0 {
		goto D
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lf {
		goto D
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lg
	if lg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
D:
	lh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lh
	if s == lh {
		ax = r
		X = t
		goto l
	}
	li = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < li {
		ax = r
		X = t
		goto l
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lj
	if lj != 0 {
		ax = r
		X = t
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ax = r
	X = t
	goto l
ak:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = le
	r = lc
	s = le
	t = ld
	goto f
p:
	rR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	av = ck
	eB = rR
b7:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if au != 0 {
		goto b8
	}
	rS = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	rT = m.G20
	kp = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if rS != rT {
		goto b9
	}
	if kp <= av {
		goto al
	}
	rU = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(rU+av<<2)))
	kq = *(*int32)(unsafe.Add(a, uint32(eC)))
	if kq < 1073741824 {
		eE = eC
		ks = kq
		goto am
	}
	eF = eC
an:
	kJ = eF
	cq = av + 1
	kK = eB
ca:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kJ
	if cr == 0 {
		goto E
	}
	kL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kL {
		goto E
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kM
	if kM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
E:
	kN = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[2])))
	eH = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[3])))
	r1 = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, r0, eH, r1)
	a = m.M
	if bA == 0 {
		goto cb
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < kO {
		I = bA
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = kO + 1
	I = bA
ao:
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kQ = m.Env.PyObject_IsInstance(m, r5, I)
	a = m.M
	if kQ != -1 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	r = 754
	s = I
	t = q
	goto f
ap:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	iU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iU {
		goto aq
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = iV
	if iV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	qb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aK = qb
	as = iT
cd:
	if aJ != 0 {
		goto ce
	}
	qc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qd = m.G20
	iW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if qc != qd {
		goto cf
	}
	if iW <= as {
		goto ar
	}
	qe = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(qe+as<<2)))
	iX = *(*int32)(unsafe.Add(a, uint32(dU)))
	if iX < 1073741824 {
		dW = dU
		iZ = iX
		goto as
	}
	ca = dU
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ca
	H = ca
	bt = as + 1
cg:
	jT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ro = m.G21
	if jT == ro {
		goto ch
	}
	rp = m.G20
	if jT != rp {
		goto ci
	}
	jU = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if jU != 2 {
		bu = jU
		goto au
	}
	jV = *(*int32)(unsafe.Add(a, uint32(H)+12))
	em = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jW {
		jX = jV
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = jW + 1
	rq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jX = rq
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
	en = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(en)))
	if jY <= 1073741823 {
		er = en
		j4 = jY
		goto av
	}
	es = en
aw:
	et = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j5 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j5 {
		goto ax
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = j6
	if j6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	ci = es
F:
	rF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = rG
	Fn1203(m, rF)
	a = m.M
	rH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn1203(m, rH)
	a = m.M
	Fn1366(m, l1, b+100, b+88, b+84)
	a = m.M
	rI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rK = m.Env.PyObject_IsSubclass(m, rI, rJ)
	a = m.M
	switch rK + 1 {
	case 0:
		goto ck
	case 1:
		goto cl
	default:
	}
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ki
	bw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	kj = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	rL = m.G20
	if kj == rL {
		goto cm
	}
	rM = m.G21
	if kj != rM {
		goto cn
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	kk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if kk <= 1073741823 {
		goto co
	}
	ck = 0
	au = ki
	q = g
	bx = aJ
	by = bt
	goto p
ay:
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	qa = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ck = p8
	au = p7
	q = iS
	bx = p9
	by = qa
	goto p
b2:
	if l2 != 0 {
		goto cp
	}
	d = 0
	e = 764
	goto a
b1:
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mx = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = mx
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p4
	if l2 != 0 {
		iS = iP
		goto ay
	}
	r = 758
	s = iO
	t = iP
	goto f
b0:
	pY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = mw
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = mw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pY
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pZ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p0
	if l2 != 0 {
		iS = iN
		goto ay
	}
	r = 756
	s = iM
	t = iN
	goto f
cq:
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[4])))
	ar = Fn1220(m, pU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	b8 = 750
	if ar == 0 {
		d = bl
		e = b8
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	pV = m.G20
	if iI == pV {
		goto cr
	}
	pW = m.G21
	if iI != pW {
		goto cs
	}
cr:
	iJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iJ {
		iK = 0
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = iJ + 1
	iK = 0
ct:
	g = ar
	aJ = iK
	iT = 0
	goto ap
az:
	iG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < iH {
		f = b
		goto b
	}
	pS = m.G5
	*(*int32)(unsafe.Add(a, uint32(pS))) = iH + 1
	f = b
	goto b
bZ:
	if l2 != 0 {
		goto az
	}
	d = 0
	e = 747
	goto a
aA:
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[5])))
	dS = Fn1220(m, pR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dS
	if dS != 0 {
		goto cu
	}
	d = iu
	e = 747
	goto a
bY:
	if l2 != 0 {
		goto az
	}
	d = 0
	e = 745
	goto a
cv:
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[6])))
	bi = Fn1220(m, pv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	if bi != 0 {
		goto cw
	}
	D = 0
	E = 742
	goto e
bX:
	if l2 != 0 {
		goto cx
	}
	d = 0
	e = 739
	goto a
cy:
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[7])))
	bd = Fn1220(m, o9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	if bd != 0 {
		goto cz
	}
	D = 0
	E = 738
	goto e
bW:
	if l2 == 0 {
		goto z
	}
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < hS {
		f = b
		goto b
	}
	o7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o7))) = hS + 1
	f = b
	goto b
bV:
	if l2 != 0 {
		goto cA
	}
	d = 0
	e = 735
	goto a
cB:
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[8])))
	a8 = Fn1220(m, oJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	if a8 != 0 {
		goto cC
	}
	D = hh
	E = 734
	goto e
bU:
	if l2 == 0 {
		goto ah
	}
	hi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < hj {
		f = b
		goto b
	}
	oH = m.G5
	*(*int32)(unsafe.Add(a, uint32(oH))) = hj + 1
	f = b
	goto b
cD:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[9])))
	aH = Fn1220(m, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	if aH != 0 {
		goto cE
	}
	d = dq
	e = 731
	goto a
bT:
	if l2 != 0 {
		goto cF
	}
	d = 0
	e = 729
	goto a
cG:
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[10])))
	aG = Fn1220(m, ox)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	if aG != 0 {
		goto cH
	}
	d = gS
	e = 728
	goto a
bS:
	if l2 != 0 {
		goto n
	}
	d = 0
	e = 726
	goto a
cI:
	df = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gF {
		a4 = df
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gF + 1
	od = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = od
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	oe = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	of = m.G28
	if oe == of {
		goto cK
	}
	bU = b + 68
	a6 = 0
	bV = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	og = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = og
	oh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oi = Fn1223(m, oh, bU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oi
	Fn1203(m, a6)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gK = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gK {
		goto aB
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = gL
	if gL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aB:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gM
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ao != 0 {
		goto cL
	}
	aR = 725
	aS = gM
	goto j
bR:
	if l2 != 0 {
		goto cM
	}
	d = 0
	e = 723
	goto a
cN:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[11])))
	aZ = Fn1220(m, nT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	if aZ != 0 {
		goto cO
	}
	D = 0
	E = 722
	goto e
bQ:
	if l2 != 0 {
		goto cP
	}
	d = 0
	e = 720
	goto a
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c4 = 719
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[12])))
	Q = Fn1220(m, nD)
	a = m.M
	if Q != 0 {
		goto cR
	}
	mc = 0
	md = c4
	me = fU
	goto ab
bP:
	if l2 != 0 {
		goto cS
	}
	d = 0
	e = 717
	goto a
cT:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[13])))
	aD = Fn1220(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	fP = 716
	if aD == 0 {
		l8 = fP
		goto ag
	}
	nv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fQ {
		goto aC
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fR
	if fR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c2
	if nv == aD {
		goto cU
	}
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[14])))
	aE = Fn1220(m, nx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	if aE == 0 {
		d = c2
		e = fP
		goto a
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fS {
		goto aD
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fT
	if fT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fU
	if ny != aE {
		goto cQ
	}
cU:
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[15])))
	c3 = Fn1220(m, nA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c3
	if c3 != 0 {
		goto cV
	}
	d = c2
	e = 717
	goto a
bO:
	if l2 == 0 {
		goto af
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < fO {
		f = b
		goto b
	}
	ns = m.G5
	*(*int32)(unsafe.Add(a, uint32(ns))) = fO + 1
	f = b
	goto b
cW:
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[16])))
	aC = Fn1220(m, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	fD = 713
	if aC == 0 {
		D = cX
		E = fD
		goto e
	}
	ni = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fE {
		goto aE
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fF
	if fF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fG
	if ni == aC {
		goto aF
	}
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[17])))
	aX = Fn1220(m, nk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	bO = 0
	if aX == bO {
		J = bO
		K = fG
		L = fD
		N = bO
		O = bO
		goto i
	}
	nl = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[16])))
	nm = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if fI == 0 {
		goto cX
	}
	nn = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, aX, fH)
	a = m.M
	cZ = nn
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
	if cZ != 0 {
		goto cZ
	}
	d = 0
	e = 713
	goto a
bN:
	if l2 != 0 {
		goto c0
	}
	d = 0
	e = 711
	goto a
bM:
	mA = m.G5
	if l2 == mA {
		goto c1
	}
	cI = 0
	eX = 699
	if l2 == cI {
		d = cI
		e = eX
		goto a
	}
	mB = m.G1
	mC = m.G13
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	m.Env.PyErr_SetString(m, mD, mB+22475)
	a = m.M
	d = cI
	e = eX
	goto a
c1:
	cJ = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[20])))
	bH = Fn1218(m, mG, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	bI = 0
	cK = 702
	if bH == bI {
		d = bI
		e = cK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	eY = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[19])))
	mI = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[18])))
	aj = Fn1219(m, bH, mI)
	a = m.M
	if aj == 0 {
		d = bI
		e = cK
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eZ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eZ + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	e0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e0 {
		goto aG
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e1
	if e1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aG:
	aT = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ak = Fn1219(m, mJ, mH)
	a = m.M
	if ak == aT {
		h = aT
		i = bI
		j = cK
		k = aT
		l = aT
		n = aT
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e2 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = e2 + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	e3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e5 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aI:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e7
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[21])))
	aB = Fn1220(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	if aB == 0 {
		D = e7
		E = 704
		goto e
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if mM == aB {
		goto c4
	}
	mN = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[22])))
	if bJ != mO {
		goto c5
	}
c4:
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < fb {
		goto c6
	}
	mP = m.G5
	*(*int32)(unsafe.Add(a, uint32(mP))) = fb + 1
c6:
	Fn1203(m, 0)
	a = m.M
	f = b
	goto b
c5:
	mQ = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[23])))
	mR = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if fd == 0 {
		goto c7
	}
	mS = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, bJ, fc)
	a = m.M
	bK = mS
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	if bK != 0 {
		goto c9
	}
	D = 0
	E = 706
	goto e
c7:
	mT = m.Env.PyObject_GetAttr(m, bJ, fc)
	a = m.M
	bK = mT
	goto c8
c9:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bK
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[24])))
	cN = Fn1220(m, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cN
	if cN == cM {
		mb = cM
		goto ac
	}
	fe = 0
	mW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ff = Fn1459(m, mW, cN)
	a = m.M
	if ff < fe {
		ma = fe
		goto ad
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fg = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fg {
		goto aK
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = fh
	if fh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aK:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fi
	if ff != 0 {
		goto da
	}
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[25])))
	cP = Fn1220(m, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	if cP == 0 {
		mb = fi
		goto ac
	}
	fj = 0
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fk = Fn1459(m, mZ, cP)
	a = m.M
	if fk < fj {
		ma = fj
		goto ad
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fl = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aL:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	if fk == cR {
		goto db
	}
da:
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < fo {
		goto dc
	}
	m0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m0))) = fo + 1
dc:
	Fn1203(m, 0)
	a = m.M
	f = b
	goto b
db:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[26])))
	aU = Fn1220(m, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	if aU == 0 {
		l9 = cR
		goto ae
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m4 = m.G28
	if m3 == m4 {
		goto dd
	}
	bL = b + 68
	aW = 0
	bM = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m7 = Fn1223(m, m6, bL, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = m7
	Fn1203(m, aW)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ft = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ft {
		goto aM
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = fu
	if fu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aM:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al != 0 {
		goto de
	}
	aR = 710
	aS = fv
	goto j
dd:
	cS = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fp {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fp + 1
df:
	fq = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fq {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fq + 1
dg:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cS
	cU = 2
	cV = b + 64
	fr = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fr {
		bL = cV
		aW = aV
		bM = cU
		goto H
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = fs
	if fs != 0 {
		bL = cV
		aW = aV
		bM = cU
		goto H
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	bL = cV
	aW = aV
	bM = cU
	goto H
de:
	m8 = m.G11
	if al == m8 {
		goto aN
	}
	m9 = m.G12
	if al == m9 {
		goto aN
	}
	na = m.G5
	if al != na {
		goto dh
	}
aN:
	nb = m.G11
	fy = base.B2i32(al != nb)
	bN = al
di:
	fz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fz {
		goto aO
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fA
	if fA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aO:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	if fy != 0 {
		goto cW
	}
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[27])))
	cY = Fn1220(m, ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cY
	if cY != 0 {
		goto dj
	}
	D = cX
	E = 711
	goto e
dh:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if fx < fw {
		l9 = fw
		goto ae
	}
	nc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fy = base.B2i32(fx == 0)
	bN = nc
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn1251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	o = b
	p = cY
	goto c
c0:
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < fC {
		f = b
		goto b
	}
	nf = m.G5
	*(*int32)(unsafe.Add(a, uint32(nf))) = fC + 1
	f = b
	goto b
aF:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[28])))
	c1 = Fn1220(m, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c1
	if c1 == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	o = b
	p = c1
	goto c
cX:
	no = m.Env.PyObject_GetAttr(m, aX, fH)
	a = m.M
	cZ = no
	goto cY
cZ:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fJ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fJ {
		goto aP
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = fK
	if fK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	np = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fL = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fL {
		goto aQ
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fM
	if fM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if np != bP {
		goto cT
	}
	goto aF
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	o = b
	p = c3
	goto c
cS:
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < fW {
		f = b
		goto b
	}
	nB = m.G5
	*(*int32)(unsafe.Add(a, uint32(nB))) = fW + 1
	f = b
	goto b
cR:
	nE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nF = m.G28
	if nE == nF {
		goto dk
	}
	f1 = b + 68
	aY = Q
	f2 = -2147483647
dl:
	nG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nG
	nH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nH
	nI = Fn1223(m, aY, f1, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1203(m, nJ)
	a = m.M
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f4 {
		goto aR
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f5
	if f5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aR:
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if am == 0 {
		d = f3
		e = c4
		goto a
	}
	nK = m.G11
	if am == nK {
		goto aS
	}
	nL = m.G12
	if am == nL {
		goto aS
	}
	nM = m.G5
	if am != nM {
		goto dm
	}
aS:
	nN = m.G11
	f7 = base.B2i32(am != nN)
	bQ = am
dn:
	f8 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f8 {
		goto aT
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f9
	if f9 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aT:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ga
	if f7 != 0 {
		goto cN
	}
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[29])))
	c7 = Fn1220(m, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c7
	if c7 != 0 {
		goto do
	}
	d = ga
	e = 720
	goto a
dk:
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fX {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fX + 1
dp:
	fY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fY {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fY + 1
dq:
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fZ {
		goto aU
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f0
	if f0 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	f1 = b + 64
	aY = c6
	f2 = 2
	goto dl
dm:
	aF = 0
	f6 = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if f6 < aF {
		h = aF
		i = aF
		j = c4
		k = aF
		l = aF
		n = aF
		goto d
	}
	nO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f7 = base.B2i32(f6 == 0)
	bQ = nO
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	o = b
	p = c7
	goto c
cP:
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < gc {
		f = b
		goto b
	}
	nR = m.G5
	*(*int32)(unsafe.Add(a, uint32(nR))) = gc + 1
	f = b
	goto b
cO:
	nU = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	nV = m.G28
	if nU == nV {
		goto dr
	}
	bR = b + 68
	a1 = 0
	bS = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	nW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nY = Fn1223(m, nX, bR, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nY
	Fn1203(m, a1)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gh = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gh {
		goto aV
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = gi
	if gi != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aV:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gj
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an != 0 {
		goto ds
	}
	aR = 722
	aS = gj
	goto j
dr:
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gd {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gd + 1
dt:
	ge = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ge {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = ge + 1
du:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	da = 2
	db = b + 64
	gf = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gf {
		bR = db
		a1 = a0
		bS = da
		goto I
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = gg
	if gg != 0 {
		bR = db
		a1 = a0
		bS = da
		goto I
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	bR = db
	a1 = a0
	bS = da
	goto I
ds:
	nZ = m.G11
	if an == nZ {
		goto aW
	}
	n0 = m.G12
	if an == n0 {
		goto aW
	}
	n1 = m.G5
	if an != n1 {
		goto dv
	}
aW:
	n2 = m.G11
	gm = base.B2i32(an != n2)
	bT = an
dw:
	gn = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gn {
		goto aX
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gp
	if gp != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aX:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gq
	if gm != 0 {
		goto cI
	}
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gr
	gs = 723
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[30])))
	R = Fn1220(m, n5)
	a = m.M
	if R == gr {
		d = gq
		e = gs
		goto a
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	n7 = m.G28
	if n6 == n7 {
		goto dx
	}
	gx = b + 68
	a2 = R
	gy = -2147483647
dy:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n8
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n9
	oa = Fn1223(m, a2, gx, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1203(m, ob)
	a = m.M
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gA {
		goto aY
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gB
	if gB != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aY:
	a3 = 0
	gC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if gC == a3 {
		h = a3
		i = gz
		j = gs
		k = a3
		l = a3
		n = a3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	o = b
	p = gC
	goto c
dv:
	gk = 0
	gl = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if !(gk <= gl) {
		d = gk
		e = 722
		goto a
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gm = base.B2i32(gl == 0)
	bT = n3
	goto dw
dx:
	dd = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gt {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gt + 1
dz:
	gu = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gu {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gu + 1
dA:
	gv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gv {
		goto aZ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	gx = b + 64
	a2 = de
	gy = 2
	goto dy
cM:
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < gE {
		f = b
		goto b
	}
	oc = m.G5
	*(*int32)(unsafe.Add(a, uint32(oc))) = gE + 1
	f = b
	goto b
cK:
	dg = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gG {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gG + 1
dB:
	gH = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gH {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gH + 1
dC:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dg
	di = 2
	dj = b + 64
	gI = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gI {
		bU = dj
		a6 = a5
		bV = di
		goto G
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = gJ
	if gJ != 0 {
		bU = dj
		a6 = a5
		bV = di
		goto G
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	bU = dj
	a6 = a5
	bV = di
	goto G
cL:
	oj = m.G11
	if ao == oj {
		goto a0
	}
	ok = m.G12
	if ao == ok {
		goto a0
	}
	ol = m.G5
	if ao != ol {
		goto dD
	}
a0:
	om = m.G11
	gP = base.B2i32(ao != om)
	bW = ao
dE:
	gQ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gQ {
		goto a1
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gR
	if gR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a1:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gS
	if gP != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gT {
		S = dl
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gT + 1
	oo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = oo
dF:
	op = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oq = m.G28
	if op == oq {
		goto dG
	}
	gY = b + 68
	a7 = S
	gZ = -2147483646
dH:
	or = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = or
	os = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ot
	ou = Fn1223(m, a7, gY, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1203(m, ov)
	a = m.M
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g1 {
		goto a2
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g2
	if g2 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a2:
	g3 = 726
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if g4 == 0 {
		d = g0
		e = g3
		goto a
	}
	g5 = Fn1460(m, l0, g4, b+108)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(b)+96))
	g6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < g6 {
		goto a3
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = g7
	if g7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
a3:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g8
	if g5 == 1 {
		goto dI
	}
	bX = 0
	if g5 != 0 {
		h = bX
		i = g8
		j = g3
		k = bX
		l = bX
		n = bX
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < g9 {
		goto n
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = ha
	if ha != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto n
dD:
	gN = 0
	gO = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if !(gN <= gO) {
		d = gN
		e = 725
		goto a
	}
	on = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gP = base.B2i32(gO == 0)
	bW = on
	goto dE
dG:
	dm = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gU {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gU + 1
dJ:
	gV = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < gV {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = gV + 1
dK:
	gW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gW {
		goto a4
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gX
	if gX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a4:
	gY = b + 64
	a7 = dn
	gZ = 3
	goto dH
dI:
	Fn1251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	eW = b
	goto aa
cH:
	oy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hb {
		goto a5
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hc
	if hc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a5:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dq
	if oy != aG {
		goto cD
	}
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[31])))
	dr = Fn1220(m, oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	if dr == 0 {
		d = dq
		e = 729
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	o = b
	p = dr
	goto c
cF:
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < he {
		f = b
		goto b
	}
	oB = m.G5
	*(*int32)(unsafe.Add(a, uint32(oB))) = he + 1
	f = b
	goto b
cE:
	oE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hf {
		goto a6
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hg
	if hg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a6:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hh
	if oE != aH {
		goto cB
	}
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[32])))
	ds = Fn1220(m, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ds
	if ds == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	o = b
	p = ds
	goto c
cC:
	oK = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	oL = m.G28
	if oK == oL {
		goto dL
	}
	bY = b + 68
	ba = 0
	bZ = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	oM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oO = Fn1223(m, oN, bY, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oO
	Fn1203(m, ba)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ho = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ho {
		goto a7
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = hp
	if hp != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
a7:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hq
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ap != 0 {
		goto dM
	}
	aR = 734
	aS = hq
	goto j
dL:
	dt = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hk {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hk + 1
dN:
	hl = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hl {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hl + 1
dO:
	du = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dt
	dv = 2
	dw = b + 64
	hm = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hm {
		bY = dw
		ba = a9
		bZ = dv
		goto J
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = hn
	if hn != 0 {
		bY = dw
		ba = a9
		bZ = dv
		goto J
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
	bY = dw
	ba = a9
	bZ = dv
	goto J
dM:
	oP = m.G11
	if ap == oP {
		goto a8
	}
	oQ = m.G12
	if ap == oQ {
		goto a8
	}
	oR = m.G5
	if ap != oR {
		goto dP
	}
a8:
	oS = m.G11
	ht = base.B2i32(ap != oS)
	b0 = ap
dQ:
	hu = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hu {
		goto a9
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hv
	if hv != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a9:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hw
	if ht != 0 {
		goto cy
	}
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[33])))
	dy = Fn1220(m, oV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dy
	if dy != 0 {
		goto dR
	}
	d = hw
	e = 735
	goto a
dP:
	hr = 0
	hs = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if !(hr <= hs) {
		d = hr
		e = 734
		goto a
	}
	oT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ht = base.B2i32(hs == 0)
	b0 = oT
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 9
	o = b
	p = dy
	goto c
cA:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hx
	hy = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[2])))
	dz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[34])))
	oX = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, oW, dz, oX)
	a = m.M
	if bb == hx {
		goto dS
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hz {
		F = bb
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hz + 1
	F = bb
ba:
	o1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	o2 = m.G28
	if o1 == o2 {
		goto dT
	}
	hG = b + 68
	bc = F
	hH = -2147483646
dU:
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o5
	o6 = Fn1223(m, bc, hG, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o6
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b1 == 0 {
		goto K
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hI {
		goto K
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hJ
	if hJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
K:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hL {
		goto bb
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hM
	if hM != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bb:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hN != 0 {
		goto dV
	}
	d = hK
	e = 736
	goto a
dS:
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto dW
	}
	oY = m.G15
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = m.Env.PyErr_GivenExceptionMatches(m, hA, oZ)
	a = m.M
	if o0 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	hB = Fn1230(m, dz)
	a = m.M
	if hB == 0 {
		goto z
	}
	F = hB
	goto ba
dT:
	dA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hC {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = hC + 1
dX:
	hD = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < hD {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = hD + 1
dY:
	hE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hE {
		goto bc
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hF
	if hF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bc:
	hG = b + 64
	bc = dB
	hH = 3
	goto dU
dV:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hO
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b2 == hO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hP {
		goto L
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hQ
	if hQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 10
	o = b
	p = hN
	goto c
cz:
	pa = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	pb = m.G28
	if pa == pb {
		goto dZ
	}
	b3 = b + 68
	bf = 0
	b4 = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	pc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	pe = Fn1223(m, pd, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pe
	Fn1203(m, bf)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hX = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < hX {
		goto bd
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = hY
	if hY != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bd:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hZ
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aq != 0 {
		goto d0
	}
	aR = 738
	aS = hZ
	goto j
dZ:
	dC = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hT {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hT + 1
d1:
	hU = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hU {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hU + 1
d2:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dC
	dE = 2
	dF = b + 64
	hV = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hV {
		b3 = dF
		bf = be
		b4 = dE
		goto M
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = hW
	if hW != 0 {
		b3 = dF
		bf = be
		b4 = dE
		goto M
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	b3 = dF
	bf = be
	b4 = dE
	goto M
d0:
	pf = m.G11
	if aq == pf {
		goto be
	}
	pg = m.G12
	if aq == pg {
		goto be
	}
	ph = m.G5
	if aq != ph {
		goto d3
	}
be:
	pi = m.G11
	h2 = base.B2i32(aq != pi)
	b5 = aq
d4:
	h3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h3 {
		goto bf
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = h4
	if h4 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bf:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h5
	if h2 != 0 {
		goto cv
	}
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h6
	h7 = 739
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[35])))
	T = Fn1220(m, pl)
	a = m.M
	if T == h6 {
		d = h5
		e = h7
		goto a
	}
	pm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pn = m.G28
	if pm == pn {
		goto d5
	}
	ic = b + 68
	bg = T
	id = -2147483646
d6:
	po = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = po
	pp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pp
	pq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pq
	pr = Fn1223(m, bg, ic, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1203(m, ps)
	a = m.M
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ig {
		goto bg
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ih
	if ih != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bg:
	bh = 0
	ii = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ii == bh {
		h = bh
		i = ie
		j = h7
		k = bh
		l = bh
		n = bh
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 11
	o = b
	p = ii
	goto c
d3:
	h0 = 0
	h1 = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if !(h0 <= h1) {
		d = h0
		e = 738
		goto a
	}
	pj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h2 = base.B2i32(h1 == 0)
	b5 = pj
	goto d4
d5:
	dH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(T)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < h8 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = h8 + 1
d7:
	h9 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < h9 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = h9 + 1
d8:
	ia = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ia {
		goto bh
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ib
	if ib != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bh:
	ic = b + 64
	bg = dI
	id = 3
	goto d6
cx:
	ij = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < ik {
		f = b
		goto b
	}
	pt = m.G5
	*(*int32)(unsafe.Add(a, uint32(pt))) = ik + 1
	f = b
	goto b
cw:
	pw = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	px = m.G28
	if pw == px {
		goto d9
	}
	b6 = b + 68
	bk = 0
	b7 = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	py = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	pA = Fn1223(m, pz, b6, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pA
	Fn1203(m, bk)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ip = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ip {
		goto bi
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = iq
	if iq != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
bi:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ir
	dO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dO != 0 {
		goto ea
	}
	aR = 742
	aS = ir
	goto j
d9:
	dJ = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	il = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < il {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = il + 1
eb:
	im = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < im {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = im + 1
ec:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	dL = 2
	dM = b + 64
	in = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < in {
		b6 = dM
		bk = bj
		b7 = dL
		goto N
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = io
	if io != 0 {
		b6 = dM
		bk = bj
		b7 = dL
		goto N
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	b6 = dM
	bk = bj
	b7 = dL
	goto N
ea:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dO
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	pB = m.G5
	if dO == pB {
		goto cq
	}
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[21])))
	aI = Fn1220(m, pD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	if aI == 0 {
		d = bl
		e = 744
		goto a
	}
	pE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	is = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < is {
		goto bj
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = it
	if it != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bj:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iu
	if pE == aI {
		goto aA
	}
	pF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+84))
	if -1 < pH {
		goto aA
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	iv = 745
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[36])))
	U = Fn1220(m, pJ)
	a = m.M
	if U == dP {
		d = dP
		e = iv
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pL = m.G28
	if pK == pL {
		goto ed
	}
	iA = b + 68
	bm = U
	iB = -2147483647
ee:
	pM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pN
	pO = Fn1223(m, bm, iA, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1203(m, pP)
	a = m.M
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iD {
		goto bk
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iE
	if iE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bk:
	bn = 0
	iF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if iF == bn {
		h = bn
		i = iC
		j = iv
		k = bn
		l = bn
		n = bn
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 12
	o = b
	p = iF
	goto c
ed:
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < iw {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iw + 1
ef:
	ix = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ix {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = ix + 1
eg:
	iy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iy {
		goto bl
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iz
	if iz != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bl:
	iA = b + 64
	bm = dR
	iB = 2
	goto ee
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1251(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 13
	o = b
	p = dS
	goto c
cs:
	b9 = m.Env.PyObject_GetIter(m, ar)
	a = m.M
	if b9 == 0 {
		d = bl
		e = b8
		goto a
	}
	pX = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(pX)+112))
	if iL != 0 {
		g = b9
		aJ = iL
		iT = -1
		goto ap
	}
	az = bl
	aA = b9
	goto h
cp:
	iQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < iR {
		f = b
		goto b
	}
	p6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(p6))) = iR + 1
	f = b
	goto b
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ko
	eA = 0
	h = eA
	i = eA
	j = b8
	k = eA
	l = v
	n = g
	goto d
ck:
	lc = 752
	ld = g
	goto ak
O:
	i1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i1 {
		goto bn
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i2
	if i2 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bn:
	qi = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[37])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	qj = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(qj)+72))
	if i4 == 0 {
		goto eh
	}
	qk = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, dY, i3)
	a = m.M
	x = qk
ei:
	dZ = 0
	i5 = 763
	if x == dZ {
		d = dZ
		e = i5
		goto a
	}
	qm = m.G11
	if x == qm {
		goto bo
	}
	qn = m.G12
	if x == qn {
		goto bo
	}
	qo = m.G5
	if x != qo {
		goto ej
	}
bo:
	qp = m.G11
	i8 = base.B2i32(x == qp)
ek:
	i9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < i9 {
		goto bp
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ja
	if ja != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bp:
	if i8 == 0 {
		goto el
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[38])))
	G = Fn1220(m, qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	jb = 764
	if G == d0 {
		d = d0
		e = jb
		goto a
	}
	qs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	qt = m.G28
	if qs == qt {
		goto em
	}
	at = G
	cb = -2147483647
	cc = b + 68
P:
	qu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qu
	qv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qv
	jg = Fn1223(m, at, cc, cb)
	a = m.M
	qw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1203(m, qw)
	a = m.M
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ji {
		goto bq
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jj
	if jj != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bq:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	if jg == aM {
		h = aM
		i = jh
		j = jb
		k = aM
		l = aM
		n = aM
		goto d
	}
	jk = 16
	Fn1251(m, l0+jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = jk
	o = b
	p = jg
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	goto O
ce:
	dX = m.T0[aJ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dX
	if dX != 0 {
		H = dX
		bt = as
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 == 0 {
		goto O
	}
	qf = m.G37
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = Fn1253(m, i0, qg)
	a = m.M
	if qh != 0 {
		goto en
	}
	az = 0
	aA = g
	goto h
as:
	*(*int32)(unsafe.Add(a, uint32(dW))) = iZ + 1
	ca = dW
	goto at
cf:
	if iW <= as {
		goto ar
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g+16+as<<2)))
	iY = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < iY {
		ca = dV
		goto at
	}
	dW = dV
	iZ = iY
	goto as
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
eh:
	ql = m.Env.PyObject_GetAttr(m, dY, i3)
	a = m.M
	x = ql
	goto ei
ej:
	i6 = 0
	i7 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if i6 <= i7 {
		i8 = i7
		goto ek
	}
	lY = 0
	lZ = i5
	l3 = i6
	l4 = x
	goto ai
el:
	qx = m.G1
	cd = 0
	qy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qz = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[39])))
	qA = m.Env.PyObject_HasAttrWithError(m, qy, qz)
	a = m.M
	switch qA + 1 {
	case 0:
		h = cd
		i = dZ
		j = 766
		k = cd
		l = cd
		n = cd
		goto d
	case 1:
		goto q
	default:
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d4
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[40])))
	jl = Fn1220(m, qC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jl
	if jl == d4 {
		jS = d4
		goto br
	}
	qD = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[41])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qE = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(qE)+72))
	if jn == 0 {
		goto eo
	}
	qF = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, d5, jm)
	a = m.M
	z = qF
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	d6 = 0
	d7 = 767
	if z == d6 {
		d = d6
		e = d7
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	qH = m.G10
	if d8 != qH {
		goto eq
	}
	jo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jo {
		V = z
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = jo + 1
	qI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bo = qI
Q:
	if bo == 0 {
		d = d6
		e = d7
		goto a
	}
	V = bo
er:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jp = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < jp {
		goto bs
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = jq
	if jq != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bs:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jr
	js = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	qW = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ju = Fn1461(m, b+64, 3, qW+59, jt<<25>>31+int32(uint32(jt)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ju
	if ju != 0 {
		goto es
	}
	ea = 0
	h = ea
	i = jr
	j = d7
	k = ea
	l = V
	n = ea
	goto d
em:
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d1
	aL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jc {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = jc + 1
et:
	jd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jd {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = jd + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	d2 = 2
	d3 = b + 64
	je = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < je {
		at = aL
		cb = d2
		cc = d3
		goto P
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jf
	if jf != 0 {
		at = aL
		cb = d2
		cc = d3
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	at = aL
	cb = d2
	cc = d3
	goto P
br:
	D = jS
	E = 767
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ej = *(*int32)(unsafe.Add(a, uint32(W)+4))
	q4 = m.G10
	if ej != q4 {
		goto ev
	}
	jH = *(*int32)(unsafe.Add(a, uint32(W)))
	if jH < 1073741824 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	ch = W
ex:
	jI = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rh
	ri = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ri
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	jJ = 64
	rj = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	aP = Fn1461(m, b+jJ, 3, rj+jJ, jK<<25>>31+int32(uint32(jK)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	bq = 768
	if aP == 0 {
		l8 = bq
		goto ag
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jL = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jL {
		goto bt
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jM
	if jM != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bt:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = el
	rk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rk
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	rl = m.G6
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	br = Fn1223(m, rm, b+56, -2147483647)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1203(m, rn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = el
	jN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jN {
		goto bu
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jO
	if jO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bu:
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jP
	if br == jP {
		d = el
		e = bq
		goto a
	}
	bs = 0
	Fn1264(m, br, bs, bs)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jQ {
		d = bs
		e = bq
		goto a
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jR
	if jR != 0 {
		d = bs
		e = bq
		goto a
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	d = bs
	e = bq
	goto a
eo:
	qG = m.Env.PyObject_GetAttr(m, d5, jm)
	a = m.M
	z = qG
	goto ep
eq:
	qJ = m.G26
	if d8 == qJ {
		qK = m.G26
		qL = *(*int32)(unsafe.Add(a, uint32(qK)+44))
		qM = m.T0[qL].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		bo = qM
		goto Q
	}
	qN = m.G27
	if d8 == qN {
		qO = m.G27
		qP = *(*int32)(unsafe.Add(a, uint32(qO)+44))
		qQ = m.T0[qP].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		bo = qQ
		goto Q
	}
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[0])))
	qT = m.Env.PyObject_Format(m, z, qS)
	a = m.M
	bo = qT
	goto Q
es:
	jv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jv {
		goto bv
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jw
	if jw != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bv:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	qX = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	qY = m.G28
	if qX == qY {
		goto ey
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bp = qZ
	ce = -2147483646
	cf = b + 56
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q0
	q1 = m.G52
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q2
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cg = Fn1223(m, q3, cf, ce)
	a = m.M
	Fn1203(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jB = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < jB {
		goto bw
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = jC
	if jC != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jD = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jD {
		goto bx
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = jE
	if jE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bx:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ei
	if cg == ei {
		jS = ei
		goto br
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jF {
		goto q
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jG
	if jG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto q
ey:
	aN = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jx {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = jx + 1
ez:
	jy = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jy {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = jy + 1
eA:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ec
	ee = 3
	ef = b + 52
	jz = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jz {
		bp = aN
		ce = ee
		cf = ef
		goto R
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = jA
	if jA != 0 {
		bp = aN
		ce = ee
		cf = ef
		goto R
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	bp = aN
	ce = ee
	cf = ef
	goto R
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	if aO != 0 {
		ch = aO
		goto ex
	}
	d = 0
	e = 768
	goto a
ev:
	q6 = m.G26
	if ej != q6 {
		goto eB
	}
	q7 = m.G26
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+44))
	q9 = m.T0[q8].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	aO = q9
	goto r
ew:
	*(*int32)(unsafe.Add(a, uint32(W))) = jH + 1
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = q5
	goto r
eB:
	ra = m.G27
	if ej == ra {
		rb = m.G27
		rc = *(*int32)(unsafe.Add(a, uint32(rb)+44))
		rd = m.T0[rc].(func(*base.Module, int32) int32)(m, W)
		a = m.M
		aO = rd
		goto r
	}
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[0])))
	rg = m.Env.PyObject_Format(m, W, rf)
	a = m.M
	aO = rg
	goto r
ci:
	v = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if v == 0 {
		ko = aK
		goto bm
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j7 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < j7 {
		goto by
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = j8
	if j8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
by:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ev
	ry = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ry)+112))
	ex = m.T0[ew].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ex
	if ex == ev {
		j9 = aK
		ka = ev
		goto eC
	}
	bv = m.T0[ew].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bv != 0 {
		goto eD
	}
	j9 = 0
	ka = 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j9
	kb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kb {
		goto bz
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kc
	if kc != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bz:
	kd = 0
	rz = Fn1462(m)
	a = m.M
	if rz != 0 {
		az = kd
		aA = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ka
	ke = m.G1
	if ex != 0 {
		goto eE
	}
	kf = 18628
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ke + kf
	rA = m.G38
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	rC = m.Env.PyErr_Format(m, rB, ke+37992, b+32)
	a = m.M
	az = kd
	aA = g
	goto h
av:
	*(*int32)(unsafe.Add(a, uint32(er))) = j4 + 1
	es = er
	goto aw
eG:
	ep = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ep
	j2 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < j2 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = j2 + 1
eH:
	eq = *(*int32)(unsafe.Add(a, uint32(H)+20))
	j3 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741824 <= j3 {
		es = eq
		goto aw
	}
	er = eq
	j4 = j3
	goto av
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	if bu < 3 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	rr = m.G1
	rs = m.G38
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_Format(m, rt, rr+88972, b)
	a = m.M
	az = 0
	aA = g
	goto h
ch:
	jZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if jZ == 2 {
		goto eG
	}
	bu = jZ
	goto au
eI:
	eo = 0
	if bu < eo {
		az = eo
		aA = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	j0 = m.G1
	if bu != 0 {
		goto eJ
	}
	j1 = 18628
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j0 + j1
	rv = m.G38
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_Format(m, rw, j0+37992, b+16)
	a = m.M
	az = eo
	aA = g
	goto h
eJ:
	j1 = 89434
	goto eK
eD:
	rD = m.T0[ew].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	rE = Fn1463(m, rD)
	a = m.M
	if rE < 0 {
		ko = bv
		goto bm
	}
	kg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kg {
		ci = bv
		goto F
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kh
	if kh != 0 {
		ci = bv
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ci = bv
	goto F
eE:
	kf = 89434
	goto eF
cl:
	rO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1203(m, rO)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	rP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1203(m, rP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cj
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1203(m, rQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	aK = cj
	as = bt
	goto cd
cn:
	ey = m.Env.PyObject_GetIter(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ey
	km = 753
	ez = 0
	if ey == ez {
		r = km
		s = ez
		t = g
		goto f
	}
	rN = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(rN)+112))
	if kn == 0 {
		r = km
		s = ez
		t = g
		goto f
	}
	ck = -1
	au = kn
	q = g
	bx = aJ
	by = bt
	goto p
co:
	*(*int32)(unsafe.Add(a, uint32(bw))) = kk + 1
	kl = 0
	ck = kl
	au = kl
	q = g
	bx = aJ
	by = bt
	goto p
eL:
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k7
	sj = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[46])))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sk = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(sk)+72))
	if k9 == k7 {
		goto eM
	}
	sl = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, eJ, k8)
	a = m.M
	cu = sl
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cu
	if cu != 0 {
		goto eO
	}
	r = 756
	s = 0
	t = q
	goto f
S:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ku = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < ku {
		goto bA
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kv
	if kv != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < kx {
		goto eP
	}
	rY = m.G5
	*(*int32)(unsafe.Add(a, uint32(rY))) = kx + 1
eP:
	if cm == 0 {
		goto T
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ky {
		goto T
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kz
	if kz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
T:
	kA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kA {
		goto bB
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kB
	if kB != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bB:
	kC = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cn = *(*int32)(unsafe.Add(a, uint32(kC)))
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(kC))) = rZ
	co = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cn == 0 {
		goto U
	}
	kD = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kD {
		goto U
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kE
	if kE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
U:
	if cp == 0 {
		goto V
	}
	kF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kF {
		goto V
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kG
	if kG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
V:
	if co == 0 {
		f = b
		goto b
	}
	kH = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kH {
		f = b
		goto b
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kI
	if kI != 0 {
		f = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	f = b
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eB
	goto S
b8:
	cl = m.T0[au].(func(*base.Module, int32) int32)(m, bz)
	a = m.M
	if cl == 0 {
		goto eQ
	}
	kJ = cl
	cq = av
	kK = cl
	goto ca
am:
	*(*int32)(unsafe.Add(a, uint32(eE))) = ks + 1
	eF = eE
	goto an
b9:
	if kp <= av {
		goto al
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bz+av<<2+16)))
	kr = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kr {
		eF = eD
		goto an
	}
	eE = eD
	ks = kr
	goto am
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cl
	kt = m.Env.PyErr_Occurred(m)
	a = m.M
	if kt == 0 {
		goto S
	}
	rV = m.G37
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = Fn1253(m, kt, rW)
	a = m.M
	if rX == 0 {
		r = 753
		s = 0
		t = q
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
cb:
	kP = m.Env.PyErr_Occurred(m)
	a = m.M
	if kP == 0 {
		goto eR
	}
	r2 = m.G15
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_GivenExceptionMatches(m, kP, r3)
	a = m.M
	if r4 == 0 {
		goto eS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	eI = Fn1230(m, eH)
	a = m.M
	if eI != 0 {
		I = eI
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eI
	r = 754
	s = 0
	t = q
	goto f
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kK
	lc = 754
	ld = q
	goto ak
cc:
	kR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kR {
		goto bC
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kS
	if kS != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bC:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if kQ == 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	kT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kT {
		kU = aw
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = kT + 1
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kU = r6
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kU
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r7
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[47])))
	kV = 0
	w = m.Env.PyObject_VectorcallMethod(m, r9, b+64, int32(-2147483646), kV)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cs == kV {
		goto W
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kW {
		goto W
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kX
	if kX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if w != 0 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	ax = 755
	X = q
	goto l
bD:
	k4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < k4 {
		goto bE
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = k5
	if k5 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bE:
	k6 = 0
	if k3 == k6 {
		av = cq
		eB = k6
		goto b7
	}
	goto eL
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	kZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kZ {
		k0 = aw
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = kZ + 1
	se = *(*int32)(unsafe.Add(a, uint32(c)+32))
	k0 = se
eW:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	sf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = sg
	sh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = sh
	si = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = si
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cq
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ct == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < k1 {
		goto X
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = k2
	if k2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 15
	o = b
	p = k0
	goto c
eV:
	sa = m.G11
	if w == sa {
		goto bF
	}
	sb = m.G12
	if w == sb {
		goto bF
	}
	sc = m.G5
	if w != sc {
		goto eX
	}
bF:
	sd = m.G11
	k3 = base.B2i32(w == sd)
	goto bD
eX:
	kY = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= kY {
		k3 = kY
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	r = 755
	s = w
	t = q
	goto f
eM:
	sm = m.Env.PyObject_GetAttr(m, eJ, k8)
	a = m.M
	cu = sm
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	sn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sn
	so = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = so
	sp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = sq
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cq
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cv == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	la = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < la {
		goto Y
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lb
	if lb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 14
	o = b
	p = cu
	goto c
g:
	lQ = 0
	ab = lQ
	ac = Z
	ad = aa
	ae = lQ
	goto o
b4:
	su = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	sv = *(*int32)(unsafe.Add(a, uint32(su)+84))
	if -1 < sv {
		goto s
	}
	if -1 < lo {
		goto s
	}
	sw = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if sw&1073741824 == 0 {
		goto s
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if sx&64 == 0 {
		goto s
	}
	lp = 1
	if Y == A {
		bB = lp
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if eK == 0 {
		goto eY
	}
	lq = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	if 1 <= lq {
		goto eZ
	}
	lu = 0
e0:
	eO = lu
	goto aj
s:
	sz = m.Env.PyErr_GivenExceptionMatches(m, Y, A)
	a = m.M
	eO = sz
	goto aj
m:
	lu = bB
	goto e0
eY:
	eN = Y
e1:
	if eN == 0 {
		goto e2
	}
	lt = *(*int32)(unsafe.Add(a, uint32(eN)+128))
	if lt != A {
		eN = lt
		goto e1
	}
	bB = lp
	goto m
eZ:
	eL = eK + 16
	eM = lq + -1
e3:
	lr = *(*int32)(unsafe.Add(a, uint32(eL)))
	ls = base.B2i32(lr == A)
	if lr == A {
		bB = ls
		goto m
	}
	if eM != 0 {
		eL = eL + 4
		eM = eM + -1
		goto e3
	}
	bB = ls
	goto m
e2:
	sy = m.G18
	bB = base.B2i32(A == sy)
	goto m
b6:
	sG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sG
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	u = Fn1223(m, aQ, b+68, -2147483647)
	a = m.M
	if u == cz {
		ab = y
		ac = cz
		ad = B
		ae = aQ
		goto o
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lw {
		goto bG
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lx
	if lx != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bG:
	eQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	sH = m.G10
	if eQ != sH {
		goto e4
	}
	ly = *(*int32)(unsafe.Add(a, uint32(u)))
	if ly <= 1073741823 {
		goto e5
	}
	C = u
Z:
	eS = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = sU
	sV = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sV
	sW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	lB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	sX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	sY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(C)+16))
	lD = 25
	lE = 31
	lF = 2
	lG = 7
	bC = Fn1461(m, b+64, 5, sX+sY+39, lC<<(uint(lD)%32)>>(uint(lE)%32)+int32(uint32(lC)>>(uint(lF)%32))&lG|(lB<<(uint(lD)%32)>>(uint(lE)%32)+int32(uint32(lB)>>(uint(lF)%32))&lG))
	a = m.M
	if bC != 0 {
		goto e6
	}
	ab = y
	ac = cz
	ad = B
	ae = C
	goto o
bH:
	if 1073741823 < eR {
		C = cB
		goto Z
	}
	lA = eR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lA
	if lA != 0 {
		C = cB
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	C = cB
	goto Z
e4:
	sI = m.G26
	if eQ != sI {
		goto e7
	}
	sJ = m.G26
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+44))
	sL = m.T0[sK].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	cA = sL
bI:
	if cA != 0 {
		goto e8
	}
	ab = y
	ac = u
	ad = B
	ae = 0
	goto o
e5:
	lz = ly + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = lz
	cB = u
	eR = lz
	goto bH
e7:
	sM = m.G27
	if eQ == sM {
		sN = m.G27
		sO = *(*int32)(unsafe.Add(a, uint32(sN)+44))
		sP = m.T0[sO].(func(*base.Module, int32) int32)(m, u)
		a = m.M
		cA = sP
		goto bI
	}
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[0])))
	sS = m.Env.PyObject_Format(m, u, sR)
	a = m.M
	cA = sS
	goto bI
e8:
	sT = *(*int32)(unsafe.Add(a, uint32(u)))
	cB = cA
	eR = sT
	goto bH
e6:
	lH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lH {
		goto bJ
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lI
	if lI != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bJ:
	lJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lJ {
		goto bK
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lK
	if lK != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bK:
	lL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	sZ = m.G6
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	bD = Fn1223(m, s0, b+56, -2147483647)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lM {
		goto bL
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = lN
	if lN != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bL:
	if bD == 0 {
		Z = lL
		aa = B
		goto g
	}
	bE = 0
	Fn1264(m, bD, bE, bE)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lO {
		Z = bE
		aa = B
		goto g
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = lP
	if lP != 0 {
		Z = bE
		aa = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	Z = bE
	aa = B
	goto g
}
func Fn2214(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn2183(m, b)
	a = m.M
	h = 0
	Fn2183(m, h)
	a = m.M
	i = m.G1
	Fn2215(m, i+68628, 2146, i+741)
	a = m.M
	return h
}
func Fn3720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cu, nm, b, eZ, nn, no, e0, c, np, nq, g, e1, e2, nr, dn, ns int32
	var bH, e3, e4, nt, nu, nv, e5, do, a4, nw, e6, nx, e7, ny, nz, v int32
	var e8, e9, fa, fb, nA, nB, fc, fd, dp, fe, ff, fg, nC, f, fh, cv int32
	var cw, an, nD, nE, nF, nG, fi, fj, fk, fl, nH, dq, nI, bI, fm, fn int32
	var nJ, nK, nL, fo, ao, nM, fp, nN, fq, nO, nP, w, dr, fr, fs, ft int32
	var nQ, nR, fu, fv, ds, fw, fx, fy, nS, ay, dt, nT, nU, nV, nW, fz int32
	var fA, nX, fB, cx, fC, fD, fE, nY, fF, fG, nZ, n0, fH, du, fI, fJ int32
	var n1, bo, fK, fL, n2, n3, n4, n5, fM, fN, fO, fP, fQ, n6, dv, n7 int32
	var bJ, fR, fS, n8, n9, oa, fT, dw, a5, ob, fU, oc, fV, od, oe, ap int32
	var fW, fX, fY, of, og, cy, dx, fZ, f0, f1, f2, bK, f3, f4, f5, f6 int32
	var oh, cz, f7, f8, f9, ga, gb, cA, gc, gd, oi, ge, gf, oj, ok, gg int32
	var dy, gh, gi, ol, bp, gj, gk, om, on, oo, op, gl, gm, gn, gp, a6 int32
	var gq, oq, gr, or, gs, os, ot, a7, gt, gu, ou, az, gv, ov, ow, ox int32
	var gw, gx, gy, gz, gA, gB, gC, dz, gD, oy, gE, gF, a8, oz, gG, gH int32
	var oA, oB, gI, t, gJ, oC, gK, gL, gM, a9, dA, gN, gO, dB, oD, dC int32
	var aA, oE, cB, dD, gP, gQ, gR, gS, gT, bL, gU, gV, dE, oF, cC, gW int32
	var gX, gY, gZ, d, dF, g0, g1, cD, oG, dG, ba, oH, g2, dH, g3, dI int32
	var g4, oI, cE, bb, bc, g5, oJ, dJ, oK, bM, g6, g7, oL, oM, oN, g8 int32
	var dK, oO, oP, dL, dM, g9, ha, bd, oQ, hb, oR, hc, oS, oT, ah, hd int32
	var he, hf, hg, oU, hh, oV, oW, hi, bq, cF, hj, hk, br, hl, hm, cG int32
	var cH, aq, oX, oY, oZ, bN, dN, o0, hn, o1, ho, o2, o3, ai, dO, hp int32
	var hq, hr, o4, o5, hs, cI, ht, hu, dP, hv, hw, aB, o6, o7, aC, o8 int32
	var hx, o9, hy, pa, pb, dQ, hz, hA, cJ, hB, pc, pd, hC, e, dR, hD int32
	var hE, bO, hF, hG, dS, pe, pf, aD, pg, hH, ph, hI, pi, pj, dT, hJ int32
	var hK, hL, pk, hM, dU, hN, hO, cK, hP, hQ, pl, pm, pn, cL, hR, hS int32
	var po, hT, hU, pp, hV, pq, pr, cM, hW, hX, ps, pt, aE, aF, pu, hY int32
	var pv, hZ, pw, px, aj, h0, h1, py, pz, bs, bP, h2, h3, dV, dW, h4 int32
	var h5, bQ, be, cN, cO, pA, h6, h7, bR, bt, h8, pB, pC, h9, ia, ib int32
	var dX, pD, ic, cP, dY, dZ, id, ie, bf, o, p, q, ar, as, at, au int32
	var bg, aG, pE, pF, ig, pG, d0, ih, d1, ii, d2, ij, cQ, d3, ik, pH int32
	var pI, pJ, il, im, d4, pK, pL, cR, in, io, ip, iq, G, ir, is, pM int32
	var pN, it, iu, cS, iv, pO, d5, d6, iw, pP, ix, d7, iy, iz, bS, pQ int32
	var pR, pS, pT, d8, iA, iB, pU, pV, pW, cT, iC, d9, iD, ea, iE, iF int32
	var iG, eb, ec, ed, ee, iH, iI, u, ef, iJ, iK, iL, pX, pY, cU, bu int32
	var iM, pZ, p0, bT, p1, p2, iN, iO, j, H, cV, iP, p3, p4, p5, aH int32
	var iQ, p6, iR, p7, iS, p8, p9, I, iT, iU, iV, qa, qb, iW, iX, eg int32
	var iY, iZ, i0, qc, eh, i1, i2, bv, ei, qd, qe, aI, qf, i3, qg, i4 int32
	var qh, qi, ak, i5, i6, i7, qj, qk, ql, i8, i9, ej, aJ, ja, jb, jc int32
	var ek, jd, el, qm, bw, je, em, jf, jg, qn, jh, ji, bh, bU, bx, en int32
	var jj, qo, x, jk, jl, jm, jn, jo, qp, eo, qq, bV, jp, jq, qr, qs int32
	var qt, jr, av, qu, js, qv, jt, qw, qx, J, ju, jv, jw, qy, qz, jx int32
	var jy, ep, jz, jA, jB, qA, al, bW, jC, jD, jE, jF, qB, eq, qC, bX int32
	var jG, jH, qD, qE, qF, jI, aw, qG, jJ, qH, jK, qI, qJ, K, jL, jM int32
	var jN, qK, qL, jO, jP, er, jQ, jR, jS, qM, bi, jT, jU, jV, qN, qO int32
	var jW, jX, jY, qP, bY, jZ, j0, qQ, j1, j2, qR, j3, qS, qT, cW, j4 int32
	var j5, j6, es, qU, et, cX, eu, ev, j7, j8, j9, qV, qW, ka, kb, kc int32
	var ew, qX, kd, ex, cY, ey, ez, eA, l, by, cZ, bj, aK, qY, qZ, ke int32
	var q0, eB, kf, eC, kg, kh, eD, c0, eE, ki, q1, q2, q3, kj, kk, k int32
	var c1, c2, q4, q5, aL, q6, kl, q7, km, q8, q9, L, kn, ko, kp, ra int32
	var rb, kq, kr, eF, ks, kt, ku, rc, bk, eG, rd, re, aM, rf, kv, rg int32
	var kw, rh, ri, N, kx, ky, kz, rj, rk, kA, kB, eH, kC, kD, kE, rl int32
	var n, kF, kG, bz, rm, rn, aN, ro, kH, rp, kI, rq, rr, O, kJ, kK int32
	var kL, rs, rt, kM, kN, eI, kO, kP, kQ, ru, aO, rv, rw, rx, ry, kR int32
	var kS, rz, c3, kT, kU, kV, rA, rB, aP, rC, kW, rD, kX, rE, rF, P int32
	var kY, kZ, k0, rG, rH, k1, k2, eJ, k3, k4, k5, rI, bl, k6, k7, k8 int32
	var k9, rJ, rK, rL, c4, la, lb, rM, lc, ld, rN, le, rO, rP, c5, lf int32
	var lg, lh, li, lj, lk, ll, lm, ln, lo, c6, c7, c8, c9, da, lp, lq int32
	var lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, bA, bB, bC, bD, bE int32
	var bF, lC, lD, lE, lF, bZ, b0, b1, b2, b3, b4, b5, lG, lH, lI, lJ int32
	var lK, b6, b7, b8, b9, ca, cb, cc, cd, eK, eL, lL, lM, rQ, rR, rS int32
	var rT, rU, db, lN, dc, dd, de, eM, aQ, aR, aS, aT, lO, lP, lQ, lR int32
	var lS, lT, lU, lV, lW, bG, y, z, Q, A, B, C, D, E, F, R int32
	var aU, S, df, lX, lY, lZ, l5, l6, l7, l8, l9, ma, dg, mb, mc, dh int32
	var md, me, mf, eN, eO, rV, ce, ax, mg, mh, mi, mj, rW, rX, rY, rZ int32
	var r0, eP, mk, ml, r1, r2, eQ, mm, di, mn, mo, mp, mq, cf, dj, mr int32
	var ms, eR, r3, aV, aW, aX, aY, aZ, a0, a1, a2, a3, r4, mt, r5, eS int32
	var r6, cg, mu, mv, r7, r8, r9, mw, eT, mx, bm, sa, my, sb, mz, sc int32
	var sd, T, mA, mB, mC, mD, se, sf, mE, mF, eU, mG, mH, mI, sg, eV int32
	var mJ, mK, ch, mL, h, i, eW, eX, eY, bn, mM, am, U, V, W, r int32
	var s, X, Y, Z, aa, ab, ac, ad, ae, af, ag, dk, mN, mO, mP, mQ int32
	var dl, mR, mS, dm, mT, mU, mV, ci, cj, ck, mW, mX, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl int32
	_, _, _ = pT, pW, rU
	cu = 0
	nm = m.G0
	b = nm - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < eZ {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eZ + 1
b8:
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[51])))
	e0 = 0
	c = Fn3474(m, no, e0, e0)
	a = m.M
	if c != 0 {
		goto b9
	}
	mM = 1082
ca:
	am = 0
	U = am
	V = l1
	W = am
	r = b
	s = cu
	X = am
	Y = c
	Z = mM
	aa = am
	ab = am
	ac = am
	ad = am
	ae = am
	af = am
	ag = am
b:
	dk = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if dk == 0 {
		goto o
	}
	mN = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < mN {
		goto o
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = mO
	if mO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	mP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mP {
		goto p
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mQ
	if mQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	dl = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if dl == 0 {
		goto q
	}
	mR = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < mR {
		goto q
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = mS
	if mS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
q:
	dm = *(*int32)(unsafe.Add(a, uint32(r)+68))
	if dm == 0 {
		goto r
	}
	mT = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < mT {
		goto r
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = mU
	if mU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
r:
	mV = m.G1
	Fn3477(m, mV+50768, Z, mV+1979)
	a = m.M
	ci = U
	cj = V
	ck = W
	mW = r
	mX = 0
	cl = X
	cm = Y
	cn = aa
	co = ab
	cp = ac
	cq = ad
	cr = ae
	cs = af
	ct = ag
cb:
	if cm == 0 {
		goto s
	}
	mY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mY {
		goto s
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mZ
	if mZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
s:
	if cn == 0 {
		goto t
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < m0 {
		goto t
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = m1
	if m1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
t:
	if cl == 0 {
		goto u
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < m2 {
		goto u
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = m3
	if m3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
u:
	if ck == 0 {
		goto v
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < m4 {
		goto v
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = m5
	if m5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
v:
	if co == 0 {
		goto w
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < m6 {
		goto w
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = m7
	if m7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
w:
	if ct == 0 {
		goto x
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < m8 {
		goto x
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = m9
	if m9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
x:
	if cs == 0 {
		goto y
	}
	na = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < na {
		goto y
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nb
	if nb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
y:
	if cr == 0 {
		goto z
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < nc {
		goto z
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nd
	if nd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
z:
	if cq == 0 {
		goto A
	}
	ne = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ne {
		goto A
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = nf
	if nf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
A:
	if cp == 0 {
		goto B
	}
	ng = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ng {
		goto B
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = nh
	if nh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
B:
	if ci == 0 {
		goto C
	}
	ni = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ni {
		goto C
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = nj
	if nj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
C:
	if cj == 0 {
		goto D
	}
	nk = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < nk {
		goto D
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = nl
	if nl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
D:
	m.G0 = mW + 80
	return mX
b9:
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[52])))
	g = m.Env.PyNumber_Add(m, l0, nq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g == 0 {
		mM = 1084
		goto ca
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e1
	e2 = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[53])))
	dn = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[54])))
	ns = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, nr, dn, ns)
	a = m.M
	if bH == e1 {
		goto cc
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < e3 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = e3 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	a4 = bH
ce:
	nw = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[55])))
	nx = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if e7 == 0 {
		goto cf
	}
	ny = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, a4, e6)
	a = m.M
	v = ny
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	e8 = 1085
	if v != 0 {
		goto ch
	}
	cv = 0
	cw = e8
E:
	an = 0
	U = an
	V = l1
	W = an
	r = b
	s = cv
	X = an
	Y = c
	Z = cw
	aa = g
	ab = an
	ac = an
	ad = an
	ae = an
	af = an
	ag = an
	goto b
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	nD = m.G11
	if f == nD {
		goto ae
	}
	nE = m.G12
	if f == nE {
		goto ae
	}
	nF = m.G5
	if f != nF {
		goto cj
	}
ae:
	nG = m.G11
	fk = base.B2i32(f == nG)
ck:
	if fk == 0 {
		goto g
	}
	fl = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[53])))
	dq = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[54])))
	nI = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, nH, dq, nI)
	a = m.M
	if bI == 0 {
		goto cl
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fm {
		ao = bI
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fm + 1
	ao = bI
af:
	nM = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[55])))
	nN = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if fq == 0 {
		goto cm
	}
	nO = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, ao, fp)
	a = m.M
	w = nO
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	dr = 1087
	if w == 0 {
		h = ao
		i = dr
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fr {
		goto ag
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fs
	if fs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ft {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ft + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	fu = m.Env.PyObject_VectorcallMethod(m, nR, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(w)))
	if fv < 1073741824 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ay = fu
cq:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dt
	if ay == dt {
		h = dt
		i = dr
		goto a
	}
	nT = m.G11
	if ay == nT {
		goto ah
	}
	nU = m.G12
	if ay == nU {
		goto ah
	}
	nV = m.G5
	if ay != nV {
		goto cr
	}
ah:
	nW = m.G11
	fB = base.B2i32(ay != nW)
	cx = ay
cs:
	fC = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fC {
		goto ai
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = fD
	if fD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ai:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fE
	if fB == fE {
		goto g
	}
	nY = m.G5
	if l3 == nY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l3
	fF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < fF {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = fF + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	fG = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	fH = 0
	du = m.Env.PyObject_VectorcallMethod(m, n0, b+48, int32(-2147483645), fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = du
	fI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < fI {
		bo = du
		goto ak
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = fJ
	if fJ != 0 {
		bo = du
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bo = n1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if bo != 0 {
		goto cu
	}
	h = fH
	i = 1089
a:
	eW = 0
	eX = h
	eY = i
al:
	bn = 0
	U = eW
	V = l1
	W = bn
	r = b
	s = eX
	X = f
	Y = c
	Z = eY
	aa = g
	ab = bn
	ac = bn
	ad = bn
	ae = bn
	af = bn
	ag = bn
	goto b
cc:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto am
	}
	nt = m.G15
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_GivenExceptionMatches(m, e4, nu)
	a = m.M
	if nv != 0 {
		goto cv
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e5
	cv = e5
	cw = 1085
	goto E
am:
	do = Fn3501(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = do
	if do != 0 {
		a4 = do
		goto ce
	}
	cv = 0
	cw = 1085
	goto E
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
cf:
	nz = m.Env.PyObject_GetAttr(m, a4, e6)
	a = m.M
	v = nz
	goto cg
ch:
	e9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e9 {
		goto an
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fa
	if fa != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fb {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fb + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	fc = m.Env.PyObject_VectorcallMethod(m, nB, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fd {
		f = fc
		goto cx
	}
	dp = fd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	if dp != 0 {
		ff = dp
		goto cy
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fe {
		goto ao
	}
	ff = fe
cy:
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fg
	if fg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = nC
cx:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fh
	if f != 0 {
		goto ci
	}
	cv = fh
	cw = e8
	goto E
cj:
	fi = 0
	fj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fi <= fj {
		fk = fj
		goto ck
	}
	h = fi
	i = 1087
	goto a
ap:
	h = 0
	i = 1087
	goto a
g:
	oi = m.G5
	if l3 == oi {
		goto aq
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ge {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ge + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	gf = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	gg = 0
	dy = m.Env.PyObject_VectorcallMethod(m, ok, b+48, int32(-2147483644), gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dy
	gh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < gh {
		bp = dy
		goto ar
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = gi
	if gi != 0 {
		bp = dy
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	ol = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bp = ol
ar:
	if bp != 0 {
		goto cA
	}
	h = gg
	i = 1094
	goto a
cl:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto cB
	}
	nJ = m.G15
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_GivenExceptionMatches(m, fn, nK)
	a = m.M
	if nL == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fo = Fn3501(m, dq)
	a = m.M
	if fo == 0 {
		goto ap
	}
	ao = fo
	goto af
cm:
	nP = m.Env.PyObject_GetAttr(m, ao, fp)
	a = m.M
	w = nP
	goto cn
cp:
	ds = fv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ds
	if ds == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fx = ds
cD:
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fy
	if fy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
as:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ay = nS
	goto cq
cC:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fw {
		goto as
	}
	fx = fw
	goto cD
cr:
	fz = 0
	fA = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if fA < fz {
		h = fz
		i = dr
		goto a
	}
	nX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fB = base.B2i32(fA == 0)
	cx = nX
	goto cs
aj:
	n2 = m.G11
	if l2 == n2 {
		goto at
	}
	n3 = m.G12
	if l2 == n3 {
		goto at
	}
	n4 = m.G5
	if l2 != n4 {
		goto cE
	}
at:
	n5 = m.G11
	fO = base.B2i32(l2 == n5)
cF:
	if fO != 0 {
		goto g
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fP
	fQ = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[53])))
	dv = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[54])))
	n7 = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, n6, dv, n7)
	a = m.M
	if bJ == fP {
		goto cG
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fR {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fR + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	a5 = bJ
cI:
	ob = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[61])))
	oc = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(oc)+72))
	if fV == 0 {
		goto cJ
	}
	od = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, a5, fU)
	a = m.M
	ap = od
cK:
	fW = 1091
	if ap != 0 {
		goto cL
	}
	h = 0
	i = fW
	goto a
cu:
	fK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fK {
		goto au
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fL
	if fL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto aj
cE:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if fM <= fN {
		fO = fN
		goto cF
	}
	h = fM
	i = 1090
	goto a
cG:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto av
	}
	n8 = m.G15
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, fS, n9)
	a = m.M
	if oa != 0 {
		goto cM
	}
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fT
	h = fT
	i = 1091
	goto a
av:
	dw = Fn3501(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
	if dw != 0 {
		a5 = dw
		goto cI
	}
	h = 0
	i = 1091
	goto a
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
cJ:
	oe = m.Env.PyObject_GetAttr(m, a5, fU)
	a = m.M
	ap = oe
	goto cK
cL:
	fX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fX {
		goto aw
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fY
	if fY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	of = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	og = m.G28
	if of == og {
		goto cN
	}
	bK = ap
	f3 = 0
	f4 = b + 52
	f5 = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f3
	f6 = 0
	oh = Fn3502(m, bK, f4, f5, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oh
	cz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cz == f6 {
		goto F
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < f7 {
		goto F
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = f8
	if f8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
F:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ga {
		goto ax
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gb
	if gb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ax:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cA == 0 {
		h = f9
		i = fW
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gc {
		goto ay
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gd
	if gd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto g
cN:
	cy = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cy
	dx = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fZ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fZ + 1
cP:
	f0 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < f0 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = f0 + 1
cQ:
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto az
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	bK = dx
	f3 = cy
	f4 = b + 48
	f5 = 2
	goto cO
aq:
	om = m.G11
	if l2 == om {
		goto aA
	}
	on = m.G12
	if l2 == on {
		goto aA
	}
	oo = m.G5
	if l2 != oo {
		goto cR
	}
aA:
	op = m.G11
	gn = base.B2i32(l2 == op)
cS:
	gp = 0
	if gn == gp {
		goto cT
	}
	a6 = 0
	aV = gp
	aW = l1
	aX = a6
	aY = a6
	aZ = a6
	a0 = a6
	a1 = a6
	a2 = a6
	a3 = a6
h:
	r4 = m.G5
	if l4 != r4 {
		goto cU
	}
	ch = g
cV:
	mL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mL {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = mL + 1
cW:
	ci = aV
	cj = aW
	ck = aX
	mW = b
	mX = ch
	cl = f
	cm = c
	cn = ch
	co = aY
	cp = aZ
	cq = a0
	cr = a1
	cs = a2
	ct = a3
	goto cb
cA:
	gj = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gj {
		goto aB
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gk
	if gk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto aq
cR:
	gl = 0
	gm = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if gl <= gm {
		gn = gm
		goto cS
	}
	h = gl
	i = 1097
	goto a
cT:
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gq {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gq + 1
cX:
	oq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[62])))
	or = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gs == 0 {
		goto cY
	}
	os = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, c, gr)
	a = m.M
	a7 = os
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	gt = 0
	if a7 != 0 {
		goto c0
	}
	eW = gt
	eX = c
	eY = 1099
	goto al
cY:
	ot = m.Env.PyObject_GetAttr(m, c, gr)
	a = m.M
	a7 = ot
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	gu = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ou
	az = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	if az == 0 {
		gD = c
		goto c1
	}
	gv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gv {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gv + 1
c2:
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[65])))
	ox = m.Env.PyObject_VectorcallMethod(m, ow, b+48, int32(-2147483645), az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ox
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gw {
		goto aC
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gx
	if gx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	gy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gy {
		goto aD
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gz
	if gz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aD:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gB {
		goto aE
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gC
	if gC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dz != 0 {
		goto c3
	}
	gD = gA
c1:
	eW = gt
	eX = gD
	eY = 1098
	goto al
c3:
	oy = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[66])))
	a8 = m.Env.X_PyType_Lookup(m, gE, gF)
	a = m.M
	if a8 == 0 {
		goto c4
	}
	oz = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(oz)+136))
	if gG != 0 {
		goto c5
	}
	gH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gH {
		t = a8
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gH + 1
	t = a8
aF:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gJ
	oC = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[67])))
	a9 = m.Env.X_PyType_Lookup(m, gL, gM)
	a = m.M
	if a9 == gJ {
		goto c6
	}
	dA = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(dA)+136))
	if gN != 0 {
		goto c7
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gO {
		dC = dA
		aA = a9
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gO + 1
	dC = dA
	aA = a9
aG:
	oE = m.G28
	if dC == oE {
		goto c8
	}
	gT = 0
	bL = aA
	gU = b + 52
	gV = -2147483648
c9:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gT
	oF = Fn3502(m, bL, gU, gV, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oF
	cC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cC == dE {
		goto G
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gW {
		goto G
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gX
	if gX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gY = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gY {
		goto aH
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gZ
	if gZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aH:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d == 0 {
		goto H
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g0 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < g0 {
		goto aI
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = g1
	if g1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(cD)+92))
	dG = oG
da:
	ba = *(*int32)(unsafe.Add(a, uint32(dG)))
	if ba == 0 {
		goto db
	}
	oH = m.G5
	if ba != oH {
		goto dc
	}
db:
	g2 = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if g2 != 0 {
		dG = g2
		goto da
	}
	dH = 0
	cE = dH
	bb = dH
	bc = dH
dd:
	g5 = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[53])))
	dJ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[54])))
	oK = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, oJ, dJ, oK)
	a = m.M
	if bM == 0 {
		goto de
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g6 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = g6 + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bd = bM
dg:
	oQ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[55])))
	oR = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if hc == 0 {
		goto dh
	}
	oS = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, bd, hb)
	a = m.M
	ah = oS
di:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	hd = 1100
	if ah != 0 {
		goto dj
	}
	cG = 0
	cH = hd
I:
	aq = 0
	y = aq
	z = l1
	Q = aq
	A = aq
	B = aq
	C = aq
	D = aq
	E = aq
	F = aq
	R = cG
	aU = cH
	S = aq
d:
	df = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if df == 0 {
		goto J
	}
	lX = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < lX {
		goto J
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = lY
	if lY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
J:
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lZ
	if Q == lZ {
		goto K
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < l5 {
		goto K
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = l6
	if l6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	if R == 0 {
		goto L
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < l7 {
		goto L
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = l8
	if l8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	if S == 0 {
		goto M
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < l9 {
		goto M
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ma
	if ma != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dg == 0 {
		goto N
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mb {
		goto N
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mc
	if mc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
N:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dh == 0 {
		goto O
	}
	md = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < md {
		goto O
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = me
	if me != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
O:
	mf = m.G1
	Fn3477(m, mf+50768, aU, mf+1979)
	a = m.M
	Fn3478(m, cD, b+72, b+68, b+76)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eO
	rV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rV
	ce = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if ce == 0 {
		goto P
	}
	ax = Fn3494(m, t, ce, 0)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mg {
		goto aJ
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = mh
	if mh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aJ:
	mi = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < mi {
		goto aK
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = mj
	if mj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aK:
	if ax == 0 {
		goto P
	}
	rW = m.G11
	if ax == rW {
		goto aL
	}
	rX = m.G12
	if ax == rX {
		goto aL
	}
	rY = m.G5
	if ax != rY {
		goto dk
	}
aL:
	rZ = m.G11
	eP = base.B2i32(ax == rZ)
dl:
	mk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mk {
		goto aM
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ml
	if ml != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aM:
	if eP < 0 {
		goto P
	}
	if eP != 0 {
		goto dm
	}
	r1 = m.Env.PyThreadState_Get(m)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3522(m, r1, eN, eO, r2)
	a = m.M
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eQ
P:
	mm = *(*int32)(unsafe.Add(a, uint32(cD)+92))
	di = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = cE
	if di == 0 {
		goto Q
	}
	mn = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < mn {
		goto Q
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = mo
	if mo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
Q:
	if bb == 0 {
		goto R
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mp {
		goto R
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mq
	if mq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
R:
	cf = 0
	dj = 1098
	if bc == cf {
		U = y
		V = z
		W = d
		r = b
		s = cf
		X = f
		Y = c
		Z = dj
		aa = g
		ab = A
		ac = B
		ad = C
		ae = D
		af = E
		ag = F
		goto b
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mr {
		U = y
		V = z
		W = d
		r = b
		s = cf
		X = f
		Y = c
		Z = dj
		aa = g
		ab = A
		ac = B
		ad = C
		ae = D
		af = E
		ag = F
		goto b
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ms
	if ms != 0 {
		U = y
		V = z
		W = d
		r = b
		s = cf
		X = f
		Y = c
		Z = dj
		aa = g
		ab = A
		ac = B
		ad = C
		ae = D
		af = E
		ag = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	U = y
	V = z
	W = d
	r = b
	s = cf
	X = f
	Y = c
	Z = dj
	aa = g
	ab = A
	ac = B
	ad = C
	ae = D
	af = E
	ag = F
	goto b
aN:
	h = 0
	i = 1098
	goto a
c5:
	gI = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, a8, dz, gE)
	a = m.M
	if gI != 0 {
		t = gI
		goto aF
	}
	goto aN
c4:
	oA = m.G4
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	m.Env.PyErr_SetObject(m, oB, gF)
	a = m.M
	goto aN
dn:
	oX = m.G5
	if l4 != oX {
		goto do
	}
	aB = l1
S:
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[54])))
	aC = Fn3481(m, o7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	if aC == 0 {
		eM = br
		goto T
	}
	o8 = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[55])))
	o9 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if hy == 0 {
		goto dp
	}
	pa = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, aC, hx)
	a = m.M
	dQ = pa
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dQ
	if dQ == 0 {
		eM = br
		goto T
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hz {
		goto aO
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hA
	if hA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hB = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < hB {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = hB + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[68])))
	hC = 0
	e = m.Env.PyObject_VectorcallMethod(m, pd, b+48, int32(-2147483646), hC)
	a = m.M
	Fn3459(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hC
	dR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hD = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < hD {
		goto aP
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = hE
	if hE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aP:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	if e == bO {
		eM = bO
		goto T
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hF {
		goto aQ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hG
	if hG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aQ:
	dS = 1104
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[54])))
	aD = Fn3481(m, pf)
	a = m.M
	if aD == 0 {
		aR = e
		aS = bO
		aT = dS
		goto c
	}
	pg = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[69])))
	ph = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(ph)+72))
	if hI == 0 {
		goto ds
	}
	pi = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, aD, hH)
	a = m.M
	dT = pi
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dT
	if dT != 0 {
		goto du
	}
	lS = e
	lT = 0
	lU = bO
	lV = dS
	lW = aD
dv:
	bG = 0
	y = bG
	z = lS
	Q = lT
	A = bq
	B = bG
	C = bG
	D = bG
	E = bG
	F = bG
	R = lU
	aU = lV
	S = lW
	goto d
H:
	dL = 0
	dM = 1098
	g9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g9 {
		h = dL
		i = dM
		goto a
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ha
	if ha != 0 {
		h = dL
		i = dM
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = dL
	i = dM
	goto a
c6:
	oO = m.G4
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	m.Env.PyErr_SetObject(m, oP, gM)
	a = m.M
	goto H
c7:
	dB = m.T0[gN].(func(*base.Module, int32, int32, int32) int32)(m, a9, gK, gL)
	a = m.M
	if dB == 0 {
		goto H
	}
	oD = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = oD
	aA = dB
	goto aG
c8:
	cB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	dD = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gP {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gP + 1
dw:
	gQ = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < gQ {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = gQ + 1
dx:
	gR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gR {
		goto aR
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gS
	if gS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aR:
	gT = cB
	bL = dD
	gU = b + 48
	gV = 1
	goto c9
dc:
	g3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < g3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = g3 + 1
dy:
	dI = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < g4 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = g4 + 1
dz:
	oI = m.Env.PyException_GetTraceback(m, ba)
	a = m.M
	cE = ba
	bb = dI
	bc = oI
	goto dd
de:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto aS
	}
	oL = m.G15
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = m.Env.PyErr_GivenExceptionMatches(m, g7, oM)
	a = m.M
	if oN != 0 {
		goto dA
	}
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g8
	cG = g8
	cH = 1100
	goto I
aS:
	dK = Fn3501(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK
	if dK != 0 {
		bd = dK
		goto dg
	}
	cG = 0
	cH = 1100
	goto I
dA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
dh:
	oT = m.Env.PyObject_GetAttr(m, bd, hb)
	a = m.M
	ah = oT
	goto di
dj:
	he = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < he {
		goto aT
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hf
	if hf != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	hg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hg {
		hh = ah
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = hg + 1
	oU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hh = oU
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hh
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[68])))
	hi = 0
	bq = m.Env.PyObject_VectorcallMethod(m, oW, b+48, int32(-2147483646), hi)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cF == hi {
		goto U
	}
	hj = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hj {
		goto U
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = hk
	if hk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
U:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	hl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hl {
		goto aU
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hm
	if hm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if bq != 0 {
		goto dn
	}
	cG = br
	cH = hd
	goto I
aV:
	lS = lO
	lT = lP
	lU = lQ
	lV = lR
	lW = 0
	goto dv
c:
	lO = aR
	lP = 0
	lQ = aS
	lR = aT
	goto aV
T:
	aQ = 0
	y = aQ
	z = aB
	Q = aQ
	A = bq
	B = aQ
	C = aQ
	D = aQ
	E = aQ
	F = aQ
	R = eM
	aU = 1103
	S = aQ
	goto d
i:
	lO = dc
	lP = dd
	lQ = 0
	lR = de
	goto aV
do:
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[54])))
	bN = Fn3481(m, oZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	dN = 1102
	if bN == 0 {
		aR = l1
		aS = br
		aT = dN
		goto c
	}
	o0 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[55])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(o1)+72))
	if ho == 0 {
		goto dC
	}
	o2 = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, bN, hn)
	a = m.M
	ai = o2
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	if ai == 0 {
		aR = l1
		aS = br
		aT = dN
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hp = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hp {
		goto aW
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = hq
	if hq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hr {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = hr + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[70])))
	hs = 0
	cI = m.Env.PyObject_VectorcallMethod(m, o5, b+48, int32(-2147483645), hs)
	a = m.M
	Fn3459(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ht {
		goto aX
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hu
	if hu != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aX:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP
	if cI == dP {
		dc = l1
		dd = dP
		de = dN
		goto i
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hv {
		aB = cI
		goto S
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hw
	if hw != 0 {
		aB = cI
		goto S
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	aB = cI
	goto S
dC:
	o3 = m.Env.PyObject_GetAttr(m, bN, hn)
	a = m.M
	ai = o3
	goto dD
dp:
	pb = m.Env.PyObject_GetAttr(m, aC, hx)
	a = m.M
	dQ = pb
	goto dq
ds:
	pj = m.Env.PyObject_GetAttr(m, aD, hH)
	a = m.M
	dT = pj
	goto dt
du:
	hJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hJ {
		goto aY
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hK
	if hK != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aY:
	hL = 0
	pk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hM = Fn3661(m, bq, pk)
	a = m.M
	if hM < hL {
		dc = e
		dd = hL
		de = dS
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hN = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < hN {
		goto aZ
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = hO
	if hO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
aZ:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cK
	if hM == cK {
		goto V
	}
	hP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hP {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hP + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	hQ = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[71])))
	pn = m.Env.PyObject_VectorcallMethod(m, pm, b+48, int32(-2147483645), hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pn
	Fn3459(m, d)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cL != 0 {
		goto dG
	}
	aR = e
	aS = hQ
	aT = 1105
	goto c
V:
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[54])))
	aE = Fn3481(m, pt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = 1108
	if aE == 0 {
		dc = e
		dd = cK
		de = aF
		goto i
	}
	pu = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[72])))
	pv = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(pv)+72))
	if hZ == 0 {
		goto dH
	}
	pw = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, aE, hY)
	a = m.M
	aj = pw
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	if aj == 0 {
		dc = e
		dd = cK
		de = aF
		goto i
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h0 {
		goto a0
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h1
	if h1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	py = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	pz = m.G28
	if py == pz {
		goto dJ
	}
	bQ = 0
	be = aj
	cN = b + 52
	cO = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bQ
	pA = Fn3502(m, be, cN, cO, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pA
	Fn3459(m, bQ)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < h6 {
		goto a1
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = h7
	if h7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a1:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bt == bR {
		aR = e
		aS = bR
		aT = aF
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	pB = m.G20
	if h8 == pB {
		goto dK
	}
	pC = m.G21
	if h8 != pC {
		goto dL
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	h9 = 0
	ia = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ia {
		cP = h9
		dY = h9
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ia + 1
	ib = 0
	cP = ib
	dY = ib
a2:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	id = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < id {
		goto a3
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ie
	if ie != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
a3:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	o = bf
	p = bq
	q = bf
	ar = bf
	as = bf
	at = bf
	au = bf
	bg = dY
dM:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cP != 0 {
		goto dN
	}
	pE = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	pF = m.G20
	ig = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if pE != pF {
		goto dO
	}
	if ig <= bg {
		goto j
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(pG+bg<<2)))
	ih = *(*int32)(unsafe.Add(a, uint32(d0)))
	if ih < 1073741824 {
		d2 = d0
		ij = ih
		goto a4
	}
	cQ = d0
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cQ
	G = cQ
	ir = bg + 1
dP:
	is = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pM = m.G21
	if is == pM {
		goto dQ
	}
	pN = m.G20
	if is != pN {
		goto dR
	}
	it = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if it != 3 {
		bS = it
		goto a6
	}
	iu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < iv {
		d5 = iu
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = iv + 1
	pO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	d5 = pO
dS:
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < iw {
		ix = d5
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = iw + 1
	pP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ix = pP
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(ix)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(d7)))
	if iy <= 1073741823 {
		iF = iy
		iG = cS
		eb = d7
		goto a7
	}
	ec = cS
	ed = d7
a8:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iH = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < iH {
		goto a9
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = iI
	if iI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	j = ec
	H = ed
X:
	Fn3459(m, au)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3459(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn3459(m, as)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iP {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iP + 1
dU:
	Fn3459(m, ar)
	a = m.M
	p3 = m.G5
	if l4 == p3 {
		bv = j
		goto dV
	}
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[54])))
	aH = Fn3481(m, p5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	iQ = 0
	if aH == iQ {
		goto Y
	}
	p6 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[55])))
	p7 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(p7)+72))
	if iS == 0 {
		goto dW
	}
	p8 = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, aH, iR)
	a = m.M
	I = p8
dX:
	if I == 0 {
		goto Y
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iT {
		goto ba
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iU
	if iU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	iV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iV {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = iV + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	iW = m.Env.PyObject_VectorcallMethod(m, qb, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iX {
		eh = iW
		goto dZ
	}
	eg = iX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		iZ = eg
		goto d0
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iY {
		goto bb
	}
	iZ = iY
d0:
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i0
	if i0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bb:
	qc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eh = qc
dZ:
	if eh == 0 {
		goto Y
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < i1 {
		goto bc
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = i2
	if i2 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bv = eh
dV:
	ei = 0
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[54])))
	aI = Fn3481(m, qe)
	a = m.M
	if aI == ei {
		lG = ei
		goto bd
	}
	qf = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[55])))
	qg = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(qg)+72))
	if i4 == 0 {
		goto d1
	}
	qh = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, aI, i3)
	a = m.M
	ak = qh
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	if ak != 0 {
		goto d3
	}
	lH = aI
	lI = ei
	lJ = 1112
d4:
	b6 = o
	b7 = lH
	b8 = p
	b9 = q
	ca = bv
	cb = lI
	cc = lJ
	cd = 0
k:
	y = b6
	z = e
	Q = b7
	A = b8
	B = b9
	C = ca
	D = H
	E = cV
	F = j
	R = cb
	aU = cc
	S = cd
	goto d
dG:
	hR = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hR {
		goto be
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = hS
	if hS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	po = m.G5
	if l3 == po {
		goto V
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < hT {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hT + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	hU = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pp
	hV = 0
	pq = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[58])))
	pr = m.Env.PyObject_VectorcallMethod(m, pq, b+48, int32(-2147483645), hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pr
	Fn3459(m, l3)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cM == 0 {
		aR = e
		aS = hV
		aT = 1107
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hW {
		goto bf
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hX
	if hX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto V
dH:
	px = m.Env.PyObject_GetAttr(m, aE, hY)
	a = m.M
	aj = px
	goto dI
dJ:
	bs = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h2 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = h2 + 1
d6:
	h3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h3 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = h3 + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	dV = 2
	dW = b + 48
	h4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h4 {
		bQ = bP
		be = bs
		cN = dW
		cO = dV
		goto W
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = h5
	if h5 != 0 {
		bQ = bP
		be = bs
		cN = dW
		cO = dV
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	bQ = bP
	be = bs
	cN = dW
	cO = dV
	goto W
dL:
	dX = m.Env.PyObject_GetIter(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dX
	if dX == 0 {
		aR = e
		aS = bR
		aT = aF
		goto c
	}
	pD = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(pD)+112))
	if ic == 0 {
		aR = e
		aS = bR
		aT = aF
		goto c
	}
	cP = ic
	dY = -1
	goto a2
l:
	lN = 0
	y = o
	z = e
	Q = lN
	A = p
	B = q
	C = ar
	D = as
	E = at
	F = au
	R = db
	aU = aF
	S = lN
	goto d
bg:
	db = 0
	goto l
Z:
	lL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lL {
		goto bh
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lM
	if lM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bh:
	rQ = Fn3691(m)
	a = m.M
	if rQ != 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eK
	rR = m.G1
	rS = m.G38
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = m.Env.PyErr_Format(m, rT, rR+37992, b+32)
	a = m.M
d8:
	y = o
	z = e
	Q = 0
	A = p
	B = q
	C = ar
	D = as
	E = at
	F = au
	R = 0
	aU = aF
	S = bu
	goto d
Y:
	lK = 0
	b6 = o
	b7 = lK
	b8 = p
	b9 = q
	ca = j
	cb = iQ
	cc = 1111
	cd = lK
	goto k
bd:
	lH = 0
	lI = lG
	lJ = 1112
	goto d4
f:
	b6 = bZ
	b7 = b0
	b8 = b1
	b9 = b2
	ca = aJ
	cb = b3
	cc = b4
	cd = b5
	goto k
bi:
	bZ = bx
	b0 = lD
	b1 = bh
	b2 = x
	b3 = lE
	b4 = lF
	b5 = 0
	goto f
bj:
	lD = 0
	lE = lC
	lF = 1114
	goto bi
bk:
	lC = 0
	goto bj
e:
	bZ = bA
	b0 = bB
	b1 = bC
	b2 = bD
	b3 = bE
	b4 = bF
	b5 = 0
	goto f
bl:
	bA = lx
	bB = 0
	bC = ly
	bD = lz
	bE = lA
	bF = lB
	goto e
aa:
	lx = al
	ly = bh
	lz = x
	lA = bW
	lB = 1115
	goto bl
bm:
	y = lq
	z = e
	Q = lr
	A = lw
	B = ls
	C = aJ
	D = H
	E = cV
	F = j
	R = lt
	aU = lu
	S = lv
	goto d
m:
	lp = 0
	lq = c6
	lr = lp
	ls = c7
	lt = c8
	lu = c9
	lv = lp
	lw = da
	goto bm
bn:
	lo = 0
	lq = et
	lr = lo
	ls = eu
	lt = lo
	lu = 1119
	lv = el
	lw = ev
	goto bm
bo:
	bA = by
	bB = c2
	bC = l
	bD = k
	bE = 0
	bF = 1120
	goto e
bp:
	ln = 0
	b6 = lj
	b7 = ln
	b8 = lk
	b9 = ll
	ca = aJ
	cb = ln
	cc = lm
	cd = el
	goto k
bq:
	bZ = bk
	b0 = lh
	b1 = l
	b2 = k
	b3 = eG
	b4 = li
	b5 = 0
	goto f
br:
	lh = 0
	li = 1121
	goto bq
bs:
	bA = n
	bB = bz
	bC = l
	bD = k
	bE = 0
	bF = 1122
	goto e
d9:
	bA = n
	bB = bz
	bC = l
	bD = k
	bE = 0
	bF = 1123
	goto e
j:
	il = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < il {
		goto bt
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = im
	if im != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bt:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	Fn3459(m, bb)
	a = m.M
	Fn3459(m, cE)
	a = m.M
	Fn3459(m, bc)
	a = m.M
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[75])))
	cR = Fn3494(m, t, pL, d4)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < in {
		goto bu
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = io
	if io != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bu:
	if cR != 0 {
		goto ea
	}
	U = o
	V = e
	W = d
	r = b
	s = d4
	X = f
	Y = c
	Z = 1098
	aa = g
	ab = p
	ac = q
	ad = ar
	ae = as
	af = at
	ag = au
	goto b
dN:
	d3 = m.T0[cP].(func(*base.Module, int32) int32)(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d3
	if d3 != 0 {
		G = d3
		ir = bg
		goto dP
	}
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto j
	}
	pH = m.G37
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = Fn3521(m, ik, pI)
	a = m.M
	if pJ == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
a4:
	*(*int32)(unsafe.Add(a, uint32(d2))) = ij + 1
	cQ = d2
	goto a5
dO:
	if ig <= bg {
		goto j
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aG+bg<<2+16)))
	ii = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < ii {
		cQ = d1
		goto a5
	}
	d2 = d1
	ij = ii
	goto a4
ea:
	ip = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ip {
		aV = o
		aW = e
		aX = d
		aY = p
		aZ = q
		a0 = ar
		a1 = as
		a2 = at
		a3 = au
		goto h
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = iq
	if iq != 0 {
		aV = o
		aW = e
		aX = d
		aY = p
		aZ = q
		a0 = ar
		a1 = as
		a2 = at
		a3 = au
		goto h
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	aV = o
	aW = e
	aX = d
	aY = p
	aZ = q
	a0 = ar
	a1 = as
	a2 = at
	a3 = au
	goto h
dR:
	u = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if u == 0 {
		goto bg
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < iJ {
		goto bv
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = iK
	if iK != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bv:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iL
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(pY)+112))
	bu = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bu != 0 {
		goto eb
	}
	eK = pX + 18628
	eL = iL
	goto Z
a7:
	*(*int32)(unsafe.Add(a, uint32(eb))) = iF + 1
	ec = iG
	ed = eb
	goto a8
ec:
	cT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	iC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < iC {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = iC + 1
ed:
	d9 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d9
	iD = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iD {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iD + 1
ee:
	ea = *(*int32)(unsafe.Add(a, uint32(G)+24))
	iE = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741824 <= iE {
		ec = cT
		ed = ea
		goto a8
	}
	iF = iE
	iG = cT
	eb = ea
	goto a7
a6:
	if bS < 4 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	pQ = m.G1
	pR = m.G38
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_Format(m, pS, pQ+88972, b)
	a = m.M
	db = 0
	goto l
dQ:
	iz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if iz == 3 {
		goto ec
	}
	bS = iz
	goto a6
ef:
	d8 = 0
	if bS < d8 {
		db = d8
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bS
	iA = m.G1
	if bS == 1 {
		goto eg
	}
	iB = 18628
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iA + iB
	pU = m.G38
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_Format(m, pV, iA+37992, b+16)
	a = m.M
	db = d8
	goto l
eg:
	iB = 89434
	goto eh
eb:
	iM = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iM
	pZ = m.G1
	if iM == 0 {
		eK = pZ + 89434
		eL = 1
		goto Z
	}
	p0 = m.G1
	bT = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bT == 0 {
		eK = p0 + 18628
		eL = 2
		goto Z
	}
	p1 = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	p2 = Fn3690(m, p1, 3)
	a = m.M
	if !(0 <= p2) {
		y = o
		z = e
		Q = bT
		A = p
		B = q
		C = ar
		D = as
		E = at
		F = au
		R = u
		aU = aF
		S = bu
		goto d
	}
	iN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iN {
		j = bu
		H = bT
		goto X
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iO
	if iO != 0 {
		j = bu
		H = bT
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = bu
	H = bT
	goto X
dW:
	p9 = m.Env.PyObject_GetAttr(m, aH, iR)
	a = m.M
	I = p9
	goto dX
d1:
	qi = m.Env.PyObject_GetAttr(m, aI, i3)
	a = m.M
	ak = qi
	goto d2
d3:
	i5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < i5 {
		goto bw
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = i6
	if i6 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bw:
	i7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i7 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = i7 + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[68])))
	ql = m.Env.PyObject_VectorcallMethod(m, qk, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ql
	Fn3459(m, ak)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i8 {
		goto bx
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = i9
	if i9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bx:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ == ej {
		lG = ej
		goto bd
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ja {
		goto by
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jb
	if jb != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
by:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jc
	ek = m.Env.PySequence_List(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ek
	if ek == 0 {
		jd = 0
		b6 = o
		b7 = jd
		b8 = p
		b9 = q
		ca = aJ
		cb = jc
		cc = 1113
		cd = jd
		goto k
	}
	el = 0
	qm = m.Env.PyList_Sort(m, ek)
	a = m.M
	if !(el <= qm) {
		lj = o
		lk = p
		ll = q
		lm = 1113
		goto bp
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	je = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < je {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = je + 1
	em = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jf = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jf {
		goto ab
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jg
	if jg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	qn = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if 1 <= qn {
		goto ej
	}
	et = o
	cX = bw
	eu = q
	ev = p
ek:
	j7 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < j7 {
		goto bz
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = j8
	if j8 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	qV = m.G20
	if j9 == qV {
		goto el
	}
	qW = m.G21
	if j9 != qW {
		goto em
	}
el:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	ka = 0
	kb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kb {
		ex = ka
		cY = ka
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kb + 1
	kc = 0
	ex = kc
	cY = kc
bA:
	ey = et
	ez = eu
	eA = ex
	l = ev
bB:
	by = ey
	cZ = ez
	bj = eA
en:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cY != 0 {
		goto eo
	}
	qY = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	qZ = m.G20
	ke = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if qY != qZ {
		goto ep
	}
	if ke <= bj {
		goto n
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(q0+bj<<2)))
	kf = *(*int32)(unsafe.Add(a, uint32(eB)))
	if kf < 1073741824 {
		kh = kf
		eD = eB
		goto bC
	}
	c0 = eB
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c0
	k = c0
	c1 = bj + 1
eq:
	Fn3459(m, cZ)
	a = m.M
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c2
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[54])))
	aL = Fn3481(m, q5)
	a = m.M
	if aL == c2 {
		goto bo
	}
	q6 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[55])))
	q7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	km = *(*int32)(unsafe.Add(a, uint32(q7)+72))
	if km == 0 {
		goto er
	}
	q8 = m.T0[km].(func(*base.Module, int32, int32) int32)(m, aL, kl)
	a = m.M
	L = q8
es:
	if L != 0 {
		goto et
	}
	bA = by
	bB = c2
	bC = l
	bD = k
	bE = aL
	bF = 1120
	goto e
ej:
	jh = 0
	ji = bw
	bh = p
	bU = q
	bx = o
	en = jh
	jj = jh
eu:
	qo = *(*int32)(unsafe.Add(a, uint32(ji)+12))
	x = *(*int32)(unsafe.Add(a, uint32(qo+en)))
	jk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jk {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jk + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if bU == 0 {
		goto ac
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jl {
		goto ac
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = jm
	if jm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ac:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jn
	jo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[53])))
	eo = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[54])))
	qq = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, qp, eo, qq)
	a = m.M
	if bV == jn {
		goto ew
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jp {
		av = bV
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = jp + 1
	av = bV
bE:
	qu = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[55])))
	qv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if jt == 0 {
		goto ex
	}
	qw = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, av, js)
	a = m.M
	J = qw
ey:
	if J != 0 {
		goto ez
	}
	lD = av
	lE = 0
	lF = 1114
	goto bi
eA:
	et = al
	cX = es
	eu = x
	ev = bi
	goto ek
ew:
	jq = m.Env.PyErr_Occurred(m)
	a = m.M
	if jq == 0 {
		goto eB
	}
	qr = m.G15
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = m.Env.PyErr_GivenExceptionMatches(m, jq, qs)
	a = m.M
	if qt == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	jr = Fn3501(m, eo)
	a = m.M
	if jr == 0 {
		goto bk
	}
	av = jr
	goto bE
ex:
	qx = m.Env.PyObject_GetAttr(m, av, js)
	a = m.M
	J = qx
	goto ey
ez:
	ju = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ju {
		goto bF
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jv
	if jv != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bF:
	jw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jw {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = jw + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	jx = m.Env.PyObject_VectorcallMethod(m, qz, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jy {
		al = jx
		goto eD
	}
	ep = jy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ep
	if ep != 0 {
		jA = ep
		goto eE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jz {
		goto bG
	}
	jA = jz
eE:
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jB
	if jB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bG:
	qA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	al = qA
eD:
	bW = 0
	if al == bW {
		lC = bW
		goto bj
	}
	if bx == 0 {
		goto ad
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jC {
		goto ad
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jD
	if jD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ad:
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jE
	jF = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[53])))
	eq = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[54])))
	qC = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, qB, eq, qC)
	a = m.M
	if bX == jE {
		goto eF
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jG {
		aw = bX
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = jG + 1
	aw = bX
bH:
	qG = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[55])))
	qH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(qH)+72))
	if jK == 0 {
		goto eG
	}
	qI = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, aw, jJ)
	a = m.M
	K = qI
eH:
	if K != 0 {
		goto eI
	}
	bZ = al
	b0 = 0
	b1 = bh
	b2 = x
	b3 = bW
	b4 = 1115
	b5 = aw
	goto f
eF:
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH == 0 {
		goto eJ
	}
	qD = m.G15
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = m.Env.PyErr_GivenExceptionMatches(m, jH, qE)
	a = m.M
	if qF == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eJ:
	jI = Fn3501(m, eq)
	a = m.M
	if jI == 0 {
		goto aa
	}
	aw = jI
	goto bH
eG:
	qJ = m.Env.PyObject_GetAttr(m, aw, jJ)
	a = m.M
	K = qJ
	goto eH
eI:
	jL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jL {
		goto bI
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jM
	if jM != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bI:
	jN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jN {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = jN + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	jO = m.Env.PyObject_VectorcallMethod(m, qL, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jP {
		bi = jO
		goto eL
	}
	er = jP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = er
	if er != 0 {
		jR = er
		goto eM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jQ {
		goto bJ
	}
	jR = jQ
eM:
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jS
	if jS != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bJ:
	qM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bi = qM
eL:
	if bi == 0 {
		goto aa
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jT {
		goto bK
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jU
	if jU != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jV {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jV + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	jW = m.Env.PyObject_VectorcallMethod(m, qO, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jX {
		bY = jW
		goto eO
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jY
	if jY != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
eP:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bY = qP
eO:
	if bY == 0 {
		c6 = al
		c7 = x
		c8 = bW
		c9 = 1116
		da = bi
		goto m
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jZ {
		goto bL
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = j0
	if j0 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	qQ = m.G5
	if l3 == qQ {
		goto bM
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < j1 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j1 + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	j2 = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qR
	j3 = 0
	qS = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[58])))
	qT = m.Env.PyObject_VectorcallMethod(m, qS, b+48, int32(-2147483645), j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qT
	Fn3459(m, l3)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cW != 0 {
		goto eR
	}
	c6 = al
	c7 = x
	c8 = j3
	c9 = 1118
	da = bi
	goto m
bM:
	j6 = jj + 1
	es = *(*int32)(unsafe.Add(a, uint32(b)+68))
	qU = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if j6 < qU {
		ji = es
		bh = bi
		bU = x
		bx = al
		en = en + 4
		jj = j6
		goto eu
	}
	goto eA
eR:
	j4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < j4 {
		goto bN
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = j5
	if j5 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto bM
em:
	ew = m.Env.PyObject_GetIter(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ew
	if ew == 0 {
		goto bn
	}
	qX = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(qX)+112))
	if kd == 0 {
		goto bn
	}
	ex = -1
	cY = kd
	goto bA
eS:
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[54])))
	aP = Fn3481(m, rB)
	a = m.M
	if aP == 0 {
		goto bO
	}
	rC = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[55])))
	rD = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(rD)+72))
	if kX == 0 {
		goto eT
	}
	rE = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, aP, kW)
	a = m.M
	P = rE
eU:
	if P != 0 {
		goto eV
	}
	bA = n
	bB = bz
	bC = l
	bD = k
	bE = aP
	bF = 1123
	goto e
n:
	kj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kj {
		goto bP
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kk
	if kk != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	o = by
	p = l
	q = cZ
	ar = aJ
	as = H
	at = cV
	au = j
	bg = ir
	goto dM
eo:
	eE = m.T0[cY].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eE
	if eE != 0 {
		k = eE
		c1 = bj
		goto eq
	}
	ki = m.Env.PyErr_Occurred(m)
	a = m.M
	if ki == 0 {
		goto n
	}
	q1 = m.G37
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = Fn3521(m, ki, q2)
	a = m.M
	if q3 != 0 {
		goto eW
	}
	lj = by
	lk = l
	ll = cZ
	lm = 1119
	goto bp
bC:
	*(*int32)(unsafe.Add(a, uint32(eD))) = kh + 1
	c0 = eD
	goto bD
ep:
	if ke <= bj {
		goto n
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aK+bj<<2+16)))
	kg = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kg {
		c0 = eC
		goto bD
	}
	kh = kg
	eD = eC
	goto bC
eW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
er:
	q9 = m.Env.PyObject_GetAttr(m, aL, kl)
	a = m.M
	L = q9
	goto es
et:
	kn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kn {
		goto bQ
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ko
	if ko != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bQ:
	kp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kp {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = kp + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	kq = m.Env.PyObject_VectorcallMethod(m, rb, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kr {
		bk = kq
		goto eY
	}
	eF = kr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eF
	if eF != 0 {
		kt = eF
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ks {
		goto bR
	}
	kt = ks
eZ:
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ku
	if ku != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bR:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bk = rc
eY:
	if bk == 0 {
		goto bo
	}
	Fn3459(m, by)
	a = m.M
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eG
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[54])))
	aM = Fn3481(m, re)
	a = m.M
	if aM == eG {
		goto br
	}
	rf = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[55])))
	rg = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(rg)+72))
	if kw == 0 {
		goto e0
	}
	rh = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, aM, kv)
	a = m.M
	N = rh
e1:
	if N != 0 {
		goto e2
	}
	lh = aM
	li = 1121
	goto bq
e0:
	ri = m.Env.PyObject_GetAttr(m, aM, kv)
	a = m.M
	N = ri
	goto e1
e2:
	kx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kx {
		goto bS
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ky
	if ky != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bS:
	kz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kz {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = kz + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	kA = m.Env.PyObject_VectorcallMethod(m, rk, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kB {
		n = kA
		goto e4
	}
	eH = kB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eH
	if eH != 0 {
		kD = eH
		goto e5
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kC {
		goto bT
	}
	kD = kC
e5:
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kE
	if kE != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bT:
	rl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = rl
e4:
	if n == 0 {
		goto br
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kF {
		goto bU
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kG
	if kG != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bU:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	rm = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[54])))
	aN = Fn3481(m, rn)
	a = m.M
	if aN == bz {
		goto bs
	}
	ro = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[55])))
	rp = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(rp)+72))
	if kI == 0 {
		goto e6
	}
	rq = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, aN, kH)
	a = m.M
	O = rq
e7:
	if O != 0 {
		goto e8
	}
	bZ = n
	b0 = bz
	b1 = l
	b2 = k
	b3 = 0
	b4 = 1122
	b5 = aN
	goto f
e6:
	rr = m.Env.PyObject_GetAttr(m, aN, kH)
	a = m.M
	O = rr
	goto e7
e8:
	kJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kJ {
		goto bV
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kK
	if kK != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bV:
	kL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kL {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = kL + 1
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	kM = m.Env.PyObject_VectorcallMethod(m, rt, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kN {
		aO = kM
		goto fa
	}
	eI = kN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eI
	if eI != 0 {
		kP = eI
		goto fb
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kO {
		goto bW
	}
	kP = kO
fb:
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kQ
	if kQ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bW:
	ru = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aO = ru
fa:
	if aO == 0 {
		goto bs
	}
	rv = m.G11
	if aO == rv {
		goto bX
	}
	rw = m.G12
	if aO == rw {
		goto bX
	}
	rx = m.G5
	if aO != rx {
		goto fc
	}
bX:
	ry = m.G11
	c3 = aO
	kT = base.B2i32(aO != ry)
fd:
	kU = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < kU {
		goto bY
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = kV
	if kV != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if kT != 0 {
		by = n
		cZ = k
		bj = c1
		goto en
	}
	goto eS
fc:
	kR = 0
	kS = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	if !(kR <= kS) {
		lx = n
		ly = l
		lz = k
		lA = kR
		lB = 1122
		goto bl
	}
	rz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c3 = rz
	kT = base.B2i32(kS == 0)
	goto fd
bO:
	goto d9
eT:
	rF = m.Env.PyObject_GetAttr(m, aP, kW)
	a = m.M
	P = rF
	goto eU
eV:
	kY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kY {
		goto bZ
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kZ
	if kZ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bZ:
	k0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < k0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = k0 + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	k1 = m.Env.PyObject_VectorcallMethod(m, rH, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < k2 {
		bl = k1
		goto ff
	}
	eJ = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eJ
	if eJ != 0 {
		k4 = eJ
		goto fg
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < k3 {
		goto b0
	}
	k4 = k3
fg:
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = k5
	if k5 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b0:
	rI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bl = rI
ff:
	if bl == 0 {
		goto bO
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < k6 {
		goto b1
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = k7
	if k7 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k8 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k8 + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	k9 = 0
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[71])))
	rL = m.Env.PyObject_VectorcallMethod(m, rK, b+48, int32(-2147483645), k9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rL
	Fn3459(m, d)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c4 == 0 {
		c6 = n
		c7 = k
		c8 = k9
		c9 = 1124
		da = bl
		goto m
	}
	la = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < la {
		goto b2
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = lb
	if lb != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	rM = m.G5
	if l3 == rM {
		ey = n
		ez = k
		eA = c1
		l = bl
		goto bB
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < lc {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = lc + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	ld = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rN
	le = 0
	rO = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[58])))
	rP = m.Env.PyObject_VectorcallMethod(m, rO, b+48, int32(-2147483645), le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rP
	Fn3459(m, l3)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c5 == 0 {
		c6 = n
		c7 = k
		c8 = le
		c9 = 1126
		da = bl
		goto m
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lf {
		goto b3
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = lg
	if lg != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ey = n
	ez = k
	eA = c1
	l = bl
	goto bB
dm:
	Fn3459(m, eN)
	a = m.M
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eR
	Fn3459(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eR
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3459(m, r3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eR
	Fn3479(m, cD, bb, cE, bc)
	a = m.M
	aV = y
	aW = z
	aX = d
	aY = A
	aZ = B
	a0 = C
	a1 = D
	a2 = E
	a3 = F
	goto h
dk:
	r0 = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	eP = r0
	goto dl
cU:
	mt = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[53])))
	eS = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[54])))
	r6 = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, r5, eS, r6)
	a = m.M
	if cg == 0 {
		goto fj
	}
	mu = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mu {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = mu + 1
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	bm = cg
fl:
	sa = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[55])))
	sb = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(sb)+72))
	if mz == 0 {
		goto fm
	}
	sc = m.T0[mz].(func(*base.Module, int32, int32) int32)(m, bm, my)
	a = m.M
	T = sc
fn:
	mA = 1129
	if T != 0 {
		goto fo
	}
	U = aV
	V = aW
	W = aX
	r = b
	s = 0
	X = f
	Y = c
	Z = mA
	aa = g
	ab = aY
	ac = aZ
	ad = a0
	ae = a1
	af = a2
	ag = a3
	goto b
fj:
	mv = m.Env.PyErr_Occurred(m)
	a = m.M
	if mv == 0 {
		goto b4
	}
	r7 = m.G15
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = m.Env.PyErr_GivenExceptionMatches(m, mv, r8)
	a = m.M
	if r9 != 0 {
		goto fp
	}
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mw
	mx = mw
fq:
	U = aV
	V = aW
	W = aX
	r = b
	s = mx
	X = f
	Y = c
	Z = 1129
	aa = g
	ab = aY
	ac = aZ
	ad = a0
	ae = a1
	af = a2
	ag = a3
	goto b
b4:
	eT = Fn3501(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eT
	if eT != 0 {
		bm = eT
		goto fl
	}
	mx = 0
	goto fq
fp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
fm:
	sd = m.Env.PyObject_GetAttr(m, bm, my)
	a = m.M
	T = sd
	goto fn
fo:
	mB = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < mB {
		goto b5
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = mC
	if mC != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mD {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = mD + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	mE = m.Env.PyObject_VectorcallMethod(m, sf, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(T)))
	if mF < 1073741824 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eV = mE
ft:
	if eV != 0 {
		goto fu
	}
	U = aV
	V = aW
	W = aX
	r = b
	s = 0
	X = f
	Y = c
	Z = mA
	aa = g
	ab = aY
	ac = aZ
	ad = a0
	ae = a1
	af = a2
	ag = a3
	goto b
fs:
	eU = mF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eU
	if eU == 0 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	mH = eU
fw:
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mI
	if mI != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b6:
	sg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eV = sg
	goto ft
fv:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	mG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mG {
		goto b6
	}
	mH = mG
	goto fw
fu:
	mJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mJ {
		goto b7
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = mK
	if mK != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ch = eV
	goto cV
}
func Fn4536(m *base.Module, l0 int32) int32 {
	a := m.M
	var k0, b, k1, dR, k2, k3, k4, dS, dT, cl, cE, dU, dV, dW, dX, dY int32
	var dZ, cF, k5, k6, k7, k8, cG, cH, d0, k9, d1, cI, la, d2, lb, d3 int32
	var d4, d5, d6, d7, d8, d9, cJ, U, bk, ea, eb, cK, lc, ld, aU, cm int32
	var aH, le, lf, ec, ed, lg, ee, ef, cL, bl, lh, li, cM, cn, cN, cO int32
	var co, cp, cP, cQ, cq, cR, lj, lk, eg, eh, cr, ll, cs, ei, ej, lm int32
	var ek, el, cS, ct, em, ln, en, eo, cT, cU, ep, eq, er, es, et, cV int32
	var cW, eu, lo, lp, lq, ev, lr, ew, cX, ls, ex, ey, lt, bm, bn, ez int32
	var eA, eB, eC, eD, lu, eE, lv, lw, lx, ly, eF, bo, eG, eH, eI, eJ int32
	var lz, lA, eK, lB, lC, lD, lE, cY, lF, lG, lH, lI, cZ, lJ, lK, eL int32
	var lL, lM, aj, c0, lN, lO, ai, c1, lP, lQ, aV, eM, lR, lS, lT, eN int32
	var eO, c2, lU, lV, aW, eP, lW, lX, lY, eQ, eR, bp, lZ, l1, l2, l3 int32
	var l4, ak, cu, l5, l6, l7, l8, c3, bq, l9, eS, ma, mb, c4, mc, md int32
	var me, c5, eT, br, mf, mg, cv, c6, mh, eU, eV, cw, c7, c8, c9, mi int32
	var mj, mk, ml, aX, mm, mn, mo, eW, eX, eY, eZ, e0, e1, mp, mq, bs int32
	var mr, ms, aY, e2, e3, cx, e4, mt, mu, mv, e5, e6, mw, mx, aI, e7 int32
	var my, mz, aZ, a0, e8, e9, fa, fb, fc, da, Q, fd, fe, ff, x, fg int32
	var fh, db, az, z, fi, fj, mA, l, fk, mB, mC, fl, fm, al, fn, fo int32
	var mD, mE, mF, mG, mH, mI, fp, mJ, mK, fq, fr, fs, ft, mL, mM, fu int32
	var fv, fw, mN, mO, fx, dc, W, fy, fz, mP, mQ, mR, dd, fA, mS, mT int32
	var mU, bt, mV, mW, mX, mY, am, mZ, bu, m0, m1, m2, fB, m3, m4, fC int32
	var fD, fE, fF, X, fG, fH, fI, m5, m6, m7, de, fJ, m8, m9, na, bv int32
	var nb, nc, nd, ne, an, nf, bw, ng, nh, ni, fK, nj, nk, fL, fM, fN int32
	var fO, nl, nm, aJ, nn, fP, fQ, no, np, nq, fR, fS, fT, fU, fV, fW int32
	var fX, fY, nr, ns, a1, nt, a2, fZ, f0, f1, R, f2, f3, f4, cy, A int32
	var f5, f6, df, F, f7, f8, nu, s, f9, nv, nw, ga, gb, nx, ny, gc int32
	var gd, ge, nz, nA, gf, dg, Y, gg, dh, gh, nB, nC, nD, gi, nE, nF int32
	var nG, bx, nH, nI, nJ, nK, ao, nL, by, nM, nN, nO, gj, nP, nQ, gk int32
	var gl, gm, cz, Z, gn, nR, nS, nT, gp, nU, nV, nW, bz, nX, nY, nZ int32
	var n0, ap, n1, bA, n2, n3, n4, gq, n5, n6, gr, gs, gt, gu, n7, n8 int32
	var aK, n9, gv, gw, oa, ob, oc, gx, gy, gz, gA, gB, gC, gD, gE, od int32
	var oe, a3, of, a4, gF, gG, gH, di, O, gI, gJ, gK, E, gL, gM, J int32
	var gN, gO, og, w, gP, oh, oi, gQ, gR, oj, ok, gS, gT, gU, ol, om int32
	var gV, dj, bB, aa, gW, gX, on, oo, op, dk, gY, oq, or, os, bC, ot int32
	var ou, ov, ow, aq, ox, bD, oy, oz, oA, gZ, oB, oC, g0, g1, g2, g3 int32
	var bE, ab, g4, g5, oD, oE, oF, dl, g6, oG, oH, oI, bF, oJ, oK, oL int32
	var oM, ar, oN, bG, oO, oP, oQ, g7, oR, oS, g8, g9, ha, hb, hc, oT int32
	var oU, aL, oV, hd, he, oW, oX, oY, hf, hg, hh, hi, hj, hk, hl, hm int32
	var oZ, o0, a5, o1, a6, hn, ho, hp, hq, dm, S, hr, hs, ht, B, hu int32
	var hv, hw, G, hx, hy, o2, t, hz, o3, o4, hA, hB, o5, o6, hC, hD int32
	var hE, o7, o8, hF, dn, bH, ac, hG, hH, o9, pa, pb, do, hI, pc, pd int32
	var pe, bI, pf, pg, ph, pi, as, pj, bJ, pk, pl, pm, hJ, pn, po, hK int32
	var hL, hM, hN, bK, ad, hO, hP, pp, pq, pr, dp, hQ, ps, pt, pu, bL int32
	var pv, pw, px, py, at, pz, bM, pA, pB, pC, hR, pD, pE, hS, hT, hU int32
	var hV, pF, pG, aM, hW, pH, hX, hY, pI, pJ, pK, hZ, h0, h1, h2, h3 int32
	var h4, h5, h6, pL, pM, a7, pN, a8, h7, h8, h9, T, ia, ib, ic, cA int32
	var C, id, ie, dq, H, ig, ih, pO, u, ii, pP, pQ, ij, ik, pR, pS int32
	var il, im, in, pT, pU, io, dr, ae, ip, ds, iq, pV, pW, pX, ir, pY int32
	var pZ, p0, bN, p1, p2, p3, p4, au, p5, bO, p6, p7, p8, is, p9, qa int32
	var it, iu, iv, cB, af, iw, qb, qc, qd, ix, qe, qf, qg, bP, qh, qi int32
	var qj, qk, av, ql, bQ, qm, qn, qo, iy, qp, qq, iz, iA, iB, iC, qr int32
	var qs, aN, qt, iD, iE, qu, qv, qw, iF, iG, iH, iI, iJ, iK, iL, iM int32
	var qx, qy, aA, qz, qA, aB, qB, iN, qC, iO, qD, qE, aO, iP, iQ, a9 int32
	var iR, iS, iT, iU, iV, dt, P, iW, iX, iY, D, iZ, i0, I, i1, i2 int32
	var qF, v, i3, qG, qH, i4, i5, qI, qJ, i6, i7, i8, qK, qL, i9, du int32
	var bR, ag, ja, jb, qM, qN, qO, dv, jc, qP, qQ, qR, bS, qS, qT, qU int32
	var qV, aw, qW, bT, qX, qY, qZ, jd, q0, q1, je, jf, jg, jh, bU, ah int32
	var ji, jj, q2, q3, q4, dw, jk, q5, q6, q7, bV, q8, q9, ra, rb, ax int32
	var rc, bW, rd, re, rf, jl, rg, rh, jm, jn, jo, jp, jq, ri, rj, aP int32
	var rk, jr, js, rl, rm, rn, jt, ju, jv, jw, jx, jy, jz, jA, y, jB int32
	var dx, ro, rp, bX, ba, jC, jD, jE, bY, rq, rr, rs, jF, jG, jH, rt int32
	var ru, bZ, bb, jI, jJ, jK, rv, rw, rx, jL, jM, jN, ry, rz, b0, bc int32
	var jO, jP, jQ, rA, rB, rC, jR, jS, jT, rD, rE, b1, bd, jU, jV, jW int32
	var rF, rG, rH, jX, jY, jZ, rI, rJ, b2, be, j0, j1, j2, rK, rL, rM int32
	var j3, j4, j5, j6, rN, rO, rP, j7, j8, V, j9, cC, ka, rQ, rR, rS int32
	var kb, kc, rT, rU, rV, dy, kd, rW, rX, rY, b3, rZ, r0, r1, r2, aC int32
	var r3, b4, ke, kf, r4, r5, r6, kg, kh, bf, ki, kj, r7, r8, r9, kk int32
	var kl, km, kn, ko, kp, kq, kr, ks, kt, aD, aE, aF, aG, ku, kv, dz int32
	var dA, kw, kx, dB, dC, dD, ky, b5, b6, b7, b8, kz, dE, dF, dG, dH int32
	var kA, kB, dI, kC, dJ, dK, dL, kD, kE, kF, b9, ca, cb, cc, cd, d int32
	var e, c, f, g, h, kG, kH, n, o, p, q, r, kI, kJ, ce, cf int32
	var cg, ch, bg, bh, bi, bj, kK, kL, ci, cj, ck, K, L, N, kM, kN int32
	var aQ, aR, aS, aT, kO, kP, kQ, sa, sb, sc, dM, dN, kR, kS, kT, kU int32
	var i, j, k, sd, kV, se, sf, dO, kW, cD, sg, kX, kY, sh, si, sj int32
	var sk, ay, sl, sm, kZ, dP, dQ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k9, ml, mZ, nf, nn, nL, n1, n9, ox, oN, oV, pj, pz, pH, p5, ql
	_, _, _, _, _ = qt, qW, rc, rk, r3
	k0 = m.G0
	b = k0 - 272
	m.G0 = b
	k1 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[78])))
	if dR == 0 {
		goto bt
	}
	if dR != l0 {
		goto bu
	}
	dP = 0
	dQ = b
E:
	m.G0 = dQ + 272
	return dP
bt:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dS {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dS + 1
bv:
	dT = m.G1
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[78]))) = l0
	cl = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[79]))) = cl
	cE = 0
	if cl != 0 {
		goto bw
	}
	i = b
	j = cE
	k = 1
b:
	sd = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[78])))
	if kV == 0 {
		goto bx
	}
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[79])))
	if j^1|base.B2i32(sf == 0) != 0 {
		cD = kV
		goto by
	}
	dO = m.G1
	Fn4549(m, dO+12059, k, dO+1018)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[78])))
	if kW == 0 {
		ay = i
		goto e
	}
	cD = kW
by:
	sg = m.G1
	*(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[78]))) = 0
	kX = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kX {
		ay = i
		goto e
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kY
	if kY != 0 {
		ay = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	ay = i
e:
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[78])))
	if sm != 0 {
		goto bz
	}
	kZ = -1
bA:
	dP = kZ
	dQ = ay
	goto E
bu:
	k2 = m.G1
	k3 = m.G6
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	m.Env.PyErr_SetString(m, k4, k2+84758)
	a = m.M
	dP = -1
	dQ = b
	goto E
bw:
	dU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dU {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dU + 1
bB:
	dV = m.G1
	dW = m.Env.PyImport_AddModuleRef(m, dV+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[80]))) = dW
	if dW == 0 {
		i = b
		j = cE
		k = 1
		goto b
	}
	dX = m.G1
	dY = m.Env.PyImport_AddModuleRef(m, dX+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[81]))) = dY
	if dY == 0 {
		i = b
		j = cE
		k = 1
		goto b
	}
	dZ = 0
	cF = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[78])))
	k6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[80])))
	k7 = m.Env.PyObject_SetAttrString(m, k5, cF+71284, k6)
	a = m.M
	if !(dZ <= k7) {
		i = b
		j = dZ
		k = 1
		goto b
	}
	k8 = m.G7
	cG = *(*int32)(unsafe.Add(a, uint32(k8)))
	if cG&-65536 == 51314688 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(cG) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(cG)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cH + 12064
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cH + 38923
	d0 = b + 64
	k9 = m.Env.PyOS_snprintf(m, d0, int32(200), cH+58098, b+32)
	a = m.M
	d1 = 1
	cI = 0
	la = m.Env.PyErr_WarnEx(m, cI, d0, d1)
	a = m.M
	if la < cI {
		i = b
		j = cI
		k = d1
		goto b
	}
bC:
	d2 = 0
	lb = m.G1
	d3 = m.Env.PyTuple_New(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[82]))) = d3
	if d3 == 0 {
		i = b
		j = d2
		k = 1
		goto b
	}
	d4 = 0
	d5 = m.G1
	d6 = m.Env.PyBytes_FromStringAndSize(m, d5+89434, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[83]))) = d6
	if d6 == 0 {
		i = b
		j = d4
		k = 1
		goto b
	}
	d7 = 0
	d8 = m.G1
	d9 = m.Env.PyUnicode_FromStringAndSize(m, d8+89434, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[84]))) = d9
	if d9 == 0 {
		i = b
		j = d7
		k = 1
		goto b
	}
	cJ = 0
	U = m.Env.PyBytes_FromStringAndSize(m, cJ, int32(1428))
	a = m.M
	if U == cJ {
		i = b
		j = cJ
		k = 1
		goto b
	}
	bk = U + 16
	ea = 0
	eb = ea
	cK = ea
bD:
	lc = m.G1
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc+363776+cK))))
	aU = eb
	cm = ld | 65280
	aH = cK + 1
bE:
	if cm&1 == 0 {
		goto bF
	}
	le = m.G1
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(le+363776+aH))))
	*(*uint8)(unsafe.Add(a, uint32(bk+aU))) = uint8(lf)
	ec = 1
	co = aU + ec
	cp = aH + ec
bG:
	if 1428 <= uint32(co) {
		goto bH
	}
	if cm&512 == 0 {
		eb = co
		cK = cp
		goto bD
	}
	aU = co
	cm = int32(uint32(cm) >> 1)
	aH = cp
	goto bE
bH:
	if cp != 869 {
		goto bI
	}
	cP = 0
	cQ = cP
	cq = cP
	cR = cP
bJ:
	lj = m.G1
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(lj+363376+cq))))
	eg = lk & 127
	eh = 0
	cr = m.Env.PyUnicode_DecodeUTF8(m, bk+cQ, eg, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	if cr == eh {
		cs = cr
		goto F
	}
	if uint32(cR) < 21 {
		cs = cr
		goto F
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cs = ll
F:
	if cs != 0 {
		goto bK
	}
	ei = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	i = b
	j = 0
	k = 1
	goto b
bF:
	ed = aH + 2
	lg = m.G1
	ee = lg + 363776 + aH
	ef = int32(*(*int8)(unsafe.Add(a, uint32(ee))))
	cL = ef & 255
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ee+1))))
	if ef <= -1 {
		goto bL
	}
	cM = ed
	cn = bl
	cN = cL
H:
	cO = cn + 3
	if cO == 0 {
		goto bM
	}
	base.MemoryCopy(m, bk+aU, bk+(aU-(cN+cn))+-3, cO)
bM:
	co = cO + aU
	cp = cM
	goto bG
bL:
	if !(base.I32_extend8_s(bl) < 0) {
		cM = ed
		cn = bl & 31
		cN = bl<<2&384 + cL
		goto H
	}
	lh = m.G1
	li = int32(*(*uint8)(unsafe.Add(a, uint32(lh+363776+aH+2))))
	cM = aH + 3
	cn = li
	cN = bl<<7&16256 + cL
	goto H
I:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	i = b
	j = kT
	k = kU
	goto b
bI:
	sa = m.G1
	sb = m.G6
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	m.Env.PyErr_SetString(m, sc, sa+57320)
	a = m.M
	dM = 1
	dN = 0
	kR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kR {
		i = b
		j = dN
		k = dM
		goto b
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kS
	if kS != 0 {
		i = b
		j = dN
		k = dM
		goto b
	}
	kT = dN
	kU = dM
	goto I
bN:
	cS = ek
	ct = -48
bO:
	em = m.G1
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(em+363728+ct+48))))
	en = ln & 127
	eo = m.Env.PyBytes_FromStringAndSize(m, bk+cS, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em+794308+ct+536))) = eo
	if eo != 0 {
		goto bP
	}
	cT = 1
	cU = 0
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ep {
		i = b
		j = cU
		k = cT
		goto b
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eq
	if eq == 0 {
		kT = cU
		kU = cT
		goto I
	}
	i = b
	j = cU
	k = cT
	goto b
bK:
	lm = m.G1
	*(*int32)(unsafe.Add(a, uint32(lm+794308+cq+136))) = cs
	ek = cQ + eg
	el = cR + 1
	if el != 88 {
		cQ = ek
		cq = cq + 4
		cR = el
		goto bJ
	}
	goto bN
bQ:
	es = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < es {
		goto J
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = et
	if et != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	cV = 136
bR:
	cW = 1
	eu = 0
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo+794308+cV)))
	lq = m.Env.PyObject_Hash(m, lp)
	a = m.M
	if lq == -1 {
		i = b
		j = eu
		k = cW
		goto b
	}
	ev = cV + 4
	if ev != 536 {
		cV = ev
		goto bR
	}
	lr = m.G1
	ew = m.Env.PyFloat_FromDouble(m, float64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[85]))) = ew
	if ew == 0 {
		i = b
		j = eu
		k = cW
		goto b
	}
	cX = 0
	ls = m.G1
	ex = m.Env.PyLong_FromLong(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[86]))) = ex
	if ex == cX {
		i = b
		j = cX
		k = cW
		goto b
	}
	ey = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ey == 0 {
		goto j
	}
	lt = m.G1
	bm = m.Env.PyUnicode_FromStringAndSize(m, lt+80167, int32(9))
	a = m.M
	if bm == 0 {
		goto j
	}
	bn = m.Env.PyObject_GetItem(m, ey, bm)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ez {
		goto K
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eA
	if eA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
K:
	if bn == 0 {
		goto j
	}
	eB = m.Env.PyObject_IsTrue(m, bn)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eC {
		goto L
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eD
	if eD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
L:
	if eB == -1 {
		goto j
	}
	lu = m.G1
	*(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[87]))) = eB
bS:
	lx = m.Env.PyErr_Occurred(m)
	a = m.M
	if lx != 0 {
		goto f
	}
	ly = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ly
	eF = 1
	bo = m.Env.PyTuple_Pack(m, eF, b+16)
	a = m.M
	if bo == 0 {
		goto bT
	}
	eG = m.G1
	eH = Fn4537(m, 0, eG+660800, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[88]))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eI {
		eK = eH
		goto bU
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eJ
	if eJ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bV:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[88])))
	eK = lA
bU:
	if eK != 0 {
		goto M
	}
bT:
	lB = m.Env.PyErr_Occurred(m)
	a = m.M
	if lB == 0 {
		goto M
	}
	i = b
	j = eF
	k = 1
	goto b
bP:
	er = ct + 4
	if er != 0 {
		cS = cS + en
		ct = er
		goto bO
	}
	goto bQ
j:
	eE = 1
	lv = m.G1
	*(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[87]))) = eE
	lw = m.Env.PyErr_Occurred(m)
	a = m.M
	if lw == 0 {
		goto bS
	}
	i = b
	j = eE
	k = 1
	goto b
f:
	kQ = 1
	i = b
	j = kQ
	k = kQ
	goto b
M:
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC != 0 {
		goto f
	}
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[89])))
	if lE == 0 {
		goto bW
	}
	cY = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[78])))
	lG = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[90])))
	lH = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[91])))
	lI = m.Env.PyObject_SetAttr(m, lF, lG, lH)
	a = m.M
	if lI < 0 {
		goto f
	}
bW:
	cZ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cZ == 0 {
		goto f
	}
	lJ = m.G1
	lK = m.Env.PyDict_GetItemString(m, cZ, lJ+12064)
	a = m.M
	if lK != 0 {
		goto bX
	}
	eL = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[78])))
	lM = m.Env.PyDict_SetItemString(m, cZ, eL+12064, lL)
	a = m.M
	if lM < 0 {
		goto f
	}
bX:
	aj = m.G1
	c0 = m.G9
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[92]))) = c0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[93]))) = c0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[94]))) = c0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[95]))) = aj + 794792
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[96]))) = aj + 794740
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[97]))) = aj + 794724
	lN = Fn4538(m)
	a = m.M
	if lN < 0 {
		goto f
	}
	lO = Fn4539(m)
	a = m.M
	if lO < 0 {
		goto f
	}
	ai = 1
	c1 = 0
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[98])))
	aV = Fn4540(m, lQ, c1, c1)
	a = m.M
	if aV == 0 {
		i = b
		j = ai
		k = 3
		goto b
	}
	eM = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[79])))
	lS = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[98])))
	lT = m.Env.PyDict_SetItem(m, lR, lS, aV)
	a = m.M
	if 0 <= lT {
		goto bY
	}
	aD = 3
	aE = aV
	aF = c1
	aG = 0
g:
	ku = 0
	d = ku
	e = aD
	c = aE
	f = aF
	g = ku
	h = aG
a:
	kG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kG {
		goto N
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kH
	if kH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if d == 0 {
		ce = e
		cf = f
		cg = g
		ch = h
		goto k
	}
	n = d
	o = e
	p = f
	q = g
	r = h
c:
	kI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kI {
		ce = o
		cf = p
		cg = q
		ch = r
		goto k
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kJ
	if kJ != 0 {
		ce = o
		cf = p
		cg = q
		ch = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ce = o
	cf = p
	cg = q
	ch = r
k:
	if cg == 0 {
		ci = ce
		cj = cf
		ck = ch
		goto l
	}
	bg = ce
	bh = cf
	bi = cg
	bj = ch
m:
	kK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kK {
		ci = bg
		cj = bh
		ck = bj
		goto l
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kL
	if kL != 0 {
		ci = bg
		cj = bh
		ck = bj
		goto l
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	ci = bg
	cj = bh
	ck = bj
l:
	if ck == 0 {
		aQ = b
		aR = ai
		aS = ci
		aT = cj
		goto n
	}
	K = ci
	L = cj
	N = ck
d:
	kM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kM {
		aQ = b
		aR = ai
		aS = K
		aT = L
		goto n
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kN
	if kN != 0 {
		aQ = b
		aR = ai
		aS = K
		aT = L
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aQ = b
	aR = ai
	aS = K
	aT = L
n:
	if aT == 0 {
		i = aQ
		j = aR
		k = aS
		goto b
	}
	kO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kO {
		i = aQ
		j = aR
		k = aS
		goto b
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kP
	if kP != 0 {
		i = aQ
		j = aR
		k = aS
		goto b
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	i = aQ
	j = aR
	k = aS
	goto b
h:
	d = b9
	e = ca
	c = cb
	f = cc
	g = 0
	h = cd
	goto a
O:
	kF = 0
	b9 = kE
	ca = 5
	cb = ak
	cc = kF
	cd = kF
	goto h
o:
	kD = 0
	n = dJ
	o = dK
	p = kD
	q = kD
	r = dL
	goto c
P:
	n = dI
	o = kB
	p = 0
	q = dI
	r = kC
	goto c
p:
	kA = 0
	d = kA
	e = dE
	c = dF
	f = dG
	g = dH
	h = kA
	goto a
i:
	kz = 0
	d = b5
	e = b6
	c = b7
	f = kz
	g = kz
	h = b8
	goto a
q:
	ky = 0
	n = dB
	o = dC
	p = ky
	q = dD
	r = ky
	goto c
Q:
	dB = kw
	dC = kx
	dD = 0
	goto q
R:
	dA = 0
	d = dz
	e = kv
	c = dz
	f = dA
	g = dA
	h = dA
	goto a
bY:
	eN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eN {
		goto S
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eO
	if eO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
S:
	c2 = 0
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[99])))
	aW = Fn4540(m, lV, c2, c2)
	a = m.M
	if aW == 0 {
		i = b
		j = ai
		k = 4
		goto b
	}
	eP = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[79])))
	lX = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[99])))
	lY = m.Env.PyDict_SetItem(m, lW, lX, aW)
	a = m.M
	if !(0 <= lY) {
		aD = 4
		aE = aW
		aF = c2
		aG = 0
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eQ {
		goto T
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eR
	if eR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
T:
	bp = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lZ
	l1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	l3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[104])))
	ak = Fn4540(m, l4, b+64, 4)
	a = m.M
	if ak == 0 {
		i = b
		j = ai
		k = 5
		goto b
	}
	cu = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l8
	c3 = 0
bZ:
	bq = *(*int32)(unsafe.Add(a, uint32(b+64+c3)))
	l9 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if eS == 0 {
		goto b0
	}
	ma = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, ak, bq)
	a = m.M
	c4 = ma
b1:
	if c4 != 0 {
		aX = c4
		goto U
	}
	mc = m.G4
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_ExceptionMatches(m, md)
	a = m.M
	if me == 0 {
		goto b2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	c5 = 0
	eT = m.Env.PyModule_GetName(m, ak)
	a = m.M
	if eT == c5 {
		goto V
	}
	br = m.Env.PyUnicode_FromString(m, eT)
	a = m.M
	if br == 0 {
		goto V
	}
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[105])))
	cv = m.Env.PyUnicode_Concat(m, br, mg)
	a = m.M
	if cv == 0 {
		eU = br
		goto W
	}
	c6 = m.Env.PyUnicode_Concat(m, cv, bq)
	a = m.M
	if c6 != 0 {
		goto b3
	}
	cw = c5
	c7 = 0
	c8 = br
	c9 = cv
X:
	Fn4535(m, c7)
	a = m.M
	Fn4535(m, c9)
	a = m.M
	Fn4535(m, c8)
	a = m.M
	if cw != 0 {
		aX = cw
		goto U
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	mi = m.G1
	mj = m.G3
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, mi+81601, b)
	a = m.M
	kE = 0
	goto O
b4:
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eZ {
		goto Y
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e0
	if e0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Y:
	e1 = 7
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[103])))
	bs = Fn4541(m, mq)
	a = m.M
	if bs == 0 {
		i = b
		j = ai
		k = e1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ms
	aY = Fn4542(m, bs, b+68, -2147483647)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e2 {
		goto Z
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = e3
	if e3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Z:
	if aY == 0 {
		i = b
		j = ai
		k = e1
		goto b
	}
	cx = 0
	e4 = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[79])))
	mu = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[106])))
	mv = m.Env.PyDict_SetItem(m, mt, mu, aY)
	a = m.M
	if cx <= mv {
		goto b5
	}
	aD = 7
	aE = aY
	aF = cx
	aG = 0
	goto g
b0:
	mb = m.Env.PyObject_GetAttr(m, ak, bq)
	a = m.M
	c4 = mb
	goto b1
U:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[79])))
	mo = m.Env.PyDict_SetItem(m, mn, bq, aX)
	a = m.M
	if mo < 0 {
		kE = aX
		goto O
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eW {
		goto aa
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eX
	if eX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aa:
	eY = c3 + 4
	if eY != 16 {
		c3 = eY
		goto bZ
	}
	goto b4
W:
	eV = 0
	cw = c5
	c7 = eV
	c8 = eU
	c9 = eV
	goto X
V:
	eU = 0
	goto W
b3:
	mh = m.Env.PyImport_GetModule(m, c6)
	a = m.M
	cw = mh
	c7 = c6
	c8 = br
	c9 = cv
	goto X
b5:
	e5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e5 {
		goto ab
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e6
	if e6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ab:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[102])))
	aI = Fn4541(m, mx)
	a = m.M
	if aI == 0 {
		i = b
		j = ai
		k = 10
		goto b
	}
	e7 = 10
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[106])))
	aZ = Fn4541(m, mz)
	a = m.M
	if aZ == 0 {
		aD = e7
		aE = aI
		aF = cx
		aG = 0
		goto g
	}
	a0 = Fn4543(m, aI, aZ)
	a = m.M
	if a0 == 0 {
		dE = e7
		dF = aI
		dG = cx
		dH = aZ
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e8 {
		goto ac
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e9
	if e9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ac:
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fa {
		goto ad
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fb
	if fb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fc = 10
	da = 0
	Q = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if Q == da {
		dJ = a0
		dK = fc
		dL = da
		goto o
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto ae
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ae:
	ff = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ff {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff + 1
b6:
	x = Fn4544(m, Q)
	a = m.M
	if x == 0 {
		kB = fc
		dI = Q
		kC = da
		goto P
	}
	fg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fg {
		goto af
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fh
	if fh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	db = 0
	az = 10
	z = Fn4545(m, x)
	a = m.M
	if z == db {
		dE = az
		dF = x
		dG = db
		dH = Q
		goto p
	}
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[107])))
	mA = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[108])))
	l = Fn4546(m, z, x, fj, fj, mA)
	a = m.M
	if l == 0 {
		d = z
		e = az
		c = x
		f = db
		g = Q
		h = 0
		goto a
	}
	if x == Q {
		goto b7
	}
	fk = 0
	mB = m.G1
	mC = m.Env.PyDict_SetItemString(m, l, mB+71720, Q)
	a = m.M
	if mC < fk {
		d = z
		e = az
		c = x
		f = fk
		g = Q
		h = l
		goto a
	}
b7:
	fl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fl {
		goto ag
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fm
	if fm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ag:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		b5 = z
		b6 = az
		b7 = x
		b8 = l
		goto i
	}
	fn = 0
	fo = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[109])))
	mE = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[110])))
	mF = m.Env.PyDict_SetItem(m, al, mD, mE)
	a = m.M
	if mF < fn {
		d = z
		e = az
		c = x
		f = fn
		g = al
		h = l
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mH = m.G9
	mI = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[111])))
	if mG != mH {
		goto b8
	}
	mJ = m.Env.PyDict_SetItem(m, l, fp, al)
	a = m.M
	fq = mJ
b9:
	fr = 0
	if fq < fr {
		d = z
		e = az
		c = x
		f = fr
		g = al
		h = l
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fs {
		goto ah
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ft
	if ft != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	mL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mM = m.G9
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[112])))
	fw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[109])))
	if mL != mM {
		goto ca
	}
	mN = m.Env.PyDict_SetItem(m, l, fw, fv)
	a = m.M
	fx = mN
cb:
	dc = 0
	if dc <= fx {
		goto cc
	}
	d = z
	e = 11
	c = x
	f = dc
	g = 0
	h = l
	goto a
b8:
	mK = m.Env.PyObject_SetItem(m, l, fp, al)
	a = m.M
	fq = mK
	goto b9
ca:
	mO = m.Env.PyObject_SetItem(m, l, fw, fv)
	a = m.M
	fx = mO
	goto cb
cc:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		d = z
		e = 13
		c = x
		f = dc
		g = 0
		h = l
		goto a
	}
	fy = 0
	fz = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[113])))
	mQ = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[114])))
	mR = m.Env.PyDict_SetItem(m, W, mP, mQ)
	a = m.M
	if !(fy <= mR) {
		d = z
		e = 13
		c = x
		f = fy
		g = W
		h = l
		goto a
	}
	dd = 0
	fA = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[115])))
	mT = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[106])))
	mU = m.Env.PyDict_SetItem(m, W, mS, mT)
	a = m.M
	if !(dd <= mU) {
		d = z
		e = 13
		c = x
		f = dd
		g = W
		h = l
		goto a
	}
	bt = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[116])))
	mW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[108])))
	mX = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[79])))
	mY = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[117])))
	am = Fn4547(m, bt+660592, mV, mW, mX, mY)
	a = m.M
	if am == 0 {
		d = z
		e = 13
		c = x
		f = dd
		g = W
		h = l
		goto a
	}
	mZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = W
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bu {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu + 1
	if bu == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	m0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m1 = m.G9
	m2 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[118])))
	if m0 != m1 {
		goto cd
	}
	m3 = m.Env.PyDict_SetItem(m, l, fB, am)
	a = m.M
	fC = m3
ce:
	fD = 0
	if fD <= fC {
		goto cf
	}
	d = z
	e = 13
	c = x
	f = am
	g = fD
	h = l
	goto a
cd:
	m4 = m.Env.PyObject_SetItem(m, l, fB, am)
	a = m.M
	fC = m4
	goto ce
cf:
	fE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fE {
		goto ai
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fF
	if fF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ai:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		fG = 0
		d = z
		e = 16
		c = x
		f = fG
		g = fG
		h = l
		goto a
	}
	fH = 0
	fI = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[113])))
	m6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[106])))
	m7 = m.Env.PyDict_SetItem(m, X, m5, m6)
	a = m.M
	if !(fH <= m7) {
		d = z
		e = 16
		c = x
		f = X
		g = fH
		h = l
		goto a
	}
	de = 0
	fJ = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[115])))
	m9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[114])))
	na = m.Env.PyDict_SetItem(m, X, m8, m9)
	a = m.M
	if !(de <= na) {
		d = z
		e = 16
		c = x
		f = X
		g = de
		h = l
		goto a
	}
	bv = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[119])))
	nc = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[108])))
	nd = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[79])))
	ne = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[120])))
	an = Fn4547(m, bv+660608, nb, nc, nd, ne)
	a = m.M
	if an == 0 {
		d = z
		e = 16
		c = x
		f = X
		g = de
		h = l
		goto a
	}
	nf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = X
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bw {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bw + 1
	if bw == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	ng = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nh = m.G9
	ni = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[121])))
	if ng != nh {
		goto cg
	}
	nj = m.Env.PyDict_SetItem(m, l, fK, an)
	a = m.M
	fL = nj
ch:
	fM = 0
	if fM <= fL {
		goto ci
	}
	d = z
	e = 16
	c = x
	f = fM
	g = an
	h = l
	goto a
cg:
	nk = m.Env.PyObject_SetItem(m, l, fK, an)
	a = m.M
	fL = nk
	goto ch
ci:
	fN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fN {
		goto aj
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fO
	if fO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aj:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[107])))
	aJ = Fn4548(m, z, nm, x, l)
	a = m.M
	if aJ == 0 {
		b5 = z
		b6 = az
		b7 = x
		b8 = l
		goto i
	}
	nn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	fP = 0
	fQ = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[79])))
	np = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[107])))
	nq = m.Env.PyDict_SetItem(m, no, np, aJ)
	a = m.M
	if nq < fP {
		d = z
		e = az
		c = x
		f = fP
		g = aJ
		h = l
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fR {
		goto ak
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fS
	if fS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	fT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fT {
		goto al
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fU
	if fU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	fV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fV {
		goto am
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fW
	if fW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	fX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fX {
		goto an
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fY
	if fY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[107])))
	a1 = Fn4541(m, ns)
	a = m.M
	if a1 == 0 {
		i = b
		j = 1
		k = 20
		goto b
	}
	nt = m.G10
	a2 = Fn4543(m, a1, nt)
	a = m.M
	if a2 == 0 {
		fZ = 0
		aD = 20
		aE = a1
		aF = fZ
		aG = fZ
		goto g
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f0 {
		goto ao
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1
	if f1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	R = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if R == 0 {
		kw = a2
		kx = 20
		goto Q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f2 {
		goto ap
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f3
	if f3 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	f4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = f4 + 1
cj:
	cy = 20
	A = Fn4544(m, R)
	a = m.M
	if A == 0 {
		kv = cy
		dz = R
		goto R
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f5 {
		goto aq
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f6
	if f6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	df = 0
	F = Fn4545(m, A)
	a = m.M
	if F == df {
		aD = cy
		aE = R
		aF = df
		aG = A
		goto g
	}
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[122])))
	nu = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[108])))
	s = Fn4546(m, F, A, f8, f8, nu)
	a = m.M
	if s == 0 {
		b9 = F
		ca = cy
		cb = R
		cc = df
		cd = A
		goto h
	}
	if A == R {
		goto ck
	}
	f9 = 0
	nv = m.G1
	nw = m.Env.PyDict_SetItemString(m, s, nv+71720, R)
	a = m.M
	if nw < f9 {
		d = F
		e = cy
		c = R
		f = f9
		g = s
		h = A
		goto a
	}
ck:
	ga = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ga {
		goto ar
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gb
	if gb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ar:
	nx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ny = m.G9
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[123])))
	ge = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[109])))
	if nx != ny {
		goto cl
	}
	nz = m.Env.PyDict_SetItem(m, s, ge, gd)
	a = m.M
	gf = nz
cm:
	dg = 0
	if dg <= gf {
		goto cn
	}
	n = F
	o = 21
	p = dg
	q = s
	r = A
	goto c
cl:
	nA = m.Env.PyObject_SetItem(m, s, ge, gd)
	a = m.M
	gf = nA
	goto cm
cn:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		n = F
		o = 23
		p = dg
		q = s
		r = A
		goto c
	}
	gg = 0
	dh = 23
	gh = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[113])))
	nC = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[114])))
	nD = m.Env.PyDict_SetItem(m, Y, nB, nC)
	a = m.M
	if nD < gg {
		d = F
		e = dh
		c = Y
		f = gg
		g = s
		h = A
		goto a
	}
	gi = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[115])))
	nF = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[114])))
	nG = m.Env.PyDict_SetItem(m, Y, nE, nF)
	a = m.M
	if !(0 <= nG) {
		d = F
		e = dh
		c = Y
		f = 0
		g = s
		h = A
		goto a
	}
	bx = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[124])))
	nI = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[108])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[79])))
	nK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[125])))
	ao = Fn4547(m, bx+660624, nH, nI, nJ, nK)
	a = m.M
	if ao == 0 {
		d = F
		e = dh
		c = Y
		f = 0
		g = s
		h = A
		goto a
	}
	nL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = Y
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = by + 1
	if by == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	nM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	nN = m.G9
	nO = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[118])))
	if nM != nN {
		goto co
	}
	nP = m.Env.PyDict_SetItem(m, s, gj, ao)
	a = m.M
	gk = nP
cp:
	if 0 <= gk {
		goto cq
	}
	n = F
	o = 23
	p = ao
	q = s
	r = A
	goto c
co:
	nQ = m.Env.PyObject_SetItem(m, s, gj, ao)
	a = m.M
	gk = nQ
	goto cp
cq:
	gl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gl {
		goto as
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gm
	if gm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
as:
	cz = 26
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		n = F
		o = cz
		p = 0
		q = s
		r = A
		goto c
	}
	gn = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[113])))
	nS = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[114])))
	nT = m.Env.PyDict_SetItem(m, Z, nR, nS)
	a = m.M
	if nT < 0 {
		n = F
		o = cz
		p = Z
		q = s
		r = A
		goto c
	}
	gp = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[115])))
	nV = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[114])))
	nW = m.Env.PyDict_SetItem(m, Z, nU, nV)
	a = m.M
	if nW < 0 {
		n = F
		o = cz
		p = Z
		q = s
		r = A
		goto c
	}
	bz = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[126])))
	nY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[108])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[79])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[127])))
	ap = Fn4547(m, bz+660640, nX, nY, nZ, n0)
	a = m.M
	if ap == 0 {
		n = F
		o = cz
		p = Z
		q = s
		r = A
		goto c
	}
	n1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = Z
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA + 1
	if bA == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	if bA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	n2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	n3 = m.G9
	n4 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[121])))
	if n2 != n3 {
		goto cr
	}
	n5 = m.Env.PyDict_SetItem(m, s, gq, ap)
	a = m.M
	gr = n5
cs:
	gs = 0
	if gs <= gr {
		goto ct
	}
	d = F
	e = 26
	c = ap
	f = gs
	g = s
	h = A
	goto a
cr:
	n6 = m.Env.PyObject_SetItem(m, s, gq, ap)
	a = m.M
	gr = n6
	goto cs
ct:
	gt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gt {
		goto at
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gu
	if gu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
at:
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[122])))
	aK = Fn4548(m, F, n8, A, s)
	a = m.M
	if aK == 0 {
		n = F
		o = 20
		p = 0
		q = s
		r = A
		goto c
	}
	n9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	gv = 0
	gw = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[79])))
	ob = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[122])))
	oc = m.Env.PyDict_SetItem(m, oa, ob, aK)
	a = m.M
	if !(gv <= oc) {
		d = F
		e = 20
		c = aK
		f = gv
		g = s
		h = A
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gx {
		goto au
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gy
	if gy != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	gz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gz {
		goto av
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gA
	if gA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	gB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gB {
		goto aw
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gC
	if gC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	gD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gD {
		goto ax
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gE
	if gE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[107])))
	a3 = Fn4541(m, oe)
	a = m.M
	if a3 == 0 {
		i = b
		j = 1
		k = 33
		goto b
	}
	of = m.G10
	a4 = Fn4543(m, a3, of)
	a = m.M
	if a4 == 0 {
		K = 33
		L = 0
		N = a3
		goto d
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gF {
		goto ay
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gG
	if gG != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	gH = 33
	di = 0
	O = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if O == di {
		kq = a4
		kr = gH
		ks = di
		goto az
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gI {
		goto aA
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gJ
	if gJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aA:
	gK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gK {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gK + 1
cu:
	E = Fn4544(m, O)
	a = m.M
	if E != 0 {
		goto cv
	}
	n = O
	o = gH
	p = di
	q = 0
	r = O
	goto c
az:
	kt = 0
	n = kq
	o = kr
	p = ks
	q = kt
	r = kt
	goto c
cv:
	gL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gL {
		goto aB
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gM
	if gM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	J = Fn4545(m, E)
	a = m.M
	if J == 0 {
		bg = 33
		bh = 0
		bi = E
		bj = O
		goto m
	}
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[128])))
	og = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[108])))
	w = Fn4546(m, J, E, gO, gO, og)
	a = m.M
	if w == 0 {
		n = J
		o = 33
		p = 0
		q = E
		r = O
		goto c
	}
	if E == O {
		goto cw
	}
	gP = 0
	oh = m.G1
	oi = m.Env.PyDict_SetItemString(m, w, oh+71720, O)
	a = m.M
	if !(gP <= oi) {
		d = J
		e = 33
		c = w
		f = gP
		g = E
		h = O
		goto a
	}
cw:
	gQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gQ {
		goto aC
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gR
	if gR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	oj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ok = m.G9
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[129])))
	gU = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[109])))
	if oj != ok {
		goto cx
	}
	ol = m.Env.PyDict_SetItem(m, w, gU, gT)
	a = m.M
	gV = ol
cy:
	dj = 0
	if dj <= gV {
		goto cz
	}
	d = J
	e = 34
	c = w
	f = dj
	g = E
	h = 0
	goto a
cx:
	om = m.Env.PyObject_SetItem(m, w, gU, gT)
	a = m.M
	gV = om
	goto cy
cz:
	bB = 36
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = J
		e = bB
		c = w
		f = dj
		g = E
		h = 0
		goto a
	}
	gW = 0
	gX = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[113])))
	oo = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[114])))
	op = m.Env.PyDict_SetItem(m, aa, on, oo)
	a = m.M
	if op < gW {
		d = J
		e = bB
		c = w
		f = gW
		g = E
		h = aa
		goto a
	}
	dk = 0
	gY = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[115])))
	or = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[114])))
	os = m.Env.PyDict_SetItem(m, aa, oq, or)
	a = m.M
	if os < dk {
		d = J
		e = bB
		c = w
		f = dk
		g = E
		h = aa
		goto a
	}
	bC = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[130])))
	ou = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[108])))
	ov = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[79])))
	ow = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[131])))
	aq = Fn4547(m, bC+660656, ot, ou, ov, ow)
	a = m.M
	if aq == 0 {
		d = J
		e = bB
		c = w
		f = dk
		g = E
		h = aa
		goto a
	}
	ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = aa
	bD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bD {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD + 1
	if bD == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	oy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	oz = m.G9
	oA = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[118])))
	if oy != oz {
		goto cA
	}
	oB = m.Env.PyDict_SetItem(m, w, gZ, aq)
	a = m.M
	g0 = oB
cB:
	g1 = 0
	if g1 <= g0 {
		goto cC
	}
	d = J
	e = bB
	c = w
	f = aq
	g = E
	h = g1
	goto a
cA:
	oC = m.Env.PyObject_SetItem(m, w, gZ, aq)
	a = m.M
	g0 = oC
	goto cB
cC:
	g2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < g2 {
		goto aD
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = g3
	if g3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	bE = 39
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		ko = bE
		goto aE
	}
	g4 = 0
	g5 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[113])))
	oE = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[114])))
	oF = m.Env.PyDict_SetItem(m, ab, oD, oE)
	a = m.M
	if oF < g4 {
		d = J
		e = bE
		c = w
		f = ab
		g = E
		h = g4
		goto a
	}
	dl = 0
	g6 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[115])))
	oH = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[114])))
	oI = m.Env.PyDict_SetItem(m, ab, oG, oH)
	a = m.M
	if oI < dl {
		d = J
		e = bE
		c = w
		f = ab
		g = E
		h = dl
		goto a
	}
	bF = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[132])))
	oK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[108])))
	oL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[79])))
	oM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[133])))
	ar = Fn4547(m, bF+660672, oJ, oK, oL, oM)
	a = m.M
	if ar == 0 {
		d = J
		e = bE
		c = w
		f = ab
		g = E
		h = dl
		goto a
	}
	oN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = ab
	bG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bG {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bG + 1
	if bG == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bG
	if bG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	oO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	oP = m.G9
	oQ = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[121])))
	if oO != oP {
		goto cD
	}
	oR = m.Env.PyDict_SetItem(m, w, g7, ar)
	a = m.M
	g8 = oR
cE:
	g9 = 0
	if g9 <= g8 {
		goto cF
	}
	d = J
	e = bE
	c = w
	f = g9
	g = E
	h = ar
	goto a
aE:
	kp = 0
	d = J
	e = ko
	c = w
	f = kp
	g = E
	h = kp
	goto a
cD:
	oS = m.Env.PyObject_SetItem(m, w, g7, ar)
	a = m.M
	g8 = oS
	goto cE
cF:
	ha = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ha {
		goto aF
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hb
	if hb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	hc = 33
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[128])))
	aL = Fn4548(m, J, oU, E, w)
	a = m.M
	if aL == 0 {
		ko = hc
		goto aE
	}
	oV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	hd = 0
	he = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[79])))
	oX = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[128])))
	oY = m.Env.PyDict_SetItem(m, oW, oX, aL)
	a = m.M
	if oY < hd {
		d = J
		e = hc
		c = w
		f = hd
		g = E
		h = aL
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hf {
		goto aG
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hg
	if hg != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aG:
	hh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hh {
		goto aH
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hi
	if hi != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aH:
	hj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hj {
		goto aI
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hk
	if hk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aI:
	hl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hl {
		goto aJ
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hm
	if hm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aJ:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[107])))
	a5 = Fn4541(m, o0)
	a = m.M
	if a5 == 0 {
		i = b
		j = 1
		k = 43
		goto b
	}
	o1 = m.G26
	a6 = Fn4543(m, a5, o1)
	a = m.M
	if a6 == 0 {
		hn = 0
		bg = 43
		bh = hn
		bi = a5
		bj = hn
		goto m
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ho {
		goto aK
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hp
	if hp != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	hq = 43
	dm = 0
	S = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if S == dm {
		dJ = a6
		dK = hq
		dL = dm
		goto o
	}
	hr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hr {
		goto aL
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hs
	if hs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aL:
	ht = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ht {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ht + 1
cG:
	B = Fn4544(m, S)
	a = m.M
	if B == 0 {
		kB = hq
		dI = S
		kC = dm
		goto P
	}
	hu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hu {
		goto aM
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hv
	if hv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aM:
	hw = 0
	G = Fn4545(m, B)
	a = m.M
	if G == 0 {
		dE = 43
		dF = B
		dG = hw
		dH = S
		goto p
	}
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[134])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[108])))
	t = Fn4546(m, G, B, hy, hy, o2)
	a = m.M
	if t == 0 {
		d = G
		e = 43
		c = B
		f = hw
		g = S
		h = 0
		goto a
	}
	if B == S {
		goto cH
	}
	hz = 0
	o3 = m.G1
	o4 = m.Env.PyDict_SetItemString(m, t, o3+71720, S)
	a = m.M
	if !(hz <= o4) {
		d = G
		e = 43
		c = B
		f = hz
		g = S
		h = t
		goto a
	}
cH:
	hA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hA {
		goto aN
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hB
	if hB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aN:
	o5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o6 = m.G9
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[135])))
	hE = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[109])))
	if o5 != o6 {
		goto cI
	}
	o7 = m.Env.PyDict_SetItem(m, t, hE, hD)
	a = m.M
	hF = o7
cJ:
	dn = 0
	if dn <= hF {
		goto cK
	}
	d = G
	e = 44
	c = B
	f = dn
	g = 0
	h = t
	goto a
cI:
	o8 = m.Env.PyObject_SetItem(m, t, hE, hD)
	a = m.M
	hF = o8
	goto cJ
cK:
	bH = 46
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		b9 = G
		ca = bH
		cb = B
		cc = dn
		cd = t
		goto h
	}
	hG = 0
	hH = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[113])))
	pa = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[114])))
	pb = m.Env.PyDict_SetItem(m, ac, o9, pa)
	a = m.M
	if pb < hG {
		d = G
		e = bH
		c = B
		f = hG
		g = ac
		h = t
		goto a
	}
	do = 0
	hI = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[115])))
	pd = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[136])))
	pe = m.Env.PyDict_SetItem(m, ac, pc, pd)
	a = m.M
	if pe < do {
		d = G
		e = bH
		c = B
		f = do
		g = ac
		h = t
		goto a
	}
	bI = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[137])))
	pg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[108])))
	ph = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[79])))
	pi = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[138])))
	as = Fn4547(m, bI+660688, pf, pg, ph, pi)
	a = m.M
	if as == 0 {
		d = G
		e = bH
		c = B
		f = do
		g = ac
		h = t
		goto a
	}
	pj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = ac
	bJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bJ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bJ + 1
	if bJ == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bJ
	if bJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	pk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	pl = m.G9
	pm = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[118])))
	if pk != pl {
		goto cL
	}
	pn = m.Env.PyDict_SetItem(m, t, hJ, as)
	a = m.M
	hK = pn
cM:
	hL = 0
	if hL <= hK {
		goto cN
	}
	d = G
	e = bH
	c = B
	f = as
	g = hL
	h = t
	goto a
cL:
	po = m.Env.PyObject_SetItem(m, t, hJ, as)
	a = m.M
	hK = po
	goto cM
cN:
	hM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hM {
		goto aO
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hN
	if hN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aO:
	bK = 49
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		b5 = G
		b6 = bK
		b7 = B
		b8 = t
		goto i
	}
	hO = 0
	hP = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[113])))
	pq = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[136])))
	pr = m.Env.PyDict_SetItem(m, ad, pp, pq)
	a = m.M
	if pr < hO {
		d = G
		e = bK
		c = B
		f = ad
		g = hO
		h = t
		goto a
	}
	dp = 0
	hQ = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[115])))
	pt = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[114])))
	pu = m.Env.PyDict_SetItem(m, ad, ps, pt)
	a = m.M
	if pu < dp {
		d = G
		e = bK
		c = B
		f = ad
		g = dp
		h = t
		goto a
	}
	bL = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[139])))
	pw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[108])))
	px = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[79])))
	py = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[140])))
	at = Fn4547(m, bL+660704, pv, pw, px, py)
	a = m.M
	if at == 0 {
		d = G
		e = bK
		c = B
		f = ad
		g = dp
		h = t
		goto a
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = ad
	bM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bM {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bM + 1
	if bM == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bM
	if bM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	pA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	pB = m.G9
	pC = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[121])))
	if pA != pB {
		goto cO
	}
	pD = m.Env.PyDict_SetItem(m, t, hR, at)
	a = m.M
	hS = pD
cP:
	hT = 0
	if hT <= hS {
		goto cQ
	}
	d = G
	e = bK
	c = B
	f = hT
	g = at
	h = t
	goto a
cO:
	pE = m.Env.PyObject_SetItem(m, t, hR, at)
	a = m.M
	hS = pE
	goto cP
cQ:
	hU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hU {
		goto aP
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hV
	if hV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aP:
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[134])))
	aM = Fn4548(m, G, pG, B, t)
	a = m.M
	if aM == 0 {
		hW = 0
		d = G
		e = 43
		c = B
		f = hW
		g = hW
		h = t
		goto a
	}
	pH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	hX = 0
	hY = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[79])))
	pJ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[134])))
	pK = m.Env.PyDict_SetItem(m, pI, pJ, aM)
	a = m.M
	if !(hX <= pK) {
		d = G
		e = 43
		c = B
		f = hX
		g = aM
		h = t
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hZ {
		goto aQ
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h0
	if h0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aQ:
	h1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h1 {
		goto aR
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h2
	if h2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	h3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < h3 {
		goto aS
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = h4
	if h4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	h5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h5 {
		goto aT
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h6
	if h6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[107])))
	a7 = Fn4541(m, pM)
	a = m.M
	if a7 == 0 {
		i = b
		j = 1
		k = 55
		goto b
	}
	pN = m.G27
	a8 = Fn4543(m, a7, pN)
	a = m.M
	if a8 == 0 {
		h7 = 0
		aD = 55
		aE = a7
		aF = h7
		aG = h7
		goto g
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h8 {
		goto aU
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = h9
	if h9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	T = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if T == 0 {
		kw = a8
		kx = 55
		goto Q
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ia {
		goto aV
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ib
	if ib != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aV:
	ic = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ic {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ic + 1
cR:
	cA = 55
	C = Fn4544(m, T)
	a = m.M
	if C == 0 {
		kv = cA
		dz = T
		goto R
	}
	id = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < id {
		goto aW
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ie
	if ie != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aW:
	dq = 0
	H = Fn4545(m, C)
	a = m.M
	if H == dq {
		aD = cA
		aE = T
		aF = dq
		aG = C
		goto g
	}
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[141])))
	pO = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[108])))
	u = Fn4546(m, H, C, ih, ih, pO)
	a = m.M
	if u == 0 {
		b9 = H
		ca = cA
		cb = T
		cc = dq
		cd = C
		goto h
	}
	if C == T {
		goto cS
	}
	ii = 0
	pP = m.G1
	pQ = m.Env.PyDict_SetItemString(m, u, pP+71720, T)
	a = m.M
	if pQ < ii {
		d = H
		e = cA
		c = T
		f = ii
		g = u
		h = C
		goto a
	}
cS:
	ij = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ij {
		goto aX
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ik
	if ik != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aX:
	pR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	pS = m.G9
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[142])))
	in = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[109])))
	if pR != pS {
		goto cT
	}
	pT = m.Env.PyDict_SetItem(m, u, in, im)
	a = m.M
	io = pT
cU:
	dr = 0
	if dr <= io {
		goto cV
	}
	n = H
	o = 56
	p = dr
	q = u
	r = C
	goto c
cT:
	pU = m.Env.PyObject_SetItem(m, u, in, im)
	a = m.M
	io = pU
	goto cU
cV:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		n = H
		o = 58
		p = dr
		q = u
		r = C
		goto c
	}
	ip = 0
	ds = 58
	iq = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[113])))
	pW = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[114])))
	pX = m.Env.PyDict_SetItem(m, ae, pV, pW)
	a = m.M
	if pX < ip {
		d = H
		e = ds
		c = ae
		f = ip
		g = u
		h = C
		goto a
	}
	ir = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[115])))
	pZ = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[143])))
	p0 = m.Env.PyDict_SetItem(m, ae, pY, pZ)
	a = m.M
	if !(0 <= p0) {
		d = H
		e = ds
		c = ae
		f = 0
		g = u
		h = C
		goto a
	}
	bN = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[144])))
	p2 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[108])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[79])))
	p4 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[145])))
	au = Fn4547(m, bN+660720, p1, p2, p3, p4)
	a = m.M
	if au == 0 {
		d = H
		e = ds
		c = ae
		f = 0
		g = u
		h = C
		goto a
	}
	p5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = ae
	bO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bO {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO + 1
	if bO == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO
	if bO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	p6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p7 = m.G9
	p8 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[118])))
	if p6 != p7 {
		goto cW
	}
	p9 = m.Env.PyDict_SetItem(m, u, is, au)
	a = m.M
	it = p9
cX:
	if 0 <= it {
		goto cY
	}
	n = H
	o = 58
	p = au
	q = u
	r = C
	goto c
cW:
	qa = m.Env.PyObject_SetItem(m, u, is, au)
	a = m.M
	it = qa
	goto cX
cY:
	iu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iu {
		goto aY
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iv
	if iv != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aY:
	cB = 61
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		n = H
		o = cB
		p = 0
		q = u
		r = C
		goto c
	}
	iw = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[113])))
	qc = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[143])))
	qd = m.Env.PyDict_SetItem(m, af, qb, qc)
	a = m.M
	if qd < 0 {
		n = H
		o = cB
		p = af
		q = u
		r = C
		goto c
	}
	ix = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[115])))
	qf = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[114])))
	qg = m.Env.PyDict_SetItem(m, af, qe, qf)
	a = m.M
	if qg < 0 {
		n = H
		o = cB
		p = af
		q = u
		r = C
		goto c
	}
	bP = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[146])))
	qi = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[108])))
	qj = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[79])))
	qk = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[147])))
	av = Fn4547(m, bP+660736, qh, qi, qj, qk)
	a = m.M
	if av == 0 {
		n = H
		o = cB
		p = af
		q = u
		r = C
		goto c
	}
	ql = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = af
	bQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bQ {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bQ + 1
	if bQ == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	qm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	qn = m.G9
	qo = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[121])))
	if qm != qn {
		goto cZ
	}
	qp = m.Env.PyDict_SetItem(m, u, iy, av)
	a = m.M
	iz = qp
c0:
	iA = 0
	if iA <= iz {
		goto c1
	}
	d = H
	e = 61
	c = av
	f = iA
	g = u
	h = C
	goto a
cZ:
	qq = m.Env.PyObject_SetItem(m, u, iy, av)
	a = m.M
	iz = qq
	goto c0
c1:
	iB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iB {
		goto aZ
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iC
	if iC != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aZ:
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[141])))
	aN = Fn4548(m, H, qs, C, u)
	a = m.M
	if aN == 0 {
		n = H
		o = 55
		p = 0
		q = u
		r = C
		goto c
	}
	qt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	iD = 0
	iE = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[79])))
	qv = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[141])))
	qw = m.Env.PyDict_SetItem(m, qu, qv, aN)
	a = m.M
	if !(iD <= qw) {
		d = H
		e = 55
		c = aN
		f = iD
		g = u
		h = C
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iF {
		goto a0
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iG
	if iG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a0:
	iH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iH {
		goto a1
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iI
	if iI != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a1:
	iJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iJ {
		goto a2
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iK
	if iK != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	iL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iL {
		goto a3
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iM
	if iM != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a3:
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[107])))
	aA = Fn4541(m, qy)
	a = m.M
	if aA == 0 {
		i = b
		j = 1
		k = 69
		goto b
	}
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[99])))
	aB = Fn4541(m, qA)
	a = m.M
	if aB == 0 {
		K = 69
		L = 0
		N = aA
		goto d
	}
	qB = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[148])))
	qC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(qC)+72))
	if iO == 0 {
		goto c2
	}
	qD = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, aB, iN)
	a = m.M
	aO = qD
c3:
	if aO != 0 {
		goto c4
	}
	dJ = aB
	dK = 69
	dL = aA
	goto o
c2:
	qE = m.Env.PyObject_GetAttr(m, aB, iN)
	a = m.M
	aO = qE
	goto c3
c4:
	iP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iP {
		goto a4
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iQ
	if iQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a4:
	a9 = Fn4543(m, aA, aO)
	a = m.M
	if a9 == 0 {
		km = aO
		kn = aA
		goto a5
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iR {
		goto a6
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iS
	if iS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a6:
	iT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iT {
		goto a7
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iU
	if iU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	iV = 69
	dt = 0
	P = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if P == dt {
		kq = a9
		kr = iV
		ks = dt
		goto az
	}
	iW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iW {
		goto a8
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iX
	if iX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a8:
	iY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iY {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = iY + 1
c5:
	D = Fn4544(m, P)
	a = m.M
	if D != 0 {
		goto c6
	}
	n = P
	o = iV
	p = dt
	q = P
	r = 0
	goto c
a5:
	bg = 69
	bh = 0
	bi = km
	bj = kn
	goto m
c6:
	iZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iZ {
		goto a9
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i0
	if i0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a9:
	I = Fn4545(m, D)
	a = m.M
	if I == 0 {
		km = P
		kn = D
		goto a5
	}
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[149])))
	qF = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[108])))
	v = Fn4546(m, I, D, i2, i2, qF)
	a = m.M
	if v == 0 {
		n = I
		o = 69
		p = 0
		q = P
		r = D
		goto c
	}
	if D == P {
		goto c7
	}
	i3 = 0
	qG = m.G1
	qH = m.Env.PyDict_SetItemString(m, v, qG+71720, P)
	a = m.M
	if !(i3 <= qH) {
		d = I
		e = 69
		c = v
		f = i3
		g = P
		h = D
		goto a
	}
c7:
	i4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < i4 {
		goto ba
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i5
	if i5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ba:
	qI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	qJ = m.G9
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[150])))
	i8 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[109])))
	if qI != qJ {
		goto c8
	}
	qK = m.Env.PyDict_SetItem(m, v, i8, i7)
	a = m.M
	i9 = qK
c9:
	du = 0
	if du <= i9 {
		goto da
	}
	d = I
	e = 70
	c = v
	f = du
	g = 0
	h = D
	goto a
c8:
	qL = m.Env.PyObject_SetItem(m, v, i8, i7)
	a = m.M
	i9 = qL
	goto c9
da:
	bR = 72
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		b9 = I
		ca = bR
		cb = v
		cc = du
		cd = D
		goto h
	}
	ja = 0
	jb = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[113])))
	qN = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[114])))
	qO = m.Env.PyDict_SetItem(m, ag, qM, qN)
	a = m.M
	if qO < ja {
		d = I
		e = bR
		c = v
		f = ja
		g = ag
		h = D
		goto a
	}
	dv = 0
	jc = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[115])))
	qQ = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[151])))
	qR = m.Env.PyDict_SetItem(m, ag, qP, qQ)
	a = m.M
	if qR < dv {
		d = I
		e = bR
		c = v
		f = dv
		g = ag
		h = D
		goto a
	}
	bS = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[152])))
	qT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[108])))
	qU = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[79])))
	qV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[153])))
	aw = Fn4547(m, bS+660752, qS, qT, qU, qV)
	a = m.M
	if aw == 0 {
		d = I
		e = bR
		c = v
		f = dv
		g = ag
		h = D
		goto a
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = ag
	bT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bT {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bT + 1
	if bT == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bT
	if bT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	qX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	qY = m.G9
	qZ = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[118])))
	if qX != qY {
		goto db
	}
	q0 = m.Env.PyDict_SetItem(m, v, jd, aw)
	a = m.M
	je = q0
dc:
	jf = 0
	if jf <= je {
		goto dd
	}
	d = I
	e = bR
	c = v
	f = aw
	g = jf
	h = D
	goto a
db:
	q1 = m.Env.PyObject_SetItem(m, v, jd, aw)
	a = m.M
	je = q1
	goto dc
dd:
	jg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jg {
		goto bb
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jh
	if jh != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bb:
	bU = 75
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		b5 = I
		b6 = bU
		b7 = v
		b8 = D
		goto i
	}
	ji = 0
	jj = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[113])))
	q3 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[151])))
	q4 = m.Env.PyDict_SetItem(m, ah, q2, q3)
	a = m.M
	if q4 < ji {
		d = I
		e = bU
		c = v
		f = ah
		g = ji
		h = D
		goto a
	}
	dw = 0
	jk = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[115])))
	q6 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[114])))
	q7 = m.Env.PyDict_SetItem(m, ah, q5, q6)
	a = m.M
	if q7 < dw {
		d = I
		e = bU
		c = v
		f = ah
		g = dw
		h = D
		goto a
	}
	bV = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[154])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[108])))
	ra = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[79])))
	rb = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[155])))
	ax = Fn4547(m, bV+660768, q8, q9, ra, rb)
	a = m.M
	if ax == 0 {
		d = I
		e = bU
		c = v
		f = ah
		g = dw
		h = D
		goto a
	}
	rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = ah
	bW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bW {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bW + 1
	if bW == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bW
	if bW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	rd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	re = m.G9
	rf = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[121])))
	if rd != re {
		goto de
	}
	rg = m.Env.PyDict_SetItem(m, v, jl, ax)
	a = m.M
	jm = rg
df:
	jn = 0
	if jn <= jm {
		goto dg
	}
	d = I
	e = bU
	c = v
	f = jn
	g = ax
	h = D
	goto a
de:
	rh = m.Env.PyObject_SetItem(m, v, jl, ax)
	a = m.M
	jm = rh
	goto df
dg:
	jo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jo {
		goto bc
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jp
	if jp != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bc:
	jq = 69
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[149])))
	aP = Fn4548(m, I, rj, D, v)
	a = m.M
	if aP == 0 {
		b5 = I
		b6 = jq
		b7 = v
		b8 = D
		goto i
	}
	rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	jr = 0
	js = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[79])))
	rm = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[149])))
	rn = m.Env.PyDict_SetItem(m, rl, rm, aP)
	a = m.M
	if rn < jr {
		d = I
		e = jq
		c = v
		f = jr
		g = aP
		h = D
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jt {
		goto bd
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ju
	if ju != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bd:
	jv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jv {
		goto be
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jw
	if jw != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
be:
	jx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jx {
		goto bf
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jy
	if jy != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bf:
	jz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jz {
		goto bg
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jA
	if jA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bg:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		i = b
		j = 1
		k = 80
		goto b
	}
	jB = 80
	dx = 0
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[122])))
	bX = Fn4541(m, rp)
	a = m.M
	if bX == dx {
		K = jB
		L = dx
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ba = Fn4542(m, bX, b+68, -2147483648)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jC {
		goto bh
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jD
	if jD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bh:
	if ba == 0 {
		K = jB
		L = dx
		N = y
		goto d
	}
	jE = 0
	bY = 80
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[114])))
	rs = m.Env.PyDict_SetItem(m, y, rr, ba)
	a = m.M
	if !(jE <= rs) {
		n = ba
		o = bY
		p = 0
		q = jE
		r = y
		goto c
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jF {
		goto bi
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jG
	if jG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bi:
	jH = 0
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[128])))
	bZ = Fn4541(m, ru)
	a = m.M
	if bZ == 0 {
		K = 81
		L = jH
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bb = Fn4542(m, bZ, b+68, -2147483648)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jI {
		goto bj
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jJ
	if jJ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bj:
	if bb == 0 {
		K = 81
		L = jH
		N = y
		goto d
	}
	jK = 0
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[156])))
	rx = m.Env.PyDict_SetItem(m, y, rw, bb)
	a = m.M
	if !(jK <= rx) {
		n = bb
		o = bY
		p = 0
		q = jK
		r = y
		goto c
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jL {
		goto bk
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jM
	if jM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bk:
	jN = 0
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[134])))
	b0 = Fn4541(m, rz)
	a = m.M
	if b0 == 0 {
		K = 82
		L = jN
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bc = Fn4542(m, b0, b+68, -2147483648)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jO {
		goto bl
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jP
	if jP != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bl:
	if bc == 0 {
		K = 82
		L = jN
		N = y
		goto d
	}
	jQ = 0
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[136])))
	rC = m.Env.PyDict_SetItem(m, y, rB, bc)
	a = m.M
	if !(jQ <= rC) {
		n = bc
		o = bY
		p = 0
		q = jQ
		r = y
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jR {
		goto bm
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jS
	if jS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bm:
	jT = 0
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[141])))
	b1 = Fn4541(m, rE)
	a = m.M
	if b1 == 0 {
		K = 83
		L = jT
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bd = Fn4542(m, b1, b+68, -2147483648)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jU {
		goto bn
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jV
	if jV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bn:
	if bd == 0 {
		K = 83
		L = jT
		N = y
		goto d
	}
	jW = 0
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[143])))
	rH = m.Env.PyDict_SetItem(m, y, rG, bd)
	a = m.M
	if !(jW <= rH) {
		n = bd
		o = bY
		p = 0
		q = jW
		r = y
		goto c
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jX {
		goto bo
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jY
	if jY != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bo:
	jZ = 0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[149])))
	b2 = Fn4541(m, rJ)
	a = m.M
	if b2 == 0 {
		K = 84
		L = jZ
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	be = Fn4542(m, b2, b+68, -2147483648)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < j0 {
		goto bp
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = j1
	if j1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bp:
	if be == 0 {
		K = 84
		L = jZ
		N = y
		goto d
	}
	j2 = 0
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[99])))
	rM = m.Env.PyDict_SetItem(m, y, rL, be)
	a = m.M
	if !(j2 <= rM) {
		n = be
		o = bY
		p = 0
		q = j2
		r = y
		goto c
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < j3 {
		goto bq
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = j4
	if j4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bq:
	j5 = 0
	j6 = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[79])))
	rO = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[157])))
	rP = m.Env.PyDict_SetItem(m, rN, rO, y)
	a = m.M
	if !(j5 <= rP) {
		K = 79
		L = j5
		N = y
		goto d
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < j7 {
		goto br
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = j8
	if j8 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
br:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		i = b
		j = 1
		k = 88
		goto b
	}
	j9 = 0
	cC = 88
	ka = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[158])))
	rR = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[114])))
	rS = m.Env.PyDict_SetItem(m, V, rQ, rR)
	a = m.M
	if rS < j9 {
		K = cC
		L = j9
		N = V
		goto d
	}
	kb = 0
	kc = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[159])))
	rU = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[160])))
	rV = m.Env.PyDict_SetItem(m, V, rT, rU)
	a = m.M
	if rV < kb {
		K = cC
		L = kb
		N = V
		goto d
	}
	dy = 0
	kd = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[115])))
	rX = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[161])))
	rY = m.Env.PyDict_SetItem(m, V, rW, rX)
	a = m.M
	if rY < dy {
		K = cC
		L = dy
		N = V
		goto d
	}
	b3 = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[162])))
	r0 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[108])))
	r1 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[79])))
	r2 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[163])))
	aC = Fn4547(m, b3+660784, rZ, r0, r1, r2)
	a = m.M
	if aC == 0 {
		K = cC
		L = dy
		N = V
		goto d
	}
	r3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = V
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b4 + 1
	if b4 == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	ke = 0
	kf = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[79])))
	r5 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[162])))
	r6 = m.Env.PyDict_SetItem(m, r4, r5, aC)
	a = m.M
	if !(ke <= r6) {
		dB = aC
		dC = 88
		dD = ke
		goto q
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kg {
		goto bs
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kh
	if kh != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bs:
	bf = m.Env.PyDict_New(m)
	a = m.M
	if bf == 0 {
		goto f
	}
	ki = 0
	kj = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[79])))
	r8 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[164])))
	r9 = m.Env.PyDict_SetItem(m, r7, r8, bf)
	a = m.M
	if !(ki <= r9) {
		dB = bf
		dC = 1
		dD = ki
		goto q
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kk {
		ay = b
		goto e
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kl
	if kl != 0 {
		ay = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	ay = b
	goto e
bx:
	sh = m.Env.PyErr_Occurred(m)
	a = m.M
	if sh != 0 {
		ay = i
		goto e
	}
	si = m.G1
	sj = m.G3
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	m.Env.PyErr_SetString(m, sk, si+12059)
	a = m.M
	ay = i
	goto e
bz:
	kZ = 0
	goto bA
}
func Fn6556(m *base.Module, l0 int32) int32 {
	a := m.M
	var qY, b, im, in, qZ, q0, ao, io, ip, iq, q1, q2, q3, q4, ir, is int32
	var B, fU, it, iu, q5, fV, iv, q6, q7, aS, q8, fW, iw, q9, ra, aT int32
	var d8, h, E, rb, fX, ix, rc, rd, br, i, G, re, iy, rf, iz, rg int32
	var fY, rh, d9, iA, iB, ri, rj, rk, rl, rm, iC, ay, rn, iD, ro, iE int32
	var rp, rq, az, rr, H, iF, iG, rs, rt, fZ, f0, iH, iI, iJ, iK, iL int32
	var bX, ea, iM, iN, I, iO, iP, iQ, iR, ru, iS, rv, rw, iT, iU, iV int32
	var iW, iX, rx, fe, O, ry, iY, rz, ap, rA, f1, ff, fg, fh, iZ, x int32
	var fi, eb, fj, rB, aU, d, c, e, u, j, g, f, q, v, y, fk int32
	var k, aA, rC, rD, i0, rE, f2, i1, f3, i2, i3, f4, f5, i4, i5, rF int32
	var rG, rH, i6, i7, rI, aV, i8, f6, i9, rJ, rK, rL, bs, ja, jb, jc int32
	var f7, jd, f8, je, jf, f9, jg, jh, ji, jj, rM, bt, rN, rO, rP, P int32
	var jk, rQ, rR, rS, Q, jl, ga, rT, jm, rU, rV, rW, rX, rY, rZ, r0 int32
	var r1, r2, r3, r4, fl, jn, jo, gb, r5, jp, jq, ec, r6, A, jr, js int32
	var jt, ju, r7, r8, fm, aq, jv, jw, r9, sa, sb, sc, jx, jy, jz, jA int32
	var sd, gc, se, ed, jB, jC, sf, sg, sh, jD, aB, si, jE, sj, jF, sk int32
	var sl, J, jG, jH, jI, gd, sm, ge, jJ, jK, ee, sn, ef, jL, jM, so int32
	var sp, eg, eh, jN, jO, gf, gg, jP, jQ, aW, bu, fn, fo, jR, bY, jS int32
	var jT, jU, jV, jW, jX, sq, sr, bZ, fp, jY, jZ, fq, j0, j1, j2, j3 int32
	var j4, ss, st, su, sv, sw, j5, sx, sy, sz, sA, sB, j6, j7, j8, j9 int32
	var ka, sC, kb, sD, kc, sE, sF, bv, kd, sG, sH, b0, ke, kf, kg, kh int32
	var fr, fs, ft, gh, ki, kj, kk, kl, km, ar, sI, sJ, aX, sK, kn, sL int32
	var ko, sM, sN, aC, kp, kq, kr, sO, sP, ei, ej, ks, kt, gi, gj, ku int32
	var kv, bw, ek, fu, fv, b1, kw, kx, sQ, sR, b2, ky, kz, fw, el, kA int32
	var kB, kC, kD, kE, kF, as, R, kG, gk, sS, gl, kH, kI, em, sT, b3 int32
	var kJ, kK, kL, at, kM, kN, kO, kP, sU, sV, aY, sW, kQ, sX, kR, sY int32
	var sZ, en, kS, kT, s0, gm, kU, s1, s2, aD, kV, s3, gn, s4, eo, kW int32
	var kX, s5, s6, s7, kY, aE, s8, kZ, s9, k0, ta, tb, aF, k1, k2, tc int32
	var td, ep, eq, k3, k4, gp, gq, k5, k6, aZ, bx, fx, fy, k7, gr, k8 int32
	var k9, la, lb, er, gs, lc, ld, le, lf, te, tf, tg, th, ti, es, et int32
	var eu, lg, gt, lh, li, lj, lk, gu, gv, gw, gx, gy, gz, ll, S, T int32
	var U, lm, aG, gA, tj, tk, tl, ln, tm, tn, to, fz, gB, gC, gD, lo int32
	var lp, ev, lq, lr, ls, lt, lu, lv, gE, tp, tq, ew, lw, lx, ex, ly int32
	var lz, fA, b4, b5, b6, lA, lB, lC, lD, lE, lF, lG, o, fB, lH, lI int32
	var lJ, lK, tr, ts, C, lL, lM, ey, lN, tt, tu, lO, lP, fC, lQ, tv int32
	var lR, gF, lS, lT, ez, tw, tx, ty, tz, gG, lU, lV, lW, tA, tB, tC int32
	var fD, lX, gH, lY, gI, lZ, l1, eA, eB, l2, l3, K, l4, l5, tD, gJ int32
	var by, eC, l6, tE, tF, l7, l8, l9, ma, mb, mc, F, l, md, me, mf int32
	var mg, mh, mi, tG, tH, n, mj, mk, gK, ml, mm, tI, tJ, tK, tL, b7 int32
	var mn, mo, mp, mq, gL, tM, mr, tN, tO, tP, tQ, tR, tS, tT, tU, tV int32
	var tW, tX, fE, ms, tY, gM, tZ, eD, mt, mu, t0, t1, t2, mv, au, mw int32
	var mx, my, mz, t3, t4, t5, t6, r, mA, mB, mC, mD, mE, mF, t7, t8 int32
	var bz, mG, mH, mI, gN, t9, mJ, ua, eE, ub, t, mK, mL, mM, mN, mO int32
	var mP, fF, uc, ud, mQ, mR, ue, gO, uf, eF, mS, mT, ug, uh, ui, mU int32
	var aH, uj, mV, uk, mW, ul, um, aI, eG, mX, mY, un, uo, gP, gQ, mZ int32
	var m0, m1, m2, b8, eH, m3, m4, m5, s, m6, m7, m8, m9, bA, na, nb int32
	var up, nc, uq, nd, ur, us, w, ne, nf, ut, eI, uu, uv, gR, uw, ux int32
	var uy, uz, uA, uB, uC, uD, uE, ng, nh, aJ, uF, uG, uH, uI, uJ, gS int32
	var ni, nj, nk, nl, uK, uL, uM, uN, nm, nn, no, uO, eJ, uP, uQ, gT int32
	var uR, uS, uT, uU, np, aK, uV, uW, uX, uY, uZ, gU, nq, nr, ns, nt int32
	var u0, u1, u2, u3, nu, nv, nw, gV, u4, nx, u5, u6, u7, u8, u9, va int32
	var vb, vc, vd, ve, vf, fG, vg, gW, ny, vh, vi, aL, nz, vj, vk, vl int32
	var nA, fH, nB, nC, nD, bB, nE, nF, vm, vn, vo, vp, nG, nH, eK, eL int32
	var nI, gX, vq, nJ, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, fI int32
	var vC, gY, nK, vD, vE, fJ, aM, nL, vF, vG, vH, nM, fK, nN, nO, bC int32
	var nP, nQ, nR, p, aN, nS, nT, gZ, vI, nU, vJ, vK, vL, vM, vN, vO int32
	var vP, vQ, vR, vS, vT, fL, av, g0, vU, nV, vV, vW, vX, vY, vZ, v0 int32
	var v1, v2, v3, v4, v5, fM, aO, g1, v6, v7, v8, nW, v9, wa, nX, nY int32
	var nZ, n0, n1, b9, g2, n2, n3, n4, n5, D, n6, n7, n8, n9, g3, bD int32
	var oa, ob, wb, g4, wc, oc, wd, we, wf, wg, bE, od, L, oe, of, og int32
	var oh, oi, oj, ok, ol, om, on, oo, g5, op, wh, eM, wi, wj, oq, wk int32
	var or, wl, wm, z, wn, eN, wo, wp, g6, wq, wr, ws, os, aP, wt, wu int32
	var wv, ww, wx, g7, ot, ou, ov, wy, g8, wz, eO, wA, wB, g9, wC, wD int32
	var wE, ow, aQ, wF, wG, wH, wI, wJ, ha, ox, oy, oz, wK, V, oA, oB int32
	var wL, oC, wM, oD, wN, wO, N, wP, eP, wQ, wR, wS, hb, wT, wU, wV int32
	var wW, wX, wY, wZ, w0, oE, oF, a0, oG, oH, oI, oJ, oK, oL, w1, w2 int32
	var fN, oM, oN, oO, oP, oQ, oR, hc, hd, oS, oT, oU, oV, oW, a1, a2 int32
	var a3, a4, a5, fO, fP, fQ, fR, fS, fT, he, oX, oY, oZ, o0, o1, o2 int32
	var o3, o4, o5, o6, hf, aR, o7, w3, w4, w5, o8, o9, eQ, pa, pb, pc int32
	var w6, w7, pd, pe, pf, a6, pg, ph, pi, pj, pk, pl, pm, pn, po, pp int32
	var pq, hg, hh, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, pr, ps, pt int32
	var pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ int32
	var pK, pL, pM, pN, pO, pP, pQ, w8, pR, pS, w9, xa, xb, pT, hi, hj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, pU, hk, hl, aw int32
	var cw, a7, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, pV, pW, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, eR, eS, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, pX int32
	var pY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, pZ, p0, p1, p2, p3, p4, p5 int32
	var p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, ik, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, ql, qm, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, qn, qo, W, X, ax, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, qp, il, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, qq, qr, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH int32
	var qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX int32
	var fc, fd int32
	_, _, _, _, _, _, _ = sw, sB, ti, tz, tC, uE, xb
	qY = m.G0
	b = qY - 176
	m.G0 = b
	im = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < im {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = im + 1
cL:
	in = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qZ
	q0 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	ao = m.Env.PyObject_VectorcallMethod(m, q0, b+112, int32(-2147483646), int32(0))
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < io {
		goto aB
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ip
	if ip != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aB:
	if ao != 0 {
		goto cM
	}
	iq = m.G1
	Fn6328(m, iq+38686, 128, iq+2057)
	a = m.M
	fc = b
	fd = 0
r:
	m.G0 = fc + 176
	return fd
cM:
	q1 = m.G11
	if ao == q1 {
		goto aC
	}
	q2 = m.G12
	if ao == q2 {
		goto aC
	}
	q3 = m.G5
	if ao != q3 {
		goto cN
	}
aC:
	q4 = m.G11
	fU = base.B2i32(ao == q4)
cO:
	it = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < it {
		goto aD
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iu
	if iu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	q5 = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[167])))
	iv = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < iv {
		aS = fV
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = iv + 1
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[167])))
	aS = q7
cP:
	q8 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[168])))
	iw = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < iw {
		aT = fW
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = iw + 1
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[168])))
	aT = ra
cQ:
	d8 = 0
	h = m.Env.PySet_New(m, d8)
	a = m.M
	if h != 0 {
		goto cR
	}
	E = 0
	W = b
	X = d8
	ax = 132
	Y = aT
	Z = E
	aa = E
	ab = E
	ac = E
	ad = E
	ae = E
	af = E
	ag = E
	ah = E
	ai = E
	aj = E
	ak = E
	al = E
	am = E
	an = aS
b:
	qp = m.G1
	Fn6328(m, qp+38686, ax, qp+2057)
	a = m.M
	il = 0
	if an == il {
		bF = W
		bG = X
		bH = il
		bI = Y
		bJ = Z
		bK = aa
		bL = ab
		bM = ac
		bN = ad
		bO = ae
		bP = af
		bQ = ag
		bR = ah
		bS = ai
		bT = aj
		bU = ak
		bV = al
		bW = am
		goto G
	}
	eT = W
	eU = X
	eV = il
	eW = Y
	eX = Z
	eY = aa
	eZ = ab
	e0 = ac
	e1 = ad
	e2 = ae
	e3 = af
	e4 = ag
	e5 = ah
	e6 = ai
	e7 = aj
	e8 = ak
	e9 = al
	fa = am
	fb = an
aE:
	qq = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < qq {
		bF = eT
		bG = eU
		bH = eV
		bI = eW
		bJ = eX
		bK = eY
		bL = eZ
		bM = e0
		bN = e1
		bO = e2
		bP = e3
		bQ = e4
		bR = e5
		bS = e6
		bT = e7
		bU = e8
		bV = e9
		bW = fa
		goto G
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = qr
	if qr != 0 {
		bF = eT
		bG = eU
		bH = eV
		bI = eW
		bJ = eX
		bK = eY
		bL = eZ
		bM = e0
		bN = e1
		bO = e2
		bP = e3
		bQ = e4
		bR = e5
		bS = e6
		bT = e7
		bU = e8
		bV = e9
		bW = fa
		goto G
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	bF = eT
	bG = eU
	bH = eV
	bI = eW
	bJ = eX
	bK = eY
	bL = eZ
	bM = e0
	bN = e1
	bO = e2
	bP = e3
	bQ = e4
	bR = e5
	bS = e6
	bT = e7
	bU = e8
	bV = e9
	bW = fa
G:
	if bI == 0 {
		goto H
	}
	qs = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qs {
		goto H
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qt
	if qt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
H:
	if bJ == 0 {
		goto I
	}
	qu = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < qu {
		goto I
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = qv
	if qv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
I:
	if bT == 0 {
		goto J
	}
	qw = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qw {
		goto J
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = qx
	if qx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
J:
	if bK == 0 {
		goto K
	}
	qy = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < qy {
		goto K
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = qz
	if qz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
K:
	if bL == 0 {
		goto L
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < qA {
		goto L
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qB
	if qB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
L:
	if bW == 0 {
		goto M
	}
	qC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < qC {
		goto M
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = qD
	if qD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
M:
	if bV == 0 {
		goto N
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < qE {
		goto N
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = qF
	if qF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
N:
	if bM == 0 {
		goto O
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qG {
		goto O
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qH
	if qH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
O:
	if bU == 0 {
		goto P
	}
	qI = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < qI {
		goto P
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = qJ
	if qJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
P:
	if bO == 0 {
		goto Q
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qK {
		goto Q
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qL
	if qL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Q:
	if bP == 0 {
		goto R
	}
	qM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < qM {
		goto R
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qN
	if qN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
R:
	if bQ == 0 {
		goto S
	}
	qO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qO {
		goto S
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qP
	if qP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
S:
	if bR == 0 {
		goto T
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qQ {
		goto T
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qR
	if qR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
T:
	if bS == 0 {
		goto U
	}
	qS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qS {
		goto U
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qT
	if qT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
U:
	if bN == 0 {
		goto V
	}
	qU = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < qU {
		goto V
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qV
	if qV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
V:
	if bG == 0 {
		fc = bF
		fd = bH
		goto r
	}
	qW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qW {
		fc = bF
		fd = bH
		goto r
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qX
	if qX != 0 {
		fc = bF
		fd = bH
		goto r
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	fc = bF
	fd = bH
	goto r
s:
	qn = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < qn {
		W = dO
		X = dP
		ax = dQ
		Y = dR
		Z = dS
		aa = dT
		ab = dU
		ac = dV
		ad = dW
		ae = dX
		af = dY
		ag = dZ
		ah = d0
		ai = d1
		aj = d2
		ak = d3
		al = d4
		am = d5
		an = d6
		goto b
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = qo
	if qo != 0 {
		W = dO
		X = dP
		ax = dQ
		Y = dR
		Z = dS
		aa = dT
		ab = dU
		ac = dV
		ad = dW
		ae = dX
		af = dY
		ag = dZ
		ah = d0
		ai = d1
		aj = d2
		ak = d3
		al = d4
		am = d5
		an = d6
		goto b
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	W = dO
	X = dP
	ax = dQ
	Y = dR
	Z = dS
	aa = dT
	ab = dU
	ac = dV
	ad = dW
	ae = dX
	af = dY
	ag = dZ
	ah = d0
	ai = d1
	aj = d2
	ak = d3
	al = d4
	am = d5
	an = d6
	goto b
k:
	if dN == 0 {
		W = du
		X = dv
		ax = dw
		Y = dx
		Z = dy
		aa = dz
		ab = dA
		ac = dB
		ad = dC
		ae = dD
		af = dE
		ag = dF
		ah = dG
		ai = dH
		aj = dI
		ak = dJ
		al = dK
		am = dL
		an = dM
		goto b
	}
	dO = du
	dP = dv
	dQ = dw
	dR = dx
	dS = dy
	dT = dz
	dU = dA
	dV = dB
	dW = dC
	dX = dD
	dY = dE
	dZ = dF
	d0 = dG
	d1 = dH
	d2 = dI
	d3 = dJ
	d4 = dK
	d5 = dL
	d6 = dM
	d7 = dN
	goto s
t:
	ql = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ql {
		du = c9
		dv = da
		dw = db
		dx = dc
		dy = dd
		dz = de
		dA = df
		dB = dg
		dC = dh
		dD = di
		dE = dj
		dF = dk
		dG = dl
		dH = dm
		dI = do
		dJ = dp
		dK = dq
		dL = dr
		dM = ds
		dN = dt
		goto k
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = qm
	if qm != 0 {
		du = c9
		dv = da
		dw = db
		dx = dc
		dy = dd
		dz = de
		dA = df
		dB = dg
		dC = dh
		dD = di
		dE = dj
		dF = dk
		dG = dl
		dH = dm
		dI = do
		dJ = dp
		dK = dq
		dL = dr
		dM = ds
		dN = dt
		goto k
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	du = c9
	dv = da
	dw = db
	dx = dc
	dy = dd
	dz = de
	dA = df
	dB = dg
	dC = dh
	dD = di
	dE = dj
	dF = dk
	dG = dl
	dH = dm
	dI = do
	dJ = dp
	dK = dq
	dL = dr
	dM = ds
	dN = dt
	goto k
e:
	ik = 0
	if bk == ik {
		du = b
		dv = ik
		dw = a8
		dx = a9
		dy = ba
		dz = bb
		dA = bc
		dB = bd
		dC = be
		dD = bf
		dE = bg
		dF = bh
		dG = bi
		dH = bj
		dI = bl
		dJ = bm
		dK = bn
		dL = bo
		dM = bp
		dN = bq
		goto k
	}
	c9 = b
	da = ik
	db = a8
	dc = a9
	dd = ba
	de = bb
	df = bc
	dg = bd
	dh = be
	di = bf
	dj = bg
	dk = bh
	dl = bi
	dm = bj
	dn = bk
	do = bl
	dp = bm
	dq = bn
	dr = bo
	ds = bp
	dt = bq
	goto t
aF:
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
	a8 = p4
	a9 = p5
	ba = p6
	bb = p7
	bc = p8
	bd = qb
	be = qj
	bf = qc
	bg = qd
	bh = qe
	bi = qf
	bj = qk
	bk = qg
	bl = qh
	bm = qi
	bn = qa
	bo = p9
	bp = p3
	bq = p1
	goto e
u:
	pZ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pZ {
		a8 = cQ
		a9 = cR
		ba = cS
		bb = cT
		bc = cU
		bd = cV
		be = cW
		bf = cX
		bg = cY
		bh = cZ
		bi = c0
		bj = c1
		bk = c2
		bl = c3
		bm = c4
		bn = c5
		bo = c6
		bp = c7
		bq = c8
		goto e
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = p0
	if p0 != 0 {
		a8 = cQ
		a9 = cR
		ba = cS
		bb = cT
		bc = cU
		bd = cV
		be = cW
		bf = cX
		bg = cY
		bh = cZ
		bi = c0
		bj = c1
		bk = c2
		bl = c3
		bm = c4
		bn = c5
		bo = c6
		bp = c7
		bq = c8
		goto e
	}
	p1 = c8
	p2 = cP
	p3 = c7
	p4 = cQ
	p5 = cR
	p6 = cS
	p7 = cT
	p8 = cU
	p9 = c6
	qa = c5
	qb = cV
	qc = cX
	qd = cY
	qe = cZ
	qf = c0
	qg = c2
	qh = c3
	qi = c4
	qj = cW
	qk = c1
	goto aF
aG:
	if hZ == 0 {
		a8 = h0
		a9 = h1
		ba = h2
		bb = h3
		bc = h4
		bd = h5
		be = h6
		bf = h7
		bg = h8
		bh = h9
		bi = ia
		bj = ib
		bk = ic
		bl = id
		bm = ie
		bn = ig
		bo = ih
		bp = ii
		bq = ij
		goto e
	}
	cP = hZ
	cQ = h0
	cR = h1
	cS = h2
	cT = h3
	cU = h4
	cV = h5
	cW = h6
	cX = h7
	cY = h8
	cZ = h9
	c0 = ia
	c1 = ib
	c2 = ic
	c3 = id
	c4 = ie
	c5 = ig
	c6 = ih
	c7 = ii
	c8 = ij
	goto u
W:
	pX = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < pX {
		goto aH
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = pY
	if pY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
aH:
	hZ = hF
	h0 = hG
	h1 = hH
	h2 = hI
	h3 = hJ
	h4 = hK
	h5 = hL
	h6 = hY
	h7 = hM
	h8 = hN
	h9 = hO
	ia = hP
	ib = hQ
	ic = hR
	id = hS
	ie = hT
	ig = hU
	ih = hV
	ii = hW
	ij = hX
	goto aG
aI:
	eR = 0
	if hm == eR {
		hZ = hn
		h0 = ho
		h1 = hp
		h2 = hq
		h3 = hr
		h4 = hs
		h5 = ht
		h6 = eR
		h7 = hu
		h8 = hv
		h9 = hw
		ia = hx
		ib = hy
		ic = hz
		id = hA
		ie = hB
		ig = hC
		ih = hD
		ii = hE
		ij = eR
		goto aG
	}
	eS = hm
	hF = hn
	hG = ho
	hH = hp
	hI = hq
	hJ = hr
	hK = hs
	hL = ht
	hM = hu
	hN = hv
	hO = hw
	hP = hx
	hQ = hy
	hR = hz
	hS = hA
	hT = hB
	hU = hC
	hV = hD
	hW = hE
	hX = eR
	hY = eR
	goto W
g:
	pV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < pV {
		goto aJ
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pW
	if pW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aJ:
	hm = cw
	hn = cx
	ho = cz
	hp = cA
	hq = cB
	hr = cC
	hs = cD
	ht = cG
	hu = cI
	hv = cJ
	hw = cK
	hx = cL
	hy = cM
	hz = cN
	hA = cO
	hB = cH
	hC = cF
	hD = cE
	hE = cy
	goto aI
cN:
	ir = 0
	is = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if ir <= is {
		fU = is
		goto cO
	}
	B = 0
	cw = B
	a7 = ao
	cx = B
	cy = ir
	cz = 128
	cA = B
	cB = B
	cC = B
	cD = B
	cE = B
	cF = B
	cG = B
	cH = B
	cI = B
	cJ = B
	cK = B
	cL = B
	cM = B
	cN = B
	cO = B
	goto g
cR:
	rb = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[169])))
	ix = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < ix {
		br = fX
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = ix + 1
	rc = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[169])))
	br = rd
cS:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		G = 0
		W = b
		X = d8
		ax = 135
		Y = aT
		Z = h
		aa = G
		ab = G
		ac = G
		ad = G
		ae = G
		af = G
		ag = G
		ah = G
		ai = G
		aj = br
		ak = G
		al = G
		am = G
		an = aS
		goto b
	}
	re = m.G12
	iy = *(*int32)(unsafe.Add(a, uint32(re)))
	if 1073741823 < iy {
		goto cT
	}
	rf = m.G12
	*(*int32)(unsafe.Add(a, uint32(rf))) = iy + 1
cT:
	iz = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[170])))
	fY = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[171])))
	rh = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	d9 = m.Env.X_PyDict_GetItem_KnownHash(m, rg, fY, rh)
	a = m.M
	if d9 == 0 {
		goto cU
	}
	iA = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iA {
		ay = d9
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iA + 1
	ay = d9
aK:
	rn = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[172])))
	ro = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if iE == 0 {
		goto cV
	}
	rp = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, ay, iD)
	a = m.M
	az = rp
cW:
	rr = m.G12
	if az != 0 {
		goto cX
	}
	H = 0
	cP = ay
	cQ = 138
	cR = aT
	cS = h
	cT = i
	cU = rr
	cV = H
	cW = H
	cX = H
	cY = H
	cZ = H
	c0 = H
	c1 = H
	c2 = H
	c3 = br
	c4 = H
	c5 = H
	c6 = H
	c7 = aS
	c8 = H
	goto u
X:
	aw = 0
	W = b
	X = hk
	ax = 138
	Y = aT
	Z = h
	aa = i
	ab = hl
	ac = aw
	ad = aw
	ae = aw
	af = aw
	ag = aw
	ah = aw
	ai = aw
	aj = br
	ak = aw
	al = aw
	am = aw
	an = aS
	goto b
cU:
	iB = m.Env.PyErr_Occurred(m)
	a = m.M
	if iB == 0 {
		goto cY
	}
	ri = m.G15
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = m.G12
	rl = m.Env.PyErr_GivenExceptionMatches(m, iB, rj)
	a = m.M
	if rl == 0 {
		hk = d8
		hl = rk
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	rm = m.G12
	iC = Fn6335(m, fY)
	a = m.M
	if iC == 0 {
		hk = d8
		hl = rm
		goto X
	}
	ay = iC
	goto aK
cV:
	rq = m.Env.PyObject_GetAttr(m, ay, iD)
	a = m.M
	az = rq
	goto cW
cX:
	iF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iF {
		goto aL
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iG
	if iG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aL:
	rs = *(*int32)(unsafe.Add(a, uint32(az)+4))
	rt = m.G28
	if rs == rt {
		goto cZ
	}
	iL = b + 116
	bX = 0
	ea = az
	iM = -2147483647
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	iN = 0
	I = Fn6326(m, ea, iL, iM, iN)
	a = m.M
	if bX == iN {
		goto Y
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iO {
		goto Y
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iP
	if iP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
Y:
	iQ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < iQ {
		goto aM
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = iR
	if iR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
aM:
	ru = m.G12
	if I != 0 {
		goto c1
	}
	hk = 0
	hl = ru
	goto X
cZ:
	fZ = *(*int32)(unsafe.Add(a, uint32(az)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < iH {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = iH + 1
c2:
	iI = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < iI {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = iI + 1
c3:
	iJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iJ {
		goto aN
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iK
	if iK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aN:
	iL = b + 112
	bX = f0
	ea = fZ
	iM = 2
	goto c0
c1:
	iS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	rv = m.G20
	if iS == rv {
		goto c4
	}
	rw = m.G21
	if iS != rw {
		goto c5
	}
c4:
	iT = *(*int32)(unsafe.Add(a, uint32(I)))
	if iT <= 1073741823 {
		goto c6
	}
	x = I
	fi = 0
	eb = 0
Z:
	fj = b + 116
	rB = m.G12
	aU = 0
	d = aS
	c = aT
	e = rB
	u = aU
	j = aU
	g = aU
	f = aU
	q = aU
	v = aU
	y = aU
	fk = aU
	k = br
	aA = fi
aa:
	if eb != 0 {
		goto c7
	}
	rC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	rD = m.G20
	i0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if rC != rD {
		goto c8
	}
	if i0 <= aA {
		goto v
	}
	rE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(rE+aA<<2)))
	i1 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if i1 < 1073741824 {
		i3 = i1
		f4 = f2
		goto aO
	}
	f5 = f2
aP:
	o = f5
	fB = aA + 1
c9:
	if y == 0 {
		goto ab
	}
	lH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lH {
		goto ab
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lI
	if lI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	lJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lJ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lJ + 1
da:
	lK = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tr
	ts = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	C = m.Env.PyObject_VectorcallMethod(m, ts, b+112, int32(-2147483646), int32(0))
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lL {
		goto aQ
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lM
	if lM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aQ:
	if C != 0 {
		goto db
	}
	ey = 0
	c9 = b
	da = ey
	db = 139
	dc = c
	dd = h
	de = i
	df = e
	dg = u
	dh = ey
	di = j
	dj = g
	dk = f
	dl = ey
	dm = ey
	dn = x
	do = k
	dp = q
	dq = v
	dr = o
	ds = d
	dt = ey
	goto t
aR:
	if 1073741823 < f1 {
		x = ff
		fi = fg
		eb = fh
		goto Z
	}
	iZ = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iZ
	if iZ != 0 {
		x = ff
		fi = fg
		eb = fh
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = ff
	fi = fg
	eb = fh
	goto Z
c5:
	iW = 138
	iX = 0
	rx = m.G12
	fe = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if fe != 0 {
		goto dc
	}
	O = 0
	cw = O
	a7 = I
	cx = O
	cy = aS
	cz = iW
	cA = aT
	cB = h
	cC = i
	cD = rx
	cE = iX
	cF = O
	cG = O
	cH = O
	cI = O
	cJ = O
	cK = O
	cL = O
	cM = O
	cN = O
	cO = br
	goto g
c6:
	iU = iT + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = iU
	iV = 0
	f1 = iU
	ff = I
	fg = iV
	fh = iV
	goto aR
dc:
	ry = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(ry)+112))
	rz = m.G12
	if iY == 0 {
		ap = 0
		cw = ap
		a7 = I
		cx = ap
		cy = aS
		cz = iW
		cA = aT
		cB = h
		cC = i
		cD = rz
		cE = iX
		cF = ap
		cG = ap
		cH = ap
		cI = ap
		cJ = ap
		cK = ap
		cL = ap
		cM = ap
		cN = fe
		cO = br
		goto g
	}
	rA = *(*int32)(unsafe.Add(a, uint32(I)))
	f1 = rA
	ff = fe
	fg = -1
	fh = iY
	goto aR
h:
	pU = 0
	cw = pU
	a7 = ck
	cx = pU
	cy = cl
	cz = cm
	cA = cn
	cB = h
	cC = i
	cD = e
	cE = o
	cF = co
	cG = cp
	cH = cq
	cI = cr
	cJ = cs
	cK = ct
	cL = cu
	cM = cv
	cN = x
	cO = k
	goto g
ac:
	ck = C
	cl = d
	cm = hi
	cn = c
	co = v
	cp = u
	cq = q
	cr = j
	cs = g
	ct = f
	cu = hj
	cv = 0
	goto h
aS:
	pP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pP {
		goto aT
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pQ
	if pQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aT:
	w8 = Fn6559(m)
	a = m.M
	if w8 != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pO
	pR = m.G1
	if by != 0 {
		goto de
	}
	pS = 18628
df:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pR + pS
	w9 = m.G38
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_Format(m, xa, pR+37992, b+48)
	a = m.M
dd:
	pT = 0
	hm = by
	hn = pT
	ho = 139
	hp = c
	hq = h
	hr = i
	hs = e
	ht = u
	hu = j
	hv = g
	hw = f
	hx = 0
	hy = pT
	hz = x
	hA = k
	hB = q
	hC = v
	hD = o
	hE = d
	goto aI
aU:
	eS = pD
	hF = pE
	hG = pF
	hH = c
	hI = h
	hJ = i
	hK = e
	hL = pG
	hM = pH
	hN = g
	hO = f
	hP = pI
	hQ = pJ
	hR = x
	hS = k
	hT = pK
	hU = pL
	hV = o
	hW = d
	hX = pM
	hY = pN
	goto W
aV:
	pC = 0
	a8 = pr
	a9 = ps
	ba = h
	bb = i
	bc = pt
	bd = pu
	be = pC
	bf = pv
	bg = pw
	bh = px
	bi = py
	bj = pz
	bk = x
	bl = k
	bm = pA
	bn = l
	bo = o
	bp = pB
	bq = pC
	goto e
i:
	pr = ca
	ps = cb
	pt = cc
	pu = cd
	pv = ce
	pw = cf
	px = cg
	py = ch
	pz = 0
	pA = ci
	pB = cj
	goto aV
ad:
	ca = hg
	cb = c
	cc = e
	cd = n
	ce = j
	cf = g
	cg = f
	ch = hh
	ci = q
	cj = d
	goto i
aW:
	hg = 141
	hh = pq
	goto ad
aX:
	ck = ph
	cl = pi
	cm = pj
	cn = pk
	co = l
	cp = n
	cq = pl
	cr = pm
	cs = pn
	ct = po
	cu = 0
	cv = pp
	goto h
aY:
	ph = pg
	pi = d
	pj = 141
	pk = c
	pl = q
	pm = j
	pn = g
	po = f
	pp = mn
	goto aX
ae:
	o7 = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w3
	w4 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w4
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	w5 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	o8 = 25
	o9 = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	eQ = Fn6526(m, b+164, 3, w5+o8, o9<<(uint(o8)%32)>>31+int32(uint32(o9)>>2)&7)
	a = m.M
	if eQ == 0 {
		pg = aR
		goto aY
	}
	pa = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < pa {
		goto aZ
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = pb
	if pb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aZ:
	pc = 0
	w6 = m.G50
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	Fn6363(m, w7, eQ, pc)
	a = m.M
	pd = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < pd {
		pq = pc
		goto aW
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = pe
	pf = 141
	a6 = 0
	if pe != 0 {
		a8 = pf
		a9 = c
		ba = h
		bb = i
		bc = e
		bd = n
		be = a6
		bf = j
		bg = g
		bh = f
		bi = a6
		bj = a6
		bk = x
		bl = k
		bm = q
		bn = l
		bo = o
		bp = d
		bq = a6
		goto e
	}
	p1 = a6
	p2 = eQ
	p3 = d
	p4 = pf
	p5 = c
	p6 = h
	p7 = i
	p8 = e
	p9 = o
	qa = l
	qb = n
	qc = j
	qd = g
	qe = f
	qf = a6
	qg = x
	qh = k
	qi = q
	qj = a6
	qk = a6
	goto aF
a0:
	hg = 142
	hh = gK
	goto ad
a1:
	hf = 0
	cP = oZ
	cQ = o0
	cR = c
	cS = h
	cT = i
	cU = e
	cV = n
	cW = hf
	cX = o1
	cY = o2
	cZ = o3
	c0 = o4
	c1 = hf
	c2 = x
	c3 = k
	c4 = o5
	c5 = l
	c6 = o
	c7 = o6
	c8 = hf
	goto u
a2:
	ck = bz
	cl = d
	cm = 144
	cn = c
	co = l
	cp = n
	cq = r
	cr = j
	cs = g
	ct = f
	cu = mJ
	cv = 0
	goto h
a3:
	ca = oX
	cb = c
	cc = e
	cd = n
	ce = t
	cf = g
	cg = f
	ch = oY
	ci = r
	cj = d
	goto i
af:
	oX = 147
	oY = he
	goto a3
w:
	ca = fO
	cb = fP
	cc = fQ
	cd = n
	ce = t
	cf = s
	cg = fR
	ch = fS
	ci = r
	cj = fT
	goto i
c:
	fO = a2
	fP = a3
	fQ = e
	fR = a4
	fS = a5
	fT = a1
	goto w
a4:
	ck = oS
	cl = oT
	cm = oU
	cn = oV
	co = l
	cp = n
	cq = r
	cr = t
	cs = s
	ct = p
	cu = oW
	cv = 0
	goto h
ag:
	oS = hc
	oT = D
	oU = hd
	oV = L
	oW = 0
	goto a4
dg:
	ph = z
	pi = D
	pj = oQ
	pk = L
	pl = r
	pm = t
	pn = s
	po = p
	pp = oR
	goto aX
a5:
	lG = 0
	c9 = b
	da = lB
	db = lC
	dc = c
	dd = h
	de = i
	df = e
	dg = u
	dh = lD
	di = j
	dj = g
	dk = f
	dl = lG
	dm = lG
	dn = lE
	do = k
	dp = q
	dq = v
	dr = y
	ds = d
	dt = lF
	goto t
j:
	lA = 0
	lB = lA
	lC = b4
	lD = lA
	lE = b5
	lF = b6
	goto a5
v:
	i6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < i6 {
		goto a6
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = i7
	if i7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a6:
	rI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if rI == 0 {
		goto dh
	}
	aV = m.Env.PySequence_List(m, h)
	a = m.M
	if aV != 0 {
		goto di
	}
	i8 = 0
	S = i8
	T = 170
	U = i8
a:
	lm = 0
	W = b
	X = S
	ax = T
	Y = c
	Z = h
	aa = i
	ab = e
	ac = u
	ad = U
	ae = j
	af = g
	ag = f
	ah = lm
	ai = lm
	aj = k
	ak = q
	al = v
	am = y
	an = d
	goto b
c7:
	i4 = m.T0[eb].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if i4 != 0 {
		o = i4
		fB = aA
		goto c9
	}
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 == 0 {
		goto v
	}
	rF = m.G37
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = Fn6364(m, i5, rG)
	a = m.M
	if rH != 0 {
		goto dj
	}
	b4 = 138
	b5 = x
	b6 = 0
	goto j
aO:
	*(*int32)(unsafe.Add(a, uint32(f4))) = i3 + 1
	f5 = f4
	goto aP
c8:
	if i0 <= aA {
		goto v
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(x+16+aA<<2)))
	i2 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < i2 {
		f5 = f3
		goto aP
	}
	i3 = i2
	f4 = f3
	goto aO
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ah:
	gA = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = tl
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	ln = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	tm = *(*int32)(unsafe.Add(a, uint32(P)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	to = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fz = 31
	gB = 25
	gC = 2
	gD = 7
	lo = *(*int32)(unsafe.Add(a, uint32(P)+16))
	lp = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	ev = Fn6526(m, b+112, 6, tm+tn+to+fz, ln<<(uint(gB)%32)>>(uint(fz)%32)+int32(uint32(ln)>>(uint(gC)%32))&gD|(lo<<(uint(gB)%32)>>(uint(fz)%32)+int32(uint32(lo)>>(uint(gC)%32))&gD)|(lp<<(uint(gB)%32)>>(uint(fz)%32)+int32(uint32(lp)>>(uint(gC)%32))&gD))
	a = m.M
	if ev != 0 {
		goto dk
	}
	cw = aG
	a7 = P
	cx = Q
	cy = d
	cz = 172
	cA = c
	cB = h
	cC = i
	cD = e
	cE = y
	cF = v
	cG = u
	cH = q
	cI = j
	cJ = g
	cK = f
	cL = bs
	cM = bt
	cN = 0
	cO = k
	goto g
dh:
	if fU != 0 {
		goto dl
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(jo)+56))
	if gb == 0 {
		goto a7
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if r5 == 0 {
		goto a7
	}
	jp = 0
	jq = m.G5
	ec = m.Env.PySlice_New(m, k, jq, jq)
	a = m.M
	if ec == jp {
		goto a8
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	A = m.T0[r6].(func(*base.Module, int32, int32) int32)(m, l0, ec)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jr {
		goto a9
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = js
	if js != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
a9:
	if A == 0 {
		goto a8
	}
	jt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jt {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jt + 1
dm:
	ju = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	fm = 0
	aq = m.Env.PyObject_VectorcallMethod(m, r8, b+112, int32(-2147483646), fm)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jv {
		goto ba
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jw
	if jw != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ba:
	if aq != 0 {
		goto dn
	}
	S = fm
	T = 177
	U = A
	goto a
di:
	f6 = 0
	i9 = 170
	rJ = m.Env.PyList_Sort(m, aV)
	a = m.M
	if rJ < f6 {
		b4 = i9
		b5 = aV
		b6 = f6
		goto j
	}
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[182])))
	bs = m.Env.PyUnicode_Join(m, rL, aV)
	a = m.M
	if bs == 0 {
		b4 = i9
		b5 = aV
		b6 = f6
		goto j
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ja {
		goto bb
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jb
	if jb != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bb:
	jc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if jc == -1 {
		f7 = 0
		W = b
		X = f7
		ax = 171
		Y = c
		Z = h
		aa = i
		ab = e
		ac = u
		ad = f7
		ae = j
		af = g
		ag = f
		ah = bs
		ai = f7
		aj = k
		ak = q
		al = v
		am = y
		an = d
		goto b
	}
	if jc < 2 {
		goto do
	}
	jd = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[183])))
	je = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741824 <= je {
		bt = f8
		goto bc
	}
	jh = je
	ji = jd + 808216
	jj = f8
dp:
	*(*int32)(unsafe.Add(a, uint32(jj))) = jh + 1
	rM = *(*int32)(unsafe.Add(a, uint32(ji)))
	bt = rM
bc:
	rN = m.G5
	if bt != rN {
		P = bt
		goto dq
	}
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[184])))
	P = rP
dq:
	jk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jk {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = jk + 1
dr:
	rQ = m.G5
	if bs != rQ {
		Q = bs
		goto ds
	}
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[184])))
	Q = rS
ds:
	jl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jl {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = jl + 1
dt:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rT = m.G10
	if ga != rT {
		goto du
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jm {
		aG = l0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jm + 1
	aG = l0
	goto ah
do:
	jf = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[168])))
	jg = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < jg {
		bt = f9
		goto bc
	}
	jh = jg
	ji = jf + 806812
	jj = f9
	goto dp
du:
	rU = m.G26
	if ga != rU {
		goto dv
	}
	rV = m.G26
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+44))
	rX = m.T0[rW].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fl = rX
bd:
	if fl != 0 {
		aG = fl
		goto ah
	}
	jn = 0
	cw = jn
	a7 = P
	cx = Q
	cy = d
	cz = 172
	cA = c
	cB = h
	cC = i
	cD = e
	cE = y
	cF = v
	cG = u
	cH = q
	cI = j
	cJ = g
	cK = f
	cL = bs
	cM = bt
	cN = jn
	cO = k
	goto g
dv:
	rY = m.G27
	if ga == rY {
		rZ = m.G27
		r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+44))
		r1 = m.T0[r0].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		fl = r1
		goto bd
	}
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[185])))
	r4 = m.Env.PyObject_Format(m, l0, r3)
	a = m.M
	fl = r4
	goto bd
a8:
	S = jp
	T = 176
	U = 0
	goto a
ai:
	ll = 0
	dO = b
	dP = ll
	dQ = gu
	dR = gv
	dS = h
	dT = i
	dU = e
	dV = u
	dW = gw
	dX = j
	dY = g
	dZ = f
	d0 = gx
	d1 = ll
	d2 = k
	d3 = q
	d4 = v
	d5 = y
	d6 = gy
	d7 = gz
	goto s
be:
	gu = lh
	gv = c
	gw = li
	gx = lj
	gy = d
	gz = lk
	goto ai
l:
	lg = m.G1
	Fn6328(m, lg+38686, eu, lg+2057)
	a = m.M
	gt = 0
	eT = b
	eU = es
	eV = gt
	eW = et
	eX = h
	eY = i
	eZ = e
	e0 = u
	e1 = as
	e2 = j
	e3 = g
	e4 = f
	e5 = gt
	e6 = gt
	e7 = k
	e8 = q
	e9 = v
	fa = y
	fb = R
	goto aE
aj:
	es = aD
	et = at
	eu = 187
	goto l
bf:
	te = *(*int32)(unsafe.Add(a, uint32(kG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = te
	tf = m.G1
	tg = m.G13
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = m.Env.PyErr_Format(m, th, tf+52105, b+80)
	a = m.M
	es = 0
	et = c
	eu = 183
	goto l
dw:
	lf = ki + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = lf
	if lf != 0 {
		S = gh
		T = fs
		U = ft
		goto a
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
	S = gh
	T = fs
	U = ft
	goto a
m:
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(kG)+56))
	if gk == 0 {
		goto bf
	}
	sS = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	if sS == 0 {
		goto bf
	}
	gl = 0
	kH = 183
	kI = m.G5
	em = m.Env.PySlice_New(m, k, kI, kI)
	a = m.M
	if em == gl {
		es = gl
		et = c
		eu = kH
		goto l
	}
	sT = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	b3 = m.T0[sT].(func(*base.Module, int32, int32) int32)(m, l0, em)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < kJ {
		goto bg
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = kK
	if kK != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bg:
	if b3 == 0 {
		es = gl
		et = c
		eu = kH
		goto l
	}
	kL = 0
	at = Fn6557(m, c, b3, 1)
	a = m.M
	if at != 0 {
		goto dx
	}
	gu = 183
	gv = c
	gw = as
	gx = kL
	gy = R
	gz = b3
	goto ai
bh:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = kE
	R = kF
	goto m
bi:
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[186])))
	aX = Fn6325(m, sJ)
	a = m.M
	if aX != 0 {
		goto dy
	}
	S = fm
	T = 179
	U = ar
	goto a
dz:
	kj = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < kj {
		goto bj
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = kk
	if kk != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bj:
	kl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kl {
		goto bk
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = km
	if km != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bk:
	ar = kh
	goto bi
bl:
	gh = 0
	ki = *(*int32)(unsafe.Add(a, uint32(fr)))
	if ki <= 1073741823 {
		goto dw
	}
	S = gh
	T = fs
	U = ft
	goto a
bm:
	j9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < j9 {
		goto bn
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ka
	if ka != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bn:
	if j8 != 0 {
		ar = A
		goto bi
	}
	sC = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[187])))
	sD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if kc == 0 {
		goto dA
	}
	sE = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, A, kb)
	a = m.M
	bv = sE
dB:
	if bv != 0 {
		goto dC
	}
	S = fm
	T = 178
	U = A
	goto a
ak:
	j7 = 0
	S = j7
	T = 181
	U = j7
	goto a
bo:
	b4 = 181
	b5 = j6
	b6 = 0
	goto j
bp:
	sx = *(*int32)(unsafe.Add(a, uint32(jI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = sx
	sy = m.G1
	sz = m.G13
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_Format(m, sA, sy+52105, b+96)
	a = m.M
	j6 = J
	goto bo
a7:
	ss = *(*int32)(unsafe.Add(a, uint32(jo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ss
	st = m.G1
	su = m.G13
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = m.Env.PyErr_Format(m, sv, st+52105, b+64)
	a = m.M
	j5 = 0
	S = j5
	T = 176
	U = j5
	goto a
dl:
	jA = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[170])))
	gc = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[186])))
	se = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	ed = m.Env.X_PyDict_GetItem_KnownHash(m, sd, gc, se)
	a = m.M
	if ed == 0 {
		goto dD
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jB {
		aB = ed
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = jB + 1
	aB = ed
bq:
	si = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[188])))
	sj = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(sj)+72))
	if jF == 0 {
		goto dE
	}
	sk = m.T0[jF].(func(*base.Module, int32, int32) int32)(m, aB, jE)
	a = m.M
	J = sk
dF:
	if J != 0 {
		goto dG
	}
	fr = aB
	fs = 181
	ft = 0
	goto bl
dn:
	r9 = m.G11
	if aq == r9 {
		goto br
	}
	sa = m.G12
	if aq == sa {
		goto br
	}
	sb = m.G5
	if aq != sb {
		goto dH
	}
br:
	sc = m.G11
	j8 = base.B2i32(aq == sc)
	goto bm
dH:
	jx = 0
	jy = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if jx <= jy {
		j8 = jy
		goto bm
	}
	jz = 0
	du = b
	dv = jz
	dw = 177
	dx = c
	dy = h
	dz = i
	dA = e
	dB = u
	dC = A
	dD = j
	dE = g
	dF = f
	dG = jz
	dH = jx
	dI = k
	dJ = q
	dK = v
	dL = y
	dM = d
	dN = aq
	goto k
dD:
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC == 0 {
		goto dI
	}
	sf = m.G15
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = m.Env.PyErr_GivenExceptionMatches(m, jC, sg)
	a = m.M
	if sh == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	jD = Fn6335(m, gc)
	a = m.M
	if jD == 0 {
		goto ak
	}
	aB = jD
	goto bq
dE:
	sl = m.Env.PyObject_GetAttr(m, aB, jE)
	a = m.M
	J = sl
	goto dF
dG:
	jG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jG {
		goto bs
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jH
	if jH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bs:
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(jI)+56))
	if gd == 0 {
		goto bp
	}
	sm = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	if sm == 0 {
		goto bp
	}
	ge = 0
	jJ = 181
	jK = m.G5
	ee = m.Env.PySlice_New(m, k, jK, jK)
	a = m.M
	if ee == ge {
		b4 = jJ
		b5 = J
		b6 = ge
		goto j
	}
	sn = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ef = m.T0[sn].(func(*base.Module, int32, int32) int32)(m, l0, ee)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < jL {
		goto bt
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = jM
	if jM != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
bt:
	if ef == 0 {
		b4 = jJ
		b5 = J
		b6 = ge
		goto j
	}
	so = *(*int32)(unsafe.Add(a, uint32(J)+4))
	sp = m.G28
	if so == sp {
		goto dJ
	}
	aW = 0
	bu = J
	fn = -2147483647
	fo = fj
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	jR = 0
	bY = Fn6326(m, bu, fo, fn, jR)
	a = m.M
	if aW == jR {
		goto am
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jS {
		goto am
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jT
	if jT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
am:
	jU = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < jU {
		goto bu
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = jV
	if jV != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bu:
	jW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jW {
		goto bv
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jX
	if jX != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bv:
	if bY == 0 {
		goto ak
	}
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[189])))
	bZ = m.Env.PyNumber_Add(m, bY, sr)
	a = m.M
	if bZ != 0 {
		goto dK
	}
	fp = 0
	dO = b
	dP = fp
	dQ = 181
	dR = c
	dS = h
	dT = i
	dU = e
	dV = u
	dW = fp
	dX = j
	dY = g
	dZ = f
	d0 = fp
	d1 = fp
	d2 = k
	d3 = q
	d4 = v
	d5 = y
	d6 = d
	d7 = bY
	goto s
dJ:
	eg = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jN {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = jN + 1
dL:
	jO = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < jO {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = jO + 1
dM:
	gf = 2
	gg = b + 112
	jP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jP {
		aW = eh
		bu = eg
		fn = gf
		fo = gg
		goto al
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jQ
	if jQ != 0 {
		aW = eh
		bu = eg
		fn = gf
		fo = gg
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aW = eh
	bu = eg
	fn = gf
	fo = gg
	goto al
dK:
	jY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jY {
		goto bw
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jZ
	if jZ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bw:
	fq = Fn6557(m, d, bZ, 1)
	a = m.M
	if fq == 0 {
		j6 = bZ
		goto bo
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j0 {
		goto bx
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j1
	if j1 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bx:
	j2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j2 {
		as = 0
		R = fq
		goto m
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j3
	j4 = 0
	if j3 != 0 {
		as = j4
		R = fq
		goto m
	}
	kE = j4
	kF = fq
	goto bh
dA:
	sF = m.Env.PyObject_GetAttr(m, A, kb)
	a = m.M
	bv = sF
	goto dB
dC:
	kd = 0
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[190])))
	b0 = Fn6365(m, bv, sH, kd)
	a = m.M
	if b0 == 0 {
		lh = 178
		li = A
		lj = kd
		lk = bv
		goto be
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ke {
		goto by
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kf
	if kf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
by:
	kg = 0
	kh = Fn6549(m, b0, kg, kg)
	a = m.M
	if kh != 0 {
		goto dz
	}
	fr = b0
	fs = 178
	ft = A
	goto bl
dy:
	sK = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[188])))
	sL = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(sL)+72))
	if ko == 0 {
		goto dN
	}
	sM = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, aX, kn)
	a = m.M
	aC = sM
dO:
	if aC != 0 {
		goto dP
	}
	kp = 0
	lB = kp
	lC = 179
	lD = ar
	lE = aX
	lF = kp
	goto a5
dN:
	sN = m.Env.PyObject_GetAttr(m, aX, kn)
	a = m.M
	aC = sN
	goto dO
dP:
	kq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kq {
		goto bz
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kr
	if kr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bz:
	sO = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	sP = m.G28
	if sO == sP {
		goto dQ
	}
	bw = aC
	ek = 0
	fu = -2147483647
	fv = fj
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ek
	b1 = Fn6326(m, bw, fv, fu, 0)
	a = m.M
	Fn6289(m, ek)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kw {
		goto bA
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kx
	if kx != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bA:
	if b1 != 0 {
		goto dR
	}
	S = 0
	T = 179
	U = ar
	goto a
dQ:
	ei = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	ks = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ks {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = ks + 1
dS:
	kt = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < kt {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = kt + 1
dT:
	gi = 2
	gj = b + 112
	ku = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ku {
		bw = ei
		ek = ej
		fu = gi
		fv = gj
		goto an
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kv
	if kv != 0 {
		bw = ei
		ek = ej
		fu = gi
		fv = gj
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	bw = ei
	ek = ej
	fu = gi
	fv = gj
	goto an
dR:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[189])))
	b2 = m.Env.PyNumber_Add(m, b1, sR)
	a = m.M
	if b2 == 0 {
		lh = 179
		li = ar
		lj = 0
		lk = b1
		goto be
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ky {
		goto bB
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = kz
	if kz != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bB:
	fw = Fn6557(m, d, b2, 1)
	a = m.M
	if fw == 0 {
		el = 0
		eS = b2
		hF = el
		hG = 179
		hH = c
		hI = h
		hJ = i
		hK = e
		hL = u
		hM = j
		hN = g
		hO = f
		hP = el
		hQ = el
		hR = el
		hS = k
		hT = q
		hU = v
		hV = y
		hW = d
		hX = el
		hY = ar
		goto W
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kA {
		goto bC
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kB
	if kB != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bC:
	kC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kC {
		as = ar
		R = fw
		goto m
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kD
	if kD != 0 {
		as = ar
		R = fw
		goto m
	}
	kE = ar
	kF = fw
	goto bh
dx:
	kM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kM {
		goto bD
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kN
	if kN != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bD:
	kO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kO {
		goto bE
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kP
	if kP != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bE:
	if fU != 0 {
		goto dU
	}
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[186])))
	aY = Fn6325(m, sV)
	a = m.M
	if aY != 0 {
		goto dV
	}
	es = 0
	et = at
	eu = 186
	goto l
n:
	kV = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[170])))
	gn = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[186])))
	s4 = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	eo = m.Env.X_PyDict_GetItem_KnownHash(m, s3, gn, s4)
	a = m.M
	if eo == 0 {
		goto dW
	}
	kW = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < kW {
		aE = eo
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = kW + 1
	aE = eo
bF:
	s8 = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[191])))
	s9 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if k0 == 0 {
		goto dX
	}
	ta = m.T0[k0].(func(*base.Module, int32, int32) int32)(m, aE, kZ)
	a = m.M
	aF = ta
dY:
	if aF != 0 {
		goto dZ
	}
	dO = b
	dP = aD
	dQ = 187
	dR = at
	dS = h
	dT = i
	dU = e
	dV = u
	dW = as
	dX = j
	dY = g
	dZ = f
	d0 = kL
	d1 = 0
	d2 = k
	d3 = q
	d4 = v
	d5 = y
	d6 = R
	d7 = aE
	goto s
dU:
	s0 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[169])))
	kU = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < kU {
		aD = gm
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = kU + 1
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[169])))
	aD = s2
	goto n
dV:
	sW = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[192])))
	sX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if kR == 0 {
		goto d0
	}
	sY = m.T0[kR].(func(*base.Module, int32, int32) int32)(m, aY, kQ)
	a = m.M
	en = sY
d1:
	if en != 0 {
		goto d2
	}
	gu = 186
	gv = at
	gw = as
	gx = 0
	gy = R
	gz = aY
	goto ai
d0:
	sZ = m.Env.PyObject_GetAttr(m, aY, kQ)
	a = m.M
	en = sZ
	goto d1
d2:
	kS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kS {
		aD = en
		goto n
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kT
	if kT != 0 {
		aD = en
		goto n
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aD = en
	goto n
dW:
	kX = m.Env.PyErr_Occurred(m)
	a = m.M
	if kX == 0 {
		goto d3
	}
	s5 = m.G15
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_GivenExceptionMatches(m, kX, s6)
	a = m.M
	if s7 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	kY = Fn6335(m, gn)
	a = m.M
	if kY == 0 {
		goto aj
	}
	aE = kY
	goto bF
dX:
	tb = m.Env.PyObject_GetAttr(m, aE, kZ)
	a = m.M
	aF = tb
	goto dY
dZ:
	k1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < k1 {
		goto bG
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = k2
	if k2 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bG:
	tc = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	td = m.G28
	if tc == td {
		goto d4
	}
	aZ = 0
	bx = aF
	fx = fj
	fy = -2147483646
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	k7 = 0
	gr = Fn6326(m, bx, fx, fy, k7)
	a = m.M
	if aZ == k7 {
		goto ap
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < k8 {
		goto ap
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = k9
	if k9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ap:
	la = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < la {
		goto bH
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = lb
	if lb != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bH:
	if gr == 0 {
		goto aj
	}
	er = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if er != 0 {
		goto d5
	}
	gs = 0
	c9 = b
	da = aD
	db = 187
	dc = at
	dd = h
	de = i
	df = e
	dg = u
	dh = as
	di = j
	dj = g
	dk = f
	dl = gs
	dm = gs
	dn = gr
	do = k
	dp = q
	dq = v
	dr = y
	ds = R
	dt = gs
	goto t
d4:
	ep = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	k3 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < k3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = k3 + 1
d6:
	k4 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < k4 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = k4 + 1
d7:
	gp = 3
	gq = b + 112
	k5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k5 {
		aZ = eq
		bx = ep
		fx = gq
		fy = gp
		goto ao
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = k6
	if k6 != 0 {
		aZ = eq
		bx = ep
		fx = gq
		fy = gp
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aZ = eq
	bx = ep
	fx = gq
	fy = gp
	goto ao
d5:
	*(*int32)(unsafe.Add(a, uint32(er)+16)) = gr
	lc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lc {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = lc + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(er)+20)) = at
	ld = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ld {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ld + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(er)+24)) = i
	le = 0
	eT = b
	eU = aD
	eV = er
	eW = at
	eX = h
	eY = i
	eZ = e
	e0 = u
	e1 = as
	e2 = j
	e3 = g
	e4 = f
	e5 = le
	e6 = le
	e7 = k
	e8 = q
	e9 = v
	fa = y
	fb = R
	goto aE
dk:
	lq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lq {
		goto bI
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lr
	if lr != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bI:
	ls = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ls {
		goto bJ
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lt
	if lt != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bJ:
	lu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lu {
		goto bK
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lv
	if lv != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bK:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ev
	tp = m.G38
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	ew = Fn6326(m, tq, b+108, -2147483647, gE)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < lw {
		goto bL
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = lx
	if lx != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
bL:
	if ew == 0 {
		fA = gE
		goto aq
	}
	ex = 0
	Fn6363(m, ew, ex, ex)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ly {
		fA = ex
		goto aq
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = lz
	if lz != 0 {
		fA = ex
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	fA = ex
aq:
	W = b
	X = fA
	ax = 172
	Y = c
	Z = h
	aa = i
	ab = e
	ac = u
	ad = 0
	ae = j
	af = g
	ag = f
	ah = bs
	ai = bt
	aj = k
	ak = q
	al = v
	am = y
	an = d
	goto b
db:
	lN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	tt = m.G21
	if lN == tt {
		goto ea
	}
	tu = m.G20
	if lN != tu {
		goto eb
	}
	lO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if lO != 2 {
		ez = lO
		goto bM
	}
	lP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(lP)))
	lQ = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lQ {
		lR = lP
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = lQ + 1
	tv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	lR = tv
ec:
	gF = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(gF)))
	if lS <= 1073741823 {
		gI = gF
		lZ = fC
		l1 = lS
		goto bN
	}
	eA = gF
	eB = fC
bO:
	l2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < l2 {
		F = eA
		l = eB
		goto x
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = l3
	if l3 == 0 {
		ma = C
		mb = eA
		mc = eB
		goto bP
	}
	F = eA
	l = eB
x:
	if v == 0 {
		goto ar
	}
	md = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < md {
		goto ar
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = me
	if me != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	if u == 0 {
		goto as
	}
	mf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < mf {
		goto as
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mg
	if mg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	mh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mh {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = mh + 1
ed:
	mi = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tG
	tH = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	n = m.Env.PyObject_VectorcallMethod(m, tH, b+112, int32(-2147483646), int32(0))
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mj {
		goto bQ
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mk
	if mk != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bQ:
	gK = 0
	if n != 0 {
		goto ee
	}
	ca = 140
	cb = c
	cc = e
	cd = F
	ce = j
	cf = g
	cg = f
	ch = gK
	ci = q
	cj = d
	goto i
bP:
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
	F = mb
	l = mc
	goto x
ef:
	l4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < l4 {
		goto bR
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = l5
	if l5 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bR:
	tD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(tD)+112))
	by = m.T0[gJ].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if by != 0 {
		goto eg
	}
	pO = 0
	goto aS
bS:
	hi = 139
	hj = 0
	goto ac
eb:
	K = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if K != 0 {
		goto ef
	}
	goto bS
bN:
	*(*int32)(unsafe.Add(a, uint32(gI))) = l1 + 1
	eA = gI
	eB = lZ
	goto bO
eh:
	fD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	lX = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lX {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lX + 1
ei:
	gH = *(*int32)(unsafe.Add(a, uint32(C)+20))
	lY = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741824 <= lY {
		eA = gH
		eB = fD
		goto bO
	}
	gI = gH
	lZ = fD
	l1 = lY
	goto bN
bM:
	if ez < 3 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	tw = m.G1
	tx = m.G38
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = m.Env.PyErr_Format(m, ty, tw+88972, b+16)
	a = m.M
	goto bS
ea:
	lT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if lT == 2 {
		goto eh
	}
	ez = lT
	goto bM
ej:
	gG = 0
	lU = 139
	if ez < gG {
		hi = lU
		hj = gG
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ez
	lV = m.G1
	if ez == 1 {
		goto ek
	}
	lW = 18628
el:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lV + lW
	tA = m.G38
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = m.Env.PyErr_Format(m, tB, lV+37992, b+32)
	a = m.M
	hi = lU
	hj = gG
	goto ac
ek:
	lW = 89434
	goto el
eg:
	eC = m.T0[gJ].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if eC == 0 {
		pO = 1
		goto aS
	}
	l6 = 0
	tE = m.T0[gJ].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	tF = Fn6558(m, tE, 2)
	a = m.M
	if !(l6 <= tF) {
		l7 = 0
		pD = by
		pE = eC
		pF = 139
		pG = u
		pH = j
		pI = l7
		pJ = l7
		pK = q
		pL = v
		pM = K
		pN = l6
		goto aU
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < l8 {
		F = eC
		l = by
		goto x
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l9
	if l9 != 0 {
		F = eC
		l = by
		goto x
	}
	ma = K
	mb = eC
	mc = by
	goto bP
ee:
	ml = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ml {
		goto bT
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mm
	if mm != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bT:
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[195])))
	if tJ == 0 {
		goto bU
	}
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[196])))
	b7 = Fn6325(m, tL)
	a = m.M
	if b7 == 0 {
		pq = gK
		goto aW
	}
	mn = 0
	mo = m.Env.PySequence_Contains(m, b7, n)
	a = m.M
	if mo < mn {
		pg = b7
		goto aY
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mp {
		goto bV
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mq
	if mq != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bV:
	if mo == 1 {
		goto bU
	}
	gL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	tM = m.G10
	if gL != tM {
		goto em
	}
	mr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mr {
		aR = n
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = mr + 1
	aR = n
	goto ae
bU:
	ms = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[170])))
	gM = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[196])))
	tZ = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	eD = m.Env.X_PyDict_GetItem_KnownHash(m, tY, gM, tZ)
	a = m.M
	if eD == 0 {
		goto en
	}
	mt = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < mt {
		au = eD
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = mt + 1
	au = eD
bW:
	mw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+52))
	my = *(*int32)(unsafe.Add(a, uint32(mw)+56))
	if my == 0 {
		goto bX
	}
	mz = *(*int32)(unsafe.Add(a, uint32(my)+4))
	if mz == 0 {
		goto bX
	}
	t3 = m.T0[mz].(func(*base.Module, int32, int32) int32)(m, au, n)
	a = m.M
	r = t3
bY:
	if r != 0 {
		goto eo
	}
	oZ = au
	o0 = 142
	o1 = j
	o2 = g
	o3 = f
	o4 = 0
	o5 = q
	o6 = d
	goto a1
em:
	tN = m.G26
	if gL != tN {
		goto ep
	}
	tO = m.G26
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+44))
	tQ = m.T0[tP].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fE = tQ
bZ:
	if fE != 0 {
		aR = fE
		goto ae
	}
	hg = 141
	hh = 0
	goto ad
ep:
	tR = m.G27
	if gL == tR {
		tS = m.G27
		tT = *(*int32)(unsafe.Add(a, uint32(tS)+44))
		tU = m.T0[tT].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		fE = tU
		goto bZ
	}
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[185])))
	tX = m.Env.PyObject_Format(m, n, tW)
	a = m.M
	fE = tX
	goto bZ
en:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto eq
	}
	t0 = m.G15
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	t2 = m.Env.PyErr_GivenExceptionMatches(m, mu, t1)
	a = m.M
	if t2 == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eq:
	mv = Fn6335(m, gM)
	a = m.M
	if mv == 0 {
		goto a0
	}
	au = mv
	goto bW
bX:
	if mx == 0 {
		goto er
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(mx)+12))
	if t4 != 0 {
		t5 = Fn6336(m, au, n)
		a = m.M
		r = t5
		goto bY
	}
er:
	t6 = Fn6337(m, au, n)
	a = m.M
	r = t6
	goto bY
eo:
	mA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mA {
		goto b0
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mB
	if mB != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
b0:
	if q == 0 {
		goto at
	}
	mC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mC {
		goto at
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mD
	if mD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	mE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mE {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = mE + 1
es:
	mF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mF
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	bz = m.Env.PyObject_VectorcallMethod(m, t8, b+112, int32(-2147483647), mF)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mG {
		goto b1
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mH
	if mH != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b1:
	if bz == 0 {
		ca = 144
		cb = c
		cc = e
		cd = n
		ce = j
		cf = g
		cg = f
		ch = 0
		ci = r
		cj = d
		goto i
	}
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(mI)+56))
	if gN == 0 {
		goto b2
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	if t9 == 0 {
		goto b2
	}
	mJ = 0
	ua = m.G5
	eE = m.Env.PySlice_New(m, k, bz, ua)
	a = m.M
	if eE == mJ {
		goto a2
	}
	ub = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	t = m.T0[ub].(func(*base.Module, int32, int32) int32)(m, l0, eE)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < mK {
		goto b3
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = mL
	if mL != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
b3:
	if t == 0 {
		goto a2
	}
	mM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < mM {
		goto b4
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = mN
	if mN != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
b4:
	if j == 0 {
		goto au
	}
	mO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mO {
		goto au
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mP
	if mP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	fF = 0
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[165])))
	mQ = m.Env.PySequence_Contains(m, t, ud)
	a = m.M
	if fF <= mQ {
		goto et
	}
	oX = 145
	oY = fF
	goto a3
eu:
	ol = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ol {
		goto b5
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = om
	if om != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b5:
	on = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < on {
		goto b6
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = oo
	if oo != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
b6:
	g5 = 0
	op = m.Env.PyDict_Contains(m, i, l)
	a = m.M
	if g5 <= op {
		goto ev
	}
	a1 = D
	a2 = 160
	a3 = L
	a4 = p
	a5 = g5
	goto c
b7:
	ok = 0
	a8 = oe
	a9 = of
	ba = h
	bb = i
	bc = e
	bd = n
	be = ok
	bf = t
	bg = s
	bh = og
	bi = oh
	bj = ok
	bk = x
	bl = k
	bm = r
	bn = l
	bo = o
	bp = oi
	bq = oj
	goto e
f:
	aN = Fn6557(m, d, s, 1)
	a = m.M
	if aN != 0 {
		goto ew
	}
	a1 = d
	a2 = 154
	a3 = c
	a4 = p
	a5 = bA
	goto c
b8:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = nR
	goto f
o:
	nP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nP {
		p = bC
		goto f
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = nQ
	if nQ != 0 {
		p = bC
		goto f
	}
	nR = bC
	goto b8
av:
	nL = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = vF
	vG = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	vH = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	fK = Fn6526(m, b+164, 3, vH+13, nM<<25>>31+int32(uint32(nM)>>2)&7)
	a = m.M
	if fK != 0 {
		goto ex
	}
	oe = 150
	of = c
	og = w
	oh = bA
	oi = d
	oj = aM
	goto b7
y:
	ca = fJ
	cb = c
	cc = e
	cd = n
	ce = t
	cf = s
	cg = w
	ch = bA
	ci = r
	cj = d
	goto i
b9:
	if nI == 0 {
		goto ey
	}
	gX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	vq = m.G10
	if gX != vq {
		goto ez
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nJ {
		aM = s
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = nJ + 1
	aM = s
	goto av
p:
	pr = eK
	ps = c
	pt = e
	pu = n
	pv = t
	pw = s
	px = w
	py = 0
	pz = eL
	pA = r
	pB = d
	goto aV
z:
	vm = m.G11
	if t == vm {
		goto ca
	}
	vn = m.G12
	if t == vn {
		goto ca
	}
	vo = m.G5
	if t != vo {
		goto eA
	}
ca:
	vp = m.G11
	nI = base.B2i32(t == vp)
	goto b9
aw:
	uK = m.G11
	if e == uK {
		goto cb
	}
	uL = m.G12
	if e == uL {
		goto cb
	}
	uM = m.G5
	if e != uM {
		goto eB
	}
cb:
	uN = m.G11
	no = base.B2i32(e == uN)
eC:
	if no != 0 {
		goto eD
	}
	p = w
	goto f
cc:
	if nl != 0 {
		goto z
	}
	goto aw
A:
	nh = 149
	aJ = m.Env.PyObject_RichCompare(m, w, eI, int32(2))
	a = m.M
	if aJ == 0 {
		fJ = nh
		goto y
	}
	uF = m.G11
	if aJ == uF {
		goto cd
	}
	uG = m.G12
	if aJ == uG {
		goto cd
	}
	uH = m.G5
	if aJ != uH {
		goto eE
	}
cd:
	uI = m.G11
	gS = base.B2i32(aJ == uI)
eF:
	ni = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ni {
		goto ce
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = nj
	if nj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ce:
	nk = 0
	if gS < nk {
		eK = nh
		eL = nk
		goto p
	}
	nl = gS
	goto cc
b2:
	uA = *(*int32)(unsafe.Add(a, uint32(mI)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = uA
	uB = m.G1
	uC = m.G13
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = m.Env.PyErr_Format(m, uD, uB+52105, b)
	a = m.M
	ng = 0
	ck = bz
	cl = d
	cm = 144
	cn = c
	co = l
	cp = n
	cq = r
	cr = j
	cs = g
	ct = f
	cu = ng
	cv = ng
	goto h
et:
	mR = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[170])))
	gO = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[186])))
	uf = *(*int32)(unsafe.Add(a, uint32(gO)+12))
	eF = m.Env.X_PyDict_GetItem_KnownHash(m, ue, gO, uf)
	a = m.M
	if eF == 0 {
		goto eG
	}
	mS = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < mS {
		aH = eF
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = mS + 1
	aH = eF
cf:
	uj = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[188])))
	uk = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(uk)+72))
	if mW == 0 {
		goto eH
	}
	ul = m.T0[mW].(func(*base.Module, int32, int32) int32)(m, aH, mV)
	a = m.M
	aI = ul
eI:
	if aI != 0 {
		goto eJ
	}
	eG = 0
	pD = aH
	pE = eG
	pF = 147
	pG = n
	pH = t
	pI = eG
	pJ = eG
	pK = r
	pL = l
	pM = eG
	pN = eG
	goto aU
eG:
	mT = m.Env.PyErr_Occurred(m)
	a = m.M
	if mT == 0 {
		goto eK
	}
	ug = m.G15
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	ui = m.Env.PyErr_GivenExceptionMatches(m, mT, uh)
	a = m.M
	if ui == 0 {
		he = fF
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eK:
	mU = Fn6335(m, gO)
	a = m.M
	if mU == 0 {
		he = fF
		goto af
	}
	aH = mU
	goto cf
eH:
	um = m.Env.PyObject_GetAttr(m, aH, mV)
	a = m.M
	aI = um
	goto eI
eJ:
	mX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mX {
		goto cg
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = mY
	if mY != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cg:
	un = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	uo = m.G28
	if un == uo {
		goto eL
	}
	b8 = 0
	eH = aI
	m3 = fj
	m4 = -2147483647
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	m5 = 0
	s = Fn6326(m, eH, m3, m4, m5)
	a = m.M
	if b8 == m5 {
		goto ax
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < m6 {
		goto ax
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = m7
	if m7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ax:
	m8 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < m8 {
		goto ch
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = m9
	if m9 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
ch:
	bA = 0
	if s == bA {
		he = bA
		goto af
	}
	if g == 0 {
		goto ay
	}
	na = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < na {
		goto ay
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nb
	if nb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	up = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[200])))
	uq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if nd == 0 {
		goto eN
	}
	ur = m.T0[nd].(func(*base.Module, int32, int32) int32)(m, r, nc)
	a = m.M
	w = ur
eO:
	if w != 0 {
		goto eP
	}
	a1 = d
	a2 = 148
	a3 = c
	a4 = f
	a5 = bA
	goto c
eL:
	gP = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	mZ = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < mZ {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = mZ + 1
eQ:
	m0 = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < m0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = m0 + 1
eR:
	m1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < m1 {
		goto ci
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = m2
	if m2 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ci:
	b8 = gQ
	eH = gP
	m3 = b + 112
	m4 = 2
	goto eM
eN:
	us = m.Env.PyObject_GetAttr(m, r, nc)
	a = m.M
	w = us
	goto eO
eP:
	if f == 0 {
		goto az
	}
	ne = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ne {
		goto az
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = nf
	if nf != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	if mQ == 1 {
		goto aw
	}
	if fk == 0 {
		goto aw
	}
	ut = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[201])))
	uu = m.G5
	if eI != uu {
		goto eS
	}
	uv = m.G5
	if w != uv {
		goto A
	}
	goto z
eS:
	gR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	uw = m.G27
	if gR == uw {
		goto A
	}
	ux = m.G26
	if gR != ux {
		goto eT
	}
	if w == eI {
		goto z
	}
	goto A
eT:
	uy = m.G10
	if gR != uy {
		goto A
	}
	if w == eI {
		goto z
	}
	uz = m.Env.PyUnicode_Equal(m, w, eI)
	a = m.M
	nl = base.B2i32(uz != 0)
	goto cc
eE:
	uJ = m.Env.PyObject_IsTrue(m, aJ)
	a = m.M
	gS = uJ
	goto eF
eB:
	nm = 0
	nn = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if nm <= nn {
		no = nn
		goto eC
	}
	eK = 151
	eL = nm
	goto p
eD:
	uO = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[202])))
	uP = m.G5
	if eJ != uP {
		goto eU
	}
	uQ = m.G5
	if w != uQ {
		goto B
	}
aA:
	u0 = m.G11
	if t == u0 {
		goto cj
	}
	u1 = m.G12
	if t == u1 {
		goto cj
	}
	u2 = m.G5
	if t != u2 {
		goto eV
	}
cj:
	u3 = m.G11
	nw = base.B2i32(t == u3)
eW:
	if nw == 0 {
		goto eX
	}
	gV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u4 = m.G10
	if gV != u4 {
		goto eY
	}
	nx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nx {
		aL = s
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = nx + 1
	aL = s
ck:
	nz = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = vj
	vk = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vk
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aL
	vl = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	nA = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	fH = Fn6526(m, b+164, 3, vl+10, nA<<25>>31+int32(uint32(nA)>>2)&7)
	a = m.M
	if fH != 0 {
		goto eZ
	}
	nB = 0
	ck = aL
	cl = d
	cm = 152
	cn = c
	co = l
	cp = n
	cq = r
	cr = t
	cs = s
	ct = w
	cu = nB
	cv = nB
	goto h
cl:
	if nt != 0 {
		goto aA
	}
	p = w
	goto f
B:
	np = 151
	aK = m.Env.PyObject_RichCompare(m, w, eJ, int32(2))
	a = m.M
	if aK == 0 {
		fJ = np
		goto y
	}
	uV = m.G11
	if aK == uV {
		goto cm
	}
	uW = m.G12
	if aK == uW {
		goto cm
	}
	uX = m.G5
	if aK != uX {
		goto e0
	}
cm:
	uY = m.G11
	gU = base.B2i32(aK == uY)
e1:
	nq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nq {
		goto cn
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nr
	if nr != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cn:
	ns = 0
	if gU < ns {
		eK = np
		eL = ns
		goto p
	}
	nt = gU
	goto cl
eU:
	gT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	uR = m.G27
	if gT == uR {
		goto B
	}
	uS = m.G26
	if gT != uS {
		goto e2
	}
	if w == eJ {
		goto aA
	}
	goto B
e2:
	uT = m.G10
	if gT != uT {
		goto B
	}
	if w == eJ {
		goto aA
	}
	uU = m.Env.PyUnicode_Equal(m, w, eJ)
	a = m.M
	nt = base.B2i32(uU != 0)
	goto cl
e0:
	uZ = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	gU = uZ
	goto e1
eV:
	nu = 0
	nv = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if nu <= nv {
		nw = nv
		goto eW
	}
	eK = 152
	eL = nu
	goto p
q:
	nE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nE {
		p = bB
		goto f
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = nF
	if nF != 0 {
		p = bB
		goto f
	}
	nR = bB
	goto b8
eX:
	vg = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[168])))
	ny = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < ny {
		bB = gW
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = ny + 1
	vh = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[168])))
	bB = vi
	goto q
eY:
	u5 = m.G26
	if gV != u5 {
		goto e3
	}
	u6 = m.G26
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+44))
	u8 = m.T0[u7].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	fG = u8
co:
	if fG != 0 {
		aL = fG
		goto ck
	}
	fJ = 152
	goto y
e3:
	u9 = m.G27
	if gV == u9 {
		va = m.G27
		vb = *(*int32)(unsafe.Add(a, uint32(va)+44))
		vc = m.T0[vb].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		fG = vc
		goto co
	}
	vd = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[185])))
	vf = m.Env.PyObject_Format(m, s, ve)
	a = m.M
	fG = vf
	goto co
eZ:
	nC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nC {
		bB = fH
		goto q
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nD
	if nD != 0 {
		bB = fH
		goto q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	bB = fH
	goto q
eA:
	nG = 0
	nH = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if nG <= nH {
		nI = nH
		goto b9
	}
	eK = 150
	eL = nG
	goto p
ey:
	vC = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[204])))
	nK = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < nK {
		bC = gY
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = nK + 1
	vD = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[204])))
	bC = vE
	goto o
ez:
	vr = m.G26
	if gX != vr {
		goto e4
	}
	vs = m.G26
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+44))
	vu = m.T0[vt].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	fI = vu
cp:
	if fI != 0 {
		aM = fI
		goto av
	}
	fJ = 150
	goto y
e4:
	vv = m.G27
	if gX == vv {
		vw = m.G27
		vx = *(*int32)(unsafe.Add(a, uint32(vw)+44))
		vy = m.T0[vx].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		fI = vy
		goto cp
	}
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[185])))
	vB = m.Env.PyObject_Format(m, s, vA)
	a = m.M
	fI = vB
	goto cp
ex:
	nN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nN {
		bC = fK
		goto o
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nO
	if nO != 0 {
		bC = fK
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	bC = fK
	goto o
ew:
	nS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nS {
		goto cq
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nT
	if nT != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cq:
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vI = m.G10
	if gZ != vI {
		goto e5
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nU {
		av = l
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = nU + 1
	av = l
cr:
	g0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	vU = m.G10
	if g0 != vU {
		goto e6
	}
	nV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nV {
		aO = p
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = nV + 1
	aO = p
cs:
	g1 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = v6
	v7 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v7
	v8 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = av
	nW = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	v9 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	wa = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	nY = 25
	nZ = 31
	n0 = 2
	n1 = 7
	b9 = Fn6526(m, b+144, 5, v9+wa+6, nX<<(uint(nY)%32)>>(uint(nZ)%32)+int32(uint32(nX)>>(uint(n0)%32))&n1|(nW<<(uint(nY)%32)>>(uint(nZ)%32)+int32(uint32(nW)>>(uint(n0)%32))&n1))
	a = m.M
	if b9 != 0 {
		goto e7
	}
	g2 = 0
	cP = av
	cQ = 155
	cR = c
	cS = h
	cT = i
	cU = e
	cV = n
	cW = g2
	cX = t
	cY = s
	cZ = p
	c0 = g2
	c1 = g2
	c2 = x
	c3 = k
	c4 = r
	c5 = l
	c6 = o
	c7 = aN
	c8 = aO
	goto u
e5:
	vJ = m.G26
	if gZ != vJ {
		goto e8
	}
	vK = m.G26
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+44))
	vM = m.T0[vL].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	fL = vM
ct:
	if fL != 0 {
		av = fL
		goto cr
	}
	fO = 155
	fP = c
	fQ = e
	fR = p
	fS = bA
	fT = aN
	goto w
e8:
	vN = m.G27
	if gZ == vN {
		vO = m.G27
		vP = *(*int32)(unsafe.Add(a, uint32(vO)+44))
		vQ = m.T0[vP].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		fL = vQ
		goto ct
	}
	vR = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[185])))
	vT = m.Env.PyObject_Format(m, l, vS)
	a = m.M
	fL = vT
	goto ct
e6:
	vV = m.G26
	if g0 != vV {
		goto e9
	}
	vW = m.G26
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+44))
	vY = m.T0[vX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	fM = vY
cu:
	if fM != 0 {
		aO = fM
		goto cs
	}
	oZ = av
	o0 = 155
	o1 = t
	o2 = s
	o3 = p
	o4 = 0
	o5 = r
	o6 = aN
	goto a1
e9:
	vZ = m.G27
	if g0 == vZ {
		v0 = m.G27
		v1 = *(*int32)(unsafe.Add(a, uint32(v0)+44))
		v2 = m.T0[v1].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		fM = v2
		goto cu
	}
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[185])))
	v5 = m.Env.PyObject_Format(m, p, v4)
	a = m.M
	fM = v5
	goto cu
e7:
	n2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < n2 {
		goto cv
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = n3
	if n3 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cv:
	n4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < n4 {
		goto cw
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = n5
	if n5 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cw:
	D = m.Env.PyNumber_InPlaceAdd(m, aN, b9)
	a = m.M
	if D == 0 {
		oS = b9
		oT = aN
		oU = 155
		oV = c
		oW = 0
		goto a4
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < n6 {
		goto cx
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = n7
	if n7 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cx:
	n8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < n8 {
		goto cy
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = n9
	if n9 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cy:
	g3 = 0
	bD = Fn6557(m, c, t, 1)
	a = m.M
	if bD == 0 {
		a1 = D
		a2 = 157
		a3 = c
		a4 = p
		a5 = g3
		goto c
	}
	oa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oa {
		goto cz
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ob
	if ob != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cz:
	wb = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[208])))
	wc = m.G5
	if g4 == wc {
		goto fa
	}
	oc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	wd = *(*int32)(unsafe.Add(a, uint32(oc)+84))
	we = m.G10
	if oc == we {
		goto cA
	}
	if wd&268435456 == 0 {
		goto cA
	}
fa:
	wf = m.Env.PyNumber_Remainder(m, g4, l)
	a = m.M
	bE = wf
fb:
	od = 158
	if bE != 0 {
		goto fc
	}
	fO = od
	fP = bD
	fQ = e
	fR = p
	fS = g3
	fT = D
	goto w
cA:
	wg = m.Env.PyUnicode_Format(m, g4, l)
	a = m.M
	bE = wg
	goto fb
fc:
	L = m.Env.PyNumber_InPlaceAdd(m, bD, bE)
	a = m.M
	if L != 0 {
		goto eu
	}
	oe = od
	of = bD
	og = p
	oh = g3
	oi = D
	oj = bE
	goto b7
ev:
	if op != 1 {
		goto fd
	}
	wh = m.Env.PySet_Add(m, h, l)
	a = m.M
	if wh == -1 {
		a1 = D
		a2 = 161
		a3 = L
		a4 = p
		a5 = g5
		goto c
	}
fd:
	eM = 0
	wi = m.Env.PyDict_SetItem(m, i, l, r)
	a = m.M
	if !(eM <= wi) {
		a1 = D
		a2 = 163
		a3 = L
		a4 = p
		a5 = eM
		goto c
	}
	wj = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[200])))
	wk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	or = *(*int32)(unsafe.Add(a, uint32(wk)+72))
	if or == 0 {
		goto fe
	}
	wl = m.T0[or].(func(*base.Module, int32, int32) int32)(m, r, oq)
	a = m.M
	z = wl
ff:
	if z != 0 {
		goto fg
	}
	a1 = D
	a2 = 164
	a3 = L
	a4 = p
	a5 = eM
	goto c
fe:
	wm = m.Env.PyObject_GetAttr(m, r, oq)
	a = m.M
	z = wm
	goto ff
fg:
	wn = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[201])))
	wo = m.G5
	if eN != wo {
		goto fh
	}
	wp = m.G5
	if z != wp {
		goto C
	}
	V = 1
d:
	oA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oA {
		goto cB
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = oB
	if oB != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cB:
	wL = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[200])))
	wM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(wM)+72))
	if oD == 0 {
		goto fi
	}
	wN = m.T0[oD].(func(*base.Module, int32, int32) int32)(m, r, oC)
	a = m.M
	N = wN
fj:
	if N != 0 {
		goto fk
	}
	a1 = D
	a2 = 165
	a3 = L
	a4 = p
	a5 = eM
	goto c
cC:
	goto dg
cD:
	if g8 != 0 {
		V = g8
		goto d
	}
	wz = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[202])))
	wA = m.G5
	if eO != wA {
		goto fl
	}
	wB = m.G5
	if z != wB {
		goto D
	}
	V = 1
	goto d
fm:
	wy = m.Env.PyUnicode_Equal(m, z, eN)
	a = m.M
	g8 = base.B2i32(wy != 0)
	goto cD
C:
	os = 164
	aP = m.Env.PyObject_RichCompare(m, z, eN, int32(2))
	a = m.M
	if aP == 0 {
		hc = z
		hd = os
		goto ag
	}
	wt = m.G11
	if aP == wt {
		goto cE
	}
	wu = m.G12
	if aP == wu {
		goto cE
	}
	wv = m.G5
	if aP != wv {
		goto fn
	}
cE:
	ww = m.G11
	g7 = base.B2i32(aP == ww)
fo:
	ot = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ot {
		goto cF
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ou
	if ou != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cF:
	ov = 0
	if ov <= g7 {
		g8 = g7
		goto cD
	}
	oQ = os
	oR = ov
	goto cC
fh:
	g6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	wq = m.G27
	if g6 == wq {
		goto C
	}
	wr = m.G26
	if g6 != wr {
		goto fp
	}
	if z != eN {
		goto C
	}
	V = 1
	goto d
fp:
	ws = m.G10
	if g6 != ws {
		goto C
	}
	if z != eN {
		goto fm
	}
	V = 1
	goto d
fn:
	wx = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	g7 = wx
	goto fo
fq:
	wK = m.Env.PyUnicode_Equal(m, z, eO)
	a = m.M
	V = base.B2i32(wK != 0)
	goto d
D:
	ow = 164
	aQ = m.Env.PyObject_RichCompare(m, z, eO, int32(2))
	a = m.M
	if aQ == 0 {
		hc = z
		hd = ow
		goto ag
	}
	wF = m.G11
	if aQ == wF {
		goto cG
	}
	wG = m.G12
	if aQ == wG {
		goto cG
	}
	wH = m.G5
	if aQ != wH {
		goto fr
	}
cG:
	wI = m.G11
	ha = base.B2i32(aQ == wI)
fs:
	ox = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ox {
		goto cH
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oy
	if oy != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cH:
	oz = 0
	if ha < oz {
		oQ = ow
		oR = oz
		goto cC
	}
	V = ha
	goto d
fl:
	g9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	wC = m.G27
	if g9 == wC {
		goto D
	}
	wD = m.G26
	if g9 != wD {
		goto ft
	}
	if z != eO {
		goto D
	}
	V = 1
	goto d
ft:
	wE = m.G10
	if g9 != wE {
		goto D
	}
	if z != eO {
		goto fq
	}
	V = 1
	goto d
fr:
	wJ = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	ha = wJ
	goto fs
fi:
	wO = m.Env.PyObject_GetAttr(m, r, oC)
	a = m.M
	N = wO
	goto fj
fk:
	wP = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[202])))
	wQ = m.G5
	if eP != wQ {
		goto fu
	}
	wR = m.G5
	wS = m.G11
	if N != wR {
		goto E
	}
	a0 = wS
F:
	oG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oG {
		goto cI
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = oH
	if oH != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cI:
	oI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oI {
		goto cJ
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = oJ
	if oJ != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cJ:
	oK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oK {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = oK + 1
fv:
	oL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oL
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	fN = m.Env.PyObject_VectorcallMethod(m, w2, b+112, int32(-2147483647), oL)
	a = m.M
	oM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oM {
		goto cK
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = oN
	if oN != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
cK:
	if fN != 0 {
		goto fw
	}
	fO = 167
	fP = L
	fQ = a0
	fR = p
	fS = eM
	fT = D
	goto w
E:
	oF = m.Env.PyObject_RichCompare(m, N, eP, int32(2))
	a = m.M
	if oF != 0 {
		a0 = oF
		goto F
	}
	hc = N
	hd = 165
	goto ag
fu:
	hb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	wT = m.G27
	if hb == wT {
		goto E
	}
	wU = m.G26
	if hb != wU {
		goto fx
	}
	wV = m.G11
	if N == eP {
		a0 = wV
		goto F
	}
	goto E
fx:
	wW = m.G10
	if hb != wW {
		goto E
	}
	wX = m.G11
	if N == eP {
		a0 = wX
		goto F
	}
	wY = m.G12
	wZ = m.G11
	w0 = m.Env.PyUnicode_Equal(m, N, eP)
	a = m.M
	if w0 != 0 {
		goto fy
	}
	oE = wY
fz:
	a0 = oE
	goto F
fy:
	oE = wZ
	goto fz
fw:
	oO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oO {
		d = D
		c = L
		e = a0
		u = n
		j = t
		g = s
		f = p
		q = r
		v = l
		y = o
		fk = V
		k = fN
		aA = fB
		goto aa
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oP
	if oP != 0 {
		d = D
		c = L
		e = a0
		u = n
		j = t
		g = s
		f = p
		q = r
		v = l
		y = o
		fk = V
		k = fN
		aA = fB
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = D
	c = L
	e = a0
	u = n
	j = t
	g = s
	f = p
	q = r
	v = l
	y = o
	fk = V
	k = fN
	aA = fB
	goto aa
de:
	pS = 89434
	goto df
}
