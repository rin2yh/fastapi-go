//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p25"
	"unsafe"
)

func Fn599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, tF, b, ic, g, Q, id, d, S, ie, h, U, b3, E, X, tG int32
	var ig, tH, ih, tI, tJ, e, ab, tK, ii, tL, ij, tM, tN, aF, ik, tO int32
	var fs, tP, cC, il, im, tQ, tR, tS, in, ft, br, tT, io, tU, ip, tV int32
	var tW, aG, iq, ir, is, it, iu, iv, tX, tY, tZ, P, iw, t0, t1, t2 int32
	var t3, ix, iy, aq, iz, iA, iB, fu, iC, i, t4, iD, t5, iE, t6, t7 int32
	var af, iF, iG, iH, t8, t9, iI, iJ, dR, ua, iK, b4, fv, iL, iM, at int32
	var iN, c, F, ub, uc, iO, dS, ud, fw, iP, fx, iQ, iR, fy, fz, ue int32
	var iS, bs, iT, uf, ug, uh, cD, fA, iU, iV, fB, ui, iW, uj, iX, uk int32
	var ul, ag, dT, cE, um, iY, un, uo, up, iZ, uq, ur, i0, us, i1, i2 int32
	var i3, i4, bt, i5, i6, ut, uu, fC, fD, i7, i8, uv, dU, dV, cF, fE int32
	var fF, fG, i9, ja, fH, jb, jc, ar, G, H, I, bu, J, K, dW, uw int32
	var au, jd, je, f, jf, jg, jh, ux, ji, uy, jj, uz, uA, bv, jk, uB int32
	var fI, uC, cG, jl, jm, uD, uE, uF, jn, b5, uG, uH, uI, jo, jp, jq int32
	var jr, js, jt, aH, ju, jv, jw, jx, uJ, fJ, uK, cH, jy, jz, uL, uM int32
	var uN, jA, fK, jB, jC, jD, uO, uP, b6, uQ, jE, jF, dX, jG, uR, dY int32
	var jH, jI, jJ, uS, fL, cI, uT, uU, b7, uV, jK, dZ, cJ, uW, d0, jL int32
	var jM, jN, jO, jP, cK, uX, uY, uZ, jQ, u0, jR, d1, cL, u1, d2, fM int32
	var jS, jT, jU, jV, jW, jX, jY, jZ, cM, L, cN, j0, u2, u3, u4, u5 int32
	var j1, j2, u6, fN, j3, ah, u7, d3, fO, j4, j5, u8, j6, u9, j7, va int32
	var vb, bw, vc, fP, fQ, vd, ve, cO, vf, fR, vg, j8, vh, j9, vi, vj int32
	var b8, vk, fS, fT, ka, kb, kc, kd, ke, kf, kg, vl, vm, kh, ki, kj int32
	var vn, kk, kl, d4, fU, vo, km, vp, kn, vq, ko, Y, d5, kp, vr, vs int32
	var kq, cP, kr, ks, vt, vu, fV, kt, fW, ku, fX, kv, vv, bx, kw, kx int32
	var vw, vx, aI, vy, vz, a1, vA, vB, fY, fZ, ky, kz, kA, kB, f0, cQ int32
	var kC, kD, kE, b9, kF, kG, vC, vD, f1, cR, kH, kI, f2, f3, kJ, kK int32
	var d6, d7, a2, vE, vF, by, kL, ca, vG, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU, f4, vH, f5, kV, kW, cS, kX, vI, d8, kY, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, la, ai, f6, d9, bz, cb, vJ, vK, lb int32
	var vL, f7, lc, f8, ld, f9, le, ea, ga, lf, vM, vN, vO, lg, lh, li int32
	var cT, gb, cc, lj, vP, lk, ll, lm, ln, cU, bA, bB, ac, vQ, lo, vR int32
	var lp, vS, vT, aj, gc, aJ, lq, vU, vV, lr, ls, lt, eb, vW, lu, vX int32
	var ec, gd, ed, ee, lv, cV, O, ef, lw, lx, Z, ly, lz, lA, lB, lC int32
	var eg, bC, eh, vY, vZ, lD, v0, ge, lE, gf, lF, gg, lG, ei, gh, lH int32
	var v1, v2, v3, lI, lJ, v4, gi, v5, v6, aK, lK, v7, v8, cd, cW, lL int32
	var lM, gj, gk, lN, lO, ej, bD, cX, ek, lP, gl, lQ, lR, el, gm, lS int32
	var v9, em, lT, gn, lU, lV, wa, cY, lW, lX, lY, lZ, gp, en, l3, l4 int32
	var V, eo, l5, wb, wc, l6, l7, gq, l8, wd, l9, gr, ma, mb, cZ, we int32
	var wf, wg, wh, gs, mc, md, wi, wj, wk, gt, me, gu, mf, mg, mh, wl int32
	var ak, mi, mj, gv, wm, gw, ep, mk, ml, mm, mn, gx, wn, mo, mp, wo int32
	var wp, wq, mq, wr, ws, mr, ms, av, mt, ad, wt, wu, wv, ww, mu, mv int32
	var mw, wx, bE, mx, wy, wz, ce, cf, my, mz, gy, gz, mA, mB, bF, c0 int32
	var eq, er, mC, gA, mD, mE, mF, mG, mH, es, wA, wB, wC, W, wD, wE int32
	var wF, wG, wH, wI, wJ, wK, wL, wM, wN, mI, aw, mJ, mK, wO, wP, aL int32
	var wQ, wR, cg, wS, wT, gB, c1, mL, mM, gC, gD, mN, mO, et, a3, eu int32
	var wU, wV, bG, mP, ch, wW, mQ, mR, mS, mT, mU, mV, wX, mW, mX, mY int32
	var ev, aM, wY, wZ, mZ, m0, w0, w1, w2, w3, w4, w5, ci, m1, w6, w7 int32
	var w8, m2, m3, m4, m5, w9, gE, xa, xb, xc, xd, m6, m7, ax, ay, az int32
	var m8, gF, gG, gH, gI, m9, c2, na, nb, gJ, xe, nc, xf, nd, xg, xh int32
	var aN, xi, xj, xk, xl, ne, nf, xm, ng, ew, nh, ni, nj, xn, nk, xo int32
	var nl, xp, xq, aO, xr, xs, xt, xu, nm, nn, xv, no, ex, np, nq, nr int32
	var ns, xw, nt, xx, nu, xy, xz, bH, nv, xA, gK, xB, c3, nw, nx, xC int32
	var xD, xE, gL, gM, c4, xF, xG, xH, ny, nz, nA, nB, nC, nD, nE, nF int32
	var nG, nH, nI, ey, N, nJ, xI, gN, xJ, c5, nK, nL, xK, xL, xM, gO int32
	var gP, c6, nM, nN, xN, nO, xO, nP, xP, xQ, aP, xR, xS, xT, xU, nQ int32
	var nR, xV, nS, ez, nT, nU, nV, nW, xW, gQ, xX, c7, nX, nY, xY, xZ int32
	var x0, nZ, gR, n0, n1, x1, x2, n2, n3, n4, x3, bI, eA, n5, n6, n7 int32
	var x4, n8, x5, n9, x6, x7, aQ, x8, x9, ya, yb, oa, ob, yc, oc, eB int32
	var od, oe, yd, of, ye, og, yf, yg, aR, yh, yi, yj, yk, oh, oi, yl int32
	var oj, eC, ok, ol, om, ym, yn, on, yo, yp, oo, op, oq, yq, c8, eD int32
	var or, os, yr, eE, ys, ot, yt, yu, eF, yv, eG, yw, ou, yx, yy, eH int32
	var yz, eI, gS, ov, yA, yB, eJ, gT, ow, ox, aA, oy, yC, oz, yD, oA int32
	var yE, yF, bJ, yG, a4, oB, yH, yI, yJ, oC, oD, oE, oF, oG, oH, oI int32
	var aS, oJ, oK, yK, yL, oL, oM, c9, oN, yM, oO, gU, oP, oQ, da, yN int32
	var yO, yP, yQ, gV, oR, oS, yR, yS, yT, db, oT, gW, oU, oV, gX, oW int32
	var dc, dd, gY, oX, al, gZ, oY, oZ, g0, yU, g1, cj, de, o0, o1, o2 int32
	var eK, yV, o3, yW, yX, o4, o5, o6, o7, o8, yY, yZ, y0, o9, pa, pb int32
	var pc, pd, pe, df, ae, bK, pf, pg, ph, pi, pj, pk, pl, y1, g2, y2 int32
	var dg, pm, pn, y3, y4, y5, po, g3, pp, g4, pq, g5, pr, ps, pt, pu int32
	var eL, pv, y6, g6, y7, y8, y9, za, pw, zb, zc, eM, eN, eO, ck, g7 int32
	var px, py, pz, pA, pB, g8, bL, pC, zd, g9, ze, dh, pD, pE, zf, zg int32
	var zh, pF, ha, a5, zi, zj, eP, hb, pG, pH, pI, pJ, pK, cl, pL, di int32
	var hc, bM, pM, pN, pO, pP, hd, zk, pQ, zl, pR, zm, zn, bN, zo, zp int32
	var zq, cm, he, pS, pT, hf, hg, pU, pV, a6, eQ, eR, zr, bO, pW, eS int32
	var zs, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, dj, hh, p8, eT int32
	var p9, zt, zu, hi, hj, qa, qb, zv, aT, aU, aV, aW, hk, qc, qd, qe int32
	var qf, qg, hl, hm, hn, ho, qh, dk, dl, qi, hp, hq, hr, hs, ht, qj int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, dm, dn, aX, R, qk, ql, bP int32
	var zw, hu, bQ, zx, qm, hv, qn, hw, qo, zy, am, an, ao, qp, zz, zA int32
	var hx, do, qq, qr, hy, hz, qs, qt, bR, e3, e4, zB, qu, dp, e5, qv int32
	var qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, e6, qI, qJ, hA int32
	var qK, zC, cn, bS, a7, zD, qL, zE, zF, zG, zH, zI, hB, qM, hC, qN int32
	var zJ, qO, hD, qP, zK, zL, hE, zM, qQ, bT, a8, zN, qR, zO, zP, zQ int32
	var zR, zS, hF, qS, hG, qT, zT, qU, hH, qV, zU, zV, hI, zW, qW, bU int32
	var a9, zX, qX, zY, zZ, z0, z1, z2, hJ, qY, hK, qZ, z3, q0, hL, q1 int32
	var z4, z5, hM, q2, aY, q3, bV, co, dq, q4, q5, z6, hN, z7, dr, q6 int32
	var q7, z8, z9, Aa, q8, as, q9, Ab, hO, Ac, ds, ra, rb, Ad, Ae, Af int32
	var rc, aB, rd, Ag, hP, Ah, dt, re, rf, Ai, Aj, Ak, rg, bW, Al, Am int32
	var hQ, hR, rh, ri, rj, rk, cp, bX, rl, rm, An, bY, rn, hS, ro, rp int32
	var rq, rr, rs, rt, ru, rv, hT, cq, hU, Ao, Ap, Aq, du, dv, rw, rx int32
	var hV, hW, ry, rz, bZ, e7, e8, ba, rA, hX, rB, rC, rD, rE, rF, rG int32
	var rH, rI, cr, e9, Ar, hY, rJ, rK, hZ, rL, rM, h0, rN, rO, h1, rP int32
	var rQ, rR, rS, rT, fa, As, rU, fb, fc, rV, rW, rX, rY, h2, rZ, r0 int32
	var aa, r1, fd, fe, ff, r2, r3, r4, r5, r6, h3, h4, h5, h6, h7, cs int32
	var ct, cu, cv, cw, cx, dw, b0, r7, r8, fg, r9, sa, sb, sc, sd, se int32
	var sf, sg, sh, si, sj, sk, sl, sm, sn, so, aZ, At, Au, sp, sq, sr int32
	var h8, ss, dx, st, h9, su, ia, cy, cz, sv, sw, sx, fh, sy, sz, sA int32
	var sB, sC, sD, cA, fi, fj, Av, Aw, fk, sE, sF, sG, sH, sI, sJ, cB int32
	var Ax, Ay, Az, aC, b1, b2, aD, sK, fl, sL, sM, sN, sO, sP, sQ, sR int32
	var a0, aE, fm, ap, l, n, j, o, p, D, k, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, fn, sS, sT, fo, sU, sV, fp, sW int32
	var sX, fq, sY, sZ, fr, s0, s1, s2, s3, s4, s5, s6, ib, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, s7 int32
	var s8, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, dQ, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj, tk, tl, tm int32
	var tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC int32
	var tD, tE int32
	_, _, _, _, _, _, _, _ = up, wh, wk, wq, yQ, yT, y0, Aw
	T = 0
	tF = m.G0
	b = tF - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	ic = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ic {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ic + 1
dw:
	g = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	if g != 0 {
		goto dx
	}
	Q = 0
	l = l1
	n = Q
	j = T
	o = Q
	p = Q
	D = 1059
	k = Q
	q = Q
	r = Q
	s = Q
	t = Q
	u = Q
	v = Q
	w = Q
	x = Q
	y = Q
	z = Q
	A = Q
	B = Q
	C = Q
a:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fn == 0 {
		goto x
	}
	sS = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < sS {
		goto x
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = sT
	if sT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
x:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if fo == 0 {
		goto y
	}
	sU = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < sU {
		goto y
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = sV
	if sV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
y:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if fp == 0 {
		goto z
	}
	sW = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < sW {
		goto z
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = sX
	if sX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
z:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fq == 0 {
		goto A
	}
	sY = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < sY {
		goto A
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = sZ
	if sZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
A:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fr == 0 {
		goto B
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < s0 {
		goto B
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = s1
	if s1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
B:
	if k == 0 {
		goto C
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s2 {
		goto C
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = s3
	if s3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < s4 {
		goto D
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s5
	if s5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	s6 = m.G1
	Fn359(m, s6+42910, D, s6+2146)
	a = m.M
	ib = 0
	if p == ib {
		bb = l
		bc = n
		bd = o
		be = q
		bf = r
		bg = s
		bh = t
		bi = u
		bj = v
		bk = w
		bl = x
		bm = y
		bn = z
		bo = A
		bp = B
		bq = C
		dQ = ib
		goto j
	}
	dy = l
	dz = n
	dA = o
	dB = p
	dC = q
	dD = r
	dE = s
	dF = t
	dG = u
	dH = v
	dI = w
	dJ = x
	dK = y
	dL = z
	dM = A
	dN = B
	dO = C
	dP = ib
a3:
	s7 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < s7 {
		bb = dy
		bc = dz
		bd = dA
		be = dC
		bf = dD
		bg = dE
		bh = dF
		bi = dG
		bj = dH
		bk = dI
		bl = dJ
		bm = dK
		bn = dL
		bo = dM
		bp = dN
		bq = dO
		dQ = dP
		goto j
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = s8
	if s8 != 0 {
		bb = dy
		bc = dz
		bd = dA
		be = dC
		bf = dD
		bg = dE
		bh = dF
		bi = dG
		bj = dH
		bk = dI
		bl = dJ
		bm = dK
		bn = dL
		bo = dM
		bp = dN
		bq = dO
		dQ = dP
		goto j
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	bb = dy
	bc = dz
	bd = dA
	be = dC
	bf = dD
	bg = dE
	bh = dF
	bi = dG
	bj = dH
	bk = dI
	bl = dJ
	bm = dK
	bn = dL
	bo = dM
	bp = dN
	bq = dO
	dQ = dP
j:
	if bq == 0 {
		goto E
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < s9 {
		goto E
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ta
	if ta != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if bp == 0 {
		goto F
	}
	tb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < tb {
		goto F
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = tc
	if tc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
F:
	if bo == 0 {
		goto G
	}
	td = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < td {
		goto G
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = te
	if te != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
G:
	if bn == 0 {
		goto H
	}
	tf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < tf {
		goto H
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = tg
	if tg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
H:
	if bm == 0 {
		goto I
	}
	th = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < th {
		goto I
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ti
	if ti != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
I:
	if bc == 0 {
		goto J
	}
	tj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < tj {
		goto J
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = tk
	if tk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
J:
	if bd == 0 {
		goto K
	}
	tl = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < tl {
		goto K
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = tm
	if tm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
K:
	if bl == 0 {
		goto L
	}
	tn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < tn {
		goto L
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = to
	if to != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
L:
	if bk == 0 {
		goto M
	}
	tp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < tp {
		goto M
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = tq
	if tq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
M:
	if bj == 0 {
		goto N
	}
	tr = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < tr {
		goto N
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ts
	if ts != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
N:
	if bi == 0 {
		goto O
	}
	tt = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < tt {
		goto O
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = tu
	if tu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
O:
	if bh == 0 {
		goto P
	}
	tv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < tv {
		goto P
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = tw
	if tw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
P:
	if bg == 0 {
		goto Q
	}
	tx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < tx {
		goto Q
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ty
	if ty != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
Q:
	if bf == 0 {
		goto R
	}
	tz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < tz {
		goto R
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = tA
	if tA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	if be == 0 {
		goto S
	}
	tB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < tB {
		goto S
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = tC
	if tC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
S:
	if bb == 0 {
		goto T
	}
	tD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < tD {
		goto T
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = tE
	if tE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
T:
	m.G0 = b + 192
	return dQ
dx:
	id = 0
	d = m.Env.PyList_New(m, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	if d == 0 {
		S = 0
		l = l1
		n = S
		j = id
		o = S
		p = g
		D = 1060
		k = S
		q = S
		r = S
		s = S
		t = S
		u = S
		v = S
		w = S
		x = S
		y = S
		z = S
		A = S
		B = S
		C = S
		goto a
	}
	ie = 0
	h = m.Env.PySet_New(m, ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	if h == 0 {
		U = 0
		l = l1
		n = U
		j = ie
		o = U
		p = g
		D = 1062
		k = U
		q = U
		r = U
		s = U
		t = U
		u = U
		v = U
		w = U
		x = U
		y = U
		z = U
		A = U
		B = U
		C = d
		goto a
	}
	b3 = 0
	E = m.Env.PySet_New(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = E
	if E == 0 {
		X = 0
		l = l1
		n = X
		j = b3
		o = X
		p = g
		D = 1064
		k = X
		q = X
		r = X
		s = X
		t = X
		u = X
		v = X
		w = X
		x = X
		y = X
		z = X
		A = X
		B = h
		C = d
		goto a
	}
	tG = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[0])))
	tH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(tH)+72))
	if ih == 0 {
		goto dy
	}
	tI = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, l0, ig)
	a = m.M
	e = tI
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	if e != 0 {
		goto dA
	}
	ab = 0
	l = l1
	n = ab
	j = b3
	o = ab
	p = g
	D = 1065
	k = ab
	q = ab
	r = ab
	s = ab
	t = ab
	u = ab
	v = ab
	w = ab
	x = ab
	y = ab
	z = ab
	A = E
	B = h
	C = d
	goto a
dy:
	tJ = m.Env.PyObject_GetAttr(m, l0, ig)
	a = m.M
	e = tJ
	goto dz
dA:
	tK = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[1])))
	tL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(tL)+72))
	if ij == 0 {
		goto dB
	}
	tM = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, e, ii)
	a = m.M
	aF = tM
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aF
	if aF == 0 {
		fm = b3
		goto k
	}
	ik = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[2])))
	fs = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[3])))
	tP = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, tO, fs, tP)
	a = m.M
	if cC == 0 {
		goto dD
	}
	il = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < il {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = il + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	br = cC
dF:
	tT = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[4])))
	tU = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(tU)+72))
	if ip == 0 {
		goto dG
	}
	tV = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, br, io)
	a = m.M
	aG = tV
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aG
	if aG == 0 {
		fm = b3
		goto k
	}
	iq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iq {
		goto a4
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ir
	if ir != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < is {
		goto a5
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = it
	if it != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	iu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iu {
		goto a6
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iv
	if iv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a6:
	tX = m.G23
	tY = m.G24
	tZ = base.B2i32(aF == aG)
	if aF == aG {
		goto dI
	}
	P = tX
dJ:
	iw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iw {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = iw + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	t0 = m.G23
	if l2 == t0 {
		goto a7
	}
	t1 = m.G24
	if l2 == t1 {
		goto a7
	}
	t2 = m.G5
	if l2 != t2 {
		goto dL
	}
a7:
	t3 = m.G23
	iz = base.B2i32(l2 == t3)
dM:
	if iz == 0 {
		goto dN
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if iA < 1073741824 {
		fu = l2
		iC = iA
		goto a8
	}
	i = l2
a9:
	t4 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[5])))
	t5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(t5)+72))
	if iE == 0 {
		goto dO
	}
	t6 = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, l0, iD)
	a = m.M
	af = t6
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = af
	iF = 0
	iG = 1069
	if af == iF {
		goto U
	}
	iH = *(*int32)(unsafe.Add(a, uint32(af)+4))
	t8 = m.G12
	if iH == t8 {
		goto dQ
	}
	t9 = m.G29
	if iH != t9 {
		goto dR
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = af
	iI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iI {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = iI + 1
dS:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = iJ
	b4 = af
	fv = iJ
dT:
	iL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iL {
		goto ba
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iM
	if iM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ba:
	at = b + 116
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iN
	c = l1
	F = iN
l:
	if fv != 0 {
		goto dU
	}
	ub = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	uc = m.G12
	iO = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ub != uc {
		goto dV
	}
	if iO <= dS {
		goto bb
	}
	ud = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(ud+dS<<2)))
	iP = *(*int32)(unsafe.Add(a, uint32(fw)))
	if iP < 1073741824 {
		iR = iP
		fy = fw
		goto bc
	}
	fz = fw
bd:
	ue = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ue + 1
	R = fz
dW:
	if F == 0 {
		goto V
	}
	qk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < qk {
		goto V
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ql
	if ql != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	bP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	zw = *(*int32)(unsafe.Add(a, uint32(bP)+92))
	hu = zw
dX:
	bQ = *(*int32)(unsafe.Add(a, uint32(hu)))
	if bQ == 0 {
		goto dY
	}
	zx = m.G5
	if bQ != zx {
		goto dZ
	}
dY:
	qm = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	if qm != 0 {
		hu = qm
		goto dX
	}
	hv = 0
	am = hv
	an = hv
	ao = hv
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < qp {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = qp + 1
d1:
	zz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	zA = m.G28
	if zz != zA {
		bR = R
		e3 = -2147483646
		e4 = at
		goto W
	}
	hx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hx
	do = *(*int32)(unsafe.Add(a, uint32(R)+8))
	qq = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < qq {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = qq + 1
d2:
	qr = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < qr {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = qr + 1
d3:
	hy = 3
	hz = b + 112
	qs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < qs {
		bR = do
		e3 = hy
		e4 = hz
		goto W
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = qt
	if qt != 0 {
		bR = do
		e3 = hy
		e4 = hz
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bR = do
	e3 = hy
	e4 = hz
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	zB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = zB
	qu = 0
	dp = Fn345(m, bR, e4, e3, qu)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if e5 == qu {
		goto X
	}
	qv = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < qv {
		goto X
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = qw
	if qw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	qx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qx {
		goto be
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qy
	if qy != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
be:
	if dp == 0 {
		goto d4
	}
	qz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qz {
		goto bf
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = qA
	if qA != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bf:
	if am == 0 {
		goto Y
	}
	qB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qB {
		goto Y
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qC
	if qC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Y:
	if an == 0 {
		goto Z
	}
	qD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qD {
		goto Z
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qE
	if qE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	if ao == 0 {
		c = dp
		F = R
		goto l
	}
	qF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qF {
		c = dp
		F = R
		goto l
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qG
	if qG != 0 {
		c = dp
		F = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	c = dp
	F = R
	goto l
dB:
	tN = m.Env.PyObject_GetAttr(m, e, ii)
	a = m.M
	aF = tN
	goto dC
k:
	ap = 0
	l = l1
	n = ap
	j = fm
	o = ap
	p = g
	D = 1066
	k = ap
	q = ap
	r = ap
	s = ap
	t = ap
	u = ap
	v = ap
	w = ap
	x = ap
	y = ap
	z = e
	A = E
	B = h
	C = d
	goto a
dD:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto bg
	}
	tQ = m.G17
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tS = m.Env.PyErr_GivenExceptionMatches(m, im, tR)
	a = m.M
	if tS != 0 {
		goto d5
	}
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = in
	fm = in
	goto k
bg:
	ft = Fn362(m, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ft
	if ft == 0 {
		fm = b3
		goto k
	}
	br = ft
	goto dF
d5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dG:
	tW = m.Env.PyObject_GetAttr(m, br, io)
	a = m.M
	aG = tW
	goto dH
dI:
	P = tY
	goto dJ
dL:
	ix = 0
	iy = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if ix <= iy {
		iz = iy
		goto dM
	}
	aq = 0
	l = l1
	n = aq
	j = ix
	o = aq
	p = g
	D = 1067
	k = aq
	q = aq
	r = aq
	s = aq
	t = aq
	u = aq
	v = aq
	w = aq
	x = aq
	y = P
	z = e
	A = E
	B = h
	C = d
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(fu))) = iC + 1
	i = fu
	goto a9
dN:
	iB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iB {
		i = l0
		goto a9
	}
	fu = l0
	iC = iB
	goto a8
dO:
	t7 = m.Env.PyObject_GetAttr(m, l0, iD)
	a = m.M
	af = t7
	goto dP
U:
	aE = 0
	l = l1
	n = i
	j = iF
	o = aE
	p = g
	D = iG
	k = aE
	q = aE
	r = aE
	s = aE
	t = aE
	u = aE
	v = aE
	w = aE
	x = aE
	y = P
	z = e
	A = E
	B = h
	C = d
	goto a
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = -1
	dR = m.Env.PyObject_GetIter(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dR
	if dR == 0 {
		goto U
	}
	ua = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(ua)+112))
	if iK == 0 {
		goto U
	}
	b4 = dR
	fv = iK
	goto dT
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ao
	qH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qH
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if e6 == qH {
		goto aa
	}
	qI = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < qI {
		goto aa
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = qJ
	if qJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
aa:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hA
	qK = *(*int32)(unsafe.Add(a, uint32(bP)+88))
	zC = m.G35
	cn = 1071
	if qK == hA {
		aC = am
		b1 = cn
		b2 = an
		aD = ao
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(qK)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(zC)))
	if bS == a7 {
		goto b
	}
	zD = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	qL = *(*int32)(unsafe.Add(a, uint32(zD)+84))
	if qL&67108864 == 0 {
		goto d6
	}
	zE = Fn541(m, bS, a7)
	a = m.M
	hE = zE
bh:
	if hE != 0 {
		goto b
	}
bi:
	zM = m.G15
	qQ = *(*int32)(unsafe.Add(a, uint32(bP)+88))
	if qQ == 0 {
		aC = am
		b1 = cn
		b2 = an
		aD = ao
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(qQ)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(zM)))
	if bT == a8 {
		goto b
	}
	zN = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(zN)+84))
	if qR&67108864 == 0 {
		goto d7
	}
	zO = Fn541(m, bT, a8)
	a = m.M
	hI = zO
bj:
	if hI != 0 {
		goto b
	}
bk:
	zW = m.G44
	qW = *(*int32)(unsafe.Add(a, uint32(bP)+88))
	if qW == 0 {
		aC = am
		b1 = cn
		b2 = an
		aD = ao
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(qW)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(zW)))
	if bU == a9 {
		goto b
	}
	zX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(zX)+84))
	if qX&67108864 == 0 {
		goto d8
	}
	zY = Fn541(m, bU, a9)
	a = m.M
	hM = zY
bl:
	if hM == 0 {
		aC = am
		b1 = cn
		b2 = an
		aD = ao
		goto e
	}
b:
	q2 = m.G1
	Fn359(m, q2+42910, 1071, q2+2146)
	a = m.M
	Fn531(m, bP, b+180, b+160, b+184)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	q3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < q3 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = q3 + 1
d9:
	bV = 0
	co = m.Env.PyDict_New(m)
	a = m.M
	if co == bV {
		cs = bV
		ct = bV
		cu = bV
		cv = bV
		cw = bV
		cx = bV
		goto bm
	}
	dq = 0
	q4 = m.Env.PySet_New(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q4
	if q4 == dq {
		goto ab
	}
	q5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[2])))
	hN = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[6])))
	z7 = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	dr = m.Env.X_PyDict_GetItem_KnownHash(m, z6, hN, z7)
	a = m.M
	if dr == 0 {
		goto ea
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < q6 {
		as = dr
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = q6 + 1
	as = dr
bn:
	q9 = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[2])))
	hO = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[7])))
	Ac = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	ds = m.Env.X_PyDict_GetItem_KnownHash(m, Ab, hO, Ac)
	a = m.M
	if ds == 0 {
		goto eb
	}
	ra = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ra {
		aB = ds
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ra + 1
	aB = ds
bo:
	rd = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[2])))
	hP = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[8])))
	Ah = *(*int32)(unsafe.Add(a, uint32(hP)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, Ag, hP, Ah)
	a = m.M
	if dt == 0 {
		goto ec
	}
	re = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < re {
		bW = dt
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = re + 1
	bW = dt
bp:
	Al = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	Am = m.G28
	if Al == Am {
		goto ed
	}
	cp = aB
	bX = 0
	rl = at
	rm = -2147483647
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	An = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[9])))
	if bY == 0 {
		fd = cp
		fe = bX
		ff = bW
		goto ac
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rn {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = rn + 1
ef:
	hS = m.Env.PyObject_Vectorcall(m, cp, rl, rm, bY)
	a = m.M
	if bX == 0 {
		goto ad
	}
	ro = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ro {
		goto ad
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = rp
	if rp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ad:
	rq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < rq {
		goto bq
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = rr
	if rr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bq:
	rs = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rs {
		goto br
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rt
	if rt != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
br:
	ru = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ru {
		goto bs
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = rv
	if rv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bs:
	if hS != 0 {
		goto eg
	}
	hT = 0
	fd = hT
	fe = hT
	ff = hT
ac:
	h3 = as
	h4 = fd
	h5 = fe
	h6 = ff
	h7 = 0
bt:
	cs = h3
	ct = h4
	cu = h5
	cv = 0
	cw = h6
	cx = h7
bm:
	dw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b0
	if co == b0 {
		goto ae
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < r7 {
		goto ae
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = r8
	if r8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ae:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fg == 0 {
		goto af
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < r9 {
		goto af
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = sa
	if sa != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
af:
	sb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sb
	if cv == sb {
		goto ag
	}
	sc = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < sc {
		goto ag
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = sd
	if sd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ag:
	if cs == 0 {
		goto ah
	}
	se = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < se {
		goto ah
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = sf
	if sf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ah:
	if cx == 0 {
		goto ai
	}
	sg = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < sg {
		goto ai
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = sh
	if sh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ai:
	if cu == 0 {
		goto aj
	}
	si = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < si {
		goto aj
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = sj
	if sj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aj:
	if ct == 0 {
		goto ak
	}
	sk = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < sk {
		goto ak
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = sl
	if sl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ak:
	if cw == 0 {
		goto al
	}
	sm = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < sm {
		goto al
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = sn
	if sn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
al:
	so = *(*int32)(unsafe.Add(a, uint32(dw)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(so)))
	At = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(so))) = At
	if aZ == 0 {
		goto eh
	}
	Au = m.G5
	if aZ != Au {
		goto ei
	}
eh:
	sp = 0
	if aZ == sp {
		goto am
	}
	sq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < sq {
		goto am
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = sr
	if sr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
am:
	su = 0
	ia = sp
	cy = su
	cz = su
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	Fn531(m, dw, b+152, b+148, b+144)
	a = m.M
	sv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < sv {
		goto bu
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = sw
	if sw != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bu:
	sx = *(*int32)(unsafe.Add(a, uint32(dw)+92))
	fh = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = ia
	if fh == 0 {
		goto an
	}
	sy = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < sy {
		goto an
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = sz
	if sz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
an:
	if cy == 0 {
		goto ao
	}
	sA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < sA {
		goto ao
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = sB
	if sB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ao:
	if cz == 0 {
		goto ap
	}
	sC = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < sC {
		goto ap
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = sD
	if sD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if fj == 0 {
		goto bv
	}
	Av = *(*int32)(unsafe.Add(a, uint32(fj)+20))
	if Av == cA {
		goto bv
	}
	Aw = m.Env.PyException_SetTraceback(m, fj, cA)
	a = m.M
bv:
	fk = *(*int32)(unsafe.Add(a, uint32(dw)+88))
	*(*int32)(unsafe.Add(a, uint32(dw)+88)) = fj
	if fk == 0 {
		goto aq
	}
	sE = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < sE {
		goto aq
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = sF
	if sF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
aq:
	if fi == 0 {
		goto ar
	}
	sG = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < sG {
		goto ar
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = sH
	if sH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
ar:
	if cA == 0 {
		goto as
	}
	sI = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < sI {
		goto as
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = sJ
	if sJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
as:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cB
	Ax = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Az = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aC = Az
	b1 = 1073
	b2 = Ay
	aD = Ax
e:
	sK = *(*int32)(unsafe.Add(a, uint32(bP)+92))
	fl = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = b2
	if fl == 0 {
		goto at
	}
	sL = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < sL {
		goto at
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = sM
	if sM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
at:
	if aC == 0 {
		goto au
	}
	sN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < sN {
		goto au
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = sO
	if sO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
au:
	sP = 0
	if aD == sP {
		goto av
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < sQ {
		goto av
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = sR
	if sR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	a0 = 0
	l = c
	n = i
	j = sP
	o = R
	p = g
	D = b1
	k = a0
	q = a0
	r = a0
	s = a0
	t = a0
	u = a0
	v = a0
	w = a0
	x = a0
	y = P
	z = e
	A = E
	B = h
	C = d
	goto a
g:
	aX = 0
	l = c
	n = i
	j = dm
	o = F
	p = g
	D = dn
	k = aX
	q = aX
	r = aX
	s = aX
	t = aX
	u = aX
	v = aX
	w = aX
	x = aX
	y = P
	z = e
	A = E
	B = h
	C = d
	goto a
aw:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+188))
	iU = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < iU {
		goto bw
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = iV
	if iV != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
bw:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fB
	ui = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[10])))
	uj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(uj)+72))
	if iX == fB {
		goto ek
	}
	uk = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, l0, iW)
	a = m.M
	ag = uk
el:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ag
	dT = 0
	cE = 1075
	if ag == dT {
		dm = dT
		dn = cE
		goto g
	}
	um = m.G5
	if ag != um {
		goto em
	}
	iY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = iY + 16104
	un = m.G4
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	up = m.Env.PyErr_Format(m, uo, iY+102649, b)
	a = m.M
	dm = dT
	dn = cE
	goto g
bb:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cD
	goto aw
dU:
	iS = m.T0[fv].(func(*base.Module, int32) int32)(m, b4)
	a = m.M
	if iS != 0 {
		R = iS
		goto dW
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bs
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == bs {
		goto aw
	}
	uf = m.G30
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	uh = Fn383(m, iT, ug)
	a = m.M
	if uh == 0 {
		dm = bs
		dn = iG
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bc:
	*(*int32)(unsafe.Add(a, uint32(fy))) = iR + 1
	fz = fy
	goto bd
dV:
	if iO <= dS {
		goto bb
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b4+16+dS<<2)))
	iQ = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < iQ {
		fz = fx
		goto bd
	}
	iR = iQ
	fy = fx
	goto bc
ek:
	ul = m.Env.PyObject_GetAttr(m, l0, iW)
	a = m.M
	ag = ul
	goto el
em:
	iZ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	uq = m.G9
	ur = m.G1
	if iZ == uq {
		goto en
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[11])))
	us = m.G33
	if iZ != us {
		goto eo
	}
en:
	i1 = m.Env.PyDict_Size(m, ag)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i2 {
		cF = ag
		fE = i1
		fF = 1
		goto bx
	}
	i3 = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = i2 + i3
	cF = ag
	fE = i1
	fF = i3
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cF
	if cF == 0 {
		dm = dT
		dn = cE
		goto g
	}
	fG = cF
	i9 = fE
	ja = fF
ep:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	jb = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < jb {
		goto by
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = jc
	if jc != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fG
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ar
	G = ar
	H = ar
	I = ar
	bu = fG
	J = ar
	K = ar
ax:
	dW = 0
	uw = Fn502(m, bu, i9, b+176, b+160, b+184, ja)
	a = m.M
	switch uw + 1 {
	case 0:
		l = c
		n = i
		j = dW
		o = F
		p = g
		D = cE
		k = dW
		q = ar
		r = dW
		s = dW
		t = G
		u = H
		v = I
		w = J
		x = K
		y = P
		z = e
		A = E
		B = h
		C = d
		goto a
	case 1:
		goto eq
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if K == 0 {
		goto ay
	}
	jd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jd {
		goto ay
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = je
	if je != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	f = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if J == 0 {
		goto az
	}
	jf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jf {
		goto az
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jg
	if jg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	jh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jh {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jh + 1
er:
	ux = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[12])))
	uy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(uy)+72))
	if jj == 0 {
		goto es
	}
	uz = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, f, ji)
	a = m.M
	bv = uz
et:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bv
	if bv == 0 {
		goto m
	}
	jk = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[2])))
	fI = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[13])))
	uC = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, uB, fI, uC)
	a = m.M
	if cG == 0 {
		goto eu
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jl {
		b5 = cG
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = jl + 1
	b5 = cG
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	uI = m.Env.PyObject_VectorcallMethod(m, uH, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = uI
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jo {
		goto bA
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jp
	if jp != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	jq = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jq {
		goto bB
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jr
	if jr != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	js = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < js {
		goto bC
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jt
	if jt != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bC:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aH == 0 {
		goto m
	}
	if I == 0 {
		goto aA
	}
	ju = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ju {
		goto aA
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jv
	if jv != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jw
	jx = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[2])))
	fJ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[13])))
	uK = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, uJ, fJ, uK)
	a = m.M
	if cH == jw {
		goto ev
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jy {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = jy + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cH
	c2 = cH
ex:
	na = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < na {
		goto bD
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = nb
	if nb != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	gJ = 1
	if aH == c2 {
		goto ey
	}
	ey = gJ
	N = aH
aB:
	nJ = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[2])))
	gN = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[13])))
	xJ = *(*int32)(unsafe.Add(a, uint32(gN)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, xI, gN, xJ)
	a = m.M
	if c5 == 0 {
		goto ez
	}
	nK = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nK {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = nK + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c5
	c6 = c5
eB:
	nM = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < nM {
		goto bE
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = nN
	if nN != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if N != c6 {
		goto eC
	}
	xN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[15])))
	xO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(xO)+72))
	if nP == 0 {
		goto eD
	}
	xP = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, f, nO)
	a = m.M
	aP = xP
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aP
	if aP != 0 {
		goto eF
	}
	dk = 1083
	dl = N
n:
	qi = 0
	hp = qi
	hq = dk
	hr = qi
	hs = ar
	ht = dl
bF:
	qj = 0
	eU = hp
	eV = hq
	eW = hr
	eX = hs
	eY = qj
	eZ = qj
	e0 = G
	e1 = H
	e2 = ht
aC:
	l = c
	n = i
	j = eU
	o = F
	p = g
	D = eV
	k = eW
	q = eX
	r = eY
	s = eZ
	t = e0
	u = e1
	v = e2
	w = f
	x = au
	y = P
	z = e
	A = E
	B = h
	C = d
	goto a
bG:
	fG = bt
	i9 = i4
	ja = 0
	goto ep
eo:
	if i0 == 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	i4 = 0
	bt = m.Env.PyObject_VectorcallMethod(m, i0, b+112, int32(-2147483647), i4)
	a = m.M
	if bt != 0 {
		goto eH
	}
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i5
	dm = i5
	dn = cE
	goto g
o:
	cF = dU
	fE = 0
	fF = dV
	goto bx
eG:
	uv = m.Env.PyObject_GetIter(m, ag)
	a = m.M
	dU = uv
	dV = 0
	goto o
eH:
	i6 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ut = m.G29
	if i6 == ut {
		goto bG
	}
	uu = m.G12
	if i6 == uu {
		goto bG
	}
	fC = m.Env.PyObject_GetIter(m, bt)
	a = m.M
	fD = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < i7 {
		dU = fC
		dV = fD
		goto o
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = i8
	if i8 != 0 {
		dU = fC
		dV = fD
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	dU = fC
	dV = fD
	goto o
m:
	dk = 1076
	dl = I
	goto n
aD:
	qh = 0
	eU = hl
	eV = hm
	eW = hn
	eX = ho
	eY = qh
	eZ = qh
	e0 = G
	e1 = H
	e2 = aH
	goto aC
bH:
	hl = qf
	hm = qg
	hn = 0
	ho = ar
	goto aD
aE:
	qf = 0
	qg = 1078
	goto bH
bI:
	qe = 0
	hl = qc
	hm = qd
	hn = qe
	ho = qe
	goto aD
aF:
	qc = hk
	qd = 1078
	goto bI
bJ:
	qf = c
	qg = 1079
	goto bH
bK:
	dk = 1084
	dl = N
	goto n
eI:
	hp = aT
	hq = aU
	hr = aV
	hs = 0
	ht = aW
	goto bF
eq:
	jB = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jB {
		goto bL
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jC
	if jC != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bL:
	if tZ == 0 {
		goto eJ
	}
	jD = 0
	bA = jD
	bB = jD
	ac = E
bM:
	vQ = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[16])))
	vR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(vR)+72))
	if lp == 0 {
		goto eK
	}
	vS = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, l0, lo)
	a = m.M
	aj = vS
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aj
	gc = 0
	aJ = 1119
	if aj == gc {
		goto bN
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	vU = m.G12
	if lq == vU {
		goto eM
	}
	vV = m.G29
	if lq != vV {
		goto eN
	}
eM:
	lr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if lr <= 1073741823 {
		goto eO
	}
	cV = 0
	O = aj
	ef = 0
aG:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lw
	lx = F
	Z = g
	ly = lw
	lz = ef
eP:
	lA = lx
	lB = ly
	lC = lz
eQ:
	eg = lB
	bC = lC
	eh = lA
eR:
	if cV != 0 {
		goto eS
	}
	vY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	vZ = m.G12
	lD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if vY != vZ {
		goto eT
	}
	if lD <= bC {
		goto p
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(v0+bC<<2)))
	lE = *(*int32)(unsafe.Add(a, uint32(ge)))
	if lE < 1073741824 {
		gg = ge
		lG = lE
		goto bO
	}
	ei = ge
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ei
	V = ei
	eo = bC + 1
eU:
	l5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	wb = m.G29
	if l5 == wb {
		goto eV
	}
	wc = m.G12
	if l5 != wc {
		goto eW
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if l6 != 2 {
		cZ = l6
		goto bQ
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(l7)))
	l8 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < l8 {
		l9 = l7
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = l8 + 1
	wd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	l9 = wd
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	ma = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < ma {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = ma + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gr
bR:
	mg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mg {
		goto bS
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mh
	if mh != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	wl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	av = wl
eZ:
	Fn325(m, eg)
	a = m.M
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mt
	ad = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn325(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mt
	wt = m.G23
	if av == wt {
		goto bT
	}
	wu = m.G24
	if av == wu {
		goto bT
	}
	wv = m.G5
	if av != wv {
		goto e0
	}
bT:
	ww = m.G23
	mw = base.B2i32(av == ww)
e1:
	if mw == 0 {
		goto e2
	}
	wx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if wx != 0 {
		eg = av
		bC = eo
		eh = ad
		goto eR
	}
e2:
	bE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn542(m, bE, b+164, b+168, b+172)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mx {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = mx + 1
e3:
	wy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	wz = m.G28
	if wy == wz {
		goto e4
	}
	bF = ad
	c0 = 0
	eq = at
	er = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c0
	mC = 0
	gA = Fn345(m, bF, eq, er, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gA
	Fn325(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mD {
		goto bU
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = mE
	if mE != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bU:
	mF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mF
	if gA == mF {
		goto e5
	}
	mG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mG {
		goto bV
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mH
	if mH != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bV:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = es
	wA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn325(m, wA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = es
	wB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn325(m, wB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = es
	wC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn325(m, wC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	lx = ad
	Z = gA
	ly = av
	lz = eo
	goto eP
es:
	uA = m.Env.PyObject_GetAttr(m, f, ji)
	a = m.M
	bv = uA
	goto et
eu:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm == 0 {
		goto e6
	}
	uD = m.G17
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = m.Env.PyErr_GivenExceptionMatches(m, jm, uE)
	a = m.M
	if uF == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e6:
	jn = Fn362(m, fI)
	a = m.M
	if jn == 0 {
		goto m
	}
	b5 = jn
	goto bz
ev:
	jz = m.Env.PyErr_Occurred(m)
	a = m.M
	if jz == 0 {
		goto bW
	}
	uL = m.G17
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = m.Env.PyErr_GivenExceptionMatches(m, jz, uM)
	a = m.M
	if uN != 0 {
		goto e7
	}
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jA
	hk = jA
	goto aF
bW:
	fK = Fn362(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fK
	if fK != 0 {
		c2 = fK
		goto ex
	}
	goto aE
e7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bW
bX:
	l = c
	n = i
	j = m9
	o = F
	p = g
	D = 1114
	k = ai
	q = 0
	r = cT
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = P
	z = e
	A = ah
	B = h
	C = d
	goto a
aI:
	l = c
	n = i
	j = gF
	o = F
	p = g
	D = gG
	k = gH
	q = 0
	r = gI
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = P
	z = e
	A = ah
	B = h
	C = d
	goto a
eJ:
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[17])))
	b6 = Fn344(m, uP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b6
	uQ = m.G23
	jE = 0
	jF = 1106
	if b6 == 0 {
		dX = 0
		l = c
		n = i
		j = jE
		o = F
		p = g
		D = jF
		k = dX
		q = dX
		r = dX
		s = dX
		t = G
		u = H
		v = I
		w = J
		x = K
		y = uQ
		z = e
		A = E
		B = h
		C = d
		goto a
	}
	jG = m.Env.PyObject_IsInstance(m, c, b6)
	a = m.M
	uR = m.G23
	if jG == -1 {
		dY = 0
		l = c
		n = i
		j = jE
		o = F
		p = g
		D = jF
		k = dY
		q = dY
		r = dY
		s = dY
		t = G
		u = H
		v = I
		w = J
		x = K
		y = uR
		z = e
		A = E
		B = h
		C = d
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jH {
		goto bY
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jI
	if jI != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bY:
	if jG == 0 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	jJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jJ {
		fL = c
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jJ + 1
	uS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fL = uS
e9:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fL
	uT = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[18])))
	b7 = m.Env.PyObject_VectorcallMethod(m, uU, b+112, int32(-2147483647), cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b7
	Fn325(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cI
	uV = m.G23
	jK = 1107
	if b7 != 0 {
		goto fa
	}
	dZ = 0
	l = c
	n = i
	j = cI
	o = F
	p = g
	D = jK
	k = dZ
	q = dZ
	r = dZ
	s = dZ
	t = G
	u = H
	v = I
	w = J
	x = K
	y = uV
	z = e
	A = E
	B = h
	C = d
	goto a
h:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(cN))) = j0
	*(*int32)(unsafe.Add(a, uint32(cM))) = j0
	u2 = m.G23
	if L == u2 {
		goto bZ
	}
	u3 = m.G24
	if L == u3 {
		goto bZ
	}
	u4 = m.G5
	if L != u4 {
		goto fb
	}
bZ:
	u5 = m.G23
	j3 = base.B2i32(L == u5)
fc:
	if j3 != 0 {
		goto fd
	}
	bA = 0
	bB = L
	ac = E
	goto bM
b0:
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
	cM = jW
	L = jX
	cN = jZ
	goto h
e8:
	jP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jP {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jP + 1
fe:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[19])))
	uZ = m.Env.PyObject_VectorcallMethod(m, uY, b+112, int32(-2147483647), cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = uZ
	Fn325(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cK
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	u0 = m.G23
	jR = 1109
	if jQ != 0 {
		goto ff
	}
	d1 = 0
	l = c
	n = i
	j = cK
	o = F
	p = g
	D = jR
	k = d1
	q = d1
	r = d1
	s = d1
	t = G
	u = H
	v = I
	w = J
	x = K
	y = u0
	z = e
	A = E
	B = h
	C = d
	goto a
fa:
	cJ = m.Env.PyNumber_Subtract(m, b7, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cJ
	uW = m.G23
	if cJ == 0 {
		d0 = 0
		l = c
		n = i
		j = cI
		o = F
		p = g
		D = jK
		k = d0
		q = d0
		r = d0
		s = d0
		t = G
		u = H
		v = I
		w = J
		x = K
		y = uW
		z = e
		A = E
		B = h
		C = d
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if !(jL <= 1073741823) {
		cM = b + 188
		L = cJ
		cN = b + 184
		goto h
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jM
	jN = b + 184
	jO = b + 188
	if jM == 0 {
		jW = jO
		jX = cJ
		jY = b7
		jZ = jN
		goto b0
	}
	cM = jO
	L = cJ
	cN = jN
	goto h
ff:
	cL = m.Env.PyNumber_Subtract(m, jQ, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cL
	u1 = m.G23
	if cL == 0 {
		d2 = 0
		l = c
		n = i
		j = cK
		o = F
		p = g
		D = jR
		k = d2
		q = d2
		r = d2
		s = d2
		t = G
		u = H
		v = I
		w = J
		x = K
		y = u1
		z = e
		A = E
		B = h
		C = d
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	jS = *(*int32)(unsafe.Add(a, uint32(fM)))
	if !(jS <= 1073741823) {
		cM = b + 184
		L = cL
		cN = b + 188
		goto h
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = jT
	jU = b + 188
	jV = b + 184
	if jT != 0 {
		cM = jV
		L = cL
		cN = jU
		goto h
	}
	jW = jV
	jX = cL
	jY = fM
	jZ = jU
	goto b0
fb:
	j1 = 0
	j2 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	u6 = m.G23
	if j1 <= j2 {
		j3 = j2
		goto fc
	}
	fN = 0
	l = c
	n = i
	j = j1
	o = F
	p = g
	D = 1110
	k = fN
	q = fN
	r = fN
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = u6
	z = e
	A = E
	B = h
	C = d
	goto a
fd:
	ah = m.Env.PyNumber_InPlaceOr(m, E, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ah
	u7 = m.G23
	d3 = 0
	if ah == 0 {
		fO = 0
		l = c
		n = i
		j = d3
		o = F
		p = g
		D = 1111
		k = fO
		q = fO
		r = fO
		s = L
		t = G
		u = H
		v = I
		w = J
		x = K
		y = u7
		z = e
		A = E
		B = h
		C = d
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < j4 {
		goto b1
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = j5
	if j5 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b1:
	u8 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[1])))
	u9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(u9)+72))
	if j7 == 0 {
		goto fg
	}
	va = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, e, j6)
	a = m.M
	bw = va
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
	vc = m.G23
	fP = 1112
	if bw != 0 {
		goto fi
	}
	fQ = 0
	l = c
	n = i
	j = d3
	o = F
	p = g
	D = fP
	k = fQ
	q = fQ
	r = fQ
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = vc
	z = e
	A = ah
	B = h
	C = d
	goto a
fg:
	vb = m.Env.PyObject_GetAttr(m, e, j6)
	a = m.M
	bw = vb
	goto fh
fi:
	vd = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[3])))
	cO = Fn344(m, ve)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cO
	vf = m.G23
	if cO == 0 {
		fR = 0
		l = c
		n = i
		j = d3
		o = F
		p = g
		D = fP
		k = fR
		q = fR
		r = fR
		s = L
		t = G
		u = H
		v = I
		w = J
		x = K
		y = vf
		z = e
		A = ah
		B = h
		C = d
		goto a
	}
	vg = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[20])))
	vh = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(vh)+72))
	if j9 == 0 {
		goto fj
	}
	vi = m.T0[j9].(func(*base.Module, int32, int32) int32)(m, cO, j8)
	a = m.M
	b8 = vi
fk:
	vk = m.G23
	if b8 != 0 {
		goto fl
	}
	fS = 0
	l = c
	n = i
	j = d3
	o = F
	p = g
	D = fP
	k = fS
	q = fS
	r = fS
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = vk
	z = e
	A = ah
	B = h
	C = d
	goto a
fj:
	vj = m.Env.PyObject_GetAttr(m, cO, j8)
	a = m.M
	b8 = vj
	goto fk
fl:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ka = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < ka {
		goto b2
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = kb
	if kb != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	kc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kc {
		goto b3
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kd
	if kd != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	ke = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ke {
		goto b4
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kf
	if kf != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
b4:
	if bw != b8 {
		goto fm
	}
	kg = *(*int32)(unsafe.Add(a, uint32(L)+4))
	vl = m.G12
	if kg == vl {
		goto fn
	}
	vm = m.G29
	if kg != vm {
		goto fo
	}
fn:
	kh = 0
	ki = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ki {
		ai = L
		f6 = kh
		d9 = kh
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ki + 1
	kj = 0
	ai = L
	f6 = kj
	d9 = kj
b5:
	bz = f6
	cb = 0
fp:
	if d9 != 0 {
		goto fq
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	vK = m.G12
	lb = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if vJ != vK {
		goto fr
	}
	if lb <= bz {
		goto q
	}
	vL = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(vL+bz<<2)))
	lc = *(*int32)(unsafe.Add(a, uint32(f7)))
	if lc < 1073741824 {
		f9 = f7
		le = lc
		goto b6
	}
	ea = f7
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ea
	li = bz + 1
	cT = ea
fs:
	Fn325(m, cb)
	a = m.M
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gb
	cc = Fn551(m, c, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cc
	if cc == gb {
		m9 = gb
		goto bX
	}
	lj = 0
	vP = m.Env.PyObject_SetItem(m, g, cT, cc)
	a = m.M
	if vP < lj {
		m9 = lj
		goto bX
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < lk {
		goto b8
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ll
	if ll != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	bz = li
	cb = cT
	goto fp
i:
	bA = cU
	bB = L
	ac = ah
	goto bM
b9:
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
	cU = ln
	goto i
fm:
	vq = m.G23
	ko = 1116
	Y = m.Env.PySequence_List(m, L)
	a = m.M
	if Y != 0 {
		goto ft
	}
	d5 = 0
	l = c
	n = i
	j = d5
	o = F
	p = g
	D = ko
	k = d5
	q = d5
	r = d5
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = vq
	z = e
	A = ah
	B = h
	C = d
	goto a
fo:
	vn = m.G23
	kk = 0
	kl = 1113
	d4 = m.Env.PyObject_GetIter(m, L)
	a = m.M
	if d4 == 0 {
		fU = 0
		l = c
		n = i
		j = kk
		o = F
		p = g
		D = kl
		k = fU
		q = fU
		r = fU
		s = L
		t = G
		u = H
		v = I
		w = J
		x = K
		y = vn
		z = e
		A = ah
		B = h
		C = d
		goto a
	}
	vo = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	km = *(*int32)(unsafe.Add(a, uint32(vo)+112))
	vp = m.G23
	if km != 0 {
		ai = d4
		f6 = -1
		d9 = km
		goto b5
	}
	kn = 0
	l = c
	n = i
	j = kk
	o = F
	p = g
	D = kl
	k = d4
	q = kn
	r = kn
	s = L
	t = G
	u = H
	v = I
	w = J
	x = K
	y = vp
	z = e
	A = ah
	B = h
	C = d
	goto a
ft:
	kp = 0
	vr = m.Env.PyList_Sort(m, Y)
	a = m.M
	vs = m.G23
	if !(kp <= vr) {
		kq = 0
		l = c
		n = i
		j = kp
		o = F
		p = g
		D = ko
		k = Y
		q = kq
		r = kq
		s = L
		t = G
		u = H
		v = I
		w = J
		x = K
		y = vs
		z = e
		A = ah
		B = h
		C = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Y
	cP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cP {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cP + 1
	if cP == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cP
	if cP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ks = *(*int32)(unsafe.Add(a, uint32(b)+160))
	vt = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if 1 <= vt {
		goto fu
	}
	vu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	d8 = 0
	kY = ks
	kZ = vu
	k0 = kr
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kY
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kZ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < k1 {
		cU = d8
		goto i
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = k2
	if k2 != 0 {
		cU = d8
		goto i
	}
	lm = Y
	ln = d8
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = la
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k9
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k8
	gF = kx
	gG = 1117
	gH = k7
	gI = bx
	goto aI
cb:
	k7 = 0
	k8 = k4
	k9 = k5
	la = k6
	goto ca
cc:
	k4 = k3
	k5 = aI
	k6 = 0
	goto cb
fu:
	fV = 0
	kt = fV
	fW = kr
	ku = fV
	fX = fV
	kv = ks
fw:
	vv = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(vv+fX)))
	kw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kw {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = kw + 1
fx:
	Fn325(m, kt)
	a = m.M
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kx
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[7])))
	aI = Fn344(m, vx)
	a = m.M
	if aI != 0 {
		goto fy
	}
	k4 = fW
	k5 = 0
	k6 = kv
	goto cb
fz:
	d8 = bx
	kY = cS
	kZ = cS
	k0 = cS
	goto fv
fy:
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[21])))
	a1 = Fn344(m, vz)
	a = m.M
	if a1 == 0 {
		k3 = fW
		goto cc
	}
	vA = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	vB = m.G28
	if vA == vB {
		goto fA
	}
	f0 = 0
	cQ = a1
	kC = -2147483648
	kD = at
fB:
	kE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kE
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f0
	b9 = Fn345(m, cQ, kD, kC, kE)
	a = m.M
	Fn325(m, f0)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < kF {
		goto cd
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = kG
	if kG != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cd:
	if b9 != 0 {
		goto fC
	}
	k3 = 0
	goto cc
fA:
	fY = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < ky {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ky + 1
fD:
	kz = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < kz {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = kz + 1
fE:
	kA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kA {
		goto ce
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kB
	if kB != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ce:
	f0 = fZ
	cQ = fY
	kC = 1
	kD = b + 112
	goto fB
fC:
	vC = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	vD = m.G28
	if vC == vD {
		goto fF
	}
	d6 = -2147483647
	d7 = at
	a2 = aI
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	vE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = vE
	vF = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[9])))
	if by == 0 {
		kT = b9
		kU = a2
		goto fG
	}
	kL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kL {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = kL + 1
fH:
	ca = m.Env.PyObject_Vectorcall(m, a2, d7, d6, by)
	a = m.M
	vG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn325(m, vG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	kM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kM {
		goto cf
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = kN
	if kN != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cf:
	kO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kO {
		goto cg
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kP
	if kP != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cg:
	kQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kQ {
		goto ch
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kR
	if kR != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ch:
	if ca != 0 {
		goto fI
	}
	kS = 0
	kT = kS
	kU = kS
fG:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kT
	gF = f4
	gG = 1117
	gH = f4
	gI = bx
	goto aI
fF:
	f1 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f1
	cR = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < kH {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = kH + 1
fJ:
	kI = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kI {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = kI + 1
fK:
	f2 = 2
	f3 = b + 112
	kJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kJ {
		d6 = f2
		d7 = f3
		a2 = cR
		goto aK
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kK
	if kK != 0 {
		d6 = f2
		d7 = f3
		a2 = cR
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	d6 = f2
	d7 = f3
	a2 = cR
	goto aK
fI:
	vH = Fn550(m, d, ca)
	a = m.M
	if vH == -1 {
		f5 = 0
		k7 = ca
		k8 = f5
		k9 = f5
		la = f5
		goto ca
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kV {
		goto ci
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kW
	if kW != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ci:
	cS = 0
	kX = ku + 1
	vI = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if kX < vI {
		kt = bx
		fW = cS
		ku = kX
		fX = fX + 4
		kv = cS
		goto fw
	}
	goto fz
q:
	lg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lg {
		cU = cb
		goto i
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lh
	if lh == 0 {
		lm = ai
		ln = cb
		goto b9
	}
	cU = cb
	goto i
fq:
	ga = m.T0[d9].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ga
	if ga != 0 {
		li = bz
		cT = ga
		goto fs
	}
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf == 0 {
		goto q
	}
	vM = m.G30
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	vO = Fn383(m, lf, vN)
	a = m.M
	if vO != 0 {
		goto fL
	}
	gF = 0
	gG = 1113
	gH = ai
	gI = cb
	goto aI
b6:
	*(*int32)(unsafe.Add(a, uint32(f9))) = le + 1
	ea = f9
	goto b7
fr:
	if lb <= bz {
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ai+16+bz<<2)))
	ld = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < ld {
		ea = f8
		goto b7
	}
	f9 = f8
	le = ld
	goto b6
fL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
eK:
	vT = m.Env.PyObject_GetAttr(m, l0, lo)
	a = m.M
	aj = vT
	goto eL
bN:
	m8 = 0
	l = c
	n = i
	j = gc
	o = F
	p = g
	D = aJ
	k = m8
	q = m8
	r = bA
	s = bB
	t = G
	u = H
	v = I
	w = J
	x = K
	y = P
	z = e
	A = ac
	B = h
	C = d
	goto a
cj:
	if 1073741823 < gd {
		cV = ec
		O = ed
		ef = ee
		goto aG
	}
	lv = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lv
	if lv != 0 {
		cV = ec
		O = ed
		ef = ee
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	cV = ec
	O = ed
	ef = ee
	goto aG
eN:
	eb = m.Env.PyObject_GetIter(m, aj)
	a = m.M
	if eb == 0 {
		goto bN
	}
	vW = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(vW)+112))
	if lu != 0 {
		goto fM
	}
	l = c
	n = i
	j = gc
	o = F
	p = g
	D = aJ
	k = eb
	q = 0
	r = bA
	s = bB
	t = G
	u = H
	v = I
	w = J
	x = K
	y = P
	z = e
	A = ac
	B = h
	C = d
	goto a
eO:
	ls = lr + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ls
	lt = 0
	ec = lt
	gd = ls
	ed = aj
	ee = lt
	goto cj
fM:
	vX = *(*int32)(unsafe.Add(a, uint32(aj)))
	ec = lu
	gd = vX
	ed = eb
	ee = -1
	goto cj
c:
	l = c
	n = i
	j = ax
	o = eh
	p = Z
	D = ay
	k = az
	q = eg
	r = bA
	s = bB
	t = G
	u = H
	v = I
	w = J
	x = K
	y = P
	z = e
	A = ac
	B = h
	C = d
	goto a
ck:
	ax = 0
	ay = aJ
	az = O
	goto c
fN:
	l = c
	n = i
	j = m6
	o = ad
	p = Z
	D = m7
	k = O
	q = av
	r = bA
	s = bB
	t = G
	u = H
	v = I
	w = J
	x = K
	y = P
	z = e
	A = ac
	B = h
	C = d
	goto a
cl:
	goto fN
p:
	lI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lI {
		goto cm
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lJ
	if lJ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cm:
	v4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v4 == 0 {
		goto fO
	}
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gi
	v5 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[6])))
	aK = Fn344(m, v6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	lK = 1128
	if aK == gi {
		l4 = gi
		goto cn
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	v8 = m.G28
	if v7 == v8 {
		goto fP
	}
	ej = -2147483646
	bD = aK
	cX = 0
	ek = at
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cX
	lP = 0
	gl = Fn345(m, bD, ek, ej, lP)
	a = m.M
	Fn325(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lQ {
		goto co
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = lR
	if lR != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
co:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = el
	if gl == el {
		l4 = el
		goto cn
	}
	gm = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gm
	if gm == 0 {
		ax = el
		ay = lK
		az = gl
		goto c
	}
	lS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lS {
		em = gm
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = lS + 1
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	em = v9
fQ:
	*(*int32)(unsafe.Add(a, uint32(em)+16)) = Z
	lT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lT {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = lT + 1
fR:
	*(*int32)(unsafe.Add(a, uint32(em)+20)) = ac
	gp = gl
	en = em
cp:
	*(*int32)(unsafe.Add(a, uint32(en)+24)) = gp
	l3 = 0
	Fn325(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l3
	dy = c
	dz = i
	dA = eh
	dB = Z
	dC = eg
	dD = bA
	dE = bB
	dF = G
	dG = H
	dH = I
	dI = J
	dJ = K
	dK = P
	dL = e
	dM = ac
	dN = h
	dO = d
	dP = en
	goto a3
eS:
	gh = m.T0[cV].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gh
	if gh != 0 {
		V = gh
		eo = bC
		goto eU
	}
	lH = m.Env.PyErr_Occurred(m)
	a = m.M
	if lH == 0 {
		goto p
	}
	v1 = m.G30
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	v3 = Fn383(m, lH, v2)
	a = m.M
	if v3 == 0 {
		goto ck
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bO:
	*(*int32)(unsafe.Add(a, uint32(gg))) = lG + 1
	ei = gg
	goto bP
eT:
	if lD <= bC {
		goto p
	}
	gf = *(*int32)(unsafe.Add(a, uint32(O+16+bC<<2)))
	lF = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < lF {
		ei = gf
		goto bP
	}
	gg = gf
	lG = lF
	goto bO
cn:
	ax = l4
	ay = lK
	az = 0
	goto c
fO:
	gn = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gn
	if gn != 0 {
		goto fS
	}
	lU = 0
	ax = lU
	ay = 1130
	az = lU
	goto c
fP:
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	lL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < lL {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = lL + 1
fT:
	lM = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < lM {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = lM + 1
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cd
	gj = 3
	gk = b + 112
	lN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lN {
		ej = gj
		bD = cd
		cX = cW
		ek = gk
		goto aL
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lO
	if lO != 0 {
		ej = gj
		bD = cd
		cX = cW
		ek = gk
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ej = gj
	bD = cd
	cX = cW
	ek = gk
	goto aL
fS:
	lV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lV {
		cY = gn
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = lV + 1
	wa = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cY = wa
fV:
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = Z
	lW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lW {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = lW + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(cY)+20)) = ac
	lX = m.G5
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < lY {
		gp = lX
		en = cY
		goto cp
	}
	lZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(lZ))) = lY + 1
	gp = lZ
	en = cY
	goto cp
eW:
	ak = m.Env.PyObject_GetIter(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ak
	if ak == 0 {
		goto ck
	}
	mi = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mi {
		goto cq
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mj
	if mj != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cq:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gv
	wm = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(wm)+112))
	ep = m.T0[gw].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ep
	if ep == gv {
		ml = gv
		goto fX
	}
	mk = m.T0[gw].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mk
	if mk != 0 {
		goto fY
	}
	ml = 1
fX:
	mm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mm {
		goto cr
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = mn
	if mn != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cr:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gx
	wn = Fn513(m)
	a = m.M
	if wn != 0 {
		ax = gx
		ay = aJ
		az = O
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ml
	mo = m.G1
	if ep != 0 {
		goto fZ
	}
	mp = 21592
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mo + mp
	wo = m.G35
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = m.Env.PyErr_Format(m, wp, mo+44210, b+96)
	a = m.M
	ax = gx
	ay = aJ
	az = O
	goto c
f1:
	gt = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gt
	me = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < me {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = me + 1
f2:
	gu = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gu
	mf = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < mf {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = mf + 1
	goto bR
bQ:
	if cZ < 3 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	we = m.G1
	wf = m.G35
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	wh = m.Env.PyErr_Format(m, wg, we+102482, b+64)
	a = m.M
	ax = 0
	ay = aJ
	az = O
	goto c
eV:
	mb = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if mb == 2 {
		goto f1
	}
	cZ = mb
	goto bQ
f3:
	gs = 0
	if cZ < gs {
		ax = gs
		ay = aJ
		az = O
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cZ
	mc = m.G1
	if cZ == 1 {
		goto f4
	}
	md = 21592
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mc + md
	wi = m.G35
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	wk = m.Env.PyErr_Format(m, wj, mc+44210, b+80)
	a = m.M
	ax = gs
	ay = aJ
	az = O
	goto c
f4:
	md = 102944
	goto f5
fY:
	mq = 0
	wr = m.T0[gw].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	ws = Fn514(m, wr, 2)
	a = m.M
	if ws < mq {
		ax = mq
		ay = aJ
		az = O
		goto c
	}
	mr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mr {
		goto cs
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ms
	if ms != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	av = ep
	goto eZ
fZ:
	mp = 102944
	goto f0
e0:
	mu = 0
	mv = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if mu <= mv {
		mw = mv
		goto e1
	}
	m6 = mu
	m7 = 1120
	goto cl
e4:
	ce = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	my = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < my {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = my + 1
f6:
	mz = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mz {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mz + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	gy = 3
	gz = b + 112
	mA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mA {
		bF = cf
		c0 = ce
		eq = gz
		er = gy
		goto aH
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = mB
	if mB != 0 {
		bF = cf
		c0 = ce
		eq = gz
		er = gy
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	bF = cf
	c0 = ce
	eq = gz
	er = gy
	goto aH
e5:
	W = 0
	Fn325(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = W
	Fn325(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = W
	Fn325(m, W)
	a = m.M
	Fn325(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	Fn325(m, W)
	a = m.M
	Fn325(m, W)
	a = m.M
	Fn325(m, W)
	a = m.M
	wD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn325(m, wD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = W
	Fn325(m, W)
	a = m.M
	Fn325(m, W)
	a = m.M
	Fn325(m, W)
	a = m.M
	wE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn325(m, wE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = W
	wF = m.G35
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	wH = Fn543(m, bE, wG)
	a = m.M
	if wH != 0 {
		goto aM
	}
	wI = m.G15
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	wK = Fn543(m, bE, wJ)
	a = m.M
	if wK != 0 {
		goto aM
	}
	wL = m.G44
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	wN = Fn543(m, bE, wM)
	a = m.M
	if wN != 0 {
		goto aM
	}
	m1 = 1123
f8:
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn545(m, bE, w6, w7, w8)
	a = m.M
	m6 = 0
	m7 = m1
	goto cl
f9:
	m2 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < m2 {
		goto ct
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = m3
	if m3 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	m4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < m4 {
		goto cu
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = m5
	if m5 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cu:
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn325(m, w9)
	a = m.M
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gE
	Fn325(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gE
	xa = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn325(m, xa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gE
	xb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	xc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	xd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn545(m, bE, xb, xc, xd)
	a = m.M
	lA = ad
	lB = av
	lC = eo
	goto eQ
aM:
	mI = m.G1
	Fn359(m, mI+42910, 1123, mI+2146)
	a = m.M
	Fn531(m, bE, b+188, b+156, b+160)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mJ {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = mJ + 1
ga:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mK
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[7])))
	aL = Fn344(m, wP)
	a = m.M
	if aL == mK {
		goto aN
	}
	wQ = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[8])))
	cg = Fn344(m, wR)
	a = m.M
	if cg != 0 {
		goto gb
	}
	mW = aL
gc:
	mX = mW
	mY = 0
gd:
	ev = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aM
	Fn325(m, mY)
	a = m.M
	Fn325(m, mX)
	a = m.M
	wY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn325(m, wY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aM
	Fn325(m, aM)
	a = m.M
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn325(m, wZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aM
	Fn544(m, ev, b+144, b+148, b+152)
	a = m.M
	Fn531(m, ev, b+132, b+136, b+140)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mZ {
		goto cv
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = m0
	if m0 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cv:
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	w2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn545(m, ev, w0, w1, w2)
	a = m.M
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn384(m, ev, w3, w4, w5)
	a = m.M
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ci
	m1 = 1125
	goto f8
aN:
	mW = 0
	goto gc
gb:
	wS = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	wT = m.G28
	if wS == wT {
		goto ge
	}
	et = at
	a3 = aL
	eu = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	wU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = wU
	wV = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[9])))
	if bG == 0 {
		mX = a3
		mY = cg
		goto gd
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mP {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = mP + 1
gf:
	ch = m.Env.PyObject_Vectorcall(m, a3, et, eu, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	wW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn325(m, wW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mQ {
		goto cw
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = mR
	if mR != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
cw:
	mS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mS {
		goto cx
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = mT
	if mT != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cx:
	mU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mU {
		goto cy
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mV
	if mV != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cy:
	if ch == 0 {
		goto aN
	}
	wX = Fn550(m, d, ch)
	a = m.M
	if wX != -1 {
		goto f9
	}
	goto aN
ge:
	gB = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gB
	c1 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	mL = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < mL {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = mL + 1
gg:
	mM = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mM {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = mM + 1
gh:
	gC = 2
	gD = b + 112
	mN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < mN {
		et = gD
		a3 = c1
		eu = gC
		goto aO
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mO
	if mO != 0 {
		et = gD
		a3 = c1
		eu = gC
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	et = gD
	a3 = c1
	eu = gC
	goto aO
ey:
	xe = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[22])))
	xf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(xf)+72))
	if nd == 0 {
		goto gi
	}
	xg = m.T0[nd].(func(*base.Module, int32, int32) int32)(m, e, nc)
	a = m.M
	aN = xg
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aN
	if aN == 0 {
		goto aE
	}
	xi = m.G23
	if aN == xi {
		goto cz
	}
	xj = m.G24
	if aN == xj {
		goto cz
	}
	xk = m.G5
	if aN != xk {
		goto gk
	}
cz:
	xl = m.G23
	ng = base.B2i32(aN != xl)
	ew = aN
gl:
	nh = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < nh {
		goto cA
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ni
	if ni != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
cA:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nj
	if ng == nj {
		goto gm
	}
	ey = gJ
	N = aH
	goto aB
gi:
	xh = m.Env.PyObject_GetAttr(m, e, nc)
	a = m.M
	aN = xh
	goto gj
gk:
	ne = 0
	nf = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	if nf < ne {
		hk = ne
		goto aF
	}
	xm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ng = base.B2i32(nf == 0)
	ew = xm
	goto gl
gm:
	xn = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[23])))
	xo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(xo)+72))
	if nl == 0 {
		goto gn
	}
	xp = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, f, nk)
	a = m.M
	aO = xp
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aO
	if aO == 0 {
		goto aE
	}
	xr = m.G23
	if aO == xr {
		goto cB
	}
	xs = m.G24
	if aO == xs {
		goto cB
	}
	xt = m.G5
	if aO != xt {
		goto gq
	}
cB:
	xu = m.G23
	no = base.B2i32(aO != xu)
	ex = aO
gr:
	np = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < np {
		goto cC
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = nq
	if nq != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
cC:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nr
	if no == nr {
		goto gs
	}
	ey = gJ
	N = aH
	goto aB
gn:
	xq = m.Env.PyObject_GetAttr(m, f, nk)
	a = m.M
	aO = xq
	goto gp
gq:
	nm = 0
	nn = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	if nn < nm {
		hk = nm
		goto aF
	}
	xv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	no = base.B2i32(nn == 0)
	ex = xv
	goto gr
gs:
	ns = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ns {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ns + 1
gt:
	xw = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[24])))
	xx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(xx)+72))
	if nu == 0 {
		goto gu
	}
	xy = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, f, nt)
	a = m.M
	bH = xy
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bH
	if bH == 0 {
		goto bJ
	}
	nv = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[2])))
	gK = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[13])))
	xB = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	c3 = m.Env.X_PyDict_GetItem_KnownHash(m, xA, gK, xB)
	a = m.M
	if c3 == 0 {
		goto gw
	}
	nw = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < nw {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = nw + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c3
	c4 = c3
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	xF = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	xH = m.Env.PyObject_VectorcallMethod(m, xG, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = xH
	ny = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ny {
		goto cD
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nz
	if nz != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cD:
	nA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nA {
		goto cE
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = nB
	if nB != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	nC = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nC {
		goto cF
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = nD
	if nD != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
cF:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if nF != 0 {
		goto gz
	}
	qc = nE
	qd = 1079
	goto bI
gu:
	xz = m.Env.PyObject_GetAttr(m, f, nt)
	a = m.M
	bH = xz
	goto gv
gw:
	nx = m.Env.PyErr_Occurred(m)
	a = m.M
	if nx == 0 {
		goto cG
	}
	xC = m.G17
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	xE = m.Env.PyErr_GivenExceptionMatches(m, nx, xD)
	a = m.M
	if xE != 0 {
		goto gA
	}
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gL
	hl = c
	hm = 1079
	hn = gL
	ho = gL
	goto aD
cG:
	gM = Fn362(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gM
	if gM == 0 {
		goto bJ
	}
	c4 = gM
	goto gy
gA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cG
gz:
	nG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < nG {
		goto cH
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nH
	if nH != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cH:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nI
	ey = nI
	N = nF
	goto aB
d:
	goto eI
ez:
	nL = m.Env.PyErr_Occurred(m)
	a = m.M
	if nL == 0 {
		goto cI
	}
	xK = m.G17
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = m.Env.PyErr_GivenExceptionMatches(m, nL, xL)
	a = m.M
	if xM != 0 {
		goto gB
	}
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gO
	aT = gO
	aU = 1082
	aV = gO
	aW = N
	goto d
cI:
	gP = Fn362(m, gN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gP
	if gP != 0 {
		c6 = gP
		goto eB
	}
	dk = 1082
	dl = N
	goto n
gB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cI
cJ:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	qa = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < qa {
		goto cK
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = qb
	if qb != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	zv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	I = N
	bu = zv
	J = f
	K = au
	goto ax
aP:
	aT = hi
	aU = 1084
	aV = 0
	aW = N
	goto d
cL:
	pC = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[2])))
	g9 = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[25])))
	ze = *(*int32)(unsafe.Add(a, uint32(g9)+12))
	dh = m.Env.X_PyDict_GetItem_KnownHash(m, zd, g9, ze)
	a = m.M
	if dh == 0 {
		goto gC
	}
	pD = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < pD {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = pD + 1
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dh
	a5 = dh
gE:
	zi = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	zj = m.G28
	if zi == zj {
		goto gF
	}
	pK = -2147483648
	cl = 0
	pL = at
	di = a5
gG:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl
	bM = Fn345(m, di, pL, pK, hc)
	a = m.M
	if cl == hc {
		goto aQ
	}
	pM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < pM {
		goto aQ
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = pN
	if pN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aQ:
	pO = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < pO {
		goto cM
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = pP
	if pP != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cM:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hd
	if bM != 0 {
		goto gH
	}
	aT = 0
	aU = 1084
	aV = hd
	aW = N
	goto d
cN:
	g8 = 0
	eU = pz
	eV = pA
	eW = pB
	eX = g8
	eY = g8
	eZ = g8
	e0 = G
	e1 = H
	e2 = bI
	goto aC
cO:
	pz = px
	pA = py
	pB = 0
	goto cN
aR:
	px = g7
	py = 1089
	goto cO
r:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	oy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oy {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = oy + 1
gI:
	yC = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[12])))
	yD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(yD)+72))
	if oA == 0 {
		goto gJ
	}
	yE = m.T0[oA].(func(*base.Module, int32, int32) int32)(m, f, oz)
	a = m.M
	bJ = yE
gK:
	if bJ != 0 {
		goto gL
	}
	dk = 1097
	dl = aA
	goto n
eC:
	on = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < on {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = on + 1
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	oo = m.Env.PyObject_VectorcallMethod(m, yp, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < op {
		c8 = oo
		goto gN
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = oq
	if oq != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
gO:
	yq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	c8 = yq
gN:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eD
	if c8 != 0 {
		goto gP
	}
	aT = eD
	aU = 1093
	aV = 0
	aW = N
	goto d
eD:
	xQ = m.Env.PyObject_GetAttr(m, f, nO)
	a = m.M
	aP = xQ
	goto eE
eF:
	xR = m.G23
	if aP == xR {
		goto cP
	}
	xS = m.G24
	if aP == xS {
		goto cP
	}
	xT = m.G5
	if aP != xT {
		goto gQ
	}
cP:
	xU = m.G23
	nS = base.B2i32(aP != xU)
	ez = aP
gR:
	nT = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < nT {
		goto cQ
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = nU
	if nU != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if nS != 0 {
		goto gS
	}
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nV
	nW = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[2])))
	gQ = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[7])))
	xX = *(*int32)(unsafe.Add(a, uint32(gQ)+12))
	c7 = m.Env.X_PyDict_GetItem_KnownHash(m, xW, gQ, xX)
	a = m.M
	if c7 == nV {
		goto gT
	}
	nX = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nX {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = nX + 1
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c7
	bL = c7
	goto cL
gQ:
	nQ = 0
	nR = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if !(nQ <= nR) {
		aT = nQ
		aU = 1083
		aV = 0
		aW = N
		goto d
	}
	xV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nS = base.B2i32(nR == 0)
	ez = xV
	goto gR
gS:
	n0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n0 {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n0 + 1
gV:
	n1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n1
	x1 = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	n2 = m.Env.PyObject_VectorcallMethod(m, x2, b+112, int32(-2147483647), n1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n3 {
		bI = n2
		goto gW
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n4
	if n4 != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
gX:
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bI = x3
gW:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eA
	if bI != 0 {
		goto gY
	}
	aT = eA
	aU = 1087
	aV = 0
	aW = N
	goto d
gT:
	nY = m.Env.PyErr_Occurred(m)
	a = m.M
	if nY == 0 {
		goto cR
	}
	xY = m.G17
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	x0 = m.Env.PyErr_GivenExceptionMatches(m, nY, xZ)
	a = m.M
	if x0 != 0 {
		goto gZ
	}
	nZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nZ
	hi = nZ
	goto aP
cR:
	gR = Fn362(m, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gR
	if gR != 0 {
		bL = gR
		goto cL
	}
	goto bK
gZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cR
gY:
	n5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < n5 {
		goto cS
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = n6
	if n6 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cS:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n7
	x4 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[28])))
	x5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(x5)+72))
	if n9 == n7 {
		goto g0
	}
	x6 = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, e, n8)
	a = m.M
	aQ = x6
g1:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aQ
	if aQ == 0 {
		g7 = eA
		goto aR
	}
	x8 = m.G23
	if aQ == x8 {
		goto cT
	}
	x9 = m.G24
	if aQ == x9 {
		goto cT
	}
	ya = m.G5
	if aQ != ya {
		goto g2
	}
cT:
	yb = m.G23
	oc = base.B2i32(aQ != yb)
	eB = aQ
g3:
	od = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < od {
		goto cU
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = oe
	if oe != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if oc != 0 {
		goto g4
	}
	aA = bI
	goto r
g0:
	x7 = m.Env.PyObject_GetAttr(m, e, n8)
	a = m.M
	aQ = x7
	goto g1
g2:
	oa = 0
	ob = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	if !(oa <= ob) {
		pz = 0
		pA = 1089
		pB = oa
		goto cN
	}
	yc = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oc = base.B2i32(ob == 0)
	eB = yc
	goto g3
g4:
	yd = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[29])))
	ye = *(*int32)(unsafe.Add(a, uint32(f)+4))
	og = *(*int32)(unsafe.Add(a, uint32(ye)+72))
	if og == 0 {
		goto g5
	}
	yf = m.T0[og].(func(*base.Module, int32, int32) int32)(m, f, of)
	a = m.M
	aR = yf
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aR
	if aR == 0 {
		g7 = eA
		goto aR
	}
	yh = m.G23
	if aR == yh {
		goto cV
	}
	yi = m.G24
	if aR == yi {
		goto cV
	}
	yj = m.G5
	if aR != yj {
		goto g7
	}
cV:
	yk = m.G23
	oj = base.B2i32(aR != yk)
	eC = aR
g8:
	ok = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < ok {
		goto cW
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = ol
	if ol != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if oj != 0 {
		goto g9
	}
	aA = bI
	goto r
g5:
	yg = m.Env.PyObject_GetAttr(m, f, of)
	a = m.M
	aR = yg
	goto g6
g7:
	oh = 0
	oi = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if oi < oh {
		g7 = oh
		goto aR
	}
	yl = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oj = base.B2i32(oi == 0)
	eC = yl
	goto g8
g9:
	om = 0
	ym = m.Env.PyObject_SetItem(m, g, au, bI)
	a = m.M
	if !(ym < om) {
		yn = *(*int32)(unsafe.Add(a, uint32(b)+188))
		I = bI
		bu = yn
		J = f
		K = au
		goto ax
	}
	px = om
	py = 1090
	goto cO
gP:
	or = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < or {
		goto cX
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = os
	if os != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if aF == aG {
		aA = N
		goto r
	}
	yr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(yr)+72))
	if ey != 0 {
		goto ha
	}
	ys = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[24])))
	if eE == 0 {
		goto hb
	}
	yt = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, f, ot)
	a = m.M
	eF = yt
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eF
	yv = m.G23
	if eF != 0 {
		gS = eF
		goto cY
	}
	eG = 0
	l = c
	n = i
	j = eD
	o = F
	p = g
	D = 1095
	k = eG
	q = eG
	r = eG
	s = eG
	t = G
	u = H
	v = N
	w = f
	x = au
	y = yv
	z = e
	A = E
	B = h
	C = d
	goto a
cY:
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ov
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gS
	yA = m.Env.PySet_Add(m, h, gS)
	a = m.M
	yB = m.G23
	if yA != -1 {
		goto hd
	}
	eJ = 0
	l = c
	n = i
	j = ov
	o = F
	p = g
	D = 1095
	k = eJ
	q = eJ
	r = eJ
	s = eJ
	t = G
	u = H
	v = N
	w = f
	x = au
	y = yB
	z = e
	A = E
	B = h
	C = d
	goto a
ha:
	yw = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[12])))
	if eE == 0 {
		goto he
	}
	yx = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, f, ou)
	a = m.M
	eH = yx
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eH
	yz = m.G23
	if eH != 0 {
		gS = eH
		goto cY
	}
	eI = 0
	l = c
	n = i
	j = eD
	o = F
	p = g
	D = 1095
	k = eI
	q = eI
	r = eI
	s = eI
	t = G
	u = H
	v = N
	w = f
	x = au
	y = yz
	z = e
	A = E
	B = h
	C = d
	goto a
hb:
	yu = m.Env.PyObject_GetAttr(m, f, ot)
	a = m.M
	eF = yu
	goto hc
he:
	yy = m.Env.PyObject_GetAttr(m, f, ou)
	a = m.M
	eH = yy
	goto hf
hd:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ow = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < ow {
		goto cZ
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = ox
	if ox != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	aA = N
	goto r
gJ:
	yF = m.Env.PyObject_GetAttr(m, f, oz)
	a = m.M
	bJ = yF
	goto gK
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	yG = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	if a4 == 0 {
		oJ = bJ
		goto hg
	}
	oB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oB {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = oB + 1
hh:
	yH = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[31])))
	yJ = m.Env.PyObject_VectorcallMethod(m, yI, b+112, int32(-2147483645), a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = yJ
	oC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oC {
		goto c0
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = oD
	if oD != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	oE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oE {
		goto c1
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = oF
	if oF != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
c1:
	oG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oG {
		goto c2
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oH
	if oH != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c2:
	oI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oI
	aS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aS != 0 {
		goto hi
	}
	oJ = oI
hg:
	hp = 0
	hq = 1097
	hr = oJ
	hs = ar
	ht = aA
	goto bF
hi:
	oK = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	yK = m.G29
	if oK == yK {
		goto hj
	}
	yL = m.G12
	if oK != yL {
		goto hk
	}
	oL = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if oL != 2 {
		da = oL
		goto c3
	}
	oM = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(oM)))
	oN = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < oN {
		oO = oM
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = oN + 1
	yM = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	oO = yM
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	gU = *(*int32)(unsafe.Add(a, uint32(oO)+4))
	oP = *(*int32)(unsafe.Add(a, uint32(gU)))
	if oP <= 1073741823 {
		oV = oP
		gX = gU
		oW = c9
		goto c4
	}
	dc = gU
	dd = c9
c5:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oX = *(*int32)(unsafe.Add(a, uint32(gY)))
	if oX <= 1073741823 {
		goto hm
	}
	df = b + 184
	ae = dc
	bK = dd
s:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(df))) = pf
	if H == pf {
		goto aS
	}
	pg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pg {
		goto aS
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ph
	if ph != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aS:
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pi
	if G == pi {
		goto aT
	}
	pj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < pj {
		goto aT
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = pk
	if pk != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	pl = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[2])))
	g2 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[7])))
	y2 = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	dg = m.Env.X_PyDict_GetItem_KnownHash(m, y1, g2, y2)
	a = m.M
	if dg == 0 {
		goto hn
	}
	pm = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < pm {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = pm + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	pp = dg
hp:
	g4 = 0
	pq = m.Env.PyObject_IsInstance(m, ae, pp)
	a = m.M
	if pq == -1 {
		g6 = g4
		goto aU
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	pr = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < pr {
		goto c6
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = ps
	if ps != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
c6:
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = pt
	if pq == pt {
		goto hq
	}
	pu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if pu <= eL {
		goto c7
	}
	if eL <= pu>>1 {
		goto c7
	}
	pv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pv {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = pv + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eL + 1
	y6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(y6+eL<<2))) = ae
aV:
	zc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	G = ae
	H = bK
	I = aA
	bu = zc
	J = f
	K = au
	goto ax
f:
	aT = ck
	aU = 1097
	aV = 0
	aW = aA
	goto d
c8:
	m.Env.X_Py_Dealloc(m, pc)
	a = m.M
	df = pb
	ae = pd
	bK = pe
	goto s
hm:
	o9 = oX + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = o9
	pa = b + 184
	if o9 != 0 {
		df = pa
		ae = dc
		bK = dd
		goto s
	}
	pb = pa
	pc = gY
	pd = dc
	pe = dd
	goto c8
hk:
	al = m.Env.PyObject_GetIter(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = al
	if al != 0 {
		goto hs
	}
	ck = 0
	goto f
c4:
	*(*int32)(unsafe.Add(a, uint32(gX))) = oV + 1
	dc = gX
	dd = oW
	goto c5
ht:
	db = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = db
	oT = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < oT {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = oT + 1
hu:
	gW = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	oU = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741824 <= oU {
		dc = gW
		dd = db
		goto c5
	}
	oV = oU
	gX = gW
	oW = db
	goto c4
c3:
	if da < 3 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	yN = m.G1
	yO = m.G35
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	yQ = m.Env.PyErr_Format(m, yP, yN+102482, b+16)
	a = m.M
	ck = 0
	goto f
hj:
	oQ = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if oQ == 2 {
		goto ht
	}
	da = oQ
	goto c3
hv:
	gV = 0
	if da < gV {
		ck = gV
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = da
	oR = m.G1
	if da == 1 {
		goto hw
	}
	oS = 21592
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = oR + oS
	yR = m.G35
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	yT = m.Env.PyErr_Format(m, yS, oR+44210, b+32)
	a = m.M
	ck = gV
	goto f
hw:
	oS = 102944
	goto hx
hs:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oY = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < oY {
		goto c9
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = oZ
	if oZ != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
c9:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g0
	yU = *(*int32)(unsafe.Add(a, uint32(al)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(yU)+112))
	cj = m.T0[g1].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cj
	if cj == g0 {
		o0 = g0
		goto hy
	}
	de = m.T0[g1].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	if de != 0 {
		goto hz
	}
	o0 = 1
hy:
	o1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < o1 {
		goto da
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = o2
	if o2 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
da:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eK
	yV = Fn513(m)
	a = m.M
	if yV != eK {
		ck = eK
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o0
	o7 = m.G1
	if cj != 0 {
		goto hA
	}
	o8 = 21592
hB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o7 + o8
	yY = m.G35
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	y0 = m.Env.PyErr_Format(m, yZ, o7+44210, b+48)
	a = m.M
	ck = eK
	goto f
hz:
	o3 = 0
	yW = m.T0[g1].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	yX = Fn514(m, yW, 2)
	a = m.M
	if !(o3 <= yX) {
		aT = o3
		aU = 1097
		aV = de
		aW = aA
		goto d
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if !(o4 <= 1073741823) {
		df = b + 180
		ae = de
		bK = cj
		goto s
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = o5
	o6 = b + 180
	if o5 == 0 {
		pb = o6
		pc = al
		pd = de
		pe = cj
		goto c8
	}
	df = o6
	ae = de
	bK = cj
	goto s
hA:
	o8 = 102944
	goto hB
t:
	eO = 0
	eU = eM
	eV = eN
	eW = eO
	eX = eO
	eY = eO
	eZ = eO
	e0 = ae
	e1 = bK
	e2 = aA
	goto aC
hq:
	y8 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(y8)+87)))
	if y9&2 == 0 {
		goto hC
	}
	za = m.Env.PyList_Extend(m, d, ae)
	a = m.M
	if za != -1 {
		goto aV
	}
	eM = g4
	eN = 1101
	goto t
c7:
	y7 = m.Env.PyList_Append(m, d, ae)
	a = m.M
	if y7 != -1 {
		goto aV
	}
	eM = g4
	eN = 1099
	goto t
aU:
	eM = g6
	eN = 1098
	goto t
hn:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn == 0 {
		goto db
	}
	y3 = m.G17
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	y5 = m.Env.PyErr_GivenExceptionMatches(m, pn, y4)
	a = m.M
	if y5 != 0 {
		goto hD
	}
	po = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = po
	g6 = po
	goto aU
db:
	g3 = Fn362(m, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g3
	if g3 != 0 {
		pp = g3
		goto hp
	}
	g6 = 0
	goto aU
hD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto db
hC:
	pw = 0
	zb = m.Env.PyObject_SetItem(m, g, au, bK)
	a = m.M
	if pw <= zb {
		goto aV
	}
	eM = pw
	eN = 1103
	goto t
gC:
	pE = m.Env.PyErr_Occurred(m)
	a = m.M
	if pE == 0 {
		goto dc
	}
	zf = m.G17
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	zh = m.Env.PyErr_GivenExceptionMatches(m, pE, zg)
	a = m.M
	if zh != 0 {
		goto hE
	}
	pF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pF
	hi = pF
	goto aP
dc:
	ha = Fn362(m, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ha
	if ha == 0 {
		goto bK
	}
	a5 = ha
	goto gE
hE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dc
gF:
	eP = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	pG = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < pG {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = pG + 1
hF:
	pH = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < pH {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = pH + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	pI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pI {
		goto dd
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pJ
	if pJ != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
dd:
	pK = 1
	cl = hb
	pL = b + 112
	di = eP
	goto gG
gH:
	zk = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[12])))
	zl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(zl)+72))
	if pR == 0 {
		goto hH
	}
	zm = m.T0[pR].(func(*base.Module, int32, int32) int32)(m, f, pQ)
	a = m.M
	bN = zm
hI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bN
	if bN == 0 {
		hh = bM
		goto de
	}
	zo = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	zp = m.G28
	if zo == zp {
		goto hJ
	}
	zq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	a6 = zq
	eQ = at
	eR = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	zr = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[9])))
	if bO == 0 {
		hh = bM
		goto de
	}
	pW = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < pW {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = pW + 1
hK:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	zs = m.Env.PyObject_Vectorcall(m, eS, eQ, eR, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = zs
	if a6 == 0 {
		goto aX
	}
	pX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pX {
		goto aX
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pY
	if pY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	pZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < pZ {
		goto df
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = p0
	if p0 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
df:
	p1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < p1 {
		goto dg
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = p2
	if p2 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	p3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < p3 {
		goto dh
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = p4
	if p4 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
dh:
	p5 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < p5 {
		goto di
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = p6
	if p6 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
di:
	p7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p7
	dj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dj != 0 {
		goto hL
	}
	hh = p7
de:
	aT = hh
	aU = 1084
	aV = hd
	aW = N
	goto d
hH:
	zn = m.Env.PyObject_GetAttr(m, f, pQ)
	a = m.M
	bN = zn
	goto hI
hL:
	p8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p8 <= eT {
		goto dj
	}
	if eT <= p8>>1 {
		goto dj
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < p9 {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = p9 + 1
hM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eT + 1
	zt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(zt+eT<<2))) = dj
	goto cJ
hJ:
	cm = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cm
	he = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	pS = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < pS {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = pS + 1
hN:
	pT = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < pT {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = pT + 1
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = he
	hf = 2
	hg = b + 112
	pU = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pU {
		a6 = cm
		eQ = hg
		eR = hf
		goto aW
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = pV
	if pV != 0 {
		a6 = cm
		eQ = hg
		eR = hf
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	a6 = cm
	eQ = hg
	eR = hf
	goto aW
dj:
	zu = m.Env.PyList_Append(m, d, dj)
	a = m.M
	if zu != -1 {
		goto cJ
	}
	hi = 0
	goto aP
dZ:
	qn = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qn {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qn + 1
hP:
	hw = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	qo = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < qo {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = qo + 1
hQ:
	zy = m.Env.PyException_GetTraceback(m, bQ)
	a = m.M
	am = hw
	an = bQ
	ao = zy
	goto d0
d6:
	zF = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+84))
	if -1 < zG {
		goto u
	}
	if -1 < qL {
		goto u
	}
	zH = *(*int32)(unsafe.Add(a, uint32(bS)+84))
	if zH&1073741824 == 0 {
		goto u
	}
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if zI&64 == 0 {
		goto u
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bS)+172))
	if hB == 0 {
		goto hR
	}
	qM = *(*int32)(unsafe.Add(a, uint32(hB)+8))
	if qM < 1 {
		goto bi
	}
	hC = hB + 16
	qN = qM
hS:
	zJ = *(*int32)(unsafe.Add(a, uint32(hC)))
	if zJ == a7 {
		goto b
	}
	qO = qN + -1
	if qO == 0 {
		goto bi
	}
	hC = hC + 4
	qN = qO
	goto hS
u:
	zL = m.Env.PyErr_GivenExceptionMatches(m, bS, a7)
	a = m.M
	hE = zL
	goto bh
hR:
	hD = bS
hT:
	if hD == 0 {
		goto hU
	}
	qP = *(*int32)(unsafe.Add(a, uint32(hD)+128))
	if qP != a7 {
		hD = qP
		goto hT
	}
	goto b
hU:
	zK = m.G20
	hE = base.B2i32(a7 == zK)
	goto bh
d7:
	zP = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+84))
	if -1 < zQ {
		goto v
	}
	if -1 < qR {
		goto v
	}
	zR = *(*int32)(unsafe.Add(a, uint32(bT)+84))
	if zR&1073741824 == 0 {
		goto v
	}
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if zS&64 == 0 {
		goto v
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bT)+172))
	if hF == 0 {
		goto hV
	}
	qS = *(*int32)(unsafe.Add(a, uint32(hF)+8))
	if qS < 1 {
		goto bk
	}
	hG = hF + 16
	qT = qS
hW:
	zT = *(*int32)(unsafe.Add(a, uint32(hG)))
	if zT == a8 {
		goto b
	}
	qU = qT + -1
	if qU == 0 {
		goto bk
	}
	hG = hG + 4
	qT = qU
	goto hW
v:
	zV = m.Env.PyErr_GivenExceptionMatches(m, bT, a8)
	a = m.M
	hI = zV
	goto bj
hV:
	hH = bT
hX:
	if hH == 0 {
		goto hY
	}
	qV = *(*int32)(unsafe.Add(a, uint32(hH)+128))
	if qV != a8 {
		hH = qV
		goto hX
	}
	goto b
hY:
	zU = m.G20
	hI = base.B2i32(a8 == zU)
	goto bj
d8:
	zZ = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+84))
	if -1 < z0 {
		goto w
	}
	if -1 < qX {
		goto w
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(bU)+84))
	if z1&1073741824 == 0 {
		goto w
	}
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+87)))
	if z2&64 == 0 {
		goto w
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bU)+172))
	if hJ == 0 {
		goto hZ
	}
	qY = *(*int32)(unsafe.Add(a, uint32(hJ)+8))
	if qY < 1 {
		aC = am
		b1 = cn
		b2 = an
		aD = ao
		goto e
	}
	hK = hJ + 16
	qZ = qY
h0:
	z3 = *(*int32)(unsafe.Add(a, uint32(hK)))
	if z3 == a9 {
		goto b
	}
	q0 = qZ + -1
	if q0 == 0 {
		aC = am
		b1 = cn
		b2 = an
		aD = ao
		goto e
	}
	hK = hK + 4
	qZ = q0
	goto h0
w:
	z5 = m.Env.PyErr_GivenExceptionMatches(m, bU, a9)
	a = m.M
	hM = z5
	goto bl
hZ:
	hL = bU
h1:
	if hL == 0 {
		goto h2
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(hL)+128))
	if q1 != a9 {
		hL = q1
		goto h1
	}
	goto b
h2:
	z4 = m.G20
	hM = base.B2i32(a9 == z4)
	goto bl
dk:
	r6 = 0
	h3 = r6
	h4 = r3
	h5 = r4
	h6 = r5
	h7 = r6
	goto bt
ab:
	r2 = 0
	r3 = r2
	r4 = dq
	r5 = r2
	goto dk
ea:
	q7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q7 == 0 {
		goto h3
	}
	z8 = m.G17
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	Aa = m.Env.PyErr_GivenExceptionMatches(m, q7, z9)
	a = m.M
	if Aa == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h3:
	q8 = Fn362(m, hN)
	a = m.M
	if q8 == 0 {
		goto ab
	}
	as = q8
	goto bn
dl:
	r1 = 0
	fd = r1
	fe = dq
	ff = r1
	goto ac
eb:
	rb = m.Env.PyErr_Occurred(m)
	a = m.M
	if rb == 0 {
		goto h4
	}
	Ad = m.G17
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	Af = m.Env.PyErr_GivenExceptionMatches(m, rb, Ae)
	a = m.M
	if Af == 0 {
		goto dl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h4:
	rc = Fn362(m, hO)
	a = m.M
	if rc == 0 {
		goto dl
	}
	aB = rc
	goto bo
dm:
	fd = aB
	fe = dq
	ff = 0
	goto ac
ec:
	rf = m.Env.PyErr_Occurred(m)
	a = m.M
	if rf == 0 {
		goto h5
	}
	Ai = m.G17
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	Ak = m.Env.PyErr_GivenExceptionMatches(m, rf, Aj)
	a = m.M
	if Ak == 0 {
		goto dm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h5:
	rg = Fn362(m, hP)
	a = m.M
	if rg == 0 {
		goto dm
	}
	bW = rg
	goto bp
ed:
	hQ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	rh = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < rh {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = rh + 1
h6:
	ri = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < ri {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = ri + 1
h7:
	rj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < rj {
		goto dn
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = rk
	if rk != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dn:
	cp = hQ
	bX = hR
	rl = b + 112
	rm = 2
	goto ee
eg:
	cq = m.Env.PyList_New(m, int32(1))
	a = m.M
	if cq == 0 {
		hU = 0
		h3 = as
		h4 = hU
		h5 = hU
		h6 = hU
		h7 = hS
		goto bt
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = hS
	Ap = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Aq = m.G28
	if Ap == Aq {
		goto h8
	}
	bZ = as
	e7 = -2147483646
	e8 = at
	ba = 0
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	rA = 0
	hX = Fn345(m, bZ, e8, e7, rA)
	a = m.M
	if ba == rA {
		goto aZ
	}
	rB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < rB {
		goto aZ
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = rC
	if rC != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aZ:
	rD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < rD {
		goto do
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = rE
	if rE != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
do:
	rF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rF {
		goto dp
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rG
	if rG != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dp:
	rH = 0
	if hX != 0 {
		goto h9
	}
	rI = 0
	r3 = rI
	r4 = rI
	r5 = rH
	goto dk
h8:
	du = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	rw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < rw {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = rw + 1
ia:
	rx = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < rx {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = rx + 1
ib:
	hV = 3
	hW = b + 112
	ry = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ry {
		bZ = du
		e7 = hV
		e8 = hW
		ba = dv
		goto aY
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = rz
	if rz != 0 {
		bZ = du
		e7 = hV
		e8 = hW
		ba = dv
		goto aY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bZ = du
	e7 = hV
	e8 = hW
	ba = dv
	goto aY
h9:
	cr = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if cr == 0 {
		e9 = 0
		cs = e9
		ct = e9
		cu = e9
		cv = hX
		cw = rH
		cx = e9
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+24)) = hX
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(cr)+20)) = Ar
	*(*int32)(unsafe.Add(a, uint32(cr)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	rJ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < rJ {
		goto dq
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = rK
	if rK != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	rL = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < rL {
		goto dr
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = rM
	if rM != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	rN = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < rN {
		goto ds
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = rO
	if rO != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rP = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < rP {
		goto dt
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = rQ
	if rQ != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	rR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < rR {
		goto du
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = rS
	if rS != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
du:
	rT = *(*int32)(unsafe.Add(a, uint32(bP)+92))
	fa = *(*int32)(unsafe.Add(a, uint32(rT)))
	As = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(rT))) = As
	rU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = rU
	fb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fa == rU {
		goto a0
	}
	rV = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < rV {
		goto a0
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = rW
	if rW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
a0:
	if fc == 0 {
		goto a1
	}
	rX = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < rX {
		goto a1
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = rY
	if rY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
a1:
	h2 = 0
	if fb == h2 {
		goto a2
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < rZ {
		goto a2
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = r0
	if r0 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
a2:
	aa = 0
	if g != 0 {
		dy = c
		dz = i
		dA = R
		dB = g
		dC = h2
		dD = aa
		dE = aa
		dF = aa
		dG = aa
		dH = aa
		dI = aa
		dJ = aa
		dK = P
		dL = e
		dM = E
		dN = h
		dO = d
		dP = cr
		goto a3
	}
	bb = c
	bc = i
	bd = R
	be = h2
	bf = aa
	bg = aa
	bh = aa
	bi = aa
	bj = aa
	bk = aa
	bl = aa
	bm = P
	bn = e
	bo = E
	bp = h
	bq = d
	dQ = cr
	goto j
ei:
	h8 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ss = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < ss {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = ss + 1
ic:
	dx = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if dx != 0 {
		goto id
	}
	h9 = 0
dv:
	ia = aZ
	cy = h8
	cz = h9
	goto ej
id:
	st = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < st {
		h9 = dx
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = st + 1
	h9 = dx
	goto dv
}
func Fn2422(m *base.Module) int32 {
	a := m.M
	var s, b, i, d, e, t, u, v, w, x, y, j, c, z, A, B int32
	var C, D, k, E, F, G, H, l, n, o, g, p, h, q, r, f int32
	var I int64
	s = m.G0
	b = s - 64
	m.G0 = b
	i = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		f = i
		goto a
	}
	e = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	j = Fn2431(m, b+12, b+16, w, x, y, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))) = j
	if j == 0 {
		goto b
	}
	c = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	I = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	l = Fn2431(m, b+8, b+16, E, F, G, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = l
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		f = 0
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	g = 0
	if o == g {
		r = g
		goto c
	}
	f = g
a:
	m.G0 = b + 64
	return f
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = r
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		f = i
		goto a
	}
	h = -1
	q = p + h
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		f = h
		goto a
	}
	r = h
	goto c
}
func Fn4385(m *base.Module, l0 int32) int32 {
	a := m.M
	var qu, c, qv, cI, do, qw, qx, dp, bZ, dq, d, l, v, qy, dr, qz int32
	var ds, qA, qB, E, dt, e, qC, qD, qE, qF, du, dv, dw, dx, dy, qG int32
	var dz, qH, dA, qI, qJ, F, qK, qL, qM, qN, dB, dC, dD, dE, dF, qO int32
	var dG, qP, dH, qQ, qR, D, qS, qT, dI, qU, dJ, qV, qW, qX, qY, az int32
	var dK, dL, dM, dN, qZ, dO, q0, dP, q1, q2, G, dQ, dR, dS, q3, q4 int32
	var bw, dT, cJ, dU, dV, dW, dX, dY, dZ, b, q5, d0, q6, q7, q8, q9 int32
	var bx, cK, d1, d2, ra, d3, rb, rc, rd, re, rf, d4, rg, d5, rh, by int32
	var d6, ri, d7, rj, d8, rk, d9, rl, rm, A, ea, rn, ro, bg, cL, eb int32
	var ec, ed, rp, rq, rr, rs, rt, ru, rv, rw, ee, ef, rx, bh, am, eg int32
	var eh, ry, ei, rz, ej, rA, rB, ek, el, em, en, rC, eo, rD, ep, rE int32
	var rF, aA, eq, rG, rH, er, es, et, rI, eu, rJ, ev, rK, rL, an, rM int32
	var cM, cN, b0, rN, rO, rP, ew, ai, ex, ey, rQ, b1, rR, rS, rT, ez int32
	var ao, eA, rU, rV, eB, rW, rX, eC, eD, eE, eF, eG, bz, eH, eI, eJ int32
	var eK, rY, rZ, b2, eL, eM, eN, eO, r0, eP, r1, eQ, r2, r3, bi, bA int32
	var eR, eS, r4, eT, eU, eV, r5, eW, r6, r7, eX, r8, eY, r9, eZ, sa int32
	var sb, x, e0, sc, e1, sd, se, sf, sg, bB, cO, e2, e3, sh, e4, si int32
	var sj, sk, sl, sm, e5, sn, e6, so, bC, sp, e7, b3, e8, e9, sq, sr int32
	var ss, st, fa, su, fb, sv, fc, sw, sx, ap, sy, fd, sz, fe, sA, sB int32
	var aB, ff, fg, fh, fi, fj, fk, fl, sC, sD, sE, sF, fm, sG, fn, sH int32
	var fo, sI, sJ, aq, sK, fp, sL, fq, sM, sN, aC, fr, fs, ft, fu, fv int32
	var fw, fx, sO, sP, sQ, sR, fy, fz, sS, fA, sT, fB, sU, sV, n, sW int32
	var fC, sX, sY, sZ, s0, bD, cP, fD, fE, s1, fF, s2, s3, s4, s5, s6 int32
	var fG, s7, fH, s8, bE, fI, s9, fJ, fK, ta, fL, tb, tc, td, bF, cQ int32
	var fM, fN, te, fO, tf, tg, th, ti, tj, fP, tk, fQ, tl, bG, fR, tm int32
	var fS, tn, to, tp, bH, fT, fU, fV, fW, fX, tq, tr, ts, tt, fY, fZ int32
	var f0, tu, f1, f2, tv, tw, tx, ty, f3, tz, f4, f5, tA, tB, aD, f6 int32
	var f7, f8, f9, tC, b4, tD, ga, tE, tF, aE, gb, tG, tH, gc, gd, ge int32
	var gf, tI, tJ, b5, gg, gh, gi, gj, gk, tK, gl, tL, tM, gm, tN, gn int32
	var tO, gp, tP, tQ, H, gq, tR, tS, tT, tU, gr, gs, tV, gt, tW, tX int32
	var aF, gu, gv, gw, gx, tY, b6, tZ, gy, t0, t1, I, gz, gA, gB, t2 int32
	var t3, b7, gC, cR, gD, gE, gF, gG, gH, t4, gI, t5, gJ, t6, t7, B int32
	var gK, t8, t9, bj, cS, gL, gM, gN, ua, ub, uc, ud, ue, uf, ug, uh int32
	var ui, gO, uj, uk, y, ul, gP, um, un, uo, up, bI, cT, gQ, gR, uq int32
	var gS, ur, us, ut, uu, uv, gT, uw, gU, ux, bJ, gV, uy, gW, gX, gY int32
	var uz, b8, gZ, g0, uA, b9, uB, g1, uC, uD, aG, g2, g3, g4, uE, ca int32
	var uF, g5, uG, uH, aH, aI, g6, g7, uI, g8, uJ, g9, uK, uL, ha, hb int32
	var hc, hd, uM, he, uN, uO, aJ, hf, hg, hh, hi, uP, hj, uQ, hk, uR int32
	var uS, aK, uT, hl, hm, hn, ho, hp, uU, hq, uV, uW, hr, uX, hs, uY int32
	var uZ, J, ht, u0, u1, u2, u3, hu, hv, hw, hx, hy, u4, hz, u5, hA int32
	var u6, u7, aL, hB, hC, hD, hE, u8, hF, u9, hG, va, vb, hH, hI, vc int32
	var hJ, vd, hK, ve, vf, K, hL, vg, vh, vi, vj, hM, hN, hO, hP, hQ int32
	var vk, hR, vl, hS, vm, vn, aM, hT, hU, hV, hW, vo, cU, hX, vp, vq int32
	var cV, hY, hZ, vr, h0, vs, h1, vt, vu, h2, h3, vv, h4, vw, h5, vx int32
	var vy, aN, h6, h7, h8, h9, vz, ia, vA, ib, vB, vC, aO, ic, id, ie int32
	var ig, vD, ih, vE, ii, vF, vG, L, vH, vI, vJ, vK, ij, ik, il, im int32
	var in, vL, io, vM, ip, vN, vO, aP, iq, ir, is, it, vP, iu, vQ, iv int32
	var vR, vS, aQ, aR, iw, ix, vT, iy, vU, iz, vV, vW, iA, iB, iC, iD int32
	var vX, iE, vY, iF, vZ, v0, N, v1, v2, v3, v4, iG, iH, iI, iJ, v5 int32
	var cb, v6, iK, v7, v8, aS, v9, iL, iM, wa, iN, wb, wc, O, iO, iP int32
	var wd, we, cc, iQ, cW, iR, iS, iT, iU, iV, iW, wf, iX, wg, iY, wh int32
	var wi, aT, wj, wk, iZ, i0, i1, i2, wl, wm, cd, i3, i4, i5, i6, i7 int32
	var wn, i8, wo, wp, i9, wq, ja, wr, jb, ws, wt, P, jc, wu, wv, ww int32
	var wx, jd, je, jf, jg, wy, jh, wz, ji, wA, wB, Q, wC, wD, wE, wF int32
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, bk, ar, ju, jv, wG int32
	var jw, wH, jx, wI, wJ, jy, jz, jA, wK, jB, wL, jC, wM, wN, R, wO int32
	var wP, wQ, wR, jD, jE, jF, jG, jH, jI, jJ, wS, jK, wT, wU, jL, wV int32
	var jM, wW, jN, wX, wY, S, jO, wZ, w0, w1, w2, jP, jQ, jR, jS, w3 int32
	var jT, w4, jU, w5, w6, T, w7, w8, w9, xa, jV, jW, jX, jY, jZ, j0 int32
	var j1, j2, xb, j3, xc, j4, xd, xe, U, xf, xg, xh, xi, j5, j6, j7 int32
	var j8, j9, ka, kb, kc, xj, ce, xk, kd, xl, xm, aU, ke, xn, xo, kf int32
	var kg, kh, ki, kj, xp, xq, cf, kk, kl, cX, xr, xs, km, xt, xu, bK int32
	var cY, kn, ko, kp, cZ, xv, kq, xw, xx, aV, kr, ks, kt, ku, xy, kv int32
	var xz, kw, xA, xB, aW, kx, ky, kz, kA, c0, kB, xC, kC, xD, kD, xE int32
	var xF, as, xG, kE, xH, kF, xI, xJ, aX, aY, kG, kH, kI, kJ, xK, kK int32
	var xL, kL, xM, xN, kM, kN, kO, xO, kP, xP, kQ, xQ, xR, aZ, a0, kR int32
	var kS, xS, kT, xT, kU, xU, xV, kV, kW, kX, kY, xW, kZ, xX, k0, xY int32
	var xZ, k1, k2, cg, ch, k3, k4, k5, k6, x0, ci, x1, k7, x2, x3, a1 int32
	var k8, x4, x5, k9, la, lb, lc, ld, x6, x7, cj, le, lf, c1, x8, x9 int32
	var lg, ya, yb, bL, c2, lh, li, lj, c3, yc, lk, yd, ye, a2, ll, lm int32
	var ln, yf, ck, yg, cl, yh, yi, V, yj, yk, yl, ym, lo, yn, yo, W int32
	var lp, cm, yp, yq, yr, ys, lq, lr, ls, lt, lu, yt, lv, yu, lw, yv int32
	var yw, a3, lx, ly, lz, lA, yx, lB, yy, lC, yz, yA, at, yB, lD, yC int32
	var lE, yD, yE, a4, lF, lG, lH, lI, lJ, lK, lL, yF, lM, yG, lN, yH int32
	var yI, cn, lO, lP, yJ, lQ, yK, lR, yL, yM, lS, lT, yN, lU, yO, lV int32
	var yP, yQ, a5, a6, lW, lX, yR, lY, yS, lZ, yT, yU, l1, l2, l3, l4 int32
	var l5, l6, l7, l8, l9, ma, yV, mb, yW, mc, yX, yY, a7, a8, md, me int32
	var yZ, mf, y0, mg, y1, y2, mh, mi, mj, mk, ml, mm, mn, y3, mo, y4 int32
	var y5, mp, mq, mr, ms, y6, mt, y7, y8, mu, mv, c4, c5, mw, mx, y9 int32
	var my, mz, za, zb, zc, zd, mA, ze, mB, mC, zf, zg, a9, mD, mE, mF int32
	var zh, co, zi, mG, zj, zk, ba, zl, zm, mH, mI, mJ, mK, zn, zo, cp int32
	var mL, mM, zp, mN, zq, mO, zr, zs, X, mP, zt, zu, zv, zw, mQ, zx int32
	var mR, zy, zz, bb, mS, mT, mU, zA, cq, zB, mV, zC, zD, Y, mW, cr int32
	var mX, mY, zE, zF, cs, mZ, c6, m0, m1, m2, m3, m4, zG, m5, zH, m6 int32
	var zI, zJ, C, m7, zK, zL, bl, c7, m8, m9, na, zM, zN, zO, zP, zQ int32
	var zR, zS, zT, zU, nb, zV, zW, Z, nc, zX, zY, zZ, z0, nd, ne, nf int32
	var ng, z1, nh, ni, nj, z2, nk, z3, nl, z4, z5, bc, nm, nn, no, np int32
	var z6, c8, nq, z7, z8, c9, nr, ns, z9, nt, Aa, nu, Ab, Ac, nv, nw int32
	var Ad, nx, Ae, ny, Af, Ag, bd, nz, nA, nB, nC, nD, Ah, nE, nF, Ai int32
	var Aj, nG, nH, nI, nJ, nK, Ak, nL, Al, Am, nM, nN, An, nO, nP, Ao int32
	var Ap, be, nQ, nR, nS, nT, nU, Aq, nV, nW, Ar, As, nX, nY, nZ, n0 int32
	var n1, At, n2, Au, Av, n3, n4, Aw, n5, n6, Ax, Ay, bf, n7, n8, n9 int32
	var oa, Az, ct, AA, ob, AB, AC, aa, AD, AE, AF, AG, oc, od, AH, oe int32
	var AI, AJ, ab, AK, AL, AM, AN, of, og, oh, oi, oj, AO, cu, AP, cv int32
	var AQ, AR, ok, ol, om, on, oo, AS, op, AT, AU, oq, or, AV, AW, os int32
	var AX, ot, AY, ou, AZ, A0, ac, ov, A1, A2, A3, A4, ow, ox, oy, oz int32
	var oA, A5, oB, A6, oC, A7, A8, ad, A9, Ba, Bb, Bc, oD, oE, oF, oG int32
	var oH, oI, oJ, oK, oL, oM, Bd, oN, Be, oO, Bf, Bg, oP, oQ, Bh, oR int32
	var Bi, oS, Bj, Bk, oT, oU, oV, oW, bm, au, oX, oY, Bl, oZ, Bm, o0 int32
	var Bn, Bo, o1, o2, o, p, q, o3, o4, cw, cx, o5, o6, o7, Bp, o8 int32
	var Bq, o9, Br, Bs, ae, Bt, Bu, Bv, Bw, pa, pb, pc, pd, af, Bx, pe int32
	var By, pf, Bz, BA, w, pg, ph, pi, BB, pj, BC, BD, pk, BE, pl, BF int32
	var pm, BG, BH, ag, da, BI, BJ, BK, BL, pn, po, pp, pq, BM, bM, BN int32
	var BO, db, BP, BQ, BR, BS, aj, BT, BU, BV, BW, BX, dc, pr, ps, pt int32
	var BY, pu, BZ, pv, B0, pw, B1, B2, r, B3, px, B4, py, B5, B6, z int32
	var B7, ak, B8, dd, pz, B9, de, pA, Ca, pB, pC, Cb, bN, df, pD, dg int32
	var pE, pF, pG, pH, bO, pI, dh, di, dj, Cc, Cd, dk, pJ, Ce, Cf, Cg int32
	var Ch, bP, pK, cy, al, Ci, Cj, Ck, Cl, Cm, cz, pL, pM, bQ, ah, pN int32
	var pO, Cn, Co, Cp, Cq, pP, pQ, av, Cr, Cs, dl, Ct, Cu, Cv, bn, pR int32
	var pS, Cw, Cx, cA, pT, pU, pV, pW, pX, Cy, Cz, cB, pY, pZ, p0, p1 int32
	var bo, bp, aw, bq, p2, p3, p4, ax, ay, cC, cD, cE, s, t, u, p5 int32
	var p6, p7, p8, p9, qa, qb, bR, br, bS, bT, qc, qd, cF, cG, cH, qe int32
	var qf, qg, bU, bV, bW, bX, bY, f, g, h, i, j, k, qh, dm, bs int32
	var dn, bt, bu, qi, qj, qk, ql, qm, qn int32
	var CA, CB, qo, qp, CC, CD, qq, qr, CE, CF, qs, qt int64
	var CG, CH, CI, bv float64
	qu = m.G0
	c = qu - 32
	m.G0 = c
	qv = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[49])))
	do = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < do {
		dp = cI
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = do + 1
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[49])))
	dp = qx
cO:
	bZ = c + 12
	dq = 0
	d = dp
	l = dq
	v = dq
c:
	qy = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[50])))
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(qz)+72))
	if ds == 0 {
		goto cP
	}
	qA = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, l0, dr)
	a = m.M
	E = qA
cQ:
	dt = 135
	e = 0
	if E == e {
		bY = dt
		goto u
	}
	qC = m.G23
	if E == qC {
		goto ah
	}
	qD = m.G24
	if E == qD {
		goto ah
	}
	qE = m.G5
	if E != qE {
		goto cR
	}
ah:
	qF = m.G23
	dw = base.B2i32(E == qF)
cS:
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dx {
		goto ai
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dy
	if dy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	if dw == 0 {
		goto aj
	}
	qG = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[51])))
	qH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(qH)+72))
	if dA == 0 {
		goto cT
	}
	qI = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, l0, dz)
	a = m.M
	F = qI
cU:
	if F == 0 {
		bY = dt
		goto u
	}
	qK = m.G23
	if F == qK {
		goto ak
	}
	qL = m.G24
	if F == qL {
		goto ak
	}
	qM = m.G5
	if F != qM {
		goto cV
	}
ak:
	qN = m.G23
	dD = base.B2i32(F == qN)
cW:
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto al
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	if dD == 0 {
		goto aj
	}
	qO = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[51])))
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(qP)+72))
	if dH == 0 {
		goto cX
	}
	qQ = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, l0, dG)
	a = m.M
	D = qQ
cY:
	if D != 0 {
		goto cZ
	}
	bY = 136
u:
	f = c
	g = d
	h = bY
	i = e
	j = l
	k = 0
a:
	qh = m.G1
	Fn4278(m, qh+40721, h, qh+752)
	a = m.M
	dm = f
	bs = g
	dn = i
	bt = j
	bu = k
am:
	if bs == 0 {
		goto N
	}
	qi = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qi {
		goto N
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qj
	if qj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
N:
	if bt == 0 {
		goto O
	}
	qk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qk {
		goto O
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ql
	if ql != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
O:
	if bu == 0 {
		goto P
	}
	qm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < qm {
		goto P
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = qn
	if qn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
P:
	m.G0 = dm + 32
	return dn
m:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	f = c
	g = d
	h = bV
	i = e
	j = bW
	k = bX
	goto a
an:
	qe = *(*int32)(unsafe.Add(a, uint32(cF)))
	if qe <= 1073741823 {
		goto c0
	}
	f = c
	g = d
	h = cG
	i = e
	j = cH
	k = 0
	goto a
v:
	qc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < qc {
		goto ao
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = qd
	if qd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ao:
	if bR != 0 {
		cF = bR
		cG = bS
		cH = bT
		goto an
	}
	f = c
	g = d
	h = bS
	i = e
	j = bT
	k = 0
	goto a
ap:
	bR = p9
	br = qa
	bS = qb
	bT = l
	goto v
aq:
	p9 = p7
	qa = p8
	qb = 135
	goto ap
ar:
	f = c
	g = d
	h = 142
	i = e
	j = b
	k = 0
	goto a
as:
	cF = ai
	cG = 143
	cH = b
	goto an
d:
	p5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < p5 {
		f = c
		g = d
		h = t
		i = e
		j = b
		k = u
		goto a
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = p6
	if p6 == 0 {
		bU = s
		bV = t
		bW = b
		bX = u
		goto m
	}
	f = c
	g = d
	h = t
	i = e
	j = b
	k = u
	goto a
Q:
	if cC == 0 {
		f = c
		g = d
		h = cD
		i = e
		j = b
		k = cE
		goto a
	}
	s = cC
	t = cD
	u = cE
	goto d
g:
	cC = ax
	cD = ay
	cE = 0
	goto Q
at:
	ax = p4
	ay = 154
	goto g
i:
	p2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < p2 {
		goto au
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = p3
	if p3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
au:
	cC = bo
	cD = bq
	cE = bp
	goto Q
c1:
	Bx = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[52])))
	By = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(By)+72))
	if pf == 0 {
		goto c2
	}
	Bz = m.T0[pf].(func(*base.Module, int32, int32) int32)(m, l0, pe)
	a = m.M
	w = Bz
c3:
	if w != 0 {
		goto c4
	}
	f = c
	g = d
	h = 266
	i = e
	j = b
	k = bA
	goto a
cP:
	qB = m.Env.PyObject_GetAttr(m, l0, dr)
	a = m.M
	E = qB
	goto cQ
cR:
	du = 0
	dv = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if dv < du {
		p7 = du
		p8 = E
		goto aq
	}
	dw = dv
	goto cS
h:
	q5 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[53])))
	if b == d0 {
		goto R
	}
	q6 = m.G5
	if b == q6 {
		goto j
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q8 = m.G11
	if q7 != q8 {
		goto c5
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q9 != 1 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cK = bx & 32
	d1 = int32(uint32(bx)>>2) & 7
	if d1 == 1 {
		goto c6
	}
	if d1 != 2 {
		goto c7
	}
	if cK == 0 {
		goto c8
	}
	if bx&64 != 0 {
		goto c9
	}
	d2 = 28
da:
	ra = int32(*(*uint16)(unsafe.Add(a, uint32(b+d2))))
	by = ra
w:
	if by == 10 {
		goto R
	}
j:
	rC = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[54])))
	rD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(rD)+72))
	if ep == 0 {
		goto db
	}
	rE = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, l0, eo)
	a = m.M
	aA = rE
dc:
	if aA != 0 {
		goto dd
	}
	f = c
	g = d
	h = 141
	i = e
	j = b
	k = 0
	goto a
av:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = dZ
	goto h
aj:
	qZ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[55])))
	q0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(q0)+72))
	if dP == 0 {
		goto de
	}
	q1 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, l0, dO)
	a = m.M
	G = q1
df:
	dQ = 138
	if G == 0 {
		bY = dQ
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dR {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dR + 1
dg:
	dS = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q3
	q4 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	bw = m.Env.PyObject_VectorcallMethod(m, q4, c+8, int32(-2147483646), int32(0))
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dT {
		goto S
	}
	cJ = dT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		dV = cJ
		goto dh
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dU {
		goto S
	}
	dV = dU
dh:
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dW
	if dW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	if bw == 0 {
		bY = dQ
		goto u
	}
	if l == 0 {
		b = bw
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dX {
		b = bw
		goto h
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dY
	if dY != 0 {
		b = bw
		goto h
	}
	dZ = bw
	goto av
cT:
	qJ = m.Env.PyObject_GetAttr(m, l0, dz)
	a = m.M
	F = qJ
	goto cU
cV:
	dB = 0
	dC = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if dC < dB {
		p7 = dB
		p8 = F
		goto aq
	}
	dD = dC
	goto cW
cX:
	qR = m.Env.PyObject_GetAttr(m, l0, dG)
	a = m.M
	D = qR
	goto cY
cZ:
	qS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	qT = m.G12
	if qS != qT {
		goto di
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	qU = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dI <= qU>>1 {
		goto dj
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dJ
	qV = *(*int32)(unsafe.Add(a, uint32(D)+12))
	qW = *(*int32)(unsafe.Add(a, uint32(qV+dJ<<2)))
	az = qW
aw:
	if az != 0 {
		goto dk
	}
	p9 = 0
	qa = D
	qb = 136
	goto ap
di:
	qY = Fn4387(m, D)
	a = m.M
	az = qY
	goto aw
dj:
	qX = Fn4386(m, D)
	a = m.M
	az = qX
	goto aw
dk:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto ax
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	if l == 0 {
		b = az
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dM {
		b = az
		goto h
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dN
	if dN == 0 {
		dZ = az
		goto av
	}
	b = az
	goto h
de:
	q2 = m.Env.PyObject_GetAttr(m, l0, dO)
	a = m.M
	G = q2
	goto df
e:
	goto c1
n:
	if v == 0 {
		l = b
		goto c
	}
	af = v
	goto e
ay:
	o6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < o6 {
		goto az
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = o7
	if o7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
az:
	if o5 != 0 {
		af = v
		goto e
	}
	Bp = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[58])))
	Bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(Bq)+72))
	if o9 == 0 {
		goto dl
	}
	Br = m.T0[o9].(func(*base.Module, int32, int32) int32)(m, l0, o8)
	a = m.M
	ae = Br
dm:
	if ae != 0 {
		goto dn
	}
	f = c
	g = d
	h = mP
	i = e
	j = b
	k = 0
	goto a
x:
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	l = b
	v = cw
	goto c
do:
	o3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < o3 {
		l = b
		goto c
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = o4
	if o4 != 0 {
		l = b
		goto c
	}
	cw = v
	cx = au
	goto x
b:
	bo = 0
	bp = o
	aw = p
	bq = q
	goto i
R:
	rj = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[59])))
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(rk)+72))
	if d9 == 0 {
		goto dp
	}
	rl = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, l0, d8)
	a = m.M
	A = rl
dq:
	if A != 0 {
		goto dr
	}
	f = c
	g = d
	h = 140
	i = e
	j = b
	k = 0
	goto a
c5:
	d6 = 0
	ri = m.Env.PyObject_RichCompare(m, b, d0, int32(2))
	a = m.M
	d7 = Fn4365(m, ri)
	a = m.M
	if d6 <= d7 {
		goto ds
	}
	f = c
	g = d
	h = 139
	i = e
	j = b
	k = d6
	goto a
c7:
	if cK == 0 {
		goto dt
	}
	if bx&64 != 0 {
		goto du
	}
	d4 = 28
dv:
	d5 = b + d4
dw:
	rh = *(*int32)(unsafe.Add(a, uint32(d5)))
	by = rh
	goto w
c8:
	re = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rf = int32(*(*uint16)(unsafe.Add(a, uint32(re))))
	by = rf
	goto w
c6:
	if cK == 0 {
		goto dx
	}
	if bx&64 != 0 {
		goto dy
	}
	d3 = 28
dz:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(b+d3))))
	by = rb
	goto w
c9:
	d2 = 20
	goto da
dx:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(rc))))
	by = rd
	goto w
dy:
	d3 = 20
	goto dz
dt:
	rg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d5 = rg
	goto dw
du:
	d4 = 20
	goto dv
ds:
	if d7 == 0 {
		goto j
	}
	goto R
dp:
	rm = m.Env.PyObject_GetAttr(m, l0, d8)
	a = m.M
	A = rm
	goto dq
dr:
	ea = *(*int32)(unsafe.Add(a, uint32(A)+4))
	rn = m.G25
	ro = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[56])))
	if ea != rn {
		goto dA
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cL&1 == 0 {
		goto dB
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eb {
		am = bg
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eb + 1
	am = bg
aA:
	eg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eg {
		goto aB
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eh
	if eh != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aB:
	ry = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[59])))
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(rz)+76))
	if ej == 0 {
		goto dC
	}
	rA = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, l0, ei, am)
	a = m.M
	ek = rA
dD:
	el = 0
	if el <= ek {
		goto dE
	}
	s = am
	t = 140
	u = el
	goto d
o:
	if bh != 0 {
		am = bh
		goto aA
	}
	o = 0
	p = A
	q = 140
	goto b
dF:
	ee = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if ec != 0 {
		goto dG
	}
	ef = ee
dH:
	rx = m.Env.PyLong_FromLong(m, ef+1)
	a = m.M
	bh = rx
	goto o
dA:
	ru = m.G22
	if ea != ru {
		goto dI
	}
	CG = *(*float64)(unsafe.Add(a, uint32(A)+8))
	rv = m.Env.PyFloat_FromDouble(m, base.F64_add(CG, float64(1)))
	a = m.M
	bh = rv
	goto o
dB:
	ec = cL & 2
	ed = int32(uint32(cL) >> 3)
	if ed == 1 {
		goto dF
	}
	if ed != 2 {
		goto dJ
	}
	CA = int64(*(*uint32)(unsafe.Add(a, uint32(A)+16)))
	CB = int64(*(*uint32)(unsafe.Add(a, uint32(A)+12)))
	qo = CA<<30 | CB
	if ec != 0 {
		goto dK
	}
	qp = qo
dL:
	rp = m.Env.PyLong_FromLongLong(m, qp+1)
	a = m.M
	bh = rp
	goto o
dJ:
	rq = m.G25
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+48))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = m.T0[rs].(func(*base.Module, int32, int32) int32)(m, A, bg)
	a = m.M
	bh = rt
	goto o
dK:
	qp = 0 - qo
	goto dL
dI:
	rw = m.Env.PyNumber_InPlaceAdd(m, A, bg)
	a = m.M
	bh = rw
	goto o
dG:
	ef = 0 - ee
	goto dH
dC:
	rB = m.Env.PyObject_SetAttr(m, l0, ei, am)
	a = m.M
	ek = rB
	goto dD
dE:
	em = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < em {
		goto j
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = en
	if en != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto j
db:
	rF = m.Env.PyObject_GetAttr(m, l0, eo)
	a = m.M
	aA = rF
	goto dc
dd:
	eq = 0
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[60])))
	er = Fn4364(m, aA, rH)
	a = m.M
	if !(eq <= er) {
		s = aA
		t = 141
		u = eq
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < es {
		goto aC
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = et
	if et != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	if er == 0 {
		goto y
	}
	rI = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[61])))
	rJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if ev == 0 {
		goto dM
	}
	rK = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, l0, eu)
	a = m.M
	an = rK
dN:
	if an == 0 {
		goto ar
	}
	rM = m.G1
	cM = 0
	cN = 142
	b0 = m.Env.PyObject_Repr(m, an)
	a = m.M
	if b0 == cM {
		bR = cM
		br = an
		bS = cN
		bT = b
		goto v
	}
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[62])))
	rO = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	rP = m.G11
	if rO == rP {
		ai = b0
		goto dO
	}
	ew = Fn4367(m, b0, rN)
	a = m.M
	if ew == 0 {
		bR = cM
		br = an
		bS = cN
		bT = b
		goto v
	}
	ai = ew
dO:
	ex = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aD:
	rQ = m.G1
	b1 = m.Env.PyObject_Repr(m, b)
	a = m.M
	if b1 == 0 {
		goto as
	}
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[62])))
	rS = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	rT = m.G11
	if rS == rT {
		ao = b1
		goto dP
	}
	ez = Fn4367(m, b1, rR)
	a = m.M
	if ez == 0 {
		goto as
	}
	ao = ez
dP:
	eA = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = rU
	rV = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = rV
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	eB = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ao
	rW = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	rX = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	eD = 25
	eE = 31
	eF = 2
	eG = 7
	bz = Fn4371(m, c+16, 4, rW+rX+34, eC<<(uint(eD)%32)>>(uint(eE)%32)+int32(uint32(eC)>>(uint(eF)%32))&eG|(eB<<(uint(eD)%32)>>(uint(eE)%32)+int32(uint32(eB)>>(uint(eF)%32))&eG))
	a = m.M
	if bz != 0 {
		goto dQ
	}
	bR = ai
	br = ao
	bS = cN
	bT = b
	goto v
y:
	r0 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[61])))
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if eQ == 0 {
		goto dR
	}
	r2 = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, l0, eP)
	a = m.M
	bi = r2
dS:
	bA = 0
	if bi != 0 {
		goto dT
	}
	f = c
	g = d
	h = 144
	i = e
	j = b
	k = bA
	goto a
dM:
	rL = m.Env.PyObject_GetAttr(m, l0, eu)
	a = m.M
	an = rL
	goto dN
dQ:
	eH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eH {
		goto aE
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eI
	if eI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aE:
	eJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eJ {
		goto aF
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eK
	if eK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bz
	b2 = Fn4270(m, rZ, bZ, -2147483647)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eL {
		goto aG
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eM
	if eM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aG:
	if b2 == 0 {
		goto ar
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eN {
		goto y
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = eO
	if eO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto y
dR:
	r3 = m.Env.PyObject_GetAttr(m, l0, eP)
	a = m.M
	bi = r3
	goto dS
dT:
	eR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eR {
		goto aH
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eS
	if eS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aH:
	r4 = m.G5
	if bi != r4 {
		goto dU
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[66])))
	eV = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[52])))
	r5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(r5)+76))
	if eW == 0 {
		goto dV
	}
	r6 = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, l0, eV, eU)
	a = m.M
	eX = r6
dW:
	if 0 <= eX {
		af = v
		goto e
	}
	f = c
	g = d
	h = 145
	i = e
	j = b
	k = 0
	goto a
dU:
	r8 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[61])))
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(r9)+72))
	if eZ == 0 {
		goto dX
	}
	sa = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, l0, eY)
	a = m.M
	x = sa
dY:
	if x != 0 {
		goto dZ
	}
	f = c
	g = d
	h = 147
	i = e
	j = b
	k = bA
	goto a
dV:
	r7 = m.Env.PyObject_SetAttr(m, l0, eV, eU)
	a = m.M
	eX = r7
	goto dW
dX:
	sb = m.Env.PyObject_GetAttr(m, l0, eY)
	a = m.M
	x = sb
	goto dY
dZ:
	e0 = 1
	sc = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[49])))
	if x == e1 {
		b3 = e0
		goto T
	}
	sd = m.G5
	if x == sd {
		goto aI
	}
	se = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sf = m.G11
	if se != sf {
		goto d0
	}
	sg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if sg != 1 {
		goto aI
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cO = bB & 32
	e2 = int32(uint32(bB)>>2) & 7
	if e2 == 1 {
		goto d1
	}
	if e2 != 2 {
		goto d2
	}
	if cO == 0 {
		goto d3
	}
	if bB&64 != 0 {
		goto d4
	}
	e3 = 28
d5:
	sh = int32(*(*uint16)(unsafe.Add(a, uint32(x+e3))))
	bC = sh
z:
	if bC == 32 {
		b3 = e0
		goto T
	}
aI:
	b3 = 0
T:
	e8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	if b3 == 0 {
		goto d6
	}
	sq = m.G23
	if b == sq {
		goto aK
	}
	sr = m.G24
	if b == sr {
		goto aK
	}
	ss = m.G5
	if b != ss {
		goto d7
	}
aK:
	st = m.G23
	mw = base.B2i32(b == st)
d8:
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if mw != 0 {
		goto d9
	}
	y9 = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[61])))
	mz = *(*int32)(unsafe.Add(a, uint32(mx)+76))
	if mz == 0 {
		goto ea
	}
	za = m.G5
	zb = m.T0[mz].(func(*base.Module, int32, int32, int32) int32)(m, l0, my, za)
	a = m.M
	mA = zb
eb:
	if 0 <= mA {
		af = v
		goto e
	}
	f = c
	g = d
	h = 149
	i = e
	j = b
	k = 0
	goto a
d0:
	sp = m.Env.PyObject_RichCompare(m, x, e1, int32(2))
	a = m.M
	e7 = Fn4365(m, sp)
	a = m.M
	if 0 <= e7 {
		b3 = e7
		goto T
	}
	ax = x
	ay = 147
	goto g
d2:
	if cO == 0 {
		goto ec
	}
	if bB&64 != 0 {
		goto ed
	}
	e5 = 28
ee:
	e6 = x + e5
ef:
	so = *(*int32)(unsafe.Add(a, uint32(e6)))
	bC = so
	goto z
d3:
	sl = *(*int32)(unsafe.Add(a, uint32(x)+28))
	sm = int32(*(*uint16)(unsafe.Add(a, uint32(sl))))
	bC = sm
	goto z
d1:
	if cO == 0 {
		goto eg
	}
	if bB&64 != 0 {
		goto eh
	}
	e4 = 28
ei:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(x+e4))))
	bC = si
	goto z
d4:
	e3 = 20
	goto d5
eg:
	sj = *(*int32)(unsafe.Add(a, uint32(x)+28))
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(sj))))
	bC = sk
	goto z
eh:
	e4 = 20
	goto ei
ec:
	sn = *(*int32)(unsafe.Add(a, uint32(x)+28))
	e6 = sn
	goto ef
ed:
	e5 = 20
	goto ee
d6:
	su = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[61])))
	sv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if fc == 0 {
		goto ej
	}
	sw = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, l0, fb)
	a = m.M
	ap = sw
ek:
	if ap != 0 {
		goto el
	}
	f = c
	g = d
	h = 183
	i = e
	j = b
	k = bA
	goto a
d7:
	fa = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= fa {
		mw = fa
		goto d8
	}
	f = c
	g = d
	h = 148
	i = e
	j = b
	k = 0
	goto a
ej:
	sx = m.Env.PyObject_GetAttr(m, l0, fb)
	a = m.M
	ap = sx
	goto ek
el:
	sy = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[67])))
	sz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(sz)+72))
	if fe == 0 {
		goto em
	}
	sA = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, l0, fd)
	a = m.M
	aB = sA
en:
	ff = 183
	if aB == 0 {
		c4 = ap
		c5 = ff
		goto U
	}
	fg = 0
	fh = m.Env.PySequence_Contains(m, aB, ap)
	a = m.M
	if fh < fg {
		bo = aB
		bp = fg
		aw = ap
		bq = ff
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fi {
		goto aL
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fj
	if fj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aL:
	fk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fk {
		goto aM
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fl
	if fl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aM:
	if fh != 1 {
		goto eo
	}
	sC = m.G23
	if b == sC {
		goto aN
	}
	sD = m.G24
	if b == sD {
		goto aN
	}
	sE = m.G5
	if b != sE {
		goto ep
	}
aN:
	sF = m.G23
	k6 = base.B2i32(b == sF)
eq:
	x0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(x0)+72))
	if k6 != 0 {
		goto er
	}
	x1 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[54])))
	if ci == 0 {
		goto es
	}
	x2 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, l0, k7)
	a = m.M
	a1 = x2
et:
	if a1 != 0 {
		goto eu
	}
	f = c
	g = d
	h = 186
	i = e
	j = b
	k = 0
	goto a
em:
	sB = m.Env.PyObject_GetAttr(m, l0, fd)
	a = m.M
	aB = sB
	goto en
U:
	o = 0
	p = c4
	q = c5
	goto b
eo:
	sG = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[61])))
	sH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(sH)+72))
	if fo == 0 {
		goto ev
	}
	sI = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, l0, fn)
	a = m.M
	aq = sI
ew:
	if aq != 0 {
		goto ex
	}
	f = c
	g = d
	h = 203
	i = e
	j = b
	k = 0
	goto a
ep:
	fm = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= fm {
		k6 = fm
		goto eq
	}
	f = c
	g = d
	h = 185
	i = e
	j = b
	k = 0
	goto a
ev:
	sJ = m.Env.PyObject_GetAttr(m, l0, fn)
	a = m.M
	aq = sJ
	goto ew
ex:
	sK = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[68])))
	sL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(sL)+72))
	if fq == 0 {
		goto ey
	}
	sM = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, l0, fp)
	a = m.M
	aC = sM
ez:
	fr = 203
	if aC == 0 {
		c4 = aq
		c5 = fr
		goto U
	}
	fs = 0
	ft = m.Env.PySequence_Contains(m, aC, aq)
	a = m.M
	if ft < fs {
		bo = aC
		bp = fs
		aw = aq
		bq = fr
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aO:
	fw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fw {
		goto aP
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fx
	if fx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aP:
	if ft != 1 {
		goto eA
	}
	sO = m.G23
	if b == sO {
		goto aQ
	}
	sP = m.G24
	if b == sP {
		goto aQ
	}
	sQ = m.G5
	if b != sQ {
		goto eB
	}
aQ:
	sR = m.G23
	kc = base.B2i32(b == sR)
eC:
	xj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(xj)+72))
	if kc != 0 {
		goto eD
	}
	xk = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[54])))
	if ce == 0 {
		goto eE
	}
	xl = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, l0, kd)
	a = m.M
	aU = xl
eF:
	if aU != 0 {
		goto eG
	}
	f = c
	g = d
	h = 205
	i = e
	j = b
	k = 0
	goto a
ey:
	sN = m.Env.PyObject_GetAttr(m, l0, fp)
	a = m.M
	aC = sN
	goto ez
eA:
	sS = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[61])))
	sT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(sT)+72))
	if fB == 0 {
		goto eH
	}
	sU = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, l0, fA)
	a = m.M
	n = sU
eI:
	if n != 0 {
		goto eJ
	}
	f = c
	g = d
	h = 216
	i = e
	j = b
	k = 0
	goto a
eB:
	fy = 0
	fz = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if fy <= fz {
		kc = fz
		goto eC
	}
	f = c
	g = d
	h = 204
	i = e
	j = b
	k = fy
	goto a
eH:
	sV = m.Env.PyObject_GetAttr(m, l0, fA)
	a = m.M
	n = sV
	goto eI
eJ:
	sW = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[69])))
	if n == fC {
		goto aR
	}
	sX = m.G5
	if n == sX {
		goto eK
	}
	sY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sZ = m.G11
	if sY != sZ {
		goto eL
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if s0 != 1 {
		goto V
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cP = bD & 32
	fD = int32(uint32(bD)>>2) & 7
	if fD == 1 {
		goto eM
	}
	if fD != 2 {
		goto eN
	}
	if cP == 0 {
		goto eO
	}
	if bD&64 != 0 {
		goto eP
	}
	fE = 28
eQ:
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(n+fE))))
	bE = s1
A:
	if bE != 97 {
		goto V
	}
aR:
	fW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fW {
		goto W
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fX
	if fX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	tq = m.G23
	if b == tq {
		goto aS
	}
	tr = m.G24
	if b == tr {
		goto aS
	}
	ts = m.G5
	if b != ts {
		goto eR
	}
aS:
	tt = m.G23
	fZ = base.B2i32(b == tt)
eS:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fZ != 0 {
		goto eT
	}
	tu = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[61])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f0)+76))
	if f2 == 0 {
		goto eU
	}
	tv = m.G5
	tw = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, l0, f1, tv)
	a = m.M
	f3 = tw
eV:
	if 0 <= f3 {
		af = v
		goto e
	}
	f = c
	g = d
	h = 218
	i = e
	j = b
	k = 0
	goto a
aT:
	o = fV
	p = n
	q = 216
	goto b
p:
	fT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fT {
		goto aU
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fU
	if fU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aU:
	if bH == 0 {
		l = b
		goto c
	}
	goto W
eK:
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[70])))
	tp = m.G5
	bH = base.B2i32(to == tp)
	goto p
V:
	fK = 1
	ta = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[70])))
	if n == fL {
		bH = fK
		goto p
	}
	tb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	tc = m.G11
	if tb != tc {
		goto eW
	}
	td = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if td != 1 {
		goto eX
	}
	bF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cQ = bF & 32
	fM = int32(uint32(bF)>>2) & 7
	if fM == 1 {
		goto eY
	}
	if fM != 2 {
		goto eZ
	}
	if cQ == 0 {
		goto e0
	}
	if bF&64 != 0 {
		goto e1
	}
	fN = 28
e2:
	te = int32(*(*uint16)(unsafe.Add(a, uint32(n+fN))))
	bG = te
B:
	if bG == 99 {
		bH = fK
		goto p
	}
eX:
	bH = 0
	goto p
eL:
	fI = 0
	s9 = m.Env.PyObject_RichCompare(m, n, fC, int32(2))
	a = m.M
	fJ = Fn4365(m, s9)
	a = m.M
	if fJ < fI {
		fV = fI
		goto aT
	}
	if fJ != 0 {
		goto aR
	}
	goto V
eN:
	if cP == 0 {
		goto e3
	}
	if bD&64 != 0 {
		goto e4
	}
	fG = 28
e5:
	fH = n + fG
e6:
	s8 = *(*int32)(unsafe.Add(a, uint32(fH)))
	bE = s8
	goto A
eO:
	s5 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(s5))))
	bE = s6
	goto A
eM:
	if cP == 0 {
		goto e7
	}
	if bD&64 != 0 {
		goto e8
	}
	fF = 28
e9:
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+fF))))
	bE = s2
	goto A
eP:
	fE = 20
	goto eQ
e7:
	s3 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(s3))))
	bE = s4
	goto A
e8:
	fF = 20
	goto e9
e3:
	s7 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fH = s7
	goto e6
e4:
	fG = 20
	goto e5
eW:
	fR = 0
	tm = m.Env.PyObject_RichCompare(m, n, fL, int32(2))
	a = m.M
	fS = Fn4365(m, tm)
	a = m.M
	if fS < fR {
		fV = fR
		goto aT
	}
	bH = fS
	goto p
eZ:
	if cQ == 0 {
		goto fa
	}
	if bF&64 != 0 {
		goto fb
	}
	fP = 28
fc:
	fQ = n + fP
fd:
	tl = *(*int32)(unsafe.Add(a, uint32(fQ)))
	bG = tl
	goto B
e0:
	ti = *(*int32)(unsafe.Add(a, uint32(n)+28))
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(ti))))
	bG = tj
	goto B
eY:
	if cQ == 0 {
		goto fe
	}
	if bF&64 != 0 {
		goto ff
	}
	fO = 28
fg:
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(n+fO))))
	bG = tf
	goto B
e1:
	fN = 20
	goto e2
fe:
	tg = *(*int32)(unsafe.Add(a, uint32(n)+28))
	th = int32(*(*uint8)(unsafe.Add(a, uint32(tg))))
	bG = th
	goto B
ff:
	fO = 20
	goto fg
fa:
	tk = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fQ = tk
	goto fd
fb:
	fP = 20
	goto fc
eR:
	fY = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= fY {
		fZ = fY
		goto eS
	}
	f = c
	g = d
	h = 217
	i = e
	j = b
	k = 0
	goto a
eT:
	tz = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[71])))
	f5 = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if f5 == 0 {
		goto fh
	}
	tA = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, l0, f4)
	a = m.M
	aD = tA
fi:
	if aD != 0 {
		goto fj
	}
	f = c
	g = d
	h = 220
	i = e
	j = b
	k = 0
	goto a
eU:
	tx = m.G5
	ty = m.Env.PyObject_SetAttr(m, l0, f1, tx)
	a = m.M
	f3 = ty
	goto eV
fh:
	tB = m.Env.PyObject_GetAttr(m, l0, f4)
	a = m.M
	aD = tB
	goto fi
fj:
	f6 = 0
	f7 = m.Env.PySequence_Contains(m, aD, b)
	a = m.M
	if !(f6 <= f7) {
		o = f6
		p = aD
		q = 220
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f8 {
		goto aV
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f9
	if f9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aV:
	tC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(tC)+72))
	if f7 != 1 {
		goto fk
	}
	tD = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[54])))
	if b4 == 0 {
		goto fl
	}
	tE = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, l0, ga)
	a = m.M
	aE = tE
fm:
	if aE != 0 {
		goto fn
	}
	f = c
	g = d
	h = 221
	i = e
	j = b
	k = 0
	goto a
aW:
	o = ka
	p = kb
	q = 224
	goto b
aX:
	j1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < j1 {
		goto aY
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = j2
	if j2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aY:
	if j0 != 0 {
		af = v
		goto e
	}
	xb = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[58])))
	xc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(xc)+72))
	if j4 == 0 {
		goto fo
	}
	xd = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, l0, j3)
	a = m.M
	U = xd
fp:
	if U != 0 {
		goto fq
	}
	f = c
	g = d
	h = gq
	i = e
	j = b
	k = 0
	goto a
fk:
	tV = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[72])))
	if b4 == 0 {
		goto fr
	}
	tW = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, l0, gt)
	a = m.M
	aF = tW
fs:
	if aF != 0 {
		goto ft
	}
	f = c
	g = d
	h = 228
	i = e
	j = b
	k = 0
	goto a
fl:
	tF = m.Env.PyObject_GetAttr(m, l0, ga)
	a = m.M
	aE = tF
	goto fm
fn:
	gb = 0
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[73])))
	gc = Fn4364(m, aE, tH)
	a = m.M
	if !(gb <= gc) {
		o = gb
		p = aE
		q = 221
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gd {
		goto aZ
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ge
	if ge != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aZ:
	if gc == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	gf = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = tI
	tJ = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[65])))
	b5 = Fn4270(m, tJ, bZ, -2147483647)
	a = m.M
	if b5 != 0 {
		goto fu
	}
	f = c
	g = d
	h = 222
	i = e
	j = b
	k = 0
	goto a
C:
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[49])))
	gk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[61])))
	tK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(tK)+76))
	if gl == 0 {
		goto fv
	}
	tL = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, l0, gk, gj)
	a = m.M
	gm = tL
fw:
	if 0 <= gm {
		goto fx
	}
	f = c
	g = d
	h = 223
	i = e
	j = b
	k = 0
	goto a
fu:
	gg = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gg {
		goto C
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gh
	if gh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto C
fv:
	tM = m.Env.PyObject_SetAttr(m, l0, gk, gj)
	a = m.M
	gm = tM
	goto fw
fx:
	tN = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[52])))
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(tO)+72))
	if gp == 0 {
		goto fy
	}
	tP = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, l0, gn)
	a = m.M
	H = tP
fz:
	gq = 224
	if H != 0 {
		goto fA
	}
	f = c
	g = d
	h = gq
	i = e
	j = b
	k = 0
	goto a
fy:
	tQ = m.Env.PyObject_GetAttr(m, l0, gn)
	a = m.M
	H = tQ
	goto fz
fA:
	tR = m.G23
	if H == tR {
		goto a0
	}
	tS = m.G24
	if H == tS {
		goto a0
	}
	tT = m.G5
	if H != tT {
		goto fB
	}
a0:
	tU = m.G23
	j0 = base.B2i32(H == tU)
	goto aX
fB:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if gr <= gs {
		j0 = gs
		goto aX
	}
	ka = gr
	kb = H
	goto aW
fr:
	tX = m.Env.PyObject_GetAttr(m, l0, gt)
	a = m.M
	aF = tX
	goto fs
ft:
	gu = 0
	gv = m.Env.PySequence_Contains(m, aF, b)
	a = m.M
	if !(gu <= gv) {
		o = gu
		p = aF
		q = 228
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gw {
		goto a1
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gx
	if gx != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a1:
	tY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(tY)+72))
	if gv != 1 {
		goto fC
	}
	tZ = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[55])))
	if b6 == 0 {
		goto fD
	}
	t0 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, l0, gy)
	a = m.M
	I = t0
fE:
	gz = 229
	if I != 0 {
		goto fF
	}
	f = c
	g = d
	h = gz
	i = e
	j = b
	k = 0
	goto a
X:
	ju = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ju {
		goto a2
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jv
	if jv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a2:
	wG = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[59])))
	wH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(wH)+76))
	if jx == 0 {
		goto fG
	}
	wI = m.T0[jx].(func(*base.Module, int32, int32, int32) int32)(m, l0, jw, ar)
	a = m.M
	jy = wI
fH:
	if 0 <= jy {
		goto fI
	}
	s = ar
	t = 230
	u = 0
	goto d
q:
	if bk != 0 {
		ar = bk
		goto X
	}
	o = 0
	p = B
	q = 230
	goto b
D:
	gZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gZ {
		goto a3
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g0
	if g0 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a3:
	uA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(uA)+72))
	if b8 == 0 {
		goto fJ
	}
	uB = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[50])))
	if b9 == 0 {
		goto fK
	}
	uC = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, l0, g1)
	a = m.M
	aG = uC
fL:
	if aG != 0 {
		goto fM
	}
	f = c
	g = d
	h = 238
	i = e
	j = b
	k = 0
	goto a
fN:
	gX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if gM != 0 {
		goto fO
	}
	gY = gX
fP:
	uz = m.Env.PyLong_FromLong(m, gY+1)
	a = m.M
	bk = uz
	goto q
fC:
	ui = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[61])))
	if b6 == 0 {
		goto fQ
	}
	uj = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, l0, gO)
	a = m.M
	y = uj
fR:
	if y != 0 {
		goto fS
	}
	f = c
	g = d
	h = 237
	i = e
	j = b
	k = 0
	goto a
fD:
	t1 = m.Env.PyObject_GetAttr(m, l0, gy)
	a = m.M
	I = t1
	goto fE
fF:
	gA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gA {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = gA + 1
fT:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gB
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	b7 = m.Env.PyObject_VectorcallMethod(m, t3, c+8, int32(-2147483647), gB)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gC {
		goto Y
	}
	cR = gC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cR
	if cR != 0 {
		gE = cR
		goto fU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gD {
		goto Y
	}
	gE = gD
fU:
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gF
	if gF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	if b7 == 0 {
		f = c
		g = d
		h = gz
		i = e
		j = b
		k = 0
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gG {
		goto a4
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gH
	if gH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a4:
	t4 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[59])))
	t5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(t5)+72))
	if gJ == 0 {
		goto fV
	}
	t6 = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, l0, gI)
	a = m.M
	B = t6
fW:
	if B != 0 {
		goto fX
	}
	f = c
	g = d
	h = 230
	i = e
	j = b
	k = 0
	goto a
fV:
	t7 = m.Env.PyObject_GetAttr(m, l0, gI)
	a = m.M
	B = t7
	goto fW
fX:
	gK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t8 = m.G25
	t9 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[56])))
	if gK != t8 {
		goto fY
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cS&1 == 0 {
		goto fZ
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gL {
		ar = bj
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gL + 1
	ar = bj
	goto X
fY:
	uf = m.G22
	if gK != uf {
		goto f0
	}
	CH = *(*float64)(unsafe.Add(a, uint32(B)+8))
	ug = m.Env.PyFloat_FromDouble(m, base.F64_add(CH, float64(1)))
	a = m.M
	bk = ug
	goto q
fZ:
	gM = cS & 2
	gN = int32(uint32(cS) >> 3)
	if gN == 1 {
		goto fN
	}
	if gN != 2 {
		goto f1
	}
	CC = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	CD = int64(*(*uint32)(unsafe.Add(a, uint32(B)+12)))
	qq = CC<<30 | CD
	if gM != 0 {
		goto f2
	}
	qr = qq
f3:
	ua = m.Env.PyLong_FromLongLong(m, qr+1)
	a = m.M
	bk = ua
	goto q
f1:
	ub = m.G25
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+48))
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.T0[ud].(func(*base.Module, int32, int32) int32)(m, B, bj)
	a = m.M
	bk = ue
	goto q
f2:
	qr = 0 - qq
	goto f3
f0:
	uh = m.Env.PyNumber_InPlaceAdd(m, B, bj)
	a = m.M
	bk = uh
	goto q
fQ:
	uk = m.Env.PyObject_GetAttr(m, l0, gO)
	a = m.M
	y = uk
	goto fR
fS:
	ul = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[70])))
	if y == gP {
		b8 = 1
		goto D
	}
	um = m.G5
	if y == um {
		b8 = 0
		goto D
	}
	un = *(*int32)(unsafe.Add(a, uint32(y)+4))
	uo = m.G11
	if un != uo {
		goto f4
	}
	up = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if up != 1 {
		goto f5
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cT = bI & 32
	gQ = int32(uint32(bI)>>2) & 7
	if gQ == 1 {
		goto f6
	}
	if gQ != 2 {
		goto f7
	}
	if cT == 0 {
		goto f8
	}
	if bI&64 != 0 {
		goto f9
	}
	gR = 28
ga:
	uq = int32(*(*uint16)(unsafe.Add(a, uint32(y+gR))))
	bJ = uq
E:
	if bJ == 99 {
		gV = 1
		goto gb
	}
f5:
	gV = 0
gb:
	b8 = gV
	goto D
f4:
	uy = m.Env.PyObject_RichCompare(m, y, gP, int32(2))
	a = m.M
	gW = Fn4365(m, uy)
	a = m.M
	if 0 <= gW {
		b8 = gW
		goto D
	}
	ax = y
	ay = 237
	goto g
f7:
	if cT == 0 {
		goto gc
	}
	if bI&64 != 0 {
		goto gd
	}
	gT = 28
ge:
	gU = y + gT
gf:
	ux = *(*int32)(unsafe.Add(a, uint32(gU)))
	bJ = ux
	goto E
f8:
	uu = *(*int32)(unsafe.Add(a, uint32(y)+28))
	uv = int32(*(*uint16)(unsafe.Add(a, uint32(uu))))
	bJ = uv
	goto E
f6:
	if cT == 0 {
		goto gg
	}
	if bI&64 != 0 {
		goto gh
	}
	gS = 28
gi:
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(y+gS))))
	bJ = ur
	goto E
f9:
	gR = 20
	goto ga
gg:
	us = *(*int32)(unsafe.Add(a, uint32(y)+28))
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(us))))
	bJ = ut
	goto E
gh:
	gS = 20
	goto gi
gc:
	uw = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gU = uw
	goto gf
gd:
	gT = 20
	goto ge
fO:
	gY = 0 - gX
	goto fP
fJ:
	uX = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[58])))
	if b9 == 0 {
		goto gj
	}
	uY = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, l0, hs)
	a = m.M
	J = uY
gk:
	ht = 245
	if J != 0 {
		goto gl
	}
	f = c
	g = d
	h = ht
	i = e
	j = b
	k = 0
	goto a
fK:
	uD = m.Env.PyObject_GetAttr(m, l0, g1)
	a = m.M
	aG = uD
	goto fL
fM:
	g2 = m.Env.PySequence_Contains(m, aG, b)
	a = m.M
	if !(0 <= g2) {
		s = aG
		t = 238
		u = 0
		goto d
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g3 {
		goto a5
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g4
	if g4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a5:
	uE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(uE)+72))
	if g2 != 1 {
		goto gm
	}
	uF = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[52])))
	if ca == 0 {
		goto gn
	}
	uG = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, l0, g5)
	a = m.M
	aH = uG
gp:
	if aH != 0 {
		goto gq
	}
	f = c
	g = d
	h = 239
	i = e
	j = b
	k = 0
	goto a
gm:
	uM = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[71])))
	if ca == 0 {
		goto gr
	}
	uN = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, l0, he)
	a = m.M
	aJ = uN
gs:
	if aJ != 0 {
		goto gt
	}
	f = c
	g = d
	h = 241
	i = e
	j = b
	k = 0
	goto a
gn:
	uH = m.Env.PyObject_GetAttr(m, l0, g5)
	a = m.M
	aH = uH
	goto gp
gq:
	aI = Fn4389(m, aH, b)
	a = m.M
	if aI == 0 {
		s = aH
		t = 239
		u = 0
		goto d
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g6 {
		goto a6
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g7
	if g7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a6:
	uI = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[52])))
	uJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(uJ)+76))
	if g9 == 0 {
		goto gu
	}
	uK = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, l0, g8, aI)
	a = m.M
	ha = uK
gv:
	hb = 0
	if hb <= ha {
		goto gw
	}
	o = hb
	p = aI
	q = 239
	goto b
gu:
	uL = m.Env.PyObject_SetAttr(m, l0, g8, aI)
	a = m.M
	ha = uL
	goto gv
gw:
	hc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hc {
		l = b
		goto c
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hd
	if hd != 0 {
		l = b
		goto c
	}
	cw = v
	cx = aI
	goto x
gr:
	uO = m.Env.PyObject_GetAttr(m, l0, he)
	a = m.M
	aJ = uO
	goto gs
gt:
	hf = 0
	hg = m.Env.PySequence_Contains(m, aJ, b)
	a = m.M
	if !(hf <= hg) {
		o = hf
		p = aJ
		q = 241
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hh {
		goto a7
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hi
	if hi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a7:
	if hg != 0 {
		goto F
	}
	uP = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[51])))
	uQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(uQ)+72))
	if hk == 0 {
		goto gx
	}
	uR = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, l0, hj)
	a = m.M
	aK = uR
gy:
	if aK != 0 {
		goto gz
	}
	f = c
	g = d
	h = 242
	i = e
	j = b
	k = 0
	goto a
F:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[49])))
	hp = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[61])))
	uU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(uU)+76))
	if hq == 0 {
		goto gA
	}
	uV = m.T0[hq].(func(*base.Module, int32, int32, int32) int32)(m, l0, hp, ho)
	a = m.M
	hr = uV
gB:
	if 0 <= hr {
		af = v
		goto e
	}
	f = c
	g = d
	h = 243
	i = e
	j = b
	k = 0
	goto a
gx:
	uS = m.Env.PyObject_GetAttr(m, l0, hj)
	a = m.M
	aK = uS
	goto gy
gz:
	uT = Fn4390(m, aK, b)
	a = m.M
	if uT == -1 {
		o = 0
		p = aK
		q = 242
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hl {
		goto F
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hm
	if hm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto F
gA:
	uW = m.Env.PyObject_SetAttr(m, l0, hp, ho)
	a = m.M
	hr = uW
	goto gB
gj:
	uZ = m.Env.PyObject_GetAttr(m, l0, hs)
	a = m.M
	J = uZ
	goto gk
gl:
	u0 = m.G23
	if J == u0 {
		goto a8
	}
	u1 = m.G24
	if J == u1 {
		goto a8
	}
	u2 = m.G5
	if J != u2 {
		goto gC
	}
a8:
	u3 = m.G23
	hw = base.B2i32(J == u3)
gD:
	hx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hx {
		goto a9
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hy
	if hy != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a9:
	if hw == 0 {
		goto ba
	}
	u4 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[67])))
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(u5)+72))
	if hA == 0 {
		goto gE
	}
	u6 = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, l0, hz)
	a = m.M
	aL = u6
gF:
	if aL != 0 {
		goto gG
	}
	f = c
	g = d
	h = ht
	i = e
	j = b
	k = 0
	goto a
bb:
	o = js
	p = jt
	q = 245
	goto b
gC:
	hu = 0
	hv = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if hv < hu {
		js = hu
		jt = J
		goto bb
	}
	hw = hv
	goto gD
ba:
	vc = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[58])))
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(vd)+72))
	if hK == 0 {
		goto gH
	}
	ve = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, l0, hJ)
	a = m.M
	K = ve
gI:
	hL = 247
	if K != 0 {
		goto gJ
	}
	f = c
	g = d
	h = hL
	i = e
	j = b
	k = 0
	goto a
gE:
	u7 = m.Env.PyObject_GetAttr(m, l0, hz)
	a = m.M
	aL = u7
	goto gF
gG:
	hB = 0
	hC = m.Env.PySequence_Contains(m, aL, b)
	a = m.M
	if hC < hB {
		js = hB
		jt = aL
		goto bb
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hD {
		goto bc
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hE
	if hE != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bc:
	if hC != 1 {
		goto ba
	}
	u8 = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[61])))
	u9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(u9)+76))
	if hG == 0 {
		goto gK
	}
	va = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, l0, hF, b)
	a = m.M
	hH = va
gL:
	hI = 0
	if hI <= hH {
		l = b
		goto c
	}
	f = c
	g = d
	h = 246
	i = e
	j = b
	k = hI
	goto a
gK:
	vb = m.Env.PyObject_SetAttr(m, l0, hF, b)
	a = m.M
	hH = vb
	goto gL
gH:
	vf = m.Env.PyObject_GetAttr(m, l0, hJ)
	a = m.M
	K = vf
	goto gI
gJ:
	vg = m.G23
	if K == vg {
		goto bd
	}
	vh = m.G24
	if K == vh {
		goto bd
	}
	vi = m.G5
	if K != vi {
		goto gM
	}
bd:
	vj = m.G23
	hO = base.B2i32(K == vj)
gN:
	hP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hP {
		goto be
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hQ
	if hQ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
be:
	if hO == 0 {
		goto bf
	}
	vk = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[68])))
	vl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(vl)+72))
	if hS == 0 {
		goto gO
	}
	vm = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, l0, hR)
	a = m.M
	aM = vm
gP:
	if aM != 0 {
		goto gQ
	}
	f = c
	g = d
	h = hL
	i = e
	j = b
	k = 0
	goto a
bg:
	o = jq
	p = jr
	q = 247
	goto b
gM:
	hM = 0
	hN = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if hN < hM {
		jq = hM
		jr = K
		goto bg
	}
	hO = hN
	goto gN
bf:
	vv = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[76])))
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(vw)+72))
	if h5 == 0 {
		goto gR
	}
	vx = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, l0, h4)
	a = m.M
	aN = vx
gS:
	if aN == 0 {
		goto bh
	}
	h6 = 0
	h7 = m.Env.PySequence_Contains(m, aN, b)
	a = m.M
	if h7 < h6 {
		jo = h6
		jp = aN
		goto bi
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h8 {
		goto bj
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = h9
	if h9 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bj:
	if h7 == 1 {
		goto Z
	}
	vz = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[67])))
	vA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(vA)+72))
	if ib == 0 {
		goto gT
	}
	vB = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, l0, ia)
	a = m.M
	aO = vB
gU:
	if aO == 0 {
		goto bh
	}
	ic = 0
	id = m.Env.PySequence_Contains(m, aO, b)
	a = m.M
	if id < ic {
		jo = ic
		jp = aO
		goto bi
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ie {
		goto bk
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ig
	if ig != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bk:
	if id == 1 {
		goto Z
	}
	vD = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[77])))
	vE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(vE)+72))
	if ii == 0 {
		goto gV
	}
	vF = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, l0, ih)
	a = m.M
	L = vF
gW:
	if L != 0 {
		goto gX
	}
	f = c
	g = d
	h = 251
	i = e
	j = b
	k = 0
	goto a
gO:
	vn = m.Env.PyObject_GetAttr(m, l0, hR)
	a = m.M
	aM = vn
	goto gP
gQ:
	hT = 0
	hU = m.Env.PySequence_Contains(m, aM, b)
	a = m.M
	if hU < hT {
		jq = hT
		jr = aM
		goto bg
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hV {
		goto bl
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hW
	if hW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bl:
	if hU != 1 {
		goto bf
	}
	vo = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[69])))
	hX = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hX {
		cV = cU
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hX + 1
	vp = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[69])))
	cV = vq
gY:
	hY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hY {
		goto bm
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hZ
	if hZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bm:
	vr = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[61])))
	vs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(vs)+76))
	if h1 == 0 {
		goto gZ
	}
	vt = m.T0[h1].(func(*base.Module, int32, int32, int32) int32)(m, l0, h0, b)
	a = m.M
	h2 = vt
g0:
	h3 = 0
	if h3 <= h2 {
		d = cV
		l = b
		goto c
	}
	f = c
	g = cV
	h = 249
	i = e
	j = b
	k = h3
	goto a
gZ:
	vu = m.Env.PyObject_SetAttr(m, l0, h0, b)
	a = m.M
	h2 = vu
	goto g0
gR:
	vy = m.Env.PyObject_GetAttr(m, l0, h4)
	a = m.M
	aN = vy
	goto gS
bh:
	f = c
	g = d
	h = 250
	i = e
	j = b
	k = 0
	goto a
bi:
	o = jo
	p = jp
	q = 250
	goto b
bn:
	vX = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[50])))
	vY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if iF == 0 {
		goto g1
	}
	vZ = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, l0, iE)
	a = m.M
	N = vZ
g2:
	if N != 0 {
		goto g3
	}
	f = c
	g = d
	h = 255
	i = e
	j = b
	k = 0
	goto a
Z:
	vP = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[52])))
	vQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(vQ)+72))
	if iv == 0 {
		goto g4
	}
	vR = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, l0, iu)
	a = m.M
	aQ = vR
g5:
	if aQ != 0 {
		goto g6
	}
	f = c
	g = d
	h = 253
	i = e
	j = b
	k = 0
	goto a
gT:
	vC = m.Env.PyObject_GetAttr(m, l0, ia)
	a = m.M
	aO = vC
	goto gU
gV:
	vG = m.Env.PyObject_GetAttr(m, l0, ih)
	a = m.M
	L = vG
	goto gW
gX:
	vH = m.G23
	if L == vH {
		goto bo
	}
	vI = m.G24
	if L == vI {
		goto bo
	}
	vJ = m.G5
	if L != vJ {
		goto g7
	}
bo:
	vK = m.G23
	il = base.B2i32(L == vK)
g8:
	im = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < im {
		goto bp
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = in
	if in != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bp:
	if il == 0 {
		goto bn
	}
	vL = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[50])))
	vM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(vM)+72))
	if ip == 0 {
		goto g9
	}
	vN = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, l0, io)
	a = m.M
	aP = vN
ha:
	if aP != 0 {
		goto hb
	}
	f = c
	g = d
	h = 252
	i = e
	j = b
	k = 0
	goto a
g7:
	ij = 0
	ik = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if ij <= ik {
		il = ik
		goto g8
	}
	o = ij
	p = L
	q = 251
	goto b
g9:
	vO = m.Env.PyObject_GetAttr(m, l0, io)
	a = m.M
	aP = vO
	goto ha
hb:
	iq = 0
	ir = m.Env.PySequence_Contains(m, aP, b)
	a = m.M
	if !(iq <= ir) {
		o = iq
		p = aP
		q = 252
		goto b
	}
	is = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < is {
		goto bq
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = it
	if it != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bq:
	if ir != 0 {
		goto bn
	}
	goto Z
g4:
	vS = m.Env.PyObject_GetAttr(m, l0, iu)
	a = m.M
	aQ = vS
	goto g5
g6:
	aR = Fn4389(m, aQ, b)
	a = m.M
	if aR == 0 {
		o = 0
		p = aQ
		q = 253
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iw {
		goto br
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ix
	if ix != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
br:
	vT = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[52])))
	vU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(vU)+76))
	if iz == 0 {
		goto hc
	}
	vV = m.T0[iz].(func(*base.Module, int32, int32, int32) int32)(m, l0, iy, aR)
	a = m.M
	iA = vV
hd:
	iB = 0
	if iB <= iA {
		goto he
	}
	s = aR
	t = 253
	u = iB
	goto d
hc:
	vW = m.Env.PyObject_SetAttr(m, l0, iy, aR)
	a = m.M
	iA = vW
	goto hd
he:
	iC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iC {
		l = b
		goto c
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iD
	if iD != 0 {
		l = b
		goto c
	}
	cw = v
	cx = aR
	goto x
g1:
	v0 = m.Env.PyObject_GetAttr(m, l0, iE)
	a = m.M
	N = v0
	goto g2
g3:
	v1 = m.G23
	if N == v1 {
		goto bs
	}
	v2 = m.G24
	if N == v2 {
		goto bs
	}
	v3 = m.G5
	if N != v3 {
		goto hf
	}
bs:
	v4 = m.G23
	iH = base.B2i32(N == v4)
hg:
	iI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iI {
		goto bt
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iJ
	if iJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bt:
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(v5)+72))
	if iH == 0 {
		goto hh
	}
	v6 = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[51])))
	if cb == 0 {
		goto hi
	}
	v7 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, l0, iK)
	a = m.M
	aS = v7
hj:
	if aS != 0 {
		goto hk
	}
	f = c
	g = d
	h = 256
	i = e
	j = b
	k = 0
	goto a
hf:
	iG = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if 0 <= iG {
		iH = iG
		goto hg
	}
	ax = N
	ay = 255
	goto g
r:
	wf = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[54])))
	wg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(wg)+72))
	if iY == 0 {
		goto hl
	}
	wh = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, l0, iX)
	a = m.M
	aT = wh
hm:
	if aT != 0 {
		goto hn
	}
	f = c
	g = d
	h = 259
	i = e
	j = b
	k = 0
	goto a
bu:
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	goto r
hh:
	wa = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[78])))
	if cb == 0 {
		goto ho
	}
	wb = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, l0, iN)
	a = m.M
	O = wb
hp:
	iO = 258
	if O != 0 {
		goto hq
	}
	f = c
	g = d
	h = iO
	i = e
	j = b
	k = 0
	goto a
hi:
	v8 = m.Env.PyObject_GetAttr(m, l0, iK)
	a = m.M
	aS = v8
	goto hj
hk:
	v9 = Fn4390(m, aS, b)
	a = m.M
	if v9 == -1 {
		s = aS
		t = 256
		u = 0
		goto d
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iL {
		goto r
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iM
	if iM == 0 {
		iW = aS
		goto bu
	}
	goto r
ho:
	wc = m.Env.PyObject_GetAttr(m, l0, iN)
	a = m.M
	O = wc
	goto hp
hq:
	iP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iP {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = iP + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	cc = m.Env.PyObject_VectorcallMethod(m, we, c+8, int32(-2147483646), int32(0))
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iQ {
		goto aa
	}
	cW = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cW
	if cW != 0 {
		iS = cW
		goto hs
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iR {
		goto aa
	}
	iS = iR
hs:
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iT
	if iT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	if cc == 0 {
		f = c
		g = d
		h = iO
		i = e
		j = b
		k = 0
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iU {
		goto r
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iV
	if iV != 0 {
		goto r
	}
	iW = cc
	goto bu
hl:
	wi = m.Env.PyObject_GetAttr(m, l0, iX)
	a = m.M
	aT = wi
	goto hm
hn:
	wj = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[73])))
	iZ = Fn4364(m, aT, wk)
	a = m.M
	if !(0 <= iZ) {
		s = aT
		t = 259
		u = 0
		goto d
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < i0 {
		goto bv
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = i1
	if i1 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bv:
	if iZ == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	i2 = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = wl
	wm = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[65])))
	cd = Fn4270(m, wm, bZ, -2147483647)
	a = m.M
	if cd != 0 {
		goto ht
	}
	f = c
	g = d
	h = 260
	i = e
	j = b
	k = 0
	goto a
G:
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[49])))
	i7 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[61])))
	wn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(wn)+76))
	if i8 == 0 {
		goto hu
	}
	wo = m.T0[i8].(func(*base.Module, int32, int32, int32) int32)(m, l0, i7, i6)
	a = m.M
	i9 = wo
hv:
	if 0 <= i9 {
		goto hw
	}
	f = c
	g = d
	h = 261
	i = e
	j = b
	k = 0
	goto a
ht:
	i3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < i3 {
		goto G
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i4
	if i4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto G
hu:
	wp = m.Env.PyObject_SetAttr(m, l0, i7, i6)
	a = m.M
	i9 = wp
	goto hv
hw:
	wq = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[52])))
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(wr)+72))
	if jb == 0 {
		goto hx
	}
	ws = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, l0, ja)
	a = m.M
	P = ws
hy:
	jc = 262
	if P != 0 {
		goto hz
	}
	f = c
	g = d
	h = jc
	i = e
	j = b
	k = 0
	goto a
hx:
	wt = m.Env.PyObject_GetAttr(m, l0, ja)
	a = m.M
	P = wt
	goto hy
hz:
	wu = m.G23
	if P == wu {
		goto bw
	}
	wv = m.G24
	if P == wv {
		goto bw
	}
	ww = m.G5
	if P != ww {
		goto hA
	}
bw:
	wx = m.G23
	je = base.B2i32(P == wx)
hB:
	jf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jf {
		goto bx
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jg
	if jg != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bx:
	if je != 0 {
		af = v
		goto e
	}
	wy = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[58])))
	wz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(wz)+72))
	if ji == 0 {
		goto hC
	}
	wA = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, l0, jh)
	a = m.M
	Q = wA
hD:
	if Q != 0 {
		goto hE
	}
	f = c
	g = d
	h = jc
	i = e
	j = b
	k = 0
	goto a
by:
	ax = jn
	ay = 262
	goto g
hA:
	jd = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if jd < 0 {
		jn = P
		goto by
	}
	je = jd
	goto hB
hC:
	wB = m.Env.PyObject_GetAttr(m, l0, jh)
	a = m.M
	Q = wB
	goto hD
hE:
	wC = m.G23
	if Q == wC {
		goto bz
	}
	wD = m.G24
	if Q == wD {
		goto bz
	}
	wE = m.G5
	if Q != wE {
		goto hF
	}
bz:
	wF = m.G23
	jk = base.B2i32(Q == wF)
hG:
	jl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jl {
		goto bA
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jm
	if jm != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bA:
	if jk == 0 {
		l = b
		goto c
	}
	goto n
hF:
	jj = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if jj < 0 {
		jn = Q
		goto by
	}
	jk = jj
	goto hG
fG:
	wJ = m.Env.PyObject_SetAttr(m, l0, jw, ar)
	a = m.M
	jy = wJ
	goto fH
fI:
	jz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jz {
		goto bB
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jA
	if jA != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bB:
	wK = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[58])))
	wL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(wL)+72))
	if jC == 0 {
		goto hH
	}
	wM = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, l0, jB)
	a = m.M
	R = wM
hI:
	if R != 0 {
		goto hJ
	}
	f = c
	g = d
	h = 231
	i = e
	j = b
	k = 0
	goto a
hH:
	wN = m.Env.PyObject_GetAttr(m, l0, jB)
	a = m.M
	R = wN
	goto hI
hJ:
	wO = m.G23
	if R == wO {
		goto bC
	}
	wP = m.G24
	if R == wP {
		goto bC
	}
	wQ = m.G5
	if R != wQ {
		goto hK
	}
bC:
	wR = m.G23
	jE = base.B2i32(R == wR)
hL:
	jF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jF {
		goto bD
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jG
	if jG != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bD:
	if jE == 0 {
		l = b
		goto c
	}
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[49])))
	jJ = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[61])))
	wS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(wS)+76))
	if jK == 0 {
		goto hM
	}
	wT = m.T0[jK].(func(*base.Module, int32, int32, int32) int32)(m, l0, jJ, jI)
	a = m.M
	jL = wT
hN:
	if 0 <= jL {
		goto hO
	}
	f = c
	g = d
	h = 232
	i = e
	j = b
	k = 0
	goto a
hK:
	jD = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if 0 <= jD {
		jE = jD
		goto hL
	}
	ax = R
	ay = 231
	goto g
hM:
	wU = m.Env.PyObject_SetAttr(m, l0, jJ, jI)
	a = m.M
	jL = wU
	goto hN
hO:
	wV = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[52])))
	wW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(wW)+72))
	if jN == 0 {
		goto hP
	}
	wX = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, l0, jM)
	a = m.M
	S = wX
hQ:
	jO = 233
	if S != 0 {
		goto hR
	}
	f = c
	g = d
	h = jO
	i = e
	j = b
	k = 0
	goto a
hP:
	wY = m.Env.PyObject_GetAttr(m, l0, jM)
	a = m.M
	S = wY
	goto hQ
hR:
	wZ = m.G23
	if S == wZ {
		goto bE
	}
	w0 = m.G24
	if S == w0 {
		goto bE
	}
	w1 = m.G5
	if S != w1 {
		goto hS
	}
bE:
	w2 = m.G23
	jQ = base.B2i32(S == w2)
hT:
	jR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jR {
		goto bF
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jS
	if jS != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bF:
	if jQ != 0 {
		af = v
		goto e
	}
	w3 = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[58])))
	w4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(w4)+72))
	if jU == 0 {
		goto hU
	}
	w5 = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, l0, jT)
	a = m.M
	T = w5
hV:
	if T != 0 {
		goto hW
	}
	f = c
	g = d
	h = jO
	i = e
	j = b
	k = 0
	goto a
bG:
	ax = jZ
	ay = 233
	goto g
hS:
	jP = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if jP < 0 {
		jZ = S
		goto bG
	}
	jQ = jP
	goto hT
hU:
	w6 = m.Env.PyObject_GetAttr(m, l0, jT)
	a = m.M
	T = w6
	goto hV
hW:
	w7 = m.G23
	if T == w7 {
		goto bH
	}
	w8 = m.G24
	if T == w8 {
		goto bH
	}
	w9 = m.G5
	if T != w9 {
		goto hX
	}
bH:
	xa = m.G23
	jW = base.B2i32(T == xa)
hY:
	jX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jX {
		goto bI
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jY
	if jY != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bI:
	if jW == 0 {
		l = b
		goto c
	}
	goto n
hX:
	jV = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if jV < 0 {
		jZ = T
		goto bG
	}
	jW = jV
	goto hY
fo:
	xe = m.Env.PyObject_GetAttr(m, l0, j3)
	a = m.M
	U = xe
	goto fp
fq:
	xf = m.G23
	if U == xf {
		goto bJ
	}
	xg = m.G24
	if U == xg {
		goto bJ
	}
	xh = m.G5
	if U != xh {
		goto hZ
	}
bJ:
	xi = m.G23
	j7 = base.B2i32(U == xi)
h0:
	j8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j8 {
		goto bK
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = j9
	if j9 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bK:
	if j7 == 0 {
		l = b
		goto c
	}
	goto n
hZ:
	j5 = 0
	j6 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if j6 < j5 {
		ka = j5
		kb = U
		goto aW
	}
	j7 = j6
	goto h0
eD:
	xv = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[67])))
	if ce == 0 {
		goto h1
	}
	xw = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, l0, kq)
	a = m.M
	aV = xw
h2:
	if aV != 0 {
		goto h3
	}
	f = c
	g = d
	h = 211
	i = e
	j = b
	k = 0
	goto a
eE:
	xm = m.Env.PyObject_GetAttr(m, l0, kd)
	a = m.M
	aU = xm
	goto eF
eG:
	ke = 0
	xn = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[73])))
	kf = Fn4364(m, aU, xo)
	a = m.M
	if !(ke <= kf) {
		s = aU
		t = 205
		u = ke
		goto d
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kg {
		goto bL
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kh
	if kh != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bL:
	if kf == 0 {
		goto H
	}
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ki
	kj = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = xp
	xq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[65])))
	cf = Fn4270(m, xq, c+12, -2147483647)
	a = m.M
	if cf != 0 {
		goto h4
	}
	f = c
	g = d
	h = 206
	i = e
	j = b
	k = ki
	goto a
H:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cX
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = xs
	km = 208
	xt = m.G35
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	bK = Fn4270(m, xu, c+12, -2147483647)
	a = m.M
	if bK == cX {
		f = c
		g = d
		h = km
		i = e
		j = b
		k = cX
		goto a
	}
	cY = 0
	Fn4314(m, bK, cY, cY)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kn {
		f = c
		g = d
		h = km
		i = e
		j = b
		k = cY
		goto a
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ko
	kp = 208
	cZ = 0
	if ko == cZ {
		bU = bK
		bV = kp
		bW = b
		bX = cZ
		goto m
	}
	f = c
	g = d
	h = kp
	i = e
	j = b
	k = cZ
	goto a
h4:
	kk = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < kk {
		goto H
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kl
	if kl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	goto H
h1:
	xx = m.Env.PyObject_GetAttr(m, l0, kq)
	a = m.M
	aV = xx
	goto h2
h3:
	kr = 0
	ks = m.Env.PySequence_Contains(m, aV, d)
	a = m.M
	if !(kr <= ks) {
		s = aV
		t = 211
		u = kr
		goto d
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kt {
		goto bM
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ku
	if ku != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bM:
	if ks != 1 {
		goto k
	}
	xy = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[61])))
	xz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(xz)+72))
	if kw == 0 {
		goto h5
	}
	xA = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, l0, kv)
	a = m.M
	aW = xA
h6:
	if aW != 0 {
		goto h7
	}
	f = c
	g = d
	h = 212
	i = e
	j = b
	k = 0
	goto a
bN:
	k3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if k3 <= 1073741823 {
		goto h8
	}
	f = c
	g = d
	h = ch
	i = e
	j = b
	k = 0
	goto a
k:
	xO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[52])))
	xP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(xP)+72))
	if kQ == 0 {
		goto h9
	}
	xQ = m.T0[kQ].(func(*base.Module, int32, int32) int32)(m, l0, kP)
	a = m.M
	aZ = xQ
ia:
	if aZ != 0 {
		goto ib
	}
	f = c
	g = d
	h = 214
	i = e
	j = b
	k = 0
	goto a
h5:
	xB = m.Env.PyObject_GetAttr(m, l0, kv)
	a = m.M
	aW = xB
	goto h6
h7:
	kx = 0
	ky = Fn4375(m, b, aW)
	a = m.M
	if !(kx <= ky) {
		s = aW
		t = 212
		u = kx
		goto d
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kz {
		goto bO
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kA
	if kA != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bO:
	if ky == 0 {
		goto k
	}
	c0 = 0
	kB = Fn4375(m, b, d)
	a = m.M
	if !(c0 <= kB) {
		f = c
		g = d
		h = 212
		i = e
		j = b
		k = c0
		goto a
	}
	if kB == 0 {
		goto k
	}
	xC = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[52])))
	xD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(xD)+72))
	if kD == 0 {
		goto ic
	}
	xE = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, l0, kC)
	a = m.M
	as = xE
id:
	if as != 0 {
		goto ie
	}
	f = c
	g = d
	h = 213
	i = e
	j = b
	k = c0
	goto a
ic:
	xF = m.Env.PyObject_GetAttr(m, l0, kC)
	a = m.M
	as = xF
	goto id
ie:
	xG = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[61])))
	xH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(xH)+72))
	if kF == 0 {
		goto ig
	}
	xI = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, l0, kE)
	a = m.M
	aX = xI
ih:
	if aX != 0 {
		goto ii
	}
	s = as
	t = 213
	u = 0
	goto d
ig:
	xJ = m.Env.PyObject_GetAttr(m, l0, kE)
	a = m.M
	aX = xJ
	goto ih
ii:
	aY = Fn4389(m, as, aX)
	a = m.M
	if aY == 0 {
		bo = as
		bp = 0
		aw = aX
		bq = 213
		goto i
	}
	kG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kG {
		goto bP
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kH
	if kH != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bP:
	kI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kI {
		goto bQ
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kJ
	if kJ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bQ:
	xK = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[52])))
	xL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(xL)+76))
	if kL == 0 {
		goto ij
	}
	xM = m.T0[kL].(func(*base.Module, int32, int32, int32) int32)(m, l0, kK, aY)
	a = m.M
	kM = xM
ik:
	if 0 <= kM {
		goto il
	}
	cg = aY
	ch = 213
	goto bN
ij:
	xN = m.Env.PyObject_SetAttr(m, l0, kK, aY)
	a = m.M
	kM = xN
	goto ik
il:
	kN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kN {
		goto k
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kO
	if kO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto k
h9:
	xR = m.Env.PyObject_GetAttr(m, l0, kP)
	a = m.M
	aZ = xR
	goto ia
ib:
	a0 = Fn4389(m, aZ, b)
	a = m.M
	if a0 == 0 {
		cg = aZ
		ch = 214
		goto bN
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kR {
		goto bR
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kS
	if kS != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bR:
	xS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[52])))
	xT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(xT)+76))
	if kU == 0 {
		goto im
	}
	xU = m.T0[kU].(func(*base.Module, int32, int32, int32) int32)(m, l0, kT, a0)
	a = m.M
	kV = xU
in:
	kW = 0
	if kW <= kV {
		goto io
	}
	o = kW
	p = a0
	q = 214
	goto b
im:
	xV = m.Env.PyObject_SetAttr(m, l0, kT, a0)
	a = m.M
	kV = xV
	goto in
io:
	kX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kX {
		goto bS
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kY
	if kY != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bS:
	xW = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[61])))
	xX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(xX)+76))
	if k0 == 0 {
		goto ip
	}
	xY = m.T0[k0].(func(*base.Module, int32, int32, int32) int32)(m, l0, kZ, d)
	a = m.M
	k1 = xY
iq:
	k2 = 0
	if k2 <= k1 {
		l = b
		goto c
	}
	f = c
	g = d
	h = 215
	i = e
	j = b
	k = k2
	goto a
ip:
	xZ = m.Env.PyObject_SetAttr(m, l0, kZ, d)
	a = m.M
	k1 = xZ
	goto iq
h8:
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = k4
	k5 = 0
	if k4 != 0 {
		f = c
		g = d
		h = ch
		i = e
		j = b
		k = k5
		goto a
	}
	bU = cg
	bV = ch
	bW = b
	bX = k5
	goto m
er:
	yc = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[61])))
	if ci == 0 {
		goto ir
	}
	yd = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, l0, lk)
	a = m.M
	a2 = yd
is:
	if a2 != 0 {
		goto it
	}
	f = c
	g = d
	h = 190
	i = e
	j = b
	k = 0
	goto a
es:
	x3 = m.Env.PyObject_GetAttr(m, l0, k7)
	a = m.M
	a1 = x3
	goto et
eu:
	k8 = 0
	x4 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[73])))
	k9 = Fn4364(m, a1, x5)
	a = m.M
	if !(k8 <= k9) {
		s = a1
		t = 186
		u = k8
		goto d
	}
	la = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < la {
		goto bT
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lb
	if lb != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bT:
	if k9 == 0 {
		goto I
	}
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lc
	ld = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x6
	x7 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[65])))
	cj = Fn4270(m, x7, c+12, -2147483647)
	a = m.M
	if cj != 0 {
		goto iu
	}
	f = c
	g = d
	h = 187
	i = e
	j = b
	k = lc
	goto a
I:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c1
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x9
	lg = 189
	ya = m.G35
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	bL = Fn4270(m, yb, c+12, -2147483647)
	a = m.M
	if bL == c1 {
		f = c
		g = d
		h = lg
		i = e
		j = b
		k = c1
		goto a
	}
	c2 = 0
	Fn4314(m, bL, c2, c2)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lh {
		f = c
		g = d
		h = lg
		i = e
		j = b
		k = c2
		goto a
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = li
	lj = 189
	c3 = 0
	if li == c3 {
		bU = bL
		bV = lj
		bW = b
		bX = c3
		goto m
	}
	f = c
	g = d
	h = lj
	i = e
	j = b
	k = c3
	goto a
iu:
	le = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < le {
		goto I
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lf
	if lf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	goto I
ir:
	ye = m.Env.PyObject_GetAttr(m, l0, lk)
	a = m.M
	a2 = ye
	goto is
it:
	ll = Fn4374(m, b, a2)
	a = m.M
	if !(0 <= ll) {
		s = a2
		t = 190
		u = 0
		goto d
	}
	lm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lm {
		goto bU
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ln
	if ln != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bU:
	yf = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[58])))
	yg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(yg)+72))
	if ll == 0 {
		goto iv
	}
	if cl == 0 {
		goto iw
	}
	yh = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, l0, ck)
	a = m.M
	V = yh
ix:
	if V != 0 {
		goto iy
	}
	f = c
	g = d
	h = 191
	i = e
	j = b
	k = 0
	goto a
bV:
	l9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l9 {
		goto bW
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ma
	if ma != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bW:
	if l8 != 0 {
		goto iz
	}
	yV = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[52])))
	yW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(yW)+72))
	if mc == 0 {
		goto iA
	}
	yX = m.T0[mc].(func(*base.Module, int32, int32) int32)(m, l0, mb)
	a = m.M
	a7 = yX
iB:
	if a7 != 0 {
		goto iC
	}
	f = c
	g = d
	h = 192
	i = e
	j = b
	k = 0
	goto a
iv:
	if cl == 0 {
		goto iD
	}
	yn = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, l0, ck)
	a = m.M
	W = yn
iE:
	lp = 197
	cm = 0
	if W == cm {
		f = c
		g = d
		h = lp
		i = e
		j = b
		k = cm
		goto a
	}
	yp = m.G23
	if W == yp {
		goto bX
	}
	yq = m.G24
	if W == yq {
		goto bX
	}
	yr = m.G5
	if W != yr {
		goto iF
	}
bX:
	ys = m.G23
	ls = base.B2i32(W == ys)
iG:
	lt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lt {
		goto bY
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lu
	if lu != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bY:
	if ls == 0 {
		goto ab
	}
	yt = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[68])))
	yu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(yu)+72))
	if lw == 0 {
		goto iH
	}
	yv = m.T0[lw].(func(*base.Module, int32, int32) int32)(m, l0, lv)
	a = m.M
	a3 = yv
iI:
	if a3 == 0 {
		f = c
		g = d
		h = lp
		i = e
		j = b
		k = cm
		goto a
	}
	lx = 0
	ly = m.Env.PySequence_Contains(m, a3, b)
	a = m.M
	if ly < lx {
		l6 = lx
		l7 = a3
		goto bZ
	}
	lz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lz {
		goto b0
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lA
	if lA != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
b0:
	if ly != 1 {
		goto ab
	}
	yx = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[61])))
	yy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(yy)+72))
	if lC == 0 {
		goto iJ
	}
	yz = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, l0, lB)
	a = m.M
	at = yz
iK:
	if at != 0 {
		goto iL
	}
	f = c
	g = d
	h = 197
	i = e
	j = b
	k = 0
	goto a
iw:
	yi = m.Env.PyObject_GetAttr(m, l0, ck)
	a = m.M
	V = yi
	goto ix
iy:
	yj = m.G23
	if V == yj {
		goto b1
	}
	yk = m.G24
	if V == yk {
		goto b1
	}
	yl = m.G5
	if V != yl {
		goto iM
	}
b1:
	ym = m.G23
	l8 = base.B2i32(V == ym)
	goto bV
iM:
	lo = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if 0 <= lo {
		l8 = lo
		goto bV
	}
	ax = V
	ay = 191
	goto g
iD:
	yo = m.Env.PyObject_GetAttr(m, l0, ck)
	a = m.M
	W = yo
	goto iE
bZ:
	o = l6
	p = l7
	q = 197
	goto b
iF:
	lq = 0
	lr = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if lr < lq {
		l6 = lq
		l7 = W
		goto bZ
	}
	ls = lr
	goto iG
ab:
	yN = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[52])))
	yO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(yO)+72))
	if lV == 0 {
		goto iN
	}
	yP = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, l0, lU)
	a = m.M
	a5 = yP
iO:
	if a5 != 0 {
		goto iP
	}
	f = c
	g = d
	h = 202
	i = e
	j = b
	k = cm
	goto a
iH:
	yw = m.Env.PyObject_GetAttr(m, l0, lv)
	a = m.M
	a3 = yw
	goto iI
iJ:
	yA = m.Env.PyObject_GetAttr(m, l0, lB)
	a = m.M
	at = yA
	goto iK
iL:
	yB = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[85])))
	yC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(yC)+72))
	if lE == 0 {
		goto iQ
	}
	yD = m.T0[lE].(func(*base.Module, int32, int32) int32)(m, l0, lD)
	a = m.M
	a4 = yD
iR:
	lF = 198
	if a4 == 0 {
		c4 = at
		c5 = lF
		goto U
	}
	lG = 0
	lH = m.Env.PySequence_Contains(m, a4, at)
	a = m.M
	if lH < lG {
		bo = a4
		bp = lG
		aw = at
		bq = lF
		goto i
	}
	lI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lI {
		goto b2
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lJ
	if lJ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
b2:
	lK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lK {
		goto b3
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lL
	if lL != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b3:
	if lH != 1 {
		goto ab
	}
	yF = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[61])))
	yG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(yG)+72))
	if lN == 0 {
		goto iS
	}
	yH = m.T0[lN].(func(*base.Module, int32, int32) int32)(m, l0, lM)
	a = m.M
	cn = yH
iT:
	if cn != 0 {
		goto iU
	}
	f = c
	g = d
	h = 199
	i = e
	j = b
	k = 0
	goto a
iQ:
	yE = m.Env.PyObject_GetAttr(m, l0, lD)
	a = m.M
	a4 = yE
	goto iR
iS:
	yI = m.Env.PyObject_GetAttr(m, l0, lM)
	a = m.M
	cn = yI
	goto iT
iU:
	lO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lO {
		goto b4
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lP
	if lP != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b4:
	yJ = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[61])))
	yK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(yK)+76))
	if lR == 0 {
		goto iV
	}
	yL = m.T0[lR].(func(*base.Module, int32, int32, int32) int32)(m, l0, lQ, b)
	a = m.M
	lS = yL
iW:
	lT = 0
	if lT <= lS {
		d = cn
		l = b
		v = 1
		goto c
	}
	f = c
	g = cn
	h = 200
	i = e
	j = b
	k = lT
	goto a
iV:
	yM = m.Env.PyObject_SetAttr(m, l0, lQ, b)
	a = m.M
	lS = yM
	goto iW
iN:
	yQ = m.Env.PyObject_GetAttr(m, l0, lU)
	a = m.M
	a5 = yQ
	goto iO
iP:
	a6 = Fn4389(m, a5, b)
	a = m.M
	if a6 == 0 {
		s = a5
		t = 202
		u = 0
		goto d
	}
	lW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lW {
		goto b5
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lX
	if lX != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
b5:
	yR = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[52])))
	yS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(yS)+76))
	if lZ == 0 {
		goto iX
	}
	yT = m.T0[lZ].(func(*base.Module, int32, int32, int32) int32)(m, l0, lY, a6)
	a = m.M
	l1 = yT
iY:
	l2 = 0
	if l2 <= l1 {
		goto iZ
	}
	o = l2
	p = a6
	q = 202
	goto b
iX:
	yU = m.Env.PyObject_SetAttr(m, l0, lY, a6)
	a = m.M
	l1 = yU
	goto iY
iZ:
	l3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < l3 {
		l = b
		v = 1
		goto c
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = l4
	l5 = 1
	if l4 != 0 {
		l = b
		v = l5
		goto c
	}
	cw = l5
	cx = a6
	goto x
iz:
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[69])))
	ms = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[61])))
	y6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(y6)+76))
	if mt == 0 {
		goto i0
	}
	y7 = m.T0[mt].(func(*base.Module, int32, int32, int32) int32)(m, l0, ms, mr)
	a = m.M
	mu = y7
i1:
	mv = 0
	if mv <= mu {
		l = b
		v = 1
		goto c
	}
	f = c
	g = d
	h = 196
	i = e
	j = b
	k = mv
	goto a
iA:
	yY = m.Env.PyObject_GetAttr(m, l0, mb)
	a = m.M
	a7 = yY
	goto iB
iC:
	a8 = Fn4389(m, a7, b)
	a = m.M
	if a8 == 0 {
		s = a7
		t = 192
		u = 0
		goto d
	}
	md = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < md {
		goto b6
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = me
	if me != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
b6:
	yZ = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[52])))
	y0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(y0)+76))
	if mg == 0 {
		goto i2
	}
	y1 = m.T0[mg].(func(*base.Module, int32, int32, int32) int32)(m, l0, mf, a8)
	a = m.M
	mh = y1
i3:
	mi = 0
	if mi <= mh {
		goto i4
	}
	o = mi
	p = a8
	q = 192
	goto b
i2:
	y2 = m.Env.PyObject_SetAttr(m, l0, mf, a8)
	a = m.M
	mh = y2
	goto i3
i4:
	mj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < mj {
		goto b7
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = mk
	if mk != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b7:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[49])))
	mn = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[61])))
	y3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(y3)+76))
	if mo == 0 {
		goto i5
	}
	y4 = m.T0[mo].(func(*base.Module, int32, int32, int32) int32)(m, l0, mn, mm)
	a = m.M
	mp = y4
i6:
	if 0 <= mp {
		af = 1
		goto e
	}
	f = c
	g = d
	h = 193
	i = e
	j = b
	k = 0
	goto a
i5:
	y5 = m.Env.PyObject_SetAttr(m, l0, mn, mm)
	a = m.M
	mp = y5
	goto i6
i0:
	y8 = m.Env.PyObject_SetAttr(m, l0, ms, mr)
	a = m.M
	mu = y8
	goto i1
d9:
	ze = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[71])))
	mC = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if mC == 0 {
		goto i7
	}
	zf = m.T0[mC].(func(*base.Module, int32, int32) int32)(m, l0, mB)
	a = m.M
	a9 = zf
i8:
	if a9 != 0 {
		goto i9
	}
	f = c
	g = d
	h = 151
	i = e
	j = b
	k = bA
	goto a
ea:
	zc = m.G5
	zd = m.Env.PyObject_SetAttr(m, l0, my, zc)
	a = m.M
	mA = zd
	goto eb
i7:
	zg = m.Env.PyObject_GetAttr(m, l0, mB)
	a = m.M
	a9 = zg
	goto i8
i9:
	mD = m.Env.PySequence_Contains(m, a9, b)
	a = m.M
	if !(0 <= mD) {
		s = a9
		t = 151
		u = 0
		goto d
	}
	mE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mE {
		goto b8
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = mF
	if mF != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b8:
	zh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	co = *(*int32)(unsafe.Add(a, uint32(zh)+72))
	if mD != 1 {
		goto ja
	}
	zi = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[54])))
	if co == 0 {
		goto jb
	}
	zj = m.T0[co].(func(*base.Module, int32, int32) int32)(m, l0, mG)
	a = m.M
	ba = zj
jc:
	if ba != 0 {
		goto jd
	}
	f = c
	g = d
	h = 152
	i = e
	j = b
	k = 0
	goto a
ja:
	zx = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[72])))
	if co == 0 {
		goto je
	}
	zy = m.T0[co].(func(*base.Module, int32, int32) int32)(m, l0, mR)
	a = m.M
	bb = zy
jf:
	if bb != 0 {
		goto jg
	}
	f = c
	g = d
	h = 158
	i = e
	j = b
	k = 0
	goto a
jb:
	zk = m.Env.PyObject_GetAttr(m, l0, mG)
	a = m.M
	ba = zk
	goto jc
jd:
	zl = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[73])))
	mH = Fn4364(m, ba, zm)
	a = m.M
	if !(0 <= mH) {
		s = ba
		t = 152
		u = 0
		goto d
	}
	mI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mI {
		goto b9
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mJ
	if mJ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
b9:
	if mH == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	mK = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = zn
	zo = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[65])))
	cp = Fn4270(m, zo, bZ, -2147483647)
	a = m.M
	if cp != 0 {
		goto jh
	}
	f = c
	g = d
	h = 153
	i = e
	j = b
	k = 0
	goto a
J:
	zp = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[52])))
	zq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(zq)+72))
	if mO == 0 {
		goto ji
	}
	zr = m.T0[mO].(func(*base.Module, int32, int32) int32)(m, l0, mN)
	a = m.M
	X = zr
jj:
	mP = 154
	if X != 0 {
		goto jk
	}
	f = c
	g = d
	h = mP
	i = e
	j = b
	k = 0
	goto a
jh:
	mL = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mL {
		goto J
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = mM
	if mM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto J
ji:
	zs = m.Env.PyObject_GetAttr(m, l0, mN)
	a = m.M
	X = zs
	goto jj
jk:
	zt = m.G23
	if X == zt {
		goto ca
	}
	zu = m.G24
	if X == zu {
		goto ca
	}
	zv = m.G5
	if X != zv {
		goto jl
	}
ca:
	zw = m.G23
	o5 = base.B2i32(X == zw)
	goto ay
jl:
	mQ = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if 0 <= mQ {
		o5 = mQ
		goto ay
	}
	p4 = X
	goto at
je:
	zz = m.Env.PyObject_GetAttr(m, l0, mR)
	a = m.M
	bb = zz
	goto jf
jg:
	mS = m.Env.PySequence_Contains(m, bb, b)
	a = m.M
	if !(0 <= mS) {
		s = bb
		t = 158
		u = 0
		goto d
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mT {
		goto cb
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mU
	if mU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cb:
	zA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(zA)+72))
	if mS != 1 {
		goto jm
	}
	zB = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[55])))
	if cq == 0 {
		goto jn
	}
	zC = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, l0, mV)
	a = m.M
	Y = zC
jo:
	mW = 159
	cr = 0
	if Y == cr {
		f = c
		g = d
		h = mW
		i = e
		j = b
		k = cr
		goto a
	}
	mX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mX {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = mX + 1
jp:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mY
	zE = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	cs = m.Env.PyObject_VectorcallMethod(m, zF, c+8, int32(-2147483647), mY)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mZ {
		goto ac
	}
	c6 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c6
	if c6 != 0 {
		m1 = c6
		goto jq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	m0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < m0 {
		goto ac
	}
	m1 = m0
jq:
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = m2
	if m2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ac:
	if cs == 0 {
		f = c
		g = d
		h = mW
		i = e
		j = b
		k = cr
		goto a
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < m3 {
		goto cc
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = m4
	if m4 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cc:
	zG = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[59])))
	zH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(zH)+72))
	if m6 == 0 {
		goto jr
	}
	zI = m.T0[m6].(func(*base.Module, int32, int32) int32)(m, l0, m5)
	a = m.M
	C = zI
js:
	if C != 0 {
		goto jt
	}
	f = c
	g = d
	h = 160
	i = e
	j = b
	k = cr
	goto a
ad:
	oX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < oX {
		goto cd
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oY
	if oY != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cd:
	Bl = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[59])))
	Bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(Bm)+76))
	if o0 == 0 {
		goto ju
	}
	Bn = m.T0[o0].(func(*base.Module, int32, int32, int32) int32)(m, l0, oZ, au)
	a = m.M
	o1 = Bn
jv:
	o2 = 0
	if o2 <= o1 {
		goto do
	}
	o = o2
	p = au
	q = 160
	goto b
s:
	if bm != 0 {
		au = bm
		goto ad
	}
	s = C
	t = 160
	u = 0
	goto d
ce:
	o = oV
	p = oW
	q = 161
	goto b
cf:
	ni = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ni {
		goto cg
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nj
	if nj != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cg:
	if nh == 0 {
		goto ch
	}
	z2 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[68])))
	z3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(z3)+72))
	if nl == 0 {
		goto jw
	}
	z4 = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, l0, nk)
	a = m.M
	bc = z4
jx:
	if bc != 0 {
		goto jy
	}
	f = c
	g = d
	h = nc
	i = e
	j = b
	k = 0
	goto a
jz:
	nf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if m9 != 0 {
		goto jA
	}
	ng = nf
jB:
	z1 = m.Env.PyLong_FromLong(m, ng+1)
	a = m.M
	bm = z1
	goto s
jm:
	zU = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[58])))
	if cq == 0 {
		goto jC
	}
	zV = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, l0, nb)
	a = m.M
	Z = zV
jD:
	nc = 161
	if Z != 0 {
		goto jE
	}
	f = c
	g = d
	h = nc
	i = e
	j = b
	k = 0
	goto a
jn:
	zD = m.Env.PyObject_GetAttr(m, l0, mV)
	a = m.M
	Y = zD
	goto jo
jr:
	zJ = m.Env.PyObject_GetAttr(m, l0, m5)
	a = m.M
	C = zJ
	goto js
jt:
	m7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	zK = m.G25
	zL = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[56])))
	if m7 != zK {
		goto jF
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if c7&1 == 0 {
		goto jG
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < m8 {
		au = bl
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = m8 + 1
	au = bl
	goto ad
jF:
	zR = m.G22
	if m7 != zR {
		goto jH
	}
	CI = *(*float64)(unsafe.Add(a, uint32(C)+8))
	zS = m.Env.PyFloat_FromDouble(m, base.F64_add(CI, float64(1)))
	a = m.M
	bm = zS
	goto s
jG:
	m9 = c7 & 2
	na = int32(uint32(c7) >> 3)
	if na == 1 {
		goto jz
	}
	if na != 2 {
		goto jI
	}
	CE = int64(*(*uint32)(unsafe.Add(a, uint32(C)+16)))
	CF = int64(*(*uint32)(unsafe.Add(a, uint32(C)+12)))
	qs = CE<<30 | CF
	if m9 != 0 {
		goto jJ
	}
	qt = qs
jK:
	zM = m.Env.PyLong_FromLongLong(m, qt+1)
	a = m.M
	bm = zM
	goto s
jI:
	zN = m.G25
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+48))
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	zQ = m.T0[zP].(func(*base.Module, int32, int32) int32)(m, C, bl)
	a = m.M
	bm = zQ
	goto s
jJ:
	qt = 0 - qs
	goto jK
jH:
	zT = m.Env.PyNumber_InPlaceAdd(m, C, bl)
	a = m.M
	bm = zT
	goto s
jC:
	zW = m.Env.PyObject_GetAttr(m, l0, nb)
	a = m.M
	Z = zW
	goto jD
jE:
	zX = m.G23
	if Z == zX {
		goto ci
	}
	zY = m.G24
	if Z == zY {
		goto ci
	}
	zZ = m.G5
	if Z != zZ {
		goto jL
	}
ci:
	z0 = m.G23
	nh = base.B2i32(Z == z0)
	goto cf
jL:
	nd = 0
	ne = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if nd <= ne {
		nh = ne
		goto cf
	}
	oV = nd
	oW = Z
	goto ce
jA:
	ng = 0 - nf
	goto jB
ch:
	Ad = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[76])))
	Ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ny = *(*int32)(unsafe.Add(a, uint32(Ae)+72))
	if ny == 0 {
		goto jM
	}
	Af = m.T0[ny].(func(*base.Module, int32, int32) int32)(m, l0, nx)
	a = m.M
	bd = Af
jN:
	if bd != 0 {
		goto jO
	}
	f = c
	g = d
	h = 164
	i = e
	j = b
	k = 0
	goto a
jw:
	z5 = m.Env.PyObject_GetAttr(m, l0, nk)
	a = m.M
	bc = z5
	goto jx
jy:
	nm = 0
	nn = m.Env.PySequence_Contains(m, bc, b)
	a = m.M
	if nn < nm {
		oV = nm
		oW = bc
		goto ce
	}
	no = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < no {
		goto cj
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = np
	if np != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cj:
	if nn != 1 {
		goto ch
	}
	z6 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[69])))
	nq = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < nq {
		c9 = c8
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = nq + 1
	z7 = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[69])))
	c9 = z8
jP:
	nr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nr {
		goto ck
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ns
	if ns != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ck:
	z9 = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[61])))
	Aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(Aa)+76))
	if nu == 0 {
		goto jQ
	}
	Ab = m.T0[nu].(func(*base.Module, int32, int32, int32) int32)(m, l0, nt, b)
	a = m.M
	nv = Ab
jR:
	nw = 0
	if nw <= nv {
		d = c9
		l = b
		goto c
	}
	f = c
	g = c9
	h = 163
	i = e
	j = b
	k = nw
	goto a
jQ:
	Ac = m.Env.PyObject_SetAttr(m, l0, nt, b)
	a = m.M
	nv = Ac
	goto jR
jM:
	Ag = m.Env.PyObject_GetAttr(m, l0, nx)
	a = m.M
	bd = Ag
	goto jN
jO:
	nz = 0
	nA = m.Env.PySequence_Contains(m, bd, b)
	a = m.M
	if !(nz <= nA) {
		o = nz
		p = bd
		q = 164
		goto b
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nB {
		goto cl
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nC
	if nC != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cl:
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if nA != 1 {
		goto jS
	}
	Ah = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[52])))
	nF = *(*int32)(unsafe.Add(a, uint32(nD)+76))
	if nF == 0 {
		goto jT
	}
	Ai = m.T0[nF].(func(*base.Module, int32, int32, int32) int32)(m, l0, nE, b)
	a = m.M
	nG = Ai
jU:
	nH = 0
	if nH <= nG {
		goto jV
	}
	f = c
	g = d
	h = 165
	i = e
	j = b
	k = nH
	goto a
jS:
	An = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[50])))
	nP = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if nP == 0 {
		goto jW
	}
	Ao = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, l0, nO)
	a = m.M
	be = Ao
jX:
	if be != 0 {
		goto jY
	}
	f = c
	g = d
	h = 167
	i = e
	j = b
	k = 0
	goto a
jT:
	Aj = m.Env.PyObject_SetAttr(m, l0, nE, b)
	a = m.M
	nG = Aj
	goto jU
jV:
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[69])))
	nK = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[61])))
	Ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(Ak)+76))
	if nL == 0 {
		goto jZ
	}
	Al = m.T0[nL].(func(*base.Module, int32, int32, int32) int32)(m, l0, nK, nJ)
	a = m.M
	nM = Al
j0:
	nN = 0
	if nN <= nM {
		l = b
		goto c
	}
	f = c
	g = d
	h = 166
	i = e
	j = b
	k = nN
	goto a
jZ:
	Am = m.Env.PyObject_SetAttr(m, l0, nK, nJ)
	a = m.M
	nM = Am
	goto j0
jW:
	Ap = m.Env.PyObject_GetAttr(m, l0, nO)
	a = m.M
	be = Ap
	goto jX
jY:
	nQ = 0
	nR = m.Env.PySequence_Contains(m, be, b)
	a = m.M
	if !(nQ <= nR) {
		o = nQ
		p = be
		q = 167
		goto b
	}
	nS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nS {
		goto cm
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nT
	if nT != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cm:
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if nR != 1 {
		goto j1
	}
	Aq = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[52])))
	nW = *(*int32)(unsafe.Add(a, uint32(nU)+76))
	if nW == 0 {
		goto j2
	}
	Ar = m.T0[nW].(func(*base.Module, int32, int32, int32) int32)(m, l0, nV, b)
	a = m.M
	nX = Ar
j3:
	nY = 0
	if nY <= nX {
		goto j4
	}
	f = c
	g = d
	h = 168
	i = e
	j = b
	k = nY
	goto a
j1:
	Aw = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[67])))
	n6 = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if n6 == 0 {
		goto j5
	}
	Ax = m.T0[n6].(func(*base.Module, int32, int32) int32)(m, l0, n5)
	a = m.M
	bf = Ax
j6:
	if bf != 0 {
		goto j7
	}
	f = c
	g = d
	h = 170
	i = e
	j = b
	k = 0
	goto a
j2:
	As = m.Env.PyObject_SetAttr(m, l0, nV, b)
	a = m.M
	nX = As
	goto j3
j4:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[70])))
	n1 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[61])))
	At = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(At)+76))
	if n2 == 0 {
		goto j8
	}
	Au = m.T0[n2].(func(*base.Module, int32, int32, int32) int32)(m, l0, n1, n0)
	a = m.M
	n3 = Au
j9:
	n4 = 0
	if n4 <= n3 {
		l = b
		goto c
	}
	f = c
	g = d
	h = 169
	i = e
	j = b
	k = n4
	goto a
j8:
	Av = m.Env.PyObject_SetAttr(m, l0, n1, n0)
	a = m.M
	n3 = Av
	goto j9
j5:
	Ay = m.Env.PyObject_GetAttr(m, l0, n5)
	a = m.M
	bf = Ay
	goto j6
j7:
	n7 = 0
	n8 = m.Env.PySequence_Contains(m, bf, b)
	a = m.M
	if !(n7 <= n8) {
		o = n7
		p = bf
		q = 170
		goto b
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < n9 {
		goto cn
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = oa
	if oa != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cn:
	Az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(Az)+72))
	if n8 != 1 {
		goto ka
	}
	AA = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[58])))
	if ct == 0 {
		goto kb
	}
	AB = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, l0, ob)
	a = m.M
	aa = AB
kc:
	if aa != 0 {
		goto kd
	}
	f = c
	g = d
	h = 171
	i = e
	j = b
	k = 0
	goto a
co:
	oL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < oL {
		goto cp
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = oM
	if oM != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cp:
	if oK != 0 {
		goto cq
	}
	Bd = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[52])))
	Be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(Be)+76))
	if oO == 0 {
		goto ke
	}
	Bf = m.T0[oO].(func(*base.Module, int32, int32, int32) int32)(m, l0, oN, b)
	a = m.M
	oP = Bf
kf:
	oQ = 0
	if oQ <= oP {
		goto cq
	}
	f = c
	g = d
	h = 172
	i = e
	j = b
	k = oQ
	goto a
ka:
	AH = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[77])))
	if ct == 0 {
		goto kg
	}
	AI = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, l0, oe)
	a = m.M
	ab = AI
kh:
	if ab != 0 {
		goto ki
	}
	f = c
	g = d
	h = 174
	i = e
	j = b
	k = 0
	goto a
kb:
	AC = m.Env.PyObject_GetAttr(m, l0, ob)
	a = m.M
	aa = AC
	goto kc
kd:
	AD = m.G23
	if aa == AD {
		goto cr
	}
	AE = m.G24
	if aa == AE {
		goto cr
	}
	AF = m.G5
	if aa != AF {
		goto kj
	}
cr:
	AG = m.G23
	oK = base.B2i32(aa == AG)
	goto co
kj:
	oc = 0
	od = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if oc <= od {
		oK = od
		goto co
	}
	o = oc
	p = aa
	q = 171
	goto b
kg:
	AJ = m.Env.PyObject_GetAttr(m, l0, oe)
	a = m.M
	ab = AJ
	goto kh
ki:
	AK = m.G23
	if ab == AK {
		goto cs
	}
	AL = m.G24
	if ab == AL {
		goto cs
	}
	AM = m.G5
	if ab != AM {
		goto kk
	}
cs:
	AN = m.G23
	oh = base.B2i32(ab == AN)
kl:
	oi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < oi {
		goto ct
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = oj
	if oj != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ct:
	AO = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[52])))
	AP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(AP)+76))
	if oh == 0 {
		goto km
	}
	if cv == 0 {
		goto kn
	}
	AQ = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, l0, cu, b)
	a = m.M
	ok = AQ
ko:
	ol = 0
	if ol <= ok {
		goto kp
	}
	f = c
	g = d
	h = 175
	i = e
	j = b
	k = ol
	goto a
kk:
	of = 0
	og = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if of <= og {
		oh = og
		goto kl
	}
	o = of
	p = ab
	q = 174
	goto b
km:
	if cv == 0 {
		goto kq
	}
	AV = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, l0, cu, b)
	a = m.M
	os = AV
kr:
	if 0 <= os {
		goto ks
	}
	f = c
	g = d
	h = 178
	i = e
	j = b
	k = 0
	goto a
kn:
	AR = m.Env.PyObject_SetAttr(m, l0, cu, b)
	a = m.M
	ok = AR
	goto ko
kp:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[69])))
	oo = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[61])))
	AS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	op = *(*int32)(unsafe.Add(a, uint32(AS)+76))
	if op == 0 {
		goto kt
	}
	AT = m.T0[op].(func(*base.Module, int32, int32, int32) int32)(m, l0, oo, on)
	a = m.M
	oq = AT
ku:
	or = 0
	if or <= oq {
		l = b
		goto c
	}
	f = c
	g = d
	h = 176
	i = e
	j = b
	k = or
	goto a
kt:
	AU = m.Env.PyObject_SetAttr(m, l0, oo, on)
	a = m.M
	oq = AU
	goto ku
kq:
	AW = m.Env.PyObject_SetAttr(m, l0, cu, b)
	a = m.M
	os = AW
	goto kr
ks:
	AX = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[52])))
	AY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(AY)+72))
	if ou == 0 {
		goto kv
	}
	AZ = m.T0[ou].(func(*base.Module, int32, int32) int32)(m, l0, ot)
	a = m.M
	ac = AZ
kw:
	ov = 179
	if ac != 0 {
		goto kx
	}
	f = c
	g = d
	h = ov
	i = e
	j = b
	k = 0
	goto a
kv:
	A0 = m.Env.PyObject_GetAttr(m, l0, ot)
	a = m.M
	ac = A0
	goto kw
kx:
	A1 = m.G23
	if ac == A1 {
		goto cu
	}
	A2 = m.G24
	if ac == A2 {
		goto cu
	}
	A3 = m.G5
	if ac != A3 {
		goto ky
	}
cu:
	A4 = m.G23
	oy = base.B2i32(ac == A4)
kz:
	oz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < oz {
		goto cv
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = oA
	if oA != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cv:
	if oy != 0 {
		af = v
		goto e
	}
	A5 = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[58])))
	A6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(A6)+72))
	if oC == 0 {
		goto kA
	}
	A7 = m.T0[oC].(func(*base.Module, int32, int32) int32)(m, l0, oB)
	a = m.M
	ad = A7
kB:
	if ad != 0 {
		goto kC
	}
	f = c
	g = d
	h = ov
	i = e
	j = b
	k = 0
	goto a
cw:
	o = oI
	p = oJ
	q = 179
	goto b
ky:
	ow = 0
	ox = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if ox < ow {
		oI = ow
		oJ = ac
		goto cw
	}
	oy = ox
	goto kz
kA:
	A8 = m.Env.PyObject_GetAttr(m, l0, oB)
	a = m.M
	ad = A8
	goto kB
kC:
	A9 = m.G23
	if ad == A9 {
		goto cx
	}
	Ba = m.G24
	if ad == Ba {
		goto cx
	}
	Bb = m.G5
	if ad != Bb {
		goto kD
	}
cx:
	Bc = m.G23
	oF = base.B2i32(ad == Bc)
kE:
	oG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < oG {
		goto cy
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = oH
	if oH != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cy:
	if oF == 0 {
		l = b
		goto c
	}
	goto n
kD:
	oD = 0
	oE = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if oE < oD {
		oI = oD
		oJ = ad
		goto cw
	}
	oF = oE
	goto kE
cq:
	Bh = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[61])))
	Bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(Bi)+76))
	if oS == 0 {
		goto kF
	}
	Bj = m.T0[oS].(func(*base.Module, int32, int32, int32) int32)(m, l0, oR, b)
	a = m.M
	oT = Bj
kG:
	oU = 0
	if oU <= oT {
		l = b
		goto c
	}
	f = c
	g = d
	h = 173
	i = e
	j = b
	k = oU
	goto a
ke:
	Bg = m.Env.PyObject_SetAttr(m, l0, oN, b)
	a = m.M
	oP = Bg
	goto kf
kF:
	Bk = m.Env.PyObject_SetAttr(m, l0, oR, b)
	a = m.M
	oT = Bk
	goto kG
ju:
	Bo = m.Env.PyObject_SetAttr(m, l0, oZ, au)
	a = m.M
	o1 = Bo
	goto jv
dl:
	Bs = m.Env.PyObject_GetAttr(m, l0, o8)
	a = m.M
	ae = Bs
	goto dm
dn:
	Bt = m.G23
	if ae == Bt {
		goto cz
	}
	Bu = m.G24
	if ae == Bu {
		goto cz
	}
	Bv = m.G5
	if ae != Bv {
		goto kH
	}
cz:
	Bw = m.G23
	pb = base.B2i32(ae == Bw)
kI:
	pc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pc {
		goto cA
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = pd
	if pd != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cA:
	if pb == 0 {
		l = b
		goto c
	}
	goto n
kH:
	pa = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if pa < 0 {
		p4 = ae
		goto at
	}
	pb = pa
	goto kI
c2:
	BA = m.Env.PyObject_GetAttr(m, l0, pe)
	a = m.M
	w = BA
	goto c3
c4:
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[66])))
	pi = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[52])))
	BB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(BB)+76))
	if pj == 0 {
		goto kJ
	}
	BC = m.T0[pj].(func(*base.Module, int32, int32, int32) int32)(m, l0, pi, ph)
	a = m.M
	pk = BC
kK:
	if 0 <= pk {
		goto kL
	}
	f = c
	g = d
	h = 267
	i = e
	j = b
	k = w
	goto a
kJ:
	BD = m.Env.PyObject_SetAttr(m, l0, pi, ph)
	a = m.M
	pk = BD
	goto kK
kL:
	BE = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[58])))
	BF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pm = *(*int32)(unsafe.Add(a, uint32(BF)+72))
	if pm == 0 {
		goto kM
	}
	BG = m.T0[pm].(func(*base.Module, int32, int32) int32)(m, l0, pl)
	a = m.M
	ag = BG
kN:
	da = 268
	if ag != 0 {
		goto kO
	}
	f = c
	g = d
	h = da
	i = e
	j = b
	k = w
	goto a
kM:
	BH = m.Env.PyObject_GetAttr(m, l0, pl)
	a = m.M
	ag = BH
	goto kN
kO:
	BI = m.G23
	if ag == BI {
		goto cB
	}
	BJ = m.G24
	if ag == BJ {
		goto cB
	}
	BK = m.G5
	if ag != BK {
		goto kP
	}
cB:
	BL = m.G23
	po = base.B2i32(ag == BL)
kQ:
	pp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pp {
		goto cC
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pq
	if pq != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cC:
	if po != 0 {
		goto kR
	}
	r = w
t:
	B3 = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[54])))
	B4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	py = *(*int32)(unsafe.Add(a, uint32(B4)+72))
	if py == 0 {
		goto kS
	}
	B5 = m.T0[py].(func(*base.Module, int32, int32) int32)(m, l0, px)
	a = m.M
	z = B5
kT:
	if z != 0 {
		goto kU
	}
	f = c
	g = d
	h = 270
	i = e
	j = b
	k = r
	goto a
kP:
	pn = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if 0 <= pn {
		po = pn
		goto kQ
	}
	cC = ag
	cD = 268
	cE = w
	goto Q
kR:
	if af != 0 {
		r = w
		goto t
	}
	BM = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[66])))
	BN = m.G5
	if bM != BN {
		goto kV
	}
	BO = m.G5
	if w != BO {
		goto K
	}
ae:
	BY = m.G5
	pu = *(*int32)(unsafe.Add(a, uint32(BY)))
	if 1073741823 < pu {
		goto kW
	}
	BZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(BZ))) = pu + 1
kW:
	pv = *(*int32)(unsafe.Add(a, uint32(w)))
	B0 = m.G5
	if 1073741823 < pv {
		r = B0
		goto t
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pw
	B1 = m.G5
	if pw != 0 {
		r = B1
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	B2 = m.G5
	r = B2
	goto t
cD:
	if pt != 0 {
		goto ae
	}
	r = w
	goto t
K:
	aj = m.Env.PyObject_RichCompare(m, w, bM, int32(2))
	a = m.M
	if aj != 0 {
		goto kX
	}
	f = c
	g = d
	h = da
	i = e
	j = b
	k = w
	goto a
kV:
	db = *(*int32)(unsafe.Add(a, uint32(w)+4))
	BP = m.G22
	if db == BP {
		goto K
	}
	BQ = m.G25
	if db != BQ {
		goto kY
	}
	if w == bM {
		goto ae
	}
	goto K
kY:
	BR = m.G11
	if db != BR {
		goto K
	}
	if w == bM {
		goto ae
	}
	BS = m.Env.PyUnicode_Equal(m, w, bM)
	a = m.M
	pt = base.B2i32(BS != 0)
	goto cD
kX:
	BT = m.G23
	if aj == BT {
		goto cE
	}
	BU = m.G24
	if aj == BU {
		goto cE
	}
	BV = m.G5
	if aj != BV {
		goto kZ
	}
cE:
	BW = m.G23
	dc = base.B2i32(aj == BW)
k0:
	pr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pr {
		goto cF
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ps
	if ps != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cF:
	if 0 <= dc {
		pt = dc
		goto cD
	}
	f = c
	g = d
	h = da
	i = e
	j = b
	k = w
	goto a
kZ:
	BX = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	dc = BX
	goto k0
kS:
	B6 = m.Env.PyObject_GetAttr(m, l0, px)
	a = m.M
	z = B6
	goto kT
kU:
	B7 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[56])))
	B8 = m.G5
	if ak == B8 {
		goto cG
	}
	dd = 0
	if z == ak {
		ah = dd
		goto f
	}
	pz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B9 = m.G22
	if pz != B9 {
		goto k1
	}
	bv = *(*float64)(unsafe.Add(a, uint32(z)+8))
	de = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if 15 < uint32(de) {
		goto k2
	}
	pA = 1
	Ca = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if base.F64_gt(bv, base.F64_convert_i32_s(Ca*(pA-de&3))) != 0 {
		ah = pA
		goto f
	}
af:
	ah = 0
f:
	pN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pN {
		goto cH
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = pO
	if pO != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cH:
	if ah == 0 {
		goto l
	}
	Cn = m.G23
	if r == Cn {
		goto cI
	}
	Co = m.G24
	if r == Co {
		goto cI
	}
	Cp = m.G5
	if r != Cp {
		goto k3
	}
cI:
	Cq = m.G23
	pQ = base.B2i32(r == Cq)
k4:
	if pQ == 0 {
		goto k5
	}
	av = m.Env.PyObject_Repr(m, r)
	a = m.M
	if av != 0 {
		goto k6
	}
	f = c
	g = d
	h = 272
	i = e
	j = b
	k = r
	goto a
L:
	if 0 <= bQ {
		ah = bQ
		goto f
	}
	s = z
	t = 270
	u = r
	goto d
cJ:
	al = m.Env.PyObject_RichCompare(m, z, ak, int32(4))
	a = m.M
	if al != 0 {
		goto k7
	}
	s = z
	t = 270
	u = r
	goto d
M:
	ah = base.B2i32(0 < cy)
	goto f
ag:
	if bP == 0 {
		ah = dd
		goto f
	}
	if bN&2 != 0 {
		goto k8
	}
	pK = bP
k9:
	cy = pK
	goto M
la:
	Cg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Ch = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bP = Cg - Ch
	goto ag
cG:
	Ce = m.Env.PyObject_RichCompare(m, z, ak, int32(4))
	a = m.M
	Cf = Fn4365(m, Ce)
	a = m.M
	bQ = Cf
	goto L
k1:
	Cb = m.G25
	if pz != Cb {
		goto cG
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	df = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if bN != df {
		goto lb
	}
	bO = int32(uint32(bN) >> 3)
lc:
	if bO == 0 {
		ah = dd
		goto f
	}
	if bO == 1 {
		goto la
	}
	pI = bO<<2 + 8
	dh = bO
	di = z + pI
	dj = ak + pI
ld:
	Cc = *(*int32)(unsafe.Add(a, uint32(di)))
	Cd = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = Cc - Cd
	if uint32(dh) < 2 {
		bP = dk
		goto ag
	}
	pJ = -4
	if dk == 0 {
		dh = dh + -1
		di = di + pJ
		dj = dj + pJ
		goto ld
	}
	bP = dk
	goto ag
k2:
	if uint64(base.I64_reinterpret_f64(bv)<<1) < 18437736874454810624 {
		goto le
	}
	if base.F64_gt(bv, float64(0)) == 0 {
		goto af
	}
	ah = 1
	goto f
le:
	pB = de & 3
	if base.F64_ge(bv, float64(0)) == 0 {
		goto lf
	}
	pC = 1
	if uint32(pC) < uint32(pB) {
		ah = pC
		goto f
	}
	if base.F64_lt(bv, float64(1.073741824e+09)) != 0 {
		goto af
	}
	goto cJ
lf:
	if pB == 0 {
		goto af
	}
	if base.F64_gt(bv, float64(-1.073741824e+09)) == 0 {
		goto cJ
	}
	ah = 1
	goto f
lb:
	pD = 3
	dg = bN & pD
	pE = df & pD
	if !(uint32(dg) <= uint32(pE)) {
		cy = -1
		goto M
	}
	if !(uint32(pE) <= uint32(dg)) {
		cy = 1
		goto M
	}
	pF = 3
	pG = int32(uint32(bN) >> (uint(pF) % 32))
	pH = (pG - int32(uint32(df)>>(uint(pF)%32))) * (1 - dg)
	if pH != 0 {
		cy = pH
		goto M
	}
	bO = pG
	goto lc
k8:
	pK = 0 - bP
	goto k9
k7:
	Ci = m.G23
	if al == Ci {
		goto cK
	}
	Cj = m.G24
	if al == Cj {
		goto cK
	}
	Ck = m.G5
	if al != Ck {
		goto lg
	}
cK:
	Cl = m.G23
	cz = base.B2i32(al == Cl)
lh:
	pL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < pL {
		bQ = cz
		goto L
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = pM
	if pM != 0 {
		bQ = cz
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bQ = cz
	goto L
lg:
	Cm = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	cz = Cm
	goto lh
l:
	p1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if p1 <= 1073741823 {
		goto li
	}
	dm = c
	bs = d
	dn = r
	bt = b
	bu = r
	goto am
k3:
	pP = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= pP {
		pQ = pP
		goto k4
	}
	f = c
	g = d
	h = 271
	i = e
	j = b
	k = r
	goto a
cL:
	m.Env.X_Py_Dealloc(m, p0)
	a = m.M
	goto l
k5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	pX = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[65])))
	cB = Fn4270(m, Cz, c+12, -2147483647)
	a = m.M
	if cB != 0 {
		goto lj
	}
	f = c
	g = d
	h = 274
	i = e
	j = b
	k = r
	goto a
k6:
	Cr = m.G5
	Cs = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[88])))
	if av == Cr {
		goto lk
	}
	Ct = m.G5
	if dl != Ct {
		goto ll
	}
lk:
	Cu = m.Env.PyNumber_Add(m, dl, av)
	a = m.M
	bn = Cu
lm:
	if bn != 0 {
		goto ln
	}
	bo = 0
	bp = r
	aw = av
	bq = 272
	goto i
ll:
	Cv = m.Env.PyUnicode_Concat(m, dl, av)
	a = m.M
	bn = Cv
	goto lm
ln:
	pR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pR {
		goto cM
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pS
	if pS != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Cw = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	cA = Fn4270(m, Cx, c+12, -2147483647)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < pT {
		goto cN
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = pU
	if pU != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cN:
	if cA == 0 {
		f = c
		g = d
		h = 272
		i = e
		j = b
		k = r
		goto a
	}
	pV = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < pV {
		goto l
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = pW
	if pW == 0 {
		p0 = cA
		goto cL
	}
	goto l
lj:
	pY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < pY {
		goto l
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = pZ
	if pZ != 0 {
		goto l
	}
	p0 = cB
	goto cL
li:
	*(*int32)(unsafe.Add(a, uint32(r))) = p1 + 1
	dm = c
	bs = d
	dn = r
	bt = b
	bu = r
	goto am
c0:
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = qf
	qg = 0
	if qf != 0 {
		f = c
		g = d
		h = cG
		i = e
		j = cH
		k = qg
		goto a
	}
	bU = cF
	bV = cG
	bW = cH
	bX = qg
	goto m
}
func Fn8341(m *base.Module, l0 int32) int32 {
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
	qZ = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qZ
	q0 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[90])))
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
	Fn8113(m, iq+45012, 128, iq+2298)
	a = m.M
	fc = b
	fd = 0
r:
	m.G0 = fc + 176
	return fd
cM:
	q1 = m.G23
	if ao == q1 {
		goto aC
	}
	q2 = m.G24
	if ao == q2 {
		goto aC
	}
	q3 = m.G5
	if ao != q3 {
		goto cN
	}
aC:
	q4 = m.G23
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
	fV = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[91])))
	iv = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < iv {
		aS = fV
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = iv + 1
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[91])))
	aS = q7
cP:
	q8 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[92])))
	iw = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < iw {
		aT = fW
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = iw + 1
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[92])))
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
	Fn8113(m, qp+45012, ax, qp+2298)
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
	fX = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[93])))
	ix = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < ix {
		br = fX
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = ix + 1
	rc = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[93])))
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
	re = m.G24
	iy = *(*int32)(unsafe.Add(a, uint32(re)))
	if 1073741823 < iy {
		goto cT
	}
	rf = m.G24
	*(*int32)(unsafe.Add(a, uint32(rf))) = iy + 1
cT:
	iz = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[94])))
	fY = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[95])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[96])))
	ro = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if iE == 0 {
		goto cV
	}
	rp = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, ay, iD)
	a = m.M
	az = rp
cW:
	rr = m.G24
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
	ri = m.G17
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = m.G24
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
	rm = m.G24
	iC = Fn8120(m, fY)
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
	I = Fn8111(m, ea, iL, iM, iN)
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
	ru = m.G24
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
	rv = m.G12
	if iS == rv {
		goto c4
	}
	rw = m.G29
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
	rB = m.G24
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
	rD = m.G12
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
	tr = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tr
	ts = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[98])))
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
	rx = m.G24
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
	rz = m.G24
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
	w8 = Fn8344(m)
	a = m.M
	if w8 != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pO
	pR = m.G1
	if by != 0 {
		goto de
	}
	pS = 21592
df:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pR + pS
	w9 = m.G35
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_Format(m, xa, pR+44210, b+48)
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
	w3 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w3
	w4 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w4
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	w5 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	o8 = 25
	o9 = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	eQ = Fn8311(m, b+164, 3, w5+o8, o9<<(uint(o8)%32)>>31+int32(uint32(o9)>>2)&7)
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
	w6 = m.G44
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	Fn8148(m, w7, eQ, pc)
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
	rF = m.G30
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = Fn8149(m, i5, rG)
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
	tj = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[103])))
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
	ev = Fn8311(m, b+112, 6, tm+tn+to+fz, ln<<(uint(gB)%32)>>(uint(fz)%32)+int32(uint32(ln)>>(uint(gC)%32))&gD|(lo<<(uint(gB)%32)>>(uint(fz)%32)+int32(uint32(lo)>>(uint(gC)%32))&gD)|(lp<<(uint(gB)%32)>>(uint(fz)%32)+int32(uint32(lp)>>(uint(gC)%32))&gD))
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
	r7 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[105])))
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
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[106])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[107])))
	je = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741824 <= je {
		bt = f8
		goto bc
	}
	jh = je
	ji = jd + 932808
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
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[108])))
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
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[108])))
	Q = rS
ds:
	jl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jl {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = jl + 1
dt:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rT = m.G11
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
	f9 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[92])))
	jg = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < jg {
		bt = f9
		goto bc
	}
	jh = jg
	ji = jf + 931404
	jj = f9
	goto dp
du:
	rU = m.G25
	if ga != rU {
		goto dv
	}
	rV = m.G25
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
	rY = m.G22
	if ga == rY {
		rZ = m.G22
		r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+44))
		r1 = m.T0[r0].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		fl = r1
		goto bd
	}
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[109])))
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
	Fn8113(m, lg+45012, eu, lg+2298)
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
	tg = m.G15
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = m.Env.PyErr_Format(m, th, tf+60018, b+80)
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
	at = Fn8342(m, c, b3, 1)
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
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[110])))
	aX = Fn8110(m, sJ)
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
	kb = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[111])))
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
	sz = m.G15
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_Format(m, sA, sy+60018, b+96)
	a = m.M
	j6 = J
	goto bo
a7:
	ss = *(*int32)(unsafe.Add(a, uint32(jo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ss
	st = m.G1
	su = m.G15
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = m.Env.PyErr_Format(m, sv, st+60018, b+64)
	a = m.M
	j5 = 0
	S = j5
	T = 176
	U = j5
	goto a
dl:
	jA = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[94])))
	gc = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[110])))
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
	jE = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[112])))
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
	r9 = m.G23
	if aq == r9 {
		goto br
	}
	sa = m.G24
	if aq == sa {
		goto br
	}
	sb = m.G5
	if aq != sb {
		goto dH
	}
br:
	sc = m.G23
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
	sf = m.G17
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = m.Env.PyErr_GivenExceptionMatches(m, jC, sg)
	a = m.M
	if sh == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	jD = Fn8120(m, gc)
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
	bY = Fn8111(m, bu, fo, fn, jR)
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
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[113])))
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
	fq = Fn8342(m, d, bZ, 1)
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
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[114])))
	b0 = Fn8150(m, bv, sH, kd)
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
	kh = Fn8334(m, b0, kg, kg)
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
	kn = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[112])))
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
	b1 = Fn8111(m, bw, fv, fu, 0)
	a = m.M
	Fn8074(m, ek)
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
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[113])))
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
	fw = Fn8342(m, d, b2, 1)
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
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[110])))
	aY = Fn8110(m, sV)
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
	s3 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[94])))
	gn = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[110])))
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
	kZ = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[115])))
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
	gm = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[93])))
	kU = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < kU {
		aD = gm
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = kU + 1
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[93])))
	aD = s2
	goto n
dV:
	sW = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[116])))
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
	s5 = m.G17
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_GivenExceptionMatches(m, kX, s6)
	a = m.M
	if s7 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	kY = Fn8120(m, gn)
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
	gr = Fn8111(m, bx, fx, fy, k7)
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
	tp = m.G35
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	ew = Fn8111(m, tq, b+108, -2147483647, gE)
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
	Fn8148(m, ew, ex, ex)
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
	tt = m.G29
	if lN == tt {
		goto ea
	}
	tu = m.G12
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
	tG = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tG
	tH = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[118])))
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
	tx = m.G35
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = m.Env.PyErr_Format(m, ty, tw+102482, b+16)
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
	lW = 21592
el:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lV + lW
	tA = m.G35
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = m.Env.PyErr_Format(m, tB, lV+44210, b+32)
	a = m.M
	hi = lU
	hj = gG
	goto ac
ek:
	lW = 102944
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
	tF = Fn8343(m, tE, 2)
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
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[119])))
	if tJ == 0 {
		goto bU
	}
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[120])))
	b7 = Fn8110(m, tL)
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
	tM = m.G11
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
	tY = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[94])))
	gM = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[120])))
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
	tN = m.G25
	if gL != tN {
		goto ep
	}
	tO = m.G25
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
	tR = m.G22
	if gL == tR {
		tS = m.G22
		tT = *(*int32)(unsafe.Add(a, uint32(tS)+44))
		tU = m.T0[tT].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		fE = tU
		goto bZ
	}
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[109])))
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
	t0 = m.G17
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	t2 = m.Env.PyErr_GivenExceptionMatches(m, mu, t1)
	a = m.M
	if t2 == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eq:
	mv = Fn8120(m, gM)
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
		t5 = Fn8121(m, au, n)
		a = m.M
		r = t5
		goto bY
	}
er:
	t6 = Fn8122(m, au, n)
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
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[121])))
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
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[89])))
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
	aN = Fn8342(m, d, s, 1)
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
	vF = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = vF
	vG = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	vH = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	fK = Fn8311(m, b+164, 3, vH+13, nM<<25>>31+int32(uint32(nM)>>2)&7)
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
	vq = m.G11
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
	vm = m.G23
	if t == vm {
		goto ca
	}
	vn = m.G24
	if t == vn {
		goto ca
	}
	vo = m.G5
	if t != vo {
		goto eA
	}
ca:
	vp = m.G23
	nI = base.B2i32(t == vp)
	goto b9
aw:
	uK = m.G23
	if e == uK {
		goto cb
	}
	uL = m.G24
	if e == uL {
		goto cb
	}
	uM = m.G5
	if e != uM {
		goto eB
	}
cb:
	uN = m.G23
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
	uF = m.G23
	if aJ == uF {
		goto cd
	}
	uG = m.G24
	if aJ == uG {
		goto cd
	}
	uH = m.G5
	if aJ != uH {
		goto eE
	}
cd:
	uI = m.G23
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
	uC = m.G15
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = m.Env.PyErr_Format(m, uD, uB+60018, b)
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
	ue = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[94])))
	gO = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[110])))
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
	mV = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[112])))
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
	ug = m.G17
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
	mU = Fn8120(m, gO)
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
	s = Fn8111(m, eH, m3, m4, m5)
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
	nc = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[124])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[125])))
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
	uw = m.G22
	if gR == uw {
		goto A
	}
	ux = m.G25
	if gR != ux {
		goto eT
	}
	if w == eI {
		goto z
	}
	goto A
eT:
	uy = m.G11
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
	eJ = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[126])))
	uP = m.G5
	if eJ != uP {
		goto eU
	}
	uQ = m.G5
	if w != uQ {
		goto B
	}
aA:
	u0 = m.G23
	if t == u0 {
		goto cj
	}
	u1 = m.G24
	if t == u1 {
		goto cj
	}
	u2 = m.G5
	if t != u2 {
		goto eV
	}
cj:
	u3 = m.G23
	nw = base.B2i32(t == u3)
eW:
	if nw == 0 {
		goto eX
	}
	gV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u4 = m.G11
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
	vj = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = vj
	vk = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vk
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aL
	vl = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	nA = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	fH = Fn8311(m, b+164, 3, vl+10, nA<<25>>31+int32(uint32(nA)>>2)&7)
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
	uV = m.G23
	if aK == uV {
		goto cm
	}
	uW = m.G24
	if aK == uW {
		goto cm
	}
	uX = m.G5
	if aK != uX {
		goto e0
	}
cm:
	uY = m.G23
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
	uR = m.G22
	if gT == uR {
		goto B
	}
	uS = m.G25
	if gT != uS {
		goto e2
	}
	if w == eJ {
		goto aA
	}
	goto B
e2:
	uT = m.G11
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
	gW = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[92])))
	ny = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < ny {
		bB = gW
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = ny + 1
	vh = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[92])))
	bB = vi
	goto q
eY:
	u5 = m.G25
	if gV != u5 {
		goto e3
	}
	u6 = m.G25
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
	u9 = m.G22
	if gV == u9 {
		va = m.G22
		vb = *(*int32)(unsafe.Add(a, uint32(va)+44))
		vc = m.T0[vb].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		fG = vc
		goto co
	}
	vd = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[109])))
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
	gY = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[128])))
	nK = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < nK {
		bC = gY
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = nK + 1
	vD = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[128])))
	bC = vE
	goto o
ez:
	vr = m.G25
	if gX != vr {
		goto e4
	}
	vs = m.G25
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
	vv = m.G22
	if gX == vv {
		vw = m.G22
		vx = *(*int32)(unsafe.Add(a, uint32(vw)+44))
		vy = m.T0[vx].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		fI = vy
		goto cp
	}
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[109])))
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
	vI = m.G11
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
	vU = m.G11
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
	v6 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = v6
	v7 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v7
	v8 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[131])))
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
	b9 = Fn8311(m, b+144, 5, v9+wa+6, nX<<(uint(nY)%32)>>(uint(nZ)%32)+int32(uint32(nX)>>(uint(n0)%32))&n1|(nW<<(uint(nY)%32)>>(uint(nZ)%32)+int32(uint32(nW)>>(uint(n0)%32))&n1))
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
	vJ = m.G25
	if gZ != vJ {
		goto e8
	}
	vK = m.G25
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
	vN = m.G22
	if gZ == vN {
		vO = m.G22
		vP = *(*int32)(unsafe.Add(a, uint32(vO)+44))
		vQ = m.T0[vP].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		fL = vQ
		goto ct
	}
	vR = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[109])))
	vT = m.Env.PyObject_Format(m, l, vS)
	a = m.M
	fL = vT
	goto ct
e6:
	vV = m.G25
	if g0 != vV {
		goto e9
	}
	vW = m.G25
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
	vZ = m.G22
	if g0 == vZ {
		v0 = m.G22
		v1 = *(*int32)(unsafe.Add(a, uint32(v0)+44))
		v2 = m.T0[v1].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		fM = v2
		goto cu
	}
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[109])))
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
	bD = Fn8342(m, c, t, 1)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[132])))
	wc = m.G5
	if g4 == wc {
		goto fa
	}
	oc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	wd = *(*int32)(unsafe.Add(a, uint32(oc)+84))
	we = m.G11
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
	oq = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[124])))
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
	eN = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[125])))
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
	oC = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[124])))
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
	eO = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[126])))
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
	wt = m.G23
	if aP == wt {
		goto cE
	}
	wu = m.G24
	if aP == wu {
		goto cE
	}
	wv = m.G5
	if aP != wv {
		goto fn
	}
cE:
	ww = m.G23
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
	wq = m.G22
	if g6 == wq {
		goto C
	}
	wr = m.G25
	if g6 != wr {
		goto fp
	}
	if z != eN {
		goto C
	}
	V = 1
	goto d
fp:
	ws = m.G11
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
	wF = m.G23
	if aQ == wF {
		goto cG
	}
	wG = m.G24
	if aQ == wG {
		goto cG
	}
	wH = m.G5
	if aQ != wH {
		goto fr
	}
cG:
	wI = m.G23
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
	wC = m.G22
	if g9 == wC {
		goto D
	}
	wD = m.G25
	if g9 != wD {
		goto ft
	}
	if z != eO {
		goto D
	}
	V = 1
	goto d
ft:
	wE = m.G11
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
	eP = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[126])))
	wQ = m.G5
	if eP != wQ {
		goto fu
	}
	wR = m.G5
	wS = m.G23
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
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[133])))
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
	wT = m.G22
	if hb == wT {
		goto E
	}
	wU = m.G25
	if hb != wU {
		goto fx
	}
	wV = m.G23
	if N == eP {
		a0 = wV
		goto F
	}
	goto E
fx:
	wW = m.G11
	if hb != wW {
		goto E
	}
	wX = m.G23
	if N == eP {
		a0 = wX
		goto F
	}
	wY = m.G24
	wZ = m.G23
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
	pS = 102944
	goto df
}
