//go:build !arm64 && !amd64

package p13

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p12"
	"unsafe"
)

func Fn391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+15237)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G12
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+46857)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn6773(m *base.Module, l0 int32) int32 {
	a := m.M
	var v0, h, v1, hI, v2, v3, v4, hJ, hK, eR, fw, hL, hM, hN, hO, hP int32
	var hQ, fx, v5, v6, v7, v8, fy, hR, fz, hS, v9, hT, fA, wa, hU, wb int32
	var hV, hW, hX, hY, hZ, h0, h1, fB, aP, ds, h2, h3, fC, wc, wd, cN int32
	var eS, b1, we, wf, h4, h5, wg, h6, h7, fD, dt, wh, wi, fE, eT, fF int32
	var fG, eU, eV, fH, fI, eW, fJ, wj, wk, h8, h9, eX, wl, eY, ia, ib int32
	var wm, ic, id, fK, eZ, ie, ig, ih, fL, fM, ii, ij, ik, il, im, fN int32
	var wn, wo, wp, in, wq, io, du, ip, iq, ir, is, wr, ws, fO, wt, wu int32
	var wv, it, iu, iv, iw, ix, iy, iz, ww, wx, fP, wy, iA, wz, wA, wB int32
	var iB, wC, dv, dw, iC, iD, iE, iF, iG, wD, iH, wE, wF, fQ, wG, iI int32
	var iJ, iK, fR, iL, iM, fS, iN, iO, iP, iQ, wH, wI, wJ, fT, wK, wL int32
	var wM, wN, fU, wO, wP, iR, wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ int32
	var w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf int32
	var xg, xh, xi, xj, xk, xl, xm, a8, xn, xo, iS, cO, iT, iU, xp, xq int32
	var xr, iV, iW, fV, xs, xt, cP, iX, xu, xv, xw, iY, iZ, fW, xx, xy int32
	var cQ, i0, xz, xA, xB, i1, i2, e0, xC, xD, cR, i3, xE, xF, xG, i4 int32
	var i5, i6, xH, xI, b2, i7, xJ, i8, cS, i9, xK, xL, xM, ja, jb, jc int32
	var jd, je, xN, xO, b3, jf, xP, jg, cT, jh, xQ, xR, xS, ji, jj, jk int32
	var jl, fX, xT, xU, aQ, fY, xV, xW, fZ, xX, cU, jm, jn, xY, xZ, x0 int32
	var jo, jp, cV, jq, jr, x1, x2, x3, js, jt, cW, ju, jv, x4, x5, x6 int32
	var jw, jx, jy, jz, jA, x7, x8, b4, jB, x9, jC, cX, jD, ya, yb, yc int32
	var jE, jF, jG, jH, aB, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn int32
	var yo, yp, yq, cY, f0, jI, yr, ys, yt, jJ, jK, yu, yv, a9, yw, jL int32
	var yx, jM, yy, yz, b5, jN, jO, V, jP, jQ, jR, e1, q, f1, jS, jT int32
	var f2, s, f3, jU, yA, yB, l, yC, yD, jV, jW, yE, yF, cZ, b6, jX int32
	var jY, yG, yH, yI, jZ, yJ, yK, j0, j1, j2, j3, yL, yM, j4, j5, j6 int32
	var yN, yO, j7, j8, j9, e2, dx, yP, yQ, yR, yS, ba, yT, yU, yV, yW int32
	var ka, yX, yY, kb, kc, kd, ke, dy, f4, yZ, y0, bb, y1, kf, y2, kg int32
	var y3, y4, b7, kh, ki, f5, dz, y5, y6, y7, y8, c0, y9, b8, kj, kk int32
	var kl, km, za, zb, zc, kn, zd, ze, ko, kp, kq, kr, f6, f7, dA, zf int32
	var zg, zh, zi, b9, ks, zj, ca, kt, ku, zk, zl, zm, kv, zn, zo, kw int32
	var kx, ky, kz, kA, zp, zq, cb, zr, kB, kC, zs, zt, zu, kD, kE, kF int32
	var kG, kH, kI, kJ, kK, zv, zw, bc, zx, kL, zy, kM, zz, zA, cc, e3 int32
	var kN, kO, kP, kQ, W, kR, kS, kT, kU, t, kV, kW, F, f8, f9, ga int32
	var kX, zB, zC, n, kY, zD, zE, kZ, k0, zF, zG, c1, cd, k1, k2, zH int32
	var zI, zJ, k3, zK, zL, k4, k5, k6, k7, zM, zN, k8, k9, la, zO, zP int32
	var lb, lc, ld, dB, zQ, zR, zS, zT, bd, le, zU, zV, zW, zX, lf, zY int32
	var zZ, lg, lh, li, lj, lk, z0, z1, be, z2, ll, z3, lm, z4, z5, ce int32
	var ln, lo, lp, dC, z6, z7, z8, z9, c2, Aa, cf, lq, lr, ls, lt, lu int32
	var Ab, Ac, Ad, lv, Ae, Af, lw, lx, ly, lz, gb, dD, Ag, Ah, Ai, Aj int32
	var cg, lA, Ak, ch, lB, lC, Al, Am, An, lD, Ao, Ap, lE, lF, lG, lH int32
	var Aq, Ar, ci, As, lI, lJ, At, Au, Av, lK, lL, lM, lN, lO, lP, lQ int32
	var lR, Aw, Ax, X, aC, gc, gd, lS, Ay, Az, H, AA, lT, lU, AB, AC int32
	var ge, dE, AD, AE, AF, AG, bf, AH, AI, AJ, AK, lV, AL, AM, lW, lX int32
	var lY, lZ, gf, dF, AN, AO, AP, AQ, bg, AR, AS, AT, AU, l1, AV, AW int32
	var l2, l3, l4, l5, AX, AY, cj, AZ, l6, l7, A0, A1, A2, l8, l9, ma int32
	var mb, mc, md, me, mf, A3, A4, Y, aD, gg, gh, mg, A5, A6, I, A7 int32
	var mh, mi, A8, A9, gi, dG, Ba, Bb, Bc, Bd, bh, Be, Bf, Bg, Bh, mj int32
	var Bi, Bj, mk, ml, mm, mn, gj, dH, Bk, Bl, Bm, Bn, bi, Bo, Bp, Bq int32
	var Br, mo, Bs, Bt, mp, mq, mr, ms, Bu, Bv, ck, Bw, mt, mu, Bx, By int32
	var Bz, mv, mw, mx, my, mz, mA, mB, mC, mD, e4, BA, mE, BB, BC, Z int32
	var dI, mF, BD, BE, BF, BG, bj, BH, BI, BJ, BK, mG, BL, BM, mH, mI int32
	var mJ, mK, gk, dJ, BN, BO, BP, BQ, bk, BR, BS, BT, BU, mL, BV, BW int32
	var mM, mN, mO, mP, mQ, BX, BY, BZ, cl, B0, mR, mS, B1, B2, B3, mT int32
	var mU, mV, mW, B4, B5, bl, B6, B7, cm, mX, B8, B9, c3, aa, mY, mZ int32
	var m0, m1, m2, m3, m4, e5, ab, m5, m6, m7, aE, m8, gl, m9, Ca, Cb int32
	var J, na, Cc, Cd, nb, nc, gm, dK, Ce, Cf, Cg, Ch, bm, Ci, Cj, Ck int32
	var Cl, nd, Cm, Cn, ne, nf, ng, nh, gn, dL, Co, Cp, Cq, Cr, bn, Cs int32
	var Ct, Cu, Cv, ni, Cw, Cx, nj, nk, nl, nm, Cy, Cz, cn, CA, nn, no int32
	var CB, CC, CD, np, nq, nr, ns, nt, nu, nv, nw, CE, CF, bo, gp, CG int32
	var CH, co, nx, ny, nz, nA, CI, CJ, c4, af, nB, nC, nD, nE, nF, nG int32
	var nH, e6, ac, nI, nJ, gq, aF, gr, nK, CK, CL, K, nL, CM, CN, nM int32
	var nN, nO, dM, CO, CP, CQ, CR, bp, CS, CT, CU, CV, nP, CW, CX, nQ int32
	var nR, nS, nT, nU, dN, CY, CZ, C0, C1, bq, C2, C3, C4, C5, nV, C6 int32
	var C7, nW, nX, nY, nZ, C8, C9, cp, Da, n0, n1, Db, Dc, Dd, n2, n3 int32
	var n4, n5, n6, n7, n8, n9, dO, oa, De, Df, Dg, Dh, cq, Di, ob, Dj int32
	var Dk, Dl, oc, od, dP, oe, Dm, Dn, Do, Dp, cr, Dq, of, Dr, Ds, Dt int32
	var og, oh, Du, Dv, c5, ag, oi, oj, ok, L, ol, om, on, gs, ah, gt int32
	var oo, Dw, Dx, u, op, Dy, Dz, oq, or, gu, os, dQ, DA, DB, DC, DD int32
	var br, DE, DF, DG, DH, ot, DI, DJ, ou, ov, ow, gv, ox, dR, DK, DL int32
	var DM, DN, bs, DO, DP, DQ, DR, oy, DS, DT, oz, oA, oB, gw, oC, dS int32
	var DU, DV, DW, DX, bt, DY, DZ, D0, D1, oD, D2, D3, oE, oF, oG, oH int32
	var D4, D5, cs, e7, e8, e9, fa, oI, D6, oJ, D7, D8, D9, oK, oL, oM int32
	var oN, oO, oP, oQ, oR, Ea, Eb, c6, oS, gx, ai, oT, oU, oV, N, oW int32
	var oX, gy, dT, aj, gz, oY, Ec, Ed, v, oZ, Ee, Ef, o0, o1, gA, dU int32
	var Eg, Eh, Ei, Ej, bu, Ek, El, Em, En, o2, Eo, Ep, o3, o4, o5, o6 int32
	var dV, Eq, Er, Es, Et, bv, Eu, Ev, Ew, Ex, o7, Ey, Ez, o8, o9, pa int32
	var pb, dW, EA, EB, EC, ED, bw, EE, EF, EG, EH, pc, EI, EJ, pd, pe int32
	var pf, EK, EL, ct, EM, pg, EN, EO, EP, ph, pi, pj, pk, pl, pm, pn int32
	var po, EQ, ER, c7, gB, pp, ak, pq, pr, ps, G, pt, pu, ad, pv, fb int32
	var pw, px, ES, p, py, ET, EU, pz, pA, EV, EW, EX, pB, EY, EZ, E0 int32
	var E1, pC, pD, gC, dX, E2, E3, E4, E5, bx, E6, E7, E8, E9, pE, Fa int32
	var Fb, pF, pG, pH, gD, dY, Fc, Fd, Fe, Ff, by, Fg, Fh, Fi, Fj, pI int32
	var Fk, Fl, pJ, pK, pL, gE, dZ, Fm, Fn, Fo, Fp, bz, Fq, Fr, Fs, Ft int32
	var pM, Fu, Fv, pN, pO, pP, Fw, Fx, cu, Fy, pQ, Fz, FA, FB, pR, pS int32
	var pT, pU, pV, pW, pX, pY, FC, FD, c8, al, pZ, p0, p1, fc, aG, p2 int32
	var p3, gF, aX, gG, p4, FE, FF, aR, FG, FH, p5, p6, FI, FJ, p7, p8 int32
	var p9, FK, FL, qa, gH, FM, FN, cv, FO, qb, qc, FP, FQ, FR, qd, qe int32
	var qf, qg, qh, qi, qj, qk, FS, FT, c9, am, ql, qm, qn, aH, qo, qp int32
	var qq, gI, aY, gJ, qr, FU, FV, aS, qs, FW, FX, qt, qu, FY, FZ, qv int32
	var qw, qx, F0, F1, qy, gK, qz, F2, F3, cw, F4, qA, F5, F6, F7, qB int32
	var qC, qD, qE, qF, qG, qH, qI, F8, F9, da, qJ, gL, an, qK, qL, qM int32
	var O, qN, qO, gM, d0, ao, gN, qP, Ga, Gb, w, qQ, Gc, Gd, qR, qS int32
	var gO, d1, Ge, Gf, Gg, Gh, bA, Gi, Gj, Gk, Gl, qT, Gm, Gn, qU, qV int32
	var qW, gP, d2, Go, Gp, Gq, Gr, bB, Gs, Gt, Gu, Gv, qX, Gw, Gx, qY int32
	var qZ, q0, gQ, d3, Gy, Gz, GA, GB, bC, GC, GD, GE, GF, q1, GG, GH int32
	var q2, q3, q4, GI, GJ, cx, GK, q5, GL, GM, GN, q6, q7, q8, q9, ra int32
	var rb, rc, rd, gR, d4, GO, GP, GQ, GR, cy, GS, re, GT, GU, GV, rf int32
	var rg, GW, GX, db, rh, ri, GY, GZ, G2, rj, rk, rl, fd, G4, rm, Ha int32
	var Hb, k, gS, d5, Hc, rn, Hd, He, Hf, dc, Hg, ro, Hh, Hi, cz, rp int32
	var rq, Hj, Hk, Hl, rr, Hm, Hn, rs, rt, ru, rv, fe, rw, d6, Ho, Hp int32
	var Hq, Hr, bD, Hs, Ht, Hu, Hv, rx, Hw, Hx, ry, rz, rA, rB, ff, rC int32
	var d7, Hy, Hz, HA, HB, bE, HC, HD, HE, HF, rD, HG, HH, rE, rF, rG int32
	var rH, fg, rI, d8, HI, HJ, HK, HL, bF, HM, HN, HO, HP, rJ, HQ, HR int32
	var rK, rL, rM, rN, fh, rO, d9, HS, HT, HU, HV, bG, HW, HX, HY, HZ int32
	var rP, H0, H1, rQ, rR, rS, rT, fi, rU, ea, H2, H3, H4, H5, bH, H6 int32
	var H7, H8, H9, rV, Ia, Ib, rW, rX, rY, rZ, fj, r0, eb, Ic, Id, Ie int32
	var If, a4, Ig, Ih, gT, r1, Ii, Ij, Ik, r2, Il, Im, r3, r4, r5, r6 int32
	var r7, In, Io, r8, Ip, cA, Iq, r9, sa, Ir, Is, It, sb, sc, sd, se int32
	var Iu, Iv, cB, gU, sf, Iw, Ix, dd, ap, sg, sh, si, sj, sk, sl, aT int32
	var sm, sn, gV, ec, a5, gW, so, Iy, Iz, ae, sp, IA, IB, sq, sr, gX int32
	var ed, IC, ID, IE, IF, bI, IG, IH, II, IJ, ss, IK, IL, st, su, sv int32
	var gY, ee, IM, IN, IO, IP, bJ, IQ, IR, IS, IT, sw, IU, IV, sx, sy int32
	var sz, gZ, ef, IW, IX, IY, IZ, bK, I0, I1, I2, I3, sA, I4, I5, sB int32
	var sC, sD, I6, I7, cC, I8, sE, I9, Ja, Jb, bL, bM, sF, sG, sH, sI int32
	var sJ, sK, sL, sM, Jc, Jd, cD, g0, sN, Je, Jf, de, aq, sO, sP, sQ int32
	var sR, sS, sT, aZ, sU, sV, sW, sX, fk, bN, sY, g1, sZ, Jg, Jh, o int32
	var s0, Ji, Jj, s1, s2, s3, s4, g2, eg, Jk, Jl, Jm, Jn, df, Jo, s5 int32
	var Jp, Jq, cE, s6, s7, Jr, Js, Jt, s8, Ju, Jv, s9, ta, tb, tc, eh int32
	var Jw, Jx, Jy, Jz, bO, JA, JB, JC, JD, td, JE, JF, te, tf, tg, g3 int32
	var ei, JG, JH, JI, JJ, bP, JK, JL, JM, JN, th, JO, JP, ti, tj, tk int32
	var g4, ej, JQ, JR, JS, JT, bQ, JU, JV, JW, JX, tl, JY, JZ, tm, tn int32
	var to, tp, ek, J0, J1, J2, J3, bR, J4, J5, J6, J7, tq, J8, J9, tr int32
	var ts, tt, tu, el, Ka, Kb, Kc, Kd, bS, Ke, Kf, Kg, Kh, tv, Ki, Kj int32
	var tw, tx, ty, tz, em, Kk, Kl, Km, Kn, bT, Ko, Kp, Kq, Kr, tA, Ks int32
	var Kt, tB, tC, tD, Ku, Kv, cF, Kw, tE, Kx, Ky, Kz, tF, tG, tH, tI int32
	var tJ, tK, tL, tM, KA, KB, cG, g5, tN, KC, KD, dg, ar, tO, tP, tQ int32
	var tR, tS, tT, aU, tU, tV, g6, en, a6, g7, tW, KE, KF, y, tX, KG int32
	var KH, tY, tZ, g8, eo, KI, KJ, KK, KL, a7, KM, KN, g9, t0, KO, KP int32
	var KQ, t1, KR, KS, t2, t3, t4, ha, ep, KT, KU, KV, KW, bU, KX, KY int32
	var KZ, K0, t5, K1, K2, t6, t7, t8, hb, eq, K3, K4, K5, K6, bV, K7 int32
	var K8, K9, La, t9, Lb, Lc, ua, ub, uc, ud, er, Ld, Le, Lf, Lg, bW int32
	var Lh, Li, Lj, Lk, ue, Ll, Lm, uf, ug, uh, ui, es, Ln, Lo, Lp, Lq int32
	var bX, Lr, Ls, Lt, Lu, uj, Lv, Lw, uk, ul, um, Lx, Ly, cH, Lz, un int32
	var LA, LB, LC, uo, up, uq, ur, us, ut, uu, uv, LD, LE, dh, hc, uw int32
	var as, ux, uy, uz, P, uA, uB, at, fl, hd, uC, LF, LG, x, uD, LH int32
	var LI, uE, uF, he, et, LJ, LK, LL, LM, bY, LN, LO, LP, LQ, uG, LR int32
	var LS, uH, uI, uJ, hf, eu, LT, LU, LV, LW, bZ, LX, LY, LZ, L0, uK int32
	var L3, L5, uL, uM, uN, hg, ev, L7, Ma, Mb, Mc, b0, Md, Me, Mf, Mg int32
	var uO, Mh, Mi, uP, uQ, uR, Mj, Mk, cI, Ml, uS, Mm, Mn, Mo, uT, uU int32
	var uV, uW, uX, uY, uZ, u0, di, u1, u2, Mp, Mq, Mr, u3, u4, aV, aW int32
	var u5, au, av, u6, u7, u8, u9, va, hh, fm, vb, vc, hi, vd, hj, hk int32
	var hl, hm, ve, vf, hn, vg, vh, vi, vj, vk, vl, ho, vm, hp, vn, fn int32
	var fo, fp, fq, fr, vo, dj, dk, dl, vp, ew, ex, fs, ft, fu, vq, hq int32
	var hr, hs, ht, vr, vs, vt, vu, Q, R, S, T, U, vv, vw, hu, hv int32
	var hw, hx, aw, ax, ay, az, aA, vx, dm, dn, do, dp, vy, dq, dr, vz int32
	var a0, a1, a2, a3, vA, aI, aJ, aK, aL, aM, aN, aO, vB, b, c, d int32
	var e, f, g, vC, vD, ey, z, A, B, C, r, D, E, vE, vF, hy int32
	var hz, hA, hB, hC, hD, ez, eA, eB, eC, eD, eE, vG, vH, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, vI, vJ, cJ, eP, eQ, cK, vK, vL, vM int32
	var vN, cL, cM, vO, vP, vQ, Ms, Mt, Mu, hE, hF, vR, vS, vT, vU, i int32
	var j, Mv, vV, Mw, Mx, hG, vW, fv, My, vX, vY, Mz, MA, MB, MC, MD int32
	var ME, vZ, hH int32
	var MF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v9, yT, y9, zj, zr, zU, Aa, Ak, As, AH, AR, AZ, Be, Bo, Bw, BH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BR, B0, Ci, Cs, CA, CS, C2, Da, Di, Dq, DE, DO, DY, D6, Ek, Eu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = EE, EM, E6, Fg, Fq, Fy, FO, F4, Gi, Gs, GC, GK, GS, Hg, Hs, HC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = HM, HW, H6, Ig, Iq, IG, IQ, I0, I8, Jo, JA, JK, JU, J4, Ke, Ko
	_, _, _, _, _, _, _, _, _, _, _ = Kw, KM, KX, K7, Lh, Lr, Lz, LN, LX, Md, Ml
	v0 = m.G0
	h = v0 - 256
	m.G0 = h
	v1 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[0])))
	if hI == 0 {
		goto dv
	}
	if hI != l0 {
		goto dw
	}
	hH = 0
F:
	m.G0 = h + 256
	return hH
dv:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hJ {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hJ + 1
dx:
	hK = m.G1
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[0]))) = l0
	eR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[1]))) = eR
	fw = 0
	if eR != 0 {
		goto dy
	}
	i = fw
	j = 1
b:
	Mv = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[0])))
	if vV == 0 {
		goto dz
	}
	Mw = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[1])))
	if i^1|base.B2i32(Mx == 0) != 0 {
		fv = vV
		goto dA
	}
	hG = m.G1
	Fn6817(m, hG+75322, j, hG+2180)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[0])))
	if vW == 0 {
		goto l
	}
	fv = vW
dA:
	My = m.G1
	*(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[0]))) = 0
	vX = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < vX {
		goto l
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = vY
	if vY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
l:
	MD = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[0])))
	if ME != 0 {
		goto dB
	}
	vZ = -1
dC:
	hH = vZ
	goto F
dw:
	v2 = m.G1
	v3 = m.G6
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	m.Env.PyErr_SetString(m, v4, v2+97814)
	a = m.M
	hH = -1
	goto F
dy:
	hL = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < hL {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = hL + 1
dD:
	hM = m.G1
	hN = m.Env.PyImport_AddModuleRef(m, hM+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[2]))) = hN
	if hN == 0 {
		i = fw
		j = 1
		goto b
	}
	hO = m.G1
	hP = m.Env.PyImport_AddModuleRef(m, hO+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[3]))) = hP
	if hP == 0 {
		i = fw
		j = 1
		goto b
	}
	hQ = 0
	fx = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[0])))
	v6 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[2])))
	v7 = m.Env.PyObject_SetAttrString(m, v5, fx+83040, v6)
	a = m.M
	if !(hQ <= v7) {
		i = hQ
		j = 1
		goto b
	}
	v8 = m.G7
	fy = *(*int32)(unsafe.Add(a, uint32(v8)))
	if fy&-65536 == 51314688 {
		goto dE
	}
	hR = 16
	*(*int32)(unsafe.Add(a, uint32(h+32))) = int32(uint32(fy) >> 24)
	*(*int32)(unsafe.Add(a, uint32(h+36))) = int32(uint32(fy)>>(uint(hR)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 64424509443
	fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = fz + 75327
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = fz + 50801
	hS = h + 48
	v9 = m.Env.PyOS_snprintf(m, hS, int32(200), fz+74492, h+hR)
	a = m.M
	hT = 1
	fA = 0
	wa = m.Env.PyErr_WarnEx(m, fA, hS, hT)
	a = m.M
	if wa < fA {
		i = fA
		j = hT
		goto b
	}
dE:
	hU = 0
	wb = m.G1
	hV = m.Env.PyTuple_New(m, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[4]))) = hV
	if hV == 0 {
		i = hU
		j = 1
		goto b
	}
	hW = 0
	hX = m.G1
	hY = m.Env.PyBytes_FromStringAndSize(m, hX+98896, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[5]))) = hY
	if hY == 0 {
		i = hW
		j = 1
		goto b
	}
	hZ = 0
	h0 = m.G1
	h1 = m.Env.PyUnicode_FromStringAndSize(m, h0+98896, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[6]))) = h1
	if h1 == 0 {
		i = hZ
		j = 1
		goto b
	}
	fB = 0
	aP = m.Env.PyBytes_FromStringAndSize(m, fB, int32(8949))
	a = m.M
	if aP == fB {
		i = fB
		j = 1
		goto b
	}
	ds = aP + 16
	h2 = 0
	h3 = h2
	fC = h2
dF:
	wc = m.G1
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(wc+449392+fC))))
	cN = h3
	eS = wd | 65280
	b1 = fC + 1
dG:
	if eS&1 == 0 {
		goto dH
	}
	we = m.G1
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(we+449392+b1))))
	*(*uint8)(unsafe.Add(a, uint32(ds+cN))) = uint8(wf)
	h4 = 1
	eU = cN + h4
	eV = b1 + h4
dI:
	if 8949 <= uint32(eU) {
		goto dJ
	}
	if eS&512 == 0 {
		h3 = eU
		fC = eV
		goto dF
	}
	cN = eU
	eS = int32(uint32(eS) >> 1)
	b1 = eV
	goto dG
dJ:
	if eV != 4414 {
		goto dK
	}
	fH = 0
	fI = fH
	eW = fH
	fJ = fH
dL:
	wj = m.G1
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(wj+448112+eW))))
	h8 = wk & 511
	h9 = 0
	eX = m.Env.PyUnicode_DecodeUTF8(m, ds+fI, h8, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = eX
	if eX == h9 {
		eY = eX
		goto G
	}
	if uint32(fJ) < 31 {
		eY = eX
		goto G
	}
	m.Env.PyUnicode_InternInPlace(m, h+48)
	a = m.M
	wl = *(*int32)(unsafe.Add(a, uint32(h)+48))
	eY = wl
G:
	if eY != 0 {
		goto dM
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ia {
		goto v
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ib
	if ib != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
v:
	i = 0
	j = 1
	goto b
dH:
	h5 = b1 + 2
	wg = m.G1
	h6 = wg + 449392 + b1
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(h6))))
	fD = h7 & 255
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(h6+1))))
	if h7 <= -1 {
		goto dN
	}
	fE = h5
	eT = dt
	fF = fD
H:
	fG = eT + 3
	if fG == 0 {
		goto dO
	}
	base.MemoryCopy(m, ds+cN, ds+(cN-(fF+eT))+-3, fG)
dO:
	eU = fG + cN
	eV = fE
	goto dI
dN:
	if !(base.I32_extend8_s(dt) < 0) {
		fE = h5
		eT = dt & 31
		fF = dt<<2&384 + fD
		goto H
	}
	wh = m.G1
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(wh+449392+b1+2))))
	fE = b1 + 3
	eT = wi
	fF = dt<<7&16256 + fD
	goto H
I:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	i = vT
	j = vU
	goto b
dK:
	Ms = m.G1
	Mt = m.G6
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	m.Env.PyErr_SetString(m, Mu, Ms+73750)
	a = m.M
	hE = 1
	hF = 0
	vR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < vR {
		i = hF
		j = hE
		goto b
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = vS
	if vS != 0 {
		i = hF
		j = hE
		goto b
	}
	vT = hF
	vU = hE
	goto I
dP:
	fK = ic
	eZ = -192
dQ:
	ie = m.G1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie+449200+eZ+192))))
	ih = m.Env.PyBytes_FromStringAndSize(m, ds+fK, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ie+825892+eZ+1904))) = ih
	if ih != 0 {
		goto dR
	}
	fL = 1
	fM = 0
	ii = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ii {
		i = fM
		j = fL
		goto b
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ij
	if ij == 0 {
		vT = fM
		vU = fL
		goto I
	}
	i = fM
	j = fL
	goto b
dM:
	wm = m.G1
	*(*int32)(unsafe.Add(a, uint32(wm+825892+eW+628))) = eY
	ic = fI + h8
	id = fJ + 1
	if id != 271 {
		fI = ic
		eW = eW + 4
		fJ = id
		goto dL
	}
	goto dP
dS:
	il = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < il {
		goto J
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = im
	if im != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
J:
	fN = 628
dT:
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn+825892+fN)))
	wp = m.Env.PyObject_Hash(m, wo)
	a = m.M
	if wp == -1 {
		goto v
	}
	in = fN + 4
	if in != 1904 {
		fN = in
		goto dT
	}
	wq = m.G8
	*(*int32)(unsafe.Add(a, uint32(h))) = wq
	io = 1
	du = m.Env.PyTuple_Pack(m, io, h)
	a = m.M
	if du == 0 {
		goto dU
	}
	ip = m.G1
	iq = Fn6774(m, 0, ip+719088, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[7]))) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ir {
		fO = iq
		goto dV
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = is
	if is != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
dW:
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[7])))
	fO = ws
dV:
	if fO != 0 {
		it = fO
		goto K
	}
dU:
	wt = m.Env.PyErr_Occurred(m)
	a = m.M
	if wt == 0 {
		goto dX
	}
	i = io
	j = 1
	goto b
dR:
	ik = eZ + 4
	if ik != 0 {
		fK = fK + ig
		eZ = ik
		goto dQ
	}
	goto dS
K:
	iu = m.G1
	iv = 0
	iw = Fn6774(m, it, iu+719176, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[8]))) = iw
	if iw == iv {
		goto dY
	}
	ix = m.G1
	iy = 0
	iz = Fn6774(m, iy, ix+719196, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[9]))) = iz
	if iz != 0 {
		goto dZ
	}
dY:
	ww = m.Env.PyErr_Occurred(m)
	a = m.M
	if ww != 0 {
		goto c
	}
dZ:
	wx = m.Env.PyErr_Occurred(m)
	a = m.M
	if wx != 0 {
		goto c
	}
	fP = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[7])))
	iA = Fn6774(m, wy, fP+719760, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[10]))) = iA
	if iA != 0 {
		goto d0
	}
	wz = m.Env.PyErr_Occurred(m)
	a = m.M
	if wz != 0 {
		goto c
	}
d0:
	wA = m.Env.PyErr_Occurred(m)
	a = m.M
	if wA != 0 {
		goto c
	}
	wB = m.Env.PyErr_Occurred(m)
	a = m.M
	if wB != 0 {
		goto c
	}
	iB = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if iB == 0 {
		goto r
	}
	wC = m.G1
	dv = m.Env.PyUnicode_FromStringAndSize(m, wC+89535, int32(9))
	a = m.M
	if dv == 0 {
		goto r
	}
	dw = m.Env.PyObject_GetItem(m, iB, dv)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < iC {
		goto L
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = iD
	if iD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
L:
	if dw == 0 {
		goto r
	}
	iE = m.Env.PyObject_IsTrue(m, dw)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iF {
		goto M
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = iG
	if iG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
M:
	if iE == -1 {
		goto r
	}
	wD = m.G1
	*(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[11]))) = iE
d1:
	fQ = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[7])))
	iI = 0
	iJ = Fn6774(m, wG, fQ+720164, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[12]))) = iJ
	if iJ == iI {
		goto w
	}
	iK = m.G1
	fR = 0
	iL = Fn6774(m, fR, iK+720184, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[13]))) = iL
	if iL == fR {
		goto w
	}
	iM = m.G1
	fS = 0
	iN = Fn6774(m, fS, iM+720204, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[14]))) = iN
	if iN == fS {
		goto w
	}
	iO = m.G1
	iP = 0
	iQ = Fn6774(m, iP, iO+720224, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[15]))) = iQ
	if iQ != 0 {
		goto d2
	}
w:
	wH = m.Env.PyErr_Occurred(m)
	a = m.M
	if wH != 0 {
		goto c
	}
d2:
	wI = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[16])))
	if wJ == 0 {
		goto d3
	}
	fT = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[0])))
	wL = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[17])))
	wM = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[18])))
	wN = m.Env.PyObject_SetAttr(m, wK, wL, wM)
	a = m.M
	if wN < 0 {
		goto c
	}
d3:
	fU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if fU == 0 {
		goto c
	}
	wO = m.G1
	wP = m.Env.PyDict_GetItemString(m, fU, wO+75327)
	a = m.M
	if wP != 0 {
		goto d4
	}
	iR = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[0])))
	wR = m.Env.PyDict_SetItemString(m, fU, iR+75327, wQ)
	a = m.M
	if wR < 0 {
		goto c
	}
d4:
	wS = Fn6775(m)
	a = m.M
	if wS < 0 {
		goto c
	}
	wT = Fn6776(m)
	a = m.M
	if wT < 0 {
		goto c
	}
	wU = Fn6777(m)
	a = m.M
	if wU < 0 {
		goto c
	}
	wV = Fn6778(m)
	a = m.M
	if wV < 0 {
		goto c
	}
	wW = Fn6779(m)
	a = m.M
	if wW < 0 {
		goto c
	}
	wX = Fn6780(m)
	a = m.M
	if wX < 0 {
		goto c
	}
	wY = Fn6781(m)
	a = m.M
	if wY < 0 {
		goto c
	}
	wZ = Fn6782(m)
	a = m.M
	if wZ < 0 {
		goto c
	}
	w0 = Fn6783(m)
	a = m.M
	if w0 < 0 {
		goto c
	}
	w1 = Fn6784(m)
	a = m.M
	if w1 < 0 {
		goto c
	}
	w2 = Fn6785(m)
	a = m.M
	if w2 < 0 {
		goto c
	}
	w3 = Fn6786(m)
	a = m.M
	if w3 < 0 {
		goto c
	}
	w4 = Fn6787(m)
	a = m.M
	if w4 < 0 {
		goto c
	}
	w5 = Fn6788(m)
	a = m.M
	if w5 < 0 {
		goto c
	}
	w6 = Fn6789(m)
	a = m.M
	if w6 < 0 {
		goto c
	}
	w7 = Fn6790(m)
	a = m.M
	if w7 < 0 {
		goto c
	}
	w8 = Fn6791(m)
	a = m.M
	if w8 < 0 {
		goto c
	}
	w9 = Fn6792(m)
	a = m.M
	if w9 < 0 {
		goto c
	}
	xa = Fn6793(m)
	a = m.M
	if xa < 0 {
		goto c
	}
	xb = Fn6794(m)
	a = m.M
	if xb < 0 {
		goto c
	}
	xc = Fn6795(m)
	a = m.M
	if xc < 0 {
		goto c
	}
	xd = Fn6796(m)
	a = m.M
	if xd < 0 {
		goto c
	}
	xe = Fn6797(m)
	a = m.M
	if xe < 0 {
		goto c
	}
	xf = Fn6798(m)
	a = m.M
	if xf < 0 {
		goto c
	}
	xg = Fn6799(m)
	a = m.M
	if xg < 0 {
		goto c
	}
	xh = Fn6800(m)
	a = m.M
	if xh < 0 {
		goto c
	}
	xi = Fn6801(m)
	a = m.M
	if xi < 0 {
		goto c
	}
	xj = Fn6802(m)
	a = m.M
	if xj < 0 {
		goto c
	}
	xk = Fn6803(m)
	a = m.M
	if xk < 0 {
		goto c
	}
	xl = Fn6804(m)
	a = m.M
	if xl < 0 {
		goto c
	}
	xm = Fn6805(m)
	a = m.M
	if xm < 0 {
		goto c
	}
	a8 = 1
	xn = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[19])))
	iS = 0
	cO = Fn6806(m, xo, iS, iS)
	a = m.M
	if cO != 0 {
		goto d5
	}
	i = a8
	j = 3
	goto b
dX:
	wu = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[7])))
	it = wv
	goto K
c:
	vQ = 1
	i = vQ
	j = vQ
	goto b
r:
	iH = 1
	wE = m.G1
	*(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[11]))) = iH
	wF = m.Env.PyErr_Occurred(m)
	a = m.M
	if wF == 0 {
		goto d1
	}
	i = iH
	j = 1
	goto b
d5:
	iT = 0
	iU = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[1])))
	xq = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[19])))
	xr = m.Env.PyDict_SetItem(m, xp, xq, cO)
	a = m.M
	if iT <= xr {
		goto d6
	}
	aL = cO
	aM = 3
	aN = iT
	aO = 0
i:
	vB = 0
	b = aL
	c = aM
	d = aN
	e = vB
	f = vB
	g = aO
a:
	vC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < vC {
		goto N
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = vD
	if vD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	ey = 0
	if f == ey {
		hy = ey
		hz = c
		hA = d
		hB = e
		hC = g
		hD = ey
		goto d7
	}
	z = c
	A = ey
	B = d
	C = e
	r = f
	D = g
	E = ey
d:
	vE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < vE {
		goto O
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = vF
	if vF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	hy = A
	hz = z
	hA = B
	hB = C
	hC = D
	hD = E
d7:
	if hB == 0 {
		eF = hy
		eG = hz
		eH = hA
		eI = hC
		eJ = hD
		goto x
	}
	ez = hy
	eA = hz
	eB = hA
	eC = hB
	eD = hC
	eE = hD
P:
	vG = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < vG {
		eF = ez
		eG = eA
		eH = eB
		eI = eD
		eJ = eE
		goto x
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = vH
	if vH != 0 {
		eF = ez
		eG = eA
		eH = eB
		eI = eD
		eJ = eE
		goto x
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
	eF = ez
	eG = eA
	eH = eB
	eI = eD
	eJ = eE
x:
	if eI == 0 {
		cJ = eF
		eP = eG
		eQ = eH
		cK = eJ
		goto y
	}
	eK = eF
	eL = eG
	eM = eH
	eN = eI
	eO = eJ
Q:
	vI = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < vI {
		cJ = eK
		eP = eL
		eQ = eM
		cK = eO
		goto y
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = vJ
	if vJ != 0 {
		cJ = eK
		eP = eL
		eQ = eM
		cK = eO
		goto y
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
	cJ = eK
	eP = eL
	eQ = eM
	cK = eO
y:
	if cK == 0 {
		goto z
	}
	vK = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < vK {
		goto z
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = vL
	if vL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
z:
	if cJ == 0 {
		goto A
	}
	vM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < vM {
		goto A
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = vN
	if vN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
A:
	if eQ == 0 {
		i = a8
		j = eP
		goto b
	}
	cL = eP
	cM = eQ
s:
	vO = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < vO {
		i = a8
		j = cL
		goto b
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = vP
	if vP != 0 {
		i = a8
		j = cL
		goto b
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	i = a8
	j = cL
	goto b
d6:
	iV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < iV {
		goto R
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = iW
	if iW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
R:
	fV = 0
	xs = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[20])))
	cP = Fn6806(m, xt, fV, fV)
	a = m.M
	if cP == 0 {
		i = a8
		j = 4
		goto b
	}
	iX = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[1])))
	xv = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[20])))
	xw = m.Env.PyDict_SetItem(m, xu, xv, cP)
	a = m.M
	if !(0 <= xw) {
		aL = cP
		aM = 4
		aN = fV
		aO = 0
		goto i
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < iY {
		goto S
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = iZ
	if iZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
S:
	fW = 0
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[21])))
	cQ = Fn6806(m, xy, fW, fW)
	a = m.M
	if cQ == 0 {
		i = a8
		j = 5
		goto b
	}
	i0 = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[1])))
	xA = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[21])))
	xB = m.Env.PyDict_SetItem(m, xz, xA, cQ)
	a = m.M
	if !(0 <= xB) {
		aL = cQ
		aM = 5
		aN = fW
		aO = 0
		goto i
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < i1 {
		goto T
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = i2
	if i2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
T:
	e0 = 0
	xC = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[22])))
	cR = Fn6806(m, xD, e0, e0)
	a = m.M
	if cR == 0 {
		i = a8
		j = 6
		goto b
	}
	i3 = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[1])))
	xF = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[22])))
	xG = m.Env.PyDict_SetItem(m, xE, xF, cR)
	a = m.M
	if !(0 <= xG) {
		aL = cR
		aM = 6
		aN = e0
		aO = 0
		goto i
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < i4 {
		goto U
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = i5
	if i5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
U:
	i6 = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = xH
	xI = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[24])))
	b2 = Fn6806(m, xI, h+48, 1)
	a = m.M
	if b2 == 0 {
		i = 1
		j = 7
		goto b
	}
	i7 = 7
	xJ = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[23])))
	cS = Fn6807(m, b2, i8)
	a = m.M
	if cS == 0 {
		aI = b2
		aJ = i7
		aK = e0
		goto h
	}
	i9 = 0
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[1])))
	xM = m.Env.PyDict_SetItem(m, xL, i8, cS)
	a = m.M
	if xM < i9 {
		a0 = b2
		a1 = i7
		a2 = cS
		a3 = i9
		goto j
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ja {
		goto V
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jb
	if jb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
V:
	jc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jc {
		goto W
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jd
	if jd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
W:
	je = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = xN
	xO = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[26])))
	b3 = Fn6806(m, xO, h+48, 1)
	a = m.M
	if b3 != 0 {
		goto d8
	}
	i = 1
	j = 8
	goto b
h:
	aL = aI
	aM = aJ
	aN = aK
	aO = 0
	goto i
j:
	vA = 0
	b = a0
	c = a1
	d = vA
	e = vA
	f = a2
	g = a3
	goto a
d8:
	jf = 8
	xP = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[25])))
	cT = Fn6807(m, b3, jg)
	a = m.M
	if cT == 0 {
		dq = b3
		dr = jf
		goto n
	}
	jh = 0
	xQ = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[1])))
	xS = m.Env.PyDict_SetItem(m, xR, jg, cT)
	a = m.M
	if xS < jh {
		a0 = b3
		a1 = jf
		a2 = cT
		a3 = jh
		goto j
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ji {
		goto X
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = jj
	if jj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
X:
	jk = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jk {
		goto Y
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jl
	if jl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
Y:
	fX = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = xT
	MF = *(*int64)(unsafe.Add(a, uint32(fX)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = MF
	xU = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[29])))
	aQ = Fn6806(m, xU, h+48, 3)
	a = m.M
	if aQ != 0 {
		goto d9
	}
	i = 1
	j = 9
	goto b
n:
	vz = 0
	aL = dq
	aM = dr
	aN = vz
	aO = vz
	goto i
d9:
	fY = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[30])))
	xW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[28])))
	fZ = 9
	xX = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[27])))
	cU = Fn6807(m, aQ, xX)
	a = m.M
	if cU == 0 {
		dq = aQ
		dr = fZ
		goto n
	}
	jm = 0
	jn = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[1])))
	xZ = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[31])))
	x0 = m.Env.PyDict_SetItem(m, xY, xZ, cU)
	a = m.M
	if jm <= x0 {
		goto ea
	}
	e7 = aQ
	e8 = 10
	e9 = jm
	fa = cU
B:
	oI = 0
	b = e7
	c = e8
	d = e9
	e = oI
	f = fa
	g = oI
	goto a
o:
	vy = 0
	b = dm
	c = dn
	d = do
	e = dp
	f = vy
	g = vy
	goto a
f:
	vx = 0
	z = aw
	A = vx
	B = vx
	C = ax
	r = ay
	D = az
	E = aA
	goto d
C:
	aw = hu
	ax = hv
	ay = hw
	az = hx
	aA = 0
	goto f
Z:
	z = 51
	A = 0
	B = n
	C = vw
	r = F
	D = t
	E = 0
	goto d
e:
	vv = 0
	z = Q
	A = vv
	B = R
	C = S
	r = T
	D = U
	E = vv
	goto d
aa:
	z = 59
	A = 0
	B = n
	C = vt
	r = F
	D = t
	E = vu
	goto d
ab:
	z = 59
	A = vr
	B = n
	C = 0
	r = F
	D = t
	E = vs
	goto d
D:
	Q = hq
	R = hr
	S = 0
	T = hs
	U = ht
	goto e
t:
	vq = 0
	eK = vq
	eL = fs
	eM = vq
	eN = ft
	eO = fu
	goto Q
q:
	fs = ew
	ft = ex
	fu = 0
	goto t
p:
	vp = 0
	aw = dj
	ax = vp
	ay = dk
	az = dl
	aA = vp
	goto f
u:
	vo = 0
	z = fn
	A = vo
	B = fo
	C = vo
	r = fp
	D = fq
	E = fr
	goto d
ac:
	aL = hp
	aM = vn
	aN = 0
	aO = hp
	goto i
ad:
	vm = 0
	eK = vm
	eL = vl
	eM = ho
	eN = ho
	eO = vm
	goto Q
ae:
	aw = vh
	ax = 0
	ay = vi
	az = vj
	aA = vk
	goto f
eb:
	D6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	oJ = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[1])))
	D8 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[32])))
	D9 = m.Env.PyDict_SetItem(m, D7, D8, cs)
	a = m.M
	if 0 <= D9 {
		goto ec
	}
	b = u
	c = oH
	d = ah
	e = 0
	f = L
	g = cs
	goto a
ea:
	jo = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < jo {
		goto af
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = jp
	if jp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
af:
	cV = Fn6807(m, aQ, xW)
	a = m.M
	if cV == 0 {
		dq = aQ
		dr = fZ
		goto n
	}
	jq = 0
	jr = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[1])))
	x2 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[33])))
	x3 = m.Env.PyDict_SetItem(m, x1, x2, cV)
	a = m.M
	if !(jq <= x3) {
		e7 = aQ
		e8 = 11
		e9 = jq
		fa = cV
		goto B
	}
	js = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < js {
		goto ag
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = jt
	if jt != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ag:
	cW = Fn6807(m, aQ, xV)
	a = m.M
	if cW == 0 {
		dq = aQ
		dr = fZ
		goto n
	}
	ju = 0
	jv = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	x5 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[34])))
	x6 = m.Env.PyDict_SetItem(m, x4, x5, cW)
	a = m.M
	if !(ju <= x6) {
		e7 = aQ
		e8 = 12
		e9 = ju
		fa = cW
		goto B
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jw {
		goto ah
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = jx
	if jx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ah:
	jy = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jy {
		goto ai
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jz
	if jz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ai:
	jA = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = x7
	x8 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[36])))
	b4 = Fn6806(m, x8, h+48, 1)
	a = m.M
	if b4 == 0 {
		i = 1
		j = 14
		goto b
	}
	jB = 14
	x9 = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[35])))
	cX = Fn6807(m, b4, jC)
	a = m.M
	if cX == 0 {
		dq = b4
		dr = jB
		goto n
	}
	jD = 0
	ya = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[1])))
	yc = m.Env.PyDict_SetItem(m, yb, jC, cX)
	a = m.M
	if yc < jD {
		a0 = b4
		a1 = jB
		a2 = cX
		a3 = jD
		goto j
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jE {
		goto aj
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = jF
	if jF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aj:
	jG = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jG {
		goto ak
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jH
	if jH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ak:
	aB = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = yd
	ye = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ye
	yf = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = yf
	yg = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = yg
	yh = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = yh
	yi = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = yi
	yj = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = yj
	yk = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = yk
	yl = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = yl
	ym = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = ym
	yn = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = yn
	yo = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = yo
	yp = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = yp
	yq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = yq
	cY = Fn6808(m, h+48, 14)
	a = m.M
	if cY == 0 {
		i = 1
		j = 16
		goto b
	}
	f0 = 0
	jI = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[1])))
	ys = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[50])))
	yt = m.Env.PyDict_SetItem(m, yr, ys, cY)
	a = m.M
	if !(f0 <= yt) {
		aL = cY
		aM = 16
		aN = f0
		aO = 0
		goto i
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jJ {
		goto al
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jK
	if jK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
al:
	yu = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[19])))
	a9 = Fn6809(m, yv)
	a = m.M
	if a9 == 0 {
		i = 1
		j = 23
		goto b
	}
	yw = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[51])))
	yx = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(yx)+72))
	if jM == 0 {
		goto ed
	}
	yy = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, a9, jL)
	a = m.M
	b5 = yy
ee:
	if b5 != 0 {
		goto ef
	}
	aL = a9
	aM = 23
	aN = f0
	aO = 0
	goto i
ed:
	yz = m.Env.PyObject_GetAttr(m, a9, jL)
	a = m.M
	b5 = yz
	goto ee
ef:
	jN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jN {
		goto am
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jO
	if jO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = b5
	V = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if V != 0 {
		goto eg
	}
	nx = 23
	ny = 0
	nz = b5
eh:
	nA = 0
	aw = nx
	ax = ny
	ay = nz
	az = nA
	aA = nA
	goto f
ei:
	CI = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[52])))
	c4 = Fn6809(m, CJ)
	a = m.M
	if c4 != 0 {
		goto ej
	}
	Q = 267
	R = co
	S = gp
	T = bo
	U = 0
	goto e
eg:
	jP = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jP {
		goto an
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jQ
	if jQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
an:
	jR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jR {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jR + 1
ek:
	e1 = 23
	q = Fn6810(m, V)
	a = m.M
	if q == 0 {
		f1 = 0
		b = V
		c = e1
		d = f1
		e = f1
		f = V
		g = f1
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jS {
		goto ao
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jT
	if jT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ao:
	f2 = 0
	s = Fn6811(m, q)
	a = m.M
	if s == f2 {
		dm = V
		dn = e1
		do = f2
		dp = q
		goto o
	}
	f3 = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[40])))
	yA = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[53])))
	yB = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[54])))
	l = Fn6812(m, s, q, jU, jU, yA, yB)
	a = m.M
	if l == 0 {
		b = V
		c = e1
		d = f2
		e = q
		f = s
		g = 0
		goto a
	}
	if q == V {
		goto el
	}
	yC = m.G1
	yD = m.Env.PyDict_SetItemString(m, l, yC+83216, V)
	a = m.M
	if !(0 <= yD) {
		b = V
		c = e1
		d = 0
		e = q
		f = s
		g = l
		goto a
	}
el:
	jV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jV {
		goto ap
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jW
	if jW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	yE = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[35])))
	cZ = Fn6809(m, yF)
	a = m.M
	if cZ == 0 {
		aw = 27
		ax = q
		ay = s
		az = l
		aA = 0
		goto f
	}
	b6 = Fn6813(m, cZ)
	a = m.M
	if b6 == 0 {
		b = cZ
		c = 27
		d = 0
		e = q
		f = s
		g = l
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jX {
		goto aq
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jY
	if jY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aq:
	yG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	yH = m.G9
	yI = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[55])))
	if yG != yH {
		goto em
	}
	yJ = m.Env.PyDict_SetItem(m, l, jZ, b6)
	a = m.M
	j0 = yJ
en:
	j1 = 0
	if j1 <= j0 {
		goto eo
	}
	z = 27
	A = j1
	B = 0
	C = q
	r = s
	D = l
	E = b6
	goto d
em:
	yK = m.Env.PyObject_SetItem(m, l, jZ, b6)
	a = m.M
	j0 = yK
	goto en
eo:
	j2 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < j2 {
		goto ar
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = j3
	if j3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ar:
	yL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	yM = m.G9
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[4])))
	j6 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[56])))
	if yL != yM {
		goto ep
	}
	yN = m.Env.PyDict_SetItem(m, l, j6, j5)
	a = m.M
	j7 = yN
eq:
	j8 = 0
	if j8 <= j7 {
		goto er
	}
	aw = 29
	ax = q
	ay = s
	az = l
	aA = j8
	goto f
ep:
	yO = m.Env.PyObject_SetItem(m, l, j6, j5)
	a = m.M
	j7 = yO
	goto eq
er:
	j9 = 31
	e2 = 0
	dx = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[57])))
	yQ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[53])))
	yR = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	yS = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[58])))
	ba = Fn6814(m, dx+718192, e2, yP, e2, yQ, yR, yS)
	a = m.M
	if ba == e2 {
		aw = j9
		ax = q
		ay = s
		az = l
		aA = e2
		goto f
	}
	yT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	yU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	yV = m.G9
	yW = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[59])))
	if yU != yV {
		goto es
	}
	yX = m.Env.PyDict_SetItem(m, l, ka, ba)
	a = m.M
	kb = yX
et:
	kc = 0
	if kc <= kb {
		goto eu
	}
	z = j9
	A = kc
	B = 0
	C = q
	r = s
	D = l
	E = ba
	goto d
es:
	yY = m.Env.PyObject_SetItem(m, l, ka, ba)
	a = m.M
	kb = yY
	goto et
eu:
	kd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kd {
		goto as
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ke
	if ke != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
as:
	dy = 35
	f4 = 0
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[19])))
	bb = Fn6809(m, y0)
	a = m.M
	if bb == f4 {
		aw = dy
		ax = q
		ay = s
		az = l
		aA = f4
		goto f
	}
	y1 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[60])))
	y2 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(y2)+72))
	if kg == 0 {
		goto ev
	}
	y3 = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, bb, kf)
	a = m.M
	b7 = y3
ew:
	if b7 != 0 {
		goto ex
	}
	z = dy
	A = bb
	B = 0
	C = q
	r = s
	D = l
	E = f4
	goto d
ev:
	y4 = m.Env.PyObject_GetAttr(m, bb, kf)
	a = m.M
	b7 = y4
	goto ew
ex:
	kh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kh {
		goto at
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ki
	if ki != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
at:
	f5 = 0
	dz = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[61])))
	y6 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[53])))
	y7 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[1])))
	y8 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[62])))
	c0 = Fn6814(m, dz+718208, f5, y5, f5, y6, y7, y8)
	a = m.M
	if c0 == 0 {
		z = dy
		A = 0
		B = b7
		C = q
		r = s
		D = l
		E = f5
		goto d
	}
	y9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = c0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	b8 = Fn6815(m, b7, h+52, -2147483647)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < kj {
		goto au
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = kk
	if kk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
au:
	kl = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kl {
		goto av
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = km
	if km != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
av:
	if b8 == 0 {
		hu = dy
		hv = q
		hw = s
		hx = l
		goto C
	}
	za = *(*int32)(unsafe.Add(a, uint32(l)+4))
	zb = m.G9
	zc = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[63])))
	if za != zb {
		goto ey
	}
	zd = m.Env.PyDict_SetItem(m, l, kn, b8)
	a = m.M
	ko = zd
ez:
	kp = 0
	if kp <= ko {
		goto eA
	}
	z = dy
	A = kp
	B = 0
	C = q
	r = s
	D = l
	E = b8
	goto d
ey:
	ze = m.Env.PyObject_SetItem(m, l, kn, b8)
	a = m.M
	ko = ze
	goto ez
eA:
	kq = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kq {
		goto aw
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kr
	if kr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aw:
	f6 = 40
	f7 = 0
	dA = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[64])))
	zg = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[53])))
	zh = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	zi = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[65])))
	b9 = Fn6814(m, dA+718224, 2, zf, f7, zg, zh, zi)
	a = m.M
	if b9 == 0 {
		ks = 0
		z = f6
		A = f7
		B = ks
		C = q
		r = s
		D = l
		E = ks
		goto d
	}
	zj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	ca = Fn6813(m, b9)
	a = m.M
	if ca == 0 {
		z = f6
		A = f7
		B = 0
		C = q
		r = s
		D = l
		E = b9
		goto d
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kt {
		goto ax
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ku
	if ku != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ax:
	zk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	zl = m.G9
	zm = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[66])))
	if zk != zl {
		goto eB
	}
	zn = m.Env.PyDict_SetItem(m, l, kv, ca)
	a = m.M
	kw = zn
eC:
	kx = 0
	if kx <= kw {
		goto eD
	}
	z = f6
	A = 0
	B = ca
	C = q
	r = s
	D = l
	E = kx
	goto d
eB:
	zo = m.Env.PyObject_SetItem(m, l, kv, ca)
	a = m.M
	kw = zo
	goto eC
eD:
	ky = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ky {
		goto ay
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kz
	if kz != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ay:
	kA = 23
	zp = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[40])))
	cb = Fn6816(m, s, zq, q, l)
	a = m.M
	if cb == 0 {
		hu = kA
		hv = q
		hw = s
		hx = l
		goto C
	}
	zr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	kB = 0
	kC = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[1])))
	zt = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[40])))
	zu = m.Env.PyDict_SetItem(m, zs, zt, cb)
	a = m.M
	if !(kB <= zu) {
		z = kA
		A = 0
		B = cb
		C = q
		r = s
		D = l
		E = kB
		goto d
	}
	kD = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kD {
		goto az
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kE
	if kE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
az:
	kF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kF {
		goto aA
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kG
	if kG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	kH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kH {
		goto aB
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kI
	if kI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	kJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kJ {
		goto aC
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kK
	if kK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aC:
	zv = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[19])))
	bc = Fn6809(m, zw)
	a = m.M
	if bc == 0 {
		i = 1
		j = 47
		goto b
	}
	zx = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[51])))
	zy = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(zy)+72))
	if kM == 0 {
		goto eE
	}
	zz = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, bc, kL)
	a = m.M
	cc = zz
eF:
	if cc != 0 {
		goto eG
	}
	e3 = 0
	ez = e3
	eA = 47
	eB = e3
	eC = bc
	eD = e3
	eE = e3
	goto P
eE:
	zA = m.Env.PyObject_GetAttr(m, bc, kL)
	a = m.M
	cc = zA
	goto eF
eG:
	kN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kN {
		goto aD
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kO
	if kO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cc
	kP = 47
	kQ = 0
	W = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if W == 0 {
		kR = 0
		aw = kP
		ax = kR
		ay = cc
		az = kR
		aA = kQ
		goto f
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kS {
		goto aE
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = kT
	if kT != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aE:
	kU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kU {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = kU + 1
eH:
	t = Fn6810(m, W)
	a = m.M
	if t == 0 {
		aw = kP
		ax = W
		ay = W
		az = 0
		aA = kQ
		goto f
	}
	kV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kV {
		goto aF
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kW
	if kW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	F = Fn6811(m, t)
	a = m.M
	if F == 0 {
		f8 = 0
		ez = f8
		eA = 47
		eB = f8
		eC = W
		eD = t
		eE = f8
		goto P
	}
	f9 = 47
	ga = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[41])))
	zB = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[53])))
	zC = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[67])))
	n = Fn6812(m, F, t, kX, kX, zB, zC)
	a = m.M
	if n == 0 {
		hu = f9
		hv = W
		hw = F
		hx = t
		goto C
	}
	if t == W {
		goto eI
	}
	kY = 0
	zD = m.G1
	zE = m.Env.PyDict_SetItemString(m, n, zD+83216, W)
	a = m.M
	if !(kY <= zE) {
		z = f9
		A = 0
		B = n
		C = W
		r = F
		D = t
		E = kY
		goto d
	}
eI:
	kZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kZ {
		goto aG
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k0
	if k0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aG:
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[35])))
	c1 = Fn6809(m, zG)
	a = m.M
	if c1 == 0 {
		vw = 0
		goto Z
	}
	cd = Fn6813(m, c1)
	a = m.M
	if cd == 0 {
		vw = c1
		goto Z
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < k1 {
		goto aH
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = k2
	if k2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aH:
	zH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	zI = m.G9
	zJ = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[55])))
	if zH != zI {
		goto eJ
	}
	zK = m.Env.PyDict_SetItem(m, n, k3, cd)
	a = m.M
	k4 = zK
eK:
	k5 = 0
	if k5 <= k4 {
		goto eL
	}
	z = 51
	A = k5
	B = n
	C = 0
	r = F
	D = t
	E = cd
	goto d
eJ:
	zL = m.Env.PyObject_SetItem(m, n, k3, cd)
	a = m.M
	k4 = zL
	goto eK
eL:
	k6 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < k6 {
		goto aI
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = k7
	if k7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aI:
	zM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	zN = m.G9
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[4])))
	la = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[56])))
	if zM != zN {
		goto eM
	}
	zO = m.Env.PyDict_SetItem(m, n, la, k9)
	a = m.M
	lb = zO
eN:
	lc = 0
	if lc <= lb {
		goto eO
	}
	Q = 53
	R = n
	S = lc
	T = F
	U = t
	goto e
eM:
	zP = m.Env.PyObject_SetItem(m, n, la, k9)
	a = m.M
	lb = zP
	goto eN
eO:
	ld = 0
	dB = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[68])))
	zR = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[53])))
	zS = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[1])))
	zT = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[69])))
	bd = Fn6814(m, dB+718240, 8, zQ, ld, zR, zS, zT)
	a = m.M
	if bd == 0 {
		le = 0
		z = 55
		A = le
		B = n
		C = le
		r = F
		D = t
		E = ld
		goto d
	}
	zU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	zV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	zW = m.G9
	zX = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[70])))
	if zV != zW {
		goto eP
	}
	zY = m.Env.PyDict_SetItem(m, n, lf, bd)
	a = m.M
	lg = zY
eQ:
	lh = 0
	if lh <= lg {
		goto eR
	}
	z = 55
	A = lh
	B = n
	C = 0
	r = F
	D = t
	E = bd
	goto d
eP:
	zZ = m.Env.PyObject_SetItem(m, n, lf, bd)
	a = m.M
	lg = zZ
	goto eQ
eR:
	li = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < li {
		goto aJ
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lj
	if lj != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aJ:
	lk = 0
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[19])))
	be = Fn6809(m, z1)
	a = m.M
	if be == 0 {
		vt = 0
		vu = lk
		goto aa
	}
	z2 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[60])))
	z3 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(z3)+72))
	if lm == 0 {
		goto eS
	}
	z4 = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, be, ll)
	a = m.M
	ce = z4
eT:
	if ce == 0 {
		vr = be
		vs = lk
		goto ab
	}
	ln = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ln {
		goto aK
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lo
	if lo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aK:
	lp = 0
	dC = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[71])))
	z7 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[53])))
	z8 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	z9 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[72])))
	c2 = Fn6814(m, dC+718256, 8, z6, lp, z7, z8, z9)
	a = m.M
	if c2 != 0 {
		goto eU
	}
	b = ce
	c = 59
	d = n
	e = lp
	f = F
	g = t
	goto a
eS:
	z5 = m.Env.PyObject_GetAttr(m, be, ll)
	a = m.M
	ce = z5
	goto eT
eU:
	Aa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = c2
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	cf = Fn6815(m, ce, h+52, -2147483647)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < lq {
		goto aL
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = lr
	if lr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aL:
	ls = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ls {
		goto aM
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = lt
	if lt != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aM:
	if cf == 0 {
		lu = 0
		vt = lu
		vu = lu
		goto aa
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Ac = m.G9
	Ad = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[73])))
	if Ab != Ac {
		goto eV
	}
	Ae = m.Env.PyDict_SetItem(m, n, lv, cf)
	a = m.M
	lw = Ae
eW:
	lx = 0
	if lw < lx {
		vr = lx
		vs = cf
		goto ab
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ly {
		goto aN
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = lz
	if lz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aN:
	gb = 0
	dD = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[74])))
	Ah = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[53])))
	Ai = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	Aj = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[75])))
	cg = Fn6814(m, dD+718272, 2, Ag, gb, Ah, Ai, Aj)
	a = m.M
	if cg != 0 {
		goto eX
	}
	lA = 0
	z = 64
	A = gb
	B = n
	C = lA
	r = F
	D = t
	E = lA
	goto d
eV:
	Af = m.Env.PyObject_SetItem(m, n, lv, cf)
	a = m.M
	lw = Af
	goto eW
eX:
	Ak = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	ch = Fn6813(m, cg)
	a = m.M
	if ch == 0 {
		z = 64
		A = gb
		B = n
		C = 0
		r = F
		D = t
		E = cg
		goto d
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < lB {
		goto aO
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = lC
	if lC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aO:
	Al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Am = m.G9
	An = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[66])))
	if Al != Am {
		goto eY
	}
	Ao = m.Env.PyDict_SetItem(m, n, lD, ch)
	a = m.M
	lE = Ao
eZ:
	lF = 0
	if lF <= lE {
		goto e0
	}
	b = ch
	c = 64
	d = n
	e = lF
	f = F
	g = t
	goto a
eY:
	Ap = m.Env.PyObject_SetItem(m, n, lD, ch)
	a = m.M
	lE = Ap
	goto eZ
e0:
	lG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lG {
		goto aP
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = lH
	if lH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aP:
	Aq = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[41])))
	ci = Fn6816(m, F, Ar, t, n)
	a = m.M
	if ci == 0 {
		hq = f9
		hr = n
		hs = F
		ht = t
		goto D
	}
	As = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	lI = 0
	lJ = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[1])))
	Au = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[41])))
	Av = m.Env.PyDict_SetItem(m, At, Au, ci)
	a = m.M
	if !(lI <= Av) {
		b = ci
		c = 47
		d = n
		e = lI
		f = F
		g = t
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lK {
		goto aQ
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lL
	if lL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aQ:
	lM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lM {
		goto aR
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lN
	if lN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aR:
	lO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lO {
		goto aS
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lP
	if lP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	lQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < lQ {
		goto aT
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = lR
	if lR != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aT:
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[76])))
	X = Fn6810(m, Ax)
	a = m.M
	if X == 0 {
		i = 1
		j = 72
		goto b
	}
	aC = Fn6811(m, X)
	a = m.M
	if aC == 0 {
		ew = 72
		ex = X
		goto q
	}
	gc = 72
	gd = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[43])))
	Ay = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[53])))
	Az = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[77])))
	H = Fn6812(m, aC, X, lS, lS, Ay, Az)
	a = m.M
	if H == 0 {
		dj = gc
		dk = aC
		dl = X
		goto p
	}
	AA = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[76])))
	if X == lT {
		goto e1
	}
	lU = 0
	AB = m.G1
	AC = m.Env.PyDict_SetItemString(m, H, AB+83216, lT)
	a = m.M
	if AC < lU {
		fn = gc
		fo = H
		fp = aC
		fq = X
		fr = lU
		goto u
	}
e1:
	ge = 0
	dE = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[78])))
	AE = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[53])))
	AF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	AG = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[79])))
	bf = Fn6814(m, dE+718288, ge, AD, ge, AE, AF, AG)
	a = m.M
	if bf == 0 {
		Q = 75
		R = H
		S = ge
		T = aC
		U = X
		goto e
	}
	AH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	AI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	AJ = m.G9
	AK = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[80])))
	if AI != AJ {
		goto e2
	}
	AL = m.Env.PyDict_SetItem(m, H, lV, bf)
	a = m.M
	lW = AL
e3:
	lX = 0
	if lX <= lW {
		goto e4
	}
	b = bf
	c = 75
	d = H
	e = lX
	f = aC
	g = X
	goto a
e2:
	AM = m.Env.PyObject_SetItem(m, H, lV, bf)
	a = m.M
	lW = AM
	goto e3
e4:
	lY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lY {
		goto aU
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lZ
	if lZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aU:
	gf = 0
	dF = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[81])))
	AO = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[53])))
	AP = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[1])))
	AQ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[82])))
	bg = Fn6814(m, dF+718304, gf, AN, gf, AO, AP, AQ)
	a = m.M
	if bg == 0 {
		Q = 87
		R = H
		S = gf
		T = aC
		U = X
		goto e
	}
	AR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	AS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	AT = m.G9
	AU = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[83])))
	if AS != AT {
		goto e5
	}
	AV = m.Env.PyDict_SetItem(m, H, l1, bg)
	a = m.M
	l2 = AV
e6:
	l3 = 0
	if l3 <= l2 {
		goto e7
	}
	b = bg
	c = 87
	d = H
	e = l3
	f = aC
	g = X
	goto a
e5:
	AW = m.Env.PyObject_SetItem(m, H, l1, bg)
	a = m.M
	l2 = AW
	goto e6
e7:
	l4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < l4 {
		goto aV
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = l5
	if l5 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aV:
	AX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[43])))
	cj = Fn6816(m, aC, AY, X, H)
	a = m.M
	if cj == 0 {
		hq = gc
		hr = H
		hs = aC
		ht = X
		goto D
	}
	AZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cj)
	a = m.M
	l6 = 0
	l7 = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[1])))
	A1 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[43])))
	A2 = m.Env.PyDict_SetItem(m, A0, A1, cj)
	a = m.M
	if !(l6 <= A2) {
		b = cj
		c = 72
		d = H
		e = l6
		f = aC
		g = X
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < l8 {
		goto aW
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = l9
	if l9 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aW:
	ma = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ma {
		goto aX
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mb
	if mb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	mc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mc {
		goto aY
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = md
	if md != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aY:
	me = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < me {
		goto aZ
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = mf
	if mf != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aZ:
	A3 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[84])))
	Y = Fn6810(m, A4)
	a = m.M
	if Y == 0 {
		i = 1
		j = 121
		goto b
	}
	aD = Fn6811(m, Y)
	a = m.M
	if aD == 0 {
		ew = 121
		ex = Y
		goto q
	}
	gg = 121
	gh = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[52])))
	A5 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[53])))
	A6 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[85])))
	I = Fn6812(m, aD, Y, mg, mg, A5, A6)
	a = m.M
	if I == 0 {
		dj = gg
		dk = aD
		dl = Y
		goto p
	}
	A7 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[84])))
	if Y == mh {
		goto e8
	}
	mi = 0
	A8 = m.G1
	A9 = m.Env.PyDict_SetItemString(m, I, A8+83216, mh)
	a = m.M
	if A9 < mi {
		fn = gg
		fo = I
		fp = aD
		fq = Y
		fr = mi
		goto u
	}
e8:
	gi = 0
	dG = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[86])))
	Bb = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[53])))
	Bc = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	Bd = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[87])))
	bh = Fn6814(m, dG+718320, gi, Ba, gi, Bb, Bc, Bd)
	a = m.M
	if bh == 0 {
		Q = 124
		R = I
		S = gi
		T = aD
		U = Y
		goto e
	}
	Be = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	Bf = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Bg = m.G9
	Bh = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[80])))
	if Bf != Bg {
		goto e9
	}
	Bi = m.Env.PyDict_SetItem(m, I, mj, bh)
	a = m.M
	mk = Bi
fa:
	ml = 0
	if ml <= mk {
		goto fb
	}
	b = bh
	c = 124
	d = I
	e = ml
	f = aD
	g = Y
	goto a
e9:
	Bj = m.Env.PyObject_SetItem(m, I, mj, bh)
	a = m.M
	mk = Bj
	goto fa
fb:
	mm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mm {
		goto a0
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mn
	if mn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a0:
	gj = 0
	dH = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[88])))
	Bl = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[53])))
	Bm = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[1])))
	Bn = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[89])))
	bi = Fn6814(m, dH+718336, gj, Bk, gj, Bl, Bm, Bn)
	a = m.M
	if bi == 0 {
		Q = 129
		R = I
		S = gj
		T = aD
		U = Y
		goto e
	}
	Bo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	Bp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Bq = m.G9
	Br = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[83])))
	if Bp != Bq {
		goto fc
	}
	Bs = m.Env.PyDict_SetItem(m, I, mo, bi)
	a = m.M
	mp = Bs
fd:
	mq = 0
	if mq <= mp {
		goto fe
	}
	b = bi
	c = 129
	d = I
	e = mq
	f = aD
	g = Y
	goto a
fc:
	Bt = m.Env.PyObject_SetItem(m, I, mo, bi)
	a = m.M
	mp = Bt
	goto fd
fe:
	mr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < mr {
		goto a1
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ms
	if ms != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a1:
	Bu = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[52])))
	ck = Fn6816(m, aD, Bv, Y, I)
	a = m.M
	if ck == 0 {
		hq = gg
		hr = I
		hs = aD
		ht = Y
		goto D
	}
	Bw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	mt = 0
	mu = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[1])))
	By = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[52])))
	Bz = m.Env.PyDict_SetItem(m, Bx, By, ck)
	a = m.M
	if !(mt <= Bz) {
		b = ck
		c = 121
		d = I
		e = mt
		f = aD
		g = Y
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mv {
		goto a2
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mw
	if mw != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a2:
	mx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mx {
		goto a3
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = my
	if my != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a3:
	mz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mz {
		goto a4
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mA
	if mA != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a4:
	mB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mB {
		goto a5
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = mC
	if mC != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a5:
	mD = 0
	e4 = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[4])))
	mE = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[90])))
	BB = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[53])))
	BC = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[91])))
	Z = Fn6812(m, mD, BA, mE, mE, BB, BC)
	a = m.M
	if Z == 0 {
		i = 1
		j = 167
		goto b
	}
	dI = m.G1
	mF = 0
	BD = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[92])))
	BE = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[53])))
	BF = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	BG = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[93])))
	bj = Fn6814(m, dI+718352, mF, BD, mF, BE, BF, BG)
	a = m.M
	if bj == 0 {
		fs = 170
		ft = Z
		fu = mD
		goto t
	}
	BH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	BI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	BJ = m.G9
	BK = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[94])))
	if BI != BJ {
		goto ff
	}
	BL = m.Env.PyDict_SetItem(m, Z, mG, bj)
	a = m.M
	mH = BL
fg:
	mI = 0
	if mI <= mH {
		goto fh
	}
	aw = 170
	ax = mI
	ay = bj
	az = Z
	aA = 0
	goto f
ff:
	BM = m.Env.PyObject_SetItem(m, Z, mG, bj)
	a = m.M
	mH = BM
	goto fg
fh:
	mJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mJ {
		goto a6
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mK
	if mK != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a6:
	gk = 0
	dJ = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[95])))
	BO = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[53])))
	BP = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	BQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[96])))
	bk = Fn6814(m, dJ+718368, gk, BN, gk, BO, BP, BQ)
	a = m.M
	if bk == 0 {
		fs = 184
		ft = Z
		fu = gk
		goto t
	}
	BR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	BS = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	BT = m.G9
	BU = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[80])))
	if BS != BT {
		goto fi
	}
	BV = m.Env.PyDict_SetItem(m, Z, mL, bk)
	a = m.M
	mM = BV
fj:
	mN = 0
	if mN <= mM {
		goto fk
	}
	aw = 184
	ax = mN
	ay = bk
	az = Z
	aA = 0
	goto f
fi:
	BW = m.Env.PyObject_SetItem(m, Z, mL, bk)
	a = m.M
	mM = BW
	goto fj
fk:
	mO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mO {
		goto a7
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mP
	if mP != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a7:
	mQ = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[4])))
	BY = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[90])))
	BZ = m.G8
	cl = Fn6816(m, BZ, BY, BX, Z)
	a = m.M
	if cl == 0 {
		ew = 167
		ex = Z
		goto q
	}
	B0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	mR = 0
	mS = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[1])))
	B2 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[90])))
	B3 = m.Env.PyDict_SetItem(m, B1, B2, cl)
	a = m.M
	if !(mR <= B3) {
		aw = 167
		ax = mR
		ay = cl
		az = Z
		aA = 0
		goto f
	}
	mT = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mT {
		goto a8
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = mU
	if mU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a8:
	mV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mV {
		goto a9
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mW
	if mW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	B4 = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[90])))
	bl = Fn6809(m, B5)
	a = m.M
	if bl == 0 {
		i = 1
		j = 192
		goto b
	}
	B6 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[40])))
	cm = Fn6809(m, B7)
	a = m.M
	if cm == 0 {
		ew = 193
		ex = bl
		goto q
	}
	mX = 0
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[43])))
	c3 = Fn6809(m, B9)
	a = m.M
	if c3 == 0 {
		aw = 194
		ax = mX
		ay = cm
		az = bl
		aA = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = c3
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = cm
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bl
	aa = m.Env.PyTuple_FromArray(m, h+48, int32(3))
	a = m.M
	if aa == 0 {
		Q = 191
		R = c3
		S = mX
		T = cm
		U = bl
		goto e
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mY {
		goto ba
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mZ
	if mZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ba:
	m0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < m0 {
		goto bb
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = m1
	if m1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bb:
	m2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < m2 {
		goto bc
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = m3
	if m3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bc:
	m4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m4 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = m4 + 1
fl:
	e5 = 191
	ab = Fn6810(m, aa)
	a = m.M
	if ab == 0 {
		aL = aa
		aM = e5
		aN = aa
		aO = 0
		goto i
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m5 {
		goto bd
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = m6
	if m6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bd:
	m7 = 0
	aE = Fn6811(m, ab)
	a = m.M
	if aE == 0 {
		m8 = 0
		b = aa
		c = e5
		d = m8
		e = m7
		f = ab
		g = m8
		goto a
	}
	gl = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[97])))
	Ca = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[53])))
	Cb = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[98])))
	J = Fn6812(m, aE, ab, m9, m9, Ca, Cb)
	a = m.M
	if J == 0 {
		b = aa
		c = e5
		d = aE
		e = m7
		f = ab
		g = 0
		goto a
	}
	if ab == aa {
		goto fm
	}
	na = 0
	Cc = m.G1
	Cd = m.Env.PyDict_SetItemString(m, J, Cc+83216, aa)
	a = m.M
	if Cd < na {
		b = aa
		c = e5
		d = aE
		e = na
		f = ab
		g = J
		goto a
	}
fm:
	nb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nb {
		goto be
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nc
	if nc != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
be:
	gm = 0
	dK = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[99])))
	Cf = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[53])))
	Cg = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	Ch = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[100])))
	bm = Fn6814(m, dK+718384, gm, Ce, gm, Cf, Cg, Ch)
	a = m.M
	if bm == 0 {
		Q = 198
		R = aE
		S = gm
		T = ab
		U = J
		goto e
	}
	Ci = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	Cj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Ck = m.G9
	Cl = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[59])))
	if Cj != Ck {
		goto fn
	}
	Cm = m.Env.PyDict_SetItem(m, J, nd, bm)
	a = m.M
	ne = Cm
fo:
	nf = 0
	if nf <= ne {
		goto fp
	}
	b = bm
	c = 198
	d = aE
	e = nf
	f = ab
	g = J
	goto a
fn:
	Cn = m.Env.PyObject_SetItem(m, J, nd, bm)
	a = m.M
	ne = Cn
	goto fo
fp:
	ng = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ng {
		goto bf
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nh
	if nh != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bf:
	gn = 0
	dL = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[101])))
	Cp = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[53])))
	Cq = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1])))
	Cr = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[102])))
	bn = Fn6814(m, dL+718400, gn, Co, gn, Cp, Cq, Cr)
	a = m.M
	if bn == 0 {
		Q = 207
		R = aE
		S = gn
		T = ab
		U = J
		goto e
	}
	Cs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	Ct = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Cu = m.G9
	Cv = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[63])))
	if Ct != Cu {
		goto fq
	}
	Cw = m.Env.PyDict_SetItem(m, J, ni, bn)
	a = m.M
	nj = Cw
fr:
	nk = 0
	if nk <= nj {
		goto fs
	}
	b = bn
	c = 207
	d = aE
	e = nk
	f = ab
	g = J
	goto a
fq:
	Cx = m.Env.PyObject_SetItem(m, J, ni, bn)
	a = m.M
	nj = Cx
	goto fr
fs:
	nl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nl {
		goto bg
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nm
	if nm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bg:
	Cy = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[97])))
	cn = Fn6816(m, aE, Cz, ab, J)
	a = m.M
	if cn == 0 {
		Q = 191
		R = aE
		S = 0
		T = ab
		U = J
		goto e
	}
	CA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	nn = 0
	no = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[1])))
	CC = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[97])))
	CD = m.Env.PyDict_SetItem(m, CB, CC, cn)
	a = m.M
	if !(nn <= CD) {
		b = cn
		c = 191
		d = aE
		e = nn
		f = ab
		g = J
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < np {
		goto bh
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nq
	if nq != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bh:
	nr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < nr {
		goto bi
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ns
	if ns != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bi:
	nt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nt {
		goto bj
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nu
	if nu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bj:
	nv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nv {
		goto bk
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nw
	if nw != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bk:
	CE = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[90])))
	bo = Fn6809(m, CF)
	a = m.M
	if bo == 0 {
		i = 1
		j = 265
		goto b
	}
	gp = 0
	CG = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[41])))
	co = Fn6809(m, CH)
	a = m.M
	if co != 0 {
		goto ei
	}
	nx = 266
	ny = gp
	nz = bo
	goto eh
ej:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = c4
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = co
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bo
	af = m.Env.PyTuple_FromArray(m, h+48, int32(3))
	a = m.M
	if af == 0 {
		Q = 264
		R = co
		S = gp
		T = bo
		U = c4
		goto e
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nB {
		goto bl
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nC
	if nC != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bl:
	nD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < nD {
		goto bm
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = nE
	if nE != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bm:
	nF = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nF {
		goto bn
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = nG
	if nG != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bn:
	nH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nH {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = nH + 1
ft:
	e6 = 264
	ac = Fn6810(m, af)
	a = m.M
	if ac == 0 {
		hp = af
		vn = e6
		goto ac
	}
	nI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nI {
		goto bo
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = nJ
	if nJ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bo:
	gq = 0
	aF = Fn6811(m, ac)
	a = m.M
	if aF == gq {
		dm = af
		dn = e6
		do = ac
		dp = gq
		goto o
	}
	gr = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[103])))
	CK = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[53])))
	CL = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[104])))
	K = Fn6812(m, aF, ac, nK, nK, CK, CL)
	a = m.M
	if K == 0 {
		b = af
		c = e6
		d = ac
		e = gq
		f = 0
		g = aF
		goto a
	}
	if ac == af {
		goto fu
	}
	nL = 0
	CM = m.G1
	CN = m.Env.PyDict_SetItemString(m, K, CM+83216, af)
	a = m.M
	if CN < nL {
		b = af
		c = e6
		d = ac
		e = nL
		f = K
		g = aF
		goto a
	}
fu:
	nM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nM {
		goto bp
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = nN
	if nN != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bp:
	nO = 0
	dM = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[105])))
	CP = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[53])))
	CQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[1])))
	CR = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[106])))
	bp = Fn6814(m, dM+718416, 8, CO, nO, CP, CQ, CR)
	a = m.M
	if bp == 0 {
		Q = 271
		R = ac
		S = nO
		T = K
		U = aF
		goto e
	}
	CS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	CT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	CU = m.G9
	CV = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[70])))
	if CT != CU {
		goto fv
	}
	CW = m.Env.PyDict_SetItem(m, K, nP, bp)
	a = m.M
	nQ = CW
fw:
	nR = 0
	if nR <= nQ {
		goto fx
	}
	b = bp
	c = 271
	d = ac
	e = nR
	f = K
	g = aF
	goto a
fv:
	CX = m.Env.PyObject_SetItem(m, K, nP, bp)
	a = m.M
	nQ = CX
	goto fw
fx:
	nS = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < nS {
		goto bq
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = nT
	if nT != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bq:
	nU = 0
	dN = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[107])))
	CZ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[53])))
	C0 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	C1 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[108])))
	bq = Fn6814(m, dN+718432, 8, CY, nU, CZ, C0, C1)
	a = m.M
	if bq == 0 {
		Q = 280
		R = ac
		S = nU
		T = K
		U = aF
		goto e
	}
	C2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	C3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	C4 = m.G9
	C5 = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[73])))
	if C3 != C4 {
		goto fy
	}
	C6 = m.Env.PyDict_SetItem(m, K, nV, bq)
	a = m.M
	nW = C6
fz:
	nX = 0
	if nX <= nW {
		goto fA
	}
	b = bq
	c = 280
	d = ac
	e = nX
	f = K
	g = aF
	goto a
fy:
	C7 = m.Env.PyObject_SetItem(m, K, nV, bq)
	a = m.M
	nW = C7
	goto fz
fA:
	nY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nY {
		goto br
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nZ
	if nZ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
br:
	C8 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[103])))
	cp = Fn6816(m, aF, C9, ac, K)
	a = m.M
	if cp == 0 {
		Q = 264
		R = ac
		S = 0
		T = K
		U = aF
		goto e
	}
	Da = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	n0 = 0
	n1 = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[1])))
	Dc = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[103])))
	Dd = m.Env.PyDict_SetItem(m, Db, Dc, cp)
	a = m.M
	if !(n0 <= Dd) {
		b = cp
		c = 264
		d = ac
		e = n0
		f = K
		g = aF
		goto a
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < n2 {
		goto bs
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = n3
	if n3 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bs:
	n4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < n4 {
		goto bt
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = n5
	if n5 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bt:
	n6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < n6 {
		goto bu
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = n7
	if n7 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bu:
	n8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n8 {
		goto bv
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = n9
	if n9 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bv:
	dO = m.G1
	oa = 0
	De = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[38])))
	Df = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[53])))
	Dg = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	Dh = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[109])))
	cq = Fn6814(m, dO+718448, oa, De, oa, Df, Dg, Dh)
	a = m.M
	if cq == 0 {
		i = 1
		j = 338
		goto b
	}
	Di = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	ob = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[1])))
	Dk = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[38])))
	Dl = m.Env.PyDict_SetItem(m, Dj, Dk, cq)
	a = m.M
	if !(0 <= Dl) {
		cL = 338
		cM = cq
		goto s
	}
	oc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < oc {
		goto bw
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = od
	if od != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bw:
	dP = m.G1
	oe = 0
	Dm = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[37])))
	Dn = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[53])))
	Do = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[1])))
	Dp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[110])))
	cr = Fn6814(m, dP+718464, oe, Dm, oe, Dn, Do, Dp)
	a = m.M
	if cr == 0 {
		i = 1
		j = 371
		goto b
	}
	Dq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	of = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[1])))
	Ds = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[37])))
	Dt = m.Env.PyDict_SetItem(m, Dr, Ds, cr)
	a = m.M
	if !(0 <= Dt) {
		cL = 371
		cM = cr
		goto s
	}
	og = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < og {
		goto bx
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = oh
	if oh != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bx:
	Du = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[40])))
	c5 = Fn6809(m, Dv)
	a = m.M
	if c5 == 0 {
		i = 1
		j = 404
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c5
	ag = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if ag == 0 {
		cL = 404
		cM = c5
		goto s
	}
	oi = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < oi {
		goto by
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = oj
	if oj != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
by:
	ok = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ok {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ok + 1
fB:
	L = Fn6810(m, ag)
	a = m.M
	if L == 0 {
		vl = 404
		ho = ag
		goto ad
	}
	ol = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ol {
		goto bz
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = om
	if om != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bz:
	on = 404
	gs = 0
	ah = Fn6811(m, L)
	a = m.M
	if ah == gs {
		vh = on
		vi = L
		vj = ag
		vk = gs
		goto ae
	}
	gt = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[32])))
	Dw = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[53])))
	Dx = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[111])))
	u = Fn6812(m, ah, L, oo, oo, Dw, Dx)
	a = m.M
	if u == 0 {
		fn = on
		fo = ah
		fp = L
		fq = ag
		fr = gs
		goto u
	}
	if L == ag {
		goto fC
	}
	op = 0
	Dy = m.G1
	Dz = m.Env.PyDict_SetItemString(m, u, Dy+83216, ag)
	a = m.M
	if !(op <= Dz) {
		b = u
		c = 404
		d = ah
		e = op
		f = L
		g = ag
		goto a
	}
fC:
	oq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < oq {
		goto bA
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = or
	if or != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bA:
	gu = 0
	os = 421
	dQ = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[112])))
	DB = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[53])))
	DC = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1])))
	DD = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[113])))
	br = Fn6814(m, dQ+718480, gu, DA, gu, DB, DC, DD)
	a = m.M
	if br == 0 {
		b = u
		c = os
		d = ah
		e = 0
		f = L
		g = gu
		goto a
	}
	DE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	DF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	DG = m.G9
	DH = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[94])))
	if DF != DG {
		goto fD
	}
	DI = m.Env.PyDict_SetItem(m, u, ot, br)
	a = m.M
	ou = DI
fE:
	if 0 <= ou {
		goto fF
	}
	b = u
	c = os
	d = ah
	e = 0
	f = L
	g = br
	goto a
fD:
	DJ = m.Env.PyObject_SetItem(m, u, ot, br)
	a = m.M
	ou = DJ
	goto fE
fF:
	ov = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ov {
		goto bB
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ow
	if ow != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bB:
	gv = 0
	ox = 423
	dR = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[114])))
	DL = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[53])))
	DM = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	DN = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[115])))
	bs = Fn6814(m, dR+718496, gv, DK, gv, DL, DM, DN)
	a = m.M
	if bs == 0 {
		b = u
		c = ox
		d = ah
		e = 0
		f = L
		g = gv
		goto a
	}
	DO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	DP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	DQ = m.G9
	DR = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[59])))
	if DP != DQ {
		goto fG
	}
	DS = m.Env.PyDict_SetItem(m, u, oy, bs)
	a = m.M
	oz = DS
fH:
	if 0 <= oz {
		goto fI
	}
	b = u
	c = ox
	d = ah
	e = 0
	f = L
	g = bs
	goto a
fG:
	DT = m.Env.PyObject_SetItem(m, u, oy, bs)
	a = m.M
	oz = DT
	goto fH
fI:
	oA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < oA {
		goto bC
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = oB
	if oB != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bC:
	gw = 0
	oC = 425
	dS = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[116])))
	DV = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[53])))
	DW = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[1])))
	DX = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[117])))
	bt = Fn6814(m, dS+718512, gw, DU, gw, DV, DW, DX)
	a = m.M
	if bt == 0 {
		b = u
		c = oC
		d = ah
		e = 0
		f = L
		g = gw
		goto a
	}
	DY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	DZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	D0 = m.G9
	D1 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[63])))
	if DZ != D0 {
		goto fJ
	}
	D2 = m.Env.PyDict_SetItem(m, u, oD, bt)
	a = m.M
	oE = D2
fK:
	if 0 <= oE {
		goto fL
	}
	b = u
	c = oC
	d = ah
	e = 0
	f = L
	g = bt
	goto a
fJ:
	D3 = m.Env.PyObject_SetItem(m, u, oD, bt)
	a = m.M
	oE = D3
	goto fK
fL:
	oF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < oF {
		goto bD
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = oG
	if oG != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bD:
	oH = 404
	D4 = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[32])))
	cs = Fn6816(m, ah, D5, L, u)
	a = m.M
	if cs != 0 {
		goto eb
	}
	e7 = u
	e8 = oH
	e9 = ah
	fa = L
	goto B
ec:
	oK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < oK {
		goto bE
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = oL
	if oL != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bE:
	oM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oM {
		goto bF
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oN
	if oN != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bF:
	oO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oO {
		goto bG
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = oP
	if oP != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bG:
	oQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < oQ {
		goto bH
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = oR
	if oR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bH:
	Ea = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[41])))
	c6 = Fn6809(m, Eb)
	a = m.M
	if c6 == 0 {
		i = 1
		j = 429
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c6
	oS = 429
	gx = 0
	ai = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if ai == gx {
		dj = oS
		dk = c6
		dl = gx
		goto p
	}
	oT = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < oT {
		goto bI
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = oU
	if oU != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bI:
	oV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oV {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = oV + 1
fM:
	N = Fn6810(m, ai)
	a = m.M
	if N == 0 {
		vf = oS
		hn = ai
		vg = gx
		goto bJ
	}
	oW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oW {
		goto bK
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oX
	if oX != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bK:
	gy = 0
	dT = 429
	aj = Fn6811(m, N)
	a = m.M
	if aj == gy {
		dm = N
		dn = dT
		do = ai
		dp = gy
		goto o
	}
	gz = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[48])))
	Ec = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[53])))
	Ed = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[118])))
	v = Fn6812(m, aj, N, oY, oY, Ec, Ed)
	a = m.M
	if v != 0 {
		goto fN
	}
	b = N
	c = dT
	d = ai
	e = gy
	f = aj
	g = 0
	goto a
bJ:
	Q = vf
	R = hn
	S = 0
	T = hn
	U = vg
	goto e
fN:
	if N == ai {
		goto fO
	}
	oZ = 0
	Ee = m.G1
	Ef = m.Env.PyDict_SetItemString(m, v, Ee+83216, ai)
	a = m.M
	if Ef < oZ {
		b = N
		c = dT
		d = ai
		e = oZ
		f = aj
		g = v
		goto a
	}
fO:
	o0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < o0 {
		goto bL
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = o1
	if o1 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bL:
	gA = 0
	dU = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[119])))
	Eh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[53])))
	Ei = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[1])))
	Ej = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[120])))
	bu = Fn6814(m, dU+718528, gA, Eg, gA, Eh, Ei, Ej)
	a = m.M
	if bu == 0 {
		b = N
		c = 447
		d = gA
		e = 0
		f = aj
		g = v
		goto a
	}
	Ek = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	El = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Em = m.G9
	En = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[94])))
	if El != Em {
		goto fP
	}
	Eo = m.Env.PyDict_SetItem(m, v, o2, bu)
	a = m.M
	o3 = Eo
fQ:
	if 0 <= o3 {
		goto fR
	}
	b = N
	c = 447
	d = bu
	e = 0
	f = aj
	g = v
	goto a
fP:
	Ep = m.Env.PyObject_SetItem(m, v, o2, bu)
	a = m.M
	o3 = Ep
	goto fQ
fR:
	o4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < o4 {
		goto bM
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = o5
	if o5 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bM:
	o6 = 0
	dV = m.G1
	Eq = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[121])))
	Er = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[53])))
	Es = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	Et = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[122])))
	bv = Fn6814(m, dV+718544, 8, Eq, o6, Er, Es, Et)
	a = m.M
	if bv == 0 {
		b = N
		c = 449
		d = o6
		e = 0
		f = aj
		g = v
		goto a
	}
	Eu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	Ev = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Ew = m.G9
	Ex = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[70])))
	if Ev != Ew {
		goto fS
	}
	Ey = m.Env.PyDict_SetItem(m, v, o7, bv)
	a = m.M
	o8 = Ey
fT:
	if 0 <= o8 {
		goto fU
	}
	b = N
	c = 449
	d = bv
	e = 0
	f = aj
	g = v
	goto a
fS:
	Ez = m.Env.PyObject_SetItem(m, v, o7, bv)
	a = m.M
	o8 = Ez
	goto fT
fU:
	o9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < o9 {
		goto bN
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pa
	if pa != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bN:
	pb = 0
	dW = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[123])))
	EB = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[53])))
	EC = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[1])))
	ED = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[124])))
	bw = Fn6814(m, dW+718560, 8, EA, pb, EB, EC, ED)
	a = m.M
	if bw == 0 {
		b = N
		c = 451
		d = pb
		e = 0
		f = aj
		g = v
		goto a
	}
	EE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	EF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	EG = m.G9
	EH = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[73])))
	if EF != EG {
		goto fV
	}
	EI = m.Env.PyDict_SetItem(m, v, pc, bw)
	a = m.M
	pd = EI
fW:
	if 0 <= pd {
		goto fX
	}
	b = N
	c = 451
	d = bw
	e = 0
	f = aj
	g = v
	goto a
fV:
	EJ = m.Env.PyObject_SetItem(m, v, pc, bw)
	a = m.M
	pd = EJ
	goto fW
fX:
	pe = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pe {
		goto bO
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = pf
	if pf != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bO:
	EK = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[48])))
	ct = Fn6816(m, aj, EL, N, v)
	a = m.M
	if ct == 0 {
		hj = N
		hk = dT
		hl = aj
		hm = v
		goto E
	}
	EM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	pg = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[1])))
	EO = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[48])))
	EP = m.Env.PyDict_SetItem(m, EN, EO, ct)
	a = m.M
	if 0 <= EP {
		goto fY
	}
	b = N
	c = dT
	d = ct
	e = 0
	f = aj
	g = v
	goto a
E:
	ve = 0
	b = hj
	c = hk
	d = ve
	e = ve
	f = hl
	g = hm
	goto a
fY:
	ph = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ph {
		goto bP
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = pi
	if pi != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bP:
	pj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pj {
		goto bQ
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = pk
	if pk != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bQ:
	pl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pl {
		goto bR
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = pm
	if pm != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bR:
	pn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pn {
		goto bS
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = po
	if po != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bS:
	EQ = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[40])))
	c7 = Fn6809(m, ER)
	a = m.M
	if c7 == 0 {
		i = 1
		j = 455
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c7
	gB = 0
	pp = 455
	ak = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if ak == gB {
		aI = c7
		aJ = pp
		aK = gB
		goto h
	}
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
	ps = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ps {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ps + 1
fZ:
	G = Fn6810(m, ak)
	a = m.M
	if G == 0 {
		vb = pp
		vc = gB
		hi = ak
		goto bU
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < pt {
		goto bV
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = pu
	if pu != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bV:
	ad = Fn6811(m, G)
	a = m.M
	if ad != 0 {
		goto f0
	}
	dj = 455
	dk = ak
	dl = G
	goto p
bU:
	vd = 0
	b = hi
	c = vb
	d = vc
	e = vd
	f = hi
	g = vd
	goto a
f0:
	pv = 0
	fb = 455
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[125])))
	ES = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[53])))
	p = Fn6812(m, ad, G, px, px, ES, pv)
	a = m.M
	if p == 0 {
		b = ad
		c = fb
		d = 0
		e = pv
		f = ak
		g = G
		goto a
	}
	if G == ak {
		goto f1
	}
	py = 0
	ET = m.G1
	EU = m.Env.PyDict_SetItemString(m, p, ET+83216, ak)
	a = m.M
	if EU < py {
		b = ad
		c = fb
		d = p
		e = py
		f = ak
		g = G
		goto a
	}
f1:
	pz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < pz {
		goto bW
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = pA
	if pA != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bW:
	EV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	EW = m.G9
	EX = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[126])))
	if EV != EW {
		goto f2
	}
	EY = m.G5
	EZ = m.Env.PyDict_SetItem(m, p, pB, EY)
	a = m.M
	pC = EZ
f3:
	pD = 0
	if pD <= pC {
		goto f4
	}
	b = ad
	c = 457
	d = p
	e = pD
	f = 0
	g = G
	goto a
f2:
	E0 = m.G5
	E1 = m.Env.PyObject_SetItem(m, p, pB, E0)
	a = m.M
	pC = E1
	goto f3
f4:
	gC = 0
	dX = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[127])))
	E3 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[53])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	E5 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[128])))
	bx = Fn6814(m, dX+718576, gC, E2, gC, E3, E4, E5)
	a = m.M
	if bx == 0 {
		b = ad
		c = 459
		d = p
		e = gC
		f = 0
		g = G
		goto a
	}
	E6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	E7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E8 = m.G9
	E9 = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[94])))
	if E7 != E8 {
		goto f5
	}
	Fa = m.Env.PyDict_SetItem(m, p, pE, bx)
	a = m.M
	pF = Fa
f6:
	if 0 <= pF {
		goto f7
	}
	b = ad
	c = 459
	d = p
	e = 0
	f = bx
	g = G
	goto a
f5:
	Fb = m.Env.PyObject_SetItem(m, p, pE, bx)
	a = m.M
	pF = Fb
	goto f6
f7:
	pG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pG {
		goto bX
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pH
	if pH != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bX:
	gD = 0
	dY = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[129])))
	Fd = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[53])))
	Fe = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	Ff = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[130])))
	by = Fn6814(m, dY+718592, gD, Fc, gD, Fd, Fe, Ff)
	a = m.M
	if by == 0 {
		b = ad
		c = 464
		d = p
		e = gD
		f = 0
		g = G
		goto a
	}
	Fg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	Fh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fi = m.G9
	Fj = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[59])))
	if Fh != Fi {
		goto f8
	}
	Fk = m.Env.PyDict_SetItem(m, p, pI, by)
	a = m.M
	pJ = Fk
f9:
	if 0 <= pJ {
		goto ga
	}
	b = ad
	c = 464
	d = p
	e = 0
	f = by
	g = G
	goto a
f8:
	Fl = m.Env.PyObject_SetItem(m, p, pI, by)
	a = m.M
	pJ = Fl
	goto f9
ga:
	pK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pK {
		goto bY
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pL
	if pL != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bY:
	gE = 0
	dZ = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[131])))
	Fn = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[53])))
	Fo = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[1])))
	Fp = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[132])))
	bz = Fn6814(m, dZ+718608, gE, Fm, gE, Fn, Fo, Fp)
	a = m.M
	if bz == 0 {
		b = ad
		c = 469
		d = p
		e = gE
		f = 0
		g = G
		goto a
	}
	Fq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	Fr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fs = m.G9
	Ft = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[63])))
	if Fr != Fs {
		goto gb
	}
	Fu = m.Env.PyDict_SetItem(m, p, pM, bz)
	a = m.M
	pN = Fu
gc:
	if 0 <= pN {
		goto gd
	}
	b = ad
	c = 469
	d = p
	e = 0
	f = bz
	g = G
	goto a
gb:
	Fv = m.Env.PyObject_SetItem(m, p, pM, bz)
	a = m.M
	pN = Fv
	goto gc
gd:
	pO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pO {
		goto bZ
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pP
	if pP != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bZ:
	Fw = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[125])))
	cu = Fn6816(m, ad, Fx, G, p)
	a = m.M
	if cu == 0 {
		aL = ad
		aM = fb
		aN = p
		aO = G
		goto i
	}
	Fy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	pQ = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[1])))
	FA = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[125])))
	FB = m.Env.PyDict_SetItem(m, Fz, FA, cu)
	a = m.M
	if !(0 <= FB) {
		b = ad
		c = fb
		d = p
		e = 0
		f = cu
		g = G
		goto a
	}
	pR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < pR {
		goto b0
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = pS
	if pS != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
b0:
	pT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pT {
		goto b1
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pU
	if pU != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b1:
	pV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pV {
		goto b2
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pW
	if pW != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b2:
	pX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < pX {
		goto b3
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = pY
	if pY != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b3:
	FC = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[125])))
	c8 = Fn6809(m, FD)
	a = m.M
	if c8 == 0 {
		i = 1
		j = 473
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c8
	al = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if al == 0 {
		ew = 473
		ex = c8
		goto q
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < pZ {
		goto b4
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = p0
	if p0 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
b4:
	p1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < p1 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = p1 + 1
ge:
	fc = 473
	aG = Fn6810(m, al)
	a = m.M
	if aG == 0 {
		hp = al
		vn = fc
		goto ac
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < p2 {
		goto b5
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = p3
	if p3 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b5:
	gF = 0
	aX = Fn6811(m, aG)
	a = m.M
	if aX == gF {
		dm = al
		dn = fc
		do = aG
		dp = gF
		goto o
	}
	gG = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[45])))
	FE = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[53])))
	FF = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[133])))
	aR = Fn6812(m, aX, aG, p4, p4, FE, FF)
	a = m.M
	if aR == 0 {
		b = al
		c = fc
		d = aG
		e = gF
		f = 0
		g = aX
		goto a
	}
	if aG == al {
		goto gf
	}
	FG = m.G1
	FH = m.Env.PyDict_SetItemString(m, aR, FG+83216, al)
	a = m.M
	if !(0 <= FH) {
		b = al
		c = fc
		d = aG
		e = 0
		f = aR
		g = aX
		goto a
	}
gf:
	p5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < p5 {
		goto b6
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = p6
	if p6 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b6:
	FI = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	FJ = m.G9
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[134])))
	p9 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[126])))
	if FI != FJ {
		goto gg
	}
	FK = m.Env.PyDict_SetItem(m, aR, p9, p8)
	a = m.M
	qa = FK
gh:
	gH = 0
	if gH <= qa {
		goto gi
	}
	Q = 486
	R = aG
	S = gH
	T = aR
	U = aX
	goto e
gg:
	FL = m.Env.PyObject_SetItem(m, aR, p9, p8)
	a = m.M
	qa = FL
	goto gh
gi:
	FM = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[45])))
	cv = Fn6816(m, aX, FN, aG, aR)
	a = m.M
	if cv == 0 {
		Q = 473
		R = aG
		S = gH
		T = aR
		U = aX
		goto e
	}
	FO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	qb = 0
	qc = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[1])))
	FQ = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[45])))
	FR = m.Env.PyDict_SetItem(m, FP, FQ, cv)
	a = m.M
	if !(qb <= FR) {
		b = cv
		c = 473
		d = aG
		e = qb
		f = aR
		g = aX
		goto a
	}
	qd = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < qd {
		goto b7
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = qe
	if qe != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
b7:
	qf = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qf {
		goto b8
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = qg
	if qg != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b8:
	qh = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < qh {
		goto b9
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = qi
	if qi != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b9:
	qj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < qj {
		goto ca
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = qk
	if qk != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ca:
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[125])))
	c9 = Fn6809(m, FT)
	a = m.M
	if c9 == 0 {
		i = 1
		j = 489
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c9
	am = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if am == 0 {
		cL = 489
		cM = c9
		goto s
	}
	ql = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ql {
		goto cb
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = qm
	if qm != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
cb:
	qn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qn {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = qn + 1
gj:
	aH = Fn6810(m, am)
	a = m.M
	if aH == 0 {
		vl = 489
		ho = am
		goto ad
	}
	qo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qo {
		goto cc
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qp
	if qp != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cc:
	qq = 489
	gI = 0
	aY = Fn6811(m, aH)
	a = m.M
	if aY == gI {
		vh = qq
		vi = aH
		vj = am
		vk = gI
		goto ae
	}
	gJ = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[46])))
	FU = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[53])))
	FV = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[135])))
	aS = Fn6812(m, aY, aH, qr, qr, FU, FV)
	a = m.M
	if aS == 0 {
		fn = qq
		fo = aY
		fp = aH
		fq = am
		fr = gI
		goto u
	}
	if aH == am {
		goto gk
	}
	qs = 0
	FW = m.G1
	FX = m.Env.PyDict_SetItemString(m, aS, FW+83216, am)
	a = m.M
	if !(qs <= FX) {
		b = aS
		c = 489
		d = aY
		e = qs
		f = aH
		g = am
		goto a
	}
gk:
	qt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qt {
		goto cd
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qu
	if qu != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cd:
	FY = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	FZ = m.G9
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[136])))
	qx = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[126])))
	if FY != FZ {
		goto gl
	}
	F0 = m.Env.PyDict_SetItem(m, aS, qx, qw)
	a = m.M
	qy = F0
gm:
	gK = 0
	if gK <= qy {
		goto gn
	}
	b = aS
	c = 492
	d = aY
	e = 0
	f = aH
	g = gK
	goto a
gl:
	F1 = m.Env.PyObject_SetItem(m, aS, qx, qw)
	a = m.M
	qy = F1
	goto gm
gn:
	qz = 489
	F2 = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[46])))
	cw = Fn6816(m, aY, F3, aH, aS)
	a = m.M
	if cw == 0 {
		b = aS
		c = qz
		d = aY
		e = 0
		f = aH
		g = gK
		goto a
	}
	F4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	qA = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[1])))
	F6 = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[46])))
	F7 = m.Env.PyDict_SetItem(m, F5, F6, cw)
	a = m.M
	if !(0 <= F7) {
		b = aS
		c = qz
		d = aY
		e = 0
		f = aH
		g = cw
		goto a
	}
	qB = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qB {
		goto ce
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = qC
	if qC != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ce:
	qD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < qD {
		goto cf
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = qE
	if qE != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cf:
	qF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < qF {
		goto cg
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = qG
	if qG != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cg:
	qH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < qH {
		goto ch
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = qI
	if qI != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ch:
	F8 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[40])))
	da = Fn6809(m, F9)
	a = m.M
	if da == 0 {
		i = 1
		j = 495
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = da
	qJ = 495
	gL = 0
	an = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if an == gL {
		dj = qJ
		dk = da
		dl = gL
		goto p
	}
	qK = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < qK {
		goto ci
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = qL
	if qL != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ci:
	qM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qM {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = qM + 1
gp:
	O = Fn6810(m, an)
	a = m.M
	if O == 0 {
		vf = qJ
		hn = an
		vg = gL
		goto bJ
	}
	qN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qN {
		goto cj
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qO
	if qO != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cj:
	gM = 0
	d0 = 495
	ao = Fn6811(m, O)
	a = m.M
	if ao == gM {
		dm = O
		dn = d0
		do = an
		dp = gM
		goto o
	}
	gN = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[47])))
	Ga = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[53])))
	Gb = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[137])))
	w = Fn6812(m, ao, O, qP, qP, Ga, Gb)
	a = m.M
	if w == 0 {
		b = O
		c = d0
		d = an
		e = gM
		f = ao
		g = 0
		goto a
	}
	if O == an {
		goto gq
	}
	qQ = 0
	Gc = m.G1
	Gd = m.Env.PyDict_SetItemString(m, w, Gc+83216, an)
	a = m.M
	if Gd < qQ {
		b = O
		c = d0
		d = an
		e = qQ
		f = ao
		g = w
		goto a
	}
gq:
	qR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qR {
		goto ck
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qS
	if qS != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ck:
	gO = 0
	d1 = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[138])))
	Gf = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[53])))
	Gg = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	Gh = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[139])))
	bA = Fn6814(m, d1+718624, gO, Ge, gO, Gf, Gg, Gh)
	a = m.M
	if bA == 0 {
		b = O
		c = 506
		d = gO
		e = 0
		f = ao
		g = w
		goto a
	}
	Gi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	Gj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Gk = m.G9
	Gl = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[94])))
	if Gj != Gk {
		goto gr
	}
	Gm = m.Env.PyDict_SetItem(m, w, qT, bA)
	a = m.M
	qU = Gm
gs:
	if 0 <= qU {
		goto gt
	}
	b = O
	c = 506
	d = bA
	e = 0
	f = ao
	g = w
	goto a
gr:
	Gn = m.Env.PyObject_SetItem(m, w, qT, bA)
	a = m.M
	qU = Gn
	goto gs
gt:
	qV = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qV {
		goto cl
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qW
	if qW != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cl:
	gP = 0
	d2 = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[140])))
	Gp = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[53])))
	Gq = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	Gr = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[141])))
	bB = Fn6814(m, d2+718640, gP, Go, gP, Gp, Gq, Gr)
	a = m.M
	if bB == 0 {
		b = O
		c = 509
		d = gP
		e = 0
		f = ao
		g = w
		goto a
	}
	Gs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	Gt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Gu = m.G9
	Gv = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[59])))
	if Gt != Gu {
		goto gu
	}
	Gw = m.Env.PyDict_SetItem(m, w, qX, bB)
	a = m.M
	qY = Gw
gv:
	if 0 <= qY {
		goto gw
	}
	b = O
	c = 509
	d = bB
	e = 0
	f = ao
	g = w
	goto a
gu:
	Gx = m.Env.PyObject_SetItem(m, w, qX, bB)
	a = m.M
	qY = Gx
	goto gv
gw:
	qZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qZ {
		goto cm
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = q0
	if q0 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cm:
	gQ = 0
	d3 = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[142])))
	Gz = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[53])))
	GA = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[1])))
	GB = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[143])))
	bC = Fn6814(m, d3+718656, gQ, Gy, gQ, Gz, GA, GB)
	a = m.M
	if bC == 0 {
		b = O
		c = 512
		d = gQ
		e = 0
		f = ao
		g = w
		goto a
	}
	GC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	GD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	GE = m.G9
	GF = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[63])))
	if GD != GE {
		goto gx
	}
	GG = m.Env.PyDict_SetItem(m, w, q1, bC)
	a = m.M
	q2 = GG
gy:
	if 0 <= q2 {
		goto gz
	}
	b = O
	c = 512
	d = bC
	e = 0
	f = ao
	g = w
	goto a
gx:
	GH = m.Env.PyObject_SetItem(m, w, q1, bC)
	a = m.M
	q2 = GH
	goto gy
gz:
	q3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < q3 {
		goto cn
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = q4
	if q4 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cn:
	GI = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[47])))
	cx = Fn6816(m, ao, GJ, O, w)
	a = m.M
	if cx == 0 {
		hj = O
		hk = d0
		hl = ao
		hm = w
		goto E
	}
	GK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	q5 = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[1])))
	GM = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[47])))
	GN = m.Env.PyDict_SetItem(m, GL, GM, cx)
	a = m.M
	if !(0 <= GN) {
		b = O
		c = d0
		d = cx
		e = 0
		f = ao
		g = w
		goto a
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < q6 {
		goto co
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = q7
	if q7 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
co:
	q8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < q8 {
		goto cp
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = q9
	if q9 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cp:
	ra = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ra {
		goto cq
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = rb
	if rb != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cq:
	rc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < rc {
		goto cr
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = rd
	if rd != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cr:
	gR = 0
	d4 = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[144])))
	GP = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[53])))
	GQ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	GR = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[145])))
	cy = Fn6814(m, d4+718672, gR, GO, gR, GP, GQ, GR)
	a = m.M
	if cy == 0 {
		i = 1
		j = 534
		goto b
	}
	GS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	re = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[1])))
	GU = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[144])))
	GV = m.Env.PyDict_SetItem(m, GT, GU, cy)
	a = m.M
	if !(0 <= GV) {
		aL = cy
		aM = 534
		aN = gR
		aO = 0
		goto i
	}
	rf = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < rf {
		goto cs
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = rg
	if rg != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cs:
	GW = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = GX
	db = Fn6808(m, h+48, 1)
	a = m.M
	if db == 0 {
		i = 1
		j = 545
		goto b
	}
	rh = 0
	ri = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[1])))
	GZ = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[147])))
	G2 = m.Env.PyDict_SetItem(m, GY, GZ, db)
	a = m.M
	if !(rh <= G2) {
		aL = db
		aM = 545
		aN = rh
		aO = 0
		goto i
	}
	rj = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < rj {
		goto ct
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = rk
	if rk != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
ct:
	rl = 0
	fd = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[4])))
	rm = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[148])))
	Ha = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[53])))
	Hb = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[149])))
	k = Fn6812(m, rl, G4, rm, rm, Ha, Hb)
	a = m.M
	if k == 0 {
		i = 1
		j = 548
		goto b
	}
	gS = 551
	d5 = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[150])))
	rn = 0
	Hd = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[53])))
	He = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	Hf = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[151])))
	dc = Fn6814(m, d5+718688, 1, Hc, rn, Hd, He, Hf)
	a = m.M
	if dc == rn {
		aI = k
		aJ = gS
		aK = rl
		goto h
	}
	Hg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = dc
	ro = 0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ro
	Hh = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[152])))
	cz = Fn6815(m, Hi, h+52, -2147483647)
	a = m.M
	rp = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < rp {
		goto cu
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = rq
	if rq != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cu:
	if cz == 0 {
		aI = k
		aJ = gS
		aK = ro
		goto h
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Hk = m.G9
	Hl = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[153])))
	if Hj != Hk {
		goto gA
	}
	Hm = m.Env.PyDict_SetItem(m, k, rr, cz)
	a = m.M
	rs = Hm
gB:
	rt = 0
	if rs < rt {
		a0 = k
		a1 = gS
		a2 = cz
		a3 = rt
		goto j
	}
	ru = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ru {
		goto cv
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = rv
	if rv != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cv:
	fe = 0
	rw = 557
	d6 = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[154])))
	Hp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[53])))
	Hq = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	Hr = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[155])))
	bD = Fn6814(m, d6+718704, fe, Ho, fe, Hp, Hq, Hr)
	a = m.M
	if bD == fe {
		aI = k
		aJ = rw
		aK = fe
		goto h
	}
	Hs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	Ht = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Hu = m.G9
	Hv = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[94])))
	if Ht != Hu {
		goto gC
	}
	Hw = m.Env.PyDict_SetItem(m, k, rx, bD)
	a = m.M
	ry = Hw
gD:
	rz = 0
	if ry < rz {
		a0 = k
		a1 = rw
		a2 = bD
		a3 = rz
		goto j
	}
	rA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < rA {
		goto cw
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = rB
	if rB != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cw:
	ff = 0
	rC = 560
	d7 = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[156])))
	Hz = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[53])))
	HA = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[1])))
	HB = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[157])))
	bE = Fn6814(m, d7+718720, ff, Hy, ff, Hz, HA, HB)
	a = m.M
	if bE == ff {
		aI = k
		aJ = rC
		aK = ff
		goto h
	}
	HC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	HD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	HE = m.G9
	HF = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[158])))
	if HD != HE {
		goto gE
	}
	HG = m.Env.PyDict_SetItem(m, k, rD, bE)
	a = m.M
	rE = HG
gF:
	rF = 0
	if rE < rF {
		a0 = k
		a1 = rC
		a2 = bE
		a3 = rF
		goto j
	}
	rG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < rG {
		goto cx
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = rH
	if rH != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cx:
	fg = 0
	rI = 567
	d8 = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[159])))
	HJ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[53])))
	HK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[1])))
	HL = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[160])))
	bF = Fn6814(m, d8+718736, fg, HI, fg, HJ, HK, HL)
	a = m.M
	if bF == fg {
		aI = k
		aJ = rI
		aK = fg
		goto h
	}
	HM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	HN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	HO = m.G9
	HP = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[161])))
	if HN != HO {
		goto gG
	}
	HQ = m.Env.PyDict_SetItem(m, k, rJ, bF)
	a = m.M
	rK = HQ
gH:
	rL = 0
	if rK < rL {
		a0 = k
		a1 = rI
		a2 = bF
		a3 = rL
		goto j
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < rM {
		goto cy
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = rN
	if rN != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cy:
	fh = 0
	rO = 578
	d9 = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[162])))
	HT = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[53])))
	HU = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[1])))
	HV = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[163])))
	bG = Fn6814(m, d9+718752, fh, HS, fh, HT, HU, HV)
	a = m.M
	if bG == fh {
		aI = k
		aJ = rO
		aK = fh
		goto h
	}
	HW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	HX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	HY = m.G9
	HZ = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[164])))
	if HX != HY {
		goto gI
	}
	H0 = m.Env.PyDict_SetItem(m, k, rP, bG)
	a = m.M
	rQ = H0
gJ:
	rR = 0
	if rQ < rR {
		a0 = k
		a1 = rO
		a2 = bG
		a3 = rR
		goto j
	}
	rS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rS {
		goto cz
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rT
	if rT != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cz:
	fi = 0
	rU = 598
	ea = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[165])))
	H3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[53])))
	H4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1])))
	H5 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[166])))
	bH = Fn6814(m, ea+718768, fi, H2, fi, H3, H4, H5)
	a = m.M
	if bH == fi {
		aI = k
		aJ = rU
		aK = fi
		goto h
	}
	H6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	H7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	H8 = m.G9
	H9 = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[167])))
	if H7 != H8 {
		goto gK
	}
	Ia = m.Env.PyDict_SetItem(m, k, rV, bH)
	a = m.M
	rW = Ia
gL:
	rX = 0
	if rW < rX {
		a0 = k
		a1 = rU
		a2 = bH
		a3 = rX
		goto j
	}
	rY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < rY {
		goto cA
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = rZ
	if rZ != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cA:
	fj = 0
	r0 = 611
	eb = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[168])))
	Id = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[53])))
	Ie = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	If = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[169])))
	a4 = Fn6814(m, eb+718784, fj, Ic, fj, Id, Ie, If)
	a = m.M
	if a4 == fj {
		aI = k
		aJ = r0
		aK = fj
		goto h
	}
	Ig = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	Ih = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = gT
	r1 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < r1 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = r1 + 1
gM:
	Ii = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Ij = m.G9
	Ik = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[171])))
	if Ii != Ij {
		goto gN
	}
	Il = m.Env.PyDict_SetItem(m, k, r2, a4)
	a = m.M
	r3 = Il
gO:
	r4 = 0
	if r3 < r4 {
		a0 = k
		a1 = r0
		a2 = a4
		a3 = r4
		goto j
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < r5 {
		goto cB
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = r6
	if r6 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cB:
	r7 = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[4])))
	Io = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[148])))
	r8 = 548
	Ip = m.G8
	cA = Fn6816(m, Ip, Io, In, k)
	a = m.M
	if cA == 0 {
		dq = k
		dr = r8
		goto n
	}
	Iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	r9 = 0
	sa = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[1])))
	Is = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[148])))
	It = m.Env.PyDict_SetItem(m, Ir, Is, cA)
	a = m.M
	if It < r9 {
		a0 = k
		a1 = r8
		a2 = cA
		a3 = r9
		goto j
	}
	sb = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < sb {
		goto cC
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = sc
	if sc != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cC:
	sd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < sd {
		goto cD
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = se
	if se != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cD:
	Iu = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[148])))
	cB = Fn6809(m, Iv)
	a = m.M
	if cB != 0 {
		goto gP
	}
	i = 1
	j = 616
	goto b
gA:
	Hn = m.Env.PyObject_SetItem(m, k, rr, cz)
	a = m.M
	rs = Hn
	goto gB
gC:
	Hx = m.Env.PyObject_SetItem(m, k, rx, bD)
	a = m.M
	ry = Hx
	goto gD
gE:
	HH = m.Env.PyObject_SetItem(m, k, rD, bE)
	a = m.M
	rE = HH
	goto gF
gG:
	HR = m.Env.PyObject_SetItem(m, k, rJ, bF)
	a = m.M
	rK = HR
	goto gH
gI:
	H1 = m.Env.PyObject_SetItem(m, k, rP, bG)
	a = m.M
	rQ = H1
	goto gJ
gK:
	Ib = m.Env.PyObject_SetItem(m, k, rV, bH)
	a = m.M
	rW = Ib
	goto gL
gN:
	Im = m.Env.PyObject_SetItem(m, k, r2, a4)
	a = m.M
	r3 = Im
	goto gO
gP:
	gU = 0
	sf = 616
	Iw = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[40])))
	dd = Fn6809(m, Ix)
	a = m.M
	if dd == gU {
		aI = cB
		aJ = sf
		aK = gU
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = dd
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cB
	ap = m.Env.PyTuple_FromArray(m, h+48, int32(2))
	a = m.M
	if ap == 0 {
		sg = 0
		b = cB
		c = sf
		d = gU
		e = sg
		f = dd
		g = sg
		goto a
	}
	sh = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < sh {
		goto cE
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = si
	if si != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cE:
	sj = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < sj {
		goto cF
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = sk
	if sk != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
cF:
	sl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sl {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = sl + 1
gQ:
	aT = Fn6810(m, ap)
	a = m.M
	if aT != 0 {
		goto gR
	}
	va = 616
	hh = ap
gS:
	fm = 0
	z = va
	A = fm
	B = hh
	C = fm
	r = hh
	D = fm
	E = fm
	goto d
gR:
	sm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sm {
		goto cG
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sn
	if sn != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cG:
	gV = 0
	ec = 616
	a5 = Fn6811(m, aT)
	a = m.M
	if a5 == gV {
		u6 = aT
		u7 = ec
		u8 = gV
		u9 = ap
		goto cH
	}
	gW = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[44])))
	Iy = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[53])))
	Iz = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[172])))
	ae = Fn6812(m, a5, aT, so, so, Iy, Iz)
	a = m.M
	if ae != 0 {
		goto gT
	}
	b = aT
	c = ec
	d = ap
	e = gV
	f = a5
	g = 0
	goto a
cH:
	dm = u6
	dn = u7
	do = u9
	dp = u8
	goto o
gT:
	if aT == ap {
		goto gU
	}
	sp = 0
	IA = m.G1
	IB = m.Env.PyDict_SetItemString(m, ae, IA+83216, ap)
	a = m.M
	if !(sp <= IB) {
		b = aT
		c = ec
		d = ap
		e = sp
		f = a5
		g = ae
		goto a
	}
gU:
	sq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sq {
		goto cI
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sr
	if sr != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cI:
	gX = 0
	ed = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[173])))
	ID = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[53])))
	IE = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	IF = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[174])))
	bI = Fn6814(m, ed+718800, gX, IC, gX, ID, IE, IF)
	a = m.M
	if bI != 0 {
		goto gV
	}
	bL = 627
	bM = gX
m:
	b = aT
	c = bL
	d = bM
	e = 0
	f = a5
	g = ae
	goto a
gW:
	sF = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < sF {
		goto cJ
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = sG
	if sG != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cJ:
	sH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < sH {
		goto cK
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = sI
	if sI != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cK:
	sJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < sJ {
		goto cL
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = sK
	if sK != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cL:
	sL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < sL {
		goto cM
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = sM
	if sM != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cM:
	Jc = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[148])))
	cD = Fn6809(m, Jd)
	a = m.M
	if cD != 0 {
		goto gX
	}
	i = 1
	j = 690
	goto b
gV:
	IG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	IH = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	II = m.G9
	IJ = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[59])))
	if IH != II {
		goto gY
	}
	IK = m.Env.PyDict_SetItem(m, ae, ss, bI)
	a = m.M
	st = IK
gZ:
	if 0 <= st {
		goto g0
	}
	bL = 627
	bM = bI
	goto m
gY:
	IL = m.Env.PyObject_SetItem(m, ae, ss, bI)
	a = m.M
	st = IL
	goto gZ
g0:
	su = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < su {
		goto cN
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = sv
	if sv != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cN:
	gY = 0
	ee = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[175])))
	IN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[53])))
	IO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	IP = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[176])))
	bJ = Fn6814(m, ee+718816, gY, IM, gY, IN, IO, IP)
	a = m.M
	if bJ == 0 {
		bL = 630
		bM = gY
		goto m
	}
	IQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	IR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	IS = m.G9
	IT = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[63])))
	if IR != IS {
		goto g1
	}
	IU = m.Env.PyDict_SetItem(m, ae, sw, bJ)
	a = m.M
	sx = IU
g2:
	if 0 <= sx {
		goto g3
	}
	bL = 630
	bM = bJ
	goto m
g1:
	IV = m.Env.PyObject_SetItem(m, ae, sw, bJ)
	a = m.M
	sx = IV
	goto g2
g3:
	sy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < sy {
		goto cO
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = sz
	if sz != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cO:
	gZ = 0
	ef = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[177])))
	IX = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[53])))
	IY = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[1])))
	IZ = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[178])))
	bK = Fn6814(m, ef+718832, gZ, IW, gZ, IX, IY, IZ)
	a = m.M
	if bK == 0 {
		bL = 684
		bM = gZ
		goto m
	}
	I0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	I1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	I2 = m.G9
	I3 = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[179])))
	if I1 != I2 {
		goto g4
	}
	I4 = m.Env.PyDict_SetItem(m, ae, sA, bK)
	a = m.M
	sB = I4
g5:
	if 0 <= sB {
		goto g6
	}
	bL = 684
	bM = bK
	goto m
g4:
	I5 = m.Env.PyObject_SetItem(m, ae, sA, bK)
	a = m.M
	sB = I5
	goto g5
g6:
	sC = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < sC {
		goto cP
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = sD
	if sD != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cP:
	I6 = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[44])))
	cC = Fn6816(m, a5, I7, aT, ae)
	a = m.M
	if cC == 0 {
		bL = ec
		bM = 0
		goto m
	}
	I8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	sE = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[1])))
	Ja = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[44])))
	Jb = m.Env.PyDict_SetItem(m, I9, Ja, cC)
	a = m.M
	if 0 <= Jb {
		goto gW
	}
	bL = ec
	bM = cC
	goto m
gX:
	g0 = 0
	sN = 690
	Je = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[41])))
	de = Fn6809(m, Jf)
	a = m.M
	if de == g0 {
		aI = cD
		aJ = sN
		aK = g0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = de
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cD
	aq = m.Env.PyTuple_FromArray(m, h+48, int32(2))
	a = m.M
	if aq == 0 {
		sO = 0
		b = cD
		c = sN
		d = g0
		e = sO
		f = de
		g = sO
		goto a
	}
	sP = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < sP {
		goto cQ
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = sQ
	if sQ != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cQ:
	sR = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < sR {
		goto cR
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = sS
	if sS != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
cR:
	sT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < sT {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = sT + 1
g7:
	aZ = Fn6810(m, aq)
	a = m.M
	if aZ == 0 {
		sU = 0
		aw = 690
		ax = sU
		ay = aq
		az = aq
		aA = sU
		goto f
	}
	sV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < sV {
		goto cS
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = sW
	if sW != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cS:
	sX = 0
	fk = 690
	bN = Fn6811(m, aZ)
	a = m.M
	if bN == 0 {
		sY = 0
		b = aZ
		c = fk
		d = sY
		e = sX
		f = sY
		g = aq
		goto a
	}
	g1 = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[42])))
	Jg = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[53])))
	Jh = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[180])))
	o = Fn6812(m, bN, aZ, sZ, sZ, Jg, Jh)
	a = m.M
	if o != 0 {
		goto g8
	}
	s1 = 0
	s2 = sX
g9:
	b = aZ
	c = fk
	d = s1
	e = s2
	f = bN
	g = aq
	goto a
cT:
	s3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < s3 {
		goto cU
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = s4
	if s4 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cU:
	g2 = 0
	eg = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[181])))
	Jl = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[53])))
	Jm = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[1])))
	Jn = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[182])))
	df = Fn6814(m, eg+718848, 1, Jk, g2, Jl, Jm, Jn)
	a = m.M
	if df == g2 {
		u5 = g2
		goto cV
	}
	Jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = df
	s5 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = s5
	Jp = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[152])))
	cE = Fn6815(m, Jq, h+52, -2147483647)
	a = m.M
	s6 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < s6 {
		goto cW
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = s7
	if s7 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
cW:
	if cE == 0 {
		u5 = s5
		goto cV
	}
	Jr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Js = m.G9
	Jt = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[183])))
	if Jr != Js {
		goto ha
	}
	Ju = m.Env.PyDict_SetItem(m, o, s8, cE)
	a = m.M
	s9 = Ju
hb:
	if 0 <= s9 {
		goto hc
	}
	au = 703
	av = cE
g:
	b = aZ
	c = au
	d = o
	e = 0
	f = bN
	g = av
	goto a
g8:
	if aZ == aq {
		goto cT
	}
	s0 = 0
	Ji = m.G1
	Jj = m.Env.PyDict_SetItemString(m, o, Ji+83216, aq)
	a = m.M
	if s0 <= Jj {
		goto cT
	}
	s1 = o
	s2 = s0
	goto g9
cV:
	au = 703
	av = u5
	goto g
ha:
	Jv = m.Env.PyObject_SetItem(m, o, s8, cE)
	a = m.M
	s9 = Jv
	goto hb
hc:
	ta = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ta {
		goto cX
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = tb
	if tb != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cX:
	tc = 0
	eh = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[184])))
	Jx = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[53])))
	Jy = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	Jz = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[185])))
	bO = Fn6814(m, eh+718864, 8, Jw, tc, Jx, Jy, Jz)
	a = m.M
	if bO == 0 {
		au = 709
		av = tc
		goto g
	}
	JA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	JB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	JC = m.G9
	JD = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[186])))
	if JB != JC {
		goto hd
	}
	JE = m.Env.PyDict_SetItem(m, o, td, bO)
	a = m.M
	te = JE
he:
	if 0 <= te {
		goto hf
	}
	au = 709
	av = bO
	goto g
hd:
	JF = m.Env.PyObject_SetItem(m, o, td, bO)
	a = m.M
	te = JF
	goto he
hf:
	tf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < tf {
		goto cY
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = tg
	if tg != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cY:
	g3 = 0
	ei = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[187])))
	JH = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[53])))
	JI = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[1])))
	JJ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[188])))
	bP = Fn6814(m, ei+718880, g3, JG, g3, JH, JI, JJ)
	a = m.M
	if bP == 0 {
		au = 729
		av = g3
		goto g
	}
	JK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	JL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	JM = m.G9
	JN = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[189])))
	if JL != JM {
		goto hg
	}
	JO = m.Env.PyDict_SetItem(m, o, th, bP)
	a = m.M
	ti = JO
hh:
	if 0 <= ti {
		goto hi
	}
	au = 729
	av = bP
	goto g
hg:
	JP = m.Env.PyObject_SetItem(m, o, th, bP)
	a = m.M
	ti = JP
	goto hh
hi:
	tj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < tj {
		goto cZ
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = tk
	if tk != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cZ:
	g4 = 0
	ej = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[190])))
	JR = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[53])))
	JS = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	JT = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[191])))
	bQ = Fn6814(m, ej+718896, g4, JQ, g4, JR, JS, JT)
	a = m.M
	if bQ == 0 {
		au = 741
		av = g4
		goto g
	}
	JU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	JV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	JW = m.G9
	JX = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[192])))
	if JV != JW {
		goto hj
	}
	JY = m.Env.PyDict_SetItem(m, o, tl, bQ)
	a = m.M
	tm = JY
hk:
	if 0 <= tm {
		goto hl
	}
	au = 741
	av = bQ
	goto g
hj:
	JZ = m.Env.PyObject_SetItem(m, o, tl, bQ)
	a = m.M
	tm = JZ
	goto hk
hl:
	tn = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < tn {
		goto c0
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = to
	if to != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
c0:
	tp = 0
	ek = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[193])))
	J1 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[53])))
	J2 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[1])))
	J3 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[194])))
	bR = Fn6814(m, ek+718912, 8, J0, tp, J1, J2, J3)
	a = m.M
	if bR == 0 {
		au = 754
		av = tp
		goto g
	}
	J4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	J5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	J6 = m.G9
	J7 = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[195])))
	if J5 != J6 {
		goto hm
	}
	J8 = m.Env.PyDict_SetItem(m, o, tq, bR)
	a = m.M
	tr = J8
hn:
	if 0 <= tr {
		goto ho
	}
	au = 754
	av = bR
	goto g
hm:
	J9 = m.Env.PyObject_SetItem(m, o, tq, bR)
	a = m.M
	tr = J9
	goto hn
ho:
	ts = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ts {
		goto c1
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = tt
	if tt != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
c1:
	tu = 0
	el = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[196])))
	Kb = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[53])))
	Kc = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[1])))
	Kd = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[197])))
	bS = Fn6814(m, el+718928, 8, Ka, tu, Kb, Kc, Kd)
	a = m.M
	if bS == 0 {
		au = 758
		av = tu
		goto g
	}
	Ke = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	Kf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Kg = m.G9
	Kh = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[70])))
	if Kf != Kg {
		goto hp
	}
	Ki = m.Env.PyDict_SetItem(m, o, tv, bS)
	a = m.M
	tw = Ki
hq:
	if 0 <= tw {
		goto hr
	}
	au = 758
	av = bS
	goto g
hp:
	Kj = m.Env.PyObject_SetItem(m, o, tv, bS)
	a = m.M
	tw = Kj
	goto hq
hr:
	tx = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tx {
		goto c2
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ty
	if ty != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
c2:
	tz = 0
	em = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[198])))
	Kl = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[53])))
	Km = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[1])))
	Kn = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[199])))
	bT = Fn6814(m, em+718944, 8, Kk, tz, Kl, Km, Kn)
	a = m.M
	if bT == 0 {
		au = 761
		av = tz
		goto g
	}
	Ko = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	Kp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Kq = m.G9
	Kr = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[73])))
	if Kp != Kq {
		goto hs
	}
	Ks = m.Env.PyDict_SetItem(m, o, tA, bT)
	a = m.M
	tB = Ks
ht:
	if 0 <= tB {
		goto hu
	}
	au = 761
	av = bT
	goto g
hs:
	Kt = m.Env.PyObject_SetItem(m, o, tA, bT)
	a = m.M
	tB = Kt
	goto ht
hu:
	tC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tC {
		goto c3
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tD
	if tD != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
c3:
	Ku = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[42])))
	cF = Fn6816(m, bN, Kv, aZ, o)
	a = m.M
	if cF == 0 {
		au = fk
		av = 0
		goto g
	}
	Kw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	tE = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[1])))
	Ky = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[42])))
	Kz = m.Env.PyDict_SetItem(m, Kx, Ky, cF)
	a = m.M
	if Kz < 0 {
		au = fk
		av = cF
		goto g
	}
	tF = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < tF {
		goto c4
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = tG
	if tG != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
c4:
	tH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < tH {
		goto c5
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = tI
	if tI != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c5:
	tJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < tJ {
		goto c6
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = tK
	if tK != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
c6:
	tL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < tL {
		goto c7
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = tM
	if tM != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
c7:
	KA = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[40])))
	cG = Fn6809(m, KB)
	a = m.M
	if cG == 0 {
		i = 1
		j = 820
		goto b
	}
	g5 = 0
	tN = 820
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[41])))
	dg = Fn6809(m, KD)
	a = m.M
	if dg == g5 {
		aI = cG
		aJ = tN
		aK = g5
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = dg
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cG
	ar = m.Env.PyTuple_FromArray(m, h+48, int32(2))
	a = m.M
	if ar == 0 {
		tO = 0
		b = cG
		c = tN
		d = g5
		e = tO
		f = dg
		g = tO
		goto a
	}
	tP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < tP {
		goto c8
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = tQ
	if tQ != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
c8:
	tR = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < tR {
		goto c9
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = tS
	if tS != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
c9:
	tT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < tT {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = tT + 1
hv:
	aU = Fn6810(m, ar)
	a = m.M
	if aU == 0 {
		va = 820
		hh = ar
		goto gS
	}
	tU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < tU {
		goto da
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = tV
	if tV != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
da:
	g6 = 0
	en = 820
	a6 = Fn6811(m, aU)
	a = m.M
	if a6 == g6 {
		u6 = aU
		u7 = en
		u8 = g6
		u9 = ar
		goto cH
	}
	g7 = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[39])))
	KE = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[53])))
	KF = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[200])))
	y = Fn6812(m, a6, aU, tW, tW, KE, KF)
	a = m.M
	if y == 0 {
		b = aU
		c = en
		d = ar
		e = g6
		f = a6
		g = 0
		goto a
	}
	if aU == ar {
		goto hw
	}
	tX = 0
	KG = m.G1
	KH = m.Env.PyDict_SetItemString(m, y, KG+83216, ar)
	a = m.M
	if !(tX <= KH) {
		b = aU
		c = en
		d = ar
		e = tX
		f = a6
		g = y
		goto a
	}
hw:
	tY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < tY {
		goto db
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = tZ
	if tZ != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
db:
	g8 = 0
	eo = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[201])))
	KJ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[53])))
	KK = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	KL = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[202])))
	a7 = Fn6814(m, eo+718960, g8, KI, g8, KJ, KK, KL)
	a = m.M
	if a7 != 0 {
		goto hx
	}
	aV = 831
	aW = g8
k:
	b = aU
	c = aV
	d = aW
	e = 0
	f = a6
	g = y
	goto a
hx:
	KM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	KN = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = g9
	t0 = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < t0 {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = t0 + 1
hy:
	KO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	KP = m.G9
	KQ = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[94])))
	if KO != KP {
		goto hz
	}
	KR = m.Env.PyDict_SetItem(m, y, t1, a7)
	a = m.M
	t2 = KR
hA:
	if 0 <= t2 {
		goto hB
	}
	aV = 831
	aW = a7
	goto k
hz:
	KS = m.Env.PyObject_SetItem(m, y, t1, a7)
	a = m.M
	t2 = KS
	goto hA
hB:
	t3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < t3 {
		goto dc
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = t4
	if t4 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dc:
	ha = 0
	ep = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[204])))
	KU = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[53])))
	KV = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[1])))
	KW = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[205])))
	bU = Fn6814(m, ep+718976, ha, KT, ha, KU, KV, KW)
	a = m.M
	if bU == 0 {
		aV = 834
		aW = ha
		goto k
	}
	KX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	KY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	KZ = m.G9
	K0 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[59])))
	if KY != KZ {
		goto hC
	}
	K1 = m.Env.PyDict_SetItem(m, y, t5, bU)
	a = m.M
	t6 = K1
hD:
	if 0 <= t6 {
		goto hE
	}
	aV = 834
	aW = bU
	goto k
hC:
	K2 = m.Env.PyObject_SetItem(m, y, t5, bU)
	a = m.M
	t6 = K2
	goto hD
hE:
	t7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < t7 {
		goto dd
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = t8
	if t8 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
dd:
	hb = 0
	eq = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[206])))
	K4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[53])))
	K5 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[1])))
	K6 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[207])))
	bV = Fn6814(m, eq+718992, hb, K3, hb, K4, K5, K6)
	a = m.M
	if bV == 0 {
		aV = 837
		aW = hb
		goto k
	}
	K7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	K8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	K9 = m.G9
	La = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[63])))
	if K8 != K9 {
		goto hF
	}
	Lb = m.Env.PyDict_SetItem(m, y, t9, bV)
	a = m.M
	ua = Lb
hG:
	if 0 <= ua {
		goto hH
	}
	aV = 837
	aW = bV
	goto k
hF:
	Lc = m.Env.PyObject_SetItem(m, y, t9, bV)
	a = m.M
	ua = Lc
	goto hG
hH:
	ub = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ub {
		goto de
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = uc
	if uc != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
de:
	ud = 0
	er = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[208])))
	Le = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[53])))
	Lf = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[1])))
	Lg = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[209])))
	bW = Fn6814(m, er+719008, 8, Ld, ud, Le, Lf, Lg)
	a = m.M
	if bW == 0 {
		aV = 840
		aW = ud
		goto k
	}
	Lh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	Li = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Lj = m.G9
	Lk = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[70])))
	if Li != Lj {
		goto hI
	}
	Ll = m.Env.PyDict_SetItem(m, y, ue, bW)
	a = m.M
	uf = Ll
hJ:
	if 0 <= uf {
		goto hK
	}
	aV = 840
	aW = bW
	goto k
hI:
	Lm = m.Env.PyObject_SetItem(m, y, ue, bW)
	a = m.M
	uf = Lm
	goto hJ
hK:
	ug = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ug {
		goto df
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = uh
	if uh != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
df:
	ui = 0
	es = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[210])))
	Lo = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[53])))
	Lp = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1])))
	Lq = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[211])))
	bX = Fn6814(m, es+719024, 8, Ln, ui, Lo, Lp, Lq)
	a = m.M
	if bX == 0 {
		aV = 843
		aW = ui
		goto k
	}
	Lr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	Ls = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Lt = m.G9
	Lu = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[73])))
	if Ls != Lt {
		goto hL
	}
	Lv = m.Env.PyDict_SetItem(m, y, uj, bX)
	a = m.M
	uk = Lv
hM:
	if 0 <= uk {
		goto hN
	}
	aV = 843
	aW = bX
	goto k
hL:
	Lw = m.Env.PyObject_SetItem(m, y, uj, bX)
	a = m.M
	uk = Lw
	goto hM
hN:
	ul = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ul {
		goto dg
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = um
	if um != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dg:
	Lx = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[39])))
	cH = Fn6816(m, a6, Ly, aU, y)
	a = m.M
	if cH == 0 {
		aV = en
		aW = 0
		goto k
	}
	Lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	un = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[1])))
	LB = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[39])))
	LC = m.Env.PyDict_SetItem(m, LA, LB, cH)
	a = m.M
	if !(0 <= LC) {
		aV = en
		aW = cH
		goto k
	}
	uo = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < uo {
		goto dh
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = up
	if up != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
dh:
	uq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < uq {
		goto di
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ur
	if ur != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
di:
	us = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < us {
		goto dj
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ut
	if ut != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dj:
	uu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < uu {
		goto dk
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = uv
	if uv != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
dk:
	LD = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[40])))
	dh = Fn6809(m, LE)
	a = m.M
	if dh == 0 {
		i = 1
		j = 847
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = dh
	hc = 0
	uw = 847
	as = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if as == hc {
		aI = dh
		aJ = uw
		aK = hc
		goto h
	}
	ux = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ux {
		goto dl
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = uy
	if uy != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
dl:
	uz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < uz {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = uz + 1
hO:
	P = Fn6810(m, as)
	a = m.M
	if P == 0 {
		vb = uw
		vc = hc
		hi = as
		goto bU
	}
	uA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < uA {
		goto dm
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = uB
	if uB != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
dm:
	at = Fn6811(m, P)
	a = m.M
	if at == 0 {
		dj = 847
		dk = as
		dl = P
		goto p
	}
	fl = 847
	hd = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[49])))
	LF = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[53])))
	LG = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[212])))
	x = Fn6812(m, at, P, uC, uC, LF, LG)
	a = m.M
	if x == 0 {
		hj = at
		hk = fl
		hl = as
		hm = P
		goto E
	}
	if P == as {
		goto hP
	}
	uD = 0
	LH = m.G1
	LI = m.Env.PyDict_SetItemString(m, x, LH+83216, as)
	a = m.M
	if LI < uD {
		b = at
		c = fl
		d = x
		e = uD
		f = as
		g = P
		goto a
	}
hP:
	uE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < uE {
		goto dn
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = uF
	if uF != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
dn:
	he = 0
	et = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[213])))
	LK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[53])))
	LL = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[1])))
	LM = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[214])))
	bY = Fn6814(m, et+719040, he, LJ, he, LK, LL, LM)
	a = m.M
	if bY == 0 {
		b = at
		c = 850
		d = x
		e = he
		f = 0
		g = P
		goto a
	}
	LN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	LO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	LP = m.G9
	LQ = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[94])))
	if LO != LP {
		goto hQ
	}
	LR = m.Env.PyDict_SetItem(m, x, uG, bY)
	a = m.M
	uH = LR
hR:
	if 0 <= uH {
		goto hS
	}
	b = at
	c = 850
	d = x
	e = 0
	f = bY
	g = P
	goto a
hQ:
	LS = m.Env.PyObject_SetItem(m, x, uG, bY)
	a = m.M
	uH = LS
	goto hR
hS:
	uI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < uI {
		goto do
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = uJ
	if uJ != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
do:
	hf = 0
	eu = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[215])))
	LU = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[53])))
	LV = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[1])))
	LW = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[216])))
	bZ = Fn6814(m, eu+719056, hf, LT, hf, LU, LV, LW)
	a = m.M
	if bZ == 0 {
		b = at
		c = 854
		d = x
		e = hf
		f = 0
		g = P
		goto a
	}
	LX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	LY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	LZ = m.G9
	L0 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[59])))
	if LY != LZ {
		goto hT
	}
	L3 = m.Env.PyDict_SetItem(m, x, uK, bZ)
	a = m.M
	uL = L3
hU:
	if 0 <= uL {
		goto hV
	}
	b = at
	c = 854
	d = x
	e = 0
	f = bZ
	g = P
	goto a
hT:
	L5 = m.Env.PyObject_SetItem(m, x, uK, bZ)
	a = m.M
	uL = L5
	goto hU
hV:
	uM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < uM {
		goto dp
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = uN
	if uN != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dp:
	hg = 0
	ev = m.G1
	L7 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[217])))
	Ma = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[53])))
	Mb = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	Mc = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[218])))
	b0 = Fn6814(m, ev+719072, hg, L7, hg, Ma, Mb, Mc)
	a = m.M
	if b0 == 0 {
		b = at
		c = 858
		d = x
		e = hg
		f = 0
		g = P
		goto a
	}
	Md = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	Me = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Mf = m.G9
	Mg = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[63])))
	if Me != Mf {
		goto hW
	}
	Mh = m.Env.PyDict_SetItem(m, x, uO, b0)
	a = m.M
	uP = Mh
hX:
	if 0 <= uP {
		goto hY
	}
	b = at
	c = 858
	d = x
	e = 0
	f = b0
	g = P
	goto a
hW:
	Mi = m.Env.PyObject_SetItem(m, x, uO, b0)
	a = m.M
	uP = Mi
	goto hX
hY:
	uQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < uQ {
		goto dq
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = uR
	if uR != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dq:
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[49])))
	cI = Fn6816(m, at, Mk, P, x)
	a = m.M
	if cI == 0 {
		aL = at
		aM = fl
		aN = x
		aO = P
		goto i
	}
	Ml = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	uS = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[1])))
	Mn = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[49])))
	Mo = m.Env.PyDict_SetItem(m, Mm, Mn, cI)
	a = m.M
	if !(0 <= Mo) {
		b = at
		c = fl
		d = x
		e = 0
		f = cI
		g = P
		goto a
	}
	uT = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < uT {
		goto dr
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = uU
	if uU != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
dr:
	uV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < uV {
		goto ds
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = uW
	if uW != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ds:
	uX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < uX {
		goto dt
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = uY
	if uY != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
dt:
	uZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < uZ {
		goto du
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = u0
	if u0 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
du:
	di = m.Env.PyDict_New(m)
	a = m.M
	if di == 0 {
		goto c
	}
	u1 = 0
	u2 = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[1])))
	Mq = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[219])))
	Mr = m.Env.PyDict_SetItem(m, Mp, Mq, di)
	a = m.M
	if !(u1 <= Mr) {
		fs = 1
		ft = di
		fu = u1
		goto t
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < u3 {
		goto l
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = u4
	if u4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	goto l
dz:
	Mz = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mz != 0 {
		goto l
	}
	MA = m.G1
	MB = m.G3
	MC = *(*int32)(unsafe.Add(a, uint32(MB)))
	m.Env.PyErr_SetString(m, MC, MA+75322)
	a = m.M
	goto l
dB:
	vZ = 0
	goto dC
}
func Fn8345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i3, x9, b, ya, eN, yb, yc, yd, fY, i4, ye, yf, dt, i5, yg, fZ int32
	var yh, du, i6, i7, yi, yj, yk, i8, yl, f0, ym, yn, b9, yo, i9, yp int32
	var ja, yq, yr, jb, jc, ys, yt, yu, yv, jd, yw, je, jf, yx, yy, jg int32
	var jh, yz, f1, f2, eO, aX, ji, jj, jk, o, dv, yA, jl, bi, jm, yB int32
	var jn, dw, f3, bj, aY, jo, g, cJ, f, n, d, e, t, Q, R, bk int32
	var aj, eP, dx, dy, jp, yC, c, f4, jq, jr, js, yD, yE, jt, f5, yF int32
	var ju, jv, yG, yH, yI, yJ, yK, yL, yM, yN, yO, jw, yP, jx, yQ, yR int32
	var bl, yS, f6, yT, dz, yU, yV, f7, yW, yX, yY, yZ, bm, y0, y1, y2 int32
	var y3, y4, f8, jy, jz, y5, jA, y6, dA, f9, jB, jC, jD, jE, jF, y7 int32
	var ga, y8, dB, jG, jH, y9, za, zb, zc, zd, jI, ze, zf, jJ, gb, zg int32
	var jK, jL, zh, j, jM, jN, zi, jO, zj, jP, zk, zl, bn, zm, dC, zn int32
	var dD, zo, zp, gc, zq, zr, zs, zt, bo, zu, zv, zw, zx, zy, gd, jQ int32
	var jR, zz, jS, zA, dE, ge, jT, jU, jV, jW, zB, zC, jX, jY, jZ, zD int32
	var bQ, zE, zF, zG, zH, zI, zJ, j0, j1, zK, j2, eQ, j3, j4, j5, zL int32
	var gf, zM, dF, j6, j7, zN, zO, zP, j8, zQ, gg, zR, j9, ka, zS, gh int32
	var zT, dG, kb, kc, zU, zV, zW, zX, zY, kd, bp, zZ, ke, z0, kf, z1 int32
	var z2, aZ, z3, gi, kg, kh, ki, z4, z5, eR, eS, kj, kk, kl, km, cK int32
	var dH, kn, ko, z6, kp, kq, kr, ks, kt, z7, ca, z8, z9, Aa, Ab, Ac int32
	var ku, kv, Ad, eT, eU, kw, kx, cb, Ae, ky, Af, kz, Ag, Ah, a0, Ai int32
	var gj, kA, kB, kC, Aj, Ak, cL, dI, kD, kE, gk, gl, kF, kG, bR, eV int32
	var cc, eW, Al, kH, kI, kJ, kK, kL, Am, cd, An, Ao, Ap, Aq, Ar, kM int32
	var kN, As, eX, eY, kO, kP, kQ, kR, dJ, kS, dK, At, gm, ce, Au, kT int32
	var gn, kU, gp, kV, Av, cf, ac, ad, kW, Aw, Ax, kX, kY, kZ, Ay, cg int32
	var bq, Az, br, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, gq, eZ int32
	var lb, lc, cM, AA, ld, AB, le, ch, bS, AC, lf, AD, AE, AF, AG, AH int32
	var gr, AI, lg, gs, lh, AJ, li, gt, lj, AK, AL, gu, lk, ll, AM, lm int32
	var AN, AO, bs, AP, ln, e0, lo, AQ, lp, lq, dL, AR, AS, lr, ls, lt int32
	var lu, ci, lv, AT, dM, AU, AV, AW, AX, AY, a1, lw, lx, ly, lz, AZ int32
	var A0, lA, lB, A1, A2, dN, lC, lD, lE, lF, lG, A3, A4, A5, A6, lH int32
	var A7, lI, a2, lJ, lK, A8, A9, Ba, Bb, Bc, lL, lM, lN, lO, lP, Bd int32
	var gv, lQ, Be, Bf, dO, lR, lS, Bg, gw, lT, Bh, Bi, dP, lU, lV, lW int32
	var cj, e1, lX, lY, lZ, e2, l5, l6, l7, e3, l8, l9, ma, e4, mb, mc int32
	var md, me, mf, mg, mh, i, Bj, mi, Bk, mj, e5, mk, Bl, ml, mm, dQ int32
	var Bm, Bn, mn, mo, mp, mq, ck, mr, Bo, dR, Bp, Bq, Br, Bs, Bt, bt int32
	var ms, mt, Bu, Bv, mu, mv, Bw, Bx, mw, dS, gx, mx, my, mz, mA, By int32
	var mB, Bz, BA, BB, W, a3, BC, mC, mD, mE, BD, BE, BF, BG, BH, mF int32
	var mG, mH, mI, mJ, mK, BI, mL, BJ, mM, mN, BK, mO, BL, mP, BM, BN int32
	var aB, BO, BP, mQ, BQ, BR, BS, BT, BU, mR, mS, BV, mT, mU, mV, mW int32
	var BW, mX, BX, dT, mY, BY, mZ, BZ, B0, cl, m0, m1, gy, m2, m3, B1 int32
	var B2, B3, m4, B4, m5, B5, B6, e6, B7, B8, e7, B9, m6, Ca, gz, m7 int32
	var m8, m9, na, gA, Cb, nb, dU, nc, dV, nd, ne, Cc, nf, ng, nh, Cd int32
	var Ce, Cf, Cg, Ch, Ci, Cj, ni, Ck, Cl, nj, nk, nl, cm, nm, nn, no int32
	var Cm, np, Cn, nq, Co, Cp, e8, Cq, Cr, nr, Cs, aC, ns, Ct, gB, nt int32
	var nu, nv, Cu, V, U, nw, nx, Cv, Cw, Cx, ny, Cy, cn, nz, Cz, CA int32
	var cN, CB, CC, CD, nA, CE, nB, nC, cO, CF, CG, ak, CH, CI, nD, nE int32
	var CJ, ae, gC, nF, CK, dW, gD, nG, gE, nH, nI, nJ, nK, dX, nL, nM int32
	var gF, gG, gH, CL, CM, gI, nN, CN, CO, CP, CQ, gJ, CR, nO, CS, CT int32
	var gK, CU, nP, gL, CV, gM, nQ, nR, nS, nT, nU, CW, nV, CX, nW, CY int32
	var CZ, aD, C0, nX, C1, C2, C3, C4, C5, nY, nZ, C6, C7, n0, n1, n2 int32
	var n3, n4, dY, C8, n5, C9, Da, Db, Dc, n6, Dd, e9, gN, n7, n8, n9 int32
	var oa, dZ, ob, oc, gO, gP, gQ, De, Df, od, oe, Dg, gR, Dh, of, Di int32
	var bu, Dj, Dk, Dl, Dm, Dn, fa, og, oh, Do, Dp, Dq, Dr, Ds, oi, Dt int32
	var Du, Dv, Dw, Dx, oj, Dy, Dz, DA, DB, DC, bv, DD, DE, DF, DG, DH int32
	var fb, ok, ol, bT, DI, om, DJ, on, DK, oo, DL, gS, op, DM, DN, oq int32
	var or, os, k, l, h, af, bU, bV, DO, co, ot, cP, DP, gT, DQ, DR int32
	var ou, gU, ov, ow, gV, gW, DS, DT, cQ, gX, ox, oy, gY, DU, oz, oA int32
	var oB, oC, oD, DV, oE, gZ, cR, cS, DW, oF, oG, oH, DX, DY, oI, oJ int32
	var oK, oL, DZ, g0, D0, d0, oM, oN, D1, D2, D3, oO, D4, g1, D5, D6 int32
	var oP, D7, oQ, D8, D9, aE, Ea, X, oR, Eb, Ec, Ed, Ee, Ef, oS, oT int32
	var Eg, Eh, oU, oV, oW, Ei, g2, oX, Ej, cT, Ek, oY, oZ, o0, o1, o2 int32
	var o3, El, g3, Em, d1, o4, o5, En, Eo, Ep, o6, Eq, g4, Er, fc, Es int32
	var Et, cU, g5, o7, o8, g6, g7, g8, o9, pa, bW, fd, fe, Eu, Y, pb int32
	var pc, g9, pd, pe, ha, Ev, pf, pg, Ew, Ex, Ey, Ez, EA, ph, pi, pj int32
	var pk, EB, pl, hb, EC, ED, a4, ff, pm, pn, po, EE, pp, pq, pr, ps int32
	var pt, EF, EG, EH, EI, EJ, pu, pv, pw, px, py, S, pz, pA, EK, EL int32
	var EM, pB, a5, EN, EO, pC, fg, pD, EP, EQ, pE, ER, pF, ES, pG, fh int32
	var pH, pI, pJ, pK, bX, ET, hc, d2, pL, pM, EU, hd, EV, d3, pN, pO int32
	var EW, EX, EY, EZ, E0, pP, E1, T, pQ, pR, E2, pS, E3, pT, E4, E5 int32
	var ag, E6, he, E7, d4, E8, E9, hf, Fa, Fb, Fc, Fd, bw, Fe, Ff, Fg int32
	var Fh, Fi, hg, pU, pV, Fj, pW, Fk, d5, pX, pY, pZ, Fl, hh, Fm, d6 int32
	var p0, p1, Fn, Fo, Fp, Fq, Fr, p2, Fs, p3, Ft, p4, Fu, Fv, ah, Fw int32
	var hi, Fx, d7, Fy, Fz, hj, FA, FB, FC, FD, bx, FE, FF, FG, FH, FI int32
	var hk, p5, p6, FJ, p7, FK, d8, p8, p9, qa, FL, hl, FM, d9, qb, qc int32
	var FN, FO, FP, FQ, FR, qd, FS, qe, FT, qf, FU, FV, aF, FW, qg, FX int32
	var FY, FZ, F0, F1, qh, qi, qj, qk, ql, F2, F3, qm, F4, F5, qn, F6 int32
	var hm, F7, ea, qo, qp, F8, F9, Ga, qq, Gb, hn, Gc, fi, Gd, Ge, ho int32
	var eb, qr, qs, hp, hq, hr, qt, qu, bY, fj, fk, Gf, aa, qv, qw, hs int32
	var qx, qy, ht, Gg, qz, qA, Gh, Gi, Gj, Gk, Gl, qB, qC, qD, qE, Gm int32
	var qF, hu, Gn, Go, a6, fl, qG, qH, fm, Gp, qI, Gq, Gr, Gs, Gt, Gu int32
	var qJ, qK, qL, qM, Gv, qN, a7, Gw, Gx, qO, fn, qP, Gy, Gz, qQ, GA int32
	var qR, GB, qS, fo, qT, qU, qV, qW, GC, hv, cV, qX, GD, qY, qZ, q0 int32
	var GE, GF, GG, hw, q1, q2, q3, GH, hx, GI, ec, q4, q5, GJ, GK, GL int32
	var fp, GM, hy, GN, q6, GO, q7, q8, cp, hz, q9, ra, rb, GP, hA, GQ int32
	var GR, GS, GT, GU, rc, rd, re, rf, rg, hB, hC, hD, rh, ri, rj, rk int32
	var fq, fr, fs, rl, al, GV, rm, GW, rn, hE, ro, GX, rp, GY, GZ, rq int32
	var G3, G4, G6, rr, rs, hF, rt, ru, G7, rv, by, G8, G9, rw, am, rx int32
	var Ha, ft, Hb, hG, ed, ry, rz, hH, Hc, Z, rA, rB, rC, rD, Hd, rE int32
	var He, rF, Hf, Hg, ai, rG, hI, Hh, ee, Hi, Hj, hJ, Hk, Hl, Hm, bz int32
	var Hn, Ho, Hp, Hq, Hr, hK, rH, rI, Hs, ef, rJ, rK, rL, Ht, hL, Hu int32
	var fu, rM, rN, Hv, Hw, Hx, rO, rP, rQ, rR, Hy, hM, Hz, eg, rS, rT int32
	var HA, HB, HC, rU, bA, HD, HE, hN, hO, rV, rW, rX, rY, eh, rZ, cW int32
	var r0, ei, r1, r2, r3, r4, r5, cq, HF, HG, fv, hP, r6, r7, r8, r9 int32
	var sa, cX, ej, sb, HH, HI, sc, sd, se, sf, sg, sh, si, hQ, bZ, HJ int32
	var hR, HK, HL, sj, sk, sl, hS, HM, ek, fw, sm, sn, so, sp, sq, sr int32
	var HN, ss, st, su, sv, sw, HO, hT, HP, el, sx, sy, HQ, HR, HS, HT int32
	var HU, sz, sA, sB, an, HV, sC, HW, sD, fx, hU, sE, HX, sF, HY, HZ int32
	var sG, H0, H1, H2, sH, sI, hV, sJ, sK, H3, cr, sL, H4, H5, H6, fy int32
	var hW, sM, sN, sO, sP, sQ, sR, ab, H7, sS, H8, sT, H9, Ia, aG, Ib int32
	var sU, Ic, Id, Ie, If, Ig, sV, sW, sX, sY, sZ, s0, Ih, Ii, cY, hX int32
	var s1, s2, s3, Ij, Ik, Il, Im, In, Io, Ip, Iq, s4, s5, Ir, cZ, Is int32
	var em, s6, s7, s8, fz, s9, It, Iu, Iv, fA, Iw, ta, tb, tc, td, te int32
	var tf, tg, b0, b1, Ix, th, ti, Iy, Iz, tj, tk, tl, tm, a8, IA, tn int32
	var IB, to, IC, ID, tp, hY, IE, IF, IG, IH, tq, II, tr, hZ, IJ, ts int32
	var tt, tu, IK, tv, bB, IL, tw, h0, IM, h1, tx, ty, IN, h2, en, h3 int32
	var tz, IO, bC, tA, tB, tC, h4, tD, IP, h5, IQ, eo, tE, tF, IR, IS int32
	var IT, tG, ao, tH, IU, h6, IV, ep, tI, tJ, IW, IX, IY, tK, bD, IZ int32
	var I0, h7, h8, tL, tM, tN, tO, eq, c0, tP, tQ, er, tR, tS, tT, tU int32
	var I1, I2, I3, fB, h9, tV, tW, tX, tY, tZ, es, t0, t1, I4, I5, I6 int32
	var fC, t2, t3, t4, t5, t6, t7, ia, c1, c2, I7, ib, I8, I9, t8, t9 int32
	var ua, Ja, Jb, et, ic, eu, ub, uc, ud, Jc, c3, ue, uf, ug, uh, ui int32
	var Jd, id, Je, ev, uj, uk, Jf, Jg, Jh, ul, Ji, ie, Jj, cs, Jk, um int32
	var Jl, un, fD, ig, uo, Jm, up, Jn, Jo, uq, Jp, Jq, Jr, ur, us, ih int32
	var ut, uu, ct, Js, Jt, Ju, cu, uv, uw, ux, uy, uz, uA, uB, uC, Jv int32
	var ii, Jw, ew, uD, uE, Jx, Jy, Jz, JA, JB, uF, uG, bE, JC, JD, fE int32
	var ij, uH, uI, uJ, uK, uL, uM, uN, c4, JE, ex, uO, JF, uP, fF, fG int32
	var uQ, uR, ik, uS, uT, uU, uV, uW, JG, uX, uY, uZ, cv, cw, cx, u0 int32
	var u1, u2, u3, c5, JH, u4, u5, JI, JJ, il, ap, aq, ar, as, cy, cz int32
	var b2, b3, b4, b5, c6, JK, JL, JM, u6, a9, fH, u7, u8, u9, va, vb int32
	var vc, vd, JN, JO, JP, JQ, JR, JS, ve, vf, vg, vh, vi, fI, JT, vj int32
	var JU, vk, JV, vl, JW, JX, vm, vn, c7, c8, c9, da, ey, JY, vo, vp int32
	var cA, vq, vr, vs, JZ, im, J0, J1, J2, J3, J4, vt, vu, cB, cC, cD int32
	var cE, cF, vv, J5, ez, J6, J7, in, J8, J9, Ka, Kb, Kc, vw, bF, Kd int32
	var Ke, Kf, Kg, Kh, io, vx, vy, Ki, vz, vA, Kj, eA, Kk, Kl, ip, Km int32
	var Kn, Ko, Kp, Kq, vB, bG, Kr, Ks, Kt, Ku, Kv, iq, vC, vD, Kw, vE int32
	var vF, Kx, eB, Ky, Kz, ir, KA, KB, KC, KD, KE, vG, bH, KF, KG, KH int32
	var KI, KJ, is, vH, vI, KK, vJ, vK, KL, vL, KM, vM, KN, vN, KO, KP int32
	var bI, vO, vP, KQ, it, KR, fJ, vQ, vR, KS, KT, KU, vS, KV, vT, KW int32
	var KX, vU, KY, vV, KZ, K0, db, K1, K2, K3, cG, vW, iu, K4, K5, dc int32
	var iv, vX, vY, iw, ix, iy, vZ, v0, fK, b6, fL, K6, iz, v1, v2, v3 int32
	var v4, v5, v6, iA, v7, v8, v9, K7, wa, wb, wc, wd, we, iB, iC, wf int32
	var wg, wh, wi, eC, wj, wk, bJ, cH, wl, wm, wn, wo, wp, wq, K8, iD int32
	var K9, eD, wr, ws, La, Lb, Lc, wt, Ld, Le, iE, Lf, Lg, b7, Lh, Li int32
	var iF, dd, wu, wv, iG, iH, ww, wx, cI, fM, fN, Lj, bK, fO, wy, wz int32
	var wA, wB, wC, Lk, Ll, wD, wE, Lm, Ln, wF, fP, wG, Lo, Lp, wH, Lq int32
	var Lr, wI, Ls, wJ, fQ, Lt, wK, wL, eE, de, Lu, Lv, iI, df, Lw, Lx int32
	var wM, wN, iJ, Ly, Lz, LA, wO, wP, wQ, LB, wR, wS, wT, wU, wV, wW int32
	var wX, wY, wZ, w0, w1, eF, eG, eH, eI, eJ, aH, aI, aJ, aK, aL, aM int32
	var at, au, av, aw, ax, ay, az, aA, w2, iK, aN, aO, aP, aQ, w3, fR int32
	var w4, w5, w6, w7, eK, w8, w9, aR, aS, aT, aU, aV, u, v, w, x int32
	var y, z, A, B, xa, bL, LC, LD, fS, iL, xb, xc, xd, xe, xf, eL int32
	var xg, xh, LE, fT, xi, xj, xk, xl, LF, fU, xm, xn, xo, b8, LG, xp int32
	var xq, dg, dh, iM, iN, iO, xr, ba, bb, aW, bc, bd, be, bf, bg, bh int32
	var bM, bN, bO, bP, LH, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int32
	var i0, xs, xt, xu, p, C, D, q, E, F, G, H, r, s, I, J int32
	var K, L, N, O, P, fV, xv, xw, fW, xx, xy, xz, xA, fX, xB, xC int32
	var xD, xE, xF, xG, LI, i1, i2, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU int32
	var xV, xW, xX, xY, xZ, x0, x1, x2 int32
	var LJ, LK, x3, x4, x5, x6, LL, LM, x7, x8 int64
	var LN, LO, LP, eM, LQ float64
	_, _, _, _, _, _, _ = AR, A6, Bm, BB, Cj, GT, J3
	i3 = 0
	x9 = m.G0
	b = x9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i3
	ya = m.G5
	eN = *(*int32)(unsafe.Add(a, uint32(ya)))
	if 1073741823 < eN {
		goto bq
	}
	yb = m.G5
	*(*int32)(unsafe.Add(a, uint32(yb))) = eN + 1
	if eN == 1073741823 {
		goto bq
	}
	yc = m.G5
	*(*int32)(unsafe.Add(a, uint32(yc))) = eN + 2
bq:
	yd = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[220])))
	i4 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < i4 {
		dt = fY
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = i4 + 1
	ye = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[220])))
	dt = yf
eO:
	i5 = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[221])))
	fZ = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[222])))
	yh = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	du = m.Env.X_PyDict_GetItem_KnownHash(m, yg, fZ, yh)
	a = m.M
	if du == 0 {
		goto eP
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < i6 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = i6 + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = du
	b9 = du
eR:
	yo = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[223])))
	yp = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(yp)+64))
	if ja == 0 {
		goto eS
	}
	yq = m.G1
	yr = m.Env.Py_EnterRecursiveCall(m, yq+15237)
	a = m.M
	if yr != 0 {
		goto W
	}
	jb = 0
	jc = m.T0[ja].(func(*base.Module, int32, int32, int32) int32)(m, b9, i9, jb)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jc == jb {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jc
eU:
	ji = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ji {
		goto br
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jj
	if jj != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
br:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jk
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dv = m.Env.PySequence_List(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dv
	yA = m.G1
	jl = m.G5
	if dv != 0 {
		goto eV
	}
	bi = 0
	p = b
	C = dt
	D = bi
	q = jk
	E = yA + 1698
	F = jl
	G = bi
	H = 2917
	r = bi
	s = bi
	I = bi
	J = bi
	K = bi
	L = bi
	N = bi
	O = o
	P = jl
a:
	fV = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if fV == 0 {
		goto X
	}
	xv = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < xv {
		goto X
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = xw
	if xw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
X:
	fW = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if fW == 0 {
		goto Y
	}
	xx = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < xx {
		goto Y
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = xy
	if xy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
Y:
	if s == 0 {
		goto Z
	}
	xz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < xz {
		goto Z
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = xA
	if xA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	fX = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if fX == 0 {
		goto aa
	}
	xB = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < xB {
		goto aa
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = xC
	if xC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
aa:
	if r == 0 {
		goto ab
	}
	xD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < xD {
		goto ab
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = xE
	if xE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	if q == 0 {
		goto ac
	}
	xF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < xF {
		goto ac
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = xG
	if xG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	LI = m.G1
	Fn7966(m, LI+3923, H, E)
	a = m.M
	i1 = p
	i2 = 0
	di = C
	dj = D
	dk = F
	dl = G
	dm = I
	dn = J
	do = K
	dp = L
	dq = N
	dr = O
	ds = P
bs:
	if ds == 0 {
		goto ad
	}
	xH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < xH {
		goto ad
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = xI
	if xI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ad:
	if dk == 0 {
		goto ae
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < xJ {
		goto ae
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = xK
	if xK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ae:
	if di == 0 {
		goto af
	}
	xL = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < xL {
		goto af
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = xM
	if xM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
af:
	if dr == 0 {
		goto ag
	}
	xN = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < xN {
		goto ag
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = xO
	if xO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
ag:
	if dl == 0 {
		goto ah
	}
	xP = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < xP {
		goto ah
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = xQ
	if xQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ah:
	if dj == 0 {
		goto ai
	}
	xR = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < xR {
		goto ai
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = xS
	if xS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ai:
	if dq == 0 {
		goto aj
	}
	xT = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < xT {
		goto aj
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = xU
	if xU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aj:
	if dp == 0 {
		goto ak
	}
	xV = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < xV {
		goto ak
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = xW
	if xW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ak:
	if do == 0 {
		goto al
	}
	xX = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < xX {
		goto al
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = xY
	if xY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
al:
	if dn == 0 {
		goto am
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < xZ {
		goto am
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = x0
	if x0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
am:
	if dm == 0 {
		goto an
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < x1 {
		goto an
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = x2
	if x2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
an:
	m.G0 = i1 + 96
	return i2
ao:
	aX = 0
	p = b
	C = dt
	D = aX
	q = f1
	E = f2
	F = eO
	G = aX
	H = 2916
	r = aX
	s = aX
	I = aX
	J = aX
	K = aX
	L = aX
	N = aX
	O = aX
	P = eO
	goto a
bt:
	yz = m.G5
	f1 = jg
	f2 = jh
	eO = yz
	goto ao
eP:
	i7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i7 == 0 {
		goto bu
	}
	yi = m.G11
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	yk = m.Env.PyErr_GivenExceptionMatches(m, i7, yj)
	a = m.M
	if yk != 0 {
		goto eW
	}
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i8
	yl = m.G1
	jg = i8
	jh = yl + 1698
	goto bt
bu:
	f0 = Fn7969(m, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f0
	ym = m.G1
	yn = m.G5
	if f0 != 0 {
		b9 = f0
		goto eR
	}
	f1 = 0
	f2 = ym + 1698
	eO = yn
	goto ao
eW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
eS:
	je = 0
	jf = m.Env.PyObject_Call(m, b9, i9, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jf
	yx = m.G1
	yy = m.G5
	if jf != 0 {
		goto eU
	}
	f1 = je
	f2 = yx + 1698
	eO = yy
	goto ao
W:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jd
	yw = m.G1
	jg = jd
	jh = yw + 1698
	goto bt
eT:
	ys = m.Env.PyErr_Occurred(m)
	a = m.M
	if ys != 0 {
		goto W
	}
	yt = m.G1
	yu = m.G12
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	m.Env.PyErr_SetString(m, yv, yt+46857)
	a = m.M
	goto W
eV:
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jm
	yB = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	jn = m.G5
	if yB != 0 {
		goto eX
	}
	dw = 0
	iP = b
	iQ = dt
	iR = dw
	iS = jn
	iT = dv
	iU = jm
	iV = dw
	iW = dw
	iX = dw
	iY = o
	iZ = jn
	i0 = dw
eY:
	xs = m.G5
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	if xt <= 1073741823 {
		goto eZ
	}
	i1 = iP
	i2 = xs
	di = iQ
	dj = iR
	dk = iS
	dl = iT
	dm = iU
	dn = iV
	do = iW
	dp = iX
	dq = i0
	dr = iY
	ds = iZ
	goto bs
eX:
	f3 = b + 48 | 4
	bj = b + 52
	aY = 0
	jo = m.G5
	g = dt
	cJ = aY
	f = jo
	n = dv
	d = aY
	e = aY
	t = aY
	Q = aY
	R = jo
	bk = aY
	aj = aY
	eP = aY
	dx = aY
	dy = aY
e0:
	jp = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[220])))
	c = Fn8199(m, n, yC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	if c != 0 {
		goto e1
	}
	f4 = 0
	p = b
	C = g
	D = cJ
	q = f4
	E = jp + 1698
	F = f
	G = n
	H = 2919
	r = f4
	s = f4
	I = d
	J = e
	K = t
	L = Q
	N = bk
	O = o
	P = R
	goto a
e2:
	iP = b
	iQ = ba
	iR = c
	iS = bb
	iT = aW
	iU = bc
	iV = bd
	iW = be
	iX = bf
	iY = o
	iZ = bg
	i0 = bh
	goto eY
e1:
	if cJ == 0 {
		goto ap
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jq {
		goto ap
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jr
	if jr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if c != o {
		goto e3
	}
	js = *(*int32)(unsafe.Add(a, uint32(g)+4))
	yD = m.G36
	yE = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[224])))
	if js != yD {
		goto e4
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f5&1 == 0 {
		goto e5
	}
	yF = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	b8 = yF
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	LG = m.G1
	if b8 != 0 {
		goto e6
	}
	dg = LG + 1698
	dh = 2921
w:
	iM = 0
	iN = dg
	iO = dh
bv:
	xr = 0
	p = b
	C = g
	D = c
	q = iM
	E = iN
	F = f
	G = n
	H = iO
	r = xr
	s = xr
	I = d
	J = e
	K = t
	L = Q
	N = bk
	O = o
	P = R
	goto a
i:
	LH = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if LH != 0 {
		g = ba
		cJ = c
		f = bb
		n = aW
		d = bc
		e = bd
		t = be
		Q = bf
		R = bg
		bk = bh
		aj = bM
		eP = bN
		dx = bO
		dy = bP
		goto e0
	}
	goto e2
aq:
	LC = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	LD = m.G43
	if LC == LD {
		goto e7
	}
	xf = 0
	eL = bL
	xg = -2147483644
	xh = f3
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xf
	LE = Fn7958(m, eL, xh, xg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = LE
	fT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fT == 0 {
		goto ar
	}
	xi = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < xi {
		goto ar
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = xj
	if xj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	xk = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < xk {
		goto bw
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = xl
	if xl != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bw:
	LF = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fU != 0 {
		goto e9
	}
	iM = 0
	iN = LF + 1698
	iO = 2925
	goto bv
bx:
	if bk == 0 {
		goto as
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jM {
		goto as
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jN
	if jN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if eP != 0 {
		kS = 1
		goto by
	}
	zi = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[225])))
	zj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(zj)+72))
	if jP == 0 {
		goto fa
	}
	zk = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, c, jO)
	a = m.M
	bn = zk
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	zm = m.G1
	dC = 2930
	if bn != 0 {
		goto fc
	}
	aR = zm + 1698
	aS = dC
	aT = t
	aU = Q
	aV = R
h:
	u = 0
	v = aR
	w = aS
	x = d
	y = e
	z = aT
	A = aU
	B = aV
b:
	xa = 0
	p = b
	C = g
	D = c
	q = u
	E = v
	F = f
	G = n
	H = w
	r = xa
	s = xa
	I = x
	J = y
	K = z
	L = A
	N = j
	O = o
	P = B
	goto a
fd:
	jK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ju != 0 {
		goto fe
	}
	jL = jK
ff:
	zh = m.Env.PyLong_FromLong(m, jL+-1)
	a = m.M
	b8 = zh
	goto v
e3:
	yO = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[225])))
	yP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(yP)+72))
	if jx == 0 {
		goto fg
	}
	yQ = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, c, jw)
	a = m.M
	bl = yQ
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	yS = m.G1
	f6 = 2923
	if bl != 0 {
		goto fi
	}
	dg = yS + 1698
	dh = f6
	goto w
e4:
	yL = m.G35
	if js != yL {
		goto fj
	}
	LN = *(*float64)(unsafe.Add(a, uint32(g)+8))
	yM = m.Env.PyFloat_FromDouble(m, base.F64_add(LN, float64(-1)))
	a = m.M
	b8 = yM
	goto v
e5:
	ju = f5 & 2
	jv = int32(uint32(f5) >> 3)
	if jv == 1 {
		goto fd
	}
	if jv != 2 {
		goto fk
	}
	LJ = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	LK = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	x3 = LJ<<30 | LK
	if ju != 0 {
		goto fl
	}
	x4 = x3
fm:
	yG = m.Env.PyLong_FromLongLong(m, x4+-1)
	a = m.M
	b8 = yG
	goto v
fk:
	yH = m.G36
	yI = *(*int32)(unsafe.Add(a, uint32(yH)+48))
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)+4))
	yK = m.T0[yJ].(func(*base.Module, int32, int32) int32)(m, g, jt)
	a = m.M
	b8 = yK
	goto v
fl:
	x4 = 0 - x3
	goto fm
fj:
	yN = m.Env.PyNumber_InPlaceSubtract(m, g, jt)
	a = m.M
	b8 = yN
	goto v
fg:
	yR = m.Env.PyObject_GetAttr(m, c, jw)
	a = m.M
	bl = yR
	goto fh
fi:
	yT = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[226])))
	yU = m.G5
	if dz != yU {
		goto fn
	}
	yV = m.G5
	if bl != yV {
		goto C
	}
	dA = 1
D:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	jB = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < jB {
		goto bz
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = jC
	if jC != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
bz:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jD
	if dA == jD {
		goto fo
	}
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jE
	jF = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[221])))
	ga = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[227])))
	y8 = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	dB = m.Env.X_PyDict_GetItem_KnownHash(m, y7, ga, y8)
	a = m.M
	if dB == jE {
		goto fp
	}
	jG = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < jG {
		bL = dB
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = jG + 1
	bL = dB
	goto aq
fq:
	y6 = m.Env.PyUnicode_Equal(m, bl, dz)
	a = m.M
	dA = base.B2i32(y6 != 0)
	goto D
C:
	yZ = m.G1
	bm = m.Env.PyObject_RichCompare(m, bl, dz, int32(2))
	a = m.M
	if bm != 0 {
		goto fr
	}
	dg = yZ + 1698
	dh = f6
	goto w
fn:
	f7 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	yW = m.G35
	if f7 == yW {
		goto C
	}
	yX = m.G36
	if f7 != yX {
		goto fs
	}
	if bl != dz {
		goto C
	}
	dA = 1
	goto D
fs:
	yY = m.G17
	if f7 != yY {
		goto C
	}
	if bl != dz {
		goto fq
	}
	dA = 1
	goto D
fr:
	y0 = m.G31
	if bm == y0 {
		goto bA
	}
	y1 = m.G30
	if bm == y1 {
		goto bA
	}
	y2 = m.G5
	if bm != y2 {
		goto ft
	}
bA:
	y3 = m.G31
	f8 = base.B2i32(bm == y3)
fu:
	jy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jy {
		goto bB
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jz
	if jz != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bB:
	y5 = m.G1
	jA = 0
	if jA <= f8 {
		dA = f8
		goto D
	}
	iM = jA
	iN = y5 + 1698
	iO = f6
	goto bv
ft:
	y4 = m.Env.PyObject_IsTrue(m, bm)
	a = m.M
	f8 = y4
	goto fu
fo:
	ze = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zf = m.G17
	if ze != zf {
		goto fv
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jJ {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jJ + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	j = c
	goto bx
fp:
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH == 0 {
		goto bC
	}
	y9 = m.G1
	za = m.G11
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	zc = m.Env.PyErr_GivenExceptionMatches(m, jH, zb)
	a = m.M
	if zc != 0 {
		goto fx
	}
	dg = y9 + 1698
	dh = 2925
	goto w
bC:
	zd = m.G1
	jI = Fn7969(m, ga)
	a = m.M
	if jI != 0 {
		bL = jI
		goto aq
	}
	dg = zd + 1698
	dh = 2925
	goto w
fx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
fv:
	gb = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gb
	zg = m.G1
	if gb != 0 {
		j = gb
		goto bx
	}
	dg = zg + 1698
	dh = 2928
	goto w
fe:
	jL = 0 - jK
	goto ff
by:
	dK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	At = *(*int32)(unsafe.Add(a, uint32(dK)+92))
	gm = At
fy:
	ce = *(*int32)(unsafe.Add(a, uint32(gm)))
	if ce == 0 {
		goto fz
	}
	Au = m.G5
	if ce != Au {
		goto fA
	}
fz:
	kT = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	if kT != 0 {
		gm = kT
		goto fy
	}
	gn = 0
	cf = gn
	ac = gn
	ad = gn
fB:
	kW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kW {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = kW + 1
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	kX = m.Env.PyObject_VectorcallMethod(m, Ax, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kY {
		cg = kX
		goto fD
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kZ
	if kZ != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
fE:
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cg = Ay
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if cg != 0 {
		goto fF
	}
	bq = 2937
fG:
	Az = m.G1
	if cg != 0 {
		goto fH
	}
	br = Az + 1698
fI:
	if cg == 0 {
		goto fJ
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < k0 {
		goto bD
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = k1
	if k1 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < k2 {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k2 + 1
fK:
	if Q == 0 {
		goto at
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k3 {
		goto at
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = k4
	if k4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	if ac == 0 {
		goto au
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < k5 {
		goto au
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = k6
	if k6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
au:
	if cf == 0 {
		goto av
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < k7 {
		goto av
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = k8
	if k8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
av:
	if ad == 0 {
		goto aw
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < k9 {
		goto aw
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = la
	if la != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aw:
	if kS != 0 {
		i = l3
		goto bE
	}
	k = t
	l = l3
	h = R
	af = 0
	bU = dx
	bV = dy
ax:
	DO = m.G1
	co = 3005
	ot = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ot != -1 {
		goto fL
	}
	aR = DO + 1698
	aS = co
	aT = k
	aU = l
	aV = h
	goto h
fa:
	zl = m.Env.PyObject_GetAttr(m, c, jO)
	a = m.M
	bn = zl
	goto fb
fc:
	zn = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[229])))
	zo = m.G5
	if dD != zo {
		goto fM
	}
	zp = m.G5
	if bn != zp {
		goto E
	}
	dE = 1
F:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+88))
	jT = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < jT {
		goto bF
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = jU
	if jU != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if dE != 0 {
		goto bG
	}
	jV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jV {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jV + 1
fN:
	jW = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zB
	zC = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	jX = m.Env.PyObject_VectorcallMethod(m, zC, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jY {
		bQ = jX
		goto fO
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jZ
	if jZ != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
fP:
	zD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bQ = zD
fO:
	zE = m.G1
	if bQ != 0 {
		goto fQ
	}
	aR = zE + 1698
	aS = dC
	aT = t
	aU = Q
	aV = R
	goto h
fR:
	zA = m.Env.PyUnicode_Equal(m, bn, dD)
	a = m.M
	dE = base.B2i32(zA != 0)
	goto F
E:
	zt = m.G1
	bo = m.Env.PyObject_RichCompare(m, bn, dD, int32(2))
	a = m.M
	if bo != 0 {
		goto fS
	}
	aR = zt + 1698
	aS = dC
	aT = t
	aU = Q
	aV = R
	goto h
fM:
	gc = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	zq = m.G35
	if gc == zq {
		goto E
	}
	zr = m.G36
	if gc != zr {
		goto fT
	}
	if bn != dD {
		goto E
	}
	dE = 1
	goto F
fT:
	zs = m.G17
	if gc != zs {
		goto E
	}
	if bn != dD {
		goto fR
	}
	dE = 1
	goto F
fS:
	zu = m.G31
	if bo == zu {
		goto bH
	}
	zv = m.G30
	if bo == zv {
		goto bH
	}
	zw = m.G5
	if bo != zw {
		goto fU
	}
bH:
	zx = m.G31
	gd = base.B2i32(bo == zx)
fV:
	jQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jQ {
		goto bI
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jR
	if jR != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bI:
	zz = m.G1
	jS = 0
	if jS <= gd {
		dE = gd
		goto F
	}
	u = jS
	v = zz + 1698
	w = dC
	x = d
	y = e
	z = t
	A = Q
	B = R
	goto b
fU:
	zy = m.Env.PyObject_IsTrue(m, bo)
	a = m.M
	gd = zy
	goto fV
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	kS = dJ
	goto by
bJ:
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
	dJ = kR
	goto x
bK:
	Ae = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[232])))
	Af = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(Af)+72))
	if kz == 0 {
		goto fW
	}
	Ag = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, cb, ky)
	a = m.M
	a0 = Ag
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	Ai = m.G1
	gj = 2932
	if a0 != 0 {
		goto fY
	}
	aR = Ai + 1698
	aS = gj
	aT = t
	aU = Q
	aV = R
	goto h
fZ:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j9
	ka = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[221])))
	gh = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[233])))
	zT = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	dG = m.Env.X_PyDict_GetItem_KnownHash(m, zS, gh, zT)
	a = m.M
	if dG == j9 {
		goto f0
	}
	kb = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < kb {
		bp = dG
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = kb + 1
	bp = dG
bL:
	zZ = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[232])))
	z0 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(z0)+72))
	if kf == 0 {
		goto f1
	}
	z1 = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, bp, ke)
	a = m.M
	aZ = z1
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	z3 = m.G1
	gi = 2935
	if aZ != 0 {
		goto f3
	}
	kg = 0
	p = b
	C = g
	D = c
	q = kg
	E = z3 + 1698
	F = f
	G = n
	H = gi
	r = kg
	s = bp
	I = d
	J = e
	K = t
	L = Q
	N = j
	O = o
	P = R
	goto a
bG:
	j5 = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[221])))
	gf = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[234])))
	zM = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	dF = m.Env.X_PyDict_GetItem_KnownHash(m, zL, gf, zM)
	a = m.M
	if dF == 0 {
		goto f4
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < j6 {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = j6 + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dF
	cb = dF
	goto bK
fQ:
	zF = m.G31
	if bQ == zF {
		goto bM
	}
	zG = m.G30
	if bQ == zG {
		goto bM
	}
	zH = m.G5
	if bQ != zH {
		goto f6
	}
bM:
	zI = m.G31
	j2 = base.B2i32(bQ != zI)
	eQ = bQ
f7:
	j3 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < j3 {
		goto bN
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = j4
	if j4 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if j2 != 0 {
		goto fZ
	}
	goto bG
f6:
	zJ = m.G1
	j0 = 0
	j1 = m.Env.PyObject_IsTrue(m, bQ)
	a = m.M
	if !(j0 <= j1) {
		u = j0
		v = zJ + 1698
		w = dC
		x = d
		y = e
		z = t
		A = Q
		B = R
		goto b
	}
	zK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j2 = base.B2i32(j1 == 0)
	eQ = zK
	goto f7
f4:
	j7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j7 == 0 {
		goto bO
	}
	zN = m.G11
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	zP = m.Env.PyErr_GivenExceptionMatches(m, j7, zO)
	a = m.M
	if zP != 0 {
		goto f8
	}
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j8
	zQ = m.G1
	u = j8
	v = zQ + 1698
	w = 2932
	x = d
	y = e
	z = t
	A = Q
	B = R
	goto b
bO:
	gg = Fn7969(m, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gg
	zR = m.G1
	if gg != 0 {
		cb = gg
		goto bK
	}
	aR = zR + 1698
	aS = 2932
	aT = t
	aU = Q
	aV = R
	goto h
f8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
f0:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto bP
	}
	zU = m.G1
	zV = m.G11
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	zX = m.Env.PyErr_GivenExceptionMatches(m, kc, zW)
	a = m.M
	if zX != 0 {
		goto f9
	}
	aR = zU + 1698
	aS = 2935
	aT = t
	aU = Q
	aV = R
	goto h
bP:
	zY = m.G1
	kd = Fn7969(m, gh)
	a = m.M
	if kd != 0 {
		bp = kd
		goto bL
	}
	aR = zY + 1698
	aS = 2935
	aT = t
	aU = Q
	aV = R
	goto h
f9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bP
f1:
	z2 = m.Env.PyObject_GetAttr(m, bp, ke)
	a = m.M
	aZ = z2
	goto f2
f3:
	kh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kh {
		goto bQ
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ki
	if ki != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bQ:
	z4 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	z5 = m.G43
	if z4 == z5 {
		goto ga
	}
	cK = 0
	dH = aZ
	kn = bj
	ko = -2147483647
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK
	z6 = Fn7958(m, dH, kn, ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z6
	if cK == 0 {
		goto ay
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kp {
		goto ay
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kq
	if kq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	kr = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kr {
		goto bR
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = ks
	if ks != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bR:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kt
	z7 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ca != 0 {
		goto gc
	}
	u = kt
	v = z7 + 1698
	w = gi
	x = d
	y = e
	z = t
	A = Q
	B = R
	goto b
ga:
	eR = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < kj {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = kj + 1
gd:
	kk = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < kk {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = kk + 1
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eS
	kl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kl {
		goto bS
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = km
	if km != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bS:
	cK = eR
	dH = eS
	kn = b + 48
	ko = 2
	goto gb
gc:
	z8 = m.G31
	if ca == z8 {
		goto bT
	}
	z9 = m.G30
	if ca == z9 {
		goto bT
	}
	Aa = m.G5
	if ca != Aa {
		goto gf
	}
bT:
	Ab = m.G31
	eT = ca
	eU = base.B2i32(ca != Ab)
gg:
	kw = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < kw {
		dJ = eU
		goto x
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = kx
	if kx != 0 {
		dJ = eU
		goto x
	}
	kQ = eT
	kR = eU
	goto bJ
gf:
	Ac = m.G1
	ku = 0
	kv = m.Env.PyObject_IsTrue(m, ca)
	a = m.M
	if !(ku <= kv) {
		u = ku
		v = Ac + 1698
		w = gi
		x = d
		y = e
		z = t
		A = Q
		B = R
		goto b
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eT = Ad
	eU = base.B2i32(kv == 0)
	goto gg
fW:
	Ah = m.Env.PyObject_GetAttr(m, cb, ky)
	a = m.M
	a0 = Ah
	goto fX
fY:
	kA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kA {
		goto bU
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kB
	if kB != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bU:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kC
	Aj = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Ak = m.G43
	if Aj == Ak {
		goto gh
	}
	bR = kC
	eV = -2147483647
	cc = a0
	eW = bj
az:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR
	Al = Fn7958(m, cc, eW, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Al
	if bR == 0 {
		goto aA
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kH {
		goto aA
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kI
	if kI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aA:
	kJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kJ {
		goto bV
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = kK
	if kK != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bV:
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kL
	Am = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cd != 0 {
		goto gi
	}
	u = kL
	v = Am + 1698
	w = gj
	x = d
	y = e
	z = t
	A = Q
	B = R
	goto b
gh:
	cL = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < kD {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = kD + 1
gj:
	kE = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kE {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = kE + 1
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
	gk = 2
	gl = b + 48
	kF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kF {
		bR = dI
		eV = gk
		cc = cL
		eW = gl
		goto az
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kG
	if kG != 0 {
		bR = dI
		eV = gk
		cc = cL
		eW = gl
		goto az
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	bR = dI
	eV = gk
	cc = cL
	eW = gl
	goto az
gi:
	An = m.G31
	if cd == An {
		goto bW
	}
	Ao = m.G30
	if cd == Ao {
		goto bW
	}
	Ap = m.G5
	if cd != Ap {
		goto gl
	}
bW:
	Aq = m.G31
	eX = cd
	eY = base.B2i32(cd != Aq)
gm:
	kO = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < kO {
		dJ = eY
		goto x
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = kP
	if kP != 0 {
		dJ = eY
		goto x
	}
	kQ = eX
	kR = eY
	goto bJ
gl:
	Ar = m.G1
	kM = 0
	kN = m.Env.PyObject_IsTrue(m, cd)
	a = m.M
	if !(kM <= kN) {
		u = kM
		v = Ar + 1698
		w = gj
		x = d
		y = e
		z = t
		A = Q
		B = R
		goto b
	}
	As = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eX = As
	eY = base.B2i32(kN == 0)
	goto gm
fA:
	kU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kU {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = kU + 1
gn:
	gp = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < kV {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = kV + 1
gp:
	Av = m.Env.PyException_GetTraceback(m, ce)
	a = m.M
	cf = ce
	ac = gp
	ad = Av
	goto fB
fF:
	bq = dx
	goto fG
fH:
	br = dy
	goto fI
j:
	w3 = *(*int32)(unsafe.Add(a, uint32(dK)+92))
	fR = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = cf
	if fR == 0 {
		goto aB
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < w4 {
		goto aB
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = w5
	if w5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
aB:
	if ac == 0 {
		goto aC
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < w6 {
		goto aC
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = w7
	if w7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	eK = 0
	if ad == eK {
		p = b
		C = g
		D = c
		q = eK
		E = aN
		F = f
		G = n
		H = aO
		r = aP
		s = aQ
		I = d
		J = e
		K = t
		L = Q
		N = j
		O = o
		P = R
		goto a
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < w8 {
		p = b
		C = g
		D = c
		q = eK
		E = aN
		F = f
		G = n
		H = aO
		r = aP
		s = aQ
		I = d
		J = e
		K = t
		L = Q
		N = j
		O = o
		P = R
		goto a
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = w9
	if w9 != 0 {
		p = b
		C = g
		D = c
		q = eK
		E = aN
		F = f
		G = n
		H = aO
		r = aP
		s = aQ
		I = d
		J = e
		K = t
		L = Q
		N = j
		O = o
		P = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	p = b
	C = g
	D = c
	q = eK
	E = aN
	F = f
	G = n
	H = aO
	r = aP
	s = aQ
	I = d
	J = e
	K = t
	L = Q
	N = j
	O = o
	P = R
	goto a
bX:
	aN = br
	aO = bq
	aP = 0
	aQ = cM
	goto j
aD:
	aN = iK
	aO = lC
	aP = 0
	aQ = bs
	goto j
e:
	w2 = 0
	p = b
	C = g
	D = c
	q = w2
	E = at
	F = f
	G = n
	H = au
	r = av
	s = w2
	I = aw
	J = ax
	K = ay
	L = az
	N = j
	O = o
	P = aA
	goto a
g:
	p = b
	C = g
	D = c
	q = aH
	E = aI
	F = f
	G = n
	H = aJ
	r = aK
	s = 0
	I = d
	J = aL
	K = cm
	L = i
	N = j
	O = o
	P = aM
	goto a
y:
	aH = eF
	aI = eG
	aJ = eH
	aK = 0
	aL = eI
	aM = eJ
	goto g
bY:
	w1 = 0
	p = b
	C = g
	D = c
	q = wY
	E = wZ
	F = f
	G = n
	H = 2964
	r = w1
	s = w1
	I = d
	J = bK
	K = cm
	L = i
	N = j
	O = o
	P = w0
	goto a
bZ:
	ba = g
	bb = f
	aW = n
	bc = d
	bd = wR
	be = wS
	bf = wT
	bg = wU
	bh = j
	bM = 0
	bN = wV
	bO = wW
	bP = wX
	goto i
l:
	wl = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < wl {
		goto b0
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = wm
	if wm != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	wn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < wn {
		goto b1
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = wo
	if wo != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if cH != 0 {
		eE = e
		goto b2
	}
	wp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wp
	wq = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[221])))
	iD = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[235])))
	K9 = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	eD = m.Env.X_PyDict_GetItem_KnownHash(m, K8, iD, K9)
	a = m.M
	if eD == wp {
		goto gq
	}
	wr = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < wr {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = wr + 1
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eD
	b7 = eD
gs:
	Lh = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	Li = m.G43
	if Lh == Li {
		goto gt
	}
	cI = b7
	fM = bj
	fN = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	Lj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Lj
	bK = Fn7958(m, cI, fM, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	fO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fO == 0 {
		goto aF
	}
	wy = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < wy {
		goto aF
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = wz
	if wz != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	wA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < wA {
		goto b3
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = wB
	if wB != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
b3:
	wC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wC
	Lk = m.G1
	Ll = m.G5
	if bK != 0 {
		goto gu
	}
	eF = wC
	eG = Lk + 1698
	eH = 2962
	eI = e
	eJ = Ll
	goto y
b4:
	bJ = ae
	cH = base.B2i32(wk < 1)
	goto l
aG:
	if eC == 0 {
		bJ = ae
		cH = gC
		goto l
	}
	if dW&2 != 0 {
		goto gv
	}
	wj = eC
gw:
	wk = wj
	goto b4
z:
	vO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = vO
	vP = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[221])))
	it = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[236])))
	KR = *(*int32)(unsafe.Add(a, uint32(it)+12))
	fJ = m.Env.X_PyDict_GetItem_KnownHash(m, KQ, it, KR)
	a = m.M
	if fJ == vO {
		goto gx
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < vQ {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = vQ + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fJ
gz:
	KX = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[237])))
	KY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vV = *(*int32)(unsafe.Add(a, uint32(KY)+72))
	if vV == 0 {
		goto gA
	}
	KZ = m.T0[vV].(func(*base.Module, int32, int32) int32)(m, c, vU)
	a = m.M
	db = KZ
gB:
	K1 = m.G1
	if db != 0 {
		goto gC
	}
	wf = W
	wg = K1 + 1698
	wh = 2990
gD:
	wi = 0
	p = b
	C = g
	D = c
	q = wf
	E = wg
	F = f
	G = n
	H = wh
	r = wi
	s = wi
	I = d
	J = e
	K = V
	L = i
	N = j
	O = o
	P = bI
	goto a
A:
	KL = m.G5
	vL = *(*int32)(unsafe.Add(a, uint32(KL)))
	if 1073741823 < vL {
		goto gE
	}
	KM = m.G5
	*(*int32)(unsafe.Add(a, uint32(KM))) = vL + 1
gE:
	vM = *(*int32)(unsafe.Add(a, uint32(U)))
	KN = m.G5
	if 1073741823 < vM {
		bI = KN
		goto z
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = vN
	KO = m.G5
	if vN != 0 {
		bI = KO
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	KP = m.G5
	bI = KP
	goto z
c:
	bI = U
	goto z
d:
	J5 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[238])))
	J6 = m.G5
	if ez != J6 {
		goto gF
	}
	J7 = m.G5
	if f != J7 {
		goto G
	}
	goto A
b5:
	if vv == 0 {
		goto c
	}
	goto d
m:
	ba = g
	bb = f
	aW = n
	bc = cB
	bd = cC
	be = k
	bf = l
	bg = cD
	bh = j
	bM = cE
	bN = cF
	bO = bU
	bP = bV
	goto i
b6:
	JY = m.G1
	vo = 0
	vp = 3007
	cA = Fn8353(m, j, ey)
	a = m.M
	if cA != 0 {
		goto gG
	}
	u = vo
	v = JY + 1698
	w = vp
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
b7:
	oV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < oV {
		goto b8
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = oW
	if oW != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b8:
	if oU == 0 {
		S = e
		goto aH
	}
	Ei = m.G1
	g2 = 3014
	oX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oX != -1 {
		goto gH
	}
	u = X
	v = Ei + 1698
	w = g2
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
gI:
	Eg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Eh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Eg-Eh != 0 {
		goto d
	}
	goto c
bE:
	Bj = m.G5
	if g == Bj {
		goto gJ
	}
	mi = 1
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Bk&mi == 0 {
		oq = t
		or = R
		os = mi
		goto b9
	}
gJ:
	mj = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[239])))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[240])))
	if mk < 1 {
		goto ca
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(e5)+16))
	if Bl != 16 {
		goto ca
	}
	ml = m.G1
	mm = mk + -1
	*(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[240]))) = mm
	dQ = *(*int32)(unsafe.Add(a, uint32(ml+835812+mm<<2)+uint32(_consts[241])))
	x6 = 0
	*(*int64)(unsafe.Add(a, uint32(dQ)+8)) = x6
	*(*int64)(unsafe.Add(a, uint32(dQ))) = x6
	Bm = m.Env.PyObject_Init(m, dQ, e5)
	a = m.M
	m.Env.PyObject_GC_Track(m, dQ)
	a = m.M
	ck = dQ
gK:
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = c
	mr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mr {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mr + 1
gL:
	Bo = m.G2
	dR = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[242])))
	Bq = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[243])))
	Br = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[244])))
	Bs = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[245])))
	Bt = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[246])))
	bt = Fn8124(m, Bp, Bo+4555, Bq, ck, Br, Bs, Bt)
	a = m.M
	if bt == 0 {
		dS = ck
		goto aI
	}
	ms = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ms {
		goto cb
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mt
	if mt != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+60)))
	Bv = 1
	*(*uint8)(unsafe.Add(a, uint32(bt)+60)) = uint8(Bv)
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mu
	if Bu == mu {
		goto gM
	}
	mv = m.G1
	Bw = m.G25
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	m.Env.PyErr_SetString(m, Bx, mv+51657)
	a = m.M
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mw
	u = mw
	v = mv + 1698
	w = 2951
	x = d
	y = e
	z = t
	A = i
	B = R
	goto b
fJ:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gq
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if eZ == gq {
		goto aJ
	}
	lb = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < lb {
		goto aJ
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = lc
	if lc != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
aJ:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	AA = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(dK)+88))
	AB = m.G85
	le = 2937
	if ld == 0 {
		aN = AA + 1698
		aO = le
		aP = 0
		aQ = cM
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(AB)))
	if ch == bS {
		goto aK
	}
	AC = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(AC)+84))
	if lf&67108864 == 0 {
		goto gN
	}
	AD = Fn8226(m, ch, bS)
	a = m.M
	gu = AD
cc:
	if gu == 0 {
		goto bX
	}
aK:
	lk = m.G1
	Fn7966(m, lk+3923, bq, br)
	a = m.M
	Fn8126(m, dK, b+88, b+92, b+84)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[247])))
	AM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(AM)+72))
	if lm == 0 {
		goto gO
	}
	AN = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, c, ll)
	a = m.M
	bs = AN
gP:
	AP = m.G1
	if bs != 0 {
		goto gQ
	}
	aN = AP + 1698
	aO = 2941
	aP = 0
	aQ = cM
	goto j
gN:
	AE = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+84))
	if -1 < AF {
		goto H
	}
	if -1 < lf {
		goto H
	}
	AG = *(*int32)(unsafe.Add(a, uint32(ch)+84))
	if AG&1073741824 == 0 {
		goto H
	}
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+87)))
	if AH&64 == 0 {
		goto H
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ch)+172))
	if gr == 0 {
		goto gR
	}
	AI = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	if 1 <= lg {
		goto gS
	}
	aN = AI + 1698
	aO = le
	aP = 0
	aQ = cM
	goto j
H:
	AL = m.Env.PyErr_GivenExceptionMatches(m, ch, bS)
	a = m.M
	gu = AL
	goto cc
gR:
	gt = ch
gT:
	if gt == 0 {
		goto gU
	}
	lj = *(*int32)(unsafe.Add(a, uint32(gt)+128))
	if lj != bS {
		gt = lj
		goto gT
	}
	goto aK
gS:
	gs = gr + 16
	lh = lg
gV:
	AJ = *(*int32)(unsafe.Add(a, uint32(gs)))
	if AJ == bS {
		goto aK
	}
	li = lh + -1
	if li != 0 {
		gs = gs + 4
		lh = li
		goto gV
	}
	goto bX
gU:
	AK = m.G14
	gu = base.B2i32(bS == AK)
	goto cc
gO:
	AO = m.Env.PyObject_GetAttr(m, c, ll)
	a = m.M
	bs = AO
	goto gP
gQ:
	ln = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[248])))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[249])))
	if lo < 1 {
		goto cd
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(e0)+16))
	if AQ != 16 {
		goto cd
	}
	lp = m.G1
	lq = lo + -1
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[249]))) = lq
	dL = *(*int32)(unsafe.Add(a, uint32(lp+835812+lq<<2)+uint32(_consts[250])))
	x5 = 0
	*(*int64)(unsafe.Add(a, uint32(dL)+8)) = x5
	*(*int64)(unsafe.Add(a, uint32(dL))) = x5
	AR = m.Env.PyObject_Init(m, dL, e0)
	a = m.M
	m.Env.PyObject_GC_Track(m, dL)
	a = m.M
	ci = dL
gW:
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = bs
	lv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lv {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = lv + 1
gX:
	AT = m.G2
	dM = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[242])))
	AV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[251])))
	AW = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[244])))
	AX = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[245])))
	AY = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[246])))
	a1 = Fn8124(m, AU, AT+4554, AV, ci, AW, AX, AY)
	a = m.M
	if a1 == 0 {
		dN = ci
		goto aL
	}
	lw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lw {
		goto ce
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lx
	if lx != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ce:
	ly = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ly {
		goto cf
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lz
	if lz != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cf:
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+60)))
	A0 = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+60)) = uint8(A0)
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lA
	if AZ != lA {
		lB = m.G1
		A1 = m.G25
		A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
		m.Env.PyErr_SetString(m, A2, lB+51657)
		a = m.M
		aN = lB + 1698
		aO = 2940
		aP = a1
		aQ = cM
		goto j
	}
	A5 = m.G5
	A6 = Fn7982(m, a1, A5, b+48)
	a = m.M
	lH = 0
	*(*uint8)(unsafe.Add(a, uint32(a1)+60)) = uint8(lH)
	A7 = m.G1
	lI = 2940
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a2 != 0 {
		goto gY
	}
	aN = A7 + 1698
	aO = lI
	aP = a1
	aQ = lH
	goto j
aL:
	lC = 2940
	lD = m.G1
	lE = lD + 1698
	Fn7966(m, lD+27425, lC, lE)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < lF {
		iK = lE
		goto aD
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = lG
	A3 = m.G1
	if lG == 0 {
		goto gZ
	}
	iK = A3 + 1698
	goto aD
cd:
	AS = *(*int32)(unsafe.Add(a, uint32(e0)+152))
	lr = m.T0[AS].(func(*base.Module, int32, int32) int32)(m, e0, 0)
	a = m.M
	if lr != 0 {
		ci = lr
		goto gW
	}
	ls = m.G5
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < lt {
		dN = ls
		goto aL
	}
	lu = m.G5
	*(*int32)(unsafe.Add(a, uint32(lu))) = lt + 1
	dN = lu
	goto aL
gZ:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	A4 = m.G1
	iK = A4 + 1698
	goto aD
gY:
	lJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < lJ {
		goto cg
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lK
	if lK != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cg:
	A8 = m.G31
	if a2 == A8 {
		goto ch
	}
	A9 = m.G30
	if a2 == A9 {
		goto ch
	}
	Ba = m.G5
	if a2 != Ba {
		goto g0
	}
ch:
	Bb = m.G31
	lN = base.B2i32(a2 == Bb)
g1:
	lO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lO {
		goto ci
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lP
	if lP != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ci:
	if lN == 0 {
		goto g2
	}
	Bd = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[238])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < lQ {
		dO = gv
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = lQ + 1
	Be = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[238])))
	dO = Bf
g3:
	if Q == 0 {
		cj = dO
		goto q
	}
	lR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lR {
		cj = dO
		goto q
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lS
	if lS == 0 {
		lW = dO
		goto cj
	}
	cj = dO
q:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if e1 == 0 {
		goto aM
	}
	lX = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < lX {
		goto aM
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = lY
	if lY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
aM:
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lZ
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if e2 == lZ {
		goto aN
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < l5 {
		goto aN
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = l6
	if l6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
aN:
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l7
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if e3 == l7 {
		goto aO
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < l8 {
		goto aO
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = l9
	if l9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
aO:
	ma = *(*int32)(unsafe.Add(a, uint32(dK)+92))
	e4 = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = cf
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mb
	if e4 == mb {
		goto aP
	}
	mc = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mc {
		goto aP
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = md
	if md != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
aP:
	if ac == 0 {
		goto aQ
	}
	me = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < me {
		goto aQ
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mf
	if mf != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aQ:
	if ad == 0 {
		goto aR
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mg {
		goto aR
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = mh
	if mh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	i = cj
	goto bE
g0:
	Bc = m.G1
	lL = 0
	lM = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if lL <= lM {
		lN = lM
		goto g1
	}
	aN = Bc + 1698
	aO = lI
	aP = lL
	aQ = a2
	goto j
cj:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	cj = lW
	goto q
g2:
	Bg = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[252])))
	lT = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < lT {
		dP = gw
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = lT + 1
	Bh = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[252])))
	dP = Bi
g4:
	if Q == 0 {
		cj = dP
		goto q
	}
	lU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lU {
		cj = dP
		goto q
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lV
	if lV != 0 {
		cj = dP
		goto q
	}
	lW = dP
	goto cj
b9:
	k = oq
	l = i
	h = or
	af = os
	bU = bq
	bV = br
	goto ax
gM:
	BA = m.G5
	BB = Fn7982(m, bt, BA, b+48)
	a = m.M
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(bt)+60)) = uint8(W)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a3
	BC = m.G1
	mC = 2951
	if a3 != 0 {
		goto g5
	}
	u = W
	v = BC + 1698
	w = mC
	x = d
	y = e
	z = t
	A = i
	B = R
	goto b
aI:
	gx = 2951
	mx = m.G1
	Fn7966(m, mx+27425, gx, mx+1698)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < my {
		goto ck
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mz
	if mz != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mA
	By = m.G1
	u = mA
	v = By + 1698
	w = gx
	x = d
	y = e
	z = t
	A = i
	B = R
	goto b
ca:
	Bn = *(*int32)(unsafe.Add(a, uint32(e5)+152))
	mn = m.T0[Bn].(func(*base.Module, int32, int32) int32)(m, e5, 0)
	a = m.M
	if mn != 0 {
		ck = mn
		goto gK
	}
	mo = m.G5
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < mp {
		dS = mo
		goto aI
	}
	mq = m.G5
	*(*int32)(unsafe.Add(a, uint32(mq))) = mp + 1
	dS = mq
	goto aI
ck:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mB
	Bz = m.G1
	u = mB
	v = Bz + 1698
	w = gx
	x = d
	y = e
	z = t
	A = i
	B = R
	goto b
g5:
	mD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mD {
		goto cl
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mE
	if mE != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	BD = m.G31
	if a3 == BD {
		goto cm
	}
	BE = m.G30
	if a3 == BE {
		goto cm
	}
	BF = m.G5
	if a3 != BF {
		goto g6
	}
cm:
	BG = m.G31
	mH = base.B2i32(a3 == BG)
g7:
	mI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mI {
		goto cn
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mJ
	if mJ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cn:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mK
	if mH == mK {
		V = t
		U = R
		goto aS
	}
	BI = m.G5
	mL = *(*int32)(unsafe.Add(a, uint32(BI)))
	if 1073741823 < mL {
		goto g8
	}
	BJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(BJ))) = mL + 1
g8:
	mM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < mM {
		goto co
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = mN
	if mN != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
co:
	BK = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[253])))
	BL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(BL)+72))
	if mP == 0 {
		goto g9
	}
	BM = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, c, mO)
	a = m.M
	aB = BM
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	BO = m.G1
	BP = m.G5
	mQ = 2956
	if aB != 0 {
		goto hb
	}
	u = W
	v = BO + 1698
	w = mQ
	x = d
	y = e
	z = t
	A = i
	B = BP
	goto b
g6:
	BH = m.G1
	mF = 0
	mG = m.Env.PyObject_IsTrue(m, a3)
	a = m.M
	if mF <= mG {
		mH = mG
		goto g7
	}
	at = BH + 1698
	au = mC
	av = mF
	aw = d
	ax = e
	ay = t
	az = i
	aA = R
	goto e
cp:
	n1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < n1 {
		goto cq
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = n2
	if n2 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cq:
	n3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n3
	if n0 == n3 {
		goto hc
	}
	n4 = m.G5
	if U == n4 {
		bI = n4
		goto z
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C8 = m.G35
	if dY != C8 {
		goto hd
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C9 = m.G35
	if n5 != C9 {
		goto he
	}
	LO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	LP = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(LO, LP) != 0 {
		goto d
	}
	goto c
hf:
	C6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	C7 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	eC = C6 - C7
	goto aG
hg:
	CW = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[254])))
	CX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(CX)+72))
	if nW == 0 {
		goto hh
	}
	CY = m.T0[nW].(func(*base.Module, int32, int32) int32)(m, c, nV)
	a = m.M
	aD = CY
hi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	C0 = m.G1
	nX = 2977
	if aD != 0 {
		goto hj
	}
	u = W
	v = C0 + 1698
	w = nX
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
hk:
	gK = m.Env.PySequence_List(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gK
	CU = m.G1
	nP = 2974
	if gK != 0 {
		goto hl
	}
	u = W
	v = CU + 1698
	w = nP
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
hm:
	Cx = m.G1
	ny = m.Env.PyObject_Size(m, cm)
	a = m.M
	Cy = m.G5
	cn = 2960
	if ny != -1 {
		goto hn
	}
	aH = 0
	aI = Cx + 1698
	aJ = cn
	aK = aC
	aL = e
	aM = Cy
	goto g
aS:
	nw = m.G1
	nx = 0
	Cv = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[228])))
	Cw = m.Env.PyObject_HasAttrWithError(m, c, Cv)
	a = m.M
	switch Cw + 1 {
	case 0:
		p = b
		C = g
		D = c
		q = W
		E = nw + 1698
		F = f
		G = n
		H = 2972
		r = nx
		s = nx
		I = d
		J = e
		K = V
		L = i
		N = j
		O = o
		P = U
		goto a
	case 1:
		goto hk
	default:
		goto hg
	}
g9:
	BN = m.Env.PyObject_GetAttr(m, c, mO)
	a = m.M
	aB = BN
	goto ha
hb:
	BQ = m.G31
	if aB == BQ {
		goto cr
	}
	BR = m.G30
	if aB == BR {
		goto cr
	}
	BS = m.G5
	if aB != BS {
		goto ho
	}
cr:
	BT = m.G31
	mT = base.B2i32(aB == BT)
hp:
	mU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mU {
		goto cs
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mV
	if mV != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cs:
	mW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mW
	BW = m.G5
	if mT == mW {
		V = t
		U = BW
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	mX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mX {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mX + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	BX = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dT
	if dT == 0 {
		goto hr
	}
	mY = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mY {
		mZ = dT
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = mY + 1
	BY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	mZ = BY
hs:
	BZ = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[256])))
	cl = m.Env.PyObject_VectorcallMethod(m, B0, b+48, int32(-2147483647), mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cl
	m0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m0 {
		goto ct
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m1
	if m1 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m2 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < m2 {
		goto cu
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = m3
	if m3 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if cl != 0 {
		goto ht
	}
hr:
	B1 = m.G1
	B2 = m.G5
	u = W
	v = B1 + 1698
	w = 2957
	x = d
	y = e
	z = t
	A = i
	B = B2
	goto b
ho:
	BU = m.G1
	mR = 0
	mS = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	BV = m.G5
	if mR <= mS {
		mT = mS
		goto hp
	}
	at = BU + 1698
	au = mQ
	av = mR
	aw = d
	ax = e
	ay = t
	az = i
	aA = BV
	goto e
ht:
	B3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[257])))
	B4 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(B4)+72))
	if m5 == 0 {
		goto hu
	}
	B5 = m.T0[m5].(func(*base.Module, int32, int32) int32)(m, l4, m4)
	a = m.M
	e6 = B5
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e6
	B7 = m.G1
	B8 = m.G5
	e7 = 2957
	if e6 != 0 {
		goto hw
	}
	u = W
	v = B7 + 1698
	w = e7
	x = d
	y = e
	z = t
	A = i
	B = B8
	goto b
hu:
	B6 = m.Env.PyObject_GetAttr(m, l4, m4)
	a = m.M
	e6 = B6
	goto hv
hw:
	B9 = m.G1
	m6 = m.Env.PyObject_Size(m, e6)
	a = m.M
	Ca = m.G5
	if m6 == -1 {
		u = W
		v = B9 + 1698
		w = e7
		x = d
		y = e
		z = t
		A = i
		B = Ca
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m7 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < m7 {
		goto cv
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = m8
	if m8 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
cv:
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(na)+56))
	if gA == m9 {
		goto cw
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	if Cb == 0 {
		goto cw
	}
	nb = 0
	dU = m.Env.PyLong_FromSsize_t(m, nb-m6)
	a = m.M
	if dU == nb {
		goto aT
	}
	nc = m.G5
	dV = m.Env.PySlice_New(m, nc, dU, nc)
	a = m.M
	nd = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < nd {
		goto cx
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = ne
	if ne != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cx:
	if dV == 0 {
		goto aT
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	nf = m.T0[Cc].(func(*base.Module, int32, int32) int32)(m, cl, dV)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ng {
		goto cy
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = nh
	if nh != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nf
	Cd = m.G1
	Ce = m.G5
	if nf == 0 {
		u = W
		v = Cd + 1698
		w = e7
		x = d
		y = e
		z = t
		A = i
		B = Ce
		goto b
	}
	nj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nj {
		goto cz
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = nk
	if nk != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
cz:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nl
	cm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == nl {
		goto aU
	}
	nm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nm {
		goto aU
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nn
	if nn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aU:
	no = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = no
	Cm = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[257])))
	Cn = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(Cn)+72))
	if nq == no {
		goto hx
	}
	Co = m.T0[nq].(func(*base.Module, int32, int32) int32)(m, l4, np)
	a = m.M
	e8 = Co
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e8
	Cq = m.G1
	Cr = m.G5
	nr = 2958
	if e8 != 0 {
		goto hz
	}
	eF = W
	eG = Cq + 1698
	eH = nr
	eI = e
	eJ = Cr
	goto y
aT:
	ni = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ni
	Ck = m.G1
	Cl = m.G5
	u = ni
	v = Ck + 1698
	w = e7
	x = d
	y = e
	z = t
	A = i
	B = Cl
	goto b
cw:
	Cf = *(*int32)(unsafe.Add(a, uint32(na)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Cf
	Cg = m.G1
	Ch = m.G10
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)))
	Cj = m.Env.PyErr_Format(m, Ci, Cg+67404, b+32)
	a = m.M
	goto aT
hx:
	Cp = m.Env.PyObject_GetAttr(m, l4, np)
	a = m.M
	e8 = Cp
	goto hy
hz:
	Cs = m.G1
	aC = 0
	ns = m.Env.PySequence_Contains(m, cm, e8)
	a = m.M
	Ct = m.G5
	if !(aC <= ns) {
		aH = 0
		aI = Cs + 1698
		aJ = nr
		aK = aC
		aL = e
		aM = Ct
		goto g
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nt = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < nt {
		goto cA
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = nu
	if nu != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
cA:
	nv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nv
	Cu = m.G5
	if ns == nv {
		goto hm
	}
	V = cm
	U = Cu
	goto aS
hn:
	nz = m.Env.PyLong_FromSsize_t(m, ny)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nz
	Cz = m.G1
	CA = m.G5
	if nz == 0 {
		aH = 0
		aI = Cz + 1698
		aJ = cn
		aK = aC
		aL = e
		aM = CA
		goto g
	}
	cN = Fn8133(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	CB = m.G1
	CC = m.G5
	if cN == 0 {
		aH = 0
		aI = CB + 1698
		aJ = cn
		aK = aC
		aL = e
		aM = CC
		goto g
	}
	CD = m.G1
	nA = m.Env.PyObject_Size(m, cN)
	a = m.M
	CE = m.G5
	if nA == -1 {
		aH = 0
		aI = CD + 1698
		aJ = cn
		aK = aC
		aL = e
		aM = CE
		goto g
	}
	nB = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nB {
		goto cB
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = nC
	if nC != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cB:
	cO = m.Env.PyLong_FromSsize_t(m, nA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cO
	CF = m.G1
	CG = m.G5
	if cO == 0 {
		aH = 0
		aI = CF + 1698
		aJ = cn
		aK = aC
		aL = e
		aM = CG
		goto g
	}
	ak = Fn8341(m, l2, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	CH = m.G1
	CI = m.G5
	if ak == 0 {
		aH = 0
		aI = CH + 1698
		aJ = cn
		aK = aC
		aL = e
		aM = CI
		goto g
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nD {
		goto cC
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nE
	if nE != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	CJ = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if CJ == ae {
		goto cD
	}
	gC = 1
	if ae == ak {
		bJ = ae
		cH = gC
		goto l
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	CK = m.G36
	if nF != CK {
		goto hA
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if dW != gD {
		goto hB
	}
	dX = int32(uint32(dW) >> 3)
hC:
	if dX == 0 {
		bJ = ae
		cH = gC
		goto l
	}
	if dX == 1 {
		goto hf
	}
	nL = dX << 2
	nM = 8
	gF = ae + nL + nM
	gG = dX
	gH = ak + nL + nM
hD:
	CL = *(*int32)(unsafe.Add(a, uint32(gF)))
	CM = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = CL - CM
	if uint32(gG) < 2 {
		eC = gI
		goto aG
	}
	nN = -4
	if gI == 0 {
		gF = gF + nN
		gG = gG + -1
		gH = gH + nN
		goto hD
	}
	eC = gI
	goto aG
cE:
	CR = m.G1
	nO = 0
	CS = m.G5
	if nO <= gJ {
		goto hE
	}
	eF = nO
	eG = CR + 1698
	eH = cn
	eI = e
	eJ = CS
	goto y
cD:
	CP = m.Env.PyObject_RichCompare(m, ae, ak, int32(4))
	a = m.M
	CQ = Fn8148(m, CP)
	a = m.M
	gJ = CQ
	goto cE
hA:
	CN = m.G35
	if nF != CN {
		goto cD
	}
	CO = Fn8348(m, ae, ak)
	a = m.M
	gJ = CO
	goto cE
hB:
	nG = 3
	gE = dW & nG
	nH = gD & nG
	if !(uint32(gE) <= uint32(nH)) {
		bJ = ae
		cH = 1
		goto l
	}
	if !(uint32(nH) <= uint32(gE)) {
		bJ = ae
		cH = 0
		goto l
	}
	nI = 3
	nJ = int32(uint32(dW) >> (uint(nI) % 32))
	nK = (nJ - int32(uint32(gD)>>(uint(nI)%32))) * (1 - gE)
	if nK != 0 {
		wk = nK
		goto b4
	}
	dX = nJ
	goto hC
hE:
	CT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bJ = CT
	cH = base.B2i32(gJ == 0)
	goto l
hl:
	gL = m.Env.PyNumber_Add(m, gK, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gL
	CV = m.G1
	if gL == 0 {
		u = W
		v = CV + 1698
		w = nP
		x = d
		y = e
		z = V
		A = i
		B = U
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nQ = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < nQ {
		goto cF
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = nR
	if nR != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	nS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nS {
		goto cG
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nT
	if nT != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cG:
	nU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nU
	ba = g
	bb = f
	aW = gL
	bc = d
	bd = e
	be = V
	bf = i
	bg = U
	bh = j
	bM = aj
	bN = nU
	bO = bq
	bP = br
	goto i
hh:
	CZ = m.Env.PyObject_GetAttr(m, c, nV)
	a = m.M
	aD = CZ
	goto hi
hj:
	C1 = m.G31
	if aD == C1 {
		goto cH
	}
	C2 = m.G30
	if aD == C2 {
		goto cH
	}
	C3 = m.G5
	if aD != C3 {
		goto hF
	}
cH:
	C4 = m.G31
	n0 = base.B2i32(aD == C4)
	goto cp
hF:
	C5 = m.G1
	nY = 0
	nZ = m.Env.PyObject_IsTrue(m, aD)
	a = m.M
	if nY <= nZ {
		n0 = nZ
		goto cp
	}
	at = C5 + 1698
	au = nX
	av = nY
	aw = d
	ax = e
	ay = V
	az = i
	aA = U
	goto e
hc:
	DJ = m.G5
	on = *(*int32)(unsafe.Add(a, uint32(DJ)))
	if 1073741823 < on {
		goto hG
	}
	DK = m.G5
	*(*int32)(unsafe.Add(a, uint32(DK))) = on + 1
hG:
	oo = *(*int32)(unsafe.Add(a, uint32(U)))
	DL = m.G5
	gS = 0
	if oo <= 1073741823 {
		goto hH
	}
	k = V
	l = i
	h = DL
	af = gS
	bU = bq
	bV = br
	goto ax
n:
	DI = m.G1
	om = 0
	if om <= bT {
		vv = bT
		goto b5
	}
	at = DI + 1698
	au = 2981
	av = om
	aw = d
	ax = e
	ay = V
	az = i
	aA = U
	goto e
r:
	DC = m.G1
	bv = m.Env.PyObject_RichCompare(m, i, f, int32(3))
	a = m.M
	if bv != 0 {
		goto hI
	}
	u = W
	v = DC + 1698
	w = 2981
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
hd:
	Dc = m.G36
	if dY != Dc {
		goto hJ
	}
	if i == f {
		goto c
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Dd = m.G36
	if n6 != Dd {
		goto hK
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e9 != gN {
		goto hL
	}
	dZ = int32(uint32(e9) >> 3)
hM:
	if dZ == 0 {
		goto c
	}
	if dZ == 1 {
		goto gI
	}
	ob = dZ << 2
	oc = 8
	gO = i + ob + oc
	gP = dZ
	gQ = f + ob + oc
hN:
	De = *(*int32)(unsafe.Add(a, uint32(gO)))
	Df = *(*int32)(unsafe.Add(a, uint32(gQ)))
	od = De - Df
	if uint32(gP) < 2 {
		goto hO
	}
	oe = -4
	if od == 0 {
		gO = gO + oe
		gP = gP + -1
		gQ = gQ + oe
		goto hN
	}
hO:
	if od != 0 {
		goto d
	}
	goto c
he:
	Da = m.G36
	if n5 != Da {
		goto r
	}
	Db = Fn8224(m, i, f)
	a = m.M
	bT = Db
	goto n
hJ:
	Do = m.G17
	if dY != Do {
		goto hP
	}
	if i == f {
		goto c
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Dq = m.G17
	if Dp != Dq {
		goto r
	}
	Dr = m.Env.PyUnicode_Equal(m, i, f)
	a = m.M
	if Dr == 0 {
		goto d
	}
	goto c
hK:
	Dg = m.G35
	if n6 != Dg {
		goto r
	}
	eM = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(gR) {
		goto hQ
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if base.F64_eq(eM, base.F64_convert_i32_s(Dh*(1-gR&3))) != 0 {
		goto c
	}
	goto d
hL:
	n7 = 3
	n8 = e9 & n7
	if n8 != gN&n7 {
		goto d
	}
	n9 = 3
	oa = int32(uint32(e9) >> (uint(n9) % 32))
	if base.B2i32(oa-int32(uint32(gN)>>(uint(n9)%32)) != 0)&base.B2i32(n8 != 1) != 0 {
		goto d
	}
	dZ = oa
	goto hM
hQ:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(eM)<<1) {
		goto d
	}
	of = gR & 3
	if base.F64_ge(eM, float64(0)) == 0 {
		goto hR
	}
	if 1 < uint32(of) {
		goto d
	}
	if base.F64_lt(eM, float64(1.073741824e+09)) != 0 {
		goto d
	}
hS:
	Di = m.G1
	bu = m.Env.PyObject_RichCompare(m, i, f, int32(3))
	a = m.M
	if bu != 0 {
		goto hT
	}
	u = W
	v = Di + 1698
	w = 2981
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
hR:
	if of == 0 {
		goto d
	}
	if base.F64_gt(eM, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto hS
hT:
	Dj = m.G31
	if bu == Dj {
		goto cI
	}
	Dk = m.G30
	if bu == Dk {
		goto cI
	}
	Dl = m.G5
	if bu != Dl {
		goto hU
	}
cI:
	Dm = m.G31
	fa = base.B2i32(bu == Dm)
hV:
	og = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < og {
		bT = fa
		goto n
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oh
	if oh != 0 {
		bT = fa
		goto n
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	bT = fa
	goto n
hU:
	Dn = m.Env.PyObject_IsTrue(m, bu)
	a = m.M
	fa = Dn
	goto hV
hP:
	Ds = m.G37
	if dY != Ds {
		goto hW
	}
	if i == f {
		goto c
	}
	oi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Dt = m.G37
	if oi != Dt {
		goto hX
	}
	Du = Fn8349(m, i, f)
	a = m.M
	if Du != 0 {
		goto d
	}
	goto c
hW:
	Dx = m.G38
	if dY != Dx {
		goto r
	}
	if i == f {
		goto c
	}
	oj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Dy = m.G38
	if oj != Dy {
		goto hY
	}
	Dz = Fn8351(m, i, f)
	a = m.M
	if Dz != 0 {
		goto d
	}
	goto c
hX:
	Dv = m.G38
	if oi != Dv {
		goto r
	}
	Dw = Fn8350(m, i, f)
	a = m.M
	if Dw != 0 {
		goto d
	}
	goto c
hY:
	DA = m.G37
	if oj != DA {
		goto r
	}
	DB = Fn8352(m, i, f)
	a = m.M
	vv = DB
	goto b5
hI:
	DD = m.G31
	if bv == DD {
		goto cJ
	}
	DE = m.G30
	if bv == DE {
		goto cJ
	}
	DF = m.G5
	if bv != DF {
		goto hZ
	}
cJ:
	DG = m.G31
	fb = base.B2i32(bv == DG)
h0:
	ok = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ok {
		bT = fb
		goto n
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ol
	if ol != 0 {
		bT = fb
		goto n
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	bT = fb
	goto n
hZ:
	DH = m.Env.PyObject_IsTrue(m, bv)
	a = m.M
	fb = DH
	goto h0
hH:
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = op
	DM = m.G5
	if op != 0 {
		k = V
		l = i
		h = DM
		af = gS
		bU = bq
		bV = br
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	DN = m.G5
	oq = V
	or = DN
	os = gS
	goto b9
fL:
	cP = m.Env.PyLong_FromSsize_t(m, ot)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
	DP = m.G1
	if cP == 0 {
		aR = DP + 1698
		aS = co
		aT = k
		aU = l
		aV = h
		goto h
	}
	gT = Fn8133(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gT
	DQ = m.G1
	if gT == 0 {
		aR = DQ + 1698
		aS = co
		aT = k
		aU = l
		aV = h
		goto h
	}
	DR = m.G1
	ou = m.Env.PyObject_Size(m, gT)
	a = m.M
	if ou == -1 {
		aR = DR + 1698
		aS = co
		aT = k
		aU = l
		aV = h
		goto h
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ov = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < ov {
		goto cK
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = ow
	if ow != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
cK:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gV
	gW = m.Env.PyLong_FromSsize_t(m, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gW
	DS = m.G1
	if gW == 0 {
		u = gV
		v = DS + 1698
		w = co
		x = d
		y = e
		z = k
		A = l
		B = h
		goto b
	}
	DT = m.G1
	cQ = Fn8341(m, l2, gW)
	a = m.M
	if cQ == 0 {
		u = gV
		v = DT + 1698
		w = co
		x = d
		y = e
		z = k
		A = l
		B = h
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ox = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < ox {
		goto cL
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = oy
	if oy != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
cL:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gY
	DU = m.G1
	oz = Fn8342(m, cP, cQ)
	a = m.M
	if !(gY <= oz) {
		p = b
		C = g
		D = c
		q = gY
		E = DU + 1698
		F = f
		G = n
		H = co
		r = cQ
		s = 0
		I = d
		J = e
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < oA {
		goto cM
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = oB
	if oB != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	oC = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < oC {
		goto cN
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = oD
	if oD != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cN:
	if oz == 0 {
		goto h1
	}
	DV = m.G1
	oE = 0
	gZ = 3006
	cR = Fn8133(m, l1, -1, 1)
	a = m.M
	if cR != 0 {
		goto h2
	}
	u = oE
	v = DV + 1698
	w = gZ
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
h1:
	D6 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[253])))
	D7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(D7)+72))
	if oQ == 0 {
		goto h3
	}
	D8 = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, c, oP)
	a = m.M
	aE = D8
h4:
	Ea = m.G1
	X = 0
	oR = 3013
	if aE != 0 {
		goto h5
	}
	u = X
	v = Ea + 1698
	w = oR
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
h2:
	cS = m.Env.PyNumber_InPlaceAdd(m, cR, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	DW = m.G1
	if cS == 0 {
		p = b
		C = g
		D = c
		q = oE
		E = DW + 1698
		F = f
		G = n
		H = gZ
		r = cR
		s = 0
		I = d
		J = e
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < oF {
		goto cO
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = oG
	if oG != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
cO:
	oH = 0
	DX = Fn8201(m, l1, -1, cS, 1)
	a = m.M
	DY = m.G1
	if !(oH <= DX) {
		u = oH
		v = DY + 1698
		w = gZ
		x = d
		y = e
		z = k
		A = l
		B = h
		goto b
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < oI {
		goto cP
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = oJ
	if oJ != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cP:
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oK
	if aj == oK {
		wR = e
		wS = k
		wT = l
		wU = h
		wV = af
		wW = bU
		wX = bV
		goto bZ
	}
	oL = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[221])))
	g0 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[258])))
	D0 = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	d0 = m.Env.X_PyDict_GetItem_KnownHash(m, DZ, g0, D0)
	a = m.M
	if d0 == 0 {
		goto h6
	}
	oM = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oM {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = oM + 1
h7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	ey = d0
	goto b6
h6:
	oN = m.Env.PyErr_Occurred(m)
	a = m.M
	if oN == 0 {
		goto cQ
	}
	D1 = m.G11
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)))
	D3 = m.Env.PyErr_GivenExceptionMatches(m, oN, D2)
	a = m.M
	if D3 != 0 {
		goto h8
	}
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oO
	D4 = m.G1
	u = oO
	v = D4 + 1698
	w = 3007
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
cQ:
	g1 = Fn7969(m, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g1
	D5 = m.G1
	if g1 != 0 {
		ey = g1
		goto b6
	}
	u = 0
	v = D5 + 1698
	w = 3007
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
h8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cQ
h3:
	D9 = m.Env.PyObject_GetAttr(m, c, oP)
	a = m.M
	aE = D9
	goto h4
h5:
	Eb = m.G31
	if aE == Eb {
		goto cR
	}
	Ec = m.G30
	if aE == Ec {
		goto cR
	}
	Ed = m.G5
	if aE != Ed {
		goto h9
	}
cR:
	Ee = m.G31
	oU = base.B2i32(aE == Ee)
	goto b7
h9:
	Ef = m.G1
	oS = 0
	oT = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if oS <= oT {
		oU = oT
		goto b7
	}
	p = b
	C = g
	D = c
	q = 0
	E = Ef + 1698
	F = f
	G = n
	H = oR
	r = aE
	s = oS
	I = d
	J = e
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
s:
	p = b
	C = g
	D = c
	q = c7
	E = c8
	F = f
	G = n
	H = c9
	r = da
	s = 0
	I = d
	J = Y
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
cS:
	c7 = vm
	c8 = vn
	c9 = pB
	da = a5
	goto s
cT:
	JT = m.G5
	vj = *(*int32)(unsafe.Add(a, uint32(JT)))
	if 1073741823 < vj {
		goto ia
	}
	JU = m.G5
	*(*int32)(unsafe.Add(a, uint32(JU))) = vj + 1
ia:
	vk = *(*int32)(unsafe.Add(a, uint32(h)))
	JV = m.G5
	if vk <= 1073741823 {
		goto ib
	}
	ba = g
	bb = f
	aW = n
	bc = d
	bd = Y
	be = k
	bf = l
	bg = JV
	bh = j
	bM = fI
	bN = af
	bO = bU
	bP = bV
	goto i
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c6
	JK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JK
	JL = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[259])))
	u6 = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, JM, b+48, int32(-2147483646), u6)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fH == u6 {
		goto aW
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < u7 {
		goto aW
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = u8
	if u8 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	u9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < u9 {
		goto cU
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = va
	if va != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
cU:
	vb = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < vb {
		goto cV
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = vc
	if vc != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cV:
	vd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = vd
	JN = m.G1
	if a9 != 0 {
		goto ic
	}
	c7 = vd
	c8 = JN + 1698
	c9 = d2
	da = 0
	goto s
k:
	p = b
	C = g
	D = c
	q = b2
	E = b3
	F = f
	G = n
	H = b4
	r = b5
	s = 0
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
o:
	b2 = X
	b3 = cy
	b4 = cz
	b5 = 0
	goto k
f:
	p = b
	C = g
	D = c
	q = 0
	E = ap
	F = f
	G = n
	H = aq
	r = ar
	s = as
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
aX:
	IA = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[260])))
	IB = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	to = *(*int32)(unsafe.Add(a, uint32(IB)+64))
	if to == 0 {
		goto id
	}
	IC = m.G1
	ID = m.Env.Py_EnterRecursiveCall(m, IC+15237)
	a = m.M
	if ID != 0 {
		goto aY
	}
	tp = 0
	hY = m.T0[to].(func(*base.Module, int32, int32, int32) int32)(m, a8, tn, tp)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hY == tp {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hY
	ts = hY
ig:
	tt = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < tt {
		goto cW
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = tu
	if tu != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cW:
	IK = m.G1
	tv = 3030
	bB = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bB != 0 {
		goto ih
	}
	cy = IK + 1698
	cz = tv
	goto o
cX:
	p = b
	C = g
	D = c
	q = tk
	E = tl
	F = f
	G = n
	H = tm
	r = by
	s = am
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
p:
	Ix = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(Z)))
	if th <= 1073741823 {
		goto ii
	}
	tj = Ix + 1698
ij:
	tk = b0
	tl = tj
	tm = b1
	goto cX
I:
	b0 = 0
	b1 = 3039
	goto p
J:
	H7 = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[254])))
	H8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sT = *(*int32)(unsafe.Add(a, uint32(H8)+72))
	if sT == 0 {
		goto ik
	}
	H9 = m.T0[sT].(func(*base.Module, int32, int32) int32)(m, c, sS)
	a = m.M
	aG = H9
il:
	Ib = m.G1
	sU = 3043
	if aG != 0 {
		goto im
	}
	u = X
	v = Ib + 1698
	w = sU
	x = ab
	y = S
	z = k
	A = l
	B = h
	goto b
aZ:
	GV = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[261])))
	GW = *(*int32)(unsafe.Add(a, uint32(al)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(GW)+64))
	if rn == 0 {
		goto in
	}
	hE = 3038
	ro = m.G1
	GX = m.Env.Py_EnterRecursiveCall(m, ro+15237)
	a = m.M
	if GX == 0 {
		goto io
	}
	b2 = X
	b3 = ro + 1698
	b4 = hE
	b5 = al
	goto k
ip:
	FS = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[254])))
	FT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(FT)+72))
	if qf == 0 {
		goto iq
	}
	FU = m.T0[qf].(func(*base.Module, int32, int32) int32)(m, c, qe)
	a = m.M
	aF = FU
ir:
	FW = m.G1
	qg = 3048
	if aF != 0 {
		goto is
	}
	u = X
	v = FW + 1698
	w = qg
	x = d
	y = S
	z = k
	A = l
	B = h
	goto b
it:
	E1 = m.G1
	T = m.Env.PySequence_List(m, c)
	a = m.M
	if T != 0 {
		goto iu
	}
	u = X
	v = E1 + 1698
	w = 3024
	x = d
	y = S
	z = k
	A = l
	B = h
	goto b
cY:
	EM = m.G1
	pB = 3017
	a5 = m.Env.PyNumber_Add(m, Y, j)
	a = m.M
	if a5 != 0 {
		goto iv
	}
	c7 = 0
	c8 = EM + 1698
	c9 = pB
	da = ha
	goto s
aH:
	pz = m.G1
	pA = 0
	EK = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[228])))
	EL = m.Env.PyObject_HasAttrWithError(m, c, EK)
	a = m.M
	switch EL + 1 {
	case 0:
		p = b
		C = g
		D = c
		q = X
		E = pz + 1698
		F = f
		G = n
		H = 3022
		r = pA
		s = pA
		I = d
		J = S
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	case 1:
		goto it
	default:
		goto ip
	}
gH:
	Ej = m.G1
	cT = m.Env.PyLong_FromSsize_t(m, oX+1)
	a = m.M
	if cT == 0 {
		u = X
		v = Ej + 1698
		w = g2
		x = d
		y = e
		z = k
		A = l
		B = h
		goto b
	}
	Ek = m.G1
	oY = 0
	oZ = Fn8342(m, cT, l2)
	a = m.M
	if !(oY <= oZ) {
		p = b
		C = g
		D = c
		q = 0
		E = Ek + 1698
		F = f
		G = n
		H = g2
		r = cT
		s = oY
		I = d
		J = e
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < o0 {
		goto cZ
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = o1
	if o1 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
cZ:
	if oZ == 0 {
		S = e
		goto aH
	}
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o2
	o3 = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[221])))
	g3 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[235])))
	Em = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	d1 = m.Env.X_PyDict_GetItem_KnownHash(m, El, g3, Em)
	a = m.M
	if d1 == o2 {
		goto iw
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < o4 {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = o4 + 1
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d1
	fc = d1
iy:
	Es = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	Et = m.G43
	if Es == Et {
		goto iz
	}
	bW = 0
	fd = -2147483647
	fe = bj
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
	Eu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Y = Fn7958(m, Eu, fe, fd)
	a = m.M
	if bW == 0 {
		goto a1
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pb {
		goto a1
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = pc
	if pc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	pd = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < pd {
		goto c0
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = pe
	if pe != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
c0:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ha
	Ev = m.G1
	if Y != 0 {
		goto iA
	}
	at = Ev + 1698
	au = 3015
	av = ha
	aw = d
	ax = e
	ay = k
	az = l
	aA = h
	goto e
iw:
	o5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o5 == 0 {
		goto c1
	}
	En = m.G11
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	Ep = m.Env.PyErr_GivenExceptionMatches(m, o5, Eo)
	a = m.M
	if Ep != 0 {
		goto iB
	}
	o6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o6
	Eq = m.G1
	u = o6
	v = Eq + 1698
	w = 3015
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
c1:
	g4 = Fn7969(m, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g4
	Er = m.G1
	if g4 != 0 {
		fc = g4
		goto iy
	}
	u = 0
	v = Er + 1698
	w = 3015
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
iB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c1
iz:
	cU = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cU
	g5 = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	o7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < o7 {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = o7 + 1
iC:
	o8 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < o8 {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = o8 + 1
iD:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g5
	g7 = 2
	g8 = b + 48
	o9 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < o9 {
		bW = cU
		fd = g7
		fe = g8
		goto a0
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = pa
	if pa != 0 {
		bW = cU
		fd = g7
		fe = g8
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
	bW = cU
	fd = g7
	fe = g8
	goto a0
iA:
	if e == 0 {
		goto a2
	}
	pf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pf {
		goto a2
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pg
	if pg != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a2:
	Ew = m.G31
	if Y == Ew {
		goto c2
	}
	Ex = m.G30
	if Y == Ex {
		goto c2
	}
	Ey = m.G5
	if Y != Ey {
		goto iE
	}
c2:
	Ez = m.G31
	pj = base.B2i32(Y == Ez)
iF:
	if pj != 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	pk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pk {
		pl = c
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = pk + 1
	EB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	pl = EB
iG:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pl
	EC = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[262])))
	a4 = m.Env.PyObject_VectorcallMethod(m, ED, b+48, int32(-2147483647), hb)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ff == hb {
		goto a3
	}
	pm = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < pm {
		goto a3
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = pn
	if pn != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
a3:
	po = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = po
	EE = m.G1
	pp = 3016
	if a4 != 0 {
		goto iH
	}
	pq = EE + 1698
	pr = pp
	ps = po
iI:
	pt = 0
	p = b
	C = g
	D = c
	q = pt
	E = pq
	F = f
	G = n
	H = pr
	r = pt
	s = ps
	I = d
	J = Y
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
iH:
	EF = m.G31
	if a4 == EF {
		goto c3
	}
	EG = m.G30
	if a4 == EG {
		goto c3
	}
	EH = m.G5
	if a4 != EH {
		goto iJ
	}
c3:
	EI = m.G31
	pw = base.B2i32(a4 == EI)
iK:
	px = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < px {
		goto c4
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = py
	if py != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c4:
	if pw != 0 {
		goto cY
	}
	S = Y
	goto aH
iE:
	EA = m.G1
	ph = 0
	pi = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if ph <= pi {
		pj = pi
		goto iF
	}
	pq = EA + 1698
	pr = 3016
	ps = ph
	goto iI
iJ:
	EJ = m.G1
	pu = 0
	pv = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	if pu <= pv {
		pw = pv
		goto iK
	}
	p = b
	C = g
	D = c
	q = 0
	E = EJ + 1698
	F = f
	G = n
	H = pp
	r = a4
	s = pu
	I = d
	J = Y
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
iv:
	EN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	EO = m.G20
	if EN != EO {
		goto iL
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if pC <= fg {
		goto c5
	}
	if fg <= pC>>1 {
		goto c5
	}
	pD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pD {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = pD + 1
iM:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fg + 1
	EP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(EP+fg<<2))) = a5
K:
	pJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pJ {
		goto c6
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pK
	if pK != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
c6:
	if aj != 0 {
		goto iN
	}
	fI = 0
	goto cT
iL:
	pF = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	pG = 0
	fh = m.Env.PyObject_VectorcallMethod(m, ES, b+48, int32(-2147483646), pG)
	a = m.M
	if fh != 0 {
		goto iO
	}
	vm = pG
	vn = pF + 1698
	goto cS
c5:
	EQ = m.G1
	pE = 0
	ER = m.Env.PyList_Append(m, l1, a5)
	a = m.M
	if pE <= ER {
		goto K
	}
	vm = pE
	vn = EQ + 1698
	goto cS
iO:
	pH = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < pH {
		goto K
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = pI
	if pI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
	goto K
iN:
	bX = Fn8133(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	ET = m.G1
	hc = 0
	d2 = 3019
	if bX == 0 {
		c7 = hc
		c8 = ET + 1698
		c9 = d2
		da = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	pL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pL {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = pL + 1
iP:
	pM = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[221])))
	hd = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[258])))
	EV = *(*int32)(unsafe.Add(a, uint32(hd)+12))
	d3 = m.Env.X_PyDict_GetItem_KnownHash(m, EU, hd, EV)
	a = m.M
	if d3 == 0 {
		goto iQ
	}
	pN = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < pN {
		c6 = d3
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = pN + 1
	c6 = d3
	goto aV
iQ:
	pO = m.Env.PyErr_Occurred(m)
	a = m.M
	if pO == 0 {
		goto c7
	}
	EW = m.G1
	EX = m.G11
	EY = *(*int32)(unsafe.Add(a, uint32(EX)))
	EZ = m.Env.PyErr_GivenExceptionMatches(m, pO, EY)
	a = m.M
	if EZ != 0 {
		goto iR
	}
	c7 = hc
	c8 = EW + 1698
	c9 = d2
	da = 0
	goto s
c7:
	E0 = m.G1
	pP = Fn7969(m, hd)
	a = m.M
	if pP != 0 {
		c6 = pP
		goto aV
	}
	c7 = hc
	c8 = E0 + 1698
	c9 = d2
	da = 0
	goto s
iR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c7
iu:
	if d == 0 {
		goto a4
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < pQ {
		goto a4
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = pR
	if pR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a4:
	E2 = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[225])))
	E3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(E3)+72))
	if pT == 0 {
		goto iS
	}
	E4 = m.T0[pT].(func(*base.Module, int32, int32) int32)(m, c, pS)
	a = m.M
	ag = E4
iT:
	E6 = m.G1
	he = 3025
	if ag != 0 {
		goto iU
	}
	cy = E6 + 1698
	cz = he
	goto o
iS:
	E5 = m.Env.PyObject_GetAttr(m, c, pS)
	a = m.M
	ag = E5
	goto iT
iU:
	E7 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[264])))
	E8 = m.G5
	if d4 != E8 {
		goto iV
	}
	E9 = m.G5
	if ag != E9 {
		goto L
	}
	d5 = 1
M:
	pX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pX {
		goto c8
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pY
	if pY != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
c8:
	if d5 == 0 {
		goto iW
	}
	pZ = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[221])))
	hh = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[265])))
	Fm = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	d6 = m.Env.X_PyDict_GetItem_KnownHash(m, Fl, hh, Fm)
	a = m.M
	if d6 == 0 {
		goto iX
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < p0 {
		a8 = d6
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = p0 + 1
	a8 = d6
	goto aX
iY:
	Fk = m.Env.PyUnicode_Equal(m, ag, d4)
	a = m.M
	d5 = base.B2i32(Fk != 0)
	goto M
L:
	Fd = m.G1
	bw = m.Env.PyObject_RichCompare(m, ag, d4, int32(2))
	a = m.M
	if bw != 0 {
		goto iZ
	}
	b2 = X
	b3 = Fd + 1698
	b4 = he
	b5 = ag
	goto k
iV:
	hf = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Fa = m.G35
	if hf == Fa {
		goto L
	}
	Fb = m.G36
	if hf != Fb {
		goto i0
	}
	if ag != d4 {
		goto L
	}
	d5 = 1
	goto M
i0:
	Fc = m.G17
	if hf != Fc {
		goto L
	}
	if ag != d4 {
		goto iY
	}
	d5 = 1
	goto M
iZ:
	Fe = m.G31
	if bw == Fe {
		goto c9
	}
	Ff = m.G30
	if bw == Ff {
		goto c9
	}
	Fg = m.G5
	if bw != Fg {
		goto i1
	}
c9:
	Fh = m.G31
	hg = base.B2i32(bw == Fh)
i2:
	pU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pU {
		goto da
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = pV
	if pV != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
da:
	Fj = m.G1
	pW = 0
	if pW <= hg {
		d5 = hg
		goto M
	}
	ap = Fj + 1698
	aq = he
	ar = ag
	as = pW
	goto f
i1:
	Fi = m.Env.PyObject_IsTrue(m, bw)
	a = m.M
	hg = Fi
	goto i2
iW:
	Fs = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[225])))
	Ft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(Ft)+72))
	if p4 == 0 {
		goto i3
	}
	Fu = m.T0[p4].(func(*base.Module, int32, int32) int32)(m, c, p3)
	a = m.M
	ah = Fu
i4:
	Fw = m.G1
	hi = 3036
	if ah != 0 {
		goto i5
	}
	cy = Fw + 1698
	cz = hi
	goto o
iX:
	p1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p1 == 0 {
		goto db
	}
	Fn = m.G1
	Fo = m.G11
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	Fq = m.Env.PyErr_GivenExceptionMatches(m, p1, Fp)
	a = m.M
	if Fq != 0 {
		goto i6
	}
	cy = Fn + 1698
	cz = 3030
	goto o
db:
	Fr = m.G1
	p2 = Fn7969(m, hh)
	a = m.M
	if p2 != 0 {
		a8 = p2
		goto aX
	}
	cy = Fr + 1698
	cz = 3030
	goto o
i6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto db
i3:
	Fv = m.Env.PyObject_GetAttr(m, c, p3)
	a = m.M
	ah = Fv
	goto i4
i5:
	Fx = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[266])))
	Fy = m.G5
	if d7 != Fy {
		goto i7
	}
	Fz = m.G5
	if ah != Fz {
		goto N
	}
	d8 = 1
O:
	p8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < p8 {
		goto dc
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = p9
	if p9 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dc:
	if d8 != 0 {
		goto i8
	}
	ab = T
	goto J
i9:
	FK = m.Env.PyUnicode_Equal(m, ah, d7)
	a = m.M
	d8 = base.B2i32(FK != 0)
	goto O
N:
	FD = m.G1
	bx = m.Env.PyObject_RichCompare(m, ah, d7, int32(2))
	a = m.M
	if bx != 0 {
		goto ja
	}
	b2 = X
	b3 = FD + 1698
	b4 = hi
	b5 = ah
	goto k
i7:
	hj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	FA = m.G35
	if hj == FA {
		goto N
	}
	FB = m.G36
	if hj != FB {
		goto jb
	}
	if ah != d7 {
		goto N
	}
	d8 = 1
	goto O
jb:
	FC = m.G17
	if hj != FC {
		goto N
	}
	if ah != d7 {
		goto i9
	}
	d8 = 1
	goto O
ja:
	FE = m.G31
	if bx == FE {
		goto dd
	}
	FF = m.G30
	if bx == FF {
		goto dd
	}
	FG = m.G5
	if bx != FG {
		goto jc
	}
dd:
	FH = m.G31
	hk = base.B2i32(bx == FH)
jd:
	p5 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < p5 {
		goto de
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = p6
	if p6 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
de:
	FJ = m.G1
	p7 = 0
	if p7 <= hk {
		d8 = hk
		goto O
	}
	ap = FJ + 1698
	aq = hi
	ar = ah
	as = p7
	goto f
jc:
	FI = m.Env.PyObject_IsTrue(m, bx)
	a = m.M
	hk = FI
	goto jd
i8:
	qa = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[221])))
	hl = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[265])))
	FM = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	d9 = m.Env.X_PyDict_GetItem_KnownHash(m, FL, hl, FM)
	a = m.M
	if d9 == 0 {
		goto je
	}
	qb = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < qb {
		al = d9
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = qb + 1
	al = d9
	goto aZ
je:
	qc = m.Env.PyErr_Occurred(m)
	a = m.M
	if qc == 0 {
		goto df
	}
	FN = m.G1
	FO = m.G11
	FP = *(*int32)(unsafe.Add(a, uint32(FO)))
	FQ = m.Env.PyErr_GivenExceptionMatches(m, qc, FP)
	a = m.M
	if FQ != 0 {
		goto jf
	}
	cy = FN + 1698
	cz = 3038
	goto o
df:
	FR = m.G1
	qd = Fn7969(m, hl)
	a = m.M
	if qd != 0 {
		al = qd
		goto aZ
	}
	cy = FR + 1698
	cz = 3038
	goto o
jf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto df
iq:
	FV = m.Env.PyObject_GetAttr(m, c, qe)
	a = m.M
	aF = FV
	goto ir
is:
	FX = m.G31
	if aF == FX {
		goto dg
	}
	FY = m.G30
	if aF == FY {
		goto dg
	}
	FZ = m.G5
	if aF != FZ {
		goto jg
	}
dg:
	F0 = m.G31
	qj = base.B2i32(aF == F0)
jh:
	qk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < qk {
		goto dh
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ql
	if ql != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
dh:
	if qj == 0 {
		goto di
	}
	F2 = m.G5
	if g == F2 {
		goto ji
	}
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if F3&1 == 0 {
		goto di
	}
ji:
	qm = 0
	F4 = m.Env.PyList_Insert(m, n, qm, c)
	a = m.M
	F5 = m.G1
	if F4 == -1 {
		goto jj
	}
	cB = d
	cC = S
	cD = h
	cE = aj
	cF = 1
	goto m
jg:
	F1 = m.G1
	qh = 0
	qi = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	if qh <= qi {
		qj = qi
		goto jh
	}
	p = b
	C = g
	D = c
	q = 0
	E = F1 + 1698
	F = f
	G = n
	H = qg
	r = aF
	s = qh
	I = d
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
di:
	qn = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[221])))
	hm = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[235])))
	F7 = *(*int32)(unsafe.Add(a, uint32(hm)+12))
	ea = m.Env.X_PyDict_GetItem_KnownHash(m, F6, hm, F7)
	a = m.M
	if ea == 0 {
		goto jk
	}
	qo = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qo {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = qo + 1
jl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ea
	fi = ea
jm:
	Gd = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	Ge = m.G43
	if Gd == Ge {
		goto jn
	}
	bY = 0
	fj = -2147483647
	fk = bj
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	Gf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aa = Fn7958(m, Gf, fk, fj)
	a = m.M
	if bY == 0 {
		goto a6
	}
	qv = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < qv {
		goto a6
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = qw
	if qw != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
a6:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qx = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < qx {
		goto dj
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = qy
	if qy != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
dj:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ht
	Gg = m.G1
	if aa != 0 {
		goto jo
	}
	at = Gg + 1698
	au = 3055
	av = ht
	aw = d
	ax = S
	ay = k
	az = l
	aA = h
	goto e
jj:
	at = F5 + 1698
	au = 3051
	av = qm
	aw = d
	ax = S
	ay = k
	az = l
	aA = h
	goto e
jk:
	qp = m.Env.PyErr_Occurred(m)
	a = m.M
	if qp == 0 {
		goto dk
	}
	F8 = m.G11
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)))
	Ga = m.Env.PyErr_GivenExceptionMatches(m, qp, F9)
	a = m.M
	if Ga != 0 {
		goto jp
	}
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qq
	Gb = m.G1
	at = Gb + 1698
	au = 3055
	av = qq
	aw = d
	ax = S
	ay = k
	az = l
	aA = h
	goto e
dk:
	hn = Fn7969(m, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hn
	Gc = m.G1
	if hn != 0 {
		fi = hn
		goto jm
	}
	u = X
	v = Gc + 1698
	w = 3055
	x = d
	y = S
	z = k
	A = l
	B = h
	goto b
jp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dk
jn:
	ho = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	qr = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < qr {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = qr + 1
jq:
	qs = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < qs {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = qs + 1
jr:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ho
	hq = 2
	hr = b + 48
	qt = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < qt {
		bY = eb
		fj = hq
		fk = hr
		goto a5
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = qu
	if qu != 0 {
		bY = eb
		fj = hq
		fk = hr
		goto a5
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
	bY = eb
	fj = hq
	fk = hr
	goto a5
jo:
	if S == 0 {
		goto a7
	}
	qz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < qz {
		goto a7
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = qA
	if qA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a7:
	Gh = m.G31
	if aa == Gh {
		goto dl
	}
	Gi = m.G30
	if aa == Gi {
		goto dl
	}
	Gj = m.G5
	if aa != Gj {
		goto js
	}
dl:
	Gk = m.G31
	qD = base.B2i32(aa == Gk)
jt:
	if qD != 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	qE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qE {
		qF = c
		goto ju
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = qE + 1
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qF = Gm
ju:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qF
	Gn = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[262])))
	a6 = m.Env.PyObject_VectorcallMethod(m, Go, b+48, int32(-2147483647), hu)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fl == hu {
		goto a8
	}
	qG = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < qG {
		goto a8
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = qH
	if qH != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
a8:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fm
	Gp = m.G1
	qI = 3056
	if a6 != 0 {
		goto jv
	}
	fq = Gp + 1698
	fr = qI
	fs = fm
a9:
	rl = 0
	p = b
	C = g
	D = c
	q = rl
	E = fq
	F = f
	G = n
	H = fr
	r = rl
	s = fs
	I = d
	J = aa
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
js:
	Gl = m.G1
	qB = 0
	qC = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if qB <= qC {
		qD = qC
		goto jt
	}
	fq = Gl + 1698
	fr = 3056
	fs = qB
	goto a9
dn:
	p = b
	C = g
	D = c
	q = rh
	E = ri
	F = f
	G = n
	H = rj
	r = rk
	s = 0
	I = d
	J = aa
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
ba:
	rh = 0
	ri = hB
	rj = hC
	rk = hD
	goto dn
do:
	p = b
	C = g
	D = c
	q = 0
	E = rf
	F = f
	G = n
	H = qN
	r = a7
	s = rg
	I = d
	J = aa
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
P:
	if aj != 0 {
		goto jw
	}
	re = 0
jx:
	cB = d
	cC = aa
	cD = h
	cE = re
	cF = af
	goto m
jy:
	GC = m.G1
	hv = 3060
	cV = Fn8133(m, l1, -1, 1)
	a = m.M
	if cV != 0 {
		goto jz
	}
	fq = GC + 1698
	fr = hv
	fs = fm
	goto a9
dm:
	Gv = m.G1
	qN = 3057
	a7 = m.Env.PyNumber_Add(m, aa, j)
	a = m.M
	if a7 != 0 {
		goto jA
	}
	hB = Gv + 1698
	hC = qN
	hD = ht
	goto ba
jv:
	Gq = m.G31
	if a6 == Gq {
		goto dp
	}
	Gr = m.G30
	if a6 == Gr {
		goto dp
	}
	Gs = m.G5
	if a6 != Gs {
		goto jB
	}
dp:
	Gt = m.G31
	qK = base.B2i32(a6 == Gt)
jC:
	qL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < qL {
		goto dq
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = qM
	if qM != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dq:
	if qK == 0 {
		goto jy
	}
	goto dm
jB:
	Gu = m.G1
	qJ = m.Env.PyObject_IsTrue(m, a6)
	a = m.M
	if 0 <= qJ {
		qK = qJ
		goto jC
	}
	rh = 0
	ri = Gu + 1698
	rj = qI
	rk = a6
	goto dn
jA:
	Gw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Gx = m.G20
	if Gw != Gx {
		goto jD
	}
	qO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if qO <= fn {
		goto dr
	}
	if fn <= qO>>1 {
		goto dr
	}
	qP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < qP {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = qP + 1
jE:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fn + 1
	Gy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(Gy+fn<<2))) = a7
Q:
	qV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < qV {
		goto P
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = qW
	if qW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto P
jD:
	qR = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	qS = 0
	fo = m.Env.PyObject_VectorcallMethod(m, GB, b+48, int32(-2147483646), qS)
	a = m.M
	if fo != 0 {
		goto jF
	}
	rf = qR + 1698
	rg = qS
	goto do
dr:
	Gz = m.G1
	qQ = 0
	GA = m.Env.PyList_Append(m, l1, a7)
	a = m.M
	if qQ <= GA {
		goto Q
	}
	rf = Gz + 1698
	rg = qQ
	goto do
jF:
	qT = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < qT {
		goto Q
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = qU
	if qU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
	goto Q
jz:
	qX = m.Env.PyNumber_InPlaceAdd(m, cV, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qX
	GD = m.G1
	if qX == 0 {
		p = b
		C = g
		D = c
		q = 0
		E = GD + 1698
		F = f
		G = n
		H = hv
		r = cV
		s = fm
		I = d
		J = aa
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	}
	qY = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < qY {
		goto ds
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = qZ
	if qZ != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ds:
	q0 = 0
	GE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	GF = Fn8201(m, l1, -1, GE, 1)
	a = m.M
	GG = m.G1
	if !(q0 <= GF) {
		hB = GG + 1698
		hC = hv
		hD = q0
		goto ba
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	q1 = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < q1 {
		goto dt
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = q2
	if q2 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto P
jw:
	q3 = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[221])))
	hx = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[258])))
	GI = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	ec = m.Env.X_PyDict_GetItem_KnownHash(m, GH, hx, GI)
	a = m.M
	if ec == 0 {
		goto jG
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < q4 {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = q4 + 1
jH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	q6 = ec
jI:
	GO = m.G1
	q7 = 0
	q8 = 3061
	cp = Fn8353(m, j, q6)
	a = m.M
	if cp != 0 {
		goto jJ
	}
	fq = GO + 1698
	fr = q8
	fs = q7
	goto a9
jG:
	q5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q5 == 0 {
		goto du
	}
	GJ = m.G11
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)))
	GL = m.Env.PyErr_GivenExceptionMatches(m, q5, GK)
	a = m.M
	if GL != 0 {
		goto jK
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fp
	GM = m.G1
	p = b
	C = g
	D = c
	q = fp
	E = GM + 1698
	F = f
	G = n
	H = 3061
	r = fp
	s = fp
	I = d
	J = aa
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
du:
	hy = Fn7969(m, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hy
	GN = m.G1
	if hy != 0 {
		q6 = hy
		goto jI
	}
	hB = GN + 1698
	hC = 3061
	hD = 0
	goto ba
jK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto du
jJ:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	q9 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < q9 {
		goto dv
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = ra
	if ra != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	rb = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	GP = m.G17
	if rb != GP {
		hA = m.G1
		GQ = *(*int32)(unsafe.Add(a, uint32(rb)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hA + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = GQ
		GR = m.G10
		GS = *(*int32)(unsafe.Add(a, uint32(GR)))
		GT = m.Env.PyErr_Format(m, GS, hA+24481, b)
		a = m.M
		p = b
		C = g
		D = c
		q = 0
		E = hA + 1698
		F = f
		G = n
		H = q8
		r = cp
		s = q7
		I = d
		J = aa
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	}
	GU = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < rc {
		goto dw
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = rd
	if rd != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
dw:
	re = base.B2i32(GU == 0)
	goto jx
dx:
	rt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < rt {
		goto dy
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ru
	if ru != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
dy:
	G7 = m.G1
	rv = 3038
	by = m.Env.PyList_New(m, int32(1))
	a = m.M
	if by != 0 {
		goto jL
	}
	p = b
	C = g
	D = c
	q = X
	E = G7 + 1698
	F = f
	G = n
	H = rv
	r = 0
	s = hF
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
in:
	G6 = m.G1
	rr = 0
	rs = m.Env.PyObject_Call(m, al, rm, rr)
	a = m.M
	if rs != 0 {
		hF = rs
		goto dx
	}
	ap = G6 + 1698
	aq = 3038
	ar = al
	as = rr
	goto f
io:
	rp = m.T0[rn].(func(*base.Module, int32, int32, int32) int32)(m, al, rm, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if rp != 0 {
		hF = rp
		goto dx
	}
	GY = m.G1
	GZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if GZ != 0 {
		b2 = X
		b3 = GY + 1698
		b4 = hE
		b5 = al
		goto k
	}
	rq = m.G1
	G3 = m.G12
	G4 = *(*int32)(unsafe.Add(a, uint32(G3)))
	m.Env.PyErr_SetString(m, G4, rq+46857)
	a = m.M
	b2 = X
	b3 = rq + 1698
	b4 = hE
	b5 = al
	goto k
jL:
	G8 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*int32)(unsafe.Add(a, uint32(G8))) = hF
	G9 = m.G1
	rw = 0
	am = m.Env.PyList_New(m, rw)
	a = m.M
	if am == 0 {
		ap = G9 + 1698
		aq = 3039
		ar = by
		as = rw
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	rx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < rx {
		ft = T
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = rx + 1
	Ha = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ft = Ha
jM:
	Hb = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if 1 <= Hb {
		goto jN
	}
	ek = 0
	fw = ft
jO:
	sm = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < sm {
		goto dz
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = sn
	if sn != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
dz:
	so = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = so
	if ek == so {
		goto bb
	}
	sp = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < sp {
		goto bb
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sq
	if sq != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bb:
	sr = m.Env.PyNumber_Add(m, by, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = sr
	HN = m.G1
	if sr != 0 {
		goto jP
	}
	tk = 0
	tl = HN + 1698
	tm = rv
	goto cX
jN:
	hG = 0
	ed = hG
	ry = hG
	rz = ft
	hH = hG
jQ:
	Hc = *(*int32)(unsafe.Add(a, uint32(rz)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Hc+hH)))
	rA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rA {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = rA + 1
jR:
	if ed == 0 {
		goto bc
	}
	rB = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < rB {
		goto bc
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = rC
	if rC != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
bc:
	rD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rD
	Hd = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[225])))
	He = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	rF = *(*int32)(unsafe.Add(a, uint32(He)+72))
	if rF == rD {
		goto jS
	}
	Hf = m.T0[rF].(func(*base.Module, int32, int32) int32)(m, Z, rE)
	a = m.M
	ai = Hf
jT:
	rG = 0
	hI = 3040
	if ai == rG {
		b0 = rG
		b1 = hI
		goto p
	}
	Hh = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[229])))
	Hi = m.G5
	if ee != Hi {
		goto jU
	}
	Hj = m.G5
	if ai != Hj {
		goto R
	}
	ef = 1
S:
	rJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < rJ {
		goto dA
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = rK
	if rK != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dA:
	if ef == 0 {
		goto jV
	}
	rL = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[221])))
	hL = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[265])))
	Hu = *(*int32)(unsafe.Add(a, uint32(hL)+12))
	fu = m.Env.X_PyDict_GetItem_KnownHash(m, Ht, hL, Hu)
	a = m.M
	if fu == 0 {
		goto jW
	}
	rM = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < rM {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = rM + 1
jX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fu
jY:
	rR = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[221])))
	hM = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[267])))
	Hz = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	eg = m.Env.X_PyDict_GetItem_KnownHash(m, Hy, hM, Hz)
	a = m.M
	if eg == 0 {
		goto jZ
	}
	rS = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < rS {
		bA = eg
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = rS + 1
	bA = eg
dB:
	HD = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	HE = m.G43
	if HD == HE {
		goto j0
	}
	eh = bA
	rZ = -2147483647
	cW = 0
	r0 = bj
j1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cW
	ei = Fn7958(m, eh, r0, rZ)
	a = m.M
	if cW == 0 {
		goto bd
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < r1 {
		goto bd
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = r2
	if r2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bd:
	r3 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < r3 {
		goto dC
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = r4
	if r4 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
dC:
	r5 = 3039
	if ei != 0 {
		goto j2
	}
	b0 = 0
	b1 = r5
	goto p
j3:
	ek = Z
	fw = hS
	goto jO
jS:
	Hg = m.Env.PyObject_GetAttr(m, Z, rE)
	a = m.M
	ai = Hg
	goto jT
j4:
	Hs = m.Env.PyUnicode_Equal(m, ai, ee)
	a = m.M
	ef = base.B2i32(Hs != 0)
	goto S
R:
	bz = m.Env.PyObject_RichCompare(m, ai, ee, int32(2))
	a = m.M
	if bz != 0 {
		goto j5
	}
	b0 = ai
	b1 = hI
	goto p
jU:
	hJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Hk = m.G35
	if hJ == Hk {
		goto R
	}
	Hl = m.G36
	if hJ != Hl {
		goto j6
	}
	if ai != ee {
		goto R
	}
	ef = 1
	goto S
j6:
	Hm = m.G17
	if hJ != Hm {
		goto R
	}
	if ai != ee {
		goto j4
	}
	ef = 1
	goto S
j5:
	Hn = m.G31
	if bz == Hn {
		goto dD
	}
	Ho = m.G30
	if bz == Ho {
		goto dD
	}
	Hp = m.G5
	if bz != Hp {
		goto j7
	}
dD:
	Hq = m.G31
	hK = base.B2i32(bz == Hq)
j8:
	rH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rH {
		goto dE
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rI
	if rI != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dE:
	if 0 <= hK {
		ef = hK
		goto S
	}
	b0 = ai
	b1 = hI
	goto p
j7:
	Hr = m.Env.PyObject_IsTrue(m, bz)
	a = m.M
	hK = Hr
	goto j8
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	HJ = *(*int32)(unsafe.Add(a, uint32(am)+16))
	hR = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if HJ <= hR {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = hR + 1
	HK = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(HK+hR<<2))) = bZ
ka:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	sl = ry + 1
	hS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	HM = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	if sl < HM {
		ed = Z
		ry = sl
		rz = hS
		hH = hH + 4
		goto jQ
	}
	goto j3
jV:
	rQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rQ {
		bZ = Z
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = rQ + 1
	bZ = Z
	goto be
jW:
	rN = m.Env.PyErr_Occurred(m)
	a = m.M
	if rN == 0 {
		goto dF
	}
	Hv = m.G11
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)))
	Hx = m.Env.PyErr_GivenExceptionMatches(m, rN, Hw)
	a = m.M
	if Hx != 0 {
		goto kb
	}
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = rO
	b0 = rO
	b1 = 3039
	goto p
dF:
	rP = Fn7969(m, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = rP
	if rP != 0 {
		goto jY
	}
	goto I
kb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dF
jZ:
	rT = m.Env.PyErr_Occurred(m)
	a = m.M
	if rT == 0 {
		goto kc
	}
	HA = m.G11
	HB = *(*int32)(unsafe.Add(a, uint32(HA)))
	HC = m.Env.PyErr_GivenExceptionMatches(m, rT, HB)
	a = m.M
	if HC == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kc:
	rU = Fn7969(m, hM)
	a = m.M
	if rU == 0 {
		goto I
	}
	bA = rU
	goto dB
j0:
	hN = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	rV = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < rV {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = rV + 1
kd:
	rW = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < rW {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(hN))) = rW + 1
ke:
	rX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rX {
		goto dG
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rY
	if rY != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dG:
	eh = hN
	rZ = 2
	cW = hO
	r0 = b + 48
	goto j1
j2:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	HF = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	HG = m.G43
	if HF == HG {
		goto kf
	}
	sa = -2147483646
	cX = 0
	ej = cq
	sb = bj
kg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cX
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HI
	sc = Fn7958(m, ej, sb, sa)
	a = m.M
	if cX == 0 {
		goto bf
	}
	sd = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < sd {
		goto bf
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = se
	if se != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bf:
	sf = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < sf {
		goto dH
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = sg
	if sg != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
dH:
	sh = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < sh {
		goto dI
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = si
	if si != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
dI:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hQ
	if sc == hQ {
		b0 = hQ
		b1 = r5
		goto p
	}
	bZ = sc
	goto be
kf:
	fv = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	r6 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < r6 {
		goto kh
	}
	*(*int32)(unsafe.Add(a, uint32(hP))) = r6 + 1
kh:
	r7 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < r7 {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = r7 + 1
ki:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fv
	r8 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < r8 {
		goto dJ
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = r9
	if r9 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dJ:
	sa = 3
	cX = hP
	ej = fv
	sb = b + 48
	goto kg
j9:
	HL = m.Env.PyList_Append(m, am, bZ)
	a = m.M
	sj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < sj {
		goto dK
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = sk
	if sk != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dK:
	if HL != 0 {
		goto I
	}
	goto ka
jP:
	ss = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ss {
		goto dL
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = st
	if st != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dL:
	su = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < su {
		goto dM
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = sv
	if sv != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
dM:
	sw = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[221])))
	hT = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[265])))
	HP = *(*int32)(unsafe.Add(a, uint32(hT)+12))
	el = m.Env.X_PyDict_GetItem_KnownHash(m, HO, hT, HP)
	a = m.M
	if el == 0 {
		goto kj
	}
	sx = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < sx {
		an = el
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = sx + 1
	an = el
dN:
	HV = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[268])))
	HW = *(*int32)(unsafe.Add(a, uint32(an)+4))
	sD = *(*int32)(unsafe.Add(a, uint32(HW)+64))
	if sD == 0 {
		goto kk
	}
	fx = 0
	hU = 3042
	sE = m.G1
	HX = m.Env.Py_EnterRecursiveCall(m, sE+15237)
	a = m.M
	if HX == fx {
		goto kl
	}
	ap = sE + 1698
	aq = hU
	ar = fx
	as = an
	goto f
kj:
	sy = m.Env.PyErr_Occurred(m)
	a = m.M
	if sy == 0 {
		goto dO
	}
	HQ = m.G1
	HR = m.G11
	HS = *(*int32)(unsafe.Add(a, uint32(HR)))
	HT = m.Env.PyErr_GivenExceptionMatches(m, sy, HS)
	a = m.M
	if HT != 0 {
		goto km
	}
	sA = HQ + 1698
kn:
	sB = 0
	b2 = sB
	b3 = sA
	b4 = 3042
	b5 = sB
	goto k
dO:
	HU = m.G1
	sz = Fn7969(m, hT)
	a = m.M
	if sz != 0 {
		an = sz
		goto dN
	}
	sA = HU + 1698
	goto kn
km:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dO
dP:
	sJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < sJ {
		goto dQ
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = sK
	if sK != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dQ:
	H3 = m.G1
	cr = m.Env.PyList_New(m, int32(1))
	a = m.M
	if cr != 0 {
		goto ko
	}
	sL = 0
	p = b
	C = g
	D = c
	q = sL
	E = H3 + 1698
	F = f
	G = n
	H = 3042
	r = hV
	s = sL
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
kk:
	H2 = m.G1
	sH = 0
	sI = m.Env.PyObject_Call(m, an, sC, sH)
	a = m.M
	if sI != 0 {
		hV = sI
		goto dP
	}
	ap = H2 + 1698
	aq = 3042
	ar = sH
	as = an
	goto f
kl:
	sF = m.T0[sD].(func(*base.Module, int32, int32, int32) int32)(m, an, sC, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if sF != 0 {
		hV = sF
		goto dP
	}
	HY = m.G1
	HZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if HZ != 0 {
		ap = HY + 1698
		aq = hU
		ar = fx
		as = an
		goto f
	}
	sG = m.G1
	H0 = m.G12
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)))
	m.Env.PyErr_SetString(m, H1, sG+46857)
	a = m.M
	ap = sG + 1698
	aq = hU
	ar = fx
	as = an
	goto f
ko:
	H4 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(H4))) = hV
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fy = m.Env.PyNumber_Add(m, H6, cr)
	a = m.M
	if fy == 0 {
		ap = H5 + 1698
		aq = 3041
		ar = 0
		as = cr
		goto f
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	sM = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < sM {
		goto dR
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = sN
	if sN != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	sO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < sO {
		goto dS
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = sP
	if sP != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
dS:
	sQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < sQ {
		ab = fy
		goto J
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = sR
	if sR != 0 {
		ab = fy
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ab = fy
	goto J
ik:
	Ia = m.Env.PyObject_GetAttr(m, c, sS)
	a = m.M
	aG = Ia
	goto il
im:
	Ic = m.G31
	if aG == Ic {
		goto dT
	}
	Id = m.G30
	if aG == Id {
		goto dT
	}
	Ie = m.G5
	if aG != Ie {
		goto kp
	}
dT:
	If = m.G31
	sX = base.B2i32(aG == If)
kq:
	sY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < sY {
		goto dU
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = sZ
	if sZ != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
dU:
	if sX == 0 {
		goto kr
	}
	fA = g
dV:
	Iw = m.G1
	ta = m.Env.PyNumber_Add(m, ab, n)
	a = m.M
	if ta != 0 {
		goto ks
	}
	tb = fA
	tc = Iw + 1698
	td = 3046
kt:
	te = 0
	p = b
	C = tb
	D = c
	q = X
	E = tc
	F = f
	G = n
	H = td
	r = te
	s = te
	I = ab
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
kp:
	Ig = m.G1
	sV = 0
	sW = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	if sV <= sW {
		sX = sW
		goto kq
	}
	p = b
	C = g
	D = c
	q = 0
	E = Ig + 1698
	F = f
	G = n
	H = sU
	r = aG
	s = sV
	I = ab
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
ks:
	tf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < tf {
		goto dW
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = tg
	if tg != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
dW:
	ba = fA
	bb = f
	aW = ta
	bc = ab
	bd = S
	be = k
	bf = l
	bg = h
	bh = j
	bM = aj
	bN = af
	bO = bU
	bP = bV
	goto i
kr:
	s0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Ih = m.G36
	Ii = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[224])))
	if s0 != Ih {
		goto ku
	}
	hX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hX&1 == 0 {
		goto kv
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < s1 {
		em = cY
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = s1 + 1
	em = cY
dX:
	s6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s6 {
		goto dY
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s7
	if s7 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
dY:
	s8 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if s8 <= fz {
		goto dZ
	}
	if fz <= s8>>1 {
		goto dZ
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s9 {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s9 + 1
kw:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = fz + 1
	It = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(It+fz<<2))) = o
	fA = em
	goto dV
B:
	Is = m.G1
	if cZ != 0 {
		em = cZ
		goto dX
	}
	u = X
	v = Is + 1698
	w = 3044
	x = ab
	y = S
	z = k
	A = l
	B = h
	goto b
kx:
	s4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if s2 != 0 {
		goto ky
	}
	s5 = s4
kz:
	Ir = m.Env.PyLong_FromLong(m, s5+1)
	a = m.M
	cZ = Ir
	goto B
ku:
	Io = m.G35
	if s0 != Io {
		goto kA
	}
	LQ = *(*float64)(unsafe.Add(a, uint32(g)+8))
	Ip = m.Env.PyFloat_FromDouble(m, base.F64_add(LQ, float64(1)))
	a = m.M
	cZ = Ip
	goto B
kv:
	s2 = hX & 2
	s3 = int32(uint32(hX) >> 3)
	if s3 == 1 {
		goto kx
	}
	if s3 != 2 {
		goto kB
	}
	LL = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	LM = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	x7 = LL<<30 | LM
	if s2 != 0 {
		goto kC
	}
	x8 = x7
kD:
	Ij = m.Env.PyLong_FromLongLong(m, x8+1)
	a = m.M
	cZ = Ij
	goto B
kB:
	Ik = m.G36
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+48))
	Im = *(*int32)(unsafe.Add(a, uint32(Il)))
	In = m.T0[Im].(func(*base.Module, int32, int32) int32)(m, g, cY)
	a = m.M
	cZ = In
	goto B
kC:
	x8 = 0 - x7
	goto kD
kA:
	Iq = m.Env.PyNumber_InPlaceAdd(m, g, cY)
	a = m.M
	cZ = Iq
	goto B
ky:
	s5 = 0 - s4
	goto kz
dZ:
	Iu = m.G1
	Iv = m.Env.PyList_Append(m, ab, o)
	a = m.M
	if Iv != -1 {
		fA = em
		goto dV
	}
	tb = em
	tc = Iu + 1698
	td = 3045
	goto kt
ii:
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ti
	Iy = m.G1
	if ti != 0 {
		tj = Iy + 1698
		goto ij
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	Iz = m.G1
	p = b
	C = g
	D = c
	q = b0
	E = Iz + 1698
	F = f
	G = n
	H = b1
	r = by
	s = am
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
id:
	tr = 0
	hZ = m.Env.PyObject_Call(m, a8, tn, tr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hZ
	IJ = m.G1
	if hZ != 0 {
		ts = hZ
		goto ig
	}
	ap = IJ + 1698
	aq = 3030
	ar = a8
	as = tr
	goto f
aY:
	tq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tq
	II = m.G1
	b2 = tq
	b3 = II + 1698
	b4 = 3030
	b5 = a8
	goto k
ie:
	IE = m.Env.PyErr_Occurred(m)
	a = m.M
	if IE != 0 {
		goto aY
	}
	IF = m.G1
	IG = m.G12
	IH = *(*int32)(unsafe.Add(a, uint32(IG)))
	m.Env.PyErr_SetString(m, IH, IF+46857)
	a = m.M
	goto aY
ih:
	IL = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(IL))) = ts
	tw = 0
	h0 = m.Env.PyList_New(m, tw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h0
	IM = m.G1
	if h0 == 0 {
		ap = IM + 1698
		aq = 3031
		ar = bB
		as = tw
		goto f
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h1 {
		ty = h1
		goto kE
	}
	tx = h1 + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = tx
	ty = tx
kE:
	IN = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if 1 <= IN {
		goto kF
	}
	et = h0
	ic = ty
	eu = 0
kG:
	if 1073741823 < ic {
		goto d0
	}
	ub = ic + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ub
	if ub != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
d0:
	if eu == 0 {
		goto bg
	}
	uc = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < uc {
		goto bg
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ud
	if ud != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bg:
	Jc = m.G1
	c3 = m.Env.PyNumber_Add(m, bB, et)
	a = m.M
	if c3 != 0 {
		goto kH
	}
	ap = Jc + 1698
	aq = tv
	ar = bB
	as = 0
	goto f
t:
	JH = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if u4 <= 1073741823 {
		goto kI
	}
	il = JH + 1698
d1:
	p = b
	C = g
	D = c
	q = c5
	E = il
	F = f
	G = n
	H = 3031
	r = bB
	s = T
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
d2:
	c5 = 0
	goto t
kF:
	h2 = 0
	en = h2
	h3 = h2
	tz = h2
kJ:
	IO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(IO+h3)))
	tA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < tA {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = tA + 1
kK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	if en == 0 {
		goto bh
	}
	tB = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < tB {
		goto bh
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = tC
	if tC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
bh:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h4
	tD = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[221])))
	h5 = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[265])))
	IQ = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	eo = m.Env.X_PyDict_GetItem_KnownHash(m, IP, h5, IQ)
	a = m.M
	if eo == h4 {
		goto kL
	}
	tE = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < tE {
		ao = eo
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = tE + 1
	ao = eo
d3:
	tH = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[221])))
	h6 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[269])))
	IV = *(*int32)(unsafe.Add(a, uint32(h6)+12))
	ep = m.Env.X_PyDict_GetItem_KnownHash(m, IU, h6, IV)
	a = m.M
	if ep == 0 {
		goto kM
	}
	tI = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < tI {
		bD = ep
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = tI + 1
	bD = ep
d4:
	IZ = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	I0 = m.G43
	if IZ == I0 {
		goto kN
	}
	eq = bD
	c0 = 0
	tP = -2147483647
	tQ = bj
kO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c0
	er = Fn7958(m, eq, tQ, tP)
	a = m.M
	if c0 == 0 {
		goto bi
	}
	tR = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < tR {
		goto bi
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = tS
	if tS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bi:
	tT = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < tT {
		goto d5
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = tU
	if tU != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
d5:
	if er == 0 {
		c5 = ao
		goto t
	}
	I1 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	I2 = m.G43
	if I1 == I2 {
		goto kP
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	tZ = I3
	es = ao
	t0 = -2147483646
	t1 = bj
kQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tZ
	I4 = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I5
	I6 = Fn7958(m, es, t1, t0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I6
	fC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fC == 0 {
		goto bj
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < t2 {
		goto bj
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = t3
	if t3 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	t4 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < t4 {
		goto d6
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = t5
	if t5 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
d6:
	t6 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < t6 {
		goto d7
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = t7
	if t7 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
d7:
	ia = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c1 == ia {
		c5 = ia
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I7 = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if I7 <= ib {
		goto kR
	}
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = ib + 1
	I8 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	*(*int32)(unsafe.Add(a, uint32(I8+ib<<2))) = c1
kS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ua = tz + 1
	Ja = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if ua < Ja {
		en = bC
		h3 = h3 + 4
		tz = ua
		goto kJ
	}
	Jb = *(*int32)(unsafe.Add(a, uint32(T)))
	et = c2
	ic = Jb
	eu = bC
	goto kG
kL:
	tF = m.Env.PyErr_Occurred(m)
	a = m.M
	if tF == 0 {
		goto kT
	}
	IR = m.G11
	IS = *(*int32)(unsafe.Add(a, uint32(IR)))
	IT = m.Env.PyErr_GivenExceptionMatches(m, tF, IS)
	a = m.M
	if IT == 0 {
		goto d2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kT:
	tG = Fn7969(m, h5)
	a = m.M
	if tG == 0 {
		goto d2
	}
	ao = tG
	goto d3
kM:
	tJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if tJ == 0 {
		goto kU
	}
	IW = m.G11
	IX = *(*int32)(unsafe.Add(a, uint32(IW)))
	IY = m.Env.PyErr_GivenExceptionMatches(m, tJ, IX)
	a = m.M
	if IY == 0 {
		c5 = ao
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kU:
	tK = Fn7969(m, h6)
	a = m.M
	if tK == 0 {
		c5 = ao
		goto t
	}
	bD = tK
	goto d4
kN:
	h7 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	tL = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < tL {
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = tL + 1
kV:
	tM = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < tM {
		goto kW
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = tM + 1
kW:
	tN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < tN {
		goto d8
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = tO
	if tO != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
d8:
	eq = h7
	c0 = h8
	tP = 2
	tQ = b + 48
	goto kO
kP:
	fB = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fB
	h9 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	tV = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < tV {
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = tV + 1
kX:
	tW = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < tW {
		goto kY
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = tW + 1
kY:
	tX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < tX {
		goto d9
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = tY
	if tY != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
d9:
	tZ = fB
	es = h9
	t0 = 3
	t1 = b + 48
	goto kQ
kR:
	I9 = m.Env.PyList_Append(m, c2, c1)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < t8 {
		goto ea
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = t9
	if t9 != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
ea:
	if I9 != 0 {
		c5 = ia
		goto t
	}
	goto kS
kH:
	ue = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ue {
		goto eb
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = uf
	if uf != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
eb:
	ug = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ug {
		goto ec
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = uh
	if uh != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
ec:
	ui = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[221])))
	id = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[265])))
	Je = *(*int32)(unsafe.Add(a, uint32(id)+12))
	ev = m.Env.X_PyDict_GetItem_KnownHash(m, Jd, id, Je)
	a = m.M
	if ev == 0 {
		goto kZ
	}
	uj = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < uj {
		goto k0
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = uj + 1
k0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ev
	cs = ev
k1:
	Jk = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[260])))
	Jl = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	un = *(*int32)(unsafe.Add(a, uint32(Jl)+64))
	if un == 0 {
		goto k2
	}
	fD = 0
	ig = 3033
	uo = m.G1
	Jm = m.Env.Py_EnterRecursiveCall(m, uo+15237)
	a = m.M
	if Jm == fD {
		goto k3
	}
	cv = uo + 1698
	cw = ig
	cx = fD
u:
	u0 = 0
	u1 = cv
	u2 = cw
	u3 = cx
k4:
	p = b
	C = g
	D = c
	q = u0
	E = u1
	F = f
	G = n
	H = u2
	r = u3
	s = c3
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
kZ:
	uk = m.Env.PyErr_Occurred(m)
	a = m.M
	if uk == 0 {
		goto ed
	}
	Jf = m.G11
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)))
	Jh = m.Env.PyErr_GivenExceptionMatches(m, uk, Jg)
	a = m.M
	if Jh != 0 {
		goto k5
	}
	ul = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ul
	Ji = m.G1
	cv = Ji + 1698
	cw = 3033
	cx = ul
	goto u
ed:
	ie = Fn7969(m, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ie
	Jj = m.G1
	if ie != 0 {
		cs = ie
		goto k1
	}
	cv = Jj + 1698
	cw = 3033
	cx = 0
	goto u
k5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ed
ee:
	ut = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ut {
		goto ef
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = uu
	if uu != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ef:
	ct = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	Js = m.G1
	if ct != 0 {
		goto k6
	}
	u0 = 0
	u1 = Js + 1698
	u2 = 3033
	u3 = ih
	goto k4
k2:
	Jr = m.G1
	ur = 0
	us = m.Env.PyObject_Call(m, cs, um, ur)
	a = m.M
	if us != 0 {
		ih = us
		goto ee
	}
	cv = Jr + 1698
	cw = 3033
	cx = ur
	goto u
k3:
	up = m.T0[un].(func(*base.Module, int32, int32, int32) int32)(m, cs, um, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if up != 0 {
		ih = up
		goto ee
	}
	Jn = m.G1
	Jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if Jo != 0 {
		cv = Jn + 1698
		cw = ig
		cx = fD
		goto u
	}
	uq = m.G1
	Jp = m.G12
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)))
	m.Env.PyErr_SetString(m, Jq, uq+46857)
	a = m.M
	cv = uq + 1698
	cw = ig
	cx = fD
	goto u
k6:
	Jt = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	*(*int32)(unsafe.Add(a, uint32(Jt))) = ih
	Ju = m.G1
	cu = m.Env.PyNumber_Add(m, c3, ct)
	a = m.M
	if cu == 0 {
		cv = Ju + 1698
		cw = 3032
		cx = 0
		goto u
	}
	uv = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < uv {
		goto eg
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = uw
	if uw != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
eg:
	ux = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ux {
		goto eh
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = uy
	if uy != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
eh:
	uz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < uz {
		goto ei
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = uA
	if uA != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ei:
	uB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uB
	uC = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[221])))
	ii = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[270])))
	Jw = *(*int32)(unsafe.Add(a, uint32(ii)+12))
	ew = m.Env.X_PyDict_GetItem_KnownHash(m, Jv, ii, Jw)
	a = m.M
	if ew == uB {
		goto k7
	}
	uD = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < uD {
		bE = ew
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = uD + 1
	bE = ew
ej:
	JC = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	JD = m.G43
	if JC == JD {
		goto k8
	}
	uL = -2147483644
	uM = 0
	uN = f3
	c4 = bE
k9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uM
	JE = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ex
	if ex == 0 {
		uW = c4
		goto la
	}
	uO = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < uO {
		uP = ex
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = uO + 1
	JF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	uP = JF
lb:
	fF = m.Env.PyObject_Vectorcall(m, c4, uN, uL, uP)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if fG == 0 {
		goto bk
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < uQ {
		goto bk
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = uR
	if uR != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ik = *(*int32)(unsafe.Add(a, uint32(b)+88))
	uS = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < uS {
		goto ek
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = uT
	if uT != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	uU = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < uU {
		goto el
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = uV
	if uV != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
el:
	if fF != 0 {
		goto lc
	}
	uW = 0
la:
	JG = m.G1
	uX = 0
	p = b
	C = g
	D = c
	q = uX
	E = JG + 1698
	F = f
	G = n
	H = 3034
	r = uX
	s = uW
	I = cu
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
k7:
	uE = m.Env.PyErr_Occurred(m)
	a = m.M
	if uE == 0 {
		goto em
	}
	Jx = m.G1
	Jy = m.G11
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)))
	JA = m.Env.PyErr_GivenExceptionMatches(m, uE, Jz)
	a = m.M
	if JA != 0 {
		goto ld
	}
	uG = Jx + 1698
le:
	at = uG
	au = 3034
	av = 0
	aw = cu
	ax = S
	ay = k
	az = l
	aA = h
	goto e
em:
	JB = m.G1
	uF = Fn7969(m, ii)
	a = m.M
	if uF != 0 {
		bE = uF
		goto ej
	}
	uG = JB + 1698
	goto le
ld:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto em
k8:
	fE = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fE
	ij = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	uH = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < uH {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = uH + 1
lf:
	uI = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < uI {
		goto lg
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = uI + 1
lg:
	uJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < uJ {
		goto en
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = uK
	if uK != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
en:
	uL = 5
	uM = fE
	uN = b + 48
	c4 = ij
	goto k9
lc:
	uY = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < uY {
		cB = cu
		cC = S
		cD = h
		cE = aj
		cF = af
		goto m
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = uZ
	if uZ != 0 {
		cB = cu
		cC = S
		cD = h
		cE = aj
		cF = af
		goto m
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	cB = cu
	cC = S
	cD = h
	cE = aj
	cF = af
	goto m
kI:
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = u5
	JI = m.G1
	if u5 != 0 {
		il = JI + 1698
		goto d1
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	JJ = m.G1
	il = JJ + 1698
	goto d1
ic:
	JO = m.G31
	if a9 == JO {
		goto eo
	}
	JP = m.G30
	if a9 == JP {
		goto eo
	}
	JQ = m.G5
	if a9 != JQ {
		goto lh
	}
eo:
	JR = m.G31
	vg = base.B2i32(a9 == JR)
li:
	vh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < vh {
		goto ep
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = vi
	if vi != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ep:
	fI = base.B2i32(vg == 0)
	goto cT
lh:
	JS = m.G1
	ve = 0
	vf = m.Env.PyObject_IsTrue(m, a9)
	a = m.M
	if ve <= vf {
		vg = vf
		goto li
	}
	p = b
	C = g
	D = c
	q = 0
	E = JS + 1698
	F = f
	G = n
	H = d2
	r = a9
	s = ve
	I = d
	J = Y
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
ib:
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = vl
	JW = m.G5
	if vl != 0 {
		ba = g
		bb = f
		aW = n
		bc = d
		bd = Y
		be = k
		bf = l
		bg = JW
		bh = j
		bM = fI
		bN = af
		bO = bU
		bP = bV
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	JX = m.G5
	cB = d
	cC = Y
	cD = JX
	cE = fI
	cF = af
	goto m
gG:
	vq = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < vq {
		goto eq
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = vr
	if vr != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	vs = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	JZ = m.G17
	if vs != JZ {
		im = m.G1
		J0 = *(*int32)(unsafe.Add(a, uint32(vs)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = im + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = J0
		J1 = m.G10
		J2 = *(*int32)(unsafe.Add(a, uint32(J1)))
		J3 = m.Env.PyErr_Format(m, J2, im+24481, b+16)
		a = m.M
		p = b
		C = g
		D = c
		q = vo
		E = im + 1698
		F = f
		G = n
		H = vp
		r = cA
		s = 0
		I = d
		J = e
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	}
	J4 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	vt = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < vt {
		goto er
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = vu
	if vu != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
er:
	cB = d
	cC = e
	cD = h
	cE = base.B2i32(J4 == 0)
	cF = af
	goto m
es:
	if vA != 0 {
		goto A
	}
	Kj = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[252])))
	Kk = m.G5
	if eA != Kk {
		goto lj
	}
	Kl = m.G5
	if f != Kl {
		goto T
	}
bl:
	Kx = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[271])))
	Ky = m.G5
	if eB != Ky {
		goto lk
	}
	Kz = m.G5
	if i != Kz {
		goto U
	}
	goto c
G:
	Kc = m.G1
	vw = 2982
	bF = m.Env.PyObject_RichCompare(m, f, ez, int32(2))
	a = m.M
	if bF != 0 {
		goto ll
	}
	u = W
	v = Kc + 1698
	w = vw
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
gF:
	in = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J8 = m.G35
	if in == J8 {
		goto G
	}
	J9 = m.G36
	if in != J9 {
		goto lm
	}
	if f == ez {
		goto A
	}
	goto G
lm:
	Ka = m.G17
	if in != Ka {
		goto G
	}
	if f == ez {
		goto A
	}
	Kb = m.Env.PyUnicode_Equal(m, f, ez)
	a = m.M
	vA = base.B2i32(Kb != 0)
	goto es
ll:
	Kd = m.G31
	if bF == Kd {
		goto et
	}
	Ke = m.G30
	if bF == Ke {
		goto et
	}
	Kf = m.G5
	if bF != Kf {
		goto ln
	}
et:
	Kg = m.G31
	io = base.B2i32(bF == Kg)
lo:
	vx = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < vx {
		goto eu
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = vy
	if vy != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
eu:
	Ki = m.G1
	vz = 0
	if vz <= io {
		vA = io
		goto es
	}
	at = Ki + 1698
	au = vw
	av = vz
	aw = d
	ax = e
	ay = V
	az = i
	aA = U
	goto e
ln:
	Kh = m.Env.PyObject_IsTrue(m, bF)
	a = m.M
	io = Kh
	goto lo
ev:
	if vF == 0 {
		goto c
	}
	goto bl
T:
	Kq = m.G1
	vB = 2983
	bG = m.Env.PyObject_RichCompare(m, f, eA, int32(2))
	a = m.M
	if bG != 0 {
		goto lp
	}
	u = W
	v = Kq + 1698
	w = vB
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
lj:
	ip = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Km = m.G35
	if ip == Km {
		goto T
	}
	Kn = m.G36
	if ip != Kn {
		goto lq
	}
	if f == eA {
		goto bl
	}
	goto T
lq:
	Ko = m.G17
	if ip != Ko {
		goto T
	}
	if f == eA {
		goto bl
	}
	Kp = m.Env.PyUnicode_Equal(m, f, eA)
	a = m.M
	vF = base.B2i32(Kp != 0)
	goto ev
lp:
	Kr = m.G31
	if bG == Kr {
		goto ew
	}
	Ks = m.G30
	if bG == Ks {
		goto ew
	}
	Kt = m.G5
	if bG != Kt {
		goto lr
	}
ew:
	Ku = m.G31
	iq = base.B2i32(bG == Ku)
ls:
	vC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < vC {
		goto ex
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = vD
	if vD != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ex:
	Kw = m.G1
	vE = 0
	if vE <= iq {
		vF = iq
		goto ev
	}
	at = Kw + 1698
	au = vB
	av = vE
	aw = d
	ax = e
	ay = V
	az = i
	aA = U
	goto e
lr:
	Kv = m.Env.PyObject_IsTrue(m, bG)
	a = m.M
	iq = Kv
	goto ls
ey:
	if vK != 0 {
		goto A
	}
	goto c
U:
	KE = m.G1
	vG = 2983
	bH = m.Env.PyObject_RichCompare(m, i, eB, int32(3))
	a = m.M
	if bH != 0 {
		goto lt
	}
	u = W
	v = KE + 1698
	w = vG
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
lk:
	ir = *(*int32)(unsafe.Add(a, uint32(i)+4))
	KA = m.G35
	if ir == KA {
		goto U
	}
	KB = m.G36
	if ir != KB {
		goto lu
	}
	if i == eB {
		goto c
	}
	goto U
lu:
	KC = m.G17
	if ir != KC {
		goto U
	}
	if i == eB {
		goto c
	}
	KD = m.Env.PyUnicode_Equal(m, i, eB)
	a = m.M
	vK = base.B2i32(KD == 0)
	goto ey
lt:
	KF = m.G31
	if bH == KF {
		goto ez
	}
	KG = m.G30
	if bH == KG {
		goto ez
	}
	KH = m.G5
	if bH != KH {
		goto lv
	}
ez:
	KI = m.G31
	is = base.B2i32(bH == KI)
lw:
	vH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < vH {
		goto eA
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = vI
	if vI != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
eA:
	KK = m.G1
	vJ = 0
	if vJ <= is {
		vK = is
		goto ey
	}
	at = KK + 1698
	au = vG
	av = vJ
	aw = d
	ax = e
	ay = V
	az = i
	aA = U
	goto e
lv:
	KJ = m.Env.PyObject_IsTrue(m, bH)
	a = m.M
	is = KJ
	goto lw
bm:
	wf = iB
	wg = iC
	wh = 2985
	goto gD
gx:
	vR = m.Env.PyErr_Occurred(m)
	a = m.M
	if vR == 0 {
		goto eB
	}
	KS = m.G11
	KT = *(*int32)(unsafe.Add(a, uint32(KS)))
	KU = m.Env.PyErr_GivenExceptionMatches(m, vR, KT)
	a = m.M
	if KU != 0 {
		goto lx
	}
	vS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vS
	KV = m.G1
	iB = vS
	iC = KV + 1698
	goto bm
eB:
	vT = Fn7969(m, it)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vT
	KW = m.G1
	if vT != 0 {
		goto gz
	}
	iB = W
	iC = KW + 1698
	goto bm
lx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eB
gA:
	K0 = m.Env.PyObject_GetAttr(m, c, vU)
	a = m.M
	db = K0
	goto gB
gC:
	K2 = m.G30
	K3 = m.G31
	if aj != 0 {
		goto ly
	}
	cG = K2
lz:
	vW = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < vW {
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = vW + 1
lA:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K4 = *(*int32)(unsafe.Add(a, uint32(iu)+4))
	K5 = m.G43
	if K4 == K5 {
		goto lB
	}
	fK = -2147483641
	b6 = 0
	fL = f3
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iz = Fn7958(m, K6, fL, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iz
	if b6 == 0 {
		goto bo
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < v1 {
		goto bo
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = v2
	if v2 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	v3 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < v3 {
		goto eC
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = v4
	if v4 != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
eC:
	v5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < v5 {
		goto eD
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = v6
	if v6 != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
eD:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	v7 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < v7 {
		goto eE
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = v8
	if v8 != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
eE:
	v9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v9
	K7 = m.G1
	if iz != 0 {
		goto lC
	}
	iB = v9
	iC = K7 + 1698
	goto bm
ly:
	cG = K3
	goto lz
lB:
	dc = *(*int32)(unsafe.Add(a, uint32(iu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dc
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+8))
	vX = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < vX {
		goto lD
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = vX + 1
lD:
	vY = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < vY {
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = vY + 1
lE:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iv
	ix = 8
	iy = b + 48
	vZ = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < vZ {
		fK = ix
		b6 = dc
		fL = iy
		goto bn
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = v0
	if v0 != 0 {
		fK = ix
		b6 = dc
		fL = iy
		goto bn
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
	fK = ix
	b6 = dc
	fL = iy
	goto bn
lC:
	wa = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < wa {
		goto eF
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = wb
	if wb != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	wc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < wc {
		goto lF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = wc + 1
lF:
	wd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < wd {
		goto eG
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = we
	if we != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
eG:
	ba = g
	bb = i
	aW = n
	bc = d
	bd = e
	be = V
	bf = i
	bg = iz
	bh = j
	bM = 1
	bN = 0
	bO = bq
	bP = br
	goto i
gv:
	wj = 0 - eC
	goto gw
b2:
	de = Fn8133(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = de
	Lu = m.G1
	Lv = m.G5
	iI = 2965
	if de != 0 {
		goto lG
	}
	aH = 0
	aI = Lu + 1698
	aJ = iI
	aK = aC
	aL = eE
	aM = Lv
	goto g
gq:
	ws = m.Env.PyErr_Occurred(m)
	a = m.M
	if ws == 0 {
		goto eH
	}
	La = m.G11
	Lb = *(*int32)(unsafe.Add(a, uint32(La)))
	Lc = m.Env.PyErr_GivenExceptionMatches(m, ws, Lb)
	a = m.M
	if Lc != 0 {
		goto lH
	}
	wt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wt
	Ld = m.G1
	Le = m.G5
	eF = wt
	eG = Ld + 1698
	eH = 2962
	eI = e
	eJ = Le
	goto y
eH:
	iE = Fn7969(m, iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iE
	Lf = m.G1
	Lg = m.G5
	if iE != 0 {
		b7 = iE
		goto gs
	}
	aH = 0
	aI = Lf + 1698
	aJ = 2962
	aK = aC
	aL = e
	aM = Lg
	goto g
lH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eH
gt:
	iF = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iF
	dd = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	wu = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < wu {
		goto lI
	}
	*(*int32)(unsafe.Add(a, uint32(iF))) = wu + 1
lI:
	wv = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < wv {
		goto lJ
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = wv + 1
lJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dd
	iG = 2
	iH = b + 48
	ww = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ww {
		cI = dd
		fM = iH
		fN = iG
		goto aE
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = wx
	if wx != 0 {
		cI = dd
		fM = iH
		fN = iG
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	cI = dd
	fM = iH
	fN = iG
	goto aE
gu:
	if e == 0 {
		goto bp
	}
	wD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < wD {
		goto bp
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = wE
	if wE != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Lm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Ln = m.G20
	if Lm != Ln {
		goto lK
	}
	wF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if wF <= fP {
		goto eI
	}
	if fP <= wF>>1 {
		goto eI
	}
	wG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < wG {
		goto lL
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = wG + 1
lL:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fP + 1
	Lo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(Lo+fP<<2))) = bK
V:
	eE = bK
	goto b2
lK:
	wI = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	wJ = 0
	fQ = m.Env.PyObject_VectorcallMethod(m, Ls, b+48, int32(-2147483646), wJ)
	a = m.M
	Lt = m.G5
	if fQ != 0 {
		goto lM
	}
	wY = wJ
	wZ = wI + 1698
	w0 = Lt
	goto bY
eI:
	Lp = m.G1
	wH = 0
	Lq = m.Env.PyList_Append(m, l1, bK)
	a = m.M
	Lr = m.G5
	if wH <= Lq {
		goto V
	}
	wY = wH
	wZ = Lp + 1698
	w0 = Lr
	goto bY
lM:
	wK = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < wK {
		goto V
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = wL
	if wL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
	goto V
lG:
	df = Fn8185(m, de, cm, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = df
	Lw = m.G1
	Lx = m.G5
	if df == 0 {
		aH = 0
		aI = Lw + 1698
		aJ = iI
		aK = aC
		aL = eE
		aM = Lx
		goto g
	}
	wM = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < wM {
		goto eJ
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = wN
	if wN != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
eJ:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iJ
	Ly = Fn8201(m, l1, -1, df, 1)
	a = m.M
	Lz = m.G1
	LA = m.G5
	if !(iJ <= Ly) {
		eF = iJ
		eG = Lz + 1698
		eH = iI
		eI = eE
		eJ = LA
		goto y
	}
	wO = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < wO {
		goto eK
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = wP
	if wP != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
eK:
	wQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wQ
	LB = m.G5
	wR = eE
	wS = cm
	wT = i
	wU = LB
	wV = wQ
	wW = bq
	wX = br
	goto bZ
e7:
	fS = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fS
	iL = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	xb = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < xb {
		goto lN
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = xb + 1
lN:
	xc = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < xc {
		goto lO
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = xc + 1
lO:
	xd = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < xd {
		goto eL
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = xe
	if xe != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
eL:
	xf = fS
	eL = iL
	xg = 5
	xh = b + 48
	goto e8
e9:
	xm = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < xm {
		goto eM
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = xn
	if xn != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
eM:
	xo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = xo
	ba = g
	bb = f
	aW = n
	bc = d
	bd = e
	be = t
	bf = Q
	bg = R
	bh = bk
	bM = xo
	bN = eP
	bO = dx
	bP = dy
	goto i
e6:
	xp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < xp {
		goto eN
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = xq
	if xq != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ba = b8
	bb = f
	aW = n
	bc = d
	bd = e
	be = t
	bf = Q
	bg = R
	bh = bk
	bM = aj
	bN = eP
	bO = dx
	bP = dy
	goto i
eZ:
	xu = m.G5
	*(*int32)(unsafe.Add(a, uint32(xu))) = xt + 1
	i1 = iP
	i2 = xu
	di = iQ
	dj = iR
	dk = iS
	dl = iT
	dm = iU
	dn = iV
	do = iW
	dp = iX
	dq = i0
	dr = iY
	ds = iZ
	goto bs
}
