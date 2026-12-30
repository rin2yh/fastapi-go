//go:build !arm64 && !amd64

package p23

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p22"
	"unsafe"
)

func Fn297(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn595(m *base.Module, l0 int32) int32 {
	a := m.M
	var wK, b, wL, iV, wM, wN, wO, iW, iX, fA, g5, iY, iZ, i0, i1, i2 int32
	var i3, g6, wP, wQ, wR, wS, g7, g8, i4, wT, i5, g9, wU, i6, wV, i7 int32
	var i8, i9, ja, jb, jc, jd, ha, T, d3, je, jf, hb, wW, wX, cd, fB int32
	var a5, wY, wZ, jg, jh, w0, ji, jj, hc, d4, w1, w2, hd, fC, he, hf int32
	var fD, fE, hg, hh, fF, hi, w3, w4, jk, jl, fG, w5, fH, jm, jn, w6 int32
	var jo, jp, hj, fI, jq, w7, jr, js, hk, hl, jt, ju, jv, jw, jx, hm int32
	var jy, w8, w9, xa, jz, fJ, xb, jA, jB, xc, jC, xd, jD, d5, jE, jF int32
	var jG, jH, xe, xf, jI, xg, xh, xi, xj, hn, xk, xl, xm, xn, ho, xo int32
	var xp, jJ, xq, xr, xs, xt, jK, xu, jL, xv, xw, hp, xx, xy, a6, xz int32
	var R, jM, ce, cf, xA, jN, xB, xC, hq, xD, xE, xF, hr, jO, d6, xG int32
	var xH, fK, hs, xI, jP, jQ, ht, fL, hu, hv, cg, jR, jS, xJ, xK, xL int32
	var jT, jU, xM, jV, xN, xO, hw, xP, xQ, xR, hx, jW, d7, xS, xT, fM int32
	var hy, xU, jX, jY, fN, hz, hA, hB, ch, jZ, xV, xW, xX, ci, j0, j1 int32
	var j2, j3, d8, xY, xZ, x0, x1, x2, cj, fO, j4, x3, x4, x5, j5, j6 int32
	var ak, fP, x6, x7, aD, fQ, x8, j7, x9, ya, U, yb, yc, j8, j9, ka int32
	var yd, ye, kb, kc, yf, yg, yh, kd, yi, yj, yk, yl, ke, hC, kf, ym int32
	var yn, a7, hD, hE, yo, kg, kh, yp, yq, yr, ki, kj, kk, kl, km, kn int32
	var ko, kp, ys, yt, ck, kq, kr, J, ks, kt, ku, f, hF, kv, kw, kx int32
	var g, ky, hG, kz, yu, yv, c, kA, yw, yx, kB, kC, yy, yz, kD, kE int32
	var kF, yA, yB, kG, fR, fS, yC, yD, cl, d9, yE, yF, yG, yH, cm, yI int32
	var kH, a8, kI, kJ, kK, kL, yJ, yK, yL, kM, yM, yN, kN, kO, kP, kQ int32
	var kR, ea, yO, yP, yQ, yR, aJ, yS, yT, yU, yV, kS, yW, yX, kT, kU int32
	var kV, kW, hH, kX, yY, yZ, cn, eb, y0, y1, y2, y3, co, y4, kY, ec int32
	var kZ, k0, k1, k2, hI, y5, y6, a9, k3, k4, y7, y8, y9, k5, za, zb int32
	var k6, k7, k8, k9, hJ, la, zc, zd, cp, ed, ze, zf, zg, zh, cq, zi int32
	var lb, ee, lc, ld, le, lf, hK, zj, zk, ba, lg, lh, zl, zm, zn, li int32
	var zo, zp, lj, lk, ll, lm, hL, fT, zq, zr, cr, ef, zs, zt, zu, zv int32
	var cs, zw, ln, bb, lo, lp, lq, lr, zx, zy, zz, ls, zA, zB, lt, lu int32
	var lv, lw, hM, fU, zC, zD, ct, eg, zE, zF, zG, zH, cu, zI, lx, bc int32
	var ly, lz, lA, lB, zJ, zK, zL, lC, zM, zN, lD, lE, lF, lG, hN, fV int32
	var zO, zP, cv, eh, zQ, zR, zS, zT, cw, lH, zU, lI, bd, lJ, lK, lL int32
	var lM, zV, zW, zX, lN, zY, zZ, lO, lP, lQ, lR, hO, fW, z0, z1, cx int32
	var ei, z2, z3, z4, z5, cy, z6, lS, be, lT, lU, lV, lW, z7, z8, z9 int32
	var lX, Aa, Ab, lY, lZ, l1, l2, l3, ej, Ac, Ad, Ae, Af, aK, Ag, Ah int32
	var Ai, Aj, l4, Ak, Al, l5, l6, l7, l8, l9, ek, Am, An, Ao, Ap, aL int32
	var Aq, Ar, As, At, ma, Au, Av, mb, mc, md, me, hP, fX, Aw, Ax, cz int32
	var el, Ay, Az, AA, AB, cA, AC, mf, bf, mg, mh, mi, mj, AD, AE, AF int32
	var mk, AG, AH, ml, mm, mn, mo, hQ, fY, AI, AJ, cB, em, AK, AL, AM int32
	var AN, cC, AO, mp, bg, mq, mr, ms, mt, AP, AQ, AR, mu, AS, AT, mv int32
	var mw, mx, my, hR, fZ, AU, AV, cD, en, AW, AX, AY, AZ, cE, A0, mz int32
	var bh, mA, mB, mC, mD, A1, A2, A3, mE, A4, A5, mF, mG, mH, mI, hS int32
	var f0, A6, A7, cF, eo, A8, A9, Ba, Bb, cG, Bc, mJ, bi, mK, mL, mM int32
	var mN, Bd, Be, Bf, mO, Bg, Bh, mP, mQ, mR, hT, f1, Bi, Bj, cH, ep int32
	var Bk, Bl, Bm, Bn, cI, Bo, mS, bj, mT, mU, mV, mW, Bp, Bq, Br, mX int32
	var Bs, Bt, mY, mZ, m0, hU, f2, Bu, Bv, cJ, eq, Bw, Bx, By, Bz, cK int32
	var BA, m1, bk, m2, m3, m4, m5, BB, BC, BD, m6, BE, BF, m7, m8, m9 int32
	var hV, f3, BG, BH, cL, er, BI, BJ, BK, BL, cM, BM, na, bl, nb, nc int32
	var nd, ne, BN, BO, BP, nf, BQ, BR, ng, nh, ni, hW, f4, BS, BT, cN int32
	var es, BU, BV, BW, BX, cO, BY, nj, bm, nk, nl, nm, nn, BZ, B0, B1 int32
	var no, B2, B3, np, nq, nr, hX, f5, B4, B5, cP, et, B6, B7, B8, B9 int32
	var cQ, Ca, ns, bn, nt, nu, nv, nw, Cb, Cc, Cd, nx, Ce, Cf, ny, nz int32
	var nA, hY, Cg, Ch, bo, Ci, nB, Cj, Ck, Cl, nC, nD, nE, nF, nG, nH int32
	var nI, nJ, Cm, Cn, aM, Co, nK, Cp, nL, Cq, Cr, cR, nM, nN, Cs, nO int32
	var f6, nP, nQ, nR, nS, Ct, Cu, cS, H, nT, nU, nV, nW, h, nX, nY int32
	var nZ, n0, i, n1, n2, hZ, n3, Cv, Cw, d, n4, n5, Cx, Cy, n6, n7 int32
	var n8, Cz, CA, n9, oa, ob, CB, CC, oc, f7, f8, CD, CE, cT, eu, CF int32
	var CG, CH, CI, cU, CJ, od, bp, oe, of, og, oh, CK, CL, CM, oi, CN int32
	var CO, oj, ok, ol, h0, f9, CP, CQ, cV, ev, CR, CS, CT, CU, cW, CV int32
	var om, bq, on, oo, op, oq, CW, CX, CY, or, CZ, C0, os, ot, ou, h1 int32
	var ga, C1, C2, cX, ew, C3, C4, C5, C6, cY, C7, ov, br, ow, ox, oy int32
	var oz, C8, C9, Da, oA, Db, Dc, oB, oC, oD, h2, gb, Dd, De, cZ, ex int32
	var Df, Dg, Dh, Di, c0, Dj, oE, bs, oF, oG, oH, oI, Dk, Dl, Dm, oJ int32
	var Dn, Do, oK, oL, oM, h3, gc, Dp, Dq, c1, ey, Dr, Ds, Dt, Du, bt int32
	var Dv, Dw, h4, oN, oO, bu, oP, oQ, oR, oS, Dx, Dy, Dz, oT, DA, DB int32
	var oU, oV, oW, oX, ez, DC, DD, DE, DF, aN, DG, DH, DI, DJ, oY, DK int32
	var DL, oZ, o0, o1, o2, eA, DM, DN, DO, DP, aO, DQ, DR, DS, DT, o3 int32
	var DU, DV, o4, o5, o6, h5, gd, DW, DX, c2, eB, DY, DZ, D0, D1, c3 int32
	var D2, o7, bv, o8, o9, pa, pb, D3, D4, D5, pc, D6, D7, pd, pe, pf int32
	var h6, ge, D8, D9, c4, eC, Ea, Eb, Ec, Ed, c5, Ee, pg, bw, ph, pi int32
	var pj, pk, Ef, Eg, Eh, pl, Ei, Ej, pm, pn, po, h7, gf, Ek, El, c6 int32
	var eD, Em, En, Eo, Ep, c7, Eq, pp, bx, pq, pr, ps, pt, Er, Es, Et int32
	var pu, Eu, Ev, pv, pw, px, h8, gg, Ew, Ex, c8, eE, Ey, Ez, EA, EB int32
	var c9, EC, py, by, pz, pA, pB, pC, ED, EE, EF, pD, EG, EH, pE, pF int32
	var pG, h9, gh, EI, EJ, da, eF, EK, EL, EM, EN, db, EO, pH, bz, pI int32
	var pJ, pK, pL, EP, EQ, ER, pM, ES, ET, pN, pO, pP, ia, gi, EU, EV int32
	var dc, eG, EW, EX, EY, EZ, dd, E0, pQ, bA, pR, pS, pT, pU, E1, E2 int32
	var E3, pV, E4, E5, pW, pX, pY, pZ, eH, E6, E7, E8, E9, aP, Fa, Fb int32
	var Fc, Fd, p0, Fe, Ff, p1, p2, p3, ib, eI, Fg, Fh, Fi, Fj, de, Fk int32
	var ic, Fl, Fm, bB, p4, p5, Fn, Fo, Fp, p6, Fq, Fr, p7, p8, p9, id int32
	var eJ, Fs, Ft, Fu, Fv, df, Fw, ie, Fx, Fy, bC, qa, qb, Fz, FA, FB int32
	var qc, FC, FD, qd, qe, qf, qg, eK, FE, FF, FG, FH, aQ, FI, FJ, FK int32
	var FL, qh, FM, FN, qi, qj, qk, ig, FO, FP, bD, FQ, ql, FR, FS, FT int32
	var qm, qn, qo, qp, qq, qr, qs, qt, FU, FV, aR, FW, qu, FX, qv, FY int32
	var FZ, dg, qw, qx, F0, qy, gj, qz, qA, qB, qC, F1, F2, dh, qD, qE int32
	var K, ih, qF, qG, qH, z, ii, qI, qJ, qK, A, qL, ij, qM, F3, F4 int32
	var q, ik, qN, F5, F6, qO, qP, F7, F8, qQ, qR, qS, F9, Ga, qT, gk int32
	var qU, Gb, Gc, di, eL, Gd, Ge, Gf, Gg, dj, gl, Gh, qV, eM, qW, qX int32
	var qY, qZ, il, Gi, Gj, bE, q0, q1, Gk, Gl, Gm, q2, Gn, Go, q3, q4 int32
	var q5, im, q6, Gp, Gq, dk, eN, Gr, Gs, Gt, Gu, dl, q7, Gv, q8, eO int32
	var q9, ra, rb, rc, in, Gw, Gx, bF, rd, re, Gy, Gz, GA, rf, GB, GC int32
	var rg, rh, ri, rj, eP, GD, GE, GF, GG, aS, GH, GI, GJ, GK, rk, GL int32
	var GM, rl, rm, rn, io, GN, GO, bG, GP, ro, GQ, GR, GS, rp, rq, rr int32
	var rs, rt, ru, rv, rw, GT, GU, dm, I, rx, ry, rz, rA, gm, j, bH int32
	var rB, rC, rD, k, gn, ip, iq, rE, GV, GW, e, GX, GY, rF, rG, GZ int32
	var G2, rH, rI, rJ, G9, Ha, rK, gp, ir, Hb, Hc, dn, eQ, Hd, He, Hf int32
	var Hg, do, Hh, rL, bI, rM, rN, rO, rP, Hi, Hj, Hk, rQ, Hl, Hm, rR int32
	var rS, rT, rU, eR, Hn, Ho, Hp, Hq, aT, Hr, Hs, Ht, Hu, rV, Hv, Hw int32
	var rW, rX, rY, rZ, is, Hx, Hy, dp, eS, Hz, HA, HB, HC, bJ, gq, HD int32
	var HE, it, r0, r1, bK, r2, r3, r4, r5, HF, HG, HH, r6, HI, HJ, r7 int32
	var r8, r9, sa, iu, HK, HL, dq, eT, HM, HN, HO, HP, dr, HQ, sb, bL int32
	var sc, sd, se, sf, HR, HS, HT, sg, HU, HV, sh, si, sj, sk, iv, HW int32
	var HX, ds, eU, HY, HZ, H0, H1, dt, sl, H2, sm, bM, sn, so, sp, sq int32
	var H3, H4, H5, sr, H6, H7, ss, st, su, sv, iw, H8, H9, du, eV, Ia int32
	var Ib, Ic, Id, dv, gr, Ie, sw, bN, sx, sy, sz, sA, If, Ig, Ih, sB int32
	var Ii, Ij, sC, sD, sE, sF, ix, Ik, Il, dw, eW, Im, In, Io, Ip, dx int32
	var Iq, sG, bO, sH, sI, sJ, sK, Ir, Is, It, sL, Iu, Iv, sM, sN, sO int32
	var sP, iy, Iw, Ix, dy, eX, Iy, Iz, IA, IB, dz, sQ, IC, sR, bP, sS int32
	var sT, sU, sV, ID, IE, IF, sW, IG, IH, sX, sY, sZ, s0, iz, II, IJ int32
	var dA, eY, IK, IL, IM, IN, dB, gs, IO, s1, bQ, s2, s3, s4, s5, IP int32
	var IQ, IR, s6, IS, IT, s7, s8, s9, ta, iA, IU, IV, dC, eZ, IW, IX int32
	var IY, IZ, dD, I0, tb, bR, tc, td, te, tf, I1, I2, I3, tg, I4, I5 int32
	var th, ti, tj, tk, iB, I6, I7, dE, e0, I8, I9, Ja, Jb, dF, tl, Jc int32
	var tm, bS, tn, to, tp, tq, Jd, Je, Jf, tr, Jg, Jh, ts, tt, tu, tv int32
	var iC, Ji, Jj, dG, e1, Jk, Jl, Jm, Jn, dH, gt, Jo, tw, bT, tx, ty int32
	var tz, tA, Jp, Jq, Jr, tB, Js, Jt, tC, tD, tE, tF, iD, Ju, Jv, dI int32
	var e2, Jw, Jx, Jy, Jz, dJ, JA, tG, bU, tH, tI, tJ, tK, JB, JC, JD int32
	var tL, JE, JF, tM, tN, tO, tP, iE, JG, JH, dK, e3, JI, JJ, JK, JL int32
	var dL, tQ, JM, tR, bV, tS, tT, tU, tV, JN, JO, JP, tW, JQ, JR, tX int32
	var tY, tZ, t0, e4, JS, JT, JU, JV, aU, JW, JX, JY, JZ, t1, J0, J1 int32
	var t2, t3, t4, t5, t6, e5, J2, J3, J4, J5, dM, J6, t7, J7, J8, bW int32
	var t8, t9, J9, Ka, Kb, ua, Kc, Kd, ub, uc, ud, ue, uf, e6, Ke, Kf int32
	var Kg, Kh, dN, Ki, ug, Kj, Kk, bX, uh, ui, Kl, Km, Kn, uj, Ko, Kp int32
	var uk, ul, um, un, iF, Kq, Kr, bY, Ks, uo, up, Kt, Ku, Kv, uq, ur int32
	var us, ut, uu, uv, uw, ux, Kw, Kx, aV, Ky, uy, Kz, uz, KA, KB, dO int32
	var iG, uA, uB, KC, uC, gu, uD, uE, uF, uG, dP, uH, uI, KD, KE, KF int32
	var uJ, uK, B, C, D, E, F, G, y, al, am, an, ao, ap, e7, e8 int32
	var e9, fa, fb, fc, dQ, dR, dS, dT, dU, dV, dW, uL, gv, gw, gx, gy int32
	var uM, uN, uO, uP, uQ, gz, uR, uS, uT, uU, uV, gA, t, u, v, w int32
	var x, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8, u9, va int32
	var vb, vc, aE, aF, aG, aH, aI, V, W, X, Y, Z, aa, vd, gB, gC int32
	var gD, gE, bZ, b0, b1, gF, ve, vf, vg, b2, b3, b4, b5, b6, L, N int32
	var O, P, Q, vh, l, n, o, p, dX, dY, dZ, d0, d1, d2, vi, iH int32
	var iI, iJ, iK, iL, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, fd, fe, ff, fg, fh, fi, fj, fk, vj, vk, iM, vl, vm, vn, vo int32
	var iN, gG, gH, gI, gJ, gK, gL, gM, vp, vq, vr, vs, vt, vu, vv, vw int32
	var vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM int32
	var vN, vO, vP, vQ, vR, vS, vT, vU, vV, gN, gO, KG, KH, KI, KJ, iO int32
	var iP, iQ, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7, v8, v9 int32
	var wa, wb, wc, wd, we, wf, wg, ab, ac, ad, S, ae, af, ag, ah, ai int32
	var aj, wh, wi, aW, aX, aY, aZ, a0, a1, a2, a3, a4, wj, wk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, gP, gQ, gR, gS, gT, gU, gV, gW, wl, wm int32
	var ft, fu, fv, fw, fx, fy, fz, gX, gY, gZ, g0, g1, g2, g3, wn, wo int32
	var b7, b8, b9, ca, cb, cc, wp, wq, wr, ws, wt, wu, wv, ww, wx, wy int32
	var wz, KK, KL, KM, iR, iS, wA, wB, wC, wD, wE, r, s, KN, wF, KO int32
	var KP, iT, wG, g4, KQ, wH, wI, KR, KS, KT, KU, KV, KW, wJ, iU int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wT, yo, yI, yS, y4, zi, zw, zI, zU, z6, Ag, Aq, AC, AO, A0, Bc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bo, BA, BM, BY, Ca, Ci, CJ, CV, C7, Dj, Dv, DG, DQ, D2, Ee, Eq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = EC, EO, E0, Fa, Fk, Fw, FI, FQ, Gh, Gv, GH, GP, Hh, Hr, HD, HQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H2, Ie, Iq, IC, IO, I0, Jc, Jo, JA, JM, JW, J6, Ki, Ks, KJ
	wK = m.G0
	b = wK - 272
	m.G0 = b
	wL = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[0])))
	if iV == 0 {
		goto ds
	}
	if iV != l0 {
		goto dt
	}
	iU = 0
I:
	m.G0 = b + 272
	return iU
ds:
	iW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iW {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iW + 1
du:
	iX = m.G1
	*(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[0]))) = l0
	fA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[1]))) = fA
	g5 = 0
	if fA != 0 {
		goto dv
	}
	r = g5
	s = 1
b:
	KN = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[0])))
	if wF == 0 {
		goto dw
	}
	KO = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[1])))
	if r^1|base.B2i32(KP == 0) != 0 {
		g4 = wF
		goto dx
	}
	iT = m.G1
	Fn609(m, iT+18670, s, iT+1887)
	a = m.M
	wG = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[0])))
	if wG == 0 {
		goto m
	}
	g4 = wG
dx:
	KQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[0]))) = 0
	wH = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < wH {
		goto m
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = wI
	if wI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
m:
	KV = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[0])))
	if KW != 0 {
		goto dy
	}
	wJ = -1
dz:
	iU = wJ
	goto I
dt:
	wM = m.G1
	wN = m.G6
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	m.Env.PyErr_SetString(m, wO, wM+119507)
	a = m.M
	iU = -1
	goto I
dv:
	iY = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < iY {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = iY + 1
dA:
	iZ = m.G1
	i0 = m.Env.PyImport_AddModuleRef(m, iZ+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[2]))) = i0
	if i0 == 0 {
		r = g5
		s = 1
		goto b
	}
	i1 = m.G1
	i2 = m.Env.PyImport_AddModuleRef(m, i1+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[3]))) = i2
	if i2 == 0 {
		r = g5
		s = 1
		goto b
	}
	i3 = 0
	g6 = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[0])))
	wQ = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[2])))
	wR = m.Env.PyObject_SetAttrString(m, wP, g6+95811, wQ)
	a = m.M
	if !(i3 <= wR) {
		r = i3
		s = 1
		goto b
	}
	wS = m.G7
	g7 = *(*int32)(unsafe.Add(a, uint32(wS)))
	if g7&-65536 == 51314688 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(g7) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(g7)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	g8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g8 + 18675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g8 + 54375
	i4 = b + 64
	wT = m.Env.PyOS_snprintf(m, i4, int32(200), g8+72655, b+32)
	a = m.M
	i5 = 1
	g9 = 0
	wU = m.Env.PyErr_WarnEx(m, g9, i4, i5)
	a = m.M
	if wU < g9 {
		r = g9
		s = i5
		goto b
	}
dB:
	i6 = 0
	wV = m.G1
	i7 = m.Env.PyTuple_New(m, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[4]))) = i7
	if i7 == 0 {
		r = i6
		s = 1
		goto b
	}
	i8 = 0
	i9 = m.G1
	ja = m.Env.PyBytes_FromStringAndSize(m, i9+125320, i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[5]))) = ja
	if ja == 0 {
		r = i8
		s = 1
		goto b
	}
	jb = 0
	jc = m.G1
	jd = m.Env.PyUnicode_FromStringAndSize(m, jc+125320, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[6]))) = jd
	if jd == 0 {
		r = jb
		s = 1
		goto b
	}
	ha = 0
	T = m.Env.PyBytes_FromStringAndSize(m, ha, int32(2940))
	a = m.M
	if T == ha {
		r = ha
		s = 1
		goto b
	}
	d3 = T + 16
	je = 0
	jf = je
	hb = je
dC:
	wW = m.G1
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(wW+163520+hb))))
	cd = jf
	fB = wX | 65280
	a5 = hb + 1
dD:
	if fB&1 == 0 {
		goto dE
	}
	wY = m.G1
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(wY+163520+a5))))
	*(*uint8)(unsafe.Add(a, uint32(d3+cd))) = uint8(wZ)
	jg = 1
	fD = cd + jg
	fE = a5 + jg
dF:
	if 2940 <= uint32(fD) {
		goto dG
	}
	if fB&512 == 0 {
		jf = fD
		hb = fE
		goto dC
	}
	cd = fD
	fB = int32(uint32(fB) >> 1)
	a5 = fE
	goto dD
dG:
	if fE != 1687 {
		goto dH
	}
	hg = 0
	hh = hg
	fF = hg
	hi = hg
dI:
	w3 = m.G1
	w4 = int32(*(*uint16)(unsafe.Add(a, uint32(w3+162832+fF))))
	jk = w4 & 511
	jl = 0
	fG = m.Env.PyUnicode_DecodeUTF8(m, d3+hh, jk, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fG
	if fG == jl {
		fH = fG
		goto J
	}
	if uint32(hi) < 8 {
		fH = fG
		goto J
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fH = w5
J:
	if fH != 0 {
		goto dJ
	}
	jm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jm {
		goto K
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jn
	if jn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	wE = 1
dK:
	r = 0
	s = wE
	goto b
dE:
	jh = a5 + 2
	w0 = m.G1
	ji = w0 + 163520 + a5
	jj = int32(*(*int8)(unsafe.Add(a, uint32(ji))))
	hc = jj & 255
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ji+1))))
	if jj <= -1 {
		goto dL
	}
	hd = jh
	fC = d4
	he = hc
L:
	hf = fC + 3
	if hf == 0 {
		goto dM
	}
	base.MemoryCopy(m, d3+cd, d3+(cd-(he+fC))+-3, hf)
dM:
	fD = hf + cd
	fE = hd
	goto dF
dL:
	if !(base.I32_extend8_s(d4) < 0) {
		hd = jh
		fC = d4 & 31
		he = d4<<2&384 + hc
		goto L
	}
	w1 = m.G1
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(w1+163520+a5+2))))
	hd = a5 + 3
	fC = w2
	he = d4<<7&16256 + hc
	goto L
M:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	r = wC
	s = wD
	goto b
dH:
	KK = m.G1
	KL = m.G6
	KM = *(*int32)(unsafe.Add(a, uint32(KL)))
	m.Env.PyErr_SetString(m, KM, KK+71636)
	a = m.M
	iR = 1
	iS = 0
	wA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < wA {
		r = iS
		s = iR
		goto b
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = wB
	if wB != 0 {
		r = iS
		s = iR
		goto b
	}
	wC = iS
	wD = iR
	goto M
dN:
	hj = jo
	fI = -80
dO:
	jq = m.G1
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(jq+163440+fI+80))))
	jr = w7 & 31
	js = m.Env.PyBytes_FromStringAndSize(m, d3+hj, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jq+956180+fI+992))) = js
	if js != 0 {
		goto dP
	}
	hk = 1
	hl = 0
	jt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jt {
		r = hl
		s = hk
		goto b
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ju
	if ju == 0 {
		wC = hl
		wD = hk
		goto M
	}
	r = hl
	s = hk
	goto b
dJ:
	w6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(w6+956180+fF+312))) = fH
	jo = hh + jk
	jp = hi + 1
	if jp != 150 {
		hh = jo
		fF = fF + 4
		hi = jp
		goto dI
	}
	goto dN
dQ:
	jw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jw {
		goto N
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jx
	if jx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	hm = 312
dR:
	jy = 1
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8+956180+hm)))
	xa = m.Env.PyObject_Hash(m, w9)
	a = m.M
	if xa == -1 {
		wE = jy
		goto dK
	}
	jz = hm + 4
	if jz != 992 {
		hm = jz
		goto dR
	}
	fJ = 0
	xb = m.G1
	jA = m.Env.PyLong_FromLong(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[7]))) = jA
	if jA == fJ {
		r = fJ
		s = jy
		goto b
	}
	jB = 1
	xc = m.G1
	jC = m.Env.PyLong_FromLong(m, jB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[8]))) = jC
	if jC == 0 {
		r = fJ
		s = jB
		goto b
	}
	xd = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xd
	jD = 1
	d5 = m.Env.PyTuple_Pack(m, jD, b+16)
	a = m.M
	if d5 == 0 {
		goto dS
	}
	jE = m.G1
	jF = Fn596(m, 0, jE+777712, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[9]))) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < jG {
		jI = jF
		goto dT
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = jH
	if jH != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
dU:
	xe = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[9])))
	jI = xf
dT:
	if jI != 0 {
		goto O
	}
dS:
	xg = m.Env.PyErr_Occurred(m)
	a = m.M
	if xg == 0 {
		goto O
	}
	r = jD
	s = 1
	goto b
dP:
	jv = fI + 4
	if jv != 0 {
		hj = hj + jr
		fI = jv
		goto dO
	}
	goto dQ
O:
	xh = m.Env.PyErr_Occurred(m)
	a = m.M
	if xh != 0 {
		goto n
	}
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[10])))
	if xj == 0 {
		goto dV
	}
	hn = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[0])))
	xl = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[11])))
	xm = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[12])))
	xn = m.Env.PyObject_SetAttr(m, xk, xl, xm)
	a = m.M
	if xn < 0 {
		goto n
	}
dV:
	ho = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ho == 0 {
		goto n
	}
	xo = m.G1
	xp = m.Env.PyDict_GetItemString(m, ho, xo+18675)
	a = m.M
	if xp != 0 {
		goto dW
	}
	jJ = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[0])))
	xr = m.Env.PyDict_SetItemString(m, ho, jJ+18675, xq)
	a = m.M
	if xr < 0 {
		goto n
	}
dW:
	xs = Fn597(m)
	a = m.M
	if xs < 0 {
		goto n
	}
	xt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xt
	jK = 1
	xu = m.G1
	jL = m.Env.PyTuple_FromArray(m, b+64, jK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[13]))) = jL
	if jL != 0 {
		goto dX
	}
	r = jK
	s = 1
	goto b
n:
	wz = 1
	r = wz
	s = wz
	goto b
dX:
	xv = Fn598(m)
	a = m.M
	if xv < 0 {
		goto n
	}
	xw = Fn599(m)
	a = m.M
	if xw < 0 {
		goto n
	}
	hp = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xx
	xy = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xy
	a6 = 1
	xz = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[16])))
	R = Fn600(m, xz, b+64)
	a = m.M
	if R == 0 {
		r = a6
		s = 33
		goto b
	}
	jM = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[15])))
	cf = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[14])))
	xA = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(xA)+72))
	if jN == 0 {
		goto dY
	}
	xB = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, R, cf)
	a = m.M
	hq = xB
dZ:
	if hq != 0 {
		cg = hq
		goto d0
	}
	xD = m.G4
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = m.Env.PyErr_ExceptionMatches(m, xE)
	a = m.M
	if xF == 0 {
		gO = cf
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	hr = 0
	jO = m.Env.PyModule_GetName(m, R)
	a = m.M
	if jO == hr {
		goto P
	}
	d6 = m.Env.PyUnicode_FromString(m, jO)
	a = m.M
	if d6 == 0 {
		goto P
	}
	xG = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[17])))
	fK = m.Env.PyUnicode_Concat(m, d6, xH)
	a = m.M
	if fK == 0 {
		jP = d6
		goto Q
	}
	hs = m.Env.PyUnicode_Concat(m, fK, cf)
	a = m.M
	if hs != 0 {
		goto d1
	}
	ht = d6
	fL = hr
	hu = 0
	hv = fK
R:
	Fn594(m, hu)
	a = m.M
	Fn594(m, hv)
	a = m.M
	Fn594(m, ht)
	a = m.M
	if fL == 0 {
		gO = cf
		goto u
	}
	cg = fL
d0:
	jR = 0
	jS = 33
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[1])))
	xL = m.Env.PyDict_SetItem(m, xK, cf, cg)
	a = m.M
	if jR <= xL {
		goto d2
	}
	vL = jS
	vM = cg
	vN = R
	vO = 0
	vP = jR
d3:
	vQ = vL
	vR = vM
	vS = vN
	vT = vO
	vU = vP
	vV = 0
d4:
	gN = 0
	ab = vQ
	ac = vR
	ad = gN
	S = vS
	ae = vT
	af = gN
	ag = gN
	ah = vU
	ai = vV
	aj = gN
h:
	wh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < wh {
		goto S
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = wi
	if wi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	if ac == 0 {
		fl = ab
		fm = ad
		fn = ae
		fo = af
		fp = ag
		fq = ah
		fr = ai
		fs = aj
		goto z
	}
	aW = ab
	aX = ac
	aY = ad
	aZ = ae
	a0 = af
	a1 = ag
	a2 = ah
	a3 = ai
	a4 = aj
r:
	wj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < wj {
		fl = aW
		fm = aY
		fn = aZ
		fo = a0
		fp = a1
		fq = a2
		fr = a3
		fs = a4
		goto z
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = wk
	if wk != 0 {
		fl = aW
		fm = aY
		fn = aZ
		fo = a0
		fp = a1
		fq = a2
		fr = a3
		fs = a4
		goto z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	fl = aW
	fm = aY
	fn = aZ
	fo = a0
	fp = a1
	fq = a2
	fr = a3
	fs = a4
z:
	if fp == 0 {
		ft = fl
		fu = fm
		fv = fn
		fw = fo
		fx = fq
		fy = fr
		fz = fs
		goto A
	}
	gP = fl
	gQ = fm
	gR = fn
	gS = fo
	gT = fp
	gU = fq
	gV = fr
	gW = fs
d5:
	wl = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < wl {
		ft = gP
		fu = gQ
		fv = gR
		fw = gS
		fx = gU
		fy = gV
		fz = gW
		goto A
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = wm
	if wm != 0 {
		ft = gP
		fu = gQ
		fv = gR
		fw = gS
		fx = gU
		fy = gV
		fz = gW
		goto A
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	ft = gP
	fu = gQ
	fv = gR
	fw = gS
	fx = gU
	fy = gV
	fz = gW
A:
	if fw == 0 {
		b7 = ft
		b8 = fu
		b9 = fv
		ca = fx
		cb = fy
		cc = fz
		goto B
	}
	gX = ft
	gY = fu
	gZ = fv
	g0 = fw
	g1 = fx
	g2 = fy
	g3 = fz
d6:
	wn = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < wn {
		b7 = gX
		b8 = gY
		b9 = gZ
		ca = g1
		cb = g2
		cc = g3
		goto B
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = wo
	if wo != 0 {
		b7 = gX
		b8 = gY
		b9 = gZ
		ca = g1
		cb = g2
		cc = g3
		goto B
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
	b7 = gX
	b8 = gY
	b9 = gZ
	ca = g1
	cb = g2
	cc = g3
B:
	if cc == 0 {
		goto C
	}
	wp = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < wp {
		goto C
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = wq
	if wq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
C:
	if b8 == 0 {
		goto D
	}
	wr = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < wr {
		goto D
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ws
	if ws != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
D:
	if cb == 0 {
		goto E
	}
	wt = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < wt {
		goto E
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = wu
	if wu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
E:
	if ca == 0 {
		goto F
	}
	wv = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < wv {
		goto F
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ww
	if ww != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
F:
	if b9 == 0 {
		r = a6
		s = b7
		goto b
	}
	wx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < wx {
		r = a6
		s = b7
		goto b
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = wy
	if wy != 0 {
		r = a6
		s = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	r = a6
	s = b7
	goto b
dY:
	xC = m.Env.PyObject_GetAttr(m, R, cf)
	a = m.M
	hq = xC
	goto dZ
T:
	wg = 0
	ab = v8
	ac = wg
	ad = v9
	S = wa
	ae = wb
	af = wc
	ag = wg
	ah = wd
	ai = we
	aj = wf
	goto h
U:
	v7 = 0
	v8 = v1
	v9 = v2
	wa = v3
	wb = v4
	wc = v7
	wd = v5
	we = v6
	wf = v7
	goto T
V:
	v0 = 0
	v1 = vW
	v2 = v0
	v3 = vX
	v4 = vY
	v5 = vZ
	v6 = v0
	goto U
G:
	vW = iO
	vX = iP
	vY = iQ
	vZ = 0
	goto V
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = gO
	KG = m.G1
	KH = m.G3
	KI = *(*int32)(unsafe.Add(a, uint32(KH)))
	KJ = m.Env.PyErr_Format(m, KI, KG+109908, b)
	a = m.M
	iO = 33
	iP = R
	iQ = 0
	goto G
Q:
	jQ = 0
	ht = jP
	fL = hr
	hu = jQ
	hv = jQ
	goto R
P:
	jP = 0
	goto Q
d1:
	xI = m.Env.PyImport_GetModule(m, hs)
	a = m.M
	ht = d6
	fL = xI
	hu = hs
	hv = fK
	goto R
d2:
	jT = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jT {
		goto W
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jU
	if jU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
W:
	xM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(xM)+72))
	if jV == 0 {
		goto d7
	}
	xN = m.T0[jV].(func(*base.Module, int32, int32) int32)(m, R, ce)
	a = m.M
	hw = xN
d8:
	if hw != 0 {
		ch = hw
		goto X
	}
	xP = m.G4
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	xR = m.Env.PyErr_ExceptionMatches(m, xQ)
	a = m.M
	if xR != 0 {
		goto d9
	}
	gO = ce
	goto u
d7:
	xO = m.Env.PyObject_GetAttr(m, R, ce)
	a = m.M
	hw = xO
	goto d8
X:
	jZ = 0
	xV = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[1])))
	xX = m.Env.PyDict_SetItem(m, xW, ce, ch)
	a = m.M
	if jZ <= xX {
		goto ea
	}
	ci = 0
	ab = jS
	ac = ch
	ad = ci
	S = R
	ae = ci
	af = jZ
	ag = ci
	ah = ci
	ai = ci
	aj = ci
	goto h
d9:
	m.Env.PyErr_Clear(m)
	a = m.M
	hx = 0
	jW = m.Env.PyModule_GetName(m, R)
	a = m.M
	if jW == hx {
		goto Y
	}
	d7 = m.Env.PyUnicode_FromString(m, jW)
	a = m.M
	if d7 == 0 {
		goto Y
	}
	xS = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[17])))
	fM = m.Env.PyUnicode_Concat(m, d7, xT)
	a = m.M
	if fM == 0 {
		jX = d7
		goto Z
	}
	hy = m.Env.PyUnicode_Concat(m, fM, ce)
	a = m.M
	if hy != 0 {
		goto eb
	}
	fN = hx
	hz = 0
	hA = d7
	hB = fM
aa:
	Fn594(m, hz)
	a = m.M
	Fn594(m, hB)
	a = m.M
	Fn594(m, hA)
	a = m.M
	if fN != 0 {
		ch = fN
		goto X
	}
	gO = ce
	goto u
Z:
	jY = 0
	fN = hx
	hz = jY
	hA = jX
	hB = jY
	goto aa
Y:
	jX = 0
	goto Z
eb:
	xU = m.Env.PyImport_GetModule(m, hy)
	a = m.M
	fN = xU
	hz = hy
	hA = d7
	hB = fM
	goto aa
ea:
	j0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j0 {
		goto ab
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j1
	if j1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ab:
	j2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < j2 {
		goto ac
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = j3
	if j3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	d8 = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xY
	xZ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xZ
	x0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x0
	x1 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x1
	x2 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x2
	cj = Fn601(m, b+64, 5)
	a = m.M
	if cj == 0 {
		r = a6
		s = 35
		goto b
	}
	fO = 0
	j4 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[1])))
	x4 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[23])))
	x5 = m.Env.PyDict_SetItem(m, x3, x4, cj)
	a = m.M
	if !(fO <= x5) {
		iO = 35
		iP = cj
		iQ = fO
		goto G
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < j5 {
		goto ad
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = j6
	if j6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ad:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		r = a6
		s = 37
		goto b
	}
	fP = 37
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[14])))
	aD = Fn602(m, x7)
	a = m.M
	if aD == 0 {
		iO = fP
		iP = ak
		iQ = fO
		goto G
	}
	fQ = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[4])))
	j7 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[18])))
	x9 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[24])))
	ya = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[25])))
	U = Fn603(m, aD, x8, j7, j7, ak, x9, ya)
	a = m.M
	if U == 0 {
		vL = fP
		vM = aD
		vN = ak
		vO = fO
		vP = 0
		goto d3
	}
	yb = *(*int32)(unsafe.Add(a, uint32(U)+4))
	yc = m.G16
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[4])))
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[26])))
	if yb != yc {
		goto ec
	}
	yd = m.Env.PyDict_SetItem(m, U, ka, j9)
	a = m.M
	kb = yd
ed:
	kc = 0
	if kc <= kb {
		goto ee
	}
	hD = 43
	hE = kc
ae:
	vp = hD
	vq = aD
	vr = ak
	vs = hE
	vt = U
	vu = 0
ef:
	vv = vp
	vw = vq
	vx = vr
	vy = vs
	vz = vt
	vA = vu
	vB = 0
eg:
	vC = vv
	vD = vw
	vE = 0
	vF = vx
	vG = vy
	vH = vz
	vI = vA
	vJ = vB
eh:
	vK = 0
	ab = vC
	ac = vD
	ad = vE
	S = vF
	ae = vG
	af = vK
	ag = vH
	ah = vI
	ai = vJ
	aj = vK
	goto h
ec:
	ye = m.Env.PyObject_SetItem(m, U, ka, j9)
	a = m.M
	kb = ye
	goto ed
ei:
	yo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	kg = 0
	kh = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[1])))
	yq = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[18])))
	yr = m.Env.PyDict_SetItem(m, yp, yq, a7)
	a = m.M
	if yr < kg {
		gG = fP
		gH = aD
		gI = kg
		gJ = ak
		gK = a7
		gL = U
		goto v
	}
	ki = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ki {
		goto af
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kj
	if kj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
af:
	kk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kk {
		goto ag
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kl
	if kl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	km = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < km {
		goto ah
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kn
	if kn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ah:
	ko = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ko {
		goto ai
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kp
	if kp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ai:
	ys = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[18])))
	ck = Fn602(m, yt)
	a = m.M
	if ck != 0 {
		goto ej
	}
	r = 1
	s = 57
	goto b
ee:
	yf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	yg = m.G16
	yh = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[27])))
	if yf != yg {
		goto ek
	}
	yi = m.G5
	yj = m.Env.PyDict_SetItem(m, U, kd, yi)
	a = m.M
	ke = yj
el:
	hC = 0
	if hC <= ke {
		goto em
	}
	hD = 46
	hE = hC
	goto ae
ek:
	yk = m.G5
	yl = m.Env.PyObject_SetItem(m, U, kd, yk)
	a = m.M
	ke = yl
	goto el
em:
	kf = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[18])))
	yn = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[4])))
	a7 = Fn604(m, aD, ym, yn, U, ak, 1)
	a = m.M
	if a7 != 0 {
		goto ei
	}
	hD = fP
	hE = hC
	goto ae
v:
	gM = 0
	ab = gG
	ac = gH
	ad = gI
	S = gJ
	ae = gM
	af = gK
	ag = gL
	ah = gM
	ai = gM
	aj = gM
	goto h
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ck
	kq = 0
	kr = 57
	J = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if J == 0 {
		vW = kr
		vX = ck
		vY = 0
		vZ = kq
		goto V
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ks {
		goto aj
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kt
	if kt != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aj:
	ku = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ku {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ku + 1
en:
	f = Fn605(m, J)
	a = m.M
	if f != 0 {
		goto eo
	}
	hF = 0
	vk = kr
	iM = J
	vl = hF
	vm = hF
	vn = kq
	vo = hF
ep:
	iN = 0
	ab = vk
	ac = iM
	ad = vl
	S = iM
	ae = vm
	af = iN
	ag = iN
	ah = vn
	ai = vo
	aj = iN
	goto h
eo:
	kv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kv {
		goto ak
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kw
	if kw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	kx = 0
	g = Fn606(m, kx, f)
	a = m.M
	if g != 0 {
		goto eq
	}
	al = 57
	am = J
	an = kx
	ao = f
	ap = 0
k:
	e7 = al
	e8 = am
	e9 = 0
	fa = an
	fb = ao
	fc = ap
w:
	dQ = e7
	dR = e8
	dS = e9
	dT = fa
	dU = fb
	dV = 0
	dW = fc
s:
	uL = 0
	aW = dQ
	aX = dR
	aY = dS
	aZ = uL
	a0 = dT
	a1 = dU
	a2 = uL
	a3 = dV
	a4 = dW
	goto r
t:
	vj = 0
	ab = fd
	ac = vj
	ad = fe
	S = ff
	ae = fg
	af = fh
	ag = fi
	ah = fj
	ai = fk
	aj = vj
	goto h
i:
	fd = aw
	fe = 0
	ff = ax
	fg = ay
	fh = az
	fi = aA
	fj = aB
	fk = aC
	goto t
j:
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = au
	aB = av
	aC = 0
	goto i
H:
	aq = iH
	ar = iI
	as = iJ
	at = iK
	au = iL
	av = 0
	goto j
q:
	vi = 0
	fd = dX
	fe = dY
	ff = dZ
	fg = d0
	fh = d1
	fi = d2
	fj = vi
	fk = vi
	goto t
a:
	iH = l
	iI = n
	iJ = 0
	iK = o
	iL = p
	goto H
f:
	vh = 0
	aw = L
	ax = N
	ay = vh
	az = O
	aA = P
	aB = vh
	aC = Q
	goto i
o:
	aq = b2
	ar = b3
	as = 0
	at = b4
	au = b5
	av = b6
	goto j
al:
	aw = ve
	ax = g
	ay = 0
	az = c
	aA = f
	aB = vf
	aC = vg
	goto i
p:
	gF = 0
	ab = bZ
	ac = b0
	ad = b1
	S = g
	ae = gF
	af = c
	ag = f
	ah = gF
	ai = gF
	aj = gF
	goto h
x:
	gE = 0
	ab = gB
	ac = gC
	ad = gE
	S = g
	ae = gE
	af = c
	ag = f
	ah = gE
	ai = gE
	aj = gD
	goto h
g:
	vd = 0
	fd = V
	fe = W
	ff = X
	fg = vd
	fh = Y
	fi = Z
	fj = vd
	fk = aa
	goto t
l:
	dX = aE
	dY = aF
	dZ = aG
	d0 = 0
	d1 = aH
	d2 = aI
	goto q
am:
	vc = 0
	ab = u4
	ac = u5
	ad = vc
	S = u6
	ae = u7
	af = u8
	ag = u9
	ah = va
	ai = vb
	aj = vc
	goto h
an:
	u4 = uX
	u5 = uY
	u6 = uZ
	u7 = u0
	u8 = u1
	u9 = u2
	va = u3
	vb = 0
	goto am
c:
	uW = 0
	uX = t
	uY = u
	uZ = v
	u0 = uW
	u1 = w
	u2 = x
	u3 = uW
	goto an
ao:
	r = 1
	s = 169
	goto b
ap:
	gA = 0
	gX = uT
	gY = gA
	gZ = gA
	g0 = uU
	g1 = gA
	g2 = gA
	g3 = uV
	goto d6
aq:
	uT = uR
	uU = uS
	uV = 0
	goto ap
ar:
	gz = 0
	gP = uN
	gQ = gz
	gR = uO
	gS = gz
	gT = uP
	gU = uQ
	gV = gz
	gW = gz
	goto d5
y:
	uM = 0
	aq = gv
	ar = gw
	as = uM
	at = gx
	au = gy
	av = uM
	goto j
as:
	r = 1
	s = 289
	goto b
eq:
	ky = 0
	hG = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[19])))
	yu = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[24])))
	yv = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[28])))
	c = Fn603(m, g, f, kz, kz, ky, yu, yv)
	a = m.M
	if c == 0 {
		vp = 57
		vq = J
		vr = g
		vs = 0
		vt = f
		vu = ky
		goto ef
	}
	if f == J {
		goto at
	}
	kA = 0
	yw = m.G1
	yx = m.Env.PyDict_SetItemString(m, c, yw+96764, J)
	a = m.M
	if kA <= yx {
		goto at
	}
	B = 57
	C = J
	D = g
	E = c
	F = f
	G = kA
e:
	uX = B
	uY = C
	uZ = D
	u0 = 0
	u1 = E
	u2 = F
	u3 = G
	goto an
d:
	al = y
	am = e
	an = j
	ao = k
	ap = 0
	goto k
at:
	kB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kB {
		goto au
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kC
	if kC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	yy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yz = m.G16
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[4])))
	kF = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[26])))
	if yy != yz {
		goto er
	}
	yA = m.Env.PyDict_SetItem(m, c, kF, kE)
	a = m.M
	kG = yA
es:
	fR = 0
	if fR <= kG {
		goto et
	}
	iH = 68
	iI = g
	iJ = fR
	iK = c
	iL = f
	goto H
er:
	yB = m.Env.PyObject_SetItem(m, c, kF, kE)
	a = m.M
	kG = yB
	goto es
et:
	fS = 70
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[15])))
	cl = Fn602(m, yD)
	a = m.M
	if cl == 0 {
		iH = fS
		iI = g
		iJ = fR
		iK = c
		iL = f
		goto H
	}
	d9 = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[29])))
	yF = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[24])))
	yG = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[1])))
	yH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[30])))
	cm = Fn607(m, d9+776816, yE, yF, yG, yH)
	a = m.M
	if cm == 0 {
		dX = fS
		dY = cl
		dZ = g
		d0 = fR
		d1 = c
		d2 = f
		goto q
	}
	yI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kH
	a8 = Fn608(m, cl, b+68, -2147483647, kH)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kI {
		goto av
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kJ
	if kJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
av:
	kK = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kK {
		goto aw
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kL
	if kL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aw:
	if a8 == 0 {
		l = fS
		n = g
		o = c
		p = f
		goto a
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yK = m.G16
	yL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[31])))
	if yJ != yK {
		goto eu
	}
	yM = m.Env.PyDict_SetItem(m, c, kM, a8)
	a = m.M
	kN = yM
ev:
	kO = 0
	if kN < kO {
		gG = fS
		gH = a8
		gI = kO
		gJ = g
		gK = c
		gL = f
		goto v
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kP {
		goto ax
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kQ
	if kQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ax:
	kR = 74
	ea = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[32])))
	yP = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[24])))
	yQ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1])))
	yR = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[33])))
	aJ = Fn607(m, ea+776832, yO, yP, yQ, yR)
	a = m.M
	if aJ == 0 {
		l = kR
		n = g
		o = c
		p = f
		goto a
	}
	yS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	yT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yU = m.G16
	yV = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[34])))
	if yT != yU {
		goto ew
	}
	yW = m.Env.PyDict_SetItem(m, c, kS, aJ)
	a = m.M
	kT = yW
ex:
	kU = 0
	if kT < kU {
		gG = kR
		gH = aJ
		gI = kU
		gJ = g
		gK = c
		gL = f
		goto v
	}
	kV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kV {
		goto ay
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kW
	if kW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ay:
	hH = 0
	kX = 79
	yY = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[15])))
	cn = Fn602(m, yZ)
	a = m.M
	if cn == hH {
		L = kX
		N = g
		O = c
		P = f
		Q = hH
		goto f
	}
	eb = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[35])))
	y1 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[24])))
	y2 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	y3 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[36])))
	co = Fn607(m, eb+776848, y0, y1, y2, y3)
	a = m.M
	if co != 0 {
		goto ey
	}
	aw = 78
	ax = g
	ay = 0
	az = c
	aA = f
	aB = cn
	aC = hH
	goto i
eu:
	yN = m.Env.PyObject_SetItem(m, c, kM, a8)
	a = m.M
	kN = yN
	goto ev
ew:
	yX = m.Env.PyObject_SetItem(m, c, kS, aJ)
	a = m.M
	kT = yX
	goto ex
ey:
	y4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kY
	ec = Fn608(m, cn, b+68, -2147483647, kY)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kZ {
		goto az
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = k0
	if k0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
az:
	k1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < k1 {
		goto aA
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = k2
	if k2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aA:
	if ec == 0 {
		l = kX
		n = g
		o = c
		p = f
		goto a
	}
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hI
	y5 = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ec
	a9 = Fn608(m, y6, b+68, -2147483647, hI)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < k3 {
		goto aB
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = k4
	if k4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aB:
	if a9 == 0 {
		aq = 78
		ar = g
		as = 0
		at = c
		au = f
		av = hI
		goto j
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y8 = m.G16
	y9 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[38])))
	if y7 != y8 {
		goto ez
	}
	za = m.Env.PyDict_SetItem(m, c, k5, a9)
	a = m.M
	k6 = za
eA:
	k7 = 0
	if k7 <= k6 {
		goto eB
	}
	bZ = 78
	b0 = a9
	b1 = k7
	goto p
ez:
	zb = m.Env.PyObject_SetItem(m, c, k5, a9)
	a = m.M
	k6 = zb
	goto eA
eB:
	k8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < k8 {
		goto aC
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = k9
	if k9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aC:
	hJ = 0
	la = 88
	zc = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[15])))
	cp = Fn602(m, zd)
	a = m.M
	if cp == hJ {
		b2 = la
		b3 = g
		b4 = c
		b5 = f
		b6 = hJ
		goto o
	}
	ed = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[39])))
	zf = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[24])))
	zg = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	zh = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[40])))
	cq = Fn607(m, ed+776864, ze, zf, zg, zh)
	a = m.M
	if cq == 0 {
		aq = 87
		ar = g
		as = cp
		at = c
		au = f
		av = hJ
		goto j
	}
	zi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cq
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lb
	ee = Fn608(m, cp, b+68, -2147483647, lb)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lc {
		goto aD
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ld
	if ld != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aD:
	le = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < le {
		goto aE
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lf
	if lf != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aE:
	if ee == 0 {
		l = la
		n = g
		o = c
		p = f
		goto a
	}
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hK
	zj = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	ba = Fn608(m, zk, b+68, -2147483647, hK)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < lg {
		goto aF
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = lh
	if lh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aF:
	if ba == 0 {
		aq = 87
		ar = g
		as = 0
		at = c
		au = f
		av = hK
		goto j
	}
	zl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zm = m.G16
	zn = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[41])))
	if zl != zm {
		goto eC
	}
	zo = m.Env.PyDict_SetItem(m, c, li, ba)
	a = m.M
	lj = zo
eD:
	lk = 0
	if lk <= lj {
		goto eE
	}
	bZ = 87
	b0 = ba
	b1 = lk
	goto p
eC:
	zp = m.Env.PyObject_SetItem(m, c, li, ba)
	a = m.M
	lj = zp
	goto eD
eE:
	ll = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ll {
		goto aG
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lm
	if lm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aG:
	hL = 0
	fT = 96
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[15])))
	cr = Fn602(m, zr)
	a = m.M
	if cr == hL {
		b2 = fT
		b3 = g
		b4 = c
		b5 = f
		b6 = hL
		goto o
	}
	ef = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[42])))
	zt = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[24])))
	zu = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[1])))
	zv = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[43])))
	cs = Fn607(m, ef+776880, zs, zt, zu, zv)
	a = m.M
	if cs == 0 {
		ve = fT
		vf = hL
		vg = cr
		goto al
	}
	zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ln
	bb = Fn608(m, cr, b+68, -2147483647, ln)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lo {
		goto aH
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = lp
	if lp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aH:
	lq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lq {
		goto aI
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lr
	if lr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aI:
	if bb == 0 {
		l = fT
		n = g
		o = c
		p = f
		goto a
	}
	zx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zy = m.G16
	zz = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[44])))
	if zx != zy {
		goto eF
	}
	zA = m.Env.PyDict_SetItem(m, c, ls, bb)
	a = m.M
	lt = zA
eG:
	lu = 0
	if lt < lu {
		bZ = fT
		b0 = bb
		b1 = lu
		goto p
	}
	lv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lv {
		goto aJ
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lw
	if lw != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aJ:
	hM = 0
	fU = 101
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[15])))
	ct = Fn602(m, zD)
	a = m.M
	if ct == hM {
		b2 = fU
		b3 = g
		b4 = c
		b5 = f
		b6 = hM
		goto o
	}
	eg = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[45])))
	zF = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[24])))
	zG = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[1])))
	zH = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[46])))
	cu = Fn607(m, eg+776896, zE, zF, zG, zH)
	a = m.M
	if cu != 0 {
		goto eH
	}
	aq = fU
	ar = g
	as = ct
	at = c
	au = f
	av = hM
	goto j
eF:
	zB = m.Env.PyObject_SetItem(m, c, ls, bb)
	a = m.M
	lt = zB
	goto eG
eH:
	zI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lx
	bc = Fn608(m, ct, b+68, -2147483647, lx)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ly {
		goto aK
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lz
	if lz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aK:
	lA = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lA {
		goto aL
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lB
	if lB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aL:
	if bc == 0 {
		l = fU
		n = g
		o = c
		p = f
		goto a
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zK = m.G16
	zL = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[47])))
	if zJ != zK {
		goto eI
	}
	zM = m.Env.PyDict_SetItem(m, c, lC, bc)
	a = m.M
	lD = zM
eJ:
	lE = 0
	if lD < lE {
		bZ = fU
		b0 = bc
		b1 = lE
		goto p
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lF {
		goto aM
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lG
	if lG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aM:
	hN = 0
	fV = 106
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[15])))
	cv = Fn602(m, zP)
	a = m.M
	if cv == hN {
		b2 = fV
		b3 = g
		b4 = c
		b5 = f
		b6 = hN
		goto o
	}
	eh = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[48])))
	zR = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[24])))
	zS = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	zT = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[49])))
	cw = Fn607(m, eh+776912, zQ, zR, zS, zT)
	a = m.M
	if cw != 0 {
		goto eK
	}
	lH = 0
	fd = fV
	fe = cv
	ff = g
	fg = lH
	fh = c
	fi = f
	fj = hN
	fk = lH
	goto t
eI:
	zN = m.Env.PyObject_SetItem(m, c, lC, bc)
	a = m.M
	lD = zN
	goto eJ
eK:
	zU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	lI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lI
	bd = Fn608(m, cv, b+68, -2147483647, lI)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lJ {
		goto aN
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lK
	if lK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aN:
	lL = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lL {
		goto aO
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lM
	if lM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aO:
	if bd == 0 {
		l = fV
		n = g
		o = c
		p = f
		goto a
	}
	zV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zW = m.G16
	zX = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[50])))
	if zV != zW {
		goto eL
	}
	zY = m.Env.PyDict_SetItem(m, c, lN, bd)
	a = m.M
	lO = zY
eM:
	lP = 0
	if lO < lP {
		bZ = fV
		b0 = bd
		b1 = lP
		goto p
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lQ {
		goto aP
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lR
	if lR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aP:
	hO = 0
	fW = 111
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[15])))
	cx = Fn602(m, z1)
	a = m.M
	if cx == hO {
		b2 = fW
		b3 = g
		b4 = c
		b5 = f
		b6 = hO
		goto o
	}
	ei = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[51])))
	z3 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[24])))
	z4 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[1])))
	z5 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[52])))
	cy = Fn607(m, ei+776928, z2, z3, z4, z5)
	a = m.M
	if cy == 0 {
		ve = fW
		vf = hO
		vg = cx
		goto al
	}
	z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	lS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lS
	be = Fn608(m, cx, b+68, -2147483647, lS)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lT {
		goto aQ
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lU
	if lU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aQ:
	lV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lV {
		goto aR
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lW
	if lW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aR:
	if be == 0 {
		l = fW
		n = g
		o = c
		p = f
		goto a
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z8 = m.G16
	z9 = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[53])))
	if z7 != z8 {
		goto eN
	}
	Aa = m.Env.PyDict_SetItem(m, c, lX, be)
	a = m.M
	lY = Aa
eO:
	lZ = 0
	if lY < lZ {
		bZ = fW
		b0 = be
		b1 = lZ
		goto p
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < l1 {
		goto aS
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = l2
	if l2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aS:
	l3 = 116
	ej = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[54])))
	Ad = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[24])))
	Ae = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	Af = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[55])))
	aK = Fn607(m, ej+776944, Ac, Ad, Ae, Af)
	a = m.M
	if aK == 0 {
		l = l3
		n = g
		o = c
		p = f
		goto a
	}
	Ag = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ai = m.G16
	Aj = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[56])))
	if Ah != Ai {
		goto eP
	}
	Ak = m.Env.PyDict_SetItem(m, c, l4, aK)
	a = m.M
	l5 = Ak
eQ:
	l6 = 0
	if l5 < l6 {
		bZ = l3
		b0 = aK
		b1 = l6
		goto p
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < l7 {
		goto aT
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = l8
	if l8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aT:
	l9 = 120
	ek = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[57])))
	An = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[24])))
	Ao = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[1])))
	Ap = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[58])))
	aL = Fn607(m, ek+776960, Am, An, Ao, Ap)
	a = m.M
	if aL == 0 {
		l = l9
		n = g
		o = c
		p = f
		goto a
	}
	Aq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	Ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	As = m.G16
	At = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[59])))
	if Ar != As {
		goto eR
	}
	Au = m.Env.PyDict_SetItem(m, c, ma, aL)
	a = m.M
	mb = Au
eS:
	mc = 0
	if mb < mc {
		gB = l9
		gC = aL
		gD = mc
		goto x
	}
	md = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < md {
		goto aU
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = me
	if me != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aU:
	hP = 0
	fX = 124
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[15])))
	cz = Fn602(m, Ax)
	a = m.M
	if cz == hP {
		L = fX
		N = g
		O = c
		P = f
		Q = hP
		goto f
	}
	el = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[60])))
	Az = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[24])))
	AA = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[1])))
	AB = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[61])))
	cA = Fn607(m, el+776976, Ay, Az, AA, AB)
	a = m.M
	if cA != 0 {
		goto eT
	}
	aw = fX
	ax = g
	ay = cz
	az = c
	aA = f
	aB = 0
	aC = hP
	goto i
eL:
	zZ = m.Env.PyObject_SetItem(m, c, lN, bd)
	a = m.M
	lO = zZ
	goto eM
eN:
	Ab = m.Env.PyObject_SetItem(m, c, lX, be)
	a = m.M
	lY = Ab
	goto eO
eP:
	Al = m.Env.PyObject_SetItem(m, c, l4, aK)
	a = m.M
	l5 = Al
	goto eQ
eR:
	Av = m.Env.PyObject_SetItem(m, c, ma, aL)
	a = m.M
	mb = Av
	goto eS
eT:
	AC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mf
	bf = Fn608(m, cz, b+68, -2147483647, mf)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mg {
		goto aV
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mh
	if mh != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aV:
	mi = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mi {
		goto aW
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mj
	if mj != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aW:
	if bf == 0 {
		l = fX
		n = g
		o = c
		p = f
		goto a
	}
	AD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AE = m.G16
	AF = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[62])))
	if AD != AE {
		goto eU
	}
	AG = m.Env.PyDict_SetItem(m, c, mk, bf)
	a = m.M
	ml = AG
eV:
	mm = 0
	if ml < mm {
		gB = fX
		gC = bf
		gD = mm
		goto x
	}
	mn = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mn {
		goto aX
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mo
	if mo != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aX:
	hQ = 0
	fY = 129
	AI = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[15])))
	cB = Fn602(m, AJ)
	a = m.M
	if cB == hQ {
		L = fY
		N = g
		O = c
		P = f
		Q = hQ
		goto f
	}
	em = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[63])))
	AL = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[24])))
	AM = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[1])))
	AN = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[64])))
	cC = Fn607(m, em+776992, AK, AL, AM, AN)
	a = m.M
	if cC == 0 {
		V = fY
		W = cB
		X = g
		Y = c
		Z = f
		aa = hQ
		goto g
	}
	AO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mp
	bg = Fn608(m, cB, b+68, -2147483647, mp)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mq {
		goto aY
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = mr
	if mr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aY:
	ms = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ms {
		goto aZ
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mt
	if mt != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aZ:
	if bg == 0 {
		l = fY
		n = g
		o = c
		p = f
		goto a
	}
	AP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AQ = m.G16
	AR = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[65])))
	if AP != AQ {
		goto eW
	}
	AS = m.Env.PyDict_SetItem(m, c, mu, bg)
	a = m.M
	mv = AS
eX:
	mw = 0
	if mv < mw {
		gB = fY
		gC = bg
		gD = mw
		goto x
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mx {
		goto a0
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = my
	if my != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a0:
	hR = 0
	fZ = 134
	AU = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[15])))
	cD = Fn602(m, AV)
	a = m.M
	if cD == hR {
		aE = fZ
		aF = hR
		aG = g
		aH = c
		aI = f
		goto l
	}
	en = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[66])))
	AX = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[24])))
	AY = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[1])))
	AZ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[67])))
	cE = Fn607(m, en+777008, AW, AX, AY, AZ)
	a = m.M
	if cE == 0 {
		V = fZ
		W = hR
		X = g
		Y = c
		Z = f
		aa = cD
		goto g
	}
	A0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	mz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mz
	bh = Fn608(m, cD, b+68, -2147483647, mz)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mA {
		goto a1
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = mB
	if mB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
a1:
	mC = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mC {
		goto a2
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = mD
	if mD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a2:
	if bh == 0 {
		l = fZ
		n = g
		o = c
		p = f
		goto a
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A2 = m.G16
	A3 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[68])))
	if A1 != A2 {
		goto eY
	}
	A4 = m.Env.PyDict_SetItem(m, c, mE, bh)
	a = m.M
	mF = A4
eZ:
	mG = 0
	if mF < mG {
		gB = fZ
		gC = bh
		gD = mG
		goto x
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mH {
		goto a3
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mI
	if mI != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a3:
	hS = 0
	f0 = 139
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[15])))
	cF = Fn602(m, A7)
	a = m.M
	if cF == hS {
		L = f0
		N = g
		O = c
		P = f
		Q = hS
		goto f
	}
	eo = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[69])))
	A9 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[24])))
	Ba = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	Bb = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[70])))
	cG = Fn607(m, eo+777024, A8, A9, Ba, Bb)
	a = m.M
	if cG != 0 {
		goto e0
	}
	aw = f0
	ax = g
	ay = cF
	az = c
	aA = f
	aB = 0
	aC = hS
	goto i
eU:
	AH = m.Env.PyObject_SetItem(m, c, mk, bf)
	a = m.M
	ml = AH
	goto eV
eW:
	AT = m.Env.PyObject_SetItem(m, c, mu, bg)
	a = m.M
	mv = AT
	goto eX
eY:
	A5 = m.Env.PyObject_SetItem(m, c, mE, bh)
	a = m.M
	mF = A5
	goto eZ
e0:
	Bc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mJ
	bi = Fn608(m, cF, b+68, -2147483647, mJ)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mK {
		goto a4
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mL
	if mL != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
a4:
	mM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < mM {
		goto a5
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = mN
	if mN != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
a5:
	if bi == 0 {
		l = f0
		n = g
		o = c
		p = f
		goto a
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Be = m.G16
	Bf = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[71])))
	if Bd != Be {
		goto e1
	}
	Bg = m.Env.PyDict_SetItem(m, c, mO, bi)
	a = m.M
	mP = Bg
e2:
	if mP < 0 {
		t = f0
		u = bi
		v = g
		w = c
		x = f
		goto c
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < mQ {
		goto a6
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = mR
	if mR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a6:
	hT = 0
	f1 = 144
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[15])))
	cH = Fn602(m, Bj)
	a = m.M
	if cH == hT {
		L = f1
		N = g
		O = c
		P = f
		Q = hT
		goto f
	}
	ep = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[72])))
	Bl = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[24])))
	Bm = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[1])))
	Bn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[73])))
	cI = Fn607(m, ep+777040, Bk, Bl, Bm, Bn)
	a = m.M
	if cI == 0 {
		V = f1
		W = cH
		X = g
		Y = c
		Z = f
		aa = hT
		goto g
	}
	Bo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mS
	bj = Fn608(m, cH, b+68, -2147483647, mS)
	a = m.M
	mT = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mT {
		goto a7
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = mU
	if mU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
a7:
	mV = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < mV {
		goto a8
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mW
	if mW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
a8:
	if bj == 0 {
		l = f1
		n = g
		o = c
		p = f
		goto a
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bq = m.G16
	Br = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[74])))
	if Bp != Bq {
		goto e3
	}
	Bs = m.Env.PyDict_SetItem(m, c, mX, bj)
	a = m.M
	mY = Bs
e4:
	if mY < 0 {
		t = f1
		u = bj
		v = g
		w = c
		x = f
		goto c
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mZ {
		goto a9
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = m0
	if m0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a9:
	hU = 0
	f2 = 149
	Bu = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[15])))
	cJ = Fn602(m, Bv)
	a = m.M
	if cJ == hU {
		aE = f2
		aF = hU
		aG = g
		aH = c
		aI = f
		goto l
	}
	eq = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[75])))
	Bx = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[24])))
	By = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[1])))
	Bz = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[76])))
	cK = Fn607(m, eq+777056, Bw, Bx, By, Bz)
	a = m.M
	if cK == 0 {
		V = f2
		W = hU
		X = g
		Y = c
		Z = f
		aa = cJ
		goto g
	}
	BA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	m1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = m1
	bk = Fn608(m, cJ, b+68, -2147483647, m1)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < m2 {
		goto ba
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = m3
	if m3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ba:
	m4 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < m4 {
		goto bb
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = m5
	if m5 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bb:
	if bk == 0 {
		l = f2
		n = g
		o = c
		p = f
		goto a
	}
	BB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BC = m.G16
	BD = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[77])))
	if BB != BC {
		goto e5
	}
	BE = m.Env.PyDict_SetItem(m, c, m6, bk)
	a = m.M
	m7 = BE
e6:
	if m7 < 0 {
		t = f2
		u = bk
		v = g
		w = c
		x = f
		goto c
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < m8 {
		goto bc
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = m9
	if m9 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bc:
	hV = 0
	f3 = 154
	BG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[15])))
	cL = Fn602(m, BH)
	a = m.M
	if cL == hV {
		L = f3
		N = g
		O = c
		P = f
		Q = hV
		goto f
	}
	er = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[78])))
	BJ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[24])))
	BK = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[1])))
	BL = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[79])))
	cM = Fn607(m, er+777072, BI, BJ, BK, BL)
	a = m.M
	if cM != 0 {
		goto e7
	}
	aw = f3
	ax = g
	ay = cL
	az = c
	aA = f
	aB = 0
	aC = hV
	goto i
e1:
	Bh = m.Env.PyObject_SetItem(m, c, mO, bi)
	a = m.M
	mP = Bh
	goto e2
e3:
	Bt = m.Env.PyObject_SetItem(m, c, mX, bj)
	a = m.M
	mY = Bt
	goto e4
e5:
	BF = m.Env.PyObject_SetItem(m, c, m6, bk)
	a = m.M
	m7 = BF
	goto e6
e7:
	BM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = na
	bl = Fn608(m, cL, b+68, -2147483647, na)
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < nb {
		goto bd
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = nc
	if nc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bd:
	nd = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nd {
		goto be
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ne
	if ne != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
be:
	if bl == 0 {
		l = f3
		n = g
		o = c
		p = f
		goto a
	}
	BN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BO = m.G16
	BP = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[80])))
	if BN != BO {
		goto e8
	}
	BQ = m.Env.PyDict_SetItem(m, c, nf, bl)
	a = m.M
	ng = BQ
e9:
	if ng < 0 {
		t = f3
		u = bl
		v = g
		w = c
		x = f
		goto c
	}
	nh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < nh {
		goto bf
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ni
	if ni != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bf:
	hW = 0
	f4 = 159
	BS = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[15])))
	cN = Fn602(m, BT)
	a = m.M
	if cN == hW {
		L = f4
		N = g
		O = c
		P = f
		Q = hW
		goto f
	}
	es = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[81])))
	BV = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[24])))
	BW = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1])))
	BX = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[82])))
	cO = Fn607(m, es+777088, BU, BV, BW, BX)
	a = m.M
	if cO == 0 {
		V = f4
		W = cN
		X = g
		Y = c
		Z = f
		aa = hW
		goto g
	}
	BY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nj
	bm = Fn608(m, cN, b+68, -2147483647, nj)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nk {
		goto bg
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nl
	if nl != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bg:
	nm = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nm {
		goto bh
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = nn
	if nn != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bh:
	if bm == 0 {
		l = f4
		n = g
		o = c
		p = f
		goto a
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B0 = m.G16
	B1 = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[83])))
	if BZ != B0 {
		goto fa
	}
	B2 = m.Env.PyDict_SetItem(m, c, no, bm)
	a = m.M
	np = B2
fb:
	if np < 0 {
		t = f4
		u = bm
		v = g
		w = c
		x = f
		goto c
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nq {
		goto bi
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nr
	if nr != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bi:
	hX = 0
	f5 = 164
	B4 = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[15])))
	cP = Fn602(m, B5)
	a = m.M
	if cP == hX {
		aE = f5
		aF = hX
		aG = g
		aH = c
		aI = f
		goto l
	}
	et = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[84])))
	B7 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[24])))
	B8 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[1])))
	B9 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[85])))
	cQ = Fn607(m, et+777104, B6, B7, B8, B9)
	a = m.M
	if cQ == 0 {
		V = f5
		W = hX
		X = g
		Y = c
		Z = f
		aa = cP
		goto g
	}
	Ca = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ns
	bn = Fn608(m, cP, b+68, -2147483647, ns)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < nt {
		goto bj
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = nu
	if nu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bj:
	nv = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < nv {
		goto bk
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = nw
	if nw != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bk:
	if bn == 0 {
		l = f5
		n = g
		o = c
		p = f
		goto a
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cc = m.G16
	Cd = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[86])))
	if Cb != Cc {
		goto fc
	}
	Ce = m.Env.PyDict_SetItem(m, c, nx, bn)
	a = m.M
	ny = Ce
fd:
	if ny < 0 {
		t = f5
		u = bn
		v = g
		w = c
		x = f
		goto c
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nz {
		goto bl
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nA
	if nA != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bl:
	hY = 0
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[19])))
	bo = Fn604(m, g, Ch, f, c, hY, hY)
	a = m.M
	if bo != 0 {
		goto fe
	}
	L = 57
	N = g
	O = c
	P = f
	Q = hY
	goto f
e8:
	BR = m.Env.PyObject_SetItem(m, c, nf, bl)
	a = m.M
	ng = BR
	goto e9
fa:
	B3 = m.Env.PyObject_SetItem(m, c, no, bm)
	a = m.M
	np = B3
	goto fb
fc:
	Cf = m.Env.PyObject_SetItem(m, c, nx, bn)
	a = m.M
	ny = Cf
	goto fd
fe:
	Ci = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	nB = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[1])))
	Ck = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[19])))
	Cl = m.Env.PyDict_SetItem(m, Cj, Ck, bo)
	a = m.M
	if !(0 <= Cl) {
		t = 57
		u = bo
		v = g
		w = c
		x = f
		goto c
	}
	nC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nC {
		goto bm
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nD
	if nD != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bm:
	nE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nE {
		goto bn
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nF
	if nF != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	nG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nG {
		goto bo
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nH
	if nH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bo:
	nI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < nI {
		goto bp
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = nJ
	if nJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bp:
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[19])))
	aM = Fn602(m, Cn)
	a = m.M
	if aM == 0 {
		goto ao
	}
	Co = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[87])))
	Cp = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(Cp)+72))
	if nL == 0 {
		goto ff
	}
	Cq = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, aM, nK)
	a = m.M
	cR = Cq
fg:
	if cR != 0 {
		goto fh
	}
	uR = 169
	uS = aM
	goto aq
ff:
	Cr = m.Env.PyObject_GetAttr(m, aM, nK)
	a = m.M
	cR = Cr
	goto fg
fh:
	nM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nM {
		goto bq
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nN
	if nN != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bq:
	Cs = m.G43
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Cs
	nO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nO
	f6 = Fn608(m, cR, b+68, -2147483647, nO)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < nP {
		goto br
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = nQ
	if nQ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
br:
	if f6 == 0 {
		goto ao
	}
	nR = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < nR {
		goto bs
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = nS
	if nS != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bs:
	Ct = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[19])))
	cS = Fn602(m, Cu)
	a = m.M
	if cS == 0 {
		r = 1
		s = 172
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	H = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if H == 0 {
		nT = 0
		uN = 172
		uO = nT
		uP = cS
		uQ = nT
		goto ar
	}
	nU = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < nU {
		goto bt
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = nV
	if nV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bt:
	nW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nW {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = nW + 1
fi:
	h = Fn605(m, H)
	a = m.M
	if h == 0 {
		nX = 0
		al = 172
		am = H
		an = nX
		ao = H
		ap = nX
		goto k
	}
	nY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nY {
		goto bu
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nZ
	if nZ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bu:
	n0 = 0
	i = Fn606(m, n0, h)
	a = m.M
	if i == 0 {
		n1 = 0
		vQ = 172
		vR = H
		vS = h
		vT = n1
		vU = n1
		vV = n0
		goto d4
	}
	n2 = 0
	hZ = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[20])))
	Cv = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[24])))
	Cw = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[88])))
	d = Fn603(m, i, h, n3, n3, n2, Cv, Cw)
	a = m.M
	if d == 0 {
		n4 = 0
		vv = 172
		vw = H
		vx = h
		vy = n4
		vz = i
		vA = n4
		vB = n2
		goto eg
	}
	if h == H {
		goto fj
	}
	n5 = 0
	Cx = m.G1
	Cy = m.Env.PyDict_SetItemString(m, d, Cx+96764, H)
	a = m.M
	if !(n5 <= Cy) {
		n6 = 0
		u4 = 172
		u5 = H
		u6 = h
		u7 = n6
		u8 = d
		u9 = i
		va = n6
		vb = n5
		goto am
	}
fj:
	n7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < n7 {
		goto bv
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = n8
	if n8 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bv:
	Cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CA = m.G16
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[4])))
	ob = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[26])))
	if Cz != CA {
		goto fk
	}
	CB = m.Env.PyDict_SetItem(m, d, ob, oa)
	a = m.M
	oc = CB
fl:
	f7 = 0
	if f7 <= oc {
		goto fm
	}
	aq = 181
	ar = h
	as = 0
	at = d
	au = i
	av = f7
	goto j
fk:
	CC = m.Env.PyObject_SetItem(m, d, ob, oa)
	a = m.M
	oc = CC
	goto fl
fm:
	f8 = 183
	CD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[15])))
	cT = Fn602(m, CE)
	a = m.M
	if cT == 0 {
		b2 = f8
		b3 = h
		b4 = d
		b5 = i
		b6 = f7
		goto o
	}
	eu = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[89])))
	CG = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[24])))
	CH = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[1])))
	CI = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[90])))
	cU = Fn607(m, eu+777120, CF, CG, CH, CI)
	a = m.M
	if cU == 0 {
		aq = f8
		ar = h
		as = cT
		at = d
		au = i
		av = f7
		goto j
	}
	CJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	od = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = od
	bp = Fn608(m, cT, b+68, -2147483647, od)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < oe {
		goto bw
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = of
	if of != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bw:
	og = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < og {
		goto bx
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = oh
	if oh != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bx:
	if bp == 0 {
		l = f8
		n = h
		o = d
		p = i
		goto a
	}
	CK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CL = m.G16
	CM = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[91])))
	if CK != CL {
		goto fn
	}
	CN = m.Env.PyDict_SetItem(m, d, oi, bp)
	a = m.M
	oj = CN
fo:
	if oj < 0 {
		t = f8
		u = bp
		v = h
		w = d
		x = i
		goto c
	}
	ok = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ok {
		goto by
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ol
	if ol != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
by:
	h0 = 0
	f9 = 190
	CP = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[15])))
	cV = Fn602(m, CQ)
	a = m.M
	if cV == h0 {
		L = f9
		N = h
		O = d
		P = i
		Q = h0
		goto f
	}
	ev = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[92])))
	CS = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[24])))
	CT = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	CU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[93])))
	cW = Fn607(m, ev+777136, CR, CS, CT, CU)
	a = m.M
	if cW == 0 {
		V = f9
		W = cV
		X = h
		Y = d
		Z = i
		aa = h0
		goto g
	}
	CV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	om = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = om
	bq = Fn608(m, cV, b+68, -2147483647, om)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < on {
		goto bz
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = oo
	if oo != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bz:
	op = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < op {
		goto bA
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = oq
	if oq != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bA:
	if bq == 0 {
		l = f9
		n = h
		o = d
		p = i
		goto a
	}
	CW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CX = m.G16
	CY = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[94])))
	if CW != CX {
		goto fp
	}
	CZ = m.Env.PyDict_SetItem(m, d, or, bq)
	a = m.M
	os = CZ
fq:
	if os < 0 {
		t = f9
		u = bq
		v = h
		w = d
		x = i
		goto c
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ot {
		goto bB
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ou
	if ou != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bB:
	h1 = 0
	ga = 203
	C1 = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[15])))
	cX = Fn602(m, C2)
	a = m.M
	if cX == h1 {
		aE = ga
		aF = h1
		aG = h
		aH = d
		aI = i
		goto l
	}
	ew = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[95])))
	C4 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[24])))
	C5 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[1])))
	C6 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[96])))
	cY = Fn607(m, ew+777152, C3, C4, C5, C6)
	a = m.M
	if cY == 0 {
		V = ga
		W = h1
		X = h
		Y = d
		Z = i
		aa = cX
		goto g
	}
	C7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ov
	br = Fn608(m, cX, b+68, -2147483647, ov)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ow {
		goto bC
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = ox
	if ox != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bC:
	oy = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < oy {
		goto bD
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = oz
	if oz != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bD:
	if br == 0 {
		l = ga
		n = h
		o = d
		p = i
		goto a
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C9 = m.G16
	Da = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[97])))
	if C8 != C9 {
		goto fr
	}
	Db = m.Env.PyDict_SetItem(m, d, oA, br)
	a = m.M
	oB = Db
fs:
	if oB < 0 {
		t = ga
		u = br
		v = h
		w = d
		x = i
		goto c
	}
	oC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < oC {
		goto bE
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = oD
	if oD != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bE:
	h2 = 0
	gb = 208
	Dd = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[15])))
	cZ = Fn602(m, De)
	a = m.M
	if cZ == h2 {
		L = gb
		N = h
		O = d
		P = i
		Q = h2
		goto f
	}
	ex = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[98])))
	Dg = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[24])))
	Dh = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[1])))
	Di = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[99])))
	c0 = Fn607(m, ex+777168, Df, Dg, Dh, Di)
	a = m.M
	if c0 != 0 {
		goto ft
	}
	aw = gb
	ax = h
	ay = cZ
	az = d
	aA = i
	aB = 0
	aC = h2
	goto i
fn:
	CO = m.Env.PyObject_SetItem(m, d, oi, bp)
	a = m.M
	oj = CO
	goto fo
fp:
	C0 = m.Env.PyObject_SetItem(m, d, or, bq)
	a = m.M
	os = C0
	goto fq
fr:
	Dc = m.Env.PyObject_SetItem(m, d, oA, br)
	a = m.M
	oB = Dc
	goto fs
ft:
	Dj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	oE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oE
	bs = Fn608(m, cZ, b+68, -2147483647, oE)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < oF {
		goto bF
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = oG
	if oG != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bF:
	oH = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < oH {
		goto bG
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = oI
	if oI != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bG:
	if bs == 0 {
		l = gb
		n = h
		o = d
		p = i
		goto a
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Dl = m.G16
	Dm = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[100])))
	if Dk != Dl {
		goto fu
	}
	Dn = m.Env.PyDict_SetItem(m, d, oJ, bs)
	a = m.M
	oK = Dn
fv:
	if oK < 0 {
		t = gb
		u = bs
		v = h
		w = d
		x = i
		goto c
	}
	oL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < oL {
		goto bH
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = oM
	if oM != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bH:
	h3 = 0
	gc = 213
	Dp = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[15])))
	c1 = Fn602(m, Dq)
	a = m.M
	if c1 == h3 {
		L = gc
		N = h
		O = d
		P = i
		Q = h3
		goto f
	}
	ey = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[101])))
	Ds = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[24])))
	Dt = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[1])))
	Du = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[102])))
	bt = Fn607(m, ey+777184, Dr, Ds, Dt, Du)
	a = m.M
	if bt == 0 {
		V = gc
		W = c1
		X = h
		Y = d
		Z = i
		aa = h3
		goto g
	}
	Dv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	Dw = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(bt)+64)) = h4
	oN = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < oN {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = oN + 1
fw:
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	bu = Fn608(m, c1, b+68, -2147483647, oO)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < oP {
		goto bI
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = oQ
	if oQ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bI:
	oR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < oR {
		goto bJ
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = oS
	if oS != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bJ:
	if bu == 0 {
		l = gc
		n = h
		o = d
		p = i
		goto a
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Dy = m.G16
	Dz = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[103])))
	if Dx != Dy {
		goto fx
	}
	DA = m.Env.PyDict_SetItem(m, d, oT, bu)
	a = m.M
	oU = DA
fy:
	if oU < 0 {
		t = gc
		u = bu
		v = h
		w = d
		x = i
		goto c
	}
	oV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < oV {
		goto bK
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oW
	if oW != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bK:
	oX = 222
	ez = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[104])))
	DD = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[24])))
	DE = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	DF = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[105])))
	aN = Fn607(m, ez+777200, DC, DD, DE, DF)
	a = m.M
	if aN == 0 {
		l = oX
		n = h
		o = d
		p = i
		goto a
	}
	DG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	DI = m.G16
	DJ = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(DJ)+uint32(_consts[106])))
	if DH != DI {
		goto fz
	}
	DK = m.Env.PyDict_SetItem(m, d, oY, aN)
	a = m.M
	oZ = DK
fA:
	if oZ < 0 {
		t = oX
		u = aN
		v = h
		w = d
		x = i
		goto c
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < o0 {
		goto bL
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = o1
	if o1 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bL:
	o2 = 230
	eA = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[107])))
	DN = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[24])))
	DO = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[1])))
	DP = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[108])))
	aO = Fn607(m, eA+777216, DM, DN, DO, DP)
	a = m.M
	if aO == 0 {
		l = o2
		n = h
		o = d
		p = i
		goto a
	}
	DQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	DR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	DS = m.G16
	DT = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[109])))
	if DR != DS {
		goto fB
	}
	DU = m.Env.PyDict_SetItem(m, d, o3, aO)
	a = m.M
	o4 = DU
fC:
	if o4 < 0 {
		t = o2
		u = aO
		v = h
		w = d
		x = i
		goto c
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < o5 {
		goto bM
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = o6
	if o6 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bM:
	h5 = 0
	gd = 238
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[15])))
	c2 = Fn602(m, DX)
	a = m.M
	if c2 == h5 {
		aE = gd
		aF = h5
		aG = h
		aH = d
		aI = i
		goto l
	}
	eB = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[110])))
	DZ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[24])))
	D0 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[1])))
	D1 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[111])))
	c3 = Fn607(m, eB+777232, DY, DZ, D0, D1)
	a = m.M
	if c3 == 0 {
		V = gd
		W = h5
		X = h
		Y = d
		Z = i
		aa = c2
		goto g
	}
	D2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c3
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o7
	bv = Fn608(m, c2, b+68, -2147483647, o7)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < o8 {
		goto bN
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = o9
	if o9 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bN:
	pa = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < pa {
		goto bO
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = pb
	if pb != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bO:
	if bv == 0 {
		l = gd
		n = h
		o = d
		p = i
		goto a
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D4 = m.G16
	D5 = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[112])))
	if D3 != D4 {
		goto fD
	}
	D6 = m.Env.PyDict_SetItem(m, d, pc, bv)
	a = m.M
	pd = D6
fE:
	if pd < 0 {
		t = gd
		u = bv
		v = h
		w = d
		x = i
		goto c
	}
	pe = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pe {
		goto bP
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pf
	if pf != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bP:
	h6 = 0
	ge = 243
	D8 = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[15])))
	c4 = Fn602(m, D9)
	a = m.M
	if c4 == h6 {
		L = ge
		N = h
		O = d
		P = i
		Q = h6
		goto f
	}
	eC = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[113])))
	Eb = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[24])))
	Ec = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[1])))
	Ed = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[114])))
	c5 = Fn607(m, eC+777248, Ea, Eb, Ec, Ed)
	a = m.M
	if c5 != 0 {
		goto fF
	}
	aw = ge
	ax = h
	ay = c4
	az = d
	aA = i
	aB = 0
	aC = h6
	goto i
fu:
	Do = m.Env.PyObject_SetItem(m, d, oJ, bs)
	a = m.M
	oK = Do
	goto fv
fx:
	DB = m.Env.PyObject_SetItem(m, d, oT, bu)
	a = m.M
	oU = DB
	goto fy
fz:
	DL = m.Env.PyObject_SetItem(m, d, oY, aN)
	a = m.M
	oZ = DL
	goto fA
fB:
	DV = m.Env.PyObject_SetItem(m, d, o3, aO)
	a = m.M
	o4 = DV
	goto fC
fD:
	D7 = m.Env.PyObject_SetItem(m, d, pc, bv)
	a = m.M
	pd = D7
	goto fE
fF:
	Ee = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pg
	bw = Fn608(m, c4, b+68, -2147483647, pg)
	a = m.M
	ph = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ph {
		goto bQ
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = pi
	if pi != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bQ:
	pj = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < pj {
		goto bR
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = pk
	if pk != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bR:
	if bw == 0 {
		l = ge
		n = h
		o = d
		p = i
		goto a
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Eg = m.G16
	Eh = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[115])))
	if Ef != Eg {
		goto fG
	}
	Ei = m.Env.PyDict_SetItem(m, d, pl, bw)
	a = m.M
	pm = Ei
fH:
	if pm < 0 {
		t = ge
		u = bw
		v = h
		w = d
		x = i
		goto c
	}
	pn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pn {
		goto bS
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = po
	if po != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bS:
	h7 = 0
	gf = 248
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[15])))
	c6 = Fn602(m, El)
	a = m.M
	if c6 == h7 {
		L = gf
		N = h
		O = d
		P = i
		Q = h7
		goto f
	}
	eD = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[116])))
	En = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[24])))
	Eo = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	Ep = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[117])))
	c7 = Fn607(m, eD+777264, Em, En, Eo, Ep)
	a = m.M
	if c7 == 0 {
		V = gf
		W = c6
		X = h
		Y = d
		Z = i
		aa = h7
		goto g
	}
	Eq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	pp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pp
	bx = Fn608(m, c6, b+68, -2147483647, pp)
	a = m.M
	pq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < pq {
		goto bT
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = pr
	if pr != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bT:
	ps = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ps {
		goto bU
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = pt
	if pt != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bU:
	if bx == 0 {
		l = gf
		n = h
		o = d
		p = i
		goto a
	}
	Er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Es = m.G16
	Et = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[118])))
	if Er != Es {
		goto fI
	}
	Eu = m.Env.PyDict_SetItem(m, d, pu, bx)
	a = m.M
	pv = Eu
fJ:
	if pv < 0 {
		t = gf
		u = bx
		v = h
		w = d
		x = i
		goto c
	}
	pw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pw {
		goto bV
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = px
	if px != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bV:
	h8 = 0
	gg = 253
	Ew = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[15])))
	c8 = Fn602(m, Ex)
	a = m.M
	if c8 == h8 {
		aE = gg
		aF = h8
		aG = h
		aH = d
		aI = i
		goto l
	}
	eE = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[119])))
	Ez = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[24])))
	EA = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[1])))
	EB = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[120])))
	c9 = Fn607(m, eE+777280, Ey, Ez, EA, EB)
	a = m.M
	if c9 == 0 {
		V = gg
		W = h8
		X = h
		Y = d
		Z = i
		aa = c8
		goto g
	}
	EC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	py = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = py
	by = Fn608(m, c8, b+68, -2147483647, py)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < pz {
		goto bW
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = pA
	if pA != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bW:
	pB = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < pB {
		goto bX
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = pC
	if pC != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bX:
	if by == 0 {
		l = gg
		n = h
		o = d
		p = i
		goto a
	}
	ED = *(*int32)(unsafe.Add(a, uint32(d)+4))
	EE = m.G16
	EF = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[121])))
	if ED != EE {
		goto fK
	}
	EG = m.Env.PyDict_SetItem(m, d, pD, by)
	a = m.M
	pE = EG
fL:
	if pE < 0 {
		t = gg
		u = by
		v = h
		w = d
		x = i
		goto c
	}
	pF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pF {
		goto bY
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pG
	if pG != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bY:
	h9 = 0
	gh = 258
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[15])))
	da = Fn602(m, EJ)
	a = m.M
	if da == h9 {
		L = gh
		N = h
		O = d
		P = i
		Q = h9
		goto f
	}
	eF = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[122])))
	EL = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[24])))
	EM = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[1])))
	EN = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[123])))
	db = Fn607(m, eF+777296, EK, EL, EM, EN)
	a = m.M
	if db != 0 {
		goto fM
	}
	aw = gh
	ax = h
	ay = da
	az = d
	aA = i
	aB = 0
	aC = h9
	goto i
fG:
	Ej = m.Env.PyObject_SetItem(m, d, pl, bw)
	a = m.M
	pm = Ej
	goto fH
fI:
	Ev = m.Env.PyObject_SetItem(m, d, pu, bx)
	a = m.M
	pv = Ev
	goto fJ
fK:
	EH = m.Env.PyObject_SetItem(m, d, pD, by)
	a = m.M
	pE = EH
	goto fL
fM:
	EO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	pH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pH
	bz = Fn608(m, da, b+68, -2147483647, pH)
	a = m.M
	pI = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < pI {
		goto bZ
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = pJ
	if pJ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bZ:
	pK = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < pK {
		goto b0
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = pL
	if pL != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
b0:
	if bz == 0 {
		l = gh
		n = h
		o = d
		p = i
		goto a
	}
	EP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	EQ = m.G16
	ER = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[124])))
	if EP != EQ {
		goto fN
	}
	ES = m.Env.PyDict_SetItem(m, d, pM, bz)
	a = m.M
	pN = ES
fO:
	if pN < 0 {
		t = gh
		u = bz
		v = h
		w = d
		x = i
		goto c
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pO {
		goto b1
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pP
	if pP != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
b1:
	ia = 0
	gi = 265
	EU = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[15])))
	dc = Fn602(m, EV)
	a = m.M
	if dc == ia {
		L = gi
		N = h
		O = d
		P = i
		Q = ia
		goto f
	}
	eG = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[125])))
	EX = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[24])))
	EY = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[1])))
	EZ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[126])))
	dd = Fn607(m, eG+777312, EW, EX, EY, EZ)
	a = m.M
	if dd == 0 {
		V = gi
		W = dc
		X = h
		Y = d
		Z = i
		aa = ia
		goto g
	}
	E0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	pQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pQ
	bA = Fn608(m, dc, b+68, -2147483647, pQ)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < pR {
		goto b2
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = pS
	if pS != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
b2:
	pT = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < pT {
		goto b3
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = pU
	if pU != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
b3:
	if bA == 0 {
		l = gi
		n = h
		o = d
		p = i
		goto a
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E2 = m.G16
	E3 = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[127])))
	if E1 != E2 {
		goto fP
	}
	E4 = m.Env.PyDict_SetItem(m, d, pV, bA)
	a = m.M
	pW = E4
fQ:
	if pW < 0 {
		t = gi
		u = bA
		v = h
		w = d
		x = i
		goto c
	}
	pX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pX {
		goto b4
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pY
	if pY != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
b4:
	pZ = 271
	eH = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[128])))
	E7 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[24])))
	E8 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1])))
	E9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[129])))
	aP = Fn607(m, eH+777328, E6, E7, E8, E9)
	a = m.M
	if aP == 0 {
		l = pZ
		n = h
		o = d
		p = i
		goto a
	}
	Fa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	Fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fc = m.G16
	Fd = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[31])))
	if Fb != Fc {
		goto fR
	}
	Fe = m.Env.PyDict_SetItem(m, d, p0, aP)
	a = m.M
	p1 = Fe
fS:
	if p1 < 0 {
		t = pZ
		u = aP
		v = h
		w = d
		x = i
		goto c
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < p2 {
		goto b5
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = p3
	if p3 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b5:
	ib = 275
	eI = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[130])))
	Fh = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[24])))
	Fi = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[1])))
	Fj = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[131])))
	de = Fn607(m, eI+777344, Fg, Fh, Fi, Fj)
	a = m.M
	if de == 0 {
		l = ib
		n = h
		o = d
		p = i
		goto a
	}
	Fk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ic
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[37])))
	bB = Fn608(m, Fm, b+68, -2147483647, ic)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < p4 {
		goto b6
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = p5
	if p5 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
b6:
	if bB == 0 {
		L = ib
		N = h
		O = d
		P = i
		Q = ic
		goto f
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fo = m.G16
	Fp = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[38])))
	if Fn != Fo {
		goto fT
	}
	Fq = m.Env.PyDict_SetItem(m, d, p6, bB)
	a = m.M
	p7 = Fq
fU:
	if p7 < 0 {
		t = ib
		u = bB
		v = h
		w = d
		x = i
		goto c
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < p8 {
		goto b7
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = p9
	if p9 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
b7:
	id = 280
	eJ = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[132])))
	Ft = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[24])))
	Fu = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	Fv = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[133])))
	df = Fn607(m, eJ+777360, Fs, Ft, Fu, Fv)
	a = m.M
	if df == 0 {
		l = id
		n = h
		o = d
		p = i
		goto a
	}
	Fw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ie
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[37])))
	bC = Fn608(m, Fy, b+68, -2147483647, ie)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < qa {
		goto b8
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = qb
	if qb != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
b8:
	if bC == 0 {
		aE = id
		aF = ie
		aG = h
		aH = d
		aI = i
		goto l
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	FA = m.G16
	FB = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[41])))
	if Fz != FA {
		goto fV
	}
	FC = m.Env.PyDict_SetItem(m, d, qc, bC)
	a = m.M
	qd = FC
fW:
	if qd < 0 {
		t = id
		u = bC
		v = h
		w = d
		x = i
		goto c
	}
	qe = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qe {
		goto b9
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qf
	if qf != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b9:
	qg = 285
	eK = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[134])))
	FF = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[24])))
	FG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	FH = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[135])))
	aQ = Fn607(m, eK+777376, FE, FF, FG, FH)
	a = m.M
	if aQ == 0 {
		gv = qg
		gw = h
		gx = d
		gy = i
		goto y
	}
	FI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	FJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	FK = m.G16
	FL = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[83])))
	if FJ != FK {
		goto fX
	}
	FM = m.Env.PyDict_SetItem(m, d, qh, aQ)
	a = m.M
	qi = FM
fY:
	if qi < 0 {
		t = qg
		u = aQ
		v = h
		w = d
		x = i
		goto c
	}
	qj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qj {
		goto ca
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qk
	if qk != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ca:
	ig = 0
	FO = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[20])))
	bD = Fn604(m, i, FP, h, d, ig, ig)
	a = m.M
	if bD != 0 {
		goto fZ
	}
	dX = 172
	dY = ig
	dZ = h
	d0 = 0
	d1 = d
	d2 = i
	goto q
fN:
	ET = m.Env.PyObject_SetItem(m, d, pM, bz)
	a = m.M
	pN = ET
	goto fO
fP:
	E5 = m.Env.PyObject_SetItem(m, d, pV, bA)
	a = m.M
	pW = E5
	goto fQ
fR:
	Ff = m.Env.PyObject_SetItem(m, d, p0, aP)
	a = m.M
	p1 = Ff
	goto fS
fT:
	Fr = m.Env.PyObject_SetItem(m, d, p6, bB)
	a = m.M
	p7 = Fr
	goto fU
fV:
	FD = m.Env.PyObject_SetItem(m, d, qc, bC)
	a = m.M
	qd = FD
	goto fW
fX:
	FN = m.Env.PyObject_SetItem(m, d, qh, aQ)
	a = m.M
	qi = FN
	goto fY
fZ:
	FQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	ql = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[1])))
	FS = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[20])))
	FT = m.Env.PyDict_SetItem(m, FR, FS, bD)
	a = m.M
	if !(0 <= FT) {
		t = 172
		u = bD
		v = h
		w = d
		x = i
		goto c
	}
	qm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qm {
		goto cb
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qn
	if qn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cb:
	qo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < qo {
		goto cc
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = qp
	if qp != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cc:
	qq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < qq {
		goto cd
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = qr
	if qr != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cd:
	qs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qs {
		goto ce
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qt
	if qt != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ce:
	FU = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[20])))
	aR = Fn602(m, FV)
	a = m.M
	if aR == 0 {
		goto as
	}
	FW = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[87])))
	FX = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(FX)+72))
	if qv == 0 {
		goto f0
	}
	FY = m.T0[qv].(func(*base.Module, int32, int32) int32)(m, aR, qu)
	a = m.M
	dg = FY
f1:
	if dg != 0 {
		goto f2
	}
	uR = 289
	uS = aR
	goto aq
f0:
	FZ = m.Env.PyObject_GetAttr(m, aR, qu)
	a = m.M
	dg = FZ
	goto f1
f2:
	qw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qw {
		goto cf
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = qx
	if qx != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cf:
	F0 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F0
	qy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qy
	gj = Fn608(m, dg, b+68, -2147483647, qy)
	a = m.M
	qz = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < qz {
		goto cg
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = qA
	if qA != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cg:
	if gj == 0 {
		goto as
	}
	qB = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < qB {
		goto ch
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = qC
	if qC != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
ch:
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[20])))
	dh = Fn602(m, F2)
	a = m.M
	if dh == 0 {
		r = 1
		s = 292
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dh
	qD = 0
	qE = 292
	K = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if K == 0 {
		ih = 0
		v1 = qE
		v2 = qD
		v3 = dh
		v4 = ih
		v5 = ih
		v6 = ih
		goto U
	}
	qF = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < qF {
		goto ci
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = qG
	if qG != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ci:
	qH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qH {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = qH + 1
f3:
	z = Fn605(m, K)
	a = m.M
	if z == 0 {
		ii = 0
		vk = qE
		iM = K
		vl = qD
		vm = ii
		vn = ii
		vo = ii
		goto ep
	}
	qI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qI {
		goto cj
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qJ
	if qJ != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cj:
	qK = 0
	A = Fn606(m, qK, z)
	a = m.M
	if A == 0 {
		al = 292
		am = K
		an = qK
		ao = z
		ap = 0
		goto k
	}
	qL = 0
	ij = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[21])))
	F3 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[24])))
	F4 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[136])))
	q = Fn603(m, A, z, qM, qM, qL, F3, F4)
	a = m.M
	if q == 0 {
		ik = 0
		vC = 292
		vD = K
		vE = qL
		vF = A
		vG = ik
		vH = z
		vI = ik
		vJ = ik
		goto eh
	}
	if z == K {
		goto f4
	}
	qN = 0
	F5 = m.G1
	F6 = m.Env.PyDict_SetItemString(m, q, F5+96764, K)
	a = m.M
	if !(qN <= F6) {
		gG = 292
		gH = K
		gI = qN
		gJ = A
		gK = q
		gL = z
		goto v
	}
f4:
	qO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qO {
		goto ck
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qP
	if qP != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ck:
	F7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	F8 = m.G16
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[4])))
	qS = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[26])))
	if F7 != F8 {
		goto f5
	}
	F9 = m.Env.PyDict_SetItem(m, q, qS, qR)
	a = m.M
	qT = F9
f6:
	gk = 0
	if gk <= qT {
		goto f7
	}
	aq = 299
	ar = A
	as = 0
	at = q
	au = z
	av = gk
	goto j
f5:
	Ga = m.Env.PyObject_SetItem(m, q, qS, qR)
	a = m.M
	qT = Ga
	goto f6
f7:
	qU = 302
	Gb = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[15])))
	di = Fn602(m, Gc)
	a = m.M
	if di == 0 {
		b2 = qU
		b3 = A
		b4 = q
		b5 = z
		b6 = gk
		goto o
	}
	eL = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[137])))
	Ge = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[24])))
	Gf = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	Gg = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[138])))
	dj = Fn607(m, eL+777392, Gd, Ge, Gf, Gg)
	a = m.M
	if dj == 0 {
		gl = 0
		ab = 301
		ac = gl
		ad = gl
		S = A
		ae = gl
		af = q
		ag = z
		ah = gk
		ai = gl
		aj = di
		goto h
	}
	Gh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qV
	eM = Fn608(m, di, b+68, -2147483647, qV)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < qW {
		goto cl
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = qX
	if qX != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cl:
	qY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < qY {
		goto cm
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = qZ
	if qZ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cm:
	if eM == 0 {
		gv = qU
		gw = A
		gx = q
		gy = z
		goto y
	}
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = il
	Gi = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	bE = Fn608(m, Gj, b+68, -2147483647, il)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < q0 {
		goto cn
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = q1
	if q1 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cn:
	if bE == 0 {
		dX = 301
		dY = il
		dZ = A
		d0 = 0
		d1 = q
		d2 = z
		goto q
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Gl = m.G16
	Gm = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[139])))
	if Gk != Gl {
		goto f8
	}
	Gn = m.Env.PyDict_SetItem(m, q, q2, bE)
	a = m.M
	q3 = Gn
f9:
	if 0 <= q3 {
		goto ga
	}
	t = 301
	u = bE
	v = A
	w = q
	x = z
	goto c
f8:
	Go = m.Env.PyObject_SetItem(m, q, q2, bE)
	a = m.M
	q3 = Go
	goto f9
ga:
	q4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < q4 {
		goto co
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = q5
	if q5 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
co:
	im = 0
	q6 = 308
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[15])))
	dk = Fn602(m, Gq)
	a = m.M
	if dk == im {
		aE = q6
		aF = im
		aG = A
		aH = q
		aI = z
		goto l
	}
	eN = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[140])))
	Gs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[24])))
	Gt = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[1])))
	Gu = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[141])))
	dl = Fn607(m, eN+777408, Gr, Gs, Gt, Gu)
	a = m.M
	if dl == 0 {
		q7 = 0
		fd = 307
		fe = im
		ff = A
		fg = q7
		fh = q
		fi = z
		fj = dk
		fk = q7
		goto t
	}
	Gv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	q8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q8
	eO = Fn608(m, dk, b+68, -2147483647, q8)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < q9 {
		goto cp
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ra
	if ra != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cp:
	rb = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < rb {
		goto cq
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = rc
	if rc != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cq:
	if eO == 0 {
		gv = q6
		gw = A
		gx = q
		gy = z
		goto y
	}
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = in
	Gw = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	bF = Fn608(m, Gx, b+68, -2147483647, in)
	a = m.M
	rd = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < rd {
		goto cr
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = re
	if re != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
cr:
	if bF == 0 {
		dX = 307
		dY = in
		dZ = A
		d0 = 0
		d1 = q
		d2 = z
		goto q
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Gz = m.G16
	GA = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[142])))
	if Gy != Gz {
		goto gb
	}
	GB = m.Env.PyDict_SetItem(m, q, rf, bF)
	a = m.M
	rg = GB
gc:
	if 0 <= rg {
		goto gd
	}
	t = 307
	u = bF
	v = A
	w = q
	x = z
	goto c
gb:
	GC = m.Env.PyObject_SetItem(m, q, rf, bF)
	a = m.M
	rg = GC
	goto gc
gd:
	rh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < rh {
		goto cs
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ri
	if ri != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cs:
	rj = 317
	eP = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[143])))
	GE = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[24])))
	GF = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	GG = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[144])))
	aS = Fn607(m, eP+777424, GD, GE, GF, GG)
	a = m.M
	if aS == 0 {
		gv = rj
		gw = A
		gx = q
		gy = z
		goto y
	}
	GH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	GI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	GJ = m.G16
	GK = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[91])))
	if GI != GJ {
		goto ge
	}
	GL = m.Env.PyDict_SetItem(m, q, rk, aS)
	a = m.M
	rl = GL
gf:
	if rl < 0 {
		t = rj
		u = aS
		v = A
		w = q
		x = z
		goto c
	}
	rm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < rm {
		goto ct
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = rn
	if rn != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ct:
	io = 0
	GN = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[21])))
	bG = Fn604(m, A, GO, z, q, io, io)
	a = m.M
	if bG != 0 {
		goto gg
	}
	dX = 292
	dY = io
	dZ = A
	d0 = 0
	d1 = q
	d2 = z
	goto q
ge:
	GM = m.Env.PyObject_SetItem(m, q, rk, aS)
	a = m.M
	rl = GM
	goto gf
gg:
	GP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	ro = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[1])))
	GR = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[21])))
	GS = m.Env.PyDict_SetItem(m, GQ, GR, bG)
	a = m.M
	if !(0 <= GS) {
		t = 292
		u = bG
		v = A
		w = q
		x = z
		goto c
	}
	rp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rp {
		goto cu
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rq
	if rq != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cu:
	rr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < rr {
		goto cv
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = rs
	if rs != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cv:
	rt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rt {
		goto cw
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ru
	if ru != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cw:
	rv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < rv {
		goto cx
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = rw
	if rw != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cx:
	GT = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[21])))
	dm = Fn602(m, GU)
	a = m.M
	if dm == 0 {
		r = 1
		s = 328
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	I = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if I == 0 {
		rx = 0
		uN = 328
		uO = rx
		uP = dm
		uQ = rx
		goto ar
	}
	ry = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ry {
		goto cy
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = rz
	if rz != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
cy:
	rA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rA {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = rA + 1
gh:
	gm = 328
	j = Fn605(m, I)
	a = m.M
	if j == 0 {
		bH = 0
		ab = gm
		ac = bH
		ad = bH
		S = I
		ae = bH
		af = bH
		ag = I
		ah = bH
		ai = bH
		aj = bH
		goto h
	}
	rB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rB {
		goto cz
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = rC
	if rC != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cz:
	rD = 0
	k = Fn606(m, rD, j)
	a = m.M
	if k == 0 {
		gn = 0
		v8 = gm
		v9 = rD
		wa = I
		wb = gn
		wc = j
		wd = gn
		we = gn
		wf = gn
		goto T
	}
	ip = 0
	iq = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[22])))
	GV = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[24])))
	GW = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[145])))
	e = Fn603(m, k, j, rE, rE, ip, GV, GW)
	a = m.M
	if e == ip {
		aE = gm
		aF = ip
		aG = I
		aH = j
		aI = k
		goto l
	}
	if j == I {
		goto gi
	}
	GX = m.G1
	GY = m.Env.PyDict_SetItemString(m, e, GX+96764, I)
	a = m.M
	if GY < 0 {
		t = gm
		u = e
		v = I
		w = j
		x = k
		goto c
	}
gi:
	rF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rF {
		goto cA
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = rG
	if rG != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cA:
	GZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G2 = m.G16
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[4])))
	rJ = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[26])))
	if GZ != G2 {
		goto gj
	}
	G9 = m.Env.PyDict_SetItem(m, e, rJ, rI)
	a = m.M
	rK = G9
gk:
	gp = 0
	if gp <= rK {
		goto gl
	}
	al = 335
	am = e
	an = j
	ao = k
	ap = gp
	goto k
gj:
	Ha = m.Env.PyObject_SetItem(m, e, rJ, rI)
	a = m.M
	rK = Ha
	goto gk
gl:
	ir = 337
	Hb = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[15])))
	dn = Fn602(m, Hc)
	a = m.M
	if dn == 0 {
		al = ir
		am = e
		an = j
		ao = k
		ap = gp
		goto k
	}
	eQ = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[146])))
	He = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[24])))
	Hf = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[1])))
	Hg = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[147])))
	do = Fn607(m, eQ+777440, Hd, He, Hf, Hg)
	a = m.M
	if do == 0 {
		dQ = ir
		dR = e
		dS = 0
		dT = j
		dU = k
		dV = dn
		dW = gp
		goto s
	}
	Hh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = do
	rL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rL
	bI = Fn608(m, dn, b+68, -2147483647, rL)
	a = m.M
	rM = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < rM {
		goto cB
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = rN
	if rN != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
cB:
	rO = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < rO {
		goto cC
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = rP
	if rP != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
cC:
	if bI == 0 {
		y = ir
		goto d
	}
	Hi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Hj = m.G16
	Hk = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[148])))
	if Hi != Hj {
		goto gm
	}
	Hl = m.Env.PyDict_SetItem(m, e, rQ, bI)
	a = m.M
	rR = Hl
gn:
	rS = 0
	if rS <= rR {
		goto gp
	}
	B = 337
	C = e
	D = bI
	E = j
	F = k
	G = rS
	goto e
gm:
	Hm = m.Env.PyObject_SetItem(m, e, rQ, bI)
	a = m.M
	rR = Hm
	goto gn
gp:
	rT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < rT {
		goto cD
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = rU
	if rU != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cD:
	eR = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[149])))
	Ho = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[24])))
	Hp = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[1])))
	Hq = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[150])))
	aT = Fn607(m, eR+777456, Hn, Ho, Hp, Hq)
	a = m.M
	if aT == 0 {
		al = 342
		am = e
		an = j
		ao = k
		ap = 0
		goto k
	}
	Hr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	Hs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ht = m.G16
	Hu = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[151])))
	if Hs != Ht {
		goto gq
	}
	Hv = m.Env.PyDict_SetItem(m, e, rV, aT)
	a = m.M
	rW = Hv
gr:
	rX = 0
	if rX <= rW {
		goto gs
	}
	B = 342
	C = e
	D = aT
	E = j
	F = k
	G = rX
	goto e
gq:
	Hw = m.Env.PyObject_SetItem(m, e, rV, aT)
	a = m.M
	rW = Hw
	goto gr
gs:
	rY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < rY {
		goto cE
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = rZ
	if rZ != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cE:
	is = 346
	Hx = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[15])))
	dp = Fn602(m, Hy)
	a = m.M
	if dp == 0 {
		y = is
		goto d
	}
	eS = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[152])))
	HA = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[24])))
	HB = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[1])))
	HC = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[153])))
	bJ = Fn607(m, eS+777472, Hz, HA, HB, HC)
	a = m.M
	if bJ == 0 {
		gq = 0
		aW = is
		aX = e
		aY = gq
		aZ = gq
		a0 = j
		a1 = k
		a2 = dp
		a3 = gq
		a4 = gq
		goto r
	}
	HD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	HE = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(bJ)+64)) = it
	r0 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < r0 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = r0 + 1
gt:
	r1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	bK = Fn608(m, dp, b+68, -2147483647, r1)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < r2 {
		goto cF
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = r3
	if r3 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cF:
	r4 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < r4 {
		goto cG
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = r5
	if r5 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cG:
	if bK == 0 {
		y = is
		goto d
	}
	HF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	HG = m.G16
	HH = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[74])))
	if HF != HG {
		goto gu
	}
	HI = m.Env.PyDict_SetItem(m, e, r6, bK)
	a = m.M
	r7 = HI
gv:
	r8 = 0
	if r8 <= r7 {
		goto gw
	}
	B = 346
	C = e
	D = bK
	E = j
	F = k
	G = r8
	goto e
gu:
	HJ = m.Env.PyObject_SetItem(m, e, r6, bK)
	a = m.M
	r7 = HJ
	goto gv
gw:
	r9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < r9 {
		goto cH
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = sa
	if sa != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cH:
	iu = 357
	HK = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[15])))
	dq = Fn602(m, HL)
	a = m.M
	if dq == 0 {
		y = iu
		goto d
	}
	eT = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[154])))
	HN = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[24])))
	HO = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[1])))
	HP = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[155])))
	dr = Fn607(m, eT+777488, HM, HN, HO, HP)
	a = m.M
	if dr == 0 {
		e7 = iu
		e8 = e
		e9 = dq
		fa = j
		fb = k
		fc = 0
		goto w
	}
	HQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dr
	sb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sb
	bL = Fn608(m, dq, b+68, -2147483647, sb)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < sc {
		goto cI
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = sd
	if sd != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cI:
	se = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < se {
		goto cJ
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = sf
	if sf != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
cJ:
	if bL == 0 {
		y = iu
		goto d
	}
	HR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	HS = m.G16
	HT = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[156])))
	if HR != HS {
		goto gx
	}
	HU = m.Env.PyDict_SetItem(m, e, sg, bL)
	a = m.M
	sh = HU
gy:
	si = 0
	if si <= sh {
		goto gz
	}
	B = 357
	C = e
	D = bL
	E = j
	F = k
	G = si
	goto e
gx:
	HV = m.Env.PyObject_SetItem(m, e, sg, bL)
	a = m.M
	sh = HV
	goto gy
gz:
	sj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < sj {
		goto cK
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = sk
	if sk != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cK:
	iv = 362
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[15])))
	ds = Fn602(m, HX)
	a = m.M
	if ds == 0 {
		y = iv
		goto d
	}
	eU = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[157])))
	HZ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[24])))
	H0 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[1])))
	H1 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[158])))
	dt = Fn607(m, eU+777504, HY, HZ, H0, H1)
	a = m.M
	if dt == 0 {
		sl = 0
		dQ = iv
		dR = e
		dS = sl
		dT = j
		dU = k
		dV = ds
		dW = sl
		goto s
	}
	H2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sm
	bM = Fn608(m, ds, b+68, -2147483647, sm)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < sn {
		goto cL
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = so
	if so != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
cL:
	sp = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < sp {
		goto cM
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = sq
	if sq != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
cM:
	if bM == 0 {
		y = iv
		goto d
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H4 = m.G16
	H5 = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[159])))
	if H3 != H4 {
		goto gA
	}
	H6 = m.Env.PyDict_SetItem(m, e, sr, bM)
	a = m.M
	ss = H6
gB:
	st = 0
	if st <= ss {
		goto gC
	}
	B = 362
	C = e
	D = bM
	E = j
	F = k
	G = st
	goto e
gA:
	H7 = m.Env.PyObject_SetItem(m, e, sr, bM)
	a = m.M
	ss = H7
	goto gB
gC:
	su = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < su {
		goto cN
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = sv
	if sv != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cN:
	iw = 367
	H8 = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[15])))
	du = Fn602(m, H9)
	a = m.M
	if du == 0 {
		y = iw
		goto d
	}
	eV = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[160])))
	Ib = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[24])))
	Ic = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[1])))
	Id = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[161])))
	dv = Fn607(m, eV+777520, Ia, Ib, Ic, Id)
	a = m.M
	if dv == 0 {
		gr = 0
		aW = iw
		aX = e
		aY = gr
		aZ = gr
		a0 = j
		a1 = k
		a2 = du
		a3 = gr
		a4 = gr
		goto r
	}
	Ie = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	sw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sw
	bN = Fn608(m, du, b+68, -2147483647, sw)
	a = m.M
	sx = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < sx {
		goto cO
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = sy
	if sy != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
cO:
	sz = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < sz {
		goto cP
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = sA
	if sA != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cP:
	if bN == 0 {
		y = iw
		goto d
	}
	If = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ig = m.G16
	Ih = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[162])))
	if If != Ig {
		goto gD
	}
	Ii = m.Env.PyDict_SetItem(m, e, sB, bN)
	a = m.M
	sC = Ii
gE:
	sD = 0
	if sD <= sC {
		goto gF
	}
	B = 367
	C = e
	D = bN
	E = j
	F = k
	G = sD
	goto e
gD:
	Ij = m.Env.PyObject_SetItem(m, e, sB, bN)
	a = m.M
	sC = Ij
	goto gE
gF:
	sE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < sE {
		goto cQ
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = sF
	if sF != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cQ:
	ix = 372
	Ik = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[15])))
	dw = Fn602(m, Il)
	a = m.M
	if dw == 0 {
		y = ix
		goto d
	}
	eW = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[163])))
	In = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[24])))
	Io = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[1])))
	Ip = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[164])))
	dx = Fn607(m, eW+777536, Im, In, Io, Ip)
	a = m.M
	if dx == 0 {
		e7 = ix
		e8 = e
		e9 = dw
		fa = j
		fb = k
		fc = 0
		goto w
	}
	Iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx
	sG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sG
	bO = Fn608(m, dw, b+68, -2147483647, sG)
	a = m.M
	sH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < sH {
		goto cR
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = sI
	if sI != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
cR:
	sJ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < sJ {
		goto cS
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = sK
	if sK != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
cS:
	if bO == 0 {
		y = ix
		goto d
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Is = m.G16
	It = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[165])))
	if Ir != Is {
		goto gG
	}
	Iu = m.Env.PyDict_SetItem(m, e, sL, bO)
	a = m.M
	sM = Iu
gH:
	sN = 0
	if sN <= sM {
		goto gI
	}
	B = 372
	C = e
	D = bO
	E = j
	F = k
	G = sN
	goto e
gG:
	Iv = m.Env.PyObject_SetItem(m, e, sL, bO)
	a = m.M
	sM = Iv
	goto gH
gI:
	sO = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < sO {
		goto cT
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = sP
	if sP != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cT:
	iy = 377
	Iw = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[15])))
	dy = Fn602(m, Ix)
	a = m.M
	if dy == 0 {
		y = iy
		goto d
	}
	eX = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[166])))
	Iz = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[24])))
	IA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	IB = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[167])))
	dz = Fn607(m, eX+777552, Iy, Iz, IA, IB)
	a = m.M
	if dz == 0 {
		sQ = 0
		dQ = iy
		dR = e
		dS = sQ
		dT = j
		dU = k
		dV = dy
		dW = sQ
		goto s
	}
	IC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	sR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sR
	bP = Fn608(m, dy, b+68, -2147483647, sR)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < sS {
		goto cU
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = sT
	if sT != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cU:
	sU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < sU {
		goto cV
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = sV
	if sV != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
cV:
	if bP == 0 {
		y = iy
		goto d
	}
	ID = *(*int32)(unsafe.Add(a, uint32(e)+4))
	IE = m.G16
	IF = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[168])))
	if ID != IE {
		goto gJ
	}
	IG = m.Env.PyDict_SetItem(m, e, sW, bP)
	a = m.M
	sX = IG
gK:
	sY = 0
	if sY <= sX {
		goto gL
	}
	B = 377
	C = e
	D = bP
	E = j
	F = k
	G = sY
	goto e
gJ:
	IH = m.Env.PyObject_SetItem(m, e, sW, bP)
	a = m.M
	sX = IH
	goto gK
gL:
	sZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < sZ {
		goto cW
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = s0
	if s0 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cW:
	iz = 382
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[15])))
	dA = Fn602(m, IJ)
	a = m.M
	if dA == 0 {
		y = iz
		goto d
	}
	eY = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[169])))
	IL = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[24])))
	IM = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[1])))
	IN = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[170])))
	dB = Fn607(m, eY+777568, IK, IL, IM, IN)
	a = m.M
	if dB == 0 {
		gs = 0
		aW = iz
		aX = e
		aY = gs
		aZ = gs
		a0 = j
		a1 = k
		a2 = dA
		a3 = gs
		a4 = gs
		goto r
	}
	IO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	s1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s1
	bQ = Fn608(m, dA, b+68, -2147483647, s1)
	a = m.M
	s2 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < s2 {
		goto cX
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = s3
	if s3 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cX:
	s4 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < s4 {
		goto cY
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = s5
	if s5 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
cY:
	if bQ == 0 {
		y = iz
		goto d
	}
	IP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	IQ = m.G16
	IR = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[171])))
	if IP != IQ {
		goto gM
	}
	IS = m.Env.PyDict_SetItem(m, e, s6, bQ)
	a = m.M
	s7 = IS
gN:
	s8 = 0
	if s8 <= s7 {
		goto gO
	}
	B = 382
	C = e
	D = bQ
	E = j
	F = k
	G = s8
	goto e
gM:
	IT = m.Env.PyObject_SetItem(m, e, s6, bQ)
	a = m.M
	s7 = IT
	goto gN
gO:
	s9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < s9 {
		goto cZ
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ta
	if ta != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cZ:
	iA = 387
	IU = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[15])))
	dC = Fn602(m, IV)
	a = m.M
	if dC == 0 {
		y = iA
		goto d
	}
	eZ = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[172])))
	IX = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[24])))
	IY = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[1])))
	IZ = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[173])))
	dD = Fn607(m, eZ+777584, IW, IX, IY, IZ)
	a = m.M
	if dD == 0 {
		e7 = iA
		e8 = e
		e9 = dC
		fa = j
		fb = k
		fc = 0
		goto w
	}
	I0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	tb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tb
	bR = Fn608(m, dC, b+68, -2147483647, tb)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < tc {
		goto c0
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = td
	if td != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
c0:
	te = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < te {
		goto c1
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = tf
	if tf != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
c1:
	if bR == 0 {
		y = iA
		goto d
	}
	I1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I2 = m.G16
	I3 = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[174])))
	if I1 != I2 {
		goto gP
	}
	I4 = m.Env.PyDict_SetItem(m, e, tg, bR)
	a = m.M
	th = I4
gQ:
	ti = 0
	if ti <= th {
		goto gR
	}
	B = 387
	C = e
	D = bR
	E = j
	F = k
	G = ti
	goto e
gP:
	I5 = m.Env.PyObject_SetItem(m, e, tg, bR)
	a = m.M
	th = I5
	goto gQ
gR:
	tj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < tj {
		goto c2
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = tk
	if tk != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
c2:
	iB = 392
	I6 = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[15])))
	dE = Fn602(m, I7)
	a = m.M
	if dE == 0 {
		y = iB
		goto d
	}
	e0 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[175])))
	I9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[24])))
	Ja = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[1])))
	Jb = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[176])))
	dF = Fn607(m, e0+777600, I8, I9, Ja, Jb)
	a = m.M
	if dF == 0 {
		tl = 0
		dQ = iB
		dR = e
		dS = tl
		dT = j
		dU = k
		dV = dE
		dW = tl
		goto s
	}
	Jc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	tm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tm
	bS = Fn608(m, dE, b+68, -2147483647, tm)
	a = m.M
	tn = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < tn {
		goto c3
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = to
	if to != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
c3:
	tp = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < tp {
		goto c4
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = tq
	if tq != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
c4:
	if bS == 0 {
		y = iB
		goto d
	}
	Jd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Je = m.G16
	Jf = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[177])))
	if Jd != Je {
		goto gS
	}
	Jg = m.Env.PyDict_SetItem(m, e, tr, bS)
	a = m.M
	ts = Jg
gT:
	tt = 0
	if tt <= ts {
		goto gU
	}
	B = 392
	C = e
	D = bS
	E = j
	F = k
	G = tt
	goto e
gS:
	Jh = m.Env.PyObject_SetItem(m, e, tr, bS)
	a = m.M
	ts = Jh
	goto gT
gU:
	tu = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tu {
		goto c5
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tv
	if tv != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
c5:
	iC = 397
	Ji = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[15])))
	dG = Fn602(m, Jj)
	a = m.M
	if dG == 0 {
		y = iC
		goto d
	}
	e1 = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[178])))
	Jl = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[24])))
	Jm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[1])))
	Jn = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[179])))
	dH = Fn607(m, e1+777616, Jk, Jl, Jm, Jn)
	a = m.M
	if dH == 0 {
		gt = 0
		aW = iC
		aX = e
		aY = gt
		aZ = gt
		a0 = j
		a1 = k
		a2 = dG
		a3 = gt
		a4 = gt
		goto r
	}
	Jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dH
	tw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tw
	bT = Fn608(m, dG, b+68, -2147483647, tw)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < tx {
		goto c6
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = ty
	if ty != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
c6:
	tz = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < tz {
		goto c7
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = tA
	if tA != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
c7:
	if bT == 0 {
		y = iC
		goto d
	}
	Jp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Jq = m.G16
	Jr = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[180])))
	if Jp != Jq {
		goto gV
	}
	Js = m.Env.PyDict_SetItem(m, e, tB, bT)
	a = m.M
	tC = Js
gW:
	tD = 0
	if tD <= tC {
		goto gX
	}
	B = 397
	C = e
	D = bT
	E = j
	F = k
	G = tD
	goto e
gV:
	Jt = m.Env.PyObject_SetItem(m, e, tB, bT)
	a = m.M
	tC = Jt
	goto gW
gX:
	tE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tE {
		goto c8
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tF
	if tF != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
c8:
	iD = 402
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[15])))
	dI = Fn602(m, Jv)
	a = m.M
	if dI == 0 {
		y = iD
		goto d
	}
	e2 = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[181])))
	Jx = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[24])))
	Jy = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	Jz = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[182])))
	dJ = Fn607(m, e2+777632, Jw, Jx, Jy, Jz)
	a = m.M
	if dJ == 0 {
		e7 = iD
		e8 = e
		e9 = dI
		fa = j
		fb = k
		fc = 0
		goto w
	}
	JA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ
	tG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tG
	bU = Fn608(m, dI, b+68, -2147483647, tG)
	a = m.M
	tH = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < tH {
		goto c9
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = tI
	if tI != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
c9:
	tJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < tJ {
		goto da
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = tK
	if tK != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
da:
	if bU == 0 {
		y = iD
		goto d
	}
	JB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	JC = m.G16
	JD = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[183])))
	if JB != JC {
		goto gY
	}
	JE = m.Env.PyDict_SetItem(m, e, tL, bU)
	a = m.M
	tM = JE
gZ:
	tN = 0
	if tN <= tM {
		goto g0
	}
	B = 402
	C = e
	D = bU
	E = j
	F = k
	G = tN
	goto e
gY:
	JF = m.Env.PyObject_SetItem(m, e, tL, bU)
	a = m.M
	tM = JF
	goto gZ
g0:
	tO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < tO {
		goto db
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = tP
	if tP != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
db:
	iE = 407
	JG = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[15])))
	dK = Fn602(m, JH)
	a = m.M
	if dK == 0 {
		y = iE
		goto d
	}
	e3 = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[184])))
	JJ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[24])))
	JK = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[1])))
	JL = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[185])))
	dL = Fn607(m, e3+777648, JI, JJ, JK, JL)
	a = m.M
	if dL == 0 {
		tQ = 0
		dQ = iE
		dR = e
		dS = tQ
		dT = j
		dU = k
		dV = dK
		dW = tQ
		goto s
	}
	JM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tR
	bV = Fn608(m, dK, b+68, -2147483647, tR)
	a = m.M
	tS = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < tS {
		goto dc
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = tT
	if tT != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
dc:
	tU = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < tU {
		goto dd
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = tV
	if tV != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
dd:
	if bV == 0 {
		y = iE
		goto d
	}
	JN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	JO = m.G16
	JP = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[186])))
	if JN != JO {
		goto g1
	}
	JQ = m.Env.PyDict_SetItem(m, e, tW, bV)
	a = m.M
	tX = JQ
g2:
	tY = 0
	if tY <= tX {
		goto g3
	}
	B = 407
	C = e
	D = bV
	E = j
	F = k
	G = tY
	goto e
g1:
	JR = m.Env.PyObject_SetItem(m, e, tW, bV)
	a = m.M
	tX = JR
	goto g2
g3:
	tZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < tZ {
		goto de
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = t0
	if t0 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
de:
	e4 = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[187])))
	JT = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[24])))
	JU = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[1])))
	JV = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[188])))
	aU = Fn607(m, e4+777664, JS, JT, JU, JV)
	a = m.M
	if aU == 0 {
		al = 413
		am = e
		an = j
		ao = k
		ap = 0
		goto k
	}
	JW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	JX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	JY = m.G16
	JZ = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(JZ)+uint32(_consts[91])))
	if JX != JY {
		goto g4
	}
	J0 = m.Env.PyDict_SetItem(m, e, t1, aU)
	a = m.M
	t2 = J0
g5:
	t3 = 0
	if t3 <= t2 {
		goto g6
	}
	B = 413
	C = e
	D = aU
	E = j
	F = k
	G = t3
	goto e
g4:
	J1 = m.Env.PyObject_SetItem(m, e, t1, aU)
	a = m.M
	t2 = J1
	goto g5
g6:
	t4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < t4 {
		goto df
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = t5
	if t5 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
df:
	t6 = 417
	e5 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[189])))
	J3 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[24])))
	J4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[1])))
	J5 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[190])))
	dM = Fn607(m, e5+777680, J2, J3, J4, J5)
	a = m.M
	if dM == 0 {
		y = t6
		goto d
	}
	J6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM
	t7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t7
	J7 = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[37])))
	bW = Fn608(m, J8, b+68, -2147483647, t7)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < t8 {
		goto dg
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = t9
	if t9 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
dg:
	if bW == 0 {
		y = t6
		goto d
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ka = m.G16
	Kb = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[139])))
	if J9 != Ka {
		goto g7
	}
	Kc = m.Env.PyDict_SetItem(m, e, ua, bW)
	a = m.M
	ub = Kc
g8:
	uc = 0
	if uc <= ub {
		goto g9
	}
	B = 417
	C = e
	D = bW
	E = j
	F = k
	G = uc
	goto e
g7:
	Kd = m.Env.PyObject_SetItem(m, e, ua, bW)
	a = m.M
	ub = Kd
	goto g8
g9:
	ud = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ud {
		goto dh
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ue
	if ue != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dh:
	uf = 422
	e6 = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[191])))
	Kf = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[24])))
	Kg = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[1])))
	Kh = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[192])))
	dN = Fn607(m, e6+777696, Ke, Kf, Kg, Kh)
	a = m.M
	if dN == 0 {
		y = uf
		goto d
	}
	Ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	ug = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ug
	Kj = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[37])))
	bX = Fn608(m, Kk, b+68, -2147483647, ug)
	a = m.M
	uh = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < uh {
		goto di
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ui
	if ui != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
di:
	if bX == 0 {
		y = uf
		goto d
	}
	Kl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Km = m.G16
	Kn = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[142])))
	if Kl != Km {
		goto ha
	}
	Ko = m.Env.PyDict_SetItem(m, e, uj, bX)
	a = m.M
	uk = Ko
hb:
	ul = 0
	if ul <= uk {
		goto hc
	}
	B = 422
	C = e
	D = bX
	E = j
	F = k
	G = ul
	goto e
ha:
	Kp = m.Env.PyObject_SetItem(m, e, uj, bX)
	a = m.M
	uk = Kp
	goto hb
hc:
	um = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < um {
		goto dj
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = un
	if un != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dj:
	iF = 0
	Kq = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[22])))
	bY = Fn604(m, k, Kr, j, e, iF, iF)
	a = m.M
	if bY == 0 {
		al = 328
		am = e
		an = j
		ao = k
		ap = iF
		goto k
	}
	Ks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	uo = 0
	up = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[1])))
	Ku = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[22])))
	Kv = m.Env.PyDict_SetItem(m, Kt, Ku, bY)
	a = m.M
	if !(uo <= Kv) {
		B = 328
		C = e
		D = bY
		E = j
		F = k
		G = uo
		goto e
	}
	uq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < uq {
		goto dk
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ur
	if ur != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dk:
	us = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < us {
		goto dl
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ut
	if ut != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dl:
	uu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < uu {
		goto dm
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = uv
	if uv != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
dm:
	uw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < uw {
		goto dn
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ux
	if ux != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
dn:
	Kw = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[22])))
	aV = Fn602(m, Kx)
	a = m.M
	if aV == 0 {
		goto do
	}
	Ky = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[87])))
	Kz = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	uz = *(*int32)(unsafe.Add(a, uint32(Kz)+72))
	if uz == 0 {
		goto hd
	}
	KA = m.T0[uz].(func(*base.Module, int32, int32) int32)(m, aV, uy)
	a = m.M
	dO = KA
he:
	if dO != 0 {
		goto hf
	}
	iG = 0
	al = 427
	am = aV
	an = iG
	ao = iG
	ap = iG
	goto k
do:
	r = 1
	s = 427
	goto b
hd:
	KB = m.Env.PyObject_GetAttr(m, aV, uy)
	a = m.M
	dO = KB
	goto he
hf:
	uA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uA {
		goto dp
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = uB
	if uB != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
dp:
	KC = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = KC
	uC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uC
	gu = Fn608(m, dO, b+68, -2147483647, uC)
	a = m.M
	uD = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < uD {
		goto dq
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = uE
	if uE != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
dq:
	if gu == 0 {
		goto do
	}
	uF = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < uF {
		goto dr
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = uG
	if uG != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
dr:
	dP = m.Env.PyDict_New(m)
	a = m.M
	if dP == 0 {
		goto n
	}
	uH = 0
	uI = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[1])))
	KE = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[193])))
	KF = m.Env.PyDict_SetItem(m, KD, KE, dP)
	a = m.M
	if !(uH <= KF) {
		uT = 1
		uU = dP
		uV = uH
		goto ap
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < uJ {
		goto m
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = uK
	if uK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	goto m
dw:
	KR = m.Env.PyErr_Occurred(m)
	a = m.M
	if KR != 0 {
		goto m
	}
	KS = m.G1
	KT = m.G3
	KU = *(*int32)(unsafe.Add(a, uint32(KT)))
	m.Env.PyErr_SetString(m, KU, KS+18670)
	a = m.M
	goto m
dy:
	wJ = 0
	goto dz
}
func Fn10249(m *base.Module, l0 int32) int32 {
	a := m.M
	var et, zP, b, zQ, iX, zR, zS, zT, iY, iZ, eu, cq, i0, i1, i2, i3 int32
	var i4, i5, fC, zU, zV, zW, zX, fD, fE, i6, zY, fF, zZ, fG, z0, i7 int32
	var fH, i8, i9, fI, ja, jb, fJ, am, c7, jc, jd, fK, z1, z2, cr, ev int32
	var b0, z3, z4, je, jf, z5, jg, jh, fL, c8, z6, z7, fM, ew, fN, fO int32
	var ex, ey, fP, fQ, ez, fR, z8, z9, ji, jj, eA, Aa, eB, jk, jl, Ab int32
	var jm, jn, fS, eC, jo, Ac, jp, jq, fT, jr, js, jt, ju, jv, fU, Ad int32
	var Ae, Af, jw, jx, eD, fV, fW, Ag, Ah, Ai, jy, jz, jA, fX, Aj, Ak int32
	var jB, c9, jC, jD, jE, jF, Al, Am, jG, An, Ao, fY, jH, Ap, jI, Aq int32
	var Ar, As, jJ, fZ, At, Au, Av, Aw, f0, Ax, Ay, jK, jL, Az, AA, jM int32
	var AB, jN, AC, jO, AD, AE, jP, cs, AF, AG, AH, jQ, AI, AJ, AK, jR int32
	var AL, jS, AM, jT, AN, jU, AO, jV, AP, jW, AQ, jX, AR, jY, AS, jZ int32
	var AT, j0, AU, j1, AV, j2, f, AW, f1, AX, AY, ct, j3, j4, AZ, A0 int32
	var A1, j5, j6, f2, A2, A3, cu, j7, j8, A4, A5, A6, j9, ka, f3, A7 int32
	var A8, A9, cv, kb, kc, kd, Ba, Bb, ke, Bc, cw, Bd, Be, Bf, Bg, Bh int32
	var kf, kg, kh, ki, kj, kk, kl, b1, Bi, Bj, Bk, Bl, Bm, Bn, cx, km int32
	var kn, cy, Bo, Bp, Bq, Br, Bs, ko, Bt, cz, Bu, Bv, Bw, Bx, By, kp int32
	var kq, kr, ks, kt, ku, kv, Bz, BA, b2, kw, kx, BB, ky, cA, kz, BC int32
	var BD, BE, kA, kB, kC, kD, f4, BF, BG, BH, cB, kE, kF, BI, BJ, kG int32
	var BK, cC, BL, BM, BN, BO, BP, kH, kI, kJ, kK, kL, kM, kN, f5, BQ int32
	var BR, a3, BS, BT, BU, BV, kO, kP, kQ, kR, kS, f6, BW, BX, BY, cD int32
	var kT, kU, BZ, B0, kV, B1, cE, B2, B3, B4, B5, B6, kW, kX, kY, kZ int32
	var k0, k1, k2, B7, B8, aN, b3, bN, B9, Ca, b4, k3, Cb, cF, bO, k4 int32
	var k5, k6, k7, Cc, Cd, b5, k8, cG, cH, k9, la, lb, lc, cI, ld, le int32
	var lf, lg, cJ, lh, li, lj, lk, ll, lm, Ce, Cf, Cg, ln, lo, Ch, Ci int32
	var cK, lp, Cj, Ck, cL, Cl, cM, lq, lr, cN, ls, lt, lu, lv, lw, lx int32
	var ly, Cm, Cn, Co, lz, lA, lB, lC, Cp, Cq, an, Cr, Cs, b6, lD, Ct int32
	var cO, lE, f7, bf, lF, lG, lH, lI, Cu, Cv, cP, f8, lJ, lK, cQ, cR int32
	var lL, lM, lN, lO, lP, lQ, cS, lR, lS, lT, lU, cT, lV, lW, lX, lY int32
	var lZ, l1, Cw, Cx, Cy, l2, l3, l4, eE, Cz, l5, CA, CB, z, CC, CD int32
	var l6, l7, l8, CE, CF, l9, f9, ah, ma, da, mb, CG, CH, CI, mc, md int32
	var CJ, CK, CL, me, mf, CM, CN, CO, mg, mh, CP, CQ, CR, mi, db, CS int32
	var CT, CU, CV, bg, mj, CW, dc, CX, CY, CZ, mk, C0, C1, ml, mm, mn int32
	var mo, aY, mp, ga, mq, C2, C3, C4, mr, ms, C5, C6, C7, gb, dd, C8 int32
	var C9, Da, Db, bh, Dc, de, Dd, De, Df, mt, Dg, Dh, mu, mv, mw, mx int32
	var my, Di, Dj, Dk, b7, Dl, mz, mA, Dm, Dn, Do, mB, mC, mD, mE, mF int32
	var gc, Dp, Dq, Dr, Ds, mG, gd, Dt, Du, Dv, Dw, mH, ge, Dx, Dy, Dz int32
	var DA, gf, gg, DB, DC, DD, DE, DF, DG, ao, gh, DH, mI, mJ, DI, DJ int32
	var DK, DL, DM, DN, DO, DP, DQ, DR, DS, eF, DT, gi, eG, mK, aa, b8 int32
	var bP, DU, DV, ap, gj, DW, mL, mM, DX, DY, DZ, D0, D1, D2, D3, D4 int32
	var D5, D6, D7, eH, D8, gk, eI, mN, ai, D9, Ea, aq, gl, Eb, mO, mP int32
	var Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, Em, eJ, En, gm, eK, mQ int32
	var aO, Eo, Ep, ar, gn, Eq, gp, mR, mS, Er, Es, Et, Eu, Ev, Ew, Ex int32
	var Ey, Ez, EA, EB, df, EC, b9, gq, mT, ED, EE, aP, gr, EF, mU, EG int32
	var EH, EI, EJ, EK, EL, EM, EN, EO, EP, EQ, eL, mV, mW, gs, mX, ER int32
	var ES, ET, EU, EV, EW, EX, mY, mZ, dg, dh, di, cU, m0, m1, m2, m3 int32
	var m4, cV, m5, m6, m7, m8, m9, na, nb, nc, nd, gt, ne, nf, ng, nh int32
	var EY, EZ, E0, ni, nj, dj, gu, E1, E2, E3, E4, gv, E5, E6, aQ, gw int32
	var E7, nk, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi, eM, nl, nm int32
	var Fj, Fk, as, gx, Fl, gy, nn, no, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft int32
	var Fu, Fv, Fw, dk, Fx, gz, ca, np, Fy, Fz, at, gA, FA, nq, nr, FB int32
	var FC, FD, FE, FF, FG, FH, FI, FJ, FK, FL, eN, FM, gB, eO, ns, W int32
	var FN, FO, au, nt, gC, FP, nu, nv, FQ, FR, FS, FT, FU, FV, FW, FX int32
	var FY, FZ, F0, eP, F1, gD, eQ, nw, ab, gE, nx, F2, F3, av, gF, F4 int32
	var ny, nz, F5, F6, F7, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, eR, Gg, gG int32
	var eS, nA, aj, dl, dm, Gh, Gi, aw, gH, Gj, nB, nC, Gk, Gl, Gm, Gn int32
	var Go, Gp, Gq, Gr, Gs, Gt, Gu, eT, Gv, eU, gI, nD, aR, Gw, Gx, ax int32
	var gJ, Gy, nE, nF, Gz, GA, GB, GC, GD, GE, GF, GG, GH, GI, GJ, eV int32
	var GK, gK, eW, nG, a4, gL, nH, GL, GM, GN, GO, GP, GQ, GR, GS, GT int32
	var nI, nJ, cb, cc, cd, ce, nK, nL, nM, nN, nO, nP, nQ, cW, gM, nR int32
	var nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, GU int32
	var GV, GW, n7, n8, n9, gN, GX, GY, GZ, G2, gO, gP, G9, Ha, Hb, Hc int32
	var gQ, Hd, He, ay, oa, gR, Hf, ob, oc, Hg, Hh, Hi, Hj, Hk, Hl, Hm int32
	var Hn, Ho, Hp, Hq, eX, Hr, eY, gS, od, X, Hs, Ht, az, gT, Hu, oe int32
	var of, Hv, Hw, Hx, Hy, Hz, HA, HB, HC, HD, HE, HF, eZ, HG, e0, gU int32
	var og, ac, HH, HI, aA, gV, HJ, oh, oi, HK, HL, HM, HN, HO, HP, HQ int32
	var HR, HS, HT, HU, e1, HV, gW, e2, oj, ak, dn, e3, HW, HX, aB, ok int32
	var gX, HY, ol, om, HZ, H0, H1, H2, H3, H4, H5, H6, H7, H8, H9, e4 int32
	var Ia, gY, e5, on, aS, Ib, Ic, aC, gZ, Id, oo, op, Ie, If, Ig, Ih int32
	var Ii, Ij, Ik, Il, Im, In, Io, e6, Ip, e7, g0, oq, a5, or, Iq, Ir int32
	var Is, It, Iu, Iv, Iw, os, ot, do, dp, dq, cX, ou, ov, ow, ox, oy int32
	var cY, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, Ix, Iy, Iz int32
	var oL, oM, IA, IB, aD, g1, IC, oN, oO, ID, IE, IF, IG, IH, II, IJ int32
	var IK, IL, IM, IN, e8, IO, g2, e9, oP, Q, IP, IQ, aE, oQ, g3, IR int32
	var oR, oS, IS, IT, IU, IV, IW, IX, IY, IZ, I0, I1, I2, fa, I3, g4 int32
	var fb, oT, Y, g5, oU, I4, I5, aF, g6, I6, oV, oW, I7, I8, I9, Ja int32
	var Jb, Jc, Jd, Je, Jf, Jg, Jh, fc, Ji, g7, fd, oX, ad, cf, dr, Jj int32
	var Jk, aG, g8, Jl, oY, oZ, Jm, Jn, Jo, Jp, Jq, Jr, Js, Jt, Ju, Jv int32
	var Jw, fe, Jx, ff, g9, o0, al, Jy, Jz, aH, ha, JA, o1, o2, JB, JC int32
	var JD, JE, JF, JG, JH, JI, JJ, JK, JL, fg, JM, hb, fh, o3, aT, JN int32
	var JO, aI, hc, JP, hd, o4, o5, JQ, JR, JS, JT, JU, JV, JW, JX, JY int32
	var JZ, J0, ds, J1, cg, he, o6, J2, J3, aU, hf, J4, o7, J5, J6, J7 int32
	var J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, fi, o8, o9, hg, pa, Kg, Kh, Ki int32
	var Kj, Kk, Kl, Km, Kn, Ko, pb, pc, ch, ci, cj, ck, pd, pe, pf, pg int32
	var ph, pi, pj, cZ, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv int32
	var pw, hh, px, py, pz, pA, Kp, Kq, Kr, pB, pC, hi, aZ, dt, pD, hj int32
	var pE, pF, Ks, Kt, hk, pG, Ku, Kv, du, pH, Kw, Kx, Ky, pI, Kz, pJ int32
	var pK, pL, KA, hl, pM, pN, pO, hm, KB, KC, dv, pP, hn, pQ, pR, KD int32
	var KE, ho, pS, KF, KG, dw, pT, KH, KI, KJ, KK, pU, pV, pW, KL, hp int32
	var pX, pY, pZ, p0, hq, KM, p1, p2, p3, p4, KN, KO, KP, p5, hr, KQ int32
	var p6, p7, p8, cl, p9, qa, qb, KR, KS, bQ, KT, qc, KU, qd, KV, KW int32
	var hs, qe, qf, KX, KY, KZ, c0, ht, qg, qh, hu, qi, K0, K1, K2, qj int32
	var qk, K3, K4, c1, ql, qm, hv, qn, qo, cm, qp, d, qq, qr, e, hw int32
	var qs, qt, K5, p, hx, qu, K6, K7, K8, fj, qv, qw, K9, La, qx, qy int32
	var qz, Lb, Lc, qA, hy, hz, dx, qB, qC, Ld, Le, Lf, qD, qE, Lg, Lh int32
	var Li, Lj, qF, dy, Lk, Ll, Lm, Ln, bi, Lo, hA, qG, hB, qH, qI, Lp int32
	var Lq, Lr, qJ, Ls, Lt, qK, qL, qM, qN, c2, a0, qO, qP, Lu, Lv, Lw int32
	var hC, qQ, Lx, Ly, Lz, dz, LA, LB, LC, LD, hD, LE, LF, dA, LG, cn int32
	var hE, qR, qS, LH, LI, LJ, qT, LK, LL, qU, qV, qW, qX, fk, bj, qY int32
	var qZ, LM, LN, LO, hF, dB, LP, LQ, LR, LS, hG, LT, LU, dC, LV, LW int32
	var LX, q0, q1, LY, LZ, q2, q3, hH, q4, q5, q6, hI, c3, hJ, L0, L3 int32
	var L4, L6, aV, q7, q8, Ma, Mb, Mc, q9, ra, Md, Me, Mf, hK, dD, Mg int32
	var Mh, Mi, Mj, a6, Mk, hL, rb, rc, hM, rd, re, rf, rg, Ml, Mm, Mn int32
	var rh, Mo, Mp, ri, rj, rk, rl, bk, rm, rn, ro, Mq, Mr, Ms, hN, dE int32
	var Mt, Mu, Mv, Mw, bl, Mx, dF, My, Mz, MA, rp, MB, MC, rq, rr, rs int32
	var rt, hO, bm, ru, rv, MD, ME, MF, hP, dG, MG, MH, MI, MJ, bn, MK int32
	var dH, ML, MM, MN, rw, MO, MP, rx, ry, rz, rA, aJ, hQ, dI, MQ, MR int32
	var MS, MT, aW, rB, rC, MU, MV, MW, rD, rE, MX, MY, MZ, rF, dJ, M0 int32
	var M1, M2, M3, hR, M4, rG, rH, M5, rI, rJ, rK, rL, rM, rN, M6, M7 int32
	var M8, rO, rP, M9, Na, rQ, rR, hS, rS, rT, rU, hT, fl, rV, rW, Nb int32
	var Nc, Nd, rX, dK, Ne, Nf, Ng, Nh, bo, Ni, hU, rY, hV, rZ, r0, Nj int32
	var Nk, Nl, r1, Nm, Nn, r2, r3, r4, r5, c4, aK, hW, No, Np, Nq, Nr int32
	var hX, r6, r7, Ns, Nt, Nu, r8, r9, Nv, Nw, Nx, Ny, hY, dL, Nz, NA int32
	var NB, NC, a7, ND, sa, hZ, sb, sc, sd, h0, se, sf, NE, NF, NG, sg int32
	var NH, NI, sh, si, sj, sk, bp, sl, sm, sn, NJ, NK, NL, h1, dM, NM int32
	var NN, NO, NP, h2, NQ, NR, dN, NS, NT, NU, so, sp, NV, NW, sq, sr int32
	var h3, ss, st, su, h4, h5, h6, sv, NX, NY, NZ, dO, N0, N1, N2, N3 int32
	var bR, N4, h7, sw, h8, sx, sy, sz, sA, sB, sC, N5, N6, N7, sD, sE int32
	var N8, N9, sF, sG, h9, sH, sI, sJ, ia, ib, sK, sL, Oa, Ob, Oc, sM int32
	var dP, Od, Oe, Of, Og, bq, Oh, ic, sN, id, sO, sP, Oi, Oj, Ok, sQ int32
	var Ol, Om, sR, sS, sT, sU, br, sV, sW, sX, On, Oo, Op, ie, dQ, Oq int32
	var Or, Os, Ot, ig, Ou, Ov, dR, aL, Ow, Ox, Oy, sY, sZ, Oz, OA, s0 int32
	var s1, ih, s2, s3, s4, ii, fm, s5, s6, OB, OC, OD, s7, s8, OE, OF int32
	var OG, OH, s9, dS, OI, OJ, OK, OL, bs, OM, ij, ta, ik, tb, tc, ON int32
	var OO, OP, td, OQ, OR, te, tf, tg, th, bt, ti, tj, tk, OS, OT, OU int32
	var il, dT, OV, OW, OX, OY, im, OZ, O0, dU, O1, O2, O3, tl, tm, O4 int32
	var O5, tn, to, in, tp, tq, io, O6, O7, ip, O8, tr, ts, O9, Pa, Pb int32
	var Pc, iq, tt, tu, tv, tw, tx, ty, tz, tA, tB, bu, tC, Pd, Pe, Pf int32
	var tD, Pg, Ph, Pi, dV, tE, Pj, Pk, Pl, Pm, bS, Pn, dW, tF, tG, Po int32
	var Pp, Pq, tH, tI, a1, tJ, ir, tK, Pr, Ps, Pt, tL, tM, Pu, Pv, Pw int32
	var is, dX, Px, Py, Pz, PA, bT, PB, dY, tN, tO, PC, PD, PE, tP, tQ int32
	var tR, aX, tS, PF, PG, PH, tT, PI, PJ, PK, tU, PL, PM, PN, tV, PO int32
	var PP, PQ, tW, PR, PS, PT, dZ, tX, PU, PV, PW, PX, bU, PY, d0, tY int32
	var tZ, PZ, P0, P1, t0, t1, aM, t2, fn, t3, P2, P3, P4, t4, t5, P5 int32
	var P6, P7, t6, t7, P8, P9, Qa, it, d1, Qb, Qc, Qd, Qe, bv, Qf, Qg int32
	var iu, t8, d2, t9, ua, Qh, Qi, Qj, ub, uc, ud, bw, ue, Qk, Ql, Qm int32
	var uf, Qn, Qo, Qp, d3, ug, Qq, Qr, Qs, Qt, bV, Qu, d4, uh, ui, Qv int32
	var Qw, Qx, uj, uk, R, ul, co, um, Qy, Qz, QA, un, uo, QB, QC, QD int32
	var up, uq, QE, QF, QG, ur, us, QH, QI, QJ, ut, uu, QK, QL, QM, uv int32
	var uw, QN, QO, QP, iv, d5, QQ, QR, QS, QT, bx, QU, QV, iw, ux, d6 int32
	var uy, uz, QW, QX, QY, uA, uB, uC, by, uD, QZ, Q0, Q1, uE, Q2, Q3 int32
	var Q4, d7, uF, Q5, Q6, Q7, Q8, bW, Q9, d8, uG, uH, Ra, Rb, Rc, uI int32
	var uJ, c, uK, o, uL, Rd, Re, Rf, uM, uN, Rg, Rh, Ri, uO, uP, Rj int32
	var Rk, Rl, uQ, uR, Rm, Rn, Ro, uS, uT, Rp, Rq, Rr, uU, uV, Rs, Rt int32
	var Ru, uW, uX, Rv, Rw, Rx, uY, uZ, Ry, Rz, RA, u0, u1, RB, RC, RD int32
	var u2, u3, RE, RF, RG, u4, u5, RH, RI, RJ, u6, u7, RK, RL, RM, u8 int32
	var u9, RN, RO, RP, va, vb, RQ, RR, RS, vc, vd, RT, RU, RV, ve, vf int32
	var RW, RX, RY, vg, vh, RZ, R0, R1, vi, vj, R2, R3, R4, vk, vl, R5 int32
	var R6, R7, vm, vn, R8, R9, Sa, vo, vp, Sb, Sc, Sd, vq, vr, Se, Sf int32
	var Sg, vs, vt, Sh, Si, Sj, vu, vv, Sk, Sl, Sm, vw, vx, Sn, So, Sp int32
	var vy, vz, Sq, Sr, Ss, vA, vB, St, Su, Sv, vC, vD, Sw, Sx, Sy, vE int32
	var vF, Sz, SA, SB, vG, vH, SC, SD, SE, vI, vJ, SF, SG, SH, vK, vL int32
	var SI, SJ, SK, vM, vN, SL, SM, SN, vO, vP, SO, SP, SQ, vQ, vR, SR int32
	var SS, ST, vS, vT, SU, SV, SW, vU, vV, SX, SY, SZ, vW, vX, S0, S1 int32
	var S2, vY, vZ, S3, S4, S5, v0, v1, S6, S7, S8, v2, v3, S9, Ta, Tb int32
	var v4, v5, Tc, Td, Te, v6, v7, Tf, Tg, Th, v8, v9, Ti, Tj, Tk, wa int32
	var wb, Tl, Tm, Tn, wc, wd, To, Tp, Tq, we, wf, Tr, Ts, Tt, wg, wh int32
	var Tu, Tv, Tw, wi, wj, Tx, Ty, Tz, wk, wl, TA, TB, TC, wm, wn, TD int32
	var TE, TF, wo, wp, TG, TH, TI, wq, wr, TJ, TK, TL, ws, wt, TM, TN int32
	var TO, wu, wv, TP, TQ, TR, ww, wx, TS, TT, TU, wy, wz, TV, TW, TX int32
	var wA, wB, TY, TZ, T1, wC, wD, T2, T3, T4, wE, wF, T5, T6, T7, wG int32
	var wH, T8, T9, Ua, wI, wJ, Ub, Uc, Ud, wK, wL, Ue, Uf, Ug, wM, wN int32
	var Uh, Ui, Uj, wO, wP, Uk, Ul, Um, wQ, wR, Un, Uo, Up, wS, wT, Uq int32
	var Ur, Us, wU, wV, Ut, Uu, Uv, wW, wX, Uw, Ux, Uy, wY, wZ, Uz, UA int32
	var UB, w0, w1, UC, UD, UE, w2, w3, UF, UG, UH, w4, w5, UI, UJ, UK int32
	var w6, w7, UL, UM, UN, w8, w9, UO, UP, UQ, xa, xb, UR, US, UT, xc int32
	var UU, UV, UW, xd, UX, UY, UZ, xe, U0, U1, U2, xf, U3, U4, U5, xg int32
	var U6, U7, U8, xh, U9, Va, Vb, xi, Vc, Vd, Ve, xj, Vf, Vg, Vh, xk int32
	var Vi, Vj, Vk, xl, Vl, Vm, Vn, xm, Vo, Vp, Vq, xn, Vr, Vs, Vt, xo int32
	var Vu, Vv, Vw, xp, Vx, Vy, Vz, xq, VA, VB, VC, xr, VD, VE, VF, xs int32
	var VG, VH, VI, xt, VJ, VK, VL, xu, VM, VN, VO, xv, VP, VQ, VR, xw int32
	var VS, VT, VU, xx, VV, VW, VX, xy, VY, VZ, V0, xz, V1, V2, V3, xA int32
	var V4, V5, V6, xB, V7, V8, V9, xC, Wa, Wb, Wc, xD, Wd, We, Wf, xE int32
	var Wg, Wh, Wi, xF, Wj, Wk, Wl, xG, Wm, Wn, Wo, xH, Wp, Wq, Wr, xI int32
	var Ws, Wt, Wu, xJ, Wv, Ww, Wx, xK, Wy, Wz, WA, xL, WB, WC, WD, xM int32
	var WE, WF, WG, xN, WH, WI, WJ, xO, WK, WL, WM, xP, WN, WO, WP, xQ int32
	var WQ, WR, WS, xR, WT, WU, WV, xS, WW, WX, WY, xT, WZ, W0, W1, xU int32
	var W2, W3, W4, xV, W5, W6, W7, xW, W8, W9, Xa, xX, Xb, Xc, Xd, xY int32
	var Xe, Xf, Xg, xZ, Xh, Xi, Xj, x0, Xk, Xl, Xm, x1, Xn, Xo, Xp, x2 int32
	var Xq, Xr, Xs, x3, Xt, Xu, Xv, x4, Xw, Xx, Xy, x5, Xz, XA, XB, x6 int32
	var XC, XD, XE, x7, XF, XG, XH, x8, XI, XJ, XK, x9, XL, XM, XN, ya int32
	var XO, XP, XQ, yb, XR, XS, XT, yc, XU, XV, XW, yd, XX, XY, XZ, ye int32
	var X0, X1, X2, yf, X3, X4, X5, yg, X6, X7, X8, yh, X9, Ya, Yb, yi int32
	var Yc, Yd, Ye, yj, Yf, Yg, Yh, yk, Yi, Yj, Yk, yl, ym, Yl, Ym, Yn int32
	var yn, yo, a8, d9, Yo, Yp, cp, Yq, yp, Yr, Ys, Yt, Yu, Yv, yq, yr int32
	var ys, yt, c5, Yw, Yx, Yy, yu, ix, Yz, yv, yw, yx, iy, iz, yy, yz int32
	var YA, YB, iA, YC, YD, YE, yA, yB, yC, iB, YF, yD, yE, yF, iC, YG int32
	var yG, yH, yI, yJ, YH, YI, YJ, yK, yL, c6, yM, yN, YK, YL, YM, yO int32
	var yP, bX, yQ, iD, YN, yR, yS, yT, iE, YO, yU, yV, yW, fo, yX, iF int32
	var v, yY, w, x, y, yZ, fp, ae, af, ag, y0, q, r, s, y1, iG int32
	var y2, y3, y4, y5, y6, y7, y8, y9, za, zb, iH, A, B, C, zc, fq int32
	var fr, fs, zd, ft, fu, fv, fw, ze, S, T, U, V, zf, zg, zh, zi int32
	var iI, zj, iJ, iK, iL, iM, zk, zl, zm, zn, ea, eb, ec, ed, ee, a9 int32
	var ba, bb, bc, bd, be, F, G, H, I, J, D, K, zo, zp, bz, bA int32
	var bB, bC, bD, bE, zq, zr, iN, iO, iP, iQ, iR, iS, bF, bG, bH, bI int32
	var bJ, g, h, i, j, k, l, n, zs, zt, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, zu, zv, zw, Z, t, u, YP, YQ, YR, iT int32
	var zx, zy, zz, fx, fy, zA, bK, bL, zB, L, E, N, O, P, fz, zC int32
	var zD, bY, a2, bZ, er, es, fA, zE, zF, zG, zH, zI, zJ, YS, zK, YT int32
	var YU, iU, zL, fB, YV, zM, zN, YW, YX, YY, YZ, bM, Y0, Y1, zO, iV int32
	var iW int32
	var Y2, Y3, Y4, Y5, Y6, Y7, Y8, Y9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zY, CW, Dc, Dl, Lo, LE, LT, Mk, Mx, MK, M4, Ni, ND, NQ, N4, Oh
	_, _, _, _, _, _, _, _, _, _, _, _ = Ou, OM, OZ, O8, Pn, PB, PY, Qf, Qu, QU, Q9, Yt
	et = 0
	zP = m.G0
	b = zP - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = et
	zQ = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[194])))
	if iX == et {
		goto dN
	}
	if iX == l0 {
		iV = b
		iW = et
		goto aC
	}
	zR = m.G1
	zS = m.G6
	zT = *(*int32)(unsafe.Add(a, uint32(zS)))
	m.Env.PyErr_SetString(m, zT, zR+121734)
	a = m.M
	iV = b
	iW = -1
aC:
	m.G0 = iV + 336
	return iW
dN:
	iY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iY {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iY + 1
dO:
	iZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[194]))) = l0
	eu = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[195]))) = eu
	cq = 1
	if eu == 0 {
		goto C
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < i0 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = i0 + 1
dP:
	i1 = m.G1
	i2 = m.Env.PyImport_AddModuleRef(m, i1+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[196]))) = i2
	if i2 == 0 {
		goto C
	}
	i3 = m.G1
	i4 = m.Env.PyImport_AddModuleRef(m, i3+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[197]))) = i4
	if i4 == 0 {
		goto C
	}
	i5 = 0
	fC = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[194])))
	zV = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[196])))
	zW = m.Env.PyObject_SetAttrString(m, zU, fC+95811, zV)
	a = m.M
	if zW < i5 {
		bK = i5
		bL = cq
		goto n
	}
	zX = m.G7
	fD = *(*int32)(unsafe.Add(a, uint32(zX)))
	if fD&-65536 == 51314688 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(fD) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(fD)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	fE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fE + 39203
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fE + 54375
	i6 = b + 128
	zY = m.Env.PyOS_snprintf(m, i6, int32(200), fE+72655, b+32)
	a = m.M
	fF = 0
	zZ = m.Env.PyErr_WarnEx(m, fF, i6, int32(1))
	a = m.M
	if fF <= zZ {
		goto aD
	}
	bK = fF
	bL = 1
n:
	zB = 0
	L = bK
	E = b
	N = zB
	O = bL
	P = zB
i:
	fz = *(*int32)(unsafe.Add(a, uint32(E)+120))
	if fz == 0 {
		bY = L
		a2 = E
		bZ = N
		er = O
		es = P
		goto v
	}
	zC = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < zC {
		bY = L
		a2 = E
		bZ = N
		er = O
		es = P
		goto v
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = zD
	if zD != 0 {
		bY = L
		a2 = E
		bZ = N
		er = O
		es = P
		goto v
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
	bY = L
	a2 = E
	bZ = N
	er = O
	es = P
v:
	fA = *(*int32)(unsafe.Add(a, uint32(a2)+116))
	if fA == 0 {
		goto D
	}
	zE = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < zE {
		goto D
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = zF
	if zF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
D:
	if bZ == 0 {
		goto E
	}
	zG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < zG {
		goto E
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = zH
	if zH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
E:
	if bY == 0 {
		goto F
	}
	zI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < zI {
		goto F
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = zJ
	if zJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
F:
	YS = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(YS)+uint32(_consts[194])))
	if zK == 0 {
		goto dQ
	}
	YT = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(YT)+uint32(_consts[195])))
	if es^1|base.B2i32(YU == 0) != 0 {
		fB = zK
		goto dR
	}
	iU = m.G1
	Fn10282(m, iU+39198, er, iU+2765)
	a = m.M
	zL = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[194])))
	if zL == 0 {
		bM = a2
		goto o
	}
	fB = zL
dR:
	YV = m.G1
	*(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[194]))) = 0
	zM = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < zM {
		bM = a2
		goto o
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = zN
	if zN != 0 {
		bM = a2
		goto o
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
	bM = a2
o:
	Y0 = m.G1
	Y1 = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[194])))
	if Y1 != 0 {
		goto dS
	}
	zO = -1
dT:
	iV = bM
	iW = zO
	goto aC
C:
	bK = 0
	bL = cq
	goto n
aD:
	fG = 0
	z0 = m.G1
	i7 = m.Env.PyTuple_New(m, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[198]))) = i7
	if i7 == fG {
		bK = fG
		bL = cq
		goto n
	}
	fH = 0
	i8 = m.G1
	i9 = m.Env.PyBytes_FromStringAndSize(m, i8+125320, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[199]))) = i9
	if i9 == fH {
		bK = fH
		bL = cq
		goto n
	}
	fI = 0
	ja = m.G1
	jb = m.Env.PyUnicode_FromStringAndSize(m, ja+125320, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[200]))) = jb
	if jb == fI {
		bK = fI
		bL = cq
		goto n
	}
	fJ = 0
	am = m.Env.PyBytes_FromStringAndSize(m, fJ, int32(5628))
	a = m.M
	if am == fJ {
		bK = fJ
		bL = cq
		goto n
	}
	c7 = am + 16
	jc = 0
	jd = jc
	fK = jc
dU:
	z1 = m.G1
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(z1+712192+fK))))
	cr = jd
	ev = z2 | 65280
	b0 = fK + 1
dV:
	if ev&1 == 0 {
		goto dW
	}
	z3 = m.G1
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(z3+712192+b0))))
	*(*uint8)(unsafe.Add(a, uint32(c7+cr))) = uint8(z4)
	je = 1
	ex = cr + je
	ey = b0 + je
dX:
	if 5628 <= uint32(ex) {
		goto dY
	}
	if ev&512 == 0 {
		jd = ex
		fK = ey
		goto dU
	}
	cr = ex
	ev = int32(uint32(ev) >> 1)
	b0 = ey
	goto dV
dY:
	if ey != 3912 {
		goto dZ
	}
	fP = 0
	fQ = fP
	ez = fP
	fR = fP
d0:
	z8 = m.G1
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(z8+710624+ez))))
	ji = z9 & 127
	jj = 0
	eA = m.Env.PyUnicode_DecodeUTF8(m, c7+fQ, ji, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eA
	if eA == jj {
		eB = eA
		goto aE
	}
	if uint32(fR) < 47 {
		eB = eA
		goto aE
	}
	m.Env.PyUnicode_InternInPlace(m, b+128)
	a = m.M
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eB = Aa
aE:
	if eB != 0 {
		goto d1
	}
	jk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jk {
		goto w
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jl
	if jl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	bK = 0
	bL = 1
	goto n
dW:
	jf = b0 + 2
	z5 = m.G1
	jg = z5 + 712192 + b0
	jh = int32(*(*int8)(unsafe.Add(a, uint32(jg))))
	fL = jh & 255
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(jg+1))))
	if jh <= -1 {
		goto d2
	}
	fM = jf
	ew = c8
	fN = fL
aF:
	fO = ew + 3
	if fO == 0 {
		goto d3
	}
	base.MemoryCopy(m, c7+cr, c7+(cr-(fN+ew))+-3, fO)
d3:
	ex = fO + cr
	ey = fM
	goto dX
d2:
	if !(base.I32_extend8_s(c8) < 0) {
		fM = jf
		ew = c8 & 31
		fN = c8<<2&384 + fL
		goto aF
	}
	z6 = m.G1
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(z6+712192+b0+2))))
	fM = b0 + 3
	ew = z7
	fN = c8<<7&16256 + fL
	goto aF
x:
	zA = 0
	L = zA
	E = b
	N = zA
	O = fx
	P = fy
	goto i
aG:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bK = 0
	bL = zz
	goto n
dZ:
	YP = m.G1
	YQ = m.G6
	YR = *(*int32)(unsafe.Add(a, uint32(YQ)))
	m.Env.PyErr_SetString(m, YR, YP+71636)
	a = m.M
	iT = 1
	zx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < zx {
		fx = iT
		fy = 0
		goto x
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = zy
	if zy != 0 {
		fx = iT
		fy = 0
		goto x
	}
	zz = iT
	goto aG
d4:
	fS = jm
	eC = -120
d5:
	jo = m.G1
	Ac = int32(*(*uint16)(unsafe.Add(a, uint32(jo+712064+eC+120))))
	jp = Ac & 511
	jq = m.Env.PyBytes_FromStringAndSize(m, c7+fS, jp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo+1051076+eC+2440))) = jq
	if jq != 0 {
		goto d6
	}
	fT = 1
	jr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jr {
		fx = fT
		fy = 0
		goto x
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = js
	if js != 0 {
		fx = fT
		fy = 0
		goto x
	}
	zz = fT
	goto aG
d1:
	Ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ab+1051076+ez+884))) = eB
	jm = fQ + ji
	jn = fR + 1
	if jn != 359 {
		fQ = jm
		ez = ez + 4
		fR = jn
		goto d0
	}
	goto d4
d7:
	ju = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ju {
		goto aH
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jv
	if jv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aH:
	fU = 884
d8:
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad+1051076+fU)))
	Af = m.Env.PyObject_Hash(m, Ae)
	a = m.M
	if Af == -1 {
		goto w
	}
	jw = fU + 4
	if jw != 2440 {
		fU = jw
		goto d8
	}
	jx = m.G1
	eD = 0
	fV = jx + 1053516
	fW = jx + 716066
d9:
	if 54 < uint32(eD) {
		goto ea
	}
	Ag = m.G1
	Ah = int32(*(*int8)(unsafe.Add(a, uint32(Ag+716112+eD))))
	jy = Ah
eb:
	jz = m.Env.PyLong_FromLong(m, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fV))) = jz
	if jz == 0 {
		goto w
	}
	jA = eD + 1
	if jA != 138 {
		eD = jA
		fV = fV + 4
		fW = fW + 2
		goto d9
	}
	fX = 0
	Aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Aj != 0 {
		Z = fX
		goto j
	}
	Ak = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Ak
	jB = 1
	c9 = m.Env.PyTuple_Pack(m, jB, b+16)
	a = m.M
	if c9 == 0 {
		goto ec
	}
	jC = m.G1
	jD = Fn10250(m, 0, jC+921456, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[201]))) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < jE {
		jG = jD
		goto ed
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = jF
	if jF != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
ee:
	Al = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[201])))
	jG = Am
ed:
	if jG != 0 {
		goto ef
	}
ec:
	An = m.Env.PyErr_Occurred(m)
	a = m.M
	if An != 0 {
		t = fX
		u = jB
		goto d
	}
ef:
	Ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ao != 0 {
		Z = fX
		goto j
	}
	fY = m.G1
	jH = 0
	Ap = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[201])))
	jI = Fn10250(m, Ap, fY+921544, jH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[202]))) = jI
	if jI != 0 {
		goto eg
	}
	Aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if Aq != 0 {
		Z = jH
		goto j
	}
eg:
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[203])))
	if As == 0 {
		goto eh
	}
	jJ = 0
	fZ = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[194])))
	Au = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[204])))
	Av = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[205])))
	Aw = m.Env.PyObject_SetAttr(m, At, Au, Av)
	a = m.M
	if Aw < jJ {
		Z = jJ
		goto j
	}
eh:
	f0 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if f0 == 0 {
		goto aI
	}
	Ax = m.G1
	Ay = m.Env.PyDict_GetItemString(m, f0, Ax+39203)
	a = m.M
	if Ay != 0 {
		goto ei
	}
	jK = 0
	jL = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[194])))
	AA = m.Env.PyDict_SetItemString(m, f0, jL+39203, Az)
	a = m.M
	if AA < jK {
		Z = jK
		goto j
	}
ei:
	jM = 0
	AB = Fn10251(m)
	a = m.M
	if AB < jM {
		Z = jM
		goto j
	}
	jN = 0
	AC = Fn10252(m)
	a = m.M
	if AC < jN {
		Z = jN
		goto j
	}
	jO = 0
	AD = Fn10253(m)
	a = m.M
	if AD < jO {
		Z = jO
		goto j
	}
	AE = m.G1
	jP = m.G5
	*(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[206]))) = jP
	cs = *(*int32)(unsafe.Add(a, uint32(jP)))
	if cs < 1073741824 {
		goto ej
	}
	AF = m.G1
	AG = m.G5
	*(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[207]))) = AG
ek:
	AI = m.G1
	AJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[208]))) = AJ
el:
	jS = 0
	AM = Fn10255(m)
	a = m.M
	if AM < jS {
		Z = jS
		goto j
	}
	jT = 0
	AN = Fn10256(m)
	a = m.M
	if AN < jT {
		Z = jT
		goto j
	}
	jU = 0
	AO = Fn10257(m)
	a = m.M
	if AO < jU {
		Z = jU
		goto j
	}
	jV = 0
	AP = Fn10258(m)
	a = m.M
	if AP < jV {
		Z = jV
		goto j
	}
	jW = 0
	AQ = Fn10259(m)
	a = m.M
	if AQ < jW {
		Z = jW
		goto j
	}
	jX = 0
	AR = Fn10260(m)
	a = m.M
	if AR < jX {
		Z = jX
		goto j
	}
	jY = 0
	AS = Fn10261(m)
	a = m.M
	if AS < jY {
		Z = jY
		goto j
	}
	jZ = 0
	AT = Fn10262(m)
	a = m.M
	if AT < jZ {
		Z = jZ
		goto j
	}
	j0 = 0
	AU = Fn10263(m)
	a = m.M
	if AU < j0 {
		Z = j0
		goto j
	}
	j1 = 0
	AV = Fn10264(m)
	a = m.M
	if AV < j1 {
		Z = j1
		goto j
	}
	j2 = 0
	f = 1
	AW = Fn10265(m)
	a = m.M
	if j2 <= AW {
		goto em
	}
	L = j2
	E = b
	N = 0
	O = 1
	P = f
	goto i
d6:
	jt = eC + 4
	if jt != 0 {
		fS = fS + jp
		eC = jt
		goto d5
	}
	goto d7
ea:
	Ai = int32(*(*int16)(unsafe.Add(a, uint32(fW))))
	jy = Ai
	goto eb
d:
	L = t
	E = b
	N = 0
	O = u
	P = 1
	goto i
j:
	t = Z
	u = 1
	goto d
aI:
	t = 0
	u = 1
	goto d
en:
	AK = m.G1
	jR = m.G5
	*(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[208]))) = jR
	*(*int32)(unsafe.Add(a, uint32(jR))) = cs + 2
	if 1073741821 < cs {
		goto eo
	}
	AL = m.G5
	*(*int32)(unsafe.Add(a, uint32(AL))) = cs + 3
eo:
	goto el
ej:
	AH = m.G1
	jQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[207]))) = jQ
	*(*int32)(unsafe.Add(a, uint32(jQ))) = cs + 1
	if cs != 1073741823 {
		goto en
	}
	goto ek
em:
	f1 = 0
	AX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[209])))
	ct = Fn10266(m, AY, f1, f1)
	a = m.M
	if ct == 0 {
		L = f1
		E = b
		N = 0
		O = 10
		P = f
		goto i
	}
	j3 = 0
	j4 = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[195])))
	A0 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[209])))
	A1 = m.Env.PyDict_SetItem(m, AZ, A0, ct)
	a = m.M
	if j3 <= A1 {
		goto ep
	}
	S = 10
	T = j3
	U = ct
	V = 0
k:
	zf = 0
	a9 = zf
	ba = S
	bb = T
	bc = zf
	bd = U
	be = V
m:
	F = 0
	G = a9
	H = ba
	I = bb
	J = bc
	D = bd
	K = be
h:
	zo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < zo {
		goto aJ
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = zp
	if zp != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aJ:
	if I == 0 {
		bF = F
		bG = G
		bH = H
		bI = J
		bJ = K
		goto q
	}
	bz = F
	bA = G
	bB = H
	bC = I
	bD = J
	bE = K
r:
	zq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < zq {
		bF = bz
		bG = bA
		bH = bB
		bI = bD
		bJ = bE
		goto q
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = zr
	if zr != 0 {
		bF = bz
		bG = bA
		bH = bB
		bI = bD
		bJ = bE
		goto q
	}
	iN = bz
	iO = bA
	iP = bB
	iQ = bC
	iR = bD
	iS = bE
aK:
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
	bF = iN
	bG = iO
	bH = iP
	bI = iR
	bJ = iS
q:
	if bJ == 0 {
		ef = bF
		eg = b
		eh = bG
		ei = bH
		ej = bI
		ek = f
		goto G
	}
	g = bF
	h = b
	i = bG
	j = bH
	k = bI
	l = f
	n = bJ
b:
	zs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < zs {
		ef = g
		eg = h
		eh = i
		ei = j
		ej = k
		ek = l
		goto G
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = zt
	if zt != 0 {
		ef = g
		eg = h
		eh = i
		ei = j
		ej = k
		ek = l
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ef = g
	eg = h
	eh = i
	ei = j
	ej = k
	ek = l
G:
	if ej == 0 {
		L = ef
		E = eg
		N = eh
		O = ei
		P = ek
		goto i
	}
	el = ef
	em = eg
	en = eh
	eo = ei
	ep = ej
	eq = ek
aL:
	zu = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < zu {
		L = el
		E = em
		N = en
		O = eo
		P = eq
		goto i
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = zv
	if zv != 0 {
		L = el
		E = em
		N = en
		O = eo
		P = eq
		goto i
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	L = el
	E = em
	N = en
	O = eo
	P = eq
	goto i
aM:
	t = zw
	u = 21
	goto d
t:
	a9 = ea
	ba = eb
	bb = ec
	bc = 0
	bd = ed
	be = ee
	goto m
aN:
	zn = 0
	ea = zk
	eb = zl
	ec = zn
	ed = zm
	ee = zn
	goto t
H:
	ea = iJ
	eb = iK
	ec = iL
	ed = iM
	ee = 0
	goto t
aO:
	zj = 0
	a9 = bN
	ba = b3
	bb = zj
	bc = bO
	bd = aN
	be = zj
	goto m
aP:
	iI = 0
	bz = zg
	bA = iI
	bB = zh
	bC = zi
	bD = iI
	bE = iI
	goto r
ep:
	j5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < j5 {
		goto aQ
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = j6
	if j6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aQ:
	f2 = 0
	A2 = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[210])))
	cu = Fn10266(m, A3, f2, f2)
	a = m.M
	if cu == 0 {
		L = f2
		E = b
		N = 0
		O = 11
		P = f
		goto i
	}
	j7 = 0
	j8 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[195])))
	A5 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[210])))
	A6 = m.Env.PyDict_SetItem(m, A4, A5, cu)
	a = m.M
	if !(j7 <= A6) {
		S = 11
		T = j7
		U = cu
		V = 0
		goto k
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < j9 {
		goto aR
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ka
	if ka != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aR:
	f3 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A7
	A8 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A8
	A9 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[213])))
	cv = Fn10266(m, A9, b+128, 2)
	a = m.M
	if cv == 0 {
		kb = 0
		L = kb
		E = b
		N = kb
		O = 12
		P = f
		goto i
	}
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kc
	kd = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ba
	Bb = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Bb
	ke = kc
eq:
	Bc = *(*int32)(unsafe.Add(a, uint32(b+128+ke<<2)))
	cw = Fn10267(m, cv, Bc)
	a = m.M
	if cw == 0 {
		goto aS
	}
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[195])))
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Bg = *(*int32)(unsafe.Add(a, uint32(b+128+Bf<<2)))
	Bh = m.Env.PyDict_SetItem(m, Be, Bg, cw)
	a = m.M
	if Bh < 0 {
		goto aS
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kf {
		goto aT
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kg
	if kg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aT:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ki = 1
	kj = kh + ki
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kj
	if kh < ki {
		ke = kj
		goto eq
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kk {
		goto aU
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kl
	if kl != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aU:
	b1 = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Bi
	Bj = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Bj
	Bk = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Bk
	Bl = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Bl
	Y2 = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y2
	Bm = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Bm
	Bn = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[220])))
	cx = Fn10266(m, Bn, b+128, 7)
	a = m.M
	if cx != 0 {
		goto er
	}
	km = 0
	L = km
	E = b
	N = km
	O = 13
	P = 1
	goto i
aV:
	kR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kR {
		goto aW
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kS
	if kS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aW:
	if kQ == 0 {
		goto y
	}
	f6 = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = BW
	BX = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = BX
	BY = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[223])))
	cD = Fn10266(m, BY, b+128, 2)
	a = m.M
	if cD != 0 {
		goto es
	}
	t = f5
	u = 19
	goto d
aX:
	S = 16
	T = cC
	U = cB
	V = 0
	goto k
aY:
	S = 13
	T = cz
	U = cx
	V = 0
	goto k
aS:
	S = 12
	T = cw
	U = cv
	V = 0
	goto k
er:
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kn
	cy = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Bo
	Bp = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Bp
	Bq = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Bq
	Br = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Br
	Y3 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y3
	Bs = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Bs
	ko = kn
et:
	Bt = *(*int32)(unsafe.Add(a, uint32(b+128+ko<<2)))
	cz = Fn10267(m, cx, Bt)
	a = m.M
	if cz == 0 {
		goto aY
	}
	Bu = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[195])))
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Bx = *(*int32)(unsafe.Add(a, uint32(b+128+Bw<<2)))
	By = m.Env.PyDict_SetItem(m, Bv, Bx, cz)
	a = m.M
	if By < 0 {
		goto aY
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kp {
		goto aZ
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kq
	if kq != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aZ:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ks = kr + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ks
	if kr < 6 {
		ko = ks
		goto et
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kt {
		goto a0
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ku
	if ku != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
a0:
	kv = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Bz
	BA = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[225])))
	b2 = Fn10266(m, BA, b+128, 1)
	a = m.M
	if b2 == 0 {
		t = 0
		u = 15
		goto d
	}
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kw
	kx = 15
	BB = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[224])))
	cA = Fn10267(m, b2, ky)
	a = m.M
	if cA == 0 {
		S = kx
		T = kw
		U = b2
		V = 0
		goto k
	}
	kz = 0
	BC = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[195])))
	BE = m.Env.PyDict_SetItem(m, BD, ky, cA)
	a = m.M
	if !(kz <= BE) {
		S = kx
		T = cA
		U = b2
		V = kz
		goto k
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kA {
		goto a1
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kB
	if kB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
a1:
	kC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kC {
		goto a2
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kD
	if kD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
a2:
	f4 = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = BF
	BG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = BG
	BH = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[228])))
	cB = Fn10266(m, BH, b+128, 2)
	a = m.M
	if cB == 0 {
		t = 0
		u = 16
		goto d
	}
	kE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kE
	kF = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = BI
	BJ = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = BJ
	kG = kE
eu:
	BK = *(*int32)(unsafe.Add(a, uint32(b+128+kG<<2)))
	cC = Fn10267(m, cB, BK)
	a = m.M
	if cC == 0 {
		goto aX
	}
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[195])))
	BN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	BO = *(*int32)(unsafe.Add(a, uint32(b+128+BN<<2)))
	BP = m.Env.PyDict_SetItem(m, BM, BO, cC)
	a = m.M
	if BP < 0 {
		goto aX
	}
	kH = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kH {
		goto a3
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kI
	if kI != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
a3:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kK = 1
	kL = kJ + kK
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kL
	if kJ < kK {
		kG = kL
		goto eu
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kM {
		goto a4
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kN
	if kN != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
a4:
	f5 = 0
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[214])))
	a3 = Fn10268(m, BR)
	a = m.M
	if a3 == 0 {
		t = f5
		u = 18
		goto d
	}
	BS = m.G18
	if a3 == BS {
		goto a5
	}
	BT = m.G17
	if a3 == BT {
		goto a5
	}
	BU = m.G5
	if a3 != BU {
		goto ev
	}
a5:
	BV = m.G18
	kQ = base.B2i32(a3 == BV)
	goto aV
ev:
	kO = 0
	kP = m.Env.PyObject_IsTrue(m, a3)
	a = m.M
	if kO <= kP {
		kQ = kP
		goto aV
	}
	S = 18
	T = kO
	U = a3
	V = 0
	goto k
z:
	ze = 0
	bz = ft
	bA = ze
	bB = fu
	bC = fv
	bD = fw
	bE = ze
	goto r
A:
	zd = 0
	bz = fq
	bA = zd
	bB = fr
	bC = fs
	bD = zd
	bE = z
	goto r
I:
	a9 = bP
	ba = b8
	bb = ai
	bc = aO
	bd = aa
	be = 0
	goto m
g:
	zc = 0
	g = zc
	h = b
	i = zc
	j = A
	k = B
	l = f
	n = C
	goto b
a6:
	mV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mV {
		goto a7
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mW
	if mW != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a7:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gs
	mX = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ER
	ES = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ES
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	ET = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	EU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	EV = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	EW = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	EX = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	mY = EV + (EU + ET) + EW + EX + 16
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(gs)+16))
	dg = 25
	dh = 31
	di = 2
	cU = 7
	m0 = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	m1 = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	m2 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	m3 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	m4 = mZ<<(uint(dg)%32)>>(uint(dh)%32) + int32(uint32(mZ)>>(uint(di)%32))&cU | (m0<<(uint(dg)%32)>>(uint(dh)%32) + int32(uint32(m0)>>(uint(di)%32))&cU | (m1<<(uint(dg)%32)>>(uint(dh)%32) + int32(uint32(m1)>>(uint(di)%32))&cU | (m2<<(uint(dg)%32)>>(uint(dh)%32) + int32(uint32(m2)>>(uint(di)%32))&cU | (m3<<(uint(dg)%32)>>(uint(dh)%32) + int32(uint32(m3)>>(uint(di)%32))&cU))))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = m4
	cV = Fn10273(m, b+80, cU, mY, m4)
	a = m.M
	if cV == 0 {
		goto I
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m5 {
		goto a8
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = m6
	if m6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a8:
	m7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < m7 {
		goto a9
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = m8
	if m8 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a9:
	m9 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < m9 {
		goto ba
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = na
	if na != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ba:
	nb = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < nb {
		goto bb
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = nc
	if nc != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bb:
	nd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nd
	gt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ne = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < ne {
		goto bc
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = nf
	if nf != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
bc:
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ng
	nh = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[195])))
	EZ = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[231])))
	E0 = m.Env.PyDict_SetItem(m, EY, EZ, cV)
	a = m.M
	if ng <= E0 {
		goto ew
	}
	A = 50
	B = nd
	C = cV
	goto g
bd:
	S = 19
	T = cE
	U = cD
	V = 0
	goto k
y:
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[232])))
	aN = Fn10268(m, B8)
	a = m.M
	if aN == 0 {
		zw = f5
		goto aM
	}
	b3 = 21
	bN = 0
	B9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[218])))
	b4 = Fn10268(m, Ca)
	a = m.M
	if b4 == bN {
		zk = bN
		zl = b3
		zm = aN
		goto aN
	}
	k3 = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Cb
	Y4 = *(*int64)(unsafe.Add(a, uint32(k3)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y4
	cF = m.Env.PyTuple_FromArray(m, b+128, int32(3))
	a = m.M
	if cF == 0 {
		iJ = bN
		iK = b3
		iL = b4
		iM = aN
		goto H
	}
	bO = Fn10269(m, b4, cF)
	a = m.M
	if bO == 0 {
		ea = bN
		eb = b3
		ec = b4
		ed = aN
		ee = cF
		goto t
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < k4 {
		goto be
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = k5
	if k5 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
be:
	k6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < k6 {
		goto bf
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = k7
	if k7 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bf:
	Cc = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[218])))
	b5 = Fn10268(m, Cd)
	a = m.M
	if b5 == 0 {
		goto aO
	}
	k8 = m.G1
	Y5 = *(*int64)(unsafe.Add(a, uint32(k8)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y5
	Y6 = *(*int64)(unsafe.Add(a, uint32(k8)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y6
	cG = m.Env.PyTuple_FromArray(m, b+128, int32(4))
	a = m.M
	if cG != 0 {
		goto ex
	}
	a9 = bN
	ba = b3
	bb = 0
	bc = bO
	bd = aN
	be = b5
	goto m
es:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kT
	kU = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = BZ
	B0 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B0
	kV = kT
ey:
	B1 = *(*int32)(unsafe.Add(a, uint32(b+128+kV<<2)))
	cE = Fn10267(m, cD, B1)
	a = m.M
	if cE == 0 {
		goto bd
	}
	B2 = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[195])))
	B4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	B5 = *(*int32)(unsafe.Add(a, uint32(b+128+B4<<2)))
	B6 = m.Env.PyDict_SetItem(m, B3, B5, cE)
	a = m.M
	if B6 < 0 {
		goto bd
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kW {
		goto bg
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kX
	if kX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bg:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kZ = 1
	k0 = kY + kZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k0
	if kY < kZ {
		kV = k0
		goto ey
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < k1 {
		goto y
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = k2
	if k2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	goto y
ex:
	cH = Fn10269(m, b5, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cH
	if cH == 0 {
		a9 = bN
		ba = b3
		bb = cG
		bc = bO
		bd = aN
		be = b5
		goto m
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < k9 {
		goto bh
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = la
	if la != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bh:
	lb = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < lb {
		goto bi
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = lc
	if lc != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	cI = m.Env.PyTuple_FromArray(m, b+128, int32(2))
	a = m.M
	if cI == 0 {
		goto aO
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ld {
		goto bj
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = le
	if le != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bj:
	lf = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < lf {
		goto bk
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = lg
	if lg != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bk:
	cJ = Fn10269(m, aN, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	if cJ == 0 {
		iJ = bN
		iK = b3
		iL = cI
		iM = aN
		goto H
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lh {
		goto bl
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = li
	if li != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bl:
	lj = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lj {
		goto bm
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lk
	if lk != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bm:
	ll = 0
	lm = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[195])))
	Cf = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[237])))
	Cg = m.Env.PyDict_SetItem(m, Ce, Cf, cJ)
	a = m.M
	if Cg < ll {
		zw = ll
		goto aM
	}
	ln = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ln {
		goto bn
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lo
	if lo != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bn:
	Ch = m.G1
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[232])))
	cK = Fn10268(m, Ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cK
	if cK == 0 {
		lp = 0
		bY = lp
		a2 = b
		bZ = lp
		er = 22
		es = 1
		goto v
	}
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[237])))
	cL = Fn10268(m, Ck)
	a = m.M
	if cL == 0 {
		t = 0
		u = 22
		goto d
	}
	Cl = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Cl
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cL
	cM = m.Env.PyTuple_FromArray(m, b+128, int32(2))
	a = m.M
	if cM != 0 {
		goto ez
	}
	lz = 0
	lA = cL
eA:
	zg = lz
	zh = 22
	zi = lA
	goto aP
eB:
	lB = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lB {
		goto bo
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lC
	if lC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bo:
	Cp = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[232])))
	an = Fn10268(m, Cq)
	a = m.M
	if an != 0 {
		goto eC
	}
	t = 0
	u = 23
	goto d
ez:
	lq = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lq {
		goto bp
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lr
	if lr != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bp:
	cN = Fn10269(m, cK, cM)
	a = m.M
	if cN == 0 {
		ls = 0
		S = 22
		T = ls
		U = cM
		V = ls
		goto k
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lt {
		goto bq
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lu
	if lu != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bq:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lw {
		goto br
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = lx
	if lx != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
br:
	ly = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[195])))
	Cn = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[238])))
	Co = m.Env.PyDict_SetItem(m, Cm, Cn, cN)
	a = m.M
	if 0 <= Co {
		goto eB
	}
	lz = lv
	lA = cN
	goto eA
eC:
	Cr = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[218])))
	b6 = Fn10268(m, Cs)
	a = m.M
	if b6 == 0 {
		zg = 0
		zh = 23
		zi = an
		goto aP
	}
	lD = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Ct
	Y7 = *(*int64)(unsafe.Add(a, uint32(lD)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y7
	cO = m.Env.PyTuple_FromArray(m, b+128, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cO
	lE = 23
	f7 = 0
	if cO == f7 {
		S = lE
		T = an
		U = b6
		V = f7
		goto k
	}
	bf = Fn10269(m, b6, cO)
	a = m.M
	if bf == 0 {
		S = lE
		T = an
		U = b6
		V = f7
		goto k
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lF {
		goto bs
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = lG
	if lG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bs:
	lH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lH {
		goto bt
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lI
	if lI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bt:
	Cu = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[218])))
	cP = Fn10268(m, Cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cP
	f8 = 0
	lJ = 23
	if cP == f8 {
		ft = f8
		fu = lJ
		fv = an
		fw = bf
		goto z
	}
	lK = m.G1
	Y8 = *(*int64)(unsafe.Add(a, uint32(lK)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y8
	Y9 = *(*int64)(unsafe.Add(a, uint32(lK)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y9
	cQ = m.Env.PyTuple_FromArray(m, b+128, int32(4))
	a = m.M
	if cQ == 0 {
		ft = f8
		fu = lJ
		fv = an
		fw = bf
		goto z
	}
	cR = Fn10269(m, cP, cQ)
	a = m.M
	if cR == 0 {
		lL = 0
		a9 = lL
		ba = 23
		bb = an
		bc = bf
		bd = cQ
		be = lL
		goto m
	}
	lM = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lM {
		goto bu
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lN
	if lN != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bu:
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lP {
		goto bv
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lQ
	if lQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	cS = m.Env.PyTuple_FromArray(m, b+128, int32(2))
	a = m.M
	if cS == 0 {
		bz = lO
		bA = 0
		bB = 23
		bC = an
		bD = bf
		bE = cR
		goto r
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lR {
		goto bw
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lS
	if lS != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bw:
	lT = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lT {
		goto bx
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lU
	if lU != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bx:
	cT = Fn10269(m, an, cS)
	a = m.M
	if cT == 0 {
		S = 23
		T = an
		U = cS
		V = 0
		goto k
	}
	lV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lV {
		goto by
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lW
	if lW != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
by:
	lX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lX {
		goto bz
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = lY
	if lY != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bz:
	lZ = 0
	l1 = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[195])))
	Cx = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[243])))
	Cy = m.Env.PyDict_SetItem(m, Cw, Cx, cT)
	a = m.M
	if !(lZ <= Cy) {
		A = 23
		B = lZ
		C = cT
		goto g
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < l2 {
		goto bA
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = l3
	if l3 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bA:
	l4 = 0
	eE = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[198])))
	l5 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[244])))
	CA = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[245])))
	CB = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[246])))
	z = Fn10270(m, l4, Cz, l5, l5, CA, CB)
	a = m.M
	if z == 0 {
		t = l4
		u = 26
		goto d
	}
	CC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	CD = m.G16
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[247])))
	l8 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[248])))
	if CC != CD {
		goto eD
	}
	CE = m.Env.PyDict_SetItem(m, z, l8, l7)
	a = m.M
	l9 = CE
eE:
	f9 = 0
	if f9 <= l9 {
		goto eF
	}
	A = 31
	B = f9
	C = z
	goto g
eD:
	CF = m.Env.PyObject_SetItem(m, z, l8, l7)
	a = m.M
	l9 = CF
	goto eE
eF:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		A = 33
		B = f9
		C = z
		goto g
	}
	ma = 0
	da = 33
	mb = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[249])))
	CH = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[250])))
	CI = m.Env.PyDict_SetItem(m, ah, CG, CH)
	a = m.M
	if CI < ma {
		S = da
		T = ma
		U = ah
		V = z
		goto k
	}
	mc = 0
	md = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[251])))
	CK = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[250])))
	CL = m.Env.PyDict_SetItem(m, ah, CJ, CK)
	a = m.M
	if CL < mc {
		S = da
		T = mc
		U = ah
		V = z
		goto k
	}
	me = 0
	mf = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[252])))
	CN = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[250])))
	CO = m.Env.PyDict_SetItem(m, ah, CM, CN)
	a = m.M
	if CO < me {
		S = da
		T = me
		U = ah
		V = z
		goto k
	}
	mg = 0
	mh = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[253])))
	CQ = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[254])))
	CR = m.Env.PyDict_SetItem(m, ah, CP, CQ)
	a = m.M
	if CR < mg {
		S = da
		T = mg
		U = ah
		V = z
		goto k
	}
	mi = 0
	db = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[255])))
	CT = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[245])))
	CU = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[195])))
	CV = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[256])))
	bg = Fn10271(m, db+921072, mi, CS, CT, CU, CV)
	a = m.M
	if bg == 0 {
		mj = 0
		a9 = mj
		ba = da
		bb = mj
		bc = mi
		bd = ah
		be = z
		goto m
	}
	CW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = ah
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dc + 1
	if dc == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dc
	if dc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
J:
	CX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	CY = m.G16
	CZ = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[257])))
	if CX != CY {
		goto eG
	}
	C0 = m.Env.PyDict_SetItem(m, z, mk, bg)
	a = m.M
	ml = C0
eH:
	mm = 0
	if mm <= ml {
		goto eI
	}
	fq = mm
	fr = 33
	fs = bg
	goto A
eG:
	C1 = m.Env.PyObject_SetItem(m, z, mk, bg)
	a = m.M
	ml = C1
	goto eH
eI:
	mn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mn {
		goto bB
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mo
	if mo != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bB:
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		A = 41
		B = 0
		C = z
		goto g
	}
	mp = 0
	ga = 41
	mq = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[258])))
	C3 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[215])))
	C4 = m.Env.PyDict_SetItem(m, aY, C2, C3)
	a = m.M
	if C4 < mp {
		fq = mp
		fr = ga
		fs = aY
		goto A
	}
	mr = 0
	ms = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[259])))
	C6 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[215])))
	C7 = m.Env.PyDict_SetItem(m, aY, C5, C6)
	a = m.M
	if C7 < mr {
		fq = mr
		fr = ga
		fs = aY
		goto A
	}
	gb = 0
	dd = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[260])))
	C9 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[245])))
	Da = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[195])))
	Db = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[261])))
	bh = Fn10271(m, dd+921088, gb, C8, C9, Da, Db)
	a = m.M
	if bh == gb {
		fq = gb
		fr = ga
		fs = aY
		goto A
	}
	Dc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+76)) = aY
	de = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < de {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = de + 1
	if de == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = de
	if de != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
K:
	Dd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	De = m.G16
	Df = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[262])))
	if Dd != De {
		goto eJ
	}
	Dg = m.Env.PyDict_SetItem(m, z, mt, bh)
	a = m.M
	mu = Dg
eK:
	mv = 0
	if mv <= mu {
		goto eL
	}
	S = 41
	T = mv
	U = bh
	V = z
	goto k
eJ:
	Dh = m.Env.PyObject_SetItem(m, z, mt, bh)
	a = m.M
	mu = Dh
	goto eK
eL:
	mw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mw {
		goto bC
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mx
	if mx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bC:
	my = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[198])))
	Dj = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[244])))
	Dk = m.G8
	b7 = Fn10272(m, Dk, Dj, Di, z)
	a = m.M
	if b7 == 0 {
		A = 26
		B = 0
		C = z
		goto g
	}
	Dl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	mz = 0
	mA = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[195])))
	Dn = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[244])))
	Do = m.Env.PyDict_SetItem(m, Dm, Dn, b7)
	a = m.M
	if !(mz <= Do) {
		S = 26
		T = mz
		U = b7
		V = z
		goto k
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mB {
		goto bD
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mC
	if mC != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bD:
	mD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mD {
		goto bE
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mE
	if mE != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bE:
	mF = 0
	gc = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[195])))
	Dq = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[263])))
	Dr = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[264])))
	Ds = m.Env.PyDict_SetItem(m, Dp, Dq, Dr)
	a = m.M
	if !(mF <= Ds) {
		t = mF
		u = 46
		goto d
	}
	mG = 0
	gd = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[195])))
	Du = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[265])))
	Dv = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[266])))
	Dw = m.Env.PyDict_SetItem(m, Dt, Du, Dv)
	a = m.M
	if !(mG <= Dw) {
		t = mG
		u = 47
		goto d
	}
	mH = 0
	ge = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[195])))
	Dy = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[267])))
	Dz = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[268])))
	DA = m.Env.PyDict_SetItem(m, Dx, Dy, Dz)
	a = m.M
	if !(mH <= DA) {
		t = mH
		u = 48
		goto d
	}
	gf = 0
	gg = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[195])))
	DC = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[269])))
	DD = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[270])))
	DE = m.Env.PyDict_SetItem(m, DB, DC, DD)
	a = m.M
	if !(gf <= DE) {
		t = gf
		u = 49
		goto d
	}
	DF = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[267])))
	ao = Fn10268(m, DG)
	a = m.M
	if ao == 0 {
		t = gf
		u = 50
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	DH = m.G27
	if gh != DH {
		goto eM
	}
	mI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if mI <= 1073741823 {
		goto eN
	}
	aa = ao
L:
	b8 = 50
	bP = 0
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[269])))
	ap = Fn10268(m, DV)
	a = m.M
	if ap == bP {
		zk = bP
		zl = b8
		zm = aa
		goto aN
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	DW = m.G27
	if gj != DW {
		goto eO
	}
	mL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if mL <= 1073741823 {
		goto eP
	}
	ai = ap
M:
	D9 = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[267])))
	aq = Fn10268(m, Ea)
	a = m.M
	if aq == 0 {
		iJ = bP
		iK = b8
		iL = ai
		iM = aa
		goto H
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	Eb = m.G27
	if gl != Eb {
		goto eQ
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if mO <= 1073741823 {
		goto eR
	}
	aO = aq
N:
	Eo = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[269])))
	ar = Fn10268(m, Ep)
	a = m.M
	if ar == 0 {
		goto I
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	Eq = m.G27
	if gn != Eq {
		goto eS
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gp {
		mS = gp
		goto eT
	}
	mR = gp + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mR
	mS = mR
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	b9 = ar
	gq = mS
eU:
	if 1073741823 < gq {
		goto bF
	}
	mT = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mT
	if mT != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bF:
	ED = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[267])))
	aP = Fn10268(m, EE)
	a = m.M
	if aP == 0 {
		goto I
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	EF = m.G27
	if gr != EF {
		goto eV
	}
	mU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mU {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = mU + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	goto a6
bG:
	if 1073741823 < gi {
		aa = eG
		goto L
	}
	mK = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = mK
	if mK != 0 {
		aa = eG
		goto L
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aa = eG
	goto L
eM:
	DI = m.G26
	if gh != DI {
		goto eX
	}
	DJ = m.G26
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)+44))
	DL = m.T0[DK].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	eF = DL
bH:
	if eF != 0 {
		goto eY
	}
	A = 50
	B = 0
	C = ao
	goto g
eN:
	mJ = mI + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = mJ
	gi = mJ
	eG = ao
	goto bG
eX:
	DM = m.G10
	if gh == DM {
		DN = m.G10
		DO = *(*int32)(unsafe.Add(a, uint32(DN)+44))
		DP = m.T0[DO].(func(*base.Module, int32) int32)(m, ao)
		a = m.M
		eF = DP
		goto bH
	}
	DQ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[200])))
	DS = m.Env.PyObject_Format(m, ao, DR)
	a = m.M
	eF = DS
	goto bH
eY:
	DT = *(*int32)(unsafe.Add(a, uint32(ao)))
	gi = DT
	eG = eF
	goto bG
bI:
	if 1073741823 < gk {
		ai = eI
		goto M
	}
	mN = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mN
	if mN != 0 {
		ai = eI
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ai = eI
	goto M
eO:
	DX = m.G26
	if gj != DX {
		goto eZ
	}
	DY = m.G26
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)+44))
	D0 = m.T0[DZ].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	eH = D0
bJ:
	if eH != 0 {
		goto e0
	}
	ea = bP
	eb = b8
	ec = 0
	ed = aa
	ee = ap
	goto t
eP:
	mM = mL + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mM
	gk = mM
	eI = ap
	goto bI
eZ:
	D1 = m.G10
	if gj == D1 {
		D2 = m.G10
		D3 = *(*int32)(unsafe.Add(a, uint32(D2)+44))
		D4 = m.T0[D3].(func(*base.Module, int32) int32)(m, ap)
		a = m.M
		eH = D4
		goto bJ
	}
	D5 = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[200])))
	D7 = m.Env.PyObject_Format(m, ap, D6)
	a = m.M
	eH = D7
	goto bJ
e0:
	D8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	gk = D8
	eI = eH
	goto bI
bK:
	if 1073741823 < gm {
		aO = eK
		goto N
	}
	mQ = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = mQ
	if mQ != 0 {
		aO = eK
		goto N
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aO = eK
	goto N
eQ:
	Ec = m.G26
	if gl != Ec {
		goto e1
	}
	Ed = m.G26
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+44))
	Ef = m.T0[Ee].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	eJ = Ef
bL:
	if eJ == 0 {
		ea = bP
		eb = b8
		ec = ai
		ed = aa
		ee = aq
		goto t
	}
	En = *(*int32)(unsafe.Add(a, uint32(aq)))
	gm = En
	eK = eJ
	goto bK
eR:
	mP = mO + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = mP
	gm = mP
	eK = aq
	goto bK
e1:
	Eg = m.G10
	if gl == Eg {
		Eh = m.G10
		Ei = *(*int32)(unsafe.Add(a, uint32(Eh)+44))
		Ej = m.T0[Ei].(func(*base.Module, int32) int32)(m, aq)
		a = m.M
		eJ = Ej
		goto bL
	}
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[200])))
	Em = m.Env.PyObject_Format(m, aq, El)
	a = m.M
	eJ = Em
	goto bL
eS:
	Er = m.G26
	if gn != Er {
		goto e2
	}
	Es = m.G26
	Et = *(*int32)(unsafe.Add(a, uint32(Es)+44))
	Eu = m.T0[Et].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	df = Eu
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = df
	if df == 0 {
		a9 = bP
		ba = b8
		bb = ai
		bc = aO
		bd = aa
		be = ar
		goto m
	}
	EC = *(*int32)(unsafe.Add(a, uint32(ar)))
	b9 = df
	gq = EC
	goto eU
e2:
	Ev = m.G10
	if gn == Ev {
		Ew = m.G10
		Ex = *(*int32)(unsafe.Add(a, uint32(Ew)+44))
		Ey = m.T0[Ex].(func(*base.Module, int32) int32)(m, ar)
		a = m.M
		df = Ey
		goto bM
	}
	Ez = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[200])))
	EB = m.Env.PyObject_Format(m, ar, EA)
	a = m.M
	df = EB
	goto bM
eV:
	EG = m.G26
	if gr != EG {
		goto e3
	}
	EH = m.G26
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+44))
	EJ = m.T0[EI].(func(*base.Module, int32) int32)(m, aP)
	a = m.M
	eL = EJ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eL
	if eL == 0 {
		a9 = bP
		ba = b8
		bb = ai
		bc = aO
		bd = aa
		be = aP
		goto m
	}
	goto a6
e3:
	EK = m.G10
	if gr == EK {
		EL = m.G10
		EM = *(*int32)(unsafe.Add(a, uint32(EL)+44))
		EN = m.T0[EM].(func(*base.Module, int32) int32)(m, aP)
		a = m.M
		eL = EN
		goto bN
	}
	EO = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[200])))
	EQ = m.Env.PyObject_Format(m, aP, EP)
	a = m.M
	eL = EQ
	goto bN
ew:
	ni = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ni {
		goto bO
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = nj
	if nj != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bO:
	dj = 0
	gu = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[195])))
	E2 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[271])))
	E3 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[272])))
	E4 = m.Env.PyDict_SetItem(m, E1, E2, E3)
	a = m.M
	if !(dj <= E4) {
		t = dj
		u = 51
		goto d
	}
	gv = 52
	E5 = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[267])))
	aQ = Fn10268(m, E6)
	a = m.M
	if aQ == 0 {
		t = dj
		u = gv
		goto d
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	E7 = m.G27
	if gw != E7 {
		goto e4
	}
	nk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nk {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nk + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
e6:
	nl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nl {
		goto bP
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nm
	if nm != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bP:
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[269])))
	as = Fn10268(m, Fk)
	a = m.M
	if as == 0 {
		t = dj
		u = gv
		goto d
	}
	gx = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Fl = m.G27
	if gx != Fl {
		goto e7
	}
	gy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gy {
		no = gy
		goto e8
	}
	nn = gy + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = nn
	no = nn
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	gz = no
	ca = as
e9:
	if 1073741823 < gz {
		goto bQ
	}
	np = gz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = np
	if np != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bQ:
	Fy = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[267])))
	at = Fn10268(m, Fz)
	a = m.M
	if at == 0 {
		t = dj
		u = gv
		goto d
	}
	gA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	FA = m.G27
	if gA != FA {
		goto fa
	}
	nq = *(*int32)(unsafe.Add(a, uint32(at)))
	if nq <= 1073741823 {
		goto fb
	}
	W = at
O:
	FN = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[269])))
	au = Fn10268(m, FO)
	a = m.M
	if au != 0 {
		goto fc
	}
	nt = 0
	el = nt
	em = b
	en = nt
	eo = 52
	ep = W
	eq = f
	goto aL
P:
	A = 52
	B = 0
	C = iH
	goto g
e4:
	E8 = m.G26
	if gw != E8 {
		goto fd
	}
	E9 = m.G26
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)+44))
	Fb = m.T0[Fa].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	eM = Fb
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	if eM == 0 {
		iH = aQ
		goto P
	}
	goto e6
fd:
	Fc = m.G10
	if gw == Fc {
		Fd = m.G10
		Fe = *(*int32)(unsafe.Add(a, uint32(Fd)+44))
		Ff = m.T0[Fe].(func(*base.Module, int32) int32)(m, aQ)
		a = m.M
		eM = Ff
		goto bR
	}
	Fg = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[200])))
	Fi = m.Env.PyObject_Format(m, aQ, Fh)
	a = m.M
	eM = Fi
	goto bR
e7:
	Fm = m.G26
	if gx != Fm {
		goto fe
	}
	Fn = m.G26
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)+44))
	Fp = m.T0[Fo].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	dk = Fp
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dk
	if dk == 0 {
		iH = as
		goto P
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(as)))
	gz = Fx
	ca = dk
	goto e9
fe:
	Fq = m.G10
	if gx == Fq {
		Fr = m.G10
		Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+44))
		Ft = m.T0[Fs].(func(*base.Module, int32) int32)(m, as)
		a = m.M
		dk = Ft
		goto bS
	}
	Fu = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[200])))
	Fw = m.Env.PyObject_Format(m, as, Fv)
	a = m.M
	dk = Fw
	goto bS
bT:
	if 1073741823 < gB {
		W = eO
		goto O
	}
	ns = gB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ns
	if ns != 0 {
		W = eO
		goto O
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	W = eO
	goto O
fa:
	FB = m.G26
	if gA != FB {
		goto ff
	}
	FC = m.G26
	FD = *(*int32)(unsafe.Add(a, uint32(FC)+44))
	FE = m.T0[FD].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	eN = FE
bU:
	if eN == 0 {
		iH = at
		goto P
	}
	FM = *(*int32)(unsafe.Add(a, uint32(at)))
	gB = FM
	eO = eN
	goto bT
fb:
	nr = nq + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = nr
	gB = nr
	eO = at
	goto bT
ff:
	FF = m.G10
	if gA == FF {
		FG = m.G10
		FH = *(*int32)(unsafe.Add(a, uint32(FG)+44))
		FI = m.T0[FH].(func(*base.Module, int32) int32)(m, at)
		a = m.M
		eN = FI
		goto bU
	}
	FJ = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[200])))
	FL = m.Env.PyObject_Format(m, at, FK)
	a = m.M
	eN = FL
	goto bU
fc:
	gC = *(*int32)(unsafe.Add(a, uint32(au)+4))
	FP = m.G27
	if gC != FP {
		goto fg
	}
	nu = *(*int32)(unsafe.Add(a, uint32(au)))
	if nu <= 1073741823 {
		goto fh
	}
	ab = au
Q:
	gE = 0
	nx = 52
	F2 = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[267])))
	av = Fn10268(m, F3)
	a = m.M
	if av == gE {
		ft = gE
		fu = nx
		fv = ab
		fw = W
		goto z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(av)+4))
	F4 = m.G27
	if gF != F4 {
		goto fi
	}
	ny = *(*int32)(unsafe.Add(a, uint32(av)))
	if ny <= 1073741823 {
		goto fj
	}
	aj = av
R:
	dl = 52
	dm = 0
	Gh = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[269])))
	aw = Fn10268(m, Gi)
	a = m.M
	if aw == dm {
		y4 = dm
		y5 = dl
		y6 = ab
		y7 = W
		y8 = aj
		goto bV
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Gj = m.G27
	if gH != Gj {
		goto fk
	}
	nB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if nB <= 1073741823 {
		goto fl
	}
	aR = aw
S:
	Gw = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[271])))
	ax = Fn10268(m, Gx)
	a = m.M
	if ax != 0 {
		goto fm
	}
	F = dm
	G = aR
	H = dl
	I = ab
	J = W
	D = aj
	K = 0
	goto h
bW:
	A = 52
	B = za
	C = zb
	goto g
bX:
	if 1073741823 < gD {
		ab = eQ
		goto Q
	}
	nw = gD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = nw
	if nw != 0 {
		ab = eQ
		goto Q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ab = eQ
	goto Q
fg:
	FQ = m.G26
	if gC != FQ {
		goto fn
	}
	FR = m.G26
	FS = *(*int32)(unsafe.Add(a, uint32(FR)+44))
	FT = m.T0[FS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	eP = FT
bY:
	if eP == 0 {
		za = W
		zb = au
		goto bW
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(au)))
	gD = F1
	eQ = eP
	goto bX
fh:
	nv = nu + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = nv
	gD = nv
	eQ = au
	goto bX
fn:
	FU = m.G10
	if gC == FU {
		FV = m.G10
		FW = *(*int32)(unsafe.Add(a, uint32(FV)+44))
		FX = m.T0[FW].(func(*base.Module, int32) int32)(m, au)
		a = m.M
		eP = FX
		goto bY
	}
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[200])))
	F0 = m.Env.PyObject_Format(m, au, FZ)
	a = m.M
	eP = F0
	goto bY
bZ:
	if 1073741823 < gG {
		aj = eS
		goto R
	}
	nA = gG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = nA
	if nA != 0 {
		aj = eS
		goto R
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	aj = eS
	goto R
fi:
	F5 = m.G26
	if gF != F5 {
		goto fo
	}
	F6 = m.G26
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)+44))
	F8 = m.T0[F7].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	eR = F8
b0:
	if eR != 0 {
		goto fp
	}
	bz = gE
	bA = 0
	bB = nx
	bC = ab
	bD = W
	bE = av
	goto r
fj:
	nz = ny + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = nz
	gG = nz
	eS = av
	goto bZ
fo:
	F9 = m.G10
	if gF == F9 {
		Ga = m.G10
		Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+44))
		Gc = m.T0[Gb].(func(*base.Module, int32) int32)(m, av)
		a = m.M
		eR = Gc
		goto b0
	}
	Gd = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[200])))
	Gf = m.Env.PyObject_Format(m, av, Ge)
	a = m.M
	eR = Gf
	goto b0
fp:
	Gg = *(*int32)(unsafe.Add(a, uint32(av)))
	gG = Gg
	eS = eR
	goto bZ
bV:
	y9 = 0
	F = y4
	G = y9
	H = y5
	I = y6
	J = y7
	D = y8
	K = y9
	goto h
b1:
	if 1073741823 < gI {
		aR = eU
		goto S
	}
	nD = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = nD
	if nD != 0 {
		aR = eU
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aR = eU
	goto S
fk:
	Gk = m.G26
	if gH != Gk {
		goto fq
	}
	Gl = m.G26
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)+44))
	Gn = m.T0[Gm].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	eT = Gn
b2:
	if eT != 0 {
		goto fr
	}
	F = dm
	G = 0
	H = dl
	I = ab
	J = W
	D = aj
	K = aw
	goto h
fl:
	nC = nB + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = nC
	eU = aw
	gI = nC
	goto b1
fq:
	Go = m.G10
	if gH == Go {
		Gp = m.G10
		Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+44))
		Gr = m.T0[Gq].(func(*base.Module, int32) int32)(m, aw)
		a = m.M
		eT = Gr
		goto b2
	}
	Gs = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[200])))
	Gu = m.Env.PyObject_Format(m, aw, Gt)
	a = m.M
	eT = Gu
	goto b2
fr:
	Gv = *(*int32)(unsafe.Add(a, uint32(aw)))
	eU = eT
	gI = Gv
	goto b1
fm:
	gJ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Gy = m.G27
	if gJ != Gy {
		goto fs
	}
	nE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if nE <= 1073741823 {
		goto ft
	}
	a4 = ax
T:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gL
	nH = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = GL
	GM = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = GM
	GN = *(*int32)(unsafe.Add(a, uint32(gL)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ca
	GO = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	GP = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	GQ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aj
	GR = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aR
	GS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	GT = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	nI = GS + (GR + (GQ + (GP + (GN + GO)))) + GT + 20
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	cb = 25
	cc = 31
	cd = 2
	ce = 7
	nK = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	nL = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	nM = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	nN = *(*int32)(unsafe.Add(a, uint32(W)+16))
	nO = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	nP = *(*int32)(unsafe.Add(a, uint32(gL)+16))
	nQ = nJ<<(uint(cb)%32)>>(uint(cc)%32) + int32(uint32(nJ)>>(uint(cd)%32))&ce | (nK<<(uint(cb)%32)>>(uint(cc)%32) + int32(uint32(nK)>>(uint(cd)%32))&ce | (nL<<(uint(cb)%32)>>(uint(cc)%32) + int32(uint32(nL)>>(uint(cd)%32))&ce | (nM<<(uint(cb)%32)>>(uint(cc)%32) + int32(uint32(nM)>>(uint(cd)%32))&ce | (nN<<(uint(cb)%32)>>(uint(cc)%32) + int32(uint32(nN)>>(uint(cd)%32))&ce | (nO<<(uint(cb)%32)>>(uint(cc)%32) + int32(uint32(nO)>>(uint(cd)%32))&ce | (nP<<(uint(cb)%32)>>(uint(cc)%32) + int32(uint32(nP)>>(uint(cd)%32))&ce))))))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nQ
	cW = Fn10273(m, b+128, 9, nI, nQ)
	a = m.M
	if cW != 0 {
		goto fu
	}
	F = a4
	G = aR
	H = dl
	I = ab
	J = W
	D = aj
	K = 0
	goto h
b3:
	if 1073741823 < gK {
		a4 = eW
		goto T
	}
	nG = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = nG
	if nG != 0 {
		a4 = eW
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	a4 = eW
	goto T
fs:
	Gz = m.G26
	if gJ != Gz {
		goto fv
	}
	GA = m.G26
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+44))
	GC = m.T0[GB].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	eV = GC
b4:
	if eV == 0 {
		F = dm
		G = aR
		H = dl
		I = ab
		J = W
		D = aj
		K = ax
		goto h
	}
	GK = *(*int32)(unsafe.Add(a, uint32(ax)))
	gK = GK
	eW = eV
	goto b3
ft:
	nF = nE + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = nF
	gK = nF
	eW = ax
	goto b3
fv:
	GD = m.G10
	if gJ == GD {
		GE = m.G10
		GF = *(*int32)(unsafe.Add(a, uint32(GE)+44))
		GG = m.T0[GF].(func(*base.Module, int32) int32)(m, ax)
		a = m.M
		eV = GG
		goto b4
	}
	GH = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[200])))
	GJ = m.Env.PyObject_Format(m, ax, GI)
	a = m.M
	eV = GJ
	goto b4
fu:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nR = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < nR {
		goto b5
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = nS
	if nS != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	nT = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nT {
		goto b6
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = nU
	if nU != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	nV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < nV {
		goto b7
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = nW
	if nW != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b7:
	nX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nX {
		goto b8
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nY
	if nY != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b8:
	nZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < nZ {
		goto b9
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = n0
	if n0 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
b9:
	n1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < n1 {
		goto ca
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = n2
	if n2 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ca:
	n3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < n3 {
		goto cb
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = n4
	if n4 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cb:
	n5 = 0
	n6 = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[195])))
	GV = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[275])))
	GW = m.Env.PyDict_SetItem(m, GU, GV, cW)
	a = m.M
	if GW < n5 {
		za = n5
		zb = cW
		goto bW
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < n7 {
		goto cc
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = n8
	if n8 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
cc:
	n9 = 0
	gN = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[195])))
	GY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[276])))
	GZ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[277])))
	G2 = m.Env.PyDict_SetItem(m, GX, GY, GZ)
	a = m.M
	if !(n9 <= G2) {
		t = n9
		u = 53
		goto d
	}
	gO = 0
	gP = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[195])))
	Ha = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[278])))
	Hb = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[279])))
	Hc = m.Env.PyDict_SetItem(m, G9, Ha, Hb)
	a = m.M
	if gO <= Hc {
		goto fw
	}
	oa = 54
fx:
	L = 0
	E = b
	N = gO
	O = oa
	P = 1
	goto i
fy:
	gR = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Hf = m.G27
	if gR != Hf {
		goto fz
	}
	ob = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ob <= 1073741823 {
		goto fA
	}
	X = ay
U:
	Hs = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[269])))
	az = Fn10268(m, Ht)
	a = m.M
	if az != 0 {
		goto fB
	}
	L = X
	E = b
	N = gO
	O = gQ
	P = 1
	goto i
fw:
	gQ = 55
	Hd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[276])))
	ay = Fn10268(m, He)
	a = m.M
	if ay != 0 {
		goto fy
	}
	oa = gQ
	goto fx
cd:
	if 1073741823 < gS {
		X = eY
		goto U
	}
	od = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = od
	if od != 0 {
		X = eY
		goto U
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	X = eY
	goto U
fz:
	Hg = m.G26
	if gR != Hg {
		goto fC
	}
	Hh = m.G26
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)+44))
	Hj = m.T0[Hi].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	eX = Hj
ce:
	if eX != 0 {
		goto fD
	}
	A = 55
	B = 0
	C = ay
	goto g
fA:
	oc = ob + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = oc
	eY = ay
	gS = oc
	goto cd
fC:
	Hk = m.G10
	if gR == Hk {
		Hl = m.G10
		Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+44))
		Hn = m.T0[Hm].(func(*base.Module, int32) int32)(m, ay)
		a = m.M
		eX = Hn
		goto ce
	}
	Ho = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[200])))
	Hq = m.Env.PyObject_Format(m, ay, Hp)
	a = m.M
	eX = Hq
	goto ce
fD:
	Hr = *(*int32)(unsafe.Add(a, uint32(ay)))
	eY = eX
	gS = Hr
	goto cd
fB:
	gT = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Hu = m.G27
	if gT != Hu {
		goto fE
	}
	oe = *(*int32)(unsafe.Add(a, uint32(az)))
	if oe <= 1073741823 {
		goto fF
	}
	ac = az
V:
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[278])))
	aA = Fn10268(m, HI)
	a = m.M
	if aA != 0 {
		goto fG
	}
	L = X
	E = b
	N = ac
	O = gQ
	P = 1
	goto i
cf:
	A = 56
	B = y2
	C = y3
	goto g
W:
	F = aT
	G = al
	H = cf
	I = Y
	J = Q
	D = ad
	K = 0
	goto h
cg:
	t = 0
	u = 60
	goto d
X:
	g = d
	h = b
	i = 0
	j = 63
	k = iG
	l = f
	n = e
	goto b
c:
	y1 = 0
	g = q
	h = b
	i = y1
	j = r
	k = y1
	l = f
	n = s
	goto b
ch:
	if 1073741823 < gU {
		ac = e0
		goto V
	}
	og = gU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = og
	if og != 0 {
		ac = e0
		goto V
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ac = e0
	goto V
fE:
	Hv = m.G26
	if gT != Hv {
		goto fH
	}
	Hw = m.G26
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)+44))
	Hy = m.T0[Hx].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	eZ = Hy
ci:
	if eZ != 0 {
		goto fI
	}
	q = X
	r = 55
	s = az
	goto c
fF:
	of = oe + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = of
	e0 = az
	gU = of
	goto ch
fH:
	Hz = m.G10
	if gT == Hz {
		HA = m.G10
		HB = *(*int32)(unsafe.Add(a, uint32(HA)+44))
		HC = m.T0[HB].(func(*base.Module, int32) int32)(m, az)
		a = m.M
		eZ = HC
		goto ci
	}
	HD = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[200])))
	HF = m.Env.PyObject_Format(m, az, HE)
	a = m.M
	eZ = HF
	goto ci
fI:
	HG = *(*int32)(unsafe.Add(a, uint32(az)))
	e0 = eZ
	gU = HG
	goto ch
fG:
	gV = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	HJ = m.G27
	if gV != HJ {
		goto fJ
	}
	oh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if oh <= 1073741823 {
		goto fK
	}
	ak = aA
Y:
	dn = 55
	e3 = 0
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[269])))
	aB = Fn10268(m, HX)
	a = m.M
	if aB != 0 {
		goto fL
	}
	ok = 0
	F = X
	G = ac
	H = dn
	I = ok
	J = e3
	D = ak
	K = ok
	goto h
cj:
	if 1073741823 < gW {
		ak = e2
		goto Y
	}
	oj = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oj
	if oj != 0 {
		ak = e2
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ak = e2
	goto Y
fJ:
	HK = m.G26
	if gV != HK {
		goto fM
	}
	HL = m.G26
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+44))
	HN = m.T0[HM].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	e1 = HN
ck:
	if e1 != 0 {
		goto fN
	}
	g = X
	h = b
	i = ac
	j = 55
	k = 0
	l = f
	n = aA
	goto b
fK:
	oi = oh + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oi
	gW = oi
	e2 = aA
	goto cj
fM:
	HO = m.G10
	if gV == HO {
		HP = m.G10
		HQ = *(*int32)(unsafe.Add(a, uint32(HP)+44))
		HR = m.T0[HQ].(func(*base.Module, int32) int32)(m, aA)
		a = m.M
		e1 = HR
		goto ck
	}
	HS = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[200])))
	HU = m.Env.PyObject_Format(m, aA, HT)
	a = m.M
	e1 = HU
	goto ck
fN:
	HV = *(*int32)(unsafe.Add(a, uint32(aA)))
	gW = HV
	e2 = e1
	goto cj
fL:
	gX = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	HY = m.G27
	if gX != HY {
		goto fO
	}
	ol = *(*int32)(unsafe.Add(a, uint32(aB)))
	if ol <= 1073741823 {
		goto fP
	}
	aS = aB
Z:
	Ib = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[278])))
	aC = Fn10268(m, Ic)
	a = m.M
	if aC != 0 {
		goto fQ
	}
	F = X
	G = ac
	H = dn
	I = aS
	J = e3
	D = ak
	K = 0
	goto h
cl:
	if 1073741823 < gY {
		aS = e5
		goto Z
	}
	on = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = on
	if on != 0 {
		aS = e5
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	aS = e5
	goto Z
fO:
	HZ = m.G26
	if gX != HZ {
		goto fR
	}
	H0 = m.G26
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+44))
	H2 = m.T0[H1].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	e4 = H2
cm:
	if e4 != 0 {
		goto fS
	}
	F = X
	G = ac
	H = dn
	I = 0
	J = e3
	D = ak
	K = aB
	goto h
fP:
	om = ol + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = om
	gY = om
	e5 = aB
	goto cl
fR:
	H3 = m.G10
	if gX == H3 {
		H4 = m.G10
		H5 = *(*int32)(unsafe.Add(a, uint32(H4)+44))
		H6 = m.T0[H5].(func(*base.Module, int32) int32)(m, aB)
		a = m.M
		e4 = H6
		goto cm
	}
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[200])))
	H9 = m.Env.PyObject_Format(m, aB, H8)
	a = m.M
	e4 = H9
	goto cm
fS:
	Ia = *(*int32)(unsafe.Add(a, uint32(aB)))
	gY = Ia
	e5 = e4
	goto cl
fQ:
	gZ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	Id = m.G27
	if gZ != Id {
		goto fT
	}
	oo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if oo <= 1073741823 {
		goto fU
	}
	a5 = aC
aa:
	or = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Iq
	Ir = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ir
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	Is = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	It = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	Iu = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	Iv = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	Iw = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	os = Iv + (Iu + (It + Is)) + Iw + 19
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	do = 25
	dp = 31
	dq = 2
	cX = 7
	ou = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	ov = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	ow = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ox = *(*int32)(unsafe.Add(a, uint32(X)+16))
	oy = ot<<(uint(do)%32)>>(uint(dp)%32) + int32(uint32(ot)>>(uint(dq)%32))&cX | (ou<<(uint(do)%32)>>(uint(dp)%32) + int32(uint32(ou)>>(uint(dq)%32))&cX | (ov<<(uint(do)%32)>>(uint(dp)%32) + int32(uint32(ov)>>(uint(dq)%32))&cX | (ow<<(uint(do)%32)>>(uint(dp)%32) + int32(uint32(ow)>>(uint(dq)%32))&cX | (ox<<(uint(do)%32)>>(uint(dp)%32) + int32(uint32(ox)>>(uint(dq)%32))&cX))))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oy
	cY = Fn10273(m, b+80, cX, os, oy)
	a = m.M
	if cY != 0 {
		goto fV
	}
	F = X
	G = ac
	H = dn
	I = aS
	J = a5
	D = ak
	K = 0
	goto h
cn:
	if 1073741823 < g0 {
		a5 = e7
		goto aa
	}
	oq = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oq
	if oq != 0 {
		a5 = e7
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	a5 = e7
	goto aa
fT:
	Ie = m.G26
	if gZ != Ie {
		goto fW
	}
	If = m.G26
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+44))
	Ih = m.T0[Ig].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	e6 = Ih
co:
	if e6 == 0 {
		F = X
		G = ac
		H = dn
		I = aS
		J = e3
		D = ak
		K = aC
		goto h
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(aC)))
	e7 = e6
	g0 = Ip
	goto cn
fU:
	op = oo + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = op
	e7 = aC
	g0 = op
	goto cn
fW:
	Ii = m.G10
	if gZ == Ii {
		Ij = m.G10
		Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+44))
		Il = m.T0[Ik].(func(*base.Module, int32) int32)(m, aC)
		a = m.M
		e6 = Il
		goto co
	}
	Im = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[200])))
	Io = m.Env.PyObject_Format(m, aC, In)
	a = m.M
	e6 = Io
	goto co
fV:
	oz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < oz {
		goto cp
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = oA
	if oA != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cp:
	oB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < oB {
		goto cq
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = oC
	if oC != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cq:
	oD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < oD {
		goto cr
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = oE
	if oE != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cr:
	oF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < oF {
		goto cs
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = oG
	if oG != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cs:
	oH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < oH {
		goto ct
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = oI
	if oI != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ct:
	oJ = 0
	oK = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[195])))
	Iy = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[281])))
	Iz = m.Env.PyDict_SetItem(m, Ix, Iy, cY)
	a = m.M
	if !(oJ <= Iz) {
		A = 55
		B = oJ
		C = cY
		goto g
	}
	oL = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < oL {
		goto cu
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = oM
	if oM != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
cu:
	IA = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[276])))
	aD = Fn10268(m, IB)
	a = m.M
	if aD == 0 {
		t = 0
		u = 56
		goto d
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	IC = m.G27
	if g1 != IC {
		goto fX
	}
	oN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if oN <= 1073741823 {
		goto fY
	}
	Q = aD
ab:
	IP = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[269])))
	aE = Fn10268(m, IQ)
	a = m.M
	if aE != 0 {
		goto fZ
	}
	oQ = 0
	el = oQ
	em = b
	en = oQ
	eo = 56
	ep = Q
	eq = f
	goto aL
cv:
	if 1073741823 < g2 {
		Q = e9
		goto ab
	}
	oP = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = oP
	if oP != 0 {
		Q = e9
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	Q = e9
	goto ab
fX:
	ID = m.G26
	if g1 != ID {
		goto f0
	}
	IE = m.G26
	IF = *(*int32)(unsafe.Add(a, uint32(IE)+44))
	IG = m.T0[IF].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	e8 = IG
cw:
	if e8 != 0 {
		goto f1
	}
	A = 56
	B = 0
	C = aD
	goto g
fY:
	oO = oN + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = oO
	g2 = oO
	e9 = aD
	goto cv
f0:
	IH = m.G10
	if g1 == IH {
		II = m.G10
		IJ = *(*int32)(unsafe.Add(a, uint32(II)+44))
		IK = m.T0[IJ].(func(*base.Module, int32) int32)(m, aD)
		a = m.M
		e8 = IK
		goto cw
	}
	IL = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[200])))
	IN = m.Env.PyObject_Format(m, aD, IM)
	a = m.M
	e8 = IN
	goto cw
f1:
	IO = *(*int32)(unsafe.Add(a, uint32(aD)))
	g2 = IO
	e9 = e8
	goto cv
fZ:
	g3 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	IR = m.G27
	if g3 != IR {
		goto f2
	}
	oR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if oR <= 1073741823 {
		goto f3
	}
	Y = aE
ac:
	g5 = 0
	oU = 56
	I4 = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[278])))
	aF = Fn10268(m, I5)
	a = m.M
	if aF == g5 {
		ft = g5
		fu = oU
		fv = Y
		fw = Q
		goto z
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	I6 = m.G27
	if g6 != I6 {
		goto f4
	}
	oV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if oV <= 1073741823 {
		goto f5
	}
	ad = aF
ad:
	cf = 56
	dr = 0
	Jj = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[269])))
	aG = Fn10268(m, Jk)
	a = m.M
	if aG == dr {
		y4 = dr
		y5 = cf
		y6 = Y
		y7 = Q
		y8 = ad
		goto bV
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Jl = m.G27
	if g8 != Jl {
		goto f6
	}
	oY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if oY <= 1073741823 {
		goto f7
	}
	al = aG
ae:
	Jy = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[278])))
	aH = Fn10268(m, Jz)
	a = m.M
	if aH != 0 {
		goto f8
	}
	F = dr
	G = al
	H = cf
	I = Y
	J = Q
	D = ad
	K = 0
	goto h
cx:
	if 1073741823 < g4 {
		Y = fb
		goto ac
	}
	oT = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = oT
	if oT != 0 {
		Y = fb
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	Y = fb
	goto ac
f2:
	IS = m.G26
	if g3 != IS {
		goto f9
	}
	IT = m.G26
	IU = *(*int32)(unsafe.Add(a, uint32(IT)+44))
	IV = m.T0[IU].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	fa = IV
cy:
	if fa == 0 {
		y2 = Q
		y3 = aE
		goto cf
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	g4 = I3
	fb = fa
	goto cx
f3:
	oS = oR + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = oS
	g4 = oS
	fb = aE
	goto cx
f9:
	IW = m.G10
	if g3 == IW {
		IX = m.G10
		IY = *(*int32)(unsafe.Add(a, uint32(IX)+44))
		IZ = m.T0[IY].(func(*base.Module, int32) int32)(m, aE)
		a = m.M
		fa = IZ
		goto cy
	}
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[200])))
	I2 = m.Env.PyObject_Format(m, aE, I1)
	a = m.M
	fa = I2
	goto cy
cz:
	if 1073741823 < g7 {
		ad = fd
		goto ad
	}
	oX = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = oX
	if oX != 0 {
		ad = fd
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ad = fd
	goto ad
f4:
	I7 = m.G26
	if g6 != I7 {
		goto ga
	}
	I8 = m.G26
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)+44))
	Ja = m.T0[I9].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	fc = Ja
cA:
	if fc != 0 {
		goto gb
	}
	bz = g5
	bA = 0
	bB = oU
	bC = Y
	bD = Q
	bE = aF
	goto r
f5:
	oW = oV + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = oW
	g7 = oW
	fd = aF
	goto cz
ga:
	Jb = m.G10
	if g6 == Jb {
		Jc = m.G10
		Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+44))
		Je = m.T0[Jd].(func(*base.Module, int32) int32)(m, aF)
		a = m.M
		fc = Je
		goto cA
	}
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[200])))
	Jh = m.Env.PyObject_Format(m, aF, Jg)
	a = m.M
	fc = Jh
	goto cA
gb:
	Ji = *(*int32)(unsafe.Add(a, uint32(aF)))
	g7 = Ji
	fd = fc
	goto cz
cB:
	if 1073741823 < g9 {
		al = ff
		goto ae
	}
	o0 = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = o0
	if o0 != 0 {
		al = ff
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	al = ff
	goto ae
f6:
	Jm = m.G26
	if g8 != Jm {
		goto gc
	}
	Jn = m.G26
	Jo = *(*int32)(unsafe.Add(a, uint32(Jn)+44))
	Jp = m.T0[Jo].(func(*base.Module, int32) int32)(m, aG)
	a = m.M
	fe = Jp
cC:
	if fe != 0 {
		goto gd
	}
	F = dr
	G = 0
	H = cf
	I = Y
	J = Q
	D = ad
	K = aG
	goto h
f7:
	oZ = oY + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = oZ
	ff = aG
	g9 = oZ
	goto cB
gc:
	Jq = m.G10
	if g8 == Jq {
		Jr = m.G10
		Js = *(*int32)(unsafe.Add(a, uint32(Jr)+44))
		Jt = m.T0[Js].(func(*base.Module, int32) int32)(m, aG)
		a = m.M
		fe = Jt
		goto cC
	}
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[200])))
	Jw = m.Env.PyObject_Format(m, aG, Jv)
	a = m.M
	fe = Jw
	goto cC
gd:
	Jx = *(*int32)(unsafe.Add(a, uint32(aG)))
	ff = fe
	g9 = Jx
	goto cB
f8:
	ha = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	JA = m.G27
	if ha != JA {
		goto ge
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if o1 <= 1073741823 {
		goto gf
	}
	aT = aH
af:
	JN = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[269])))
	aI = Fn10268(m, JO)
	a = m.M
	if aI == 0 {
		goto W
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	JP = m.G27
	if hc != JP {
		goto gg
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hd {
		o5 = hd
		goto gh
	}
	o4 = hd + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = o4
	o5 = o4
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	cg = aI
	he = o5
gi:
	if 1073741823 < he {
		goto cD
	}
	o6 = he + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = o6
	if o6 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cD:
	J2 = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[271])))
	aU = Fn10268(m, J3)
	a = m.M
	if aU == 0 {
		goto W
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	J4 = m.G27
	if hf != J4 {
		goto gj
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < o7 {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = o7 + 1
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
gl:
	o8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < o8 {
		goto cE
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = o9
	if o9 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cE:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hg
	pa = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Kg
	Kh = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Kh
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	Ki = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	Kj = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	Kk = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
	Kl = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	Km = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cg
	Kn = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	Ko = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	pb = Km + (Kl + (Kk + (Kj + Ki))) + Kn + Ko + 19
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(hg)+16))
	ch = 25
	ci = 31
	cj = 2
	ck = 7
	pd = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	pe = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	pf = *(*int32)(unsafe.Add(a, uint32(al)+16))
	pg = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	ph = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	pi = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	pj = pc<<(uint(ch)%32)>>(uint(ci)%32) + int32(uint32(pc)>>(uint(cj)%32))&ck | (pd<<(uint(ch)%32)>>(uint(ci)%32) + int32(uint32(pd)>>(uint(cj)%32))&ck | (pe<<(uint(ch)%32)>>(uint(ci)%32) + int32(uint32(pe)>>(uint(cj)%32))&ck | (pf<<(uint(ch)%32)>>(uint(ci)%32) + int32(uint32(pf)>>(uint(cj)%32))&ck | (pg<<(uint(ch)%32)>>(uint(ci)%32) + int32(uint32(pg)>>(uint(cj)%32))&ck | (ph<<(uint(ch)%32)>>(uint(ci)%32) + int32(uint32(ph)>>(uint(cj)%32))&ck | (pi<<(uint(ch)%32)>>(uint(ci)%32) + int32(uint32(pi)>>(uint(cj)%32))&ck))))))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pj
	cZ = Fn10273(m, b+128, 9, pb, pj)
	a = m.M
	if cZ == 0 {
		goto W
	}
	pk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pk {
		goto cF
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pl
	if pl != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cF:
	pm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pm {
		goto cG
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = pn
	if pn != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cG:
	po = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < po {
		goto cH
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pp
	if pp != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cH:
	pq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < pq {
		goto cI
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = pr
	if pr != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cI:
	ps = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ps {
		goto cJ
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = pt
	if pt != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cJ:
	pu = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < pu {
		goto cK
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = pv
	if pv != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
cK:
	pw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pw
	hh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	px = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < px {
		goto cL
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = py
	if py != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
cL:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pz
	pA = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[195])))
	Kq = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[282])))
	Kr = m.Env.PyDict_SetItem(m, Kp, Kq, cZ)
	a = m.M
	if Kr < pz {
		y2 = pw
		y3 = cZ
		goto cf
	}
	pB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < pB {
		goto cM
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = pC
	if pC != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
cM:
	hi = 0
	aZ = m.Env.PySet_New(m, hi)
	a = m.M
	if aZ == hi {
		goto cN
	}
	dt = m.Env.PyUnicode_FromOrdinal(m, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
	if dt == 0 {
		goto p
	}
	pD = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[206]))) = dt
	pE = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < pE {
		hk = dt
		goto cO
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = pF
	if pF != 0 {
		hk = dt
		goto cO
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
	Ks = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[206])))
	hk = Kt
cO:
	pG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pG
	Ku = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[283])))
	du = Fn10274(m, hk, Kv, 2)
	a = m.M
	if du == pG {
		goto p
	}
	pH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pH
	Kw = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	Ky = m.G26
	pI = b + 68
	Kz = Fn10275(m, Ky, pI, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Kz
	Fn10248(m, pH)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < pJ {
		goto cP
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = pK
	if pK != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cP:
	pL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if pL == 0 {
		goto p
	}
	KA = m.Env.PySet_Add(m, aZ, pL)
	a = m.M
	if KA != 0 {
		goto p
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pM = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < pM {
		goto cQ
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = pN
	if pN != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
cQ:
	pO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pO
	hm = pO
gm:
	KB = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(KB+710560+hm+4)))
	dv = m.Env.PyUnicode_FromOrdinal(m, KC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dv
	if dv == 0 {
		goto p
	}
	pP = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[206]))) = dv
	pQ = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < pQ {
		ho = dv
		goto cR
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = pR
	if pR != 0 {
		ho = dv
		goto cR
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
	KD = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[206])))
	ho = KE
cR:
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pS
	KF = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[283])))
	dw = Fn10274(m, ho, KG, 2)
	a = m.M
	if dw == pS {
		goto p
	}
	pT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pT
	KH = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = KI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
	KJ = m.G26
	KK = Fn10275(m, KJ, pI, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = KK
	Fn10248(m, pT)
	a = m.M
	pU = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pU {
		goto cS
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = pV
	if pV != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
cS:
	pW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if pW == 0 {
		goto p
	}
	KL = m.Env.PySet_Add(m, aZ, pW)
	a = m.M
	if KL != 0 {
		goto p
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pX = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < pX {
		goto cT
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = pY
	if pY != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	pZ = hm + 4
	if uint32(pZ) < 60 {
		hm = pZ
		goto gm
	}
	p0 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[206])))
	KM = m.G5
	*(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[206]))) = KM
	p1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < p2 {
		goto cU
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = p3
	if p3 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
cU:
	p4 = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[195])))
	KO = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[285])))
	KP = m.Env.PyDict_SetItem(m, KN, KO, aZ)
	a = m.M
	if 0 <= KP {
		goto gn
	}
	A = 59
	B = p1
	C = aZ
	goto g
cV:
	if 1073741823 < hb {
		aT = fh
		goto af
	}
	o3 = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = o3
	if o3 != 0 {
		aT = fh
		goto af
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aT = fh
	goto af
ge:
	JB = m.G26
	if ha != JB {
		goto gp
	}
	JC = m.G26
	JD = *(*int32)(unsafe.Add(a, uint32(JC)+44))
	JE = m.T0[JD].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	fg = JE
cW:
	if fg == 0 {
		F = dr
		G = al
		H = cf
		I = Y
		J = Q
		D = ad
		K = aH
		goto h
	}
	JM = *(*int32)(unsafe.Add(a, uint32(aH)))
	hb = JM
	fh = fg
	goto cV
gf:
	o2 = o1 + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = o2
	hb = o2
	fh = aH
	goto cV
gp:
	JF = m.G10
	if ha == JF {
		JG = m.G10
		JH = *(*int32)(unsafe.Add(a, uint32(JG)+44))
		JI = m.T0[JH].(func(*base.Module, int32) int32)(m, aH)
		a = m.M
		fg = JI
		goto cW
	}
	JJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[200])))
	JL = m.Env.PyObject_Format(m, aH, JK)
	a = m.M
	fg = JL
	goto cW
gg:
	JQ = m.G26
	if hc != JQ {
		goto gq
	}
	JR = m.G26
	JS = *(*int32)(unsafe.Add(a, uint32(JR)+44))
	JT = m.T0[JS].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	ds = JT
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ds
	if ds != 0 {
		goto gr
	}
	F = aT
	G = al
	H = cf
	I = Y
	J = Q
	D = ad
	K = aI
	goto h
gq:
	JU = m.G10
	if hc == JU {
		JV = m.G10
		JW = *(*int32)(unsafe.Add(a, uint32(JV)+44))
		JX = m.T0[JW].(func(*base.Module, int32) int32)(m, aI)
		a = m.M
		ds = JX
		goto cX
	}
	JY = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[200])))
	J0 = m.Env.PyObject_Format(m, aI, JZ)
	a = m.M
	ds = J0
	goto cX
gr:
	J1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	cg = ds
	he = J1
	goto gi
gj:
	J5 = m.G26
	if hf != J5 {
		goto gs
	}
	J6 = m.G26
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)+44))
	J8 = m.T0[J7].(func(*base.Module, int32) int32)(m, aU)
	a = m.M
	fi = J8
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fi
	if fi != 0 {
		goto gl
	}
	F = aT
	G = al
	H = cf
	I = Y
	J = Q
	D = ad
	K = aU
	goto h
gs:
	J9 = m.G10
	if hf == J9 {
		Ka = m.G10
		Kb = *(*int32)(unsafe.Add(a, uint32(Ka)+44))
		Kc = m.T0[Kb].(func(*base.Module, int32) int32)(m, aU)
		a = m.M
		fi = Kc
		goto cY
	}
	Kd = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[200])))
	Kf = m.Env.PyObject_Format(m, aU, Ke)
	a = m.M
	fi = Kf
	goto cY
gn:
	qa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qa {
		goto cZ
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qb
	if qb != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cZ:
	KR = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[209])))
	bQ = Fn10268(m, KS)
	a = m.M
	if bQ == 0 {
		goto cg
	}
	KT = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[286])))
	KU = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(KU)+72))
	if qd == 0 {
		goto gt
	}
	KV = m.T0[qd].(func(*base.Module, int32, int32) int32)(m, bQ, qc)
	a = m.M
	hs = KV
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hs
	if hs != 0 {
		goto gv
	}
	A = 60
	B = 0
	C = bQ
	goto g
cN:
	p5 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[206])))
	KQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[206]))) = KQ
	p6 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if p6 <= 1073741823 {
		goto gw
	}
	p7 = 0
	bF = hi
	bG = p7
	bH = 59
	bI = p7
	bJ = aZ
	goto q
p:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto cN
gw:
	p8 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = p8
	cl = 0
	p9 = 59
	if p8 == cl {
		iN = cl
		iO = cl
		iP = p9
		iQ = hr
		iR = cl
		iS = aZ
		goto aK
	}
	bF = cl
	bG = cl
	bH = p9
	bI = cl
	bJ = aZ
	goto q
gt:
	KW = m.Env.PyObject_GetAttr(m, bQ, qc)
	a = m.M
	hs = KW
	goto gu
gv:
	qe = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qe {
		goto c0
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qf
	if qf != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
c0:
	KX = m.G1
	KY = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[283])))
	KZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c0 = Fn10276(m, KY, KZ)
	a = m.M
	if c0 == 0 {
		goto cg
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qg = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < qg {
		goto c1
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = qh
	if qh != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
c1:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hu
	qi = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[195])))
	K1 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[287])))
	K2 = m.Env.PyDict_SetItem(m, K0, K1, c0)
	a = m.M
	if !(hu <= K2) {
		A = 60
		B = hu
		C = c0
		goto g
	}
	qj = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < qj {
		goto c2
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = qk
	if qk != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
c2:
	K3 = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[226])))
	c1 = Fn10268(m, K4)
	a = m.M
	if c1 == 0 {
		t = 0
		u = 63
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c1
	ql = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ql
	qm = 63
	hv = 0
	if ql == hv {
		A = qm
		B = hv
		C = c1
		goto g
	}
	qn = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qn {
		goto c3
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qo
	if qo != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
c3:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qp = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < qp {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = qp + 1
gx:
	d = Fn10277(m, cm)
	a = m.M
	if d == 0 {
		A = qm
		B = hv
		C = cm
		goto g
	}
	qq = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < qq {
		goto c4
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = qr
	if qr != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
c4:
	e = Fn10278(m, d)
	a = m.M
	if e == 0 {
		L = d
		E = b
		N = 0
		O = 63
		P = 1
		goto i
	}
	hw = 0
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[288])))
	K5 = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[245])))
	p = Fn10270(m, e, d, qt, qt, K5, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	if p == hw {
		iG = hw
		goto X
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d == hx {
		fj = hx
		goto gy
	}
	qu = 0
	K6 = m.G1
	K7 = m.Env.PyDict_SetItemString(m, p, K6+96764, hx)
	a = m.M
	if K7 < qu {
		iG = qu
		goto X
	}
	K8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fj = K8
gy:
	qv = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < qv {
		goto c5
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = qw
	if qw != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	K9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	La = m.G16
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[289])))
	qz = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[248])))
	if K9 != La {
		goto gz
	}
	Lb = m.Env.PyDict_SetItem(m, p, qz, qy)
	a = m.M
	qA = Lb
gA:
	hy = 0
	if hy <= qA {
		goto gB
	}
	g = d
	h = b
	i = 0
	j = 64
	k = hy
	l = f
	n = e
	goto b
gz:
	Lc = m.Env.PyObject_SetItem(m, p, qz, qy)
	a = m.M
	qA = Lc
	goto gA
gB:
	hz = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hz
	dx = 66
	if hz == 0 {
		g = d
		h = b
		i = 0
		j = dx
		k = hy
		l = f
		n = e
		goto b
	}
	qB = 0
	qC = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[290])))
	Le = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[238])))
	Lf = m.Env.PyDict_SetItem(m, hz, Ld, Le)
	a = m.M
	if !(qB <= Lf) {
		g = d
		h = b
		i = 0
		j = dx
		k = qB
		l = f
		n = e
		goto b
	}
	qD = m.G1
	qE = 0
	Lg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Lh = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[259])))
	Li = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[291])))
	Lj = m.Env.PyDict_SetItem(m, Lg, Lh, Li)
	a = m.M
	if !(qE <= Lj) {
		g = d
		h = b
		i = 0
		j = dx
		k = qE
		l = f
		n = e
		goto b
	}
	qF = 0
	dy = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[292])))
	Ll = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[245])))
	Lm = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[195])))
	Ln = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[293])))
	bi = Fn10271(m, dy+921104, qF, Lk, Ll, Lm, Ln)
	a = m.M
	if bi == 0 {
		g = d
		h = b
		i = 0
		j = dx
		k = qF
		l = f
		n = e
		goto b
	}
	Lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = hA
	qG = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < qG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = qG + 1
	hB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qH = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < qH {
		goto ag
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = qI
	if qI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Lp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Lq = m.G16
	Lr = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[257])))
	if Lp != Lq {
		goto gC
	}
	Ls = m.Env.PyDict_SetItem(m, p, qJ, bi)
	a = m.M
	qK = Ls
gD:
	qL = 0
	if qK < qL {
		g = d
		h = b
		i = bi
		j = dx
		k = qL
		l = f
		n = e
		goto b
	}
	qM = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qM {
		goto c6
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = qN
	if qN != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
c6:
	c2 = 82
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		q = d
		r = c2
		s = e
		goto c
	}
	qO = 0
	qP = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[294])))
	Lv = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[295])))
	Lw = m.Env.PyDict_SetItem(m, a0, Lu, Lv)
	a = m.M
	if Lw < qO {
		g = d
		h = b
		i = a0
		j = c2
		k = qO
		l = f
		n = e
		goto b
	}
	hC = 0
	qQ = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[259])))
	Ly = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[291])))
	Lz = m.Env.PyDict_SetItem(m, a0, Lx, Ly)
	a = m.M
	if Lz < hC {
		g = d
		h = b
		i = a0
		j = c2
		k = hC
		l = f
		n = e
		goto b
	}
	dz = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[296])))
	LB = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[245])))
	LC = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[195])))
	LD = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[297])))
	hD = Fn10271(m, dz+921120, 2, LA, LB, LC, LD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hD
	if hD == 0 {
		g = d
		h = b
		i = a0
		j = c2
		k = hC
		l = f
		n = e
		goto b
	}
	LE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hD)
	a = m.M
	LF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(LF)+76)) = a0
	dA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dA + 1
	if dA == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dA
	if dA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ah:
	LG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cn = Fn10279(m, LG)
	a = m.M
	if cn == 0 {
		q = d
		r = c2
		s = e
		goto c
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qR = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < qR {
		goto c7
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = qS
	if qS != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	LH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	LI = m.G16
	LJ = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[298])))
	if LH != LI {
		goto gE
	}
	LK = m.Env.PyDict_SetItem(m, p, qT, cn)
	a = m.M
	qU = LK
gF:
	qV = 0
	if qU < qV {
		g = d
		h = b
		i = cn
		j = c2
		k = qV
		l = f
		n = e
		goto b
	}
	qW = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < qW {
		goto c8
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = qX
	if qX != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
c8:
	fk = 86
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		q = d
		r = fk
		s = e
		goto c
	}
	qY = 0
	qZ = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[259])))
	LN = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[238])))
	LO = m.Env.PyDict_SetItem(m, bj, LM, LN)
	a = m.M
	if LO < qY {
		g = d
		h = b
		i = bj
		j = fk
		k = qY
		l = f
		n = e
		goto b
	}
	hF = 0
	dB = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[299])))
	LQ = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[245])))
	LR = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[195])))
	LS = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[300])))
	hG = Fn10271(m, dB+921136, hF, LP, LQ, LR, LS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hG
	if hG == hF {
		g = d
		h = b
		i = bj
		j = fk
		k = hF
		l = f
		n = e
		goto b
	}
	LT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hG)
	a = m.M
	LU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(LU)+76)) = bj
	dC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dC + 1
	if dC == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dC
	if dC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ai:
	LV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	LW = m.G16
	LX = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[301])))
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if LV != LW {
		goto gG
	}
	LY = m.Env.PyDict_SetItem(m, p, q0, q1)
	a = m.M
	q2 = LY
gH:
	q3 = 0
	if q3 <= q2 {
		goto gI
	}
	g = d
	h = b
	i = 0
	j = fk
	k = q3
	l = f
	n = e
	goto b
gC:
	Lt = m.Env.PyObject_SetItem(m, p, qJ, bi)
	a = m.M
	qK = Lt
	goto gD
gE:
	LL = m.Env.PyObject_SetItem(m, p, qT, cn)
	a = m.M
	qU = LL
	goto gF
gG:
	LZ = m.Env.PyObject_SetItem(m, p, q0, q1)
	a = m.M
	q2 = LZ
	goto gH
gI:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	q4 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < q4 {
		goto c9
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = q5
	if q5 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
c9:
	q6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q6
	hI = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hI
	c3 = 92
	if hI == 0 {
		g = d
		h = b
		i = 0
		j = c3
		k = q6
		l = f
		n = e
		goto b
	}
	hJ = 0
	L0 = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[302])))
	L4 = m.G17
	L6 = m.Env.PyDict_SetItem(m, hI, L3, L4)
	a = m.M
	if !(hJ <= L6) {
		g = d
		h = b
		i = 0
		j = c3
		k = hJ
		l = f
		n = e
		goto b
	}
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		g = d
		h = b
		i = 0
		j = c3
		k = hJ
		l = f
		n = e
		goto b
	}
	q7 = 0
	q8 = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[302])))
	Mb = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[303])))
	Mc = m.Env.PyDict_SetItem(m, aV, Ma, Mb)
	a = m.M
	if Mc < q7 {
		g = d
		h = b
		i = aV
		j = c3
		k = q7
		l = f
		n = e
		goto b
	}
	q9 = 0
	ra = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[259])))
	Me = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[304])))
	Mf = m.Env.PyDict_SetItem(m, aV, Md, Me)
	a = m.M
	if Mf < q9 {
		g = d
		h = b
		i = aV
		j = c3
		k = q9
		l = f
		n = e
		goto b
	}
	hK = 0
	dD = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[305])))
	Mh = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[245])))
	Mi = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[195])))
	Mj = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[306])))
	a6 = Fn10271(m, dD+921152, hK, Mg, Mh, Mi, Mj)
	a = m.M
	if a6 == hK {
		g = d
		h = b
		i = aV
		j = c3
		k = hK
		l = f
		n = e
		goto b
	}
	Mk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(a6)+68)) = hL
	rb = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < rb {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = rb + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = aV
	rc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < rc {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = rc + 1
gK:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rd = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < rd {
		goto da
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = re
	if re != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	rf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < rf {
		goto db
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = rg
	if rg != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
db:
	Ml = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Mm = m.G16
	Mn = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[307])))
	if Ml != Mm {
		goto gL
	}
	Mo = m.Env.PyDict_SetItem(m, p, rh, a6)
	a = m.M
	ri = Mo
gM:
	rj = 0
	if rj <= ri {
		goto gN
	}
	ae = 92
	af = rj
	ag = a6
l:
	y0 = 0
	F = d
	G = y0
	H = ae
	I = af
	J = y0
	D = ag
	K = e
	goto h
gL:
	Mp = m.Env.PyObject_SetItem(m, p, rh, a6)
	a = m.M
	ri = Mp
	goto gM
gN:
	rk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < rk {
		goto dc
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = rl
	if rl != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dc:
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		q = d
		r = 105
		s = e
		goto c
	}
	rm = 0
	rn = 105
	ro = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[259])))
	Mr = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[304])))
	Ms = m.Env.PyDict_SetItem(m, bk, Mq, Mr)
	a = m.M
	if Ms < rm {
		ae = rn
		af = rm
		ag = bk
		goto l
	}
	hN = 0
	dE = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[308])))
	Mu = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[245])))
	Mv = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[195])))
	Mw = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[309])))
	bl = Fn10271(m, dE+921168, hN, Mt, Mu, Mv, Mw)
	a = m.M
	if bl == hN {
		ae = rn
		af = hN
		ag = bk
		goto l
	}
	Mx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+76)) = bk
	dF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dF + 1
	if dF == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aj:
	My = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Mz = m.G16
	MA = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(MA)+uint32(_consts[310])))
	if My != Mz {
		goto gO
	}
	MB = m.Env.PyDict_SetItem(m, p, rp, bl)
	a = m.M
	rq = MB
gP:
	rr = 0
	if rr <= rq {
		goto gQ
	}
	g = d
	h = b
	i = bl
	j = 105
	k = rr
	l = f
	n = e
	goto b
gO:
	MC = m.Env.PyObject_SetItem(m, p, rp, bl)
	a = m.M
	rq = MC
	goto gP
gQ:
	rs = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < rs {
		goto dd
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = rt
	if rt != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
dd:
	hO = 119
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		q = d
		r = hO
		s = e
		goto c
	}
	ru = 0
	rv = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[259])))
	ME = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[304])))
	MF = m.Env.PyDict_SetItem(m, bm, MD, ME)
	a = m.M
	if MF < ru {
		g = d
		h = b
		i = bm
		j = hO
		k = ru
		l = f
		n = e
		goto b
	}
	hP = 0
	dG = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[311])))
	MH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[245])))
	MI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[195])))
	MJ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[312])))
	bn = Fn10271(m, dG+921184, hP, MG, MH, MI, MJ)
	a = m.M
	if bn == hP {
		g = d
		h = b
		i = bm
		j = hO
		k = hP
		l = f
		n = e
		goto b
	}
	MK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+76)) = bm
	dH = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dH {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dH + 1
	if dH == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dH
	if dH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ak:
	ML = *(*int32)(unsafe.Add(a, uint32(p)+4))
	MM = m.G16
	MN = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[313])))
	if ML != MM {
		goto gR
	}
	MO = m.Env.PyDict_SetItem(m, p, rw, bn)
	a = m.M
	rx = MO
gS:
	ry = 0
	if ry <= rx {
		goto gT
	}
	ae = 119
	af = ry
	ag = bn
	goto l
gR:
	MP = m.Env.PyObject_SetItem(m, p, rw, bn)
	a = m.M
	rx = MP
	goto gS
gT:
	rz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < rz {
		goto de
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = rA
	if rA != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
de:
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		q = d
		r = 131
		s = e
		goto c
	}
	hQ = 0
	dI = 131
	MQ = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[253])))
	MS = m.G5
	MT = m.Env.PyDict_SetItem(m, aJ, MR, MS)
	a = m.M
	if MT < hQ {
		ae = dI
		af = hQ
		ag = aJ
		goto l
	}
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		ae = dI
		af = hQ
		ag = aJ
		goto l
	}
	rB = 0
	rC = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[253])))
	MV = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[314])))
	MW = m.Env.PyDict_SetItem(m, aW, MU, MV)
	a = m.M
	if !(rB <= MW) {
		F = d
		G = aW
		H = dI
		I = rB
		J = 0
		D = aJ
		K = e
		goto h
	}
	rD = 0
	rE = m.G1
	MX = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[259])))
	MY = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[237])))
	MZ = m.Env.PyDict_SetItem(m, aW, MX, MY)
	a = m.M
	if !(rD <= MZ) {
		F = d
		G = aW
		H = dI
		I = rD
		J = 0
		D = aJ
		K = e
		goto h
	}
	rF = 0
	dJ = m.G1
	M0 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[315])))
	M1 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[245])))
	M2 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[195])))
	M3 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[316])))
	hR = Fn10271(m, dJ+921200, rF, M0, M1, M2, M3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hR
	if hR == 0 {
		F = d
		G = aW
		H = dI
		I = rF
		J = 0
		D = aJ
		K = e
		goto h
	}
	M4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hR)
	a = m.M
	rG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(rG)+68)) = aJ
	rH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < rH {
		rI = rG
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = rH + 1
	M5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rI = M5
gU:
	*(*int32)(unsafe.Add(a, uint32(rI)+76)) = aW
	rJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rJ {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = rJ + 1
gV:
	rK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < rK {
		goto df
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = rL
	if rL != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
df:
	rM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rM {
		goto dg
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = rN
	if rN != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
dg:
	M6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	M7 = m.G16
	M8 = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[317])))
	rP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if M6 != M7 {
		goto gW
	}
	M9 = m.Env.PyDict_SetItem(m, p, rO, rP)
	a = m.M
	rQ = M9
gX:
	rR = 0
	if rR <= rQ {
		goto gY
	}
	g = d
	h = b
	i = 0
	j = 131
	k = rR
	l = f
	n = e
	goto b
gW:
	Na = m.Env.PyObject_SetItem(m, p, rO, rP)
	a = m.M
	rQ = Na
	goto gX
gY:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rS = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < rS {
		goto dh
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = rT
	if rT != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
dh:
	rU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rU
	hT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hT
	fl = 153
	if hT == 0 {
		g = d
		h = b
		i = 0
		j = fl
		k = rU
		l = f
		n = e
		goto b
	}
	rV = 0
	rW = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[259])))
	Nc = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[304])))
	Nd = m.Env.PyDict_SetItem(m, hT, Nb, Nc)
	a = m.M
	if !(rV <= Nd) {
		g = d
		h = b
		i = 0
		j = fl
		k = rV
		l = f
		n = e
		goto b
	}
	rX = 0
	dK = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[318])))
	Nf = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[245])))
	Ng = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[195])))
	Nh = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[319])))
	bo = Fn10271(m, dK+921216, rX, Ne, Nf, Ng, Nh)
	a = m.M
	if bo == 0 {
		g = d
		h = b
		i = 0
		j = fl
		k = rX
		l = f
		n = e
		goto b
	}
	Ni = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = hU
	rY = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < rY {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = rY + 1
	hV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rZ = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < rZ {
		goto al
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = r0
	if r0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Nj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Nk = m.G16
	Nl = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[320])))
	if Nj != Nk {
		goto gZ
	}
	Nm = m.Env.PyDict_SetItem(m, p, r1, bo)
	a = m.M
	r2 = Nm
g0:
	r3 = 0
	if r2 < r3 {
		g = d
		h = b
		i = bo
		j = fl
		k = r3
		l = f
		n = e
		goto b
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < r4 {
		goto di
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = r5
	if r5 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
di:
	c4 = 164
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		q = d
		r = c4
		s = e
		goto c
	}
	hW = 0
	No = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[253])))
	Nq = m.G5
	Nr = m.Env.PyDict_SetItem(m, aK, Np, Nq)
	a = m.M
	if Nr < hW {
		g = d
		h = b
		i = aK
		j = c4
		k = hW
		l = f
		n = e
		goto b
	}
	hX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hX
	if hX == 0 {
		g = d
		h = b
		i = aK
		j = c4
		k = hW
		l = f
		n = e
		goto b
	}
	r6 = 0
	r7 = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[253])))
	Nt = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[314])))
	Nu = m.Env.PyDict_SetItem(m, hX, Ns, Nt)
	a = m.M
	if Nu < r6 {
		g = d
		h = b
		i = aK
		j = c4
		k = r6
		l = f
		n = e
		goto b
	}
	r8 = m.G1
	r9 = 0
	Nv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Nw = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[259])))
	Nx = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[243])))
	Ny = m.Env.PyDict_SetItem(m, Nv, Nw, Nx)
	a = m.M
	if Ny < r9 {
		g = d
		h = b
		i = aK
		j = c4
		k = r9
		l = f
		n = e
		goto b
	}
	hY = 0
	dL = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[321])))
	NA = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[245])))
	NB = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[195])))
	NC = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[322])))
	a7 = Fn10271(m, dL+921232, hY, Nz, NA, NB, NC)
	a = m.M
	if a7 == hY {
		g = d
		h = b
		i = aK
		j = c4
		k = hY
		l = f
		n = e
		goto b
	}
	ND = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+68)) = aK
	sa = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < sa {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = sa + 1
g1:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = hZ
	sb = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < sb {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = sb + 1
g2:
	sc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < sc {
		goto dj
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = sd
	if sd != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
dj:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	se = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < se {
		goto dk
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = sf
	if sf != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	NE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	NF = m.G16
	NG = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[323])))
	if NE != NF {
		goto g3
	}
	NH = m.Env.PyDict_SetItem(m, p, sg, a7)
	a = m.M
	sh = NH
g4:
	si = 0
	if si <= sh {
		goto g5
	}
	ae = 164
	af = si
	ag = a7
	goto l
gZ:
	Nn = m.Env.PyObject_SetItem(m, p, r1, bo)
	a = m.M
	r2 = Nn
	goto g0
g3:
	NI = m.Env.PyObject_SetItem(m, p, sg, a7)
	a = m.M
	sh = NI
	goto g4
g5:
	sj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < sj {
		goto dl
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = sk
	if sk != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dl:
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		q = d
		r = 188
		s = e
		goto c
	}
	sl = 0
	sm = 188
	sn = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[259])))
	NK = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[250])))
	NL = m.Env.PyDict_SetItem(m, bp, NJ, NK)
	a = m.M
	if NL < sl {
		ae = sm
		af = sl
		ag = bp
		goto l
	}
	h1 = 0
	dM = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[324])))
	NN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[245])))
	NO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[195])))
	NP = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[325])))
	h2 = Fn10271(m, dM+921248, h1, NM, NN, NO, NP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h2
	if h2 == h1 {
		ae = sm
		af = h1
		ag = bp
		goto l
	}
	NQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h2)
	a = m.M
	NR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(NR)+76)) = bp
	dN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dN + 1
	if dN == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dN
	if dN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
am:
	NS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	NT = m.G16
	NU = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(NU)+uint32(_consts[326])))
	sp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if NS != NT {
		goto g6
	}
	NV = m.Env.PyDict_SetItem(m, p, so, sp)
	a = m.M
	sq = NV
g7:
	sr = 0
	if sr <= sq {
		goto g8
	}
	g = d
	h = b
	i = 0
	j = 188
	k = sr
	l = f
	n = e
	goto b
g6:
	NW = m.Env.PyObject_SetItem(m, p, so, sp)
	a = m.M
	sq = NW
	goto g7
g8:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ss = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < ss {
		goto dm
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = st
	if st != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
dm:
	su = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = su
	h4 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h4
	h5 = 191
	if h4 == 0 {
		g = d
		h = b
		i = 0
		j = h5
		k = su
		l = f
		n = e
		goto b
	}
	h6 = 0
	sv = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[259])))
	NY = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[327])))
	NZ = m.Env.PyDict_SetItem(m, h4, NX, NY)
	a = m.M
	if !(h6 <= NZ) {
		g = d
		h = b
		i = 0
		j = h5
		k = h6
		l = f
		n = e
		goto b
	}
	dO = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[328])))
	N1 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[245])))
	N2 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[195])))
	N3 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[329])))
	bR = Fn10271(m, dO+921264, 2, N0, N1, N2, N3)
	a = m.M
	if bR == 0 {
		g = d
		h = b
		i = 0
		j = h5
		k = h6
		l = f
		n = e
		goto b
	}
	N4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = h7
	sw = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < sw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = sw + 1
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	sx = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < sx {
		goto an
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = sy
	if sy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
an:
	sz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sz
	sA = Fn10279(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sA
	if sA == 0 {
		ae = 191
		af = sz
		ag = bR
		goto l
	}
	sB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < sB {
		goto dn
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = sC
	if sC != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dn:
	N5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	N6 = m.G16
	N7 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[330])))
	sE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N5 != N6 {
		goto g9
	}
	N8 = m.Env.PyDict_SetItem(m, p, sD, sE)
	a = m.M
	sF = N8
ha:
	sG = 0
	if sG <= sF {
		goto hb
	}
	g = d
	h = b
	i = 0
	j = 191
	k = sG
	l = f
	n = e
	goto b
g9:
	N9 = m.Env.PyObject_SetItem(m, p, sD, sE)
	a = m.M
	sF = N9
	goto ha
hb:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	sH = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < sH {
		goto do
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = sI
	if sI != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
do:
	sJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sJ
	ia = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ia
	ib = 195
	if ia == 0 {
		g = d
		h = b
		i = 0
		j = ib
		k = sJ
		l = f
		n = e
		goto b
	}
	sK = 0
	sL = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[259])))
	Ob = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[304])))
	Oc = m.Env.PyDict_SetItem(m, ia, Oa, Ob)
	a = m.M
	if !(sK <= Oc) {
		g = d
		h = b
		i = 0
		j = ib
		k = sK
		l = f
		n = e
		goto b
	}
	sM = 0
	dP = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[331])))
	Oe = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[245])))
	Of = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[195])))
	Og = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[332])))
	bq = Fn10271(m, dP+921280, sM, Od, Oe, Of, Og)
	a = m.M
	if bq == 0 {
		g = d
		h = b
		i = 0
		j = ib
		k = sM
		l = f
		n = e
		goto b
	}
	Oh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = ic
	sN = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < sN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = sN + 1
	id = *(*int32)(unsafe.Add(a, uint32(b)+116))
	sO = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < sO {
		goto ao
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = sP
	if sP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Oi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Oj = m.G16
	Ok = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[333])))
	if Oi != Oj {
		goto hc
	}
	Ol = m.Env.PyDict_SetItem(m, p, sQ, bq)
	a = m.M
	sR = Ol
hd:
	sS = 0
	if sS <= sR {
		goto he
	}
	ae = 195
	af = sS
	ag = bq
	goto l
hc:
	Om = m.Env.PyObject_SetItem(m, p, sQ, bq)
	a = m.M
	sR = Om
	goto hd
he:
	sT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < sT {
		goto dp
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = sU
	if sU != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dp:
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		q = d
		r = 198
		s = e
		goto c
	}
	sV = 0
	sW = 198
	sX = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[259])))
	Oo = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[334])))
	Op = m.Env.PyDict_SetItem(m, br, On, Oo)
	a = m.M
	if Op < sV {
		ae = sW
		af = sV
		ag = br
		goto l
	}
	ie = 0
	dQ = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[335])))
	Or = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[245])))
	Os = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[195])))
	Ot = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[336])))
	ig = Fn10271(m, dQ+921296, ie, Oq, Or, Os, Ot)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ig
	if ig == ie {
		ae = sW
		af = ie
		ag = br
		goto l
	}
	Ou = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ig)
	a = m.M
	Ov = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(Ov)+76)) = br
	dR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dR + 1
	if dR == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dR
	if dR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Ow = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Ox = m.G16
	Oy = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[337])))
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Ow != Ox {
		goto hf
	}
	Oz = m.Env.PyDict_SetItem(m, aL, sY, sZ)
	a = m.M
	s0 = Oz
hg:
	s1 = 0
	if s1 <= s0 {
		goto hh
	}
	g = d
	h = b
	i = 0
	j = 198
	k = s1
	l = f
	n = e
	goto b
hf:
	OA = m.Env.PyObject_SetItem(m, aL, sY, sZ)
	a = m.M
	s0 = OA
	goto hg
hh:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+116))
	s2 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < s2 {
		goto dq
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = s3
	if s3 != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
dq:
	s4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s4
	ii = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ii
	fm = 201
	if ii == 0 {
		g = d
		h = b
		i = 0
		j = fm
		k = s4
		l = f
		n = e
		goto b
	}
	s5 = 0
	s6 = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[338])))
	OC = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[215])))
	OD = m.Env.PyDict_SetItem(m, ii, OB, OC)
	a = m.M
	if !(s5 <= OD) {
		g = d
		h = b
		i = 0
		j = fm
		k = s5
		l = f
		n = e
		goto b
	}
	s7 = m.G1
	s8 = 0
	OE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	OF = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[259])))
	OG = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[303])))
	OH = m.Env.PyDict_SetItem(m, OE, OF, OG)
	a = m.M
	if !(s8 <= OH) {
		g = d
		h = b
		i = 0
		j = fm
		k = s8
		l = f
		n = e
		goto b
	}
	s9 = 0
	dS = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[339])))
	OJ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[245])))
	OK = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[195])))
	OL = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[340])))
	bs = Fn10271(m, dS+921312, s9, OI, OJ, OK, OL)
	a = m.M
	if bs == 0 {
		g = d
		h = b
		i = 0
		j = fm
		k = s9
		l = f
		n = e
		goto b
	}
	OM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = ij
	ta = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < ta {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = ta + 1
	ik = *(*int32)(unsafe.Add(a, uint32(b)+116))
	tb = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < tb {
		goto aq
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = tc
	if tc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ON = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	OO = m.G16
	OP = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[341])))
	if ON != OO {
		goto hi
	}
	OQ = m.Env.PyDict_SetItem(m, aL, td, bs)
	a = m.M
	te = OQ
hj:
	tf = 0
	if tf <= te {
		goto hk
	}
	ae = 201
	af = tf
	ag = bs
	goto l
hi:
	OR = m.Env.PyObject_SetItem(m, aL, td, bs)
	a = m.M
	te = OR
	goto hj
hk:
	tg = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < tg {
		goto dr
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = th
	if th != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
dr:
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		q = d
		r = 204
		s = e
		goto c
	}
	ti = 0
	tj = 204
	tk = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[259])))
	OT = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[342])))
	OU = m.Env.PyDict_SetItem(m, bt, OS, OT)
	a = m.M
	if OU < ti {
		ae = tj
		af = ti
		ag = bt
		goto l
	}
	il = 0
	dT = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[343])))
	OW = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[245])))
	OX = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[195])))
	OY = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[344])))
	im = Fn10271(m, dT+921328, il, OV, OW, OX, OY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = im
	if im == il {
		ae = tj
		af = il
		ag = bt
		goto l
	}
	OZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, im)
	a = m.M
	O0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(O0)+76)) = bt
	dU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dU + 1
	if dU == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dU
	if dU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ar:
	O1 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	O2 = m.G16
	O3 = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[345])))
	tm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if O1 != O2 {
		goto hl
	}
	O4 = m.Env.PyDict_SetItem(m, aL, tl, tm)
	a = m.M
	tn = O4
hm:
	to = 0
	if to <= tn {
		goto hn
	}
	g = d
	h = b
	i = 0
	j = 204
	k = to
	l = f
	n = e
	goto b
hl:
	O5 = m.Env.PyObject_SetItem(m, aL, tl, tm)
	a = m.M
	tn = O5
	goto hm
hn:
	in = *(*int32)(unsafe.Add(a, uint32(b)+116))
	tp = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < tp {
		goto ds
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = tq
	if tq != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
ds:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = io
	O6 = m.G1
	O7 = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[288])))
	ip = Fn10272(m, e, O7, d, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ip
	if ip == io {
		iG = io
		goto X
	}
	O8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ip)
	a = m.M
	tr = 0
	ts = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[195])))
	Pa = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[288])))
	Pb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Pc = m.Env.PyDict_SetItem(m, O9, Pa, Pb)
	a = m.M
	if !(tr <= Pc) {
		g = d
		h = b
		i = tr
		j = 63
		k = 0
		l = f
		n = e
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	tt = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < tt {
		goto dt
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = tu
	if tu != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	tv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < tv {
		goto du
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = tw
	if tw != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	tx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < tx {
		goto dv
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ty
	if ty != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dv:
	tz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < tz {
		goto dw
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = tA
	if tA != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
dw:
	tB = 208
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		fp = tB
		goto B
	}
	tC = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[290])))
	Pe = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[346])))
	Pf = m.Env.PyDict_SetItem(m, bu, Pd, Pe)
	a = m.M
	if Pf < 0 {
		goto as
	}
	tD = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[259])))
	Ph = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[244])))
	Pi = m.Env.PyDict_SetItem(m, bu, Pg, Ph)
	a = m.M
	if Pi < 0 {
		goto as
	}
	dV = m.G1
	tE = 0
	Pj = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[347])))
	Pk = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[245])))
	Pl = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[195])))
	Pm = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[348])))
	bS = Fn10271(m, dV+921344, tE, Pj, Pk, Pl, Pm)
	a = m.M
	if bS == tE {
		goto as
	}
	Pn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+76)) = bu
	dW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dW + 1
	if dW == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dW
	if dW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
at:
	tF = 0
	tG = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[195])))
	Pp = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[347])))
	Pq = m.Env.PyDict_SetItem(m, Po, Pp, bS)
	a = m.M
	if tF <= Pq {
		goto ho
	}
	A = 208
	B = tF
	C = bS
	goto g
B:
	t = 0
	u = fp
	goto d
as:
	t = bu
	u = tB
	goto d
ho:
	tH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tH {
		goto dx
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tI
	if tI != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dx:
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		t = 0
		u = 222
		goto d
	}
	tJ = 0
	ir = 222
	tK = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[290])))
	Ps = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[304])))
	Pt = m.Env.PyDict_SetItem(m, a1, Pr, Ps)
	a = m.M
	if Pt < tJ {
		w = tJ
		x = ir
		y = a1
		goto f
	}
	tL = 0
	tM = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[259])))
	Pv = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[244])))
	Pw = m.Env.PyDict_SetItem(m, a1, Pu, Pv)
	a = m.M
	if Pw < tL {
		w = tL
		x = ir
		y = a1
		goto f
	}
	is = 0
	dX = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[349])))
	Py = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[245])))
	Pz = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[195])))
	PA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[350])))
	bT = Fn10271(m, dX+921360, is, Px, Py, Pz, PA)
	a = m.M
	if bT == is {
		w = is
		x = ir
		y = a1
		goto f
	}
	PB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+76)) = a1
	dY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dY + 1
	if dY == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dY
	if dY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
au:
	tN = 0
	tO = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[195])))
	PD = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[349])))
	PE = m.Env.PyDict_SetItem(m, PC, PD, bT)
	a = m.M
	if tN <= PE {
		goto hp
	}
	L = bT
	E = b
	N = tN
	O = 222
	P = 1
	goto i
f:
	yZ = 0
	g = yZ
	h = b
	i = w
	j = x
	k = yZ
	l = f
	n = y
	goto b
hp:
	tP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tP {
		goto dy
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tQ
	if tQ != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
dy:
	tR = 280
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		fp = tR
		goto B
	}
	tS = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[249])))
	PG = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[351])))
	PH = m.Env.PyDict_SetItem(m, aX, PF, PG)
	a = m.M
	if PH < 0 {
		goto s
	}
	tT = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[251])))
	PJ = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[351])))
	PK = m.Env.PyDict_SetItem(m, aX, PI, PJ)
	a = m.M
	if PK < 0 {
		goto s
	}
	tU = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[252])))
	PM = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[351])))
	PN = m.Env.PyDict_SetItem(m, aX, PL, PM)
	a = m.M
	if PN < 0 {
		goto s
	}
	tV = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[253])))
	PP = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[254])))
	PQ = m.Env.PyDict_SetItem(m, aX, PO, PP)
	a = m.M
	if PQ < 0 {
		goto s
	}
	tW = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[259])))
	PS = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[244])))
	PT = m.Env.PyDict_SetItem(m, aX, PR, PS)
	a = m.M
	if PT < 0 {
		goto s
	}
	dZ = m.G1
	tX = 0
	PU = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[352])))
	PV = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[245])))
	PW = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[195])))
	PX = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[353])))
	bU = Fn10271(m, dZ+921376, tX, PU, PV, PW, PX)
	a = m.M
	if bU == tX {
		goto s
	}
	PY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+76)) = aX
	d0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = d0 + 1
	if d0 == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = d0
	if d0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
av:
	tY = 0
	tZ = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[195])))
	P0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[352])))
	P1 = m.Env.PyDict_SetItem(m, PZ, P0, bU)
	a = m.M
	if tY <= P1 {
		goto hq
	}
	A = 280
	B = tY
	C = bU
	goto g
s:
	t = aX
	u = tR
	goto d
hq:
	t0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < t0 {
		goto dz
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = t1
	if t1 != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
dz:
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		t = 0
		u = 284
		goto d
	}
	t2 = 0
	fn = 284
	t3 = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[290])))
	P3 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[351])))
	P4 = m.Env.PyDict_SetItem(m, aM, P2, P3)
	a = m.M
	if P4 < t2 {
		w = t2
		x = fn
		y = aM
		goto f
	}
	t4 = 0
	t5 = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[354])))
	P6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[342])))
	P7 = m.Env.PyDict_SetItem(m, aM, P5, P6)
	a = m.M
	if P7 < t4 {
		w = t4
		x = fn
		y = aM
		goto f
	}
	t6 = 0
	t7 = m.G1
	P8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[259])))
	P9 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[250])))
	Qa = m.Env.PyDict_SetItem(m, aM, P8, P9)
	a = m.M
	if Qa < t6 {
		w = t6
		x = fn
		y = aM
		goto f
	}
	it = 0
	d1 = m.G1
	Qb = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[355])))
	Qc = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[245])))
	Qd = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[195])))
	Qe = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[356])))
	bv = Fn10271(m, d1+921392, it, Qb, Qc, Qd, Qe)
	a = m.M
	if bv == it {
		w = it
		x = fn
		y = aM
		goto f
	}
	Qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	Qg = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(bv)+64)) = iu
	t8 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < t8 {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(iu))) = t8 + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(bv)+76)) = aM
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = d2 + 1
	if d2 == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = d2
	if d2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aw:
	t9 = 0
	ua = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[195])))
	Qi = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[355])))
	Qj = m.Env.PyDict_SetItem(m, Qh, Qi, bv)
	a = m.M
	if !(t9 <= Qj) {
		L = bv
		E = b
		N = t9
		O = 284
		P = 1
		goto i
	}
	ub = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ub {
		goto dA
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = uc
	if uc != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
dA:
	ud = 299
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		fp = ud
		goto B
	}
	ue = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[290])))
	Ql = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[358])))
	Qm = m.Env.PyDict_SetItem(m, bw, Qk, Ql)
	a = m.M
	if Qm < 0 {
		goto ax
	}
	uf = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[259])))
	Qo = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[254])))
	Qp = m.Env.PyDict_SetItem(m, bw, Qn, Qo)
	a = m.M
	if Qp < 0 {
		goto ax
	}
	d3 = m.G1
	ug = 0
	Qq = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[359])))
	Qr = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[245])))
	Qs = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[195])))
	Qt = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[360])))
	bV = Fn10271(m, d3+921408, ug, Qq, Qr, Qs, Qt)
	a = m.M
	if bV == ug {
		goto ax
	}
	Qu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+76)) = bw
	d4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < d4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = d4 + 1
	if d4 == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = d4
	if d4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ay:
	uh = 0
	ui = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[195])))
	Qw = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[359])))
	Qx = m.Env.PyDict_SetItem(m, Qv, Qw, bV)
	a = m.M
	if uh <= Qx {
		goto hs
	}
	A = 299
	B = uh
	C = bV
	goto g
ax:
	t = bw
	u = ud
	goto d
hs:
	uj = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < uj {
		goto dB
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = uk
	if uk != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
dB:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		t = 0
		u = 321
		goto d
	}
	ul = 0
	co = 321
	um = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[361])))
	Qz = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[304])))
	QA = m.Env.PyDict_SetItem(m, R, Qy, Qz)
	a = m.M
	if QA < ul {
		w = ul
		x = co
		y = R
		goto f
	}
	un = 0
	uo = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[362])))
	QC = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[304])))
	QD = m.Env.PyDict_SetItem(m, R, QB, QC)
	a = m.M
	if QD < un {
		w = un
		x = co
		y = R
		goto f
	}
	up = 0
	uq = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[363])))
	QF = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[304])))
	QG = m.Env.PyDict_SetItem(m, R, QE, QF)
	a = m.M
	if QG < up {
		w = up
		x = co
		y = R
		goto f
	}
	ur = 0
	us = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[364])))
	QI = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[304])))
	QJ = m.Env.PyDict_SetItem(m, R, QH, QI)
	a = m.M
	if QJ < ur {
		w = ur
		x = co
		y = R
		goto f
	}
	ut = 0
	uu = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[253])))
	QL = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[254])))
	QM = m.Env.PyDict_SetItem(m, R, QK, QL)
	a = m.M
	if QM < ut {
		w = ut
		x = co
		y = R
		goto f
	}
	uv = 0
	uw = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[259])))
	QO = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[244])))
	QP = m.Env.PyDict_SetItem(m, R, QN, QO)
	a = m.M
	if QP < uv {
		w = uv
		x = co
		y = R
		goto f
	}
	iv = 0
	d5 = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[365])))
	QR = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[245])))
	QS = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[195])))
	QT = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[366])))
	bx = Fn10271(m, d5+921424, iv, QQ, QR, QS, QT)
	a = m.M
	if bx == iv {
		w = iv
		x = co
		y = R
		goto f
	}
	QU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	QV = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(bx)+64)) = iw
	ux = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < ux {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = ux + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = R
	d6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d6 + 1
	if d6 == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d6
	if d6 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
az:
	uy = 0
	uz = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[195])))
	QX = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[365])))
	QY = m.Env.PyDict_SetItem(m, QW, QX, bx)
	a = m.M
	if !(uy <= QY) {
		L = bx
		E = b
		N = uy
		O = 321
		P = 1
		goto i
	}
	uA = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < uA {
		goto dC
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = uB
	if uB != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dC:
	uC = 340
	by = m.Env.PyDict_New(m)
	a = m.M
	if by == 0 {
		fp = uC
		goto B
	}
	uD = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[368])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[250])))
	Q1 = m.Env.PyDict_SetItem(m, by, QZ, Q0)
	a = m.M
	if Q1 < 0 {
		goto aA
	}
	uE = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[259])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[342])))
	Q4 = m.Env.PyDict_SetItem(m, by, Q2, Q3)
	a = m.M
	if Q4 < 0 {
		goto aA
	}
	d7 = m.G1
	uF = 0
	Q5 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[369])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[245])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[195])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[370])))
	bW = Fn10271(m, d7+921440, uF, Q5, Q6, Q7, Q8)
	a = m.M
	if bW == uF {
		goto aA
	}
	Q9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+76)) = by
	d8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d8 + 1
	if d8 == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d8
	if d8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aB:
	uG = 0
	uH = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[195])))
	Rb = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[369])))
	Rc = m.Env.PyDict_SetItem(m, Ra, Rb, bW)
	a = m.M
	if uG <= Rc {
		goto hu
	}
	A = 340
	B = uG
	C = bW
	goto g
aA:
	t = by
	u = uC
	goto d
hu:
	uI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < uI {
		goto dD
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = uJ
	if uJ != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dD:
	c = m.Env.X_PyDict_NewPresized(m, int32(147))
	a = m.M
	if c == 0 {
		t = 0
		u = 345
		goto d
	}
	uK = 0
	o = 345
	uL = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[371])))
	Re = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[372])))
	Rf = m.Env.PyDict_SetItem(m, c, Rd, Re)
	a = m.M
	if Rf < uK {
		w = uK
		x = o
		y = c
		goto f
	}
	uM = 0
	uN = m.G1
	Rg = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[373])))
	Rh = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[374])))
	Ri = m.Env.PyDict_SetItem(m, c, Rg, Rh)
	a = m.M
	if Ri < uM {
		w = uM
		x = o
		y = c
		goto f
	}
	uO = 0
	uP = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[375])))
	Rk = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[376])))
	Rl = m.Env.PyDict_SetItem(m, c, Rj, Rk)
	a = m.M
	if Rl < uO {
		w = uO
		x = o
		y = c
		goto f
	}
	uQ = 0
	uR = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[377])))
	Rn = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[378])))
	Ro = m.Env.PyDict_SetItem(m, c, Rm, Rn)
	a = m.M
	if Ro < uQ {
		w = uQ
		x = o
		y = c
		goto f
	}
	uS = 0
	uT = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[379])))
	Rq = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[380])))
	Rr = m.Env.PyDict_SetItem(m, c, Rp, Rq)
	a = m.M
	if Rr < uS {
		w = uS
		x = o
		y = c
		goto f
	}
	uU = 0
	uV = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[381])))
	Rt = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[382])))
	Ru = m.Env.PyDict_SetItem(m, c, Rs, Rt)
	a = m.M
	if Ru < uU {
		w = uU
		x = o
		y = c
		goto f
	}
	uW = 0
	uX = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[383])))
	Rw = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[384])))
	Rx = m.Env.PyDict_SetItem(m, c, Rv, Rw)
	a = m.M
	if Rx < uW {
		w = uW
		x = o
		y = c
		goto f
	}
	uY = 0
	uZ = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[385])))
	Rz = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[386])))
	RA = m.Env.PyDict_SetItem(m, c, Ry, Rz)
	a = m.M
	if RA < uY {
		w = uY
		x = o
		y = c
		goto f
	}
	u0 = 0
	u1 = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[387])))
	RC = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[388])))
	RD = m.Env.PyDict_SetItem(m, c, RB, RC)
	a = m.M
	if RD < u0 {
		w = u0
		x = o
		y = c
		goto f
	}
	u2 = 0
	u3 = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[389])))
	RF = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[390])))
	RG = m.Env.PyDict_SetItem(m, c, RE, RF)
	a = m.M
	if RG < u2 {
		w = u2
		x = o
		y = c
		goto f
	}
	u4 = 0
	u5 = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[391])))
	RI = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[392])))
	RJ = m.Env.PyDict_SetItem(m, c, RH, RI)
	a = m.M
	if RJ < u4 {
		w = u4
		x = o
		y = c
		goto f
	}
	u6 = 0
	u7 = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[393])))
	RL = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[394])))
	RM = m.Env.PyDict_SetItem(m, c, RK, RL)
	a = m.M
	if RM < u6 {
		w = u6
		x = o
		y = c
		goto f
	}
	u8 = 0
	u9 = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[395])))
	RO = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[396])))
	RP = m.Env.PyDict_SetItem(m, c, RN, RO)
	a = m.M
	if RP < u8 {
		w = u8
		x = o
		y = c
		goto f
	}
	va = 0
	vb = m.G1
	RQ = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[397])))
	RR = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[398])))
	RS = m.Env.PyDict_SetItem(m, c, RQ, RR)
	a = m.M
	if RS < va {
		w = va
		x = o
		y = c
		goto f
	}
	vc = 0
	vd = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[399])))
	RU = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[400])))
	RV = m.Env.PyDict_SetItem(m, c, RT, RU)
	a = m.M
	if RV < vc {
		w = vc
		x = o
		y = c
		goto f
	}
	ve = 0
	vf = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[401])))
	RX = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[402])))
	RY = m.Env.PyDict_SetItem(m, c, RW, RX)
	a = m.M
	if RY < ve {
		w = ve
		x = o
		y = c
		goto f
	}
	vg = 0
	vh = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[403])))
	R0 = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[404])))
	R1 = m.Env.PyDict_SetItem(m, c, RZ, R0)
	a = m.M
	if R1 < vg {
		q = vg
		r = o
		s = c
		goto c
	}
	vi = 0
	vj = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[405])))
	R3 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[406])))
	R4 = m.Env.PyDict_SetItem(m, c, R2, R3)
	a = m.M
	if R4 < vi {
		q = vi
		r = o
		s = c
		goto c
	}
	vk = 0
	vl = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[407])))
	R6 = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[408])))
	R7 = m.Env.PyDict_SetItem(m, c, R5, R6)
	a = m.M
	if R7 < vk {
		q = vk
		r = o
		s = c
		goto c
	}
	vm = 0
	vn = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[409])))
	R9 = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[410])))
	Sa = m.Env.PyDict_SetItem(m, c, R8, R9)
	a = m.M
	if Sa < vm {
		q = vm
		r = o
		s = c
		goto c
	}
	vo = 0
	vp = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[411])))
	Sc = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[376])))
	Sd = m.Env.PyDict_SetItem(m, c, Sb, Sc)
	a = m.M
	if Sd < vo {
		q = vo
		r = o
		s = c
		goto c
	}
	vq = 0
	vr = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[412])))
	Sf = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[413])))
	Sg = m.Env.PyDict_SetItem(m, c, Se, Sf)
	a = m.M
	if Sg < vq {
		q = vq
		r = o
		s = c
		goto c
	}
	vs = 0
	vt = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[414])))
	Si = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[415])))
	Sj = m.Env.PyDict_SetItem(m, c, Sh, Si)
	a = m.M
	if Sj < vs {
		q = vs
		r = o
		s = c
		goto c
	}
	vu = 0
	vv = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[416])))
	Sl = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[417])))
	Sm = m.Env.PyDict_SetItem(m, c, Sk, Sl)
	a = m.M
	if Sm < vu {
		q = vu
		r = o
		s = c
		goto c
	}
	vw = 0
	vx = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[418])))
	So = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[419])))
	Sp = m.Env.PyDict_SetItem(m, c, Sn, So)
	a = m.M
	if Sp < vw {
		q = vw
		r = o
		s = c
		goto c
	}
	vy = 0
	vz = m.G1
	Sq = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[420])))
	Sr = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[421])))
	Ss = m.Env.PyDict_SetItem(m, c, Sq, Sr)
	a = m.M
	if Ss < vy {
		q = vy
		r = o
		s = c
		goto c
	}
	vA = 0
	vB = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[422])))
	Su = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[419])))
	Sv = m.Env.PyDict_SetItem(m, c, St, Su)
	a = m.M
	if Sv < vA {
		q = vA
		r = o
		s = c
		goto c
	}
	vC = 0
	vD = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[423])))
	Sx = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[424])))
	Sy = m.Env.PyDict_SetItem(m, c, Sw, Sx)
	a = m.M
	if Sy < vC {
		q = vC
		r = o
		s = c
		goto c
	}
	vE = 0
	vF = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[425])))
	SA = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[426])))
	SB = m.Env.PyDict_SetItem(m, c, Sz, SA)
	a = m.M
	if SB < vE {
		q = vE
		r = o
		s = c
		goto c
	}
	vG = 0
	vH = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[427])))
	SD = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[428])))
	SE = m.Env.PyDict_SetItem(m, c, SC, SD)
	a = m.M
	if SE < vG {
		q = vG
		r = o
		s = c
		goto c
	}
	vI = 0
	vJ = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[429])))
	SG = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[430])))
	SH = m.Env.PyDict_SetItem(m, c, SF, SG)
	a = m.M
	if SH < vI {
		q = vI
		r = o
		s = c
		goto c
	}
	vK = 0
	vL = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[431])))
	SJ = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[432])))
	SK = m.Env.PyDict_SetItem(m, c, SI, SJ)
	a = m.M
	if SK < vK {
		q = vK
		r = o
		s = c
		goto c
	}
	vM = 0
	vN = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[433])))
	SM = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[434])))
	SN = m.Env.PyDict_SetItem(m, c, SL, SM)
	a = m.M
	if SN < vM {
		q = vM
		r = o
		s = c
		goto c
	}
	vO = 0
	vP = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[435])))
	SP = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[436])))
	SQ = m.Env.PyDict_SetItem(m, c, SO, SP)
	a = m.M
	if SQ < vO {
		q = vO
		r = o
		s = c
		goto c
	}
	vQ = 0
	vR = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[437])))
	SS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[438])))
	ST = m.Env.PyDict_SetItem(m, c, SR, SS)
	a = m.M
	if ST < vQ {
		q = vQ
		r = o
		s = c
		goto c
	}
	vS = 0
	vT = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[439])))
	SV = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[440])))
	SW = m.Env.PyDict_SetItem(m, c, SU, SV)
	a = m.M
	if SW < vS {
		q = vS
		r = o
		s = c
		goto c
	}
	vU = 0
	vV = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[441])))
	SY = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[442])))
	SZ = m.Env.PyDict_SetItem(m, c, SX, SY)
	a = m.M
	if SZ < vU {
		q = vU
		r = o
		s = c
		goto c
	}
	vW = 0
	vX = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[443])))
	S1 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[442])))
	S2 = m.Env.PyDict_SetItem(m, c, S0, S1)
	a = m.M
	if S2 < vW {
		q = vW
		r = o
		s = c
		goto c
	}
	vY = 0
	vZ = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[444])))
	S4 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[445])))
	S5 = m.Env.PyDict_SetItem(m, c, S3, S4)
	a = m.M
	if S5 < vY {
		q = vY
		r = o
		s = c
		goto c
	}
	v0 = 0
	v1 = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[446])))
	S7 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[447])))
	S8 = m.Env.PyDict_SetItem(m, c, S6, S7)
	a = m.M
	if S8 < v0 {
		q = v0
		r = o
		s = c
		goto c
	}
	v2 = 0
	v3 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[448])))
	Ta = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[449])))
	Tb = m.Env.PyDict_SetItem(m, c, S9, Ta)
	a = m.M
	if Tb < v2 {
		q = v2
		r = o
		s = c
		goto c
	}
	v4 = 0
	v5 = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[450])))
	Td = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[451])))
	Te = m.Env.PyDict_SetItem(m, c, Tc, Td)
	a = m.M
	if Te < v4 {
		q = v4
		r = o
		s = c
		goto c
	}
	v6 = 0
	v7 = m.G1
	Tf = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[452])))
	Tg = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[453])))
	Th = m.Env.PyDict_SetItem(m, c, Tf, Tg)
	a = m.M
	if Th < v6 {
		q = v6
		r = o
		s = c
		goto c
	}
	v8 = 0
	v9 = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[454])))
	Tj = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[453])))
	Tk = m.Env.PyDict_SetItem(m, c, Ti, Tj)
	a = m.M
	if Tk < v8 {
		q = v8
		r = o
		s = c
		goto c
	}
	wa = 0
	wb = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[455])))
	Tm = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[456])))
	Tn = m.Env.PyDict_SetItem(m, c, Tl, Tm)
	a = m.M
	if Tn < wa {
		v = wa
		goto e
	}
	wc = 0
	wd = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[457])))
	Tp = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[458])))
	Tq = m.Env.PyDict_SetItem(m, c, To, Tp)
	a = m.M
	if Tq < wc {
		v = wc
		goto e
	}
	we = 0
	wf = m.G1
	Tr = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[459])))
	Ts = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[460])))
	Tt = m.Env.PyDict_SetItem(m, c, Tr, Ts)
	a = m.M
	if Tt < we {
		v = we
		goto e
	}
	wg = 0
	wh = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[461])))
	Tv = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[462])))
	Tw = m.Env.PyDict_SetItem(m, c, Tu, Tv)
	a = m.M
	if Tw < wg {
		v = wg
		goto e
	}
	wi = 0
	wj = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[463])))
	Ty = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[464])))
	Tz = m.Env.PyDict_SetItem(m, c, Tx, Ty)
	a = m.M
	if Tz < wi {
		v = wi
		goto e
	}
	wk = 0
	wl = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[465])))
	TB = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[466])))
	TC = m.Env.PyDict_SetItem(m, c, TA, TB)
	a = m.M
	if TC < wk {
		v = wk
		goto e
	}
	wm = 0
	wn = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[467])))
	TE = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[468])))
	TF = m.Env.PyDict_SetItem(m, c, TD, TE)
	a = m.M
	if TF < wm {
		v = wm
		goto e
	}
	wo = 0
	wp = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[469])))
	TH = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[470])))
	TI = m.Env.PyDict_SetItem(m, c, TG, TH)
	a = m.M
	if TI < wo {
		v = wo
		goto e
	}
	wq = 0
	wr = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[471])))
	TK = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[472])))
	TL = m.Env.PyDict_SetItem(m, c, TJ, TK)
	a = m.M
	if TL < wq {
		v = wq
		goto e
	}
	ws = 0
	wt = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[473])))
	TN = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[474])))
	TO = m.Env.PyDict_SetItem(m, c, TM, TN)
	a = m.M
	if TO < ws {
		v = ws
		goto e
	}
	wu = 0
	wv = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[475])))
	TQ = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[476])))
	TR = m.Env.PyDict_SetItem(m, c, TP, TQ)
	a = m.M
	if TR < wu {
		v = wu
		goto e
	}
	ww = 0
	wx = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[477])))
	TT = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[478])))
	TU = m.Env.PyDict_SetItem(m, c, TS, TT)
	a = m.M
	if TU < ww {
		v = ww
		goto e
	}
	wy = 0
	wz = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[479])))
	TW = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[474])))
	TX = m.Env.PyDict_SetItem(m, c, TV, TW)
	a = m.M
	if TX < wy {
		v = wy
		goto e
	}
	wA = 0
	wB = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[480])))
	TZ = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[481])))
	T1 = m.Env.PyDict_SetItem(m, c, TY, TZ)
	a = m.M
	if T1 < wA {
		v = wA
		goto e
	}
	wC = 0
	wD = m.G1
	T2 = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[482])))
	T3 = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[483])))
	T4 = m.Env.PyDict_SetItem(m, c, T2, T3)
	a = m.M
	if T4 < wC {
		v = wC
		goto e
	}
	wE = 0
	wF = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[484])))
	T6 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[485])))
	T7 = m.Env.PyDict_SetItem(m, c, T5, T6)
	a = m.M
	if T7 < wE {
		v = wE
		goto e
	}
	wG = 0
	wH = m.G1
	T8 = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[486])))
	T9 = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[487])))
	Ua = m.Env.PyDict_SetItem(m, c, T8, T9)
	a = m.M
	if Ua < wG {
		v = wG
		goto e
	}
	wI = 0
	wJ = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[488])))
	Uc = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[489])))
	Ud = m.Env.PyDict_SetItem(m, c, Ub, Uc)
	a = m.M
	if Ud < wI {
		v = wI
		goto e
	}
	wK = 0
	wL = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[490])))
	Uf = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[491])))
	Ug = m.Env.PyDict_SetItem(m, c, Ue, Uf)
	a = m.M
	if Ug < wK {
		v = wK
		goto e
	}
	wM = 0
	wN = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[492])))
	Ui = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[493])))
	Uj = m.Env.PyDict_SetItem(m, c, Uh, Ui)
	a = m.M
	if Uj < wM {
		v = wM
		goto e
	}
	wO = 0
	wP = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[494])))
	Ul = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[495])))
	Um = m.Env.PyDict_SetItem(m, c, Uk, Ul)
	a = m.M
	if Um < wO {
		v = wO
		goto e
	}
	wQ = 0
	wR = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[496])))
	Uo = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[497])))
	Up = m.Env.PyDict_SetItem(m, c, Un, Uo)
	a = m.M
	if Up < wQ {
		v = wQ
		goto e
	}
	wS = 0
	wT = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[498])))
	Ur = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[499])))
	Us = m.Env.PyDict_SetItem(m, c, Uq, Ur)
	a = m.M
	if Us < wS {
		v = wS
		goto e
	}
	wU = 0
	wV = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[500])))
	Uu = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[501])))
	Uv = m.Env.PyDict_SetItem(m, c, Ut, Uu)
	a = m.M
	if Uv < wU {
		v = wU
		goto e
	}
	wW = 0
	wX = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[502])))
	Ux = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[503])))
	Uy = m.Env.PyDict_SetItem(m, c, Uw, Ux)
	a = m.M
	if Uy < wW {
		v = wW
		goto e
	}
	wY = 0
	wZ = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[504])))
	UA = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[505])))
	UB = m.Env.PyDict_SetItem(m, c, Uz, UA)
	a = m.M
	if UB < wY {
		v = wY
		goto e
	}
	w0 = 0
	w1 = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[506])))
	UD = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[507])))
	UE = m.Env.PyDict_SetItem(m, c, UC, UD)
	a = m.M
	if UE < w0 {
		v = w0
		goto e
	}
	w2 = 0
	w3 = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[508])))
	UG = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[509])))
	UH = m.Env.PyDict_SetItem(m, c, UF, UG)
	a = m.M
	if UH < w2 {
		v = w2
		goto e
	}
	w4 = 0
	w5 = m.G1
	UI = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[510])))
	UJ = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[511])))
	UK = m.Env.PyDict_SetItem(m, c, UI, UJ)
	a = m.M
	if UK < w4 {
		v = w4
		goto e
	}
	w6 = 0
	w7 = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[512])))
	UM = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[509])))
	UN = m.Env.PyDict_SetItem(m, c, UL, UM)
	a = m.M
	if UN < w6 {
		v = w6
		goto e
	}
	w8 = 0
	w9 = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[513])))
	UP = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[514])))
	UQ = m.Env.PyDict_SetItem(m, c, UO, UP)
	a = m.M
	if UQ < w8 {
		v = w8
		goto e
	}
	xa = 0
	xb = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[515])))
	US = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[516])))
	UT = m.Env.PyDict_SetItem(m, c, UR, US)
	a = m.M
	if UT < xa {
		v = xa
		goto e
	}
	xc = m.G1
	UU = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[517])))
	UV = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[518])))
	UW = m.Env.PyDict_SetItem(m, c, UU, UV)
	a = m.M
	if UW < 0 {
		goto a
	}
	xd = m.G1
	UX = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[519])))
	UY = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[520])))
	UZ = m.Env.PyDict_SetItem(m, c, UX, UY)
	a = m.M
	if UZ < 0 {
		goto a
	}
	xe = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[521])))
	U1 = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[522])))
	U2 = m.Env.PyDict_SetItem(m, c, U0, U1)
	a = m.M
	if U2 < 0 {
		goto a
	}
	xf = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[523])))
	U4 = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[522])))
	U5 = m.Env.PyDict_SetItem(m, c, U3, U4)
	a = m.M
	if U5 < 0 {
		goto a
	}
	xg = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[524])))
	U7 = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[525])))
	U8 = m.Env.PyDict_SetItem(m, c, U6, U7)
	a = m.M
	if U8 < 0 {
		goto a
	}
	xh = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[526])))
	Va = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[527])))
	Vb = m.Env.PyDict_SetItem(m, c, U9, Va)
	a = m.M
	if Vb < 0 {
		goto a
	}
	xi = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[528])))
	Vd = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[529])))
	Ve = m.Env.PyDict_SetItem(m, c, Vc, Vd)
	a = m.M
	if Ve < 0 {
		goto a
	}
	xj = m.G1
	Vf = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[530])))
	Vg = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[531])))
	Vh = m.Env.PyDict_SetItem(m, c, Vf, Vg)
	a = m.M
	if Vh < 0 {
		goto a
	}
	xk = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[532])))
	Vj = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[533])))
	Vk = m.Env.PyDict_SetItem(m, c, Vi, Vj)
	a = m.M
	if Vk < 0 {
		goto a
	}
	xl = m.G1
	Vl = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[534])))
	Vm = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[464])))
	Vn = m.Env.PyDict_SetItem(m, c, Vl, Vm)
	a = m.M
	if Vn < 0 {
		goto a
	}
	xm = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[535])))
	Vp = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[536])))
	Vq = m.Env.PyDict_SetItem(m, c, Vo, Vp)
	a = m.M
	if Vq < 0 {
		goto a
	}
	xn = m.G1
	Vr = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[537])))
	Vs = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[538])))
	Vt = m.Env.PyDict_SetItem(m, c, Vr, Vs)
	a = m.M
	if Vt < 0 {
		goto a
	}
	xo = m.G1
	Vu = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[539])))
	Vv = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[540])))
	Vw = m.Env.PyDict_SetItem(m, c, Vu, Vv)
	a = m.M
	if Vw < 0 {
		goto a
	}
	xp = m.G1
	Vx = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[541])))
	Vy = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[542])))
	Vz = m.Env.PyDict_SetItem(m, c, Vx, Vy)
	a = m.M
	if Vz < 0 {
		goto a
	}
	xq = m.G1
	VA = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[543])))
	VB = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[544])))
	VC = m.Env.PyDict_SetItem(m, c, VA, VB)
	a = m.M
	if VC < 0 {
		goto a
	}
	xr = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[545])))
	VE = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[546])))
	VF = m.Env.PyDict_SetItem(m, c, VD, VE)
	a = m.M
	if VF < 0 {
		goto a
	}
	xs = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[547])))
	VH = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[548])))
	VI = m.Env.PyDict_SetItem(m, c, VG, VH)
	a = m.M
	if VI < 0 {
		goto a
	}
	xt = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[549])))
	VK = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[550])))
	VL = m.Env.PyDict_SetItem(m, c, VJ, VK)
	a = m.M
	if VL < 0 {
		goto a
	}
	xu = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[551])))
	VN = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[552])))
	VO = m.Env.PyDict_SetItem(m, c, VM, VN)
	a = m.M
	if VO < 0 {
		goto a
	}
	xv = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[553])))
	VQ = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[554])))
	VR = m.Env.PyDict_SetItem(m, c, VP, VQ)
	a = m.M
	if VR < 0 {
		goto a
	}
	xw = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[555])))
	VT = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[556])))
	VU = m.Env.PyDict_SetItem(m, c, VS, VT)
	a = m.M
	if VU < 0 {
		goto a
	}
	xx = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[557])))
	VW = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[558])))
	VX = m.Env.PyDict_SetItem(m, c, VV, VW)
	a = m.M
	if VX < 0 {
		goto a
	}
	xy = m.G1
	VY = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[559])))
	VZ = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[560])))
	V0 = m.Env.PyDict_SetItem(m, c, VY, VZ)
	a = m.M
	if V0 < 0 {
		goto a
	}
	xz = m.G1
	V1 = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[561])))
	V2 = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[562])))
	V3 = m.Env.PyDict_SetItem(m, c, V1, V2)
	a = m.M
	if V3 < 0 {
		goto a
	}
	xA = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[563])))
	V5 = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[564])))
	V6 = m.Env.PyDict_SetItem(m, c, V4, V5)
	a = m.M
	if V6 < 0 {
		goto a
	}
	xB = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[565])))
	V8 = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[566])))
	V9 = m.Env.PyDict_SetItem(m, c, V7, V8)
	a = m.M
	if V9 < 0 {
		goto a
	}
	xC = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[567])))
	Wb = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[568])))
	Wc = m.Env.PyDict_SetItem(m, c, Wa, Wb)
	a = m.M
	if Wc < 0 {
		goto a
	}
	xD = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[569])))
	We = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[570])))
	Wf = m.Env.PyDict_SetItem(m, c, Wd, We)
	a = m.M
	if Wf < 0 {
		goto a
	}
	xE = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[571])))
	Wh = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[572])))
	Wi = m.Env.PyDict_SetItem(m, c, Wg, Wh)
	a = m.M
	if Wi < 0 {
		goto a
	}
	xF = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[573])))
	Wk = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[574])))
	Wl = m.Env.PyDict_SetItem(m, c, Wj, Wk)
	a = m.M
	if Wl < 0 {
		goto a
	}
	xG = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[575])))
	Wn = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[576])))
	Wo = m.Env.PyDict_SetItem(m, c, Wm, Wn)
	a = m.M
	if Wo < 0 {
		goto a
	}
	xH = m.G1
	Wp = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[577])))
	Wq = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[578])))
	Wr = m.Env.PyDict_SetItem(m, c, Wp, Wq)
	a = m.M
	if Wr < 0 {
		goto a
	}
	xI = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[579])))
	Wt = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[580])))
	Wu = m.Env.PyDict_SetItem(m, c, Ws, Wt)
	a = m.M
	if Wu < 0 {
		goto a
	}
	xJ = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[581])))
	Ww = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[582])))
	Wx = m.Env.PyDict_SetItem(m, c, Wv, Ww)
	a = m.M
	if Wx < 0 {
		goto a
	}
	xK = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[583])))
	Wz = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[584])))
	WA = m.Env.PyDict_SetItem(m, c, Wy, Wz)
	a = m.M
	if WA < 0 {
		goto a
	}
	xL = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[585])))
	WC = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[586])))
	WD = m.Env.PyDict_SetItem(m, c, WB, WC)
	a = m.M
	if WD < 0 {
		goto a
	}
	xM = m.G1
	WE = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[587])))
	WF = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[588])))
	WG = m.Env.PyDict_SetItem(m, c, WE, WF)
	a = m.M
	if WG < 0 {
		goto a
	}
	xN = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[589])))
	WI = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[590])))
	WJ = m.Env.PyDict_SetItem(m, c, WH, WI)
	a = m.M
	if WJ < 0 {
		goto a
	}
	xO = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[591])))
	WL = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[592])))
	WM = m.Env.PyDict_SetItem(m, c, WK, WL)
	a = m.M
	if WM < 0 {
		goto a
	}
	xP = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[593])))
	WO = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[594])))
	WP = m.Env.PyDict_SetItem(m, c, WN, WO)
	a = m.M
	if WP < 0 {
		goto a
	}
	xQ = m.G1
	WQ = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[595])))
	WR = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[596])))
	WS = m.Env.PyDict_SetItem(m, c, WQ, WR)
	a = m.M
	if WS < 0 {
		goto a
	}
	xR = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[597])))
	WU = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[598])))
	WV = m.Env.PyDict_SetItem(m, c, WT, WU)
	a = m.M
	if WV < 0 {
		goto a
	}
	xS = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[599])))
	WX = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[600])))
	WY = m.Env.PyDict_SetItem(m, c, WW, WX)
	a = m.M
	if WY < 0 {
		goto a
	}
	xT = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[601])))
	W0 = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[602])))
	W1 = m.Env.PyDict_SetItem(m, c, WZ, W0)
	a = m.M
	if W1 < 0 {
		goto a
	}
	xU = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[603])))
	W3 = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[604])))
	W4 = m.Env.PyDict_SetItem(m, c, W2, W3)
	a = m.M
	if W4 < 0 {
		goto a
	}
	xV = m.G1
	W5 = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[605])))
	W6 = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[606])))
	W7 = m.Env.PyDict_SetItem(m, c, W5, W6)
	a = m.M
	if W7 < 0 {
		goto a
	}
	xW = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[607])))
	W9 = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[608])))
	Xa = m.Env.PyDict_SetItem(m, c, W8, W9)
	a = m.M
	if Xa < 0 {
		goto a
	}
	xX = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[609])))
	Xc = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[610])))
	Xd = m.Env.PyDict_SetItem(m, c, Xb, Xc)
	a = m.M
	if Xd < 0 {
		goto a
	}
	xY = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[611])))
	Xf = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[612])))
	Xg = m.Env.PyDict_SetItem(m, c, Xe, Xf)
	a = m.M
	if Xg < 0 {
		goto a
	}
	xZ = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[613])))
	Xi = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[614])))
	Xj = m.Env.PyDict_SetItem(m, c, Xh, Xi)
	a = m.M
	if Xj < 0 {
		goto a
	}
	x0 = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[615])))
	Xl = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[616])))
	Xm = m.Env.PyDict_SetItem(m, c, Xk, Xl)
	a = m.M
	if Xm < 0 {
		goto a
	}
	x1 = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[617])))
	Xo = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[618])))
	Xp = m.Env.PyDict_SetItem(m, c, Xn, Xo)
	a = m.M
	if Xp < 0 {
		goto a
	}
	x2 = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[619])))
	Xr = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[620])))
	Xs = m.Env.PyDict_SetItem(m, c, Xq, Xr)
	a = m.M
	if Xs < 0 {
		goto a
	}
	x3 = m.G1
	Xt = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[621])))
	Xu = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[622])))
	Xv = m.Env.PyDict_SetItem(m, c, Xt, Xu)
	a = m.M
	if Xv < 0 {
		goto a
	}
	x4 = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[623])))
	Xx = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[624])))
	Xy = m.Env.PyDict_SetItem(m, c, Xw, Xx)
	a = m.M
	if Xy < 0 {
		goto a
	}
	x5 = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[625])))
	XA = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[626])))
	XB = m.Env.PyDict_SetItem(m, c, Xz, XA)
	a = m.M
	if XB < 0 {
		goto a
	}
	x6 = m.G1
	XC = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[627])))
	XD = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[626])))
	XE = m.Env.PyDict_SetItem(m, c, XC, XD)
	a = m.M
	if XE < 0 {
		goto a
	}
	x7 = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[628])))
	XG = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[629])))
	XH = m.Env.PyDict_SetItem(m, c, XF, XG)
	a = m.M
	if XH < 0 {
		goto a
	}
	x8 = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[630])))
	XJ = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[631])))
	XK = m.Env.PyDict_SetItem(m, c, XI, XJ)
	a = m.M
	if XK < 0 {
		goto a
	}
	x9 = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[632])))
	XM = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[633])))
	XN = m.Env.PyDict_SetItem(m, c, XL, XM)
	a = m.M
	if XN < 0 {
		goto a
	}
	ya = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[634])))
	XP = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[635])))
	XQ = m.Env.PyDict_SetItem(m, c, XO, XP)
	a = m.M
	if XQ < 0 {
		goto a
	}
	yb = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[636])))
	XS = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[637])))
	XT = m.Env.PyDict_SetItem(m, c, XR, XS)
	a = m.M
	if XT < 0 {
		goto a
	}
	yc = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[638])))
	XV = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[639])))
	XW = m.Env.PyDict_SetItem(m, c, XU, XV)
	a = m.M
	if XW < 0 {
		goto a
	}
	yd = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[640])))
	XY = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[641])))
	XZ = m.Env.PyDict_SetItem(m, c, XX, XY)
	a = m.M
	if XZ < 0 {
		goto a
	}
	ye = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[642])))
	X1 = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[643])))
	X2 = m.Env.PyDict_SetItem(m, c, X0, X1)
	a = m.M
	if X2 < 0 {
		goto a
	}
	yf = m.G1
	X3 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[644])))
	X4 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[645])))
	X5 = m.Env.PyDict_SetItem(m, c, X3, X4)
	a = m.M
	if X5 < 0 {
		goto a
	}
	yg = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[646])))
	X7 = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[647])))
	X8 = m.Env.PyDict_SetItem(m, c, X6, X7)
	a = m.M
	if X8 < 0 {
		goto a
	}
	yh = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[648])))
	Ya = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[649])))
	Yb = m.Env.PyDict_SetItem(m, c, X9, Ya)
	a = m.M
	if Yb < 0 {
		goto a
	}
	yi = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[650])))
	Yd = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[651])))
	Ye = m.Env.PyDict_SetItem(m, c, Yc, Yd)
	a = m.M
	if Ye < 0 {
		goto a
	}
	yj = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[652])))
	Yg = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[653])))
	Yh = m.Env.PyDict_SetItem(m, c, Yf, Yg)
	a = m.M
	if Yh < 0 {
		goto a
	}
	yk = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[654])))
	Yj = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[655])))
	Yk = m.Env.PyDict_SetItem(m, c, Yi, Yj)
	a = m.M
	if Yk < 0 {
		goto a
	}
	yl = 0
	ym = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[195])))
	Ym = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[656])))
	Yn = m.Env.PyDict_SetItem(m, Yl, Ym, c)
	a = m.M
	if yl <= Yn {
		goto hv
	}
	A = 344
	B = yl
	C = c
	goto g
e:
	yY = 0
	g = v
	h = b
	i = yY
	j = o
	k = yY
	l = f
	n = c
	goto b
a:
	iF = 0
	g = iF
	h = b
	i = iF
	j = o
	k = iF
	l = f
	n = c
	goto b
hv:
	yn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < yn {
		goto dE
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = yo
	if yo != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dE:
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 != 0 {
		goto hw
	}
	bX = 0
u:
	yQ = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[207])))
	YN = m.G5
	*(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[207]))) = YN
	yR = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < yR {
		goto dF
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = yS
	if yS != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
dF:
	yT = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[208])))
	YO = m.G5
	*(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[208]))) = YO
	yU = *(*int32)(unsafe.Add(a, uint32(iE)))
	if yU <= 1073741823 {
		goto hx
	}
	yV = 0
	bF = bX
	bG = yV
	bH = 494
	bI = yV
	bJ = a8
	goto q
hw:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d9
	Yo = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(Yo)+uint32(_consts[656])))
	cp = Fn10268(m, Yp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cp
	if cp == d9 {
		bX = d9
		goto u
	}
	Yq = m.G5
	if cp == Yq {
		yp = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = yp + 20102
		Yr = m.G4
		Ys = *(*int32)(unsafe.Add(a, uint32(Yr)))
		Yt = m.Env.PyErr_Format(m, Ys, yp+125025, b)
		a = m.M
		bX = d9
		goto u
	}
	Yu = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[657])))
	yq = Fn10280(m, cp, Yv, b+64, b+76)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = yq
	if yq == 0 {
		bX = d9
		goto u
	}
	yr = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < yr {
		goto dG
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ys
	if ys != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
dG:
	yt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = yt
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = yt
	Yw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Yx = *(*int32)(unsafe.Add(a, uint32(b)+64))
hy:
	Yy = Fn10281(m, c5, Yx, b+124, b+116, b+120, Yw)
	a = m.M
	switch Yy + 1 {
	case 0:
		bX = c5
		goto u
	case 1:
		goto hz
	default:
	}
	yu = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[207])))
	Yz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[207]))) = Yz
	yv = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < yv {
		goto dH
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = yw
	if yw != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
dH:
	yx = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[208])))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[208]))) = iz
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	yy = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < yy {
		iA = iz
		goto dI
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = yz
	if yz != 0 {
		iA = iz
		goto dI
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
	YA = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[208])))
	iA = YB
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	YC = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[207])))
	YE = m.Env.PyDict_SetItem(m, a8, iA, YD)
	a = m.M
	if YE != 0 {
		bX = c5
		goto u
	}
	goto hy
hz:
	yA = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < yA {
		goto dJ
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = yB
	if yB != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
dJ:
	yC = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[207])))
	YF = m.G5
	*(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[207]))) = YF
	yD = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < yD {
		goto dK
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = yE
	if yE != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
dK:
	yF = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[208])))
	YG = m.G5
	*(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[208]))) = YG
	yG = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < yG {
		goto dL
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = yH
	if yH != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
dL:
	yI = 0
	yJ = m.G1
	YH = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[195])))
	YI = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[658])))
	YJ = m.Env.PyDict_SetItem(m, YH, YI, a8)
	a = m.M
	if !(yI <= YJ) {
		A = 494
		B = yI
		C = a8
		goto g
	}
	yK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < yK {
		goto dM
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = yL
	if yL != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dM:
	c6 = m.Env.PyDict_New(m)
	a = m.M
	if c6 == 0 {
		goto aI
	}
	yM = 0
	yN = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[195])))
	YL = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[659])))
	YM = m.Env.PyDict_SetItem(m, YK, YL, c6)
	a = m.M
	if !(yM <= YM) {
		A = 1
		B = yM
		C = c6
		goto g
	}
	yO = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < yO {
		bM = b
		goto o
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = yP
	if yP != 0 {
		bM = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	bM = b
	goto o
hx:
	yW = yU + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = yW
	fo = 0
	yX = 494
	if yW != 0 {
		bF = bX
		bG = fo
		bH = yX
		bI = fo
		bJ = a8
		goto q
	}
	iN = bX
	iO = fo
	iP = yX
	iQ = iE
	iR = fo
	iS = a8
	goto aK
dQ:
	YW = m.Env.PyErr_Occurred(m)
	a = m.M
	if YW != 0 {
		bM = a2
		goto o
	}
	YX = m.G1
	YY = m.G3
	YZ = *(*int32)(unsafe.Add(a, uint32(YY)))
	m.Env.PyErr_SetString(m, YZ, YX+39198)
	a = m.M
	bM = a2
	goto o
dS:
	zO = 0
	goto dT
}
