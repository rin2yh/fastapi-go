//go:build !arm64 && !amd64

package p25

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p24"
	"unsafe"
)

func Fn2477(m *base.Module, l0 int32) int32 {
	a := m.M
	var at, nD, b, nE, eL, nF, eM, nG, nH, au, eN, eO, eP, eQ, eR, b0 int32
	var nI, nJ, B, nK, nL, c, eS, nM, cN, nN, a5, eT, eU, nO, nP, nQ int32
	var eV, cO, G, nR, cP, eW, nS, a6, cQ, eX, cR, eY, eZ, e0, e1, a7 int32
	var e2, cS, cT, cU, nT, nU, cV, e3, nV, nW, nX, nY, cW, e4, nZ, n0 int32
	var a8, e5, b1, a9, e6, e7, e8, n1, e9, n2, fa, n3, n4, av, b2, cX int32
	var aw, fb, fc, fd, n5, cY, n6, ba, fe, ff, n7, n8, n9, fg, fh, fi int32
	var fj, ax, cZ, fk, fl, fm, fn, fo, c0, fp, fq, b3, x, fr, fs, oa int32
	var ft, ob, fu, oc, od, U, fv, fw, oe, of, fx, b4, og, fy, fz, oh int32
	var b5, b6, b7, b8, fA, fB, C, bb, b9, fC, Z, aa, oi, oj, fD, ok int32
	var c1, fE, c2, fF, fG, c3, ca, c4, fH, ol, om, on, fI, fJ, fK, fL int32
	var fM, oo, c5, op, bc, fN, fO, oq, or, os, fP, ab, ot, fQ, ou, fR int32
	var ov, ow, ac, fS, fT, fU, ox, oy, c6, bd, fV, fW, c7, fX, fY, ay int32
	var cb, cc, oz, fZ, cd, ce, f0, f1, f2, f3, f4, f5, f6, oA, f7, oB int32
	var f8, oC, oD, f9, ga, gb, gc, gd, oE, ge, oF, oG, gf, gg, gh, be int32
	var bf, bg, gi, gj, gk, gl, aO, t, cf, gm, gn, oH, gp, oI, gq, oJ int32
	var oK, H, gr, oL, oM, oN, oO, gs, gt, gu, gv, gw, gx, oP, gy, oQ int32
	var gz, oR, oS, oT, oU, gA, gB, gC, cg, gD, oV, oW, c8, c9, gE, gF int32
	var gG, aP, gH, gI, gJ, az, bh, bi, gK, gL, gM, gN, gO, ak, al, oX int32
	var gP, oY, gQ, oZ, o0, I, aQ, o1, o2, o3, o4, gR, gS, gT, gU, gV int32
	var o5, gW, o6, gX, o7, o8, aA, da, am, gY, gZ, o9, g0, pa, g1, pb int32
	var pc, J, g2, g3, pd, pe, pf, pg, g4, g5, g6, g7, g8, ph, g9, pi int32
	var ha, pj, pk, y, db, dc, hb, pl, pm, hc, dd, pn, hd, he, po, pp int32
	var pq, pr, ps, pt, pu, pv, hf, hg, pw, E, hh, hi, px, hj, py, hk int32
	var pz, pA, hl, hm, hn, ho, hp, pB, de, pC, bj, hq, hr, pD, pE, pF int32
	var an, df, dg, ch, pG, hs, pH, ht, pI, pJ, V, dh, di, dj, hu, hv int32
	var pK, hw, pL, hx, pM, pN, dk, pO, pP, dl, dm, hy, hz, hA, hB, aR int32
	var hC, hD, bk, pQ, hE, aS, hF, hG, dn, hH, hI, hJ, hK, hL, hM, pR int32
	var hN, pS, hO, pT, pU, pV, pW, hP, hQ, ad, do, dp, hR, dq, dr, ds int32
	var aT, z, pX, hS, pY, pZ, hT, p0, hU, p1, p2, K, p3, hV, ci, p4 int32
	var p5, p6, p7, hW, hX, p8, hY, hZ, h0, p9, h1, qa, h2, qb, qc, L int32
	var qd, qe, qf, qg, qh, h3, h4, qi, h5, h6, h7, qj, dt, h8, qk, ql int32
	var cj, qm, h9, qn, ia, qo, qp, ib, qq, ic, qr, qs, N, qt, id, qu int32
	var qv, qw, qx, ie, ig, qy, ih, ii, ij, qz, qA, ik, qB, il, qC, qD int32
	var aB, qE, ck, qF, cl, ao, im, in, qG, io, qH, ip, qI, qJ, ap, qK int32
	var iq, ir, is, aU, qL, qM, aV, qN, qO, it, qP, iu, iv, iw, ix, qQ int32
	var W, iy, qR, iz, qS, qT, qU, du, iA, dv, iB, dw, iC, iD, dx, qV int32
	var qW, dy, iE, iF, iG, qX, qY, iH, qZ, dz, iI, q0, q1, cm, iJ, iK int32
	var h, q2, iL, q3, iM, q4, q5, O, iN, iO, q6, q7, iP, iQ, iR, dA int32
	var iS, iT, iU, q8, aC, iV, q9, ra, iW, dB, iX, iY, rb, aW, iZ, i0 int32
	var rc, i1, rd, i2, i3, i4, dC, re, rf, dD, i5, i6, rg, u, rh, i7 int32
	var i8, ri, dE, rj, bl, i9, ja, rk, rl, rm, rn, ro, jb, ae, rp, jc int32
	var rq, jd, rr, rs, af, rt, cn, je, jf, jg, ru, rv, dF, dG, jh, ji int32
	var jj, jk, bm, aX, jl, jm, jn, rw, jo, jp, jq, jr, rx, ry, js, rz int32
	var jt, rA, ju, rB, rC, P, rD, jv, rE, jw, rF, dH, jx, rG, jy, rH int32
	var jz, jA, co, dI, jB, aq, dJ, jC, jD, dK, jE, rI, jF, jG, jH, jI int32
	var X, F, rJ, jJ, rK, jK, rL, rM, ag, rN, dL, jL, rO, rP, rQ, rR int32
	var jM, jN, rS, rT, cp, jO, jP, jQ, rU, jR, rV, jS, rW, rX, cq, rY int32
	var jT, rZ, bn, ah, dM, jU, jV, jW, jX, jY, r0, jZ, r1, j0, r2, r3 int32
	var aD, r4, j1, j2, j3, j4, r5, j5, j6, bo, r6, j7, r7, j8, r8, j9 int32
	var ka, r9, dN, sa, bp, kb, kc, sb, sc, sd, se, sf, kd, ai, sg, ke int32
	var sh, kf, si, sj, Y, sk, dO, kg, kh, ki, kj, kk, kl, sl, km, sm int32
	var kn, sn, so, aY, sp, ko, sq, sr, dP, bq, kp, kq, dQ, kr, ks, cr int32
	var aE, cs, ss, kt, v, ct, ku, kv, kw, kx, ky, kz, st, dR, kA, kB int32
	var su, kC, sv, kD, sw, sx, sy, sz, kE, dS, sA, sB, kF, sC, kG, sD int32
	var sE, D, sF, kH, dT, dU, dV, dW, sG, sH, kI, cu, kJ, sI, kK, sJ int32
	var sK, sL, sM, kL, cv, sN, kM, kN, kO, kP, kQ, kR, sO, aF, sP, kS int32
	var dX, sQ, kT, kU, kV, kW, aZ, w, A, kX, sR, kY, sS, kZ, sT, sU int32
	var Q, sV, cw, k0, k1, sW, sX, d, k2, dY, k3, k4, k5, sY, k6, k7 int32
	var sZ, k8, s0, k9, s1, s2, R, s3, la, s4, s5, s6, s7, lb, lc, s8 int32
	var ld, le, lf, s9, lg, ta, lh, tb, tc, S, td, li, te, tf, tg, th int32
	var lj, lk, ti, ll, lm, ln, tj, lo, tk, lp, tl, tm, lq, lr, ls, tn int32
	var to, br, lt, lu, lv, lw, lx, ly, tp, tq, cx, lz, lA, lB, lC, lD int32
	var lE, tr, ts, a0, lF, lG, lH, aG, dZ, d0, lI, lJ, lK, lL, lM, tt int32
	var lN, tu, lO, tv, tw, aH, lP, lQ, lR, lS, lT, cy, tx, ty, ar, tz int32
	var lU, tA, lV, tB, tC, d1, lW, lX, lY, tD, tE, as, tF, tG, d2, d3 int32
	var lZ, l1, l2, l3, l4, bs, d4, l5, bt, l6, l7, l8, l9, d5, tH, tI int32
	var d6, bu, ma, mb, d7, d8, mc, md, cz, bv, cA, tJ, tK, tL, cB, me int32
	var mf, d9, mg, mh, ea, mi, mj, tM, mk, tN, ml, tO, tP, tQ, tR, mm int32
	var mn, tS, mo, mp, tT, mq, cC, tU, tV, cD, tW, tX, mr, ms, a1, a2 int32
	var mt, mu, mv, mw, tY, mx, tZ, my, mz, mA, cE, mB, cF, cG, cH, eb int32
	var ec, ed, ee, ef, mC, eg, mD, mE, mF, mG, mH, mI, cI, aj, t0, t1 int32
	var mJ, t2, mK, t3, t4, t5, t6, mL, t7, t8, t9, mM, ua, ub, uc, ud int32
	var mN, a3, ue, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, mO, mP, mQ, mR, ew, bw, bx, by, bz, bA, mS, ex, ey, ez int32
	var bB, bC, bD, bE, bF, eA, mT, mU, mV, eB, bG, bH, bI, bJ, bK, eC int32
	var mW, mX, mY, a4, cJ, cK, aI, mZ, m0, m1, m2, bL, bM, bN, bO, bP int32
	var bQ, m3, m4, m5, m6, m7, m8, eD, eE, eF, eG, eH, eI, cL, eJ, eK int32
	var aJ, aK, aL, aM, aN, T, e, i, f, j, k, g, l, n, o, p int32
	var q, r, s, cM, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, nj, nk, nl, nm, nn, no, np, nq, nr int32
	var ns, nt, nu, nv, nw, nx, ny, nz, nA int32
	var uf, ug, nB, nC int64
	var uh float64
	at = 0
	nD = m.G0
	b = nD - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	nE = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[0])))
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if eM == at {
		goto b4
	}
	nG = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, l0, eL)
	a = m.M
	au = nG
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	eN = 0
	eO = 1998
	if au == eN {
		goto s
	}
	eP = m.Env.PyObject_Size(m, au)
	a = m.M
	if eP == -1 {
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eQ {
		goto ai
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eR
	if eR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ai:
	b0 = m.Env.PyLong_FromSsize_t(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b0
	if b0 == 0 {
		goto s
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	nJ = m.G36
	if nI == nJ {
		c = b0
		goto b6
	}
	B = 0
	nK = Fn2478(m, b+44)
	a = m.M
	if nK < B {
		e = B
		i = B
		f = B
		j = eO
		k = B
		g = B
		l = B
		n = B
		o = B
		p = B
		q = B
		r = B
		s = B
		goto a
	}
	nL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = nL
b6:
	eS = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[1])))
	cN = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[2])))
	nN = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, nM, cN, nN)
	a = m.M
	if a5 == 0 {
		goto b7
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eT {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eT + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	G = a5
b9:
	nR = m.G5
	if c == nR {
		goto aj
	}
	cP = 0
	if c == G {
		a9 = cP
		goto k
	}
	eW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	nS = m.G36
	if eW != nS {
		goto ca
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if a6 != cQ {
		goto cb
	}
	a7 = int32(uint32(a6) >> 3)
cc:
	if a7 == 0 {
		a9 = cP
		goto k
	}
	if a7 == 1 {
		goto cd
	}
	e2 = a7<<2 + 8
	cS = a7
	cT = c + e2
	cU = G + e2
ce:
	nT = *(*int32)(unsafe.Add(a, uint32(cT)))
	nU = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = nT - nU
	if uint32(cS) < 2 {
		a8 = cV
		goto ak
	}
	e3 = -4
	if cV == 0 {
		cS = cS + -1
		cT = cT + e3
		cU = cU + e3
		goto ce
	}
	a8 = cV
ak:
	if a8 == 0 {
		a9 = cP
		goto k
	}
	if a6&2 != 0 {
		goto cf
	}
	e5 = a8
cg:
	b1 = e5
t:
	a9 = base.B2i32(0 < b1)
k:
	e6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e6 {
		goto al
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e7
	if e7 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e8
	if a9 == e8 {
		goto am
	}
	n1 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[3])))
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(n2)+72))
	if fa == 0 {
		goto ch
	}
	n3 = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, l0, e9)
	a = m.M
	av = n3
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	b2 = 0
	cX = 2000
	if av == b2 {
		bh = b2
		bi = cX
		goto l
	}
	aw = m.Env.PyNumber_TrueDivide(m, av, c)
	a = m.M
	if aw == 0 {
		bh = b2
		bi = cX
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fb {
		goto an
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fc
	if fc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
an:
	fd = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	cY = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[4])))
	n6 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, n5, cY, n6)
	a = m.M
	if ba == 0 {
		goto cj
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fe {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fe + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	fk = ba
cl:
	fl = 0
	fm = Fn2480(m, aw, fk)
	a = m.M
	if fm < fl {
		fr = fl
		fs = cX
		goto ao
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fn {
		goto ap
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fo
	if fo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fp = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fp {
		goto aq
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = fq
	if fq != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aq:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	if fm == b3 {
		goto am
	}
	x = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	if x != 0 {
		goto cm
	}
	bh = b3
	bi = 2004
l:
	gK = 0
	gL = gK
	gM = bh
	gN = bi
	gO = gK
cn:
	ak = 0
	e = gL
	i = ak
	f = gM
	j = gN
	k = c
	g = gO
	l = ak
	n = ak
	o = ak
	p = ak
	q = ak
	r = ak
	s = ak
a:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cM == 0 {
		goto u
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < m9 {
		goto u
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = na
	if na != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	nb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nb {
		goto v
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nc
	if nc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	nd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nd {
		goto w
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ne
	if ne != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	nf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < nf {
		goto x
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ng
	if ng != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	nh = m.G1
	Fn1958(m, nh+69340, j, nh+1003)
	a = m.M
	ni = 0
	bR = i
	bS = k
	bT = l
	bU = n
	bV = o
	bW = p
	bX = q
	bY = r
	bZ = s
co:
	if bS == 0 {
		goto y
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nj {
		goto y
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nk
	if nk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
y:
	if bZ == 0 {
		goto z
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < nl {
		goto z
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nm
	if nm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
z:
	if bR == 0 {
		goto A
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nn {
		goto A
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = no
	if no != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
A:
	if bY == 0 {
		goto B
	}
	np = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < np {
		goto B
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = nq
	if nq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
B:
	if bX == 0 {
		goto C
	}
	nr = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < nr {
		goto C
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ns
	if ns != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
C:
	if bW == 0 {
		goto D
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < nt {
		goto D
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = nu
	if nu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	if bV == 0 {
		goto E
	}
	nv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < nv {
		goto E
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = nw
	if nw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
E:
	if bU == 0 {
		goto F
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nx {
		goto F
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ny
	if ny != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
F:
	if bT == 0 {
		goto G
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nz {
		goto G
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = nA
	if nA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
G:
	m.G0 = b + 48
	return ni
b4:
	nH = m.Env.PyObject_GetAttr(m, l0, eL)
	a = m.M
	au = nH
	goto b5
s:
	T = 0
	e = T
	i = T
	f = eN
	j = eO
	k = T
	g = T
	l = T
	n = T
	o = T
	p = T
	q = T
	r = T
	s = T
	goto a
c:
	aN = 0
	e = aJ
	i = al
	f = aK
	j = aL
	k = c
	g = aM
	l = aN
	n = aN
	o = aN
	p = aN
	q = aN
	r = aN
	s = aN
	goto a
H:
	eK = 0
	aJ = eK
	aK = eK
	aL = eJ
	aM = eK
	goto c
I:
	cL = 0
	e = eD
	i = aT
	f = eE
	j = eF
	k = c
	g = eG
	l = eH
	n = cL
	o = cL
	p = cL
	q = cL
	r = eI
	s = z
	goto a
ar:
	eD = m4
	eE = m5
	eF = m6
	eG = m7
	eH = 0
	eI = m8
	goto I
d:
	m3 = 0
	m4 = hV
	m5 = m3
	m6 = bP
	m7 = m3
	m8 = bQ
	goto ar
e:
	m4 = 0
	m5 = bL
	m6 = bM
	m7 = bN
	m8 = bO
	goto ar
as:
	m2 = 0
	eD = m2
	eE = mZ
	eF = ck
	eG = m2
	eH = m0
	eI = m1
	goto I
m:
	aI = 0
	e = aI
	i = aT
	f = cJ
	j = cK
	k = c
	g = aI
	l = aI
	n = aI
	o = aI
	p = aI
	q = aI
	r = W
	s = z
	goto a
at:
	a4 = 0
	e = a4
	i = aT
	f = mW
	j = mX
	k = c
	g = a4
	l = a4
	n = a4
	o = a4
	p = a4
	q = mY
	r = h
	s = z
	goto a
f:
	eC = 0
	e = bG
	i = aT
	f = bH
	j = bI
	k = c
	g = bJ
	l = eC
	n = eC
	o = eC
	p = u
	q = bK
	r = h
	s = z
	goto a
au:
	eB = 0
	bG = eB
	bH = eB
	bI = 2041
	bJ = eB
	bK = mV
	goto f
av:
	mU = 0
	bG = mU
	bH = js
	bI = cn
	bJ = mU
	bK = mT
	goto f
g:
	eA = 0
	e = eA
	i = bB
	f = bC
	j = bD
	k = c
	g = bE
	l = eA
	n = eA
	o = X
	p = u
	q = bF
	r = h
	s = z
	goto a
J:
	bB = ex
	bC = 0
	bD = ey
	bE = dL
	bF = ez
	goto g
h:
	mS = 0
	e = bw
	i = ah
	f = bx
	j = by
	k = c
	g = bz
	l = mS
	n = mS
	o = X
	p = u
	q = bA
	r = h
	s = z
	goto a
aw:
	ew = 0
	bw = ew
	bx = ew
	by = 2046
	bz = ew
	bA = mR
	goto h
ax:
	mQ = 0
	e = mQ
	i = aZ
	f = cw
	j = 2058
	k = c
	g = mQ
	l = w
	n = A
	o = X
	p = u
	q = mP
	r = h
	s = z
	goto a
K:
	mO = 0
	e = mO
	i = d
	f = et
	j = eu
	k = c
	g = mO
	l = w
	n = A
	o = X
	p = u
	q = ev
	r = h
	s = z
	goto a
L:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(ek))) = es
	e = eh
	i = ei
	f = es
	j = ej
	k = c
	g = es
	l = el
	n = em
	o = en
	p = eo
	q = ep
	r = eq
	s = er
	goto a
ay:
	pX = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < hS {
		goto cp
	}
	pY = m.G5
	*(*int32)(unsafe.Add(a, uint32(pY))) = hS + 1
cp:
	pZ = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[5])))
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(p0)+72))
	if hU == 0 {
		goto cq
	}
	p1 = m.T0[hU].(func(*base.Module, int32, int32) int32)(m, l0, hT)
	a = m.M
	K = p1
cr:
	p3 = m.G5
	hV = 0
	ci = 2022
	if K == hV {
		bP = ci
		bQ = p3
		goto d
	}
	p4 = m.G31
	if K == p4 {
		goto az
	}
	p5 = m.G30
	if K == p5 {
		goto az
	}
	p6 = m.G5
	if K != p6 {
		goto cs
	}
az:
	p7 = m.G31
	hY = base.B2i32(K == p7)
ct:
	hZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hZ {
		goto aA
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = h0
	if h0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aA:
	if hY != 0 {
		goto cu
	}
	p9 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[6])))
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(qa)+72))
	if h2 == 0 {
		goto cv
	}
	qb = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, l0, h1)
	a = m.M
	L = qb
cw:
	qd = m.G5
	if L == 0 {
		bP = ci
		bQ = qd
		goto d
	}
	qe = m.G31
	if L == qe {
		goto aB
	}
	qf = m.G30
	if L == qf {
		goto aB
	}
	qg = m.G5
	if L != qg {
		goto cx
	}
aB:
	qh = m.G31
	h5 = base.B2i32(L == qh)
cy:
	h6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h6 {
		goto aC
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h7
	if h7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aC:
	if h5 == 0 {
		goto cz
	}
cu:
	qj = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[7])))
	h8 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < h8 {
		cj = dt
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = h8 + 1
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[7])))
	cj = ql
cA:
	qm = m.G5
	h9 = *(*int32)(unsafe.Add(a, uint32(qm)))
	if 1073741823 < h9 {
		h = cj
		goto b
	}
	qn = m.G5
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(qn))) = ia
	if ia != 0 {
		h = cj
		goto b
	}
	qo = m.G5
	m.Env.X_Py_Dealloc(m, qo)
	a = m.M
	h = cj
b:
	q2 = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[8])))
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if iM == 0 {
		goto cB
	}
	q4 = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, l0, iL)
	a = m.M
	O = q4
cC:
	iN = 2032
	if O == 0 {
		bP = iN
		bQ = h
		goto d
	}
	iO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iO {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = iO + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	iP = 0
	iQ = m.Env.PyObject_VectorcallMethod(m, q7, b, int32(-2147483646), iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iR {
		aC = iQ
		goto cE
	}
	dA = iR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dA
	if dA != 0 {
		iT = dA
		goto cF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iS {
		goto aD
	}
	iT = iS
cF:
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iU
	if iU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aD:
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aC = q8
cE:
	if aC != 0 {
		goto cG
	}
	bL = iP
	bM = iN
	bN = 0
	bO = h
	goto e
am:
	al = 0
cH:
	oX = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[0])))
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(oY)+72))
	if gQ == 0 {
		goto cI
	}
	oZ = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, l0, gP)
	a = m.M
	I = oZ
cJ:
	aQ = 2016
	if I == 0 {
		eJ = aQ
		goto H
	}
	o1 = m.G31
	if I == o1 {
		goto aE
	}
	o2 = m.G30
	if I == o2 {
		goto aE
	}
	o3 = m.G5
	if I != o3 {
		goto cK
	}
aE:
	o4 = m.G31
	gT = base.B2i32(I == o4)
cL:
	gU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gU {
		goto aF
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gV
	if gV != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	if gT == 0 {
		goto aG
	}
	o5 = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[0])))
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if gX == 0 {
		goto cM
	}
	o7 = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, l0, gW)
	a = m.M
	aA = o7
cN:
	if aA == 0 {
		eJ = aQ
		goto H
	}
	da = 0
	am = Fn2283(m, aA, da, da)
	a = m.M
	if am != 0 {
		goto cO
	}
	aJ = aA
	aK = 0
	aL = aQ
	aM = da
	goto c
cm:
	oa = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[0])))
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if fu == 0 {
		goto cP
	}
	oc = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, l0, ft)
	a = m.M
	U = oc
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	fv = 2005
	if U == 0 {
		goto aH
	}
	fw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	oe = m.G20
	if fw == oe {
		goto cR
	}
	of = m.G21
	if fw != of {
		goto cS
	}
cR:
	fx = *(*int32)(unsafe.Add(a, uint32(U)))
	if fx <= 1073741823 {
		goto cT
	}
	C = U
	bb = 0
	b9 = 0
M:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fC
	Z = fC
	aa = b9
N:
	if bb != 0 {
		goto cU
	}
	oi = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oj = m.G20
	fD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if oi != oj {
		goto cV
	}
	if fD <= aa {
		goto n
	}
	ok = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(ok+aa<<2)))
	fE = *(*int32)(unsafe.Add(a, uint32(c1)))
	if fE < 1073741824 {
		fG = fE
		c3 = c1
		goto aI
	}
	ca = c1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ca
	t = ca
	cf = aa + 1
cW:
	if Z == 0 {
		goto O
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gm {
		goto O
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gn
	if gn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	oH = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[10])))
	oI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(oI)+72))
	if gq == 0 {
		goto cX
	}
	oJ = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, t, gp)
	a = m.M
	H = oJ
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	gr = 0
	if H != 0 {
		goto cZ
	}
	c8 = gr
	c9 = 2006
aK:
	gE = c8
	gF = c9
	gG = 0
c0:
	aP = 0
	e = C
	i = t
	f = gE
	j = gF
	k = c
	g = gG
	l = aP
	n = aP
	o = aP
	p = aP
	q = aP
	r = aP
	s = x
	goto a
ao:
	gL = aw
	gM = fr
	gN = fs
	gO = 0
	goto cn
aL:
	cZ = Fn1978(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cZ
	if cZ != 0 {
		fk = cZ
		goto cl
	}
	fr = b2
	fs = 2001
	goto ao
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
aM:
	ax = 0
	eh = fg
	ei = ax
	ej = fh
	ek = fi
	el = fj
	em = ax
	en = ax
	eo = ax
	ep = ax
	eq = ax
	er = ax
	goto L
b7:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto aN
	}
	nO = m.G11
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = m.Env.PyErr_GivenExceptionMatches(m, eU, nP)
	a = m.M
	if nQ != 0 {
		goto c2
	}
	eV = 0
	fg = eV
	fh = 1999
	fi = b + 44
	fj = eV
	goto aM
aN:
	cO = Fn1978(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cO
	if cO != 0 {
		G = cO
		goto b9
	}
	bh = 0
	bi = 1999
	goto l
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cd:
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	a8 = nZ - n0
	goto ak
aO:
	e4 = 0
	if e4 <= cW {
		a9 = cW
		goto k
	}
	bh = e4
	bi = 1999
	goto l
aj:
	nX = m.Env.PyObject_RichCompare(m, c, G, int32(4))
	a = m.M
	nY = Fn2269(m, nX)
	a = m.M
	cW = nY
	goto aO
ca:
	nV = m.G35
	if eW != nV {
		goto aj
	}
	nW = Fn2479(m, c, G)
	a = m.M
	cW = nW
	goto aO
cb:
	eX = 3
	cR = a6 & eX
	eY = cQ & eX
	if !(uint32(cR) <= uint32(eY)) {
		b1 = -1
		goto t
	}
	if !(uint32(eY) <= uint32(cR)) {
		b1 = 1
		goto t
	}
	eZ = 3
	e0 = int32(uint32(a6) >> (uint(eZ) % 32))
	e1 = (e0 - int32(uint32(cQ)>>(uint(eZ)%32))) * (1 - cR)
	if e1 != 0 {
		b1 = e1
		goto t
	}
	a7 = e0
	goto cc
cf:
	e5 = 0 - a8
	goto cg
ch:
	n4 = m.Env.PyObject_GetAttr(m, l0, e9)
	a = m.M
	av = n4
	goto ci
cj:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto aL
	}
	n7 = m.G11
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_GivenExceptionMatches(m, ff, n8)
	a = m.M
	if n9 != 0 {
		goto c1
	}
	fg = aw
	fh = 2001
	fi = b + 44
	fj = 0
	goto aM
cP:
	od = m.Env.PyObject_GetAttr(m, l0, ft)
	a = m.M
	U = od
	goto cQ
aP:
	az = 0
	e = gI
	i = az
	f = b3
	j = fv
	k = c
	g = gJ
	l = az
	n = az
	o = az
	p = az
	q = az
	r = az
	s = x
	goto a
aH:
	gH = 0
	gI = gH
	gJ = gH
	goto aP
aQ:
	fA = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fA {
		C = b5
		bb = b7
		b9 = b8
		goto M
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = fB
	if fB != 0 {
		C = b5
		bb = b7
		b9 = b8
		goto M
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	C = b5
	bb = b7
	b9 = b8
	goto M
cT:
	*(*int32)(unsafe.Add(a, uint32(U))) = fx + 1
	fz = 0
	oh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b5 = U
	b6 = oh
	b7 = fz
	b8 = fz
	goto aQ
cS:
	b4 = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if b4 == 0 {
		goto aH
	}
	og = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(og)+112))
	if fy != 0 {
		b5 = b4
		b6 = U
		b7 = fy
		b8 = -1
		goto aQ
	}
	gI = b4
	gJ = 0
	goto aP
c3:
	c8 = gr
	c9 = 2009
	goto aK
aR:
	aO = 0
	e = gi
	i = Z
	f = gj
	j = gk
	k = c
	g = gl
	l = aO
	n = aO
	o = aO
	p = aO
	q = aO
	r = aO
	s = x
	goto a
n:
	fJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fJ {
		goto aS
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fK
	if fK != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aS:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fL
	fM = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[1])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[11])))
	op = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, oo, c5, op)
	a = m.M
	if bc == fL {
		goto c4
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fN {
		ab = bc
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fN + 1
	ab = bc
aT:
	ot = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[12])))
	ou = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if fR == 0 {
		goto c5
	}
	ov = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, ab, fQ)
	a = m.M
	ac = ov
c6:
	fS = 2011
	if ac != 0 {
		goto c7
	}
	be = 0
	bf = fS
	bg = ab
o:
	gi = 0
	gj = be
	gk = bf
	gl = bg
	goto aR
cU:
	c4 = m.T0[bb].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c4
	if c4 != 0 {
		t = c4
		cf = aa
		goto cW
	}
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto n
	}
	ol = m.G22
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = Fn2008(m, fH, om)
	a = m.M
	if on != 0 {
		goto c8
	}
	fI = 0
	gi = C
	gj = fI
	gk = fv
	gl = fI
	goto aR
aI:
	*(*int32)(unsafe.Add(a, uint32(c3))) = fG + 1
	ca = c3
	goto aJ
cV:
	if fD <= aa {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C+16+aa<<2)))
	fF = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fF {
		ca = c2
		goto aJ
	}
	fG = fF
	c3 = c2
	goto aI
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aU:
	gh = 0
	be = gh
	bf = 2011
	bg = gh
	goto o
c4:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto c9
	}
	oq = m.G11
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.Env.PyErr_GivenExceptionMatches(m, fO, or)
	a = m.M
	if os == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	fP = Fn1978(m, c5)
	a = m.M
	if fP == 0 {
		goto aU
	}
	ab = fP
	goto aT
c5:
	ow = m.Env.PyObject_GetAttr(m, ab, fQ)
	a = m.M
	ac = ow
	goto c6
c7:
	fT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fT {
		goto aV
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fU
	if fU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aV:
	ox = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	oy = m.G43
	if ox == oy {
		goto da
	}
	ay = ac
	cb = -2147483647
	cc = b + 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	oz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = oz
	fZ = 0
	cd = Fn1968(m, ay, cc, cb, fZ)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ce == fZ {
		goto Q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < f0 {
		goto Q
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = f1
	if f1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f2 {
		goto aW
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f3
	if f3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aW:
	if cd != 0 {
		goto db
	}
	f4 = 0
	be = f4
	bf = fS
	bg = f4
	goto o
da:
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c6
	bd = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fV {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fV + 1
dc:
	fW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fW {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fW + 1
dd:
	c7 = 2
	fX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fX {
		ay = bd
		cb = c7
		cc = b
		goto P
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fY
	if fY != 0 {
		ay = bd
		cb = c7
		cc = b
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ay = bd
	cb = c7
	cc = b
	goto P
db:
	f5 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < f5 {
		goto aX
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = f6
	if f6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aX:
	oA = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[0])))
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(oB)+76))
	if f8 == 0 {
		goto de
	}
	oC = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, l0, f7, x)
	a = m.M
	f9 = oC
df:
	ga = 0
	if ga <= f9 {
		goto dg
	}
	be = ga
	bf = 2012
	bg = 0
	goto o
de:
	oD = m.Env.PyObject_SetAttr(m, l0, f7, x)
	a = m.M
	f9 = oD
	goto df
dg:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[7])))
	gd = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[3])))
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(oE)+76))
	if ge == 0 {
		goto dh
	}
	oF = m.T0[ge].(func(*base.Module, int32, int32, int32) int32)(m, l0, gd, gc)
	a = m.M
	gf = oF
di:
	gg = 0
	if gg <= gf {
		aT = Z
		z = x
		goto ay
	}
	be = gg
	bf = 2013
	bg = 0
	goto o
dh:
	oG = m.Env.PyObject_SetAttr(m, l0, gd, gc)
	a = m.M
	gf = oG
	goto di
cX:
	oK = m.Env.PyObject_GetAttr(m, t, gp)
	a = m.M
	H = oK
	goto cY
cZ:
	oL = m.G31
	if H == oL {
		goto aY
	}
	oM = m.G30
	if H == oM {
		goto aY
	}
	oN = m.G5
	if H != oN {
		goto dj
	}
aY:
	oO = m.G31
	gu = base.B2i32(H == oO)
dk:
	gv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gv {
		goto aZ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aZ:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gx
	if gu == gx {
		goto dl
	}
	oP = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[0])))
	oQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(oQ)+76))
	if gz == 0 {
		goto dm
	}
	oR = m.G30
	oS = m.T0[gz].(func(*base.Module, int32, int32, int32) int32)(m, t, gy, oR)
	a = m.M
	gA = oS
dn:
	gB = 0
	if gB <= gA {
		Z = t
		aa = cf
		goto N
	}
	c8 = gB
	c9 = 2007
	goto aK
dj:
	gs = 0
	gt = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if gs <= gt {
		gu = gt
		goto dk
	}
	gE = 0
	gF = 2006
	gG = gs
	goto c0
dl:
	gC = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if gC <= cg {
		goto a0
	}
	if cg <= gC>>1 {
		goto a0
	}
	gD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gD {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gD + 1
do:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cg + 1
	oV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(oV+cg<<2))) = t
	Z = t
	aa = cf
	goto N
dm:
	oT = m.G30
	oU = m.Env.PyObject_SetAttr(m, t, gy, oT)
	a = m.M
	gA = oU
	goto dn
a0:
	oW = m.Env.PyList_Append(m, x, t)
	a = m.M
	if oW != -1 {
		Z = t
		aa = cf
		goto N
	}
	goto c3
aG:
	aT = al
	z = 0
	goto ay
R:
	aJ = dq
	aK = dr
	aL = ds
	aM = 0
	goto c
S:
	hR = 0
	aJ = hR
	aK = do
	aL = dp
	aM = hR
	goto c
dp:
	ad = 0
	e = ad
	i = aS
	f = hQ
	j = 2019
	k = c
	g = ad
	l = ad
	n = ad
	o = ad
	p = ad
	q = ad
	r = ad
	s = ad
	goto a
cI:
	o0 = m.Env.PyObject_GetAttr(m, l0, gP)
	a = m.M
	I = o0
	goto cJ
cK:
	gR = 0
	gS = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if gS < gR {
		dq = I
		dr = gR
		ds = aQ
		goto R
	}
	gT = gS
	goto cL
cM:
	o8 = m.Env.PyObject_GetAttr(m, l0, gW)
	a = m.M
	aA = o8
	goto cN
cO:
	gY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gY {
		goto a1
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gZ
	if gZ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a1:
	o9 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[10])))
	pa = *(*int32)(unsafe.Add(a, uint32(am)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(pa)+72))
	if g1 == 0 {
		goto dq
	}
	pb = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, am, g0)
	a = m.M
	J = pb
dr:
	if J == 0 {
		do = am
		dp = aQ
		goto S
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g2 {
		goto a2
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g3
	if g3 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a2:
	pd = m.G31
	if J == pd {
		goto a3
	}
	pe = m.G30
	if J == pe {
		goto a3
	}
	pf = m.G5
	if J != pf {
		goto ds
	}
a3:
	pg = m.G31
	g6 = base.B2i32(J == pg)
dt:
	g7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g7 {
		goto a4
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g8
	if g8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a4:
	if g6 == 0 {
		goto aG
	}
	ph = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[3])))
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if ha == 0 {
		goto du
	}
	pj = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, l0, g9)
	a = m.M
	y = pj
dv:
	db = 0
	dc = 2017
	if y == db {
		do = db
		dp = dc
		goto S
	}
	hb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	pl = m.G36
	pm = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[13])))
	if hb != pl {
		goto dw
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if dd&1 == 0 {
		goto dx
	}
	pn = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	E = pn
i:
	if E == 0 {
		dq = y
		dr = db
		ds = dc
		goto R
	}
	hh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hh {
		goto a5
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hi
	if hi != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a5:
	px = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[3])))
	py = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(py)+76))
	if hk == 0 {
		goto dy
	}
	pz = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, l0, hj, E)
	a = m.M
	hl = pz
dz:
	hm = 0
	if hm <= hl {
		goto dA
	}
	aJ = 0
	aK = E
	aL = dc
	aM = hm
	goto c
dq:
	pc = m.Env.PyObject_GetAttr(m, am, g0)
	a = m.M
	J = pc
	goto dr
ds:
	g4 = 0
	g5 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if g5 < g4 {
		dq = J
		dr = g4
		ds = aQ
		goto R
	}
	g6 = g5
	goto dt
du:
	pk = m.Env.PyObject_GetAttr(m, l0, g9)
	a = m.M
	y = pk
	goto dv
dB:
	hf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if hd != 0 {
		goto dC
	}
	hg = hf
dD:
	pw = m.Env.PyLong_FromLong(m, hg+-1)
	a = m.M
	E = pw
	goto i
dw:
	pt = m.G35
	if hb != pt {
		goto dE
	}
	uh = *(*float64)(unsafe.Add(a, uint32(y)+8))
	pu = m.Env.PyFloat_FromDouble(m, base.F64_add(uh, float64(-1)))
	a = m.M
	E = pu
	goto i
dx:
	hd = dd & 2
	he = int32(uint32(dd) >> 3)
	if he == 1 {
		goto dB
	}
	if he != 2 {
		goto dF
	}
	uf = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	ug = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	nB = uf<<30 | ug
	if hd != 0 {
		goto dG
	}
	nC = nB
dH:
	po = m.Env.PyLong_FromLongLong(m, nC+-1)
	a = m.M
	E = po
	goto i
dF:
	pp = m.G36
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+48))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+4))
	ps = m.T0[pr].(func(*base.Module, int32, int32) int32)(m, y, hc)
	a = m.M
	E = ps
	goto i
dG:
	nC = 0 - nB
	goto dH
dE:
	pv = m.Env.PyNumber_InPlaceSubtract(m, y, hc)
	a = m.M
	E = pv
	goto i
dC:
	hg = 0 - hf
	goto dD
dy:
	pA = m.Env.PyObject_SetAttr(m, l0, hj, E)
	a = m.M
	hl = pA
	goto dz
dA:
	hn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hn {
		goto a6
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ho
	if ho != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a6:
	hp = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[1])))
	de = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[11])))
	pC = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, pB, de, pC)
	a = m.M
	if bj == 0 {
		goto dI
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hq {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hq + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	ch = bj
dK:
	pG = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[14])))
	pH = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(pH)+72))
	if ht == 0 {
		goto dL
	}
	pI = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, ch, hs)
	a = m.M
	V = pI
dM:
	dh = 0
	di = 2018
	if V == dh {
		do = dh
		dp = di
		goto S
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hu = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < hu {
		goto a7
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = hv
	if hv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
a7:
	pK = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[0])))
	pL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(pL)+72))
	if hx == 0 {
		goto dN
	}
	pM = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, l0, hw)
	a = m.M
	dk = pM
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dk
	if dk != 0 {
		goto dP
	}
	aJ = 0
	aK = dh
	aL = di
	aM = V
	goto c
dI:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr == 0 {
		goto a8
	}
	pD = m.G11
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_GivenExceptionMatches(m, hr, pE)
	a = m.M
	if pF != 0 {
		goto dQ
	}
	an = 0
	eh = an
	ei = al
	ej = 2018
	ek = b + 44
	el = an
	em = an
	en = an
	eo = an
	ep = an
	eq = an
	er = an
	goto L
a8:
	df = Fn1978(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = df
	if df != 0 {
		ch = df
		goto dK
	}
	dg = 0
	aJ = dg
	aK = dg
	aL = 2018
	aM = dg
	goto c
dQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
dL:
	pJ = m.Env.PyObject_GetAttr(m, ch, hs)
	a = m.M
	V = pJ
	goto dM
dN:
	pN = m.Env.PyObject_GetAttr(m, l0, hw)
	a = m.M
	dk = pN
	goto dO
dP:
	pO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pP = m.G43
	if pO == pP {
		goto dR
	}
	aR = 0
	hC = -2147483647
	hD = b + 4
	bk = V
dS:
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pQ
	hE = 0
	aS = Fn1968(m, bk, hD, hC, hE)
	a = m.M
	if aR == hE {
		goto T
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hF {
		goto T
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hG
	if hG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
T:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hH = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < hH {
		goto a9
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = hI
	if hI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hJ {
		goto ba
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hK
	if hK != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ba:
	if aS == 0 {
		eJ = di
		goto H
	}
	if al == 0 {
		goto U
	}
	hL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hL {
		goto U
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hM
	if hM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
U:
	pR = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[0])))
	pS = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(pS)+76))
	if hO == 0 {
		goto dT
	}
	pT = m.G30
	pU = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, aS, hN, pT)
	a = m.M
	hP = pU
dU:
	hQ = 0
	if hQ <= hP {
		al = aS
		goto cH
	}
	goto dp
dR:
	dl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hy {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hy + 1
dV:
	hz = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hz {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hz + 1
dW:
	hA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hA {
		goto bb
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hB
	if hB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bb:
	aR = dm
	hC = 2
	hD = b
	bk = dl
	goto dS
dT:
	pV = m.G30
	pW = m.Env.PyObject_SetAttr(m, aS, hN, pV)
	a = m.M
	hP = pW
	goto dU
cq:
	p2 = m.Env.PyObject_GetAttr(m, l0, hT)
	a = m.M
	K = p2
	goto cr
cs:
	hW = 0
	hX = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	p8 = m.G5
	if hX < hW {
		bL = K
		bM = ci
		bN = hW
		bO = p8
		goto e
	}
	hY = hX
	goto ct
cz:
	qp = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[0])))
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(qq)+72))
	if ic == 0 {
		goto dX
	}
	qr = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, l0, ib)
	a = m.M
	N = qr
dY:
	qt = m.G5
	id = 2024
	if N == 0 {
		bP = id
		bQ = qt
		goto d
	}
	qu = m.G31
	if N == qu {
		goto bc
	}
	qv = m.G30
	if N == qv {
		goto bc
	}
	qw = m.G5
	if N != qw {
		goto dZ
	}
bc:
	qx = m.G31
	ih = base.B2i32(N == qx)
d0:
	ii = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ii {
		goto bd
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ij
	if ij != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bd:
	qz = m.G5
	if ih == 0 {
		h = qz
		goto b
	}
	qA = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[0])))
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	il = *(*int32)(unsafe.Add(a, uint32(qB)+72))
	if il == 0 {
		goto d1
	}
	qC = m.T0[il].(func(*base.Module, int32, int32) int32)(m, l0, ik)
	a = m.M
	aB = qC
d2:
	qE = m.G5
	ck = 2026
	if aB == 0 {
		bP = ck
		bQ = qE
		goto d
	}
	qF = m.G5
	cl = 0
	ao = Fn2283(m, aB, cl, cl)
	a = m.M
	if ao == cl {
		mZ = aB
		m0 = cl
		m1 = qF
		goto as
	}
	im = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < im {
		goto be
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = in
	if in != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
be:
	qG = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[15])))
	qH = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(qH)+72))
	if ip == 0 {
		goto d3
	}
	qI = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, ao, io)
	a = m.M
	ap = qI
d4:
	qK = m.G5
	if ap != 0 {
		goto d5
	}
	bL = 0
	bM = ck
	bN = ao
	bO = qK
	goto e
cv:
	qc = m.Env.PyObject_GetAttr(m, l0, h1)
	a = m.M
	L = qc
	goto cw
cx:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	qi = m.G5
	if h4 < h3 {
		bL = L
		bM = ci
		bN = h3
		bO = qi
		goto e
	}
	h5 = h4
	goto cy
dX:
	qs = m.Env.PyObject_GetAttr(m, l0, ib)
	a = m.M
	N = qs
	goto dY
dZ:
	ie = 0
	ig = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	qy = m.G5
	if ig < ie {
		bL = N
		bM = id
		bN = ie
		bO = qy
		goto e
	}
	ih = ig
	goto d0
d1:
	qD = m.Env.PyObject_GetAttr(m, l0, ik)
	a = m.M
	aB = qD
	goto d2
d3:
	qJ = m.Env.PyObject_GetAttr(m, ao, io)
	a = m.M
	ap = qJ
	goto d4
d5:
	iq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iq {
		goto bf
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ir
	if ir != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	is = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < is {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = is + 1
d6:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[16])))
	aV = m.Env.PyObject_VectorcallMethod(m, qM, b, int32(-2147483647), aU)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1910(m, qN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	qO = m.G5
	if aV == aU {
		mZ = ap
		m0 = aU
		m1 = qO
		goto as
	}
	it = Fn2389(m, ap, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = it
	qP = m.G5
	if it == 0 {
		eD = 0
		eE = ap
		eF = ck
		eG = aV
		eH = aU
		eI = qP
		goto I
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iu {
		goto bg
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iv
	if iv != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bg:
	iw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iw {
		goto bh
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ix
	if ix != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bh:
	qQ = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	iy = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < iy {
		goto bi
	}
	qR = m.G5
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(qR))) = iz
	if iz != 0 {
		goto bi
	}
	qS = m.G5
	m.Env.X_Py_Dealloc(m, qS)
	a = m.M
bi:
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[17])))
	du = Fn1962(m, qU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = du
	iA = 2027
	dv = 0
	if du == dv {
		cJ = dv
		cK = iA
		goto m
	}
	iB = Fn2480(m, W, du)
	a = m.M
	if iB < 0 {
		cJ = dv
		cK = iA
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	iC = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iC {
		goto bj
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = iD
	if iD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bj:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dx
	if iB == dx {
		goto d7
	}
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[17])))
	dy = Fn1962(m, qW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dy
	if dy != 0 {
		goto d8
	}
	cJ = dx
	cK = 2028
	goto m
d7:
	iG = 0
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[7])))
	iH = Fn2416(m, W, qY)
	a = m.M
	if iG <= iH {
		goto d9
	}
	cJ = iG
	cK = 2029
	goto m
d8:
	iE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iE {
		goto bk
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iF
	if iF != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	h = dy
	goto b
d9:
	if iH == 0 {
		h = W
		goto b
	}
	qZ = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[7])))
	iI = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < iI {
		cm = dz
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = iI + 1
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[7])))
	cm = q1
ea:
	iJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iJ {
		h = cm
		goto b
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iK
	if iK != 0 {
		h = cm
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	h = cm
	goto b
cB:
	q5 = m.Env.PyObject_GetAttr(m, l0, iL)
	a = m.M
	O = q5
	goto cC
cG:
	iV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iV {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iV + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	iW = 0
	dB = m.Env.PyObject_VectorcallMethod(m, ra, b, int32(-2147483646), iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dB
	iX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iX {
		aW = dB
		goto bl
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iY
	if iY != 0 {
		aW = dB
		goto bl
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aW = rb
bl:
	if aW == 0 {
		mW = iW
		mX = 2033
		mY = aC
		goto at
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iZ {
		goto bm
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i0
	if i0 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bm:
	rc = m.G5
	i1 = *(*int32)(unsafe.Add(a, uint32(rc)))
	if 1073741823 < i1 {
		goto ec
	}
	rd = m.G5
	*(*int32)(unsafe.Add(a, uint32(rd))) = i1 + 1
ec:
	i2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < i2 {
		goto bn
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = i3
	if i3 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bn:
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i4 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i4 + 1
ed:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dC
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	dD = m.Env.PyObject_VectorcallMethod(m, rf, b, int32(-2147483647), dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dD
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i5 {
		u = dD
		goto bo
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i6
	if i6 != 0 {
		u = dD
		goto bo
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	rg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = rg
bo:
	rh = m.G5
	if u == 0 {
		mW = dC
		mX = 2038
		mY = rh
		goto at
	}
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i7
	i8 = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[1])))
	dE = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[19])))
	rj = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, ri, dE, rj)
	a = m.M
	if bl == i7 {
		goto ee
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < i9 {
		ae = bl
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = i9 + 1
	ae = bl
bp:
	rp = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[20])))
	rq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(rq)+72))
	if jd == 0 {
		goto ef
	}
	rr = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, ae, jc)
	a = m.M
	af = rr
eg:
	rt = m.G5
	cn = 2041
	if af != 0 {
		goto eh
	}
	je = 0
	bG = je
	bH = je
	bI = cn
	bJ = ae
	bK = rt
	goto f
ee:
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja == 0 {
		goto ei
	}
	rk = m.G11
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	rm = m.G5
	rn = m.Env.PyErr_GivenExceptionMatches(m, ja, rl)
	a = m.M
	if rn == 0 {
		mV = rm
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	ro = m.G5
	jb = Fn1978(m, dE)
	a = m.M
	if jb == 0 {
		mV = ro
		goto au
	}
	ae = jb
	goto bp
ef:
	rs = m.Env.PyObject_GetAttr(m, ae, jc)
	a = m.M
	af = rs
	goto eg
eh:
	jf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jf {
		goto bq
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jg
	if jg != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bq:
	ru = *(*int32)(unsafe.Add(a, uint32(af)+4))
	rv = m.G43
	if ru == rv {
		goto ej
	}
	bm = af
	aX = 0
	jl = b + 4
	jm = -2147483647
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	jn = 0
	rw = Fn1968(m, bm, jl, jm, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rw
	if aX == jn {
		goto V
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jo {
		goto V
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jp
	if jp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
V:
	jq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jq {
		goto br
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jr
	if jr != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
br:
	rx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ry = m.G5
	js = 0
	if rx == js {
		mT = ry
		goto av
	}
	rz = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[21])))
	rA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if ju == 0 {
		goto el
	}
	rB = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, l0, jt)
	a = m.M
	P = rB
em:
	rD = m.G5
	if P == 0 {
		mT = rD
		goto av
	}
	jv = 0
	rE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jw = Fn2480(m, rE, P)
	a = m.M
	rF = m.G5
	if jv <= jw {
		goto en
	}
	bG = P
	bH = jv
	bI = cn
	bJ = 0
	bK = rF
	goto f
ej:
	dF = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < jh {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = jh + 1
eo:
	ji = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ji {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = ji + 1
ep:
	jj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jj {
		goto bs
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jk
	if jk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bs:
	bm = dF
	aX = dG
	jl = b
	jm = 2
	goto ek
el:
	rC = m.Env.PyObject_GetAttr(m, l0, jt)
	a = m.M
	P = rC
	goto em
en:
	if jw == 0 {
		goto eq
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jx = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < jx {
		jy = dH
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = jx + 1
	rG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jy = rG
er:
	rH = *(*int32)(unsafe.Add(a, uint32(P)))
	co = jy
	dI = rH
es:
	if 1073741823 < dI {
		aq = co
		goto W
	}
	jB = dI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jB
	if jB != 0 {
		aq = co
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aq = co
W:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jC = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jC {
		goto bt
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jD
	if jD != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bt:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dK
	jE = Fn2378(m, u, aq, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jE
	rI = m.G5
	if jE != 0 {
		goto et
	}
	bG = 0
	bH = aq
	bI = cn
	bJ = dK
	bK = rI
	goto f
eq:
	jz = *(*int32)(unsafe.Add(a, uint32(P)))
	if !(jz <= 1073741823) {
		aq = P
		goto W
	}
	jA = jz + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = jA
	co = P
	dI = jA
	goto es
et:
	jF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jF {
		goto bu
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jG
	if jG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bu:
	jH = 4
	jI = b + jH
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = aT
X:
	rJ = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[0])))
	rK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(rK)+72))
	if jK == 0 {
		goto eu
	}
	rL = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, l0, jJ)
	a = m.M
	ag = rL
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	rN = m.G5
	dL = 0
	jL = 2042
	if ag == dL {
		ex = F
		ey = jL
		ez = rN
		goto J
	}
	rO = m.G31
	if ag == rO {
		goto bv
	}
	rP = m.G30
	if ag == rP {
		goto bv
	}
	rQ = m.G5
	if ag != rQ {
		goto ew
	}
bv:
	rR = m.G31
	cp = ag
	jO = base.B2i32(ag != rR)
ex:
	jP = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jP {
		goto bw
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jQ
	if jQ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if jO != 0 {
		bo = F
		goto bx
	}
	rU = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[0])))
	rV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(rV)+72))
	if jS == 0 {
		goto ey
	}
	rW = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, l0, jR)
	a = m.M
	cq = rW
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	rY = m.G5
	jT = 2043
	if cq == 0 {
		ex = F
		ey = jT
		ez = rY
		goto J
	}
	rZ = m.G5
	bn = 0
	ah = Fn2283(m, cq, bn, bn)
	a = m.M
	if ah == bn {
		dT = F
		dU = bn
		dV = jT
		dW = rZ
		goto Y
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jU = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jU {
		goto by
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = jV
	if jV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
by:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jW
	if F == jW {
		goto Z
	}
	jX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jX {
		goto Z
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jY
	if jY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	r0 = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[15])))
	r1 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if j0 == 0 {
		goto eA
	}
	r2 = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, ah, jZ)
	a = m.M
	aD = r2
eB:
	r4 = m.G5
	j1 = 2044
	if aD != 0 {
		goto eC
	}
	j2 = 0
	bw = j2
	bx = bn
	by = j1
	bz = j2
	bA = r4
	goto h
bz:
	sP = m.G5
	kS = 2056
	if aF == 0 {
		ex = bo
		ey = kS
		ez = sP
		goto J
	}
	dX = m.Env.PyObject_Size(m, aF)
	a = m.M
	sQ = m.G5
	if dX == -1 {
		bB = bo
		bC = aF
		bD = kS
		bE = dL
		bF = sQ
		goto g
	}
	kT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kT {
		goto bA
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kU
	if kU != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bA:
	if 1 <= dX {
		goto eD
	}
	kV = 0
	mu = bo
	mv = kV
	mw = kV
eE:
	tY = m.G5
	mx = *(*int32)(unsafe.Add(a, uint32(tY)))
	if 1073741823 < mx {
		goto eF
	}
	tZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(tZ))) = mx + 1
eF:
	Fn1910(m, mu)
	a = m.M
	my = m.G5
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < mz {
		cE = my
		goto eG
	}
	mA = m.G5
	*(*int32)(unsafe.Add(a, uint32(mA))) = mz + 1
	cE = mA
eG:
	ni = cE
	bR = cE
	bS = c
	bT = mv
	bU = mw
	bV = X
	bW = u
	bX = cE
	bY = h
	bZ = z
	goto co
eH:
	sO = m.Env.PyObject_GetAttr(m, l0, j7)
	a = m.M
	aF = sO
	goto bz
eu:
	rM = m.Env.PyObject_GetAttr(m, l0, jJ)
	a = m.M
	ag = rM
	goto ev
eI:
	sG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	sH = m.G20
	if sG != sH {
		goto eJ
	}
	kI = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if kI <= cu {
		goto bB
	}
	if cu <= kI>>1 {
		goto bB
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kJ {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = kJ + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cu + 1
	sI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(sI+cu<<2))) = v
p:
	kQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kQ {
		F = v
		goto X
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kR
	if kR != 0 {
		F = v
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	F = v
	goto X
Y:
	bB = dT
	bC = dU
	bD = dV
	bE = 0
	bF = dW
	goto g
ew:
	jM = 0
	jN = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	rS = m.G5
	if jN < jM {
		dT = F
		dU = jM
		dV = jL
		dW = rS
		goto Y
	}
	rT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cp = rT
	jO = base.B2i32(jN == 0)
	goto ex
eL:
	kk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kk {
		goto bC
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kl
	if kl != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bC:
	sl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[0])))
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(sm)+72))
	if kn == 0 {
		goto eM
	}
	sn = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, l0, km)
	a = m.M
	aY = sn
eN:
	sp = m.G5
	if aY != 0 {
		goto eO
	}
	ko = 0
	bw = ko
	bx = ko
	by = dO
	bz = Y
	bA = sp
	goto h
bD:
	bw = kg
	bx = kh
	by = ki
	bz = 0
	bA = kj
	goto h
eP:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j9
	ka = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[1])))
	dN = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[11])))
	sa = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, r9, dN, sa)
	a = m.M
	if bp == j9 {
		goto eQ
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kb {
		ai = bp
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = kb + 1
	ai = bp
bE:
	sg = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[14])))
	sh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(sh)+72))
	if kf == 0 {
		goto eR
	}
	si = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, ai, ke)
	a = m.M
	Y = si
eS:
	sk = m.G5
	dO = 2046
	if Y != 0 {
		goto eL
	}
	kg = ai
	kh = 0
	ki = dO
	kj = sk
	goto bD
bx:
	r6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[5])))
	r7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(r7)+72))
	if j8 == 0 {
		goto eH
	}
	r8 = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, l0, j7)
	a = m.M
	aF = r8
	goto bz
ey:
	rX = m.Env.PyObject_GetAttr(m, l0, jR)
	a = m.M
	cq = rX
	goto ez
eA:
	r3 = m.Env.PyObject_GetAttr(m, ah, jZ)
	a = m.M
	aD = r3
	goto eB
eC:
	j3 = 0
	j4 = Fn2392(m, aD, X)
	a = m.M
	r5 = m.G5
	if !(j3 <= j4) {
		kg = j3
		kh = aD
		ki = j1
		kj = r5
		goto bD
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j5 {
		goto bF
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j6
	if j6 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bF:
	if j4 == 0 {
		goto eP
	}
	bo = ah
	goto bx
eQ:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto eT
	}
	sb = m.G11
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = m.G5
	se = m.Env.PyErr_GivenExceptionMatches(m, kc, sc)
	a = m.M
	if se == 0 {
		mR = sd
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	sf = m.G5
	kd = Fn1978(m, dN)
	a = m.M
	if kd == 0 {
		mR = sf
		goto aw
	}
	ai = kd
	goto bE
eR:
	sj = m.Env.PyObject_GetAttr(m, ai, ke)
	a = m.M
	Y = sj
	goto eS
eM:
	so = m.Env.PyObject_GetAttr(m, l0, km)
	a = m.M
	aY = so
	goto eN
eO:
	sq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	sr = m.G43
	if sq == sr {
		goto eU
	}
	cr = -2147483647
	aE = Y
	cs = jI
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	ss = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = ss
	kt = 0
	v = Fn1968(m, aE, cs, cr, kt)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ct == kt {
		goto ab
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ku {
		goto ab
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kv
	if kv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	kw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kw {
		goto bG
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kx
	if kx != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bG:
	ky = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ky {
		goto bH
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kz
	if kz != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bH:
	st = m.G5
	if v != 0 {
		goto eV
	}
	dR = 0
	bw = dR
	bx = dR
	by = dO
	bz = dR
	bA = st
	goto h
eU:
	dP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dP
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	kp = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kp {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = kp + 1
eW:
	kq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kq {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = kq + 1
eX:
	dQ = 2
	kr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kr {
		cr = dQ
		aE = bq
		cs = b
		goto aa
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ks
	if ks != 0 {
		cr = dQ
		aE = bq
		cs = b
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	cr = dQ
	aE = bq
	cs = b
	goto aa
eV:
	kA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kA {
		goto bI
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kB
	if kB != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bI:
	su = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[0])))
	sv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(sv)+76))
	if kD == 0 {
		goto eY
	}
	sw = m.G30
	sx = m.T0[kD].(func(*base.Module, int32, int32, int32) int32)(m, v, kC, sw)
	a = m.M
	kE = sx
eZ:
	dS = 0
	sA = m.G5
	if dS <= kE {
		goto e0
	}
	bB = v
	bC = dS
	bD = 2047
	bE = 0
	bF = sA
	goto g
eY:
	sy = m.G30
	sz = m.Env.PyObject_SetAttr(m, v, kC, sy)
	a = m.M
	kE = sz
	goto eZ
e0:
	sB = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[5])))
	sC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(sC)+72))
	if kG == 0 {
		goto e1
	}
	sD = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, l0, kF)
	a = m.M
	D = sD
e2:
	sF = m.G5
	kH = 2048
	if D != 0 {
		goto eI
	}
	dT = v
	dU = dS
	dV = kH
	dW = sF
	goto Y
e1:
	sE = m.Env.PyObject_GetAttr(m, l0, kF)
	a = m.M
	D = sE
	goto e2
e3:
	kO = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kO {
		goto p
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kP
	if kP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	goto p
bJ:
	bB = v
	bC = D
	bD = kH
	bE = kM
	bF = kN
	goto g
eJ:
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	kL = 0
	cv = m.Env.PyObject_VectorcallMethod(m, sM, b, int32(-2147483646), kL)
	a = m.M
	sN = m.G5
	if cv != 0 {
		goto e3
	}
	kM = kL
	kN = sN
	goto bJ
bB:
	kK = 0
	sJ = m.Env.PyList_Append(m, D, v)
	a = m.M
	sK = m.G5
	if sJ < kK {
		kM = kK
		kN = sK
		goto bJ
	}
	goto p
bK:
	cI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1910(m, t0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	Fn1910(m, aj)
	a = m.M
	Fn1910(m, mE)
	a = m.M
	Fn1910(m, mG)
	a = m.M
	Fn1910(m, mD)
	a = m.M
	Fn2327(m, cI, b+28, b+24, b+20)
	a = m.M
	Fn1959(m, cI, b+40, b+36, b+32)
	a = m.M
	t1 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[23])))
	t2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(t2)+76))
	if mK == aj {
		goto e4
	}
	t3 = m.G5
	t4 = m.T0[mK].(func(*base.Module, int32, int32, int32) int32)(m, l0, mJ, t3)
	a = m.M
	mL = t4
e5:
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1960(m, cI, t7, t8, t9)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if -1 < mL {
		goto e6
	}
	Fn1910(m, mM)
	a = m.M
	ua = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn1910(m, ua)
	a = m.M
	ub = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn1910(m, ub)
	a = m.M
	mN = 2071
e7:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	ue = m.G5
	eh = a3
	ei = d
	ej = mN
	ek = b + 20
	el = mH
	em = mI
	en = X
	eo = u
	ep = ue
	eq = h
	er = z
	goto L
bL:
	eg = 0
	mD = eg
	mE = eg
	mF = mC
	mG = eg
	mH = w
	mI = A
	goto bK
ac:
	mD = eb
	mE = ec
	mF = ed
	mG = ee
	mH = ef
	mI = br
	goto bK
q:
	eb = cF
	ec = 0
	ed = cG
	ee = cH
	ef = aG
	goto ac
bM:
	cF = mB
	cG = 2068
	cH = 0
	goto q
eD:
	kW = 0
	aZ = bo
	w = kW
	A = kW
	kX = dX
e8:
	sR = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[5])))
	sS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(sS)+72))
	if kZ == 0 {
		goto e9
	}
	sT = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, l0, kY)
	a = m.M
	Q = sT
fa:
	sV = m.G5
	cw = 0
	if Q == cw {
		mP = sV
		goto ax
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = k0 + 1
fb:
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k1
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	d = m.Env.PyObject_VectorcallMethod(m, sX, b, int32(-2147483647), k1)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k2 {
		goto ad
	}
	dY = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dY
	if dY != 0 {
		k4 = dY
		goto fc
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k3 {
		goto ad
	}
	k4 = k3
fc:
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = k5
	if k5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ad:
	sY = m.G5
	if d == 0 {
		mP = sY
		goto ax
	}
	if aZ == 0 {
		goto ae
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < k6 {
		goto ae
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = k7
	if k7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ae:
	sZ = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[10])))
	s0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(s0)+72))
	if k9 == 0 {
		goto fd
	}
	s1 = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, d, k8)
	a = m.M
	R = s1
fe:
	s3 = m.G5
	la = 2059
	if R == 0 {
		et = cw
		eu = la
		ev = s3
		goto K
	}
	s4 = m.G31
	if R == s4 {
		goto bN
	}
	s5 = m.G30
	if R == s5 {
		goto bN
	}
	s6 = m.G5
	if R != s6 {
		goto ff
	}
bN:
	s7 = m.G31
	ld = base.B2i32(R == s7)
fg:
	le = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < le {
		goto bO
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lf
	if lf != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bO:
	if ld != 0 {
		a1 = w
		a2 = A
		goto j
	}
	s9 = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[25])))
	ta = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(ta)+72))
	if lh == 0 {
		goto fh
	}
	tb = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, l0, lg)
	a = m.M
	S = tb
fi:
	td = m.G5
	li = 2061
	if S == 0 {
		et = cw
		eu = li
		ev = td
		goto K
	}
	te = m.G31
	if S == te {
		goto bP
	}
	tf = m.G30
	if S == tf {
		goto bP
	}
	tg = m.G5
	if S != tg {
		goto fj
	}
bP:
	th = m.G31
	ll = base.B2i32(S == th)
fk:
	lm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lm {
		goto bQ
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ln
	if ln != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bQ:
	if ll == 0 {
		goto fl
	}
	tj = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[23])))
	tk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(tk)+76))
	if lp == 0 {
		goto fm
	}
	tl = m.T0[lp].(func(*base.Module, int32, int32, int32) int32)(m, l0, lo, d)
	a = m.M
	lq = tl
fn:
	if 0 <= lq {
		goto fo
	}
	mC = 2063
	goto bL
fp:
	mu = d
	mv = a1
	mw = a2
	goto eE
e9:
	sU = m.Env.PyObject_GetAttr(m, l0, kY)
	a = m.M
	Q = sU
	goto fa
fd:
	s2 = m.Env.PyObject_GetAttr(m, d, k8)
	a = m.M
	R = s2
	goto fe
ff:
	lb = 0
	lc = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	s8 = m.G5
	if lb <= lc {
		ld = lc
		goto fg
	}
	e = 0
	i = d
	f = R
	j = la
	k = c
	g = lb
	l = w
	n = A
	o = X
	p = u
	q = s8
	r = h
	s = z
	goto a
j:
	mt = kX + -1
	if mt != 0 {
		aZ = d
		w = a1
		A = a2
		kX = mt
		goto e8
	}
	goto fp
fh:
	tc = m.Env.PyObject_GetAttr(m, l0, lg)
	a = m.M
	S = tc
	goto fi
fj:
	lj = 0
	lk = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	ti = m.G5
	if lj <= lk {
		ll = lk
		goto fk
	}
	e = 0
	i = d
	f = S
	j = li
	k = c
	g = lj
	l = w
	n = A
	o = X
	p = u
	q = ti
	r = h
	s = z
	goto a
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	mp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mp {
		mq = d
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mp + 1
	tT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mq = tT
fq:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(b))) = mq
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[26])))
	cD = m.Env.PyObject_VectorcallMethod(m, tV, b, int32(-2147483647), cC)
	a = m.M
	tW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1910(m, tW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cC
	tX = m.G5
	if cD != 0 {
		goto fr
	}
	et = cC
	eu = 2073
	ev = tX
	goto K
fm:
	tm = m.Env.PyObject_SetAttr(m, l0, lo, d)
	a = m.M
	lq = tm
	goto fn
fo:
	lr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lr {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lr + 1
fs:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ls
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	br = m.Env.PyObject_VectorcallMethod(m, to, b, int32(-2147483647), ls)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lt {
		goto bR
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lu
	if lu != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bR:
	if br == 0 {
		mC = 2064
		goto bL
	}
	if A == 0 {
		goto af
	}
	lv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lv {
		goto af
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lw
	if lw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	lx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lx {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lx + 1
ft:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ly
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	cx = m.Env.PyObject_VectorcallMethod(m, tq, b, int32(-2147483647), ly)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lz {
		goto bS
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lA
	if lA != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bS:
	if cx != 0 {
		goto fu
	}
	dZ = 0
	d0 = 2065
bT:
	lI = 0
	eb = dZ
	ec = lI
	ed = d0
	ee = lI
	ef = w
	goto ac
fv:
	lJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lJ {
		goto bU
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = lK
	if lK != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bU:
	if w == 0 {
		goto ag
	}
	lL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lL {
		goto ag
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = lM
	if lM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	tt = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[27])))
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if lO == 0 {
		goto fw
	}
	tv = m.T0[lO].(func(*base.Module, int32, int32) int32)(m, l0, lN)
	a = m.M
	aH = tv
fx:
	lP = 2067
	if aH == 0 {
		l8 = lP
		goto bV
	}
	lQ = 0
	lR = Fn2392(m, aG, aH)
	a = m.M
	if lQ <= lR {
		goto fy
	}
	eb = lQ
	ec = aH
	ed = lP
	ee = 0
	ef = aG
	goto ac
fu:
	lB = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lB {
		goto bW
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lC
	if lC != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bW:
	lD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lD {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lD + 1
fz:
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lE
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	a0 = m.Env.PyObject_VectorcallMethod(m, ts, b, int32(-2147483647), lE)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lF {
		goto bX
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lG
	if lG != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bX:
	lH = 2066
	if a0 == 0 {
		dZ = 0
		d0 = lH
		goto bT
	}
	aG = Fn2389(m, a0, br)
	a = m.M
	if aG != 0 {
		goto fv
	}
	dZ = a0
	d0 = lH
	goto bT
fw:
	tw = m.Env.PyObject_GetAttr(m, l0, lN)
	a = m.M
	aH = tw
	goto fx
r:
	tM = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[23])))
	tN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(tN)+76))
	if ml == 0 {
		goto fA
	}
	tO = m.G5
	tP = m.T0[ml].(func(*base.Module, int32, int32, int32) int32)(m, l0, mk, tO)
	a = m.M
	mm = tP
fB:
	mn = 0
	tS = m.G5
	if mm < mn {
		goto fC
	}
	a1 = aG
	a2 = br
	goto j
fD:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tH = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	tI = m.G43
	if tH == tI {
		goto fE
	}
	cz = -2147483645
	bv = 0
	cA = b | jH
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	tL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cB = Fn1968(m, tL, cA, cz, 0)
	a = m.M
	Fn1910(m, bv)
	a = m.M
	me = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < me {
		goto bY
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mf
	if mf != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bY:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mg = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mg {
		goto bZ
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = mh
	if mh != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bZ:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ea
	if cB == ea {
		mB = ea
		goto bM
	}
	mi = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mi {
		goto r
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mj
	if mj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	goto r
bV:
	l9 = 0
	cF = l9
	cG = l8
	cH = l9
	goto q
fy:
	lS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lS {
		goto b0
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lT
	if lT != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b0:
	if lR == 0 {
		goto r
	}
	cy = 0
	tx = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[29])))
	ar = Fn1962(m, ty)
	a = m.M
	if ar == cy {
		mB = cy
		goto bM
	}
	tz = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[30])))
	tA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(tA)+72))
	if lV == 0 {
		goto fF
	}
	tB = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, ar, lU)
	a = m.M
	d1 = tB
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d1
	if d1 != 0 {
		goto fH
	}
	cF = cy
	cG = 2068
	cH = ar
	goto q
fF:
	tC = m.Env.PyObject_GetAttr(m, ar, lU)
	a = m.M
	d1 = tC
	goto fG
fH:
	lW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lW {
		goto b1
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lX
	if lX != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
b1:
	lY = 2069
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[31])))
	as = Fn1962(m, tE)
	a = m.M
	if as == 0 {
		cF = cy
		cG = lY
		cH = 0
		goto q
	}
	tF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	tG = m.G43
	if tF == tG {
		goto fI
	}
	l4 = -2147483647
	bs = as
	d4 = 0
	l5 = jI
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d4
	bt = Fn1968(m, bs, l5, l4, 0)
	a = m.M
	Fn1910(m, d4)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < l6 {
		goto b2
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = l7
	if l7 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
b2:
	if bt != 0 {
		goto fD
	}
	l8 = lY
	goto bV
fI:
	d2 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	lZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < lZ {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = lZ + 1
fK:
	l1 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < l1 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = l1 + 1
fL:
	l2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < l2 {
		goto b3
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = l3
	if l3 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b3:
	l4 = 2
	bs = d2
	d4 = d3
	l5 = b
	goto fJ
fE:
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ma {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ma + 1
fM:
	mb = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < mb {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = mb + 1
fN:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d6
	d8 = 4
	mc = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < mc {
		cz = d8
		bv = bu
		cA = b
		goto ah
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = md
	if md != 0 {
		cz = d8
		bv = bu
		cA = b
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	cz = d8
	bv = bu
	cA = b
	goto ah
fA:
	tQ = m.G5
	tR = m.Env.PyObject_SetAttr(m, l0, mk, tQ)
	a = m.M
	mm = tR
	goto fB
fC:
	mo = 0
	e = mo
	i = d
	f = mn
	j = 2071
	k = c
	g = mo
	l = aG
	n = br
	o = X
	p = u
	q = tS
	r = h
	s = z
	goto a
fr:
	mr = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mr {
		a1 = w
		a2 = A
		goto j
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ms
	if ms != 0 {
		a1 = w
		a2 = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	a1 = w
	a2 = A
	goto j
e4:
	t5 = m.G5
	t6 = m.Env.PyObject_SetAttr(m, l0, mJ, t5)
	a = m.M
	mL = t6
	goto e5
e6:
	uc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ud = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2003(m, cI, mM, uc, ud)
	a = m.M
	mN = mF
	goto e7
}
func Fn4982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, T, a2, s, U, E, V, F, W, G, a3, a4, H, X, I int32
	var Y, t, a5, a6, a7, J, a8, a9, Z, K, L, aa, ba, ab, ac, N int32
	var k, l, bb, bc, bd, be, ad, ae, af, O, bf, P, bg, o, ag, ah int32
	var bh, bi, bj, ai, c, bk, aj, bl, ak, bm, bn, e, u, al, bo, bp int32
	var Q, R, am, an, ao, ap, p, n, aq, ar, as, f, at, au, av, aw int32
	var bq, ax, br, v, bs, d, ay, az, bt, bu, bv, aA, aB, aC, bw, bx int32
	var by, aD, aE, aF, aG, h, bz, aH, aI, i, bA, w, x, aJ, aK, j int32
	var aL, bB, aM, aN, aO, aP, aQ, S, y, aR, g, z, aS, aT, A, aU int32
	var aV, q, B, bC, bD, bE, C, aW, aX, D, aY, aZ, a0, r int32
	var bF int64
	_, _ = a7, bE
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	bF = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto o
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 48274
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+98279, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a0 = m.G1
	Fn4709(m, a0+48260, 1109, a0+1425)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 48274
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 24710
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, B+98279, b+32)
	a = m.M
	goto d
D:
	q = k + 2
	goto b
E:
	q = k + 3
	goto b
g:
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
	bg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bf, P, bg)
	a = m.M
	if o == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		c = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
	c = o
p:
	bk = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[36])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ak == 0 {
		goto G
	}
	bm = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bm
H:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto I
	}
	if 1073741823 < u {
		goto q
	}
	al = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = m.G43
	if bo == bp {
		goto J
	}
	p = e
	n = 0
	aq = b + 60
	ar = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	as = 0
	f = Fn4697(m, p, aq, ar, as)
	a = m.M
	if n == as {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if f == 0 {
		goto k
	}
	bq = m.G5
	ax = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[34])))
	v = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[35])))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, br, v, bs)
	a = m.M
	if af != bq {
		goto L
	}
	if d == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		i = d
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
	i = d
s:
	bA = m.Env.PyObject_DelItem(m, i, O)
	a = m.M
	if 0 <= bA {
		goto N
	}
	w = 1112
	x = i
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		j = w
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		j = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = w
a:
	aL = m.G1
	Fn4709(m, aL+48260, j, aL+1425)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	S = bB
	y = 0
P:
	if 1073741823 < S {
		g = y
		goto h
	}
	aR = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		g = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = y
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		r = g
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		r = g
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		r = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = g
	goto f
t:
	Z = (2 - l2) & 3
	if Z == 0 {
		N = l2
		goto Q
	}
	K = l2
	L = b + 72 + l2<<2
	aa = Z
R:
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	if ba == 0 {
		q = K
		goto b
	}
	ab = K + 1
	ac = aa + -1
	if ac != 0 {
		K = ab
		L = L + 4
		aa = ac
		goto R
	}
	N = ab
Q:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = N
	l = b + 72 + N<<2
S:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if bb == 0 {
		q = k
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bc != 0 {
		goto T
	}
	q = k + 1
	goto b
A:
	J = 0
	a8 = m.G1
	a9 = Fn4877(m, l3, U, b+56, J, b+72, l2, s, a8+48274, J)
	a = m.M
	if a9 < J {
		goto d
	}
	goto t
n:
	if l2 != 2 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = 0
	a3 = m.G1
	a4 = Fn4877(m, l3, U, b+56, G, b+72, l2, s, a3+48274, G)
	a = m.M
	if a4 < G {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto o
T:
	bd = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bd == 0 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if be == 0 {
		goto E
	}
	ad = k + 4
	if ad != 2 {
		k = ad
		l = l + 16
		goto S
	}
	goto g
c:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP <= 1073741823 {
		goto Y
	}
	g = f
	goto h
u:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto c
N:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto c
	}
	aO = i
	goto u
m:
	bz = m.Env.PyObject_SetItem(m, h, O, af)
	a = m.M
	if 0 <= bz {
		goto Z
	}
	w = 1114
	x = h
	goto O
v:
	g = 0
	goto h
k:
	aG = m.G1
	Fn4709(m, aG+48260, 1110, aG+1425)
	a = m.M
	goto v
F:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto aa
	}
	bh = m.G11
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ah, bi)
	a = m.M
	if bj == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ai = Fn4712(m, P)
	a = m.M
	if ai == 0 {
		goto k
	}
	c = ai
	goto p
G:
	bn = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = bn
	goto H
I:
	if 1073741823 < u {
		goto w
	}
	aE = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = m.G1
	Fn4709(m, aF+48260, 1110, aF+1425)
	a = m.M
	goto v
J:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ab:
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	p = Q
	n = R
	aq = b + 56
	ar = 2
	goto K
L:
	if d == 0 {
		goto ad
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		h = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
	h = d
	goto m
M:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto y
	}
	bt = m.G11
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, az, bu)
	a = m.M
	if bv != 0 {
		goto ae
	}
	j = 1112
	goto a
y:
	aA = Fn4712(m, v)
	a = m.M
	if aA != 0 {
		i = aA
		goto s
	}
	j = 1112
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ad:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto z
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, aC, bx)
	a = m.M
	if by != 0 {
		goto af
	}
	j = 1114
	goto a
z:
	aD = Fn4712(m, v)
	a = m.M
	if aD != 0 {
		h = aD
		goto m
	}
	j = 1114
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto c
	}
	aO = h
	goto u
Y:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	S = aQ
	y = f
	goto P
}
func Fn5627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, lE, b, c, lF, lG, cN, ed, lH, lI, lJ, az, lK, lL, bL, lM int32
	var lN, lO, lP, aA, ee, bM, ef, eg, lQ, lR, lS, lT, lU, lV, eh, ei int32
	var ej, ek, bN, lW, lX, lY, lZ, aB, el, bO, em, en, l3, l4, aX, l5 int32
	var l6, l7, l8, eo, ep, eq, bP, l9, ma, mb, mc, aC, er, bQ, es, et int32
	var md, me, aY, mf, bR, mg, mh, mi, mj, aD, eu, bS, ev, ew, ex, mk int32
	var cO, ml, aZ, ey, ez, mm, mn, mo, eA, cP, mp, aE, mq, mr, ms, mt int32
	var aF, eB, bT, eC, eD, mu, eE, mv, eF, mw, mx, ac, cQ, cR, eG, my int32
	var cS, mz, a0, eH, eI, mA, mB, mC, eJ, cT, ad, mD, eK, mE, eL, mF int32
	var mG, ae, eM, eN, cU, eO, eP, eQ, eR, eS, mH, eT, cV, mI, eU, mJ int32
	var mK, af, eV, mL, cW, mM, a1, eW, eX, mN, mO, mP, eY, cX, ag, mQ int32
	var eZ, mR, e0, mS, mT, ah, e1, e2, e3, cY, e4, e5, e6, e7, e8, e9 int32
	var fa, mU, mV, a2, mW, mX, mY, cZ, a3, mZ, m0, a4, fb, fc, a5, m1 int32
	var m2, aG, fd, fe, ff, bU, fg, fh, ai, m3, fi, m4, fj, m5, m6, z int32
	var fk, fl, m7, m8, c0, c1, fm, fn, fo, fp, fq, aH, a6, fr, m9, fs int32
	var na, ft, fu, fv, fw, fx, c2, fy, fz, fA, fB, nb, c3, nc, a7, fC int32
	var fD, nd, ne, nf, fE, A, ng, fF, nh, fG, ni, nj, r, bV, L, fH int32
	var fI, fJ, nk, c4, nl, a8, fK, fL, nm, nn, no, fM, B, np, fN, nq int32
	var fO, nr, ns, aj, fP, fQ, fR, nt, c5, nu, a9, fS, fT, nv, nw, nx int32
	var fU, C, ny, fV, nz, fW, nA, nB, aI, fX, fY, nC, nD, bW, c6, fZ int32
	var f0, f1, f2, ba, aJ, f3, f4, f5, c7, f6, f7, f8, f9, ga, gb, gc int32
	var gd, c8, c9, ge, gf, da, nE, g, nF, gg, gh, nG, nH, nI, gi, nJ int32
	var gj, db, nK, gk, nL, nM, nN, dc, nO, bb, dd, gl, gm, nP, gn, nQ int32
	var nR, nS, nT, nU, gp, nV, gq, nW, bc, de, gr, nX, gs, bX, gt, gu int32
	var gv, gw, df, nY, dg, ak, nZ, gx, dh, gy, di, gz, n0, gA, gB, gC int32
	var n1, dj, n2, bd, gD, gE, n3, n4, n5, gF, D, n6, gG, n7, gH, n8 int32
	var n9, dk, gI, gJ, gK, oa, dl, ob, be, gL, gM, oc, od, oe, gN, E int32
	var of, gO, og, gP, oh, oi, F, bY, gQ, gR, oj, ok, bf, bg, gS, gT int32
	var dm, gU, gV, al, N, bZ, b0, ol, gW, O, gX, gY, gZ, g0, om, g1 int32
	var on, g2, oo, op, aK, g3, g4, am, oq, or, os, b1, b2, g5, g6, g7 int32
	var g8, bh, g9, dn, ha, hb, s, hc, hd, he, hf, do, ot, ou, ov, ow int32
	var hg, hh, hi, hj, hk, bi, hl, dp, ox, oy, G, oz, hm, oA, hn, oB int32
	var oC, t, b3, ho, oD, oE, aL, aM, hp, hq, dq, hr, hs, an, bj, b4 int32
	var b5, oF, ht, bk, hu, hv, dr, hw, hx, oG, oH, oI, b6, hy, hz, hA int32
	var hB, hC, hD, hE, hF, hG, hH, hI, n, o, b7, hJ, hK, hL, hM, hN int32
	var b8, hO, hP, hQ, b9, hR, hS, hT, ds, oJ, P, u, oK, hU, oL, oM int32
	var oN, oO, oP, hV, dt, hW, du, dv, hX, hY, dw, hZ, oQ, bl, h0, oR int32
	var dx, h1, h2, ca, h3, h4, oS, oT, oU, h5, dy, h6, h7, oV, oW, Q int32
	var oX, h8, oY, h9, oZ, o0, H, ia, ib, o1, o2, bm, bn, ic, id, dz int32
	var ie, ig, bo, ao, cb, cc, o3, o4, o5, o6, cd, ih, ii, dA, bp, dB int32
	var dC, ij, ik, ap, o7, o8, o9, pa, pb, pc, dD, il, pd, pe, pf, im int32
	var in, dE, io, ip, ce, pg, ph, pi, pj, pk, pl, pm, dF, R, pn, iq int32
	var bq, ir, cf, is, po, S, aq, ar, as, it, pp, pq, pr, cg, iu, iv int32
	var iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, br, ps, pt, pu int32
	var pv, ch, iI, iJ, ci, iK, pw, T, v, px, iL, py, pz, pA, pB, pC int32
	var iM, dG, iN, dH, dI, iO, iP, dJ, iQ, pD, bs, iR, pE, dK, iS, cj int32
	var iT, ck, iU, iV, pF, pG, cl, iW, iX, pH, iY, dL, pI, iZ, pJ, pK int32
	var I, cm, pL, pM, U, pN, i0, pO, i1, pP, pQ, at, i2, i3, i4, i5 int32
	var i6, i7, i8, i9, pR, aN, dM, pS, cn, pT, pU, pV, ja, V, jb, pW int32
	var pX, pY, jc, jd, je, jf, aO, pZ, p0, W, p1, jg, p2, jh, p3, p4 int32
	var aP, ji, jj, dN, p5, p6, p7, bt, jk, jl, bu, p8, jm, jn, p9, qa int32
	var qb, co, p, q, jo, jp, jq, cp, cq, cr, cs, bv, au, dO, jr, js int32
	var av, qc, qd, qe, qf, qg, qh, qi, qj, qk, jt, ct, ju, jv, ql, qm int32
	var cu, jw, jx, qn, qo, qp, qq, dP, aw, aQ, dQ, aR, aS, jy, cv, jz int32
	var jA, jB, jC, bw, jD, jE, jF, jG, jH, aT, jI, dR, qr, qs, dS, jJ int32
	var jK, dT, jL, jM, cw, qt, h, dU, qu, jN, jO, qv, qw, qx, jP, qy int32
	var jQ, dV, qz, jR, qA, qB, qC, dW, qD, bx, dX, jS, jT, qE, jU, qF int32
	var qG, qH, qI, qJ, jV, qK, jW, qL, by, dY, jX, qM, jY, jZ, j0, cx int32
	var j1, j2, cy, qN, qO, X, qP, j3, qQ, j4, qR, qS, w, j5, j6, qT int32
	var qU, cz, dZ, j7, j8, j9, ka, d0, bz, kb, kc, qV, kd, ke, kf, qW int32
	var J, cA, qX, kg, qY, kh, qZ, q0, ax, ki, kj, q1, kk, d1, q2, kl int32
	var q3, q4, Y, q5, q6, km, kn, ko, kp, cB, q7, q8, q9, aU, ra, bA int32
	var rb, rc, rd, re, cC, kq, kr, ks, rf, rg, rh, ri, rj, rk, ay, kt int32
	var rl, rm, rn, ku, bB, kv, kw, kx, ky, d2, kz, ro, d3, rp, bC, kA int32
	var kB, rq, rr, rs, kC, K, rt, kD, ru, kE, rv, rw, x, kF, kG, aV int32
	var d4, kH, rx, kI, ry, rz, rA, cD, cE, kJ, kK, kL, kM, kN, bD, kO int32
	var kP, rB, rC, rD, rE, kQ, d5, cF, kR, kS, kT, kU, kV, kW, kX, bE int32
	var rF, rG, rH, rI, kY, kZ, k0, rJ, cG, k1, cH, rK, rL, bF, k2, k3 int32
	var d6, rM, rN, Z, rO, k4, rP, k5, rQ, rR, y, d7, k6, k7, rS, rT int32
	var cI, cJ, k8, k9, la, lb, lc, bG, d8, ld, rU, rV, le, aW, lf, lg int32
	var d9, lh, li, lj, lk, ea, eb, ll, lm, aa, ec, ln, rW, lo, lp, lq int32
	var lr, bH, d, e, f, bI, ab, bJ, bK, cK, ls, lt, lu, lv, j, i int32
	var k, cL, lw, lx, cM, ly, lz, lA, lB, rX, lC, rY, lD int32
	var rZ, r0 float64
	var r1 int64
	l = 0
	lE = m.G0
	b = lE - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lF {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
		lD = l
	}
bX:
	m.G0 = b + 96
	return lD
U:
	rY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lD = rY
	goto bX
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5467(m, l0)
	a = m.M
	goto U
b:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cL == 0 {
		goto s
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lw {
		goto s
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lx
	if lx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
s:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cM == 0 {
		goto t
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ly {
		goto t
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = lz
	if lz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	lA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lA {
		goto u
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lB
	if lB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	rX = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if rX == 0 {
		goto f
	}
	lC = m.G1
	Fn5612(m)
	a = m.M
	Fn5456(m, lC+31388, k, lC+939)
	a = m.M
	goto f
g:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cK == 0 {
		goto v
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ls {
		goto v
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lt
	if lt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
v:
	if ab == 0 {
		goto w
	}
	lu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lu {
		goto w
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lv
	if lv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	j = bI
	i = bJ
	k = bK
	goto b
a:
	bI = d
	ab = 0
	bJ = e
	bK = f
	goto g
V:
	d = l1
	e = 0
	f = 295
	goto a
W:
	d = l1
	e = 0
	f = 296
	goto a
h:
	d = l1
	e = 0
	f = bH
	goto a
X:
	d = l1
	e = lr
	f = 299
	goto a
x:
	d = l1
	e = 0
	f = 344
	goto a
bY:
	Fn5477(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto U
i:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ln = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ln {
		lo = ec
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = ln + 1
	rW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lo = rW
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lo
	if aa == 0 {
		goto f
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lp {
		goto f
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lq
	if lq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto f
Y:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l4 = m.G5
	if l3 == l4 {
		goto Z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l5 = m.G31
	if aX == l5 {
		goto aa
	}
	l6 = m.G30
	if aX == l6 {
		goto aa
	}
	l7 = m.G5
	if aX != l7 {
		goto b0
	}
aa:
	l8 = m.G31
	eq = base.B2i32(aX == l8)
b1:
	if eq != 0 {
		goto Z
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ma
	mb = m.G25
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	aC = Fn5445(m, mc, b+4, -2147483647, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	er = 287
	if aC == bP {
		j = l1
		i = bP
		k = er
		goto b
	}
	bQ = 0
	Fn5446(m, aC, bQ, bQ, bQ)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < es {
		goto ab
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = et
	if et != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = l1
	i = bQ
	k = er
	goto b
ac:
	if ek != 0 {
		goto Y
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lX
	lY = m.G25
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	aB = Fn5445(m, lZ, b+4, -2147483647, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	el = 283
	if aB == bN {
		j = l1
		i = bN
		k = el
		goto b
	}
	bO = 0
	Fn5446(m, aB, bO, bO, bO)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < em {
		goto ad
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = en
	if en != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = l1
	i = bO
	k = el
	goto b
bW:
	ej = 0
	if l2 != 0 {
		aa = ej
		goto i
	}
	d = l1
	e = ej
	f = 351
	goto a
bV:
	lG = m.G5
	if l2 == lG {
		goto b2
	}
	cN = 0
	ed = 273
	if l2 == cN {
		d = l1
		e = cN
		f = ed
		goto a
	}
	lH = m.G1
	lI = m.G10
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+64609)
	a = m.M
	d = l1
	e = cN
	f = ed
	goto a
b2:
	az = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lK = *(*int32)(unsafe.Add(a, uint32(az)+4))
	lL = m.G59
	if lK != lL {
		goto b3
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lN
	lO = m.G10
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	aA = Fn5445(m, lP, b+4, -2147483647, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	ee = 280
	if aA == bL {
		j = l1
		i = bL
		k = ee
		goto b
	}
	bM = 0
	Fn5446(m, aA, bM, bM, bM)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ef {
		goto ae
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eg
	if eg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = l1
	i = bM
	k = ee
	goto b
b3:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lR = m.G5
	if lQ == lR {
		goto Y
	}
	lS = m.G31
	if az == lS {
		goto af
	}
	lT = m.G30
	if az == lT {
		goto af
	}
	lU = m.G5
	if az != lU {
		goto b4
	}
af:
	lV = m.G31
	ek = base.B2i32(az == lV)
	goto ac
b4:
	eh = 0
	ei = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if eh <= ei {
		ek = ei
		goto ac
	}
	d = l1
	e = eh
	f = 282
	goto a
Z:
	md = *(*int32)(unsafe.Add(a, uint32(c)+28))
	me = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if md == me {
		goto b5
	}
	mf = m.G5
	if aY == mf {
		goto b6
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mh
	mi = m.G25
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	aD = Fn5445(m, mj, b+4, -2147483647, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	eu = 292
	if aD == bR {
		j = l1
		i = bR
		k = eu
		goto b
	}
	bS = 0
	Fn5446(m, aD, bS, bS, bS)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ev {
		goto ag
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ew
	if ew != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = l1
	i = bS
	k = eu
	goto b
b0:
	eo = 0
	ep = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if eo <= ep {
		eq = ep
		goto b1
	}
	d = l1
	e = eo
	f = 286
	goto a
ah:
	if jH == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jI {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = jI + 1
b7:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dR
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	dS = m.Env.PyObject_VectorcallMethod(m, qs, b, int32(-2147483647), dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dS
	jJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jJ {
		goto ai
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jK
	if jK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ai:
	if dS != 0 {
		goto b8
	}
	d = l1
	e = dR
	f = 335
	goto a
b9:
	jF = 0
	jG = m.Env.PyObject_IsTrue(m, br)
	a = m.M
	if jF <= jG {
		jH = jG
		goto ah
	}
	d = l1
	e = jF
	f = 334
	goto a
ca:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ch == 0 {
		goto y
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iI {
		goto y
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iJ
	if iJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
y:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	pw = m.G63
	if iK == ci {
		goto aj
	}
	T = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	v = *(*int32)(unsafe.Add(a, uint32(pw)))
	if T == v {
		goto cb
	}
	px = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(px)+84))
	if iL&67108864 == 0 {
		goto cc
	}
	py = Fn5582(m, T, v)
	a = m.M
	dK = py
ak:
	if dK == 0 {
		goto aj
	}
cb:
	iS = m.G1
	Fn5456(m, iS+31345, 311, iS+939)
	a = m.M
	Fn5593(m, l1, b+80, b+84, b+88)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iT = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iT {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = iT + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iU {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = iU + 1
ce:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iV
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[42])))
	cl = m.Env.PyObject_VectorcallMethod(m, pG, b, int32(-2147483647), iV)
	a = m.M
	Fn5428(m, ck)
	a = m.M
	if cl != 0 {
		goto cf
	}
	p = 0
	q = 313
d:
	jo = p
	jp = 0
	jq = q
cg:
	cp = jo
	cq = 0
	cr = jp
	cs = jq
z:
	bv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	Fn5428(m, cr)
	a = m.M
	Fn5428(m, cp)
	a = m.M
	Fn5428(m, cq)
	a = m.M
	Fn5428(m, au)
	a = m.M
	Fn5594(m, bv, b+56, b+60, b+64)
	a = m.M
	Fn5593(m, bv, b+44, b+48, b+52)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jr = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jr {
		goto al
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = js
	if js != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
al:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	qc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qe = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn5585(m, bv, qc, qd, qe)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5484(m, bv, qf, qg, qh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	qi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	qj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aw = bv
	aQ = qi
	dQ = qj
	aR = cs
	aS = qk
am:
	jy = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = dQ
	if cv == 0 {
		goto A
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jz {
		goto A
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jA
	if jA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	if aS == 0 {
		goto B
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jB {
		goto B
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jC
	if jC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
B:
	bw = 0
	if aQ == bw {
		d = aw
		e = bw
		f = aR
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jD {
		d = aw
		e = bw
		f = aR
		goto a
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jE
	if jE != 0 {
		d = aw
		e = bw
		f = aR
		goto a
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	d = aw
	e = bw
	f = aR
	goto a
an:
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ps = m.G31
	if br == ps {
		goto ao
	}
	pt = m.G30
	if br == pt {
		goto ao
	}
	pu = m.G5
	if br != pu {
		goto b9
	}
ao:
	pv = m.G31
	jH = base.B2i32(br == pv)
	goto ah
ap:
	m3 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[43])))
	m4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(m4)+72))
	if fj == 0 {
		goto ch
	}
	m5 = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, ai, fi)
	a = m.M
	z = m5
ci:
	if z == 0 {
		goto V
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fk {
		goto aq
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fl
	if fl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m8 = m.G43
	if m7 == m8 {
		goto cj
	}
	fq = b + 4
	aH = 0
	a6 = z
	fr = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m9
	fs = 0
	na = Fn5445(m, a6, fq, fr, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = na
	if aH == fs {
		goto C
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ft {
		goto C
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fu
	if fu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
C:
	fv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fv {
		goto ar
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fw
	if fw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ar:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fx != 0 {
		goto cl
	}
	j = l1
	i = 0
	k = 295
	goto b
b5:
	mp = m.G5
	if aY != mp {
		goto cm
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mr
	ms = m.G25
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	aF = Fn5445(m, mt, b+4, -2147483647, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	Fn5428(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	eB = 326
	if aF == aE {
		d = l1
		e = aE
		f = eB
		goto a
	}
	bT = 0
	Fn5446(m, aF, bT, bT, bT)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eC {
		goto as
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eD
	if eD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	d = l1
	e = bT
	f = eB
	goto a
b6:
	ex = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[45])))
	cO = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[46])))
	ml = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, mk, cO, ml)
	a = m.M
	if aZ == 0 {
		goto cn
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ey {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ey + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	ai = aZ
	goto ap
cn:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto at
	}
	mm = m.G11
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_GivenExceptionMatches(m, ez, mn)
	a = m.M
	if mo != 0 {
		goto cp
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eA
	d = l1
	e = eA
	f = 295
	goto a
at:
	cP = Fn5459(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
	if cP != 0 {
		ai = cP
		goto ap
	}
	goto V
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
cm:
	mu = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[47])))
	mv = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(mv)+72))
	if eF == 0 {
		goto cq
	}
	mw = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, aY, eE)
	a = m.M
	ac = mw
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	cQ = 0
	cR = 329
	if ac == cQ {
		d = l1
		e = cQ
		f = cR
		goto a
	}
	eG = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[45])))
	cS = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[48])))
	mz = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, my, cS, mz)
	a = m.M
	if a0 == 0 {
		goto cs
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eH {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eH + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	ad = a0
cu:
	mD = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[49])))
	mE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if eL == 0 {
		goto cv
	}
	mF = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, ad, eK)
	a = m.M
	ae = mF
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	if ae != 0 {
		goto cx
	}
	j = l1
	i = 0
	k = 329
	goto b
cq:
	mx = m.Env.PyObject_GetAttr(m, aY, eE)
	a = m.M
	ac = mx
	goto cr
cs:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto au
	}
	mA = m.G11
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, eI, mB)
	a = m.M
	if mC != 0 {
		goto cy
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eJ
	d = l1
	e = eJ
	f = cR
	goto a
au:
	cT = Fn5459(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT
	if cT == 0 {
		d = l1
		e = cQ
		f = cR
		goto a
	}
	ad = cT
	goto cu
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cv:
	mG = m.Env.PyObject_GetAttr(m, ad, eK)
	a = m.M
	ae = mG
	goto cw
cx:
	eM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eM {
		goto av
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eN
	if eN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
av:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cU
	eO = Fn5621(m, ac, ae)
	a = m.M
	if !(cU <= eO) {
		d = l1
		e = cU
		f = 329
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eP {
		goto aw
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eQ
	if eQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ax:
	if eO != 0 {
		goto ay
	}
	mH = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[50])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	mI = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if eU == 0 {
		goto cz
	}
	mJ = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, cV, eT)
	a = m.M
	af = mJ
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	if af != 0 {
		goto cB
	}
	j = l1
	i = 0
	k = 330
	goto b
ay:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fa
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a2 = m.Env.PyObject_Repr(m, mV)
	a = m.M
	if a2 != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	d = l1
	e = fa
	f = 332
	goto a
cz:
	mK = m.Env.PyObject_GetAttr(m, cV, eT)
	a = m.M
	af = mK
	goto cA
cB:
	eV = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[45])))
	cW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[48])))
	mM = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, mL, cW, mM)
	a = m.M
	if a1 == 0 {
		goto cD
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eW {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eW + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	ag = a1
cF:
	mQ = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[51])))
	mR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if e0 == 0 {
		goto cG
	}
	mS = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, ag, eZ)
	a = m.M
	ah = mS
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	e1 = 330
	if ah == 0 {
		bH = e1
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e2 {
		goto az
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e3
	if e3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	e4 = Fn5621(m, af, ah)
	a = m.M
	if e4 < cY {
		d = l1
		e = cY
		f = e1
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e5 {
		goto aA
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e6
	if e6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e7 {
		goto aB
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e8
	if e8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aB:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e9
	if e4 == e9 {
		goto an
	}
	goto ay
cD:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto aC
	}
	mN = m.G11
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, eX, mO)
	a = m.M
	if mP != 0 {
		goto cI
	}
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	d = l1
	e = eY
	f = 330
	goto a
aC:
	cX = Fn5459(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	if cX != 0 {
		ag = cX
		goto cF
	}
	d = l1
	e = 0
	f = 330
	goto a
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cG:
	mT = m.Env.PyObject_GetAttr(m, ag, eZ)
	a = m.M
	ah = mT
	goto cH
cC:
	mW = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[52])))
	mX = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	mY = m.G17
	if mX != mY {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = a2
cK:
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[53])))
	a4 = m.Env.PyUnicode_Concat(m, m0, a3)
	a = m.M
	if a4 == 0 {
		goto aD
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fb {
		goto aE
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fc
	if fc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aE:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	m1 = m.G25
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	aG = Fn5445(m, m2, b+4, -2147483647, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	fd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fd {
		goto aF
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fe
	if fe != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aF:
	ff = 331
	if aG == 0 {
		d = l1
		e = a5
		f = ff
		goto a
	}
	bU = 0
	Fn5446(m, aG, bU, bU, bU)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fg {
		goto aG
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fh
	if fh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d = l1
	e = bU
	f = ff
	goto a
aD:
	d = l1
	e = 0
	f = 332
	goto a
cJ:
	cZ = Fn5588(m, a2, mW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cZ
	if cZ == 0 {
		goto aD
	}
	a3 = cZ
	goto cK
ch:
	m6 = m.Env.PyObject_GetAttr(m, ai, fi)
	a = m.M
	z = m6
	goto ci
cj:
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fm {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fm + 1
cL:
	fn = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fn {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = fn + 1
cM:
	fo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fo {
		goto aH
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fp
	if fp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aH:
	fq = b
	aH = c1
	a6 = c0
	fr = 2
	goto ck
cl:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fy {
		goto aI
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = fz
	if fz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aI:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fA
	fB = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[45])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[48])))
	nc = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, nb, c3, nc)
	a = m.M
	if a7 == fA {
		goto cN
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fC {
		A = a7
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fC + 1
	A = a7
aJ:
	ng = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[48])))
	nh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(nh)+72))
	if fG == 0 {
		goto cO
	}
	ni = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, A, fF)
	a = m.M
	r = ni
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	bV = 0
	L = 296
	if r == bV {
		bI = l1
		ab = A
		bJ = bV
		bK = L
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto aK
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	fJ = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[45])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[48])))
	nl = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, nk, c4, nl)
	a = m.M
	if a8 == 0 {
		goto cQ
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fK {
		B = a8
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fK + 1
	B = a8
aL:
	np = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[49])))
	nq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if fO == 0 {
		goto cR
	}
	nr = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, B, fN)
	a = m.M
	aj = nr
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	if aj == 0 {
		bI = l1
		ab = B
		bJ = bV
		bK = L
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fP {
		goto aM
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fQ
	if fQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aM:
	fR = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[45])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[48])))
	nu = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, nt, c5, nu)
	a = m.M
	if a9 == 0 {
		goto cT
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fS {
		C = a9
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fS + 1
	C = a9
aN:
	ny = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[51])))
	nz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if fW == 0 {
		goto cU
	}
	nA = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, C, fV)
	a = m.M
	aI = nA
cV:
	if aI == 0 {
		bI = l1
		ab = C
		bJ = bV
		bK = L
		goto g
	}
	fX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fX {
		goto aO
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fY
	if fY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aO:
	nC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nD = m.G43
	if nC == nD {
		goto cW
	}
	ba = r
	aJ = 0
	f3 = b + 4
	f4 = -2147483646
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	f5 = 0
	c7 = Fn5445(m, ba, f3, f4, f5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c7
	if aJ == f5 {
		goto D
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f6 {
		goto D
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f7
	if f7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	f8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f8 {
		goto aP
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f9
	if f9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	ga = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ga {
		goto aQ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gb
	if gb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aQ:
	gc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gc {
		goto aR
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gd
	if gd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aR:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	if c7 == c8 {
		d = l1
		e = c8
		f = L
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c7
	ge = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ge {
		goto aS
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = gf
	if gf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aS:
	da = 0
	nE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = Fn5628(m, nE, da, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	if g != 0 {
		goto cY
	}
	j = l1
	i = da
	k = 299
	goto b
cN:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cZ
	}
	nd = m.G11
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_GivenExceptionMatches(m, fD, ne)
	a = m.M
	if nf == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fE = Fn5459(m, c3)
	a = m.M
	if fE == 0 {
		goto W
	}
	A = fE
	goto aJ
cO:
	nj = m.Env.PyObject_GetAttr(m, A, fF)
	a = m.M
	r = nj
	goto cP
cQ:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto c0
	}
	nm = m.G11
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, fL, nn)
	a = m.M
	if no == 0 {
		bH = L
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fM = Fn5459(m, c4)
	a = m.M
	if fM == 0 {
		bH = L
		goto h
	}
	B = fM
	goto aL
cR:
	ns = m.Env.PyObject_GetAttr(m, B, fN)
	a = m.M
	aj = ns
	goto cS
cT:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto c1
	}
	nv = m.G11
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_GivenExceptionMatches(m, fT, nw)
	a = m.M
	if nx == 0 {
		bH = L
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fU = Fn5459(m, c5)
	a = m.M
	if fU == 0 {
		bH = L
		goto h
	}
	C = fU
	goto aN
cU:
	nB = m.Env.PyObject_GetAttr(m, C, fV)
	a = m.M
	aI = nB
	goto cV
cW:
	bW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fZ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fZ + 1
c2:
	f0 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < f0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = f0 + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	f1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f1 {
		goto aT
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f2
	if f2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aT:
	ba = bW
	aJ = c6
	f3 = b
	f4 = 3
	goto cX
cY:
	nF = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[54])))
	if g == gg {
		goto aU
	}
	gh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nG = m.G36
	if gh != nG {
		goto c4
	}
	nH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	db = (nH ^ -1) & 1
aV:
	if db == 0 {
		goto aU
	}
	nK = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[55])))
	if g != gk {
		goto c5
	}
	bX = 0
E:
	gt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gt {
		goto aW
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gu
	if gu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aW:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gv
	if bX == gv {
		goto F
	}
	gw = 4
	df = b + gw
	nY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dg = nY
c6:
	ak = *(*int32)(unsafe.Add(a, uint32(dg)))
	if ak == 0 {
		goto c7
	}
	nZ = m.G5
	if ak != nZ {
		goto c8
	}
c7:
	gx = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if gx != 0 {
		dg = gx
		goto c6
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dh
	gA = dh
c9:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gA
	gC = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[45])))
	dj = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[56])))
	n2 = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, n1, dj, n2)
	a = m.M
	if bd == gB {
		goto da
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gD {
		D = bd
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gD + 1
	D = bd
aX:
	n6 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[57])))
	n7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if gH == 0 {
		goto db
	}
	n8 = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, D, gG)
	a = m.M
	dk = n8
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk
	if dk == 0 {
		b6 = D
		goto aY
	}
	gI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gI {
		goto aZ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gJ
	if gJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	gK = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[45])))
	dl = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[46])))
	ob = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, oa, dl, ob)
	a = m.M
	if be == 0 {
		goto dd
	}
	gL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gL {
		E = be
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gL + 1
	E = be
a0:
	of = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[56])))
	og = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if gP == 0 {
		goto de
	}
	oh = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, E, gO)
	a = m.M
	F = oh
df:
	bY = 301
	if F == 0 {
		n = E
		o = bY
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gQ {
		goto a1
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gR
	if gR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a1:
	oj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ok = m.G43
	if oj == ok {
		goto dg
	}
	al = F
	N = 0
	bZ = df
	b0 = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	ol = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ol
	gW = 0
	O = Fn5445(m, al, bZ, b0, gW)
	a = m.M
	if N == gW {
		goto H
	}
	gX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gX {
		goto H
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gY
	if gY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	gZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gZ {
		goto a2
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g0
	if g0 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a2:
	if O == 0 {
		hG = bY
		goto a3
	}
	om = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[58])))
	on = *(*int32)(unsafe.Add(a, uint32(O)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if g2 == 0 {
		goto dh
	}
	oo = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, O, g1)
	a = m.M
	aK = oo
di:
	if aK == 0 {
		b6 = O
		goto aY
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g3 {
		goto a4
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g4
	if g4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a4:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oq = *(*int32)(unsafe.Add(a, uint32(am)+4))
	or = m.G43
	if oq == or {
		goto dj
	}
	os = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = am
	g9 = -2147483647
	dn = os
	ha = df
dk:
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	hb = 0
	s = Fn5445(m, bh, ha, g9, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	Fn5428(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hc {
		goto a5
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hd
	if hd != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a5:
	he = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < he {
		goto a6
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hf
	if hf != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a6:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	if s == do {
		n = do
		o = bY
		goto c
	}
	ot = m.G31
	if s == ot {
		goto a7
	}
	ou = m.G30
	if s == ou {
		goto a7
	}
	ov = m.G5
	if s != ov {
		goto dl
	}
a7:
	ow = m.G31
	hi = base.B2i32(s == ow)
dm:
	hj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hj {
		goto a8
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hk
	if hk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a8:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	if hi == bi {
		goto dn
	}
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hl
	dp = 302
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[46])))
	G = Fn5443(m, oy)
	a = m.M
	if G == hl {
		n = bi
		o = dp
		goto c
	}
	oz = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[59])))
	oA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if hn == 0 {
		goto do
	}
	oB = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, G, hm)
	a = m.M
	t = oB
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if t == 0 {
		goto dq
	}
	if 1073741823 < b3 {
		goto a9
	}
	ho = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ho
	if ho != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a9:
	oD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	oE = m.G43
	if oD == oE {
		goto dr
	}
	an = t
	bj = 0
	b4 = -2147483647
	b5 = df
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	oF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oF
	ht = 0
	bk = Fn5445(m, an, b5, b4, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	Fn5428(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hu {
		goto ba
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hv
	if hv != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ba:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dr
	if bk == dr {
		n = dr
		o = dp
		goto c
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hw {
		goto bb
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hx
	if hx != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
dn:
	oG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5428(m, oG)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5428(m, oH)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5428(m, oI)
	a = m.M
F:
	pm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dF = pm
ds:
	R = *(*int32)(unsafe.Add(a, uint32(dF)))
	if R == 0 {
		goto dt
	}
	pn = m.G5
	if R != pn {
		goto du
	}
dt:
	iq = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if iq != 0 {
		dF = iq
		goto ds
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	S = bq
	aq = bq
	ar = bq
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	as = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	it = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < it {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = it + 1
dw:
	pp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pp
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	cg = m.Env.PyObject_VectorcallMethod(m, pr, b, int32(-2147483646), int32(0))
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iu {
		goto bc
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iv
	if iv != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bc:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iw
	if cg == iw {
		goto ca
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ix {
		goto bd
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iy
	if iy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bd:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iz
	if ar == iz {
		goto J
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iA {
		goto J
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iB
	if iB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iC
	if aq == iC {
		goto K
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iD {
		goto K
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iE
	if iE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iF
	if S == iF {
		goto L
	}
	iG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iG {
		goto L
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iH
	if iH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto an
c:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 == 0 {
		goto M
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hJ {
		goto M
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hK
	if hK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
M:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hL
	if n == hL {
		goto N
	}
	hM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hM {
		goto N
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hN
	if hN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b8 == 0 {
		goto O
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hO {
		goto O
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hP
	if hP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
O:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hQ
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b9 == hQ {
		goto P
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hR {
		goto P
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hS
	if hS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
P:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hT
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oJ = m.G72
	if ds == hT {
		goto be
	}
	P = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	u = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if P != u {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	ca = ds
dy:
	h3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h3 {
		goto m
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h4
	if h4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
m:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5585(m, l1, pj, pk, pl)
	a = m.M
	goto F
n:
	n = 0
	o = 301
	goto c
aU:
	hH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hH {
		goto bf
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hI
	if hI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto F
c4:
	nI = m.G35
	if gh == nI {
		rZ = *(*float64)(unsafe.Add(a, uint32(g)+8))
		db = base.F64_ne(rZ, float64(0))
		goto aV
	}
	gi = 0
	nJ = m.Env.PyObject_RichCompare(m, g, gg, int32(3))
	a = m.M
	gj = Fn5573(m, nJ)
	a = m.M
	if gj < gi {
		lr = gi
		goto X
	}
	db = gj
	goto aV
c5:
	nL = m.G5
	if g == nL {
		bX = 1
		goto E
	}
	nM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nN = m.G17
	if nM != nN {
		goto dz
	}
	dc = 1
	nO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if nO != dc {
		de = dc
		goto bg
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dd = bb & 32
	gl = int32(uint32(bb)>>2) & 7
	if gl == 1 {
		goto dA
	}
	if gl != 2 {
		goto dB
	}
	if dd == 0 {
		goto dC
	}
	if bb&64 != 0 {
		goto dD
	}
	gm = 28
dE:
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(g+gm))))
	bc = nP
o:
	if bc != 0 {
		de = dc
		goto bg
	}
	de = 0
bg:
	bX = de
	goto E
dz:
	gr = 0
	nX = m.Env.PyObject_RichCompare(m, g, gk, int32(3))
	a = m.M
	gs = Fn5573(m, nX)
	a = m.M
	if gs < gr {
		lr = gr
		goto X
	}
	bX = gs
	goto E
dB:
	if dd == 0 {
		goto dF
	}
	if bb&64 != 0 {
		goto dG
	}
	gp = 28
dH:
	gq = g + gp
dI:
	nW = *(*int32)(unsafe.Add(a, uint32(gq)))
	bc = nW
	goto o
dC:
	nT = *(*int32)(unsafe.Add(a, uint32(g)+28))
	nU = int32(*(*uint16)(unsafe.Add(a, uint32(nT))))
	bc = nU
	goto o
dA:
	if dd == 0 {
		goto dJ
	}
	if bb&64 != 0 {
		goto dK
	}
	gn = 28
dL:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+gn))))
	bc = nQ
	goto o
dD:
	gm = 20
	goto dE
dJ:
	nR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(nR))))
	bc = nS
	goto o
dK:
	gn = 20
	goto dL
dF:
	nV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gq = nV
	goto dI
dG:
	gp = 20
	goto dH
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	gy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gy {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = gy + 1
dM:
	di = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = di
	gz = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gz {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gz + 1
dN:
	n0 = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	gA = n0
	goto c9
da:
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE == 0 {
		goto dO
	}
	n3 = m.G11
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_GivenExceptionMatches(m, gE, n4)
	a = m.M
	if n5 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	gF = Fn5459(m, dj)
	a = m.M
	if gF == 0 {
		goto n
	}
	D = gF
	goto aX
db:
	n9 = m.Env.PyObject_GetAttr(m, D, gG)
	a = m.M
	dk = n9
	goto dc
a3:
	n = 0
	o = hG
	goto c
bh:
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
	hG = hF
	goto a3
dq:
	if 1073741823 < b3 {
		n = bi
		o = dp
		goto c
	}
	hC = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hC
	hD = 302
	if hC != 0 {
		n = bi
		o = hD
		goto c
	}
	hE = G
	hF = hD
	goto bh
aY:
	hy = 0
	hz = *(*int32)(unsafe.Add(a, uint32(b6)))
	if hz <= 1073741823 {
		goto dP
	}
	n = hy
	o = 301
	goto c
dd:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto dQ
	}
	oc = m.G11
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = m.Env.PyErr_GivenExceptionMatches(m, gM, od)
	a = m.M
	if oe == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dQ:
	gN = Fn5459(m, dl)
	a = m.M
	if gN == 0 {
		goto n
	}
	E = gN
	goto a0
de:
	oi = m.Env.PyObject_GetAttr(m, E, gO)
	a = m.M
	F = oi
	goto df
dg:
	bf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gS {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gS + 1
dR:
	gT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gT {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gT + 1
dS:
	dm = 2
	gU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gU {
		al = bf
		N = bg
		bZ = b
		b0 = dm
		goto G
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gV
	if gV != 0 {
		al = bf
		N = bg
		bZ = b
		b0 = dm
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	al = bf
	N = bg
	bZ = b
	b0 = dm
	goto G
dh:
	op = m.Env.PyObject_GetAttr(m, O, g1)
	a = m.M
	aK = op
	goto di
dj:
	b1 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < g5 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = g5 + 1
dT:
	g6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < g6 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = g6 + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	g7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g7 {
		goto bi
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g8
	if g8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bi:
	bh = b2
	g9 = 2
	dn = b1
	ha = b
	goto dk
dl:
	hg = 0
	hh = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if hh < hg {
		n = hg
		o = bY
		goto c
	}
	hi = hh
	goto dm
do:
	oC = m.Env.PyObject_GetAttr(m, G, hm)
	a = m.M
	t = oC
	goto dp
dr:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hp {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hp + 1
dV:
	hq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hq {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hq + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	dq = 2
	hr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hr {
		an = aM
		bj = aL
		b4 = dq
		b5 = b
		goto I
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hs
	if hs != 0 {
		an = aM
		bj = aL
		b4 = dq
		b5 = b
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	an = aM
	bj = aL
	b4 = dq
	b5 = b
	goto I
dP:
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hA
	hB = 301
	if hA == 0 {
		hE = b6
		hF = hB
		goto bh
	}
	n = hy
	o = hB
	goto c
be:
	oS = m.G63
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = Fn5584(m, l1, oT)
	a = m.M
	if oU == 0 {
		dD = l1
		il = o
		goto dX
	}
	h5 = m.G1
	Fn5456(m, h5+31345, o, h5+939)
	a = m.M
	Fn5593(m, l1, b+88, b+84, b+80)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h6 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < h6 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = h6 + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dy
	h7 = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[61])))
	Q = Fn5443(m, oW)
	a = m.M
	if Q == h7 {
		dA = h7
		goto bj
	}
	oX = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[62])))
	oY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(oY)+72))
	if h9 == 0 {
		goto dZ
	}
	oZ = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, Q, h8)
	a = m.M
	H = oZ
d0:
	if H != 0 {
		goto d1
	}
	dA = Q
bj:
	bp = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dB
	Fn5428(m, dB)
	a = m.M
	Fn5428(m, dB)
	a = m.M
	Fn5428(m, dA)
	a = m.M
	Fn5594(m, bp, b+52, b+48, b+44)
	a = m.M
	Fn5593(m, bp, b+64, b+60, b+56)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ij {
		goto bk
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = ik
	if ik != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bk:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5585(m, bp, o7, o8, o9)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	pb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5484(m, bp, pa, pb, pc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	dD = bp
	il = 307
dX:
	pd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5585(m, dD, pd, pe, pf)
	a = m.M
	d = dD
	e = 0
	f = il
	goto a
dx:
	oK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(oK)+84))
	if hU&67108864 == 0 {
		goto d2
	}
	oL = Fn5582(m, P, u)
	a = m.M
	dx = oL
bl:
	if dx == 0 {
		goto be
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h2
	if h1 == h2 {
		goto m
	}
	ca = h1
	goto dy
d2:
	oM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+84))
	if -1 < oN {
		goto p
	}
	if -1 < hU {
		goto p
	}
	oO = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if oO&1073741824 == 0 {
		goto p
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if oP&64 == 0 {
		goto p
	}
	hV = 1
	if P == u {
		bl = hV
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if dt == 0 {
		goto d3
	}
	hW = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if 1 <= hW {
		goto d4
	}
	h0 = 0
d5:
	dx = h0
	goto bl
p:
	oR = m.Env.PyErr_GivenExceptionMatches(m, P, u)
	a = m.M
	dx = oR
	goto bl
j:
	h0 = bl
	goto d5
d3:
	dw = P
d6:
	if dw == 0 {
		goto d7
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dw)+128))
	if hZ != u {
		dw = hZ
		goto d6
	}
	bl = hV
	goto j
d4:
	du = dt + 16
	dv = hW + -1
d8:
	hX = *(*int32)(unsafe.Add(a, uint32(du)))
	hY = base.B2i32(hX == u)
	if hX == u {
		bl = hY
		goto j
	}
	if dv != 0 {
		du = du + 4
		dv = dv + -1
		goto d8
	}
	bl = hY
	goto j
d7:
	oQ = m.G14
	bl = base.B2i32(u == oQ)
	goto j
d9:
	im = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < im {
		goto bm
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = in
	if in != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bm:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	io = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < io {
		goto bn
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = ip
	if ip != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bn:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ce
	pg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5428(m, pg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	ph = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn5428(m, ph)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	pi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn5428(m, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ce
	goto m
dZ:
	o0 = m.Env.PyObject_GetAttr(m, Q, h8)
	a = m.M
	H = o0
	goto d0
d1:
	ia = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ia {
		goto bo
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ib
	if ib != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bo:
	o1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	o2 = m.G43
	if o1 == o2 {
		goto ea
	}
	bo = 0
	ao = H
	cb = -2147483645
	cc = b | gw
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o4
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o6
	cd = Fn5445(m, ao, cc, cb, 0)
	a = m.M
	Fn5428(m, bo)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ih {
		goto bp
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ii
	if ii != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bp:
	if cd != 0 {
		goto d9
	}
	dA = 0
	goto bj
ea:
	bm = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ic {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ic + 1
eb:
	id = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < id {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = id + 1
ec:
	dz = 4
	ie = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ie {
		bo = bn
		ao = bm
		cb = dz
		cc = b
		goto Q
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ig
	if ig != 0 {
		bo = bn
		ao = bm
		cb = dz
		cc = b
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bo = bn
	ao = bm
	cb = dz
	cc = b
	goto Q
du:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	ir = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ir {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ir + 1
ed:
	cf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	is = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < is {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = is + 1
ee:
	po = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	S = po
	aq = R
	ar = cf
	goto dv
aj:
	jt = m.G1
	Fn5456(m, jt+31345, 311, jt+939)
	a = m.M
	Fn5593(m, l1, b+88, b+84, b+80)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ju = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ju {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ju + 1
ef:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jv
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[42])))
	cu = m.Env.PyObject_VectorcallMethod(m, qm, b, int32(-2147483647), jv)
	a = m.M
	Fn5428(m, ct)
	a = m.M
	if cu != 0 {
		goto eg
	}
	aw = l1
	aQ = S
	dQ = aq
	aR = 322
	aS = ar
	goto am
cc:
	pz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+84))
	if -1 < pA {
		goto q
	}
	if -1 < iL {
		goto q
	}
	pB = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if pB&1073741824 == 0 {
		goto q
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if pC&64 == 0 {
		goto q
	}
	iM = 1
	if T == v {
		bs = iM
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(T)+172))
	if dG == 0 {
		goto eh
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	if 1 <= iN {
		goto ei
	}
	iR = 0
ej:
	dK = iR
	goto ak
q:
	pE = m.Env.PyErr_GivenExceptionMatches(m, T, v)
	a = m.M
	dK = pE
	goto ak
k:
	iR = bs
	goto ej
eh:
	dJ = T
ek:
	if dJ == 0 {
		goto el
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(dJ)+128))
	if iQ != v {
		dJ = iQ
		goto ek
	}
	bs = iM
	goto k
ei:
	dH = dG + 16
	dI = iN + -1
em:
	iO = *(*int32)(unsafe.Add(a, uint32(dH)))
	iP = base.B2i32(iO == v)
	if iO == v {
		bs = iP
		goto k
	}
	if dI != 0 {
		dH = dH + 4
		dI = dI + -1
		goto em
	}
	bs = iP
	goto k
el:
	pD = m.G14
	bs = base.B2i32(v == pD)
	goto k
cf:
	iW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iW {
		goto bq
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iX
	if iX != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bq:
	pH = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[64])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pI = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if iZ == 0 {
		goto en
	}
	pJ = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, dL, iY)
	a = m.M
	I = pJ
eo:
	cm = 314
	if I != 0 {
		goto ep
	}
	p = 0
	q = cm
	goto d
en:
	pK = m.Env.PyObject_GetAttr(m, dL, iY)
	a = m.M
	I = pK
	goto eo
ep:
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[64])))
	U = Fn5443(m, pM)
	a = m.M
	if U == 0 {
		p = I
		q = cm
		goto d
	}
	pN = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[65])))
	pO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if i1 == 0 {
		goto eq
	}
	pP = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, U, i0)
	a = m.M
	at = pP
er:
	if at != 0 {
		goto es
	}
	cp = I
	cq = U
	cr = 0
	cs = cm
	goto z
eq:
	pQ = m.Env.PyObject_GetAttr(m, U, i0)
	a = m.M
	at = pQ
	goto er
es:
	i2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i2 {
		goto br
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i3
	if i3 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
br:
	i4 = 0
	i5 = Fn5595(m, I, at)
	a = m.M
	if i5 < i4 {
		cp = I
		cq = i4
		cr = at
		cs = cm
		goto z
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < i6 {
		goto bs
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i7
	if i7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bs:
	i8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i8 {
		goto bt
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i9
	if i9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bt:
	if i5 == 0 {
		goto et
	}
	pR = m.G1
	aN = 0
	dM = 317
	pS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cn = m.Env.PyObject_Repr(m, pS)
	a = m.M
	if cn == aN {
		p = aN
		q = dM
		goto d
	}
	pT = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[52])))
	pU = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	pV = m.G17
	if pU == pV {
		V = cn
		goto eu
	}
	ja = Fn5588(m, cn, pT)
	a = m.M
	if ja == 0 {
		p = aN
		q = dM
		goto d
	}
	V = ja
eu:
	jb = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = pW
	pX = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	pY = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(V)+16))
	jd = Fn5589(m, b, pY+26, jc<<25>>31+int32(uint32(jc)>>2)&7)
	a = m.M
	if jd == 0 {
		jo = aN
		jp = V
		jq = dM
		goto cg
	}
	je = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < je {
		goto bu
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jf
	if jf != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jd
	aO = 318
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[64])))
	W = Fn5443(m, p0)
	a = m.M
	if W == 0 {
		p = aN
		q = aO
		goto d
	}
	p1 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[65])))
	p2 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if jh == 0 {
		goto ev
	}
	p3 = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, W, jg)
	a = m.M
	aP = p3
ew:
	if aP != 0 {
		goto ex
	}
	cp = aN
	cq = W
	cr = 0
	cs = aO
	goto z
et:
	p9 = m.Env.PyThreadState_Get(m)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	qb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5484(m, p9, qa, cj, qb)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = co
	p = co
	q = 320
	goto d
ev:
	p4 = m.Env.PyObject_GetAttr(m, W, jg)
	a = m.M
	aP = p4
	goto ew
ex:
	ji = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ji {
		goto bv
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jj
	if jj != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bv:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dN
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	p6 = m.G63
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	bt = Fn5445(m, p7, b+36, -2147483646, dN)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jk {
		goto bw
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jl
	if jl != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bw:
	if bt == 0 {
		p = dN
		q = aO
		goto d
	}
	bu = 0
	p8 = m.G5
	Fn5446(m, bt, bu, bu, p8)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jm {
		p = bu
		q = aO
		goto d
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jn
	if jn != 0 {
		p = bu
		q = aO
		goto d
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	p = bu
	q = aO
	goto d
eg:
	jw = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jw {
		goto bx
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jx
	if jx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bx:
	qn = m.Env.PyThreadState_Get(m)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	qq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn5484(m, qn, qo, qp, qq)
	a = m.M
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dP
	aw = l1
	aQ = S
	dQ = aq
	aR = 323
	aS = ar
	goto am
e:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	kt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kt {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = kt + 1
ey:
	rl = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rl
	rm = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	ku = 0
	bB = m.Env.PyObject_VectorcallMethod(m, rn, b, int32(-2147483646), ku)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	kv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kv {
		goto by
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kw
	if kw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if bB != 0 {
		goto ez
	}
	d = l1
	e = ku
	f = 343
	goto a
b8:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dS
	jL = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jL {
		goto bz
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = jM
	if jM != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bz:
	cw = 0
	qt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = Fn5628(m, qt, cw, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dU = 337
	if h == cw {
		d = l1
		e = cw
		f = dU
		goto a
	}
	qu = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[54])))
	if h == jN {
		goto bA
	}
	jO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qv = m.G36
	if jO != qv {
		goto eA
	}
	qw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dV = (qw ^ -1) & 1
bB:
	if dV == 0 {
		goto bA
	}
	qz = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[55])))
	if h != jR {
		goto eB
	}
	cx = 0
R:
	j1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j1 {
		goto bC
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = j2
	if j2 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bC:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy
	if cx == cy {
		goto e
	}
	Fn5583(m, l1, b+76, b+72, b+68)
	a = m.M
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[46])))
	X = Fn5443(m, qO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	if X == 0 {
		aU = cy
		goto l
	}
	qP = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[56])))
	qQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if j4 == 0 {
		goto eC
	}
	qR = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, X, j3)
	a = m.M
	w = qR
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	if w == 0 {
		aU = cy
		goto l
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j5 {
		goto bD
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = j6
	if j6 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	qT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	qU = m.G43
	if qT == qU {
		goto eE
	}
	d0 = 0
	bz = w
	kb = b + 4
	kc = -2147483647
eF:
	*(*int32)(unsafe.Add(a, uint32(b))) = d0
	qV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qV
	kd = Fn5445(m, bz, kb, kc, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kd
	Fn5428(m, d0)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ke {
		J = kd
		goto eG
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kf
	if kf != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
eH:
	qW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = qW
eG:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cA
	if J == cA {
		aU = cA
		goto l
	}
	qX = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[69])))
	qY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(qY)+72))
	if kh == 0 {
		goto eI
	}
	qZ = m.T0[kh].(func(*base.Module, int32, int32) int32)(m, J, kg)
	a = m.M
	ax = qZ
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	if ax != 0 {
		goto eK
	}
	aU = J
l:
	ra = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5428(m, ra)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	Fn5428(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	rb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn5428(m, rb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	rc = m.G72
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = Fn5584(m, l1, rd)
	a = m.M
	if re == bA {
		goto eL
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	kq = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = kq
	if cC == kq {
		goto S
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kr {
		goto S
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ks
	if ks != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
S:
	rf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	rg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5585(m, l1, rf, rg, rh)
	a = m.M
	goto e
bA:
	jZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jZ {
		goto e
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = j0
	if j0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto e
eA:
	qx = m.G35
	if jO == qx {
		r0 = *(*float64)(unsafe.Add(a, uint32(h)+8))
		dV = base.F64_ne(r0, float64(0))
		goto bB
	}
	jP = 0
	qy = m.Env.PyObject_RichCompare(m, h, jN, int32(3))
	a = m.M
	jQ = Fn5573(m, qy)
	a = m.M
	if jQ < jP {
		d = l1
		e = jP
		f = dU
		goto a
	}
	dV = jQ
	goto bB
eB:
	qA = m.G5
	if h == qA {
		cx = 1
		goto R
	}
	qB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qC = m.G17
	if qB != qC {
		goto eM
	}
	dW = 1
	qD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if qD != dW {
		dY = dW
		goto bE
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dX = bx & 32
	jS = int32(uint32(bx)>>2) & 7
	if jS == 1 {
		goto eN
	}
	if jS != 2 {
		goto eO
	}
	if dX == 0 {
		goto eP
	}
	if bx&64 != 0 {
		goto eQ
	}
	jT = 28
eR:
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(h+jT))))
	by = qE
r:
	if by != 0 {
		dY = dW
		goto bE
	}
	dY = 0
bE:
	cx = dY
	goto R
eM:
	jX = 0
	qM = m.Env.PyObject_RichCompare(m, h, jR, int32(3))
	a = m.M
	jY = Fn5573(m, qM)
	a = m.M
	if jX <= jY {
		cx = jY
		goto R
	}
	d = l1
	e = jX
	f = dU
	goto a
eO:
	if dX == 0 {
		goto eS
	}
	if bx&64 != 0 {
		goto eT
	}
	jV = 28
eU:
	jW = h + jV
eV:
	qL = *(*int32)(unsafe.Add(a, uint32(jW)))
	by = qL
	goto r
eP:
	qI = *(*int32)(unsafe.Add(a, uint32(h)+28))
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(qI))))
	by = qJ
	goto r
eN:
	if dX == 0 {
		goto eW
	}
	if bx&64 != 0 {
		goto eX
	}
	jU = 28
eY:
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(h+jU))))
	by = qF
	goto r
eQ:
	jT = 20
	goto eR
eW:
	qG = *(*int32)(unsafe.Add(a, uint32(h)+28))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(qG))))
	by = qH
	goto r
eX:
	jU = 20
	goto eY
eS:
	qK = *(*int32)(unsafe.Add(a, uint32(h)+28))
	jW = qK
	goto eV
eT:
	jV = 20
	goto eU
eC:
	qS = m.Env.PyObject_GetAttr(m, X, j3)
	a = m.M
	w = qS
	goto eD
eE:
	cz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < j7 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = j7 + 1
eZ:
	j8 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < j8 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = j8 + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cz
	j9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j9 {
		goto bF
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ka
	if ka != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bF:
	d0 = dZ
	bz = cz
	kb = b
	kc = 2
	goto eF
eI:
	q0 = m.Env.PyObject_GetAttr(m, J, kg)
	a = m.M
	ax = q0
	goto eJ
eK:
	ki = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ki {
		goto bG
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kj
	if kj != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bG:
	q1 = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[70])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	q2 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(q2)+72))
	if kl == 0 {
		goto e1
	}
	q3 = m.T0[kl].(func(*base.Module, int32, int32) int32)(m, d1, kk)
	a = m.M
	Y = q3
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	if Y == 0 {
		aU = cA
		goto l
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	q6 = m.Env.PyObject_SetItem(m, Y, q5, ax)
	a = m.M
	if 0 <= q6 {
		goto e3
	}
	aU = Y
	goto l
e1:
	q4 = m.Env.PyObject_GetAttr(m, d1, kk)
	a = m.M
	Y = q4
	goto e2
e3:
	km = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < km {
		goto bH
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kn
	if kn != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ko = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ko {
		goto bI
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kp
	if kp != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bI:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5428(m, q7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5428(m, q8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5428(m, q9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	goto e
eL:
	ri = *(*int32)(unsafe.Add(a, uint32(b)+76))
	rj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5585(m, l1, ri, rj, rk)
	a = m.M
	d = l1
	e = bA
	f = 339
	goto a
ez:
	kx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kx {
		goto bJ
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ky
	if ky != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bJ:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2
	kz = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[45])))
	d3 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[71])))
	rp = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, ro, d3, rp)
	a = m.M
	if bC == d2 {
		goto e4
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kA {
		K = bC
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = kA + 1
	K = bC
bK:
	rt = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[72])))
	ru = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(ru)+72))
	if kE == 0 {
		goto e5
	}
	rv = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, K, kD)
	a = m.M
	x = rv
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	if x != 0 {
		goto e7
	}
	j = l1
	i = K
	k = 344
	goto b
e4:
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto e8
	}
	rq = m.G11
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = m.Env.PyErr_GivenExceptionMatches(m, kB, rr)
	a = m.M
	if rs == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	kC = Fn5459(m, d3)
	a = m.M
	if kC == 0 {
		goto x
	}
	K = kC
	goto bK
e5:
	rw = m.Env.PyObject_GetAttr(m, K, kD)
	a = m.M
	x = rw
	goto e6
e7:
	kF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kF {
		goto bL
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kG
	if kG != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bL:
	aV = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aV == 0 {
		goto x
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kH = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < kH {
		kI = d4
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = kH + 1
	rx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kI = rx
e9:
	ry = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(ry))) = kI
	rz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	rA = m.G43
	if rz == rA {
		goto fa
	}
	kN = 0
	bD = x
	kO = b | 4
	kP = -2147483641
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	rB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rB
	rC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rC
	*(*int32)(unsafe.Add(a, uint32(b))) = kN
	rD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rD
	rE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rE
	r1 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r1
	kQ = 0
	d5 = Fn5445(m, bD, kO, kP, kQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	cF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cF == kQ {
		goto T
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kR {
		goto T
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kS
	if kS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	kT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kT {
		goto bM
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kU
	if kU != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bM:
	kV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kV {
		goto bN
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kW
	if kW != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bN:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kX
	if d5 != 0 {
		goto fc
	}
	j = l1
	i = kX
	k = 344
	goto b
fa:
	cD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kJ {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kJ + 1
fd:
	kK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kK {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = kK + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cE
	kL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kL {
		goto bO
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kM
	if kM != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bO:
	kN = cD
	bD = cE
	kO = b
	kP = 8
	goto fb
fc:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	rF = m.G31
	if bE == rF {
		goto bP
	}
	rG = m.G30
	if bE == rG {
		goto bP
	}
	rH = m.G5
	if bE != rH {
		goto ff
	}
bP:
	rI = m.G31
	k0 = base.B2i32(bE == rI)
fg:
	if k0 != 0 {
		goto fh
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aa = rJ
	goto i
ff:
	kY = 0
	kZ = m.Env.PyObject_IsTrue(m, bE)
	a = m.M
	if kY <= kZ {
		k0 = kZ
		goto fg
	}
	d = l1
	e = kY
	f = 347
	goto a
fh:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < k1 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = k1 + 1
fi:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[73])))
	bF = m.Env.PyObject_VectorcallMethod(m, rL, b, int32(-2147483647), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	Fn5428(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	if bF == 0 {
		j = l1
		i = cH
		k = 348
		goto b
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < k2 {
		goto bQ
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = k3
	if k3 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bQ:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d6
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[74])))
	Z = Fn5443(m, rN)
	a = m.M
	if Z == 0 {
		j = l1
		i = d6
		k = 351
		goto b
	}
	rO = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[75])))
	rP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(rP)+72))
	if k5 == 0 {
		goto fj
	}
	rQ = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, Z, k4)
	a = m.M
	y = rQ
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	d7 = 351
	if y == 0 {
		d = l1
		e = Z
		f = d7
		goto a
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < k6 {
		goto bR
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = k7
	if k7 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bR:
	rS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rT = m.G43
	if rS == rT {
		goto fl
	}
	lc = b + 4
	bG = y
	d8 = 0
	ld = -2147483647
fm:
	*(*int32)(unsafe.Add(a, uint32(b))) = d8
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rV
	le = 0
	aW = Fn5445(m, bG, lc, ld, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn5428(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lf {
		goto bS
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = lg
	if lg != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bS:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d9
	if aW == d9 {
		d = l1
		e = d9
		f = d7
		goto a
	}
	lh = Fn5611(m, l0, aW, b+92)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < li {
		goto bT
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lj
	if lj != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bT:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lk
	if lh == 1 {
		goto bY
	}
	if lh != 0 {
		bI = l1
		ab = 0
		bJ = lk
		bK = d7
		goto g
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ll = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ll {
		aa = ea
		goto i
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = lm
	if lm != 0 {
		aa = ea
		goto i
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	aa = ea
	goto i
fj:
	rR = m.Env.PyObject_GetAttr(m, Z, k4)
	a = m.M
	y = rR
	goto fk
fl:
	cI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < k8 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = k8 + 1
fn:
	k9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < k9 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = k9 + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	la = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < la {
		goto bU
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lb
	if lb != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bU:
	lc = b
	bG = cJ
	d8 = cI
	ld = 2
	goto fm
}
func Fn5820(m *base.Module) int32 {
	a := m.M
	var H, l4, b, l5, l6, c, b4, l7, l8, e, l9, eq, ma, er, mb, mc int32
	var aC, F, es, et, cU, md, cV, eu, ev, me, mf, mg, mh, mi, mj, mk int32
	var ml, mm, mn, mo, a3, mp, aD, cW, ew, ex, mq, mr, ms, ey, i, ez int32
	var eA, cX, ag, mt, cY, ah, mu, eB, a4, eC, b5, eD, mv, a5, a6, I int32
	var eE, mw, eF, mx, eG, my, mz, ai, eH, eI, eJ, mA, mB, mC, mD, mE int32
	var mF, mG, aM, eK, eL, eM, eN, mH, mI, B, eO, eP, eQ, eR, eS, mJ int32
	var mK, eT, eU, b6, eV, mL, eW, b7, eX, eY, a7, mM, mN, mO, mP, eZ int32
	var e0, mQ, mR, mS, a8, e1, a9, e2, ba, bb, e3, J, e4, e5, cZ, mT int32
	var c0, aN, bc, e6, e7, e8, mU, e9, fa, mV, mW, mX, mY, mZ, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, bd, aj, ak, b8, fk, fl, fm, fn, fo int32
	var fp, fq, fr, aO, fs, ft, fu, b9, fv, fw, ca, fx, fy, cb, fz, fA int32
	var al, c1, fB, aP, fC, aQ, fD, T, x, m0, fE, m1, fF, m2, m3, z int32
	var m4, m5, m6, m7, fG, m8, fH, c2, fI, fJ, c3, fK, m9, fL, c4, fM int32
	var na, be, fN, c5, c6, fO, nb, fP, c7, aR, nc, nd, ne, cc, c8, fQ int32
	var c9, fR, nf, fS, da, fT, ng, fU, bf, db, nh, cd, fV, fW, fX, ni int32
	var nj, ce, fY, fZ, f0, f1, f2, f3, dc, f4, K, f5, nk, f6, nl, f7 int32
	var nm, nn, U, f8, no, f9, np, ga, nq, nr, gb, gc, gd, dd, ns, nt int32
	var bg, ge, gf, de, nu, nv, bh, gg, gh, gi, gj, nw, nx, gk, bi, gl int32
	var gm, gn, gp, gq, gr, cf, gs, gt, gu, gv, gw, cg, gx, gy, gz, ch int32
	var ny, gA, ci, gB, gC, gD, gE, gF, gG, gH, bj, bk, am, bl, bm, cj int32
	var gI, gJ, gK, gL, gM, gN, V, df, nz, gO, gP, gQ, dg, gR, bn, gS int32
	var dh, gT, gU, aS, bo, gV, gW, gX, ck, gY, gZ, g0, g1, g2, g3, aT int32
	var cl, cm, nA, nB, cn, g4, g5, g6, g7, g8, g9, co, di, ha, cp, nC int32
	var cq, hb, hc, hd, he, hf, hg, hh, an, hi, hj, g, h, hk, nD, dj int32
	var nE, bp, hl, hm, nF, nG, nH, hn, dk, ho, aU, bq, hp, hq, nI, nJ int32
	var nK, aV, hr, nL, nM, hs, ht, hu, dl, hv, nN, hw, dm, cr, hx, d int32
	var D, aE, E, ao, nO, nP, hy, nQ, dn, hz, do, hA, dp, hB, cs, dq int32
	var hC, nR, nS, nT, hD, hE, hF, hG, nU, nV, nW, ct, nX, nY, nZ, n0 int32
	var hH, hI, hJ, A, hK, hL, n1, hM, n2, n3, n4, n5, br, dr, hN, hO int32
	var n6, hP, n7, n8, n9, oa, ob, hQ, oc, hR, od, bs, hS, oe, hT, bt int32
	var hU, hV, ds, hW, aW, ap, dt, of, hX, cu, du, og, oh, oi, hY, hZ int32
	var oj, ok, P, cv, h0, h1, h2, ol, h3, h4, aF, om, h5, h6, on, oo int32
	var h7, G, h8, op, h9, ia, aG, ib, ic, id, cw, oq, aH, ie, or, cx int32
	var cy, ig, ih, ii, ij, aX, bu, ik, il, im, bv, in, io, ip, iq, ir int32
	var is, it, cz, iu, iv, os, iw, ot, ix, ou, ov, Q, iy, ow, iz, ox int32
	var iA, oy, oz, aI, iB, iC, oA, oB, dv, dw, iD, iE, dx, dy, iF, iG int32
	var cA, cB, iH, cC, bw, iI, iJ, iK, iL, oC, dz, iM, oD, oE, oF, oG int32
	var iN, dA, dB, dC, aY, W, iO, iP, iQ, iR, iS, oH, oI, oJ, oK, iT int32
	var iU, cD, oL, oM, oN, oO, oP, bx, iV, iW, iX, iY, iZ, oQ, dD, i0 int32
	var i1, oR, dE, oS, oT, oU, i2, i3, oV, oW, dF, i4, i5, oX, i6, oY int32
	var i7, oZ, o0, L, dG, i8, i9, o1, o2, R, ja, dH, jb, jc, jd, dI int32
	var o3, o4, o5, o6, je, jf, jg, jh, ji, by, o7, o8, aq, jj, o9, jk int32
	var pa, jl, pb, pc, X, dJ, pd, jm, pe, jn, pf, pg, N, jo, jp, jq int32
	var jr, ph, pi, bz, js, dK, jt, ju, jv, dL, jw, dM, pj, pk, dN, pl int32
	var jx, pm, jy, pn, po, Y, jz, pp, jA, pq, jB, pr, ps, cE, jC, jD int32
	var dO, aZ, bA, bB, jE, pt, jF, pu, jG, pv, pw, Z, jH, dP, px, jI int32
	var py, jJ, pz, pA, aJ, jK, jL, pB, pC, dQ, dR, jM, jN, dS, dT, jO int32
	var jP, cF, cG, bC, cH, bD, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int32
	var cI, pD, pE, pF, dU, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka int32
	var C, kb, kc, pG, pH, kd, ke, dV, kf, pI, kg, dW, kh, ki, bE, pJ int32
	var pK, pL, pM, dX, kj, kk, kl, pN, pO, pP, dY, km, dZ, kn, ko, kp int32
	var pQ, O, cJ, d0, kq, kr, d1, pR, d2, cK, ks, kt, ku, kv, d3, pS int32
	var kw, kx, pT, pU, pV, ky, pW, pX, kz, kA, f, kB, kC, kD, aK, kE int32
	var kF, pY, bF, pZ, p0, d4, p1, p2, p3, p4, kG, aa, p5, p6, p7, p8 int32
	var p9, d5, kH, kI, kJ, kK, kL, qa, d6, qb, bG, kM, kN, qc, qd, qe int32
	var kO, d7, kP, kQ, kR, a0, qf, bH, qg, qh, d8, qi, qj, qk, ql, kS int32
	var ab, qm, qn, qo, qp, qq, d9, kT, kU, kV, kW, kX, qr, ea, qs, bI int32
	var kY, kZ, qt, qu, qv, k0, eb, cL, cM, ec, k1, k2, k3, a1, qw, bJ int32
	var qx, qy, ed, qz, qA, qB, qC, k4, ac, qD, qE, qF, qG, qH, ee, k5 int32
	var k6, k7, k8, k9, qI, ef, qJ, bK, la, lb, qK, qL, qM, lc, eg, cN int32
	var cO, eh, ld, le, lf, aL, qN, bL, qO, lg, ei, qP, qQ, qR, qS, lh int32
	var ad, qT, qU, qV, qW, li, lj, qX, ej, lk, ll, lm, ln, a2, ek, qY int32
	var qZ, bM, el, lo, lp, q0, lq, q1, em, lr, ls, ae, lt, bN, bO, bP int32
	var en, j, k, eo, bQ, af, lu, S, l, y, n, o, p, q, r, s int32
	var t, u, v, w, cP, lv, lw, cQ, lx, ly, cR, lz, lA, cS, lB, lC int32
	var cT, lD, lE, lF, ep, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, lG, lH, ar, as, b3, at, au, av, aw, ax, ay, az, aA, aB, lI int32
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l0, l1, l2, l3 int32
	_, _, _, _, _, _, _, _, _, _, _ = mE, mP, mS, mX, nj, nB, nK, nW, pM, pP, pV
	H = 0
	l4 = m.G0
	b = l4 - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = H
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[76])))
	c = Fn5715(m, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	if c == H {
		lu = H
		goto aD
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b4
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[77])))
	e = Fn5715(m, l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	if e == b4 {
		lu = b4
		goto aD
	}
	l9 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[78])))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if er == 0 {
		goto cb
	}
	mb = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	aC = mb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aC
	if aC == 0 {
		goto i
	}
	F = Fn5821(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = F
	if F == 0 {
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < es {
		goto aE
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = et
	if et != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	cU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	md = m.G17
	if cU != md {
		goto cd
	}
	cV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cV {
		ev = cV
		goto ce
	}
	eu = cV + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = eu
	ev = eu
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = F
	aD = F
	cW = ev
cf:
	if 1073741823 < cW {
		goto aF
	}
	ew = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ew
	if ew != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	ex = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mr
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	ms = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	i = Fn5791(m, b+184, 3, ms+127, ey<<25>>31+int32(uint32(ey)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i
	if i == 0 {
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ez {
		goto aG
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eA
	if eA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aG:
	cX = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	cY = mt
cg:
	ah = *(*int32)(unsafe.Add(a, uint32(cY)))
	if ah == 0 {
		goto ch
	}
	mu = m.G5
	if ah != mu {
		goto ci
	}
ch:
	eB = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if eB != 0 {
		cY = eB
		goto cg
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	a5 = a4
	a6 = a4
	I = a4
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eE + 1
ck:
	mw = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[78])))
	mx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if eG == 0 {
		goto cl
	}
	my = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, c, eF)
	a = m.M
	ai = my
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ai
	if ai == 0 {
		aO = e
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+56))
	if eI == 0 {
		goto cn
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if eJ != 0 {
		goto co
	}
cn:
	mA = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mA
	mB = m.G1
	mC = m.G10
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_Format(m, mD, mB+67404, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aO = e
w:
	fs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fs {
		goto c
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ft
	if ft != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
c:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fu
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b9 == fu {
		goto j
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fv {
		goto j
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = fw
	if fw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
j:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ca == 0 {
		goto x
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fx {
		goto x
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = fy
	if fy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
x:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cb == 0 {
		goto y
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fz {
		goto y
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = fA
	if fA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
y:
	al = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = al
	if al != 0 {
		goto cp
	}
	fB = 0
	T = fB
	x = fB
z:
	m0 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[81])))
	m1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(m1)+72))
	if fF == 0 {
		goto cq
	}
	m2 = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, e, fE)
	a = m.M
	z = m2
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = z
	if z != 0 {
		goto cs
	}
	di = 472
aH:
	ha = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	cp = *(*int32)(unsafe.Add(a, uint32(ha)))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(ha))) = nC
	cq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cp == 0 {
		goto A
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hb {
		goto A
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hc
	if hc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
A:
	if cq == 0 {
		goto B
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hd {
		goto B
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = he
	if he != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
B:
	hf = 0
	if I == hf {
		goto C
	}
	hg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hg {
		goto C
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hh
	if hh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	an = 0
	l = hf
	y = di
	n = e
	o = an
	p = i
	q = an
	r = an
	s = an
	t = an
	u = an
	v = an
	w = an
b:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cP == 0 {
		goto D
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lv {
		goto D
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lw
	if lw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cQ == 0 {
		goto E
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lx {
		goto E
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ly
	if ly != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
E:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cR == 0 {
		goto F
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lz {
		goto F
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lA
	if lA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
F:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cS == 0 {
		goto G
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lB {
		goto G
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = lC
	if lC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
G:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cT == 0 {
		goto H
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lD {
		goto H
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lE
	if lE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
H:
	lF = m.G1
	Fn5725(m, lF+43264, y, lF+2436)
	a = m.M
	ep = 0
	if c == ep {
		ar = l
		as = n
		b3 = ep
		at = o
		au = p
		av = q
		aw = r
		ax = s
		ay = t
		az = u
		aA = v
		aB = w
		goto k
	}
	bR = l
	bS = n
	bT = ep
	bU = o
	bV = p
	bW = q
	bX = r
	bY = s
	bZ = t
	b0 = u
	b1 = v
	b2 = w
aI:
	lG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lG {
		ar = bR
		as = bS
		b3 = bT
		at = bU
		au = bV
		av = bW
		aw = bX
		ax = bY
		ay = bZ
		az = b0
		aA = b1
		aB = b2
		goto k
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lH
	if lH != 0 {
		ar = bR
		as = bS
		b3 = bT
		at = bU
		au = bV
		av = bW
		aw = bX
		ax = bY
		ay = bZ
		az = b0
		aA = b1
		aB = b2
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = bR
	as = bS
	b3 = bT
	at = bU
	au = bV
	av = bW
	aw = bX
	ax = bY
	ay = bZ
	az = b0
	aA = b1
	aB = b2
k:
	if as == 0 {
		goto I
	}
	lI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lI {
		goto I
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lJ
	if lJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
I:
	if au == 0 {
		goto J
	}
	lK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lK {
		goto J
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lL
	if lL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	if aA == 0 {
		goto K
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lM {
		goto K
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lN
	if lN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
K:
	if ay == 0 {
		goto L
	}
	lO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lO {
		goto L
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lP
	if lP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	if at == 0 {
		goto M
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lQ {
		goto M
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lR
	if lR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	if az == 0 {
		goto N
	}
	lS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lS {
		goto N
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lT
	if lT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	if aw == 0 {
		goto O
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lU {
		goto O
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lV
	if lV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
O:
	if ax == 0 {
		goto P
	}
	lW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lW {
		goto P
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lX
	if lX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
P:
	if aB == 0 {
		goto Q
	}
	lY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lY {
		goto Q
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lZ
	if lZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	if av == 0 {
		goto R
	}
	l0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < l0 {
		goto R
	}
	l1 = l0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = l1
	if l1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
R:
	if ar == 0 {
		goto S
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < l2 {
		goto S
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = l3
	if l3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	m.G0 = b + 208
	return b3
aD:
	S = 0
	l = lu
	y = 465
	n = S
	o = S
	p = S
	q = S
	r = S
	s = S
	t = S
	u = S
	v = S
	w = S
	goto b
cb:
	mc = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	aC = mc
	goto cc
i:
	af = 0
	l = b4
	y = 466
	n = e
	o = af
	p = af
	q = af
	r = af
	s = af
	t = af
	u = af
	v = af
	w = af
	goto b
cd:
	me = m.G36
	if cU != me {
		goto ct
	}
	mf = m.G36
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+44))
	mh = m.T0[mg].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	a3 = mh
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a3
	if a3 == 0 {
		goto i
	}
	mp = *(*int32)(unsafe.Add(a, uint32(F)))
	aD = a3
	cW = mp
	goto cf
ct:
	mi = m.G35
	if cU == mi {
		mj = m.G35
		mk = *(*int32)(unsafe.Add(a, uint32(mj)+44))
		ml = m.T0[mk].(func(*base.Module, int32) int32)(m, F)
		a = m.M
		a3 = ml
		goto aJ
	}
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[82])))
	mo = m.Env.PyObject_Format(m, F, mn)
	a = m.M
	a3 = mo
	goto aJ
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ah
	eC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eC + 1
cu:
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b5
	eD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eD + 1
cv:
	mv = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	a5 = ah
	a6 = b5
	I = mv
	goto cj
cl:
	mz = m.Env.PyObject_GetAttr(m, c, eF)
	a = m.M
	ai = mz
	goto cm
d:
	hk = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[83])))
	dj = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[84])))
	nE = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, nD, dj, nE)
	a = m.M
	if bp == 0 {
		goto cw
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hl {
		bq = bp
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hl + 1
	bq = bp
aK:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hp
	if h != 0 {
		goto cx
	}
	hq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = hq + 16816
	nI = m.G27
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, hq+11032, b)
	a = m.M
	aV = 0
	l = hp
	y = 478
	n = e
	o = bq
	p = i
	q = aV
	r = aV
	s = aV
	t = g
	u = aV
	v = aV
	w = aV
	goto b
aL:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	g = hi
	h = hj
	goto d
co:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[85])))
	aM = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, ai, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aM
	if aM == 0 {
		aO = e
		goto w
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eK {
		goto aM
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eL
	if eL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aM:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	eN = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	B = m.Env.PyObject_VectorcallMethod(m, mI, b+140, int32(-2147483645), eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = B
	eO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eO {
		goto aN
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eP
	if eP != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aN:
	eQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eQ {
		goto aO
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eR
	if eR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
		goto j
	}
	eS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mJ = m.G21
	if eS == mJ {
		goto cy
	}
	mK = m.G20
	if eS != mK {
		goto cz
	}
	eT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eT != 2 {
		a7 = eT
		goto aP
	}
	eU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eV {
		eW = eU
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eV + 1
	mL = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eW = mL
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eX {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = eX + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b7
	ba = b7
	bb = b6
aQ:
	e3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if e3 <= 1073741823 {
		goto cC
	}
	bd = b + 196
	aj = ba
	ak = bb
l:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	if a6 == b8 {
		goto T
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fk {
		goto T
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fl
	if fl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
T:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fm
	if a5 == fm {
		goto U
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fn {
		goto U
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fo
	if fo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
U:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fp
	if I == fp {
		g = aj
		h = ak
		goto d
	}
	fq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fq {
		g = aj
		h = ak
		goto d
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fr
	if fr != 0 {
		g = aj
		h = ak
		goto d
	}
	hi = aj
	hj = ak
	goto aL
aR:
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
	bd = fh
	aj = fi
	ak = fj
	goto l
cC:
	fe = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fe
	ff = b + 196
	if fe != 0 {
		bd = ff
		aj = ba
		ak = bb
		goto l
	}
	fg = B
	fh = ff
	fi = ba
	fj = bb
	goto aR
cz:
	J = m.Env.PyObject_GetIter(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = J
	if J == 0 {
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e4 {
		goto aS
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e5
	if e5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cZ
	mT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(mT)+112))
	aN = m.T0[c0].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	if aN == cZ {
		e6 = cZ
		goto cD
	}
	bc = m.T0[c0].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bc != 0 {
		goto cE
	}
	e6 = 1
cD:
	e7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e7 {
		goto aT
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e8
	if e8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	mU = Fn5822(m)
	a = m.M
	if mU != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e6
	e9 = m.G1
	if aN != 0 {
		goto cF
	}
	fa = 24710
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e9 + fa
	mV = m.G25
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, e9+49421, b+128)
	a = m.M
	goto c
cH:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	e1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e1 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = e1 + 1
cI:
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a9
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e2 {
		ba = a9
		bb = a8
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e2 + 1
	ba = a9
	bb = a8
	goto aQ
aP:
	if a7 < 3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	mM = m.G1
	mN = m.G25
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, mM+98363, b+96)
	a = m.M
	goto c
cy:
	eY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eY == 2 {
		goto cH
	}
	a7 = eY
	goto aP
cJ:
	if a7 < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	eZ = m.G1
	if a7 != 0 {
		goto cK
	}
	e0 = 24710
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eZ + e0
	mQ = m.G25
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, eZ+49421, b+112)
	a = m.M
	goto c
cK:
	e0 = 98896
	goto cL
cE:
	mY = m.T0[c0].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	mZ = Fn5823(m, mY)
	a = m.M
	if mZ < 0 {
		aO = bc
		goto w
	}
	fb = *(*int32)(unsafe.Add(a, uint32(J)))
	if fb <= 1073741823 {
		goto cM
	}
	bd = b + 176
	aj = bc
	ak = aN
	goto l
cF:
	fa = 98896
	goto cG
cM:
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fc
	fd = b + 176
	if fc == 0 {
		fg = J
		fh = fd
		fi = bc
		fj = aN
		goto aR
	}
	bd = fd
	aj = bc
	ak = aN
	goto l
cp:
	aP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aP
	fC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fC {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fC + 1
cN:
	aQ = *(*int32)(unsafe.Add(a, uint32(al)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	if aQ == 0 {
		T = 0
		x = aP
		goto z
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		T = aQ
		x = aP
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fD + 1
	T = aQ
	x = aP
	goto z
cq:
	m3 = m.Env.PyObject_GetAttr(m, e, fE)
	a = m.M
	z = m3
	goto cr
cs:
	if x == z {
		cd = 1
		goto m
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+84))
	if -1 < m5 {
		goto V
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if m6&64 == 0 {
		goto V
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(m7)+84))
	if -1 < fG {
		goto aU
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if m8&64 == 0 {
		goto aU
	}
	fH = 1
	if x == z {
		be = fH
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if c2 == 0 {
		goto cO
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if fJ < 1 {
		be = fI
		goto e
	}
	c3 = c2 + 16
	fK = fJ
cP:
	m9 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if m9 == z {
		goto cQ
	}
	fL = fK + -1
	if fL == 0 {
		be = fI
		goto e
	}
	c3 = c3 + 4
	fK = fL
	goto cP
m:
	fV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fV {
		goto aV
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fW
	if fW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fX
	if al == fX {
		goto aW
	}
	ni = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if ni == T {
		goto aW
	}
	nj = m.Env.PyException_SetTraceback(m, al, T)
	a = m.M
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = al
	if ce == 0 {
		goto W
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fY {
		goto W
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fZ
	if fZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
W:
	if x == 0 {
		goto X
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f0 {
		goto X
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f1
	if f1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	if T == 0 {
		goto Y
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f2 {
		goto Y
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f3
	if f3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dc
	if cd != 0 {
		goto cR
	}
	di = 471
	goto aH
V:
	nh = m.Env.PyErr_GivenExceptionMatches(m, x, z)
	a = m.M
	cd = nh
	goto m
aU:
	if fG&67108864 == 0 {
		goto V
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= c5 {
		goto cS
	}
	db = 0
aX:
	cd = db
	goto m
aY:
	cd = fN
	goto m
e:
	fN = be
	goto aY
cO:
	c4 = x
cT:
	if c4 == 0 {
		goto cU
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c4)+128))
	if fM != z {
		c4 = fM
		goto cT
	}
	be = fH
	goto e
cQ:
	fN = 1
	goto aY
cU:
	na = m.G14
	be = base.B2i32(z == na)
	goto e
cS:
	c6 = z + 16
	fO = c5
cV:
	nb = *(*int32)(unsafe.Add(a, uint32(c6)))
	if x == nb {
		goto cW
	}
	fP = fO + -1
	if fP != 0 {
		c6 = c6 + 4
		fO = fP
		goto cV
	}
	c7 = 0
cX:
	aR = *(*int32)(unsafe.Add(a, uint32(z+16+c7<<2)))
	nc = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+84))
	if -1 < nd {
		goto f
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+87)))
	if ne&64 == 0 {
		goto f
	}
	cc = 1
	if x == aR {
		bf = cc
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if c8 == 0 {
		goto cY
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if fQ < 1 {
		goto f
	}
	c9 = c8 + 16
	fR = fQ
cZ:
	nf = *(*int32)(unsafe.Add(a, uint32(c9)))
	if nf == aR {
		bf = cc
		goto g
	}
	fS = fR + -1
	if fS == 0 {
		goto f
	}
	c9 = c9 + 4
	fR = fS
	goto cZ
cW:
	db = 1
	goto aX
g:
	db = bf
	goto aX
c0:
	bf = 0
	goto g
f:
	fU = c7 + 1
	if fU != c5 {
		c7 = fU
		goto cX
	}
	goto c0
cY:
	da = x
c1:
	if da == 0 {
		goto c2
	}
	fT = *(*int32)(unsafe.Add(a, uint32(da)+128))
	if fT != aR {
		da = fT
		goto c1
	}
	bf = cc
	goto g
c2:
	ng = m.G14
	if aR == ng {
		bf = cc
		goto g
	}
	goto f
cR:
	f4 = m.G1
	Fn5725(m, f4+43264, 471, f4+2436)
	a = m.M
	Fn5773(m, ag, b+172, b+204, b+196)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+204))
	f5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f5 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = f5 + 1
c3:
	nk = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[87])))
	nl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if f7 == 0 {
		goto c4
	}
	nm = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, c, f6)
	a = m.M
	U = nm
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	f8 = 473
	if U != 0 {
		goto c6
	}
	bk = f8
	am = 0
n:
	bl = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	cj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cj == bm {
		goto Z
	}
	gI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gI {
		goto Z
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gJ
	if gJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
Z:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gK
	if am == gK {
		goto aa
	}
	gL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gL {
		goto aa
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gM
	if gM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	gN = *(*int32)(unsafe.Add(a, uint32(bl)+92))
	V = *(*int32)(unsafe.Add(a, uint32(gN)))
	df = 0
	*(*int32)(unsafe.Add(a, uint32(gN))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = df
	if V == df {
		goto c7
	}
	nz = m.G5
	if V != nz {
		goto c8
	}
c7:
	gO = 0
	if V == gO {
		goto ab
	}
	gP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gP {
		goto ab
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gQ
	if gQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	gT = 0
	gU = gO
	aS = gT
	bo = gT
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn5773(m, bl, b+164, b+160, b+156)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gV {
		goto aZ
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gW
	if gW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aZ:
	gX = *(*int32)(unsafe.Add(a, uint32(bl)+92))
	ck = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gU
	if ck == 0 {
		goto ac
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gY {
		goto ac
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = gZ
	if gZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ac:
	if bo == 0 {
		goto ad
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g0 {
		goto ad
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g1
	if g1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ad:
	if aS == 0 {
		goto ae
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g2 {
		goto ae
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g3
	if g3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cm == 0 {
		goto a0
	}
	nA = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if nA == aT {
		goto a0
	}
	nB = m.Env.PyException_SetTraceback(m, cm, aT)
	a = m.M
a0:
	cn = *(*int32)(unsafe.Add(a, uint32(bl)+88))
	*(*int32)(unsafe.Add(a, uint32(bl)+88)) = cm
	if cn == 0 {
		goto af
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g4 {
		goto af
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = g5
	if g5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
af:
	if cl == 0 {
		goto ag
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < g6 {
		goto ag
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = g7
	if g7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ag:
	if aT == 0 {
		goto ah
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g8 {
		goto ah
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g9
	if g9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ah:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	di = bk
	goto aH
c4:
	nn = m.Env.PyObject_GetAttr(m, c, f6)
	a = m.M
	U = nn
	goto c5
c6:
	no = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[88])))
	np = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(np)+76))
	if ga == 0 {
		goto da
	}
	nq = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, c, f9, U)
	a = m.M
	gb = nq
db:
	if gb < 0 {
		bk = f8
		am = U
		goto n
	}
	gc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gc {
		goto a1
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gd
	if gd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dd
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[89])))
	bg = Fn5724(m, nt, b+144, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bg
	if bg != 0 {
		goto dc
	}
	bk = 474
	am = dd
	goto n
da:
	nr = m.Env.PyObject_SetAttr(m, c, f9, U)
	a = m.M
	gb = nr
	goto db
dc:
	ge = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ge {
		goto a2
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gf
	if gf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = de
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[89])))
	bh = Fn5724(m, nv, b+144, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bh
	if bh == 0 {
		bk = 475
		am = de
		goto n
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gg {
		goto a3
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gh
	if gh != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	gi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gi {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gi + 1
dd:
	gj = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	gk = 0
	bi = m.Env.PyObject_VectorcallMethod(m, nx, b+140, int32(-2147483646), gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bi
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gl {
		goto a4
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gm
	if gm != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if bi == 0 {
		bk = 476
		am = gk
		goto n
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gn {
		goto a5
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gp
	if gp != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gq {
		goto a6
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gr
	if gr != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a6:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cf == 0 {
		goto ai
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gs {
		goto ai
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = gt
	if gt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gu {
		goto a7
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gv
	if gv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a7:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gw
	cg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cg == gw {
		goto aj
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gx {
		goto aj
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gy
	if gy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aj:
	gz = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	ch = *(*int32)(unsafe.Add(a, uint32(gz)))
	ny = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(gz))) = ny
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gA
	ci = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ch == gA {
		goto ak
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gB {
		goto ak
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gC
	if gC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ak:
	if ci == 0 {
		goto al
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gD {
		goto al
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = gE
	if gE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
al:
	gF = 0
	if I == 0 {
		g = gF
		h = 0
		goto d
	}
	gG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gG {
		g = gF
		h = 0
		goto d
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gH
	bj = 0
	if gH == bj {
		hi = bj
		hj = bj
		goto aL
	}
	g = bj
	h = bj
	goto d
c8:
	dg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gR {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gR + 1
de:
	bn = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if bn != 0 {
		goto df
	}
	dh = 0
a8:
	gU = V
	aS = dh
	bo = dg
	goto c9
df:
	gS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gS {
		dh = bn
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gS + 1
	dh = bn
	goto a8
cw:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto a9
	}
	nF = m.G11
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_GivenExceptionMatches(m, hm, nG)
	a = m.M
	if nH != 0 {
		goto dg
	}
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hn
	ho = hn
dh:
	aU = 0
	l = ho
	y = 477
	n = e
	o = aU
	p = i
	q = aU
	r = aU
	s = aU
	t = g
	u = aU
	v = h
	w = aU
	goto b
a9:
	dk = Fn5731(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dk
	if dk != 0 {
		bq = dk
		goto aK
	}
	ho = 0
	goto dh
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
cx:
	hr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nL = m.G20
	if hr == nL {
		goto di
	}
	nM = m.G21
	if hr != nM {
		goto dj
	}
di:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	hs = 0
	ht = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ht {
		dm = hs
		cr = hs
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ht + 1
	hu = 0
	dm = hu
	cr = hu
ba:
	hx = 0
	d = bq
	D = hx
	aE = dm
	E = hx
dk:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cr != 0 {
		goto dl
	}
	nO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	nP = m.G20
	hy = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if nO != nP {
		goto dm
	}
	if hy <= aE {
		goto o
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(nQ+aE<<2)))
	hz = *(*int32)(unsafe.Add(a, uint32(dn)))
	if hz < 1073741824 {
		dp = dn
		hB = hz
		goto bb
	}
	cs = dn
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cs
	C = cs
	kb = aE + 1
dn:
	kc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	pG = m.G21
	if kc == pG {
		goto do
	}
	pH = m.G20
	if kc != pH {
		goto dp
	}
	kd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if kd != 2 {
		bE = kd
		goto bd
	}
	ke = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(ke)))
	kf = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < kf {
		kg = ke
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = kf + 1
	pI = *(*int32)(unsafe.Add(a, uint32(C)+12))
	kg = pI
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < kh {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = kh + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dW
be:
	ko = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ko {
		goto bf
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kp
	if kp != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	f = pQ
ds:
	if E == 0 {
		goto am
	}
	kB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kB {
		goto am
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kC
	if kC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kD
	aK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if D == kD {
		goto an
	}
	kE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kE {
		goto an
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kF
	if kF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	pY = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[92])))
	pZ = m.G5
	if bF != pZ {
		goto dt
	}
	p0 = m.G5
	if f != p0 {
		goto p
	}
ao:
	kL = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[83])))
	d6 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[84])))
	qb = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, qa, d6, qb)
	a = m.M
	if bG == 0 {
		goto du
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kM {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = kM + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bG
	kP = bG
dw:
	kQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kQ {
		goto bg
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kR
	if kR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	a0 = kP
dx:
	qf = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[93])))
	qg = m.G5
	if bH != qg {
		goto dy
	}
	qh = m.G5
	if f != qh {
		goto q
	}
ap:
	kX = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[83])))
	ea = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[94])))
	qs = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, qr, ea, qs)
	a = m.M
	if bI == 0 {
		goto dz
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kY {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = kY + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bI
	k1 = bI
dB:
	k2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < k2 {
		goto bh
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = k3
	if k3 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	a1 = k1
dC:
	qw = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[95])))
	qx = m.G5
	if bJ != qx {
		goto dD
	}
	qy = m.G5
	if f != qy {
		goto r
	}
aq:
	k9 = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[83])))
	ef = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[94])))
	qJ = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, qI, ef, qJ)
	a = m.M
	if bK == 0 {
		goto dE
	}
	la = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < la {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = la + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bK
	ld = bK
dG:
	le = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < le {
		goto bi
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lf
	if lf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	aL = ld
dH:
	qN = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[96])))
	qO = m.G5
	if bL != qO {
		goto dI
	}
	lg = m.G5
	if f == lg {
		a2 = lg
		goto ar
	}
as:
	lh = 482
	ad = m.Env.PyObject_RichCompare(m, f, bL, int32(2))
	a = m.M
	if ad == 0 {
		li = lh
		lj = aL
		goto bj
	}
	qT = m.G31
	if ad == qT {
		goto bk
	}
	qU = m.G30
	if ad == qU {
		goto bk
	}
	qV = m.G5
	if ad != qV {
		goto dJ
	}
bk:
	qW = m.G31
	ej = base.B2i32(ad == qW)
dK:
	lk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lk {
		goto bl
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ll
	if ll != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bl:
	lm = 0
	if ej < lm {
		bN = lm
		bO = lh
		bP = aL
		goto h
	}
	ln = ej
dL:
	if ln == 0 {
		d = aL
		D = aK
		aE = kb
		E = f
		goto dk
	}
	a2 = f
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ek
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[89])))
	bM = Fn5724(m, qZ, b+144, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
	if bM != 0 {
		goto dM
	}
	el = 0
	l = ek
	y = 482
	n = e
	o = aL
	p = i
	q = el
	r = aK
	s = el
	t = g
	u = a2
	v = h
	w = el
	goto b
bm:
	bQ = 0
	l = hv
	y = 478
	n = e
	o = bq
	p = i
	q = bQ
	r = bQ
	s = bQ
	t = g
	u = bQ
	v = h
	w = bQ
	goto b
dj:
	dl = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dl
	hv = 0
	if dl == hv {
		goto bm
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(nN)+112))
	if hw == 0 {
		goto bm
	}
	dm = -1
	cr = hw
	goto ba
a:
	eo = 0
	l = j
	y = k
	n = e
	o = d
	p = i
	q = eo
	r = D
	s = eo
	t = g
	u = E
	v = h
	w = eo
	goto b
bn:
	j = 0
	k = 478
	goto a
h:
	en = 0
	l = bN
	y = bO
	n = e
	o = bP
	p = i
	q = en
	r = aK
	s = en
	t = g
	u = f
	v = h
	w = en
	goto b
dN:
	kq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kq {
		goto bo
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kr
	if kr != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bo:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d1
	pR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(pR)+112))
	cK = m.T0[d2].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cK
	if cK == d1 {
		kt = d1
		goto dO
	}
	ks = m.T0[d2].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ks
	if ks != 0 {
		goto dP
	}
	kt = 1
dO:
	ku = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ku {
		goto bp
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kv
	if kv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bp:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d3
	pS = Fn5822(m)
	a = m.M
	if pS != 0 {
		j = d3
		k = cJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kt
	kw = m.G1
	if cK != 0 {
		goto dQ
	}
	kx = 24710
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kw + kx
	pT = m.G25
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = m.Env.PyErr_Format(m, pU, kw+49421, b+48)
	a = m.M
	j = d3
	k = cJ
	goto a
at:
	j = 0
	k = d0
	goto a
o:
	hD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hD {
		goto bq
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hE
	if hE != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bq:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hF
	if g != 0 {
		goto dS
	}
	hG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hG + 22016
	nU = m.G27
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, hG+11032, b+64)
	a = m.M
	ct = 0
	l = hF
	y = 483
	n = e
	o = d
	p = i
	q = ct
	r = D
	s = ct
	t = ct
	u = E
	v = h
	w = ct
	goto b
dl:
	dq = m.T0[cr].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dq
	if dq != 0 {
		C = dq
		kb = aE
		goto dn
	}
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto o
	}
	nR = m.G22
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = Fn5784(m, hC, nS)
	a = m.M
	if nT == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bb:
	*(*int32)(unsafe.Add(a, uint32(dp))) = hB + 1
	cs = dp
	goto bc
dm:
	if hy <= aE {
		goto o
	}
	do = *(*int32)(unsafe.Add(a, uint32(ao+aE<<2+16)))
	hA = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < hA {
		cs = do
		goto bc
	}
	dp = do
	hB = hA
	goto bb
dS:
	nX = m.G31
	if g == nX {
		goto br
	}
	nY = m.G30
	if g == nY {
		goto br
	}
	nZ = m.G5
	if g != nZ {
		goto dT
	}
br:
	n0 = m.G31
	hJ = base.B2i32(g == n0)
dU:
	if hJ == 0 {
		goto bs
	}
	A = Fn5821(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = A
	hK = 483
	if A == 0 {
		d0 = hK
		goto at
	}
	hL = 0
	n1 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[97])))
	if A == hM {
		bt = hL
		goto s
	}
	n2 = m.G5
	if A != n2 {
		goto dV
	}
	bt = 1
s:
	hU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hU {
		goto bt
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hV
	if hV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bt:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ds
	if bt == ds {
		goto bs
	}
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hW
	aW = Fn5821(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aW
	ap = 484
	if aW == hW {
		j = ds
		k = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dt = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = of
	hX = b + 144
	cu = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[99])))
	du = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	og = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[100])))
	if du != og {
		goto dW
	}
	hY = 24
dX:
	hZ = *(*int32)(unsafe.Add(a, uint32(cu+hY)))
	if hZ == 0 {
		goto bu
	}
	oj = m.T0[hZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, cu, hX, -2147483646, 0)
	a = m.M
	P = oj
dY:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = P
	h0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h0 {
		goto bv
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h1
	if h1 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bv:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h2
	if P == h2 {
		j = cv
		k = ap
		goto a
	}
	ol = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[101])))
	aF = m.Env.X_PyType_Lookup(m, h3, h4)
	a = m.M
	if aF == 0 {
		goto dZ
	}
	om = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(om)+136))
	if h5 != 0 {
		goto d0
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h6 {
		G = aF
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = h6 + 1
	G = aF
bw:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h8
	op = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[102])))
	aG = m.Env.X_PyType_Lookup(m, h9, ia)
	a = m.M
	if aG == h8 {
		goto d1
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+136))
	if ic != 0 {
		goto d2
	}
	id = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < id {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = id + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aG
	aH = aG
	ie = ib
d4:
	or = m.G43
	if ie == or {
		goto d5
	}
	aX = 0
	bu = aH
	ik = cX
	il = -2147483648
d6:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	bv = Fn5724(m, bu, ik, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	if aX == im {
		goto au
	}
	in = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < in {
		goto au
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = io
	if io != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ip {
		goto bx
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iq
	if iq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bx:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ir
	if bv == ir {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < is {
		goto by
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = it
	if it != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
by:
	cz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5779(m, cz, b+180, b+200, b+152)
	a = m.M
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iu
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iv {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iv + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	os = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[88])))
	ot = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(ot)+72))
	if ix == 0 {
		goto d8
	}
	ou = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, c, iw)
	a = m.M
	Q = ou
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Q
	iy = 0
	if Q == iy {
		dz = iy
		goto bz
	}
	ow = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[103])))
	ox = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if iA == 0 {
		goto ea
	}
	oy = m.T0[iA].(func(*base.Module, int32, int32) int32)(m, Q, iz)
	a = m.M
	aI = oy
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aI
	if aI != 0 {
		goto ec
	}
	dz = Q
bz:
	Fn5707(m, dz)
	a = m.M
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iM
	oD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5707(m, oD)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5707(m, oE)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5707(m, oF)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn5707(m, oG)
	a = m.M
	iN = m.G1
	Fn5725(m, iN+43264, 485, iN+2436)
	a = m.M
	Fn5773(m, cz, b+172, b+176, b+168)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dC
	aY = m.Env.PyTuple_FromArray(m, b+140, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	if aY == iM {
		goto aw
	}
	W = Fn5720(m, G, aY)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iO {
		goto bA
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iP
	if iP != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bA:
	iQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iQ {
		goto bB
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iR
	if iR != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bB:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iS
	if W == iS {
		goto aw
	}
	oH = m.G31
	if W == oH {
		goto bC
	}
	oI = m.G30
	if W == oI {
		goto bC
	}
	oJ = m.G5
	if W != oJ {
		goto ed
	}
bC:
	oK = m.G31
	dD = base.B2i32(W == oK)
ee:
	i0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < i0 {
		goto bD
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = i1
	if i1 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bD:
	if dD < 0 {
		goto aw
	}
	if dD != 0 {
		goto ef
	}
	oR = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5816(m, oR, dA, dB, dC)
	a = m.M
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dE
aw:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	oT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn5782(m, cz, oS, oT, oU)
	a = m.M
	i2 = 0
eg:
	i3 = 0
	l = i2
	y = ap
	n = e
	o = d
	p = i
	q = i3
	r = D
	s = bv
	t = g
	u = E
	v = h
	w = i3
	goto b
dT:
	hH = 0
	hI = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if hH <= hI {
		hJ = hI
		goto dU
	}
	j = hH
	k = 483
	goto a
bE:
	j7 = m.G5
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < j8 {
		ka = j7
		goto eh
	}
	j9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j9))) = j8 + 1
	ka = j9
eh:
	bR = j3
	bS = e
	bT = ka
	bU = d
	bV = i
	bW = j4
	bX = D
	bY = j5
	bZ = g
	b0 = E
	b1 = h
	b2 = j6
	goto aI
bF:
	j2 = 0
	j3 = j1
	j4 = j2
	j5 = bv
	j6 = j2
	goto bE
ax:
	j0 = 0
	l = dU
	y = 490
	n = e
	o = d
	p = i
	q = j0
	r = D
	s = j0
	t = g
	u = E
	v = h
	w = aq
	goto b
ef:
	Fn5707(m, dA)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cI
	Fn5707(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cI
	Fn5707(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cI
	pD = *(*int32)(unsafe.Add(a, uint32(b)+180))
	pE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn5782(m, cz, pD, pE, pF)
	a = m.M
	j1 = cI
	goto bF
bs:
	oX = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[104])))
	oY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(oY)+72))
	if i7 == 0 {
		goto ei
	}
	oZ = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, c, i6)
	a = m.M
	L = oZ
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = L
	dG = 487
	if L == 0 {
		d0 = dG
		goto at
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i8 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = i8 + 1
ek:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i9
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	R = m.Env.PyObject_VectorcallMethod(m, o2, b+140, int32(-2147483647), i9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	ja = *(*int32)(unsafe.Add(a, uint32(L)))
	if ja < 1073741824 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
ay:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dI
	if R == dI {
		j = dI
		k = dG
		goto a
	}
	o3 = m.G31
	if R == o3 {
		goto bG
	}
	o4 = m.G30
	if R == o4 {
		goto bG
	}
	o5 = m.G5
	if R != o5 {
		goto em
	}
bG:
	o6 = m.G31
	jg = base.B2i32(R == o6)
en:
	jh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jh {
		goto bH
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ji
	if ji != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bH:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	if jg == by {
		goto eo
	}
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[106])))
	aq = Fn5715(m, o8)
	a = m.M
	if aq != 0 {
		goto ep
	}
	j = by
	k = 489
	goto a
dV:
	n3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n4 = m.G17
	if n3 != n4 {
		goto eq
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if n5 != 1 {
		goto er
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dr = br & 32
	hN = int32(uint32(br)>>2) & 7
	if hN == 1 {
		goto es
	}
	if hN != 2 {
		goto et
	}
	if dr == 0 {
		goto eu
	}
	if br&64 != 0 {
		goto ev
	}
	hO = 28
ew:
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(A+hO))))
	bs = n6
t:
	if bs == 45 {
		bt = hL
		goto s
	}
er:
	bt = 1
	goto s
eq:
	hS = 0
	oe = m.Env.PyObject_RichCompare(m, A, hM, int32(3))
	a = m.M
	hT = Fn5803(m, oe)
	a = m.M
	if hT < hS {
		j = hS
		k = hK
		goto a
	}
	bt = hT
	goto s
et:
	if dr == 0 {
		goto ex
	}
	if br&64 != 0 {
		goto ey
	}
	hQ = 28
ez:
	hR = A + hQ
eA:
	od = *(*int32)(unsafe.Add(a, uint32(hR)))
	bs = od
	goto t
eu:
	oa = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(oa))))
	bs = ob
	goto t
es:
	if dr == 0 {
		goto eB
	}
	if br&64 != 0 {
		goto eC
	}
	hP = 28
eD:
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(A+hP))))
	bs = n7
	goto t
ev:
	hO = 20
	goto ew
eB:
	n8 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(n8))))
	bs = n9
	goto t
eC:
	hP = 20
	goto eD
ex:
	oc = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hR = oc
	goto eA
ey:
	hQ = 20
	goto ez
bu:
	ok = m.Env.PyObject_VectorcallDict(m, cu, hX, int32(-2147483646), int32(0))
	a = m.M
	P = ok
	goto dY
dW:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(du)+85)))
	if oh&8 == 0 {
		goto bu
	}
	oi = *(*int32)(unsafe.Add(a, uint32(du)+28))
	hY = oi
	goto dX
d0:
	h7 = m.T0[h5].(func(*base.Module, int32, int32, int32) int32)(m, aF, P, h3)
	a = m.M
	if h7 == 0 {
		j = cv
		k = ap
		goto a
	}
	G = h7
	goto bw
dZ:
	on = m.G4
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	m.Env.PyErr_SetObject(m, oo, h4)
	a = m.M
	j = cv
	k = ap
	goto a
av:
	dF = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i4 {
		j = dF
		k = ap
		goto a
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i5
	if i5 != 0 {
		j = dF
		k = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	j = dF
	k = ap
	goto a
d1:
	oV = m.G4
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	m.Env.PyErr_SetObject(m, oW, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto av
d2:
	cw = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, aG, P, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cw
	if cw == 0 {
		goto av
	}
	oq = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aH = cw
	ie = oq
	goto d4
d5:
	cx = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ig {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ig + 1
eE:
	ih = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ih {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = ih + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cy
	ii = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ii {
		goto bI
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ij
	if ij != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bI:
	aX = cx
	bu = cy
	ik = b + 140
	il = 1
	goto d6
d8:
	ov = m.Env.PyObject_GetAttr(m, c, iw)
	a = m.M
	Q = ov
	goto d9
ed:
	oQ = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	dD = oQ
	goto ee
eG:
	iT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iT {
		goto bJ
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iU
	if iU != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bJ:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	oL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn5707(m, oL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cD
	oM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5707(m, oM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cD
	oN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn5707(m, oN)
	a = m.M
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[107])))
	bx = Fn5720(m, G, oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	iV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iV {
		goto bK
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iW
	if iW != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bK:
	if bx == 0 {
		i2 = cD
		goto eg
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iX {
		goto bL
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iY
	if iY != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bL:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iZ
	j1 = iZ
	goto bF
ea:
	oz = m.Env.PyObject_GetAttr(m, Q, iz)
	a = m.M
	aI = oz
	goto eb
ec:
	iB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iB {
		goto bM
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iC
	if iC != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	oA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oB = m.G43
	if oA != oB {
		cA = -2147483646
		cB = cX
		goto az
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < iD {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = iD + 1
eH:
	iE = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iE {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = iE + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dw
	dx = 3
	dy = b + 140
	iF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iF {
		cA = dx
		cB = dy
		goto az
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iG
	if iG != 0 {
		cA = dx
		cB = dy
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cA = dx
	cB = dy
az:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	iH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	cC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bw = Fn5724(m, cC, cB, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bw
	Fn5707(m, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iI {
		goto bN
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iJ
	if iJ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iK {
		goto bO
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iL
	if iL != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if bw != 0 {
		goto eG
	}
	oC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dz = oC
	goto bz
ei:
	o0 = m.Env.PyObject_GetAttr(m, c, i6)
	a = m.M
	L = o0
	goto ej
el:
	dH = ja + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH == 0 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	jc = dH
eK:
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jd
	if jd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto ay
eJ:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	jb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jb {
		goto ay
	}
	jc = jb
	goto eK
em:
	je = 0
	jf = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if jf < je {
		j = je
		k = dG
		goto a
	}
	jg = jf
	goto en
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jE {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jE + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	pt = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[88])))
	pu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if jG == 0 {
		goto eM
	}
	pv = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, c, jF)
	a = m.M
	Z = pv
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Z
	jH = 0
	dP = 494
	if Z != 0 {
		goto eO
	}
	l = aZ
	y = dP
	n = e
	o = d
	p = i
	q = bA
	r = D
	s = jH
	t = g
	u = E
	v = h
	w = bB
	goto b
eo:
	pl = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[104])))
	pm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if jy == 0 {
		goto eP
	}
	pn = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, c, jx)
	a = m.M
	Y = pn
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	jz = 493
	if Y == 0 {
		j = by
		k = jz
		goto a
	}
	pp = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[103])))
	pq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(pq)+72))
	if jB == 0 {
		goto eR
	}
	pr = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, Y, jA)
	a = m.M
	cE = pr
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cE
	if cE == 0 {
		j = by
		k = jz
		goto a
	}
	jC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jC {
		goto bQ
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jD
	if jD != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bQ:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dO
	aZ = cE
	bA = dO
	bB = dO
	goto bP
ep:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jj
	o9 = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[104])))
	pa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(pa)+72))
	if jl == jj {
		goto eT
	}
	pb = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, c, jk)
	a = m.M
	X = pb
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = X
	dJ = 0
	if X == dJ {
		dU = dJ
		goto ax
	}
	pd = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[103])))
	pe = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(pe)+72))
	if jn == 0 {
		goto eV
	}
	pf = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, X, jm)
	a = m.M
	N = pf
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = N
	if N == 0 {
		dU = dJ
		goto ax
	}
	jo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jo {
		goto bR
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jp
	if jp != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	jq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jq {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = jq + 1
eX:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jr
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	bz = m.Env.PyObject_VectorcallMethod(m, pi, b+140, int32(-2147483647), jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bz
	js = *(*int32)(unsafe.Add(a, uint32(N)))
	if js < 1073741824 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
aA:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dL
	if bz == dL {
		dU = dL
		goto ax
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jw {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = jw + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	dM = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[109])))
	dN = m.Env.PyObject_VectorcallMethod(m, pk, b+140, int32(-2147483646), dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dN
	Fn5707(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dM
	if dN != 0 {
		aZ = dN
		bA = bz
		bB = aq
		goto bP
	}
	l = dM
	y = 491
	n = e
	o = d
	p = i
	q = bz
	r = D
	s = 0
	t = g
	u = E
	v = h
	w = aq
	goto b
eT:
	pc = m.Env.PyObject_GetAttr(m, c, jk)
	a = m.M
	X = pc
	goto eU
eV:
	pg = m.Env.PyObject_GetAttr(m, X, jm)
	a = m.M
	N = pg
	goto eW
eY:
	dK = js + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dK
	if dK == 0 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ju = dK
e1:
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jv
	if jv != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto aA
e0:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jt {
		goto aA
	}
	ju = jt
	goto e1
eP:
	po = m.Env.PyObject_GetAttr(m, c, jx)
	a = m.M
	Y = po
	goto eQ
eR:
	ps = m.Env.PyObject_GetAttr(m, Y, jA)
	a = m.M
	cE = ps
	goto eS
eM:
	pw = m.Env.PyObject_GetAttr(m, c, jF)
	a = m.M
	Z = pw
	goto eN
eO:
	px = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[103])))
	py = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(py)+72))
	if jJ == 0 {
		goto e2
	}
	pz = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, Z, jI)
	a = m.M
	aJ = pz
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aJ
	if aJ != 0 {
		goto e4
	}
	l = aZ
	y = dP
	n = e
	o = d
	p = i
	q = bA
	r = D
	s = jH
	t = g
	u = E
	v = h
	w = bB
	goto b
e2:
	pA = m.Env.PyObject_GetAttr(m, Z, jI)
	a = m.M
	aJ = pA
	goto e3
e4:
	jK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jK {
		goto bS
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jL
	if jL != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	pB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pC = m.G43
	if pB != pC {
		cF = -2147483646
		cG = cX
		goto aB
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < jM {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jM + 1
e5:
	jN = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jN {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jN + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	dS = 3
	dT = b + 140
	jO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jO {
		cF = dS
		cG = dT
		goto aB
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jP
	if jP != 0 {
		cF = dS
		cG = dT
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cF = dS
	cG = dT
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bC
	cH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bD = Fn5724(m, cH, cG, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bD
	if bC == 0 {
		goto aC
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jQ {
		goto aC
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jR
	if jR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jS {
		goto bT
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jT
	if jT != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	jU = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jU {
		goto bU
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jV
	if jV != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bU:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jW
	if bD == 0 {
		l = aZ
		y = dP
		n = e
		o = d
		p = i
		q = bA
		r = D
		s = jW
		t = g
		u = E
		v = h
		w = bB
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jX {
		goto bV
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jY
	if jY != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bV:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jZ
	j3 = aZ
	j4 = bA
	j5 = jZ
	j6 = bB
	goto bE
dp:
	O = m.Env.PyObject_GetIter(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	cJ = 478
	if O != 0 {
		goto dN
	}
	d0 = cJ
	goto at
e7:
	dY = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dY
	km = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < km {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = km + 1
e8:
	dZ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dZ
	kn = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < kn {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = kn + 1
	goto be
bd:
	if bE < 3 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	pJ = m.G1
	pK = m.G25
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = m.Env.PyErr_Format(m, pL, pJ+98363, b+16)
	a = m.M
	goto bn
do:
	ki = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ki == 2 {
		goto e7
	}
	bE = ki
	goto bd
e9:
	dX = 0
	kj = 478
	if bE < dX {
		j = dX
		k = kj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE
	kk = m.G1
	if bE != 0 {
		goto fa
	}
	kl = 24710
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kk + kl
	pN = m.G25
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = m.Env.PyErr_Format(m, pO, kk+49421, b+32)
	a = m.M
	j = dX
	k = kj
	goto a
fa:
	kl = 98896
	goto fb
dP:
	ky = 0
	pW = m.T0[d2].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	pX = Fn5823(m, pW)
	a = m.M
	if pX < ky {
		j = ky
		k = cJ
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kz {
		goto bW
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kA
	if kA != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	f = cK
	goto ds
dQ:
	kx = 98896
	goto dR
dJ:
	qX = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	ej = qX
	goto dK
bj:
	bN = 0
	bO = li
	bP = lj
	goto h
bX:
	if kK != 0 {
		goto ao
	}
	a0 = d
	goto dx
p:
	kG = 479
	aa = m.Env.PyObject_RichCompare(m, f, bF, int32(2))
	a = m.M
	if aa == 0 {
		li = kG
		lj = d
		goto bj
	}
	p5 = m.G31
	if aa == p5 {
		goto bY
	}
	p6 = m.G30
	if aa == p6 {
		goto bY
	}
	p7 = m.G5
	if aa != p7 {
		goto fc
	}
bY:
	p8 = m.G31
	d5 = base.B2i32(aa == p8)
fd:
	kH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kH {
		goto bZ
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kI
	if kI != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bZ:
	kJ = 0
	if d5 < kJ {
		bN = kJ
		bO = kG
		bP = d
		goto h
	}
	kK = d5
	goto bX
dt:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p1 = m.G35
	if d4 == p1 {
		goto p
	}
	p2 = m.G36
	if d4 != p2 {
		goto fe
	}
	if f == bF {
		goto ao
	}
	goto p
fe:
	p3 = m.G17
	if d4 != p3 {
		goto p
	}
	if f == bF {
		goto ao
	}
	p4 = m.Env.PyUnicode_Equal(m, f, bF)
	a = m.M
	kK = base.B2i32(p4 != 0)
	goto bX
fc:
	p9 = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	d5 = p9
	goto fd
du:
	kN = m.Env.PyErr_Occurred(m)
	a = m.M
	if kN == 0 {
		goto b0
	}
	qc = m.G11
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_GivenExceptionMatches(m, kN, qd)
	a = m.M
	if qe != 0 {
		goto ff
	}
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kO
	bN = kO
	bO = 479
	bP = d
	goto h
b0:
	d7 = Fn5731(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d7
	if d7 != 0 {
		kP = d7
		goto dw
	}
	bN = 0
	bO = 479
	bP = d
	goto h
ff:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
u:
	ec = 0
	l = cL
	y = cM
	n = e
	o = a0
	p = i
	q = ec
	r = aK
	s = ec
	t = g
	u = f
	v = h
	w = ec
	goto b
b1:
	if kW != 0 {
		goto ap
	}
	a1 = a0
	goto dC
q:
	kS = 480
	ab = m.Env.PyObject_RichCompare(m, f, bH, int32(2))
	a = m.M
	if ab != 0 {
		goto fg
	}
	cL = 0
	cM = kS
	goto u
dy:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qi = m.G35
	if d8 == qi {
		goto q
	}
	qj = m.G36
	if d8 != qj {
		goto fh
	}
	if f == bH {
		goto ap
	}
	goto q
fh:
	qk = m.G17
	if d8 != qk {
		goto q
	}
	if f == bH {
		goto ap
	}
	ql = m.Env.PyUnicode_Equal(m, f, bH)
	a = m.M
	kW = base.B2i32(ql != 0)
	goto b1
fg:
	qm = m.G31
	if ab == qm {
		goto b2
	}
	qn = m.G30
	if ab == qn {
		goto b2
	}
	qo = m.G5
	if ab != qo {
		goto fi
	}
b2:
	qp = m.G31
	d9 = base.B2i32(ab == qp)
fj:
	kT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kT {
		goto b3
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kU
	if kU != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b3:
	kV = 0
	if d9 < kV {
		cL = kV
		cM = kS
		goto u
	}
	kW = d9
	goto b1
fi:
	qq = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	d9 = qq
	goto fj
dz:
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ == 0 {
		goto b4
	}
	qt = m.G11
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.Env.PyErr_GivenExceptionMatches(m, kZ, qu)
	a = m.M
	if qv != 0 {
		goto fk
	}
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k0
	cL = k0
	cM = 480
	goto u
b4:
	eb = Fn5731(m, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eb
	if eb != 0 {
		k1 = eb
		goto dB
	}
	cL = 0
	cM = 480
	goto u
fk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
v:
	eh = 0
	l = cN
	y = cO
	n = e
	o = a1
	p = i
	q = eh
	r = aK
	s = eh
	t = g
	u = f
	v = h
	w = eh
	goto b
b5:
	if k8 != 0 {
		goto aq
	}
	aL = a1
	goto dH
r:
	k4 = 481
	ac = m.Env.PyObject_RichCompare(m, f, bJ, int32(2))
	a = m.M
	if ac != 0 {
		goto fl
	}
	cN = 0
	cO = k4
	goto v
dD:
	ed = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qz = m.G35
	if ed == qz {
		goto r
	}
	qA = m.G36
	if ed != qA {
		goto fm
	}
	if f == bJ {
		goto aq
	}
	goto r
fm:
	qB = m.G17
	if ed != qB {
		goto r
	}
	if f == bJ {
		goto aq
	}
	qC = m.Env.PyUnicode_Equal(m, f, bJ)
	a = m.M
	k8 = base.B2i32(qC != 0)
	goto b5
fl:
	qD = m.G31
	if ac == qD {
		goto b6
	}
	qE = m.G30
	if ac == qE {
		goto b6
	}
	qF = m.G5
	if ac != qF {
		goto fn
	}
b6:
	qG = m.G31
	ee = base.B2i32(ac == qG)
fo:
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < k5 {
		goto b7
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = k6
	if k6 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b7:
	k7 = 0
	if ee < k7 {
		cN = k7
		cO = k4
		goto v
	}
	k8 = ee
	goto b5
fn:
	qH = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	ee = qH
	goto fo
dE:
	lb = m.Env.PyErr_Occurred(m)
	a = m.M
	if lb == 0 {
		goto b8
	}
	qK = m.G11
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = m.Env.PyErr_GivenExceptionMatches(m, lb, qL)
	a = m.M
	if qM != 0 {
		goto fp
	}
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lc
	cN = lc
	cO = 481
	goto v
b8:
	eg = Fn5731(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eg
	if eg != 0 {
		ld = eg
		goto dG
	}
	cN = 0
	cO = 481
	goto v
fp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b8
dI:
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qP = m.G35
	if ei == qP {
		goto as
	}
	qQ = m.G36
	if ei != qQ {
		goto fq
	}
	if f != bL {
		goto as
	}
	a2 = f
	goto ar
fq:
	qR = m.G17
	if ei != qR {
		goto as
	}
	if f == bL {
		a2 = f
		goto ar
	}
	qS = m.Env.PyUnicode_Equal(m, f, bL)
	a = m.M
	ln = base.B2i32(qS != 0)
	goto dL
dM:
	lo = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lo {
		goto b9
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lp
	if lp != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	q0 = m.G5
	lq = *(*int32)(unsafe.Add(a, uint32(q0)))
	if 1073741823 < lq {
		goto fr
	}
	q1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(q1))) = lq + 1
fr:
	em = *(*int32)(unsafe.Add(a, uint32(b)+196))
	lr = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < lr {
		goto ca
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = ls
	if ls != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
ca:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ae
	lt = m.G5
	if c != 0 {
		bR = ae
		bS = e
		bT = lt
		bU = aL
		bV = i
		bW = ae
		bX = aK
		bY = ae
		bZ = g
		b0 = a2
		b1 = h
		b2 = ae
		goto aI
	}
	ar = ae
	as = e
	b3 = lt
	at = aL
	au = i
	av = ae
	aw = aK
	ax = ae
	ay = g
	az = a2
	aA = h
	aB = ae
	goto k
}
func Fn8711(m *base.Module, l0 int32) int32 {
	a := m.M
	var j2, c, j3, co, j4, j5, j6, cp, cq, bm, bn, cr, cs, ct, cu, cv int32
	var cw, bC, j7, j8, j9, ka, bD, cx, bE, cy, kb, cz, bF, kc, bG, kd int32
	var cA, bH, cB, cC, bI, cD, cE, bJ, t, a1, cF, cG, bK, ke, kf, ai int32
	var bo, J, kg, kh, cH, cI, ki, cJ, cK, bL, a2, kj, kk, bM, bp, bN int32
	var bO, bq, br, bP, bQ, bs, bR, kl, km, cL, cM, bt, kn, bu, cN, cO int32
	var ko, cP, cQ, bS, bv, cR, kp, cS, cT, bT, bU, cU, cV, cW, cX, cY int32
	var bV, a3, kq, kr, ks, cZ, a4, kt, c0, ku, c1, kv, c2, kw, c3, kx int32
	var c4, ky, a5, a6, c5, c6, c7, c8, c9, kz, da, kA, kB, kC, db, a7 int32
	var dc, dd, de, df, kD, kE, dg, kF, kG, kH, kI, bW, kJ, kK, kL, kM int32
	var bX, kN, kO, dh, kP, kQ, v, kR, bY, di, kS, kT, kU, K, kV, bZ int32
	var kW, kX, aj, dj, dk, kY, kZ, k0, dl, dm, bw, k1, k2, ak, dn, k3 int32
	var k4, k5, do, dp, dq, k6, k7, L, dr, k8, ds, al, dt, k9, la, lb int32
	var du, dv, dw, dx, b0, lc, ld, am, dy, le, lf, lg, dz, dA, bx, lh int32
	var li, an, dB, lj, lk, ll, dC, dD, dE, lm, ln, N, dF, lo, dG, ao int32
	var dH, lp, lq, lr, dI, dJ, dK, dL, dM, ls, lt, O, dN, lu, dO, ap int32
	var dP, lv, lw, lx, dQ, dR, dS, dT, b1, ly, lz, lA, lB, b2, lC, lD int32
	var lE, lF, b3, lG, lH, lI, lJ, b4, lK, lL, lM, lN, b5, lO, lP, lQ int32
	var lR, b6, lS, lT, lU, lV, b7, lW, lX, lY, lZ, d, r, by, l1, l2 int32
	var P, l3, l4, aq, l5, ar, dU, dV, dW, dX, dY, l6, l7, l8, dZ, d0 int32
	var b8, l9, ma, Q, d1, mb, mc, as, md, at, d2, d3, d4, d5, d6, me int32
	var mf, mg, d7, d8, d9, mh, mi, R, mj, mk, au, ea, ml, av, eb, ec int32
	var ed, ee, ef, mm, mn, mo, eg, eh, b9, mp, mq, S, ei, mr, ms, aw int32
	var mt, ax, ej, ek, el, em, en, mu, mv, mw, eo, ep, eq, mx, my, T int32
	var mz, mA, ay, er, mB, az, es, et, eu, ev, ew, mC, mD, mE, ex, ey int32
	var ca, mF, mG, U, ez, mH, mI, aA, mJ, aB, eA, eB, eC, eD, eE, mK int32
	var mL, mM, eF, eG, eH, mN, mO, V, mP, mQ, aC, eI, mR, aD, eJ, eK int32
	var eL, eM, eN, mS, mT, mU, eO, eP, cb, mV, mW, W, eQ, mX, mY, aE int32
	var mZ, aF, eR, eS, eT, eU, eV, m0, m1, m2, eW, eX, eY, m3, m4, X int32
	var m5, m6, aG, eZ, m7, aH, e0, e1, e2, e3, e4, m8, m9, na, e5, e6 int32
	var cc, nb, nc, Y, e7, nd, ne, aI, nf, aJ, e8, e9, fa, fb, fc, ng int32
	var nh, ni, fd, fe, ff, nj, nk, Z, nl, nm, aK, fg, nn, aL, fh, fi int32
	var fj, fk, fl, no, np, nq, fm, fn, cd, nr, ns, aa, fo, nt, nu, aM int32
	var nv, aN, fp, fq, fr, fs, ft, nw, nx, ny, fu, fv, bz, fw, nz, nA int32
	var nB, nC, nD, ab, nE, nF, aO, fx, nG, aP, fy, fz, fA, fB, fC, nH int32
	var nI, nJ, fD, fE, ce, nK, nL, ac, fF, nM, nN, aQ, nO, aR, fG, fH int32
	var fI, fJ, fK, nP, nQ, nR, fL, fM, nS, nT, aS, nU, nV, nW, aT, fN int32
	var fO, fP, fQ, nX, nY, nZ, fR, fS, n0, n1, aU, n2, n3, n4, aV, fT int32
	var fU, fV, fW, n5, n6, n7, fX, fY, n8, n9, aW, fZ, aX, f0, f1, f2 int32
	var f3, oa, ob, oc, f4, f5, cf, od, oe, ad, f6, of, og, aY, oh, aZ int32
	var f7, f8, f9, ga, gb, oi, oj, ok, gc, gd, ge, gf, ol, om, on, gg int32
	var gh, b, gi, q, gj, oo, op, oq, gk, gl, or, os, ot, gm, gn, ou int32
	var ov, ow, gp, gq, ox, oy, oz, gr, gs, oA, oB, oC, gt, gu, oD, oE int32
	var oF, gv, gw, oG, oH, oI, gx, gy, oJ, oK, oL, gz, gA, oM, oN, oO int32
	var gB, gC, oP, oQ, oR, gD, gE, oS, oT, oU, gF, gG, oV, oW, oX, gH int32
	var gI, oY, oZ, o0, gJ, gK, o1, o2, o3, gL, gM, o4, o5, o6, gN, gO int32
	var o7, o8, o9, gP, gQ, pa, pb, pc, gR, gS, pd, pe, pf, gT, gU, pg int32
	var ph, pi, gV, gW, pj, pk, pl, gX, gY, pm, pn, po, gZ, g0, pp, pq int32
	var pr, g1, g2, ps, pt, pu, g3, g4, pv, pw, px, g5, g6, py, pz, pA int32
	var g7, g8, pB, pC, pD, g9, ha, pE, pF, pG, hb, hc, pH, pI, pJ, hd int32
	var he, pK, pL, pM, hf, hg, pN, pO, pP, hh, hi, pQ, pR, pS, hj, hk int32
	var pT, pU, pV, hl, hm, pW, pX, pY, hn, ho, pZ, p0, p1, hp, hq, p2 int32
	var p3, p4, hr, hs, p5, p6, p7, ht, hu, p8, p9, qa, hv, hw, qb, qc int32
	var qd, hx, hy, qe, qf, qg, hz, hA, qh, qi, qj, hB, hC, qk, ql, qm int32
	var hD, hE, qn, qo, qp, hF, hG, qq, qr, qs, hH, hI, qt, qu, qv, hJ int32
	var hK, qw, qx, qy, hL, hM, qz, qA, qB, hN, hO, qC, qD, qE, hP, hQ int32
	var qF, qG, qH, hR, hS, qI, qJ, qK, hT, hU, qL, qM, qN, hV, hW, qO int32
	var qP, qQ, hX, hY, qR, qS, qT, hZ, h0, qU, qV, qW, h1, h2, qX, qY int32
	var qZ, h3, h4, q0, q1, q2, h5, h6, q3, q4, q5, h7, h8, q6, q7, q8 int32
	var h9, ia, q9, ra, rb, ib, ic, z, id, rc, rd, re, rf, ie, ig, rg int32
	var rh, ri, ih, ii, a8, rj, rk, rl, rm, A, rn, ro, cg, ij, ik, il int32
	var rp, rq, rr, im, in, a9, rs, rt, ru, rv, ae, rw, io, ip, rx, ry int32
	var rz, iq, ir, ba, rA, rB, rC, rD, af, rE, is, it, rF, rG, rH, iu int32
	var iv, bb, rI, rJ, rK, rL, ag, rM, ch, iw, rN, rO, rP, ix, iy, ci int32
	var rQ, rR, rS, j, bA, bc, rT, rU, rV, rW, u, iz, rX, cj, rY, rZ int32
	var iA, r0, r1, iB, r2, r3, r4, r5, r6, iC, r7, r8, iD, iE, iF, iG int32
	var iH, bd, r9, sa, sb, sc, B, sd, se, sf, sg, iI, sh, si, iJ, iK int32
	var iL, iM, iN, be, sj, sk, sl, sm, C, sn, so, sp, sq, iO, sr, ss int32
	var iP, iQ, iR, iS, iT, bf, st, su, sv, sw, D, sx, sy, sz, sA, iU int32
	var sB, sC, iV, iW, iX, iY, iZ, bg, sD, sE, sF, sG, E, sH, sI, sJ int32
	var sK, i0, sL, sM, i1, i2, i3, i4, i5, bh, sN, sO, sP, sQ, F, sR int32
	var sS, sT, sU, i6, sV, sW, i7, i8, i9, ja, jb, bi, sX, sY, sZ, s0 int32
	var G, s1, s2, s3, s4, jc, s5, s6, jd, je, jf, jg, jh, bj, s7, s8 int32
	var s9, ta, H, tb, tc, td, te, ji, tf, tg, jj, jk, jl, jm, jn, bk int32
	var th, ti, tj, tk, I, tl, tm, tn, to, jo, tp, tq, jp, jq, jr, js int32
	var jt, ju, tr, ts, ah, tt, jv, jw, tu, tv, tw, jx, jy, jz, jA, a0 int32
	var jB, jC, tx, ty, tz, jD, jE, bl, jF, s, jG, jH, jI, w, x, k int32
	var l, n, jJ, e, i, f, g, h, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var jS, tA, tB, tC, ck, cl, jT, jU, jV, jW, y, o, p, tD, jX, tE int32
	var tF, cm, jY, bB, tG, jZ, j0, tH, tI, tJ, tK, tL, tM, j1, cn int32
	var tN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kb, rn, rw, rE, rM, rX, sd, sn, sx, sH, sR, s1, tb, tl, tt
	j2 = m.G0
	c = j2 - 256
	m.G0 = c
	j3 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[110])))
	if co == 0 {
		goto aY
	}
	if co != l0 {
		goto aZ
	}
	cn = 0
m:
	m.G0 = c + 256
	return cn
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cp + 1
a0:
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[110]))) = l0
	bm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[111]))) = bm
	bn = 0
	if bm == bn {
		y = bn
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cr {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cr + 1
a1:
	cs = m.G1
	ct = m.Env.PyImport_AddModuleRef(m, cs+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[112]))) = ct
	if ct == 0 {
		y = bn
		goto e
	}
	cu = m.G1
	cv = m.Env.PyImport_AddModuleRef(m, cu+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[113]))) = cv
	if cv == 0 {
		y = bn
		goto e
	}
	cw = 0
	bC = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[110])))
	j8 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[112])))
	j9 = m.Env.PyObject_SetAttrString(m, j7, bC+83040, j8)
	a = m.M
	if j9 < cw {
		y = cw
		goto e
	}
	ka = m.G7
	bD = *(*int32)(unsafe.Add(a, uint32(ka)))
	if bD&-65536 == 51314688 {
		goto a2
	}
	cx = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(bD) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(bD)>>(uint(cx)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bE + 13903
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bE + 50801
	cy = c + 48
	kb = m.Env.PyOS_snprintf(m, cy, int32(200), bE+74492, c+cx)
	a = m.M
	cz = 1
	bF = 0
	kc = m.Env.PyErr_WarnEx(m, bF, cy, cz)
	a = m.M
	if kc < bF {
		o = cz
		p = bF
		goto c
	}
a2:
	bG = 0
	kd = m.G1
	cA = m.Env.PyTuple_New(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[114]))) = cA
	if cA == bG {
		y = bG
		goto e
	}
	bH = 0
	cB = m.G1
	cC = m.Env.PyBytes_FromStringAndSize(m, cB+98896, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[115]))) = cC
	if cC == bH {
		y = bH
		goto e
	}
	bI = 0
	cD = m.G1
	cE = m.Env.PyUnicode_FromStringAndSize(m, cD+98896, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[116]))) = cE
	if cE == bI {
		y = bI
		goto e
	}
	bJ = 0
	t = m.Env.PyBytes_FromStringAndSize(m, bJ, int32(5601))
	a = m.M
	if t == bJ {
		o = 1
		p = bJ
		goto c
	}
	a1 = t + 16
	cF = 0
	cG = cF
	bK = cF
a3:
	ke = m.G1
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ke+545936+bK))))
	ai = cG
	bo = kf | 65280
	J = bK + 1
a4:
	if bo&1 == 0 {
		goto a5
	}
	kg = m.G1
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg+545936+J))))
	*(*uint8)(unsafe.Add(a, uint32(a1+ai))) = uint8(kh)
	cH = 1
	bq = ai + cH
	br = J + cH
a6:
	if 5601 <= uint32(bq) {
		goto a7
	}
	if bo&512 == 0 {
		cG = bq
		bK = br
		goto a3
	}
	ai = bq
	bo = int32(uint32(bo) >> 1)
	J = br
	goto a4
aZ:
	j4 = m.G1
	j5 = m.G6
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	m.Env.PyErr_SetString(m, j6, j4+93219)
	a = m.M
	cn = -1
	goto m
g:
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[110])))
	if tM != 0 {
		goto a8
	}
	j1 = -1
a9:
	cn = j1
	goto m
c:
	tD = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[110])))
	if jX == 0 {
		goto ba
	}
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[111])))
	if p^1|base.B2i32(tF == 0) != 0 {
		bB = jX
		goto bb
	}
	cm = m.G1
	Fn8725(m, cm+13898, o, cm+801)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[110])))
	if jY == 0 {
		goto g
	}
	bB = jY
bb:
	tG = m.G1
	*(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[110]))) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jZ {
		goto g
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = j0
	if j0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto g
e:
	o = 1
	p = y
	goto c
a7:
	if br != 3381 {
		goto bc
	}
	bP = 0
	bQ = bP
	bs = bP
	bR = bP
bd:
	kl = m.G1
	km = int32(*(*uint16)(unsafe.Add(a, uint32(kl+544896+bs))))
	cL = km & 4095
	cM = 0
	bt = m.Env.PyUnicode_DecodeUTF8(m, a1+bQ, cL, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bt
	if bt == cM {
		bu = bt
		goto n
	}
	if uint32(bR) < 64 {
		bu = bt
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = kn
n:
	if bu != 0 {
		goto be
	}
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto o
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cO
	if cO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	y = 0
	goto e
a5:
	cI = J + 2
	ki = m.G1
	cJ = ki + 545936 + J
	cK = int32(*(*int8)(unsafe.Add(a, uint32(cJ))))
	bL = cK & 255
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+1))))
	if cK <= -1 {
		goto bf
	}
	bM = cI
	bp = a2
	bN = bL
p:
	bO = bp + 3
	if bO == 0 {
		goto bg
	}
	base.MemoryCopy(m, a1+ai, a1+(ai-(bN+bp))+-3, bO)
bg:
	bq = bO + ai
	br = bM
	goto a6
bf:
	if !(base.I32_extend8_s(a2) < 0) {
		bM = cI
		bp = a2 & 31
		bN = a2<<2&384 + bL
		goto p
	}
	kj = m.G1
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj+545936+J+2))))
	bM = J + 3
	bp = kk
	bN = a2<<7&16256 + bL
	goto p
q:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = jV
	p = jW
	goto c
bc:
	tA = m.G1
	tB = m.G6
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	m.Env.PyErr_SetString(m, tC, tA+73750)
	a = m.M
	ck = 0
	cl = 1
	jT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jT {
		o = cl
		p = ck
		goto c
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jU
	if jU != 0 {
		o = cl
		p = ck
		goto c
	}
	jV = cl
	jW = ck
	goto q
bh:
	bS = cP
	bv = -52
bi:
	cR = m.G1
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(cR+545872+bv+52))))
	cS = kp & 511
	cT = m.Env.PyBytes_FromStringAndSize(m, a1+bS, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR+843972+bv+1196))) = cT
	if cT != 0 {
		goto bj
	}
	bT = 0
	bU = 1
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		o = bU
		p = bT
		goto c
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV == 0 {
		jV = bU
		jW = bT
		goto q
	}
	o = bU
	p = bT
	goto c
be:
	ko = m.G1
	*(*int32)(unsafe.Add(a, uint32(ko+843972+bs+176))) = bu
	cP = bQ + cL
	cQ = bR + 1
	if cQ != 242 {
		bQ = cP
		bs = bs + 4
		bR = cQ
		goto bd
	}
	goto bh
bk:
	cX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cX {
		goto r
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cY
	if cY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bV = 176
bl:
	a3 = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq+843972+bV)))
	ks = m.Env.PyObject_Hash(m, kr)
	a = m.M
	if ks == -1 {
		y = a3
		goto e
	}
	cZ = bV + 4
	if cZ != 1196 {
		bV = cZ
		goto bl
	}
	a4 = 1
	kt = m.G1
	c0 = m.Env.PyLong_FromLong(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[117]))) = c0
	if c0 == 0 {
		o = a4
		p = a3
		goto c
	}
	ku = m.G1
	c1 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[118]))) = c1
	if c1 == 0 {
		o = a4
		p = a3
		goto c
	}
	kv = m.G1
	c2 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[119]))) = c2
	if c2 == 0 {
		o = a4
		p = a3
		goto c
	}
	kw = m.G1
	c3 = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[120]))) = c3
	if c3 == 0 {
		o = a4
		p = a3
		goto c
	}
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx != 0 {
		goto h
	}
	c4 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if c4 == 0 {
		goto j
	}
	ky = m.G1
	a5 = m.Env.PyUnicode_FromStringAndSize(m, ky+89535, int32(9))
	a = m.M
	if a5 == 0 {
		goto j
	}
	a6 = m.Env.PyObject_GetItem(m, c4, a5)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c5 {
		goto s
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = c6
	if c6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
s:
	if a6 == 0 {
		goto j
	}
	c7 = m.Env.PyObject_IsTrue(m, a6)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c8 {
		goto t
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = c9
	if c9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	if c7 == -1 {
		goto j
	}
	kz = m.G1
	*(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[121]))) = c7
bm:
	kC = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = kC
	db = 1
	a7 = m.Env.PyTuple_Pack(m, db, c)
	a = m.M
	if a7 == 0 {
		goto bn
	}
	dc = m.G1
	dd = Fn8712(m, 0, dc+749840, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[122]))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < de {
		dg = dd
		goto bo
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = df
	if df != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bp:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[122])))
	dg = kE
bo:
	if dg != 0 {
		goto u
	}
bn:
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF == 0 {
		goto u
	}
	o = db
	p = 1
	goto c
bj:
	cW = bv + 4
	if cW != 0 {
		bS = bS + cS
		bv = cW
		goto bi
	}
	goto bk
h:
	jS = 1
	o = jS
	p = jS
	goto c
j:
	da = 1
	kA = m.G1
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[121]))) = da
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto bm
	}
	o = da
	p = 1
	goto c
u:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG != 0 {
		goto h
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[123])))
	if kI == 0 {
		goto bq
	}
	bW = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[110])))
	kK = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[124])))
	kL = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[125])))
	kM = m.Env.PyObject_SetAttr(m, kJ, kK, kL)
	a = m.M
	if kM < 0 {
		goto h
	}
bq:
	bX = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bX == 0 {
		goto h
	}
	kN = m.G1
	kO = m.Env.PyDict_GetItemString(m, bX, kN+13903)
	a = m.M
	if kO != 0 {
		goto br
	}
	dh = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[110])))
	kQ = m.Env.PyDict_SetItemString(m, bX, dh+13903, kP)
	a = m.M
	if kQ < 0 {
		goto h
	}
br:
	v = m.G1
	kR = m.G20
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126]))) = kR
	bY = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127]))) = bY
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128]))) = bY
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129]))) = bY
	di = v + 845076
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130]))) = di
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131]))) = v + 845108
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[132]))) = di
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133]))) = v + 844996
	kS = Fn8713(m)
	a = m.M
	if kS < 0 {
		goto h
	}
	kT = Fn8714(m)
	a = m.M
	if kT < 0 {
		goto h
	}
	kU = Fn8715(m)
	a = m.M
	if kU < 0 {
		goto h
	}
	K = 1
	kV = Fn8716(m)
	a = m.M
	if kV < 0 {
		y = K
		goto e
	}
	bZ = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kX
	tN = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = tN
	aj = Fn8717(m, c+48, 4)
	a = m.M
	if aj == 0 {
		o = 5
		p = K
		goto c
	}
	dj = 0
	dk = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[111])))
	kZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[137])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, aj)
	a = m.M
	if dj <= k0 {
		goto bs
	}
	k = 5
	l = aj
	n = dj
b:
	jJ = 0
	e = k
	i = l
	f = n
	g = jJ
	h = jJ
a:
	jK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jK {
		goto v
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jL
	if jL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if f == 0 {
		goto k
	}
	jM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jM {
		goto k
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jN
	if jN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	jO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jO {
		goto l
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jP
	if jP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		o = e
		p = K
		goto c
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jQ {
		o = e
		p = K
		goto c
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jR
	if jR != 0 {
		o = e
		p = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = e
	p = K
	goto c
bs:
	dl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dl {
		goto w
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dm
	if dm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	bw = 0
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[138])))
	ak = Fn8718(m, k2, bw, bw)
	a = m.M
	if ak == 0 {
		o = 12
		p = K
		goto c
	}
	dn = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[111])))
	k4 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[138])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, ak)
	a = m.M
	if !(0 <= k5) {
		k = 12
		l = ak
		n = bw
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < do {
		goto x
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dp
	if dp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
x:
	dq = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[140])))
	L = Fn8718(m, k7, c+48, 1)
	a = m.M
	if L == 0 {
		o = 13
		p = 1
		goto c
	}
	dr = 13
	k8 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[139])))
	al = Fn8719(m, L, ds)
	a = m.M
	if al == 0 {
		k = dr
		l = L
		n = bw
		goto b
	}
	dt = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[111])))
	lb = m.Env.PyDict_SetItem(m, la, ds, al)
	a = m.M
	if !(dt <= lb) {
		e = dr
		i = L
		f = al
		g = dt
		h = 0
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < du {
		goto y
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dv
	if dv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	dw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dw {
		goto z
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dx
	if dx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	b0 = 0
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[141])))
	am = Fn8718(m, ld, b0, b0)
	a = m.M
	if am == 0 {
		o = 15
		p = 1
		goto c
	}
	dy = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[111])))
	lf = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[142])))
	lg = m.Env.PyDict_SetItem(m, le, lf, am)
	a = m.M
	if !(0 <= lg) {
		k = 15
		l = am
		n = b0
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dz {
		goto A
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dA
	if dA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	bx = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[143])))
	an = Fn8718(m, li, bx, bx)
	a = m.M
	if an == 0 {
		o = 16
		p = 1
		goto c
	}
	dB = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[111])))
	lk = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[142])))
	ll = m.Env.PyDict_SetItem(m, lj, lk, an)
	a = m.M
	if !(0 <= ll) {
		k = 16
		l = an
		n = bx
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dC {
		goto B
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dD
	if dD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
B:
	dE = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[142])))
	N = Fn8718(m, ln, c+48, 1)
	a = m.M
	if N == 0 {
		o = 18
		p = 1
		goto c
	}
	dF = 18
	lo = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[144])))
	ao = Fn8719(m, N, dG)
	a = m.M
	if ao == 0 {
		k = dF
		l = N
		n = bx
		goto b
	}
	dH = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[111])))
	lr = m.Env.PyDict_SetItem(m, lq, dG, ao)
	a = m.M
	if !(dH <= lr) {
		e = dF
		i = N
		f = ao
		g = dH
		h = 0
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dI {
		goto C
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dJ
	if dJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dK {
		goto D
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	if dL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	dM = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[146])))
	O = Fn8718(m, lt, c+48, 1)
	a = m.M
	if O == 0 {
		o = 19
		p = 1
		goto c
	}
	dN = 19
	lu = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[145])))
	ap = Fn8719(m, O, dO)
	a = m.M
	if ap == 0 {
		w = dN
		x = O
		goto f
	}
	dP = 0
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[111])))
	lx = m.Env.PyDict_SetItem(m, lw, dO, ap)
	a = m.M
	if dP <= lx {
		goto bt
	}
	e = dN
	i = O
	f = ap
	g = dP
	h = 0
	goto a
f:
	k = w
	l = x
	n = 0
	goto b
bt:
	dQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dQ {
		goto E
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dR
	if dR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	dS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dS {
		goto F
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dT
	if dT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	b1 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[111])))
	lz = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[147])))
	lA = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[117])))
	lB = m.Env.PyDict_SetItem(m, ly, lz, lA)
	a = m.M
	if !(0 <= lB) {
		o = 23
		p = 1
		goto c
	}
	b2 = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[111])))
	lD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[148])))
	lE = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[118])))
	lF = m.Env.PyDict_SetItem(m, lC, lD, lE)
	a = m.M
	if !(0 <= lF) {
		o = 24
		p = 1
		goto c
	}
	b3 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[111])))
	lH = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[149])))
	lI = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[119])))
	lJ = m.Env.PyDict_SetItem(m, lG, lH, lI)
	a = m.M
	if !(0 <= lJ) {
		o = 25
		p = 1
		goto c
	}
	b4 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[111])))
	lL = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[150])))
	lM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[120])))
	lN = m.Env.PyDict_SetItem(m, lK, lL, lM)
	a = m.M
	if !(0 <= lN) {
		o = 28
		p = 1
		goto c
	}
	b5 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[111])))
	lP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[151])))
	lQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[152])))
	lR = m.Env.PyDict_SetItem(m, lO, lP, lQ)
	a = m.M
	if !(0 <= lR) {
		o = 30
		p = 1
		goto c
	}
	b6 = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[111])))
	lT = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[153])))
	lU = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[154])))
	lV = m.Env.PyDict_SetItem(m, lS, lT, lU)
	a = m.M
	if !(0 <= lV) {
		o = 31
		p = 1
		goto c
	}
	b7 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[111])))
	lX = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[155])))
	lY = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[156])))
	lZ = m.Env.PyDict_SetItem(m, lW, lX, lY)
	a = m.M
	if !(0 <= lZ) {
		o = 32
		p = 1
		goto c
	}
	d = m.Env.X_PyDict_NewPresized(m, int32(19))
	a = m.M
	if d == 0 {
		o = 38
		p = 1
		goto c
	}
	r = 38
	by = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[147])))
	P = Fn8720(m, l2)
	a = m.M
	if P == by {
		jH = by
		goto G
	}
	l3 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[147])))
	aq = Fn8720(m, l4)
	a = m.M
	if aq != 0 {
		goto bu
	}
	e = r
	i = d
	f = P
	g = 0
	h = by
	goto a
G:
	jI = 0
	e = r
	i = d
	f = jI
	g = jI
	h = jH
	goto a
bu:
	l5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	ar = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if ar == 0 {
		e = r
		i = d
		f = P
		g = aq
		h = by
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dU {
		goto H
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dV
	if dV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	dW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
I:
	dY = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[157])))
	l8 = m.Env.PyDict_SetItem(m, d, l7, ar)
	a = m.M
	if !(dY <= l8) {
		e = r
		i = d
		f = dY
		g = 0
		h = ar
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	b8 = 0
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[147])))
	Q = Fn8720(m, ma)
	a = m.M
	if Q == 0 {
		d1 = 0
		e = 39
		i = d
		f = b8
		g = d1
		h = d1
		goto a
	}
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[147])))
	as = Fn8720(m, mc)
	a = m.M
	if as == 0 {
		e = 39
		i = d
		f = b8
		g = 0
		h = Q
		goto a
	}
	md = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = md
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	at = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if at == 0 {
		e = 39
		i = d
		f = b8
		g = as
		h = Q
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d2 {
		goto K
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3
	if d3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	d4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d4 {
		goto L
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d5
	if d5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	d6 = 0
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[158])))
	mg = m.Env.PyDict_SetItem(m, d, mf, at)
	a = m.M
	if !(d6 <= mg) {
		e = r
		i = d
		f = at
		g = d6
		h = 0
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d7 {
		goto M
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d8
	if d8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	d9 = 0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[147])))
	R = Fn8720(m, mi)
	a = m.M
	if R != 0 {
		goto bv
	}
	ea = 0
bw:
	e = 40
	i = d
	f = ea
	g = 0
	h = d9
	goto a
bx:
	ml = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ml
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R
	av = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if av != 0 {
		goto by
	}
	e = 40
	i = d
	f = R
	g = au
	h = d9
	goto a
bv:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[147])))
	au = Fn8720(m, mk)
	a = m.M
	if au != 0 {
		goto bx
	}
	ea = R
	goto bw
by:
	eb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eb {
		goto N
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ec
	if ec != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	ed = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ed {
		goto O
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ee
	if ee != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	ef = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[159])))
	mo = m.Env.PyDict_SetItem(m, d, mn, av)
	a = m.M
	if !(ef <= mo) {
		e = r
		i = d
		f = ef
		g = 0
		h = av
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eg {
		goto P
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eh
	if eh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	b9 = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[147])))
	S = Fn8720(m, mq)
	a = m.M
	if S == 0 {
		ei = 0
		e = 41
		i = d
		f = b9
		g = ei
		h = ei
		goto a
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[147])))
	aw = Fn8720(m, ms)
	a = m.M
	if aw == 0 {
		e = 41
		i = d
		f = b9
		g = 0
		h = S
		goto a
	}
	mt = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mt
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S
	ax = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if ax == 0 {
		e = 41
		i = d
		f = b9
		g = aw
		h = S
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ej {
		goto Q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ek
	if ek != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	el = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < el {
		goto R
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = em
	if em != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
R:
	en = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[160])))
	mw = m.Env.PyDict_SetItem(m, d, mv, ax)
	a = m.M
	if !(en <= mw) {
		e = r
		i = d
		f = ax
		g = en
		h = 0
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eo {
		goto S
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ep
	if ep != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
S:
	eq = 0
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[147])))
	T = Fn8720(m, my)
	a = m.M
	if T != 0 {
		goto bz
	}
	er = 0
bA:
	e = 46
	i = d
	f = er
	g = 0
	h = eq
	goto a
bB:
	mB = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mB
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = T
	az = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if az != 0 {
		goto bC
	}
	e = 46
	i = d
	f = T
	g = ay
	h = eq
	goto a
bz:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[147])))
	ay = Fn8720(m, mA)
	a = m.M
	if ay != 0 {
		goto bB
	}
	er = T
	goto bA
bC:
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	eu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eu {
		goto U
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ev
	if ev != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
U:
	ew = 0
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[161])))
	mE = m.Env.PyDict_SetItem(m, d, mD, az)
	a = m.M
	if !(ew <= mE) {
		e = r
		i = d
		f = ew
		g = 0
		h = az
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ex {
		goto V
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ey
	if ey != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
V:
	ca = 0
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[147])))
	U = Fn8720(m, mG)
	a = m.M
	if U == 0 {
		ez = 0
		e = 47
		i = d
		f = ca
		g = ez
		h = ez
		goto a
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[147])))
	aA = Fn8720(m, mI)
	a = m.M
	if aA == 0 {
		e = 47
		i = d
		f = ca
		g = 0
		h = U
		goto a
	}
	mJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mJ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = U
	aB = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aB == 0 {
		e = 47
		i = d
		f = ca
		g = aA
		h = U
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	eC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
X:
	eE = 0
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[162])))
	mM = m.Env.PyDict_SetItem(m, d, mL, aB)
	a = m.M
	if !(eE <= mM) {
		e = r
		i = d
		f = aB
		g = eE
		h = 0
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eF {
		goto Y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eG
	if eG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Y:
	eH = 0
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[147])))
	V = Fn8720(m, mO)
	a = m.M
	if V != 0 {
		goto bD
	}
	eI = 0
bE:
	e = 49
	i = d
	f = eI
	g = 0
	h = eH
	goto a
bF:
	mR = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mR
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V
	aD = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aD != 0 {
		goto bG
	}
	e = 49
	i = d
	f = V
	g = aC
	h = eH
	goto a
bD:
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[147])))
	aC = Fn8720(m, mQ)
	a = m.M
	if aC != 0 {
		goto bF
	}
	eI = V
	goto bE
bG:
	eJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eJ {
		goto Z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eK
	if eK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Z:
	eL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eL {
		goto aa
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eM
	if eM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	eN = 0
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[163])))
	mU = m.Env.PyDict_SetItem(m, d, mT, aD)
	a = m.M
	if !(eN <= mU) {
		e = r
		i = d
		f = eN
		g = 0
		h = aD
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eO {
		goto ab
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eP
	if eP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ab:
	cb = 0
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[147])))
	W = Fn8720(m, mW)
	a = m.M
	if W == 0 {
		eQ = 0
		e = 50
		i = d
		f = cb
		g = eQ
		h = eQ
		goto a
	}
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[147])))
	aE = Fn8720(m, mY)
	a = m.M
	if aE == 0 {
		e = 50
		i = d
		f = cb
		g = 0
		h = W
		goto a
	}
	mZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mZ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = W
	aF = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aF == 0 {
		e = 50
		i = d
		f = cb
		g = aE
		h = W
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	eT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eT {
		goto ad
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eU
	if eU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ad:
	eV = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[164])))
	m2 = m.Env.PyDict_SetItem(m, d, m1, aF)
	a = m.M
	if !(eV <= m2) {
		e = r
		i = d
		f = aF
		g = eV
		h = 0
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eW {
		goto ae
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eX
	if eX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ae:
	eY = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[147])))
	X = Fn8720(m, m4)
	a = m.M
	if X != 0 {
		goto bH
	}
	eZ = 0
bI:
	e = 51
	i = d
	f = eZ
	g = 0
	h = eY
	goto a
bJ:
	m7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = m7
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	aH = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aH != 0 {
		goto bK
	}
	e = 51
	i = d
	f = X
	g = aG
	h = eY
	goto a
bH:
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[147])))
	aG = Fn8720(m, m6)
	a = m.M
	if aG != 0 {
		goto bJ
	}
	eZ = X
	goto bI
bK:
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto af
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	e2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e2 {
		goto ag
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e3
	if e3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ag:
	e4 = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[165])))
	na = m.Env.PyDict_SetItem(m, d, m9, aH)
	a = m.M
	if !(e4 <= na) {
		e = r
		i = d
		f = e4
		g = 0
		h = aH
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	cc = 0
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[147])))
	Y = Fn8720(m, nc)
	a = m.M
	if Y == 0 {
		e7 = 0
		e = 52
		i = d
		f = cc
		g = e7
		h = e7
		goto a
	}
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[147])))
	aI = Fn8720(m, ne)
	a = m.M
	if aI == 0 {
		e = 52
		i = d
		f = cc
		g = 0
		h = Y
		goto a
	}
	nf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nf
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Y
	aJ = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aJ == 0 {
		e = 52
		i = d
		f = cc
		g = aI
		h = Y
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e8 {
		goto ai
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e9
	if e9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	fa = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fa {
		goto aj
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fb
	if fb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aj:
	fc = 0
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[166])))
	ni = m.Env.PyDict_SetItem(m, d, nh, aJ)
	a = m.M
	if !(fc <= ni) {
		e = r
		i = d
		f = aJ
		g = fc
		h = 0
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fd {
		goto ak
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fe
	if fe != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	ff = 0
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[147])))
	Z = Fn8720(m, nk)
	a = m.M
	if Z != 0 {
		goto bL
	}
	fg = 0
bM:
	e = 53
	i = d
	f = fg
	g = 0
	h = ff
	goto a
bN:
	nn = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nn
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	aL = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aL != 0 {
		goto bO
	}
	e = 53
	i = d
	f = Z
	g = aK
	h = ff
	goto a
bL:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[147])))
	aK = Fn8720(m, nm)
	a = m.M
	if aK != 0 {
		goto bN
	}
	fg = Z
	goto bM
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	fj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fj {
		goto am
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fk
	if fk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
am:
	fl = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[167])))
	nq = m.Env.PyDict_SetItem(m, d, np, aL)
	a = m.M
	if !(fl <= nq) {
		e = r
		i = d
		f = fl
		g = 0
		h = aL
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fm {
		goto an
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fn
	if fn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
an:
	cd = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[147])))
	aa = Fn8720(m, ns)
	a = m.M
	if aa == 0 {
		fo = 0
		e = 54
		i = d
		f = cd
		g = fo
		h = fo
		goto a
	}
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[147])))
	aM = Fn8720(m, nu)
	a = m.M
	if aM == 0 {
		e = 54
		i = d
		f = cd
		g = 0
		h = aa
		goto a
	}
	nv = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nv
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aa
	aN = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aN == 0 {
		e = 54
		i = d
		f = cd
		g = aM
		h = aa
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fp {
		goto ao
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fq
	if fq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ao:
	fr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fr {
		goto ap
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fs
	if fs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	ft = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[168])))
	ny = m.Env.PyDict_SetItem(m, d, nx, aN)
	a = m.M
	if !(ft <= ny) {
		e = r
		i = d
		f = aN
		g = ft
		h = 0
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		goto aq
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fv
	if fv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aq:
	bz = 0
	fw = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[152])))
	nA = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[169])))
	nB = m.Env.PyDict_SetItem(m, d, nz, nA)
	a = m.M
	if nB < bz {
		jH = bz
		goto G
	}
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[148])))
	ab = Fn8720(m, nD)
	a = m.M
	if ab != 0 {
		goto bP
	}
	fx = 0
bQ:
	e = 56
	i = d
	f = fx
	g = 0
	h = bz
	goto a
bR:
	nG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nG
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ab
	aP = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aP != 0 {
		goto bS
	}
	e = 56
	i = d
	f = ab
	g = aO
	h = bz
	goto a
bP:
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[148])))
	aO = Fn8720(m, nF)
	a = m.M
	if aO != 0 {
		goto bR
	}
	fx = ab
	goto bQ
bS:
	fy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fy {
		goto ar
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fz
	if fz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ar:
	fA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fA {
		goto as
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fB
	if fB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
as:
	fC = 0
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[170])))
	nJ = m.Env.PyDict_SetItem(m, d, nI, aP)
	a = m.M
	if !(fC <= nJ) {
		e = r
		i = d
		f = fC
		g = 0
		h = aP
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fD {
		goto at
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fE
	if fE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
at:
	ce = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[148])))
	ac = Fn8720(m, nL)
	a = m.M
	if ac == 0 {
		fF = 0
		e = 57
		i = d
		f = ce
		g = fF
		h = fF
		goto a
	}
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[148])))
	aQ = Fn8720(m, nN)
	a = m.M
	if aQ == 0 {
		e = 57
		i = d
		f = ce
		g = 0
		h = ac
		goto a
	}
	nO = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nO
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	aR = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aR == 0 {
		e = 57
		i = d
		f = ce
		g = aQ
		h = ac
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fG {
		goto au
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fH
	if fH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
au:
	fI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fI {
		goto av
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fJ
	if fJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
av:
	fK = 0
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[171])))
	nR = m.Env.PyDict_SetItem(m, d, nQ, aR)
	a = m.M
	if !(fK <= nR) {
		e = r
		i = d
		f = aR
		g = fK
		h = 0
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fL {
		goto aw
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fM
	if fM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aw:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[148])))
	aS = Fn8720(m, nT)
	a = m.M
	if aS != 0 {
		goto bT
	}
	fN = 0
bU:
	e = 58
	i = d
	f = fN
	g = 0
	h = 0
	goto a
bV:
	fO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fO {
		goto ax
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fP
	if fP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ax:
	fQ = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[172])))
	nZ = m.Env.PyDict_SetItem(m, d, nY, aT)
	a = m.M
	if fQ <= nZ {
		goto bW
	}
	e = r
	i = d
	f = fQ
	g = aT
	h = 0
	goto a
bT:
	nU = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nU
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aS
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nW
	aT = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aT != 0 {
		goto bV
	}
	fN = aS
	goto bU
bW:
	fR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fR {
		goto ay
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fS
	if fS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ay:
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[148])))
	aU = Fn8720(m, n1)
	a = m.M
	if aU != 0 {
		goto bX
	}
	fT = 0
bY:
	e = 59
	i = d
	f = 0
	g = fT
	h = 0
	goto a
bZ:
	fU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fU {
		goto az
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fV
	if fV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
az:
	fW = 0
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[174])))
	n7 = m.Env.PyDict_SetItem(m, d, n6, aV)
	a = m.M
	if fW <= n7 {
		goto b0
	}
	e = r
	i = d
	f = aV
	g = fW
	h = 0
	goto a
bX:
	n2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aU
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n4
	aV = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aV != 0 {
		goto bZ
	}
	fT = aU
	goto bY
b0:
	fX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fX {
		goto aA
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fY
	if fY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aA:
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[148])))
	aW = Fn8720(m, n9)
	a = m.M
	if aW != 0 {
		goto b1
	}
	f0 = 0
b2:
	e = 60
	i = d
	f = f0
	g = 0
	h = 0
	goto a
b3:
	f1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f1 {
		goto aB
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f2
	if f2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aB:
	f3 = 0
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[173])))
	oc = m.Env.PyDict_SetItem(m, d, ob, aX)
	a = m.M
	if f3 <= oc {
		goto b4
	}
	e = r
	i = d
	f = f3
	g = aX
	h = 0
	goto a
b1:
	fZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fZ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fZ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aW
	aX = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aX != 0 {
		goto b3
	}
	f0 = aW
	goto b2
b4:
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto aC
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f5
	if f5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aC:
	cf = 0
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[148])))
	ad = Fn8720(m, oe)
	a = m.M
	if ad == 0 {
		f6 = 0
		e = 61
		i = d
		f = f6
		g = f6
		h = cf
		goto a
	}
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[148])))
	aY = Fn8720(m, og)
	a = m.M
	if aY == 0 {
		e = 61
		i = d
		f = 0
		g = ad
		h = cf
		goto a
	}
	oh = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = oh
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	aZ = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aZ == 0 {
		e = 61
		i = d
		f = aY
		g = ad
		h = cf
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f7 {
		goto aD
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f8
	if f8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	f9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f9 {
		goto aE
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ga
	if ga != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aE:
	gb = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[175])))
	ok = m.Env.PyDict_SetItem(m, d, oj, aZ)
	a = m.M
	if !(gb <= ok) {
		e = r
		i = d
		f = gb
		g = 0
		h = aZ
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gc {
		goto aF
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gd
	if gd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aF:
	ge = 0
	gf = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[111])))
	om = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[176])))
	on = m.Env.PyDict_SetItem(m, ol, om, d)
	a = m.M
	if !(ge <= on) {
		k = 36
		l = d
		n = ge
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gg {
		goto aG
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gh
	if gh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	b = m.Env.X_PyDict_NewPresized(m, int32(57))
	a = m.M
	if b == 0 {
		o = 66
		p = 1
		goto c
	}
	gi = 0
	q = 66
	gj = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[177])))
	op = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[152])))
	oq = m.Env.PyDict_SetItem(m, b, oo, op)
	a = m.M
	if oq < gi {
		k = q
		l = b
		n = gi
		goto b
	}
	gk = 0
	gl = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[178])))
	os = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[179])))
	ot = m.Env.PyDict_SetItem(m, b, or, os)
	a = m.M
	if ot < gk {
		k = q
		l = b
		n = gk
		goto b
	}
	gm = 0
	gn = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[180])))
	ov = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[181])))
	ow = m.Env.PyDict_SetItem(m, b, ou, ov)
	a = m.M
	if ow < gm {
		k = q
		l = b
		n = gm
		goto b
	}
	gp = 0
	gq = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[182])))
	oy = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[183])))
	oz = m.Env.PyDict_SetItem(m, b, ox, oy)
	a = m.M
	if oz < gp {
		k = q
		l = b
		n = gp
		goto b
	}
	gr = 0
	gs = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[184])))
	oB = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[185])))
	oC = m.Env.PyDict_SetItem(m, b, oA, oB)
	a = m.M
	if oC < gr {
		k = q
		l = b
		n = gr
		goto b
	}
	gt = 0
	gu = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[186])))
	oE = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[187])))
	oF = m.Env.PyDict_SetItem(m, b, oD, oE)
	a = m.M
	if oF < gt {
		k = q
		l = b
		n = gt
		goto b
	}
	gv = 0
	gw = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[188])))
	oH = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[189])))
	oI = m.Env.PyDict_SetItem(m, b, oG, oH)
	a = m.M
	if oI < gv {
		k = q
		l = b
		n = gv
		goto b
	}
	gx = 0
	gy = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[190])))
	oK = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[167])))
	oL = m.Env.PyDict_SetItem(m, b, oJ, oK)
	a = m.M
	if oL < gx {
		k = q
		l = b
		n = gx
		goto b
	}
	gz = 0
	gA = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[191])))
	oN = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[192])))
	oO = m.Env.PyDict_SetItem(m, b, oM, oN)
	a = m.M
	if oO < gz {
		k = q
		l = b
		n = gz
		goto b
	}
	gB = 0
	gC = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[193])))
	oQ = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[194])))
	oR = m.Env.PyDict_SetItem(m, b, oP, oQ)
	a = m.M
	if oR < gB {
		k = q
		l = b
		n = gB
		goto b
	}
	gD = 0
	gE = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[195])))
	oT = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[196])))
	oU = m.Env.PyDict_SetItem(m, b, oS, oT)
	a = m.M
	if oU < gD {
		k = q
		l = b
		n = gD
		goto b
	}
	gF = 0
	gG = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[197])))
	oW = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[198])))
	oX = m.Env.PyDict_SetItem(m, b, oV, oW)
	a = m.M
	if oX < gF {
		k = q
		l = b
		n = gF
		goto b
	}
	gH = 0
	gI = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[199])))
	oZ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[200])))
	o0 = m.Env.PyDict_SetItem(m, b, oY, oZ)
	a = m.M
	if o0 < gH {
		k = q
		l = b
		n = gH
		goto b
	}
	gJ = 0
	gK = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[201])))
	o2 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[202])))
	o3 = m.Env.PyDict_SetItem(m, b, o1, o2)
	a = m.M
	if o3 < gJ {
		k = q
		l = b
		n = gJ
		goto b
	}
	gL = 0
	gM = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[203])))
	o5 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[204])))
	o6 = m.Env.PyDict_SetItem(m, b, o4, o5)
	a = m.M
	if o6 < gL {
		k = q
		l = b
		n = gL
		goto b
	}
	gN = 0
	gO = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[205])))
	o8 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[206])))
	o9 = m.Env.PyDict_SetItem(m, b, o7, o8)
	a = m.M
	if o9 < gN {
		k = q
		l = b
		n = gN
		goto b
	}
	gP = 0
	gQ = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[207])))
	pb = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[208])))
	pc = m.Env.PyDict_SetItem(m, b, pa, pb)
	a = m.M
	if pc < gP {
		k = q
		l = b
		n = gP
		goto b
	}
	gR = 0
	gS = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[209])))
	pe = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[210])))
	pf = m.Env.PyDict_SetItem(m, b, pd, pe)
	a = m.M
	if pf < gR {
		k = q
		l = b
		n = gR
		goto b
	}
	gT = 0
	gU = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[211])))
	ph = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[212])))
	pi = m.Env.PyDict_SetItem(m, b, pg, ph)
	a = m.M
	if pi < gT {
		k = q
		l = b
		n = gT
		goto b
	}
	gV = 0
	gW = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[213])))
	pk = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[214])))
	pl = m.Env.PyDict_SetItem(m, b, pj, pk)
	a = m.M
	if pl < gV {
		k = q
		l = b
		n = gV
		goto b
	}
	gX = 0
	gY = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[215])))
	pn = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[216])))
	po = m.Env.PyDict_SetItem(m, b, pm, pn)
	a = m.M
	if po < gX {
		k = q
		l = b
		n = gX
		goto b
	}
	gZ = 0
	g0 = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[217])))
	pq = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[218])))
	pr = m.Env.PyDict_SetItem(m, b, pp, pq)
	a = m.M
	if pr < gZ {
		k = q
		l = b
		n = gZ
		goto b
	}
	g1 = 0
	g2 = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[219])))
	pt = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[220])))
	pu = m.Env.PyDict_SetItem(m, b, ps, pt)
	a = m.M
	if pu < g1 {
		k = q
		l = b
		n = g1
		goto b
	}
	g3 = 0
	g4 = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[221])))
	pw = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[222])))
	px = m.Env.PyDict_SetItem(m, b, pv, pw)
	a = m.M
	if px < g3 {
		k = q
		l = b
		n = g3
		goto b
	}
	g5 = 0
	g6 = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[223])))
	pz = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[224])))
	pA = m.Env.PyDict_SetItem(m, b, py, pz)
	a = m.M
	if pA < g5 {
		k = q
		l = b
		n = g5
		goto b
	}
	g7 = 0
	g8 = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[225])))
	pC = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[226])))
	pD = m.Env.PyDict_SetItem(m, b, pB, pC)
	a = m.M
	if pD < g7 {
		k = q
		l = b
		n = g7
		goto b
	}
	g9 = 0
	ha = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[227])))
	pF = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[228])))
	pG = m.Env.PyDict_SetItem(m, b, pE, pF)
	a = m.M
	if pG < g9 {
		k = q
		l = b
		n = g9
		goto b
	}
	hb = 0
	hc = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[229])))
	pI = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[230])))
	pJ = m.Env.PyDict_SetItem(m, b, pH, pI)
	a = m.M
	if pJ < hb {
		k = q
		l = b
		n = hb
		goto b
	}
	hd = 0
	he = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[231])))
	pL = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[232])))
	pM = m.Env.PyDict_SetItem(m, b, pK, pL)
	a = m.M
	if pM < hd {
		k = q
		l = b
		n = hd
		goto b
	}
	hf = 0
	hg = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[233])))
	pO = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[234])))
	pP = m.Env.PyDict_SetItem(m, b, pN, pO)
	a = m.M
	if pP < hf {
		k = q
		l = b
		n = hf
		goto b
	}
	hh = 0
	hi = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[235])))
	pR = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[236])))
	pS = m.Env.PyDict_SetItem(m, b, pQ, pR)
	a = m.M
	if pS < hh {
		k = q
		l = b
		n = hh
		goto b
	}
	hj = 0
	hk = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[237])))
	pU = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[238])))
	pV = m.Env.PyDict_SetItem(m, b, pT, pU)
	a = m.M
	if pV < hj {
		k = q
		l = b
		n = hj
		goto b
	}
	hl = 0
	hm = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[239])))
	pX = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[240])))
	pY = m.Env.PyDict_SetItem(m, b, pW, pX)
	a = m.M
	if pY < hl {
		k = q
		l = b
		n = hl
		goto b
	}
	hn = 0
	ho = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[241])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[172])))
	p1 = m.Env.PyDict_SetItem(m, b, pZ, p0)
	a = m.M
	if p1 < hn {
		s = hn
		goto d
	}
	hp = 0
	hq = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[242])))
	p3 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[243])))
	p4 = m.Env.PyDict_SetItem(m, b, p2, p3)
	a = m.M
	if p4 < hp {
		s = hp
		goto d
	}
	hr = 0
	hs = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[244])))
	p6 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[245])))
	p7 = m.Env.PyDict_SetItem(m, b, p5, p6)
	a = m.M
	if p7 < hr {
		s = hr
		goto d
	}
	ht = 0
	hu = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[246])))
	p9 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[173])))
	qa = m.Env.PyDict_SetItem(m, b, p8, p9)
	a = m.M
	if qa < ht {
		s = ht
		goto d
	}
	hv = 0
	hw = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[247])))
	qc = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[248])))
	qd = m.Env.PyDict_SetItem(m, b, qb, qc)
	a = m.M
	if qd < hv {
		s = hv
		goto d
	}
	hx = 0
	hy = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[249])))
	qf = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[250])))
	qg = m.Env.PyDict_SetItem(m, b, qe, qf)
	a = m.M
	if qg < hx {
		s = hx
		goto d
	}
	hz = 0
	hA = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[251])))
	qi = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[157])))
	qj = m.Env.PyDict_SetItem(m, b, qh, qi)
	a = m.M
	if qj < hz {
		s = hz
		goto d
	}
	hB = 0
	hC = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[252])))
	ql = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[162])))
	qm = m.Env.PyDict_SetItem(m, b, qk, ql)
	a = m.M
	if qm < hB {
		s = hB
		goto d
	}
	hD = 0
	hE = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[253])))
	qo = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[254])))
	qp = m.Env.PyDict_SetItem(m, b, qn, qo)
	a = m.M
	if qp < hD {
		s = hD
		goto d
	}
	hF = 0
	hG = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[255])))
	qr = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[163])))
	qs = m.Env.PyDict_SetItem(m, b, qq, qr)
	a = m.M
	if qs < hF {
		s = hF
		goto d
	}
	hH = 0
	hI = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[256])))
	qu = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[164])))
	qv = m.Env.PyDict_SetItem(m, b, qt, qu)
	a = m.M
	if qv < hH {
		s = hH
		goto d
	}
	hJ = 0
	hK = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[257])))
	qx = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[165])))
	qy = m.Env.PyDict_SetItem(m, b, qw, qx)
	a = m.M
	if qy < hJ {
		s = hJ
		goto d
	}
	hL = 0
	hM = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[258])))
	qA = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[166])))
	qB = m.Env.PyDict_SetItem(m, b, qz, qA)
	a = m.M
	if qB < hL {
		s = hL
		goto d
	}
	hN = 0
	hO = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[259])))
	qD = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[158])))
	qE = m.Env.PyDict_SetItem(m, b, qC, qD)
	a = m.M
	if qE < hN {
		s = hN
		goto d
	}
	hP = 0
	hQ = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[260])))
	qG = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[159])))
	qH = m.Env.PyDict_SetItem(m, b, qF, qG)
	a = m.M
	if qH < hP {
		s = hP
		goto d
	}
	hR = 0
	hS = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[261])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[160])))
	qK = m.Env.PyDict_SetItem(m, b, qI, qJ)
	a = m.M
	if qK < hR {
		s = hR
		goto d
	}
	hT = 0
	hU = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[262])))
	qM = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[263])))
	qN = m.Env.PyDict_SetItem(m, b, qL, qM)
	a = m.M
	if qN < hT {
		s = hT
		goto d
	}
	hV = 0
	hW = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[264])))
	qP = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[265])))
	qQ = m.Env.PyDict_SetItem(m, b, qO, qP)
	a = m.M
	if qQ < hV {
		s = hV
		goto d
	}
	hX = 0
	hY = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[266])))
	qS = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[267])))
	qT = m.Env.PyDict_SetItem(m, b, qR, qS)
	a = m.M
	if qT < hX {
		s = hX
		goto d
	}
	hZ = 0
	h0 = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[268])))
	qV = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[269])))
	qW = m.Env.PyDict_SetItem(m, b, qU, qV)
	a = m.M
	if qW < hZ {
		bl = hZ
		goto i
	}
	h1 = 0
	h2 = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[270])))
	qY = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[161])))
	qZ = m.Env.PyDict_SetItem(m, b, qX, qY)
	a = m.M
	if qZ < h1 {
		bl = h1
		goto i
	}
	h3 = 0
	h4 = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[271])))
	q1 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[272])))
	q2 = m.Env.PyDict_SetItem(m, b, q0, q1)
	a = m.M
	if q2 < h3 {
		bl = h3
		goto i
	}
	h5 = 0
	h6 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[273])))
	q4 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[274])))
	q5 = m.Env.PyDict_SetItem(m, b, q3, q4)
	a = m.M
	if q5 < h5 {
		bl = h5
		goto i
	}
	h7 = 0
	h8 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[275])))
	q7 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[276])))
	q8 = m.Env.PyDict_SetItem(m, b, q6, q7)
	a = m.M
	if q8 < h7 {
		bl = h7
		goto i
	}
	h9 = 0
	ia = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[111])))
	ra = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[277])))
	rb = m.Env.PyDict_SetItem(m, q9, ra, b)
	a = m.M
	if h9 <= rb {
		goto b5
	}
	k = 65
	l = b
	n = h9
	goto b
d:
	jG = 0
	e = q
	i = b
	f = jG
	g = s
	h = jG
	goto a
i:
	jF = 0
	e = q
	i = b
	f = jF
	g = bl
	h = jF
	goto a
b5:
	ib = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ib {
		goto aH
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ic
	if ic != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aH:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		o = 134
		p = 1
		goto c
	}
	id = 0
	rc = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[152])))
	re = m.G5
	rf = m.Env.PyDict_SetItem(m, z, rd, re)
	a = m.M
	if !(id <= rf) {
		k = 134
		l = z
		n = id
		goto b
	}
	ie = 0
	ig = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[111])))
	rh = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[278])))
	ri = m.Env.PyDict_SetItem(m, rg, rh, z)
	a = m.M
	if !(ie <= ri) {
		k = 130
		l = z
		n = ie
		goto b
	}
	ih = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ih {
		goto aI
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ii
	if ii != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	a8 = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[136])))
	rk = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[279])))
	rl = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[111])))
	rm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[280])))
	A = Fn8721(m, a8+749632, rj, rk, rl, rm)
	a = m.M
	if A == 0 {
		o = 139
		p = 1
		goto c
	}
	rn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	ro = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = cg
	ij = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ij {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ij + 1
b6:
	ik = 0
	il = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[111])))
	rq = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[136])))
	rr = m.Env.PyDict_SetItem(m, rp, rq, A)
	a = m.M
	if !(ik <= rr) {
		k = 139
		l = A
		n = ik
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < im {
		goto aJ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = in
	if in != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	a9 = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[135])))
	rt = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[279])))
	ru = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[111])))
	rv = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[281])))
	ae = Fn8721(m, a9+749648, rs, rt, ru, rv)
	a = m.M
	if ae == 0 {
		o = 167
		p = 1
		goto c
	}
	rw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	io = 0
	ip = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[111])))
	ry = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[135])))
	rz = m.Env.PyDict_SetItem(m, rx, ry, ae)
	a = m.M
	if !(io <= rz) {
		k = 167
		l = ae
		n = io
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iq {
		goto aK
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ir
	if ir != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aK:
	ba = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[282])))
	rB = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[279])))
	rC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[111])))
	rD = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[283])))
	af = Fn8721(m, ba+749664, rA, rB, rC, rD)
	a = m.M
	if af == 0 {
		o = 176
		p = 1
		goto c
	}
	rE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	is = 0
	it = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[111])))
	rG = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[282])))
	rH = m.Env.PyDict_SetItem(m, rF, rG, af)
	a = m.M
	if !(is <= rH) {
		k = 176
		l = af
		n = is
		goto b
	}
	iu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iu {
		goto aL
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iv
	if iv != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	bb = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[284])))
	rJ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[279])))
	rK = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[111])))
	rL = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[285])))
	ag = Fn8721(m, bb+749680, rI, rJ, rK, rL)
	a = m.M
	if ag == 0 {
		o = 188
		p = 1
		goto c
	}
	rM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	ch = 0
	iw = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[111])))
	rO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[284])))
	rP = m.Env.PyDict_SetItem(m, rN, rO, ag)
	a = m.M
	if !(ch <= rP) {
		k = 188
		l = ag
		n = ch
		goto b
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ix {
		goto aM
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iy
	if iy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aM:
	ci = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[134])))
	rR = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[279])))
	rS = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[286])))
	j = Fn8722(m, rQ, rR, rS)
	a = m.M
	if j == 0 {
		o = 195
		p = 1
		goto c
	}
	bA = 239
	bc = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[287])))
	rU = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[279])))
	rV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[111])))
	rW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[288])))
	u = Fn8721(m, bc+749696, rT, rU, rV, rW)
	a = m.M
	if u == 0 {
		iz = 0
		e = bA
		i = j
		f = ch
		g = iz
		h = iz
		goto a
	}
	rX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	cj = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[289])))
	iA = m.Env.PyObject_CallObject(m, rZ, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = iA
	if iA == 0 {
		e = bA
		i = j
		f = 0
		g = cj
		h = u
		goto a
	}
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[151])))
	iB = Fn8720(m, r1)
	a = m.M
	if iB == 0 {
		e = bA
		i = j
		f = 0
		g = cj
		h = u
		goto a
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(r2)+8)) = iB
	r3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = r3 + 4968
	r4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r5 = m.G9
	r6 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[290])))
	if r4 != r5 {
		goto b7
	}
	r7 = m.Env.PyDict_SetItem(m, j, iC, u)
	a = m.M
	iD = r7
b8:
	iE = 0
	if iE <= iD {
		goto b9
	}
	e = bA
	i = j
	f = 0
	g = iE
	h = u
	goto a
b7:
	r8 = m.Env.PyObject_SetItem(m, j, iC, u)
	a = m.M
	iD = r8
	goto b8
b9:
	iF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iF {
		goto aN
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iG
	if iG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	iH = 283
	bd = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[291])))
	sa = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[279])))
	sb = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[111])))
	sc = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[292])))
	B = Fn8721(m, bd+749712, r9, sa, sb, sc)
	a = m.M
	if B == 0 {
		w = iH
		x = j
		goto f
	}
	sd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sf = m.G9
	sg = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[293])))
	if se != sf {
		goto ca
	}
	sh = m.Env.PyDict_SetItem(m, j, iI, B)
	a = m.M
	iJ = sh
cb:
	iK = 0
	if iK <= iJ {
		goto cc
	}
	e = iH
	i = j
	f = 0
	g = iK
	h = B
	goto a
ca:
	si = m.Env.PyObject_SetItem(m, j, iI, B)
	a = m.M
	iJ = si
	goto cb
cc:
	iL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iL {
		goto aO
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iM
	if iM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	iN = 286
	be = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[294])))
	sk = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[279])))
	sl = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[111])))
	sm = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[295])))
	C = Fn8721(m, be+749728, sj, sk, sl, sm)
	a = m.M
	if C == 0 {
		w = iN
		x = j
		goto f
	}
	sn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sp = m.G9
	sq = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[296])))
	if so != sp {
		goto cd
	}
	sr = m.Env.PyDict_SetItem(m, j, iO, C)
	a = m.M
	iP = sr
ce:
	iQ = 0
	if iQ <= iP {
		goto cf
	}
	e = iN
	i = j
	f = 0
	g = iQ
	h = C
	goto a
cd:
	ss = m.Env.PyObject_SetItem(m, j, iO, C)
	a = m.M
	iP = ss
	goto ce
cf:
	iR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iR {
		goto aP
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iS
	if iS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aP:
	iT = 289
	bf = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[297])))
	su = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[279])))
	sv = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[111])))
	sw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[298])))
	D = Fn8721(m, bf+749744, st, su, sv, sw)
	a = m.M
	if D == 0 {
		w = iT
		x = j
		goto f
	}
	sx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sz = m.G9
	sA = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[299])))
	if sy != sz {
		goto cg
	}
	sB = m.Env.PyDict_SetItem(m, j, iU, D)
	a = m.M
	iV = sB
ch:
	iW = 0
	if iW <= iV {
		goto ci
	}
	e = iT
	i = j
	f = 0
	g = iW
	h = D
	goto a
cg:
	sC = m.Env.PyObject_SetItem(m, j, iU, D)
	a = m.M
	iV = sC
	goto ch
ci:
	iX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iX {
		goto aQ
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iY
	if iY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	iZ = 310
	bg = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[300])))
	sE = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[279])))
	sF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[111])))
	sG = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[301])))
	E = Fn8721(m, bg+749760, sD, sE, sF, sG)
	a = m.M
	if E == 0 {
		w = iZ
		x = j
		goto f
	}
	sH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sJ = m.G9
	sK = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[302])))
	if sI != sJ {
		goto cj
	}
	sL = m.Env.PyDict_SetItem(m, j, i0, E)
	a = m.M
	i1 = sL
ck:
	i2 = 0
	if i2 <= i1 {
		goto cl
	}
	e = iZ
	i = j
	f = 0
	g = i2
	h = E
	goto a
cj:
	sM = m.Env.PyObject_SetItem(m, j, i0, E)
	a = m.M
	i1 = sM
	goto ck
cl:
	i3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < i3 {
		goto aR
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = i4
	if i4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	i5 = 318
	bh = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[303])))
	sO = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[279])))
	sP = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[111])))
	sQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[304])))
	F = Fn8721(m, bh+749776, sN, sO, sP, sQ)
	a = m.M
	if F == 0 {
		w = i5
		x = j
		goto f
	}
	sR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sT = m.G9
	sU = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[305])))
	if sS != sT {
		goto cm
	}
	sV = m.Env.PyDict_SetItem(m, j, i6, F)
	a = m.M
	i7 = sV
cn:
	i8 = 0
	if i8 <= i7 {
		goto co
	}
	e = i5
	i = j
	f = 0
	g = i8
	h = F
	goto a
cm:
	sW = m.Env.PyObject_SetItem(m, j, i6, F)
	a = m.M
	i7 = sW
	goto cn
co:
	i9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i9 {
		goto aS
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ja
	if ja != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	jb = 337
	bi = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[306])))
	sY = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[279])))
	sZ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[111])))
	s0 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[307])))
	G = Fn8721(m, bi+749792, sX, sY, sZ, s0)
	a = m.M
	if G == 0 {
		w = jb
		x = j
		goto f
	}
	s1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	s2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s3 = m.G9
	s4 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[308])))
	if s2 != s3 {
		goto cp
	}
	s5 = m.Env.PyDict_SetItem(m, j, jc, G)
	a = m.M
	jd = s5
cq:
	je = 0
	if je <= jd {
		goto cr
	}
	e = jb
	i = j
	f = 0
	g = je
	h = G
	goto a
cp:
	s6 = m.Env.PyObject_SetItem(m, j, jc, G)
	a = m.M
	jd = s6
	goto cq
cr:
	jf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jf {
		goto aT
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jg
	if jg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	jh = 398
	bj = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[309])))
	s8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[279])))
	s9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[111])))
	ta = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[310])))
	H = Fn8721(m, bj+749808, s7, s8, s9, ta)
	a = m.M
	if H == 0 {
		w = jh
		x = j
		goto f
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	td = m.G9
	te = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[311])))
	if tc != td {
		goto cs
	}
	tf = m.Env.PyDict_SetItem(m, j, ji, H)
	a = m.M
	jj = tf
ct:
	jk = 0
	if jk <= jj {
		goto cu
	}
	e = jh
	i = j
	f = 0
	g = jk
	h = H
	goto a
cs:
	tg = m.Env.PyObject_SetItem(m, j, ji, H)
	a = m.M
	jj = tg
	goto ct
cu:
	jl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jl {
		goto aU
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jm
	if jm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aU:
	jn = 413
	bk = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[312])))
	ti = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[279])))
	tj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[111])))
	tk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[313])))
	I = Fn8721(m, bk+749824, th, ti, tj, tk)
	a = m.M
	if I == 0 {
		w = jn
		x = j
		goto f
	}
	tl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	tm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tn = m.G9
	to = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[314])))
	if tm != tn {
		goto cv
	}
	tp = m.Env.PyDict_SetItem(m, j, jo, I)
	a = m.M
	jp = tp
cw:
	jq = 0
	if jq <= jp {
		goto cx
	}
	e = jn
	i = j
	f = 0
	g = jq
	h = I
	goto a
cv:
	tq = m.Env.PyObject_SetItem(m, j, jo, I)
	a = m.M
	jp = tq
	goto cw
cx:
	jr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jr {
		goto aV
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = js
	if js != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aV:
	jt = 195
	ju = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[134])))
	ts = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[114])))
	ah = Fn8724(m, tr, ts, j)
	a = m.M
	if ah == 0 {
		w = jt
		x = j
		goto f
	}
	tt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	jv = 0
	jw = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[111])))
	tv = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[134])))
	tw = m.Env.PyDict_SetItem(m, tu, tv, ah)
	a = m.M
	if !(jv <= tw) {
		e = jt
		i = j
		f = 0
		g = jv
		h = ah
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jx {
		goto aW
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jy
	if jy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aW:
	jz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jz {
		goto aX
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jA
	if jA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aX:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		goto h
	}
	jB = 0
	jC = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[111])))
	ty = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[315])))
	tz = m.Env.PyDict_SetItem(m, tx, ty, a0)
	a = m.M
	if !(jB <= tz) {
		k = 1
		l = a0
		n = jB
		goto b
	}
	jD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jD {
		goto g
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jE
	if jE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto g
ba:
	tH = m.Env.PyErr_Occurred(m)
	a = m.M
	if tH != 0 {
		goto g
	}
	tI = m.G1
	tJ = m.G3
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	m.Env.PyErr_SetString(m, tK, tI+13898)
	a = m.M
	goto g
a8:
	j1 = 0
	goto a9
}
