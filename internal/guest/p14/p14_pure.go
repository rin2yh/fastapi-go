//go:build !arm64 && !amd64

package p14

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p13"
	"unsafe"
)

func Fn126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	g = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	i = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	j = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	k = *(*int32)(unsafe.Add(a, uint32(l2+40)))
	l = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d != 0 {
		b = Fn4698(m, n, 48)
		a = m.M
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b))) = 3
			*(*int32)(unsafe.Add(a, uint32(b+44))) = l
			*(*int32)(unsafe.Add(a, uint32(b+40))) = k
			*(*int32)(unsafe.Add(a, uint32(b+36))) = j
			*(*int32)(unsafe.Add(a, uint32(b+32))) = i
			*(*int32)(unsafe.Add(a, uint32(b+24))) = h
			*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
			*(*int32)(unsafe.Add(a, uint32(b+16))) = g
			*(*int32)(unsafe.Add(a, uint32(b+12))) = f
			*(*int32)(unsafe.Add(a, uint32(b+8))) = e
			*(*int32)(unsafe.Add(a, uint32(b+4))) = d
			c = b
		} else {
			c = 0
		}
	} else {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, p, 16906157)
		a = m.M
		c = o
	}
	return c
}
func Fn8642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gB, ww, b, j6, dQ, dR, wx, wy, j7, bH, j8, j9, ka, kb, gC, kc int32
	var wz, kd, wA, gD, wB, dS, dT, wC, wD, ke, bm, kf, kg, kh, ki, kj int32
	var gE, kk, wE, kl, wF, gF, km, wG, gG, wH, wI, kn, wJ, bI, wK, wL int32
	var ko, kp, kq, dU, kr, wM, c, E, dV, t, u, dW, dX, dY, s, bn int32
	var e, dZ, d0, F, ks, o, kt, wN, d1, d, wO, v, wP, gH, d2, ku int32
	var kv, d3, kw, kx, ky, wQ, gI, kz, bJ, wR, kA, kB, S, bK, kC, kD int32
	var kE, wS, wT, gJ, kF, gK, kG, gL, wU, gM, wV, wW, wX, kH, kI, wY int32
	var c0, wZ, w0, w1, kJ, d4, w2, w3, w4, w5, cj, kK, kL, w6, w7, w8 int32
	var w9, kM, xa, kN, w, xb, ck, d5, kO, gN, gO, xc, gP, kP, gQ, kQ int32
	var kR, xd, bo, d6, xe, p, kS, xf, xg, kT, xh, d7, ai, d8, kU, gR int32
	var kV, gS, kW, kX, kY, kZ, xi, d9, k0, k1, k2, k3, xj, k4, xk, xl int32
	var gT, xm, xn, bL, gU, k5, xo, k6, gV, xp, xq, xr, xs, xt, k7, xu int32
	var xv, k8, k9, ea, la, lb, lc, xw, xx, xy, ld, xz, xA, bM, le, lf int32
	var xB, xC, xD, xE, lg, G, eb, lh, xF, aj, li, xG, ec, xH, xI, xJ int32
	var ed, lj, gW, lk, ll, gX, lm, xK, R, xL, xM, ln, lo, ee, lp, n int32
	var lq, xN, gY, ef, xO, xP, xQ, xR, xS, lr, ls, c1, xT, xU, xV, lt int32
	var xW, xX, bN, lu, lv, xY, xZ, x0, x1, lw, H, eg, lx, x2, ak, ly int32
	var x3, eh, x4, x5, x6, ei, lz, gZ, lA, lB, g0, lC, x7, lD, ej, lE int32
	var g1, x8, c2, lF, lG, lH, g2, x9, ya, lI, yb, yc, lJ, yd, ye, yf int32
	var lK, yg, yh, bO, lL, lM, yi, yj, yk, yl, lN, I, ek, lO, ym, al int32
	var lP, yn, el, yo, yp, yq, em, lQ, g3, lR, lS, g4, lT, yr, lU, en int32
	var lV, g5, ys, c3, lW, lX, lY, g6, yt, yu, lZ, yv, yw, g7, yx, c4 int32
	var l3, l4, l5, g8, yy, yz, yA, g9, l6, l7, yB, cl, yC, yD, cm, yE int32
	var yF, l8, yG, yH, am, yI, eo, l9, ma, yJ, yK, yL, ha, yM, yN, ep int32
	var yO, yP, yQ, bP, yR, yS, cn, yT, yU, mb, yV, mc, yW, an, md, eq int32
	var me, mf, er, yX, yY, yZ, es, y0, y1, y2, y3, y4, y5, mg, J, y6 int32
	var y7, co, y8, y9, mh, et, mi, za, ao, mj, zb, eu, zc, zd, ze, ev int32
	var mk, hb, ml, mm, hc, mn, zf, ew, zg, zh, cp, zi, zj, mo, zk, zl int32
	var zm, zn, cq, zo, zp, cr, zq, zr, mp, zs, zt, ap, zu, ex, mq, mr int32
	var zv, ms, zw, zx, zy, mt, zz, zA, bQ, mu, mv, zB, zC, zD, zE, mw int32
	var K, ey, mx, zF, aq, my, zG, ez, zH, zI, zJ, eA, mz, hd, mA, mB int32
	var he, mC, zK, mD, eB, mE, hf, zL, c5, mF, mG, mH, hg, zM, zN, mI int32
	var zO, zP, hh, zQ, c6, mJ, mK, mL, hi, zR, zS, zT, hj, mM, mN, zU int32
	var zV, zW, zX, mO, zY, zZ, bR, mP, mQ, z0, z1, z2, z3, mR, L, eC int32
	var mS, z4, ar, mT, z5, eD, z6, z7, z8, eE, mU, hk, mV, mW, hl, mX int32
	var z9, mY, eF, mZ, hm, Aa, c7, m0, m1, m2, hn, Ab, Ac, m3, Ad, Ae int32
	var ho, Af, c8, m4, m5, m6, hp, Ag, Ah, Ai, hq, m7, m8, Aj, Ak, Al int32
	var Am, m9, An, Ao, bS, na, nb, Ap, Aq, Ar, As, nc, N, eG, nd, At int32
	var as, ne, Au, eH, Av, Aw, Ax, eI, nf, hr, ng, nh, hs, ni, Ay, nj int32
	var eJ, nk, ht, Az, c9, nl, nm, nn, hu, AA, AB, no, AC, AD, np, bT int32
	var AE, AF, cs, AG, AH, nq, AI, nr, AJ, at, ns, eK, nt, nu, eL, AK int32
	var AL, AM, eM, AN, AO, AP, AQ, nv, AR, AS, bU, nw, nx, AT, AU, AV int32
	var AW, ny, O, eN, nz, AX, au, nA, AY, eO, AZ, A0, A1, eP, nB, hv int32
	var nC, nD, hw, nE, A2, eQ, nF, nG, A3, A4, A5, A6, A7, A8, nH, A9 int32
	var Ba, bV, nI, nJ, Bb, Bc, Bd, Be, nK, P, eR, nL, Bf, av, nM, Bg int32
	var eS, Bh, Bi, Bj, eT, nN, hx, nO, nP, hy, nQ, Bk, nR, eU, nS, hz int32
	var Bl, da, nT, nU, nV, hA, Bm, Bn, nW, Bo, Bp, hB, Bq, db, nX, nY int32
	var nZ, hC, Br, Bs, Bt, hD, n0, n1, Bu, dc, aw, Bv, Bw, ct, Bx, By int32
	var n2, Bz, n3, BA, ax, n4, n5, eV, n6, BB, hE, BC, eW, BD, BE, BF int32
	var eX, n7, BG, BH, hF, n8, n9, BI, dd, ay, BJ, BK, cu, BL, BM, oa int32
	var BN, BO, az, BP, ob, eY, oc, BQ, hG, BR, od, BS, BT, hH, oe, of int32
	var BU, BV, BW, BX, BY, og, BZ, B0, bW, oh, oi, B1, B2, B3, B4, oj int32
	var de, aA, B5, ok, B6, aB, ol, om, eZ, on, B7, hI, B8, e0, B9, Ca int32
	var Cb, e1, oo, Cc, Cd, hJ, op, oq, Ce, Cf, df, aC, Cg, Ch, cv, Ci int32
	var Cj, or, Ck, os, Cl, aD, ot, ou, e2, ov, Cm, hK, Cn, e3, Co, Cp int32
	var Cq, e4, ow, Cr, Cs, hL, ox, oy, Ct, Cu, Cv, Cw, Cx, oz, Cy, Cz int32
	var bX, oA, oB, CA, CB, CC, CD, oC, dg, aE, CE, oD, CF, aF, oE, oF int32
	var e5, oG, CG, hM, CH, e6, CI, CJ, CK, e7, oH, CL, CM, hN, oI, oJ int32
	var CN, CO, CP, CQ, CR, oK, CS, CT, bY, oL, oM, CU, CV, CW, CX, oN int32
	var dh, aG, CY, oO, CZ, aH, oP, oQ, e8, oR, C0, hO, C1, e9, C2, C3 int32
	var C4, fa, oS, C5, C6, hP, oT, oU, C7, C8, C9, Da, Db, oV, Dc, Dd int32
	var bZ, oW, oX, De, Df, Dg, Dh, oY, di, aI, Di, oZ, Dj, aJ, o0, o1 int32
	var fb, o2, Dk, hQ, Dl, fc, Dm, Dn, Do, fd, o3, Dp, Dq, hR, o4, o5 int32
	var Dr, dj, aK, Ds, Dt, cw, Du, Dv, o6, Dw, o7, Dx, aL, o8, o9, fe int32
	var pa, Dy, hS, Dz, ff, DA, DB, DC, fg, pb, DD, DE, hT, pc, pd, DF int32
	var dk, aM, DG, DH, cx, DI, DJ, pe, DK, pf, DL, aN, pg, ph, fh, pi int32
	var DM, hU, DN, fi, DO, DP, DQ, fj, pj, DR, DS, hV, pk, pl, DT, DU int32
	var DV, DW, pm, DX, DY, b0, pn, po, DZ, D0, D1, D2, pp, dl, aO, D3 int32
	var pq, D4, aP, pr, ps, fk, pt, D5, hW, D6, fl, D7, D8, D9, fm, pu int32
	var Ea, Eb, hX, pv, pw, Ec, dm, aQ, Ed, Ee, cy, Ef, Eg, px, Eh, py int32
	var Ei, aR, pz, pA, fn, pB, Ej, hY, Ek, fo, El, Em, En, fp, pC, Eo int32
	var Ep, hZ, pD, pE, Eq, dn, aS, Er, Es, cz, Et, Eu, pF, Ev, pG, Ew int32
	var aT, pH, pI, fq, pJ, Ex, h0, Ey, fr, Ez, EA, EB, fs, pK, EC, ED int32
	var h1, pL, pM, EE, cA, EF, EG, cB, EH, EI, pN, EJ, EK, aU, EL, ft int32
	var pO, pP, h2, EM, do, pQ, pR, pS, h3, EN, EO, EP, h4, pT, pU, EQ int32
	var h5, ER, dp, pV, pW, pX, h6, ES, ET, EU, h7, pY, pZ, EV, b1, p0 int32
	var p1, p2, h8, h9, p3, ia, p4, p5, p6, p7, p8, ib, p9, ic, qa, qb int32
	var qc, qd, qe, qf, EW, EX, b2, EY, fu, qg, qh, qi, EZ, qj, id, qk int32
	var fv, ie, T, E0, E1, fw, ql, ig, E2, dq, qm, qn, qo, ih, E3, E4 int32
	var qp, E5, E6, ii, E7, dr, qq, qr, qs, ij, E8, E9, Fa, qt, ik, qu int32
	var Fb, qv, ds, il, Fc, im, fx, Fd, Fe, Ff, Fg, cC, fy, qw, cD, qx int32
	var qy, qz, qA, bp, fz, dt, in, qB, io, ip, iq, qC, qD, Fh, qE, ir int32
	var is, it, qF, qG, qH, iu, iv, qI, qJ, qK, qL, qM, iw, qN, ix, qO int32
	var qP, qQ, fA, qR, iy, Fi, du, qS, qT, qU, iz, Fj, Fk, qV, Fl, Fm int32
	var iA, Fn, dv, qW, qX, qY, iB, Fo, Fp, Fq, qZ, iC, q0, Fr, q1, q2 int32
	var cE, q3, bq, fB, dw, iD, q4, iE, iF, iG, q5, q6, Fs, q7, iH, iI int32
	var iJ, q8, q9, ra, iK, iL, rb, rc, rd, re, rf, iM, rg, iN, rh, ri int32
	var rj, Ft, Fu, Fv, rk, Fw, Fx, b3, rl, rm, Fy, Fz, FA, FB, rn, dx int32
	var iO, FC, b4, iP, FD, FE, FF, ro, rp, cF, FG, rq, rr, FH, rs, FI int32
	var rt, ru, FJ, rv, rw, rx, FK, dy, ry, rz, rA, fC, fD, fE, D, FL int32
	var FM, FN, FO, rB, FP, FQ, b5, rC, rD, FR, FS, FT, FU, iQ, FV, rE int32
	var FW, FX, FY, FZ, rF, fF, F0, F1, F2, F3, cG, rG, rH, F4, F5, F6 int32
	var F7, fG, rI, F8, rJ, x, F9, cH, fH, rK, Ga, Gb, rL, fI, Gc, Gd int32
	var Ge, Gf, cI, rM, rN, Gg, Gh, Gi, Gj, cJ, fJ, rO, Gk, iR, Gl, Gm int32
	var Gn, rP, Go, Gp, rQ, fK, Gq, Gr, Gs, Gt, cK, rR, rS, Gu, Gv, Gw int32
	var Gx, rT, Gy, rU, y, Gz, cL, fL, rV, rW, rX, rY, rZ, GA, r0, z int32
	var GB, r1, r2, dz, GC, GD, r3, GE, r4, iS, GF, GG, iT, GH, GI, r5 int32
	var fM, GJ, GK, GL, GM, cM, r6, r7, GN, GO, GP, GQ, r8, GR, r9, A int32
	var GS, cN, fN, sa, sb, sc, sd, se, sf, sg, GT, GU, GV, sh, GW, GX int32
	var b6, si, sj, GY, GZ, G1, G2, sk, Q, fO, sl, G3, aV, sm, G4, fP int32
	var G5, G6, G7, fQ, sn, iU, so, sp, iV, sq, G8, r, sr, iW, G9, Ha int32
	var b7, iX, ss, Hb, st, iY, su, Hc, Hd, He, Hf, Hg, sv, iZ, Hh, Hi int32
	var Hj, sw, Hk, i0, fR, Hl, Hm, Hn, cO, fS, sx, Ho, i1, i2, Hp, b8 int32
	var i3, Hq, Hr, Hs, sy, sz, cP, Ht, sA, sB, Hu, sC, Hv, sD, sE, Hw int32
	var sF, sG, sH, Hx, dA, sI, sJ, sK, fT, fU, cQ, Hy, Hz, sL, fV, HA int32
	var HB, HC, HD, cR, sM, sN, HE, HF, HG, HH, fW, sO, HI, sP, B, HJ int32
	var cS, fX, sQ, HK, U, i4, HL, sR, i5, i6, sS, sT, dB, HM, HN, cT int32
	var HO, fY, HP, HQ, HR, fZ, sU, sV, aW, f0, sW, HS, i7, HT, sX, HU int32
	var HV, i8, sY, sZ, HW, dC, aX, HX, HY, cU, HZ, H0, s0, H1, s1, H2 int32
	var aY, s2, s3, f1, s4, H3, i9, H4, f2, H5, H6, H7, f3, s5, H8, H9 int32
	var ja, s6, s7, Ia, s8, s9, Ib, jb, Ic, Id, Ie, ta, tb, If, dD, Ig int32
	var Ih, Ii, tc, f4, Ij, Ik, Il, Im, cV, td, te, In, Io, Ip, Iq, tf int32
	var Ir, tg, C, Is, cW, f5, th, ti, tj, f6, tk, tl, tm, tn, It, Iu int32
	var Iv, to, Iw, Ix, b9, tp, tq, Iy, Iz, IA, IB, tr, dE, aZ, IC, ts int32
	var ID, a0, tt, tu, f7, tv, IE, jc, IF, f8, IG, IH, II, f9, tw, IJ int32
	var IK, jd, tx, ty, IL, IM, ca, IN, IO, cX, IP, IQ, tz, IR, tA, IS int32
	var a1, tB, ga, tC, tD, gb, IT, IU, IV, gc, IW, IX, cY, IY, IZ, tE int32
	var I0, I1, I2, I3, tF, I4, I5, cb, tG, tH, I6, I7, I8, I9, tI, dF int32
	var a2, Ja, tJ, Jb, a3, tK, tL, gd, tM, Jc, je, Jd, ge, Je, Jf, Jg int32
	var gf, tN, Jh, Ji, jf, tO, tP, Jj, Jk, Jl, Jm, Jn, tQ, Jo, Jp, cc int32
	var tR, tS, Jq, Jr, Js, Jt, tT, dG, a4, Ju, tU, Jv, a5, tV, tW, gg int32
	var tX, Jw, jg, Jx, gh, Jy, Jz, JA, gi, tY, JB, JC, jh, tZ, t0, JD int32
	var JE, JF, JG, t1, JH, JI, cd, t2, t3, JJ, JK, JL, JM, t4, dH, a6 int32
	var JN, t5, JO, a7, t6, t7, gj, t8, JP, ji, JQ, gk, JR, JS, JT, gl int32
	var t9, JU, JV, jj, ua, ub, JW, JX, q, JY, JZ, J0, uc, J1, J2, ce int32
	var ud, ue, J3, J4, J5, J6, uf, dI, a8, J7, ug, J8, a9, uh, ui, gm int32
	var uj, J9, jk, Ka, gn, Kb, Kc, Kd, gp, uk, Ke, Kf, jl, ul, um, Kg int32
	var un, jm, jn, uo, jo, up, uq, ur, us, ut, jp, uu, jq, uv, uw, ux int32
	var uy, uz, uA, uB, gq, cZ, jr, Kh, Ki, cf, js, uC, Kj, uD, jt, Kk int32
	var Kl, Km, Kn, Ko, ju, gr, uE, jv, Kp, Kq, gs, V, Kr, jw, uF, uG int32
	var gt, Ks, Kt, jx, jy, jz, jA, gu, Ku, uH, jB, Kv, cg, jC, uI, jD int32
	var uJ, Kw, uK, jE, jF, Kx, Ky, Kz, KA, KB, uL, KC, uM, uN, KD, uO int32
	var uP, uQ, KE, gv, jG, jH, jI, gw, KF, uR, jJ, KG, ch, jK, uS, jL int32
	var uT, KH, uU, jM, jN, KI, KJ, KK, KL, KM, uV, KN, uW, uX, KO, uY int32
	var uZ, u0, u1, u2, jO, jP, u3, u4, u5, u6, u7, jQ, u8, u9, jR, va int32
	var vb, jS, vc, KP, KQ, KR, vd, ve, vf, jT, jU, vg, vh, vi, KS, vj int32
	var vk, vl, dJ, KT, jV, vm, vn, jW, vo, vp, vq, vr, KU, vs, KV, KW int32
	var vt, vu, ci, vv, vw, jX, vx, KX, KY, KZ, vy, vz, vA, jY, jZ, vB int32
	var vC, vD, K0, vE, vF, vG, dK, K1, j0, vH, vI, j1, vJ, vK, vL, vM int32
	var K2, vN, vO, j2, K3, br int32
	var dL, vP, vQ, ba, vR, vS, dM, f, g, h, i, j, k, l, bb, bs int64
	var bc, gx, bd, bt, be, bu, W, gy, bv, gz, bf, bw, bg, bx, X, by int64
	var bh, bz, bi, bA, Y, bB, bj, bC, bk, bD, Z, bE, dN, dO, aa, ab int64
	var ac, ad, ae, af, ag, bF, ah, bl, bG, vT, vU, j3, vV, dP, K4, K5 int64
	var K6, K7, K8, K9, La, Lb, Lc, Ld, Le, Lf, vW, gA, vX, vY, Lg, vZ int64
	var Lh, v0, v1, Li, Lj, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls, Lt, Lu int64
	var Lv, Lw, Lx, Ly, Lz, LA, LB, LC, LD, LE, LF, LG, LH, LI, LJ, LK int64
	var LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU, LV, LW, LX, LY, LZ, L0 int64
	var L3, L4, L5, L9, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, Mk, Ml int64
	var Mm, Mn, Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv, Mw, Mx, My, Mz, MA, MB int64
	var MC, MD, ME, MF, MG, MH, MI, MJ, MK, ML, MM, MN, MO, MP, MQ, MR int64
	var MS, MT, MU, MV, MW, MX, MY, MZ, M0, M1, M2, M3, M4, M5, M6, M7 int64
	var M8, M9, Na, Nb, Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn int64
	var No, Np, Nq, Nr, Ns, Nt, Nu, Nv, Nw, Nx, Ny, Nz, NA, NB, NC, ND int64
	var NE, NF, NG, NH, NI, NJ, NK, NL, NM, NN, NO, NP, NQ, NR, NS, NT int64
	var NU, v2, NV, NW, NX, NY, NZ, N0, N1, N2, N3, N4, N5, N6, v3, N7 int64
	var N8, N9, Oa, Ob, Oc, Od, Oe, Of, Og, Oh, Oi, v4, Oj, Ok, Ol, Om int64
	var On, Oo, Op, Oq, Or, Os, Ot, v5, Ou, Ov, Ow, Ox, Oy, Oz, OA, OB int64
	var OC, OD, OE, OF, v6, OG, OH, OI, OJ, OK, OL, OM, ON, OO, OP, v7 int64
	var OQ, OR, OS, OT, OU, OV, OW, OX, OY, OZ, v8, O0, O1, O2, O3, O4 int64
	var O5, O6, O7, O8, O9, v9, Pa, Pb, Pc, Pd, Pe, Pf, Pg, Ph, Pi, Pj int64
	var wa, Pk, Pl, Pm, Pn, Po, Pp, Pq, Pr, Ps, Pt, Pu, wb, Pv, Pw, Px int64
	var Py, Pz, PA, PB, PC, PD, PE, wc, PF, PG, PH, PI, PJ, PK, PL, PM int64
	var PN, PO, wd, PP, PQ, PR, PS, PT, PU, PV, PW, PX, PY, PZ, P0, P1 int64
	var P2, P3, P4, P5, P6, P7, P8, P9, Qa, Qb, Qc, Qd, Qe, Qf, Qg, Qh int64
	var Qi, Qj, Qk, Ql, Qm, Qn, Qo, Qp, Qq, Qr, we, Qs, Qt, Qu, Qv, Qw int64
	var Qx, Qy, Qz, QA, QB, QC, QD, QE, QF, QG, QH, QI, QJ, QK, QL, QM int64
	var QN, QO, QP, QQ, QR, QS, QT, QU, QV, QW, QX, j4, QY, QZ, Q0, Q1 int64
	var Q2, Q3, Q4, Q5, Q6, Q7, Q8, Q9, Ra, Rb, Rc, Rd, Re, j5, Rf, Rg int64
	var Rh, Ri, Rj, Rk, Rl, Rm, Rn, Ro, Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw int64
	var Rx, Ry, Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ, RK, RL, RM int64
	var RN, RO, RP, RQ, RR, wf, RS, RT, RU, RV, RW, wg, wh, wi, wj, RX int64
	var RY, RZ, R0, R1, R2, R3, R4, wk, wl, wm, wn, R5, R6, R7, R8, wo int64
	var R9, Sa, Sb, Sc, Sd, Se, Sf, Sg, Sh, Si, wp, Sj, Sk, Sl, Sm, Sn int64
	var So, Sp, Sq, Sr, Ss, St, Su, Sv, Sw, Sx, Sy, Sz, SA, SB, SC, SD int64
	var SE, SF, SG, SH, SI, SJ, SK, SL, SM, SN, wq, SO, SP, SQ, SR, SS int64
	var ST, SU, SV, SW, SX, SY, SZ, S0, S1, S2, S3, S4, S5, S6, S7, S8 int64
	var S9, Ta, Tb, Tc, Td, wr, Te, Tf, Tg, Th, Ti, Tj, Tk, Tl, Tm, Tn int64
	var ws, To, Tp, Tq, Tr, Ts, Tt, Tu, Tv, Tw, Tx, Ty, wt, Tz, TA, TB int64
	var TC, TD, TE, TF, TG, TH, TI, wu, TJ, TK, TL, TM, TN, TO, TP, TQ int64
	var TR, TS, TT, TU, TV, TW, TX, TY, TZ, T1, T2, T3, T4, wv int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wZ, xg, xw, xT, yd, yC, yR, y6, zg, zo, zw, zV, Ak, AE, AO, A6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bv, BJ, BW, Cg, Cv, CP, C9, Ds, DG, DU, Ed, Er, EF, EY, Ft, FJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = FL, FM, GT, Hw, HX, Ig, It, IN, IW, I1, Jl, JE, JY, Kr
	gB = 0
	ww = m.G0
	b = ww - 496
	m.G0 = b
	j6 = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[2])))
	if dR == j6 {
		goto b4
	}
	wx = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[2]))) = wx
	wy = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[3]))) = wy + -1
	Fn2197(m, dR)
	a = m.M
	bH = dR
b5:
	*(*int32)(unsafe.Add(a, uint32(bH+12))) = 0
	j8 = *(*int32)(unsafe.Add(a, _consts[1]))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8+3836)))
	ka = j9 + 4
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	gC = bH + -8
	*(*int32)(unsafe.Add(a, uint32(kb))) = gC
	kc = bH + -4
	wz = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = kb | wz&3
	*(*int32)(unsafe.Add(a, uint32(bH+16))) = gB
	*(*int32)(unsafe.Add(a, uint32(bH+8))) = gB
	kd = j8 + 3824
	wA = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = wA + 1
	*(*int32)(unsafe.Add(a, uint32(gC))) = j9
	*(*int32)(unsafe.Add(a, uint32(ka))) = gC
	gD = bH
b6:
	if gD == 0 {
		goto b7
	}
	wB = 0
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[4])))
	if dT == wB {
		goto b8
	}
	wC = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[4]))) = wC
	wD = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[5]))) = wD + -1
	Fn2197(m, dT)
	a = m.M
	bm = dT
b9:
	kf = 0
	kg = *(*int32)(unsafe.Add(a, _consts[1]))
	kh = *(*int32)(unsafe.Add(a, uint32(kg+3836)))
	ki = kh + 4
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	gE = bm + -8
	*(*int32)(unsafe.Add(a, uint32(kj))) = gE
	kk = bm + -4
	wE = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = kj | wE&3
	*(*int32)(unsafe.Add(a, uint32(bm+28))) = kf
	*(*int32)(unsafe.Add(a, uint32(bm+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(bm+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(bm+8))) = kf
	kl = kg + 3824
	wF = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = wF + 1
	*(*int32)(unsafe.Add(a, uint32(gE))) = kh
	*(*int32)(unsafe.Add(a, uint32(ki))) = gE
	gF = bm
ca:
	if gF == 0 {
		goto cb
	}
	km = *(*int32)(unsafe.Add(a, _consts[6]))
	if km != 0 {
		gG = km
		goto cc
	}
	wG = Fn8643(m)
	a = m.M
	gG = wG
cc:
	wH = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	wI = *(*int32)(unsafe.Add(a, uint32(gG)))
	kn = *(*int32)(unsafe.Add(a, _consts[7]))
	if kn != 0 {
		bI = kn
		goto cd
	}
	wJ = Fn8644(m)
	a = m.M
	bI = wJ
cd:
	wK = *(*int32)(unsafe.Add(a, uint32(wH)+12))
	wL = m.T0[wK].(func(*base.Module, int32) int32)(m, wI)
	a = m.M
	dL = *(*int64)(unsafe.Add(a, uint32(bI+8)))
	vP = *(*int64)(unsafe.Add(a, uint32(bI)+56))
	vQ = *(*int64)(unsafe.Add(a, uint32(bI)+32))
	ba = *(*int64)(unsafe.Add(a, uint32(bI)))
	vR = *(*int64)(unsafe.Add(a, uint32(bI)+48))
	vS = *(*int64)(unsafe.Add(a, uint32(bI)+40))
	ko = Fn12723(m, 4616)
	a = m.M
	if ko == 0 {
		goto ce
	}
	kp = ko + 4096
	base.MemoryFill(m, kp, int32(255), int32(520))
	kq = Fn12723(m, 2048)
	a = m.M
	if kq == 0 {
		goto cf
	}
	dU = Fn12723(m, 768)
	a = m.M
	if dU == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 64
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 256
	dM = dL ^ base.I64_extend_i32_u(wL)
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	bb = -6364136223846793006
	bs = (dM<<(uint(f)%64) | dM&g<<(uint(h)%64) | (dM&i<<(uint(j)%64) | dM&k<<(uint(l)%64)) | (int64(uint64(dL)>>(uint(l)%64))&k | int64(uint64(dL)>>(uint(j)%64))&i | (int64(uint64(dL)>>(uint(h)%64))&g | int64(uint64(dL)>>(uint(f)%64))))) * bb
	bc = 3278503208170049880
	gx = bs<<(uint(f)%64) | bs&g<<(uint(h)%64) | (bs&i<<(uint(j)%64) | bs&k<<(uint(l)%64)) | (int64(uint64(bs)>>(uint(l)%64))&k | int64(uint64(bs)>>(uint(j)%64))&i | (int64(uint64(bs)>>(uint(h)%64))&g | int64(uint64(bs)>>(uint(f)%64)))) ^ dM*bc
	bd = gx ^ vP
	bt = (bd<<(uint(f)%64) | bd&g<<(uint(h)%64) | (bd&i<<(uint(j)%64) | bd&k<<(uint(l)%64)) | (int64(uint64(bd)>>(uint(l)%64))&k | int64(uint64(bd)>>(uint(j)%64))&i | (int64(uint64(bd)>>(uint(h)%64))&g | int64(uint64(bd)>>(uint(f)%64))))) * bb
	be = bd*bc ^ (bt<<(uint(f)%64) | bt&g<<(uint(h)%64) | (bt&i<<(uint(j)%64) | bt&k<<(uint(l)%64)) | (int64(uint64(bt)>>(uint(l)%64))&k | int64(uint64(bt)>>(uint(j)%64))&i | (int64(uint64(bt)>>(uint(h)%64))&g | int64(uint64(bt)>>(uint(f)%64))))) ^ vQ
	bu = (be<<(uint(f)%64) | be&g<<(uint(h)%64) | (be&i<<(uint(j)%64) | be&k<<(uint(l)%64)) | (int64(uint64(be)>>(uint(l)%64))&k | int64(uint64(be)>>(uint(j)%64))&i | (int64(uint64(be)>>(uint(h)%64))&g | int64(uint64(be)>>(uint(f)%64))))) * bb
	W = bu<<(uint(f)%64) | bu&g<<(uint(h)%64) | (bu&i<<(uint(j)%64) | bu&k<<(uint(l)%64)) | (int64(uint64(bu)>>(uint(l)%64))&k | int64(uint64(bu)>>(uint(j)%64))&i | (int64(uint64(bu)>>(uint(h)%64))&g | int64(uint64(bu)>>(uint(f)%64)))) ^ be*bc
	gy = ba ^ -1
	bv = (W<<(uint(f)%64) | W&g<<(uint(h)%64) | (W&i<<(uint(j)%64) | W&k<<(uint(l)%64)) | (int64(uint64(W)>>(uint(l)%64))&k | int64(uint64(W)>>(uint(j)%64))&i | (int64(uint64(W)>>(uint(h)%64))&g | int64(uint64(W)>>(uint(f)%64))))) * gy
	gz = ba<<(uint(f)%64) | ba&g<<(uint(h)%64) | (ba&i<<(uint(j)%64) | ba&k<<(uint(l)%64)) | (int64(uint64(ba)>>(uint(l)%64))&k | int64(uint64(ba)>>(uint(j)%64))&i | (int64(uint64(ba)>>(uint(h)%64))&g | int64(uint64(ba)>>(uint(f)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(bv<<(uint(f)%64)|bv&g<<(uint(h)%64)|(bv&i<<(uint(j)%64)|bv&k<<(uint(l)%64))|(int64(uint64(bv)>>(uint(l)%64))&k|int64(uint64(bv)>>(uint(j)%64))&i|(int64(uint64(bv)>>(uint(h)%64))&g|int64(uint64(bv)>>(uint(f)%64))))^W*gz, W)
	bf = gx ^ vR
	bw = (bf<<(uint(f)%64) | bf&g<<(uint(h)%64) | (bf&i<<(uint(j)%64) | bf&k<<(uint(l)%64)) | (int64(uint64(bf)>>(uint(l)%64))&k | int64(uint64(bf)>>(uint(j)%64))&i | (int64(uint64(bf)>>(uint(h)%64))&g | int64(uint64(bf)>>(uint(f)%64))))) * bb
	bg = bf*bc ^ (bw<<(uint(f)%64) | bw&g<<(uint(h)%64) | (bw&i<<(uint(j)%64) | bw&k<<(uint(l)%64)) | (int64(uint64(bw)>>(uint(l)%64))&k | int64(uint64(bw)>>(uint(j)%64))&i | (int64(uint64(bw)>>(uint(h)%64))&g | int64(uint64(bw)>>(uint(f)%64))))) ^ vS
	bx = (bg<<(uint(f)%64) | bg&g<<(uint(h)%64) | (bg&i<<(uint(j)%64) | bg&k<<(uint(l)%64)) | (int64(uint64(bg)>>(uint(l)%64))&k | int64(uint64(bg)>>(uint(j)%64))&i | (int64(uint64(bg)>>(uint(h)%64))&g | int64(uint64(bg)>>(uint(f)%64))))) * bb
	X = bx<<(uint(f)%64) | bx&g<<(uint(h)%64) | (bx&i<<(uint(j)%64) | bx&k<<(uint(l)%64)) | (int64(uint64(bx)>>(uint(l)%64))&k | int64(uint64(bx)>>(uint(j)%64))&i | (int64(uint64(bx)>>(uint(h)%64))&g | int64(uint64(bx)>>(uint(f)%64)))) ^ bg*bc
	by = (X<<(uint(f)%64) | X&g<<(uint(h)%64) | (X&i<<(uint(j)%64) | X&k<<(uint(l)%64)) | (int64(uint64(X)>>(uint(l)%64))&k | int64(uint64(X)>>(uint(j)%64))&i | (int64(uint64(X)>>(uint(h)%64))&g | int64(uint64(X)>>(uint(f)%64))))) * gy
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(by<<(uint(f)%64)|by&g<<(uint(h)%64)|(by&i<<(uint(j)%64)|by&k<<(uint(l)%64))|(int64(uint64(by)>>(uint(l)%64))&k|int64(uint64(by)>>(uint(j)%64))&i|(int64(uint64(by)>>(uint(h)%64))&g|int64(uint64(by)>>(uint(f)%64))))^X*gz, X)
	bh = gx ^ vS
	bz = (bh<<(uint(f)%64) | bh&g<<(uint(h)%64) | (bh&i<<(uint(j)%64) | bh&k<<(uint(l)%64)) | (int64(uint64(bh)>>(uint(l)%64))&k | int64(uint64(bh)>>(uint(j)%64))&i | (int64(uint64(bh)>>(uint(h)%64))&g | int64(uint64(bh)>>(uint(f)%64))))) * bb
	bi = bh*bc ^ (bz<<(uint(f)%64) | bz&g<<(uint(h)%64) | (bz&i<<(uint(j)%64) | bz&k<<(uint(l)%64)) | (int64(uint64(bz)>>(uint(l)%64))&k | int64(uint64(bz)>>(uint(j)%64))&i | (int64(uint64(bz)>>(uint(h)%64))&g | int64(uint64(bz)>>(uint(f)%64))))) ^ vP
	bA = (bi<<(uint(f)%64) | bi&g<<(uint(h)%64) | (bi&i<<(uint(j)%64) | bi&k<<(uint(l)%64)) | (int64(uint64(bi)>>(uint(l)%64))&k | int64(uint64(bi)>>(uint(j)%64))&i | (int64(uint64(bi)>>(uint(h)%64))&g | int64(uint64(bi)>>(uint(f)%64))))) * bb
	Y = bA<<(uint(f)%64) | bA&g<<(uint(h)%64) | (bA&i<<(uint(j)%64) | bA&k<<(uint(l)%64)) | (int64(uint64(bA)>>(uint(l)%64))&k | int64(uint64(bA)>>(uint(j)%64))&i | (int64(uint64(bA)>>(uint(h)%64))&g | int64(uint64(bA)>>(uint(f)%64)))) ^ bi*bc
	bB = (Y<<(uint(f)%64) | Y&g<<(uint(h)%64) | (Y&i<<(uint(j)%64) | Y&k<<(uint(l)%64)) | (int64(uint64(Y)>>(uint(l)%64))&k | int64(uint64(Y)>>(uint(j)%64))&i | (int64(uint64(Y)>>(uint(h)%64))&g | int64(uint64(Y)>>(uint(f)%64))))) * gy
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(bB<<(uint(f)%64)|bB&g<<(uint(h)%64)|(bB&i<<(uint(j)%64)|bB&k<<(uint(l)%64))|(int64(uint64(bB)>>(uint(l)%64))&k|int64(uint64(bB)>>(uint(j)%64))&i|(int64(uint64(bB)>>(uint(h)%64))&g|int64(uint64(bB)>>(uint(f)%64))))^Y*gz, Y)
	bj = gx ^ vQ
	bC = (bj<<(uint(f)%64) | bj&g<<(uint(h)%64) | (bj&i<<(uint(j)%64) | bj&k<<(uint(l)%64)) | (int64(uint64(bj)>>(uint(l)%64))&k | int64(uint64(bj)>>(uint(j)%64))&i | (int64(uint64(bj)>>(uint(h)%64))&g | int64(uint64(bj)>>(uint(f)%64))))) * bb
	bk = bj*bc ^ (bC<<(uint(f)%64) | bC&g<<(uint(h)%64) | (bC&i<<(uint(j)%64) | bC&k<<(uint(l)%64)) | (int64(uint64(bC)>>(uint(l)%64))&k | int64(uint64(bC)>>(uint(j)%64))&i | (int64(uint64(bC)>>(uint(h)%64))&g | int64(uint64(bC)>>(uint(f)%64))))) ^ vR
	bD = (bk<<(uint(f)%64) | bk&g<<(uint(h)%64) | (bk&i<<(uint(j)%64) | bk&k<<(uint(l)%64)) | (int64(uint64(bk)>>(uint(l)%64))&k | int64(uint64(bk)>>(uint(j)%64))&i | (int64(uint64(bk)>>(uint(h)%64))&g | int64(uint64(bk)>>(uint(f)%64))))) * bb
	Z = bD<<(uint(f)%64) | bD&g<<(uint(h)%64) | (bD&i<<(uint(j)%64) | bD&k<<(uint(l)%64)) | (int64(uint64(bD)>>(uint(l)%64))&k | int64(uint64(bD)>>(uint(j)%64))&i | (int64(uint64(bD)>>(uint(h)%64))&g | int64(uint64(bD)>>(uint(f)%64)))) ^ bk*bc
	bE = (Z<<(uint(f)%64) | Z&g<<(uint(h)%64) | (Z&i<<(uint(j)%64) | Z&k<<(uint(l)%64)) | (int64(uint64(Z)>>(uint(l)%64))&k | int64(uint64(Z)>>(uint(j)%64))&i | (int64(uint64(Z)>>(uint(h)%64))&g | int64(uint64(Z)>>(uint(f)%64))))) * gy
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(bE<<(uint(f)%64)|bE&g<<(uint(h)%64)|(bE&i<<(uint(j)%64)|bE&k<<(uint(l)%64))|(int64(uint64(bE)>>(uint(l)%64))&k|int64(uint64(bE)>>(uint(j)%64))&i|(int64(uint64(bE)>>(uint(h)%64))&g|int64(uint64(bE)>>(uint(f)%64))))^Z*gz, Z)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 1924145349119
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kp
	kr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kr {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = kr + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = l1
	wM = 0
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(wM)
	c = b + 376
	E = b + 456
	dV = b + 336
	t = b + 334
	u = b + 454
	dW = b + 148
	dX = b + 380
	dY = b + 192
	s = b + 188
	bn = b + 220
	e = b + 144
	dZ = b + 68
	d0 = b + 80
	F = b + 92
	ks = 1
	o = gB
ci:
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kt
	wN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d1 = wN + kt*12
	d = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if wO&1 == 0 {
		goto cj
	}
	v = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+1)))
	if wP&1 != 0 {
		goto ck
	}
h:
	vs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(vs) <= uint32(d) {
		goto cl
	}
	KV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	KW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(KV+d<<3)+4)) = KW
	vt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < vt {
		ci = o
		goto e
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = vu
	if vu != 0 {
		ci = o
		goto e
	}
	Fn2144(m, v)
	a = m.M
	ci = o
e:
	vv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if vv != 0 {
		ks = vv
		o = ci
		goto ci
	}
	vw = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = vw
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(T4, int64(32))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if jX == vw {
		goto cm
	}
	vx = jX << 3
	if vx+jX != -17 {
		KX = *(*int32)(unsafe.Add(a, uint32(b)+8))
		Fn12726(m, KX-vx+-8)
		a = m.M
	}
cm:
	KY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if KY != 0 {
		KZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
		Fn12726(m, KZ)
		a = m.M
	}
	vy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	vz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if vz == 0 {
		goto cn
	}
	vA = vz
	jY = vy
co:
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	vB = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < vB {
		goto K
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = vC
	if vC != 0 {
		goto K
	}
	Fn2144(m, jZ)
	a = m.M
K:
	vD = vA + -1
	if vD != 0 {
		vA = vD
		jY = jY + 4
		goto co
	}
cn:
	K0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K0 != 0 {
		Fn12726(m, vy)
		a = m.M
	}
	vE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	vF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if vF == 0 {
		goto cp
	}
	vG = vF
	dK = vE
cq:
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if K1 != 0 {
		goto cr
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(dK+4)))
	vH = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < vH {
		goto l
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = vI
	if vI == 0 {
		vL = j0
		goto L
	}
l:
	vM = vG + -1
	if vM != 0 {
		vG = vM
		dK = dK + 12
		goto cq
	}
cp:
	K2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K2 == 0 {
		j2 = b
		goto M
	}
	vN = b
	vO = vE
cs:
	Fn12726(m, vO)
	a = m.M
	j2 = vN
M:
	m.G0 = j2 + 496
	return
b7:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	gD = j6
	goto b6
b4:
	j7 = Fn4220(m, 20187664)
	a = m.M
	if j7 == 0 {
		goto ct
	}
	bH = j7
	goto b5
cb:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	ke = Fn4220(m, 20190240)
	a = m.M
	if ke != 0 {
		bm = ke
		goto b9
	}
	Fn1777(m, 20193444)
	a = m.M
	gF = 0
	goto ca
ce:
	Fn11121(m, 4616, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	Fn8571(m, 4, 2048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	Fn8571(m, 4, 768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	K3 = m.G0
	br = K3 - 32
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = vs
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = d
	wv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(br)+24)) = wv | base.I64_extend_i32_u(br+8)
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = wv | base.I64_extend_i32_u(br+12)
	Fn8594(m, 16778292, br+16, 19582572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	TZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = TZ
	T1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = T1
	T2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T2
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u8 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < u8 {
		goto N
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = u9
	if u9 != 0 {
		goto N
	}
	Fn2144(m, jQ)
	a = m.M
N:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	va = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < va {
		goto O
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = vb
	if vb != 0 {
		goto O
	}
	Fn2144(m, jR)
	a = m.M
O:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if jS == 0 {
		goto cu
	}
	vc = jS << 3
	if vc+jS != -17 {
		KP = *(*int32)(unsafe.Add(a, uint32(b)+8))
		Fn12726(m, KP-vc+-8)
		a = m.M
	}
cu:
	KQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if KQ != 0 {
		KR = *(*int32)(unsafe.Add(a, uint32(b)+72))
		Fn12726(m, KR)
		a = m.M
	}
	vd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ve = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ve == 0 {
		goto cv
	}
	vf = ve
	jT = vd
cw:
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	vg = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < vg {
		goto P
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = vh
	if vh != 0 {
		goto P
	}
	Fn2144(m, jU)
	a = m.M
P:
	vi = vf + -1
	if vi != 0 {
		vf = vi
		jT = jT + 4
		goto cw
	}
cv:
	KS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if KS != 0 {
		Fn12726(m, vd)
		a = m.M
	}
	vj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	vk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if vk == 0 {
		goto cx
	}
	vl = vk
	dJ = vj
cy:
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if KT != 0 {
		goto cz
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dJ+4)))
	vm = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < vm {
		goto n
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = vn
	if vn == 0 {
		vq = jV
		goto Q
	}
n:
	vr = vl + -1
	if vr != 0 {
		vl = vr
		dJ = dJ + 12
		goto cy
	}
cx:
	KU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if KU != 0 {
		vN = b
		vO = vj
		goto cs
	}
	j2 = b
	goto M
i:
	TV = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = TV
	TW = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = TX
	TY = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = TY
	goto m
o:
	jr = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Kh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if jr != Kh {
		goto R
	}
	Ki = m.G0
	cf = Ki - 16
	m.G0 = cf
	js = 4
	uC = *(*int32)(unsafe.Add(a, uint32(F)))
	Kj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	uD = uC << 1
	if uint32(js) < uint32(uD) {
		goto cA
	}
	jt = js
cB:
	Fn8635(m, cf+js, uC, Kj, jt, 4, 12)
	a = m.M
	Kk = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if Kk != 1 {
		goto cC
	}
	Kl = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	Km = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	Fn8633(m, Kl, Km)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	gq = 1
	cZ = q
	goto o
p:
	uA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < uA {
		goto i
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = uB
	if uB != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
	goto i
v:
	uy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < uy {
		goto p
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = uz
	if uz != 0 {
		goto p
	}
	Fn2144(m, R)
	a = m.M
	goto p
d:
	un = b + 184
	jm = *(*int32)(unsafe.Add(a, uint32(un)+36))
	if 8 < uint32(jm) {
		goto cE
	}
	if jm == 0 {
		goto S
	}
	jn = b + 188
	uo = jm
cF:
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	up = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < up {
		goto T
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = uq
	if uq != 0 {
		goto T
	}
	Fn2144(m, jo)
	a = m.M
T:
	ur = uo + -1
	if ur != 0 {
		jn = jn + 4
		uo = ur
		goto cF
	}
S:
	goto v
a:
	TO = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = TO
	TP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = TP
	TQ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = TQ
	TR = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(e))) = TR
	goto d
b:
	JY = 0
	TD = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = TD
	JZ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if JZ == 2 {
		uf = 20504756
		goto cG
	}
	J0 = 20504752
	uc = b + 448
	J1 = 0
	J2 = m.G0
	ce = J2 - 32
	m.G0 = ce
	ud = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = J1
	ue = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+24)) = ue
	*(*int32)(unsafe.Add(a, uint32(ce)+20)) = ud
	J3 = *(*int32)(unsafe.Add(a, uint32(uc)+8))
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = J3
	TE = *(*int64)(unsafe.Add(a, uint32(uc)))
	*(*int64)(unsafe.Add(a, uint32(ce)+8)) = TE
	J4 = *(*int32)(unsafe.Add(a, _consts[9]))
	if J4 != 2 {
		goto cH
	}
	Fn4273(m, ue)
	a = m.M
	J5 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = ud
	J6 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if J6 == J5 {
		goto U
	}
	Fn8563(m)
	a = m.M
U:
	m.G0 = ce + 32
	uf = 20504756
cG:
	dI = b + 368
	a8 = b + 184
	J7 = *(*int32)(unsafe.Add(a, uint32(uf)))
	ug = 0
	J8 = m.G0
	a9 = J8 - 64
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ug
	uh = Fn1799(m, d, J7, a9+12)
	a = m.M
	if uh < ug {
		goto cI
	}
	if uh == 0 {
		goto V
	}
	ui = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(a8)+36))
	if uint32(gm) < 9 {
		goto cJ
	}
	uj = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if uj != gm {
		jk = uj
		goto cK
	}
	Fn8651(m, a8)
	a = m.M
	J9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	jk = J9
cK:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = jk + 1
	Ka = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(Ka+jk<<2))) = ui
V:
	wu = 0
cL:
	*(*int64)(unsafe.Add(a, uint32(dI))) = wu
	m.G0 = a9 + 64
	TJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if TJ != 1 {
		goto cD
	}
	TK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = TN
	goto d
j:
	JE = 0
	Tt = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = Tt
	JF = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if JF == 2 {
		t4 = 20506324
		goto cM
	}
	JG = 20506320
	t1 = b + 448
	JH = 0
	JI = m.G0
	cd = JI - 32
	m.G0 = cd
	t2 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = JH
	t3 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+24)) = t3
	*(*int32)(unsafe.Add(a, uint32(cd)+20)) = t2
	JJ = *(*int32)(unsafe.Add(a, uint32(t1)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = JJ
	Tu = *(*int64)(unsafe.Add(a, uint32(t1)))
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = Tu
	JK = *(*int32)(unsafe.Add(a, _consts[13]))
	if JK != 2 {
		goto cN
	}
	Fn4273(m, t3)
	a = m.M
	JL = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = t2
	JM = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if JM == JL {
		goto W
	}
	Fn8563(m)
	a = m.M
W:
	m.G0 = cd + 32
	t4 = 20506324
cM:
	dH = b + 368
	a6 = b + 184
	JN = *(*int32)(unsafe.Add(a, uint32(t4)))
	t5 = 0
	JO = m.G0
	a7 = JO - 64
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = t5
	t6 = Fn1799(m, d, JN, a7+12)
	a = m.M
	if t6 < t5 {
		goto cO
	}
	if t6 == 0 {
		goto X
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(a6)+36))
	if uint32(gj) < 9 {
		goto cP
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if t8 != gj {
		ji = t8
		goto cQ
	}
	Fn8651(m, a6)
	a = m.M
	JP = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ji = JP
cQ:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ji + 1
	JQ = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(JQ+ji<<2))) = t7
X:
	wt = 0
cR:
	*(*int64)(unsafe.Add(a, uint32(dH))) = wt
	m.G0 = a7 + 64
	JX = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if JX == 0 {
		q = o
		goto b
	}
	Tz = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Tz
	TA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = TA
	TB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = TB
	TC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = TC
	goto a
q:
	I1 = 0
	S8 = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = S8
	I2 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if I2 == 2 {
		tI = 20506356
		goto cS
	}
	I3 = 20506352
	tF = b + 448
	I4 = 0
	I5 = m.G0
	cb = I5 - 32
	m.G0 = cb
	tG = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = I4
	tH = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+24)) = tH
	*(*int32)(unsafe.Add(a, uint32(cb)+20)) = tG
	I6 = *(*int32)(unsafe.Add(a, uint32(tF)+8))
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = I6
	S9 = *(*int64)(unsafe.Add(a, uint32(tF)))
	*(*int64)(unsafe.Add(a, uint32(cb)+8)) = S9
	I7 = *(*int32)(unsafe.Add(a, _consts[15]))
	if I7 != 2 {
		goto cT
	}
	Fn4273(m, tH)
	a = m.M
	I8 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = tG
	I9 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if I9 == I8 {
		goto Y
	}
	Fn8563(m)
	a = m.M
Y:
	m.G0 = cb + 32
	tI = 20506356
cS:
	dF = b + 368
	a2 = b + 184
	Ja = *(*int32)(unsafe.Add(a, uint32(tI)))
	tJ = 0
	Jb = m.G0
	a3 = Jb - 64
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = tJ
	tK = Fn1799(m, d, Ja, a3+12)
	a = m.M
	if tK < tJ {
		goto cU
	}
	if tK == 0 {
		goto Z
	}
	tL = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	if uint32(gd) < 9 {
		goto cV
	}
	tM = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if tM != gd {
		je = tM
		goto cW
	}
	Fn8651(m, a2)
	a = m.M
	Jc = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	je = Jc
cW:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = je + 1
	Jd = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(Jd+je<<2))) = tL
Z:
	wr = 0
cX:
	*(*int64)(unsafe.Add(a, uint32(dF))) = wr
	m.G0 = a3 + 64
	Jk = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if Jk == 0 {
		goto cY
	}
	Te = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Te
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Tf
	Tg = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Th
	goto a
aa:
	It = 0
	SI = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = SI
	Iu = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if Iu == 2 {
		tr = 20506516
		goto cZ
	}
	Iv = 20506512
	to = b + 448
	Iw = 0
	Ix = m.G0
	b9 = Ix - 32
	m.G0 = b9
	tp = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = Iw
	tq = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+24)) = tq
	*(*int32)(unsafe.Add(a, uint32(b9)+20)) = tp
	Iy = *(*int32)(unsafe.Add(a, uint32(to)+8))
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = Iy
	SJ = *(*int64)(unsafe.Add(a, uint32(to)))
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = SJ
	Iz = *(*int32)(unsafe.Add(a, _consts[17]))
	if Iz != 2 {
		goto c0
	}
	Fn4273(m, tq)
	a = m.M
	IA = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = tp
	IB = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if IB == IA {
		goto ab
	}
	Fn8563(m)
	a = m.M
ab:
	m.G0 = b9 + 32
	tr = 20506516
cZ:
	dE = b + 368
	aZ = b + 184
	IC = *(*int32)(unsafe.Add(a, uint32(tr)))
	ts = 0
	ID = m.G0
	a0 = ID - 64
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = ts
	tt = Fn1799(m, d, IC, a0+12)
	a = m.M
	if tt < ts {
		goto c1
	}
	if tt == 0 {
		goto ac
	}
	tu = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(aZ)+36))
	if uint32(f7) < 9 {
		goto c2
	}
	tv = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if tv != f7 {
		jc = tv
		goto c3
	}
	Fn8651(m, aZ)
	a = m.M
	IE = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	jc = IE
c3:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = jc + 1
	IF = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(IF+jc<<2))) = tu
ac:
	wq = 0
c4:
	*(*int64)(unsafe.Add(a, uint32(dE))) = wq
	m.G0 = a0 + 64
	IM = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if IM == 0 {
		goto c5
	}
	SO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = SP
	SQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = SQ
	SR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = SR
	goto a
c6:
	SE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = SE
	SF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = SF
	SG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = SG
	SH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = SH
	goto a
c7:
	GT = 0
	RI = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = RI
	GU = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if GU == 2 {
		sk = 20504772
		goto c8
	}
	GV = 20504768
	sh = b + 448
	GW = 0
	GX = m.G0
	b6 = GX - 32
	m.G0 = b6
	si = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = GW
	sj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+24)) = sj
	*(*int32)(unsafe.Add(a, uint32(b6)+20)) = si
	GY = *(*int32)(unsafe.Add(a, uint32(sh)+8))
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = GY
	RJ = *(*int64)(unsafe.Add(a, uint32(sh)))
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = RJ
	GZ = *(*int32)(unsafe.Add(a, _consts[19]))
	if GZ != 2 {
		goto c9
	}
	Fn4273(m, sj)
	a = m.M
	G1 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = si
	G2 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if G2 == G1 {
		goto ad
	}
	Fn8563(m)
	a = m.M
ad:
	m.G0 = b6 + 32
	sk = 20504772
c8:
	Q = b + 368
	fO = *(*int32)(unsafe.Add(a, uint32(sk)))
	sl = 0
	G3 = m.G0
	aV = G3 - 64
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = sl
	sm = Fn1799(m, d, fO, aV+12)
	a = m.M
	if sm < sl {
		goto da
	}
	if sm == 0 {
		goto db
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = G4
	iV = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(Q))) = iV
	m.G0 = aV + 64
	G8 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if G8 == 0 {
		goto dc
	}
	RO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = RO
	RP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = RP
	RQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = RQ
	RR = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = RR
	goto d
dd:
	RE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = RE
	RF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = RF
	RG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = RG
	RH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = RH
	goto a
ck:
	Ft = 0
	QA = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = QA
	Fu = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if Fu == 2 {
		rn = 20504692
		goto de
	}
	Fv = 20504688
	rk = b + 368
	Fw = 0
	Fx = m.G0
	b3 = Fx - 32
	m.G0 = b3
	rl = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = Fw
	rm = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+24)) = rm
	*(*int32)(unsafe.Add(a, uint32(b3)+20)) = rl
	Fy = *(*int32)(unsafe.Add(a, uint32(rk)+8))
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = Fy
	QB = *(*int64)(unsafe.Add(a, uint32(rk)))
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = QB
	Fz = *(*int32)(unsafe.Add(a, _consts[21]))
	if Fz != 2 {
		goto df
	}
	Fn4273(m, rm)
	a = m.M
	FA = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = rl
	FB = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if FB == FA {
		goto af
	}
	Fn8563(m)
	a = m.M
af:
	m.G0 = b3 + 32
	rn = 20504692
de:
	dx = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 0
	iO = b + 448
	FC = m.G0
	b4 = FC - 16
	m.G0 = b4
	iP = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if iP == 20193232 {
		goto w
	}
	FD = *(*int32)(unsafe.Add(a, uint32(iP+84)))
	if FD&536870912 != 0 {
		goto w
	}
	FE = Fn2627(m, iP, 20193232)
	a = m.M
	if FE != 0 {
		goto w
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iO))) = 0
	fE = -1
ag:
	m.G0 = b4 + 16
	if fE < 0 {
		goto dg
	}
	if fE == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+448))
	FL = base.B2i32(D == 20198636)
	if D == 20198636 {
		goto f
	}
	FM = 0
	QC = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = QC
	FN = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if FN == 2 {
		iQ = 20504708
		goto dh
	}
	FO = 20504704
	rB = b + 368
	FP = 0
	FQ = m.G0
	b5 = FQ - 32
	m.G0 = b5
	rC = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = FP
	rD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+24)) = rD
	*(*int32)(unsafe.Add(a, uint32(b5)+20)) = rC
	FR = *(*int32)(unsafe.Add(a, uint32(rB)+8))
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = FR
	QD = *(*int64)(unsafe.Add(a, uint32(rB)))
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = QD
	FS = *(*int32)(unsafe.Add(a, _consts[23]))
	if FS != 2 {
		goto di
	}
	Fn4273(m, rD)
	a = m.M
	FT = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = rC
	FU = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if FU == FT {
		goto ah
	}
	Fn8563(m)
	a = m.M
ah:
	m.G0 = b5 + 32
	iQ = 20504708
dh:
	FV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if FV == 20190240 {
		goto dj
	}
	rE = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < rE {
		goto dk
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = rE + 1
dk:
	FW = *(*int32)(unsafe.Add(a, uint32(iQ)))
	FX = Fn577(m, D, FW)
	a = m.M
	switch FX {
	case 0:
		rW = 0
		goto ai
	case 1:
		goto dl
	default:
	}
	Ga = 0
	Gb = *(*int32)(unsafe.Add(a, _consts[25]))
	rL = Gb + 88
	fI = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = Ga
	if fI == 0 {
		goto dm
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	Gd = *(*int32)(unsafe.Add(a, _consts[26]))
	if Gd == 2 {
		goto dn
	}
	Ge = 0
	Gf = m.G0
	cI = Gf - 16
	m.G0 = cI
	rM = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = Ge
	rN = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = rN
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = rM
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = b + 495
	Gg = *(*int32)(unsafe.Add(a, _consts[26]))
	if Gg != 2 {
		goto do
	}
	Fn4273(m, rN)
	a = m.M
	Gh = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = rM
	Gi = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if Gi == Gh {
		goto aj
	}
	Fn8563(m)
	a = m.M
aj:
	m.G0 = cI + 16
dn:
	Gj = *(*int32)(unsafe.Add(a, _consts[27]))
	if Gc != Gj {
		goto dp
	}
	Fn8570(m, fI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	dO = dN ^ base.I64_extend_i32_u(d)
	aa = 56
	ab = 65280
	ac = 40
	ad = 16711680
	ae = 24
	af = 4278190080
	ag = 8
	bF = (dO<<(uint(aa)%64) | dO&ab<<(uint(ac)%64) | (dO&ad<<(uint(ae)%64) | dO&af<<(uint(ag)%64)) | (int64(uint64(dN)>>(uint(ag)%64))&af | int64(uint64(dN)>>(uint(ae)%64))&ad | (int64(uint64(dN)>>(uint(ac)%64))&ab | int64(uint64(dN)>>(uint(aa)%64))))) * -6364136223846793006
	ah = bF<<(uint(aa)%64) | bF&ab<<(uint(ac)%64) | (bF&ad<<(uint(ae)%64) | bF&af<<(uint(ag)%64)) | (int64(uint64(bF)>>(uint(ag)%64))&af | int64(uint64(bF)>>(uint(ae)%64))&ad | (int64(uint64(bF)>>(uint(ac)%64))&ab | int64(uint64(bF)>>(uint(aa)%64)))) ^ dO*3278503208170049880
	bl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bG = (ah<<(uint(aa)%64) | ah&ab<<(uint(ac)%64) | (ah&ad<<(uint(ae)%64) | ah&af<<(uint(ag)%64)) | (int64(uint64(ah)>>(uint(ag)%64))&af | int64(uint64(ah)>>(uint(ae)%64))&ad | (int64(uint64(ah)>>(uint(ac)%64))&ab | int64(uint64(ah)>>(uint(aa)%64))))) * (bl ^ -1)
	vT = base.I64_rotl(bG<<(uint(aa)%64)|bG&ab<<(uint(ac)%64)|(bG&ad<<(uint(ae)%64)|bG&af<<(uint(ag)%64))|(int64(uint64(bG)>>(uint(ag)%64))&af|int64(uint64(bG)>>(uint(ae)%64))&ad|(int64(uint64(bG)>>(uint(ac)%64))&ab|int64(uint64(bG)>>(uint(aa)%64))))^ah*(bl<<(uint(aa)%64)|bl&ab<<(uint(ac)%64)|(bl&ad<<(uint(ae)%64)|bl&af<<(uint(ag)%64))|(int64(uint64(bl)>>(uint(ag)%64))&af|int64(uint64(bl)>>(uint(ae)%64))&ad|(int64(uint64(bl)>>(uint(ac)%64))&ab|int64(uint64(bl)>>(uint(aa)%64))))), ah)
	vU = int64(uint64(vT) >> 25)
	gH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ku = base.I32_wrap_i64(vT)
	kv = d2 & ku
	d3 = kv
	kw = 0
dq:
	j3 = *(*int64)(unsafe.Add(a, uint32(gH+d3)))
	vV = j3 ^ vU&127*72340172838076673
	dP = (vV ^ -1) & (vV + -72340172838076673) & -9187201950435737472
dr:
	if dP == 0 {
		goto ds
	}
	kx = 3
	ky = gH - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dP)))>>(uint(kx)%32))+d3)&d2<<(uint(kx)%32)
	wQ = *(*int32)(unsafe.Add(a, uint32(ky+-8)))
	if wQ != d {
		dP = (dP + -1) & dP
		goto dr
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ky+-4)))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(kz) <= uint32(gI) {
		goto dt
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	wR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kA = wR + gI<<3
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	if kB == -1 {
		goto du
	}
	S = kB
dv:
	bK = *(*int32)(unsafe.Add(a, uint32(kA)))
	if uint32(S) < uint32(bK) {
		goto ak
	}
	if uint32(bJ) < uint32(S) {
		goto ak
	}
	kC = 0
	if bK == S {
		gQ = kC
		goto al
	}
	kD = 2
	kE = bK << (uint(kD) % 32)
	wS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	wT = *(*int32)(unsafe.Add(a, _consts[28]))
	gJ = wS + kE
	kF = S<<(uint(kD)%32) - kE
	gK = wT
dw:
	if 1073741823 < gK {
		goto dx
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = gK + 1
dx:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gL = *(*int32)(unsafe.Add(a, uint32(gJ)))
	wU = 20198636
	gM = *(*int32)(unsafe.Add(a, uint32(kG+4)))
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(gM+87))))
	if wV&32 != 0 {
		goto dy
	}
	if gM == 20193232 {
		goto dz
	}
	wW = Fn2627(m, gM, 20193232)
	a = m.M
	if wW == 0 {
		goto dA
	}
dz:
	wX = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn4116(m, wX, 16792923)
	a = m.M
	c0 = -1
am:
	wZ = base.B2i32(-1 < c0)
	if -1 < c0 {
		goto an
	}
	w0 = 0
	w1 = *(*int32)(unsafe.Add(a, _consts[25]))
	kJ = w1 + 88
	d4 = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = w0
	if d4 == 0 {
		goto dB
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	w3 = *(*int32)(unsafe.Add(a, _consts[26]))
	if w3 == 2 {
		goto dC
	}
	w4 = 0
	w5 = m.G0
	cj = w5 - 16
	m.G0 = cj
	kK = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = w4
	kL = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = kL
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = kK
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = b + 495
	w6 = *(*int32)(unsafe.Add(a, _consts[26]))
	if w6 != 2 {
		goto dD
	}
	Fn4273(m, kL)
	a = m.M
	w7 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = kK
	w8 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if w8 == w7 {
		goto ao
	}
	Fn8563(m)
	a = m.M
ao:
	m.G0 = cj + 16
dC:
	w9 = *(*int32)(unsafe.Add(a, _consts[27]))
	if w2 == w9 {
		goto dE
	}
	kM = 0
	xa = m.G0
	kN = 48
	w = xa - kN
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = d4
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(kM)
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(kM)
	xb = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+47)) = uint8(xb)
	Fn11411(m, w+36, w+47)
	a = m.M
	K4 = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K4
	K5 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K5
	K6 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K6
	K7 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = K7
	m.G0 = w + kN
	K8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K8
	K9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K9
	La = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = La
	Lb = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Lb
an:
	gN = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < gN {
		gP = gN
		goto ap
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, _consts[28])) = gO
	if gO != 0 {
		gP = gO
		goto ap
	}
	Fn2144(m, 20198636)
	a = m.M
	xc = *(*int32)(unsafe.Add(a, _consts[28]))
	gP = xc
ap:
	if -1 < c0 {
		goto dF
	}
	Lc = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Lc
	Ld = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Ld
	Le = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Le
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(e))) = Lf
	gQ = 1
al:
	kQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kQ {
		goto aq
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kR
	if kR != 0 {
		goto aq
	}
	Fn2144(m, d)
	a = m.M
aq:
	if gQ == 0 {
		ci = o
		goto e
	}
	goto i
dG:
	xf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if xf != 0 {
		d7 = d2
		ai = gH
		d8 = kv
		goto dH
	}
	xg = Fn8645(m, b+8, b+24)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	xh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d7 = kT
	ai = xh
	d8 = kT & ku
dH:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Lg = *(*int64)(unsafe.Add(a, uint32(ai+d8)))
	vZ = Lg & -9187201950435737472
	if vZ != 0 {
		kW = d8
		v1 = vZ
		goto dI
	}
	gR = 8
	kV = d8
dJ:
	gS = (kV + gR) & d7
	Lh = *(*int64)(unsafe.Add(a, uint32(ai+gS)))
	v0 = Lh & -9187201950435737472
	if v0 == 0 {
		gR = gR + 8
		kV = gS
		goto dJ
	}
	kW = gS
	v1 = v0
dI:
	kX = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(v1)))>>3) + kW) & d7
	kY = int32(*(*int8)(unsafe.Add(a, uint32(ai+kX))))
	if kY < 0 {
		d9 = kX
		k0 = kY
		goto dK
	}
	Li = *(*int64)(unsafe.Add(a, uint32(ai)))
	kZ = int32(uint32(base.I32_wrap_i64(base.I64_ctz(Li&-9187201950435737472))) >> 3)
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(ai+kZ))))
	d9 = kZ
	k0 = xi
dK:
	k1 = base.I32_wrap_i64(vU) & 127
	*(*uint8)(unsafe.Add(a, uint32(ai+d9))) = uint8(k1)
	k2 = -8
	*(*uint8)(unsafe.Add(a, uint32(ai+(d9+k2)&d7+8))) = uint8(k1)
	k3 = ai - d9<<3
	*(*int32)(unsafe.Add(a, uint32(k3+-4))) = kU
	*(*int32)(unsafe.Add(a, uint32(k3+k2))) = d
	xj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k4 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = xj + k4
	xk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xk - k0&k4
	xl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	xm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if gT != xm {
		goto ar
	}
	xn = m.G0
	bL = xn - 16
	m.G0 = bL
	gU = 4
	k5 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	xo = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	k6 = k5 << 1
	if uint32(gU) < uint32(k6) {
		goto dL
	}
	gV = gU
dM:
	Fn11529(m, bL+gU, k5, xo, gV, 4, 8)
	a = m.M
	xp = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if xp != 1 {
		goto dN
	}
	xq = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	xr = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	Fn8633(m, xq, xr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	if j3&(j3<<1)&-9187201950435737472 != 0 {
		goto dO
	}
	kS = kw + 8
	d3 = (d3 + kS) & d2
	kw = kS
	goto dq
dE:
	Fn8570(m, d4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	d6 = 19582604
	xe = m.G0
	p = xe - 32
	m.G0 = p
	if uint32(bJ) < uint32(bK) {
		goto dP
	}
	if uint32(bJ) < uint32(S) {
		goto dQ
	}
	gA = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bK) <= uint32(S) {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = S
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gA | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gA | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778123, p+16, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	xd = m.G0
	bo = xd - 32
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = kz
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = gI
	vW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(bo)+24)) = vW | base.I64_extend_i32_u(bo+8)
	*(*int64)(unsafe.Add(a, uint32(bo)+16)) = vW | base.I64_extend_i32_u(bo+12)
	Fn8594(m, 16778292, bo+16, 19582588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	S = bJ
	goto dv
dS:
	gQ = kC
	goto al
dy:
	kH = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < kH {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = kH + 1
dT:
	kI = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < kI {
		goto dU
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = kI + 1
dU:
	wY = Fn1792(m, kG, gL, wU)
	a = m.M
	c0 = wY
	goto am
dA:
	Fn4147(m, 16960634, 2799)
	a = m.M
	c0 = -1
	goto am
dB:
	ck = b + 296
	d5 = Fn12722(m, 8)
	a = m.M
	if d5 != 0 {
		goto dV
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	Fn11406(m, cj+4)
	a = m.M
	goto ao
dV:
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(d5))) = 19765396
	kO = 0
	*(*uint8)(unsafe.Add(a, uint32(ck)+28)) = uint8(kO)
	*(*int32)(unsafe.Add(a, uint32(ck)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ck)+20)) = d5
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(kO)
	goto an
dF:
	kP = kF + -4
	if kP != 0 {
		gJ = gJ + 4
		kF = kP
		gK = gP
		goto dw
	}
	goto dS
dR:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bJ
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gA | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gA | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778798, p+16, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bJ
	vY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = vY | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = vY | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778798, p+16, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bJ
	vX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = vX | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = vX | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778741, p+16, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	goto dG
ar:
	xt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k7 = xt + gT<<3
	*(*int32)(unsafe.Add(a, uint32(k7)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = xl
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gT + 1
	xu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(xu)+87)))
	if xv&32 != 0 {
		goto dW
	}
	k8 = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741824 <= k8 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = k8 + 1
dX:
	k9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k9 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k9 + 1
dY:
	ea = Fn12722(m, 8)
	a = m.M
	if ea == 0 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(ea))) = d
	la = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(la)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ea
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(la)
	lb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lb {
		goto as
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lc
	if lc != 0 {
		goto as
	}
	Fn2144(m, d)
	a = m.M
as:
	goto i
dL:
	gV = k6
	goto dM
dN:
	xs = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gV
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = xs
	m.G0 = bL + 16
	goto ar
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	xw = 0
	Lj = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = Lj
	xx = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if xx == 2 {
		lg = 20504724
		goto d0
	}
	xy = 20504720
	ld = b + 448
	xz = 0
	xA = m.G0
	bM = xA - 32
	m.G0 = bM
	le = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = xz
	lf = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = lf
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = le
	xB = *(*int32)(unsafe.Add(a, uint32(ld)+8))
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = xB
	Lk = *(*int64)(unsafe.Add(a, uint32(ld)))
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = Lk
	xC = *(*int32)(unsafe.Add(a, _consts[31]))
	if xC != 2 {
		goto d1
	}
	Fn4273(m, lf)
	a = m.M
	xD = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = le
	xE = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if xE == xD {
		goto at
	}
	Fn8563(m)
	a = m.M
at:
	m.G0 = bM + 32
	lg = 20504724
d0:
	G = b + 368
	eb = *(*int32)(unsafe.Add(a, uint32(lg)))
	lh = 0
	xF = m.G0
	aj = xF - 64
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = lh
	li = Fn1799(m, d, eb, aj+12)
	a = m.M
	if li < lh {
		goto d2
	}
	if li == 0 {
		goto d3
	}
	xG = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = xG
	gX = 0
au:
	*(*int32)(unsafe.Add(a, uint32(G))) = gX
	m.G0 = aj + 64
	xK = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if xK == 0 {
		goto d4
	}
	Lp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Lp
	Lq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Lq
	Lr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Lr
	Ls = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = Ls
	goto p
dZ:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	Fn8670(m, xy, bM+8)
	a = m.M
	goto at
d5:
	lm = 4
	Fn8571(m, lm, lm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	Fn8570(m, ec)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	lj = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < lj {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = lj + 1
d7:
	gW = Fn12722(m, 4)
	a = m.M
	if gW == 0 {
		goto d5
	}
	lk = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+36)) = uint8(lk)
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = gW
	ll = 1
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = ll
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(lk)
	*(*int32)(unsafe.Add(a, uint32(gW))) = eb
	gX = ll
	goto au
d2:
	ec = Fn4125(m)
	a = m.M
	if ec == 0 {
		goto d8
	}
	xH = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	xI = *(*int32)(unsafe.Add(a, _consts[26]))
	if xI == 2 {
		goto d9
	}
	Fn8564(m, aj+63)
	a = m.M
d9:
	xJ = *(*int32)(unsafe.Add(a, _consts[27]))
	if xH == xJ {
		goto d6
	}
	Fn8565(m, aj+24, ec)
	a = m.M
ea:
	ed = aj + 24
	Ll = *(*int64)(unsafe.Add(a, uint32(ed)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = Ll
	Lm = *(*int64)(unsafe.Add(a, uint32(ed)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = Lm
	Ln = *(*int64)(unsafe.Add(a, uint32(ed)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = Ln
	Lo = *(*int64)(unsafe.Add(a, uint32(ed)))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = Lo
	gX = 1
	goto au
d8:
	Fn8566(m, aj+24)
	a = m.M
	goto ea
d4:
	R = *(*int32)(unsafe.Add(a, uint32(b)+372))
	xL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(xL)+87)))
	if xM&16 != 0 {
		goto eb
	}
	ln = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < ln {
		goto ec
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = ln + 1
ec:
	lo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lo {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = lo + 1
ed:
	ee = Fn12722(m, 8)
	a = m.M
	if ee != 0 {
		goto ee
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 0
	n = Fn3114(m, R, b+448)
	a = m.M
	if n != 0 {
		goto ef
	}
	lq = b + 376
	xN = m.G0
	gY = xN - 16
	m.G0 = gY
	ef = Fn4125(m)
	a = m.M
	if ef == 0 {
		goto eg
	}
	xO = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	xP = *(*int32)(unsafe.Add(a, _consts[26]))
	if xP == 2 {
		goto eh
	}
	Fn8564(m, gY+15)
	a = m.M
eh:
	xQ = *(*int32)(unsafe.Add(a, _consts[27]))
	if xO == xQ {
		goto ei
	}
	Fn8565(m, lq, ef)
	a = m.M
ej:
	m.G0 = gY + 16
	Lt = *(*int64)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(dW))) = Lt
	Lu = *(*int64)(unsafe.Add(a, uint32(dX)+8))
	*(*int64)(unsafe.Add(a, uint32(dW)+8)) = Lu
	Lv = *(*int64)(unsafe.Add(a, uint32(dX)+16))
	*(*int64)(unsafe.Add(a, uint32(dW)+16)) = Lv
	xR = *(*int32)(unsafe.Add(a, uint32(dX)+24))
	*(*int32)(unsafe.Add(a, uint32(dW)+24)) = xR
	xS = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = xS
	goto v
ee:
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(ee))) = R
	lp = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(lp)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ee
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(lp)
	goto v
ef:
	lr = *(*int32)(unsafe.Add(a, uint32(b)+448))
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ls
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ls
	if lr != 14 {
		goto ek
	}
	Lw = *(*int64)(unsafe.Add(a, uint32(n)))
	c1 = n + 6
	Lx = *(*int64)(unsafe.Add(a, uint32(c1)))
	if Lw^7598814394216506724|(Lx^7378429103968315764) == 0 {
		goto c7
	}
	Ly = *(*int64)(unsafe.Add(a, uint32(n)))
	Lz = *(*int64)(unsafe.Add(a, uint32(c1)))
	if base.B2i32(Ly^3274802119968781162|(Lz^7957693916049845618) == 0) == 0 {
		goto el
	}
	xT = 0
	LA = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = LA
	xU = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if xU == 2 {
		lw = 20506468
		goto em
	}
	xV = 20506464
	lt = b + 368
	xW = 0
	xX = m.G0
	bN = xX - 32
	m.G0 = bN
	lu = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = xW
	lv = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+24)) = lv
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = lu
	xY = *(*int32)(unsafe.Add(a, uint32(lt)+8))
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = xY
	LB = *(*int64)(unsafe.Add(a, uint32(lt)))
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = LB
	xZ = *(*int32)(unsafe.Add(a, _consts[34]))
	if xZ != 2 {
		goto en
	}
	Fn4273(m, lv)
	a = m.M
	x0 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = lu
	x1 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if x1 == x0 {
		goto av
	}
	Fn8563(m)
	a = m.M
av:
	m.G0 = bN + 32
	lw = 20506468
em:
	H = b + 368
	eg = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = 0
	x2 = m.G0
	ak = x2 - 64
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = lx
	ly = Fn1799(m, d, eg, ak+12)
	a = m.M
	if ly < lx {
		goto eo
	}
	if ly == 0 {
		goto ep
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = x3
	g0 = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(H))) = g0
	m.G0 = ak + 64
	x7 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if x7 != 0 {
		goto eq
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+372))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(ej) < 9 {
		goto er
	}
	lE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if lE != ej {
		lI = lE
		goto ax
	}
	g1 = b + 184
	x8 = m.G0
	c2 = x8 - 16
	m.G0 = c2
	lF = *(*int32)(unsafe.Add(a, uint32(g1)+36))
	if uint32(lF) < 9 {
		lH = lF
		goto es
	}
	lG = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	if lG < 0 {
		goto et
	}
	lH = lG
es:
	Fn8671(m, c2+8, g1, int32(1)<<(uint(32-base.I32_clz(lH))%32))
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if g2 == -1 {
		goto eu
	}
	if g2 != 0 {
		goto ev
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	Fn8570(m, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	Fn8566(m, lq)
	a = m.M
	goto ej
ew:
	qd = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < qd {
		goto ay
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = qe
	if qe != 0 {
		goto ay
	}
	Fn2144(m, b1)
	a = m.M
ay:
	qf = *(*int32)(unsafe.Add(a, uint32(b)+332))
	EW = *(*int32)(unsafe.Add(a, uint32(b)+328))
	EX = *(*int32)(unsafe.Add(a, uint32(dV)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = EX
	Qp = *(*int64)(unsafe.Add(a, uint32(dV)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Qp
	Qq = *(*int64)(unsafe.Add(a, uint32(dV)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Qq
	Qr = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(c))) = Qr
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = EW
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	EY = base.B2i32(8 < uint32(b2))
	if 8 < uint32(b2) {
		goto ex
	}
	fu = b2
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = fu
	qg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = qg
	if 8 < uint32(b2) {
		goto ez
	}
	qh = qg
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = qh
	if 8 < uint32(b2) {
		goto eB
	}
	qi = qf
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = qi
	if fu == 0 {
		q3 = o
		goto az
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if 8 < uint32(b2) {
		goto eD
	}
	qj = b + 372
eE:
	id = qj
	qk = 0
	fv = o
eF:
	ie = qk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ie
	T = *(*int32)(unsafe.Add(a, uint32(id)))
	E0 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	E1 = int32(*(*uint8)(unsafe.Add(a, uint32(E0)+87)))
	if E1&4 != 0 {
		goto eG
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(fw) < 9 {
		goto eH
	}
	ql = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ql != fw {
		qp = ql
		goto aA
	}
	ig = b + 184
	E2 = m.G0
	dq = E2 - 16
	m.G0 = dq
	qm = *(*int32)(unsafe.Add(a, uint32(ig)+36))
	if uint32(qm) < 9 {
		qo = qm
		goto eI
	}
	qn = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	if qn < 0 {
		goto eJ
	}
	qo = qn
eI:
	Fn8671(m, dq+8, ig, int32(1)<<(uint(32-base.I32_clz(qo))%32))
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	if ih == -1 {
		goto eK
	}
	if ih != 0 {
		goto eL
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	p2 = b + 328
	h8 = *(*int32)(unsafe.Add(a, uint32(p2)+36))
	if 8 < uint32(h8) {
		goto eM
	}
	if h8 == 0 {
		goto aB
	}
	h9 = b + 332
	p3 = h8
eN:
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	p4 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < p4 {
		goto aC
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = p5
	if p5 != 0 {
		goto aC
	}
	Fn2144(m, ia)
	a = m.M
aC:
	p6 = p3 + -1
	if p6 != 0 {
		h9 = h9 + 4
		p3 = p6
		goto eN
	}
aB:
	goto a
eO:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn8657(m, b+448, b+328, b1)
	a = m.M
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	if Qk != 1 {
		goto ew
	}
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Ql
	Qm = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Qm
	Qn = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Qn
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Qo
	p0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < p0 {
		goto r
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = p1
	if p1 != 0 {
		goto r
	}
	Fn2144(m, b1)
	a = m.M
	goto r
eP:
	Qg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Qg
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Qh
	Qi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Qi
	Qj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Qj
	goto a
eQ:
	if eF != 8 {
		h7 = bn
		pY = eF
		pZ = s
		goto aD
	}
	h5 = b + 184
	ER = m.G0
	dp = ER - 16
	m.G0 = dp
	pV = *(*int32)(unsafe.Add(a, uint32(h5)+36))
	if uint32(pV) < 9 {
		pX = pV
		goto eR
	}
	pW = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	if pW < 0 {
		goto eS
	}
	pX = pW
eR:
	Fn8671(m, dp+8, h5, int32(1)<<(uint(32-base.I32_clz(pX))%32))
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if h6 == -1 {
		goto eT
	}
	if h6 != 0 {
		goto eU
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	Qc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Qc
	Qd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Qd
	Qe = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Qe
	Qf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Qf
	goto a
eW:
	P8 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P8
	P9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P9
	Qa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Qa
	Qb = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Qb
	goto a
eX:
	if eJ != 8 {
		h4 = bn
		pT = eJ
		pU = s
		goto aE
	}
	h2 = b + 184
	EM = m.G0
	do = EM - 16
	m.G0 = do
	pQ = *(*int32)(unsafe.Add(a, uint32(h2)+36))
	if uint32(pQ) < 9 {
		pS = pQ
		goto eY
	}
	pR = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	if pR < 0 {
		goto eZ
	}
	pS = pR
eY:
	Fn8671(m, do+8, h2, int32(1)<<(uint(32-base.I32_clz(pS))%32))
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(do)+8))
	if h3 == -1 {
		goto e0
	}
	if h3 != 0 {
		goto e1
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	P4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P4
	P5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P5
	P6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P6
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P7
	goto a
e2:
	cA = b + 368
	EF = 20506568
	EG = m.G0
	cB = EG - 16
	m.G0 = cB
	PU = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(cB)+4)) = PU
	EH = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cB + 15
	if EH != 2 {
		goto e3
	}
	pN = 20506580
e4:
	m.G0 = cB + 16
	EJ = *(*int32)(unsafe.Add(a, uint32(pN)))
	EK = m.G0
	aU = EK - 48
	m.G0 = aU
	Fn8649(m, aU+8, d, EJ)
	a = m.M
	EL = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if EL != 1 {
		goto e5
	}
	PV = *(*int64)(unsafe.Add(a, uint32(aU)+40))
	*(*int64)(unsafe.Add(a, uint32(cA)+32)) = PV
	PW = *(*int64)(unsafe.Add(a, uint32(aU)+32))
	*(*int64)(unsafe.Add(a, uint32(cA)+24)) = PW
	PX = *(*int64)(unsafe.Add(a, uint32(aU)+24))
	*(*int64)(unsafe.Add(a, uint32(cA)+16)) = PX
	PY = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = PY
	*(*int64)(unsafe.Add(a, uint32(cA))) = 1
x:
	m.G0 = aU + 48
	PZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if PZ != 1 {
		q = o
		goto b
	}
	P0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P0
	P1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P1
	P2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P3
	goto a
e6:
	dm = b + 368
	aQ = b + 184
	Ed = 20506600
	Ee = m.G0
	cy = Ee - 16
	m.G0 = cy
	PA = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(cy)+4)) = PA
	Ef = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cy + 15
	if Ef != 2 {
		goto e7
	}
	px = 20506612
e8:
	m.G0 = cy + 16
	Eh = *(*int32)(unsafe.Add(a, uint32(px)))
	py = 0
	Ei = m.G0
	aR = Ei - 64
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = py
	pz = Fn1799(m, d, Eh, aR+12)
	a = m.M
	if pz < py {
		goto e9
	}
	if pz == 0 {
		goto aF
	}
	pA = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(aQ)+36))
	if uint32(fn) < 9 {
		goto fa
	}
	pB = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if pB != fn {
		hY = pB
		goto fb
	}
	Fn8651(m, aQ)
	a = m.M
	Ej = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hY = Ej
fb:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = hY + 1
	Ek = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(Ek+hY<<2))) = pA
aF:
	wc = 0
fc:
	*(*int64)(unsafe.Add(a, uint32(dm))) = wc
	m.G0 = aR + 64
	PF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if PF != 1 {
		goto fd
	}
	PG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = PG
	PH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = PH
	PI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = PI
	PJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = PJ
	goto a
fe:
	DU = 0
	Pp = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = Pp
	DV = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if DV == 2 {
		pp = 20506708
		goto ff
	}
	DW = 20506704
	pm = b + 448
	DX = 0
	DY = m.G0
	b0 = DY - 32
	m.G0 = b0
	pn = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = DX
	po = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+24)) = po
	*(*int32)(unsafe.Add(a, uint32(b0)+20)) = pn
	DZ = *(*int32)(unsafe.Add(a, uint32(pm)+8))
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = DZ
	Pq = *(*int64)(unsafe.Add(a, uint32(pm)))
	*(*int64)(unsafe.Add(a, uint32(b0)+8)) = Pq
	D0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if D0 != 2 {
		goto fg
	}
	Fn4273(m, po)
	a = m.M
	D1 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = pn
	D2 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if D2 == D1 {
		goto aG
	}
	Fn8563(m)
	a = m.M
aG:
	m.G0 = b0 + 32
	pp = 20506708
ff:
	dl = b + 368
	aO = b + 184
	D3 = *(*int32)(unsafe.Add(a, uint32(pp)))
	pq = 0
	D4 = m.G0
	aP = D4 - 64
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = pq
	pr = Fn1799(m, d, D3, aP+12)
	a = m.M
	if pr < pq {
		goto fh
	}
	if pr == 0 {
		goto aH
	}
	ps = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(aO)+36))
	if uint32(fk) < 9 {
		goto fi
	}
	pt = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if pt != fk {
		hW = pt
		goto fj
	}
	Fn8651(m, aO)
	a = m.M
	D5 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	hW = D5
fj:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = hW + 1
	D6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(D6+hW<<2))) = ps
aH:
	wb = 0
fk:
	*(*int64)(unsafe.Add(a, uint32(dl))) = wb
	m.G0 = aP + 64
	Pv = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if Pv != 1 {
		q = o
		goto b
	}
	Pw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Pw
	Px = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Px
	Py = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Py
	Pz = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Pz
	goto a
fl:
	dk = b + 368
	aM = b + 184
	DG = 20506728
	DH = m.G0
	cx = DH - 16
	m.G0 = cx
	Pf = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(cx)+4)) = Pf
	DI = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cx + 15
	if DI != 2 {
		goto fm
	}
	pe = 20506740
fn:
	m.G0 = cx + 16
	DK = *(*int32)(unsafe.Add(a, uint32(pe)))
	pf = 0
	DL = m.G0
	aN = DL - 64
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = pf
	pg = Fn1799(m, d, DK, aN+12)
	a = m.M
	if pg < pf {
		goto fo
	}
	if pg == 0 {
		goto aI
	}
	ph = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	if uint32(fh) < 9 {
		goto fp
	}
	pi = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if pi != fh {
		hU = pi
		goto fq
	}
	Fn8651(m, aM)
	a = m.M
	DM = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	hU = DM
fq:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = hU + 1
	DN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(DN+hU<<2))) = ph
aI:
	wa = 0
fr:
	*(*int64)(unsafe.Add(a, uint32(dk))) = wa
	m.G0 = aN + 64
	Pk = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if Pk != 1 {
		q = o
		goto b
	}
	Pl = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Pl
	Pm = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Pm
	Pn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Pn
	Po = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Po
	goto a
fs:
	CP = 0
	OK = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = OK
	CQ = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if CQ == 2 {
		oN = 20506756
		goto ft
	}
	CR = 20506752
	oK = b + 448
	CS = 0
	CT = m.G0
	bY = CT - 32
	m.G0 = bY
	oL = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = CS
	oM = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+24)) = oM
	*(*int32)(unsafe.Add(a, uint32(bY)+20)) = oL
	CU = *(*int32)(unsafe.Add(a, uint32(oK)+8))
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = CU
	OL = *(*int64)(unsafe.Add(a, uint32(oK)))
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = OL
	CV = *(*int32)(unsafe.Add(a, _consts[44]))
	if CV != 2 {
		goto fu
	}
	Fn4273(m, oM)
	a = m.M
	CW = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = oL
	CX = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if CX == CW {
		goto aJ
	}
	Fn8563(m)
	a = m.M
aJ:
	m.G0 = bY + 32
	oN = 20506756
ft:
	dh = b + 368
	aG = b + 184
	CY = *(*int32)(unsafe.Add(a, uint32(oN)))
	oO = 0
	CZ = m.G0
	aH = CZ - 64
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = oO
	oP = Fn1799(m, d, CY, aH+12)
	a = m.M
	if oP < oO {
		goto fv
	}
	if oP == 0 {
		goto aK
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	if uint32(e8) < 9 {
		goto fw
	}
	oR = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if oR != e8 {
		hO = oR
		goto fx
	}
	Fn8651(m, aG)
	a = m.M
	C0 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hO = C0
fx:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = hO + 1
	C1 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(C1+hO<<2))) = oQ
aK:
	v7 = 0
fy:
	*(*int64)(unsafe.Add(a, uint32(dh))) = v7
	m.G0 = aH + 64
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if C8 == 0 {
		goto fz
	}
	OQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = OQ
	OR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = OR
	OS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = OS
	OT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = OT
	goto a
c:
	Cv = 0
	OA = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = OA
	Cw = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if Cw == 2 {
		oC = 20506804
		goto fA
	}
	Cx = 20506800
	oz = b + 448
	Cy = 0
	Cz = m.G0
	bX = Cz - 32
	m.G0 = bX
	oA = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = Cy
	oB = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+24)) = oB
	*(*int32)(unsafe.Add(a, uint32(bX)+20)) = oA
	CA = *(*int32)(unsafe.Add(a, uint32(oz)+8))
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = CA
	OB = *(*int64)(unsafe.Add(a, uint32(oz)))
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = OB
	CB = *(*int32)(unsafe.Add(a, _consts[46]))
	if CB != 2 {
		goto fB
	}
	Fn4273(m, oB)
	a = m.M
	CC = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = oA
	CD = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if CD == CC {
		goto aL
	}
	Fn8563(m)
	a = m.M
aL:
	m.G0 = bX + 32
	oC = 20506804
fA:
	dg = b + 368
	aE = b + 184
	CE = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = 0
	CF = m.G0
	aF = CF - 64
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = oD
	oE = Fn1799(m, d, CE, aF+12)
	a = m.M
	if oE < oD {
		goto fC
	}
	if oE == 0 {
		goto aM
	}
	oF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(aE)+36))
	if uint32(e5) < 9 {
		goto fD
	}
	oG = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if oG != e5 {
		hM = oG
		goto fE
	}
	Fn8651(m, aE)
	a = m.M
	CG = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hM = CG
fE:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = hM + 1
	CH = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	*(*int32)(unsafe.Add(a, uint32(CH+hM<<2))) = oF
aM:
	v6 = 0
fF:
	*(*int64)(unsafe.Add(a, uint32(dg))) = v6
	m.G0 = aF + 64
	CO = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if CO == 0 {
		q = o
		goto b
	}
	OG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = OG
	OH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = OH
	OI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = OI
	OJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = OJ
	goto a
fG:
	Oy = *(*int64)(unsafe.Add(a, uint32(n)))
	Oz = *(*int64)(unsafe.Add(a, uint32(ms)))
	if Oy^7957695015192261990|(Oz^8097879461177749353) == 0 {
		goto fs
	}
	goto c
fH:
	On = *(*int64)(unsafe.Add(a, uint32(n)))
	Oo = *(*int64)(unsafe.Add(a, uint32(c1)))
	if On^7957695015192261990|(Oo^7955997335093079663) != 0 {
		goto c
	}
	df = b + 368
	aC = b + 184
	Cg = 20506712
	Ch = m.G0
	cv = Ch - 16
	m.G0 = cv
	Op = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(cv)+4)) = Op
	Ci = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cv + 15
	if Ci != 2 {
		goto fI
	}
	or = 20506724
fJ:
	m.G0 = cv + 16
	Ck = *(*int32)(unsafe.Add(a, uint32(or)))
	os = 0
	Cl = m.G0
	aD = Cl - 64
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = os
	ot = Fn1799(m, d, Ck, aD+12)
	a = m.M
	if ot < os {
		goto fK
	}
	if ot == 0 {
		goto aN
	}
	ou = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	if uint32(e2) < 9 {
		goto fL
	}
	ov = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if ov != e2 {
		hK = ov
		goto fM
	}
	Fn8651(m, aC)
	a = m.M
	Cm = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hK = Cm
fM:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = hK + 1
	Cn = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(Cn+hK<<2))) = ou
aN:
	v5 = 0
fN:
	*(*int64)(unsafe.Add(a, uint32(df))) = v5
	m.G0 = aD + 64
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if Cu == 0 {
		goto fl
	}
	Ou = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Ou
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Ov
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Ox
	goto a
fO:
	Ob = *(*int64)(unsafe.Add(a, uint32(n)))
	Oc = *(*int64)(unsafe.Add(a, uint32(n+7)))
	if Ob^7957695015192261990|(Oc^7310027630754016622) != 0 {
		goto c
	}
	BW = 0
	Od = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = Od
	BX = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if BX == 2 {
		oj = 20506692
		goto fP
	}
	BY = 20506688
	og = b + 448
	BZ = 0
	B0 = m.G0
	bW = B0 - 32
	m.G0 = bW
	oh = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = BZ
	oi = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+24)) = oi
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = oh
	B1 = *(*int32)(unsafe.Add(a, uint32(og)+8))
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = B1
	Oe = *(*int64)(unsafe.Add(a, uint32(og)))
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = Oe
	B2 = *(*int32)(unsafe.Add(a, _consts[50]))
	if B2 != 2 {
		goto fQ
	}
	Fn4273(m, oi)
	a = m.M
	B3 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = oh
	B4 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if B4 == B3 {
		goto aO
	}
	Fn8563(m)
	a = m.M
aO:
	m.G0 = bW + 32
	oj = 20506692
fP:
	de = b + 368
	aA = b + 184
	B5 = *(*int32)(unsafe.Add(a, uint32(oj)))
	ok = 0
	B6 = m.G0
	aB = B6 - 64
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = ok
	ol = Fn1799(m, d, B5, aB+12)
	a = m.M
	if ol < ok {
		goto fR
	}
	if ol == 0 {
		goto aP
	}
	om = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(aA)+36))
	if uint32(eZ) < 9 {
		goto fS
	}
	on = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if on != eZ {
		hI = on
		goto fT
	}
	Fn8651(m, aA)
	a = m.M
	B7 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hI = B7
fT:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = hI + 1
	B8 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(B8+hI<<2))) = om
aP:
	v4 = 0
fU:
	*(*int64)(unsafe.Add(a, uint32(de))) = v4
	m.G0 = aB + 64
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if Cf == 0 {
		goto fe
	}
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Ok
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Ol
	Om = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Om
	goto a
fV:
	N0 = *(*int64)(unsafe.Add(a, uint32(n)))
	N1 = *(*int64)(unsafe.Add(a, uint32(c1)))
	if N0^7234316424186785635|(N1^7236270204637766757) != 0 {
		goto fH
	}
	dd = b + 368
	ay = b + 184
	BJ = 20506664
	BK = m.G0
	cu = BK - 16
	m.G0 = cu
	N2 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(cu)+4)) = N2
	BL = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cu + 15
	if BL != 2 {
		goto fW
	}
	oa = 20506676
fX:
	m.G0 = cu + 16
	BN = *(*int32)(unsafe.Add(a, uint32(oa)))
	BO = m.G0
	az = BO - 48
	m.G0 = az
	Fn8649(m, az+8, d, BN)
	a = m.M
	BP = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if BP != 1 {
		goto fY
	}
	N3 = *(*int64)(unsafe.Add(a, uint32(az)+40))
	*(*int64)(unsafe.Add(a, uint32(dd)+32)) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(az)+32))
	*(*int64)(unsafe.Add(a, uint32(dd)+24)) = N4
	N5 = *(*int64)(unsafe.Add(a, uint32(az)+24))
	*(*int64)(unsafe.Add(a, uint32(dd)+16)) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = N6
	v3 = 1
fZ:
	*(*int64)(unsafe.Add(a, uint32(dd))) = v3
	m.G0 = az + 48
	BV = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if BV == 0 {
		q = o
		goto b
	}
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N7
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N9
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Oa
	goto a
f0:
	A5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if A5 != 1819042147 {
		goto c
	}
	A6 = 0
	NK = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = NK
	A7 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if A7 == 2 {
		nK = 20506644
		goto f1
	}
	A8 = 20506640
	nH = b + 368
	A9 = 0
	Ba = m.G0
	bV = Ba - 32
	m.G0 = bV
	nI = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = A9
	nJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+24)) = nJ
	*(*int32)(unsafe.Add(a, uint32(bV)+20)) = nI
	Bb = *(*int32)(unsafe.Add(a, uint32(nH)+8))
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = Bb
	NL = *(*int64)(unsafe.Add(a, uint32(nH)))
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = NL
	Bc = *(*int32)(unsafe.Add(a, _consts[54]))
	if Bc != 2 {
		goto f2
	}
	Fn4273(m, nJ)
	a = m.M
	Bd = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = nI
	Be = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if Be == Bd {
		goto aQ
	}
	Fn8563(m)
	a = m.M
aQ:
	m.G0 = bV + 32
	nK = 20506644
f1:
	P = b + 368
	eR = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = 0
	Bf = m.G0
	av = Bf - 64
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = nL
	nM = Fn1799(m, d, eR, av+12)
	a = m.M
	if nM < nL {
		goto f3
	}
	if nM == 0 {
		goto f4
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Bg
	hy = 0
aR:
	*(*int32)(unsafe.Add(a, uint32(P))) = hy
	m.G0 = av + 64
	Bk = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if Bk != 0 {
		goto dd
	}
	nR = *(*int32)(unsafe.Add(a, uint32(b)+372))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(eU) < 9 {
		goto f5
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if nS != eU {
		nW = nS
		goto aS
	}
	hz = b + 184
	Bl = m.G0
	da = Bl - 16
	m.G0 = da
	nT = *(*int32)(unsafe.Add(a, uint32(hz)+36))
	if uint32(nT) < 9 {
		nV = nT
		goto f6
	}
	nU = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	if nU < 0 {
		goto f7
	}
	nV = nU
f6:
	Fn8671(m, da+8, hz, int32(1)<<(uint(32-base.I32_clz(nV))%32))
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(da)+8))
	if hA == -1 {
		goto f8
	}
	if hA != 0 {
		goto f9
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	NE = *(*int64)(unsafe.Add(a, uint32(n)))
	NF = int64(*(*uint32)(unsafe.Add(a, uint32(ew))))
	if NE^8389754676633367137|(NF^863382899) != 0 {
		goto c
	}
	Fn8654(m, b+368, b+184, b+180)
	a = m.M
	A4 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if A4 == 0 {
		q = o
		goto b
	}
	NG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = NG
	NH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = NH
	NI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = NJ
	goto a
gb:
	No = *(*int64)(unsafe.Add(a, uint32(n)))
	Np = *(*int64)(unsafe.Add(a, uint32(lJ)))
	if No^8463439508957651310|(Np^7308339945078088805) != 0 {
		goto c
	}
	AO = 0
	Nq = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = Nq
	AP = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if AP == 2 {
		ny = 20506596
		goto gc
	}
	AQ = 20506592
	nv = b + 368
	AR = 0
	AS = m.G0
	bU = AS - 32
	m.G0 = bU
	nw = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = AR
	nx = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+24)) = nx
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = nw
	AT = *(*int32)(unsafe.Add(a, uint32(nv)+8))
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = AT
	Nr = *(*int64)(unsafe.Add(a, uint32(nv)))
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = Nr
	AU = *(*int32)(unsafe.Add(a, _consts[56]))
	if AU != 2 {
		goto gd
	}
	Fn4273(m, nx)
	a = m.M
	AV = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = nw
	AW = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if AW == AV {
		goto aT
	}
	Fn8563(m)
	a = m.M
aT:
	m.G0 = bU + 32
	ny = 20506596
gc:
	O = b + 368
	eN = *(*int32)(unsafe.Add(a, uint32(ny)))
	nz = 0
	AX = m.G0
	au = AX - 64
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = nz
	nA = Fn1799(m, d, eN, au+12)
	a = m.M
	if nA < nz {
		goto ge
	}
	if nA == 0 {
		goto gf
	}
	AY = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = AY
	hw = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(O))) = hw
	m.G0 = au + 64
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if A2 != 1 {
		goto gg
	}
	Nw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = Nw
	Nx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = Nx
	Ny = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = Ny
	Nz = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(E))) = Nz
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 1
y:
	A3 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if A3 == 0 {
		q = o
		goto b
	}
	NA = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = NA
	NB = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = NB
	NC = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = NC
	ND = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ND
	goto a
el:
	Nd = *(*int64)(unsafe.Add(a, uint32(n)))
	Ne = *(*int64)(unsafe.Add(a, uint32(c1)))
	if Nd^8314045561195225444|(Ne^8315740998662845281) != 0 {
		goto fV
	}
	bT = b + 368
	AE = 20506552
	AF = m.G0
	cs = AF - 16
	m.G0 = cs
	Nf = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(cs)+4)) = Nf
	AG = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cs + 15
	if AG != 2 {
		goto gh
	}
	nq = 20506564
gi:
	m.G0 = cs + 16
	AI = *(*int32)(unsafe.Add(a, uint32(nq)))
	nr = 0
	AJ = m.G0
	at = AJ - 64
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = nr
	ns = Fn1799(m, d, AI, at+12)
	a = m.M
	if ns < nr {
		goto gj
	}
	if ns == 0 {
		goto gk
	}
	eK = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn8657(m, bT, b+184, eK)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < nt {
		goto s
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = nu
	if nu != 0 {
		goto s
	}
	Fn2144(m, eK)
	a = m.M
s:
	m.G0 = at + 64
	AN = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if AN == 0 {
		goto e2
	}
	Nk = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Nk
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Nl
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Nm
	Nn = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Nn
	goto a
gl:
	M9 = *(*int64)(unsafe.Add(a, uint32(n)))
	np = n + 8
	Na = int64(*(*uint16)(unsafe.Add(a, uint32(np))))
	if M9^7594316253778375270|(Na^29795) == 0 {
		goto q
	}
	Nb = *(*int64)(unsafe.Add(a, uint32(n)))
	Nc = int64(*(*uint16)(unsafe.Add(a, uint32(np))))
	if Nb^7594244780875348340|(Nc^29795) == 0 {
		goto aa
	}
	goto c
gm:
	M7 = *(*int64)(unsafe.Add(a, uint32(n)))
	M8 = int64(*(*uint32)(unsafe.Add(a, uint32(ew))))
	if M7^7594807765187719021|(M8^1935961189) != 0 {
		goto ga
	}
	goto aa
aV:
	Ak = 0
	M1 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = M1
	Al = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if Al == 2 {
		nc = 20506500
		goto gn
	}
	Am = 20506496
	m9 = b + 368
	An = 0
	Ao = m.G0
	bS = Ao - 32
	m.G0 = bS
	na = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = An
	nb = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+24)) = nb
	*(*int32)(unsafe.Add(a, uint32(bS)+20)) = na
	Ap = *(*int32)(unsafe.Add(a, uint32(m9)+8))
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = Ap
	M2 = *(*int64)(unsafe.Add(a, uint32(m9)))
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = M2
	Aq = *(*int32)(unsafe.Add(a, _consts[60]))
	if Aq != 2 {
		goto gp
	}
	Fn4273(m, nb)
	a = m.M
	Ar = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = na
	As = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if As == Ar {
		goto aW
	}
	Fn8563(m)
	a = m.M
aW:
	m.G0 = bS + 32
	nc = 20506500
gn:
	N = b + 368
	eG = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = 0
	At = m.G0
	as = At - 64
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = nd
	ne = Fn1799(m, d, eG, as+12)
	a = m.M
	if ne < nd {
		goto gq
	}
	if ne == 0 {
		goto gr
	}
	Au = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = Au
	hs = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(N))) = hs
	m.G0 = as + 64
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if Ay != 0 {
		goto eW
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+372))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(eJ) < 9 {
		goto eX
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if nk != eJ {
		no = nk
		goto aY
	}
	ht = b + 184
	Az = m.G0
	c9 = Az - 16
	m.G0 = c9
	nl = *(*int32)(unsafe.Add(a, uint32(ht)+36))
	if uint32(nl) < 9 {
		nn = nl
		goto gs
	}
	nm = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	if nm < 0 {
		goto gt
	}
	nn = nm
gs:
	Fn8671(m, c9+8, ht, int32(1)<<(uint(32-base.I32_clz(nn))%32))
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	if hu == -1 {
		goto gu
	}
	if hu != 0 {
		goto gv
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	if ej != 8 {
		hq = bn
		m7 = ej
		m8 = s
		goto aZ
	}
	ho = b + 184
	Af = m.G0
	c8 = Af - 16
	m.G0 = c8
	m4 = *(*int32)(unsafe.Add(a, uint32(ho)+36))
	if uint32(m4) < 9 {
		m6 = m4
		goto gw
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	if m5 < 0 {
		goto gx
	}
	m6 = m5
gw:
	Fn8671(m, c8+8, ho, int32(1)<<(uint(32-base.I32_clz(m6))%32))
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if hp == -1 {
		goto gy
	}
	if hp != 0 {
		goto gz
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	switch lr + -3 {
	case 0:
		goto gA
	case 1:
		goto gB
	case 2:
		goto gC
	default:
		goto c
	case 4:
		goto gD
	case 6:
		goto gE
	case 7:
		goto gl
	case 8:
		goto gF
	case 9:
		goto gG
	case 10:
		goto gH
	case 12:
		goto fO
	}
en:
	Fn8670(m, xV, bN+8)
	a = m.M
	goto av
gI:
	lC = 4
	Fn8571(m, lC, lC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gJ:
	Fn8570(m, eh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	lz = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < lz {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = lz + 1
gK:
	gZ = Fn12722(m, 4)
	a = m.M
	if gZ == 0 {
		goto gI
	}
	lA = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+36)) = uint8(lA)
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = gZ
	lB = 1
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = lB
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(lA)
	*(*int32)(unsafe.Add(a, uint32(gZ))) = eg
	g0 = lB
	goto aw
eo:
	eh = Fn4125(m)
	a = m.M
	if eh == 0 {
		goto gL
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	x5 = *(*int32)(unsafe.Add(a, _consts[26]))
	if x5 == 2 {
		goto gM
	}
	Fn8564(m, ak+63)
	a = m.M
gM:
	x6 = *(*int32)(unsafe.Add(a, _consts[27]))
	if x4 == x6 {
		goto gJ
	}
	Fn8565(m, ak+24, eh)
	a = m.M
gN:
	ei = ak + 24
	LC = *(*int64)(unsafe.Add(a, uint32(ei)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = LC
	LD = *(*int64)(unsafe.Add(a, uint32(ei)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = LD
	LE = *(*int64)(unsafe.Add(a, uint32(ei)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = LE
	LF = *(*int64)(unsafe.Add(a, uint32(ei)))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = LF
	g0 = 1
	goto aw
gL:
	Fn8566(m, ak+24)
	a = m.M
	goto gN
ax:
	yb = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(yb+lI<<2))) = lD
	yc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = yc + 1
	goto aV
gO:
	ya = *(*int32)(unsafe.Add(a, uint32(b)+188))
	lI = ya
	goto ax
ev:
	x9 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	Fn8571(m, g2, x9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	m.G0 = c2 + 16
	goto gO
gH:
	MN = *(*int64)(unsafe.Add(a, uint32(n)))
	ms = n + 5
	MO = *(*int64)(unsafe.Add(a, uint32(ms)))
	if MN^8299415510143492460|(MO^8386662871394889074) != 0 {
		goto fG
	}
	zw = 0
	MP = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = MP
	zx = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if zx == 2 {
		mw = 20506436
		goto gP
	}
	zy = 20506432
	mt = b + 368
	zz = 0
	zA = m.G0
	bQ = zA - 32
	m.G0 = bQ
	mu = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = zz
	mv = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+24)) = mv
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = mu
	zB = *(*int32)(unsafe.Add(a, uint32(mt)+8))
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = zB
	MQ = *(*int64)(unsafe.Add(a, uint32(mt)))
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = MQ
	zC = *(*int32)(unsafe.Add(a, _consts[62]))
	if zC != 2 {
		goto gQ
	}
	Fn4273(m, mv)
	a = m.M
	zD = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = mu
	zE = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if zE == zD {
		goto a0
	}
	Fn8563(m)
	a = m.M
a0:
	m.G0 = bQ + 32
	mw = 20506436
gP:
	K = b + 368
	ey = *(*int32)(unsafe.Add(a, uint32(mw)))
	mx = 0
	zF = m.G0
	aq = zF - 64
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = mx
	my = Fn1799(m, d, ey, aq+12)
	a = m.M
	if my < mx {
		goto gR
	}
	if my == 0 {
		goto gS
	}
	zG = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = zG
	he = 0
a1:
	*(*int32)(unsafe.Add(a, uint32(K))) = he
	m.G0 = aq + 64
	zK = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if zK != 0 {
		goto eV
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+372))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(eB) < 9 {
		goto gT
	}
	mE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if mE != eB {
		mI = mE
		goto a2
	}
	hf = b + 184
	zL = m.G0
	c5 = zL - 16
	m.G0 = c5
	mF = *(*int32)(unsafe.Add(a, uint32(hf)+36))
	if uint32(mF) < 9 {
		mH = mF
		goto gU
	}
	mG = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	if mG < 0 {
		goto gV
	}
	mH = mG
gU:
	Fn8671(m, c5+8, hf, int32(1)<<(uint(32-base.I32_clz(mH))%32))
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if hg == -1 {
		goto gW
	}
	if hg != 0 {
		goto gX
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	zm = *(*int32)(unsafe.Add(a, uint32(n)))
	zn = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if zm^1767991395|(zn^110) != 0 {
		goto c
	}
	cq = b + 368
	zo = 20506408
	zp = m.G0
	cr = zp - 16
	m.G0 = cr
	ME = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(cr)+4)) = ME
	zq = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cr + 15
	if zq != 2 {
		goto gZ
	}
	mp = 20506420
g0:
	m.G0 = cr + 16
	zs = *(*int32)(unsafe.Add(a, uint32(mp)))
	zt = m.G0
	ap = zt - 48
	m.G0 = ap
	Fn8649(m, ap+8, d, zs)
	a = m.M
	zu = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if zu != 1 {
		goto g1
	}
	MF = *(*int64)(unsafe.Add(a, uint32(ap)+40))
	*(*int64)(unsafe.Add(a, uint32(cq)+32)) = MF
	MG = *(*int64)(unsafe.Add(a, uint32(ap)+32))
	*(*int64)(unsafe.Add(a, uint32(cq)+24)) = MG
	MH = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(cq)+16)) = MH
	MI = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = MI
	*(*int64)(unsafe.Add(a, uint32(cq))) = 1
z:
	m.G0 = ap + 48
	zv = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if zv == 0 {
		q = o
		goto b
	}
	MJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = MJ
	MK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = MK
	ML = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ML
	MM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = MM
	goto a
gG:
	Mv = *(*int64)(unsafe.Add(a, uint32(n)))
	ew = n + 8
	Mw = int64(*(*uint32)(unsafe.Add(a, uint32(ew))))
	if Mv^3270850771379581551|(Mw^1952672100) == 0 {
		goto q
	}
	Mx = *(*int64)(unsafe.Add(a, uint32(n)))
	My = int64(*(*uint32)(unsafe.Add(a, uint32(ew))))
	if Mx^8443515263078850932|(My^1852795246) != 0 {
		goto gm
	}
	zg = 20506392
	zh = m.G0
	cp = zh - 16
	m.G0 = cp
	Mz = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(cp)+4)) = Mz
	zi = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cp + 15
	if zi != 2 {
		goto g2
	}
	mo = 20506404
g3:
	m.G0 = cp + 16
	zk = *(*int32)(unsafe.Add(a, uint32(mo)))
	Fn8656(m, b+368, b+184, d, zk)
	a = m.M
	zl = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if zl == 0 {
		q = o
		goto b
	}
	MA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = MA
	MB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = MB
	MC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = MC
	MD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = MD
	goto a
g4:
	y4 = *(*int32)(unsafe.Add(a, uint32(n)))
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if y4^1869180533|(y5^110) != 0 {
		goto gY
	}
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mg
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = mg
	J = b + 368
	y6 = 20506376
	y7 = m.G0
	co = y7 - 16
	m.G0 = co
	Mm = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(co)+4)) = Mm
	y8 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(co))) = co + 15
	if y8 != 2 {
		goto g5
	}
	mh = 20506388
g6:
	m.G0 = co + 16
	et = *(*int32)(unsafe.Add(a, uint32(mh)))
	mi = 0
	za = m.G0
	ao = za - 64
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = mi
	mj = Fn1799(m, d, et, ao+12)
	a = m.M
	if mj < mi {
		goto g7
	}
	if mj == 0 {
		goto g8
	}
	zb = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = zb
	hc = 0
a3:
	*(*int32)(unsafe.Add(a, uint32(J))) = hc
	m.G0 = ao + 64
	zf = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if zf == 0 {
		goto eO
	}
	Mr = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Mr
	Ms = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Ms
	Mt = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Mt
	Mu = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Mu
	goto r
gD:
	y2 = *(*int32)(unsafe.Add(a, uint32(n)))
	y3 = *(*int32)(unsafe.Add(a, uint32(n+3)))
	if y2^1853189987|(y3^1919251566) == 0 {
		goto q
	}
	goto c
g9:
	y1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if y1 != 1952672100 {
		goto f0
	}
	goto q
gC:
	yN = *(*int32)(unsafe.Add(a, uint32(n)))
	ep = n + 4
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if yN^1970365796|(yO^101) == 0 {
		goto j
	}
	yP = *(*int32)(unsafe.Add(a, uint32(n)))
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if yP^1819309428|(yQ^101) != 0 {
		goto g4
	}
	bP = b + 368
	yR = 20506328
	yS = m.G0
	cn = yS - 16
	m.G0 = cn
	Md = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(cn)+4)) = Md
	yT = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cn + 15
	if yT != 2 {
		goto ha
	}
	mb = 20506340
hb:
	m.G0 = cn + 16
	yV = *(*int32)(unsafe.Add(a, uint32(mb)))
	mc = 0
	yW = m.G0
	an = yW - 64
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = mc
	md = Fn1799(m, d, yV, an+12)
	a = m.M
	if md < mc {
		goto hc
	}
	if md == 0 {
		goto hd
	}
	eq = *(*int32)(unsafe.Add(a, uint32(an)+12))
	Fn8657(m, bP, b+184, eq)
	a = m.M
	me = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < me {
		goto t
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = mf
	if mf != 0 {
		goto t
	}
	Fn2144(m, eq)
	a = m.M
t:
	m.G0 = an + 64
	y0 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if y0 == 0 {
		q = o
		goto b
	}
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Mi
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Mj
	Mk = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Mk
	Ml = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Ml
	goto a
gE:
	LY = *(*int64)(unsafe.Add(a, uint32(n)))
	ha = n + 8
	LZ = int64(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if LY^7310308002277323366|(LZ^116) == 0 {
		goto j
	}
	L0 = *(*int64)(unsafe.Add(a, uint32(n)))
	L3 = int64(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if L0^8031151179464336743|(L3^114) == 0 {
		goto j
	}
	L4 = *(*int64)(unsafe.Add(a, uint32(n)))
	L5 = int64(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if L4^8389754676633367137|(L5^115) != 0 {
		goto c
	}
	Fn8654(m, b+368, b+184, b+180)
	a = m.M
	yM = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if yM == 0 {
		goto e6
	}
	L9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L9
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Ma
	Mb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Mb
	Mc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Mc
	goto a
gA:
	yK = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if (yK^25971|(yL^116))&65535 == 0 {
		goto j
	}
	goto c
gB:
	yJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if yJ != 1953720684 {
		goto g9
	}
	goto j
gF:
	LG = *(*int64)(unsafe.Add(a, uint32(n)))
	lJ = n + 3
	LH = *(*int64)(unsafe.Add(a, uint32(lJ)))
	if LG^7598814394216506724|(LH^8317708060515200617) != 0 {
		goto gb
	}
	yd = 0
	LI = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = LI
	ye = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if ye == 2 {
		lN = 20506308
		goto he
	}
	yf = 20506304
	lK = b + 368
	yg = 0
	yh = m.G0
	bO = yh - 32
	m.G0 = bO
	lL = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = yg
	lM = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+24)) = lM
	*(*int32)(unsafe.Add(a, uint32(bO)+20)) = lL
	yi = *(*int32)(unsafe.Add(a, uint32(lK)+8))
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = yi
	LJ = *(*int64)(unsafe.Add(a, uint32(lK)))
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = LJ
	yj = *(*int32)(unsafe.Add(a, _consts[72]))
	if yj != 2 {
		goto hf
	}
	Fn4273(m, lM)
	a = m.M
	yk = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = lL
	yl = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if yl == yk {
		goto a4
	}
	Fn8563(m)
	a = m.M
a4:
	m.G0 = bO + 32
	lN = 20506308
he:
	I = b + 368
	ek = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = 0
	ym = m.G0
	al = ym - 64
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = lO
	lP = Fn1799(m, d, ek, al+12)
	a = m.M
	if lP < lO {
		goto hg
	}
	if lP == 0 {
		goto hh
	}
	yn = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = yn
	g4 = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(I))) = g4
	m.G0 = al + 64
	yr = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if yr != 0 {
		goto c6
	}
	lU = *(*int32)(unsafe.Add(a, uint32(b)+372))
	en = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(en) < 9 {
		goto hi
	}
	lV = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if lV != en {
		lZ = lV
		goto a6
	}
	g5 = b + 184
	ys = m.G0
	c3 = ys - 16
	m.G0 = c3
	lW = *(*int32)(unsafe.Add(a, uint32(g5)+36))
	if uint32(lW) < 9 {
		lY = lW
		goto hj
	}
	lX = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	if lX < 0 {
		goto hk
	}
	lY = lX
hj:
	Fn8671(m, c3+8, g5, int32(1)<<(uint(32-base.I32_clz(lY))%32))
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if g6 == -1 {
		goto hl
	}
	if g6 != 0 {
		goto hm
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	Fn8670(m, yf, bO+8)
	a = m.M
	goto a4
hn:
	lT = 4
	Fn8571(m, lT, lT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	Fn8570(m, el)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hh:
	lQ = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < lQ {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = lQ + 1
hp:
	g3 = Fn12722(m, 4)
	a = m.M
	if g3 == 0 {
		goto hn
	}
	lR = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+36)) = uint8(lR)
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = g3
	lS = 1
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = lS
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(lR)
	*(*int32)(unsafe.Add(a, uint32(g3))) = ek
	g4 = lS
	goto a5
hg:
	el = Fn4125(m)
	a = m.M
	if el == 0 {
		goto hq
	}
	yo = *(*int32)(unsafe.Add(a, uint32(el)+4))
	yp = *(*int32)(unsafe.Add(a, _consts[26]))
	if yp == 2 {
		goto hr
	}
	Fn8564(m, al+63)
	a = m.M
hr:
	yq = *(*int32)(unsafe.Add(a, _consts[27]))
	if yo == yq {
		goto ho
	}
	Fn8565(m, al+24, el)
	a = m.M
hs:
	em = al + 24
	LK = *(*int64)(unsafe.Add(a, uint32(em)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = LK
	LL = *(*int64)(unsafe.Add(a, uint32(em)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = LL
	LM = *(*int64)(unsafe.Add(a, uint32(em)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = LM
	LN = *(*int64)(unsafe.Add(a, uint32(em)))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = LN
	g4 = 1
	goto a5
hq:
	Fn8566(m, al+24)
	a = m.M
	goto hs
a7:
	cl = b + 368
	yC = 20506472
	yD = m.G0
	cm = yD - 16
	m.G0 = cm
	LO = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(cm)+4)) = LO
	yE = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cm + 15
	if yE != 2 {
		goto ht
	}
	l8 = 20506484
hu:
	m.G0 = cm + 16
	yG = *(*int32)(unsafe.Add(a, uint32(l8)))
	yH = m.G0
	am = yH - 48
	m.G0 = am
	Fn8649(m, am+8, d, yG)
	a = m.M
	yI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if yI != 1 {
		goto hv
	}
	LP = *(*int64)(unsafe.Add(a, uint32(am)+40))
	*(*int64)(unsafe.Add(a, uint32(cl)+32)) = LP
	LQ = *(*int64)(unsafe.Add(a, uint32(am)+32))
	*(*int64)(unsafe.Add(a, uint32(cl)+24)) = LQ
	LR = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(cl)+16)) = LR
	LS = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = LS
	*(*int64)(unsafe.Add(a, uint32(cl))) = 1
A:
	m.G0 = am + 48
	LT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if LT != 1 {
		q = o
		goto b
	}
	LU = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = LU
	LV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = LV
	LW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = LW
	LX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = LX
	goto a
hi:
	if en != 8 {
		g9 = bn
		l6 = en
		l7 = s
		goto a8
	}
	g7 = b + 184
	yx = m.G0
	c4 = yx - 16
	m.G0 = c4
	l3 = *(*int32)(unsafe.Add(a, uint32(g7)+36))
	if uint32(l3) < 9 {
		l5 = l3
		goto hw
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	if l4 < 0 {
		goto hx
	}
	l5 = l4
hw:
	Fn8671(m, c4+8, g7, int32(1)<<(uint(32-base.I32_clz(l5))%32))
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if g8 == -1 {
		goto hy
	}
	if g8 != 0 {
		goto hz
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	yv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(yv+lZ<<2))) = lU
	yw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = yw + 1
	goto a7
hA:
	yu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	lZ = yu
	goto a6
hm:
	yt = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	Fn8571(m, g6, yt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hk:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	m.G0 = c3 + 16
	goto hA
a8:
	*(*int32)(unsafe.Add(a, uint32(l7+l6<<2))) = lU
	yB = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = yB + 1
	goto a7
hB:
	yz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	yA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	g9 = s
	l6 = yz
	l7 = yA
	goto a8
hz:
	yy = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	Fn8571(m, g8, yy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hx:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hy:
	m.G0 = c4 + 16
	goto hB
ht:
	yF = Fn8648(m, 20506480, cm)
	a = m.M
	l8 = yF
	goto hu
hv:
	eo = *(*int32)(unsafe.Add(a, uint32(am)+12))
	Fn8657(m, cl, b+184, eo)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < l9 {
		goto A
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = ma
	if ma != 0 {
		goto A
	}
	Fn2144(m, eo)
	a = m.M
	goto A
ha:
	yU = Fn8648(m, 20506336, cn)
	a = m.M
	mb = yU
	goto hb
hC:
	Fn8570(m, er)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hd:
	*(*int64)(unsafe.Add(a, uint32(bP))) = 0
	goto t
hc:
	er = Fn4125(m)
	a = m.M
	if er == 0 {
		goto hD
	}
	yX = *(*int32)(unsafe.Add(a, uint32(er)+4))
	yY = *(*int32)(unsafe.Add(a, _consts[26]))
	if yY == 2 {
		goto hE
	}
	Fn8564(m, an+63)
	a = m.M
hE:
	yZ = *(*int32)(unsafe.Add(a, _consts[27]))
	if yX == yZ {
		goto hC
	}
	Fn8565(m, an+24, er)
	a = m.M
hF:
	*(*int64)(unsafe.Add(a, uint32(bP))) = 1
	es = an + 24
	Me = *(*int64)(unsafe.Add(a, uint32(es)+24))
	*(*int64)(unsafe.Add(a, uint32(bP)+32)) = Me
	Mf = *(*int64)(unsafe.Add(a, uint32(es)+16))
	*(*int64)(unsafe.Add(a, uint32(bP)+24)) = Mf
	Mg = *(*int64)(unsafe.Add(a, uint32(es)+8))
	*(*int64)(unsafe.Add(a, uint32(bP)+16)) = Mg
	Mh = *(*int64)(unsafe.Add(a, uint32(es)))
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = Mh
	goto t
hD:
	Fn8566(m, an+24)
	a = m.M
	goto hF
g5:
	y9 = Fn8648(m, 20506384, co)
	a = m.M
	mh = y9
	goto g6
hG:
	mn = 4
	Fn8571(m, mn, mn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hH:
	Fn8570(m, eu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g8:
	mk = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < mk {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = mk + 1
hI:
	hb = Fn12722(m, 4)
	a = m.M
	if hb == 0 {
		goto hG
	}
	ml = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+36)) = uint8(ml)
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = hb
	mm = 1
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = mm
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(ml)
	*(*int32)(unsafe.Add(a, uint32(hb))) = et
	hc = mm
	goto a3
g7:
	eu = Fn4125(m)
	a = m.M
	if eu == 0 {
		goto hJ
	}
	zc = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	zd = *(*int32)(unsafe.Add(a, _consts[26]))
	if zd == 2 {
		goto hK
	}
	Fn8564(m, ao+63)
	a = m.M
hK:
	ze = *(*int32)(unsafe.Add(a, _consts[27]))
	if zc == ze {
		goto hH
	}
	Fn8565(m, ao+24, eu)
	a = m.M
hL:
	ev = ao + 24
	Mn = *(*int64)(unsafe.Add(a, uint32(ev)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = Mn
	Mo = *(*int64)(unsafe.Add(a, uint32(ev)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = Mo
	Mp = *(*int64)(unsafe.Add(a, uint32(ev)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = Mp
	Mq = *(*int64)(unsafe.Add(a, uint32(ev)))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = Mq
	hc = 1
	goto a3
hJ:
	Fn8566(m, ao+24)
	a = m.M
	goto hL
g2:
	zj = Fn8648(m, 20506400, cp)
	a = m.M
	mo = zj
	goto g3
gZ:
	zr = Fn8648(m, 20506416, cr)
	a = m.M
	mp = zr
	goto g0
g1:
	ex = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	Fn8657(m, cq, b+184, ex)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < mq {
		goto z
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = mr
	if mr != 0 {
		goto z
	}
	Fn2144(m, ex)
	a = m.M
	goto z
gQ:
	Fn8670(m, zy, bQ+8)
	a = m.M
	goto a0
hM:
	mC = 4
	Fn8571(m, mC, mC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hN:
	Fn8570(m, ez)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gS:
	mz = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < mz {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = mz + 1
hO:
	hd = Fn12722(m, 4)
	a = m.M
	if hd == 0 {
		goto hM
	}
	mA = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+36)) = uint8(mA)
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = hd
	mB = 1
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = mB
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(mA)
	*(*int32)(unsafe.Add(a, uint32(hd))) = ey
	he = mB
	goto a1
gR:
	ez = Fn4125(m)
	a = m.M
	if ez == 0 {
		goto hP
	}
	zH = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	zI = *(*int32)(unsafe.Add(a, _consts[26]))
	if zI == 2 {
		goto hQ
	}
	Fn8564(m, aq+63)
	a = m.M
hQ:
	zJ = *(*int32)(unsafe.Add(a, _consts[27]))
	if zH == zJ {
		goto hN
	}
	Fn8565(m, aq+24, ez)
	a = m.M
hR:
	eA = aq + 24
	MR = *(*int64)(unsafe.Add(a, uint32(eA)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = MR
	MS = *(*int64)(unsafe.Add(a, uint32(eA)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = MS
	MT = *(*int64)(unsafe.Add(a, uint32(eA)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = MT
	MU = *(*int64)(unsafe.Add(a, uint32(eA)))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = MU
	he = 1
	goto a1
hP:
	Fn8566(m, aq+24)
	a = m.M
	goto hR
a9:
	zV = 0
	MV = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = MV
	zW = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if zW == 2 {
		mR = 20506452
		goto hS
	}
	zX = 20506448
	mO = b + 368
	zY = 0
	zZ = m.G0
	bR = zZ - 32
	m.G0 = bR
	mP = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = zY
	mQ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+24)) = mQ
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = mP
	z0 = *(*int32)(unsafe.Add(a, uint32(mO)+8))
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = z0
	MW = *(*int64)(unsafe.Add(a, uint32(mO)))
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = MW
	z1 = *(*int32)(unsafe.Add(a, _consts[76]))
	if z1 != 2 {
		goto hT
	}
	Fn4273(m, mQ)
	a = m.M
	z2 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = mP
	z3 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if z3 == z2 {
		goto ba
	}
	Fn8563(m)
	a = m.M
ba:
	m.G0 = bR + 32
	mR = 20506452
hS:
	L = b + 368
	eC = *(*int32)(unsafe.Add(a, uint32(mR)))
	mS = 0
	z4 = m.G0
	ar = z4 - 64
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = mS
	mT = Fn1799(m, d, eC, ar+12)
	a = m.M
	if mT < mS {
		goto hU
	}
	if mT == 0 {
		goto hV
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = z5
	hl = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(L))) = hl
	m.G0 = ar + 64
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if z9 != 0 {
		goto eP
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+372))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(eF) < 9 {
		goto eQ
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if mZ != eF {
		m3 = mZ
		goto bc
	}
	hm = b + 184
	Aa = m.G0
	c7 = Aa - 16
	m.G0 = c7
	m0 = *(*int32)(unsafe.Add(a, uint32(hm)+36))
	if uint32(m0) < 9 {
		m2 = m0
		goto hW
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	if m1 < 0 {
		goto hX
	}
	m2 = m1
hW:
	Fn8671(m, c7+8, hm, int32(1)<<(uint(32-base.I32_clz(m2))%32))
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if hn == -1 {
		goto hY
	}
	if hn != 0 {
		goto hZ
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gT:
	if eB != 8 {
		hj = bn
		mM = eB
		mN = s
		goto bd
	}
	hh = b + 184
	zQ = m.G0
	c6 = zQ - 16
	m.G0 = c6
	mJ = *(*int32)(unsafe.Add(a, uint32(hh)+36))
	if uint32(mJ) < 9 {
		mL = mJ
		goto h0
	}
	mK = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	if mK < 0 {
		goto h1
	}
	mL = mK
h0:
	Fn8671(m, c6+8, hh, int32(1)<<(uint(32-base.I32_clz(mL))%32))
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if hi == -1 {
		goto h2
	}
	if hi != 0 {
		goto h3
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	zO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(zO+mI<<2))) = mD
	zP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = zP + 1
	goto a9
h4:
	zN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	mI = zN
	goto a2
gX:
	zM = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	Fn8571(m, hg, zM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gV:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gW:
	m.G0 = c5 + 16
	goto h4
bd:
	*(*int32)(unsafe.Add(a, uint32(mN+mM<<2))) = mD
	zU = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = zU + 1
	goto a9
h5:
	zS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	zT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	hj = s
	mM = zS
	mN = zT
	goto bd
h3:
	zR = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	Fn8571(m, hi, zR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h1:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h2:
	m.G0 = c6 + 16
	goto h5
hT:
	Fn8670(m, zX, bR+8)
	a = m.M
	goto ba
h6:
	mX = 4
	Fn8571(m, mX, mX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h7:
	Fn8570(m, eD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hV:
	mU = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < mU {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = mU + 1
h8:
	hk = Fn12722(m, 4)
	a = m.M
	if hk == 0 {
		goto h6
	}
	mV = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+36)) = uint8(mV)
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = hk
	mW = 1
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = mW
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(mV)
	*(*int32)(unsafe.Add(a, uint32(hk))) = eC
	hl = mW
	goto bb
hU:
	eD = Fn4125(m)
	a = m.M
	if eD == 0 {
		goto h9
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	z7 = *(*int32)(unsafe.Add(a, _consts[26]))
	if z7 == 2 {
		goto ia
	}
	Fn8564(m, ar+63)
	a = m.M
ia:
	z8 = *(*int32)(unsafe.Add(a, _consts[27]))
	if z6 == z8 {
		goto h7
	}
	Fn8565(m, ar+24, eD)
	a = m.M
ib:
	eE = ar + 24
	MX = *(*int64)(unsafe.Add(a, uint32(eE)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = MX
	MY = *(*int64)(unsafe.Add(a, uint32(eE)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = MY
	MZ = *(*int64)(unsafe.Add(a, uint32(eE)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = MZ
	M0 = *(*int64)(unsafe.Add(a, uint32(eE)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = M0
	hl = 1
	goto bb
h9:
	Fn8566(m, ar+24)
	a = m.M
	goto ib
bc:
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(Ad+m3<<2))) = mY
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Ae + 1
	q = o
	goto b
ic:
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+188))
	m3 = Ac
	goto bc
hZ:
	Ab = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	Fn8571(m, hn, Ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hX:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hY:
	m.G0 = c7 + 16
	goto ic
aZ:
	*(*int32)(unsafe.Add(a, uint32(m8+m7<<2))) = lD
	Aj = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = Aj + 1
	goto aV
id:
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+192))
	hq = s
	m7 = Ah
	m8 = Ai
	goto aZ
gz:
	Ag = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	Fn8571(m, hp, Ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gy:
	m.G0 = c8 + 16
	goto id
gp:
	Fn8670(m, Am, bS+8)
	a = m.M
	goto aW
ie:
	ni = 4
	Fn8571(m, ni, ni)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ig:
	Fn8570(m, eH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	nf = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < nf {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = nf + 1
ih:
	hr = Fn12722(m, 4)
	a = m.M
	if hr == 0 {
		goto ie
	}
	ng = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+36)) = uint8(ng)
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = hr
	nh = 1
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = nh
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(ng)
	*(*int32)(unsafe.Add(a, uint32(hr))) = eG
	hs = nh
	goto aX
gq:
	eH = Fn4125(m)
	a = m.M
	if eH == 0 {
		goto ii
	}
	Av = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	Aw = *(*int32)(unsafe.Add(a, _consts[26]))
	if Aw == 2 {
		goto ij
	}
	Fn8564(m, as+63)
	a = m.M
ij:
	Ax = *(*int32)(unsafe.Add(a, _consts[27]))
	if Av == Ax {
		goto ig
	}
	Fn8565(m, as+24, eH)
	a = m.M
ik:
	eI = as + 24
	M3 = *(*int64)(unsafe.Add(a, uint32(eI)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = M3
	M4 = *(*int64)(unsafe.Add(a, uint32(eI)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = M4
	M5 = *(*int64)(unsafe.Add(a, uint32(eI)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = M5
	M6 = *(*int64)(unsafe.Add(a, uint32(eI)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = M6
	hs = 1
	goto aX
ii:
	Fn8566(m, as+24)
	a = m.M
	goto ik
aY:
	AC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(AC+no<<2))) = nj
	AD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = AD + 1
	q = o
	goto b
il:
	AB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	no = AB
	goto aY
gv:
	AA = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	Fn8571(m, hu, AA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	m.G0 = c9 + 16
	goto il
gh:
	AH = Fn8648(m, 20506560, cs)
	a = m.M
	nq = AH
	goto gi
im:
	Fn8570(m, eL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gk:
	*(*int64)(unsafe.Add(a, uint32(bT))) = 0
	goto s
gj:
	eL = Fn4125(m)
	a = m.M
	if eL == 0 {
		goto in
	}
	AK = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	AL = *(*int32)(unsafe.Add(a, _consts[26]))
	if AL == 2 {
		goto io
	}
	Fn8564(m, at+63)
	a = m.M
io:
	AM = *(*int32)(unsafe.Add(a, _consts[27]))
	if AK == AM {
		goto im
	}
	Fn8565(m, at+24, eL)
	a = m.M
ip:
	*(*int64)(unsafe.Add(a, uint32(bT))) = 1
	eM = at + 24
	Ng = *(*int64)(unsafe.Add(a, uint32(eM)+24))
	*(*int64)(unsafe.Add(a, uint32(bT)+32)) = Ng
	Nh = *(*int64)(unsafe.Add(a, uint32(eM)+16))
	*(*int64)(unsafe.Add(a, uint32(bT)+24)) = Nh
	Ni = *(*int64)(unsafe.Add(a, uint32(eM)+8))
	*(*int64)(unsafe.Add(a, uint32(bT)+16)) = Ni
	Nj = *(*int64)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = Nj
	goto s
in:
	Fn8566(m, at+24)
	a = m.M
	goto ip
gd:
	Fn8670(m, AQ, bU+8)
	a = m.M
	goto aT
iq:
	nE = 4
	Fn8571(m, nE, nE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ir:
	Fn8570(m, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gf:
	nB = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < nB {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = nB + 1
is:
	hv = Fn12722(m, 4)
	a = m.M
	if hv == 0 {
		goto iq
	}
	nC = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+36)) = uint8(nC)
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = hv
	nD = 1
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = nD
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(nC)
	*(*int32)(unsafe.Add(a, uint32(hv))) = eN
	hw = nD
	goto aU
ge:
	eO = Fn4125(m)
	a = m.M
	if eO == 0 {
		goto it
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	A0 = *(*int32)(unsafe.Add(a, _consts[26]))
	if A0 == 2 {
		goto iu
	}
	Fn8564(m, au+63)
	a = m.M
iu:
	A1 = *(*int32)(unsafe.Add(a, _consts[27]))
	if AZ == A1 {
		goto ir
	}
	Fn8565(m, au+24, eO)
	a = m.M
iv:
	eP = au + 24
	Ns = *(*int64)(unsafe.Add(a, uint32(eP)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = Ns
	Nt = *(*int64)(unsafe.Add(a, uint32(eP)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = Nt
	Nu = *(*int64)(unsafe.Add(a, uint32(eP)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = Nu
	Nv = *(*int64)(unsafe.Add(a, uint32(eP)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = Nv
	hw = 1
	goto aU
it:
	Fn8566(m, au+24)
	a = m.M
	goto iv
gg:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn8657(m, b+448, b+184, eQ)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < nF {
		goto y
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = nG
	if nG != 0 {
		goto y
	}
	Fn2144(m, eQ)
	a = m.M
	goto y
f2:
	Fn8670(m, A8, bV+8)
	a = m.M
	goto aQ
iw:
	nQ = 4
	Fn8571(m, nQ, nQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ix:
	Fn8570(m, eS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f4:
	nN = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < nN {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = nN + 1
iy:
	hx = Fn12722(m, 4)
	a = m.M
	if hx == 0 {
		goto iw
	}
	nO = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+36)) = uint8(nO)
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = hx
	nP = 1
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = nP
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(nO)
	*(*int32)(unsafe.Add(a, uint32(hx))) = eR
	hy = nP
	goto aR
f3:
	eS = Fn4125(m)
	a = m.M
	if eS == 0 {
		goto iz
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	Bi = *(*int32)(unsafe.Add(a, _consts[26]))
	if Bi == 2 {
		goto iA
	}
	Fn8564(m, av+63)
	a = m.M
iA:
	Bj = *(*int32)(unsafe.Add(a, _consts[27]))
	if Bh == Bj {
		goto ix
	}
	Fn8565(m, av+24, eS)
	a = m.M
iB:
	eT = av + 24
	NM = *(*int64)(unsafe.Add(a, uint32(eT)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = NM
	NN = *(*int64)(unsafe.Add(a, uint32(eT)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = NN
	NO = *(*int64)(unsafe.Add(a, uint32(eT)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = NP
	hy = 1
	goto aR
iz:
	Fn8566(m, av+24)
	a = m.M
	goto iB
be:
	dc = b + 368
	aw = b + 184
	Bv = 20506648
	Bw = m.G0
	ct = Bw - 16
	m.G0 = ct
	NQ = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(ct)+4)) = NQ
	Bx = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(ct))) = ct + 15
	if Bx != 2 {
		goto iC
	}
	n2 = 20506660
iD:
	m.G0 = ct + 16
	Bz = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = 0
	BA = m.G0
	ax = BA - 64
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = n3
	n4 = Fn1799(m, d, Bz, ax+12)
	a = m.M
	if n4 < n3 {
		goto iE
	}
	if n4 == 0 {
		goto bf
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	if uint32(eV) < 9 {
		goto iF
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if n6 != eV {
		hE = n6
		goto iG
	}
	Fn8651(m, aw)
	a = m.M
	BB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hE = BB
iG:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = hE + 1
	BC = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(BC+hE<<2))) = n5
bf:
	v2 = 0
iH:
	*(*int64)(unsafe.Add(a, uint32(dc))) = v2
	m.G0 = ax + 64
	NV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if NV != 1 {
		q = o
		goto b
	}
	NW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = NX
	NY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = NY
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = NZ
	goto a
f5:
	if eU != 8 {
		hD = bn
		n0 = eU
		n1 = s
		goto bg
	}
	hB = b + 184
	Bq = m.G0
	db = Bq - 16
	m.G0 = db
	nX = *(*int32)(unsafe.Add(a, uint32(hB)+36))
	if uint32(nX) < 9 {
		nZ = nX
		goto iI
	}
	nY = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	if nY < 0 {
		goto iJ
	}
	nZ = nY
iI:
	Fn8671(m, db+8, hB, int32(1)<<(uint(32-base.I32_clz(nZ))%32))
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if hC == -1 {
		goto iK
	}
	if hC != 0 {
		goto iL
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Bo = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(Bo+nW<<2))) = nR
	Bp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Bp + 1
	goto be
iM:
	Bn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nW = Bn
	goto aS
f9:
	Bm = *(*int32)(unsafe.Add(a, uint32(da)+12))
	Fn8571(m, hA, Bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f7:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	m.G0 = da + 16
	goto iM
bg:
	*(*int32)(unsafe.Add(a, uint32(n1+n0<<2))) = nR
	Bu = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = Bu + 1
	goto be
iN:
	Bs = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Bt = *(*int32)(unsafe.Add(a, uint32(b)+192))
	hD = s
	n0 = Bs
	n1 = Bt
	goto bg
iL:
	Br = *(*int32)(unsafe.Add(a, uint32(db)+12))
	Fn8571(m, hC, Br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iJ:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iK:
	m.G0 = db + 16
	goto iN
iC:
	By = Fn8648(m, 20506656, ct)
	a = m.M
	n2 = By
	goto iD
iO:
	Fn8570(m, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iF:
	n7 = b + 188
	if eV == 8 {
		goto iP
	}
	hF = b + 220
	n8 = eV
	n9 = n7
iQ:
	*(*int32)(unsafe.Add(a, uint32(n9+n8<<2))) = n5
	BI = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = BI + 1
	goto bf
iE:
	eW = Fn4125(m)
	a = m.M
	if eW == 0 {
		goto iR
	}
	BD = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	BE = *(*int32)(unsafe.Add(a, _consts[26]))
	if BE == 2 {
		goto iS
	}
	Fn8564(m, ax+63)
	a = m.M
iS:
	BF = *(*int32)(unsafe.Add(a, _consts[27]))
	if BD == BF {
		goto iO
	}
	Fn8565(m, ax+24, eW)
	a = m.M
iT:
	eX = ax + 24
	NR = *(*int64)(unsafe.Add(a, uint32(eX)+24))
	*(*int64)(unsafe.Add(a, uint32(dc)+32)) = NR
	NS = *(*int64)(unsafe.Add(a, uint32(eX)+16))
	*(*int64)(unsafe.Add(a, uint32(dc)+24)) = NS
	NT = *(*int64)(unsafe.Add(a, uint32(eX)+8))
	*(*int64)(unsafe.Add(a, uint32(dc)+16)) = NT
	NU = *(*int64)(unsafe.Add(a, uint32(eX)))
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = NU
	v2 = 1
	goto iH
iR:
	Fn8566(m, ax+24)
	a = m.M
	goto iT
iP:
	Fn8651(m, aw)
	a = m.M
	BG = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	BH = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	hF = n7
	n8 = BG
	n9 = BH
	goto iQ
fW:
	BM = Fn8648(m, 20506672, cu)
	a = m.M
	oa = BM
	goto fX
fY:
	ob = *(*int32)(unsafe.Add(a, uint32(az)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(ay)+36))
	if uint32(eY) < 9 {
		goto iU
	}
	oc = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if oc != eY {
		hG = oc
		goto iV
	}
	Fn8651(m, ay)
	a = m.M
	BQ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	hG = BQ
iV:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = hG + 1
	BR = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(BR+hG<<2))) = ob
iW:
	v3 = 0
	goto fZ
iU:
	od = b + 188
	if eY == 8 {
		goto iX
	}
	hH = b + 220
	oe = eY
	of = od
iY:
	*(*int32)(unsafe.Add(a, uint32(of+oe<<2))) = ob
	BU = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = BU + 1
	goto iW
iX:
	Fn8651(m, ay)
	a = m.M
	BS = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	BT = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	hH = od
	oe = BS
	of = BT
	goto iY
fQ:
	Fn8670(m, BY, bW+8)
	a = m.M
	goto aO
iZ:
	Fn8570(m, e0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	oo = b + 188
	if eZ == 8 {
		goto i0
	}
	hJ = b + 220
	op = eZ
	oq = oo
i1:
	*(*int32)(unsafe.Add(a, uint32(oq+op<<2))) = om
	Ce = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = Ce + 1
	goto aP
fR:
	e0 = Fn4125(m)
	a = m.M
	if e0 == 0 {
		goto i2
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	Ca = *(*int32)(unsafe.Add(a, _consts[26]))
	if Ca == 2 {
		goto i3
	}
	Fn8564(m, aB+63)
	a = m.M
i3:
	Cb = *(*int32)(unsafe.Add(a, _consts[27]))
	if B9 == Cb {
		goto iZ
	}
	Fn8565(m, aB+24, e0)
	a = m.M
i4:
	e1 = aB + 24
	Of = *(*int64)(unsafe.Add(a, uint32(e1)+24))
	*(*int64)(unsafe.Add(a, uint32(de)+32)) = Of
	Og = *(*int64)(unsafe.Add(a, uint32(e1)+16))
	*(*int64)(unsafe.Add(a, uint32(de)+24)) = Og
	Oh = *(*int64)(unsafe.Add(a, uint32(e1)+8))
	*(*int64)(unsafe.Add(a, uint32(de)+16)) = Oh
	Oi = *(*int64)(unsafe.Add(a, uint32(e1)))
	*(*int64)(unsafe.Add(a, uint32(de)+8)) = Oi
	v4 = 1
	goto fU
i2:
	Fn8566(m, aB+24)
	a = m.M
	goto i4
i0:
	Fn8651(m, aA)
	a = m.M
	Cc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Cd = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	hJ = oo
	op = Cc
	oq = Cd
	goto i1
fI:
	Cj = Fn8648(m, 20506720, cv)
	a = m.M
	or = Cj
	goto fJ
i5:
	Fn8570(m, e3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	ow = b + 188
	if e2 == 8 {
		goto i6
	}
	hL = b + 220
	ox = e2
	oy = ow
i7:
	*(*int32)(unsafe.Add(a, uint32(oy+ox<<2))) = ou
	Ct = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = Ct + 1
	goto aN
fK:
	e3 = Fn4125(m)
	a = m.M
	if e3 == 0 {
		goto i8
	}
	Co = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	Cp = *(*int32)(unsafe.Add(a, _consts[26]))
	if Cp == 2 {
		goto i9
	}
	Fn8564(m, aD+63)
	a = m.M
i9:
	Cq = *(*int32)(unsafe.Add(a, _consts[27]))
	if Co == Cq {
		goto i5
	}
	Fn8565(m, aD+24, e3)
	a = m.M
ja:
	e4 = aD + 24
	Oq = *(*int64)(unsafe.Add(a, uint32(e4)+24))
	*(*int64)(unsafe.Add(a, uint32(df)+32)) = Oq
	Or = *(*int64)(unsafe.Add(a, uint32(e4)+16))
	*(*int64)(unsafe.Add(a, uint32(df)+24)) = Or
	Os = *(*int64)(unsafe.Add(a, uint32(e4)+8))
	*(*int64)(unsafe.Add(a, uint32(df)+16)) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(e4)))
	*(*int64)(unsafe.Add(a, uint32(df)+8)) = Ot
	v5 = 1
	goto fN
i8:
	Fn8566(m, aD+24)
	a = m.M
	goto ja
i6:
	Fn8651(m, aC)
	a = m.M
	Cr = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	Cs = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	hL = ow
	ox = Cr
	oy = Cs
	goto i7
fB:
	Fn8670(m, Cx, bX+8)
	a = m.M
	goto aL
jb:
	Fn8570(m, e6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fD:
	oH = b + 188
	if e5 == 8 {
		goto jc
	}
	hN = b + 220
	oI = e5
	oJ = oH
jd:
	*(*int32)(unsafe.Add(a, uint32(oJ+oI<<2))) = oF
	CN = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = CN + 1
	goto aM
fC:
	e6 = Fn4125(m)
	a = m.M
	if e6 == 0 {
		goto je
	}
	CI = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	CJ = *(*int32)(unsafe.Add(a, _consts[26]))
	if CJ == 2 {
		goto jf
	}
	Fn8564(m, aF+63)
	a = m.M
jf:
	CK = *(*int32)(unsafe.Add(a, _consts[27]))
	if CI == CK {
		goto jb
	}
	Fn8565(m, aF+24, e6)
	a = m.M
jg:
	e7 = aF + 24
	OC = *(*int64)(unsafe.Add(a, uint32(e7)+24))
	*(*int64)(unsafe.Add(a, uint32(dg)+32)) = OC
	OD = *(*int64)(unsafe.Add(a, uint32(e7)+16))
	*(*int64)(unsafe.Add(a, uint32(dg)+24)) = OD
	OE = *(*int64)(unsafe.Add(a, uint32(e7)+8))
	*(*int64)(unsafe.Add(a, uint32(dg)+16)) = OE
	OF = *(*int64)(unsafe.Add(a, uint32(e7)))
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = OF
	v6 = 1
	goto fF
je:
	Fn8566(m, aF+24)
	a = m.M
	goto jg
jc:
	Fn8651(m, aE)
	a = m.M
	CL = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	CM = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	hN = oH
	oI = CL
	oJ = CM
	goto jd
fu:
	Fn8670(m, CR, bY+8)
	a = m.M
	goto aJ
jh:
	Fn8570(m, e9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	oS = b + 188
	if e8 == 8 {
		goto ji
	}
	hP = b + 220
	oT = e8
	oU = oS
jj:
	*(*int32)(unsafe.Add(a, uint32(oU+oT<<2))) = oQ
	C7 = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = C7 + 1
	goto aK
fv:
	e9 = Fn4125(m)
	a = m.M
	if e9 == 0 {
		goto jk
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	C3 = *(*int32)(unsafe.Add(a, _consts[26]))
	if C3 == 2 {
		goto jl
	}
	Fn8564(m, aH+63)
	a = m.M
jl:
	C4 = *(*int32)(unsafe.Add(a, _consts[27]))
	if C2 == C4 {
		goto jh
	}
	Fn8565(m, aH+24, e9)
	a = m.M
jm:
	fa = aH + 24
	OM = *(*int64)(unsafe.Add(a, uint32(fa)+24))
	*(*int64)(unsafe.Add(a, uint32(dh)+32)) = OM
	ON = *(*int64)(unsafe.Add(a, uint32(fa)+16))
	*(*int64)(unsafe.Add(a, uint32(dh)+24)) = ON
	OO = *(*int64)(unsafe.Add(a, uint32(fa)+8))
	*(*int64)(unsafe.Add(a, uint32(dh)+16)) = OO
	OP = *(*int64)(unsafe.Add(a, uint32(fa)))
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = OP
	v7 = 1
	goto fy
jk:
	Fn8566(m, aH+24)
	a = m.M
	goto jm
ji:
	Fn8651(m, aG)
	a = m.M
	C5 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	C6 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	hP = oS
	oT = C5
	oU = C6
	goto jj
fz:
	C9 = 0
	OU = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = OU
	Da = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if Da == 2 {
		oY = 20506772
		goto jn
	}
	Db = 20506768
	oV = b + 448
	Dc = 0
	Dd = m.G0
	bZ = Dd - 32
	m.G0 = bZ
	oW = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = Dc
	oX = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+24)) = oX
	*(*int32)(unsafe.Add(a, uint32(bZ)+20)) = oW
	De = *(*int32)(unsafe.Add(a, uint32(oV)+8))
	*(*int32)(unsafe.Add(a, uint32(bZ)+16)) = De
	OV = *(*int64)(unsafe.Add(a, uint32(oV)))
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = OV
	Df = *(*int32)(unsafe.Add(a, _consts[80]))
	if Df != 2 {
		goto jo
	}
	Fn4273(m, oX)
	a = m.M
	Dg = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = oW
	Dh = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if Dh == Dg {
		goto bh
	}
	Fn8563(m)
	a = m.M
bh:
	m.G0 = bZ + 32
	oY = 20506772
jn:
	di = b + 368
	aI = b + 184
	Di = *(*int32)(unsafe.Add(a, uint32(oY)))
	oZ = 0
	Dj = m.G0
	aJ = Dj - 64
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = oZ
	o0 = Fn1799(m, d, Di, aJ+12)
	a = m.M
	if o0 < oZ {
		goto jp
	}
	if o0 == 0 {
		goto bi
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(aI)+36))
	if uint32(fb) < 9 {
		goto jq
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if o2 != fb {
		hQ = o2
		goto jr
	}
	Fn8651(m, aI)
	a = m.M
	Dk = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	hQ = Dk
jr:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = hQ + 1
	Dl = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(Dl+hQ<<2))) = o1
bi:
	v8 = 0
js:
	*(*int64)(unsafe.Add(a, uint32(di))) = v8
	m.G0 = aJ + 64
	O0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if O0 != 1 {
		goto jt
	}
	O1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O1
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O2
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O3
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O4
	goto a
jo:
	Fn8670(m, Db, bZ+8)
	a = m.M
	goto bh
ju:
	Fn8570(m, fc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jq:
	o3 = b + 188
	if fb == 8 {
		goto jv
	}
	hR = b + 220
	o4 = fb
	o5 = o3
jw:
	*(*int32)(unsafe.Add(a, uint32(o5+o4<<2))) = o1
	Dr = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = Dr + 1
	goto bi
jp:
	fc = Fn4125(m)
	a = m.M
	if fc == 0 {
		goto jx
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	Dn = *(*int32)(unsafe.Add(a, _consts[26]))
	if Dn == 2 {
		goto jy
	}
	Fn8564(m, aJ+63)
	a = m.M
jy:
	Do = *(*int32)(unsafe.Add(a, _consts[27]))
	if Dm == Do {
		goto ju
	}
	Fn8565(m, aJ+24, fc)
	a = m.M
jz:
	fd = aJ + 24
	OW = *(*int64)(unsafe.Add(a, uint32(fd)+24))
	*(*int64)(unsafe.Add(a, uint32(di)+32)) = OW
	OX = *(*int64)(unsafe.Add(a, uint32(fd)+16))
	*(*int64)(unsafe.Add(a, uint32(di)+24)) = OX
	OY = *(*int64)(unsafe.Add(a, uint32(fd)+8))
	*(*int64)(unsafe.Add(a, uint32(di)+16)) = OY
	OZ = *(*int64)(unsafe.Add(a, uint32(fd)))
	*(*int64)(unsafe.Add(a, uint32(di)+8)) = OZ
	v8 = 1
	goto js
jx:
	Fn8566(m, aJ+24)
	a = m.M
	goto jz
jv:
	Fn8651(m, aI)
	a = m.M
	Dp = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	Dq = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	hR = o3
	o4 = Dp
	o5 = Dq
	goto jw
jt:
	dj = b + 368
	aK = b + 184
	Ds = 20506776
	Dt = m.G0
	cw = Dt - 16
	m.G0 = cw
	O5 = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(cw)+4)) = O5
	Du = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cw + 15
	if Du != 2 {
		goto jA
	}
	o6 = 20506788
jB:
	m.G0 = cw + 16
	Dw = *(*int32)(unsafe.Add(a, uint32(o6)))
	o7 = 0
	Dx = m.G0
	aL = Dx - 64
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = o7
	o8 = Fn1799(m, d, Dw, aL+12)
	a = m.M
	if o8 < o7 {
		goto jC
	}
	if o8 == 0 {
		goto bj
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(aK)+36))
	if uint32(fe) < 9 {
		goto jD
	}
	pa = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if pa != fe {
		hS = pa
		goto jE
	}
	Fn8651(m, aK)
	a = m.M
	Dy = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	hS = Dy
jE:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = hS + 1
	Dz = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(Dz+hS<<2))) = o9
bj:
	v9 = 0
jF:
	*(*int64)(unsafe.Add(a, uint32(dj))) = v9
	m.G0 = aL + 64
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if Pa != 1 {
		q = o
		goto b
	}
	Pb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Pb
	Pc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Pc
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Pd
	Pe = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Pe
	goto a
jA:
	Dv = Fn8648(m, 20506784, cw)
	a = m.M
	o6 = Dv
	goto jB
jG:
	Fn8570(m, ff)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jD:
	pb = b + 188
	if fe == 8 {
		goto jH
	}
	hT = b + 220
	pc = fe
	pd = pb
jI:
	*(*int32)(unsafe.Add(a, uint32(pd+pc<<2))) = o9
	DF = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = DF + 1
	goto bj
jC:
	ff = Fn4125(m)
	a = m.M
	if ff == 0 {
		goto jJ
	}
	DA = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	DB = *(*int32)(unsafe.Add(a, _consts[26]))
	if DB == 2 {
		goto jK
	}
	Fn8564(m, aL+63)
	a = m.M
jK:
	DC = *(*int32)(unsafe.Add(a, _consts[27]))
	if DA == DC {
		goto jG
	}
	Fn8565(m, aL+24, ff)
	a = m.M
jL:
	fg = aL + 24
	O6 = *(*int64)(unsafe.Add(a, uint32(fg)+24))
	*(*int64)(unsafe.Add(a, uint32(dj)+32)) = O6
	O7 = *(*int64)(unsafe.Add(a, uint32(fg)+16))
	*(*int64)(unsafe.Add(a, uint32(dj)+24)) = O7
	O8 = *(*int64)(unsafe.Add(a, uint32(fg)+8))
	*(*int64)(unsafe.Add(a, uint32(dj)+16)) = O8
	O9 = *(*int64)(unsafe.Add(a, uint32(fg)))
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = O9
	v9 = 1
	goto jF
jJ:
	Fn8566(m, aL+24)
	a = m.M
	goto jL
jH:
	Fn8651(m, aK)
	a = m.M
	DD = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	DE = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	hT = pb
	pc = DD
	pd = DE
	goto jI
fm:
	DJ = Fn8648(m, 20506736, cx)
	a = m.M
	pe = DJ
	goto fn
jM:
	Fn8570(m, fi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	pj = b + 188
	if fh == 8 {
		goto jN
	}
	hV = b + 220
	pk = fh
	pl = pj
jO:
	*(*int32)(unsafe.Add(a, uint32(pl+pk<<2))) = ph
	DT = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = DT + 1
	goto aI
fo:
	fi = Fn4125(m)
	a = m.M
	if fi == 0 {
		goto jP
	}
	DO = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	DP = *(*int32)(unsafe.Add(a, _consts[26]))
	if DP == 2 {
		goto jQ
	}
	Fn8564(m, aN+63)
	a = m.M
jQ:
	DQ = *(*int32)(unsafe.Add(a, _consts[27]))
	if DO == DQ {
		goto jM
	}
	Fn8565(m, aN+24, fi)
	a = m.M
jR:
	fj = aN + 24
	Pg = *(*int64)(unsafe.Add(a, uint32(fj)+24))
	*(*int64)(unsafe.Add(a, uint32(dk)+32)) = Pg
	Ph = *(*int64)(unsafe.Add(a, uint32(fj)+16))
	*(*int64)(unsafe.Add(a, uint32(dk)+24)) = Ph
	Pi = *(*int64)(unsafe.Add(a, uint32(fj)+8))
	*(*int64)(unsafe.Add(a, uint32(dk)+16)) = Pi
	Pj = *(*int64)(unsafe.Add(a, uint32(fj)))
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = Pj
	wa = 1
	goto fr
jP:
	Fn8566(m, aN+24)
	a = m.M
	goto jR
jN:
	Fn8651(m, aM)
	a = m.M
	DR = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	DS = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	hV = pj
	pk = DR
	pl = DS
	goto jO
fg:
	Fn8670(m, DW, b0+8)
	a = m.M
	goto aG
jS:
	Fn8570(m, fl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	pu = b + 188
	if fk == 8 {
		goto jT
	}
	hX = b + 220
	pv = fk
	pw = pu
jU:
	*(*int32)(unsafe.Add(a, uint32(pw+pv<<2))) = ps
	Ec = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = Ec + 1
	goto aH
fh:
	fl = Fn4125(m)
	a = m.M
	if fl == 0 {
		goto jV
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	D8 = *(*int32)(unsafe.Add(a, _consts[26]))
	if D8 == 2 {
		goto jW
	}
	Fn8564(m, aP+63)
	a = m.M
jW:
	D9 = *(*int32)(unsafe.Add(a, _consts[27]))
	if D7 == D9 {
		goto jS
	}
	Fn8565(m, aP+24, fl)
	a = m.M
jX:
	fm = aP + 24
	Pr = *(*int64)(unsafe.Add(a, uint32(fm)+24))
	*(*int64)(unsafe.Add(a, uint32(dl)+32)) = Pr
	Ps = *(*int64)(unsafe.Add(a, uint32(fm)+16))
	*(*int64)(unsafe.Add(a, uint32(dl)+24)) = Ps
	Pt = *(*int64)(unsafe.Add(a, uint32(fm)+8))
	*(*int64)(unsafe.Add(a, uint32(dl)+16)) = Pt
	Pu = *(*int64)(unsafe.Add(a, uint32(fm)))
	*(*int64)(unsafe.Add(a, uint32(dl)+8)) = Pu
	wb = 1
	goto fk
jV:
	Fn8566(m, aP+24)
	a = m.M
	goto jX
jT:
	Fn8651(m, aO)
	a = m.M
	Ea = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Eb = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	hX = pu
	pv = Ea
	pw = Eb
	goto jU
e7:
	Eg = Fn8648(m, 20506608, cy)
	a = m.M
	px = Eg
	goto e8
jY:
	Fn8570(m, fo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	pC = b + 188
	if fn == 8 {
		goto jZ
	}
	hZ = b + 220
	pD = fn
	pE = pC
j0:
	*(*int32)(unsafe.Add(a, uint32(pE+pD<<2))) = pA
	Eq = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = Eq + 1
	goto aF
e9:
	fo = Fn4125(m)
	a = m.M
	if fo == 0 {
		goto j1
	}
	El = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	Em = *(*int32)(unsafe.Add(a, _consts[26]))
	if Em == 2 {
		goto j2
	}
	Fn8564(m, aR+63)
	a = m.M
j2:
	En = *(*int32)(unsafe.Add(a, _consts[27]))
	if El == En {
		goto jY
	}
	Fn8565(m, aR+24, fo)
	a = m.M
j3:
	fp = aR + 24
	PB = *(*int64)(unsafe.Add(a, uint32(fp)+24))
	*(*int64)(unsafe.Add(a, uint32(dm)+32)) = PB
	PC = *(*int64)(unsafe.Add(a, uint32(fp)+16))
	*(*int64)(unsafe.Add(a, uint32(dm)+24)) = PC
	PD = *(*int64)(unsafe.Add(a, uint32(fp)+8))
	*(*int64)(unsafe.Add(a, uint32(dm)+16)) = PD
	PE = *(*int64)(unsafe.Add(a, uint32(fp)))
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = PE
	wc = 1
	goto fc
j1:
	Fn8566(m, aR+24)
	a = m.M
	goto j3
jZ:
	Fn8651(m, aQ)
	a = m.M
	Eo = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	Ep = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	hZ = pC
	pD = Eo
	pE = Ep
	goto j0
fd:
	dn = b + 368
	aS = b + 184
	Er = 20506616
	Es = m.G0
	cz = Es - 16
	m.G0 = cz
	PK = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(cz)+4)) = PK
	Et = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cz + 15
	if Et != 2 {
		goto j4
	}
	pF = 20506628
j5:
	m.G0 = cz + 16
	Ev = *(*int32)(unsafe.Add(a, uint32(pF)))
	pG = 0
	Ew = m.G0
	aT = Ew - 64
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = pG
	pH = Fn1799(m, d, Ev, aT+12)
	a = m.M
	if pH < pG {
		goto j6
	}
	if pH == 0 {
		goto bk
	}
	pI = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(aS)+36))
	if uint32(fq) < 9 {
		goto j7
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if pJ != fq {
		h0 = pJ
		goto j8
	}
	Fn8651(m, aS)
	a = m.M
	Ex = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	h0 = Ex
j8:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = h0 + 1
	Ey = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(Ey+h0<<2))) = pI
bk:
	wd = 0
j9:
	*(*int64)(unsafe.Add(a, uint32(dn))) = wd
	m.G0 = aT + 64
	PP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if PP != 1 {
		q = o
		goto b
	}
	PQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = PQ
	PR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = PR
	PS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = PS
	PT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = PT
	goto a
j4:
	Eu = Fn8648(m, 20506624, cz)
	a = m.M
	pF = Eu
	goto j5
ka:
	Fn8570(m, fr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j7:
	pK = b + 188
	if fq == 8 {
		goto kb
	}
	h1 = b + 220
	pL = fq
	pM = pK
kc:
	*(*int32)(unsafe.Add(a, uint32(pM+pL<<2))) = pI
	EE = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = EE + 1
	goto bk
j6:
	fr = Fn4125(m)
	a = m.M
	if fr == 0 {
		goto kd
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	EA = *(*int32)(unsafe.Add(a, _consts[26]))
	if EA == 2 {
		goto ke
	}
	Fn8564(m, aT+63)
	a = m.M
ke:
	EB = *(*int32)(unsafe.Add(a, _consts[27]))
	if Ez == EB {
		goto ka
	}
	Fn8565(m, aT+24, fr)
	a = m.M
kf:
	fs = aT + 24
	PL = *(*int64)(unsafe.Add(a, uint32(fs)+24))
	*(*int64)(unsafe.Add(a, uint32(dn)+32)) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(fs)+16))
	*(*int64)(unsafe.Add(a, uint32(dn)+24)) = PM
	PN = *(*int64)(unsafe.Add(a, uint32(fs)+8))
	*(*int64)(unsafe.Add(a, uint32(dn)+16)) = PN
	PO = *(*int64)(unsafe.Add(a, uint32(fs)))
	*(*int64)(unsafe.Add(a, uint32(dn)+8)) = PO
	wd = 1
	goto j9
kd:
	Fn8566(m, aT+24)
	a = m.M
	goto kf
kb:
	Fn8651(m, aS)
	a = m.M
	EC = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ED = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	h1 = pK
	pL = EC
	pM = ED
	goto kc
e3:
	EI = Fn8648(m, 20506576, cB)
	a = m.M
	pN = EI
	goto e4
e5:
	ft = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Fn8657(m, cA, b+184, ft)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < pO {
		goto x
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = pP
	if pP != 0 {
		goto x
	}
	Fn2144(m, ft)
	a = m.M
	goto x
aE:
	*(*int32)(unsafe.Add(a, uint32(pU+pT<<2))) = nj
	EQ = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = EQ + 1
	q = o
	goto b
kg:
	EO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	EP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	h4 = s
	pT = EO
	pU = EP
	goto aE
e1:
	EN = *(*int32)(unsafe.Add(a, uint32(do)+12))
	Fn8571(m, h3, EN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	m.G0 = do + 16
	goto kg
aD:
	*(*int32)(unsafe.Add(a, uint32(pZ+pY<<2))) = mY
	EV = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = EV + 1
	q = o
	goto b
kh:
	ET = *(*int32)(unsafe.Add(a, uint32(b)+188))
	EU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	h7 = s
	pY = ET
	pZ = EU
	goto aD
eU:
	ES = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	Fn8571(m, h6, ES)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	m.G0 = dp + 16
	goto kh
eM:
	p7 = *(*int32)(unsafe.Add(a, uint32(p2)+8))
	p8 = *(*int32)(unsafe.Add(a, uint32(b+332)))
	if p8 == 0 {
		goto ki
	}
	ib = p7
	p9 = p8
kj:
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	qa = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < qa {
		goto bl
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = qb
	if qb != 0 {
		goto bl
	}
	Fn2144(m, ic)
	a = m.M
bl:
	qc = p9 + -1
	if qc != 0 {
		ib = ib + 4
		p9 = qc
		goto kj
	}
ki:
	Fn12725(m, p7)
	a = m.M
	goto aB
ex:
	fu = qf
	goto ey
ez:
	qh = b2
	goto eA
eB:
	qi = 0
	goto eC
az:
	bq = b + 368
	fB = *(*int32)(unsafe.Add(a, uint32(bq)+36))
	dw = *(*int32)(unsafe.Add(a, uint32(bq)+40))
	iD = *(*int32)(unsafe.Add(a, uint32(bq)+44))
	if dw == iD {
		goto bm
	}
	if 8 < uint32(fB) {
		goto kk
	}
	q4 = dw
	iE = dw<<2 + bq + 4
kl:
	iF = q4 + 1
	*(*int32)(unsafe.Add(a, uint32(bq)+40)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(iE)))
	q5 = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < q5 {
		goto bn
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = q6
	if q6 != 0 {
		goto bn
	}
	Fn2144(m, iG)
	a = m.M
bn:
	if iD != iF {
		q4 = iF
		iE = iE + 4
		goto kl
	}
bm:
	if 8 < uint32(fB) {
		goto km
	}
	if fB == 0 {
		goto bo
	}
	ra = fB
	iK = b + 372
kn:
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	rb = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < rb {
		goto bp
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = rc
	if rc != 0 {
		goto bp
	}
	Fn2144(m, iL)
	a = m.M
bp:
	rd = ra + -1
	if rd != 0 {
		ra = rd
		iK = iK + 4
		goto kn
	}
bo:
	q = q3
	goto b
eD:
	qj = EZ
	goto eE
ko:
	q3 = cE
	goto az
k:
	if fu != ie {
		id = id + 4
		qk = ie
		fv = cE
		goto eF
	}
	goto ko
eG:
	qv = 0
	ds = Fn1648(m, qv)
	a = m.M
	if ds == qv {
		goto kp
	}
	il = Fn504(m, T, ds)
	a = m.M
	if il != 0 {
		cD = il
		goto kq
	}
	Fc = m.G0
	im = Fc - 16
	m.G0 = im
	fx = Fn4125(m)
	a = m.M
	if fx == 0 {
		we = 0
		goto kr
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	Fe = *(*int32)(unsafe.Add(a, _consts[26]))
	if Fe == 2 {
		goto ks
	}
	Fn8564(m, im+15)
	a = m.M
ks:
	Ff = *(*int32)(unsafe.Add(a, _consts[27]))
	if Fd == Ff {
		goto kt
	}
	Fn8565(m, b+456, fx)
	a = m.M
	we = 1
kr:
	*(*int64)(unsafe.Add(a, uint32(b+448))) = we
	m.G0 = im + 16
	Fg = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if Fg == 0 {
		goto ku
	}
	Qs = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Qs
	Qt = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Qt
	Qu = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Qv
kv:
	cD = fv
kq:
	qx = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < qx {
		goto bq
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = qy
	if qy != 0 {
		goto bq
	}
	Fn2144(m, ds)
	a = m.M
bq:
	if il != 0 {
		goto kw
	}
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Qw
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Qx
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Qy
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Qz
	qz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qz {
		goto br
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qA
	if qA != 0 {
		goto br
	}
	Fn2144(m, T)
	a = m.M
br:
	bp = b + 368
	fz = *(*int32)(unsafe.Add(a, uint32(bp)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(bp)+40))
	in = *(*int32)(unsafe.Add(a, uint32(bp)+44))
	if dt == in {
		goto bs
	}
	if 8 < uint32(fz) {
		goto kx
	}
	qB = dt
	io = dt<<2 + bp + 4
ky:
	ip = qB + 1
	*(*int32)(unsafe.Add(a, uint32(bp)+40)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(io)))
	qC = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < qC {
		goto bt
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = qD
	if qD != 0 {
		goto bt
	}
	Fn2144(m, iq)
	a = m.M
bt:
	if in != ip {
		qB = ip
		io = io + 4
		goto ky
	}
bs:
	if 8 < uint32(fz) {
		goto kz
	}
	if fz == 0 {
		goto bu
	}
	qH = fz
	iu = b + 372
kA:
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	qI = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < qI {
		goto bv
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = qJ
	if qJ != 0 {
		goto bv
	}
	Fn2144(m, iv)
	a = m.M
bv:
	qK = qH + -1
	if qK != 0 {
		qH = qK
		iu = iu + 4
		goto kA
	}
bu:
	goto a
eH:
	if fw != 8 {
		qt = fw
		ik = bn
		qu = s
		goto bw
	}
	ii = b + 184
	E7 = m.G0
	dr = E7 - 16
	m.G0 = dr
	qq = *(*int32)(unsafe.Add(a, uint32(ii)+36))
	if uint32(qq) < 9 {
		qs = qq
		goto kB
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	if qr < 0 {
		goto kC
	}
	qs = qr
kB:
	Fn8671(m, dr+8, ii, int32(1)<<(uint(32-base.I32_clz(qs))%32))
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	if ij == -1 {
		goto kD
	}
	if ij != 0 {
		goto kE
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	E5 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(E5+qp<<2))) = T
	E6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = E6 + 1
	cE = fv
	goto k
kF:
	E4 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	qp = E4
	goto aA
eL:
	E3 = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	Fn8571(m, ih, E3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	m.G0 = dq + 16
	goto kF
bw:
	*(*int32)(unsafe.Add(a, uint32(qu+qt<<2))) = T
	Fb = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = Fb + 1
	cE = fv
	goto k
kG:
	E9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fa = *(*int32)(unsafe.Add(a, uint32(b)+192))
	qt = E9
	ik = s
	qu = Fa
	goto bw
kE:
	E8 = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	Fn8571(m, ij, E8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kC:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kD:
	m.G0 = dr + 16
	goto kG
kp:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kt:
	Fn8570(m, fx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ku:
	cC = b + 416
	fy = Fn12722(m, 8)
	a = m.M
	if fy != 0 {
		goto kH
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kI:
	goto kv
kH:
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(fy))) = 19765396
	qw = 0
	*(*uint8)(unsafe.Add(a, uint32(cC)+28)) = uint8(qw)
	*(*int32)(unsafe.Add(a, uint32(cC)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cC)+20)) = fy
	*(*int32)(unsafe.Add(a, uint32(cC)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(qw)
	goto kI
kw:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(fA) < 9 {
		goto kJ
	}
	qR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if qR != fA {
		qV = qR
		goto bx
	}
	iy = b + 184
	Fi = m.G0
	du = Fi - 16
	m.G0 = du
	qS = *(*int32)(unsafe.Add(a, uint32(iy)+36))
	if uint32(qS) < 9 {
		qU = qS
		goto kK
	}
	qT = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	if qT < 0 {
		goto kL
	}
	qU = qT
kK:
	Fn8671(m, du+8, iy, int32(1)<<(uint(32-base.I32_clz(qU))%32))
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(du)+8))
	if iz == -1 {
		goto kM
	}
	if iz != 0 {
		goto kN
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kx:
	Fh = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	qE = dt
	ir = Fh + dt<<2
kO:
	is = qE + 1
	*(*int32)(unsafe.Add(a, uint32(bp)+40)) = is
	it = *(*int32)(unsafe.Add(a, uint32(ir)))
	qF = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < qF {
		goto by
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = qG
	if qG != 0 {
		goto by
	}
	Fn2144(m, it)
	a = m.M
by:
	if in != is {
		qE = is
		ir = ir + 4
		goto kO
	}
	goto bs
kz:
	qL = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	qM = *(*int32)(unsafe.Add(a, uint32(b+372)))
	if qM == 0 {
		goto kP
	}
	iw = qL
	qN = qM
kQ:
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	qO = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < qO {
		goto bz
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = qP
	if qP != 0 {
		goto bz
	}
	Fn2144(m, ix)
	a = m.M
bz:
	qQ = qN + -1
	if qQ != 0 {
		iw = iw + 4
		qN = qQ
		goto kQ
	}
kP:
	Fn12725(m, qL)
	a = m.M
	goto bu
bA:
	q1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if q1 <= 1073741823 {
		goto kR
	}
	cE = cD
	goto k
kJ:
	if fA != 8 {
		qZ = fA
		iC = bn
		q0 = s
		goto bB
	}
	iA = b + 184
	Fn = m.G0
	dv = Fn - 16
	m.G0 = dv
	qW = *(*int32)(unsafe.Add(a, uint32(iA)+36))
	if uint32(qW) < 9 {
		qY = qW
		goto kS
	}
	qX = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	if qX < 0 {
		goto kT
	}
	qY = qX
kS:
	Fn8671(m, dv+8, iA, int32(1)<<(uint(32-base.I32_clz(qY))%32))
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	if iB == -1 {
		goto kU
	}
	if iB != 0 {
		goto kV
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fl = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(Fl+qV<<2))) = cD
	Fm = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Fm + 1
	goto bA
kW:
	Fk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	qV = Fk
	goto bx
kN:
	Fj = *(*int32)(unsafe.Add(a, uint32(du)+12))
	Fn8571(m, iz, Fj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kL:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kM:
	m.G0 = du + 16
	goto kW
bB:
	*(*int32)(unsafe.Add(a, uint32(q0+qZ<<2))) = cD
	Fr = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = Fr + 1
	goto bA
kX:
	Fp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	qZ = Fp
	iC = s
	q0 = Fq
	goto bB
kV:
	Fo = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	Fn8571(m, iB, Fo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kT:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kU:
	m.G0 = dv + 16
	goto kX
kR:
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = q2
	if q2 != 0 {
		cE = cD
		goto k
	}
	Fn2144(m, T)
	a = m.M
	cE = cD
	goto k
kk:
	Fs = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	q7 = dw
	iH = Fs + dw<<2
kY:
	iI = q7 + 1
	*(*int32)(unsafe.Add(a, uint32(bq)+40)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(iH)))
	q8 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < q8 {
		goto bC
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = q9
	if q9 != 0 {
		goto bC
	}
	Fn2144(m, iJ)
	a = m.M
bC:
	if iD != iI {
		q7 = iI
		iH = iH + 4
		goto kY
	}
	goto bm
km:
	re = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	rf = *(*int32)(unsafe.Add(a, uint32(b+372)))
	if rf == 0 {
		goto kZ
	}
	iM = re
	rg = rf
k0:
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	rh = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < rh {
		goto bD
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = ri
	if ri != 0 {
		goto bD
	}
	Fn2144(m, iN)
	a = m.M
bD:
	rj = rg + -1
	if rj != 0 {
		iM = iM + 4
		rg = rj
		goto k0
	}
kZ:
	Fn12725(m, re)
	a = m.M
	goto bo
df:
	Fn8670(m, Fv, b3+8)
	a = m.M
	goto af
B:
	sf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < sf {
		goto h
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = sg
	if sg != 0 {
		goto h
	}
	Fn2144(m, D)
	a = m.M
	goto h
k1:
	Fn8570(m, fM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k2:
	Fn8570(m, fK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k3:
	Fn8570(m, fF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	RA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = RA
	RB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = RB
	RC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = RC
	RD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = RD
	sd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < sd {
		goto m
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = se
	if se != 0 {
		goto m
	}
	Fn2144(m, v)
	a = m.M
	goto m
f:
	sb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < sb {
		goto bF
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = sc
	if sc != 0 {
		goto bF
	}
	Fn2144(m, D)
	a = m.M
bF:
	if D == 20198636 {
		goto h
	}
	goto bE
bG:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto bH
	}
	GC = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	GD = *(*int32)(unsafe.Add(a, uint32(GC+84)))
	if GD&33554432 == 0 {
		goto bH
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < r3 {
		goto k4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = r3 + 1
k4:
	GE = *(*int32)(unsafe.Add(a, uint32(dz+16)))
	r4 = dz + 8
	iS = *(*int32)(unsafe.Add(a, uint32(r4)))
	if GE <= iS {
		goto k5
	}
	*(*int32)(unsafe.Add(a, uint32(r4))) = iS + 1
	GF = *(*int32)(unsafe.Add(a, uint32(dz+12)))
	*(*int32)(unsafe.Add(a, uint32(GF+iS<<2))) = v
	iT = 0
bI:
	if -1 < iT {
		goto B
	}
	GH = 0
	GI = *(*int32)(unsafe.Add(a, _consts[25]))
	r5 = GI + 88
	fM = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = GH
	if fM == 0 {
		goto k6
	}
	GJ = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	GK = *(*int32)(unsafe.Add(a, _consts[26]))
	if GK == 2 {
		goto k7
	}
	GL = 0
	GM = m.G0
	cM = GM - 16
	m.G0 = cM
	r6 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = GL
	r7 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = r7
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = r6
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = b + 495
	GN = *(*int32)(unsafe.Add(a, _consts[26]))
	if GN != 2 {
		goto k8
	}
	Fn4273(m, r7)
	a = m.M
	GO = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = r6
	GP = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if GP == GO {
		goto bJ
	}
	Fn8563(m)
	a = m.M
bJ:
	m.G0 = cM + 16
k7:
	GQ = *(*int32)(unsafe.Add(a, _consts[27]))
	if GJ == GQ {
		goto k1
	}
	r8 = 0
	GR = m.G0
	r9 = 48
	A = GR - r9
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = fM
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(r8)
	*(*uint8)(unsafe.Add(a, uint32(A)+36)) = uint8(r8)
	GS = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+47)) = uint8(GS)
	Fn11411(m, A+36, A+47)
	a = m.M
	Ro = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Ro
	Rp = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Rp
	Rq = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Rq
	Rr = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = Rr
	m.G0 = A + r9
	Rs = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Rs
	Rt = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Rt
	Ru = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Ru
	Rv = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Rv
k9:
	Rw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Rw
	Rx = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Rx
	Ry = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Ry
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Rz
	goto f
bK:
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = j5
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = Rf
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = Rg
	Rh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(u))) = Rh
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = j5
	Ri = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = Ri
	Rj = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = Rj
	Rk = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(t))) = Rk
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j5
	Rl = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Rl
	Rm = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Rm
	Rn = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Rn
	r1 = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < r1 {
		goto f
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, _consts[24])) = r2
	if r2 != 0 {
		goto f
	}
	Fn2144(m, 20190240)
	a = m.M
	goto f
dp:
	rZ = 0
	GA = m.G0
	r0 = 48
	z = GA - r0
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = fI
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(rZ)
	*(*uint8)(unsafe.Add(a, uint32(z)+36)) = uint8(rZ)
	GB = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+47)) = uint8(GB)
	Fn11411(m, z+36, z+47)
	a = m.M
	Q7 = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q7
	Q8 = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q8
	Q9 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q9
	Ra = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = Ra
	m.G0 = z + r0
	Rb = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Rb
	Rc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Rc
	Rd = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Rd
	Re = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Re
	goto bK
ai:
	rX = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < rX {
		goto bL
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, _consts[24])) = rY
	if rY != 0 {
		goto bL
	}
	Fn2144(m, 20190240)
	a = m.M
bL:
	if rW != 0 {
		goto bG
	}
	goto B
dl:
	rW = 1
	goto ai
dj:
	Gk = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if iR == 20193232 {
		goto C
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(iR+84)))
	if Gl&536870912 != 0 {
		goto C
	}
	Gm = Fn2627(m, iR, 20193232)
	a = m.M
	if Gm != 0 {
		goto C
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	rP = -1
la:
	switch rP {
	case 0:
		goto B
	case 1:
		goto bG
	default:
	}
	Go = 0
	Gp = *(*int32)(unsafe.Add(a, _consts[25]))
	rQ = Gp + 88
	fK = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = Go
	if fK == 0 {
		goto lb
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	Gr = *(*int32)(unsafe.Add(a, _consts[26]))
	if Gr == 2 {
		goto lc
	}
	Gs = 0
	Gt = m.G0
	cK = Gt - 16
	m.G0 = cK
	rR = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = Gs
	rS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = rS
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = rR
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = b + 495
	Gu = *(*int32)(unsafe.Add(a, _consts[26]))
	if Gu != 2 {
		goto ld
	}
	Fn4273(m, rS)
	a = m.M
	Gv = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = rR
	Gw = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if Gw == Gv {
		goto bM
	}
	Fn8563(m)
	a = m.M
bM:
	m.G0 = cK + 16
lc:
	Gx = *(*int32)(unsafe.Add(a, _consts[27]))
	if Gq == Gx {
		goto k2
	}
	rT = 0
	Gy = m.G0
	rU = 48
	y = Gy - rU
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = fK
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(rT)
	*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(rT)
	Gz = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+47)) = uint8(Gz)
	Fn11411(m, y+36, y+47)
	a = m.M
	QQ = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = QQ
	QR = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = QR
	QS = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = QS
	QT = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = QT
	m.G0 = y + rU
	QU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = QU
	QV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = QV
	QW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = QW
	QX = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = QX
le:
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = j4
	QY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = QY
	QZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = QZ
	Q0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(u))) = Q0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = j4
	Q1 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = Q1
	Q2 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = Q2
	Q3 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(t))) = Q3
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j4
	Q4 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q4
	Q5 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q5
	Q6 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Q6
	goto f
dg:
	FY = 0
	FZ = *(*int32)(unsafe.Add(a, _consts[25]))
	rF = FZ + 88
	fF = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = FY
	if fF == 0 {
		goto lf
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	F1 = *(*int32)(unsafe.Add(a, _consts[26]))
	if F1 == 2 {
		goto lg
	}
	F2 = 0
	F3 = m.G0
	cG = F3 - 16
	m.G0 = cG
	rG = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = F2
	rH = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = rH
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = rG
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = b + 495
	F4 = *(*int32)(unsafe.Add(a, _consts[26]))
	if F4 != 2 {
		goto lh
	}
	Fn4273(m, rH)
	a = m.M
	F5 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = rG
	F6 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if F6 == F5 {
		goto bN
	}
	Fn8563(m)
	a = m.M
bN:
	m.G0 = cG + 16
lg:
	F7 = *(*int32)(unsafe.Add(a, _consts[27]))
	if F0 == F7 {
		goto k3
	}
	fG = b + 376
	rI = 0
	F8 = m.G0
	rJ = 48
	x = F8 - rJ
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = fF
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(rI)
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(rI)
	F9 = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+47)) = uint8(F9)
	Fn11411(m, x+36, x+47)
	a = m.M
	QE = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(fG)+24)) = QE
	QF = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(fG)+16)) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(fG)+8)) = QG
	QH = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(fG))) = QH
	m.G0 = x + rJ
	QI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = QI
	QJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = QJ
	QK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = QK
	QL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = QL
li:
	QM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = QM
	QN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = QN
	QO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = QO
	QP = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = QP
	goto bE
w:
	FF = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	if FF != 20225472 {
		goto lj
	}
	ro = *(*int32)(unsafe.Add(a, uint32(dx+12)))
	if ro != -1 {
		rx = ro
		goto bO
	}
lj:
	rp = Fn2165(m, dx)
	a = m.M
	if rp != -1 {
		rx = rp
		goto bO
	}
	cF = Fn4125(m)
	a = m.M
	FG = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	rq = *(*int32)(unsafe.Add(a, _consts[29]))
	if FG == rq {
		goto lk
	}
	Fn4105(m, cF)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(iO))) = 0
	fE = -1
	goto ag
bO:
	FK = Fn1781(m, v, dx, rx, b4+12)
	a = m.M
	if FK != -3 {
		goto ll
	}
	fC = 0
	fD = -1
E:
	*(*int32)(unsafe.Add(a, uint32(iO))) = fC
	fE = fD
	goto ag
lk:
	rr = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if rr != 20193232 {
		goto lm
	}
	rt = 17036955
	ru = rq
ln:
	*(*int32)(unsafe.Add(a, uint32(b4))) = dx
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = cF
	FJ = Fn4103(m, ru, rt, b4)
	a = m.M
	rv = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < rv {
		goto D
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = rw
	if rw != 0 {
		goto D
	}
	Fn2144(m, cF)
	a = m.M
	goto D
lm:
	FH = Fn2627(m, rr, 20193232)
	a = m.M
	if FH != 0 {
		goto lo
	}
	rs = 17036996
lp:
	FI = *(*int32)(unsafe.Add(a, _consts[29]))
	rt = rs
	ru = FI
	goto ln
lo:
	rs = 17036955
	goto lp
ll:
	dy = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if dy == 0 {
		ry = 0
		fC = ry
		fD = ry
		goto E
	}
	rz = 1
	rA = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < rA {
		fC = dy
		fD = rz
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = rA + 1
	fC = dy
	fD = rz
	goto E
di:
	Fn8670(m, FO, b5+8)
	a = m.M
	goto ah
lf:
	cH = b + 256
	fH = Fn12722(m, 8)
	a = m.M
	if fH != 0 {
		goto lq
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lh:
	Fn11406(m, cG+4)
	a = m.M
	goto bN
lq:
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(fH))) = 19765396
	rK = 0
	*(*uint8)(unsafe.Add(a, uint32(cH)+28)) = uint8(rK)
	*(*int32)(unsafe.Add(a, uint32(cH)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cH)+20)) = fH
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cH)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(rK)
	goto li
dm:
	cJ = b + 136
	fJ = Fn12722(m, 8)
	a = m.M
	if fJ != 0 {
		goto lr
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	Fn11406(m, cI+4)
	a = m.M
	goto aj
lr:
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 19765396
	rO = 0
	*(*uint8)(unsafe.Add(a, uint32(cJ)+28)) = uint8(rO)
	*(*int32)(unsafe.Add(a, uint32(cJ)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cJ)+20)) = fJ
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(rO)
	goto bK
C:
	Gn = Fn1831(m, D, Gk)
	a = m.M
	rP = Gn
	goto la
lb:
	cL = b + 136
	fL = Fn12722(m, 8)
	a = m.M
	if fL != 0 {
		goto ls
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ld:
	Fn11406(m, cK+4)
	a = m.M
	goto bM
ls:
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(fL))) = 19765396
	rV = 0
	*(*uint8)(unsafe.Add(a, uint32(cL)+28)) = uint8(rV)
	*(*int32)(unsafe.Add(a, uint32(cL)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cL)+20)) = fL
	*(*int32)(unsafe.Add(a, uint32(cL)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(rV)
	goto le
bH:
	Fn4147(m, 16960581, 569)
	a = m.M
	iT = -1
	goto bI
k5:
	GG = Fn1566(m, dz, v)
	a = m.M
	iT = GG
	goto bI
k6:
	cN = b + 184
	fN = Fn12722(m, 8)
	a = m.M
	if fN != 0 {
		goto lt
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k8:
	Fn11406(m, cM+4)
	a = m.M
	goto bJ
lt:
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(fN))) = 19765396
	sa = 0
	*(*uint8)(unsafe.Add(a, uint32(cN)+28)) = uint8(sa)
	*(*int32)(unsafe.Add(a, uint32(cN)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cN)+20)) = fN
	*(*int32)(unsafe.Add(a, uint32(cN)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(sa)
	goto k9
c9:
	Fn8670(m, GV, b6+8)
	a = m.M
	goto ad
lu:
	sq = 4
	Fn8571(m, sq, sq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lv:
	Fn8570(m, fP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	sn = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < sn {
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = sn + 1
lw:
	iU = Fn12722(m, 4)
	a = m.M
	if iU == 0 {
		goto lu
	}
	so = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+36)) = uint8(so)
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = iU
	sp = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = sp
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+8)) = uint8(so)
	*(*int32)(unsafe.Add(a, uint32(iU))) = fO
	iV = sp
	goto ae
da:
	fP = Fn4125(m)
	a = m.M
	if fP == 0 {
		goto lx
	}
	G5 = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	G6 = *(*int32)(unsafe.Add(a, _consts[26]))
	if G6 == 2 {
		goto ly
	}
	Fn8564(m, aV+63)
	a = m.M
ly:
	G7 = *(*int32)(unsafe.Add(a, _consts[27]))
	if G5 == G7 {
		goto lv
	}
	Fn8565(m, aV+24, fP)
	a = m.M
lz:
	fQ = aV + 24
	RK = *(*int64)(unsafe.Add(a, uint32(fQ)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = RK
	RL = *(*int64)(unsafe.Add(a, uint32(fQ)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = RL
	RM = *(*int64)(unsafe.Add(a, uint32(fQ)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = RM
	RN = *(*int64)(unsafe.Add(a, uint32(fQ)))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = RN
	iV = 1
	goto ae
lx:
	Fn8566(m, aV+24)
	a = m.M
	goto lz
dc:
	r = *(*int32)(unsafe.Add(a, uint32(b)+372))
	sr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < sr {
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = sr + 1
lA:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if iW != G9 {
		goto bP
	}
	Ha = m.G0
	b7 = Ha - 16
	m.G0 = b7
	iX = 4
	ss = *(*int32)(unsafe.Add(a, uint32(d0)))
	Hb = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	st = ss << 1
	if uint32(iX) < uint32(st) {
		goto lB
	}
	iY = iX
lC:
	su = 4
	Fn8635(m, b7+iX, ss, Hb, iY, su, su)
	a = m.M
	Hc = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if Hc != 1 {
		goto lD
	}
	Hd = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	He = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	Fn8633(m, Hd, He)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(Hg+iW<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iW + 1
	sv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	iZ = *(*int32)(unsafe.Add(a, uint32(sv+4)))
	if iZ == 20193232 {
		goto F
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(iZ+84)))
	if Hh&536870912 != 0 {
		goto F
	}
	Hi = Fn2627(m, iZ, 20193232)
	a = m.M
	if Hi != 0 {
		goto F
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	sw = -1
lE:
	switch sw {
	case 0:
		goto lF
	case 1:
		goto lG
	default:
	}
	Hk = m.G0
	i0 = Hk - 16
	m.G0 = i0
	fR = Fn4125(m)
	a = m.M
	if fR == 0 {
		wf = 0
		goto lH
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	Hm = *(*int32)(unsafe.Add(a, _consts[26]))
	if Hm == 2 {
		goto lI
	}
	Fn8564(m, i0+15)
	a = m.M
lI:
	Hn = *(*int32)(unsafe.Add(a, _consts[27]))
	if Hl == Hn {
		goto lJ
	}
	Fn8565(m, b+376, fR)
	a = m.M
	wf = 1
lH:
	*(*int64)(unsafe.Add(a, uint32(b+368))) = wf
	m.G0 = i0 + 16
	RS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if RS != 1 {
		goto lK
	}
	RT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = RT
	RU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = RU
	RV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = RV
	RW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = RW
lL:
	wg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+262)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+286)) = wj
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = wj
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = wi
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = wh
	*(*int64)(unsafe.Add(a, uint32(e))) = wg
g:
	tm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < tm {
		goto d
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = tn
	if tn != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
	goto d
lB:
	iY = st
	goto lC
lD:
	Hf = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	*(*int32)(unsafe.Add(a, uint32(d0))) = iY
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = Hf
	m.G0 = b7 + 16
	goto bP
bQ:
	tk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < tk {
		gq = f6
		cZ = o
		goto o
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = tl
	if tl != 0 {
		gq = f6
		cZ = o
		goto o
	}
	Fn2144(m, r)
	a = m.M
	gq = f6
	cZ = o
	goto o
lM:
	Fn8570(m, f4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lN:
	Fn8570(m, fV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lG:
	s8 = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741824 <= s8 {
		goto lO
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = s8 + 1
lO:
	s9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Ib = 20198636
	jb = *(*int32)(unsafe.Add(a, uint32(s9+4)))
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(jb+87))))
	if Ic&32 != 0 {
		goto lP
	}
	if jb == 20193232 {
		goto lQ
	}
	Id = Fn2627(m, jb, 20193232)
	a = m.M
	if Id == 0 {
		goto lR
	}
lQ:
	Ie = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn4116(m, Ie, 16792923)
	a = m.M
	dD = -1
bR:
	Ig = base.B2i32(-1 < dD)
	if -1 < dD {
		goto lS
	}
	Ih = 0
	Ii = *(*int32)(unsafe.Add(a, _consts[25]))
	tc = Ii + 88
	f4 = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = Ih
	if f4 == 0 {
		goto lT
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	Ik = *(*int32)(unsafe.Add(a, _consts[26]))
	if Ik == 2 {
		goto lU
	}
	Il = 0
	Im = m.G0
	cV = Im - 16
	m.G0 = cV
	td = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = Il
	te = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = te
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = td
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = b + 495
	In = *(*int32)(unsafe.Add(a, _consts[26]))
	if In != 2 {
		goto lV
	}
	Fn4273(m, te)
	a = m.M
	Io = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = td
	Ip = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if Ip == Io {
		goto bS
	}
	Fn8563(m)
	a = m.M
bS:
	m.G0 = cV + 16
lU:
	Iq = *(*int32)(unsafe.Add(a, _consts[27]))
	if Ij == Iq {
		goto lM
	}
	tf = 0
	Ir = m.G0
	tg = 48
	C = Ir - tg
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = f4
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(tf)
	*(*uint8)(unsafe.Add(a, uint32(C)+36)) = uint8(tf)
	Is = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+47)) = uint8(Is)
	Fn11411(m, C+36, C+47)
	a = m.M
	So = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = So
	Sp = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Sp
	Sq = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Sq
	Sr = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = Sr
	m.G0 = C + tg
	Ss = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Ss
	St = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = St
	Su = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Su
	Sv = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Sv
lW:
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Sw
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Sx
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Sy
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Sz
lS:
	ti = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < ti {
		goto bT
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, _consts[28])) = tj
	if tj != 0 {
		goto bT
	}
	Fn2144(m, 20198636)
	a = m.M
bT:
	if -1 < dD {
		goto lX
	}
	SA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = SA
	SB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = SB
	SC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = SC
	SD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(e))) = SD
	goto g
lF:
	Ho = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i1 = *(*int32)(unsafe.Add(a, uint32(Ho)))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 0
	i2 = b + 416
	Hp = m.G0
	b8 = Hp - 16
	m.G0 = b8
	i3 = *(*int32)(unsafe.Add(a, uint32(i1+4)))
	if i3 == 20193232 {
		goto G
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(i3+84)))
	if Hq&536870912 != 0 {
		goto G
	}
	Hr = Fn2627(m, i3, 20193232)
	a = m.M
	if Hr != 0 {
		goto G
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i2))) = 0
	cQ = -1
bU:
	m.G0 = b8 + 16
	if -1 < cQ {
		goto lY
	}
	Hy = 0
	Hz = *(*int32)(unsafe.Add(a, _consts[25]))
	sL = Hz + 88
	fV = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = Hy
	if fV == 0 {
		goto lZ
	}
	HA = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	HB = *(*int32)(unsafe.Add(a, _consts[26]))
	if HB == 2 {
		goto l0
	}
	HC = 0
	HD = m.G0
	cR = HD - 16
	m.G0 = cR
	sM = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = HC
	sN = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = sN
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = sM
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = b + 495
	HE = *(*int32)(unsafe.Add(a, _consts[26]))
	if HE != 2 {
		goto l1
	}
	Fn4273(m, sN)
	a = m.M
	HF = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = sM
	HG = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if HG == HF {
		goto bV
	}
	Fn8563(m)
	a = m.M
bV:
	m.G0 = cR + 16
l0:
	HH = *(*int32)(unsafe.Add(a, _consts[27]))
	if HA == HH {
		goto lN
	}
	fW = b + 376
	sO = 0
	HI = m.G0
	sP = 48
	B = HI - sP
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = fV
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(sO)
	*(*uint8)(unsafe.Add(a, uint32(B)+36)) = uint8(sO)
	HJ = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+47)) = uint8(HJ)
	Fn11411(m, B+36, B+47)
	a = m.M
	RX = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(fW)+24)) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(fW)+16)) = RY
	RZ = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(fW)+8)) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(fW))) = R0
	m.G0 = B + sP
	R1 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R2
	R3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R3
	R4 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = R4
l2:
	wk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = wn
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = wn
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = wm
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = wl
	*(*int64)(unsafe.Add(a, uint32(e))) = wk
	goto g
F:
	Hj = Fn1831(m, sv, r)
	a = m.M
	sw = Hj
	goto lE
lJ:
	Fn8570(m, fR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lK:
	cO = b + 448
	fS = Fn12722(m, 8)
	a = m.M
	if fS != 0 {
		goto l3
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l4:
	goto lL
l3:
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(fS))) = 19765396
	sx = 0
	*(*uint8)(unsafe.Add(a, uint32(cO)+28)) = uint8(sx)
	*(*int32)(unsafe.Add(a, uint32(cO)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cO)+20)) = fS
	*(*int32)(unsafe.Add(a, uint32(cO)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cO)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(sx)
	goto l4
lY:
	HK = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if cQ != 0 {
		goto l5
	}
	U = 0
l6:
	if cQ == 0 {
		goto l7
	}
	if U != 20198636 {
		goto l8
	}
l7:
	i4 = 4
	HL = m.G0
	sR = HL - 16
	m.G0 = sR
	i5 = Fn12722(m, i4)
	a = m.M
	if i5 != 0 {
		goto l9
	}
	Fn8571(m, i4, i4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Hs = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if Hs != 20225472 {
		goto ma
	}
	sy = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if sy != -1 {
		sH = sy
		goto bW
	}
ma:
	sz = Fn2165(m, r)
	a = m.M
	if sz != -1 {
		sH = sz
		goto bW
	}
	cP = Fn4125(m)
	a = m.M
	Ht = *(*int32)(unsafe.Add(a, uint32(cP+4)))
	sA = *(*int32)(unsafe.Add(a, _consts[29]))
	if Ht == sA {
		goto mb
	}
	Fn4105(m, cP)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(i2))) = 0
	cQ = -1
	goto bU
bW:
	Hx = Fn1781(m, i1, r, sH, b8+12)
	a = m.M
	if Hx != -3 {
		goto mc
	}
	fT = 0
	fU = -1
I:
	*(*int32)(unsafe.Add(a, uint32(i2))) = fT
	cQ = fU
	goto bU
mb:
	sB = *(*int32)(unsafe.Add(a, uint32(i1+4)))
	if sB != 20193232 {
		goto md
	}
	sD = 17036955
	sE = sA
me:
	*(*int32)(unsafe.Add(a, uint32(b8))) = r
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = cP
	Hw = Fn4103(m, sE, sD, b8)
	a = m.M
	sF = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < sF {
		goto H
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = sG
	if sG != 0 {
		goto H
	}
	Fn2144(m, cP)
	a = m.M
	goto H
md:
	Hu = Fn2627(m, sB, 20193232)
	a = m.M
	if Hu != 0 {
		goto mf
	}
	sC = 17036996
mg:
	Hv = *(*int32)(unsafe.Add(a, _consts[29]))
	sD = sC
	sE = Hv
	goto me
mf:
	sC = 17036955
	goto mg
mc:
	dA = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if dA == 0 {
		sI = 0
		fT = sI
		fU = sI
		goto I
	}
	sJ = 1
	sK = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < sK {
		fT = dA
		fU = sJ
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = sK + 1
	fT = dA
	fU = sJ
	goto I
lZ:
	cS = b + 448
	fX = Fn12722(m, 8)
	a = m.M
	if fX != 0 {
		goto mh
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l1:
	Fn11406(m, cR+4)
	a = m.M
	goto bV
mh:
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(fX))) = 19765396
	sQ = 0
	*(*uint8)(unsafe.Add(a, uint32(cS)+28)) = uint8(sQ)
	*(*int32)(unsafe.Add(a, uint32(cS)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cS)+20)) = fX
	*(*int32)(unsafe.Add(a, uint32(cS)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cS)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(sQ)
	goto l2
l5:
	U = HK
	goto l6
l8:
	dB = b + 368
	HM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	HN = m.G0
	cT = HN - 48
	m.G0 = cT
	HO = Fn1807(m, HM, r, d)
	a = m.M
	if -1 < HO {
		wo = 0
		goto mi
	}
	fY = Fn4125(m)
	a = m.M
	if fY == 0 {
		goto mj
	}
	HP = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	HQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if HQ == 2 {
		goto mk
	}
	Fn8564(m, cT+47)
	a = m.M
mk:
	HR = *(*int32)(unsafe.Add(a, _consts[27]))
	if HP == HR {
		goto ml
	}
	Fn8565(m, cT+8, fY)
	a = m.M
mm:
	fZ = cT + 8
	R5 = *(*int64)(unsafe.Add(a, uint32(fZ)+24))
	*(*int64)(unsafe.Add(a, uint32(dB)+32)) = R5
	R6 = *(*int64)(unsafe.Add(a, uint32(fZ)+16))
	*(*int64)(unsafe.Add(a, uint32(dB)+24)) = R6
	R7 = *(*int64)(unsafe.Add(a, uint32(fZ)+8))
	*(*int64)(unsafe.Add(a, uint32(dB)+16)) = R7
	R8 = *(*int64)(unsafe.Add(a, uint32(fZ)))
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = R8
	wo = 1
mi:
	*(*int64)(unsafe.Add(a, uint32(dB))) = wo
	m.G0 = cT + 48
	R9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if R9 != 1 {
		goto mn
	}
	Sa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Sa
	Sb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Sb
	Sc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Sc
	Sd = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = Sd
	sU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < sU {
		goto g
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = sV
	if sV != 0 {
		goto g
	}
	Fn2144(m, U)
	a = m.M
	goto g
mo:
	*(*int32)(unsafe.Add(a, uint32(i5))) = r
	i6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(i6)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 19582636
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(i6)
	if cQ == i6 {
		goto d
	}
	sS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < sS {
		goto d
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = sT
	if sT != 0 {
		goto d
	}
	Fn2144(m, U)
	a = m.M
	goto d
l9:
	m.G0 = sR + 16
	goto mo
ml:
	Fn8570(m, fY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mj:
	Fn8566(m, cT+8)
	a = m.M
	goto mm
mn:
	aW = b + 184
	f0 = *(*int32)(unsafe.Add(a, uint32(aW)+36))
	if uint32(f0) < 9 {
		goto mp
	}
	sW = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if sW != f0 {
		i7 = sW
		goto mq
	}
	Fn8651(m, aW)
	a = m.M
	HS = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	i7 = HS
mq:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = i7 + 1
	HT = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(HT+i7<<2))) = U
mr:
	dC = b + 368
	aX = b + 184
	HX = 20504728
	HY = m.G0
	cU = HY - 16
	m.G0 = cU
	Se = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(cU)+4)) = Se
	HZ = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cU + 15
	if HZ != 2 {
		goto ms
	}
	s0 = 20504740
mt:
	m.G0 = cU + 16
	H1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s1 = 0
	H2 = m.G0
	aY = H2 - 64
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = s1
	s2 = Fn1799(m, d, H1, aY+12)
	a = m.M
	if s2 < s1 {
		goto mu
	}
	if s2 == 0 {
		goto bX
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(aX)+36))
	if uint32(f1) < 9 {
		goto mv
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if s4 != f1 {
		i9 = s4
		goto mw
	}
	Fn8651(m, aX)
	a = m.M
	H3 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	i9 = H3
mw:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = i9 + 1
	H4 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(H4+i9<<2))) = s3
bX:
	wp = 0
mx:
	*(*int64)(unsafe.Add(a, uint32(dC))) = wp
	m.G0 = aY + 64
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if Sj != 1 {
		goto my
	}
	Sk = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Sk
	Sl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Sl
	Sm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Sm
	Sn = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = Sn
	goto g
mp:
	sX = b + 188
	if f0 == 8 {
		goto mz
	}
	i8 = b + 220
	sY = f0
	sZ = sX
mA:
	*(*int32)(unsafe.Add(a, uint32(sZ+sY<<2))) = U
	HW = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = HW + 1
	goto mr
mz:
	Fn8651(m, aW)
	a = m.M
	HU = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	HV = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	i8 = sX
	sY = HU
	sZ = HV
	goto mA
ms:
	H0 = Fn8648(m, 20504736, cU)
	a = m.M
	s0 = H0
	goto mt
mB:
	Fn8570(m, f2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mv:
	s5 = b + 188
	if f1 == 8 {
		goto mC
	}
	ja = b + 220
	s6 = f1
	s7 = s5
mD:
	*(*int32)(unsafe.Add(a, uint32(s7+s6<<2))) = s3
	Ia = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = Ia + 1
	goto bX
mu:
	f2 = Fn4125(m)
	a = m.M
	if f2 == 0 {
		goto mE
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	H6 = *(*int32)(unsafe.Add(a, _consts[26]))
	if H6 == 2 {
		goto mF
	}
	Fn8564(m, aY+63)
	a = m.M
mF:
	H7 = *(*int32)(unsafe.Add(a, _consts[27]))
	if H5 == H7 {
		goto mB
	}
	Fn8565(m, aY+24, f2)
	a = m.M
mG:
	f3 = aY + 24
	Sf = *(*int64)(unsafe.Add(a, uint32(f3)+24))
	*(*int64)(unsafe.Add(a, uint32(dC)+32)) = Sf
	Sg = *(*int64)(unsafe.Add(a, uint32(f3)+16))
	*(*int64)(unsafe.Add(a, uint32(dC)+24)) = Sg
	Sh = *(*int64)(unsafe.Add(a, uint32(f3)+8))
	*(*int64)(unsafe.Add(a, uint32(dC)+16)) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(f3)))
	*(*int64)(unsafe.Add(a, uint32(dC)+8)) = Si
	wp = 1
	goto mx
mE:
	Fn8566(m, aY+24)
	a = m.M
	goto mG
mC:
	Fn8651(m, aX)
	a = m.M
	H8 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	H9 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	ja = s5
	s6 = H8
	s7 = H9
	goto mD
my:
	f6 = 1
	goto bQ
lP:
	ta = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ta {
		goto mH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ta + 1
mH:
	tb = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < tb {
		goto mI
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = tb + 1
mI:
	If = Fn1792(m, s9, r, Ib)
	a = m.M
	dD = If
	goto bR
lR:
	Fn4147(m, 16960634, 2799)
	a = m.M
	dD = -1
	goto bR
lT:
	cW = b + 448
	f5 = Fn12722(m, 8)
	a = m.M
	if f5 != 0 {
		goto mJ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lV:
	Fn11406(m, cV+4)
	a = m.M
	goto bS
mJ:
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(f5))) = 19765396
	th = 0
	*(*uint8)(unsafe.Add(a, uint32(cW)+28)) = uint8(th)
	*(*int32)(unsafe.Add(a, uint32(cW)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cW)+20)) = f5
	*(*int32)(unsafe.Add(a, uint32(cW)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(th)
	goto lW
lX:
	f6 = 0
	goto bQ
c0:
	Fn8670(m, Iv, b9+8)
	a = m.M
	goto ab
mK:
	Fn8570(m, f8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	tw = b + 188
	if f7 == 8 {
		goto mL
	}
	jd = b + 220
	tx = f7
	ty = tw
mM:
	*(*int32)(unsafe.Add(a, uint32(ty+tx<<2))) = tu
	IL = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = IL + 1
	goto ac
c1:
	f8 = Fn4125(m)
	a = m.M
	if f8 == 0 {
		goto mN
	}
	IG = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	IH = *(*int32)(unsafe.Add(a, _consts[26]))
	if IH == 2 {
		goto mO
	}
	Fn8564(m, a0+63)
	a = m.M
mO:
	II = *(*int32)(unsafe.Add(a, _consts[27]))
	if IG == II {
		goto mK
	}
	Fn8565(m, a0+24, f8)
	a = m.M
mP:
	f9 = a0 + 24
	SK = *(*int64)(unsafe.Add(a, uint32(f9)+24))
	*(*int64)(unsafe.Add(a, uint32(dE)+32)) = SK
	SL = *(*int64)(unsafe.Add(a, uint32(f9)+16))
	*(*int64)(unsafe.Add(a, uint32(dE)+24)) = SL
	SM = *(*int64)(unsafe.Add(a, uint32(f9)+8))
	*(*int64)(unsafe.Add(a, uint32(dE)+16)) = SM
	SN = *(*int64)(unsafe.Add(a, uint32(f9)))
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = SN
	wq = 1
	goto c4
mN:
	Fn8566(m, a0+24)
	a = m.M
	goto mP
mL:
	Fn8651(m, aZ)
	a = m.M
	IJ = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	IK = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	jd = tw
	tx = IJ
	ty = IK
	goto mM
c5:
	ca = b + 368
	IN = 20506520
	IO = m.G0
	cX = IO - 16
	m.G0 = cX
	SS = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(cX)+4)) = SS
	IP = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cX + 15
	if IP != 2 {
		goto mQ
	}
	tz = 20506532
mR:
	m.G0 = cX + 16
	IR = *(*int32)(unsafe.Add(a, uint32(tz)))
	tA = 0
	IS = m.G0
	a1 = IS - 64
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = tA
	tB = Fn1799(m, d, IR, a1+12)
	a = m.M
	if tB < tA {
		goto mS
	}
	if tB == 0 {
		goto mT
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn8657(m, ca, b+184, ga)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < tC {
		goto u
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = tD
	if tD != 0 {
		goto u
	}
	Fn2144(m, ga)
	a = m.M
u:
	m.G0 = a1 + 64
	SX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if SX != 1 {
		goto mU
	}
	SY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = SY
	SZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = SZ
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S0
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S1
	goto a
mQ:
	IQ = Fn8648(m, 20506528, cX)
	a = m.M
	tz = IQ
	goto mR
mV:
	Fn8570(m, gb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mT:
	*(*int64)(unsafe.Add(a, uint32(ca))) = 0
	goto u
mS:
	gb = Fn4125(m)
	a = m.M
	if gb == 0 {
		goto mW
	}
	IT = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	IU = *(*int32)(unsafe.Add(a, _consts[26]))
	if IU == 2 {
		goto mX
	}
	Fn8564(m, a1+63)
	a = m.M
mX:
	IV = *(*int32)(unsafe.Add(a, _consts[27]))
	if IT == IV {
		goto mV
	}
	Fn8565(m, a1+24, gb)
	a = m.M
mY:
	*(*int64)(unsafe.Add(a, uint32(ca))) = 1
	gc = a1 + 24
	ST = *(*int64)(unsafe.Add(a, uint32(gc)+24))
	*(*int64)(unsafe.Add(a, uint32(ca)+32)) = ST
	SU = *(*int64)(unsafe.Add(a, uint32(gc)+16))
	*(*int64)(unsafe.Add(a, uint32(ca)+24)) = SU
	SV = *(*int64)(unsafe.Add(a, uint32(gc)+8))
	*(*int64)(unsafe.Add(a, uint32(ca)+16)) = SV
	SW = *(*int64)(unsafe.Add(a, uint32(gc)))
	*(*int64)(unsafe.Add(a, uint32(ca)+8)) = SW
	goto u
mW:
	Fn8566(m, a1+24)
	a = m.M
	goto mY
mU:
	IW = 20506536
	IX = m.G0
	cY = IX - 16
	m.G0 = cY
	S2 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(cY)+4)) = S2
	IY = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cY + 15
	if IY != 2 {
		goto mZ
	}
	tE = 20506548
m0:
	m.G0 = cY + 16
	I0 = *(*int32)(unsafe.Add(a, uint32(tE)))
	Fn8656(m, b+368, b+184, d, I0)
	a = m.M
	S3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if S3 != 1 {
		q = o
		goto b
	}
	S4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S5
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S6
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S7
	goto a
mZ:
	IZ = Fn8648(m, 20506544, cY)
	a = m.M
	tE = IZ
	goto m0
cT:
	Fn8670(m, I3, cb+8)
	a = m.M
	goto Y
m1:
	Fn8570(m, ge)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	tN = b + 188
	if gd == 8 {
		goto m2
	}
	jf = b + 220
	tO = gd
	tP = tN
m3:
	*(*int32)(unsafe.Add(a, uint32(tP+tO<<2))) = tL
	Jj = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = Jj + 1
	goto Z
cU:
	ge = Fn4125(m)
	a = m.M
	if ge == 0 {
		goto m4
	}
	Je = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	Jf = *(*int32)(unsafe.Add(a, _consts[26]))
	if Jf == 2 {
		goto m5
	}
	Fn8564(m, a3+63)
	a = m.M
m5:
	Jg = *(*int32)(unsafe.Add(a, _consts[27]))
	if Je == Jg {
		goto m1
	}
	Fn8565(m, a3+24, ge)
	a = m.M
m6:
	gf = a3 + 24
	Ta = *(*int64)(unsafe.Add(a, uint32(gf)+24))
	*(*int64)(unsafe.Add(a, uint32(dF)+32)) = Ta
	Tb = *(*int64)(unsafe.Add(a, uint32(gf)+16))
	*(*int64)(unsafe.Add(a, uint32(dF)+24)) = Tb
	Tc = *(*int64)(unsafe.Add(a, uint32(gf)+8))
	*(*int64)(unsafe.Add(a, uint32(dF)+16)) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(gf)))
	*(*int64)(unsafe.Add(a, uint32(dF)+8)) = Td
	wr = 1
	goto cX
m4:
	Fn8566(m, a3+24)
	a = m.M
	goto m6
m2:
	Fn8651(m, a2)
	a = m.M
	Jh = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Ji = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	jf = tN
	tO = Jh
	tP = Ji
	goto m3
cY:
	Jl = 0
	Ti = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = Ti
	Jm = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if Jm == 2 {
		tT = 20506372
		goto m7
	}
	Jn = 20506368
	tQ = b + 448
	Jo = 0
	Jp = m.G0
	cc = Jp - 32
	m.G0 = cc
	tR = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = Jo
	tS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+24)) = tS
	*(*int32)(unsafe.Add(a, uint32(cc)+20)) = tR
	Jq = *(*int32)(unsafe.Add(a, uint32(tQ)+8))
	*(*int32)(unsafe.Add(a, uint32(cc)+16)) = Jq
	Tj = *(*int64)(unsafe.Add(a, uint32(tQ)))
	*(*int64)(unsafe.Add(a, uint32(cc)+8)) = Tj
	Jr = *(*int32)(unsafe.Add(a, _consts[92]))
	if Jr != 2 {
		goto m8
	}
	Fn4273(m, tS)
	a = m.M
	Js = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = tR
	Jt = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if Jt == Js {
		goto bY
	}
	Fn8563(m)
	a = m.M
bY:
	m.G0 = cc + 32
	tT = 20506372
m7:
	dG = b + 368
	a4 = b + 184
	Ju = *(*int32)(unsafe.Add(a, uint32(tT)))
	tU = 0
	Jv = m.G0
	a5 = Jv - 64
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = tU
	tV = Fn1799(m, d, Ju, a5+12)
	a = m.M
	if tV < tU {
		goto m9
	}
	if tV == 0 {
		goto bZ
	}
	tW = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(a4)+36))
	if uint32(gg) < 9 {
		goto na
	}
	tX = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if tX != gg {
		jg = tX
		goto nb
	}
	Fn8651(m, a4)
	a = m.M
	Jw = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	jg = Jw
nb:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = jg + 1
	Jx = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(Jx+jg<<2))) = tW
bZ:
	ws = 0
nc:
	*(*int64)(unsafe.Add(a, uint32(dG))) = ws
	m.G0 = a5 + 64
	To = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if To != 1 {
		q = o
		goto b
	}
	Tp = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Tp
	Tq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Tq
	Tr = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Tr
	Ts = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Ts
	goto a
m8:
	Fn8670(m, Jn, cc+8)
	a = m.M
	goto bY
nd:
	Fn8570(m, gh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
na:
	tY = b + 188
	if gg == 8 {
		goto ne
	}
	jh = b + 220
	tZ = gg
	t0 = tY
nf:
	*(*int32)(unsafe.Add(a, uint32(t0+tZ<<2))) = tW
	JD = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = JD + 1
	goto bZ
m9:
	gh = Fn4125(m)
	a = m.M
	if gh == 0 {
		goto ng
	}
	Jy = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	Jz = *(*int32)(unsafe.Add(a, _consts[26]))
	if Jz == 2 {
		goto nh
	}
	Fn8564(m, a5+63)
	a = m.M
nh:
	JA = *(*int32)(unsafe.Add(a, _consts[27]))
	if Jy == JA {
		goto nd
	}
	Fn8565(m, a5+24, gh)
	a = m.M
ni:
	gi = a5 + 24
	Tk = *(*int64)(unsafe.Add(a, uint32(gi)+24))
	*(*int64)(unsafe.Add(a, uint32(dG)+32)) = Tk
	Tl = *(*int64)(unsafe.Add(a, uint32(gi)+16))
	*(*int64)(unsafe.Add(a, uint32(dG)+24)) = Tl
	Tm = *(*int64)(unsafe.Add(a, uint32(gi)+8))
	*(*int64)(unsafe.Add(a, uint32(dG)+16)) = Tm
	Tn = *(*int64)(unsafe.Add(a, uint32(gi)))
	*(*int64)(unsafe.Add(a, uint32(dG)+8)) = Tn
	ws = 1
	goto nc
ng:
	Fn8566(m, a5+24)
	a = m.M
	goto ni
ne:
	Fn8651(m, a4)
	a = m.M
	JB = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	JC = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	jh = tY
	tZ = JB
	t0 = JC
	goto nf
cN:
	Fn8670(m, JG, cd+8)
	a = m.M
	goto W
nj:
	Fn8570(m, gk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	t9 = b + 188
	if gj == 8 {
		goto nk
	}
	jj = b + 220
	ua = gj
	ub = t9
nl:
	*(*int32)(unsafe.Add(a, uint32(ub+ua<<2))) = t7
	JW = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = JW + 1
	goto X
cO:
	gk = Fn4125(m)
	a = m.M
	if gk == 0 {
		goto nm
	}
	JR = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	JS = *(*int32)(unsafe.Add(a, _consts[26]))
	if JS == 2 {
		goto nn
	}
	Fn8564(m, a7+63)
	a = m.M
nn:
	JT = *(*int32)(unsafe.Add(a, _consts[27]))
	if JR == JT {
		goto nj
	}
	Fn8565(m, a7+24, gk)
	a = m.M
no:
	gl = a7 + 24
	Tv = *(*int64)(unsafe.Add(a, uint32(gl)+24))
	*(*int64)(unsafe.Add(a, uint32(dH)+32)) = Tv
	Tw = *(*int64)(unsafe.Add(a, uint32(gl)+16))
	*(*int64)(unsafe.Add(a, uint32(dH)+24)) = Tw
	Tx = *(*int64)(unsafe.Add(a, uint32(gl)+8))
	*(*int64)(unsafe.Add(a, uint32(dH)+16)) = Tx
	Ty = *(*int64)(unsafe.Add(a, uint32(gl)))
	*(*int64)(unsafe.Add(a, uint32(dH)+8)) = Ty
	wt = 1
	goto cR
nm:
	Fn8566(m, a7+24)
	a = m.M
	goto no
nk:
	Fn8651(m, a6)
	a = m.M
	JU = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	JV = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	jj = t9
	ua = JU
	ub = JV
	goto nl
cH:
	Fn8670(m, J0, ce+8)
	a = m.M
	goto U
np:
	Fn8570(m, gn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	uk = b + 188
	if gm == 8 {
		goto nq
	}
	jl = b + 220
	ul = gm
	um = uk
nr:
	*(*int32)(unsafe.Add(a, uint32(um+ul<<2))) = ui
	Kg = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = Kg + 1
	goto V
cI:
	gn = Fn4125(m)
	a = m.M
	if gn == 0 {
		goto ns
	}
	Kb = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	Kc = *(*int32)(unsafe.Add(a, _consts[26]))
	if Kc == 2 {
		goto nt
	}
	Fn8564(m, a9+63)
	a = m.M
nt:
	Kd = *(*int32)(unsafe.Add(a, _consts[27]))
	if Kb == Kd {
		goto np
	}
	Fn8565(m, a9+24, gn)
	a = m.M
nu:
	gp = a9 + 24
	TF = *(*int64)(unsafe.Add(a, uint32(gp)+24))
	*(*int64)(unsafe.Add(a, uint32(dI)+32)) = TF
	TG = *(*int64)(unsafe.Add(a, uint32(gp)+16))
	*(*int64)(unsafe.Add(a, uint32(dI)+24)) = TG
	TH = *(*int64)(unsafe.Add(a, uint32(gp)+8))
	*(*int64)(unsafe.Add(a, uint32(dI)+16)) = TH
	TI = *(*int64)(unsafe.Add(a, uint32(gp)))
	*(*int64)(unsafe.Add(a, uint32(dI)+8)) = TI
	wu = 1
	goto cL
ns:
	Fn8566(m, a9+24)
	a = m.M
	goto nu
nq:
	Fn8651(m, a8)
	a = m.M
	Ke = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	Kf = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	jl = uk
	ul = Ke
	um = Kf
	goto nr
cE:
	us = *(*int32)(unsafe.Add(a, uint32(un)+8))
	ut = *(*int32)(unsafe.Add(a, uint32(b+188)))
	if ut == 0 {
		goto nv
	}
	jp = us
	uu = ut
nw:
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	uv = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < uv {
		goto b0
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = uw
	if uw != 0 {
		goto b0
	}
	Fn2144(m, jq)
	a = m.M
b0:
	ux = uu + -1
	if ux != 0 {
		jp = jp + 4
		uu = ux
		goto nw
	}
nv:
	Fn12725(m, us)
	a = m.M
	goto S
R:
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ju = jr * 12
	gr = Ko + ju
	*(*int32)(unsafe.Add(a, uint32(gr)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = kU
	*(*uint8)(unsafe.Add(a, uint32(gr)+1)) = uint8(gq)
	uE = 1
	*(*uint8)(unsafe.Add(a, uint32(gr))) = uint8(uE)
	jv = jr + uE
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jv
	TS = *(*int64)(unsafe.Add(a, uint32(dY)))
	*(*int64)(unsafe.Add(a, uint32(c))) = TS
	TT = *(*int64)(unsafe.Add(a, uint32(dY)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = TT
	TU = *(*int64)(unsafe.Add(a, uint32(dY)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = TU
	Kp = *(*int32)(unsafe.Add(a, uint32(dY)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Kp
	Kq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = Kq
	gs = *(*int32)(unsafe.Add(a, uint32(b)+188))
	V = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Kr = base.B2i32(8 < uint32(V))
	if 8 < uint32(V) {
		goto nx
	}
	jw = V
ny:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = jw
	uF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = uF
	if 8 < uint32(V) {
		goto nz
	}
	uG = uF
nA:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = uG
	if 8 < uint32(V) {
		goto nB
	}
	gt = gs
nC:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gt
	if jw == 0 {
		goto J
	}
	if uint32(V) < 9 {
		goto nD
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(b)+376))
	Kt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jx = ju + 16
	jy = Ks + gs<<2 + -4
	jz = gs + -1
	jA = jv
	gu = Kt
nE:
	Ku = *(*int32)(unsafe.Add(a, uint32(jy)))
	if jA != gu {
		uL = gu
		goto b1
	}
	uH = jz + 1
	if uH != 0 {
		goto nF
	}
	jB = -1
nG:
	Kv = m.G0
	cg = Kv - 16
	m.G0 = cg
	jC = jB + gu
	if uint32(jB) <= uint32(jC) {
		goto nH
	}
	uI = 0
	Fn8633(m, uI, uI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nI:
	goto R
cA:
	jt = uD
	goto cB
cC:
	Kn = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = jt
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Kn
	m.G0 = cf + 16
	goto nI
nx:
	jw = gs
	goto ny
nz:
	uG = V
	goto nA
nB:
	gt = 0
	goto nC
J:
	if uint32(V) < 9 {
		goto nJ
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if gt == 0 {
		goto nK
	}
	u2 = gt
	jO = u1
nL:
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	u3 = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < u3 {
		goto b2
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = u4
	if u4 != 0 {
		goto b2
	}
	Fn2144(m, jP)
	a = m.M
b2:
	u5 = u2 + -1
	if u5 != 0 {
		u2 = u5
		jO = jO + 4
		goto nL
	}
nK:
	Fn12726(m, u1)
	a = m.M
nJ:
	u6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < u6 {
		ci = cZ
		goto e
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = u7
	if u7 != 0 {
		ci = cZ
		goto e
	}
	Fn2144(m, R)
	a = m.M
	ci = cZ
	goto e
nD:
	KE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gv = V + -1
	jG = ju + 16
	jH = b + 368 + V<<2
	jI = jv
	gw = KE
nM:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gv
	KF = *(*int32)(unsafe.Add(a, uint32(jH)))
	if jI != gw {
		uV = gw
		goto b3
	}
	uR = gv + 1
	if uR != 0 {
		goto nN
	}
	jJ = -1
nO:
	KG = m.G0
	ch = KG - 16
	m.G0 = ch
	jK = jJ + gw
	if uint32(jJ) <= uint32(jK) {
		goto nP
	}
	uS = 0
	Fn8633(m, uS, uS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nQ:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 0
	goto J
b1:
	KC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	uM = KC + jx
	*(*int32)(unsafe.Add(a, uint32(uM))) = Ku
	uN = -4
	KD = 0
	*(*uint8)(unsafe.Add(a, uint32(uM+uN))) = uint8(KD)
	uO = jA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = uO
	uP = -1
	uQ = jz + uP
	if uQ != uP {
		jx = jx + 12
		jy = jy + uN
		jz = uQ
		jA = uO
		gu = uL
		goto nE
	}
	goto nQ
nF:
	jB = uH
	goto nG
nR:
	KB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	uL = KB
	goto b1
nH:
	jD = 4
	uJ = *(*int32)(unsafe.Add(a, uint32(F)))
	Kw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	uK = uJ << 1
	if uint32(jC) < uint32(uK) {
		goto nS
	}
	jE = jC
nT:
	if uint32(jE) < uint32(jD) {
		goto nU
	}
	jF = jE
nV:
	Fn8635(m, cg+jD, uJ, Kw, jF, 4, 12)
	a = m.M
	Kx = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if Kx != 1 {
		goto nW
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	Kz = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	Fn8633(m, Ky, Kz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nS:
	jE = uK
	goto nT
nU:
	jF = jD
	goto nV
nW:
	KA = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = jF
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = KA
	m.G0 = cg + 16
	goto nR
b3:
	KN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	uW = KN + jG
	*(*int32)(unsafe.Add(a, uint32(uW))) = KF
	uX = -4
	KO = 0
	*(*uint8)(unsafe.Add(a, uint32(uW+uX))) = uint8(KO)
	uY = jI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = uY
	uZ = -1
	u0 = gv + uZ
	if u0 != uZ {
		gv = u0
		jG = jG + 12
		jH = jH + uX
		jI = uY
		gw = uV
		goto nM
	}
	goto J
nN:
	jJ = uR
	goto nO
nX:
	KM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	uV = KM
	goto b3
nP:
	jL = 4
	uT = *(*int32)(unsafe.Add(a, uint32(F)))
	KH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	uU = uT << 1
	if uint32(jK) < uint32(uU) {
		goto nY
	}
	jM = jK
nZ:
	if uint32(jM) < uint32(jL) {
		goto n0
	}
	jN = jM
n1:
	Fn8635(m, ch+jL, uT, KH, jN, 4, 12)
	a = m.M
	KI = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if KI != 1 {
		goto n2
	}
	KJ = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	KK = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	Fn8633(m, KJ, KK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nY:
	jM = uU
	goto nZ
n0:
	jN = jL
	goto n1
n2:
	KL = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = jN
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = KL
	m.G0 = ch + 16
	goto nX
Q:
	Fn2144(m, vq)
	a = m.M
	goto n
cz:
	jW = *(*int32)(unsafe.Add(a, uint32(dJ+8)))
	vo = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < vo {
		goto n
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = vp
	if vp != 0 {
		goto n
	}
	vq = jW
	goto Q
L:
	Fn2144(m, vL)
	a = m.M
	goto l
cr:
	j1 = *(*int32)(unsafe.Add(a, uint32(dK+8)))
	vJ = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < vJ {
		goto l
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = vK
	if vK != 0 {
		goto l
	}
	vL = j1
	goto L
}
func Fn10274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ch, pP, b, J, pQ, pR, bB, pS, cV, pT, pU, hL, ci, pV, pW, hM int32
	var fd, do, fe, ff, hN, hO, hP, fg, hQ, pX, hR, fh, fi, pY, pZ, hS int32
	var cj, p0, p1, hT, dp, cW, hU, dq, fj, Y, hV, hW, fk, hX, p2, dr int32
	var ds, hY, p3, A, v, p4, dt, du, p5, p6, hZ, a0, h0, h1, h2, h3 int32
	var h4, fl, h5, p7, h6, p8, w, p9, fm, dv, h7, qa, ck, qb, cl, h8 int32
	var h9, qc, O, ia, qd, fn, qe, qf, ib, qg, bC, qh, qi, ic, cm, qj int32
	var cX, qk, ql, id, ie, ig, cn, ih, dw, ii, bD, qm, qn, qo, fo, ij int32
	var ik, il, im, in, G, H, qp, qq, io, fp, ip, qr, qs, iq, fq, ir int32
	var dx, is, fr, it, cY, fs, iu, iv, iw, ix, x, ft, iy, iz, s, cZ int32
	var u, co, cp, cq, iA, dy, qt, qu, qv, qw, qx, Z, qy, c0, cr, qz int32
	var cs, iB, qA, dz, qB, qC, qD, dA, iC, iD, iE, iF, qE, iG, qF, iH int32
	var fu, dB, qG, bE, fv, iI, qH, iJ, fw, iK, qI, qJ, qK, qL, qM, iL int32
	var qN, qO, iM, iN, qP, iO, ct, qQ, dC, dD, qR, bF, fx, iP, fy, iQ int32
	var qS, iR, fz, fA, qT, qU, qV, qW, qX, dE, iS, qY, fB, dF, qZ, q0 int32
	var dG, iT, fC, iU, iV, iW, iX, q1, iY, iZ, i0, fD, fE, fF, fG, bG int32
	var fH, fI, fJ, aa, i1, fK, q2, bH, fL, q3, q4, q5, i2, i3, cu, q6 int32
	var i4, i5, q7, i6, q8, i7, i8, q9, i9, ja, jb, ra, c1, jc, jd, je int32
	var dH, dI, a1, rb, rc, jf, rd, fM, dJ, re, rf, rg, rh, cv, dK, jg int32
	var dL, jh, ji, ri, rj, bI, fN, cw, dM, dN, dO, fO, rk, rl, c2, rm int32
	var dP, jj, rn, dQ, dR, ro, rp, c3, rq, jk, dS, jl, jm, fP, fQ, cx int32
	var rr, dT, dU, rs, rt, c4, ru, jn, dV, fR, jo, jp, fS, dW, fT, cy int32
	var bJ, dX, rv, rw, jq, dY, rx, ry, rz, rA, cz, jr, js, rB, rC, rD int32
	var rE, jt, rF, ju, I, rG, cA, dZ, jv, rH, rI, rJ, a2, bK, P, jw int32
	var jx, jy, rK, rL, rM, fU, jz, jA, d0, bL, bM, bN, bO, jB, jC, fV int32
	var fW, fX, jD, a3, d1, cB, cC, cD, bP, rN, S, cE, jE, jF, fY, rO int32
	var jG, cF, rP, rQ, rR, d2, jH, jI, d3, rS, rT, fZ, cG, f0, jJ, jK int32
	var jL, jM, f1, rU, jN, jO, d4, jP, jQ, jR, rV, rW, rX, f2, jS, jT int32
	var rY, rZ, r0, jU, jV, jW, c5, f3, f4, f5, f6, jX, r1, jY, jZ, r2 int32
	var r3, r4, r5, r6, r7, r8, r9, bQ, sa, c6, cH, sb, cI, j0, sc, d5 int32
	var sd, se, sf, d6, j1, j2, j3, j4, sg, sh, si, j5, sj, sk, j6, j7 int32
	var j8, f7, d7, sl, bR, f8, j9, sm, ka, f9, kb, sn, so, sp, sq, sr int32
	var ss, st, d8, kc, kd, ke, K, kf, kg, su, ga, sv, d9, sw, bS, gb int32
	var kh, sx, ki, gc, sy, sz, sA, sB, kj, sC, ab, sD, kk, gd, ea, kl int32
	var ge, sE, bT, km, kn, sF, sG, eb, sH, sI, ko, kp, kq, sJ, sK, as int32
	var sL, c7, cJ, sM, cK, kr, sN, ec, sO, sP, sQ, ed, ks, kt, ku, kv int32
	var sR, sS, kw, gf, ee, sT, bU, gg, kx, sU, ky, gh, kz, sV, sW, sX int32
	var sY, sZ, kA, s0, s1, kB, kC, s2, s3, s4, kD, c8, s5, ef, eg, s6 int32
	var bV, gi, kE, gj, kF, s7, kG, gk, gl, s8, s9, ta, tb, tc, td, te int32
	var kH, gm, kI, gn, gp, kJ, kK, kL, eh, kM, kN, tf, tg, kO, kP, kQ int32
	var th, ti, gq, kR, tj, tk, gr, kS, cL, tl, gs, tm, ei, tn, bW, gt int32
	var kT, to, kU, gu, tp, tq, tr, ts, tt, T, kV, at, tu, c9, cM, tv int32
	var cN, kW, tw, ej, tx, ty, tz, ek, kX, kY, kZ, k0, tA, tB, k1, gv int32
	var el, tC, bX, gw, k2, tD, k3, gx, k4, tE, tF, tG, tH, tI, k5, tJ int32
	var tK, k6, k7, tL, tM, k8, da, tN, em, en, tO, bY, gy, k9, gz, la int32
	var tP, lb, gA, gB, tQ, tR, tS, tT, tU, tV, tW, lc, gC, ld, gD, gE int32
	var le, lf, lg, gF, eo, tX, bZ, gG, lh, tY, li, gH, tZ, t0, t1, t2 int32
	var t3, lj, ep, lk, eq, ll, lm, ln, lo, t4, er, t5, lp, lq, es, lr int32
	var ls, t6, gI, lt, lu, lv, lw, t7, gJ, t8, et, t9, b0, gK, lx, ua int32
	var ly, gL, ub, uc, ud, ue, uf, ac, ug, E, eu, lz, lA, uh, gM, lB int32
	var lC, ui, uj, lD, lE, uk, db, ul, gN, lF, lG, a4, y, c, F, B int32
	var C, ad, ae, gO, gP, cO, lH, gQ, lI, gR, lJ, ev, af, um, ew, un int32
	var ex, uo, b1, gS, lK, up, lL, gT, uq, ur, us, ut, lM, lN, U, lO int32
	var lP, ey, gU, gV, gW, lQ, gX, lR, ez, uu, uv, eA, uw, b2, gY, lS int32
	var ux, lT, gZ, uy, uz, uA, uB, uC, g0, V, lU, g1, lV, eB, uD, lW int32
	var uE, lX, lY, lZ, l4, b3, l5, a5, l6, l7, uF, g2, uG, uH, t, l8 int32
	var z, l9, uI, uJ, g3, ma, mb, mc, g4, md, uK, a6, uL, me, eC, uM int32
	var mf, mg, mh, L, mi, uN, mj, a7, uO, b4, mk, ml, mm, g5, uP, mn int32
	var eD, uQ, g6, uR, eE, uS, b5, g7, mo, uT, mp, g8, uU, uV, uW, uX int32
	var g9, uY, mq, ha, eF, mr, hb, uZ, b6, ms, mt, u0, u1, eG, u2, u3 int32
	var mu, mv, mw, u4, u5, ag, dc, mx, my, mz, u6, u7, hc, hd, b7, u8 int32
	var mA, ah, u9, dd, mB, mC, mD, eH, va, mE, mF, he, vb, eI, vc, b8 int32
	var hf, mG, vd, mH, hg, ve, vf, vg, vh, vi, mI, vj, mJ, vk, hh, vl int32
	var vm, mK, vn, b9, vo, vp, vq, vr, mL, mM, vs, mN, eJ, vt, vu, mO int32
	var vv, vw, vx, cP, vy, mP, mQ, mR, vz, hi, de, mS, df, vA, cQ, vB int32
	var eK, vC, vD, vE, eL, mT, mU, mV, mW, vF, vG, eM, dg, vH, cR, vI int32
	var mX, mY, mZ, vJ, hj, dh, vK, cS, vL, eN, vM, vN, vO, eO, m0, m1 int32
	var m2, m3, vP, m4, eP, vQ, m5, m6, eQ, m7, hk, vR, ca, m8, m9, vS int32
	var vT, eR, vU, vV, na, nb, nc, vW, vX, N, nd, ne, vY, nf, a8, vZ int32
	var cb, ng, nh, ni, hl, v0, nj, eS, hm, v1, eT, v2, cc, hn, nk, v3 int32
	var nl, ho, v4, v5, v6, v7, hp, v8, nm, nn, eU, no, hq, v9, cd, np int32
	var nq, wa, wb, eV, wc, wd, nr, ns, nt, we, wf, a9, nu, nv, nw, nx int32
	var ny, nz, wg, nA, wh, wi, ba, wj, wk, wl, nB, nC, wm, nD, eW, nE int32
	var nF, hr, nG, wn, nH, wo, nI, hs, nJ, wp, ai, wq, ht, di, hu, nK int32
	var hv, hw, eX, hx, wr, nL, hy, hz, nM, ws, nN, nO, wt, wu, nP, nQ int32
	var nR, wv, eY, ww, wx, wy, nS, wz, eZ, e0, wA, wB, nT, cT, nU, nV int32
	var nW, nX, hA, nY, wC, nZ, wD, dj, n0, e1, n1, n2, hB, n3, wE, hC int32
	var n4, n5, n6, ce, n7, wF, wG, e2, wH, wI, n8, n9, oa, wJ, ob, oc int32
	var od, oe, of, hD, e3, wK, wL, og, oh, oi, oj, ok, ol, om, on, oo int32
	var op, oq, or, os, ot, ou, hE, ov, ow, ox, hF, oy, au, av, aw, ax int32
	var ay, az, aA, W, D, Q, R, aj, X, aB, aC, e4, oz, oA, hG, oB int32
	var wM, hH, oC, oD, oE, cf, oF, wN, wO, e5, wP, wQ, oG, oH, oI, wR int32
	var oJ, oK, oL, oM, hI, e6, wS, wT, oN, oO, oP, oQ, oR, oS, oT, oU int32
	var oV, aD int32
	var dk, dl, d, e, f, g, h, i, j, aE, bb, aF, e7, oW, aG, bc int64
	var oX, aH, bd, ak, aI, e8, be, e9, oY, aJ, bf, oZ, aK, bg, al, bh int64
	var aL, bi, aM, bj, am, bk, aN, bl, aO, bm, an, bn, wU, wV, o0, wW int64
	var wX, wY, wZ, w0, w1, w2, w3, w4, w5, o1, o2, o3, o4, o5, w6, w7 int64
	var w8, w9, o6, xa, xb, xc, xd, cU, hJ, o7, xe, cg, o8, o9, hK, pa int64
	var xf, xg, xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu int64
	var xv, xw, xx, pb, pc, pd, pe, pf, xy, xz, xA, xB, xC, xD, xE, xF int64
	var xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV int64
	var xW, xX, xY, xZ, x0, pg, ph, pi, pj, pk, x1, x2, x3, x4, x5, x6 int64
	var x7, x8, x9, ya, yb, yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym int64
	var yn, yo, pl, pm, pn, po, pp, yp, yq, yr, ys, pq, yt, yu, yv, yw int64
	var yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK, yL, yM int64
	var yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2 int64
	var y3, y4, y5, y6, y7, y8, y9, za, zb, zc, zd, ze, zf, zg, zh, zi int64
	var zj, zk, zl, pr, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv, zw, zx int64
	var zy, zz, zA, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL, zM, zN int64
	var zO, zP, zQ, zR, ps, zS, dm, dn, k, l, n, o, p, q, r, aP int64
	var bo, aQ, fa, pt, aR, bp, pu, aS, bq, ao, aT, fb, br, fc, pv, aU int64
	var bs, pw, aV, bt, ap, bu, aW, bv, aX, bw, aq, bx, aY, by, aZ, bz int64
	var ar, bA, zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, px, py, pz, pA int64
	var pB, z3, z4, z5, z6, z7, z8, z9, Aa, pC, Ab, pD, pE, pF, pG, Ac int64
	var Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar, As int64
	var At, Au, Av, Aw, Ax, pH, pI, pJ, pK, Ay, Az, AA, AB, pL, pM, pN int64
	var pO, AC, AD, AE, AF int64
	_, _, _, _, _, _, _, _, _, _, _, _ = qk, q9, rb, rq, ru, tl, t7, um, uu, uQ, va, vs
	ch = 0
	pP = m.G0
	b = pP - 496
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(ch)
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	pQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(pQ)+87)))
	if pR&32 != 0 {
		goto bx
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	pS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cV = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < cV {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = cV + 1
	if cV == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = cV
	if cV != 0 {
		goto A
	}
	Fn2144(m, 20190240)
	a = m.M
A:
	pT = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if pT == 3 {
		hM = 20512664
		goto by
	}
	pU = m.G0
	hL = 16
	ci = pU - hL
	m.G0 = ci
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = 19602384
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = 19601556
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = 0
	Fn8573(m, b+416, 20512624, 4599, 19579800, 10, ci+4)
	a = m.M
	m.G0 = ci + hL
	pV = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if pV != 0 {
		goto bz
	}
	pW = *(*int32)(unsafe.Add(a, uint32(b)+420))
	hM = pW
by:
	fd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hM)))
	if fd == do {
		goto ae
	}
	fe = *(*int32)(unsafe.Add(a, uint32(fd+172)))
	if fe != 0 {
		goto bA
	}
	ff = fd
bB:
	if ff != do {
		goto bC
	}
	fi = 1
af:
	if fi != 0 {
		goto ae
	}
	pY = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if pY == 3 {
		hT = 20512664
		goto bD
	}
	pZ = m.G0
	hS = 16
	cj = pZ - hS
	m.G0 = cj
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = 19602384
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = 19601556
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = 0
	Fn8573(m, b+416, 20512624, 4599, 19579800, 10, cj+4)
	a = m.M
	m.G0 = cj + hS
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if p0 != 0 {
		goto bE
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	hT = p1
bD:
	dp = *(*int32)(unsafe.Add(a, uint32(hT)))
	cW = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741824 <= cW {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = cW + 1
	if cW == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = cW
	if cW != 0 {
		goto B
	}
	Fn2144(m, dp)
	a = m.M
B:
	if bB != 0 {
		goto bF
	}
	fj = 1
ag:
	Y = Fn12723(m, 72)
	a = m.M
	if Y == 0 {
		goto bG
	}
	hV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hV {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hV + 1
bH:
	hW = -1
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = hW
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = bB
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = fj
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = bB
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = -2147483634
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(Y))) = hW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	aD = b
c:
	m.G0 = aD + 496
	return
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	qc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qc
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ia = *(*int32)(unsafe.Add(a, _consts[6]))
	if ia != 0 {
		fn = ia
		goto bI
	}
	qd = Fn8643(m)
	a = m.M
	fn = qd
bI:
	qe = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(fn)))
	ib = *(*int32)(unsafe.Add(a, _consts[7]))
	if ib != 0 {
		bC = ib
		goto bJ
	}
	qg = Fn8644(m)
	a = m.M
	bC = qg
bJ:
	qh = *(*int32)(unsafe.Add(a, uint32(qe)+12))
	qi = m.T0[qh].(func(*base.Module, int32) int32)(m, qf)
	a = m.M
	ic = 8
	dk = *(*int64)(unsafe.Add(a, uint32(bC+ic)))
	dl = dk ^ base.I64_extend_i32_u(qi)
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	aE = -6364136223846793006
	bb = (dl<<(uint(d)%64) | dl&e<<(uint(f)%64) | (dl&g<<(uint(h)%64) | dl&i<<(uint(j)%64)) | (int64(uint64(dk)>>(uint(j)%64))&i | int64(uint64(dk)>>(uint(h)%64))&g | (int64(uint64(dk)>>(uint(f)%64))&e | int64(uint64(dk)>>(uint(d)%64))))) * aE
	aF = 3278503208170049880
	e7 = bb<<(uint(d)%64) | bb&e<<(uint(f)%64) | (bb&g<<(uint(h)%64) | bb&i<<(uint(j)%64)) | (int64(uint64(bb)>>(uint(j)%64))&i | int64(uint64(bb)>>(uint(h)%64))&g | (int64(uint64(bb)>>(uint(f)%64))&e | int64(uint64(bb)>>(uint(d)%64)))) ^ dl*aF
	oW = *(*int64)(unsafe.Add(a, uint32(bC)+56))
	aG = e7 ^ oW
	bc = (aG<<(uint(d)%64) | aG&e<<(uint(f)%64) | (aG&g<<(uint(h)%64) | aG&i<<(uint(j)%64)) | (int64(uint64(aG)>>(uint(j)%64))&i | int64(uint64(aG)>>(uint(h)%64))&g | (int64(uint64(aG)>>(uint(f)%64))&e | int64(uint64(aG)>>(uint(d)%64))))) * aE
	oX = *(*int64)(unsafe.Add(a, uint32(bC)+32))
	aH = aG*aF ^ (bc<<(uint(d)%64) | bc&e<<(uint(f)%64) | (bc&g<<(uint(h)%64) | bc&i<<(uint(j)%64)) | (int64(uint64(bc)>>(uint(j)%64))&i | int64(uint64(bc)>>(uint(h)%64))&g | (int64(uint64(bc)>>(uint(f)%64))&e | int64(uint64(bc)>>(uint(d)%64))))) ^ oX
	bd = (aH<<(uint(d)%64) | aH&e<<(uint(f)%64) | (aH&g<<(uint(h)%64) | aH&i<<(uint(j)%64)) | (int64(uint64(aH)>>(uint(j)%64))&i | int64(uint64(aH)>>(uint(h)%64))&g | (int64(uint64(aH)>>(uint(f)%64))&e | int64(uint64(aH)>>(uint(d)%64))))) * aE
	ak = bd<<(uint(d)%64) | bd&e<<(uint(f)%64) | (bd&g<<(uint(h)%64) | bd&i<<(uint(j)%64)) | (int64(uint64(bd)>>(uint(j)%64))&i | int64(uint64(bd)>>(uint(h)%64))&g | (int64(uint64(bd)>>(uint(f)%64))&e | int64(uint64(bd)>>(uint(d)%64)))) ^ aH*aF
	aI = *(*int64)(unsafe.Add(a, uint32(bC)))
	e8 = aI ^ -1
	be = (ak<<(uint(d)%64) | ak&e<<(uint(f)%64) | (ak&g<<(uint(h)%64) | ak&i<<(uint(j)%64)) | (int64(uint64(ak)>>(uint(j)%64))&i | int64(uint64(ak)>>(uint(h)%64))&g | (int64(uint64(ak)>>(uint(f)%64))&e | int64(uint64(ak)>>(uint(d)%64))))) * e8
	e9 = aI<<(uint(d)%64) | aI&e<<(uint(f)%64) | (aI&g<<(uint(h)%64) | aI&i<<(uint(j)%64)) | (int64(uint64(aI)>>(uint(j)%64))&i | int64(uint64(aI)>>(uint(h)%64))&g | (int64(uint64(aI)>>(uint(f)%64))&e | int64(uint64(aI)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_rotl(be<<(uint(d)%64)|be&e<<(uint(f)%64)|(be&g<<(uint(h)%64)|be&i<<(uint(j)%64))|(int64(uint64(be)>>(uint(j)%64))&i|int64(uint64(be)>>(uint(h)%64))&g|(int64(uint64(be)>>(uint(f)%64))&e|int64(uint64(be)>>(uint(d)%64))))^ak*e9, ak)
	oY = *(*int64)(unsafe.Add(a, uint32(bC)+48))
	aJ = e7 ^ oY
	bf = (aJ<<(uint(d)%64) | aJ&e<<(uint(f)%64) | (aJ&g<<(uint(h)%64) | aJ&i<<(uint(j)%64)) | (int64(uint64(aJ)>>(uint(j)%64))&i | int64(uint64(aJ)>>(uint(h)%64))&g | (int64(uint64(aJ)>>(uint(f)%64))&e | int64(uint64(aJ)>>(uint(d)%64))))) * aE
	oZ = *(*int64)(unsafe.Add(a, uint32(bC)+40))
	aK = aJ*aF ^ (bf<<(uint(d)%64) | bf&e<<(uint(f)%64) | (bf&g<<(uint(h)%64) | bf&i<<(uint(j)%64)) | (int64(uint64(bf)>>(uint(j)%64))&i | int64(uint64(bf)>>(uint(h)%64))&g | (int64(uint64(bf)>>(uint(f)%64))&e | int64(uint64(bf)>>(uint(d)%64))))) ^ oZ
	bg = (aK<<(uint(d)%64) | aK&e<<(uint(f)%64) | (aK&g<<(uint(h)%64) | aK&i<<(uint(j)%64)) | (int64(uint64(aK)>>(uint(j)%64))&i | int64(uint64(aK)>>(uint(h)%64))&g | (int64(uint64(aK)>>(uint(f)%64))&e | int64(uint64(aK)>>(uint(d)%64))))) * aE
	al = bg<<(uint(d)%64) | bg&e<<(uint(f)%64) | (bg&g<<(uint(h)%64) | bg&i<<(uint(j)%64)) | (int64(uint64(bg)>>(uint(j)%64))&i | int64(uint64(bg)>>(uint(h)%64))&g | (int64(uint64(bg)>>(uint(f)%64))&e | int64(uint64(bg)>>(uint(d)%64)))) ^ aK*aF
	bh = (al<<(uint(d)%64) | al&e<<(uint(f)%64) | (al&g<<(uint(h)%64) | al&i<<(uint(j)%64)) | (int64(uint64(al)>>(uint(j)%64))&i | int64(uint64(al)>>(uint(h)%64))&g | (int64(uint64(al)>>(uint(f)%64))&e | int64(uint64(al)>>(uint(d)%64))))) * e8
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = base.I64_rotl(bh<<(uint(d)%64)|bh&e<<(uint(f)%64)|(bh&g<<(uint(h)%64)|bh&i<<(uint(j)%64))|(int64(uint64(bh)>>(uint(j)%64))&i|int64(uint64(bh)>>(uint(h)%64))&g|(int64(uint64(bh)>>(uint(f)%64))&e|int64(uint64(bh)>>(uint(d)%64))))^al*e9, al)
	aL = e7 ^ oZ
	bi = (aL<<(uint(d)%64) | aL&e<<(uint(f)%64) | (aL&g<<(uint(h)%64) | aL&i<<(uint(j)%64)) | (int64(uint64(aL)>>(uint(j)%64))&i | int64(uint64(aL)>>(uint(h)%64))&g | (int64(uint64(aL)>>(uint(f)%64))&e | int64(uint64(aL)>>(uint(d)%64))))) * aE
	aM = oW ^ (aL*aF ^ (bi<<(uint(d)%64) | bi&e<<(uint(f)%64) | (bi&g<<(uint(h)%64) | bi&i<<(uint(j)%64)) | (int64(uint64(bi)>>(uint(j)%64))&i | int64(uint64(bi)>>(uint(h)%64))&g | (int64(uint64(bi)>>(uint(f)%64))&e | int64(uint64(bi)>>(uint(d)%64))))))
	bj = (aM<<(uint(d)%64) | aM&e<<(uint(f)%64) | (aM&g<<(uint(h)%64) | aM&i<<(uint(j)%64)) | (int64(uint64(aM)>>(uint(j)%64))&i | int64(uint64(aM)>>(uint(h)%64))&g | (int64(uint64(aM)>>(uint(f)%64))&e | int64(uint64(aM)>>(uint(d)%64))))) * aE
	am = bj<<(uint(d)%64) | bj&e<<(uint(f)%64) | (bj&g<<(uint(h)%64) | bj&i<<(uint(j)%64)) | (int64(uint64(bj)>>(uint(j)%64))&i | int64(uint64(bj)>>(uint(h)%64))&g | (int64(uint64(bj)>>(uint(f)%64))&e | int64(uint64(bj)>>(uint(d)%64)))) ^ aM*aF
	bk = (am<<(uint(d)%64) | am&e<<(uint(f)%64) | (am&g<<(uint(h)%64) | am&i<<(uint(j)%64)) | (int64(uint64(am)>>(uint(j)%64))&i | int64(uint64(am)>>(uint(h)%64))&g | (int64(uint64(am)>>(uint(f)%64))&e | int64(uint64(am)>>(uint(d)%64))))) * e8
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = base.I64_rotl(bk<<(uint(d)%64)|bk&e<<(uint(f)%64)|(bk&g<<(uint(h)%64)|bk&i<<(uint(j)%64))|(int64(uint64(bk)>>(uint(j)%64))&i|int64(uint64(bk)>>(uint(h)%64))&g|(int64(uint64(bk)>>(uint(f)%64))&e|int64(uint64(bk)>>(uint(d)%64))))^am*e9, am)
	aN = e7 ^ oX
	bl = (aN<<(uint(d)%64) | aN&e<<(uint(f)%64) | (aN&g<<(uint(h)%64) | aN&i<<(uint(j)%64)) | (int64(uint64(aN)>>(uint(j)%64))&i | int64(uint64(aN)>>(uint(h)%64))&g | (int64(uint64(aN)>>(uint(f)%64))&e | int64(uint64(aN)>>(uint(d)%64))))) * aE
	aO = oY ^ (aN*aF ^ (bl<<(uint(d)%64) | bl&e<<(uint(f)%64) | (bl&g<<(uint(h)%64) | bl&i<<(uint(j)%64)) | (int64(uint64(bl)>>(uint(j)%64))&i | int64(uint64(bl)>>(uint(h)%64))&g | (int64(uint64(bl)>>(uint(f)%64))&e | int64(uint64(bl)>>(uint(d)%64))))))
	bm = (aO<<(uint(d)%64) | aO&e<<(uint(f)%64) | (aO&g<<(uint(h)%64) | aO&i<<(uint(j)%64)) | (int64(uint64(aO)>>(uint(j)%64))&i | int64(uint64(aO)>>(uint(h)%64))&g | (int64(uint64(aO)>>(uint(f)%64))&e | int64(uint64(aO)>>(uint(d)%64))))) * aE
	an = bm<<(uint(d)%64) | bm&e<<(uint(f)%64) | (bm&g<<(uint(h)%64) | bm&i<<(uint(j)%64)) | (int64(uint64(bm)>>(uint(j)%64))&i | int64(uint64(bm)>>(uint(h)%64))&g | (int64(uint64(bm)>>(uint(f)%64))&e | int64(uint64(bm)>>(uint(d)%64)))) ^ aO*aF
	bn = (an<<(uint(d)%64) | an&e<<(uint(f)%64) | (an&g<<(uint(h)%64) | an&i<<(uint(j)%64)) | (int64(uint64(an)>>(uint(j)%64))&i | int64(uint64(an)>>(uint(h)%64))&g | (int64(uint64(an)>>(uint(f)%64))&e | int64(uint64(an)>>(uint(d)%64))))) * e8
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = base.I64_rotl(bn<<(uint(d)%64)|bn&e<<(uint(f)%64)|(bn&g<<(uint(h)%64)|bn&i<<(uint(j)%64))|(int64(uint64(bn)>>(uint(j)%64))&i|int64(uint64(bn)>>(uint(h)%64))&g|(int64(uint64(bn)>>(uint(f)%64))&e|int64(uint64(bn)>>(uint(d)%64))))^an*e9, an)
	cm = b + 416
	qj = m.G0
	cX = qj - 16
	m.G0 = cX
	if O != 0 {
		goto bK
	}
	qk = 0
	wU = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = wU
	wV = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(cm))) = wV
bL:
	m.G0 = cX + 16
	wW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w1
	in = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= in {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = in + 1
bM:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = w
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	qp = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(qp)
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if io == 2 {
		goto bN
	}
	fp = io
bO:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if iq == 2 {
		goto bP
	}
	fq = iq
bQ:
	if fq&3 == 2 {
		goto ai
	}
	ir = 1
	if fq&ir != 0 {
		goto ai
	}
	if fp&1 != 0 {
		cY = ir
		goto aj
	}
	dx = Fn12723(m, 8)
	a = m.M
	if dx == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = 73
	*(*int32)(unsafe.Add(a, uint32(dx))) = 19593827
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(is)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dx
	fr = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fr
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(is)
	*(*int32)(unsafe.Add(a, uint32(l0))) = fr
	W = l3
	D = b
	Q = A
	R = v
	aj = fr
	X = w
	aB = G
	aC = H
d:
	*(*uint8)(unsafe.Add(a, uint32(W)+36)) = uint8(aC)
	e4 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = aB
	if e4 == 0 {
		goto C
	}
	oz = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < oz {
		goto C
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = oA
	if oA != 0 {
		goto C
	}
	Fn2144(m, e4)
	a = m.M
C:
	hG = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if hG == 0 {
		goto bS
	}
	oB = hG << 3
	if oB+hG != -17 {
		wM = *(*int32)(unsafe.Add(a, uint32(D)+24))
		Fn12726(m, wM-oB+-8)
		a = m.M
	}
bS:
	hH = D + 12
	oC = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(hH)+8))
	if oD == 0 {
		goto bT
	}
	oE = oD
	cf = oC
bU:
	Fn9357(m, cf+16)
	a = m.M
	oF = cf + 56
	wN = *(*int32)(unsafe.Add(a, uint32(oF)))
	if wN == -1 {
		goto bV
	}
	Fn9358(m, oF)
	a = m.M
bV:
	wO = *(*int32)(unsafe.Add(a, uint32(cf)))
	if wO != -1 {
		goto bW
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	wP = 0
	wQ = *(*int32)(unsafe.Add(a, _consts[10]))
	if wP < wQ {
		goto bX
	}
	Fn8601(m, e5)
	a = m.M
k:
	oI = oE + -1
	if oI != 0 {
		oE = oI
		cf = cf + 72
		goto bU
	}
bT:
	wR = *(*int32)(unsafe.Add(a, uint32(hH)))
	if wR == 0 {
		goto bY
	}
	Fn12725(m, oC)
	a = m.M
bY:
	oJ = *(*int32)(unsafe.Add(a, uint32(D)+292))
	if aj&base.B2i32(oJ != -1) == 0 {
		goto bZ
	}
	oK = *(*int32)(unsafe.Add(a, uint32(D)+296))
	oL = *(*int32)(unsafe.Add(a, uint32(D)+300))
	if oL == 0 {
		goto b0
	}
	oM = oL
	hI = oK
b1:
	e6 = *(*int32)(unsafe.Add(a, uint32(hI)))
	wS = 0
	wT = *(*int32)(unsafe.Add(a, _consts[10]))
	if wS < wT {
		goto b2
	}
	Fn8601(m, e6)
	a = m.M
D:
	oP = oM + -1
	if oP != 0 {
		oM = oP
		hI = hI + 4
		goto b1
	}
b0:
	if oJ != 0 {
		Fn12726(m, oK)
		a = m.M
	}
bZ:
	if aj == 0 {
		goto E
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < oQ {
		goto E
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = oR
	if oR != 0 {
		goto E
	}
	Fn2144(m, X)
	a = m.M
E:
	if Q == 0 {
		goto F
	}
	oS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < oS {
		goto F
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = oT
	if oT != 0 {
		goto F
	}
	Fn2144(m, Q)
	a = m.M
F:
	if R == 0 {
		aD = D
		goto c
	}
	oU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < oU {
		aD = D
		goto c
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = oV
	if oV != 0 {
		aD = D
		goto c
	}
	Fn2144(m, R)
	a = m.M
	aD = D
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h8
	goto ah
al:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	Fn8571(m, 1, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	qb = m.G0
	cl = qb - 16
	m.G0 = cl
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(cl))) = 19579800
	Fn11408(m, b+424)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(cl)
	Fn8594(m, 16963262, cl+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	qa = m.G0
	ck = qa - 16
	m.G0 = ck
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(ck))) = 19579800
	Fn11408(m, b+424)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(ck)
	Fn8594(m, 16963262, ck+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	p4 = 0
	dt = *(*int32)(unsafe.Add(a, _consts[1]))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[4])))
	if du == p4 {
		goto b5
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[4]))) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[5]))) = p6 + -1
	Fn2197(m, du)
	a = m.M
	a0 = du
b6:
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[1]))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1+3836)))
	h3 = h2 + 4
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	fl = a0 + -8
	*(*int32)(unsafe.Add(a, uint32(h4))) = fl
	h5 = a0 + -4
	p7 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h4 | p7&3
	*(*int32)(unsafe.Add(a, uint32(a0+28))) = h0
	*(*int32)(unsafe.Add(a, uint32(a0+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(a0+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = h0
	h6 = h1 + 3824
	p8 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = p8 + 1
	*(*int32)(unsafe.Add(a, uint32(fl))) = h2
	*(*int32)(unsafe.Add(a, uint32(h3))) = fl
	w = a0
b7:
	if w == 0 {
		goto b3
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p9 != 1 {
		goto b8
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1073741823 < uint32(fm) {
		goto al
	}
	dv = fm << 2
	if 2147483645 <= uint32(dv) {
		goto al
	}
	if dv != 0 {
		goto b9
	}
	h8 = 0
	h9 = 4
	goto ak
ae:
	fk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < hX {
		dr = fk
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = hX + 1
	p2 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dr = p2
ca:
	ds = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if ds != 0 {
		goto cb
	}
	A = dr
	v = 0
	goto j
bF:
	dq = Fn12723(m, bB)
	a = m.M
	if dq == 0 {
		goto b4
	}
	if bB == 0 {
		fj = dq
		goto ag
	}
	base.MemoryCopy(m, dq, pS, bB)
	fj = dq
	goto ag
bx:
	hU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hU {
		A = ch
		v = J
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hU + 1
	A = ch
	v = J
	goto j
G:
	fi = fh
	goto af
bA:
	hO = 0
	hP = *(*int32)(unsafe.Add(a, uint32(fe+8)))
	if hP < 1 {
		fh = hO
		goto G
	}
	fg = fe + 16
	hQ = hP
cc:
	pX = *(*int32)(unsafe.Add(a, uint32(fg)))
	if pX == do {
		goto cd
	}
	hR = hQ + -1
	if hR == 0 {
		fh = hO
		goto G
	}
	fg = fg + 4
	hQ = hR
	goto cc
ce:
	fh = base.B2i32(do == 20217688)
	goto G
bC:
	hN = *(*int32)(unsafe.Add(a, uint32(ff+128)))
	if hN != 0 {
		ff = hN
		goto bB
	}
	goto ce
cd:
	fi = 1
	goto af
cb:
	hY = *(*int32)(unsafe.Add(a, uint32(ds)))
	if !(hY <= 1073741823) {
		A = dr
		v = ds
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = hY + 1
	p3 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	A = dr
	v = p3
	goto j
b5:
	hZ = Fn4220(m, 20190240)
	a = m.M
	if hZ != 0 {
		a0 = hZ
		goto b6
	}
	Fn1777(m, 20193444)
	a = m.M
	w = 0
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = -1
	goto ah
b9:
	h7 = Fn12723(m, dv)
	a = m.M
	if h7 != 0 {
		h8 = fm
		h9 = h7
		goto ak
	}
	Fn8571(m, 4, dv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	if uint32(O) < 15 {
		goto cf
	}
	if 536870911 < uint32(O) {
		goto cg
	}
	ql = base.I32_div_u_s(O<<3, int32(7))
	cn = int32(1) << (uint(32-base.I32_clz(ql+-1)) % 32)
ch:
	o0 = base.I64_extend_i32_u(ic) * base.I64_extend_i32_u(cn)
	if base.I32_wrap_i64(int64(uint64(o0)>>32)) != 0 {
		goto l
	}
	ih = base.I32_wrap_i64(o0)
	if 4294967288 < uint32(ih) {
		goto l
	}
	dw = cn + 8
	ii = (ih + 7) & -8
	bD = dw + ii
	if uint32(bD) < uint32(dw) {
		goto l
	}
	if 2147483640 < uint32(bD) {
		goto l
	}
	if bD != 0 {
		goto ci
	}
	ij = 8
cj:
	ik = ij + ii
	if dw == 0 {
		goto ck
	}
	base.MemoryFill(m, ik, int32(255), dw)
ck:
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = 0
	il = cn + -1
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = il
	*(*int32)(unsafe.Add(a, uint32(cm))) = ik
	if uint32(cn) < 9 {
		goto cl
	}
	im = int32(uint32(cn)>>3) * 7
cm:
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = im
	goto bL
l:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	id = 4
	ie = 8
	if uint32(O) < uint32(id) {
		goto cn
	}
	ig = O&ie + ie
co:
	cn = ig
	goto ch
cn:
	ig = id
	goto co
ci:
	if 7 < uint32(bD) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = 0
	qm = Fn12730(m, cX+12, 8, bD)
	a = m.M
	if qm != 0 {
		goto cq
	}
	qn = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	fo = qn
cr:
	if fo != 0 {
		ij = fo
		goto cj
	}
cq:
	Fn8571(m, 8, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	qo = Fn12722(m, bD)
	a = m.M
	fo = qo
	goto cr
cl:
	im = il
	goto cm
bN:
	fp = qq
	goto bO
am:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = au
	D = av
	Q = aw
	R = ax
	aj = 1
	X = ay
	aB = az
	aC = aA
	goto d
an:
	or = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < or {
		goto ao
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = os
	if os != 0 {
		goto ao
	}
	Fn2144(m, z)
	a = m.M
ao:
	ot = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ot {
		goto ap
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ou
	if ou != 0 {
		goto ap
	}
	Fn2144(m, t)
	a = m.M
ap:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ov = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < ov {
		goto aq
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = ow
	if ow != 0 {
		goto aq
	}
	Fn2144(m, hE)
	a = m.M
aq:
	ox = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if ox == 0 {
		au = y
		av = c
		aw = F
		ax = B
		ay = C
		az = ad
		aA = ae
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if hF == 0 {
		au = y
		av = c
		aw = F
		ax = B
		ay = C
		az = ad
		aA = ae
		goto b
	}
	oy = hF << 3
	if oy+hF == -17 {
		au = y
		av = c
		aw = F
		ax = B
		ay = C
		az = ad
		aA = ae
		goto b
	}
	Fn12726(m, ox-oy+-8)
	a = m.M
	au = y
	av = c
	aw = F
	ax = B
	ay = C
	az = ad
	aA = ae
	goto b
m:
	if dc == -2 {
		goto cs
	}
	if 4294967293 < uint32(dc+-1) {
		goto n
	}
	Fn12725(m, ag)
	a = m.M
ct:
	goto an
g:
	wk = *(*int32)(unsafe.Add(a, uint32(y)))
	if wk != 1 {
		goto cu
	}
	wl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	nB = wl
cv:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = nB + gO
	nC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if nC == 0 {
		goto cw
	}
	wm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = wm
	Ax = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Ax
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = nD
	*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(ae)
	eW = *(*int32)(unsafe.Add(a, uint32(y)+28))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = ad
	if eW == nD {
		goto H
	}
	nE = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < nE {
		goto H
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = nF
	if nF != 0 {
		goto H
	}
	Fn2144(m, eW)
	a = m.M
H:
	hr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if hr == 0 {
		goto cx
	}
	nG = hr << 3
	if nG+hr != -17 {
		wn = *(*int32)(unsafe.Add(a, uint32(c)+24))
		Fn12726(m, wn-nG+-8)
		a = m.M
	}
cx:
	ob = 1
cy:
	if ob == 0 {
		goto ar
	}
	oc = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if oc == -1 {
		goto ar
	}
	od = *(*int32)(unsafe.Add(a, uint32(c)+296))
	oe = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if oe == 0 {
		goto cz
	}
	of = oe
	hD = od
cA:
	e3 = *(*int32)(unsafe.Add(a, uint32(hD)))
	wK = 0
	wL = *(*int32)(unsafe.Add(a, _consts[10]))
	if wK < wL {
		goto cB
	}
	Fn8601(m, e3)
	a = m.M
I:
	oi = of + -1
	if oi != 0 {
		of = oi
		hD = hD + 4
		goto cA
	}
cz:
	if oc != 0 {
		Fn12726(m, od)
		a = m.M
	}
ar:
	if nC == 0 {
		goto J
	}
	oj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < oj {
		goto J
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ok
	if ok != 0 {
		goto J
	}
	Fn2144(m, C)
	a = m.M
J:
	if F == 0 {
		goto K
	}
	ol = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ol {
		goto K
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = om
	if om != 0 {
		goto K
	}
	Fn2144(m, F)
	a = m.M
K:
	if B == 0 {
		aD = c
		goto c
	}
	on = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < on {
		aD = c
		goto c
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oo
	if oo != 0 {
		aD = c
		goto c
	}
	Fn2144(m, B)
	a = m.M
	aD = c
	goto c
bR:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if O != 0 {
		goto cC
	}
	y = l3
	c = b
	F = A
	B = v
	C = w
	ad = G
	ae = H
	gO = 0
as:
	if F == 0 {
		goto o
	}
	gP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if uint32(gP) <= uint32(cO) {
		goto o
	}
	lH = F + 16
	if cO == 0 {
		gQ = 1
		lI = lH
		goto cD
	}
	gQ = cO + 1
	lI = lH + cO<<2
cD:
	gR = *(*int32)(unsafe.Add(a, uint32(lI)))
	lJ = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < lJ {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = lJ + 1
cE:
	ev = Fn12723(m, 48)
	a = m.M
	if ev == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = 2
	*(*int64)(unsafe.Add(a, uint32(ev)+8)) = base.I64_extend_i32_u(cO)
	af = c + 424
	um = 0
	yV = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(af))) = yV
	yW = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = yW
	yX = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = yX
	yY = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = yY
	yZ = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(af)+32)) = yZ
	ew = *(*int32)(unsafe.Add(a, uint32(c)+20))
	un = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ew != un {
		goto at
	}
	ex = c + 12
	uo = m.G0
	b1 = uo - 16
	m.G0 = b1
	gS = 4
	lK = *(*int32)(unsafe.Add(a, uint32(ex)))
	up = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	lL = lK << 1
	if uint32(gS) < uint32(lL) {
		goto cF
	}
	gT = gS
cG:
	Fn8635(m, b1+gS, lK, up, gT, 8, 72)
	a = m.M
	uq = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if uq != 1 {
		goto cH
	}
	ur = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	us = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	Fn8633(m, ur, us)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if fp&1 != 0 {
		goto cI
	}
	it = 2
cJ:
	cY = it
	goto aj
bP:
	fq = qs
	goto bQ
cI:
	it = 3
	goto cJ
cC:
	iu = fs + O*76
	iv = 1
	iw = cY & iv
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	x = b + 424
	ft = *(*int32)(unsafe.Add(a, uint32(l2)))
	iy = b + 164
	iz = 0
	s = fs
	cZ = iz
	u = iz
	co = ch
	cp = ch
	cq = ch
au:
	iA = cZ + 1
	dy = s + 76
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(s+73))))
	if qt != 0 {
		goto cK
	}
	qu = *(*int32)(unsafe.Add(a, uint32(s+68)))
	qv = *(*int32)(unsafe.Add(a, uint32(s+60)))
	qw = *(*int32)(unsafe.Add(a, uint32(s+64)))
	Fn10341(m, b+344, qu+8, qv, qw, l3)
	a = m.M
	qx = *(*int32)(unsafe.Add(a, uint32(b)+344))
	switch qx + 1 {
	case 0:
		goto cL
	case 1:
		goto cM
	default:
	case 3:
		goto cN
	}
	yy = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yC
	au = l3
	av = b
	aw = A
	ax = v
	ay = w
	az = G
	aA = H
	goto b
cO:
	y = l3
	c = b
	F = A
	B = v
	C = w
	ad = G
	ae = H
	gO = a4
	goto as
f:
	if dy != iu {
		s = dy
		cZ = iA
		u = a4
		goto au
	}
	goto cO
av:
	uk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = uk
	yS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = yU
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = lE
	db = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = db
	ul = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ul == 0 {
		W = l3
		D = b
		Q = A
		R = v
		aj = db
		X = w
		aB = G
		aC = H
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lF = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < lF {
		W = l3
		D = b
		Q = A
		R = v
		aj = db
		X = w
		aB = G
		aC = H
		goto d
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = lG
	if lG != 0 {
		W = l3
		D = b
		Q = A
		R = v
		aj = db
		X = w
		aB = G
		aC = H
		goto d
	}
	Fn2144(m, gN)
	a = m.M
	W = l3
	D = b
	Q = A
	R = v
	aj = db
	X = w
	aB = G
	aC = H
	goto d
cP:
	yP = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = yR
	ui = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ui
	uj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	lD = uj
	lE = bG
	goto av
a:
	eu = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = jZ
	if eu == 0 {
		goto L
	}
	lz = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < lz {
		goto L
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = lA
	if lA != 0 {
		goto L
	}
	Fn2144(m, eu)
	a = m.M
L:
	uh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uh == 0 {
		goto M
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lB = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < lB {
		goto M
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = lC
	if lC != 0 {
		goto M
	}
	Fn2144(m, gM)
	a = m.M
M:
	if dy != iu {
		s = dy
		cZ = iA
		u = E
		co = f3
		cp = f4
		cq = f5
		goto au
	}
	y = l3
	c = b
	F = A
	B = v
	C = w
	ad = G
	ae = H
	gO = E
	goto as
aw:
	Fn10342(m, b+72, lv)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < lw {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = lw + 1
cQ:
	t7 = 0
	yD = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = yD
	yE = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = yE
	yF = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = yF
	yG = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = yG
	yH = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(x))) = yH
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gJ != t8 {
		goto ax
	}
	et = b + 12
	t9 = m.G0
	b0 = t9 - 16
	m.G0 = b0
	gK = 4
	lx = *(*int32)(unsafe.Add(a, uint32(et)))
	ua = *(*int32)(unsafe.Add(a, uint32(et)+4))
	ly = lx << 1
	if uint32(gK) < uint32(ly) {
		goto cR
	}
	gL = gK
cS:
	Fn8635(m, b0+gK, lx, ua, gL, 8, 72)
	a = m.M
	ub = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if ub != 1 {
		goto cT
	}
	uc = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	ud = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	Fn8633(m, uc, ud)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	lv = s + 32
	goto aw
h:
	es = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = jZ
	if es == 0 {
		goto N
	}
	lr = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < lr {
		goto N
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = ls
	if ls != 0 {
		goto N
	}
	Fn2144(m, es)
	a = m.M
N:
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if t6 == 0 {
		au = l3
		av = b
		aw = A
		ax = v
		ay = w
		az = G
		aA = H
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lt = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < lt {
		au = l3
		av = b
		aw = A
		ax = v
		ay = w
		az = G
		aA = H
		goto b
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = lu
	if lu != 0 {
		au = l3
		av = b
		aw = A
		ax = v
		ay = w
		az = G
		aA = H
		goto b
	}
	Fn2144(m, gI)
	a = m.M
	au = l3
	av = b
	aw = A
	ax = v
	ay = w
	az = G
	aA = H
	goto b
cK:
	dF = 0
	if A == dF {
		dG = dF
		goto az
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+72)))
	if qZ != 0 {
		dG = 0
		goto az
	}
	q0 = Fn10364(m, A, cZ)
	a = m.M
	dG = q0
az:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iT
	if v == iT {
		c5 = dF
		f3 = co
		f4 = cp
		f5 = cq
		goto O
	}
	fC = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if uint32(fC) < 2 {
		goto cU
	}
	iU = s + 32
	iV = 0
	iW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iX = base.B2i32(iw == iV) & base.B2i32(iW != iV)
	if uint32(cY) < 2 {
		a3 = iU
		d1 = iX
		cB = co
		cC = cp
		cD = cq
		goto p
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fD = iW
	fE = iU
	fF = iX
	fG = q1
cV:
	if fD == 0 {
		a3 = fE
		d1 = fF
		cB = co
		cC = cp
		cD = cq
		goto p
	}
	bG = fG
	fH = co
	fI = cp
	fJ = cq
cW:
	aa = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i1 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = i1 + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	fK = b + 344
	q2 = m.G0
	bH = q2 - 16
	m.G0 = bH
	fL = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if fL == 20193232 {
		goto P
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(fL+84)))
	if q3&536870912 != 0 {
		goto P
	}
	q4 = Fn2627(m, fL, 20193232)
	a = m.M
	if q4 != 0 {
		goto P
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	a1 = -1
aA:
	m.G0 = bH + 16
	rb = base.B2i32(a1 < 0)
	if a1 < 0 {
		goto cY
	}
	rc = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if a1 != 0 {
		goto cZ
	}
	jf = 0
c0:
	dL = jf
aB:
	jh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jh {
		goto aC
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ji
	if ji != 0 {
		goto aC
	}
	Fn2144(m, aa)
	a = m.M
aC:
	if a1 < 0 {
		goto cP
	}
	if dL == 0 {
		fV = fH
		fW = fI
		fX = fJ
		goto aD
	}
	ri = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	rj = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bI = dL
	fN = ri << 4
	cw = rj
	dM = fH
	dN = fI
	dO = fJ
c1:
	if fN == 0 {
		jO = bI
		d4 = bG
		jP = dM
		jQ = dN
		jR = dO
		goto aE
	}
	fO = 0
	rk = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(rk)+87)))
	if rl&16 != 0 {
		bL = fO
		bM = dM
		bN = dN
		bO = dO
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < c2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = c2 + 1
	if c2 == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = c2
	if c2 != 0 {
		goto Q
	}
	Fn2144(m, 20225472)
	a = m.M
Q:
	rm = *(*int32)(unsafe.Add(a, uint32(cw)))
	switch rm {
	default:
	case 1:
		goto c2
	case 2:
		goto c3
	}
	dP = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	jj = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < jj {
		bJ = dP
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = jj + 1
	bJ = dP
R:
	dX = Fn504(m, bI, bJ)
	a = m.M
	if dX != 0 {
		a2 = dM
		bK = dN
		P = dO
		goto aF
	}
	rv = 0
	rw = *(*int32)(unsafe.Add(a, _consts[25]))
	jq = rw + 88
	dY = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = rv
	if dY == 0 {
		goto c4
	}
	rx = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	ry = *(*int32)(unsafe.Add(a, _consts[26]))
	if ry == 2 {
		goto c5
	}
	rz = 0
	rA = m.G0
	cz = rA - 16
	m.G0 = cz
	jr = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = rz
	js = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = js
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = jr
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = b + 495
	rB = *(*int32)(unsafe.Add(a, _consts[26]))
	if rB != 2 {
		goto c6
	}
	Fn4273(m, js)
	a = m.M
	rC = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = jr
	rD = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if rD == rC {
		goto aG
	}
	Fn8563(m)
	a = m.M
aG:
	m.G0 = cz + 16
c5:
	rE = *(*int32)(unsafe.Add(a, _consts[27]))
	if rx != rE {
		goto c7
	}
	Fn8570(m, dY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	Fn9637(m, b+344)
	a = m.M
	a4 = u
	goto f
cM:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+348))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+352))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+356))
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ct) <= uint32(qQ-dC) {
		goto c8
	}
	dD = b + 12
	qR = m.G0
	bF = qR - 16
	m.G0 = bF
	fx = ct + dC
	if uint32(ct) <= uint32(fx) {
		goto c9
	}
	iP = 0
	Fn8633(m, iP, iP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if Z == 0 {
		a4 = u
		goto f
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(s+74))))
	if qy != 0 {
		goto da
	}
	c0 = b + 416
	cr = *(*int32)(unsafe.Add(a, uint32(s+56)))
	qz = m.G0
	cs = qz - 48
	m.G0 = cs
	iB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iB {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = iB + 1
db:
	qA = Fn1807(m, w, cr, Z)
	a = m.M
	if -1 < qA {
		o1 = 0
		goto dc
	}
	dz = Fn4125(m)
	a = m.M
	if dz == 0 {
		goto dd
	}
	qB = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	qC = *(*int32)(unsafe.Add(a, _consts[26]))
	if qC == 2 {
		goto de
	}
	Fn8564(m, cs+47)
	a = m.M
de:
	qD = *(*int32)(unsafe.Add(a, _consts[27]))
	if qB == qD {
		goto df
	}
	Fn8565(m, cs+8, dz)
	a = m.M
dg:
	dA = cs + 8
	w2 = *(*int64)(unsafe.Add(a, uint32(dA)+24))
	*(*int64)(unsafe.Add(a, uint32(c0)+32)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(dA)+16))
	*(*int64)(unsafe.Add(a, uint32(c0)+24)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(dA)+8))
	*(*int64)(unsafe.Add(a, uint32(c0)+16)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(dA)))
	*(*int64)(unsafe.Add(a, uint32(c0)+8)) = w5
	o1 = 1
dc:
	*(*int64)(unsafe.Add(a, uint32(c0))) = o1
	iC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iC {
		goto aH
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iD
	if iD != 0 {
		goto aH
	}
	Fn2144(m, Z)
	a = m.M
aH:
	iE = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iE {
		goto aI
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iF
	if iF != 0 {
		goto aI
	}
	Fn2144(m, cr)
	a = m.M
aI:
	m.G0 = cs + 48
	qE = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if qE != 0 {
		o2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = o2
		o3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = o3
		o4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = o4
		o5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = o5
		iG = 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = iG
		*(*int64)(unsafe.Add(a, uint32(b)+420)) = o5
		w6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = w6
		*(*int64)(unsafe.Add(a, uint32(b)+428)) = o4
		w7 = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = w7
		*(*int64)(unsafe.Add(a, uint32(b)+436)) = o3
		w8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = w8
		*(*int64)(unsafe.Add(a, uint32(b)+444)) = o2
		w9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = w9
		qF = *(*int32)(unsafe.Add(a, uint32(b)+448))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = qF
		W = l3
		D = b
		Q = A
		R = v
		aj = iG
		X = w
		aB = G
		aC = H
		goto d
	}
S:
	a4 = u + 1
	goto f
da:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if iH == -1 {
		goto dh
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if fu != iH {
		goto aJ
	}
	dB = b + 292
	qG = m.G0
	bE = qG - 16
	m.G0 = bE
	fv = 4
	iI = *(*int32)(unsafe.Add(a, uint32(dB)))
	qH = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	iJ = iI << 1
	if uint32(fv) < uint32(iJ) {
		goto di
	}
	fw = fv
dj:
	iK = 4
	Fn11412(m, bE+fv, iI, qH, fw, iK, iK)
	a = m.M
	qI = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if qI != 1 {
		goto dk
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	qK = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Fn8633(m, qJ, qK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn8570(m, dz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	Fn8566(m, cs+8)
	a = m.M
	goto dg
dh:
	qN = 0
	qO = *(*int32)(unsafe.Add(a, _consts[10]))
	if qN < qO {
		goto dl
	}
	Fn8601(m, Z)
	a = m.M
	a4 = u + 1
	goto f
aJ:
	qM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(qM+fu<<2))) = Z
	iL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fu + iL
	a4 = u + iL
	goto f
di:
	fw = iJ
	goto dj
dk:
	qL = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(dB))) = fw
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = qL
	m.G0 = bE + 16
	goto aJ
dl:
	iM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iM {
		goto S
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iN
	if iN != 0 {
		goto S
	}
	Fn2144(m, Z)
	a = m.M
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fB + ct
	if qP == 0 {
		a4 = u
		goto f
	}
	Fn12726(m, iO)
	a = m.M
	a4 = u
	goto f
aK:
	iS = ct * 72
	if iS == 0 {
		fB = dE
		goto T
	}
	qY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, qY+dE*72, iO, iS)
	fB = dE
	goto T
c8:
	if ct == 0 {
		fB = dC
		goto T
	}
	dE = dC
	goto aK
dm:
	qX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dE = qX
	goto aK
c9:
	fy = 4
	iQ = *(*int32)(unsafe.Add(a, uint32(dD)))
	qS = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	iR = iQ << 1
	if uint32(fx) < uint32(iR) {
		goto dn
	}
	fz = fx
do:
	if uint32(fz) < uint32(fy) {
		goto dp
	}
	fA = fz
dq:
	Fn8635(m, bF+fy, iQ, qS, fA, 8, 72)
	a = m.M
	qT = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if qT != 1 {
		goto dr
	}
	qU = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	qV = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	Fn8633(m, qU, qV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	fz = iR
	goto do
dp:
	fA = fy
	goto dq
dr:
	qW = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(dD))) = fA
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = qW
	m.G0 = bF + 16
	goto dm
O:
	f6 = *(*int32)(unsafe.Add(a, uint32(s)+56))
	jX = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < jX {
		jY = f6
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = jX + 1
	r1 = *(*int32)(unsafe.Add(a, uint32(s)+56))
	jY = r1
ds:
	jZ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = jY
	if dG == 0 {
		goto dt
	}
	if c5 != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dG
	r2 = *(*int32)(unsafe.Add(a, uint32(s)+68))
	Fn10267(m, b+216, r2+8, b+88, l3)
	a = m.M
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch r3 + 1 {
	case 0:
		goto dv
	case 1:
		goto dw
	default:
	}
	yt = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yx
	goto h
aL:
	c5 = b + 160
	f3 = jU
	f4 = jV
	f5 = jW
	goto O
aM:
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if r0 == 0 {
		c5 = dF
		f3 = cB
		f4 = cC
		f5 = cD
		goto O
	}
	jU = cB
	jV = cC
	jW = cD
	goto aL
dx:
	xr = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = xt
	rY = *(*int32)(unsafe.Add(a, uint32(b)+452))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	lD = rZ
	lE = a3
	goto av
aE:
	rV = *(*int32)(unsafe.Add(a, uint32(d4+16)))
	rW = *(*int32)(unsafe.Add(a, uint32(d4+20)))
	Fn10336(m, b+24, rV, rW)
	a = m.M
	rX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if rX == 0 {
		goto U
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jS = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < jS {
		goto U
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = jT
	if jT != 0 {
		goto U
	}
	Fn2144(m, f2)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jO
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d4
	jU = jP
	jV = jQ
	jW = jR
	goto aL
p:
	if d1 != 0 {
		goto aM
	}
	bP = b + 416
	rN = m.G0
	S = rN - 64
	m.G0 = S
	cE = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	jE = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jE {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = jE + 1
dy:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = jF
	fY = Fn1799(m, v, cE, S+12)
	a = m.M
	if fY < jF {
		goto dz
	}
	rO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if fY != 0 {
		goto dA
	}
	jG = 0
dB:
	d2 = jG
aN:
	jH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jH {
		goto aO
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jI
	if jI != 0 {
		goto aO
	}
	Fn2144(m, cE)
	a = m.M
aO:
	if -1 < fY {
		goto dC
	}
	d3 = S + 24
	xn = *(*int64)(unsafe.Add(a, uint32(d3)+24))
	*(*int64)(unsafe.Add(a, uint32(bP)+32)) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(d3)+16))
	*(*int64)(unsafe.Add(a, uint32(bP)+24)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(d3)+8))
	*(*int64)(unsafe.Add(a, uint32(bP)+16)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(d3)))
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = xq
	f1 = 1
aP:
	*(*int32)(unsafe.Add(a, uint32(bP))) = f1
	m.G0 = S + 64
	rU = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if rU != 0 {
		goto dx
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if jN == 0 {
		goto aM
	}
	jO = jN
	d4 = a3
	jP = cB
	jQ = cC
	jR = cD
	goto aE
cU:
	iY = s + 32
	iZ = 0
	i0 = base.B2i32(iw == iZ) & base.B2i32(fC != iZ)
	if uint32(cY) < 2 {
		a3 = iY
		d1 = i0
		cB = co
		cC = cp
		cD = cq
		goto p
	}
	fD = fC
	fE = iY
	fF = i0
	fG = s + 4
	goto cV
dD:
	a3 = fE
	d1 = fF
	cB = fV
	cC = fW
	cD = fX
	goto p
cY:
	rd = m.G0
	fM = rd - 16
	m.G0 = fM
	dJ = Fn4125(m)
	a = m.M
	if dJ == 0 {
		o6 = 0
		goto dE
	}
	re = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	rf = *(*int32)(unsafe.Add(a, _consts[26]))
	if rf == 2 {
		goto dF
	}
	Fn8564(m, fM+15)
	a = m.M
dF:
	rg = *(*int32)(unsafe.Add(a, _consts[27]))
	if re == rg {
		goto dG
	}
	Fn8565(m, b+424, dJ)
	a = m.M
	o6 = 1
dE:
	*(*int64)(unsafe.Add(a, uint32(b+416))) = o6
	m.G0 = fM + 16
	rh = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if rh != 0 {
		goto dH
	}
	cv = b + 216
	dK = Fn12722(m, 8)
	a = m.M
	if dK != 0 {
		goto dI
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	q5 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if q5 != 20225472 {
		goto dJ
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if i2 != -1 {
		jb = i2
		goto aQ
	}
dJ:
	i3 = Fn2165(m, aa)
	a = m.M
	if i3 != -1 {
		jb = i3
		goto aQ
	}
	cu = Fn4125(m)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, uint32(cu+4)))
	i4 = *(*int32)(unsafe.Add(a, _consts[29]))
	if q6 == i4 {
		goto dK
	}
	Fn4105(m, cu)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	a1 = -1
	goto aA
aQ:
	ra = Fn1781(m, v, aa, jb, bH+12)
	a = m.M
	if ra != -3 {
		goto dL
	}
	dH = 0
	dI = -1
W:
	*(*int32)(unsafe.Add(a, uint32(fK))) = dH
	a1 = dI
	goto aA
dK:
	i5 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if i5 != 20193232 {
		goto dM
	}
	i7 = 17036955
	i8 = i4
dN:
	*(*int32)(unsafe.Add(a, uint32(bH))) = aa
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = cu
	q9 = Fn4103(m, i8, i7, bH)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < i9 {
		goto V
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ja
	if ja != 0 {
		goto V
	}
	Fn2144(m, cu)
	a = m.M
	goto V
dM:
	q7 = Fn2627(m, i5, 20193232)
	a = m.M
	if q7 != 0 {
		goto dO
	}
	i6 = 17036996
dP:
	q8 = *(*int32)(unsafe.Add(a, _consts[29]))
	i7 = i6
	i8 = q8
	goto dN
dO:
	i6 = 17036955
	goto dP
dL:
	c1 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if c1 == 0 {
		jc = 0
		dH = jc
		dI = jc
		goto W
	}
	jd = 1
	je = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < je {
		dH = c1
		dI = jd
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = je + 1
	dH = c1
	dI = jd
	goto W
cZ:
	jf = rc
	goto c0
dG:
	Fn8570(m, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	xa = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = xd
	dL = a1
	goto aB
dQ:
	dL = a1
	goto aB
dI:
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dK))) = 19765396
	jg = 0
	*(*uint8)(unsafe.Add(a, uint32(cv)+28)) = uint8(jg)
	*(*int32)(unsafe.Add(a, uint32(cv)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cv)+20)) = dK
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(jg)
	goto dQ
aD:
	jD = bG + 24
	if jD != fG+fD*24 {
		bG = jD
		fH = fV
		fI = fW
		fJ = fX
		goto cW
	}
	goto dD
dR:
	fV = bM
	fW = bN
	fX = bO
	goto aD
i:
	jB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jB {
		goto aR
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jC
	if jC != 0 {
		goto aR
	}
	Fn2144(m, bI)
	a = m.M
aR:
	if bL != 0 {
		bI = bL
		fN = fN + -16
		cw = cw + 16
		dM = bM
		dN = bN
		dO = bO
		goto c1
	}
	goto dR
aF:
	jw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jw {
		goto aS
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jx
	if jx != 0 {
		goto aS
	}
	Fn2144(m, bJ)
	a = m.M
aS:
	if dX == 0 {
		goto dS
	}
	bL = dX
	bM = a2
	bN = bK
	bO = P
	goto i
dT:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	xe = int64(*(*uint32)(unsafe.Add(a, uint32(cw+4))))
	cg = 0 - xe
	if 1029 < uint64(cg+5) {
		goto dU
	}
	cy = base.I32_wrap_i64(cg)<<4 + 20252432
q:
	if cy == 0 {
		goto dT
	}
	bJ = cy
	goto R
c2:
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(cw+4))))
	if 1024 < uint64(cU) {
		goto dV
	}
	cx = base.I32_wrap_i64(cU)<<4 + 20252432
r:
	if cx != 0 {
		bJ = cx
		goto R
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	if 1073741823 < uint64(cU) {
		goto dW
	}
	rn = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[106])))
	if dR == rn {
		goto dX
	}
	ro = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[106]))) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[107]))) = rp + -1
	Fn2197(m, dR)
	a = m.M
	dS = dR
dY:
	*(*int32)(unsafe.Add(a, uint32(dS+12))) = base.I32_wrap_i64(cU)
	jl = 8
	*(*int32)(unsafe.Add(a, uint32(dS+jl))) = jl
	cx = dS
	goto r
dW:
	if uint64(cU) < 1152921504606846976 {
		goto dZ
	}
	jm = 3
d0:
	fP = Fn1646(m, jm)
	a = m.M
	if fP != 0 {
		goto d1
	}
	cx = 0
	goto r
dX:
	c3 = Fn2372(m, 16)
	a = m.M
	if c3 == 0 {
		rq = Fn4137(m)
		a = m.M
		cx = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c3+4))) = 20189268
	jk = *(*int32)(unsafe.Add(a, _consts[108]))
	if 1073741823 < jk {
		goto d2
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = jk + 1
d2:
	Fn2197(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3+8))) = 1
	dS = c3
	goto dY
d1:
	hJ = cU
	fQ = fP + 12
d3:
	*(*int32)(unsafe.Add(a, uint32(fQ))) = base.I32_wrap_i64(hJ) & 1073741823
	o7 = int64(uint64(hJ) >> 30)
	if o7 != 0 {
		hJ = o7
		fQ = fQ + 4
		goto d3
	}
	cx = fP
	goto r
dZ:
	jm = 2
	goto d0
dU:
	if 2147483646 < uint64(cg+1073741823) {
		goto d4
	}
	rr = 0
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[106])))
	if dU == rr {
		goto d5
	}
	rs = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[106]))) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[107]))) = rt + -1
	Fn2197(m, dU)
	a = m.M
	dV = dU
d6:
	fR = base.I32_wrap_i64(cg)
	jo = fR >> 31
	*(*int32)(unsafe.Add(a, uint32(dV+12))) = fR ^ jo - jo
	jp = 8
	*(*int32)(unsafe.Add(a, uint32(dV+jp))) = int32(uint32(fR)>>30)&2 | jp
	cy = dV
	goto q
d4:
	o8 = cg >> 63
	o9 = cg ^ o8 - o8
	if uint64(o9) < 1152921504606846976 {
		goto d7
	}
	fS = 3
d8:
	dW = Fn1646(m, fS)
	a = m.M
	if dW != 0 {
		goto d9
	}
	cy = 0
	goto q
d5:
	c4 = Fn2372(m, 16)
	a = m.M
	if c4 == 0 {
		ru = Fn4137(m)
		a = m.M
		cy = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c4+4))) = 20189268
	jn = *(*int32)(unsafe.Add(a, _consts[108]))
	if 1073741823 < jn {
		goto ea
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = jn + 1
ea:
	Fn2197(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4+8))) = 1
	dV = c4
	goto d6
d9:
	*(*int32)(unsafe.Add(a, uint32(dW+8))) = fS<<3 | base.I32_wrap_i64(int64(uint64(cg)>>62))&2
	fT = dW + 12
	hK = o9
eb:
	*(*int32)(unsafe.Add(a, uint32(fT))) = base.I32_wrap_i64(hK) & 1073741823
	pa = int64(uint64(hK) >> 30)
	if pa != 0 {
		fT = fT + 4
		hK = pa
		goto eb
	}
	cy = dW
	goto q
d7:
	fS = 2
	goto d8
aT:
	rH = *(*int32)(unsafe.Add(a, uint32(b)+360))
	rI = *(*int32)(unsafe.Add(a, uint32(b)+364))
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	a2 = rI
	bK = rH
	P = rJ
	goto aF
c4:
	cA = b + 344
	dZ = Fn12722(m, 8)
	a = m.M
	if dZ != 0 {
		goto ec
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	Fn11406(m, cz+4)
	a = m.M
	goto aG
c7:
	jt = 0
	rF = m.G0
	ju = 48
	I = rF - ju
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = dY
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(jt)
	*(*uint8)(unsafe.Add(a, uint32(I)+36)) = uint8(jt)
	rG = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+47)) = uint8(rG)
	Fn11411(m, I+36, I+47)
	a = m.M
	xf = *(*int64)(unsafe.Add(a, uint32(I)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = xi
	m.G0 = I + ju
	xj = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = xm
	goto aT
ec:
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 19765396
	jv = 0
	*(*uint8)(unsafe.Add(a, uint32(cA)+28)) = uint8(jv)
	*(*int32)(unsafe.Add(a, uint32(cA)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cA)+20)) = dZ
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(jv)
	goto aT
dS:
	if bK == 0 {
		bL = dX
		bM = a2
		bN = bK
		bO = P
		goto i
	}
	if a2 == 0 {
		goto ed
	}
	jy = *(*int32)(unsafe.Add(a, uint32(P)))
	if jy == 0 {
		goto ee
	}
	m.T0[jy].(func(*base.Module, int32))(m, a2)
	a = m.M
ee:
	rK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if rK == 0 {
		bL = fO
		bM = a2
		bN = bK
		bO = P
		goto i
	}
	Fn12726(m, a2)
	a = m.M
	bL = fO
	bM = a2
	bN = bK
	bO = P
	goto i
ed:
	rL = 0
	rM = *(*int32)(unsafe.Add(a, _consts[10]))
	if rL < rM {
		goto ef
	}
	Fn8601(m, P)
	a = m.M
	d0 = 0
X:
	bL = 0
	bM = d0
	bN = bK
	bO = P
	goto i
ef:
	fU = 0
	jz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jz {
		d0 = fU
		goto X
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jA
	if jA != 0 {
		d0 = fU
		goto X
	}
	Fn2144(m, P)
	a = m.M
	d0 = fU
	goto X
dz:
	cF = Fn4125(m)
	a = m.M
	if cF == 0 {
		goto eg
	}
	rP = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	rQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if rQ == 2 {
		goto eh
	}
	Fn8564(m, S+63)
	a = m.M
eh:
	rR = *(*int32)(unsafe.Add(a, _consts[27]))
	if rP == rR {
		goto ei
	}
	Fn8565(m, S+24, cF)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = 1
	d2 = cF
	goto aN
dA:
	jG = rO
	goto dB
ei:
	Fn8570(m, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = 0
	Fn8566(m, S+24)
	a = m.M
	d2 = cF
	goto aN
dC:
	if d2 == 0 {
		goto ej
	}
	rS = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	rT = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	fZ = rT
	cG = d2
	f0 = rS << 4
ek:
	if f0 == 0 {
		goto el
	}
	jJ = Fn8993(m, fZ, cG)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jK {
		goto aU
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jL
	if jL != 0 {
		goto aU
	}
	Fn2144(m, cG)
	a = m.M
aU:
	if jJ != 0 {
		fZ = fZ + 16
		cG = jJ
		f0 = f0 + -16
		goto ek
	}
ej:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = jM
	f1 = jM
	goto aP
el:
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = cG
	f1 = 0
	goto aP
em:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	t4 = 0
	er = *(*int32)(unsafe.Add(a, uint32(b+88)))
	t5 = *(*int32)(unsafe.Add(a, _consts[10]))
	if t4 < t5 {
		goto eq
	}
	Fn8601(m, er)
	a = m.M
er:
	E = u
	goto a
dw:
	tL = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(tL)
	tM = *(*int32)(unsafe.Add(a, uint32(b)+220))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	da = *(*int32)(unsafe.Add(a, uint32(b)+228))
	tN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	em = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(da) <= uint32(tN-em) {
		goto es
	}
	en = b + 12
	tO = m.G0
	bY = tO - 16
	m.G0 = bY
	gy = da + em
	if uint32(da) <= uint32(gy) {
		goto et
	}
	k9 = 0
	Fn8633(m, k9, k9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	at = *(*int32)(unsafe.Add(a, uint32(b)+220))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+74)))
	if tu != 0 {
		goto eu
	}
	c9 = b + 416
	cM = *(*int32)(unsafe.Add(a, uint32(s)+56))
	tv = m.G0
	cN = tv - 48
	m.G0 = cN
	kW = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kW {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = kW + 1
ev:
	tw = Fn1807(m, w, cM, at)
	a = m.M
	if -1 < tw {
		pl = 0
		goto ew
	}
	ej = Fn4125(m)
	a = m.M
	if ej == 0 {
		goto ex
	}
	tx = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	ty = *(*int32)(unsafe.Add(a, _consts[26]))
	if ty == 2 {
		goto ey
	}
	Fn8564(m, cN+47)
	a = m.M
ey:
	tz = *(*int32)(unsafe.Add(a, _consts[27]))
	if tx == tz {
		goto ez
	}
	Fn8565(m, cN+8, ej)
	a = m.M
eA:
	ek = cN + 8
	yl = *(*int64)(unsafe.Add(a, uint32(ek)+24))
	*(*int64)(unsafe.Add(a, uint32(c9)+32)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(ek)+16))
	*(*int64)(unsafe.Add(a, uint32(c9)+24)) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(ek)+8))
	*(*int64)(unsafe.Add(a, uint32(c9)+16)) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = yo
	pl = 1
ew:
	*(*int64)(unsafe.Add(a, uint32(c9))) = pl
	kX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kX {
		goto aV
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kY
	if kY != 0 {
		goto aV
	}
	Fn2144(m, at)
	a = m.M
aV:
	kZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kZ {
		goto aW
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = k0
	if k0 != 0 {
		goto aW
	}
	Fn2144(m, cM)
	a = m.M
aW:
	m.G0 = cN + 48
	tA = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if tA == 0 {
		goto s
	}
	pm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = pp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = pp
	yp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = yp
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = po
	yq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = yq
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = pn
	yr = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = yr
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = pm
	ys = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ys
	tB = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = tB
	goto h
du:
	th = 0
	ti = *(*int32)(unsafe.Add(a, _consts[10]))
	if ti <= th {
		goto eo
	}
	gq = *(*int32)(unsafe.Add(a, uint32(s)+56))
	kR = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < kR {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = kR + 1
eB:
	tj = *(*int32)(unsafe.Add(a, uint32(s)+64))
	tk = *(*int32)(unsafe.Add(a, uint32(s)+60))
	gr = *(*int32)(unsafe.Add(a, uint32(iy)))
	kS = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < kS {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = kS + 1
eC:
	cL = Fn12723(m, 48)
	a = m.M
	if cL == 0 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = tj
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = tk
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(cL))) = 1
	tl = 0
	ya = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(x))) = ya
	yb = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = yb
	yc = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = yc
	yd = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = yd
	ye = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = ye
	gs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gs != tm {
		goto aX
	}
	ei = b + 12
	tn = m.G0
	bW = tn - 16
	m.G0 = bW
	gt = 4
	kT = *(*int32)(unsafe.Add(a, uint32(ei)))
	to = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	kU = kT << 1
	if uint32(gt) < uint32(kU) {
		goto eD
	}
	gu = gt
eE:
	Fn8635(m, bW+gt, kT, to, gu, 8, 72)
	a = m.M
	tp = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if tp != 1 {
		goto eF
	}
	tq = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	tr = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	Fn8633(m, tq, tr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	if c5 == 0 {
		goto eG
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(s)+68))
	Fn10267(m, b+216, r4+8, iy, l3)
	a = m.M
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch r5 + 1 {
	case 0:
		goto eH
	case 1:
		goto eI
	default:
	}
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x9
	goto h
eI:
	s2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(s2)
	s3 = *(*int32)(unsafe.Add(a, uint32(c5)))
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+224))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(c8) <= uint32(s5-ef) {
		goto eJ
	}
	eg = b + 12
	s6 = m.G0
	bV = s6 - 16
	m.G0 = bV
	gi = c8 + ef
	if uint32(c8) <= uint32(gi) {
		goto eK
	}
	kE = 0
	Fn8633(m, kE, kE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	as = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+74)))
	if sL != 0 {
		goto eL
	}
	c7 = b + 416
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+56))
	sM = m.G0
	cK = sM - 48
	m.G0 = cK
	kr = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kr {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kr + 1
eM:
	sN = Fn1807(m, w, cJ, as)
	a = m.M
	if -1 < sN {
		pg = 0
		goto eN
	}
	ec = Fn4125(m)
	a = m.M
	if ec == 0 {
		goto eO
	}
	sO = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	sP = *(*int32)(unsafe.Add(a, _consts[26]))
	if sP == 2 {
		goto eP
	}
	Fn8564(m, cK+47)
	a = m.M
eP:
	sQ = *(*int32)(unsafe.Add(a, _consts[27]))
	if sO == sQ {
		goto eQ
	}
	Fn8565(m, cK+8, ec)
	a = m.M
eR:
	ed = cK + 8
	xX = *(*int64)(unsafe.Add(a, uint32(ed)+24))
	*(*int64)(unsafe.Add(a, uint32(c7)+32)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(ed)+16))
	*(*int64)(unsafe.Add(a, uint32(c7)+24)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(ed)+8))
	*(*int64)(unsafe.Add(a, uint32(c7)+16)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(ed)))
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = x0
	pg = 1
eN:
	*(*int64)(unsafe.Add(a, uint32(c7))) = pg
	ks = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ks {
		goto aY
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kt
	if kt != 0 {
		goto aY
	}
	Fn2144(m, as)
	a = m.M
aY:
	ku = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ku {
		goto aZ
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kv
	if kv != 0 {
		goto aZ
	}
	Fn2144(m, cJ)
	a = m.M
aZ:
	m.G0 = cK + 48
	sR = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if sR == 0 {
		goto t
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = pk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = pk
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = x1
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = pj
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = x2
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = pi
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = x3
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = ph
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = x4
	sS = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = sS
	goto h
eG:
	r6 = *(*int32)(unsafe.Add(a, uint32(s)+68))
	r7 = *(*int32)(unsafe.Add(a, uint32(s)+60))
	r8 = *(*int32)(unsafe.Add(a, uint32(s)+64))
	Fn10341(m, b+344, r6+8, r7, r8, l3)
	a = m.M
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	switch r9 + 1 {
	case 0:
		goto eS
	case 1:
		goto eT
	default:
	case 3:
		goto eU
	}
	xS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xW
	goto h
eU:
	Fn9637(m, b+344)
	a = m.M
	E = u
	goto a
eT:
	ss = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(ss)
	st = *(*int32)(unsafe.Add(a, uint32(b)+348))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+356))
	kd = kc * 72
	ke = d8 + kd
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ke
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = st
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d8
	if kc == 0 {
		gd = d8
		goto Y
	}
	K = d8
	kf = kd
eV:
	kg = *(*int32)(unsafe.Add(a, uint32(K+56)))
	if kg == -2 {
		goto eW
	}
	xC = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(K)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(K)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(K+60)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = xJ
	su = *(*int32)(unsafe.Add(a, uint32(K+68)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = su
	ga = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ga != sv {
		goto a0
	}
	d9 = b + 12
	sw = m.G0
	bS = sw - 16
	m.G0 = bS
	gb = 4
	kh = *(*int32)(unsafe.Add(a, uint32(d9)))
	sx = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	ki = kh << 1
	if uint32(gb) < uint32(ki) {
		goto eX
	}
	gc = gb
eY:
	Fn8635(m, bS+gb, kh, sx, gc, 8, 72)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if sy != 1 {
		goto eZ
	}
	sz = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	sA = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	Fn8633(m, sz, sA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if bQ == 0 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(s)+74)))
	if sa != 0 {
		goto e1
	}
	c6 = b + 416
	cH = *(*int32)(unsafe.Add(a, uint32(s)+56))
	sb = m.G0
	cI = sb - 48
	m.G0 = cI
	j0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < j0 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = j0 + 1
e2:
	sc = Fn1807(m, w, cH, bQ)
	a = m.M
	if -1 < sc {
		pb = 0
		goto e3
	}
	d5 = Fn4125(m)
	a = m.M
	if d5 == 0 {
		goto e4
	}
	sd = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	se = *(*int32)(unsafe.Add(a, _consts[26]))
	if se == 2 {
		goto e5
	}
	Fn8564(m, cI+47)
	a = m.M
e5:
	sf = *(*int32)(unsafe.Add(a, _consts[27]))
	if sd == sf {
		goto e6
	}
	Fn8565(m, cI+8, d5)
	a = m.M
e7:
	d6 = cI + 8
	xu = *(*int64)(unsafe.Add(a, uint32(d6)+24))
	*(*int64)(unsafe.Add(a, uint32(c6)+32)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(d6)+16))
	*(*int64)(unsafe.Add(a, uint32(c6)+24)) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(d6)+8))
	*(*int64)(unsafe.Add(a, uint32(c6)+16)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(d6)))
	*(*int64)(unsafe.Add(a, uint32(c6)+8)) = xx
	pb = 1
e3:
	*(*int64)(unsafe.Add(a, uint32(c6))) = pb
	j1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < j1 {
		goto a1
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = j2
	if j2 != 0 {
		goto a1
	}
	Fn2144(m, bQ)
	a = m.M
a1:
	j3 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < j3 {
		goto a2
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = j4
	if j4 != 0 {
		goto a2
	}
	Fn2144(m, cH)
	a = m.M
a2:
	m.G0 = cI + 48
	sg = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if sg == 0 {
		E = u
		goto a
	}
	pc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = pf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = pf
	xy = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = xy
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = pe
	xz = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = xz
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = pd
	xA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = xA
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = pc
	xB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = xB
	sh = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = sh
	goto h
e1:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if j8 == -1 {
		goto ep
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if f7 != j8 {
		goto a3
	}
	d7 = b + 292
	sl = m.G0
	bR = sl - 16
	m.G0 = bR
	f8 = 4
	j9 = *(*int32)(unsafe.Add(a, uint32(d7)))
	sm = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	ka = j9 << 1
	if uint32(f8) < uint32(ka) {
		goto e8
	}
	f9 = f8
e9:
	kb = 4
	Fn11412(m, bR+f8, j9, sm, f9, kb, kb)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if sn != 1 {
		goto fa
	}
	so = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	sp = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	Fn8633(m, so, sp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	si = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(si)
	if base.B2i32(uint32(iv) < uint32(cY))&ix == 0 {
		goto ay
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if uint32(j5) < 2 {
		goto fb
	}
	sj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	sk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	j6 = sk
	j7 = sj
fc:
	if j7 == 0 {
		goto ay
	}
	lv = j6
	goto aw
e6:
	Fn8570(m, d5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	Fn8566(m, cI+8)
	a = m.M
	goto e7
fb:
	j6 = s + 4
	j7 = j5
	goto fc
a3:
	sr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(sr+f7<<2))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f7 + 1
	E = u
	goto a
e8:
	f9 = ka
	goto e9
fa:
	sq = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	*(*int32)(unsafe.Add(a, uint32(d7))) = f9
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = sq
	m.G0 = bR + 16
	goto a3
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gd
	ea = b + 216
	kl = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	sE = base.I32_div_u_s(kl-ge, int32(72))
	if kl == ge {
		goto fd
	}
	bT = ge
	km = sE
fe:
	Fn9357(m, bT+16)
	a = m.M
	kn = bT + 56
	sF = *(*int32)(unsafe.Add(a, uint32(kn)))
	if sF == -1 {
		goto ff
	}
	Fn9358(m, kn)
	a = m.M
ff:
	sG = *(*int32)(unsafe.Add(a, uint32(bT)))
	if sG != -1 {
		goto fg
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	sH = 0
	sI = *(*int32)(unsafe.Add(a, _consts[10]))
	if sH < sI {
		goto fh
	}
	Fn8601(m, eb)
	a = m.M
u:
	kq = km + -1
	if kq != 0 {
		bT = bT + 72
		km = kq
		goto fe
	}
fd:
	sJ = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	if sJ == 0 {
		goto fi
	}
	sK = *(*int32)(unsafe.Add(a, uint32(ea)))
	Fn12725(m, sK)
	a = m.M
fi:
	E = u
	goto a
eW:
	gd = K + 72
	goto Y
fj:
	gd = ke
	goto Y
a0:
	kj = 72
	sC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = sC + ga*kj
	xK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(ab)+40)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(ab)+48)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(ab))) = xQ
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = kg
	xR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(ab)+60)) = xR
	sD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = sD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ga + 1
	kk = kf + -72
	if kk != 0 {
		K = K + kj
		kf = kk
		goto eV
	}
	goto fj
eX:
	gc = ki
	goto eY
eZ:
	sB = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	*(*int32)(unsafe.Add(a, uint32(d9))) = gc
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = sB
	m.G0 = bS + 16
	goto a0
fg:
	Fn9645(m, bT)
	a = m.M
	goto u
fh:
	ko = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ko {
		goto u
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = kp
	if kp != 0 {
		goto u
	}
	Fn2144(m, eb)
	a = m.M
	goto u
t:
	E = u + 1
	goto a
eL:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if kw == -1 {
		goto fk
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if gf != kw {
		goto a4
	}
	ee = b + 292
	sT = m.G0
	bU = sT - 16
	m.G0 = bU
	gg = 4
	kx = *(*int32)(unsafe.Add(a, uint32(ee)))
	sU = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	ky = kx << 1
	if uint32(gg) < uint32(ky) {
		goto fl
	}
	gh = gg
fm:
	kz = 4
	Fn11412(m, bU+gg, kx, sU, gh, kz, kz)
	a = m.M
	sV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if sV != 1 {
		goto fn
	}
	sW = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	sX = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	Fn8633(m, sW, sX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	Fn8570(m, ec)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	Fn8566(m, cK+8)
	a = m.M
	goto eR
fk:
	s0 = 0
	s1 = *(*int32)(unsafe.Add(a, _consts[10]))
	if s0 < s1 {
		goto fo
	}
	Fn8601(m, as)
	a = m.M
	E = u + 1
	goto a
a4:
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(sZ+gf<<2))) = as
	kA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gf + kA
	E = u + kA
	goto a
fl:
	gh = ky
	goto fm
fn:
	sY = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	*(*int32)(unsafe.Add(a, uint32(ee))) = gh
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = sY
	m.G0 = bU + 16
	goto a4
fo:
	kB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kB {
		goto t
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kC
	if kC != 0 {
		goto t
	}
	Fn2144(m, as)
	a = m.M
	goto t
a5:
	if s4 != 0 {
		Fn12726(m, kD)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kQ
	E = u
	goto a
a6:
	kI = 72
	gn = kH + gm*kI
	gp = kD
	kJ = gm
	kK = c8 * kI
fp:
	kL = b + 416
	eh = 72
	base.MemoryCopy(m, kL, gp, eh)
	kM = b + 344
	kN = 1
	tf = *(*int32)(unsafe.Add(a, uint32(s)+60))
	tg = *(*int32)(unsafe.Add(a, uint32(s)+64))
	Fn10339(m, kM, s3, kL, ix&kN, tf, tg)
	a = m.M
	base.MemoryCopy(m, gn, kM, eh)
	kO = kJ + kN
	kP = kK + -72
	if kP != 0 {
		gn = gn + eh
		gp = gp + eh
		kJ = kO
		kK = kP
		goto fp
	}
	kQ = kO
	goto a5
eJ:
	if c8 == 0 {
		kQ = ef
		goto a5
	}
	te = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kH = te
	gm = ef
	goto a6
fq:
	tc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	td = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kH = tc
	gm = td
	goto a6
eK:
	gj = 4
	kF = *(*int32)(unsafe.Add(a, uint32(eg)))
	s7 = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	kG = kF << 1
	if uint32(gi) < uint32(kG) {
		goto fr
	}
	gk = gi
fs:
	if uint32(gk) < uint32(gj) {
		goto ft
	}
	gl = gk
fu:
	Fn8635(m, bV+gj, kF, s7, gl, 8, 72)
	a = m.M
	s8 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if s8 != 1 {
		goto fv
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	ta = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	Fn8633(m, s9, ta)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	gk = kG
	goto fs
ft:
	gl = gj
	goto fu
fv:
	tb = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	*(*int32)(unsafe.Add(a, uint32(eg))) = gl
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = tb
	m.G0 = bV + 16
	goto fq
aX:
	tt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = tt + gs*72
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = gr
	*(*int32)(unsafe.Add(a, uint32(T))) = -1
	yf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = yf
	kV = 1
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = kV
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = cL
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = 3
	yg = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(T)+40)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(T)+48)) = yk
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gs + kV
	E = u
	goto a
eD:
	gu = kU
	goto eE
eF:
	ts = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	*(*int32)(unsafe.Add(a, uint32(ei))) = gu
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = ts
	m.G0 = bW + 16
	goto aX
s:
	E = u + 1
	goto a
eu:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if k1 == -1 {
		goto fw
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if gv != k1 {
		goto a7
	}
	el = b + 292
	tC = m.G0
	bX = tC - 16
	m.G0 = bX
	gw = 4
	k2 = *(*int32)(unsafe.Add(a, uint32(el)))
	tD = *(*int32)(unsafe.Add(a, uint32(el)+4))
	k3 = k2 << 1
	if uint32(gw) < uint32(k3) {
		goto fx
	}
	gx = gw
fy:
	k4 = 4
	Fn11412(m, bX+gw, k2, tD, gx, k4, k4)
	a = m.M
	tE = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if tE != 1 {
		goto fz
	}
	tF = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	tG = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	Fn8633(m, tF, tG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	Fn8570(m, ej)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	Fn8566(m, cN+8)
	a = m.M
	goto eA
fw:
	tJ = 0
	tK = *(*int32)(unsafe.Add(a, _consts[10]))
	if tJ < tK {
		goto fA
	}
	Fn8601(m, at)
	a = m.M
	E = u + 1
	goto a
a7:
	tI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(tI+gv<<2))) = at
	k5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gv + k5
	E = u + k5
	goto a
fx:
	gx = k3
	goto fy
fz:
	tH = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	*(*int32)(unsafe.Add(a, uint32(el))) = gx
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = tH
	m.G0 = bX + 16
	goto a7
fA:
	k6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < k6 {
		goto s
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = k7
	if k7 != 0 {
		goto s
	}
	Fn2144(m, at)
	a = m.M
	goto s
a8:
	if tM != 0 {
		Fn12726(m, k8)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lo
	E = u
	goto a
a9:
	ld = 72
	pq = base.I64_extend_i32_u(cZ)
	gD = k8
	gE = lc + gC*ld
	le = gC
	lf = da * ld
fB:
	base.MemoryCopy(m, b+416, gD, int32(72))
	lg = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if lg == -1 {
		goto fC
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if gF != lg {
		goto ba
	}
	eo = b + 472
	tX = m.G0
	bZ = tX - 16
	m.G0 = bZ
	gG = 4
	lh = *(*int32)(unsafe.Add(a, uint32(eo)))
	tY = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	li = lh << 1
	if uint32(gG) < uint32(li) {
		goto fD
	}
	gH = gG
fE:
	Fn8635(m, bZ+gG, lh, tY, gH, 8, 16)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if tZ != 1 {
		goto fF
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	t1 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	Fn8633(m, t0, t1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	if da == 0 {
		lo = em
		goto a8
	}
	tW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lc = tW
	gC = em
	goto a9
fG:
	tU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lc = tU
	gC = tV
	goto a9
et:
	gz = 4
	la = *(*int32)(unsafe.Add(a, uint32(en)))
	tP = *(*int32)(unsafe.Add(a, uint32(en)+4))
	lb = la << 1
	if uint32(gy) < uint32(lb) {
		goto fH
	}
	gA = gy
fI:
	if uint32(gA) < uint32(gz) {
		goto fJ
	}
	gB = gA
fK:
	Fn8635(m, bY+gz, la, tP, gB, 8, 72)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if tQ != 1 {
		goto fL
	}
	tR = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	tS = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	Fn8633(m, tR, tS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	gA = lb
	goto fI
fJ:
	gB = gz
	goto fK
fL:
	tT = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	*(*int32)(unsafe.Add(a, uint32(en))) = gB
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = tT
	m.G0 = bY + 16
	goto fG
fM:
	lo = lm
	goto a8
bb:
	eq = 72
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = lk
	ll = b + 344
	base.MemoryCopy(m, ll, b+416, eq)
	base.MemoryCopy(m, gE, ll, eq)
	lm = le + 1
	ln = lf + -72
	if ln != 0 {
		gD = gD + eq
		gE = gE + eq
		le = lm
		lf = ln
		goto fB
	}
	goto fM
fC:
	ep = Fn12723(m, 48)
	a = m.M
	if ep == 0 {
		goto em
	}
	*(*int64)(unsafe.Add(a, uint32(ep)+8)) = pq
	*(*int32)(unsafe.Add(a, uint32(ep))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 3
	lk = 1
	goto bb
ba:
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	lj = t3 + gF<<4
	*(*int64)(unsafe.Add(a, uint32(lj)+8)) = pq
	*(*int32)(unsafe.Add(a, uint32(lj))) = 2
	lk = gF + 1
	goto bb
fD:
	gH = li
	goto fE
fF:
	t2 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	*(*int32)(unsafe.Add(a, uint32(eo))) = gH
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = t2
	m.G0 = bZ + 16
	goto ba
eq:
	lp = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < lp {
		goto bc
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = lq
	if lq != 0 {
		goto bc
	}
	Fn2144(m, er)
	a = m.M
bc:
	goto er
ax:
	uf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = uf + gJ*72
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(ac))) = -1
	yI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(ac)+56)) = yJ
	ug = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = ug
	yK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = yK
	yL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(ac)+32)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(ac)+40)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(ac)+48)) = yO
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gJ + 1
	E = u
	goto a
cR:
	gL = ly
	goto cS
cT:
	ue = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	*(*int32)(unsafe.Add(a, uint32(et))) = gL
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = ue
	m.G0 = b0 + 16
	goto ax
o:
	if B == 0 {
		goto g
	}
	eB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	uD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eB == uD {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	lW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lW {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = lW + 1
fN:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = eB
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = eB
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = B
	uE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eB != uE {
		goto bd
	}
	lX = 4
	lY = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	lZ = c + 404
	l4 = c + 304 | lX
	b3 = c + 432
	l5 = c + 276
	a5 = c + 160 | lX
	if ip == 255 {
		goto fO
	}
	l6 = ip
fP:
	l7 = B
fQ:
	uF = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if uF == -1 {
		goto fR
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = g2
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = g2
	uG = Fn1785(m, l7, c+140, c+344, c+416, g2)
	a = m.M
	if uG == 0 {
		goto fS
	}
	uH = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = uH + -1
	t = *(*int32)(unsafe.Add(a, uint32(c)+344))
	l8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < l8 {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = l8 + 1
fT:
	z = *(*int32)(unsafe.Add(a, uint32(c)+416))
	l9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < l9 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = l9 + 1
fU:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = z
	Fn10343(m, c+304, c+152, 1, 0)
	a = m.M
	uI = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if uI != -1 {
		goto fV
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = uJ
	zh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = zh
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = -1
fW:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+168))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if dc != -2 {
		goto fX
	}
	Fn9641(m, c+416, ag)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(c)+424))
	my = *(*int32)(unsafe.Add(a, uint32(c)+420))
	mz = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if mz == -1 {
		hc = mx
		hd = my
		goto be
	}
	zI = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zK
	u6 = *(*int32)(unsafe.Add(a, uint32(c)+428))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mx
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = my
	*(*int32)(unsafe.Add(a, uint32(l0))) = mz
	goto m
at:
	lM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lN = ew * 72
	U = lM + lN
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = gR
	*(*int32)(unsafe.Add(a, uint32(U))) = -1
	y0 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = y0
	lO = 1
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = lO
	*(*int32)(unsafe.Add(a, uint32(U)+60)) = ev
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = 3
	y1 = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(U)+40)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(U)+48)) = y5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ew + lO
	if uint32(gP) <= uint32(gQ) {
		goto o
	}
	lP = 2
	ey = ew + lP
	gU = gQ
	gV = lN
	gW = cO<<(uint(lP)%32) + F + 20
	lQ = lM
fY:
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	lR = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < lR {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = lR + 1
fZ:
	ez = Fn12723(m, 48)
	a = m.M
	if ez == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = 2
	*(*int64)(unsafe.Add(a, uint32(ez)+8)) = base.I64_extend_i32_u(gU)
	uu = 0
	y6 = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(af))) = y6
	y7 = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = y7
	y8 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = y8
	y9 = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = y9
	za = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(af)+32)) = za
	uv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ey+-1 != uv {
		g0 = lQ
		goto bf
	}
	eA = c + 12
	uw = m.G0
	b2 = uw - 16
	m.G0 = b2
	gY = 4
	lS = *(*int32)(unsafe.Add(a, uint32(eA)))
	ux = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	lT = lS << 1
	if uint32(gY) < uint32(lT) {
		goto f0
	}
	gZ = gY
f1:
	Fn8635(m, b2+gY, lS, ux, gZ, 8, 72)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if uy != 1 {
		goto f2
	}
	uz = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	uA = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	Fn8633(m, uz, uA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	goto at
cF:
	gT = lL
	goto cG
cH:
	ut = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	*(*int32)(unsafe.Add(a, uint32(ex))) = gT
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = ut
	m.G0 = b1 + 16
	goto f3
bf:
	V = g0 + gV
	*(*int32)(unsafe.Add(a, uint32(V+76))) = gX
	lU = 72
	*(*int32)(unsafe.Add(a, uint32(V+lU))) = -1
	zb = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(V+80))) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(c)+456))
	zd = *(*int64)(unsafe.Add(a, uint32(c)+448))
	ze = *(*int64)(unsafe.Add(a, uint32(c)+440))
	zf = *(*int64)(unsafe.Add(a, uint32(c)+432))
	zg = *(*int64)(unsafe.Add(a, uint32(c)+424))
	g1 = 1
	*(*int32)(unsafe.Add(a, uint32(V+136))) = g1
	*(*int32)(unsafe.Add(a, uint32(V+132))) = ez
	*(*int32)(unsafe.Add(a, uint32(V+128))) = 3
	*(*int64)(unsafe.Add(a, uint32(V+88))) = zg
	*(*int64)(unsafe.Add(a, uint32(V+96))) = zf
	*(*int64)(unsafe.Add(a, uint32(V+104))) = ze
	*(*int64)(unsafe.Add(a, uint32(V+112))) = zd
	*(*int64)(unsafe.Add(a, uint32(V+120))) = zc
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ey
	lV = gU + g1
	if gP != lV {
		ey = ey + g1
		gU = lV
		gV = gV + lU
		gW = gW + 4
		lQ = g0
		goto fY
	}
	goto o
f4:
	uC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g0 = uC
	goto bf
f0:
	gZ = lT
	goto f1
f2:
	uB = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	*(*int32)(unsafe.Add(a, uint32(eA))) = gZ
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = uB
	m.G0 = b2 + 16
	goto f4
bd:
	wi = m.G0
	ba = wi - 32
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = 19590536
	wj = 1
	*(*uint16)(unsafe.Add(a, uint32(ba)+28)) = uint16(wj)
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = ba + 12
	Fn11145(m, ba+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	l6 = qr
	goto fP
v:
	ny = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ny {
		goto bg
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nz
	if nz != 0 {
		goto bg
	}
	Fn2144(m, t)
	a = m.M
bg:
	wg = *(*int32)(unsafe.Add(a, uint32(c)+144))
	nA = *(*int32)(unsafe.Add(a, uint32(c)+136))
	wh = *(*int32)(unsafe.Add(a, uint32(nA)+8))
	if wg == wh {
		l7 = nA
		goto fQ
	}
	goto bd
bh:
	nw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nw {
		goto v
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nx
	if nx != 0 {
		goto v
	}
	Fn2144(m, z)
	a = m.M
	goto v
fV:
	zi = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = zl
	pr = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = pr
	switch base.I32_wrap_i64(pr) + 1 {
	case 0:
		goto fW
	case 1:
		goto f5
	default:
	}
	zD = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zH
	goto an
fR:
	uK = m.G0
	a6 = uK - 32
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = 19590479
	uL = 1
	*(*uint16)(unsafe.Add(a, uint32(a6)+28)) = uint16(uL)
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = a6 + 12
	Fn11145(m, a6+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ma = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < ma {
		goto bi
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = mb
	if mb != 0 {
		goto bi
	}
	Fn2144(m, g3)
	a = m.M
bi:
	mc = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if mc == 0 {
		goto g
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if g4 == 0 {
		goto g
	}
	md = g4 << 3
	if md+g4 == -17 {
		goto g
	}
	Fn12726(m, mc-md+-8)
	a = m.M
	goto g
f5:
	me = *(*int32)(unsafe.Add(a, uint32(c)+172))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+168))
	uM = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = uM
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = eC
	mf = me * 72
	mg = eC + mf
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = mg
	if me == 0 {
		ha = eC
		goto Z
	}
	mh = mf
	L = eC
f6:
	mi = *(*int32)(unsafe.Add(a, uint32(L+56)))
	if mi == -2 {
		goto f7
	}
	zm = *(*int64)(unsafe.Add(a, uint32(L+60)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = zm
	uN = *(*int32)(unsafe.Add(a, uint32(L+68)))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = uN
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = mi
	zn = *(*int64)(unsafe.Add(a, uint32(L)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(L)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(L)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = zt
	mj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mj {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = mj + 1
f8:
	a7 = c + 216
	uO = m.G0
	b4 = uO - 16
	m.G0 = b4
	Fn9690(m, b4, t)
	a = m.M
	mk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mk {
		goto bj
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ml
	if ml != 0 {
		goto bj
	}
	Fn2144(m, t)
	a = m.M
bj:
	mm = *(*int32)(unsafe.Add(a, uint32(a7)+56))
	if mm == -1 {
		goto f9
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a7)+64))
	if g5 != mm {
		goto ga
	}
	Fn10260(m, c+272)
	a = m.M
ga:
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = g5 + 1
	uP = *(*int32)(unsafe.Add(a, uint32(a7)+60))
	mn = uP + g5<<4
	zu = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int64)(unsafe.Add(a, uint32(mn))) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	*(*int64)(unsafe.Add(a, uint32(mn)+8)) = zv
gb:
	base.MemoryCopy(m, c+416, a7, int32(72))
	m.G0 = b4 + 16
	Fn9357(m, b3)
	a = m.M
	uQ = 0
	zy = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b3)+32)) = zy
	zz = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b3)+24)) = zz
	zA = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b3)+16)) = zA
	zB = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = zB
	zC = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b3))) = zC
	base.MemoryCopy(m, c+344, c+416, int32(72))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g6 != uR {
		goto bk
	}
	eE = c + 12
	uS = m.G0
	b5 = uS - 16
	m.G0 = b5
	g7 = 4
	mo = *(*int32)(unsafe.Add(a, uint32(eE)))
	uT = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	mp = mo << 1
	if uint32(g7) < uint32(mp) {
		goto gc
	}
	g8 = g7
gd:
	Fn8635(m, b5+g7, mo, uT, g8, 8, 72)
	a = m.M
	uU = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if uU != 1 {
		goto ge
	}
	uV = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	uW = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	Fn8633(m, uV, uW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = ha
	eF = c + 200
	mr = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	uZ = base.I32_div_u_s(mr-hb, int32(72))
	if mr == hb {
		goto gf
	}
	b6 = hb
	ms = uZ
gg:
	Fn9357(m, b6+16)
	a = m.M
	mt = b6 + 56
	u0 = *(*int32)(unsafe.Add(a, uint32(mt)))
	if u0 == -1 {
		goto gh
	}
	Fn9358(m, mt)
	a = m.M
gh:
	u1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if u1 != -1 {
		goto gi
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	u2 = 0
	u3 = *(*int32)(unsafe.Add(a, _consts[10]))
	if u2 < u3 {
		goto gj
	}
	Fn8601(m, eG)
	a = m.M
w:
	mw = ms + -1
	if mw != 0 {
		b6 = b6 + 72
		ms = mw
		goto gg
	}
gf:
	u4 = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	if u4 == 0 {
		goto gk
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(eF)))
	Fn12725(m, u5)
	a = m.M
gk:
	goto bh
f7:
	ha = L + 72
	goto Z
gl:
	ha = mg
	goto Z
gm:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f9:
	eD = Fn12722(m, 48)
	a = m.M
	if eD == 0 {
		goto gm
	}
	zw = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	*(*int64)(unsafe.Add(a, uint32(eD)+8)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int64)(unsafe.Add(a, uint32(eD))) = zx
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(a7)+60)) = eD
	*(*int32)(unsafe.Add(a, uint32(a7)+56)) = 3
	goto gb
bk:
	g9 = 72
	uY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, uY+g6*g9, c+344, g9)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g6 + 1
	mq = mh + -72
	if mq != 0 {
		mh = mq
		L = L + g9
		goto f6
	}
	goto gl
gc:
	g8 = mp
	goto gd
ge:
	uX = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	*(*int32)(unsafe.Add(a, uint32(eE))) = g8
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = uX
	m.G0 = b5 + 16
	goto bk
gi:
	Fn9645(m, b6)
	a = m.M
	goto w
gj:
	mu = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < mu {
		goto w
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = mv
	if mv != 0 {
		goto w
	}
	Fn2144(m, eG)
	a = m.M
	goto w
be:
	b7 = 1
	u8 = Fn10344(m, c+24, hd, hc)
	a = m.M
	if u8 != 0 {
		a9 = b7
		goto e
	}
	switch l6 & 255 {
	default:
	case 1:
		goto gn
	case 2:
		a9 = b7
		goto e
	}
	vj = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if vj != 0 {
		goto gp
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if mJ != 0 {
		hh = mJ
		goto gq
	}
	vk = Fn8643(m)
	a = m.M
	hh = vk
gq:
	vl = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	vm = *(*int32)(unsafe.Add(a, uint32(hh)))
	mK = *(*int32)(unsafe.Add(a, _consts[7]))
	if mK != 0 {
		b9 = mK
		goto gr
	}
	vn = Fn8644(m)
	a = m.M
	b9 = vn
gr:
	vo = *(*int32)(unsafe.Add(a, uint32(vl)+12))
	vp = m.T0[vo].(func(*base.Module, int32) int32)(m, vm)
	a = m.M
	vq = 0
	ps = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = ps
	zS = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = zS
	dm = *(*int64)(unsafe.Add(a, uint32(b9+8)))
	dn = dm ^ base.I64_extend_i32_u(vp)
	k = 56
	l = 65280
	n = 40
	o = 16711680
	p = 24
	q = 4278190080
	r = 8
	aP = -6364136223846793006
	bo = (dn<<(uint(k)%64) | dn&l<<(uint(n)%64) | (dn&o<<(uint(p)%64) | dn&q<<(uint(r)%64)) | (int64(uint64(dm)>>(uint(r)%64))&q | int64(uint64(dm)>>(uint(p)%64))&o | (int64(uint64(dm)>>(uint(n)%64))&l | int64(uint64(dm)>>(uint(k)%64))))) * aP
	aQ = 3278503208170049880
	fa = bo<<(uint(k)%64) | bo&l<<(uint(n)%64) | (bo&o<<(uint(p)%64) | bo&q<<(uint(r)%64)) | (int64(uint64(bo)>>(uint(r)%64))&q | int64(uint64(bo)>>(uint(p)%64))&o | (int64(uint64(bo)>>(uint(n)%64))&l | int64(uint64(bo)>>(uint(k)%64)))) ^ dn*aQ
	pt = *(*int64)(unsafe.Add(a, uint32(b9)+56))
	aR = fa ^ pt
	bp = (aR<<(uint(k)%64) | aR&l<<(uint(n)%64) | (aR&o<<(uint(p)%64) | aR&q<<(uint(r)%64)) | (int64(uint64(aR)>>(uint(r)%64))&q | int64(uint64(aR)>>(uint(p)%64))&o | (int64(uint64(aR)>>(uint(n)%64))&l | int64(uint64(aR)>>(uint(k)%64))))) * aP
	pu = *(*int64)(unsafe.Add(a, uint32(b9)+32))
	aS = aR*aQ ^ (bp<<(uint(k)%64) | bp&l<<(uint(n)%64) | (bp&o<<(uint(p)%64) | bp&q<<(uint(r)%64)) | (int64(uint64(bp)>>(uint(r)%64))&q | int64(uint64(bp)>>(uint(p)%64))&o | (int64(uint64(bp)>>(uint(n)%64))&l | int64(uint64(bp)>>(uint(k)%64))))) ^ pu
	bq = (aS<<(uint(k)%64) | aS&l<<(uint(n)%64) | (aS&o<<(uint(p)%64) | aS&q<<(uint(r)%64)) | (int64(uint64(aS)>>(uint(r)%64))&q | int64(uint64(aS)>>(uint(p)%64))&o | (int64(uint64(aS)>>(uint(n)%64))&l | int64(uint64(aS)>>(uint(k)%64))))) * aP
	ao = bq<<(uint(k)%64) | bq&l<<(uint(n)%64) | (bq&o<<(uint(p)%64) | bq&q<<(uint(r)%64)) | (int64(uint64(bq)>>(uint(r)%64))&q | int64(uint64(bq)>>(uint(p)%64))&o | (int64(uint64(bq)>>(uint(n)%64))&l | int64(uint64(bq)>>(uint(k)%64)))) ^ aS*aQ
	aT = *(*int64)(unsafe.Add(a, uint32(b9)))
	fb = aT ^ -1
	br = (ao<<(uint(k)%64) | ao&l<<(uint(n)%64) | (ao&o<<(uint(p)%64) | ao&q<<(uint(r)%64)) | (int64(uint64(ao)>>(uint(r)%64))&q | int64(uint64(ao)>>(uint(p)%64))&o | (int64(uint64(ao)>>(uint(n)%64))&l | int64(uint64(ao)>>(uint(k)%64))))) * fb
	fc = aT<<(uint(k)%64) | aT&l<<(uint(n)%64) | (aT&o<<(uint(p)%64) | aT&q<<(uint(r)%64)) | (int64(uint64(aT)>>(uint(r)%64))&q | int64(uint64(aT)>>(uint(p)%64))&o | (int64(uint64(aT)>>(uint(n)%64))&l | int64(uint64(aT)>>(uint(k)%64))))
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = base.I64_rotl(br<<(uint(k)%64)|br&l<<(uint(n)%64)|(br&o<<(uint(p)%64)|br&q<<(uint(r)%64))|(int64(uint64(br)>>(uint(r)%64))&q|int64(uint64(br)>>(uint(p)%64))&o|(int64(uint64(br)>>(uint(n)%64))&l|int64(uint64(br)>>(uint(k)%64))))^ao*fc, ao)
	pv = *(*int64)(unsafe.Add(a, uint32(b9)+48))
	aU = fa ^ pv
	bs = (aU<<(uint(k)%64) | aU&l<<(uint(n)%64) | (aU&o<<(uint(p)%64) | aU&q<<(uint(r)%64)) | (int64(uint64(aU)>>(uint(r)%64))&q | int64(uint64(aU)>>(uint(p)%64))&o | (int64(uint64(aU)>>(uint(n)%64))&l | int64(uint64(aU)>>(uint(k)%64))))) * aP
	pw = *(*int64)(unsafe.Add(a, uint32(b9)+40))
	aV = aU*aQ ^ (bs<<(uint(k)%64) | bs&l<<(uint(n)%64) | (bs&o<<(uint(p)%64) | bs&q<<(uint(r)%64)) | (int64(uint64(bs)>>(uint(r)%64))&q | int64(uint64(bs)>>(uint(p)%64))&o | (int64(uint64(bs)>>(uint(n)%64))&l | int64(uint64(bs)>>(uint(k)%64))))) ^ pw
	bt = (aV<<(uint(k)%64) | aV&l<<(uint(n)%64) | (aV&o<<(uint(p)%64) | aV&q<<(uint(r)%64)) | (int64(uint64(aV)>>(uint(r)%64))&q | int64(uint64(aV)>>(uint(p)%64))&o | (int64(uint64(aV)>>(uint(n)%64))&l | int64(uint64(aV)>>(uint(k)%64))))) * aP
	ap = bt<<(uint(k)%64) | bt&l<<(uint(n)%64) | (bt&o<<(uint(p)%64) | bt&q<<(uint(r)%64)) | (int64(uint64(bt)>>(uint(r)%64))&q | int64(uint64(bt)>>(uint(p)%64))&o | (int64(uint64(bt)>>(uint(n)%64))&l | int64(uint64(bt)>>(uint(k)%64)))) ^ aV*aQ
	bu = (ap<<(uint(k)%64) | ap&l<<(uint(n)%64) | (ap&o<<(uint(p)%64) | ap&q<<(uint(r)%64)) | (int64(uint64(ap)>>(uint(r)%64))&q | int64(uint64(ap)>>(uint(p)%64))&o | (int64(uint64(ap)>>(uint(n)%64))&l | int64(uint64(ap)>>(uint(k)%64))))) * fb
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = base.I64_rotl(bu<<(uint(k)%64)|bu&l<<(uint(n)%64)|(bu&o<<(uint(p)%64)|bu&q<<(uint(r)%64))|(int64(uint64(bu)>>(uint(r)%64))&q|int64(uint64(bu)>>(uint(p)%64))&o|(int64(uint64(bu)>>(uint(n)%64))&l|int64(uint64(bu)>>(uint(k)%64))))^ap*fc, ap)
	aW = fa ^ pw
	bv = (aW<<(uint(k)%64) | aW&l<<(uint(n)%64) | (aW&o<<(uint(p)%64) | aW&q<<(uint(r)%64)) | (int64(uint64(aW)>>(uint(r)%64))&q | int64(uint64(aW)>>(uint(p)%64))&o | (int64(uint64(aW)>>(uint(n)%64))&l | int64(uint64(aW)>>(uint(k)%64))))) * aP
	aX = pt ^ (aW*aQ ^ (bv<<(uint(k)%64) | bv&l<<(uint(n)%64) | (bv&o<<(uint(p)%64) | bv&q<<(uint(r)%64)) | (int64(uint64(bv)>>(uint(r)%64))&q | int64(uint64(bv)>>(uint(p)%64))&o | (int64(uint64(bv)>>(uint(n)%64))&l | int64(uint64(bv)>>(uint(k)%64))))))
	bw = (aX<<(uint(k)%64) | aX&l<<(uint(n)%64) | (aX&o<<(uint(p)%64) | aX&q<<(uint(r)%64)) | (int64(uint64(aX)>>(uint(r)%64))&q | int64(uint64(aX)>>(uint(p)%64))&o | (int64(uint64(aX)>>(uint(n)%64))&l | int64(uint64(aX)>>(uint(k)%64))))) * aP
	aq = bw<<(uint(k)%64) | bw&l<<(uint(n)%64) | (bw&o<<(uint(p)%64) | bw&q<<(uint(r)%64)) | (int64(uint64(bw)>>(uint(r)%64))&q | int64(uint64(bw)>>(uint(p)%64))&o | (int64(uint64(bw)>>(uint(n)%64))&l | int64(uint64(bw)>>(uint(k)%64)))) ^ aX*aQ
	bx = (aq<<(uint(k)%64) | aq&l<<(uint(n)%64) | (aq&o<<(uint(p)%64) | aq&q<<(uint(r)%64)) | (int64(uint64(aq)>>(uint(r)%64))&q | int64(uint64(aq)>>(uint(p)%64))&o | (int64(uint64(aq)>>(uint(n)%64))&l | int64(uint64(aq)>>(uint(k)%64))))) * fb
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = base.I64_rotl(bx<<(uint(k)%64)|bx&l<<(uint(n)%64)|(bx&o<<(uint(p)%64)|bx&q<<(uint(r)%64))|(int64(uint64(bx)>>(uint(r)%64))&q|int64(uint64(bx)>>(uint(p)%64))&o|(int64(uint64(bx)>>(uint(n)%64))&l|int64(uint64(bx)>>(uint(k)%64))))^aq*fc, aq)
	aY = fa ^ pu
	by = (aY<<(uint(k)%64) | aY&l<<(uint(n)%64) | (aY&o<<(uint(p)%64) | aY&q<<(uint(r)%64)) | (int64(uint64(aY)>>(uint(r)%64))&q | int64(uint64(aY)>>(uint(p)%64))&o | (int64(uint64(aY)>>(uint(n)%64))&l | int64(uint64(aY)>>(uint(k)%64))))) * aP
	aZ = pv ^ (aY*aQ ^ (by<<(uint(k)%64) | by&l<<(uint(n)%64) | (by&o<<(uint(p)%64) | by&q<<(uint(r)%64)) | (int64(uint64(by)>>(uint(r)%64))&q | int64(uint64(by)>>(uint(p)%64))&o | (int64(uint64(by)>>(uint(n)%64))&l | int64(uint64(by)>>(uint(k)%64))))))
	bz = (aZ<<(uint(k)%64) | aZ&l<<(uint(n)%64) | (aZ&o<<(uint(p)%64) | aZ&q<<(uint(r)%64)) | (int64(uint64(aZ)>>(uint(r)%64))&q | int64(uint64(aZ)>>(uint(p)%64))&o | (int64(uint64(aZ)>>(uint(n)%64))&l | int64(uint64(aZ)>>(uint(k)%64))))) * aP
	ar = bz<<(uint(k)%64) | bz&l<<(uint(n)%64) | (bz&o<<(uint(p)%64) | bz&q<<(uint(r)%64)) | (int64(uint64(bz)>>(uint(r)%64))&q | int64(uint64(bz)>>(uint(p)%64))&o | (int64(uint64(bz)>>(uint(n)%64))&l | int64(uint64(bz)>>(uint(k)%64)))) ^ aZ*aQ
	bA = (ar<<(uint(k)%64) | ar&l<<(uint(n)%64) | (ar&o<<(uint(p)%64) | ar&q<<(uint(r)%64)) | (int64(uint64(ar)>>(uint(r)%64))&q | int64(uint64(ar)>>(uint(p)%64))&o | (int64(uint64(ar)>>(uint(n)%64))&l | int64(uint64(ar)>>(uint(k)%64))))) * fb
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = base.I64_rotl(bA<<(uint(k)%64)|bA&l<<(uint(n)%64)|(bA&o<<(uint(p)%64)|bA&q<<(uint(r)%64))|(int64(uint64(bA)>>(uint(r)%64))&q|int64(uint64(bA)>>(uint(p)%64))&o|(int64(uint64(bA)>>(uint(n)%64))&l|int64(uint64(bA)>>(uint(k)%64))))^ar*fc, ar)
	vr = *(*int32)(unsafe.Add(a, uint32(c)+428))
	if vr != 0 {
		goto gs
	}
	mL = vq
gt:
	mM = O - mL
	if uint32(mM) <= uint32(base.I32_wrap_i64(ps)) {
		goto gu
	}
	vs = Fn10345(m, c+416, mM, b3)
	a = m.M
gu:
	if O == 0 {
		goto gv
	}
	mN = O
	eJ = fs + 64
gw:
	vt = *(*int32)(unsafe.Add(a, uint32(eJ+-4)))
	vu = *(*int32)(unsafe.Add(a, uint32(eJ)))
	Fn10336(m, c+416, vt, vu)
	a = m.M
	mO = mN + -1
	if mO != 0 {
		mN = mO
		eJ = eJ + 76
		goto gw
	}
gv:
	zT = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = zW
	zX = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = zY
gp:
	vv = Fn10344(m, c+88, hd, hc)
	a = m.M
	if vv != 0 {
		a9 = b7
		goto e
	}
	if lY == 0 {
		goto gx
	}
	Fn10267(m, c+216, lY+8, c+156, y)
	a = m.M
	vw = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch vw + 1 {
	case 0:
		goto gy
	case 1:
		goto gz
	default:
	}
	Ag = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ag
	Ah = *(*int64)(unsafe.Add(a, uint32(c)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ah
	Ai = *(*int64)(unsafe.Add(a, uint32(c)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Aj
	Ak = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ak
	goto m
fX:
	u7 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	hc = u7
	hd = ag
	goto be
e:
	if dc == -2 {
		goto gA
	}
	if !(dc < 1) {
		Fn12726(m, ag)
		a = m.M
	}
aa:
	if a9 == 0 {
		goto v
	}
	goto bh
gn:
	mA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mA {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = mA + 1
gB:
	ah = c + 416
	u9 = m.G0
	dd = u9 - 16
	m.G0 = dd
	mB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mB {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mB + 1
gC:
	Fn9690(m, dd, t)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mC {
		goto bl
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = mD
	if mD != 0 {
		goto bl
	}
	Fn2144(m, t)
	a = m.M
bl:
	eH = Fn12722(m, 48)
	a = m.M
	if eH == 0 {
		goto gD
	}
	zL = *(*int64)(unsafe.Add(a, uint32(dd)+8))
	*(*int64)(unsafe.Add(a, uint32(eH)+8)) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(eH))) = zM
	va = 0
	zN = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(ah)+48)) = zN
	zO = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(ah)+40)) = zO
	zP = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(ah)+32)) = zP
	zQ = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = zQ
	zR = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = zR
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(ah)+60)) = eH
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(ah))) = -1
	mE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mE {
		goto bm
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mF
	if mF != 0 {
		goto bm
	}
	Fn2144(m, z)
	a = m.M
bm:
	m.G0 = dd + 16
	he = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if he != vb {
		goto bn
	}
	eI = c + 12
	vc = m.G0
	b8 = vc - 16
	m.G0 = b8
	hf = 4
	mG = *(*int32)(unsafe.Add(a, uint32(eI)))
	vd = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	mH = mG << 1
	if uint32(hf) < uint32(mH) {
		goto gE
	}
	hg = hf
gF:
	Fn8635(m, b8+hf, mG, vd, hg, 8, 72)
	a = m.M
	ve = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if ve != 1 {
		goto gG
	}
	vf = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	vg = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	Fn8633(m, vf, vg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	vi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mI = 72
	base.MemoryCopy(m, vi+he*mI, c+416, mI)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = he + 1
	a9 = 0
	goto e
gE:
	hg = mH
	goto gF
gG:
	vh = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	*(*int32)(unsafe.Add(a, uint32(eI))) = hg
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = vh
	m.G0 = b8 + 16
	goto bn
gs:
	mL = int32(uint32(O) >> 1)
	goto gt
gH:
	N = eP
	nd = m5
gI:
	ne = *(*int32)(unsafe.Add(a, uint32(N+56)))
	if ne == -2 {
		goto gJ
	}
	Al = *(*int64)(unsafe.Add(a, uint32(N+60)))
	*(*int64)(unsafe.Add(a, uint32(lZ))) = Al
	vY = *(*int32)(unsafe.Add(a, uint32(N+68)))
	*(*int32)(unsafe.Add(a, uint32(lZ)+8)) = vY
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = ne
	Am = *(*int64)(unsafe.Add(a, uint32(N)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = Am
	An = *(*int64)(unsafe.Add(a, uint32(N)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = An
	Ao = *(*int64)(unsafe.Add(a, uint32(N)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = Aq
	Ar = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = Ar
	As = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = As
	nf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nf {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = nf + 1
gK:
	a8 = c + 344
	vZ = m.G0
	cb = vZ - 16
	m.G0 = cb
	Fn9690(m, cb, t)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ng {
		goto bo
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nh
	if nh != 0 {
		goto bo
	}
	Fn2144(m, t)
	a = m.M
bo:
	ni = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	if ni == -1 {
		goto gL
	}
	hl = *(*int32)(unsafe.Add(a, uint32(a8)+64))
	if hl != ni {
		goto gM
	}
	Fn10260(m, c+400)
	a = m.M
gM:
	*(*int32)(unsafe.Add(a, uint32(a8)+64)) = hl + 1
	v0 = *(*int32)(unsafe.Add(a, uint32(a8)+60))
	nj = v0 + hl<<4
	At = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(nj))) = At
	Au = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	*(*int64)(unsafe.Add(a, uint32(nj)+8)) = Au
gN:
	base.MemoryCopy(m, c+416, a8, int32(72))
	m.G0 = cb + 16
	hm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hm != v1 {
		goto bp
	}
	eT = c + 12
	v2 = m.G0
	cc = v2 - 16
	m.G0 = cc
	hn = 4
	nk = *(*int32)(unsafe.Add(a, uint32(eT)))
	v3 = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	nl = nk << 1
	if uint32(hn) < uint32(nl) {
		goto gO
	}
	ho = hn
gP:
	Fn8635(m, cc+hn, nk, v3, ho, 8, 72)
	a = m.M
	v4 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if v4 != 1 {
		goto gQ
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	v6 = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	Fn8633(m, v5, v6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+224))
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = vQ
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = eP
	m5 = m4 * 72
	m6 = eP + m5
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = m6
	if m4 != 0 {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = eP
	eQ = c + 200
	m7 = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	vR = base.I32_div_u_s(m7-hk, int32(72))
	if m7 == hk {
		goto gR
	}
	ca = hk
	m8 = vR
gS:
	Fn9357(m, ca+16)
	a = m.M
	m9 = ca + 56
	vS = *(*int32)(unsafe.Add(a, uint32(m9)))
	if vS == -1 {
		goto gT
	}
	Fn9358(m, m9)
	a = m.M
gT:
	vT = *(*int32)(unsafe.Add(a, uint32(ca)))
	if vT != -1 {
		goto gU
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	vU = 0
	vV = *(*int32)(unsafe.Add(a, _consts[10]))
	if vU < vV {
		goto gV
	}
	Fn8601(m, eR)
	a = m.M
x:
	nc = m8 + -1
	if nc != 0 {
		ca = ca + 72
		m8 = nc
		goto gS
	}
gR:
	vW = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	if vW == 0 {
		goto gW
	}
	vX = *(*int32)(unsafe.Add(a, uint32(eQ)))
	Fn12725(m, vX)
	a = m.M
gW:
	a9 = b7
	goto e
gy:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+220))
	dg = c + 416
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	vI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if vI != -2 {
		goto gX
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741824 <= mX {
		hj = cR
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = mX + 1
	dh = cR
gY:
	vK = m.G0
	cS = vK - 48
	m.G0 = cS
	vL = Fn1807(m, C, dh, eM)
	a = m.M
	if -1 < vL {
		pC = 0
		goto gZ
	}
	eN = Fn4125(m)
	a = m.M
	if eN == 0 {
		goto g0
	}
	vM = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	vN = *(*int32)(unsafe.Add(a, _consts[26]))
	if vN == 2 {
		goto g1
	}
	Fn8564(m, cS+47)
	a = m.M
g1:
	vO = *(*int32)(unsafe.Add(a, _consts[27]))
	if vM == vO {
		goto g2
	}
	Fn8565(m, cS+8, eN)
	a = m.M
g3:
	eO = cS + 8
	z7 = *(*int64)(unsafe.Add(a, uint32(eO)+24))
	*(*int64)(unsafe.Add(a, uint32(dg)+32)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(eO)+16))
	*(*int64)(unsafe.Add(a, uint32(dg)+24)) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(eO)+8))
	*(*int64)(unsafe.Add(a, uint32(dg)+16)) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(eO)))
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = Aa
	pC = 1
gZ:
	*(*int64)(unsafe.Add(a, uint32(dg))) = pC
	m0 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < m0 {
		goto bq
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = m1
	if m1 != 0 {
		goto bq
	}
	Fn2144(m, eM)
	a = m.M
bq:
	m2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < m2 {
		goto br
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = m3
	if m3 != 0 {
		goto br
	}
	Fn2144(m, dh)
	a = m.M
br:
	m.G0 = cS + 48
	Ab = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if Ab != 1 {
		a9 = b7
		goto e
	}
	pD = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = pG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = pG
	Ac = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Ac
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = pF
	Ad = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Ad
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = pE
	Ae = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Ae
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = pD
	Af = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Af
	vP = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = vP
	goto m
gx:
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	cP = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	vy = *(*int32)(unsafe.Add(a, uint32(a5)))
	if vy != -2 {
		goto g4
	}
	mP = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741824 <= mP {
		hi = cP
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = mP + 1
	de = cP
g5:
	mS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mS {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mS + 1
g6:
	df = c + 416
	vA = m.G0
	cQ = vA - 48
	m.G0 = cQ
	vB = Fn1807(m, C, de, z)
	a = m.M
	if -1 < vB {
		px = 0
		goto g7
	}
	eK = Fn4125(m)
	a = m.M
	if eK == 0 {
		goto g8
	}
	vC = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	vD = *(*int32)(unsafe.Add(a, _consts[26]))
	if vD == 2 {
		goto g9
	}
	Fn8564(m, cQ+47)
	a = m.M
g9:
	vE = *(*int32)(unsafe.Add(a, _consts[27]))
	if vC == vE {
		goto ha
	}
	Fn8565(m, cQ+8, eK)
	a = m.M
hb:
	eL = cQ + 8
	zZ = *(*int64)(unsafe.Add(a, uint32(eL)+24))
	*(*int64)(unsafe.Add(a, uint32(df)+32)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(eL)+16))
	*(*int64)(unsafe.Add(a, uint32(df)+24)) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(eL)+8))
	*(*int64)(unsafe.Add(a, uint32(df)+16)) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(eL)))
	*(*int64)(unsafe.Add(a, uint32(df)+8)) = z2
	px = 1
g7:
	*(*int64)(unsafe.Add(a, uint32(df))) = px
	mT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mT {
		goto bs
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mU
	if mU != 0 {
		goto bs
	}
	Fn2144(m, z)
	a = m.M
bs:
	mV = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < mV {
		goto bt
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = mW
	if mW != 0 {
		goto bt
	}
	Fn2144(m, de)
	a = m.M
bt:
	m.G0 = cQ + 48
	vF = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if vF == 0 {
		a9 = b7
		goto e
	}
	py = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = pB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = pB
	z3 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = z3
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = pA
	z4 = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = z4
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = pz
	z5 = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = z5
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = py
	z6 = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = z6
	vG = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = vG
	goto m
ac:
	de = hi
	goto g5
g4:
	mQ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if vx&255 == 0 {
		goto hc
	}
	mR = Fn3049(m, cP, mQ)
	a = m.M
	if mR != 0 {
		hi = mR
		goto ac
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	vz = Fn10346(m, cP, mQ)
	a = m.M
	hi = vz
	goto ac
ha:
	Fn8570(m, eK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g8:
	Fn8566(m, cQ+8)
	a = m.M
	goto hb
ab:
	dh = hj
	goto gY
gX:
	mY = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if vH&255 == 0 {
		goto hd
	}
	mZ = Fn3049(m, cR, mY)
	a = m.M
	if mZ != 0 {
		hj = mZ
		goto ab
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hd:
	vJ = Fn10346(m, cR, mY)
	a = m.M
	hj = vJ
	goto ab
g2:
	Fn8570(m, eN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g0:
	Fn8566(m, cS+8)
	a = m.M
	goto g3
gU:
	Fn9645(m, ca)
	a = m.M
	goto x
gV:
	na = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < na {
		goto x
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = nb
	if nb != 0 {
		goto x
	}
	Fn2144(m, eR)
	a = m.M
	goto x
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = nn
	eU = c + 200
	no = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	v9 = base.I32_div_u_s(no-hq, int32(72))
	if no == hq {
		goto he
	}
	cd = hq
	np = v9
hf:
	Fn9357(m, cd+16)
	a = m.M
	nq = cd + 56
	wa = *(*int32)(unsafe.Add(a, uint32(nq)))
	if wa == -1 {
		goto hg
	}
	Fn9358(m, nq)
	a = m.M
hg:
	wb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if wb != -1 {
		goto hh
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	wc = 0
	wd = *(*int32)(unsafe.Add(a, _consts[10]))
	if wc < wd {
		goto hi
	}
	Fn8601(m, eV)
	a = m.M
y:
	nt = np + -1
	if nt != 0 {
		cd = cd + 72
		np = nt
		goto hf
	}
he:
	we = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	if we == 0 {
		goto hj
	}
	wf = *(*int32)(unsafe.Add(a, uint32(eU)))
	Fn12725(m, wf)
	a = m.M
hj:
	a9 = b7
	goto e
gJ:
	nn = N + 72
	goto bu
hk:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	eS = Fn12722(m, 48)
	a = m.M
	if eS == 0 {
		goto hk
	}
	Av = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	*(*int64)(unsafe.Add(a, uint32(eS)+8)) = Av
	Aw = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(eS))) = Aw
	*(*int32)(unsafe.Add(a, uint32(a8)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(a8)+60)) = eS
	*(*int32)(unsafe.Add(a, uint32(a8)+56)) = 3
	goto gN
bp:
	hp = 72
	v8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, v8+hm*hp, c+416, hp)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hm + 1
	nm = nd + -72
	if nm == 0 {
		nn = m6
		goto bu
	}
	N = N + hp
	nd = nm
	goto gI
gO:
	ho = nl
	goto gP
gQ:
	v7 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ho
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = v7
	m.G0 = cc + 16
	goto bp
hh:
	Fn9645(m, cd)
	a = m.M
	goto y
hi:
	nr = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < nr {
		goto y
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = ns
	if ns != 0 {
		goto y
	}
	Fn2144(m, eV)
	a = m.M
	goto y
gA:
	nu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < nu {
		goto aa
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = nv
	if nv != 0 {
		goto aa
	}
	Fn2144(m, ag)
	a = m.M
	goto aa
cu:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	nB = 0
	goto cv
cw:
	nH = *(*int32)(unsafe.Add(a, uint32(c)+292))
	wo = base.B2i32(nH == -1)
	if nH == -1 {
		goto hl
	}
	nI = c + 416
	hs = c + 292
	nJ = 19581168
	wp = m.G0
	ai = wp - 48
	m.G0 = ai
	wq = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hs)+8))
	*(*int32)(unsafe.Add(a, uint32(ai))) = di
	hu = Fn2567(m, di)
	a = m.M
	if hu == 0 {
		goto hm
	}
	if di == 0 {
		goto hn
	}
	nK = di << 2
	hv = nK
	hw = hu + 16
	eX = 0
	hx = ht
ho:
	if hv != 0 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = eX
	nN = eX
hq:
	if di != nN {
		goto hr
	}
hn:
	nO = 0
	*(*int32)(unsafe.Add(a, uint32(nI))) = nO
	*(*int32)(unsafe.Add(a, uint32(nI)+4)) = hu
	if wq == nO {
		goto hs
	}
	Fn12725(m, ht)
	a = m.M
hs:
	m.G0 = ai + 48
	wt = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if wt == 0 {
		goto ht
	}
	pH = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = pK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = pK
	Ay = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Ay
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = pJ
	Az = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Az
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = pI
	AA = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = AA
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = pH
	AB = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = AB
	wu = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = wu
	nP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nP {
		goto bv
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nQ
	if nQ != 0 {
		goto bv
	}
	Fn2144(m, C)
	a = m.M
bv:
	W = y
	D = c
	Q = F
	R = B
	aj = 0
	X = C
	aB = ad
	aC = ae
	goto d
bw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n0
	*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(ae)
	e1 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = ad
	if e1 == 0 {
		goto ad
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < n1 {
		goto ad
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = n2
	if n2 != 0 {
		goto ad
	}
	Fn2144(m, e1)
	a = m.M
ad:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if hB == 0 {
		goto hu
	}
	n3 = hB << 3
	if n3+hB != -17 {
		wE = *(*int32)(unsafe.Add(a, uint32(c)+24))
		Fn12726(m, wE-n3+-8)
		a = m.M
	}
hu:
	hC = c + 12
	n4 = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	if n5 == 0 {
		goto hv
	}
	n6 = n5
	ce = n4
hw:
	Fn9357(m, ce+16)
	a = m.M
	n7 = ce + 56
	wF = *(*int32)(unsafe.Add(a, uint32(n7)))
	if wF == -1 {
		goto hx
	}
	Fn9358(m, n7)
	a = m.M
hx:
	wG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if wG != -1 {
		goto hy
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	wH = 0
	wI = *(*int32)(unsafe.Add(a, _consts[10]))
	if wH < wI {
		goto hz
	}
	Fn8601(m, e2)
	a = m.M
z:
	oa = n6 + -1
	if oa != 0 {
		n6 = oa
		ce = ce + 72
		goto hw
	}
hv:
	wJ = *(*int32)(unsafe.Add(a, uint32(hC)))
	if wJ == 0 {
		goto hA
	}
	Fn12725(m, n4)
	a = m.M
hA:
	ob = wo
	goto cy
hl:
	nS = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741824 <= nS {
		goto hB
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = nS + 1
hB:
	wz = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[1]))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[124])))
	if e0 == wz {
		goto hC
	}
	wA = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[124]))) = wA
	wB = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[125]))) = wB + -1
	Fn2197(m, e0)
	a = m.M
	cT = e0
hD:
	*(*int32)(unsafe.Add(a, uint32(cT+12))) = -1
	base.MemoryFill(m, cT+16, int32(0), int32(8))
	nU = *(*int32)(unsafe.Add(a, _consts[1]))
	nV = *(*int32)(unsafe.Add(a, uint32(nU+3836)))
	nW = nV + 4
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	hA = cT + -8
	*(*int32)(unsafe.Add(a, uint32(nX))) = hA
	nY = cT + -4
	wC = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = nX | wC&3
	nZ = nU + 3824
	wD = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = wD + 1
	*(*int32)(unsafe.Add(a, uint32(hA))) = nV
	*(*int32)(unsafe.Add(a, uint32(nW))) = hA
	dj = cT
hE:
	if dj == 0 {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(dj)+20)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = C
	n0 = dj
	goto bw
hr:
	Fn8840(m, ai, ai+4, 19579554, 223, nJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hG:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = hy
	if hz == ht+nK {
		nN = hy
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 0
	ws = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ws
	Fn8859(m, ai+8)
	a = m.M
	Fn8594(m, 19579444, 221, nJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hp:
	wr = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = wr
	nL = 4
	hy = eX + 1
	hz = hx + nL
	nM = hv + -4
	if nM != 0 {
		hv = nM
		hw = hw + nL
		eX = hy
		hx = hz
		goto ho
	}
	goto hG
ht:
	nR = c + 344
	wv = *(*int32)(unsafe.Add(a, uint32(c)+420))
	eY = Fn2567(m, 2)
	a = m.M
	if eY != 0 {
		goto hH
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hI:
	ww = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if ww != 1 {
		goto hJ
	}
	pL = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = pO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = pO
	AC = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = AC
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = pN
	AD = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = AD
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = pM
	AE = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = AE
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = pL
	AF = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = AF
	wx = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = wx
	W = y
	D = c
	Q = F
	R = B
	aj = 0
	X = C
	aB = ad
	aC = ae
	goto d
hH:
	*(*int32)(unsafe.Add(a, uint32(eY)+20)) = wv
	*(*int32)(unsafe.Add(a, uint32(eY)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(nR)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(nR))) = 0
	goto hI
hJ:
	wy = *(*int32)(unsafe.Add(a, uint32(c)+348))
	n0 = wy
	goto bw
hF:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hK:
	dj = 0
	goto hE
hC:
	nT = Fn4222(m, 20216096, 2)
	a = m.M
	if nT != 0 {
		cT = nT
		goto hD
	}
	goto hK
hy:
	Fn9645(m, ce)
	a = m.M
	goto z
hz:
	n8 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < n8 {
		goto z
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = n9
	if n9 != 0 {
		goto z
	}
	Fn2144(m, e2)
	a = m.M
	goto z
cB:
	og = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < og {
		goto I
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = oh
	if oh != 0 {
		goto I
	}
	Fn2144(m, e3)
	a = m.M
	goto I
n:
	goto ct
cs:
	op = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < op {
		goto n
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = oq
	if oq != 0 {
		goto n
	}
	Fn2144(m, ag)
	a = m.M
	goto n
bW:
	Fn9645(m, cf)
	a = m.M
	goto k
bX:
	oG = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < oG {
		goto k
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = oH
	if oH != 0 {
		goto k
	}
	Fn2144(m, e5)
	a = m.M
	goto k
b2:
	oN = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < oN {
		goto D
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = oO
	if oO != 0 {
		goto D
	}
	Fn2144(m, e6)
	a = m.M
	goto D
}
func Fn10289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Bd, Be, b, af, Bf, no, np, Bg, z, ec, Bh, Bi, cj, Bj, Bk, Bl int32
	var R, nq, nr, Bm, g9, k, ha, ns, Bn, Bo, nt, d, e, hb, nu, Bp int32
	var hc, Bq, aF, nv, nw, ed, bC, hd, nx, Br, he, Bs, aG, ny, nz, ee int32
	var bD, bE, nA, Bt, S, nB, ef, Bu, Bv, Bw, eg, nC, nD, aH, nE, nF int32
	var eh, bF, Bx, ck, By, Bz, nG, BA, hf, nH, nI, nJ, bG, ei, bH, nK int32
	var ag, nL, BB, BC, BD, BE, nM, nN, bI, BF, T, nO, nP, ej, BG, BH int32
	var BI, ek, nQ, nR, aI, nS, nT, el, bJ, BJ, cl, BK, BL, nU, BM, hg int32
	var nV, nW, nX, bK, em, bL, nY, ah, nZ, BN, BO, BP, BQ, n0, n1, BR int32
	var n2, BS, BT, n3, en, BU, BV, BW, BX, bM, n4, n5, BY, BZ, B0, B1 int32
	var eo, n6, B2, n7, l, B3, n8, B4, B5, n9, ep, B6, B7, B8, B9, bN int32
	var oa, ob, Ca, Cb, Cc, Cd, eq, oc, Ce, od, n, Cf, Cg, cm, Ch, Ci int32
	var oe, Cj, hh, of, og, oh, cn, er, bO, oi, ai, oj, Ck, Cl, Cm, Cn int32
	var ok, ol, Co, Cp, co, Cq, Cr, om, Cs, hi, on, oo, op, cp, es, bP int32
	var oq, aj, or, Ct, Cu, Cv, Cw, os, ot, Cx, bQ, et, ou, hj, Cy, Cz int32
	var bR, eu, ov, hk, hl, hm, ow, ox, ev, ew, hn, ho, hp, hq, oy, oz int32
	var CA, CB, CC, CD, CE, aJ, CF, CG, aK, CH, CI, aL, CJ, CK, aM, CL int32
	var CM, aN, CN, CO, aO, CP, CQ, aP, CR, CS, aQ, CT, CU, CV, CW, CX int32
	var CY, CZ, ex, C0, C1, ey, cq, oA, ez, C2, C3, C4, hr, A, oB, oC int32
	var oD, hs, oE, eA, oF, oG, ht, oH, C5, C6, eB, oI, hu, hv, eC, aY int32
	var hw, oJ, hx, oK, hy, eD, hz, B, oL, hA, cr, C7, eE, oM, eF, cs int32
	var C8, hB, C9, oN, oO, Da, eG, Db, Dc, Dd, C, oP, oQ, oR, De, Df int32
	var Dg, Dh, Di, Dj, Dk, oS, ct, Dl, eH, eI, Dm, aZ, hC, oT, hD, oU int32
	var Dn, oV, hE, hF, Do, Dp, Dq, Dr, Ds, Dt, Du, hG, oW, oX, hH, oY int32
	var hI, oZ, o0, hJ, Dv, a0, hK, o1, Dw, o2, hL, Dx, Dy, Dz, DA, DB int32
	var o3, eJ, o4, eK, o5, o6, o7, o8, DC, hM, hN, hO, o9, pa, pb, pc int32
	var pd, DD, hP, hQ, eL, eM, eN, eO, pe, pf, eP, a1, DE, pg, DF, cu int32
	var aR, eQ, ph, pi, hR, pj, pk, eR, bS, pl, pm, DG, hS, pn, eS, a2 int32
	var po, hT, hU, pp, hV, DH, eT, pq, DI, a3, hW, pr, hX, ps, DJ, pt int32
	var hY, hZ, DK, DL, DM, DN, DO, h0, pu, pv, pw, DP, px, h1, h2, h3 int32
	var DQ, DR, DS, py, h4, pz, h5, pA, pB, aS, bT, bU, aT, a4, cv, eU int32
	var pC, DT, pD, DU, pE, eV, h6, eW, a5, h7, pF, h8, h9, ia, eX, ib int32
	var pG, ic, eY, id, ie, pH, ig, cw, cx, V, pI, pJ, ih, pK, pL, DV int32
	var pM, eZ, cy, DW, ii, DX, pN, pO, DY, e0, DZ, D0, D1, D, pP, pQ int32
	var pR, D2, D3, D4, D5, D6, D7, D8, pS, cz, D9, e1, e2, Ea, a6, ij int32
	var pT, ik, pU, Eb, pV, il, im, Ec, Ed, Ee, Ef, Eg, Eh, Ei, in, pW int32
	var pX, io, pY, ip, pZ, p0, iq, Ej, a7, ir, p1, Ek, p2, is, El, Em int32
	var En, Eo, Ep, p3, e3, p4, e4, p5, p6, p7, p8, Eq, Er, Es, Et, p9 int32
	var qa, cA, cB, bV, qb, qc, qd, cC, it, iu, iv, qe, iw, qf, qg, qh int32
	var qi, qj, ix, qk, iy, ql, qm, qn, Eu, qo, qp, qq, Ev, qr, qs, qt int32
	var qu, qv, qw, cD, cE, bW, qx, qy, qz, cF, iz, iA, iB, qA, iC, qB int32
	var qC, qD, qE, qF, iD, qG, iE, qH, qI, qJ, Ew, qK, qL, qM, qN, qO int32
	var qP, qQ, qR, qS, Ex, Ey, Ez, cG, cH, bX, qT, qU, qV, cI, iF, iG int32
	var iH, qW, iI, qX, qY, qZ, q0, q1, iJ, q2, iK, q3, q4, q5, EA, cJ int32
	var cK, bY, q6, q7, q8, cL, iL, iM, iN, q9, iO, ra, rb, rc, rd, re int32
	var iP, rf, iQ, rg, rh, ri, EB, EC, ED, EE, cM, cN, cO, bZ, cP, cQ int32
	var cR, EF, rj, EG, EH, EI, ak, al, am, an, rk, rl, iR, rm, e5, EJ int32
	var EK, rn, ro, rp, EL, e6, rq, rr, EM, iS, iT, iU, e7, g, iV, iW int32
	var iX, rs, rt, ru, EN, EO, EP, iY, rv, rw, rx, iZ, e8, EQ, ER, ry int32
	var rz, rA, ES, e9, fa, fb, W, fc, fd, fe, ff, ET, EU, EV, EW, fg int32
	var rB, rC, rD, rE, EX, fh, cS, rF, fi, EY, EZ, E0, i0, E, rG, rH int32
	var rI, i1, rJ, fj, rK, rL, rM, rN, rO, E1, i2, rP, rQ, fk, a8, i3 int32
	var rR, i4, rS, i5, cT, i6, b0, rT, rU, E2, F, rV, E3, rW, cU, rX int32
	var fl, cV, E4, i7, E5, rY, rZ, E6, fm, E7, E8, E9, G, r0, r1, r2 int32
	var Fa, Fb, Fc, Fd, Fe, Ff, Fg, r3, cW, Fh, fn, fo, Fi, a9, i8, r4 int32
	var i9, r5, Fj, r6, ja, jb, Fk, Fl, Fm, Fn, Fo, Fp, Fq, jc, r7, r8 int32
	var jd, r9, je, sa, sb, jf, Fr, ba, jg, sc, Fs, sd, jh, Ft, Fu, Fv int32
	var Fw, Fx, se, fp, sf, fq, sg, sh, si, sj, Fy, ji, jj, jk, sk, sl int32
	var sm, sn, so, Fz, jl, jm, jn, fr, fs, ft, fu, sp, sq, fv, bb, FA int32
	var sr, FB, cX, aU, fw, fx, ss, st, su, FC, jo, sv, sw, jp, b1, sx int32
	var sy, FD, fy, aV, sz, sA, jq, sB, sC, FE, jr, sD, FF, fz, sE, FG int32
	var bc, js, sF, jt, sG, FH, sH, ju, jv, FI, FJ, FK, FL, FM, jw, sI int32
	var FN, sJ, sK, sL, sM, sN, sO, FO, FP, FQ, sP, sQ, jx, jy, sR, sS int32
	var bd, aW, cY, cZ, b2, c0, fA, sT, FR, sU, jz, sV, sW, fB, be, jA int32
	var sX, jB, jC, jD, fC, jE, sY, jF, c1, jG, b3, sZ, s0, FS, jH, s1 int32
	var s2, c2, X, s3, s4, jI, s5, s6, FT, s7, fD, c3, FU, jJ, FV, s8 int32
	var s9, FW, fE, FX, FY, FZ, H, ta, tb, tc, F0, F1, F2, F3, F4, F5 int32
	var F6, td, c4, F7, fF, fG, F8, bf, jK, te, jL, tf, F9, tg, jM, jN int32
	var Ga, Gb, Gc, Gd, Ge, Gf, Gg, jO, th, ti, jP, tj, jQ, tk, tl, jR int32
	var Gh, bg, jS, tm, Gi, tn, jT, Gj, Gk, Gl, Gm, Gn, to, fH, tp, fI int32
	var tq, tr, ts, tt, Go, Gp, Gq, Gr, tu, tv, c5, c6, b4, tw, tx, ty int32
	var c7, jU, jV, jW, tz, jX, tA, tB, tC, tD, tE, jY, tF, jZ, tG, tH int32
	var tI, Gs, tJ, tK, tL, Gt, tM, tN, tO, tP, tQ, tR, c8, c9, b5, tS int32
	var tT, tU, da, j0, j1, j2, tV, j3, tW, tX, tY, tZ, t0, j4, t1, j5 int32
	var t2, t3, t4, Gu, t5, t6, t7, t8, t9, ua, ub, uc, ud, Gv, Gw, Gx int32
	var db, dc, b6, ue, uf, ug, dd, j6, j7, j8, uh, j9, ui, uj, uk, ul int32
	var um, ka, un, kb, uo, up, uq, Gy, de, df, b7, ur, us, ut, dg, kc int32
	var kd, ke, uu, kf, uv, uw, ux, uy, uz, kg, uA, kh, uB, uC, uD, Gz int32
	var GA, GB, GC, dh, di, dj, b8, dk, dl, dm, GD, uE, GE, GF, GG, ao int32
	var ap, aq, ar, uF, uG, ki, uH, fJ, GH, GI, uI, uJ, uK, GJ, fK, uL int32
	var uM, GK, kj, kk, kl, fL, h, km, kn, ko, uN, uO, uP, GL, GM, GN int32
	var kp, uQ, uR, uS, kq, fM, GO, GP, uT, uU, uV, GQ, fN, fO, fP, Y int32
	var fQ, fR, fS, fT, GR, GS, GT, GU, GV, GW, o, GX, GY, dn, uW, uX int32
	var fU, GZ, G1, G2, kr, I, uY, uZ, u0, ks, kt, u1, G3, u2, ku, G4 int32
	var G5, fV, bh, kv, u3, kw, u4, kx, do, G6, p, G7, G8, J, G9, u5 int32
	var fW, dp, Ha, ky, Hb, u6, u7, Hc, fX, Hd, He, Hf, K, u8, u9, va int32
	var Hg, Hh, Hi, Hj, Hk, Hl, Hm, vb, dq, Hn, fY, fZ, Ho, bi, kz, vc int32
	var kA, vd, Hp, ve, kB, kC, Hq, Hr, Hs, Ht, Hu, Hv, Hw, kD, vf, vg int32
	var kE, vh, kF, vi, vj, kG, Hx, bj, kH, vk, Hy, vl, kI, Hz, HA, HB int32
	var HC, HD, vm, f0, vn, f1, vo, vp, vq, vr, HE, kJ, kK, kL, vs, vt int32
	var vu, vv, vw, HF, vx, f2, f3, f4, f5, vy, vz, kM, HG, HH, HI, HJ int32
	var q, HK, HL, kN, dr, vA, vB, kO, bk, vC, vD, HM, HN, HO, HP, r int32
	var HQ, HR, kP, HS, f6, vE, HT, bl, kQ, vF, kR, vG, HU, vH, kS, kT int32
	var HV, HW, HX, HY, HZ, kU, vI, H0, vJ, vK, H1, H2, vL, as, f7, ds int32
	var bm, f8, vM, H3, kV, H4, H5, f9, bn, kW, vN, kX, ga, kY, gb, kZ int32
	var vO, k0, dt, H6, s, H7, H8, k1, Z, vP, vQ, b9, vR, vS, H9, vT int32
	var gc, du, Ia, k2, Ib, vU, vV, Ic, gd, Id, Ie, If, L, vW, vX, vY int32
	var Ig, Ih, Ii, Ij, Ik, Il, Im, vZ, dv, In, ge, gf, Io, bo, k3, v0 int32
	var k4, v1, Ip, v2, k5, k6, Iq, Ir, Is, It, Iu, Iv, Iw, k7, v3, v4 int32
	var k8, v5, k9, v6, v7, la, Ix, bp, lb, v8, Iy, v9, lc, Iz, IA, IB int32
	var IC, ID, wa, gg, wb, gh, wc, wd, we, wf, IE, IF, IG, IH, wg, wh int32
	var dw, dx, ca, wi, wj, wk, dy, ld, le, lf, wl, lg, wm, wn, wo, wp int32
	var wq, lh, wr, li, ws, wt, wu, II, wv, ww, wx, IJ, wy, wz, wA, wB int32
	var wC, wD, dz, dA, cb, wE, wF, wG, dB, lj, lk, ll, wH, lm, wI, wJ int32
	var wK, wL, wM, ln, wN, lo, wO, wP, wQ, IK, wR, wS, wT, wU, wV, IL int32
	var IM, IN, dC, dD, cc, wW, wX, wY, dE, lp, lq, lr, wZ, ls, w0, w1 int32
	var w2, w3, w4, lt, w5, lu, w6, w7, w8, IO, dF, dG, cd, w9, xa, xb int32
	var dH, lv, lw, lx, xc, ly, xd, xe, xf, xg, xh, lz, xi, lA, xj, xk int32
	var xl, IP, IQ, IR, IS, dI, dJ, dK, IT, xm, IU, IV, IW, at, au, av int32
	var aw, xn, xo, lB, xp, gi, IX, IY, xq, xr, xs, IZ, gj, xt, xu, I0 int32
	var lC, lD, lE, gk, i, lF, lG, lH, xv, xw, xx, I1, I2, I3, lI, xy int32
	var xz, xA, lJ, gl, I4, I5, xB, xC, xD, I6, gm, gn, gp, aa, gq, gr int32
	var gs, gt, I7, I8, I9, Ja, Jb, Jc, t, Jd, Je, dL, xE, xF, gu, Jf int32
	var Jg, Jh, lK, N, xG, xH, xI, lL, lM, xJ, Ji, xK, lN, Jj, Jk, gv int32
	var bq, lO, xL, lP, xM, lQ, dM, Jl, u, Jm, Jn, O, Jo, xN, gw, dN int32
	var Jp, lR, Jq, xO, xP, Jr, gx, Js, Jt, Ju, P, xQ, xR, xS, Jv, Jw int32
	var Jx, Jy, Jz, JA, JB, xT, dO, JC, gy, gz, JD, br, lS, xU, lT, xV int32
	var JE, xW, lU, lV, JF, JG, JH, JI, JJ, JK, JL, lW, xX, xY, lX, xZ int32
	var lY, x0, x1, lZ, JM, bs, l4, x2, JN, x3, l5, JO, JP, JQ, JR, JS int32
	var x4, gA, x5, gB, x6, x7, x8, x9, JT, l6, l7, l8, ya, yb, yc, yd int32
	var ye, JU, yf, gC, gD, gE, gF, yg, yh, l9, JV, JW, JX, JY, v, JZ int32
	var J0, ma, dP, yi, yj, mb, bt, yk, yl, J1, J2, J3, J4, w, J5, J6 int32
	var mc, J7, gG, ym, J8, bu, md, yn, me, yo, J9, yp, mf, mg, Ka, Kb int32
	var Kc, Kd, Ke, mh, yq, Kf, yr, ys, Kg, Kh, yt, ax, gH, dQ, bv, gI int32
	var yu, Ki, mi, Kj, Kk, gJ, bw, mj, yv, mk, gK, ml, gL, mm, yw, mn int32
	var dR, Kl, x, Km, Kn, mo, ab, yx, yy, ce, yz, yA, Ko, yB, gM, dS int32
	var Kp, mp, Kq, yC, yD, Kr, gN, Ks, Kt, Ku, Q, yE, yF, yG, Kv, Kw int32
	var Kx, Ky, Kz, KA, KB, yH, dT, KC, gO, gP, KD, bx, mq, yI, mr, yJ int32
	var KE, yK, ms, mt, KF, KG, KH, KI, KJ, KK, KL, mu, yL, yM, mv, yN int32
	var mw, yO, yP, mx, KM, by, my, yQ, KN, yR, mz, KO, KP, KQ, KR, KS int32
	var yS, gQ, yT, gR, yU, yV, yW, yX, KT, KU, KV, KW, yY, yZ, dU, dV int32
	var cf, y0, y1, y2, dW, mA, mB, mC, y3, mD, y4, y5, y6, y7, y8, mE int32
	var y9, mF, za, zb, zc, KX, zd, ze, zf, KY, zg, zh, zi, zj, zk, zl int32
	var dX, dY, cg, zm, zn, zo, dZ, mG, mH, mI, zp, mJ, zq, zr, zs, zt int32
	var zu, mK, zv, mL, zw, zx, zy, KZ, zz, zA, zB, zC, zD, K0, K1, K2 int32
	var d0, d1, ch, zE, zF, zG, d2, mM, mN, mO, zH, mP, zI, zJ, zK, zL int32
	var zM, mQ, zN, mR, zO, zP, zQ, K3, d3, d4, ci, zR, zS, zT, d5, mS int32
	var mT, mU, zU, mV, zV, zW, zX, zY, zZ, mW, z0, mX, z1, z2, z3, K4 int32
	var K5, K6, K7, d6, d7, d8, K8, z4, K9, La, Lb, ay, az, aA, aB, z5 int32
	var z6, mY, z7, gS, Lc, Ld, z8, z9, Aa, Le, gT, Ab, Ac, Lf, mZ, m0 int32
	var m1, gU, j, m2, m3, m4, Ad, Ae, Af, Lg, Lh, Li, m5, Ag, Ah, Ai int32
	var m6, gV, Lj, Lk, Aj, Ak, Al, Ll, gW, gX, gY, ac, gZ, g0, g1, g2 int32
	var f, aC, aX, c, y, aD, U, ad, Lm, Am, Ln, m7, d9, m8, m9, An int32
	var na, Lo, g3, Lp, bz, nb, Ao, Lq, Ap, nc, Lr, Ls, Lt, Lu, Lv, aE int32
	var Aq, Lw, Ar, As, Lx, At, nd, Au, g4, Ly, Lz, Av, Aw, Ax, Ay, ne int32
	var Az, LA, ae, LB, nf, ea, ng, AA, nh, ni, g5, nj, LC, AB, nk, nl int32
	var AC, LD, AD, AE, LE, LF, LG, nm, AF, AG, AH, bA, AI, LH, LI, g6 int32
	var LJ, LK, AJ, AK, AL, LL, g7, nn, AM, AN, AO, bB, AP, LM, LN, g8 int32
	var LO, LP, AQ, AR, AS, LQ, eb int32
	var LR, LS, AT, AU, AV, AW, AX, LT, LU, LV, LW, LX, LY, LZ, L0, L2 int64
	var L4, L9, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, Mk, Ml, Mm, Mn int64
	var Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv, Mw, Mx, My, Mz, MA, MB, MC, MD int64
	var ME, MF, MG, MH, MI, MJ, MK, ML, AY, AZ, A0, MM, MN, MO, MP, MQ int64
	var MR, MS, MT, MU, MV, MW, MX, A1, MY, MZ, M0, M1, M2, M3, A2, M4 int64
	var M5, M6, M7, M8, M9, Na, Nb, Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk int64
	var Nl, Nm, Nn, A3, No, Np, Nq, Nr, Ns, Nt, A4, Nu, Nv, Nw, Nx, Ny int64
	var Nz, NA, NB, NC, ND, NE, NF, NG, NH, NI, NJ, NK, NL, NM, NN, NO int64
	var NP, NQ, NR, NS, NT, NU, NV, A5, NW, NX, NY, NZ, N0, N1, N2, N3 int64
	var N4, N5, N6, N7, N8, N9, Oa, Ob, Oc, Od, A6, Oe, Of, Og, Oh, Oi int64
	var Oj, Ok, Ol, Om, On, Oo, Op, Oq, Or, Os, Ot, Ou, Ov, Ow, Ox, Oy int64
	var Oz, OA, OB, OC, OD, OE, OF, A7, OG, OH, OI, OJ, OK, OL, OM, ON int64
	var OO, OP, OQ, OR, OS, OT, OU, OV, OW, OX, A8, OY, OZ, O0, O1, O2 int64
	var O3, O4, O5, O6, O7, O8, O9, Pa, Pb, Pc, Pd, Pe, Pf, Pg, Ph, Pi int64
	var Pj, A9, Ba, Bb, Bc, Pk, Pl, Pm, Pn int64
	_, _, _, _, _ = Bm, C2, EY, GZ, Jf
	Bd = 0
	Be = m.G0
	b = Be - 512
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(Bd)
	af = b + 352
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if no == 2 {
		goto cW
	}
	np = no
cX:
	Bg = m.G0
	z = Bg - 48
	m.G0 = z
	ec = *(*int32)(unsafe.Add(a, uint32(l2)))
	Bh = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(Bh)+87)))
	if Bi&4 != 0 {
		goto cY
	}
	cj = *(*int32)(unsafe.Add(a, _consts[126]))
	if 1073741823 < cj {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = cj + 1
	if cj == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = cj
	if cj != 0 {
		goto D
	}
	Fn2144(m, 20216096)
	a = m.M
D:
	if np&3 != 0 {
		goto ac
	}
	Fn10396(m, z, l2)
	a = m.M
	Bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if Bj != -1 {
		goto cZ
	}
	Bk = 0
	*(*uint8)(unsafe.Add(a, uint32(af)+12)) = uint8(Bk)
	LR = *(*int64)(unsafe.Add(a, uint32(z)+4))
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = LR
	*(*int32)(unsafe.Add(a, uint32(af))) = -1
ad:
	m.G0 = z + 48
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+364)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+356))
	ns = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if ns == -1 {
		goto c0
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Bn
	LT = *(*int64)(unsafe.Add(a, uint32(b)+381))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = LT
	LU = *(*int64)(unsafe.Add(a, uint32(b)+373))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = LU
	LV = *(*int64)(unsafe.Add(a, uint32(b)+365))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = LV
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(g9)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ha
	*(*int32)(unsafe.Add(a, uint32(l0))) = ns
	eb = b
o:
	m.G0 = eb + 512
	return
cW:
	np = Bf
	goto cX
ac:
	R = Fn12722(m, 72)
	a = m.M
	if R == 0 {
		goto c1
	}
	nq = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < nq {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = nq + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ec
	nr = -1
	*(*int32)(unsafe.Add(a, uint32(R))) = nr
	LS = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = LS
	Bm = 0
	AT = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = AT
	AU = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = AU
	AV = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = AV
	AW = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(R)+40)) = AW
	AX = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(R)+48)) = AX
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = AX
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = AW
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = AV
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = AU
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = AT
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = nr
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(af))) = 4294967296
	goto ad
cZ:
	Fn9637(m, z)
	a = m.M
	goto ac
cY:
	Bl = 2
	*(*uint8)(unsafe.Add(a, uint32(af)+12)) = uint8(Bl)
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(af))) = 8589934591
	goto ad
c1:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch Bo {
	default:
	case 1:
		goto c3
	case 2:
		nt = g9
		goto ae
	}
af:
	Fn10372(m, b+8, ha, k)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34359738368
	switch ha {
	default:
	case 1:
		goto c4
	case 2:
		goto c5
	case 3:
		goto c6
	case 4:
		goto c7
	case 5:
		goto c8
	}
	hb = *(*int32)(unsafe.Add(a, uint32(k)))
	nu = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741824 <= nu {
		hc = hb
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = nu + 1
	Bp = *(*int32)(unsafe.Add(a, uint32(k)))
	hc = Bp
c9:
	Bq = *(*int32)(unsafe.Add(a, uint32(hc)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Bq
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hc
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	nv = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 96
	if e&1 != 0 {
		goto da
	}
	nw = aF
db:
	if nv != 0 {
		goto dc
	}
	ed = aF
dd:
	if 1073741823 < uint32(ed) {
		goto a
	}
	bC = ed << 2
	if 2147483645 <= uint32(bC) {
		goto a
	}
	if bC != 0 {
		goto de
	}
	of = 0
	og = 4
df:
	oh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = oh
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = og
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = of
	if nv == oh {
		goto dg
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aF) < uint32(cn) {
		goto dh
	}
	if aF == cn {
		goto di
	}
	er = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn10405(m, b+352, er, bO, l2, l3, b+208, b+20, oi, cn, b+176, e, d, ai)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if oj == -1 {
		goto dj
	}
	Mu = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Mu
	Mv = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Mv
	Mw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Mw
	uE = oj
dk:
	GE = *(*int32)(unsafe.Add(a, uint32(b)+364))
	GF = *(*int32)(unsafe.Add(a, uint32(b)+360))
	GG = *(*int32)(unsafe.Add(a, uint32(b)+356))
	ao = GE
	ap = uE
	aq = GF
	ar = GG
h:
	uF = *(*int32)(unsafe.Add(a, uint32(b)+212))
	uG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if uG == 0 {
		goto dl
	}
	ki = uF
	uH = uG
dm:
	fJ = *(*int32)(unsafe.Add(a, uint32(ki)))
	GH = 0
	GI = *(*int32)(unsafe.Add(a, _consts[10]))
	if GH < GI {
		goto dn
	}
	Fn8601(m, fJ)
	a = m.M
E:
	uK = uH + -1
	if uK != 0 {
		ki = ki + 4
		uH = uK
		goto dm
	}
dl:
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if GJ != 0 {
		Fn12726(m, uF)
		a = m.M
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ap == -1 {
		kj = l0
		kk = l1
		kl = l2
		fL = fK
		h = b
		km = ao
		kn = aq
		ko = ar
		goto ag
	}
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Nz
	NA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = NA
	NB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = NB
	uL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < uL {
		goto ah
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = uM
	if uM != 0 {
		goto ah
	}
	Fn2144(m, fK)
	a = m.M
ah:
	GK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if GK == -1 {
		fN = l0
		fO = l1
		fP = l2
		Y = b
		fQ = ao
		fR = ap
		fS = aq
		fT = ar
		goto F
	}
	Fn9637(m, b+96)
	a = m.M
	fN = l0
	fO = l1
	fP = l2
	Y = b
	fQ = ao
	fR = ap
	fS = aq
	fT = ar
F:
	NF = *(*int64)(unsafe.Add(a, uint32(Y)+352))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = NF
	NG = *(*int64)(unsafe.Add(a, uint32(Y)+360))
	*(*int64)(unsafe.Add(a, uint32(Y)+40)) = NG
	NH = *(*int64)(unsafe.Add(a, uint32(Y)+368))
	*(*int64)(unsafe.Add(a, uint32(Y)+48)) = NH
	f = fN
	aC = fO
	aX = fP
	c = Y
	y = fQ
	aD = fR
	U = fS
	ad = fT
b:
	Pc = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = Pc
	Pd = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = Pd
	Pe = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Pe
	if aD == -1 {
		goto do
	}
	Pf = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = Pf
	Pg = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Pg
	Ph = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Ph
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	g7 = c
ai:
	nn = g7 + 20
	AM = *(*int32)(unsafe.Add(a, uint32(nn)+4))
	AN = *(*int32)(unsafe.Add(a, uint32(nn)+8))
	if AN == 0 {
		goto dp
	}
	AO = AN
	bB = AM
dq:
	Fn9357(m, bB+16)
	a = m.M
	AP = bB + 56
	LM = *(*int32)(unsafe.Add(a, uint32(AP)))
	if LM == -1 {
		goto dr
	}
	Fn9358(m, AP)
	a = m.M
dr:
	LN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if LN != -1 {
		goto ds
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	LO = 0
	LP = *(*int32)(unsafe.Add(a, _consts[10]))
	if LO < LP {
		goto dt
	}
	Fn8601(m, g8)
	a = m.M
p:
	AS = AO + -1
	if AS != 0 {
		AO = AS
		bB = bB + 72
		goto dq
	}
dp:
	LQ = *(*int32)(unsafe.Add(a, uint32(nn)))
	if LQ == 0 {
		goto du
	}
	Fn12725(m, AM)
	a = m.M
du:
	eb = g7
	goto o
ae:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(nt)
	goto af
c3:
	if g9&255 != 0 {
		goto af
	}
	nt = 0
	goto ae
q:
	O9 = *(*int64)(unsafe.Add(a, uint32(ac)+352))
	*(*int64)(unsafe.Add(a, uint32(ac)+32)) = O9
	Pa = *(*int64)(unsafe.Add(a, uint32(ac)+360))
	*(*int64)(unsafe.Add(a, uint32(ac)+40)) = Pa
	Pb = *(*int64)(unsafe.Add(a, uint32(ac)+368))
	*(*int64)(unsafe.Add(a, uint32(ac)+48)) = Pb
	f = gW
	aC = gX
	aX = gY
	c = ac
	y = gZ
	aD = g0
	U = g1
	ad = g2
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(j)+148)) = m2
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = m3
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = m4
	Ad = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Ad {
		goto ak
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = Ae
	if Ae != 0 {
		goto ak
	}
	Fn2144(m, gU)
	a = m.M
ak:
	Af = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if Af == -1 {
		goto dv
	}
	O6 = *(*int64)(unsafe.Add(a, uint32(j)+112))
	*(*int64)(unsafe.Add(a, uint32(j)+352)) = O6
	O7 = *(*int64)(unsafe.Add(a, uint32(j)+120))
	*(*int64)(unsafe.Add(a, uint32(j)+360)) = O7
	O8 = *(*int64)(unsafe.Add(a, uint32(j)+128))
	*(*int64)(unsafe.Add(a, uint32(j)+368)) = O8
	Lg = *(*int32)(unsafe.Add(a, uint32(j)+108))
	Lh = *(*int32)(unsafe.Add(a, uint32(j)+104))
	Li = *(*int32)(unsafe.Add(a, uint32(j)+100))
	m5 = j + 140
	Ag = *(*int32)(unsafe.Add(a, uint32(m5)+4))
	Ah = *(*int32)(unsafe.Add(a, uint32(m5)+8))
	if Ah == 0 {
		goto dw
	}
	Ai = Ah
	m6 = Ag
dx:
	gV = *(*int32)(unsafe.Add(a, uint32(m6)))
	Lj = 0
	Lk = *(*int32)(unsafe.Add(a, _consts[10]))
	if Lj < Lk {
		goto dy
	}
	Fn8601(m, gV)
	a = m.M
G:
	Al = Ai + -1
	if Al != 0 {
		Ai = Al
		m6 = m6 + 4
		goto dx
	}
dw:
	Ll = *(*int32)(unsafe.Add(a, uint32(m5)))
	if Ll == 0 {
		goto dz
	}
	Fn12725(m, Ag)
	a = m.M
dz:
	gW = mZ
	gX = m0
	gY = m1
	ac = j
	gZ = Lg
	g0 = Af
	g1 = Lh
	g2 = Li
	goto q
c:
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	z6 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if z6 == 0 {
		goto dA
	}
	mY = z5
	z7 = z6
dB:
	gS = *(*int32)(unsafe.Add(a, uint32(mY)))
	Lc = 0
	Ld = *(*int32)(unsafe.Add(a, _consts[10]))
	if Lc < Ld {
		goto dC
	}
	Fn8601(m, gS)
	a = m.M
H:
	Aa = z7 + -1
	if Aa != 0 {
		mY = mY + 4
		z7 = Aa
		goto dB
	}
dA:
	Le = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if Le != 0 {
		Fn12726(m, z5)
		a = m.M
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if az == -1 {
		mZ = l0
		m0 = l1
		m1 = l2
		gU = gT
		j = b
		m2 = ay
		m3 = aA
		m4 = aB
		goto aj
	}
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O3
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O4
	O5 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O5
	Ab = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < Ab {
		goto al
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = Ac
	if Ac != 0 {
		goto al
	}
	Fn2144(m, gT)
	a = m.M
al:
	Lf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Lf == -1 {
		gW = l0
		gX = l1
		gY = l2
		ac = b
		gZ = ay
		g0 = az
		g1 = aA
		g2 = aB
		goto q
	}
	Fn9637(m, b+96)
	a = m.M
	gW = l0
	gX = l1
	gY = l2
	ac = b
	gZ = ay
	g0 = az
	g1 = aA
	g2 = aB
	goto q
am:
	K9 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	La = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+356))
	ay = K9
	az = z4
	aA = La
	aB = Lb
	goto c
k:
	K8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mZ = l0
	m0 = l1
	m1 = l2
	gU = K8
	j = b
	m2 = d6
	m3 = d7
	m4 = d8
	goto aj
d:
	K5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	K7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	d6 = K5
	d7 = K6
	d8 = K7
	goto k
an:
	lL = nK + bG<<2
	lM = aH + (bG ^ -1)
	if lM != 0 {
		goto dD
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Ji = *(*int32)(unsafe.Add(a, uint32(xJ)))
	if Ji != -1 {
		goto d
	}
	xK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lN = *(*int32)(unsafe.Add(a, uint32(l2)))
	Jj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Jk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gv = b + 408
	lO = xK + 1
	lP = Jj
	lQ = xK
	bq = lO
	xL = lP
	xM = lQ
dE:
	dM = xL + 1
	Jl = m.G0
	u = Jl - 80
	m.G0 = u
	Fn8673(m, u+8, Jk)
	a = m.M
	Jm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	switch Jm {
	case 0:
		goto dF
	default:
	case 2:
		O = 0
		goto ao
	}
	Ow = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+72)) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+64)) = Ox
	Oy = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = Oz
	Fn8600(m, 19765996, 34, u+48, 19763416, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I7 + 1
	I8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)))
	if I9 != -1 {
		goto d
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Ja + 1
	Jb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Jc = m.G0
	t = Jc - 80
	m.G0 = t
	Fn8673(m, t+8, Jb)
	a = m.M
	Jd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	switch Jd {
	case 0:
		goto dG
	default:
	case 2:
		dL = 0
		goto aq
	}
	Os = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(t)+72)) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+64)) = Ot
	Ou = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+56)) = Ou
	Ov = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = Ov
	Fn8600(m, 19765996, 34, t+48, 19763416, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Op = *(*int64)(unsafe.Add(a, uint32(aa)+352))
	*(*int64)(unsafe.Add(a, uint32(aa)+32)) = Op
	Oq = *(*int64)(unsafe.Add(a, uint32(aa)+360))
	*(*int64)(unsafe.Add(a, uint32(aa)+40)) = Oq
	Or = *(*int64)(unsafe.Add(a, uint32(aa)+368))
	*(*int64)(unsafe.Add(a, uint32(aa)+48)) = Or
	f = gm
	aC = gn
	aX = gp
	c = aa
	y = gq
	aD = gr
	U = gs
	ad = gt
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = lF
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = lG
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = lH
	xv = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < xv {
		goto as
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = xw
	if xw != 0 {
		goto as
	}
	Fn2144(m, gk)
	a = m.M
as:
	xx = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if xx == -1 {
		goto dH
	}
	Om = *(*int64)(unsafe.Add(a, uint32(i)+112))
	*(*int64)(unsafe.Add(a, uint32(i)+352)) = Om
	On = *(*int64)(unsafe.Add(a, uint32(i)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+360)) = On
	Oo = *(*int64)(unsafe.Add(a, uint32(i)+128))
	*(*int64)(unsafe.Add(a, uint32(i)+368)) = Oo
	I1 = *(*int32)(unsafe.Add(a, uint32(i)+108))
	I2 = *(*int32)(unsafe.Add(a, uint32(i)+104))
	I3 = *(*int32)(unsafe.Add(a, uint32(i)+100))
	lI = i + 140
	xy = *(*int32)(unsafe.Add(a, uint32(lI)+4))
	xz = *(*int32)(unsafe.Add(a, uint32(lI)+8))
	if xz == 0 {
		goto dI
	}
	xA = xz
	lJ = xy
dJ:
	gl = *(*int32)(unsafe.Add(a, uint32(lJ)))
	I4 = 0
	I5 = *(*int32)(unsafe.Add(a, _consts[10]))
	if I4 < I5 {
		goto dK
	}
	Fn8601(m, gl)
	a = m.M
I:
	xD = xA + -1
	if xD != 0 {
		xA = xD
		lJ = lJ + 4
		goto dJ
	}
dI:
	I6 = *(*int32)(unsafe.Add(a, uint32(lI)))
	if I6 == 0 {
		goto dL
	}
	Fn12725(m, xy)
	a = m.M
dL:
	gm = lC
	gn = lD
	gp = lE
	aa = i
	gq = I1
	gr = xx
	gs = I2
	gt = I3
	goto r
e:
	xn = *(*int32)(unsafe.Add(a, uint32(b)+212))
	xo = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if xo == 0 {
		goto dM
	}
	lB = xn
	xp = xo
dN:
	gi = *(*int32)(unsafe.Add(a, uint32(lB)))
	IX = 0
	IY = *(*int32)(unsafe.Add(a, _consts[10]))
	if IX < IY {
		goto dO
	}
	Fn8601(m, gi)
	a = m.M
J:
	xs = xp + -1
	if xs != 0 {
		lB = lB + 4
		xp = xs
		goto dN
	}
dM:
	IZ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if IZ != 0 {
		Fn12726(m, xn)
		a = m.M
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if au == -1 {
		lC = l0
		lD = l1
		lE = l2
		gk = gj
		i = b
		lF = at
		lG = av
		lH = aw
		goto ar
	}
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Ok
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Ol
	xt = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < xt {
		goto at
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = xu
	if xu != 0 {
		goto at
	}
	Fn2144(m, gj)
	a = m.M
at:
	I0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I0 == -1 {
		gm = l0
		gn = l1
		gp = l2
		aa = b
		gq = at
		gr = au
		gs = av
		gt = aw
		goto r
	}
	Fn9637(m, b+96)
	a = m.M
	gm = l0
	gn = l1
	gp = l2
	aa = b
	gq = at
	gr = au
	gs = av
	gt = aw
	goto r
au:
	IU = *(*int32)(unsafe.Add(a, uint32(b)+364))
	IV = *(*int32)(unsafe.Add(a, uint32(b)+360))
	IW = *(*int32)(unsafe.Add(a, uint32(b)+356))
	at = IU
	au = xm
	av = IV
	aw = IW
	goto e
l:
	IT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lC = l0
	lD = l1
	lE = l2
	gk = IT
	i = b
	lF = dI
	lG = dJ
	lH = dK
	goto ar
f:
	IQ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	IR = *(*int32)(unsafe.Add(a, uint32(b)+212))
	IS = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dI = IQ
	dJ = IR
	dK = IS
	goto l
av:
	ks = nY + bK<<2
	kt = aI + (bK ^ -1)
	if kt != 0 {
		goto dP
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	G3 = *(*int32)(unsafe.Add(a, uint32(u1)))
	if G3 != -1 {
		goto f
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ku = *(*int32)(unsafe.Add(a, uint32(l2)))
	G4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	G5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fV = b + 408
	kv = u2 + 1
	kw = G4
	kx = u2
	bh = kv
	u3 = kw
	u4 = kx
dQ:
	do = u3 + 1
	G6 = m.G0
	p = G6 - 80
	m.G0 = p
	Fn8673(m, p+8, G5)
	a = m.M
	G7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	switch G7 {
	case 0:
		goto dR
	default:
	case 2:
		J = 0
		goto aw
	}
	NM = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+72)) = NM
	NN = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+64)) = NN
	NO = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = NP
	Fn8600(m, 19766048, 40, p+48, 19763416, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	GR = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = GR + 1
	GS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	GT = *(*int32)(unsafe.Add(a, uint32(GS)))
	if GT != -1 {
		goto f
	}
	GU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = GU + 1
	GV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	GW = m.G0
	o = GW - 80
	m.G0 = o
	Fn8673(m, o+8, GV)
	a = m.M
	GX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	switch GX {
	case 0:
		goto dS
	default:
	case 2:
		dn = 0
		goto ay
	}
	NI = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+72)) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+64)) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = NK
	NL = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = NL
	Fn8600(m, 19766048, 40, o+48, 19763416, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+148)) = km
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = kn
	*(*int32)(unsafe.Add(a, uint32(h)+140)) = ko
	uN = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < uN {
		goto az
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = uO
	if uO != 0 {
		goto az
	}
	Fn2144(m, fL)
	a = m.M
az:
	uP = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if uP == -1 {
		goto dT
	}
	NC = *(*int64)(unsafe.Add(a, uint32(h)+112))
	*(*int64)(unsafe.Add(a, uint32(h)+352)) = NC
	ND = *(*int64)(unsafe.Add(a, uint32(h)+120))
	*(*int64)(unsafe.Add(a, uint32(h)+360)) = ND
	NE = *(*int64)(unsafe.Add(a, uint32(h)+128))
	*(*int64)(unsafe.Add(a, uint32(h)+368)) = NE
	GL = *(*int32)(unsafe.Add(a, uint32(h)+108))
	GM = *(*int32)(unsafe.Add(a, uint32(h)+104))
	GN = *(*int32)(unsafe.Add(a, uint32(h)+100))
	kp = h + 140
	uQ = *(*int32)(unsafe.Add(a, uint32(kp)+4))
	uR = *(*int32)(unsafe.Add(a, uint32(kp)+8))
	if uR == 0 {
		goto dU
	}
	uS = uR
	kq = uQ
dV:
	fM = *(*int32)(unsafe.Add(a, uint32(kq)))
	GO = 0
	GP = *(*int32)(unsafe.Add(a, _consts[10]))
	if GO < GP {
		goto dW
	}
	Fn8601(m, fM)
	a = m.M
K:
	uV = uS + -1
	if uV != 0 {
		uS = uV
		kq = kq + 4
		goto dV
	}
dU:
	GQ = *(*int32)(unsafe.Add(a, uint32(kp)))
	if GQ == 0 {
		goto dX
	}
	Fn12725(m, uQ)
	a = m.M
dX:
	fN = kj
	fO = kk
	fP = kl
	Y = h
	fQ = GL
	fR = uP
	fS = GM
	fT = GN
	goto F
m:
	GD = *(*int32)(unsafe.Add(a, uint32(b8)+180))
	kj = dh
	kk = di
	kl = dj
	fL = GD
	h = b8
	km = dk
	kn = dl
	ko = dm
	goto ag
i:
	GA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	GB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	GC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dh = l0
	di = l1
	dj = l2
	b8 = b
	dk = GA
	dl = GB
	dm = GC
	goto m
aA:
	i1 = oi + cn<<2
	rJ = cn ^ -1
	fj = aF + rJ
	if fj != 0 {
		goto dY
	}
	rK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	rL = rK + 1
	rM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	rN = *(*int32)(unsafe.Add(a, uint32(b)+196))
	rO = *(*int32)(unsafe.Add(a, uint32(b)+176))
	E1 = *(*int32)(unsafe.Add(a, uint32(rO)))
	if E1 != -1 {
		jl = rL
		jm = rN
		jn = rM
		goto aB
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	rP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fk = b + 408
	i3 = rL
	i4 = rK
	i5 = rN
	i6 = rM
	a8 = i3
	rR = i4
	rS = i5
	cT = i6
dZ:
	b0 = rS + 1
	rT = *(*int32)(unsafe.Add(a, uint32(rP)+8))
	if uint32(rQ) < uint32(rT) {
		goto d0
	}
	rU = rT
d1:
	if uint32(cT) < uint32(rU) {
		goto d2
	}
	jl = a8
	jm = b0
	jn = cT
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jm
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = jl
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jn
	goto i
aC:
	ET = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ET + 1
	EU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	EV = *(*int32)(unsafe.Add(a, uint32(EU)))
	if EV != -1 {
		goto i
	}
	EW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = EW + 1
	fg = *(*int32)(unsafe.Add(a, uint32(b)+184))
	rB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	rC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+8))
	if uint32(rB) < uint32(rD) {
		goto d3
	}
	rE = rD
d4:
	if uint32(rE) <= uint32(fg) {
		goto i
	}
	EX = *(*int32)(unsafe.Add(a, uint32(rC)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(EX+fg<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(fh)))
	if cS < 1073741824 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fg + 1
L:
	fi = Fn12723(m, 5)
	a = m.M
	if fi == 0 {
		goto d6
	}
	EY = 0
	EZ = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(fi)+4)) = uint8(EZ)
	E0 = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(fi))) = E0
	i0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = Fn12723(m, 72)
	a = m.M
	if E == 0 {
		goto d7
	}
	rG = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < rG {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = rG + 1
d8:
	rH = -1
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = rH
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = aF
	*(*int64)(unsafe.Add(a, uint32(E)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = fi
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(E))) = rH
	rI = 1
	ao = rI
	ap = 0
	aq = E
	ar = rI
	goto h
s:
	Nf = *(*int64)(unsafe.Add(a, uint32(W)+352))
	*(*int64)(unsafe.Add(a, uint32(W)+32)) = Nf
	Ng = *(*int64)(unsafe.Add(a, uint32(W)+360))
	*(*int64)(unsafe.Add(a, uint32(W)+40)) = Ng
	Nh = *(*int64)(unsafe.Add(a, uint32(W)+368))
	*(*int64)(unsafe.Add(a, uint32(W)+48)) = Nh
	f = e9
	aC = fa
	aX = fb
	c = W
	y = fc
	aD = fd
	U = fe
	ad = ff
	goto b
aD:
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = iV
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = iW
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = iX
	rs = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < rs {
		goto aE
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = rt
	if rt != 0 {
		goto aE
	}
	Fn2144(m, e7)
	a = m.M
aE:
	ru = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if ru == -1 {
		goto d9
	}
	Nc = *(*int64)(unsafe.Add(a, uint32(g)+112))
	*(*int64)(unsafe.Add(a, uint32(g)+352)) = Nc
	Nd = *(*int64)(unsafe.Add(a, uint32(g)+120))
	*(*int64)(unsafe.Add(a, uint32(g)+360)) = Nd
	Ne = *(*int64)(unsafe.Add(a, uint32(g)+128))
	*(*int64)(unsafe.Add(a, uint32(g)+368)) = Ne
	EN = *(*int32)(unsafe.Add(a, uint32(g)+108))
	EO = *(*int32)(unsafe.Add(a, uint32(g)+104))
	EP = *(*int32)(unsafe.Add(a, uint32(g)+100))
	iY = g + 140
	rv = *(*int32)(unsafe.Add(a, uint32(iY)+4))
	rw = *(*int32)(unsafe.Add(a, uint32(iY)+8))
	if rw == 0 {
		goto ea
	}
	rx = rw
	iZ = rv
eb:
	e8 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	EQ = 0
	ER = *(*int32)(unsafe.Add(a, _consts[10]))
	if EQ < ER {
		goto ec
	}
	Fn8601(m, e8)
	a = m.M
M:
	rA = rx + -1
	if rA != 0 {
		rx = rA
		iZ = iZ + 4
		goto eb
	}
ea:
	ES = *(*int32)(unsafe.Add(a, uint32(iY)))
	if ES == 0 {
		goto ed
	}
	Fn12725(m, rv)
	a = m.M
ed:
	e9 = iS
	fa = iT
	fb = iU
	W = g
	fc = EN
	fd = ru
	fe = EO
	ff = EP
	goto s
g:
	rk = *(*int32)(unsafe.Add(a, uint32(b)+212))
	rl = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if rl == 0 {
		goto ee
	}
	iR = rk
	rm = rl
ef:
	e5 = *(*int32)(unsafe.Add(a, uint32(iR)))
	EJ = 0
	EK = *(*int32)(unsafe.Add(a, _consts[10]))
	if EJ < EK {
		goto eg
	}
	Fn8601(m, e5)
	a = m.M
N:
	rp = rm + -1
	if rp != 0 {
		iR = iR + 4
		rm = rp
		goto ef
	}
ee:
	EL = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if EL != 0 {
		Fn12726(m, rk)
		a = m.M
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if al == -1 {
		iS = l0
		iT = l1
		iU = l2
		e7 = e6
		g = b
		iV = ak
		iW = am
		iX = an
		goto aD
	}
	M9 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = M9
	Na = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Na
	Nb = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Nb
	rq = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < rq {
		goto aF
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = rr
	if rr != 0 {
		goto aF
	}
	Fn2144(m, e6)
	a = m.M
aF:
	EM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if EM == -1 {
		e9 = l0
		fa = l1
		fb = l2
		W = b
		fc = ak
		fd = al
		fe = am
		ff = an
		goto s
	}
	Fn9637(m, b+96)
	a = m.M
	e9 = l0
	fa = l1
	fb = l2
	W = b
	fc = ak
	fd = al
	fe = am
	ff = an
	goto s
aG:
	EG = *(*int32)(unsafe.Add(a, uint32(b)+364))
	EH = *(*int32)(unsafe.Add(a, uint32(b)+360))
	EI = *(*int32)(unsafe.Add(a, uint32(b)+356))
	ak = EG
	al = rj
	am = EH
	an = EI
	goto g
n:
	EF = *(*int32)(unsafe.Add(a, uint32(bZ)+180))
	iS = cM
	iT = cN
	iU = cO
	e7 = EF
	g = bZ
	iV = cP
	iW = cQ
	iX = cR
	goto aD
j:
	EC = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ED = *(*int32)(unsafe.Add(a, uint32(b)+212))
	EE = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cM = l0
	cN = l1
	cO = l2
	bZ = b
	cP = EC
	cQ = ED
	cR = EE
	goto n
aH:
	hs = oq + cp<<2
	oE = cp ^ -1
	eA = aG + oE
	if eA != 0 {
		goto eh
	}
	oF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oG = oF + 1
	ht = *(*int32)(unsafe.Add(a, uint32(b)+196))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+176))
	C5 = *(*int32)(unsafe.Add(a, uint32(oH)))
	if C5 != -1 {
		hP = oG
		hQ = ht
		goto aI
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(oI) < uint32(eB) {
		goto ei
	}
	hu = oI
ej:
	hv = *(*int32)(unsafe.Add(a, uint32(l2)))
	eC = b + 408
	hw = oG
	hx = oF
	hy = ht
	hz = eB
	aY = hw
	oJ = hx
	oK = hy
	eD = hz
ek:
	if eD != hu {
		goto el
	}
	hP = aY
	hQ = ht + hu - eB + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hQ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hP
	goto j
aJ:
	CW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = CW + 1
	CX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	CY = *(*int32)(unsafe.Add(a, uint32(CX)))
	if CY != -1 {
		goto j
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = CZ + 1
	ex = *(*int32)(unsafe.Add(a, uint32(b)+184))
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(C0) <= uint32(ex) {
		goto j
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ey = *(*int32)(unsafe.Add(a, uint32(C1+ex<<2+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(ey)))
	if cq < 1073741824 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ex + 1
O:
	ez = Fn12723(m, 5)
	a = m.M
	if ez == 0 {
		goto en
	}
	C2 = 0
	C3 = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(ez)+4)) = uint8(C3)
	C4 = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(ez))) = C4
	hr = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = Fn12723(m, 72)
	a = m.M
	if A == 0 {
		goto eo
	}
	oB = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < oB {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = oB + 1
ep:
	oC = -1
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = oC
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = aG
	*(*int64)(unsafe.Add(a, uint32(A)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = ez
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = hr
	*(*int32)(unsafe.Add(a, uint32(A))) = oC
	oD = 1
	ak = oD
	al = 0
	am = A
	an = oD
	goto g
eq:
	CV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if CV != 0 {
		goto f
	}
	goto ax
er:
	CU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if CU != 0 {
		goto d
	}
	goto ap
es:
	CS = m.G0
	aQ = CS - 32
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = 183
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 19577884
	CT = 1
	*(*uint16)(unsafe.Add(a, uint32(aQ)+28)) = uint16(CT)
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = 19577976
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = aQ + 12
	Fn11145(m, aQ+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	CQ = m.G0
	aP = CQ - 32
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = 19778828
	CR = 1
	*(*uint16)(unsafe.Add(a, uint32(aP)+28)) = uint16(CR)
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = 19577868
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = aP + 12
	Fn11145(m, aP+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	Fn8571(m, 4, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	CO = m.G0
	aO = CO - 32
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = 183
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 19577884
	CP = 1
	*(*uint16)(unsafe.Add(a, uint32(aO)+28)) = uint16(CP)
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = 19577976
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = aO + 12
	Fn11145(m, aO+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	CM = m.G0
	aN = CM - 32
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = 19778828
	CN = 1
	*(*uint16)(unsafe.Add(a, uint32(aN)+28)) = uint16(CN)
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = 19577868
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = aN + 12
	Fn11145(m, aN+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	Fn8571(m, 4, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	Fn8570(m, ep)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	Fn8570(m, en)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	CK = m.G0
	aM = CK - 32
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 183
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = 19577884
	CL = 1
	*(*uint16)(unsafe.Add(a, uint32(aM)+28)) = uint16(CL)
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = 19577976
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = aM + 12
	Fn11145(m, aM+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	CI = m.G0
	aL = CI - 32
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = 19778828
	CJ = 1
	*(*uint16)(unsafe.Add(a, uint32(aL)+28)) = uint16(CJ)
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = 19577868
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = aL + 12
	Fn11145(m, aL+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	Fn8571(m, 4, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	CG = m.G0
	aK = CG - 32
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = 183
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = 19577884
	CH = 1
	*(*uint16)(unsafe.Add(a, uint32(aK)+28)) = uint16(CH)
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = 19577976
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = aK + 12
	Fn11145(m, aK+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	CE = m.G0
	aJ = CE - 32
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = 19778828
	CF = 1
	*(*uint16)(unsafe.Add(a, uint32(aJ)+28)) = uint16(CF)
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = 19577868
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = aJ + 12
	Fn11145(m, aJ+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	Fn8571(m, 4, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	Fn10407(m, b+352, b+280, n2)
	a = m.M
	MP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = MP
	MQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = MQ
	MR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = MR
	CA = *(*int32)(unsafe.Add(a, uint32(b)+352))
	CB = *(*int32)(unsafe.Add(a, uint32(b)+356))
	CC = *(*int32)(unsafe.Add(a, uint32(b)+360))
	CD = *(*int32)(unsafe.Add(a, uint32(b)+364))
	f = l0
	aC = l1
	aX = l2
	c = b
	y = CD
	aD = CA
	U = CC
	ad = CB
	goto b
eF:
	Fn10407(m, b+352, b+280, n8)
	a = m.M
	MM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = MM
	MN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = MN
	MO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = MO
	hn = *(*int32)(unsafe.Add(a, uint32(b)+352))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+356))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+360))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+364))
	oy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oy {
		f = l0
		aC = l1
		aX = l2
		c = b
		y = hq
		aD = hn
		U = hp
		ad = ho
		goto b
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oz
	if oz != 0 {
		f = l0
		aC = l1
		aX = l2
		c = b
		y = hq
		aD = hn
		U = hp
		ad = ho
		goto b
	}
	Fn2144(m, k)
	a = m.M
	f = l0
	aC = l1
	aX = l2
	c = b
	y = hq
	aD = hn
	U = hp
	ad = ho
	goto b
t:
	AY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = AZ
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = AY
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = AZ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ew
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g7 = b
	goto ai
aK:
	hk = b + 480
	MJ = *(*int64)(unsafe.Add(a, uint32(hk)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = MJ
	MK = *(*int64)(unsafe.Add(a, uint32(hk)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = MK
	ML = *(*int64)(unsafe.Add(a, uint32(hk)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ML
	hl = *(*int32)(unsafe.Add(a, uint32(b)+476))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+472))
	ow = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ow {
		ev = hm
		ew = hl
		goto t
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ox
	if ox != 0 {
		ev = hm
		ew = hl
		goto t
	}
	Fn2144(m, k)
	a = m.M
	ev = hm
	ew = hl
	goto t
eG:
	bR = b + 472
	eu = Fn12722(m, 8)
	a = m.M
	if eu != 0 {
		goto eH
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	hj = b + 440
	MG = *(*int64)(unsafe.Add(a, uint32(hj)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = MG
	MH = *(*int64)(unsafe.Add(a, uint32(hj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = MH
	MI = *(*int64)(unsafe.Add(a, uint32(hj)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = MI
	Cy = *(*int32)(unsafe.Add(a, uint32(b)+436))
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+432))
	ev = Cz
	ew = Cy
	goto t
eI:
	bQ = b + 432
	et = Fn12722(m, 8)
	a = m.M
	if et != 0 {
		goto eJ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	op = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = op
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oo
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = on
	if ny == op {
		goto eK
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aG) < uint32(cp) {
		goto et
	}
	if aG == cp {
		goto es
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	oq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn10406(m, b+352, es, bP, l2, l3, b+208, b+20, oq, cp, b+176, e, d, aj)
	a = m.M
	or = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if or == -1 {
		goto eL
	}
	MA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = MA
	MB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = MB
	MC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = MC
	rj = or
	goto aG
eM:
	Cp = m.G0
	co = Cp - 16
	m.G0 = co
	if 4 <= uint32(bD) {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = 0
	Cq = Fn12730(m, co+12, 4, bD)
	a = m.M
	Cr = *(*int32)(unsafe.Add(a, uint32(co)+12))
	if Cq != 0 {
		goto eO
	}
	om = Cr
eP:
	hi = om
eQ:
	m.G0 = co + 16
	if hi == 0 {
		goto eu
	}
	on = ee
	oo = hi
	goto aM
de:
	Cg = m.G0
	cm = Cg - 16
	m.G0 = cm
	if 4 <= uint32(bC) {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = 0
	Ch = Fn12730(m, cm+12, 4, bC)
	a = m.M
	Ci = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if Ch != 0 {
		goto eS
	}
	oe = Ci
eT:
	hh = oe
eU:
	m.G0 = cm + 16
	if hh == 0 {
		goto ev
	}
	of = ed
	og = hh
	goto df
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b + 20
	n8 = Fn571(m, k)
	a = m.M
	if n8 != 0 {
		goto eF
	}
	B4 = 0
	B5 = *(*int32)(unsafe.Add(a, _consts[25]))
	n9 = B5 + 88
	ep = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = B4
	if ep == 0 {
		goto eG
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	B7 = *(*int32)(unsafe.Add(a, _consts[26]))
	if B7 == 2 {
		goto eV
	}
	B8 = 0
	B9 = m.G0
	bN = B9 - 16
	m.G0 = bN
	oa = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = B8
	ob = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = ob
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = oa
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = b + 511
	Ca = *(*int32)(unsafe.Add(a, _consts[26]))
	if Ca != 2 {
		goto eW
	}
	Fn4273(m, ob)
	a = m.M
	Cb = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = oa
	Cc = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if Cc == Cb {
		goto aN
	}
	Fn8563(m)
	a = m.M
aN:
	m.G0 = bN + 16
eV:
	Cd = *(*int32)(unsafe.Add(a, _consts[27]))
	if B6 == Cd {
		goto ew
	}
	eq = b + 472
	oc = 0
	Ce = m.G0
	od = 48
	n = Ce - od
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ep
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(oc)
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(oc)
	Cf = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+47)) = uint8(Cf)
	Fn11411(m, n+36, n+47)
	a = m.M
	Mq = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(eq)+24)) = Mq
	Mr = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(eq)+16)) = Mr
	Ms = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(eq)+8)) = Ms
	Mt = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(eq))) = Mt
	m.G0 = n + od
	goto aK
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b + 20
	BR = *(*int32)(unsafe.Add(a, uint32(k)))
	n2 = Fn571(m, BR)
	a = m.M
	if n2 != 0 {
		goto eE
	}
	BS = 0
	BT = *(*int32)(unsafe.Add(a, _consts[25]))
	n3 = BT + 88
	en = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = BS
	if en == 0 {
		goto eI
	}
	BU = *(*int32)(unsafe.Add(a, uint32(en)+4))
	BV = *(*int32)(unsafe.Add(a, _consts[26]))
	if BV == 2 {
		goto eX
	}
	BW = 0
	BX = m.G0
	bM = BX - 16
	m.G0 = bM
	n4 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = BW
	n5 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = n5
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = n4
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = b + 511
	BY = *(*int32)(unsafe.Add(a, _consts[26]))
	if BY != 2 {
		goto eY
	}
	Fn4273(m, n5)
	a = m.M
	BZ = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = n4
	B0 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if B0 == BZ {
		goto aO
	}
	Fn8563(m)
	a = m.M
aO:
	m.G0 = bM + 16
eX:
	B1 = *(*int32)(unsafe.Add(a, _consts[27]))
	if BU == B1 {
		goto ex
	}
	eo = b + 432
	n6 = 0
	B2 = m.G0
	n7 = 48
	l = B2 - n7
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = en
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(n6)
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(n6)
	B3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+47)) = uint8(B3)
	Fn11411(m, l+36, l+47)
	a = m.M
	Mm = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(eo)+24)) = Mm
	Mn = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(eo)+16)) = Mn
	Mo = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(eo)+8)) = Mo
	Mp = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(eo))) = Mp
	m.G0 = l + n7
	goto aL
c6:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	BF = m.G0
	T = BF - 80
	m.G0 = T
	nO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < nO {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = nO + 1
eZ:
	nP = Fn571(m, bI)
	a = m.M
	if nP != 0 {
		goto e0
	}
	ej = Fn4125(m)
	a = m.M
	if ej == 0 {
		goto e1
	}
	BG = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	BH = *(*int32)(unsafe.Add(a, _consts[26]))
	if BH == 2 {
		goto e2
	}
	Fn8564(m, T+79)
	a = m.M
e2:
	BI = *(*int32)(unsafe.Add(a, _consts[27]))
	if BG == BI {
		goto e3
	}
	Fn8565(m, T+40, ej)
	a = m.M
e4:
	ek = T + 40
	Mc = *(*int64)(unsafe.Add(a, uint32(ek)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = Mc
	Md = *(*int64)(unsafe.Add(a, uint32(ek)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = Md
	Me = *(*int64)(unsafe.Add(a, uint32(ek)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = Me
	Mf = *(*int64)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(T))) = Mf
	Fn8600(m, 19764736, 35, T, 19763416, 19764772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	nA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = nA + 1
e5:
	Bt = m.G0
	S = Bt - 80
	m.G0 = S
	nB = Fn571(m, bE)
	a = m.M
	if nB != 0 {
		goto e6
	}
	ef = Fn4125(m)
	a = m.M
	if ef == 0 {
		goto e7
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	Bv = *(*int32)(unsafe.Add(a, _consts[26]))
	if Bv == 2 {
		goto e8
	}
	Fn8564(m, S+79)
	a = m.M
e8:
	Bw = *(*int32)(unsafe.Add(a, _consts[27]))
	if Bu == Bw {
		goto e9
	}
	Fn8565(m, S+40, ef)
	a = m.M
fa:
	eg = S + 40
	LW = *(*int64)(unsafe.Add(a, uint32(eg)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = LW
	LX = *(*int64)(unsafe.Add(a, uint32(eg)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = LX
	LY = *(*int64)(unsafe.Add(a, uint32(eg)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = LY
	LZ = *(*int64)(unsafe.Add(a, uint32(eg)))
	*(*int64)(unsafe.Add(a, uint32(S))) = LZ
	Fn8600(m, 19764688, 29, S, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	hd = *(*int32)(unsafe.Add(a, uint32(k)))
	nx = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741824 <= nx {
		he = hd
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = nx + 1
	Br = *(*int32)(unsafe.Add(a, uint32(k)))
	he = Br
fb:
	Bs = *(*int32)(unsafe.Add(a, uint32(he)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Bs
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = he
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ny = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 96
	if e&1 != 0 {
		goto fc
	}
	nz = aG
fd:
	if ny != 0 {
		goto fe
	}
	ee = aG
ff:
	if 1073741823 < uint32(ee) {
		goto a
	}
	bD = ee << 2
	if 2147483645 <= uint32(bD) {
		goto a
	}
	if bD != 0 {
		goto eM
	}
	on = 0
	oo = 4
	goto aM
da:
	nw = d
	goto db
dc:
	ed = nw
	goto dd
fc:
	nz = d
	goto fd
fe:
	ee = nz
	goto ff
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nB
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	nE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 96
	if e&1 != 0 {
		goto fh
	}
	nF = aH
fi:
	if nE != 0 {
		goto fj
	}
	eh = aH
fk:
	if 1073741823 < uint32(eh) {
		goto a
	}
	bF = eh << 2
	if 2147483645 <= uint32(bF) {
		goto a
	}
	if bF != 0 {
		goto fl
	}
	nH = 0
	nI = 4
fm:
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = nJ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nI
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = nH
	if nE == nJ {
		goto fn
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aH) < uint32(bG) {
		goto eC
	}
	if aH == bG {
		goto eB
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	nK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn10403(m, b+352, ei, bH, l2, l3, b+208, b+20, nK, bG, b+152, e, d, ag)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if nL == -1 {
		goto fo
	}
	L0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L0
	L2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L2
	L4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L4
	z4 = nL
	goto am
e9:
	Fn8570(m, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	nC = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nC {
		goto aP
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nD
	if nD != 0 {
		goto aP
	}
	Fn2144(m, bE)
	a = m.M
aP:
	m.G0 = S + 80
	goto fg
e7:
	Fn8566(m, S+40)
	a = m.M
	goto fa
fh:
	nF = d
	goto fi
fj:
	eh = nF
	goto fk
fl:
	Bx = m.G0
	ck = Bx - 16
	m.G0 = ck
	if 4 <= uint32(bF) {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = 0
	By = Fn12730(m, ck+12, 4, bF)
	a = m.M
	Bz = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	if By != 0 {
		goto fq
	}
	nG = Bz
fr:
	hf = nG
fs:
	m.G0 = ck + 16
	if hf == 0 {
		goto eD
	}
	nH = eh
	nI = hf
	goto fm
fp:
	BA = Fn12722(m, bF)
	a = m.M
	hf = BA
	goto fs
fq:
	nG = 0
	goto fr
fn:
	BC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	BD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	BE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn10403(m, b+352, BC, BD, l2, l3, b+208, b+20, BE, aH, b+152, e, d, nM)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if nN == -1 {
		goto ft
	}
	L9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L9
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Ma
	Mb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Mb
	z4 = nN
	goto am
fo:
	if ag == 0 {
		goto an
	}
	BB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if BB == 0 {
		goto an
	}
	goto d
ft:
	if nM != 0 {
		goto er
	}
	goto ap
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nP
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	nS = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 96
	if e&1 != 0 {
		goto fv
	}
	nT = aI
fw:
	if nS != 0 {
		goto fx
	}
	el = aI
fy:
	if 1073741823 < uint32(el) {
		goto a
	}
	bJ = el << 2
	if 2147483645 <= uint32(bJ) {
		goto a
	}
	if bJ != 0 {
		goto fz
	}
	nV = 0
	nW = 4
fA:
	nX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = nX
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nW
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = nV
	if nS == nX {
		goto fB
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aI) < uint32(bK) {
		goto ez
	}
	if aI == bK {
		goto ey
	}
	em = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	nY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn10404(m, b+352, em, bL, l2, l3, b+208, b+20, nY, bK, b+152, e, d, ah)
	a = m.M
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if nZ == -1 {
		goto fC
	}
	Mg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Mg
	Mh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Mh
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Mi
	xm = nZ
	goto au
e3:
	Fn8570(m, ej)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	nQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < nQ {
		goto aQ
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = nR
	if nR != 0 {
		goto aQ
	}
	Fn2144(m, bI)
	a = m.M
aQ:
	m.G0 = T + 80
	goto fu
e1:
	Fn8566(m, T+40)
	a = m.M
	goto e4
fv:
	nT = d
	goto fw
fx:
	el = nT
	goto fy
fz:
	BJ = m.G0
	cl = BJ - 16
	m.G0 = cl
	if 4 <= uint32(bJ) {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = 0
	BK = Fn12730(m, cl+12, 4, bJ)
	a = m.M
	BL = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if BK != 0 {
		goto fE
	}
	nU = BL
fF:
	hg = nU
fG:
	m.G0 = cl + 16
	if hg == 0 {
		goto eA
	}
	nV = el
	nW = hg
	goto fA
fD:
	BM = Fn12722(m, bJ)
	a = m.M
	hg = BM
	goto fG
fE:
	nU = 0
	goto fF
fB:
	BO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	BP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	BQ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn10404(m, b+352, BO, BP, l2, l3, b+208, b+20, BQ, aI, b+152, e, d, n0)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if n1 == -1 {
		goto fH
	}
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Mj
	Mk = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Mk
	Ml = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Ml
	xm = n1
	goto au
fC:
	if ah == 0 {
		goto av
	}
	BN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if BN == 0 {
		goto av
	}
	goto f
fH:
	if n0 != 0 {
		goto eq
	}
	goto ax
eY:
	Fn11406(m, bM+4)
	a = m.M
	goto aO
eW:
	Fn11406(m, bN+4)
	a = m.M
	goto aN
eR:
	Cj = Fn12722(m, bC)
	a = m.M
	hh = Cj
	goto eU
eS:
	oe = 0
	goto eT
dg:
	Cl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Cm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Cn = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn10405(m, b+352, Cl, Cm, l2, l3, b+208, b+20, Cn, aF, b+176, e, d, ok)
	a = m.M
	ol = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if ol == -1 {
		goto fI
	}
	Mx = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Mx
	My = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = My
	Mz = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Mz
	uE = ol
	goto dk
dj:
	if ai == 0 {
		goto aA
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Ck == 0 {
		goto aA
	}
	goto i
fI:
	if ok == 0 {
		goto aC
	}
	Co = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Co != 0 {
		goto i
	}
	goto aC
eN:
	Cs = Fn12722(m, bD)
	a = m.M
	hi = Cs
	goto eQ
eO:
	om = 0
	goto eP
eK:
	Cu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Cv = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Cw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	Fn10406(m, b+352, Cu, Cv, l2, l3, b+208, b+20, Cw, aG, b+176, e, d, os)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if ot == -1 {
		goto fJ
	}
	MD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = MD
	ME = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ME
	MF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = MF
	rj = ot
	goto aG
eL:
	if aj == 0 {
		goto aH
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Ct == 0 {
		goto aH
	}
	goto j
fJ:
	if os == 0 {
		goto aJ
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Cx != 0 {
		goto j
	}
	goto aJ
eJ:
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(et))) = 19765396
	ou = 0
	*(*uint8)(unsafe.Add(a, uint32(bQ)+28)) = uint8(ou)
	*(*int32)(unsafe.Add(a, uint32(bQ)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = et
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(ou)
	goto aL
eH:
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(eu))) = 19765396
	ov = 0
	*(*uint8)(unsafe.Add(a, uint32(bR)+28)) = uint8(ov)
	*(*int32)(unsafe.Add(a, uint32(bR)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = eu
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(ov)
	goto aK
em:
	oA = 1
	*(*int32)(unsafe.Add(a, uint32(ey))) = cq + oA
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ex + oA
	if cq == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = cq
	if cq != 0 {
		goto O
	}
	Fn2144(m, ey)
	a = m.M
	goto O
eo:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+196))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	DE = *(*int32)(unsafe.Add(a, uint32(a1)))
	if DE == -1 {
		goto fK
	}
	pg = 0
	DF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aS = pg
	bT = eP
	bU = 4
	aT = DF
	a4 = pg
	cv = a1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aS
	eU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pC = eU + 1
	DT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if DT != -1 {
		qK = pC
		qL = eU
		qM = bT
		qN = aT
		goto fL
	}
	pD = a4 + -1
	DU = *(*int32)(unsafe.Add(a, uint32(b)+180))
	pE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(pE) < uint32(aT) {
		goto fM
	}
	eV = pE
fN:
	h6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	eW = b + 408
	h7 = pC
	h8 = eU
	ia = 0
	ib = eU
	ic = bT
	id = aT
	a5 = h7
	pF = h8
	h9 = ia
	eX = ib
	pG = ic
	eY = id
fO:
	if eY != eV {
		goto fP
	}
	qK = a5
	qL = pF
	qM = bT + eV - aT + 1
	qN = eV
fL:
	qO = qK
	qP = qL
	qQ = qM
	qR = qN
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = qQ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qO
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = qR
	M4 = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = M4
	M5 = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = M5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qP
	Fn10410(m, b+352, es, bP, l2, l3, b+208, b+20, hs+4, eA, b+280, e, d, aj)
	a = m.M
	qS = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if qS == -1 {
		goto fR
	}
	M6 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = M6
	M7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = M7
	M8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = M8
	Ex = *(*int32)(unsafe.Add(a, uint32(b)+364))
	Ey = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Ez = *(*int32)(unsafe.Add(a, uint32(b)+356))
	cG = b + 280
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	bX = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	if bX == 0 {
		goto aR
	}
	qT = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if uint32(qU) < uint32(cH) {
		goto fS
	}
	qV = cH
fT:
	cI = qU - qV
	iF = cH - cI
	if uint32(iF) < uint32(bX) {
		goto fU
	}
	iG = cI + bX
fV:
	if iG == cI {
		goto fW
	}
	iH = qT + cI<<2
	qW = iG - cI
fX:
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	qX = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < qX {
		goto aS
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = qY
	if qY != 0 {
		goto aS
	}
	Fn2144(m, iI)
	a = m.M
aS:
	qZ = qW + -1
	if qZ != 0 {
		iH = iH + 4
		qW = qZ
		goto fX
	}
fW:
	if uint32(bX) <= uint32(iF) {
		goto aR
	}
	q0 = bX - iF
	if uint32(bX) < uint32(q0) {
		goto fY
	}
	q1 = q0
fZ:
	iJ = qT
	q2 = q1
f0:
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	q3 = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < q3 {
		goto aT
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = q4
	if q4 != 0 {
		goto aT
	}
	Fn2144(m, iK)
	a = m.M
aT:
	q5 = q2 + -1
	if q5 != 0 {
		iJ = iJ + 4
		q2 = q5
		goto f0
	}
aR:
	if cH == 0 {
		goto f1
	}
	EA = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	Fn12725(m, EA)
	a = m.M
f1:
	ak = Ex
	al = qS
	am = Ey
	an = Ez
	goto g
aU:
	pe = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pe {
		ak = eL
		al = eM
		am = eN
		an = eO
		goto g
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pf
	if pf != 0 {
		ak = eL
		al = eM
		am = eN
		an = eO
		goto g
	}
	Fn2144(m, B)
	a = m.M
	ak = eL
	al = eM
	am = eN
	an = eO
	goto g
ei:
	hu = eB
	goto ej
f2:
	hP = pd
	hQ = cr
	goto aI
el:
	B = *(*int32)(unsafe.Add(a, uint32(C6+16+eD<<2)))
	oL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oL {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = oL + 1
f3:
	hA = 1
	cr = oK + hA
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = B
	C7 = *(*int32)(unsafe.Add(a, uint32(hs)))
	Fn10267(m, b+240, C7+8, b+220, l3)
	a = m.M
	eE = eD + hA
	oM = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch oM + hA {
	case 0:
		goto f4
	case 1:
		goto f5
	default:
	case 3:
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eE
	MV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = MV
	MW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = MW
	MX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = MX
	Dh = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Di = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eL = Dh
	eM = oM
	eN = Di
	eO = Dj
	goto aU
u:
	pb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pb {
		goto aV
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pc
	if pc != 0 {
		goto aV
	}
	Fn2144(m, B)
	a = m.M
aV:
	pd = aY + 1
	DD = *(*int32)(unsafe.Add(a, uint32(oH)))
	if DD == -1 {
		hw = pd
		hx = aY
		hy = cr
		hz = eE
		aY = hw
		oJ = hx
		oK = hy
		eD = hz
		goto ek
	}
	goto f2
f7:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	DC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if DC == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eE
	hM = *(*int32)(unsafe.Add(a, uint32(b)+216))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+208))
	o9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < o9 {
		cM = l0
		cN = l1
		cO = l2
		bZ = b
		cP = hM
		cQ = hN
		cR = hO
		goto n
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pa
	if pa != 0 {
		cM = l0
		cN = l1
		cO = l2
		bZ = b
		cP = hM
		cQ = hN
		cR = hO
		goto n
	}
	Fn2144(m, B)
	a = m.M
	cM = l0
	cN = l1
	cO = l2
	bZ = b
	cP = hM
	cQ = hN
	cR = hO
	goto n
f8:
	if aj == 0 {
		goto u
	}
	goto Q
f6:
	Fn9637(m, b+240)
	a = m.M
	if aj != 0 {
		goto Q
	}
	goto u
f5:
	Dk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	oS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Dl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ct) <= uint32(Dl-eH) {
		goto f9
	}
	eI = b + 20
	Dm = m.G0
	aZ = Dm - 16
	m.G0 = aZ
	hC = ct + eH
	if uint32(ct) <= uint32(hC) {
		goto ga
	}
	oT = 0
	Fn8633(m, oT, oT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f4:
	eF = b + 352
	cs = b + 208
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	hB = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	C9 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if hB != C9 {
		goto gb
	}
	Fn8791(m, cs)
	a = m.M
gb:
	oN = 1
	oO = hB + oN
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = oO
	Da = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	*(*int32)(unsafe.Add(a, uint32(Da+hB<<2))) = C8
	if es != oN {
		goto gc
	}
	if uint32(bP) < uint32(oO) {
		goto gd
	}
gc:
	*(*int32)(unsafe.Add(a, uint32(eF))) = -1
ge:
	oR = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if oR == -1 {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eE
	MS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = MS
	MT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = MT
	MU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = MU
	De = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Df = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Dg = *(*int32)(unsafe.Add(a, uint32(b)+364))
	eL = Dg
	eM = oR
	eN = Df
	eO = De
	goto aU
gd:
	eG = Fn12722(m, 5)
	a = m.M
	if eG == 0 {
		goto gf
	}
	Db = 0
	Dc = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(eG)+4)) = uint8(Dc)
	Dd = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(eG))) = Dd
	C = Fn12722(m, 72)
	a = m.M
	if C == Db {
		goto gg
	}
	oP = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < oP {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(hv))) = oP + 1
gh:
	oQ = -1
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = oQ
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = bP
	*(*int64)(unsafe.Add(a, uint32(C)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = eG
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(C))) = oQ
	*(*int32)(unsafe.Add(a, uint32(eF)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(eF)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(eF))) = 4294967296
	goto ge
gg:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gf:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if Dk != 0 {
		Fn12726(m, oS)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o8
	if aj == 0 {
		goto u
	}
	goto Q
aX:
	oX = 72
	A1 = base.I64_extend_i32_u(oJ)
	hH = oS
	oY = hG
	hI = oW + hG*oX
	oZ = ct * oX
gi:
	base.MemoryCopy(m, b+352, hH, int32(72))
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if o0 == -1 {
		goto gj
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if hJ != o0 {
		goto aY
	}
	Dv = m.G0
	a0 = Dv - 16
	m.G0 = a0
	hK = 4
	o1 = *(*int32)(unsafe.Add(a, uint32(eC)))
	Dw = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	o2 = o1 << 1
	if uint32(hK) < uint32(o2) {
		goto gk
	}
	hL = hK
gl:
	Fn8635(m, a0+hK, o1, Dw, hL, 8, 16)
	a = m.M
	Dx = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if Dx != 1 {
		goto gm
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	Dz = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn8633(m, Dy, Dz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f9:
	if ct == 0 {
		o8 = eH
		goto aW
	}
	Du = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hG = eH
	oW = Du
	goto aX
gn:
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Dt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hG = Dt
	oW = Ds
	goto aX
ga:
	hD = 4
	oU = *(*int32)(unsafe.Add(a, uint32(eI)))
	Dn = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	oV = oU << 1
	if uint32(hC) < uint32(oV) {
		goto gp
	}
	hE = hC
gq:
	if uint32(hE) < uint32(hD) {
		goto gr
	}
	hF = hE
gs:
	Fn8635(m, aZ+hD, oU, Dn, hF, 8, 72)
	a = m.M
	Do = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if Do != 1 {
		goto gt
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	Dq = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Fn8633(m, Dp, Dq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gp:
	hE = oV
	goto gq
gr:
	hF = hD
	goto gs
gt:
	Dr = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(eI))) = hF
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = Dr
	m.G0 = aZ + 16
	goto gn
gu:
	o8 = o6
	goto aW
aZ:
	eK = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = o4
	o5 = b + 280
	base.MemoryCopy(m, o5, b+352, eK)
	base.MemoryCopy(m, hI, o5, eK)
	o6 = oY + 1
	o7 = oZ + -72
	if o7 != 0 {
		hH = hH + eK
		oY = o6
		hI = hI + eK
		oZ = o7
		goto gi
	}
	goto gu
gj:
	eJ = Fn12723(m, 48)
	a = m.M
	if eJ == 0 {
		goto f7
	}
	*(*int64)(unsafe.Add(a, uint32(eJ)+8)) = A1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	o4 = 1
	goto aZ
aY:
	DB = *(*int32)(unsafe.Add(a, uint32(b)+412))
	o3 = DB + hJ<<4
	*(*int64)(unsafe.Add(a, uint32(o3)+8)) = A1
	*(*int32)(unsafe.Add(a, uint32(o3))) = 2
	o4 = hJ + 1
	goto aZ
gk:
	hL = o2
	goto gl
gm:
	DA = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(eC))) = hL
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = DA
	m.G0 = a0 + 16
	goto aY
a0:
	qv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qv {
		goto a1
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qw
	if qw != 0 {
		goto a1
	}
	Fn2144(m, V)
	a = m.M
a1:
	cD = b + 220
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	bW = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if bW == 0 {
		goto a2
	}
	qx = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if uint32(qy) < uint32(cE) {
		goto gv
	}
	qz = cE
gw:
	cF = qy - qz
	iz = cE - cF
	if uint32(iz) < uint32(bW) {
		goto gx
	}
	iA = cF + bW
gy:
	if iA == cF {
		goto gz
	}
	iB = qx + cF<<2
	qA = iA - cF
gA:
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	qB = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < qB {
		goto a3
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = qC
	if qC != 0 {
		goto a3
	}
	Fn2144(m, iC)
	a = m.M
a3:
	qD = qA + -1
	if qD != 0 {
		iB = iB + 4
		qA = qD
		goto gA
	}
gz:
	if uint32(bW) <= uint32(iz) {
		goto a2
	}
	qE = bW - iz
	if uint32(bW) < uint32(qE) {
		goto gB
	}
	qF = qE
gC:
	iD = qx
	qG = qF
gD:
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	qH = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < qH {
		goto a4
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = qI
	if qI != 0 {
		goto a4
	}
	Fn2144(m, iE)
	a = m.M
a4:
	qJ = qG + -1
	if qJ != 0 {
		iD = iD + 4
		qG = qJ
		goto gD
	}
a2:
	if cE == 0 {
		goto gE
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	Fn12725(m, Ew)
	a = m.M
gE:
	ak = qr
	al = qs
	am = qt
	an = qu
	goto g
gF:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	cu = eP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cu
	aR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if !(uint32(aR) < uint32(eQ)) {
		ph = 0
		aS = ph
		bT = cu
		bU = 4
		aT = aR
		a4 = ph
		cv = a1
		goto P
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hR = *(*int32)(unsafe.Add(a, uint32(pi+aR<<2+16)))
	pj = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < pj {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = pj + 1
gG:
	pk = 1
	eR = aR + pk
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eR
	bS = Fn12723(m, 16)
	a = m.M
	if bS == 0 {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = hR
	pl = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = pl
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bS
	pm = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = pm
	if eA == pl {
		aS = pm
		bT = cu
		bU = bS
		aT = eR
		a4 = pk
		cv = a1
		goto P
	}
	DG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if DG == -1 {
		goto gH
	}
	py = 4
	h4 = cu
	pz = bS
	h5 = eR
	pA = 1
	pB = a1
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h4
	aS = py
	bT = h4
	bU = pz
	aT = h5
	a4 = pA
	cv = pB
	goto P
gH:
	hS = 1
	pn = eR
	eS = 20
	a2 = 0
	po = bS
	hT = hS
gJ:
	if aR-eQ+hS+a2 != 0 {
		goto gK
	}
	h1 = eQ + eP - aR + hS
	h2 = eQ
	h3 = hT
a5:
	DQ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	DR = *(*int32)(unsafe.Add(a, uint32(b)+356))
	DS = *(*int32)(unsafe.Add(a, uint32(b)+352))
	py = DS
	h4 = h1
	pz = DR
	h5 = h2
	pA = h3
	pB = DQ
	goto gI
gL:
	px = a2 + 2
	h1 = cu + hV
	h2 = px + aR
	h3 = px
	goto a5
gM:
	h1 = aG + eP + oE
	h2 = pv
	h3 = pw
	goto a5
gK:
	hU = *(*int32)(unsafe.Add(a, uint32(pi+aR<<2+eS)))
	pp = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < pp {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = pp + 1
gN:
	hV = a2 + 1
	DH = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if hV != DH {
		h0 = po
		goto a6
	}
	eT = b + 352
	pq = 4
	DI = m.G0
	a3 = DI - 16
	m.G0 = a3
	hW = a2 + 2
	if 1 <= uint32(hW) {
		goto gO
	}
	pr = 0
	Fn8633(m, pr, pr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	pu = 1
	pv = pn + pu
	*(*int32)(unsafe.Add(a, uint32(h0+eS+-16))) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = a2 + 2
	pw = hT + pu
	if eA+-2 == a2 {
		goto gM
	}
	DP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if DP != -1 {
		goto gL
	}
	pn = pv
	eS = eS + 4
	a2 = hV
	po = h0
	hT = pw
	goto gJ
gP:
	DO = *(*int32)(unsafe.Add(a, uint32(b)+356))
	h0 = DO
	goto a6
gO:
	hX = 4
	ps = *(*int32)(unsafe.Add(a, uint32(eT)))
	DJ = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	pt = ps << 1
	if uint32(hW) < uint32(pt) {
		goto gQ
	}
	hY = hW
gR:
	if uint32(hY) < uint32(hX) {
		goto gS
	}
	hZ = hY
gT:
	Fn8635(m, a3+hX, ps, DJ, hZ, pq, pq)
	a = m.M
	DK = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if DK != 1 {
		goto gU
	}
	DL = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	DM = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Fn8633(m, DL, DM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gQ:
	hY = pt
	goto gR
gS:
	hZ = hX
	goto gT
gU:
	DN = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(eT))) = hZ
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = DN
	m.G0 = a3 + 16
	goto gP
fM:
	eV = aT
	goto fN
fP:
	ie = *(*int32)(unsafe.Add(a, uint32(DU+16+eY<<2)))
	pH = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < pH {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = pH + 1
gV:
	if a4 == 0 {
		goto gW
	}
	ig = 1
	cw = pG + ig
	cx = eY + ig
	V = *(*int32)(unsafe.Add(a, uint32(bU+h9<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = V
	pI = h9 + ig
	if uint32(pI) < uint32(aS) {
		goto gX
	}
	pJ = aS
gY:
	ih = pI - pJ
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = pD
	pK = ih + pD
	if uint32(pK) < uint32(aS) {
		goto gZ
	}
	pL = aS
g0:
	*(*int32)(unsafe.Add(a, uint32(bU+(pK-pL)<<2))) = ie
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a4
	DV = *(*int32)(unsafe.Add(a, uint32(hs)))
	Fn10267(m, b+240, DV+8, b+236, l3)
	a = m.M
	pM = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch pM + 1 {
	case 0:
		goto g1
	case 1:
		goto g2
	default:
	case 3:
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cx
	M1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = M1
	M2 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = M2
	M3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = M3
	D5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	D6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	qr = D5
	qs = pM
	qt = D6
	qu = D7
	goto a0
v:
	qo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qo {
		goto a7
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qp
	if qp != 0 {
		goto a7
	}
	Fn2144(m, V)
	a = m.M
a7:
	qq = a5 + 1
	Ev = *(*int32)(unsafe.Add(a, uint32(cv)))
	if Ev != -1 {
		qO = qq
		qP = eX
		qQ = cw
		qR = cx
		goto fQ
	}
	h7 = qq
	h8 = eX
	ia = ih
	ib = a5
	ic = cw
	id = cx
	a5 = h7
	pF = h8
	h9 = ia
	eX = ib
	pG = ic
	eY = id
	goto fO
g4:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Eq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Eq == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cx
	Er = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Es = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Et = *(*int32)(unsafe.Add(a, uint32(b)+208))
	p9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < p9 {
		goto a8
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qa
	if qa != 0 {
		goto a8
	}
	Fn2144(m, V)
	a = m.M
a8:
	cA = b + 220
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	bV = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	if bV == 0 {
		goto a9
	}
	qb = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	qc = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if uint32(qc) < uint32(cB) {
		goto g5
	}
	qd = cB
g6:
	cC = qc - qd
	it = cB - cC
	if uint32(it) < uint32(bV) {
		goto g7
	}
	iu = cC + bV
g8:
	if iu == cC {
		goto g9
	}
	iv = qb + cC<<2
	qe = iu - cC
ha:
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	qf = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < qf {
		goto ba
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = qg
	if qg != 0 {
		goto ba
	}
	Fn2144(m, iw)
	a = m.M
ba:
	qh = qe + -1
	if qh != 0 {
		iv = iv + 4
		qe = qh
		goto ha
	}
g9:
	if uint32(bV) <= uint32(it) {
		goto a9
	}
	qi = bV - it
	if uint32(bV) < uint32(qi) {
		goto hb
	}
	qj = qi
hc:
	ix = qb
	qk = qj
hd:
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	ql = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < ql {
		goto bb
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = qm
	if qm != 0 {
		goto bb
	}
	Fn2144(m, iy)
	a = m.M
bb:
	qn = qk + -1
	if qn != 0 {
		ix = ix + 4
		qk = qn
		goto hd
	}
a9:
	if cB == 0 {
		goto he
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	Fn12725(m, Eu)
	a = m.M
he:
	cM = l0
	cN = l1
	cO = l2
	bZ = b
	cP = Er
	cQ = Es
	cR = Et
	goto n
hf:
	if aj == 0 {
		goto v
	}
	goto R
g3:
	Fn9637(m, b+240)
	a = m.M
	if aj != 0 {
		goto R
	}
	goto v
g2:
	D8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	pS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(cz) <= uint32(D9-e1) {
		goto hg
	}
	e2 = b + 20
	Ea = m.G0
	a6 = Ea - 16
	m.G0 = a6
	ij = cz + e1
	if uint32(cz) <= uint32(ij) {
		goto hh
	}
	pT = 0
	Fn8633(m, pT, pT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g1:
	eZ = b + 352
	cy = b + 208
	DW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ii = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	DX = *(*int32)(unsafe.Add(a, uint32(cy)))
	if ii != DX {
		goto hi
	}
	Fn8791(m, cy)
	a = m.M
hi:
	pN = 1
	pO = ii + pN
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = pO
	DY = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	*(*int32)(unsafe.Add(a, uint32(DY+ii<<2))) = DW
	if es != pN {
		goto hj
	}
	if uint32(bP) < uint32(pO) {
		goto hk
	}
hj:
	*(*int32)(unsafe.Add(a, uint32(eZ))) = -1
hl:
	pR = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if pR == -1 {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cx
	MY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = MY
	MZ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = MZ
	M0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = M0
	D2 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	D3 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	D4 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	qr = D4
	qs = pR
	qt = D3
	qu = D2
	goto a0
gW:
	Fn8672(m, 19631636, 43, 19577992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gX:
	pJ = 0
	goto gY
gZ:
	pL = 0
	goto g0
hk:
	e0 = Fn12722(m, 5)
	a = m.M
	if e0 == 0 {
		goto hm
	}
	DZ = 0
	D0 = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(e0)+4)) = uint8(D0)
	D1 = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(e0))) = D1
	D = Fn12722(m, 72)
	a = m.M
	if D == DZ {
		goto hn
	}
	pP = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < pP {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = pP + 1
ho:
	pQ = -1
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = pQ
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = bP
	*(*int64)(unsafe.Add(a, uint32(D)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = e0
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h6
	*(*int32)(unsafe.Add(a, uint32(D))) = pQ
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(eZ)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(eZ))) = 4294967296
	goto hl
hn:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	if D8 != 0 {
		Fn12726(m, pS)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p8
	if aj == 0 {
		goto v
	}
	goto R
bd:
	pX = 72
	A2 = base.I64_extend_i32_u(eX)
	io = pS
	pY = in
	ip = pW + in*pX
	pZ = cz * pX
hp:
	base.MemoryCopy(m, b+352, io, int32(72))
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if p0 == -1 {
		goto hq
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if iq != p0 {
		goto be
	}
	Ej = m.G0
	a7 = Ej - 16
	m.G0 = a7
	ir = 4
	p1 = *(*int32)(unsafe.Add(a, uint32(eW)))
	Ek = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	p2 = p1 << 1
	if uint32(ir) < uint32(p2) {
		goto hr
	}
	is = ir
hs:
	Fn8635(m, a7+ir, p1, Ek, is, 8, 16)
	a = m.M
	El = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if El != 1 {
		goto ht
	}
	Em = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	En = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Fn8633(m, Em, En)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hg:
	if cz == 0 {
		p8 = e1
		goto bc
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(b)+24))
	in = e1
	pW = Ei
	goto bd
hu:
	Eg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Eh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	in = Eh
	pW = Eg
	goto bd
hh:
	ik = 4
	pU = *(*int32)(unsafe.Add(a, uint32(e2)))
	Eb = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	pV = pU << 1
	if uint32(ij) < uint32(pV) {
		goto hv
	}
	il = ij
hw:
	if uint32(il) < uint32(ik) {
		goto hx
	}
	im = il
hy:
	Fn8635(m, a6+ik, pU, Eb, im, 8, 72)
	a = m.M
	Ec = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if Ec != 1 {
		goto hz
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	Ee = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn8633(m, Ed, Ee)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hv:
	il = pV
	goto hw
hx:
	im = ik
	goto hy
hz:
	Ef = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(e2))) = im
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = Ef
	m.G0 = a6 + 16
	goto hu
hA:
	p8 = p6
	goto bc
bf:
	e4 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = p4
	p5 = b + 280
	base.MemoryCopy(m, p5, b+352, e4)
	base.MemoryCopy(m, ip, p5, e4)
	p6 = pY + 1
	p7 = pZ + -72
	if p7 != 0 {
		io = io + e4
		pY = p6
		ip = ip + e4
		pZ = p7
		goto hp
	}
	goto hA
hq:
	e3 = Fn12723(m, 48)
	a = m.M
	if e3 == 0 {
		goto g4
	}
	*(*int64)(unsafe.Add(a, uint32(e3)+8)) = A2
	*(*int32)(unsafe.Add(a, uint32(e3))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	p4 = 1
	goto bf
be:
	Ep = *(*int32)(unsafe.Add(a, uint32(b)+412))
	p3 = Ep + iq<<4
	*(*int64)(unsafe.Add(a, uint32(p3)+8)) = A2
	*(*int32)(unsafe.Add(a, uint32(p3))) = 2
	p4 = iq + 1
	goto bf
hr:
	is = p2
	goto hs
ht:
	Eo = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(eW))) = is
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = Eo
	m.G0 = a7 + 16
	goto be
g5:
	qd = 0
	goto g6
g7:
	iu = cB
	goto g8
hb:
	qj = 0
	goto hc
gv:
	qz = 0
	goto gw
gx:
	iA = cE
	goto gy
gB:
	qF = 0
	goto gC
fR:
	cJ = b + 280
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bY = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	if bY == 0 {
		goto bg
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	q7 = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if uint32(q7) < uint32(cK) {
		goto hB
	}
	q8 = cK
hC:
	cL = q7 - q8
	iL = cK - cL
	if uint32(iL) < uint32(bY) {
		goto hD
	}
	iM = cL + bY
hE:
	if iM == cL {
		goto hF
	}
	iN = q6 + cL<<2
	q9 = iM - cL
hG:
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	ra = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < ra {
		goto bh
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = rb
	if rb != 0 {
		goto bh
	}
	Fn2144(m, iO)
	a = m.M
bh:
	rc = q9 + -1
	if rc != 0 {
		iN = iN + 4
		q9 = rc
		goto hG
	}
hF:
	if uint32(bY) <= uint32(iL) {
		goto bg
	}
	rd = bY - iL
	if uint32(bY) < uint32(rd) {
		goto hH
	}
	re = rd
hI:
	iP = q6
	rf = re
hJ:
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	rg = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < rg {
		goto bi
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = rh
	if rh != 0 {
		goto bi
	}
	Fn2144(m, iQ)
	a = m.M
bi:
	ri = rf + -1
	if ri != 0 {
		iP = iP + 4
		rf = ri
		goto hJ
	}
bg:
	if cK == 0 {
		goto hK
	}
	EB = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	Fn12725(m, EB)
	a = m.M
hK:
	goto j
fS:
	qV = 0
	goto fT
fU:
	iG = cH
	goto fV
fY:
	q1 = 0
	goto fZ
hB:
	q8 = 0
	goto hC
hD:
	iM = cK
	goto hE
hH:
	re = 0
	goto hI
eg:
	rn = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < rn {
		goto N
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = ro
	if ro != 0 {
		goto N
	}
	Fn2144(m, e5)
	a = m.M
	goto N
d9:
	e9 = iS
	fa = iT
	fb = iU
	W = g
	fc = iV
	fd = -1
	fe = iW
	ff = iX
	goto s
ec:
	ry = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < ry {
		goto M
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = rz
	if rz != 0 {
		goto M
	}
	Fn2144(m, e8)
	a = m.M
	goto M
d3:
	rE = rB
	goto d4
d5:
	rF = 1
	*(*int32)(unsafe.Add(a, uint32(fh))) = cS + rF
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fg + rF
	if cS == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = cS
	if cS != 0 {
		goto L
	}
	Fn2144(m, fh)
	a = m.M
	goto L
d7:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+176))
	FA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if FA == -1 {
		goto hL
	}
	sr = 0
	FB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bd = sr
	aW = sr
	cY = fv
	cZ = FB
	b2 = 4
	c0 = bb
S:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aW
	fA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	sT = fA + 1
	FR = *(*int32)(unsafe.Add(a, uint32(c0)))
	if FR != -1 {
		t5 = sT
		t6 = fA
		t7 = cY
		t8 = cZ
		goto hM
	}
	sU = bd + -1
	jz = *(*int32)(unsafe.Add(a, uint32(l2)))
	sV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	sW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fB = b + 408
	jA = sT
	jB = fA
	jD = 0
	jE = fA
	jF = cY
	jG = cZ
	be = jA
	sX = jB
	jC = jD
	fC = jE
	sY = jF
	c1 = jG
hN:
	b3 = sY + 1
	sZ = *(*int32)(unsafe.Add(a, uint32(sV)+8))
	if uint32(sW) < uint32(sZ) {
		goto hO
	}
	s0 = sZ
hP:
	if uint32(c1) < uint32(s0) {
		goto hQ
	}
	t5 = be
	t6 = sX
	t7 = b3
	t8 = c1
hM:
	t9 = t5
	ua = t6
	ub = t7
	uc = t8
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ub
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = t9
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = uc
	Nu = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Nu
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Nv
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ua
	Fn10410(m, b+352, er, bO, l2, l3, b+208, b+20, i1+4, fj, b+280, e, d, ai)
	a = m.M
	ud = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if ud == -1 {
		goto hS
	}
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Nw
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Nx
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Ny
	Gv = *(*int32)(unsafe.Add(a, uint32(b)+364))
	Gw = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Gx = *(*int32)(unsafe.Add(a, uint32(b)+356))
	db = b + 280
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	b6 = *(*int32)(unsafe.Add(a, uint32(db)+12))
	if b6 == 0 {
		goto bj
	}
	ue = *(*int32)(unsafe.Add(a, uint32(db)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if uint32(uf) < uint32(dc) {
		goto hT
	}
	ug = dc
hU:
	dd = uf - ug
	j6 = dc - dd
	if uint32(j6) < uint32(b6) {
		goto hV
	}
	j7 = dd + b6
hW:
	if j7 == dd {
		goto hX
	}
	j8 = ue + dd<<2
	uh = j7 - dd
hY:
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ui = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < ui {
		goto bk
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = uj
	if uj != 0 {
		goto bk
	}
	Fn2144(m, j9)
	a = m.M
bk:
	uk = uh + -1
	if uk != 0 {
		j8 = j8 + 4
		uh = uk
		goto hY
	}
hX:
	if uint32(b6) <= uint32(j6) {
		goto bj
	}
	ul = b6 - j6
	if uint32(b6) < uint32(ul) {
		goto hZ
	}
	um = ul
h0:
	ka = ue
	un = um
h1:
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	uo = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < uo {
		goto bl
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = up
	if up != 0 {
		goto bl
	}
	Fn2144(m, kb)
	a = m.M
bl:
	uq = un + -1
	if uq != 0 {
		ka = ka + 4
		un = uq
		goto h1
	}
bj:
	if dc == 0 {
		goto h2
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(db)+4))
	Fn12725(m, Gy)
	a = m.M
h2:
	ao = Gv
	ap = ud
	aq = Gw
	ar = Gx
	goto h
bm:
	sp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < sp {
		ao = fr
		ap = fs
		aq = ft
		ar = fu
		goto h
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = sq
	if sq != 0 {
		ao = fr
		ap = fs
		aq = ft
		ar = fu
		goto h
	}
	Fn2144(m, F)
	a = m.M
	ao = fr
	ap = fs
	aq = ft
	ar = fu
	goto h
h3:
	jl = so
	jm = b0
	jn = cU
	goto aB
d2:
	E2 = *(*int32)(unsafe.Add(a, uint32(rP)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E2+cT<<2)))
	rV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < rV {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = rV + 1
h4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = F
	E3 = *(*int32)(unsafe.Add(a, uint32(i1)))
	Fn10267(m, b+240, E3+8, b+220, l3)
	a = m.M
	rW = 1
	cU = cT + rW
	rX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch rX + rW {
	case 0:
		goto h5
	case 1:
		goto h6
	default:
	case 3:
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cU
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Nl
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Nm
	Nn = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Nn
	Fd = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fe = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Ff = *(*int32)(unsafe.Add(a, uint32(b)+244))
	fr = Fd
	fs = rX
	ft = Fe
	fu = Ff
	goto bm
d0:
	rU = rQ
	goto d1
w:
	sm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < sm {
		goto bn
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = sn
	if sn != 0 {
		goto bn
	}
	Fn2144(m, F)
	a = m.M
bn:
	so = a8 + 1
	Fz = *(*int32)(unsafe.Add(a, uint32(rO)))
	if Fz == -1 {
		i3 = so
		i4 = a8
		i5 = b0
		i6 = cU
		a8 = i3
		rR = i4
		rS = i5
		cT = i6
		goto dZ
	}
	goto h3
h8:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Fy == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cU
	ji = *(*int32)(unsafe.Add(a, uint32(b)+216))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+208))
	sk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < sk {
		dh = l0
		di = l1
		dj = l2
		b8 = b
		dk = ji
		dl = jj
		dm = jk
		goto m
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = sl
	if sl != 0 {
		dh = l0
		di = l1
		dj = l2
		b8 = b
		dk = ji
		dl = jj
		dm = jk
		goto m
	}
	Fn2144(m, F)
	a = m.M
	dh = l0
	di = l1
	dj = l2
	b8 = b
	dk = ji
	dl = jj
	dm = jk
	goto m
h9:
	if ai == 0 {
		goto w
	}
	goto T
h7:
	Fn9637(m, b+240)
	a = m.M
	if ai != 0 {
		goto T
	}
	goto w
h6:
	Fg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(cW) <= uint32(Fh-fn) {
		goto ia
	}
	fo = b + 20
	Fi = m.G0
	a9 = Fi - 16
	m.G0 = a9
	i8 = cW + fn
	if uint32(cW) <= uint32(i8) {
		goto ib
	}
	r4 = 0
	Fn8633(m, r4, r4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h5:
	fl = b + 352
	cV = b + 208
	E4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	i7 = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	E5 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if i7 != E5 {
		goto ic
	}
	Fn8791(m, cV)
	a = m.M
ic:
	rY = 1
	rZ = i7 + rY
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = rZ
	E6 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	*(*int32)(unsafe.Add(a, uint32(E6+i7<<2))) = E4
	if er != rY {
		goto id
	}
	if uint32(bO) < uint32(rZ) {
		goto ie
	}
id:
	*(*int32)(unsafe.Add(a, uint32(fl))) = -1
ig:
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if r2 == -1 {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cU
	Ni = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Ni
	Nj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Nj
	Nk = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Nk
	Fa = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fb = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Fc = *(*int32)(unsafe.Add(a, uint32(b)+364))
	fr = Fc
	fs = r2
	ft = Fb
	fu = Fa
	goto bm
ie:
	fm = Fn12722(m, 5)
	a = m.M
	if fm == 0 {
		goto ih
	}
	E7 = 0
	E8 = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(fm)+4)) = uint8(E8)
	E9 = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(fm))) = E9
	G = Fn12722(m, 72)
	a = m.M
	if G == E7 {
		goto ii
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < r0 {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = r0 + 1
ij:
	r1 = -1
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = r1
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = bO
	*(*int64)(unsafe.Add(a, uint32(G)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = fm
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i2
	*(*int32)(unsafe.Add(a, uint32(G))) = r1
	*(*int32)(unsafe.Add(a, uint32(fl)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(fl)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(fl))) = 4294967296
	goto ig
ii:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ih:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if Fg != 0 {
		Fn12726(m, r3)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = sj
	if ai == 0 {
		goto w
	}
	goto T
bp:
	r8 = 72
	A3 = base.I64_extend_i32_u(rR)
	jd = r3
	r9 = jc
	je = r7 + jc*r8
	sa = cW * r8
ik:
	base.MemoryCopy(m, b+352, jd, int32(72))
	sb = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if sb == -1 {
		goto il
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if jf != sb {
		goto bq
	}
	Fr = m.G0
	ba = Fr - 16
	m.G0 = ba
	jg = 4
	sc = *(*int32)(unsafe.Add(a, uint32(fk)))
	Fs = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	sd = sc << 1
	if uint32(jg) < uint32(sd) {
		goto im
	}
	jh = jg
in:
	Fn8635(m, ba+jg, sc, Fs, jh, 8, 16)
	a = m.M
	Ft = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if Ft != 1 {
		goto io
	}
	Fu = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	Fv = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn8633(m, Fu, Fv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ia:
	if cW == 0 {
		sj = fn
		goto bo
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jc = fn
	r7 = Fq
	goto bp
ip:
	Fo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jc = Fp
	r7 = Fo
	goto bp
ib:
	i9 = 4
	r5 = *(*int32)(unsafe.Add(a, uint32(fo)))
	Fj = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	r6 = r5 << 1
	if uint32(i8) < uint32(r6) {
		goto iq
	}
	ja = i8
ir:
	if uint32(ja) < uint32(i9) {
		goto is
	}
	jb = ja
it:
	Fn8635(m, a9+i9, r5, Fj, jb, 8, 72)
	a = m.M
	Fk = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if Fk != 1 {
		goto iu
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	Fm = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Fn8633(m, Fl, Fm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iq:
	ja = r6
	goto ir
is:
	jb = i9
	goto it
iu:
	Fn = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(fo))) = jb
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = Fn
	m.G0 = a9 + 16
	goto ip
iv:
	sj = sh
	goto bo
br:
	fq = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = sf
	sg = b + 280
	base.MemoryCopy(m, sg, b+352, fq)
	base.MemoryCopy(m, je, sg, fq)
	sh = r9 + 1
	si = sa + -72
	if si != 0 {
		jd = jd + fq
		r9 = sh
		je = je + fq
		sa = si
		goto ik
	}
	goto iv
il:
	fp = Fn12723(m, 48)
	a = m.M
	if fp == 0 {
		goto h8
	}
	*(*int64)(unsafe.Add(a, uint32(fp)+8)) = A3
	*(*int32)(unsafe.Add(a, uint32(fp))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	sf = 1
	goto br
bq:
	Fx = *(*int32)(unsafe.Add(a, uint32(b)+412))
	se = Fx + jf<<4
	*(*int64)(unsafe.Add(a, uint32(se)+8)) = A3
	*(*int32)(unsafe.Add(a, uint32(se))) = 2
	sf = jf + 1
	goto br
im:
	jh = sd
	goto in
io:
	Fw = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(fk))) = jh
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = Fw
	m.G0 = ba + 16
	goto bq
bs:
	tQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < tQ {
		goto bt
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = tR
	if tR != 0 {
		goto bt
	}
	Fn2144(m, X)
	a = m.M
bt:
	c8 = b + 220
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if b5 == 0 {
		goto bu
	}
	tS = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	tT = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if uint32(tT) < uint32(c9) {
		goto iw
	}
	tU = c9
ix:
	da = tT - tU
	j0 = c9 - da
	if uint32(j0) < uint32(b5) {
		goto iy
	}
	j1 = da + b5
iz:
	if j1 == da {
		goto iA
	}
	j2 = tS + da<<2
	tV = j1 - da
iB:
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	tW = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < tW {
		goto bv
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = tX
	if tX != 0 {
		goto bv
	}
	Fn2144(m, j3)
	a = m.M
bv:
	tY = tV + -1
	if tY != 0 {
		j2 = j2 + 4
		tV = tY
		goto iB
	}
iA:
	if uint32(b5) <= uint32(j0) {
		goto bu
	}
	tZ = b5 - j0
	if uint32(b5) < uint32(tZ) {
		goto iC
	}
	t0 = tZ
iD:
	j4 = tS
	t1 = t0
iE:
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	t2 = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < t2 {
		goto bw
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = t3
	if t3 != 0 {
		goto bw
	}
	Fn2144(m, j5)
	a = m.M
bw:
	t4 = t1 + -1
	if t4 != 0 {
		j4 = j4 + 4
		t1 = t4
		goto iE
	}
bu:
	if c9 == 0 {
		goto iF
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	Fn12725(m, Gu)
	a = m.M
iF:
	ao = tM
	ap = tN
	aq = tO
	ar = tP
	goto h
iG:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hL:
	cX = fv + 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	aU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ss = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	if uint32(fw) < uint32(ss) {
		goto iH
	}
	st = ss
iI:
	if !(uint32(aU) < uint32(st)) {
		su = 0
		bd = su
		aW = su
		cY = cX
		cZ = aU
		b2 = 4
		c0 = bb
		goto S
	}
	FC = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(FC+aU<<2)))
	sv = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < sv {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = sv + 1
iJ:
	sw = 1
	jp = aU + sw
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jp
	b1 = Fn12723(m, 16)
	a = m.M
	if b1 == 0 {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = jo
	sx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = sx
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = b1
	sy = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = sy
	if fj != sx {
		goto iK
	}
	bd = sw
	aW = sy
	cY = cX
	cZ = jp
	b2 = b1
	c0 = bb
	goto S
iH:
	st = fw
	goto iI
iK:
	FD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if FD == -1 {
		goto iL
	}
	sP = 1
	sQ = 4
	jx = cX
	jy = jp
	sR = b1
	sS = bb
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jy
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jx
	bd = sP
	aW = sQ
	cY = jx
	cZ = jy
	b2 = sR
	c0 = sS
	goto S
iL:
	fy = 4
	aV = 0
	sz = cX
	sA = b1
iN:
	jq = aV + 1
	sB = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	if uint32(fw) < uint32(sB) {
		goto iO
	}
	sC = sB
iP:
	if uint32(sC) <= uint32(jq+aU) {
		goto iQ
	}
	FE = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(FE+aU<<2+fy)))
	sD = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < sD {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = sD + 1
iR:
	FF = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if jq != FF {
		jw = sA
		goto bx
	}
	fz = b + 352
	sE = 4
	FG = m.G0
	bc = FG - 16
	m.G0 = bc
	js = aV + 2
	if 1 <= uint32(js) {
		goto iS
	}
	sF = 0
	Fn8633(m, sF, sF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	FO = *(*int32)(unsafe.Add(a, uint32(b)+176))
	FP = *(*int32)(unsafe.Add(a, uint32(b)+356))
	FQ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	sP = sM
	sQ = FQ
	jx = sN
	jy = sO
	sR = FP
	sS = FO
	goto iM
iQ:
	sL = aV + 1
	sM = sL
	sN = fv + aV + 2
	sO = sL + aU
	goto by
bz:
	sK = aV + 2
	sM = sK
	sN = sJ
	sO = sK + aU
	goto by
iT:
	sJ = aF + fv + rJ
	goto bz
iO:
	sC = fw
	goto iP
bx:
	*(*int32)(unsafe.Add(a, uint32(jw+fy))) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aV + 2
	if fj+-2 == aV {
		goto iT
	}
	sI = sz + 1
	FN = *(*int32)(unsafe.Add(a, uint32(bb)))
	if FN != -1 {
		sJ = sI
		goto bz
	}
	fy = fy + 4
	aV = jq
	sz = sI
	sA = jw
	goto iN
iU:
	FM = *(*int32)(unsafe.Add(a, uint32(b)+356))
	jw = FM
	goto bx
iS:
	jt = 4
	sG = *(*int32)(unsafe.Add(a, uint32(fz)))
	FH = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	sH = sG << 1
	if uint32(js) < uint32(sH) {
		goto iV
	}
	ju = js
iW:
	if uint32(ju) < uint32(jt) {
		goto iX
	}
	jv = ju
iY:
	Fn8635(m, bc+jt, sG, FH, jv, sE, sE)
	a = m.M
	FI = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if FI != 1 {
		goto iZ
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	FK = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Fn8633(m, FJ, FK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iV:
	ju = sH
	goto iW
iX:
	jv = jt
	goto iY
iZ:
	FL = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(fz))) = jv
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = FL
	m.G0 = bc + 16
	goto iU
hQ:
	FS = *(*int32)(unsafe.Add(a, uint32(sV)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(FS+c1<<2)))
	s1 = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < s1 {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(jH))) = s1 + 1
i0:
	if bd == 0 {
		goto i1
	}
	s2 = 1
	c2 = c1 + s2
	X = *(*int32)(unsafe.Add(a, uint32(b2+jC<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = X
	s3 = jC + s2
	if uint32(s3) < uint32(aW) {
		goto i2
	}
	s4 = aW
i3:
	jI = s3 - s4
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jI
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = sU
	s5 = jI + sU
	if uint32(s5) < uint32(aW) {
		goto i4
	}
	s6 = aW
i5:
	*(*int32)(unsafe.Add(a, uint32(b2+(s5-s6)<<2))) = jH
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bd
	FT = *(*int32)(unsafe.Add(a, uint32(i1)))
	Fn10267(m, b+240, FT+8, b+236, l3)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch s7 + 1 {
	case 0:
		goto i6
	case 1:
		goto i7
	default:
	case 3:
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c2
	Nr = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Nr
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Ns
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Nt
	F3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	F5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	tM = F3
	tN = s7
	tO = F4
	tP = F5
	goto bs
hO:
	s0 = sW
	goto hP
x:
	tJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < tJ {
		goto bA
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = tK
	if tK != 0 {
		goto bA
	}
	Fn2144(m, X)
	a = m.M
bA:
	tL = be + 1
	Gt = *(*int32)(unsafe.Add(a, uint32(c0)))
	if Gt != -1 {
		t9 = tL
		ua = fC
		ub = b3
		uc = c2
		goto hR
	}
	jA = tL
	jB = fC
	jD = jI
	jE = be
	jF = b3
	jG = c2
	be = jA
	sX = jB
	jC = jD
	fC = jE
	sY = jF
	c1 = jG
	goto hN
i9:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Go = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Go == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c2
	Gp = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Gq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Gr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	tu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < tu {
		goto bB
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = tv
	if tv != 0 {
		goto bB
	}
	Fn2144(m, X)
	a = m.M
bB:
	c5 = b + 220
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	if b4 == 0 {
		goto bC
	}
	tw = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if uint32(tx) < uint32(c6) {
		goto ja
	}
	ty = c6
jb:
	c7 = tx - ty
	jU = c6 - c7
	if uint32(jU) < uint32(b4) {
		goto jc
	}
	jV = c7 + b4
jd:
	if jV == c7 {
		goto je
	}
	jW = tw + c7<<2
	tz = jV - c7
jf:
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	tA = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < tA {
		goto bD
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = tB
	if tB != 0 {
		goto bD
	}
	Fn2144(m, jX)
	a = m.M
bD:
	tC = tz + -1
	if tC != 0 {
		jW = jW + 4
		tz = tC
		goto jf
	}
je:
	if uint32(b4) <= uint32(jU) {
		goto bC
	}
	tD = b4 - jU
	if uint32(b4) < uint32(tD) {
		goto jg
	}
	tE = tD
jh:
	jY = tw
	tF = tE
ji:
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	tG = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < tG {
		goto bE
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = tH
	if tH != 0 {
		goto bE
	}
	Fn2144(m, jZ)
	a = m.M
bE:
	tI = tF + -1
	if tI != 0 {
		jY = jY + 4
		tF = tI
		goto ji
	}
bC:
	if c6 == 0 {
		goto jj
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	Fn12725(m, Gs)
	a = m.M
jj:
	dh = l0
	di = l1
	dj = l2
	b8 = b
	dk = Gp
	dl = Gq
	dm = Gr
	goto m
jk:
	if ai == 0 {
		goto x
	}
	goto U
i8:
	Fn9637(m, b+240)
	a = m.M
	if ai != 0 {
		goto U
	}
	goto x
i7:
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	td = *(*int32)(unsafe.Add(a, uint32(b)+248))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	F7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c4) <= uint32(F7-fF) {
		goto jl
	}
	fG = b + 20
	F8 = m.G0
	bf = F8 - 16
	m.G0 = bf
	jK = c4 + fF
	if uint32(c4) <= uint32(jK) {
		goto jm
	}
	te = 0
	Fn8633(m, te, te)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i6:
	fD = b + 352
	c3 = b + 208
	FU = *(*int32)(unsafe.Add(a, uint32(b)+244))
	jJ = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	FV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if jJ != FV {
		goto jn
	}
	Fn8791(m, c3)
	a = m.M
jn:
	s8 = 1
	s9 = jJ + s8
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = s9
	FW = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	*(*int32)(unsafe.Add(a, uint32(FW+jJ<<2))) = FU
	if er != s8 {
		goto jo
	}
	if uint32(bO) < uint32(s9) {
		goto jp
	}
jo:
	*(*int32)(unsafe.Add(a, uint32(fD))) = -1
jq:
	tc = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if tc == -1 {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c2
	No = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = No
	Np = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Np
	Nq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Nq
	F0 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	tM = F2
	tN = tc
	tO = F1
	tP = F0
	goto bs
i1:
	Fn8672(m, 19631636, 43, 19577992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i2:
	s4 = 0
	goto i3
i4:
	s6 = 0
	goto i5
jp:
	fE = Fn12722(m, 5)
	a = m.M
	if fE == 0 {
		goto jr
	}
	FX = 0
	FY = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(fE)+4)) = uint8(FY)
	FZ = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(fE))) = FZ
	H = Fn12722(m, 72)
	a = m.M
	if H == FX {
		goto js
	}
	ta = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < ta {
		goto jt
	}
	*(*int32)(unsafe.Add(a, uint32(jz))) = ta + 1
jt:
	tb = -1
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = tb
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = bO
	*(*int64)(unsafe.Add(a, uint32(H)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = fE
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = jz
	*(*int32)(unsafe.Add(a, uint32(H))) = tb
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(fD)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(fD))) = 4294967296
	goto jq
js:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jr:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	if F6 != 0 {
		Fn12726(m, td)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = tt
	if ai == 0 {
		goto x
	}
	goto U
bG:
	ti = 72
	A4 = base.I64_extend_i32_u(fC)
	jP = td
	tj = jO
	jQ = th + jO*ti
	tk = c4 * ti
ju:
	base.MemoryCopy(m, b+352, jP, int32(72))
	tl = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if tl == -1 {
		goto jv
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if jR != tl {
		goto bH
	}
	Gh = m.G0
	bg = Gh - 16
	m.G0 = bg
	jS = 4
	tm = *(*int32)(unsafe.Add(a, uint32(fB)))
	Gi = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	tn = tm << 1
	if uint32(jS) < uint32(tn) {
		goto jw
	}
	jT = jS
jx:
	Fn8635(m, bg+jS, tm, Gi, jT, 8, 16)
	a = m.M
	Gj = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if Gj != 1 {
		goto jy
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	Gl = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn8633(m, Gk, Gl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jl:
	if c4 == 0 {
		tt = fF
		goto bF
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jO = fF
	th = Gg
	goto bG
jz:
	Ge = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Gf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jO = Gf
	th = Ge
	goto bG
jm:
	jL = 4
	tf = *(*int32)(unsafe.Add(a, uint32(fG)))
	F9 = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	tg = tf << 1
	if uint32(jK) < uint32(tg) {
		goto jA
	}
	jM = jK
jB:
	if uint32(jM) < uint32(jL) {
		goto jC
	}
	jN = jM
jD:
	Fn8635(m, bf+jL, tf, F9, jN, 8, 72)
	a = m.M
	Ga = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if Ga != 1 {
		goto jE
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	Gc = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn8633(m, Gb, Gc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jA:
	jM = tg
	goto jB
jC:
	jN = jL
	goto jD
jE:
	Gd = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(fG))) = jN
	*(*int32)(unsafe.Add(a, uint32(fG)+4)) = Gd
	m.G0 = bf + 16
	goto jz
jF:
	tt = tr
	goto bF
bI:
	fI = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = tp
	tq = b + 280
	base.MemoryCopy(m, tq, b+352, fI)
	base.MemoryCopy(m, jQ, tq, fI)
	tr = tj + 1
	ts = tk + -72
	if ts != 0 {
		jP = jP + fI
		tj = tr
		jQ = jQ + fI
		tk = ts
		goto ju
	}
	goto jF
jv:
	fH = Fn12723(m, 48)
	a = m.M
	if fH == 0 {
		goto i9
	}
	*(*int64)(unsafe.Add(a, uint32(fH)+8)) = A4
	*(*int32)(unsafe.Add(a, uint32(fH))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	tp = 1
	goto bI
bH:
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+412))
	to = Gn + jR<<4
	*(*int64)(unsafe.Add(a, uint32(to)+8)) = A4
	*(*int32)(unsafe.Add(a, uint32(to))) = 2
	tp = jR + 1
	goto bI
jw:
	jT = tn
	goto jx
jy:
	Gm = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(fB))) = jT
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = Gm
	m.G0 = bg + 16
	goto bH
ja:
	ty = 0
	goto jb
jc:
	jV = c6
	goto jd
jg:
	tE = 0
	goto jh
iw:
	tU = 0
	goto ix
iy:
	j1 = c9
	goto iz
iC:
	t0 = 0
	goto iD
hS:
	de = b + 280
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	b7 = *(*int32)(unsafe.Add(a, uint32(de)+12))
	if b7 == 0 {
		goto bJ
	}
	ur = *(*int32)(unsafe.Add(a, uint32(de)+4))
	us = *(*int32)(unsafe.Add(a, uint32(de)+8))
	if uint32(us) < uint32(df) {
		goto jG
	}
	ut = df
jH:
	dg = us - ut
	kc = df - dg
	if uint32(kc) < uint32(b7) {
		goto jI
	}
	kd = dg + b7
jJ:
	if kd == dg {
		goto jK
	}
	ke = ur + dg<<2
	uu = kd - dg
jL:
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	uv = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < uv {
		goto bK
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = uw
	if uw != 0 {
		goto bK
	}
	Fn2144(m, kf)
	a = m.M
bK:
	ux = uu + -1
	if ux != 0 {
		ke = ke + 4
		uu = ux
		goto jL
	}
jK:
	if uint32(b7) <= uint32(kc) {
		goto bJ
	}
	uy = b7 - kc
	if uint32(b7) < uint32(uy) {
		goto jM
	}
	uz = uy
jN:
	kg = ur
	uA = uz
jO:
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	uB = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < uB {
		goto bL
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = uC
	if uC != 0 {
		goto bL
	}
	Fn2144(m, kh)
	a = m.M
bL:
	uD = uA + -1
	if uD != 0 {
		kg = kg + 4
		uA = uD
		goto jO
	}
bJ:
	if df == 0 {
		goto jP
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(de)+4))
	Fn12725(m, Gz)
	a = m.M
jP:
	goto i
hT:
	ug = 0
	goto hU
hV:
	j7 = dc
	goto hW
hZ:
	um = 0
	goto h0
jG:
	ut = 0
	goto jH
jI:
	kd = df
	goto jJ
jM:
	uz = 0
	goto jN
dn:
	uI = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < uI {
		goto E
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = uJ
	if uJ != 0 {
		goto E
	}
	Fn2144(m, fJ)
	a = m.M
	goto E
dT:
	fN = kj
	fO = kk
	fP = kl
	Y = h
	fQ = km
	fR = -1
	fS = kn
	fT = ko
	goto F
dW:
	uT = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < uT {
		goto K
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = uU
	if uU != 0 {
		goto K
	}
	Fn2144(m, fM)
	a = m.M
	goto K
jQ:
	if dn == 0 {
		goto f
	}
	uW = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < uW {
		goto bM
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = uX
	if uX != 0 {
		goto bM
	}
	Fn2144(m, dn)
	a = m.M
bM:
	fU = Fn12723(m, 5)
	a = m.M
	if fU == 0 {
		goto jR
	}
	GZ = 0
	G1 = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(fU)+4)) = uint8(G1)
	G2 = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(fU))) = G2
	kr = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = Fn12723(m, 72)
	a = m.M
	if I == 0 {
		goto jS
	}
	uY = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < uY {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(kr))) = uY + 1
jT:
	uZ = -1
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = uZ
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = aI
	*(*int64)(unsafe.Add(a, uint32(I)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = fU
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = kr
	*(*int32)(unsafe.Add(a, uint32(I))) = uZ
	u0 = 1
	at = u0
	au = 0
	av = I
	aw = u0
	goto e
ay:
	m.G0 = o + 80
	goto jQ
dS:
	GY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dn = GY
	goto ay
jS:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jR:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	HG = *(*int32)(unsafe.Add(a, uint32(kM)))
	if HG != -1 {
		goto bN
	}
	HH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = HH + 1
	HI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	HJ = m.G0
	q = HJ - 80
	m.G0 = q
	Fn8673(m, q+8, HI)
	a = m.M
	HK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	switch HK {
	case 0:
		goto jU
	default:
	case 2:
		kN = 0
		goto bO
	}
	NW = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+72)) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+64)) = NX
	NY = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = NY
	NZ = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = NZ
	Fn8600(m, 19766048, 40, q+48, 19763416, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	vy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < vy {
		at = f2
		au = f3
		av = f4
		aw = f5
		goto e
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = vz
	if vz != 0 {
		at = f2
		au = f3
		av = f4
		aw = f5
		goto e
	}
	Fn2144(m, J)
	a = m.M
	at = f2
	au = f3
	av = f4
	aw = f5
	goto e
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = vx
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	goto f
jV:
	vx = vw
	goto bQ
jW:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = J
	G9 = *(*int32)(unsafe.Add(a, uint32(ks)))
	Fn10267(m, b+240, G9+8, b+220, l3)
	a = m.M
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch u5 + 1 {
	case 0:
		goto jX
	case 1:
		goto jY
	default:
	case 3:
		goto jZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	NT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = NT
	NU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = NV
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Hl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	f2 = Hj
	f3 = u5
	f4 = Hk
	f5 = Hl
	goto bP
j0:
	if J != 0 {
		goto jW
	}
	vx = bh
	goto bQ
aw:
	m.G0 = p + 80
	goto j0
dR:
	G8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	J = G8
	goto aw
y:
	vu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < vu {
		goto bR
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = vv
	if vv != 0 {
		goto bR
	}
	Fn2144(m, J)
	a = m.M
bR:
	vw = bh + 1
	HF = *(*int32)(unsafe.Add(a, uint32(u1)))
	if HF == -1 {
		kv = vw
		kw = do
		kx = bh
		bh = kv
		u3 = kw
		u4 = kx
		goto dQ
	}
	goto jV
j1:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	HE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if HE == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	kK = *(*int32)(unsafe.Add(a, uint32(b)+212))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+208))
	vs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < vs {
		dI = kJ
		dJ = kK
		dK = kL
		goto l
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = vt
	if vt != 0 {
		dI = kJ
		dJ = kK
		dK = kL
		goto l
	}
	Fn2144(m, J)
	a = m.M
	dI = kJ
	dJ = kK
	dK = kL
	goto l
j2:
	if ah == 0 {
		goto y
	}
	goto V
jZ:
	Fn9637(m, b+240)
	a = m.M
	if ah != 0 {
		goto V
	}
	goto y
jY:
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	vb = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(dq) <= uint32(Hn-fY) {
		goto j3
	}
	fZ = b + 20
	Ho = m.G0
	bi = Ho - 16
	m.G0 = bi
	kz = dq + fY
	if uint32(dq) <= uint32(kz) {
		goto j4
	}
	vc = 0
	Fn8633(m, vc, vc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jX:
	fW = b + 352
	dp = b + 208
	Ha = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ky = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	Hb = *(*int32)(unsafe.Add(a, uint32(dp)))
	if ky != Hb {
		goto j5
	}
	Fn8791(m, dp)
	a = m.M
j5:
	u6 = 1
	u7 = ky + u6
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = u7
	Hc = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	*(*int32)(unsafe.Add(a, uint32(Hc+ky<<2))) = Ha
	if em != u6 {
		goto j6
	}
	if uint32(bL) < uint32(u7) {
		goto j7
	}
j6:
	*(*int32)(unsafe.Add(a, uint32(fW))) = -1
j8:
	va = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if va == -1 {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = NQ
	NR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = NR
	NS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = NS
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+364))
	f2 = Hi
	f3 = va
	f4 = Hh
	f5 = Hg
	goto bP
j7:
	fX = Fn12722(m, 5)
	a = m.M
	if fX == 0 {
		goto j9
	}
	Hd = 0
	He = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(fX)+4)) = uint8(He)
	Hf = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(fX))) = Hf
	K = Fn12722(m, 72)
	a = m.M
	if K == Hd {
		goto ka
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < u8 {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(ku))) = u8 + 1
kb:
	u9 = -1
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = u9
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = bL
	*(*int64)(unsafe.Add(a, uint32(K)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = fX
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ku
	*(*int32)(unsafe.Add(a, uint32(K))) = u9
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(fW)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(fW))) = 4294967296
	goto j8
ka:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j9:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	if Hm != 0 {
		Fn12726(m, vb)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = vr
	if ah == 0 {
		goto y
	}
	goto V
bT:
	vg = 72
	A5 = base.I64_extend_i32_u(u4)
	kE = vb
	vh = kD
	kF = vf + kD*vg
	vi = dq * vg
kc:
	base.MemoryCopy(m, b+352, kE, int32(72))
	vj = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if vj == -1 {
		goto kd
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if kG != vj {
		goto bU
	}
	Hx = m.G0
	bj = Hx - 16
	m.G0 = bj
	kH = 4
	vk = *(*int32)(unsafe.Add(a, uint32(fV)))
	Hy = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	vl = vk << 1
	if uint32(kH) < uint32(vl) {
		goto ke
	}
	kI = kH
kf:
	Fn8635(m, bj+kH, vk, Hy, kI, 8, 16)
	a = m.M
	Hz = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if Hz != 1 {
		goto kg
	}
	HA = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	HB = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Fn8633(m, HA, HB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j3:
	if dq == 0 {
		vr = fY
		goto bS
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kD = fY
	vf = Hw
	goto bT
kh:
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Hv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kD = Hv
	vf = Hu
	goto bT
j4:
	kA = 4
	vd = *(*int32)(unsafe.Add(a, uint32(fZ)))
	Hp = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	ve = vd << 1
	if uint32(kz) < uint32(ve) {
		goto ki
	}
	kB = kz
kj:
	if uint32(kB) < uint32(kA) {
		goto kk
	}
	kC = kB
kl:
	Fn8635(m, bi+kA, vd, Hp, kC, 8, 72)
	a = m.M
	Hq = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if Hq != 1 {
		goto km
	}
	Hr = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	Hs = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Fn8633(m, Hr, Hs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ki:
	kB = ve
	goto kj
kk:
	kC = kA
	goto kl
km:
	Ht = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = kC
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = Ht
	m.G0 = bi + 16
	goto kh
kn:
	vr = vp
	goto bS
bV:
	f1 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = vn
	vo = b + 280
	base.MemoryCopy(m, vo, b+352, f1)
	base.MemoryCopy(m, kF, vo, f1)
	vp = vh + 1
	vq = vi + -72
	if vq != 0 {
		kE = kE + f1
		vh = vp
		kF = kF + f1
		vi = vq
		goto kc
	}
	goto kn
kd:
	f0 = Fn12723(m, 48)
	a = m.M
	if f0 == 0 {
		goto j1
	}
	*(*int64)(unsafe.Add(a, uint32(f0)+8)) = A5
	*(*int32)(unsafe.Add(a, uint32(f0))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	vn = 1
	goto bV
bU:
	HD = *(*int32)(unsafe.Add(a, uint32(b)+412))
	vm = HD + kG<<4
	*(*int64)(unsafe.Add(a, uint32(vm)+8)) = A5
	*(*int32)(unsafe.Add(a, uint32(vm))) = 2
	vn = kG + 1
	goto bV
ke:
	kI = vl
	goto kf
kg:
	HC = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(fV))) = kI
	*(*int32)(unsafe.Add(a, uint32(fV)+4)) = HC
	m.G0 = bj + 16
	goto bU
W:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bm
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vM = f8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = vM
	H3 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if H3 == -1 {
		goto ko
	}
	wU = f8
kp:
	Oe = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Oe
	Of = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Of
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = wU
	Fn10410(m, b+352, em, bL, l2, l3, b+208, b+20, ks+4, kt, b+280, e, d, ah)
	a = m.M
	wV = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if wV == -1 {
		goto kq
	}
	Og = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Og
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Oh
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Oi
	IL = *(*int32)(unsafe.Add(a, uint32(b)+364))
	IM = *(*int32)(unsafe.Add(a, uint32(b)+360))
	IN = *(*int32)(unsafe.Add(a, uint32(b)+356))
	dC = b + 280
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	cc = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	if cc == 0 {
		goto bW
	}
	wW = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	wX = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if uint32(wX) < uint32(dD) {
		goto kr
	}
	wY = dD
ks:
	dE = wX - wY
	lp = dD - dE
	if uint32(lp) < uint32(cc) {
		goto kt
	}
	lq = dE + cc
ku:
	if lq == dE {
		goto kv
	}
	lr = wW + dE<<2
	wZ = lq - dE
kw:
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	w0 = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < w0 {
		goto bX
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = w1
	if w1 != 0 {
		goto bX
	}
	Fn2144(m, ls)
	a = m.M
bX:
	w2 = wZ + -1
	if w2 != 0 {
		lr = lr + 4
		wZ = w2
		goto kw
	}
kv:
	if uint32(cc) <= uint32(lp) {
		goto bW
	}
	w3 = cc - lp
	if uint32(cc) < uint32(w3) {
		goto kx
	}
	w4 = w3
ky:
	lt = wW
	w5 = w4
kz:
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	w6 = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < w6 {
		goto bY
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = w7
	if w7 != 0 {
		goto bY
	}
	Fn2144(m, lu)
	a = m.M
bY:
	w8 = w5 + -1
	if w8 != 0 {
		lt = lt + 4
		w5 = w8
		goto kz
	}
bW:
	if dD == 0 {
		goto kA
	}
	IO = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	Fn12725(m, IO)
	a = m.M
kA:
	at = IL
	au = wV
	av = IM
	aw = IN
	goto e
bN:
	vL = 0
	as = vL
	f7 = kM
	ds = 4
	bm = vL
	goto W
kB:
	if kN == 0 {
		goto bN
	}
	dr = Fn12723(m, 16)
	a = m.M
	if dr == 0 {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = kN
	vA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = vA
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dr
	vB = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = vB
	if kt+-1 == 0 {
		as = vA
		f7 = kM
		ds = dr
		bm = vB
		goto W
	}
	kO = 4
	bk = 2
	vC = dr
kD:
	vD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	HM = *(*int32)(unsafe.Add(a, uint32(vD)))
	if HM != -1 {
		goto bZ
	}
	HN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = HN + 1
	HO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	HP = m.G0
	r = HP - 80
	m.G0 = r
	Fn8673(m, r+8, HO)
	a = m.M
	HQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	switch HQ {
	case 0:
		goto kE
	default:
	case 2:
		kP = 0
		goto b0
	}
	N0 = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+72)) = N0
	N1 = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+64)) = N1
	N2 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+56)) = N2
	N3 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = N3
	Fn8600(m, 19766048, 40, r+48, 19763416, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.G0 = q + 80
	goto kB
jU:
	HL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	kN = HL
	goto bO
kC:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	H2 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	as = vJ
	f7 = vK
	ds = H1
	bm = H2
	goto W
bZ:
	vJ = bk + -1
	vK = vD
	goto b1
kF:
	H0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	vJ = bk
	vK = H0
	goto b1
kG:
	if kP == 0 {
		goto bZ
	}
	HS = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bk+-1 != HS {
		kU = vC
		goto b2
	}
	f6 = b + 352
	vE = 4
	HT = m.G0
	bl = HT - 16
	m.G0 = bl
	kQ = bk + 0
	if 1 <= uint32(kQ) {
		goto kH
	}
	vF = 0
	Fn8633(m, vF, vF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	m.G0 = r + 80
	goto kG
kE:
	HR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	kP = HR
	goto b0
b2:
	*(*int32)(unsafe.Add(a, uint32(kU+kO))) = kP
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bk
	vI = bk + 1
	if aI-bK != vI {
		kO = kO + 4
		bk = vI
		vC = kU
		goto kD
	}
	goto kF
kI:
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	kU = HZ
	goto b2
kH:
	kR = 4
	vG = *(*int32)(unsafe.Add(a, uint32(f6)))
	HU = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	vH = vG << 1
	if uint32(kQ) < uint32(vH) {
		goto kJ
	}
	kS = kQ
kK:
	if uint32(kS) < uint32(kR) {
		goto kL
	}
	kT = kS
kM:
	Fn8635(m, bl+kR, vG, HU, kT, vE, vE)
	a = m.M
	HV = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if HV != 1 {
		goto kN
	}
	HW = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	HX = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Fn8633(m, HW, HX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kJ:
	kS = vH
	goto kK
kL:
	kT = kR
	goto kM
kN:
	HY = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(f6))) = kT
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = HY
	m.G0 = bl + 16
	goto kI
ko:
	kV = *(*int32)(unsafe.Add(a, uint32(l2)))
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	f9 = b + 408
	kW = vM
	kX = H4
	kY = f8
	kZ = 0
	k0 = f8
	bn = kW
	vN = kX
	ga = kY
	gb = kZ
	vO = k0
kO:
	dt = vN + 1
	H6 = m.G0
	s = H6 - 80
	m.G0 = s
	Fn8673(m, s+8, H5)
	a = m.M
	H7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	switch H7 {
	case 0:
		goto kP
	default:
	case 2:
		k1 = 0
		goto b3
	}
	N4 = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+72)) = N4
	N5 = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+64)) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = N6
	N7 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = N7
	Fn8600(m, 19766048, 40, s+48, 19763416, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = wR
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = wS
	wU = wT
	goto kp
kQ:
	wC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < wC {
		goto b5
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = wD
	if wD != 0 {
		goto b5
	}
	Fn2144(m, Z)
	a = m.M
b5:
	dz = b + 220
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	cb = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	if cb == 0 {
		goto b6
	}
	wE = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	wF = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	if uint32(wF) < uint32(dA) {
		goto kR
	}
	wG = dA
kS:
	dB = wF - wG
	lj = dA - dB
	if uint32(lj) < uint32(cb) {
		goto kT
	}
	lk = dB + cb
kU:
	if lk == dB {
		goto kV
	}
	ll = wE + dB<<2
	wH = lk - dB
kW:
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	wI = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < wI {
		goto b7
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = wJ
	if wJ != 0 {
		goto b7
	}
	Fn2144(m, lm)
	a = m.M
b7:
	wK = wH + -1
	if wK != 0 {
		ll = ll + 4
		wH = wK
		goto kW
	}
kV:
	if uint32(cb) <= uint32(lj) {
		goto b6
	}
	wL = cb - lj
	if uint32(cb) < uint32(wL) {
		goto kX
	}
	wM = wL
kY:
	ln = wE
	wN = wM
kZ:
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	wO = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < wO {
		goto b8
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = wP
	if wP != 0 {
		goto b8
	}
	Fn2144(m, lo)
	a = m.M
b8:
	wQ = wN + -1
	if wQ != 0 {
		ln = ln + 4
		wN = wQ
		goto kZ
	}
b6:
	if dA == 0 {
		goto k0
	}
	IK = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	Fn12725(m, IK)
	a = m.M
k0:
	at = wy
	au = wz
	av = wA
	aw = wB
	goto e
k1:
	if as == 0 {
		goto k2
	}
	Z = *(*int32)(unsafe.Add(a, uint32(ds+gb<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Z
	vP = gb + 1
	if uint32(vP) < uint32(bm) {
		goto k3
	}
	vQ = bm
k4:
	b9 = vP - vQ
	vR = b9 + (as + -1)
	if uint32(vR) < uint32(bm) {
		goto k5
	}
	vS = bm
k6:
	*(*int32)(unsafe.Add(a, uint32(ds+(vR-vS)<<2))) = k1
	H9 = *(*int32)(unsafe.Add(a, uint32(ks)))
	Fn10267(m, b+240, H9+8, b+236, l3)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch vT + 1 {
	case 0:
		goto k7
	case 1:
		goto k8
	default:
	case 3:
		goto k9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b9
	Ob = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Ob
	Oc = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Oc
	Od = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Od
	Ij = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Ik = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Il = *(*int32)(unsafe.Add(a, uint32(b)+244))
	wy = Ij
	wz = vT
	wA = Ik
	wB = Il
la:
	goto kQ
lb:
	if k1 != 0 {
		goto k1
	}
	wR = bn
	wS = gb
	wT = vO
	goto b4
b3:
	m.G0 = s + 80
	goto lb
kP:
	H8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	k1 = H8
	goto b3
z:
	wv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < wv {
		goto b9
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ww
	if ww != 0 {
		goto b9
	}
	Fn2144(m, Z)
	a = m.M
b9:
	wx = bn + 1
	IJ = *(*int32)(unsafe.Add(a, uint32(f7)))
	if IJ == -1 {
		kW = wx
		kX = dt
		kY = bn
		kZ = b9
		k0 = ga
		bn = kW
		vN = kX
		ga = kY
		gb = kZ
		vO = k0
		goto kO
	}
	wR = wx
	wS = b9
	wT = ga
	goto b4
lc:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	IE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if IE == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b9
	IF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	IG = *(*int32)(unsafe.Add(a, uint32(b)+212))
	IH = *(*int32)(unsafe.Add(a, uint32(b)+208))
	wg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < wg {
		goto ca
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = wh
	if wh != 0 {
		goto ca
	}
	Fn2144(m, Z)
	a = m.M
ca:
	dw = b + 220
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	ca = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if ca == 0 {
		goto cb
	}
	wi = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	wj = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if uint32(wj) < uint32(dx) {
		goto ld
	}
	wk = dx
le:
	dy = wj - wk
	ld = dx - dy
	if uint32(ld) < uint32(ca) {
		goto lf
	}
	le = dy + ca
lg:
	if le == dy {
		goto lh
	}
	lf = wi + dy<<2
	wl = le - dy
li:
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	wm = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < wm {
		goto cc
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = wn
	if wn != 0 {
		goto cc
	}
	Fn2144(m, lg)
	a = m.M
cc:
	wo = wl + -1
	if wo != 0 {
		lf = lf + 4
		wl = wo
		goto li
	}
lh:
	if uint32(ca) <= uint32(ld) {
		goto cb
	}
	wp = ca - ld
	if uint32(ca) < uint32(wp) {
		goto lj
	}
	wq = wp
lk:
	lh = wi
	wr = wq
ll:
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	ws = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < ws {
		goto cd
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = wt
	if wt != 0 {
		goto cd
	}
	Fn2144(m, li)
	a = m.M
cd:
	wu = wr + -1
	if wu != 0 {
		lh = lh + 4
		wr = wu
		goto ll
	}
cb:
	if dx == 0 {
		goto lm
	}
	II = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	Fn12725(m, II)
	a = m.M
lm:
	dI = IF
	dJ = IG
	dK = IH
	goto l
ln:
	if ah == 0 {
		goto z
	}
	goto X
k9:
	Fn9637(m, b+240)
	a = m.M
	if ah != 0 {
		goto X
	}
	goto z
k8:
	Im = *(*int32)(unsafe.Add(a, uint32(b)+244))
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+252))
	In = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(dv) <= uint32(In-ge) {
		goto lo
	}
	gf = b + 20
	Io = m.G0
	bo = Io - 16
	m.G0 = bo
	k3 = dv + ge
	if uint32(dv) <= uint32(k3) {
		goto lp
	}
	v0 = 0
	Fn8633(m, v0, v0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k7:
	gc = b + 352
	du = b + 208
	Ia = *(*int32)(unsafe.Add(a, uint32(b)+244))
	k2 = *(*int32)(unsafe.Add(a, uint32(du)+8))
	Ib = *(*int32)(unsafe.Add(a, uint32(du)))
	if k2 != Ib {
		goto lq
	}
	Fn8791(m, du)
	a = m.M
lq:
	vU = 1
	vV = k2 + vU
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = vV
	Ic = *(*int32)(unsafe.Add(a, uint32(du)+4))
	*(*int32)(unsafe.Add(a, uint32(Ic+k2<<2))) = Ia
	if em != vU {
		goto lr
	}
	if uint32(bL) < uint32(vV) {
		goto ls
	}
lr:
	*(*int32)(unsafe.Add(a, uint32(gc))) = -1
lt:
	vY = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if vY == -1 {
		goto ln
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b9
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N9
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Oa
	Ig = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Ih = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Ii = *(*int32)(unsafe.Add(a, uint32(b)+364))
	wy = Ii
	wz = vY
	wA = Ih
	wB = Ig
	goto la
k2:
	Fn8672(m, 19631636, 43, 19577992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k3:
	vQ = 0
	goto k4
k5:
	vS = 0
	goto k6
ls:
	gd = Fn12722(m, 5)
	a = m.M
	if gd == 0 {
		goto lu
	}
	Id = 0
	Ie = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(gd)+4)) = uint8(Ie)
	If = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(gd))) = If
	L = Fn12722(m, 72)
	a = m.M
	if L == Id {
		goto lv
	}
	vW = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < vW {
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(kV))) = vW + 1
lw:
	vX = -1
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = vX
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = bL
	*(*int64)(unsafe.Add(a, uint32(L)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = gd
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = kV
	*(*int32)(unsafe.Add(a, uint32(L))) = vX
	*(*int32)(unsafe.Add(a, uint32(gc)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(gc)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(gc))) = 4294967296
	goto lt
lv:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lu:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	if Im != 0 {
		Fn12726(m, vZ)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = wf
	if ah == 0 {
		goto z
	}
	goto X
cf:
	v4 = 72
	A6 = base.I64_extend_i32_u(ga)
	k8 = vZ
	v5 = k7
	k9 = v3 + k7*v4
	v6 = dv * v4
lx:
	base.MemoryCopy(m, b+352, k8, int32(72))
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if v7 == -1 {
		goto ly
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if la != v7 {
		goto cg
	}
	Ix = m.G0
	bp = Ix - 16
	m.G0 = bp
	lb = 4
	v8 = *(*int32)(unsafe.Add(a, uint32(f9)))
	Iy = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	v9 = v8 << 1
	if uint32(lb) < uint32(v9) {
		goto lz
	}
	lc = lb
lA:
	Fn8635(m, bp+lb, v8, Iy, lc, 8, 16)
	a = m.M
	Iz = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if Iz != 1 {
		goto lB
	}
	IA = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	IB = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Fn8633(m, IA, IB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lo:
	if dv == 0 {
		wf = ge
		goto ce
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k7 = ge
	v3 = Iw
	goto cf
lC:
	Iu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k7 = Iv
	v3 = Iu
	goto cf
lp:
	k4 = 4
	v1 = *(*int32)(unsafe.Add(a, uint32(gf)))
	Ip = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	v2 = v1 << 1
	if uint32(k3) < uint32(v2) {
		goto lD
	}
	k5 = k3
lE:
	if uint32(k5) < uint32(k4) {
		goto lF
	}
	k6 = k5
lG:
	Fn8635(m, bo+k4, v1, Ip, k6, 8, 72)
	a = m.M
	Iq = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if Iq != 1 {
		goto lH
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	Is = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Fn8633(m, Ir, Is)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lD:
	k5 = v2
	goto lE
lF:
	k6 = k4
	goto lG
lH:
	It = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(gf))) = k6
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = It
	m.G0 = bo + 16
	goto lC
lI:
	wf = wd
	goto ce
ch:
	gh = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = wb
	wc = b + 280
	base.MemoryCopy(m, wc, b+352, gh)
	base.MemoryCopy(m, k9, wc, gh)
	wd = v5 + 1
	we = v6 + -72
	if we != 0 {
		k8 = k8 + gh
		v5 = wd
		k9 = k9 + gh
		v6 = we
		goto lx
	}
	goto lI
ly:
	gg = Fn12723(m, 48)
	a = m.M
	if gg == 0 {
		goto lc
	}
	*(*int64)(unsafe.Add(a, uint32(gg)+8)) = A6
	*(*int32)(unsafe.Add(a, uint32(gg))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	wb = 1
	goto ch
cg:
	ID = *(*int32)(unsafe.Add(a, uint32(b)+412))
	wa = ID + la<<4
	*(*int64)(unsafe.Add(a, uint32(wa)+8)) = A6
	*(*int32)(unsafe.Add(a, uint32(wa))) = 2
	wb = la + 1
	goto ch
lz:
	lc = v9
	goto lA
lB:
	IC = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(f9))) = lc
	*(*int32)(unsafe.Add(a, uint32(f9)+4)) = IC
	m.G0 = bp + 16
	goto cg
ld:
	wk = 0
	goto le
lf:
	le = dx
	goto lg
lj:
	wq = 0
	goto lk
kR:
	wG = 0
	goto kS
kT:
	lk = dA
	goto kU
kX:
	wM = 0
	goto kY
kq:
	dF = b + 280
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	cd = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	if cd == 0 {
		goto ci
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	xa = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	if uint32(xa) < uint32(dG) {
		goto lJ
	}
	xb = dG
lK:
	dH = xa - xb
	lv = dG - dH
	if uint32(lv) < uint32(cd) {
		goto lL
	}
	lw = dH + cd
lM:
	if lw == dH {
		goto lN
	}
	lx = w9 + dH<<2
	xc = lw - dH
lO:
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	xd = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < xd {
		goto cj
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = xe
	if xe != 0 {
		goto cj
	}
	Fn2144(m, ly)
	a = m.M
cj:
	xf = xc + -1
	if xf != 0 {
		lx = lx + 4
		xc = xf
		goto lO
	}
lN:
	if uint32(cd) <= uint32(lv) {
		goto ci
	}
	xg = cd - lv
	if uint32(cd) < uint32(xg) {
		goto lP
	}
	xh = xg
lQ:
	lz = w9
	xi = xh
lR:
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	xj = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < xj {
		goto ck
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = xk
	if xk != 0 {
		goto ck
	}
	Fn2144(m, lA)
	a = m.M
ck:
	xl = xi + -1
	if xl != 0 {
		lz = lz + 4
		xi = xl
		goto lR
	}
ci:
	if dG == 0 {
		goto lS
	}
	IP = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	Fn12725(m, IP)
	a = m.M
lS:
	goto f
kr:
	wY = 0
	goto ks
kt:
	lq = dD
	goto ku
kx:
	w4 = 0
	goto ky
lJ:
	xb = 0
	goto lK
lL:
	lw = dG
	goto lM
lP:
	xh = 0
	goto lQ
dO:
	xq = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < xq {
		goto J
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = xr
	if xr != 0 {
		goto J
	}
	Fn2144(m, gi)
	a = m.M
	goto J
dH:
	gm = lC
	gn = lD
	gp = lE
	aa = i
	gq = lF
	gr = -1
	gs = lG
	gt = lH
	goto r
dK:
	xB = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < xB {
		goto I
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = xC
	if xC != 0 {
		goto I
	}
	Fn2144(m, gl)
	a = m.M
	goto I
lT:
	if dL == 0 {
		goto d
	}
	xE = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < xE {
		goto cl
	}
	xF = xE + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = xF
	if xF != 0 {
		goto cl
	}
	Fn2144(m, dL)
	a = m.M
cl:
	gu = Fn12723(m, 5)
	a = m.M
	if gu == 0 {
		goto lU
	}
	Jf = 0
	Jg = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(gu)+4)) = uint8(Jg)
	Jh = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(gu))) = Jh
	lK = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = Fn12723(m, 72)
	a = m.M
	if N == 0 {
		goto lV
	}
	xG = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < xG {
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(lK))) = xG + 1
lW:
	xH = -1
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = xH
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = aH
	*(*int64)(unsafe.Add(a, uint32(N)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = gu
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = lK
	*(*int32)(unsafe.Add(a, uint32(N))) = xH
	xI = 1
	ay = xI
	az = 0
	aA = N
	aB = xI
	goto c
aq:
	m.G0 = t + 80
	goto lT
dG:
	Je = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dL = Je
	goto aq
lV:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lU:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	JV = *(*int32)(unsafe.Add(a, uint32(l9)))
	if JV != -1 {
		goto cm
	}
	JW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = JW + 1
	JX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	JY = m.G0
	v = JY - 80
	m.G0 = v
	Fn8673(m, v+8, JX)
	a = m.M
	JZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	switch JZ {
	case 0:
		goto lX
	default:
	case 2:
		ma = 0
		goto cn
	}
	OG = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(v)+72)) = OG
	OH = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+64)) = OH
	OI = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = OI
	OJ = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = OJ
	Fn8600(m, 19765996, 34, v+48, 19763416, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	yg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < yg {
		ay = gC
		az = gD
		aA = gE
		aB = gF
		goto c
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = yh
	if yh != 0 {
		ay = gC
		az = gD
		aA = gE
		aB = gF
		goto c
	}
	Fn2144(m, O)
	a = m.M
	ay = gC
	az = gD
	aA = gE
	aB = gF
	goto c
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yf
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	goto d
lY:
	yf = ye
	goto cp
lZ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = O
	Jo = *(*int32)(unsafe.Add(a, uint32(lL)))
	Fn10267(m, b+240, Jo+8, b+220, l3)
	a = m.M
	xN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch xN + 1 {
	case 0:
		goto l0
	case 1:
		goto l1
	default:
	case 3:
		goto l2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	OD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = OD
	OE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = OE
	OF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = OF
	Jy = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Jz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	JA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	gC = Jy
	gD = xN
	gE = Jz
	gF = JA
	goto co
l3:
	if O != 0 {
		goto lZ
	}
	yf = bq
	goto cp
ao:
	m.G0 = u + 80
	goto l3
dF:
	Jn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	O = Jn
	goto ao
A:
	yc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < yc {
		goto cq
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = yd
	if yd != 0 {
		goto cq
	}
	Fn2144(m, O)
	a = m.M
cq:
	ye = bq + 1
	JU = *(*int32)(unsafe.Add(a, uint32(xJ)))
	if JU == -1 {
		lO = ye
		lP = dM
		lQ = bq
		bq = lO
		xL = lP
		xM = lQ
		goto dE
	}
	goto lY
l4:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	JT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if JT == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ya = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ya {
		d6 = l6
		d7 = l7
		d8 = l8
		goto k
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = yb
	if yb != 0 {
		d6 = l6
		d7 = l7
		d8 = l8
		goto k
	}
	Fn2144(m, O)
	a = m.M
	d6 = l6
	d7 = l7
	d8 = l8
	goto k
l5:
	if ag == 0 {
		goto A
	}
	goto Y
l2:
	Fn9637(m, b+240)
	a = m.M
	if ag != 0 {
		goto Y
	}
	goto A
l1:
	JB = *(*int32)(unsafe.Add(a, uint32(b)+244))
	xT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	JC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(dO) <= uint32(JC-gy) {
		goto l6
	}
	gz = b + 20
	JD = m.G0
	br = JD - 16
	m.G0 = br
	lS = dO + gy
	if uint32(dO) <= uint32(lS) {
		goto l7
	}
	xU = 0
	Fn8633(m, xU, xU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l0:
	gw = b + 352
	dN = b + 208
	Jp = *(*int32)(unsafe.Add(a, uint32(b)+244))
	lR = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	Jq = *(*int32)(unsafe.Add(a, uint32(dN)))
	if lR != Jq {
		goto l8
	}
	Fn8791(m, dN)
	a = m.M
l8:
	xO = 1
	xP = lR + xO
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = xP
	Jr = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	*(*int32)(unsafe.Add(a, uint32(Jr+lR<<2))) = Jp
	if ei != xO {
		goto l9
	}
	if uint32(bH) < uint32(xP) {
		goto ma
	}
l9:
	*(*int32)(unsafe.Add(a, uint32(gw))) = -1
mb:
	xS = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if xS == -1 {
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	OA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = OA
	OB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = OB
	OC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = OC
	Jv = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Jw = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Jx = *(*int32)(unsafe.Add(a, uint32(b)+364))
	gC = Jx
	gD = xS
	gE = Jw
	gF = Jv
	goto co
ma:
	gx = Fn12722(m, 5)
	a = m.M
	if gx == 0 {
		goto mc
	}
	Js = 0
	Jt = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(gx)+4)) = uint8(Jt)
	Ju = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(gx))) = Ju
	P = Fn12722(m, 72)
	a = m.M
	if P == Js {
		goto md
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < xQ {
		goto me
	}
	*(*int32)(unsafe.Add(a, uint32(lN))) = xQ + 1
me:
	xR = -1
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = xR
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = bH
	*(*int64)(unsafe.Add(a, uint32(P)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = gx
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = lN
	*(*int32)(unsafe.Add(a, uint32(P))) = xR
	*(*int32)(unsafe.Add(a, uint32(gw)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(gw)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(gw))) = 4294967296
	goto mb
md:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mc:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	if JB != 0 {
		Fn12726(m, xT)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x9
	if ag == 0 {
		goto A
	}
	goto Y
cs:
	xY = 72
	A7 = base.I64_extend_i32_u(xM)
	lX = xT
	xZ = lW
	lY = xX + lW*xY
	x0 = dO * xY
mf:
	base.MemoryCopy(m, b+352, lX, int32(72))
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if x1 == -1 {
		goto mg
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if lZ != x1 {
		goto ct
	}
	JM = m.G0
	bs = JM - 16
	m.G0 = bs
	l4 = 4
	x2 = *(*int32)(unsafe.Add(a, uint32(gv)))
	JN = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	x3 = x2 << 1
	if uint32(l4) < uint32(x3) {
		goto mh
	}
	l5 = l4
mi:
	Fn8635(m, bs+l4, x2, JN, l5, 8, 16)
	a = m.M
	JO = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if JO != 1 {
		goto mj
	}
	JP = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	JQ = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Fn8633(m, JP, JQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l6:
	if dO == 0 {
		x9 = gy
		goto cr
	}
	JL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lW = gy
	xX = JL
	goto cs
mk:
	JJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	JK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	lW = JK
	xX = JJ
	goto cs
l7:
	lT = 4
	xV = *(*int32)(unsafe.Add(a, uint32(gz)))
	JE = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	xW = xV << 1
	if uint32(lS) < uint32(xW) {
		goto ml
	}
	lU = lS
mm:
	if uint32(lU) < uint32(lT) {
		goto mn
	}
	lV = lU
mo:
	Fn8635(m, br+lT, xV, JE, lV, 8, 72)
	a = m.M
	JF = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if JF != 1 {
		goto mp
	}
	JG = *(*int32)(unsafe.Add(a, uint32(br)+8))
	JH = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Fn8633(m, JG, JH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ml:
	lU = xW
	goto mm
mn:
	lV = lT
	goto mo
mp:
	JI = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(gz))) = lV
	*(*int32)(unsafe.Add(a, uint32(gz)+4)) = JI
	m.G0 = br + 16
	goto mk
mq:
	x9 = x7
	goto cr
cu:
	gB = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = x5
	x6 = b + 280
	base.MemoryCopy(m, x6, b+352, gB)
	base.MemoryCopy(m, lY, x6, gB)
	x7 = xZ + 1
	x8 = x0 + -72
	if x8 != 0 {
		lX = lX + gB
		xZ = x7
		lY = lY + gB
		x0 = x8
		goto mf
	}
	goto mq
mg:
	gA = Fn12723(m, 48)
	a = m.M
	if gA == 0 {
		goto l4
	}
	*(*int64)(unsafe.Add(a, uint32(gA)+8)) = A7
	*(*int32)(unsafe.Add(a, uint32(gA))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	x5 = 1
	goto cu
ct:
	JS = *(*int32)(unsafe.Add(a, uint32(b)+412))
	x4 = JS + lZ<<4
	*(*int64)(unsafe.Add(a, uint32(x4)+8)) = A7
	*(*int32)(unsafe.Add(a, uint32(x4))) = 2
	x5 = lZ + 1
	goto cu
mh:
	l5 = x3
	goto mi
mj:
	JR = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	*(*int32)(unsafe.Add(a, uint32(gv))) = l5
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = JR
	m.G0 = bs + 16
	goto ct
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bv
	gI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	yu = gI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yu
	Ki = *(*int32)(unsafe.Add(a, uint32(gH)))
	if Ki == -1 {
		goto mr
	}
	zC = gI
ms:
	OY = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = OY
	OZ = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = OZ
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = zC
	Fn10410(m, b+352, ei, bH, l2, l3, b+208, b+20, lL+4, lM, b+280, e, d, ag)
	a = m.M
	zD = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if zD == -1 {
		goto mt
	}
	O0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O0
	O1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O1
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O2
	K0 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	K1 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	K2 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	d0 = b + 280
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	ch = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	if ch == 0 {
		goto cv
	}
	zE = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	zF = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	if uint32(zF) < uint32(d1) {
		goto mu
	}
	zG = d1
mv:
	d2 = zF - zG
	mM = d1 - d2
	if uint32(mM) < uint32(ch) {
		goto mw
	}
	mN = d2 + ch
mx:
	if mN == d2 {
		goto my
	}
	mO = zE + d2<<2
	zH = mN - d2
mz:
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	zI = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < zI {
		goto cw
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(mP))) = zJ
	if zJ != 0 {
		goto cw
	}
	Fn2144(m, mP)
	a = m.M
cw:
	zK = zH + -1
	if zK != 0 {
		mO = mO + 4
		zH = zK
		goto mz
	}
my:
	if uint32(ch) <= uint32(mM) {
		goto cv
	}
	zL = ch - mM
	if uint32(ch) < uint32(zL) {
		goto mA
	}
	zM = zL
mB:
	mQ = zE
	zN = zM
mC:
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	zO = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < zO {
		goto cx
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = zP
	if zP != 0 {
		goto cx
	}
	Fn2144(m, mR)
	a = m.M
cx:
	zQ = zN + -1
	if zQ != 0 {
		mQ = mQ + 4
		zN = zQ
		goto mC
	}
cv:
	if d1 == 0 {
		goto mD
	}
	K3 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	Fn12725(m, K3)
	a = m.M
mD:
	ay = K0
	az = zD
	aA = K1
	aB = K2
	goto c
cm:
	yt = 0
	ax = yt
	gH = l9
	dQ = 4
	bv = yt
	goto Z
mE:
	if ma == 0 {
		goto cm
	}
	dP = Fn12723(m, 16)
	a = m.M
	if dP == 0 {
		goto mF
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = ma
	yi = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = yi
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dP
	yj = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = yj
	if lM+-1 == 0 {
		ax = yi
		gH = l9
		dQ = dP
		bv = yj
		goto Z
	}
	mb = 4
	bt = 2
	yk = dP
mG:
	yl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	J1 = *(*int32)(unsafe.Add(a, uint32(yl)))
	if J1 != -1 {
		goto cy
	}
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J2 + 1
	J3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	J4 = m.G0
	w = J4 - 80
	m.G0 = w
	Fn8673(m, w+8, J3)
	a = m.M
	J5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	switch J5 {
	case 0:
		goto mH
	default:
	case 2:
		mc = 0
		goto cz
	}
	OK = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+72)) = OK
	OL = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+64)) = OL
	OM = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = OM
	ON = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = ON
	Fn8600(m, 19765996, 34, w+48, 19763416, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	m.G0 = v + 80
	goto mE
lX:
	J0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ma = J0
	goto cn
mF:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	Kg = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Kh = *(*int32)(unsafe.Add(a, uint32(b)+352))
	ax = yr
	gH = ys
	dQ = Kg
	bv = Kh
	goto Z
cy:
	yr = bt + -1
	ys = yl
	goto cA
mI:
	Kf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	yr = bt
	ys = Kf
	goto cA
mJ:
	if mc == 0 {
		goto cy
	}
	J7 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bt+-1 != J7 {
		mh = yk
		goto cB
	}
	gG = b + 352
	ym = 4
	J8 = m.G0
	bu = J8 - 16
	m.G0 = bu
	md = bt + 0
	if 1 <= uint32(md) {
		goto mK
	}
	yn = 0
	Fn8633(m, yn, yn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	m.G0 = w + 80
	goto mJ
mH:
	J6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	mc = J6
	goto cz
cB:
	*(*int32)(unsafe.Add(a, uint32(mh+mb))) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bt
	yq = bt + 1
	if aH-bG != yq {
		mb = mb + 4
		bt = yq
		yk = mh
		goto mG
	}
	goto mI
mL:
	Ke = *(*int32)(unsafe.Add(a, uint32(b)+356))
	mh = Ke
	goto cB
mK:
	me = 4
	yo = *(*int32)(unsafe.Add(a, uint32(gG)))
	J9 = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	yp = yo << 1
	if uint32(md) < uint32(yp) {
		goto mM
	}
	mf = md
mN:
	if uint32(mf) < uint32(me) {
		goto mO
	}
	mg = mf
mP:
	Fn8635(m, bu+me, yo, J9, mg, ym, ym)
	a = m.M
	Ka = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if Ka != 1 {
		goto mQ
	}
	Kb = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	Kc = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	Fn8633(m, Kb, Kc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mM:
	mf = yp
	goto mN
mO:
	mg = me
	goto mP
mQ:
	Kd = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(gG))) = mg
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = Kd
	m.G0 = bu + 16
	goto mL
mr:
	mi = *(*int32)(unsafe.Add(a, uint32(l2)))
	Kj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Kk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gJ = b + 408
	mj = yu
	mk = Kj
	ml = gI
	mm = 0
	mn = gI
	bw = mj
	yv = mk
	gK = ml
	gL = mm
	yw = mn
mR:
	dR = yv + 1
	Kl = m.G0
	x = Kl - 80
	m.G0 = x
	Fn8673(m, x+8, Kk)
	a = m.M
	Km = *(*int32)(unsafe.Add(a, uint32(x)+8))
	switch Km {
	case 0:
		goto mS
	default:
	case 2:
		mo = 0
		goto cC
	}
	OO = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+72)) = OO
	OP = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+64)) = OP
	OQ = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+56)) = OQ
	OR = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = OR
	Fn8600(m, 19765996, 34, x+48, 19763416, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = zz
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = zA
	zC = zB
	goto ms
mT:
	zk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < zk {
		goto cE
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = zl
	if zl != 0 {
		goto cE
	}
	Fn2144(m, ab)
	a = m.M
cE:
	dX = b + 220
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	cg = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	if cg == 0 {
		goto cF
	}
	zm = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	zn = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	if uint32(zn) < uint32(dY) {
		goto mU
	}
	zo = dY
mV:
	dZ = zn - zo
	mG = dY - dZ
	if uint32(mG) < uint32(cg) {
		goto mW
	}
	mH = dZ + cg
mX:
	if mH == dZ {
		goto mY
	}
	mI = zm + dZ<<2
	zp = mH - dZ
mZ:
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	zq = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < zq {
		goto cG
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = zr
	if zr != 0 {
		goto cG
	}
	Fn2144(m, mJ)
	a = m.M
cG:
	zs = zp + -1
	if zs != 0 {
		mI = mI + 4
		zp = zs
		goto mZ
	}
mY:
	if uint32(cg) <= uint32(mG) {
		goto cF
	}
	zt = cg - mG
	if uint32(cg) < uint32(zt) {
		goto m0
	}
	zu = zt
m1:
	mK = zm
	zv = zu
m2:
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	zw = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < zw {
		goto cH
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = zx
	if zx != 0 {
		goto cH
	}
	Fn2144(m, mL)
	a = m.M
cH:
	zy = zv + -1
	if zy != 0 {
		mK = mK + 4
		zv = zy
		goto m2
	}
cF:
	if dY == 0 {
		goto m3
	}
	KZ = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	Fn12725(m, KZ)
	a = m.M
m3:
	ay = zg
	az = zh
	aA = zi
	aB = zj
	goto c
m4:
	if ax == 0 {
		goto m5
	}
	ab = *(*int32)(unsafe.Add(a, uint32(dQ+gL<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ab
	yx = gL + 1
	if uint32(yx) < uint32(bv) {
		goto m6
	}
	yy = bv
m7:
	ce = yx - yy
	yz = ce + (ax + -1)
	if uint32(yz) < uint32(bv) {
		goto m8
	}
	yA = bv
m9:
	*(*int32)(unsafe.Add(a, uint32(dQ+(yz-yA)<<2))) = mo
	Ko = *(*int32)(unsafe.Add(a, uint32(lL)))
	Fn10267(m, b+240, Ko+8, b+236, l3)
	a = m.M
	yB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	switch yB + 1 {
	case 0:
		goto na
	case 1:
		goto nb
	default:
	case 3:
		goto nc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ce
	OV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = OV
	OW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = OW
	OX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = OX
	Ky = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Kz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	KA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	zg = Ky
	zh = yB
	zi = Kz
	zj = KA
nd:
	goto mT
ne:
	if mo != 0 {
		goto m4
	}
	zz = bw
	zA = gL
	zB = yw
	goto cD
cC:
	m.G0 = x + 80
	goto ne
mS:
	Kn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	mo = Kn
	goto cC
B:
	zd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < zd {
		goto cI
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ze
	if ze != 0 {
		goto cI
	}
	Fn2144(m, ab)
	a = m.M
cI:
	zf = bw + 1
	KY = *(*int32)(unsafe.Add(a, uint32(gH)))
	if KY == -1 {
		mj = zf
		mk = dR
		ml = bw
		mm = ce
		mn = gK
		bw = mj
		yv = mk
		gK = ml
		gL = mm
		yw = mn
		goto mR
	}
	zz = zf
	zA = ce
	zB = gK
	goto cD
nf:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	KT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if KT == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ce
	KU = *(*int32)(unsafe.Add(a, uint32(b)+216))
	KV = *(*int32)(unsafe.Add(a, uint32(b)+212))
	KW = *(*int32)(unsafe.Add(a, uint32(b)+208))
	yY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < yY {
		goto cJ
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = yZ
	if yZ != 0 {
		goto cJ
	}
	Fn2144(m, ab)
	a = m.M
cJ:
	dU = b + 220
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	cf = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	if cf == 0 {
		goto cK
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	y1 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if uint32(y1) < uint32(dV) {
		goto ng
	}
	y2 = dV
nh:
	dW = y1 - y2
	mA = dV - dW
	if uint32(mA) < uint32(cf) {
		goto ni
	}
	mB = dW + cf
nj:
	if mB == dW {
		goto nk
	}
	mC = y0 + dW<<2
	y3 = mB - dW
nl:
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	y4 = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < y4 {
		goto cL
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = y5
	if y5 != 0 {
		goto cL
	}
	Fn2144(m, mD)
	a = m.M
cL:
	y6 = y3 + -1
	if y6 != 0 {
		mC = mC + 4
		y3 = y6
		goto nl
	}
nk:
	if uint32(cf) <= uint32(mA) {
		goto cK
	}
	y7 = cf - mA
	if uint32(cf) < uint32(y7) {
		goto nm
	}
	y8 = y7
nn:
	mE = y0
	y9 = y8
no:
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	za = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < za {
		goto cM
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = zb
	if zb != 0 {
		goto cM
	}
	Fn2144(m, mF)
	a = m.M
cM:
	zc = y9 + -1
	if zc != 0 {
		mE = mE + 4
		y9 = zc
		goto no
	}
cK:
	if dV == 0 {
		goto np
	}
	KX = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	Fn12725(m, KX)
	a = m.M
np:
	d6 = KU
	d7 = KV
	d8 = KW
	goto k
nq:
	if ag == 0 {
		goto B
	}
	goto aa
nc:
	Fn9637(m, b+240)
	a = m.M
	if ag != 0 {
		goto aa
	}
	goto B
nb:
	KB = *(*int32)(unsafe.Add(a, uint32(b)+244))
	yH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	KC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(dT) <= uint32(KC-gO) {
		goto nr
	}
	gP = b + 20
	KD = m.G0
	bx = KD - 16
	m.G0 = bx
	mq = dT + gO
	if uint32(dT) <= uint32(mq) {
		goto ns
	}
	yI = 0
	Fn8633(m, yI, yI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
na:
	gM = b + 352
	dS = b + 208
	Kp = *(*int32)(unsafe.Add(a, uint32(b)+244))
	mp = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	Kq = *(*int32)(unsafe.Add(a, uint32(dS)))
	if mp != Kq {
		goto nt
	}
	Fn8791(m, dS)
	a = m.M
nt:
	yC = 1
	yD = mp + yC
	*(*int32)(unsafe.Add(a, uint32(dS)+8)) = yD
	Kr = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	*(*int32)(unsafe.Add(a, uint32(Kr+mp<<2))) = Kp
	if ei != yC {
		goto nu
	}
	if uint32(bH) < uint32(yD) {
		goto nv
	}
nu:
	*(*int32)(unsafe.Add(a, uint32(gM))) = -1
nw:
	yG = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if yG == -1 {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ce
	OS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = OS
	OT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = OT
	OU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = OU
	Kv = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Kw = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Kx = *(*int32)(unsafe.Add(a, uint32(b)+364))
	zg = Kx
	zh = yG
	zi = Kw
	zj = Kv
	goto nd
m5:
	Fn8672(m, 19631636, 43, 19577992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m6:
	yy = 0
	goto m7
m8:
	yA = 0
	goto m9
nv:
	gN = Fn12722(m, 5)
	a = m.M
	if gN == 0 {
		goto nx
	}
	Ks = 0
	Kt = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(gN)+4)) = uint8(Kt)
	Ku = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(gN))) = Ku
	Q = Fn12722(m, 72)
	a = m.M
	if Q == Ks {
		goto ny
	}
	yE = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < yE {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(mi))) = yE + 1
nz:
	yF = -1
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = yF
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = bH
	*(*int64)(unsafe.Add(a, uint32(Q)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = gN
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = mi
	*(*int32)(unsafe.Add(a, uint32(Q))) = yF
	*(*int32)(unsafe.Add(a, uint32(gM)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(gM)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(gM))) = 4294967296
	goto nw
ny:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nx:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	if KB != 0 {
		Fn12726(m, yH)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = yX
	if ag == 0 {
		goto B
	}
	goto aa
cO:
	yM = 72
	A8 = base.I64_extend_i32_u(gK)
	mv = yH
	yN = mu
	mw = yL + mu*yM
	yO = dT * yM
nA:
	base.MemoryCopy(m, b+352, mv, int32(72))
	yP = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if yP == -1 {
		goto nB
	}
	mx = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if mx != yP {
		goto cP
	}
	KM = m.G0
	by = KM - 16
	m.G0 = by
	my = 4
	yQ = *(*int32)(unsafe.Add(a, uint32(gJ)))
	KN = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	yR = yQ << 1
	if uint32(my) < uint32(yR) {
		goto nC
	}
	mz = my
nD:
	Fn8635(m, by+my, yQ, KN, mz, 8, 16)
	a = m.M
	KO = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if KO != 1 {
		goto nE
	}
	KP = *(*int32)(unsafe.Add(a, uint32(by)+8))
	KQ = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Fn8633(m, KP, KQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nr:
	if dT == 0 {
		yX = gO
		goto cN
	}
	KL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mu = gO
	yL = KL
	goto cO
nF:
	KJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	KK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mu = KK
	yL = KJ
	goto cO
ns:
	mr = 4
	yJ = *(*int32)(unsafe.Add(a, uint32(gP)))
	KE = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	yK = yJ << 1
	if uint32(mq) < uint32(yK) {
		goto nG
	}
	ms = mq
nH:
	if uint32(ms) < uint32(mr) {
		goto nI
	}
	mt = ms
nJ:
	Fn8635(m, bx+mr, yJ, KE, mt, 8, 72)
	a = m.M
	KF = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if KF != 1 {
		goto nK
	}
	KG = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	KH = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	Fn8633(m, KG, KH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nG:
	ms = yK
	goto nH
nI:
	mt = mr
	goto nJ
nK:
	KI = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(gP))) = mt
	*(*int32)(unsafe.Add(a, uint32(gP)+4)) = KI
	m.G0 = bx + 16
	goto nF
nL:
	yX = yV
	goto cN
cQ:
	gR = 72
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = yT
	yU = b + 280
	base.MemoryCopy(m, yU, b+352, gR)
	base.MemoryCopy(m, mw, yU, gR)
	yV = yN + 1
	yW = yO + -72
	if yW != 0 {
		mv = mv + gR
		yN = yV
		mw = mw + gR
		yO = yW
		goto nA
	}
	goto nL
nB:
	gQ = Fn12723(m, 48)
	a = m.M
	if gQ == 0 {
		goto nf
	}
	*(*int64)(unsafe.Add(a, uint32(gQ)+8)) = A8
	*(*int32)(unsafe.Add(a, uint32(gQ))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 3
	yT = 1
	goto cQ
cP:
	KS = *(*int32)(unsafe.Add(a, uint32(b)+412))
	yS = KS + mx<<4
	*(*int64)(unsafe.Add(a, uint32(yS)+8)) = A8
	*(*int32)(unsafe.Add(a, uint32(yS))) = 2
	yT = mx + 1
	goto cQ
nC:
	mz = yR
	goto nD
nE:
	KR = *(*int32)(unsafe.Add(a, uint32(by)+8))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = mz
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = KR
	m.G0 = by + 16
	goto cP
ng:
	y2 = 0
	goto nh
ni:
	mB = dV
	goto nj
nm:
	y8 = 0
	goto nn
mU:
	zo = 0
	goto mV
mW:
	mH = dY
	goto mX
m0:
	zu = 0
	goto m1
mt:
	d3 = b + 280
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	ci = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	if ci == 0 {
		goto cR
	}
	zR = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	zS = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	if uint32(zS) < uint32(d4) {
		goto nM
	}
	zT = d4
nN:
	d5 = zS - zT
	mS = d4 - d5
	if uint32(mS) < uint32(ci) {
		goto nO
	}
	mT = d5 + ci
nP:
	if mT == d5 {
		goto nQ
	}
	mU = zR + d5<<2
	zU = mT - d5
nR:
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	zV = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < zV {
		goto cS
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(mV))) = zW
	if zW != 0 {
		goto cS
	}
	Fn2144(m, mV)
	a = m.M
cS:
	zX = zU + -1
	if zX != 0 {
		mU = mU + 4
		zU = zX
		goto nR
	}
nQ:
	if uint32(ci) <= uint32(mS) {
		goto cR
	}
	zY = ci - mS
	if uint32(ci) < uint32(zY) {
		goto nS
	}
	zZ = zY
nT:
	mW = zR
	z0 = zZ
nU:
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	z1 = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < z1 {
		goto cT
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = z2
	if z2 != 0 {
		goto cT
	}
	Fn2144(m, mX)
	a = m.M
cT:
	z3 = z0 + -1
	if z3 != 0 {
		mW = mW + 4
		z0 = z3
		goto nU
	}
cR:
	if d4 == 0 {
		goto nV
	}
	K4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	Fn12725(m, K4)
	a = m.M
nV:
	goto d
mu:
	zG = 0
	goto mv
mw:
	mN = d1
	goto mx
mA:
	zM = 0
	goto mB
nM:
	zT = 0
	goto nN
nO:
	mT = d4
	goto nP
nS:
	zZ = 0
	goto nT
dC:
	z8 = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < z8 {
		goto H
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = z9
	if z9 != 0 {
		goto H
	}
	Fn2144(m, gS)
	a = m.M
	goto H
dv:
	gW = mZ
	gX = m0
	gY = m1
	ac = j
	gZ = m2
	g0 = -1
	g1 = m3
	g2 = m4
	goto q
dy:
	Aj = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < Aj {
		goto G
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = Ak
	if Ak != 0 {
		goto G
	}
	Fn2144(m, gV)
	a = m.M
	goto G
do:
	Lm = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if Lm != 1 {
		goto nW
	}
	Am = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if uint32(y) < uint32(Am) {
		goto nX
	}
nW:
	Ln = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if Ln != 0 {
		goto cU
	}
nY:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = ad
	Ay = c + 352
	ne = c + 280
	Az = 19580372
	LA = m.G0
	ae = LA - 48
	m.G0 = ae
	LB = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(ne)+8))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ea
	ng = Fn2567(m, ea)
	a = m.M
	if ng == 0 {
		goto nZ
	}
	if ea == 0 {
		goto n0
	}
	AA = ea << 2
	nh = AA
	ni = ng + 16
	g5 = 0
	nj = nf
n1:
	if nh != 0 {
		goto n2
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = g5
	AD = g5
n3:
	if ea != AD {
		goto n4
	}
n0:
	AE = 0
	*(*int32)(unsafe.Add(a, uint32(Ay))) = AE
	*(*int32)(unsafe.Add(a, uint32(Ay)+4)) = ng
	if LB == AE {
		goto n5
	}
	Fn12725(m, nf)
	a = m.M
n5:
	m.G0 = ae + 48
	LE = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if LE == 0 {
		goto n6
	}
	A9 = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = A9
	Ba = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = Ba
	Bb = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = Bb
	Bc = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = Bc
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = Bc
	Pk = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = Pk
	*(*int64)(unsafe.Add(a, uint32(c)+364)) = Bb
	Pl = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = Pl
	*(*int64)(unsafe.Add(a, uint32(c)+372)) = Ba
	Pm = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = Pm
	*(*int64)(unsafe.Add(a, uint32(c)+380)) = A9
	Pn = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = Pn
	LF = *(*int32)(unsafe.Add(a, uint32(c)+384))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = LF
	g7 = c
	goto ai
cU:
	Lx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Lx
	Pj = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = Pj
	At = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = At
	if y == At {
		goto n7
	}
	nd = U
	Au = y
n8:
	g4 = *(*int32)(unsafe.Add(a, uint32(nd)))
	Ly = 0
	Lz = *(*int32)(unsafe.Add(a, _consts[10]))
	if Ly < Lz {
		goto n9
	}
	Fn8601(m, g4)
	a = m.M
ab:
	Ax = Au + -1
	if Ax != 0 {
		nd = nd + 4
		Au = Ax
		goto n8
	}
n7:
	if ad == 0 {
		eb = c
		goto o
	}
	Fn12726(m, U)
	a = m.M
	eb = c
	goto o
nX:
	m7 = c + 84
	d9 = 5
	m8 = Fn12722(m, d9)
	a = m.M
	if m8 == 0 {
		goto oa
	}
	*(*int32)(unsafe.Add(a, uint32(m7)+4)) = m8
	*(*int32)(unsafe.Add(a, uint32(m7))) = d9
	base.MemoryCopy(m, m8, int32(19577863), d9)
	*(*int32)(unsafe.Add(a, uint32(m7)+8)) = d9
	m9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	An = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < An {
		goto ob
	}
	*(*int32)(unsafe.Add(a, uint32(m9))) = An + 1
ob:
	na = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Lo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if na != Lo {
		goto cV
	}
	g3 = c + 20
	Lp = m.G0
	bz = Lp - 16
	m.G0 = bz
	nb = 4
	Ao = *(*int32)(unsafe.Add(a, uint32(g3)))
	Lq = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	Ap = Ao << 1
	if uint32(nb) < uint32(Ap) {
		goto oc
	}
	nc = nb
od:
	Fn8635(m, bz+nb, Ao, Lq, nc, 8, 72)
	a = m.M
	Lr = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if Lr != 1 {
		goto oe
	}
	Ls = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	Lt = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	Fn8633(m, Ls, Lt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oa:
	Fn8633(m, 1, d9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	Lv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = Lv + na*72
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = -2147483623
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = m9
	Aq = -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Aq
	Pi = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(aE)+20)) = Pi
	Lw = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = Lw
	*(*int32)(unsafe.Add(a, uint32(aE)+56)) = Aq
	*(*int32)(unsafe.Add(a, uint32(aE)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(aE)+36)) = Am
	Ar = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+32)) = Ar
	As = na + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = As
	if As == Ar {
		goto nY
	}
	goto cU
oc:
	nc = Ap
	goto od
oe:
	Lu = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(g3))) = nc
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = Lu
	m.G0 = bz + 16
	goto cV
n9:
	Av = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < Av {
		goto ab
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = Aw
	if Aw != 0 {
		goto ab
	}
	Fn2144(m, g4)
	a = m.M
	goto ab
n4:
	Fn8840(m, ae, ae+4, 19579554, 223, Az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nZ:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
of:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = nk
	if nl == nf+AA {
		AD = nk
		goto n3
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	LD = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = LD
	Fn8859(m, ae+8)
	a = m.M
	Fn8594(m, 19579444, 221, Az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n2:
	LC = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = LC
	AB = 4
	nk = g5 + 1
	nl = nj + AB
	AC = nh + -4
	if AC != 0 {
		nh = AC
		ni = ni + AB
		g5 = nk
		nj = nl
		goto n1
	}
	goto of
n6:
	LG = *(*int32)(unsafe.Add(a, uint32(c)+356))
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = LG
	nm = c + 20
	AF = *(*int32)(unsafe.Add(a, uint32(nm)+4))
	AG = *(*int32)(unsafe.Add(a, uint32(nm)+8))
	if AG == 0 {
		goto og
	}
	AH = AG
	bA = AF
oh:
	Fn9357(m, bA+16)
	a = m.M
	AI = bA + 56
	LH = *(*int32)(unsafe.Add(a, uint32(AI)))
	if LH == -1 {
		goto oi
	}
	Fn9358(m, AI)
	a = m.M
oi:
	LI = *(*int32)(unsafe.Add(a, uint32(bA)))
	if LI != -1 {
		goto oj
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	LJ = 0
	LK = *(*int32)(unsafe.Add(a, _consts[10]))
	if LJ < LK {
		goto ok
	}
	Fn8601(m, g6)
	a = m.M
C:
	AL = AH + -1
	if AL != 0 {
		AH = AL
		bA = bA + 72
		goto oh
	}
og:
	LL = *(*int32)(unsafe.Add(a, uint32(nm)))
	if LL == 0 {
		goto ol
	}
	Fn12725(m, AF)
	a = m.M
ol:
	eb = c
	goto o
oj:
	Fn9645(m, bA)
	a = m.M
	goto C
ok:
	AJ = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < AJ {
		goto C
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = AK
	if AK != 0 {
		goto C
	}
	Fn2144(m, g6)
	a = m.M
	goto C
ds:
	Fn9645(m, bB)
	a = m.M
	goto p
dt:
	AQ = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < AQ {
		goto p
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = AR
	if AR != 0 {
		goto p
	}
	Fn2144(m, g8)
	a = m.M
	goto p
}
func Fn11517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cq, lt, cr, dE, f9, ga, gb, bO, lu, lv, gc, lw, lx, ly, dF, lz int32
	var gd, lA, dG, lB, ge, lC, ah, lD, gf, dH, dI, dJ, gg, cs, lE, lF int32
	var gh, gi, e, dK, gj, gk, E, ct, dL, i, bP, dM, b1, cu, cv, gl int32
	var gm, N, cw, gn, gp, lG, gq, lH, lI, lJ, lK, h, gr, O, ai, b2 int32
	var lL, dN, lM, lN, a4, dO, gs, lO, gt, dP, lP, lQ, lR, lS, lT, gu int32
	var gv, dQ, gw, dR, gx, gy, P, gz, H, a5, gA, gB, lU, dS, a6, lV int32
	var lW, gC, Q, cx, lX, gD, cy, b3, lY, lZ, l6, gE, l7, l8, gF, l9 int32
	var Y, ma, mb, aj, bQ, mc, a7, dT, a8, md, l, me, mf, mg, ak, mh int32
	var mi, mj, al, mk, ml, gG, mm, mn, mo, mp, mq, am, mr, gH, ms, mt int32
	var mu, mv, mw, an, mx, my, mz, gI, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, gJ, mJ, mK, mL, mM, mN, mO, mP, mQ, I, dU, Z, b4, cz, dV int32
	var gK, gL, mR, mS, dW, gM, gN, mT, gO, mU, mV, mW, gP, mX, a9, mY int32
	var mZ, m0, ao, m1, m2, m3, ap, gQ, dX, gR, m4, dY, m5, m6, ba, dZ int32
	var gS, m7, gT, d0, m8, m9, na, nb, nc, d1, gU, gV, d2, gW, gX, cA int32
	var d3, nd, d4, ne, bb, d5, gY, d6, gZ, nf, g0, d7, d8, ng, nh, ni int32
	var nj, nk, b5, g1, g2, g3, d9, g4, g5, cB, g6, ea, nl, g7, g8, cC int32
	var b6, R, g9, ha, nm, cD, nn, no, eb, np, hb, hc, nq, nr, ec, ns int32
	var nt, bc, ed, hd, nu, he, ee, nv, nw, nx, ny, nz, hf, nA, aq, hg int32
	var nB, ar, nC, cE, nD, q, nE, as, nF, at, nG, au, nH, av, nI, aw int32
	var f, hh, hi, hj, nJ, ax, nK, ay, hk, cF, nL, r, bd, bR, hl, hm int32
	var hn, ef, b, cG, b7, j, eg, eh, d, G, ei, ej, ek, cH, b8, el int32
	var F, c, bS, ho, B, A, em, bT, hp, en, eo, be, hq, ep, nM, aa int32
	var nN, nO, az, hr, eq, nP, hs, bU, nQ, bf, bg, bh, cI, nR, s, bV int32
	var nS, bi, er, bj, cJ, nT, t, nU, nV, nW, es, b9, nX, ht, nY, bW int32
	var nZ, bk, bl, bm, n0, n1, et, n2, n3, bn, eu, hu, n4, hv, ev, n5 int32
	var n6, n7, n8, n9, hw, hx, ew, hy, ex, hz, hA, hB, oa, ey, bo, ob int32
	var oc, hC, S, cK, od, hD, cL, ca, oe, of, og, hE, oh, oi, hF, oj int32
	var ab, ok, ol, aA, bX, om, bp, ez, bq, on, n, oo, op, oq, or, os int32
	var ot, ou, aB, ov, ow, hG, ox, oy, oz, hH, oA, oB, oC, oD, oE, oF int32
	var oG, hI, oH, oI, oJ, oK, oL, oM, oN, oO, oP, hJ, oQ, oR, oS, oT int32
	var oU, oV, oW, oX, J, eA, ac, cb, cM, eB, hK, hL, oY, oZ, eC, hM int32
	var hN, o0, hO, o1, o2, o3, hP, o4, br, o5, o6, o7, aC, hQ, eD, hR int32
	var o8, eE, o9, pa, bs, eF, hS, pb, hT, eG, pc, pd, pe, pf, pg, eH int32
	var hU, hV, eI, hW, hX, cN, eJ, ph, eK, pi, bt, eL, hY, eM, hZ, pj int32
	var h0, eN, eO, pk, pl, pm, pn, po, cc, h1, h2, h3, eP, h4, h5, cO int32
	var h6, eQ, pp, h7, h8, cP, cd, T, h9, ia, pq, cQ, pr, ps, eR, pt int32
	var ib, ic, pu, pv, eS, pw, px, bu, eT, id, py, ie, eU, pz, pA, pB int32
	var pC, pD, ig, pE, aD, ih, pF, aE, pG, cR, pH, u, pI, aF, pJ, pK int32
	var pL, aG, g, ii, ij, ik, pM, aH, pN, aI, il, cS, pO, v, pP, aJ int32
	var im, pQ, pR, aK, pS, eV, pT, pU, bv, eW, in, pV, io, eX, pW, pX int32
	var pY, pZ, p0, ip, iq, eY, ir, eZ, is, it, iu, p1, e0, bw, p2, p3 int32
	var iv, U, cT, p4, iw, cU, ce, p5, p6, p7, ix, p8, p9, iy, qa, ad int32
	var qb, qc, aL, bY, qd, bx, e1, by, qe, C, qf, qg, qh, qi, qj, aM int32
	var qk, ql, iz, qm, qn, qo, iA, qp, qq, qr, qs, qt, qu, qv, qw, qx int32
	var qy, qz, qA, iB, qB, qC, qD, qE, qF, qG, qH, qI, K, e2, ae, cf int32
	var cV, e3, iC, iD, qJ, qK, e4, iE, iF, qL, iG, qM, qN, qO, iH, qP int32
	var bz, qQ, qR, qS, qT, qU, aN, iI, e5, iJ, qV, e6, qW, qX, bA, e7 int32
	var iK, qY, iL, e8, qZ, q0, q1, q2, q3, e9, iM, iN, fa, iO, iP, cW int32
	var fb, q4, fc, q5, bB, fd, iQ, fe, iR, q6, iS, ff, fg, q7, q8, q9 int32
	var ra, rb, cg, iT, iU, iV, fh, iW, iX, cX, iY, fi, rc, iZ, i0, cY int32
	var ch, V, i1, i2, rd, cZ, re, rf, fj, rg, i3, i4, rh, ri, fk, rj int32
	var rk, bC, fl, i5, rl, i6, fm, rm, rn, ro, rp, rq, i7, rr, aO, i8 int32
	var rs, aP, rt, c0, ru, w, rv, aQ, rw, aR, o, i9, ja, jb, rx, aS int32
	var ry, aT, jc, rz, jd, rA, bZ, rB, bD, bE, bF, rC, rD, fn, rE, rF int32
	var bG, fo, je, rG, jf, fp, rH, rI, rJ, rK, rL, jg, jh, fq, ji, fr int32
	var jj, jk, jl, rM, fs, bH, rN, rO, jm, W, c1, rP, jn, c2, ci, rQ int32
	var rR, rS, jo, rT, rU, jp, rV, af, rW, rX, aU, b0, rY, bI, ft, bJ int32
	var rZ, D, r0, r1, r2, r3, r4, aV, r5, r6, jq, r7, r8, r9, jr, sa int32
	var sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, js, sm, sn, so, sp int32
	var sq, sr, ss, st, L, fu, ag, cj, c3, fv, jt, ju, su, sv, fw, jv int32
	var jw, sw, jx, sx, sy, sz, jy, sA, bK, sB, sC, sD, sE, sF, aW, jz int32
	var fx, jA, sG, fy, sH, sI, bL, fz, jB, sJ, jC, fA, sK, sL, sM, sN int32
	var sO, fB, jD, jE, fC, jF, jG, c4, fD, sP, fE, sQ, bM, fF, jH, fG int32
	var jI, sR, jJ, fH, fI, sS, sT, sU, sV, sW, ck, jK, jL, jM, fJ, jN int32
	var jO, c5, jP, fK, sX, jQ, jR, c6, cl, X, jS, jT, sY, c7, sZ, s0 int32
	var fL, s1, jU, jV, s2, s3, fM, s4, s5, bN, fN, jW, s6, jX, fO, s7 int32
	var s8, s9, ta, tb, jY, tc, aX, jZ, td, aY, te, c8, tf, x, tg, aZ int32
	var th, a0, p, j0, j1, j2, ti, a1, tj, a2, j3, cm, c9, da, db, cn int32
	var dc, dd, de, df, dg, dh, di, dj, dk, co, dl, dm, j4, dn, cp, j5 int32
	var j6, j7, fP, j8, j9, ka, kb, kc, kd, ke, kf, kg, fQ, kh, ki, kj int32
	var fR, fS, fT, fU, k, fV, fW, fX, do, fY, dp, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, dq, f8, kk, tk, tl, tm, tn, to, tp, tq, tr, ts int32
	var tt, dr, tu, y, ds, dt, tv, z, a3 int32
	var kl, km, kn, ko, kp, kq, kr, ks, kt, ku, du, kv, kw, kx, ky, kz int64
	var kA, kB, kC, kD, dv, kE, kF, kG, dw, kH, kI, dx, kJ, kK, kL, kM int64
	var kN, kO, kP, kQ, dy, kR, kS, kT, kU, kV, kW, dz, kX, kY, kZ, k0 int64
	var k1, k2, k3, k4, k5, k6, dA, k7, k8, k9, la, lb, lc, ld, le, lf int64
	var lg, lh, li, dB, lj, lk, ll, lm, ln, lo, tw, tx, ty, tz, tA, tB int64
	var dC, lp, lq, dD, lr, ls int64
	cq = 0
	lt = m.G0
	cr = lt - 272
	m.G0 = cr
	*(*int32)(unsafe.Add(a, uint32(l2)+104)) = l5
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = cq
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cq
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cq
	dE = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(f9) < uint32(dE) {
		goto af
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if ga == -1 {
		goto ag
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	lu = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch lu {
	default:
	case 1:
		goto ah
	case 2:
		goto ai
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bO)+304))
	lz = *(*int32)(unsafe.Add(a, uint32(bO)+308))
	if dF != lz {
		goto aj
	}
	dH = dF
	dI = 0
	dJ = 1
t:
	gg = 2
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = cs
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	lF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gh = l0
	gi = cs
	e = l2
	dK = cs
	gj = l4
	gk = l5
	E = cr
	ct = dE
	dL = f9
	i = ga
	bP = bO
	dM = dH
	b1 = dI
	cu = dJ
	cv = base.B2i32(gb != gg) & base.B2i32(gb&1 == cs)
	gl = l5 << (uint(gg) % 32)
	gm = lE
	N = lF
	cw = dE
	gn = cq
ak:
	if gi != 0 {
		goto u
	}
	if cu&base.B2i32(uint32(ct) < uint32(cw)) != 0 {
		a3 = E
		goto j
	}
	gp = 0
	if cv|base.B2i32(dK == gp) == gp {
		a3 = E
		goto j
	}
	if b1 == 0 {
		goto u
	}
	lG = *(*int32)(unsafe.Add(a, uint32(b1)))
	gq = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(gq)+20))
	m.T0[lI].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, E+16, lG+(lH+-1)&-8+8, N, i, cw, dL)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if lJ != 1 {
		a3 = E
		goto j
	}
	lK = *(*int32)(unsafe.Add(a, uint32(E)+20))
	h = lK
al:
	if cu&base.B2i32(h != ct) != 0 {
		goto s
	}
	gr = 0
	if cv|base.B2i32(dK == gr) == gr {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+104))
	b2 = O - ai
	if uint32(O) < uint32(ai) {
		goto am
	}
	lL = *(*int32)(unsafe.Add(a, uint32(e)+92))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(e)))
	if dN != lM {
		goto v
	}
	lN = m.G0
	a4 = lN - 16
	m.G0 = a4
	dO = 4
	gs = *(*int32)(unsafe.Add(a, uint32(e)))
	lO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gt = gs << 1
	if uint32(dO) < uint32(gt) {
		goto an
	}
	dP = dO
ao:
	Fn11529(m, a4+dO, gs, lO, dP, 4, 12)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if lP != 1 {
		goto ap
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn8633(m, lQ, lR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = a3 + 272
	return
w:
	dH = gf
	dI = 0
	dJ = 1
	goto t
ag:
	lC = m.G0
	ah = lC - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = 93
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 19771308
	lD = 1
	*(*uint16)(unsafe.Add(a, uint32(ah)+28)) = uint16(lD)
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = 19771356
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = ah + 12
	Fn11145(m, ah+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	a3 = cr
	goto j
aj:
	gd = 0
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if lA == 255 {
		goto aq
	}
	dG = l1 + 4
ar:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+12)))
	if lB == 2 {
		goto as
	}
	ge = dG
at:
	dH = dF
	dI = ge
	dJ = gd
	goto t
au:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	a3 = cr
	goto j
ai:
	gc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(bO)+348))
	if uint32(lw) <= uint32(gc) {
		goto au
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bO)+344))
	ly = *(*int32)(unsafe.Add(a, uint32(lx+gc<<2)))
	gf = ly
	goto w
ah:
	lv = *(*int32)(unsafe.Add(a, uint32(bO)+304))
	gf = lv
	goto w
aq:
	dG = 19770560
	goto ar
as:
	ge = gd
	goto at
av:
	ds = 0
	dt = 19772956
	tv = m.G0
	z = tv - 32
	m.G0 = z
	if uint32(bR) < uint32(ds) {
		goto aw
	}
	if uint32(bR) < uint32(bd) {
		goto ax
	}
	dD = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ds) <= uint32(bd) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bd
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dD | base.I64_extend_i32_u(z+12)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = dD | base.I64_extend_i32_u(z+8)
	Fn8594(m, 16778123, z+16, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dr = 19772876
	tu = m.G0
	y = tu - 32
	m.G0 = y
	if uint32(bZ) < uint32(bD) {
		goto aA
	}
	if uint32(bZ) < uint32(bF) {
		goto aB
	}
	dC = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bD) <= uint32(bF) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bF
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dC | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dC | base.I64_extend_i32_u(y+8)
	Fn8594(m, 16778123, y+16, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h = cw
	goto al
s:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(bR) < uint32(bd) {
		goto av
	}
	hl = 2
	hm = h + 1
	hn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ef = gh
	b = e
	cG = gj
	b7 = gk
	j = E
	eg = ct
	eh = dL
	d = i
	G = bP
	ei = dM
	ej = b1
	ek = cu
	cH = cv
	b8 = gl
	el = gm
	F = N
	c = hm
	bS = h
	ho = hn + bd<<(uint(hl)%32)
	B = N + hm
	A = N + h
	em = hn
	bT = h + hl
	hp = 0
	en = gn
aD:
	if em == ho {
		cm = ef
		c9 = b
		da = cG
		db = b7
		cn = j
		dc = eg
		dd = eh
		de = d
		df = G
		dg = ei
		dh = ej
		di = ek
		dj = cH
		dk = b8
		co = el
		dl = F
		dm = c
		j4 = bS
		dn = en
		goto aE
	}
	eo = em
aF:
	be = *(*int32)(unsafe.Add(a, uint32(eo)))
	hq = *(*int32)(unsafe.Add(a, uint32(G)+336))
	if uint32(hq) <= uint32(be) {
		goto aG
	}
	ep = eo + 4
	nM = *(*int32)(unsafe.Add(a, uint32(G)+332))
	aa = nM + be*20
	nN = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch nN {
	default:
	case 1:
		goto aH
	case 2:
		goto aI
	case 3, 4, 5, 6, 7:
		goto i
	case 8:
		goto aJ
	}
	if uint32(bS) < uint32(d) {
		goto aK
	}
i:
	if ep != ho {
		eo = ep
		goto aF
	}
	cm = ef
	c9 = b
	da = cG
	db = b7
	cn = j
	dc = eg
	dd = eh
	de = d
	df = G
	dg = ei
	dh = ej
	di = ek
	dj = cH
	dk = b8
	co = el
	dl = F
	dm = c
	j4 = bS
	dn = en
aE:
	if hp&1 == 0 {
		goto aL
	}
	cp = cm
	j5 = c9
	j6 = da
	j7 = db
	fP = cn
	j8 = dc
	j9 = dd
	ka = de
	kb = df
	kc = dg
	kd = dh
	ke = di
	kf = dj
	kg = dk
	fQ = co
	kh = dl
	ki = dm
	kj = j4
	fR = dn
aM:
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = kj
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = fR
	fS = 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = fS
	if fQ&fS != 0 {
		a3 = fP
		goto j
	}
	fU = cp
	k = j5
	fV = fS
	fW = j6
	fX = j7
	do = fP
	fY = j8
	dp = j9
	fZ = ka
	f0 = kb
	f1 = kc
	f2 = kd
	f3 = ke
	f4 = kf
	f5 = kg
	f6 = fQ
	f7 = kh
	dq = ki
	f8 = fR
x:
	tw = *(*int64)(unsafe.Add(a, uint32(k)+12))
	tx = *(*int64)(unsafe.Add(a, uint32(k)+60))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = tx
	*(*int64)(unsafe.Add(a, uint32(k)+60)) = tw
	ty = *(*int64)(unsafe.Add(a, uint32(k)+20))
	tz = *(*int64)(unsafe.Add(a, uint32(k)+68))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = tz
	*(*int64)(unsafe.Add(a, uint32(k)+68)) = ty
	tA = *(*int64)(unsafe.Add(a, uint32(k)+28))
	tB = *(*int64)(unsafe.Add(a, uint32(k)+76))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = tB
	*(*int64)(unsafe.Add(a, uint32(k)+76)) = tA
	kk = *(*int32)(unsafe.Add(a, uint32(k)+84))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = kk
	tk = *(*int32)(unsafe.Add(a, uint32(k)+88))
	tl = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = tl
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = tk
	tm = *(*int32)(unsafe.Add(a, uint32(k)+92))
	tn = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = tn
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = tm
	to = *(*int32)(unsafe.Add(a, uint32(k)+96))
	tp = *(*int32)(unsafe.Add(a, uint32(k)+48))
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = tp
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = to
	tq = *(*int32)(unsafe.Add(a, uint32(k)+100))
	tr = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = tr
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = tq
	ts = *(*int32)(unsafe.Add(a, uint32(k)+104))
	tt = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = tt
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = ts
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = 0
	if uint32(dp) < uint32(dq) {
		a3 = do
		goto j
	}
	gh = fU
	gi = kk
	e = k
	dK = fV
	gj = fW
	gk = fX
	E = do
	ct = fY
	dL = dp
	i = fZ
	bP = f0
	dM = f1
	b1 = f2
	cu = f3
	cv = f4
	gl = f5
	gm = f6
	N = f7
	cw = dq
	gn = f8
	goto ak
am:
	cF = 19772808
	nL = m.G0
	r = nL - 32
	m.G0 = r
	if uint32(O) < uint32(b2) {
		goto aN
	}
	if uint32(O) < uint32(O) {
		goto aO
	}
	dv = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(b2) <= uint32(O) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dv | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dv | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778123, r+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gu = lT + dN*12
	*(*int32)(unsafe.Add(a, uint32(gu)+4)) = dM
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(gu))) = gv
	dQ = dN + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dQ
	if dQ == gv {
		goto s
	}
	gw = 2
	dR = lL + b2<<(uint(gw)%32)
	gx = ai << (uint(gw) % 32)
	gy = h + 1
	P = N + h
	gz = -1
	H = h + gz
	a5 = N + H
	gA = dQ
aQ:
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gB
	lU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dS = lU + gB*12
	a6 = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(dS)))
	if lV != 1 {
		goto aR
	}
	if uint32(ai) <= uint32(a6) {
		goto aS
	}
	lW = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	*(*int32)(unsafe.Add(a, uint32(dR+a6<<2))) = lW
c:
	hk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hk == 0 {
		goto s
	}
	gA = hk
	goto aQ
an:
	dP = gt
	goto ao
ap:
	lS = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = dP
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = lS
	m.G0 = a4 + 16
	goto v
aS:
	nK = m.G0
	ay = nK - 32
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = a6
	kD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = kD | base.I64_extend_i32_u(ay+8)
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = kD | base.I64_extend_i32_u(ay+12)
	Fn8594(m, 16778292, ay+16, 19771372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a6
	gC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(gC) <= uint32(a6) {
		hi = gC
		hj = a6
		goto y
	}
	Q = a6
aT:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	lX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	gD = Q << 2
	cy = *(*int32)(unsafe.Add(a, uint32(lX+gD)))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if uint32(b3) <= uint32(cy) {
		goto aU
	}
	if uint32(cx) <= uint32(cy) {
		goto aV
	}
	lY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY+cy<<2)))
	if lZ == Q {
		goto c
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b3
	if uint32(cx) <= uint32(b3) {
		goto aW
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l6+b3<<2))) = Q
	gE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(gE) <= uint32(Q) {
		goto aX
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(l7+gD))) = b3
	l8 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l8 + 1
	gF = *(*int32)(unsafe.Add(a, uint32(bP)+336))
	if uint32(gF) <= uint32(Q) {
		goto aY
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(bP)+332))
	Y = l9 + Q*20
	ma = *(*int32)(unsafe.Add(a, uint32(Y)))
	switch ma {
	default:
	case 3:
		goto aZ
	case 4:
		goto a0
	case 5:
		goto a1
	case 6:
		goto a2
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	mc = *(*int32)(unsafe.Add(a, uint32(e)+52))
	a7 = mc * Q
	dT = *(*int32)(unsafe.Add(a, uint32(e)+56))
	a8 = a7 + dT
	if uint32(a8) < uint32(a7) {
		goto z
	}
	if uint32(bQ) < uint32(a8) {
		goto z
	}
	if dT != ai {
		goto a3
	}
	if gx == 0 {
		goto c
	}
	md = *(*int32)(unsafe.Add(a, uint32(e)+44))
	base.MemoryCopy(m, md+a7<<2, dR, gx)
	goto c
y:
	nJ = m.G0
	ax = nJ - 32
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = hi
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = hj
	kC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = kC | base.I64_extend_i32_u(ax+8)
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = kC | base.I64_extend_i32_u(ax+12)
	Fn8594(m, 16778292, ax+16, 19773020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	hi = hh
	hj = f
	goto y
a:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = f
	hh = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(f) < uint32(hh) {
		Q = f
		goto aT
	}
	goto a4
aX:
	nI = m.G0
	aw = nI - 32
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = gE
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = Q
	kB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = kB | base.I64_extend_i32_u(aw+8)
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = kB | base.I64_extend_i32_u(aw+12)
	Fn8594(m, 16778292, aw+16, 19772988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	nH = m.G0
	av = nH - 32
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = H
	kA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = kA | base.I64_extend_i32_u(av+8)
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = kA | base.I64_extend_i32_u(av+12)
	Fn8594(m, 16778292, av+16, 19769872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	nG = m.G0
	au = nG - 32
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = H
	kz = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = kz | base.I64_extend_i32_u(au+8)
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = kz | base.I64_extend_i32_u(au+12)
	Fn8594(m, 16778292, au+16, 19769824)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	nF = m.G0
	at = nF - 32
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = H
	ky = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = ky | base.I64_extend_i32_u(at+8)
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = ky | base.I64_extend_i32_u(at+12)
	Fn8594(m, 16778292, at+16, 19769840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	nE = m.G0
	as = nE - 32
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dT
	kx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = kx | base.I64_extend_i32_u(as+12)
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = kx | base.I64_extend_i32_u(as+8)
	Fn8594(m, 17041540, as+16, 19771420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cE = 19772876
	nD = m.G0
	q = nD - 32
	m.G0 = q
	if uint32(bQ) < uint32(a7) {
		goto a8
	}
	if uint32(bQ) < uint32(a8) {
		goto a9
	}
	du = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(a7) <= uint32(a8) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = du | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = du | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778123, q+16, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cx
	kt = 32
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = base.I64_extend_i32_u(int32(4957))<<(uint(kt)%64) | base.I64_extend_i32_u(E+4)
	ku = base.I64_extend_i32_u(int32(4637)) << (uint(kt) % 64)
	hg = 12
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ku | base.I64_extend_i32_u(E+hg)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ku | base.I64_extend_i32_u(E+8)
	nB = m.G0
	ar = nB - 32
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 16778853
	nC = 1
	*(*uint16)(unsafe.Add(a, uint32(ar)+28)) = uint16(nC)
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = 19772972
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = ar + hg
	Fn11145(m, ar+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	nA = m.G0
	aq = nA - 32
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = cy
	ks = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = ks | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = ks | base.I64_extend_i32_u(aq+12)
	Fn8594(m, 16778292, aq+16, 19773036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	if h == 0 {
		f = l
		goto a
	}
	goto c
bc:
	Fn8672(m, 19631636, 43, 19771404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	nq = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(e)))
	if ec != ns {
		goto A
	}
	nt = m.G0
	bc = nt - 16
	m.G0 = bc
	ed = 4
	hd = *(*int32)(unsafe.Add(a, uint32(e)))
	nu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	he = hd << 1
	if uint32(ed) < uint32(he) {
		goto bd
	}
	ee = ed
be:
	Fn11529(m, bc+ed, hd, nu, ee, 4, 12)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if nv != 1 {
		goto bf
	}
	nw = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	nx = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Fn8633(m, nw, nx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	gV = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if gV == 0 {
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(d2)))
	gX = 2
	cA = gV << (uint(gX) % 32)
	d3 = int32(uint32(cA+-4) >> (uint(gX) % 32))
	nd = *(*int32)(unsafe.Add(a, uint32(e)))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d3) <= uint32(nd-d4) {
		b5 = d4
		goto B
	}
	ne = m.G0
	bb = ne - 16
	m.G0 = bb
	d5 = d3 + d4
	if uint32(d3) <= uint32(d5) {
		goto bg
	}
	gY = 0
	Fn8633(m, gY, gY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	gQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if uint32(ai) <= uint32(dX) {
		f = gQ
		goto a
	}
	gR = dR + dX<<2
	m4 = *(*int32)(unsafe.Add(a, uint32(gR)))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if dY != m5 {
		goto C
	}
	m6 = m.G0
	ba = m6 - 16
	m.G0 = ba
	dZ = 4
	gS = *(*int32)(unsafe.Add(a, uint32(e)))
	m7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gT = gS << 1
	if uint32(dZ) < uint32(gT) {
		goto bh
	}
	d0 = dZ
bi:
	Fn11529(m, ba+dZ, gS, m7, d0, 4, 12)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if m8 != 1 {
		goto bj
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	na = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn8633(m, m9, na)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	l = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	me = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	switch base.I32_ctz(me) {
	default:
		goto bb
	case 1:
		goto bk
	case 2:
		goto bl
	case 3:
		goto bm
	case 4:
		goto bn
	case 5:
		goto bo
	case 6:
		goto bp
	case 7:
		goto bq
	case 8:
		goto br
	case 9:
		goto bs
	case 10:
		goto bt
	case 11:
		goto bu
	case 12:
		goto bv
	case 13:
		goto bw
	case 14:
		goto bx
	case 15:
		goto by
	case 16:
		goto bz
	case 17:
		goto bA
	}
aY:
	mb = m.G0
	aj = mb - 32
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = gF
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = Q
	kl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = kl | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = kl | base.I64_extend_i32_u(aj+12)
	Fn8594(m, 16778292, aj+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	if gG&1 == 0 {
		goto c
	}
	f = l
	goto a
bm:
	if h == i {
		f = l
		goto a
	}
	if uint32(i) <= uint32(h) {
		goto bC
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+352)))
	if m1 == m2 {
		f = l
		goto a
	}
	goto c
bl:
	if h == 0 {
		f = l
		goto a
	}
	if uint32(i) <= uint32(H) {
		goto bD
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+352)))
	if mY == mZ {
		f = l
		goto a
	}
	goto c
bA:
	mQ = m.G0
	I = mQ - 32
	m.G0 = I
	if uint32(i) <= uint32(h) {
		goto o
	}
	dU = N + h
	Z = int32(*(*int8)(unsafe.Add(a, uint32(dU))))
	if Z <= -1 {
		goto bE
	}
	gP = Z & 255
bF:
	mX = Fn11527(m, gP)
	a = m.M
	a9 = mX&255 ^ 1
k:
	m.G0 = I + 32
	if a9&255 != 0 {
		f = l
		goto a
	}
	goto c
bz:
	mP = Fn11523(m, N, i, h)
	a = m.M
	if mP&255 != 0 {
		f = l
		goto a
	}
	goto c
by:
	if uint32(i) <= uint32(h) {
		f = l
		goto a
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(mN)+uint32(_consts[134]))))
	if mO == 0 {
		f = l
		goto a
	}
	goto c
bx:
	if h == 0 {
		f = l
		goto a
	}
	if uint32(i) <= uint32(H) {
		goto a5
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(mL)+uint32(_consts[134]))))
	if mM == 0 {
		f = l
		goto a
	}
	goto c
bw:
	mK = Fn11522(m, N, i, h)
	a = m.M
	if mK&255 != 0 {
		f = l
		goto a
	}
	goto c
bv:
	mJ = Fn11521(m, N, i, h)
	a = m.M
	if mJ&255 != 0 {
		f = l
		goto a
	}
	goto c
bu:
	if h == 0 {
		goto c
	}
	if uint32(i) <= uint32(H) {
		goto a6
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+uint32(_consts[134]))))
	if uint32(i) <= uint32(h) {
		gJ = 1
		goto bG
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(mH)+uint32(_consts[134]))))
	gJ = mI ^ 1
bG:
	if mG&1 == 0 {
		goto c
	}
	if gJ&1 != 0 {
		f = l
		goto a
	}
	goto c
bt:
	if h != 0 {
		goto bH
	}
	if i == 0 {
		goto c
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	gI = E + 16
	base.MemoryCopy(m, gI, int32(19769492), int32(256))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(mz+gI))))
	if mA != 0 {
		f = l
		goto a
	}
	goto c
bs:
	my = Fn11520(m, N, i, h)
	a = m.M
	if my&255 != 0 {
		f = l
		goto a
	}
	goto c
br:
	mx = Fn11519(m, N, i, h)
	a = m.M
	if mx&255 != 0 {
		f = l
		goto a
	}
	goto c
bq:
	if h == 0 {
		goto bI
	}
	if uint32(i) <= uint32(H) {
		goto bJ
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(mr)+uint32(_consts[134]))))
	if uint32(i) <= uint32(h) {
		goto bK
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(ms)+uint32(_consts[134]))))
	if gH&255 == mt {
		f = l
		goto a
	}
	goto c
bp:
	if h == 0 {
		goto bL
	}
	if uint32(i) <= uint32(H) {
		goto bM
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(ml)+uint32(_consts[134]))))
	if uint32(i) <= uint32(h) {
		goto bB
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(mm)+uint32(_consts[134]))))
	if gG&255 != mn {
		f = l
		goto a
	}
	goto c
bo:
	if h == i {
		f = l
		goto a
	}
	if uint32(i) <= uint32(h) {
		goto bN
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch mi + -10 {
	case 0:
		goto bO
	default:
		goto c
	case 3:
		f = l
		goto a
	}
bn:
	if h == 0 {
		f = l
		goto a
	}
	if uint32(i) <= uint32(H) {
		goto bP
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	switch mf + -10 {
	case 0:
		f = l
		goto a
	default:
		goto c
	case 3:
		goto bQ
	}
bk:
	if h == i {
		f = l
		goto a
	}
	goto c
bQ:
	if uint32(i) <= uint32(h) {
		f = l
		goto a
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if mh != 10 {
		f = l
		goto a
	}
	goto c
bP:
	mg = m.G0
	ak = mg - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = H
	km = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = km | base.I64_extend_i32_u(ak+8)
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = km | base.I64_extend_i32_u(ak+12)
	Fn8594(m, 16778292, ak+16, 19769460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	if h == 0 {
		f = l
		goto a
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(P+gz))))
	if mk != 13 {
		f = l
		goto a
	}
	goto c
bN:
	mj = m.G0
	al = mj - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = h
	kn = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = kn | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = kn | base.I64_extend_i32_u(al+12)
	Fn8594(m, 16778292, al+16, 19769444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	mq = m.G0
	am = mq - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = H
	ko = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = ko | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = ko | base.I64_extend_i32_u(am+12)
	Fn8594(m, 16778292, am+16, 19769476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	if uint32(i) <= uint32(h) {
		goto c
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(mo)+uint32(_consts[134]))))
	if mp != 0 {
		f = l
		goto a
	}
	goto c
bK:
	if gH&1 == 0 {
		f = l
		goto a
	}
	goto c
bJ:
	mw = m.G0
	an = mw - 32
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = H
	kp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = kp | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = kp | base.I64_extend_i32_u(an+12)
	Fn8594(m, 16778292, an+16, 19769476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	if uint32(i) <= uint32(h) {
		f = l
		goto a
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(mu)+uint32(_consts[134]))))
	if mv == 0 {
		f = l
		goto a
	}
	goto c
bH:
	if uint32(i) <= uint32(H) {
		goto a7
	}
	if uint32(i) <= uint32(h) {
		goto c
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	base.MemoryCopy(m, E+16, int32(19769492), int32(256))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(mB)+uint32(_consts[134]))))
	if mD != 0 {
		goto c
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(E+16+mC))))
	if mE&1 != 0 {
		f = l
		goto a
	}
	goto c
o:
	a9 = 1
	goto k
bR:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	b4 = 0
	if uint32(Z) < 4294967232 {
		a9 = b4
		goto k
	}
	cz = i - h
	if 4294967264 <= uint32(Z) {
		goto bS
	}
	dV = 2
bT:
	if uint32(dV) <= uint32(cz) {
		gL = dV
		goto D
	}
	a9 = b4
	goto k
D:
	Fn8838(m, I+12, dU, gL)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if mR != 0 {
		a9 = b4
		goto k
	}
	mS = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if mS == 0 {
		goto bU
	}
	if 4294967264 <= uint32(Z) {
		goto bV
	}
	dW = 2
bW:
	if uint32(dW) <= uint32(cz) {
		gN = dW
		goto E
	}
	goto o
bX:
	if 4294967287 < uint32(Z) {
		a9 = b4
		goto k
	}
	gK = 4
	if uint32(cz) < uint32(gK) {
		a9 = b4
		goto k
	}
	gL = gK
	goto D
bS:
	if 4294967280 <= uint32(Z) {
		goto bX
	}
	dV = 3
	goto bT
E:
	Fn8838(m, I+12, dU, gN)
	a = m.M
	mT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if mT != 0 {
		goto o
	}
	gO = *(*int32)(unsafe.Add(a, uint32(I)+16))
	mU = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = gO + mU
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = gO
	Fn11528(m, I, I+24)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(I)))
	if mV != 1 {
		goto bR
	}
	mW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gP = mW
	goto bF
bY:
	if 4294967287 < uint32(Z) {
		goto o
	}
	gM = 4
	if uint32(cz) < uint32(gM) {
		goto o
	}
	gN = gM
	goto E
bV:
	if 4294967280 <= uint32(Z) {
		goto bY
	}
	dW = 3
	goto bW
bU:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	m0 = m.G0
	ao = m0 - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = H
	kq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = kq | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = kq | base.I64_extend_i32_u(ao+12)
	Fn8594(m, 16778292, ao+16, 19769792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	m3 = m.G0
	ap = m3 - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = h
	kr = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = kr | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = kr | base.I64_extend_i32_u(ap+12)
	Fn8594(m, 16778292, ap+16, 19769808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	nc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d1 = nc + dY*12
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = m4
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dX
	gU = 1
	*(*int32)(unsafe.Add(a, uint32(d1))) = gU
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dY + gU
	if gy == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = gy
	f = gQ
	goto a
bh:
	d0 = gT
	goto bi
bj:
	nb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = d0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = nb
	m.G0 = ba + 16
	goto C
B:
	if cA != 4 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b5
	f = gW
	goto a
b0:
	nk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b5 = nk
	goto B
bg:
	d6 = 4
	gZ = *(*int32)(unsafe.Add(a, uint32(e)))
	nf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g0 = gZ << 1
	if uint32(d5) < uint32(g0) {
		goto b1
	}
	d7 = d5
b2:
	if uint32(d7) < uint32(d6) {
		goto b3
	}
	d8 = d7
b4:
	Fn11529(m, bb+d6, gZ, nf, d8, 4, 12)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if ng != 1 {
		goto b5
	}
	nh = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Fn8633(m, nh, ni)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	d7 = g0
	goto b2
b3:
	d8 = d6
	goto b4
b5:
	nj = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = d8
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = nj
	m.G0 = bb + 16
	goto b0
bZ:
	g1 = d2 + cA
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g3 = cA + -8
	d9 = (int32(uint32(g3)>>2) + 1) & 3
	if d9 != 0 {
		goto b6
	}
	g8 = g1
	cC = b5
b7:
	if uint32(g3) < 12 {
		hc = cC
		goto b8
	}
	b6 = g8
	R = g2 + cC*12
	g9 = cC
b9:
	ha = 4
	nm = *(*int32)(unsafe.Add(a, uint32(b6+-4)))
	*(*int32)(unsafe.Add(a, uint32(R+ha))) = nm
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = cD
	nn = *(*int32)(unsafe.Add(a, uint32(b6+-8)))
	*(*int32)(unsafe.Add(a, uint32(R+16))) = nn
	*(*int32)(unsafe.Add(a, uint32(R+12))) = cD
	no = *(*int32)(unsafe.Add(a, uint32(b6+-12)))
	*(*int32)(unsafe.Add(a, uint32(R+28))) = no
	*(*int32)(unsafe.Add(a, uint32(R+24))) = cD
	eb = b6 + -16
	np = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(R+40))) = np
	*(*int32)(unsafe.Add(a, uint32(R+36))) = cD
	hb = g9 + ha
	if eb != d2+4 {
		b6 = eb
		R = R + 48
		g9 = hb
		goto b9
	}
	hc = hb
b8:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hc
	f = gW
	goto a
b6:
	g4 = 12
	g5 = g1
	cB = g2 + b5*g4
	g6 = d9 * g4
ca:
	ea = g5 + -4
	nl = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(cB+4))) = nl
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	g7 = g6 + -12
	if g7 != 0 {
		g5 = ea
		cB = cB + 12
		g6 = g7
		goto ca
	}
	g8 = ea
	cC = b5 + d9
	goto b7
A:
	nz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hf = nz + ec*12
	*(*int32)(unsafe.Add(a, uint32(hf)+4)) = nq
	*(*int32)(unsafe.Add(a, uint32(hf))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ec + 1
	f = nr
	goto a
bd:
	ee = he
	goto be
bf:
	ny = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ny
	m.G0 = bc + 16
	goto A
ba:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bQ
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = du | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = du | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778798, q+16, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bQ
	kw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = kw | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = kw | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778798, q+16, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bQ
	kv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = kv | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = kv | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778741, q+16, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dv | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dv | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778798, r+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	kF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = kF | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kF | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778798, r+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	kE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = kE | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kE | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778741, r+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	goto az
aL:
	fT = *(*int32)(unsafe.Add(a, uint32(cm)))
	if co&1 == 0 {
		fU = cm
		k = c9
		fV = fT
		fW = da
		fX = db
		do = cn
		fY = dc
		dp = dd
		fZ = de
		f0 = df
		f1 = dg
		f2 = dh
		f3 = di
		f4 = dj
		f5 = dk
		f6 = co
		f7 = dl
		dq = dm
		f8 = dn
		goto x
	}
	if fT != 0 {
		a3 = cn
		goto j
	}
	fU = cm
	k = c9
	fV = fT
	fW = da
	fX = db
	do = cn
	fY = dc
	dp = dd
	fZ = de
	f0 = df
	f1 = dg
	f2 = dh
	f3 = di
	f4 = dj
	f5 = dk
	f6 = co
	f7 = dl
	dq = dm
	f8 = dn
	goto x
aK:
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32(jd) < uint32(rz) {
		goto i
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+9)))
	if uint32(rA) < uint32(jd) {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	rB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bD = rB * be
	bE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bF = bD + bE
	if uint32(bF) < uint32(bD) {
		goto F
	}
	if uint32(bZ) < uint32(bF) {
		goto F
	}
	rC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rD = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	rE = *(*int32)(unsafe.Add(a, uint32(b)))
	if fn != rE {
		goto G
	}
	rF = m.G0
	bG = rF - 16
	m.G0 = bG
	fo = 4
	je = *(*int32)(unsafe.Add(a, uint32(b)))
	rG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jf = je << 1
	if uint32(fo) < uint32(jf) {
		goto cb
	}
	fp = fo
cc:
	Fn11529(m, bG+fo, je, rG, fp, 4, 12)
	a = m.M
	rH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if rH != 1 {
		goto cd
	}
	rI = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	rJ = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	Fn8633(m, rI, rJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	pS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pT = *(*int32)(unsafe.Add(a, uint32(b)))
	if eV != pT {
		goto H
	}
	pU = m.G0
	bv = pU - 16
	m.G0 = bv
	eW = 4
	in = *(*int32)(unsafe.Add(a, uint32(b)))
	pV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	io = in << 1
	if uint32(eW) < uint32(io) {
		goto cf
	}
	eX = eW
cg:
	Fn11529(m, bv+eW, in, pV, eX, 4, 12)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if pW != 1 {
		goto ch
	}
	pX = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	pY = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Fn8633(m, pX, pY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	if b7 != er {
		goto cj
	}
	im = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if b8 == 0 {
		goto ck
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	base.MemoryCopy(m, cG, pQ+bi<<2, b8)
ck:
	if cH != 0 {
		em = ep
		hp = 1
		en = im
		goto aD
	}
	cp = ef
	j5 = b
	j6 = cG
	j7 = b7
	fP = j
	j8 = eg
	j9 = eh
	ka = d
	kb = G
	kc = ei
	kd = ej
	ke = ek
	kf = cH
	kg = b8
	fQ = el
	kh = F
	ki = c
	kj = bS
	fR = im
	goto aM
cl:
	pP = m.G0
	aJ = pP - 32
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = hr
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = eq
	kZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = kZ | base.I64_extend_i32_u(aJ+8)
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = kZ | base.I64_extend_i32_u(aJ+12)
	Fn8594(m, 16778292, aJ+16, 19772108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if uint32(d) <= uint32(bS) {
		goto i
	}
	nU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	es = nV << 3
	b9 = nU + 5
cm:
	if es == 0 {
		goto i
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(b9+-1))))
	ht = nW & 255
	if uint32(ht) < uint32(nX) {
		goto i
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if uint32(nY) < uint32(ht) {
		es = es + -8
		b9 = b9 + 8
		goto cm
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bk = nZ * be
	bl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bm = bk + bl
	if uint32(bm) < uint32(bk) {
		goto I
	}
	if uint32(bW) < uint32(bm) {
		goto I
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(b9+-5)))
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	et = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if et != n2 {
		goto J
	}
	n3 = m.G0
	bn = n3 - 16
	m.G0 = bn
	eu = 4
	hu = *(*int32)(unsafe.Add(a, uint32(b)))
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hv = hu << 1
	if uint32(eu) < uint32(hv) {
		goto cn
	}
	ev = eu
co:
	Fn11529(m, bn+eu, hu, n4, ev, 4, 12)
	a = m.M
	n5 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if n5 != 1 {
		goto cp
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	n7 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Fn8633(m, n6, n7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bi = nS * be
	er = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = bi + er
	if uint32(bj) < uint32(bi) {
		goto cq
	}
	if uint32(bj) <= uint32(bV) {
		goto ci
	}
cq:
	cJ = 19772876
	nT = m.G0
	t = nT - 32
	m.G0 = t
	if uint32(bV) < uint32(bi) {
		goto cr
	}
	if uint32(bV) < uint32(bj) {
		goto cs
	}
	dx = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bi) <= uint32(bj) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bj
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = dx | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dx | base.I64_extend_i32_u(t+8)
	Fn8594(m, 16778123, t+16, cJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if uint32(d) <= uint32(bS) {
		goto i
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32(hr) <= uint32(eq) {
		goto cl
	}
	nP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(nP+eq<<2)))
	if hs == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bf = nQ * be
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = bf + bg
	if uint32(bh) < uint32(bf) {
		goto cu
	}
	if uint32(bh) <= uint32(bU) {
		goto ce
	}
cu:
	cI = 19772876
	nR = m.G0
	s = nR - 32
	m.G0 = s
	if uint32(bU) < uint32(bf) {
		goto cv
	}
	if uint32(bU) < uint32(bh) {
		goto cw
	}
	dw = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bf) <= uint32(bh) {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bh
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dw | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dw | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778123, s+16, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	nO = m.G0
	az = nO - 32
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = hq
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = be
	kG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = kG | base.I64_extend_i32_u(az+8)
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = kG | base.I64_extend_i32_u(az+12)
	Fn8594(m, 16778292, az+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bU
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dw | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dw | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778798, s+16, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bU
	kI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kI | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kI | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778798, s+16, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bU
	kH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kH | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kH | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778741, s+16, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bV
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = dx | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dx | base.I64_extend_i32_u(t+8)
	Fn8594(m, 16778798, t+16, cJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bV
	kK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = kK | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = kK | base.I64_extend_i32_u(t+8)
	Fn8594(m, 16778798, t+16, cJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bV
	kJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = kJ | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = kJ | base.I64_extend_i32_u(t+8)
	Fn8594(m, 16778741, t+16, cJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cS = 19772876
	pO = m.G0
	v = pO - 32
	m.G0 = v
	if uint32(bW) < uint32(bk) {
		goto cy
	}
	if uint32(bW) < uint32(bm) {
		goto cz
	}
	dz = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bk) <= uint32(bm) {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bm
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dz | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dz | base.I64_extend_i32_u(v+8)
	Fn8594(m, 16778123, v+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hw = n9 + et*12
	*(*int32)(unsafe.Add(a, uint32(hw)+4)) = n0
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(hw))) = hx
	ew = et + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ew
	if ew == hx {
		goto i
	}
	hy = 2
	ex = n1 + bk<<(uint(hy)%32)
	hz = bl << (uint(hy) % 32)
	hA = ew
cB:
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hB
	oa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ey = oa + hB*12
	bo = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(ey)))
	if ob != 1 {
		goto cC
	}
	if uint32(bl) <= uint32(bo) {
		goto cD
	}
	oc = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	*(*int32)(unsafe.Add(a, uint32(ex+bo<<2))) = oc
d:
	il = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if il != 0 {
		hA = il
		goto cB
	}
	goto i
cn:
	ev = hv
	goto co
cp:
	n8 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n8
	m.G0 = bn + 16
	goto J
cD:
	pN = m.G0
	aI = pN - 32
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bo
	kW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = kW | base.I64_extend_i32_u(aI+8)
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = kW | base.I64_extend_i32_u(aI+12)
	Fn8594(m, 16778292, aI+16, 19771372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bo
	hC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(hC) <= uint32(bo) {
		ij = hC
		ik = bo
		goto K
	}
	S = bo
cE:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	od = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hD = S << 2
	cL = *(*int32)(unsafe.Add(a, uint32(od+hD)))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(ca) <= uint32(cL) {
		goto cF
	}
	if uint32(cK) <= uint32(cL) {
		goto cG
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+64))
	of = *(*int32)(unsafe.Add(a, uint32(oe+cL<<2)))
	if of == S {
		goto d
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ca
	if uint32(cK) <= uint32(ca) {
		goto cH
	}
	og = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(og+ca<<2))) = S
	hE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(hE) <= uint32(S) {
		goto cI
	}
	oh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(oh+hD))) = ca
	oi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oi + 1
	hF = *(*int32)(unsafe.Add(a, uint32(G)+336))
	if uint32(hF) <= uint32(S) {
		goto cJ
	}
	oj = *(*int32)(unsafe.Add(a, uint32(G)+332))
	ab = oj + S*20
	ok = *(*int32)(unsafe.Add(a, uint32(ab)))
	switch ok {
	default:
	case 3:
		goto cK
	case 4:
		goto cL
	case 5:
		goto cM
	case 6:
		goto cN
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	om = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bp = om * S
	ez = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bq = bp + ez
	if uint32(bq) < uint32(bp) {
		goto L
	}
	if uint32(bX) < uint32(bq) {
		goto L
	}
	if ez != bl {
		goto cO
	}
	if hz == 0 {
		goto d
	}
	on = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, on+bp<<2, ex, hz)
	goto d
K:
	pM = m.G0
	aH = pM - 32
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = ij
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = ik
	kV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = kV | base.I64_extend_i32_u(aH+8)
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = kV | base.I64_extend_i32_u(aH+12)
	Fn8594(m, 16778292, aH+16, 19773020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	ij = ii
	ik = g
	goto K
b:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	ii = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(g) < uint32(ii) {
		S = g
		goto cE
	}
	goto cP
cI:
	pL = m.G0
	aG = pL - 32
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = hE
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = S
	kU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = kU | base.I64_extend_i32_u(aG+8)
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = kU | base.I64_extend_i32_u(aG+12)
	Fn8594(m, 16778292, aG+16, 19772988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(pJ)+uint32(_consts[134]))))
	if pK != 0 {
		g = n
		goto b
	}
	goto d
cO:
	pI = m.G0
	aF = pI - 32
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ez
	kT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = kT | base.I64_extend_i32_u(aF+12)
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = kT | base.I64_extend_i32_u(aF+8)
	Fn8594(m, 17041540, aF+16, 19771420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cR = 19772876
	pH = m.G0
	u = pH - 32
	m.G0 = u
	if uint32(bX) < uint32(bp) {
		goto cR
	}
	if uint32(bX) < uint32(bq) {
		goto cS
	}
	dy = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bp) <= uint32(bq) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bq
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dy | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = dy | base.I64_extend_i32_u(u+8)
	Fn8594(m, 16778123, u+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cK
	kP = 32
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(int32(4957))<<(uint(kP)%64) | base.I64_extend_i32_u(j+4)
	kQ = base.I64_extend_i32_u(int32(4637)) << (uint(kP) % 64)
	ih = 12
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = kQ | base.I64_extend_i32_u(j+ih)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = kQ | base.I64_extend_i32_u(j+8)
	pF = m.G0
	aE = pF - 32
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = 16778853
	pG = 1
	*(*uint16)(unsafe.Add(a, uint32(aE)+28)) = uint16(pG)
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = 19772972
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = aE + ih
	Fn11145(m, aE+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	pE = m.G0
	aD = pE - 32
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cL
	kO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = kO | base.I64_extend_i32_u(aD+8)
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = kO | base.I64_extend_i32_u(aD+12)
	Fn8594(m, 16778292, aD+16, 19773036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	if c == 0 {
		g = n
		goto b
	}
	goto d
cV:
	Fn8672(m, 19631636, 43, 19771404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	pu = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	pv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pw = *(*int32)(unsafe.Add(a, uint32(b)))
	if eS != pw {
		goto M
	}
	px = m.G0
	bu = px - 16
	m.G0 = bu
	eT = 4
	id = *(*int32)(unsafe.Add(a, uint32(b)))
	py = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ie = id << 1
	if uint32(eT) < uint32(ie) {
		goto cW
	}
	eU = eT
cX:
	Fn11529(m, bu+eT, id, py, eU, 4, 12)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if pz != 1 {
		goto cY
	}
	pA = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	pB = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	Fn8633(m, pA, pB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	hV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if hV == 0 {
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(eI)))
	hX = 2
	cN = hV << (uint(hX) % 32)
	eJ = int32(uint32(cN+-4) >> (uint(hX) % 32))
	ph = *(*int32)(unsafe.Add(a, uint32(b)))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(eJ) <= uint32(ph-eK) {
		cc = eK
		goto N
	}
	pi = m.G0
	bt = pi - 16
	m.G0 = bt
	eL = eJ + eK
	if uint32(eJ) <= uint32(eL) {
		goto cZ
	}
	hY = 0
	Fn8633(m, hY, hY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	hQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if uint32(bl) <= uint32(eD) {
		g = hQ
		goto b
	}
	hR = ex + eD<<2
	o8 = *(*int32)(unsafe.Add(a, uint32(hR)))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if eE != o9 {
		goto O
	}
	pa = m.G0
	bs = pa - 16
	m.G0 = bs
	eF = 4
	hS = *(*int32)(unsafe.Add(a, uint32(b)))
	pb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hT = hS << 1
	if uint32(eF) < uint32(hT) {
		goto c0
	}
	eG = eF
c1:
	Fn11529(m, bs+eF, hS, pb, eG, 4, 12)
	a = m.M
	pc = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if pc != 1 {
		goto c2
	}
	pd = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	pe = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Fn8633(m, pd, pe)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	n = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	oo = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	switch base.I32_ctz(oo) {
	default:
		goto cU
	case 1:
		goto c3
	case 2:
		goto c4
	case 3:
		goto c5
	case 4:
		goto c6
	case 5:
		goto c7
	case 6:
		goto c8
	case 7:
		goto c9
	case 8:
		goto da
	case 9:
		goto db
	case 10:
		goto dc
	case 11:
		goto dd
	case 12:
		goto de
	case 13:
		goto df
	case 14:
		goto dg
	case 15:
		goto dh
	case 16:
		goto di
	case 17:
		goto dj
	}
cJ:
	ol = m.G0
	aA = ol - 32
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = hF
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = S
	kL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = kL | base.I64_extend_i32_u(aA+8)
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = kL | base.I64_extend_i32_u(aA+12)
	Fn8594(m, 16778292, aA+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	if hG&1 == 0 {
		goto d
	}
	g = n
	goto b
c5:
	if c == d {
		g = n
		goto b
	}
	if uint32(d) <= uint32(c) {
		goto dl
	}
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+352)))
	if o5 == o6 {
		g = n
		goto b
	}
	goto d
dj:
	oX = m.G0
	J = oX - 32
	m.G0 = J
	if uint32(d) <= uint32(c) {
		goto p
	}
	eA = F + c
	ac = int32(*(*int8)(unsafe.Add(a, uint32(eA))))
	if ac <= -1 {
		goto dm
	}
	hP = ac & 255
dn:
	o4 = Fn11527(m, hP)
	a = m.M
	br = o4&255 ^ 1
l:
	m.G0 = J + 32
	if br&255 != 0 {
		g = n
		goto b
	}
	goto d
di:
	oW = Fn11523(m, F, d, c)
	a = m.M
	if oW&255 != 0 {
		g = n
		goto b
	}
	goto d
dh:
	if uint32(d) <= uint32(c) {
		g = n
		goto b
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(oU)+uint32(_consts[134]))))
	if oV == 0 {
		g = n
		goto b
	}
	goto d
dg:
	if c == 0 {
		g = n
		goto b
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(oS)+uint32(_consts[134]))))
	if oT == 0 {
		g = n
		goto b
	}
	goto d
df:
	oR = Fn11522(m, F, d, c)
	a = m.M
	if oR&255 != 0 {
		g = n
		goto b
	}
	goto d
de:
	oQ = Fn11521(m, F, d, c)
	a = m.M
	if oQ&255 != 0 {
		g = n
		goto b
	}
	goto d
dd:
	if c == 0 {
		goto d
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(oM)+uint32(_consts[134]))))
	if uint32(d) <= uint32(c) {
		hJ = 1
		goto do
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(oO)+uint32(_consts[134]))))
	hJ = oP ^ 1
do:
	if oN&1 == 0 {
		goto d
	}
	if hJ&1 != 0 {
		g = n
		goto b
	}
	goto d
dc:
	if c != 0 {
		goto dp
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	hI = j + 16
	base.MemoryCopy(m, hI, int32(19769492), int32(256))
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(oG+hI))))
	if oH != 0 {
		g = n
		goto b
	}
	goto d
db:
	oF = Fn11520(m, F, d, c)
	a = m.M
	if oF&255 != 0 {
		g = n
		goto b
	}
	goto d
da:
	oE = Fn11519(m, F, d, c)
	a = m.M
	if oE&255 != 0 {
		g = n
		goto b
	}
	goto d
c9:
	if c == 0 {
		goto dq
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(oz)+uint32(_consts[134]))))
	if uint32(d) <= uint32(c) {
		goto dr
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(oA)+uint32(_consts[134]))))
	if hH&255 == oB {
		g = n
		goto b
	}
	goto d
c8:
	if c == 0 {
		goto cQ
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(ow)+uint32(_consts[134]))))
	if uint32(d) <= uint32(c) {
		goto dk
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ox)+uint32(_consts[134]))))
	if hG&255 != oy {
		g = n
		goto b
	}
	goto d
c7:
	if c == d {
		g = n
		goto b
	}
	if uint32(d) <= uint32(c) {
		goto ds
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch ot + -10 {
	case 0:
		goto dt
	default:
		goto d
	case 3:
		g = n
		goto b
	}
c6:
	if c == 0 {
		g = n
		goto b
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch or + -10 {
	case 0:
		g = n
		goto b
	default:
		goto d
	case 3:
		goto du
	}
c4:
	if c == 0 {
		g = n
		goto b
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+352)))
	if op == oq {
		g = n
		goto b
	}
	goto d
c3:
	if c == d {
		g = n
		goto b
	}
	goto d
du:
	if uint32(d) <= uint32(c) {
		g = n
		goto b
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if os != 10 {
		g = n
		goto b
	}
	goto d
dt:
	if c == 0 {
		g = n
		goto b
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ov != 13 {
		g = n
		goto b
	}
	goto d
ds:
	ou = m.G0
	aB = ou - 32
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = c
	kM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = kM | base.I64_extend_i32_u(aB+8)
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = kM | base.I64_extend_i32_u(aB+12)
	Fn8594(m, 16778292, aB+16, 19769444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	if hH&1 == 0 {
		g = n
		goto b
	}
	goto d
dq:
	if uint32(d) <= uint32(c) {
		g = n
		goto b
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(oC)+uint32(_consts[134]))))
	if oD == 0 {
		g = n
		goto b
	}
	goto d
dp:
	if uint32(d) <= uint32(c) {
		goto d
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	base.MemoryCopy(m, j+16, int32(19769492), int32(256))
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(oI)+uint32(_consts[134]))))
	if oK != 0 {
		goto d
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(j+16+oJ))))
	if oL&1 != 0 {
		g = n
		goto b
	}
	goto d
p:
	br = 1
	goto l
dv:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	cb = 0
	if uint32(ac) < 4294967232 {
		br = cb
		goto l
	}
	cM = d - c
	if 4294967264 <= uint32(ac) {
		goto dw
	}
	eB = 2
dx:
	if uint32(eB) <= uint32(cM) {
		hL = eB
		goto P
	}
	br = cb
	goto l
P:
	Fn8838(m, J+12, eA, hL)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if oY != 0 {
		br = cb
		goto l
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if oZ == 0 {
		goto dy
	}
	if 4294967264 <= uint32(ac) {
		goto dz
	}
	eC = 2
dA:
	if uint32(eC) <= uint32(cM) {
		hN = eC
		goto Q
	}
	goto p
dB:
	if 4294967287 < uint32(ac) {
		br = cb
		goto l
	}
	hK = 4
	if uint32(cM) < uint32(hK) {
		br = cb
		goto l
	}
	hL = hK
	goto P
dw:
	if 4294967280 <= uint32(ac) {
		goto dB
	}
	eB = 3
	goto dx
Q:
	Fn8838(m, J+12, eA, hN)
	a = m.M
	o0 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if o0 != 0 {
		goto p
	}
	hO = *(*int32)(unsafe.Add(a, uint32(J)+16))
	o1 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = hO + o1
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = hO
	Fn11528(m, J, J+24)
	a = m.M
	o2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if o2 != 1 {
		goto dv
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hP = o3
	goto dn
dC:
	if 4294967287 < uint32(ac) {
		goto p
	}
	hM = 4
	if uint32(cM) < uint32(hM) {
		goto p
	}
	hN = hM
	goto Q
dz:
	if 4294967280 <= uint32(ac) {
		goto dC
	}
	eC = 3
	goto dA
dy:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	o7 = m.G0
	aC = o7 - 32
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = c
	kN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = kN | base.I64_extend_i32_u(aC+8)
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = kN | base.I64_extend_i32_u(aC+12)
	Fn8594(m, 16778292, aC+16, 19769808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	pg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eH = pg + eE*12
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = o8
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = eD
	hU = 1
	*(*int32)(unsafe.Add(a, uint32(eH))) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE + hU
	if bT == 0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = bT
	g = hQ
	goto b
c0:
	eG = hT
	goto c1
c2:
	pf = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pf
	m.G0 = bs + 16
	goto O
N:
	if cN != 4 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	g = hW
	goto b
dE:
	po = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = po
	goto N
cZ:
	eM = 4
	hZ = *(*int32)(unsafe.Add(a, uint32(b)))
	pj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h0 = hZ << 1
	if uint32(eL) < uint32(h0) {
		goto dF
	}
	eN = eL
dG:
	if uint32(eN) < uint32(eM) {
		goto dH
	}
	eO = eN
dI:
	Fn11529(m, bt+eM, hZ, pj, eO, 4, 12)
	a = m.M
	pk = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if pk != 1 {
		goto dJ
	}
	pl = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	pm = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	Fn8633(m, pl, pm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	eN = h0
	goto dG
dH:
	eO = eM
	goto dI
dJ:
	pn = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pn
	m.G0 = bt + 16
	goto dE
dD:
	h1 = eI + cN
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h3 = cN + -8
	eP = (int32(uint32(h3)>>2) + 1) & 3
	if eP != 0 {
		goto dK
	}
	h8 = h1
	cP = cc
dL:
	if uint32(h3) < 12 {
		ic = cP
		goto dM
	}
	cd = h8
	T = h2 + cP*12
	h9 = cP
dN:
	ia = 4
	pq = *(*int32)(unsafe.Add(a, uint32(cd+-4)))
	*(*int32)(unsafe.Add(a, uint32(T+ia))) = pq
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	pr = *(*int32)(unsafe.Add(a, uint32(cd+-8)))
	*(*int32)(unsafe.Add(a, uint32(T+16))) = pr
	*(*int32)(unsafe.Add(a, uint32(T+12))) = cQ
	ps = *(*int32)(unsafe.Add(a, uint32(cd+-12)))
	*(*int32)(unsafe.Add(a, uint32(T+28))) = ps
	*(*int32)(unsafe.Add(a, uint32(T+24))) = cQ
	eR = cd + -16
	pt = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(T+40))) = pt
	*(*int32)(unsafe.Add(a, uint32(T+36))) = cQ
	ib = h9 + ia
	if eR != eI+4 {
		cd = eR
		T = T + 48
		h9 = ib
		goto dN
	}
	ic = ib
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ic
	g = hW
	goto b
dK:
	h4 = 12
	h5 = h1
	cO = h2 + cc*h4
	h6 = eP * h4
dO:
	eQ = h5 + -4
	pp = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(cO+4))) = pp
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	h7 = h6 + -12
	if h7 != 0 {
		h5 = eQ
		cO = cO + 12
		h6 = h7
		goto dO
	}
	h8 = eQ
	cP = cc + eP
	goto dL
M:
	pD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ig = pD + eS*12
	*(*int32)(unsafe.Add(a, uint32(ig)+4)) = pu
	*(*int32)(unsafe.Add(a, uint32(ig))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eS + 1
	g = pv
	goto b
cW:
	eU = ie
	goto cX
cY:
	pC = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pC
	m.G0 = bu + 16
	goto M
cT:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bX
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dy | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = dy | base.I64_extend_i32_u(u+8)
	Fn8594(m, 16778798, u+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bX
	kS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = kS | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = kS | base.I64_extend_i32_u(u+8)
	Fn8594(m, 16778798, u+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bX
	kR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = kR | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = kR | base.I64_extend_i32_u(u+8)
	Fn8594(m, 16778741, u+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bW
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dz | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dz | base.I64_extend_i32_u(v+8)
	Fn8594(m, 16778798, v+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bW
	kY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = kY | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = kY | base.I64_extend_i32_u(v+8)
	Fn8594(m, 16778798, v+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bW
	kX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = kX | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = kX | base.I64_extend_i32_u(v+8)
	Fn8594(m, 16778741, v+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	pR = m.G0
	aK = pR - 32
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = b7
	k0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = k0 | base.I64_extend_i32_u(aK+12)
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = k0 | base.I64_extend_i32_u(aK+8)
	Fn8594(m, 17041540, aK+16, 19771436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ip = p0 + eV*12
	*(*int32)(unsafe.Add(a, uint32(ip)+4)) = hs
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq
	eY = eV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	if eY == iq {
		goto i
	}
	ir = 2
	eZ = pS + bf<<(uint(ir)%32)
	is = bg << (uint(ir) % 32)
	it = eY
dP:
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iu
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e0 = p1 + iu*12
	bw = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if p2 != 1 {
		goto dQ
	}
	if uint32(bg) <= uint32(bw) {
		goto dR
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	*(*int32)(unsafe.Add(a, uint32(eZ+bw<<2))) = p3
g:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jc != 0 {
		it = jc
		goto dP
	}
	goto i
cf:
	eX = io
	goto cg
ch:
	pZ = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pZ
	m.G0 = bv + 16
	goto H
dR:
	ry = m.G0
	aT = ry - 32
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bw
	lc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = lc | base.I64_extend_i32_u(aT+8)
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = lc | base.I64_extend_i32_u(aT+12)
	Fn8594(m, 16778292, aT+16, 19771372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bw
	iv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(iv) <= uint32(bw) {
		ja = iv
		jb = bw
		goto R
	}
	U = bw
dS:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iw = U << 2
	cU = *(*int32)(unsafe.Add(a, uint32(p4+iw)))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(ce) <= uint32(cU) {
		goto dT
	}
	if uint32(cT) <= uint32(cU) {
		goto dU
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5+cU<<2)))
	if p6 == U {
		goto g
	}
dT:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ce
	if uint32(cT) <= uint32(ce) {
		goto dV
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(p7+ce<<2))) = U
	ix = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(ix) <= uint32(U) {
		goto dW
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(p8+iw))) = ce
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p9 + 1
	iy = *(*int32)(unsafe.Add(a, uint32(G)+336))
	if uint32(iy) <= uint32(U) {
		goto dX
	}
	qa = *(*int32)(unsafe.Add(a, uint32(G)+332))
	ad = qa + U*20
	qb = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch qb {
	default:
	case 3:
		goto dY
	case 4:
		goto dZ
	case 5:
		goto d0
	case 6:
		goto d1
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	qd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bx = qd * U
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	by = bx + e1
	if uint32(by) < uint32(bx) {
		goto S
	}
	if uint32(bY) < uint32(by) {
		goto S
	}
	if e1 != bg {
		goto d2
	}
	if is == 0 {
		goto g
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, qe+bx<<2, eZ, is)
	goto g
R:
	rx = m.G0
	aS = rx - 32
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ja
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = jb
	lb = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aS)+24)) = lb | base.I64_extend_i32_u(aS+8)
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = lb | base.I64_extend_i32_u(aS+12)
	Fn8594(m, 16778292, aS+16, 19773020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	ja = i9
	jb = o
	goto R
e:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(o) < uint32(i9) {
		U = o
		goto dS
	}
	goto d3
dW:
	rw = m.G0
	aR = rw - 32
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ix
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = U
	la = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = la | base.I64_extend_i32_u(aR+8)
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = la | base.I64_extend_i32_u(aR+12)
	Fn8594(m, 16778292, aR+16, 19772988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	rv = m.G0
	aQ = rv - 32
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = e1
	k9 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = k9 | base.I64_extend_i32_u(aQ+12)
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = k9 | base.I64_extend_i32_u(aQ+8)
	Fn8594(m, 17041540, aQ+16, 19771420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	c0 = 19772876
	ru = m.G0
	w = ru - 32
	m.G0 = w
	if uint32(bY) < uint32(bx) {
		goto d4
	}
	if uint32(bY) < uint32(by) {
		goto d5
	}
	dA = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bx) <= uint32(by) {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = by
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dA | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dA | base.I64_extend_i32_u(w+8)
	Fn8594(m, 16778123, w+16, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cT
	k5 = 32
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(int32(4957))<<(uint(k5)%64) | base.I64_extend_i32_u(j+4)
	k6 = base.I64_extend_i32_u(int32(4637)) << (uint(k5) % 64)
	i8 = 12
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = k6 | base.I64_extend_i32_u(j+i8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = k6 | base.I64_extend_i32_u(j+8)
	rs = m.G0
	aP = rs - 32
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = 16778853
	rt = 1
	*(*uint16)(unsafe.Add(a, uint32(aP)+28)) = uint16(rt)
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = 19772972
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = aP + i8
	Fn11145(m, aP+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	rr = m.G0
	aO = rr - 32
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = cU
	k4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = k4 | base.I64_extend_i32_u(aO+8)
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = k4 | base.I64_extend_i32_u(aO+12)
	Fn8594(m, 16778292, aO+16, 19773036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	if c == d {
		o = C
		goto e
	}
	goto g
d8:
	Fn8672(m, 19631636, 43, 19771404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	rh = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	rj = *(*int32)(unsafe.Add(a, uint32(b)))
	if fk != rj {
		goto T
	}
	rk = m.G0
	bC = rk - 16
	m.G0 = bC
	fl = 4
	i5 = *(*int32)(unsafe.Add(a, uint32(b)))
	rl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i6 = i5 << 1
	if uint32(fl) < uint32(i6) {
		goto d9
	}
	fm = fl
ea:
	Fn11529(m, bC+fl, i5, rl, fm, 4, 12)
	a = m.M
	rm = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if rm != 1 {
		goto eb
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	ro = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	Fn8633(m, rn, ro)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	iN = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if iN == 0 {
		goto g
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(fa)))
	iP = 2
	cW = iN << (uint(iP) % 32)
	fb = int32(uint32(cW+-4) >> (uint(iP) % 32))
	q4 = *(*int32)(unsafe.Add(a, uint32(b)))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(fb) <= uint32(q4-fc) {
		cg = fc
		goto U
	}
	q5 = m.G0
	bB = q5 - 16
	m.G0 = bB
	fd = fb + fc
	if uint32(fb) <= uint32(fd) {
		goto ec
	}
	iQ = 0
	Fn8633(m, iQ, iQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	iI = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if uint32(bg) <= uint32(e5) {
		o = iI
		goto e
	}
	iJ = eZ + e5<<2
	qV = *(*int32)(unsafe.Add(a, uint32(iJ)))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qW = *(*int32)(unsafe.Add(a, uint32(b)))
	if e6 != qW {
		goto V
	}
	qX = m.G0
	bA = qX - 16
	m.G0 = bA
	e7 = 4
	iK = *(*int32)(unsafe.Add(a, uint32(b)))
	qY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iL = iK << 1
	if uint32(e7) < uint32(iL) {
		goto ed
	}
	e8 = e7
ee:
	Fn11529(m, bA+e7, iK, qY, e8, 4, 12)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if qZ != 1 {
		goto ef
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	q1 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	Fn8633(m, q0, q1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	C = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	switch base.I32_ctz(qf) {
	default:
		goto g
	case 1:
		goto d7
	case 2:
		goto eg
	case 3:
		goto eh
	case 4:
		goto ei
	case 5:
		goto ej
	case 6:
		goto ek
	case 7:
		goto el
	case 8:
		goto em
	case 9:
		goto en
	case 10:
		goto eo
	case 11:
		goto ep
	case 12:
		goto eq
	case 13:
		goto er
	case 14:
		goto es
	case 15:
		goto et
	case 16:
		goto eu
	case 17:
		goto ev
	}
dX:
	qc = m.G0
	aL = qc - 32
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = iy
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = U
	k1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = k1 | base.I64_extend_i32_u(aL+8)
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = k1 | base.I64_extend_i32_u(aL+12)
	Fn8594(m, 16778292, aL+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	if iz&1 == 0 {
		goto g
	}
	o = C
	goto e
eh:
	if c == d {
		o = C
		goto e
	}
	if uint32(d) <= uint32(c) {
		goto ex
	}
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(G)+352)))
	if qS == qT {
		o = C
		goto e
	}
	goto g
eg:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(G)+352)))
	if qQ == qR {
		o = C
		goto e
	}
	goto g
ev:
	qI = m.G0
	K = qI - 32
	m.G0 = K
	if uint32(d) <= uint32(c) {
		goto q
	}
	e2 = F + c
	ae = int32(*(*int8)(unsafe.Add(a, uint32(e2))))
	if ae <= -1 {
		goto ey
	}
	iH = ae & 255
ez:
	qP = Fn11527(m, iH)
	a = m.M
	bz = qP&255 ^ 1
m:
	m.G0 = K + 32
	if bz&255 != 0 {
		o = C
		goto e
	}
	goto g
eu:
	qH = Fn11523(m, F, d, c)
	a = m.M
	if qH&255 != 0 {
		o = C
		goto e
	}
	goto g
et:
	if uint32(d) <= uint32(c) {
		o = C
		goto e
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(qF)+uint32(_consts[134]))))
	if qG == 0 {
		o = C
		goto e
	}
	goto g
es:
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(qD)+uint32(_consts[134]))))
	if qE == 0 {
		o = C
		goto e
	}
	goto g
er:
	qC = Fn11522(m, F, d, c)
	a = m.M
	if qC&255 != 0 {
		o = C
		goto e
	}
	goto g
eq:
	qB = Fn11521(m, F, d, c)
	a = m.M
	if qB&255 != 0 {
		o = C
		goto e
	}
	goto g
ep:
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(qx)+uint32(_consts[134]))))
	if uint32(d) <= uint32(c) {
		iB = 1
		goto eA
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(qz)+uint32(_consts[134]))))
	iB = qA ^ 1
eA:
	if qy&1 == 0 {
		goto g
	}
	if iB&1 != 0 {
		o = C
		goto e
	}
	goto g
eo:
	if uint32(d) <= uint32(c) {
		goto g
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(qt)+uint32(_consts[134]))))
	if qu != 0 {
		goto g
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(qv)+uint32(_consts[134]))))
	if qw&1 != 0 {
		o = C
		goto e
	}
	goto g
en:
	qs = Fn11520(m, F, d, c)
	a = m.M
	if qs&255 != 0 {
		o = C
		goto e
	}
	goto g
em:
	qr = Fn11519(m, F, d, c)
	a = m.M
	if qr&255 != 0 {
		o = C
		goto e
	}
	goto g
el:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(qo)+uint32(_consts[134]))))
	if uint32(d) <= uint32(c) {
		goto eB
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(qp)+uint32(_consts[134]))))
	if iA&255 == qq {
		o = C
		goto e
	}
	goto g
ek:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(ql)+uint32(_consts[134]))))
	if uint32(d) <= uint32(c) {
		goto ew
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm)+uint32(_consts[134]))))
	if iz&255 != qn {
		o = C
		goto e
	}
	goto g
ej:
	if c == d {
		o = C
		goto e
	}
	if uint32(d) <= uint32(c) {
		goto eC
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch qi + -10 {
	case 0:
		goto eD
	default:
		goto g
	case 3:
		o = C
		goto e
	}
ei:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch qg + -10 {
	case 0:
		o = C
		goto e
	default:
		goto g
	case 3:
	}
	if uint32(d) <= uint32(c) {
		o = C
		goto e
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if qh != 10 {
		o = C
		goto e
	}
	goto g
eD:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if qk != 13 {
		o = C
		goto e
	}
	goto g
eC:
	qj = m.G0
	aM = qj - 32
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = c
	k2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = k2 | base.I64_extend_i32_u(aM+8)
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = k2 | base.I64_extend_i32_u(aM+12)
	Fn8594(m, 16778292, aM+16, 19769444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	if iA&1 == 0 {
		o = C
		goto e
	}
	goto g
q:
	bz = 1
	goto m
eE:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	cf = 0
	if uint32(ae) < 4294967232 {
		bz = cf
		goto m
	}
	cV = d - c
	if 4294967264 <= uint32(ae) {
		goto eF
	}
	e3 = 2
eG:
	if uint32(e3) <= uint32(cV) {
		iD = e3
		goto W
	}
	bz = cf
	goto m
W:
	Fn8838(m, K+12, e2, iD)
	a = m.M
	qJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if qJ != 0 {
		bz = cf
		goto m
	}
	qK = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if qK == 0 {
		goto eH
	}
	if 4294967264 <= uint32(ae) {
		goto eI
	}
	e4 = 2
eJ:
	if uint32(e4) <= uint32(cV) {
		iF = e4
		goto X
	}
	goto q
eK:
	if 4294967287 < uint32(ae) {
		bz = cf
		goto m
	}
	iC = 4
	if uint32(cV) < uint32(iC) {
		bz = cf
		goto m
	}
	iD = iC
	goto W
eF:
	if 4294967280 <= uint32(ae) {
		goto eK
	}
	e3 = 3
	goto eG
X:
	Fn8838(m, K+12, e2, iF)
	a = m.M
	qL = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if qL != 0 {
		goto q
	}
	iG = *(*int32)(unsafe.Add(a, uint32(K)+16))
	qM = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = iG + qM
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = iG
	Fn11528(m, K, K+24)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(K)))
	if qN != 1 {
		goto eE
	}
	qO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iH = qO
	goto ez
eL:
	if 4294967287 < uint32(ae) {
		goto q
	}
	iE = 4
	if uint32(cV) < uint32(iE) {
		goto q
	}
	iF = iE
	goto X
eI:
	if 4294967280 <= uint32(ae) {
		goto eL
	}
	e4 = 3
	goto eJ
eH:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	qU = m.G0
	aN = qU - 32
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = c
	k3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = k3 | base.I64_extend_i32_u(aN+8)
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = k3 | base.I64_extend_i32_u(aN+12)
	Fn8594(m, 16778292, aN+16, 19769808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e9 = q3 + e6*12
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = qV
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = e5
	iM = 1
	*(*int32)(unsafe.Add(a, uint32(e9))) = iM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6 + iM
	if bT == 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = bT
	o = iI
	goto e
ed:
	e8 = iL
	goto ee
ef:
	q2 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q2
	m.G0 = bA + 16
	goto V
U:
	if cW != 4 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cg
	o = iO
	goto e
eN:
	rb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cg = rb
	goto U
ec:
	fe = 4
	iR = *(*int32)(unsafe.Add(a, uint32(b)))
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iS = iR << 1
	if uint32(fd) < uint32(iS) {
		goto eO
	}
	ff = fd
eP:
	if uint32(ff) < uint32(fe) {
		goto eQ
	}
	fg = ff
eR:
	Fn11529(m, bB+fe, iR, q6, fg, 4, 12)
	a = m.M
	q7 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if q7 != 1 {
		goto eS
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	q9 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	Fn8633(m, q8, q9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	ff = iS
	goto eP
eQ:
	fg = fe
	goto eR
eS:
	ra = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ra
	m.G0 = bB + 16
	goto eN
eM:
	iT = fa + cW
	iU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iV = cW + -8
	fh = (int32(uint32(iV)>>2) + 1) & 3
	if fh != 0 {
		goto eT
	}
	i0 = iT
	cY = cg
eU:
	if uint32(iV) < 12 {
		i4 = cY
		goto eV
	}
	ch = i0
	V = iU + cY*12
	i1 = cY
eW:
	i2 = 4
	rd = *(*int32)(unsafe.Add(a, uint32(ch+-4)))
	*(*int32)(unsafe.Add(a, uint32(V+i2))) = rd
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = cZ
	re = *(*int32)(unsafe.Add(a, uint32(ch+-8)))
	*(*int32)(unsafe.Add(a, uint32(V+16))) = re
	*(*int32)(unsafe.Add(a, uint32(V+12))) = cZ
	rf = *(*int32)(unsafe.Add(a, uint32(ch+-12)))
	*(*int32)(unsafe.Add(a, uint32(V+28))) = rf
	*(*int32)(unsafe.Add(a, uint32(V+24))) = cZ
	fj = ch + -16
	rg = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(V+40))) = rg
	*(*int32)(unsafe.Add(a, uint32(V+36))) = cZ
	i3 = i1 + i2
	if fj != fa+4 {
		ch = fj
		V = V + 48
		i1 = i3
		goto eW
	}
	i4 = i3
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i4
	o = iO
	goto e
eT:
	iW = 12
	iX = iT
	cX = iU + cg*iW
	iY = fh * iW
eX:
	fi = iX + -4
	rc = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(cX+4))) = rc
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	iZ = iY + -12
	if iZ != 0 {
		iX = fi
		cX = cX + 12
		iY = iZ
		goto eX
	}
	i0 = fi
	cY = cg + fh
	goto eU
T:
	rq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i7 = rq + fk*12
	*(*int32)(unsafe.Add(a, uint32(i7)+4)) = rh
	*(*int32)(unsafe.Add(a, uint32(i7))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fk + 1
	o = ri
	goto e
d9:
	fm = i6
	goto ea
eb:
	rp = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rp
	m.G0 = bC + 16
	goto T
d6:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bY
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dA | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dA | base.I64_extend_i32_u(w+8)
	Fn8594(m, 16778798, w+16, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bY
	k8 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = k8 | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = k8 | base.I64_extend_i32_u(w+8)
	Fn8594(m, 16778798, w+16, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bY
	k7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = k7 | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = k7 | base.I64_extend_i32_u(w+8)
	Fn8594(m, 16778741, w+16, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	rL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jg = rL + fn*12
	*(*int32)(unsafe.Add(a, uint32(jg)+4)) = rD
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(jg))) = jh
	fq = fn + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fq
	if fq == jh {
		goto i
	}
	ji = 2
	fr = rC + bD<<(uint(ji)%32)
	jj = bE << (uint(ji) % 32)
	jk = fq
eY:
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jl
	rM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fs = rM + jl*12
	bH = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	rN = *(*int32)(unsafe.Add(a, uint32(fs)))
	if rN != 1 {
		goto eZ
	}
	if uint32(bE) <= uint32(bH) {
		goto e0
	}
	rO = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	*(*int32)(unsafe.Add(a, uint32(fr+bH<<2))) = rO
h:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j3 != 0 {
		jk = j3
		goto eY
	}
	goto i
cb:
	fp = jf
	goto cc
cd:
	rK = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rK
	m.G0 = bG + 16
	goto G
e0:
	tj = m.G0
	a2 = tj - 32
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = bH
	lo = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(a2)+24)) = lo | base.I64_extend_i32_u(a2+8)
	*(*int64)(unsafe.Add(a, uint32(a2)+16)) = lo | base.I64_extend_i32_u(a2+12)
	Fn8594(m, 16778292, a2+16, 19771372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bH
	jm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(jm) <= uint32(bH) {
		j1 = jm
		j2 = bH
		goto Y
	}
	W = bH
e1:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	rP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jn = W << 2
	c2 = *(*int32)(unsafe.Add(a, uint32(rP+jn)))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(ci) <= uint32(c2) {
		goto e2
	}
	if uint32(c1) <= uint32(c2) {
		goto e3
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ+c2<<2)))
	if rR == W {
		goto h
	}
e2:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ci
	if uint32(c1) <= uint32(ci) {
		goto e4
	}
	rS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(rS+ci<<2))) = W
	jo = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(jo) <= uint32(W) {
		goto e5
	}
	rT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(rT+jn))) = ci
	rU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rU + 1
	jp = *(*int32)(unsafe.Add(a, uint32(G)+336))
	if uint32(jp) <= uint32(W) {
		goto e6
	}
	rV = *(*int32)(unsafe.Add(a, uint32(G)+332))
	af = rV + W*20
	rW = *(*int32)(unsafe.Add(a, uint32(af)))
	switch rW {
	default:
	case 3:
		goto e7
	case 4:
		goto e8
	case 5:
		goto e9
	case 6:
		goto fa
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	rY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bI = rY * W
	ft = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bJ = bI + ft
	if uint32(bJ) < uint32(bI) {
		goto Z
	}
	if uint32(b0) < uint32(bJ) {
		goto Z
	}
	if ft != bE {
		goto fb
	}
	if jj == 0 {
		goto h
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, rZ+bI<<2, fr, jj)
	goto h
Y:
	ti = m.G0
	a1 = ti - 32
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = j1
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = j2
	ln = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(a1)+24)) = ln | base.I64_extend_i32_u(a1+8)
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = ln | base.I64_extend_i32_u(a1+12)
	Fn8594(m, 16778292, a1+16, 19773020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	j1 = j0
	j2 = p
	goto Y
f:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(p) < uint32(j0) {
		W = p
		goto e1
	}
	goto fc
e5:
	th = m.G0
	a0 = th - 32
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = jo
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = W
	lm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(a0)+24)) = lm | base.I64_extend_i32_u(a0+8)
	*(*int64)(unsafe.Add(a, uint32(a0)+16)) = lm | base.I64_extend_i32_u(a0+12)
	Fn8594(m, 16778292, a0+16, 19772988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fb:
	tg = m.G0
	aZ = tg - 32
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ft
	ll = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = ll | base.I64_extend_i32_u(aZ+12)
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = ll | base.I64_extend_i32_u(aZ+8)
	Fn8594(m, 17041540, aZ+16, 19771420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	c8 = 19772876
	tf = m.G0
	x = tf - 32
	m.G0 = x
	if uint32(b0) < uint32(bI) {
		goto fd
	}
	if uint32(b0) < uint32(bJ) {
		goto fe
	}
	dB = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bI) <= uint32(bJ) {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bJ
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dB | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = dB | base.I64_extend_i32_u(x+8)
	Fn8594(m, 16778123, x+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c1
	lh = 32
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(int32(4957))<<(uint(lh)%64) | base.I64_extend_i32_u(j+4)
	li = base.I64_extend_i32_u(int32(4637)) << (uint(lh) % 64)
	jZ = 12
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = li | base.I64_extend_i32_u(j+jZ)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = li | base.I64_extend_i32_u(j+8)
	td = m.G0
	aY = td - 32
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = 16778853
	te = 1
	*(*uint16)(unsafe.Add(a, uint32(aY)+28)) = uint16(te)
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = 19772972
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = aY + jZ
	Fn11145(m, aY+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	tc = m.G0
	aX = tc - 32
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c2
	lg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = lg | base.I64_extend_i32_u(aX+8)
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = lg | base.I64_extend_i32_u(aX+12)
	Fn8594(m, 16778292, aX+16, 19773036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	if c == d {
		p = D
		goto f
	}
	goto h
fh:
	Fn8672(m, 19631636, 43, 19771404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	s2 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	s3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if fM != s4 {
		goto aa
	}
	s5 = m.G0
	bN = s5 - 16
	m.G0 = bN
	fN = 4
	jW = *(*int32)(unsafe.Add(a, uint32(b)))
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jX = jW << 1
	if uint32(fN) < uint32(jX) {
		goto fi
	}
	fO = fN
fj:
	Fn11529(m, bN+fN, jW, s6, fO, 4, 12)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if s7 != 1 {
		goto fk
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	s9 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	Fn8633(m, s8, s9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	jE = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if jE == 0 {
		goto h
	}
	fC = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(fC)))
	jG = 2
	c4 = jE << (uint(jG) % 32)
	fD = int32(uint32(c4+-4) >> (uint(jG) % 32))
	sP = *(*int32)(unsafe.Add(a, uint32(b)))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(fD) <= uint32(sP-fE) {
		ck = fE
		goto ab
	}
	sQ = m.G0
	bM = sQ - 16
	m.G0 = bM
	fF = fD + fE
	if uint32(fD) <= uint32(fF) {
		goto fl
	}
	jH = 0
	Fn8633(m, jH, jH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	jz = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if uint32(bE) <= uint32(fx) {
		p = jz
		goto f
	}
	jA = fr + fx<<2
	sG = *(*int32)(unsafe.Add(a, uint32(jA)))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sH = *(*int32)(unsafe.Add(a, uint32(b)))
	if fy != sH {
		goto ac
	}
	sI = m.G0
	bL = sI - 16
	m.G0 = bL
	fz = 4
	jB = *(*int32)(unsafe.Add(a, uint32(b)))
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jC = jB << 1
	if uint32(fz) < uint32(jC) {
		goto fm
	}
	fA = fz
fn:
	Fn11529(m, bL+fz, jB, sJ, fA, 4, 12)
	a = m.M
	sK = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if sK != 1 {
		goto fo
	}
	sL = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	sM = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	Fn8633(m, sL, sM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	D = *(*int32)(unsafe.Add(a, uint32(af)+4))
	r0 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	switch base.I32_ctz(r0) {
	default:
		goto h
	case 1:
		goto fg
	case 2:
		goto fp
	case 3:
		goto fq
	case 4:
		goto fr
	case 5:
		goto fs
	case 6:
		goto ft
	case 7:
		goto fu
	case 8:
		goto fv
	case 9:
		goto fw
	case 10:
		goto fx
	case 11:
		goto fy
	case 12:
		goto fz
	case 13:
		goto fA
	case 14:
		goto fB
	case 15:
		goto fC
	case 16:
		goto fD
	case 17:
		goto fE
	}
e6:
	rX = m.G0
	aU = rX - 32
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = jp
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = W
	ld = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = ld | base.I64_extend_i32_u(aU+8)
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = ld | base.I64_extend_i32_u(aU+12)
	Fn8594(m, 16778292, aU+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fF:
	if jq&1 == 0 {
		goto h
	}
	p = D
	goto f
fq:
	if c == d {
		p = D
		goto f
	}
	if uint32(d) <= uint32(c) {
		goto fG
	}
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(G)+352)))
	if sD == sE {
		p = D
		goto f
	}
	goto h
fp:
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(G)+352)))
	if sB == sC {
		p = D
		goto f
	}
	goto h
fE:
	st = m.G0
	L = st - 32
	m.G0 = L
	if uint32(d) <= uint32(c) {
		goto r
	}
	fu = F + c
	ag = int32(*(*int8)(unsafe.Add(a, uint32(fu))))
	if ag <= -1 {
		goto fH
	}
	jy = ag & 255
fI:
	sA = Fn11527(m, jy)
	a = m.M
	bK = sA&255 ^ 1
n:
	m.G0 = L + 32
	if bK&255 != 0 {
		p = D
		goto f
	}
	goto h
fD:
	ss = Fn11523(m, F, d, c)
	a = m.M
	if ss&255 != 0 {
		p = D
		goto f
	}
	goto h
fC:
	if uint32(d) <= uint32(c) {
		p = D
		goto f
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(sq)+uint32(_consts[134]))))
	if sr == 0 {
		p = D
		goto f
	}
	goto h
fB:
	so = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(so)+uint32(_consts[134]))))
	if sp == 0 {
		p = D
		goto f
	}
	goto h
fA:
	sn = Fn11522(m, F, d, c)
	a = m.M
	if sn&255 != 0 {
		p = D
		goto f
	}
	goto h
fz:
	sm = Fn11521(m, F, d, c)
	a = m.M
	if sm&255 != 0 {
		p = D
		goto f
	}
	goto h
fy:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(si)+uint32(_consts[134]))))
	if uint32(d) <= uint32(c) {
		js = 1
		goto fJ
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(sk)+uint32(_consts[134]))))
	js = sl ^ 1
fJ:
	if sj&1 == 0 {
		goto h
	}
	if js&1 != 0 {
		p = D
		goto f
	}
	goto h
fx:
	if uint32(d) <= uint32(c) {
		goto h
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(se)+uint32(_consts[134]))))
	if sf != 0 {
		goto h
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(sg)+uint32(_consts[134]))))
	if sh&1 != 0 {
		p = D
		goto f
	}
	goto h
fw:
	sd = Fn11520(m, F, d, c)
	a = m.M
	if sd&255 != 0 {
		p = D
		goto f
	}
	goto h
fv:
	sc = Fn11519(m, F, d, c)
	a = m.M
	if sc&255 != 0 {
		p = D
		goto f
	}
	goto h
fu:
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(r9)+uint32(_consts[134]))))
	if uint32(d) <= uint32(c) {
		goto fK
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(sa)+uint32(_consts[134]))))
	if jr&255 == sb {
		p = D
		goto f
	}
	goto h
ft:
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(r6)+uint32(_consts[134]))))
	if uint32(d) <= uint32(c) {
		goto fF
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(r7)+uint32(_consts[134]))))
	if jq&255 != r8 {
		p = D
		goto f
	}
	goto h
fs:
	if c == d {
		p = D
		goto f
	}
	if uint32(d) <= uint32(c) {
		goto fL
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch r3 + -10 {
	case 0:
		goto fM
	default:
		goto h
	case 3:
		p = D
		goto f
	}
fr:
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch r1 + -10 {
	case 0:
		p = D
		goto f
	default:
		goto h
	case 3:
	}
	if uint32(d) <= uint32(c) {
		p = D
		goto f
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if r2 != 10 {
		p = D
		goto f
	}
	goto h
fM:
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if r5 != 13 {
		p = D
		goto f
	}
	goto h
fL:
	r4 = m.G0
	aV = r4 - 32
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = c
	le = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aV)+24)) = le | base.I64_extend_i32_u(aV+8)
	*(*int64)(unsafe.Add(a, uint32(aV)+16)) = le | base.I64_extend_i32_u(aV+12)
	Fn8594(m, 16778292, aV+16, 19769444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	if jr&1 == 0 {
		p = D
		goto f
	}
	goto h
r:
	bK = 1
	goto n
fN:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	cj = 0
	if uint32(ag) < 4294967232 {
		bK = cj
		goto n
	}
	c3 = d - c
	if 4294967264 <= uint32(ag) {
		goto fO
	}
	fv = 2
fP:
	if uint32(fv) <= uint32(c3) {
		ju = fv
		goto ad
	}
	bK = cj
	goto n
ad:
	Fn8838(m, L+12, fu, ju)
	a = m.M
	su = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if su != 0 {
		bK = cj
		goto n
	}
	sv = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if sv == 0 {
		goto fQ
	}
	if 4294967264 <= uint32(ag) {
		goto fR
	}
	fw = 2
fS:
	if uint32(fw) <= uint32(c3) {
		jw = fw
		goto ae
	}
	goto r
fT:
	if 4294967287 < uint32(ag) {
		bK = cj
		goto n
	}
	jt = 4
	if uint32(c3) < uint32(jt) {
		bK = cj
		goto n
	}
	ju = jt
	goto ad
fO:
	if 4294967280 <= uint32(ag) {
		goto fT
	}
	fv = 3
	goto fP
ae:
	Fn8838(m, L+12, fu, jw)
	a = m.M
	sw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if sw != 0 {
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(L)+16))
	sx = *(*int32)(unsafe.Add(a, uint32(L)+20))
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = jx + sx
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = jx
	Fn11528(m, L, L+24)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, uint32(L)))
	if sy != 1 {
		goto fN
	}
	sz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jy = sz
	goto fI
fU:
	if 4294967287 < uint32(ag) {
		goto r
	}
	jv = 4
	if uint32(c3) < uint32(jv) {
		goto r
	}
	jw = jv
	goto ae
fR:
	if 4294967280 <= uint32(ag) {
		goto fU
	}
	fw = 3
	goto fS
fQ:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	sF = m.G0
	aW = sF - 32
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = c
	lf = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = lf | base.I64_extend_i32_u(aW+8)
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = lf | base.I64_extend_i32_u(aW+12)
	Fn8594(m, 16778292, aW+16, 19769808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	sO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fB = sO + fy*12
	*(*int32)(unsafe.Add(a, uint32(fB)+8)) = sG
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = fx
	jD = 1
	*(*int32)(unsafe.Add(a, uint32(fB))) = jD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fy + jD
	if bT == 0 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(jA))) = bT
	p = jz
	goto f
fm:
	fA = jC
	goto fn
fo:
	sN = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sN
	m.G0 = bL + 16
	goto ac
ab:
	if c4 != 4 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	p = jF
	goto f
fW:
	sW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ck = sW
	goto ab
fl:
	fG = 4
	jI = *(*int32)(unsafe.Add(a, uint32(b)))
	sR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jJ = jI << 1
	if uint32(fF) < uint32(jJ) {
		goto fX
	}
	fH = fF
fY:
	if uint32(fH) < uint32(fG) {
		goto fZ
	}
	fI = fH
f0:
	Fn11529(m, bM+fG, jI, sR, fI, 4, 12)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if sS != 1 {
		goto f1
	}
	sT = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	sU = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	Fn8633(m, sT, sU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	fH = jJ
	goto fY
fZ:
	fI = fG
	goto f0
f1:
	sV = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sV
	m.G0 = bM + 16
	goto fW
fV:
	jK = fC + c4
	jL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jM = c4 + -8
	fJ = (int32(uint32(jM)>>2) + 1) & 3
	if fJ != 0 {
		goto f2
	}
	jR = jK
	c6 = ck
f3:
	if uint32(jM) < 12 {
		jV = c6
		goto f4
	}
	cl = jR
	X = jL + c6*12
	jS = c6
f5:
	jT = 4
	sY = *(*int32)(unsafe.Add(a, uint32(cl+-4)))
	*(*int32)(unsafe.Add(a, uint32(X+jT))) = sY
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = c7
	sZ = *(*int32)(unsafe.Add(a, uint32(cl+-8)))
	*(*int32)(unsafe.Add(a, uint32(X+16))) = sZ
	*(*int32)(unsafe.Add(a, uint32(X+12))) = c7
	s0 = *(*int32)(unsafe.Add(a, uint32(cl+-12)))
	*(*int32)(unsafe.Add(a, uint32(X+28))) = s0
	*(*int32)(unsafe.Add(a, uint32(X+24))) = c7
	fL = cl + -16
	s1 = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(X+40))) = s1
	*(*int32)(unsafe.Add(a, uint32(X+36))) = c7
	jU = jS + jT
	if fL != fC+4 {
		cl = fL
		X = X + 48
		jS = jU
		goto f5
	}
	jV = jU
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jV
	p = jF
	goto f
f2:
	jN = 12
	jO = jK
	c5 = jL + ck*jN
	jP = fJ * jN
f6:
	fK = jO + -4
	sX = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(c5+4))) = sX
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	jQ = jP + -12
	if jQ != 0 {
		jO = fK
		c5 = c5 + 12
		jP = jQ
		goto f6
	}
	jR = fK
	c6 = ck + fJ
	goto f3
aa:
	tb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jY = tb + fM*12
	*(*int32)(unsafe.Add(a, uint32(jY)+4)) = s2
	*(*int32)(unsafe.Add(a, uint32(jY))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fM + 1
	p = s3
	goto f
fi:
	fO = jX
	goto fj
fk:
	ta = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ta
	m.G0 = bN + 16
	goto aa
ff:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b0
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dB | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = dB | base.I64_extend_i32_u(x+8)
	Fn8594(m, 16778798, x+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b0
	lk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = lk | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = lk | base.I64_extend_i32_u(x+8)
	Fn8594(m, 16778798, x+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b0
	lj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = lj | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = lj | base.I64_extend_i32_u(x+8)
	Fn8594(m, 16778741, x+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bZ
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dC | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dC | base.I64_extend_i32_u(y+8)
	Fn8594(m, 16778798, y+16, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bZ
	lq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = lq | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = lq | base.I64_extend_i32_u(y+8)
	Fn8594(m, 16778798, y+16, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bZ
	lp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = lp | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = lp | base.I64_extend_i32_u(y+8)
	Fn8594(m, 16778741, y+16, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bR
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dD | base.I64_extend_i32_u(z+12)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = dD | base.I64_extend_i32_u(z+8)
	Fn8594(m, 16778798, z+16, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bR
	ls = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = ls | base.I64_extend_i32_u(z+12)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ls | base.I64_extend_i32_u(z+8)
	Fn8594(m, 16778798, z+16, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bR
	lr = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = lr | base.I64_extend_i32_u(z+12)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = lr | base.I64_extend_i32_u(z+8)
	Fn8594(m, 16778741, z+16, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
