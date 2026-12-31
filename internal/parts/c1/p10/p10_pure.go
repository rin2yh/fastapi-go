//go:build !arm64 && !amd64

package p10

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p9"
	"unsafe"
)

func Fn233(m *base.Module) {
	var a int32
	a = m.G1
	base.MemoryFill(m, 909856+a, int32(0), int32(127072))
	return
}
func Fn1247(m *base.Module, l0 int32) int32 {
	a := m.M
	var e4, wj, b, k4, wk, wl, wm, wn, k5, k6, k7, k8, k9, la, lb, hS int32
	var wo, wp, f, lc, ld, le, lf, wq, wr, ws, wt, lg, lh, li, lj, lk int32
	var ll, e5, e6, aU, lm, ln, wu, wv, lo, aV, lp, hT, lq, lr, ls, ww int32
	var wx, wy, wz, lt, lu, aN, lv, lw, lx, e7, aW, ly, hU, wA, wB, bz int32
	var lz, hV, lA, lB, lC, lD, wC, hW, wD, du, lE, lF, wE, wF, wG, lG int32
	var bA, lH, lI, aw, lJ, lK, lL, lM, e8, wH, lN, lO, lP, hX, dv, hY int32
	var lQ, lR, lS, lT, lU, wI, lV, lW, wJ, wK, wL, cp, hZ, lX, e9, aX int32
	var lY, lZ, wM, wN, l1, y, l2, h0, l3, l4, l5, l6, wO, wP, l7, h1 int32
	var bB, l8, wQ, wR, cq, h2, l9, ma, mb, wS, wT, wU, wV, wW, wX, wY int32
	var wZ, mc, md, w0, cr, a5, me, h3, w1, mf, h4, mg, dw, w2, cs, mh int32
	var mi, mj, mk, ml, mm, h5, w3, w4, w5, w6, w7, w8, mn, mo, C, ax int32
	var w9, fa, mp, aY, mq, mr, xa, xb, fb, be, ms, h6, mt, mu, mv, aZ int32
	var xc, mw, mx, my, xd, xe, xf, xg, xh, xi, xj, ct, mz, mA, mB, mC int32
	var mD, mE, mF, aO, mG, mH, mI, mJ, w, j, aE, xk, mK, z, mL, mM int32
	var xl, xm, mN, O, mO, mP, mQ, mR, xn, mS, mT, xo, xp, xq, mU, xr int32
	var mV, xs, h7, mW, mX, xt, mY, xu, dx, mZ, m0, aF, h8, xv, xw, m1 int32
	var bC, fc, bD, h9, ay, bE, aP, m2, m3, m4, m5, m6, m7, m8, m9, na int32
	var nb, nc, nd, ne, nf, ng, nh, ni, nj, ia, nk, nl, xx, aG, nm, nn int32
	var xy, xz, xA, r, n, no, np, nq, nr, ns, nt, nu, xB, xC, xD, xE int32
	var xF, xG, xH, e, nv, nw, nx, xI, xJ, ny, nz, fd, nA, xK, ib, fe int32
	var nB, xL, ic, ff, nC, xM, id, fg, nD, xN, nE, fh, nF, nG, dy, xO int32
	var xP, xQ, xR, ie, nH, nI, nJ, xS, xT, xU, fi, nK, fj, nL, fk, nM int32
	var fl, nN, fm, nO, P, xV, xW, cu, fn, fo, xX, ig, cv, nP, xY, dz int32
	var xZ, fp, x0, ih, nQ, x1, x2, a6, nR, nS, dA, dB, dC, dD, dE, nT int32
	var nU, x3, x4, x5, x6, x7, dF, ii, ij, a7, A, u, x, K, o, x8 int32
	var x9, ya, yb, nV, nW, nX, yc, yd, ye, yf, nY, nZ, n0, yg, yh, yi int32
	var yj, n1, n2, n3, n4, n5, n6, n7, fq, yk, yl, L, n8, n9, ym, yn int32
	var cw, fr, oa, ob, dG, oc, od, oe, of, ik, yo, yp, cx, dH, og, oh int32
	var oi, oj, yq, yr, cy, ok, ol, om, on, oo, op, oq, or, fs, bf, N int32
	var ys, yt, bg, yu, os, yv, ot, yw, yx, a8, a9, ou, ov, yy, yz, il int32
	var im, ow, ox, oy, oz, dI, in, oA, oB, cz, oC, oD, oE, yA, yB, bh int32
	var oF, oG, oH, oI, dJ, yC, yD, oJ, yE, yF, ft, oK, oL, d, oM, D int32
	var yG, oN, yH, yI, yJ, yK, dK, io, oO, oP, yL, oQ, yM, yN, yO, yP int32
	var yQ, oR, yR, oS, yS, dL, oT, oU, yT, oV, ip, fu, oW, oX, oY, oZ int32
	var o0, yU, yV, yW, yX, yY, yZ, y0, o1, o2, o3, g, o4, o5, y1, o6 int32
	var y2, h, dM, y3, y4, o7, o8, aH, az, o9, E, y5, pa, y6, y7, y8 int32
	var y9, dN, iq, pb, pc, za, pd, zb, zc, zd, ze, zf, pe, zg, pf, zh int32
	var dO, pg, ph, zi, pi, fv, pj, pk, pl, pm, pn, zj, zk, zl, zm, zn int32
	var zo, zp, ba, po, pp, zq, zr, zs, zt, pq, pr, fw, ps, bF, ir, pt int32
	var bi, pu, pv, pw, px, fx, zu, zv, a0, py, pz, zw, zx, zy, zz, pA int32
	var pB, pC, pD, pE, pF, l, k, pG, F, zA, pH, zB, zC, zD, zE, dP int32
	var is, pI, pJ, zF, pK, zG, zH, zI, zJ, zK, pL, zL, pM, zM, dQ, pN int32
	var pO, zN, pP, it, fy, pQ, pR, pS, pT, pU, zO, zP, zQ, zR, zS, zT int32
	var zU, fz, pV, pW, aQ, pX, pY, zV, bb, zW, c, fA, pZ, p0, fB, zX int32
	var p1, zY, zZ, p2, p3, fC, p4, z0, p5, fD, p6, p7, dR, z1, z2, z3 int32
	var z4, iu, p8, p9, qa, z5, z6, z7, fE, qb, fF, qc, aI, z8, iv, bG int32
	var dS, qd, z9, Aa, qe, qf, bj, bk, Ab, iw, qg, Ac, Ad, fG, Ae, qh int32
	var Af, Ag, qi, qj, fH, qk, Ah, ix, fI, ql, Ai, qm, fJ, qn, qo, dT int32
	var Aj, Ak, Al, Am, iy, qp, qq, qr, An, Ao, Ap, fK, qs, fL, qt, fM int32
	var qu, aA, Aq, Ar, fN, fO, qv, As, fP, At, iz, qw, Au, Av, cA, qx int32
	var qy, qz, fQ, Aw, fR, cB, qA, Ax, Ay, qB, cC, qC, qD, fS, qE, bl int32
	var qF, qG, Az, bm, AA, i, qH, qI, qJ, qK, fT, AB, qL, AC, AD, qM int32
	var qN, fU, qO, AE, qP, fV, qQ, qR, dU, AF, AG, AH, AI, iA, qS, qT int32
	var qU, AJ, AK, AL, fW, qV, fX, qW, aJ, AM, iB, bH, dV, qX, AN, AO int32
	var qY, qZ, bn, bo, AP, iC, q0, AQ, AR, fY, AS, q1, AT, AU, q2, q3 int32
	var fZ, q4, AV, iD, f0, q5, AW, q6, f1, q7, q8, dW, AX, AY, AZ, A0 int32
	var iE, q9, ra, rb, A1, A2, A3, f2, rc, f3, rd, f4, re, iF, iG, iH int32
	var aB, A4, A5, f5, f6, rf, A6, f7, A7, iI, rg, A8, A9, cD, rh, ri int32
	var rj, rk, rl, rm, rn, ro, rp, rq, iJ, iK, iL, rr, rs, Ba, Bb, Bc int32
	var Bd, Be, dX, rt, ru, rv, Bf, rw, rx, Bg, Bh, Bi, f8, bp, bq, f9 int32
	var iM, iN, iO, ry, rz, Bj, Bk, Bl, Bm, Bn, rA, s, p, q, t, cE int32
	var Bo, Bp, rB, rC, rD, Bq, ga, iP, rE, G, Br, Bs, rF, rG, rH, Bt int32
	var iQ, rI, rJ, H, Bu, Bv, rK, rL, rM, Bw, iR, gb, rN, B, Bx, By int32
	var rO, rP, rQ, Bz, iS, gc, rR, I, BA, BB, rS, rT, rU, BC, iT, rV int32
	var rW, as, BD, dY, BE, BF, BG, BH, rX, gd, BI, BJ, rY, BK, BL, ge int32
	var rZ, r0, BM, BN, gf, r1, r2, r3, J, BO, r4, BP, r5, gg, BQ, BR int32
	var v, BS, r6, r7, BT, BU, BV, cF, r8, r9, BW, sa, sb, BX, BY, BZ int32
	var cG, B0, gh, sc, sd, B1, se, B2, sf, B3, cH, B4, B5, sg, sh, br int32
	var B6, B7, B8, gi, si, sj, sk, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, iU int32
	var Ch, sl, Ci, sm, Cj, Ck, iV, Cl, Cm, a1, iW, sn, Cn, Co, so, sp int32
	var sq, Cp, iX, Cq, a2, Cr, Cs, Ct, Cu, sr, ss, st, su, sv, sw, sx int32
	var sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, Cv, sI, Cw, sJ, Cx, iY int32
	var sK, Cy, Cz, at, sL, iZ, CA, CB, sM, sN, bI, Q, sO, CC, CD, sP int32
	var CE, i0, sQ, CF, CG, dZ, gj, sR, sS, CH, i1, sT, CI, CJ, sU, aK int32
	var aC, CK, CL, cI, CM, CN, bs, sV, sW, i2, sX, CO, CP, cJ, CQ, CR int32
	var cK, sY, sZ, s0, cL, s1, s2, s3, s4, gk, s5, s6, s7, s8, d0, bt int32
	var aL, s9, ta, tb, CS, i3, tc, CT, i4, td, CU, i5, te, CV, i6, tf int32
	var CW, i7, CX, i8, tg, CY, CZ, C0, i9, th, C1, ja, ti, C2, C3, C4 int32
	var jb, tj, C5, jc, tk, C6, C7, C8, jd, tl, tm, C9, tn, to, tp, je int32
	var jf, jg, tq, tr, ts, tt, tu, tv, tw, tx, ty, bJ, bK, bL, gl, gm int32
	var tz, tA, gn, d1, d2, d3, d4, bu, Da, Db, Dc, gp, tB, tC, tD, Dd int32
	var tE, De, Df, Dg, Dh, Di, Dj, Dk, Dl, tF, tG, tH, tI, tJ, tK, d5 int32
	var tL, tM, tN, Dm, tO, tP, Dn, Do, Dp, jh, tQ, tR, tS, tT, tU, tV int32
	var aR, aS, gq, ji, gr, tW, jj, jk, jl, jm, jn, jo, tX, tY, tZ, t0 int32
	var t1, t2, t3, t4, t5, d6, d7, d8, gs, t6, t7, t8, t9, jp, ua, ub int32
	var uc, ud, ue, uf, ug, uh, jq, jr, js, jt, ju, jv, jw, jx, jy, jz int32
	var jA, ui, uj, uk, ul, um, un, uo, up, uq, ur, us, ut, uu, gt, uv int32
	var uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL int32
	var cM, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP int32
	var bM, bN, bO, bP, bQ, gu, uM, gv, uN, uO, uP, uQ, uR, uS, uT, uU int32
	var uV, uW, uX, uY, jQ, uZ, u0, gw, u1, u2, u3, u4, u5, u6, u7, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, u8, bc, jR, a3, cN int32
	var cO, cP, bd, u9, va, vb, vc, a4, vd, ve, jS, jT, jU, au, vf, av int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka int32
	var kb, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu int32
	var vv, vw, vx, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko int32
	var kp, kq, kr, ks, kt, ku, vy, kv, kw, kx, ky, kz, kA, kB, kC, kD int32
	var kE, kF, kG, kH, kI, kJ, aD, bv, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, vz, vA, kK, kL int32
	var kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int32
	var k2, k3, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, vB, vC, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, vD, vE int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, vF, vG, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, vH, vI, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, hj, b9, hk, hl, hm, vJ, vK, e0, e1, bw, bx int32
	var by, aT, vL, vM, aM, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, vN, vO, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, vP, vQ, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2 int32
	var v3, v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, e2, e3, co, hR int32
	var wf, wg int32
	var Dq, Dr, wh, wi int64
	var Ds, Dt float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w8, xh, xF, xR, xU, x7, yY, zn, zS, z4, z7, Am, Ap, AI, AL, A0
	_, _, _, _, _ = A3, Be, Bi, Bn, Dp
	e4 = 0
	wj = m.G0
	b = wj - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e4
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k4 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k4 + 1
cz:
	wk = m.G26
	if l0 == wk {
		goto aH
	}
	wl = m.G14
	if l0 == wl {
		goto aH
	}
	wm = m.G5
	if l0 != wm {
		goto cA
	}
aH:
	wn = m.G26
	k7 = base.B2i32(l0 == wn)
cB:
	if k7 != 0 {
		goto cC
	}
	k8 = m.G5
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < k9 {
		co = l0
		hR = k8
		goto H
	}
	la = m.G5
	*(*int32)(unsafe.Add(a, uint32(la))) = k9 + 1
	co = l0
	hR = la
H:
	if co == 0 {
		goto I
	}
	wf = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < wf {
		goto I
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = wg
	if wg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
I:
	m.G0 = b + 352
	return hR
m:
	co = e2
	hR = e3
	goto H
v:
	if ce == 0 {
		goto J
	}
	vR = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < vR {
		goto J
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = vS
	if vS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
J:
	if cd == 0 {
		goto K
	}
	vT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < vT {
		goto K
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = vU
	if vU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
K:
	if cn == 0 {
		goto L
	}
	vV = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < vV {
		goto L
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = vW
	if vW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
L:
	if ci == 0 {
		goto M
	}
	vX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < vX {
		goto M
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = vY
	if vY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
M:
	if ch == 0 {
		goto N
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < vZ {
		goto N
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = v0
	if v0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
N:
	if cg == 0 {
		goto O
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < v1 {
		goto O
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = v2
	if v2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
O:
	if cm == 0 {
		goto P
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < v3 {
		goto P
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = v4
	if v4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
P:
	if cj == 0 {
		goto Q
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < v5 {
		goto Q
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = v6
	if v6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
Q:
	if ck == 0 {
		goto R
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < v7 {
		goto R
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = v8
	if v8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
R:
	if cl == 0 {
		goto S
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < v9 {
		goto S
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = wa
	if wa != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
S:
	if cf == 0 {
		goto T
	}
	wb = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < wb {
		goto T
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = wc
	if wc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
T:
	if cc == 0 {
		e2 = ca
		e3 = cb
		goto m
	}
	wd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < wd {
		e2 = ca
		e3 = cb
		goto m
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = we
	if we != 0 {
		e2 = ca
		e3 = cb
		goto m
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	e2 = ca
	e3 = cb
	goto m
aI:
	vP = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < vP {
		ca = hC
		cb = hE
		cc = hF
		cd = hG
		ce = hH
		cf = hI
		cg = hJ
		ch = hK
		ci = hL
		cj = hM
		ck = hN
		cl = hO
		cm = hP
		cn = hQ
		goto v
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = vQ
	if vQ != 0 {
		ca = hC
		cb = hE
		cc = hF
		cd = hG
		ce = hH
		cf = hI
		cg = hJ
		ch = hK
		ci = hL
		cj = hM
		ck = hN
		cl = hO
		cm = hP
		cn = hQ
		goto v
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
	ca = hC
	cb = hE
	cc = hF
	cd = hG
	ce = hH
	cf = hI
	cg = hJ
	ch = hK
	ci = hL
	cj = hM
	ck = hN
	cl = hO
	cm = hP
	cn = hQ
	goto v
U:
	if ho == 0 {
		ca = hn
		cb = hp
		cc = hq
		cd = hr
		ce = hs
		cf = ht
		cg = hu
		ch = hv
		ci = hw
		cj = hx
		ck = hy
		cl = hz
		cm = hA
		cn = hB
		goto v
	}
	hC = hn
	hD = ho
	hE = hp
	hF = hq
	hG = hr
	hH = hs
	hI = ht
	hJ = hu
	hK = hv
	hL = hw
	hM = hx
	hN = hy
	hO = hz
	hP = hA
	hQ = hB
	goto aI
a:
	vN = m.G1
	vO = 0
	Fn1193(m, vN+vO, af, vN+2429)
	a = m.M
	hn = ad
	ho = ae
	hp = vO
	hq = ag
	hr = ah
	hs = ai
	ht = aj
	hu = ak
	hv = al
	hw = am
	hx = an
	hy = ao
	hz = ap
	hA = aq
	hB = ar
	goto U
aJ:
	aM = 0
	ad = l0
	ae = vL
	af = vM
	ag = aM
	ah = aM
	ai = aM
	aj = aM
	ak = aM
	al = aM
	am = aM
	an = aM
	ao = aM
	ap = aM
	aq = aM
	ar = aM
	goto a
cA:
	k5 = 0
	k6 = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if k5 <= k6 {
		k7 = k6
		goto cB
	}
	vL = k5
	vM = 67
	goto aJ
cC:
	lb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lb {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lb + 1
cD:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hS
	wo = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l0
	f = m.Env.PyObject_VectorcallMethod(m, wp, b+328, int32(-2147483647), hS)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lc {
		goto aK
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ld
	if ld != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aK:
	if f == 0 {
		vL = hS
		vM = 69
		goto aJ
	}
	le = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < le {
		goto aL
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lf
	if lf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aL:
	wq = m.G26
	if f == wq {
		goto aM
	}
	wr = m.G14
	if f == wr {
		goto aM
	}
	ws = m.G5
	if f != ws {
		goto cE
	}
aM:
	wt = m.G26
	li = base.B2i32(f == wt)
cF:
	if li != 0 {
		goto cG
	}
	lj = m.G5
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < lk {
		e2 = f
		e3 = lj
		goto m
	}
	ll = m.G5
	*(*int32)(unsafe.Add(a, uint32(ll))) = lk + 1
	co = f
	hR = ll
	goto H
e:
	aT = 0
	ad = f
	ae = bw
	af = bx
	ag = by
	ah = aT
	ai = aT
	aj = aT
	ak = aT
	al = aT
	am = aT
	an = aT
	ao = aT
	ap = aT
	aq = aT
	ar = aT
	goto a
cE:
	lg = 0
	lh = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if lg <= lh {
		li = lh
		goto cF
	}
	bw = lg
	bx = 70
	by = 0
	goto e
cG:
	e5 = 74
	e6 = 0
	aU = Fn1235(m, f, e6, e6)
	a = m.M
	if aU == e6 {
		e0 = e6
		e1 = e5
		goto n
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lm {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = lm + 1
cH:
	ln = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = wu
	wv = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aU
	lo = 0
	aV = m.Env.PyObject_VectorcallMethod(m, wv, b+328, int32(-2147483646), lo)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lp {
		goto V
	}
	hT = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hT
	if hT != 0 {
		lr = hT
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lq {
		goto V
	}
	lr = lq
cI:
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ls
	if ls != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
V:
	if aV == 0 {
		e0 = lo
		e1 = e5
		goto n
	}
	ww = m.G26
	if aV == ww {
		goto aN
	}
	wx = m.G14
	if aV == wx {
		goto aN
	}
	wy = m.G5
	if aV != wy {
		goto cJ
	}
aN:
	wz = m.G26
	lv = base.B2i32(aV == wz)
cK:
	lw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lw {
		goto aO
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = lx
	if lx != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aO:
	if lv != 0 {
		goto aP
	}
	e7 = 0
	aW = Fn1235(m, f, e7, e7)
	a = m.M
	if aW == e7 {
		e0 = e7
		e1 = e5
		goto n
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ly {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ly + 1
cL:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hU
	wA = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aW
	bz = m.Env.PyObject_VectorcallMethod(m, wB, b+328, int32(-2147483647), hU)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lz {
		goto W
	}
	hV = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hV
	if hV != 0 {
		lB = hV
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lA {
		goto W
	}
	lB = lA
cM:
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lC
	if lC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
W:
	if bz == 0 {
		e0 = hU
		e1 = e5
		goto n
	}
	lD = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[4])))
	hW = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[5])))
	wD = *(*int32)(unsafe.Add(a, uint32(hW)+12))
	du = m.Env.X_PyDict_GetItem_KnownHash(m, wC, hW, wD)
	a = m.M
	if du == 0 {
		goto cN
	}
	lE = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < lE {
		bA = du
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = lE + 1
	bA = du
aQ:
	lH = 0
	lI = m.Env.PySequence_Contains(m, bA, bz)
	a = m.M
	if lH <= lI {
		goto cO
	}
	aw = 0
	m2 = bz
	m3 = f
	m4 = aw
	m5 = 74
	m6 = bA
	m7 = aw
	m8 = aw
	m9 = aw
	na = aw
	nb = aw
	nc = aw
	nd = lH
	ne = aw
	nf = aw
	ng = aw
	nh = aw
	ni = aw
	nj = aw
cP:
	ia = 0
	bv = m2
	cQ = m3
	cR = m4
	cS = m5
	cT = m6
	cU = m7
	cV = ia
	cW = ia
	cX = ia
	cY = m8
	cZ = m9
	c0 = na
	c1 = nb
	c2 = nc
	c3 = nd
	c4 = ne
	c5 = nf
	c6 = ng
	c7 = nh
	c8 = ni
	c9 = nj
o:
	vz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < vz {
		goto aR
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = vA
	if vA != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aR:
	kK = cQ
	kL = cR
	kM = cS
	kN = cT
	kO = c8
	kP = cU
	kQ = cV
	kR = cW
	kS = cX
	kT = cY
	kU = cZ
	kV = c0
	kW = c1
	kX = c2
	kY = c3
	kZ = c4
	k0 = c9
	k1 = c7
	k2 = c6
	k3 = c5
cQ:
	if kN == 0 {
		d9 = kK
		ea = kL
		eb = kM
		ec = kO
		ed = kP
		ee = kQ
		ef = kR
		eg = kS
		eh = kT
		ei = kU
		ej = kV
		ek = kW
		el = kX
		em = kY
		en = kZ
		eo = k0
		ep = k1
		eq = k2
		er = k3
		goto X
	}
	da = kK
	db = kL
	dc = kM
	dd = kN
	de = kO
	df = kP
	dg = kQ
	dh = kR
	di = kS
	dj = kT
	dk = kU
	dl = kV
	dm = kW
	dn = kX
	do = kY
	dp = kZ
	dq = k0
	dr = k1
	ds = k2
	dt = k3
Y:
	vB = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < vB {
		d9 = da
		ea = db
		eb = dc
		ec = de
		ed = df
		ee = dg
		ef = dh
		eg = di
		eh = dj
		ei = dk
		ej = dl
		ek = dm
		el = dn
		em = do
		en = dp
		eo = dq
		ep = dr
		eq = ds
		er = dt
		goto X
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = vC
	if vC != 0 {
		d9 = da
		ea = db
		eb = dc
		ec = de
		ed = df
		ee = dg
		ef = dh
		eg = di
		eh = dj
		ei = dk
		ej = dl
		ek = dm
		el = dn
		em = do
		en = dp
		eo = dq
		ep = dr
		eq = ds
		er = dt
		goto X
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	d9 = da
	ea = db
	eb = dc
	ec = de
	ed = df
	ee = dg
	ef = dh
	eg = di
	eh = dj
	ei = dk
	ej = dl
	ek = dm
	el = dn
	em = do
	en = dp
	eo = dq
	ep = dr
	eq = ds
	er = dt
X:
	if ee == 0 {
		bR = d9
		bS = ea
		bT = eb
		bU = ec
		bV = ed
		bW = ef
		bX = eg
		bY = eh
		bZ = ei
		b0 = ej
		b1 = ek
		b2 = el
		b3 = em
		b4 = en
		b5 = eo
		b6 = ep
		b7 = eq
		b8 = er
		goto p
	}
	gx = d9
	gy = ea
	gz = eb
	gA = ec
	gB = ed
	gC = ee
	gD = ef
	gE = eg
	gF = eh
	gG = ei
	gH = ej
	gI = ek
	gJ = el
	gK = em
	gL = en
	gM = eo
	gN = ep
	gO = eq
	gP = er
cR:
	vD = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < vD {
		bR = gx
		bS = gy
		bT = gz
		bU = gA
		bV = gB
		bW = gD
		bX = gE
		bY = gF
		bZ = gG
		b0 = gH
		b1 = gI
		b2 = gJ
		b3 = gK
		b4 = gL
		b5 = gM
		b6 = gN
		b7 = gO
		b8 = gP
		goto p
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = vE
	if vE != 0 {
		bR = gx
		bS = gy
		bT = gz
		bU = gA
		bV = gB
		bW = gD
		bX = gE
		bY = gF
		bZ = gG
		b0 = gH
		b1 = gI
		b2 = gJ
		b3 = gK
		b4 = gL
		b5 = gM
		b6 = gN
		b7 = gO
		b8 = gP
		goto p
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
	bR = gx
	bS = gy
	bT = gz
	bU = gA
	bV = gB
	bW = gD
	bX = gE
	bY = gF
	bZ = gG
	b0 = gH
	b1 = gI
	b2 = gJ
	b3 = gK
	b4 = gL
	b5 = gM
	b6 = gN
	b7 = gO
	b8 = gP
p:
	if bW == 0 {
		es = bR
		et = bS
		eu = bT
		ev = bU
		ew = bV
		ex = bX
		ey = bY
		ez = bZ
		eA = b0
		eB = b1
		eC = b2
		eD = b3
		eE = b4
		eF = b5
		eG = b6
		eH = b7
		eI = b8
		goto Z
	}
	gQ = bR
	gR = bS
	gS = bT
	gT = bU
	gU = bV
	gV = bW
	gW = bX
	gX = bY
	gY = bZ
	gZ = b0
	g0 = b1
	g1 = b2
	g2 = b3
	g3 = b4
	g4 = b5
	g5 = b6
	g6 = b7
	g7 = b8
cS:
	vF = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < vF {
		es = gQ
		et = gR
		eu = gS
		ev = gT
		ew = gU
		ex = gW
		ey = gX
		ez = gY
		eA = gZ
		eB = g0
		eC = g1
		eD = g2
		eE = g3
		eF = g4
		eG = g5
		eH = g6
		eI = g7
		goto Z
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = vG
	if vG != 0 {
		es = gQ
		et = gR
		eu = gS
		ev = gT
		ew = gU
		ex = gW
		ey = gX
		ez = gY
		eA = gZ
		eB = g0
		eC = g1
		eD = g2
		eE = g3
		eF = g4
		eG = g5
		eH = g6
		eI = g7
		goto Z
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
	es = gQ
	et = gR
	eu = gS
	ev = gT
	ew = gU
	ex = gW
	ey = gX
	ez = gY
	eA = gZ
	eB = g0
	eC = g1
	eD = g2
	eE = g3
	eF = g4
	eG = g5
	eH = g6
	eI = g7
Z:
	if ex == 0 {
		g8 = es
		g9 = et
		ha = eu
		hb = ev
		hc = ew
		hd = ey
		he = ez
		hf = eA
		hg = eB
		hh = eC
		hi = eD
		hj = eE
		b9 = eF
		hk = eG
		hl = eH
		hm = eI
		goto aa
	}
	eJ = es
	eK = et
	eL = eu
	eM = ev
	eN = ew
	eO = ex
	eP = ey
	eQ = ez
	eR = eA
	eS = eB
	eT = eC
	eU = eD
	eV = eE
	eW = eF
	eX = eG
	eY = eH
	eZ = eI
aS:
	vH = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < vH {
		g8 = eJ
		g9 = eK
		ha = eL
		hb = eM
		hc = eN
		hd = eP
		he = eQ
		hf = eR
		hg = eS
		hh = eT
		hi = eU
		hj = eV
		b9 = eW
		hk = eX
		hl = eY
		hm = eZ
		goto aa
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = vI
	if vI != 0 {
		g8 = eJ
		g9 = eK
		ha = eL
		hb = eM
		hc = eN
		hd = eP
		he = eQ
		hf = eR
		hg = eS
		hh = eT
		hi = eU
		hj = eV
		b9 = eW
		hk = eX
		hl = eY
		hm = eZ
		goto aa
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	g8 = eJ
	g9 = eK
	ha = eL
	hb = eM
	hc = eN
	hd = eP
	he = eQ
	hf = eR
	hg = eS
	hh = eT
	hi = eU
	hj = eV
	b9 = eW
	hk = eX
	hl = eY
	hm = eZ
aa:
	if b9 == 0 {
		goto ab
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < vJ {
		goto ab
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = vK
	if vK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ab:
	ad = g8
	ae = g9
	af = ha
	ag = hb
	ah = hc
	ai = hi
	aj = hk
	ak = he
	al = hf
	am = hg
	an = hj
	ao = hm
	ap = hl
	aq = hd
	ar = hh
	goto a
n:
	bw = e0
	bx = e1
	by = 0
	goto e
aT:
	aD = 0
	if kv == aD {
		kK = kw
		kL = kx
		kM = ky
		kN = kz
		kO = aD
		kP = kA
		kQ = kB
		kR = kC
		kS = kD
		kT = kE
		kU = kF
		kV = kG
		kW = kH
		kX = kI
		kY = kJ
		kZ = aD
		k0 = aD
		k1 = aD
		k2 = aD
		k3 = aD
		goto cQ
	}
	bv = kv
	cQ = kw
	cR = kx
	cS = ky
	cT = kz
	cU = kA
	cV = kB
	cW = kC
	cX = kD
	cY = kE
	cZ = kF
	c0 = kG
	c1 = kH
	c2 = kI
	c3 = kJ
	c4 = aD
	c5 = aD
	c6 = aD
	c7 = aD
	c8 = aD
	c9 = aD
	goto o
cJ:
	lt = 0
	lu = m.Env.PyObject_IsTrue(m, aV)
	a = m.M
	if lt <= lu {
		lv = lu
		goto cK
	}
	aN = 0
	kv = aV
	kw = f
	kx = aN
	ky = 74
	kz = aN
	kA = aN
	kB = lt
	kC = aN
	kD = aN
	kE = aN
	kF = aN
	kG = aN
	kH = aN
	kI = aN
	kJ = aN
	goto aT
ac:
	vy = 0
	bv = kc
	cQ = kd
	cR = ke
	cS = kf
	cT = vy
	cU = kg
	cV = vy
	cW = kh
	cX = ki
	cY = kj
	cZ = kk
	c0 = kl
	c1 = km
	c2 = kn
	c3 = ko
	c4 = kp
	c5 = kq
	c6 = kr
	c7 = ks
	c8 = kt
	c9 = ku
	goto o
aU:
	kc = vg
	kd = vh
	ke = vi
	kf = vj
	kg = vk
	kh = 0
	ki = vl
	kj = vm
	kk = vn
	kl = vo
	km = vp
	kn = vq
	ko = vr
	kp = vs
	kq = vt
	kr = vu
	ks = vv
	kt = vw
	ku = vx
	goto ac
ad:
	vg = jV
	vh = jW
	vi = jX
	vj = jY
	vk = jZ
	vl = 0
	vm = j0
	vn = j1
	vo = j2
	vp = j3
	vq = j4
	vr = j5
	vs = j6
	vt = j7
	vu = j8
	vv = j9
	vw = ka
	vx = kb
	goto aU
aV:
	av = 0
	jV = bz
	jW = f
	jX = av
	jY = 74
	jZ = av
	j0 = av
	j1 = av
	j2 = av
	j3 = av
	j4 = av
	j5 = av
	j6 = av
	j7 = av
	j8 = av
	j9 = av
	ka = av
	kb = av
	goto ad
aW:
	bw = vf
	bx = 76
	by = 0
	goto e
ae:
	au = 0
	da = f
	db = y
	dc = jS
	dd = bB
	de = au
	df = au
	dg = jT
	dh = jU
	di = au
	dj = au
	dk = au
	dl = au
	dm = au
	dn = au
	do = au
	dp = au
	dq = au
	dr = au
	ds = au
	dt = au
	goto Y
aX:
	jS = vd
	jT = ve
	jU = 0
	goto ae
aY:
	a4 = 0
	ad = u9
	ae = C
	af = va
	ag = vb
	ah = a4
	ai = vc
	aj = a4
	ak = a4
	al = a4
	am = a4
	an = a4
	ao = a4
	ap = a4
	aq = a4
	ar = a4
	goto a
j:
	bd = 0
	ad = w
	ae = cN
	af = cO
	ag = cP
	ah = z
	ai = j
	aj = bd
	ak = bd
	al = bd
	am = bd
	an = bd
	ao = bd
	ap = bd
	aq = bd
	ar = bd
	goto a
aZ:
	no = m.Env.PyObject_Size(m, w)
	a = m.M
	if no != -1 {
		goto cT
	}
	jR = 94
a0:
	a3 = 0
	ad = w
	ae = r
	af = jR
	ag = a3
	ah = n
	ai = j
	aj = a3
	ak = a3
	al = a3
	am = a3
	an = a3
	ao = a3
	ap = a3
	aq = a3
	ar = a3
	goto a
w:
	r = aF
	n = z
	goto aZ
cU:
	xy = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[6])))
	xA = Fn1256(m, w, xz)
	a = m.M
	if xA != -1 {
		goto w
	}
	cN = aF
	cO = 93
	cP = h8
	goto j
cV:
	nk = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	*(*int32)(unsafe.Add(a, uint32(nk)+4)) = h9
	*(*int32)(unsafe.Add(a, uint32(nk))) = fc
	nl = 0
	xx = Fn1255(m, w, bE)
	a = m.M
	if nl <= xx {
		goto cW
	}
	aG = 0
	gx = w
	gy = aF
	gz = 91
	gA = aG
	gB = z
	gC = bE
	gD = aG
	gE = aG
	gF = aG
	gG = aG
	gH = aG
	gI = aG
	gJ = nl
	gK = j
	gL = aG
	gM = aG
	gN = aG
	gO = aG
	gP = aG
	goto cR
af:
	aE = 0
	xk = m.Env.PyObject_Size(m, w)
	a = m.M
	switch xk + 1 {
	case 0:
		ad = w
		ae = C
		af = 85
		ag = aE
		ah = aE
		ai = j
		aj = aE
		ak = aE
		al = aE
		am = aE
		an = aE
		ao = aE
		ap = aE
		aq = aE
		ar = aE
		goto a
	default:
		r = C
		n = aE
		goto aZ
	case 5:
		goto cX
	}
cY:
	mG = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mG {
		goto a1
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mH
	if mH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
a1:
	mI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mI {
		goto a2
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mJ
	if mJ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a2:
	w = mA
	j = be
	goto af
a3:
	aO = 0
	jV = mB
	jW = f
	jX = mC
	jY = mD
	jZ = mE
	j0 = aO
	j1 = aO
	j2 = aO
	j3 = aO
	j4 = aO
	j5 = mF
	j6 = aO
	j7 = aO
	j8 = aO
	j9 = aO
	ka = aO
	kb = aO
	goto ad
q:
	ax = 0
	w9 = m.Env.PyObject_Size(m, f)
	a = m.M
	switch w9 + 1 {
	case 0:
		ad = f
		ae = C
		af = 81
		ag = ax
		ah = ax
		ai = ax
		aj = ax
		ak = ax
		al = ax
		am = ax
		an = ax
		ao = ax
		ap = ax
		aq = ax
		ar = ax
		goto a
	default:
		w = f
		j = ax
		goto af
	case 4:
		goto cZ
	}
c0:
	lX = 78
	e9 = 0
	aX = Fn1235(m, f, e9, e9)
	a = m.M
	if aX == e9 {
		e0 = e9
		e1 = lX
		goto n
	}
	lY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < lY {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = lY + 1
c1:
	lZ = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = wM
	wN = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aX
	l1 = 0
	y = m.Env.PyObject_VectorcallMethod(m, wN, b+328, int32(-2147483646), l1)
	a = m.M
	l2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < l2 {
		goto ag
	}
	h0 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = h0
	if h0 != 0 {
		l4 = h0
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	l3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < l3 {
		goto ag
	}
	l4 = l3
c2:
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = l5
	if l5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ag:
	if y != 0 {
		goto c3
	}
	bw = 0
	bx = lX
	by = l1
	goto e
aP:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wH = *(*int32)(unsafe.Add(a, uint32(e8)+84))
	lN = wH & 96
	if lN == 32 {
		goto ah
	}
	lO = *(*int32)(unsafe.Add(a, uint32(e8)+56))
	if lO == 0 {
		goto ah
	}
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+8))
	if lP == 0 {
		goto ah
	}
	hX = 0
	dv = m.Env.PyLong_FromSsize_t(m, hX)
	a = m.M
	if dv == hX {
		vf = hX
		goto aW
	}
	hY = m.T0[lP].(func(*base.Module, int32, int32, int32) int32)(m, f, dv, 0)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lQ {
		cp = hY
		goto r
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lR
	if lR != 0 {
		cp = hY
		goto r
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	cp = hY
r:
	hZ = 0
	if cp < hZ {
		vf = hZ
		goto aW
	}
	C = hZ
	goto q
cN:
	lF = m.Env.PyErr_Occurred(m)
	a = m.M
	if lF == 0 {
		goto c4
	}
	wE = m.G20
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = m.Env.PyErr_GivenExceptionMatches(m, lF, wF)
	a = m.M
	if wG == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	lG = Fn1199(m, hW)
	a = m.M
	if lG == 0 {
		goto aV
	}
	bA = lG
	goto aQ
cO:
	lJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lJ {
		goto a4
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = lK
	if lK != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a4:
	lL = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lL {
		goto a5
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = lM
	if lM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a5:
	if lI != 1 {
		goto c0
	}
	goto aP
ah:
	lS = *(*int32)(unsafe.Add(a, uint32(e8)+52))
	if lS == 0 {
		goto c5
	}
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+20))
	if lT != 0 {
		lU = 0
		wI = m.T0[lT].(func(*base.Module, int32, int32, int32) int32)(m, f, lU, lU)
		a = m.M
		cp = wI
		goto r
	}
c5:
	if lN != 32 {
		goto a6
	}
	lV = *(*int32)(unsafe.Add(a, uint32(e8)+56))
	if lV == 0 {
		goto a6
	}
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+8))
	if lW != 0 {
		wJ = Fn1248(m, f, lW, 0)
		a = m.M
		cp = wJ
		goto r
	}
a6:
	wK = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	wL = Fn1249(m, f, wK)
	a = m.M
	cp = wL
	goto r
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = y
	l6 = 0
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[8])))
	l7 = Fn1250(m, y, wP)
	a = m.M
	if !(l6 <= l7) {
		bw = y
		bx = 79
		by = l6
		goto e
	}
	if l7 == 0 {
		C = y
		goto q
	}
	h1 = 0
	bB = Fn1235(m, f, h1, h1)
	a = m.M
	if bB == 0 {
		bw = y
		bx = 80
		by = h1
		goto e
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	wQ = m.G27
	wR = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[9])))
	if l8 != wQ {
		goto c6
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if h2&1 == 0 {
		goto c7
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < l9 {
		a5 = cq
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = l9 + 1
	a5 = cq
a7:
	me = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(me)+56))
	if h3 == 0 {
		goto a8
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	if w1 == 0 {
		goto a8
	}
	mf = 80
	h4 = 0
	mg = m.G5
	dw = m.Env.PySlice_New(m, a5, mg, mg)
	a = m.M
	if dw == h4 {
		jS = mf
		jT = a5
		jU = h4
		goto ae
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	cs = m.T0[w2].(func(*base.Module, int32, int32) int32)(m, bB, dw)
	a = m.M
	mh = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mh {
		goto a9
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = mi
	if mi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
a9:
	if cs == 0 {
		jS = mf
		jT = a5
		jU = h4
		goto ae
	}
	mj = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < mj {
		goto ba
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = mk
	if mk != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ba:
	ml = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ml {
		goto bb
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mm
	if mm != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bb:
	h5 = 0
	w3 = Fn1236(m, f, h5, cs)
	a = m.M
	if h5 <= w3 {
		goto c8
	}
	mB = cs
	mC = y
	mD = 80
	mE = 0
	mF = h5
	goto a3
s:
	if cr != 0 {
		a5 = cr
		goto a7
	}
	vd = 80
	ve = 0
	goto aX
c9:
	mc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ma != 0 {
		goto da
	}
	md = mc
db:
	w0 = m.Env.PyLong_FromLong(m, md+1)
	a = m.M
	cr = w0
	goto s
c6:
	wX = m.G25
	if l8 != wX {
		goto dc
	}
	Ds = *(*float64)(unsafe.Add(a, uint32(y)+8))
	wY = m.Env.PyFloat_FromDouble(m, base.F64_add(Ds, float64(1)))
	a = m.M
	cr = wY
	goto s
c7:
	ma = h2 & 2
	mb = int32(uint32(h2) >> 3)
	if mb == 1 {
		goto c9
	}
	if mb != 2 {
		goto dd
	}
	Dq = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	Dr = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	wh = Dq<<30 | Dr
	if ma != 0 {
		goto de
	}
	wi = wh
df:
	wS = m.Env.PyLong_FromLongLong(m, wi+1)
	a = m.M
	cr = wS
	goto s
dd:
	wT = m.G27
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+48))
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	wW = m.T0[wV].(func(*base.Module, int32, int32) int32)(m, y, cq)
	a = m.M
	cr = wW
	goto s
de:
	wi = 0 - wh
	goto df
dc:
	wZ = m.Env.PyNumber_Add(m, y, cq)
	a = m.M
	cr = wZ
	goto s
da:
	md = 0 - mc
	goto db
c8:
	mn = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mn {
		C = y
		goto q
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = mo
	if mo != 0 {
		C = y
		goto q
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	C = y
	goto q
a8:
	w4 = *(*int32)(unsafe.Add(a, uint32(me)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = w4
	w5 = m.G1
	w6 = m.G16
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	w8 = m.Env.PyErr_Format(m, w7, w5+72129, b+320)
	a = m.M
	vd = 80
	ve = a5
	goto aX
cZ:
	fa = 0
	mp = 82
	aY = Fn1235(m, f, fa, fa)
	a = m.M
	if aY == fa {
		bw = C
		bx = mp
		by = fa
		goto e
	}
	mq = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mq {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = mq + 1
dg:
	mr = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = xa
	xb = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aY
	fb = 0
	be = m.Env.PyObject_VectorcallMethod(m, xb, b+328, int32(-2147483646), fb)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ms {
		goto ai
	}
	h6 = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = h6
	if h6 != 0 {
		mu = h6
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mt {
		goto ai
	}
	mu = mt
dh:
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mv
	if mv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ai:
	if be == 0 {
		bw = C
		bx = mp
		by = fb
		goto e
	}
	aZ = 0
	xc = m.Env.PyObject_Size(m, be)
	a = m.M
	switch xc + 1 {
	case 0:
		ad = f
		ae = C
		af = 83
		ag = fb
		ah = aZ
		ai = be
		aj = aZ
		ak = aZ
		al = aZ
		am = aZ
		an = aZ
		ao = aZ
		ap = aZ
		aq = aZ
		ar = aZ
		goto a
	default:
		w = f
		j = be
		goto af
	case 4:
	}
	mw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+56))
	if mx == 0 {
		goto di
	}
	my = *(*int32)(unsafe.Add(a, uint32(mx)+4))
	if my != 0 {
		goto dj
	}
di:
	xd = *(*int32)(unsafe.Add(a, uint32(mw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = xd
	xe = m.G1
	xf = m.G16
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	xh = m.Env.PyErr_Format(m, xg, xe+72129, b+304)
	a = m.M
dk:
	u9 = f
	va = 84
	vb = fb
	vc = be
	goto aY
dl:
	mz = 0
	mA = Fn1251(m, be, ct, mz)
	a = m.M
	if mA != 0 {
		goto cY
	}
	mB = ct
	mC = C
	mD = 84
	mE = mz
	mF = be
	goto a3
dj:
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[11])))
	ct = m.T0[my].(func(*base.Module, int32, int32) int32)(m, f, xj)
	a = m.M
	if ct != 0 {
		goto dl
	}
	goto dk
cX:
	mK = 0
	z = Fn1235(m, w, 3, mK)
	a = m.M
	if z == 0 {
		u9 = w
		va = 86
		vb = mK
		vc = j
		goto aY
	}
	mL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mL {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mL + 1
dm:
	mM = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = xl
	xm = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = z
	mN = 0
	O = m.Env.PyObject_VectorcallMethod(m, xm, b+328, int32(-2147483646), mN)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mO {
		goto bc
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mP
	if mP != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bc:
	if O == 0 {
		cN = C
		cO = 87
		cP = mN
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = O
	if C == 0 {
		goto aj
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mQ {
		goto aj
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mR
	if mR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	xn = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[14])))
	if O == mS {
		goto bd
	}
	mT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	xo = m.G27
	if mT != xo {
		goto dn
	}
	xp = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if xp&-6 == 10 {
		goto do
	}
	aF = O
x:
	h8 = 0
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[8])))
	m1 = Fn1253(m, aF, xw)
	a = m.M
	if h8 <= m1 {
		goto dp
	}
	cN = aF
	cO = 90
	cP = h8
	goto j
bd:
	mW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mW {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mW + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = z
	mX = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = xt
	mY = 0
	xu = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[13])))
	dx = m.Env.PyObject_VectorcallMethod(m, xu, b+328, int32(-2147483646), mY)
	a = m.M
	Fn1179(m, z)
	a = m.M
	if dx != 0 {
		goto dr
	}
	cN = O
	cO = 89
	cP = mY
	goto j
ak:
	if h7 != 0 {
		goto bd
	}
	aF = O
	goto x
do:
	xs = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h7 = base.B2i32(xs == 1)
	goto ak
dn:
	xq = m.G25
	if mT == xq {
		Dt = *(*float64)(unsafe.Add(a, uint32(O)+8))
		h7 = base.F64_eq(Dt, float64(-1))
		goto ak
	}
	mU = 0
	xr = m.Env.PyObject_RichCompare(m, O, mS, int32(2))
	a = m.M
	mV = Fn1252(m, xr)
	a = m.M
	if mU <= mV {
		h7 = mV
		goto ak
	}
	cN = O
	cO = 88
	cP = mU
	goto j
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dx
	mZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mZ {
		aF = dx
		goto x
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = m0
	if m0 != 0 {
		aF = dx
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aF = dx
	goto x
dp:
	if m1 == 0 {
		goto cU
	}
	bC = 0
	fc = Fn1254(m, z, bC, bC, bC, b+348, bC, bC, bC)
	a = m.M
	if fc == 0 {
		cN = aF
		cO = 91
		cP = bC
		goto j
	}
	bD = 0
	h9 = Fn1254(m, z, bD, bD, b+348, bD, bD, bD, bD)
	a = m.M
	if h9 == 0 {
		ay = 0
		da = w
		db = aF
		dc = 91
		dd = fc
		de = ay
		df = z
		dg = bD
		dh = ay
		di = ay
		dj = ay
		dk = ay
		dl = ay
		dm = ay
		dn = ay
		do = j
		dp = ay
		dq = ay
		dr = ay
		ds = ay
		dt = ay
		goto Y
	}
	bE = m.Env.PyList_New(m, int32(2))
	a = m.M
	if bE != 0 {
		goto cV
	}
	aP = 0
	m2 = h9
	m3 = w
	m4 = aF
	m5 = 91
	m6 = fc
	m7 = z
	m8 = aP
	m9 = aP
	na = aP
	nb = aP
	nc = aP
	nd = j
	ne = aP
	nf = aP
	ng = aP
	nh = aP
	ni = aP
	nj = aP
	goto cP
cW:
	nm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nm {
		goto w
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nn
	if nn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto w
cT:
	if 4 < no {
		goto ds
	}
	np = m.G5
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < nq {
		u8 = np
		goto dt
	}
	nr = m.G5
	*(*int32)(unsafe.Add(a, uint32(nr))) = nq + 1
	u8 = nr
dt:
	bc = 0
	hn = w
	ho = r
	hp = u8
	hq = 0
	hr = n
	hs = j
	ht = bc
	hu = bc
	hv = bc
	hw = bc
	hx = bc
	hy = bc
	hz = bc
	hA = bc
	hB = bc
	goto U
ds:
	ns = *(*int32)(unsafe.Add(a, uint32(w)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+56))
	if nt == 0 {
		goto du
	}
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+4))
	if nu != 0 {
		goto dv
	}
du:
	xB = *(*int32)(unsafe.Add(a, uint32(ns)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = xB
	xC = m.G1
	xD = m.G16
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = m.Env.PyErr_Format(m, xE, xC+72129, b)
	a = m.M
	jR = 96
	goto a0
dv:
	xG = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[15])))
	e = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, w, xH)
	a = m.M
	if e == 0 {
		jR = 96
		goto a0
	}
	nv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nv {
		goto be
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = nw
	if nw != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
be:
	nx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xI = m.G13
	if nx == xI {
		goto dw
	}
	xJ = m.G11
	if nx != xJ {
		goto dx
	}
	ny = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ny != 5 {
		dy = ny
		goto bf
	}
	nz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(nz)))
	nA = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < nA {
		ib = nz
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = nA + 1
	xK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ib = xK
dy:
	fe = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < nB {
		ic = ib
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = nB + 1
	xL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ic = xL
dz:
	ff = *(*int32)(unsafe.Add(a, uint32(ic)+8))
	nC = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < nC {
		id = ic
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = nC + 1
	xM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	id = xM
dA:
	fg = *(*int32)(unsafe.Add(a, uint32(id)+12))
	nD = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < nD {
		nE = id
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = nD + 1
	xN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	nE = xN
dB:
	fh = *(*int32)(unsafe.Add(a, uint32(nE)+16))
	nF = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < nF {
		A = fe
		u = fd
		x = fh
		K = fg
		o = ff
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = nF + 1
	A = fe
	u = fd
	x = fh
	K = fg
	o = ff
y:
	x8 = m.G26
	if u == x8 {
		goto bg
	}
	x9 = m.G14
	if u == x9 {
		goto bg
	}
	ya = m.G5
	if u != ya {
		goto dC
	}
bg:
	yb = m.G26
	nX = base.B2i32(u == yb)
dD:
	if nX == 0 {
		goto bh
	}
	yc = m.G26
	if A == yc {
		goto bi
	}
	yd = m.G14
	if A == yd {
		goto bi
	}
	ye = m.G5
	if A != ye {
		goto dE
	}
bi:
	yf = m.G26
	n0 = base.B2i32(A == yf)
dF:
	if n0 == 0 {
		goto bh
	}
	yg = m.G26
	if o == yg {
		goto bj
	}
	yh = m.G14
	if o == yh {
		goto bj
	}
	yi = m.G5
	if o != yi {
		goto dG
	}
bj:
	yj = m.G26
	n3 = base.B2i32(o == yj)
dH:
	if n3 != 0 {
		goto dI
	}
bh:
	n4 = m.G5
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < n5 {
		uM = n4
		goto dJ
	}
	n6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n6))) = n5 + 1
	uM = n6
dJ:
	gv = 0
	uN = r
	uO = uM
	uP = 0
	uQ = gv
	uR = K
	uS = o
	uT = A
	uU = gv
	uV = gv
	uW = gv
	uX = x
	uY = u
dK:
	hn = e
	ho = uN
	hp = uO
	hq = uP
	hr = n
	hs = j
	ht = uQ
	hu = uR
	hv = uS
	hw = uT
	hx = uU
	hy = uV
	hz = uW
	hA = uX
	hB = uY
	goto U
b:
	ad = e
	ae = R
	af = S
	ag = T
	ah = n
	ai = j
	aj = U
	ak = V
	al = W
	am = X
	an = Y
	ao = Z
	ap = aa
	aq = ab
	ar = ac
	goto a
bk:
	R = r
	S = u1
	T = u2
	U = u3
	V = K
	W = o
	X = u4
	Y = u5
	Z = u6
	aa = u7
	ab = x
	ac = u
	goto b
bl:
	gw = 0
	u1 = uZ
	u2 = u0
	u3 = gw
	u4 = A
	u5 = gw
	u6 = gw
	u7 = gw
	goto bk
al:
	uZ = 98
	u0 = jQ
	goto bl
g:
	gu = 0
	R = bM
	S = bN
	T = bO
	U = gu
	V = K
	W = o
	X = bP
	Y = gu
	Z = gu
	aa = gu
	ab = x
	ac = bQ
	goto b
bm:
	bM = r
	bN = 105
	bO = 0
	bP = bf
	bQ = N
	goto g
am:
	gQ = e
	gR = jB
	gS = jC
	gT = jD
	gU = n
	gV = jE
	gW = jF
	gX = jG
	gY = jH
	gZ = jI
	g0 = jJ
	g1 = jL
	g2 = j
	g3 = jK
	g4 = jM
	g5 = jN
	g6 = jO
	g7 = jP
	goto cS
bn:
	cM = 0
	jB = r
	jC = uH
	jD = cM
	jE = uI
	jF = uJ
	jG = x
	jH = K
	jI = o
	jJ = uK
	jK = cM
	jL = uL
	jM = cM
	jN = cM
	jO = cM
	jP = cM
	goto am
bo:
	uN = uv
	uO = uw
	uP = ux
	uQ = uy
	uR = uA
	uS = uB
	uT = uC
	uU = uD
	uV = uE
	uW = uF
	uX = uz
	uY = uG
	goto dK
bp:
	gt = 0
	R = r
	S = uu
	T = dJ
	U = gt
	V = K
	W = o
	X = bh
	Y = gt
	Z = gt
	aa = gt
	ab = x
	ac = N
	goto b
bq:
	kv = ui
	kw = e
	kx = uj
	ky = uk
	kz = ul
	kA = n
	kB = um
	kC = un
	kD = uo
	kE = up
	kF = uq
	kG = ur
	kH = us
	kI = ut
	kJ = j
	goto aT
an:
	a7 = 0
	R = r
	S = ii
	T = ij
	U = a7
	V = a7
	W = a7
	X = a7
	Y = a7
	Z = a7
	aa = a7
	ab = a7
	ac = a7
	goto b
dL:
	xV = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(xW)+112))
	fn = m.T0[cu].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if fn != 0 {
		goto dM
	}
	fo = 0
	dA = fo
	dB = fo
	dC = xV + 29282
	dD = fo
	dE = fo
z:
	nT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < nT {
		goto br
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = nU
	if nU != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
br:
	x3 = Fn1258(m)
	a = m.M
	if x3 != 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dC
	x4 = m.G1
	x5 = m.G34
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	x7 = m.Env.PyErr_Format(m, x6, x4+56032, b+288)
	a = m.M
dN:
	dF = 0
	ui = dA
	uj = r
	uk = 97
	ul = dB
	um = fn
	un = dD
	uo = 0
	up = dF
	uq = dF
	ur = dF
	us = dF
	ut = dF
	goto bq
bs:
	ii = 97
	ij = 0
	goto an
dx:
	P = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if P != 0 {
		goto dL
	}
	goto bs
dO:
	fi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nK = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < nK {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = nK + 1
dP:
	fj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nL = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < nL {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = nL + 1
dQ:
	fk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	nM = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < nM {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = nM + 1
dR:
	fl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	nN = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < nN {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = nN + 1
dS:
	fm = *(*int32)(unsafe.Add(a, uint32(e)+32))
	nO = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < nO {
		A = fj
		u = fi
		x = fm
		K = fl
		o = fk
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = nO + 1
	A = fj
	u = fi
	x = fm
	K = fl
	o = fk
	goto y
bf:
	if dy < 6 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 5
	xO = m.G1
	xP = m.G34
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	xR = m.Env.PyErr_Format(m, xQ, xO+107293, b+256)
	a = m.M
	goto bs
dw:
	nG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if nG == 5 {
		goto dO
	}
	dy = nG
	goto bf
dT:
	ie = 0
	nH = 97
	if dy < ie {
		ii = nH
		ij = ie
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dy
	nI = m.G1
	if dy == 1 {
		goto dU
	}
	nJ = 29282
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = nI + nJ
	xS = m.G34
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	xU = m.Env.PyErr_Format(m, xT, nI+56032, b+272)
	a = m.M
	ii = nH
	ij = ie
	goto an
dU:
	nJ = 107829
	goto dV
dM:
	xX = m.G1
	ig = 0
	cv = m.T0[cu].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if cv == 0 {
		nP = 0
		dA = nP
		dB = nP
		dC = xX + 107829
		dD = ig
		dE = 1
		goto z
	}
	xY = m.G1
	dz = m.T0[cu].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if dz == 0 {
		dA = cv
		dB = 0
		dC = xY + 29282
		dD = ig
		dE = 2
		goto z
	}
	xZ = m.G1
	fp = m.T0[cu].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if fp == 0 {
		dA = cv
		dB = dz
		dC = xZ + 29282
		dD = ig
		dE = 3
		goto z
	}
	x0 = m.G1
	ih = m.T0[cu].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if ih == 0 {
		dA = cv
		dB = dz
		dC = x0 + 29282
		dD = fp
		dE = 4
		goto z
	}
	nQ = 0
	x1 = m.T0[cu].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	x2 = Fn1257(m, x1, 5)
	a = m.M
	if !(nQ <= x2) {
		a6 = 0
		bv = cv
		cQ = e
		cR = r
		cS = 97
		cT = dz
		cU = n
		cV = fn
		cW = fp
		cX = ih
		cY = a6
		cZ = a6
		c0 = a6
		c1 = a6
		c2 = nQ
		c3 = j
		c4 = a6
		c5 = a6
		c6 = a6
		c7 = a6
		c8 = a6
		c9 = P
		goto o
	}
	nR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < nR {
		goto bt
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = nS
	if nS != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bt:
	A = cv
	u = fn
	x = ih
	K = fp
	o = dz
	goto y
dC:
	nV = 0
	nW = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if nW < nV {
		jQ = nV
		goto al
	}
	nX = nW
	goto dD
dI:
	n7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < n7 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = n7 + 1
dW:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = A
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[3])))
	L = m.Env.PyObject_VectorcallMethod(m, yl, b+328, int32(-2147483647), fq)
	a = m.M
	Fn1179(m, A)
	a = m.M
	if L != 0 {
		goto dX
	}
	uZ = 100
	u0 = fq
	goto bl
dE:
	nY = 0
	nZ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if nZ < nY {
		jQ = nY
		goto al
	}
	n0 = nZ
	goto dF
dG:
	n1 = 0
	n2 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if n2 < n1 {
		jQ = n1
		goto al
	}
	n3 = n2
	goto dH
dX:
	n8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < n8 {
		goto bu
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = n9
	if n9 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bu:
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[16])))
	cw = Fn1190(m, yn)
	a = m.M
	if cw == 0 {
		fr = 0
		u1 = 101
		u2 = fq
		u3 = fr
		u4 = L
		u5 = fr
		u6 = fr
		u7 = fr
		goto bk
	}
	oa = 0
	ob = m.Env.PySequence_Contains(m, cw, L)
	a = m.M
	if !(oa <= ob) {
		dG = 0
		eJ = e
		eK = r
		eL = 101
		eM = dG
		eN = n
		eO = cw
		eP = x
		eQ = K
		eR = o
		eS = L
		eT = u
		eU = j
		eV = oa
		eW = dG
		eX = dG
		eY = dG
		eZ = dG
		goto aS
	}
	oc = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < oc {
		goto bv
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = od
	if od != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bv:
	if ob == 0 {
		goto dY
	}
	bf = L
	N = u
dZ:
	ys = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[16])))
	bg = Fn1190(m, yt)
	a = m.M
	if bg == 0 {
		goto bm
	}
	yu = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[17])))
	yv = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(yv)+72))
	if ot == 0 {
		goto d0
	}
	yw = m.T0[ot].(func(*base.Module, int32, int32) int32)(m, bg, os)
	a = m.M
	a8 = yw
d1:
	if a8 != 0 {
		goto d2
	}
	a9 = 0
	da = e
	db = r
	dc = 105
	dd = bg
	de = a9
	df = n
	dg = a9
	dh = a9
	di = a9
	dj = x
	dk = K
	dl = o
	dm = bf
	dn = N
	do = j
	dp = a9
	dq = a9
	dr = a9
	ds = a9
	dt = a9
	goto Y
dY:
	oe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < oe {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = oe + 1
d3:
	of = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < of {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = of + 1
d4:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ik
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[3])))
	cx = m.Env.PyObject_VectorcallMethod(m, yp, b+328, int32(-2147483647), ik)
	a = m.M
	Fn1179(m, u)
	a = m.M
	if cx == 0 {
		dH = 0
		eJ = e
		eK = r
		eL = 102
		eM = dH
		eN = n
		eO = L
		eP = x
		eQ = K
		eR = o
		eS = L
		eT = u
		eU = j
		eV = ik
		eW = dH
		eX = dH
		eY = dH
		eZ = dH
		goto aS
	}
	og = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < og {
		goto bw
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oh
	if oh != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bw:
	oi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < oi {
		goto bx
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = oj
	if oj != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bx:
	yq = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[16])))
	cy = Fn1190(m, yr)
	a = m.M
	if cy == 0 {
		bM = r
		bN = 103
		bO = 0
		bP = cx
		bQ = L
		goto g
	}
	ok = 0
	ol = m.Env.PySequence_Contains(m, cy, cx)
	a = m.M
	if !(ok <= ol) {
		uH = 103
		uI = cy
		uJ = ok
		uK = cx
		uL = L
		goto bn
	}
	om = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < om {
		goto by
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = on
	if on != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
by:
	if ol != 0 {
		bf = cx
		N = L
		goto dZ
	}
	oo = m.G5
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < op {
		or = oo
		goto d5
	}
	oq = m.G5
	*(*int32)(unsafe.Add(a, uint32(oq))) = op + 1
	or = oq
d5:
	fs = 0
	uv = r
	uw = or
	ux = 0
	uy = fs
	uz = x
	uA = K
	uB = o
	uC = cx
	uD = fs
	uE = fs
	uF = fs
	uG = L
	goto bo
d0:
	yx = m.Env.PyObject_GetAttr(m, bg, os)
	a = m.M
	a8 = yx
	goto d1
d2:
	ou = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ou {
		goto bz
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ov
	if ov != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bz:
	yy = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	yz = m.G32
	if yy == yz {
		goto d6
	}
	dI = a8
	in = 0
	oA = b + 332
	oB = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = in
	cz = Fn1200(m, dI, oA, oB)
	a = m.M
	Fn1179(m, in)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < oC {
		goto bA
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = oD
	if oD != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bA:
	if cz == 0 {
		goto bm
	}
	oE = 0
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[9])))
	bh = Fn1259(m, cz, yB, 1, oE)
	a = m.M
	if bh != 0 {
		goto d8
	}
	uH = 105
	uI = cz
	uJ = oE
	uK = bf
	uL = N
	goto bn
d6:
	il = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	im = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ow = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < ow {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = ow + 1
d9:
	ox = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < ox {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = ox + 1
ea:
	oy = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < oy {
		goto bB
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = oz
	if oz != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bB:
	dI = il
	in = im
	oA = b + 328
	oB = 2
	goto d7
d8:
	oF = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < oF {
		goto bC
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = oG
	if oG != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bC:
	oH = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < oH {
		goto bD
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = oI
	if oI != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bD:
	dJ = 0
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[18])))
	oJ = Fn1253(m, bh, yD)
	a = m.M
	if !(dJ <= oJ) {
		uu = 106
		goto bp
	}
	if oJ != 0 {
		goto eb
	}
	d = bh
ao:
	oM = 1
	D = Fn1235(m, N, -1, oM)
	a = m.M
	if D != 0 {
		goto ec
	}
	bM = r
	bN = 108
	bO = dJ
	bP = d
	bQ = N
	goto g
eb:
	yE = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[18])))
	ft = Fn1260(m, bh, yF)
	a = m.M
	if ft == 0 {
		uu = 107
		goto bp
	}
	oK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < oK {
		d = ft
		goto ao
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = oL
	if oL != 0 {
		d = ft
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	d = ft
	goto ao
ec:
	yG = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[1])))
	if D == oN {
		fu = oM
		goto ap
	}
	yH = m.G5
	if D != yH {
		goto ed
	}
	fu = 0
ap:
	oW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oW {
		goto bE
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = oX
	if oX != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bE:
	if fu == 0 {
		g = N
		goto bF
	}
	oY = *(*int32)(unsafe.Add(a, uint32(N)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+56))
	if oZ == 0 {
		goto ee
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+4))
	if o0 != 0 {
		goto ef
	}
ee:
	yU = *(*int32)(unsafe.Add(a, uint32(oY)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yU
	yV = m.G1
	yW = m.G16
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	yY = m.Env.PyErr_Format(m, yX, yV+72129, b+240)
	a = m.M
	bM = r
	bN = 109
	bO = dJ
	bP = d
	bQ = N
	goto g
aq:
	ui = jq
	uj = jr
	uk = js
	ul = jt
	um = ju
	un = jv
	uo = jw
	up = jx
	uq = jy
	ur = jz
	us = d
	ut = jA
	goto bq
ed:
	yI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	yJ = m.G33
	if yI != yJ {
		goto eg
	}
	yK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if yK != 1 {
		goto eh
	}
	dK = *(*int32)(unsafe.Add(a, uint32(D)+16))
	io = dK & 32
	oO = int32(uint32(dK)>>2) & 7
	if oO == 1 {
		goto ei
	}
	if oO != 2 {
		goto ej
	}
	if io == 0 {
		goto ek
	}
	if dK&64 != 0 {
		goto el
	}
	oP = 28
em:
	yL = int32(*(*uint16)(unsafe.Add(a, uint32(D+oP))))
	dL = yL
A:
	if dL == 44 {
		oT = 2
		goto en
	}
eh:
	oT = 3
en:
	fu = base.B2i32(2 == oT)
	goto ap
eg:
	oU = 0
	yT = m.Env.PyObject_RichCompare(m, D, oN, int32(2))
	a = m.M
	oV = Fn1252(m, yT)
	a = m.M
	if oU <= oV {
		fu = oV
		goto ap
	}
	ip = 0
	jq = D
	jr = r
	js = 108
	jt = ip
	ju = oU
	jv = ip
	jw = ip
	jx = x
	jy = K
	jz = o
	jA = N
	goto aq
ej:
	if io == 0 {
		goto eo
	}
	if dK&64 != 0 {
		goto ep
	}
	oR = 28
eq:
	oS = D + oR
er:
	yS = *(*int32)(unsafe.Add(a, uint32(oS)))
	dL = yS
	goto A
ek:
	yP = *(*int32)(unsafe.Add(a, uint32(D)+28))
	yQ = int32(*(*uint16)(unsafe.Add(a, uint32(yP))))
	dL = yQ
	goto A
ei:
	if io == 0 {
		goto es
	}
	if dK&64 != 0 {
		goto et
	}
	oQ = 28
eu:
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(D+oQ))))
	dL = yM
	goto A
el:
	oP = 20
	goto em
es:
	yN = *(*int32)(unsafe.Add(a, uint32(D)+28))
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(yN))))
	dL = yO
	goto A
et:
	oQ = 20
	goto eu
eo:
	yR = *(*int32)(unsafe.Add(a, uint32(D)+28))
	oS = yR
	goto er
ep:
	oR = 20
	goto eq
bF:
	o4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < o4 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = o4 + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	o5 = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = y1
	o6 = 0
	y2 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[13])))
	h = m.Env.PyObject_VectorcallMethod(m, y2, b+328, int32(-2147483646), o6)
	a = m.M
	Fn1179(m, o)
	a = m.M
	if h != 0 {
		goto ew
	}
	bM = r
	bN = 110
	bO = o6
	bP = d
	bQ = g
	goto g
ef:
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[20])))
	o1 = m.T0[o0].(func(*base.Module, int32, int32) int32)(m, N, y0)
	a = m.M
	if o1 == 0 {
		bM = r
		bN = 109
		bO = dJ
		bP = d
		bQ = N
		goto g
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < o2 {
		goto bG
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = o3
	if o3 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bG:
	g = o1
	goto bF
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	Fn1179(m, r)
	a = m.M
	dM = 0
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[8])))
	o7 = Fn1253(m, h, y4)
	a = m.M
	if !(dM <= o7) {
		bM = h
		bN = 111
		bO = dM
		bP = d
		bQ = g
		goto g
	}
	if o7 != 0 {
		goto ex
	}
	aH = o
	az = K
ey:
	o9 = 1
	E = Fn1235(m, aH, -1, o9)
	a = m.M
	if E != 0 {
		goto ez
	}
	d6 = 113
	d7 = dM
	d8 = aH
B:
	gs = 0
	R = h
	S = d6
	T = d7
	U = gs
	V = az
	W = d8
	X = d
	Y = gs
	Z = gs
	aa = gs
	ab = x
	ac = g
	goto b
ex:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = o8
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = o8
	aH = K
	az = o
	goto ey
bH:
	jq = ua
	jr = h
	js = ub
	jt = uc
	ju = ud
	jv = ue
	jw = uf
	jx = ug
	jy = az
	jz = uh
	jA = g
	goto aq
bI:
	jp = 0
	ua = t6
	ub = t7
	uc = jp
	ud = t8
	ue = jp
	uf = jp
	ug = x
	uh = t9
	goto bH
ez:
	y5 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[1])))
	if E == pa {
		fv = o9
		goto ar
	}
	y6 = m.G5
	if E != y6 {
		goto eA
	}
	fv = 0
ar:
	pj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pj {
		goto bJ
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pk
	if pk != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bJ:
	if fv == 0 {
		bF = aH
		goto bK
	}
	pl = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+56))
	if pm == 0 {
		goto eB
	}
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+4))
	if pn != 0 {
		goto eC
	}
eB:
	zj = *(*int32)(unsafe.Add(a, uint32(pl)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = zj
	zk = m.G1
	zl = m.G16
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	zn = m.Env.PyErr_Format(m, zm, zk+72129, b+224)
	a = m.M
	d6 = 114
	d7 = dM
	d8 = aH
	goto B
eA:
	y7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	y8 = m.G33
	if y7 != y8 {
		goto eD
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if y9 != 1 {
		goto eE
	}
	dN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iq = dN & 32
	pb = int32(uint32(dN)>>2) & 7
	if pb == 1 {
		goto eF
	}
	if pb != 2 {
		goto eG
	}
	if iq == 0 {
		goto eH
	}
	if dN&64 != 0 {
		goto eI
	}
	pc = 28
eJ:
	za = int32(*(*uint16)(unsafe.Add(a, uint32(E+pc))))
	dO = za
C:
	if dO == 44 {
		pg = 2
		goto eK
	}
eE:
	pg = 3
eK:
	fv = base.B2i32(2 == pg)
	goto ar
eD:
	ph = 0
	zi = m.Env.PyObject_RichCompare(m, E, pa, int32(2))
	a = m.M
	pi = Fn1252(m, zi)
	a = m.M
	if ph <= pi {
		fv = pi
		goto ar
	}
	t6 = E
	t7 = 113
	t8 = ph
	t9 = aH
	goto bI
eG:
	if iq == 0 {
		goto eL
	}
	if dN&64 != 0 {
		goto eM
	}
	pe = 28
eN:
	pf = E + pe
eO:
	zh = *(*int32)(unsafe.Add(a, uint32(pf)))
	dO = zh
	goto C
eH:
	ze = *(*int32)(unsafe.Add(a, uint32(E)+28))
	zf = int32(*(*uint16)(unsafe.Add(a, uint32(ze))))
	dO = zf
	goto C
eF:
	if iq == 0 {
		goto eP
	}
	if dN&64 != 0 {
		goto eQ
	}
	pd = 28
eR:
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(E+pd))))
	dO = zb
	goto C
eI:
	pc = 20
	goto eJ
eP:
	zc = *(*int32)(unsafe.Add(a, uint32(E)+28))
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(zc))))
	dO = zd
	goto C
eQ:
	pd = 20
	goto eR
eL:
	zg = *(*int32)(unsafe.Add(a, uint32(E)+28))
	pf = zg
	goto eO
eM:
	pe = 20
	goto eN
bL:
	hC = e
	hD = h
	hE = tX
	hF = 0
	hG = n
	hH = j
	hI = tY
	hJ = tZ
	hK = t0
	hL = d
	hM = t1
	hN = t2
	hO = t3
	hP = t4
	hQ = t5
	goto aI
as:
	jo = 0
	tX = jj
	tY = jo
	tZ = jk
	t0 = jl
	t1 = jm
	t2 = jo
	t3 = jo
	t4 = jn
	t5 = g
	goto bL
bM:
	jj = tW
	jk = az
	jl = ba
	jm = 0
	jn = x
	goto as
eS:
	px = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < px {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = px + 1
eT:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bi
	zu = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[21])))
	a0 = m.Env.PyObject_VectorcallMethod(m, zv, b+328, int32(-2147483647), fx)
	a = m.M
	Fn1179(m, bi)
	a = m.M
	py = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < py {
		goto bN
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = pz
	if pz != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bN:
	if a0 == 0 {
		d6 = pt
		d7 = fx
		d8 = bF
		goto B
	}
	zw = m.G26
	if a0 == zw {
		goto bO
	}
	zx = m.G14
	if a0 == zx {
		goto bO
	}
	zy = m.G5
	if a0 != zy {
		goto eU
	}
bO:
	zz = m.G26
	pC = base.B2i32(a0 == zz)
eV:
	pD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pD {
		goto bP
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pE
	if pE != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bP:
	if pC == 0 {
		goto eW
	}
	l = bF
	k = x
eX:
	pG = 1
	F = Fn1235(m, az, -1, pG)
	a = m.M
	if F != 0 {
		goto eY
	}
	ji = 119
bQ:
	gr = 0
	R = h
	S = ji
	T = fx
	U = gr
	V = az
	W = l
	X = d
	Y = gr
	Z = gr
	aa = gr
	ab = k
	ac = g
	goto b
eZ:
	pu = m.G5
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	if 1073741823 < pv {
		tW = pu
		goto bM
	}
	pw = m.G5
	*(*int32)(unsafe.Add(a, uint32(pw))) = pv + 1
	tW = pw
	goto bM
bK:
	ir = 0
	pt = 117
	bi = Fn1235(m, bF, ir, ir)
	a = m.M
	if bi != 0 {
		goto eS
	}
	d6 = pt
	d7 = ir
	d8 = bF
	goto B
eC:
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[20])))
	ba = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, aH, zp)
	a = m.M
	if ba == 0 {
		d6 = 114
		d7 = dM
		d8 = aH
		goto B
	}
	po = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < po {
		goto bR
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pp
	if pp != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bR:
	zq = m.G26
	if ba == zq {
		goto bS
	}
	zr = m.G14
	if ba == zr {
		goto bS
	}
	zs = m.G5
	if ba != zs {
		goto e0
	}
bS:
	zt = m.G26
	ps = base.B2i32(ba == zt)
e1:
	if ps == 0 {
		goto eZ
	}
	bF = ba
	goto bK
e0:
	pq = 0
	pr = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	if pq <= pr {
		ps = pr
		goto e1
	}
	fw = 0
	R = h
	S = 115
	T = pq
	U = fw
	V = az
	W = ba
	X = d
	Y = fw
	Z = fw
	aa = fw
	ab = x
	ac = g
	goto b
eU:
	pA = 0
	pB = m.Env.PyObject_IsTrue(m, a0)
	a = m.M
	if pA <= pB {
		pC = pB
		goto eV
	}
	t6 = a0
	t7 = 117
	t8 = pA
	t9 = bF
	goto bI
eW:
	pF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = pF
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = pF
	l = x
	k = bF
	goto eX
eY:
	zA = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[1])))
	if F == pH {
		fy = pG
		goto at
	}
	zB = m.G5
	if F != zB {
		goto e2
	}
	fy = 0
at:
	pQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < pQ {
		goto bT
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = pR
	if pR != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bT:
	if fy != 0 {
		goto e3
	}
	aQ = az
au:
	pX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < pX {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = pX + 1
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aQ
	pY = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = zV
	bb = 0
	zW = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[0])))
	c = m.Env.PyObject_VectorcallMethod(m, zW, b+328, int32(-2147483646), bb)
	a = m.M
	Fn1179(m, aQ)
	a = m.M
	if c != 0 {
		goto e5
	}
	fA = 0
	R = h
	S = 121
	T = bb
	U = fA
	V = aQ
	W = l
	X = d
	Y = fA
	Z = fA
	aa = fA
	ab = k
	ac = g
	goto b
e2:
	zC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	zD = m.G33
	if zC != zD {
		goto e6
	}
	zE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if zE != 1 {
		goto e7
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)+16))
	is = dP & 32
	pI = int32(uint32(dP)>>2) & 7
	if pI == 1 {
		goto e8
	}
	if pI != 2 {
		goto e9
	}
	if is == 0 {
		goto fa
	}
	if dP&64 != 0 {
		goto fb
	}
	pJ = 28
fc:
	zF = int32(*(*uint16)(unsafe.Add(a, uint32(F+pJ))))
	dQ = zF
D:
	if dQ == 44 {
		pN = 2
		goto fd
	}
e7:
	pN = 3
fd:
	fy = base.B2i32(2 == pN)
	goto at
e6:
	pO = 0
	zN = m.Env.PyObject_RichCompare(m, F, pH, int32(2))
	a = m.M
	pP = Fn1252(m, zN)
	a = m.M
	if pO <= pP {
		fy = pP
		goto at
	}
	it = 0
	ua = F
	ub = 119
	uc = it
	ud = pO
	ue = it
	uf = it
	ug = k
	uh = l
	goto bH
e9:
	if is == 0 {
		goto fe
	}
	if dP&64 != 0 {
		goto ff
	}
	pL = 28
fg:
	pM = F + pL
fh:
	zM = *(*int32)(unsafe.Add(a, uint32(pM)))
	dQ = zM
	goto D
fa:
	zJ = *(*int32)(unsafe.Add(a, uint32(F)+28))
	zK = int32(*(*uint16)(unsafe.Add(a, uint32(zJ))))
	dQ = zK
	goto D
e8:
	if is == 0 {
		goto fi
	}
	if dP&64 != 0 {
		goto fj
	}
	pK = 28
fk:
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(F+pK))))
	dQ = zG
	goto D
fb:
	pJ = 20
	goto fc
fi:
	zH = *(*int32)(unsafe.Add(a, uint32(F)+28))
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(zH))))
	dQ = zI
	goto D
fj:
	pK = 20
	goto fk
fe:
	zL = *(*int32)(unsafe.Add(a, uint32(F)+28))
	pM = zL
	goto fh
ff:
	pL = 20
	goto fg
e3:
	pS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+56))
	if pT == 0 {
		goto fl
	}
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+4))
	if pU != 0 {
		goto fm
	}
fl:
	zO = *(*int32)(unsafe.Add(a, uint32(pS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = zO
	zP = m.G1
	zQ = m.G16
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)))
	zS = m.Env.PyErr_Format(m, zR, zP+72129, b+208)
	a = m.M
	ji = 120
	goto bQ
fm:
	zT = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[20])))
	fz = m.T0[pU].(func(*base.Module, int32, int32) int32)(m, az, zU)
	a = m.M
	if fz == 0 {
		ji = 120
		goto bQ
	}
	pV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < pV {
		aQ = fz
		goto au
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = pW
	if pW != 0 {
		aQ = fz
		goto au
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aQ = fz
	goto au
e5:
	pZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < pZ {
		goto bU
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = p0
	if p0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bU:
	fB = 0
	zX = m.Env.PyObject_Size(m, c)
	a = m.M
	switch zX + 1 {
	case 0:
		ad = e
		ae = h
		af = 122
		ag = bb
		ah = n
		ai = j
		aj = fB
		ak = c
		al = l
		am = d
		an = fB
		ao = fB
		ap = fB
		aq = k
		ar = g
		goto a
	default:
	case 3:
		goto fn
	}
	fG = 0
	Ae = m.Env.PyObject_Size(m, c)
	a = m.M
	switch Ae + 1 {
	case 0:
		ad = e
		ae = h
		af = 125
		ag = bb
		ah = n
		ai = j
		aj = fG
		ak = c
		al = l
		am = d
		an = fG
		ao = fG
		ap = fG
		aq = k
		ar = g
		goto a
	default:
	case 4:
		goto fo
	}
	qz = 127
	fQ = 0
	Aw = m.Env.PyObject_Size(m, c)
	a = m.M
	switch Aw + 1 {
	case 0:
		ad = e
		ae = h
		af = qz
		ag = bb
		ah = n
		ai = j
		aj = fQ
		ak = c
		al = l
		am = d
		an = fQ
		ao = fQ
		ap = fQ
		aq = k
		ar = g
		goto a
	default:
	case 2:
		goto fp
	}
fq:
	rm = m.G5
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	if 1073741823 < rn {
		rp = rm
		goto fr
	}
	ro = m.G5
	*(*int32)(unsafe.Add(a, uint32(ro))) = rn + 1
	rp = ro
fr:
	jj = rp
	jk = c
	jl = l
	jm = 0
	jn = k
	goto as
d:
	gq = 0
	R = h
	S = aR
	T = aS
	U = gq
	V = c
	W = l
	X = d
	Y = gq
	Z = gq
	aa = gq
	ab = k
	ac = g
	goto b
bV:
	jq = tQ
	jr = h
	js = tR
	jt = tS
	ju = tT
	jv = tU
	jw = tV
	jx = k
	jy = c
	jz = l
	jA = g
	goto aq
bW:
	tM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < tM {
		goto bX
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = tN
	if tN != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bX:
	Dm = Fn1258(m)
	a = m.M
	if Dm != 0 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = tL
	tO = m.G1
	if bG != 0 {
		goto ft
	}
	tP = 29282
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = tO + tP
	Dn = m.G34
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)))
	Dp = m.Env.PyErr_Format(m, Do, tO+56032, b+192)
	a = m.M
fs:
	jh = 0
	tQ = bG
	tR = 123
	tS = jh
	tT = 0
	tU = jh
	tV = jh
	goto bV
bY:
	d5 = 0
	kc = tF
	kd = e
	ke = h
	kf = tG
	kg = n
	kh = tH
	ki = tI
	kj = k
	kk = tJ
	kl = l
	km = d
	kn = g
	ko = j
	kp = tK
	kq = d5
	kr = d5
	ks = d5
	kt = d5
	ku = d5
	goto ac
E:
	bu = 0
	Fn1179(m, bu)
	a = m.M
	Fn1179(m, bu)
	a = m.M
	Fn1179(m, bu)
	a = m.M
	Fn1179(m, bu)
	a = m.M
	Fn1179(m, bu)
	a = m.M
	Fn1179(m, bu)
	a = m.M
	Da = m.G34
	Db = *(*int32)(unsafe.Add(a, uint32(Da)))
	Dc = Fn1265(m, cE, Db)
	a = m.M
	if Dc == bu {
		goto fv
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cE)+88))
	tB = 0
	*(*int32)(unsafe.Add(a, uint32(cE)+88)) = tB
	if gp == tB {
		goto av
	}
	tC = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < tC {
		goto av
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = tD
	if tD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
av:
	Dd = m.G5
	tE = *(*int32)(unsafe.Add(a, uint32(Dd)))
	if 1073741823 < tE {
		goto fw
	}
	De = m.G5
	*(*int32)(unsafe.Add(a, uint32(De))) = tE + 1
fw:
	Df = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Dg = *(*int32)(unsafe.Add(a, uint32(b)+340))
	Dh = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn1266(m, cE, Df, Dg, Dh)
	a = m.M
	Di = m.G5
	tX = Di
	tY = 0
	tZ = q
	t0 = d1
	t1 = d2
	t2 = d3
	t3 = t
	t4 = k
	t5 = d4
	goto bL
bZ:
	gn = tz
	d1 = G
	d2 = s
	d3 = p
	d4 = tA
	goto E
F:
	R = h
	S = gl
	T = gm
	U = 0
	V = q
	W = G
	X = d
	Y = B
	Z = I
	aa = as
	ab = k
	ac = H
	goto b
h:
	R = h
	S = bJ
	T = bK
	U = bL
	V = q
	W = J
	X = d
	Y = B
	Z = I
	aa = as
	ab = v
	ac = H
	goto b
b0:
	jV = tu
	jW = e
	jX = h
	jY = tv
	jZ = n
	j0 = v
	j1 = q
	j2 = J
	j3 = d
	j4 = H
	j5 = j
	j6 = B
	j7 = I
	j8 = as
	j9 = tw
	ka = tx
	kb = ty
	goto ad
b1:
	tu = tq
	tv = tr
	tw = ts
	tx = tt
	ty = 0
	goto b0
aw:
	R = h
	S = je
	T = jf
	U = jg
	V = q
	W = J
	X = d
	Y = B
	Z = I
	aa = as
	ab = v
	ac = H
	goto b
i:
	if bI != 0 {
		goto fx
	}
	d0 = 0
	bt = Q
ax:
	aL = m.Env.PyList_New(m, int32(10))
	a = m.M
	if aL != 0 {
		goto fy
	}
	bJ = 180
	bK = d0
	bL = bt
	goto h
t:
	sL = m.G26
	iZ = base.B2i32(at == sL)
	if at == sL {
		bI = iZ
		Q = at
		goto i
	}
	CA = m.G14
	if at == CA {
		bI = iZ
		Q = at
		goto i
	}
	CB = m.G5
	if at == CB {
		bI = iZ
		Q = at
		goto i
	}
	sM = 0
	sN = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	if sM <= sN {
		bI = sN
		Q = at
		goto i
	}
	bJ = 172
	bK = sM
	bL = at
	goto h
b2:
	sG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < sG {
		goto b3
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = sH
	if sH != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
b3:
	if sF != 0 {
		goto fz
	}
	at = a1
	goto t
b4:
	sE = 0
	bR = e
	bS = h
	bT = st
	bU = su
	bV = n
	bW = sv
	bX = sE
	bY = sw
	bZ = sx
	b0 = sy
	b1 = d
	b2 = sz
	b3 = j
	b4 = sA
	b5 = sE
	b6 = sB
	b7 = sC
	b8 = sD
	goto p
c:
	cE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1262(m, cE, b+344, b+340, b+336)
	a = m.M
	Bo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Bp = m.G27
	if Bo != Bp {
		goto fA
	}
	rB = *(*int32)(unsafe.Add(a, uint32(l)))
	if rB <= 1073741823 {
		goto fB
	}
	G = l
ay:
	Br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Bs = m.G27
	if Br != Bs {
		goto fC
	}
	rF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < rF {
		H = g
		goto fD
	}
	rG = rF + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = rG
	iQ = rG
	rI = g
fE:
	if 1073741823 < iQ {
		goto b5
	}
	rJ = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = rJ
	if rJ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b5:
	H = rI
fD:
	Bu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Bv = m.G27
	if Bu != Bv {
		goto fF
	}
	rK = *(*int32)(unsafe.Add(a, uint32(s)))
	if rK <= 1073741823 {
		goto fG
	}
	B = s
az:
	Bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	By = m.G27
	if Bx != By {
		goto fH
	}
	rO = *(*int32)(unsafe.Add(a, uint32(p)))
	if rO <= 1073741823 {
		goto fI
	}
	I = p
aA:
	BA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	BB = m.G27
	if BA != BB {
		goto fJ
	}
	rS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < rS {
		as = t
		goto fK
	}
	rT = rS + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = rT
	iT = rT
	rV = t
fL:
	if 1073741823 < iT {
		goto b6
	}
	rW = iT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = rW
	if rW != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
b6:
	as = rV
fK:
	BD = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Fn1179(m, BD)
	a = m.M
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dY
	BE = *(*int32)(unsafe.Add(a, uint32(b)+340))
	Fn1179(m, BE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dY
	BF = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn1179(m, BF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dY
	BG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[22])))
	rX = Fn1263(m, G, BH)
	a = m.M
	if dY <= rX {
		goto fM
	}
	gl = 153
	gm = dY
	goto F
fn:
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zY = m.G13
	if p1 == zY {
		goto fN
	}
	zZ = m.G11
	if p1 != zZ {
		goto fO
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p2 != 2 {
		dR = p2
		goto b7
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(p3)))
	p4 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < p4 {
		p5 = p3
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = p4 + 1
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p5 = z0
fP:
	fD = *(*int32)(unsafe.Add(a, uint32(p5)+4))
	p6 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < p6 {
		bj = fC
		bk = fD
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = p6 + 1
	bj = fC
	bk = fD
k:
	Ab = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[23])))
	qg = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < qg {
		s = bj
		p = bk
		q = c
		t = iw
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = qg + 1
	Ac = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[23])))
	s = bj
	p = bk
	q = c
	t = Ad
	goto c
fO:
	aI = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aI != 0 {
		goto fQ
	}
	aR = 123
	aS = bb
	goto d
fR:
	fE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qb = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < qb {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = qb + 1
fS:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qc = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < qc {
		bj = fE
		bk = fF
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = qc + 1
	bj = fE
	bk = fF
	goto k
b7:
	if dR < 3 {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	z1 = m.G1
	z2 = m.G34
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)))
	z4 = m.Env.PyErr_Format(m, z3, z1+107293, b+160)
	a = m.M
	aR = 123
	aS = bb
	goto d
fN:
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p7 == 2 {
		goto fR
	}
	dR = p7
	goto b7
fT:
	iu = 0
	p8 = 123
	if dR < iu {
		aR = p8
		aS = iu
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dR
	p9 = m.G1
	if dR == 1 {
		goto fU
	}
	qa = 29282
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p9 + qa
	z5 = m.G34
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	z7 = m.Env.PyErr_Format(m, z6, p9+56032, b+176)
	a = m.M
	aR = p8
	aS = iu
	goto d
fU:
	qa = 107829
	goto fV
fQ:
	z8 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(z8)+112))
	bG = m.T0[iv].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	if bG == 0 {
		tL = 0
		goto bW
	}
	dS = m.T0[iv].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	if dS == 0 {
		tL = 1
		goto bW
	}
	qd = 0
	z9 = m.T0[iv].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	Aa = Fn1257(m, z9, 2)
	a = m.M
	if !(qd <= Aa) {
		tF = bG
		tG = 123
		tH = aI
		tI = dS
		tJ = c
		tK = qd
		goto bY
	}
	qe = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < qe {
		bj = bG
		bk = dS
		goto k
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = qf
	if qf != 0 {
		bj = bG
		bk = dS
		goto k
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	bj = bG
	bk = dS
	goto k
aB:
	ry = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ry {
		goto b8
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = rz
	if rz != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b8:
	Bj = Fn1258(m)
	a = m.M
	if Bj != 0 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iO
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iN
	Bk = m.G1
	Bl = m.G34
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	Bn = m.Env.PyErr_Format(m, Bm, Bk+56032, b+144)
	a = m.M
fW:
	rA = 0
	tQ = iM
	tR = 126
	tS = rA
	tT = 0
	tU = rA
	tV = fO
	goto bV
aC:
	s = fO
	p = fP
	q = c
	t = iz
	goto c
fo:
	qh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Af = m.G13
	if qh == Af {
		goto fX
	}
	Ag = m.G11
	if qh != Ag {
		goto fY
	}
	qi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qi != 3 {
		dT = qi
		goto b9
	}
	qj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < qk {
		ix = qj
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = qk + 1
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ix = Ah
fZ:
	fI = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	ql = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < ql {
		qm = ix
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = ql + 1
	Ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	qm = Ai
f0:
	fJ = *(*int32)(unsafe.Add(a, uint32(qm)+8))
	qn = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < qn {
		s = fH
		p = fI
		q = c
		t = fJ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = qn + 1
	s = fH
	p = fI
	q = c
	t = fJ
	goto c
fY:
	aA = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aA != 0 {
		goto f1
	}
	aR = 126
	aS = bb
	goto d
f2:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qs = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < qs {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = qs + 1
f3:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qt = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < qt {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = qt + 1
f4:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qu = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < qu {
		s = fK
		p = fL
		q = c
		t = fM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = qu + 1
	s = fK
	p = fL
	q = c
	t = fM
	goto c
b9:
	if dT < 4 {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	Aj = m.G1
	Ak = m.G34
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	Am = m.Env.PyErr_Format(m, Al, Aj+107293, b+112)
	a = m.M
	aR = 126
	aS = bb
	goto d
fX:
	qo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qo == 3 {
		goto f2
	}
	dT = qo
	goto b9
f5:
	iy = 0
	qp = 126
	if dT < iy {
		aR = qp
		aS = iy
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dT
	qq = m.G1
	if dT == 1 {
		goto f6
	}
	qr = 29282
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qq + qr
	An = m.G34
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	Ap = m.Env.PyErr_Format(m, Ao, qq+56032, b+128)
	a = m.M
	aR = qp
	aS = iy
	goto d
f6:
	qr = 107829
	goto f7
f1:
	Aq = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(Ar)+112))
	fO = m.T0[fN].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	if fO == 0 {
		qv = 0
		iM = qv
		iN = Aq + 29282
		iO = qv
		goto aB
	}
	As = m.G1
	fP = m.T0[fN].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	if fP == 0 {
		iM = 0
		iN = As + 107829
		iO = 1
		goto aB
	}
	At = m.G1
	iz = m.T0[fN].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	if iz == 0 {
		iM = fP
		iN = At + 29282
		iO = 2
		goto aB
	}
	qw = 0
	Au = m.T0[fN].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	Av = Fn1257(m, Au, 3)
	a = m.M
	if !(qw <= Av) {
		cA = 0
		bv = fP
		cQ = e
		cR = h
		cS = 126
		cT = aA
		cU = n
		cV = cA
		cW = iz
		cX = fO
		cY = k
		cZ = c
		c0 = l
		c1 = d
		c2 = g
		c3 = j
		c4 = qw
		c5 = cA
		c6 = cA
		c7 = cA
		c8 = cA
		c9 = cA
		goto o
	}
	qx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < qx {
		goto aC
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = qy
	if qy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto aC
f:
	f9 = 0
	R = h
	S = bp
	T = bq
	U = f9
	V = i
	W = l
	X = d
	Y = f9
	Z = f9
	aa = f9
	ab = k
	ac = g
	goto b
ca:
	ru = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ru {
		goto cb
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = rv
	if rv != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cb:
	Bf = Fn1258(m)
	a = m.M
	if Bf != 0 {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rt
	rw = m.G1
	if bH != 0 {
		goto f9
	}
	rx = 29282
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rw + rx
	Bg = m.G34
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	Bi = m.Env.PyErr_Format(m, Bh, rw+56032, b+96)
	a = m.M
f8:
	f8 = 0
	st = 131
	su = f8
	sv = bH
	sw = k
	sx = i
	sy = l
	sz = g
	sA = 0
	sB = f8
	sC = f8
	sD = f8
	goto b4
aD:
	rr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < rr {
		goto cc
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = rs
	if rs != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cc:
	Ba = Fn1258(m)
	a = m.M
	if Ba != 0 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iJ
	Bb = m.G1
	Bc = m.G34
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	Be = m.Env.PyErr_Format(m, Bd, Bb+56032, b+48)
	a = m.M
gb:
	dX = 0
	bR = e
	bS = h
	bT = 134
	bU = dX
	bV = n
	bW = iL
	bX = f6
	bY = k
	bZ = i
	b0 = l
	b1 = d
	b2 = g
	b3 = j
	b4 = 0
	b5 = dX
	b6 = dX
	b7 = dX
	b8 = dX
	goto p
aE:
	s = f6
	p = f7
	q = i
	t = iI
	goto c
cd:
	jj = rq
	jk = i
	jl = l
	jm = 0
	jn = k
	goto as
fp:
	fR = 0
	cB = Fn1235(m, c, fR, fR)
	a = m.M
	if cB == fR {
		aR = qz
		aS = fR
		goto d
	}
	qA = 0
	Ax = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[24])))
	qB = m.Env.PySequence_Contains(m, cB, Ay)
	a = m.M
	if !(qA <= qB) {
		cC = 0
		jB = h
		jC = 127
		jD = cC
		jE = cB
		jF = qA
		jG = k
		jH = c
		jI = l
		jJ = d
		jK = cC
		jL = g
		jM = cC
		jN = cC
		jO = cC
		jP = cC
		goto am
	}
	qC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qC {
		goto ce
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qD
	if qD != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ce:
	if qB != 1 {
		goto fq
	}
	fS = 0
	qE = 129
	bl = Fn1235(m, c, fS, fS)
	a = m.M
	if bl == fS {
		aR = qE
		aS = fS
		goto d
	}
	qF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < qF {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = qF + 1
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bl
	qG = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Az
	bm = 0
	AA = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[0])))
	i = m.Env.PyObject_VectorcallMethod(m, AA, b+328, int32(-2147483646), bm)
	a = m.M
	Fn1179(m, bl)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < qH {
		goto cf
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = qI
	if qI != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cf:
	if i == 0 {
		aR = qE
		aS = bm
		goto d
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qJ {
		goto cg
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = qK
	if qK != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cg:
	fT = 0
	AB = m.Env.PyObject_Size(m, i)
	a = m.M
	switch AB + 1 {
	case 0:
		ad = e
		ae = h
		af = 130
		ag = bm
		ah = n
		ai = j
		aj = fT
		ak = i
		al = l
		am = d
		an = fT
		ao = fT
		ap = fT
		aq = k
		ar = g
		goto a
	default:
	case 3:
		goto gd
	}
	fY = 0
	AS = m.Env.PyObject_Size(m, i)
	a = m.M
	switch AS + 1 {
	case 0:
		ad = e
		ae = h
		af = 133
		ag = bm
		ah = n
		ai = j
		aj = fY
		ak = i
		al = l
		am = d
		an = fY
		ao = fY
		ap = fY
		aq = k
		ar = g
		goto a
	default:
	case 4:
		goto ge
	}
	rj = m.G5
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	if 1073741823 < rk {
		rq = rj
		goto cd
	}
	rl = m.G5
	*(*int32)(unsafe.Add(a, uint32(rl))) = rk + 1
	rq = rl
	goto cd
gd:
	qL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	AC = m.G13
	if qL == AC {
		goto gf
	}
	AD = m.G11
	if qL != AD {
		goto gg
	}
	qM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if qM != 2 {
		dU = qM
		goto ch
	}
	qN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(qN)))
	qO = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < qO {
		qP = qN
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = qO + 1
	AE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	qP = AE
gh:
	fV = *(*int32)(unsafe.Add(a, uint32(qP)+4))
	qQ = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < qQ {
		bn = fU
		bo = fV
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = qQ + 1
	bn = fU
	bo = fV
l:
	AP = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[8])))
	q0 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if q0 <= 1073741823 {
		goto gi
	}
	s = bn
	p = bo
	q = i
	t = iC
	goto c
gg:
	aJ = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if aJ != 0 {
		goto gj
	}
	bp = 131
	bq = bm
	goto f
gk:
	fW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	qV = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < qV {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = qV + 1
gl:
	fX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	qW = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < qW {
		bn = fW
		bo = fX
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = qW + 1
	bn = fW
	bo = fX
	goto l
ch:
	if dU < 3 {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	AF = m.G1
	AG = m.G34
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	AI = m.Env.PyErr_Format(m, AH, AF+107293, b+64)
	a = m.M
	bp = 131
	bq = bm
	goto f
gf:
	qR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if qR == 2 {
		goto gk
	}
	dU = qR
	goto ch
gm:
	iA = 0
	qS = 131
	if dU < iA {
		bp = qS
		bq = iA
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dU
	qT = m.G1
	if dU == 1 {
		goto gn
	}
	qU = 29282
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qT + qU
	AJ = m.G34
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)))
	AL = m.Env.PyErr_Format(m, AK, qT+56032, b+80)
	a = m.M
	bp = qS
	bq = iA
	goto f
gn:
	qU = 107829
	goto gp
gj:
	AM = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(AM)+112))
	bH = m.T0[iB].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	if bH == 0 {
		rt = 0
		goto ca
	}
	dV = m.T0[iB].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	if dV == 0 {
		rt = 1
		goto ca
	}
	qX = 0
	AN = m.T0[iB].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	AO = Fn1257(m, AN, 2)
	a = m.M
	if !(qX <= AO) {
		tF = aJ
		tG = 131
		tH = bH
		tI = dV
		tJ = i
		tK = qX
		goto bY
	}
	qY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qY {
		bn = bH
		bo = dV
		goto l
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qZ
	if qZ != 0 {
		bn = bH
		bo = dV
		goto l
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	bn = bH
	bo = dV
	goto l
gi:
	*(*int32)(unsafe.Add(a, uint32(iC))) = q0 + 1
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[8])))
	s = bn
	p = bo
	q = i
	t = AR
	goto c
ge:
	q1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	AT = m.G13
	if q1 == AT {
		goto gq
	}
	AU = m.G11
	if q1 != AU {
		goto gr
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q2 != 3 {
		dW = q2
		goto ci
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(q3)))
	q4 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < q4 {
		iD = q3
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = q4 + 1
	AV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	iD = AV
gs:
	f0 = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	q5 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < q5 {
		q6 = iD
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = q5 + 1
	AW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q6 = AW
gt:
	f1 = *(*int32)(unsafe.Add(a, uint32(q6)+8))
	q7 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < q7 {
		iF = fZ
		iG = f0
		iH = f1
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = q7 + 1
	s = fZ
	p = f0
	q = i
	t = f1
	goto c
gr:
	aB = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if aB != 0 {
		goto gu
	}
	bp = 134
	bq = bm
	goto f
aF:
	s = iF
	p = iG
	q = i
	t = iH
	goto c
gv:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	rc = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < rc {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = rc + 1
gw:
	f3 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	rd = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < rd {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = rd + 1
gx:
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	re = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < re {
		iF = f2
		iG = f3
		iH = f4
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = re + 1
	iF = f2
	iG = f3
	iH = f4
	goto aF
ci:
	if dW < 4 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	AX = m.G1
	AY = m.G34
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)))
	A0 = m.Env.PyErr_Format(m, AZ, AX+107293, b+16)
	a = m.M
	bp = 134
	bq = bm
	goto f
gq:
	q8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q8 == 3 {
		goto gv
	}
	dW = q8
	goto ci
gy:
	iE = 0
	q9 = 134
	if dW < iE {
		bp = q9
		bq = iE
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dW
	ra = m.G1
	if dW == 1 {
		goto gz
	}
	rb = 29282
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ra + rb
	A1 = m.G34
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	A3 = m.Env.PyErr_Format(m, A2, ra+56032, b+32)
	a = m.M
	bp = q9
	bq = iE
	goto f
gz:
	rb = 107829
	goto gA
gu:
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(A5)+112))
	f6 = m.T0[f5].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	if f6 == 0 {
		rf = 0
		iJ = A4 + 29282
		iK = rf
		iL = rf
		goto aD
	}
	A6 = m.G1
	f7 = m.T0[f5].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	if f7 == 0 {
		iJ = A6 + 107829
		iK = 1
		iL = 0
		goto aD
	}
	A7 = m.G1
	iI = m.T0[f5].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	if iI == 0 {
		iJ = A7 + 29282
		iK = 2
		iL = f7
		goto aD
	}
	rg = 0
	A8 = m.T0[f5].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	A9 = Fn1257(m, A8, 3)
	a = m.M
	if !(rg <= A9) {
		cD = 0
		bv = iI
		cQ = e
		cR = h
		cS = 134
		cT = aB
		cU = n
		cV = cD
		cW = f7
		cX = f6
		cY = k
		cZ = i
		c0 = l
		c1 = d
		c2 = g
		c3 = j
		c4 = rg
		c5 = cD
		c6 = cD
		c7 = cD
		c8 = cD
		c9 = cD
		goto o
	}
	rh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < rh {
		goto aE
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ri
	if ri != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto aE
f9:
	rx = 107829
	goto ga
cj:
	if 1073741823 < iP {
		G = ga
		goto ay
	}
	rE = iP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = rE
	if rE != 0 {
		G = ga
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	G = ga
	goto ay
fA:
	rD = m.Env.PyNumber_Long(m, l)
	a = m.M
	if rD != 0 {
		goto gB
	}
	gn = 140
	d1 = l
	d2 = s
	d3 = p
	d4 = g
	goto E
fB:
	rC = rB + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = rC
	ga = l
	iP = rC
	goto cj
gB:
	Bq = *(*int32)(unsafe.Add(a, uint32(l)))
	ga = rD
	iP = Bq
	goto cj
fC:
	rH = m.Env.PyNumber_Long(m, g)
	a = m.M
	if rH == 0 {
		tz = 141
		tA = g
		goto bZ
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(g)))
	iQ = Bt
	rI = rH
	goto fE
ck:
	if 1073741823 < iR {
		B = gb
		goto az
	}
	rN = iR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = rN
	if rN != 0 {
		B = gb
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	B = gb
	goto az
fF:
	rM = m.Env.PyNumber_Long(m, s)
	a = m.M
	if rM != 0 {
		goto gC
	}
	tz = 142
	tA = H
	goto bZ
fG:
	rL = rK + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = rL
	iR = rL
	gb = s
	goto ck
gC:
	Bw = *(*int32)(unsafe.Add(a, uint32(s)))
	iR = Bw
	gb = rM
	goto ck
cl:
	if 1073741823 < iS {
		I = gc
		goto aA
	}
	rR = iS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = rR
	if rR != 0 {
		I = gc
		goto aA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = gc
	goto aA
fH:
	rQ = m.Env.PyNumber_Long(m, p)
	a = m.M
	if rQ != 0 {
		goto gD
	}
	gn = 143
	d1 = G
	d2 = B
	d3 = p
	d4 = H
	goto E
fI:
	rP = rO + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = rP
	iS = rP
	gc = p
	goto cl
gD:
	Bz = *(*int32)(unsafe.Add(a, uint32(p)))
	iS = Bz
	gc = rQ
	goto cl
fJ:
	rU = m.Env.PyNumber_Long(m, t)
	a = m.M
	if rU == 0 {
		gn = 144
		d1 = G
		d2 = B
		d3 = I
		d4 = H
		goto E
	}
	BC = *(*int32)(unsafe.Add(a, uint32(t)))
	iT = BC
	rV = rU
	goto fL
fM:
	if rX != 0 {
		goto gE
	}
	J = G
u:
	BO = m.G5
	r4 = *(*int32)(unsafe.Add(a, uint32(BO)))
	if 1073741823 < r4 {
		goto gF
	}
	BP = m.G5
	*(*int32)(unsafe.Add(a, uint32(BP))) = r4 + 1
gF:
	r5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r5 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r5 + 1
gG:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[25])))
	v = m.Env.PyObject_VectorcallMethod(m, BR, b+328, int32(-2147483647), gg)
	a = m.M
	Fn1179(m, k)
	a = m.M
	BS = m.G5
	if v != 0 {
		goto gH
	}
	R = h
	S = 161
	T = gg
	U = BS
	V = q
	W = J
	X = d
	Y = B
	Z = I
	aa = as
	ab = k
	ac = H
	goto b
gE:
	gd = 0
	BI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[26])))
	rY = Fn1253(m, G, BJ)
	a = m.M
	if !(gd <= rY) {
		gl = 155
		gm = gd
		goto F
	}
	if rY == 0 {
		goto gI
	}
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[27])))
	ge = Fn1259(m, G, BL, 1900, 1)
	a = m.M
	if ge != 0 {
		goto gJ
	}
	gl = 156
	gm = gd
	goto F
cm:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	J = r3
	goto u
gI:
	BM = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[28])))
	gf = Fn1259(m, G, BN, 2000, 1)
	a = m.M
	if gf != 0 {
		goto gK
	}
	gl = 159
	gm = gd
	goto F
gJ:
	rZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < rZ {
		J = ge
		goto u
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = r0
	if r0 == 0 {
		r3 = ge
		goto cm
	}
	J = ge
	goto u
gK:
	r1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < r1 {
		J = gf
		goto u
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = r2
	if r2 != 0 {
		J = gf
		goto u
	}
	r3 = gf
	goto cm
gH:
	r6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r6 {
		goto cn
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = r7
	if r7 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cn:
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[29])))
	BV = m.G5
	cF = Fn1190(m, BU)
	a = m.M
	if cF == 0 {
		bJ = 162
		bK = gg
		bL = BV
		goto h
	}
	r8 = 0
	r9 = m.Env.PySequence_Contains(m, cF, v)
	a = m.M
	BW = m.G5
	if !(r8 <= r9) {
		tq = cF
		tr = 162
		ts = BW
		tt = r8
		goto b1
	}
	sa = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < sa {
		goto co
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = sb
	if sb != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
co:
	if r9 != 1 {
		goto gL
	}
	BX = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[29])))
	BZ = m.G5
	cG = Fn1190(m, BY)
	a = m.M
	if cG != 0 {
		goto gM
	}
	bJ = 163
	bK = 0
	bL = BZ
	goto h
gL:
	cH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1262(m, cH, b+336, b+340, b+344)
	a = m.M
	B4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	B5 = m.G27
	if B4 != B5 {
		goto gN
	}
	sg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < sg {
		iU = v
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = sg + 1
	iU = v
cp:
	Ch = m.G5
	sl = *(*int32)(unsafe.Add(a, uint32(Ch)))
	if 1073741823 < sl {
		goto cq
	}
	Ci = m.G5
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(Ci))) = sm
	if sm != 0 {
		goto cq
	}
	Cj = m.G5
	m.Env.X_Py_Dealloc(m, Cj)
	a = m.M
cq:
	Ck = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn1179(m, Ck)
	a = m.M
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = iV
	Cl = *(*int32)(unsafe.Add(a, uint32(b)+340))
	Fn1179(m, Cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = iV
	Cm = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Fn1179(m, Cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iV
	a1 = iU
gO:
	iW = 0
	sn = 169
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[8])))
	so = Fn1267(m, a1, Co, iW)
	a = m.M
	if so < iW {
		je = sn
		jf = iW
		jg = a1
		goto aw
	}
	if so != 0 {
		goto gP
	}
	at = a1
	goto t
gM:
	B0 = m.G5
	gh = Fn1264(m, cG, v)
	a = m.M
	if gh == 0 {
		tq = cG
		tr = 163
		ts = B0
		tt = 0
		goto b1
	}
	sc = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < sc {
		goto cr
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = sd
	if sd != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cr:
	B1 = m.G5
	se = *(*int32)(unsafe.Add(a, uint32(B1)))
	if 1073741823 < se {
		at = gh
		goto t
	}
	B2 = m.G5
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(B2))) = sf
	if sf != 0 {
		at = gh
		goto t
	}
	B3 = m.G5
	m.Env.X_Py_Dealloc(m, B3)
	a = m.M
	at = gh
	goto t
gN:
	sh = m.Env.PyNumber_Long(m, v)
	a = m.M
	if sh != 0 {
		iU = sh
		goto cp
	}
	br = 0
	Fn1179(m, br)
	a = m.M
	Fn1179(m, br)
	a = m.M
	Fn1179(m, br)
	a = m.M
	Fn1179(m, br)
	a = m.M
	Fn1179(m, br)
	a = m.M
	Fn1179(m, br)
	a = m.M
	B6 = m.G34
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	B8 = Fn1265(m, cH, B7)
	a = m.M
	if B8 == br {
		goto gQ
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cH)+88))
	si = 0
	*(*int32)(unsafe.Add(a, uint32(cH)+88)) = si
	if gi == si {
		goto aG
	}
	sj = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < sj {
		goto aG
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = sk
	if sk != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
aG:
	B9 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Ca = *(*int32)(unsafe.Add(a, uint32(b)+340))
	Cb = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Fn1266(m, cH, B9, Ca, Cb)
	a = m.M
	Cc = m.G5
	a1 = Cc
	goto gO
gQ:
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Ce = *(*int32)(unsafe.Add(a, uint32(b)+340))
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Fn1266(m, cH, Cd, Ce, Cf)
	a = m.M
	Cg = m.G5
	bJ = 166
	bK = br
	bL = Cg
	goto h
gP:
	sp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < sp {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = sp + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	sq = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Cp
	iX = 0
	Cq = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[30])))
	a2 = m.Env.PyObject_VectorcallMethod(m, Cq, b+328, int32(-2147483646), iX)
	a = m.M
	Fn1179(m, v)
	a = m.M
	if a2 == iX {
		je = sn
		jf = iX
		jg = a1
		goto aw
	}
	Cr = m.G26
	if a2 == Cr {
		goto cs
	}
	Cs = m.G14
	if a2 == Cs {
		goto cs
	}
	Ct = m.G5
	if a2 != Ct {
		goto gS
	}
cs:
	Cu = m.G26
	sF = base.B2i32(a2 == Cu)
	goto b2
gS:
	sr = 0
	ss = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if sr <= ss {
		sF = ss
		goto b2
	}
	st = 169
	su = sr
	sv = a2
	sw = v
	sx = q
	sy = J
	sz = H
	sA = B
	sB = a1
	sC = as
	sD = I
	goto b4
fz:
	Cv = m.G5
	sI = *(*int32)(unsafe.Add(a, uint32(Cv)))
	if 1073741823 < sI {
		goto gT
	}
	Cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cw))) = sI + 1
gT:
	sJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	Cx = m.G5
	iY = 0
	if 1073741823 < sJ {
		bI = iY
		Q = Cx
		goto i
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = sK
	Cy = m.G5
	if sK != 0 {
		bI = iY
		Q = Cy
		goto i
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	Cz = m.G5
	bI = iY
	Q = Cz
	goto i
ct:
	tp = 0
	jB = h
	jC = 178
	jD = aK
	jE = to
	jF = tp
	jG = v
	jH = q
	jI = J
	jJ = d
	jK = B
	jL = H
	jM = tp
	jN = aC
	jO = as
	jP = I
	goto am
fx:
	sO = 0
	CC = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[8])))
	sP = Fn1263(m, Q, CD)
	a = m.M
	if !(sO <= sP) {
		bJ = 173
		bK = sO
		bL = Q
		goto h
	}
	if sP == 0 {
		goto gU
	}
	CE = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[14])))
	sQ = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < sQ {
		dZ = i0
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = sQ + 1
	CF = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[14])))
	dZ = CG
gV:
	gj = m.Env.PyNumber_Negative(m, Q)
	a = m.M
	if gj != 0 {
		goto gW
	}
	bJ = 175
	bK = dZ
	bL = Q
	goto h
G:
	CK = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[22])))
	cI = Fn1268(m, aC, CL)
	a = m.M
	if cI != 0 {
		goto gX
	}
	je = 178
	jf = aK
	jg = aC
	goto aw
gU:
	CH = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[9])))
	sT = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < sT {
		sU = i1
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = sT + 1
	CI = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[9])))
	sU = CJ
gY:
	aK = sU
	aC = Q
	goto G
gW:
	sR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < sR {
		aK = dZ
		aC = gj
		goto G
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = sS
	if sS != 0 {
		aK = dZ
		aC = gj
		goto G
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aK = dZ
	aC = gj
	goto G
gX:
	CM = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[31])))
	bs = Fn1269(m, cI, CN, 3600)
	a = m.M
	if bs == 0 {
		to = cI
		goto ct
	}
	sV = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < sV {
		goto cu
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = sW
	if sW != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cu:
	i2 = 178
	sX = 0
	CO = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[22])))
	cJ = Fn1270(m, aC, CP)
	a = m.M
	if cJ == 0 {
		tu = bs
		tv = i2
		tw = aC
		tx = aK
		ty = sX
		goto b0
	}
	CQ = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[32])))
	cK = Fn1269(m, cJ, CR, 60)
	a = m.M
	if cK == 0 {
		kc = bs
		kd = e
		ke = h
		kf = i2
		kg = n
		kh = cJ
		ki = 0
		kj = v
		kk = q
		kl = J
		km = d
		kn = H
		ko = j
		kp = B
		kq = I
		kr = as
		ks = aC
		kt = aK
		ku = sX
		goto ac
	}
	sY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < sY {
		goto cv
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = sZ
	if sZ != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cv:
	s0 = 0
	cL = Fn1251(m, bs, cK, s0)
	a = m.M
	if cL == 0 {
		vg = bs
		vh = e
		vi = h
		vj = i2
		vk = n
		vl = cK
		vm = v
		vn = q
		vo = J
		vp = d
		vq = H
		vr = j
		vs = B
		vt = I
		vu = as
		vv = aC
		vw = aK
		vx = s0
		goto aU
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < s1 {
		goto cw
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = s2
	if s2 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cw:
	s3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < s3 {
		goto cx
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = s4
	if s4 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cx:
	gk = Fn1271(m, aK, cL)
	a = m.M
	if gk == 0 {
		to = cL
		goto ct
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < s5 {
		goto cy
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = s6
	if s6 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cy:
	s7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < s7 {
		d0 = aK
		bt = gk
		goto ax
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = s8
	if s8 != 0 {
		d0 = aK
		bt = gk
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d0 = aK
	bt = gk
	goto ax
fy:
	s9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < s9 {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = s9 + 1
gZ:
	ta = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(ta))) = J
	tb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < tb {
		i3 = ta
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = tb + 1
	CS = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	i3 = CS
g0:
	*(*int32)(unsafe.Add(a, uint32(i3)+4)) = d
	tc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < tc {
		i4 = i3
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = tc + 1
	CT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	i4 = CT
g1:
	*(*int32)(unsafe.Add(a, uint32(i4)+8)) = H
	td = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < td {
		i5 = i4
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = td + 1
	CU = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	i5 = CU
g2:
	*(*int32)(unsafe.Add(a, uint32(i5)+12)) = B
	te = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < te {
		i6 = i5
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = te + 1
	CV = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	i6 = CV
g3:
	*(*int32)(unsafe.Add(a, uint32(i6)+16)) = I
	tf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < tf {
		i7 = i6
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = tf + 1
	CW = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	i7 = CW
g4:
	*(*int32)(unsafe.Add(a, uint32(i7)+20)) = as
	CX = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[8])))
	tg = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < tg {
		i9 = i7
		th = i8
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = tg + 1
	CY = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[8])))
	C0 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	i9 = C0
	th = CZ
g5:
	*(*int32)(unsafe.Add(a, uint32(i9)+24)) = th
	C1 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[9])))
	ti = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < ti {
		jb = i9
		tj = ja
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = ti + 1
	C2 = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[9])))
	C4 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	jb = C4
	tj = C3
g6:
	*(*int32)(unsafe.Add(a, uint32(jb)+28)) = tj
	C5 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[14])))
	tk = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < tk {
		jd = jb
		tl = jc
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = tk + 1
	C6 = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[14])))
	C8 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	jd = C8
	tl = C7
g7:
	*(*int32)(unsafe.Add(a, uint32(jd)+32)) = tl
	tm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < tm {
		tn = jd
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = tm + 1
	C9 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	tn = C9
g8:
	*(*int32)(unsafe.Add(a, uint32(tn)+36)) = bt
	Fn1179(m, 0)
	a = m.M
	uv = h
	uw = aL
	ux = d0
	uy = bt
	uz = v
	uA = q
	uB = J
	uC = d
	uD = B
	uE = I
	uF = as
	uG = H
	goto bo
fv:
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Dk = *(*int32)(unsafe.Add(a, uint32(b)+340))
	Dl = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn1266(m, cE, Dj, Dk, Dl)
	a = m.M
	R = h
	S = gn
	T = bu
	U = 0
	V = q
	W = d1
	X = d
	Y = d2
	Z = d3
	aa = t
	ab = k
	ac = d4
	goto b
ft:
	tP = 107829
	goto fu
}
func Fn4999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, IW, b, c, ak, cQ, IX, IY, nI, gO, IZ, I0, I1, eg, I2, I3 int32
	var nJ, I4, nK, I5, I6, aM, nL, nM, nN, I7, I8, eh, nO, nP, gP, nQ int32
	var nR, nS, I9, Ja, Jb, Jc, cd, Jd, nT, nU, nV, Je, Jf, gQ, Jg, Jh int32
	var Ji, nW, gR, Jj, nX, Jk, Jl, aN, nY, nZ, n0, Jm, Jn, gS, n1, n2 int32
	var gT, n3, n4, n5, Jo, Jp, Jq, Jr, ce, Js, n6, n7, n8, Jt, Ju, gU int32
	var Jv, Jw, gV, n9, Jx, cR, oa, Jy, ob, oc, cf, od, Jz, JA, oe, JB int32
	var JC, by, JD, JE, gW, gX, of, og, oh, oi, gY, cS, oj, ok, ol, om int32
	var on, oo, gZ, g0, op, oq, JF, or, g1, JG, os, JH, JI, bR, ot, JJ int32
	var JK, JL, ou, ov, JM, ow, g2, JN, ox, JO, JP, JQ, JR, oy, oz, JS int32
	var JT, oA, g3, oB, oC, JU, JV, oD, g4, oE, oF, JW, oG, g5, JX, oH int32
	var JY, JZ, al, oI, J0, J1, oJ, oK, oL, oM, ei, J2, oN, J3, g6, ej int32
	var ek, el, oO, oP, g7, J4, J5, oQ, oR, oS, J6, J7, oT, oU, g8, J8 int32
	var J9, oV, g9, oW, ha, Ka, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6 int32
	var o7, o8, o9, pa, em, Kb, Kc, Kd, pb, Ke, pc, Kf, Kg, pd, pe, pf int32
	var pg, Kh, Ki, ph, pi, pj, Kj, Kk, pk, hb, pl, hc, Kl, pm, pn, po int32
	var pp, pq, en, pr, ps, pt, pu, pv, pw, px, py, eo, Km, Kn, Ko, pz int32
	var Kp, pA, Kq, Kr, pB, pC, pD, pE, Ks, Kt, pF, pG, hd, he, hf, J int32
	var K, e, L, l, N, O, P, Q, R, S, T, U, V, W, X, i int32
	var H, A, ae, ac, hg, as, at, aT, ad, hh, cg, au, av, aU, a1, Ku int32
	var Kv, pH, Kw, hi, pI, hj, pJ, hk, pK, hl, pL, pM, Kx, Ky, Kz, pN int32
	var pO, KA, KB, hm, KC, KD, cT, pP, KE, KF, hn, ho, pQ, pR, hp, hq int32
	var hr, pS, pT, ep, eq, KG, KH, KI, KJ, KK, KL, hs, KM, pU, KN, ht int32
	var pV, pW, er, KO, pX, KP, KQ, pY, pZ, KR, p0, hu, KS, p1, KT, KU int32
	var hv, p2, hw, KV, p3, hx, KW, p4, KX, KY, ch, hy, hz, KZ, K0, hA int32
	var hB, p5, p6, hC, hD, hE, p7, p8, es, et, K1, K2, K3, p9, Y, K4 int32
	var hF, qa, qb, qc, qd, hG, qe, qf, qg, qh, K5, K6, qi, qj, hH, qk int32
	var K7, ql, hI, qm, qn, cU, K8, K9, La, Lb, hJ, qo, qp, qq, Lc, Ld int32
	var Le, hK, qr, hL, qs, qt, hM, cV, qu, qv, qw, qx, qy, qz, Lf, hN int32
	var hO, Lg, hP, qA, Lh, Li, Lj, hQ, qB, qC, eu, Lk, qD, Ll, Lm, qE int32
	var qF, Ln, qG, hR, Lo, qH, Lp, Lq, hS, qI, Lr, qJ, hT, Ls, qK, Lt int32
	var Lu, hU, hV, Lv, Lw, hW, cW, qL, qM, hX, hY, hZ, qN, qO, ev, cX int32
	var ew, Lx, Ly, Lz, Z, h0, qP, qQ, h1, qR, qS, h2, qT, qU, qV, qW int32
	var LA, LB, qX, qY, h3, qZ, LC, q0, h4, q1, q2, cY, LD, LE, LF, LG int32
	var h5, q3, q4, q5, LH, LI, LJ, h6, q6, h7, q7, q8, q9, ra, rb, rc int32
	var rd, LK, h8, h9, LL, re, rf, LM, LN, LO, ia, rg, rh, LP, LQ, ib int32
	var LR, LS, ri, rj, LT, rk, ic, LU, rl, LV, LW, id, rm, LX, rn, ie int32
	var LY, ro, LZ, L0, ci, ig, Ma, Mb, ih, ii, rp, rq, ij, ik, il, rr int32
	var rs, ex, ey, Mc, Md, Me, rt, aa, Mf, im, ru, rv, rw, rx, in, ry int32
	var rz, rA, rB, Mg, Mh, rC, rD, io, rE, Mi, rF, ip, rG, rH, cZ, Mj int32
	var Mk, Ml, Mm, iq, rI, rJ, rK, Mn, Mo, Mp, ir, rL, is, rM, rN, it int32
	var c0, rO, rP, rQ, rR, rS, rT, Mq, iu, iv, Mr, iw, rU, Ms, Mt, Mu int32
	var ix, rV, rW, ez, Mv, rX, Mw, Mx, rY, rZ, My, r0, iy, Mz, r1, MA int32
	var MB, iz, r2, MC, r3, iA, MD, r4, ME, MF, iB, iC, MG, MH, iD, c1 int32
	var r5, r6, iE, iF, iG, r7, r8, eA, c2, eB, MI, MJ, MK, ab, iH, r9 int32
	var sa, iI, sb, sc, iJ, sd, se, sf, sg, ML, MM, sh, si, iK, sj, MN int32
	var sk, iL, sl, sm, c3, MO, MP, MQ, MR, iM, sn, so, sp, MS, MT, MU int32
	var iN, sq, iO, sr, ss, st, su, sv, sw, sx, MV, iP, iQ, MW, sy, sz int32
	var MX, MY, MZ, iR, sA, sB, M0, M1, bS, M2, M3, M4, eC, sC, sD, M5 int32
	var M6, M7, eD, sE, sF, M8, M9, Na, eE, sG, sH, Nb, Nc, Nd, eF, sI int32
	var sJ, Ne, Nf, cj, Ng, sK, sL, sM, Nh, Ni, ck, iS, sN, sO, sP, Nj int32
	var sQ, sR, sS, sT, sU, sV, sW, iT, Nk, sX, sY, sZ, Nl, s0, iU, Nm int32
	var s1, Nn, No, a2, s2, Np, Nq, Nr, Ns, eG, s3, Nt, s4, eH, s5, s6 int32
	var Nu, Nv, s7, Nw, s8, iV, Nx, s9, Ny, Nz, iW, iX, NA, NB, iY, c4 int32
	var ta, tb, iZ, i0, i1, tc, td, eI, eJ, cl, NC, ND, NE, NF, bT, te int32
	var NG, NH, i2, tf, tg, th, ti, i3, tj, tk, tl, tm, tn, to, i4, tp int32
	var tq, tr, ts, tt, i5, tu, tv, i6, tw, NI, tx, ty, NJ, NK, NL, tz int32
	var i7, tA, tB, i8, tC, NM, tD, tE, NN, NO, NP, tF, i9, tG, tH, ja int32
	var tI, NQ, tJ, tK, NR, NS, NT, tL, jb, tM, tN, jc, tO, NU, tP, tQ int32
	var NV, NW, NX, aH, aI, aJ, tR, tS, bU, eK, tT, tU, tV, NY, jd, NZ int32
	var c5, tW, tX, N0, N1, N2, tY, je, eL, N3, N4, jf, c6, tZ, t0, jg int32
	var jh, ji, t1, t2, eM, eN, a3, N5, N6, N7, bV, t3, N8, t4, t5, t6 int32
	var t7, t8, jj, t9, ua, ub, uc, jk, eO, ud, ue, N9, uf, jl, Oa, ug int32
	var Ob, Oc, aw, bW, Od, c7, Oe, Of, jm, Og, Oh, Oi, uh, a4, Oj, Ok int32
	var Ol, Om, On, jn, ui, uj, Oo, c8, uk, ul, eP, Op, Oq, um, Or, un int32
	var Os, Ot, ax, uo, c9, up, uq, Ou, Ov, a5, ur, us, ut, uu, uv, uw int32
	var cm, eQ, ux, uy, Ow, jo, Ox, da, uz, uA, Oy, Oz, OA, uB, bX, db int32
	var OB, OC, OD, uC, uD, eR, uE, uF, uG, uH, uI, uJ, uK, uL, eS, uM int32
	var uN, a6, uO, uP, OE, jp, OF, dc, uQ, uR, OG, OH, OI, uS, bz, jq int32
	var jr, dd, OJ, uT, OK, OL, OM, ON, I, uU, uV, uW, uX, js, uY, uZ int32
	var jt, u0, OO, OP, u1, u2, ju, u3, OQ, u4, jv, u5, u6, de, OR, OS int32
	var OT, OU, jw, u7, u8, u9, OV, OW, OX, jx, va, jy, vb, vc, jz, df int32
	var vd, ve, aK, vf, vg, OY, jA, jB, dg, vh, OZ, O0, vi, vj, vk, vl int32
	var dh, eT, O1, vm, vn, eU, vo, vp, vq, O2, vr, jC, O3, vs, O4, O5 int32
	var a7, vt, vu, vv, O6, O7, di, vw, vx, jD, vy, vz, jE, O8, vA, vB int32
	var eV, O9, Pa, vC, vD, dj, Pb, Pc, aO, Pd, vE, jF, Pe, vF, Pf, Pg int32
	var bY, Ph, eW, Pi, Pj, Pk, vG, bA, vH, vI, vJ, Pl, Pm, Pn, vK, dk int32
	var vL, vM, Po, Pp, jG, dl, vN, vO, jH, jI, vP, vQ, bZ, eX, eY, Pq int32
	var vR, dm, Pr, vS, vT, vU, vV, cn, vW, vX, Ps, vY, jJ, Pt, vZ, Pu int32
	var Pv, co, v0, v1, Pw, jK, eZ, v2, v3, v4, v5, Px, Py, Pz, PA, a8 int32
	var PB, v6, jL, PC, v7, PD, PE, b0, v8, PF, PG, v9, wa, wb, wc, wd int32
	var PH, jM, PI, dn, we, wf, PJ, PK, PL, wg, ay, wh, PM, jN, PN, e0 int32
	var wi, wj, PO, PP, PQ, wk, wl, wm, PR, jO, PS, do, wn, wo, PT, PU int32
	var PV, wp, e1, aV, PW, wq, PX, PY, e2, wr, ws, wt, wu, PZ, P0, P1 int32
	var P2, bB, wv, jP, ww, wx, wy, wz, P3, wA, jQ, P4, wB, P5, P6, cp int32
	var wC, P7, P8, dp, dq, wD, wE, jR, jS, wF, wG, e3, bC, b1, e4, wH int32
	var bD, wI, wJ, wK, wL, wM, wN, wO, wP, P9, wQ, jT, Qa, wR, Qb, Qc int32
	var wS, wT, wU, wV, Qd, wW, jU, Qe, wX, Qf, Qg, jV, dr, e5, wY, wZ int32
	var jW, w0, Qh, w1, e6, w2, w3, ds, Qi, Qj, Qk, Ql, w4, w5, w6, Qm int32
	var w7, jX, Qn, w8, Qo, Qp, af, Qq, Qr, Qs, Qt, w9, xa, xb, xc, xd int32
	var Qu, xe, jY, Qv, xf, Qw, Qx, jZ, e7, xg, xh, bE, Qy, Qz, QA, QB int32
	var xi, xj, aW, xk, xl, xm, xn, QC, QD, dt, xo, xp, j0, xq, xr, xs int32
	var j1, j2, xt, xu, QE, xv, j3, QF, xw, QG, QH, j4, e8, xx, xy, xz int32
	var QI, j5, QJ, du, xA, xB, QK, QL, QM, xC, az, QN, xD, j6, QO, xE int32
	var QP, QQ, aX, xF, xG, QR, j7, QS, dv, xH, xI, QT, QU, QV, xJ, j8 int32
	var e9, QW, QX, j9, ka, xK, xL, kb, kc, kd, xM, xN, fa, fb, QY, QZ int32
	var Q0, dw, xO, Q1, xP, Q2, bF, fc, xQ, xR, ke, xS, xT, kf, xU, xV int32
	var xW, Q3, xX, kg, Q4, xY, Q5, xZ, Q6, kh, x0, Q7, x1, ki, Q8, x2 int32
	var Q9, Ra, kj, Rb, Rc, dx, dy, x3, x4, kk, kl, x5, x6, a9, fd, bG int32
	var fe, Rd, Re, Rf, Rg, Rh, dz, x7, Ri, x8, x9, ya, yb, yc, yd, ye int32
	var yf, km, yg, yh, kn, yi, yj, ko, yk, yl, ym, yn, yo, kp, yp, yq int32
	var yr, ys, kq, kr, ks, kt, ku, ba, bb, bc, bd, be, yt, yu, ff, fg int32
	var fh, fi, kv, yv, yw, dA, yx, Rj, kw, Rk, dB, yy, yz, Rl, Rm, Rn int32
	var yA, kx, fj, Ro, Rp, ky, dC, yB, yC, kz, kA, kB, yD, yE, bf, fk int32
	var fl, Rq, Rr, Rs, Rt, Ru, Rv, Rw, dD, yF, Rx, yG, Ry, dE, yH, yI int32
	var kC, yJ, yK, yL, kD, yM, yN, yO, yP, yQ, yR, yS, fm, yT, yU, Rz int32
	var yV, yW, RA, RB, RC, RD, RE, kE, yX, yY, RF, RG, RH, RI, kF, fn int32
	var yZ, y0, y1, fo, y2, y3, y4, fp, y5, y6, y7, y8, fq, y9, za, zb int32
	var zc, zd, ze, RJ, RK, zf, RL, zg, RM, RN, RO, zh, RP, RQ, RR, RS int32
	var bH, zi, zj, kG, zk, zl, zm, zn, RT, fr, zo, zp, fs, zq, zr, zs int32
	var ft, zt, zu, zv, fu, zw, zx, zy, zz, zA, zB, RU, RV, RW, cq, RX int32
	var zC, RY, RZ, R0, zD, R1, R2, R3, R4, bI, zE, zF, zG, zH, zI, zJ int32
	var zK, R5, zL, R6, R7, zM, R8, kH, zN, zO, R9, kI, b2, Sa, zP, kJ int32
	var zQ, kK, zR, Sb, fv, fw, fx, zS, Sc, kL, Sd, fy, zT, zU, Se, Sf int32
	var Sg, zV, zW, zX, Sh, zY, kM, Si, zZ, Sj, Sk, ag, z0, Sl, Sm, Sn int32
	var So, Sp, Sq, Sr, Ss, z1, z2, z3, z4, St, z5, z6, z7, kN, Su, Sv int32
	var kO, dF, z8, z9, kP, kQ, kR, Aa, Ab, bJ, fz, fA, Sw, Sx, Sy, Sz int32
	var Ac, Ad, kS, Ae, Af, Ag, kT, Ah, Ai, Aj, Ak, Al, kU, Am, An, kV int32
	var bK, Ao, fB, Ap, Aq, Ar, SA, As, At, SB, SC, SD, SE, SF, kW, Au int32
	var Av, SG, SH, SI, SJ, kX, fC, Aw, Ax, Ay, fD, Az, AA, AB, fE, AC int32
	var AD, AE, AF, fF, AG, AH, AI, AJ, AK, AL, SK, SL, AM, SM, AN, SN int32
	var SO, SP, AO, SQ, SR, SS, ST, bL, AP, AQ, kY, AR, AS, AT, AU, SU int32
	var fG, AV, AW, b3, SV, SW, SX, AX, SY, SZ, S0, cr, S1, AY, S2, S3 int32
	var S4, AZ, S5, S6, S7, S8, bM, A0, A1, A2, A3, A4, A5, A6, S9, A7 int32
	var Ta, Tb, A8, Tc, kZ, A9, Ba, Td, k0, b4, Te, Bb, k1, Bc, k2, Bd int32
	var Tf, fH, fI, fJ, Tg, Be, k3, Th, Bf, Ti, Tj, bg, Tk, Tl, Tm, Tn int32
	var To, Tp, Tq, Bg, k4, Bh, Bi, k5, Tr, Bj, k6, Bk, Bl, Bm, Ts, Bn int32
	var Bo, k7, Tt, Bp, Tu, Tv, Bq, Tw, Tx, Ty, Tz, Br, k8, Bs, Bt, TA int32
	var Bu, k9, Bv, Bw, Bx, fK, By, Bz, BA, TB, TC, TD, TE, BB, la, TF int32
	var BC, TG, TH, lb, dG, lc, BD, BE, TI, BF, ld, TJ, BG, TK, TL, aP int32
	var TM, TN, TO, TP, BH, BI, BJ, BK, BL, le, BM, TQ, BN, lf, TR, BO int32
	var TS, TT, fL, BP, TU, TV, TW, BQ, cs, fM, BR, BS, lg, BT, BU, lh int32
	var BV, BW, TX, TY, TZ, BX, li, T1, BY, T2, T3, bN, BZ, T4, T5, B0 int32
	var B1, B2, T6, B3, lj, T7, B4, T8, T9, aL, B5, Ua, Ub, Uc, Ud, B6 int32
	var B7, B8, B9, Ca, lk, Ue, Uf, Cb, Ug, Uh, Cc, Cd, Ce, Ui, ll, Uj int32
	var fN, Cf, Cg, Uk, Ul, Um, Ch, Ci, Un, Cj, lm, Uo, Ck, Up, Uq, ct int32
	var fO, ln, Ur, Us, lo, lp, Cl, Cm, lq, lr, ls, Cn, Co, fP, fQ, Ut int32
	var Uu, Cp, aY, fR, Cq, Cr, Cs, Ct, lt, Cu, Cv, fS, Uv, Uw, Ux, Uy int32
	var Cw, Cx, Cy, Cz, CA, fT, Uz, UA, bh, UB, CB, lu, UC, CC, UD, UE int32
	var lv, UF, UG, lw, dH, CD, CE, lx, ly, CF, CG, b5, fU, fV, UH, UI int32
	var CH, aZ, UJ, lz, CI, CJ, CK, CL, UK, UL, UM, UN, CM, CN, CO, CP int32
	var CQ, lA, CR, UO, CS, UP, UQ, CT, lB, UR, CU, US, UT, bO, CV, UU int32
	var UV, CW, CX, CY, lC, CZ, UW, C0, lD, C1, C2, UX, UY, C3, lE, lF int32
	var UZ, C4, lG, U0, C5, U1, U2, lH, lI, U3, U4, lJ, dI, C6, C7, lK int32
	var lL, lM, C8, C9, cu, fW, fX, U5, U6, U7, U8, U9, dJ, Da, Va, Db int32
	var Vb, dK, lN, Dc, Dd, lO, De, Df, lP, Dg, Dh, Di, Dj, Dk, Dl, Dm int32
	var Dn, Vc, fY, Vd, Ve, Do, lQ, Vf, Dp, lR, Vg, Dq, Vh, Vi, lS, lT int32
	var Vj, Vk, lU, lV, Dr, Ds, lW, lX, lY, Dt, Du, fZ, f0, Vl, Vm, Vn int32
	var Dv, aA, Vo, lZ, Dw, Dx, l3, Dy, Dz, bi, Vp, Vq, Vr, Vs, DA, DB int32
	var DC, DD, DE, Vt, f1, dL, Vu, f2, Vv, Vw, cv, DF, DG, Vx, Vy, DH int32
	var l4, Vz, DI, VA, VB, bj, f3, VC, VD, VE, VF, VG, VH, VI, f4, l5 int32
	var DJ, DK, f5, VJ, f6, l6, DL, DM, DN, DO, aQ, DP, VK, VL, VM, DQ int32
	var DR, DS, VN, DT, l7, DU, DV, DW, DX, VO, DY, l8, VP, DZ, VQ, VR int32
	var bk, l9, D0, D1, VS, VT, VU, D2, D3, ma, D4, D5, f7, D6, VV, VW int32
	var cw, VX, VY, VZ, dM, V0, V1, mb, dN, D7, D8, mc, md, me, D9, Ea int32
	var dO, f8, f9, Eb, V2, V3, mf, Ec, Ed, Ee, Ef, Eg, mg, Eh, Ei, mh int32
	var V4, V5, V6, V7, b6, Ej, Ek, dP, V8, El, V9, Wa, Em, b7, Wb, En int32
	var mi, Wc, Eo, Wd, We, ah, Wf, Wg, Wh, Wi, Wj, Wk, Wl, Wm, ga, Ep int32
	var Eq, mj, Wn, gb, Er, Es, Et, bl, mk, Wo, Wp, ml, mm, Eu, Ev, mn int32
	var mo, mp, Ew, Ex, gc, gd, Wq, Wr, Ws, Wt, Wu, Ey, Ez, mq, EA, EB int32
	var mr, EC, ED, ms, EE, EF, EG, EH, Wv, EI, mt, Ww, EJ, Wx, Wy, bm int32
	var mu, EK, Wz, EL, dQ, WA, WB, WC, WD, EM, EN, EO, WE, WF, cx, EP int32
	var WG, WH, WI, dR, WJ, WK, mv, mw, EQ, ER, mx, my, mz, ES, ET, ge int32
	var gf, mA, WL, WM, dS, WN, mB, EU, EV, EW, EX, EY, EZ, E0, WO, WP int32
	var WQ, aB, WR, E1, mC, WS, E2, WT, WU, b8, E3, E4, mD, WV, WW, E5 int32
	var WX, WY, WZ, W0, E6, mE, W1, E7, W2, W3, gg, E8, E9, W4, W5, W6 int32
	var mF, Fa, Fb, W7, W8, Fc, Fd, Fe, W9, Xa, Xb, Ff, Xc, Xd, Xe, cy int32
	var Fg, Fh, a0, Fi, Xf, Xg, Fj, Fk, mG, Fl, Xh, Fm, mH, Fn, Fo, dT int32
	var Xi, Xj, Xk, Xl, mI, Fp, Fq, Fr, Xm, Xn, Xo, mJ, Fs, mK, Ft, Fu int32
	var mL, dU, mM, Fv, Fw, mN, mO, Fx, Fy, mP, Fz, Xp, mQ, mR, Xq, dV int32
	var FA, mS, FB, FC, mT, Xr, FD, FE, Xs, Xt, Xu, FF, Xv, Xw, Xx, mU int32
	var FG, FH, FI, FJ, FK, FL, FM, FN, dW, dX, mV, FO, Xy, Xz, dY, FP int32
	var FQ, cz, FR, XA, XB, XC, FS, FT, FU, XD, dZ, FV, FW, XE, FX, mW int32
	var XF, FY, XG, XH, bn, FZ, XI, XJ, XK, XL, gh, F0, XM, F1, gi, F2 int32
	var F3, XN, F4, mX, XO, F5, XP, XQ, gj, F6, gk, XR, XS, XT, mY, F7 int32
	var F8, XU, F9, mZ, XV, Ga, XW, XX, bo, gl, XY, XZ, X0, X1, Gb, Gc int32
	var X2, Gd, gm, Ge, Gf, X3, X4, m0, X5, Gg, m1, Gh, Gi, Gj, X6, Gk int32
	var m2, X7, Gl, X8, X9, gn, Gm, gp, Ya, Yb, Yc, m3, Gn, Go, Yd, Gp int32
	var m4, Ye, Gq, Yf, Yg, bp, gq, Yh, Yi, Yj, Yk, Gr, Gs, Yl, Gt, gr int32
	var Gu, Gv, m5, Ym, Yn, m6, Gw, Yo, Gx, m7, Gy, Gz, GA, Yp, GB, m8 int32
	var Yq, GC, Yr, Ys, gs, GD, gt, Yt, Yu, Yv, m9, GE, GF, GG, Yw, GH int32
	var na, Yx, GI, Yy, Yz, bq, GJ, YA, YB, YC, YD, gu, GK, YE, GL, gv int32
	var GM, GN, YF, YG, YH, YI, d0, YJ, YK, nb, d1, GO, GP, nc, nd, ne int32
	var GQ, GR, gw, gx, d2, GS, YL, YM, nf, GT, GU, GV, ng, GW, GX, YN int32
	var GY, nh, YO, GZ, YP, YQ, gy, G2, gz, YR, YS, YT, ni, G3, G4, YU int32
	var G6, nj, YV, G7, YW, YX, br, G8, YY, YZ, Y0, Y1, gA, Ha, Y2, Hb int32
	var gB, Hc, Hd, Y3, He, nk, Y4, Hf, Y5, Y6, gC, Hg, gD, Y7, Y8, Y9 int32
	var nl, Hh, Hi, Za, Hj, nm, Zb, Hk, Zc, Zd, bs, Hl, Ze, Zf, Zg, Zh int32
	var gE, Hm, Zi, Hn, gF, Ho, Hp, nn, Hq, Zj, Zk, aR, no, Zl, Zm, bP int32
	var Hr, Hs, Zn, Zo, np, nq, Ht, Hu, Hv, Hw, Hx, gG, cA, Hy, Zp, Zq int32
	var b9, Hz, Zr, HA, HB, HC, HD, Zs, nr, Zt, Zu, ns, nt, HE, HF, HG int32
	var HH, cB, HI, HJ, Zv, Zw, Zx, ca, HK, Zy, Zz, nu, HL, HM, HN, HO int32
	var HP, HQ, ZA, HR, HS, ZB, HT, nv, ZC, HU, ZD, ZE, cb, nw, HV, ZF int32
	var ZG, ZH, HW, HX, nx, HY, HZ, ZI, ZJ, bQ, ZK, ZL, ny, nz, H0, H1 int32
	var H2, H3, cC, gH, H4, H5, ZM, ZN, ZO, ZP, ZQ, ZR, d3, H6, ZS, H7 int32
	var ZT, nA, H8, H9, Ia, Ib, Ic, Id, Ie, If, bt, bu, bv, bw, gI, ZU int32
	var aS, cD, cE, nB, nC, Ig, Ih, cF, cG, cH, cI, cJ, cK, nD, nE, Ii int32
	var Ij, cL, cM, cN, cO, Ik, Il, Im, In, gJ, bx, Io, Ip, Iq, Ir, Is int32
	var ZV, It, Iu, ZW, ZX, ZY, f, g, h, Iv, v, w, Iw, am, an, ao int32
	var Ix, aC, aD, aE, aF, aG, nF, Iy, Iz, n, o, p, q, r, s, t int32
	var u, d4, d5, d6, d7, d8, d9, ea, eb, IA, IB, C, D, IC, ec, j int32
	var k, ID, E, F, B, x, G, y, z, gK, IE, IF, IG, IH, II, IJ int32
	var IK, IL, ap, aq, ai, ar, gL, IM, IN, cP, ed, cc, ee, gM, IO, IP int32
	var ZZ, IQ, ef, gN, aj, Z0, IR, IS int32
	var IT, nG, IU, nH, Z1, Z2, IV int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Lb, Le, LG, LJ, Mm, Mp, MR, MU, NL, NP, NT, NX, OU, OX, WZ, Xb
	_, _, _, _ = Xl, Xo, Xu, ZY
	d = 0
	IW = m.G0
	b = IW - 400
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d
	ak = b + 324
	cQ = b + 320 | 4
	IX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch IX {
	case 0:
		goto fG
	case 1:
		goto fH
	case 2:
		goto fI
	case 3:
		goto fJ
	case 4:
		goto fK
	case 5:
		goto fL
	case 6:
		goto fM
	case 7:
		goto fN
	case 8:
		goto fO
	case 9:
		goto fP
	case 10:
		goto fQ
	case 11:
		goto fR
	case 12:
		goto fS
	case 13:
		goto fT
	default:
		IR = b
		IS = d
	}
fU:
	m.G0 = IR + 400
	return IS
i:
	Z0 = *(*int32)(unsafe.Add(a, uint32(aj)+396))
	IR = aj
	IS = Z0
	goto fU
G:
	*(*int32)(unsafe.Add(a, uint32(ef)+56)) = -1
	Fn4670(m, ef)
	a = m.M
	aj = gN
	goto i
y:
	gM = *(*int32)(unsafe.Add(a, uint32(cc)+384))
	if gM == 0 {
		goto S
	}
	IO = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < IO {
		goto S
	}
	IP = IO + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = IP
	if IP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
S:
	ZZ = *(*int32)(unsafe.Add(a, uint32(ed)+88))
	if ZZ == 0 {
		ef = cP
		gN = cc
		goto G
	}
	Fn4949(m, 0)
	a = m.M
	IQ = m.G1
	Fn4659(m, IQ+27144, ee, IQ+1823)
	a = m.M
	ef = cP
	gN = cc
	goto G
l:
	gL = *(*int32)(unsafe.Add(a, uint32(ai)+388))
	if gL == 0 {
		cP = ap
		ed = aq
		cc = ai
		ee = ar
		goto y
	}
	IM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < IM {
		cP = ap
		ed = aq
		cc = ai
		ee = ar
		goto y
	}
	IN = IM + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = IN
	if IN != 0 {
		cP = ap
		ed = aq
		cc = ai
		ee = ar
		goto y
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	cP = ap
	ed = aq
	cc = ai
	ee = ar
	goto y
e:
	gK = *(*int32)(unsafe.Add(a, uint32(B)+392))
	if gK == 0 {
		goto T
	}
	IE = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < IE {
		goto T
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = IF
	if IF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
T:
	if y == 0 {
		goto U
	}
	IG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < IG {
		goto U
	}
	IH = IG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = IH
	if IH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if x == 0 {
		goto V
	}
	II = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < II {
		goto V
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = IJ
	if IJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	if z == 0 {
		goto W
	}
	IK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < IK {
		goto W
	}
	IL = IK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = IL
	if IL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	ap = E
	aq = F
	ai = B
	ar = G
	goto l
b:
	ID = 0
	E = l0
	F = l1
	B = b
	x = ID
	G = j
	y = k
	z = ID
	goto e
z:
	j = ec
	k = 0
	goto b
f:
	IC = 0
	E = l0
	F = l1
	B = b
	x = C
	G = D
	y = IC
	z = IC
	goto e
X:
	IA = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < IA {
		E = d4
		F = d5
		B = d6
		x = d7
		G = d8
		y = d9
		z = ea
		goto e
	}
	IB = IA + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = IB
	if IB != 0 {
		E = d4
		F = d5
		B = d6
		x = d7
		G = d8
		y = d9
		z = ea
		goto e
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	E = d4
	F = d5
	B = d6
	x = d7
	G = d8
	y = d9
	z = ea
	goto e
c:
	if u == 0 {
		E = n
		F = o
		B = p
		x = q
		G = r
		y = s
		z = t
		goto e
	}
	d4 = n
	d5 = o
	d6 = p
	d7 = q
	d8 = r
	d9 = s
	ea = t
	eb = u
	goto X
m:
	nF = 0
	Iy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Iy {
		n = l0
		o = l1
		p = b
		q = nF
		r = aC
		s = aD
		t = aF
		u = aG
		goto c
	}
	Iz = Iy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Iz
	if Iz != 0 {
		n = l0
		o = l1
		p = b
		q = nF
		r = aC
		s = aD
		t = aF
		u = aG
		goto c
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	n = l0
	o = l1
	p = b
	q = nF
	r = aC
	s = aD
	t = aF
	u = aG
	goto c
j:
	Ix = 0
	aC = am
	aD = Ix
	aE = an
	aF = Ix
	aG = ao
	goto m
d:
	Iw = 0
	n = l0
	o = l1
	p = b
	q = v
	r = w
	s = Iw
	t = Iw
	u = e
	goto c
bn:
	n = l0
	o = l1
	p = b
	q = cm
	r = eQ
	s = a5
	t = 0
	u = e
	goto c
bo:
	n = l0
	o = l1
	p = b
	q = cm
	r = 782
	s = a6
	t = 0
	u = e
	goto c
a:
	Iv = 0
	n = l0
	o = l1
	p = b
	q = Iv
	r = f
	s = Iv
	t = g
	u = h
	goto c
bp:
	Ip = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Ip {
		goto bq
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = Iq
	if Iq != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bq:
	Ir = 0
	Is = 782
	ZV = Fn4931(m)
	a = m.M
	if ZV != 0 {
		f = Is
		g = Ir
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Io
	It = m.G1
	if jB != 0 {
		goto fV
	}
	Iu = 29282
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = It + Iu
	ZW = m.G34
	ZX = *(*int32)(unsafe.Add(a, uint32(ZW)))
	ZY = m.Env.PyErr_Format(m, ZX, It+56032, b+64)
	a = m.M
	f = Is
	g = Ir
	h = e
	goto a
br:
	n = l0
	o = l1
	p = b
	q = 0
	r = 788
	s = bY
	t = aO
	u = e
	goto c
p:
	f = bx
	g = 0
	h = e
	goto a
bs:
	f = 795
	g = bW
	h = e
	goto a
H:
	n = l0
	o = l1
	p = b
	q = 0
	r = 795
	s = ay
	t = gJ
	u = e
	goto c
bt:
	v = dt
	w = 807
	goto d
bu:
	f = 816
	g = Im
	h = In
	goto a
bv:
	f = 851
	g = Ik
	h = Il
	goto a
s:
	Fn4924(m, l1, cM, cO, cN)
	a = m.M
	f = 853
	g = 0
	h = cL
	goto a
I:
	nD = 0
	nE = 853
	Ii = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < Ii {
		f = nE
		g = nD
		h = cJ
		goto a
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = Ij
	if Ij != 0 {
		f = nE
		g = nD
		h = cJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	f = nE
	g = nD
	h = cJ
	goto a
t:
	Fn4924(m, l1, cH, cI, cG)
	a = m.M
	f = 859
	g = 0
	h = cF
	goto a
J:
	nB = 0
	nC = 859
	Ig = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < Ig {
		f = nC
		g = nB
		h = cD
		goto a
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = Ih
	if Ih != 0 {
		f = nC
		g = nB
		h = cD
		goto a
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	f = nC
	g = nB
	h = cD
	goto a
n:
	C = 0
	D = aS
	goto f
fX:
	ZU = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = Id
	Fn4616(m, ZU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	ef = l0
	gN = b
	goto G
q:
	gI = 0
	if bv == gI {
		n = l0
		o = l1
		p = b
		q = gI
		r = bt
		s = bu
		t = gI
		u = bw
		goto c
	}
	aC = bt
	aD = bu
	aE = bv
	aF = gI
	aG = bw
	goto m
bw:
	ZI = m.G1
	ZJ = *(*int32)(unsafe.Add(a, uint32(ZI)+uint32(_consts[33])))
	bQ = Fn4654(m, ZJ)
	a = m.M
	if bQ != 0 {
		goto fY
	}
	C = nn
	D = 916
	goto f
fZ:
	Zn = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	Zo = m.G32
	if Zn == Zo {
		goto f0
	}
	Hx = -2147483648
	gG = 0
	cA = bP
	Hy = b + 324
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gG
	Zp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Zp
	Zq = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[34])))
	if b9 != 0 {
		goto f2
	}
	aC = no
	aD = cA
	aE = aR
	aF = 0
	aG = gG
	goto m
bx:
	am = Hr
	an = Hs
	ao = 0
	goto j
by:
	XE = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[35])))
	mW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	XF = *(*int32)(unsafe.Add(a, uint32(mW)+4))
	FY = *(*int32)(unsafe.Add(a, uint32(XF)+72))
	if FY == 0 {
		goto f3
	}
	XG = m.T0[FY].(func(*base.Module, int32, int32) int32)(m, mW, FX)
	a = m.M
	bn = XG
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bn
	FZ = 900
	if bn == 0 {
		aS = FZ
		goto n
	}
	XI = m.G26
	if bn == XI {
		goto bz
	}
	XJ = m.G14
	if bn == XJ {
		goto bz
	}
	XK = m.G5
	if bn != XK {
		goto f5
	}
bz:
	XL = m.G26
	F1 = base.B2i32(bn != XL)
	gi = bn
f6:
	F2 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < F2 {
		goto bA
	}
	F3 = F2 + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = F3
	if F3 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	if F1 != 0 {
		goto f7
	}
	XN = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[35])))
	mX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	XO = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	F5 = *(*int32)(unsafe.Add(a, uint32(XO)+72))
	if F5 == 0 {
		goto f8
	}
	XP = m.T0[F5].(func(*base.Module, int32, int32) int32)(m, mX, F4)
	a = m.M
	gj = XP
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gj
	F6 = 901
	if gj == 0 {
		aS = F6
		goto n
	}
	gk = 0
	XR = *(*int32)(unsafe.Add(a, uint32(c)+148))
	XS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	XT = m.Env.PyDict_SetItem(m, XR, gj, XS)
	a = m.M
	if XT < gk {
		E = l0
		F = l1
		B = b
		x = gk
		G = F6
		y = gk
		z = gk
		goto e
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+388))
	F7 = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < F7 {
		goto bB
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(mY))) = F8
	if F8 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, mY)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
f7:
	XU = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(XU)+uint32(_consts[36])))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	XV = *(*int32)(unsafe.Add(a, uint32(mZ)+4))
	Ga = *(*int32)(unsafe.Add(a, uint32(XV)+72))
	if Ga == 0 {
		goto ga
	}
	XW = m.T0[Ga].(func(*base.Module, int32, int32) int32)(m, mZ, F9)
	a = m.M
	bo = XW
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bo
	gl = 902
	if bo == 0 {
		aS = gl
		goto n
	}
	XY = m.G26
	if bo == XY {
		goto bC
	}
	XZ = m.G14
	if bo == XZ {
		goto bC
	}
	X0 = m.G5
	if bo != X0 {
		goto gc
	}
bC:
	X1 = m.G26
	Gd = base.B2i32(bo != X1)
	gm = bo
gd:
	Ge = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < Ge {
		goto bD
	}
	Gf = Ge + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = Gf
	if Gf != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	if Gd != 0 {
		goto bE
	}
	X3 = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[37])))
	m0 = Fn4654(m, X4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = m0
	if m0 == 0 {
		ec = gl
		goto z
	}
	X5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Gg = m.Env.PyObject_IsInstance(m, X5, m0)
	a = m.M
	if Gg == -1 {
		ec = gl
		goto z
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Gh = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < Gh {
		goto bF
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = Gi
	if Gi != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
bF:
	Gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Gj
	if Gg == Gj {
		goto bE
	}
	X6 = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[36])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	X7 = *(*int32)(unsafe.Add(a, uint32(m2)+4))
	Gl = *(*int32)(unsafe.Add(a, uint32(X7)+72))
	if Gl == 0 {
		goto ge
	}
	X8 = m.T0[Gl].(func(*base.Module, int32, int32) int32)(m, m2, Gk)
	a = m.M
	gn = X8
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gn
	Gm = 903
	if gn == 0 {
		aS = Gm
		goto n
	}
	gp = 0
	Ya = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Yb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Yc = m.Env.PyDict_SetItem(m, Ya, gn, Yb)
	a = m.M
	if Yc < gp {
		E = l0
		F = l1
		B = b
		x = gp
		G = Gm
		y = gp
		z = gp
		goto e
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Gn = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < Gn {
		goto K
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(m3))) = Go
	if Go == 0 {
		GG = m3
		goto bG
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
bH:
	Yw = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[38])))
	na = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Yx = *(*int32)(unsafe.Add(a, uint32(na)+4))
	GI = *(*int32)(unsafe.Add(a, uint32(Yx)+72))
	if GI == 0 {
		goto gg
	}
	Yy = m.T0[GI].(func(*base.Module, int32, int32) int32)(m, na, GH)
	a = m.M
	bq = Yy
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bq
	GJ = 906
	if bq == 0 {
		ec = GJ
		goto z
	}
	YA = m.G26
	if bq == YA {
		goto bI
	}
	YB = m.G14
	if bq == YB {
		goto bI
	}
	YC = m.G5
	if bq != YC {
		goto gi
	}
bI:
	YD = m.G26
	GL = base.B2i32(bq != YD)
	gv = bq
gj:
	GM = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < GM {
		goto bJ
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = GN
	if GN != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	if GL != 0 {
		goto bK
	}
	YF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	YG = m.G5
	if YF != YG {
		goto bL
	}
	YH = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(YH)+uint32(_consts[39])))
	d0 = Fn4654(m, YI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d0
	if d0 != 0 {
		goto gk
	}
	ap = l0
	aq = l1
	ai = b
	ar = 908
	goto l
Y:
	Fi = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Xf = m.G13
	if Fi == Xf {
		goto gl
	}
	Xg = m.G11
	if Fi != Xg {
		goto gm
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if Fj != 2 {
		dT = Fj
		goto bM
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(Fk)))
	Fl = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < Fl {
		Fm = Fk
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(mG))) = Fl + 1
	Xh = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fm = Xh
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(Fm)+4))
	Fn = *(*int32)(unsafe.Add(a, uint32(mH)))
	if Fn <= 1073741823 {
		Fu = Fn
		mL = mH
		goto bN
	}
	dU = mH
bO:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fv = *(*int32)(unsafe.Add(a, uint32(mM)))
	if Fv <= 1073741823 {
		goto gp
	}
	dW = b + 388
	dX = dU
L:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(dW))) = mV
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dX
	FO = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = FO
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mV
	Xy = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dY = Fn5000(m, Xy+948448, Xz, FO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dY
	if dY != 0 {
		goto gq
	}
	C = mV
	D = 898
	goto f
g:
	i = l2
	H = J
	A = K
	ae = L
	ac = N
	hg = O
	as = P
	at = Q
	aT = R
	ad = S
	hh = T
	cg = U
	au = V
	av = W
	aU = X
h:
	switch H {
	case 0:
		goto gr
	case 1:
		goto gs
	case 2:
		goto gt
	case 3:
		goto gu
	case 4:
		goto gv
	case 5:
		goto gw
	case 6:
		goto gx
	case 7:
		goto gy
	case 8:
		goto gz
	case 9:
		goto gA
	case 10:
		goto gB
	case 11:
		goto gC
	case 12:
		goto gD
	case 13:
		goto gE
	case 14:
		goto gF
	case 15:
		goto gG
	case 16:
		goto gH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	yV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < yV {
		aB = A
		goto o
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = yW
	if yW != 0 {
		aB = A
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aB = A
o:
	WR = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[40])))
	mC = *(*int32)(unsafe.Add(a, uint32(c)+128))
	WS = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	E2 = *(*int32)(unsafe.Add(a, uint32(WS)+72))
	if E2 == 0 {
		goto gI
	}
	WT = m.T0[E2].(func(*base.Module, int32, int32) int32)(m, mC, E1)
	a = m.M
	b8 = WT
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b8
	if b8 != 0 {
		goto gK
	}
	f = 861
	g = 0
	h = e
	goto a
gL:
	J = 14
	K = d
	e = pq
	L = pw
	l = pv
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = ps
	T = d
	U = en
	V = pr
	W = pt
	X = pu
	goto g
gM:
	J = 13
	K = d
	e = hb
	L = pn
	l = pm
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = hc
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
gN:
	J = 7
	K = d
	e = o1
	L = o8
	l = o7
	N = o4
	O = d
	P = o3
	Q = o5
	R = o6
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
gO:
	J = 6
	K = d
	e = g9
	L = oY
	l = oX
	N = ha
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
bP:
	J = 4
	K = d
	e = oU
	L = J8
	l = J9
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
bQ:
	J = 2
	K = d
	e = oP
	L = J4
	l = J5
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
Z:
	J = 1
	K = al
	e = hd
	L = he
	l = hf
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
fT:
	if l2 != 0 {
		goto gP
	}
	C = 0
	D = 893
	goto f
fS:
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	pD = *(*int32)(unsafe.Add(a, uint32(c)+152))
	pE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = pE
	if l2 != 0 {
		goto gQ
	}
	f = 859
	g = pE
	h = pD
	goto a
fR:
	py = *(*int32)(unsafe.Add(a, uint32(c)+152))
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = eo
	Km = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = eo
	Kn = *(*int32)(unsafe.Add(a, uint32(c)+172))
	Ko = *(*int32)(unsafe.Add(a, uint32(c)+168))
	nH = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = nH
	pz = *(*int32)(unsafe.Add(a, uint32(c)+180))
	Kp = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = nH
	pA = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Km
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Ko
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Kn
	Kq = *(*int32)(unsafe.Add(a, uint32(c)+156))
	Kr = *(*int32)(unsafe.Add(a, uint32(c)+160))
	pB = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = nH
	if l2 == eo {
		cF = py
		cG = pz
		cH = pB
		cI = pA
		goto t
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pC {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pC + 1
gR:
	J = 16
	K = d
	e = py
	L = Kq
	l = Kr
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = Kp
	T = d
	U = d
	V = pz
	W = pB
	X = pA
	goto g
fQ:
	pq = *(*int32)(unsafe.Add(a, uint32(c)+152))
	en = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = en
	pr = *(*int32)(unsafe.Add(a, uint32(c)+168))
	ps = *(*int32)(unsafe.Add(a, uint32(c)+164))
	IU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = IU
	pt = *(*int32)(unsafe.Add(a, uint32(c)+176))
	pu = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = IU
	pv = *(*int32)(unsafe.Add(a, uint32(c)+160))
	pw = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if l2 == en {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l2
	px = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < px {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = px + 1
gS:
	J = 15
	K = d
	e = pq
	L = pw
	l = pv
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = ps
	T = d
	U = en
	V = pr
	W = pt
	X = pu
	goto g
fP:
	hb = *(*int32)(unsafe.Add(a, uint32(c)+152))
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = pl
	hc = *(*int32)(unsafe.Add(a, uint32(c)+168))
	Kl = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Kl
	if l2 == pl {
		cD = hb
		cE = hc
		goto J
	}
	pm = *(*int32)(unsafe.Add(a, uint32(c)+160))
	pn = *(*int32)(unsafe.Add(a, uint32(c)+156))
	po = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < po {
		goto gM
	}
	pp = po + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = pp
	J = 12
	K = d
	e = hb
	L = pn
	l = pm
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = hc
	T = pp
	U = d
	V = d
	W = d
	X = d
	goto g
fO:
	pi = *(*int32)(unsafe.Add(a, uint32(c)+152))
	pj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = pj
	if l2 != 0 {
		goto gT
	}
	f = 857
	g = pj
	h = pi
	goto a
fN:
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	pf = *(*int32)(unsafe.Add(a, uint32(c)+152))
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = pg
	if l2 != 0 {
		goto gU
	}
	f = 853
	g = pg
	h = pf
	goto a
fM:
	pa = *(*int32)(unsafe.Add(a, uint32(c)+152))
	em = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = em
	Kb = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = em
	Kc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	Kd = *(*int32)(unsafe.Add(a, uint32(c)+168))
	nG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = nG
	pb = *(*int32)(unsafe.Add(a, uint32(c)+180))
	Ke = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = nG
	pc = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Kb
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Kd
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Kc
	Kf = *(*int32)(unsafe.Add(a, uint32(c)+156))
	Kg = *(*int32)(unsafe.Add(a, uint32(c)+160))
	pd = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = nG
	if l2 == em {
		cL = pa
		cM = pb
		cN = pd
		cO = pc
		goto s
	}
	pe = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pe {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pe + 1
gV:
	J = 9
	K = d
	e = pa
	L = Kf
	l = Kg
	N = Ke
	O = d
	P = pb
	Q = pd
	R = pc
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
fL:
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	IT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = IT
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = IT
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if l2 == o2 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l2
	o9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < o9 {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o9 + 1
gW:
	J = 8
	K = d
	e = o1
	L = o8
	l = o7
	N = o4
	O = d
	P = o3
	Q = o5
	R = o6
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
fK:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	oW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = oW
	ha = *(*int32)(unsafe.Add(a, uint32(c)+168))
	Ka = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Ka
	if l2 == oW {
		cJ = g9
		cK = ha
		goto I
	}
	oX = *(*int32)(unsafe.Add(a, uint32(c)+160))
	oY = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l2
	oZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < oZ {
		goto gO
	}
	o0 = oZ + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = o0
	J = 5
	K = d
	e = g9
	L = oY
	l = oX
	N = ha
	O = o0
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
fJ:
	oU = *(*int32)(unsafe.Add(a, uint32(c)+152))
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = g8
	if l2 == g8 {
		Ik = g8
		Il = oU
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l2
	J8 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	J9 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	oV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < oV {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = oV + 1
	goto bP
fI:
	oR = *(*int32)(unsafe.Add(a, uint32(c)+152))
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = oS
	if l2 != 0 {
		goto gX
	}
	f = 843
	g = oS
	h = oR
	goto a
fH:
	oP = *(*int32)(unsafe.Add(a, uint32(c)+152))
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = g7
	if l2 == g7 {
		Im = g7
		In = oP
		goto bu
	}
	J4 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	J5 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	oQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < oQ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = oQ + 1
	goto bQ
fG:
	IY = m.G5
	if l2 == IY {
		goto gY
	}
	nI = 742
	gO = 0
	if l2 == gO {
		j = nI
		k = gO
		goto b
	}
	IZ = m.G1
	I0 = m.G16
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)))
	m.Env.PyErr_SetString(m, I1, IZ+68759)
	a = m.M
	j = nI
	k = gO
	goto b
gY:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	I2 = m.G5
	if eg == I2 {
		goto gZ
	}
	I3 = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[41])))
	I4 = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(I4)+72))
	if nK == 0 {
		goto g0
	}
	I5 = m.T0[nK].(func(*base.Module, int32, int32) int32)(m, eg, nJ)
	a = m.M
	aM = I5
g1:
	nL = 756
	if aM == 0 {
		ec = nL
		goto z
	}
	nM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nM {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = nM + 1
g2:
	nN = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = I7
	I8 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aM
	eh = 0
	nO = m.Env.PyObject_VectorcallMethod(m, I8, b+320, int32(-2147483646), eh)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nP {
		goto aa
	}
	gP = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gP
	if gP != 0 {
		nR = gP
		goto g3
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nQ {
		goto aa
	}
	nR = nQ
g3:
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nS
	if nS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aa:
	if nO == 0 {
		j = nL
		k = eh
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = nO
	I9 = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[44])))
	if Ja == 0 {
		goto bR
	}
	Jb = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[45])))
	cd = Fn4654(m, Jc)
	a = m.M
	if cd != 0 {
		goto g4
	}
	j = 757
	k = eh
	goto b
ab:
	oc = m.Env.PyDict_New(m)
	a = m.M
	if oc != 0 {
		goto g5
	}
	j = 766
	k = 0
	goto b
gZ:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n9 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < n9 {
		cR = gV
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = n9 + 1
	Jx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cR = Jx
g6:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cR
	oa = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < oa {
		ob = cR
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = oa + 1
	Jy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ob = Jy
g7:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ob
	goto ab
g0:
	I6 = m.Env.PyObject_GetAttr(m, eg, nJ)
	a = m.M
	aM = I6
	goto g1
bR:
	Ji = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[41])))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Jj = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(Jj)+72))
	if nX == 0 {
		goto g8
	}
	Jk = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, gR, nW)
	a = m.M
	aN = Jk
g9:
	nY = 760
	if aN == 0 {
		j = nY
		k = eh
		goto b
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nZ {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = nZ + 1
ha:
	n0 = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aN
	gS = 0
	n1 = m.Env.PyObject_VectorcallMethod(m, Jn, b+320, int32(-2147483646), gS)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < n2 {
		goto ac
	}
	gT = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gT
	if gT != 0 {
		n4 = gT
		goto hb
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < n3 {
		goto ac
	}
	n4 = n3
hb:
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = n5
	if n5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ac:
	if n1 == 0 {
		j = nY
		k = gS
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = n1
	Jo = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[44])))
	if Jp == 0 {
		goto ab
	}
	Jq = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[45])))
	ce = Fn4654(m, Jr)
	a = m.M
	if ce != 0 {
		goto hc
	}
	j = 761
	k = gS
	goto b
g4:
	Jd = *(*int32)(unsafe.Add(a, uint32(c)+112))
	nT = m.Env.PyObject_IsInstance(m, Jd, cd)
	a = m.M
	if nT == -1 {
		am = 757
		an = cd
		ao = 0
		goto j
	}
	nU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nU {
		goto bS
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = nV
	if nV != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bS:
	if nT != 0 {
		goto bR
	}
	Je = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[47])))
	gQ = 0
	Jg = m.G12
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)))
	Fn4693(m, Jh, Jf, gQ, gQ)
	a = m.M
	j = 757
	k = gQ
	goto b
g8:
	Jl = m.Env.PyObject_GetAttr(m, gR, nW)
	a = m.M
	aN = Jl
	goto g9
hc:
	Js = *(*int32)(unsafe.Add(a, uint32(c)+72))
	n6 = m.Env.PyObject_IsInstance(m, Js, ce)
	a = m.M
	if n6 == -1 {
		am = 761
		an = ce
		ao = 0
		goto j
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < n7 {
		goto bT
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = n8
	if n8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bT:
	if n6 != 0 {
		goto ab
	}
	Jt = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[48])))
	gU = 0
	Jv = m.G12
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)))
	Fn4693(m, Jw, Ju, gU, gU)
	a = m.M
	j = 761
	k = gU
	goto b
g5:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = oc
	cf = 0
	od = m.Env.PyList_New(m, cf)
	a = m.M
	if od == 0 {
		j = 767
		k = cf
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = od
	Jz = *(*int32)(unsafe.Add(a, uint32(c)+116))
	JA = m.G5
	if Jz != JA {
		goto bU
	}
	oe = 769
	JB = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[49])))
	by = Fn4654(m, JC)
	a = m.M
	if by == 0 {
		j = oe
		k = cf
		goto b
	}
	JD = *(*int32)(unsafe.Add(a, uint32(by)+4))
	JE = m.G32
	if JD == JE {
		goto hd
	}
	gY = 0
	cS = by
	oj = b + 324
	ok = -2147483648
he:
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ol
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gY
	om = Fn4655(m, cS, oj, ok, ol)
	a = m.M
	Fn4616(m, gY)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < on {
		goto bV
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = oo
	if oo != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bV:
	gZ = 0
	if om == gZ {
		C = gZ
		D = oe
		goto f
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = om
	op = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < op {
		goto bW
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = oq
	if oq != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
bW:
	JF = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[50])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	JG = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	os = *(*int32)(unsafe.Add(a, uint32(JG)+72))
	if os == 0 {
		goto hf
	}
	JH = m.T0[os].(func(*base.Module, int32, int32) int32)(m, g1, or)
	a = m.M
	bR = JH
hg:
	if bR != 0 {
		goto hh
	}
	C = gZ
	D = 770
	goto f
bU:
	JS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	JT = m.G5
	if JS != JT {
		goto M
	}
	oA = m.Env.PyDict_New(m)
	a = m.M
	if oA != 0 {
		goto hi
	}
	j = 773
	k = cf
	goto b
hd:
	gW = *(*int32)(unsafe.Add(a, uint32(by)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(by)+12))
	of = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < of {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = of + 1
hj:
	og = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < og {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = og + 1
hk:
	oh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < oh {
		goto bX
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = oi
	if oi != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bX:
	gY = gX
	cS = gW
	oj = b + 320
	ok = 1
	goto he
hf:
	JI = m.Env.PyObject_GetAttr(m, g1, or)
	a = m.M
	bR = JI
	goto hg
hh:
	ot = 0
	JJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[51])))
	JL = m.Env.PyObject_DelItem(m, bR, JK)
	a = m.M
	if !(ot <= JL) {
		am = 770
		an = bR
		ao = ot
		goto j
	}
	ou = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ou {
		goto bY
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ov
	if ov != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bY:
	JM = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[52])))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	JN = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	ox = *(*int32)(unsafe.Add(a, uint32(JN)+76))
	if ox == 0 {
		goto hl
	}
	JO = m.G5
	JP = m.T0[ox].(func(*base.Module, int32, int32, int32) int32)(m, g2, ow, JO)
	a = m.M
	oy = JP
hm:
	oz = 0
	if oz <= oy {
		goto bU
	}
	C = oz
	D = 771
	goto f
hl:
	JQ = m.G5
	JR = m.Env.PyObject_SetAttr(m, g2, ow, JQ)
	a = m.M
	oy = JR
	goto hm
M:
	JU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	JV = m.G5
	if JU != JV {
		goto N
	}
	oD = m.Env.PyDict_New(m)
	a = m.M
	if oD != 0 {
		goto hn
	}
	j = 775
	k = cf
	goto b
hi:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < oB {
		goto M
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = oC
	if oC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	goto M
N:
	JW = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[53])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	JX = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(JX)+72))
	if oH == 0 {
		goto ho
	}
	JY = m.T0[oH].(func(*base.Module, int32, int32) int32)(m, g5, oG)
	a = m.M
	al = JY
hp:
	if al != 0 {
		goto hq
	}
	j = 776
	k = cf
	goto b
hn:
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < oE {
		goto N
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = oF
	if oF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
	goto N
ho:
	JZ = m.Env.PyObject_GetAttr(m, g5, oG)
	a = m.M
	al = JZ
	goto hp
hq:
	oI = *(*int32)(unsafe.Add(a, uint32(al)+4))
	J0 = m.G11
	if oI == J0 {
		goto hr
	}
	J1 = m.G13
	if oI != J1 {
		goto hs
	}
hr:
	oJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if oJ <= 1073741823 {
		goto ht
	}
	hd = al
	he = 0
	hf = 0
	goto Z
bZ:
	if 1073741823 < g6 {
		hd = ej
		he = ek
		hf = el
		goto Z
	}
	oO = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oO
	if oO != 0 {
		hd = ej
		he = ek
		hf = el
		goto Z
	}
	J = 0
	K = al
	e = ej
	L = ek
	l = el
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
hs:
	oM = 776
	ei = m.Env.PyObject_GetIter(m, al)
	a = m.M
	if ei == 0 {
		Hr = oM
		Hs = al
		goto bx
	}
	J2 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(J2)+112))
	if oN == 0 {
		am = oM
		an = al
		ao = ei
		goto j
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(al)))
	g6 = J3
	ej = ei
	ek = -1
	el = oN
	goto bZ
ht:
	oK = oJ + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = oK
	oL = 0
	g6 = oK
	ej = al
	ek = oL
	el = oL
	goto bZ
gX:
	J6 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	J7 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	oT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < oT {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = oT + 1
hu:
	J = 3
	K = d
	e = oR
	L = J6
	l = J7
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
gU:
	Kh = *(*int32)(unsafe.Add(a, uint32(c)+160))
	Ki = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ph = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ph {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ph + 1
hv:
	J = 10
	K = d
	e = pf
	L = Ki
	l = Kh
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l2
	Kj = *(*int32)(unsafe.Add(a, uint32(c)+156))
	Kk = *(*int32)(unsafe.Add(a, uint32(c)+160))
	pk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pk {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pk + 1
hw:
	J = 11
	K = d
	e = pi
	L = Kj
	l = Kk
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
gQ:
	Ks = *(*int32)(unsafe.Add(a, uint32(c)+160))
	Kt = *(*int32)(unsafe.Add(a, uint32(c)+156))
	pF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pF {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pF + 1
hx:
	J = 17
	K = d
	e = pD
	L = Kt
	l = Ks
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l2
	pG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pG {
		a0 = l2
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pG + 1
	a0 = l2
	goto Y
hy:
	i = E0
	H = 12
	A = aA
	ad = cx
	hh = WO
	goto h
hz:
	i = EH
	H = 11
	A = aA
	goto h
hA:
	i = mh
	H = 5
	A = aA
	ac = cw
	hg = V4
	goto h
hB:
	i = Vc
	H = 3
	A = bO
	goto h
b0:
	H = 0
	A = Fg
	ae = Fh
	goto h
hC:
	f = 864
	g = Ff
	h = e
	goto a
u:
	H = 1
	A = cy
	goto h
gt:
	TD = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = i
	Fn4616(m, TD)
	a = m.M
	TE = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[54])))
	la = *(*int32)(unsafe.Add(a, uint32(c)+124))
	TF = *(*int32)(unsafe.Add(a, uint32(la)+4))
	BC = *(*int32)(unsafe.Add(a, uint32(TF)+72))
	if BC == 0 {
		goto hD
	}
	TG = m.T0[BC].(func(*base.Module, int32, int32) int32)(m, la, BB)
	a = m.M
	lb = TG
hE:
	dG = 0
	if lb != 0 {
		goto hF
	}
	f = 828
	g = dG
	h = e
	goto a
gu:
	TC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = i
	Fn4616(m, TC)
	a = m.M
	aB = A
	goto o
gv:
	TB = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = i
	Fn4616(m, TB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	aB = A
	goto o
gw:
	if 1073741823 < hg {
		goto b1
	}
	BA = hg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = BA
	if BA != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b1:
	H = 6
	goto h
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	A9 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < A9 {
		goto b2
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = Ba
	if Ba != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	Td = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	k0 = Td
hG:
	b4 = *(*int32)(unsafe.Add(a, uint32(k0)))
	if b4 == 0 {
		goto hH
	}
	Te = m.G5
	if b4 != Te {
		goto hI
	}
hH:
	Bb = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	if Bb != 0 {
		k0 = Bb
		goto hG
	}
	k1 = 0
	fH = k1
	fI = k1
	fJ = k1
hJ:
	Tg = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[55])))
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Th = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	Bf = *(*int32)(unsafe.Add(a, uint32(Th)+72))
	if Bf == 0 {
		goto hK
	}
	Ti = m.T0[Bf].(func(*base.Module, int32, int32) int32)(m, k3, Be)
	a = m.M
	bg = Ti
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bg
	if bg == 0 {
		goto v
	}
	Tk = m.G5
	if bg != Tk {
		goto hM
	}
	Tl = m.G1
	Tm = m.G16
	Tn = *(*int32)(unsafe.Add(a, uint32(Tm)))
	m.Env.PyErr_SetString(m, Tn, Tl+67885)
	a = m.M
v:
	H = 7
	as = fH
	at = fI
	aT = fJ
	goto h
gy:
	b3 = 0
	Fn4616(m, b3)
	a = m.M
	Fn4616(m, b3)
	a = m.M
	SV = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fn4616(m, SV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b3
	SW = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Fn4616(m, SW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b3
	Fn4616(m, b3)
	a = m.M
	SX = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn4616(m, SX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b3
	AX = m.G1
	Fn4659(m, AX+27117, 854, AX+1823)
	a = m.M
	Fn4920(m, l1, b+392, b+388, b+384)
	a = m.M
	SY = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = SY
	SZ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = SZ
	S0 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = S0
	cr = m.Env.PyTuple_FromArray(m, b+320, int32(3))
	a = m.M
	if cr == b3 {
		cL = e
		cM = as
		cN = at
		cO = aT
		goto s
	}
	S1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	AY = *(*int32)(unsafe.Add(a, uint32(S1)+64))
	if AY != 0 {
		goto hN
	}
	S2 = m.Env.PyObject_Call(m, ac, cr, int32(0))
	a = m.M
	bM = S2
ad:
	A0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < A0 {
		goto b3
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = A1
	if A1 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b3:
	A2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < A2 {
		goto b4
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = A3
	if A3 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
b4:
	if bM == 0 {
		cL = e
		cM = as
		cN = at
		cO = aT
		goto s
	}
	A4 = Fn4994(m, l0, bM, b+396)
	a = m.M
	A5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < A5 {
		goto b5
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = A6
	if A6 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
b5:
	if A4 == 1 {
		goto hO
	}
	if A4 != 0 {
		cL = e
		cM = as
		cN = at
		cO = aT
		goto s
	}
	S9 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	A7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = A7
	i = S9
	H = 9
	ac = A7
	goto h
A:
	if ac == 0 {
		aB = A
		goto o
	}
	SL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(SL)+uint32(_consts[56])))
	SM = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	AN = *(*int32)(unsafe.Add(a, uint32(SM)+64))
	if AN != 0 {
		goto hP
	}
	SN = m.Env.PyObject_Call(m, ac, AM, int32(0))
	a = m.M
	bL = SN
ae:
	AP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < AP {
		goto b6
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = AQ
	if AQ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b6:
	kY = 0
	AR = 853
	if bL == kY {
		v = kY
		w = AR
		goto d
	}
	AS = Fn4994(m, l0, bL, b+396)
	a = m.M
	AT = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < AT {
		goto b7
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = AU
	if AU != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
b7:
	if AS == 1 {
		goto hQ
	}
	if AS != 0 {
		v = kY
		w = AR
		goto d
	}
	SU = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	i = SU
	H = 10
	goto h
gz:
	SK = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = i
	Fn4616(m, SK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	Fn4616(m, as)
	a = m.M
	Fn4616(m, aT)
	a = m.M
	Fn4616(m, at)
	a = m.M
	goto A
gA:
	SB = m.G26
	if i == SB {
		goto b8
	}
	SC = m.G14
	if i == SC {
		goto b8
	}
	SD = m.G5
	if i != SD {
		goto hR
	}
b8:
	SE = m.G26
	kW = base.B2i32(i == SE)
hS:
	Au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Au {
		goto b9
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Av
	if Av != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b9:
	if kW < 0 {
		cL = e
		cM = as
		cN = at
		cO = aT
		goto s
	}
	if kW != 0 {
		goto hT
	}
	SG = m.Env.PyThreadState_Get(m)
	a = m.M
	SH = *(*int32)(unsafe.Add(a, uint32(b)+392))
	SI = *(*int32)(unsafe.Add(a, uint32(b)+388))
	SJ = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Fn4688(m, SG, SH, SI, SJ)
	a = m.M
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kX
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = kX
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kX
	cL = e
	cM = as
	cN = at
	cO = aT
	goto s
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	As = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < As {
		aB = A
		goto o
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = At
	if At != 0 {
		aB = A
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aB = A
	goto o
gC:
	SA = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = i
	Fn4616(m, SA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	aB = A
	goto o
gD:
	if 1073741823 < hh {
		goto ca
	}
	Ar = hh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Ar
	if Ar != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ca:
	H = 13
	goto h
gE:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+384))
	zN = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < zN {
		goto cb
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = zO
	if zO != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	R9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	kI = R9
hU:
	b2 = *(*int32)(unsafe.Add(a, uint32(kI)))
	if b2 == 0 {
		goto hV
	}
	Sa = m.G5
	if b2 != Sa {
		goto hW
	}
hV:
	zP = *(*int32)(unsafe.Add(a, uint32(kI)+4))
	if zP != 0 {
		kI = zP
		goto hU
	}
	kJ = 0
	fv = kJ
	fw = kJ
	fx = kJ
hX:
	zS = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[57])))
	kL = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[58])))
	Sd = *(*int32)(unsafe.Add(a, uint32(kL)+12))
	fy = m.Env.X_PyDict_GetItem_KnownHash(m, Sc, kL, Sd)
	a = m.M
	if fy == 0 {
		goto hY
	}
	zT = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < zT {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = zT + 1
hZ:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fy
h0:
	Sh = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[55])))
	kM = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Si = *(*int32)(unsafe.Add(a, uint32(kM)+4))
	zZ = *(*int32)(unsafe.Add(a, uint32(Si)+72))
	if zZ == 0 {
		goto h1
	}
	Sj = m.T0[zZ].(func(*base.Module, int32, int32) int32)(m, kM, zY)
	a = m.M
	ag = Sj
h2:
	z0 = 0
	if ag == z0 {
		bK = z0
		goto r
	}
	Sl = m.G5
	if ag != Sl {
		goto h3
	}
	Sm = m.G1
	Sn = m.G16
	So = *(*int32)(unsafe.Add(a, uint32(Sn)))
	m.Env.PyErr_SetString(m, So, Sm+67885)
	a = m.M
	Sp = m.G5
	bK = Sp
r:
	H = 14
	cg = bK
	au = fv
	av = fw
	aU = fx
	goto h
gF:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if fs == 0 {
		goto af
	}
	zq = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < zq {
		goto af
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = zr
	if zr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
af:
	zs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = zs
	ft = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if ft == zs {
		goto ag
	}
	zt = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < zt {
		goto ag
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = zu
	if zu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
ag:
	zv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = zv
	fu = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fu == zv {
		goto ah
	}
	zw = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < zw {
		goto ah
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = zx
	if zx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
ah:
	zy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = zy
	if cg == zy {
		goto ai
	}
	zz = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < zz {
		goto ai
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = zA
	if zA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ai:
	zB = m.G1
	Fn4659(m, zB+27117, 860, zB+1823)
	a = m.M
	Fn4920(m, l1, b+384, b+388, b+392)
	a = m.M
	RU = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = RU
	RV = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = RV
	RW = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = RW
	cq = m.Env.PyTuple_FromArray(m, b+320, int32(3))
	a = m.M
	if cq == 0 {
		cF = e
		cG = au
		cH = av
		cI = aU
		goto t
	}
	RX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	zC = *(*int32)(unsafe.Add(a, uint32(RX)+64))
	if zC != 0 {
		goto h4
	}
	RY = m.Env.PyObject_Call(m, ad, cq, int32(0))
	a = m.M
	bI = RY
aj:
	zE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zE {
		goto cc
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = zF
	if zF != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cc:
	zG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < zG {
		goto cd
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = zH
	if zH != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cd:
	if bI == 0 {
		cF = e
		cG = au
		cH = av
		cI = aU
		goto t
	}
	zI = Fn4994(m, l0, bI, b+396)
	a = m.M
	zJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < zJ {
		goto ce
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = zK
	if zK != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ce:
	if zI == 1 {
		goto h5
	}
	if zI != 0 {
		cF = e
		cG = au
		cH = av
		cI = aU
		goto t
	}
	R5 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	zL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = zL
	i = R5
	H = 16
	ad = zL
	goto h
B:
	if ad == 0 {
		aB = A
		goto o
	}
	RK = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[56])))
	RL = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	zg = *(*int32)(unsafe.Add(a, uint32(RL)+64))
	if zg != 0 {
		goto h6
	}
	RM = m.Env.PyObject_Call(m, ad, zf, int32(0))
	a = m.M
	bH = RM
ak:
	zi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zi {
		goto cf
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = zj
	if zj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cf:
	kG = 0
	zk = 859
	if bH == kG {
		v = kG
		w = zk
		goto d
	}
	zl = Fn4994(m, l0, bH, b+396)
	a = m.M
	zm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < zm {
		goto cg
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = zn
	if zn != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cg:
	if zl == 1 {
		goto h7
	}
	if zl != 0 {
		v = kG
		w = zk
		goto d
	}
	RT = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	i = RT
	H = 17
	goto h
gG:
	RJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = i
	Fn4616(m, RJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	Fn4616(m, av)
	a = m.M
	Fn4616(m, aU)
	a = m.M
	Fn4616(m, au)
	a = m.M
	goto B
gH:
	RA = m.G26
	if i == RA {
		goto ch
	}
	RB = m.G14
	if i == RB {
		goto ch
	}
	RC = m.G5
	if i != RC {
		goto h8
	}
ch:
	RD = m.G26
	kE = base.B2i32(i == RD)
h9:
	yX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < yX {
		goto ci
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = yY
	if yY != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ci:
	if kE < 0 {
		cF = e
		cG = au
		cH = av
		cI = aU
		goto t
	}
	if kE != 0 {
		goto ia
	}
	RF = m.Env.PyThreadState_Get(m)
	a = m.M
	RG = *(*int32)(unsafe.Add(a, uint32(b)+384))
	RH = *(*int32)(unsafe.Add(a, uint32(b)+388))
	RI = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn4688(m, RF, RG, RH, RI)
	a = m.M
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kF
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kF
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = kF
	cF = e
	cG = au
	cH = av
	cI = aU
	goto t
gs:
	a1 = ae
al:
	if l != 0 {
		goto ib
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Kv = m.G11
	pH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Ku != Kv {
		goto ic
	}
	if pH <= a1 {
		goto O
	}
	Kw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(Kw+a1<<2)))
	pI = *(*int32)(unsafe.Add(a, uint32(hi)))
	if pI < 1073741824 {
		hk = hi
		pK = pI
		goto cj
	}
	hl = hi
ck:
	tS = hl
	bU = a1 + 1
id:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = tS
	if eK == 0 {
		goto am
	}
	tT = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < tT {
		goto am
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = tU
	if tU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
am:
	tV = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[57])))
	jd = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[59])))
	NZ = *(*int32)(unsafe.Add(a, uint32(jd)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, NY, jd, NZ)
	a = m.M
	if c5 == 0 {
		goto ie
	}
	tW = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < tW {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = tW + 1
ig:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = c5
	eL = c5
ih:
	N3 = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	N4 = m.G32
	if N3 == N4 {
		goto ii
	}
	eM = -2147483648
	eN = ak
	a3 = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a3
	N5 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = N5
	N6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = N6
	N7 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[60])))
	if bV == 0 {
		uc = a3
		goto ij
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < t3 {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = t3 + 1
ik:
	N8 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	t4 = m.Env.PyObject_Vectorcall(m, N8, eN, eM, bV)
	a = m.M
	if a3 == 0 {
		goto ao
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < t5 {
		goto ao
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = t6
	if t6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ao:
	t7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < t7 {
		goto cl
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = t8
	if t8 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cl:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+392))
	t9 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < t9 {
		goto cm
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = ua
	if ua != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
cm:
	ub = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ub
	if t4 != 0 {
		goto il
	}
	uc = ub
ij:
	jk = 0
	kq = jk
	kr = jk
	ks = 777
	kt = jk
	ku = uc
im:
	if ku == 0 {
		ff = kq
		fg = kr
		fh = ks
		fi = kt
		goto ap
	}
	ba = kq
	bb = kr
	bc = ks
	bd = kt
	be = ku
w:
	yt = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < yt {
		ff = ba
		fg = bb
		fh = bc
		fi = bd
		goto ap
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = yu
	if yu != 0 {
		ff = ba
		fg = bb
		fh = bc
		fi = bd
		goto ap
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	ff = ba
	fg = bb
	fh = bc
	fi = bd
ap:
	n = l0
	o = l1
	p = b
	q = fg
	r = fh
	s = fi
	t = ff
	u = e
	goto c
gr:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	cy = A
	goto u
C:
	yx = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[57])))
	kw = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[61])))
	Rk = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	dB = m.Env.X_PyDict_GetItem_KnownHash(m, Rj, kw, Rk)
	a = m.M
	if dB == 0 {
		goto in
	}
	yy = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < yy {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = yy + 1
io:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dB
	fj = dB
ip:
	Ro = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	Rp = m.G32
	if Ro != Rp {
		bf = 0
		fk = cQ
		fl = -2147483648
		goto aq
	}
	ky = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	yB = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < yB {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = yB + 1
iq:
	yC = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < yC {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(ky))) = yC + 1
ir:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ky
	kA = 1
	kB = b + 320
	yD = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < yD {
		bf = dC
		fk = kB
		fl = kA
		goto aq
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = yE
	if yE != 0 {
		bf = dC
		fk = kB
		fl = kA
		goto aq
	}
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
	bf = dC
	fk = kB
	fl = kA
aq:
	Z1 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	Rq = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = Rq
	Z2 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	IV = 32
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = base.I64_rotl(Z2, IV)
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = base.I64_rotl(Z1, IV)
	Rr = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Rr
	Rs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Rs
	Rt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = Rt
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bf
	Ru = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Ru
	Rv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = Rv
	Rw = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dD
	if dD != 0 {
		goto is
	}
	yO = bf
it:
	yP = 0
	n = l0
	o = l1
	p = b
	q = yP
	r = 816
	s = yO
	t = yP
	u = e
	goto c
iu:
	kv = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = x9
	yv = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < yv {
		dA = af
		goto C
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = yw
	if yw != 0 {
		dA = af
		goto C
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
	dA = af
	goto C
iv:
	wd = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[57])))
	jM = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[63])))
	PI = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	dn = m.Env.X_PyDict_GetItem_KnownHash(m, PH, jM, PI)
	a = m.M
	if dn == 0 {
		goto iw
	}
	we = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < we {
		ay = dn
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = we + 1
	ay = dn
cn:
	wh = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[57])))
	jN = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[64])))
	PN = *(*int32)(unsafe.Add(a, uint32(jN)+12))
	e0 = m.Env.X_PyDict_GetItem_KnownHash(m, PM, jN, PN)
	a = m.M
	if e0 == 0 {
		goto ix
	}
	wi = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < wi {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = wi + 1
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = e0
iz:
	wm = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[57])))
	jO = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[65])))
	PS = *(*int32)(unsafe.Add(a, uint32(jO)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, PR, jO, PS)
	a = m.M
	if do == 0 {
		goto iA
	}
	wn = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < wn {
		e1 = do
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = wn + 1
	e1 = do
co:
	aV = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aV != 0 {
		goto iB
	}
	n = l0
	o = l1
	p = b
	q = e1
	r = 795
	s = ay
	t = bW
	u = e
	goto c
O:
	pN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pN {
		goto cp
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pO
	if pO != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cp:
	KA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	KB = m.G5
	if KA != KB {
		goto iC
	}
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hm
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[33])))
	cT = Fn4654(m, KD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = cT
	pP = 866
	if cT == hm {
		C = hm
		D = pP
		goto f
	}
	KE = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	KF = m.G32
	if KE != KF {
		ep = -2147483643
		eq = cQ
		goto ar
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	pQ = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < pQ {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(hn))) = pQ + 1
iD:
	pR = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < pR {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = pR + 1
iE:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ho
	hq = 6
	hr = b + 320
	pS = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < pS {
		ep = hq
		eq = hr
		goto ar
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = pT
	if pT != 0 {
		ep = hq
		eq = hr
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
	ep = hq
	eq = hr
ar:
	KG = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = KG
	KH = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = KH
	KI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = KI
	KJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	KK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = KK
	KL = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = KL
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = KJ
	hs = 0
	KM = *(*int32)(unsafe.Add(a, uint32(b)+388))
	pU = Fn4655(m, KM, eq, ep, hs)
	a = m.M
	KN = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn4616(m, KN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(b)+388))
	pV = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < pV {
		goto cq
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = pW
	if pW != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
cq:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = er
	if pU == er {
		E = l0
		F = l1
		B = b
		x = er
		G = pP
		y = hs
		z = er
		goto e
	}
	KO = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = pU
	Fn4616(m, KO)
	a = m.M
	ef = l0
	gN = b
	goto G
ib:
	pL = m.T0[l].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if pL != 0 {
		tS = pL
		bU = a1
		goto id
	}
	pM = m.Env.PyErr_Occurred(m)
	a = m.M
	if pM == 0 {
		goto O
	}
	Kx = m.G15
	Ky = *(*int32)(unsafe.Add(a, uint32(Kx)))
	Kz = Fn4694(m, pM, Ky)
	a = m.M
	if Kz != 0 {
		goto iF
	}
	f = 776
	g = 0
	h = e
	goto a
cj:
	*(*int32)(unsafe.Add(a, uint32(hk))) = pK + 1
	hl = hk
	goto ck
ic:
	if pH <= a1 {
		goto O
	}
	hj = *(*int32)(unsafe.Add(a, uint32(e+16+a1<<2)))
	pJ = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < pJ {
		hl = hj
		goto ck
	}
	hk = hj
	pK = pJ
	goto cj
iF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
iC:
	pX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = pX
	KP = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[66])))
	pY = Fn4654(m, KQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = pY
	pZ = 869
	if pY == pX {
		ap = l0
		aq = l1
		ai = b
		ar = pZ
		goto l
	}
	KR = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[67])))
	hu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	KS = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(KS)+72))
	if p1 == 0 {
		goto iG
	}
	KT = m.T0[p1].(func(*base.Module, int32, int32) int32)(m, hu, p0)
	a = m.M
	hv = KT
iH:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hv
	p2 = 870
	hw = 0
	if hv == hw {
		j = p2
		k = hw
		goto b
	}
	KV = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[67])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	KW = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(KW)+72))
	if p4 == 0 {
		goto iI
	}
	KX = m.T0[p4].(func(*base.Module, int32, int32) int32)(m, hx, p3)
	a = m.M
	ch = KX
iJ:
	hy = 0
	if ch == hy {
		E = l0
		F = l1
		B = b
		x = hy
		G = p2
		y = hw
		z = hy
		goto e
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	KZ = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	K0 = m.G32
	if KZ != K0 {
		es = -2147483646
		et = ak
		goto as
	}
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(hz)+8))
	p5 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < p5 {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = p5 + 1
iK:
	p6 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < p6 {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = p6 + 1
iL:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hB
	hD = 3
	hE = b + 320
	p7 = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < p7 {
		es = hD
		et = hE
		goto as
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = p8
	if p8 != 0 {
		es = hD
		et = hE
		goto as
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	es = hD
	et = hE
as:
	K1 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = K1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ch
	K2 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = K2
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	p9 = 0
	Y = Fn4655(m, K3, et, es, p9)
	a = m.M
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fn4616(m, K4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = p9
	hF = *(*int32)(unsafe.Add(a, uint32(b)+384))
	qa = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < qa {
		goto cr
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = qb
	if qb != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	qc = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < qc {
		goto cs
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = qd
	if qd != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cs:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+392))
	qe = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < qe {
		goto ct
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = qf
	if qf != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
ct:
	qg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = qg
	if Y == qg {
		ap = l0
		aq = l1
		ai = b
		ar = pZ
		goto l
	}
	qh = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	K5 = m.G13
	if qh == K5 {
		goto iM
	}
	K6 = m.G11
	if qh != K6 {
		goto iN
	}
	qi = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if qi != 2 {
		cU = qi
		goto cu
	}
	qj = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < qk {
		ql = qj
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = qk + 1
	K7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ql = K7
iO:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ql)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(hI)))
	if qm <= 1073741823 {
		qt = qm
		hM = hI
		goto cv
	}
	cV = hI
cw:
	qu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qu {
		eu = cV
		goto at
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qv
	if qv != 0 {
		eu = cV
		goto at
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	eu = cV
at:
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Lk
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = eu
	qD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = qD
	Ll = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[66])))
	qE = Fn4654(m, Lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = qE
	qF = 872
	if qE == qD {
		ap = l0
		aq = l1
		ai = b
		ar = qF
		goto l
	}
	Ln = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[68])))
	hR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Lo = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(Lo)+72))
	if qH == 0 {
		goto iP
	}
	Lp = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, hR, qG)
	a = m.M
	hS = Lp
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hS
	qI = 0
	if hS != 0 {
		goto iR
	}
	j = 873
	k = qI
	goto b
iG:
	KU = m.Env.PyObject_GetAttr(m, hu, p0)
	a = m.M
	hv = KU
	goto iH
iI:
	KY = m.Env.PyObject_GetAttr(m, hx, p3)
	a = m.M
	ch = KY
	goto iJ
k:
	tR = 0
	d4 = l0
	d5 = l1
	d6 = b
	d7 = tR
	d8 = aH
	d9 = aI
	ea = tR
	eb = aJ
	goto X
cx:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+384))
	tM = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < tM {
		goto cy
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = tN
	if tN != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
cy:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jc
	tO = 869
	NU = Fn4931(m)
	a = m.M
	if NU != 0 {
		j = tO
		k = jc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = tL
	tP = m.G1
	if hO != 0 {
		goto iS
	}
	tQ = 29282
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = tP + tQ
	NV = m.G34
	NW = *(*int32)(unsafe.Add(a, uint32(NV)))
	NX = m.Env.PyErr_Format(m, NW, tP+56032, b+304)
	a = m.M
	j = tO
	k = jc
	goto b
iU:
	qx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qx {
		goto cz
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qy
	if qy != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cz:
	qz = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Lf = *(*int32)(unsafe.Add(a, uint32(qz)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(Lf)+112))
	hO = m.T0[hN].(func(*base.Module, int32) int32)(m, qz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hO
	if hO != 0 {
		goto iV
	}
	tL = 0
	goto cx
cA:
	aH = 869
	aI = 0
	aJ = Y
	goto k
iN:
	qw = m.Env.PyObject_GetIter(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = qw
	if qw != 0 {
		goto iU
	}
	goto cA
cv:
	*(*int32)(unsafe.Add(a, uint32(hM))) = qt + 1
	cV = hM
	goto cw
iW:
	hK = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hK
	qr = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < qr {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = qr + 1
iX:
	hL = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	qs = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741824 <= qs {
		cV = hL
		goto cw
	}
	qt = qs
	hM = hL
	goto cv
cu:
	if cU < 3 {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 2
	K8 = m.G1
	K9 = m.G34
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	Lb = m.Env.PyErr_Format(m, La, K8+107293, b+272)
	a = m.M
	goto cA
iM:
	qn = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if qn == 2 {
		goto iW
	}
	cU = qn
	goto cu
iY:
	hJ = 0
	qo = 869
	if cU < hJ {
		aH = qo
		aI = hJ
		aJ = Y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cU
	qp = m.G1
	if cU == 1 {
		goto iZ
	}
	qq = 29282
i0:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = qp + qq
	Lc = m.G34
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)))
	Le = m.Env.PyErr_Format(m, Ld, qp+56032, b+288)
	a = m.M
	aH = qo
	aI = hJ
	aJ = Y
	goto k
iZ:
	qq = 107829
	goto i0
iV:
	Lg = *(*int32)(unsafe.Add(a, uint32(b)+384))
	hP = m.T0[hN].(func(*base.Module, int32) int32)(m, Lg)
	a = m.M
	if hP == 0 {
		tL = 1
		goto cx
	}
	qA = 0
	Lh = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Li = m.T0[hN].(func(*base.Module, int32) int32)(m, Lh)
	a = m.M
	Lj = Fn4934(m, Li, 2)
	a = m.M
	if !(qA <= Lj) {
		am = 869
		an = hP
		ao = qA
		goto j
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+384))
	qB = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < qB {
		goto cB
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = qC
	if qC != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	eu = hP
	goto at
iP:
	Lq = m.Env.PyObject_GetAttr(m, hR, qG)
	a = m.M
	hS = Lq
	goto iQ
iR:
	Lr = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[68])))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Ls = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	qK = *(*int32)(unsafe.Add(a, uint32(Ls)+72))
	if qK == 0 {
		goto i1
	}
	Lt = m.T0[qK].(func(*base.Module, int32, int32) int32)(m, hT, qJ)
	a = m.M
	hU = Lt
i2:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hU
	if hU != 0 {
		goto i3
	}
	j = 874
	k = qI
	goto b
i1:
	Lu = m.Env.PyObject_GetAttr(m, hT, qJ)
	a = m.M
	hU = Lu
	goto i2
i3:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Lv = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	Lw = m.G32
	if Lv != Lw {
		ev = -2147483646
		cX = 0
		ew = ak
		goto au
	}
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	qL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < qL {
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = qL + 1
i4:
	qM = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < qM {
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = qM + 1
i5:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hW
	hY = 3
	hZ = b + 320
	qN = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < qN {
		ev = hY
		cX = cW
		ew = hZ
		goto au
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = qO
	if qO != 0 {
		ev = hY
		cX = cW
		ew = hZ
		goto au
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
	ev = hY
	cX = cW
	ew = hZ
au:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cX
	Lx = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Lx
	Ly = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Ly
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Z = Fn4655(m, Lz, ew, ev, 0)
	a = m.M
	Fn4616(m, cX)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	qP = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < qP {
		goto cC
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = qQ
	if qQ != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	qR = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < qR {
		goto cD
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = qS
	if qS != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	qT = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < qT {
		goto cE
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = qU
	if qU != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
cE:
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = qV
	if Z == qV {
		ap = l0
		aq = l1
		ai = b
		ar = qF
		goto l
	}
	qW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	LA = m.G13
	if qW == LA {
		goto i6
	}
	LB = m.G11
	if qW != LB {
		goto i7
	}
	qX = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if qX != 2 {
		cY = qX
		goto cF
	}
	qY = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(qY)))
	qZ = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < qZ {
		q0 = qY
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = qZ + 1
	LC = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	q0 = LC
i8:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(q0)+4))
	q1 = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < q1 {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = q1 + 1
i9:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h4
cG:
	q8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < q8 {
		goto av
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = q9
	if q9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
av:
	LP = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = LP
	LQ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = LQ
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ib
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[66])))
	ri = Fn4654(m, LS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ri
	rj = 876
	if ri == ib {
		ap = l0
		aq = l1
		ai = b
		ar = rj
		goto l
	}
	LT = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[69])))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+48))
	LU = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	rl = *(*int32)(unsafe.Add(a, uint32(LU)+72))
	if rl == 0 {
		goto ja
	}
	LV = m.T0[rl].(func(*base.Module, int32, int32) int32)(m, ic, rk)
	a = m.M
	id = LV
jb:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = id
	rm = 0
	if id != 0 {
		goto jc
	}
	j = 877
	k = rm
	goto b
cH:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	tG = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < tG {
		goto cI
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = tH
	if tH != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
cI:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ja
	tI = 872
	NQ = Fn4931(m)
	a = m.M
	if NQ != 0 {
		j = tI
		k = ja
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = tF
	tJ = m.G1
	if h9 != 0 {
		goto jd
	}
	tK = 29282
je:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = tJ + tK
	NR = m.G34
	NS = *(*int32)(unsafe.Add(a, uint32(NR)))
	NT = m.Env.PyErr_Format(m, NS, tJ+56032, b+256)
	a = m.M
	j = tI
	k = ja
	goto b
jf:
	rb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rb {
		goto cJ
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = rc
	if rc != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cJ:
	rd = *(*int32)(unsafe.Add(a, uint32(b)+384))
	LK = *(*int32)(unsafe.Add(a, uint32(rd)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(LK)+112))
	h9 = m.T0[h8].(func(*base.Module, int32) int32)(m, rd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = h9
	if h9 != 0 {
		goto jg
	}
	tF = 0
	goto cH
cK:
	aH = 872
	aI = 0
	aJ = Z
	goto k
i7:
	ra = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ra
	if ra != 0 {
		goto jf
	}
	goto cK
jh:
	h6 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = h6
	q6 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < q6 {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = q6 + 1
ji:
	h7 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h7
	q7 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < q7 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = q7 + 1
	goto cG
cF:
	if cY < 3 {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	LD = m.G1
	LE = m.G34
	LF = *(*int32)(unsafe.Add(a, uint32(LE)))
	LG = m.Env.PyErr_Format(m, LF, LD+107293, b+224)
	a = m.M
	goto cK
i6:
	q2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if q2 == 2 {
		goto jh
	}
	cY = q2
	goto cF
jj:
	h5 = 0
	q3 = 872
	if cY < h5 {
		aH = q3
		aI = h5
		aJ = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cY
	q4 = m.G1
	if cY == 1 {
		goto jk
	}
	q5 = 29282
jl:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = q4 + q5
	LH = m.G34
	LI = *(*int32)(unsafe.Add(a, uint32(LH)))
	LJ = m.Env.PyErr_Format(m, LI, q4+56032, b+240)
	a = m.M
	aH = q3
	aI = h5
	aJ = Z
	goto k
jk:
	q5 = 107829
	goto jl
jg:
	LL = *(*int32)(unsafe.Add(a, uint32(b)+384))
	re = m.T0[h8].(func(*base.Module, int32) int32)(m, LL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = re
	if re == 0 {
		tF = 1
		goto cH
	}
	rf = 0
	LM = *(*int32)(unsafe.Add(a, uint32(b)+384))
	LN = m.T0[h8].(func(*base.Module, int32) int32)(m, LM)
	a = m.M
	LO = Fn4934(m, LN, 2)
	a = m.M
	if !(rf <= LO) {
		j = 872
		k = rf
		goto b
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+384))
	rg = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < rg {
		goto cL
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = rh
	if rh != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	goto av
ja:
	LW = m.Env.PyObject_GetAttr(m, ic, rk)
	a = m.M
	id = LW
	goto jb
jc:
	LX = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[50])))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+108))
	LY = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(LY)+72))
	if ro == 0 {
		goto jm
	}
	LZ = m.T0[ro].(func(*base.Module, int32, int32) int32)(m, ie, rn)
	a = m.M
	ci = LZ
jn:
	if ci != 0 {
		goto jo
	}
	j = 878
	k = rm
	goto b
jm:
	L0 = m.Env.PyObject_GetAttr(m, ie, rn)
	a = m.M
	ci = L0
	goto jn
jo:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Ma = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	Mb = m.G32
	if Ma != Mb {
		ex = -2147483646
		ey = ak
		goto aw
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	rp = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < rp {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = rp + 1
jp:
	rq = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < rq {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = rq + 1
jq:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ii
	ik = 3
	il = b + 320
	rr = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < rr {
		ex = ik
		ey = il
		goto aw
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = rs
	if rs != 0 {
		ex = ik
		ey = il
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
	ex = ik
	ey = il
aw:
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Mc
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ci
	Md = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Md
	Me = *(*int32)(unsafe.Add(a, uint32(b)+392))
	rt = 0
	aa = Fn4655(m, Me, ey, ex, rt)
	a = m.M
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fn4616(m, Mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = rt
	im = *(*int32)(unsafe.Add(a, uint32(b)+384))
	ru = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < ru {
		goto cM
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = rv
	if rv != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	rw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < rw {
		goto cN
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = rx
	if rx != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cN:
	in = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ry = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < ry {
		goto cO
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = rz
	if rz != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
cO:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = rA
	if aa == rA {
		ap = l0
		aq = l1
		ai = b
		ar = rj
		goto l
	}
	rB = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	Mg = m.G13
	if rB == Mg {
		goto jr
	}
	Mh = m.G11
	if rB != Mh {
		goto js
	}
	rC = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if rC != 2 {
		cZ = rC
		goto cP
	}
	rD = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	io = *(*int32)(unsafe.Add(a, uint32(rD)))
	rE = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < rE {
		rF = rD
		goto jt
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = rE + 1
	Mi = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	rF = Mi
jt:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(rF)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(ip)))
	if rG <= 1073741823 {
		rN = rG
		it = ip
		goto cQ
	}
	c0 = ip
cR:
	rO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rO {
		ez = c0
		goto ax
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = rP
	if rP != 0 {
		ez = c0
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ez = c0
ax:
	Mv = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Mv
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ez
	rX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = rX
	Mw = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[66])))
	rY = Fn4654(m, Mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = rY
	rZ = 880
	if rY == rX {
		ap = l0
		aq = l1
		ai = b
		ar = rZ
		goto l
	}
	My = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[70])))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Mz = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	r1 = *(*int32)(unsafe.Add(a, uint32(Mz)+72))
	if r1 == 0 {
		goto ju
	}
	MA = m.T0[r1].(func(*base.Module, int32, int32) int32)(m, iy, r0)
	a = m.M
	iz = MA
jv:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iz
	r2 = 0
	if iz != 0 {
		goto jw
	}
	j = 881
	k = r2
	goto b
cS:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	tA = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < tA {
		goto cT
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = tB
	if tB != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
cT:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = i8
	tC = 876
	NM = Fn4931(m)
	a = m.M
	if NM != 0 {
		j = tC
		k = i8
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = tz
	tD = m.G1
	if iv != 0 {
		goto jx
	}
	tE = 29282
jy:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = tD + tE
	NN = m.G34
	NO = *(*int32)(unsafe.Add(a, uint32(NN)))
	NP = m.Env.PyErr_Format(m, NO, tD+56032, b+208)
	a = m.M
	j = tC
	k = i8
	goto b
jz:
	rR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rR {
		goto cU
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = rS
	if rS != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cU:
	rT = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Mq = *(*int32)(unsafe.Add(a, uint32(rT)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(Mq)+112))
	iv = m.T0[iu].(func(*base.Module, int32) int32)(m, rT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = iv
	if iv != 0 {
		goto jA
	}
	tz = 0
	goto cS
cV:
	aH = 876
	aI = 0
	aJ = aa
	goto k
js:
	rQ = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = rQ
	if rQ != 0 {
		goto jz
	}
	goto cV
cQ:
	*(*int32)(unsafe.Add(a, uint32(it))) = rN + 1
	c0 = it
	goto cR
jB:
	ir = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ir
	rL = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < rL {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(ir))) = rL + 1
jC:
	is = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	rM = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741824 <= rM {
		c0 = is
		goto cR
	}
	rN = rM
	it = is
	goto cQ
cP:
	if cZ < 3 {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	Mj = m.G1
	Mk = m.G34
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk)))
	Mm = m.Env.PyErr_Format(m, Ml, Mj+107293, b+176)
	a = m.M
	goto cV
jr:
	rH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if rH == 2 {
		goto jB
	}
	cZ = rH
	goto cP
jD:
	iq = 0
	rI = 876
	if cZ < iq {
		aH = rI
		aI = iq
		aJ = aa
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cZ
	rJ = m.G1
	if cZ == 1 {
		goto jE
	}
	rK = 29282
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = rJ + rK
	Mn = m.G34
	Mo = *(*int32)(unsafe.Add(a, uint32(Mn)))
	Mp = m.Env.PyErr_Format(m, Mo, rJ+56032, b+192)
	a = m.M
	aH = rI
	aI = iq
	aJ = aa
	goto k
jE:
	rK = 107829
	goto jF
jA:
	Mr = *(*int32)(unsafe.Add(a, uint32(b)+384))
	iw = m.T0[iu].(func(*base.Module, int32) int32)(m, Mr)
	a = m.M
	if iw == 0 {
		tz = 1
		goto cS
	}
	rU = 0
	Ms = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Mt = m.T0[iu].(func(*base.Module, int32) int32)(m, Ms)
	a = m.M
	Mu = Fn4934(m, Mt, 2)
	a = m.M
	if !(rU <= Mu) {
		am = 876
		an = iw
		ao = rU
		goto j
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+384))
	rV = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < rV {
		goto cW
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = rW
	if rW != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	ez = iw
	goto ax
ju:
	MB = m.Env.PyObject_GetAttr(m, iy, r0)
	a = m.M
	iz = MB
	goto jv
jw:
	MC = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[71])))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	MD = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	r4 = *(*int32)(unsafe.Add(a, uint32(MD)+72))
	if r4 == 0 {
		goto jG
	}
	ME = m.T0[r4].(func(*base.Module, int32, int32) int32)(m, iA, r3)
	a = m.M
	iB = ME
jH:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = iB
	if iB != 0 {
		goto jI
	}
	j = 882
	k = r2
	goto b
jG:
	MF = m.Env.PyObject_GetAttr(m, iA, r3)
	a = m.M
	iB = MF
	goto jH
jI:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+392))
	MG = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	MH = m.G32
	if MG != MH {
		eA = -2147483646
		c2 = 0
		eB = ak
		goto ay
	}
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(iC)+12))
	r5 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < r5 {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = r5 + 1
jJ:
	r6 = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < r6 {
		goto jK
	}
	*(*int32)(unsafe.Add(a, uint32(iD))) = r6 + 1
jK:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = iD
	iF = 3
	iG = b + 320
	r7 = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < r7 {
		eA = iF
		c2 = c1
		eB = iG
		goto ay
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = r8
	if r8 != 0 {
		eA = iF
		c2 = c1
		eB = iG
		goto ay
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
	eA = iF
	c2 = c1
	eB = iG
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c2
	MI = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = MI
	MJ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = MJ
	MK = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ab = Fn4655(m, MK, eB, eA, 0)
	a = m.M
	Fn4616(m, c2)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+384))
	r9 = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < r9 {
		goto cX
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = sa
	if sa != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(b)+388))
	sb = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < sb {
		goto cY
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = sc
	if sc != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	sd = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < sd {
		goto cZ
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = se
	if se != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
cZ:
	sf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = sf
	if ab == sf {
		ap = l0
		aq = l1
		ai = b
		ar = rZ
		goto l
	}
	sg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ML = m.G13
	if sg == ML {
		goto jL
	}
	MM = m.G11
	if sg != MM {
		goto jM
	}
	sh = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if sh != 2 {
		c3 = sh
		goto c0
	}
	si = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(si)))
	sj = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < sj {
		sk = si
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = sj + 1
	MN = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	sk = MN
jN:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(sk)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < sl {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = sl + 1
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = iL
c1:
	ss = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ss {
		goto az
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = st
	if st != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
az:
	M0 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = M0
	M1 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = M1
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bS
	M2 = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	M4 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	eC = Fn5000(m, M2+948448, M3, M4)
	a = m.M
	if eC != 0 {
		goto jP
	}
	j = 884
	k = bS
	goto b
c2:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	tu = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < tu {
		goto c3
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = tv
	if tv != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
c3:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = i6
	tw = 880
	NI = Fn4931(m)
	a = m.M
	if NI != 0 {
		j = tw
		k = i6
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = tt
	tx = m.G1
	if iQ != 0 {
		goto jQ
	}
	ty = 29282
jR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tx + ty
	NJ = m.G34
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)))
	NL = m.Env.PyErr_Format(m, NK, tx+56032, b+160)
	a = m.M
	j = tw
	k = i6
	goto b
jS:
	sv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sv {
		goto c4
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = sw
	if sw != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
c4:
	sx = *(*int32)(unsafe.Add(a, uint32(b)+384))
	MV = *(*int32)(unsafe.Add(a, uint32(sx)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(MV)+112))
	iQ = m.T0[iP].(func(*base.Module, int32) int32)(m, sx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = iQ
	if iQ != 0 {
		goto jT
	}
	tt = 0
	goto c2
c5:
	aH = 880
	aI = 0
	aJ = ab
	goto k
jM:
	su = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = su
	if su != 0 {
		goto jS
	}
	goto c5
jU:
	iN = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = iN
	sq = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < sq {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = sq + 1
jV:
	iO = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = iO
	sr = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < sr {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(iO))) = sr + 1
	goto c1
c0:
	if c3 < 3 {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	MO = m.G1
	MP = m.G34
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)))
	MR = m.Env.PyErr_Format(m, MQ, MO+107293, b+128)
	a = m.M
	goto c5
jL:
	sm = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if sm == 2 {
		goto jU
	}
	c3 = sm
	goto c0
jW:
	iM = 0
	sn = 880
	if c3 < iM {
		aH = sn
		aI = iM
		aJ = ab
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c3
	so = m.G1
	if c3 == 1 {
		goto jX
	}
	sp = 29282
jY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = so + sp
	MS = m.G34
	MT = *(*int32)(unsafe.Add(a, uint32(MS)))
	MU = m.Env.PyErr_Format(m, MT, so+56032, b+144)
	a = m.M
	aH = sn
	aI = iM
	aJ = ab
	goto k
jX:
	sp = 107829
	goto jY
jT:
	MW = *(*int32)(unsafe.Add(a, uint32(b)+384))
	sy = m.T0[iP].(func(*base.Module, int32) int32)(m, MW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = sy
	if sy == 0 {
		tt = 1
		goto c2
	}
	sz = 0
	MX = *(*int32)(unsafe.Add(a, uint32(b)+384))
	MY = m.T0[iP].(func(*base.Module, int32) int32)(m, MX)
	a = m.M
	MZ = Fn4934(m, MY, 2)
	a = m.M
	if !(sz <= MZ) {
		j = 880
		k = sz
		goto b
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+384))
	sA = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < sA {
		goto c6
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = sB
	if sB != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	goto az
jP:
	sC = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < sC {
		goto c7
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = sD
	if sD != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
c7:
	M5 = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	M7 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	eD = Fn5000(m, M5+948448, M6, M7)
	a = m.M
	if eD == 0 {
		j = 885
		k = bS
		goto b
	}
	sE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < sE {
		goto c8
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = sF
	if sF != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
c8:
	M8 = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Na = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eE = Fn5000(m, M8+948448, M9, Na)
	a = m.M
	if eE == 0 {
		j = 886
		k = bS
		goto b
	}
	sG = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < sG {
		goto c9
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = sH
	if sH != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
c9:
	Nb = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Nd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eF = Fn5000(m, Nb+948448, Nc, Nd)
	a = m.M
	if eF == 0 {
		j = 887
		k = bS
		goto b
	}
	sI = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < sI {
		goto da
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = sJ
	if sJ != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
da:
	Ne = *(*int32)(unsafe.Add(a, uint32(c)+92))
	Nf = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cj = Fn4954(m, Ne, Nf)
	a = m.M
	if cj == 0 {
		j = 888
		k = bS
		goto b
	}
	Ng = *(*int32)(unsafe.Add(a, uint32(c)+76))
	sK = Fn4954(m, cj, Ng)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = sK
	if sK != 0 {
		goto jZ
	}
	sR = 0
	sS = 888
	sT = cj
j0:
	sU = 0
	d4 = l0
	d5 = l1
	d6 = b
	d7 = sR
	d8 = sS
	d9 = sU
	ea = sU
	eb = sT
	goto X
j1:
	sV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < sV {
		goto db
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = sW
	if sW != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
db:
	iT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Nk = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Nk
	sX = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < sX {
		goto dc
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = sY
	if sY != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
dc:
	sZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = sZ
	Nl = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[72])))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Nm = *(*int32)(unsafe.Add(a, uint32(iU)+4))
	s1 = *(*int32)(unsafe.Add(a, uint32(Nm)+72))
	if s1 == sZ {
		goto j2
	}
	Nn = m.T0[s1].(func(*base.Module, int32, int32) int32)(m, iU, s0)
	a = m.M
	a2 = Nn
j3:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = a2
	s2 = 889
	if a2 == 0 {
		aS = s2
		goto n
	}
	Np = m.G26
	if a2 == Np {
		goto dd
	}
	Nq = m.G14
	if a2 == Nq {
		goto dd
	}
	Nr = m.G5
	if a2 != Nr {
		goto j4
	}
dd:
	Ns = m.G26
	s4 = base.B2i32(a2 != Ns)
	eH = a2
j5:
	s5 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < s5 {
		goto de
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = s6
	if s6 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	if s4 != 0 {
		goto by
	}
	Nu = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(Nu)+uint32(_consts[73])))
	s7 = Fn4654(m, Nv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = s7
	if s7 != 0 {
		goto j6
	}
	ap = l0
	aq = l1
	ai = b
	ar = 893
	goto l
jZ:
	sL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < sL {
		goto df
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = sM
	if sM != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
df:
	Nh = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Ni = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ck = Fn4954(m, Nh, Ni)
	a = m.M
	if ck == 0 {
		C = 0
		D = 888
		goto f
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b)+388))
	sN = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < sN {
		goto dg
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = sO
	if sO != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
dg:
	sP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = sP
	Nj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	sQ = m.Env.PyNumber_InPlaceAdd(m, Nj, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = sQ
	if sQ != 0 {
		goto j1
	}
	sR = sP
	sS = 888
	sT = ck
	goto j0
j2:
	No = m.Env.PyObject_GetAttr(m, iU, s0)
	a = m.M
	a2 = No
	goto j3
j4:
	eG = 0
	s3 = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if s3 < eG {
		E = l0
		F = l1
		B = b
		x = eG
		G = s2
		y = eG
		z = eG
		goto e
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(b)+388))
	s4 = base.B2i32(s3 == 0)
	eH = Nt
	goto j5
j6:
	Nw = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[72])))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Nx = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	s9 = *(*int32)(unsafe.Add(a, uint32(Nx)+72))
	if s9 == 0 {
		goto j7
	}
	Ny = m.T0[s9].(func(*base.Module, int32, int32) int32)(m, iV, s8)
	a = m.M
	iW = Ny
j8:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iW
	if iW != 0 {
		goto j9
	}
	C = 0
	D = 894
	goto f
j7:
	Nz = m.Env.PyObject_GetAttr(m, iV, s8)
	a = m.M
	iW = Nz
	goto j8
j9:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+392))
	NA = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	NB = m.G32
	if NA == NB {
		goto ka
	}
	eI = -2147483648
	eJ = cQ
	cl = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cl
	NC = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = NC
	ND = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ND
	NE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = NE
	NF = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[74])))
	if bT == 0 {
		tn = cl
		goto kb
	}
	te = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < te {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = te + 1
kc:
	NG = *(*int32)(unsafe.Add(a, uint32(b)+392))
	NH = m.Env.PyObject_Vectorcall(m, NG, eJ, eI, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = NH
	Fn4616(m, cl)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	tf = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < tf {
		goto dh
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = tg
	if tg != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	th = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < th {
		goto di
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ti
	if ti != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
di:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	tj = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < tj {
		goto dj
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = tk
	if tk != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
dj:
	tl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = tl
	tm = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if tm != 0 {
		goto kd
	}
	tn = tl
kb:
	f = 893
	g = 0
	h = tn
	goto a
ka:
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(iX)+12))
	ta = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ta {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ta + 1
ke:
	tb = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < tb {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = tb + 1
kf:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = iY
	i0 = 1
	i1 = b + 320
	tc = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < tc {
		eI = i0
		eJ = i1
		cl = c4
		goto aA
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = td
	if td != 0 {
		eI = i0
		eJ = i1
		cl = c4
		goto aA
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
	eI = i0
	eJ = i1
	cl = c4
	goto aA
kd:
	to = Fn4994(m, l0, tm, b+396)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	tp = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < tp {
		goto dk
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = tq
	if tq != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
dk:
	tr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = tr
	if to == 1 {
		goto kg
	}
	if to != 0 {
		C = tr
		D = 893
		goto f
	}
	ts = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ts
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	a0 = ts
	goto Y
kg:
	Fn4681(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 13
	aj = b
	goto i
jQ:
	ty = 107829
	goto jR
jx:
	tE = 107829
	goto jy
jd:
	tK = 107829
	goto je
iS:
	tQ = 107829
	goto iT
ie:
	tX = m.Env.PyErr_Occurred(m)
	a = m.M
	if tX == 0 {
		goto dl
	}
	N0 = m.G20
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)))
	N2 = m.Env.PyErr_GivenExceptionMatches(m, tX, N1)
	a = m.M
	if N2 != 0 {
		goto kh
	}
	tY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = tY
	f = 777
	g = tY
	h = e
	goto a
dl:
	je = Fn4666(m, jd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = je
	if je != 0 {
		eL = je
		goto ih
	}
	f = 777
	g = 0
	h = e
	goto a
kh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dl
ii:
	jf = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	tZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < tZ {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = tZ + 1
ki:
	t0 = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < t0 {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = t0 + 1
kj:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jf
	jh = 1
	ji = b + 320
	t1 = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < t1 {
		eM = jh
		eN = ji
		a3 = c6
		goto an
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = t2
	if t2 != 0 {
		eM = jh
		eN = ji
		a3 = c6
		goto an
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
	eM = jh
	eN = ji
	a3 = c6
	goto an
il:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = t4
	if eO == 0 {
		goto aB
	}
	ud = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < ud {
		goto aB
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = ue
	if ue != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
aB:
	N9 = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[41])))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Oa = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	ug = *(*int32)(unsafe.Add(a, uint32(Oa)+72))
	if ug == 0 {
		goto kk
	}
	Ob = m.T0[ug].(func(*base.Module, int32, int32) int32)(m, jl, uf)
	a = m.M
	aw = Ob
kl:
	bW = 0
	if aw != 0 {
		goto km
	}
	f = 780
	g = bW
	h = e
	goto a
kk:
	Oc = m.Env.PyObject_GetAttr(m, jl, uf)
	a = m.M
	aw = Oc
	goto kl
km:
	Od = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(Od)+uint32(_consts[75])))
	Oe = m.G5
	if c7 != Oe {
		goto kn
	}
	Of = m.G5
	if aw != Of {
		goto P
	}
	c8 = 1
Q:
	uk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < uk {
		goto dm
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ul
	if ul != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
dm:
	if c8 == 0 {
		goto dn
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Op = m.G5
	if eP == Op {
		goto dn
	}
	Oq = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(Oq)+uint32(_consts[41])))
	Or = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	un = *(*int32)(unsafe.Add(a, uint32(Or)+72))
	if un == 0 {
		goto ko
	}
	Os = m.T0[un].(func(*base.Module, int32, int32) int32)(m, eP, um)
	a = m.M
	ax = Os
kp:
	if ax != 0 {
		goto kq
	}
	f = 781
	g = bW
	h = e
	goto a
kr:
	Oo = m.Env.PyUnicode_Equal(m, aw, c7)
	a = m.M
	c8 = base.B2i32(Oo != 0)
	goto Q
P:
	uh = 780
	a4 = m.Env.PyObject_RichCompare(m, aw, c7, int32(2))
	a = m.M
	if a4 == 0 {
		am = uh
		an = aw
		ao = e
		goto j
	}
	Oj = m.G26
	if a4 == Oj {
		goto do
	}
	Ok = m.G14
	if a4 == Ok {
		goto do
	}
	Ol = m.G5
	if a4 != Ol {
		goto ks
	}
do:
	Om = m.G26
	jn = base.B2i32(a4 == Om)
kt:
	ui = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ui {
		goto dp
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = uj
	if uj != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
dp:
	if jn < 0 {
		am = uh
		an = aw
		ao = e
		goto j
	}
	c8 = jn
	goto Q
kn:
	jm = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Og = m.G25
	if jm == Og {
		goto P
	}
	Oh = m.G27
	if jm != Oh {
		goto ku
	}
	if aw != c7 {
		goto P
	}
	c8 = 1
	goto Q
ku:
	Oi = m.G33
	if jm != Oi {
		goto P
	}
	if aw != c7 {
		goto kr
	}
	c8 = 1
	goto Q
ks:
	On = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	jn = On
	goto kt
dn:
	goto iv
ko:
	Ot = m.Env.PyObject_GetAttr(m, eP, um)
	a = m.M
	ax = Ot
	goto kp
kq:
	uo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < uo {
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = uo + 1
kv:
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 == 0 {
		up = 0
		ba = up
		bb = ax
		bc = 781
		bd = up
		be = ax
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c9
	uq = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Ou
	Ov = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ax
	a5 = m.Env.PyObject_VectorcallMethod(m, Ov, b+320, int32(-2147483645), int32(0))
	a = m.M
	ur = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ur {
		goto dq
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = us
	if us != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
dq:
	ut = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ut {
		goto dr
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = uu
	if uu != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
dr:
	uv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < uv {
		goto ds
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = uw
	if uw != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ds:
	cm = 0
	eQ = 781
	if a5 == cm {
		v = cm
		w = eQ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = a5
	ux = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ux {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ux + 1
kw:
	uy = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[57])))
	jo = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[77])))
	Ox = *(*int32)(unsafe.Add(a, uint32(jo)+12))
	da = m.Env.X_PyDict_GetItem_KnownHash(m, Ow, jo, Ox)
	a = m.M
	if da == 0 {
		goto kx
	}
	uz = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < uz {
		bX = da
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = uz + 1
	bX = da
dt:
	db = m.Env.PyDict_New(m)
	a = m.M
	if db != 0 {
		goto ky
	}
	n = l0
	o = l1
	p = b
	q = bX
	r = eQ
	s = a5
	t = 0
	u = e
	goto c
kx:
	uA = m.Env.PyErr_Occurred(m)
	a = m.M
	if uA == 0 {
		goto kz
	}
	Oy = m.G20
	Oz = *(*int32)(unsafe.Add(a, uint32(Oy)))
	OA = m.Env.PyErr_GivenExceptionMatches(m, uA, Oz)
	a = m.M
	if OA == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kz:
	uB = Fn4666(m, jo)
	a = m.M
	if uB == 0 {
		goto bn
	}
	bX = uB
	goto dt
ky:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bX
	OB = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = OB
	OC = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[43])))
	uC = 0
	uD = m.Env.PyObject_VectorcallMethod(m, OD, b+320, int32(-2147483645), uC)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if eR == uC {
		goto aC
	}
	uE = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < uE {
		goto aC
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = uF
	if uF != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	uG = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < uG {
		goto du
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = uH
	if uH != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
du:
	uI = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < uI {
		goto dv
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = uJ
	if uJ != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
dv:
	uK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < uK {
		goto dw
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = uL
	if uL != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
dw:
	if uD == 0 {
		v = cm
		w = eQ
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = uD
	if eS == 0 {
		goto aD
	}
	uM = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < uM {
		goto aD
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = uN
	if uN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	uO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < uO {
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = uO + 1
kA:
	uP = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[57])))
	jp = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[78])))
	OF = *(*int32)(unsafe.Add(a, uint32(jp)+12))
	dc = m.Env.X_PyDict_GetItem_KnownHash(m, OE, jp, OF)
	a = m.M
	if dc == 0 {
		goto kB
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < uQ {
		bz = dc
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = uQ + 1
	bz = dc
dx:
	jq = 782
	jr = m.Env.PyDict_New(m)
	a = m.M
	if jr != 0 {
		goto kC
	}
	n = l0
	o = l1
	p = b
	q = cm
	r = jq
	s = a6
	t = bz
	u = e
	goto c
kB:
	uR = m.Env.PyErr_Occurred(m)
	a = m.M
	if uR == 0 {
		goto kD
	}
	OG = m.G20
	OH = *(*int32)(unsafe.Add(a, uint32(OG)))
	OI = m.Env.PyErr_GivenExceptionMatches(m, uR, OH)
	a = m.M
	if OI == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kD:
	uS = Fn4666(m, jp)
	a = m.M
	if uS == 0 {
		goto bo
	}
	bz = uS
	goto dx
kC:
	dd = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dd
	if dd == 0 {
		n = l0
		o = l1
		p = b
		q = jr
		r = jq
		s = a6
		t = bz
		u = e
		goto c
	}
	OJ = m.G5
	uT = *(*int32)(unsafe.Add(a, uint32(OJ)))
	if 1073741823 < uT {
		goto kE
	}
	OK = m.G5
	*(*int32)(unsafe.Add(a, uint32(OK))) = uT + 1
kE:
	*(*int32)(unsafe.Add(a, uint32(dd)+20)) = jr
	OL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd)+16)) = OL
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bz
	OM = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a6
	I = m.Env.PyObject_VectorcallMethod(m, ON, b+320, int32(-2147483645), int32(0))
	a = m.M
	uU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < uU {
		goto dy
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = uV
	if uV != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dy:
	uW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < uW {
		goto dz
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = uX
	if uX != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dz:
	js = *(*int32)(unsafe.Add(a, uint32(b)+392))
	uY = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < uY {
		goto dA
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = uZ
	if uZ != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
dA:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jt
	if I == jt {
		v = jt
		w = jq
		goto d
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	OO = m.G13
	if u0 == OO {
		goto kF
	}
	OP = m.G11
	if u0 != OP {
		goto kG
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if u1 != 2 {
		de = u1
		goto dB
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(u2)))
	u3 = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < u3 {
		u4 = u2
		goto kH
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = u3 + 1
	OQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	u4 = OQ
kH:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(u4)+4))
	u5 = *(*int32)(unsafe.Add(a, uint32(jv)))
	if u5 <= 1073741823 {
		vc = u5
		jz = jv
		goto dC
	}
	df = jv
dD:
	vd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < vd {
		dh = df
		goto R
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ve
	if ve == 0 {
		vk = I
		vl = df
		goto dE
	}
	dh = df
R:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	O1 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = O1
	if eT == 0 {
		goto aE
	}
	vm = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < vm {
		goto aE
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = vn
	if vn != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
aE:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dh
	vo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = vo
	if eU == vo {
		goto aF
	}
	vp = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < vp {
		goto aF
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = vq
	if vq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
aF:
	O2 = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[41])))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	O3 = *(*int32)(unsafe.Add(a, uint32(jC)+4))
	vs = *(*int32)(unsafe.Add(a, uint32(O3)+72))
	if vs == 0 {
		goto kI
	}
	O4 = m.T0[vs].(func(*base.Module, int32, int32) int32)(m, jC, vr)
	a = m.M
	a7 = O4
kJ:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = a7
	vt = 784
	if a7 == 0 {
		bx = vt
		goto p
	}
	vu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vu {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = vu + 1
kK:
	vv = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = O6
	O7 = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a7
	di = m.Env.PyObject_VectorcallMethod(m, O7, b+320, int32(-2147483646), int32(0))
	a = m.M
	vw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vw {
		goto dF
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = vx
	if vx != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dF:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+392))
	vy = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < vy {
		goto dG
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = vz
	if vz != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
dG:
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jE
	if di == jE {
		v = jE
		w = vt
		goto d
	}
	O8 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	vA = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < vA {
		goto dH
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = vB
	if vB != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
dH:
	if O8 != di {
		goto dI
	}
	eV = 0
	O9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Pa = *(*int32)(unsafe.Add(a, uint32(c)+132))
	vC = m.Env.PySequence_Contains(m, O9, Pa)
	a = m.M
	if eV <= vC {
		goto kL
	}
	f = 785
	g = eV
	h = e
	goto a
dE:
	m.Env.X_Py_Dealloc(m, vk)
	a = m.M
	dh = vl
	goto R
kG:
	aK = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if aK != 0 {
		goto kM
	}
	am = 782
	an = I
	ao = e
	goto j
dC:
	*(*int32)(unsafe.Add(a, uint32(jz))) = vc + 1
	df = jz
	goto dD
kN:
	jx = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jx
	va = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < va {
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = va + 1
kO:
	jy = *(*int32)(unsafe.Add(a, uint32(I)+20))
	vb = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741824 <= vb {
		df = jy
		goto dD
	}
	vc = vb
	jz = jy
	goto dC
dB:
	if de < 3 {
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	OR = m.G1
	OS = m.G34
	OT = *(*int32)(unsafe.Add(a, uint32(OS)))
	OU = m.Env.PyErr_Format(m, OT, OR+107293, b+32)
	a = m.M
	am = 782
	an = I
	ao = e
	goto j
kF:
	u6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if u6 == 2 {
		goto kN
	}
	de = u6
	goto dB
kP:
	jw = 0
	u7 = 782
	if !(jw <= de) {
		aC = u7
		aD = jw
		aE = I
		aF = 0
		aG = e
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = de
	u8 = m.G1
	if de == 1 {
		goto kQ
	}
	u9 = 29282
kR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u8 + u9
	OV = m.G34
	OW = *(*int32)(unsafe.Add(a, uint32(OV)))
	OX = m.Env.PyErr_Format(m, OW, u8+56032, b+48)
	a = m.M
	aC = u7
	aD = jw
	aE = I
	aF = 0
	aG = e
	goto m
kQ:
	u9 = 107829
	goto kR
kM:
	vf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < vf {
		goto dJ
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = vg
	if vg != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
dJ:
	OY = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(OY)+112))
	jB = m.T0[jA].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jB
	if jB == 0 {
		Io = 0
		goto bp
	}
	dg = m.T0[jA].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	if dg == 0 {
		Io = 1
		goto bp
	}
	vh = 0
	OZ = m.T0[jA].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	O0 = Fn4934(m, OZ, 2)
	a = m.M
	if !(vh <= O0) {
		n = l0
		o = l1
		p = b
		q = vh
		r = 782
		s = aK
		t = dg
		u = e
		goto c
	}
	vi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < vi {
		dh = dg
		goto R
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = vj
	if vj != 0 {
		dh = dg
		goto R
	}
	vk = aK
	vl = dg
	goto dE
kI:
	O5 = m.Env.PyObject_GetAttr(m, jC, vr)
	a = m.M
	a7 = O5
	goto kJ
kS:
	Ps = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[40])))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Pt = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	vZ = *(*int32)(unsafe.Add(a, uint32(Pt)+72))
	if vZ == 0 {
		goto kT
	}
	Pu = m.T0[vZ].(func(*base.Module, int32, int32) int32)(m, jJ, vY)
	a = m.M
	co = Pu
kU:
	if co != 0 {
		goto kV
	}
	f = 792
	g = eV
	h = e
	goto a
dI:
	vD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = vD
	dj = 787
	Pb = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[80])))
	aO = Fn4654(m, Pc)
	a = m.M
	if aO == vD {
		bx = dj
		goto p
	}
	Pd = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[81])))
	jF = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Pe = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	vF = *(*int32)(unsafe.Add(a, uint32(Pe)+72))
	if vF == 0 {
		goto kW
	}
	Pf = m.T0[vF].(func(*base.Module, int32, int32) int32)(m, jF, vE)
	a = m.M
	bY = Pf
kX:
	if bY != 0 {
		goto kY
	}
	f = 788
	g = aO
	h = e
	goto a
kL:
	if vC != 0 {
		goto kS
	}
	goto dI
kW:
	Pg = m.Env.PyObject_GetAttr(m, jF, vE)
	a = m.M
	bY = Pg
	goto kX
kY:
	Ph = m.G1
	eW = m.Env.PyObject_Repr(m, bY)
	a = m.M
	if eW == 0 {
		goto br
	}
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[82])))
	Pj = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	Pk = m.G33
	if Pj == Pk {
		bA = eW
		goto kZ
	}
	vG = Fn4979(m, eW, Pi)
	a = m.M
	if vG == 0 {
		goto br
	}
	bA = vG
kZ:
	vH = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < vH {
		goto dK
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = vI
	if vI != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dK:
	vJ = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Pl
	Pm = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Pm
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bA
	Pn = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	vK = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	dk = Fn4980(m, b+320, 3, Pn+151, vK<<25>>31+int32(uint32(vK)>>2)&7)
	a = m.M
	if dk == 0 {
		n = l0
		o = l1
		p = b
		q = bA
		r = 788
		s = 0
		t = aO
		u = e
		goto c
	}
	vL = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < vL {
		goto dL
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = vM
	if vM != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dL:
	Po = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Pp = m.G32
	if Po == Pp {
		goto k0
	}
	bZ = aO
	eX = -2147483647
	eY = b + 380
aG:
	Pq = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = Pq
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dk
	vR = 0
	dm = Fn4655(m, bZ, eY, eX, vR)
	a = m.M
	Pr = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn4616(m, Pr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = vR
	vS = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < vS {
		goto dM
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = vT
	if vT != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
dM:
	vU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < vU {
		goto dN
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = vV
	if vV != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dN:
	if dm == 0 {
		bx = dj
		goto p
	}
	cn = 0
	Fn4693(m, dm, cn, cn, cn)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < vW {
		f = dj
		g = cn
		h = e
		goto a
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = vX
	if vX != 0 {
		f = dj
		g = cn
		h = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	f = dj
	g = cn
	h = e
	goto a
k0:
	jG = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jG
	dl = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	vN = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < vN {
		goto k1
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = vN + 1
k1:
	vO = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < vO {
		goto k2
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = vO + 1
k2:
	jH = 2
	jI = b + 376
	vP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < vP {
		bZ = dl
		eX = jH
		eY = jI
		goto aG
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = vQ
	if vQ != 0 {
		bZ = dl
		eX = jH
		eY = jI
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	bZ = dl
	eX = jH
	eY = jI
	goto aG
kT:
	Pv = m.Env.PyObject_GetAttr(m, jJ, vY)
	a = m.M
	co = Pv
	goto kU
kV:
	v0 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < v0 {
		goto dO
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = v1
	if v1 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
dO:
	Pw = m.G5
	if co == Pw {
		a1 = bU
		goto al
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	v2 = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+52))
	v4 = *(*int32)(unsafe.Add(a, uint32(v2)+56))
	if v4 == 0 {
		goto dP
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+4))
	if v5 == 0 {
		goto dP
	}
	Px = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, eZ, jK)
	a = m.M
	a8 = Px
dQ:
	if a8 != 0 {
		goto k3
	}
	f = 793
	g = eV
	h = e
	goto a
dP:
	if v3 == 0 {
		goto k4
	}
	Py = *(*int32)(unsafe.Add(a, uint32(v3)+12))
	if Py != 0 {
		Pz = Fn4973(m, eZ, jK)
		a = m.M
		a8 = Pz
		goto dQ
	}
k4:
	PA = Fn4974(m, eZ, jK)
	a = m.M
	a8 = PA
	goto dQ
k3:
	PB = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[40])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+128))
	PC = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(PC)+72))
	if v7 == 0 {
		goto k5
	}
	PD = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, jL, v6)
	a = m.M
	b0 = PD
k6:
	v8 = 793
	if b0 == 0 {
		am = v8
		an = a8
		ao = e
		goto j
	}
	PF = *(*int32)(unsafe.Add(a, uint32(c)+148))
	PG = m.Env.PyDict_SetItem(m, PF, b0, a8)
	a = m.M
	if 0 <= PG {
		goto k7
	}
	aC = v8
	aD = 0
	aE = a8
	aF = b0
	aG = e
	goto m
k5:
	PE = m.Env.PyObject_GetAttr(m, jL, v6)
	a = m.M
	b0 = PE
	goto k6
k7:
	v9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < v9 {
		goto dR
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = wa
	if wa != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dR:
	wb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < wb {
		a1 = bU
		goto al
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = wc
	if wc == 0 {
		Fg = a8
		Fh = bU
		goto b0
	}
	a1 = bU
	goto al
iw:
	wf = m.Env.PyErr_Occurred(m)
	a = m.M
	if wf == 0 {
		goto k8
	}
	PJ = m.G20
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)))
	PL = m.Env.PyErr_GivenExceptionMatches(m, wf, PK)
	a = m.M
	if PL == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
k8:
	wg = Fn4666(m, jM)
	a = m.M
	if wg == 0 {
		goto bs
	}
	ay = wg
	goto cn
ix:
	wj = m.Env.PyErr_Occurred(m)
	a = m.M
	if wj == 0 {
		goto dS
	}
	PO = m.G20
	PP = *(*int32)(unsafe.Add(a, uint32(PO)))
	PQ = m.Env.PyErr_GivenExceptionMatches(m, wj, PP)
	a = m.M
	if PQ != 0 {
		goto k9
	}
	wk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = wk
	gJ = wk
	goto H
dS:
	wl = Fn4666(m, jN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = wl
	if wl == 0 {
		gJ = bW
		goto H
	}
	goto iz
k9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dS
iA:
	wo = m.Env.PyErr_Occurred(m)
	a = m.M
	if wo == 0 {
		goto la
	}
	PT = m.G20
	PU = *(*int32)(unsafe.Add(a, uint32(PT)))
	PV = m.Env.PyErr_GivenExceptionMatches(m, wo, PU)
	a = m.M
	if PV == 0 {
		gJ = bW
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
la:
	wp = Fn4666(m, jO)
	a = m.M
	if wp == 0 {
		gJ = bW
		goto H
	}
	e1 = wp
	goto co
iB:
	PW = m.G62
	wq = *(*int32)(unsafe.Add(a, uint32(PW)))
	if 1073741823 < wq {
		goto lb
	}
	PX = m.G62
	*(*int32)(unsafe.Add(a, uint32(PX))) = wq + 1
lb:
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = e1
	PY = m.G62
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = PY
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	wr = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+52))
	wt = *(*int32)(unsafe.Add(a, uint32(wr)+56))
	if wt == 0 {
		goto dT
	}
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+4))
	if wu == 0 {
		goto dT
	}
	PZ = m.T0[wu].(func(*base.Module, int32, int32) int32)(m, e2, aV)
	a = m.M
	bB = PZ
dU:
	if bB != 0 {
		goto lc
	}
	wv = 0
	ba = wv
	bb = wv
	bc = 795
	bd = ay
	be = aV
	goto w
dT:
	if ws == 0 {
		goto ld
	}
	P0 = *(*int32)(unsafe.Add(a, uint32(ws)+12))
	if P0 != 0 {
		P1 = Fn4973(m, e2, aV)
		a = m.M
		bB = P1
		goto dU
	}
ld:
	P2 = Fn4974(m, e2, aV)
	a = m.M
	bB = P2
	goto dU
lc:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ww = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < ww {
		goto dV
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = wx
	if wx != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	wy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < wy {
		goto dW
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = wz
	if wz != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
dW:
	P3 = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[81])))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	P4 = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	wB = *(*int32)(unsafe.Add(a, uint32(P4)+72))
	if wB == 0 {
		goto le
	}
	P5 = m.T0[wB].(func(*base.Module, int32, int32) int32)(m, jQ, wA)
	a = m.M
	cp = P5
lf:
	wC = 795
	if cp != 0 {
		goto lg
	}
	n = l0
	o = l1
	p = b
	q = bB
	r = wC
	s = ay
	t = 0
	u = e
	goto c
le:
	P6 = m.Env.PyObject_GetAttr(m, jQ, wA)
	a = m.M
	cp = P6
	goto lf
lg:
	P7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	P8 = m.G32
	if P7 == P8 {
		goto lh
	}
	e3 = -2147483646
	bC = 0
	b1 = ay
	e4 = ak
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bC
	wH = 0
	bD = Fn4655(m, b1, e4, e3, wH)
	a = m.M
	if bC == wH {
		goto aI
	}
	wI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < wI {
		goto aI
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = wJ
	if wJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aI:
	wK = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < wK {
		goto dX
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = wL
	if wL != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dX:
	wM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < wM {
		goto dY
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = wN
	if wN != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
dY:
	wO = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < wO {
		goto dZ
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = wP
	if wP != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dZ:
	if bD == 0 {
		bx = wC
		goto p
	}
	P9 = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[81])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Qa = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	wR = *(*int32)(unsafe.Add(a, uint32(Qa)+76))
	if wR == 0 {
		goto li
	}
	Qb = m.T0[wR].(func(*base.Module, int32, int32, int32) int32)(m, jT, wQ, bD)
	a = m.M
	wS = Qb
lj:
	wT = 0
	if wT <= wS {
		goto lk
	}
	aC = 795
	aD = wT
	aE = bD
	aF = 0
	aG = e
	goto m
lh:
	dp = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	wD = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < wD {
		goto ll
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = wD + 1
ll:
	wE = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < wE {
		goto lm
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = wE + 1
lm:
	jR = 3
	jS = b + 320
	wF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < wF {
		e3 = jR
		bC = dq
		b1 = dp
		e4 = jS
		goto aH
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = wG
	if wG != 0 {
		e3 = jR
		bC = dq
		b1 = dp
		e4 = jS
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	e3 = jR
	bC = dq
	b1 = dp
	e4 = jS
	goto aH
li:
	Qc = m.Env.PyObject_SetAttr(m, jT, wQ, bD)
	a = m.M
	wS = Qc
	goto lj
lk:
	wU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < wU {
		goto d0
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = wV
	if wV != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
d0:
	Qd = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[81])))
	jU = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Qe = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	wX = *(*int32)(unsafe.Add(a, uint32(Qe)+72))
	if wX == 0 {
		goto ln
	}
	Qf = m.T0[wX].(func(*base.Module, int32, int32) int32)(m, jU, wW)
	a = m.M
	jV = Qf
lo:
	dr = 0
	if jV != 0 {
		goto lp
	}
	f = 796
	g = dr
	h = e
	goto a
ln:
	Qg = m.Env.PyObject_GetAttr(m, jU, wW)
	a = m.M
	jV = Qg
	goto lo
lp:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jV
	if e5 == 0 {
		goto aJ
	}
	wY = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < wY {
		goto aJ
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = wZ
	if wZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
aJ:
	jW = *(*int32)(unsafe.Add(a, uint32(c)+128))
	w0 = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < w0 {
		w1 = jW
		goto lq
	}
	*(*int32)(unsafe.Add(a, uint32(jW))) = w0 + 1
	Qh = *(*int32)(unsafe.Add(a, uint32(c)+128))
	w1 = Qh
lq:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = w1
	if e6 == 0 {
		goto aK
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < w2 {
		goto aK
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = w3
	if w3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
aK:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Qi = m.G26
	if ds == Qi {
		goto d1
	}
	Qj = m.G14
	if ds == Qj {
		goto d1
	}
	Qk = m.G5
	if ds != Qk {
		goto lr
	}
d1:
	Ql = m.G26
	w6 = base.B2i32(ds == Ql)
ls:
	if w6 == 0 {
		dA = bD
		goto C
	}
	Qm = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[85])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Qn = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	w8 = *(*int32)(unsafe.Add(a, uint32(Qn)+72))
	if w8 == 0 {
		goto lt
	}
	Qo = m.T0[w8].(func(*base.Module, int32, int32) int32)(m, jX, w7)
	a = m.M
	af = Qo
lu:
	if af != 0 {
		goto lv
	}
	f = 800
	g = dr
	h = e
	goto a
lt:
	Qp = m.Env.PyObject_GetAttr(m, jX, w7)
	a = m.M
	af = Qp
	goto lu
lw:
	v = w4
	w = 799
	goto d
lr:
	w4 = 0
	w5 = m.Env.PyObject_IsTrue(m, ds)
	a = m.M
	if w5 < w4 {
		goto lw
	}
	w6 = w5
	goto ls
lv:
	Qq = m.G26
	if af == Qq {
		goto d2
	}
	Qr = m.G14
	if af == Qr {
		goto d2
	}
	Qs = m.G5
	if af != Qs {
		goto lx
	}
d2:
	Qt = m.G26
	xb = base.B2i32(af == Qt)
ly:
	xc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < xc {
		goto d3
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = xd
	if xd != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
d3:
	if xb == 0 {
		dA = af
		goto C
	}
	Qu = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[81])))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Qv = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	xf = *(*int32)(unsafe.Add(a, uint32(Qv)+72))
	if xf == 0 {
		goto lz
	}
	Qw = m.T0[xf].(func(*base.Module, int32, int32) int32)(m, jY, xe)
	a = m.M
	jZ = Qw
lA:
	if jZ != 0 {
		goto lB
	}
	f = 802
	g = dr
	h = e
	goto a
lz:
	Qx = m.Env.PyObject_GetAttr(m, jY, xe)
	a = m.M
	jZ = Qx
	goto lA
lC:
	bt = 800
	bu = w9
	bv = af
	bw = e
	goto q
lx:
	w9 = 0
	xa = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if xa < w9 {
		goto lC
	}
	xb = xa
	goto ly
lB:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = jZ
	if e7 == 0 {
		goto aL
	}
	xg = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < xg {
		goto aL
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = xh
	if xh != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
aL:
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		f = 804
		g = dr
		h = e
		goto a
	}
	Qy = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	QA = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[85])))
	QB = m.Env.PyObject_GetOptionalAttr(m, Qz, QA, b+320)
	a = m.M
	if QB != 0 {
		goto lD
	}
	xi = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < xi {
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = xi + 1
lE:
	aW = bE
lF:
	xk = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < xk {
		goto d4
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = xl
	if xl != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
d4:
	xm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < xm {
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = xm + 1
lG:
	xn = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = xn
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = xn
	QC = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aW
	dt = 0
	xo = m.Env.PyObject_VectorcallMethod(m, QD, b+320, int32(-2147483645), dt)
	a = m.M
	xp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < xp {
		goto aM
	}
	j0 = xp + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = j0
	if j0 != 0 {
		xr = j0
		goto lH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	xq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < xq {
		goto aM
	}
	xr = xq
lH:
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = xs
	if xs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aM:
	if xo == 0 {
		v = dt
		w = 805
		goto d
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = xo
	xt = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < xt {
		goto d5
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = xu
	if xu != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
d5:
	QE = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[86])))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	QF = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	xw = *(*int32)(unsafe.Add(a, uint32(QF)+72))
	if xw == 0 {
		goto lI
	}
	QG = m.T0[xw].(func(*base.Module, int32, int32) int32)(m, j3, xv)
	a = m.M
	j4 = QG
lJ:
	if j4 != 0 {
		goto lK
	}
	v = dt
	w = 806
	goto d
lL:
	j1 = 0
	ba = j1
	bb = j1
	bc = 803
	bd = j1
	be = bE
	goto w
lD:
	xj = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if xj == 0 {
		goto lL
	}
	aW = xj
	goto lF
lI:
	QH = m.Env.PyObject_GetAttr(m, j3, xv)
	a = m.M
	j4 = QH
	goto lJ
lK:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j4
	if e8 == 0 {
		goto aN
	}
	xx = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < xx {
		goto aN
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = xy
	if xy != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
aN:
	xz = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[57])))
	j5 = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[87])))
	QJ = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	du = m.Env.X_PyDict_GetItem_KnownHash(m, QI, j5, QJ)
	a = m.M
	if du == 0 {
		goto lM
	}
	xA = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < xA {
		az = du
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = xA + 1
	az = du
d6:
	QN = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[40])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	QO = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	xE = *(*int32)(unsafe.Add(a, uint32(QO)+72))
	if xE == 0 {
		goto lN
	}
	QP = m.T0[xE].(func(*base.Module, int32, int32) int32)(m, j6, xD)
	a = m.M
	aX = QP
lO:
	if aX != 0 {
		goto lP
	}
	n = l0
	o = l1
	p = b
	q = dt
	r = 810
	s = az
	t = 0
	u = e
	goto c
lM:
	xB = m.Env.PyErr_Occurred(m)
	a = m.M
	if xB == 0 {
		goto lQ
	}
	QK = m.G20
	QL = *(*int32)(unsafe.Add(a, uint32(QK)))
	QM = m.Env.PyErr_GivenExceptionMatches(m, xB, QL)
	a = m.M
	if QM == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
lQ:
	xC = Fn4666(m, j5)
	a = m.M
	if xC == 0 {
		goto bt
	}
	az = xC
	goto d6
lN:
	QQ = m.Env.PyObject_GetAttr(m, j6, xD)
	a = m.M
	aX = QQ
	goto lO
lP:
	xF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = xF
	xG = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[57])))
	j7 = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[88])))
	QS = *(*int32)(unsafe.Add(a, uint32(j7)+12))
	dv = m.Env.X_PyDict_GetItem_KnownHash(m, QR, j7, QS)
	a = m.M
	if dv == xF {
		goto lR
	}
	xH = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < xH {
		goto lS
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = xH + 1
lS:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dv
	e9 = dv
lT:
	QW = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	QX = m.G32
	if QW != QX {
		fa = -2147483648
		fb = ak
		goto aO
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	xK = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < xK {
		goto lU
	}
	*(*int32)(unsafe.Add(a, uint32(j9))) = xK + 1
lU:
	xL = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < xL {
		goto lV
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = xL + 1
lV:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ka
	kc = 1
	kd = b + 320
	xM = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < xM {
		fa = kc
		fb = kd
		goto aO
	}
	xN = xM + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = xN
	if xN != 0 {
		fa = kc
		fb = kd
		goto aO
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
	fa = kc
	fb = kd
aO:
	QY = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = QY
	QZ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = QZ
	Q0 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dw
	if dw == 0 {
		goto aP
	}
	xO = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < xO {
		xP = dw
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = xO + 1
	Q1 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	xP = Q1
lW:
	Q2 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	bF = m.Env.PyObject_Vectorcall(m, Q2, fb, fa, xP)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fc == 0 {
		goto aQ
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < xQ {
		goto aQ
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = xR
	if xR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	ke = *(*int32)(unsafe.Add(a, uint32(b)+384))
	xS = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < xS {
		goto d7
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = xT
	if xT != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	kf = *(*int32)(unsafe.Add(a, uint32(b)+388))
	xU = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < xU {
		goto d8
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = xV
	if xV != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
d8:
	xW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = xW
	if bF == xW {
		goto aP
	}
	Q3 = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[41])))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Q4 = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	xY = *(*int32)(unsafe.Add(a, uint32(Q4)+72))
	if xY == 0 {
		goto lX
	}
	Q5 = m.T0[xY].(func(*base.Module, int32, int32) int32)(m, kg, xX)
	a = m.M
	kh = Q5
lY:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kh
	x0 = 0
	if kh != 0 {
		goto lZ
	}
	ba = bF
	bb = x0
	bc = 812
	bd = az
	be = aX
	goto w
lX:
	Q6 = m.Env.PyObject_GetAttr(m, kg, xX)
	a = m.M
	kh = Q6
	goto lY
d9:
	ba = xZ
	bb = 0
	bc = 811
	bd = az
	be = aX
	goto w
aP:
	xZ = 0
	goto d9
lR:
	xI = m.Env.PyErr_Occurred(m)
	a = m.M
	if xI == 0 {
		goto ea
	}
	QT = m.G20
	QU = *(*int32)(unsafe.Add(a, uint32(QT)))
	QV = m.Env.PyErr_GivenExceptionMatches(m, xI, QU)
	a = m.M
	if QV != 0 {
		goto l0
	}
	xJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = xJ
	xZ = xJ
	goto d9
ea:
	j8 = Fn4666(m, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = j8
	if j8 == 0 {
		goto aP
	}
	e9 = j8
	goto lT
l0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ea
lZ:
	Q7 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[89])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Q8 = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	x2 = *(*int32)(unsafe.Add(a, uint32(Q8)+72))
	if x2 == 0 {
		goto l1
	}
	Q9 = m.T0[x2].(func(*base.Module, int32, int32) int32)(m, ki, x1)
	a = m.M
	kj = Q9
l2:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kj
	if kj != 0 {
		goto l3
	}
	ba = bF
	bb = x0
	bc = 813
	bd = az
	be = aX
	goto w
l1:
	Ra = m.Env.PyObject_GetAttr(m, ki, x1)
	a = m.M
	kj = Ra
	goto l2
l3:
	Rb = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Rc = m.G32
	if Rb == Rc {
		goto l4
	}
	a9 = 0
	fd = cQ
	bG = az
	fe = -2147483648
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aX
	Rd = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = Rd
	Re = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = Re
	Rf = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Rf
	Rg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Rg
	Rh = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dz
	if dz != 0 {
		goto l5
	}
	yp = bF
	yq = a9
	yr = bG
	ys = aX
l6:
	kq = yp
	kr = yq
	ks = 807
	kt = yr
	ku = ys
	goto im
l4:
	dx = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(az)+12))
	x3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < x3 {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = x3 + 1
l7:
	x4 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < x4 {
		goto l8
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = x4 + 1
l8:
	kk = 1
	kl = b + 320
	x5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < x5 {
		a9 = dy
		fd = kl
		bG = dx
		fe = kk
		goto aR
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = x6
	if x6 != 0 {
		a9 = dy
		fd = kl
		bG = dx
		fe = kk
		goto aR
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	a9 = dy
	fd = kl
	bG = dx
	fe = kk
	goto aR
l5:
	x7 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < x7 {
		x8 = dz
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = x7 + 1
	Ri = *(*int32)(unsafe.Add(a, uint32(b)+392))
	x8 = Ri
l9:
	x9 = m.Env.PyObject_Vectorcall(m, bG, fd, fe, x8)
	a = m.M
	if a9 == 0 {
		goto aS
	}
	ya = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ya {
		goto aS
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = yb
	if yb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aS:
	yc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < yc {
		goto eb
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = yd
	if yd != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
eb:
	ye = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ye {
		goto ec
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = yf
	if yf != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ec:
	km = *(*int32)(unsafe.Add(a, uint32(b)+388))
	yg = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < yg {
		goto ed
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = yh
	if yh != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	kn = *(*int32)(unsafe.Add(a, uint32(b)+384))
	yi = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < yi {
		goto ee
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = yj
	if yj != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	ko = *(*int32)(unsafe.Add(a, uint32(b)+392))
	yk = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < yk {
		goto ef
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = yl
	if yl != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
ef:
	ym = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ym
	yn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < yn {
		goto eg
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = yo
	if yo != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
eg:
	kp = 0
	if x9 != 0 {
		goto iu
	}
	yp = ym
	yq = kp
	yr = kp
	ys = kp
	goto l6
in:
	yz = m.Env.PyErr_Occurred(m)
	a = m.M
	if yz == 0 {
		goto eh
	}
	Rl = m.G20
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)))
	Rn = m.Env.PyErr_GivenExceptionMatches(m, yz, Rm)
	a = m.M
	if Rn != 0 {
		goto ma
	}
	yA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = yA
	f = 816
	g = yA
	h = e
	goto a
eh:
	kx = Fn4666(m, kw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = kx
	if kx == 0 {
		Im = dr
		In = e
		goto bu
	}
	fj = kx
	goto ip
ma:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eh
mb:
	yQ = Fn4994(m, l0, dE, b+396)
	a = m.M
	yR = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < yR {
		goto ei
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = yS
	if yS != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ei:
	if yQ == 1 {
		goto mc
	}
	if yQ == 0 {
		goto md
	}
	f = 816
	g = 0
	h = e
	goto a
is:
	yF = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < yF {
		yG = dD
		goto me
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = yF + 1
	Rx = *(*int32)(unsafe.Add(a, uint32(b)+384))
	yG = Rx
me:
	Ry = *(*int32)(unsafe.Add(a, uint32(b)+392))
	dE = m.Env.PyObject_Vectorcall(m, Ry, fk, fl, yG)
	a = m.M
	if bf == 0 {
		goto aT
	}
	yH = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < yH {
		goto aT
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = yI
	if yI != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aT:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+384))
	yJ = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < yJ {
		goto ej
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(kC))) = yK
	if yK != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
ej:
	yL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = yL
	kD = *(*int32)(unsafe.Add(a, uint32(b)+392))
	yM = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < yM {
		goto ek
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = yN
	if yN != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	if dE != 0 {
		goto mb
	}
	yO = yL
	goto it
md:
	Rz = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	i = Rz
	H = 2
	A = dA
	ae = bU
	goto h
mc:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bU
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fm == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	yT = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < yT {
		goto aU
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = yU
	if yU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aj = b
	goto i
h8:
	RE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	kE = RE
	goto h9
ia:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if fn == 0 {
		goto aV
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < yZ {
		goto aV
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = y0
	if y0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
aV:
	y1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = y1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if fo == y1 {
		goto aW
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < y2 {
		goto aW
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = y3
	if y3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
aW:
	y4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = y4
	fp = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fp == y4 {
		goto aX
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < y5 {
		goto aX
	}
	y6 = y5 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = y6
	if y6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
aX:
	y7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = y7
	y8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fq = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y8))) = aU
	if fq == y7 {
		goto aY
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < y9 {
		goto aY
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = za
	if za != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
aY:
	if av == 0 {
		goto aZ
	}
	zb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < zb {
		goto aZ
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = zc
	if zc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aZ:
	if au == 0 {
		goto B
	}
	zd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < zd {
		goto B
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ze
	if ze != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto B
h6:
	RN = m.G1
	RO = m.Env.Py_EnterRecursiveCall(m, RN+14230)
	a = m.M
	if RO != 0 {
		bH = 0
		goto ak
	}
	zh = m.T0[zg].(func(*base.Module, int32, int32, int32) int32)(m, ad, zf, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if zh != 0 {
		bH = zh
		goto ak
	}
	RP = m.Env.PyErr_Occurred(m)
	a = m.M
	if RP != 0 {
		goto mf
	}
	RQ = m.G1
	RR = m.G24
	RS = *(*int32)(unsafe.Add(a, uint32(RR)))
	m.Env.PyErr_SetString(m, RS, RQ+53462)
	a = m.M
mf:
	bH = 0
	goto ak
h7:
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fr == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	zo = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < zo {
		goto a0
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = zp
	if zp != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 12
	aj = b
	goto i
h4:
	RZ = m.G1
	R0 = m.Env.Py_EnterRecursiveCall(m, RZ+14230)
	a = m.M
	if R0 != 0 {
		bI = 0
		goto aj
	}
	zD = m.T0[zC].(func(*base.Module, int32, int32, int32) int32)(m, ad, cq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if zD != 0 {
		bI = zD
		goto aj
	}
	R1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if R1 != 0 {
		goto mg
	}
	R2 = m.G1
	R3 = m.G24
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)))
	m.Env.PyErr_SetString(m, R4, R2+53462)
	a = m.M
mg:
	bI = 0
	goto aj
h5:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	R6 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = R6
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = R7
	zM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = zM
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = zM
	R8 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = R8
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 11
	aj = b
	goto i
hW:
	zQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < zQ {
		goto mh
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = zQ + 1
mh:
	kK = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	zR = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < zR {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(kK))) = zR + 1
mi:
	Sb = m.Env.PyException_GetTraceback(m, b2)
	a = m.M
	fv = Sb
	fw = kK
	fx = b2
	goto hX
mj:
	i = Ao
	H = 15
	cg = kV
	au = fv
	av = fw
	aU = fx
	goto h
mk:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fw
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = fx
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = fv
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fB == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Ap = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < Ap {
		goto a1
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = Aq
	if Aq != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 10
	aj = b
	goto i
ml:
	Ao = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Ao
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	goto mj
hY:
	zU = m.Env.PyErr_Occurred(m)
	a = m.M
	if zU == 0 {
		goto el
	}
	Se = m.G20
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)))
	Sg = m.Env.PyErr_GivenExceptionMatches(m, zU, Sf)
	a = m.M
	if Sg != 0 {
		goto mm
	}
	zV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = zV
	bK = zV
	goto r
el:
	zW = Fn4666(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = zW
	zX = 0
	if zW == zX {
		bK = zX
		goto r
	}
	goto h0
mm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto el
h1:
	Sk = m.Env.PyObject_GetAttr(m, kM, zY)
	a = m.M
	ag = Sk
	goto h2
h3:
	Sq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Sr = m.G9
	if Sq != Sr {
		goto mn
	}
	Ss = *(*int32)(unsafe.Add(a, uint32(ag)))
	if Ss != 1 {
		goto mo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ag
D:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Su = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	Sv = m.G32
	if Su != Sv {
		bJ = 0
		fz = ak
		fA = -2147483647
		goto a2
	}
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(kN)+12))
	z8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < z8 {
		goto mp
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = z8 + 1
mp:
	z9 = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < z9 {
		goto mq
	}
	*(*int32)(unsafe.Add(a, uint32(kO))) = z9 + 1
mq:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kO
	kQ = 2
	kR = b + 320
	Aa = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < Aa {
		bJ = dF
		fz = kR
		fA = kQ
		goto a2
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = Ab
	if Ab != 0 {
		bJ = dF
		fz = kR
		fA = kQ
		goto a2
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
	bJ = dF
	fz = kR
	fA = kQ
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bJ
	Sw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Sw
	Sx = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Sy = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Sz = Fn4655(m, Sx, fz, fA, Sy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Sz
	if bJ == 0 {
		goto a3
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Ac {
		goto a3
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Ad
	if Ad != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
a3:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Ae = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < Ae {
		goto em
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = Af
	if Af != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
em:
	Ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Ag
	kT = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Ah = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < Ah {
		goto en
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = Ai
	if Ai != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
en:
	Aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Aj
	Ak = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if Ak == Aj {
		bK = Ag
		goto r
	}
	Al = Fn4994(m, l0, Ak, b+396)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Am = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < Am {
		goto eo
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = An
	if An != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
eo:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kV
	if Al == 1 {
		goto mk
	}
	if Al == 0 {
		goto ml
	}
	bK = kV
	goto r
ep:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto D
mn:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ag
	z4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = z4
	St = m.G9
	z5 = Fn4655(m, St, b+324, -2147483647, z4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = z5
	if z5 != 0 {
		goto mr
	}
	bK = ag
	goto r
mo:
	z1 = m.Env.PyDict_Copy(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = z1
	if z1 == 0 {
		bK = ag
		goto r
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < z2 {
		goto D
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = z3
	if z3 == 0 {
		goto ep
	}
	goto D
mr:
	z6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < z6 {
		goto D
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = z7
	if z7 != 0 {
		goto D
	}
	goto ep
hR:
	SF = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	kW = SF
	goto hS
hT:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fC == 0 {
		goto a4
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < Aw {
		goto a4
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = Ax
	if Ax != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
a4:
	Ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Ay
	fD = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if fD == Ay {
		goto a5
	}
	Az = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < Az {
		goto a5
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = AA
	if AA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
a5:
	AB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = AB
	fE = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if fE == AB {
		goto a6
	}
	AC = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < AC {
		goto a6
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = AD
	if AD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
a6:
	AE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = AE
	AF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fF = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AF))) = aT
	if fF == AE {
		goto a7
	}
	AG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < AG {
		goto a7
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = AH
	if AH != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
a7:
	if as == 0 {
		goto a8
	}
	AI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < AI {
		goto a8
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = AJ
	if AJ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a8:
	if at == 0 {
		goto A
	}
	AK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < AK {
		goto A
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = AL
	if AL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto A
hP:
	SO = m.G1
	SP = m.Env.Py_EnterRecursiveCall(m, SO+14230)
	a = m.M
	if SP != 0 {
		bL = 0
		goto ae
	}
	AO = m.T0[AN].(func(*base.Module, int32, int32, int32) int32)(m, ac, AM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if AO != 0 {
		bL = AO
		goto ae
	}
	SQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if SQ != 0 {
		goto ms
	}
	SR = m.G1
	SS = m.G24
	ST = *(*int32)(unsafe.Add(a, uint32(SS)))
	m.Env.PyErr_SetString(m, ST, SR+53462)
	a = m.M
ms:
	bL = 0
	goto ae
hQ:
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fG == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	AV = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < AV {
		goto a9
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = AW
	if AW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	aj = b
	goto i
hN:
	S3 = m.G1
	S4 = m.Env.Py_EnterRecursiveCall(m, S3+14230)
	a = m.M
	if S4 != 0 {
		bM = 0
		goto ad
	}
	AZ = m.T0[AY].(func(*base.Module, int32, int32, int32) int32)(m, ac, cr, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if AZ != 0 {
		bM = AZ
		goto ad
	}
	S5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if S5 != 0 {
		goto mt
	}
	S6 = m.G1
	S7 = m.G24
	S8 = *(*int32)(unsafe.Add(a, uint32(S7)))
	m.Env.PyErr_SetString(m, S8, S6+53462)
	a = m.M
mt:
	bM = 0
	goto ad
hO:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	Ta = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = Ta
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = Tb
	A8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = A8
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = A8
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = Tc
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	aj = b
	goto i
hI:
	Bc = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Bc {
		goto mu
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = Bc + 1
mu:
	k2 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	Bd = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < Bd {
		goto mv
	}
	*(*int32)(unsafe.Add(a, uint32(k2))) = Bd + 1
mv:
	Tf = m.Env.PyException_GetTraceback(m, b4)
	a = m.M
	fH = k2
	fI = Tf
	fJ = b4
	goto hJ
hK:
	Tj = m.Env.PyObject_GetAttr(m, k3, Be)
	a = m.M
	bg = Tj
	goto hL
mw:
	i = Bx
	H = 8
	as = fH
	at = fI
	aT = fJ
	goto h
mx:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fI
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = fJ
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = fH
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fK == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	By = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < By {
		goto ba
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = Bz
	if Bz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	aj = b
	goto i
my:
	Bx = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Bx
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	goto mw
hM:
	To = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Tp = m.G9
	if To != Tp {
		goto mz
	}
	Tq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if Tq != 1 {
		goto mA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bg
x:
	Bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Bm
	Ts = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[91])))
	Bo = *(*int32)(unsafe.Add(a, uint32(b)+388))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Tt = *(*int32)(unsafe.Add(a, uint32(k7)+4))
	Bp = *(*int32)(unsafe.Add(a, uint32(Tt)+64))
	if Bp == Bm {
		goto mB
	}
	Tu = m.G1
	Tv = m.Env.Py_EnterRecursiveCall(m, Tu+14230)
	a = m.M
	if Tv != 0 {
		goto bb
	}
	Bq = m.T0[Bp].(func(*base.Module, int32, int32, int32) int32)(m, k7, Bn, Bo)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Bq == 0 {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Bq
mD:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Bs = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < Bs {
		goto eq
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = Bt
	if Bt != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	TA = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Bu = Fn4994(m, l0, TA, b+396)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Bv = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < Bv {
		goto er
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = Bw
	if Bw != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, k9)
	a = m.M
er:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	if Bu == 1 {
		goto mx
	}
	if Bu == 0 {
		goto my
	}
	goto v
mz:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bg
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = k5
	Tr = m.G9
	Bj = Fn4655(m, Tr, b+324, -2147483647, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Bj
	if Bj == k5 {
		goto v
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Bk = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < Bk {
		goto x
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = Bl
	if Bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
	goto x
mA:
	Bg = m.Env.PyDict_Copy(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Bg
	if Bg == 0 {
		goto v
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Bh = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < Bh {
		goto x
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(k4))) = Bi
	if Bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
	goto x
mB:
	Br = m.Env.PyObject_Call(m, k7, Bn, Bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Br
	if Br == 0 {
		goto v
	}
	goto mD
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	goto v
mC:
	Tw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Tw != 0 {
		goto bb
	}
	Tx = m.G1
	Ty = m.G24
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)))
	m.Env.PyErr_SetString(m, Tz, Tx+53462)
	a = m.M
	goto bb
hD:
	TH = m.Env.PyObject_GetAttr(m, la, BB)
	a = m.M
	lb = TH
	goto hE
hF:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lb
	BD = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < BD {
		goto es
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = BE
	if BE != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
es:
	TI = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[92])))
	ld = *(*int32)(unsafe.Add(a, uint32(c)+124))
	TJ = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	BG = *(*int32)(unsafe.Add(a, uint32(TJ)+72))
	if BG == 0 {
		goto mE
	}
	TK = m.T0[BG].(func(*base.Module, int32, int32) int32)(m, ld, BF)
	a = m.M
	aP = TK
mF:
	if aP != 0 {
		goto mG
	}
	f = 829
	g = dG
	h = e
	goto a
mE:
	TL = m.Env.PyObject_GetAttr(m, ld, BF)
	a = m.M
	aP = TL
	goto mF
mG:
	TM = m.G26
	if aP == TM {
		goto et
	}
	TN = m.G14
	if aP == TN {
		goto et
	}
	TO = m.G5
	if aP != TO {
		goto mH
	}
et:
	TP = m.G26
	BJ = base.B2i32(aP == TP)
mI:
	BK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < BK {
		goto eu
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = BL
	if BL != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
eu:
	if BJ == 0 {
		goto mJ
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = le
	BM = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < BM {
		goto mK
	}
	*(*int32)(unsafe.Add(a, uint32(le))) = BM + 1
mK:
	TQ = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[92])))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+124))
	TR = *(*int32)(unsafe.Add(a, uint32(lf)+4))
	BO = *(*int32)(unsafe.Add(a, uint32(TR)+72))
	if BO == 0 {
		goto mL
	}
	TS = m.T0[BO].(func(*base.Module, int32, int32) int32)(m, lf, BN)
	a = m.M
	fL = TS
mM:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fL
	BP = 830
	if fL == 0 {
		f = BP
		g = dG
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fL
	TU = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = TU
	TV = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[93])))
	BQ = 0
	cs = m.Env.PyObject_VectorcallMethod(m, TW, b+320, int32(-2147483646), BQ)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fM == BQ {
		goto bc
	}
	BR = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < BR {
		goto bc
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = BS
	if BS != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	lg = *(*int32)(unsafe.Add(a, uint32(b)+384))
	BT = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < BT {
		goto ev
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = BU
	if BU != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, lg)
	a = m.M
ev:
	lh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lh
	if cs == lh {
		v = lh
		w = BP
		goto d
	}
	BV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < BV {
		cy = cs
		goto u
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = BW
	if BW == 0 {
		Fg = cs
		Fh = ae
		goto b0
	}
	cy = cs
	goto u
mJ:
	TX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	TY = m.G5
	if TX != TY {
		goto ew
	}
	TZ = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(TZ)+uint32(_consts[41])))
	li = *(*int32)(unsafe.Add(a, uint32(c)+128))
	T1 = *(*int32)(unsafe.Add(a, uint32(li)+4))
	BY = *(*int32)(unsafe.Add(a, uint32(T1)+72))
	if BY == 0 {
		goto mN
	}
	T2 = m.T0[BY].(func(*base.Module, int32, int32) int32)(m, li, BX)
	a = m.M
	bN = T2
mO:
	if bN != 0 {
		goto mP
	}
	f = 832
	g = dG
	h = e
	goto a
mL:
	TT = m.Env.PyObject_GetAttr(m, lf, BN)
	a = m.M
	fL = TT
	goto mM
mQ:
	bt = 829
	bu = BH
	bv = aP
	bw = e
	goto q
mH:
	BH = 0
	BI = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if BI < BH {
		goto mQ
	}
	BJ = BI
	goto mI
ew:
	T6 = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[94])))
	lj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	T7 = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	B4 = *(*int32)(unsafe.Add(a, uint32(T7)+72))
	if B4 == 0 {
		goto mR
	}
	T8 = m.T0[B4].(func(*base.Module, int32, int32) int32)(m, lj, B3)
	a = m.M
	aL = T8
mS:
	B5 = 835
	if aL == 0 {
		f = B5
		g = dG
		h = e
		goto a
	}
	Ua = m.G26
	if aL == Ua {
		goto ex
	}
	Ub = m.G14
	if aL == Ub {
		goto ex
	}
	Uc = m.G5
	if aL != Uc {
		goto mT
	}
ex:
	Ud = m.G26
	B8 = base.B2i32(aL == Ud)
mU:
	B9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < B9 {
		goto ey
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Ca
	if Ca != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ey:
	if B8 == 0 {
		goto ez
	}
	lk = 0
	Ue = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Uf = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Cb = m.Env.PySequence_Contains(m, Ue, Uf)
	a = m.M
	if Cb < lk {
		f = B5
		g = lk
		h = e
		goto a
	}
	if Cb != 1 {
		goto ez
	}
	Ug = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Uh = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Cc = Fn4975(m, Ug, Uh)
	a = m.M
	if Cc != 0 {
		goto mV
	}
	f = 836
	g = lk
	h = e
	goto a
mN:
	T3 = m.Env.PyObject_GetAttr(m, li, BX)
	a = m.M
	bN = T3
	goto mO
mP:
	BZ = 0
	T4 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[75])))
	B0 = Fn4982(m, bN, T5)
	a = m.M
	if !(BZ <= B0) {
		aC = 832
		aD = BZ
		aE = bN
		aF = 0
		aG = e
		goto m
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < B1 {
		goto eA
	}
	B2 = B1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = B2
	if B2 != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
eA:
	if B0 != 0 {
		cy = bN
		goto u
	}
	goto ew
mR:
	T9 = m.Env.PyObject_GetAttr(m, lj, B3)
	a = m.M
	aL = T9
	goto mS
mV:
	WQ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = Cc
	Fn4616(m, WQ)
	a = m.M
	aB = aL
	goto o
ez:
	Cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Cd
	Ce = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[57])))
	ll = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[95])))
	Uj = *(*int32)(unsafe.Add(a, uint32(ll)+12))
	fN = m.Env.X_PyDict_GetItem_KnownHash(m, Ui, ll, Uj)
	a = m.M
	if fN == Cd {
		goto mW
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < Cf {
		goto mX
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = Cf + 1
mX:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fN
mY:
	Un = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[81])))
	lm = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Uo = *(*int32)(unsafe.Add(a, uint32(lm)+4))
	Ck = *(*int32)(unsafe.Add(a, uint32(Uo)+72))
	if Ck == 0 {
		goto mZ
	}
	Up = m.T0[Ck].(func(*base.Module, int32, int32) int32)(m, lm, Cj)
	a = m.M
	ct = Up
m0:
	fO = 837
	if ct == 0 {
		bx = fO
		goto p
	}
	ln = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Ur = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	Us = m.G32
	if Ur != Us {
		fP = ak
		fQ = -2147483647
		goto bd
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(ln)+8))
	Cl = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < Cl {
		goto m1
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = Cl + 1
m1:
	Cm = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < Cm {
		goto m2
	}
	*(*int32)(unsafe.Add(a, uint32(lp))) = Cm + 1
m2:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = lp
	lr = 2
	ls = b + 320
	Cn = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < Cn {
		fP = ls
		fQ = lr
		goto bd
	}
	Co = Cn + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = Co
	if Co != 0 {
		fP = ls
		fQ = lr
		goto bd
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
	fP = ls
	fQ = lr
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ct
	Ut = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Ut
	Uu = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Cp = 0
	aY = Fn4655(m, Uu, fP, fQ, Cp)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if fR == Cp {
		goto be
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < Cq {
		goto be
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = Cr
	if Cr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	Cs = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < Cs {
		goto eB
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = Ct
	if Ct != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
eB:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Cu = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < Cu {
		goto eC
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = Cv
	if Cv != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
eC:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fS
	if aY == fS {
		v = fS
		w = fO
		goto d
	}
	Uv = m.G26
	if aY == Uv {
		goto eD
	}
	Uw = m.G14
	if aY == Uw {
		goto eD
	}
	Ux = m.G5
	if aY != Ux {
		goto m3
	}
eD:
	Uy = m.G26
	Cy = base.B2i32(aY == Uy)
m4:
	Cz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Cz {
		goto eE
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = CA
	if CA != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
eE:
	if Cy != 0 {
		goto eF
	}
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fT
	Uz = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(Uz)+uint32(_consts[96])))
	bh = Fn4654(m, UA)
	a = m.M
	if bh == fT {
		f = fO
		g = fT
		h = e
		goto a
	}
	UB = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[81])))
	lu = *(*int32)(unsafe.Add(a, uint32(c)+144))
	UC = *(*int32)(unsafe.Add(a, uint32(lu)+4))
	CC = *(*int32)(unsafe.Add(a, uint32(UC)+72))
	if CC == 0 {
		goto m5
	}
	UD = m.T0[CC].(func(*base.Module, int32, int32) int32)(m, lu, CB)
	a = m.M
	lv = UD
m6:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lv
	if lv != 0 {
		goto m7
	}
	n = l0
	o = l1
	p = b
	q = 0
	r = 838
	s = bh
	t = fT
	u = e
	goto c
m8:
	bt = 835
	bu = B6
	bv = aL
	bw = e
	goto q
mT:
	B6 = 0
	B7 = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	if B7 < B6 {
		goto m8
	}
	B8 = B7
	goto mU
mZ:
	Uq = m.Env.PyObject_GetAttr(m, lm, Cj)
	a = m.M
	ct = Uq
	goto m0
m9:
	f = 837
	g = 0
	h = e
	goto a
mW:
	Cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if Cg == 0 {
		goto eG
	}
	Uk = m.G20
	Ul = *(*int32)(unsafe.Add(a, uint32(Uk)))
	Um = m.Env.PyErr_GivenExceptionMatches(m, Cg, Ul)
	a = m.M
	if Um != 0 {
		goto na
	}
	Ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Ch
	f = 837
	g = Ch
	h = e
	goto a
eG:
	Ci = Fn4666(m, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Ci
	if Ci == 0 {
		goto m9
	}
	goto mY
na:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eG
nb:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fY
	Vd = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[97])))
	Do = Fn4654(m, Ve)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Do
	lQ = 849
	if Do == fY {
		v = fY
		w = lQ
		goto d
	}
	Vf = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[81])))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Vg = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	Dq = *(*int32)(unsafe.Add(a, uint32(Vg)+72))
	if Dq == 0 {
		goto nc
	}
	Vh = m.T0[Dq].(func(*base.Module, int32, int32) int32)(m, lR, Dp)
	a = m.M
	lS = Vh
nd:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = lS
	if lS == 0 {
		v = fY
		w = lQ
		goto d
	}
	lT = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Vj = *(*int32)(unsafe.Add(a, uint32(lT)+4))
	Vk = m.G32
	if Vj != Vk {
		fZ = ak
		f0 = -2147483647
		goto bf
	}
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(lT)+8))
	Dr = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < Dr {
		goto ne
	}
	*(*int32)(unsafe.Add(a, uint32(lU))) = Dr + 1
ne:
	Ds = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < Ds {
		goto nf
	}
	*(*int32)(unsafe.Add(a, uint32(lV))) = Ds + 1
nf:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = lV
	lX = 2
	lY = b + 320
	Dt = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < Dt {
		fZ = lY
		f0 = lX
		goto bf
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = Du
	if Du != 0 {
		fZ = lY
		f0 = lX
		goto bf
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
	fZ = lY
	f0 = lX
bf:
	Vl = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Vl
	Vm = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Vm
	Vn = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Dv = 0
	aA = Fn4655(m, Vn, fZ, f0, Dv)
	a = m.M
	Vo = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Fn4616(m, Vo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Dv
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Dw = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < Dw {
		goto eH
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = Dx
	if Dx != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Dy = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < Dy {
		goto eI
	}
	Dz = Dy + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = Dz
	if Dz != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
eI:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bi
	if aA == bi {
		f = lQ
		g = bi
		h = e
		goto a
	}
	Vp = m.G26
	if aA == Vp {
		goto eJ
	}
	Vq = m.G14
	if aA == Vq {
		goto eJ
	}
	Vr = m.G5
	if aA != Vr {
		goto ng
	}
eJ:
	Vs = m.G26
	DC = base.B2i32(aA == Vs)
nh:
	DD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < DD {
		goto eK
	}
	DE = DD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = DE
	if DE != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
eK:
	Vt = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(Vt)+uint32(_consts[89])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Vu = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(Vu)+72))
	if DC == 0 {
		goto ni
	}
	if f2 == 0 {
		goto nj
	}
	Vv = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, dL, f1)
	a = m.M
	cv = Vv
nk:
	if cv != 0 {
		goto nl
	}
	f = 850
	g = bi
	h = e
	goto a
eL:
	if bO != 0 {
		goto nm
	}
	v = fS
	w = 841
	goto d
nn:
	UT = m.Env.PyObject_GetAttr(m, lB, CT)
	a = m.M
	bO = UT
	goto eL
no:
	bt = 837
	bu = CM
	bv = aZ
	bw = e
	goto q
eF:
	lA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	CR = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < CR {
		CS = lA
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(lA))) = CR + 1
	UO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	CS = UO
np:
	UP = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = CS
	Fn4616(m, UP)
	a = m.M
	UQ = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[41])))
	lB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	UR = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	CU = *(*int32)(unsafe.Add(a, uint32(UR)+72))
	if CU == 0 {
		goto nn
	}
	US = m.T0[CU].(func(*base.Module, int32, int32) int32)(m, lB, CT)
	a = m.M
	bO = US
	goto eL
m5:
	UE = m.Env.PyObject_GetAttr(m, lu, CB)
	a = m.M
	lv = UE
	goto m6
nq:
	bt = 837
	bu = Cw
	bv = aY
	bw = e
	goto q
m3:
	Cw = 0
	Cx = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	if Cx < Cw {
		goto nq
	}
	Cy = Cx
	goto m4
m7:
	UF = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	UG = m.G32
	if UF == UG {
		goto nr
	}
	b5 = bh
	fU = -2147483647
	fV = ak
bg:
	UH = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = UH
	UI = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = UI
	CH = 0
	aZ = Fn4655(m, b5, fV, fU, CH)
	a = m.M
	UJ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn4616(m, UJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = CH
	lz = *(*int32)(unsafe.Add(a, uint32(b)+384))
	CI = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < CI {
		goto eM
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = CJ
	if CJ != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	CK = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < CK {
		goto eN
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = CL
	if CL != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
eN:
	if aZ == 0 {
		bx = fO
		goto p
	}
	UK = m.G26
	if aZ == UK {
		goto eO
	}
	UL = m.G14
	if aZ == UL {
		goto eO
	}
	UM = m.G5
	if aZ != UM {
		goto ns
	}
eO:
	UN = m.G26
	CO = base.B2i32(aZ == UN)
nt:
	CP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < CP {
		goto eP
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = CQ
	if CQ != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
eP:
	if CO == 0 {
		goto nb
	}
	goto eF
nr:
	lw = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = lw
	dH = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	CD = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < CD {
		goto nu
	}
	*(*int32)(unsafe.Add(a, uint32(lw))) = CD + 1
nu:
	CE = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < CE {
		goto nv
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = CE + 1
nv:
	lx = 2
	ly = b + 320
	CF = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < CF {
		b5 = dH
		fU = lx
		fV = ly
		goto bg
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = CG
	if CG != 0 {
		b5 = dH
		fU = lx
		fV = ly
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	b5 = dH
	fU = lx
	fV = ly
	goto bg
ns:
	CM = 0
	CN = m.Env.PyObject_IsTrue(m, aZ)
	a = m.M
	if CN < CM {
		goto no
	}
	CO = CN
	goto nt
nm:
	CV = 0
	UU = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(UU)+uint32(_consts[98])))
	CW = Fn4981(m, bO, UV)
	a = m.M
	if !(CV <= CW) {
		aC = 841
		aD = CV
		aE = bO
		aF = 0
		aG = e
		goto m
	}
	CX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < CX {
		goto eQ
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = CY
	if CY != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
eQ:
	if CW == 0 {
		goto bh
	}
	lC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	CZ = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < CZ {
		C0 = lC
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(lC))) = CZ + 1
	UW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	C0 = UW
nw:
	lD = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = C0
	C1 = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < C1 {
		goto bh
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = C2
	if C2 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
bh:
	UX = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[99])))
	C3 = Fn4654(m, UY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = C3
	lE = 0
	lF = 843
	if C3 == lE {
		f = lF
		g = lE
		h = e
		goto a
	}
	UZ = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[55])))
	lG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	U0 = *(*int32)(unsafe.Add(a, uint32(lG)+4))
	C5 = *(*int32)(unsafe.Add(a, uint32(U0)+72))
	if C5 == 0 {
		goto nx
	}
	U1 = m.T0[C5].(func(*base.Module, int32, int32) int32)(m, lG, C4)
	a = m.M
	lH = U1
ny:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = lH
	if lH != 0 {
		goto nz
	}
	f = 847
	g = lE
	h = e
	goto a
nx:
	U2 = m.Env.PyObject_GetAttr(m, lG, C4)
	a = m.M
	lH = U2
	goto ny
nz:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+384))
	U3 = *(*int32)(unsafe.Add(a, uint32(lI)+4))
	U4 = m.G32
	if U3 != U4 {
		cu = 0
		fW = cQ
		fX = -2147483648
		goto bi
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(lI)+12))
	C6 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < C6 {
		goto nA
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = C6 + 1
nA:
	C7 = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < C7 {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(lJ))) = C7 + 1
nB:
	lK = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lJ
	lL = 1
	lM = b + 320
	C8 = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < C8 {
		cu = dI
		fW = lM
		fX = lL
		goto bi
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = C9
	if C9 != 0 {
		cu = dI
		fW = lM
		fX = lL
		goto bi
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
	cu = dI
	fW = lM
	fX = lL
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cu
	U5 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = U5
	U6 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = U6
	U7 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = U7
	U8 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = U8
	U9 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dJ
	if dJ != 0 {
		goto nC
	}
	Dj = cu
nD:
	Dk = 0
	n = l0
	o = l1
	p = b
	q = Dk
	r = lF
	s = Dj
	t = Dk
	u = e
	goto c
nE:
	Dl = Fn4994(m, l0, dK, b+396)
	a = m.M
	Dm = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < Dm {
		goto eR
	}
	Dn = Dm + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Dn
	if Dn != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
eR:
	if Dl == 1 {
		goto nF
	}
	if Dl != 0 {
		bx = lF
		goto p
	}
	Vc = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	goto hB
nC:
	Da = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < Da {
		Db = dJ
		goto nG
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Da + 1
	Va = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Db = Va
nG:
	Vb = *(*int32)(unsafe.Add(a, uint32(b)+384))
	dK = m.Env.PyObject_Vectorcall(m, Vb, fW, fX, Db)
	a = m.M
	Fn4616(m, cu)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Dc = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < Dc {
		goto eS
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = Dd
	if Dd != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, lN)
	a = m.M
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	lO = *(*int32)(unsafe.Add(a, uint32(b)+388))
	De = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < De {
		goto eT
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = Df
	if Df != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	lP = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Dg = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < Dg {
		goto eU
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = Dh
	if Dh != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
eU:
	Di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Di
	if dK != 0 {
		goto nE
	}
	Dj = Di
	goto nD
nF:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	Fn4681(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aj = b
	goto i
nc:
	Vi = m.Env.PyObject_GetAttr(m, lR, Dp)
	a = m.M
	lS = Vi
	goto nd
ni:
	if f2 == 0 {
		goto nH
	}
	V6 = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, dL, f1)
	a = m.M
	b6 = V6
nI:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b6
	if b6 != 0 {
		goto nJ
	}
	f = 856
	g = bi
	h = e
	goto a
nj:
	Vw = m.Env.PyObject_GetAttr(m, dL, f1)
	a = m.M
	cv = Vw
	goto nk
nK:
	bt = 849
	bu = DA
	bv = aA
	bw = e
	goto q
ng:
	DA = 0
	DB = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if DB < DA {
		goto nK
	}
	DC = DB
	goto nh
nl:
	DF = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < DF {
		goto eV
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = DG
	if DG != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
eV:
	Vx = m.G5
	if cv != Vx {
		goto nL
	}
	Vy = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(Vy)+uint32(_consts[55])))
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Vz = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	DI = *(*int32)(unsafe.Add(a, uint32(Vz)+72))
	if DI == 0 {
		goto nM
	}
	VA = m.T0[DI].(func(*base.Module, int32, int32) int32)(m, l4, DH)
	a = m.M
	bj = VA
nN:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bj
	f3 = 851
	if bj == 0 {
		f = f3
		g = bi
		h = e
		goto a
	}
	VC = m.G5
	if bj != VC {
		goto nO
	}
	VD = m.G1
	VE = m.G16
	VF = *(*int32)(unsafe.Add(a, uint32(VE)))
	m.Env.PyErr_SetString(m, VF, VD+67885)
	a = m.M
	f = f3
	g = bi
	h = e
	goto a
nL:
	VO = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(VO)+uint32(_consts[89])))
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	VP = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	DZ = *(*int32)(unsafe.Add(a, uint32(VP)+72))
	if DZ == 0 {
		goto nP
	}
	VQ = m.T0[DZ].(func(*base.Module, int32, int32) int32)(m, l8, DY)
	a = m.M
	bk = VQ
nQ:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bk
	l9 = 853
	if bk == 0 {
		f = l9
		g = bi
		h = e
		goto a
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < D0 {
		goto nR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = D0 + 1
nR:
	D1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = D1
	VS = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bk
	VU = m.Env.PyObject_VectorcallMethod(m, VT, b+320, int32(-2147483647), D1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = VU
	D2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < D2 {
		goto eW
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = D3
	if D3 != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
eW:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+392))
	D4 = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < D4 {
		goto eX
	}
	D5 = D4 + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = D5
	if D5 != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
eX:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = f7
	D6 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if D6 == f7 {
		v = f7
		w = l9
		goto d
	}
	VV = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(VV)+uint32(_consts[102])))
	cw = Fn5001(m, D6, VW)
	a = m.M
	if cw == 0 {
		v = f7
		w = l9
		goto d
	}
	VX = m.G1
	VY = *(*int32)(unsafe.Add(a, uint32(b)+388))
	VZ = *(*int32)(unsafe.Add(a, uint32(VX)+uint32(_consts[103])))
	dM = Fn5001(m, VY, VZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dM
	if dM == 0 {
		cJ = e
		cK = cw
		goto I
	}
	V0 = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	V1 = m.G32
	if V0 != V1 {
		dO = 0
		f8 = ak
		f9 = -2147483648
		goto bj
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	D7 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < D7 {
		goto nS
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = D7 + 1
nS:
	D8 = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < D8 {
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(mb))) = D8 + 1
nT:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = mb
	md = 1
	me = b + 320
	D9 = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < D9 {
		dO = dN
		f8 = me
		f9 = md
		goto bj
	}
	Ea = D9 + -1
	*(*int32)(unsafe.Add(a, uint32(mc))) = Ea
	if Ea != 0 {
		dO = dN
		f8 = me
		f9 = md
		goto bj
	}
	m.Env.X_Py_Dealloc(m, mc)
	a = m.M
	dO = dN
	f8 = me
	f9 = md
bj:
	Eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Eb
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dO
	V2 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	V3 = Fn4655(m, V2, f8, f9, Eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = V3
	Fn4616(m, dO)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Ec = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < Ec {
		goto eY
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = Ed
	if Ed != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
eY:
	Ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Ee
	Ef = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if Ef == Ee {
		cJ = e
		cK = cw
		goto I
	}
	Eg = Fn4994(m, l0, Ef, b+396)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Eh = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < Eh {
		goto eZ
	}
	Ei = Eh + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = Ei
	if Ei != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	if Eg == 1 {
		goto nU
	}
	if Eg != 0 {
		cJ = e
		cK = cw
		goto I
	}
	mh = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	V4 = *(*int32)(unsafe.Add(a, uint32(mh)))
	goto hA
nM:
	VB = m.Env.PyObject_GetAttr(m, l4, DH)
	a = m.M
	bj = VB
	goto nN
nO:
	VG = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	VH = m.G9
	if VG != VH {
		goto nV
	}
	VI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if VI == 1 {
		aQ = bj
		goto E
	}
	f4 = m.Env.PyDict_Copy(m, bj)
	a = m.M
	if f4 == 0 {
		f = f3
		g = bi
		h = e
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	DJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < DJ {
		aQ = f4
		goto E
	}
	DK = DJ + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = DK
	if DK == 0 {
		DN = l5
		DO = f4
		goto e0
	}
	aQ = f4
E:
	DP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = DP
	VK = m.G1
	VL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	VM = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[91])))
	DQ = Fn4697(m, VL, VM, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = DQ
	if DQ != 0 {
		goto nW
	}
	aC = 851
	aD = DP
	aE = aQ
	aF = 0
	aG = e
	goto m
e0:
	m.Env.X_Py_Dealloc(m, DN)
	a = m.M
	aQ = DO
	goto E
nV:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bj
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = f5
	VJ = m.G9
	f6 = Fn4655(m, VJ, b+324, -2147483647, f5)
	a = m.M
	if f6 == f5 {
		v = f5
		w = f3
		goto d
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	DL = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < DL {
		aQ = f6
		goto E
	}
	DM = DL + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = DM
	if DM != 0 {
		aQ = f6
		goto E
	}
	DN = l6
	DO = f6
	goto e0
nW:
	DR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < DR {
		goto e1
	}
	DS = DR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = DS
	if DS != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
e1:
	VN = *(*int32)(unsafe.Add(a, uint32(b)+388))
	DT = Fn4994(m, l0, VN, b+396)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	DU = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < DU {
		goto e2
	}
	DV = DU + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = DV
	if DV != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
e2:
	DW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = DW
	if DT == 1 {
		goto nX
	}
	if DT != 0 {
		Ik = DW
		Il = e
		goto bv
	}
	DX = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = DX
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	i = DX
	H = 4
	A = aQ
	goto h
nX:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	Fn4681(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aj = b
	goto i
nP:
	VR = m.Env.PyObject_GetAttr(m, l8, DY)
	a = m.M
	bk = VR
	goto nQ
nU:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cw
	V5 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = V5
	Fn4681(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aj = b
	goto i
nH:
	V7 = m.Env.PyObject_GetAttr(m, dL, f1)
	a = m.M
	b6 = V7
	goto nI
nJ:
	Ej = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Ej {
		goto e3
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Ek
	if Ek != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
e3:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dP
	V8 = m.G5
	if b6 != V8 {
		goto nY
	}
	El = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = El
	V9 = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[58])))
	Em = Fn4654(m, Wa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Em
	b7 = 857
	if Em == El {
		f = b7
		g = dP
		h = e
		goto a
	}
	Wb = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[55])))
	mi = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Wc = *(*int32)(unsafe.Add(a, uint32(mi)+4))
	Eo = *(*int32)(unsafe.Add(a, uint32(Wc)+72))
	if Eo == 0 {
		goto nZ
	}
	Wd = m.T0[Eo].(func(*base.Module, int32, int32) int32)(m, mi, En)
	a = m.M
	ah = Wd
n0:
	if ah == 0 {
		f = b7
		g = dP
		h = e
		goto a
	}
	Wf = m.G5
	if ah != Wf {
		goto n1
	}
	Wg = m.G1
	Wh = m.G16
	Wi = *(*int32)(unsafe.Add(a, uint32(Wh)))
	m.Env.PyErr_SetString(m, Wi, Wg+67885)
	a = m.M
	Wj = m.G5
	n = l0
	o = l1
	p = b
	q = 0
	r = b7
	s = Wj
	t = dP
	u = e
	goto c
nY:
	Wv = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[89])))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Ww = *(*int32)(unsafe.Add(a, uint32(mt)+4))
	EJ = *(*int32)(unsafe.Add(a, uint32(Ww)+72))
	if EJ == 0 {
		goto n2
	}
	Wx = m.T0[EJ].(func(*base.Module, int32, int32) int32)(m, mt, EI)
	a = m.M
	bm = Wx
n3:
	mu = 859
	if bm == 0 {
		bx = mu
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bm
	EK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < EK {
		EL = bm
		goto n4
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = EK + 1
	Wz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	EL = Wz
n4:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = EL
	WA = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[101])))
	WC = m.Env.PyObject_VectorcallMethod(m, WB, b+320, int32(-2147483647), dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = WC
	WD = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn4616(m, WD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dQ
	EM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < EM {
		goto e4
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = EN
	if EN != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
e4:
	EO = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if EO == 0 {
		v = dQ
		w = mu
		goto d
	}
	WE = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[102])))
	cx = Fn5001(m, EO, WF)
	a = m.M
	if cx == 0 {
		v = dQ
		w = mu
		goto d
	}
	EP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = EP
	WG = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(b)+384))
	WI = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[103])))
	dR = Fn5001(m, WH, WI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dR
	if dR == EP {
		cD = e
		cE = cx
		goto J
	}
	WJ = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	WK = m.G32
	if WJ != WK {
		ge = -2147483648
		gf = ak
		goto bk
	}
	mv = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	EQ = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < EQ {
		goto n5
	}
	*(*int32)(unsafe.Add(a, uint32(mv))) = EQ + 1
n5:
	ER = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < ER {
		goto n6
	}
	*(*int32)(unsafe.Add(a, uint32(mw))) = ER + 1
n6:
	mx = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = mw
	my = 1
	mz = b + 320
	ES = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < ES {
		ge = my
		gf = mz
		goto bk
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = ET
	if ET != 0 {
		ge = my
		gf = mz
		goto bk
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
	ge = my
	gf = mz
bk:
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = mA
	WL = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = WL
	WM = *(*int32)(unsafe.Add(a, uint32(b)+388))
	dS = Fn4655(m, WM, gf, ge, mA)
	a = m.M
	WN = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn4616(m, WN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(b)+388))
	EU = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < EU {
		goto e5
	}
	EV = EU + -1
	*(*int32)(unsafe.Add(a, uint32(mB))) = EV
	if EV != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
e5:
	EW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = EW
	if dS == EW {
		cD = e
		cE = cx
		goto J
	}
	EX = Fn4994(m, l0, dS, b+396)
	a = m.M
	EY = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < EY {
		goto e6
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = EZ
	if EZ != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
e6:
	if EX == 1 {
		goto n7
	}
	if EX != 0 {
		cD = e
		cE = cx
		goto J
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	WO = *(*int32)(unsafe.Add(a, uint32(E0)))
	goto hy
nZ:
	We = m.Env.PyObject_GetAttr(m, mi, En)
	a = m.M
	ah = We
	goto n0
n1:
	Wk = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Wl = m.G9
	if Wk != Wl {
		goto n8
	}
	Wm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if Wm != 1 {
		goto n9
	}
	bl = ah
F:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Wo = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	Wp = m.G32
	if Wo != Wp {
		gc = ak
		gd = -2147483647
		goto bl
	}
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(mk)+8))
	Eu = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < Eu {
		goto oa
	}
	*(*int32)(unsafe.Add(a, uint32(ml))) = Eu + 1
oa:
	Ev = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < Ev {
		goto ob
	}
	*(*int32)(unsafe.Add(a, uint32(mm))) = Ev + 1
ob:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mm
	mo = 2
	mp = b + 320
	Ew = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < Ew {
		gc = mp
		gd = mo
		goto bl
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(mn))) = Ex
	if Ex != 0 {
		gc = mp
		gd = mo
		goto bl
	}
	m.Env.X_Py_Dealloc(m, mn)
	a = m.M
	gc = mp
	gd = mo
bl:
	Wq = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Wq
	Wr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Wr
	Ws = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Wt = Fn4655(m, Ws, gc, gd, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Wt
	Wu = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fn4616(m, Wu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	Ey = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Ey {
		goto e7
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Ez
	if Ez != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
e7:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+392))
	EA = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < EA {
		goto e8
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = EB
	if EB != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
e8:
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mr
	EC = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if EC == mr {
		v = mr
		w = b7
		goto d
	}
	ED = Fn4994(m, l0, EC, b+396)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(b)+384))
	EE = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < EE {
		goto e9
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(ms))) = EF
	if EF != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, ms)
	a = m.M
e9:
	EG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = EG
	if ED == 1 {
		goto oc
	}
	if ED != 0 {
		v = EG
		w = b7
		goto d
	}
	EH = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = EH
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	goto hz
fa:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	bl = Et
	goto F
n8:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ah
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = mj
	Wn = m.G9
	gb = Fn4655(m, Wn, b+324, -2147483647, mj)
	a = m.M
	if gb != 0 {
		goto od
	}
	n = l0
	o = l1
	p = b
	q = mj
	r = b7
	s = ah
	t = 0
	u = e
	goto c
n9:
	ga = m.Env.PyDict_Copy(m, ah)
	a = m.M
	if ga == 0 {
		n = l0
		o = l1
		p = b
		q = 0
		r = b7
		s = ah
		t = dP
		u = e
		goto c
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Ep {
		bl = ga
		goto F
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Eq
	if Eq == 0 {
		Et = ga
		goto fa
	}
	bl = ga
	goto F
od:
	Er = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Er {
		bl = gb
		goto F
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Es
	if Es != 0 {
		bl = gb
		goto F
	}
	Et = gb
	goto fa
oc:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	Fn4681(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	aj = b
	goto i
n2:
	Wy = m.Env.PyObject_GetAttr(m, mt, EI)
	a = m.M
	bm = Wy
	goto n3
n7:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cx
	WP = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = WP
	Fn4681(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 9
	aj = b
	goto i
gI:
	WU = m.Env.PyObject_GetAttr(m, mC, E1)
	a = m.M
	b8 = WU
	goto gJ
gK:
	E3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < E3 {
		goto fb
	}
	E4 = E3 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = E4
	if E4 != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
fb:
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mD
	WV = m.G5
	if b8 == WV {
		goto fc
	}
	WW = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if WW != 0 {
		goto oe
	}
	E5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E5 + 77462
	WX = m.G43
	WY = *(*int32)(unsafe.Add(a, uint32(WX)))
	WZ = m.Env.PyErr_Format(m, WY, E5+10711, b+16)
	a = m.M
	f = 862
	g = 0
	h = e
	goto a
fc:
	W7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	W8 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Fc = m.Env.PySequence_Contains(m, W7, W8)
	a = m.M
	if 0 <= Fc {
		goto of
	}
	f = 863
	g = mD
	h = e
	goto a
oe:
	W0 = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[40])))
	mE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	W1 = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	E7 = *(*int32)(unsafe.Add(a, uint32(W1)+72))
	if E7 == 0 {
		goto og
	}
	W2 = m.T0[E7].(func(*base.Module, int32, int32) int32)(m, mE, E6)
	a = m.M
	gg = W2
oh:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = gg
	E8 = 862
	if gg == 0 {
		bx = E8
		goto p
	}
	E9 = 0
	W4 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	W5 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	W6 = m.Env.PyDict_SetItem(m, W4, gg, W5)
	a = m.M
	if W6 < E9 {
		v = E9
		w = E8
		goto d
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fa = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < Fa {
		goto fd
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = Fb
	if Fb != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	goto fc
og:
	W3 = m.Env.PyObject_GetAttr(m, mE, E6)
	a = m.M
	gg = W3
	goto oh
of:
	if Fc != 0 {
		cy = aB
		goto u
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if Fd == 0 {
		Fe = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = Fe + 77462
		W9 = m.G43
		Xa = *(*int32)(unsafe.Add(a, uint32(W9)))
		Xb = m.Env.PyErr_Format(m, Xa, Fe+10711, b)
		a = m.M
		f = 864
		g = mD
		h = e
		goto a
	}
	Ff = 0
	Xc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Xd = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Xe = m.Env.PyObject_SetItem(m, Xc, Xd, Fd)
	a = m.M
	if Xe < Ff {
		goto hC
	}
	cy = aB
	goto u
fe:
	m.Env.X_Py_Dealloc(m, FM)
	a = m.M
	dW = FL
	dX = FN
	goto L
gp:
	FJ = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = FJ
	FK = b + 388
	if FJ != 0 {
		dW = FK
		dX = dU
		goto L
	}
	FL = FK
	FM = mM
	FN = dU
	goto fe
gm:
	Fw = m.Env.PyObject_GetIter(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Fw
	mN = 891
	if Fw == 0 {
		aS = mN
		goto n
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fx = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < Fx {
		goto ff
	}
	Fy = Fx + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = Fy
	if Fy != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
ff:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = mP
	Fz = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Xp = *(*int32)(unsafe.Add(a, uint32(Fz)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(Xp)+112))
	mR = m.T0[mQ].(func(*base.Module, int32) int32)(m, Fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mR
	if mR == mP {
		FA = mP
		goto oi
	}
	Xq = *(*int32)(unsafe.Add(a, uint32(b)+384))
	dV = m.T0[mQ].(func(*base.Module, int32) int32)(m, Xq)
	a = m.M
	if dV != 0 {
		goto oj
	}
	FA = 1
oi:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+384))
	FB = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < FB {
		goto fg
	}
	FC = FB + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = FC
	if FC != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
fg:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = mT
	Xr = Fn4931(m)
	a = m.M
	if Xr != 0 {
		C = mT
		D = mN
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = FA
	FD = m.G1
	if mR != 0 {
		goto ok
	}
	FE = 29282
ol:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = FD + FE
	Xs = m.G34
	Xt = *(*int32)(unsafe.Add(a, uint32(Xs)))
	Xu = m.Env.PyErr_Format(m, Xt, FD+56032, b+112)
	a = m.M
	C = mT
	D = mN
	goto f
bN:
	*(*int32)(unsafe.Add(a, uint32(mL))) = Fu + 1
	dU = mL
	goto bO
om:
	mJ = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mJ
	Fs = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < Fs {
		goto on
	}
	*(*int32)(unsafe.Add(a, uint32(mJ))) = Fs + 1
on:
	mK = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	Ft = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741824 <= Ft {
		dU = mK
		goto bO
	}
	Fu = Ft
	mL = mK
	goto bN
bM:
	if dT < 3 {
		goto oo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	Xi = m.G1
	Xj = m.G34
	Xk = *(*int32)(unsafe.Add(a, uint32(Xj)))
	Xl = m.Env.PyErr_Format(m, Xk, Xi+107293, b+80)
	a = m.M
	C = 0
	D = 891
	goto f
gl:
	Fo = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if Fo == 2 {
		goto om
	}
	dT = Fo
	goto bM
oo:
	mI = 0
	Fp = 891
	if dT < mI {
		C = mI
		D = Fp
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dT
	Fq = m.G1
	if dT == 1 {
		goto op
	}
	Fr = 29282
oq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Fq + Fr
	Xm = m.G34
	Xn = *(*int32)(unsafe.Add(a, uint32(Xm)))
	Xo = m.Env.PyErr_Format(m, Xn, Fq+56032, b+96)
	a = m.M
	C = mI
	D = Fp
	goto f
op:
	Fr = 107829
	goto oq
oj:
	FF = 0
	Xv = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Xw = m.T0[mQ].(func(*base.Module, int32) int32)(m, Xv)
	a = m.M
	Xx = Fn4934(m, Xw, 2)
	a = m.M
	if FF <= Xx {
		goto or
	}
	am = 891
	an = dV
	ao = FF
	goto j
ok:
	FE = 107829
	goto ol
or:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+384))
	FG = *(*int32)(unsafe.Add(a, uint32(mU)))
	if !(FG <= 1073741823) {
		dW = b + 384
		dX = dV
		goto L
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = FH
	FI = b + 384
	if FH == 0 {
		FL = FI
		FM = mU
		FN = dV
		goto fe
	}
	dW = FI
	dX = dV
	goto L
gq:
	FP = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < FP {
		goto fh
	}
	FQ = FP + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = FQ
	if FQ != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	FR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < FR {
		goto os
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = FR + 1
os:
	XA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = XA
	XB = m.G1
	XC = *(*int32)(unsafe.Add(a, uint32(XB)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cz
	FS = m.Env.PyObject_VectorcallMethod(m, XC, b+320, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = FS
	FT = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < FT {
		dZ = FS
		goto ot
	}
	FU = FT + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = FU
	if FU != 0 {
		goto ou
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ou:
	XD = *(*int32)(unsafe.Add(a, uint32(b)+388))
	dZ = XD
ot:
	if dZ == 0 {
		C = 0
		D = 899
		goto f
	}
	FV = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < FV {
		goto fi
	}
	FW = FV + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = FW
	if FW != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	goto by
f3:
	XH = m.Env.PyObject_GetAttr(m, mW, FX)
	a = m.M
	bn = XH
	goto f4
f5:
	gh = 0
	F0 = m.Env.PyObject_IsTrue(m, bn)
	a = m.M
	if F0 < gh {
		E = l0
		F = l1
		B = b
		x = gh
		G = FZ
		y = gh
		z = gh
		goto e
	}
	XM = *(*int32)(unsafe.Add(a, uint32(b)+388))
	F1 = base.B2i32(F0 == 0)
	gi = XM
	goto f6
f8:
	XQ = m.Env.PyObject_GetAttr(m, mX, F4)
	a = m.M
	gj = XQ
	goto f9
ga:
	XX = m.Env.PyObject_GetAttr(m, mZ, F9)
	a = m.M
	bo = XX
	goto gb
gc:
	Gb = 0
	Gc = m.Env.PyObject_IsTrue(m, bo)
	a = m.M
	if Gc < Gb {
		C = Gb
		D = gl
		goto f
	}
	X2 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Gd = base.B2i32(Gc == 0)
	gm = X2
	goto gd
bG:
	m.Env.X_Py_Dealloc(m, GG)
	a = m.M
	goto K
bE:
	Yd = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[104])))
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Ye = *(*int32)(unsafe.Add(a, uint32(m4)+4))
	Gq = *(*int32)(unsafe.Add(a, uint32(Ye)+72))
	if Gq == 0 {
		goto ov
	}
	Yf = m.T0[Gq].(func(*base.Module, int32, int32) int32)(m, m4, Gp)
	a = m.M
	bp = Yf
ow:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bp
	gq = 904
	if bp == 0 {
		ec = gq
		goto z
	}
	Yh = m.G26
	if bp == Yh {
		goto fj
	}
	Yi = m.G14
	if bp == Yi {
		goto fj
	}
	Yj = m.G5
	if bp != Yj {
		goto ox
	}
fj:
	Yk = m.G26
	Gt = base.B2i32(bp != Yk)
	gr = bp
oy:
	Gu = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < Gu {
		goto fk
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = Gv
	if Gv != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
fk:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = m5
	if Gt != 0 {
		goto bH
	}
	Ym = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(Ym)+uint32(_consts[105])))
	m6 = Fn4654(m, Yn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = m6
	if m6 == 0 {
		j = gq
		k = m5
		goto b
	}
	Gw = 0
	Yo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Gx = m.Env.PyObject_IsInstance(m, Yo, m6)
	a = m.M
	if Gx == -1 {
		E = l0
		F = l1
		B = b
		x = Gw
		G = gq
		y = m5
		z = Gw
		goto e
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Gy = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < Gy {
		goto fl
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = Gz
	if Gz != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
fl:
	GA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = GA
	if Gx == GA {
		goto bH
	}
	Yp = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(Yp)+uint32(_consts[104])))
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Yq = *(*int32)(unsafe.Add(a, uint32(m8)+4))
	GC = *(*int32)(unsafe.Add(a, uint32(Yq)+72))
	if GC == 0 {
		goto oz
	}
	Yr = m.T0[GC].(func(*base.Module, int32, int32) int32)(m, m8, GB)
	a = m.M
	gs = Yr
oA:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gs
	GD = 905
	if gs == 0 {
		aS = GD
		goto n
	}
	gt = 0
	Yt = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Yu = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Yv = m.Env.PyDict_SetItem(m, Yt, gs, Yu)
	a = m.M
	if Yv < gt {
		E = l0
		F = l1
		B = b
		x = gt
		G = GD
		y = gt
		z = gt
		goto e
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	GE = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < GE {
		goto K
	}
	GF = GE + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = GF
	if GF != 0 {
		goto K
	}
	GG = m9
	goto bG
ge:
	X9 = m.Env.PyObject_GetAttr(m, m2, Gk)
	a = m.M
	gn = X9
	goto gf
ov:
	Yg = m.Env.PyObject_GetAttr(m, m4, Gp)
	a = m.M
	bp = Yg
	goto ow
ox:
	Gr = 0
	Gs = m.Env.PyObject_IsTrue(m, bp)
	a = m.M
	if Gs < Gr {
		C = Gr
		D = gq
		goto f
	}
	Yl = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Gt = base.B2i32(Gs == 0)
	gr = Yl
	goto oy
oz:
	Ys = m.Env.PyObject_GetAttr(m, m8, GB)
	a = m.M
	gs = Ys
	goto oA
gg:
	Yz = m.Env.PyObject_GetAttr(m, na, GH)
	a = m.M
	bq = Yz
	goto gh
gi:
	gu = 0
	GK = m.Env.PyObject_IsTrue(m, bq)
	a = m.M
	if GK < gu {
		E = l0
		F = l1
		B = b
		x = gu
		G = GJ
		y = gu
		z = gu
		goto e
	}
	YE = *(*int32)(unsafe.Add(a, uint32(b)+388))
	GL = base.B2i32(GK == 0)
	gv = YE
	goto gj
bK:
	YU = m.G1
	G6 = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[106])))
	nj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	YV = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	G7 = *(*int32)(unsafe.Add(a, uint32(YV)+72))
	if G7 == 0 {
		goto oB
	}
	YW = m.T0[G7].(func(*base.Module, int32, int32) int32)(m, nj, G6)
	a = m.M
	br = YW
oC:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = br
	G8 = 910
	if br == 0 {
		aS = G8
		goto n
	}
	YY = m.G26
	if br == YY {
		goto fm
	}
	YZ = m.G14
	if br == YZ {
		goto fm
	}
	Y0 = m.G5
	if br != Y0 {
		goto oD
	}
fm:
	Y1 = m.G26
	Hb = base.B2i32(br != Y1)
	gB = br
oE:
	Hc = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < Hc {
		goto fn
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = Hd
	if Hd != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	if Hb != 0 {
		goto oF
	}
	Y3 = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Y3)+uint32(_consts[106])))
	nk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Y4 = *(*int32)(unsafe.Add(a, uint32(nk)+4))
	Hf = *(*int32)(unsafe.Add(a, uint32(Y4)+72))
	if Hf == 0 {
		goto oG
	}
	Y5 = m.T0[Hf].(func(*base.Module, int32, int32) int32)(m, nk, He)
	a = m.M
	gC = Y5
oH:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gC
	Hg = 911
	if gC == 0 {
		aS = Hg
		goto n
	}
	gD = 0
	Y7 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Y8 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Y9 = m.Env.PyDict_SetItem(m, Y7, gC, Y8)
	a = m.M
	if Y9 < gD {
		E = l0
		F = l1
		B = b
		x = gD
		G = Hg
		y = gD
		z = gD
		goto e
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Hh = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < Hh {
		goto fo
	}
	Hi = Hh + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = Hi
	if Hi != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
oF:
	Za = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(Za)+uint32(_consts[107])))
	nm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Zb = *(*int32)(unsafe.Add(a, uint32(nm)+4))
	Hk = *(*int32)(unsafe.Add(a, uint32(Zb)+72))
	if Hk == 0 {
		goto oI
	}
	Zc = m.T0[Hk].(func(*base.Module, int32, int32) int32)(m, nm, Hj)
	a = m.M
	bs = Zc
oJ:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bs
	Hl = 912
	if bs == 0 {
		aS = Hl
		goto n
	}
	Ze = m.G26
	if bs == Ze {
		goto fp
	}
	Zf = m.G14
	if bs == Zf {
		goto fp
	}
	Zg = m.G5
	if bs != Zg {
		goto oK
	}
fp:
	Zh = m.G26
	Hn = base.B2i32(bs != Zh)
	gF = bs
oL:
	Ho = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < Ho {
		goto fq
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = Hp
	if Hp != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
fq:
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = nn
	if Hn != 0 {
		goto bw
	}
	Hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Hq
	Zj = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(Zj)+uint32(_consts[108])))
	aR = Fn4654(m, Zk)
	a = m.M
	if aR == Hq {
		C = nn
		D = 913
		goto f
	}
	no = 914
	Zl = m.G1
	Zm = *(*int32)(unsafe.Add(a, uint32(Zl)+uint32(_consts[88])))
	bP = Fn4654(m, Zm)
	a = m.M
	if bP != 0 {
		goto fZ
	}
	Hr = no
	Hs = aR
	goto bx
bL:
	YN = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(YN)+uint32(_consts[38])))
	nh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	YO = *(*int32)(unsafe.Add(a, uint32(nh)+4))
	GZ = *(*int32)(unsafe.Add(a, uint32(YO)+72))
	if GZ == 0 {
		goto oM
	}
	YP = m.T0[GZ].(func(*base.Module, int32, int32) int32)(m, nh, GY)
	a = m.M
	gy = YP
oN:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gy
	G2 = 909
	if gy == 0 {
		aS = G2
		goto n
	}
	gz = 0
	YR = *(*int32)(unsafe.Add(a, uint32(c)+148))
	YS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	YT = m.Env.PyDict_SetItem(m, YR, gy, YS)
	a = m.M
	if YT < gz {
		E = l0
		F = l1
		B = b
		x = gz
		G = G2
		y = gz
		z = gz
		goto e
	}
	ni = *(*int32)(unsafe.Add(a, uint32(b)+388))
	G3 = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < G3 {
		goto fr
	}
	G4 = G3 + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = G4
	if G4 != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	goto bK
gk:
	YJ = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	YK = m.G32
	if YJ == YK {
		goto oO
	}
	gw = -2147483648
	gx = b + 324
	d2 = 0
bm:
	GS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = GS
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d2
	YL = *(*int32)(unsafe.Add(a, uint32(b)+392))
	YM = Fn4655(m, YL, gx, gw, GS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = YM
	Fn4616(m, d2)
	a = m.M
	nf = *(*int32)(unsafe.Add(a, uint32(b)+392))
	GT = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < GT {
		goto fs
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = GU
	if GU != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, nf)
	a = m.M
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	GV = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if GV != 0 {
		goto oP
	}
	cP = l0
	ed = l1
	cc = b
	ee = 908
	goto y
oO:
	nb = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	GO = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < GO {
		goto oQ
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = GO + 1
oQ:
	GP = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < GP {
		goto oR
	}
	*(*int32)(unsafe.Add(a, uint32(nb))) = GP + 1
oR:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = nb
	nd = 1
	ne = b + 320
	GQ = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < GQ {
		gw = nd
		gx = ne
		d2 = d1
		goto bm
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = GR
	if GR != 0 {
		gw = nd
		gx = ne
		d2 = d1
		goto bm
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
	gw = nd
	gx = ne
	d2 = d1
	goto bm
oP:
	ng = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < GW {
		goto ft
	}
	GX = GW + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = GX
	if GX != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	goto bL
oM:
	YQ = m.Env.PyObject_GetAttr(m, nh, GY)
	a = m.M
	gy = YQ
	goto oN
oB:
	YX = m.Env.PyObject_GetAttr(m, nj, G6)
	a = m.M
	br = YX
	goto oC
oD:
	gA = 0
	Ha = m.Env.PyObject_IsTrue(m, br)
	a = m.M
	if Ha < gA {
		E = l0
		F = l1
		B = b
		x = gA
		G = G8
		y = gA
		z = gA
		goto e
	}
	Y2 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Hb = base.B2i32(Ha == 0)
	gB = Y2
	goto oE
oG:
	Y6 = m.Env.PyObject_GetAttr(m, nk, He)
	a = m.M
	gC = Y6
	goto oH
oI:
	Zd = m.Env.PyObject_GetAttr(m, nm, Hj)
	a = m.M
	bs = Zd
	goto oJ
oK:
	gE = 0
	Hm = m.Env.PyObject_IsTrue(m, bs)
	a = m.M
	if Hm < gE {
		E = l0
		F = l1
		B = b
		x = gE
		G = Hl
		y = gE
		z = gE
		goto e
	}
	Zi = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Hn = base.B2i32(Hm == 0)
	gF = Zi
	goto oL
f0:
	np = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	Ht = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < Ht {
		goto oS
	}
	*(*int32)(unsafe.Add(a, uint32(nq))) = Ht + 1
oS:
	Hu = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < Hu {
		goto oT
	}
	*(*int32)(unsafe.Add(a, uint32(np))) = Hu + 1
oT:
	Hv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Hv {
		goto fu
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Hw
	if Hw != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
fu:
	Hx = 1
	gG = nq
	cA = np
	Hy = b + 320
	goto f1
f2:
	Hz = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Hz {
		goto oU
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = Hz + 1
oU:
	Zr = m.Env.PyObject_Vectorcall(m, cA, Hy, Hx, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Zr
	Fn4616(m, gG)
	a = m.M
	HA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < HA {
		goto fv
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = HB
	if HB != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
fv:
	HC = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < HC {
		goto fw
	}
	HD = HC + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = HD
	if HD != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
fw:
	Zs = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if Zs == 0 {
		nr = 0
		aC = no
		aD = nr
		aE = aR
		aF = nr
		aG = nr
		goto m
	}
	Zt = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	Zu = m.G32
	if Zt == Zu {
		goto oV
	}
	cB = aR
	HI = b + 324
	HJ = -2147483648
oW:
	Zv = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Zv
	Zw = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Zw
	Zx = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[109])))
	if ca == 0 {
		HR = cB
		goto oX
	}
	HK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < HK {
		goto oY
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = HK + 1
oY:
	Zy = m.Env.PyObject_Vectorcall(m, cB, HI, HJ, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Zy
	Zz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn4616(m, Zz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	nu = *(*int32)(unsafe.Add(a, uint32(b)+384))
	HL = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < HL {
		goto fx
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = HM
	if HM != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	HN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < HN {
		goto fy
	}
	HO = HN + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = HO
	if HO != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
fy:
	HP = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < HP {
		goto fz
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = HQ
	if HQ != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
fz:
	ZA = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if ZA != 0 {
		goto oZ
	}
	HR = 0
oX:
	HS = 0
	bt = 913
	bu = HS
	bv = HR
	bw = HS
	goto q
oV:
	ns = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	HE = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < HE {
		goto o0
	}
	*(*int32)(unsafe.Add(a, uint32(ns))) = HE + 1
o0:
	HF = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < HF {
		goto o1
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = HF + 1
o1:
	HG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < HG {
		goto fA
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = HH
	if HH != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
fA:
	cB = nt
	HI = b + 320
	HJ = 1
	goto oW
oZ:
	ZB = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(ZB)+uint32(_consts[107])))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ZC = *(*int32)(unsafe.Add(a, uint32(nv)+4))
	HU = *(*int32)(unsafe.Add(a, uint32(ZC)+72))
	if HU == 0 {
		goto o2
	}
	ZD = m.T0[HU].(func(*base.Module, int32, int32) int32)(m, nv, HT)
	a = m.M
	cb = ZD
o3:
	if cb != 0 {
		goto o4
	}
	nw = 0
	E = l0
	F = l1
	B = b
	x = nw
	G = 913
	y = nw
	z = nw
	goto e
o2:
	ZE = m.Env.PyObject_GetAttr(m, nv, HT)
	a = m.M
	cb = ZE
	goto o3
o4:
	HV = 0
	ZF = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ZG = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ZH = m.Env.PyDict_SetItem(m, ZF, cb, ZG)
	a = m.M
	if !(HV <= ZH) {
		am = 913
		an = cb
		ao = HV
		goto j
	}
	HW = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < HW {
		goto fB
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = HX
	if HX != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
fB:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+388))
	HY = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < HY {
		goto fC
	}
	HZ = HY + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = HZ
	if HZ != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	goto bw
fY:
	ZK = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	ZL = m.G32
	if ZK == ZL {
		goto o5
	}
	cC = bQ
	gH = 0
	H4 = b + 320 | 4
	H5 = -2147483648
o6:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gH
	ZM = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ZM
	ZN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ZN
	ZO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ZP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ZP
	ZQ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ZQ
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ZO
	ZR = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ZR)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d3
	if d3 != 0 {
		goto o7
	}
	Ie = cC
	If = gH
o8:
	bt = 916
	bu = Ie
	bv = If
	bw = 0
	goto q
o5:
	ny = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	nz = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	H0 = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < H0 {
		goto o9
	}
	*(*int32)(unsafe.Add(a, uint32(nz))) = H0 + 1
o9:
	H1 = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < H1 {
		goto pa
	}
	*(*int32)(unsafe.Add(a, uint32(ny))) = H1 + 1
pa:
	H2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < H2 {
		goto fD
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = H3
	if H3 != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
fD:
	cC = ny
	gH = nz
	H4 = b + 320
	H5 = 1
	goto o6
o7:
	H6 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < H6 {
		H7 = d3
		goto pb
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = H6 + 1
	ZS = *(*int32)(unsafe.Add(a, uint32(b)+384))
	H7 = ZS
pb:
	ZT = m.Env.PyObject_Vectorcall(m, cC, H4, H5, H7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ZT
	Fn4616(m, gH)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(b)+384))
	H8 = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < H8 {
		goto fE
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(nA))) = H9
	if H9 != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, nA)
	a = m.M
fE:
	Ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Ia
	Ib = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < Ib {
		goto fF
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = Ic
	if Ic != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
fF:
	Id = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if Id != 0 {
		goto fX
	}
	Ie = Ia
	If = 0
	goto o8
fV:
	Iu = 107829
	goto fW
}
