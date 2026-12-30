//go:build !arm64 && !amd64

package p14

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p13"
	"unsafe"
)

func Fn8715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bK, xs, b, jg, jh, xt, xu, ji, jj, fx, jk, xv, jl, fy, jm, jn int32
	var cj, xw, xx, xy, xz, fz, jo, jp, jq, xA, xB, xC, fA, jr, fB, js int32
	var ag, d3, xD, fC, fD, jt, ju, xE, xF, jv, jw, c, ck, G, d, aF int32
	var xG, jx, xH, jy, xI, xJ, h, bb, xK, fE, xL, xM, jz, xN, jA, xO int32
	var j, xP, jB, xQ, jC, xR, xS, f, jD, xT, xU, bL, fF, jE, jF, jG int32
	var xV, xW, xX, xY, xZ, x0, x1, x2, jH, jI, x3, bc, jJ, jK, fG, x4 int32
	var x5, cl, x6, jL, jM, jN, fH, jO, jP, jQ, I, x7, jR, x8, x9, ya int32
	var yb, yc, jS, yd, ye, yf, yg, cm, fI, jT, jU, yh, jV, yi, yj, yk int32
	var yl, ym, jW, yn, jX, yo, cn, jY, yp, jZ, fJ, j0, j1, yq, yr, co int32
	var cp, j2, j3, fK, fL, j4, j5, aG, d4, d5, bd, ys, j6, j7, j8, j9 int32
	var ka, cq, kb, yt, kc, fM, yu, yv, yw, d6, kd, ke, fN, kf, kg, kh int32
	var U, ki, kj, kk, yx, yy, bM, fO, kl, km, kn, yz, yA, yB, yC, yD int32
	var yE, yF, yG, ko, kp, yH, be, kq, kr, fP, yI, yJ, cr, yK, ks, kt int32
	var ku, fQ, kv, kw, yL, kx, ky, o, g, yM, kz, yN, yO, yP, yQ, cs int32
	var fR, kA, kB, yR, yS, yT, yU, yV, yW, kC, kD, yX, yY, yZ, y0, y1 int32
	var kE, y2, kF, y3, ct, kG, y4, kH, y5, kI, y6, y7, fS, fT, kJ, kK int32
	var fU, fV, fW, kL, kM, d7, d8, y8, y9, za, d9, kN, kO, kP, fX, kQ int32
	var kR, bf, kS, zb, zc, cu, fY, kT, kU, kV, zd, ze, zf, zg, zh, zi int32
	var zj, zk, kW, kX, zl, bN, aH, kY, kZ, zm, k0, zn, zo, fZ, f0, k1 int32
	var k2, f1, f2, f3, k3, k4, ea, eb, zp, zq, zr, ec, k5, k6, k7, f4 int32
	var k8, k9, la, ed, lb, lc, bg, ld, zs, zt, cv, f5, le, lf, lg, zu int32
	var zv, zw, zx, zy, zz, zA, zB, lh, li, zC, bO, zD, zE, lj, f6, lk int32
	var ll, lm, ln, f7, lo, lp, lq, lr, ls, f8, lt, f9, lu, zF, ee, ef int32
	var ga, cw, gb, gc, gd, zG, cx, zH, lv, zI, zJ, zK, cy, ge, lw, lx int32
	var zL, ly, zM, zN, zO, zP, zQ, lz, zR, lA, zS, cz, lB, zT, lC, gf int32
	var zU, zV, cA, gg, zW, zX, gh, gi, lD, lE, gj, gk, gl, lF, lG, eg int32
	var eh, zY, zZ, z0, z1, z2, z3, lH, gm, lI, lJ, lK, lL, lM, gn, lN int32
	var lO, gp, gq, gr, gs, gt, lP, lQ, lR, lS, gu, lT, cB, P, bP, lU int32
	var z4, z5, bQ, gv, lV, lW, lX, z6, z7, z8, z9, Aa, Ab, Ac, Ad, lY int32
	var lZ, Ae, bh, aI, aJ, aK, aL, aM, l8, l9, ma, mb, mc, md, gw, me int32
	var mf, mg, bR, av, ei, ao, e, C, ap, D, mh, mi, Af, gx, Ag, cC int32
	var mj, mk, Ah, Ai, Aj, ml, gy, mm, ej, Ak, Al, gz, gA, mn, mo, gB int32
	var gC, gD, mp, mq, ek, el, Am, An, Ao, em, mr, ms, gE, mt, mu, cD int32
	var aN, aw, mv, Ap, Aq, mw, mx, gF, my, Ar, mz, gG, mA, mB, cE, As int32
	var At, Au, Av, gH, mC, mD, Aw, Ax, Ay, gI, mE, gJ, mF, gK, mG, mH int32
	var ah, gL, mI, mJ, gM, Az, gN, gO, mK, mL, mM, mN, mO, AA, mP, mQ int32
	var AB, AC, AD, mR, AE, AF, mS, mT, bS, mU, mV, J, mW, mX, mY, AG int32
	var AH, gP, gQ, mZ, m0, gR, gS, gT, m1, m2, en, eo, AI, AJ, AK, ep int32
	var m3, m4, gU, m5, m6, cF, E, m7, m8, m9, AL, AM, bT, gV, na, nb int32
	var nc, AN, AO, AP, AQ, AR, AS, AT, AU, nd, ne, AV, bi, nf, ng, gW int32
	var AW, AX, cG, AY, nh, ni, nj, nk, AZ, A0, A1, A2, A3, nl, gX, nm int32
	var nn, A4, Q, no, gY, np, A5, A6, A7, cH, gZ, nq, nr, A8, ns, A9 int32
	var Ba, Bb, Bc, Bd, nt, Be, nu, Bf, cI, nv, Bg, nw, Bh, aO, bU, nx int32
	var ny, nz, Bi, Bj, cJ, cK, nA, nB, g0, g1, nC, nD, aP, bj, eq, er int32
	var Bk, nE, nF, nG, nH, nI, cL, nJ, nK, Bl, nL, g2, Bm, Bn, Bo, es int32
	var nM, nN, g3, nO, nP, cM, K, nQ, nR, nS, Bp, Bq, bV, g4, nT, nU int32
	var nV, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, nW, nX, Bz, bk, nY, nZ, g5 int32
	var BA, BB, cN, BC, n0, n1, n2, n3, BD, BE, BF, BG, BH, g6, g7, n4 int32
	var n5, BI, R, n6, g8, n7, BJ, BK, BL, cO, g9, n8, n9, BM, oa, BN int32
	var BO, BP, BQ, BR, ob, BS, oc, BT, cP, od, BU, oe, BV, aQ, bW, of int32
	var og, oh, V, oi, BW, BX, bX, ha, oj, hb, BY, BZ, cQ, hc, B0, B1 int32
	var hd, he, ok, ol, hf, hg, hh, om, on, et, eu, B2, B3, B4, B5, B6 int32
	var B7, oo, hi, op, oq, or, os, ot, hj, ou, ov, ow, ox, oy, B8, B9 int32
	var Ca, Cb, Cc, Cd, Ce, Cf, oz, oA, Cg, bl, L, oB, oC, bm, Ch, hk int32
	var bn, Ci, oD, hl, oE, hm, oF, Cj, bo, ai, W, oG, oH, oI, oJ, Ck int32
	var Cl, Cm, Cn, cR, oK, cS, oL, hn, oM, oN, oO, Co, Cp, bY, ho, oP int32
	var oQ, oR, Cq, Cr, Cs, Ct, Cu, Cv, Cw, Cx, oS, oT, Cy, bp, H, oU int32
	var oV, oW, oX, oY, oZ, o0, Cz, CA, CB, CC, cT, o1, o2, o3, hp, o4 int32
	var o5, o6, o7, CD, CE, bZ, hq, o8, o9, pa, CF, CG, CH, CI, CJ, CK int32
	var CL, CM, pb, pc, CN, b0, b1, CO, CP, cU, cV, pd, pe, hr, hs, pf int32
	var pg, aR, bq, ev, ew, CQ, ph, pi, pj, pk, pl, pm, pn, cW, po, CR int32
	var pp, ht, CS, CT, CU, ex, pq, pr, hu, ps, pt, pu, pv, pw, px, b2 int32
	var py, pz, pA, pB, pC, pD, S, al, am, ey, pE, pF, pG, ez, pH, pI int32
	var pJ, eA, pK, pL, pM, pN, pO, cX, CV, br, aS, CW, pP, CX, CY, CZ int32
	var C0, C1, hv, pQ, hw, pR, C2, pS, hx, pT, C3, C4, hy, C5, eB, pU int32
	var eC, pV, pW, pX, eD, pY, pZ, p0, p1, p2, p3, p4, T, eE, C6, hz int32
	var bs, C7, p5, hA, p6, hB, p7, C8, b3, ax, ay, p8, C9, Da, hC, hD int32
	var p9, qa, hE, hF, hG, qb, qc, eF, eG, Db, Dc, Dd, eH, qd, qe, hH int32
	var qf, qg, az, qh, De, Df, qi, qj, hI, qk, Dg, ql, hJ, qm, qn, cY int32
	var Dh, Di, Dj, Dk, hK, qo, qp, Dl, Dm, Dn, hL, qq, hM, qr, hN, qs int32
	var qt, aj, hO, qu, qv, hP, Do, hQ, hR, qw, qx, qy, qz, qA, Dp, qB int32
	var qC, Dq, Dr, Ds, Dt, Du, qD, qE, aq, qF, qG, N, qH, qI, qJ, qK int32
	var qL, qM, qN, qO, qP, qQ, bt, qR, qS, hS, Dv, Dw, hT, hU, qT, qU int32
	var hV, hW, hX, qV, qW, eI, eJ, Dx, Dy, Dz, eK, qX, qY, qZ, q0, hY int32
	var q1, q2, q3, eL, q4, q5, q6, bu, DA, hZ, bv, DB, q7, h0, q8, h1 int32
	var q9, DC, bw, X, ak, ra, rb, rc, rd, DD, DE, DF, DG, an, re, rf int32
	var eM, rg, rh, ri, DH, DI, b4, h2, rj, rk, rl, DJ, DK, DL, DM, DN int32
	var DO, DP, DQ, rm, rn, DR, b5, b6, DS, DT, h3, cZ, ro, rp, h4, h5 int32
	var rq, rr, bx, eN, eO, DU, aT, eP, rs, rt, ru, rv, rw, rx, ry, DV int32
	var rz, h6, DW, DX, DY, eQ, rA, rB, rC, rD, rE, b7, rF, rG, rH, rI int32
	var rJ, rK, rL, DZ, D0, D1, D2, c0, rM, rN, c1, c2, rO, rP, rQ, rR int32
	var rS, rT, b8, b9, eR, rU, rV, c3, c4, eS, aU, by, ca, rW, eT, rX int32
	var rY, rZ, eU, r0, r1, r2, r3, r4, c5, D3, bz, aV, D4, r5, D5, D6 int32
	var D7, D8, D9, h7, r6, h8, r7, Ea, r8, h9, r9, Eb, Ec, ia, Ed, eV int32
	var sa, eW, sb, sc, Ee, ib, sd, Ef, Eg, c6, se, sf, sg, eX, sh, si int32
	var sj, sk, sl, sm, sn, so, i, O, sp, Eh, Ei, cb, ic, sq, sr, ss int32
	var Ej, Ek, El, Em, En, Eo, Ep, Eq, st, su, Er, bA, k, sv, sw, Es int32
	var sx, Et, Eu, Ev, Ew, c7, id, sy, sz, Ex, sA, Ey, Ez, EA, EB, EC int32
	var sB, ED, sC, EE, c8, sD, EF, sE, EG, sF, EH, EI, EJ, c9, ie, sG int32
	var sH, EK, sI, EL, EM, EN, EO, EP, sJ, EQ, sK, ER, da, sL, ES, sM int32
	var ET, EU, EV, sN, EW, EX, sO, ig, EY, sP, sQ, EZ, E0, E1, E2, E3 int32
	var E4, E5, E6, sR, sS, E7, Y, sT, sU, sV, E8, E9, db, dc, sW, sX int32
	var ih, ii, sY, sZ, aW, bB, eY, eZ, aX, s0, s1, s2, s3, e0, s4, Fa int32
	var s5, ij, Fb, Fc, Fd, e1, s6, s7, s8, s9, F, ta, tb, tc, Fe, Ff int32
	var cc, ik, td, te, tf, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, tg, th, Fo int32
	var bC, ti, tj, il, Fp, tk, Fq, dd, Fr, B, tl, tm, im, tn, to, tp int32
	var tq, tr, Fs, Ft, cd, in, ts, Fu, Fv, Fw, Fx, Fy, tt, tu, Fz, FA int32
	var FB, FC, FD, FE, FF, FG, tv, tw, FH, ce, io, de, tx, ty, tz, FI int32
	var tA, FJ, FK, FL, FM, df, ip, tB, tC, FN, tD, FO, FP, FQ, FR, FS int32
	var tE, FT, tF, FU, dg, tG, FV, tH, FW, FX, FY, iq, FZ, tI, F0, F1 int32
	var F2, F3, dh, ir, tJ, tK, F4, tL, F5, F6, F7, F8, F9, tM, Ga, tN int32
	var Gb, di, tO, tP, Gc, tQ, tR, is, Gd, Ge, dj, dk, Gf, Gg, it, iu int32
	var tS, tT, iv, iw, ix, tU, tV, e2, e3, Gh, Gi, Gj, Gk, dl, Gl, tW int32
	var iy, tX, tY, tZ, e4, t0, t1, e5, Gm, Gn, t2, dm, Go, Gp, dn, iz int32
	var Gq, Gr, iA, iB, t3, t4, iC, iD, iE, t5, t6, e6, e7, Gs, Gt, Gu int32
	var Gv, do, Gw, t7, t8, iF, t9, ua, iG, e8, ub, uc, Z, aa, Gx, Gy int32
	var ud, iH, e9, Gz, GA, dp, iI, GB, GC, iJ, dq, ue, uf, iK, iL, iM int32
	var ug, uh, fa, dr, fb, GD, GE, GF, GG, ui, uj, iN, uk, ul, iO, um int32
	var un, iP, uo, up, GH, uq, GI, GJ, iQ, ds, ur, us, iR, iS, ut, uu int32
	var fc, bD, fd, GK, bE, GL, iT, uv, uw, dt, ux, uy, iU, GM, bF, uz int32
	var uA, GN, uB, GO, GP, iV, du, uC, uD, iW, iX, iY, uE, uF, fe, dv int32
	var ff, GQ, fg, iZ, uG, uH, uI, uJ, uK, aA, dw, uL, uM, i0, uN, uO int32
	var uP, uQ, uR, uS, ab, ac, ad, ae, af, uT, fh, uU, uV, uW, uX, i1 int32
	var uY, uZ, dx, dy, dz, dA, dB, ar, fi, u0, u1, aY, u2, fj, u3, u4 int32
	var u5, fk, u6, u7, u8, u9, va, vb, GR, fl, bG, aZ, GS, vc, GT, GU int32
	var GV, GW, GX, i2, vd, i3, ve, GY, vf, i4, vg, GZ, G2, i5, vh, i6 int32
	var vi, G3, a0, vj, G4, i7, G6, dC, vk, vl, G7, G8, Ha, vm, as, vn int32
	var Hb, fm, vo, Hc, vp, vq, Hd, He, i8, cf, Hf, Hg, i9, ja, vr, vs int32
	var vt, vu, dD, vv, vw, cg, Hh, Hi, dE, vx, vy, vz, vA, vB, vC, dF int32
	var Hj, vD, vE, at, dG, fn, vF, vG, vH, aB, vI, Hk, vJ, vK, vL, jb int32
	var vM, dH, vN, jc, vO, dI, vP, dJ, vQ, vR, vS, fo, vT, vU, vV, vW int32
	var vX, vY, ch, fp, fq, Hl, Hm, fr, vZ, v0, v1, v2, v3, v4, jd, a1 int32
	var v5, fs, v6, v7, v8, v9, dK, wa, wb, wc, ft, wd, we, wf, wg, dL int32
	var wh, wi, aC, aD, aE, wj, wk, wl, dM, dN, wm, wn, ci, wo, wp, wq int32
	var je, Hn, wr, ws, Ho, Hp, Hq, bH, bI, au, p, l, q, n, r, A int32
	var s, t, u, v, w, x, y, z, fu, wt, wu, fv, wv, ww, fw, wx int32
	var wy, wz, wA, wB, jf, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, wC, wD, bJ, d1, a2, d2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT int32
	var wU, wV, wW, wX int32
	var Hr, Hs, wY, wZ, Ht, Hu, w0, w1, Hv, Hw, w2, w3, Hx, Hy, w4, w5 int64
	var Hz, HA, w6, w7, HB, HC, w8, w9, HD, HE, xa, xb, HF, HG, xc, xd int64
	var HH, HI, xe, xf, HJ, HK, xg, xh, HL, HM, xi, xj, HN, HO, xk, xl int64
	var HP, HQ, xm, xn, HR, HS, xo, xp, HT, HU, xq, xr int64
	var HV, HW, HX, HY, HZ, H0, H1, H2, H3, H4, H5, H6, H7, H8, H9 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xz, xC, yc, yW, Av, Ay, AD, A3, BH, Dk, Dn, Ds, Fy, Hm, Hq
	bK = 0
	xs = m.G0
	b = xs - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bK
	jg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jg {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = jg + 1
ea:
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	xt = m.G31
	if jh == xt {
		goto eb
	}
	xu = m.G30
	if jh != xu {
		goto ec
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ji != 2 {
		cj = ji
		goto bP
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < jk {
		jl = jj
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = jk + 1
	xv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jl = xv
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < jm {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = jm + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fy
Z:
	c = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ck
	G = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d = m.Env.PyList_New(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	if d != 0 {
		goto ef
	}
	aF = 0
	p = l5
	l = b
	q = G
	n = ck
	r = c
	A = 140
	s = aF
	t = aF
	u = aF
	v = aF
	w = aF
	x = aF
	y = aF
	z = aF
a:
	fu = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if fu == 0 {
		goto aa
	}
	wt = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < wt {
		goto aa
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = wu
	if wu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
aa:
	fv = *(*int32)(unsafe.Add(a, uint32(l)+264))
	if fv == 0 {
		goto ab
	}
	wv = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < wv {
		goto ab
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = ww
	if ww != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
ab:
	fw = *(*int32)(unsafe.Add(a, uint32(l)+260))
	if fw == 0 {
		goto ac
	}
	wx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < wx {
		goto ac
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = wy
	if wy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
ac:
	if n == 0 {
		goto ad
	}
	wz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < wz {
		goto ad
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = wA
	if wA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	wB = m.G1
	Fn8610(m, wB+12881, A, wB+2627)
	a = m.M
	jf = 0
	if r == jf {
		bJ = p
		d1 = l
		a2 = q
		d2 = jf
		a3 = s
		a4 = t
		a5 = u
		a6 = v
		a7 = w
		a8 = x
		a9 = y
		ba = z
		goto F
	}
	dO = p
	dP = l
	dQ = q
	dR = r
	dS = jf
	dT = s
	dU = t
	dV = u
	dW = v
	dX = w
	dY = x
	dZ = y
	d0 = z
bQ:
	wC = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < wC {
		bJ = dO
		d1 = dP
		a2 = dQ
		d2 = dS
		a3 = dT
		a4 = dU
		a5 = dV
		a6 = dW
		a7 = dX
		a8 = dY
		a9 = dZ
		ba = d0
		goto F
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = wD
	if wD != 0 {
		bJ = dO
		d1 = dP
		a2 = dQ
		d2 = dS
		a3 = dT
		a4 = dU
		a5 = dV
		a6 = dW
		a7 = dX
		a8 = dY
		a9 = dZ
		ba = d0
		goto F
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	bJ = dO
	d1 = dP
	a2 = dQ
	d2 = dS
	a3 = dT
	a4 = dU
	a5 = dV
	a6 = dW
	a7 = dX
	a8 = dY
	a9 = dZ
	ba = d0
F:
	if a2 == 0 {
		goto ae
	}
	wE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < wE {
		goto ae
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = wF
	if wF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ae:
	if a3 == 0 {
		goto af
	}
	wG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < wG {
		goto af
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = wH
	if wH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
af:
	if ba == 0 {
		goto ag
	}
	wI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < wI {
		goto ag
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = wJ
	if wJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ag:
	if a9 == 0 {
		goto ah
	}
	wK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < wK {
		goto ah
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = wL
	if wL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ah:
	if a8 == 0 {
		goto ai
	}
	wM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < wM {
		goto ai
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = wN
	if wN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ai:
	if a7 == 0 {
		goto aj
	}
	wO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < wO {
		goto aj
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = wP
	if wP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aj:
	if a6 == 0 {
		goto ak
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < wQ {
		goto ak
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = wR
	if wR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ak:
	if a5 == 0 {
		goto al
	}
	wS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < wS {
		goto al
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = wT
	if wT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
al:
	if a4 == 0 {
		goto am
	}
	wU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < wU {
		goto am
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = wV
	if wV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
am:
	wW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < wW {
		goto bR
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = wX
	if wX != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bR:
	m.G0 = d1 + 272
	return d2
f:
	au = 0
	p = l5
	l = b
	q = bH
	n = au
	r = au
	A = bI
	s = au
	t = au
	u = au
	v = au
	w = au
	x = au
	y = au
	z = au
	goto a
bS:
	wp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < wp {
		goto bT
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = wq
	if wq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bT:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = je
	Hn = Fn8700(m)
	a = m.M
	if Hn != 0 {
		bH = je
		bI = d3
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = wo
	wr = m.G1
	if fD != 0 {
		goto eg
	}
	ws = 24961
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = wr + ws
	Ho = m.G24
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)))
	Hq = m.Env.PyErr_Format(m, Hp, wr+48057, b+208)
	a = m.M
	bH = je
	bI = d3
	goto f
ec:
	ag = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ag
	d3 = 139
	if ag != 0 {
		goto ei
	}
	bH = 0
	bI = d3
	goto f
ej:
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fA
	jr = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < jr {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = jr + 1
ek:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fB
	js = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < js {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = js + 1
	goto Z
bP:
	if cj < 3 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	xw = m.G1
	xx = m.G24
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	xz = m.Env.PyErr_Format(m, xy, xw+94881, b+176)
	a = m.M
	bH = 0
	bI = 139
	goto f
eb:
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if jn == 2 {
		goto ej
	}
	cj = jn
	goto bP
el:
	fz = 0
	jo = 139
	if cj < fz {
		bH = fz
		bI = jo
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cj
	jp = m.G1
	if cj != 0 {
		goto em
	}
	jq = 24961
en:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jp + jq
	xA = m.G24
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	xC = m.Env.PyErr_Format(m, xB, jp+48057, b+192)
	a = m.M
	bH = fz
	bI = jo
	goto f
em:
	jq = 95378
	goto en
ei:
	xD = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(xD)+112))
	fD = m.T0[fC].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fD
	if fD == 0 {
		wo = 0
		goto bS
	}
	jt = m.T0[fC].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jt
	if jt == 0 {
		wo = 1
		goto bS
	}
	ju = 0
	xE = m.T0[fC].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	xF = Fn8701(m, xE)
	a = m.M
	if xF < ju {
		bH = ju
		bI = d3
		goto f
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jv {
		goto bU
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jw
	if jw != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	goto Z
ef:
	xG = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[0])))
	xH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(xH)+72))
	if jy == 0 {
		goto eo
	}
	xI = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, d, jx)
	a = m.M
	h = xI
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h
	if h != 0 {
		goto eq
	}
	bb = 0
	p = l5
	l = b
	q = G
	n = ck
	r = c
	A = 141
	s = d
	t = bb
	u = bb
	v = bb
	w = bb
	x = bb
	y = bb
	z = bb
	goto a
eo:
	xJ = m.Env.PyObject_GetAttr(m, d, jx)
	a = m.M
	h = xJ
	goto ep
eq:
	xK = m.G5
	if l5 != xK {
		j = l5
		goto bV
	}
	fE = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fE
	xL = m.G5
	if fE != 0 {
		goto er
	}
	wm = xL
	wn = 144
es:
	ci = 0
	p = wm
	l = b
	q = G
	n = ck
	r = c
	A = wn
	s = d
	t = ci
	u = ci
	v = ci
	w = ci
	x = ci
	y = ci
	z = h
	goto a
bV:
	xP = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[1])))
	xQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(xQ)+72))
	if jC == 0 {
		goto et
	}
	xR = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, j, jB)
	a = m.M
	f = xR
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f
	if f != 0 {
		goto ev
	}
	wm = j
	wn = 145
	goto es
er:
	xM = m.G5
	jz = *(*int32)(unsafe.Add(a, uint32(xM)))
	if 1073741823 < jz {
		goto bW
	}
	xN = m.G5
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(xN))) = jA
	if jA != 0 {
		goto bW
	}
	xO = m.G5
	m.Env.X_Py_Dealloc(m, xO)
	a = m.M
bW:
	j = fE
	goto bV
et:
	xS = m.Env.PyObject_GetAttr(m, j, jB)
	a = m.M
	f = xS
	goto eu
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	xT = m.G34
	xU = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[2])))
	if jD != xT {
		goto ew
	}
	fF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if fF&1 == 0 {
		goto ex
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jE {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jE + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bL
	jJ = bL
ez:
	jK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jK)+56))
	if fG == 0 {
		goto bX
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	if x4 == 0 {
		goto bX
	}
	x5 = m.G5
	cl = m.Env.PySlice_New(m, G, jJ, x5)
	a = m.M
	if cl == 0 {
		goto bY
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	jL = m.T0[x6].(func(*base.Module, int32, int32) int32)(m, c, cl)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jM {
		goto bZ
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jN
	if jN != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jL
	if jL == 0 {
		goto b0
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+264))
	jO = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < jO {
		goto b1
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = jP
	if jP != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
b1:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jQ
	I = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jQ
	x7 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[3])))
	if I != jR {
		goto eA
	}
b2:
	P = G
	bP = I
G:
	lU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	z4 = m.G34
	z5 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[2])))
	if lU != z4 {
		goto eB
	}
	gv = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if gv&1 == 0 {
		goto eC
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lV {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lV + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bQ
	me = bQ
eE:
	mf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mf {
		goto b3
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mg
	if mg != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b3:
	bR = b + 224 | 4
	av = b + 228
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ei
	ao = ei
	e = ei
	C = bP
	ap = me
	D = ei
eF:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mh
	mi = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[4])))
	gx = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[5])))
	Ag = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, Af, gx, Ag)
	a = m.M
	if cC == mh {
		goto eG
	}
	mj = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mj {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = mj + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cC
	ej = cC
eI:
	Ak = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	Al = m.G21
	if Ak != Al {
		ek = -2147483645
		el = bR
		goto an
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < mn {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = mn + 1
eJ:
	mo = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < mo {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = mo + 1
eK:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gA
	gC = 4
	gD = b + 224
	mp = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < mp {
		ek = gC
		el = gD
		goto an
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = mq
	if mq != 0 {
		ek = gC
		el = gD
		goto an
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	ek = gC
	el = gD
an:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	Am = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Am
	An = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Ao = Fn8622(m, An, el, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Ao
	em = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if em == 0 {
		goto ao
	}
	mr = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < mr {
		goto ao
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = ms
	if ms != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(b)+264))
	mt = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < mt {
		goto b4
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = mu
	if mu != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
b4:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cD
	aN = 168
	aw = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aw == cD {
		dM = cD
		dN = aN
		goto l
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Ap = m.G31
	if mv == Ap {
		goto eL
	}
	Aq = m.G30
	if mv != Aq {
		goto eM
	}
	mw = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if mw != 2 {
		cE = mw
		goto b5
	}
	mx = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(mx)))
	my = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < my {
		mz = mx
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = my + 1
	Ar = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	mz = Ar
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(mz)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < mA {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = mA + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gG
b6:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	mG = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < mG {
		goto b7
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = mH
	if mH != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ao == 0 {
		goto aq
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < mU {
		goto aq
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = mV
	if mV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+260))
	mW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mW {
		goto b8
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mX
	if mX != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	mY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mY {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = mY + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f
	AG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	AH = m.G21
	if AG == AH {
		goto eQ
	}
	en = -2147483646
	eo = av
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bS
	AI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = AI
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	AK = Fn8622(m, AJ, eo, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = AK
	ep = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if ep == 0 {
		goto as
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < m3 {
		goto as
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = m4
	if m4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	gU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	m5 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < m5 {
		goto b9
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = m6
	if m6 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
b9:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
	E = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if E != 0 {
		goto eR
	}
	p = j
	l = b
	q = J
	n = cF
	r = c
	A = 169
	s = d
	t = e
	u = D
	v = bS
	w = 0
	x = C
	y = f
	z = h
	goto a
ca:
	gw = 0
	p = j
	l = b
	q = l8
	n = l9
	r = c
	A = ma
	s = mb
	t = mc
	u = gw
	v = gw
	w = gw
	x = md
	y = f
	z = h
	goto a
e:
	l8 = aI
	l9 = aJ
	ma = aK
	mb = aL
	mc = 0
	md = aM
	goto ca
cb:
	cB = 0
	p = j
	l = b
	q = G
	n = lT
	r = c
	A = 148
	s = d
	t = cB
	u = cB
	v = cB
	w = cB
	x = cB
	y = f
	z = h
	goto a
eA:
	yd = m.G5
	if I == yd {
		goto at
	}
	ye = *(*int32)(unsafe.Add(a, uint32(I)+4))
	yf = m.G20
	if ye != yf {
		goto eS
	}
	yg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if yg != 1 {
		goto at
	}
	cm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fI = cm & 32
	jT = int32(uint32(cm)>>2) & 7
	if jT == 1 {
		goto eT
	}
	if jT != 2 {
		goto eU
	}
	if fI == 0 {
		goto eV
	}
	if cm&64 != 0 {
		goto eW
	}
	jU = 28
eX:
	yh = int32(*(*uint16)(unsafe.Add(a, uint32(I+jU))))
	cn = yh
H:
	if cn == 34 {
		goto b2
	}
at:
	fJ = 0
	j0 = m.Env.PySequence_Contains(m, l7, I)
	a = m.M
	if fJ <= j0 {
		goto eY
	}
	gp = fJ
	gq = 151
cc:
	gr = G
	gs = gp
	gt = gq
cd:
	lP = gr
	lQ = gs
	lR = gt
	lS = 0
eZ:
	gu = 0
	p = j
	l = b
	q = lP
	n = lQ
	r = c
	A = lR
	s = d
	t = lS
	u = gu
	v = gu
	w = gu
	x = I
	y = f
	z = h
	goto a
bY:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jS
	lT = jS
	goto cb
bX:
	x8 = *(*int32)(unsafe.Add(a, uint32(jK)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = x8
	x9 = m.G1
	ya = m.G10
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	yc = m.Env.PyErr_Format(m, yb, x9+58379, b)
	a = m.M
	goto bY
b0:
	lT = 0
	goto cb
m:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bc
	if bc == 0 {
		goto b0
	}
	jJ = bc
	goto ez
e0:
	jH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if jF != 0 {
		goto e1
	}
	jI = jH
e2:
	x3 = m.Env.PyLong_FromLong(m, jI+1)
	a = m.M
	bc = x3
	goto m
ew:
	x0 = m.G33
	if jD != x0 {
		goto e3
	}
	HV = *(*float64)(unsafe.Add(a, uint32(G)+8))
	x1 = m.Env.PyFloat_FromDouble(m, base.F64_add(HV, float64(1)))
	a = m.M
	bc = x1
	goto m
ex:
	jF = fF & 2
	jG = int32(uint32(fF) >> 3)
	if jG == 1 {
		goto e0
	}
	if jG != 2 {
		goto e4
	}
	Hr = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	Hs = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	wY = Hr<<30 | Hs
	if jF != 0 {
		goto e5
	}
	wZ = wY
e6:
	xV = m.Env.PyLong_FromLongLong(m, wZ+1)
	a = m.M
	bc = xV
	goto m
e4:
	xW = m.G34
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+48))
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	xZ = m.T0[xY].(func(*base.Module, int32, int32) int32)(m, G, bL)
	a = m.M
	bc = xZ
	goto m
e5:
	wZ = 0 - wY
	goto e6
e3:
	x2 = m.Env.PyNumber_Add(m, G, bL)
	a = m.M
	bc = x2
	goto m
e1:
	jI = 0 - jH
	goto e2
eS:
	jY = 0
	yp = m.Env.PyObject_RichCompare(m, I, jR, int32(3))
	a = m.M
	jZ = Fn8702(m, yp)
	a = m.M
	if jY <= jZ {
		goto e7
	}
	gp = jY
	gq = 150
	goto cc
eU:
	if fI == 0 {
		goto e8
	}
	if cm&64 != 0 {
		goto e9
	}
	jW = 28
fa:
	jX = I + jW
fb:
	yo = *(*int32)(unsafe.Add(a, uint32(jX)))
	cn = yo
	goto H
eV:
	yl = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ym = int32(*(*uint16)(unsafe.Add(a, uint32(yl))))
	cn = ym
	goto H
eT:
	if fI == 0 {
		goto fc
	}
	if cm&64 != 0 {
		goto fd
	}
	jV = 28
fe:
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(I+jV))))
	cn = yi
	goto H
eW:
	jU = 20
	goto eX
fc:
	yj = *(*int32)(unsafe.Add(a, uint32(I)+28))
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(yj))))
	cn = yk
	goto H
fd:
	jV = 20
	goto fe
e8:
	yn = *(*int32)(unsafe.Add(a, uint32(I)+28))
	jX = yn
	goto fb
e9:
	jW = 20
	goto fa
e7:
	if jZ == 0 {
		goto b2
	}
	goto at
eY:
	if j0 == 1 {
		goto ff
	}
	o = G
	g = I
fg:
	yM = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[6])))
	if g == kz {
		goto au
	}
	yN = m.G5
	if g == yN {
		goto fh
	}
	yO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	yP = m.G20
	if yO != yP {
		goto fi
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if yQ != 1 {
		goto ce
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fR = cs & 32
	kA = int32(uint32(cs)>>2) & 7
	if kA == 1 {
		goto fj
	}
	if kA != 2 {
		goto fk
	}
	if fR == 0 {
		goto fl
	}
	if cs&64 != 0 {
		goto fm
	}
	kB = 28
fn:
	yR = int32(*(*uint16)(unsafe.Add(a, uint32(g+kB))))
	ct = yR
I:
	if ct == 125 {
		goto au
	}
ce:
	zH = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[3])))
	if g == lv {
		P = o
		bP = g
		goto G
	}
	zI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	zJ = m.G20
	if zI != zJ {
		goto fo
	}
	zK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if zK != 1 {
		goto av
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ge = cy & 32
	lw = int32(uint32(cy)>>2) & 7
	if lw == 1 {
		goto fp
	}
	if lw != 2 {
		goto fq
	}
	if ge == 0 {
		goto fr
	}
	if cy&64 != 0 {
		goto fs
	}
	lx = 28
ft:
	zL = int32(*(*uint16)(unsafe.Add(a, uint32(g+lx))))
	cz = zL
J:
	if cz == 34 {
		P = o
		bP = g
		goto G
	}
av:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gf
	zU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[7])))
	cA = Fn8614(m, zV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cA
	gg = 164
	if cA == gf {
		aI = o
		aJ = gf
		aK = gg
		aL = d
		aM = g
		goto e
	}
	zW = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	zX = m.G21
	if zW == zX {
		goto fu
	}
	eg = b + 224 | 4
	eh = -2147483645
aw:
	zY = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = zY
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z0
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	z2 = Fn8622(m, z1, eg, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = z2
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn8597(m, z3)
	a = m.M
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = lH
	gm = *(*int32)(unsafe.Add(a, uint32(b)+260))
	lI = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < lI {
		goto cf
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = lJ
	if lJ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
cf:
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if lL == lK {
		aI = o
		aJ = lH
		aK = gg
		aL = d
		aM = g
		goto e
	}
	lM = 0
	Fn8697(m, lL, lM)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(b)+268))
	lN = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < lN {
		goto cg
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = lO
	if lO != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	aI = o
	aJ = lM
	aK = gg
	aL = d
	aM = g
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = gc
	zG = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(cw)+20)) = zG
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(ga))) = cx
	*(*int32)(unsafe.Add(a, uint32(ef))) = cx
	dO = j
	dP = b
	dQ = o
	dR = c
	dS = cw
	dT = gb
	dU = cx
	dV = cx
	dW = cx
	dX = gd
	dY = g
	dZ = f
	d0 = h
	goto bQ
fv:
	ef = lp
	ga = lo
	cw = f7
	gb = d
	gc = bf
	gd = bf
	goto ax
ch:
	ee = 0
	p = j
	l = b
	q = o
	n = ee
	r = c
	A = 158
	s = d
	t = ee
	u = ee
	v = ee
	w = bf
	x = g
	y = f
	z = h
	goto a
ci:
	*(*int32)(unsafe.Add(a, uint32(f9))) = ls + 1
	zF = *(*int32)(unsafe.Add(a, uint32(f8)))
	ef = lr
	ga = f8
	cw = zF
	gb = lt
	gc = f9
	gd = lu
	goto ax
cj:
	f7 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f7
	if f7 == 0 {
		goto ch
	}
	lo = b + 264
	lp = b + 260
	lq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= lq {
		goto fv
	}
	lr = lp
	ls = lq
	f8 = lo
	lt = d
	f9 = bf
	lu = bf
	goto ci
fw:
	ef = ll
	ga = lk
	cw = f6
	gb = bg
	gc = bg
	gd = lm
	goto ax
ck:
	aI = o
	aJ = 0
	aK = 162
	aL = bg
	aM = g
	goto e
cl:
	f6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f6
	if f6 == 0 {
		goto ck
	}
	lk = b + 268
	ll = b + 264
	lm = 0
	ln = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741824 <= ln {
		goto fw
	}
	lr = ll
	ls = ln
	f8 = lk
	lt = bg
	f9 = bg
	lu = lm
	goto ci
fh:
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[3])))
	lj = m.G5
	if zE != lj {
		goto av
	}
	P = o
	bP = lj
	goto G
au:
	y5 = m.G5
	if l4 == y5 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	kI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < kI {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = kI + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = l4
	y6 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	y7 = m.G21
	if y6 == y7 {
		goto fz
	}
	d7 = b + 228
	d8 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	y8 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y8
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	za = Fn8622(m, y9, d7, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = za
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if d9 == 0 {
		goto az
	}
	kN = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < kN {
		goto az
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = kO
	if kO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
az:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = kP
	fX = *(*int32)(unsafe.Add(a, uint32(b)+264))
	kQ = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < kQ {
		goto cm
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = kR
	if kR != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bf != 0 {
		goto fA
	}
	aI = o
	aJ = kP
	aK = 157
	aL = d
	aM = g
	goto e
fi:
	kG = 0
	y4 = m.Env.PyObject_RichCompare(m, g, kz, int32(2))
	a = m.M
	kH = Fn8702(m, y4)
	a = m.M
	if kG <= kH {
		goto fB
	}
	l8 = o
	l9 = 0
	ma = 155
	mb = d
	mc = kG
	md = g
	goto ca
fk:
	if fR == 0 {
		goto fC
	}
	if cs&64 != 0 {
		goto fD
	}
	kE = 28
fE:
	kF = g + kE
fF:
	y3 = *(*int32)(unsafe.Add(a, uint32(kF)))
	ct = y3
	goto I
fl:
	y0 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	y1 = int32(*(*uint16)(unsafe.Add(a, uint32(y0))))
	ct = y1
	goto I
fj:
	if fR == 0 {
		goto fG
	}
	if cs&64 != 0 {
		goto fH
	}
	kD = 28
fI:
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(g+kD))))
	ct = yX
	goto I
cn:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kC
	gr = U
	gs = kC
	gt = 153
	goto cd
co:
	yS = *(*int32)(unsafe.Add(a, uint32(kr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = yS
	yT = m.G1
	yU = m.G10
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = m.Env.PyErr_Format(m, yV, yT+58379, b+160)
	a = m.M
	goto cn
cp:
	gr = U
	gs = 0
	gt = 153
	goto cd
ff:
	j1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < j1 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = j1 + 1
fJ:
	yq = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	yr = m.G21
	if yq == yr {
		goto fK
	}
	aG = 0
	d4 = -2147483646
	d5 = b + 228
	bd = l6
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aG
	ys = Fn8622(m, bd, d5, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ys
	if aG == 0 {
		goto aB
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < j6 {
		goto aB
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = j7
	if j7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aB:
	j8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < j8 {
		goto cq
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = j9
	if j9 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cq:
	ka = 152
	cq = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cq != 0 {
		goto fL
	}
	gp = 0
	gq = ka
	goto cc
fK:
	co = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < j2 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = j2 + 1
fM:
	j3 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < j3 {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = j3 + 1
fN:
	fK = 3
	fL = b + 224
	j4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < j4 {
		aG = cp
		d4 = fK
		d5 = fL
		bd = co
		goto aA
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = j5
	if j5 != 0 {
		aG = cp
		d4 = fK
		d5 = fL
		bd = co
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	aG = cp
	d4 = fK
	d5 = fL
	bd = co
	goto aA
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cq
	kb = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kb {
		kc = cq
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kb + 1
	yt = *(*int32)(unsafe.Add(a, uint32(b)+264))
	kc = yt
fO:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kc
	yu = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[9])))
	yw = m.Env.PyObject_VectorcallMethod(m, yv, b+224, int32(-2147483647), fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = yw
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if d6 == fM {
		goto aC
	}
	kd = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < kd {
		goto aC
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ke
	if ke != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	kf = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < kf {
		goto cr
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = kg
	if kg != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
cr:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kh
	U = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if U == 0 {
		lP = G
		lQ = 0
		lR = ka
		lS = kh
		goto eZ
	}
	ki = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ki {
		goto cs
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kj
	if kj != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	yx = m.G34
	yy = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[2])))
	if kk != yx {
		goto fP
	}
	fO = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if fO&1 == 0 {
		goto fQ
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kl {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = kl + 1
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bM
	kq = bM
fS:
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(kr)+56))
	if fP == 0 {
		goto co
	}
	yI = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	if yI == 0 {
		goto co
	}
	yJ = m.G5
	cr = m.Env.PySlice_New(m, U, kq, yJ)
	a = m.M
	if cr == 0 {
		goto cn
	}
	yK = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	ks = m.T0[yK].(func(*base.Module, int32, int32) int32)(m, c, cr)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kt {
		goto ct
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ku
	if ku != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ks
	if ks == 0 {
		goto cp
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	kv = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < kv {
		goto cu
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = kw
	if kw != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	yL = *(*int32)(unsafe.Add(a, uint32(b)+260))
	kx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kx {
		goto cv
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ky
	if ky != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	o = U
	g = yL
	goto fg
n:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = be
	if be == 0 {
		goto cp
	}
	kq = be
	goto fS
fT:
	ko = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if km != 0 {
		goto fU
	}
	kp = ko
fV:
	yH = m.Env.PyLong_FromLong(m, kp+1)
	a = m.M
	be = yH
	goto n
fP:
	yE = m.G33
	if kk != yE {
		goto fW
	}
	HW = *(*float64)(unsafe.Add(a, uint32(U)+8))
	yF = m.Env.PyFloat_FromDouble(m, base.F64_add(HW, float64(1)))
	a = m.M
	be = yF
	goto n
fQ:
	km = fO & 2
	kn = int32(uint32(fO) >> 3)
	if kn == 1 {
		goto fT
	}
	if kn != 2 {
		goto fX
	}
	Ht = int64(*(*uint32)(unsafe.Add(a, uint32(U)+16)))
	Hu = int64(*(*uint32)(unsafe.Add(a, uint32(U)+12)))
	w0 = Ht<<30 | Hu
	if km != 0 {
		goto fY
	}
	w1 = w0
fZ:
	yz = m.Env.PyLong_FromLongLong(m, w1+1)
	a = m.M
	be = yz
	goto n
fX:
	yA = m.G34
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+48))
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = m.T0[yC].(func(*base.Module, int32, int32) int32)(m, U, bM)
	a = m.M
	be = yD
	goto n
fY:
	w1 = 0 - w0
	goto fZ
fW:
	yG = m.Env.PyNumber_Add(m, U, bM)
	a = m.M
	be = yG
	goto n
fU:
	kp = 0 - ko
	goto fV
fm:
	kB = 20
	goto fn
fG:
	yY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(yY))))
	ct = yZ
	goto I
fH:
	kD = 20
	goto fI
fC:
	y2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	kF = y2
	goto fF
fD:
	kE = 20
	goto fE
fB:
	if kH == 0 {
		goto ce
	}
	goto au
fx:
	aH = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aH
	if aH != 0 {
		goto f0
	}
	aI = o
	aJ = fJ
	aK = 159
	aL = d
	aM = g
	goto e
fz:
	fS = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < kJ {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = kJ + 1
f1:
	kK = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < kK {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = kK + 1
f2:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fT
	fV = 2
	fW = b + 224
	kL = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < kL {
		d7 = fW
		d8 = fV
		goto ay
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = kM
	if kM != 0 {
		d7 = fW
		d8 = fV
		goto ay
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	d7 = fW
	d8 = fV
	goto ay
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	zb = m.G34
	zc = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[2])))
	if kS != zb {
		goto f3
	}
	fY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fY&1 == 0 {
		goto f4
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kT {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = kT + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cu
	goto cj
o:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bN
	if bN != 0 {
		goto cj
	}
	goto ch
f6:
	kW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if kU != 0 {
		goto f7
	}
	kX = kW
f8:
	zl = m.Env.PyLong_FromLong(m, kX+1)
	a = m.M
	bN = zl
	goto o
f3:
	zi = m.G33
	if kS != zi {
		goto f9
	}
	HX = *(*float64)(unsafe.Add(a, uint32(o)+8))
	zj = m.Env.PyFloat_FromDouble(m, base.F64_add(HX, float64(1)))
	a = m.M
	bN = zj
	goto o
f4:
	kU = fY & 2
	kV = int32(uint32(fY) >> 3)
	if kV == 1 {
		goto f6
	}
	if kV != 2 {
		goto ga
	}
	Hv = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	Hw = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	w2 = Hv<<30 | Hw
	if kU != 0 {
		goto gb
	}
	w3 = w2
gc:
	zd = m.Env.PyLong_FromLongLong(m, w3+1)
	a = m.M
	bN = zd
	goto o
ga:
	ze = m.G34
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+48))
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	zh = m.T0[zg].(func(*base.Module, int32, int32) int32)(m, o, cu)
	a = m.M
	bN = zh
	goto o
gb:
	w3 = 0 - w2
	goto gc
f9:
	zk = m.Env.PyNumber_Add(m, o, cu)
	a = m.M
	bN = zk
	goto o
f7:
	kX = 0 - kW
	goto f8
f0:
	kY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kY {
		goto cw
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kZ
	if kZ != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	zm = m.G5
	if l3 != zm {
		goto gd
	}
	bg = aH
ge:
	ld = *(*int32)(unsafe.Add(a, uint32(o)+4))
	zs = m.G34
	zt = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[2])))
	if ld != zs {
		goto gf
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f5&1 == 0 {
		goto gg
	}
	le = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < le {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = le + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cv
	goto cl
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	k0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < k0 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k0 + 1
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l3
	zn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	zo = m.G21
	if zn == zo {
		goto gj
	}
	ea = b + 228
	eb = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aH
	zp = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = zp
	zq = *(*int32)(unsafe.Add(a, uint32(b)+268))
	zr = Fn8622(m, zq, ea, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = zr
	ec = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if ec == 0 {
		goto aE
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < k5 {
		goto aE
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = k6
	if k6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aE:
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = k7
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	k8 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < k8 {
		goto cx
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = k9
	if k9 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	la = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if la != 0 {
		goto gk
	}
	ed = 0
	p = j
	l = b
	q = o
	n = k7
	r = c
	A = 161
	s = aH
	t = ed
	u = ed
	v = ed
	w = ed
	x = g
	y = f
	z = h
	goto a
gj:
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < k1 {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = k1 + 1
gl:
	k2 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < k2 {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = k2 + 1
gm:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f0
	f2 = 2
	f3 = b + 224
	k3 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < k3 {
		ea = f3
		eb = f2
		goto aD
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = k4
	if k4 != 0 {
		ea = f3
		eb = f2
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	ea = f3
	eb = f2
	goto aD
gk:
	lb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lb {
		goto cy
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lc
	if lc != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	bg = la
	goto ge
p:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bO
	if bO != 0 {
		goto cl
	}
	goto ck
gn:
	lh = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if lf != 0 {
		goto gp
	}
	li = lh
gq:
	zC = m.Env.PyLong_FromLong(m, li+1)
	a = m.M
	bO = zC
	goto p
gf:
	zz = m.G33
	if ld != zz {
		goto gr
	}
	HY = *(*float64)(unsafe.Add(a, uint32(o)+8))
	zA = m.Env.PyFloat_FromDouble(m, base.F64_add(HY, float64(1)))
	a = m.M
	bO = zA
	goto p
gg:
	lf = f5 & 2
	lg = int32(uint32(f5) >> 3)
	if lg == 1 {
		goto gn
	}
	if lg != 2 {
		goto gs
	}
	Hx = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	Hy = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	w4 = Hx<<30 | Hy
	if lf != 0 {
		goto gt
	}
	w5 = w4
gu:
	zu = m.Env.PyLong_FromLongLong(m, w5+1)
	a = m.M
	bO = zu
	goto p
gs:
	zv = m.G34
	zw = *(*int32)(unsafe.Add(a, uint32(zv)+48))
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	zy = m.T0[zx].(func(*base.Module, int32, int32) int32)(m, o, cv)
	a = m.M
	bO = zy
	goto p
gt:
	w5 = 0 - w4
	goto gu
gr:
	zB = m.Env.PyNumber_Add(m, o, cv)
	a = m.M
	bO = zB
	goto p
gp:
	li = 0 - lh
	goto gq
fo:
	lB = 0
	zT = m.Env.PyObject_RichCompare(m, g, lv, int32(3))
	a = m.M
	lC = Fn8702(m, zT)
	a = m.M
	if lB <= lC {
		goto gv
	}
	aI = o
	aJ = lB
	aK = 163
	aL = d
	aM = g
	goto e
fq:
	if ge == 0 {
		goto gw
	}
	if cy&64 != 0 {
		goto gx
	}
	lz = 28
gy:
	lA = g + lz
gz:
	zS = *(*int32)(unsafe.Add(a, uint32(lA)))
	cz = zS
	goto J
fr:
	zP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	zQ = int32(*(*uint16)(unsafe.Add(a, uint32(zP))))
	cz = zQ
	goto J
fp:
	if ge == 0 {
		goto gA
	}
	if cy&64 != 0 {
		goto gB
	}
	ly = 28
gC:
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(g+ly))))
	cz = zM
	goto J
fs:
	lx = 20
	goto ft
gA:
	zN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(zN))))
	cz = zO
	goto J
gB:
	ly = 20
	goto gC
gw:
	zR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	lA = zR
	goto gz
gx:
	lz = 20
	goto gy
gv:
	if lC == 0 {
		P = o
		bP = g
		goto G
	}
	goto av
fu:
	gh = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < lD {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = lD + 1
gD:
	lE = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < lE {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = lE + 1
gE:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gi
	gk = 4
	gl = b + 224
	lF = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < lF {
		eg = gl
		eh = gk
		goto aw
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = lG
	if lG != 0 {
		eg = gl
		eh = gk
		goto aw
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
	eg = gl
	eh = gk
	goto aw
q:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bh
	if bh != 0 {
		me = bh
		goto eE
	}
	aI = P
	aJ = 0
	aK = 166
	aL = d
	aM = bP
	goto e
gF:
	lY = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if lW != 0 {
		goto gG
	}
	lZ = lY
gH:
	Ae = m.Env.PyLong_FromLong(m, lZ+1)
	a = m.M
	bh = Ae
	goto q
eB:
	Ab = m.G33
	if lU != Ab {
		goto gI
	}
	HZ = *(*float64)(unsafe.Add(a, uint32(P)+8))
	Ac = m.Env.PyFloat_FromDouble(m, base.F64_add(HZ, float64(1)))
	a = m.M
	bh = Ac
	goto q
eC:
	lW = gv & 2
	lX = int32(uint32(gv) >> 3)
	if lX == 1 {
		goto gF
	}
	if lX != 2 {
		goto gJ
	}
	Hz = int64(*(*uint32)(unsafe.Add(a, uint32(P)+16)))
	HA = int64(*(*uint32)(unsafe.Add(a, uint32(P)+12)))
	w6 = Hz<<30 | HA
	if lW != 0 {
		goto gK
	}
	w7 = w6
gL:
	z6 = m.Env.PyLong_FromLongLong(m, w7+1)
	a = m.M
	bh = z6
	goto q
gJ:
	z7 = m.G34
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+48))
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	Aa = m.T0[z9].(func(*base.Module, int32, int32) int32)(m, P, bQ)
	a = m.M
	bh = Aa
	goto q
gK:
	w7 = 0 - w6
	goto gL
gI:
	Ad = m.Env.PyNumber_InPlaceAdd(m, P, bQ)
	a = m.M
	bh = Ad
	goto q
gG:
	lZ = 0 - lY
	goto gH
l:
	p = j
	l = b
	q = ap
	n = dM
	r = c
	A = dN
	s = d
	t = e
	u = D
	v = ao
	w = 0
	x = C
	y = f
	z = h
	goto a
cz:
	p = j
	l = b
	q = J
	n = wl
	r = c
	A = 172
	s = d
	t = e
	u = D
	v = E
	w = 0
	x = C
	y = f
	z = h
	goto a
cA:
	p = j
	l = b
	q = J
	n = 0
	r = c
	A = wj
	s = d
	t = e
	u = D
	v = E
	w = wk
	x = C
	y = f
	z = h
	goto a
d:
	p = j
	l = b
	q = aC
	n = aD
	r = c
	A = aE
	s = d
	t = e
	u = D
	v = E
	w = 0
	x = C
	y = f
	z = h
	goto a
K:
	wc = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	ft = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = bo
	if ft == 0 {
		goto aF
	}
	wd = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < wd {
		goto aF
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = we
	if we != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
aF:
	if W == 0 {
		goto aG
	}
	wf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < wf {
		goto aG
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = wg
	if wg != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aG:
	dL = 0
	if ai == dL {
		aC = S
		aD = dL
		aE = al
		goto d
	}
	wh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < wh {
		aC = S
		aD = dL
		aE = al
		goto d
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = wi
	if wi != 0 {
		aC = S
		aD = dL
		aE = al
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aC = S
	aD = dL
	aE = al
	goto d
r:
	u2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = u2
	fj = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if fj == u2 {
		goto aH
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < u3 {
		goto aH
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = u4
	if u4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
aH:
	u5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = u5
	fk = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if fk == u5 {
		goto aI
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < u6 {
		goto aI
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = u7
	if u7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
aI:
	u8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = u8
	if aY == u8 {
		goto aJ
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < u9 {
		goto aJ
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = va
	if va != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aJ:
	vb = *(*int32)(unsafe.Add(a, uint32(eE)+88))
	GR = m.G25
	fl = 187
	if vb == 0 {
		a1 = fl
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(vb)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(GR)))
	if bG == aZ {
		goto aK
	}
	GS = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	vc = *(*int32)(unsafe.Add(a, uint32(GS)+84))
	if vc&67108864 == 0 {
		goto gM
	}
	GT = Fn8630(m, bG, aZ)
	a = m.M
	i5 = GT
cB:
	if i5 == 0 {
		a1 = fl
		goto L
	}
aK:
	vh = m.G1
	Fn8610(m, vh+12881, 187, vh+2627)
	a = m.M
	Fn8611(m, eE, b+260, b+264, b+268)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	vi = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < vi {
		a0 = i6
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(i6))) = vi + 1
	G3 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	a0 = G3
gN:
	vj = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[4])))
	i7 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[7])))
	G6 = *(*int32)(unsafe.Add(a, uint32(i7)+12))
	dC = m.Env.X_PyDict_GetItem_KnownHash(m, G4, i7, G6)
	a = m.M
	if dC == 0 {
		goto gO
	}
	vk = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < vk {
		as = dC
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = vk + 1
	as = dC
cC:
	vn = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Hb = m.G25
	if vn != Hb {
		goto gP
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a0)+36))
	vo = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < vo {
		cf = fm
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = vo + 1
	cf = fm
cD:
	Hf = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Hg = m.G21
	if Hf == Hg {
		goto gQ
	}
	dD = as
	vv = -2147483645
	vw = bR
	cg = 0
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	Hh = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Hi
	dE = Fn8622(m, dD, vw, vv)
	a = m.M
	if cg == 0 {
		goto aL
	}
	vx = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < vx {
		goto aL
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = vy
	if vy != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aL:
	vz = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < vz {
		goto cE
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = vA
	if vA != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
cE:
	vB = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < vB {
		goto cF
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = vC
	if vC != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
cF:
	dF = 0
	if dE == dF {
		at = dF
		goto i
	}
	Hj = m.G5
	Fn8697(m, dE, Hj)
	a = m.M
	vD = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < vD {
		at = dF
		goto i
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = vE
	if vE != 0 {
		at = dF
		goto i
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	at = dF
i:
	dG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fn
	if at == fn {
		goto aM
	}
	vF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < vF {
		goto aM
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = vG
	if vG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aM:
	vH = *(*int32)(unsafe.Add(a, uint32(dG)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(vH)))
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(vH))) = vI
	if aB == vI {
		goto gS
	}
	Hk = m.G5
	if aB != Hk {
		goto gT
	}
gS:
	vJ = 0
	if aB == vJ {
		goto aN
	}
	vK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < vK {
		goto aN
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = vL
	if vL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	vO = 0
	dI = vO
	vP = vJ
	dJ = vO
gU:
	Fn8611(m, dG, b+256, b+252, b+248)
	a = m.M
	vQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < vQ {
		goto cG
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = vR
	if vR != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cG:
	vS = *(*int32)(unsafe.Add(a, uint32(dG)+92))
	fo = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vP
	if fo == 0 {
		goto aO
	}
	vT = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < vT {
		goto aO
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = vU
	if vU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
aO:
	if dI == 0 {
		goto aP
	}
	vV = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < vV {
		goto aP
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = vW
	if vW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
aP:
	if dJ == 0 {
		goto aQ
	}
	vX = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < vX {
		goto aQ
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = vY
	if vY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aQ:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if fq == 0 {
		goto cH
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(fq)+20))
	if Hl == ch {
		goto cH
	}
	Hm = m.Env.PyException_SetTraceback(m, fq, ch)
	a = m.M
cH:
	fr = *(*int32)(unsafe.Add(a, uint32(dG)+88))
	*(*int32)(unsafe.Add(a, uint32(dG)+88)) = fq
	if fr == 0 {
		goto aR
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < vZ {
		goto aR
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = v0
	if v0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
aR:
	if fp == 0 {
		goto aS
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < v1 {
		goto aS
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = v2
	if v2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
aS:
	if ch == 0 {
		goto aT
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < v3 {
		goto aT
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = v4
	if v4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aT:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jd
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jd
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jd
	a1 = 189
L:
	v5 = *(*int32)(unsafe.Add(a, uint32(eE)+92))
	fs = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v5))) = b3
	if fs == 0 {
		goto aU
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < v6 {
		goto aU
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = v7
	if v7 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
aU:
	if ax == 0 {
		goto aV
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < v8 {
		goto aV
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = v9
	if v9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aV:
	dK = 0
	if ay == dK {
		aC = T
		aD = dK
		aE = a1
		goto d
	}
	wa = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < wa {
		aC = T
		aD = dK
		aE = a1
		goto d
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = wb
	if wb != 0 {
		aC = T
		aD = dK
		aE = a1
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	p = j
	l = b
	q = T
	n = dK
	r = c
	A = a1
	s = d
	t = e
	u = D
	v = E
	w = 0
	x = C
	y = f
	z = h
	goto a
g:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if fi == 0 {
		aY = ar
		goto r
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < u0 {
		aY = ar
		goto r
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = u1
	if u1 != 0 {
		aY = ar
		goto r
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
	aY = ar
	goto r
s:
	p = j
	l = b
	q = dx
	n = dy
	r = c
	A = dz
	s = d
	t = dA
	u = aq
	v = E
	w = 0
	x = dB
	y = f
	z = h
	goto a
M:
	uT = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	fh = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = bw
	if fh == 0 {
		goto aW
	}
	uU = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < uU {
		goto aW
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = uV
	if uV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
aW:
	if X == 0 {
		goto aX
	}
	uW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < uW {
		goto aX
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = uX
	if uX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aX:
	i1 = 0
	if ak == i1 {
		goto aY
	}
	uY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < uY {
		goto aY
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = uZ
	if uZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	dx = aU
	dy = i1
	dz = eS
	dA = e
	dB = by
	goto s
b:
	p = j
	l = b
	q = ab
	n = ac
	r = c
	A = ad
	s = ae
	t = af
	u = aq
	v = E
	w = 0
	x = i
	y = f
	z = h
	goto a
aZ:
	GH = m.G5
	if l4 == GH {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	uq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < uq {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = uq + 1
gW:
	GI = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	GJ = m.G21
	if GI == GJ {
		goto gX
	}
	fc = -2147483647
	bD = l4
	fd = av
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	GK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = GK
	bE = Fn8622(m, bD, fd, fc)
	a = m.M
	GL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn8597(m, GL)
	a = m.M
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iT
	uv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < uv {
		goto cI
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = uw
	if uw != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cI:
	if bE != 0 {
		goto gY
	}
	ab = k
	ac = iT
	ad = 214
	ae = d
	af = e
	goto b
N:
	Gx = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[7])))
	ud = Fn8614(m, Gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ud
	iH = 0
	e9 = 203
	if ud == iH {
		ab = k
		ac = iH
		ad = e9
		ae = d
		af = e
		goto b
	}
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[2])))
	dp = Fn8708(m, k, GA, 1)
	a = m.M
	if dp == 0 {
		ab = k
		ac = iH
		ad = e9
		ae = d
		af = e
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	GB = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	GC = m.G21
	if GB == GC {
		goto gZ
	}
	fa = -2147483645
	dr = 0
	fb = bR
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = GE
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dp
	GF = *(*int32)(unsafe.Add(a, uint32(b)+260))
	GG = Fn8622(m, GF, fb, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = GG
	Fn8597(m, dr)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ui {
		goto cJ
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = uj
	if uj != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cJ:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	uk = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < uk {
		goto cK
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = ul
	if ul != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
cK:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iO
	um = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if um == iO {
		ab = k
		ac = iO
		ad = e9
		ae = d
		af = e
		goto b
	}
	un = 0
	Fn8697(m, um, un)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b)+268))
	uo = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < uo {
		goto cL
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = up
	if up != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	ab = k
	ac = un
	ad = e9
	ae = d
	af = e
	goto b
cM:
	ab = k
	ac = e0
	ad = 205
	ae = d
	af = Y
	goto b
c:
	dx = de
	dy = Z
	dz = aa
	dA = Y
	dB = B
	goto s
a2:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e5
	Gm = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[7])))
	t2 = Fn8614(m, Gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = t2
	dm = 211
	if t2 == e5 {
		Z = e5
		aa = dm
		goto c
	}
	Go = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[2])))
	dn = Fn8708(m, de, Gp, 1)
	a = m.M
	if dn != 0 {
		goto g0
	}
	Z = e5
	aa = 212
	goto c
a3:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = is
	Gd = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[7])))
	dj = Fn8614(m, Ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dj
	dk = 210
	if dj == is {
		Z = is
		aa = dk
		goto c
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	Gg = m.G21
	if Gf != Gg {
		e2 = -2147483645
		e3 = bR
		goto a4
	}
	it = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	tS = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < tS {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = tS + 1
g1:
	tT = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < tT {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(iu))) = tT + 1
g2:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iu
	iw = 4
	ix = b + 224
	tU = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < tU {
		e2 = iw
		e3 = ix
		goto a4
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = tV
	if tV != 0 {
		e2 = iw
		e3 = ix
		goto a4
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
	e2 = iw
	e3 = ix
a4:
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Gh
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	Gi = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Gj
	Gk = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dl = Fn8622(m, Gk, e3, e2)
	a = m.M
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn8597(m, Gl)
	a = m.M
	tW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = tW
	iy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	tX = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < tX {
		goto cN
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = tY
	if tY != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
cN:
	tZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = tZ
	if dl == tZ {
		Z = tW
		aa = dk
		goto c
	}
	e4 = 0
	Fn8697(m, dl, e4)
	a = m.M
	t0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < t0 {
		Z = e4
		aa = dk
		goto c
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = t1
	if t1 != 0 {
		Z = e4
		aa = dk
		goto c
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	Z = e4
	aa = dk
	goto c
g3:
	FZ = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(FZ)+uint32(_consts[6])))
	if B == tI {
		goto a3
	}
	F0 = m.G5
	if B == F0 {
		goto a2
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	F2 = m.G20
	if F1 != F2 {
		goto g4
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if F3 != 1 {
		goto g5
	}
	dh = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ir = dh & 32
	tJ = int32(uint32(dh)>>2) & 7
	if tJ == 1 {
		goto g6
	}
	if tJ != 2 {
		goto g7
	}
	if ir == 0 {
		goto g8
	}
	if dh&64 != 0 {
		goto g9
	}
	tK = 28
ha:
	F4 = int32(*(*uint16)(unsafe.Add(a, uint32(B+tK))))
	di = F4
O:
	if di == 125 {
		tO = 2
		goto hb
	}
g5:
	tO = 3
hb:
	tR = base.B2i32(2 == tO)
hc:
	if tR == 0 {
		goto a2
	}
	goto a3
eG:
	mk = m.Env.PyErr_Occurred(m)
	a = m.M
	if mk == 0 {
		goto cO
	}
	Ah = m.G15
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)))
	Aj = m.Env.PyErr_GivenExceptionMatches(m, mk, Ai)
	a = m.M
	if Aj != 0 {
		goto hd
	}
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ml
	mm = ml
he:
	dM = mm
	dN = 168
	goto l
cO:
	gy = Fn8632(m, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gy
	if gy != 0 {
		ej = gy
		goto eI
	}
	mm = 0
	goto he
hd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cO
eM:
	ah = m.Env.PyObject_GetIter(m, aw)
	a = m.M
	if ah == 0 {
		dM = cD
		dN = aN
		goto l
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	mI = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < mI {
		goto cP
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = mJ
	if mJ != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
cP:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gM
	Az = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(Az)+112))
	gO = m.T0[gN].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gO
	if gO == gM {
		mL = gM
		goto hf
	}
	mK = m.T0[gN].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mK
	if mK != 0 {
		goto hg
	}
	mL = 1
hf:
	mM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mM {
		goto cQ
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mN
	if mN != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cQ:
	mO = 0
	AA = Fn8700(m)
	a = m.M
	if AA != 0 {
		dM = mO
		dN = aN
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mL
	mP = m.G1
	if gO != 0 {
		goto hh
	}
	mQ = 24961
hi:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mP + mQ
	AB = m.G24
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	AD = m.Env.PyErr_Format(m, AC, mP+48057, b+144)
	a = m.M
	p = j
	l = b
	q = ap
	n = mO
	r = c
	A = aN
	s = d
	t = e
	u = D
	v = ao
	w = 0
	x = C
	y = f
	z = h
	goto a
hj:
	gI = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gI
	mE = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < mE {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = mE + 1
hk:
	gJ = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gJ
	mF = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < mF {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = mF + 1
	goto b6
b5:
	if cE < 3 {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	As = m.G1
	At = m.G24
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	Av = m.Env.PyErr_Format(m, Au, As+94881, b+112)
	a = m.M
	p = j
	l = b
	q = ap
	n = cD
	r = c
	A = aN
	s = d
	t = e
	u = D
	v = ao
	w = 0
	x = C
	y = f
	z = h
	goto a
eL:
	mB = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if mB == 2 {
		goto hj
	}
	cE = mB
	goto b5
hl:
	gH = 0
	if cE < gH {
		dM = gH
		dN = aN
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cE
	mC = m.G1
	if cE != 0 {
		goto hm
	}
	mD = 24961
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mC + mD
	Aw = m.G24
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	Ay = m.Env.PyErr_Format(m, Ax, mC+48057, b+128)
	a = m.M
	p = j
	l = b
	q = ap
	n = gH
	r = c
	A = aN
	s = d
	t = e
	u = D
	v = ao
	w = 0
	x = C
	y = f
	z = h
	goto a
hm:
	mD = 95378
	goto hn
hg:
	mR = 0
	AE = m.T0[gN].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	AF = Fn8701(m, AE)
	a = m.M
	if mR <= AF {
		goto ho
	}
	p = j
	l = b
	q = ap
	n = ah
	r = c
	A = aN
	s = d
	t = e
	u = D
	v = ao
	w = mR
	x = C
	y = f
	z = h
	goto a
hh:
	mQ = 95378
	goto hi
ho:
	mS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mS {
		goto ap
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mT
	if mT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto ap
eQ:
	gP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < mZ {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = mZ + 1
hp:
	m0 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < m0 {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = m0 + 1
hq:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gQ
	gS = 3
	gT = b + 224
	m1 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < m1 {
		en = gS
		eo = gT
		goto ar
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = m2
	if m2 != 0 {
		en = gS
		eo = gT
		goto ar
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
	en = gS
	eo = gT
	goto ar
eR:
	m7 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < m7 {
		goto cR
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = m8
	if m8 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	AL = m.G34
	AM = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[2])))
	if m9 != AL {
		goto hr
	}
	gV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if gV&1 == 0 {
		goto hs
	}
	na = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < na {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = na + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bT
	nf = bT
hu:
	ng = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(ng)+56))
	if gW == 0 {
		goto cS
	}
	AW = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	if AW == 0 {
		goto cS
	}
	AX = m.G5
	cG = m.Env.PySlice_New(m, J, nf, AX)
	a = m.M
	if cG == 0 {
		goto cT
	}
	AY = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	nh = m.T0[AY].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ni {
		goto cU
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = nj
	if nj != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nh
	nk = 172
	if nh != 0 {
		goto hv
	}
	p = j
	l = b
	q = J
	n = cF
	r = c
	A = nk
	s = d
	t = e
	u = D
	v = E
	w = 0
	x = C
	y = f
	z = h
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bi
	if bi == 0 {
		wl = cF
		goto cz
	}
	nf = bi
	goto hu
hw:
	nd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if nb != 0 {
		goto hx
	}
	ne = nd
hy:
	AV = m.Env.PyLong_FromLong(m, ne+1)
	a = m.M
	bi = AV
	goto t
hr:
	AS = m.G33
	if m9 != AS {
		goto hz
	}
	H0 = *(*float64)(unsafe.Add(a, uint32(J)+8))
	AT = m.Env.PyFloat_FromDouble(m, base.F64_add(H0, float64(1)))
	a = m.M
	bi = AT
	goto t
hs:
	nb = gV & 2
	nc = int32(uint32(gV) >> 3)
	if nc == 1 {
		goto hw
	}
	if nc != 2 {
		goto hA
	}
	HB = int64(*(*uint32)(unsafe.Add(a, uint32(J)+16)))
	HC = int64(*(*uint32)(unsafe.Add(a, uint32(J)+12)))
	w8 = HB<<30 | HC
	if nb != 0 {
		goto hB
	}
	w9 = w8
hC:
	AN = m.Env.PyLong_FromLongLong(m, w9+1)
	a = m.M
	bi = AN
	goto t
hA:
	AO = m.G34
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+48))
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	AR = m.T0[AQ].(func(*base.Module, int32, int32) int32)(m, J, bT)
	a = m.M
	bi = AR
	goto t
hB:
	w9 = 0 - w8
	goto hC
hz:
	AU = m.Env.PyNumber_Add(m, J, bT)
	a = m.M
	bi = AU
	goto t
hx:
	ne = 0 - nd
	goto hy
hv:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+268))
	nm = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < nm {
		goto cV
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = nn
	if nn != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	A4 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+264))
	no = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[13])))
	if Q != no {
		goto hD
	}
	aO = Q
	bU = 1
u:
	nx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nx {
		goto cW
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ny
	if ny != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	if bU != 0 {
		V = J
		goto cX
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < nz {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = nz + 1
hE:
	Bi = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	Bj = m.G21
	if Bi == Bj {
		goto hF
	}
	aP = 0
	bj = l6
	eq = av
	er = -2147483646
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aP
	Bk = Fn8622(m, bj, eq, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Bk
	if aP == 0 {
		goto a6
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nE {
		goto a6
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nF
	if nF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a6:
	nG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nG {
		goto cY
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nH
	if nH != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cY:
	nI = 173
	cL = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cL != 0 {
		goto hG
	}
	nJ = 0
	p = j
	l = b
	q = J
	n = nJ
	r = c
	A = nI
	s = d
	t = e
	u = D
	v = E
	w = nJ
	x = C
	y = f
	z = h
	goto a
cT:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nl
	wl = nl
	goto cz
cS:
	AZ = *(*int32)(unsafe.Add(a, uint32(ng)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = AZ
	A0 = m.G1
	A1 = m.G10
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	A3 = m.Env.PyErr_Format(m, A2, A0+58379, b+16)
	a = m.M
	goto cT
hD:
	gY = 0
	np = m.G5
	if Q == np {
		aO = np
		bU = gY
		goto u
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	A6 = m.G20
	if A5 != A6 {
		goto hH
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if A7 != 1 {
		aO = Q
		bU = gY
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gZ = cH & 32
	nq = int32(uint32(cH)>>2) & 7
	if nq == 1 {
		goto hI
	}
	if nq != 2 {
		goto hJ
	}
	if gZ == 0 {
		goto hK
	}
	if cH&64 != 0 {
		goto hL
	}
	nr = 28
hM:
	A8 = int32(*(*uint16)(unsafe.Add(a, uint32(Q+nr))))
	cI = A8
P:
	if cI != 58 {
		aO = Q
		bU = gY
		goto u
	}
	aO = Q
	bU = 1
	goto u
hH:
	nv = 0
	Bg = m.Env.PyObject_RichCompare(m, Q, no, int32(3))
	a = m.M
	nw = Fn8702(m, Bg)
	a = m.M
	if nw < nv {
		wj = nk
		wk = nv
		goto cA
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aO = Bh
	bU = base.B2i32(nw == 0)
	goto u
hJ:
	if gZ == 0 {
		goto hN
	}
	if cH&64 != 0 {
		goto hO
	}
	nt = 28
hP:
	nu = Q + nt
hQ:
	Bf = *(*int32)(unsafe.Add(a, uint32(nu)))
	cI = Bf
	goto P
hK:
	Bc = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	Bd = int32(*(*uint16)(unsafe.Add(a, uint32(Bc))))
	cI = Bd
	goto P
hI:
	if gZ == 0 {
		goto hR
	}
	if cH&64 != 0 {
		goto hS
	}
	ns = 28
hT:
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ns))))
	cI = A9
	goto P
hL:
	nr = 20
	goto hM
hR:
	Ba = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(Ba))))
	cI = Bb
	goto P
hS:
	ns = 20
	goto hT
hN:
	Be = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	nu = Be
	goto hQ
hO:
	nt = 20
	goto hP
cZ:
	oB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < oB {
		goto c0
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = oC
	if oC != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Ch = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	hk = Ch
hU:
	bn = *(*int32)(unsafe.Add(a, uint32(hk)))
	if bn == 0 {
		goto hV
	}
	Ci = m.G5
	if bn != Ci {
		goto hW
	}
hV:
	oD = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	if oD != 0 {
		hk = oD
		goto hU
	}
	hl = 0
	bo = hl
	ai = hl
	W = hl
hX:
	oG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+52))
	oI = *(*int32)(unsafe.Add(a, uint32(oG)+56))
	if oI == 0 {
		goto c1
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+4))
	if oJ == 0 {
		goto c1
	}
	Ck = m.T0[oJ].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	cR = Ck
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cR
	oK = 179
	cS = 0
	if cR == cS {
		S = L
		al = oK
		am = cS
		goto h
	}
	oL = m.Env.PySequence_Contains(m, l7, cR)
	a = m.M
	if oL < 0 {
		S = L
		al = oK
		am = cS
		goto h
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+260))
	oM = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < oM {
		goto c3
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = oN
	if oN != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	if oL != 1 {
		b2 = L
		goto a7
	}
	oO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Co = m.G34
	Cp = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[2])))
	if oO != Co {
		goto hY
	}
	ho = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if ho&1 == 0 {
		goto hZ
	}
	oP = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < oP {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = oP + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bY
	H = bY
h1:
	oU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < oU {
		goto c4
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = oV
	if oV != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
c4:
	oW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+52))
	oZ = *(*int32)(unsafe.Add(a, uint32(oX)+56))
	if oZ == oW {
		goto c5
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+4))
	if o0 == 0 {
		goto c5
	}
	Cz = m.T0[o0].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	cT = Cz
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cT
	o1 = 181
	if cT != 0 {
		goto h2
	}
	S = H
	al = o1
	am = cS
h:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ey == 0 {
		goto a8
	}
	pE = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < pE {
		goto a8
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = pF
	if pF != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
a8:
	pG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = pG
	ez = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ez == pG {
		goto a9
	}
	pH = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < pH {
		goto a9
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = pI
	if pI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
a9:
	pJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = pJ
	eA = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if eA == pJ {
		goto ba
	}
	pK = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < pK {
		goto ba
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = pL
	if pL != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
ba:
	pM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = pM
	if am == pM {
		goto bb
	}
	pN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < pN {
		goto bb
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = pO
	if pO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bb:
	cX = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	CV = m.G29
	if cX == 0 {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(CV)))
	if br != aS {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+88)) = 0
	eC = cX
h4:
	pV = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < pV {
		goto bc
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = pW
	if pW != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bc:
	pX = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	eD = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = bo
	if eD == 0 {
		goto bd
	}
	pY = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < pY {
		goto bd
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = pZ
	if pZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bd:
	if W == 0 {
		goto be
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < p0 {
		goto be
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = p1
	if p1 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
be:
	if ai == 0 {
		T = S
		goto j
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < p2 {
		T = S
		goto j
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = p3
	if p3 != 0 {
		T = S
		goto j
	}
	p4 = S
h5:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	T = p4
j:
	eE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	C6 = *(*int32)(unsafe.Add(a, uint32(eE)+92))
	hz = C6
h6:
	bs = *(*int32)(unsafe.Add(a, uint32(hz)))
	if bs == 0 {
		goto h7
	}
	C7 = m.G5
	if bs != C7 {
		goto h8
	}
h7:
	p5 = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	if p5 != 0 {
		hz = p5
		goto h6
	}
	hA = 0
	b3 = hA
	ax = hA
	ay = hA
h9:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	p8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p8 {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p8 + 1
ia:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l2
	C9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Da = m.G21
	if C9 != Da {
		eF = -2147483646
		eG = av
		goto bf
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p9 = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < p9 {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = p9 + 1
ib:
	qa = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < qa {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = qa + 1
ic:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hD
	hF = 3
	hG = b + 224
	qb = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < qb {
		eF = hF
		eG = hG
		goto bf
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = qc
	if qc != 0 {
		eF = hF
		eG = hG
		goto bf
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
	eF = hF
	eG = hG
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	Db = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Db
	Dc = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Dd = Fn8622(m, Dc, eG, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Dd
	eH = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if eH == 0 {
		goto bg
	}
	qd = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < qd {
		goto bg
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = qe
	if qe != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	qf = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < qf {
		goto c7
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = qg
	if qg != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if az != 0 {
		goto id
	}
	aY = 0
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bl
	if bl != 0 {
		L = bl
		goto cZ
	}
	p = j
	l = b
	q = V
	n = cF
	r = c
	A = 176
	s = d
	t = e
	u = D
	v = E
	w = 0
	x = C
	y = f
	z = h
	goto a
ie:
	oz = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if ox != 0 {
		goto ig
	}
	oA = oz
ih:
	Cg = m.Env.PyLong_FromLong(m, oA+1)
	a = m.M
	bl = Cg
	goto v
ii:
	Cd = m.G33
	if oi != Cd {
		goto ij
	}
	H2 = *(*float64)(unsafe.Add(a, uint32(V)+8))
	Ce = m.Env.PyFloat_FromDouble(m, base.F64_add(H2, float64(1)))
	a = m.M
	bl = Ce
	goto v
ik:
	ox = ha & 2
	oy = int32(uint32(ha) >> 3)
	if oy == 1 {
		goto ie
	}
	if oy != 2 {
		goto il
	}
	HF = int64(*(*uint32)(unsafe.Add(a, uint32(V)+16)))
	HG = int64(*(*uint32)(unsafe.Add(a, uint32(V)+12)))
	xc = HF<<30 | HG
	if ox != 0 {
		goto im
	}
	xd = xc
in:
	B8 = m.Env.PyLong_FromLongLong(m, xd+1)
	a = m.M
	bl = B8
	goto v
io:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hb
	BY = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[7])))
	cQ = Fn8614(m, BZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cQ
	hc = 175
	if cQ == hb {
		aC = K
		aD = hb
		aE = hc
		goto d
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	B1 = m.G21
	if B0 != B1 {
		et = -2147483645
		eu = bR
		goto bh
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < ok {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = ok + 1
ip:
	ol = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < ol {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = ol + 1
iq:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = he
	hg = 4
	hh = b + 224
	om = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < om {
		et = hg
		eu = hh
		goto bh
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = on
	if on != 0 {
		et = hg
		eu = hh
		goto bh
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
	et = hg
	eu = hh
bh:
	B2 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = B2
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	B6 = Fn8622(m, B5, eu, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = B6
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn8597(m, B7)
	a = m.M
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = oo
	hi = *(*int32)(unsafe.Add(a, uint32(b)+268))
	op = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < op {
		goto c8
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = oq
	if oq != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
c8:
	or = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = or
	os = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if os == or {
		aC = K
		aD = oo
		aE = hc
		goto d
	}
	ot = 0
	Fn8697(m, os, ot)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ou = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < ou {
		goto c9
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = ov
	if ov != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
c9:
	ow = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ow
	p = j
	l = b
	q = K
	n = ot
	r = c
	A = hc
	s = d
	t = e
	u = D
	v = E
	w = ow
	x = C
	y = f
	z = h
	goto a
cX:
	oi = *(*int32)(unsafe.Add(a, uint32(V)+4))
	BW = m.G34
	BX = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[2])))
	if oi != BW {
		goto ii
	}
	ha = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if ha&1 == 0 {
		goto ik
	}
	oj = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < oj {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = oj + 1
ir:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bX
	L = bX
	goto cZ
hF:
	cJ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < nA {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = nA + 1
is:
	nB = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < nB {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = nB + 1
it:
	g0 = 3
	g1 = b + 224
	nC = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < nC {
		aP = cK
		bj = cJ
		eq = g1
		er = g0
		goto a5
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = nD
	if nD != 0 {
		aP = cK
		bj = cJ
		eq = g1
		er = g0
		goto a5
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	aP = cK
	bj = cJ
	eq = g1
	er = g0
	goto a5
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cL
	nK = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nK {
		nL = cL
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = nK + 1
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+268))
	nL = Bl
iu:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = nL
	Bm = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[9])))
	Bo = m.Env.PyObject_VectorcallMethod(m, Bn, b+224, int32(-2147483647), g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Bo
	es = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if es == g2 {
		goto bi
	}
	nM = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < nM {
		goto bi
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = nN
	if nN != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	nO = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < nO {
		goto da
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = nP
	if nP != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
da:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cM
	K = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if K == cM {
		wj = nI
		wk = cM
		goto cA
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < nQ {
		goto db
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = nR
	if nR != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
db:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	nS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Bp = m.G34
	Bq = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[2])))
	if nS != Bp {
		goto iv
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if g4&1 == 0 {
		goto iw
	}
	nT = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < nT {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = nT + 1
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bV
	nY = bV
iy:
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(nZ)+56))
	if g5 == 0 {
		goto dc
	}
	BA = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	if BA == 0 {
		goto dc
	}
	BB = m.G5
	cN = m.Env.PySlice_New(m, K, nY, BB)
	a = m.M
	if cN == 0 {
		goto dd
	}
	BC = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	n0 = m.T0[BC].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < n1 {
		goto de
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = n2
	if n2 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n0
	n3 = 174
	if n0 != 0 {
		goto iz
	}
	p = j
	l = b
	q = K
	n = 0
	r = c
	A = n3
	s = d
	t = e
	u = D
	v = E
	w = cM
	x = C
	y = f
	z = h
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bk
	if bk != 0 {
		nY = bk
		goto iy
	}
	p = j
	l = b
	q = K
	n = 0
	r = c
	A = 174
	s = d
	t = e
	u = D
	v = E
	w = cM
	x = C
	y = f
	z = h
	goto a
iA:
	nW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if nU != 0 {
		goto iB
	}
	nX = nW
iC:
	Bz = m.Env.PyLong_FromLong(m, nX+1)
	a = m.M
	bk = Bz
	goto w
iv:
	Bw = m.G33
	if nS != Bw {
		goto iD
	}
	H1 = *(*float64)(unsafe.Add(a, uint32(K)+8))
	Bx = m.Env.PyFloat_FromDouble(m, base.F64_add(H1, float64(1)))
	a = m.M
	bk = Bx
	goto w
iw:
	nU = g4 & 2
	nV = int32(uint32(g4) >> 3)
	if nV == 1 {
		goto iA
	}
	if nV != 2 {
		goto iE
	}
	HD = int64(*(*uint32)(unsafe.Add(a, uint32(K)+16)))
	HE = int64(*(*uint32)(unsafe.Add(a, uint32(K)+12)))
	xa = HD<<30 | HE
	if nU != 0 {
		goto iF
	}
	xb = xa
iG:
	Br = m.Env.PyLong_FromLongLong(m, xb+1)
	a = m.M
	bk = Br
	goto w
iE:
	Bs = m.G34
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+48))
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)))
	Bv = m.T0[Bu].(func(*base.Module, int32, int32) int32)(m, K, bV)
	a = m.M
	bk = Bv
	goto w
iF:
	xb = 0 - xa
	goto iG
iD:
	By = m.Env.PyNumber_Add(m, K, bV)
	a = m.M
	bk = By
	goto w
iB:
	nX = 0 - nW
	goto iC
iz:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	n4 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < n4 {
		goto df
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = n5
	if n5 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	BI = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b)+260))
	n6 = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[13])))
	if R != n6 {
		goto iH
	}
	aQ = R
	bW = 1
x:
	of = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < of {
		goto dg
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = og
	if og != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dg:
	oh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = oh
	if bW == oh {
		goto io
	}
	V = K
	goto cX
dd:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g6
	p = j
	l = b
	q = K
	n = g6
	r = c
	A = 174
	s = d
	t = e
	u = D
	v = E
	w = g6
	x = C
	y = f
	z = h
	goto a
dc:
	BD = *(*int32)(unsafe.Add(a, uint32(nZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = BD
	BE = m.G1
	BF = m.G10
	BG = *(*int32)(unsafe.Add(a, uint32(BF)))
	BH = m.Env.PyErr_Format(m, BG, BE+58379, b+96)
	a = m.M
	goto dd
iH:
	g8 = 0
	n7 = m.G5
	if R == n7 {
		aQ = n7
		bW = g8
		goto x
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	BK = m.G20
	if BJ != BK {
		goto iI
	}
	BL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if BL != 1 {
		aQ = R
		bW = g8
		goto x
	}
	cO = *(*int32)(unsafe.Add(a, uint32(R)+16))
	g9 = cO & 32
	n8 = int32(uint32(cO)>>2) & 7
	if n8 == 1 {
		goto iJ
	}
	if n8 != 2 {
		goto iK
	}
	if g9 == 0 {
		goto iL
	}
	if cO&64 != 0 {
		goto iM
	}
	n9 = 28
iN:
	BM = int32(*(*uint16)(unsafe.Add(a, uint32(R+n9))))
	cP = BM
Q:
	if cP != 58 {
		aQ = R
		bW = g8
		goto x
	}
	aQ = R
	bW = 1
	goto x
iI:
	od = 0
	BU = m.Env.PyObject_RichCompare(m, R, n6, int32(3))
	a = m.M
	oe = Fn8702(m, BU)
	a = m.M
	if od <= oe {
		goto iO
	}
	p = j
	l = b
	q = K
	n = 0
	r = c
	A = n3
	s = d
	t = e
	u = D
	v = E
	w = od
	x = C
	y = f
	z = h
	goto a
iK:
	if g9 == 0 {
		goto iP
	}
	if cO&64 != 0 {
		goto iQ
	}
	ob = 28
iR:
	oc = R + ob
iS:
	BT = *(*int32)(unsafe.Add(a, uint32(oc)))
	cP = BT
	goto Q
iL:
	BQ = *(*int32)(unsafe.Add(a, uint32(R)+28))
	BR = int32(*(*uint16)(unsafe.Add(a, uint32(BQ))))
	cP = BR
	goto Q
iJ:
	if g9 == 0 {
		goto iT
	}
	if cO&64 != 0 {
		goto iU
	}
	oa = 28
iV:
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(R+oa))))
	cP = BN
	goto Q
iM:
	n9 = 20
	goto iN
iT:
	BO = *(*int32)(unsafe.Add(a, uint32(R)+28))
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(BO))))
	cP = BP
	goto Q
iU:
	oa = 20
	goto iV
iP:
	BS = *(*int32)(unsafe.Add(a, uint32(R)+28))
	oc = BS
	goto iS
iQ:
	ob = 20
	goto iR
iO:
	BV = *(*int32)(unsafe.Add(a, uint32(b)+260))
	aQ = BV
	bW = base.B2i32(oe == 0)
	goto x
il:
	B9 = m.G34
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+48))
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	Cc = m.T0[Cb].(func(*base.Module, int32, int32) int32)(m, V, bX)
	a = m.M
	bl = Cc
	goto v
im:
	xd = 0 - xc
	goto in
ij:
	Cf = m.Env.PyNumber_InPlaceAdd(m, V, bX)
	a = m.M
	bl = Cf
	goto v
ig:
	oA = 0 - oz
	goto ih
hW:
	oE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oE {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = oE + 1
iW:
	hm = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < oF {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(hm))) = oF + 1
iX:
	Cj = m.Env.PyException_GetTraceback(m, bn)
	a = m.M
	bo = bn
	ai = Cj
	W = hm
	goto hX
c1:
	if oH == 0 {
		goto iY
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(oH)+12))
	if Cl != 0 {
		Cm = Fn8703(m, c, L)
		a = m.M
		cR = Cm
		goto c2
	}
iY:
	Cn = Fn8704(m, c, L)
	a = m.M
	cR = Cn
	goto c2
a7:
	if W == 0 {
		goto bj
	}
	py = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < py {
		goto bj
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = pz
	if pz != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bj:
	if bo == 0 {
		goto bk
	}
	pA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pA {
		goto bk
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = pB
	if pB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bk:
	if ai == 0 {
		T = b2
		goto j
	}
	pC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pC {
		T = b2
		goto j
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = pD
	if pD != 0 {
		T = b2
		goto j
	}
	p4 = b2
	goto h5
y:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bp
	if bp != 0 {
		H = bp
		goto h1
	}
	S = L
	al = 180
	am = cS
	goto h
iZ:
	oS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if oQ != 0 {
		goto i0
	}
	oT = oS
i1:
	Cy = m.Env.PyLong_FromLong(m, oT+1)
	a = m.M
	bp = Cy
	goto y
hY:
	Cv = m.G33
	if oO != Cv {
		goto i2
	}
	H3 = *(*float64)(unsafe.Add(a, uint32(L)+8))
	Cw = m.Env.PyFloat_FromDouble(m, base.F64_add(H3, float64(1)))
	a = m.M
	bp = Cw
	goto y
hZ:
	oQ = ho & 2
	oR = int32(uint32(ho) >> 3)
	if oR == 1 {
		goto iZ
	}
	if oR != 2 {
		goto i3
	}
	HH = int64(*(*uint32)(unsafe.Add(a, uint32(L)+16)))
	HI = int64(*(*uint32)(unsafe.Add(a, uint32(L)+12)))
	xe = HH<<30 | HI
	if oQ != 0 {
		goto i4
	}
	xf = xe
i5:
	Cq = m.Env.PyLong_FromLongLong(m, xf+1)
	a = m.M
	bp = Cq
	goto y
i3:
	Cr = m.G34
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)+48))
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	Cu = m.T0[Ct].(func(*base.Module, int32, int32) int32)(m, L, bY)
	a = m.M
	bp = Cu
	goto y
i4:
	xf = 0 - xe
	goto i5
i2:
	Cx = m.Env.PyNumber_InPlaceAdd(m, L, bY)
	a = m.M
	bp = Cx
	goto y
i0:
	oT = 0 - oS
	goto i1
c5:
	if oY == 0 {
		goto i6
	}
	CA = *(*int32)(unsafe.Add(a, uint32(oY)+12))
	if CA != 0 {
		CB = Fn8703(m, c, H)
		a = m.M
		cT = CB
		goto c6
	}
i6:
	CC = Fn8704(m, c, H)
	a = m.M
	cT = CC
	goto c6
h2:
	o2 = 0
	o3 = m.Env.PySequence_Contains(m, l7, cT)
	a = m.M
	if !(o2 <= o3) {
		S = H
		al = o1
		am = o2
		goto h
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+260))
	o4 = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < o4 {
		goto dh
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = o5
	if o5 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	if o3 != 1 {
		b2 = H
		goto a7
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < o6 {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = o6 + 1
i7:
	o7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	CD = m.G34
	CE = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[2])))
	if o7 != CD {
		goto i8
	}
	hq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if hq&1 == 0 {
		goto i9
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < o8 {
		b1 = bZ
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = o8 + 1
	b1 = bZ
di:
	CO = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	CP = m.G21
	if CO == CP {
		goto ja
	}
	aR = 0
	bq = l6
	ev = -2147483646
	ew = av
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aR
	CQ = Fn8622(m, bq, ew, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = CQ
	if aR == 0 {
		goto bm
	}
	ph = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ph {
		goto bm
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = pi
	if pi != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bm:
	pj = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pj {
		goto dj
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = pk
	if pk != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dj:
	pl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pl {
		goto dk
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pm
	if pm != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dk:
	pn = 182
	cW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cW != 0 {
		goto jb
	}
	S = H
	al = pn
	am = 0
	goto h
z:
	if b0 != 0 {
		b1 = b0
		goto di
	}
	S = H
	al = 182
	am = l6
	goto h
jc:
	pb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if o9 != 0 {
		goto jd
	}
	pc = pb
je:
	CN = m.Env.PyLong_FromLong(m, pc+1)
	a = m.M
	b0 = CN
	goto z
i8:
	CK = m.G33
	if o7 != CK {
		goto jf
	}
	H4 = *(*float64)(unsafe.Add(a, uint32(H)+8))
	CL = m.Env.PyFloat_FromDouble(m, base.F64_add(H4, float64(1)))
	a = m.M
	b0 = CL
	goto z
i9:
	o9 = hq & 2
	pa = int32(uint32(hq) >> 3)
	if pa == 1 {
		goto jc
	}
	if pa != 2 {
		goto jg
	}
	HJ = int64(*(*uint32)(unsafe.Add(a, uint32(H)+16)))
	HK = int64(*(*uint32)(unsafe.Add(a, uint32(H)+12)))
	xg = HJ<<30 | HK
	if o9 != 0 {
		goto jh
	}
	xh = xg
ji:
	CF = m.Env.PyLong_FromLongLong(m, xh+1)
	a = m.M
	b0 = CF
	goto z
jg:
	CG = m.G34
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+48))
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	CJ = m.T0[CI].(func(*base.Module, int32, int32) int32)(m, H, bZ)
	a = m.M
	b0 = CJ
	goto z
jh:
	xh = 0 - xg
	goto ji
jf:
	CM = m.Env.PyNumber_Add(m, H, bZ)
	a = m.M
	b0 = CM
	goto z
jd:
	pc = 0 - pb
	goto je
ja:
	cU = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	pd = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < pd {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = pd + 1
jj:
	pe = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < pe {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = pe + 1
jk:
	hr = 3
	hs = b + 224
	pf = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < pf {
		aR = cV
		bq = cU
		ev = hr
		ew = hs
		goto bl
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = pg
	if pg != 0 {
		aR = cV
		bq = cU
		ev = hr
		ew = hs
		goto bl
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	aR = cV
	bq = cU
	ev = hr
	ew = hs
	goto bl
jb:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cW
	po = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < po {
		pp = cW
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = po + 1
	CR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	pp = CR
jl:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = pp
	CS = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[9])))
	CU = m.Env.PyObject_VectorcallMethod(m, CT, b+224, int32(-2147483647), ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = CU
	ex = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ex == ht {
		goto bn
	}
	pq = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < pq {
		goto bn
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = pr
	if pr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ps = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < ps {
		goto dl
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = pt
	if pt != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
dl:
	pu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if pv == 0 {
		S = H
		al = pn
		am = pu
		goto h
	}
	pw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pw {
		goto dm
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = px
	if px != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	b2 = pv
	goto a7
h3:
	CW = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	pP = *(*int32)(unsafe.Add(a, uint32(CW)+84))
	if pP&67108864 == 0 {
		goto jm
	}
	CX = Fn8630(m, br, aS)
	a = m.M
	hy = CX
dn:
	if hy == 0 {
		goto K
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	eB = C5
do:
	pU = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+88)) = pU
	if eB == pU {
		goto bc
	}
	eC = eB
	goto h4
jm:
	CY = *(*int32)(unsafe.Add(a, uint32(br)+4))
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)+84))
	if -1 < CZ {
		goto R
	}
	if -1 < pP {
		goto R
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(br)+84))
	if C0&1073741824 == 0 {
		goto R
	}
	C1 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+87)))
	if C1&64 == 0 {
		goto R
	}
	hv = *(*int32)(unsafe.Add(a, uint32(br)+172))
	if hv == 0 {
		goto jn
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	if pQ < 1 {
		goto K
	}
	hw = hv + 16
	pR = pQ
jo:
	C2 = *(*int32)(unsafe.Add(a, uint32(hw)))
	if C2 == aS {
		eB = cX
		goto do
	}
	pS = pR + -1
	if pS == 0 {
		goto K
	}
	hw = hw + 4
	pR = pS
	goto jo
R:
	C4 = m.Env.PyErr_GivenExceptionMatches(m, br, aS)
	a = m.M
	hy = C4
	goto dn
jn:
	hx = br
jp:
	if hx == 0 {
		goto jq
	}
	pT = *(*int32)(unsafe.Add(a, uint32(hx)+128))
	if pT != aS {
		hx = pT
		goto jp
	}
	eB = cX
	goto do
jq:
	C3 = m.G18
	hy = base.B2i32(aS == C3)
	goto dn
h8:
	p6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < p6 {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = p6 + 1
jr:
	hB = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < p7 {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = p7 + 1
js:
	C8 = m.Env.PyException_GetTraceback(m, bs)
	a = m.M
	b3 = bs
	ax = hB
	ay = C8
	goto h9
id:
	qh = *(*int32)(unsafe.Add(a, uint32(az)+4))
	De = m.G31
	if qh == De {
		goto jt
	}
	Df = m.G30
	if qh != Df {
		goto ju
	}
	qi = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if qi != 2 {
		cY = qi
		goto dp
	}
	qj = *(*int32)(unsafe.Add(a, uint32(az)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < qk {
		ql = qj
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(hI))) = qk + 1
	Dg = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ql = Dg
jv:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(ql)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < qm {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = qm + 1
jw:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hJ
dq:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	qs = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < qs {
		goto dr
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = qt
	if qt != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
bo:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if D == 0 {
		goto bp
	}
	qF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < qF {
		goto bp
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = qG
	if qG != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+264))
	qH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qH {
		goto ds
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qI
	if qI != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ds:
	qJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = qJ
	if ax == qJ {
		goto bq
	}
	qK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qK {
		goto bq
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qL
	if qL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bq:
	if b3 == 0 {
		goto br
	}
	qM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < qM {
		goto br
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = qN
	if qN != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
br:
	if ay == 0 {
		goto bs
	}
	qO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qO {
		goto bs
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qP
	if qP != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	qQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qQ {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = qQ + 1
jx:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bt != 0 {
		goto jy
	}
	q4 = 0
jz:
	dx = N
	dy = q4
	dz = 190
	dA = e
	dB = C
	goto s
ju:
	aj = m.Env.PyObject_GetIter(m, az)
	a = m.M
	if aj != 0 {
		goto jA
	}
	ar = 0
	goto g
jB:
	hL = *(*int32)(unsafe.Add(a, uint32(az)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hL
	qq = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < qq {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = qq + 1
jC:
	hM = *(*int32)(unsafe.Add(a, uint32(az)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hM
	qr = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < qr {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(hM))) = qr + 1
	goto dq
dp:
	if cY < 3 {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	Dh = m.G1
	Di = m.G24
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	Dk = m.Env.PyErr_Format(m, Dj, Dh+94881, b+48)
	a = m.M
	ar = 0
	goto g
jt:
	qn = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if qn == 2 {
		goto jB
	}
	cY = qn
	goto dp
jD:
	hK = 0
	if cY < hK {
		ar = hK
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cY
	qo = m.G1
	if cY != 0 {
		goto jE
	}
	qp = 24961
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qo + qp
	Dl = m.G24
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)))
	Dn = m.Env.PyErr_Format(m, Dm, qo+48057, b+64)
	a = m.M
	ar = hK
	goto g
jE:
	qp = 95378
	goto jF
jA:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	qu = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < qu {
		goto dt
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = qv
	if qv != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
dt:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hP
	Do = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(Do)+112))
	hR = m.T0[hQ].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hR
	if hR == hP {
		qx = hP
		goto jG
	}
	qw = m.T0[hQ].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = qw
	if qw != 0 {
		goto jH
	}
	qx = 1
jG:
	qy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < qy {
		goto du
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = qz
	if qz != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
du:
	qA = 0
	Dp = Fn8700(m)
	a = m.M
	if Dp != 0 {
		ar = qA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qx
	qB = m.G1
	if hR != 0 {
		goto jI
	}
	qC = 24961
jJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qB + qC
	Dq = m.G24
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	Ds = m.Env.PyErr_Format(m, Dr, qB+48057, b+80)
	a = m.M
	ar = qA
	goto g
jH:
	Dt = m.T0[hQ].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	Du = Fn8701(m, Dt)
	a = m.M
	if Du < 0 {
		ar = aj
		goto g
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < qD {
		goto bo
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = qE
	if qE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto bo
jI:
	qC = 95378
	goto jJ
jK:
	q5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < q5 {
		goto dv
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = q6
	if q6 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	bu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	DA = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	hZ = DA
jL:
	bv = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if bv == 0 {
		goto jM
	}
	DB = m.G5
	if bv != DB {
		goto jN
	}
jM:
	q7 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	if q7 != 0 {
		hZ = q7
		goto jL
	}
	h0 = 0
	bw = h0
	X = h0
	ak = h0
jO:
	ra = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+52))
	rc = *(*int32)(unsafe.Add(a, uint32(ra)+56))
	if rc == 0 {
		goto dw
	}
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+4))
	if rd == 0 {
		goto dw
	}
	DD = m.T0[rd].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	an = DD
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = an
	if an != 0 {
		goto jP
	}
	eS = 192
	aU = N
	by = C
	ca = 0
dy:
	rW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rW
	eT = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if eT == rW {
		goto bt
	}
	rX = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < rX {
		goto bt
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = rY
	if rY != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bt:
	rZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = rZ
	eU = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if eU == rZ {
		goto bu
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < r0 {
		goto bu
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = r1
	if r1 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bu:
	r2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = r2
	if ca == r2 {
		goto bv
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < r3 {
		goto bv
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = r4
	if r4 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bv:
	c5 = *(*int32)(unsafe.Add(a, uint32(bu)+88))
	D3 = m.G29
	if c5 == 0 {
		goto M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(D3)))
	if bz != aV {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+88)) = 0
	eW = c5
jR:
	sb = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < sb {
		goto bw
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = sc
	if sc != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bw:
	Ee = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[15])))
	sd = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < sd {
		c6 = ib
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = sd + 1
	Ef = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[15])))
	c6 = Eg
jS:
	se = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < se {
		goto dz
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = sf
	if sf != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dz:
	sg = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	eX = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = bw
	if eX == 0 {
		goto bx
	}
	sh = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < sh {
		goto bx
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = si
	if si != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bx:
	if X == 0 {
		goto by
	}
	sj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < sj {
		goto by
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = sk
	if sk != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
by:
	if ak == 0 {
		i = c6
		O = aU
		goto k
	}
	sl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < sl {
		i = c6
		O = aU
		goto k
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = sm
	if sm != 0 {
		i = c6
		O = aU
		goto k
	}
	sn = c6
	so = aU
jT:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	i = sn
	O = so
k:
	sp = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Eh = m.G34
	Ei = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[2])))
	if sp != Eh {
		goto jU
	}
	ic = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if ic&1 == 0 {
		goto jV
	}
	sq = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < sq {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = sq + 1
jW:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cb
	k = cb
jX:
	sv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < sv {
		goto dA
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = sw
	if sw != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	Es = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[6])))
	if i == sx {
		goto aZ
	}
	Et = m.G5
	if i == Et {
		goto jY
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Ev = m.G20
	if Eu != Ev {
		goto jZ
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Ew != 1 {
		goto bz
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	id = c7 & 32
	sy = int32(uint32(c7)>>2) & 7
	if sy == 1 {
		goto j0
	}
	if sy != 2 {
		goto j1
	}
	if id == 0 {
		goto j2
	}
	if c7&64 != 0 {
		goto j3
	}
	sz = 28
j4:
	Ex = int32(*(*uint16)(unsafe.Add(a, uint32(i+sz))))
	c8 = Ex
S:
	if c8 != 125 {
		goto bz
	}
	goto aZ
jy:
	qR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qR {
		goto j5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = qR + 1
j5:
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = E
	qS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < qS {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = qS + 1
j6:
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = aq
	hS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Dv = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	Dw = m.G21
	if Dv == Dw {
		goto j7
	}
	eI = -2147483647
	eJ = av
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bt
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Dx
	Dy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Dz = Fn8622(m, Dy, eJ, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Dz
	eK = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if eK == 0 {
		goto bB
	}
	qX = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < qX {
		goto bB
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = qY
	if qY != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	qZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qZ {
		goto dB
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = q0
	if q0 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
dB:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+260))
	q1 = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < q1 {
		goto dC
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = q2
	if q2 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
dC:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = q3
	eL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if eL != 0 {
		goto jK
	}
	q4 = q3
	goto jz
j7:
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	qT = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < qT {
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = qT + 1
j8:
	qU = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < qU {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = qU + 1
j9:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hU
	hW = 2
	hX = b + 224
	qV = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < qV {
		eI = hW
		eJ = hX
		goto bA
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = qW
	if qW != 0 {
		eI = hW
		eJ = hX
		goto bA
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
	eI = hW
	eJ = hX
	goto bA
jN:
	q8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < q8 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = q8 + 1
ka:
	h1 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	q9 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < q9 {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(h1))) = q9 + 1
kb:
	DC = m.Env.PyException_GetTraceback(m, bv)
	a = m.M
	bw = bv
	X = h1
	ak = DC
	goto jO
dw:
	if rb == 0 {
		goto kc
	}
	DE = *(*int32)(unsafe.Add(a, uint32(rb)+12))
	if DE != 0 {
		DF = Fn8703(m, c, N)
		a = m.M
		an = DF
		goto dx
	}
kc:
	DG = Fn8704(m, c, N)
	a = m.M
	an = DG
	goto dx
jP:
	re = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < re {
		goto dD
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = rf
	if rf != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
dD:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eM
	rg = m.Env.PySequence_Contains(m, l7, an)
	a = m.M
	if eM <= rg {
		goto kd
	}
	b8 = 193
	b9 = eM
dE:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if eR == 0 {
		c3 = b8
		c4 = b9
		goto T
	}
	rU = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < rU {
		c3 = b8
		c4 = b9
		goto T
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = rV
	if rV != 0 {
		c3 = b8
		c4 = b9
		goto T
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
	c3 = b8
	c4 = b9
T:
	eS = c3
	aU = N
	by = an
	ca = c4
	goto dy
kd:
	if rg == 1 {
		goto ke
	}
	c1 = an
	c2 = N
kf:
	if X == 0 {
		goto bC
	}
	rO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < rO {
		goto bC
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = rP
	if rP != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bC:
	if bw == 0 {
		goto bD
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rQ {
		goto bD
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = rR
	if rR != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bD:
	if ak == 0 {
		i = c1
		O = c2
		goto k
	}
	rS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < rS {
		i = c1
		O = c2
		goto k
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = rT
	if rT != 0 {
		i = c1
		O = c2
		goto k
	}
	sn = c1
	so = c2
	goto jT
ke:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	rh = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < rh {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = rh + 1
kg:
	ri = *(*int32)(unsafe.Add(a, uint32(N)+4))
	DH = m.G34
	DI = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[2])))
	if ri != DH {
		goto kh
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if h2&1 == 0 {
		goto ki
	}
	rj = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < rj {
		b6 = b4
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = rj + 1
	b6 = b4
dF:
	DS = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	DT = m.G21
	if DS != DT {
		bx = l6
		eN = av
		eO = -2147483646
		goto bE
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h3
	cZ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	ro = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < ro {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = ro + 1
kj:
	rp = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < rp {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = rp + 1
kk:
	h4 = 3
	h5 = b + 224
	rq = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < rq {
		bx = cZ
		eN = h5
		eO = h4
		goto bE
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = rr
	if rr != 0 {
		bx = cZ
		eN = h5
		eO = h4
		goto bE
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	bx = cZ
	eN = h5
	eO = h4
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	DU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = DU
	aT = Fn8622(m, bx, eN, eO)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if eP == 0 {
		goto bF
	}
	rs = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < rs {
		goto bF
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = rt
	if rt != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	ru = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ru {
		goto dG
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rv
	if rv != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
dG:
	rw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < rw {
		goto dH
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = rx
	if rx != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dH:
	if aT != 0 {
		goto kl
	}
	b8 = 194
	b9 = eM
	goto dE
A:
	if b5 != 0 {
		b6 = b5
		goto dF
	}
	b8 = 194
	b9 = l6
	goto dE
km:
	rm = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if rk != 0 {
		goto kn
	}
	rn = rm
ko:
	DR = m.Env.PyLong_FromLong(m, rn+1)
	a = m.M
	b5 = DR
	goto A
kh:
	DO = m.G33
	if ri != DO {
		goto kp
	}
	H5 = *(*float64)(unsafe.Add(a, uint32(N)+8))
	DP = m.Env.PyFloat_FromDouble(m, base.F64_add(H5, float64(1)))
	a = m.M
	b5 = DP
	goto A
ki:
	rk = h2 & 2
	rl = int32(uint32(h2) >> 3)
	if rl == 1 {
		goto km
	}
	if rl != 2 {
		goto kq
	}
	HL = int64(*(*uint32)(unsafe.Add(a, uint32(N)+16)))
	HM = int64(*(*uint32)(unsafe.Add(a, uint32(N)+12)))
	xi = HL<<30 | HM
	if rk != 0 {
		goto kr
	}
	xj = xi
ks:
	DJ = m.Env.PyLong_FromLongLong(m, xj+1)
	a = m.M
	b5 = DJ
	goto A
kq:
	DK = m.G34
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+48))
	DM = *(*int32)(unsafe.Add(a, uint32(DL)))
	DN = m.T0[DM].(func(*base.Module, int32, int32) int32)(m, N, b4)
	a = m.M
	b5 = DN
	goto A
kr:
	xj = 0 - xi
	goto ks
kp:
	DQ = m.Env.PyNumber_Add(m, N, b4)
	a = m.M
	b5 = DQ
	goto A
kn:
	rn = 0 - rm
	goto ko
kl:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aT
	ry = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ry {
		rz = aT
		goto kt
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ry + 1
	DV = *(*int32)(unsafe.Add(a, uint32(b)+260))
	rz = DV
kt:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = h6
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = rz
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[9])))
	DY = m.Env.PyObject_VectorcallMethod(m, DX, b+224, int32(-2147483647), h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = DY
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if eQ == h6 {
		goto bG
	}
	rA = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < rA {
		goto bG
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = rB
	if rB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	rC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < rC {
		goto dI
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = rD
	if rD != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
dI:
	rE = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if b7 == 0 {
		c3 = 194
		c4 = rE
		goto T
	}
	rF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < rF {
		goto dJ
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = rG
	if rG != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
dJ:
	rH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rH
	rI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+52))
	rK = *(*int32)(unsafe.Add(a, uint32(rI)+56))
	if rK == rH {
		goto dK
	}
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	if rL == 0 {
		goto dK
	}
	DZ = m.T0[rL].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	c0 = DZ
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c0
	if c0 != 0 {
		goto ku
	}
	eS = 195
	aU = b7
	by = an
	ca = rE
	goto dy
dK:
	if rJ == 0 {
		goto kv
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(rJ)+12))
	if D0 != 0 {
		D1 = Fn8703(m, c, b7)
		a = m.M
		c0 = D1
		goto dL
	}
kv:
	D2 = Fn8704(m, c, b7)
	a = m.M
	c0 = D2
	goto dL
ku:
	rM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rM {
		goto dM
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rN
	if rN != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	c1 = c0
	c2 = b7
	goto kf
jQ:
	D4 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	r5 = *(*int32)(unsafe.Add(a, uint32(D4)+84))
	if r5&67108864 == 0 {
		goto kw
	}
	D5 = Fn8630(m, bz, aV)
	a = m.M
	ia = D5
dN:
	if ia == 0 {
		goto M
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(bu)+88))
	eV = Ed
dO:
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+88)) = sa
	if eV == sa {
		goto bw
	}
	eW = eV
	goto jR
kw:
	D6 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)+84))
	if -1 < D7 {
		goto U
	}
	if -1 < r5 {
		goto U
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(bz)+84))
	if D8&1073741824 == 0 {
		goto U
	}
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+87)))
	if D9&64 == 0 {
		goto U
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bz)+172))
	if h7 == 0 {
		goto kx
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	if r6 < 1 {
		goto M
	}
	h8 = h7 + 16
	r7 = r6
ky:
	Ea = *(*int32)(unsafe.Add(a, uint32(h8)))
	if Ea == aV {
		eV = c5
		goto dO
	}
	r8 = r7 + -1
	if r8 == 0 {
		goto M
	}
	h8 = h8 + 4
	r7 = r8
	goto ky
U:
	Ec = m.Env.PyErr_GivenExceptionMatches(m, bz, aV)
	a = m.M
	ia = Ec
	goto dN
kx:
	h9 = bz
kz:
	if h9 == 0 {
		goto kA
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(h9)+128))
	if r9 != aV {
		h9 = r9
		goto kz
	}
	eV = c5
	goto dO
kA:
	Eb = m.G18
	ia = base.B2i32(aV == Eb)
	goto dN
B:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bA
	if bA != 0 {
		k = bA
		goto jX
	}
	ab = O
	ac = 0
	ad = 198
	ae = d
	af = e
	goto b
kB:
	st = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if sr != 0 {
		goto kC
	}
	su = st
kD:
	Er = m.Env.PyLong_FromLong(m, su+1)
	a = m.M
	bA = Er
	goto B
jU:
	Eo = m.G33
	if sp != Eo {
		goto kE
	}
	H6 = *(*float64)(unsafe.Add(a, uint32(O)+8))
	Ep = m.Env.PyFloat_FromDouble(m, base.F64_add(H6, float64(1)))
	a = m.M
	bA = Ep
	goto B
jV:
	sr = ic & 2
	ss = int32(uint32(ic) >> 3)
	if ss == 1 {
		goto kB
	}
	if ss != 2 {
		goto kF
	}
	HN = int64(*(*uint32)(unsafe.Add(a, uint32(O)+16)))
	HO = int64(*(*uint32)(unsafe.Add(a, uint32(O)+12)))
	xk = HN<<30 | HO
	if sr != 0 {
		goto kG
	}
	xl = xk
kH:
	Ej = m.Env.PyLong_FromLongLong(m, xl+1)
	a = m.M
	bA = Ej
	goto B
kF:
	Ek = m.G34
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+48))
	Em = *(*int32)(unsafe.Add(a, uint32(El)))
	En = m.T0[Em].(func(*base.Module, int32, int32) int32)(m, O, cb)
	a = m.M
	bA = En
	goto B
kG:
	xl = 0 - xk
	goto kH
kE:
	Eq = m.Env.PyNumber_InPlaceAdd(m, O, cb)
	a = m.M
	bA = Eq
	goto B
kC:
	su = 0 - st
	goto kD
V:
	sN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	EW = m.G34
	EX = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[2])))
	if sN != EW {
		goto kI
	}
	ig = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ig&1 == 0 {
		goto kJ
	}
	EY = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	Y = EY
C:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Y
	if Y != 0 {
		goto kK
	}
	ab = k
	ac = 0
	ad = 204
	ae = d
	af = e
	goto b
jY:
	ET = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[16])))
	EV = m.G5
	if EU != EV {
		goto N
	}
	goto V
bz:
	EG = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[16])))
	if i == sF {
		goto V
	}
	EH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	EI = m.G20
	if EH != EI {
		goto kL
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if EJ != 1 {
		goto N
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ie = c9 & 32
	sG = int32(uint32(c9)>>2) & 7
	if sG == 1 {
		goto kM
	}
	if sG != 2 {
		goto kN
	}
	if ie == 0 {
		goto kO
	}
	if c9&64 != 0 {
		goto kP
	}
	sH = 28
kQ:
	EK = int32(*(*uint16)(unsafe.Add(a, uint32(i+sH))))
	da = EK
W:
	if da != 44 {
		goto N
	}
	goto V
jZ:
	sD = 0
	EF = m.Env.PyObject_RichCompare(m, i, sx, int32(2))
	a = m.M
	sE = Fn8702(m, EF)
	a = m.M
	if sD <= sE {
		goto kR
	}
	ab = k
	ac = sD
	ad = 200
	ae = d
	af = e
	goto b
j1:
	if id == 0 {
		goto kS
	}
	if c7&64 != 0 {
		goto kT
	}
	sB = 28
kU:
	sC = i + sB
kV:
	EE = *(*int32)(unsafe.Add(a, uint32(sC)))
	c8 = EE
	goto S
j2:
	EB = *(*int32)(unsafe.Add(a, uint32(i)+28))
	EC = int32(*(*uint16)(unsafe.Add(a, uint32(EB))))
	c8 = EC
	goto S
j0:
	if id == 0 {
		goto kW
	}
	if c7&64 != 0 {
		goto kX
	}
	sA = 28
kY:
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(i+sA))))
	c8 = Ey
	goto S
j3:
	sz = 20
	goto j4
kW:
	Ez = *(*int32)(unsafe.Add(a, uint32(i)+28))
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(Ez))))
	c8 = EA
	goto S
kX:
	sA = 20
	goto kY
kS:
	ED = *(*int32)(unsafe.Add(a, uint32(i)+28))
	sC = ED
	goto kV
kT:
	sB = 20
	goto kU
kR:
	if sE != 0 {
		goto aZ
	}
	goto bz
kL:
	sL = 0
	ES = m.Env.PyObject_RichCompare(m, i, sF, int32(3))
	a = m.M
	sM = Fn8702(m, ES)
	a = m.M
	if sL <= sM {
		goto kZ
	}
	ab = k
	ac = sL
	ad = 202
	ae = d
	af = e
	goto b
kN:
	if ie == 0 {
		goto k0
	}
	if c9&64 != 0 {
		goto k1
	}
	sJ = 28
k2:
	sK = i + sJ
k3:
	ER = *(*int32)(unsafe.Add(a, uint32(sK)))
	da = ER
	goto W
kO:
	EO = *(*int32)(unsafe.Add(a, uint32(i)+28))
	EP = int32(*(*uint16)(unsafe.Add(a, uint32(EO))))
	da = EP
	goto W
kM:
	if ie == 0 {
		goto k4
	}
	if c9&64 != 0 {
		goto k5
	}
	sI = 28
k6:
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(i+sI))))
	da = EL
	goto W
kP:
	sH = 20
	goto kQ
k4:
	EM = *(*int32)(unsafe.Add(a, uint32(i)+28))
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(EM))))
	da = EN
	goto W
k5:
	sI = 20
	goto k6
k0:
	EQ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	sK = EQ
	goto k3
k1:
	sJ = 20
	goto k2
kZ:
	if sM == 0 {
		goto V
	}
	goto N
k7:
	sR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if sP != 0 {
		goto k8
	}
	sS = sR
k9:
	E7 = m.Env.PyLong_FromLong(m, sS+-1)
	a = m.M
	Y = E7
	goto C
kI:
	E4 = m.G33
	if sN != E4 {
		goto la
	}
	H7 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	E5 = m.Env.PyFloat_FromDouble(m, base.F64_add(H7, float64(-1)))
	a = m.M
	Y = E5
	goto C
kJ:
	sP = ig & 2
	sQ = int32(uint32(ig) >> 3)
	if sQ == 1 {
		goto k7
	}
	if sQ != 2 {
		goto lb
	}
	HP = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	HQ = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	xm = HP<<30 | HQ
	if sP != 0 {
		goto lc
	}
	xn = xm
ld:
	EZ = m.Env.PyLong_FromLongLong(m, xn+-1)
	a = m.M
	Y = EZ
	goto C
lb:
	E0 = m.G34
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)+48))
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+4))
	E3 = m.T0[E2].(func(*base.Module, int32, int32) int32)(m, k, sO)
	a = m.M
	Y = E3
	goto C
lc:
	xn = 0 - xm
	goto ld
la:
	E6 = m.Env.PyNumber_Subtract(m, k, sO)
	a = m.M
	Y = E6
	goto C
k8:
	sS = 0 - sR
	goto k9
kK:
	if e == 0 {
		goto bH
	}
	sT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < sT {
		goto bH
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sU
	if sU != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	sV = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < sV {
		goto le
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = sV + 1
le:
	E8 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	E9 = m.G21
	if E8 == E9 {
		goto lf
	}
	aW = 0
	bB = l6
	eY = av
	eZ = -2147483646
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = Fn8622(m, bB, eY, eZ)
	a = m.M
	if aW == 0 {
		goto bJ
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < s0 {
		goto bJ
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = s1
	if s1 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bJ:
	s2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < s2 {
		goto dP
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = s3
	if s3 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dP:
	e0 = 0
	if aX == e0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aX
	s4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < s4 {
		s5 = aX
		goto lg
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = s4 + 1
	Fa = *(*int32)(unsafe.Add(a, uint32(b)+260))
	s5 = Fa
lg:
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = s5
	Fb = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[9])))
	Fd = m.Env.PyObject_VectorcallMethod(m, Fc, b+224, int32(-2147483647), ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Fd
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if e1 == ij {
		goto bK
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < s6 {
		goto bK
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = s7
	if s7 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	s8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < s8 {
		goto dQ
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = s9
	if s9 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dQ:
	F = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if F == 0 {
		goto cM
	}
	ta = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ta {
		goto dR
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = tb
	if tb != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	tc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fe = m.G34
	Ff = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[2])))
	if tc != Fe {
		goto lh
	}
	ik = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ik&1 == 0 {
		goto li
	}
	td = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < td {
		goto lj
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = td + 1
lj:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cc
	ti = cc
lk:
	tj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	il = *(*int32)(unsafe.Add(a, uint32(tj)+56))
	if il == 0 {
		goto dS
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(il)+4))
	if Fp == 0 {
		goto dS
	}
	tk = 206
	Fq = m.G5
	dd = m.Env.PySlice_New(m, F, ti, Fq)
	a = m.M
	if dd == 0 {
		io = tk
		goto bL
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(il)+4))
	B = m.T0[Fr].(func(*base.Module, int32, int32) int32)(m, c, dd)
	a = m.M
	tl = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < tl {
		goto dT
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = tm
	if tm != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
dT:
	if B == 0 {
		io = tk
		goto bL
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+268))
	tn = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < tn {
		goto dU
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = to
	if to != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	tp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < tp {
		goto dV
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = tq
	if tq != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
dV:
	tr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fs = m.G34
	Ft = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[2])))
	if tr != Fs {
		goto ll
	}
	in = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if in&1 == 0 {
		goto lm
	}
	ts = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ts {
		de = cd
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ts + 1
	de = cd
dW:
	tx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < tx {
		goto dX
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ty
	if ty != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
dX:
	tz = 0
	FI = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[3])))
	if B == tA {
		iq = tz
		goto dY
	}
	FJ = m.G5
	if B == FJ {
		goto ln
	}
	FK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	FL = m.G20
	if FK != FL {
		goto lo
	}
	FM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if FM != 1 {
		goto dZ
	}
	df = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ip = df & 32
	tB = int32(uint32(df)>>2) & 7
	if tB == 1 {
		goto lp
	}
	if tB != 2 {
		goto lq
	}
	if ip == 0 {
		goto lr
	}
	if df&64 != 0 {
		goto ls
	}
	tC = 28
lt:
	FN = int32(*(*uint16)(unsafe.Add(a, uint32(B+tC))))
	dg = FN
X:
	if dg != 34 {
		goto dZ
	}
	iq = tz
dY:
	if iq == 0 {
		ao = E
		e = Y
		C = B
		ap = de
		D = aq
		goto eF
	}
dZ:
	goto g3
lf:
	db = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	sW = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < sW {
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = sW + 1
lu:
	sX = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < sX {
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = sX + 1
lv:
	ih = 3
	ii = b + 224
	sY = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < sY {
		aW = dc
		bB = db
		eY = ii
		eZ = ih
		goto bI
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = sZ
	if sZ != 0 {
		aW = dc
		bB = db
		eY = ii
		eZ = ih
		goto bI
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	aW = dc
	bB = db
	eY = ii
	eZ = ih
	goto bI
bL:
	ab = F
	ac = e0
	ad = io
	ae = d
	af = Y
	goto b
d0:
	io = 206
	goto bL
D:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bC
	if bC == 0 {
		goto d0
	}
	ti = bC
	goto lk
lw:
	tg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if te != 0 {
		goto lx
	}
	th = tg
ly:
	Fo = m.Env.PyLong_FromLong(m, th+1)
	a = m.M
	bC = Fo
	goto D
lh:
	Fl = m.G33
	if tc != Fl {
		goto lz
	}
	H8 = *(*float64)(unsafe.Add(a, uint32(F)+8))
	Fm = m.Env.PyFloat_FromDouble(m, base.F64_add(H8, float64(1)))
	a = m.M
	bC = Fm
	goto D
li:
	te = ik & 2
	tf = int32(uint32(ik) >> 3)
	if tf == 1 {
		goto lw
	}
	if tf != 2 {
		goto lA
	}
	HR = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	HS = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	xo = HR<<30 | HS
	if te != 0 {
		goto lB
	}
	xp = xo
lC:
	Fg = m.Env.PyLong_FromLongLong(m, xp+1)
	a = m.M
	bC = Fg
	goto D
lA:
	Fh = m.G34
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+48))
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	Fk = m.T0[Fj].(func(*base.Module, int32, int32) int32)(m, F, cc)
	a = m.M
	bC = Fk
	goto D
lB:
	xp = 0 - xo
	goto lC
lz:
	Fn = m.Env.PyNumber_Add(m, F, cc)
	a = m.M
	bC = Fn
	goto D
lx:
	th = 0 - tg
	goto ly
E:
	if ce != 0 {
		de = ce
		goto dW
	}
	dx = F
	dy = e0
	dz = 207
	dA = Y
	dB = B
	goto s
lD:
	tv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if tt != 0 {
		goto lE
	}
	tw = tv
lF:
	FH = m.Env.PyLong_FromLong(m, tw+1)
	a = m.M
	ce = FH
	goto E
ll:
	FE = m.G33
	if tr != FE {
		goto lG
	}
	H9 = *(*float64)(unsafe.Add(a, uint32(F)+8))
	FF = m.Env.PyFloat_FromDouble(m, base.F64_add(H9, float64(1)))
	a = m.M
	ce = FF
	goto E
lm:
	tt = in & 2
	tu = int32(uint32(in) >> 3)
	if tu == 1 {
		goto lD
	}
	if tu != 2 {
		goto lH
	}
	HT = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	HU = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	xq = HT<<30 | HU
	if tt != 0 {
		goto lI
	}
	xr = xq
lJ:
	Fz = m.Env.PyLong_FromLongLong(m, xr+1)
	a = m.M
	ce = Fz
	goto E
dS:
	Fu = *(*int32)(unsafe.Add(a, uint32(tj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Fu
	Fv = m.G1
	Fw = m.G10
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)))
	Fy = m.Env.PyErr_Format(m, Fx, Fv+58379, b+32)
	a = m.M
	goto d0
lH:
	FA = m.G34
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+48))
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	FD = m.T0[FC].(func(*base.Module, int32, int32) int32)(m, F, cd)
	a = m.M
	ce = FD
	goto E
lI:
	xr = 0 - xq
	goto lJ
lG:
	FG = m.Env.PyNumber_InPlaceAdd(m, F, cd)
	a = m.M
	ce = FG
	goto E
lE:
	tw = 0 - tv
	goto lF
ln:
	FW = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[6])))
	FY = m.G5
	if FX == FY {
		goto a3
	}
	goto a2
lo:
	tG = 0
	FV = m.Env.PyObject_RichCompare(m, B, tA, int32(3))
	a = m.M
	tH = Fn8702(m, FV)
	a = m.M
	if tG <= tH {
		iq = tH
		goto dY
	}
	Z = tG
	aa = 208
	goto c
lq:
	if ip == 0 {
		goto lK
	}
	if df&64 != 0 {
		goto lL
	}
	tE = 28
lM:
	tF = B + tE
lN:
	FU = *(*int32)(unsafe.Add(a, uint32(tF)))
	dg = FU
	goto X
lr:
	FR = *(*int32)(unsafe.Add(a, uint32(B)+28))
	FS = int32(*(*uint16)(unsafe.Add(a, uint32(FR))))
	dg = FS
	goto X
lp:
	if ip == 0 {
		goto lO
	}
	if df&64 != 0 {
		goto lP
	}
	tD = 28
lQ:
	FO = int32(*(*uint8)(unsafe.Add(a, uint32(B+tD))))
	dg = FO
	goto X
ls:
	tC = 20
	goto lt
lO:
	FP = *(*int32)(unsafe.Add(a, uint32(B)+28))
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(FP))))
	dg = FQ
	goto X
lP:
	tD = 20
	goto lQ
lK:
	FT = *(*int32)(unsafe.Add(a, uint32(B)+28))
	tF = FT
	goto lN
lL:
	tE = 20
	goto lM
g4:
	tP = 0
	Gc = m.Env.PyObject_RichCompare(m, B, tI, int32(2))
	a = m.M
	tQ = Fn8702(m, Gc)
	a = m.M
	if tP <= tQ {
		tR = tQ
		goto hc
	}
	Z = tP
	aa = 209
	goto c
g7:
	if ir == 0 {
		goto lR
	}
	if dh&64 != 0 {
		goto lS
	}
	tM = 28
lT:
	tN = B + tM
lU:
	Gb = *(*int32)(unsafe.Add(a, uint32(tN)))
	di = Gb
	goto O
g8:
	F8 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	F9 = int32(*(*uint16)(unsafe.Add(a, uint32(F8))))
	di = F9
	goto O
g6:
	if ir == 0 {
		goto lV
	}
	if dh&64 != 0 {
		goto lW
	}
	tL = 28
lX:
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(B+tL))))
	di = F5
	goto O
g9:
	tK = 20
	goto ha
lV:
	F6 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(F6))))
	di = F7
	goto O
lW:
	tL = 20
	goto lX
lR:
	Ga = *(*int32)(unsafe.Add(a, uint32(B)+28))
	tN = Ga
	goto lU
lS:
	tM = 20
	goto lT
g0:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Gq = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	Gr = m.G21
	if Gq != Gr {
		e6 = -2147483645
		e7 = bR
		goto bM
	}
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(iz)+8))
	t3 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < t3 {
		goto lY
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = t3 + 1
lY:
	t4 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < t4 {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = t4 + 1
lZ:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iB
	iD = 4
	iE = b + 224
	t5 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < t5 {
		e6 = iD
		e7 = iE
		goto bM
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = t6
	if t6 != 0 {
		e6 = iD
		e7 = iE
		goto bM
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
	e6 = iD
	e7 = iE
bM:
	Gs = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Gs
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	Gt = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Gu
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dn
	Gv = *(*int32)(unsafe.Add(a, uint32(b)+268))
	do = Fn8622(m, Gv, e7, e6)
	a = m.M
	Gw = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn8597(m, Gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	t7 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < t7 {
		goto d1
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = t8
	if t8 != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
d1:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+268))
	t9 = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < t9 {
		goto d2
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = ua
	if ua != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
d2:
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iG
	if do == iG {
		Z = iG
		aa = dm
		goto c
	}
	e8 = 0
	Fn8697(m, do, e8)
	a = m.M
	ub = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ub {
		Z = e8
		aa = dm
		goto c
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = uc
	if uc != 0 {
		Z = e8
		aa = dm
		goto c
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	Z = e8
	aa = dm
	goto c
gZ:
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	ue = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ue {
		goto l0
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = ue + 1
l0:
	uf = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < uf {
		goto l1
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = uf + 1
l1:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iJ
	iL = 4
	iM = b + 224
	ug = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < ug {
		fa = iL
		dr = dq
		fb = iM
		goto a1
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = uh
	if uh != 0 {
		fa = iL
		dr = dq
		fb = iM
		goto a1
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
	fa = iL
	dr = dq
	fb = iM
	goto a1
d3:
	bJ = j
	d1 = b
	a2 = k
	d2 = uQ
	a3 = uR
	a4 = e
	a5 = aq
	a6 = E
	a7 = uS
	a8 = i
	a9 = f
	ba = h
	goto F
d4:
	dO = j
	dP = b
	dQ = k
	dR = c
	dS = uN
	dT = uO
	dU = e
	dV = aq
	dW = E
	dX = uP
	dY = i
	dZ = f
	d0 = h
	goto bQ
gV:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iU
	GM = m.G9
	bF = Fn8622(m, GM, b+228, -2147483647)
	a = m.M
	if bF != 0 {
		goto l2
	}
	ab = k
	ac = iU
	ad = 216
	ae = d
	af = e
	goto b
gX:
	iQ = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iQ
	ds = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ur = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < ur {
		goto l3
	}
	*(*int32)(unsafe.Add(a, uint32(iQ))) = ur + 1
l3:
	us = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < us {
		goto l4
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = us + 1
l4:
	iR = 2
	iS = b + 224
	ut = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ut {
		fc = iR
		bD = ds
		fd = iS
		goto a0
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = uu
	if uu != 0 {
		fc = iR
		bD = ds
		fd = iS
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	fc = iR
	bD = ds
	fd = iS
	goto a0
gY:
	dt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dt == 0 {
		p = j
		l = b
		q = k
		n = iT
		r = c
		A = 215
		s = d
		t = e
		u = aq
		v = E
		w = bE
		x = i
		y = f
		z = h
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ux {
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ux + 1
l5:
	*(*int32)(unsafe.Add(a, uint32(dt)+16)) = bE
	uy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < uy {
		goto l6
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = uy + 1
l6:
	*(*int32)(unsafe.Add(a, uint32(dt)+20)) = k
	if c != 0 {
		uN = dt
		uO = d
		uP = bE
		goto d4
	}
	uQ = dt
	uR = d
	uS = bE
	goto d3
l2:
	uz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < uz {
		goto d5
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = uA
	if uA != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d5:
	GN = m.G5
	if l3 != GN {
		goto l7
	}
	aA = bF
bN:
	dw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dw != 0 {
		goto l8
	}
	ab = k
	ac = iU
	ad = 219
	ae = aA
	af = e
	goto b
l7:
	uB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < uB {
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = uB + 1
l9:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l3
	GO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	GP = m.G21
	if GO == GP {
		goto ma
	}
	fe = -2147483647
	dv = 0
	ff = av
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dv
	GQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	fg = Fn8622(m, GQ, ff, fe)
	a = m.M
	Fn8597(m, dv)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	uG = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < uG {
		goto d6
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = uH
	if uH != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
d6:
	uI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = uI
	if fg != 0 {
		goto mb
	}
	p = j
	l = b
	q = k
	n = 0
	r = c
	A = 218
	s = bF
	t = e
	u = aq
	v = E
	w = uI
	x = i
	y = f
	z = h
	goto a
ma:
	iV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	du = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	uC = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < uC {
		goto mc
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = uC + 1
mc:
	uD = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < uD {
		goto md
	}
	*(*int32)(unsafe.Add(a, uint32(iV))) = uD + 1
md:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iV
	iX = 2
	iY = b + 224
	uE = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < uE {
		fe = iX
		dv = du
		ff = iY
		goto bO
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = uF
	if uF != 0 {
		fe = iX
		dv = du
		ff = iY
		goto bO
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	fe = iX
	dv = du
	ff = iY
	goto bO
mb:
	uJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < uJ {
		aA = fg
		goto bN
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = uK
	if uK != 0 {
		aA = fg
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	aA = fg
	goto bN
l8:
	uL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < uL {
		goto me
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = uL + 1
me:
	*(*int32)(unsafe.Add(a, uint32(dw)+16)) = aA
	uM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < uM {
		goto mf
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = uM + 1
mf:
	*(*int32)(unsafe.Add(a, uint32(dw)+20)) = k
	i0 = 0
	if c == i0 {
		uQ = dw
		uR = aA
		uS = i0
		goto d3
	}
	uN = dw
	uO = aA
	uP = i0
	goto d4
aY:
	dx = aU
	dy = i1
	dz = eS
	dA = e
	dB = by
	goto s
gM:
	GU = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	GV = *(*int32)(unsafe.Add(a, uint32(GU)+84))
	if -1 < GV {
		goto Y
	}
	if -1 < vc {
		goto Y
	}
	GW = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if GW&1073741824 == 0 {
		goto Y
	}
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+87)))
	if GX&64 == 0 {
		goto Y
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bG)+172))
	if i2 == 0 {
		goto mg
	}
	vd = *(*int32)(unsafe.Add(a, uint32(i2)+8))
	if vd < 1 {
		a1 = fl
		goto L
	}
	i3 = i2 + 16
	ve = vd
mh:
	GY = *(*int32)(unsafe.Add(a, uint32(i3)))
	if GY == aZ {
		goto aK
	}
	vf = ve + -1
	if vf == 0 {
		a1 = fl
		goto L
	}
	i3 = i3 + 4
	ve = vf
	goto mh
Y:
	G2 = m.Env.PyErr_GivenExceptionMatches(m, bG, aZ)
	a = m.M
	i5 = G2
	goto cB
mg:
	i4 = bG
mi:
	if i4 == 0 {
		goto mj
	}
	vg = *(*int32)(unsafe.Add(a, uint32(i4)+128))
	if vg != aZ {
		i4 = vg
		goto mi
	}
	goto aK
mj:
	GZ = m.G18
	i5 = base.B2i32(aZ == GZ)
	goto cB
gO:
	vl = m.Env.PyErr_Occurred(m)
	a = m.M
	if vl == 0 {
		goto d7
	}
	G7 = m.G15
	G8 = *(*int32)(unsafe.Add(a, uint32(G7)))
	Ha = m.Env.PyErr_GivenExceptionMatches(m, vl, G8)
	a = m.M
	if Ha != 0 {
		goto mk
	}
	at = 0
	goto i
d7:
	vm = Fn8632(m, i7)
	a = m.M
	if vm != 0 {
		as = vm
		goto cC
	}
	at = 0
	goto i
mk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d7
gP:
	Hc = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[17])))
	vq = *(*int32)(unsafe.Add(a, uint32(vn)+72))
	if vq == 0 {
		goto ml
	}
	Hd = m.T0[vq].(func(*base.Module, int32, int32) int32)(m, a0, vp)
	a = m.M
	i8 = Hd
mm:
	if i8 == 0 {
		at = as
		goto i
	}
	cf = i8
	goto cD
ml:
	He = m.Env.PyObject_GetAttr(m, a0, vp)
	a = m.M
	i8 = He
	goto mm
gQ:
	i9 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(as)+12))
	vr = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < vr {
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = vr + 1
mn:
	vs = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < vs {
		goto mo
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = vs + 1
mo:
	vt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < vt {
		goto d8
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = vu
	if vu != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
d8:
	dD = i9
	vv = 4
	vw = b + 224
	cg = ja
	goto gR
gT:
	jb = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < vM {
		goto mp
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = vM + 1
mp:
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if dH != 0 {
		goto mq
	}
	jc = 0
d9:
	dI = jb
	vP = aB
	dJ = jc
	goto gU
mq:
	vN = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < vN {
		jc = dH
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = vN + 1
	jc = dH
	goto d9
eg:
	ws = 95378
	goto eh
}
func Fn9300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, E, b, F, l, n, p, G, H, d, h, I, J, K, i, q int32
	var c, L, N, r, j, O, P, Q, s, t, u, e, R, v, w, x int32
	var y, z, f, k, A, B, C, g int32
	var S int64
	var D float64
	_, _ = K, Q
	o = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	F = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 75010
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+94797, b)
	a = m.M
a:
	C = m.G1
	Fn9196(m, C+74943, 413, C+1755)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		g = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		g = f
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = f
	goto b
h:
	Fn9181(m, y)
	a = m.M
	z = m.G1
	Fn9196(m, z+74943, 415, z+1755)
	a = m.M
	f = 0
	goto g
i:
	y = 0
	goto h
c:
	D = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(D, float64(-1)) != 0 {
		goto m
	}
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		y = e
		goto h
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	x = m.Env.PyFloat_FromDouble(m, D)
	a = m.M
	if x != 0 {
		f = x
		goto g
	}
	goto i
n:
	u = m.Env.PyNumber_Long(m, c)
	a = m.M
	if u == 0 {
		goto i
	}
	e = u
	goto c
o:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = m.G34
	if L != N {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	e = c
	goto c
e:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = i
	goto d
f:
	G = m.G1
	H = Fn9236(m, l3, l1+l2<<2, b+64, b+76, l2, l, G+75010)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < 0 {
		goto o
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 75010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+94797, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
}
func Fn9955(m *base.Module, l0 int32) int32 {
	a := m.M
	var CY, c, CZ, j6, C0, C1, C2, j7, j8, gb, gc, j9, ka, kb, kc, kd int32
	var ke, hP, C3, C4, C5, C6, hQ, kf, hR, kg, C7, kh, hS, C8, hT, C9 int32
	var ki, hU, kj, kk, hV, kl, km, hW, aC, dQ, kn, ko, hX, Da, Db, c5 int32
	var gd, bX, Dc, Dd, kp, kq, De, kr, ks, hY, dR, Df, Dg, hZ, ge, h0 int32
	var h1, gf, gg, h2, h3, h4, gh, Dh, Di, kt, ku, gi, Dj, gj, kv, kw int32
	var Dk, kx, ky, h5, gk, kz, kA, kB, h6, h7, kC, kD, kE, kF, kG, h8 int32
	var kH, Dl, Dm, Dn, kI, Do, h9, ia, Dp, Dq, kJ, kK, Dr, kL, dS, kM int32
	var kN, kO, kP, Ds, Dt, kQ, Du, Dv, Dw, Dx, ib, Dy, Dz, DA, DB, ic int32
	var DC, DD, kR, DE, DF, DG, DH, DI, DJ, DK, kS, DL, c6, DM, bY, kT int32
	var DN, kU, c7, kV, DO, DP, DQ, kW, kX, kY, kZ, k0, DR, DS, bZ, k1 int32
	var DT, k2, c8, k3, DU, DV, DW, k4, k5, k6, k7, k8, DX, DY, b0, k9 int32
	var DZ, la, c9, lb, D0, D1, D2, lc, ld, le, lf, lg, D3, D4, b1, lh int32
	var D5, li, da, lj, D6, D7, D8, lk, ll, lm, ln, lo, D9, Ea, b2, lp int32
	var Eb, lq, db, lr, Ec, Ed, Ee, ls, lt, lu, lv, id, Ef, Eg, Eh, a7 int32
	var lw, lx, gl, ly, dc, lz, Ei, Ej, Ek, lA, lB, dd, lC, El, Em, En int32
	var lD, lE, lF, lG, lH, Eo, Ep, b3, lI, Eq, lJ, de, lK, Er, Es, Et int32
	var lL, lM, lN, lO, lP, Eu, Ev, b4, lQ, Ew, lR, df, lS, Ex, Ey, Ez int32
	var lT, lU, lV, lW, lX, EA, EB, b5, lY, EC, lZ, dg, l1, ED, EE, EF int32
	var l2, l3, l4, l5, l6, EG, EH, b6, l7, EI, l8, dh, l9, EJ, EK, EL int32
	var ma, mb, mc, md, me, EM, EN, b7, mf, EO, mg, di, mh, EP, EQ, ER int32
	var mi, mj, mk, ml, mm, ES, ET, b8, mn, EU, mo, dj, mp, EV, EW, EX int32
	var mq, mr, ms, mt, mu, EY, EZ, b9, mv, E0, mw, dk, mx, E1, E2, E3 int32
	var my, mz, mA, mB, mC, E4, E5, ca, mD, E6, mE, dl, mF, E7, E8, E9 int32
	var mG, mH, mI, mJ, mK, Fa, a8, mL, mM, gm, mN, dm, mO, Fb, Fc, Fd int32
	var mP, mQ, dn, mR, Fe, Ff, Fg, mS, mT, mU, mV, Fh, Fi, do, Fj, Fk int32
	var dT, cb, dp, mW, mX, mY, mZ, gn, m0, Fl, Fm, Fn, m1, m2, Fo, Fp int32
	var dq, ie, aa, m3, m4, m5, t, cc, m6, m7, v, m8, gp, ig, m9, Fq int32
	var Fr, b, cd, na, Fs, Ft, nb, nc, nd, Fu, Fv, ne, nf, ng, Fw, Fx int32
	var nh, ni, Fy, Fz, nj, nk, nl, FA, FB, nm, nn, FC, FD, no, np, nq int32
	var FE, FF, nr, ns, FG, FH, nt, nu, nv, FI, FJ, nw, nx, FK, FL, ny int32
	var nz, nA, FM, FN, nB, nC, FO, FP, nD, nE, nF, FQ, FR, nG, nH, FS int32
	var FT, nI, nJ, nK, FU, FV, nL, nM, FW, FX, nN, nO, nP, FY, FZ, nQ int32
	var nR, F0, F1, nS, nT, nU, F2, F3, nV, nW, F4, F5, nX, nY, nZ, F6 int32
	var F7, n0, n1, F8, F9, n2, n3, n4, Ga, Gb, n5, n6, Gc, Gd, n7, n8 int32
	var n9, Ge, Gf, oa, ob, Gg, Gh, oc, od, oe, Gi, Gj, of, og, Gk, Gl int32
	var oh, oi, oj, Gm, Gn, ok, ol, Go, Gp, om, on, oo, Gq, Gr, op, oq int32
	var Gs, Gt, or, os, ot, Gu, Gv, ou, ov, Gw, Gx, ow, ox, oy, Gy, Gz int32
	var oz, oA, GA, GB, oB, oC, oD, GC, GD, oE, oF, GE, GF, oG, oH, oI int32
	var GG, GH, oJ, oK, GI, GJ, oL, oM, oN, GK, GL, oO, oP, GM, GN, oQ int32
	var oR, oS, GO, GP, oT, oU, GQ, GR, oV, oW, oX, GS, GT, oY, oZ, GU int32
	var GV, o0, o1, o2, GW, GX, o3, o4, GY, GZ, o5, o6, o7, G2, G4, o8 int32
	var o9, Ha, Hb, pa, pb, pc, Hc, Hd, pd, ih, He, Hf, ce, Hg, pe, Hh int32
	var Hi, Hj, dr, pf, pg, ph, pi, pj, pk, pl, pm, gq, Hk, pn, Hl, Hm int32
	var x, Hn, Ho, po, pp, pq, Hp, Hq, pr, ii, w, ps, Q, Hr, Hs, Ht int32
	var Hu, pt, Hv, Hw, Hx, Hy, pu, Hz, HA, HB, HC, pv, HD, HE, HF, HG int32
	var pw, HH, HI, HJ, HK, px, HL, HM, HN, HO, py, HP, HQ, HR, HS, pz int32
	var HT, HU, HV, HW, ij, HX, HY, HZ, H0, D, pA, pB, H1, H2, H3, pC int32
	var pD, H4, H5, H6, pE, pF, H7, H8, H9, pG, pH, Ia, Ib, Ic, pI, pJ int32
	var Id, Ie, If, pK, pL, Ig, Ih, Ii, pM, pN, Ij, Ik, Il, pO, pP, Im int32
	var In, Io, pQ, pR, Ip, Iq, Ir, pS, pT, Is, It, Iu, dU, Iv, pU, Iw int32
	var Ix, Iy, a9, Iz, pV, pW, pX, pY, pZ, p0, IA, IB, IC, p1, ID, IE int32
	var p2, p3, p4, p5, p6, IF, IG, IH, cf, II, p7, p8, IJ, IK, IL, p9 int32
	var qa, qb, qc, IM, IN, ds, ab, qd, qe, qf, E, dt, qg, qh, qi, F int32
	var ik, qj, IO, IP, u, qk, IQ, IR, ql, qm, il, J, im, aN, qn, qo int32
	var IS, IT, IU, qp, qq, IV, IW, IX, qr, qs, IY, IZ, I0, qt, qu, I1 int32
	var I2, I3, qv, qw, I4, I5, I6, in, dV, I7, I8, I9, Ja, aT, Jb, Jc int32
	var Jd, io, qx, dW, Je, Jf, Jg, qy, Jh, Ji, qz, qA, qB, qC, dX, Jj int32
	var Jk, cg, dY, ac, gr, qD, Jl, Jm, Jn, Jo, qE, Jp, Jq, Jr, Js, qF int32
	var Jt, Ju, Jv, Jw, qG, Jx, Jy, Jz, JA, qH, JB, JC, JD, JE, qI, JF int32
	var JG, JH, JI, qJ, JJ, JK, JL, JM, qK, JN, JO, JP, JQ, ip, JR, JS int32
	var JT, JU, R, qL, qM, JV, JW, JX, qN, qO, JY, JZ, J0, qP, qQ, J1 int32
	var J2, J3, qR, qS, J4, J5, J6, qT, qU, J7, J8, J9, qV, qW, Ka, Kb int32
	var Kc, qX, qY, Kd, Ke, Kf, qZ, q0, Kg, Kh, Ki, q1, q2, Kj, Kk, Kl int32
	var q3, q4, Km, Kn, Ko, q5, q6, Kp, Kq, Kr, iq, dZ, Ks, Kt, Ku, Kv int32
	var bB, Kw, q7, q8, q9, ra, rb, rc, ch, rd, re, rf, rg, Kx, Ky, Kz int32
	var rh, KA, KB, ri, rj, rk, ir, d0, KC, KD, ci, ba, rl, rm, KE, KF int32
	var KG, rn, ro, KH, KI, KJ, rp, rq, KK, KL, KM, is, d1, KN, KO, KP int32
	var KQ, cj, KR, d2, ck, rr, rs, rt, ru, KS, KT, KU, rv, KV, KW, rw int32
	var rx, ry, it, cl, KX, KY, bo, S, rz, rA, KZ, K0, K1, K2, rB, K3 int32
	var K4, K5, K6, rC, K7, K8, K9, La, rD, Lb, Lc, Ld, Le, rE, Lf, Lg int32
	var Lh, Li, rF, Lj, Lk, Ll, Lm, rG, Ln, Lo, Lp, Lq, rH, Lr, Ls, Lt int32
	var Lu, iu, Lv, Lw, Lx, Ly, L, iv, rI, rJ, Lz, LA, LB, rK, rL, LC int32
	var LD, LE, rM, rN, LF, LG, LH, rO, rP, LI, LJ, LK, rQ, rR, LL, LM int32
	var LN, rS, rT, LO, LP, LQ, rU, rV, LR, LS, LT, rW, rX, LU, LV, LW int32
	var rY, rZ, LX, LY, LZ, r0, r1, L0, L3, L5, r2, r3, L7, Ma, Mb, r4 int32
	var r5, Mc, Md, Me, iw, d3, Mf, Mg, Mh, Mi, bp, Mj, Mk, ix, r6, r7 int32
	var r8, r9, sa, sb, sc, cm, sd, se, sf, sg, Ml, Mm, Mn, sh, Mo, Mp int32
	var si, sj, sk, sl, d4, Mq, Mr, cn, iy, aO, sm, Ms, Mt, Mu, Mv, sn int32
	var Mw, Mx, My, Mz, iz, MA, MB, MC, MD, aD, so, sp, ME, MF, MG, sq int32
	var sr, MH, MI, MJ, ss, st, MK, ML, MM, su, sv, MN, MO, MP, sw, sx int32
	var MQ, MR, MS, iA, d5, MT, MU, MV, MW, bC, MX, sy, sz, sA, sB, sC int32
	var sD, co, sE, sF, sG, sH, MY, MZ, M0, sI, M1, M2, sJ, sK, sL, M3 int32
	var M4, bD, M5, sM, sN, sO, M6, M7, M8, sP, sQ, sR, sS, sT, sU, sV int32
	var sW, M9, Na, du, sX, ad, sY, sZ, s0, s1, y, s2, s3, s4, A, gs int32
	var iB, s5, Nb, Nc, s, gt, s6, Nd, Ne, iC, s7, s8, gu, Nf, Ng, cp int32
	var iD, ae, s9, ta, Nh, Ni, Nj, Nk, tb, Nl, Nm, Nn, No, tc, Np, Nq int32
	var Nr, Ns, td, Nt, Nu, Nv, Nw, te, Nx, Ny, Nz, NA, tf, NB, NC, ND int32
	var NE, tg, NF, NG, NH, NI, th, NJ, NK, NL, NM, iE, NN, NO, NP, NQ int32
	var T, ti, tj, NR, NS, NT, tk, tl, NU, NV, NW, tm, tn, NX, NY, NZ int32
	var to, tp, N0, N1, N2, tq, tr, N3, N4, N5, ts, tt, N6, N7, N8, tu int32
	var tv, N9, Oa, Ob, tw, tx, Oc, Od, Oe, ty, tz, Of, Og, Oh, tA, tB int32
	var Oi, Oj, Ok, tC, tD, Ol, Om, On, iF, d6, Oo, Op, Oq, Or, bE, Os int32
	var tE, tF, tG, tH, tI, tJ, cq, tK, tL, tM, tN, Ot, Ou, Ov, tO, Ow int32
	var Ox, tP, tQ, tR, tS, d7, Oy, Oz, cr, tT, bb, tU, tV, OA, OB, OC int32
	var tW, tX, OD, OE, OF, tY, tZ, OG, OH, OI, iG, d8, OJ, OK, OL, OM int32
	var cs, ON, d9, ct, t0, t1, t2, t3, OO, OP, OQ, t4, OR, OS, t5, t6 int32
	var t7, aE, C, t8, OT, OU, OV, OW, t9, OX, OY, OZ, O0, ua, O1, O2 int32
	var O3, O4, ub, O5, O6, O7, O8, uc, O9, Pa, Pb, Pc, ud, Pd, Pe, Pf int32
	var Pg, ue, Ph, Pi, Pj, Pk, uf, Pl, Pm, Pn, Po, iH, Pp, Pq, Pr, Ps int32
	var N, ug, uh, Pt, Pu, Pv, ui, uj, Pw, Px, Py, uk, ul, Pz, PA, PB int32
	var um, un, PC, PD, PE, uo, up, PF, PG, PH, uq, ur, PI, PJ, PK, us int32
	var ut, PL, PM, PN, uu, uv, PO, PP, PQ, uw, ux, PR, PS, PT, uy, uz int32
	var PU, PV, PW, uA, uB, PX, PY, PZ, uC, uD, P0, P1, P2, iI, ea, P3 int32
	var P4, P5, P6, aU, P7, P8, iJ, uE, uF, uG, uH, uI, uJ, uK, P9, Qa int32
	var Qb, uL, Qc, Qd, uM, uN, uO, uP, gv, aP, uQ, Qe, Qf, Qg, Qh, uR int32
	var Qi, Qj, Qk, Ql, iK, Qm, Qn, Qo, Qp, aF, uS, uT, Qq, Qr, Qs, uU int32
	var uV, Qt, Qu, Qv, uW, uX, Qw, Qx, Qy, uY, uZ, Qz, QA, QB, u0, u1 int32
	var QC, QD, QE, iL, eb, QF, QG, QH, QI, bc, QJ, u2, u3, u4, u5, u6 int32
	var u7, QK, QL, QM, u8, QN, QO, u9, dv, va, vb, QP, QQ, cu, QR, vc int32
	var QS, QT, QU, vd, ve, vf, vg, vh, vi, vj, vk, QV, QW, dw, vl, vm int32
	var af, ec, vn, vo, vp, z, cv, vq, vr, B, iM, vs, vt, vu, QX, f int32
	var dx, vv, QY, QZ, vw, vx, cw, av, vy, vz, Q0, Q1, Q2, vA, vB, Q3 int32
	var Q4, Q5, vC, vD, Q6, Q7, Q8, vE, vF, Q9, Ra, Rb, iN, ed, Rc, Rd int32
	var Re, Rf, bd, Rg, Rh, iO, vG, ee, Ri, Rj, Rk, vH, Rl, Rm, vI, vJ int32
	var ef, vK, vL, gw, bF, vM, vN, Rn, Ro, Rp, iP, eg, Rq, Rr, Rs, Rt int32
	var cx, Ru, eh, vO, Rv, Rw, cy, vP, vQ, Rx, Ry, Rz, vR, RA, RB, vS int32
	var vT, ei, vU, vV, iQ, dy, RC, RD, bG, X, vW, RE, RF, RG, RH, vX int32
	var RI, RJ, RK, RL, vY, RM, RN, RO, RP, vZ, RQ, RR, RS, RT, v0, RU int32
	var RV, RW, RX, v1, RY, RZ, R0, R1, v2, R2, R3, R4, R5, v3, R6, R7 int32
	var R8, R9, iR, Sa, Sb, Sc, Sd, U, v4, Se, Sf, Sg, v5, Sh, Si, Sj int32
	var v6, Sk, Sl, Sm, v7, Sn, So, Sp, v8, Sq, Sr, Ss, v9, St, Su, Sv int32
	var wa, Sw, Sx, Sy, wb, Sz, SA, SB, wc, SC, SD, SE, wd, SF, SG, SH int32
	var we, SI, SJ, SK, ej, SL, wf, SM, SN, SO, bH, SP, wg, wh, wi, wj int32
	var wk, wl, cz, wm, wn, wo, wp, SQ, SR, SS, wq, ST, SU, wr, ws, ek int32
	var wt, wu, iS, gx, SV, SW, dz, be, iT, wv, ww, SX, SY, SZ, wx, wy int32
	var S0, S1, S2, wz, wA, S3, S4, S5, iU, el, S6, S7, S8, S9, cA, Ta int32
	var em, cB, wB, wC, wD, wE, Tb, Tc, Td, wF, Te, Tf, wG, wH, en, wI int32
	var wJ, gy, Y, wK, Tg, Th, Ti, Tj, wL, Tk, Tl, Tm, Tn, wM, To, Tp int32
	var Tq, Tr, wN, Ts, Tt, Tu, Tv, wO, Tw, Tx, Ty, Tz, wP, TA, TB, TC int32
	var TD, wQ, TE, TF, TG, TH, wR, TI, TJ, TK, TL, iV, TM, TN, TO, TP int32
	var H, wS, wT, TQ, TR, TS, wU, wV, TT, TU, TV, wW, wX, TW, TX, TY int32
	var wY, wZ, TZ, T0, T1, w0, w1, T2, T3, T4, w2, w3, T5, T6, T7, w4 int32
	var w5, T8, T9, Ua, w6, w7, Ub, Uc, Ud, w8, w9, Ue, Uf, Ug, xa, xb int32
	var Uh, Ui, Uj, xc, xd, Uk, Ul, Um, xe, xf, Un, Uo, Up, iW, eo, Uq int32
	var Ur, Us, Ut, aV, Uu, Uv, iX, xg, xh, xi, xj, xk, xl, xm, Uw, Ux int32
	var Uy, xn, Uz, UA, xo, xp, ep, xq, xr, iY, aW, xs, UB, UC, UD, UE int32
	var xt, UF, UG, UH, UI, iZ, UJ, UK, UL, UM, aG, xu, xv, UN, UO, UP int32
	var xw, xx, UQ, UR, US, xy, xz, UT, UU, UV, xA, xB, UW, UX, UY, xC int32
	var xD, UZ, U0, U1, i0, eq, U2, U3, U4, U5, bf, U6, xE, xF, xG, xH int32
	var xI, xJ, U7, U8, U9, xK, Va, Vb, xL, xM, er, xN, xO, Vc, Vd, cC int32
	var Ve, xP, xQ, Vf, Vg, Vh, es, xR, xS, xT, xU, xV, xW, xX, xY, Vi int32
	var Vj, dA, ag, gz, xZ, x0, x1, gA, G, gB, x2, x3, i1, O, i2, x4 int32
	var Vk, Vl, I, x5, Vm, Vn, x6, x7, Vo, Vp, aH, V, gC, cD, x8, Vq int32
	var Vr, Vs, x9, Vt, Vu, Vv, ya, Vw, Vx, Vy, yb, Vz, VA, VB, yc, VC int32
	var VD, VE, yd, VF, VG, VH, et, VI, ye, VJ, VK, VL, bI, VM, VN, i3 int32
	var yf, eu, cE, yg, yh, yi, yj, VO, VP, VQ, yk, VR, VS, yl, ym, yn int32
	var yo, VT, VU, cF, VV, yp, yq, VW, VX, VY, yr, ys, yt, yu, yv, yw int32
	var yx, yy, VZ, V0, dB, yz, ah, yA, yB, yC, K, yD, yE, Z, gD, i4 int32
	var yF, V1, V2, P, yG, V3, V4, yH, yI, bq, W, yJ, yK, V5, V6, V7 int32
	var yL, yM, V8, V9, Wa, yN, yO, Wb, Wc, Wd, yP, yQ, We, Wf, Wg, yR int32
	var yS, Wh, Wi, Wj, yT, yU, Wk, Wl, Wm, i5, ev, Wn, Wo, Wp, Wq, bg int32
	var Wr, Ws, i6, yV, ew, Wt, Wu, Wv, yW, Ww, Wx, yX, yY, ex, yZ, y0 int32
	var y1, Wy, Wz, cG, WA, y2, y3, WB, WC, WD, ey, y4, y5, y6, y7, y8 int32
	var y9, za, zb, WE, WF, dC, ai, zc, zd, ze, aI, zf, zg, ez, bh, zh int32
	var zi, zj, WG, aQ, gE, zk, WH, WI, zl, zm, aJ, zn, zo, WJ, WK, WL int32
	var zp, zq, WM, WN, WO, zr, zs, WP, WQ, WR, zt, zu, WS, WT, WU, zv int32
	var zw, WV, WW, WX, zx, zy, WY, WZ, W0, i7, eA, W1, W2, W3, W4, bi int32
	var W5, W6, i8, zz, eB, W7, W8, W9, zA, Xa, Xb, zB, zC, eC, zD, zE int32
	var Xc, Xd, cH, zF, zG, dD, Xe, zH, zI, Xf, Xg, Xh, zJ, zK, zL, zM int32
	var zN, zO, zP, zQ, zR, Xi, Xj, eD, dE, zS, zT, zU, zV, Xk, Xl, Xm int32
	var zW, zX, zY, Xn, Xo, Xp, Xq, zZ, Xr, Xs, eE, dF, z0, z1, z2, z3 int32
	var Xt, Xu, Xv, z4, z5, br, z6, z7, z8, Xw, Xx, Xy, i9, eF, Xz, XA int32
	var XB, XC, bJ, XD, eG, z9, Aa, XE, XF, XG, Ab, Ac, bj, Ad, XH, XI int32
	var XJ, Ae, XK, XL, XM, Af, XN, XO, XP, eH, XQ, Ag, XR, XS, XT, bK int32
	var XU, eI, Ah, Ai, XV, XW, XX, Aj, Ak, aX, Al, ja, Am, XY, XZ, X0 int32
	var An, Ao, X1, X2, X3, jb, eJ, X4, X5, X6, X7, bL, X8, eK, Ap, Aq int32
	var X9, Ya, Yb, Ar, As, aK, At, Yc, Yd, Ye, Au, Yf, Yg, Yh, Av, Yi int32
	var Yj, Yk, Aw, Yl, Ym, Yn, Ax, Yo, Yp, Yq, Ay, Yr, Ys, Yt, eL, Yu int32
	var Az, Yv, Yw, Yx, bs, Yy, Yz, jc, AA, eM, AB, AC, YA, YB, YC, AD int32
	var AE, dG, AF, AG, YD, YE, YF, AH, AI, eN, eO, jd, je, jf, gF, AJ int32
	var AK, AL, eP, jg, jh, ji, gG, eQ, eR, eS, AM, cI, jj, jk, jl, eT int32
	var AN, eU, jm, jn, jo, jp, jq, jr, js, bM, bN, bO, bP, bQ, bR, eV int32
	var dH, jt, gH, gI, AO, AP, AQ, AR, AS, AT, gJ, gK, ju, cJ, jv, bk int32
	var gL, jw, jx, jy, jz, jA, gM, AU, AV, AW, AX, AY, gN, bl, jB, jC int32
	var AZ, A0, A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, dI, Bd int32
	var Be, jD, dJ, gO, gP, aL, gQ, aw, ax, ay, az, aA, aB, Bf, gR, gS int32
	var gT, gU, gV, eW, eX, eY, eZ, e0, e1, Bg, gW, gX, gY, gZ, g0, g1 int32
	var g2, Bh, g3, Bi, Bj, g4, aR, bm, Bk, Bl, Bm, Bn, Bo, Bp, Bq, dK int32
	var Br, g5, Bs, Bt, aM, Bu, bt, jE, g6, g7, aS, bn, Bv, Bw, Bx, By int32
	var e2, e3, Bz, jF, jG, jH, jI, jJ, jK, jL, jM, jN, dL, BA, BB, BC int32
	var BD, jO, jP, jQ, BE, BF, BG, BH, BI, BJ, BK, BL, BM, BN, BO, BP int32
	var BQ, BR, BS, BT, BU, BV, e4, e5, e6, e7, e8, e9, fa, fb, fc, BW int32
	var g8, g9, ha, hb, BX, bu, bv, bw, bx, by, bz, hc, BY, BZ, B0, B1 int32
	var B2, B3, B4, B5, hd, bS, bT, bU, bV, bW, he, jR, B6, aY, aZ, a0 int32
	var a1, hf, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, dM, dN, dO int32
	var dP, hg, B7, B8, B9, Ca, fo, hh, hi, hj, hk, hl, hm, hn, ho, hp int32
	var Cb, aj, ak, al, am, a2, a3, a4, a5, a6, an, ao, ap, aq, ar, as int32
	var Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, Ck, at, au, jS, jT, jU, Cl, Cm, Cn, Co, Cp, Cq, Cr, jV, jW int32
	var jX, jY, jZ, j0, j1, Cs, fy, fz, fA, fB, fC, fD, fE, fF, fG, Ct int32
	var g, h, i, j, k, l, n, o, p, q, r, Cu, Cv, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, Cw, Cx, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, cK, cL, cM, cN, cO, cP, cQ, cR, cS, Cy, Cz, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, hA, hB, hC, hD, hE, hF, hG, hH, CA, CB, fY int32
	var fZ, f0, f1, f2, f3, f4, cT, cU, cV, cW, cX, cY, cZ, CC, CD, f5 int32
	var f6, f7, f8, f9, ga, hI, hJ, hK, hL, hM, hN, CE, CF, c0, c1, c2 int32
	var c3, c4, CG, CH, CI, CJ, CK, CL, CM, CN, CO, YG, YH, YI, j2, j3 int32
	var CP, CQ, CR, CS, bA, d, e, YJ, CT, YK, YL, j4, CU, hO, YM, CV int32
	var CW, YN, YO, YP, YQ, YR, YS, CX, j5 int32
	var YT int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = C7, Hg, Iz, II, Jb, Jc, Kw, KR, Mj, MX, M5, Os, ON, P7, QJ, QR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Rg, Ru, SP, Ta, Uu, U6, Ve, VM, VV, Wr, WA, W5, Xe, XD, XU, X8
	_ = Yy
	CY = m.G0
	c = CY - 256
	m.G0 = c
	CZ = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[19])))
	if j6 == 0 {
		goto dM
	}
	if j6 != l0 {
		goto dN
	}
	j5 = 0
aJ:
	m.G0 = c + 256
	return j5
dM:
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j7 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j7 + 1
dO:
	j8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[19]))) = l0
	gb = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[20]))) = gb
	gc = 0
	if gb == gc {
		bA = gc
		goto s
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < j9 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = j9 + 1
dP:
	ka = m.G1
	kb = m.Env.PyImport_AddModuleRef(m, ka+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[21]))) = kb
	if kb == 0 {
		bA = gc
		goto s
	}
	kc = m.G1
	kd = m.Env.PyImport_AddModuleRef(m, kc+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[22]))) = kd
	if kd == 0 {
		bA = gc
		goto s
	}
	ke = 0
	hP = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[19])))
	C4 = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[21])))
	C5 = m.Env.PyObject_SetAttrString(m, C3, hP+76223, C4)
	a = m.M
	if C5 < ke {
		bA = ke
		goto s
	}
	C6 = m.G7
	hQ = *(*int32)(unsafe.Add(a, uint32(C6)))
	if hQ&-65536 == 51314688 {
		goto dQ
	}
	kf = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(hQ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(hQ)>>(uint(kf)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	hR = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hR + 46559
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hR + 49329
	kg = c + 48
	C7 = m.Env.PyOS_snprintf(m, kg, int32(200), hR+66380, c+kf)
	a = m.M
	kh = 1
	hS = 0
	C8 = m.Env.PyErr_WarnEx(m, hS, kg, kh)
	a = m.M
	if C8 < hS {
		d = hS
		e = kh
		goto a
	}
dQ:
	hT = 0
	C9 = m.G1
	ki = m.Env.PyTuple_New(m, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[23]))) = ki
	if ki == hT {
		bA = hT
		goto s
	}
	hU = 0
	kj = m.G1
	kk = m.Env.PyBytes_FromStringAndSize(m, kj+95378, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[24]))) = kk
	if kk == hU {
		bA = hU
		goto s
	}
	hV = 0
	kl = m.G1
	km = m.Env.PyUnicode_FromStringAndSize(m, kl+95378, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[25]))) = km
	if km == hV {
		bA = hV
		goto s
	}
	hW = 0
	aC = m.Env.PyBytes_FromStringAndSize(m, hW, int32(4148))
	a = m.M
	if aC == hW {
		d = hW
		e = 1
		goto a
	}
	dQ = aC + 16
	kn = 0
	ko = kn
	hX = kn
dR:
	Da = m.G1
	Db = int32(*(*uint8)(unsafe.Add(a, uint32(Da+544976+hX))))
	c5 = ko
	gd = Db | 65280
	bX = hX + 1
dS:
	if gd&1 == 0 {
		goto dT
	}
	Dc = m.G1
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(Dc+544976+bX))))
	*(*uint8)(unsafe.Add(a, uint32(dQ+c5))) = uint8(Dd)
	kp = 1
	gf = c5 + kp
	gg = bX + kp
dU:
	if 4148 <= uint32(gf) {
		goto dV
	}
	if gd&512 == 0 {
		ko = gf
		hX = gg
		goto dR
	}
	c5 = gf
	gd = int32(uint32(gd) >> 1)
	bX = gg
	goto dS
dN:
	C0 = m.G1
	C1 = m.G6
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	m.Env.PyErr_SetString(m, C2, C0+92327)
	a = m.M
	j5 = -1
	goto aJ
t:
	YR = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(YR)+uint32(_consts[19])))
	if YS != 0 {
		goto dW
	}
	CX = -1
dX:
	j5 = CX
	goto aJ
a:
	YJ = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(YJ)+uint32(_consts[19])))
	if CT == 0 {
		goto dY
	}
	YK = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[20])))
	if d^1|base.B2i32(YL == 0) != 0 {
		hO = CT
		goto dZ
	}
	j4 = m.G1
	Fn9972(m, j4+46554, e, j4+3962)
	a = m.M
	CU = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[19])))
	if CU == 0 {
		goto t
	}
	hO = CU
dZ:
	YM = m.G1
	*(*int32)(unsafe.Add(a, uint32(YM)+uint32(_consts[19]))) = 0
	CV = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < CV {
		goto t
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = CW
	if CW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
	goto t
s:
	d = bA
	e = 1
	goto a
dV:
	if gg != 2530 {
		goto d0
	}
	h2 = 0
	h3 = h2
	h4 = h2
	gh = h2
d1:
	Dh = m.G1
	Di = int32(*(*uint16)(unsafe.Add(a, uint32(Dh+544208+gh))))
	kt = Di & 511
	ku = 0
	gi = m.Env.PyUnicode_DecodeUTF8(m, dQ+h3, kt, ku)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gi
	if gi == ku {
		gj = gi
		goto aK
	}
	if uint32(h4) < 22 {
		gj = gi
		goto aK
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	Dj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gj = Dj
aK:
	if gj != 0 {
		goto d2
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kv {
		goto aL
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kw
	if kw != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aL:
	bA = 0
	goto s
dT:
	kq = bX + 2
	De = m.G1
	kr = De + 544976 + bX
	ks = int32(*(*int8)(unsafe.Add(a, uint32(kr))))
	hY = ks & 255
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(kr+1))))
	if ks <= -1 {
		goto d3
	}
	hZ = kq
	ge = dR
	h0 = hY
aM:
	h1 = ge + 3
	if h1 == 0 {
		goto d4
	}
	base.MemoryCopy(m, dQ+c5, dQ+(c5-(h0+ge))+-3, h1)
d4:
	gf = h1 + c5
	gg = hZ
	goto dU
d3:
	if !(base.I32_extend8_s(dR) < 0) {
		hZ = kq
		ge = dR & 31
		h0 = dR<<2&384 + hY
		goto aM
	}
	Df = m.G1
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(Df+544976+bX+2))))
	hZ = bX + 3
	ge = Dg
	h0 = dR<<7&16256 + hY
	goto aM
aN:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d = CR
	e = CS
	goto a
d0:
	YG = m.G1
	YH = m.G6
	YI = *(*int32)(unsafe.Add(a, uint32(YH)))
	m.Env.PyErr_SetString(m, YI, YG+64509)
	a = m.M
	j2 = 0
	j3 = 1
	CP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < CP {
		d = j2
		e = j3
		goto a
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = CQ
	if CQ != 0 {
		d = j2
		e = j3
		goto a
	}
	CR = j2
	CS = j3
	goto aN
d5:
	h5 = kx
	gk = -80
d6:
	kz = m.G1
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(kz+544896+gk+80))))
	kB = m.Env.PyBytes_FromStringAndSize(m, dQ+h5, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kz+921940+gk+984))) = kB
	if kB != 0 {
		goto d7
	}
	h6 = 0
	h7 = 1
	kC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kC {
		d = h6
		e = h7
		goto a
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kD
	if kD == 0 {
		CR = h6
		CS = h7
		goto aN
	}
	d = h6
	e = h7
	goto a
d2:
	Dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(Dk+921940+gh+220))) = gj
	kx = h3 + kt
	ky = h4 + 1
	if ky != 171 {
		h3 = kx
		h4 = ky
		gh = gh + 4
		goto d1
	}
	goto d5
d8:
	kF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kF {
		goto aO
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kG
	if kG != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aO:
	h8 = 220
d9:
	kH = 0
	Dl = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl+921940+h8)))
	Dn = m.Env.PyObject_Hash(m, Dm)
	a = m.M
	if Dn == -1 {
		bA = kH
		goto s
	}
	kI = h8 + 4
	if kI != 984 {
		h8 = kI
		goto d9
	}
	Do = m.G1
	h9 = Do + 922924
	ia = -25
ea:
	Dp = m.G1
	Dq = int32(*(*int8)(unsafe.Add(a, uint32(Dp+547520+ia+25))))
	kJ = m.Env.PyLong_FromLong(m, Dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h9))) = kJ
	if kJ == 0 {
		d = kH
		e = 1
		goto a
	}
	kK = ia + 1
	if kK != 0 {
		h9 = h9 + 4
		ia = kK
		goto ea
	}
	Dr = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = Dr
	kL = 1
	dS = m.Env.PyTuple_Pack(m, kL, c)
	a = m.M
	if dS == 0 {
		goto eb
	}
	kM = m.G1
	kN = Fn9956(m, 0, kM+784400, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[26]))) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < kO {
		kQ = kN
		goto ec
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = kP
	if kP != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
ed:
	Ds = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[26])))
	kQ = Dt
ec:
	if kQ != 0 {
		goto aP
	}
eb:
	Du = m.Env.PyErr_Occurred(m)
	a = m.M
	if Du == 0 {
		goto aP
	}
	d = 1
	e = kL
	goto a
d7:
	kE = gk + 4
	if kE != 0 {
		h5 = h5 + kA
		gk = kE
		goto d6
	}
	goto d8
aP:
	Dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dv != 0 {
		goto n
	}
	Dw = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[27])))
	if Dx == 0 {
		goto ee
	}
	ib = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[19])))
	Dz = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[28])))
	DA = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[29])))
	DB = m.Env.PyObject_SetAttr(m, Dy, Dz, DA)
	a = m.M
	if DB < 0 {
		goto n
	}
ee:
	ic = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ic == 0 {
		goto n
	}
	DC = m.G1
	DD = m.Env.PyDict_GetItemString(m, ic, DC+46559)
	a = m.M
	if DD != 0 {
		goto ef
	}
	kR = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[19])))
	DF = m.Env.PyDict_SetItemString(m, ic, kR+46559, DE)
	a = m.M
	if DF < 0 {
		goto n
	}
ef:
	DG = Fn9957(m)
	a = m.M
	if DG < 0 {
		goto n
	}
	DH = Fn9958(m)
	a = m.M
	if DH < 0 {
		goto n
	}
	DI = Fn9959(m)
	a = m.M
	if DI < 0 {
		goto n
	}
	DJ = Fn9960(m)
	a = m.M
	if DJ < 0 {
		goto n
	}
	DK = Fn9961(m)
	a = m.M
	if DK < 0 {
		goto n
	}
	kS = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = DL
	c6 = 1
	DM = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[31])))
	bY = Fn9962(m, DM, c+48, c6)
	a = m.M
	if bY != 0 {
		goto eg
	}
	d = c6
	e = 27
	goto a
n:
	CO = 1
	d = CO
	e = CO
	goto a
eg:
	kT = 27
	DN = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(DN)+uint32(_consts[30])))
	c7 = Fn9963(m, bY, kU)
	a = m.M
	if c7 == 0 {
		at = bY
		au = kT
		goto c
	}
	kV = 0
	DO = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[20])))
	DQ = m.Env.PyDict_SetItem(m, DP, kU, c7)
	a = m.M
	if DQ < kV {
		aj = bY
		ak = c7
		al = kT
		am = kV
		goto d
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kW {
		goto aQ
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = kX
	if kX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aQ:
	kY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kY {
		goto aR
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kZ
	if kZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aR:
	k0 = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = DR
	DS = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[33])))
	bZ = Fn9962(m, DS, c+48, 1)
	a = m.M
	if bZ != 0 {
		goto eh
	}
	d = 1
	e = 28
	goto a
P:
	if c4 == 0 {
		goto aj
	}
	CG = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < CG {
		goto aj
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = CH
	if CH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aj:
	if c2 == 0 {
		goto ak
	}
	CI = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < CI {
		goto ak
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = CJ
	if CJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
ak:
	if c3 == 0 {
		goto al
	}
	CK = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < CK {
		goto al
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = CL
	if CL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
al:
	if c1 == 0 {
		d = c6
		e = c0
		goto a
	}
	CM = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < CM {
		d = c6
		e = c0
		goto a
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = CN
	if CN != 0 {
		d = c6
		e = c0
		goto a
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	d = c6
	e = c0
	goto a
aS:
	CE = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < CE {
		c0 = hI
		c1 = hJ
		c2 = hK
		c3 = hL
		c4 = hM
		goto P
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = CF
	if CF != 0 {
		c0 = hI
		c1 = hJ
		c2 = hK
		c3 = hL
		c4 = hM
		goto P
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
	c0 = hI
	c1 = hJ
	c2 = hK
	c3 = hL
	c4 = hM
	goto P
Q:
	if ga == 0 {
		c0 = f5
		c1 = f6
		c2 = f7
		c3 = f8
		c4 = f9
		goto P
	}
	hI = f5
	hJ = f6
	hK = f7
	hL = f8
	hM = f9
	hN = ga
	goto aS
H:
	CC = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < CC {
		f5 = cT
		f6 = cV
		f7 = cW
		f8 = cX
		f9 = cY
		ga = cZ
		goto Q
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = CD
	if CD != 0 {
		f5 = cT
		f6 = cV
		f7 = cW
		f8 = cX
		f9 = cY
		ga = cZ
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	f5 = cT
	f6 = cV
	f7 = cW
	f8 = cX
	f9 = cY
	ga = cZ
	goto Q
R:
	if fZ == 0 {
		f5 = fY
		f6 = f0
		f7 = f1
		f8 = f2
		f9 = f3
		ga = f4
		goto Q
	}
	cT = fY
	cU = fZ
	cV = f0
	cW = f1
	cX = f2
	cY = f3
	cZ = f4
	goto H
aT:
	CA = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < CA {
		fY = hA
		fZ = hB
		f0 = hD
		f1 = hE
		f2 = hF
		f3 = hG
		f4 = hH
		goto R
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = CB
	if CB != 0 {
		fY = hA
		fZ = hB
		f0 = hD
		f1 = hE
		f2 = hF
		f3 = hG
		f4 = hH
		goto R
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	fY = hA
	fZ = hB
	f0 = hD
	f1 = hE
	f2 = hF
	f3 = hG
	f4 = hH
	goto R
S:
	if fS == 0 {
		fY = fQ
		fZ = fR
		f0 = fT
		f1 = fU
		f2 = fV
		f3 = fW
		f4 = fX
		goto R
	}
	hA = fQ
	hB = fR
	hC = fS
	hD = fT
	hE = fU
	hF = fV
	hG = fW
	hH = fX
	goto aT
I:
	Cy = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < Cy {
		fQ = cK
		fR = cL
		fS = cM
		fT = cN
		fU = cO
		fV = cQ
		fW = cR
		fX = cS
		goto S
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = Cz
	if Cz != 0 {
		fQ = cK
		fR = cL
		fS = cM
		fT = cN
		fU = cO
		fV = cQ
		fW = cR
		fX = cS
		goto S
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	fQ = cK
	fR = cL
	fS = cM
	fT = cN
	fU = cO
	fV = cQ
	fW = cR
	fX = cS
	goto S
T:
	if fM == 0 {
		fQ = fH
		fR = fI
		fS = fJ
		fT = fK
		fU = fL
		fV = fN
		fW = fO
		fX = fP
		goto S
	}
	cK = fH
	cL = fI
	cM = fJ
	cN = fK
	cO = fL
	cP = fM
	cQ = fN
	cR = fO
	cS = fP
	goto I
aU:
	Cw = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < Cw {
		fH = hr
		fI = hs
		fJ = ht
		fK = hu
		fL = hv
		fM = hw
		fN = hx
		fO = hy
		fP = hz
		goto T
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = Cx
	if Cx != 0 {
		fH = hr
		fI = hs
		fJ = ht
		fK = hu
		fL = hv
		fM = hw
		fN = hx
		fO = hy
		fP = hz
		goto T
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
	fH = hr
	fI = hs
	fJ = ht
	fK = hu
	fL = hv
	fM = hw
	fN = hx
	fO = hy
	fP = hz
	goto T
b:
	Cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Cu {
		goto aV
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Cv
	if Cv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aV:
	if h == 0 {
		fH = i
		fI = j
		fJ = k
		fK = l
		fL = n
		fM = o
		fN = p
		fO = q
		fP = r
		goto T
	}
	hq = h
	hr = i
	hs = j
	ht = k
	hu = l
	hv = n
	hw = o
	hx = p
	hy = q
	hz = r
	goto aU
J:
	Ct = 0
	g = fy
	h = Ct
	i = fz
	j = fA
	k = fB
	l = fC
	n = fD
	o = Ct
	p = fE
	q = fF
	r = fG
	goto b
am:
	Cs = 0
	fy = jV
	fz = jW
	fA = Cs
	fB = Cs
	fC = jX
	fD = jY
	fE = jZ
	fF = j0
	fG = j1
	goto J
aW:
	Cr = 0
	jV = Cm
	jW = Cn
	jX = Co
	jY = Cp
	jZ = Cq
	j0 = Cr
	j1 = Cr
	goto am
an:
	Cl = 0
	Cm = jS
	Cn = jT
	Co = jU
	Cp = Cl
	Cq = Cl
	goto aW
c:
	jS = at
	jT = au
	jU = 0
	goto an
K:
	Ck = 0
	g = fp
	h = fq
	i = fr
	j = Ck
	k = fs
	l = ft
	n = fu
	o = Ck
	p = fv
	q = fw
	r = fx
	goto b
aX:
	Cj = 0
	fp = Cc
	fq = Cd
	fr = Ce
	fs = Cf
	ft = Cg
	fu = Ch
	fv = Ci
	fw = Cj
	fx = Cj
	goto K
e:
	Cc = an
	Cd = ao
	Ce = ap
	Cf = aq
	Cg = ar
	Ch = 0
	Ci = as
	goto aX
l:
	an = a2
	ao = a3
	ap = a4
	aq = a5
	ar = a6
	as = 0
	goto e
d:
	a2 = aj
	a3 = ak
	a4 = al
	a5 = am
	a6 = 0
	goto l
eh:
	k1 = 28
	DT = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[32])))
	c8 = Fn9963(m, bZ, k2)
	a = m.M
	if c8 == 0 {
		at = bZ
		au = k1
		goto c
	}
	k3 = 0
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[20])))
	DW = m.Env.PyDict_SetItem(m, DV, k2, c8)
	a = m.M
	if DW < k3 {
		aj = bZ
		ak = c8
		al = k1
		am = k3
		goto d
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < k4 {
		goto aY
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = k5
	if k5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aY:
	k6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < k6 {
		goto aZ
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = k7
	if k7 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aZ:
	k8 = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = DX
	DY = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[35])))
	b0 = Fn9962(m, DY, c+48, 1)
	a = m.M
	if b0 == 0 {
		d = 1
		e = 29
		goto a
	}
	k9 = 29
	DZ = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[34])))
	c9 = Fn9963(m, b0, la)
	a = m.M
	if c9 == 0 {
		at = b0
		au = k9
		goto c
	}
	lb = 0
	D0 = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[20])))
	D2 = m.Env.PyDict_SetItem(m, D1, la, c9)
	a = m.M
	if D2 < lb {
		aj = b0
		ak = c9
		al = k9
		am = lb
		goto d
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < lc {
		goto a0
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ld
	if ld != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
a0:
	le = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < le {
		goto a1
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = lf
	if lf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a1:
	lg = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D3
	D4 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[37])))
	b1 = Fn9962(m, D4, c+48, 1)
	a = m.M
	if b1 == 0 {
		d = 1
		e = 30
		goto a
	}
	lh = 30
	D5 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[36])))
	da = Fn9963(m, b1, li)
	a = m.M
	if da == 0 {
		at = b1
		au = lh
		goto c
	}
	lj = 0
	D6 = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[20])))
	D8 = m.Env.PyDict_SetItem(m, D7, li, da)
	a = m.M
	if D8 < lj {
		aj = b1
		ak = da
		al = lh
		am = lj
		goto d
	}
	lk = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lk {
		goto a2
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = ll
	if ll != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
a2:
	lm = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lm {
		goto a3
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ln
	if ln != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a3:
	lo = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D9
	Ea = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[39])))
	b2 = Fn9962(m, Ea, c+48, 1)
	a = m.M
	if b2 == 0 {
		d = 1
		e = 31
		goto a
	}
	lp = 31
	Eb = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[38])))
	db = Fn9963(m, b2, lq)
	a = m.M
	if db == 0 {
		at = b2
		au = lp
		goto c
	}
	lr = 0
	Ec = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[20])))
	Ee = m.Env.PyDict_SetItem(m, Ed, lq, db)
	a = m.M
	if Ee < lr {
		aj = b2
		ak = db
		al = lp
		am = lr
		goto d
	}
	ls = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ls {
		goto a4
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lt
	if lt != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
a4:
	lu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < lu {
		goto a5
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = lv
	if lv != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
a5:
	id = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Ef
	Eg = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Eg
	Eh = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[42])))
	a7 = Fn9962(m, Eh, c+48, 2)
	a = m.M
	if a7 == 0 {
		d = 1
		e = 32
		goto a
	}
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[41])))
	gl = 32
	ly = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[40])))
	dc = Fn9963(m, a7, ly)
	a = m.M
	if dc == 0 {
		at = a7
		au = gl
		goto c
	}
	lz = 0
	Ei = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[20])))
	Ek = m.Env.PyDict_SetItem(m, Ej, ly, dc)
	a = m.M
	if Ek < lz {
		B7 = a7
		B8 = dc
		B9 = gl
		Ca = lz
		goto a6
	}
	lA = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < lA {
		goto a7
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lB
	if lB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
a7:
	dd = Fn9963(m, a7, lx)
	a = m.M
	if dd == 0 {
		at = a7
		au = gl
		goto c
	}
	lC = 0
	El = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[20])))
	En = m.Env.PyDict_SetItem(m, Em, lx, dd)
	a = m.M
	if En < lC {
		aj = a7
		ak = dd
		al = gl
		am = lC
		goto d
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lD {
		goto a8
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = lE
	if lE != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
a8:
	lF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lF {
		goto a9
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lG
	if lG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a9:
	lH = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Eo
	Ep = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[44])))
	b3 = Fn9962(m, Ep, c+48, 1)
	a = m.M
	if b3 != 0 {
		goto ei
	}
	d = 1
	e = 34
	goto a
U:
	Cb = 0
	g = hh
	h = hi
	i = hj
	j = hk
	k = Cb
	l = hl
	n = hm
	o = Cb
	p = hn
	q = ho
	r = hp
	goto b
a6:
	fo = 0
	hh = B7
	hi = B8
	hj = B9
	hk = fo
	hl = fo
	hm = Ca
	hn = fo
	ho = fo
	hp = fo
	goto U
ei:
	lI = 34
	Eq = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[43])))
	de = Fn9963(m, b3, lJ)
	a = m.M
	if de == 0 {
		at = b3
		au = lI
		goto c
	}
	lK = 0
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[20])))
	Et = m.Env.PyDict_SetItem(m, Es, lJ, de)
	a = m.M
	if Et < lK {
		aj = b3
		ak = de
		al = lI
		am = lK
		goto d
	}
	lL = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lL {
		goto ba
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lM
	if lM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ba:
	lN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < lN {
		goto bb
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = lO
	if lO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bb:
	lP = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Eu
	Ev = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[46])))
	b4 = Fn9962(m, Ev, c+48, 1)
	a = m.M
	if b4 == 0 {
		d = 1
		e = 36
		goto a
	}
	lQ = 36
	Ew = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[45])))
	df = Fn9963(m, b4, lR)
	a = m.M
	if df == 0 {
		at = b4
		au = lQ
		goto c
	}
	lS = 0
	Ex = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[20])))
	Ez = m.Env.PyDict_SetItem(m, Ey, lR, df)
	a = m.M
	if Ez < lS {
		aj = b4
		ak = df
		al = lQ
		am = lS
		goto d
	}
	lT = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < lT {
		goto bc
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = lU
	if lU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bc:
	lV = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lV {
		goto bd
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lW
	if lW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bd:
	lX = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = EA
	EB = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[48])))
	b5 = Fn9962(m, EB, c+48, 1)
	a = m.M
	if b5 == 0 {
		d = 1
		e = 37
		goto a
	}
	lY = 37
	EC = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[47])))
	dg = Fn9963(m, b5, lZ)
	a = m.M
	if dg == 0 {
		at = b5
		au = lY
		goto c
	}
	l1 = 0
	ED = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[20])))
	EF = m.Env.PyDict_SetItem(m, EE, lZ, dg)
	a = m.M
	if EF < l1 {
		aj = b5
		ak = dg
		al = lY
		am = l1
		goto d
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < l2 {
		goto be
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = l3
	if l3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
be:
	l4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < l4 {
		goto bf
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = l5
	if l5 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bf:
	l6 = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = EG
	EH = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[50])))
	b6 = Fn9962(m, EH, c+48, 1)
	a = m.M
	if b6 == 0 {
		d = 1
		e = 38
		goto a
	}
	l7 = 38
	EI = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[49])))
	dh = Fn9963(m, b6, l8)
	a = m.M
	if dh == 0 {
		at = b6
		au = l7
		goto c
	}
	l9 = 0
	EJ = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[20])))
	EL = m.Env.PyDict_SetItem(m, EK, l8, dh)
	a = m.M
	if EL < l9 {
		aj = b6
		ak = dh
		al = l7
		am = l9
		goto d
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ma {
		goto bg
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mb
	if mb != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bg:
	mc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < mc {
		goto bh
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = md
	if md != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bh:
	me = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = EM
	EN = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[52])))
	b7 = Fn9962(m, EN, c+48, 1)
	a = m.M
	if b7 == 0 {
		d = 1
		e = 39
		goto a
	}
	mf = 39
	EO = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[51])))
	di = Fn9963(m, b7, mg)
	a = m.M
	if di == 0 {
		at = b7
		au = mf
		goto c
	}
	mh = 0
	EP = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[20])))
	ER = m.Env.PyDict_SetItem(m, EQ, mg, di)
	a = m.M
	if ER < mh {
		aj = b7
		ak = di
		al = mf
		am = mh
		goto d
	}
	mi = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < mi {
		goto bi
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = mj
	if mj != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bi:
	mk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mk {
		goto bj
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ml
	if ml != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bj:
	mm = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ES
	ET = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[54])))
	b8 = Fn9962(m, ET, c+48, 1)
	a = m.M
	if b8 == 0 {
		d = 1
		e = 40
		goto a
	}
	mn = 40
	EU = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[53])))
	dj = Fn9963(m, b8, mo)
	a = m.M
	if dj == 0 {
		at = b8
		au = mn
		goto c
	}
	mp = 0
	EV = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[20])))
	EX = m.Env.PyDict_SetItem(m, EW, mo, dj)
	a = m.M
	if EX < mp {
		aj = b8
		ak = dj
		al = mn
		am = mp
		goto d
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < mq {
		goto bk
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = mr
	if mr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bk:
	ms = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ms {
		goto bl
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = mt
	if mt != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bl:
	mu = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = EY
	EZ = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[56])))
	b9 = Fn9962(m, EZ, c+48, 1)
	a = m.M
	if b9 == 0 {
		d = 1
		e = 41
		goto a
	}
	mv = 41
	E0 = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[55])))
	dk = Fn9963(m, b9, mw)
	a = m.M
	if dk == 0 {
		at = b9
		au = mv
		goto c
	}
	mx = 0
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[20])))
	E3 = m.Env.PyDict_SetItem(m, E2, mw, dk)
	a = m.M
	if E3 < mx {
		aj = b9
		ak = dk
		al = mv
		am = mx
		goto d
	}
	my = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < my {
		goto bm
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = mz
	if mz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bm:
	mA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mA {
		goto bn
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = mB
	if mB != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bn:
	mC = m.G1
	E4 = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E4
	E5 = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[58])))
	ca = Fn9962(m, E5, c+48, 1)
	a = m.M
	if ca == 0 {
		d = 1
		e = 42
		goto a
	}
	mD = 42
	E6 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[57])))
	dl = Fn9963(m, ca, mE)
	a = m.M
	if dl == 0 {
		at = ca
		au = mD
		goto c
	}
	mF = 0
	E7 = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[20])))
	E9 = m.Env.PyDict_SetItem(m, E8, mE, dl)
	a = m.M
	if E9 < mF {
		aj = ca
		ak = dl
		al = mD
		am = mF
		goto d
	}
	mG = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < mG {
		goto bo
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = mH
	if mH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bo:
	mI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < mI {
		goto bp
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = mJ
	if mJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bp:
	mK = m.G1
	YT = *(*int64)(unsafe.Add(a, uint32(mK)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = YT
	Fa = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[60])))
	a8 = Fn9962(m, Fa, c+48, 2)
	a = m.M
	if a8 == 0 {
		d = 1
		e = 43
		goto a
	}
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[61])))
	gm = 43
	mN = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[59])))
	dm = Fn9963(m, a8, mN)
	a = m.M
	if dm == 0 {
		at = a8
		au = gm
		goto c
	}
	mO = 0
	Fb = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[20])))
	Fd = m.Env.PyDict_SetItem(m, Fc, mN, dm)
	a = m.M
	if Fd < mO {
		B7 = a8
		B8 = dm
		B9 = gm
		Ca = mO
		goto a6
	}
	mP = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < mP {
		goto bq
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = mQ
	if mQ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bq:
	dn = Fn9963(m, a8, mM)
	a = m.M
	if dn == 0 {
		at = a8
		au = gm
		goto c
	}
	mR = 0
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[20])))
	Fg = m.Env.PyDict_SetItem(m, Ff, mM, dn)
	a = m.M
	if Fg < mR {
		aj = a8
		ak = dn
		al = gm
		am = mR
		goto d
	}
	mS = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < mS {
		goto br
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = mT
	if mT != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
br:
	mU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < mU {
		goto bs
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = mV
	if mV != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bs:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[34])))
	do = Fn9964(m, Fi)
	a = m.M
	if do == 0 {
		goto bt
	}
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[28])))
	dT = Fn9964(m, Fk)
	a = m.M
	if dT != 0 {
		goto ej
	}
	cb = 0
	cK = 45
	cL = cb
	cM = cb
	cN = cb
	cO = cb
	cP = do
	cQ = cb
	cR = cb
	cS = cb
	goto I
bt:
	d = 1
	e = 45
	goto a
ej:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dT
	dp = Fn9965(m, do, c+52, -2147483647)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mW {
		goto bu
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = mX
	if mX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bu:
	mY = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < mY {
		goto bv
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mZ
	if mZ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bv:
	if dp == 0 {
		goto bt
	}
	gn = 0
	m0 = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[20])))
	Fm = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[62])))
	Fn = m.Env.PyDict_SetItem(m, Fl, Fm, dp)
	a = m.M
	if !(gn <= Fn) {
		jS = dp
		jT = 45
		jU = gn
		goto an
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < m1 {
		goto bw
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = m2
	if m2 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bw:
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[32])))
	dq = Fn9964(m, Fp)
	a = m.M
	if dq == 0 {
		d = 1
		e = 48
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dq
	ie = 48
	aa = m.Env.PyTuple_FromArray(m, c+ie, int32(1))
	a = m.M
	if aa == 0 {
		jS = dq
		jT = ie
		jU = gn
		goto an
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < m3 {
		goto bx
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = m4
	if m4 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bx:
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m5 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = m5 + 1
ek:
	t = Fn9966(m, aa)
	a = m.M
	if t == 0 {
		cc = 0
		g = aa
		h = cc
		i = ie
		j = cc
		k = cc
		l = gn
		n = cc
		o = aa
		p = cc
		q = cc
		r = cc
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m6 {
		goto by
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = m7
	if m7 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
by:
	v = Fn9967(m, t)
	a = m.M
	if v != 0 {
		goto el
	}
	m8 = 0
	B1 = 48
	B2 = t
	B3 = m8
	B4 = aa
	B5 = m8
em:
	hd = 0
	cK = B1
	cL = hd
	cM = B2
	cN = B3
	cO = hd
	cP = B4
	cQ = B5
	cR = hd
	cS = hd
	goto I
B:
	hg = 0
	hA = dM
	hB = dN
	hC = dO
	hD = hg
	hE = hg
	hF = hg
	hG = hg
	hH = dP
	goto aT
L:
	dM = fl
	dN = fm
	dO = fn
	dP = 0
	goto B
M:
	fy = fd
	fz = fe
	fA = 0
	fB = ff
	fC = fg
	fD = fh
	fE = fi
	fF = fj
	fG = fk
	goto J
m:
	hf = 0
	fd = aY
	fe = aZ
	ff = a0
	fg = hf
	fh = a1
	fi = hf
	fj = hf
	fk = hf
	goto M
ao:
	B6 = 0
	Cc = w
	Cd = D
	Ce = Q
	Cf = x
	Cg = B6
	Ch = jR
	Ci = B6
	goto aX
w:
	he = 0
	fp = bS
	fq = bT
	fr = bU
	fs = bV
	ft = he
	fu = he
	fv = he
	fw = bW
	fx = he
	goto K
el:
	gp = 48
	ig = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[63])))
	Fq = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[64])))
	Fr = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[65])))
	b = Fn9968(m, v, t, m9, m9, Fq, Fr)
	a = m.M
	if b == 0 {
		cd = 0
		g = v
		h = cd
		i = gp
		j = cd
		k = t
		l = cd
		n = cd
		o = aa
		p = cd
		q = cd
		r = cd
		goto b
	}
	if t == aa {
		goto bz
	}
	na = 0
	Fs = m.G1
	Ft = m.Env.PyDict_SetItemString(m, b, Fs+76538, aa)
	a = m.M
	if na <= Ft {
		goto bz
	}
	nb = 0
	BO = v
	BP = b
	BQ = gp
	BR = t
	BS = nb
	BT = na
	BU = aa
	BV = nb
en:
	e4 = BO
	e5 = BP
	e6 = BQ
	e7 = BR
	e8 = BS
	e9 = BT
	fa = BU
	fb = BV
	fc = 0
V:
	BW = 0
	g = e4
	h = e5
	i = e6
	j = BW
	k = e7
	l = e8
	n = e9
	o = fa
	p = fb
	q = fc
	r = BW
	goto b
bA:
	B1 = BY
	B2 = x
	B3 = 0
	B4 = BZ
	B5 = B0
	goto em
u:
	hc = 0
	hq = bu
	hr = bv
	hs = bw
	ht = bx
	hu = hc
	hv = hc
	hw = by
	hx = hc
	hy = hc
	hz = bz
	goto aU
W:
	BX = 0
	bu = g8
	bv = g9
	bw = BX
	bx = ha
	by = hb
	bz = BX
	goto u
bz:
	nc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nc {
		goto bB
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nd
	if nd != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bB:
	Fu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fv = m.G9
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[66])))
	ng = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[67])))
	if Fu != Fv {
		goto eo
	}
	Fw = m.Env.PyDict_SetItem(m, b, ng, nf)
	a = m.M
	nh = Fw
ep:
	ni = 0
	if ni <= nh {
		goto eq
	}
	a2 = v
	a3 = b
	a4 = 61
	a5 = t
	a6 = ni
	goto l
eo:
	Fx = m.Env.PyObject_SetItem(m, b, ng, nf)
	a = m.M
	nh = Fx
	goto ep
eq:
	Fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fz = m.G9
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[68])))
	nl = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[69])))
	if Fy != Fz {
		goto er
	}
	FA = m.Env.PyDict_SetItem(m, b, nl, nk)
	a = m.M
	nm = FA
es:
	nn = 0
	if nn <= nm {
		goto et
	}
	a2 = v
	a3 = b
	a4 = 62
	a5 = t
	a6 = nn
	goto l
er:
	FB = m.Env.PyObject_SetItem(m, b, nl, nk)
	a = m.M
	nm = FB
	goto es
et:
	FC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FD = m.G9
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[70])))
	nq = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[71])))
	if FC != FD {
		goto eu
	}
	FE = m.Env.PyDict_SetItem(m, b, nq, np)
	a = m.M
	nr = FE
ev:
	ns = 0
	if ns <= nr {
		goto ew
	}
	a2 = v
	a3 = b
	a4 = 63
	a5 = t
	a6 = ns
	goto l
eu:
	FF = m.Env.PyObject_SetItem(m, b, nq, np)
	a = m.M
	nr = FF
	goto ev
ew:
	FG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FH = m.G9
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[72])))
	nv = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[73])))
	if FG != FH {
		goto ex
	}
	FI = m.Env.PyDict_SetItem(m, b, nv, nu)
	a = m.M
	nw = FI
ey:
	nx = 0
	if nx <= nw {
		goto ez
	}
	a2 = v
	a3 = b
	a4 = 64
	a5 = t
	a6 = nx
	goto l
ex:
	FJ = m.Env.PyObject_SetItem(m, b, nv, nu)
	a = m.M
	nw = FJ
	goto ey
ez:
	FK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FL = m.G9
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[74])))
	nA = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[75])))
	if FK != FL {
		goto eA
	}
	FM = m.Env.PyDict_SetItem(m, b, nA, nz)
	a = m.M
	nB = FM
eB:
	nC = 0
	if nC <= nB {
		goto eC
	}
	a2 = v
	a3 = b
	a4 = 65
	a5 = t
	a6 = nC
	goto l
eA:
	FN = m.Env.PyObject_SetItem(m, b, nA, nz)
	a = m.M
	nB = FN
	goto eB
eC:
	FO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FP = m.G9
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[76])))
	nF = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[77])))
	if FO != FP {
		goto eD
	}
	FQ = m.Env.PyDict_SetItem(m, b, nF, nE)
	a = m.M
	nG = FQ
eE:
	nH = 0
	if nH <= nG {
		goto eF
	}
	a2 = v
	a3 = b
	a4 = 66
	a5 = t
	a6 = nH
	goto l
eD:
	FR = m.Env.PyObject_SetItem(m, b, nF, nE)
	a = m.M
	nG = FR
	goto eE
eF:
	FS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FT = m.G9
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[78])))
	nK = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[79])))
	if FS != FT {
		goto eG
	}
	FU = m.Env.PyDict_SetItem(m, b, nK, nJ)
	a = m.M
	nL = FU
eH:
	nM = 0
	if nM <= nL {
		goto eI
	}
	a2 = v
	a3 = b
	a4 = 67
	a5 = t
	a6 = nM
	goto l
eG:
	FV = m.Env.PyObject_SetItem(m, b, nK, nJ)
	a = m.M
	nL = FV
	goto eH
eI:
	FW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FX = m.G9
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[80])))
	nP = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[81])))
	if FW != FX {
		goto eJ
	}
	FY = m.Env.PyDict_SetItem(m, b, nP, nO)
	a = m.M
	nQ = FY
eK:
	nR = 0
	if nR <= nQ {
		goto eL
	}
	a2 = v
	a3 = b
	a4 = 68
	a5 = t
	a6 = nR
	goto l
eJ:
	FZ = m.Env.PyObject_SetItem(m, b, nP, nO)
	a = m.M
	nQ = FZ
	goto eK
eL:
	F0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F1 = m.G9
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[82])))
	nU = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[83])))
	if F0 != F1 {
		goto eM
	}
	F2 = m.Env.PyDict_SetItem(m, b, nU, nT)
	a = m.M
	nV = F2
eN:
	nW = 0
	if nW <= nV {
		goto eO
	}
	a2 = v
	a3 = b
	a4 = 69
	a5 = t
	a6 = nW
	goto l
eM:
	F3 = m.Env.PyObject_SetItem(m, b, nU, nT)
	a = m.M
	nV = F3
	goto eN
eO:
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F5 = m.G9
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[84])))
	nZ = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[85])))
	if F4 != F5 {
		goto eP
	}
	F6 = m.Env.PyDict_SetItem(m, b, nZ, nY)
	a = m.M
	n0 = F6
eQ:
	n1 = 0
	if n1 <= n0 {
		goto eR
	}
	a2 = v
	a3 = b
	a4 = 70
	a5 = t
	a6 = n1
	goto l
eP:
	F7 = m.Env.PyObject_SetItem(m, b, nZ, nY)
	a = m.M
	n0 = F7
	goto eQ
eR:
	F8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F9 = m.G9
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[86])))
	n4 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[87])))
	if F8 != F9 {
		goto eS
	}
	Ga = m.Env.PyDict_SetItem(m, b, n4, n3)
	a = m.M
	n5 = Ga
eT:
	n6 = 0
	if n6 <= n5 {
		goto eU
	}
	an = v
	ao = b
	ap = 71
	aq = t
	ar = 0
	as = n6
	goto e
eS:
	Gb = m.Env.PyObject_SetItem(m, b, n4, n3)
	a = m.M
	n5 = Gb
	goto eT
eU:
	Gc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gd = m.G9
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[88])))
	n9 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[89])))
	if Gc != Gd {
		goto eV
	}
	Ge = m.Env.PyDict_SetItem(m, b, n9, n8)
	a = m.M
	oa = Ge
eW:
	ob = 0
	if ob <= oa {
		goto eX
	}
	an = v
	ao = b
	ap = 72
	aq = t
	ar = 0
	as = ob
	goto e
eV:
	Gf = m.Env.PyObject_SetItem(m, b, n9, n8)
	a = m.M
	oa = Gf
	goto eW
eX:
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gh = m.G9
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[90])))
	oe = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[91])))
	if Gg != Gh {
		goto eY
	}
	Gi = m.Env.PyDict_SetItem(m, b, oe, od)
	a = m.M
	of = Gi
eZ:
	og = 0
	if og <= of {
		goto e0
	}
	an = v
	ao = b
	ap = 73
	aq = t
	ar = 0
	as = og
	goto e
eY:
	Gj = m.Env.PyObject_SetItem(m, b, oe, od)
	a = m.M
	of = Gj
	goto eZ
e0:
	Gk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gl = m.G9
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[92])))
	oj = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[93])))
	if Gk != Gl {
		goto e1
	}
	Gm = m.Env.PyDict_SetItem(m, b, oj, oi)
	a = m.M
	ok = Gm
e2:
	ol = 0
	if ol <= ok {
		goto e3
	}
	an = v
	ao = b
	ap = 74
	aq = t
	ar = 0
	as = ol
	goto e
e1:
	Gn = m.Env.PyObject_SetItem(m, b, oj, oi)
	a = m.M
	ok = Gn
	goto e2
e3:
	Go = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gp = m.G9
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[94])))
	oo = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[95])))
	if Go != Gp {
		goto e4
	}
	Gq = m.Env.PyDict_SetItem(m, b, oo, on)
	a = m.M
	op = Gq
e5:
	oq = 0
	if oq <= op {
		goto e6
	}
	an = v
	ao = b
	ap = 75
	aq = t
	ar = 0
	as = oq
	goto e
e4:
	Gr = m.Env.PyObject_SetItem(m, b, oo, on)
	a = m.M
	op = Gr
	goto e5
e6:
	Gs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gt = m.G9
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[96])))
	ot = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[97])))
	if Gs != Gt {
		goto e7
	}
	Gu = m.Env.PyDict_SetItem(m, b, ot, os)
	a = m.M
	ou = Gu
e8:
	ov = 0
	if ov <= ou {
		goto e9
	}
	an = v
	ao = b
	ap = 76
	aq = t
	ar = 0
	as = ov
	goto e
e7:
	Gv = m.Env.PyObject_SetItem(m, b, ot, os)
	a = m.M
	ou = Gv
	goto e8
e9:
	Gw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gx = m.G9
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[98])))
	oy = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[99])))
	if Gw != Gx {
		goto fa
	}
	Gy = m.Env.PyDict_SetItem(m, b, oy, ox)
	a = m.M
	oz = Gy
fb:
	oA = 0
	if oA <= oz {
		goto fc
	}
	an = v
	ao = b
	ap = 77
	aq = t
	ar = 0
	as = oA
	goto e
fa:
	Gz = m.Env.PyObject_SetItem(m, b, oy, ox)
	a = m.M
	oz = Gz
	goto fb
fc:
	GA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GB = m.G9
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[100])))
	oD = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[101])))
	if GA != GB {
		goto fd
	}
	GC = m.Env.PyDict_SetItem(m, b, oD, oC)
	a = m.M
	oE = GC
fe:
	oF = 0
	if oF <= oE {
		goto ff
	}
	an = v
	ao = b
	ap = 78
	aq = t
	ar = 0
	as = oF
	goto e
fd:
	GD = m.Env.PyObject_SetItem(m, b, oD, oC)
	a = m.M
	oE = GD
	goto fe
ff:
	GE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GF = m.G9
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[102])))
	oI = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[103])))
	if GE != GF {
		goto fg
	}
	GG = m.Env.PyDict_SetItem(m, b, oI, oH)
	a = m.M
	oJ = GG
fh:
	oK = 0
	if oK <= oJ {
		goto fi
	}
	an = v
	ao = b
	ap = 79
	aq = t
	ar = 0
	as = oK
	goto e
fg:
	GH = m.Env.PyObject_SetItem(m, b, oI, oH)
	a = m.M
	oJ = GH
	goto fh
fi:
	GI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GJ = m.G9
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[104])))
	oN = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[105])))
	if GI != GJ {
		goto fj
	}
	GK = m.Env.PyDict_SetItem(m, b, oN, oM)
	a = m.M
	oO = GK
fk:
	oP = 0
	if oP <= oO {
		goto fl
	}
	an = v
	ao = b
	ap = 80
	aq = t
	ar = 0
	as = oP
	goto e
fj:
	GL = m.Env.PyObject_SetItem(m, b, oN, oM)
	a = m.M
	oO = GL
	goto fk
fl:
	GM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GN = m.G9
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[106])))
	oS = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[107])))
	if GM != GN {
		goto fm
	}
	GO = m.Env.PyDict_SetItem(m, b, oS, oR)
	a = m.M
	oT = GO
fn:
	oU = 0
	if oU <= oT {
		goto fo
	}
	an = v
	ao = b
	ap = 81
	aq = t
	ar = 0
	as = oU
	goto e
fm:
	GP = m.Env.PyObject_SetItem(m, b, oS, oR)
	a = m.M
	oT = GP
	goto fn
fo:
	GQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GR = m.G9
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[108])))
	oX = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[109])))
	if GQ != GR {
		goto fp
	}
	GS = m.Env.PyDict_SetItem(m, b, oX, oW)
	a = m.M
	oY = GS
fq:
	oZ = 0
	if oZ <= oY {
		goto fr
	}
	an = v
	ao = b
	ap = 82
	aq = t
	ar = 0
	as = oZ
	goto e
fp:
	GT = m.Env.PyObject_SetItem(m, b, oX, oW)
	a = m.M
	oY = GT
	goto fq
fr:
	GU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GV = m.G9
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[110])))
	o2 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[111])))
	if GU != GV {
		goto fs
	}
	GW = m.Env.PyDict_SetItem(m, b, o2, o1)
	a = m.M
	o3 = GW
ft:
	o4 = 0
	if o4 <= o3 {
		goto fu
	}
	an = v
	ao = b
	ap = 83
	aq = t
	ar = 0
	as = o4
	goto e
fs:
	GX = m.Env.PyObject_SetItem(m, b, o2, o1)
	a = m.M
	o3 = GX
	goto ft
fu:
	GY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GZ = m.G9
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[112])))
	o7 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[113])))
	if GY != GZ {
		goto fv
	}
	G2 = m.Env.PyDict_SetItem(m, b, o7, o6)
	a = m.M
	o8 = G2
fw:
	o9 = 0
	if o9 <= o8 {
		goto fx
	}
	an = v
	ao = b
	ap = 84
	aq = t
	ar = 0
	as = o9
	goto e
fv:
	G4 = m.Env.PyObject_SetItem(m, b, o7, o6)
	a = m.M
	o8 = G4
	goto fw
fx:
	Ha = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Hb = m.G9
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[114])))
	pc = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[115])))
	if Ha != Hb {
		goto fy
	}
	Hc = m.Env.PyDict_SetItem(m, b, pc, pb)
	a = m.M
	pd = Hc
fz:
	ih = 0
	if ih <= pd {
		goto fA
	}
	an = v
	ao = b
	ap = 85
	aq = t
	ar = 0
	as = ih
	goto e
fy:
	Hd = m.Env.PyObject_SetItem(m, b, pc, pb)
	a = m.M
	pd = Hd
	goto fz
fA:
	He = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[63])))
	ce = Fn9969(m, v, Hf, t, b)
	a = m.M
	if ce == 0 {
		an = v
		ao = b
		ap = gp
		aq = t
		ar = 0
		as = ih
		goto e
	}
	Hg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	pe = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[20])))
	Hi = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[63])))
	Hj = m.Env.PyDict_SetItem(m, Hh, Hi, ce)
	a = m.M
	if !(0 <= Hj) {
		dr = 0
		g = v
		h = b
		i = gp
		j = dr
		k = t
		l = dr
		n = dr
		o = ce
		p = dr
		q = dr
		r = dr
		goto b
	}
	pf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < pf {
		goto bC
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = pg
	if pg != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bC:
	ph = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ph {
		goto bD
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = pi
	if pi != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bD:
	pj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pj {
		goto bE
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = pk
	if pk != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bE:
	pl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < pl {
		goto bF
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = pm
	if pm != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bF:
	gq = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[23])))
	pn = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[116])))
	Hl = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[64])))
	Hm = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[117])))
	x = Fn9968(m, 0, Hk, pn, pn, Hl, Hm)
	a = m.M
	if x == 0 {
		d = 1
		e = 88
		goto a
	}
	Hn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Ho = m.G9
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[118])))
	pq = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[119])))
	if Hn != Ho {
		goto fB
	}
	Hp = m.Env.PyDict_SetItem(m, x, pq, pp)
	a = m.M
	pr = Hp
fC:
	ii = 0
	if ii <= pr {
		goto fD
	}
	fl = 96
	fm = ii
	fn = x
	goto L
fB:
	Hq = m.Env.PyObject_SetItem(m, x, pq, pp)
	a = m.M
	pr = Hq
	goto fC
fD:
	w = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if w == 0 {
		fl = 111
		fm = ii
		fn = x
		goto L
	}
	ps = 0
	Q = 111
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[120])))
	Ht = m.G5
	Hu = m.Env.PyDict_SetItem(m, w, Hs, Ht)
	a = m.M
	if Hu < ps {
		aY = w
		aZ = Q
		a0 = x
		a1 = ps
		goto m
	}
	pt = 0
	Hv = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[121])))
	Hx = m.G5
	Hy = m.Env.PyDict_SetItem(m, w, Hw, Hx)
	a = m.M
	if Hy < pt {
		aY = w
		aZ = Q
		a0 = x
		a1 = pt
		goto m
	}
	pu = 0
	Hz = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[122])))
	HB = m.G5
	HC = m.Env.PyDict_SetItem(m, w, HA, HB)
	a = m.M
	if HC < pu {
		aY = w
		aZ = Q
		a0 = x
		a1 = pu
		goto m
	}
	pv = 0
	HD = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[123])))
	HF = m.G5
	HG = m.Env.PyDict_SetItem(m, w, HE, HF)
	a = m.M
	if HG < pv {
		aY = w
		aZ = Q
		a0 = x
		a1 = pv
		goto m
	}
	pw = 0
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[124])))
	HJ = m.G5
	HK = m.Env.PyDict_SetItem(m, w, HI, HJ)
	a = m.M
	if HK < pw {
		aY = w
		aZ = Q
		a0 = x
		a1 = pw
		goto m
	}
	px = 0
	HL = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[125])))
	HN = m.G5
	HO = m.Env.PyDict_SetItem(m, w, HM, HN)
	a = m.M
	if HO < px {
		aY = w
		aZ = Q
		a0 = x
		a1 = px
		goto m
	}
	py = 0
	HP = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[126])))
	HR = m.G5
	HS = m.Env.PyDict_SetItem(m, w, HQ, HR)
	a = m.M
	if HS < py {
		aY = w
		aZ = Q
		a0 = x
		a1 = py
		goto m
	}
	pz = 0
	HT = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[127])))
	HV = m.G5
	HW = m.Env.PyDict_SetItem(m, w, HU, HV)
	a = m.M
	if HW < pz {
		aY = w
		aZ = Q
		a0 = x
		a1 = pz
		goto m
	}
	ij = 0
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[128])))
	HZ = m.G5
	H0 = m.Env.PyDict_SetItem(m, w, HY, HZ)
	a = m.M
	if H0 < ij {
		aY = w
		aZ = Q
		a0 = x
		a1 = ij
		goto m
	}
	D = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if D == 0 {
		aY = w
		aZ = Q
		a0 = x
		a1 = ij
		goto m
	}
	pA = 0
	pB = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[120])))
	H2 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[129])))
	H3 = m.Env.PyDict_SetItem(m, D, H1, H2)
	a = m.M
	if H3 < pA {
		jR = pA
		goto ao
	}
	pC = 0
	pD = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[121])))
	H5 = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[129])))
	H6 = m.Env.PyDict_SetItem(m, D, H4, H5)
	a = m.M
	if H6 < pC {
		jR = pC
		goto ao
	}
	pE = 0
	pF = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[122])))
	H8 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[130])))
	H9 = m.Env.PyDict_SetItem(m, D, H7, H8)
	a = m.M
	if H9 < pE {
		jR = pE
		goto ao
	}
	pG = 0
	pH = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[123])))
	Ib = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[131])))
	Ic = m.Env.PyDict_SetItem(m, D, Ia, Ib)
	a = m.M
	if Ic < pG {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pG
		goto w
	}
	pI = 0
	pJ = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[124])))
	Ie = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[132])))
	If = m.Env.PyDict_SetItem(m, D, Id, Ie)
	a = m.M
	if If < pI {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pI
		goto w
	}
	pK = 0
	pL = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[125])))
	Ih = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[59])))
	Ii = m.Env.PyDict_SetItem(m, D, Ig, Ih)
	a = m.M
	if Ii < pK {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pK
		goto w
	}
	pM = 0
	pN = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[126])))
	Ik = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[61])))
	Il = m.Env.PyDict_SetItem(m, D, Ij, Ik)
	a = m.M
	if Il < pM {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pM
		goto w
	}
	pO = 0
	pP = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[127])))
	In = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[131])))
	Io = m.Env.PyDict_SetItem(m, D, Im, In)
	a = m.M
	if Io < pO {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pO
		goto w
	}
	pQ = 0
	pR = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[128])))
	Iq = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[133])))
	Ir = m.Env.PyDict_SetItem(m, D, Ip, Iq)
	a = m.M
	if Ir < pQ {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pQ
		goto w
	}
	pS = 0
	pT = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[134])))
	It = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[135])))
	Iu = m.Env.PyDict_SetItem(m, D, Is, It)
	a = m.M
	if Iu < pS {
		bS = w
		bT = D
		bU = Q
		bV = x
		bW = pS
		goto w
	}
	dU = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[136])))
	pU = 0
	Iw = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[64])))
	Ix = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[20])))
	Iy = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[137])))
	a9 = Fn9970(m, dU+784032, Iv, pU, Iw, Ix, Iy)
	a = m.M
	if a9 == pU {
		aj = w
		ak = D
		al = Q
		am = x
		goto d
	}
	Iz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+68)) = w
	pV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < pV {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = pV + 1
fE:
	*(*int32)(unsafe.Add(a, uint32(a9)+76)) = D
	pW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pW {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = pW + 1
fF:
	pX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < pX {
		goto bG
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pY
	if pY != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bG:
	pZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pZ {
		goto bH
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = p0
	if p0 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bH:
	IA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	IB = m.G9
	IC = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[138])))
	if IA != IB {
		goto fG
	}
	ID = m.Env.PyDict_SetItem(m, x, p1, a9)
	a = m.M
	p2 = ID
fH:
	p3 = 0
	if p3 <= p2 {
		goto fI
	}
	BY = 111
	BZ = a9
	B0 = p3
	goto bA
fG:
	IE = m.Env.PyObject_SetItem(m, x, p1, a9)
	a = m.M
	p2 = IE
	goto fH
fI:
	p4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < p4 {
		goto bI
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = p5
	if p5 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bI:
	p6 = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[23])))
	IG = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[116])))
	IH = m.G8
	cf = Fn9969(m, IH, IG, IF, x)
	a = m.M
	if cf == 0 {
		fl = 88
		fm = 0
		fn = x
		goto L
	}
	II = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	p7 = 0
	p8 = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[20])))
	IK = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[116])))
	IL = m.Env.PyDict_SetItem(m, IJ, IK, cf)
	a = m.M
	if !(p7 <= IL) {
		BY = 88
		BZ = cf
		B0 = p7
		goto bA
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < p9 {
		goto bJ
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = qa
	if qa != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bJ:
	qb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < qb {
		goto bK
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = qc
	if qc != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bK:
	IM = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[53])))
	ds = Fn9964(m, IN)
	a = m.M
	if ds == 0 {
		d = 1
		e = 143
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ds
	ab = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if ab == 0 {
		fl = 143
		fm = 0
		fn = ds
		goto L
	}
	qd = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < qd {
		goto bL
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = qe
	if qe != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bL:
	qf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < qf {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = qf + 1
fJ:
	E = Fn9966(m, ab)
	a = m.M
	if E == 0 {
		dt = 0
		cK = 143
		cL = dt
		cM = ab
		cN = dt
		cO = dt
		cP = ab
		cQ = dt
		cR = dt
		cS = dt
		goto I
	}
	qg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < qg {
		goto bM
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = qh
	if qh != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bM:
	qi = 143
	F = Fn9967(m, E)
	a = m.M
	if F == 0 {
		g8 = E
		g9 = qi
		ha = 0
		hb = ab
		goto W
	}
	ik = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[139])))
	IO = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[64])))
	IP = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[140])))
	u = Fn9968(m, F, E, qj, qj, IO, IP)
	a = m.M
	if u == 0 {
		g8 = E
		g9 = qi
		ha = F
		hb = ab
		goto W
	}
	if E == ab {
		goto fK
	}
	qk = 0
	IQ = m.G1
	IR = m.Env.PyDict_SetItemString(m, u, IQ+76538, ab)
	a = m.M
	if IR < qk {
		BI = ab
		BJ = qk
		goto bN
	}
fK:
	ql = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ql {
		goto bO
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = qm
	if qm != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bO:
	il = 0
	J = m.Env.PyList_New(m, il)
	a = m.M
	if J != 0 {
		goto fL
	}
	bS = u
	bT = E
	bU = 143
	bV = F
	bW = il
	goto w
bP:
	BN = 0
	BO = u
	BP = E
	BQ = BK
	BR = F
	BS = BN
	BT = BN
	BU = BL
	BV = BM
	goto en
bN:
	BK = 143
	BL = BI
	BM = BJ
	goto bP
fL:
	im = 146
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		jP = im
		jQ = il
		goto ap
	}
	qn = 0
	qo = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[141])))
	IT = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[142])))
	IU = m.Env.PyDict_SetItem(m, aN, IS, IT)
	a = m.M
	if IU < qn {
		dL = qn
		goto C
	}
	qp = 0
	qq = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[143])))
	IW = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[131])))
	IX = m.Env.PyDict_SetItem(m, aN, IV, IW)
	a = m.M
	if IX < qp {
		dL = qp
		goto C
	}
	qr = 0
	qs = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[144])))
	IZ = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[131])))
	I0 = m.Env.PyDict_SetItem(m, aN, IY, IZ)
	a = m.M
	if I0 < qr {
		dL = qr
		goto C
	}
	qt = 0
	qu = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[126])))
	I2 = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[61])))
	I3 = m.Env.PyDict_SetItem(m, aN, I1, I2)
	a = m.M
	if I3 < qt {
		dL = qt
		goto C
	}
	qv = 0
	qw = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[134])))
	I5 = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[135])))
	I6 = m.Env.PyDict_SetItem(m, aN, I4, I5)
	a = m.M
	if I6 < qv {
		dL = qv
		goto C
	}
	in = 0
	dV = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[145])))
	I8 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[64])))
	I9 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[20])))
	Ja = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[146])))
	aT = Fn9970(m, dV+784048, I7, in, I8, I9, Ja)
	a = m.M
	if aT == in {
		dL = in
		goto C
	}
	Jb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	Jc = m.Env.PyList_Append(m, J, aT)
	a = m.M
	Jd = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(aT)+64)) = io
	qx = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < qx {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = qx + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = aN
	dW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dW + 1
	if dW == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dW
	if dW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aq:
	Je = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Jf = m.G9
	Jg = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[138])))
	if Je != Jf {
		goto fN
	}
	Jh = m.Env.PyDict_SetItem(m, u, qy, aT)
	a = m.M
	qz = Jh
fO:
	if qz < 0 {
		e2 = im
		e3 = aT
		goto N
	}
	qA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < qA {
		goto bQ
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = qB
	if qB != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bQ:
	qC = 0
	dX = 159
	Jj = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[41])))
	cg = Fn9964(m, Jk)
	a = m.M
	if cg != 0 {
		goto fP
	}
	dY = 0
	g = u
	h = E
	i = dX
	j = dY
	k = F
	l = dY
	n = dY
	o = J
	p = dY
	q = dY
	r = qC
	goto b
bR:
	BH = 0
	e4 = u
	e5 = E
	e6 = BE
	e7 = F
	e8 = BF
	e9 = BH
	fa = J
	fb = BH
	fc = BG
	goto V
ap:
	BE = jP
	BF = 0
	BG = jQ
	goto bR
bS:
	jO = 0
	g = u
	h = E
	i = BA
	j = BB
	k = F
	l = BC
	n = jO
	o = J
	p = jO
	q = BD
	r = jO
	goto b
C:
	BA = im
	BB = aN
	BC = 0
	BD = dL
	goto bS
fN:
	Ji = m.Env.PyObject_SetItem(m, u, qy, aT)
	a = m.M
	qz = Ji
	goto fO
ar:
	jN = 0
	g = jF
	h = jG
	i = jH
	j = jN
	k = jI
	l = jJ
	n = jN
	o = jK
	p = jL
	q = jN
	r = jM
	goto b
N:
	Bz = 0
	jF = u
	jG = E
	jH = e2
	jI = F
	jJ = Bz
	jK = J
	jL = Bz
	jM = e3
	goto ar
fP:
	ac = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if ac == 0 {
		gr = 0
		g = u
		h = E
		i = dX
		j = gr
		k = F
		l = gr
		n = gr
		o = J
		p = gr
		q = cg
		r = qC
		goto b
	}
	qD = 0
	Jl = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[120])))
	Jn = m.G5
	Jo = m.Env.PyDict_SetItem(m, ac, Jm, Jn)
	a = m.M
	if Jo < qD {
		bn = qD
		goto o
	}
	qE = 0
	Jp = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[121])))
	Jr = m.G5
	Js = m.Env.PyDict_SetItem(m, ac, Jq, Jr)
	a = m.M
	if Js < qE {
		bn = qE
		goto o
	}
	qF = 0
	Jt = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[122])))
	Jv = m.G5
	Jw = m.Env.PyDict_SetItem(m, ac, Ju, Jv)
	a = m.M
	if Jw < qF {
		bn = qF
		goto o
	}
	qG = 0
	Jx = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[124])))
	Jz = m.G5
	JA = m.Env.PyDict_SetItem(m, ac, Jy, Jz)
	a = m.M
	if JA < qG {
		bn = qG
		goto o
	}
	qH = 0
	JB = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[123])))
	JD = m.G5
	JE = m.Env.PyDict_SetItem(m, ac, JC, JD)
	a = m.M
	if JE < qH {
		bn = qH
		goto o
	}
	qI = 0
	JF = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[125])))
	JH = m.G5
	JI = m.Env.PyDict_SetItem(m, ac, JG, JH)
	a = m.M
	if JI < qI {
		bn = qI
		goto o
	}
	qJ = 0
	JJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[126])))
	JL = m.G5
	JM = m.Env.PyDict_SetItem(m, ac, JK, JL)
	a = m.M
	if JM < qJ {
		bn = qJ
		goto o
	}
	qK = 0
	JN = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[127])))
	JP = m.G5
	JQ = m.Env.PyDict_SetItem(m, ac, JO, JP)
	a = m.M
	if JQ < qK {
		bn = qK
		goto o
	}
	ip = 0
	JR = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[128])))
	JT = m.G5
	JU = m.Env.PyDict_SetItem(m, ac, JS, JT)
	a = m.M
	if JU < ip {
		bn = ip
		goto o
	}
	R = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if R == 0 {
		bn = ip
		goto o
	}
	qL = 0
	qM = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[120])))
	JW = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[129])))
	JX = m.Env.PyDict_SetItem(m, R, JV, JW)
	a = m.M
	if JX < qL {
		aS = qL
		goto i
	}
	qN = 0
	qO = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[121])))
	JZ = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[129])))
	J0 = m.Env.PyDict_SetItem(m, R, JY, JZ)
	a = m.M
	if J0 < qN {
		aS = qN
		goto i
	}
	qP = 0
	qQ = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[122])))
	J2 = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[130])))
	J3 = m.Env.PyDict_SetItem(m, R, J1, J2)
	a = m.M
	if J3 < qP {
		aS = qP
		goto i
	}
	qR = 0
	qS = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[124])))
	J5 = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[132])))
	J6 = m.Env.PyDict_SetItem(m, R, J4, J5)
	a = m.M
	if J6 < qR {
		aS = qR
		goto i
	}
	qT = 0
	qU = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[123])))
	J8 = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[131])))
	J9 = m.Env.PyDict_SetItem(m, R, J7, J8)
	a = m.M
	if J9 < qT {
		aS = qT
		goto i
	}
	qV = 0
	qW = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[125])))
	Kb = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[148])))
	Kc = m.Env.PyDict_SetItem(m, R, Ka, Kb)
	a = m.M
	if Kc < qV {
		aS = qV
		goto i
	}
	qX = 0
	qY = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[126])))
	Ke = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[61])))
	Kf = m.Env.PyDict_SetItem(m, R, Kd, Ke)
	a = m.M
	if Kf < qX {
		aS = qX
		goto i
	}
	qZ = 0
	q0 = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[127])))
	Kh = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[131])))
	Ki = m.Env.PyDict_SetItem(m, R, Kg, Kh)
	a = m.M
	if Ki < qZ {
		aS = qZ
		goto i
	}
	q1 = 0
	q2 = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[128])))
	Kk = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[133])))
	Kl = m.Env.PyDict_SetItem(m, R, Kj, Kk)
	a = m.M
	if Kl < q1 {
		aS = q1
		goto i
	}
	q3 = 0
	q4 = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[149])))
	Kn = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[43])))
	Ko = m.Env.PyDict_SetItem(m, R, Km, Kn)
	a = m.M
	if Ko < q3 {
		aS = q3
		goto i
	}
	q5 = 0
	q6 = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[134])))
	Kq = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[135])))
	Kr = m.Env.PyDict_SetItem(m, R, Kp, Kq)
	a = m.M
	if Kr < q5 {
		aS = q5
		goto i
	}
	iq = 0
	dZ = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[150])))
	Kt = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[64])))
	Ku = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[20])))
	Kv = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[151])))
	bB = Fn9970(m, dZ+784064, Ks, iq, Kt, Ku, Kv)
	a = m.M
	if bB == iq {
		aS = iq
		goto i
	}
	Kw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+68)) = ac
	q7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < q7 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = q7 + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = R
	q8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < q8 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = q8 + 1
fR:
	q9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < q9 {
		goto bT
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ra
	if ra != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bT:
	rb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < rb {
		goto bU
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = rc
	if rc != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bB
	ch = Fn9965(m, cg, c+52, -2147483647)
	a = m.M
	rd = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < rd {
		goto bV
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = re
	if re != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bV:
	rf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < rf {
		goto bW
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = rg
	if rg != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bW:
	if ch == 0 {
		g7 = dX
		goto X
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Ky = m.G9
	Kz = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[152])))
	if Kx != Ky {
		goto fS
	}
	KA = m.Env.PyDict_SetItem(m, u, rh, ch)
	a = m.M
	ri = KA
fT:
	if ri < 0 {
		e2 = dX
		e3 = ch
		goto N
	}
	rj = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < rj {
		goto bX
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = rk
	if rk != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bX:
	ir = 0
	d0 = 175
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[41])))
	ci = Fn9964(m, KD)
	a = m.M
	if ci == ir {
		jP = d0
		jQ = ir
		goto ap
	}
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba != 0 {
		goto fU
	}
	BE = d0
	BF = ci
	BG = ir
	goto bR
bY:
	g = u
	h = E
	i = dX
	j = 0
	k = F
	l = Bw
	n = ac
	o = J
	p = Bx
	q = cg
	r = By
	goto b
o:
	Bv = 0
	Bw = Bv
	Bx = Bv
	By = bn
	goto bY
i:
	Bw = 0
	Bx = R
	By = aS
	goto bY
X:
	BK = g7
	BL = J
	BM = 0
	goto bP
fS:
	KB = m.Env.PyObject_SetItem(m, u, rh, ch)
	a = m.M
	ri = KB
	goto fT
fU:
	rl = 0
	rm = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[153])))
	KF = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[116])))
	KG = m.Env.PyDict_SetItem(m, ba, KE, KF)
	a = m.M
	if KG < rl {
		g6 = rl
		goto Y
	}
	rn = 0
	ro = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[149])))
	KI = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[43])))
	KJ = m.Env.PyDict_SetItem(m, ba, KH, KI)
	a = m.M
	if KJ < rn {
		g6 = rn
		goto Y
	}
	rp = 0
	rq = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[134])))
	KL = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[135])))
	KM = m.Env.PyDict_SetItem(m, ba, KK, KL)
	a = m.M
	if KM < rp {
		g6 = rp
		goto Y
	}
	is = 0
	d1 = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[150])))
	KO = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[64])))
	KP = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[20])))
	KQ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[154])))
	cj = Fn9970(m, d1+784080, KN, is, KO, KP, KQ)
	a = m.M
	if cj == is {
		g6 = is
		goto Y
	}
	KR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+76)) = ba
	d2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < d2 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = d2 + 1
	if d2 == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = d2
	if d2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cj
	ck = Fn9965(m, ci, c+52, -2147483647)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < rr {
		goto bZ
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = rs
	if rs != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bZ:
	rt = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < rt {
		goto b0
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ru
	if ru != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
b0:
	if ck == 0 {
		g7 = d0
		goto X
	}
	KS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	KT = m.G9
	KU = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[152])))
	if KS != KT {
		goto fV
	}
	KV = m.Env.PyDict_SetItem(m, u, rv, ck)
	a = m.M
	rw = KV
fW:
	if rw < 0 {
		e2 = d0
		e3 = ck
		goto N
	}
	rx = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < rx {
		goto b1
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ry
	if ry != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
b1:
	it = 0
	cl = 182
	KX = m.G1
	KY = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[30])))
	bo = Fn9964(m, KY)
	a = m.M
	if bo == it {
		jP = cl
		jQ = it
		goto ap
	}
	S = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if S != 0 {
		goto fX
	}
	rz = 0
	e4 = u
	e5 = E
	e6 = cl
	e7 = F
	e8 = rz
	e9 = rz
	fa = J
	fb = bo
	fc = it
	goto V
Y:
	BA = d0
	BB = ba
	BC = ci
	BD = g6
	goto bS
fV:
	KW = m.Env.PyObject_SetItem(m, u, rv, ck)
	a = m.M
	rw = KW
	goto fW
fX:
	rA = 0
	KZ = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[120])))
	K1 = m.G5
	K2 = m.Env.PyDict_SetItem(m, S, K0, K1)
	a = m.M
	if K2 < rA {
		bt = rA
		goto v
	}
	rB = 0
	K3 = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[121])))
	K5 = m.G5
	K6 = m.Env.PyDict_SetItem(m, S, K4, K5)
	a = m.M
	if K6 < rB {
		bt = rB
		goto v
	}
	rC = 0
	K7 = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[122])))
	K9 = m.G5
	La = m.Env.PyDict_SetItem(m, S, K8, K9)
	a = m.M
	if La < rC {
		bt = rC
		goto v
	}
	rD = 0
	Lb = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(Lb)+uint32(_consts[124])))
	Ld = m.G5
	Le = m.Env.PyDict_SetItem(m, S, Lc, Ld)
	a = m.M
	if Le < rD {
		bt = rD
		goto v
	}
	rE = 0
	Lf = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[123])))
	Lh = m.G5
	Li = m.Env.PyDict_SetItem(m, S, Lg, Lh)
	a = m.M
	if Li < rE {
		bt = rE
		goto v
	}
	rF = 0
	Lj = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[125])))
	Ll = m.G5
	Lm = m.Env.PyDict_SetItem(m, S, Lk, Ll)
	a = m.M
	if Lm < rF {
		bt = rF
		goto v
	}
	rG = 0
	Ln = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[126])))
	Lp = m.G5
	Lq = m.Env.PyDict_SetItem(m, S, Lo, Lp)
	a = m.M
	if Lq < rG {
		bt = rG
		goto v
	}
	rH = 0
	Lr = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[127])))
	Lt = m.G5
	Lu = m.Env.PyDict_SetItem(m, S, Ls, Lt)
	a = m.M
	if Lu < rH {
		bt = rH
		goto v
	}
	iu = 0
	Lv = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[128])))
	Lx = m.G5
	Ly = m.Env.PyDict_SetItem(m, S, Lw, Lx)
	a = m.M
	if Ly < iu {
		bt = iu
		goto v
	}
	L = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if L != 0 {
		goto fY
	}
	iv = 0
	g = u
	h = E
	i = cl
	j = iv
	k = F
	l = iv
	n = iv
	o = J
	p = bo
	q = S
	r = iu
	goto b
v:
	jE = 0
	g = u
	h = E
	i = cl
	j = jE
	k = F
	l = jE
	n = jE
	o = J
	p = bo
	q = S
	r = bt
	goto b
fY:
	rI = 0
	rJ = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[153])))
	LA = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[155])))
	LB = m.Env.PyDict_SetItem(m, L, Lz, LA)
	a = m.M
	if LB < rI {
		aM = rI
		goto g
	}
	rK = 0
	rL = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[120])))
	LD = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[129])))
	LE = m.Env.PyDict_SetItem(m, L, LC, LD)
	a = m.M
	if LE < rK {
		aM = rK
		goto g
	}
	rM = 0
	rN = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[121])))
	LG = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[129])))
	LH = m.Env.PyDict_SetItem(m, L, LF, LG)
	a = m.M
	if LH < rM {
		aM = rM
		goto g
	}
	rO = 0
	rP = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[122])))
	LJ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[130])))
	LK = m.Env.PyDict_SetItem(m, L, LI, LJ)
	a = m.M
	if LK < rO {
		aM = rO
		goto g
	}
	rQ = 0
	rR = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[124])))
	LM = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[132])))
	LN = m.Env.PyDict_SetItem(m, L, LL, LM)
	a = m.M
	if LN < rQ {
		aM = rQ
		goto g
	}
	rS = 0
	rT = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[123])))
	LP = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[131])))
	LQ = m.Env.PyDict_SetItem(m, L, LO, LP)
	a = m.M
	if LQ < rS {
		aM = rS
		goto g
	}
	rU = 0
	rV = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[125])))
	LS = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[148])))
	LT = m.Env.PyDict_SetItem(m, L, LR, LS)
	a = m.M
	if LT < rU {
		aM = rU
		goto g
	}
	rW = 0
	rX = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[126])))
	LV = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[61])))
	LW = m.Env.PyDict_SetItem(m, L, LU, LV)
	a = m.M
	if LW < rW {
		aM = rW
		goto g
	}
	rY = 0
	rZ = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[127])))
	LY = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[131])))
	LZ = m.Env.PyDict_SetItem(m, L, LX, LY)
	a = m.M
	if LZ < rY {
		aM = rY
		goto g
	}
	r0 = 0
	r1 = m.G1
	L0 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[128])))
	L3 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[133])))
	L5 = m.Env.PyDict_SetItem(m, L, L0, L3)
	a = m.M
	if L5 < r0 {
		aM = r0
		goto g
	}
	r2 = 0
	r3 = m.G1
	L7 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[149])))
	Ma = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[43])))
	Mb = m.Env.PyDict_SetItem(m, L, L7, Ma)
	a = m.M
	if Mb < r2 {
		aM = r2
		goto g
	}
	r4 = 0
	r5 = m.G1
	Mc = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[134])))
	Md = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[135])))
	Me = m.Env.PyDict_SetItem(m, L, Mc, Md)
	a = m.M
	if Me < r4 {
		aM = r4
		goto g
	}
	iw = 0
	d3 = m.G1
	Mf = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[150])))
	Mg = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[64])))
	Mh = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[20])))
	Mi = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[156])))
	bp = Fn9970(m, d3+784096, Mf, iw, Mg, Mh, Mi)
	a = m.M
	if bp == iw {
		aM = iw
		goto g
	}
	Mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	Mk = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bp)+64)) = ix
	r6 = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < r6 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = r6 + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(bp)+68)) = S
	r7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < r7 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = r7 + 1
f0:
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = L
	r8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < r8 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = r8 + 1
f1:
	r9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < r9 {
		goto b2
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = sa
	if sa != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b2:
	sb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < sb {
		goto b3
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = sc
	if sc != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bp
	cm = Fn9965(m, bo, c+52, -2147483647)
	a = m.M
	sd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < sd {
		goto b4
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = se
	if se != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b4:
	sf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < sf {
		goto b5
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = sg
	if sg != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b5:
	if cm == 0 {
		g7 = cl
		goto X
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Mm = m.G9
	Mn = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[152])))
	if Ml != Mm {
		goto f2
	}
	Mo = m.Env.PyDict_SetItem(m, u, sh, cm)
	a = m.M
	si = Mo
f3:
	if si < 0 {
		e2 = cl
		e3 = cm
		goto N
	}
	sj = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < sj {
		goto b6
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = sk
	if sk != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
b6:
	sl = 0
	d4 = 200
	Mq = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[30])))
	cn = Fn9964(m, Mr)
	a = m.M
	if cn != 0 {
		goto f4
	}
	iy = 0
	e4 = u
	e5 = E
	e6 = d4
	e7 = F
	e8 = iy
	e9 = iy
	fa = J
	fb = iy
	fc = sl
	goto V
g:
	Bu = 0
	g = u
	h = E
	i = cl
	j = L
	k = F
	l = Bu
	n = Bu
	o = J
	p = bo
	q = S
	r = aM
	goto b
f2:
	Mp = m.Env.PyObject_SetItem(m, u, sh, cm)
	a = m.M
	si = Mp
	goto f3
f4:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto f5
	}
	Bs = 0
	Bt = sl
f6:
	e4 = u
	e5 = E
	e6 = d4
	e7 = F
	e8 = Bs
	e9 = cn
	fa = J
	fb = 0
	fc = Bt
	goto V
f5:
	sm = 0
	Ms = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[122])))
	Mu = m.G5
	Mv = m.Env.PyDict_SetItem(m, aO, Mt, Mu)
	a = m.M
	if Mv < sm {
		g5 = sm
		goto Z
	}
	sn = 0
	Mw = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[124])))
	My = m.G5
	Mz = m.Env.PyDict_SetItem(m, aO, Mx, My)
	a = m.M
	if Mz < sn {
		g5 = sn
		goto Z
	}
	iz = 0
	MA = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(MA)+uint32(_consts[127])))
	MC = m.G5
	MD = m.Env.PyDict_SetItem(m, aO, MB, MC)
	a = m.M
	if MD < iz {
		g5 = iz
		goto Z
	}
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		g5 = iz
		goto Z
	}
	so = 0
	sp = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[122])))
	MF = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[130])))
	MG = m.Env.PyDict_SetItem(m, aD, ME, MF)
	a = m.M
	if MG < so {
		dK = so
		goto D
	}
	sq = 0
	sr = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[124])))
	MI = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[132])))
	MJ = m.Env.PyDict_SetItem(m, aD, MH, MI)
	a = m.M
	if MJ < sq {
		dK = sq
		goto D
	}
	ss = 0
	st = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[127])))
	ML = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[131])))
	MM = m.Env.PyDict_SetItem(m, aD, MK, ML)
	a = m.M
	if MM < ss {
		dK = ss
		goto D
	}
	su = 0
	sv = m.G1
	MN = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[149])))
	MO = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[43])))
	MP = m.Env.PyDict_SetItem(m, aD, MN, MO)
	a = m.M
	if MP < su {
		dK = su
		goto D
	}
	sw = 0
	sx = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[134])))
	MR = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[158])))
	MS = m.Env.PyDict_SetItem(m, aD, MQ, MR)
	a = m.M
	if MS < sw {
		dK = sw
		goto D
	}
	iA = 0
	d5 = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[159])))
	MU = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[64])))
	MV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[20])))
	MW = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[160])))
	bC = Fn9970(m, d5+784112, MT, iA, MU, MV, MW)
	a = m.M
	if bC == iA {
		dK = iA
		goto D
	}
	MX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+68)) = aO
	sy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sy {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = sy + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = aD
	sz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < sz {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = sz + 1
f8:
	sA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sA {
		goto b7
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sB
	if sB != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
b7:
	sC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < sC {
		goto b8
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = sD
	if sD != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bC
	co = Fn9965(m, cn, c+52, -2147483647)
	a = m.M
	sE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < sE {
		goto b9
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = sF
	if sF != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b9:
	sG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sG {
		goto ca
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = sH
	if sH != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ca:
	if co == 0 {
		g7 = d4
		goto X
	}
	MY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	MZ = m.G9
	M0 = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[161])))
	if MY != MZ {
		goto f9
	}
	M1 = m.Env.PyDict_SetItem(m, u, sI, co)
	a = m.M
	sJ = M1
ga:
	if sJ < 0 {
		e2 = d4
		e3 = co
		goto N
	}
	sK = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < sK {
		goto cb
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = sL
	if sL != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cb:
	M3 = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[139])))
	bD = Fn9969(m, F, M4, E, u)
	a = m.M
	if bD != 0 {
		goto gb
	}
	BI = J
	BJ = 0
	goto bN
Z:
	Bs = aO
	Bt = g5
	goto f6
D:
	Br = 0
	g = u
	h = E
	i = d4
	j = aD
	k = F
	l = aO
	n = cn
	o = J
	p = Br
	q = dK
	r = Br
	goto b
f9:
	M2 = m.Env.PyObject_SetItem(m, u, sI, co)
	a = m.M
	sJ = M2
	goto ga
gb:
	M5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	Fn9971(m, J, bD)
	a = m.M
	sM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < sM {
		goto cc
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = sN
	if sN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cc:
	sO = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[20])))
	M7 = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[139])))
	M8 = m.Env.PyDict_SetItem(m, M6, M7, bD)
	a = m.M
	if 0 <= M8 {
		goto gc
	}
	eX = u
	eY = E
	eZ = 143
	e0 = F
	e1 = bD
aa:
	Bg = 0
	gW = eX
	gX = eY
	gY = eZ
	gZ = e0
	g0 = Bg
	g1 = Bg
	g2 = e1
at:
	Bh = 0
	fp = gW
	fq = gX
	fr = gY
	fs = gZ
	ft = g0
	fu = Bh
	fv = g1
	fw = Bh
	fx = g2
	goto K
cd:
	hh = y
	hi = A
	hj = gu
	hk = 0
	hl = Bo
	hm = Bp
	hn = Bq
	ho = 0
	hp = s
	goto U
ce:
	hh = y
	hi = A
	hj = gu
	hk = Bl
	hl = Bm
	hm = cp
	hn = Bn
	ho = ae
	hp = s
	goto U
p:
	Bk = 0
	Bl = bm
	Bm = Bk
	Bn = Bk
	goto ce
j:
	Bl = aR
	Bm = 0
	Bn = T
	goto ce
cf:
	g4 = 0
	hh = y
	hi = A
	hj = Bi
	hk = g4
	hl = g4
	hm = g4
	hn = Bj
	ho = g4
	hp = s
	goto U
ab:
	Bi = g3
	Bj = 0
	goto cf
gc:
	sP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < sP {
		goto cg
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = sQ
	if sQ != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cg:
	sR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < sR {
		goto ch
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = sS
	if sS != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ch:
	sT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < sT {
		goto ci
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = sU
	if sU != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ci:
	sV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < sV {
		goto cj
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = sW
	if sW != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cj:
	M9 = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(M9)+uint32(_consts[139])))
	du = Fn9964(m, Na)
	a = m.M
	if du == 0 {
		d = 1
		e = 219
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = du
	sX = 219
	ad = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if ad == 0 {
		sY = 0
		g8 = du
		g9 = sX
		ha = sY
		hb = sY
		goto W
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < sZ {
		goto ck
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = s0
	if s0 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
ck:
	s1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < s1 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = s1 + 1
gd:
	y = Fn9966(m, ad)
	a = m.M
	if y == 0 {
		g8 = ad
		g9 = sX
		ha = ad
		hb = 0
		goto W
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < s2 {
		goto cl
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = s3
	if s3 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cl:
	s4 = 0
	A = Fn9967(m, y)
	a = m.M
	if A == 0 {
		gs = 0
		fd = y
		fe = 219
		ff = ad
		fg = gs
		fh = gs
		fi = gs
		fj = s4
		fk = gs
		goto M
	}
	iB = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[162])))
	Nb = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[64])))
	Nc = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[163])))
	s = Fn9968(m, A, y, s5, s5, Nb, Nc)
	a = m.M
	if s == 0 {
		gt = 0
		fp = y
		fq = A
		fr = 219
		fs = ad
		ft = gt
		fu = gt
		fv = gt
		fw = s4
		fx = gt
		goto K
	}
	if y == ad {
		goto ge
	}
	s6 = 0
	Nd = m.G1
	Ne = m.Env.PyDict_SetItemString(m, s, Nd+76538, ad)
	a = m.M
	if !(s6 <= Ne) {
		iC = 0
		fp = y
		fq = A
		fr = 219
		fs = ad
		ft = iC
		fu = iC
		fv = iC
		fw = s6
		fx = s
		goto K
	}
ge:
	s7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < s7 {
		goto cm
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = s8
	if s8 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cm:
	gu = 225
	Nf = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[41])))
	cp = Fn9964(m, Ng)
	a = m.M
	if cp == 0 {
		iD = 0
		Bo = iD
		Bp = iD
		Bq = iD
		goto cd
	}
	ae = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if ae == 0 {
		s9 = 0
		Bo = s9
		Bp = cp
		Bq = s9
		goto cd
	}
	ta = 0
	Nh = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[120])))
	Nj = m.G5
	Nk = m.Env.PyDict_SetItem(m, ae, Ni, Nj)
	a = m.M
	if Nk < ta {
		bm = ta
		goto p
	}
	tb = 0
	Nl = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[121])))
	Nn = m.G5
	No = m.Env.PyDict_SetItem(m, ae, Nm, Nn)
	a = m.M
	if No < tb {
		bm = tb
		goto p
	}
	tc = 0
	Np = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[122])))
	Nr = m.G5
	Ns = m.Env.PyDict_SetItem(m, ae, Nq, Nr)
	a = m.M
	if Ns < tc {
		bm = tc
		goto p
	}
	td = 0
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[124])))
	Nv = m.G5
	Nw = m.Env.PyDict_SetItem(m, ae, Nu, Nv)
	a = m.M
	if Nw < td {
		bm = td
		goto p
	}
	te = 0
	Nx = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[123])))
	Nz = m.G5
	NA = m.Env.PyDict_SetItem(m, ae, Ny, Nz)
	a = m.M
	if NA < te {
		bm = te
		goto p
	}
	tf = 0
	NB = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[125])))
	ND = m.G5
	NE = m.Env.PyDict_SetItem(m, ae, NC, ND)
	a = m.M
	if NE < tf {
		bm = tf
		goto p
	}
	tg = 0
	NF = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[126])))
	NH = m.G5
	NI = m.Env.PyDict_SetItem(m, ae, NG, NH)
	a = m.M
	if NI < tg {
		bm = tg
		goto p
	}
	th = 0
	NJ = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)+uint32(_consts[127])))
	NL = m.G5
	NM = m.Env.PyDict_SetItem(m, ae, NK, NL)
	a = m.M
	if NM < th {
		bm = th
		goto p
	}
	iE = 0
	NN = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[128])))
	NP = m.G5
	NQ = m.Env.PyDict_SetItem(m, ae, NO, NP)
	a = m.M
	if NQ < iE {
		bm = iE
		goto p
	}
	T = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if T == 0 {
		bm = iE
		goto p
	}
	ti = 0
	tj = m.G1
	NR = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[120])))
	NS = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[129])))
	NT = m.Env.PyDict_SetItem(m, T, NR, NS)
	a = m.M
	if NT < ti {
		aR = ti
		goto j
	}
	tk = 0
	tl = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[121])))
	NV = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[129])))
	NW = m.Env.PyDict_SetItem(m, T, NU, NV)
	a = m.M
	if NW < tk {
		aR = tk
		goto j
	}
	tm = 0
	tn = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[122])))
	NY = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[130])))
	NZ = m.Env.PyDict_SetItem(m, T, NX, NY)
	a = m.M
	if NZ < tm {
		aR = tm
		goto j
	}
	to = 0
	tp = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[124])))
	N1 = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[132])))
	N2 = m.Env.PyDict_SetItem(m, T, N0, N1)
	a = m.M
	if N2 < to {
		aR = to
		goto j
	}
	tq = 0
	tr = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[123])))
	N4 = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[131])))
	N5 = m.Env.PyDict_SetItem(m, T, N3, N4)
	a = m.M
	if N5 < tq {
		aR = tq
		goto j
	}
	ts = 0
	tt = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[125])))
	N7 = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[148])))
	N8 = m.Env.PyDict_SetItem(m, T, N6, N7)
	a = m.M
	if N8 < ts {
		aR = ts
		goto j
	}
	tu = 0
	tv = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[126])))
	Oa = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[61])))
	Ob = m.Env.PyDict_SetItem(m, T, N9, Oa)
	a = m.M
	if Ob < tu {
		aR = tu
		goto j
	}
	tw = 0
	tx = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[127])))
	Od = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[131])))
	Oe = m.Env.PyDict_SetItem(m, T, Oc, Od)
	a = m.M
	if Oe < tw {
		aR = tw
		goto j
	}
	ty = 0
	tz = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[128])))
	Og = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[133])))
	Oh = m.Env.PyDict_SetItem(m, T, Of, Og)
	a = m.M
	if Oh < ty {
		aR = ty
		goto j
	}
	tA = 0
	tB = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[149])))
	Oj = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[43])))
	Ok = m.Env.PyDict_SetItem(m, T, Oi, Oj)
	a = m.M
	if Ok < tA {
		aR = tA
		goto j
	}
	tC = 0
	tD = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[134])))
	Om = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[135])))
	On = m.Env.PyDict_SetItem(m, T, Ol, Om)
	a = m.M
	if On < tC {
		aR = tC
		goto j
	}
	iF = 0
	d6 = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[164])))
	Op = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[64])))
	Oq = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[20])))
	Or = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[165])))
	bE = Fn9970(m, d6+784128, Oo, iF, Op, Oq, Or)
	a = m.M
	if bE == iF {
		aR = iF
		goto j
	}
	Os = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+68)) = ae
	tE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < tE {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = tE + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = T
	tF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < tF {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = tF + 1
gg:
	tG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < tG {
		goto cn
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = tH
	if tH != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cn:
	tI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < tI {
		goto co
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = tJ
	if tJ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bE
	cq = Fn9965(m, cp, c+52, -2147483647)
	a = m.M
	tK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < tK {
		goto cp
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = tL
	if tL != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cp:
	tM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < tM {
		goto cq
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = tN
	if tN != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cq:
	if cq == 0 {
		g3 = gu
		goto ab
	}
	Ot = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Ou = m.G9
	Ov = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[152])))
	if Ot != Ou {
		goto gh
	}
	Ow = m.Env.PyDict_SetItem(m, s, tO, cq)
	a = m.M
	tP = Ow
gi:
	if tP < 0 {
		eX = y
		eY = A
		eZ = gu
		e0 = cq
		e1 = s
		goto aa
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < tQ {
		goto cr
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = tR
	if tR != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cr:
	tS = 0
	d7 = 241
	Oy = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[41])))
	cr = Fn9964(m, Oz)
	a = m.M
	if cr != 0 {
		goto gj
	}
	tT = 0
	gW = y
	gX = A
	gY = d7
	gZ = tS
	g0 = tT
	g1 = tT
	g2 = s
	goto at
gh:
	Ox = m.Env.PyObject_SetItem(m, s, tO, cq)
	a = m.M
	tP = Ox
	goto gi
gj:
	bb = m.Env.PyDict_New(m)
	a = m.M
	if bb == 0 {
		gT = d7
		gU = cr
		gV = tS
		goto ac
	}
	tU = 0
	tV = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[153])))
	OB = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[116])))
	OC = m.Env.PyDict_SetItem(m, bb, OA, OB)
	a = m.M
	if OC < tU {
		gR = tU
		goto ad
	}
	tW = 0
	tX = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[149])))
	OE = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[43])))
	OF = m.Env.PyDict_SetItem(m, bb, OD, OE)
	a = m.M
	if OF < tW {
		gR = tW
		goto ad
	}
	tY = 0
	tZ = m.G1
	OG = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[134])))
	OH = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[135])))
	OI = m.Env.PyDict_SetItem(m, bb, OG, OH)
	a = m.M
	if OI < tY {
		gR = tY
		goto ad
	}
	iG = 0
	d8 = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[164])))
	OK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[64])))
	OL = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[20])))
	OM = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[166])))
	cs = Fn9970(m, d8+784144, OJ, iG, OK, OL, OM)
	a = m.M
	if cs == iG {
		gR = iG
		goto ad
	}
	ON = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+76)) = bb
	d9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < d9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = d9 + 1
	if d9 == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = d9
	if d9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cs
	ct = Fn9965(m, cr, c+52, -2147483647)
	a = m.M
	t0 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < t0 {
		goto cs
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = t1
	if t1 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cs:
	t2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < t2 {
		goto ct
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = t3
	if t3 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ct:
	if ct == 0 {
		g3 = d7
		goto ab
	}
	OO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	OP = m.G9
	OQ = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[152])))
	if OO != OP {
		goto gk
	}
	OR = m.Env.PyDict_SetItem(m, s, t4, ct)
	a = m.M
	t5 = OR
gl:
	if t5 < 0 {
		eX = y
		eY = A
		eZ = d7
		e0 = ct
		e1 = s
		goto aa
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < t6 {
		goto cu
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = t7
	if t7 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cu:
	aE = 248
	C = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if C == 0 {
		g3 = aE
		goto ab
	}
	t8 = 0
	OT = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[120])))
	OV = m.G5
	OW = m.Env.PyDict_SetItem(m, C, OU, OV)
	a = m.M
	if OW < t8 {
		gT = aE
		gU = t8
		gV = C
		goto ac
	}
	t9 = 0
	OX = m.G1
	OY = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[121])))
	OZ = m.G5
	O0 = m.Env.PyDict_SetItem(m, C, OY, OZ)
	a = m.M
	if O0 < t9 {
		gT = aE
		gU = t9
		gV = C
		goto ac
	}
	ua = 0
	O1 = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[122])))
	O3 = m.G5
	O4 = m.Env.PyDict_SetItem(m, C, O2, O3)
	a = m.M
	if O4 < ua {
		gT = aE
		gU = ua
		gV = C
		goto ac
	}
	ub = 0
	O5 = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)+uint32(_consts[124])))
	O7 = m.G5
	O8 = m.Env.PyDict_SetItem(m, C, O6, O7)
	a = m.M
	if O8 < ub {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = ub
		aB = s
		goto f
	}
	uc = 0
	O9 = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[123])))
	Pb = m.G5
	Pc = m.Env.PyDict_SetItem(m, C, Pa, Pb)
	a = m.M
	if Pc < uc {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = uc
		aB = s
		goto f
	}
	ud = 0
	Pd = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[125])))
	Pf = m.G5
	Pg = m.Env.PyDict_SetItem(m, C, Pe, Pf)
	a = m.M
	if Pg < ud {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = ud
		aB = s
		goto f
	}
	ue = 0
	Ph = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[126])))
	Pj = m.G5
	Pk = m.Env.PyDict_SetItem(m, C, Pi, Pj)
	a = m.M
	if Pk < ue {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = ue
		aB = s
		goto f
	}
	uf = 0
	Pl = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[127])))
	Pn = m.G5
	Po = m.Env.PyDict_SetItem(m, C, Pm, Pn)
	a = m.M
	if Po < uf {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = uf
		aB = s
		goto f
	}
	iH = 0
	Pp = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[128])))
	Pr = m.G5
	Ps = m.Env.PyDict_SetItem(m, C, Pq, Pr)
	a = m.M
	if Ps < iH {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = iH
		aB = s
		goto f
	}
	N = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if N == 0 {
		aw = y
		ax = A
		ay = aE
		az = C
		aA = iH
		aB = s
		goto f
	}
	ug = 0
	uh = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[153])))
	Pu = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[155])))
	Pv = m.Env.PyDict_SetItem(m, N, Pt, Pu)
	a = m.M
	if Pv < ug {
		aL = ug
		goto h
	}
	ui = 0
	uj = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[120])))
	Px = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[129])))
	Py = m.Env.PyDict_SetItem(m, N, Pw, Px)
	a = m.M
	if Py < ui {
		aL = ui
		goto h
	}
	uk = 0
	ul = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[121])))
	PA = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[129])))
	PB = m.Env.PyDict_SetItem(m, N, Pz, PA)
	a = m.M
	if PB < uk {
		aL = uk
		goto h
	}
	um = 0
	un = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[122])))
	PD = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[130])))
	PE = m.Env.PyDict_SetItem(m, N, PC, PD)
	a = m.M
	if PE < um {
		aL = um
		goto h
	}
	uo = 0
	up = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[124])))
	PG = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[132])))
	PH = m.Env.PyDict_SetItem(m, N, PF, PG)
	a = m.M
	if PH < uo {
		aL = uo
		goto h
	}
	uq = 0
	ur = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[123])))
	PJ = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[131])))
	PK = m.Env.PyDict_SetItem(m, N, PI, PJ)
	a = m.M
	if PK < uq {
		aL = uq
		goto h
	}
	us = 0
	ut = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[125])))
	PM = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[148])))
	PN = m.Env.PyDict_SetItem(m, N, PL, PM)
	a = m.M
	if PN < us {
		aL = us
		goto h
	}
	uu = 0
	uv = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[126])))
	PP = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[61])))
	PQ = m.Env.PyDict_SetItem(m, N, PO, PP)
	a = m.M
	if PQ < uu {
		aL = uu
		goto h
	}
	uw = 0
	ux = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[127])))
	PS = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[131])))
	PT = m.Env.PyDict_SetItem(m, N, PR, PS)
	a = m.M
	if PT < uw {
		aL = uw
		goto h
	}
	uy = 0
	uz = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[128])))
	PV = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[133])))
	PW = m.Env.PyDict_SetItem(m, N, PU, PV)
	a = m.M
	if PW < uy {
		aL = uy
		goto h
	}
	uA = 0
	uB = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[149])))
	PY = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[43])))
	PZ = m.Env.PyDict_SetItem(m, N, PX, PY)
	a = m.M
	if PZ < uA {
		aL = uA
		goto h
	}
	uC = 0
	uD = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[134])))
	P1 = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[135])))
	P2 = m.Env.PyDict_SetItem(m, N, P0, P1)
	a = m.M
	if P2 < uC {
		aL = uC
		goto h
	}
	iI = 0
	ea = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[164])))
	P4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[64])))
	P5 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[20])))
	P6 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[167])))
	aU = Fn9970(m, ea+784160, P3, iI, P4, P5, P6)
	a = m.M
	if aU == iI {
		aL = iI
		goto h
	}
	P7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	P8 = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aU)+64)) = iJ
	uE = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < uE {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = uE + 1
gm:
	*(*int32)(unsafe.Add(a, uint32(aU)+68)) = C
	uF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < uF {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = uF + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = N
	uG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < uG {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = uG + 1
gp:
	uH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < uH {
		goto cv
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = uI
	if uI != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cv:
	uJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < uJ {
		goto cw
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = uK
	if uK != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cw:
	P9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Qa = m.G9
	Qb = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[152])))
	if P9 != Qa {
		goto gq
	}
	Qc = m.Env.PyDict_SetItem(m, s, uL, aU)
	a = m.M
	uM = Qc
gr:
	uN = 0
	if uN <= uM {
		goto gs
	}
	gW = y
	gX = A
	gY = aE
	gZ = uN
	g0 = 0
	g1 = aU
	g2 = s
	goto at
ac:
	eW = 0
	g = y
	h = A
	i = gT
	j = gU
	k = gV
	l = eW
	n = eW
	o = eW
	p = eW
	q = eW
	r = s
	goto b
ad:
	gS = 0
	g = y
	h = A
	i = d7
	j = cr
	k = gR
	l = gS
	n = gS
	o = bb
	p = gS
	q = gS
	r = s
	goto b
gk:
	OS = m.Env.PyObject_SetItem(m, s, t4, ct)
	a = m.M
	t5 = OS
	goto gl
f:
	Bf = 0
	jF = aw
	jG = ax
	jH = ay
	jI = az
	jJ = Bf
	jK = aA
	jL = Bf
	jM = aB
	goto ar
h:
	gQ = 0
	g = y
	h = A
	i = aE
	j = N
	k = C
	l = gQ
	n = gQ
	o = aL
	p = gQ
	q = gQ
	r = s
	goto b
gq:
	Qd = m.Env.PyObject_SetItem(m, s, uL, aU)
	a = m.M
	uM = Qd
	goto gr
gs:
	uO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < uO {
		goto cx
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = uP
	if uP != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cx:
	gv = 265
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		g3 = gv
		goto ab
	}
	uQ = 0
	Qe = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[122])))
	Qg = m.G5
	Qh = m.Env.PyDict_SetItem(m, aP, Qf, Qg)
	a = m.M
	if Qh < uQ {
		gP = uQ
		goto ae
	}
	uR = 0
	Qi = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(Qi)+uint32(_consts[124])))
	Qk = m.G5
	Ql = m.Env.PyDict_SetItem(m, aP, Qj, Qk)
	a = m.M
	if Ql < uR {
		gP = uR
		goto ae
	}
	iK = 0
	Qm = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[127])))
	Qo = m.G5
	Qp = m.Env.PyDict_SetItem(m, aP, Qn, Qo)
	a = m.M
	if Qp < iK {
		gP = iK
		goto ae
	}
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		gP = iK
		goto ae
	}
	uS = 0
	uT = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[122])))
	Qr = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[130])))
	Qs = m.Env.PyDict_SetItem(m, aF, Qq, Qr)
	a = m.M
	if Qs < uS {
		dJ = uS
		goto E
	}
	uU = 0
	uV = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[124])))
	Qu = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[132])))
	Qv = m.Env.PyDict_SetItem(m, aF, Qt, Qu)
	a = m.M
	if Qv < uU {
		dJ = uU
		goto E
	}
	uW = 0
	uX = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[127])))
	Qx = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[131])))
	Qy = m.Env.PyDict_SetItem(m, aF, Qw, Qx)
	a = m.M
	if Qy < uW {
		dJ = uW
		goto E
	}
	uY = 0
	uZ = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[149])))
	QA = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[43])))
	QB = m.Env.PyDict_SetItem(m, aF, Qz, QA)
	a = m.M
	if QB < uY {
		dJ = uY
		goto E
	}
	u0 = 0
	u1 = m.G1
	QC = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[134])))
	QD = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[158])))
	QE = m.Env.PyDict_SetItem(m, aF, QC, QD)
	a = m.M
	if QE < u0 {
		dJ = u0
		goto E
	}
	iL = 0
	eb = m.G1
	QF = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[168])))
	QG = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[64])))
	QH = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[20])))
	QI = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[169])))
	bc = Fn9970(m, eb+784176, QF, iL, QG, QH, QI)
	a = m.M
	if bc == iL {
		dJ = iL
		goto E
	}
	QJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+68)) = aP
	u2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < u2 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = u2 + 1
gt:
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = aF
	u3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < u3 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = u3 + 1
gu:
	u4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < u4 {
		goto cy
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = u5
	if u5 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cy:
	u6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < u6 {
		goto cz
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = u7
	if u7 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cz:
	QK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	QL = m.G9
	QM = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[161])))
	if QK != QL {
		goto gv
	}
	QN = m.Env.PyDict_SetItem(m, s, u8, bc)
	a = m.M
	u9 = QN
gw:
	if 0 <= u9 {
		goto gx
	}
	dv = 0
	g = y
	h = A
	i = gv
	j = dv
	k = bc
	l = dv
	n = dv
	o = dv
	p = dv
	q = dv
	r = s
	goto b
ae:
	gW = y
	gX = A
	gY = gv
	gZ = gP
	g0 = 0
	g1 = aP
	g2 = s
	goto at
E:
	gO = 0
	g = y
	h = A
	i = gv
	j = aF
	k = dJ
	l = gO
	n = gO
	o = gO
	p = aP
	q = gO
	r = s
	goto b
gv:
	QO = m.Env.PyObject_SetItem(m, s, u8, bc)
	a = m.M
	u9 = QO
	goto gw
gx:
	va = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < va {
		goto cA
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = vb
	if vb != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cA:
	QP = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(QP)+uint32(_consts[162])))
	cu = Fn9969(m, A, QQ, y, s)
	a = m.M
	if cu == 0 {
		Bi = 219
		Bj = 0
		goto cf
	}
	QR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	vc = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[20])))
	QT = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[162])))
	QU = m.Env.PyDict_SetItem(m, QS, QT, cu)
	a = m.M
	if !(0 <= QU) {
		eX = y
		eY = A
		eZ = 219
		e0 = cu
		e1 = s
		goto aa
	}
	vd = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < vd {
		goto cB
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ve
	if ve != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cB:
	vf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < vf {
		goto cC
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = vg
	if vg != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cC:
	vh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < vh {
		goto cD
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = vi
	if vi != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cD:
	vj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < vj {
		goto cE
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = vk
	if vk != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cE:
	QV = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[139])))
	dw = Fn9964(m, QW)
	a = m.M
	if dw == 0 {
		d = 1
		e = 276
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dw
	vl = 0
	vm = 276
	af = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if af == 0 {
		ec = 0
		fd = dw
		fe = vm
		ff = vl
		fg = ec
		fh = ec
		fi = ec
		fj = ec
		fk = ec
		goto M
	}
	vn = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < vn {
		goto cF
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = vo
	if vo != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
cF:
	vp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < vp {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = vp + 1
gy:
	z = Fn9966(m, af)
	a = m.M
	if z == 0 {
		cv = 0
		g = af
		h = af
		i = vm
		j = cv
		k = vl
		l = cv
		n = cv
		o = cv
		p = cv
		q = cv
		r = cv
		goto b
	}
	vq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < vq {
		goto cG
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = vr
	if vr != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cG:
	B = Fn9967(m, z)
	a = m.M
	if B == 0 {
		iM = 0
		bu = af
		bv = 276
		bw = iM
		bx = iM
		by = iM
		bz = z
		goto u
	}
	vs = 0
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[170])))
	QX = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[64])))
	f = Fn9968(m, B, z, vu, vu, QX, vs)
	a = m.M
	if f == 0 {
		dx = 0
		g = B
		h = af
		i = 276
		j = dx
		k = dx
		l = dx
		n = dx
		o = vs
		p = dx
		q = dx
		r = z
		goto b
	}
	if z == af {
		goto gz
	}
	vv = 0
	QY = m.G1
	QZ = m.Env.PyDict_SetItemString(m, f, QY+76538, af)
	a = m.M
	if !(vv <= QZ) {
		aw = B
		ax = af
		ay = 276
		az = f
		aA = vv
		aB = z
		goto f
	}
gz:
	vw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < vw {
		goto cH
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = vx
	if vx != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cH:
	cw = 277
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		dI = cw
		goto F
	}
	vy = 0
	vz = m.G1
	Q0 = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[141])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[142])))
	Q2 = m.Env.PyDict_SetItem(m, av, Q0, Q1)
	a = m.M
	if Q2 < vy {
		aw = B
		ax = av
		ay = cw
		az = f
		aA = vy
		aB = z
		goto f
	}
	vA = 0
	vB = m.G1
	Q3 = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[143])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[131])))
	Q5 = m.Env.PyDict_SetItem(m, av, Q3, Q4)
	a = m.M
	if Q5 < vA {
		aw = B
		ax = av
		ay = cw
		az = f
		aA = vA
		aB = z
		goto f
	}
	vC = 0
	vD = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[144])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[131])))
	Q8 = m.Env.PyDict_SetItem(m, av, Q6, Q7)
	a = m.M
	if Q8 < vC {
		aw = B
		ax = av
		ay = cw
		az = f
		aA = vC
		aB = z
		goto f
	}
	vE = 0
	vF = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[126])))
	Ra = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[61])))
	Rb = m.Env.PyDict_SetItem(m, av, Q9, Ra)
	a = m.M
	if Rb < vE {
		aw = B
		ax = av
		ay = cw
		az = f
		aA = vE
		aB = z
		goto f
	}
	iN = 0
	ed = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[171])))
	Rd = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[64])))
	Re = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[20])))
	Rf = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[172])))
	bd = Fn9970(m, ed+784192, Rc, iN, Rd, Re, Rf)
	a = m.M
	if bd == iN {
		aw = B
		ax = av
		ay = cw
		az = f
		aA = iN
		aB = z
		goto f
	}
	Rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	Rh = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(bd)+64)) = iO
	vG = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < vG {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(iO))) = vG + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = av
	ee = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ee {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ee + 1
	if ee == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ee
	if ee != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
av:
	Ri = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Rj = m.G9
	Rk = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[138])))
	if Ri != Rj {
		goto gB
	}
	Rl = m.Env.PyDict_SetItem(m, f, vH, bd)
	a = m.M
	vI = Rl
gC:
	vJ = 0
	if vJ <= vI {
		goto gD
	}
	ef = 0
	g = B
	h = vJ
	i = cw
	j = bd
	k = f
	l = ef
	n = ef
	o = ef
	p = ef
	q = ef
	r = z
	goto b
cI:
	jD = 0
	fd = B
	fe = Bd
	ff = f
	fg = jD
	fh = jD
	fi = Be
	fj = jD
	fk = z
	goto M
F:
	Bd = dI
	Be = 0
	goto cI
gB:
	Rm = m.Env.PyObject_SetItem(m, f, vH, bd)
	a = m.M
	vI = Rm
	goto gC
gD:
	vK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < vK {
		goto cJ
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = vL
	if vL != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cJ:
	gw = 291
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		dI = gw
		goto F
	}
	vM = 0
	vN = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[134])))
	Ro = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[139])))
	Rp = m.Env.PyDict_SetItem(m, bF, Rn, Ro)
	a = m.M
	if Rp < vM {
		A0 = vM
		goto cK
	}
	iP = 0
	eg = m.G1
	Rq = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[173])))
	Rr = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[64])))
	Rs = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[20])))
	Rt = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[174])))
	cx = Fn9970(m, eg+784208, Rq, iP, Rr, Rs, Rt)
	a = m.M
	if cx == iP {
		A0 = iP
		goto cK
	}
	Ru = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+76)) = bF
	eh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eh + 1
	if eh == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eh
	if eh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aw:
	vO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = vO
	Rv = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cx
	cy = Fn9965(m, Rw, c+52, -2147483647)
	a = m.M
	vP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < vP {
		goto cL
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = vQ
	if vQ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cL:
	if cy == 0 {
		jB = gw
		jC = vO
		goto ax
	}
	Rx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ry = m.G9
	Rz = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[62])))
	if Rx != Ry {
		goto gE
	}
	RA = m.Env.PyDict_SetItem(m, f, vR, cy)
	a = m.M
	vS = RA
gF:
	vT = 0
	if vT <= vS {
		goto gG
	}
	ei = 0
	g = B
	h = vT
	i = gw
	j = cy
	k = f
	l = ei
	n = ei
	o = ei
	p = ei
	q = ei
	r = z
	goto b
cM:
	Bc = 0
	g = B
	h = Bc
	i = A6
	j = Bc
	k = f
	l = A7
	n = A8
	o = A9
	p = Ba
	q = Bb
	r = z
	goto b
cN:
	A5 = 0
	A6 = A1
	A7 = A2
	A8 = A5
	A9 = A3
	Ba = A4
	Bb = A5
	goto cM
cK:
	A1 = gw
	A2 = 0
	A3 = A0
	A4 = bF
	goto cN
ax:
	AZ = 0
	A1 = jB
	A2 = AZ
	A3 = jC
	A4 = AZ
	goto cN
gE:
	RB = m.Env.PyObject_SetItem(m, f, vR, cy)
	a = m.M
	vS = RB
	goto gF
gG:
	vU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < vU {
		goto cO
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = vV
	if vV != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cO:
	iQ = 0
	dy = 306
	RC = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[41])))
	bG = Fn9964(m, RD)
	a = m.M
	if bG == iQ {
		jB = dy
		jC = iQ
		goto ax
	}
	X = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if X == 0 {
		aw = B
		ax = bG
		ay = dy
		az = f
		aA = iQ
		aB = z
		goto f
	}
	vW = 0
	RE = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(RE)+uint32(_consts[120])))
	RG = m.G5
	RH = m.Env.PyDict_SetItem(m, X, RF, RG)
	a = m.M
	if RH < vW {
		bl = vW
		goto q
	}
	vX = 0
	RI = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[121])))
	RK = m.G5
	RL = m.Env.PyDict_SetItem(m, X, RJ, RK)
	a = m.M
	if RL < vX {
		bl = vX
		goto q
	}
	vY = 0
	RM = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[122])))
	RO = m.G5
	RP = m.Env.PyDict_SetItem(m, X, RN, RO)
	a = m.M
	if RP < vY {
		bl = vY
		goto q
	}
	vZ = 0
	RQ = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[124])))
	RS = m.G5
	RT = m.Env.PyDict_SetItem(m, X, RR, RS)
	a = m.M
	if RT < vZ {
		bl = vZ
		goto q
	}
	v0 = 0
	RU = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[123])))
	RW = m.G5
	RX = m.Env.PyDict_SetItem(m, X, RV, RW)
	a = m.M
	if RX < v0 {
		bl = v0
		goto q
	}
	v1 = 0
	RY = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[125])))
	R0 = m.G5
	R1 = m.Env.PyDict_SetItem(m, X, RZ, R0)
	a = m.M
	if R1 < v1 {
		bl = v1
		goto q
	}
	v2 = 0
	R2 = m.G1
	R3 = *(*int32)(unsafe.Add(a, uint32(R2)+uint32(_consts[126])))
	R4 = m.G5
	R5 = m.Env.PyDict_SetItem(m, X, R3, R4)
	a = m.M
	if R5 < v2 {
		bl = v2
		goto q
	}
	v3 = 0
	R6 = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[127])))
	R8 = m.G5
	R9 = m.Env.PyDict_SetItem(m, X, R7, R8)
	a = m.M
	if R9 < v3 {
		bl = v3
		goto q
	}
	iR = 0
	Sa = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[128])))
	Sc = m.G5
	Sd = m.Env.PyDict_SetItem(m, X, Sb, Sc)
	a = m.M
	if Sd < iR {
		bl = iR
		goto q
	}
	U = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if U == 0 {
		bl = iR
		goto q
	}
	v4 = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[120])))
	Sf = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[129])))
	Sg = m.Env.PyDict_SetItem(m, U, Se, Sf)
	a = m.M
	if Sg < 0 {
		goto k
	}
	v5 = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[121])))
	Si = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[129])))
	Sj = m.Env.PyDict_SetItem(m, U, Sh, Si)
	a = m.M
	if Sj < 0 {
		goto k
	}
	v6 = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[122])))
	Sl = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[130])))
	Sm = m.Env.PyDict_SetItem(m, U, Sk, Sl)
	a = m.M
	if Sm < 0 {
		goto k
	}
	v7 = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[124])))
	So = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[132])))
	Sp = m.Env.PyDict_SetItem(m, U, Sn, So)
	a = m.M
	if Sp < 0 {
		goto k
	}
	v8 = m.G1
	Sq = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[123])))
	Sr = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[131])))
	Ss = m.Env.PyDict_SetItem(m, U, Sq, Sr)
	a = m.M
	if Ss < 0 {
		goto k
	}
	v9 = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[125])))
	Su = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[148])))
	Sv = m.Env.PyDict_SetItem(m, U, St, Su)
	a = m.M
	if Sv < 0 {
		goto k
	}
	wa = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[126])))
	Sx = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[61])))
	Sy = m.Env.PyDict_SetItem(m, U, Sw, Sx)
	a = m.M
	if Sy < 0 {
		goto k
	}
	wb = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[127])))
	SA = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[131])))
	SB = m.Env.PyDict_SetItem(m, U, Sz, SA)
	a = m.M
	if SB < 0 {
		goto k
	}
	wc = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[128])))
	SD = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[133])))
	SE = m.Env.PyDict_SetItem(m, U, SC, SD)
	a = m.M
	if SE < 0 {
		goto k
	}
	wd = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[149])))
	SG = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[43])))
	SH = m.Env.PyDict_SetItem(m, U, SF, SG)
	a = m.M
	if SH < 0 {
		goto k
	}
	we = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[134])))
	SJ = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[135])))
	SK = m.Env.PyDict_SetItem(m, U, SI, SJ)
	a = m.M
	if SK < 0 {
		goto k
	}
	ej = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[176])))
	wf = 0
	SM = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[64])))
	SN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[20])))
	SO = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[177])))
	bH = Fn9970(m, ej+784224, SL, wf, SM, SN, SO)
	a = m.M
	if bH == wf {
		goto k
	}
	SP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+68)) = X
	wg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < wg {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = wg + 1
gH:
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = U
	wh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < wh {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = wh + 1
gI:
	wi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < wi {
		goto cP
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = wj
	if wj != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cP:
	wk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < wk {
		goto cQ
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = wl
	if wl != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bH
	cz = Fn9965(m, bG, c+52, -2147483647)
	a = m.M
	wm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < wm {
		goto cR
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = wn
	if wn != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cR:
	wo = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < wo {
		goto cS
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = wp
	if wp != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cS:
	if cz == 0 {
		dI = dy
		goto F
	}
	SQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	SR = m.G9
	SS = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[152])))
	if SQ != SR {
		goto gJ
	}
	ST = m.Env.PyDict_SetItem(m, f, wq, cz)
	a = m.M
	wr = ST
gK:
	ws = 0
	if ws <= wr {
		goto gL
	}
	ek = 0
	g = B
	h = ws
	i = dy
	j = cz
	k = f
	l = ek
	n = ek
	o = ek
	p = ek
	q = ek
	r = z
	goto b
q:
	jF = B
	jG = bG
	jH = dy
	jI = f
	jJ = 0
	jK = bl
	jL = X
	jM = z
	goto ar
k:
	gN = 0
	g = B
	h = bG
	i = dy
	j = gN
	k = f
	l = gN
	n = gN
	o = U
	p = X
	q = gN
	r = z
	goto b
gJ:
	SU = m.Env.PyObject_SetItem(m, f, wq, cz)
	a = m.M
	wr = SU
	goto gK
gL:
	wt = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < wt {
		goto cT
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = wu
	if wu != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cT:
	iS = 0
	gx = 322
	SV = m.G1
	SW = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[41])))
	dz = Fn9964(m, SW)
	a = m.M
	if dz == iS {
		jB = gx
		jC = iS
		goto ax
	}
	be = m.Env.PyDict_New(m)
	a = m.M
	if be != 0 {
		goto gM
	}
	iT = 0
	AV = iT
	AW = iT
	AX = iS
	AY = iT
gN:
	A6 = gx
	A7 = AV
	A8 = AW
	A9 = AX
	Ba = AY
	Bb = dz
	goto cM
gM:
	wv = 0
	ww = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[153])))
	SY = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[116])))
	SZ = m.Env.PyDict_SetItem(m, be, SX, SY)
	a = m.M
	if SZ < wv {
		gM = wv
		goto af
	}
	wx = 0
	wy = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[149])))
	S1 = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[43])))
	S2 = m.Env.PyDict_SetItem(m, be, S0, S1)
	a = m.M
	if S2 < wx {
		gM = wx
		goto af
	}
	wz = 0
	wA = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[134])))
	S4 = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[135])))
	S5 = m.Env.PyDict_SetItem(m, be, S3, S4)
	a = m.M
	if S5 < wz {
		gM = wz
		goto af
	}
	iU = 0
	el = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[176])))
	S7 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[64])))
	S8 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[20])))
	S9 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[178])))
	cA = Fn9970(m, el+784240, S6, iU, S7, S8, S9)
	a = m.M
	if cA == iU {
		gM = iU
		goto af
	}
	Ta = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+76)) = be
	em = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < em {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = em + 1
	if em == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = em
	if em != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cA
	cB = Fn9965(m, dz, c+52, -2147483647)
	a = m.M
	wB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < wB {
		goto cU
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = wC
	if wC != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cU:
	wD = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < wD {
		goto cV
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = wE
	if wE != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cV:
	if cB == 0 {
		dI = gx
		goto F
	}
	Tb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Tc = m.G9
	Td = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[152])))
	if Tb != Tc {
		goto gO
	}
	Te = m.Env.PyDict_SetItem(m, f, wF, cB)
	a = m.M
	wG = Te
gP:
	wH = 0
	if wH <= wG {
		goto gQ
	}
	en = 0
	g = B
	h = wH
	i = gx
	j = cB
	k = f
	l = en
	n = en
	o = en
	p = en
	q = en
	r = z
	goto b
af:
	AU = 0
	AV = AU
	AW = be
	AX = gM
	AY = AU
	goto gN
gO:
	Tf = m.Env.PyObject_SetItem(m, f, wF, cB)
	a = m.M
	wG = Tf
	goto gP
gQ:
	wI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < wI {
		goto cW
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = wJ
	if wJ != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cW:
	gy = 329
	Y = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if Y == 0 {
		dI = gy
		goto F
	}
	wK = 0
	Tg = m.G1
	Th = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[120])))
	Ti = m.G5
	Tj = m.Env.PyDict_SetItem(m, Y, Th, Ti)
	a = m.M
	if Tj < wK {
		bk = wK
		goto r
	}
	wL = 0
	Tk = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[121])))
	Tm = m.G5
	Tn = m.Env.PyDict_SetItem(m, Y, Tl, Tm)
	a = m.M
	if Tn < wL {
		bk = wL
		goto r
	}
	wM = 0
	To = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[122])))
	Tq = m.G5
	Tr = m.Env.PyDict_SetItem(m, Y, Tp, Tq)
	a = m.M
	if Tr < wM {
		bk = wM
		goto r
	}
	wN = 0
	Ts = m.G1
	Tt = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[124])))
	Tu = m.G5
	Tv = m.Env.PyDict_SetItem(m, Y, Tt, Tu)
	a = m.M
	if Tv < wN {
		bk = wN
		goto r
	}
	wO = 0
	Tw = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[123])))
	Ty = m.G5
	Tz = m.Env.PyDict_SetItem(m, Y, Tx, Ty)
	a = m.M
	if Tz < wO {
		bk = wO
		goto r
	}
	wP = 0
	TA = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(TA)+uint32(_consts[125])))
	TC = m.G5
	TD = m.Env.PyDict_SetItem(m, Y, TB, TC)
	a = m.M
	if TD < wP {
		bk = wP
		goto r
	}
	wQ = 0
	TE = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[126])))
	TG = m.G5
	TH = m.Env.PyDict_SetItem(m, Y, TF, TG)
	a = m.M
	if TH < wQ {
		bk = wQ
		goto r
	}
	wR = 0
	TI = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[127])))
	TK = m.G5
	TL = m.Env.PyDict_SetItem(m, Y, TJ, TK)
	a = m.M
	if TL < wR {
		bk = wR
		goto r
	}
	iV = 0
	TM = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[128])))
	TO = m.G5
	TP = m.Env.PyDict_SetItem(m, Y, TN, TO)
	a = m.M
	if TP < iV {
		bk = iV
		goto r
	}
	H = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if H == 0 {
		bk = iV
		goto r
	}
	wS = 0
	wT = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[153])))
	TR = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[155])))
	TS = m.Env.PyDict_SetItem(m, H, TQ, TR)
	a = m.M
	if TS < wS {
		cJ = wS
		goto y
	}
	wU = 0
	wV = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[120])))
	TU = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[129])))
	TV = m.Env.PyDict_SetItem(m, H, TT, TU)
	a = m.M
	if TV < wU {
		cJ = wU
		goto y
	}
	wW = 0
	wX = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[121])))
	TX = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[129])))
	TY = m.Env.PyDict_SetItem(m, H, TW, TX)
	a = m.M
	if TY < wW {
		cJ = wW
		goto y
	}
	wY = 0
	wZ = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[122])))
	T0 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[130])))
	T1 = m.Env.PyDict_SetItem(m, H, TZ, T0)
	a = m.M
	if T1 < wY {
		cJ = wY
		goto y
	}
	w0 = 0
	w1 = m.G1
	T2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[124])))
	T3 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[132])))
	T4 = m.Env.PyDict_SetItem(m, H, T2, T3)
	a = m.M
	if T4 < w0 {
		cJ = w0
		goto y
	}
	w2 = 0
	w3 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[123])))
	T6 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[131])))
	T7 = m.Env.PyDict_SetItem(m, H, T5, T6)
	a = m.M
	if T7 < w2 {
		cJ = w2
		goto y
	}
	w4 = 0
	w5 = m.G1
	T8 = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[125])))
	T9 = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[148])))
	Ua = m.Env.PyDict_SetItem(m, H, T8, T9)
	a = m.M
	if Ua < w4 {
		cJ = w4
		goto y
	}
	w6 = 0
	w7 = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[126])))
	Uc = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[61])))
	Ud = m.Env.PyDict_SetItem(m, H, Ub, Uc)
	a = m.M
	if Ud < w6 {
		gK = w6
		goto ag
	}
	w8 = 0
	w9 = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[127])))
	Uf = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[131])))
	Ug = m.Env.PyDict_SetItem(m, H, Ue, Uf)
	a = m.M
	if Ug < w8 {
		gK = w8
		goto ag
	}
	xa = 0
	xb = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[128])))
	Ui = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[133])))
	Uj = m.Env.PyDict_SetItem(m, H, Uh, Ui)
	a = m.M
	if Uj < xa {
		gK = xa
		goto ag
	}
	xc = 0
	xd = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[149])))
	Ul = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[43])))
	Um = m.Env.PyDict_SetItem(m, H, Uk, Ul)
	a = m.M
	if Um < xc {
		gK = xc
		goto ag
	}
	xe = 0
	xf = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[134])))
	Uo = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[135])))
	Up = m.Env.PyDict_SetItem(m, H, Un, Uo)
	a = m.M
	if Up < xe {
		AT = xe
		goto cX
	}
	iW = 0
	eo = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[176])))
	Ur = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[64])))
	Us = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[20])))
	Ut = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[179])))
	aV = Fn9970(m, eo+784256, Uq, iW, Ur, Us, Ut)
	a = m.M
	if aV == iW {
		AT = iW
		goto cX
	}
	Uu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	Uv = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aV)+64)) = iX
	xg = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < xg {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = xg + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(aV)+68)) = Y
	xh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < xh {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = xh + 1
gS:
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = H
	xi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < xi {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = xi + 1
gT:
	xj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < xj {
		goto cY
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = xk
	if xk != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cY:
	xl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < xl {
		goto cZ
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = xm
	if xm != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cZ:
	Uw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ux = m.G9
	Uy = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[152])))
	if Uw != Ux {
		goto gU
	}
	Uz = m.Env.PyDict_SetItem(m, f, xn, aV)
	a = m.M
	xo = Uz
gV:
	xp = 0
	if xp <= xo {
		goto gW
	}
	ep = 0
	g = B
	h = xp
	i = gy
	j = ep
	k = f
	l = ep
	n = ep
	o = aV
	p = ep
	q = ep
	r = z
	goto b
az:
	g = B
	h = 0
	i = gy
	j = Y
	k = f
	l = jw
	n = jx
	o = jy
	p = jz
	q = jA
	r = z
	goto b
r:
	gL = 0
	jw = gL
	jx = gL
	jy = bk
	jz = gL
	jA = gL
	goto az
y:
	jv = 0
	jw = jv
	jx = jv
	jy = cJ
	jz = jv
	jA = H
	goto az
ag:
	ju = 0
	jw = ju
	jx = ju
	jy = gK
	jz = ju
	jA = H
	goto az
cX:
	gJ = 0
	g = B
	h = AT
	i = gy
	j = Y
	k = f
	l = gJ
	n = gJ
	o = gJ
	p = gJ
	q = H
	r = z
	goto b
gU:
	UA = m.Env.PyObject_SetItem(m, f, xn, aV)
	a = m.M
	xo = UA
	goto gV
gW:
	xq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < xq {
		goto c0
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = xr
	if xr != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c0:
	iY = 359
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		dI = iY
		goto F
	}
	xs = 0
	UB = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[122])))
	UD = m.G5
	UE = m.Env.PyDict_SetItem(m, aW, UC, UD)
	a = m.M
	if UE < xs {
		gH = xs
		goto ah
	}
	xt = 0
	UF = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(UF)+uint32(_consts[124])))
	UH = m.G5
	UI = m.Env.PyDict_SetItem(m, aW, UG, UH)
	a = m.M
	if UI < xt {
		gH = xt
		goto ah
	}
	iZ = 0
	UJ = m.G1
	UK = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[127])))
	UL = m.G5
	UM = m.Env.PyDict_SetItem(m, aW, UK, UL)
	a = m.M
	if UM < iZ {
		gH = iZ
		goto ah
	}
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		gH = iZ
		goto ah
	}
	xu = 0
	xv = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[122])))
	UO = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[130])))
	UP = m.Env.PyDict_SetItem(m, aG, UN, UO)
	a = m.M
	if UP < xu {
		dH = xu
		goto G
	}
	xw = 0
	xx = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[124])))
	UR = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[132])))
	US = m.Env.PyDict_SetItem(m, aG, UQ, UR)
	a = m.M
	if US < xw {
		dH = xw
		goto G
	}
	xy = 0
	xz = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[127])))
	UU = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[131])))
	UV = m.Env.PyDict_SetItem(m, aG, UT, UU)
	a = m.M
	if UV < xy {
		dH = xy
		goto G
	}
	xA = 0
	xB = m.G1
	UW = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[149])))
	UX = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[43])))
	UY = m.Env.PyDict_SetItem(m, aG, UW, UX)
	a = m.M
	if UY < xA {
		dH = xA
		goto G
	}
	xC = 0
	xD = m.G1
	UZ = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[134])))
	U0 = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[158])))
	U1 = m.Env.PyDict_SetItem(m, aG, UZ, U0)
	a = m.M
	if U1 < xC {
		dH = xC
		goto G
	}
	i0 = 0
	eq = m.G1
	U2 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[180])))
	U3 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[64])))
	U4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[20])))
	U5 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[181])))
	bf = Fn9970(m, eq+784272, U2, i0, U3, U4, U5)
	a = m.M
	if bf == i0 {
		dH = i0
		goto G
	}
	U6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+68)) = aW
	xE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < xE {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = xE + 1
gX:
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = aG
	xF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < xF {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = xF + 1
gY:
	xG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < xG {
		goto c1
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = xH
	if xH != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
c1:
	xI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < xI {
		goto c2
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = xJ
	if xJ != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
c2:
	U7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U8 = m.G9
	U9 = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[161])))
	if U7 != U8 {
		goto gZ
	}
	Va = m.Env.PyDict_SetItem(m, f, xK, bf)
	a = m.M
	xL = Va
g0:
	xM = 0
	if xM <= xL {
		goto g1
	}
	er = 0
	g = B
	h = xM
	i = iY
	j = bf
	k = f
	l = er
	n = er
	o = er
	p = er
	q = er
	r = z
	goto b
c3:
	g = B
	h = AO
	i = iY
	j = 0
	k = f
	l = AP
	n = AQ
	o = aW
	p = AR
	q = AS
	r = z
	goto b
ah:
	gI = 0
	AO = gH
	AP = gI
	AQ = gI
	AR = gI
	AS = gI
	goto c3
G:
	jt = 0
	AO = dH
	AP = jt
	AQ = jt
	AR = jt
	AS = aG
	goto c3
gZ:
	Vb = m.Env.PyObject_SetItem(m, f, xK, bf)
	a = m.M
	xL = Vb
	goto g0
g1:
	xN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < xN {
		goto c4
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = xO
	if xO != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
c4:
	Vc = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[170])))
	cC = Fn9969(m, B, Vd, z, f)
	a = m.M
	if cC == 0 {
		Bd = 276
		Be = 0
		goto cI
	}
	Ve = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	xP = 0
	xQ = m.G1
	Vf = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[20])))
	Vg = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[170])))
	Vh = m.Env.PyDict_SetItem(m, Vf, Vg, cC)
	a = m.M
	if !(xP <= Vh) {
		es = 0
		g = B
		h = xP
		i = 276
		j = cC
		k = f
		l = es
		n = es
		o = es
		p = es
		q = es
		r = z
		goto b
	}
	xR = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < xR {
		goto c5
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = xS
	if xS != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
c5:
	xT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < xT {
		goto c6
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = xU
	if xU != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c6:
	xV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < xV {
		goto c7
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = xW
	if xW != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
c7:
	xX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < xX {
		goto c8
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = xY
	if xY != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
c8:
	Vi = m.G1
	Vj = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[53])))
	dA = Fn9964(m, Vj)
	a = m.M
	if dA == 0 {
		d = 1
		e = 374
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dA
	ag = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if ag == 0 {
		gz = 0
		hI = 374
		hJ = gz
		hK = gz
		hL = gz
		hM = gz
		hN = dA
		goto aS
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < xZ {
		goto c9
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = x0
	if x0 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
c9:
	x1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < x1 {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = x1 + 1
g2:
	gA = 374
	G = Fn9966(m, ag)
	a = m.M
	if G == 0 {
		gB = 0
		jV = ag
		jW = gA
		jX = gB
		jY = gB
		jZ = gB
		j0 = gB
		j1 = ag
		goto am
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < x2 {
		goto da
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = x3
	if x3 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
da:
	i1 = 0
	O = Fn9967(m, G)
	a = m.M
	if O == i1 {
		aj = ag
		ak = i1
		al = gA
		am = G
		goto d
	}
	i2 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[182])))
	Vk = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[64])))
	Vl = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[183])))
	I = Fn9968(m, O, G, x4, x4, Vk, Vl)
	a = m.M
	if I == 0 {
		eX = ag
		eY = i1
		eZ = gA
		e0 = G
		e1 = O
		goto aa
	}
	if G == ag {
		goto g3
	}
	x5 = 0
	Vm = m.G1
	Vn = m.Env.PyDict_SetItemString(m, I, Vm+76538, ag)
	a = m.M
	if Vn < x5 {
		bM = ag
		bN = x5
		bO = gA
		bP = I
		bQ = G
		bR = O
		goto x
	}
g3:
	x6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < x6 {
		goto db
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = x7
	if x7 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
db:
	Vo = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[30])))
	aH = Fn9964(m, Vp)
	a = m.M
	if aH == 0 {
		goto dc
	}
	V = m.Env.PyDict_New(m)
	a = m.M
	if V != 0 {
		goto g4
	}
	gC = 0
	cK = 379
	cL = I
	cM = G
	cN = gC
	cO = gC
	cP = aH
	cQ = gC
	cR = gC
	cS = O
	goto I
x:
	eV = 0
	g = bM
	h = bN
	i = bO
	j = bP
	k = bQ
	l = eV
	n = eV
	o = eV
	p = eV
	q = eV
	r = bR
	goto b
dc:
	dM = 379
	dN = I
	dO = G
	dP = O
	goto B
g4:
	cD = 379
	x8 = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[141])))
	Vr = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[142])))
	Vs = m.Env.PyDict_SetItem(m, V, Vq, Vr)
	a = m.M
	if Vs < 0 {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	x9 = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[143])))
	Vu = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[131])))
	Vv = m.Env.PyDict_SetItem(m, V, Vt, Vu)
	a = m.M
	if Vv < 0 {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	ya = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[144])))
	Vx = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[131])))
	Vy = m.Env.PyDict_SetItem(m, V, Vw, Vx)
	a = m.M
	if Vy < 0 {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	yb = m.G1
	Vz = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[126])))
	VA = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[61])))
	VB = m.Env.PyDict_SetItem(m, V, Vz, VA)
	a = m.M
	if VB < 0 {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	yc = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[149])))
	VD = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[43])))
	VE = m.Env.PyDict_SetItem(m, V, VC, VD)
	a = m.M
	if VE < 0 {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	yd = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[134])))
	VG = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[139])))
	VH = m.Env.PyDict_SetItem(m, V, VF, VG)
	a = m.M
	if VH < 0 {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	et = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[184])))
	ye = 0
	VJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[64])))
	VK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[20])))
	VL = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[185])))
	bI = Fn9970(m, et+784288, VI, ye, VJ, VK, VL)
	a = m.M
	if bI == ye {
		bu = V
		bv = cD
		bw = I
		bx = G
		by = aH
		bz = O
		goto u
	}
	VM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	VN = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(VN)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(bI)+64)) = i3
	yf = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < yf {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(i3))) = yf + 1
g5:
	*(*int32)(unsafe.Add(a, uint32(bI)+76)) = V
	eu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eu + 1
	if eu == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bI
	cE = Fn9965(m, aH, c+52, -2147483647)
	a = m.M
	yg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < yg {
		goto dd
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = yh
	if yh != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dd:
	yi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < yi {
		goto de
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = yj
	if yj != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
de:
	if cE == 0 {
		goto dc
	}
	VO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	VP = m.G9
	VQ = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(VQ)+uint32(_consts[186])))
	if VO != VP {
		goto g6
	}
	VR = m.Env.PyDict_SetItem(m, I, yk, cE)
	a = m.M
	yl = VR
g7:
	ym = 0
	if ym <= yl {
		goto g8
	}
	jm = cE
	jn = 379
	jo = I
	jp = G
	jq = ym
	jr = O
df:
	js = 0
	fy = jm
	fz = jn
	fA = jo
	fB = jp
	fC = js
	fD = jq
	fE = js
	fF = js
	fG = jr
	goto J
g6:
	VS = m.Env.PyObject_SetItem(m, I, yk, cE)
	a = m.M
	yl = VS
	goto g7
g8:
	yn = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < yn {
		goto dg
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = yo
	if yo != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dg:
	VT = m.G1
	VU = *(*int32)(unsafe.Add(a, uint32(VT)+uint32(_consts[182])))
	cF = Fn9969(m, O, VU, G, I)
	a = m.M
	if cF == 0 {
		dM = 374
		dN = I
		dO = G
		dP = O
		goto B
	}
	VV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	yp = 0
	yq = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[20])))
	VX = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[182])))
	VY = m.Env.PyDict_SetItem(m, VW, VX, cF)
	a = m.M
	if !(yp <= VY) {
		jm = cF
		jn = 374
		jo = I
		jp = G
		jq = yp
		jr = O
		goto df
	}
	yr = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < yr {
		goto dh
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ys
	if ys != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
dh:
	yt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < yt {
		goto di
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = yu
	if yu != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
di:
	yv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < yv {
		goto dj
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = yw
	if yw != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dj:
	yx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < yx {
		goto dk
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = yy
	if yy != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dk:
	VZ = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[182])))
	dB = Fn9964(m, V0)
	a = m.M
	if dB == 0 {
		d = 1
		e = 417
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dB
	yz = 417
	ah = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if ah == 0 {
		fl = yz
		fm = 0
		fn = dB
		goto L
	}
	yA = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < yA {
		goto dl
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = yB
	if yB != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
dl:
	yC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < yC {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = yC + 1
g9:
	K = Fn9966(m, ah)
	a = m.M
	if K == 0 {
		dM = yz
		dN = 0
		dO = ah
		dP = ah
		goto B
	}
	yD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < yD {
		goto dm
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = yE
	if yE != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dm:
	Z = Fn9967(m, K)
	a = m.M
	if Z == 0 {
		gD = 0
		cT = 417
		cU = K
		cV = gD
		cW = gD
		cX = gD
		cY = gD
		cZ = ah
		goto H
	}
	i4 = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[187])))
	V1 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[64])))
	V2 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[188])))
	P = Fn9968(m, Z, K, yF, yF, V1, V2)
	a = m.M
	if P == 0 {
		dM = 417
		dN = K
		dO = Z
		dP = ah
		goto B
	}
	if K == ah {
		goto ha
	}
	yG = 0
	V3 = m.G1
	V4 = m.Env.PyDict_SetItemString(m, P, V3+76538, ah)
	a = m.M
	if !(yG <= V4) {
		jm = P
		jn = 417
		jo = K
		jp = Z
		jq = yG
		jr = ah
		goto df
	}
ha:
	yH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < yH {
		goto dn
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = yI
	if yI != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dn:
	bq = 420
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		AN = bq
		goto do
	}
	yJ = 0
	yK = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[141])))
	V6 = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[142])))
	V7 = m.Env.PyDict_SetItem(m, W, V5, V6)
	a = m.M
	if V7 < yJ {
		bM = P
		bN = yJ
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	yL = 0
	yM = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[143])))
	V9 = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[131])))
	Wa = m.Env.PyDict_SetItem(m, W, V8, V9)
	a = m.M
	if Wa < yL {
		bM = P
		bN = yL
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	yN = 0
	yO = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[144])))
	Wc = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[131])))
	Wd = m.Env.PyDict_SetItem(m, W, Wb, Wc)
	a = m.M
	if Wd < yN {
		bM = P
		bN = yN
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	yP = 0
	yQ = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[126])))
	Wf = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[61])))
	Wg = m.Env.PyDict_SetItem(m, W, We, Wf)
	a = m.M
	if Wg < yP {
		bM = P
		bN = yP
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	yR = 0
	yS = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[149])))
	Wi = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[43])))
	Wj = m.Env.PyDict_SetItem(m, W, Wh, Wi)
	a = m.M
	if Wj < yR {
		bM = P
		bN = yR
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	yT = 0
	yU = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[134])))
	Wl = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[139])))
	Wm = m.Env.PyDict_SetItem(m, W, Wk, Wl)
	a = m.M
	if Wm < yT {
		bM = P
		bN = yT
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	i5 = 0
	ev = m.G1
	Wn = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[189])))
	Wo = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[64])))
	Wp = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[20])))
	Wq = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[190])))
	bg = Fn9970(m, ev+784304, Wn, i5, Wo, Wp, Wq)
	a = m.M
	if bg == i5 {
		bM = P
		bN = i5
		bO = bq
		bP = K
		bQ = Z
		bR = W
		goto x
	}
	Wr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	Ws = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(bg)+64)) = i6
	yV = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < yV {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(i6))) = yV + 1
hb:
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = W
	ew = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ew {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ew + 1
	if ew == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ew
	if ew != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aB:
	Wt = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Wu = m.G9
	Wv = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[186])))
	if Wt != Wu {
		goto hc
	}
	Ww = m.Env.PyDict_SetItem(m, P, yW, bg)
	a = m.M
	yX = Ww
hd:
	yY = 0
	if yY <= yX {
		goto he
	}
	ex = 0
	g = P
	h = ex
	i = bq
	j = K
	k = Z
	l = ex
	n = ex
	o = bg
	p = ex
	q = ex
	r = yY
	goto b
do:
	eU = 0
	fy = P
	fz = AN
	fA = K
	fB = Z
	fC = eU
	fD = eU
	fE = eU
	fF = eU
	fG = eU
	goto J
hc:
	Wx = m.Env.PyObject_SetItem(m, P, yW, bg)
	a = m.M
	yX = Wx
	goto hd
he:
	yZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < yZ {
		goto dp
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = y0
	if y0 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dp:
	y1 = 417
	Wy = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[187])))
	cG = Fn9969(m, Z, Wz, K, P)
	a = m.M
	if cG == 0 {
		AN = y1
		goto do
	}
	WA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	y2 = 0
	y3 = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[20])))
	WC = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[187])))
	WD = m.Env.PyDict_SetItem(m, WB, WC, cG)
	a = m.M
	if !(y2 <= WD) {
		ey = 0
		g = P
		h = ey
		i = y1
		j = K
		k = Z
		l = ey
		n = ey
		o = cG
		p = ey
		q = ey
		r = y2
		goto b
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < y4 {
		goto dq
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = y5
	if y5 != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
dq:
	y6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < y6 {
		goto dr
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = y7
	if y7 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
dr:
	y8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < y8 {
		goto ds
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = y9
	if y9 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ds:
	za = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < za {
		goto dt
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = zb
	if zb != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
dt:
	WE = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[182])))
	dC = Fn9964(m, WF)
	a = m.M
	if dC == 0 {
		d = 1
		e = 432
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dC
	ai = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if ai != 0 {
		goto hf
	}
	jd = 432
	je = dC
	jf = 0
du:
	gF = 0
	cT = jd
	cU = je
	cV = gF
	cW = jf
	cX = gF
	cY = gF
	cZ = gF
	goto H
aC:
	eT = 0
	g = aI
	h = eT
	i = jj
	j = bh
	k = jk
	l = eT
	n = eT
	o = aQ
	p = eT
	q = eT
	r = jl
	goto b
z:
	jj = 433
	jk = aJ
	jl = cI
	goto aC
O:
	AM = 0
	Cm = eQ
	Cn = eR
	Co = AM
	Cp = eS
	Cq = AM
	goto aW
aD:
	gG = 0
	jV = jg
	jW = jh
	jX = gG
	jY = gG
	jZ = gG
	j0 = gG
	j1 = ji
	goto am
dv:
	eP = 0
	fd = AJ
	fe = AK
	ff = AL
	fg = eP
	fh = eP
	fi = eP
	fj = eP
	fk = eP
	goto M
hf:
	zc = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < zc {
		goto dw
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = zd
	if zd != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
dw:
	ze = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ze {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ze + 1
hg:
	aI = Fn9966(m, ai)
	a = m.M
	if aI == 0 {
		dM = 432
		dN = ai
		dO = ai
		dP = 0
		goto B
	}
	zf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < zf {
		goto dx
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = zg
	if zg != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dx:
	ez = 432
	bh = Fn9967(m, aI)
	a = m.M
	if bh == 0 {
		aY = aI
		aZ = ez
		a0 = ai
		a1 = 0
		goto m
	}
	zh = 0
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[191])))
	WG = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[64])))
	aQ = Fn9968(m, bh, aI, zj, zj, WG, zh)
	a = m.M
	if aQ == 0 {
		gE = 0
		fy = aI
		fz = ez
		fA = bh
		fB = ai
		fC = gE
		fD = gE
		fE = gE
		fF = gE
		fG = zh
		goto J
	}
	if aI == ai {
		goto hh
	}
	zk = 0
	WH = m.G1
	WI = m.Env.PyDict_SetItemString(m, aQ, WH+76538, ai)
	a = m.M
	if WI < zk {
		jj = ez
		jk = ai
		jl = zk
		goto aC
	}
hh:
	zl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < zl {
		goto dy
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = zm
	if zm != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dy:
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ != 0 {
		goto hi
	}
	zF = 433
	zG = 0
hj:
	dD = 0
	g = aI
	h = dD
	i = zF
	j = bh
	k = dD
	l = dD
	n = zG
	o = aQ
	p = dD
	q = dD
	r = dD
	goto b
hk:
	Xe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	zH = 0
	zI = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[20])))
	Xg = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[191])))
	Xh = m.Env.PyDict_SetItem(m, Xf, Xg, cH)
	a = m.M
	if Xh < zH {
		jj = ez
		jk = zH
		jl = cH
		goto aC
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < zJ {
		goto dz
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = zK
	if zK != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
dz:
	zL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < zL {
		goto dA
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = zM
	if zM != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dA:
	zN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < zN {
		goto dB
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = zO
	if zO != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
dB:
	zP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < zP {
		goto dC
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = zQ
	if zQ != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dC:
	zR = 456
	Xi = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[55])))
	eD = Fn9964(m, Xj)
	a = m.M
	if eD != 0 {
		goto hl
	}
	d = 1
	e = zR
	goto a
hi:
	zn = 0
	zo = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[141])))
	WK = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[142])))
	WL = m.Env.PyDict_SetItem(m, aJ, WJ, WK)
	a = m.M
	if WL < zn {
		cI = zn
		goto z
	}
	zp = 0
	zq = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[143])))
	WN = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[131])))
	WO = m.Env.PyDict_SetItem(m, aJ, WM, WN)
	a = m.M
	if WO < zp {
		cI = zp
		goto z
	}
	zr = 0
	zs = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[144])))
	WQ = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[131])))
	WR = m.Env.PyDict_SetItem(m, aJ, WP, WQ)
	a = m.M
	if WR < zr {
		cI = zr
		goto z
	}
	zt = 0
	zu = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[126])))
	WT = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[61])))
	WU = m.Env.PyDict_SetItem(m, aJ, WS, WT)
	a = m.M
	if WU < zt {
		cI = zt
		goto z
	}
	zv = 0
	zw = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[149])))
	WW = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[43])))
	WX = m.Env.PyDict_SetItem(m, aJ, WV, WW)
	a = m.M
	if WX < zv {
		cI = zv
		goto z
	}
	zx = 0
	zy = m.G1
	WY = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[134])))
	WZ = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[139])))
	W0 = m.Env.PyDict_SetItem(m, aJ, WY, WZ)
	a = m.M
	if W0 < zx {
		cI = zx
		goto z
	}
	i7 = 0
	eA = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[192])))
	W2 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[64])))
	W3 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[20])))
	W4 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[193])))
	bi = Fn9970(m, eA+784320, W1, i7, W2, W3, W4)
	a = m.M
	if bi == i7 {
		cI = i7
		goto z
	}
	W5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	W6 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = i8
	zz = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < zz {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = zz + 1
hm:
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = aJ
	eB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eB + 1
	if eB == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aE:
	W7 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	W8 = m.G9
	W9 = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[186])))
	if W7 != W8 {
		goto hn
	}
	Xa = m.Env.PyDict_SetItem(m, aQ, zA, bi)
	a = m.M
	zB = Xa
ho:
	zC = 0
	if zC <= zB {
		goto hp
	}
	eC = 0
	g = aI
	h = eC
	i = 433
	j = bh
	k = zC
	l = eC
	n = eC
	o = aQ
	p = eC
	q = eC
	r = bi
	goto b
hn:
	Xb = m.Env.PyObject_SetItem(m, aQ, zA, bi)
	a = m.M
	zB = Xb
	goto ho
hp:
	zD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < zD {
		goto dD
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = zE
	if zE != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
dD:
	Xc = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[191])))
	cH = Fn9969(m, bh, Xd, aI, aQ)
	a = m.M
	if cH != 0 {
		goto hk
	}
	zF = ez
	zG = 0
	goto hj
hl:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	dE = Fn9965(m, eD, c+52, -2147483648)
	a = m.M
	zS = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < zS {
		goto dE
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = zT
	if zT != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
dE:
	if dE == 0 {
		d = 1
		e = zR
		goto a
	}
	zU = 0
	zV = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[20])))
	Xl = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[194])))
	Xm = m.Env.PyDict_SetItem(m, Xk, Xl, dE)
	a = m.M
	if !(zU <= Xm) {
		eQ = dE
		eR = 456
		eS = zU
		goto O
	}
	zW = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < zW {
		goto dF
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = zX
	if zX != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
dF:
	zY = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[20])))
	Xo = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[195])))
	Xp = m.G5
	Xq = m.Env.PyDict_SetItem(m, Xn, Xo, Xp)
	a = m.M
	if !(0 <= Xq) {
		d = 1
		e = 457
		goto a
	}
	zZ = 458
	Xr = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[191])))
	eE = Fn9964(m, Xs)
	a = m.M
	if eE == 0 {
		d = 1
		e = zZ
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	dF = Fn9965(m, eE, c+52, -2147483648)
	a = m.M
	z0 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < z0 {
		goto dG
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = z1
	if z1 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
dG:
	if dF == 0 {
		d = 1
		e = zZ
		goto a
	}
	z2 = 0
	z3 = m.G1
	Xt = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[20])))
	Xu = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[196])))
	Xv = m.Env.PyDict_SetItem(m, Xt, Xu, dF)
	a = m.M
	if !(z2 <= Xv) {
		eQ = dF
		eR = 458
		eS = z2
		goto O
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < z4 {
		goto dH
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = z5
	if z5 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
dH:
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		d = 1
		e = 461
		goto a
	}
	z6 = 0
	z7 = 461
	z8 = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[134])))
	Xx = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[182])))
	Xy = m.Env.PyDict_SetItem(m, br, Xw, Xx)
	a = m.M
	if Xy < z6 {
		jg = br
		jh = z7
		ji = z6
		goto aD
	}
	i9 = 0
	eF = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[197])))
	XA = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[64])))
	XB = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[20])))
	XC = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[198])))
	bJ = Fn9970(m, eF+784336, Xz, i9, XA, XB, XC)
	a = m.M
	if bJ == i9 {
		AJ = br
		AK = z7
		AL = i9
		goto dv
	}
	XD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = br
	eG = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eG {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = eG + 1
	if eG == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = eG
	if eG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aF:
	z9 = 0
	Aa = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[20])))
	XF = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[197])))
	XG = m.Env.PyDict_SetItem(m, XE, XF, bJ)
	a = m.M
	if !(z9 <= XG) {
		jd = 461
		je = bJ
		jf = z9
		goto du
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Ab {
		goto dI
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Ac
	if Ac != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dI:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		d = 1
		e = 477
		goto a
	}
	Ad = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[199])))
	XI = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[182])))
	XJ = m.Env.PyDict_SetItem(m, bj, XH, XI)
	a = m.M
	if XJ < 0 {
		goto ai
	}
	Ae = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[200])))
	XL = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[158])))
	XM = m.Env.PyDict_SetItem(m, bj, XK, XL)
	a = m.M
	if XM < 0 {
		goto ai
	}
	Af = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[134])))
	XO = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[135])))
	XP = m.Env.PyDict_SetItem(m, bj, XN, XO)
	a = m.M
	if XP < 0 {
		goto ai
	}
	eH = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[201])))
	Ag = 0
	XR = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[64])))
	XS = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[20])))
	XT = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[202])))
	bK = Fn9970(m, eH+784352, XQ, Ag, XR, XS, XT)
	a = m.M
	if bK == Ag {
		goto ai
	}
	XU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = bj
	eI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eI + 1
	if eI == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eI
	if eI != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aG:
	Ah = 0
	Ai = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[20])))
	XW = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[201])))
	XX = m.Env.PyDict_SetItem(m, XV, XW, bK)
	a = m.M
	if Ah <= XX {
		goto hq
	}
	eQ = bK
	eR = 477
	eS = Ah
	goto O
ai:
	eO = 0
	cT = 477
	cU = bj
	cV = eO
	cW = eO
	cX = eO
	cY = eO
	cZ = eO
	goto H
hq:
	Aj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < Aj {
		goto dJ
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = Ak
	if Ak != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
dJ:
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		d = 1
		e = 488
		goto a
	}
	Al = 0
	ja = 488
	Am = m.G1
	XY = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[199])))
	XZ = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[182])))
	X0 = m.Env.PyDict_SetItem(m, aX, XY, XZ)
	a = m.M
	if X0 < Al {
		jg = aX
		jh = ja
		ji = Al
		goto aD
	}
	An = 0
	Ao = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[134])))
	X2 = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[135])))
	X3 = m.Env.PyDict_SetItem(m, aX, X1, X2)
	a = m.M
	if X3 < An {
		jg = aX
		jh = ja
		ji = An
		goto aD
	}
	jb = 0
	eJ = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[203])))
	X5 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[64])))
	X6 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[20])))
	X7 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[204])))
	bL = Fn9970(m, eJ+784368, X4, jb, X5, X6, X7)
	a = m.M
	if bL == jb {
		AJ = aX
		AK = ja
		AL = jb
		goto dv
	}
	X8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = aX
	eK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eK {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK + 1
	if eK == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK
	if eK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aH:
	Ap = 0
	Aq = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[20])))
	Ya = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[203])))
	Yb = m.Env.PyDict_SetItem(m, X9, Ya, bL)
	a = m.M
	if !(Ap <= Yb) {
		jd = 488
		je = bL
		jf = Ap
		goto du
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Ar {
		goto dK
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = As
	if As != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
dK:
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		d = 1
		e = 497
		goto a
	}
	At = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[141])))
	Yd = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[142])))
	Ye = m.Env.PyDict_SetItem(m, aK, Yc, Yd)
	a = m.M
	if Ye < 0 {
		goto A
	}
	Au = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[143])))
	Yg = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[131])))
	Yh = m.Env.PyDict_SetItem(m, aK, Yf, Yg)
	a = m.M
	if Yh < 0 {
		goto A
	}
	Av = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[199])))
	Yj = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[205])))
	Yk = m.Env.PyDict_SetItem(m, aK, Yi, Yj)
	a = m.M
	if Yk < 0 {
		goto A
	}
	Aw = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[144])))
	Ym = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[131])))
	Yn = m.Env.PyDict_SetItem(m, aK, Yl, Ym)
	a = m.M
	if Yn < 0 {
		goto A
	}
	Ax = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[126])))
	Yp = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[61])))
	Yq = m.Env.PyDict_SetItem(m, aK, Yo, Yp)
	a = m.M
	if Yq < 0 {
		goto A
	}
	Ay = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[134])))
	Ys = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[139])))
	Yt = m.Env.PyDict_SetItem(m, aK, Yr, Ys)
	a = m.M
	if Yt < 0 {
		goto A
	}
	eL = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[186])))
	Az = 0
	Yv = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[64])))
	Yw = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[20])))
	Yx = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[206])))
	bs = Fn9970(m, eL+784384, Yu, Az, Yv, Yw, Yx)
	a = m.M
	if bs == Az {
		goto A
	}
	Yy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	Yz = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(bs)+64)) = jc
	AA = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < AA {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = AA + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = aK
	eM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eM {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eM + 1
	if eM == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aI:
	AB = 0
	AC = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[20])))
	YB = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[186])))
	YC = m.Env.PyDict_SetItem(m, YA, YB, bs)
	a = m.M
	if AB <= YC {
		goto hs
	}
	eQ = bs
	eR = 497
	eS = AB
	goto O
A:
	eN = 0
	cT = 497
	cU = aK
	cV = eN
	cW = eN
	cX = eN
	cY = eN
	cZ = eN
	goto H
hs:
	AD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < AD {
		goto dL
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = AE
	if AE != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
dL:
	dG = m.Env.PyDict_New(m)
	a = m.M
	if dG == 0 {
		goto n
	}
	AF = 0
	AG = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[20])))
	YE = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[208])))
	YF = m.Env.PyDict_SetItem(m, YD, YE, dG)
	a = m.M
	if !(AF <= YF) {
		eQ = dG
		eR = 1
		eS = AF
		goto O
	}
	AH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < AH {
		goto t
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = AI
	if AI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	goto t
dY:
	YN = m.Env.PyErr_Occurred(m)
	a = m.M
	if YN != 0 {
		goto t
	}
	YO = m.G1
	YP = m.G3
	YQ = *(*int32)(unsafe.Add(a, uint32(YP)))
	m.Env.PyErr_SetString(m, YQ, YO+46554)
	a = m.M
	goto t
dW:
	CX = 0
	goto dX
}
