//go:build !arm64 && !amd64

package p23

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p22"
	"unsafe"
)

func Fn361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, b, g, d, e, h, i, j, k, l, n, o, p, q int32
	_ = q
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(c)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(g)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(d)
	if l3 == c {
	} else {
		if d&255 != 0 {
			e = 2
		} else {
			e = 1
		}
		h = 61
		*(*uint8)(unsafe.Add(a, uint32(b+12+e))) = uint8(h)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = m.G13
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_Format(m, p, n+104640, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn2985(m *base.Module, l0 int32) int32 {
	a := m.M
	var C0, b, C1, kO, C2, C3, C4, kP, kQ, gv, eg, kR, kS, kT, kU, kV int32
	var kW, iw, C5, C6, C7, C8, ix, iy, kX, C9, iz, Da, ah, iA, Db, kY int32
	var iB, kZ, k0, iC, k1, k2, iD, aA, fA, k3, k4, iE, Dc, Dd, eh, gw int32
	var c5, De, Df, k5, k6, Dg, k7, k8, iF, fB, Dh, Di, iG, iH, gx, iI int32
	var gy, gz, iJ, iK, gA, iL, Dj, Dk, k9, la, gB, Dl, gC, lb, lc, Dm int32
	var ld, le, iM, gD, lf, Dn, lg, lh, iN, li, lj, lk, ll, lm, iO, Do int32
	var Dp, Dq, ln, Dr, lo, fC, lp, lq, lr, ls, Ds, Dt, iP, Du, Dv, Dw int32
	var lt, fD, lu, lv, Dx, Dy, Dz, DA, DB, lw, iQ, DC, DD, DE, DF, iR int32
	var DG, DH, lx, ly, DI, DJ, lz, DK, lA, DL, lB, DM, lC, DN, lD, DO int32
	var lE, DP, lF, DQ, iS, e, DR, c6, ai, lG, DS, lH, ei, lI, DT, DU int32
	var DV, lJ, lK, lL, lM, lN, DW, iT, DX, c7, lO, DY, lP, ej, lQ, DZ int32
	var D0, D1, lR, lS, lT, lU, D2, lV, iU, c8, lW, D3, lX, ek, lY, D4 int32
	var D5, D6, lZ, l1, l2, l3, iV, D7, D8, iW, D9, bq, l4, l5, gE, l6 int32
	var el, l7, Ea, Eb, Ec, l8, l9, em, ma, Ed, Ee, Ef, mb, mc, md, me int32
	var iX, Eg, Eh, iY, Ei, br, mf, mg, gF, mh, en, mi, Ej, Ek, El, mj int32
	var mk, eo, ml, Em, En, Eo, mm, mn, mo, mp, fE, Ep, Eq, Er, Es, iZ int32
	var Et, D, gG, mq, mr, ms, cp, mt, ep, mu, Eu, Ev, Ew, mv, mw, eq int32
	var mx, Ex, Ey, Ez, my, mz, er, mA, EA, EB, EC, mB, mC, es, mD, ED int32
	var EE, EF, mE, mF, mG, mH, mI, EG, i0, EH, c9, mJ, EI, EJ, et, mK int32
	var mL, EK, EL, EM, mM, mN, mO, mP, i1, EN, EO, mQ, EP, da, mR, EQ int32
	var mS, eu, mT, ER, ES, ET, mU, mV, mW, mX, i2, EU, EV, mY, EW, db int32
	var mZ, EX, m0, ev, m1, EY, EZ, E0, m2, m3, m4, m5, E1, E2, bM, E3 int32
	var E4, E5, m6, E6, m7, m8, m9, cq, na, nb, E7, E8, E9, nc, nd, Fa int32
	var Fb, Fc, ne, nf, ng, cr, nh, ni, Fd, Fe, Ff, nj, nk, Fg, Fh, Fi int32
	var nl, nm, nn, bs, no, i3, Fj, Fk, Fl, np, Fm, Fn, Fo, nq, nr, Fp int32
	var Fq, Fr, ns, nt, nu, ao, nv, fF, Fs, Ft, Fu, nw, Fv, Fw, Fx, nx int32
	var Fy, Fz, FA, ny, FB, FC, FD, nz, nA, FE, FF, FG, nB, nC, nD, aU int32
	var nE, FH, FI, FJ, gH, i4, FK, FL, dc, FM, FN, FO, FP, FQ, nF, FR int32
	var nG, nH, nI, nJ, FS, FT, FU, nK, nL, nM, cs, nN, nO, FV, FW, FX int32
	var nP, nQ, FY, FZ, F0, nR, nS, F1, F2, dd, F3, q, nT, nU, i5, nV int32
	var F4, F5, de, F6, F7, F8, F9, Ga, nW, Gb, nX, nY, nZ, Gc, Gd, Ge int32
	var n0, Gf, Gg, Gh, n1, Gi, Gj, Gk, n2, Gl, Gm, Gn, n3, Go, Gp, Gq int32
	var n4, Gr, Gs, Gt, n5, n6, Gu, Gv, Gw, n7, n8, Gx, Gy, df, Gz, bt int32
	var n9, oa, gI, ob, GA, GB, dg, GC, GD, GE, GF, GG, oc, GH, od, oe int32
	var of, og, GI, GJ, GK, oh, oi, GL, GM, dh, GN, ap, oj, ok, di, ol int32
	var GO, GP, dj, GQ, GR, GS, GT, GU, om, GV, on, oo, op, GW, GX, dk int32
	var GY, GZ, G2, G4, G9, oq, Ha, or, os, ot, ou, Hb, Hc, Hd, ov, ow int32
	var He, Hf, dl, Hg, aB, ox, oy, ew, i6, Hh, Hi, dm, Hj, Hk, Hl, Hm int32
	var Hn, oz, Ho, oA, oB, i7, Hp, Hq, dn, Hr, Hs, Ht, Hu, Hv, oC, Hw int32
	var oD, oE, oF, oG, Hx, Hy, Hz, oH, oI, HA, HB, do, HC, aC, oJ, oK int32
	var ex, i8, HD, HE, dp, HF, HG, HH, HI, HJ, oL, HK, oM, oN, i9, HL int32
	var HM, dq, HN, HO, HP, HQ, HR, oO, HS, oP, oQ, oR, oS, HT, HU, HV int32
	var oT, oU, HW, HX, dr, HY, aD, oV, oW, ey, ja, HZ, H0, ds, H1, H2 int32
	var H3, H4, H5, oX, H6, oY, oZ, jb, H7, H8, dt, H9, Ia, Ib, Ic, Id int32
	var o0, Ie, o1, o2, o3, o4, If, Ig, Ih, o5, o6, Ii, Ij, ez, o7, o8 int32
	var Ik, Il, Im, o9, pa, In, Io, du, Ip, bu, pb, pc, gJ, pd, Iq, Ir int32
	var dv, Is, It, Iu, Iv, Iw, pe, Ix, pf, pg, ph, pi, Iy, Iz, IA, pj int32
	var pk, IB, IC, dw, ID, aE, pl, pm, eA, jc, IE, IF, dx, IG, IH, II int32
	var IJ, IK, pn, IL, po, pp, jd, IM, IN, dy, IO, IP, IQ, IR, IS, pq int32
	var IT, pr, ps, pt, pu, IU, IV, IW, pv, pw, px, aq, py, pz, IX, IY int32
	var IZ, pA, I0, I1, I2, gK, je, I3, I4, dz, I5, I6, I7, I8, I9, pB int32
	var Ja, pC, pD, pE, pF, Jb, Jc, Jd, pG, pH, Je, Jf, dA, Jg, bv, pI int32
	var pJ, gL, pK, Jh, Ji, dB, Jj, Jk, Jl, Jm, Jn, pL, Jo, pM, pN, pO int32
	var pP, Jp, Jq, Jr, pQ, pR, Js, Jt, dC, Ju, bw, pS, pT, gM, pU, Jv int32
	var Jw, dD, Jx, Jy, Jz, JA, JB, pV, JC, pW, pX, pY, pZ, JD, JE, JF int32
	var p0, p1, JG, JH, eB, p2, p3, JI, JJ, JK, p4, p5, JL, JM, eC, p6 int32
	var p7, JN, JO, JP, p8, p9, JQ, JR, dE, JS, bx, qa, qb, gN, qc, JT int32
	var JU, dF, JV, JW, JX, JY, JZ, qd, J0, qe, qf, qg, qh, J1, J2, J3 int32
	var qi, qj, J4, J5, dG, J6, by, qk, ql, gO, qm, J7, J8, dH, J9, Ka int32
	var Kb, Kc, Kd, qn, Ke, qo, qp, qq, qr, Kf, Kg, Kh, qs, qt, Ki, Kj int32
	var eD, qu, qv, Kk, Kl, Km, qw, qx, Kn, Ko, eE, qy, qz, Kp, Kq, Kr int32
	var qA, qB, Ks, Kt, eF, qC, qD, Ku, Kv, Kw, qE, qF, qG, ct, qH, qI int32
	var Kx, Ky, Kz, qJ, qK, KA, KB, KC, qL, qM, qN, r, qO, eG, KD, KE int32
	var KF, qP, KG, KH, KI, qQ, KJ, KK, KL, qR, KM, KN, KO, qS, KP, KQ int32
	var KR, qT, KS, KT, KU, jf, qU, KV, KW, dI, gP, gQ, gR, gS, KX, KY int32
	var KZ, K0, K1, qV, K2, qW, qX, qY, qZ, K3, K4, K5, q0, q1, q2, K6 int32
	var K7, fG, K8, jg, eH, q3, q4, E, q5, q6, K9, La, Lb, q7, q8, Lc int32
	var Ld, eI, Le, Lf, g, q9, ra, Lg, Lh, eJ, w, Li, Lj, i, rb, rc int32
	var rd, Lk, Ll, eK, x, Lm, Ln, k, re, rf, Lo, Lp, eL, z, Lq, Lr int32
	var n, rg, rh, Ls, Lt, eM, C, Lu, Lv, p, ri, rj, Lw, Lx, eN, Ly int32
	var Lz, c, rk, rl, LA, LB, eO, rm, rn, LC, LD, d, aj, ro, rp, LE int32
	var LF, eP, LG, LH, f, ar, rq, rr, LI, LJ, eQ, LK, LL, h, aF, rs int32
	var rt, LM, LN, eR, LO, LP, j, aV, ru, rv, LQ, LR, eS, LS, LT, l int32
	var bg, rw, rx, LU, LV, eT, LW, LX, o, bz, ry, rz, LY, LZ, eU, L0 int32
	var L3, s, bN, rA, rB, L5, L7, eV, Ma, Mb, u, cu, rC, rD, Mc, Md int32
	var eW, Me, Mf, A, dJ, rE, rF, Mg, Mh, eX, Mi, Mj, F, eY, rG, rH int32
	var Mk, Ml, eZ, Mm, Mn, as, fH, rI, rJ, Mo, Mp, e0, Mq, Mr, aW, gT int32
	var rK, rL, Ms, Mt, e1, Mu, Mv, bA, jh, rM, rN, Mw, Mx, e2, My, Mz int32
	var cv, rO, rP, rQ, MA, MB, e3, MC, MD, e4, rR, rS, e5, rT, rU, rV int32
	var rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb int32
	var sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr int32
	var ss, st, su, sv, sw, sx, sy, sz, sA, ME, MF, MG, sB, sC, gU, MH int32
	var MI, aX, sD, MJ, MK, sE, sF, sG, sH, gV, fI, ML, sI, fJ, MM, gW int32
	var ji, gX, gY, sJ, gZ, fK, t, bO, MN, MO, sK, MP, jj, sL, jk, sM int32
	var jl, sN, jm, sO, sP, MQ, MR, MS, ak, sQ, sR, jn, bP, sS, sT, MT int32
	var MU, MV, sU, sV, MW, MX, MY, jo, fL, MZ, M0, M1, M2, cw, M3, fM int32
	var sW, sX, M4, M5, M6, aY, sY, sZ, jp, bQ, s0, s1, M7, M8, M9, s2 int32
	var s3, Na, Nb, Nc, jq, fN, Nd, Ne, Nf, Ng, cx, Nh, fO, s4, s5, Ni int32
	var Nj, Nk, al, s6, s7, jr, bR, s8, s9, Nl, Nm, Nn, ta, tb, No, Np int32
	var Nq, js, fP, Nr, Ns, Nt, Nu, cy, Nv, fQ, tc, td, Nw, Nx, Ny, aZ int32
	var te, tf, Nz, NA, dK, tg, cz, th, ti, NB, NC, ND, jt, fR, NE, NF int32
	var NG, NH, dL, NI, fS, tj, e6, tk, tl, tm, tn, to, tp, tq, NJ, NK int32
	var NL, a0, tr, ts, tt, bB, tu, tv, NM, NN, NO, tw, tx, NP, NQ, NR int32
	var ty, tz, NS, NT, NU, ju, fT, NV, NW, NX, NY, cA, NZ, fU, tA, tB int32
	var N0, N1, N2, tC, tD, bh, tE, jv, tF, N3, N4, N5, tG, tH, N6, N7 int32
	var N8, tI, fV, N9, Oa, Ob, Oc, cB, e7, Od, fW, tJ, tK, Oe, Of, Og int32
	var a1, tL, tM, tN, bi, tO, tP, Oh, Oi, Oj, tQ, tR, Ok, Ol, Om, tS int32
	var tT, On, Oo, Op, tU, tV, Oq, Or, Os, jw, fX, Ot, Ou, Ov, Ow, cC int32
	var Ox, fY, tW, tX, Oy, Oz, OA, tY, tZ, e8, dM, t0, t1, OB, OC, OD int32
	var t2, t3, t4, cD, jx, cE, t5, t6, t7, t8, t9, ua, ub, uc, ud, g0 int32
	var ue, dN, uf, dO, ug, uh, ui, uj, uk, ul, um, un, fZ, uo, bC, jy int32
	var am, jz, a2, jA, at, G, g1, up, OE, OF, uq, ur, g2, us, OG, ut int32
	var jB, uu, uv, f0, OH, OI, OJ, OK, jC, uw, ux, uy, OL, OM, ON, g3 int32
	var uz, jD, uA, uB, jE, uC, f1, f2, uD, uE, a3, uF, uG, OO, jF, dP int32
	var f3, uH, OP, OQ, bj, uI, uJ, uK, uL, uM, bD, bS, uN, uO, OR, OS int32
	var OT, a4, uP, uQ, uR, uS, OU, OV, OW, aG, uT, uU, OX, OY, a5, aH int32
	var uV, OZ, O0, uW, uX, uY, uZ, g4, f4, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, u8, u9, O1, va, e9, O2, g5, g6, g7, jG, vb, g8, f5, au, bT int32
	var O3, O4, vc, O5, jH, vd, jI, ve, jJ, vf, jK, vg, vh, O6, O7, O8 int32
	var a6, vi, vj, fa, g9, vk, vl, O9, Pa, Pb, f6, vm, vn, vo, Pc, Pd int32
	var fb, Pe, Pf, fc, bk, a7, bE, vp, vq, vr, vs, vt, Pg, Ph, f7, bl int32
	var Pi, Pj, ha, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG int32
	var vH, vI, vJ, vK, vL, vM, a8, vN, vO, vP, vQ, vR, vS, vT, vU, vV int32
	var vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7, v8, v9, wa, wb int32
	var wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr int32
	var ws, wt, wu, wv, ww, wx, wy, wz, hb, wA, wB, wC, Pk, wD, wE, Pl int32
	var Pm, Pn, aI, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, jL, jM, hv, bU, fd, f8, f9, ga, wF, wG int32
	var wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW int32
	var wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc int32
	var xd, xe, xf, xg, xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs int32
	var xt, xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI int32
	var xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY int32
	var xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc, yd, ye int32
	var yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu int32
	var yv, yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK int32
	var yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0 int32
	var y1, y2, y3, gb, gc, gd, y4, y5, y6, y7, hw, y8, y9, za, zb, zc int32
	var zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, ge, aJ, aK, hx int32
	var cF, cG, cH, gf, gg, gh, gi, jN, bF, bG, bH, bI, bV, zp, zq, zr int32
	var hy, hz, hA, cI, cJ, cK, cL, cM, zs, bW, bX, bY, zt, a9, ba, v int32
	var bb, Po, Pp, Pq, Pr, bJ, bK, bL, y, gj, gk, gl, dQ, dR, dS, dT int32
	var dU, aL, aM, aN, aO, aP, jO, bm, bn, bo, zu, zv, zw, zx, fe, bc int32
	var bd, be, bf, gm, jP, jQ, jR, jS, hB, aQ, aR, zy, ff, fg, fh, fi int32
	var av, aw, ax, ay, az, zz, gn, gp, gq, gr, gs, gt, gu, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, zA, zB, zC, zD, zE, zF, zG, zH, zI, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, zJ, zK, zL, zM, zN, zO int32
	var zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4 int32
	var z5, z6, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak int32
	var Al, Am, An, Ao, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg int32
	var kh, ki, kj, kk, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax, Ay, Az, AA int32
	var AB, AC, AD, AE, AF, cN, B, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, AG int32
	var AH, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, AI, AJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, aS, aT, AK, bp, AL, AM int32
	var AN, AO, AP, AQ, AR, AS, AT, AU, AV, AW, AX, AY, AZ, A0, A1, A2 int32
	var A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, dV int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, Bi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im int32
	var in, io, ip, kJ, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu int32
	var Bv, Bw, Bx, By, Bz, BA, BB, BC, BD, BE, Ps, Pt, Pu, kK, BF, BG int32
	var BH, iq, ir, ag, c3, c4, an, BI, BJ, BK, BL, BM, BN, BO, BP, BQ int32
	var BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3, B4, B5, B6 int32
	var B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, is, dW, cn, dX, it, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, iu, ed int32
	var ee, ef, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, Cu int32
	var Cv, Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK int32
	var CL, CM, CN, CO, CP, CQ, CR, CS, CT, CU, Pv, CV, Pw, Px, kL, CW int32
	var iv, Py, CX, CY, Pz, PA, PB, PC, co, PD, PE, CZ, kM, kN int32
	_, _, _, _, _, _, _, _, _, _, _ = C9, M3, Nh, Nv, NI, NZ, Od, Ox, OK, ON, Pn
	C0 = m.G0
	b = C0 - 304
	m.G0 = b
	C1 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[0])))
	if kO == 0 {
		goto d5
	}
	if kO != l0 {
		goto d6
	}
	kM = 0
	kN = b
aF:
	m.G0 = kN + 304
	return kM
d5:
	kP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kP {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kP + 1
d7:
	kQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[0]))) = l0
	gv = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[1]))) = gv
	eg = 1
	if gv == 0 {
		goto M
	}
	kR = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < kR {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = kR + 1
d8:
	kS = m.G1
	kT = m.Env.PyImport_AddModuleRef(m, kS+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[2]))) = kT
	if kT == 0 {
		goto M
	}
	kU = m.G1
	kV = m.Env.PyImport_AddModuleRef(m, kU+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[3]))) = kV
	if kV == 0 {
		goto M
	}
	kW = 0
	iw = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[0])))
	C6 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[2])))
	C7 = m.Env.PyObject_SetAttrString(m, C5, iw+79008, C6)
	a = m.M
	if C7 < kW {
		c3 = kW
		c4 = eg
		goto q
	}
	C8 = m.G7
	ix = *(*int32)(unsafe.Add(a, uint32(C8)))
	if ix&-65536 == 51314688 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = int32(uint32(ix) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+84))) = int32(uint32(ix)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 64424509443
	iy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iy + 59368
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iy + 43003
	kX = b + 96
	C9 = m.Env.PyOS_snprintf(m, kX, int32(200), iy+57353, b+64)
	a = m.M
	iz = 0
	Da = m.Env.PyErr_WarnEx(m, iz, kX, int32(1))
	a = m.M
	if iz <= Da {
		goto aG
	}
	ah = 0
	BI = iz
	BJ = ah
	BK = 1
	BL = ah
	BM = ah
	BN = ah
	BO = ah
	BP = ah
	BQ = ah
	BR = ah
	BS = ah
	BT = ah
	BU = ah
	BV = ah
	BW = ah
	BX = ah
	BY = ah
d9:
	BZ = BI
	B0 = BJ
	B1 = BK
	B2 = BL
	B3 = BM
	B4 = BN
	B5 = BO
	B6 = BP
	B7 = BQ
	B8 = BR
	B9 = BS
	Ca = BT
	Cb = BU
	Cc = BV
	Cd = BW
	Ce = BX
	Cf = BY
	Cg = 0
ea:
	is = 0
	dW = BZ
	cn = b
	dX = B0
	it = B1
	dY = B2
	dZ = B3
	d0 = B4
	d1 = B5
	d2 = B6
	d3 = B7
	d4 = B8
	d5 = B9
	d6 = Ca
	d7 = Cb
	d8 = Cc
	d9 = Cd
	ea = Ce
	eb = Cf
	ec = Cg
	iu = is
	ed = is
	ee = is
	ef = is
N:
	if ef == 0 {
		goto O
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < Ch {
		goto O
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = Ci
	if Ci != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
O:
	if ed == 0 {
		goto P
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < Cj {
		goto P
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = Ck
	if Ck != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
P:
	if ee == 0 {
		goto Q
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < Cl {
		goto Q
	}
	Cm = Cl + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = Cm
	if Cm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
Q:
	if ec == 0 {
		goto R
	}
	Cn = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < Cn {
		goto R
	}
	Co = Cn + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = Co
	if Co != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
R:
	if dW == 0 {
		goto S
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < Cp {
		goto S
	}
	Cq = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = Cq
	if Cq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
S:
	if dX == 0 {
		goto T
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < Cr {
		goto T
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = Cs
	if Cs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
T:
	if dY == 0 {
		goto U
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Ct {
		goto U
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = Cu
	if Cu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
U:
	if dZ == 0 {
		goto V
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < Cv {
		goto V
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = Cw
	if Cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
V:
	if d0 == 0 {
		goto W
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < Cx {
		goto W
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = Cy
	if Cy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
W:
	if d1 == 0 {
		goto X
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Cz {
		goto X
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = CA
	if CA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
X:
	if d2 == 0 {
		goto Y
	}
	CB = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < CB {
		goto Y
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = CC
	if CC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
Y:
	if d3 == 0 {
		goto Z
	}
	CD = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < CD {
		goto Z
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = CE
	if CE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
Z:
	if d4 == 0 {
		goto aa
	}
	CF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < CF {
		goto aa
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = CG
	if CG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
aa:
	if d5 == 0 {
		goto ab
	}
	CH = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < CH {
		goto ab
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = CI
	if CI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
ab:
	if d6 == 0 {
		goto ac
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < CJ {
		goto ac
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = CK
	if CK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
ac:
	if d7 == 0 {
		goto ad
	}
	CL = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < CL {
		goto ad
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = CM
	if CM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
ad:
	if d8 == 0 {
		goto ae
	}
	CN = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < CN {
		goto ae
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = CO
	if CO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ae:
	if d9 == 0 {
		goto af
	}
	CP = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < CP {
		goto af
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = CQ
	if CQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
af:
	if ea == 0 {
		goto ag
	}
	CR = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < CR {
		goto ag
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = CS
	if CS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ag:
	if eb == 0 {
		goto ah
	}
	CT = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < CT {
		goto ah
	}
	CU = CT + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = CU
	if CU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
ah:
	Pv = m.G1
	CV = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[0])))
	if CV == 0 {
		goto eb
	}
	Pw = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[1])))
	if iu^1|base.B2i32(Px == 0) != 0 {
		iv = CV
		goto ec
	}
	kL = m.G1
	Fn3004(m, kL+59363, it, kL+2604)
	a = m.M
	CW = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[0])))
	if CW == 0 {
		co = cn
		goto r
	}
	iv = CW
ec:
	Py = m.G1
	*(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[0]))) = 0
	CX = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < CX {
		co = cn
		goto r
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = CY
	if CY != 0 {
		co = cn
		goto r
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
	co = cn
r:
	PD = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[0])))
	if PE != 0 {
		goto ed
	}
	CZ = -1
ee:
	kM = CZ
	kN = co
	goto aF
d6:
	C2 = m.G1
	C3 = m.G6
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	m.Env.PyErr_SetString(m, C4, C2+103913)
	a = m.M
	kM = -1
	kN = b
	goto aF
q:
	an = 0
	BI = c3
	BJ = an
	BK = c4
	BL = an
	BM = an
	BN = an
	BO = an
	BP = an
	BQ = an
	BR = an
	BS = an
	BT = an
	BU = an
	BV = an
	BW = an
	BX = an
	BY = an
	goto d9
M:
	c3 = 0
	c4 = eg
	goto q
aG:
	iA = 0
	Db = m.G1
	kY = m.Env.PyTuple_New(m, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[4]))) = kY
	if kY == iA {
		c3 = iA
		c4 = eg
		goto q
	}
	iB = 0
	kZ = m.G1
	k0 = m.Env.PyBytes_FromStringAndSize(m, kZ+104795, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[5]))) = k0
	if k0 == iB {
		c3 = iB
		c4 = eg
		goto q
	}
	iC = 0
	k1 = m.G1
	k2 = m.Env.PyUnicode_FromStringAndSize(m, k1+104795, iC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[6]))) = k2
	if k2 == iC {
		c3 = iC
		c4 = eg
		goto q
	}
	iD = 0
	aA = m.Env.PyBytes_FromStringAndSize(m, iD, int32(4584))
	a = m.M
	if aA == iD {
		c3 = iD
		c4 = eg
		goto q
	}
	fA = aA + 16
	k3 = 0
	k4 = k3
	iE = k3
ef:
	Dc = m.G1
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(Dc+268976+iE))))
	eh = k4
	gw = Dd | 65280
	c5 = iE + 1
eg:
	if gw&1 == 0 {
		goto eh
	}
	De = m.G1
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(De+268976+c5))))
	*(*uint8)(unsafe.Add(a, uint32(fA+eh))) = uint8(Df)
	k5 = 1
	gy = eh + k5
	gz = c5 + k5
ei:
	if 4584 <= uint32(gy) {
		goto ej
	}
	if gw&512 == 0 {
		k4 = gy
		iE = gz
		goto ef
	}
	eh = gy
	gw = int32(uint32(gw) >> 1)
	c5 = gz
	goto eg
ej:
	if gz != 3314 {
		goto ek
	}
	iJ = 0
	iK = iJ
	gA = iJ
	iL = iJ
el:
	Dj = m.G1
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(Dj+267920+gA))))
	k9 = Dk & 127
	la = 0
	gB = m.Env.PyUnicode_DecodeUTF8(m, fA+iK, k9, la)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gB
	if gB == la {
		gC = gB
		goto aH
	}
	if uint32(iL) < 39 {
		gC = gB
		goto aH
	}
	m.Env.PyUnicode_InternInPlace(m, b+96)
	a = m.M
	Dl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gC = Dl
aH:
	if gC != 0 {
		goto em
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lb {
		goto ai
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lc
	if lc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ai:
	c3 = 0
	c4 = 1
	goto q
eh:
	k6 = c5 + 2
	Dg = m.G1
	k7 = Dg + 268976 + c5
	k8 = int32(*(*int8)(unsafe.Add(a, uint32(k7))))
	iF = k8 & 255
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(k7+1))))
	if k8 <= -1 {
		goto en
	}
	iG = k6
	iH = iF
	gx = fB
aI:
	iI = gx + 3
	if iI == 0 {
		goto eo
	}
	base.MemoryCopy(m, fA+eh, fA+(eh-(iH+gx))+-3, iI)
eo:
	gy = iI + eh
	gz = iG
	goto ei
en:
	if !(base.I32_extend8_s(fB) < 0) {
		iG = k6
		iH = fB<<2&384 + iF
		gx = fB & 31
		goto aI
	}
	Dh = m.G1
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(Dh+268976+c5+2))))
	iG = c5 + 3
	iH = fB<<7&16256 + iF
	gx = Di
	goto aI
E:
	ag = 0
	BZ = ag
	B0 = ag
	B1 = iq
	B2 = ag
	B3 = ag
	B4 = ag
	B5 = ag
	B6 = ag
	B7 = ag
	B8 = ag
	B9 = ag
	Ca = ag
	Cb = ag
	Cc = ag
	Cd = ag
	Ce = ag
	Cf = ag
	Cg = ir
	goto ea
aJ:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	c3 = 0
	c4 = BH
	goto q
ek:
	Ps = m.G1
	Pt = m.G6
	Pu = *(*int32)(unsafe.Add(a, uint32(Pt)))
	m.Env.PyErr_SetString(m, Pu, Ps+56996)
	a = m.M
	kK = 1
	BF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < BF {
		iq = kK
		ir = 0
		goto E
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = BG
	if BG != 0 {
		iq = kK
		ir = 0
		goto E
	}
	BH = kK
	goto aJ
ep:
	iM = ld
	gD = -40
eq:
	lf = m.G1
	Dn = int32(*(*uint16)(unsafe.Add(a, uint32(lf+268928+gD+40))))
	lg = Dn & 1023
	lh = m.Env.PyBytes_FromStringAndSize(m, fA+iM, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lf+814244+gD+1300))) = lh
	if lh != 0 {
		goto er
	}
	iN = 1
	li = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < li {
		iq = iN
		ir = 0
		goto E
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lj
	if lj != 0 {
		iq = iN
		ir = 0
		goto E
	}
	BH = iN
	goto aJ
em:
	Dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(Dm+814244+gA+264))) = gC
	ld = iK + k9
	le = iL + 1
	if le != 249 {
		iK = ld
		gA = gA + 4
		iL = le
		goto el
	}
	goto ep
es:
	ll = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ll {
		goto aK
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lm
	if lm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aK:
	iO = 264
et:
	Do = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Do+814244+iO)))
	Dq = m.Env.PyObject_Hash(m, Dp)
	a = m.M
	if Dq == -1 {
		goto ai
	}
	ln = iO + 4
	if ln != 1300 {
		iO = ln
		goto et
	}
	Dr = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dr
	lo = 1
	fC = m.Env.PyTuple_Pack(m, lo, b+48)
	a = m.M
	if fC == 0 {
		goto eu
	}
	lp = m.G1
	lq = Fn2986(m, 0, lp+684480, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[7]))) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lr {
		iP = lq
		goto ev
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = ls
	if ls != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
ew:
	Ds = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[7])))
	iP = Dt
ev:
	if iP != 0 {
		lt = iP
		goto aL
	}
eu:
	Du = m.Env.PyErr_Occurred(m)
	a = m.M
	if Du == 0 {
		goto ex
	}
	AL = 0
	AM = lo
ey:
	AN = 0
	AO = AN
	AP = AL
	AQ = AM
	AR = AN
ez:
	AS = AO
	AT = AP
	AU = AQ
	AV = AR
	AW = 0
eA:
	AX = AS
	AY = AT
	AZ = AU
	A0 = AV
	A1 = AW
	A2 = 0
eB:
	A3 = AX
	A4 = AY
	A5 = AZ
	A6 = A0
	A7 = A1
	A8 = A2
	A9 = 0
eC:
	Ba = A3
	Bb = A4
	Bc = A5
	Bd = A6
	Be = A7
	Bf = A8
	Bg = A9
	Bh = 0
eD:
	dV = 0
	cO = Ba
	cP = Bb
	cQ = Bc
	cR = Bd
	cS = Be
	cT = Bf
	cU = Bg
	cV = Bh
	cW = dV
	cX = dV
	cY = dV
	cZ = dV
	c0 = dV
	c1 = dV
	c2 = dV
u:
	Bi = 0
	fj = cO
	fk = cP
	fl = cQ
	fm = cR
	fn = cS
	fo = cT
	fp = cU
	fq = cV
	fr = cW
	fs = cX
	ft = cY
	fu = cZ
	fv = c0
	fw = c1
	fx = c2
	fy = Bi
	fz = Bi
y:
	h7 = fj
	h8 = fk
	h9 = fl
	ia = fm
	ib = fn
	ic = fo
	id = fp
	ie = fq
	ig = fr
	ih = fs
	ii = ft
	ij = fu
	ik = fv
	il = fw
	im = fx
	in = fy
	io = fz
	ip = 0
aj:
	kJ = 0
	Bj = h7
	Bk = b
	Bl = h8
	Bm = h9
	Bn = ia
	Bo = ib
	Bp = ic
	Bq = id
	Br = ie
	Bs = ig
	Bt = ih
	Bu = ii
	Bv = ij
	Bw = ik
	Bx = il
	By = im
	Bz = in
	BA = io
	BB = ip
	BC = kJ
	BD = kJ
	BE = kJ
eE:
	dW = Bj
	cn = Bk
	dX = Bl
	it = Bm
	dY = Bn
	dZ = Bo
	d0 = Bp
	d1 = Bq
	d2 = Br
	d3 = Bs
	d4 = Bt
	d5 = Bu
	d6 = Bv
	d7 = Bw
	d8 = Bx
	d9 = By
	ea = Bz
	eb = BA
	ec = BB
	iu = 1
	ed = BC
	ee = BD
	ef = BE
	goto N
er:
	lk = gD + 4
	if lk != 0 {
		iM = iM + lg
		gD = lk
		goto eq
	}
	goto es
aL:
	fD = 0
	lu = m.G1
	lv = Fn2986(m, lt, lu+684568, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[8]))) = lv
	if lv != 0 {
		goto eF
	}
	Dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dx != 0 {
		bp = fD
		goto k
	}
eF:
	Dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dy != 0 {
		bp = fD
		goto k
	}
	Dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dz != 0 {
		bp = fD
		goto k
	}
	DA = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[9])))
	if DB == 0 {
		goto aM
	}
	lw = 0
	iQ = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[0])))
	DD = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[10])))
	DE = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[11])))
	DF = m.Env.PyObject_SetAttr(m, DC, DD, DE)
	a = m.M
	if lw <= DF {
		goto aM
	}
	aS = 1
	aT = lw
g:
	AK = 0
	AO = AK
	AP = AK
	AQ = aS
	AR = aT
	goto ez
ex:
	Dv = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[7])))
	lt = Dw
	goto aL
k:
	AL = bp
	AM = 1
	goto ey
aM:
	iR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if iR == 0 {
		bp = fD
		goto k
	}
	DG = m.G1
	DH = m.Env.PyDict_GetItemString(m, iR, DG+59368)
	a = m.M
	if DH != 0 {
		goto eG
	}
	lx = 0
	ly = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[0])))
	DJ = m.Env.PyDict_SetItemString(m, iR, ly+59368, DI)
	a = m.M
	if DJ < lx {
		bp = lx
		goto k
	}
eG:
	lz = 0
	DK = Fn2987(m)
	a = m.M
	if DK < lz {
		bp = lz
		goto k
	}
	lA = 0
	DL = Fn2988(m)
	a = m.M
	if DL < lA {
		bp = lA
		goto k
	}
	lB = 0
	DM = Fn2989(m)
	a = m.M
	if DM < lB {
		bp = lB
		goto k
	}
	lC = 0
	DN = Fn2990(m)
	a = m.M
	if DN < lC {
		bp = lC
		goto k
	}
	lD = 0
	DO = Fn2991(m)
	a = m.M
	if DO < lD {
		bp = lD
		goto k
	}
	lE = 0
	DP = Fn2992(m)
	a = m.M
	if DP < lE {
		bp = lE
		goto k
	}
	lF = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = DQ
	iS = 0
	e = 1
	DR = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[13])))
	c6 = Fn2993(m, DR, b+96, e, iS, iS)
	a = m.M
	if c6 != 0 {
		goto eH
	}
	ai = 0
	hc = ai
	hd = iS
	he = 3
	hf = ai
	hg = ai
	hh = ai
	hi = ai
	hj = ai
	hk = ai
	hl = ai
	hm = ai
	hn = ai
	ho = ai
	hp = ai
	hq = ai
	hr = ai
	hs = ai
	ht = e
ak:
	hu = 0
	dW = hc
	cn = b
	dX = hd
	it = he
	dY = hf
	dZ = hg
	d0 = hh
	d1 = hi
	d2 = hj
	d3 = hk
	d4 = hl
	d5 = hm
	d6 = hn
	d7 = ho
	d8 = hp
	d9 = hq
	ea = hr
	eb = hs
	ec = hu
	iu = ht
	ed = hu
	ee = hu
	ef = hu
	goto N
F:
	dW = hM
	cn = hK
	dX = hN
	it = hL
	dY = hO
	dZ = hP
	d0 = h5
	d1 = h6
	d2 = hQ
	d3 = hR
	d4 = hS
	d5 = hT
	d6 = hU
	d7 = hV
	d8 = hW
	d9 = hX
	ea = hY
	eb = hZ
	ec = h0
	iu = h1
	ed = h2
	ee = h3
	ef = h4
	goto N
v:
	AI = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < AI {
		hK = b0
		hL = b1
		hM = b2
		hN = b3
		hO = b4
		hP = b5
		hQ = b6
		hR = b7
		hS = b8
		hT = b9
		hU = ca
		hV = cb
		hW = cc
		hX = cd
		hY = ce
		hZ = cf
		h0 = cg
		h1 = ch
		h2 = ci
		h3 = cj
		h4 = ck
		h5 = cl
		h6 = cm
		goto F
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = AJ
	if AJ != 0 {
		hK = b0
		hL = b1
		hM = b2
		hN = b3
		hO = b4
		hP = b5
		hQ = b6
		hR = b7
		hS = b8
		hT = b9
		hU = ca
		hV = cb
		hW = cc
		hX = cd
		hY = ce
		hZ = cf
		h0 = cg
		h1 = ch
		h2 = ci
		h3 = cj
		h4 = ck
		h5 = cl
		h6 = cm
		goto F
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	hK = b0
	hL = b1
	hM = b2
	hN = b3
	hO = b4
	hP = b5
	hQ = b6
	hR = b7
	hS = b8
	hT = b9
	hU = ca
	hV = cb
	hW = cc
	hX = cd
	hY = ce
	hZ = cf
	h0 = cg
	h1 = ch
	h2 = ci
	h3 = cj
	h4 = ck
	h5 = cl
	h6 = cm
	goto F
aN:
	if kl == 0 {
		hK = km
		hL = kn
		hM = ko
		hN = kp
		hO = kq
		hP = kr
		hQ = ks
		hR = kt
		hS = ku
		hT = kv
		hU = kw
		hV = kx
		hW = ky
		hX = kz
		hY = kA
		hZ = kB
		h0 = kC
		h1 = kD
		h2 = kE
		h3 = kF
		h4 = kG
		h5 = kH
		h6 = kI
		goto F
	}
	bZ = kl
	b0 = km
	b1 = kn
	b2 = ko
	b3 = kp
	b4 = kq
	b5 = kr
	b6 = ks
	b7 = kt
	b8 = ku
	b9 = kv
	ca = kw
	cb = kx
	cc = ky
	cd = kz
	ce = kA
	cf = kB
	cg = kC
	ch = kD
	ci = kE
	cj = kF
	ck = kG
	cl = kH
	cm = kI
	goto v
a:
	AG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < AG {
		goto aO
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = AH
	if AH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	kl = ab
	km = H
	kn = J
	ko = K
	kp = L
	kq = N
	kr = O
	ks = P
	kt = Q
	ku = R
	kv = S
	kw = T
	kx = U
	ky = V
	kz = W
	kA = X
	kB = Y
	kC = Z
	kD = aa
	kE = ac
	kF = ad
	kG = I
	kH = ae
	kI = af
	goto aN
aP:
	cN = 0
	B = Ap
	H = Aq
	I = Ar
	J = As
	K = cN
	L = cN
	N = cN
	O = cN
	P = cN
	Q = cN
	R = At
	S = Au
	T = Av
	U = Aw
	V = Ax
	W = Ay
	X = Az
	Y = AA
	Z = AB
	aa = AC
	ab = AD
	ac = AE
	ad = AF
	ae = cN
	af = cN
	goto a
al:
	Ap = j5
	Aq = j6
	Ar = j7
	As = j8
	At = 0
	Au = j9
	Av = ka
	Aw = kb
	Ax = kc
	Ay = kd
	Az = ke
	AA = kf
	AB = kg
	AC = kh
	AD = ki
	AE = kj
	AF = kk
	goto aP
aQ:
	j5 = Aa
	j6 = Ab
	j7 = Ac
	j8 = Ad
	j9 = 0
	ka = Ae
	kb = Af
	kc = Ag
	kd = Ah
	ke = Ai
	kf = Aj
	kg = Ak
	kh = Al
	ki = Am
	kj = An
	kk = Ao
	goto al
aR:
	Aa = zW
	Ab = zX
	Ac = zY
	Ad = zZ
	Ae = 0
	Af = z0
	Ag = z1
	Ah = z2
	Ai = z3
	Aj = z4
	Ak = z5
	Al = z6
	Am = z7
	An = z8
	Ao = z9
	goto aQ
aS:
	zW = zJ
	zX = zK
	zY = zL
	zZ = zM
	z0 = 0
	z1 = zN
	z2 = zO
	z3 = zP
	z4 = zQ
	z5 = zR
	z6 = zS
	z7 = zT
	z8 = zU
	z9 = zV
	goto aR
am:
	zJ = jT
	zK = jU
	zL = jV
	zM = jW
	zN = 0
	zO = jX
	zP = jY
	zQ = jZ
	zR = j0
	zS = j1
	zT = j2
	zU = j3
	zV = j4
	goto aS
aT:
	jT = zA
	jU = b
	jV = zB
	jW = zC
	jX = 0
	jY = zD
	jZ = zE
	j0 = zF
	j1 = e
	j2 = zG
	j3 = zH
	j4 = zI
	goto am
G:
	zA = hC
	zB = hD
	zC = hE
	zD = 0
	zE = hF
	zF = hG
	zG = hH
	zH = hI
	zI = hJ
	goto aT
z:
	hC = gn
	hD = gp
	hE = gq
	hF = 0
	hG = gr
	hH = gs
	hI = gt
	hJ = gu
	goto G
b:
	zz = 0
	gn = av
	gp = aw
	gq = ax
	gr = zz
	gs = ay
	gt = az
	gu = zz
	goto z
x:
	av = ff
	aw = fg
	ax = fh
	ay = fi
	az = 0
	goto b
c:
	zy = 0
	ff = aQ
	fg = zy
	fh = aR
	fi = zy
	goto x
an:
	hB = 0
	hC = jP
	hD = hB
	hE = jQ
	hF = jR
	hG = hB
	hH = jS
	hI = hB
	hJ = hB
	goto G
h:
	gm = 0
	zA = bc
	zB = gm
	zC = bd
	zD = be
	zE = gm
	zF = gm
	zG = bf
	zH = gm
	zI = gm
	goto aT
aU:
	fe = 0
	jT = zu
	jU = b
	jV = fe
	jW = zv
	jX = zw
	jY = fe
	jZ = fe
	j0 = fe
	j1 = e
	j2 = zx
	j3 = fe
	j4 = fe
	goto am
l:
	zu = bm
	zv = bn
	zw = bo
	zx = 0
	goto aU
d:
	jO = 0
	AS = jO
	AT = jO
	AU = aO
	AV = jO
	AW = aP
	goto eA
e:
	ff = aL
	fg = aM
	fh = aN
	fi = 0
	goto x
w:
	dU = 0
	zJ = dQ
	zK = b
	zL = dU
	zM = dR
	zN = dS
	zO = dU
	zP = dU
	zQ = dU
	zR = dU
	zS = e
	zT = dT
	zU = dU
	zV = dU
	goto aS
A:
	dQ = gj
	dR = gk
	dS = gl
	dT = 0
	goto w
m:
	y = 0
	bZ = bJ
	b0 = b
	b1 = bK
	b2 = bL
	b3 = y
	b4 = y
	b5 = y
	b6 = y
	b7 = y
	b8 = y
	b9 = y
	ca = y
	cb = y
	cc = y
	cd = y
	ce = y
	cf = y
	cg = y
	ch = e
	ci = y
	cj = y
	ck = y
	cl = y
	cm = y
	goto v
i:
	Po = m.G1
	Pp = m.G13
	Pq = *(*int32)(unsafe.Add(a, uint32(Pp)))
	m.Env.PyErr_SetString(m, Pq, Po+49949)
	a = m.M
	Pr = m.G5
	bJ = Pr
	bK = bb
	bL = 0
	goto m
j:
	v = 0
	kl = a9
	km = b
	kn = ba
	ko = v
	kp = v
	kq = v
	kr = v
	ks = v
	kt = v
	ku = v
	kv = v
	kw = v
	kx = v
	ky = v
	kz = v
	kA = v
	kB = v
	kC = v
	kD = e
	kE = v
	kF = v
	kG = v
	kH = v
	kI = v
	goto aN
o:
	zt = 0
	av = bW
	aw = zt
	ax = bX
	ay = zt
	az = bY
	goto b
aV:
	bW = aB
	bX = ew
	bY = zs
	goto o
s:
	cM = 0
	zW = cI
	zX = b
	zY = cM
	zZ = cJ
	z0 = cK
	z1 = cM
	z2 = cM
	z3 = cM
	z4 = cM
	z5 = cM
	z6 = e
	z7 = cL
	z8 = cM
	z9 = cM
	goto aR
H:
	cI = hy
	cJ = hz
	cK = hA
	cL = 0
	goto s
aW:
	bW = aC
	bX = ex
	bY = zr
	goto o
aX:
	bW = aD
	bX = ey
	bY = zq
	goto o
aY:
	bW = aE
	bX = eA
	bY = zp
	goto o
n:
	bV = 0
	Aa = bF
	Ab = b
	Ac = bV
	Ad = bG
	Ae = bH
	Af = bV
	Ag = bV
	Ah = bV
	Ai = bV
	Aj = bV
	Ak = bV
	Al = e
	Am = bI
	An = bV
	Ao = bV
	goto aQ
B:
	jN = 0
	gn = gf
	gp = jN
	gq = gg
	gr = jN
	gs = gh
	gt = jN
	gu = gi
	goto z
t:
	gf = cF
	gg = cG
	gh = 0
	gi = cH
	goto B
f:
	hx = 0
	AX = hx
	AY = hx
	AZ = aJ
	A0 = hx
	A1 = hx
	A2 = aK
	goto eB
aZ:
	ge = 0
	j5 = zg
	j6 = b
	j7 = zh
	j8 = zi
	j9 = zj
	ka = ge
	kb = ge
	kc = ge
	kd = ge
	ke = ge
	kf = zk
	kg = zl
	kh = e
	ki = zm
	kj = zn
	kk = zo
	goto al
a0:
	zg = y8
	zh = y9
	zi = za
	zj = zb
	zk = 0
	zl = zc
	zm = zd
	zn = ze
	zo = zf
	goto aZ
a1:
	hw = 0
	y8 = y4
	y9 = hw
	za = y5
	zb = y6
	zc = hw
	zd = y7
	ze = hw
	zf = hw
	goto a0
C:
	y4 = gb
	y5 = gc
	y6 = gd
	y7 = 0
	goto a1
a2:
	gn = yY
	gp = yZ
	gq = y0
	gr = y1
	gs = y2
	gt = y3
	gu = 0
	goto z
a3:
	yY = yT
	yZ = yU
	y0 = yV
	y1 = yW
	y2 = yX
	y3 = 0
	goto a2
a4:
	yT = yP
	yU = g
	yV = yQ
	yW = yR
	yX = yS
	goto a3
a5:
	bZ = i
	b0 = b
	b1 = yz
	b2 = yA
	b3 = yB
	b4 = yC
	b5 = yD
	b6 = yE
	b7 = yF
	b8 = yG
	b9 = yH
	ca = yI
	cb = yJ
	cc = yK
	cd = yL
	ce = yM
	cf = 0
	cg = p
	ch = e
	ci = k
	cj = n
	ck = g
	cl = yN
	cm = yO
	goto v
a6:
	yz = yk
	yA = yl
	yB = ym
	yC = yn
	yD = yo
	yE = yp
	yF = yq
	yG = yr
	yH = ys
	yI = yt
	yJ = yu
	yK = yv
	yL = yw
	yM = 0
	yN = yx
	yO = yy
	goto a5
a7:
	yk = x6
	yl = x7
	ym = x8
	yn = x9
	yo = ya
	yp = yb
	yq = yc
	yr = yd
	ys = ye
	yt = yf
	yu = yg
	yv = yh
	yw = 0
	yx = yi
	yy = yj
	goto a6
a8:
	x6 = xT
	x7 = xU
	x8 = xV
	x9 = xW
	ya = xX
	yb = xY
	yc = xZ
	yd = x0
	ye = x1
	yf = x2
	yg = x3
	yh = 0
	yi = x4
	yj = x5
	goto a7
a9:
	xT = xH
	xU = xI
	xV = xJ
	xW = xK
	xX = xL
	xY = xM
	xZ = xN
	x0 = xO
	x1 = xP
	x2 = xQ
	x3 = 0
	x4 = xR
	x5 = xS
	goto a8
ba:
	xH = xw
	xI = xx
	xJ = xy
	xK = xz
	xL = xA
	xM = xB
	xN = xC
	xO = xD
	xP = xE
	xQ = 0
	xR = xF
	xS = xG
	goto a9
bb:
	xw = xm
	xx = xn
	xy = xo
	xz = xp
	xA = xq
	xB = xr
	xC = xs
	xD = xt
	xE = 0
	xF = xu
	xG = xv
	goto ba
bc:
	xm = xd
	xn = xe
	xo = xf
	xp = xg
	xq = xh
	xr = xi
	xs = xj
	xt = 0
	xu = xk
	xv = xl
	goto bb
bd:
	xd = w5
	xe = w6
	xf = w7
	xg = w8
	xh = w9
	xi = xa
	xj = 0
	xk = xb
	xl = xc
	goto bc
be:
	w5 = wY
	w6 = wZ
	w7 = w0
	w8 = w1
	w9 = w2
	xa = 0
	xb = w3
	xc = w4
	goto bd
bf:
	wY = wS
	wZ = wT
	w0 = wU
	w1 = wV
	w2 = wW
	w3 = wX
	w4 = 0
	goto be
bg:
	wS = wN
	wT = wO
	wU = wP
	wV = wQ
	wW = wR
	wX = 0
	goto bf
bh:
	wN = wJ
	wO = wK
	wP = wL
	wQ = wM
	wR = 0
	goto bg
bi:
	wJ = wG
	wK = wH
	wL = wI
	wM = 0
	goto bh
D:
	wF = 0
	yT = f8
	yU = wF
	yV = f9
	yW = ga
	yX = wF
	goto a3
p:
	fd = 0
	A3 = fd
	A4 = fd
	A5 = bU
	A6 = fd
	A7 = fd
	A8 = fd
	A9 = fd
	goto eC
ao:
	hv = 0
	hC = G
	hD = hv
	hE = jL
	hF = t
	hG = jM
	hH = hv
	hI = hv
	hJ = hv
	goto G
eH:
	lG = 3
	DS = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[12])))
	ei = Fn2994(m, c6, lH)
	a = m.M
	if ei == 0 {
		aQ = c6
		aR = lG
		goto c
	}
	lI = 0
	DT = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[1])))
	DV = m.Env.PyDict_SetItem(m, DU, lH, ei)
	a = m.M
	if !(lI <= DV) {
		jP = c6
		jQ = lG
		jR = lI
		jS = ei
		goto an
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < lJ {
		goto bj
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = lK
	if lK != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bj:
	lL = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lL {
		goto bk
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = lM
	if lM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bk:
	lN = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = DW
	iT = 0
	DX = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[15])))
	c7 = Fn2993(m, DX, b+96, 1, iT, iT)
	a = m.M
	if c7 == 0 {
		aS = 4
		aT = iT
		goto g
	}
	lO = 4
	DY = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[14])))
	ej = Fn2994(m, c7, lP)
	a = m.M
	if ej == 0 {
		aQ = c7
		aR = lO
		goto c
	}
	lQ = 0
	DZ = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[1])))
	D1 = m.Env.PyDict_SetItem(m, D0, lP, ej)
	a = m.M
	if !(lQ <= D1) {
		jP = c7
		jQ = lO
		jR = lQ
		jS = ej
		goto an
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < lR {
		goto bl
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = lS
	if lS != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bl:
	lT = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < lT {
		goto bm
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lU
	if lU != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bm:
	D2 = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lV
	iU = 0
	c8 = Fn2993(m, lV, b+96, 1, iU, iU)
	a = m.M
	if c8 == 0 {
		aS = 5
		aT = iU
		goto g
	}
	lW = 5
	D3 = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[16])))
	ek = Fn2994(m, c8, lX)
	a = m.M
	if ek == 0 {
		aQ = c8
		aR = lW
		goto c
	}
	lY = 0
	D4 = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[1])))
	D6 = m.Env.PyDict_SetItem(m, D5, lX, ek)
	a = m.M
	if !(lY <= D6) {
		jP = c8
		jQ = lW
		jR = lY
		jS = ek
		goto an
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < lZ {
		goto bn
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = l1
	if l1 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bn:
	l2 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < l2 {
		goto bo
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = l3
	if l3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bo:
	iV = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D7
	D8 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D8
	iW = 0
	D9 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[19])))
	bq = Fn2993(m, D9, b+96, 2, iW, iW)
	a = m.M
	if bq == 0 {
		aS = 6
		aT = iW
		goto g
	}
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[18])))
	gE = 6
	l6 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[17])))
	el = Fn2994(m, bq, l6)
	a = m.M
	if el == 0 {
		aQ = bq
		aR = gE
		goto c
	}
	l7 = 0
	Ea = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[1])))
	Ec = m.Env.PyDict_SetItem(m, Eb, l6, el)
	a = m.M
	if !(l7 <= Ec) {
		bc = bq
		bd = gE
		be = l7
		bf = el
		goto h
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < l8 {
		goto bp
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = l9
	if l9 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bp:
	em = Fn2994(m, bq, l5)
	a = m.M
	if em == 0 {
		aQ = bq
		aR = gE
		goto c
	}
	ma = 0
	Ed = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[1])))
	Ef = m.Env.PyDict_SetItem(m, Ee, l5, em)
	a = m.M
	if !(ma <= Ef) {
		bc = bq
		bd = gE
		be = ma
		bf = em
		goto h
	}
	mb = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < mb {
		goto bq
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = mc
	if mc != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bq:
	md = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < md {
		goto br
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = me
	if me != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
br:
	iX = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Eg
	Eh = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Eh
	iY = 0
	Ei = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[22])))
	br = Fn2993(m, Ei, b+96, 2, iY, iY)
	a = m.M
	if br == 0 {
		aS = 7
		aT = iY
		goto g
	}
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[21])))
	gF = 7
	mh = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[20])))
	en = Fn2994(m, br, mh)
	a = m.M
	if en == 0 {
		aQ = br
		aR = gF
		goto c
	}
	mi = 0
	Ej = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[1])))
	El = m.Env.PyDict_SetItem(m, Ek, mh, en)
	a = m.M
	if !(mi <= El) {
		bc = br
		bd = gF
		be = mi
		bf = en
		goto h
	}
	mj = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < mj {
		goto bs
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = mk
	if mk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
bs:
	eo = Fn2994(m, br, mg)
	a = m.M
	if eo == 0 {
		aQ = br
		aR = gF
		goto c
	}
	ml = 0
	Em = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[1])))
	Eo = m.Env.PyDict_SetItem(m, En, mg, eo)
	a = m.M
	if !(ml <= Eo) {
		bc = br
		bd = gF
		be = ml
		bf = eo
		goto h
	}
	mm = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < mm {
		goto bt
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = mn
	if mn != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bt:
	mo = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mo {
		goto bu
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mp
	if mp != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bu:
	fE = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Ep
	Eq = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Eq
	Er = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Er
	Es = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Es
	iZ = 0
	Et = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[27])))
	D = Fn2993(m, Et, b+96, 4, iZ, iZ)
	a = m.M
	if D == 0 {
		aS = 9
		aT = iZ
		goto g
	}
	gG = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[26])))
	mr = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[25])))
	ms = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[24])))
	cp = 9
	mt = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[23])))
	ep = Fn2994(m, D, mt)
	a = m.M
	if ep == 0 {
		aQ = D
		aR = cp
		goto c
	}
	mu = 0
	Eu = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[1])))
	Ew = m.Env.PyDict_SetItem(m, Ev, mt, ep)
	a = m.M
	if !(mu <= Ew) {
		bc = D
		bd = cp
		be = mu
		bf = ep
		goto h
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < mv {
		goto bv
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = mw
	if mw != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bv:
	eq = Fn2994(m, D, ms)
	a = m.M
	if eq == 0 {
		aQ = D
		aR = cp
		goto c
	}
	mx = 0
	Ex = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[1])))
	Ez = m.Env.PyDict_SetItem(m, Ey, ms, eq)
	a = m.M
	if !(mx <= Ez) {
		bc = D
		bd = cp
		be = mx
		bf = eq
		goto h
	}
	my = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < my {
		goto bw
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = mz
	if mz != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
bw:
	er = Fn2994(m, D, mr)
	a = m.M
	if er == 0 {
		aQ = D
		aR = cp
		goto c
	}
	mA = 0
	EA = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[1])))
	EC = m.Env.PyDict_SetItem(m, EB, mr, er)
	a = m.M
	if !(mA <= EC) {
		bc = D
		bd = cp
		be = mA
		bf = er
		goto h
	}
	mB = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < mB {
		goto bx
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = mC
	if mC != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
bx:
	es = Fn2994(m, D, mq)
	a = m.M
	if es == 0 {
		aQ = D
		aR = cp
		goto c
	}
	mD = 0
	ED = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[1])))
	EF = m.Env.PyDict_SetItem(m, EE, mq, es)
	a = m.M
	if !(mD <= EF) {
		bc = D
		bd = cp
		be = mD
		bf = es
		goto h
	}
	mE = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < mE {
		goto by
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = mF
	if mF != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
by:
	mG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mG {
		goto bz
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mH
	if mH != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bz:
	mI = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = EG
	i0 = 0
	EH = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[27])))
	c9 = Fn2993(m, EH, b+96, 1, i0, i0)
	a = m.M
	if c9 == 0 {
		aS = 10
		aT = i0
		goto g
	}
	mJ = 10
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[28])))
	et = Fn2994(m, c9, EJ)
	a = m.M
	if et == 0 {
		aQ = c9
		aR = mJ
		goto c
	}
	mK = 0
	mL = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[1])))
	EL = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[29])))
	EM = m.Env.PyDict_SetItem(m, EK, EL, et)
	a = m.M
	if !(mK <= EM) {
		bc = c9
		bd = mJ
		be = mK
		bf = et
		goto h
	}
	mM = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < mM {
		goto bA
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = mN
	if mN != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bA:
	mO = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < mO {
		goto bB
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = mP
	if mP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bB:
	i1 = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = EN
	EO = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[31])))
	mQ = 1
	EP = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[32])))
	da = Fn2993(m, EO, b+96, mQ, EP, mQ)
	a = m.M
	if da == 0 {
		aS = 12
		aT = 0
		goto g
	}
	mR = 12
	EQ = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[30])))
	eu = Fn2994(m, da, mS)
	a = m.M
	if eu == 0 {
		aQ = da
		aR = mR
		goto c
	}
	mT = 0
	ER = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[1])))
	ET = m.Env.PyDict_SetItem(m, ES, mS, eu)
	a = m.M
	if !(mT <= ET) {
		bc = da
		bd = mR
		be = mT
		bf = eu
		goto h
	}
	mU = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < mU {
		goto bC
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = mV
	if mV != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bC:
	mW = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < mW {
		goto bD
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mX
	if mX != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bD:
	i2 = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = EU
	EV = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[34])))
	mY = 1
	EW = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[35])))
	db = Fn2993(m, EV, b+96, mY, EW, mY)
	a = m.M
	if db == 0 {
		aS = 13
		aT = 0
		goto g
	}
	mZ = 13
	EX = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[33])))
	ev = Fn2994(m, db, m0)
	a = m.M
	if ev == 0 {
		aL = db
		aM = 0
		aN = mZ
		goto e
	}
	m1 = 0
	EY = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[1])))
	E0 = m.Env.PyDict_SetItem(m, EZ, m0, ev)
	a = m.M
	if !(m1 <= E0) {
		bc = db
		bd = mZ
		be = m1
		bf = ev
		goto h
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < m2 {
		goto bE
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = m3
	if m3 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
bE:
	m4 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < m4 {
		goto bF
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = m5
	if m5 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bF:
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[20])))
	bM = Fn2995(m, E2)
	a = m.M
	if bM == 0 {
		aS = 15
		aT = 0
		goto g
	}
	E3 = m.G12
	if bM == E3 {
		goto ap
	}
	E4 = m.G11
	if bM == E4 {
		goto ap
	}
	E5 = m.G5
	if bM == E5 {
		goto ap
	}
	m6 = 0
	E6 = m.Env.PyObject_IsTrue(m, bM)
	a = m.M
	if !(m6 <= E6) {
		aL = bM
		aM = m6
		aN = 15
		goto e
	}
ap:
	m7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < m7 {
		goto bG
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = m8
	if m8 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bG:
	m9 = 0
	cq = m.Env.PySet_New(m, m9)
	a = m.M
	if cq == 0 {
		aS = 18
		aT = m9
		goto g
	}
	na = 0
	nb = 18
	E7 = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[36])))
	E9 = m.Env.PySet_Add(m, cq, E8)
	a = m.M
	if !(na <= E9) {
		bc = cq
		bd = nb
		be = na
		bf = 0
		goto h
	}
	nc = 0
	nd = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[1])))
	Fb = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[37])))
	Fc = m.Env.PyDict_SetItem(m, Fa, Fb, cq)
	a = m.M
	if Fc < nc {
		bm = cq
		bn = nb
		bo = nc
		goto l
	}
	ne = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ne {
		goto bH
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = nf
	if nf != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bH:
	ng = 0
	cr = m.Env.PySet_New(m, ng)
	a = m.M
	if cr == 0 {
		aS = 19
		aT = ng
		goto g
	}
	nh = 0
	ni = 19
	Fd = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[38])))
	Ff = m.Env.PySet_Add(m, cr, Fe)
	a = m.M
	if Ff < nh {
		bm = cr
		bn = ni
		bo = nh
		goto l
	}
	nj = 0
	nk = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[1])))
	Fh = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[39])))
	Fi = m.Env.PyDict_SetItem(m, Fg, Fh, cr)
	a = m.M
	if Fi < nj {
		bm = cr
		bn = ni
		bo = nj
		goto l
	}
	nl = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < nl {
		goto bI
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nm
	if nm != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bI:
	nn = 0
	bs = m.Env.PySet_New(m, nn)
	a = m.M
	if bs == 0 {
		aS = 20
		aT = nn
		goto g
	}
	no = 0
	i3 = 20
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[40])))
	Fl = m.Env.PySet_Add(m, bs, Fk)
	a = m.M
	if Fl < no {
		bm = bs
		bn = i3
		bo = no
		goto l
	}
	np = 0
	Fm = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[41])))
	Fo = m.Env.PySet_Add(m, bs, Fn)
	a = m.M
	if Fo < np {
		bm = bs
		bn = i3
		bo = np
		goto l
	}
	nq = 0
	nr = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[1])))
	Fq = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[42])))
	Fr = m.Env.PyDict_SetItem(m, Fp, Fq, bs)
	a = m.M
	if Fr < nq {
		bm = bs
		bn = i3
		bo = nq
		goto l
	}
	ns = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ns {
		goto bJ
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = nt
	if nt != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bJ:
	nu = 0
	ao = m.Env.PySet_New(m, nu)
	a = m.M
	if ao == 0 {
		aO = 21
		aP = nu
		goto d
	}
	nv = 0
	fF = 21
	Fs = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[43])))
	Fu = m.Env.PySet_Add(m, ao, Ft)
	a = m.M
	if Fu < nv {
		bm = ao
		bn = fF
		bo = nv
		goto l
	}
	nw = 0
	Fv = m.G1
	Fw = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[44])))
	Fx = m.Env.PySet_Add(m, ao, Fw)
	a = m.M
	if Fx < nw {
		bm = ao
		bn = fF
		bo = nw
		goto l
	}
	nx = 0
	Fy = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[45])))
	FA = m.Env.PySet_Add(m, ao, Fz)
	a = m.M
	if FA < nx {
		bm = ao
		bn = fF
		bo = nx
		goto l
	}
	ny = 0
	FB = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[46])))
	FD = m.Env.PySet_Add(m, ao, FC)
	a = m.M
	if FD < ny {
		bm = ao
		bn = fF
		bo = ny
		goto l
	}
	nz = 0
	nA = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[1])))
	FF = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[47])))
	FG = m.Env.PyDict_SetItem(m, FE, FF, ao)
	a = m.M
	if FG < nz {
		bm = ao
		bn = fF
		bo = nz
		goto l
	}
	nB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < nB {
		goto bK
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = nC
	if nC != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bK:
	nD = 0
	aU = m.Env.PySet_New(m, nD)
	a = m.M
	if aU == 0 {
		aO = 22
		aP = nD
		goto d
	}
	nE = 0
	FH = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[48])))
	FJ = m.Env.PySet_Add(m, aU, FI)
	a = m.M
	if !(nE <= FJ) {
		bJ = aU
		bK = 22
		bL = nE
		goto m
	}
	gH = 22
	i4 = 0
	FK = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[47])))
	dc = Fn2995(m, FL)
	a = m.M
	if dc == i4 {
		aL = aU
		aM = i4
		aN = gH
		goto e
	}
	FM = m.G5
	if dc == FM {
		FN = m.G1
		FO = m.G13
		FP = *(*int32)(unsafe.Add(a, uint32(FO)))
		m.Env.PyErr_SetString(m, FP, FN+49949)
		a = m.M
		FQ = m.G5
		ff = aU
		fg = i4
		fh = gH
		fi = FQ
		goto x
	}
	nF = 0
	FR = Fn2996(m, aU, dc)
	a = m.M
	if !(nF <= FR) {
		zu = aU
		zv = gH
		zw = nF
		zx = dc
		goto aU
	}
	nG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < nG {
		goto bL
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = nH
	if nH != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bL:
	nI = 0
	nJ = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[1])))
	FT = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[49])))
	FU = m.Env.PyDict_SetItem(m, FS, FT, aU)
	a = m.M
	if FU < nI {
		gj = aU
		gk = gH
		gl = nI
		goto A
	}
	nK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nK {
		goto bM
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nL
	if nL != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bM:
	nM = 0
	cs = m.Env.PySet_New(m, nM)
	a = m.M
	if cs == 0 {
		aO = 23
		aP = nM
		goto d
	}
	nN = 0
	nO = 23
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[50])))
	FX = m.Env.PySet_Add(m, cs, FW)
	a = m.M
	if FX < nN {
		gj = cs
		gk = nO
		gl = nN
		goto A
	}
	nP = 0
	nQ = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[1])))
	FZ = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[51])))
	F0 = m.Env.PyDict_SetItem(m, FY, FZ, cs)
	a = m.M
	if F0 < nP {
		gj = cs
		gk = nO
		gl = nP
		goto A
	}
	nR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nR {
		goto bN
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nS
	if nS != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bN:
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[42])))
	dd = Fn2995(m, F2)
	a = m.M
	if dd == 0 {
		aO = 26
		aP = 0
		goto d
	}
	F3 = m.G5
	if dd == F3 {
		bb = 26
		goto i
	}
	q = m.Env.PySet_New(m, dd)
	a = m.M
	if q == 0 {
		a9 = dd
		ba = 25
		goto j
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nT {
		goto bO
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = nU
	if nU != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bO:
	i5 = 27
	nV = 0
	F4 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[37])))
	de = Fn2995(m, F5)
	a = m.M
	if de == 0 {
		aL = q
		aM = nV
		aN = i5
		goto e
	}
	F6 = m.G5
	if de == F6 {
		F7 = m.G1
		F8 = m.G13
		F9 = *(*int32)(unsafe.Add(a, uint32(F8)))
		m.Env.PyErr_SetString(m, F9, F7+49949)
		a = m.M
		Ga = m.G5
		ff = q
		fg = nV
		fh = i5
		fi = Ga
		goto x
	}
	nW = 0
	Gb = Fn2996(m, q, de)
	a = m.M
	if !(nW <= Gb) {
		dQ = q
		dR = i5
		dS = nW
		dT = de
		goto w
	}
	nX = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nX {
		goto bP
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = nY
	if nY != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bP:
	nZ = 0
	Gc = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[52])))
	Ge = m.Env.PySet_Add(m, q, Gd)
	a = m.M
	if !(nZ <= Ge) {
		aL = q
		aM = nZ
		aN = 28
		goto e
	}
	n0 = 0
	Gf = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[53])))
	Gh = m.Env.PySet_Add(m, q, Gg)
	a = m.M
	if !(n0 <= Gh) {
		aL = q
		aM = n0
		aN = 29
		goto e
	}
	n1 = 0
	Gi = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[54])))
	Gk = m.Env.PySet_Add(m, q, Gj)
	a = m.M
	if !(n1 <= Gk) {
		aL = q
		aM = n1
		aN = 30
		goto e
	}
	n2 = 0
	Gl = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[55])))
	Gn = m.Env.PySet_Add(m, q, Gm)
	a = m.M
	if !(n2 <= Gn) {
		aL = q
		aM = n2
		aN = 31
		goto e
	}
	n3 = 0
	Go = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[56])))
	Gq = m.Env.PySet_Add(m, q, Gp)
	a = m.M
	if !(n3 <= Gq) {
		aL = q
		aM = n3
		aN = 32
		goto e
	}
	n4 = 0
	Gr = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[57])))
	Gt = m.Env.PySet_Add(m, q, Gs)
	a = m.M
	if !(n4 <= Gt) {
		aL = q
		aM = n4
		aN = 33
		goto e
	}
	n5 = 0
	n6 = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[1])))
	Gv = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[58])))
	Gw = m.Env.PyDict_SetItem(m, Gu, Gv, q)
	a = m.M
	if !(n5 <= Gw) {
		aL = q
		aM = n5
		aN = 25
		goto e
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < n7 {
		goto bQ
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = n8
	if n8 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bQ:
	Gx = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[42])))
	df = Fn2995(m, Gy)
	a = m.M
	if df == 0 {
		aO = 35
		aP = 0
		goto d
	}
	Gz = m.G5
	if df == Gz {
		bb = 35
		goto i
	}
	bt = m.Env.PySet_New(m, df)
	a = m.M
	if bt == 0 {
		a9 = df
		ba = 35
		goto j
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < n9 {
		goto bR
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oa
	if oa != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bR:
	gI = 35
	ob = 0
	GA = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[37])))
	dg = Fn2995(m, GB)
	a = m.M
	if dg == 0 {
		aL = bt
		aM = ob
		aN = gI
		goto e
	}
	GC = m.G5
	if dg == GC {
		GD = m.G1
		GE = m.G13
		GF = *(*int32)(unsafe.Add(a, uint32(GE)))
		m.Env.PyErr_SetString(m, GF, GD+49949)
		a = m.M
		GG = m.G5
		ff = bt
		fg = ob
		fh = gI
		fi = GG
		goto x
	}
	oc = 0
	GH = Fn2996(m, bt, dg)
	a = m.M
	if !(oc <= GH) {
		dQ = bt
		dR = gI
		dS = oc
		dT = dg
		goto w
	}
	od = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < od {
		goto bS
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = oe
	if oe != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bS:
	of = 0
	og = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[1])))
	GJ = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[59])))
	GK = m.Env.PyDict_SetItem(m, GI, GJ, bt)
	a = m.M
	if !(of <= GK) {
		gj = bt
		gk = gI
		gl = of
		goto A
	}
	oh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < oh {
		goto bT
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = oi
	if oi != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bT:
	GL = m.G1
	GM = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[42])))
	dh = Fn2995(m, GM)
	a = m.M
	if dh == 0 {
		aO = 37
		aP = 0
		goto d
	}
	GN = m.G5
	if dh == GN {
		bb = 37
		goto i
	}
	ap = m.Env.PySet_New(m, dh)
	a = m.M
	if ap == 0 {
		a9 = dh
		ba = 37
		goto j
	}
	oj = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < oj {
		goto bU
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ok
	if ok != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bU:
	di = 37
	ol = 0
	GO = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[37])))
	dj = Fn2995(m, GP)
	a = m.M
	if dj == 0 {
		aL = ap
		aM = ol
		aN = di
		goto e
	}
	GQ = m.G5
	if dj == GQ {
		GR = m.G1
		GS = m.G13
		GT = *(*int32)(unsafe.Add(a, uint32(GS)))
		m.Env.PyErr_SetString(m, GT, GR+49949)
		a = m.M
		GU = m.G5
		ff = ap
		fg = ol
		fh = di
		fi = GU
		goto x
	}
	om = 0
	GV = Fn2996(m, ap, dj)
	a = m.M
	if !(om <= GV) {
		dQ = ap
		dR = di
		dS = om
		dT = dj
		goto w
	}
	on = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < on {
		goto bV
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = oo
	if oo != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bV:
	op = 0
	GW = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[39])))
	dk = Fn2995(m, GX)
	a = m.M
	if dk == 0 {
		bW = ap
		bX = di
		bY = op
		goto o
	}
	GY = m.G5
	if dk == GY {
		GZ = m.G1
		G2 = m.G13
		G4 = *(*int32)(unsafe.Add(a, uint32(G2)))
		m.Env.PyErr_SetString(m, G4, GZ+49949)
		a = m.M
		G9 = m.G5
		av = ap
		aw = 0
		ax = di
		ay = G9
		az = op
		goto b
	}
	oq = 0
	Ha = Fn2996(m, ap, dk)
	a = m.M
	if !(oq <= Ha) {
		dQ = ap
		dR = di
		dS = oq
		dT = dk
		goto w
	}
	or = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < or {
		goto bW
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = os
	if os != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bW:
	ot = 0
	ou = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[1])))
	Hc = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[60])))
	Hd = m.Env.PyDict_SetItem(m, Hb, Hc, ap)
	a = m.M
	if !(ot <= Hd) {
		gj = ap
		gk = di
		gl = ot
		goto A
	}
	ov = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ov {
		goto bX
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ow
	if ow != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bX:
	He = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[42])))
	dl = Fn2995(m, Hf)
	a = m.M
	if dl == 0 {
		aO = 38
		aP = 0
		goto d
	}
	Hg = m.G5
	if dl == Hg {
		bb = 38
		goto i
	}
	aB = m.Env.PySet_New(m, dl)
	a = m.M
	if aB == 0 {
		a9 = dl
		ba = 38
		goto j
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ox {
		goto bY
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = oy
	if oy != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bY:
	ew = 38
	i6 = 0
	Hh = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[37])))
	dm = Fn2995(m, Hi)
	a = m.M
	if dm == i6 {
		zs = i6
		goto aV
	}
	Hj = m.G5
	if dm == Hj {
		Hk = m.G1
		Hl = m.G13
		Hm = *(*int32)(unsafe.Add(a, uint32(Hl)))
		m.Env.PyErr_SetString(m, Hm, Hk+49949)
		a = m.M
		Hn = m.G5
		av = aB
		aw = 0
		ax = ew
		ay = Hn
		az = i6
		goto b
	}
	oz = 0
	Ho = Fn2996(m, aB, dm)
	a = m.M
	if !(oz <= Ho) {
		dQ = aB
		dR = ew
		dS = oz
		dT = dm
		goto w
	}
	oA = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < oA {
		goto bZ
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = oB
	if oB != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bZ:
	i7 = 0
	Hp = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[39])))
	dn = Fn2995(m, Hq)
	a = m.M
	if dn == i7 {
		zs = i7
		goto aV
	}
	Hr = m.G5
	if dn == Hr {
		Hs = m.G1
		Ht = m.G13
		Hu = *(*int32)(unsafe.Add(a, uint32(Ht)))
		m.Env.PyErr_SetString(m, Hu, Hs+49949)
		a = m.M
		Hv = m.G5
		av = aB
		aw = 0
		ax = ew
		ay = Hv
		az = i7
		goto b
	}
	oC = 0
	Hw = Fn2996(m, aB, dn)
	a = m.M
	if !(oC <= Hw) {
		dQ = aB
		dR = ew
		dS = oC
		dT = dn
		goto w
	}
	oD = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < oD {
		goto b0
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = oE
	if oE != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
b0:
	oF = 0
	oG = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[1])))
	Hy = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[61])))
	Hz = m.Env.PyDict_SetItem(m, Hx, Hy, aB)
	a = m.M
	if !(oF <= Hz) {
		hy = aB
		hz = ew
		hA = oF
		goto H
	}
	oH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < oH {
		goto b1
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = oI
	if oI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
b1:
	HA = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[42])))
	do = Fn2995(m, HB)
	a = m.M
	if do == 0 {
		aO = 39
		aP = 0
		goto d
	}
	HC = m.G5
	if do == HC {
		bb = 39
		goto i
	}
	aC = m.Env.PySet_New(m, do)
	a = m.M
	if aC == 0 {
		a9 = do
		ba = 39
		goto j
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < oJ {
		goto b2
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = oK
	if oK != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
b2:
	ex = 39
	i8 = 0
	HD = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[37])))
	dp = Fn2995(m, HE)
	a = m.M
	if dp == i8 {
		zr = i8
		goto aW
	}
	HF = m.G5
	if dp == HF {
		HG = m.G1
		HH = m.G13
		HI = *(*int32)(unsafe.Add(a, uint32(HH)))
		m.Env.PyErr_SetString(m, HI, HG+49949)
		a = m.M
		HJ = m.G5
		av = aC
		aw = 0
		ax = ex
		ay = HJ
		az = i8
		goto b
	}
	oL = 0
	HK = Fn2996(m, aC, dp)
	a = m.M
	if !(oL <= HK) {
		cI = aC
		cJ = ex
		cK = oL
		cL = dp
		goto s
	}
	oM = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < oM {
		goto b3
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = oN
	if oN != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
b3:
	i9 = 0
	HL = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[39])))
	dq = Fn2995(m, HM)
	a = m.M
	if dq == i9 {
		zr = i9
		goto aW
	}
	HN = m.G5
	if dq == HN {
		HO = m.G1
		HP = m.G13
		HQ = *(*int32)(unsafe.Add(a, uint32(HP)))
		m.Env.PyErr_SetString(m, HQ, HO+49949)
		a = m.M
		HR = m.G5
		av = aC
		aw = 0
		ax = ex
		ay = HR
		az = i9
		goto b
	}
	oO = 0
	HS = Fn2996(m, aC, dq)
	a = m.M
	if !(oO <= HS) {
		cI = aC
		cJ = ex
		cK = oO
		cL = dq
		goto s
	}
	oP = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < oP {
		goto b4
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = oQ
	if oQ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
b4:
	oR = 0
	oS = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[1])))
	HU = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[62])))
	HV = m.Env.PyDict_SetItem(m, HT, HU, aC)
	a = m.M
	if !(oR <= HV) {
		hy = aC
		hz = ex
		hA = oR
		goto H
	}
	oT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < oT {
		goto b5
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oU
	if oU != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b5:
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[42])))
	dr = Fn2995(m, HX)
	a = m.M
	if dr == 0 {
		aO = 40
		aP = 0
		goto d
	}
	HY = m.G5
	if dr == HY {
		bb = 40
		goto i
	}
	aD = m.Env.PySet_New(m, dr)
	a = m.M
	if aD == 0 {
		a9 = dr
		ba = 40
		goto j
	}
	oV = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oV {
		goto b6
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = oW
	if oW != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
b6:
	ey = 40
	ja = 0
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[37])))
	ds = Fn2995(m, H0)
	a = m.M
	if ds == ja {
		zq = ja
		goto aX
	}
	H1 = m.G5
	if ds == H1 {
		H2 = m.G1
		H3 = m.G13
		H4 = *(*int32)(unsafe.Add(a, uint32(H3)))
		m.Env.PyErr_SetString(m, H4, H2+49949)
		a = m.M
		H5 = m.G5
		av = aD
		aw = 0
		ax = ey
		ay = H5
		az = ja
		goto b
	}
	oX = 0
	H6 = Fn2996(m, aD, ds)
	a = m.M
	if !(oX <= H6) {
		cI = aD
		cJ = ey
		cK = oX
		cL = ds
		goto s
	}
	oY = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < oY {
		goto b7
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = oZ
	if oZ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
b7:
	jb = 0
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[39])))
	dt = Fn2995(m, H8)
	a = m.M
	if dt == jb {
		zq = jb
		goto aX
	}
	H9 = m.G5
	if dt == H9 {
		Ia = m.G1
		Ib = m.G13
		Ic = *(*int32)(unsafe.Add(a, uint32(Ib)))
		m.Env.PyErr_SetString(m, Ic, Ia+49949)
		a = m.M
		Id = m.G5
		av = aD
		aw = 0
		ax = ey
		ay = Id
		az = jb
		goto b
	}
	o0 = 0
	Ie = Fn2996(m, aD, dt)
	a = m.M
	if !(o0 <= Ie) {
		cI = aD
		cJ = ey
		cK = o0
		cL = dt
		goto s
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < o1 {
		goto b8
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = o2
	if o2 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
b8:
	o3 = 0
	o4 = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[1])))
	Ig = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[63])))
	Ih = m.Env.PyDict_SetItem(m, If, Ig, aD)
	a = m.M
	if !(o3 <= Ih) {
		hy = aD
		hz = ey
		hA = o3
		goto H
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < o5 {
		goto b9
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = o6
	if o6 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b9:
	Ii = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[42])))
	ez = Fn2995(m, Ij)
	a = m.M
	if ez == 0 {
		aO = 41
		aP = 0
		goto d
	}
	o7 = 0
	o8 = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[1])))
	Il = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[64])))
	Im = m.Env.PyDict_SetItem(m, Ik, Il, ez)
	a = m.M
	if !(o7 <= Im) {
		bW = ez
		bX = 41
		bY = o7
		goto o
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < o9 {
		goto ca
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = pa
	if pa != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
ca:
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[42])))
	du = Fn2995(m, Io)
	a = m.M
	if du == 0 {
		aO = 42
		aP = 0
		goto d
	}
	Ip = m.G5
	if du == Ip {
		bb = 42
		goto i
	}
	bu = m.Env.PySet_New(m, du)
	a = m.M
	if bu == 0 {
		a9 = du
		ba = 42
		goto j
	}
	pb = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < pb {
		goto cb
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = pc
	if pc != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cb:
	gJ = 42
	pd = 0
	Iq = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[39])))
	dv = Fn2995(m, Ir)
	a = m.M
	if dv == 0 {
		bW = bu
		bX = gJ
		bY = pd
		goto o
	}
	Is = m.G5
	if dv == Is {
		It = m.G1
		Iu = m.G13
		Iv = *(*int32)(unsafe.Add(a, uint32(Iu)))
		m.Env.PyErr_SetString(m, Iv, It+49949)
		a = m.M
		Iw = m.G5
		av = bu
		aw = 0
		ax = gJ
		ay = Iw
		az = pd
		goto b
	}
	pe = 0
	Ix = Fn2996(m, bu, dv)
	a = m.M
	if !(pe <= Ix) {
		cI = bu
		cJ = gJ
		cK = pe
		cL = dv
		goto s
	}
	pf = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pf {
		goto cc
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = pg
	if pg != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
cc:
	ph = 0
	pi = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[1])))
	Iz = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[65])))
	IA = m.Env.PyDict_SetItem(m, Iy, Iz, bu)
	a = m.M
	if !(ph <= IA) {
		hy = bu
		hz = gJ
		hA = ph
		goto H
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < pj {
		goto cd
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = pk
	if pk != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cd:
	IB = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[49])))
	dw = Fn2995(m, IC)
	a = m.M
	if dw == 0 {
		aO = 44
		aP = 0
		goto d
	}
	ID = m.G5
	if dw == ID {
		bb = 44
		goto i
	}
	aE = m.Env.PySet_New(m, dw)
	a = m.M
	if aE == 0 {
		a9 = dw
		ba = 44
		goto j
	}
	pl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pl {
		goto ce
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = pm
	if pm != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
ce:
	eA = 44
	jc = 0
	IE = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[51])))
	dx = Fn2995(m, IF)
	a = m.M
	if dx == jc {
		zp = jc
		goto aY
	}
	IG = m.G5
	if dx == IG {
		IH = m.G1
		II = m.G13
		IJ = *(*int32)(unsafe.Add(a, uint32(II)))
		m.Env.PyErr_SetString(m, IJ, IH+49949)
		a = m.M
		IK = m.G5
		av = aE
		aw = 0
		ax = eA
		ay = IK
		az = jc
		goto b
	}
	pn = 0
	IL = Fn2996(m, aE, dx)
	a = m.M
	if !(pn <= IL) {
		cI = aE
		cJ = eA
		cK = pn
		cL = dx
		goto s
	}
	po = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < po {
		goto cf
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = pp
	if pp != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
cf:
	jd = 0
	IM = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[37])))
	dy = Fn2995(m, IN)
	a = m.M
	if dy == jd {
		zp = jd
		goto aY
	}
	IO = m.G5
	if dy == IO {
		IP = m.G1
		IQ = m.G13
		IR = *(*int32)(unsafe.Add(a, uint32(IQ)))
		m.Env.PyErr_SetString(m, IR, IP+49949)
		a = m.M
		IS = m.G5
		av = aE
		aw = 0
		ax = eA
		ay = IS
		az = jd
		goto b
	}
	pq = 0
	IT = Fn2996(m, aE, dy)
	a = m.M
	if !(pq <= IT) {
		cI = aE
		cJ = eA
		cK = pq
		cL = dy
		goto s
	}
	pr = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < pr {
		goto cg
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = ps
	if ps != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
cg:
	pt = 0
	pu = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[1])))
	IV = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[66])))
	IW = m.Env.PyDict_SetItem(m, IU, IV, aE)
	a = m.M
	if !(pt <= IW) {
		bF = aE
		bG = eA
		bH = pt
		bI = 0
		goto n
	}
	pv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pv {
		goto ch
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pw
	if pw != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ch:
	px = 0
	aq = m.Env.PySet_New(m, px)
	a = m.M
	if aq == 0 {
		aO = 45
		aP = px
		goto d
	}
	py = 0
	pz = 45
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[67])))
	IZ = m.Env.PySet_Add(m, aq, IY)
	a = m.M
	if IZ < py {
		bJ = aq
		bK = pz
		bL = py
		goto m
	}
	pA = 0
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[68])))
	I2 = m.Env.PySet_Add(m, aq, I1)
	a = m.M
	if I2 < pA {
		bJ = aq
		bK = pz
		bL = pA
		goto m
	}
	gK = 45
	je = 0
	I3 = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[66])))
	dz = Fn2995(m, I4)
	a = m.M
	if dz == je {
		bW = aq
		bX = gK
		bY = je
		goto o
	}
	I5 = m.G5
	if dz == I5 {
		I6 = m.G1
		I7 = m.G13
		I8 = *(*int32)(unsafe.Add(a, uint32(I7)))
		m.Env.PyErr_SetString(m, I8, I6+49949)
		a = m.M
		I9 = m.G5
		av = aq
		aw = 0
		ax = gK
		ay = I9
		az = je
		goto b
	}
	pB = 0
	Ja = Fn2996(m, aq, dz)
	a = m.M
	if !(pB <= Ja) {
		bF = aq
		bG = gK
		bH = pB
		bI = dz
		goto n
	}
	pC = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < pC {
		goto ci
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = pD
	if pD != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
ci:
	pE = 0
	pF = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[1])))
	Jc = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[69])))
	Jd = m.Env.PyDict_SetItem(m, Jb, Jc, aq)
	a = m.M
	if !(pE <= Jd) {
		bF = aq
		bG = gK
		bH = pE
		bI = 0
		goto n
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < pG {
		goto cj
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = pH
	if pH != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cj:
	Je = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[49])))
	dA = Fn2995(m, Jf)
	a = m.M
	if dA == 0 {
		aJ = 46
		aK = 0
		goto f
	}
	Jg = m.G5
	if dA == Jg {
		bb = 46
		goto i
	}
	bv = m.Env.PySet_New(m, dA)
	a = m.M
	if bv == 0 {
		a9 = dA
		ba = 46
		goto j
	}
	pI = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < pI {
		goto ck
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = pJ
	if pJ != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
ck:
	gL = 46
	pK = 0
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[37])))
	dB = Fn2995(m, Ji)
	a = m.M
	if dB == 0 {
		bW = bv
		bX = gL
		bY = pK
		goto o
	}
	Jj = m.G5
	if dB == Jj {
		Jk = m.G1
		Jl = m.G13
		Jm = *(*int32)(unsafe.Add(a, uint32(Jl)))
		m.Env.PyErr_SetString(m, Jm, Jk+49949)
		a = m.M
		Jn = m.G5
		av = bv
		aw = 0
		ax = gL
		ay = Jn
		az = pK
		goto b
	}
	pL = 0
	Jo = Fn2996(m, bv, dB)
	a = m.M
	if !(pL <= Jo) {
		bF = bv
		bG = gL
		bH = pL
		bI = dB
		goto n
	}
	pM = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < pM {
		goto cl
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = pN
	if pN != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cl:
	pO = 0
	pP = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[1])))
	Jq = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[70])))
	Jr = m.Env.PyDict_SetItem(m, Jp, Jq, bv)
	a = m.M
	if !(pO <= Jr) {
		bF = bv
		bG = gL
		bH = pO
		bI = 0
		goto n
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pQ {
		goto cm
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pR
	if pR != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cm:
	Js = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[49])))
	dC = Fn2995(m, Jt)
	a = m.M
	if dC == 0 {
		aJ = 47
		aK = 0
		goto f
	}
	Ju = m.G5
	if dC == Ju {
		bb = 47
		goto i
	}
	bw = m.Env.PySet_New(m, dC)
	a = m.M
	if bw == 0 {
		a9 = dC
		ba = 47
		goto j
	}
	pS = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < pS {
		goto cn
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = pT
	if pT != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cn:
	gM = 47
	pU = 0
	Jv = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[37])))
	dD = Fn2995(m, Jw)
	a = m.M
	if dD != 0 {
		goto eI
	}
	gP = bw
	gQ = gM
	gR = pU
aq:
	gS = 0
	gn = gP
	gp = gS
	gq = gQ
	gr = gS
	gs = gS
	gt = gS
	gu = gR
	goto z
eJ:
	KX = m.G5
	if dI != KX {
		goto eK
	}
	KY = m.G1
	KZ = m.G13
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)))
	m.Env.PyErr_SetString(m, K0, KY+49949)
	a = m.M
	K1 = m.G5
	gf = r
	gg = jf
	gh = K1
	gi = qU
	goto B
eI:
	Jx = m.G5
	if dD == Jx {
		Jy = m.G1
		Jz = m.G13
		JA = *(*int32)(unsafe.Add(a, uint32(Jz)))
		m.Env.PyErr_SetString(m, JA, Jy+49949)
		a = m.M
		JB = m.G5
		gf = bw
		gg = gM
		gh = JB
		gi = pU
		goto B
	}
	pV = 0
	JC = Fn2996(m, bw, dD)
	a = m.M
	if !(pV <= JC) {
		bF = bw
		bG = gM
		bH = pV
		bI = dD
		goto n
	}
	pW = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < pW {
		goto co
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = pX
	if pX != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
co:
	pY = 0
	pZ = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[1])))
	JE = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[71])))
	JF = m.Env.PyDict_SetItem(m, JD, JE, bw)
	a = m.M
	if !(pY <= JF) {
		bF = bw
		bG = gM
		bH = pY
		bI = 0
		goto n
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < p0 {
		goto cp
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = p1
	if p1 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cp:
	JG = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[37])))
	eB = Fn2995(m, JH)
	a = m.M
	if eB == 0 {
		aJ = 48
		aK = 0
		goto f
	}
	p2 = 0
	p3 = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[1])))
	JJ = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[72])))
	JK = m.Env.PyDict_SetItem(m, JI, JJ, eB)
	a = m.M
	if !(p2 <= JK) {
		cF = eB
		cG = 48
		cH = p2
		goto t
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < p4 {
		goto cq
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = p5
	if p5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
cq:
	JL = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[37])))
	eC = Fn2995(m, JM)
	a = m.M
	if eC == 0 {
		aJ = 49
		aK = 0
		goto f
	}
	p6 = 0
	p7 = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[1])))
	JO = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[73])))
	JP = m.Env.PyDict_SetItem(m, JN, JO, eC)
	a = m.M
	if !(p6 <= JP) {
		cF = eC
		cG = 49
		cH = p6
		goto t
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < p8 {
		goto cr
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = p9
	if p9 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
cr:
	JQ = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[47])))
	dE = Fn2995(m, JR)
	a = m.M
	if dE == 0 {
		aJ = 51
		aK = 0
		goto f
	}
	JS = m.G5
	if dE == JS {
		bb = 51
		goto i
	}
	bx = m.Env.PySet_New(m, dE)
	a = m.M
	if bx == 0 {
		a9 = dE
		ba = 51
		goto j
	}
	qa = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < qa {
		goto cs
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = qb
	if qb != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
cs:
	gN = 51
	qc = 0
	JT = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[37])))
	dF = Fn2995(m, JU)
	a = m.M
	if dF == 0 {
		gP = bx
		gQ = gN
		gR = qc
		goto aq
	}
	JV = m.G5
	if dF == JV {
		JW = m.G1
		JX = m.G13
		JY = *(*int32)(unsafe.Add(a, uint32(JX)))
		m.Env.PyErr_SetString(m, JY, JW+49949)
		a = m.M
		JZ = m.G5
		gf = bx
		gg = gN
		gh = JZ
		gi = qc
		goto B
	}
	qd = 0
	J0 = Fn2996(m, bx, dF)
	a = m.M
	if !(qd <= J0) {
		bF = bx
		bG = gN
		bH = qd
		bI = dF
		goto n
	}
	qe = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < qe {
		goto ct
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = qf
	if qf != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
ct:
	qg = 0
	qh = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[1])))
	J2 = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[74])))
	J3 = m.Env.PyDict_SetItem(m, J1, J2, bx)
	a = m.M
	if !(qg <= J3) {
		bF = bx
		bG = gN
		bH = qg
		bI = 0
		goto n
	}
	qi = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < qi {
		goto cu
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = qj
	if qj != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cu:
	J4 = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[49])))
	dG = Fn2995(m, J5)
	a = m.M
	if dG == 0 {
		aJ = 52
		aK = 0
		goto f
	}
	J6 = m.G5
	if dG == J6 {
		bb = 52
		goto i
	}
	by = m.Env.PySet_New(m, dG)
	a = m.M
	if by == 0 {
		a9 = dG
		ba = 52
		goto j
	}
	qk = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < qk {
		goto cv
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ql
	if ql != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
cv:
	gO = 52
	qm = 0
	J7 = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[37])))
	dH = Fn2995(m, J8)
	a = m.M
	if dH == 0 {
		gP = by
		gQ = gO
		gR = qm
		goto aq
	}
	J9 = m.G5
	if dH == J9 {
		Ka = m.G1
		Kb = m.G13
		Kc = *(*int32)(unsafe.Add(a, uint32(Kb)))
		m.Env.PyErr_SetString(m, Kc, Ka+49949)
		a = m.M
		Kd = m.G5
		gf = by
		gg = gO
		gh = Kd
		gi = qm
		goto B
	}
	qn = 0
	Ke = Fn2996(m, by, dH)
	a = m.M
	if !(qn <= Ke) {
		bF = by
		bG = gO
		bH = qn
		bI = dH
		goto n
	}
	qo = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < qo {
		goto cw
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = qp
	if qp != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
cw:
	qq = 0
	qr = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[1])))
	Kg = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[75])))
	Kh = m.Env.PyDict_SetItem(m, Kf, Kg, by)
	a = m.M
	if !(qq <= Kh) {
		gb = by
		gc = gO
		gd = qq
		goto C
	}
	qs = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < qs {
		goto cx
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = qt
	if qt != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cx:
	Ki = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[37])))
	eD = Fn2995(m, Kj)
	a = m.M
	if eD == 0 {
		aJ = 53
		aK = 0
		goto f
	}
	qu = 0
	qv = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[1])))
	Kl = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[76])))
	Km = m.Env.PyDict_SetItem(m, Kk, Kl, eD)
	a = m.M
	if !(qu <= Km) {
		cF = eD
		cG = 53
		cH = qu
		goto t
	}
	qw = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < qw {
		goto cy
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = qx
	if qx != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
cy:
	Kn = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[37])))
	eE = Fn2995(m, Ko)
	a = m.M
	if eE == 0 {
		aJ = 54
		aK = 0
		goto f
	}
	qy = 0
	qz = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[1])))
	Kq = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[77])))
	Kr = m.Env.PyDict_SetItem(m, Kp, Kq, eE)
	a = m.M
	if !(qy <= Kr) {
		cF = eE
		cG = 54
		cH = qy
		goto t
	}
	qA = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < qA {
		goto cz
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = qB
	if qB != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
cz:
	Ks = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[37])))
	eF = Fn2995(m, Kt)
	a = m.M
	if eF == 0 {
		aJ = 55
		aK = 0
		goto f
	}
	qC = 0
	qD = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[1])))
	Kv = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[78])))
	Kw = m.Env.PyDict_SetItem(m, Ku, Kv, eF)
	a = m.M
	if !(qC <= Kw) {
		cF = eF
		cG = 55
		cH = qC
		goto t
	}
	qE = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < qE {
		goto cA
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = qF
	if qF != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
cA:
	qG = 0
	ct = m.Env.PySet_New(m, qG)
	a = m.M
	if ct == 0 {
		aJ = 57
		aK = qG
		goto f
	}
	qH = 0
	qI = 57
	Kx = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[79])))
	Kz = m.Env.PySet_Add(m, ct, Ky)
	a = m.M
	if Kz < qH {
		gb = ct
		gc = qI
		gd = qH
		goto C
	}
	qJ = 0
	qK = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[1])))
	KB = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[80])))
	KC = m.Env.PyDict_SetItem(m, KA, KB, ct)
	a = m.M
	if KC < qJ {
		gb = ct
		gc = qI
		gd = qJ
		goto C
	}
	qL = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qL {
		goto cB
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qM
	if qM != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cB:
	qN = 0
	r = m.Env.PySet_New(m, qN)
	a = m.M
	if r == 0 {
		aJ = 59
		aK = qN
		goto f
	}
	qO = 0
	eG = 59
	KD = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[41])))
	KF = m.Env.PySet_Add(m, r, KE)
	a = m.M
	if KF < qO {
		bJ = r
		bK = eG
		bL = qO
		goto m
	}
	qP = 0
	KG = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[81])))
	KI = m.Env.PySet_Add(m, r, KH)
	a = m.M
	if KI < qP {
		bJ = r
		bK = eG
		bL = qP
		goto m
	}
	qQ = 0
	KJ = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[82])))
	KL = m.Env.PySet_Add(m, r, KK)
	a = m.M
	if KL < qQ {
		bJ = r
		bK = eG
		bL = qQ
		goto m
	}
	qR = 0
	KM = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[83])))
	KO = m.Env.PySet_Add(m, r, KN)
	a = m.M
	if KO < qR {
		bJ = r
		bK = eG
		bL = qR
		goto m
	}
	qS = 0
	KP = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[84])))
	KR = m.Env.PySet_Add(m, r, KQ)
	a = m.M
	if KR < qS {
		bJ = r
		bK = eG
		bL = qS
		goto m
	}
	qT = 0
	KS = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[85])))
	KU = m.Env.PySet_Add(m, r, KT)
	a = m.M
	if KU < qT {
		bJ = r
		bK = eG
		bL = qT
		goto m
	}
	jf = 65
	qU = 0
	KV = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[37])))
	dI = Fn2995(m, KW)
	a = m.M
	if dI != 0 {
		goto eJ
	}
	gP = r
	gQ = jf
	gR = qU
	goto aq
eK:
	qV = 0
	K2 = Fn2996(m, r, dI)
	a = m.M
	if !(qV <= K2) {
		y4 = r
		y5 = jf
		y6 = qV
		y7 = dI
		goto a1
	}
	qW = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < qW {
		goto cC
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = qX
	if qX != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
cC:
	qY = 0
	qZ = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[1])))
	K4 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[86])))
	K5 = m.Env.PyDict_SetItem(m, K3, K4, r)
	a = m.M
	if !(qY <= K5) {
		cF = r
		cG = 58
		cH = qY
		goto t
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < q0 {
		goto cD
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = q1
	if q1 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cD:
	q2 = 68
	K6 = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[12])))
	fG = Fn2995(m, K7)
	a = m.M
	if fG == 0 {
		aJ = q2
		aK = 0
		goto f
	}
	K8 = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K8
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jg
	eH = Fn2997(m, fG, b+100, -2147483647, jg)
	a = m.M
	q3 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < q3 {
		goto cE
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = q4
	if q4 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cE:
	if eH == 0 {
		E = 0
		h7 = E
		h8 = E
		h9 = q2
		ia = E
		ib = E
		ic = E
		id = E
		ie = E
		ig = E
		ih = E
		ii = E
		ij = E
		ik = E
		il = E
		im = E
		in = E
		io = E
		ip = jg
		goto aj
	}
	q5 = 0
	q6 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[1])))
	La = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[87])))
	Lb = m.Env.PyDict_SetItem(m, K9, La, eH)
	a = m.M
	if !(q5 <= Lb) {
		cF = eH
		cG = 68
		cH = q5
		goto t
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < q7 {
		goto cF
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = q8
	if q8 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
cF:
	Lc = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[58])))
	eI = Fn2995(m, Ld)
	a = m.M
	if eI == 0 {
		aJ = 71
		aK = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eI
	Le = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lf
	g = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if g == 0 {
		cF = eI
		cG = 71
		cH = 0
		goto t
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < q9 {
		goto cG
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = ra
	if ra != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
cG:
	Lg = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[59])))
	eJ = Fn2995(m, Lh)
	a = m.M
	if eJ == 0 {
		w = 0
		Bj = w
		Bk = b
		Bl = w
		Bm = 72
		Bn = w
		Bo = w
		Bp = w
		Bq = w
		Br = w
		Bs = w
		Bt = w
		Bu = w
		Bv = w
		Bw = w
		Bx = w
		By = w
		Bz = w
		BA = w
		BB = w
		BC = w
		BD = w
		BE = g
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eJ
	Li = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lj
	i = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if i == 0 {
		rb = 0
		yP = eJ
		yQ = 72
		yR = rb
		yS = rb
		goto a4
	}
	rc = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < rc {
		goto cH
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = rd
	if rd != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cH:
	Lk = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[60])))
	eK = Fn2995(m, Ll)
	a = m.M
	if eK == 0 {
		x = 0
		bZ = i
		b0 = b
		b1 = 73
		b2 = x
		b3 = x
		b4 = x
		b5 = x
		b6 = x
		b7 = x
		b8 = x
		b9 = x
		ca = x
		cb = x
		cc = x
		cd = x
		ce = x
		cf = x
		cg = x
		ch = e
		ci = x
		cj = x
		ck = g
		cl = x
		cm = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eK
	Lm = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Ln
	k = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if k == 0 {
		yP = eK
		yQ = 73
		yR = 0
		yS = i
		goto a4
	}
	re = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < re {
		goto cI
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = rf
	if rf != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
cI:
	Lo = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[61])))
	eL = Fn2995(m, Lp)
	a = m.M
	if eL == 0 {
		z = 0
		bZ = i
		b0 = b
		b1 = 74
		b2 = z
		b3 = z
		b4 = z
		b5 = z
		b6 = z
		b7 = z
		b8 = z
		b9 = z
		ca = z
		cb = z
		cc = z
		cd = z
		ce = z
		cf = z
		cg = z
		ch = e
		ci = k
		cj = z
		ck = g
		cl = z
		cm = z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eL
	Lq = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lr
	n = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if n == 0 {
		yY = eL
		yZ = g
		y0 = 74
		y1 = 0
		y2 = i
		y3 = k
		goto a2
	}
	rg = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < rg {
		goto cJ
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = rh
	if rh != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
cJ:
	Ls = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[62])))
	eM = Fn2995(m, Lt)
	a = m.M
	if eM == 0 {
		C = 0
		bZ = i
		b0 = b
		b1 = 75
		b2 = C
		b3 = C
		b4 = C
		b5 = C
		b6 = C
		b7 = C
		b8 = C
		b9 = C
		ca = C
		cb = C
		cc = C
		cd = C
		ce = C
		cf = C
		cg = C
		ch = e
		ci = k
		cj = n
		ck = g
		cl = C
		cm = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eM
	Lu = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lv
	p = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if p == 0 {
		gn = eM
		gp = g
		gq = 75
		gr = 0
		gs = i
		gt = k
		gu = n
		goto z
	}
	ri = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < ri {
		goto cK
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = rj
	if rj != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cK:
	Lw = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[63])))
	eN = Fn2995(m, Lx)
	a = m.M
	if eN != 0 {
		goto eL
	}
	rm = 76
	rn = 0
eM:
	wG = rm
	wH = rn
	wI = 0
	goto bi
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eO
	LC = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LD
	d = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if d != 0 {
		goto eO
	}
	aj = 0
	B = eO
	H = b
	I = g
	J = 77
	K = c
	L = aj
	N = aj
	O = aj
	P = aj
	Q = aj
	R = aj
	S = aj
	T = aj
	U = aj
	V = aj
	W = aj
	X = aj
	Y = aj
	Z = p
	aa = e
	ab = i
	ac = k
	ad = n
	ae = aj
	af = aj
	goto a
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eN
	Ly = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lz
	c = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if c == 0 {
		hC = eN
		hD = g
		hE = 76
		hF = 0
		hG = p
		hH = i
		hI = k
		hJ = n
		goto G
	}
	rk = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < rk {
		goto cL
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = rl
	if rl != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
cL:
	LA = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[64])))
	eO = Fn2995(m, LB)
	a = m.M
	if eO != 0 {
		goto eN
	}
	rm = 77
	rn = c
	goto eM
eO:
	ro = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < ro {
		goto cM
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = rp
	if rp != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
cM:
	LE = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[66])))
	eP = Fn2995(m, LF)
	a = m.M
	if eP == 0 {
		wG = 78
		wH = c
		wI = d
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eP
	LG = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LH
	f = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if f == 0 {
		ar = 0
		B = eP
		H = b
		I = g
		J = 78
		K = c
		L = d
		N = ar
		O = ar
		P = ar
		Q = ar
		R = ar
		S = ar
		T = ar
		U = ar
		V = ar
		W = ar
		X = ar
		Y = ar
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = ar
		af = ar
		goto a
	}
	rq = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < rq {
		goto cN
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = rr
	if rr != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
cN:
	LI = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[71])))
	eQ = Fn2995(m, LJ)
	a = m.M
	if eQ == 0 {
		wJ = 79
		wK = c
		wL = d
		wM = f
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eQ
	LK = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(LK)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LL
	h = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if h == 0 {
		aF = 0
		B = eQ
		H = b
		I = g
		J = 79
		K = c
		L = d
		N = f
		O = aF
		P = aF
		Q = aF
		R = aF
		S = aF
		T = aF
		U = aF
		V = aF
		W = aF
		X = aF
		Y = aF
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = aF
		af = aF
		goto a
	}
	rs = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < rs {
		goto cO
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = rt
	if rt != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
cO:
	LM = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[74])))
	eR = Fn2995(m, LN)
	a = m.M
	if eR == 0 {
		wN = 80
		wO = c
		wP = d
		wQ = f
		wR = h
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eR
	LO = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LP
	j = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if j == 0 {
		aV = 0
		B = eR
		H = b
		I = g
		J = 80
		K = c
		L = d
		N = f
		O = h
		P = aV
		Q = aV
		R = aV
		S = aV
		T = aV
		U = aV
		V = aV
		W = aV
		X = aV
		Y = aV
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = aV
		af = aV
		goto a
	}
	ru = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < ru {
		goto cP
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = rv
	if rv != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
cP:
	LQ = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[75])))
	eS = Fn2995(m, LR)
	a = m.M
	if eS == 0 {
		wS = 81
		wT = c
		wU = d
		wV = f
		wW = h
		wX = j
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eS
	LS = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LT
	l = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if l == 0 {
		bg = 0
		B = eS
		H = b
		I = g
		J = 81
		K = c
		L = d
		N = f
		O = h
		P = bg
		Q = bg
		R = bg
		S = bg
		T = bg
		U = bg
		V = bg
		W = bg
		X = bg
		Y = bg
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = bg
		goto a
	}
	rw = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < rw {
		goto cQ
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = rx
	if rx != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
cQ:
	LU = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[37])))
	eT = Fn2995(m, LV)
	a = m.M
	if eT == 0 {
		wY = 82
		wZ = c
		w0 = d
		w1 = f
		w2 = h
		w3 = j
		w4 = l
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eT
	LW = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LX
	o = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if o == 0 {
		bz = 0
		B = eT
		H = b
		I = g
		J = 82
		K = c
		L = d
		N = f
		O = h
		P = bz
		Q = bz
		R = bz
		S = bz
		T = bz
		U = bz
		V = bz
		W = bz
		X = bz
		Y = bz
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	ry = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < ry {
		goto cR
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = rz
	if rz != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
cR:
	LY = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(LY)+uint32(_consts[80])))
	eU = Fn2995(m, LZ)
	a = m.M
	if eU == 0 {
		w5 = 83
		w6 = c
		w7 = d
		w8 = f
		w9 = h
		xa = o
		xb = j
		xc = l
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eU
	L0 = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L3
	s = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if s == 0 {
		bN = 0
		B = eU
		H = b
		I = g
		J = 83
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = bN
		R = bN
		S = bN
		T = bN
		U = bN
		V = bN
		W = bN
		X = bN
		Y = bN
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < rA {
		goto cS
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = rB
	if rB != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cS:
	L5 = m.G1
	L7 = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[86])))
	eV = Fn2995(m, L7)
	a = m.M
	if eV == 0 {
		xd = 84
		xe = c
		xf = d
		xg = f
		xh = h
		xi = o
		xj = s
		xk = j
		xl = l
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eV
	Ma = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Mb
	u = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if u == 0 {
		cu = 0
		B = eV
		H = b
		I = g
		J = 84
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = cu
		S = cu
		T = cu
		U = cu
		V = cu
		W = cu
		X = cu
		Y = cu
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rC = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < rC {
		goto cT
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = rD
	if rD != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
cT:
	Mc = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[72])))
	eW = Fn2995(m, Md)
	a = m.M
	if eW == 0 {
		xm = 85
		xn = c
		xo = d
		xp = f
		xq = h
		xr = o
		xs = s
		xt = u
		xu = j
		xv = l
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eW
	Me = m.G1
	Mf = *(*int32)(unsafe.Add(a, uint32(Me)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Mf
	A = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if A == 0 {
		dJ = 0
		B = eW
		H = b
		I = g
		J = 85
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = dJ
		T = dJ
		U = dJ
		V = dJ
		W = dJ
		X = dJ
		Y = dJ
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rE = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < rE {
		goto cU
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = rF
	if rF != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
cU:
	Mg = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[73])))
	eX = Fn2995(m, Mh)
	a = m.M
	if eX == 0 {
		xw = 86
		xx = c
		xy = d
		xz = f
		xA = h
		xB = o
		xC = s
		xD = u
		xE = A
		xF = j
		xG = l
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eX
	Mi = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Mj
	F = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if F == 0 {
		eY = 0
		B = eX
		H = b
		I = g
		J = 86
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = A
		T = eY
		U = eY
		V = eY
		W = eY
		X = eY
		Y = eY
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rG = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < rG {
		goto cV
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = rH
	if rH != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
cV:
	Mk = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[76])))
	eZ = Fn2995(m, Ml)
	a = m.M
	if eZ == 0 {
		xH = 87
		xI = c
		xJ = d
		xK = f
		xL = h
		xM = o
		xN = s
		xO = u
		xP = A
		xQ = F
		xR = j
		xS = l
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eZ
	Mm = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Mn
	as = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if as == 0 {
		fH = 0
		B = eZ
		H = b
		I = g
		J = 87
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = A
		T = F
		U = fH
		V = fH
		W = fH
		X = fH
		Y = fH
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rI = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < rI {
		goto cW
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = rJ
	if rJ != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
cW:
	Mo = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[77])))
	e0 = Fn2995(m, Mp)
	a = m.M
	if e0 == 0 {
		xT = 88
		xU = c
		xV = d
		xW = f
		xX = h
		xY = o
		xZ = s
		x0 = u
		x1 = A
		x2 = F
		x3 = as
		x4 = j
		x5 = l
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e0
	Mq = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Mr
	aW = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if aW == 0 {
		gT = 0
		B = e0
		H = b
		I = g
		J = 88
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = A
		T = F
		U = as
		V = gT
		W = gT
		X = gT
		Y = gT
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rK = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < rK {
		goto cX
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = rL
	if rL != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
cX:
	Ms = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[69])))
	e1 = Fn2995(m, Mt)
	a = m.M
	if e1 == 0 {
		x6 = 89
		x7 = c
		x8 = d
		x9 = f
		ya = h
		yb = o
		yc = s
		yd = u
		ye = A
		yf = F
		yg = as
		yh = aW
		yi = j
		yj = l
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e1
	Mu = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Mv
	bA = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if bA == 0 {
		jh = 0
		B = e1
		H = b
		I = g
		J = 89
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = A
		T = F
		U = as
		V = aW
		W = jh
		X = jh
		Y = jh
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rM = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < rM {
		goto cY
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = rN
	if rN != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
cY:
	Mw = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[78])))
	e2 = Fn2995(m, Mx)
	a = m.M
	if e2 == 0 {
		yk = 90
		yl = c
		ym = d
		yn = f
		yo = h
		yp = o
		yq = s
		yr = u
		ys = A
		yt = F
		yu = as
		yv = aW
		yw = bA
		yx = j
		yy = l
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e2
	My = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Mz
	cv = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if cv == 0 {
		rO = 0
		B = e2
		H = b
		I = g
		J = 90
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = A
		T = F
		U = as
		V = aW
		W = bA
		X = rO
		Y = rO
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rP = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < rP {
		goto cZ
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = rQ
	if rQ != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
cZ:
	MA = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(MA)+uint32(_consts[70])))
	e3 = Fn2995(m, MB)
	a = m.M
	if e3 == 0 {
		yz = 91
		yA = c
		yB = d
		yC = f
		yD = h
		yE = o
		yF = s
		yG = u
		yH = A
		yI = F
		yJ = as
		yK = aW
		yL = bA
		yM = cv
		yN = j
		yO = l
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e3
	MC = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = MD
	e4 = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if e4 == 0 {
		B = e3
		H = b
		I = g
		J = 91
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = A
		T = F
		U = as
		V = aW
		W = bA
		X = cv
		Y = 0
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rR = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < rR {
		goto c0
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = rS
	if rS != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	e5 = Fn2998(m, b+96, 21)
	a = m.M
	if e5 == 0 {
		bZ = i
		b0 = b
		b1 = 70
		b2 = c
		b3 = d
		b4 = f
		b5 = h
		b6 = o
		b7 = s
		b8 = u
		b9 = A
		ca = F
		cb = as
		cc = aW
		cd = bA
		ce = cv
		cf = e4
		cg = p
		ch = e
		ci = k
		cj = n
		ck = g
		cl = j
		cm = l
		goto v
	}
	rT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < rT {
		goto c1
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = rU
	if rU != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c1:
	rV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < rV {
		goto c2
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = rW
	if rW != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c2:
	rX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < rX {
		goto c3
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = rY
	if rY != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c3:
	rZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < rZ {
		goto c4
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = r0
	if r0 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c4:
	r1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r1 {
		goto c5
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = r2
	if r2 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c5:
	r3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r3 {
		goto c6
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r4
	if r4 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c6:
	r5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r5 {
		goto c7
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r6
	if r6 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c7:
	r7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r7 {
		goto c8
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r8
	if r8 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c8:
	r9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r9 {
		goto c9
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = sa
	if sa != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c9:
	sb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < sb {
		goto da
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = sc
	if sc != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
da:
	sd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < sd {
		goto db
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = se
	if se != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
db:
	sf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < sf {
		goto dc
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = sg
	if sg != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
dc:
	sh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < sh {
		goto dd
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = si
	if si != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
dd:
	sj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < sj {
		goto de
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = sk
	if sk != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
de:
	sl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < sl {
		goto df
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = sm
	if sm != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
df:
	sn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < sn {
		goto dg
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = so
	if so != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
dg:
	sp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < sp {
		goto dh
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = sq
	if sq != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
dh:
	sr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < sr {
		goto di
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ss
	if ss != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
di:
	st = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < st {
		goto dj
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = su
	if su != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dj:
	sv = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < sv {
		goto dk
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = sw
	if sw != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
dk:
	sx = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < sx {
		goto dl
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = sy
	if sy != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
dl:
	sz = 0
	sA = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[1])))
	MF = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[109])))
	MG = m.Env.PyDict_SetItem(m, ME, MF, e5)
	a = m.M
	if !(sz <= MG) {
		f8 = e5
		f9 = 70
		ga = sz
		goto D
	}
	sB = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < sB {
		goto dm
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = sC
	if sC != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
dm:
	gU = 94
	MH = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[109])))
	aX = Fn2995(m, MI)
	a = m.M
	if aX == 0 {
		bU = gU
		goto p
	}
	sD = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	MJ = m.G37
	if sD == MJ {
		goto eP
	}
	MK = m.G32
	if sD != MK {
		goto eQ
	}
eP:
	sE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if sE <= 1073741823 {
		goto eR
	}
	gZ = 0
	fK = 0
	t = aX
ar:
	bO = gZ
as:
	if fK != 0 {
		goto eS
	}
	MN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	MO = m.G37
	sK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if MN != MO {
		goto eT
	}
	if sK <= bO {
		goto I
	}
	MP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(MP+bO<<2)))
	sL = *(*int32)(unsafe.Add(a, uint32(jj)))
	if sL < 1073741824 {
		jl = jj
		sN = sL
		goto dn
	}
	jm = jj
do:
	G = jm
	g1 = bO + 1
eU:
	up = *(*int32)(unsafe.Add(a, uint32(G)+4))
	OE = m.G32
	if up == OE {
		goto eV
	}
	OF = m.G37
	if up != OF {
		goto eW
	}
	uq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uq != 2 {
		f0 = uq
		goto dp
	}
	ur = *(*int32)(unsafe.Add(a, uint32(G)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(ur)))
	us = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < us {
		ut = ur
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = us + 1
	OG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ut = OG
eX:
	jB = *(*int32)(unsafe.Add(a, uint32(ut)+4))
	uu = *(*int32)(unsafe.Add(a, uint32(jB)))
	if uu <= 1073741823 {
		uB = uu
		jE = jB
		uC = g2
		goto dq
	}
	f1 = jB
	f2 = g2
dr:
	uD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < uD {
		bD = f1
		bS = f2
		goto J
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = uE
	if uE == 0 {
		uK = G
		uL = f1
		uM = f2
		goto ds
	}
	bD = f1
	bS = f2
J:
	uN = 0
	uO = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[1])))
	OS = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[110])))
	OT = m.Env.PyDict_SetItem(m, OR, OS, bS)
	a = m.M
	if uN <= OT {
		goto eY
	}
	a4 = 0
	fj = a4
	fk = a4
	fl = gU
	fm = a4
	fn = a4
	fo = a4
	fp = a4
	fq = a4
	fr = a4
	fs = uN
	ft = a4
	fu = a4
	fv = a4
	fw = a4
	fx = bD
	fy = bS
	fz = t
	goto y
dt:
	if 1073741823 < ji {
		gZ = gW
		fK = gX
		t = gY
		goto ar
	}
	sJ = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = sJ
	if sJ != 0 {
		gZ = gW
		fK = gX
		t = gY
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	gZ = gW
	fK = gX
	t = gY
	goto ar
eQ:
	sH = 0
	gV = m.Env.PyObject_GetIter(m, aX)
	a = m.M
	if gV != 0 {
		goto eZ
	}
	fI = 0
	y8 = aX
	y9 = fI
	za = 94
	zb = sH
	zc = fI
	zd = fI
	ze = fI
	zf = fI
	goto a0
eR:
	sF = sE + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = sF
	sG = 0
	gW = sG
	ji = sF
	gX = sG
	gY = aX
	goto dt
eZ:
	ML = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	sI = *(*int32)(unsafe.Add(a, uint32(ML)+112))
	if sI == 0 {
		fJ = 0
		zg = aX
		zh = fJ
		zi = 94
		zj = sH
		zk = gV
		zl = fJ
		zm = fJ
		zn = fJ
		zo = fJ
		goto aZ
	}
	MM = *(*int32)(unsafe.Add(a, uint32(aX)))
	gW = -1
	ji = MM
	gX = sI
	gY = gV
	goto dt
du:
	wB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < wB {
		goto dv
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = wC
	if wC != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
dv:
	Pk = Fn3003(m)
	a = m.M
	if Pk != 0 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = wA
	wD = m.G1
	if dP != 0 {
		goto e1
	}
	wE = 21106
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = wD + wE
	Pl = m.G26
	Pm = *(*int32)(unsafe.Add(a, uint32(Pl)))
	Pn = m.Env.PyErr_Format(m, Pm, wD+41674, b+32)
	a = m.M
e0:
	aI = 0
	hc = aI
	hd = aI
	he = 94
	hf = aI
	hg = aI
	hh = aI
	hi = 0
	hj = aI
	hk = aI
	hl = aI
	hm = aI
	hn = aI
	ho = aI
	hp = aI
	hq = aI
	hr = dP
	hs = t
	ht = 1
	goto ak
dw:
	hb = 0
	Ap = wp
	Aq = b
	Ar = wq
	As = wr
	At = ws
	Au = hb
	Av = hb
	Aw = hb
	Ax = hb
	Ay = wt
	Az = wu
	AA = wv
	AB = ww
	AC = e
	AD = wx
	AE = wy
	AF = wz
	goto aP
dx:
	fj = wc
	fk = wd
	fl = 95
	fm = we
	fn = wf
	fo = wg
	fp = wh
	fq = 0
	fr = wi
	fs = wj
	ft = wk
	fu = wl
	fv = wm
	fw = wn
	fx = wo
	fy = 0
	fz = t
	goto y
dy:
	fj = vZ
	fk = v0
	fl = 96
	fm = v1
	fn = v2
	fo = v3
	fp = v4
	fq = v5
	fr = vo
	fs = v6
	ft = v7
	fu = v8
	fv = v9
	fw = wa
	fx = au
	fy = wb
	fz = t
	goto y
dz:
	vZ = vN
	v0 = vO
	v1 = vP
	v2 = vQ
	v3 = vR
	v4 = vS
	v5 = vT
	v6 = vU
	v7 = vV
	v8 = vW
	v9 = vX
	wa = vY
	wb = 0
	goto dy
dA:
	a8 = 0
	vN = a8
	vO = a8
	vP = a8
	vQ = a8
	vR = a8
	vS = a8
	vT = a8
	vU = a8
	vV = a8
	vW = a8
	vX = a8
	vY = a8
	goto dz
e3:
	vN = vC
	vO = vD
	vP = vE
	vQ = vF
	vR = vG
	vS = vH
	vT = vI
	vU = vJ
	vV = vK
	vW = vL
	vX = vM
	vY = fb
	goto dz
K:
	bT = g8
at:
	if f5 != 0 {
		goto e4
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	O4 = m.G37
	vc = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if O3 != O4 {
		goto e5
	}
	if vc <= bT {
		goto L
	}
	O5 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(O5+bT<<2)))
	vd = *(*int32)(unsafe.Add(a, uint32(jH)))
	if vd < 1073741824 {
		jJ = jH
		vf = vd
		goto dB
	}
	jK = jH
dC:
	fa = jK
	g9 = bT + 1
e6:
	vk = 0
	vl = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[1])))
	Pa = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[111])))
	Pb = m.Env.PyDict_SetItem(m, O9, Pa, fa)
	a = m.M
	if vk <= Pb {
		goto e7
	}
	f6 = 0
	jT = fa
	jU = b
	jV = f6
	jW = 95
	jX = au
	jY = f6
	jZ = t
	j0 = vk
	j1 = e
	j2 = f6
	j3 = f6
	j4 = f6
	goto am
dD:
	if 1073741823 < jG {
		g8 = g5
		f5 = g6
		au = g7
		goto K
	}
	vb = jG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = vb
	if vb != 0 {
		g8 = g5
		f5 = g6
		au = g7
		goto K
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	g8 = g5
	f5 = g6
	au = g7
	goto K
e8:
	O1 = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	va = *(*int32)(unsafe.Add(a, uint32(O1)+112))
	if va != 0 {
		goto e9
	}
	e9 = 0
	wp = a5
	wq = e9
	wr = 95
	ws = uZ
	wt = g4
	wu = e9
	wv = t
	ww = e9
	wx = e9
	wy = e9
	wz = e9
	goto dw
dE:
	u9 = 0
	wp = u0
	wq = u1
	wr = u2
	ws = u3
	wt = u9
	wu = u9
	wv = u4
	ww = u5
	wx = u6
	wy = u7
	wz = u8
	goto dw
I:
	sQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < sQ {
		goto dF
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = sR
	if sR != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
dF:
	jn = 99
	bP = m.Env.PyDict_New(m)
	a = m.M
	if bP == 0 {
		bU = jn
		goto p
	}
	sS = 0
	sT = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[112])))
	MU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[21])))
	MV = m.Env.PyDict_SetItem(m, bP, MT, MU)
	a = m.M
	if MV < sS {
		jA = sS
		goto au
	}
	sU = 0
	sV = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[113])))
	MX = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[21])))
	MY = m.Env.PyDict_SetItem(m, bP, MW, MX)
	a = m.M
	if MY < sU {
		jA = sU
		goto au
	}
	jo = 0
	fL = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[114])))
	M0 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[115])))
	M1 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[1])))
	M2 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[116])))
	cw = Fn3000(m, fL+684368, MZ, jo, M0, M1, M2)
	a = m.M
	if cw == jo {
		jA = jo
		goto au
	}
	M3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+76)) = bP
	fM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fM {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fM + 1
	if fM == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fM
	if fM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
av:
	sW = 0
	sX = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[1])))
	M5 = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[114])))
	M6 = m.Env.PyDict_SetItem(m, M4, M5, cw)
	a = m.M
	if sW <= M6 {
		goto fa
	}
	aY = 0
	cO = aY
	cP = aY
	cQ = jn
	cR = aY
	cS = aY
	cT = aY
	cU = aY
	cV = sW
	cW = aY
	cX = aY
	cY = aY
	cZ = aY
	c0 = aY
	c1 = aY
	c2 = cw
	goto u
eS:
	sO = m.T0[fK].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if sO != 0 {
		G = sO
		g1 = bO
		goto eU
	}
	sP = m.Env.PyErr_Occurred(m)
	a = m.M
	if sP == 0 {
		goto I
	}
	MQ = m.G27
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)))
	MS = Fn2999(m, sP, MR)
	a = m.M
	if MS != 0 {
		goto fb
	}
	ak = 0
	hc = ak
	hd = ak
	he = gU
	hf = ak
	hg = ak
	hh = ak
	hi = ak
	hj = ak
	hk = ak
	hl = ak
	hm = ak
	hn = ak
	ho = ak
	hp = ak
	hq = ak
	hr = ak
	hs = t
	ht = 1
	goto ak
dn:
	*(*int32)(unsafe.Add(a, uint32(jl))) = sN + 1
	jm = jl
	goto do
eT:
	if sK <= bO {
		goto I
	}
	jk = *(*int32)(unsafe.Add(a, uint32(t+16+bO<<2)))
	sM = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < sM {
		jm = jk
		goto do
	}
	jl = jk
	sN = sM
	goto dn
fb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
au:
	at = 0
	fj = at
	fk = at
	fl = jn
	fm = at
	fn = at
	fo = at
	fp = at
	fq = at
	fr = at
	fs = jA
	ft = at
	fu = at
	fv = at
	fw = at
	fx = at
	fy = at
	fz = bP
	goto y
fa:
	sY = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < sY {
		goto dG
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = sZ
	if sZ != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
dG:
	jp = 105
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ == 0 {
		bU = jp
		goto p
	}
	s0 = 0
	s1 = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[117])))
	M8 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[21])))
	M9 = m.Env.PyDict_SetItem(m, bQ, M7, M8)
	a = m.M
	if M9 < s0 {
		jz = s0
		goto aw
	}
	s2 = 0
	s3 = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[113])))
	Nb = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[118])))
	Nc = m.Env.PyDict_SetItem(m, bQ, Na, Nb)
	a = m.M
	if Nc < s2 {
		jz = s2
		goto aw
	}
	jq = 0
	fN = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[119])))
	Ne = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[115])))
	Nf = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[1])))
	Ng = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[120])))
	cx = Fn3000(m, fN+684384, Nd, jq, Ne, Nf, Ng)
	a = m.M
	if cx == jq {
		jz = jq
		goto aw
	}
	Nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+76)) = bQ
	fO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fO {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fO + 1
	if fO == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fO
	if fO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ax:
	s4 = 0
	s5 = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[1])))
	Nj = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[119])))
	Nk = m.Env.PyDict_SetItem(m, Ni, Nj, cx)
	a = m.M
	if s4 <= Nk {
		goto fc
	}
	al = 0
	h7 = al
	h8 = al
	h9 = jp
	ia = al
	ib = al
	ic = al
	id = al
	ie = al
	ig = al
	ih = al
	ii = al
	ij = al
	ik = al
	il = al
	im = al
	in = al
	io = cx
	ip = s4
	goto aj
aw:
	a2 = 0
	cO = a2
	cP = a2
	cQ = jp
	cR = a2
	cS = a2
	cT = a2
	cU = a2
	cV = jz
	cW = a2
	cX = a2
	cY = a2
	cZ = a2
	c0 = a2
	c1 = a2
	c2 = bQ
	goto u
fc:
	s6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < s6 {
		goto dH
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = s7
	if s7 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
dH:
	jr = 114
	bR = m.Env.PyDict_New(m)
	a = m.M
	if bR == 0 {
		bU = jr
		goto p
	}
	s8 = 0
	s9 = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[121])))
	Nm = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[122])))
	Nn = m.Env.PyDict_SetItem(m, bR, Nl, Nm)
	a = m.M
	if Nn < s8 {
		jy = s8
		goto ay
	}
	ta = 0
	tb = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[113])))
	Np = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[122])))
	Nq = m.Env.PyDict_SetItem(m, bR, No, Np)
	a = m.M
	if Nq < ta {
		jy = ta
		goto ay
	}
	js = 0
	fP = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[123])))
	Ns = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[115])))
	Nt = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[1])))
	Nu = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[124])))
	cy = Fn3000(m, fP+684400, Nr, js, Ns, Nt, Nu)
	a = m.M
	if cy == js {
		jy = js
		goto ay
	}
	Nv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+76)) = bR
	fQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fQ + 1
	if fQ == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fQ
	if fQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
az:
	tc = 0
	td = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[1])))
	Nx = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[123])))
	Ny = m.Env.PyDict_SetItem(m, Nw, Nx, cy)
	a = m.M
	if tc <= Ny {
		goto fd
	}
	aZ = 0
	cO = aZ
	cP = aZ
	cQ = jr
	cR = aZ
	cS = aZ
	cT = aZ
	cU = aZ
	cV = tc
	cW = aZ
	cX = aZ
	cY = aZ
	cZ = aZ
	c0 = aZ
	c1 = aZ
	c2 = cy
	goto u
ay:
	am = 0
	h7 = am
	h8 = am
	h9 = jr
	ia = am
	ib = am
	ic = am
	id = am
	ie = am
	ig = am
	ih = am
	ii = am
	ij = am
	ik = am
	il = am
	im = am
	in = am
	io = bR
	ip = jy
	goto aj
fd:
	te = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < te {
		goto dI
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = tf
	if tf != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
dI:
	Nz = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[17])))
	dK = Fn2995(m, NA)
	a = m.M
	if dK == 0 {
		bU = 152
		goto p
	}
	tg = 152
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		f8 = dK
		f9 = tg
		ga = 0
		goto D
	}
	th = 0
	ti = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[113])))
	NC = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[125])))
	ND = m.Env.PyDict_SetItem(m, cz, NB, NC)
	a = m.M
	if ND < th {
		uo = th
		goto dJ
	}
	jt = 0
	fR = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[126])))
	NF = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[115])))
	NG = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[1])))
	NH = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[127])))
	dL = Fn3000(m, fR+684416, NE, jt, NF, NG, NH)
	a = m.M
	if dL == jt {
		uo = jt
		goto dJ
	}
	NI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+76)) = cz
	fS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fS + 1
	if fS == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fS
	if fS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aA:
	tj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = tj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dL
	e6 = Fn2997(m, dK, b+100, -2147483647, tj)
	a = m.M
	tk = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < tk {
		goto dK
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = tl
	if tl != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
dK:
	tm = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < tm {
		goto dL
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = tn
	if tn != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
dL:
	to = 152
	if e6 == 0 {
		bU = to
		goto p
	}
	tp = 0
	tq = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[1])))
	NK = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[126])))
	NL = m.Env.PyDict_SetItem(m, NJ, NK, e6)
	a = m.M
	if tp <= NL {
		goto fe
	}
	a0 = 0
	cO = a0
	cP = a0
	cQ = to
	cR = a0
	cS = a0
	cT = a0
	cU = a0
	cV = tp
	cW = a0
	cX = a0
	cY = a0
	cZ = a0
	c0 = a0
	c1 = a0
	c2 = e6
	goto u
dJ:
	bC = 0
	j5 = dK
	j6 = b
	j7 = bC
	j8 = tg
	j9 = uo
	ka = cz
	kb = bC
	kc = bC
	kd = bC
	ke = bC
	kf = bC
	kg = bC
	kh = e
	ki = bC
	kj = bC
	kk = bC
	goto al
fe:
	tr = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < tr {
		goto dM
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = ts
	if ts != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
dM:
	tt = 174
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		bU = tt
		goto p
	}
	tu = 0
	tv = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[117])))
	NN = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[21])))
	NO = m.Env.PyDict_SetItem(m, bB, NM, NN)
	a = m.M
	if NO < tu {
		uf = tu
		goto dN
	}
	tw = 0
	tx = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[128])))
	NQ = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[23])))
	NR = m.Env.PyDict_SetItem(m, bB, NP, NQ)
	a = m.M
	if NR < tw {
		uf = tw
		goto dN
	}
	ty = 0
	tz = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[113])))
	NT = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[129])))
	NU = m.Env.PyDict_SetItem(m, bB, NS, NT)
	a = m.M
	if NU < ty {
		ue = ty
		goto dO
	}
	ju = 0
	fT = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[130])))
	NW = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[115])))
	NX = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[1])))
	NY = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[131])))
	cA = Fn3000(m, fT+684432, NV, ju, NW, NX, NY)
	a = m.M
	if cA == ju {
		ue = ju
		goto dO
	}
	NZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+76)) = bB
	fU = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fU + 1
	if fU == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fU
	if fU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aB:
	tA = 0
	tB = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[1])))
	N1 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[130])))
	N2 = m.Env.PyDict_SetItem(m, N0, N1, cA)
	a = m.M
	if tA <= N2 {
		goto ff
	}
	f8 = cA
	f9 = 174
	ga = tA
	goto D
dP:
	fZ = 0
	cO = ug
	cP = uh
	cQ = tt
	cR = ui
	cS = uj
	cT = uk
	cU = ul
	cV = um
	cW = un
	cX = fZ
	cY = fZ
	cZ = fZ
	c0 = fZ
	c1 = fZ
	c2 = bB
	goto u
dN:
	dO = 0
	ug = dO
	uh = dO
	ui = dO
	uj = dO
	uk = dO
	ul = dO
	um = uf
	un = dO
	goto dP
dO:
	dN = 0
	ug = dN
	uh = dN
	ui = dN
	uj = dN
	uk = dN
	ul = dN
	um = dN
	un = ue
	goto dP
ff:
	tC = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < tC {
		goto dQ
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = tD
	if tD != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
dQ:
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		bU = 351
		goto p
	}
	tE = 0
	jv = 351
	tF = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[121])))
	N4 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[122])))
	N5 = m.Env.PyDict_SetItem(m, bh, N3, N4)
	a = m.M
	if N5 < tE {
		gb = bh
		gc = jv
		gd = tE
		goto C
	}
	tG = 0
	tH = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[113])))
	N7 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[132])))
	N8 = m.Env.PyDict_SetItem(m, bh, N6, N7)
	a = m.M
	if N8 < tG {
		gb = bh
		gc = jv
		gd = tG
		goto C
	}
	tI = 0
	fV = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[133])))
	Oa = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[115])))
	Ob = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	Oc = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[134])))
	cB = Fn3000(m, fV+684448, N9, tI, Oa, Ob, Oc)
	a = m.M
	if cB == 0 {
		e7 = 0
		u0 = bh
		u1 = e7
		u2 = jv
		u3 = tI
		u4 = e7
		u5 = e7
		u6 = e7
		u7 = e7
		u8 = e7
		goto dE
	}
	Od = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+76)) = bh
	fW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fW + 1
	if fW == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fW
	if fW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aC:
	tJ = 0
	tK = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[1])))
	Of = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[133])))
	Og = m.Env.PyDict_SetItem(m, Oe, Of, cB)
	a = m.M
	if !(tJ <= Og) {
		a1 = 0
		cO = a1
		cP = a1
		cQ = 351
		cR = a1
		cS = a1
		cT = a1
		cU = tJ
		cV = a1
		cW = a1
		cX = a1
		cY = a1
		cZ = a1
		c0 = a1
		c1 = a1
		c2 = cB
		goto u
	}
	tL = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < tL {
		goto dR
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = tM
	if tM != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
dR:
	tN = 396
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		bU = tN
		goto p
	}
	tO = 0
	tP = m.G1
	Oh = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[135])))
	Oi = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[136])))
	Oj = m.Env.PyDict_SetItem(m, bi, Oh, Oi)
	a = m.M
	if Oj < tO {
		jx = tO
		goto aD
	}
	tQ = 0
	tR = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[137])))
	Ol = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[138])))
	Om = m.Env.PyDict_SetItem(m, bi, Ok, Ol)
	a = m.M
	if Om < tQ {
		jx = tQ
		goto aD
	}
	tS = 0
	tT = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[139])))
	Oo = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[21])))
	Op = m.Env.PyDict_SetItem(m, bi, On, Oo)
	a = m.M
	if Op < tS {
		jx = tS
		goto aD
	}
	tU = 0
	tV = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[113])))
	Or = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[140])))
	Os = m.Env.PyDict_SetItem(m, bi, Oq, Or)
	a = m.M
	if Os < tU {
		t4 = tU
		goto dS
	}
	jw = 0
	fX = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[141])))
	Ou = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[115])))
	Ov = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[1])))
	Ow = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[142])))
	cC = Fn3000(m, fX+684464, Ot, jw, Ou, Ov, Ow)
	a = m.M
	if cC == jw {
		t4 = jw
		goto dS
	}
	Ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+76)) = bi
	fY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fY {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fY + 1
	if fY == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fY
	if fY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aE:
	tW = 0
	tX = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[1])))
	Oz = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[141])))
	OA = m.Env.PyDict_SetItem(m, Oy, Oz, cC)
	a = m.M
	if tW <= OA {
		goto fg
	}
	f8 = cC
	f9 = 396
	ga = tW
	goto D
dT:
	g0 = 0
	cO = t5
	cP = t6
	cQ = tN
	cR = t7
	cS = t8
	cT = t9
	cU = ua
	cV = ub
	cW = uc
	cX = ud
	cY = g0
	cZ = g0
	c0 = g0
	c1 = g0
	c2 = bi
	goto u
aD:
	cE = 0
	t5 = cE
	t6 = cE
	t7 = cE
	t8 = cE
	t9 = cE
	ua = cE
	ub = cE
	uc = jx
	ud = cE
	goto dT
dS:
	cD = 0
	t5 = cD
	t6 = cD
	t7 = cD
	t8 = cD
	t9 = cD
	ua = cD
	ub = cD
	uc = cD
	ud = t4
	goto dT
fg:
	tY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < tY {
		goto dU
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = tZ
	if tZ != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
dU:
	e8 = m.Env.PyDict_New(m)
	a = m.M
	if e8 == 0 {
		dM = 0
		Ba = dM
		Bb = dM
		Bc = 1
		Bd = dM
		Be = dM
		Bf = dM
		Bg = dM
		Bh = dM
		goto eD
	}
	t0 = 0
	t1 = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[1])))
	OC = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[143])))
	OD = m.Env.PyDict_SetItem(m, OB, OC, e8)
	a = m.M
	if !(t0 <= OD) {
		f8 = e8
		f9 = 1
		ga = t0
		goto D
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < t2 {
		co = b
		goto r
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = t3
	if t3 != 0 {
		co = b
		goto r
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	co = b
	goto r
ds:
	m.Env.X_Py_Dealloc(m, uK)
	a = m.M
	bD = uL
	bS = uM
	goto J
fh:
	uF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < uF {
		goto dV
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = uG
	if uG != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dV:
	OO = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(OO)+112))
	dP = m.T0[jF].(func(*base.Module, int32) int32)(m, a3)
	a = m.M
	if dP != 0 {
		goto fi
	}
	wA = 0
	goto du
dW:
	jL = 94
	jM = 0
	goto ao
eW:
	a3 = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if a3 != 0 {
		goto fh
	}
	goto dW
dq:
	*(*int32)(unsafe.Add(a, uint32(jE))) = uB + 1
	f1 = jE
	f2 = uC
	goto dr
fj:
	g3 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	uz = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < uz {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(g3))) = uz + 1
fk:
	jD = *(*int32)(unsafe.Add(a, uint32(G)+20))
	uA = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741824 <= uA {
		f1 = jD
		f2 = g3
		goto dr
	}
	uB = uA
	jE = jD
	uC = g3
	goto dq
dp:
	if f0 < 3 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	OH = m.G1
	OI = m.G26
	OJ = *(*int32)(unsafe.Add(a, uint32(OI)))
	OK = m.Env.PyErr_Format(m, OJ, OH+104471, b)
	a = m.M
	goto dW
eV:
	uv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uv == 2 {
		goto fj
	}
	f0 = uv
	goto dp
fl:
	jC = 0
	uw = 94
	if f0 < jC {
		jL = uw
		jM = jC
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f0
	ux = m.G1
	if f0 == 1 {
		goto fm
	}
	uy = 21106
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ux + uy
	OL = m.G26
	OM = *(*int32)(unsafe.Add(a, uint32(OL)))
	ON = m.Env.PyErr_Format(m, OM, ux+41674, b+16)
	a = m.M
	jL = uw
	jM = jC
	goto ao
fm:
	uy = 104795
	goto fn
fi:
	f3 = m.T0[jF].(func(*base.Module, int32) int32)(m, a3)
	a = m.M
	if f3 == 0 {
		wA = 1
		goto du
	}
	uH = 0
	OP = m.T0[jF].(func(*base.Module, int32) int32)(m, a3)
	a = m.M
	OQ = Fn3001(m, OP)
	a = m.M
	if !(uH <= OQ) {
		bj = 0
		hc = bj
		hd = bj
		he = 94
		hf = bj
		hg = bj
		hh = bj
		hi = uH
		hj = bj
		hk = bj
		hl = bj
		hm = bj
		hn = bj
		ho = bj
		hp = a3
		hq = f3
		hr = dP
		hs = t
		ht = 1
		goto ak
	}
	uI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < uI {
		bD = f3
		bS = dP
		goto J
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = uJ
	if uJ != 0 {
		bD = f3
		bS = dP
		goto J
	}
	uK = a3
	uL = f3
	uM = dP
	goto ds
eY:
	uP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < uP {
		goto dX
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = uQ
	if uQ != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dX:
	uR = 0
	uS = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[1])))
	OV = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[144])))
	OW = m.Env.PyDict_SetItem(m, OU, OV, bD)
	a = m.M
	if !(uR <= OW) {
		aG = 0
		fj = aG
		fk = aG
		fl = gU
		fm = aG
		fn = aG
		fo = aG
		fp = aG
		fq = aG
		fr = aG
		fs = uR
		ft = aG
		fu = aG
		fv = aG
		fw = aG
		fx = bD
		fy = aG
		fz = t
		goto y
	}
	uT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < uT {
		goto dY
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = uU
	if uU != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dY:
	OX = m.G1
	OY = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[110])))
	a5 = Fn2995(m, OY)
	a = m.M
	if a5 == 0 {
		aH = 0
		wc = aH
		wd = aH
		we = aH
		wf = aH
		wg = aH
		wh = aH
		wi = aH
		wj = aH
		wk = aH
		wl = aH
		wm = aH
		wn = aH
		wo = aH
		goto dx
	}
	uV = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	OZ = m.G37
	if uV == OZ {
		goto fo
	}
	O0 = m.G32
	if uV != O0 {
		goto fp
	}
fo:
	uW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uW <= 1073741823 {
		goto fq
	}
	g8 = 0
	f5 = 0
	au = a5
	goto K
fp:
	uZ = 0
	g4 = m.Env.PyObject_GetIter(m, a5)
	a = m.M
	if g4 != 0 {
		goto e8
	}
	f4 = 0
	u0 = a5
	u1 = f4
	u2 = 95
	u3 = uZ
	u4 = t
	u5 = f4
	u6 = f4
	u7 = f4
	u8 = f4
	goto dE
fq:
	uX = uW + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = uX
	uY = 0
	g5 = uY
	g6 = uY
	g7 = a5
	jG = uX
	goto dD
e9:
	O2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g5 = -1
	g6 = va
	g7 = g4
	jG = O2
	goto dD
L:
	vi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < vi {
		bO = g1
		goto as
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = vj
	if vj != 0 {
		bO = g1
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	bO = g1
	goto as
e4:
	vg = m.T0[f5].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if vg != 0 {
		fa = vg
		g9 = bT
		goto e6
	}
	vh = m.Env.PyErr_Occurred(m)
	a = m.M
	if vh == 0 {
		goto L
	}
	O6 = m.G27
	O7 = *(*int32)(unsafe.Add(a, uint32(O6)))
	O8 = Fn2999(m, vh, O7)
	a = m.M
	if O8 != 0 {
		goto fr
	}
	a6 = 0
	wc = a6
	wd = a6
	we = a6
	wf = a6
	wg = a6
	wh = a6
	wi = a6
	wj = a6
	wk = a6
	wl = a6
	wm = a6
	wn = a6
	wo = au
	goto dx
dB:
	*(*int32)(unsafe.Add(a, uint32(jJ))) = vf + 1
	jK = jJ
	goto dC
e5:
	if vc <= bT {
		goto L
	}
	jI = *(*int32)(unsafe.Add(a, uint32(au+16+bT<<2)))
	ve = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < ve {
		jK = jI
		goto dC
	}
	jJ = jI
	vf = ve
	goto dB
fr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
e7:
	vm = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < vm {
		goto dZ
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = vn
	if vn != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
dZ:
	vo = 0
	Pc = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(Pc)+uint32(_consts[87])))
	fb = Fn2995(m, Pd)
	a = m.M
	if fb == vo {
		goto dA
	}
	Pe = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[111])))
	fc = Fn2995(m, Pf)
	a = m.M
	if fc != 0 {
		goto fs
	}
	bk = 0
	vC = bk
	vD = bk
	vE = bk
	vF = bk
	vG = bk
	vH = bk
	vI = bk
	vJ = bk
	vK = bk
	vL = bk
	vM = bk
ft:
	goto e3
fs:
	a7 = Fn3002(m, fb, fc)
	a = m.M
	if a7 == 0 {
		bE = 0
		vC = bE
		vD = bE
		vE = bE
		vF = bE
		vG = bE
		vH = bE
		vI = bE
		vJ = bE
		vK = bE
		vL = bE
		vM = fc
		goto ft
	}
	vp = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < vp {
		goto d0
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = vq
	if vq != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
d0:
	vr = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < vr {
		goto d1
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = vs
	if vs != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
d1:
	vt = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vt {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = vt + 1
fu:
	Pg = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[144])))
	f7 = Fn2995(m, Ph)
	a = m.M
	if f7 == 0 {
		bl = 0
		vZ = bl
		v0 = bl
		v1 = bl
		v2 = bl
		v3 = bl
		v4 = bl
		v5 = bl
		v6 = bl
		v7 = bl
		v8 = a7
		v9 = bl
		wa = bl
		wb = a7
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f7
	Pi = m.G1
	Pj = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	ha = m.Env.PyObject_VectorcallMethod(m, Pj, b+96, int32(-2147483646), int32(0))
	a = m.M
	vu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vu {
		goto d2
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = vv
	if vv != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
d2:
	vw = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < vw {
		goto d3
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = vx
	if vx != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
d3:
	vy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vy {
		goto d4
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = vz
	if vz != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
d4:
	if ha == 0 {
		goto dA
	}
	vA = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < vA {
		bT = g9
		goto at
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = vB
	if vB != 0 {
		bT = g9
		goto at
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
	bT = g9
	goto at
e1:
	wE = 104795
	goto e2
eb:
	Pz = m.Env.PyErr_Occurred(m)
	a = m.M
	if Pz != 0 {
		co = cn
		goto r
	}
	PA = m.G1
	PB = m.G3
	PC = *(*int32)(unsafe.Add(a, uint32(PB)))
	m.Env.PyErr_SetString(m, PC, PA+59363)
	a = m.M
	co = cn
	goto r
ed:
	CZ = 0
	goto ee
}
func Fn6995(m *base.Module, l0 int32) int32 {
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
	iX = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[146])))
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
	m.Env.PyErr_SetString(m, zT, zR+101991)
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
	*(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[146]))) = l0
	eu = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[147]))) = eu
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
	i2 = m.Env.PyImport_AddModuleRef(m, i1+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[148]))) = i2
	if i2 == 0 {
		goto C
	}
	i3 = m.G1
	i4 = m.Env.PyImport_AddModuleRef(m, i3+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[149]))) = i4
	if i4 == 0 {
		goto C
	}
	i5 = 0
	fC = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[146])))
	zV = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[148])))
	zW = m.Env.PyObject_SetAttrString(m, zU, fC+79008, zV)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fE + 32221
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fE + 43003
	i6 = b + 128
	zY = m.Env.PyOS_snprintf(m, i6, int32(200), fE+57353, b+32)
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
	zK = *(*int32)(unsafe.Add(a, uint32(YS)+uint32(_consts[146])))
	if zK == 0 {
		goto dQ
	}
	YT = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(YT)+uint32(_consts[147])))
	if es^1|base.B2i32(YU == 0) != 0 {
		fB = zK
		goto dR
	}
	iU = m.G1
	Fn7028(m, iU+32216, er, iU+1830)
	a = m.M
	zL = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[146])))
	if zL == 0 {
		bM = a2
		goto o
	}
	fB = zL
dR:
	YV = m.G1
	*(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[146]))) = 0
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
	Y1 = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[146])))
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
	*(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[150]))) = i7
	if i7 == fG {
		bK = fG
		bL = cq
		goto n
	}
	fH = 0
	i8 = m.G1
	i9 = m.Env.PyBytes_FromStringAndSize(m, i8+104795, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[151]))) = i9
	if i9 == fH {
		bK = fH
		bL = cq
		goto n
	}
	fI = 0
	ja = m.G1
	jb = m.Env.PyUnicode_FromStringAndSize(m, ja+104795, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[152]))) = jb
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
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(z1+540224+fK))))
	cr = jd
	ev = z2 | 65280
	b0 = fK + 1
dV:
	if ev&1 == 0 {
		goto dW
	}
	z3 = m.G1
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(z3+540224+b0))))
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
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(z8+538656+ez))))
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
	jg = z5 + 540224 + b0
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
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(z6+540224+b0+2))))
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
	m.Env.PyErr_SetString(m, YR, YP+56996)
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
	Ac = int32(*(*uint16)(unsafe.Add(a, uint32(jo+540096+eC+120))))
	jp = Ac & 511
	jq = m.Env.PyBytes_FromStringAndSize(m, c7+fS, jp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo+856948+eC+2440))) = jq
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
	*(*int32)(unsafe.Add(a, uint32(Ab+856948+ez+884))) = eB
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
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad+856948+fU)))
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
	fV = jx + 859388
	fW = jx + 544098
d9:
	if 54 < uint32(eD) {
		goto ea
	}
	Ag = m.G1
	Ah = int32(*(*int8)(unsafe.Add(a, uint32(Ag+544144+eD))))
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
	jD = Fn6996(m, 0, jC+745776, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[153]))) = jD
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
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[153])))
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
	Ap = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[153])))
	jI = Fn6996(m, Ap, fY+745864, jH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[154]))) = jI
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
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[155])))
	if As == 0 {
		goto eh
	}
	jJ = 0
	fZ = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[146])))
	Au = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[156])))
	Av = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[157])))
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
	Ay = m.Env.PyDict_GetItemString(m, f0, Ax+32221)
	a = m.M
	if Ay != 0 {
		goto ei
	}
	jK = 0
	jL = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[146])))
	AA = m.Env.PyDict_SetItemString(m, f0, jL+32221, Az)
	a = m.M
	if AA < jK {
		Z = jK
		goto j
	}
ei:
	jM = 0
	AB = Fn6997(m)
	a = m.M
	if AB < jM {
		Z = jM
		goto j
	}
	jN = 0
	AC = Fn6998(m)
	a = m.M
	if AC < jN {
		Z = jN
		goto j
	}
	jO = 0
	AD = Fn6999(m)
	a = m.M
	if AD < jO {
		Z = jO
		goto j
	}
	AE = m.G1
	jP = m.G5
	*(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[158]))) = jP
	cs = *(*int32)(unsafe.Add(a, uint32(jP)))
	if cs < 1073741824 {
		goto ej
	}
	AF = m.G1
	AG = m.G5
	*(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[159]))) = AG
ek:
	AI = m.G1
	AJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[160]))) = AJ
el:
	jS = 0
	AM = Fn7001(m)
	a = m.M
	if AM < jS {
		Z = jS
		goto j
	}
	jT = 0
	AN = Fn7002(m)
	a = m.M
	if AN < jT {
		Z = jT
		goto j
	}
	jU = 0
	AO = Fn7003(m)
	a = m.M
	if AO < jU {
		Z = jU
		goto j
	}
	jV = 0
	AP = Fn7004(m)
	a = m.M
	if AP < jV {
		Z = jV
		goto j
	}
	jW = 0
	AQ = Fn7005(m)
	a = m.M
	if AQ < jW {
		Z = jW
		goto j
	}
	jX = 0
	AR = Fn7006(m)
	a = m.M
	if AR < jX {
		Z = jX
		goto j
	}
	jY = 0
	AS = Fn7007(m)
	a = m.M
	if AS < jY {
		Z = jY
		goto j
	}
	jZ = 0
	AT = Fn7008(m)
	a = m.M
	if AT < jZ {
		Z = jZ
		goto j
	}
	j0 = 0
	AU = Fn7009(m)
	a = m.M
	if AU < j0 {
		Z = j0
		goto j
	}
	j1 = 0
	AV = Fn7010(m)
	a = m.M
	if AV < j1 {
		Z = j1
		goto j
	}
	j2 = 0
	f = 1
	AW = Fn7011(m)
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
	*(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[160]))) = jR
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
	*(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[159]))) = jQ
	*(*int32)(unsafe.Add(a, uint32(jQ))) = cs + 1
	if cs != 1073741823 {
		goto en
	}
	goto ek
em:
	f1 = 0
	AX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[161])))
	ct = Fn7012(m, AY, f1, f1)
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
	AZ = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[147])))
	A0 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[161])))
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
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[162])))
	cu = Fn7012(m, A3, f2, f2)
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
	A4 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[147])))
	A5 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[162])))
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
	A7 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A7
	A8 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A8
	A9 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[165])))
	cv = Fn7012(m, A9, b+128, 2)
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
	Ba = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ba
	Bb = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Bb
	ke = kc
eq:
	Bc = *(*int32)(unsafe.Add(a, uint32(b+128+ke<<2)))
	cw = Fn7013(m, cv, Bc)
	a = m.M
	if cw == 0 {
		goto aS
	}
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[147])))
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
	Bi = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Bi
	Bj = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Bj
	Bk = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Bk
	Bl = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Bl
	Y2 = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y2
	Bm = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Bm
	Bn = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[172])))
	cx = Fn7012(m, Bn, b+128, 7)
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
	BW = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = BW
	BX = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = BX
	BY = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[175])))
	cD = Fn7012(m, BY, b+128, 2)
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
	Bo = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Bo
	Bp = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Bp
	Bq = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Bq
	Br = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Br
	Y3 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y3
	Bs = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Bs
	ko = kn
et:
	Bt = *(*int32)(unsafe.Add(a, uint32(b+128+ko<<2)))
	cz = Fn7013(m, cx, Bt)
	a = m.M
	if cz == 0 {
		goto aY
	}
	Bu = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[147])))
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
	Bz = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Bz
	BA = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[177])))
	b2 = Fn7012(m, BA, b+128, 1)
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
	ky = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[176])))
	cA = Fn7013(m, b2, ky)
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
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[147])))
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
	BF = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = BF
	BG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = BG
	BH = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[180])))
	cB = Fn7012(m, BH, b+128, 2)
	a = m.M
	if cB == 0 {
		t = 0
		u = 16
		goto d
	}
	kE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kE
	kF = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = BI
	BJ = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = BJ
	kG = kE
eu:
	BK = *(*int32)(unsafe.Add(a, uint32(b+128+kG<<2)))
	cC = Fn7013(m, cB, BK)
	a = m.M
	if cC == 0 {
		goto aX
	}
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[147])))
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
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[166])))
	a3 = Fn7014(m, BR)
	a = m.M
	if a3 == 0 {
		t = f5
		u = 18
		goto d
	}
	BS = m.G12
	if a3 == BS {
		goto a5
	}
	BT = m.G11
	if a3 == BT {
		goto a5
	}
	BU = m.G5
	if a3 != BU {
		goto ev
	}
a5:
	BV = m.G12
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
	ER = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ER
	ES = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[182])))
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
	cV = Fn7019(m, b+80, cU, mY, m4)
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
	EY = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[147])))
	EZ = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[183])))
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
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[184])))
	aN = Fn7014(m, B8)
	a = m.M
	if aN == 0 {
		zw = f5
		goto aM
	}
	b3 = 21
	bN = 0
	B9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[170])))
	b4 = Fn7014(m, Ca)
	a = m.M
	if b4 == bN {
		zk = bN
		zl = b3
		zm = aN
		goto aN
	}
	k3 = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Cb
	Y4 = *(*int64)(unsafe.Add(a, uint32(k3)+uint32(_consts[186])))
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
	bO = Fn7015(m, b4, cF)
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
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[170])))
	b5 = Fn7014(m, Cd)
	a = m.M
	if b5 == 0 {
		goto aO
	}
	k8 = m.G1
	Y5 = *(*int64)(unsafe.Add(a, uint32(k8)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y5
	Y6 = *(*int64)(unsafe.Add(a, uint32(k8)+uint32(_consts[188])))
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
	BZ = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = BZ
	B0 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B0
	kV = kT
ey:
	B1 = *(*int32)(unsafe.Add(a, uint32(b+128+kV<<2)))
	cE = Fn7013(m, cD, B1)
	a = m.M
	if cE == 0 {
		goto bd
	}
	B2 = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[147])))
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
	cH = Fn7015(m, b5, cG)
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
	cJ = Fn7015(m, aN, cI)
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
	Ce = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[147])))
	Cf = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[189])))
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
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[184])))
	cK = Fn7014(m, Ci)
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
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[189])))
	cL = Fn7014(m, Ck)
	a = m.M
	if cL == 0 {
		t = 0
		u = 22
		goto d
	}
	Cl = m.G25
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
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[184])))
	an = Fn7014(m, Cq)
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
	cN = Fn7015(m, cK, cM)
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
	Cm = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[147])))
	Cn = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[190])))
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
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[170])))
	b6 = Fn7014(m, Cs)
	a = m.M
	if b6 == 0 {
		zg = 0
		zh = 23
		zi = an
		goto aP
	}
	lD = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Ct
	Y7 = *(*int64)(unsafe.Add(a, uint32(lD)+uint32(_consts[192])))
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
	bf = Fn7015(m, b6, cO)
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
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[170])))
	cP = Fn7014(m, Cv)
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
	Y8 = *(*int64)(unsafe.Add(a, uint32(lK)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y8
	Y9 = *(*int64)(unsafe.Add(a, uint32(lK)+uint32(_consts[194])))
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
	cR = Fn7015(m, cP, cQ)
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
	cT = Fn7015(m, an, cS)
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
	Cw = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[147])))
	Cx = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[195])))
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
	Cz = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[150])))
	l5 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[196])))
	CA = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[197])))
	CB = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[198])))
	z = Fn7016(m, l4, Cz, l5, l5, CA, CB)
	a = m.M
	if z == 0 {
		t = l4
		u = 26
		goto d
	}
	CC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	CD = m.G10
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[199])))
	l8 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[200])))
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
	CG = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[201])))
	CH = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[202])))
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
	CJ = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[203])))
	CK = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[202])))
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
	CM = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[204])))
	CN = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[202])))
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
	CP = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[205])))
	CQ = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[206])))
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
	CS = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[207])))
	CT = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[197])))
	CU = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[147])))
	CV = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[208])))
	bg = Fn7017(m, db+745392, mi, CS, CT, CU, CV)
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
	CY = m.G10
	CZ = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[209])))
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
	C2 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[210])))
	C3 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[167])))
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
	C5 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[211])))
	C6 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[167])))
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
	C8 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[212])))
	C9 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[197])))
	Da = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[147])))
	Db = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[213])))
	bh = Fn7017(m, dd+745408, gb, C8, C9, Da, Db)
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
	De = m.G10
	Df = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[214])))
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
	Di = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[150])))
	Dj = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[196])))
	Dk = m.G8
	b7 = Fn7018(m, Dk, Dj, Di, z)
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
	Dm = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[147])))
	Dn = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[196])))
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
	Dp = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[147])))
	Dq = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[215])))
	Dr = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[216])))
	Ds = m.Env.PyDict_SetItem(m, Dp, Dq, Dr)
	a = m.M
	if !(mF <= Ds) {
		t = mF
		u = 46
		goto d
	}
	mG = 0
	gd = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[147])))
	Du = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[217])))
	Dv = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[218])))
	Dw = m.Env.PyDict_SetItem(m, Dt, Du, Dv)
	a = m.M
	if !(mG <= Dw) {
		t = mG
		u = 47
		goto d
	}
	mH = 0
	ge = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[147])))
	Dy = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[219])))
	Dz = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[220])))
	DA = m.Env.PyDict_SetItem(m, Dx, Dy, Dz)
	a = m.M
	if !(mH <= DA) {
		t = mH
		u = 48
		goto d
	}
	gf = 0
	gg = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[147])))
	DC = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[221])))
	DD = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[222])))
	DE = m.Env.PyDict_SetItem(m, DB, DC, DD)
	a = m.M
	if !(gf <= DE) {
		t = gf
		u = 49
		goto d
	}
	DF = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[219])))
	ao = Fn7014(m, DG)
	a = m.M
	if ao == 0 {
		t = gf
		u = 50
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	DH = m.G25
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
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[221])))
	ap = Fn7014(m, DV)
	a = m.M
	if ap == bP {
		zk = bP
		zl = b8
		zm = aa
		goto aN
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	DW = m.G25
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
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[219])))
	aq = Fn7014(m, Ea)
	a = m.M
	if aq == 0 {
		iJ = bP
		iK = b8
		iL = ai
		iM = aa
		goto H
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	Eb = m.G25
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
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[221])))
	ar = Fn7014(m, Ep)
	a = m.M
	if ar == 0 {
		goto I
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	Eq = m.G25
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
	EE = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[219])))
	aP = Fn7014(m, EE)
	a = m.M
	if aP == 0 {
		goto I
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	EF = m.G25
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
	DI = m.G24
	if gh != DI {
		goto eX
	}
	DJ = m.G24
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
	DM = m.G23
	if gh == DM {
		DN = m.G23
		DO = *(*int32)(unsafe.Add(a, uint32(DN)+44))
		DP = m.T0[DO].(func(*base.Module, int32) int32)(m, ao)
		a = m.M
		eF = DP
		goto bH
	}
	DQ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[152])))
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
	DX = m.G24
	if gj != DX {
		goto eZ
	}
	DY = m.G24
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
	D1 = m.G23
	if gj == D1 {
		D2 = m.G23
		D3 = *(*int32)(unsafe.Add(a, uint32(D2)+44))
		D4 = m.T0[D3].(func(*base.Module, int32) int32)(m, ap)
		a = m.M
		eH = D4
		goto bJ
	}
	D5 = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[152])))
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
	Ec = m.G24
	if gl != Ec {
		goto e1
	}
	Ed = m.G24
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
	Eg = m.G23
	if gl == Eg {
		Eh = m.G23
		Ei = *(*int32)(unsafe.Add(a, uint32(Eh)+44))
		Ej = m.T0[Ei].(func(*base.Module, int32) int32)(m, aq)
		a = m.M
		eJ = Ej
		goto bL
	}
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[152])))
	Em = m.Env.PyObject_Format(m, aq, El)
	a = m.M
	eJ = Em
	goto bL
eS:
	Er = m.G24
	if gn != Er {
		goto e2
	}
	Es = m.G24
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
	Ev = m.G23
	if gn == Ev {
		Ew = m.G23
		Ex = *(*int32)(unsafe.Add(a, uint32(Ew)+44))
		Ey = m.T0[Ex].(func(*base.Module, int32) int32)(m, ar)
		a = m.M
		df = Ey
		goto bM
	}
	Ez = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[152])))
	EB = m.Env.PyObject_Format(m, ar, EA)
	a = m.M
	df = EB
	goto bM
eV:
	EG = m.G24
	if gr != EG {
		goto e3
	}
	EH = m.G24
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
	EK = m.G23
	if gr == EK {
		EL = m.G23
		EM = *(*int32)(unsafe.Add(a, uint32(EL)+44))
		EN = m.T0[EM].(func(*base.Module, int32) int32)(m, aP)
		a = m.M
		eL = EN
		goto bN
	}
	EO = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[152])))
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
	E1 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[147])))
	E2 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[223])))
	E3 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[224])))
	E4 = m.Env.PyDict_SetItem(m, E1, E2, E3)
	a = m.M
	if !(dj <= E4) {
		t = dj
		u = 51
		goto d
	}
	gv = 52
	E5 = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[219])))
	aQ = Fn7014(m, E6)
	a = m.M
	if aQ == 0 {
		t = dj
		u = gv
		goto d
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	E7 = m.G25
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
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[221])))
	as = Fn7014(m, Fk)
	a = m.M
	if as == 0 {
		t = dj
		u = gv
		goto d
	}
	gx = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Fl = m.G25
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
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[219])))
	at = Fn7014(m, Fz)
	a = m.M
	if at == 0 {
		t = dj
		u = gv
		goto d
	}
	gA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	FA = m.G25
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
	FO = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[221])))
	au = Fn7014(m, FO)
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
	E8 = m.G24
	if gw != E8 {
		goto fd
	}
	E9 = m.G24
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
	Fc = m.G23
	if gw == Fc {
		Fd = m.G23
		Fe = *(*int32)(unsafe.Add(a, uint32(Fd)+44))
		Ff = m.T0[Fe].(func(*base.Module, int32) int32)(m, aQ)
		a = m.M
		eM = Ff
		goto bR
	}
	Fg = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[152])))
	Fi = m.Env.PyObject_Format(m, aQ, Fh)
	a = m.M
	eM = Fi
	goto bR
e7:
	Fm = m.G24
	if gx != Fm {
		goto fe
	}
	Fn = m.G24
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
	Fq = m.G23
	if gx == Fq {
		Fr = m.G23
		Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+44))
		Ft = m.T0[Fs].(func(*base.Module, int32) int32)(m, as)
		a = m.M
		dk = Ft
		goto bS
	}
	Fu = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[152])))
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
	FB = m.G24
	if gA != FB {
		goto ff
	}
	FC = m.G24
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
	FF = m.G23
	if gA == FF {
		FG = m.G23
		FH = *(*int32)(unsafe.Add(a, uint32(FG)+44))
		FI = m.T0[FH].(func(*base.Module, int32) int32)(m, at)
		a = m.M
		eN = FI
		goto bU
	}
	FJ = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[152])))
	FL = m.Env.PyObject_Format(m, at, FK)
	a = m.M
	eN = FL
	goto bU
fc:
	gC = *(*int32)(unsafe.Add(a, uint32(au)+4))
	FP = m.G25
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
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[219])))
	av = Fn7014(m, F3)
	a = m.M
	if av == gE {
		ft = gE
		fu = nx
		fv = ab
		fw = W
		goto z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(av)+4))
	F4 = m.G25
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
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[221])))
	aw = Fn7014(m, Gi)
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
	Gj = m.G25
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
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[223])))
	ax = Fn7014(m, Gx)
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
	FQ = m.G24
	if gC != FQ {
		goto fn
	}
	FR = m.G24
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
	FU = m.G23
	if gC == FU {
		FV = m.G23
		FW = *(*int32)(unsafe.Add(a, uint32(FV)+44))
		FX = m.T0[FW].(func(*base.Module, int32) int32)(m, au)
		a = m.M
		eP = FX
		goto bY
	}
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[152])))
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
	F5 = m.G24
	if gF != F5 {
		goto fo
	}
	F6 = m.G24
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
	F9 = m.G23
	if gF == F9 {
		Ga = m.G23
		Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+44))
		Gc = m.T0[Gb].(func(*base.Module, int32) int32)(m, av)
		a = m.M
		eR = Gc
		goto b0
	}
	Gd = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[152])))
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
	Gk = m.G24
	if gH != Gk {
		goto fq
	}
	Gl = m.G24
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
	Go = m.G23
	if gH == Go {
		Gp = m.G23
		Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+44))
		Gr = m.T0[Gq].(func(*base.Module, int32) int32)(m, aw)
		a = m.M
		eT = Gr
		goto b2
	}
	Gs = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[152])))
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
	Gy = m.G25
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
	GL = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = GL
	GM = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[226])))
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
	cW = Fn7019(m, b+128, 9, nI, nQ)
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
	Gz = m.G24
	if gJ != Gz {
		goto fv
	}
	GA = m.G24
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
	GD = m.G23
	if gJ == GD {
		GE = m.G23
		GF = *(*int32)(unsafe.Add(a, uint32(GE)+44))
		GG = m.T0[GF].(func(*base.Module, int32) int32)(m, ax)
		a = m.M
		eV = GG
		goto b4
	}
	GH = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[152])))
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
	GU = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[147])))
	GV = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[227])))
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
	GX = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[147])))
	GY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[228])))
	GZ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[229])))
	G2 = m.Env.PyDict_SetItem(m, GX, GY, GZ)
	a = m.M
	if !(n9 <= G2) {
		t = n9
		u = 53
		goto d
	}
	gO = 0
	gP = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[147])))
	Ha = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[230])))
	Hb = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[231])))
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
	Hf = m.G25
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
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[221])))
	az = Fn7014(m, Ht)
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
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[228])))
	ay = Fn7014(m, He)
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
	Hg = m.G24
	if gR != Hg {
		goto fC
	}
	Hh = m.G24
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
	Hk = m.G23
	if gR == Hk {
		Hl = m.G23
		Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+44))
		Hn = m.T0[Hm].(func(*base.Module, int32) int32)(m, ay)
		a = m.M
		eX = Hn
		goto ce
	}
	Ho = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[152])))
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
	Hu = m.G25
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
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[230])))
	aA = Fn7014(m, HI)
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
	Hv = m.G24
	if gT != Hv {
		goto fH
	}
	Hw = m.G24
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
	Hz = m.G23
	if gT == Hz {
		HA = m.G23
		HB = *(*int32)(unsafe.Add(a, uint32(HA)+44))
		HC = m.T0[HB].(func(*base.Module, int32) int32)(m, az)
		a = m.M
		eZ = HC
		goto ci
	}
	HD = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[152])))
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
	HJ = m.G25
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
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[221])))
	aB = Fn7014(m, HX)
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
	HK = m.G24
	if gV != HK {
		goto fM
	}
	HL = m.G24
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
	HO = m.G23
	if gV == HO {
		HP = m.G23
		HQ = *(*int32)(unsafe.Add(a, uint32(HP)+44))
		HR = m.T0[HQ].(func(*base.Module, int32) int32)(m, aA)
		a = m.M
		e1 = HR
		goto ck
	}
	HS = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[152])))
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
	HY = m.G25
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
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[230])))
	aC = Fn7014(m, Ic)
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
	HZ = m.G24
	if gX != HZ {
		goto fR
	}
	H0 = m.G24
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
	H3 = m.G23
	if gX == H3 {
		H4 = m.G23
		H5 = *(*int32)(unsafe.Add(a, uint32(H4)+44))
		H6 = m.T0[H5].(func(*base.Module, int32) int32)(m, aB)
		a = m.M
		e4 = H6
		goto cm
	}
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[152])))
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
	Id = m.G25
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
	Iq = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Iq
	Ir = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[232])))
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
	cY = Fn7019(m, b+80, cX, os, oy)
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
	Ie = m.G24
	if gZ != Ie {
		goto fW
	}
	If = m.G24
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
	Ii = m.G23
	if gZ == Ii {
		Ij = m.G23
		Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+44))
		Il = m.T0[Ik].(func(*base.Module, int32) int32)(m, aC)
		a = m.M
		e6 = Il
		goto co
	}
	Im = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[152])))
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
	Ix = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[147])))
	Iy = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[233])))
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
	IB = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[228])))
	aD = Fn7014(m, IB)
	a = m.M
	if aD == 0 {
		t = 0
		u = 56
		goto d
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	IC = m.G25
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
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[221])))
	aE = Fn7014(m, IQ)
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
	ID = m.G24
	if g1 != ID {
		goto f0
	}
	IE = m.G24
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
	IH = m.G23
	if g1 == IH {
		II = m.G23
		IJ = *(*int32)(unsafe.Add(a, uint32(II)+44))
		IK = m.T0[IJ].(func(*base.Module, int32) int32)(m, aD)
		a = m.M
		e8 = IK
		goto cw
	}
	IL = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[152])))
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
	IR = m.G25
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
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[230])))
	aF = Fn7014(m, I5)
	a = m.M
	if aF == g5 {
		ft = g5
		fu = oU
		fv = Y
		fw = Q
		goto z
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	I6 = m.G25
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
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[221])))
	aG = Fn7014(m, Jk)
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
	Jl = m.G25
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
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[230])))
	aH = Fn7014(m, Jz)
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
	IS = m.G24
	if g3 != IS {
		goto f9
	}
	IT = m.G24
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
	IW = m.G23
	if g3 == IW {
		IX = m.G23
		IY = *(*int32)(unsafe.Add(a, uint32(IX)+44))
		IZ = m.T0[IY].(func(*base.Module, int32) int32)(m, aE)
		a = m.M
		fa = IZ
		goto cy
	}
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[152])))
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
	I7 = m.G24
	if g6 != I7 {
		goto ga
	}
	I8 = m.G24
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
	Jb = m.G23
	if g6 == Jb {
		Jc = m.G23
		Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+44))
		Je = m.T0[Jd].(func(*base.Module, int32) int32)(m, aF)
		a = m.M
		fc = Je
		goto cA
	}
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[152])))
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
	Jm = m.G24
	if g8 != Jm {
		goto gc
	}
	Jn = m.G24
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
	Jq = m.G23
	if g8 == Jq {
		Jr = m.G23
		Js = *(*int32)(unsafe.Add(a, uint32(Jr)+44))
		Jt = m.T0[Js].(func(*base.Module, int32) int32)(m, aG)
		a = m.M
		fe = Jt
		goto cC
	}
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[152])))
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
	JA = m.G25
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
	JO = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[221])))
	aI = Fn7014(m, JO)
	a = m.M
	if aI == 0 {
		goto W
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	JP = m.G25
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
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[223])))
	aU = Fn7014(m, J3)
	a = m.M
	if aU == 0 {
		goto W
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	J4 = m.G25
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
	Kg = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Kg
	Kh = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[226])))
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
	cZ = Fn7019(m, b+128, 9, pb, pj)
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
	Kp = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[147])))
	Kq = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[234])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[158]))) = dt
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
	Kt = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[158])))
	hk = Kt
cO:
	pG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pG
	Ku = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[235])))
	du = Fn7020(m, hk, Kv, 2)
	a = m.M
	if du == pG {
		goto p
	}
	pH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pH
	Kw = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	Ky = m.G24
	pI = b + 68
	Kz = Fn7021(m, Ky, pI, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Kz
	Fn6994(m, pH)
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
	KC = *(*int32)(unsafe.Add(a, uint32(KB+538592+hm+4)))
	dv = m.Env.PyUnicode_FromOrdinal(m, KC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dv
	if dv == 0 {
		goto p
	}
	pP = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[158]))) = dv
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
	KE = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[158])))
	ho = KE
cR:
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pS
	KF = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[235])))
	dw = Fn7020(m, ho, KG, 2)
	a = m.M
	if dw == pS {
		goto p
	}
	pT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pT
	KH = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = KI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
	KJ = m.G24
	KK = Fn7021(m, KJ, pI, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = KK
	Fn6994(m, pT)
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
	hq = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[158])))
	KM = m.G5
	*(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[158]))) = KM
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
	KN = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[147])))
	KO = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[237])))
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
	JB = m.G24
	if ha != JB {
		goto gp
	}
	JC = m.G24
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
	JF = m.G23
	if ha == JF {
		JG = m.G23
		JH = *(*int32)(unsafe.Add(a, uint32(JG)+44))
		JI = m.T0[JH].(func(*base.Module, int32) int32)(m, aH)
		a = m.M
		fg = JI
		goto cW
	}
	JJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[152])))
	JL = m.Env.PyObject_Format(m, aH, JK)
	a = m.M
	fg = JL
	goto cW
gg:
	JQ = m.G24
	if hc != JQ {
		goto gq
	}
	JR = m.G24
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
	JU = m.G23
	if hc == JU {
		JV = m.G23
		JW = *(*int32)(unsafe.Add(a, uint32(JV)+44))
		JX = m.T0[JW].(func(*base.Module, int32) int32)(m, aI)
		a = m.M
		ds = JX
		goto cX
	}
	JY = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[152])))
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
	J5 = m.G24
	if hf != J5 {
		goto gs
	}
	J6 = m.G24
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
	J9 = m.G23
	if hf == J9 {
		Ka = m.G23
		Kb = *(*int32)(unsafe.Add(a, uint32(Ka)+44))
		Kc = m.T0[Kb].(func(*base.Module, int32) int32)(m, aU)
		a = m.M
		fi = Kc
		goto cY
	}
	Kd = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[152])))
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
	KS = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[161])))
	bQ = Fn7014(m, KS)
	a = m.M
	if bQ == 0 {
		goto cg
	}
	KT = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[238])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[158])))
	KQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[158]))) = KQ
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
	KY = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[235])))
	KZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c0 = Fn7022(m, KY, KZ)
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
	K0 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[147])))
	K1 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[239])))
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
	K4 = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[178])))
	c1 = Fn7014(m, K4)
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
	d = Fn7023(m, cm)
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
	e = Fn7024(m, d)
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
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[240])))
	K5 = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[197])))
	p = Fn7016(m, e, d, qt, qt, K5, hw)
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
	K7 = m.Env.PyDict_SetItemString(m, p, K6+79956, hx)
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
	La = m.G10
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[241])))
	qz = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[200])))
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
	Ld = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[242])))
	Le = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[190])))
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
	Lh = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[211])))
	Li = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[243])))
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
	Lk = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[244])))
	Ll = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[197])))
	Lm = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[147])))
	Ln = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[245])))
	bi = Fn7017(m, dy+745424, qF, Lk, Ll, Lm, Ln)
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
	Lq = m.G10
	Lr = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[209])))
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
	Lu = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[246])))
	Lv = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[247])))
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
	Lx = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[211])))
	Ly = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[243])))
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
	LA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[248])))
	LB = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[197])))
	LC = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[147])))
	LD = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[249])))
	hD = Fn7017(m, dz+745440, 2, LA, LB, LC, LD)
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
	cn = Fn7025(m, LG)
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
	LI = m.G10
	LJ = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[250])))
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
	LM = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[211])))
	LN = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[190])))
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
	LP = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[251])))
	LQ = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[197])))
	LR = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[147])))
	LS = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[252])))
	hG = Fn7017(m, dB+745456, hF, LP, LQ, LR, LS)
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
	LW = m.G10
	LX = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[253])))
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
	L3 = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[254])))
	L4 = m.G11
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
	Ma = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[254])))
	Mb = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[255])))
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
	Md = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[211])))
	Me = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[256])))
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
	Mg = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[257])))
	Mh = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[197])))
	Mi = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[147])))
	Mj = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[258])))
	a6 = Fn7017(m, dD+745472, hK, Mg, Mh, Mi, Mj)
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
	Mm = m.G10
	Mn = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[259])))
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
	Mq = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[211])))
	Mr = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[256])))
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
	Mt = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[260])))
	Mu = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[197])))
	Mv = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[147])))
	Mw = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[261])))
	bl = Fn7017(m, dE+745488, hN, Mt, Mu, Mv, Mw)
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
	Mz = m.G10
	MA = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(MA)+uint32(_consts[262])))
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
	MD = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[211])))
	ME = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[256])))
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
	MG = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[263])))
	MH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[197])))
	MI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[147])))
	MJ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[264])))
	bn = Fn7017(m, dG+745504, hP, MG, MH, MI, MJ)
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
	MM = m.G10
	MN = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[265])))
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
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[205])))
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
	MU = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[205])))
	MV = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[266])))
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
	MX = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[211])))
	MY = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[189])))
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
	M0 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[267])))
	M1 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[197])))
	M2 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[147])))
	M3 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[268])))
	hR = Fn7017(m, dJ+745520, rF, M0, M1, M2, M3)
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
	M7 = m.G10
	M8 = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[269])))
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
	Nb = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[211])))
	Nc = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[256])))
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
	Ne = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[270])))
	Nf = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[197])))
	Ng = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[147])))
	Nh = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[271])))
	bo = Fn7017(m, dK+745536, rX, Ne, Nf, Ng, Nh)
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
	Nk = m.G10
	Nl = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[272])))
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
	Np = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[205])))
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
	Ns = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[205])))
	Nt = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[266])))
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
	Nw = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[211])))
	Nx = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[195])))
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
	Nz = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[273])))
	NA = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[197])))
	NB = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[147])))
	NC = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[274])))
	a7 = Fn7017(m, dL+745552, hY, Nz, NA, NB, NC)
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
	NF = m.G10
	NG = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[275])))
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
	NJ = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[211])))
	NK = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[202])))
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
	NM = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[276])))
	NN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[197])))
	NO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[147])))
	NP = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[277])))
	h2 = Fn7017(m, dM+745568, h1, NM, NN, NO, NP)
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
	NT = m.G10
	NU = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(NU)+uint32(_consts[278])))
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
	NX = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[211])))
	NY = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[279])))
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
	N0 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[280])))
	N1 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[197])))
	N2 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[147])))
	N3 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[281])))
	bR = Fn7017(m, dO+745584, 2, N0, N1, N2, N3)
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
	sA = Fn7025(m, bR)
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
	N6 = m.G10
	N7 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[282])))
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
	Oa = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[211])))
	Ob = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[256])))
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
	Od = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[283])))
	Oe = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[197])))
	Of = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[147])))
	Og = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[284])))
	bq = Fn7017(m, dP+745600, sM, Od, Oe, Of, Og)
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
	Oj = m.G10
	Ok = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[285])))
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
	On = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[211])))
	Oo = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[286])))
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
	Oq = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[287])))
	Or = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[197])))
	Os = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[147])))
	Ot = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[288])))
	ig = Fn7017(m, dQ+745616, ie, Oq, Or, Os, Ot)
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
	Ox = m.G10
	Oy = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[289])))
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
	OB = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[290])))
	OC = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[167])))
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
	OF = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[211])))
	OG = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[255])))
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
	OI = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[291])))
	OJ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[197])))
	OK = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[147])))
	OL = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[292])))
	bs = Fn7017(m, dS+745632, s9, OI, OJ, OK, OL)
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
	OO = m.G10
	OP = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[293])))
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
	OS = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[211])))
	OT = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[294])))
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
	OV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[295])))
	OW = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[197])))
	OX = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[147])))
	OY = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[296])))
	im = Fn7017(m, dT+745648, il, OV, OW, OX, OY)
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
	O2 = m.G10
	O3 = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[297])))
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
	O7 = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[240])))
	ip = Fn7018(m, e, O7, d, aL)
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
	O9 = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[147])))
	Pa = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[240])))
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
	Pd = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[242])))
	Pe = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[298])))
	Pf = m.Env.PyDict_SetItem(m, bu, Pd, Pe)
	a = m.M
	if Pf < 0 {
		goto as
	}
	tD = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[211])))
	Ph = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[196])))
	Pi = m.Env.PyDict_SetItem(m, bu, Pg, Ph)
	a = m.M
	if Pi < 0 {
		goto as
	}
	dV = m.G1
	tE = 0
	Pj = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[299])))
	Pk = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[197])))
	Pl = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[147])))
	Pm = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[300])))
	bS = Fn7017(m, dV+745664, tE, Pj, Pk, Pl, Pm)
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
	Po = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[147])))
	Pp = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[299])))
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
	Pr = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[242])))
	Ps = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[256])))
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
	Pu = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[211])))
	Pv = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[196])))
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
	Px = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[301])))
	Py = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[197])))
	Pz = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[147])))
	PA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[302])))
	bT = Fn7017(m, dX+745680, is, Px, Py, Pz, PA)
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
	PC = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[147])))
	PD = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[301])))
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
	PF = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[201])))
	PG = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[303])))
	PH = m.Env.PyDict_SetItem(m, aX, PF, PG)
	a = m.M
	if PH < 0 {
		goto s
	}
	tT = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[203])))
	PJ = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[303])))
	PK = m.Env.PyDict_SetItem(m, aX, PI, PJ)
	a = m.M
	if PK < 0 {
		goto s
	}
	tU = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[204])))
	PM = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[303])))
	PN = m.Env.PyDict_SetItem(m, aX, PL, PM)
	a = m.M
	if PN < 0 {
		goto s
	}
	tV = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[205])))
	PP = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[206])))
	PQ = m.Env.PyDict_SetItem(m, aX, PO, PP)
	a = m.M
	if PQ < 0 {
		goto s
	}
	tW = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[211])))
	PS = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[196])))
	PT = m.Env.PyDict_SetItem(m, aX, PR, PS)
	a = m.M
	if PT < 0 {
		goto s
	}
	dZ = m.G1
	tX = 0
	PU = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[304])))
	PV = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[197])))
	PW = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[147])))
	PX = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[305])))
	bU = Fn7017(m, dZ+745696, tX, PU, PV, PW, PX)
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
	PZ = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[147])))
	P0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[304])))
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
	P2 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[242])))
	P3 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[303])))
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
	P5 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[306])))
	P6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[294])))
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
	P8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[211])))
	P9 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[202])))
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
	Qb = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[307])))
	Qc = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[197])))
	Qd = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[147])))
	Qe = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[308])))
	bv = Fn7017(m, d1+745712, it, Qb, Qc, Qd, Qe)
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
	iu = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[309])))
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
	Qh = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[147])))
	Qi = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[307])))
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
	Qk = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[242])))
	Ql = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[310])))
	Qm = m.Env.PyDict_SetItem(m, bw, Qk, Ql)
	a = m.M
	if Qm < 0 {
		goto ax
	}
	uf = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[211])))
	Qo = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[206])))
	Qp = m.Env.PyDict_SetItem(m, bw, Qn, Qo)
	a = m.M
	if Qp < 0 {
		goto ax
	}
	d3 = m.G1
	ug = 0
	Qq = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[311])))
	Qr = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[197])))
	Qs = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[147])))
	Qt = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[312])))
	bV = Fn7017(m, d3+745728, ug, Qq, Qr, Qs, Qt)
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
	Qv = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[147])))
	Qw = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[311])))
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
	Qy = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[313])))
	Qz = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[256])))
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
	QB = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[314])))
	QC = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[256])))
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
	QE = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[315])))
	QF = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[256])))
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
	QH = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[316])))
	QI = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[256])))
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
	QK = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[205])))
	QL = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[206])))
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
	QN = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[211])))
	QO = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[196])))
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
	QQ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[317])))
	QR = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[197])))
	QS = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[147])))
	QT = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[318])))
	bx = Fn7017(m, d5+745744, iv, QQ, QR, QS, QT)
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
	iw = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[319])))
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
	QW = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[147])))
	QX = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[317])))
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
	QZ = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[320])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[202])))
	Q1 = m.Env.PyDict_SetItem(m, by, QZ, Q0)
	a = m.M
	if Q1 < 0 {
		goto aA
	}
	uE = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[211])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[294])))
	Q4 = m.Env.PyDict_SetItem(m, by, Q2, Q3)
	a = m.M
	if Q4 < 0 {
		goto aA
	}
	d7 = m.G1
	uF = 0
	Q5 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[321])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[197])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[147])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[322])))
	bW = Fn7017(m, d7+745760, uF, Q5, Q6, Q7, Q8)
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
	Ra = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[147])))
	Rb = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[321])))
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
	Rd = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[323])))
	Re = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[324])))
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
	Rg = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[325])))
	Rh = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[326])))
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
	Rj = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[327])))
	Rk = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[328])))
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
	Rm = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[329])))
	Rn = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[330])))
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
	Rp = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[331])))
	Rq = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[332])))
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
	Rs = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[333])))
	Rt = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[334])))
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
	Rv = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[335])))
	Rw = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[336])))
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
	Ry = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[337])))
	Rz = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[338])))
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
	RB = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[339])))
	RC = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[340])))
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
	RE = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[341])))
	RF = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[342])))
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
	RH = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[343])))
	RI = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[344])))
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
	RK = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[345])))
	RL = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[346])))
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
	RN = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[347])))
	RO = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[348])))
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
	RQ = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[349])))
	RR = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[350])))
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
	RT = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[351])))
	RU = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[352])))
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
	RW = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[353])))
	RX = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[354])))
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
	RZ = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[355])))
	R0 = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[356])))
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
	R2 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[357])))
	R3 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[358])))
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
	R5 = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[359])))
	R6 = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[360])))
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
	R8 = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[361])))
	R9 = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[362])))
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
	Sb = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[363])))
	Sc = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[328])))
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
	Se = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[364])))
	Sf = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[365])))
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
	Sh = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[366])))
	Si = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[367])))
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
	Sk = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[368])))
	Sl = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[369])))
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
	Sn = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[370])))
	So = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[371])))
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
	Sq = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[372])))
	Sr = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[373])))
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
	St = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[374])))
	Su = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[371])))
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
	Sw = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[375])))
	Sx = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[376])))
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
	Sz = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[377])))
	SA = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[378])))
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
	SC = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[379])))
	SD = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[380])))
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
	SF = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[381])))
	SG = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[382])))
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
	SI = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[383])))
	SJ = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[384])))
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
	SL = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[385])))
	SM = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[386])))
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
	SO = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[387])))
	SP = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[388])))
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
	SR = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[389])))
	SS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[390])))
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
	SU = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[391])))
	SV = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[392])))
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
	SX = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[393])))
	SY = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[394])))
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
	S0 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[395])))
	S1 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[394])))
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
	S3 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[396])))
	S4 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[397])))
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
	S6 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[398])))
	S7 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[399])))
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
	S9 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[400])))
	Ta = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[401])))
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
	Tc = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[402])))
	Td = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[403])))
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
	Tf = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[404])))
	Tg = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[405])))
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
	Ti = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[406])))
	Tj = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[405])))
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
	Tl = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[407])))
	Tm = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[408])))
	Tn = m.Env.PyDict_SetItem(m, c, Tl, Tm)
	a = m.M
	if Tn < wa {
		v = wa
		goto e
	}
	wc = 0
	wd = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[409])))
	Tp = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[410])))
	Tq = m.Env.PyDict_SetItem(m, c, To, Tp)
	a = m.M
	if Tq < wc {
		v = wc
		goto e
	}
	we = 0
	wf = m.G1
	Tr = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[411])))
	Ts = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[412])))
	Tt = m.Env.PyDict_SetItem(m, c, Tr, Ts)
	a = m.M
	if Tt < we {
		v = we
		goto e
	}
	wg = 0
	wh = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[413])))
	Tv = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[414])))
	Tw = m.Env.PyDict_SetItem(m, c, Tu, Tv)
	a = m.M
	if Tw < wg {
		v = wg
		goto e
	}
	wi = 0
	wj = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[415])))
	Ty = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[416])))
	Tz = m.Env.PyDict_SetItem(m, c, Tx, Ty)
	a = m.M
	if Tz < wi {
		v = wi
		goto e
	}
	wk = 0
	wl = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[417])))
	TB = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[418])))
	TC = m.Env.PyDict_SetItem(m, c, TA, TB)
	a = m.M
	if TC < wk {
		v = wk
		goto e
	}
	wm = 0
	wn = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[419])))
	TE = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[420])))
	TF = m.Env.PyDict_SetItem(m, c, TD, TE)
	a = m.M
	if TF < wm {
		v = wm
		goto e
	}
	wo = 0
	wp = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[421])))
	TH = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[422])))
	TI = m.Env.PyDict_SetItem(m, c, TG, TH)
	a = m.M
	if TI < wo {
		v = wo
		goto e
	}
	wq = 0
	wr = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[423])))
	TK = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[424])))
	TL = m.Env.PyDict_SetItem(m, c, TJ, TK)
	a = m.M
	if TL < wq {
		v = wq
		goto e
	}
	ws = 0
	wt = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[425])))
	TN = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[426])))
	TO = m.Env.PyDict_SetItem(m, c, TM, TN)
	a = m.M
	if TO < ws {
		v = ws
		goto e
	}
	wu = 0
	wv = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[427])))
	TQ = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[428])))
	TR = m.Env.PyDict_SetItem(m, c, TP, TQ)
	a = m.M
	if TR < wu {
		v = wu
		goto e
	}
	ww = 0
	wx = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[429])))
	TT = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[430])))
	TU = m.Env.PyDict_SetItem(m, c, TS, TT)
	a = m.M
	if TU < ww {
		v = ww
		goto e
	}
	wy = 0
	wz = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[431])))
	TW = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[426])))
	TX = m.Env.PyDict_SetItem(m, c, TV, TW)
	a = m.M
	if TX < wy {
		v = wy
		goto e
	}
	wA = 0
	wB = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[432])))
	TZ = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[433])))
	T1 = m.Env.PyDict_SetItem(m, c, TY, TZ)
	a = m.M
	if T1 < wA {
		v = wA
		goto e
	}
	wC = 0
	wD = m.G1
	T2 = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[434])))
	T3 = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[435])))
	T4 = m.Env.PyDict_SetItem(m, c, T2, T3)
	a = m.M
	if T4 < wC {
		v = wC
		goto e
	}
	wE = 0
	wF = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[436])))
	T6 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[437])))
	T7 = m.Env.PyDict_SetItem(m, c, T5, T6)
	a = m.M
	if T7 < wE {
		v = wE
		goto e
	}
	wG = 0
	wH = m.G1
	T8 = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[438])))
	T9 = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[439])))
	Ua = m.Env.PyDict_SetItem(m, c, T8, T9)
	a = m.M
	if Ua < wG {
		v = wG
		goto e
	}
	wI = 0
	wJ = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[440])))
	Uc = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[441])))
	Ud = m.Env.PyDict_SetItem(m, c, Ub, Uc)
	a = m.M
	if Ud < wI {
		v = wI
		goto e
	}
	wK = 0
	wL = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[442])))
	Uf = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[443])))
	Ug = m.Env.PyDict_SetItem(m, c, Ue, Uf)
	a = m.M
	if Ug < wK {
		v = wK
		goto e
	}
	wM = 0
	wN = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[444])))
	Ui = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[445])))
	Uj = m.Env.PyDict_SetItem(m, c, Uh, Ui)
	a = m.M
	if Uj < wM {
		v = wM
		goto e
	}
	wO = 0
	wP = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[446])))
	Ul = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[447])))
	Um = m.Env.PyDict_SetItem(m, c, Uk, Ul)
	a = m.M
	if Um < wO {
		v = wO
		goto e
	}
	wQ = 0
	wR = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[448])))
	Uo = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[449])))
	Up = m.Env.PyDict_SetItem(m, c, Un, Uo)
	a = m.M
	if Up < wQ {
		v = wQ
		goto e
	}
	wS = 0
	wT = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[450])))
	Ur = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[451])))
	Us = m.Env.PyDict_SetItem(m, c, Uq, Ur)
	a = m.M
	if Us < wS {
		v = wS
		goto e
	}
	wU = 0
	wV = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[452])))
	Uu = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[453])))
	Uv = m.Env.PyDict_SetItem(m, c, Ut, Uu)
	a = m.M
	if Uv < wU {
		v = wU
		goto e
	}
	wW = 0
	wX = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[454])))
	Ux = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[455])))
	Uy = m.Env.PyDict_SetItem(m, c, Uw, Ux)
	a = m.M
	if Uy < wW {
		v = wW
		goto e
	}
	wY = 0
	wZ = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[456])))
	UA = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[457])))
	UB = m.Env.PyDict_SetItem(m, c, Uz, UA)
	a = m.M
	if UB < wY {
		v = wY
		goto e
	}
	w0 = 0
	w1 = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[458])))
	UD = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[459])))
	UE = m.Env.PyDict_SetItem(m, c, UC, UD)
	a = m.M
	if UE < w0 {
		v = w0
		goto e
	}
	w2 = 0
	w3 = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[460])))
	UG = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[461])))
	UH = m.Env.PyDict_SetItem(m, c, UF, UG)
	a = m.M
	if UH < w2 {
		v = w2
		goto e
	}
	w4 = 0
	w5 = m.G1
	UI = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[462])))
	UJ = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[463])))
	UK = m.Env.PyDict_SetItem(m, c, UI, UJ)
	a = m.M
	if UK < w4 {
		v = w4
		goto e
	}
	w6 = 0
	w7 = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[464])))
	UM = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[461])))
	UN = m.Env.PyDict_SetItem(m, c, UL, UM)
	a = m.M
	if UN < w6 {
		v = w6
		goto e
	}
	w8 = 0
	w9 = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[465])))
	UP = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[466])))
	UQ = m.Env.PyDict_SetItem(m, c, UO, UP)
	a = m.M
	if UQ < w8 {
		v = w8
		goto e
	}
	xa = 0
	xb = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[467])))
	US = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[468])))
	UT = m.Env.PyDict_SetItem(m, c, UR, US)
	a = m.M
	if UT < xa {
		v = xa
		goto e
	}
	xc = m.G1
	UU = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[469])))
	UV = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[470])))
	UW = m.Env.PyDict_SetItem(m, c, UU, UV)
	a = m.M
	if UW < 0 {
		goto a
	}
	xd = m.G1
	UX = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[471])))
	UY = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[472])))
	UZ = m.Env.PyDict_SetItem(m, c, UX, UY)
	a = m.M
	if UZ < 0 {
		goto a
	}
	xe = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[473])))
	U1 = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[474])))
	U2 = m.Env.PyDict_SetItem(m, c, U0, U1)
	a = m.M
	if U2 < 0 {
		goto a
	}
	xf = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[475])))
	U4 = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[474])))
	U5 = m.Env.PyDict_SetItem(m, c, U3, U4)
	a = m.M
	if U5 < 0 {
		goto a
	}
	xg = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[476])))
	U7 = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[477])))
	U8 = m.Env.PyDict_SetItem(m, c, U6, U7)
	a = m.M
	if U8 < 0 {
		goto a
	}
	xh = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[478])))
	Va = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[479])))
	Vb = m.Env.PyDict_SetItem(m, c, U9, Va)
	a = m.M
	if Vb < 0 {
		goto a
	}
	xi = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[480])))
	Vd = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[481])))
	Ve = m.Env.PyDict_SetItem(m, c, Vc, Vd)
	a = m.M
	if Ve < 0 {
		goto a
	}
	xj = m.G1
	Vf = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[482])))
	Vg = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[483])))
	Vh = m.Env.PyDict_SetItem(m, c, Vf, Vg)
	a = m.M
	if Vh < 0 {
		goto a
	}
	xk = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[484])))
	Vj = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[485])))
	Vk = m.Env.PyDict_SetItem(m, c, Vi, Vj)
	a = m.M
	if Vk < 0 {
		goto a
	}
	xl = m.G1
	Vl = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[486])))
	Vm = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[416])))
	Vn = m.Env.PyDict_SetItem(m, c, Vl, Vm)
	a = m.M
	if Vn < 0 {
		goto a
	}
	xm = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[487])))
	Vp = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[488])))
	Vq = m.Env.PyDict_SetItem(m, c, Vo, Vp)
	a = m.M
	if Vq < 0 {
		goto a
	}
	xn = m.G1
	Vr = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[489])))
	Vs = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[490])))
	Vt = m.Env.PyDict_SetItem(m, c, Vr, Vs)
	a = m.M
	if Vt < 0 {
		goto a
	}
	xo = m.G1
	Vu = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[491])))
	Vv = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[492])))
	Vw = m.Env.PyDict_SetItem(m, c, Vu, Vv)
	a = m.M
	if Vw < 0 {
		goto a
	}
	xp = m.G1
	Vx = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[493])))
	Vy = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[494])))
	Vz = m.Env.PyDict_SetItem(m, c, Vx, Vy)
	a = m.M
	if Vz < 0 {
		goto a
	}
	xq = m.G1
	VA = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[495])))
	VB = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[496])))
	VC = m.Env.PyDict_SetItem(m, c, VA, VB)
	a = m.M
	if VC < 0 {
		goto a
	}
	xr = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[497])))
	VE = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[498])))
	VF = m.Env.PyDict_SetItem(m, c, VD, VE)
	a = m.M
	if VF < 0 {
		goto a
	}
	xs = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[499])))
	VH = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[500])))
	VI = m.Env.PyDict_SetItem(m, c, VG, VH)
	a = m.M
	if VI < 0 {
		goto a
	}
	xt = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[501])))
	VK = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[502])))
	VL = m.Env.PyDict_SetItem(m, c, VJ, VK)
	a = m.M
	if VL < 0 {
		goto a
	}
	xu = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[503])))
	VN = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[504])))
	VO = m.Env.PyDict_SetItem(m, c, VM, VN)
	a = m.M
	if VO < 0 {
		goto a
	}
	xv = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[505])))
	VQ = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[506])))
	VR = m.Env.PyDict_SetItem(m, c, VP, VQ)
	a = m.M
	if VR < 0 {
		goto a
	}
	xw = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[507])))
	VT = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[508])))
	VU = m.Env.PyDict_SetItem(m, c, VS, VT)
	a = m.M
	if VU < 0 {
		goto a
	}
	xx = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[509])))
	VW = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[510])))
	VX = m.Env.PyDict_SetItem(m, c, VV, VW)
	a = m.M
	if VX < 0 {
		goto a
	}
	xy = m.G1
	VY = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[511])))
	VZ = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[512])))
	V0 = m.Env.PyDict_SetItem(m, c, VY, VZ)
	a = m.M
	if V0 < 0 {
		goto a
	}
	xz = m.G1
	V1 = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[513])))
	V2 = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[514])))
	V3 = m.Env.PyDict_SetItem(m, c, V1, V2)
	a = m.M
	if V3 < 0 {
		goto a
	}
	xA = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[515])))
	V5 = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[516])))
	V6 = m.Env.PyDict_SetItem(m, c, V4, V5)
	a = m.M
	if V6 < 0 {
		goto a
	}
	xB = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[517])))
	V8 = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[518])))
	V9 = m.Env.PyDict_SetItem(m, c, V7, V8)
	a = m.M
	if V9 < 0 {
		goto a
	}
	xC = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[519])))
	Wb = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[520])))
	Wc = m.Env.PyDict_SetItem(m, c, Wa, Wb)
	a = m.M
	if Wc < 0 {
		goto a
	}
	xD = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[521])))
	We = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[522])))
	Wf = m.Env.PyDict_SetItem(m, c, Wd, We)
	a = m.M
	if Wf < 0 {
		goto a
	}
	xE = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[523])))
	Wh = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[524])))
	Wi = m.Env.PyDict_SetItem(m, c, Wg, Wh)
	a = m.M
	if Wi < 0 {
		goto a
	}
	xF = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[525])))
	Wk = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[526])))
	Wl = m.Env.PyDict_SetItem(m, c, Wj, Wk)
	a = m.M
	if Wl < 0 {
		goto a
	}
	xG = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[527])))
	Wn = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[528])))
	Wo = m.Env.PyDict_SetItem(m, c, Wm, Wn)
	a = m.M
	if Wo < 0 {
		goto a
	}
	xH = m.G1
	Wp = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[529])))
	Wq = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[530])))
	Wr = m.Env.PyDict_SetItem(m, c, Wp, Wq)
	a = m.M
	if Wr < 0 {
		goto a
	}
	xI = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[531])))
	Wt = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[532])))
	Wu = m.Env.PyDict_SetItem(m, c, Ws, Wt)
	a = m.M
	if Wu < 0 {
		goto a
	}
	xJ = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[533])))
	Ww = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[534])))
	Wx = m.Env.PyDict_SetItem(m, c, Wv, Ww)
	a = m.M
	if Wx < 0 {
		goto a
	}
	xK = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[535])))
	Wz = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[536])))
	WA = m.Env.PyDict_SetItem(m, c, Wy, Wz)
	a = m.M
	if WA < 0 {
		goto a
	}
	xL = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[537])))
	WC = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[538])))
	WD = m.Env.PyDict_SetItem(m, c, WB, WC)
	a = m.M
	if WD < 0 {
		goto a
	}
	xM = m.G1
	WE = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[539])))
	WF = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[540])))
	WG = m.Env.PyDict_SetItem(m, c, WE, WF)
	a = m.M
	if WG < 0 {
		goto a
	}
	xN = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[541])))
	WI = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[542])))
	WJ = m.Env.PyDict_SetItem(m, c, WH, WI)
	a = m.M
	if WJ < 0 {
		goto a
	}
	xO = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[543])))
	WL = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[544])))
	WM = m.Env.PyDict_SetItem(m, c, WK, WL)
	a = m.M
	if WM < 0 {
		goto a
	}
	xP = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[545])))
	WO = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[546])))
	WP = m.Env.PyDict_SetItem(m, c, WN, WO)
	a = m.M
	if WP < 0 {
		goto a
	}
	xQ = m.G1
	WQ = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[547])))
	WR = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[548])))
	WS = m.Env.PyDict_SetItem(m, c, WQ, WR)
	a = m.M
	if WS < 0 {
		goto a
	}
	xR = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[549])))
	WU = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[550])))
	WV = m.Env.PyDict_SetItem(m, c, WT, WU)
	a = m.M
	if WV < 0 {
		goto a
	}
	xS = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[551])))
	WX = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[552])))
	WY = m.Env.PyDict_SetItem(m, c, WW, WX)
	a = m.M
	if WY < 0 {
		goto a
	}
	xT = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[553])))
	W0 = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[554])))
	W1 = m.Env.PyDict_SetItem(m, c, WZ, W0)
	a = m.M
	if W1 < 0 {
		goto a
	}
	xU = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[555])))
	W3 = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[556])))
	W4 = m.Env.PyDict_SetItem(m, c, W2, W3)
	a = m.M
	if W4 < 0 {
		goto a
	}
	xV = m.G1
	W5 = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[557])))
	W6 = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[558])))
	W7 = m.Env.PyDict_SetItem(m, c, W5, W6)
	a = m.M
	if W7 < 0 {
		goto a
	}
	xW = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[559])))
	W9 = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[560])))
	Xa = m.Env.PyDict_SetItem(m, c, W8, W9)
	a = m.M
	if Xa < 0 {
		goto a
	}
	xX = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[561])))
	Xc = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[562])))
	Xd = m.Env.PyDict_SetItem(m, c, Xb, Xc)
	a = m.M
	if Xd < 0 {
		goto a
	}
	xY = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[563])))
	Xf = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[564])))
	Xg = m.Env.PyDict_SetItem(m, c, Xe, Xf)
	a = m.M
	if Xg < 0 {
		goto a
	}
	xZ = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[565])))
	Xi = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[566])))
	Xj = m.Env.PyDict_SetItem(m, c, Xh, Xi)
	a = m.M
	if Xj < 0 {
		goto a
	}
	x0 = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[567])))
	Xl = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[568])))
	Xm = m.Env.PyDict_SetItem(m, c, Xk, Xl)
	a = m.M
	if Xm < 0 {
		goto a
	}
	x1 = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[569])))
	Xo = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[570])))
	Xp = m.Env.PyDict_SetItem(m, c, Xn, Xo)
	a = m.M
	if Xp < 0 {
		goto a
	}
	x2 = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[571])))
	Xr = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[572])))
	Xs = m.Env.PyDict_SetItem(m, c, Xq, Xr)
	a = m.M
	if Xs < 0 {
		goto a
	}
	x3 = m.G1
	Xt = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[573])))
	Xu = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[574])))
	Xv = m.Env.PyDict_SetItem(m, c, Xt, Xu)
	a = m.M
	if Xv < 0 {
		goto a
	}
	x4 = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[575])))
	Xx = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[576])))
	Xy = m.Env.PyDict_SetItem(m, c, Xw, Xx)
	a = m.M
	if Xy < 0 {
		goto a
	}
	x5 = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[577])))
	XA = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[578])))
	XB = m.Env.PyDict_SetItem(m, c, Xz, XA)
	a = m.M
	if XB < 0 {
		goto a
	}
	x6 = m.G1
	XC = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[579])))
	XD = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[578])))
	XE = m.Env.PyDict_SetItem(m, c, XC, XD)
	a = m.M
	if XE < 0 {
		goto a
	}
	x7 = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[580])))
	XG = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[581])))
	XH = m.Env.PyDict_SetItem(m, c, XF, XG)
	a = m.M
	if XH < 0 {
		goto a
	}
	x8 = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[582])))
	XJ = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[583])))
	XK = m.Env.PyDict_SetItem(m, c, XI, XJ)
	a = m.M
	if XK < 0 {
		goto a
	}
	x9 = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[584])))
	XM = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[585])))
	XN = m.Env.PyDict_SetItem(m, c, XL, XM)
	a = m.M
	if XN < 0 {
		goto a
	}
	ya = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[586])))
	XP = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[587])))
	XQ = m.Env.PyDict_SetItem(m, c, XO, XP)
	a = m.M
	if XQ < 0 {
		goto a
	}
	yb = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[588])))
	XS = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[589])))
	XT = m.Env.PyDict_SetItem(m, c, XR, XS)
	a = m.M
	if XT < 0 {
		goto a
	}
	yc = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[590])))
	XV = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[591])))
	XW = m.Env.PyDict_SetItem(m, c, XU, XV)
	a = m.M
	if XW < 0 {
		goto a
	}
	yd = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[592])))
	XY = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[593])))
	XZ = m.Env.PyDict_SetItem(m, c, XX, XY)
	a = m.M
	if XZ < 0 {
		goto a
	}
	ye = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[594])))
	X1 = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[595])))
	X2 = m.Env.PyDict_SetItem(m, c, X0, X1)
	a = m.M
	if X2 < 0 {
		goto a
	}
	yf = m.G1
	X3 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[596])))
	X4 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[597])))
	X5 = m.Env.PyDict_SetItem(m, c, X3, X4)
	a = m.M
	if X5 < 0 {
		goto a
	}
	yg = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[598])))
	X7 = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[599])))
	X8 = m.Env.PyDict_SetItem(m, c, X6, X7)
	a = m.M
	if X8 < 0 {
		goto a
	}
	yh = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[600])))
	Ya = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[601])))
	Yb = m.Env.PyDict_SetItem(m, c, X9, Ya)
	a = m.M
	if Yb < 0 {
		goto a
	}
	yi = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[602])))
	Yd = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[603])))
	Ye = m.Env.PyDict_SetItem(m, c, Yc, Yd)
	a = m.M
	if Ye < 0 {
		goto a
	}
	yj = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[604])))
	Yg = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[605])))
	Yh = m.Env.PyDict_SetItem(m, c, Yf, Yg)
	a = m.M
	if Yh < 0 {
		goto a
	}
	yk = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[606])))
	Yj = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[607])))
	Yk = m.Env.PyDict_SetItem(m, c, Yi, Yj)
	a = m.M
	if Yk < 0 {
		goto a
	}
	yl = 0
	ym = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[147])))
	Ym = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[608])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[159])))
	YN = m.G5
	*(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[159]))) = YN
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
	iE = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[160])))
	YO = m.G5
	*(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[160]))) = YO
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
	Yp = *(*int32)(unsafe.Add(a, uint32(Yo)+uint32(_consts[608])))
	cp = Fn7014(m, Yp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cp
	if cp == d9 {
		bX = d9
		goto u
	}
	Yq = m.G5
	if cp == Yq {
		yp = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = yp + 14935
		Yr = m.G4
		Ys = *(*int32)(unsafe.Add(a, uint32(Yr)))
		Yt = m.Env.PyErr_Format(m, Ys, yp+104551, b)
		a = m.M
		bX = d9
		goto u
	}
	Yu = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[609])))
	yq = Fn7026(m, cp, Yv, b+64, b+76)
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
	Yy = Fn7027(m, c5, Yx, b+124, b+116, b+120, Yw)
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
	ix = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[159])))
	Yz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[159]))) = Yz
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
	iy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[160])))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[160]))) = iz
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
	YB = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[160])))
	iA = YB
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	YC = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[159])))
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
	iB = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[159])))
	YF = m.G5
	*(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[159]))) = YF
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
	iC = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[160])))
	YG = m.G5
	*(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[160]))) = YG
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
	YH = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[147])))
	YI = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[610])))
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
	YK = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[147])))
	YL = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[611])))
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
	m.Env.PyErr_SetString(m, YZ, YX+32216)
	a = m.M
	bM = a2
	goto o
dS:
	zO = 0
	goto dT
}
