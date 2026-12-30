//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p20"
	"unsafe"
)

func Fn2186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, rA, b, c, dH, g2, rB, rC, g3, dI, rD, rE, rF, g4, dJ, g5 int32
	var rG, rH, a2, rI, rJ, rK, rL, g6, g7, g8, g9, aF, a3, ha, a4, rM int32
	var hb, rN, rO, rP, rQ, dK, rR, hc, hd, dL, rS, rT, he, hf, rU, rV int32
	var dM, rW, rX, hg, rY, rZ, dN, hh, a5, r0, r1, r2, r3, hi, hj, hk int32
	var dO, hl, hm, hn, r4, dP, r5, a6, ho, hp, r6, r7, r8, hq, H, r9 int32
	var sa, dQ, dR, hr, hs, ht, hu, a7, hv, hw, sb, sc, hx, sd, ce, hy int32
	var hz, hA, hB, an, dS, se, sf, sg, sh, hC, hD, si, cf, hE, hF, hG int32
	var hH, dT, hI, sj, sk, hJ, hK, aG, sl, aH, dU, sm, sn, dV, a8, hL int32
	var hM, dW, dX, dY, hN, hO, cg, ch, a9, so, sp, hP, hQ, hR, dZ, hS int32
	var hT, ao, sq, sr, ss, st, hU, hV, su, ci, hW, hX, hY, sv, sw, cj int32
	var hZ, ba, ck, bb, aI, sx, h0, d0, h1, sy, h2, h3, h4, sz, d1, sA int32
	var bc, h5, h6, sB, sC, sD, h7, S, sE, h8, h9, ia, ib, v, bd, ic int32
	var sF, sG, id, ie, ig, d2, ih, d3, sH, ii, d4, cl, ij, I, be, sI int32
	var sJ, ik, sK, d5, il, d6, im, d7, in, cm, d8, io, sL, sM, sN, d9 int32
	var ip, iq, ir, is, ea, it, iu, sO, sP, iv, iw, sQ, eb, sR, bf, ix int32
	var iy, sS, sT, sU, iz, ec, cn, sV, sW, ed, ee, iA, iB, ef, eg, eh int32
	var iC, iD, co, cp, sX, sY, sZ, s0, iE, x, cq, iF, iG, ei, iH, iI int32
	var iJ, s1, ej, s2, iK, iL, iM, s3, s4, s5, s6, s7, iN, iO, iP, iQ int32
	var iR, cr, cs, iS, iT, ek, iU, s8, el, s9, bg, iV, iW, ta, tb, tc int32
	var iX, J, td, te, ct, em, iY, iZ, i0, i1, bh, i2, i3, i4, tf, i5 int32
	var tg, cu, i6, i7, i8, i9, ja, ap, th, ti, tj, tk, jb, jc, tl, cv int32
	var jd, je, jf, jg, cw, tm, en, jh, tn, to, eo, ep, k, cx, aJ, aq int32
	var tp, bi, ji, jj, jk, tq, tr, cy, jl, jm, jn, ts, tt, jo, jp, eq int32
	var jq, tu, er, es, jr, tv, js, cz, jt, ju, bj, tw, jv, tx, ty, tz int32
	var tA, et, tB, tC, jw, bk, tD, tE, tF, tG, eu, jx, jy, jz, tH, tI int32
	var tJ, ev, jA, cA, jB, bl, jC, bm, bn, jD, jE, w, jF, jG, tK, cB int32
	var jH, tL, jI, tM, aK, bo, tN, jJ, tO, tP, jK, jL, ew, jM, jN, bp int32
	var bq, br, cC, tQ, jO, jP, cD, jQ, jR, jS, cE, jT, jU, cF, tR, tS int32
	var tT, tU, tV, tW, A, ex, jV, tX, jW, ey, jX, tY, jY, tZ, jZ, ez int32
	var t0, j0, t1, t2, ar, j1, j2, t3, t4, j3, j4, j5, j6, cG, eA, cH int32
	var eB, j7, j8, j9, eC, t5, t6, t7, t8, t9, ka, cI, kb, kc, eD, bs int32
	var ua, ub, uc, ud, kd, ke, kf, ue, eE, kg, uf, ug, kh, ki, uh, eF int32
	var ui, bt, kj, kk, uj, uk, ul, kl, eG, aL, km, um, un, kn, ko, kp int32
	var kq, cJ, kr, ks, uo, kt, eH, eI, eJ, ku, kv, d, kw, cK, as, eK int32
	var aM, kx, at, up, uq, ky, ur, eL, kz, eM, kA, eN, kB, cL, eO, kC int32
	var us, ut, uu, kD, kE, cM, eP, kF, uv, kG, eQ, kH, uw, kI, ux, kJ int32
	var E, cN, kK, kL, eR, kM, kN, uy, eS, uz, bu, kO, kP, uA, uB, uC int32
	var kQ, eT, kR, cO, uD, uE, eU, bv, kS, kT, eV, eW, eX, kU, kV, cP int32
	var cQ, T, uF, uG, kW, F, kX, kY, eY, kZ, k0, aN, k1, k2, uH, uI int32
	var k3, k4, k5, k6, eZ, uJ, k7, uK, e0, cR, cS, k8, cT, bw, K, U int32
	var bx, uL, uM, k9, uN, e1, la, e2, lb, e3, lc, e4, ld, le, lf, uO int32
	var uP, uQ, e5, lg, lh, cU, uR, li, lj, lk, ll, e6, uS, uT, e7, lm int32
	var ln, lo, e8, uU, e9, lp, uV, uW, uX, cV, lq, uY, cW, lr, ls, lt int32
	var lu, lv, uZ, fa, u0, by, lw, lx, u1, u2, u3, ly, fb, lz, lA, cX int32
	var lB, lC, lD, lE, u4, fc, u5, bz, lF, lG, u6, u7, u8, lH, fd, lI int32
	var fe, cY, u9, lJ, ff, lK, lL, lM, lN, lO, va, fg, vb, bA, lP, lQ int32
	var vc, vd, ve, fh, fi, V, vf, vg, fj, aO, lR, lS, fk, fl, lT, lU int32
	var cZ, c0, au, vh, vi, lV, vj, c1, lW, lX, lY, lZ, fm, c2, l3, vk int32
	var l4, c3, l5, l6, vl, aP, vm, vn, vo, l7, l8, vp, c4, l9, ma, mb int32
	var mc, md, vq, fn, vr, bB, me, mf, vs, vt, vu, mg, fo, c5, vv, mh int32
	var vw, vx, vy, vz, vA, aQ, fp, mi, mj, fq, fr, fs, mk, ml, c6, c7 int32
	var W, vB, vC, mm, vD, mn, mo, mp, ft, mq, mr, ms, mt, fu, mu, mv int32
	var mw, c8, mx, my, mz, mA, vE, fv, vF, bC, mB, mC, vG, vH, vI, mD int32
	var fw, mE, mF, vJ, mG, fx, mH, mI, mJ, vK, mK, fy, vL, mL, vM, vN int32
	var fz, mM, fA, vO, vP, fB, mN, fC, mO, mP, vQ, fD, vR, bD, mQ, mR int32
	var vS, vT, vU, mS, fE, mT, L, X, vV, vW, vX, mU, vY, l, mV, fF int32
	var mW, mX, mY, mZ, m0, vZ, v0, m1, m2, fG, m3, v1, m4, fH, m5, m6 int32
	var m7, bE, v2, v3, v4, v5, fI, m8, m9, v6, v7, v8, c9, na, fJ, nb int32
	var bF, nc, nd, ne, nf, ng, nh, fK, ni, v9, fL, Y, wa, nj, nk, fM int32
	var nl, nm, fN, wb, nn, no, wc, wd, we, np, wf, wg, wh, fO, nq, nr int32
	var ns, nt, nu, nv, bG, bH, nw, da, nx, ny, fP, wi, nz, nA, nB, bI int32
	var wj, fQ, nC, wk, wl, nD, fR, nE, wm, nF, fS, nG, nH, nI, wn, fT int32
	var wo, bJ, fU, nJ, nK, wp, wq, wr, fV, db, ws, bK, dc, wt, nL, wu int32
	var wv, ww, G, nM, nN, fW, nO, wx, wy, dd, nP, de, nQ, nR, Z, nS int32
	var nT, wz, fX, wA, bL, nU, nV, wB, wC, wD, fY, nW, nX, nY, wE, wF int32
	var wG, wH, nZ, n0, fZ, n1, n2, df, n3, f0, n4, n5, n6, n7, wI, f1 int32
	var wJ, bM, n8, n9, wK, wL, wM, f2, bN, wN, oa, ob, f3, wO, f4, oc int32
	var wP, wQ, wR, f5, od, f6, oe, wS, wT, f7, of, f8, og, oh, oi, oj int32
	var wU, f9, wV, wW, ok, ol, om, aR, bO, aS, wX, wY, wZ, w0, w1, w2 int32
	var ga, gb, w3, aa, w4, w5, gc, gd, on, oo, op, oq, bP, or, ge, os int32
	var w6, aT, ot, ou, gf, w7, w8, ov, ow, gg, ox, oy, gh, oz, oA, oB int32
	var w9, xa, xb, xc, oC, oD, xd, xe, xf, oE, gi, n, gj, oF, xg, xh int32
	var oG, oH, dg, oI, xi, oJ, gk, oK, oL, bQ, xj, xk, xl, xm, gl, oM int32
	var oN, oO, xn, xo, xp, dh, oP, gm, oQ, oR, gn, oS, bR, bS, oT, oU int32
	var y, oV, oW, xq, gp, ab, bT, oX, oY, oZ, o0, xr, o1, o2, xs, xt int32
	var xu, xv, xw, o3, o4, o5, o6, o7, av, bU, di, o8, o9, dj, pa, pb int32
	var dk, bV, xx, gq, pc, xy, xz, pd, gr, pe, pf, xA, gs, pg, xB, xC int32
	var ph, gt, pi, pj, N, O, pk, pl, xD, gu, xE, bW, pm, pn, xF, xG int32
	var xH, gv, gw, ac, xI, xJ, gx, aU, po, pp, gy, gz, pq, pr, dl, dm int32
	var aw, xK, xL, xM, xN, ax, ps, xO, dn, pt, pu, pv, pw, px, py, pz int32
	var P, pA, xP, xQ, pB, pC, bX, pD, xR, pE, gA, pF, pG, bY, xS, xT int32
	var xU, xV, gB, pH, pI, pJ, xW, xX, xY, bZ, pK, gC, pL, pM, gD, pN int32
	var b0, b1, gE, pO, pP, pQ, pR, pS, gF, pT, pU, gG, pV, xZ, gH, aV int32
	var x0, b2, pW, gI, pX, pY, gJ, pZ, x1, p0, p1, x2, x3, x4, p2, x5 int32
	var x6, x7, gK, p3, p4, p5, p6, p7, p8, p9, b3, b4, b5, qa, do, qb int32
	var qc, dp, qd, qe, qf, b6, x8, x9, ya, yb, qg, qh, qi, yc, yd, ye int32
	var yf, qj, gL, yg, qk, yh, yi, dq, ql, qm, yj, yk, yl, gM, qn, qo int32
	var qp, qq, ad, ym, yn, dr, gN, qr, qs, qt, qu, ay, qv, qw, qx, yo int32
	var yp, yq, yr, ys, az, qy, yt, qz, qA, qB, qC, gO, qD, qE, qF, Q int32
	var qG, qH, yu, yv, qI, qJ, b7, qK, yw, qL, gP, qM, qN, b8, yx, yy int32
	var yz, yA, gQ, qO, qP, qQ, yB, yC, yD, b9, qR, gR, qS, qT, gS, qU int32
	var gT, gU, gV, qV, qW, gW, z, gX, qX, qY, gY, yE, gZ, aW, ca, qZ int32
	var q0, q1, q2, yF, q3, q4, yG, yH, yI, q5, yJ, yK, q6, q7, ds, dt int32
	var du, q8, dv, yL, q9, g0, yM, ra, yN, yO, aA, rb, yP, yQ, yR, rc int32
	var rd, dw, yS, g1, re, yT, rf, yU, rg, rh, aB, aC, aD, dx, B, C int32
	var D, ri, aX, dy, dz, dA, dB, rj, rk, e, f, aY, aZ, a0, g, h int32
	var i, j, dC, rl, rm, p, q, o, r, s, t, u, dD, rn, ro, ae int32
	var af, ag, ah, ai, aj, ak, rp, rq, a1, cb, aE, cc, al, am, dE, rr int32
	var rs, rt, ru, rv, rw, yV, rx, cd, dF, dG, yW, ry, rz int32
	var yX, yY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s7, tG, tJ, t9, vy, v5, v8, we, xm, xp, xu, xV, xY, x4, yA, yD
	_ = yI
	R = 0
	rA = m.G0
	b = rA - 320
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = R
	dH = b + 276
	g2 = b + 272 | 4
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch rB {
	case 0:
		goto cy
	case 1:
		goto cz
	case 2:
		goto cA
	default:
		ry = b
		rz = R
	}
cB:
	m.G0 = ry + 320
	return rz
x:
	yW = *(*int32)(unsafe.Add(a, uint32(dG)+316))
	ry = dG
	rz = yW
	goto cB
k:
	*(*int32)(unsafe.Add(a, uint32(cd)+56)) = -1
	Fn1817(m, cd)
	a = m.M
	dG = dF
	goto x
h:
	dE = *(*int32)(unsafe.Add(a, uint32(aE)+304))
	if dE == 0 {
		goto y
	}
	rr = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < rr {
		goto y
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = rs
	if rs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
y:
	if al == 0 {
		goto z
	}
	rt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < rt {
		goto z
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ru
	if ru != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
z:
	if am == 0 {
		goto A
	}
	rv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rv {
		goto A
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = rw
	if rw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	yV = *(*int32)(unsafe.Add(a, uint32(cb)+88))
	if yV == 0 {
		cd = a1
		dF = aE
		goto k
	}
	Fn2095(m, 0)
	a = m.M
	rx = m.G1
	Fn1806(m, rx+19860, cc, rx+2056)
	a = m.M
	cd = a1
	dF = aE
	goto k
i:
	if ai == 0 {
		a1 = ae
		cb = af
		aE = ag
		cc = ah
		al = aj
		am = ak
		goto h
	}
	rp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < rp {
		a1 = ae
		cb = af
		aE = ag
		cc = ah
		al = aj
		am = ak
		goto h
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = rq
	if rq != 0 {
		a1 = ae
		cb = af
		aE = ag
		cc = ah
		al = aj
		am = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	a1 = ae
	cb = af
	aE = ag
	cc = ah
	al = aj
	am = ak
	goto h
c:
	dD = *(*int32)(unsafe.Add(a, uint32(o)+308))
	if dD == 0 {
		ae = p
		af = q
		ag = o
		ah = r
		ai = s
		aj = t
		ak = u
		goto i
	}
	rn = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < rn {
		ae = p
		af = q
		ag = o
		ah = r
		ai = s
		aj = t
		ak = u
		goto i
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = ro
	if ro != 0 {
		ae = p
		af = q
		ag = o
		ah = r
		ai = s
		aj = t
		ak = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	ae = p
	af = q
	ag = o
	ah = r
	ai = s
	aj = t
	ak = u
	goto i
b:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dC == 0 {
		goto B
	}
	rl = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < rl {
		goto B
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = rm
	if rm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
B:
	p = l0
	q = l1
	o = b
	r = g
	s = h
	t = i
	u = j
	goto c
f:
	g = aY
	h = aZ
	i = a0
	j = 0
	goto b
a:
	aY = e
	aZ = f
	a0 = 0
	goto f
as:
	e = 1311
	f = 0
	goto a
at:
	e = 1318
	f = aI
	goto a
l:
	rj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < rj {
		goto au
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = rk
	if rk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
au:
	g = dy
	h = dz
	i = dA
	j = dB
	goto b
d:
	ri = 0
	aX = B
	dy = C
	dz = D
	dA = ri
	dB = ri
	goto l
g:
	dx = 0
	if aB != 0 {
		aX = aB
		dy = aC
		dz = aD
		dA = dx
		dB = dx
		goto l
	}
	g = aC
	h = aD
	i = dx
	j = dx
	goto b
C:
	aB = v
	aC = 1320
	aD = 0
	goto g
av:
	B = rh
	C = 1324
	D = 0
	goto d
aw:
	ym = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	yn = m.G21
	if ym == yn {
		goto cC
	}
	ay = 0
	qv = ad
	qw = b + 272 | 4
	qx = -2147483648
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ay
	yo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = yo
	yp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = yp
	yq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = yq
	yr = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = yr
	ys = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[0])))
	if az == 0 {
		qG = ay
		goto cE
	}
	qy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qy {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = qy + 1
cF:
	yt = m.Env.PyObject_Vectorcall(m, qv, qw, qx, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = yt
	if ay == 0 {
		goto D
	}
	qz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qz {
		goto D
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qA
	if qA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	qB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qB {
		goto ax
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = qC
	if qC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ax:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+304))
	qD = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < qD {
		goto ay
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = qE
	if qE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
ay:
	qF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = qF
	Q = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if Q != 0 {
		goto cG
	}
	qG = qF
cE:
	aB = qG
	aC = 1335
	aD = 0
	goto g
az:
	g = 1348
	h = qp
	i = qq
	j = 0
	goto b
aA:
	as = ku
	eK = kv
	aM = kw
aB:
	switch eK {
	case 0:
		goto cH
	default:
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = as
	pe = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < pe {
		goto aC
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = pf
	if pf != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	xA = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[1])))
	pg = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < pg {
		ph = gs
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = pg + 1
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[1])))
	ph = xC
cI:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < pi {
		N = as
		O = aM
		goto e
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = pj
	if pj != 0 {
		N = as
		O = aM
		goto e
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
	N = as
	O = aM
e:
	pk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = pk
	pl = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[2])))
	gu = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[3])))
	xE = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, xD, gu, xE)
	a = m.M
	if bW == pk {
		goto cJ
	}
	pm = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pm {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = pm + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bW
	ac = bW
cL:
	xI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	xJ = m.G21
	if xI == xJ {
		goto cM
	}
	dl = -2147483648
	dm = g2
	aw = ac
E:
	xK = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = xK
	xL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = xL
	yY = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = yY
	xM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = xM
	xN = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[0])))
	if ax == 0 {
		goto F
	}
	ps = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ps {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ps + 1
cN:
	xO = m.Env.PyObject_Vectorcall(m, aw, dm, dl, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = xO
	dn = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dn == 0 {
		goto G
	}
	pt = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < pt {
		goto G
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = pu
	if pu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	pv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < pv {
		goto aD
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = pw
	if pw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aD:
	px = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < px {
		goto aE
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = py
	if py != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aE:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = pz
	P = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if P == pz {
		goto F
	}
	pA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	xP = m.G31
	if pA == xP {
		goto cO
	}
	xQ = m.G30
	if pA != xQ {
		goto cP
	}
	pB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if pB != 2 {
		bY = pB
		goto aF
	}
	pC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(pC)))
	pD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pD {
		pE = pC
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = pD + 1
	xR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	pE = xR
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bX
	gA = *(*int32)(unsafe.Add(a, uint32(pE)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(gA)))
	if pF <= 1073741823 {
		pM = pF
		gD = gA
		pN = bX
		goto aG
	}
	b0 = gA
	b1 = bX
aH:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+308))
	pO = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < pO {
		b3 = b + 308
		b4 = b0
		b5 = b1
		goto m
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = pP
	pQ = b + 308
	if pP == 0 {
		p6 = pQ
		p7 = b0
		p8 = gE
		p9 = b1
		goto aI
	}
	b3 = pQ
	b4 = b0
	b5 = b1
m:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b3))) = qa
	do = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b5
	if do == qa {
		goto H
	}
	qb = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < qb {
		goto H
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = qc
	if qc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
H:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b4
	qd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = qd
	if dp == qd {
		goto I
	}
	qe = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < qe {
		goto I
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = qf
	if qf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
I:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	x8 = m.G12
	if b6 == x8 {
		goto aJ
	}
	x9 = m.G11
	if b6 == x9 {
		goto aJ
	}
	ya = m.G5
	if b6 != ya {
		goto cR
	}
aJ:
	yb = m.G12
	qi = base.B2i32(b6 == yb)
cS:
	if qi == 0 {
		goto cT
	}
	yc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	yd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ye = m.Env.PyList_Extend(m, yc, yd)
	a = m.M
	if ye != -1 {
		goto aK
	}
	e = 1370
	f = d
	goto a
J:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ua = m.G12
	if bs == ua {
		goto aL
	}
	ub = m.G11
	if bs == ub {
		goto aL
	}
	uc = m.G5
	if bs != uc {
		goto cU
	}
aL:
	ud = m.G12
	kf = base.B2i32(bs == ud)
cV:
	if kf == 0 {
		goto cW
	}
	ue = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[1])))
	kg = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kg {
		kh = eE
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kg + 1
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[1])))
	kh = ug
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kh
	ki = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[2])))
	eF = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[3])))
	ui = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, uh, eF, ui)
	a = m.M
	if bt == 0 {
		goto cY
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kj {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = kj + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bt
	ad = bt
	goto aw
aM:
	kb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kb {
		goto aN
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kc
	if kc != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	eD = ka
	goto J
K:
	k = eo
	cx = ep
L:
	switch cx {
	case 0:
		goto c0
	case 1:
		goto c1
	default:
	}
	jn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ts = m.G31
	if jn == ts {
		goto c2
	}
	tt = m.G30
	if jn != tt {
		goto c3
	}
	jo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jo != 3 {
		bk = jo
		goto aO
	}
	jp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jq {
		er = jp
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jq + 1
	tu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	er = tu
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eq
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < jr {
		js = er
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = jr + 1
	tv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	js = tv
c5:
	cz = *(*int32)(unsafe.Add(a, uint32(js)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jt {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = jt + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cz
	bm = cz
	bn = es
aP:
	jD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jD {
		bp = k
		bq = bm
		br = bn
		goto n
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jE
	if jE == 0 {
		ew = k
		jM = bm
		jN = bn
		goto aQ
	}
	bp = k
	bq = bm
	br = bn
n:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = tQ
	if cC == 0 {
		goto M
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jO {
		goto M
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jP
	if jP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
M:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = br
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jQ
	if cD == jQ {
		goto N
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jR {
		goto N
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jS
	if jS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
N:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bq
	if cE == 0 {
		goto O
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jT {
		goto O
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jU
	if jU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
O:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cF
	tR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	tS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tT = *(*int32)(unsafe.Add(a, uint32(c)+84))
	tU = m.Env.PyObject_SetItem(m, tR, tS, tT)
	a = m.M
	if cF <= tU {
		goto c7
	}
	e = 1328
	f = cF
	goto a
aR:
	hg = 0
	rY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rZ = m.Env.PyObject_Size(m, rY)
	a = m.M
	switch rZ + 1 {
	case 0:
		g = 1309
		h = dJ
		i = hg
		j = hg
		goto b
	default:
	case 2:
		goto c8
	}
	dN = m.G11
	hh = *(*int32)(unsafe.Add(a, uint32(dN)))
	if hh < 1073741824 {
		ba = dN
		ck = hh
		goto o
	}
	bb = dN
p:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bb
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aI
	sx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h0 = Fn2111(m, sx, aI, aI)
	a = m.M
	if h0 != 0 {
		goto c9
	}
	e = 1314
	f = aI
	goto a
aS:
	if hf != 0 {
		goto aR
	}
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[4])))
	dM = 0
	rW = m.G51
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	Fn1840(m, rX, rV, dM, dM)
	a = m.M
	e = 1307
	f = dM
	goto a
cA:
	hd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dL
	if l2 == dL {
		qp = hd
		qq = dL
		goto az
	}
	rS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l2
	rT = *(*int32)(unsafe.Add(a, uint32(c)+100))
	he = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < he {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = he + 1
da:
	ku = l2
	kv = 1
	d = hd
	kw = rS
	cK = rT
	goto aA
cz:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g9
	if l2 != 0 {
		goto db
	}
	a3 = 1324
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ha == 0 {
		e = a3
		f = aF
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	if a4 == 0 {
		e = a3
		f = aF
		goto a
	}
	rM = m.G52
	hb = *(*int32)(unsafe.Add(a, uint32(rM)))
	if a4 == hb {
		goto dc
	}
	rN = m.G25
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = m.G26
	if a4 == rO {
		e = a3
		f = aF
		goto a
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	if a4 == rQ {
		e = a3
		f = aF
		goto a
	}
	dK = 0
	rR = Fn1841(m, a4, hb)
	a = m.M
	if rR == dK {
		g = a3
		h = aF
		i = dK
		j = dK
		goto b
	}
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	ka = l2
	cI = g9
	goto aM
cy:
	rC = m.G5
	if l2 == rC {
		goto dd
	}
	g3 = 1300
	dI = 0
	if l2 == dI {
		e = g3
		f = dI
		goto a
	}
	rD = m.G1
	rE = m.G10
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	m.Env.PyErr_SetString(m, rF, rD+56311)
	a = m.M
	e = g3
	f = dI
	goto a
dd:
	g4 = m.Env.PyDict_New(m)
	a = m.M
	if g4 == 0 {
		e = 1305
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g4
	dJ = 0
	g5 = m.Env.PyList_New(m, dJ)
	a = m.M
	if g5 == 0 {
		e = 1306
		f = dJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g5
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[5])))
	if rH == 0 {
		goto aR
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rI = m.G12
	if a2 == rI {
		goto aT
	}
	rJ = m.G11
	if a2 == rJ {
		goto aT
	}
	rK = m.G5
	if a2 != rK {
		goto de
	}
aT:
	rL = m.G12
	hf = base.B2i32(a2 == rL)
	goto aS
de:
	g6 = 0
	g7 = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if g6 <= g7 {
		hf = g7
		goto aS
	}
	g8 = 0
	g = 1307
	h = g8
	i = g6
	j = g8
	goto b
db:
	hc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hc {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hc + 1
df:
	eo = l2
	ep = 2
	goto K
o:
	*(*int32)(unsafe.Add(a, uint32(ba))) = ck + 1
	bb = ba
	goto p
c8:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	r0 = m.G12
	if a5 == r0 {
		goto aU
	}
	r1 = m.G11
	if a5 == r1 {
		goto aU
	}
	r2 = m.G5
	if a5 != r2 {
		goto dg
	}
aU:
	r3 = m.G12
	hk = base.B2i32(a5 == r3)
dh:
	if hk == 0 {
		goto di
	}
	dO = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(dO)))
	if hl < 1073741824 {
		ba = dO
		ck = hl
		goto o
	}
	bb = dO
	goto p
dg:
	hi = 0
	hj = m.Env.PyObject_IsTrue(m, a5)
	a = m.M
	if hi <= hj {
		hk = hj
		goto dh
	}
	e = 1310
	f = hi
	goto a
di:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hm
	hn = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[2])))
	dP = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[6])))
	r5 = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, r4, dP, r5)
	a = m.M
	if a6 == hm {
		goto dj
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ho {
		H = a6
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ho + 1
	H = a6
aV:
	r9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	sa = m.G21
	if r9 == sa {
		goto dk
	}
	a7 = H
	hv = -2147483647
	hw = b + 276
dl:
	sb = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = sc
	hx = 0
	sd = Fn1802(m, a7, hw, hv, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = sd
	ce = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ce == hx {
		goto P
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hy {
		goto P
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hz
	if hz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hA {
		goto aW
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hB
	if hB != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aW:
	an = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if an != 0 {
		goto dm
	}
	dS = 0
	p = l0
	q = l1
	o = b
	r = 1311
	s = dS
	t = dS
	u = dS
	goto c
dj:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto dn
	}
	r6 = m.G15
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	r8 = m.Env.PyErr_GivenExceptionMatches(m, hp, r7)
	a = m.M
	if r8 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	hq = Fn1813(m, dP)
	a = m.M
	if hq == 0 {
		goto as
	}
	H = hq
	goto aV
dk:
	dQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < hr {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hr + 1
do:
	hs = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < hs {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = hs + 1
dp:
	ht = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ht {
		goto aX
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hu
	if hu != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	a7 = dR
	hv = 2
	hw = b + 272
	goto dl
dm:
	se = m.G12
	if an == se {
		goto aY
	}
	sf = m.G11
	if an == sf {
		goto aY
	}
	sg = m.G5
	if an != sg {
		goto dq
	}
aY:
	sh = m.G12
	cf = an
	hE = base.B2i32(an != sh)
dr:
	hF = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hF {
		goto aZ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hG
	if hG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aZ:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hH
	if hE != 0 {
		goto ds
	}
	dT = m.G11
	hI = *(*int32)(unsafe.Add(a, uint32(dT)))
	if hI < 1073741824 {
		ba = dT
		ck = hI
		goto o
	}
	bb = dT
	goto p
dq:
	hC = 0
	hD = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if !(hC <= hD) {
		e = 1311
		f = hC
		goto a
	}
	si = *(*int32)(unsafe.Add(a, uint32(b)+312))
	cf = si
	hE = base.B2i32(hD == 0)
	goto dr
ds:
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[7])))
	hJ = Fn1801(m, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hJ
	hK = 1312
	if hJ == 0 {
		e = hK
		f = hH
		goto a
	}
	aG = 0
	sl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = Fn2111(m, sl, aG, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aH
	if aH == aG {
		g = hK
		h = aG
		i = aG
		j = aG
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+308))
	sm = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	sn = m.G21
	if sm == sn {
		goto dt
	}
	cg = b + 276
	ch = -2147483647
	a9 = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aH
	so = *(*int32)(unsafe.Add(a, uint32(b)+308))
	sp = Fn1802(m, so, cg, ch, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = sp
	Fn1763(m, a9)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hP {
		goto a0
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hQ
	if hQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hR
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	hS = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < hS {
		goto a1
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hT
	if hT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ao != 0 {
		goto du
	}
	a1 = l0
	cb = l1
	aE = b
	cc = 1312
	al = 0
	am = hR
	goto h
dt:
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hL {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = hL + 1
dv:
	hM = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < hM {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = hM + 1
dw:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dV
	dX = 2
	dY = b + 272
	hN = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < hN {
		cg = dY
		ch = dX
		a9 = a8
		goto Q
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = hO
	if hO != 0 {
		cg = dY
		ch = dX
		a9 = a8
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	cg = dY
	ch = dX
	a9 = a8
	goto Q
du:
	sq = m.G12
	if ao == sq {
		goto a2
	}
	sr = m.G11
	if ao == sr {
		goto a2
	}
	ss = m.G5
	if ao != ss {
		goto dx
	}
a2:
	st = m.G12
	ci = ao
	hW = base.B2i32(ao != st)
dy:
	hX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hX {
		goto a3
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hY
	if hY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a3:
	sv = m.G11
	sw = m.G12
	if hW != 0 {
		goto dz
	}
	cj = sv
dA:
	hZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hZ {
		bb = cj
		goto p
	}
	ba = cj
	ck = hZ
	goto o
dx:
	hU = 0
	hV = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if !(hU <= hV) {
		e = 1312
		f = hU
		goto a
	}
	su = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ci = su
	hW = base.B2i32(hV == 0)
	goto dy
dz:
	cj = sw
	goto dA
c9:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h0
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < h1 {
		h2 = d0
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = h1 + 1
	sy = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h2 = sy
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h2
	h3 = m.Env.PyDict_New(m)
	a = m.M
	if h3 == 0 {
		e = 1316
		f = aI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h3
	h4 = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[2])))
	d1 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[8])))
	sA = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, sz, d1, sA)
	a = m.M
	if bc == 0 {
		goto dC
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h5 {
		S = bc
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = h5 + 1
	S = bc
a4:
	sE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h8 = m.Env.PyObject_IsInstance(m, sE, S)
	a = m.M
	if h8 != -1 {
		goto dD
	}
	B = S
	C = 1318
	D = 0
	goto d
dC:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto dE
	}
	sB = m.G15
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = m.Env.PyErr_GivenExceptionMatches(m, h6, sC)
	a = m.M
	if sD == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dE:
	h7 = Fn1813(m, d1)
	a = m.M
	if h7 == 0 {
		goto at
	}
	S = h7
	goto a4
dD:
	h9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h9 {
		goto a5
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ia
	if ia != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a5:
	if h8 == 0 {
		eD = S
		goto J
	}
	ib = 0
	v = m.Env.PyList_New(m, ib)
	a = m.M
	if v == 0 {
		e = 1319
		f = ib
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ic = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	sF = m.G30
	if ic == sF {
		goto dF
	}
	sG = m.G31
	if ic != sG {
		goto dG
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bd
	id = 0
	ie = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ie {
		d4 = id
		cl = id
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ie + 1
	ig = 0
	d4 = ig
	cl = ig
a6:
	ij = b + 276
	I = d4
R:
	be = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cl != 0 {
		goto dH
	}
	sI = *(*int32)(unsafe.Add(a, uint32(be)+4))
	sJ = m.G30
	ik = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if sI != sJ {
		goto dI
	}
	if ik <= I {
		goto q
	}
	sK = *(*int32)(unsafe.Add(a, uint32(be)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(sK+I<<2)))
	il = *(*int32)(unsafe.Add(a, uint32(d5)))
	if il < 1073741824 {
		d7 = d5
		in = il
		goto a7
	}
	cm = d5
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cm
	iR = cm
	cr = I + 1
dJ:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iR
	if cs == 0 {
		goto S
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iS {
		goto S
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iT
	if iT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
S:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ek
	iU = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[2])))
	el = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[7])))
	s9 = *(*int32)(unsafe.Add(a, uint32(el)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, s8, el, s9)
	a = m.M
	if bg == ek {
		goto dK
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iV {
		J = bg
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = iV + 1
	J = bg
a9:
	td = *(*int32)(unsafe.Add(a, uint32(J)+4))
	te = m.G21
	if td == te {
		goto dL
	}
	bh = J
	i2 = ij
	i3 = 0
	i4 = -2147483647
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i3
	tf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = tf
	i5 = 0
	tg = Fn1802(m, bh, i2, i4, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = tg
	cu = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cu == i5 {
		goto T
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < i6 {
		goto T
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = i7
	if i7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < i8 {
		goto ba
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = i9
	if i9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ba:
	ja = 1320
	ap = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ap != 0 {
		goto dN
	}
	aB = v
	aC = ja
	aD = 0
	goto g
dG:
	d2 = m.Env.PyObject_GetIter(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d2
	ih = 1320
	d3 = 0
	if d2 == d3 {
		B = v
		C = ih
		D = d3
		goto d
	}
	sH = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(sH)+112))
	if ii == 0 {
		B = v
		C = ih
		D = d3
		goto d
	}
	d4 = -1
	cl = ii
	goto a6
dO:
	B = v
	C = 1319
	D = 0
	goto d
q:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ip = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ip {
		goto bb
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = iq
	if iq != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ir
	is = m.Env.PyDict_New(m)
	a = m.M
	if is != 0 {
		goto dP
	}
	e = 1322
	f = ir
	goto a
dH:
	d8 = m.T0[cl].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d8
	if d8 != 0 {
		iR = d8
		cr = I
		goto dJ
	}
	io = m.Env.PyErr_Occurred(m)
	a = m.M
	if io == 0 {
		goto q
	}
	sL = m.G25
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = Fn1841(m, io, sM)
	a = m.M
	if sN == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
a7:
	*(*int32)(unsafe.Add(a, uint32(d7))) = in + 1
	cm = d7
	goto a8
dI:
	if ik <= I {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(be+I<<2+16)))
	im = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < im {
		cm = d6
		goto a8
	}
	d7 = d6
	in = im
	goto a7
dP:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = is
	it = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < it {
		goto bc
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = iu
	if iu != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bc:
	sO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+8))
	if sP == 0 {
		eD = v
		goto J
	}
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = iv
	iw = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[2])))
	eb = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[9])))
	sR = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, sQ, eb, sR)
	a = m.M
	if bf == iv {
		goto dQ
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ix {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ix + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bf
	cn = bf
dS:
	sV = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	sW = m.G21
	if sV != sW {
		co = -2147483646
		cp = ij
		goto U
	}
	ed = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < iA {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = iA + 1
dT:
	iB = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < iB {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = iB + 1
dU:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ee
	eg = 3
	eh = b + 272
	iC = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < iC {
		co = eg
		cp = eh
		goto U
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = iD
	if iD != 0 {
		co = eg
		cp = eh
		goto U
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	co = eg
	cp = eh
U:
	sX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sX
	sY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = sY
	sZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = sZ
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	iE = 0
	x = Fn1802(m, s0, cp, co, iE)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cq == iE {
		goto V
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iF {
		goto V
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = iG
	if iG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(b)+308))
	iH = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < iH {
		goto bd
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = iI
	if iI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bd:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iJ
	if x != 0 {
		goto dV
	}
	e = 1324
	f = iJ
	goto a
dQ:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto be
	}
	sS = m.G15
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = m.Env.PyErr_GivenExceptionMatches(m, iy, sT)
	a = m.M
	if sU != 0 {
		goto dW
	}
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iz
	e = 1324
	f = iz
	goto a
be:
	ec = Fn1813(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ec
	if ec != 0 {
		cn = ec
		goto dS
	}
	e = 1324
	f = 0
	goto a
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
dV:
	s1 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(x)+4))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[10])))
	if ej != s2 {
		goto dX
	}
	iK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iK {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = iK + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = x
dZ:
	iP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iP {
		goto bf
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iQ
	if iQ != 0 {
		goto bf
	}
	eo = x
	ep = 0
	goto K
dX:
	iL = *(*int32)(unsafe.Add(a, uint32(ej)+40))
	if iL == 0 {
		goto d0
	}
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	if iM != 0 {
		goto d1
	}
d0:
	s3 = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = s3
	s4 = m.G1
	s5 = m.G10
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_Format(m, s6, s4+24824, b+256)
	a = m.M
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iN
	B = x
	C = 1324
	D = iN
	goto d
d1:
	iO = m.T0[iM].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iO
	if iO == 0 {
		rh = x
		goto av
	}
	goto dZ
bf:
	eo = x
	ep = 1
	goto K
dK:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW == 0 {
		goto d2
	}
	ta = m.G15
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_GivenExceptionMatches(m, iW, tb)
	a = m.M
	if tc == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	iX = Fn1813(m, el)
	a = m.M
	if iX == 0 {
		goto C
	}
	J = iX
	goto a9
dL:
	ct = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ct
	em = *(*int32)(unsafe.Add(a, uint32(J)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iY {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = iY + 1
d3:
	iZ = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < iZ {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = iZ + 1
d4:
	i0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i0 {
		goto bg
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i1
	if i1 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bg:
	bh = em
	i2 = b + 272
	i3 = ct
	i4 = 2
	goto dM
dN:
	th = m.G12
	if ap == th {
		goto bh
	}
	ti = m.G11
	if ap == ti {
		goto bh
	}
	tj = m.G5
	if ap != tj {
		goto d5
	}
bh:
	tk = m.G12
	cv = ap
	jd = base.B2i32(ap != tk)
d6:
	je = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < je {
		goto bi
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jf
	if jf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bi:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jg
	if jd == jg {
		I = cr
		goto R
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tm = *(*int32)(unsafe.Add(a, uint32(v)+16))
	en = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if tm <= en {
		goto d7
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jh {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = jh + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = en + 1
	tn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(tn+en<<2))) = cw
	I = cr
	goto R
d5:
	jb = 0
	jc = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if jc < jb {
		aB = v
		aC = ja
		aD = jb
		goto g
	}
	tl = *(*int32)(unsafe.Add(a, uint32(b)+308))
	cv = tl
	jd = base.B2i32(jc == 0)
	goto d6
d7:
	to = m.Env.PyList_Append(m, v, cw)
	a = m.M
	if to == 0 {
		I = cr
		goto R
	}
	goto dO
W:
	j7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j7 {
		goto bj
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j8
	if j8 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bj:
	j9 = 1324
	eC = 0
	t5 = Fn2077(m)
	a = m.M
	if t5 == eC {
		goto d9
	}
	g = j9
	h = cH
	i = eC
	j = 0
	goto b
ea:
	k = tq
	cx = 2
	goto L
eb:
	k = A
	cx = 0
	goto L
r:
	k = cG
	cx = 1
	goto L
aQ:
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	bp = ew
	bq = jM
	br = jN
	goto n
c3:
	w = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if w == 0 {
		rh = k
		goto av
	}
	jF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jF {
		goto bk
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jG
	if jG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bk:
	tK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(tK)+112))
	jH = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jH
	tL = m.G1
	jI = 0
	if jH != 0 {
		goto ec
	}
	eA = tL + 24961
	cH = jI
	eB = 0
	goto W
ed:
	ev = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ev
	jA = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < jA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = jA + 1
ee:
	cA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	jB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jB {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jB + 1
ef:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bl
	jC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jC {
		bm = bl
		bn = cA
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = jC + 1
	bm = bl
	bn = cA
	goto aP
aO:
	if bk < 4 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 3
	tD = m.G1
	tE = m.G24
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = m.Env.PyErr_Format(m, tF, tD+94881, b+208)
	a = m.M
	B = k
	C = 1324
	D = 0
	goto d
c2:
	jw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jw == 3 {
		goto ed
	}
	bk = jw
	goto aO
eh:
	ju = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ju == 0 {
		e = aJ
		f = aq
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	if bj == 0 {
		e = aJ
		f = aq
		goto a
	}
	tw = m.G52
	jv = *(*int32)(unsafe.Add(a, uint32(tw)))
	if bj == jv {
		goto ei
	}
	tx = m.G25
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = m.G26
	if bj == ty {
		e = aJ
		f = aq
		goto a
	}
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	if bj == tA {
		e = aJ
		f = aq
		goto a
	}
	et = 0
	tB = Fn1841(m, bj, jv)
	a = m.M
	if tB == et {
		g = aJ
		h = aq
		i = et
		j = et
		goto b
	}
ei:
	m.Env.PyErr_Clear(m)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(b)+308))
	ka = k
	cI = tC
	goto aM
c1:
	aJ = 1324
	aq = 0
	tp = *(*int32)(unsafe.Add(a, uint32(b)+308))
	bi = Fn2184(m, tp)
	a = m.M
	if bi == aq {
		e = aJ
		f = aq
		goto a
	}
	ji = Fn2140(m, l0, bi, b+316)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jj {
		goto bl
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jk
	if jk != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bl:
	if ji == 1 {
		goto ej
	}
	if ji != 0 {
		goto eh
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	goto ea
c0:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cG = k
	goto r
ej:
	tr = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = tr
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cy == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jl = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jl {
		goto X
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jm
	if jm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	dG = b
	goto x
eg:
	eu = 0
	jx = 1324
	if bk < eu {
		B = k
		C = jx
		D = eu
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bk
	jy = m.G1
	if bk == 1 {
		goto ek
	}
	jz = 24961
el:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jy + jz
	tH = m.G24
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = m.Env.PyErr_Format(m, tI, jy+48057, b+224)
	a = m.M
	B = k
	C = jx
	D = eu
	goto d
ek:
	jz = 95378
	goto el
ec:
	tM = m.G1
	aK = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aK == 0 {
		eA = tM + 95378
		cH = jI
		eB = 1
		goto W
	}
	bo = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bo
	tN = m.G1
	if bo == 0 {
		eA = tN + 24961
		cH = aK
		eB = 2
		goto W
	}
	jJ = 0
	tO = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	tP = Fn2080(m, tO, 3)
	a = m.M
	if !(jJ <= tP) {
		g = 1324
		h = aK
		i = w
		j = jJ
		goto b
	}
	jK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jK {
		bp = k
		bq = bo
		br = aK
		goto n
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jL
	if jL != 0 {
		bp = w
		bq = bo
		br = aK
		goto n
	}
	ew = w
	jM = bo
	jN = aK
	goto aQ
c7:
	tV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	tW = m.G5
	if tV == tW {
		cG = bp
		goto r
	}
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		e = 1331
		f = cF
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jV = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < jV {
		jW = ex
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = jV + 1
	tX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jW = tX
em:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = jW
	ey = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jX = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < jX {
		jY = ey
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = jX + 1
	tY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jY = tY
en:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = jY
	tZ = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[11])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+48))
	t0 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(t0)+72))
	if j0 == 0 {
		goto eo
	}
	t1 = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, ez, jZ)
	a = m.M
	ar = t1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ar
	j1 = 1331
	if ar != 0 {
		goto eq
	}
	B = A
	C = j1
	D = 0
	goto d
eo:
	t2 = m.Env.PyObject_GetAttr(m, ez, jZ)
	a = m.M
	ar = t2
	goto ep
eq:
	j2 = 0
	t3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	t4 = m.Env.PyDict_SetItem(m, t3, ar, A)
	a = m.M
	if t4 < j2 {
		B = A
		C = j1
		D = j2
		goto d
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < j3 {
		goto bm
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = j4
	if j4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < j5 {
		cG = A
		goto r
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = j6
	if j6 == 0 {
		goto eb
	}
	cG = A
	goto r
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eA
	t6 = m.G1
	t7 = m.G24
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = m.Env.PyErr_Format(m, t8, t6+48057, b+240)
	a = m.M
	g = j9
	h = cH
	i = eC
	j = 0
	goto b
cU:
	kd = 0
	ke = m.Env.PyObject_IsTrue(m, bs)
	a = m.M
	if kd <= ke {
		kf = ke
		goto cV
	}
	e = 1333
	f = kd
	goto a
cW:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	km = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	um = m.G30
	if km == um {
		goto er
	}
	un = m.G31
	if km != un {
		goto es
	}
er:
	kn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if kn <= 1073741823 {
		goto et
	}
	eH = aL
	eI = 0
	eJ = 0
bn:
	ku = eD
	kv = 0
	d = eH
	kw = eI
	cK = eJ
	goto aA
cY:
	kk = m.Env.PyErr_Occurred(m)
	a = m.M
	if kk == 0 {
		goto bo
	}
	uj = m.G15
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ul = m.Env.PyErr_GivenExceptionMatches(m, kk, uk)
	a = m.M
	if ul != 0 {
		goto eu
	}
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kl
	e = 1335
	f = kl
	goto a
bo:
	eG = Fn1813(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eG
	if eG != 0 {
		ad = eG
		goto aw
	}
	e = 1335
	f = 0
	goto a
eu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
es:
	kp = 1342
	kq = 0
	cJ = m.Env.PyObject_GetIter(m, aL)
	a = m.M
	if cJ != 0 {
		goto ev
	}
	kr = 0
	g = kp
	h = kr
	i = kq
	j = kr
	goto b
et:
	*(*int32)(unsafe.Add(a, uint32(aL))) = kn + 1
	ko = 0
	eH = aL
	eI = ko
	eJ = ko
	goto bn
ev:
	ks = 0
	uo = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(uo)+112))
	if kt == ks {
		g = kp
		h = cJ
		i = kq
		j = ks
		goto b
	}
	eH = cJ
	eI = -1
	eJ = kt
	goto bn
ew:
	e = 1366
	f = d
	goto a
cH:
	kx = as
	at = aM
ex:
	if cK != 0 {
		goto ey
	}
	up = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uq = m.G30
	ky = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if up != uq {
		goto ez
	}
	if ky <= at {
		goto s
	}
	ur = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(ur+at<<2)))
	kz = *(*int32)(unsafe.Add(a, uint32(eL)))
	if kz < 1073741824 {
		eN = eL
		kB = kz
		goto bp
	}
	cL = eL
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cL
	kJ = cL
	E = at + 1
eA:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kJ
	if cN == 0 {
		goto Y
	}
	kK = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kK {
		goto Y
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kL
	if kL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
Y:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eR
	kM = m.Env.PyList_New(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kM
	if kM != 0 {
		goto eB
	}
	g = 1343
	h = d
	i = eR
	j = 0
	goto b
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	aX = ab
	dy = 1343
	dz = d
	dA = bT
	dB = y
	goto l
t:
	e = 1343
	f = d
	goto a
br:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = pd
	goto t
eD:
	pd = 0
	goto br
s:
	kD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kD {
		goto bs
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kE
	if kE != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bs:
	cM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cM != 0 {
		goto eE
	}
	e = 1373
	f = 0
	goto a
ey:
	eO = m.T0[cK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eO
	if eO != 0 {
		kJ = eO
		E = at
		goto eA
	}
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC == 0 {
		goto s
	}
	us = m.G25
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	uu = Fn1841(m, kC, ut)
	a = m.M
	if uu != 0 {
		goto eF
	}
	e = 1342
	f = d
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(eN))) = kB + 1
	cL = eN
	goto bq
ez:
	if ky <= at {
		goto s
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d+16+at<<2)))
	kA = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kA {
		cL = eM
		goto bq
	}
	eN = eM
	kB = kA
	goto bp
eF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
eE:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kF = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < kF {
		kG = eP
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = kF + 1
	uv = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kG = uv
eG:
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = kG
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kH = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < kH {
		kI = eQ
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kH + 1
	uw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kI = uw
eH:
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = kI
	ux = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cM
	Fn1763(m, ux)
	a = m.M
	cd = l0
	dF = b
	goto k
eB:
	kN = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[2])))
	eS = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[12])))
	uz = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, uy, eS, uz)
	a = m.M
	if bu == 0 {
		goto eI
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kO {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = kO + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bu
	cO = bu
eK:
	uD = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	uE = m.G21
	if uD == uE {
		goto eL
	}
	cP = -2147483647
	cQ = dH
	T = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = T
	uF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(b)+312))
	kW = 0
	F = Fn1802(m, uG, cQ, cP, kW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = F
	if T == kW {
		goto aa
	}
	kX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kX {
		goto aa
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kY
	if kY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+312))
	kZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kZ {
		goto bt
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = k0
	if k0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bt:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aN
	k1 = 1343
	if F != 0 {
		goto eM
	}
	p = l0
	q = l1
	o = b
	r = k1
	s = d
	t = 0
	u = aN
	goto c
eI:
	kP = m.Env.PyErr_Occurred(m)
	a = m.M
	if kP == 0 {
		goto bu
	}
	uA = m.G15
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_GivenExceptionMatches(m, kP, uB)
	a = m.M
	if uC != 0 {
		goto eN
	}
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = kQ
	kR = kQ
eO:
	p = l0
	q = l1
	o = b
	r = 1343
	s = d
	t = 0
	u = kR
	goto c
bu:
	eT = Fn1813(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eT
	if eT != 0 {
		cO = eT
		goto eK
	}
	kR = 0
	goto eO
eN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
eL:
	eU = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	kS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kS {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = kS + 1
eP:
	kT = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < kT {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = kT + 1
eQ:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eU
	eW = 2
	eX = b + 272
	kU = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < kU {
		cP = eW
		cQ = eX
		T = bv
		goto Z
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = kV
	if kV != 0 {
		cP = eW
		cQ = eX
		T = bv
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	cP = eW
	cQ = eX
	T = bv
	goto Z
eM:
	k2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	uH = m.G30
	if k2 == uH {
		goto eR
	}
	uI = m.G31
	if k2 != uI {
		goto eS
	}
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = F
	k3 = 0
	k4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < k4 {
		cT = k3
		bw = k3
		goto ab
	}
	k5 = k4 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = k5
	k6 = 0
	e0 = k5
	cR = k6
	cS = k6
eT:
	if 1073741823 < e0 {
		cT = cR
		bw = cS
		goto ab
	}
	k8 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = k8
	if k8 != 0 {
		cT = cR
		bw = cS
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	cT = cR
	bw = cS
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	K = kx
	U = cT
bv:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bw != 0 {
		goto eU
	}
	uL = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	uM = m.G30
	k9 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if uL != uM {
		goto eV
	}
	if k9 <= U {
		goto bw
	}
	uN = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(uN+U<<2)))
	la = *(*int32)(unsafe.Add(a, uint32(e1)))
	if la < 1073741824 {
		e3 = e1
		lc = la
		goto bx
	}
	e4 = e1
by:
	n = e4
	gj = U + 1
eW:
	oF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	xg = m.G31
	if oF == xg {
		goto eX
	}
	xh = m.G30
	if oF != xh {
		goto eY
	}
	oG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if oG != 2 {
		bQ = oG
		goto bz
	}
	oH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < oI {
		oJ = oH
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = oI + 1
	xi = *(*int32)(unsafe.Add(a, uint32(n)+12))
	oJ = xi
eZ:
	gk = *(*int32)(unsafe.Add(a, uint32(oJ)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(gk)))
	if oK <= 1073741823 {
		oR = dg
		gn = gk
		oS = oK
		goto bA
	}
	bR = dg
	bS = gk
bB:
	oT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oT {
		av = bR
		bU = bS
		goto u
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oU
	if oU == 0 {
		o5 = bR
		o6 = n
		o7 = bS
		goto bC
	}
	av = bR
	bU = bS
u:
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	if di == 0 {
		goto ac
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < o8 {
		goto ac
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = o9
	if o9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ac:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bU
	if dj == 0 {
		goto ad
	}
	pa = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < pa {
		goto ad
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = pb
	if pb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ad:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+308))
	xx = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if xx <= gq {
		goto e0
	}
	pc = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < pc {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = pc + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = gq + 1
	xy = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	*(*int32)(unsafe.Add(a, uint32(xy+gq<<2))) = dk
	K = av
	U = gj
	goto bv
eS:
	eZ = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eZ
	if eZ == 0 {
		p = l0
		q = l1
		o = b
		r = k1
		s = d
		t = 0
		u = aN
		goto c
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(uJ)+112))
	if k7 == 0 {
		goto t
	}
	uK = *(*int32)(unsafe.Add(a, uint32(F)))
	e0 = uK
	cR = -1
	cS = k7
	goto eT
ae:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	lg = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < lg {
		goto bD
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = lh
	if lh != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bD:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uR
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = li
	if cU == li {
		goto af
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lj {
		goto af
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lk
	if lk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
af:
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ll
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uS = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if uS == ll {
		goto e2
	}
	uT = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(uT)))
	lm = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < lm {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = lm + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e7
e4:
	e8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = e8
	if e8 != 0 {
		goto e5
	}
	p = l0
	q = l1
	o = b
	r = 1344
	s = d
	t = 0
	u = aN
	goto c
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	goto ae
eU:
	ld = m.T0[bw].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	if ld != 0 {
		n = ld
		gj = U
		goto eW
	}
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = le
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf == le {
		goto ae
	}
	uO = m.G25
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = Fn1841(m, lf, uP)
	a = m.M
	if uQ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bx:
	*(*int32)(unsafe.Add(a, uint32(e3))) = lc + 1
	e4 = e3
	goto by
eV:
	if k9 <= U {
		goto bw
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bx+U<<2+16)))
	lb = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lb {
		e4 = e2
		goto by
	}
	e3 = e2
	lc = lb
	goto bx
e2:
	ln = 0
	lo = Fn2114(m, e6, ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lo
	if lo != 0 {
		goto e4
	}
	g = 1344
	h = d
	i = ln
	j = 0
	goto b
e5:
	uU = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[13])))
	lp = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < lp {
		cV = e8
		lq = e9
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = lp + 1
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[13])))
	uX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	cV = uX
	lq = uW
e6:
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = lq
	uY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = uY
	cW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cV
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lr
	if cW == lr {
		goto ag
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ls {
		goto ag
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lt
	if lt != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ag:
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lu
	lv = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[2])))
	fa = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[14])))
	u0 = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, uZ, fa, u0)
	a = m.M
	if by == lu {
		goto e7
	}
	lw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lw {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = lw + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = by
	lA = by
e9:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = lA
	if cX == 0 {
		goto ah
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lB {
		goto ah
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lC
	if lC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ah:
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lD
	lE = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[2])))
	fc = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[8])))
	u5 = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, u4, fc, u5)
	a = m.M
	if bz == lD {
		goto fa
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lF {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = lF + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bz
	lI = bz
fc:
	fe = 1346
	cY = 0
	u9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lJ = m.Env.PyObject_IsInstance(m, u9, lI)
	a = m.M
	if lJ != -1 {
		goto fd
	}
	g = fe
	h = d
	i = 0
	j = cY
	goto b
e7:
	lx = m.Env.PyErr_Occurred(m)
	a = m.M
	if lx == 0 {
		goto bE
	}
	u1 = m.G15
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = m.Env.PyErr_GivenExceptionMatches(m, lx, u2)
	a = m.M
	if u3 != 0 {
		goto fe
	}
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ly
	lz = ly
ff:
	p = l0
	q = l1
	o = b
	r = 1345
	s = d
	t = 0
	u = lz
	goto c
bE:
	fb = Fn1813(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fb
	if fb != 0 {
		lA = fb
		goto e9
	}
	lz = aN
	goto ff
fe:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
ai:
	p = l0
	q = l1
	o = b
	r = 1346
	s = d
	t = 0
	u = gi
	goto c
fa:
	lG = m.Env.PyErr_Occurred(m)
	a = m.M
	if lG == 0 {
		goto bF
	}
	u6 = m.G15
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	u8 = m.Env.PyErr_GivenExceptionMatches(m, lG, u7)
	a = m.M
	if u8 != 0 {
		goto fg
	}
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lH
	gi = lH
	goto ai
bF:
	fd = Fn1813(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fd
	if fd == 0 {
		gi = aN
		goto ai
	}
	lI = fd
	goto fc
fg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bF
fd:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+312))
	lK = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < lK {
		goto bG
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = lL
	if lL != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bG:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lM
	if lJ == lM {
		goto bH
	}
	lN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lN
	lO = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[2])))
	fg = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[7])))
	vb = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, va, fg, vb)
	a = m.M
	if bA == lN {
		goto fh
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lP {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = lP + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bA
	V = bA
fj:
	vf = *(*int32)(unsafe.Add(a, uint32(V)+4))
	vg = m.G21
	if vf == vg {
		goto fk
	}
	cZ = dH
	c0 = -2147483647
	au = V
aj:
	vh = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = vh
	vi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = vi
	lV = 0
	vj = Fn1802(m, au, cZ, c0, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = vj
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if c1 == lV {
		goto ak
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < lW {
		goto ak
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = lX
	if lX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lY {
		goto bI
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lZ
	if lZ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bI:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fm
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if c2 == fm {
		gi = fm
		goto ai
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < l3 {
		l4 = c2
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = l3 + 1
	vk = *(*int32)(unsafe.Add(a, uint32(b)+312))
	l4 = vk
fl:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l4
	if c3 == 0 {
		goto al
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < l5 {
		goto al
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = l6
	if l6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
al:
	vl = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if vl == aP {
		goto bJ
	}
	vm = m.G11
	if aP == vm {
		goto bJ
	}
	vn = m.G5
	if aP != vn {
		goto fm
	}
bJ:
	vo = m.G12
	c4 = aP
	l9 = base.B2i32(aP != vo)
fn:
	ma = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ma {
		goto bK
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = mb
	if mb != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	if l9 != 0 {
		goto bH
	}
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = mc
	md = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[2])))
	fn = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[15])))
	vr = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, vq, fn, vr)
	a = m.M
	if bB == mc {
		goto fo
	}
	me = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < me {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = me + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bB
	c5 = bB
fq:
	vv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if vv != 0 {
		goto fr
	}
	mh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mh + 19206
	vw = m.G37
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	vy = m.Env.PyErr_Format(m, vx, mh+9457, b+144)
	a = m.M
	e = 1348
	f = d
	goto a
bH:
	mA = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[2])))
	fv = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[8])))
	vF = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, vE, fv, vF)
	a = m.M
	if bC == 0 {
		goto fs
	}
	mB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < mB {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = mB + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bC
	mF = bC
fu:
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mG = m.Env.PyObject_IsInstance(m, vJ, mF)
	a = m.M
	if mG != -1 {
		goto fv
	}
	g = 1350
	h = d
	i = 0
	j = cY
	goto b
fh:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto bL
	}
	vc = m.G15
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	ve = m.Env.PyErr_GivenExceptionMatches(m, lQ, vd)
	a = m.M
	if ve != 0 {
		goto fw
	}
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fh
	g = fe
	h = d
	i = fh
	j = fh
	goto b
bL:
	fi = Fn1813(m, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fi
	if fi != 0 {
		V = fi
		goto fj
	}
	g = fe
	h = d
	i = 0
	j = cY
	goto b
fw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bL
fk:
	fj = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fj
	aO = *(*int32)(unsafe.Add(a, uint32(V)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < lR {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = lR + 1
fx:
	lS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lS {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = lS + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aO
	fk = 2
	fl = b + 272
	lT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lT {
		cZ = fl
		c0 = fk
		au = aO
		goto aj
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lU
	if lU != 0 {
		cZ = fl
		c0 = fk
		au = aO
		goto aj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	cZ = fl
	c0 = fk
	au = aO
	goto aj
fm:
	l7 = 0
	l8 = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if !(l7 <= l8) {
		g = 1346
		h = d
		i = l7
		j = 0
		goto b
	}
	vp = *(*int32)(unsafe.Add(a, uint32(b)+312))
	c4 = vp
	l9 = base.B2i32(l8 == 0)
	goto fn
fr:
	vz = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	vA = m.G21
	if vz != vA {
		c6 = -2147483645
		c7 = g2
		W = 0
		goto am
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aQ
	fp = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mi {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mi + 1
fz:
	mj = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mj {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = mj + 1
fA:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fp
	fr = 4
	fs = b + 272
	mk = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < mk {
		c6 = fr
		c7 = fs
		W = aQ
		goto am
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = ml
	if ml != 0 {
		c6 = fr
		c7 = fs
		W = aQ
		goto am
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	c6 = fr
	c7 = fs
	W = aQ
am:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = W
	vB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = vB
	yX = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = yX
	vC = *(*int32)(unsafe.Add(a, uint32(b)+308))
	mm = 0
	vD = Fn1802(m, vC, c7, c6, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = vD
	if W == mm {
		goto an
	}
	mn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mn {
		goto an
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mo
	if mo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
an:
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = mp
	ft = *(*int32)(unsafe.Add(a, uint32(b)+308))
	mq = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mq {
		goto bM
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = mr
	if mr != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	ms = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ms != 0 {
		goto fB
	}
	ae = l0
	af = l1
	ag = b
	ah = 1348
	ai = d
	aj = mp
	ak = 0
	goto i
fC:
	e = 1348
	f = d
	goto a
fo:
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf == 0 {
		goto bN
	}
	vs = m.G15
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_GivenExceptionMatches(m, mf, vt)
	a = m.M
	if vu != 0 {
		goto fD
	}
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = mg
	qp = d
	qq = mg
	goto az
bN:
	fo = Fn1813(m, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fo
	if fo == 0 {
		goto fC
	}
	c5 = fo
	goto fq
fD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bN
fB:
	mt = Fn2140(m, l0, ms, b+316)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mu = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < mu {
		goto bO
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = mv
	if mv != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bO:
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mw
	if mt == 1 {
		goto fE
	}
	if mt != 0 {
		p = l0
		q = l1
		o = b
		r = 1348
		s = d
		t = 0
		u = mw
		goto c
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	as = mz
	eK = 1
	aM = E
	goto aB
fE:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cK
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c8 == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	mx = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mx {
		goto ao
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = my
	if my != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	dG = b
	goto x
fs:
	mC = m.Env.PyErr_Occurred(m)
	a = m.M
	if mC == 0 {
		goto bP
	}
	vG = m.G15
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	vI = m.Env.PyErr_GivenExceptionMatches(m, mC, vH)
	a = m.M
	if vI != 0 {
		goto fF
	}
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mD
	mE = mD
fG:
	p = l0
	q = l1
	o = b
	r = 1350
	s = d
	t = 0
	u = mE
	goto c
bP:
	fw = Fn1813(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fw
	if fw != 0 {
		mF = fw
		goto fu
	}
	mE = 0
	goto fG
fF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bP
fv:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mH = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mH {
		goto bQ
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = mI
	if mI != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bQ:
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mJ
	if mG == mJ {
		goto fH
	}
	vK = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[11])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	vL = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(vL)+72))
	if mL == 0 {
		goto fI
	}
	vM = m.T0[mL].(func(*base.Module, int32, int32) int32)(m, fy, mK)
	a = m.M
	fz = vM
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fz
	if fz != 0 {
		goto fK
	}
	mM = 0
	p = l0
	q = l1
	o = b
	r = 1351
	s = d
	t = mM
	u = mM
	goto c
bR:
	g = 1351
	h = d
	i = oE
	j = 0
	goto b
fH:
	nI = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[2])))
	fT = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[14])))
	wo = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, wn, fT, wo)
	a = m.M
	if bJ == 0 {
		goto fL
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fU {
		bK = bJ
		dc = fU
		goto bS
	}
	nJ = fU + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = nJ
	bK = bJ
	dc = nJ
bS:
	wt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 1073741823 < dc {
		goto bT
	}
	nL = dc + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = nL
	if nL != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bT:
	if wt == bK {
		N = K
		O = E
		goto e
	}
	wu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+4))
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(wv)+87)))
	if ww&8 != 0 {
		N = K
		O = E
		goto e
	}
	Fn2068(m, l1, b+300, b+296, b+292)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = G
	nM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nM {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = nM + 1
fM:
	nN = -1
	fW = 0
fN:
	nO = nN + 1
	wx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if wx <= nO {
		goto fO
	}
	wy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(wy+fW)))
	nP = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nP {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = nP + 1
fP:
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dd
	if de == 0 {
		goto ap
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nQ {
		goto ap
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = nR
	if nR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nS {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = nS + 1
fQ:
	nT = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[2])))
	fX = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[14])))
	wA = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, wz, fX, wA)
	a = m.M
	if bL == 0 {
		goto fR
	}
	nU = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < nU {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = nU + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bL
	nY = bL
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = nY
	wE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = wE
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Z
	wH = m.Env.PyObject_VectorcallMethod(m, wG, b+272, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = wH
	nZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nZ {
		goto bU
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = n0
	if n0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bU:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	n1 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < n1 {
		goto bV
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = n2
	if n2 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
bV:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = df
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if n3 != 0 {
		goto fU
	}
	aR = 1358
	bO = df
v:
	Fn1763(m, bO)
	a = m.M
	aS = 0
	Fn1763(m, aS)
	a = m.M
	wX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn1763(m, wX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aS
	wY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn1763(m, wY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aS
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn1763(m, wZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aS
	w0 = m.G4
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	w2 = Fn2069(m, l1, w1)
	a = m.M
	if w2 == aS {
		gf = aR
		goto bW
	}
	ga = m.G1
	Fn1806(m, ga+19833, aR, ga+2056)
	a = m.M
	Fn2066(m, l1, b+304, b+312, b+308)
	a = m.M
	gb = 1364
	w3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[17])))
	aa = Fn1801(m, w3)
	a = m.M
	if aa == 0 {
		gf = gb
		goto bW
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	w5 = m.G21
	if w4 == w5 {
		goto fV
	}
	bP = aa
	or = -2147483647
	ge = 0
	os = dH
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ge
	w6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = w6
	aT = Fn1802(m, bP, os, or, 0)
	a = m.M
	Fn1763(m, ge)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ot {
		goto bX
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ou
	if ou != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bX:
	if aT != 0 {
		goto fX
	}
	gf = gb
bW:
	oC = gf
	oD = 0
fY:
	xd = *(*int32)(unsafe.Add(a, uint32(b)+300))
	xe = *(*int32)(unsafe.Add(a, uint32(b)+296))
	xf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn2070(m, l1, xd, xe, xf)
	a = m.M
	g = oC
	h = d
	i = oD
	j = aS
	goto b
fI:
	vN = m.Env.PyObject_GetAttr(m, fy, mK)
	a = m.M
	fz = vN
	goto fJ
fK:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vO = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	if vO == 0 {
		goto fZ
	}
	vP = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(vP)))
	mN = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mN {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = mN + 1
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fB
f1:
	mP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[2])))
	fD = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[14])))
	vR = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, vQ, fD, vR)
	a = m.M
	if bD == 0 {
		goto f2
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mQ {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = mQ + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bD
	mT = bD
f4:
	L = 1351
	X = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if X == 0 {
		e = L
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = mT
	vV = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = vV
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	vW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	vX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mU = m.Env.PyDict_GetItemWithError(m, vW, vX)
	a = m.M
	if mU != 0 {
		l = mU
		goto f5
	}
	vY = m.Env.PyErr_Occurred(m)
	a = m.M
	if vY != 0 {
		goto f6
	}
	l = X
f5:
	mV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mV {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = mV + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = l
	fF = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mW = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < mW {
		goto bY
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = mX
	if mX != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	mY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < mY {
		goto bZ
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = mZ
	if mZ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bZ:
	m0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vZ = m.G31
	if m0 == vZ {
		goto f8
	}
	v0 = m.G30
	if m0 != v0 {
		goto f9
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if m1 != 2 {
		bE = m1
		goto b0
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < m3 {
		m4 = m2
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = m3 + 1
	v1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m4 = v1
ga:
	fH = *(*int32)(unsafe.Add(a, uint32(m4)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < m5 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = m5 + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fH
	bF = fG
b1:
	nc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nc {
		bG = bF
		bH = b + 304
		goto w
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nd
	ne = b + 304
	if nd == 0 {
		nt = l
		nu = bF
		nv = ne
		goto b2
	}
	bG = bF
	bH = ne
w:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = nw
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bG
	if da == nw {
		goto aq
	}
	nx = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nx {
		goto aq
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = ny
	if ny != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aq:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	wi = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = wi
	nz = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < nz {
		goto b3
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = nA
	if nA != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
b3:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = nB
	bI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bI
	if bI != 0 {
		goto gc
	}
	g = 1352
	h = d
	i = nB
	j = 0
	goto b
fZ:
	fC = 0
	mO = Fn2114(m, fA, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = mO
	if mO == fC {
		oE = fC
		goto bR
	}
	goto f1
b2:
	m.Env.X_Py_Dealloc(m, nt)
	a = m.M
	bG = nu
	bH = nv
	goto w
f9:
	nf = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = nf
	if nf == 0 {
		e = L
		f = d
		goto a
	}
	ng = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ng {
		goto b4
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nh
	if nh != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b4:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fK
	ni = *(*int32)(unsafe.Add(a, uint32(b)+308))
	v9 = *(*int32)(unsafe.Add(a, uint32(ni)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(v9)+112))
	Y = m.T0[fL].(func(*base.Module, int32) int32)(m, ni)
	a = m.M
	if Y == fK {
		nk = fK
		goto gd
	}
	wa = *(*int32)(unsafe.Add(a, uint32(b)+308))
	nj = m.T0[fL].(func(*base.Module, int32) int32)(m, wa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = nj
	if nj != 0 {
		goto ge
	}
	nk = 1
gd:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+308))
	nl = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < nl {
		goto b5
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = nm
	if nm != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
b5:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fN
	wb = Fn2077(m)
	a = m.M
	if wb != 0 {
		g = L
		h = d
		i = Y
		j = fN
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nk
	nn = m.G1
	if Y != 0 {
		goto gf
	}
	no = 24961
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = nn + no
	wc = m.G24
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = m.Env.PyErr_Format(m, wd, nn+48057, b+128)
	a = m.M
	g = L
	h = d
	i = Y
	j = fN
	goto b
gh:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	na = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < na {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = na + 1
gi:
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fJ
	nb = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < nb {
		bF = c9
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = nb + 1
	bF = c9
	goto b1
b0:
	if bE < 3 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	v2 = m.G1
	v3 = m.G24
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, v2+94881, b+96)
	a = m.M
	e = L
	f = d
	goto a
f8:
	m7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if m7 == 2 {
		goto gh
	}
	bE = m7
	goto b0
f6:
	m6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = m6
	g = L
	h = d
	i = X
	j = m6
	goto b
gk:
	e = 1351
	f = d
	goto a
f2:
	mR = m.Env.PyErr_Occurred(m)
	a = m.M
	if mR == 0 {
		goto b6
	}
	vS = m.G15
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	vU = m.Env.PyErr_GivenExceptionMatches(m, mR, vT)
	a = m.M
	if vU != 0 {
		goto gl
	}
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = mS
	oE = mS
	goto bR
b6:
	fE = Fn1813(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fE
	if fE == 0 {
		goto gk
	}
	mT = fE
	goto f4
gl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b6
gj:
	fI = 0
	if bE < fI {
		aY = L
		aZ = d
		a0 = fI
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	m8 = m.G1
	if bE == 1 {
		goto gm
	}
	m9 = 24961
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = m8 + m9
	v6 = m.G24
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = m.Env.PyErr_Format(m, v7, m8+48057, b+112)
	a = m.M
	g = L
	h = d
	i = fI
	j = 0
	goto b
gm:
	m9 = 95378
	goto gn
ge:
	np = 0
	wf = *(*int32)(unsafe.Add(a, uint32(b)+308))
	wg = m.T0[fL].(func(*base.Module, int32) int32)(m, wf)
	a = m.M
	wh = Fn2080(m, wg, 2)
	a = m.M
	if wh < np {
		g = L
		h = d
		i = Y
		j = np
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+308))
	nq = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < nq {
		bG = Y
		bH = b + 308
		goto w
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = nr
	ns = b + 308
	if nr != 0 {
		bG = Y
		bH = ns
		goto w
	}
	nt = fO
	nu = Y
	nv = ns
	goto b2
gf:
	no = 95378
	goto gg
gc:
	wj = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[13])))
	nC = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < nC {
		nD = fQ
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = nC + 1
	wk = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[13])))
	nD = wl
gp:
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = nD
	fR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nE = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < nE {
		nF = fR
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = nE + 1
	wm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nF = wm
gq:
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = nF
	fS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bI
	nG = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < nG {
		N = K
		O = E
		goto e
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = nH
	if nH != 0 {
		N = K
		O = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	N = K
	O = E
	goto e
fL:
	nK = m.Env.PyErr_Occurred(m)
	a = m.M
	if nK == 0 {
		goto b7
	}
	wp = m.G15
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	wr = m.Env.PyErr_GivenExceptionMatches(m, nK, wq)
	a = m.M
	if wr != 0 {
		goto gr
	}
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fV
	g = 1353
	h = d
	i = fV
	j = fV
	goto b
b7:
	db = Fn1813(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = db
	if db != 0 {
		goto gs
	}
	g = 1353
	h = d
	i = 0
	j = cY
	goto b
gr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b7
gs:
	ws = *(*int32)(unsafe.Add(a, uint32(db)))
	bK = db
	dc = ws
	goto bS
b8:
	*(*int32)(unsafe.Add(a, uint32(ok))) = 0
	aR = ol
	bO = om
	goto v
j:
	wU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn1763(m, wU)
	a = m.M
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f9
	wV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn1763(m, wV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f9
	wW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn1763(m, wW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f9
	N = K
	O = E
	goto e
b9:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto j
gt:
	f3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f3
	if f3 != 0 {
		goto gu
	}
	aR = 1360
	bO = df
	goto v
fO:
	nW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nW {
		goto j
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nX
	if nX != 0 {
		goto j
	}
	goto b9
fR:
	nV = m.Env.PyErr_Occurred(m)
	a = m.M
	if nV == 0 {
		goto ca
	}
	wB = m.G15
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = m.Env.PyErr_GivenExceptionMatches(m, nV, wC)
	a = m.M
	if wD != 0 {
		goto gv
	}
	ok = b + 308
	ol = 1358
	om = Z
	goto b8
ca:
	fY = Fn1813(m, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fY
	if fY != 0 {
		nY = fY
		goto fT
	}
	aR = 1358
	bO = Z
	goto v
gv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ca
fU:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < n4 {
		goto cb
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = n5
	if n5 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
cb:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = n6
	n7 = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[2])))
	f1 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[14])))
	wJ = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, wI, f1, wJ)
	a = m.M
	if bM == n6 {
		goto gw
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < n8 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = n8 + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bM
	bN = bM
gy:
	wN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	oa = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < oa {
		goto cc
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ob
	if ob != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	if wN == bN {
		nN = nO
		fW = fW + 4
		goto fN
	}
	goto gt
gw:
	n9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n9 == 0 {
		goto cd
	}
	wK = m.G15
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	wM = m.Env.PyErr_GivenExceptionMatches(m, n9, wL)
	a = m.M
	if wM != 0 {
		goto gz
	}
	ok = b + 312
	ol = 1359
	om = 0
	goto b8
cd:
	f2 = Fn1813(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f2
	if f2 != 0 {
		bN = f2
		goto gy
	}
	aR = 1359
	bO = df
	goto v
gz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cd
gu:
	wO = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[13])))
	oc = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < oc {
		f5 = f3
		od = f4
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = oc + 1
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[13])))
	wR = *(*int32)(unsafe.Add(a, uint32(b)+312))
	f5 = wR
	od = wQ
gA:
	*(*int32)(unsafe.Add(a, uint32(f5)+16)) = od
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	oe = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < oe {
		f7 = f5
		of = f6
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = oe + 1
	wS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	wT = *(*int32)(unsafe.Add(a, uint32(b)+312))
	f7 = wT
	of = wS
gB:
	*(*int32)(unsafe.Add(a, uint32(f7)+20)) = of
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f7
	og = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < og {
		goto ce
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = oh
	if oh != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oi {
		goto j
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oj
	if oj != 0 {
		goto j
	}
	goto b9
fX:
	w7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	w8 = Fn2098(m, w7, aT)
	a = m.M
	if w8 == -1 {
		oC = gb
		oD = aT
		goto fY
	}
	ov = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ov {
		goto cf
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ow
	if ow != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cf:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ox = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < ox {
		goto cg
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = oy
	if oy != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(b)+312))
	oz = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < oz {
		goto ch
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = oA
	if oA != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
ch:
	oB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = oB
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn1763(m, w9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = oB
	xa = *(*int32)(unsafe.Add(a, uint32(b)+300))
	xb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	xc = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn2070(m, l1, xa, xb, xc)
	a = m.M
	kx = K
	at = E
	goto ex
fV:
	gc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	on = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < on {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = on + 1
gC:
	oo = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < oo {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = oo + 1
gD:
	op = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < op {
		goto ci
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = oq
	if oq != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ci:
	bP = gc
	or = 2
	ge = gd
	os = b + 272
	goto fW
bC:
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
	av = o5
	bU = o7
	goto u
eY:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y == 0 {
		pd = n
		goto br
	}
	oV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oV {
		goto cj
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oW
	if oW != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cj:
	xq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(xq)+112))
	ab = m.T0[gp].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ab != 0 {
		goto gE
	}
	oX = 0
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	oY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < oY {
		goto ck
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = oZ
	if oZ != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ck:
	o0 = 1343
	xr = Fn2077(m)
	a = m.M
	if xr != 0 {
		aB = ab
		aC = o0
		aD = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oX
	o1 = m.G1
	if ab != 0 {
		goto gG
	}
	o2 = 24961
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o1 + o2
	xs = m.G24
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	xu = m.Env.PyErr_Format(m, xt, o1+48057, b+32)
	a = m.M
	aB = ab
	aC = o0
	aD = d
	goto g
bA:
	*(*int32)(unsafe.Add(a, uint32(gn))) = oS + 1
	bR = oR
	bS = gn
	goto bB
gI:
	dh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	oP = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < oP {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = oP + 1
gJ:
	gm = *(*int32)(unsafe.Add(a, uint32(n)+20))
	oQ = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741824 <= oQ {
		bR = dh
		bS = gm
		goto bB
	}
	oR = dh
	gn = gm
	oS = oQ
	goto bA
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = n
	if bQ < 3 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	xj = m.G1
	xk = m.G24
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = m.Env.PyErr_Format(m, xl, xj+94881, b)
	a = m.M
	goto t
eX:
	oL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if oL == 2 {
		goto gI
	}
	bQ = oL
	goto bz
gK:
	gl = 0
	oM = 1343
	if bQ < gl {
		aY = oM
		aZ = d
		a0 = gl
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ
	oN = m.G1
	if bQ == 1 {
		goto gL
	}
	oO = 24961
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oN + oO
	xn = m.G24
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	xp = m.Env.PyErr_Format(m, xo, oN+48057, b+16)
	a = m.M
	g = oM
	h = d
	i = gl
	j = 0
	goto b
gL:
	oO = 95378
	goto gM
gN:
	xv = m.T0[gp].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	xw = Fn2080(m, xv, 2)
	a = m.M
	if xw < 0 {
		goto eC
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < o3 {
		av = ab
		bU = bT
		goto u
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = o4
	if o4 != 0 {
		av = ab
		bU = bT
		goto u
	}
	o5 = ab
	o6 = y
	o7 = bT
	goto bC
gE:
	bT = m.T0[gp].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bT != 0 {
		goto gN
	}
	oX = 1
	goto gF
gG:
	o2 = 95378
	goto gH
e0:
	xz = m.Env.PyList_Append(m, bV, dk)
	a = m.M
	if xz == 0 {
		K = av
		U = gj
		goto bv
	}
	goto eD
F:
	goto ew
cJ:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn == 0 {
		goto cl
	}
	xF = m.G15
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = m.Env.PyErr_GivenExceptionMatches(m, pn, xG)
	a = m.M
	if xH != 0 {
		goto gO
	}
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gv
	g = 1366
	h = d
	i = gv
	j = gv
	goto b
cl:
	gw = Fn1813(m, gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gw
	if gw == 0 {
		goto F
	}
	ac = gw
	goto cL
gO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cl
cM:
	gx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gx
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	po = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < po {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = po + 1
gP:
	pp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < pp {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = pp + 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aU
	gy = 1
	gz = b + 272
	pq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < pq {
		dl = gy
		dm = gz
		aw = aU
		goto E
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = pr
	if pr != 0 {
		dl = gy
		dm = gz
		aw = aU
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	dl = gy
	dm = gz
	aw = aU
	goto E
aI:
	m.Env.X_Py_Dealloc(m, p8)
	a = m.M
	b3 = p6
	b4 = p7
	b5 = p9
	goto m
cP:
	pR = m.Env.PyObject_GetIter(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = pR
	if pR != 0 {
		goto gR
	}
	pS = 0
	p = l0
	q = l1
	o = b
	r = 1366
	s = d
	t = pS
	u = pS
	goto c
aG:
	*(*int32)(unsafe.Add(a, uint32(gD))) = pM + 1
	b0 = gD
	b1 = pN
	goto aH
gS:
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bZ
	pK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pK {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pK + 1
gT:
	gC = *(*int32)(unsafe.Add(a, uint32(P)+20))
	pL = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741824 <= pL {
		b0 = gC
		b1 = bZ
		goto aH
	}
	pM = pL
	gD = gC
	pN = bZ
	goto aG
aF:
	if bY < 3 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	xS = m.G1
	xT = m.G24
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	xV = m.Env.PyErr_Format(m, xU, xS+94881, b+48)
	a = m.M
	e = 1366
	f = d
	goto a
cO:
	pG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if pG == 2 {
		goto gS
	}
	bY = pG
	goto aF
gU:
	gB = 0
	pH = 1366
	if bY < gB {
		aY = pH
		aZ = d
		a0 = gB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	pI = m.G1
	if bY == 1 {
		goto gV
	}
	pJ = 24961
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pI + pJ
	xW = m.G24
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	xY = m.Env.PyErr_Format(m, xX, pI+48057, b+64)
	a = m.M
	g = pH
	h = d
	i = gB
	j = 0
	goto b
gV:
	pJ = 95378
	goto gW
gR:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+308))
	pT = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < pT {
		goto cm
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = pU
	if pU != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
cm:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gG
	pV = *(*int32)(unsafe.Add(a, uint32(b)+312))
	xZ = *(*int32)(unsafe.Add(a, uint32(pV)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(xZ)+112))
	aV = m.T0[gH].(func(*base.Module, int32) int32)(m, pV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aV
	if aV == gG {
		pW = gG
		goto gX
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	b2 = m.T0[gH].(func(*base.Module, int32) int32)(m, x0)
	a = m.M
	if b2 != 0 {
		goto gY
	}
	pW = 1
gX:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+312))
	pX = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < pX {
		goto cn
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = pY
	if pY != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
cn:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gJ
	pZ = 1366
	x1 = Fn2077(m)
	a = m.M
	if x1 != 0 {
		aY = pZ
		aZ = d
		a0 = gJ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pW
	p0 = m.G1
	if aV != 0 {
		goto gZ
	}
	p1 = 24961
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p0 + p1
	x2 = m.G24
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	x4 = m.Env.PyErr_Format(m, x3, p0+48057, b+80)
	a = m.M
	g = pZ
	h = d
	i = gJ
	j = 0
	goto b
gY:
	p2 = 0
	x5 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	x6 = m.T0[gH].(func(*base.Module, int32) int32)(m, x5)
	a = m.M
	x7 = Fn2080(m, x6, 2)
	a = m.M
	if p2 <= x7 {
		goto g1
	}
	g = 1366
	h = d
	i = b2
	j = p2
	goto b
gZ:
	p1 = 95378
	goto g0
g1:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+312))
	p3 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < p3 {
		b3 = b + 312
		b4 = b2
		b5 = aV
		goto m
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = p4
	p5 = b + 312
	if p4 != 0 {
		b3 = p5
		b4 = b2
		b5 = aV
		goto m
	}
	p6 = p5
	p7 = b2
	p8 = gK
	p9 = aV
	goto aI
aK:
	as = N
	eK = 0
	aM = O
	goto aB
cT:
	yf = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[11])))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	yg = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	qk = *(*int32)(unsafe.Add(a, uint32(yg)+72))
	if qk == 0 {
		goto g2
	}
	yh = m.T0[qk].(func(*base.Module, int32, int32) int32)(m, gL, qj)
	a = m.M
	dq = yh
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dq
	ql = 1372
	if dq == 0 {
		e = ql
		f = d
		goto a
	}
	qm = 0
	yj = *(*int32)(unsafe.Add(a, uint32(c)+88))
	yk = *(*int32)(unsafe.Add(a, uint32(c)+80))
	yl = m.Env.PyDict_SetItem(m, yj, dq, yk)
	a = m.M
	if yl < qm {
		aY = ql
		aZ = d
		a0 = qm
		goto f
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+308))
	qn = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < qn {
		goto co
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = qo
	if qo != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	goto aK
g4:
	g = 1369
	h = d
	i = qg
	j = 0
	goto b
cR:
	qg = 0
	qh = m.Env.PyObject_IsTrue(m, b6)
	a = m.M
	if qh < qg {
		goto g4
	}
	qi = qh
	goto cS
g2:
	yi = m.Env.PyObject_GetAttr(m, gL, qj)
	a = m.M
	dq = yi
	goto g3
cC:
	dr = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	qr = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < qr {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = qr + 1
g5:
	qs = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < qs {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = qs + 1
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dr
	qt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qt {
		goto cp
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qu
	if qu != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cp:
	ay = gN
	qv = dr
	qw = b + 272
	qx = 1
	goto cD
cG:
	qH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	yu = m.G31
	if qH == yu {
		goto g7
	}
	yv = m.G30
	if qH != yv {
		goto g8
	}
	qI = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if qI != 2 {
		b8 = qI
		goto cq
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qK = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < qK {
		qL = qJ
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = qK + 1
	yw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	qL = yw
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b7
	gP = *(*int32)(unsafe.Add(a, uint32(qL)+4))
	qM = *(*int32)(unsafe.Add(a, uint32(gP)))
	if qM <= 1073741823 {
		qT = qM
		gS = gP
		qU = b7
		goto cr
	}
	gT = gP
	gU = b7
cs:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+308))
	qV = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < qV {
		goto ct
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = qW
	if qW != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	ds = gT
	dt = gU
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dt
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ds
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = du
	q8 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = q8
	dv = 1341
	if q8 == du {
		e = dv
		f = du
		goto a
	}
	yL = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[11])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	yM = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(yM)+72))
	if ra == 0 {
		goto ha
	}
	yN = m.T0[ra].(func(*base.Module, int32, int32) int32)(m, g0, q9)
	a = m.M
	aA = yN
hb:
	if aA == 0 {
		e = dv
		f = du
		goto a
	}
	rb = 0
	yP = *(*int32)(unsafe.Add(a, uint32(b)+308))
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	yR = m.Env.PyDict_SetItem(m, yP, aA, yQ)
	a = m.M
	if rb <= yR {
		goto hc
	}
	g = dv
	h = aA
	i = rb
	j = 0
	goto b
cu:
	e = rg
	f = 0
	goto a
g8:
	gW = 1335
	z = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if z == 0 {
		rg = gW
		goto cu
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+308))
	qX = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < qX {
		goto cv
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = qY
	if qY != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
cv:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gY
	yE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(yE)+112))
	aW = m.T0[gZ].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aW
	if aW == gY {
		qZ = gY
		goto hd
	}
	ca = m.T0[gZ].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if ca != 0 {
		goto he
	}
	qZ = 1
hd:
	q0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < q0 {
		goto cw
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = q1
	if q1 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cw:
	q2 = 0
	yF = Fn2077(m)
	a = m.M
	if yF != 0 {
		e = gW
		f = q2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qZ
	q3 = m.G1
	if aW != 0 {
		goto hf
	}
	q4 = 24961
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q3 + q4
	yG = m.G24
	yH = *(*int32)(unsafe.Add(a, uint32(yG)))
	yI = m.Env.PyErr_Format(m, yH, q3+48057, b+192)
	a = m.M
	e = gW
	f = q2
	goto a
cr:
	*(*int32)(unsafe.Add(a, uint32(gS))) = qT + 1
	gT = gS
	gU = qU
	goto cs
hh:
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b9
	qR = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < qR {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = qR + 1
hi:
	gR = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	qS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741824 <= qS {
		gT = gR
		gU = b9
		goto cs
	}
	qT = qS
	gS = gR
	qU = b9
	goto cr
cq:
	if b8 < 3 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	yx = m.G1
	yy = m.G24
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	yA = m.Env.PyErr_Format(m, yz, yx+94881, b+160)
	a = m.M
	e = 1335
	f = 0
	goto a
g7:
	qN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if qN == 2 {
		goto hh
	}
	b8 = qN
	goto cq
hj:
	gQ = 0
	qO = 1335
	if b8 < gQ {
		e = qO
		f = gQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b8
	qP = m.G1
	if b8 == 1 {
		goto hk
	}
	qQ = 24961
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qP + qQ
	yB = m.G24
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = m.Env.PyErr_Format(m, yC, qP+48057, b+176)
	a = m.M
	e = qO
	f = gQ
	goto a
hk:
	qQ = 95378
	goto hl
he:
	q5 = 0
	yJ = m.T0[gZ].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	yK = Fn2080(m, yJ, 2)
	a = m.M
	if q5 <= yK {
		goto hm
	}
	aX = z
	dy = 1335
	dz = ca
	dA = q5
	dB = 0
	goto l
hf:
	q4 = 95378
	goto hg
hm:
	q6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < q6 {
		ds = ca
		dt = aW
		goto ar
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = q7
	if q7 != 0 {
		ds = ca
		dt = aW
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ds = ca
	dt = aW
	goto ar
ha:
	yO = m.Env.PyObject_GetAttr(m, g0, q9)
	a = m.M
	aA = yO
	goto hb
hc:
	rc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < rc {
		goto cx
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = rd
	if rd != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cx:
	dw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dw == 0 {
		rg = dv
		goto cu
	}
	yS = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(dw)+16)) = yS
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	re = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < re {
		rf = g1
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = re + 1
	yT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	rf = yT
hn:
	*(*int32)(unsafe.Add(a, uint32(dw)+20)) = rf
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	yU = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dw
	Fn1763(m, yU)
	a = m.M
	cd = l0
	dF = b
	goto k
}
func Fn2193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var zn, b, zo, zp, zq, zr, lU, lV, lW, lX, lY, lZ, f5, e, l3, f6 int32
	var l4, zs, l5, l6, dB, zt, zu, l7, l8, l9, ma, bJ, mb, zv, dC, zw int32
	var zx, zy, zz, zA, au, mc, md, zB, zC, ja, dD, me, mf, mg, mh, jb int32
	var zD, zE, d, mi, mj, mk, S, ml, mm, zF, zG, zH, mn, zI, mo, mp int32
	var mq, zJ, zK, zL, zM, mr, ms, mt, mu, O, mv, I, f7, zN, zO, f int32
	var mw, zP, mx, zQ, my, f8, mz, zR, mA, mB, dE, zS, zT, mC, mD, mE int32
	var mF, bK, mG, zU, dF, zV, zW, zX, zY, zZ, av, mH, mI, z0, z1, jc int32
	var z2, dG, f9, mJ, mK, z3, mL, z4, z5, jd, mM, z6, aw, mN, mO, G int32
	var mP, mQ, z7, z8, z9, Aa, mR, mS, Ab, W, mT, mU, mV, Ac, dH, Ad int32
	var mW, w, mX, mY, Ae, je, mZ, Af, Ag, jf, m0, Ah, Ai, m1, m2, m3 int32
	var Aj, ga, m4, Ak, m5, Al, m6, m7, m8, aK, jg, k, gb, bL, dI, P int32
	var bM, c, bN, Q, bO, B, bP, D, bQ, aL, bR, H, bS, Am, An, m9 int32
	var Ao, jh, na, ji, nb, nc, jj, jk, nd, ne, Ap, Aq, Ar, As, cp, nf int32
	var ng, nh, ni, At, cq, dJ, nj, Au, jl, Av, dK, nk, nl, Aw, Ax, Ay int32
	var Az, AA, nm, ax, nn, AB, jm, AC, dL, no, np, AD, AE, AF, AG, AH int32
	var nq, cr, AI, AJ, dM, dN, nr, ns, jn, jo, nt, nu, bT, aX, gc, gd int32
	var nv, cs, nw, nx, ny, nz, nA, nB, nC, AK, nD, AL, AM, AN, AO, nE int32
	var nF, AP, nG, AQ, nH, AR, nI, ct, nJ, nK, nL, dO, l, ge, nM, nN int32
	var nO, nP, nQ, nR, AS, AT, cu, jp, nS, nT, nU, AU, AV, AW, AX, AY int32
	var AZ, A0, A1, nV, nW, A2, cv, A3, dP, z, nX, nY, nZ, A4, jq, A5 int32
	var dQ, n0, n1, A6, A7, A8, A9, Ba, n2, ay, Bb, n3, Bc, n4, Bd, Be int32
	var cw, n5, Bf, bU, Bg, Bh, jr, js, n6, n7, n8, n9, cx, oa, ob, dR int32
	var oc, g, od, oe, of, og, oh, oi, oj, Bi, ok, ol, om, Bj, jt, Bk int32
	var dS, on, oo, Bl, Bm, Bn, Bo, Bp, op, aM, Bq, Br, ju, jv, oq, or int32
	var os, ot, cy, dT, ou, ov, ow, h, ox, oy, oz, oA, cz, Bs, oB, oC int32
	var oD, oE, oF, Bt, oG, oH, oI, oJ, Bu, jw, Bv, dU, oK, oL, Bw, Bx int32
	var By, Bz, BA, oM, J, oN, BB, jx, BC, dV, oO, oP, BD, BE, BF, BG int32
	var BH, oQ, T, oR, BI, jy, BJ, dW, oS, oT, BK, BL, BM, BN, BO, oU int32
	var az, oV, BP, jz, BQ, dX, oW, oX, BR, BS, BT, BU, BV, oY, cA, BW int32
	var BX, jA, jB, oZ, o0, o1, o2, cB, dY, o3, o4, o5, cC, o6, o7, o8 int32
	var o9, pa, pb, BY, BZ, B0, jC, jD, pc, pd, pe, pf, pg, ph, bV, cD int32
	var B1, bW, pi, jE, pj, pk, pl, pm, pn, po, pp, pq, jF, pr, ps, pt int32
	var cE, B2, pu, B3, aA, dZ, pv, pw, px, py, pz, B4, B5, B6, B7, r int32
	var B8, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, B9, jG, Ca, d0 int32
	var pL, pM, Cb, Cc, Cd, Ce, Cf, pN, X, pO, Cg, jH, Ch, d1, pP, pQ int32
	var Ci, Cj, Ck, Cl, Cm, pR, bX, Cn, pS, Co, pT, Cp, Cq, cF, Cr, pU int32
	var pV, pW, Cs, Ct, Cu, pX, Cv, pY, Cw, pZ, jI, p0, Cx, p1, Cy, Cz int32
	var p2, p3, CA, CB, CC, p4, CD, p5, p6, CE, CF, p7, p8, CG, CH, p9 int32
	var CI, qa, CJ, qb, CK, CL, CM, qc, CN, CO, CP, CQ, CR, CS, CT, CU int32
	var d2, CV, gf, d3, aN, CW, CX, jJ, jK, qd, qe, qf, qg, cG, qh, d4 int32
	var qi, qj, bY, qk, ql, qm, qn, qo, qp, qq, qr, qs, CY, qt, CZ, qu int32
	var C0, qv, C1, C2, qw, qx, C3, qy, qz, y, jL, C4, qA, C5, C6, C7 int32
	var C8, C9, Da, Db, Dc, Dd, De, Df, gg, Dg, bZ, Dh, Di, jM, Dj, aB int32
	var qB, qC, Dk, qD, Dl, qE, Dm, Dn, qF, qG, Do, Dp, qH, Dq, qI, Dr int32
	var Ds, qJ, jN, Dt, qK, qL, jO, Du, qM, Dv, Dw, Dx, Dy, Dz, DA, DB int32
	var DC, DD, DE, DF, gh, DG, qN, b0, DH, DI, qO, DJ, b1, qP, qQ, DK int32
	var qR, DL, qS, DM, DN, qT, qU, DO, qV, qW, DP, qX, DQ, qY, DR, DS int32
	var C, d5, gi, DT, DU, DV, DW, DX, qZ, q0, DY, gj, q1, b2, q2, DZ int32
	var q3, D0, q4, D1, D2, aO, D3, D4, q5, D5, q6, D6, D7, aP, D8, q7 int32
	var q8, D9, q9, Ea, ra, Eb, Ec, Ed, rb, Ee, Ef, Eg, Eh, Ei, Ej, rc int32
	var Ek, rd, aC, re, rf, rg, rh, El, Em, aY, ri, jP, rj, rk, rl, En int32
	var d6, jQ, U, Eo, rm, Ep, rn, Eq, Er, ro, rp, Es, rq, rr, rs, Et int32
	var jR, Eu, d7, rt, ru, Ev, Ew, Ex, Ey, Ez, rv, Y, jS, EA, rw, EB int32
	var EC, ED, EE, EF, EG, EH, EI, EJ, EK, EL, gk, EM, b3, EN, EO, gl int32
	var EP, cH, aQ, rx, ry, EQ, ER, jT, jU, rz, rA, rB, rC, rD, b4, cI int32
	var rE, ES, b5, rF, Z, rG, rH, rI, rJ, rK, rL, rM, rN, jV, rO, rP int32
	var rQ, rR, ET, EU, EV, rS, gm, rT, EW, rU, EX, EY, EZ, E0, jW, gn int32
	var E1, rV, rW, rX, rY, n, s, o, t, i, u, v, rZ, E2, jX, E3 int32
	var d8, r0, r1, E4, E5, E6, r2, aR, E7, E8, jY, jZ, r3, r4, r5, r6 int32
	var r7, cJ, r8, b6, E9, b7, r9, j, sa, sb, sc, sd, se, sf, sg, sh int32
	var si, aD, Fa, sj, sk, sl, sm, Fb, j0, Fc, d9, sn, so, Fd, Fe, Ff int32
	var sp, aE, Fg, sq, Fh, sr, Fi, Fj, cK, ea, Fk, Fl, j1, j2, ss, st int32
	var su, sv, sw, cL, sx, eb, sy, E, sz, sA, sB, sC, sD, sE, Fm, sF int32
	var Fn, sG, Fo, Fp, sH, sI, sJ, b8, Fq, sK, Fr, sL, Fs, Ft, sM, sN int32
	var sO, sP, Fu, sQ, Fv, sR, Fw, Fx, Fy, Fz, sS, j3, FA, FB, aS, FC int32
	var sT, FD, sU, FE, FF, b9, aF, FG, FH, j4, j5, sV, sW, sX, sY, sZ int32
	var s0, cM, gp, FI, ca, s1, s2, s3, s4, s5, s6, s7, s8, j6, s9, ta int32
	var tb, gq, ec, tc, gr, td, FJ, te, tf, ed, FK, FL, tg, th, ti, tj int32
	var cb, tk, FM, ee, FN, FO, FP, FQ, FR, aa, tl, tm, FS, FT, j7, ef int32
	var gs, tn, j8, to, tp, j9, FU, FV, p, tq, tr, q, ka, ts, FW, FX int32
	var FY, tt, tu, FZ, F0, F1, F2, F3, F4, F5, tv, tw, tx, ty, F6, F7 int32
	var F8, F9, aG, kb, Ga, eg, Gb, Gc, Gd, tz, Ge, Gf, ab, tA, tB, Gg int32
	var Gh, Gi, Gj, tC, tD, tE, tF, tG, Gk, Gl, aZ, Gm, tH, Gn, tI, Go int32
	var Gp, eh, tJ, tK, aH, kc, Gq, ei, Gr, Gs, Gt, tL, Gu, Gv, ac, tM int32
	var tN, Gw, Gx, Gy, Gz, tO, tP, tQ, tR, tS, GA, GB, F, GC, tT, GD int32
	var tU, GE, GF, ej, tV, tW, GG, tX, GH, tY, GI, GJ, ek, cN, tZ, t0 int32
	var kd, ke, x, GK, GL, a0, GM, t1, GN, t2, GO, GP, cO, t3, t4, t5 int32
	var t6, kf, A, t7, GQ, GR, t8, t9, gt, ua, kg, kh, GS, ub, uc, K int32
	var ki, ud, aT, aU, GT, GU, ue, GV, kj, uf, kk, ug, uh, kl, km, ui int32
	var uj, GW, GX, GY, uk, ul, um, GZ, G3, a1, G4, un, G6, uo, G7, G8 int32
	var cP, cQ, up, uq, ur, us, G9, Ha, ut, uu, Hb, Hc, Hd, cR, uv, uw int32
	var ux, He, Hf, gu, uy, uz, cc, uA, Hg, Hh, Hi, uB, uC, uD, uE, uF int32
	var L, gv, uG, uH, Hj, uI, Hk, uJ, Hl, Hm, cd, kn, uK, uL, uM, uN int32
	var Hn, uO, Ho, uP, Hp, Hq, aV, uQ, Hr, uR, Hs, uS, Ht, Hu, a2, uT int32
	var uU, Hv, ko, Hw, Hx, uV, uW, cS, Hy, Hz, aI, cT, HA, HB, cU, uX int32
	var uY, HC, HD, kp, kq, uZ, u0, u1, u2, cV, u3, u4, gw, u5, u6, ce int32
	var u7, el, u8, u9, va, vb, vc, vd, kr, ve, vf, vg, vh, vi, vj, vk int32
	var vl, vm, vn, vo, vp, gx, vq, vr, vs, vt, vu, vv, vw, vx, vy, cf int32
	var cg, ch, ci, cj, vz, vA, vB, ks, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, aJ, vC, vD, vE, em, vF, vG, vH int32
	var vI, vJ, vK, vL, vM, vN, ck, cl, vO, a3, vP, vQ, vR, vS, gy, gz int32
	var gA, gB, gC, vT, vU, vV, vW, vX, vY, kt, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, gD, gE, kJ, en, eo, kK, ep int32
	var vZ, v0, kL, v1, v2, v3, gF, v4, v5, v6, v7, gG, v8, v9, wa, wb int32
	var wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, kM, eq, er, es, et int32
	var eu, wn, wo, wp, wq, wr, ws, gH, wt, wu, wv, ww, wx, wy, wz, wA int32
	var wB, wC, kN, kO, kP, gI, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM int32
	var wN, wO, wP, wQ, wR, wS, wT, gJ, gK, gL, gM, gN, wU, wV, wW, wX int32
	var wY, wZ, w0, w1, w2, w3, w4, kQ, w5, w6, w7, w8, w9, xa, xb, xc int32
	var xd, xe, xf, xg, xh, xi, xj, xk, xl, kR, xm, xn, xo, xp, xq, xr int32
	var kS, xs, xt, xu, xv, xw, xx, xy, kT, xz, xA, xB, xC, dc, dd, de int32
	var df, dg, kU, xD, xE, gO, gP, gQ, gR, gS, gT, gU, gV, xF, xG, xH int32
	var xI, xJ, xK, xL, xM, xN, kV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, kW, kX, kY, kZ, k0, k1 int32
	var k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, xO, xP, xQ int32
	var xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6 int32
	var x7, x8, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls int32
	var lt, lu, lv, lw, lx, ly, lz, lA, hv, hw, hx, hy, hz, hA, hB, hC int32
	var hD, dh, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var hS, x9, ya, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, yb, yc, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, cm, cn, co, yd, ye, yf, yg int32
	var yh, yi, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, yj, yk, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, id, ie, ig, ih, ii int32
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, yl, ym int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, yn, yo, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, yp, yq, yr, ys, yt, yu, yv, yw int32
	var yx, yy, yz, yA, yB, yC, yD, yE, yF, iP, iQ, iR, aW, yG, yH, yI int32
	var V, R, yJ, yK, N, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, yL, yM, lB, lC, lD, lE, lF, lG, iS, lH int32
	var lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, HE, iT, iU, iV, iW, iX int32
	var iY, lS, lT, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, yN, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3 int32
	var y4, y5, y6, y7, y8, y9, za, zb, zc, zd, ze, zf, zg, zh, dz, dA int32
	var zi, zj, HF, HG, zk, zl, zm int64
	var HH float64
	_, _, _, _, _, _, _, _, _ = zt, zE, zS, z6, CS, FK, FV, Ge, Gu
	zn = m.G0
	b = zn - 48
	m.G0 = b
	zo = m.G12
	if l0 == zo {
		goto aE
	}
	zp = m.G11
	if l0 == zp {
		goto aE
	}
	zq = m.G5
	if l0 != zq {
		goto dm
	}
aE:
	zr = m.G12
	lW = base.B2i32(l0 == zr)
dn:
	if lW != 0 {
		goto do
	}
	lX = m.G5
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < lY {
		dz = b
		dA = lX
		goto h
	}
	lZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(lZ))) = lY + 1
	dz = b
	dA = lZ
h:
	m.G0 = dz + 48
	return dA
i:
	if bz == 0 {
		goto C
	}
	yO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < yO {
		goto C
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = yP
	if yP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
C:
	if bA == 0 {
		goto D
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < yQ {
		goto D
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = yR
	if yR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
D:
	if bs == 0 {
		goto E
	}
	yS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < yS {
		goto E
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = yT
	if yT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
E:
	if bt == 0 {
		goto F
	}
	yU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < yU {
		goto F
	}
	yV = yU + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = yV
	if yV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	if bF == 0 {
		goto G
	}
	yW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < yW {
		goto G
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = yX
	if yX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
G:
	if bG == 0 {
		goto H
	}
	yY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < yY {
		goto H
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = yZ
	if yZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
H:
	if bH == 0 {
		goto I
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < y0 {
		goto I
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = y1
	if y1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
I:
	if bB == 0 {
		goto J
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < y2 {
		goto J
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = y3
	if y3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
J:
	if bC == 0 {
		goto K
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < y4 {
		goto K
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = y5
	if y5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
K:
	if bD == 0 {
		goto L
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < y6 {
		goto L
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = y7
	if y7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
L:
	if bu == 0 {
		goto M
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < y8 {
		goto M
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = y9
	if y9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
M:
	if bE == 0 {
		goto N
	}
	za = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < za {
		goto N
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = zb
	if zb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
N:
	if bI == 0 {
		goto O
	}
	zc = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < zc {
		goto O
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = zd
	if zd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
O:
	if by == 0 {
		goto P
	}
	ze = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ze {
		goto P
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = zf
	if zf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
P:
	if bx == 0 {
		dz = bv
		dA = bw
		goto h
	}
	zg = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < zg {
		dz = bv
		dA = bw
		goto h
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = zh
	if zh != 0 {
		dz = bv
		dA = bw
		goto h
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	dz = bv
	dA = bw
	goto h
aF:
	if 1073741823 < lS {
		bs = iT
		bt = iU
		bu = iV
		bv = iW
		bw = iX
		bx = iY
		by = iZ
		bz = i0
		bA = i1
		bB = i2
		bC = i3
		bD = i4
		bE = i5
		bF = i6
		bG = i7
		bH = i8
		bI = i9
		goto i
	}
	yN = lS + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = yN
	if yN != 0 {
		bs = iT
		bt = iU
		bu = iV
		bv = iW
		bw = iX
		bx = iY
		by = iZ
		bz = i0
		bA = i1
		bB = i2
		bC = i3
		bD = i4
		bE = i5
		bF = i6
		bG = i7
		bH = i8
		bI = i9
		goto i
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
	bs = iT
	bt = iU
	bu = iV
	bv = iW
	bw = iX
	bx = iY
	by = iZ
	bz = i0
	bA = i1
	bB = i2
	bC = i3
	bD = i4
	bE = i5
	bF = i6
	bG = i7
	bH = i8
	bI = i9
	goto i
aG:
	if iS == 0 {
		bs = lB
		bt = lC
		bu = lD
		bv = lE
		bw = lF
		bx = lG
		by = lH
		bz = lI
		bA = lJ
		bB = lK
		bC = lL
		bD = lM
		bE = lN
		bF = lO
		bG = lP
		bH = lQ
		bI = lR
		goto i
	}
	HE = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = lB
	iU = lC
	iV = lD
	iW = lE
	iX = lF
	iY = lG
	lS = HE
	lT = iS
	iZ = lH
	i0 = lI
	i1 = lJ
	i2 = lK
	i3 = lL
	i4 = lM
	i5 = lN
	i6 = lO
	i7 = lP
	i8 = lQ
	i9 = lR
	goto aF
f:
	yL = m.G1
	Fn1806(m, yL+62721, dn, yL+2056)
	a = m.M
	yM = 0
	lB = di
	lC = dj
	lD = dk
	lE = dl
	lF = yM
	lG = dm
	iS = do
	lH = yM
	lI = dp
	lJ = dq
	lK = dr
	lL = ds
	lM = dt
	lN = du
	lO = dv
	lP = dw
	lQ = dx
	lR = dy
	goto aG
aH:
	N = 0
	di = N
	dj = N
	dk = N
	dl = b
	dm = yJ
	dn = yK
	do = N
	dp = N
	dq = N
	dr = N
	ds = N
	dt = N
	du = N
	dv = N
	dw = N
	dx = N
	dy = N
	goto f
dm:
	lU = 0
	lV = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if lU <= lV {
		lW = lV
		goto dn
	}
	yJ = lU
	yK = 1493
	goto aH
do:
	f5 = 0
	e = Fn2111(m, l0, f5, f5)
	a = m.M
	if e == 0 {
		yJ = f5
		yK = 1495
		goto aH
	}
	l3 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[18])))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[19])))
	if l4 < 1 {
		goto aI
	}
	zs = *(*int32)(unsafe.Add(a, uint32(f6)+16))
	if zs != 16 {
		goto aI
	}
	l5 = m.G1
	l6 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[19]))) = l6
	dB = *(*int32)(unsafe.Add(a, uint32(l5+826084+l6<<2)+uint32(_consts[20])))
	zi = 0
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = zi
	*(*int64)(unsafe.Add(a, uint32(dB))) = zi
	zt = m.Env.PyObject_Init(m, dB, f6)
	a = m.M
	m.Env.PyObject_GC_Track(m, dB)
	a = m.M
	bJ = dB
dp:
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = l0
	mb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mb {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mb + 1
dq:
	zv = m.G2
	dC = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[21])))
	zx = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[22])))
	zy = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[23])))
	zz = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[24])))
	zA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[25])))
	au = Fn2089(m, zw, zv+940, zx, bJ, zy, zz, zA)
	a = m.M
	if au == 0 {
		dD = bJ
		goto Q
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < mc {
		goto aJ
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = md
	if md != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aJ:
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(au)+60)))
	zC = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+60)) = uint8(zC)
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ja
	if zB == ja {
		goto dr
	}
	Fn1823(m, au)
	a = m.M
	mi = 1497
	mj = ja
	mk = 0
ds:
	S = 0
	kt = S
	ku = S
	kv = mi
	kw = S
	kx = au
	ky = mj
	kz = mk
	kA = S
	kB = S
	kC = S
	kD = S
	kE = S
	kF = S
	kG = S
	kH = S
	kI = S
aK:
	gW = kt
	gX = ku
	gY = kv
	gZ = kw
	g0 = kx
	g1 = ky
	g2 = kz
	g3 = kA
	g4 = kB
	g5 = kC
	g6 = kD
	g7 = kE
	g8 = kF
	g9 = kG
	ha = kH
	hb = kI
	hc = 0
R:
	hd = gW
	he = gX
	hf = 0
	hg = gY
	hh = gZ
	hi = g0
	hj = g1
	hk = g2
	hl = g3
	hm = g4
	hn = g5
	ho = g6
	hp = g7
	hq = g8
	hr = g9
	hs = ha
	ht = hb
	hu = hc
S:
	kW = hd
	kX = he
	kY = hf
	kZ = hg
	k0 = hh
	k1 = hi
	k2 = hj
	k3 = hk
	k4 = hl
	k5 = hm
	k6 = hn
	k7 = ho
	k8 = hp
	k9 = hq
	la = hr
	lb = hs
	lc = ht
	ld = 0
	le = hu
aL:
	xO = kW
	xP = kX
	xQ = kY
	xR = kZ
	xS = k0
	xT = k1
	xU = k2
	xV = k3
	xW = k4
	xX = k5
	xY = k6
	xZ = k7
	x0 = k8
	x1 = k9
	x2 = la
	x3 = lb
	x4 = lc
	x5 = 0
	x6 = ld
	x7 = le
dt:
	x8 = 0
	lf = xO
	lg = xP
	lh = x8
	li = xQ
	lj = xR
	lk = xS
	ll = xT
	lm = xU
	ln = xV
	lo = xW
	lp = xX
	lq = xY
	lr = xZ
	ls = x0
	lt = x1
	lu = x2
	lv = x3
	lw = x4
	lx = x8
	ly = x5
	lz = x6
	lA = x7
aM:
	hv = lf
	hw = lg
	hx = b
	hy = lh
	hz = li
	hA = lj
	hB = lk
	hC = e
	hD = 0
	dh = ll
	hE = lm
	hF = ln
	hG = lo
	hH = lp
	hI = lq
	hJ = lr
	hK = ls
	hL = lt
	hM = lu
	hN = lv
	hO = lw
	hP = lx
	hQ = ly
	hR = lz
	hS = lA
T:
	x9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < x9 {
		goto aN
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ya
	if ya != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aN:
	ev = hv
	ew = hw
	ex = hx
	ey = hy
	ez = hA
	eA = hB
	eB = hC
	eC = hD
	eD = hE
	eE = hF
	eF = hG
	eG = hH
	eH = hI
	eI = hJ
	eJ = hK
	eK = hL
	eL = hM
	eM = hN
	eN = hO
	eO = hS
	eP = hP
	eQ = hQ
	eR = hR
	eS = hz
U:
	if eO == 0 {
		eT = ev
		eU = ew
		eV = ex
		eW = ey
		eX = ez
		eY = eA
		eZ = eB
		e0 = eC
		e1 = eD
		e2 = eE
		e3 = eF
		e4 = eG
		e5 = eH
		e6 = eI
		e7 = eJ
		e8 = eK
		e9 = eL
		fa = eM
		fb = eN
		fc = eP
		cm = eQ
		cn = eR
		co = eS
		goto V
	}
	a4 = ev
	a5 = ew
	a6 = ex
	a7 = ey
	a8 = ez
	a9 = eA
	ba = eB
	bb = eC
	bc = eD
	bd = eE
	be = eF
	bf = eG
	bg = eH
	bh = eI
	bi = eJ
	bj = eK
	bk = eL
	bl = eM
	bm = eN
	bn = eO
	bo = eP
	bp = eQ
	bq = eR
	br = eS
j:
	yb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < yb {
		eT = a4
		eU = a5
		eV = a6
		eW = a7
		eX = a8
		eY = a9
		eZ = ba
		e0 = bb
		e1 = bc
		e2 = bd
		e3 = be
		e4 = bf
		e5 = bg
		e6 = bh
		e7 = bi
		e8 = bj
		e9 = bk
		fa = bl
		fb = bm
		fc = bo
		cm = bp
		cn = bq
		co = br
		goto V
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = yc
	if yc != 0 {
		eT = a4
		eU = a5
		eV = a6
		eW = a7
		eX = a8
		eY = a9
		eZ = ba
		e0 = bb
		e1 = bc
		e2 = bd
		e3 = be
		e4 = bf
		e5 = bg
		e6 = bh
		e7 = bi
		e8 = bj
		e9 = bk
		fa = bl
		fb = bm
		fc = bo
		cm = bp
		cn = bq
		co = br
		goto V
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	eT = a4
	eU = a5
	eV = a6
	eW = a7
	eX = a8
	eY = a9
	eZ = ba
	e0 = bb
	e1 = bc
	e2 = bd
	e3 = be
	e4 = bf
	e5 = bg
	e6 = bh
	e7 = bi
	e8 = bj
	e9 = bk
	fa = bl
	fb = bm
	fc = bo
	cm = bp
	cn = bq
	co = br
V:
	if co == 0 {
		goto W
	}
	yd = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < yd {
		goto W
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ye
	if ye != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
W:
	if cn == 0 {
		goto X
	}
	yf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < yf {
		goto X
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = yg
	if yg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
X:
	if cm == 0 {
		goto Y
	}
	yh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < yh {
		goto Y
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = yi
	if yi != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
Y:
	if eW == 0 {
		fd = eT
		fe = eU
		ff = eV
		fg = eX
		fh = eY
		fi = eZ
		fj = e0
		fk = e1
		fl = e2
		fm = e3
		fn = e4
		fo = e5
		fp = e6
		fq = e7
		fr = e8
		fs = e9
		ft = fa
		fu = fb
		fv = fc
		goto Z
	}
	hT = eT
	hU = eU
	hV = eV
	hW = eW
	hX = eX
	hY = eY
	hZ = eZ
	h0 = e0
	h1 = e1
	h2 = e2
	h3 = e3
	h4 = e4
	h5 = e5
	h6 = e6
	h7 = e7
	h8 = e8
	h9 = e9
	ia = fa
	ib = fb
	ic = fc
du:
	yj = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < yj {
		fd = hT
		fe = hU
		ff = hV
		fg = hX
		fh = hY
		fi = hZ
		fj = h0
		fk = h1
		fl = h2
		fm = h3
		fn = h4
		fo = h5
		fp = h6
		fq = h7
		fr = h8
		fs = h9
		ft = ia
		fu = ib
		fv = ic
		goto Z
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = yk
	if yk != 0 {
		fd = hT
		fe = hU
		ff = hV
		fg = hX
		fh = hY
		fi = hZ
		fj = h0
		fk = h1
		fl = h2
		fm = h3
		fn = h4
		fo = h5
		fp = h6
		fq = h7
		fr = h8
		fs = h9
		ft = ia
		fu = ib
		fv = ic
		goto Z
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	fd = hT
	fe = hU
	ff = hV
	fg = hX
	fh = hY
	fi = hZ
	fj = h0
	fk = h1
	fl = h2
	fm = h3
	fn = h4
	fo = h5
	fp = h6
	fq = h7
	fr = h8
	fs = h9
	ft = ia
	fu = ib
	fv = ic
Z:
	if fv == 0 {
		fw = fd
		fx = fe
		fy = ff
		fz = fg
		fA = fh
		fB = fi
		fC = fj
		fD = fk
		fE = fl
		fF = fm
		fG = fn
		fH = fo
		fI = fp
		fJ = fq
		fK = fr
		fL = fs
		fM = ft
		fN = fu
		goto aa
	}
	id = fd
	ie = fe
	ig = ff
	ih = fg
	ii = fh
	ij = fi
	ik = fj
	il = fk
	im = fl
	in = fm
	io = fn
	ip = fo
	iq = fp
	ir = fq
	is = fr
	it = fs
	iu = ft
	iv = fu
	iw = fv
dv:
	yl = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < yl {
		fw = id
		fx = ie
		fy = ig
		fz = ih
		fA = ii
		fB = ij
		fC = ik
		fD = il
		fE = im
		fF = in
		fG = io
		fH = ip
		fI = iq
		fJ = ir
		fK = is
		fL = it
		fM = iu
		fN = iv
		goto aa
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = ym
	if ym != 0 {
		fw = id
		fx = ie
		fy = ig
		fz = ih
		fA = ii
		fB = ij
		fC = ik
		fD = il
		fE = im
		fF = in
		fG = io
		fH = ip
		fI = iq
		fJ = ir
		fK = is
		fL = it
		fM = iu
		fN = iv
		goto aa
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
	fw = id
	fx = ie
	fy = ig
	fz = ih
	fA = ii
	fB = ij
	fC = ik
	fD = il
	fE = im
	fF = in
	fG = io
	fH = ip
	fI = iq
	fJ = ir
	fK = is
	fL = it
	fM = iu
	fN = iv
aa:
	if fC == 0 {
		fO = fw
		fP = fx
		fQ = fy
		fR = fz
		fS = fA
		fT = fB
		fU = fD
		fV = fE
		fW = fF
		fX = fG
		fY = fH
		fZ = fI
		f0 = fJ
		f1 = fK
		f2 = fL
		f3 = fM
		f4 = fN
		goto q
	}
	ix = fw
	iy = fx
	iz = fy
	iA = fz
	iB = fA
	iC = fB
	iD = fC
	iE = fD
	iF = fE
	iG = fF
	iH = fG
	iI = fH
	iJ = fI
	iK = fJ
	iL = fK
	iM = fL
	iN = fM
	iO = fN
dw:
	yn = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < yn {
		fO = ix
		fP = iy
		fQ = iz
		fR = iA
		fS = iB
		fT = iC
		fU = iE
		fV = iF
		fW = iG
		fX = iH
		fY = iI
		fZ = iJ
		f0 = iK
		f1 = iL
		f2 = iM
		f3 = iN
		f4 = iO
		goto q
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = yo
	if yo != 0 {
		fO = ix
		fP = iy
		fQ = iz
		fR = iA
		fS = iB
		fT = iC
		fU = iE
		fV = iF
		fW = iG
		fX = iH
		fY = iI
		fZ = iJ
		f0 = iK
		f1 = iL
		f2 = iM
		f3 = iN
		f4 = iO
		goto q
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
	fO = ix
	fP = iy
	fQ = iz
	fR = iA
	fS = iB
	fT = iC
	fU = iE
	fV = iF
	fW = iG
	fX = iH
	fY = iI
	fZ = iJ
	f0 = iK
	f1 = iL
	f2 = iM
	f3 = iN
	f4 = iO
q:
	ad = fO
	ae = fP
	af = fQ
	ag = f4
	ah = fR
	ai = fS
	aj = fT
	ak = fU
	al = fV
	am = fW
	an = fX
	ao = fY
	ap = fZ
	aq = f0
	ar = f1
	as = f2
	at = f3
a:
	yp = ad
	yq = ae
	yr = af
	ys = ag
	yt = ah
	yu = ai
	yv = aj
	yw = ak
	yx = al
	yy = am
	yz = an
	yA = ap
	yB = aq
	yC = ar
	yD = as
	yE = ao
	yF = at
dx:
	di = yy
	dj = yp
	dk = yq
	dl = yr
	dm = ys
	dn = yt
	do = yv
	dp = yw
	dq = yx
	dr = yA
	ds = yB
	dt = yC
	du = yD
	dv = yu
	dw = yz
	dx = yE
	dy = yF
	goto f
ab:
	R = 0
	di = R
	dj = R
	dk = R
	dl = b
	dm = f5
	dn = me
	do = e
	dp = R
	dq = R
	dr = R
	ds = R
	dt = R
	du = R
	dv = R
	dw = R
	dx = R
	dy = R
	goto f
aO:
	V = 0
	di = V
	dj = V
	dk = V
	dl = b
	dm = yH
	dn = yI
	do = e
	dp = d
	dq = V
	dr = V
	ds = V
	dt = V
	du = V
	dv = V
	dw = V
	dx = V
	dy = V
	goto f
aP:
	yH = yG
	yI = 1500
	goto aO
r:
	aW = 0
	di = l0
	dj = iP
	dk = aW
	dl = b
	dm = iQ
	dn = iR
	do = e
	dp = d
	dq = f
	dr = aW
	ds = aW
	dt = aW
	du = aW
	dv = aW
	dw = aW
	dx = aW
	dy = aW
	goto f
aQ:
	kV = 0
	gW = xF
	gX = kV
	gY = xG
	gZ = xH
	g0 = xI
	g1 = d
	g2 = f
	g3 = w
	g4 = xJ
	g5 = xK
	g6 = D
	g7 = xL
	g8 = xM
	g9 = kV
	ha = kV
	hb = H
	hc = xN
	goto R
s:
	xF = gO
	xG = gP
	xH = gQ
	xI = gR
	xJ = gS
	xK = gT
	xL = gU
	xM = 0
	xN = gV
	goto aQ
aR:
	gO = xE
	gP = 1508
	gQ = c
	gR = z
	gS = l
	gT = B
	gU = 0
	gV = k
	goto s
aS:
	gO = xD
	gP = 1509
	gQ = c
	gR = z
	gS = l
	gT = g
	gU = oj
	gV = k
	goto s
g:
	kU = 0
	gW = dc
	gX = kU
	gY = dd
	gZ = c
	g0 = z
	g1 = d
	g2 = f
	g3 = w
	g4 = l
	g5 = g
	g6 = de
	g7 = df
	g8 = dg
	g9 = kU
	ha = kU
	hb = h
	hc = k
	goto R
aT:
	dc = xA
	dd = xB
	de = xC
	df = 0
	dg = cz
	goto g
aU:
	xA = xz
	xB = 1511
	xC = h
	goto aT
aV:
	kT = 0
	hd = xt
	he = kT
	hf = xu
	hg = xv
	hh = c
	hi = z
	hj = d
	hk = f
	hl = w
	hm = l
	hn = g
	ho = xw
	hp = xx
	hq = xy
	hr = kT
	hs = kT
	ht = h
	hu = k
	goto S
aW:
	xt = xs
	xu = J
	xv = 1513
	xw = h
	xx = 0
	xy = cz
	goto aV
aX:
	kS = 0
	kW = xn
	kX = kS
	kY = J
	kZ = xo
	k0 = c
	k1 = z
	k2 = d
	k3 = f
	k4 = w
	k5 = l
	k6 = g
	k7 = h
	k8 = xp
	k9 = xq
	la = kS
	lb = kS
	lc = h
	ld = xr
	le = k
	goto aL
aY:
	xn = xm
	xo = 1514
	xp = 0
	xq = cz
	xr = T
	goto aX
aZ:
	kR = 0
	hv = w5
	hw = w6
	hx = b
	hy = kR
	hz = w7
	hA = w8
	hB = w9
	hC = e
	hD = xa
	dh = xb
	hE = d
	hF = f
	hG = w
	hH = xc
	hI = xd
	hJ = xe
	hK = xf
	hL = xg
	hM = xh
	hN = xi
	hO = xj
	hP = kR
	hQ = kR
	hR = xk
	hS = xl
	goto T
a0:
	kQ = 0
	w5 = wX
	w6 = kQ
	w7 = wY
	w8 = wZ
	w9 = c
	xa = w0
	xb = z
	xc = l
	xd = g
	xe = w1
	xf = w2
	xg = w3
	xh = kQ
	xi = kQ
	xj = h
	xk = w4
	xl = k
	goto aZ
a1:
	wX = wW
	wY = J
	wZ = 1514
	w0 = az
	w1 = h
	w2 = 0
	w3 = cz
	w4 = T
	goto a0
a2:
	wV = 0
	dc = wU
	dd = 1517
	de = r
	df = wV
	dg = wV
	goto g
t:
	xt = gJ
	xu = gK
	xv = gL
	xw = gM
	xx = gN
	xy = 0
	goto aV
a3:
	gJ = wT
	gK = X
	gL = 1518
	gM = r
	gN = 0
	goto t
a4:
	w5 = wD
	w6 = wE
	w7 = wF
	w8 = wG
	w9 = wH
	xa = wI
	xb = wJ
	xc = wK
	xd = wL
	xe = wM
	xf = wN
	xg = wO
	xh = wP
	xi = wQ
	xj = wR
	xk = 0
	xl = wS
	goto aZ
ac:
	gI = 0
	wD = kO
	wE = gI
	wF = X
	wG = kP
	wH = c
	wI = bX
	wJ = z
	wK = l
	wL = g
	wM = r
	wN = 0
	wO = gI
	wP = gI
	wQ = gI
	wR = h
	wS = k
	goto a4
a5:
	kN = 0
	lf = wt
	lg = wu
	lh = wv
	li = ww
	lj = wx
	lk = c
	ll = z
	lm = d
	ln = f
	lo = w
	lp = l
	lq = g
	lr = wy
	ls = wz
	lt = wA
	lu = wB
	lv = wC
	lw = h
	lx = kN
	ly = kN
	lz = kN
	lA = k
	goto aM
a6:
	gH = 0
	wt = wn
	wu = gH
	wv = wo
	ww = gH
	wx = wp
	wy = wq
	wz = wr
	wA = ws
	wB = gH
	wC = gH
	goto a5
k:
	wn = eq
	wo = er
	wp = es
	wq = et
	wr = eu
	ws = 0
	goto a6
ad:
	dc = kM
	dd = d5
	de = y
	df = gi
	dg = 0
	goto g
a7:
	wD = v8
	wE = v9
	wF = 0
	wG = wa
	wH = wb
	wI = wc
	wJ = wd
	wK = we
	wL = wf
	wM = wg
	wN = wh
	wO = wi
	wP = wj
	wQ = wk
	wR = wl
	wS = wm
	goto a4
a8:
	gG = 0
	v8 = v4
	v9 = gG
	wa = v5
	wb = c
	wc = v6
	wd = z
	we = l
	wf = g
	wg = y
	wh = v7
	wi = gG
	wj = gG
	wk = gG
	wl = h
	wm = k
	goto a7
a9:
	gF = 0
	kW = v1
	kX = gF
	kY = gF
	kZ = d5
	k0 = c
	k1 = z
	k2 = d
	k3 = f
	k4 = w
	k5 = l
	k6 = g
	k7 = y
	k8 = v2
	k9 = v3
	la = gF
	lb = gF
	lc = h
	ld = aP
	le = k
	goto aL
ae:
	v1 = kL
	v2 = gi
	v3 = 0
	goto a9
ba:
	v0 = 0
	dc = vZ
	dd = 1526
	de = y
	df = v0
	dg = v0
	goto g
bb:
	ep = 0
	ad = n
	ae = ep
	af = b
	ag = v
	ah = 1528
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = ep
	ar = ep
	as = ep
	at = ep
	goto a
l:
	kK = 0
	ad = n
	ae = kK
	af = b
	ag = v
	ah = en
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = kK
	as = kK
	at = eo
	goto a
af:
	en = 1530
	eo = 0
	goto l
u:
	kJ = 0
	yp = n
	yq = kJ
	yr = b
	ys = v
	yt = gD
	yu = s
	yv = e
	yw = d
	yx = f
	yy = o
	yz = t
	yA = u
	yB = j
	yC = kJ
	yD = kJ
	yE = E
	yF = gE
	goto dx
dy:
	ml = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ml {
		goto bc
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mm
	if mm != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bc:
	zF = m.G5
	zG = m.G11
	zH = m.G12
	mn = base.B2i32(l2 == zH) | (base.B2i32(l2 == zG) | base.B2i32(l2 == zF))
	if mn != 1 {
		goto dz
	}
	zI = m.G12
	mq = base.B2i32(l2 == zI)
dA:
	if mq != 0 {
		goto bd
	}
	zJ = m.G12
	if d == zJ {
		goto be
	}
	zK = m.G11
	if d == zK {
		goto be
	}
	zL = m.G5
	if d != zL {
		goto dB
	}
be:
	zM = m.G12
	mt = base.B2i32(d == zM)
dC:
	if mt != 0 {
		goto bd
	}
	mu = *(*int32)(unsafe.Add(a, uint32(e)))
	if mu <= 1073741823 {
		goto dD
	}
	O = 0
	bs = 0
	bt = O
	bu = O
	bv = b
	bw = e
	bx = O
	by = O
	bz = d
	bA = O
	bB = O
	bC = O
	bD = O
	bE = O
	bF = O
	bG = O
	bH = O
	bI = O
	goto i
dr:
	jb = 0
	zD = m.G5
	zE = Fn1826(m, au, zD, b+16, jb)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(au)+60)) = uint8(jb)
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 0 {
		goto dy
	}
	mi = 1497
	mj = 0
	mk = jb
	goto ds
Q:
	me = 1497
	mf = m.G1
	Fn1806(m, mf+31409, me, mf+2056)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < mg {
		goto ab
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = mh
	if mh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	goto ab
aI:
	zu = *(*int32)(unsafe.Add(a, uint32(f6)+152))
	l7 = m.T0[zu].(func(*base.Module, int32, int32) int32)(m, f6, 0)
	a = m.M
	if l7 != 0 {
		bJ = l7
		goto dp
	}
	l8 = m.G5
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < l9 {
		dD = l8
		goto Q
	}
	ma = m.G5
	*(*int32)(unsafe.Add(a, uint32(ma))) = l9 + 1
	dD = ma
	goto Q
dz:
	mo = 0
	mp = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if mp < mo {
		yG = mo
		goto aP
	}
	mq = mp
	goto dA
bd:
	f7 = 0
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[26])))
	f = m.Env.PyNumber_Add(m, zO, l1)
	a = m.M
	if f != 0 {
		goto dE
	}
	yH = f7
	yI = 1502
	goto aO
dB:
	mr = 0
	ms = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ms < mr {
		yG = mr
		goto aP
	}
	mt = ms
	goto dC
dD:
	mv = mu + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = mv
	I = 0
	iT = I
	iU = I
	iV = I
	iW = b
	iX = e
	iY = I
	lS = mv
	lT = e
	iZ = I
	i0 = d
	i1 = I
	i2 = I
	i3 = I
	i4 = I
	i5 = I
	i6 = I
	i7 = I
	i8 = I
	i9 = I
	goto aF
dE:
	mw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mw {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mw + 1
dF:
	zP = m.G5
	mx = *(*int32)(unsafe.Add(a, uint32(zP)))
	if 1073741823 < mx {
		goto dG
	}
	zQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(zQ))) = mx + 1
dG:
	my = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[27])))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[28])))
	if mz < 1 {
		goto bf
	}
	zR = *(*int32)(unsafe.Add(a, uint32(f8)+16))
	if zR != 16 {
		goto bf
	}
	mA = m.G1
	mB = mz + -1
	*(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[28]))) = mB
	dE = *(*int32)(unsafe.Add(a, uint32(mA+826084+mB<<2)+uint32(_consts[29])))
	zj = 0
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = zj
	*(*int64)(unsafe.Add(a, uint32(dE))) = zj
	zS = m.Env.PyObject_Init(m, dE, f8)
	a = m.M
	m.Env.PyObject_GC_Track(m, dE)
	a = m.M
	bK = dE
dH:
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = l0
	mG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mG {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mG + 1
dI:
	zU = m.G2
	dF = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[21])))
	zW = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[30])))
	zX = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[23])))
	zY = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[24])))
	zZ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[25])))
	av = Fn2089(m, zV, zU+941, zW, bK, zX, zY, zZ)
	a = m.M
	if av == 0 {
		dG = bK
		goto ag
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < mH {
		goto bg
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = mI
	if mI != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bg:
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+60)))
	z1 = 1
	*(*uint8)(unsafe.Add(a, uint32(av)+60)) = uint8(z1)
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jc
	if z0 == jc {
		goto dJ
	}
	Fn1823(m, av)
	a = m.M
	z2 = m.G5
	mN = z2
	mO = jc
dK:
	G = 0
	a4 = mN
	a5 = G
	a6 = b
	a7 = G
	a8 = 1505
	a9 = G
	ba = e
	bb = mO
	bc = d
	bd = f
	be = l0
	bf = G
	bg = G
	bh = G
	bi = G
	bj = G
	bk = G
	bl = G
	bm = G
	bn = av
	bo = G
	bp = G
	bq = G
	br = G
	goto j
dL:
	mP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < mP {
		goto bh
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = mQ
	if mQ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bh:
	z7 = m.G12
	if aw == z7 {
		goto bi
	}
	z8 = m.G11
	if aw == z8 {
		goto bi
	}
	z9 = m.G5
	if aw != z9 {
		goto dM
	}
bi:
	Aa = m.G12
	mT = base.B2i32(aw == Aa)
dN:
	mU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mU {
		goto bj
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mV
	if mV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bj:
	Ac = m.G5
	if mT != 0 {
		goto dO
	}
	dH = 0
	n = Ac
	s = dH
	o = l0
	t = dH
	i = dH
	u = dH
	v = dH
dP:
	rZ = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[2])))
	jX = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[31])))
	E3 = *(*int32)(unsafe.Add(a, uint32(jX)+12))
	d8 = m.Env.X_PyDict_GetItem_KnownHash(m, E2, jX, E3)
	a = m.M
	if d8 == 0 {
		goto dQ
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < r0 {
		aR = d8
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = r0 + 1
	aR = d8
bk:
	E7 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	E8 = m.G21
	if E7 == E8 {
		goto dR
	}
	r7 = b + 16 | 4
	cJ = aR
	r8 = -2147483648
	b6 = 0
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b6
	E9 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[32])))
	if b7 == 0 {
		sh = cJ
		si = b6
		goto dT
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < r9 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = r9 + 1
dU:
	j = m.Env.PyObject_Vectorcall(m, cJ, r7, r8, b7)
	a = m.M
	if b6 == 0 {
		goto ah
	}
	sa = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < sa {
		goto ah
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = sb
	if sb != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ah:
	sc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < sc {
		goto bl
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = sd
	if sd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bl:
	se = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < se {
		goto bm
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = sf
	if sf != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bm:
	if j != 0 {
		goto dV
	}
	sg = 0
	sh = sg
	si = sg
dT:
	aD = 0
	ev = n
	ew = aD
	ex = b
	ey = aD
	ez = 1528
	eA = s
	eB = e
	eC = sh
	eD = d
	eE = f
	eF = o
	eG = t
	eH = i
	eI = u
	eJ = aD
	eK = aD
	eL = aD
	eM = aD
	eN = v
	eO = si
	eP = aD
	eQ = aD
	eR = aD
	eS = aD
	goto U
dJ:
	jd = 0
	mM = m.G5
	z6 = Fn1826(m, av, mM, b+16, jd)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(av)+60)) = uint8(jd)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw != 0 {
		goto dL
	}
	mN = mM
	mO = jd
	goto dK
ag:
	f9 = 1505
	mJ = m.G1
	Fn1806(m, mJ+31409, f9, mJ+2056)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(dG)))
	z3 = m.G5
	if 1073741823 < mK {
		iP = z3
		iQ = f7
		iR = f9
		goto r
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = mL
	z4 = m.G5
	if mL != 0 {
		iP = z4
		iQ = f7
		iR = f9
		goto r
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	z5 = m.G5
	iP = z5
	iQ = f7
	iR = f9
	goto r
bf:
	zT = *(*int32)(unsafe.Add(a, uint32(f8)+152))
	mC = m.T0[zT].(func(*base.Module, int32, int32) int32)(m, f8, 0)
	a = m.M
	if mC != 0 {
		bK = mC
		goto dH
	}
	mD = m.G5
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < mE {
		dG = mD
		goto ag
	}
	mF = m.G5
	*(*int32)(unsafe.Add(a, uint32(mF))) = mE + 1
	dG = mF
	goto ag
bn:
	kt = n
	ku = vT
	kv = vU
	kw = s
	kx = vV
	ky = d
	kz = f
	kA = o
	kB = t
	kC = vW
	kD = u
	kE = j
	kF = vX
	kG = vY
	kH = 0
	kI = v
	goto aK
v:
	vT = gy
	vU = gz
	vV = gA
	vW = gB
	vX = gC
	vY = 0
	goto bn
bo:
	gy = 0
	gz = vP
	gA = vQ
	gB = vR
	gC = vS
	goto v
bp:
	a3 = 0
	a4 = n
	a5 = a3
	a6 = b
	a7 = a3
	a8 = 1538
	a9 = s
	ba = e
	bb = vO
	bc = d
	bd = f
	be = o
	bf = t
	bg = i
	bh = u
	bi = j
	bj = p
	bk = a3
	bl = a3
	bm = v
	bn = q
	bo = a3
	bp = a3
	bq = a3
	br = a3
	goto j
b:
	ad = n
	ae = q
	af = b
	ag = v
	ah = ck
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = 0
	at = cl
	goto a
bq:
	vN = 0
	a4 = n
	a5 = q
	a6 = b
	a7 = vF
	a8 = vG
	a9 = s
	ba = e
	bb = vH
	bc = d
	bd = f
	be = o
	bf = t
	bg = i
	bh = u
	bi = j
	bj = p
	bk = vN
	bl = vN
	bm = v
	bn = vI
	bo = vJ
	bp = vK
	bq = vL
	br = vM
	goto j
br:
	em = 0
	vF = em
	vG = vC
	vH = vD
	vI = vE
	vJ = em
	vK = em
	vL = em
	vM = em
	goto bq
m:
	aJ = 0
	if c2 != 0 {
		hv = cW
		hw = cX
		hx = b
		hy = cY
		hz = aJ
		hA = cZ
		hB = c0
		hC = e
		hD = c1
		dh = c2
		hE = d
		hF = f
		hG = c3
		hH = c4
		hI = c5
		hJ = c6
		hK = c7
		hL = c8
		hM = c9
		hN = aJ
		hO = da
		hP = aJ
		hQ = aJ
		hR = aJ
		hS = db
		goto T
	}
	ev = cW
	ew = cX
	ex = b
	ey = cY
	ez = cZ
	eA = c0
	eB = e
	eC = c1
	eD = d
	eE = f
	eF = c3
	eG = c4
	eH = c5
	eI = c6
	eJ = c7
	eK = c8
	eL = c9
	eM = aJ
	eN = da
	eO = db
	eP = aJ
	eQ = aJ
	eR = aJ
	eS = aJ
	goto U
dM:
	mR = 0
	mS = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	Ab = m.G5
	if mR <= mS {
		mT = mS
		goto dN
	}
	W = 0
	cW = Ab
	cX = W
	cY = W
	cZ = 1505
	c0 = W
	c1 = mR
	c2 = aw
	c3 = l0
	c4 = W
	c5 = W
	c6 = W
	c7 = W
	c8 = W
	c9 = W
	da = W
	db = W
	goto m
dO:
	Ad = m.G5
	mW = 0
	w = m.Env.PyList_New(m, mW)
	a = m.M
	if w == 0 {
		iP = Ad
		iQ = mW
		iR = 1506
		goto r
	}
	mX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mX {
		goto bs
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = mY
	if mY != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bs:
	Ae = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[33])))
	mZ = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < mZ {
		jf = je
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(je))) = mZ + 1
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[33])))
	jf = Ag
dW:
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Ah = m.G30
	if m0 == Ah {
		goto dX
	}
	Ai = m.G31
	if m0 != Ai {
		goto dY
	}
dX:
	m1 = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < m2 {
		jg = m1
		k = l0
		gb = m1
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = m2 + 1
	m3 = 0
	jg = m3
	k = l0
	gb = m3
bt:
	bL = b + 20
	dI = 0
	bM = dI
	bN = jf
	bO = dI
	bP = dI
	bQ = dI
	bR = jg
	bS = dI
	P = bM
	c = bN
	Q = bO
	B = bP
	D = bQ
	aL = bR
	H = bS
ai:
	if gb != 0 {
		goto dZ
	}
	Am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	An = m.G30
	m9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if Am != An {
		goto d0
	}
	if m9 <= aL {
		goto w
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(Ao+aL<<2)))
	na = *(*int32)(unsafe.Add(a, uint32(jh)))
	if na < 1073741824 {
		nc = na
		jj = jh
		goto bu
	}
	jk = jh
bv:
	l = jk
	ge = aL + 1
d1:
	if Q == 0 {
		goto aj
	}
	nM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < nM {
		goto aj
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = nN
	if nN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aj:
	nO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nO {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nO + 1
d2:
	if P == 0 {
		goto ak
	}
	nP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < nP {
		goto ak
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = nQ
	if nQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	nR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AS = m.G34
	AT = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[34])))
	if nR != AS {
		goto d3
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jp&1 == 0 {
		goto d4
	}
	nS = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nS {
		z = cu
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = nS + 1
	z = cu
bw:
	nX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nX {
		goto bx
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nY
	if nY != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bx:
	nZ = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[2])))
	jq = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[35])))
	A5 = *(*int32)(unsafe.Add(a, uint32(jq)+12))
	dQ = m.Env.X_PyDict_GetItem_KnownHash(m, A4, jq, A5)
	a = m.M
	if dQ == 0 {
		goto d5
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < n0 {
		ay = dQ
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = n0 + 1
	ay = dQ
by:
	Bb = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[36])))
	Bc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(Bc)+72))
	if n4 == 0 {
		goto d6
	}
	Bd = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, l, n3)
	a = m.M
	cw = Bd
d7:
	n5 = 1508
	Bf = m.G5
	if cw != 0 {
		goto d8
	}
	bU = 0
	xO = Bf
	xP = bU
	xQ = bU
	xR = n5
	xS = c
	xT = z
	xU = d
	xV = f
	xW = w
	xX = l
	xY = B
	xZ = D
	x0 = bU
	x1 = bU
	x2 = bU
	x3 = bU
	x4 = H
	x5 = ay
	x6 = bU
	x7 = k
	goto dt
dY:
	Aj = m.G5
	ga = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if ga != 0 {
		goto d9
	}
	m4 = 0
	m6 = Aj
	m7 = m4
	m8 = m4
ea:
	aK = 0
	cW = m6
	cX = aK
	cY = m7
	cZ = 1507
	c0 = aK
	c1 = 0
	c2 = jf
	c3 = w
	c4 = aK
	c5 = aK
	c6 = aK
	c7 = aK
	c8 = aK
	c9 = aK
	da = aK
	db = m8
	goto m
d9:
	Ak = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(Ak)+112))
	Al = m.G5
	if m5 != 0 {
		jg = -1
		k = ga
		gb = m5
		goto bt
	}
	m6 = Al
	m7 = 0
	m8 = ga
	goto ea
w:
	nf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nf {
		goto bz
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ng
	if ng != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bz:
	nh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nh {
		goto bA
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ni
	if ni != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bA:
	At = m.G5
	cq = m.Env.PyDict_New(m)
	a = m.M
	if cq != 0 {
		goto eb
	}
	dJ = 0
	di = w
	dj = At
	dk = dJ
	dl = b
	dm = H
	dn = 1527
	do = e
	dp = d
	dq = f
	dr = D
	ds = dJ
	dt = dJ
	du = dJ
	dv = P
	dw = Q
	dx = B
	dy = dJ
	goto f
dZ:
	nd = m.T0[gb].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if nd != 0 {
		l = nd
		ge = aL
		goto d1
	}
	ne = m.Env.PyErr_Occurred(m)
	a = m.M
	if ne == 0 {
		goto w
	}
	Ap = m.G25
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	Ar = m.G5
	As = Fn1841(m, ne, Aq)
	a = m.M
	if As != 0 {
		goto ec
	}
	cp = 0
	cW = Ar
	cX = cp
	cY = cp
	cZ = 1507
	c0 = P
	c1 = cp
	c2 = c
	c3 = w
	c4 = Q
	c5 = B
	c6 = D
	c7 = cp
	c8 = cp
	c9 = cp
	da = H
	db = k
	goto m
bu:
	*(*int32)(unsafe.Add(a, uint32(jj))) = nc + 1
	jk = jj
	goto bv
d0:
	if m9 <= aL {
		goto w
	}
	ji = *(*int32)(unsafe.Add(a, uint32(k+16+aL<<2)))
	nb = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < nb {
		jk = ji
		goto bv
	}
	nc = nb
	jj = ji
	goto bu
ec:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
eb:
	nj = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[2])))
	jl = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[37])))
	Av = *(*int32)(unsafe.Add(a, uint32(jl)+12))
	dK = m.Env.X_PyDict_GetItem_KnownHash(m, Au, jl, Av)
	a = m.M
	if dK == 0 {
		goto ed
	}
	nk = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < nk {
		ax = dK
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = nk + 1
	ax = dK
bB:
	nn = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[2])))
	jm = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[38])))
	AC = *(*int32)(unsafe.Add(a, uint32(jm)+12))
	dL = m.Env.X_PyDict_GetItem_KnownHash(m, AB, jm, AC)
	a = m.M
	if dL == 0 {
		goto ee
	}
	no = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < no {
		cr = dL
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = no + 1
	cr = dL
bC:
	AI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	AJ = m.G21
	if AI == AJ {
		goto ef
	}
	bT = ax
	aX = 0
	gc = -2147483646
	gd = bL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	nv = 0
	cs = Fn1802(m, bT, gd, gc, nv)
	a = m.M
	if aX == nv {
		goto am
	}
	nw = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nw {
		goto am
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nx
	if nx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
am:
	ny = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ny {
		goto bD
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nz
	if nz != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bD:
	nA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nA {
		goto bE
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = nB
	if nB != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bE:
	nC = 1527
	AK = m.G5
	if cs == 0 {
		nK = AK
		nL = nC
		goto bF
	}
	nD = 0
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[39])))
	AN = m.Env.PyDict_SetItem(m, cq, AM, cs)
	a = m.M
	AO = m.G5
	if nD <= AN {
		goto eg
	}
	gO = AO
	gP = nC
	gQ = P
	gR = cq
	gS = Q
	gT = B
	gU = nD
	gV = cs
	goto s
bF:
	dO = 0
	kt = nK
	ku = dO
	kv = nL
	kw = P
	kx = cq
	ky = d
	kz = f
	kA = w
	kB = Q
	kC = B
	kD = D
	kE = dO
	kF = dO
	kG = dO
	kH = dO
	kI = H
	goto aK
bG:
	nK = nJ
	nL = 1527
	goto bF
ed:
	nl = m.Env.PyErr_Occurred(m)
	a = m.M
	if nl == 0 {
		goto eh
	}
	Aw = m.G15
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	Ay = m.G5
	Az = m.Env.PyErr_GivenExceptionMatches(m, nl, Ax)
	a = m.M
	if Az == 0 {
		nJ = Ay
		goto bG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eh:
	AA = m.G5
	nm = Fn1813(m, jl)
	a = m.M
	if nm == 0 {
		nJ = AA
		goto bG
	}
	ax = nm
	goto bB
bH:
	ct = 0
	v8 = nI
	v9 = ct
	wa = 1527
	wb = P
	wc = ax
	wd = cq
	we = Q
	wf = B
	wg = D
	wh = ct
	wi = ct
	wj = ct
	wk = ct
	wl = H
	wm = ct
	goto a7
ee:
	np = m.Env.PyErr_Occurred(m)
	a = m.M
	if np == 0 {
		goto ei
	}
	AD = m.G15
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	AF = m.G5
	AG = m.Env.PyErr_GivenExceptionMatches(m, np, AE)
	a = m.M
	if AG == 0 {
		nI = AF
		goto bH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	AH = m.G5
	nq = Fn1813(m, jm)
	a = m.M
	if nq == 0 {
		nI = AH
		goto bH
	}
	cr = nq
	goto bC
ef:
	dM = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	nr = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nr {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = nr + 1
ej:
	ns = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < ns {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = ns + 1
ek:
	jn = 3
	jo = b + 16
	nt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < nt {
		bT = dM
		aX = dN
		gc = jn
		gd = jo
		goto al
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = nu
	if nu != 0 {
		bT = dM
		aX = dN
		gc = jn
		gd = jo
		goto al
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	bT = dM
	aX = dN
	gc = jn
	gd = jo
	goto al
eg:
	nE = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nE {
		goto bI
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nF
	if nF != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bI:
	AP = m.G5
	nG = *(*int32)(unsafe.Add(a, uint32(AP)))
	if 1073741823 < nG {
		goto bJ
	}
	AQ = m.G5
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(AQ))) = nH
	if nH != 0 {
		goto bJ
	}
	AR = m.G5
	m.Env.X_Py_Dealloc(m, AR)
	a = m.M
bJ:
	n = cq
	s = P
	o = w
	t = Q
	i = B
	u = D
	v = H
	goto dP
n:
	A3 = m.G5
	if cv != 0 {
		z = cv
		goto bw
	}
	dP = 0
	gW = A3
	gX = dP
	gY = 1507
	gZ = c
	g0 = c
	g1 = d
	g2 = f
	g3 = w
	g4 = l
	g5 = B
	g6 = D
	g7 = dP
	g8 = dP
	g9 = dP
	ha = dP
	hb = H
	hc = k
	goto R
el:
	nV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if nT != 0 {
		goto em
	}
	nW = nV
en:
	A2 = m.Env.PyLong_FromLong(m, nW+1)
	a = m.M
	cv = A2
	goto n
d3:
	AZ = m.G33
	if nR != AZ {
		goto eo
	}
	HH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	A0 = m.Env.PyFloat_FromDouble(m, base.F64_add(HH, float64(1)))
	a = m.M
	cv = A0
	goto n
d4:
	nT = jp & 2
	nU = int32(uint32(jp) >> 3)
	if nU == 1 {
		goto el
	}
	if nU != 2 {
		goto ep
	}
	HF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	HG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	zk = HF<<30 | HG
	if nT != 0 {
		goto eq
	}
	zl = zk
er:
	AU = m.Env.PyLong_FromLongLong(m, zl+1)
	a = m.M
	cv = AU
	goto n
ep:
	AV = m.G34
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+48))
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	AY = m.T0[AX].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	cv = AY
	goto n
eq:
	zl = 0 - zk
	goto er
eo:
	A1 = m.Env.PyNumber_Add(m, c, cu)
	a = m.M
	cv = A1
	goto n
em:
	nW = 0 - nV
	goto en
d5:
	n1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n1 == 0 {
		goto es
	}
	A6 = m.G15
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	A8 = m.G5
	A9 = m.Env.PyErr_GivenExceptionMatches(m, n1, A7)
	a = m.M
	if A9 == 0 {
		xE = A8
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
es:
	Ba = m.G5
	n2 = Fn1813(m, jq)
	a = m.M
	if n2 == 0 {
		xE = Ba
		goto aR
	}
	ay = n2
	goto by
d6:
	Be = m.Env.PyObject_GetAttr(m, l, n3)
	a = m.M
	cw = Be
	goto d7
d8:
	Bg = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Bh = m.G21
	if Bg == Bh {
		goto et
	}
	cx = 0
	oa = -2147483647
	ob = bL
	dR = ay
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	oc = 0
	g = Fn1802(m, dR, ob, oa, oc)
	a = m.M
	if cx == oc {
		goto an
	}
	od = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < od {
		goto an
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = oe
	if oe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
an:
	of = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < of {
		goto bK
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = og
	if og != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bK:
	oh = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oh {
		goto bL
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = oi
	if oi != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bL:
	oj = 0
	Bi = m.G5
	if g != 0 {
		goto ev
	}
	gO = Bi
	gP = n5
	gQ = c
	gR = z
	gS = l
	gT = B
	gU = oj
	gV = k
	goto s
et:
	jr = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	js = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	n6 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < n6 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(js))) = n6 + 1
ew:
	n7 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < n7 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = n7 + 1
ex:
	n8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < n8 {
		goto bM
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = n9
	if n9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bM:
	cx = js
	oa = 2
	ob = b + 16
	dR = jr
	goto eu
ev:
	if B == 0 {
		goto ao
	}
	ok = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ok {
		goto ao
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ol
	if ol != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	om = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[2])))
	jt = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[40])))
	Bk = *(*int32)(unsafe.Add(a, uint32(jt)+12))
	dS = m.Env.X_PyDict_GetItem_KnownHash(m, Bj, jt, Bk)
	a = m.M
	if dS == 0 {
		goto ey
	}
	on = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < on {
		aM = dS
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = on + 1
	aM = dS
bN:
	Bq = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Br = m.G21
	if Bq == Br {
		goto ez
	}
	cy = 0
	dT = aM
	ou = -2147483647
	ov = bL
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cy
	ow = 0
	h = Fn1802(m, dT, ov, ou, ow)
	a = m.M
	if cy == ow {
		goto ap
	}
	ox = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ox {
		goto ap
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = oy
	if oy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ap:
	oz = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < oz {
		goto bO
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = oA
	if oA != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bO:
	cz = 0
	Bs = m.G5
	if h != 0 {
		goto eB
	}
	xF = Bs
	xG = 1509
	xH = c
	xI = z
	xJ = l
	xK = g
	xL = 0
	xM = cz
	xN = k
	goto aQ
ey:
	oo = m.Env.PyErr_Occurred(m)
	a = m.M
	if oo == 0 {
		goto eC
	}
	Bl = m.G15
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	Bn = m.G5
	Bo = m.Env.PyErr_GivenExceptionMatches(m, oo, Bm)
	a = m.M
	if Bo == 0 {
		xD = Bn
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	Bp = m.G5
	op = Fn1813(m, jt)
	a = m.M
	if op == 0 {
		xD = Bp
		goto aS
	}
	aM = op
	goto bN
ez:
	ju = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	oq = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < oq {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = oq + 1
eD:
	or = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < or {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = or + 1
eE:
	os = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < os {
		goto bP
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ot
	if ot != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bP:
	cy = jv
	dT = ju
	ou = 2
	ov = b + 16
	goto eA
eB:
	oB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < oB {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = oB + 1
eF:
	if H == 0 {
		goto aq
	}
	oC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < oC {
		goto aq
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = oD
	if oD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	oE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < oE {
		goto bQ
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = oF
	if oF != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bQ:
	Bt = m.G5
	if h == Bt {
		y = D
		goto x
	}
	oG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < oG {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = oG + 1
eG:
	if D == 0 {
		goto ar
	}
	oH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oH {
		goto ar
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = oI
	if oI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ar:
	oJ = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[2])))
	jw = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[41])))
	Bv = *(*int32)(unsafe.Add(a, uint32(jw)+12))
	dU = m.Env.X_PyDict_GetItem_KnownHash(m, Bu, jw, Bv)
	a = m.M
	if dU == 0 {
		goto eH
	}
	oK = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < oK {
		J = dU
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = oK + 1
	J = dU
bR:
	oN = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[2])))
	jx = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[42])))
	BC = *(*int32)(unsafe.Add(a, uint32(jx)+12))
	dV = m.Env.X_PyDict_GetItem_KnownHash(m, BB, jx, BC)
	a = m.M
	if dV == 0 {
		goto eI
	}
	oO = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oO {
		T = dV
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = oO + 1
	T = dV
bS:
	oR = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[2])))
	jy = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[37])))
	BJ = *(*int32)(unsafe.Add(a, uint32(jy)+12))
	dW = m.Env.X_PyDict_GetItem_KnownHash(m, BI, jy, BJ)
	a = m.M
	if dW == 0 {
		goto eJ
	}
	oS = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < oS {
		az = dW
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = oS + 1
	az = dW
bT:
	oV = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[2])))
	jz = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[43])))
	BQ = *(*int32)(unsafe.Add(a, uint32(jz)+12))
	dX = m.Env.X_PyDict_GetItem_KnownHash(m, BP, jz, BQ)
	a = m.M
	if dX == 0 {
		goto eK
	}
	oW = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oW {
		cA = dX
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = oW + 1
	cA = dX
bU:
	BW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	BX = m.G21
	if BW == BX {
		goto eL
	}
	cB = 0
	dY = az
	o3 = bL
	o4 = -2147483646
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	o5 = 0
	cC = Fn1802(m, dY, o3, o4, o5)
	a = m.M
	if cB == o5 {
		goto as
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < o6 {
		goto as
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = o7
	if o7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
as:
	o8 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < o8 {
		goto bV
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = o9
	if o9 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bV:
	pa = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < pa {
		goto bW
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = pb
	if pb != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bW:
	BY = m.G5
	if cC != 0 {
		goto eN
	}
	pA = BY
	pB = 1514
	pC = T
eO:
	pD = 0
	xn = pA
	xo = pB
	xp = pD
	xq = pD
	xr = pC
	goto aX
x:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C4 = m.G20
	if jL != C4 {
		goto eP
	}
	qA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qA {
		bZ = c
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = qA + 1
	bZ = c
bX:
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[44])))
	jM = 1523
	Dj = m.G5
	aB = m.Env.PyUnicode_Concat(m, Di, bZ)
	a = m.M
	if aB != 0 {
		goto eQ
	}
	wn = Dj
	wo = bZ
	wp = jM
	wq = y
	wr = 0
	ws = cz
	goto a6
eH:
	oL = m.Env.PyErr_Occurred(m)
	a = m.M
	if oL == 0 {
		goto eR
	}
	Bw = m.G15
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	By = m.G5
	Bz = m.Env.PyErr_GivenExceptionMatches(m, oL, Bx)
	a = m.M
	if Bz == 0 {
		xz = By
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	BA = m.G5
	oM = Fn1813(m, jw)
	a = m.M
	if oM == 0 {
		xz = BA
		goto aU
	}
	J = oM
	goto bR
eI:
	oP = m.Env.PyErr_Occurred(m)
	a = m.M
	if oP == 0 {
		goto eS
	}
	BD = m.G15
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	BF = m.G5
	BG = m.Env.PyErr_GivenExceptionMatches(m, oP, BE)
	a = m.M
	if BG == 0 {
		xs = BF
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eS:
	BH = m.G5
	oQ = Fn1813(m, jx)
	a = m.M
	if oQ == 0 {
		xs = BH
		goto aW
	}
	T = oQ
	goto bS
eJ:
	oT = m.Env.PyErr_Occurred(m)
	a = m.M
	if oT == 0 {
		goto eT
	}
	BK = m.G15
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	BM = m.G5
	BN = m.Env.PyErr_GivenExceptionMatches(m, oT, BL)
	a = m.M
	if BN == 0 {
		xm = BM
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	BO = m.G5
	oU = Fn1813(m, jy)
	a = m.M
	if oU == 0 {
		xm = BO
		goto aY
	}
	az = oU
	goto bT
eK:
	oX = m.Env.PyErr_Occurred(m)
	a = m.M
	if oX == 0 {
		goto eU
	}
	BR = m.G15
	BS = *(*int32)(unsafe.Add(a, uint32(BR)))
	BT = m.G5
	BU = m.Env.PyErr_GivenExceptionMatches(m, oX, BS)
	a = m.M
	if BU == 0 {
		wW = BT
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eU:
	BV = m.G5
	oY = Fn1813(m, jz)
	a = m.M
	if oY == 0 {
		wW = BV
		goto a1
	}
	cA = oY
	goto bU
eL:
	jA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(az)+12))
	oZ = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < oZ {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = oZ + 1
eV:
	o0 = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < o0 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(jA))) = o0 + 1
eW:
	o1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < o1 {
		goto bY
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = o2
	if o2 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bY:
	cB = jB
	dY = jA
	o3 = b + 16
	o4 = 3
	goto eM
eX:
	pE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pE {
		goto bZ
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pF
	if pF != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bZ:
	pG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < pG {
		goto b0
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = pH
	if pH != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b0:
	pI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pI {
		goto b1
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = pJ
	if pJ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b1:
	pK = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[2])))
	jG = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[45])))
	Ca = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	d0 = m.Env.X_PyDict_GetItem_KnownHash(m, B9, jG, Ca)
	a = m.M
	if d0 == 0 {
		goto eY
	}
	pL = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pL {
		X = d0
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = pL + 1
	X = d0
b2:
	pO = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[2])))
	jH = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[46])))
	Ch = *(*int32)(unsafe.Add(a, uint32(jH)+12))
	d1 = m.Env.X_PyDict_GetItem_KnownHash(m, Cg, jH, Ch)
	a = m.M
	if d1 == 0 {
		goto eZ
	}
	pP = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < pP {
		bX = d1
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = pP + 1
	bX = d1
b3:
	Cn = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[47])))
	Co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(Co)+72))
	if pT == 0 {
		goto e0
	}
	Cp = m.T0[pT].(func(*base.Module, int32, int32) int32)(m, g, pS)
	a = m.M
	cF = Cp
e1:
	Cr = m.G5
	if cF != 0 {
		goto e2
	}
	kO = Cr
	kP = 1520
	goto ac
eN:
	BZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	B0 = m.G21
	if BZ == B0 {
		goto e3
	}
	pg = -2147483648
	ph = bL
	bV = 0
	cD = T
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV
	B1 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[48])))
	if bW == 0 {
		pr = cC
		ps = bV
		pt = cD
		goto e5
	}
	pi = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pi {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = pi + 1
e6:
	jE = m.Env.PyObject_Vectorcall(m, cD, ph, pg, bW)
	a = m.M
	if bV == 0 {
		goto at
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < pj {
		goto at
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = pk
	if pk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
at:
	pl = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < pl {
		goto b4
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = pm
	if pm != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
b4:
	pn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pn {
		goto b5
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = po
	if po != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
b5:
	pp = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < pp {
		goto b6
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = pq
	if pq != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
b6:
	if jE != 0 {
		goto e7
	}
	jF = 0
	pr = jF
	ps = jF
	pt = jF
e5:
	cE = 0
	B2 = m.G5
	lf = B2
	lg = cE
	lh = cE
	li = J
	lj = 1513
	lk = c
	ll = z
	lm = d
	ln = f
	lo = w
	lp = l
	lq = g
	lr = h
	ls = cE
	lt = cE
	lu = cE
	lv = cE
	lw = h
	lx = pr
	ly = ps
	lz = pt
	lA = k
	goto aM
e3:
	jC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	pc = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < pc {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(jD))) = pc + 1
e8:
	pd = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < pd {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(jC))) = pd + 1
e9:
	pe = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < pe {
		goto b7
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = pf
	if pf != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b7:
	pg = 1
	ph = b + 16
	bV = jD
	cD = jC
	goto e4
e7:
	pu = 1511
	B3 = m.G5
	aA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aA == 0 {
		dZ = 0
		wt = B3
		wu = dZ
		wv = jE
		ww = J
		wx = pu
		wy = h
		wz = dZ
		wA = dZ
		wB = dZ
		wC = dZ
		goto a5
	}
	pv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pv {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = pv + 1
fa:
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = jE
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = h
	pw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	px = *(*int32)(unsafe.Add(a, uint32(pw)+52))
	py = *(*int32)(unsafe.Add(a, uint32(pw)+56))
	if py == 0 {
		goto b8
	}
	pz = *(*int32)(unsafe.Add(a, uint32(py)+4))
	if pz == 0 {
		goto b8
	}
	B4 = m.T0[pz].(func(*base.Module, int32, int32) int32)(m, J, aA)
	a = m.M
	r = B4
b9:
	B8 = m.G5
	if r != 0 {
		goto eX
	}
	pA = B8
	pB = pu
	pC = aA
	goto eO
b8:
	if px == 0 {
		goto fb
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(px)+12))
	if B5 != 0 {
		B6 = Fn2119(m, J, aA)
		a = m.M
		r = B6
		goto b9
	}
fb:
	B7 = Fn2120(m, J, aA)
	a = m.M
	r = B7
	goto b9
eY:
	pM = m.Env.PyErr_Occurred(m)
	a = m.M
	if pM == 0 {
		goto fc
	}
	Cb = m.G15
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)))
	Cd = m.G5
	Ce = m.Env.PyErr_GivenExceptionMatches(m, pM, Cc)
	a = m.M
	if Ce == 0 {
		wU = Cd
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fc:
	Cf = m.G5
	pN = Fn1813(m, jG)
	a = m.M
	if pN == 0 {
		wU = Cf
		goto a2
	}
	X = pN
	goto b2
eZ:
	pQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pQ == 0 {
		goto fd
	}
	Ci = m.G15
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)))
	Ck = m.G5
	Cl = m.Env.PyErr_GivenExceptionMatches(m, pQ, Cj)
	a = m.M
	if Cl == 0 {
		wT = Ck
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fd:
	Cm = m.G5
	pR = Fn1813(m, jH)
	a = m.M
	if pR == 0 {
		wT = Cm
		goto a3
	}
	bX = pR
	goto b3
e0:
	Cq = m.Env.PyObject_GetAttr(m, g, pS)
	a = m.M
	cF = Cq
	goto e1
e2:
	pU = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < pU {
		goto ca
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = pV
	if pV != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
ca:
	if cF != h {
		goto fe
	}
	pW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= pW {
		aN = r
		goto o
	}
	gf = pW
	d3 = r
au:
	*(*int32)(unsafe.Add(a, uint32(d3))) = gf + 1
	aN = d3
o:
	CW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	CX = m.G21
	if CW == CX {
		goto ff
	}
	cG = 0
	qh = -2147483646
	d4 = X
	qi = bL
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cG
	qj = 0
	bY = Fn1802(m, d4, qi, qh, qj)
	a = m.M
	if cG == qj {
		goto av
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < qk {
		goto av
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = ql
	if ql != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
av:
	qm = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < qm {
		goto cb
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = qn
	if qn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cb:
	qo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qo {
		goto cc
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qp
	if qp != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cc:
	qq = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < qq {
		goto cd
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = qr
	if qr != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
cd:
	qs = 1517
	CY = m.G5
	if bY != 0 {
		goto fh
	}
	qt = 0
	dc = CY
	dd = qs
	de = r
	df = qt
	dg = qt
	goto g
fe:
	Cs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Ct = m.G34
	if Cs != Ct {
		goto fi
	}
	Cu = m.G5
	pX = *(*int32)(unsafe.Add(a, uint32(Cu)+4))
	Cv = m.G34
	if pX != Cv {
		goto aw
	}
	pY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 15 < uint32(pY) {
		goto fj
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	pZ = Cw * (1 - pY&3)
	if pZ != 0 {
		goto fk
	}
	jI = m.G5
	p0 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if p0 < 1073741824 {
		gf = p0
		d3 = jI
		goto au
	}
	aN = jI
	goto o
y:
	CV = m.G5
	if d2 != 0 {
		aN = d2
		goto o
	}
	kO = CV
	kP = 1521
	goto ac
fi:
	CT = m.G5
	CU = m.Env.PyNumber_Or(m, r, CT)
	a = m.M
	d2 = CU
	goto y
aw:
	p7 = *(*int32)(unsafe.Add(a, uint32(pX)+48))
	if p7 == 0 {
		goto z
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+60))
	if p8 == 0 {
		goto z
	}
	CG = m.G38
	CH = m.G5
	p9 = m.T0[p8].(func(*base.Module, int32, int32) int32)(m, r, CH)
	a = m.M
	if CG != p9 {
		d2 = p9
		goto y
	}
	CI = m.G38
	qa = *(*int32)(unsafe.Add(a, uint32(CI)))
	if 1073741823 < qa {
		goto z
	}
	CJ = m.G38
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(CJ))) = qb
	if qb != 0 {
		goto z
	}
	CK = m.G38
	m.Env.X_Py_Dealloc(m, CK)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124
	CL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	CM = *(*int32)(unsafe.Add(a, uint32(CL)+12))
	qc = m.G5
	CN = *(*int32)(unsafe.Add(a, uint32(qc)+4))
	CO = *(*int32)(unsafe.Add(a, uint32(CN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = CO
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = CM
	CP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	CQ = m.G10
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)))
	CS = m.Env.PyErr_Format(m, CR, CP+95158, b)
	a = m.M
	kO = qc
	kP = 1521
	goto ac
ce:
	CD = m.G34
	p5 = *(*int32)(unsafe.Add(a, uint32(CD)+48))
	if p5 == 0 {
		goto aw
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+60))
	if p6 == 0 {
		goto aw
	}
	CE = m.G5
	CF = m.T0[p6].(func(*base.Module, int32, int32) int32)(m, r, CE)
	a = m.M
	d2 = CF
	goto y
fj:
	CB = m.G5
	CC = int32(*(*uint8)(unsafe.Add(a, uint32(CB)+8)))
	if CC&1 == 0 {
		goto ce
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= p4 {
		aN = r
		goto o
	}
	gf = p4
	d3 = r
	goto au
fk:
	Cx = m.G5
	p1 = *(*int32)(unsafe.Add(a, uint32(Cx)+8))
	if 15 < uint32(p1) {
		goto ce
	}
	Cy = m.G5
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)+12))
	p2 = Cz * (1 - p1&3)
	if p2 != 0 {
		goto fl
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= p3 {
		aN = r
		goto o
	}
	gf = p3
	d3 = r
	goto au
fl:
	CA = m.Env.PyLong_FromSsize_t(m, p2|pZ)
	a = m.M
	d2 = CA
	goto y
ff:
	jJ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	qd = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < qd {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(jK))) = qd + 1
fm:
	qe = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < qe {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = qe + 1
fn:
	qf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qf {
		goto cf
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qg
	if qg != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cf:
	cG = jK
	qh = 3
	d4 = jJ
	qi = b + 16
	goto fg
fh:
	CZ = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[47])))
	C0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(C0)+76))
	if qv == 0 {
		goto fo
	}
	C1 = m.T0[qv].(func(*base.Module, int32, int32, int32) int32)(m, g, qu, bY)
	a = m.M
	qw = C1
fp:
	qx = 0
	C3 = m.G5
	if qw < qx {
		eq = C3
		er = bY
		es = qs
		et = r
		eu = qx
		goto k
	}
	qy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < qy {
		y = r
		goto x
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = qz
	if qz != 0 {
		y = r
		goto x
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	y = r
	goto x
fo:
	C2 = m.Env.PyObject_SetAttr(m, g, qu, bY)
	a = m.M
	qw = C2
	goto fp
eP:
	C5 = m.G34
	if jL != C5 {
		goto fq
	}
	C6 = m.G34
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)+44))
	C8 = m.T0[C7].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	gg = C8
cg:
	Dg = m.G5
	if gg != 0 {
		bZ = gg
		goto bX
	}
	xA = Dg
	xB = 1523
	xC = y
	goto aT
fq:
	C9 = m.G33
	if jL == C9 {
		Da = m.G33
		Db = *(*int32)(unsafe.Add(a, uint32(Da)+44))
		Dc = m.T0[Db].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		gg = Dc
		goto cg
	}
	Dd = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[49])))
	Df = m.Env.PyObject_Format(m, c, De)
	a = m.M
	gg = Df
	goto cg
eQ:
	qB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < qB {
		goto ch
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = qC
	if qC != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ch:
	Dk = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[50])))
	Dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(Dl)+76))
	if qE == 0 {
		goto fr
	}
	Dm = m.T0[qE].(func(*base.Module, int32, int32, int32) int32)(m, g, qD, aB)
	a = m.M
	qF = Dm
fs:
	qG = 0
	Do = m.G5
	if qF < qG {
		gJ = Do
		gK = aB
		gL = jM
		gM = y
		gN = qG
		goto t
	}
	Dp = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[51])))
	Dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(Dq)+76))
	if qI == 0 {
		goto ft
	}
	Dr = m.T0[qI].(func(*base.Module, int32, int32, int32) int32)(m, g, qH, aB)
	a = m.M
	qJ = Dr
fu:
	jN = 0
	Dt = m.G5
	if qJ < jN {
		gJ = Dt
		gK = aB
		gL = jM
		gM = y
		gN = jN
		goto t
	}
	qK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < qK {
		goto ci
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = qL
	if qL != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ci:
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Du = m.G20
	if jO != Du {
		goto fv
	}
	qM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qM {
		b0 = c
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = qM + 1
	b0 = c
cj:
	DH = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[44])))
	qO = 1524
	DJ = m.G5
	b1 = m.Env.PyUnicode_Concat(m, DI, b0)
	a = m.M
	if b1 == 0 {
		gJ = DJ
		gK = b0
		gL = qO
		gM = y
		gN = jN
		goto t
	}
	qP = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qP {
		goto ck
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qQ
	if qQ != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ck:
	DK = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[52])))
	DL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(DL)+76))
	if qS == 0 {
		goto fw
	}
	DM = m.T0[qS].(func(*base.Module, int32, int32, int32) int32)(m, g, qR, b1)
	a = m.M
	qT = DM
fx:
	qU = 0
	DO = m.G5
	if qT < qU {
		eq = DO
		er = b1
		es = qO
		et = y
		eu = qU
		goto k
	}
	qV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < qV {
		goto cl
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = qW
	if qW != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cl:
	DP = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[53])))
	DQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qY = *(*int32)(unsafe.Add(a, uint32(DQ)+72))
	if qY == 0 {
		goto fy
	}
	DR = m.T0[qY].(func(*base.Module, int32, int32) int32)(m, g, qX)
	a = m.M
	C = DR
fz:
	d5 = 1525
	gi = 0
	DT = m.G5
	if C == gi {
		kM = DT
		goto ad
	}
	DU = m.G12
	if C == DU {
		goto cm
	}
	DV = m.G11
	if C == DV {
		goto cm
	}
	DW = m.G5
	if C != DW {
		goto fA
	}
cm:
	DX = m.G12
	q1 = base.B2i32(C == DX)
fB:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if q1 != 0 {
		goto fC
	}
	if 1073741823 < b2 {
		goto cn
	}
	q2 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = q2
	if q2 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cn:
	DZ = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[11])))
	D0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	q4 = *(*int32)(unsafe.Add(a, uint32(D0)+72))
	if q4 == 0 {
		goto fD
	}
	D1 = m.T0[q4].(func(*base.Module, int32, int32) int32)(m, l, q3)
	a = m.M
	aO = D1
fE:
	D3 = m.G5
	if aO == 0 {
		kM = D3
		goto ad
	}
	D4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[54])))
	D5 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	q6 = *(*int32)(unsafe.Add(a, uint32(D5)+72))
	if q6 == 0 {
		goto fF
	}
	D6 = m.T0[q6].(func(*base.Module, int32, int32) int32)(m, aO, q5)
	a = m.M
	aP = D6
fG:
	D8 = m.G5
	if aP == 0 {
		v4 = D8
		v5 = d5
		v6 = aO
		v7 = gi
		goto a8
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < q7 {
		goto co
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = q8
	if q8 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
co:
	D9 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[55])))
	Ea = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(Ea)+64))
	if ra == 0 {
		goto fH
	}
	Eb = m.G1
	Ec = m.G5
	Ed = m.Env.Py_EnterRecursiveCall(m, Eb+12646)
	a = m.M
	if Ed != 0 {
		kL = Ec
		goto ae
	}
	rb = m.T0[ra].(func(*base.Module, int32, int32, int32) int32)(m, aP, q9, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if rb != 0 {
		aC = rb
		goto cp
	}
	Ee = m.G5
	Ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ef != 0 {
		kL = Ee
		goto ae
	}
	Eg = m.G1
	Eh = m.G14
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)))
	m.Env.PyErr_SetString(m, Ei, Eg+45831)
	a = m.M
	Ej = m.G5
	kL = Ej
	goto ae
fr:
	Dn = m.Env.PyObject_SetAttr(m, g, qD, aB)
	a = m.M
	qF = Dn
	goto fs
ft:
	Ds = m.Env.PyObject_SetAttr(m, g, qH, aB)
	a = m.M
	qJ = Ds
	goto fu
fv:
	Dv = m.G34
	if jO != Dv {
		goto fI
	}
	Dw = m.G34
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)+44))
	Dy = m.T0[Dx].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	gh = Dy
cq:
	DG = m.G5
	if gh != 0 {
		b0 = gh
		goto cj
	}
	qN = 0
	dc = DG
	dd = 1524
	de = y
	df = qN
	dg = qN
	goto g
fI:
	Dz = m.G33
	if jO == Dz {
		DA = m.G33
		DB = *(*int32)(unsafe.Add(a, uint32(DA)+44))
		DC = m.T0[DB].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		gh = DC
		goto cq
	}
	DD = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[49])))
	DF = m.Env.PyObject_Format(m, c, DE)
	a = m.M
	gh = DF
	goto cq
fw:
	DN = m.Env.PyObject_SetAttr(m, g, qR, b1)
	a = m.M
	qT = DN
	goto fx
fy:
	DS = m.Env.PyObject_GetAttr(m, g, qX)
	a = m.M
	C = DS
	goto fz
fA:
	qZ = 0
	q0 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	DY = m.G5
	if qZ <= q0 {
		q1 = q0
		goto fB
	}
	gj = 0
	hd = DY
	he = gj
	hf = C
	hg = d5
	hh = c
	hi = z
	hj = d
	hk = f
	hl = w
	hm = l
	hn = g
	ho = y
	hp = gj
	hq = qZ
	hr = gj
	hs = gj
	ht = h
	hu = k
	goto S
c:
	Eo = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[53])))
	Ep = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(Ep)+76))
	if rn == 0 {
		goto fJ
	}
	Eq = m.T0[rn].(func(*base.Module, int32, int32, int32) int32)(m, g, rm, U)
	a = m.M
	ro = Eq
fK:
	rp = 0
	Es = m.G5
	if ro < rp {
		eq = Es
		er = U
		es = d5
		et = y
		eu = rp
		goto k
	}
	rq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < rq {
		goto cr
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = rr
	if rr != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cr:
	rs = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[2])))
	jR = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[56])))
	Eu = *(*int32)(unsafe.Add(a, uint32(jR)+12))
	d7 = m.Env.X_PyDict_GetItem_KnownHash(m, Et, jR, Eu)
	a = m.M
	if d7 == 0 {
		goto fL
	}
	rt = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < rt {
		Y = d7
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = rt + 1
	Y = d7
cs:
	jS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EA = m.G20
	if jS != EA {
		goto fM
	}
	rw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rw {
		b3 = c
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = rw + 1
	b3 = c
ct:
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[44])))
	gl = 1526
	EP = m.G5
	cH = m.Env.PyUnicode_Concat(m, EO, b3)
	a = m.M
	if cH != 0 {
		goto fN
	}
	aQ = 0
	hv = EP
	hw = aQ
	hx = b
	hy = aQ
	hz = aQ
	hA = gl
	hB = c
	hC = e
	hD = Y
	dh = z
	hE = d
	hF = f
	hG = w
	hH = l
	hI = g
	hJ = y
	hK = aQ
	hL = aQ
	hM = aQ
	hN = aQ
	hO = h
	hP = b3
	hQ = aQ
	hR = aQ
	hS = k
	goto T
cu:
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
	U = jQ
	goto c
fF:
	D7 = m.Env.PyObject_GetAttr(m, aO, q5)
	a = m.M
	aP = D7
	goto fG
fC:
	if 1073741823 < b2 {
		U = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b2 + 1
	if b2 == 1073741823 {
		U = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b2
	if b2 == 0 {
		jQ = C
		goto cu
	}
	U = C
	goto c
fD:
	D2 = m.Env.PyObject_GetAttr(m, l, q3)
	a = m.M
	aO = D2
	goto fE
cp:
	re = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < re {
		goto cv
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = rf
	if rf != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cv:
	rg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < rg {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = rg + 1
fO:
	rh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rh
	El = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aY = m.Env.PyObject_VectorcallMethod(m, Em, b+16, int32(-2147483647), rh)
	a = m.M
	ri = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ri {
		goto ax
	}
	jP = ri + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jP
	if jP != 0 {
		rk = jP
		goto fP
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < rj {
		goto ax
	}
	rk = rj
fP:
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = rl
	if rl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	En = m.G5
	if aY == 0 {
		kM = En
		goto ad
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d6 {
		U = aY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = d6 + 1
	if d6 == 1073741823 {
		U = aY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = d6
	if d6 != 0 {
		U = aY
		goto c
	}
	jQ = aY
	goto cu
fH:
	rc = 0
	Ek = m.G5
	rd = m.Env.PyObject_Call(m, aP, q9, rc)
	a = m.M
	if rd != 0 {
		aC = rd
		goto cp
	}
	v1 = Ek
	v2 = 0
	v3 = rc
	goto a9
fJ:
	Er = m.Env.PyObject_SetAttr(m, g, rm, U)
	a = m.M
	ro = Er
	goto fK
fL:
	ru = m.Env.PyErr_Occurred(m)
	a = m.M
	if ru == 0 {
		goto fQ
	}
	Ev = m.G15
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)))
	Ex = m.G5
	Ey = m.Env.PyErr_GivenExceptionMatches(m, ru, Ew)
	a = m.M
	if Ey == 0 {
		vZ = Ex
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fQ:
	Ez = m.G5
	rv = Fn1813(m, jR)
	a = m.M
	if rv == 0 {
		vZ = Ez
		goto ba
	}
	Y = rv
	goto cs
fM:
	EB = m.G34
	if jS != EB {
		goto fR
	}
	EC = m.G34
	ED = *(*int32)(unsafe.Add(a, uint32(EC)+44))
	EE = m.T0[ED].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	gk = EE
cw:
	EM = m.G5
	if gk != 0 {
		b3 = gk
		goto ct
	}
	v4 = EM
	v5 = 1526
	v6 = Y
	v7 = 0
	goto a8
fR:
	EF = m.G33
	if jS == EF {
		EG = m.G33
		EH = *(*int32)(unsafe.Add(a, uint32(EG)+44))
		EI = m.T0[EH].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		gk = EI
		goto cw
	}
	EJ = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[49])))
	EL = m.Env.PyObject_Format(m, c, EK)
	a = m.M
	gk = EL
	goto cw
fN:
	rx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < rx {
		goto cx
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ry
	if ry != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cx:
	EQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ER = m.G21
	if EQ == ER {
		goto fS
	}
	rD = -2147483648
	b4 = 0
	cI = Y
	rE = bL
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4
	ES = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[57])))
	if b5 == 0 {
		rO = b4
		rP = cI
		rQ = cH
		goto fU
	}
	rF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < rF {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = rF + 1
fV:
	Z = m.Env.PyObject_Vectorcall(m, cI, rE, rD, b5)
	a = m.M
	if b4 == 0 {
		goto ay
	}
	rG = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < rG {
		goto ay
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = rH
	if rH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ay:
	rI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < rI {
		goto cy
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = rJ
	if rJ != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cy:
	rK = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < rK {
		goto cz
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = rL
	if rL != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cz:
	rM = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < rM {
		goto cA
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = rN
	if rN != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cA:
	if Z != 0 {
		goto fW
	}
	jV = 0
	rO = jV
	rP = jV
	rQ = jV
fU:
	rR = 0
	ET = m.G5
	wX = ET
	wY = rO
	wZ = gl
	w0 = rP
	w1 = y
	w2 = rR
	w3 = rR
	w4 = rQ
	goto a0
fS:
	jT = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	rz = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < rz {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(jU))) = rz + 1
fX:
	rA = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < rA {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(jT))) = rA + 1
fY:
	rB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < rB {
		goto cB
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = rC
	if rC != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cB:
	rD = 1
	b4 = jU
	cI = jT
	rE = b + 16
	goto fT
fW:
	EU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	EV = m.G30
	if EU != EV {
		goto fZ
	}
	rS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if rS <= gm {
		goto cC
	}
	if gm <= rS>>1 {
		goto cC
	}
	rT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rT {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = rT + 1
f0:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = gm + 1
	EW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(EW+gm<<2))) = Z
A:
	rX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rX {
		bM = c
		bN = z
		bO = l
		bP = g
		bQ = y
		bR = ge
		bS = h
		P = bM
		c = bN
		Q = bO
		B = bP
		D = bQ
		aL = bR
		H = bS
		goto ai
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = rY
	if rY != 0 {
		bM = c
		bN = z
		bO = l
		bP = g
		bQ = y
		bR = ge
		bS = h
		P = bM
		c = bN
		Q = bO
		B = bP
		D = bQ
		aL = bR
		H = bS
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bM = c
	bN = z
	bO = l
	bP = g
	bQ = y
	bR = ge
	bS = h
	P = bM
	c = bN
	Q = bO
	B = bP
	D = bQ
	aL = bR
	H = bS
	goto ai
fZ:
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	jW = 0
	gn = m.Env.PyObject_VectorcallMethod(m, E0, b+16, int32(-2147483646), jW)
	a = m.M
	E1 = m.G5
	if gn == jW {
		eq = E1
		er = Z
		es = gl
		et = y
		eu = jW
		goto k
	}
	rV = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < rV {
		goto A
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = rW
	if rW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
	goto A
cC:
	rU = 0
	EX = m.Env.PyList_Append(m, w, Z)
	a = m.M
	EY = m.G5
	if EX < rU {
		eq = EY
		er = Z
		es = gl
		et = y
		eu = rU
		goto k
	}
	goto A
dQ:
	r1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if r1 == 0 {
		goto f1
	}
	E4 = m.G15
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)))
	E6 = m.Env.PyErr_GivenExceptionMatches(m, r1, E5)
	a = m.M
	if E6 == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f1:
	r2 = Fn1813(m, jX)
	a = m.M
	if r2 == 0 {
		goto bb
	}
	aR = r2
	goto bk
dR:
	jY = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	r3 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < r3 {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = r3 + 1
f2:
	r4 = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < r4 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(jY))) = r4 + 1
f3:
	r5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < r5 {
		goto cD
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = r6
	if r6 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cD:
	r7 = b + 16
	cJ = jY
	r8 = 1
	b6 = jZ
	goto dS
dV:
	if mn == 0 {
		goto f4
	}
	Fa = m.G12
	sl = base.B2i32(l2 == Fa)
f5:
	if sl != 0 {
		goto f6
	}
	sm = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[2])))
	j0 = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[35])))
	Fc = *(*int32)(unsafe.Add(a, uint32(j0)+12))
	d9 = m.Env.X_PyDict_GetItem_KnownHash(m, Fb, j0, Fc)
	a = m.M
	if d9 == 0 {
		goto f7
	}
	sn = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < sn {
		aE = d9
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = sn + 1
	aE = d9
cE:
	Fg = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[36])))
	Fh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sr = *(*int32)(unsafe.Add(a, uint32(Fh)+72))
	if sr == 0 {
		goto f8
	}
	Fi = m.T0[sr].(func(*base.Module, int32, int32) int32)(m, e, sq)
	a = m.M
	cK = Fi
f9:
	if cK != 0 {
		goto ga
	}
	ea = 0
	id = n
	ie = ea
	ig = b
	ih = 1530
	ii = s
	ij = e
	ik = ea
	il = d
	im = f
	in = o
	io = t
	ip = i
	iq = u
	ir = j
	is = ea
	it = ea
	iu = ea
	iv = v
	iw = aE
	goto dv
f4:
	sj = 0
	sk = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if sj <= sk {
		sl = sk
		goto f5
	}
	en = 1529
	eo = sj
	goto l
cF:
	ks = 0
	cW = n
	cX = q
	cY = ks
	cZ = vz
	c0 = s
	c1 = vA
	c2 = vB
	c3 = o
	c4 = t
	c5 = i
	c6 = u
	c7 = j
	c8 = p
	c9 = ks
	da = v
	db = ks
	goto m
d:
	Fn1763(m, cj)
	a = m.M
	cW = n
	cX = q
	cY = cf
	cZ = cg
	c0 = s
	c1 = ch
	c2 = ci
	c3 = o
	c4 = t
	c5 = i
	c6 = u
	c7 = j
	c8 = p
	c9 = x
	da = v
	db = A
	goto m
cG:
	cf = kn
	cg = vy
	ch = 0
	ci = K
	cj = L
	goto d
cH:
	lB = o
	lC = n
	lD = vr
	lE = b
	lF = vs
	lG = v
	iS = e
	lH = vt
	lI = d
	lJ = f
	lK = u
	lL = j
	lM = vu
	lN = vv
	lO = s
	lP = t
	lQ = vw
	lR = vx
	goto aG
gb:
	vq = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < vq {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = vq + 1
gc:
	vr = q
	vs = el
	vt = el
	vu = p
	vv = x
	vw = i
	vx = cS
	goto cH
cI:
	gx = 0
	ev = n
	ew = vh
	ex = b
	ey = gx
	ez = vi
	eA = s
	eB = e
	eC = vj
	eD = d
	eE = f
	eF = o
	eG = t
	eH = vk
	eI = u
	eJ = j
	eK = vl
	eL = vm
	eM = vn
	eN = v
	eO = vo
	eP = vp
	eQ = gx
	eR = gx
	eS = gx
	goto U
f6:
	tc = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[59])))
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[60])))
	if td < 1 {
		goto cJ
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(gr)+16))
	if FJ != 16 {
		goto cJ
	}
	te = m.G1
	tf = td + -1
	*(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[60]))) = tf
	ed = *(*int32)(unsafe.Add(a, uint32(te+826084+tf<<2)+uint32(_consts[61])))
	zm = 0
	*(*int64)(unsafe.Add(a, uint32(ed)+8)) = zm
	*(*int64)(unsafe.Add(a, uint32(ed))) = zm
	FK = m.Env.PyObject_Init(m, ed, gr)
	a = m.M
	m.Env.PyObject_GC_Track(m, ed)
	a = m.M
	cb = ed
gd:
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = l0
	tk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < tk {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = tk + 1
ge:
	FM = m.G2
	ee = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[21])))
	FO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[62])))
	FP = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[23])))
	FQ = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[24])))
	FR = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[25])))
	aa = Fn2089(m, FN, FM+942, FO, cb, FP, FQ, FR)
	a = m.M
	if aa == 0 {
		ef = cb
		goto az
	}
	tl = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < tl {
		goto cK
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = tm
	if tm != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cK:
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+60)))
	FT = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+60)) = uint8(FT)
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j7
	if FS == j7 {
		goto gf
	}
	Fn1823(m, aa)
	a = m.M
	vP = 1536
	vQ = aa
	vR = i
	vS = j7
	goto bo
f7:
	so = m.Env.PyErr_Occurred(m)
	a = m.M
	if so == 0 {
		goto gg
	}
	Fd = m.G15
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)))
	Ff = m.Env.PyErr_GivenExceptionMatches(m, so, Fe)
	a = m.M
	if Ff == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gg:
	sp = Fn1813(m, j0)
	a = m.M
	if sp == 0 {
		goto af
	}
	aE = sp
	goto cE
f8:
	Fj = m.Env.PyObject_GetAttr(m, e, sq)
	a = m.M
	cK = Fj
	goto f9
ga:
	Fk = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	Fl = m.G21
	if Fk == Fl {
		goto gh
	}
	sw = b + 20
	cL = 0
	sx = -2147483647
	eb = aE
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cL
	sy = 0
	E = Fn1802(m, eb, sw, sx, sy)
	a = m.M
	if cL == sy {
		goto aA
	}
	sz = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < sz {
		goto aA
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = sA
	if sA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aA:
	sB = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < sB {
		goto cL
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = sC
	if sC != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cL:
	sD = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < sD {
		goto cM
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = sE
	if sE != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cM:
	if E == 0 {
		goto af
	}
	Fn1763(m, i)
	a = m.M
	Fm = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[47])))
	Fn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(Fn)+76))
	if sG == 0 {
		goto gj
	}
	Fo = m.T0[sG].(func(*base.Module, int32, int32, int32) int32)(m, E, sF, j)
	a = m.M
	sH = Fo
gk:
	sI = 0
	if sI <= sH {
		goto gl
	}
	gD = 1531
	gE = sI
	goto u
gh:
	j1 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	ss = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < ss {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(j2))) = ss + 1
gm:
	st = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < st {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(j1))) = st + 1
gn:
	su = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < su {
		goto cN
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = sv
	if sv != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cN:
	sw = b + 16
	cL = j2
	sx = 2
	eb = j1
	goto gi
gj:
	Fp = m.Env.PyObject_SetAttr(m, E, sF, j)
	a = m.M
	sH = Fp
	goto gk
gl:
	sJ = 0
	b8 = m.Env.PyList_New(m, sJ)
	a = m.M
	if b8 == 0 {
		gD = 1533
		gE = sJ
		goto u
	}
	Fq = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[63])))
	Fr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	sL = *(*int32)(unsafe.Add(a, uint32(Fr)+76))
	if sL == 0 {
		goto gp
	}
	Fs = m.T0[sL].(func(*base.Module, int32, int32, int32) int32)(m, E, sK, b8)
	a = m.M
	sM = Fs
gq:
	sN = 0
	if sN <= sM {
		goto gr
	}
	vP = 1533
	vQ = b8
	vR = E
	vS = sN
	goto bo
gp:
	Ft = m.Env.PyObject_SetAttr(m, E, sK, b8)
	a = m.M
	sM = Ft
	goto gq
gr:
	sO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < sO {
		goto cO
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = sP
	if sP != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cO:
	Fu = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[64])))
	Fv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(Fv)+76))
	if sR == 0 {
		goto gs
	}
	Fw = m.G5
	Fx = m.T0[sR].(func(*base.Module, int32, int32, int32) int32)(m, E, sQ, Fw)
	a = m.M
	sS = Fx
gt:
	j3 = 0
	if j3 <= sS {
		goto gu
	}
	gD = 1534
	gE = j3
	goto u
gs:
	Fy = m.G5
	Fz = m.Env.PyObject_SetAttr(m, E, sQ, Fy)
	a = m.M
	sS = Fz
	goto gt
gu:
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[56])))
	aS = Fn1801(m, FB)
	a = m.M
	if aS == 0 {
		gD = 1535
		gE = j3
		goto u
	}
	FC = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[11])))
	FD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(FD)+72))
	if sU == 0 {
		goto gv
	}
	FE = m.T0[sU].(func(*base.Module, int32, int32) int32)(m, e, sT)
	a = m.M
	b9 = FE
gw:
	if b9 != 0 {
		goto gx
	}
	aF = 0
	a4 = n
	a5 = aF
	a6 = b
	a7 = aF
	a8 = 1535
	a9 = s
	ba = e
	bb = aF
	bc = d
	bd = f
	be = o
	bf = t
	bg = E
	bh = u
	bi = j
	bj = aF
	bk = aF
	bl = aF
	bm = v
	bn = aS
	bo = aF
	bp = aF
	bq = aF
	br = aF
	goto j
gv:
	FF = m.Env.PyObject_GetAttr(m, e, sT)
	a = m.M
	b9 = FF
	goto gw
gx:
	FG = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	FH = m.G21
	if FG == FH {
		goto gy
	}
	sZ = b + 20
	s0 = -2147483648
	cM = aS
	gp = 0
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gp
	FI = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[57])))
	if ca != 0 {
		goto gA
	}
	s9 = b9
	ta = cM
	tb = gp
gB:
	gq = 0
	vh = gq
	vi = 1535
	vj = s9
	vk = E
	vl = gq
	vm = gq
	vn = gq
	vo = ta
	vp = tb
	goto cI
gy:
	j4 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	j5 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	sV = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < sV {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(j5))) = sV + 1
gC:
	sW = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < sW {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(j4))) = sW + 1
gD:
	sX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < sX {
		goto cP
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = sY
	if sY != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cP:
	sZ = b + 16
	s0 = 1
	cM = j4
	gp = j5
	goto gz
gE:
	ec = 0
	vr = ec
	vs = s2
	vt = ec
	vu = ec
	vv = ec
	vw = E
	vx = ec
	goto cH
gA:
	s1 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < s1 {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = s1 + 1
gF:
	s2 = m.Env.PyObject_Vectorcall(m, cM, sZ, s0, ca)
	a = m.M
	Fn1763(m, gp)
	a = m.M
	s3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < s3 {
		goto cQ
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = s4
	if s4 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cQ:
	s5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < s5 {
		goto cR
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = s6
	if s6 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cR:
	s7 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < s7 {
		goto cS
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = s8
	if s8 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cS:
	if s2 != 0 {
		goto gE
	}
	j6 = 0
	s9 = j6
	ta = j6
	tb = j6
	goto gB
gf:
	j9 = 0
	FU = m.G5
	FV = Fn1826(m, aa, FU, b+16, j9)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(aa)+60)) = uint8(j9)
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p != 0 {
		goto gG
	}
	gy = j9
	gz = 1536
	gA = aa
	gB = i
	gC = 0
	goto v
az:
	gs = 1536
	tn = m.G1
	Fn1806(m, tn+31409, gs, tn+2056)
	a = m.M
	j8 = 0
	to = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < to {
		en = gs
		eo = j8
		goto l
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = tp
	if tp != 0 {
		en = gs
		eo = j8
		goto l
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	en = gs
	eo = j8
	goto l
cJ:
	FL = *(*int32)(unsafe.Add(a, uint32(gr)+152))
	tg = m.T0[FL].(func(*base.Module, int32, int32) int32)(m, gr, 0)
	a = m.M
	if tg != 0 {
		cb = tg
		goto gd
	}
	th = m.G5
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < ti {
		ef = th
		goto az
	}
	tj = m.G5
	*(*int32)(unsafe.Add(a, uint32(tj))) = ti + 1
	ef = tj
	goto az
gG:
	tq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < tq {
		goto cT
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = tr
	if tr != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cT:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		ka = 0
		ad = n
		ae = ka
		af = b
		ag = v
		ah = 1538
		ai = s
		aj = e
		ak = d
		al = f
		am = o
		an = t
		ao = i
		ap = u
		aq = j
		ar = p
		as = ka
		at = ka
		goto a
	}
	ts = 0
	FW = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[47])))
	FY = m.Env.PyDict_SetItem(m, q, FX, j)
	a = m.M
	if FY < ts {
		vO = ts
		goto bp
	}
	tt = 0
	tu = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[50])))
	F0 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[13])))
	F1 = m.Env.PyDict_SetItem(m, q, FZ, F0)
	a = m.M
	if F1 < tt {
		vO = tt
		goto bp
	}
	F2 = m.G12
	if p == F2 {
		goto cU
	}
	F3 = m.G11
	if p == F3 {
		goto cU
	}
	F4 = m.G5
	if p != F4 {
		goto gH
	}
cU:
	F5 = m.G12
	tx = base.B2i32(p == F5)
gI:
	if tx != 0 {
		goto cV
	}
	ty = 0
	F6 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[65])))
	F8 = m.G5
	F9 = m.Env.PyDict_SetItem(m, q, F7, F8)
	a = m.M
	if ty <= F9 {
		goto cV
	}
	ck = 1542
	cl = ty
	goto b
gH:
	tv = 0
	tw = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if tv <= tw {
		tx = tw
		goto gI
	}
	ck = 1541
	cl = tv
	goto b
cV:
	aG = Fn2197(m, l0)
	a = m.M
	if aG == 0 {
		ck = 1543
		cl = 0
		goto b
	}
	kb = 0
	Ga = m.G0
	eg = Ga - 16
	m.G0 = eg
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+60)))
	Gc = 1
	*(*uint8)(unsafe.Add(a, uint32(aG)+60)) = uint8(Gc)
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = kb
	if Gb == kb {
		goto gJ
	}
	Fn1823(m, aG)
	a = m.M
	ab = kb
gK:
	m.G0 = eg + 16
	if ab == 0 {
		vC = 1543
		vD = 0
		vE = aG
		goto br
	}
	tA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < tA {
		goto cW
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = tB
	if tB != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cW:
	Gg = m.G12
	if ab == Gg {
		goto cX
	}
	Gh = m.G11
	if ab == Gh {
		goto cX
	}
	Gi = m.G5
	if ab != Gi {
		goto gL
	}
cX:
	Gj = m.G12
	tE = base.B2i32(ab == Gj)
gM:
	tF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < tF {
		goto cY
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = tG
	if tG != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cY:
	if tE == 0 {
		goto gN
	}
	Gk = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[66])))
	aZ = Fn1801(m, Gl)
	a = m.M
	if aZ != 0 {
		goto gO
	}
	ck = 1544
	cl = 0
	goto b
gJ:
	Gd = m.G5
	tz = 0
	Ge = Fn1826(m, aG, Gd, eg+12, tz)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(aG)+60)) = uint8(tz)
	Gf = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	ab = Gf
	goto gK
gL:
	tC = 0
	tD = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if tC <= tD {
		tE = tD
		goto gM
	}
	vz = 1543
	vA = tC
	vB = ab
	goto cF
e:
	GK = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[66])))
	a0 = Fn1801(m, GL)
	a = m.M
	if a0 != 0 {
		goto gP
	}
	ad = n
	ae = q
	af = b
	ag = v
	ah = 1550
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = x
	at = 0
	goto a
aB:
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
	x = ke
	goto e
gN:
	aH = Fn2198(m, l0)
	a = m.M
	if aH != 0 {
		goto gQ
	}
	ck = 1545
	cl = 0
	goto b
gO:
	Gm = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[67])))
	Gn = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	tI = *(*int32)(unsafe.Add(a, uint32(Gn)+72))
	if tI == 0 {
		goto gR
	}
	Go = m.T0[tI].(func(*base.Module, int32, int32) int32)(m, aZ, tH)
	a = m.M
	eh = Go
gS:
	if eh != 0 {
		goto gT
	}
	gy = q
	gz = 1544
	gA = aZ
	gB = i
	gC = p
	goto v
gR:
	Gp = m.Env.PyObject_GetAttr(m, aZ, tH)
	a = m.M
	eh = Gp
	goto gS
gT:
	tJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < tJ {
		x = eh
		goto e
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = tK
	if tK == 0 {
		kd = aZ
		ke = eh
		goto aB
	}
	x = eh
	goto e
gQ:
	kc = 0
	Gq = m.G0
	ei = Gq - 16
	m.G0 = ei
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+60)))
	Gs = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+60)) = uint8(Gs)
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = kc
	if Gr == kc {
		goto gU
	}
	Fn1823(m, aH)
	a = m.M
	ac = kc
gV:
	m.G0 = ei + 16
	if ac == 0 {
		vC = 1545
		vD = 0
		vE = aH
		goto br
	}
	tM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < tM {
		goto cZ
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = tN
	if tN != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cZ:
	Gw = m.G12
	if ac == Gw {
		goto c0
	}
	Gx = m.G11
	if ac == Gx {
		goto c0
	}
	Gy = m.G5
	if ac != Gy {
		goto gW
	}
c0:
	Gz = m.G12
	tQ = base.B2i32(ac == Gz)
gX:
	tR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < tR {
		goto c1
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = tS
	if tS != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
c1:
	GA = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[66])))
	F = Fn1801(m, GB)
	a = m.M
	if tQ == 0 {
		goto gY
	}
	if F != 0 {
		goto gZ
	}
	ck = 1546
	cl = 0
	goto b
gU:
	Gt = m.G5
	tL = 0
	Gu = Fn1826(m, aH, Gt, ei+12, tL)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(aH)+60)) = uint8(tL)
	Gv = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	ac = Gv
	goto gV
gW:
	tO = 0
	tP = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if tO <= tP {
		tQ = tP
		goto gX
	}
	vz = 1545
	vA = tO
	vB = ac
	goto cF
gY:
	if F != 0 {
		goto g0
	}
	ck = 1548
	cl = 0
	goto b
gZ:
	GC = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[68])))
	GD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	tU = *(*int32)(unsafe.Add(a, uint32(GD)+72))
	if tU == 0 {
		goto g1
	}
	GE = m.T0[tU].(func(*base.Module, int32, int32) int32)(m, F, tT)
	a = m.M
	ej = GE
g2:
	if ej != 0 {
		goto g3
	}
	gy = q
	gz = 1546
	gA = F
	gB = i
	gC = p
	goto v
g1:
	GF = m.Env.PyObject_GetAttr(m, F, tT)
	a = m.M
	ej = GF
	goto g2
g3:
	tV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < tV {
		x = ej
		goto e
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = tW
	if tW == 0 {
		kd = F
		ke = ej
		goto aB
	}
	x = ej
	goto e
g0:
	GG = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[69])))
	GH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	tY = *(*int32)(unsafe.Add(a, uint32(GH)+72))
	if tY == 0 {
		goto g4
	}
	GI = m.T0[tY].(func(*base.Module, int32, int32) int32)(m, F, tX)
	a = m.M
	ek = GI
g5:
	if ek != 0 {
		goto g6
	}
	cN = 0
	vF = cN
	vG = 1548
	vH = cN
	vI = F
	vJ = cN
	vK = cN
	vL = cN
	vM = cN
	goto bq
g4:
	GJ = m.Env.PyObject_GetAttr(m, F, tX)
	a = m.M
	ek = GJ
	goto g5
g6:
	tZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < tZ {
		x = ek
		goto e
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = t0
	if t0 != 0 {
		x = ek
		goto e
	}
	kd = F
	ke = ek
	goto aB
gP:
	GM = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[67])))
	GN = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	t2 = *(*int32)(unsafe.Add(a, uint32(GN)+72))
	if t2 == 0 {
		goto g7
	}
	GO = m.T0[t2].(func(*base.Module, int32, int32) int32)(m, a0, t1)
	a = m.M
	cO = GO
g8:
	if cO != 0 {
		goto g9
	}
	vT = q
	vU = 1550
	vV = a0
	vW = i
	vX = p
	vY = x
	goto bn
g7:
	GP = m.Env.PyObject_GetAttr(m, a0, t1)
	a = m.M
	cO = GP
	goto g8
g9:
	t3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < t3 {
		goto c2
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = t4
	if t4 != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
c2:
	t5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < t5 {
		goto c3
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = t6
	if t6 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
c3:
	if x != cO {
		goto ha
	}
	cS = 0
hb:
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[70])))
	aI = Fn1801(m, Hz)
	a = m.M
	if aI != 0 {
		goto hc
	}
	fO = n
	fP = q
	fQ = b
	fR = 1563
	fS = s
	fT = e
	fU = d
	fV = f
	fW = o
	fX = t
	fY = i
	fZ = u
	f0 = j
	f1 = p
	f2 = x
	f3 = cS
	f4 = v
	goto q
ha:
	kf = 0
	A = m.Env.PyList_New(m, kf)
	a = m.M
	if A != 0 {
		goto hd
	}
	ua = 1551
he:
	kg = 0
	cf = kg
	cg = ua
	ch = kf
	ci = kg
	cj = kg
	goto d
c4:
	aT = ud
	aU = 0
aC:
	if ki != 0 {
		goto hf
	}
	GT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	GU = m.G30
	ue = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if GT != GU {
		goto hg
	}
	if ue <= aT {
		goto B
	}
	GV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	kj = *(*int32)(unsafe.Add(a, uint32(GV+aT<<2)))
	uf = *(*int32)(unsafe.Add(a, uint32(kj)))
	if uf < 1073741824 {
		uh = uf
		kl = kj
		goto c5
	}
	km = kj
c6:
	L = km
	gv = aT + 1
hh:
	if aU == 0 {
		goto aD
	}
	uG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < uG {
		goto aD
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = uH
	if uH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aD:
	Hj = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[36])))
	Hk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	uJ = *(*int32)(unsafe.Add(a, uint32(Hk)+72))
	if uJ == 0 {
		goto hi
	}
	Hl = m.T0[uJ].(func(*base.Module, int32, int32) int32)(m, L, uI)
	a = m.M
	cd = Hl
hj:
	kn = 0
	uK = 1554
	if cd == kn {
		vy = uK
		goto cG
	}
	uL = m.Env.PyObject_IsInstance(m, cd, x)
	a = m.M
	if uL != -1 {
		goto hk
	}
	cf = cd
	cg = uK
	ch = 0
	ci = K
	cj = L
	goto d
c7:
	K = l0
	ki = uc
	ud = 0
	goto c4
hl:
	kh = 0
	GS = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	ub = *(*int32)(unsafe.Add(a, uint32(GS)+112))
	if ub == kh {
		cf = kh
		cg = t9
		ch = kf
		ci = gt
		cj = kh
		goto d
	}
	K = gt
	ki = ub
	ud = -1
	goto c4
hd:
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	GQ = m.G30
	if t7 == GQ {
		goto hm
	}
	GR = m.G31
	if t7 != GR {
		goto hn
	}
hm:
	t8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < t8 {
		uc = 0
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t8 + 1
	uc = 0
	goto c7
hn:
	t9 = 1553
	gt = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if gt != 0 {
		goto hl
	}
	ua = t9
	goto he
ho:
	cf = kn
	cg = 1551
	ch = a2
	ci = K
	cj = L
	goto d
B:
	ul = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ul {
		goto c8
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = um
	if um != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
c8:
	Fn1763(m, aU)
	a = m.M
	GZ = m.G1
	G3 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[66])))
	a1 = Fn1801(m, G3)
	a = m.M
	if a1 != 0 {
		goto hp
	}
	ad = n
	ae = q
	af = b
	ag = v
	ah = 1557
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = x
	at = A
	goto a
hf:
	ui = m.T0[ki].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if ui != 0 {
		L = ui
		gv = aT
		goto hh
	}
	uj = m.Env.PyErr_Occurred(m)
	a = m.M
	if uj == 0 {
		goto B
	}
	GW = m.G25
	GX = *(*int32)(unsafe.Add(a, uint32(GW)))
	GY = Fn1841(m, uj, GX)
	a = m.M
	if GY != 0 {
		goto hq
	}
	uk = 0
	cf = uk
	cg = 1553
	ch = uk
	ci = K
	cj = aU
	goto d
c5:
	*(*int32)(unsafe.Add(a, uint32(kl))) = uh + 1
	km = kl
	goto c6
hg:
	if ue <= aT {
		goto B
	}
	kk = *(*int32)(unsafe.Add(a, uint32(K+16+aT<<2)))
	ug = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < ug {
		km = kk
		goto c6
	}
	uh = ug
	kl = kk
	goto c5
hq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
hp:
	G4 = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[68])))
	G6 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	uo = *(*int32)(unsafe.Add(a, uint32(G6)+72))
	if uo == 0 {
		goto hr
	}
	G7 = m.T0[uo].(func(*base.Module, int32, int32) int32)(m, a1, un)
	a = m.M
	cP = G7
hs:
	if cP != 0 {
		goto ht
	}
	cQ = 0
	a4 = n
	a5 = q
	a6 = b
	a7 = cQ
	a8 = 1557
	a9 = s
	ba = e
	bb = cQ
	bc = d
	bd = f
	be = o
	bf = t
	bg = i
	bh = u
	bi = j
	bj = p
	bk = x
	bl = A
	bm = v
	bn = a1
	bo = cQ
	bp = cQ
	bq = cQ
	br = cQ
	goto j
hr:
	G8 = m.Env.PyObject_GetAttr(m, a1, un)
	a = m.M
	cP = G8
	goto hs
ht:
	up = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < up {
		goto c9
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = uq
	if uq != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
c9:
	ur = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ur {
		goto da
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = us
	if us != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
da:
	if x != cP {
		goto db
	}
	G9 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[71])))
	ut = m.Env.PySequence_Contains(m, A, Ha)
	a = m.M
	if 0 <= ut {
		goto hu
	}
	ad = n
	ae = q
	af = b
	ag = v
	ah = 1558
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = x
	at = A
	goto a
p:
	cS = A
	goto hb
db:
	cR = m.Env.PySet_New(m, A)
	a = m.M
	if cR != 0 {
		goto hv
	}
	ad = n
	ae = q
	af = b
	ag = v
	ah = 1561
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = x
	at = A
	goto a
hu:
	if ut != 1 {
		goto db
	}
	uu = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[72])))
	Hc = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[71])))
	Hd = m.Env.PyDict_SetItem(m, q, Hb, Hc)
	a = m.M
	if 0 <= Hd {
		goto p
	}
	ad = n
	ae = q
	af = b
	ag = v
	ah = 1560
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = x
	at = A
	goto a
hv:
	uv = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if uv != -1 {
		goto hw
	}
	uB = 0
	uC = 1561
	uD = cR
hx:
	hd = n
	he = q
	hf = uB
	hg = uC
	hh = s
	hi = uD
	hj = d
	hk = f
	hl = o
	hm = t
	hn = i
	ho = u
	hp = j
	hq = p
	hr = x
	hs = A
	ht = v
	hu = 0
	goto S
hy:
	uE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < uE {
		goto p
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = uF
	if uF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto p
hw:
	uw = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < uw {
		goto dc
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ux
	if ux != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dc:
	if uv != 1 {
		goto p
	}
	He = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if He == 0 {
		goto hz
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(Hf)))
	uy = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < uy {
		cc = gu
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = uy + 1
	cc = gu
dd:
	uA = 0
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[72])))
	Hi = m.Env.PyDict_SetItem(m, q, Hh, cc)
	a = m.M
	if uA <= Hi {
		goto hy
	}
	uB = uA
	uC = 1562
	uD = cc
	goto hx
hz:
	uz = Fn2114(m, A, 0)
	a = m.M
	if uz != 0 {
		cc = uz
		goto dd
	}
	ad = n
	ae = q
	af = b
	ag = v
	ah = 1562
	ai = s
	aj = e
	ak = d
	al = f
	am = o
	an = t
	ao = i
	ap = u
	aq = j
	ar = p
	as = x
	at = A
	goto a
hi:
	Hm = m.Env.PyObject_GetAttr(m, L, uI)
	a = m.M
	cd = Hm
	goto hj
hk:
	uM = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < uM {
		goto de
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = uN
	if uN != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
de:
	if uL == 0 {
		aT = gv
		aU = L
		goto aC
	}
	Hn = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[36])))
	Ho = *(*int32)(unsafe.Add(a, uint32(L)+4))
	uP = *(*int32)(unsafe.Add(a, uint32(Ho)+72))
	if uP == 0 {
		goto hA
	}
	Hp = m.T0[uP].(func(*base.Module, int32, int32) int32)(m, L, uO)
	a = m.M
	aV = Hp
hB:
	uQ = 1552
	if aV == 0 {
		vy = uQ
		goto cG
	}
	Hr = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[72])))
	Hs = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	uS = *(*int32)(unsafe.Add(a, uint32(Hs)+72))
	if uS == 0 {
		goto hC
	}
	Ht = m.T0[uS].(func(*base.Module, int32, int32) int32)(m, aV, uR)
	a = m.M
	a2 = Ht
hD:
	if a2 != 0 {
		goto hE
	}
	cf = aV
	cg = uQ
	ch = 0
	ci = K
	cj = L
	goto d
hA:
	Hq = m.Env.PyObject_GetAttr(m, L, uO)
	a = m.M
	aV = Hq
	goto hB
hC:
	Hu = m.Env.PyObject_GetAttr(m, aV, uR)
	a = m.M
	a2 = Hu
	goto hD
hE:
	uT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uT {
		goto df
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = uU
	if uU != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
df:
	Hv = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if !(Hv <= ko) {
		*(*int32)(unsafe.Add(a, uint32(A)+8)) = ko + 1
		Hw = *(*int32)(unsafe.Add(a, uint32(A)+12))
		*(*int32)(unsafe.Add(a, uint32(Hw+ko<<2))) = a2
		aT = gv
		aU = L
		goto aC
	}
	Hx = m.Env.PyList_Append(m, A, a2)
	a = m.M
	uV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < uV {
		goto dg
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = uW
	if uW != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dg:
	if Hx == 0 {
		aT = gv
		aU = L
		goto aC
	}
	goto ho
hc:
	cT = m.Env.PyDict_Copy(m, q)
	a = m.M
	if cT == 0 {
		ix = n
		iy = q
		iz = b
		iA = 1567
		iB = s
		iC = e
		iD = aI
		iE = d
		iF = f
		iG = o
		iH = t
		iI = i
		iJ = u
		iK = j
		iL = p
		iM = x
		iN = cS
		iO = v
		goto dw
	}
	HA = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[73])))
	cU = Fn1844(m, x, HB, cT)
	a = m.M
	if cU == 0 {
		hT = n
		hU = q
		hV = b
		hW = cT
		hX = 1567
		hY = s
		hZ = e
		h0 = aI
		h1 = d
		h2 = f
		h3 = o
		h4 = t
		h5 = i
		h6 = u
		h7 = j
		h8 = p
		h9 = x
		ia = cS
		ib = v
		ic = 0
		goto du
	}
	uX = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < uX {
		goto dh
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = uY
	if uY != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dh:
	HC = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	HD = m.G21
	if HC == HD {
		goto hF
	}
	cV = aI
	u3 = b + 16 | 4
	u4 = -2147483648
	gw = 0
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u6
	ce = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[74])))
	if ce == 0 {
		ve = cV
		vf = gw
		vg = cU
		goto hH
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < u7 {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = u7 + 1
hI:
	el = m.Env.PyObject_Vectorcall(m, cV, u3, u4, ce)
	a = m.M
	Fn1763(m, gw)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < u8 {
		goto di
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = u9
	if u9 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
di:
	va = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < va {
		goto dj
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = vb
	if vb != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
dj:
	vc = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < vc {
		goto dk
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = vd
	if vd != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dk:
	if el != 0 {
		goto gb
	}
	kr = 0
	ve = kr
	vf = kr
	vg = kr
hH:
	vh = q
	vi = 1563
	vj = ve
	vk = i
	vl = p
	vm = x
	vn = cS
	vo = vf
	vp = vg
	goto cI
hF:
	kp = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	uZ = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < uZ {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(kq))) = uZ + 1
hJ:
	u0 = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < u0 {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(kp))) = u0 + 1
hK:
	u1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < u1 {
		goto dl
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = u2
	if u2 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dl:
	cV = kp
	u3 = b + 16
	u4 = 1
	gw = kq
	goto hG
}
func Fn2845(m *base.Module, l0 int32) int32 {
	a := m.M
	var p8, b, p9, fx, qa, qb, qc, fy, fz, dd, de, fA, fB, fC, fD, fE int32
	var fF, d8, qd, qe, qf, qg, d9, fG, ea, fH, qh, fI, eb, qi, ec, qj int32
	var fJ, ed, fK, fL, ee, fM, fN, ef, O, cw, fO, fP, eg, qk, ql, bA int32
	var df, a6, qm, qn, fQ, fR, qo, fS, fT, eh, cx, qp, qq, ei, dg, ej int32
	var ek, dh, di, el, em, dj, en, qr, qs, fU, fV, dk, qt, dl, fW, fX int32
	var qu, fY, fZ, eo, dm, f0, qv, f1, f2, ep, eq, f3, f4, f5, f6, f7 int32
	var er, es, qw, qx, qy, f8, et, qz, f9, qA, ga, qB, gb, qC, cy, cz int32
	var gc, gd, ge, gf, gg, qD, gh, qE, qF, qG, gi, cA, gj, gk, gl, gm int32
	var qH, qI, gn, qJ, qK, eu, qL, gp, qM, qN, qO, ev, qP, qQ, qR, qS int32
	var ew, qT, qU, gq, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, dn, q5 int32
	var q6, bB, gr, q7, q8, q9, gs, gt, ex, ey, ra, rb, bC, gu, rc, rd int32
	var re, gv, gw, ez, rf, rg, bD, gx, rh, ri, rj, gy, gz, do, rk, rl int32
	var bE, gA, rm, rn, ro, gB, gC, gD, rp, dp, rq, a7, gE, rr, gF, bF int32
	var gG, rs, rt, ru, gH, gI, gJ, gK, eA, rv, rw, rx, aq, gL, gM, dq int32
	var gN, bG, gO, ry, rz, rA, gP, gQ, bH, gR, rB, rC, rD, gS, gT, gU int32
	var gV, dr, rE, rF, rG, rH, P, eB, gW, gX, bI, gY, bJ, gZ, rI, rJ int32
	var rK, g0, g1, bK, g2, rL, rM, rN, g3, g4, bL, g5, rO, rP, rQ, g6 int32
	var g7, g8, g9, ha, rR, bM, rS, a8, hb, rT, hc, bN, hd, rU, rV, rW int32
	var he, hf, hg, hh, a9, rX, rY, rZ, r0, r1, r2, r3, bO, bP, r4, r5 int32
	var r6, r7, r8, r9, eC, hi, bQ, sa, sb, sc, hj, hk, hl, hm, hn, eD int32
	var sd, se, sf, ar, ho, hp, ds, hq, bR, hr, sg, sh, si, hs, ht, bS int32
	var hu, sj, sk, sl, hv, hw, hx, hy, ba, sm, sn, so, sp, sq, sr, ss int32
	var bT, bU, st, su, sv, sw, sx, sy, eE, hz, bV, sz, sA, sB, hA, hB int32
	var hC, hD, hE, dt, sC, sD, sE, F, du, hF, hG, hH, aP, hI, bW, hJ int32
	var sF, sG, sH, hK, hL, bX, hM, sI, sJ, sK, hN, hO, bY, hP, sL, sM int32
	var sN, hQ, hR, bZ, hS, sO, sP, sQ, hT, hU, hV, hW, hX, sR, hY, sS int32
	var bb, hZ, sT, h0, b0, h1, sU, sV, sW, h2, h3, h4, h5, h6, sX, eF int32
	var sY, bc, h7, sZ, h8, b1, h9, s0, s1, s2, ia, ib, ic, id, eG, s3 int32
	var s4, s5, as, ie, ig, dv, ih, b2, ii, s6, s7, s8, ij, ik, b3, il int32
	var s9, ta, tb, im, in, io, ip, iq, tc, eH, td, bd, ir, te, is, b4 int32
	var it, tf, tg, th, iu, iv, iw, ix, eI, ti, tj, tk, at, iy, iz, dw int32
	var iA, b5, iB, tl, tm, tn, iC, iD, b6, iE, to, tp, tq, iF, iG, iH int32
	var iI, iJ, tr, iK, ts, be, iL, tt, iM, b7, iN, tu, tv, tw, iO, iP int32
	var iQ, iR, iS, tx, dx, ty, bf, iT, tz, iU, b8, iV, tA, tB, tC, iW int32
	var iX, iY, iZ, eJ, tD, tE, tF, au, i0, i1, dy, i2, b9, i3, tG, tH int32
	var tI, i4, i5, ca, i6, tJ, tK, tL, i7, i8, i9, ja, dz, tM, tN, tO int32
	var tP, Q, eK, jb, jc, cb, jd, cc, je, tQ, tR, tS, jf, jg, cd, jh int32
	var tT, tU, tV, ji, jj, ce, jk, tW, tX, tY, jl, jm, jn, jo, jp, tZ int32
	var jq, t0, bg, jr, t1, js, cf, jt, t2, t3, t4, ju, jv, jw, jx, jy int32
	var t5, C, t6, bh, jz, t7, jA, cg, jB, t8, t9, ua, jC, jD, jE, jF int32
	var g, jG, jH, ub, uc, ud, dA, jI, ue, uf, ug, h, dB, D, jJ, jK int32
	var uh, ui, uj, dC, jL, uk, ul, um, al, aQ, jM, jN, un, uo, up, bi int32
	var jO, uq, ur, us, ch, jP, jQ, jR, jS, ut, uu, uv, jT, jU, uw, ux int32
	var uy, jV, jW, jX, uz, uA, uB, jY, jZ, eL, av, j0, j1, uC, uD, uE int32
	var j2, j3, uF, uG, uH, j4, uI, uJ, uK, j5, j6, eM, aw, j7, j8, uL int32
	var uM, uN, j9, ka, uO, uP, uQ, kb, uR, uS, uT, kc, kd, ke, aR, kf int32
	var kg, uU, uV, uW, kh, uX, uY, uZ, ki, kj, eN, ax, kk, kl, u0, u1 int32
	var u2, km, kn, u3, u4, u5, ko, u6, u7, u8, kp, kq, kr, u9, va, vb int32
	var ks, kt, eO, vc, vd, ve, ci, ku, kv, vf, vg, vh, kw, kx, ky, kz int32
	var vi, vj, vk, kA, kB, v, kC, eP, kD, vl, vm, vn, dD, kE, vo, vp int32
	var vq, H, I, kF, kG, vr, vs, vt, cB, kH, vu, vv, vw, ay, vx, vy int32
	var cj, vz, vA, ck, kI, kJ, vB, vC, vD, kK, kL, kM, vE, vF, vG, kN int32
	var kO, kP, vH, vI, vJ, kQ, kR, kS, vK, vL, vM, kT, kU, kV, kW, vN int32
	var vO, vP, kX, kY, x, kZ, cl, k0, vQ, vR, vS, k1, k2, vT, vU, vV int32
	var k3, k4, vW, vX, vY, k5, k6, vZ, v0, v1, k7, k8, v2, v3, v4, k9 int32
	var la, v5, v6, v7, lb, eQ, lc, v8, v9, wa, ld, le, lf, wb, wc, f int32
	var ad, lg, lh, wd, we, wf, li, lj, wg, wh, wi, lk, ll, wj, wk, wl int32
	var lm, ln, wm, wn, wo, lo, lp, wp, wq, wr, ws, wt, wu, lq, wv, ww int32
	var lr, ls, lt, lu, dE, wx, wy, cm, wz, dF, wA, bj, lv, bk, lw, lx int32
	var ly, lz, wB, wC, wD, lA, wE, wF, lB, lC, lD, lE, dG, wG, wH, cn int32
	var wI, dH, wJ, bl, lF, bm, lG, lH, lI, lJ, wK, wL, wM, lK, wN, wO int32
	var lL, lM, lN, lO, eR, wP, wQ, co, wR, eS, wS, bn, lP, bo, lQ, lR int32
	var lS, lT, lU, dI, wT, wU, wV, lV, wW, wX, lW, lX, lY, lZ, dJ, wY int32
	var wZ, cp, w0, dK, w1, bp, l1, bq, l2, l3, l4, l5, w2, w3, w4, l6 int32
	var w5, w6, l7, l8, l9, ma, dL, w7, w8, cq, w9, dM, xa, br, mb, bs int32
	var mc, md, me, mf, xb, xc, xd, mg, xe, xf, mh, mi, mj, mk, ml, mm int32
	var xg, xh, aA, xi, mn, xj, xk, cC, mo, cr, mp, mq, mr, ms, xl, xm int32
	var xn, mt, mu, mv, mw, mx, my, am, mz, eT, mA, xo, xp, xq, eU, mB int32
	var xr, xs, xt, cD, xu, xv, xw, xx, aS, xy, cE, mC, mD, xz, xA, xB int32
	var mE, mF, an, mG, eV, mH, xC, xD, xE, eW, mI, xF, xG, xH, cF, xI int32
	var xJ, xK, xL, aT, xM, cG, mJ, mK, xN, xO, xP, mL, mM, G, eX, aU int32
	var xQ, xR, xS, xT, y, mN, mO, xU, xV, xW, mP, mQ, xX, xY, xZ, mR int32
	var mS, x0, x1, x2, mT, mU, x3, x4, x5, eY, mV, x6, x7, x8, cH, x9 int32
	var ya, yb, yc, aB, yd, mW, mX, mY, mZ, m0, m1, m2, ye, yf, yg, m3 int32
	var m4, az, yh, yi, yj, yk, R, m5, m6, yl, ym, yn, m7, m8, yo, yp int32
	var yq, m9, na, yr, ys, yt, nb, nc, yu, yv, yw, eZ, nd, yx, yy, yz int32
	var cI, yA, yB, yC, yD, aC, yE, ne, nf, ng, nh, ni, nj, nk, nl, yF int32
	var yG, yH, nm, nn, S, no, dN, np, yI, yJ, yK, nq, nr, yL, yM, yN int32
	var e0, ns, yO, yP, yQ, cJ, yR, yS, yT, yU, aV, yV, cK, nt, nu, yW int32
	var yX, yY, nv, nw, T, nx, dO, ny, yZ, y0, y1, nz, nA, y2, y3, y4 int32
	var e1, nB, y5, y6, y7, cL, y8, y9, za, zb, aW, zc, cM, nC, nD, zd int32
	var ze, zf, nE, nF, J, nG, cN, nH, zg, zh, zi, nI, nJ, zj, zk, zl int32
	var nK, nL, zm, zn, zo, e2, nM, zp, zq, zr, cO, zs, zt, zu, zv, aX int32
	var zw, cP, nN, nO, zx, zy, zz, nP, nQ, E, e3, nR, zA, zB, zC, zD int32
	var w, nS, bt, nT, zE, zF, zG, nU, nV, zH, zI, zJ, nW, nX, zK, zL int32
	var zM, nY, nZ, zN, zO, zP, n0, n1, zQ, zR, zS, e4, n2, zT, zU, zV int32
	var cQ, zW, zX, zY, zZ, aD, z0, n3, n4, n5, n6, n7, n8, n9, z1, z2 int32
	var z3, oa, ob, aE, oc, z4, z5, z6, od, z7, z8, z9, cR, Aa, Ab, Ac int32
	var Ad, aY, Ae, cS, oe, of, Af, Ag, Ah, og, oh, ao, oi, e5, oj, Ai int32
	var Aj, Ak, e6, ok, Al, Am, An, cT, Ao, Ap, Aq, Ar, aZ, As, cU, ol int32
	var At, Au, Av, om, on, u, oo, Aw, Ax, Ay, Az, AA, AB, AC, AD, AE int32
	var AF, AG, AH, AI, AJ, AK, AL, AM, AN, AO, AP, AQ, AR, AS, AT, AU int32
	var AV, AW, AX, AY, AZ, A0, A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba int32
	var Bb, Bc, k, op, e7, oq, Bd, Be, Bf, or, os, Bg, Bh, Bi, ot, ou int32
	var Bj, Bk, Bl, ov, ow, Bm, Bn, Bo, ox, oy, Bp, Bq, Br, oz, oA, Bs int32
	var Bt, Bu, oB, oC, Bv, Bw, Bx, oD, oE, By, Bz, BA, oF, oG, BB, BC int32
	var BD, oH, oI, BE, BF, BG, oJ, oK, BH, BI, BJ, oL, oM, BK, BL, BM int32
	var oN, oO, BN, BO, BP, oP, oQ, BQ, BR, BS, oR, oS, BT, BU, BV, cV int32
	var BW, BX, BY, BZ, aF, B0, oT, oU, oV, oW, oX, oY, oZ, o0, B1, B2 int32
	var B3, o1, o2, cs, o3, o4, B4, B5, B6, o5, o6, ct, a0, o7, cu, e8 int32
	var o8, o9, pa, pb, pc, K, L, N, dP, dQ, dR, dS, e9, pd, pe, pf int32
	var pg, fa, fb, fc, dT, dU, dV, dW, dX, cW, ph, cv, U, V, W, X int32
	var pi, z, A, B, fd, pj, fe, ff, fg, dY, fh, fi, fj, fk, dZ, d0 int32
	var a1, a2, a3, a4, a5, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu int32
	var pv, pw, px, aG, aH, aI, aJ, aK, fl, py, Y, Z, aa, ab, d1, d2 int32
	var d3, d4, d5, fm, fn, fo, fp, fq, fr, pz, i, j, pA, q, r, s int32
	var t, pB, cX, cY, cZ, c0, c1, c2, pC, l, n, o, p, pD, pE, pF int32
	var pG, pH, pI, pJ, pK, ae, ac, af, ag, ah, ai, aj, ak, pL, pM, c3 int32
	var c4, c5, c6, c7, c8, c9, pN, pO, da, bu, db, bv, bw, dc, pP, pQ int32
	var pR, pS, pT, pU, aL, aM, aN, pV, pW, bx, by, bz, d6, pX, pY, ap int32
	var B7, B8, B9, fs, ft, pZ, p0, p1, p2, d, c, e, Ca, p3, Cb, Cc int32
	var fu, p4, d7, Cd, p5, p6, Ce, Cf, Cg, Ch, aO, Ci, Cj, p7, fv, fw int32
	var Ck int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = qh, xi, xy, xM, yd, yE, yV, zc, zw, z0, Ae, As, B0
	p8 = m.G0
	b = p8 - 256
	m.G0 = b
	p9 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[75])))
	if fx == 0 {
		goto cf
	}
	if fx != l0 {
		goto cg
	}
	fv = 0
	fw = b
T:
	m.G0 = fw + 256
	return fv
cf:
	fy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fy {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fy + 1
ch:
	fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[75]))) = l0
	dd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[76]))) = dd
	de = 0
	if dd == de {
		ap = de
		goto k
	}
	fA = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fA {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fA + 1
ci:
	fB = m.G1
	fC = m.Env.PyImport_AddModuleRef(m, fB+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[77]))) = fC
	if fC == 0 {
		ap = de
		goto k
	}
	fD = m.G1
	fE = m.Env.PyImport_AddModuleRef(m, fD+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[78]))) = fE
	if fE == 0 {
		ap = de
		goto k
	}
	fF = 0
	d8 = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[75])))
	qe = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[77])))
	qf = m.Env.PyObject_SetAttrString(m, qd, d8+76223, qe)
	a = m.M
	if qf < fF {
		ap = fF
		goto k
	}
	qg = m.G7
	d9 = *(*int32)(unsafe.Add(a, uint32(qg)))
	if d9&-65536 == 51314688 {
		goto cj
	}
	fG = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(d9) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(d9)>>(uint(fG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ea = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ea + 18985
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ea + 49329
	fH = b + 48
	qh = m.Env.PyOS_snprintf(m, fH, int32(200), ea+66380, b+fG)
	a = m.M
	fI = 1
	eb = 0
	qi = m.Env.PyErr_WarnEx(m, eb, fH, fI)
	a = m.M
	if qi < eb {
		d = fI
		c = b
		e = eb
		goto a
	}
cj:
	ec = 0
	qj = m.G1
	fJ = m.Env.PyTuple_New(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[79]))) = fJ
	if fJ == ec {
		ap = ec
		goto k
	}
	ed = 0
	fK = m.G1
	fL = m.Env.PyBytes_FromStringAndSize(m, fK+95378, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[80]))) = fL
	if fL == ed {
		ap = ed
		goto k
	}
	ee = 0
	fM = m.G1
	fN = m.Env.PyUnicode_FromStringAndSize(m, fM+95378, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[81]))) = fN
	if fN == ee {
		ap = ee
		goto k
	}
	ef = 0
	O = m.Env.PyBytes_FromStringAndSize(m, ef, int32(8960))
	a = m.M
	if O == ef {
		d = 1
		c = b
		e = ef
		goto a
	}
	cw = O + 16
	fO = 0
	fP = fO
	eg = fO
ck:
	qk = m.G1
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(qk+174144+eg))))
	bA = fP
	df = ql | 65280
	a6 = eg + 1
cl:
	if df&1 == 0 {
		goto cm
	}
	qm = m.G1
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm+174144+a6))))
	*(*uint8)(unsafe.Add(a, uint32(cw+bA))) = uint8(qn)
	fQ = 1
	dh = bA + fQ
	di = a6 + fQ
cn:
	if 8960 <= uint32(dh) {
		goto co
	}
	if df&512 == 0 {
		fP = dh
		eg = di
		goto ck
	}
	bA = dh
	df = int32(uint32(df) >> 1)
	a6 = di
	goto cl
cg:
	qa = m.G1
	qb = m.G6
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	m.Env.PyErr_SetString(m, qc, qa+89904)
	a = m.M
	fv = -1
	fw = b
	goto T
m:
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[75])))
	if Cj != 0 {
		goto cp
	}
	p7 = -1
cq:
	fv = p7
	fw = aO
	goto T
a:
	Ca = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[75])))
	if p3 == 0 {
		goto cr
	}
	Cb = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[76])))
	if e^1|base.B2i32(Cc == 0) != 0 {
		d7 = p3
		goto cs
	}
	fu = m.G1
	Fn2863(m, fu+18980, d, fu+2139)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[75])))
	if p4 == 0 {
		aO = c
		goto m
	}
	d7 = p4
cs:
	Cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[75]))) = 0
	p5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < p5 {
		aO = c
		goto m
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = p6
	if p6 != 0 {
		aO = c
		goto m
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	aO = c
	goto m
U:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d = p1
	c = b
	e = p2
	goto a
ct:
	B7 = m.G1
	B8 = m.G6
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	m.Env.PyErr_SetString(m, B9, B7+64509)
	a = m.M
	fs = 1
	ft = 0
	pZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pZ {
		d = fs
		c = b
		e = ft
		goto a
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = p0
	if p0 != 0 {
		d = fs
		c = b
		e = ft
		goto a
	}
	p1 = fs
	p2 = ft
	goto U
k:
	d = 1
	c = b
	e = ap
	goto a
co:
	if di != 5948 {
		goto ct
	}
	el = 0
	em = el
	dj = el
	en = el
cu:
	qr = m.G1
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(qr+172560+dj))))
	fU = qs & 127
	fV = 0
	dk = m.Env.PyUnicode_DecodeUTF8(m, cw+em, fU, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dk
	if dk == fV {
		dl = dk
		goto V
	}
	if uint32(en) < 53 {
		dl = dk
		goto V
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dl = qt
V:
	if dl != 0 {
		goto cv
	}
	fW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fW {
		goto W
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fX
	if fX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	d = 1
	c = b
	e = 0
	goto a
cm:
	fR = a6 + 2
	qo = m.G1
	fS = qo + 174144 + a6
	fT = int32(*(*int8)(unsafe.Add(a, uint32(fS))))
	eh = fT & 255
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(fS+1))))
	if fT <= -1 {
		goto cw
	}
	ei = fR
	dg = cx
	ej = eh
X:
	ek = dg + 3
	if ek == 0 {
		goto cx
	}
	base.MemoryCopy(m, cw+bA, cw+(bA-(ej+dg))+-3, ek)
cx:
	dh = ek + bA
	di = ei
	goto cn
cw:
	if !(base.I32_extend8_s(cx) < 0) {
		ei = fR
		dg = cx & 31
		ej = cx<<2&384 + eh
		goto X
	}
	qp = m.G1
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(qp+174144+a6+2))))
	ei = a6 + 3
	dg = qq
	ej = cx<<7&16256 + eh
	goto X
cy:
	eo = fY
	dm = -52
cz:
	f0 = m.G1
	qv = int32(*(*uint16)(unsafe.Add(a, uint32(f0+174080+dm+52))))
	f1 = qv & 2047
	f2 = m.Env.PyBytes_FromStringAndSize(m, cw+eo, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0+836948+dm+1860))) = f2
	if f2 != 0 {
		goto cA
	}
	ep = 1
	eq = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f3 {
		d = ep
		c = b
		e = eq
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f4
	if f4 == 0 {
		p1 = ep
		p2 = eq
		goto U
	}
	d = ep
	c = b
	e = eq
	goto a
cv:
	qu = m.G1
	*(*int32)(unsafe.Add(a, uint32(qu+836948+dj+288))) = dl
	fY = em + fU
	fZ = en + 1
	if fZ != 380 {
		em = fY
		dj = dj + 4
		en = fZ
		goto cu
	}
	goto cy
cB:
	f6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f6 {
		goto Y
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f7
	if f7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	er = 288
cC:
	es = 0
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw+836948+er)))
	qy = m.Env.PyObject_Hash(m, qx)
	a = m.M
	if qy == -1 {
		ap = es
		goto k
	}
	f8 = er + 4
	if f8 != 1860 {
		er = f8
		goto cC
	}
	et = 1
	qz = m.G1
	f9 = m.Env.PyLong_FromLong(m, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[82]))) = f9
	if f9 == 0 {
		d = et
		c = b
		e = es
		goto a
	}
	qA = m.G1
	ga = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[83]))) = ga
	if ga == 0 {
		d = et
		c = b
		e = es
		goto a
	}
	qB = m.Env.PyErr_Occurred(m)
	a = m.M
	if qB != 0 {
		goto f
	}
	gb = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gb == 0 {
		goto v
	}
	qC = m.G1
	cy = m.Env.PyUnicode_FromStringAndSize(m, qC+82819, int32(9))
	a = m.M
	if cy == 0 {
		goto v
	}
	cz = m.Env.PyObject_GetItem(m, gb, cy)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gc {
		goto Z
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = gd
	if gd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
Z:
	if cz == 0 {
		goto v
	}
	ge = m.Env.PyObject_IsTrue(m, cz)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gf {
		goto aa
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gg
	if gg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aa:
	if ge == -1 {
		goto v
	}
	qD = m.G1
	*(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[84]))) = ge
cD:
	qG = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = qG
	gi = 1
	cA = m.Env.PyTuple_Pack(m, gi, b)
	a = m.M
	if cA == 0 {
		goto cE
	}
	gj = m.G1
	gk = Fn2846(m, 0, gj+675536, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[85]))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gl {
		gn = gk
		goto cF
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gm
	if gm != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cG:
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[85])))
	gn = qI
cF:
	if gn != 0 {
		goto cH
	}
cE:
	qJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qJ != 0 {
		ap = gi
		goto k
	}
cH:
	qK = m.Env.PyErr_Occurred(m)
	a = m.M
	if qK != 0 {
		goto f
	}
	eu = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[85])))
	gp = Fn2846(m, qL, eu+675624, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[86]))) = gp
	if gp != 0 {
		goto cI
	}
	qM = m.Env.PyErr_Occurred(m)
	a = m.M
	if qM != 0 {
		goto f
	}
cI:
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[87])))
	if qO == 0 {
		goto cJ
	}
	ev = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[75])))
	qQ = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[88])))
	qR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[89])))
	qS = m.Env.PyObject_SetAttr(m, qP, qQ, qR)
	a = m.M
	if qS < 0 {
		goto f
	}
cJ:
	ew = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ew == 0 {
		goto f
	}
	qT = m.G1
	qU = m.Env.PyDict_GetItemString(m, ew, qT+18985)
	a = m.M
	if qU != 0 {
		goto cK
	}
	gq = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[75])))
	qW = m.Env.PyDict_SetItemString(m, ew, gq+18985, qV)
	a = m.M
	if qW < 0 {
		goto f
	}
cK:
	qX = Fn2847(m)
	a = m.M
	if qX < 0 {
		goto f
	}
	qY = Fn2848(m)
	a = m.M
	if qY < 0 {
		goto f
	}
	qZ = Fn2849(m)
	a = m.M
	if qZ < 0 {
		goto f
	}
	q0 = Fn2850(m)
	a = m.M
	if q0 < 0 {
		goto f
	}
	q1 = Fn2851(m)
	a = m.M
	if q1 < 0 {
		goto f
	}
	q2 = Fn2852(m)
	a = m.M
	if q2 < 0 {
		goto f
	}
	q3 = Fn2853(m)
	a = m.M
	if q3 < 0 {
		goto f
	}
	q4 = Fn2854(m)
	a = m.M
	if q4 < 0 {
		goto f
	}
	dn = 0
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[90])))
	bB = Fn2855(m, q6, dn, dn)
	a = m.M
	if bB == dn {
		goto f
	}
	gr = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[76])))
	q8 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[90])))
	q9 = m.Env.PyDict_SetItem(m, q7, q8, bB)
	a = m.M
	if 0 <= q9 {
		goto cL
	}
	q = 1
	r = bB
	s = dn
	t = 0
d:
	pB = 0
	cX = q
	cY = r
	cZ = s
	c0 = pB
	c1 = pB
	c2 = t
w:
	pC = 0
	ae = cX
	ac = cY
	af = pC
	ag = cZ
	ah = c0
	ai = pC
	aj = c1
	ak = c2
l:
	pL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < pL {
		goto ab
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = pM
	if pM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	if ai == 0 {
		da = ae
		bu = af
		db = ag
		bv = ah
		bw = aj
		dc = ak
		goto C
	}
	c3 = ae
	c4 = af
	c5 = ag
	c6 = ah
	c7 = ai
	c8 = aj
	c9 = ak
ac:
	pN = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < pN {
		da = c3
		bu = c4
		db = c5
		bv = c6
		bw = c8
		dc = c9
		goto C
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = pO
	if pO != 0 {
		da = c3
		bu = c4
		db = c5
		bv = c6
		bw = c8
		dc = c9
		goto C
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	da = c3
	bu = c4
	db = c5
	bv = c6
	bw = c8
	dc = c9
C:
	if bu == 0 {
		goto D
	}
	pP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < pP {
		goto D
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = pQ
	if pQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
D:
	if bw == 0 {
		goto E
	}
	pR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pR {
		goto E
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = pS
	if pS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
E:
	if bv == 0 {
		goto F
	}
	pT = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pT {
		goto F
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pU
	if pU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
F:
	if dc == 0 {
		bx = da
		by = b
		bz = db
		goto G
	}
	aL = da
	aM = db
	aN = dc
q:
	pV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < pV {
		bx = aL
		by = b
		bz = aM
		goto G
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = pW
	if pW != 0 {
		bx = aL
		by = b
		bz = aM
		goto G
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	bx = aL
	by = b
	bz = aM
G:
	d6 = 1
	if bz == 0 {
		d = bx
		c = by
		e = d6
		goto a
	}
	pX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pX {
		d = bx
		c = by
		e = d6
		goto a
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pY
	if pY != 0 {
		d = bx
		c = by
		e = d6
		goto a
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	d = bx
	c = by
	e = d6
	goto a
cA:
	f5 = dm + 4
	if f5 != 0 {
		eo = eo + f1
		dm = f5
		goto cz
	}
	goto cB
f:
	ap = 1
	goto k
v:
	gh = 1
	qE = m.G1
	*(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[84]))) = gh
	qF = m.Env.PyErr_Occurred(m)
	a = m.M
	if qF != 0 {
		ap = gh
		goto k
	}
	goto cD
ad:
	pK = 0
	ae = pE
	ac = pF
	af = pK
	ag = pG
	ah = pK
	ai = pH
	aj = pI
	ak = pJ
	goto l
c:
	pD = 0
	pE = l
	pF = n
	pG = pD
	pH = o
	pI = p
	pJ = pD
	goto ad
cL:
	gs = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gs {
		goto ae
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gt
	if gt != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ae:
	ex = 1
	ey = 0
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[91])))
	bC = Fn2855(m, rb, ey, ey)
	a = m.M
	if bC == 0 {
		d = 2
		c = b
		e = ex
		goto a
	}
	gu = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[76])))
	rd = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[92])))
	re = m.Env.PyDict_SetItem(m, rc, rd, bC)
	a = m.M
	if !(0 <= re) {
		q = 2
		r = bC
		s = ey
		t = 0
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gv {
		goto af
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gw
	if gw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
af:
	ez = 0
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[93])))
	bD = Fn2855(m, rg, ez, ez)
	a = m.M
	if bD == 0 {
		d = 3
		c = b
		e = ex
		goto a
	}
	gx = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[76])))
	ri = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[93])))
	rj = m.Env.PyDict_SetItem(m, rh, ri, bD)
	a = m.M
	if !(0 <= rj) {
		q = 3
		r = bD
		s = ez
		t = 0
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gy {
		goto ag
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gz
	if gz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ag:
	do = 0
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[94])))
	bE = Fn2855(m, rl, do, do)
	a = m.M
	if bE == 0 {
		d = 4
		c = b
		e = ex
		goto a
	}
	gA = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[76])))
	rn = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[94])))
	ro = m.Env.PyDict_SetItem(m, rm, rn, bE)
	a = m.M
	if !(0 <= ro) {
		q = 4
		r = bE
		s = do
		t = 0
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gB {
		goto ah
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gC
	if gC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ah:
	gD = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rp
	dp = 1
	rq = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[96])))
	a7 = Fn2855(m, rq, b+48, dp)
	a = m.M
	if a7 == 0 {
		d = 5
		c = b
		e = dp
		goto a
	}
	gE = 5
	rr = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[95])))
	bF = Fn2856(m, a7, gF)
	a = m.M
	if bF == 0 {
		q = gE
		r = a7
		s = do
		t = 0
		goto d
	}
	gG = 0
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[76])))
	ru = m.Env.PyDict_SetItem(m, rt, gF, bF)
	a = m.M
	if ru < gG {
		l = gE
		n = a7
		o = bF
		p = gG
		goto c
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gH {
		goto ai
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gI
	if gI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ai:
	gJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gJ {
		goto aj
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gK
	if gK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aj:
	eA = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rv
	rw = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rw
	rx = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[99])))
	aq = Fn2855(m, rx, b+48, 2)
	a = m.M
	if aq == 0 {
		d = 6
		c = b
		e = dp
		goto a
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[98])))
	dq = 6
	gN = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[97])))
	bG = Fn2856(m, aq, gN)
	a = m.M
	if bG == 0 {
		i = dq
		j = aq
		goto b
	}
	gO = 0
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[76])))
	rA = m.Env.PyDict_SetItem(m, rz, gN, bG)
	a = m.M
	if rA < gO {
		Y = dq
		Z = aq
		aa = bG
		ab = gO
		goto h
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gP {
		goto ak
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gQ
	if gQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ak:
	bH = Fn2856(m, aq, gM)
	a = m.M
	if bH == 0 {
		i = dq
		j = aq
		goto b
	}
	gR = 0
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[76])))
	rD = m.Env.PyDict_SetItem(m, rC, gM, bH)
	a = m.M
	if rD < gR {
		l = dq
		n = aq
		o = bH
		p = gR
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gS {
		goto al
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gT
	if gT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
al:
	gU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gU {
		goto am
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gV
	if gV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	dr = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rE
	rF = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rF
	rG = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rG
	rH = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[103])))
	P = Fn2855(m, rH, b+48, 3)
	a = m.M
	if P != 0 {
		goto cM
	}
	d = 7
	c = b
	e = dp
	goto a
b:
	pA = 0
	q = i
	r = j
	s = pA
	t = pA
	goto d
H:
	pz = 0
	ae = fm
	ac = fn
	af = pz
	ag = fo
	ah = fp
	ai = fq
	aj = pz
	ak = fr
	goto l
x:
	fm = d1
	fn = d2
	fo = d3
	fp = 0
	fq = d4
	fr = d5
	goto H
h:
	d1 = Y
	d2 = Z
	d3 = 0
	d4 = aa
	d5 = ab
	goto x
cM:
	eB = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[102])))
	gX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[101])))
	bI = 7
	gY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[100])))
	bJ = Fn2856(m, P, gY)
	a = m.M
	if bJ == 0 {
		i = bI
		j = P
		goto b
	}
	gZ = 0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[76])))
	rK = m.Env.PyDict_SetItem(m, rJ, gY, bJ)
	a = m.M
	if rK < gZ {
		Y = bI
		Z = P
		aa = bJ
		ab = gZ
		goto h
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g0 {
		goto an
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g1
	if g1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
an:
	bK = Fn2856(m, P, gX)
	a = m.M
	if bK == 0 {
		i = bI
		j = P
		goto b
	}
	g2 = 0
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[76])))
	rN = m.Env.PyDict_SetItem(m, rM, gX, bK)
	a = m.M
	if rN < g2 {
		Y = bI
		Z = P
		aa = bK
		ab = g2
		goto h
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto ao
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ao:
	bL = Fn2856(m, P, gW)
	a = m.M
	if bL == 0 {
		i = bI
		j = P
		goto b
	}
	g5 = 0
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[76])))
	rQ = m.Env.PyDict_SetItem(m, rP, gW, bL)
	a = m.M
	if rQ < g5 {
		l = bI
		n = P
		o = bL
		p = g5
		goto c
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g6 {
		goto ap
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g7
	if g7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ap:
	g8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g8 {
		goto aq
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g9
	if g9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aq:
	ha = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rR
	bM = 1
	rS = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[105])))
	a8 = Fn2855(m, rS, b+48, bM)
	a = m.M
	if a8 == 0 {
		d = 9
		c = b
		e = bM
		goto a
	}
	hb = 9
	rT = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[104])))
	bN = Fn2856(m, a8, hc)
	a = m.M
	if bN == 0 {
		i = hb
		j = a8
		goto b
	}
	hd = 0
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[76])))
	rW = m.Env.PyDict_SetItem(m, rV, hc, bN)
	a = m.M
	if rW < hd {
		l = hb
		n = a8
		o = bN
		p = hd
		goto c
	}
	he = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < he {
		goto ar
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hf
	if hf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ar:
	hg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hg {
		goto as
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hh
	if hh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
as:
	a9 = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rX
	rY = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rZ
	r0 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r0
	r1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r2
	r3 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[112])))
	bO = Fn2855(m, r3, b+48, 6)
	a = m.M
	if bO == 0 {
		d = 10
		c = b
		e = bM
		goto a
	}
	bP = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r4
	r5 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r5
	r6 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r6
	r7 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r9
	eC = 0
cN:
	hi = *(*int32)(unsafe.Add(a, uint32(b+48+eC)))
	bQ = Fn2856(m, bO, hi)
	a = m.M
	if bQ == 0 {
		goto at
	}
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[76])))
	sc = m.Env.PyDict_SetItem(m, sb, hi, bQ)
	a = m.M
	if sc < 0 {
		goto at
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hj {
		goto au
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hk
	if hk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
au:
	hl = eC + 4
	if hl != 24 {
		eC = hl
		goto cN
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hm {
		goto av
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hn
	if hn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
av:
	eD = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sd
	se = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = se
	sf = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[115])))
	ar = Fn2855(m, sf, b+48, 2)
	a = m.M
	if ar != 0 {
		goto cO
	}
	d = 18
	c = b
	e = bM
	goto a
aw:
	q = 50
	r = g
	s = 0
	t = py
	goto d
n:
	fl = 0
	ae = aG
	ac = aH
	af = aI
	ag = fl
	ah = fl
	ai = aJ
	aj = fl
	ak = aK
	goto l
ax:
	px = 0
	ae = pr
	ac = ps
	af = pt
	ag = px
	ah = px
	ai = pu
	aj = pv
	ak = pw
	goto l
ay:
	ae = 56
	ac = g
	af = D
	ag = 0
	ah = aQ
	ai = h
	aj = al
	ak = jM
	goto l
az:
	ae = 56
	ac = g
	af = D
	ag = 0
	ah = aQ
	ai = h
	aj = al
	ak = bi
	goto l
aA:
	pq = 0
	ae = pk
	ac = pl
	af = pm
	ag = pn
	ah = pq
	ai = po
	aj = pp
	ak = pq
	goto l
o:
	pk = a1
	pl = a2
	pm = a3
	pn = 0
	po = a4
	pp = a5
	goto aA
y:
	aG = 53
	aH = g
	aI = dZ
	aJ = h
	aK = d0
	goto n
I:
	d1 = fh
	d2 = fi
	d3 = fj
	d4 = fk
	d5 = 0
	goto x
z:
	fh = dY
	fi = g
	fj = 0
	fk = h
	goto I
J:
	q = fe
	r = ff
	s = 0
	t = fg
	goto d
aB:
	aG = 71
	aH = v
	aI = I
	aJ = H
	aK = pj
	goto n
e:
	fd = 0
	cX = z
	cY = A
	cZ = fd
	c0 = B
	c1 = fd
	c2 = fd
	goto w
i:
	pi = 0
	fm = U
	fn = V
	fo = pi
	fp = W
	fq = X
	fr = pi
	goto H
r:
	U = 89
	V = f
	W = cv
	X = ad
	goto i
u:
	ph = 0
	q = cW
	r = f
	s = ph
	t = ph
	goto d
A:
	cX = dT
	cY = dU
	cZ = dV
	c0 = 0
	c1 = dW
	c2 = dX
	goto w
K:
	dT = fa
	dU = f
	dV = fb
	dW = fc
	dX = 0
	goto A
aC:
	fa = pf
	fb = pg
	fc = 0
	goto K
aD:
	q = pd
	r = f
	s = pe
	t = 0
	goto d
B:
	e9 = 0
	cX = dQ
	cY = dR
	cZ = e9
	c0 = dS
	c1 = e9
	c2 = e9
	goto w
g:
	dP = 0
	c3 = K
	c4 = L
	c5 = dP
	c6 = dP
	c7 = N
	c8 = dP
	c9 = dP
	goto ac
aE:
	pc = 0
	fm = o8
	fn = o9
	fo = pc
	fp = pa
	fq = pb
	fr = pc
	goto H
aF:
	aL = 223
	aM = 0
	aN = az
	goto q
s:
	e8 = 0
	c3 = 223
	c4 = cu
	c5 = e8
	c6 = e8
	c7 = R
	c8 = e8
	c9 = az
	goto ac
L:
	aL = 535
	aM = 0
	aN = aE
	goto q
j:
	aL = 577
	aM = 0
	aN = u
	goto q
p:
	o7 = 0
	cX = e7
	cY = k
	cZ = o7
	c0 = a0
	c1 = o7
	c2 = u
	goto w
t:
	dT = e7
	dU = k
	dV = 0
	dW = ct
	dX = u
	goto A
aG:
	dT = e7
	dU = k
	dV = 0
	dW = oR
	dX = u
	goto A
aH:
	fh = 19
	fi = bT
	fj = 0
	fk = bV
	goto I
at:
	fh = 10
	fi = bO
	fj = 0
	fk = bQ
	goto I
cO:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[114])))
	ds = 18
	hq = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[113])))
	bR = Fn2856(m, ar, hq)
	a = m.M
	if bR == 0 {
		i = ds
		j = ar
		goto b
	}
	hr = 0
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[76])))
	si = m.Env.PyDict_SetItem(m, sh, hq, bR)
	a = m.M
	if si < hr {
		Y = ds
		Z = ar
		aa = bR
		ab = hr
		goto h
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hs {
		goto aI
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ht
	if ht != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aI:
	bS = Fn2856(m, ar, hp)
	a = m.M
	if bS == 0 {
		i = ds
		j = ar
		goto b
	}
	hu = 0
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[76])))
	sl = m.Env.PyDict_SetItem(m, sk, hp, bS)
	a = m.M
	if sl < hu {
		l = ds
		n = ar
		o = bS
		p = hu
		goto c
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hv {
		goto aJ
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hw
	if hw != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aJ:
	hx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hx {
		goto aK
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hy
	if hy != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aK:
	ba = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sn
	so = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = so
	sp = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[122])))
	bT = Fn2855(m, ss, b+48, 6)
	a = m.M
	if bT == 0 {
		d = 19
		c = b
		e = bM
		goto a
	}
	bU = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = st
	su = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = su
	sv = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sv
	sw = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sx
	sy = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sy
	eE = 0
cP:
	hz = *(*int32)(unsafe.Add(a, uint32(b+48+eE)))
	bV = Fn2856(m, bT, hz)
	a = m.M
	if bV == 0 {
		goto aH
	}
	sz = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[76])))
	sB = m.Env.PyDict_SetItem(m, sA, hz, bV)
	a = m.M
	if sB < 0 {
		goto aH
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hA {
		goto aL
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hB
	if hB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aL:
	hC = eE + 4
	if hC != 24 {
		eE = hC
		goto cP
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hD {
		goto aM
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hE
	if hE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aM:
	dt = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sC
	Ck = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = Ck
	sD = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = sD
	sE = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[126])))
	F = Fn2855(m, sE, b+48, 4)
	a = m.M
	if F == 0 {
		d = 27
		c = b
		e = bM
		goto a
	}
	du = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[125])))
	hG = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[127])))
	hH = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[124])))
	aP = 27
	hI = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[123])))
	bW = Fn2856(m, F, hI)
	a = m.M
	if bW == 0 {
		i = aP
		j = F
		goto b
	}
	hJ = 0
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[76])))
	sH = m.Env.PyDict_SetItem(m, sG, hI, bW)
	a = m.M
	if sH < hJ {
		Y = aP
		Z = F
		aa = bW
		ab = hJ
		goto h
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hK {
		goto aN
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hL
	if hL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aN:
	bX = Fn2856(m, F, hH)
	a = m.M
	if bX == 0 {
		i = aP
		j = F
		goto b
	}
	hM = 0
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[76])))
	sK = m.Env.PyDict_SetItem(m, sJ, hH, bX)
	a = m.M
	if sK < hM {
		Y = aP
		Z = F
		aa = bX
		ab = hM
		goto h
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hN {
		goto aO
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hO
	if hO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aO:
	bY = Fn2856(m, F, hG)
	a = m.M
	if bY == 0 {
		i = aP
		j = F
		goto b
	}
	hP = 0
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[76])))
	sN = m.Env.PyDict_SetItem(m, sM, hG, bY)
	a = m.M
	if sN < hP {
		Y = aP
		Z = F
		aa = bY
		ab = hP
		goto h
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hQ {
		goto aP
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hR
	if hR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aP:
	bZ = Fn2856(m, F, hF)
	a = m.M
	if bZ == 0 {
		i = aP
		j = F
		goto b
	}
	hS = 0
	sO = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[76])))
	sQ = m.Env.PyDict_SetItem(m, sP, hF, bZ)
	a = m.M
	if sQ < hS {
		l = aP
		n = F
		o = bZ
		p = hS
		goto c
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hT {
		goto aQ
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hU
	if hU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aQ:
	hV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hV {
		goto aR
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hW
	if hW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aR:
	hX = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sR
	hY = 1
	sS = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[129])))
	bb = Fn2855(m, sS, b+48, hY)
	a = m.M
	if bb == 0 {
		d = 33
		c = b
		e = hY
		goto a
	}
	hZ = 33
	sT = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[128])))
	b0 = Fn2856(m, bb, h0)
	a = m.M
	if b0 == 0 {
		i = hZ
		j = bb
		goto b
	}
	h1 = 0
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[76])))
	sW = m.Env.PyDict_SetItem(m, sV, h0, b0)
	a = m.M
	if sW < h1 {
		l = hZ
		n = bb
		o = b0
		p = h1
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h2 {
		goto aS
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h3
	if h3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aS:
	h4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h4 {
		goto aT
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = h5
	if h5 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aT:
	h6 = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sX
	eF = 1
	sY = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[131])))
	bc = Fn2855(m, sY, b+48, eF)
	a = m.M
	if bc == 0 {
		d = 34
		c = b
		e = eF
		goto a
	}
	h7 = 34
	sZ = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[130])))
	b1 = Fn2856(m, bc, h8)
	a = m.M
	if b1 == 0 {
		i = h7
		j = bc
		goto b
	}
	h9 = 0
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[76])))
	s2 = m.Env.PyDict_SetItem(m, s1, h8, b1)
	a = m.M
	if s2 < h9 {
		l = h7
		n = bc
		o = b1
		p = h9
		goto c
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ia {
		goto aU
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ib
	if ib != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aU:
	ic = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ic {
		goto aV
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = id
	if id != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aV:
	eG = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s3
	s4 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s4
	s5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[134])))
	as = Fn2855(m, s5, b+48, 2)
	a = m.M
	if as == 0 {
		d = 35
		c = b
		e = eF
		goto a
	}
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[133])))
	dv = 35
	ih = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[132])))
	b2 = Fn2856(m, as, ih)
	a = m.M
	if b2 == 0 {
		i = dv
		j = as
		goto b
	}
	ii = 0
	s6 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[76])))
	s8 = m.Env.PyDict_SetItem(m, s7, ih, b2)
	a = m.M
	if s8 < ii {
		Y = dv
		Z = as
		aa = b2
		ab = ii
		goto h
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ij {
		goto aW
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ik
	if ik != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aW:
	b3 = Fn2856(m, as, ig)
	a = m.M
	if b3 == 0 {
		i = dv
		j = as
		goto b
	}
	il = 0
	s9 = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[76])))
	tb = m.Env.PyDict_SetItem(m, ta, ig, b3)
	a = m.M
	if tb < il {
		l = dv
		n = as
		o = b3
		p = il
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < im {
		goto aX
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = in
	if in != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aX:
	io = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < io {
		goto aY
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ip
	if ip != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aY:
	iq = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tc
	eH = 1
	td = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[136])))
	bd = Fn2855(m, td, b+48, eH)
	a = m.M
	if bd == 0 {
		d = 36
		c = b
		e = eH
		goto a
	}
	ir = 36
	te = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[135])))
	b4 = Fn2856(m, bd, is)
	a = m.M
	if b4 == 0 {
		i = ir
		j = bd
		goto b
	}
	it = 0
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[76])))
	th = m.Env.PyDict_SetItem(m, tg, is, b4)
	a = m.M
	if th < it {
		l = ir
		n = bd
		o = b4
		p = it
		goto c
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iu {
		goto aZ
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iv
	if iv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aZ:
	iw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iw {
		goto a0
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ix
	if ix != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a0:
	eI = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ti
	tj = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[139])))
	at = Fn2855(m, tk, b+48, 2)
	a = m.M
	if at == 0 {
		d = 37
		c = b
		e = eH
		goto a
	}
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[138])))
	dw = 37
	iA = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[137])))
	b5 = Fn2856(m, at, iA)
	a = m.M
	if b5 == 0 {
		i = dw
		j = at
		goto b
	}
	iB = 0
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[76])))
	tn = m.Env.PyDict_SetItem(m, tm, iA, b5)
	a = m.M
	if tn < iB {
		Y = dw
		Z = at
		aa = b5
		ab = iB
		goto h
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iC {
		goto a1
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iD
	if iD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
a1:
	b6 = Fn2856(m, at, iz)
	a = m.M
	if b6 == 0 {
		i = dw
		j = at
		goto b
	}
	iE = 0
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[76])))
	tq = m.Env.PyDict_SetItem(m, tp, iz, b6)
	a = m.M
	if tq < iE {
		l = dw
		n = at
		o = b6
		p = iE
		goto c
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iF {
		goto a2
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iG
	if iG != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
a2:
	iH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iH {
		goto a3
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iI
	if iI != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a3:
	iJ = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tr
	iK = 1
	ts = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[141])))
	be = Fn2855(m, ts, b+48, iK)
	a = m.M
	if be == 0 {
		d = 38
		c = b
		e = iK
		goto a
	}
	iL = 38
	tt = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[140])))
	b7 = Fn2856(m, be, iM)
	a = m.M
	if b7 == 0 {
		i = iL
		j = be
		goto b
	}
	iN = 0
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[76])))
	tw = m.Env.PyDict_SetItem(m, tv, iM, b7)
	a = m.M
	if tw < iN {
		l = iL
		n = be
		o = b7
		p = iN
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iO {
		goto a4
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iP
	if iP != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a4:
	iQ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iQ {
		goto a5
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iR
	if iR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a5:
	iS = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tx
	dx = 1
	ty = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[143])))
	bf = Fn2855(m, ty, b+48, dx)
	a = m.M
	if bf == 0 {
		d = 39
		c = b
		e = dx
		goto a
	}
	iT = 39
	tz = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[142])))
	b8 = Fn2856(m, bf, iU)
	a = m.M
	if b8 == 0 {
		i = iT
		j = bf
		goto b
	}
	iV = 0
	tA = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[76])))
	tC = m.Env.PyDict_SetItem(m, tB, iU, b8)
	a = m.M
	if tC < iV {
		l = iT
		n = bf
		o = b8
		p = iV
		goto c
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iW {
		goto a6
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iX
	if iX != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
a6:
	iY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iY {
		goto a7
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iZ
	if iZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a7:
	eJ = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[146])))
	au = Fn2855(m, tF, b+48, 2)
	a = m.M
	if au == 0 {
		d = 40
		c = b
		e = dx
		goto a
	}
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[145])))
	dy = 40
	i2 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[144])))
	b9 = Fn2856(m, au, i2)
	a = m.M
	if b9 == 0 {
		i = dy
		j = au
		goto b
	}
	i3 = 0
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[76])))
	tI = m.Env.PyDict_SetItem(m, tH, i2, b9)
	a = m.M
	if tI < i3 {
		Y = dy
		Z = au
		aa = b9
		ab = i3
		goto h
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < i4 {
		goto a8
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = i5
	if i5 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
a8:
	ca = Fn2856(m, au, i1)
	a = m.M
	if ca == 0 {
		i = dy
		j = au
		goto b
	}
	i6 = 0
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[76])))
	tL = m.Env.PyDict_SetItem(m, tK, i1, ca)
	a = m.M
	if tL < i6 {
		l = dy
		n = au
		o = ca
		p = i6
		goto c
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < i7 {
		goto a9
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = i8
	if i8 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
a9:
	i9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i9 {
		goto ba
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ja
	if ja != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ba:
	dz = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tM
	tN = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tN
	tO = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tO
	tP = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[150])))
	Q = Fn2855(m, tP, b+48, 3)
	a = m.M
	if Q == 0 {
		d = 41
		c = b
		e = dx
		goto a
	}
	eK = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[149])))
	jc = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[148])))
	cb = 41
	jd = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[147])))
	cc = Fn2856(m, Q, jd)
	a = m.M
	if cc == 0 {
		i = cb
		j = Q
		goto b
	}
	je = 0
	tQ = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[76])))
	tS = m.Env.PyDict_SetItem(m, tR, jd, cc)
	a = m.M
	if tS < je {
		Y = cb
		Z = Q
		aa = cc
		ab = je
		goto h
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jf {
		goto bb
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jg
	if jg != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bb:
	cd = Fn2856(m, Q, jc)
	a = m.M
	if cd == 0 {
		i = cb
		j = Q
		goto b
	}
	jh = 0
	tT = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[76])))
	tV = m.Env.PyDict_SetItem(m, tU, jc, cd)
	a = m.M
	if tV < jh {
		Y = cb
		Z = Q
		aa = cd
		ab = jh
		goto h
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ji {
		goto bc
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jj
	if jj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bc:
	ce = Fn2856(m, Q, jb)
	a = m.M
	if ce == 0 {
		i = cb
		j = Q
		goto b
	}
	jk = 0
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[76])))
	tY = m.Env.PyDict_SetItem(m, tX, jb, ce)
	a = m.M
	if tY < jk {
		l = cb
		n = Q
		o = ce
		p = jk
		goto c
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jl {
		goto bd
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jm
	if jm != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bd:
	jn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jn {
		goto be
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jo
	if jo != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
be:
	jp = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tZ
	jq = 1
	t0 = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[152])))
	bg = Fn2855(m, t0, b+48, jq)
	a = m.M
	if bg == 0 {
		d = 46
		c = b
		e = jq
		goto a
	}
	jr = 46
	t1 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[151])))
	cf = Fn2856(m, bg, js)
	a = m.M
	if cf == 0 {
		i = jr
		j = bg
		goto b
	}
	jt = 0
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[76])))
	t4 = m.Env.PyDict_SetItem(m, t3, js, cf)
	a = m.M
	if t4 < jt {
		l = jr
		n = bg
		o = cf
		p = jt
		goto c
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ju {
		goto bf
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jv
	if jv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bf:
	jw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jw {
		goto bg
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jx
	if jx != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bg:
	jy = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t5
	C = 1
	t6 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[154])))
	bh = Fn2855(m, t6, b+48, C)
	a = m.M
	if bh == 0 {
		d = 47
		c = b
		e = C
		goto a
	}
	jz = 47
	t7 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[153])))
	cg = Fn2856(m, bh, jA)
	a = m.M
	if cg == 0 {
		i = jz
		j = bh
		goto b
	}
	jB = 0
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[76])))
	ua = m.Env.PyDict_SetItem(m, t9, jA, cg)
	a = m.M
	if ua < jB {
		l = jz
		n = bh
		o = cg
		p = jB
		goto c
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jC {
		goto bh
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jD
	if jD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bh:
	jE = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jE {
		goto bi
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jF
	if jF != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bi:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		d = 50
		c = b
		e = C
		goto a
	}
	jG = 0
	jH = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[155])))
	uc = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[156])))
	ud = m.Env.PyDict_SetItem(m, g, ub, uc)
	a = m.M
	if ud < jG {
		py = jG
		goto aw
	}
	dA = 0
	jI = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[157])))
	uf = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[158])))
	ug = m.Env.PyDict_SetItem(m, g, ue, uf)
	a = m.M
	if ug < dA {
		py = dA
		goto aw
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		q = 53
		r = g
		s = 0
		t = dA
		goto d
	}
	dB = 54
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		Y = dB
		Z = g
		aa = h
		ab = dA
		goto h
	}
	jJ = 0
	jK = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[155])))
	ui = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[159])))
	uj = m.Env.PyDict_SetItem(m, D, uh, ui)
	a = m.M
	if uj < jJ {
		aG = dB
		aH = g
		aI = D
		aJ = h
		aK = jJ
		goto n
	}
	dC = 0
	jL = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[157])))
	ul = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[160])))
	um = m.Env.PyDict_SetItem(m, D, uk, ul)
	a = m.M
	if um < dC {
		aG = dB
		aH = g
		aI = D
		aJ = h
		aK = dC
		goto n
	}
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		aG = 56
		aH = g
		aI = D
		aJ = h
		aK = dC
		goto n
	}
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		pr = 56
		ps = g
		pt = D
		pu = h
		pv = al
		pw = dC
		goto ax
	}
	jM = 0
	jN = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[157])))
	uo = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[161])))
	up = m.Env.PyDict_SetItem(m, aQ, un, uo)
	a = m.M
	if up < jM {
		goto ay
	}
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		goto ay
	}
	jO = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[157])))
	ur = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[162])))
	us = m.Env.PyDict_SetItem(m, bi, uq, ur)
	a = m.M
	if us < 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	ch = Fn2857(m, b+48, 2)
	a = m.M
	if ch == 0 {
		goto az
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jP {
		goto bj
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jQ
	if jQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bj:
	jR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jR {
		goto bk
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jS
	if jS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bk:
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[163])))
	uv = m.Env.PyDict_SetItem(m, al, uu, ch)
	a = m.M
	if !(0 <= uv) {
		pk = 56
		pl = g
		pm = D
		pn = ch
		po = h
		pp = al
		goto aA
	}
	jT = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jT {
		goto bl
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jU
	if jU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bl:
	uw = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[164])))
	uy = m.Env.PyDict_SetItem(m, D, ux, al)
	a = m.M
	if uy < 0 {
		a1 = dB
		a2 = g
		a3 = D
		a4 = h
		a5 = al
		goto o
	}
	jV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jV {
		goto bm
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jW
	if jW != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bm:
	jX = 0
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[165])))
	uB = m.Env.PyDict_SetItem(m, h, uA, D)
	a = m.M
	if uB < jX {
		dZ = D
		d0 = jX
		goto y
	}
	jY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jY {
		goto bn
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jZ
	if jZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bn:
	eL = 58
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		dY = eL
		goto z
	}
	j0 = 0
	j1 = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[155])))
	uD = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[166])))
	uE = m.Env.PyDict_SetItem(m, av, uC, uD)
	a = m.M
	if uE < j0 {
		aG = eL
		aH = g
		aI = av
		aJ = h
		aK = j0
		goto n
	}
	j2 = 0
	j3 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[157])))
	uG = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[161])))
	uH = m.Env.PyDict_SetItem(m, av, uF, uG)
	a = m.M
	if uH < j2 {
		a1 = eL
		a2 = g
		a3 = av
		a4 = h
		a5 = j2
		goto o
	}
	j4 = 0
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[167])))
	uK = m.Env.PyDict_SetItem(m, h, uJ, av)
	a = m.M
	if uK < j4 {
		dZ = av
		d0 = j4
		goto y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < j5 {
		goto bo
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = j6
	if j6 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bo:
	eM = 59
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		dY = eM
		goto z
	}
	j7 = 0
	j8 = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[155])))
	uM = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[168])))
	uN = m.Env.PyDict_SetItem(m, aw, uL, uM)
	a = m.M
	if uN < j7 {
		aG = eM
		aH = g
		aI = aw
		aJ = h
		aK = j7
		goto n
	}
	j9 = 0
	ka = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[157])))
	uP = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[161])))
	uQ = m.Env.PyDict_SetItem(m, aw, uO, uP)
	a = m.M
	if uQ < j9 {
		a1 = eM
		a2 = g
		a3 = aw
		a4 = h
		a5 = j9
		goto o
	}
	kb = 0
	uR = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[157])))
	uT = m.Env.PyDict_SetItem(m, h, uS, aw)
	a = m.M
	if uT < kb {
		dZ = aw
		d0 = kb
		goto y
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kc {
		goto bp
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kd
	if kd != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bp:
	ke = 60
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		dY = ke
		goto z
	}
	kf = 0
	kg = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[155])))
	uV = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[169])))
	uW = m.Env.PyDict_SetItem(m, aR, uU, uV)
	a = m.M
	if uW < kf {
		a1 = ke
		a2 = g
		a3 = aR
		a4 = h
		a5 = kf
		goto o
	}
	kh = 0
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[170])))
	uZ = m.Env.PyDict_SetItem(m, h, uY, aR)
	a = m.M
	if uZ < kh {
		dZ = aR
		d0 = kh
		goto y
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ki {
		goto bq
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kj
	if kj != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bq:
	eN = 61
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		dY = eN
		goto z
	}
	kk = 0
	kl = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[155])))
	u1 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[171])))
	u2 = m.Env.PyDict_SetItem(m, ax, u0, u1)
	a = m.M
	if u2 < kk {
		aG = eN
		aH = g
		aI = ax
		aJ = h
		aK = kk
		goto n
	}
	km = 0
	kn = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[157])))
	u4 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[158])))
	u5 = m.Env.PyDict_SetItem(m, ax, u3, u4)
	a = m.M
	if u5 < km {
		a1 = eN
		a2 = g
		a3 = ax
		a4 = h
		a5 = km
		goto o
	}
	ko = 0
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[172])))
	u8 = m.Env.PyDict_SetItem(m, h, u7, ax)
	a = m.M
	if !(ko <= u8) {
		a1 = 53
		a2 = g
		a3 = ax
		a4 = h
		a5 = ko
		goto o
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kp {
		goto br
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kq
	if kq != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
br:
	kr = 0
	u9 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[173])))
	vb = m.Env.PyDict_SetItem(m, g, va, h)
	a = m.M
	if !(kr <= vb) {
		d1 = 50
		d2 = g
		d3 = 0
		d4 = h
		d5 = kr
		goto x
	}
	ks = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ks {
		goto bs
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kt
	if kt != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bs:
	eO = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vc
	vd = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vd
	ve = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ve
	ci = Fn2857(m, b+48, 3)
	a = m.M
	if ci == 0 {
		ku = 0
		q = 63
		r = g
		s = ku
		t = ku
		goto d
	}
	kv = 0
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[174])))
	vh = m.Env.PyDict_SetItem(m, g, vg, ci)
	a = m.M
	if !(kv <= vh) {
		l = 50
		n = g
		o = ci
		p = kv
		goto c
	}
	kw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kw {
		goto bt
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kx
	if kx != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bt:
	ky = 0
	kz = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[76])))
	vj = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[175])))
	vk = m.Env.PyDict_SetItem(m, vi, vj, g)
	a = m.M
	if !(ky <= vk) {
		q = 49
		r = g
		s = 0
		t = ky
		goto d
	}
	kA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kA {
		goto bu
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kB
	if kB != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bu:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		d = 67
		c = b
		e = C
		goto a
	}
	kC = 0
	eP = 67
	kD = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[155])))
	vm = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[176])))
	vn = m.Env.PyDict_SetItem(m, v, vl, vm)
	a = m.M
	if vn < kC {
		fe = eP
		ff = v
		fg = kC
		goto J
	}
	dD = 0
	kE = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[157])))
	vp = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[158])))
	vq = m.Env.PyDict_SetItem(m, v, vo, vp)
	a = m.M
	if vq < dD {
		fe = eP
		ff = v
		fg = dD
		goto J
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		q = 70
		r = v
		s = 0
		t = dD
		goto d
	}
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		d1 = 71
		d2 = v
		d3 = 0
		d4 = H
		d5 = dD
		goto x
	}
	kF = 0
	kG = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[155])))
	vs = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[177])))
	vt = m.Env.PyDict_SetItem(m, I, vr, vs)
	a = m.M
	if vt < kF {
		pj = kF
		goto aB
	}
	cB = 0
	kH = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[157])))
	vv = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[160])))
	vw = m.Env.PyDict_SetItem(m, I, vu, vv)
	a = m.M
	if vw < cB {
		pj = cB
		goto aB
	}
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		aG = 73
		aH = v
		aI = I
		aJ = H
		aK = cB
		goto n
	}
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[133])))
	cj = Fn2858(m, vy)
	a = m.M
	if cj == 0 {
		pr = 73
		ps = v
		pt = I
		pu = H
		pv = ay
		pw = cB
		goto ax
	}
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[156])))
	ck = m.Env.PyNumber_Add(m, cj, vA)
	a = m.M
	if ck == 0 {
		ae = 73
		ac = v
		af = I
		ag = cj
		ah = 0
		ai = H
		aj = ay
		ak = cB
		goto l
	}
	kI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kI {
		goto bv
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kJ
	if kJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bv:
	vB = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[178])))
	vD = m.Env.PyDict_SetItem(m, ay, vC, ck)
	a = m.M
	if !(0 <= vD) {
		kK = 0
		ae = 73
		ac = v
		af = I
		ag = kK
		ah = kK
		ai = H
		aj = ay
		ak = ck
		goto l
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kL {
		goto bw
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kM
	if kM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bw:
	vE = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[164])))
	vG = m.Env.PyDict_SetItem(m, I, vF, ay)
	a = m.M
	if !(0 <= vG) {
		a1 = 71
		a2 = v
		a3 = I
		a4 = H
		a5 = ay
		goto o
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kN {
		goto bx
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kO
	if kO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bx:
	kP = 0
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[179])))
	vJ = m.Env.PyDict_SetItem(m, H, vI, I)
	a = m.M
	if !(kP <= vJ) {
		a1 = 70
		a2 = v
		a3 = I
		a4 = H
		a5 = kP
		goto o
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kQ {
		goto by
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kR
	if kR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
by:
	kS = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[173])))
	vM = m.Env.PyDict_SetItem(m, v, vL, H)
	a = m.M
	if vM < kS {
		l = eP
		n = v
		o = H
		p = kS
		goto c
	}
	kT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kT {
		goto bz
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kU
	if kU != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bz:
	kV = 0
	kW = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[76])))
	vO = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[180])))
	vP = m.Env.PyDict_SetItem(m, vN, vO, v)
	a = m.M
	if !(kV <= vP) {
		q = 66
		r = v
		s = 0
		t = kV
		goto d
	}
	kX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kX {
		goto bA
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kY
	if kY != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bA:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		d = 79
		c = b
		e = C
		goto a
	}
	kZ = 0
	cl = 79
	k0 = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[181])))
	vR = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[182])))
	vS = m.Env.PyDict_SetItem(m, x, vQ, vR)
	a = m.M
	if vS < kZ {
		fe = cl
		ff = x
		fg = kZ
		goto J
	}
	k1 = 0
	k2 = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[183])))
	vU = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[184])))
	vV = m.Env.PyDict_SetItem(m, x, vT, vU)
	a = m.M
	if vV < k1 {
		z = cl
		A = x
		B = k1
		goto e
	}
	k3 = 0
	k4 = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[185])))
	vX = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[186])))
	vY = m.Env.PyDict_SetItem(m, x, vW, vX)
	a = m.M
	if vY < k3 {
		z = cl
		A = x
		B = k3
		goto e
	}
	k5 = 0
	k6 = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[187])))
	v0 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[188])))
	v1 = m.Env.PyDict_SetItem(m, x, vZ, v0)
	a = m.M
	if v1 < k5 {
		z = cl
		A = x
		B = k5
		goto e
	}
	k7 = 0
	k8 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[189])))
	v3 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[190])))
	v4 = m.Env.PyDict_SetItem(m, x, v2, v3)
	a = m.M
	if v4 < k7 {
		z = cl
		A = x
		B = k7
		goto e
	}
	k9 = 0
	la = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[191])))
	v6 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[192])))
	v7 = m.Env.PyDict_SetItem(m, x, v5, v6)
	a = m.M
	if !(k9 <= v7) {
		lb = 0
		dT = cl
		dU = x
		dV = lb
		dW = k9
		dX = lb
		goto A
	}
	eQ = 0
	lc = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[76])))
	v9 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[193])))
	wa = m.Env.PyDict_SetItem(m, v8, v9, x)
	a = m.M
	if !(eQ <= wa) {
		q = 78
		r = x
		s = 0
		t = eQ
		goto d
	}
	ld = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ld {
		goto bB
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = le
	if le != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bB:
	lf = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[194])))
	wc = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[195])))
	f = Fn2859(m, wb, wc)
	a = m.M
	if f == 0 {
		d = 89
		c = b
		e = C
		goto a
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		q = 89
		r = f
		s = 0
		t = eQ
		goto d
	}
	lg = 0
	lh = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[196])))
	we = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[197])))
	wf = m.Env.PyDict_SetItem(m, ad, wd, we)
	a = m.M
	if wf < lg {
		cv = lg
		goto r
	}
	li = 0
	lj = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[198])))
	wh = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[197])))
	wi = m.Env.PyDict_SetItem(m, ad, wg, wh)
	a = m.M
	if wi < li {
		cv = li
		goto r
	}
	lk = 0
	ll = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[199])))
	wk = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[197])))
	wl = m.Env.PyDict_SetItem(m, ad, wj, wk)
	a = m.M
	if wl < lk {
		cv = lk
		goto r
	}
	lm = 0
	ln = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[200])))
	wn = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[197])))
	wo = m.Env.PyDict_SetItem(m, ad, wm, wn)
	a = m.M
	if wo < lm {
		cv = lm
		goto r
	}
	lo = 0
	lp = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[201])))
	wq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[202])))
	wr = m.Env.PyDict_SetItem(m, ad, wp, wq)
	a = m.M
	if wr < lo {
		cv = lo
		goto r
	}
	ws = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wt = m.G9
	wu = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[203])))
	if ws != wt {
		goto cQ
	}
	wv = m.Env.PyDict_SetItem(m, f, lq, ad)
	a = m.M
	lr = wv
cR:
	ls = 0
	if lr < ls {
		cv = ls
		goto r
	}
	lt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lt {
		goto bC
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lu
	if lu != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bC:
	dE = 90
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[98])))
	cm = Fn2858(m, wy)
	a = m.M
	if cm == 0 {
		cW = dE
		goto u
	}
	wz = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wz
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dF
	wA = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[204])))
	if bj == dF {
		fa = dE
		fb = dF
		fc = cm
		goto K
	}
	lv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lv {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = lv + 1
cS:
	bk = m.Env.PyObject_Vectorcall(m, cm, b+52, int32(-2147483648), bj)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lw {
		goto bD
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lx
	if lx != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bD:
	ly = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ly {
		goto bE
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lz
	if lz != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bE:
	if bk == 0 {
		pf = dE
		pg = dF
		goto aC
	}
	wB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wC = m.G9
	wD = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[196])))
	if wB != wC {
		goto cT
	}
	wE = m.Env.PyDict_SetItem(m, f, lA, bk)
	a = m.M
	lB = wE
cU:
	lC = 0
	if lB < lC {
		l = dE
		n = f
		o = bk
		p = lC
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lD {
		goto bF
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lE
	if lE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bF:
	dG = 91
	wG = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[98])))
	cn = Fn2858(m, wH)
	a = m.M
	if cn == 0 {
		cW = dG
		goto u
	}
	wI = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wI
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dH
	wJ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[204])))
	if bl == dH {
		q = dG
		r = f
		s = dH
		t = cn
		goto d
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lF {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = lF + 1
cV:
	bm = m.Env.PyObject_Vectorcall(m, cn, b+52, int32(-2147483648), bl)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lG {
		goto bG
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lH
	if lH != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bG:
	lI = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lI {
		goto bH
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = lJ
	if lJ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bH:
	if bm == 0 {
		pd = dG
		pe = dH
		goto aD
	}
	wK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wL = m.G9
	wM = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[198])))
	if wK != wL {
		goto cW
	}
	wN = m.Env.PyDict_SetItem(m, f, lK, bm)
	a = m.M
	lL = wN
cX:
	lM = 0
	if lL < lM {
		l = dG
		n = f
		o = bm
		p = lM
		goto c
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lN {
		goto bI
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lO
	if lO != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bI:
	eR = 92
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[98])))
	co = Fn2858(m, wQ)
	a = m.M
	if co == 0 {
		cW = eR
		goto u
	}
	wR = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wR
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eS
	wS = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[204])))
	if bn == eS {
		lU = co
		goto cY
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lP {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = lP + 1
cZ:
	bo = m.Env.PyObject_Vectorcall(m, co, b+52, int32(-2147483648), bn)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lQ {
		goto bJ
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lR
	if lR != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bJ:
	lS = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lS {
		goto bK
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lT
	if lT != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bK:
	if bo != 0 {
		goto c0
	}
	lU = 0
cY:
	dI = 0
	ae = eR
	ac = f
	af = lU
	ag = eS
	ah = dI
	ai = dI
	aj = dI
	ak = dI
	goto l
cQ:
	ww = m.Env.PyObject_SetItem(m, f, lq, ad)
	a = m.M
	lr = ww
	goto cR
cT:
	wF = m.Env.PyObject_SetItem(m, f, lA, bk)
	a = m.M
	lB = wF
	goto cU
cW:
	wO = m.Env.PyObject_SetItem(m, f, lK, bm)
	a = m.M
	lL = wO
	goto cX
c0:
	wT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wU = m.G9
	wV = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[199])))
	if wT != wU {
		goto c1
	}
	wW = m.Env.PyDict_SetItem(m, f, lV, bo)
	a = m.M
	lW = wW
c2:
	lX = 0
	if lW < lX {
		l = eR
		n = f
		o = bo
		p = lX
		goto c
	}
	lY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lY {
		goto bL
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lZ
	if lZ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bL:
	dJ = 93
	wY = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[98])))
	cp = Fn2858(m, wZ)
	a = m.M
	if cp == 0 {
		cW = dJ
		goto u
	}
	w0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w0
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	w1 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[204])))
	if bp == dK {
		fa = dJ
		fb = dK
		fc = cp
		goto K
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < l1 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = l1 + 1
c3:
	bq = m.Env.PyObject_Vectorcall(m, cp, b+52, int32(-2147483648), bp)
	a = m.M
	l2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < l2 {
		goto bM
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = l3
	if l3 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bM:
	l4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < l4 {
		goto bN
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = l5
	if l5 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bN:
	if bq == 0 {
		pf = dJ
		pg = dK
		goto aC
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w3 = m.G9
	w4 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[200])))
	if w2 != w3 {
		goto c4
	}
	w5 = m.Env.PyDict_SetItem(m, f, l6, bq)
	a = m.M
	l7 = w5
c5:
	l8 = 0
	if l7 < l8 {
		l = dJ
		n = f
		o = bq
		p = l8
		goto c
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < l9 {
		goto bO
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ma
	if ma != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bO:
	dL = 94
	w7 = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[98])))
	cq = Fn2858(m, w8)
	a = m.M
	if cq == 0 {
		cW = dL
		goto u
	}
	w9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w9
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dM
	xa = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[204])))
	if br == dM {
		q = dL
		r = f
		s = dM
		t = cq
		goto d
	}
	mb = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mb {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = mb + 1
c6:
	bs = m.Env.PyObject_Vectorcall(m, cq, b+52, int32(-2147483648), br)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mc {
		goto bP
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = md
	if md != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bP:
	me = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < me {
		goto bQ
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mf
	if mf != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bQ:
	if bs == 0 {
		pd = dL
		pe = dM
		goto aD
	}
	xb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xc = m.G9
	xd = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[201])))
	if xb != xc {
		goto c7
	}
	xe = m.Env.PyDict_SetItem(m, f, mg, bs)
	a = m.M
	mh = xe
c8:
	mi = 0
	if mh < mi {
		l = dL
		n = f
		o = bs
		p = mi
		goto c
	}
	mj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mj {
		goto bR
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mk
	if mk != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bR:
	ml = 0
	mm = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[194])))
	xh = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[79])))
	aA = Fn2860(m, xg, xh, f)
	a = m.M
	if aA != 0 {
		goto c9
	}
	z = 89
	A = f
	B = ml
	goto e
c1:
	wX = m.Env.PyObject_SetItem(m, f, lV, bo)
	a = m.M
	lW = wX
	goto c2
c4:
	w6 = m.Env.PyObject_SetItem(m, f, l6, bq)
	a = m.M
	l7 = w6
	goto c5
c7:
	xf = m.Env.PyObject_SetItem(m, f, mg, bs)
	a = m.M
	mh = xf
	goto c8
c9:
	xi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	mn = 88
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[97])))
	cC = Fn2858(m, xk)
	a = m.M
	if cC == 0 {
		U = mn
		V = f
		W = ml
		X = aA
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mo
	cr = Fn2861(m, cC, b+52, -2147483647)
	a = m.M
	mp = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mp {
		goto bS
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = mq
	if mq != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bS:
	if cr == 0 {
		l = mn
		n = f
		o = aA
		p = mo
		goto c
	}
	mr = 0
	ms = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[76])))
	xm = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[194])))
	xn = m.Env.PyDict_SetItem(m, xl, xm, cr)
	a = m.M
	if !(mr <= xn) {
		pE = 89
		pF = f
		pG = 0
		pH = aA
		pI = mr
		pJ = cr
		goto ad
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mt {
		goto bT
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mu
	if mu != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bT:
	mv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mv {
		goto bU
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mw
	if mw != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bU:
	mx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mx {
		goto bV
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = my
	if my != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bV:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		d = 99
		c = b
		e = C
		goto a
	}
	mz = 0
	eT = 99
	mA = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[205])))
	xp = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[116])))
	xq = m.Env.PyDict_SetItem(m, am, xo, xp)
	a = m.M
	if xq < mz {
		z = eT
		A = am
		B = mz
		goto e
	}
	eU = 0
	mB = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[206])))
	xs = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[194])))
	xt = m.Env.PyDict_SetItem(m, am, xr, xs)
	a = m.M
	if xt < eU {
		z = eT
		A = am
		B = eU
		goto e
	}
	cD = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[207])))
	xv = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[195])))
	xw = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[76])))
	xx = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[208])))
	aS = Fn2862(m, cD+675360, xu, xv, xw, xx)
	a = m.M
	if aS == 0 {
		dQ = eT
		dR = am
		dS = eU
		goto B
	}
	xy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = am
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cE {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cE + 1
	if cE == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cE
	if cE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
M:
	mC = 0
	mD = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[76])))
	xA = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[207])))
	xB = m.Env.PyDict_SetItem(m, xz, xA, aS)
	a = m.M
	if !(mC <= xB) {
		K = 99
		L = mC
		N = aS
		goto g
	}
	mE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mE {
		goto bW
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mF
	if mF != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bW:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		d = 132
		c = b
		e = C
		goto a
	}
	mG = 0
	eV = 132
	mH = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[201])))
	xD = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[202])))
	xE = m.Env.PyDict_SetItem(m, an, xC, xD)
	a = m.M
	if xE < mG {
		K = eV
		L = mG
		N = an
		goto g
	}
	eW = 0
	mI = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[206])))
	xG = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[209])))
	xH = m.Env.PyDict_SetItem(m, an, xF, xG)
	a = m.M
	if xH < eW {
		K = eV
		L = eW
		N = an
		goto g
	}
	cF = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[210])))
	xJ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[195])))
	xK = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[76])))
	xL = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[211])))
	aT = Fn2862(m, cF+675376, xI, xJ, xK, xL)
	a = m.M
	if aT == 0 {
		K = eV
		L = eW
		N = an
		goto g
	}
	xM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = an
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cG + 1
	if cG == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cG
	if cG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	mJ = 0
	mK = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[76])))
	xO = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[210])))
	xP = m.Env.PyDict_SetItem(m, xN, xO, aT)
	a = m.M
	if !(mJ <= xP) {
		q = 132
		r = aT
		s = 0
		t = mJ
		goto d
	}
	mL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mL {
		goto bX
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mM
	if mM != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bX:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		d = 159
		c = b
		e = C
		goto a
	}
	eX = 0
	aU = 159
	xQ = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[212])))
	xS = m.G12
	xT = m.Env.PyDict_SetItem(m, G, xR, xS)
	a = m.M
	if xT < eX {
		z = aU
		A = G
		B = eX
		goto e
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		z = aU
		A = G
		B = eX
		goto e
	}
	mN = 0
	mO = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[213])))
	xV = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[194])))
	xW = m.Env.PyDict_SetItem(m, y, xU, xV)
	a = m.M
	if xW < mN {
		U = aU
		V = G
		W = mN
		X = y
		goto i
	}
	mP = 0
	mQ = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[214])))
	xY = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[145])))
	xZ = m.Env.PyDict_SetItem(m, y, xX, xY)
	a = m.M
	if xZ < mP {
		U = aU
		V = G
		W = mP
		X = y
		goto i
	}
	mR = 0
	mS = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[215])))
	x1 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[216])))
	x2 = m.Env.PyDict_SetItem(m, y, x0, x1)
	a = m.M
	if x2 < mR {
		U = aU
		V = G
		W = mR
		X = y
		goto i
	}
	mT = 0
	mU = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[212])))
	x4 = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[217])))
	x5 = m.Env.PyDict_SetItem(m, y, x3, x4)
	a = m.M
	if x5 < mT {
		U = aU
		V = G
		W = mT
		X = y
		goto i
	}
	eY = 0
	mV = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[206])))
	x7 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[218])))
	x8 = m.Env.PyDict_SetItem(m, y, x6, x7)
	a = m.M
	if x8 < eY {
		U = aU
		V = G
		W = eY
		X = y
		goto i
	}
	cH = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[219])))
	ya = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[195])))
	yb = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[76])))
	yc = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[220])))
	aB = Fn2862(m, cH+675392, x9, ya, yb, yc)
	a = m.M
	if aB == 0 {
		o8 = aU
		o9 = G
		pa = eY
		pb = y
		goto aE
	}
	yd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+68)) = G
	mW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mW {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = mW + 1
da:
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = y
	mX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < mX {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = mX + 1
db:
	mY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mY {
		goto bY
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mZ
	if mZ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bY:
	m0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < m0 {
		goto bZ
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = m1
	if m1 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bZ:
	m2 = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[76])))
	yf = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[219])))
	yg = m.Env.PyDict_SetItem(m, ye, yf, aB)
	a = m.M
	if !(0 <= yg) {
		aL = 159
		aM = 0
		aN = aB
		goto q
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < m3 {
		goto b0
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = m4
	if m4 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
b0:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		d = 223
		c = b
		e = C
		goto a
	}
	yh = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[212])))
	yj = m.G12
	yk = m.Env.PyDict_SetItem(m, az, yi, yj)
	a = m.M
	if yk < 0 {
		goto aF
	}
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		goto aF
	}
	m5 = 0
	m6 = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[221])))
	ym = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[222])))
	yn = m.Env.PyDict_SetItem(m, R, yl, ym)
	a = m.M
	if yn < m5 {
		cu = m5
		goto s
	}
	m7 = 0
	m8 = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[214])))
	yp = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[145])))
	yq = m.Env.PyDict_SetItem(m, R, yo, yp)
	a = m.M
	if yq < m7 {
		cu = m7
		goto s
	}
	m9 = 0
	na = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[215])))
	ys = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[216])))
	yt = m.Env.PyDict_SetItem(m, R, yr, ys)
	a = m.M
	if yt < m9 {
		cu = m9
		goto s
	}
	nb = 0
	nc = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[212])))
	yv = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[217])))
	yw = m.Env.PyDict_SetItem(m, R, yu, yv)
	a = m.M
	if yw < nb {
		cu = nb
		goto s
	}
	eZ = 0
	nd = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[206])))
	yy = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[223])))
	yz = m.Env.PyDict_SetItem(m, R, yx, yy)
	a = m.M
	if yz < eZ {
		cu = eZ
		goto s
	}
	cI = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[224])))
	yB = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[195])))
	yC = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[76])))
	yD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[225])))
	aC = Fn2862(m, cI+675408, yA, yB, yC, yD)
	a = m.M
	if aC == 0 {
		cu = eZ
		goto s
	}
	yE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+68)) = az
	ne = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ne {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ne + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = R
	nf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nf {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = nf + 1
dd:
	ng = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ng {
		goto b1
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nh
	if nh != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
b1:
	ni = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ni {
		goto b2
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = nj
	if nj != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
b2:
	nk = 0
	nl = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[76])))
	yG = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[224])))
	yH = m.Env.PyDict_SetItem(m, yF, yG, aC)
	a = m.M
	if !(nk <= yH) {
		q = 223
		r = aC
		s = 0
		t = nk
		goto d
	}
	nm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nm {
		goto b3
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nn
	if nn != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b3:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		d = 258
		c = b
		e = C
		goto a
	}
	no = 0
	dN = 258
	np = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[226])))
	yJ = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[227])))
	yK = m.Env.PyDict_SetItem(m, S, yI, yJ)
	a = m.M
	if yK < no {
		z = dN
		A = S
		B = no
		goto e
	}
	nq = 0
	nr = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[228])))
	yM = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[229])))
	yN = m.Env.PyDict_SetItem(m, S, yL, yM)
	a = m.M
	if yN < nq {
		z = dN
		A = S
		B = nq
		goto e
	}
	e0 = 0
	ns = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[206])))
	yP = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[229])))
	yQ = m.Env.PyDict_SetItem(m, S, yO, yP)
	a = m.M
	if yQ < e0 {
		z = dN
		A = S
		B = e0
		goto e
	}
	cJ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[230])))
	yS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[195])))
	yT = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[76])))
	yU = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[231])))
	aV = Fn2862(m, cJ+675424, yR, yS, yT, yU)
	a = m.M
	if aV == 0 {
		dQ = dN
		dR = S
		dS = e0
		goto B
	}
	yV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = S
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cK + 1
	if cK == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cK
	if cK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	nt = 0
	nu = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[76])))
	yX = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[230])))
	yY = m.Env.PyDict_SetItem(m, yW, yX, aV)
	a = m.M
	if !(nt <= yY) {
		K = 258
		L = nt
		N = aV
		goto g
	}
	nv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nv {
		goto b4
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nw
	if nw != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
b4:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		d = 273
		c = b
		e = C
		goto a
	}
	nx = 0
	dO = 273
	ny = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[226])))
	y0 = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[227])))
	y1 = m.Env.PyDict_SetItem(m, T, yZ, y0)
	a = m.M
	if y1 < nx {
		K = dO
		L = nx
		N = T
		goto g
	}
	nz = 0
	nA = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[228])))
	y3 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[229])))
	y4 = m.Env.PyDict_SetItem(m, T, y2, y3)
	a = m.M
	if y4 < nz {
		K = dO
		L = nz
		N = T
		goto g
	}
	e1 = 0
	nB = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[206])))
	y6 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[229])))
	y7 = m.Env.PyDict_SetItem(m, T, y5, y6)
	a = m.M
	if y7 < e1 {
		K = dO
		L = e1
		N = T
		goto g
	}
	cL = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[232])))
	y9 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[195])))
	za = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[76])))
	zb = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[233])))
	aW = Fn2862(m, cL+675440, y8, y9, za, zb)
	a = m.M
	if aW == 0 {
		K = dO
		L = e1
		N = T
		goto g
	}
	zc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = T
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cM {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cM + 1
	if cM == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cM
	if cM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	nC = 0
	nD = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[76])))
	ze = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[232])))
	zf = m.Env.PyDict_SetItem(m, zd, ze, aW)
	a = m.M
	if !(nC <= zf) {
		q = 273
		r = aW
		s = 0
		t = nC
		goto d
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nE {
		goto b5
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nF
	if nF != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b5:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		d = 279
		c = b
		e = C
		goto a
	}
	nG = 0
	cN = 279
	nH = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[226])))
	zh = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[227])))
	zi = m.Env.PyDict_SetItem(m, J, zg, zh)
	a = m.M
	if zi < nG {
		z = cN
		A = J
		B = nG
		goto e
	}
	nI = 0
	nJ = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[228])))
	zk = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[229])))
	zl = m.Env.PyDict_SetItem(m, J, zj, zk)
	a = m.M
	if zl < nI {
		z = cN
		A = J
		B = nI
		goto e
	}
	nK = 0
	nL = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[234])))
	zn = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[235])))
	zo = m.Env.PyDict_SetItem(m, J, zm, zn)
	a = m.M
	if zo < nK {
		z = cN
		A = J
		B = nK
		goto e
	}
	e2 = 0
	nM = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[206])))
	zq = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[236])))
	zr = m.Env.PyDict_SetItem(m, J, zp, zq)
	a = m.M
	if zr < e2 {
		z = cN
		A = J
		B = e2
		goto e
	}
	cO = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[237])))
	zt = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[195])))
	zu = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[76])))
	zv = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[238])))
	aX = Fn2862(m, cO+675456, zs, zt, zu, zv)
	a = m.M
	if aX == 0 {
		dQ = cN
		dR = J
		dS = e2
		goto B
	}
	zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = J
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cP + 1
	if cP == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cP
	if cP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	nN = 0
	nO = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[76])))
	zy = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[237])))
	zz = m.Env.PyDict_SetItem(m, zx, zy, aX)
	a = m.M
	if !(nN <= zz) {
		K = 279
		L = nN
		N = aX
		goto g
	}
	nP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nP {
		goto b6
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nQ
	if nQ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b6:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		d = 303
		c = b
		e = C
		goto a
	}
	e3 = 0
	nR = 303
	zA = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[212])))
	zC = m.G12
	zD = m.Env.PyDict_SetItem(m, E, zB, zC)
	a = m.M
	if zD < e3 {
		K = nR
		L = e3
		N = E
		goto g
	}
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		K = nR
		L = e3
		N = E
		goto g
	}
	nS = 0
	bt = 303
	nT = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[226])))
	zF = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[227])))
	zG = m.Env.PyDict_SetItem(m, w, zE, zF)
	a = m.M
	if zG < nS {
		U = bt
		V = w
		W = nS
		X = E
		goto i
	}
	nU = 0
	nV = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[234])))
	zI = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[235])))
	zJ = m.Env.PyDict_SetItem(m, w, zH, zI)
	a = m.M
	if zJ < nU {
		U = bt
		V = w
		W = nU
		X = E
		goto i
	}
	nW = 0
	nX = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[214])))
	zL = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[145])))
	zM = m.Env.PyDict_SetItem(m, w, zK, zL)
	a = m.M
	if zM < nW {
		U = bt
		V = w
		W = nW
		X = E
		goto i
	}
	nY = 0
	nZ = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[215])))
	zO = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[216])))
	zP = m.Env.PyDict_SetItem(m, w, zN, zO)
	a = m.M
	if zP < nY {
		U = bt
		V = w
		W = nY
		X = E
		goto i
	}
	n0 = 0
	n1 = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[212])))
	zR = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[217])))
	zS = m.Env.PyDict_SetItem(m, w, zQ, zR)
	a = m.M
	if zS < n0 {
		U = bt
		V = w
		W = n0
		X = E
		goto i
	}
	e4 = 0
	n2 = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[206])))
	zU = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[239])))
	zV = m.Env.PyDict_SetItem(m, w, zT, zU)
	a = m.M
	if zV < e4 {
		U = bt
		V = w
		W = e4
		X = E
		goto i
	}
	cQ = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[240])))
	zX = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[195])))
	zY = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[76])))
	zZ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[241])))
	aD = Fn2862(m, cQ+675472, zW, zX, zY, zZ)
	a = m.M
	if aD == 0 {
		o8 = bt
		o9 = w
		pa = e4
		pb = E
		goto aE
	}
	z0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+68)) = E
	n3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < n3 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = n3 + 1
de:
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = w
	n4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < n4 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = n4 + 1
df:
	n5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < n5 {
		goto b7
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = n6
	if n6 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b7:
	n7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < n7 {
		goto b8
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = n8
	if n8 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
b8:
	n9 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[76])))
	z2 = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[240])))
	z3 = m.Env.PyDict_SetItem(m, z1, z2, aD)
	a = m.M
	if !(0 <= z3) {
		aL = 303
		aM = 0
		aN = aD
		goto q
	}
	oa = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < oa {
		goto b9
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ob
	if ob != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b9:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		d = 535
		c = b
		e = C
		goto a
	}
	oc = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[242])))
	z5 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[243])))
	z6 = m.Env.PyDict_SetItem(m, aE, z4, z5)
	a = m.M
	if z6 < 0 {
		goto L
	}
	od = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[206])))
	z8 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[244])))
	z9 = m.Env.PyDict_SetItem(m, aE, z7, z8)
	a = m.M
	if z9 < 0 {
		goto L
	}
	cR = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[245])))
	Ab = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[195])))
	Ac = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[76])))
	Ad = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[246])))
	aY = Fn2862(m, cR+675488, Aa, Ab, Ac, Ad)
	a = m.M
	if aY == 0 {
		goto L
	}
	Ae = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = aE
	cS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cS {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS + 1
	if cS == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS
	if cS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
R:
	oe = 0
	of = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[76])))
	Ag = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[245])))
	Ah = m.Env.PyDict_SetItem(m, Af, Ag, aY)
	a = m.M
	if !(oe <= Ah) {
		q = 535
		r = aY
		s = 0
		t = oe
		goto d
	}
	og = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < og {
		goto ca
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oh
	if oh != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ca:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		d = 543
		c = b
		e = C
		goto a
	}
	oi = 0
	e5 = 543
	oj = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[247])))
	Aj = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[248])))
	Ak = m.Env.PyDict_SetItem(m, ao, Ai, Aj)
	a = m.M
	if Ak < oi {
		z = e5
		A = ao
		B = oi
		goto e
	}
	e6 = 0
	ok = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[206])))
	Am = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[197])))
	An = m.Env.PyDict_SetItem(m, ao, Al, Am)
	a = m.M
	if An < e6 {
		z = e5
		A = ao
		B = e6
		goto e
	}
	cT = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[249])))
	Ap = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[195])))
	Aq = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[76])))
	Ar = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[250])))
	aZ = Fn2862(m, cT+675504, Ao, Ap, Aq, Ar)
	a = m.M
	if aZ == 0 {
		dQ = e5
		dR = ao
		dS = e6
		goto B
	}
	As = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = ao
	cU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU + 1
	if cU == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU
	if cU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
S:
	ol = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[76])))
	Au = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[249])))
	Av = m.Env.PyDict_SetItem(m, At, Au, aZ)
	a = m.M
	if !(0 <= Av) {
		aL = 543
		aM = 0
		aN = aZ
		goto q
	}
	om = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < om {
		goto cb
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = on
	if on != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cb:
	u = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if u == 0 {
		d = 577
		c = b
		e = C
		goto a
	}
	oo = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[251])))
	Ax = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[252])))
	Ay = m.Env.PyDict_SetItem(m, u, Aw, Ax)
	a = m.M
	if Ay < 0 {
		goto j
	}
	Az = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[253])))
	AB = m.G5
	AC = m.Env.PyDict_SetItem(m, u, AA, AB)
	a = m.M
	if AC < 0 {
		goto j
	}
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[254])))
	AF = m.G5
	AG = m.Env.PyDict_SetItem(m, u, AE, AF)
	a = m.M
	if AG < 0 {
		goto j
	}
	AH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[255])))
	AJ = m.G5
	AK = m.Env.PyDict_SetItem(m, u, AI, AJ)
	a = m.M
	if AK < 0 {
		goto j
	}
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[256])))
	AN = m.G5
	AO = m.Env.PyDict_SetItem(m, u, AM, AN)
	a = m.M
	if AO < 0 {
		goto j
	}
	AP = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[257])))
	AR = m.G5
	AS = m.Env.PyDict_SetItem(m, u, AQ, AR)
	a = m.M
	if AS < 0 {
		goto j
	}
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[258])))
	AV = m.G5
	AW = m.Env.PyDict_SetItem(m, u, AU, AV)
	a = m.M
	if AW < 0 {
		goto j
	}
	AX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[259])))
	AZ = m.G5
	A0 = m.Env.PyDict_SetItem(m, u, AY, AZ)
	a = m.M
	if A0 < 0 {
		goto j
	}
	A1 = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[260])))
	A3 = m.G5
	A4 = m.Env.PyDict_SetItem(m, u, A2, A3)
	a = m.M
	if A4 < 0 {
		goto j
	}
	A5 = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[212])))
	A7 = m.G12
	A8 = m.Env.PyDict_SetItem(m, u, A6, A7)
	a = m.M
	if A8 < 0 {
		goto j
	}
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[261])))
	Bb = m.G5
	Bc = m.Env.PyDict_SetItem(m, u, Ba, Bb)
	a = m.M
	if Bc < 0 {
		goto j
	}
	k = m.Env.X_PyDict_NewPresized(m, int32(15))
	a = m.M
	if k == 0 {
		goto j
	}
	op = 0
	e7 = 577
	oq = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[155])))
	Be = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[229])))
	Bf = m.Env.PyDict_SetItem(m, k, Bd, Be)
	a = m.M
	if Bf < op {
		a0 = op
		goto p
	}
	or = 0
	os = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[262])))
	Bh = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[229])))
	Bi = m.Env.PyDict_SetItem(m, k, Bg, Bh)
	a = m.M
	if Bi < or {
		a0 = or
		goto p
	}
	ot = 0
	ou = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[251])))
	Bk = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[229])))
	Bl = m.Env.PyDict_SetItem(m, k, Bj, Bk)
	a = m.M
	if Bl < ot {
		a0 = ot
		goto p
	}
	ov = 0
	ow = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[253])))
	Bn = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[263])))
	Bo = m.Env.PyDict_SetItem(m, k, Bm, Bn)
	a = m.M
	if Bo < ov {
		a0 = ov
		goto p
	}
	ox = 0
	oy = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[254])))
	Bq = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[263])))
	Br = m.Env.PyDict_SetItem(m, k, Bp, Bq)
	a = m.M
	if Br < ox {
		a0 = ox
		goto p
	}
	oz = 0
	oA = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[247])))
	Bt = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[248])))
	Bu = m.Env.PyDict_SetItem(m, k, Bs, Bt)
	a = m.M
	if Bu < oz {
		a0 = oz
		goto p
	}
	oB = 0
	oC = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[255])))
	Bw = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[264])))
	Bx = m.Env.PyDict_SetItem(m, k, Bv, Bw)
	a = m.M
	if Bx < oB {
		a0 = oB
		goto p
	}
	oD = 0
	oE = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[256])))
	Bz = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[265])))
	BA = m.Env.PyDict_SetItem(m, k, By, Bz)
	a = m.M
	if BA < oD {
		a0 = oD
		goto p
	}
	oF = 0
	oG = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[257])))
	BC = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[266])))
	BD = m.Env.PyDict_SetItem(m, k, BB, BC)
	a = m.M
	if BD < oF {
		ct = oF
		goto t
	}
	oH = 0
	oI = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[258])))
	BF = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[263])))
	BG = m.Env.PyDict_SetItem(m, k, BE, BF)
	a = m.M
	if BG < oH {
		ct = oH
		goto t
	}
	oJ = 0
	oK = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[259])))
	BI = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[267])))
	BJ = m.Env.PyDict_SetItem(m, k, BH, BI)
	a = m.M
	if BJ < oJ {
		ct = oJ
		goto t
	}
	oL = 0
	oM = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[260])))
	BL = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[267])))
	BM = m.Env.PyDict_SetItem(m, k, BK, BL)
	a = m.M
	if BM < oL {
		ct = oL
		goto t
	}
	oN = 0
	oO = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[212])))
	BO = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[217])))
	BP = m.Env.PyDict_SetItem(m, k, BN, BO)
	a = m.M
	if BP < oN {
		ct = oN
		goto t
	}
	oP = 0
	oQ = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[261])))
	BR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[223])))
	BS = m.Env.PyDict_SetItem(m, k, BQ, BR)
	a = m.M
	if BS < oP {
		ct = oP
		goto t
	}
	oR = 0
	oS = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[206])))
	BU = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[236])))
	BV = m.Env.PyDict_SetItem(m, k, BT, BU)
	a = m.M
	if BV < oR {
		goto aG
	}
	cV = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[268])))
	BX = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[195])))
	BY = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[76])))
	BZ = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[269])))
	aF = Fn2862(m, cV+675520, BW, BX, BY, BZ)
	a = m.M
	if aF == 0 {
		goto aG
	}
	B0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+68)) = u
	oT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oT {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = oT + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = k
	oU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oU {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = oU + 1
dh:
	oV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oV {
		goto cc
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oW
	if oW != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cc:
	oX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oX {
		goto cd
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oY
	if oY != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cd:
	oZ = 0
	o0 = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[76])))
	B2 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[268])))
	B3 = m.Env.PyDict_SetItem(m, B1, B2, aF)
	a = m.M
	if !(oZ <= B3) {
		K = 577
		L = oZ
		N = aF
		goto g
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < o1 {
		goto ce
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = o2
	if o2 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ce:
	cs = m.Env.PyDict_New(m)
	a = m.M
	if cs == 0 {
		goto f
	}
	o3 = 0
	o4 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[76])))
	B5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[270])))
	B6 = m.Env.PyDict_SetItem(m, B4, B5, cs)
	a = m.M
	if !(o3 <= B6) {
		K = 1
		L = o3
		N = cs
		goto g
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < o5 {
		aO = b
		goto m
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = o6
	if o6 != 0 {
		aO = b
		goto m
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	aO = b
	goto m
cr:
	Ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ce != 0 {
		aO = c
		goto m
	}
	Cf = m.G1
	Cg = m.G3
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	m.Env.PyErr_SetString(m, Ch, Cf+18980)
	a = m.M
	aO = c
	goto m
cp:
	p7 = 0
	goto cq
}
func Fn11954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, ag, bc, z, ah, O, ai, P, aj, Q, bd, be, R, ak, S int32
	var al, A, bf, bg, bh, T, bi, bj, am, U, V, an, bk, ao, ap, W int32
	var j, k, bl, bm, bn, bo, aq, bp, ar, p, X, as, bq, br, B, at int32
	var bs, bt, au, av, C, bu, aw, ax, d, Y, D, E, c, i, e, bv int32
	var bw, ay, bx, Z, az, aa, aA, ab, aB, ac, aC, aD, by, bz, bA, aE int32
	var aF, aG, aH, q, f, aI, aJ, aK, aL, bB, bC, l, ad, aM, aN, aO int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, aP, aQ, bL, n, r, aR, aS, aT int32
	var s, t, u, v, aU, aV, F, w, o, aW, bM, ae, G, H, af, aX int32
	var g, h, aY, aZ, I, a0, a1, J, a2, a3, x, K, bN, bO, bP, L int32
	var a4, a5, N, a6, a7, a8, y int32
	var bQ, bR, bS, a9, ba int64
	var bT float64
	_, _ = bh, bP
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ag = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bQ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	if l3 == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto o
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto p
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 51125
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24961
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, A+94797, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	a8 = m.G1
	Fn11778(m, a8+51116, 165, a8+2537)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 51125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 24961
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, K+94797, b+32)
	a = m.M
	goto c
B:
	x = j + 2
	goto a
C:
	x = j + 3
	goto a
f:
	bp = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[273])))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		B = X
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[273])))
	B = br
D:
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bs = m.G30
	if at == bs {
		goto E
	}
	bt = m.G31
	if at != bt {
		goto F
	}
E:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		av = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au + 1
	av = 0
G:
	ax = 0
	d = p
	Y = av
H:
	D = ax
	E = 0
	c = B
j:
	i = D
	e = E
I:
	if Y != 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G30
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bv != bw {
		goto K
	}
	if ay <= i {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bx+i<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if az < 1073741824 {
		ab = Z
		aB = az
		goto q
	}
	ac = Z
r:
	q = i + 1
	f = ac
L:
	if e == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if f == ar {
		goto s
	}
	aK = Fn11955(m, f, ar)
	a = m.M
	if 0 <= aK {
		goto M
	}
	aT = 169
N:
	s = aT
	t = f
	u = d
	v = c
t:
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		F = s
		w = t
		o = v
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		F = s
		w = t
		o = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	F = s
	w = t
	o = v
l:
	aW = m.G1
	Fn11778(m, aW+51116, F, aW+2537)
	a = m.M
	if o != 0 {
		goto O
	}
	g = w
	h = 0
h:
	if g == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		y = h
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		y = h
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a3
	if a3 != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = h
	goto e
u:
	am = (2 - l2) & 3
	if am == 0 {
		W = l2
		goto P
	}
	U = l2
	V = b + 72 + l2<<2
	an = am
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	if bk == 0 {
		x = U
		goto a
	}
	ao = U + 1
	ap = an + -1
	if ap != 0 {
		U = ao
		V = V + 4
		an = ap
		goto Q
	}
	W = ao
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = W
	k = b + 72 + W<<2
R:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if bl == 0 {
		x = j
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bm != 0 {
		goto S
	}
	x = j + 1
	goto a
y:
	T = 0
	bi = m.G1
	bj = Fn11892(m, l3, ah, b+56, T, b+72, l2, z, bi+51125, T)
	a = m.M
	if bj < T {
		goto c
	}
	goto u
o:
	if l2 != 2 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto f
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = 0
	bd = m.G1
	be = Fn11892(m, l3, ah, b+56, Q, b+72, l2, z, bd+51125, Q)
	a = m.M
	if be < Q {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
z:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto p
S:
	bn = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bn == 0 {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bo == 0 {
		goto C
	}
	aq = j + 4
	if aq != 2 {
		j = aq
		k = k + 16
		goto R
	}
	goto f
v:
	if 1073741823 < ae {
		g = G
		h = H
		goto h
	}
	aX = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = aX
	if aX != 0 {
		g = G
		h = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = G
	h = H
	goto h
F:
	C = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if C == 0 {
		F = 168
		w = 0
		o = B
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if aw != 0 {
		ax = -1
		d = C
		Y = aw
		goto H
	}
	s = 168
	t = 0
	u = C
	v = B
	goto t
X:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G34
	bC = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[274])))
	if aL != bB {
		goto Y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad&1 == 0 {
		goto Z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		r = l
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
	r = l
w:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		D = q
		E = f
		c = r
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		D = q
		E = f
		c = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = q
	E = f
	c = r
	goto j
g:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG <= 1073741823 {
		goto aa
	}
	g = e
	h = c
	goto h
J:
	aC = m.T0[Y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aC != 0 {
		q = i
		f = aC
		goto L
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto g
	}
	by = m.G25
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn11803(m, aD, bz)
	a = m.M
	if bA != 0 {
		goto ab
	}
	s = 168
	t = e
	u = d
	v = c
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
	ac = ab
	goto r
K:
	if ay <= i {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		ac = aa
		goto r
	}
	ab = aa
	aB = aA
	goto q
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aa:
	aH = aG + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	ae = aH
	G = e
	H = c
	af = c
	goto v
s:
	goto X
M:
	if aK == 0 {
		i = q
		e = f
		goto I
	}
	goto s
b:
	if n != 0 {
		r = n
		goto w
	}
	aT = 170
	goto N
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN != 0 {
		goto ad
	}
	aQ = aP
ae:
	bL = m.Env.PyLong_FromLong(m, aQ+1)
	a = m.M
	n = bL
	goto b
Y:
	bI = m.G33
	if aL != bI {
		goto af
	}
	bT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bJ = m.Env.PyFloat_FromDouble(m, base.F64_add(bT, float64(1)))
	a = m.M
	n = bJ
	goto b
Z:
	aN = ad & 2
	aO = int32(uint32(ad) >> 3)
	if aO == 1 {
		goto ac
	}
	if aO != 2 {
		goto ag
	}
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	a9 = bR<<30 | bS
	if aN != 0 {
		goto ah
	}
	ba = a9
ai:
	bD = m.Env.PyLong_FromLongLong(m, ba+1)
	a = m.M
	n = bD
	goto b
ag:
	bE = m.G34
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	n = bH
	goto b
ah:
	ba = 0 - a9
	goto ai
af:
	bK = m.Env.PyNumber_InPlaceAdd(m, c, l)
	a = m.M
	n = bK
	goto b
ad:
	aQ = 0 - aP
	goto ae
O:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = bM
	G = w
	H = 0
	af = o
	goto v
}
