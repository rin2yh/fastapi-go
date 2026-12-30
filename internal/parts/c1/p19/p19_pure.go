//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p18"
	"unsafe"
)

func Fn251(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	c = Fn247(m, f, b+633036, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn3006(m *base.Module, l0 int32) int32 {
	a := m.M
	var nK, A, nL, bR, nM, nN, nO, bS, bT, a2, be, bU, bV, bW, bX, bY int32
	var bZ, bf, nP, nQ, nR, nS, bg, b0, bh, b1, nT, b2, bi, nU, b3, nV int32
	var b4, b5, b6, b7, b8, b9, ca, bj, T, aH, cb, cc, bk, nW, nX, an int32
	var a3, ae, nY, nZ, cd, ce, n0, cf, cg, bl, aI, n1, n2, bm, a4, bn int32
	var bo, a5, a6, bp, a7, bq, br, n3, n4, ch, ci, a8, n5, a9, cj, ck int32
	var n6, cl, cm, n7, ad, cn, n8, co, n9, cp, oa, cq, ob, cr, oc, cs int32
	var od, ct, oe, cu, cv, cw, bs, of, og, oh, cx, oi, cy, aJ, cz, cA int32
	var cB, cC, oj, ok, cD, ol, om, on, oo, bt, op, oq, or, os, bu, ot int32
	var ou, cE, ov, ow, ac, bv, ox, oy, oz, oA, oB, oC, oD, bw, ao, bx int32
	var cF, oE, oF, oG, cG, cH, by, oH, oI, cI, cJ, oJ, Z, cK, cL, ba int32
	var cM, ap, cN, oK, oL, oM, cO, cP, aq, oN, oO, oP, cQ, cR, cS, cT int32
	var bz, oQ, cU, oR, U, bA, cV, cW, ar, cX, as, cY, oS, oT, oU, cZ int32
	var c0, at, c1, oV, oW, oX, c2, c3, au, oY, oZ, o0, c4, c5, c6, c7 int32
	var c8, o1, c9, o2, af, da, o3, db, av, o4, o5, o6, dc, dd, de, df int32
	var dg, o7, dh, o8, ag, di, o9, dj, aw, pa, pb, pc, dk, dl, dm, dn int32
	var do, pd, dp, pe, ah, dq, pf, dr, ax, pg, ph, pi, ds, dt, du, dv int32
	var dw, pj, dx, pk, ai, dy, pl, dz, ay, pm, pn, po, dA, dB, dC, dD int32
	var dE, pp, bB, pq, aj, dF, pr, dG, az, ps, pt, pu, dH, dI, dJ, dK int32
	var bC, pv, pw, V, bD, dL, dM, aA, dN, aB, dO, px, py, pz, dP, dQ int32
	var aC, dR, pA, pB, pC, dS, dT, aD, pD, pE, pF, dU, dV, dW, dX, dY int32
	var pG, Y, pH, ak, dZ, pI, d0, aE, pJ, pK, pL, d1, d2, d3, d4, p int32
	var d5, C, d6, pM, pN, pO, d7, d8, pP, pQ, pR, d9, ea, pS, pT, pU int32
	var eb, ec, pV, pW, pX, ed, ee, pY, pZ, p0, ef, eg, p1, p2, p3, eh int32
	var ei, p4, p5, p6, ej, ek, p7, p8, p9, el, em, qa, qb, qc, en, eo int32
	var qd, qe, qf, ep, eq, qg, qh, qi, er, es, qj, qk, ql, et, eu, qm int32
	var qn, qo, ev, ew, qp, qq, qr, ex, ey, qs, qt, qu, ez, eA, qv, qw int32
	var qx, eB, eC, qy, qz, qA, eD, eE, qB, qC, qD, eF, eG, qE, qF, qG int32
	var eH, eI, qH, qI, qJ, eJ, eK, qK, qL, qM, eL, eM, qN, qO, qP, eN int32
	var eO, qQ, qR, qS, eP, eQ, qT, qU, qV, eR, eS, qW, qX, qY, eT, eU int32
	var qZ, q0, q1, eV, eW, q2, q3, q4, eX, eY, q5, q6, q7, eZ, e0, q8 int32
	var q9, ra, e1, e2, rb, rc, rd, e3, e4, re, rf, rg, bE, e5, rh, ri int32
	var rj, aK, rk, rl, rm, rn, w, ro, O, rp, rq, e6, rr, rs, e7, rt int32
	var ru, rv, e8, rw, rx, ry, e9, rz, rA, rB, fa, rC, rD, rE, fb, rF int32
	var rG, rH, fc, rI, rJ, rK, fd, rL, rM, rN, fe, rO, rP, rQ, ff, rR int32
	var rS, rT, fg, rU, rV, rW, fh, rX, rY, rZ, fi, r0, r1, r2, fj, r3 int32
	var r4, r5, fk, r6, r7, r8, fl, r9, sa, sb, fm, sc, sd, se, fn, sf int32
	var sg, sh, fo, si, sj, sk, fp, sl, sm, sn, fq, so, sp, aL, fr, fs int32
	var sq, sr, ss, ft, fu, n, F, fv, st, su, sv, fw, sw, sx, sy, fx int32
	var sz, sA, sB, fy, sC, sD, sE, fz, sF, sG, sH, fA, sI, sJ, sK, fB int32
	var sL, sM, sN, fC, sO, sP, sQ, fD, sR, sS, sT, fE, sU, sV, sW, fF int32
	var sX, sY, sZ, fG, s0, s1, s2, fH, s3, s4, s5, fI, s6, s7, s8, fJ int32
	var s9, ta, tb, fK, tc, td, te, fL, tf, tg, th, fM, ti, tj, tk, fN int32
	var tl, tm, tn, fO, to, tp, tq, fP, tr, ts, tt, fQ, tu, tv, tw, fR int32
	var tx, ty, tz, fS, tA, tB, tC, fT, tD, tE, tF, fU, tG, tH, tI, fV int32
	var tJ, tK, tL, fW, tM, tN, tO, fX, tP, tQ, tR, fY, tS, tT, tU, fZ int32
	var tV, tW, tX, f0, tY, tZ, t0, aM, t1, t2, t3, t4, q, t5, H, t6 int32
	var t7, f1, f2, t8, t9, f3, ua, ub, uc, f4, ud, ue, uf, f5, ug, uh int32
	var ui, f6, uj, uk, ul, f7, um, un, uo, f8, up, uq, ur, f9, us, ut int32
	var uu, ga, uv, uw, ux, gb, uy, uz, uA, gc, uB, uC, uD, gd, uE, uF int32
	var uG, ge, uH, uI, uJ, gf, uK, uL, uM, gg, uN, uO, uP, gh, uQ, uR int32
	var uS, gi, uT, uU, uV, gj, uW, uX, uY, gk, uZ, u0, u1, gl, u2, u3 int32
	var u4, gm, u5, u6, u7, gn, u8, u9, aN, gp, gq, va, vb, vc, gr, gs int32
	var j, gt, B, gu, vd, ve, vf, gv, gw, vg, vh, vi, gx, gy, vj, vk int32
	var vl, gz, gA, vm, vn, vo, gB, gC, vp, vq, vr, gD, gE, vs, vt, vu int32
	var gF, gG, vv, vw, vx, gH, gI, vy, vz, vA, gJ, gK, vB, vC, vD, gL int32
	var gM, vE, vF, vG, gN, gO, vH, vI, vJ, gP, gQ, vK, vL, vM, gR, gS int32
	var vN, vO, vP, gT, gU, vQ, vR, vS, gV, gW, vT, vU, vV, gX, gY, vW int32
	var vX, vY, gZ, g0, vZ, v0, v1, g1, g2, v2, v3, v4, g3, g4, v5, v6 int32
	var v7, g5, g6, v8, v9, wa, g7, g8, wb, wc, wd, g9, ha, we, wf, wg int32
	var hb, hc, wh, wi, wj, hd, he, wk, wl, wm, hf, hg, wn, wo, wp, hh int32
	var hi, wq, wr, ws, hj, hk, wt, wu, wv, hl, hm, ww, wx, wy, hn, ho int32
	var wz, wA, wB, hp, hq, wC, wD, wE, hr, hs, wF, wG, wH, ht, hu, wI int32
	var wJ, wK, bF, hv, wL, wM, wN, aO, wO, wP, wQ, wR, r, wS, I, wT int32
	var wU, hw, wV, wW, hx, wX, wY, wZ, hy, w0, w1, w2, hz, w3, w4, w5 int32
	var hA, w6, w7, w8, hB, w9, xa, xb, hC, xc, xd, xe, hD, xf, xg, xh int32
	var hE, xi, xj, xk, hF, xl, xm, xn, hG, xo, xp, xq, hH, xr, xs, xt int32
	var hI, xu, xv, xw, hJ, xx, xy, xz, hK, xA, xB, xC, hL, xD, xE, xF int32
	var hM, xG, xH, xI, hN, xJ, xK, xL, hO, xM, xN, xO, hP, xP, xQ, xR int32
	var hQ, xS, xT, xU, hR, xV, xW, aP, hS, hT, xX, xY, xZ, hU, hV, o int32
	var G, hW, x0, x1, x2, hX, x3, x4, x5, hY, x6, x7, x8, hZ, x9, ya int32
	var yb, h0, yc, yd, ye, h1, yf, yg, yh, h2, yi, yj, yk, h3, yl, ym int32
	var yn, h4, yo, yp, yq, h5, yr, ys, yt, h6, yu, yv, yw, h7, yx, yy int32
	var yz, h8, yA, yB, yC, h9, yD, yE, yF, ia, yG, yH, yI, ib, yJ, yK int32
	var yL, ic, yM, yN, yO, id, yP, yQ, yR, ie, yS, yT, yU, ig, yV, yW int32
	var yX, ih, yY, yZ, y0, ii, y1, y2, y3, ij, y4, y5, y6, ik, y7, y8 int32
	var y9, il, za, zb, zc, im, zd, ze, zf, in, zg, zh, zi, io, zj, zk int32
	var zl, ip, zm, zn, zo, iq, zp, zq, zr, ir, zs, zt, zu, is, zv, zw int32
	var zx, aQ, zy, zz, zA, zB, s, zC, J, zD, zE, it, iu, zF, zG, iv int32
	var zH, zI, zJ, iw, zK, zL, zM, ix, zN, zO, zP, iy, zQ, zR, zS, iz int32
	var zT, zU, zV, iA, zW, zX, zY, iB, zZ, z0, z1, iC, z2, z3, z4, iD int32
	var z5, z6, z7, iE, z8, z9, Aa, iF, Ab, Ac, Ad, iG, Ae, Af, Ag, iH int32
	var Ah, Ai, Aj, iI, Ak, Al, Am, iJ, An, Ao, Ap, iK, Aq, Ar, As, iL int32
	var At, Au, Av, iM, Aw, Ax, Ay, iN, Az, AA, AB, iO, AC, AD, AE, iP int32
	var AF, AG, aR, iQ, iR, AH, AI, AJ, iS, iT, i, iU, z, iV, AK, AL int32
	var AM, iW, iX, AN, AO, AP, iY, iZ, AQ, AR, AS, i0, i1, AT, AU, AV int32
	var i2, i3, AW, AX, AY, i4, i5, AZ, A0, A1, i6, i7, A2, A3, A4, i8 int32
	var i9, A5, A6, A7, ja, jb, A8, A9, Ba, jc, jd, Bb, Bc, Bd, je, jf int32
	var Be, Bf, Bg, jg, jh, Bh, Bi, Bj, ji, jj, Bk, Bl, Bm, jk, jl, Bn int32
	var Bo, Bp, jm, jn, Bq, Br, Bs, jo, jp, Bt, Bu, Bv, jq, jr, Bw, Bx int32
	var By, js, jt, Bz, BA, BB, ju, jv, BC, BD, BE, jw, jx, BF, BG, BH int32
	var jy, jz, BI, BJ, BK, jA, jB, BL, BM, BN, jC, jD, BO, BP, BQ, jE int32
	var jF, BR, BS, BT, jG, jH, BU, BV, BW, jI, jJ, BX, BY, BZ, jK, jL int32
	var B0, B1, B2, jM, jN, B3, B4, B5, jO, jP, B6, B7, B8, jQ, jR, B9 int32
	var Ca, Cb, jS, jT, Cc, Cd, Ce, jU, jV, Cf, Cg, Ch, jW, jX, Ci, Cj int32
	var Ck, bG, jY, Cl, Cm, Cn, aS, Co, Cp, Cq, Cr, t, Cs, K, Ct, Cu int32
	var jZ, Cv, Cw, j0, Cx, Cy, Cz, j1, CA, CB, CC, j2, CD, CE, CF, j3 int32
	var CG, CH, CI, j4, CJ, CK, CL, j5, CM, CN, CO, j6, CP, CQ, CR, j7 int32
	var CS, CT, CU, j8, CV, CW, CX, j9, CY, CZ, C0, ka, C1, C2, C3, kb int32
	var C4, C5, C6, kc, C7, C8, C9, kd, Da, Db, Dc, ke, Dd, De, Df, kf int32
	var Dg, Dh, Di, kg, Dj, Dk, Dl, kh, Dm, Dn, Do, ki, Dp, Dq, Dr, kj int32
	var Ds, Dt, Du, kk, Dv, Dw, aT, kl, km, Dx, Dy, Dz, kn, ko, k, D int32
	var kp, DA, DB, DC, kq, DD, DE, DF, kr, DG, DH, DI, ks, DJ, DK, DL int32
	var kt, DM, DN, DO, ku, DP, DQ, DR, kv, DS, DT, DU, kw, DV, DW, DX int32
	var kx, DY, DZ, D0, ky, D1, D2, D3, kz, D4, D5, D6, kA, D7, D8, D9 int32
	var kB, Ea, Eb, Ec, kC, Ed, Ee, Ef, kD, Eg, Eh, Ei, kE, Ej, Ek, El int32
	var kF, Em, En, Eo, kG, Ep, Eq, Er, kH, Es, Et, Eu, kI, Ev, Ew, Ex int32
	var kJ, Ey, Ez, EA, kK, EB, EC, ED, kL, EE, EF, EG, kM, EH, EI, EJ int32
	var kN, EK, EL, EM, kO, EN, EO, EP, kP, EQ, ER, ES, kQ, ET, EU, EV int32
	var kR, EW, EX, EY, kS, EZ, E0, E1, kT, E2, E3, E4, kU, E5, E6, E7 int32
	var kV, E8, E9, Fa, aU, Fb, Fc, Fd, Fe, u, Ff, L, Fg, Fh, kW, kX int32
	var Fi, Fj, kY, Fk, Fl, Fm, kZ, Fn, Fo, Fp, k0, Fq, Fr, Fs, k1, Ft int32
	var Fu, Fv, k2, Fw, Fx, Fy, k3, Fz, FA, FB, k4, FC, FD, FE, k5, FF int32
	var FG, FH, k6, FI, FJ, FK, k7, FL, FM, FN, k8, FO, FP, FQ, k9, FR int32
	var FS, FT, la, FU, FV, FW, lb, FX, FY, FZ, lc, F0, F1, F2, ld, F3 int32
	var F4, F5, le, F6, F7, F8, lf, F9, Ga, Gb, lg, Gc, Gd, Ge, lh, Gf int32
	var Gg, Gh, li, Gi, Gj, aV, lj, lk, Gk, Gl, Gm, ll, lm, l, ln, E int32
	var lo, Gn, Go, Gp, lp, lq, Gq, Gr, Gs, lr, ls, Gt, Gu, Gv, lt, lu int32
	var Gw, Gx, Gy, lv, lw, Gz, GA, GB, lx, ly, GC, GD, GE, lz, lA, GF int32
	var GG, GH, lB, lC, GI, GJ, GK, lD, lE, GL, GM, GN, lF, lG, GO, GP int32
	var GQ, lH, lI, GR, GS, GT, lJ, lK, GU, GV, GW, lL, lM, GX, GY, GZ int32
	var lN, lO, G4, Ha, Hb, lP, lQ, Hc, Hd, He, lR, lS, Hf, Hg, Hh, lT int32
	var lU, Hi, Hj, Hk, lV, lW, Hl, Hm, Hn, lX, lY, Ho, Hp, Hq, lZ, l1 int32
	var Hr, Hs, Ht, l2, l3, Hu, Hv, Hw, l4, l5, Hx, Hy, Hz, l6, l7, HA int32
	var HB, HC, l8, l9, HD, HE, HF, ma, mb, HG, HH, HI, mc, md, HJ, HK int32
	var HL, me, mf, HM, HN, HO, mg, mh, HP, HQ, HR, mi, mj, HS, HT, HU int32
	var mk, ml, HV, HW, HX, mm, mn, HY, HZ, H0, mo, mp, H1, H2, H3, mq int32
	var H4, H5, H6, aW, H7, H8, H9, Ia, v, Ib, N, Ic, Id, mr, Ie, If int32
	var ms, Ig, Ih, Ii, mt, Ij, Ik, Il, mu, Im, In, Io, mv, Ip, Iq, Ir int32
	var mw, Is, It, Iu, mx, Iv, Iw, Ix, my, Iy, Iz, IA, mz, IB, IC, ID int32
	var mA, IE, IF, IG, mB, IH, II, IJ, mC, IK, IL, IM, mD, IN, IO, IP int32
	var mE, IQ, IR, IS, mF, IT, IU, IV, mG, IW, IX, IY, mH, IZ, I0, I1 int32
	var mI, I2, I3, I4, mJ, I5, I6, I7, mK, I8, I9, Ja, mL, Jb, Jc, Jd int32
	var mM, Je, Jf, aX, mN, mO, Jg, Jh, Ji, mP, mQ, P, bb, Jj, Jk, Jl int32
	var Jm, Jn, Jo, Jp, Jq, Jr, Js, Jt, Ju, Q, aF, mR, Jv, Jw, Jx, mS int32
	var Jy, Jz, JA, mT, JB, JC, JD, mU, JE, JF, JG, mV, JH, JI, JJ, aY int32
	var JK, JL, JM, JN, aa, JO, JP, bH, mW, mX, mY, mZ, m0, m1, m2, m3 int32
	var JQ, JR, JS, m4, m5, R, bI, JT, JU, JV, JW, JX, JY, JZ, J0, S int32
	var m6, bc, m7, J1, J2, J3, m8, m9, J4, J5, J6, na, nb, J7, J8, J9 int32
	var nc, Ka, Kb, Kc, aZ, Kd, Ke, Kf, Kg, ab, Kh, Ki, bJ, nd, ne, nf int32
	var ng, nh, ni, nj, nk, nl, Kj, Kk, Kl, nm, nn, aG, no, np, Km, Kn int32
	var Ko, nq, nr, ns, W, X, nt, b, c, d, e, nu, nv, f, g, h int32
	var nw, nx, a0, a1, al, am, bK, ny, nz, nA, bL, bM, nB, nC, Kp, Kq int32
	var Kr, bN, bO, nD, nE, x, y, Ks, nF, Kt, Ku, bP, nG, bd, Kv, nH int32
	var nI, Kw, Kx, Ky, Kz, KA, KB, nJ, bQ int32
	var KC, KD int64
	_, _, _, _, _, _, _, _, _, _ = nT, ro, t5, wS, zC, Cs, Ff, Ib, JO, Kh
	nK = m.G0
	A = nK - 256
	m.G0 = A
	nL = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[2])))
	if bR == 0 {
		goto ak
	}
	if bR != l0 {
		goto al
	}
	bQ = 0
r:
	m.G0 = A + 256
	return bQ
ak:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bS {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bS + 1
am:
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[2]))) = l0
	a2 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[3]))) = a2
	be = 0
	if a2 != 0 {
		goto an
	}
	x = be
	y = 1
c:
	Ks = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[2])))
	if nF == 0 {
		goto ao
	}
	Kt = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[3])))
	if x^1|base.B2i32(Ku == 0) != 0 {
		bd = nF
		goto ap
	}
	bP = m.G1
	Fn3024(m, bP+17978, y, bP+1802)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[2])))
	if nG == 0 {
		goto f
	}
	bd = nG
ap:
	Kv = m.G1
	*(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[2]))) = 0
	nH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nH {
		goto f
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nI
	if nI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
f:
	KA = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[2])))
	if KB != 0 {
		goto aq
	}
	nJ = -1
ar:
	bQ = nJ
	goto r
al:
	nM = m.G1
	nN = m.G6
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	m.Env.PyErr_SetString(m, nO, nM+89322)
	a = m.M
	bQ = -1
	goto r
an:
	bU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bU + 1
as:
	bV = m.G1
	bW = m.Env.PyImport_AddModuleRef(m, bV+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[4]))) = bW
	if bW == 0 {
		x = be
		y = 1
		goto c
	}
	bX = m.G1
	bY = m.Env.PyImport_AddModuleRef(m, bX+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[5]))) = bY
	if bY == 0 {
		x = be
		y = 1
		goto c
	}
	bZ = 0
	bf = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[2])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[4])))
	nR = m.Env.PyObject_SetAttrString(m, nP, bf+76223, nQ)
	a = m.M
	if !(bZ <= nR) {
		x = bZ
		y = 1
		goto c
	}
	nS = m.G7
	bg = *(*int32)(unsafe.Add(a, uint32(nS)))
	if bg&-65536 == 51314688 {
		goto at
	}
	b0 = 16
	*(*int32)(unsafe.Add(a, uint32(A+32))) = int32(uint32(bg) >> 24)
	*(*int32)(unsafe.Add(a, uint32(A+36))) = int32(uint32(bg)>>(uint(b0)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 64424509443
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bh + 17983
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = bh + 49329
	b1 = A + 48
	nT = m.Env.PyOS_snprintf(m, b1, int32(200), bh+66380, A+b0)
	a = m.M
	b2 = 1
	bi = 0
	nU = m.Env.PyErr_WarnEx(m, bi, b1, b2)
	a = m.M
	if nU < bi {
		x = bi
		y = b2
		goto c
	}
at:
	b3 = 0
	nV = m.G1
	b4 = m.Env.PyTuple_New(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[6]))) = b4
	if b4 == 0 {
		x = b3
		y = 1
		goto c
	}
	b5 = 0
	b6 = m.G1
	b7 = m.Env.PyBytes_FromStringAndSize(m, b6+95378, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[7]))) = b7
	if b7 == 0 {
		x = b5
		y = 1
		goto c
	}
	b8 = 0
	b9 = m.G1
	ca = m.Env.PyUnicode_FromStringAndSize(m, b9+95378, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[8]))) = ca
	if ca == 0 {
		x = b8
		y = 1
		goto c
	}
	bj = 0
	T = m.Env.PyBytes_FromStringAndSize(m, bj, int32(20696))
	a = m.M
	if T == bj {
		x = bj
		y = 1
		goto c
	}
	aH = T + 16
	cb = 0
	cc = cb
	bk = cb
au:
	nW = m.G1
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(nW+180816+bk))))
	an = cc
	a3 = nX | 65280
	ae = bk + 1
av:
	if a3&1 == 0 {
		goto aw
	}
	nY = m.G1
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY+180816+ae))))
	*(*uint8)(unsafe.Add(a, uint32(aH+an))) = uint8(nZ)
	cd = 1
	a5 = an + cd
	a6 = ae + cd
ax:
	if 20696 <= uint32(a5) {
		goto ay
	}
	if a3&512 == 0 {
		cc = a5
		bk = a6
		goto au
	}
	an = a5
	a3 = int32(uint32(a3) >> 1)
	ae = a6
	goto av
ay:
	if a6 != 6005 {
		goto az
	}
	bp = 0
	a7 = bp
	bq = bp
	br = bp
aA:
	n3 = m.G1
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(n3+180192+a7))))
	ch = n4 & 2047
	ci = 0
	a8 = m.Env.PyUnicode_DecodeUTF8(m, aH+bq, ch, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = a8
	if a8 == ci {
		a9 = a8
		goto s
	}
	if uint32(br) < 66 {
		a9 = a8
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, A+48)
	a = m.M
	n5 = *(*int32)(unsafe.Add(a, uint32(A)+48))
	a9 = n5
s:
	if a9 != 0 {
		goto aB
	}
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	x = 0
	y = 1
	goto c
aw:
	ce = ae + 2
	n0 = m.G1
	cf = n0 + 180816 + ae
	cg = int32(*(*int8)(unsafe.Add(a, uint32(cf))))
	bl = cg & 255
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(cf+1))))
	if cg <= -1 {
		goto aC
	}
	bm = ce
	a4 = aI
	bn = bl
t:
	bo = a4 + 3
	if bo == 0 {
		goto aD
	}
	base.MemoryCopy(m, aH+an, aH+(an-(bn+a4))+-3, bo)
aD:
	a5 = bo + an
	a6 = bm
	goto ax
aC:
	if !(base.I32_extend8_s(aI) < 0) {
		bm = ce
		a4 = aI & 31
		bn = aI<<2&384 + bl
		goto t
	}
	n1 = m.G1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(n1+180816+ae+2))))
	bm = ae + 3
	a4 = n2
	bn = aI<<7&16256 + bl
	goto t
az:
	Kp = m.G1
	Kq = m.G6
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)))
	m.Env.PyErr_SetString(m, Kr, Kp+64509)
	a = m.M
	bN = 1
	bO = 0
	nD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nD {
		x = bO
		y = bN
		goto c
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nE
	if nE != 0 {
		x = bO
		y = bN
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	x = bO
	y = bN
	goto c
aE:
	n7 = m.G1
	ad = aH + cl
	cn = m.Env.PyBytes_FromStringAndSize(m, ad, int32(408))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[9]))) = cn
	if cn == 0 {
		goto g
	}
	n8 = m.G1
	co = m.Env.PyBytes_FromStringAndSize(m, ad+408, int32(50))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[10]))) = co
	if co == 0 {
		goto g
	}
	n9 = m.G1
	cp = m.Env.PyBytes_FromStringAndSize(m, ad+458, int32(65))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[11]))) = cp
	if cp == 0 {
		goto g
	}
	oa = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, ad+523, int32(431))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[12]))) = cq
	if cq == 0 {
		goto g
	}
	ob = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, ad+954, int32(419))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[13]))) = cr
	if cr == 0 {
		goto g
	}
	oc = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, ad+1373, int32(419))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[14]))) = cs
	if cs == 0 {
		goto g
	}
	od = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, ad+1792, int32(407))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[15]))) = ct
	if ct == 0 {
		goto g
	}
	oe = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, ad+2199, int32(407))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[16]))) = cu
	if cu == 0 {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		goto u
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	bs = 168
aF:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of+839028+bs)))
	oh = m.Env.PyObject_Hash(m, og)
	a = m.M
	if oh == -1 {
		goto i
	}
	cx = bs + 4
	if cx != 816 {
		bs = cx
		goto aF
	}
	oi = m.G8
	*(*int32)(unsafe.Add(a, uint32(A))) = oi
	cy = 1
	aJ = m.Env.PyTuple_Pack(m, cy, A)
	a = m.M
	if aJ == 0 {
		goto aG
	}
	cz = m.G1
	cA = Fn3007(m, 0, cz+677936, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[17]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cB {
		cD = cA
		goto aH
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cC
	if cC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aI:
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[17])))
	cD = ok
aH:
	if cD != 0 {
		goto v
	}
aG:
	ol = m.Env.PyErr_Occurred(m)
	a = m.M
	if ol == 0 {
		goto v
	}
	x = cy
	y = 1
	goto c
aB:
	n6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n6+839028+a7+168))) = a9
	cl = bq + ch
	cm = br + 1
	if cm != 154 {
		a7 = a7 + 4
		bq = cl
		br = cm
		goto aA
	}
	goto aE
g:
	bL = 1
	bM = 0
	nB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nB {
		x = bM
		y = bL
		goto c
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nC
	if nC != 0 {
		x = bM
		y = bL
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	x = bM
	y = bL
	goto c
v:
	om = m.Env.PyErr_Occurred(m)
	a = m.M
	if om != 0 {
		goto e
	}
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[18])))
	if oo == 0 {
		goto aJ
	}
	bt = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[2])))
	oq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[19])))
	or = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[20])))
	os = m.Env.PyObject_SetAttr(m, op, oq, or)
	a = m.M
	if os < 0 {
		goto e
	}
aJ:
	bu = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bu == 0 {
		goto e
	}
	ot = m.G1
	ou = m.Env.PyDict_GetItemString(m, bu, ot+17983)
	a = m.M
	if ou != 0 {
		goto aK
	}
	cE = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[2])))
	ow = m.Env.PyDict_SetItemString(m, bu, cE+17983, ov)
	a = m.M
	if ow < 0 {
		goto e
	}
aK:
	ac = m.G1
	bv = m.G9
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[21]))) = bv
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[22]))) = bv
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[23]))) = bv
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[24]))) = ac + 839808
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[25]))) = ac + 839740
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[26]))) = ac + 839688
	ox = Fn3008(m)
	a = m.M
	if ox < 0 {
		goto e
	}
	oy = Fn3009(m)
	a = m.M
	if oy < 0 {
		goto e
	}
	oz = Fn3010(m)
	a = m.M
	if oz < 0 {
		goto e
	}
	oA = Fn3011(m)
	a = m.M
	if oA < 0 {
		goto e
	}
	oB = Fn3012(m)
	a = m.M
	if oB < 0 {
		goto e
	}
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[27])))
	bw = 0
	ao = Fn3013(m, oD, bw, bw)
	a = m.M
	if ao == bw {
		goto e
	}
	bx = 0
	cF = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[3])))
	oF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[27])))
	oG = m.Env.PyDict_SetItem(m, oE, oF, ao)
	a = m.M
	if bx <= oG {
		goto aL
	}
	b = ao
	c = 1
	d = bx
	e = 0
a:
	nu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < nu {
		goto w
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nv
	if nv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
w:
	if e == 0 {
		a0 = c
		a1 = d
		goto j
	}
	f = c
	g = d
	h = e
b:
	nw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < nw {
		a0 = f
		a1 = g
		goto j
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = nx
	if nx != 0 {
		a0 = f
		a1 = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a0 = f
	a1 = g
j:
	if a1 == 0 {
		goto aM
	}
	al = a0
	am = a1
h:
	bK = 1
	ny = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ny {
		x = bK
		y = al
		goto c
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = nz
	if nz != 0 {
		x = bK
		y = al
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	x = bK
	y = al
	goto c
e:
	nA = 1
	x = nA
	y = nA
	goto c
aM:
	x = 1
	y = a0
	goto c
aL:
	cG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cG {
		goto x
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cH
	if cH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
x:
	by = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = oI
	cI = 2
	cJ = 1
	oJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[30])))
	Z = Fn3013(m, oJ, A+48, cI)
	a = m.M
	if Z == 0 {
		x = cJ
		y = cI
		goto c
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[29])))
	ba = 2
	cM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[28])))
	ap = Fn3014(m, Z, cM)
	a = m.M
	if ap == 0 {
		b = Z
		c = ba
		d = bx
		e = 0
		goto a
	}
	cN = 0
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[3])))
	oM = m.Env.PyDict_SetItem(m, oL, cM, ap)
	a = m.M
	if oM < cN {
		b = Z
		c = ba
		d = cN
		e = ap
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cO {
		goto y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cP
	if cP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
y:
	aq = Fn3014(m, Z, cL)
	a = m.M
	if aq == 0 {
		W = Z
		X = ba
		goto d
	}
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[3])))
	oP = m.Env.PyDict_SetItem(m, oO, cL, aq)
	a = m.M
	if 0 <= oP {
		goto aN
	}
	b = Z
	c = ba
	d = 0
	e = aq
	goto a
d:
	nt = 0
	b = W
	c = X
	d = nt
	e = nt
	goto a
aN:
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto A
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	bz = m.G1
	KC = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = KC
	oQ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = oQ
	cU = 3
	oR = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[33])))
	U = Fn3013(m, oR, A+48, cU)
	a = m.M
	if U == 0 {
		x = cJ
		y = cU
		goto c
	}
	bA = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[32])))
	cW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[34])))
	ar = 3
	cX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[31])))
	as = Fn3014(m, U, cX)
	a = m.M
	if as == 0 {
		W = U
		X = ar
		goto d
	}
	cY = 0
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[3])))
	oU = m.Env.PyDict_SetItem(m, oT, cX, as)
	a = m.M
	if oU < cY {
		b = U
		c = ar
		d = cY
		e = as
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	at = Fn3014(m, U, cW)
	a = m.M
	if at == 0 {
		W = U
		X = ar
		goto d
	}
	c1 = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[3])))
	oX = m.Env.PyDict_SetItem(m, oW, cW, at)
	a = m.M
	if oX < c1 {
		b = U
		c = ar
		d = c1
		e = at
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
C:
	au = Fn3014(m, U, cV)
	a = m.M
	if au == 0 {
		W = U
		X = ar
		goto d
	}
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[3])))
	o0 = m.Env.PyDict_SetItem(m, oZ, cV, au)
	a = m.M
	if !(0 <= o0) {
		b = U
		c = ar
		d = 0
		e = au
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c4 {
		goto D
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c5
	if c5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
D:
	c6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	c8 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = o1
	c9 = 1
	o2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[36])))
	af = Fn3013(m, o2, A+48, c9)
	a = m.M
	if af == 0 {
		x = c9
		y = 5
		goto c
	}
	da = 5
	o3 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[35])))
	av = Fn3014(m, af, db)
	a = m.M
	if av == 0 {
		W = af
		X = da
		goto d
	}
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[3])))
	o6 = m.Env.PyDict_SetItem(m, o5, db, av)
	a = m.M
	if !(0 <= o6) {
		b = af
		c = da
		d = 0
		e = av
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	de = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < de {
		goto G
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	if df != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	dg = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = o7
	dh = 1
	o8 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[38])))
	ag = Fn3013(m, o8, A+48, dh)
	a = m.M
	if ag == 0 {
		x = dh
		y = 6
		goto c
	}
	di = 6
	o9 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[37])))
	aw = Fn3014(m, ag, dj)
	a = m.M
	if aw == 0 {
		W = ag
		X = di
		goto d
	}
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[3])))
	pc = m.Env.PyDict_SetItem(m, pb, dj, aw)
	a = m.M
	if !(0 <= pc) {
		b = ag
		c = di
		d = 0
		e = aw
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dk {
		goto H
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl
	if dl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
H:
	dm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dm {
		goto I
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dn
	if dn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	do = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = pd
	dp = 1
	pe = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[40])))
	ah = Fn3013(m, pe, A+48, dp)
	a = m.M
	if ah == 0 {
		x = dp
		y = 7
		goto c
	}
	dq = 7
	pf = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[39])))
	ax = Fn3014(m, ah, dr)
	a = m.M
	if ax == 0 {
		W = ah
		X = dq
		goto d
	}
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[3])))
	pi = m.Env.PyDict_SetItem(m, ph, dr, ax)
	a = m.M
	if !(0 <= pi) {
		b = ah
		c = dq
		d = 0
		e = ax
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ds {
		goto J
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dt
	if dt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		goto K
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
K:
	dw = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = pj
	dx = 1
	pk = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[42])))
	ai = Fn3013(m, pk, A+48, dx)
	a = m.M
	if ai == 0 {
		x = dx
		y = 8
		goto c
	}
	dy = 8
	pl = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[41])))
	ay = Fn3014(m, ai, dz)
	a = m.M
	if ay == 0 {
		W = ai
		X = dy
		goto d
	}
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[3])))
	po = m.Env.PyDict_SetItem(m, pn, dz, ay)
	a = m.M
	if !(0 <= po) {
		b = ai
		c = dy
		d = 0
		e = ay
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	dC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dC {
		goto M
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dD
	if dD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
M:
	dE = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = pp
	bB = 1
	pq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[44])))
	aj = Fn3013(m, pq, A+48, bB)
	a = m.M
	if aj == 0 {
		x = bB
		y = 9
		goto c
	}
	dF = 9
	pr = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[43])))
	az = Fn3014(m, aj, dG)
	a = m.M
	if az == 0 {
		W = aj
		X = dF
		goto d
	}
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[3])))
	pu = m.Env.PyDict_SetItem(m, pt, dG, az)
	a = m.M
	if !(0 <= pu) {
		b = aj
		c = dF
		d = 0
		e = az
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dH {
		goto N
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dI
	if dI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dJ {
		goto O
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dK
	if dK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
O:
	bC = m.G1
	KD = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = KD
	pv = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[47])))
	V = Fn3013(m, pw, A+48, 3)
	a = m.M
	if V == 0 {
		x = bB
		y = 10
		goto c
	}
	bD = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[46])))
	dM = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[48])))
	aA = 10
	dN = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[45])))
	aB = Fn3014(m, V, dN)
	a = m.M
	if aB == 0 {
		W = V
		X = aA
		goto d
	}
	dO = 0
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[3])))
	pz = m.Env.PyDict_SetItem(m, py, dN, aB)
	a = m.M
	if pz < dO {
		b = V
		c = aA
		d = dO
		e = aB
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dP {
		goto P
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dQ
	if dQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
P:
	aC = Fn3014(m, V, dM)
	a = m.M
	if aC == 0 {
		W = V
		X = aA
		goto d
	}
	dR = 0
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[3])))
	pC = m.Env.PyDict_SetItem(m, pB, dM, aC)
	a = m.M
	if pC < dR {
		b = V
		c = aA
		d = dR
		e = aC
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		goto Q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
Q:
	aD = Fn3014(m, V, dL)
	a = m.M
	if aD == 0 {
		W = V
		X = aA
		goto d
	}
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[3])))
	pF = m.Env.PyDict_SetItem(m, pE, dL, aD)
	a = m.M
	if !(0 <= pF) {
		b = V
		c = aA
		d = 0
		e = aD
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dU {
		goto R
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dV
	if dV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
R:
	dW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	dY = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = pG
	Y = 1
	pH = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[50])))
	ak = Fn3013(m, pH, A+48, Y)
	a = m.M
	if ak == 0 {
		x = Y
		y = 11
		goto c
	}
	dZ = 11
	pI = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[49])))
	aE = Fn3014(m, ak, d0)
	a = m.M
	if aE == 0 {
		W = ak
		X = dZ
		goto d
	}
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[3])))
	pL = m.Env.PyDict_SetItem(m, pK, d0, aE)
	a = m.M
	if !(0 <= pL) {
		b = ak
		c = dZ
		d = 0
		e = aE
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d1 {
		goto T
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d2
	if d2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
T:
	d3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d3 {
		goto U
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d4
	if d4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
U:
	p = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if p == 0 {
		x = Y
		y = 14
		goto c
	}
	d5 = 0
	C = 14
	d6 = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[51])))
	pN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[52])))
	pO = m.Env.PyDict_SetItem(m, p, pM, pN)
	a = m.M
	if !(d5 <= pO) {
		b = p
		c = C
		d = d5
		e = 0
		goto a
	}
	d7 = 0
	d8 = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[53])))
	pQ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[54])))
	pR = m.Env.PyDict_SetItem(m, p, pP, pQ)
	a = m.M
	if !(d7 <= pR) {
		b = p
		c = C
		d = d7
		e = 0
		goto a
	}
	d9 = 0
	ea = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[55])))
	pT = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[56])))
	pU = m.Env.PyDict_SetItem(m, p, pS, pT)
	a = m.M
	if !(d9 <= pU) {
		b = p
		c = C
		d = d9
		e = 0
		goto a
	}
	eb = 0
	ec = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[57])))
	pW = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[58])))
	pX = m.Env.PyDict_SetItem(m, p, pV, pW)
	a = m.M
	if !(eb <= pX) {
		b = p
		c = C
		d = eb
		e = 0
		goto a
	}
	ed = 0
	ee = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[59])))
	pZ = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[60])))
	p0 = m.Env.PyDict_SetItem(m, p, pY, pZ)
	a = m.M
	if !(ed <= p0) {
		b = p
		c = C
		d = ed
		e = 0
		goto a
	}
	ef = 0
	eg = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[61])))
	p2 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[62])))
	p3 = m.Env.PyDict_SetItem(m, p, p1, p2)
	a = m.M
	if !(ef <= p3) {
		b = p
		c = C
		d = ef
		e = 0
		goto a
	}
	eh = 0
	ei = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[63])))
	p5 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[64])))
	p6 = m.Env.PyDict_SetItem(m, p, p4, p5)
	a = m.M
	if !(eh <= p6) {
		b = p
		c = C
		d = eh
		e = 0
		goto a
	}
	ej = 0
	ek = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[65])))
	p8 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[66])))
	p9 = m.Env.PyDict_SetItem(m, p, p7, p8)
	a = m.M
	if !(ej <= p9) {
		b = p
		c = C
		d = ej
		e = 0
		goto a
	}
	el = 0
	em = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[67])))
	qb = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[68])))
	qc = m.Env.PyDict_SetItem(m, p, qa, qb)
	a = m.M
	if !(el <= qc) {
		b = p
		c = C
		d = el
		e = 0
		goto a
	}
	en = 0
	eo = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[69])))
	qe = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[70])))
	qf = m.Env.PyDict_SetItem(m, p, qd, qe)
	a = m.M
	if !(en <= qf) {
		b = p
		c = C
		d = en
		e = 0
		goto a
	}
	ep = 0
	eq = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[71])))
	qh = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[72])))
	qi = m.Env.PyDict_SetItem(m, p, qg, qh)
	a = m.M
	if !(ep <= qi) {
		b = p
		c = C
		d = ep
		e = 0
		goto a
	}
	er = 0
	es = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[73])))
	qk = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[74])))
	ql = m.Env.PyDict_SetItem(m, p, qj, qk)
	a = m.M
	if !(er <= ql) {
		b = p
		c = C
		d = er
		e = 0
		goto a
	}
	et = 0
	eu = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[75])))
	qn = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[76])))
	qo = m.Env.PyDict_SetItem(m, p, qm, qn)
	a = m.M
	if !(et <= qo) {
		b = p
		c = C
		d = et
		e = 0
		goto a
	}
	ev = 0
	ew = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[77])))
	qq = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[78])))
	qr = m.Env.PyDict_SetItem(m, p, qp, qq)
	a = m.M
	if !(ev <= qr) {
		b = p
		c = C
		d = ev
		e = 0
		goto a
	}
	ex = 0
	ey = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[79])))
	qt = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[80])))
	qu = m.Env.PyDict_SetItem(m, p, qs, qt)
	a = m.M
	if !(ex <= qu) {
		b = p
		c = C
		d = ex
		e = 0
		goto a
	}
	ez = 0
	eA = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[81])))
	qw = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[82])))
	qx = m.Env.PyDict_SetItem(m, p, qv, qw)
	a = m.M
	if !(ez <= qx) {
		b = p
		c = C
		d = ez
		e = 0
		goto a
	}
	eB = 0
	eC = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[83])))
	qz = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[84])))
	qA = m.Env.PyDict_SetItem(m, p, qy, qz)
	a = m.M
	if !(eB <= qA) {
		b = p
		c = C
		d = eB
		e = 0
		goto a
	}
	eD = 0
	eE = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[85])))
	qC = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[86])))
	qD = m.Env.PyDict_SetItem(m, p, qB, qC)
	a = m.M
	if !(eD <= qD) {
		b = p
		c = C
		d = eD
		e = 0
		goto a
	}
	eF = 0
	eG = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[87])))
	qF = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[88])))
	qG = m.Env.PyDict_SetItem(m, p, qE, qF)
	a = m.M
	if !(eF <= qG) {
		b = p
		c = C
		d = eF
		e = 0
		goto a
	}
	eH = 0
	eI = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[89])))
	qI = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[90])))
	qJ = m.Env.PyDict_SetItem(m, p, qH, qI)
	a = m.M
	if !(eH <= qJ) {
		b = p
		c = C
		d = eH
		e = 0
		goto a
	}
	eJ = 0
	eK = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[91])))
	qL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[92])))
	qM = m.Env.PyDict_SetItem(m, p, qK, qL)
	a = m.M
	if !(eJ <= qM) {
		b = p
		c = C
		d = eJ
		e = 0
		goto a
	}
	eL = 0
	eM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[93])))
	qO = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[94])))
	qP = m.Env.PyDict_SetItem(m, p, qN, qO)
	a = m.M
	if !(eL <= qP) {
		b = p
		c = C
		d = eL
		e = 0
		goto a
	}
	eN = 0
	eO = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[95])))
	qR = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[96])))
	qS = m.Env.PyDict_SetItem(m, p, qQ, qR)
	a = m.M
	if !(eN <= qS) {
		b = p
		c = C
		d = eN
		e = 0
		goto a
	}
	eP = 0
	eQ = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[97])))
	qU = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[98])))
	qV = m.Env.PyDict_SetItem(m, p, qT, qU)
	a = m.M
	if !(eP <= qV) {
		b = p
		c = C
		d = eP
		e = 0
		goto a
	}
	eR = 0
	eS = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[99])))
	qX = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[100])))
	qY = m.Env.PyDict_SetItem(m, p, qW, qX)
	a = m.M
	if !(eR <= qY) {
		b = p
		c = C
		d = eR
		e = 0
		goto a
	}
	eT = 0
	eU = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[101])))
	q0 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[102])))
	q1 = m.Env.PyDict_SetItem(m, p, qZ, q0)
	a = m.M
	if !(eT <= q1) {
		b = p
		c = C
		d = eT
		e = 0
		goto a
	}
	eV = 0
	eW = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[103])))
	q3 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[104])))
	q4 = m.Env.PyDict_SetItem(m, p, q2, q3)
	a = m.M
	if !(eV <= q4) {
		b = p
		c = C
		d = eV
		e = 0
		goto a
	}
	eX = 0
	eY = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[105])))
	q6 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[106])))
	q7 = m.Env.PyDict_SetItem(m, p, q5, q6)
	a = m.M
	if !(eX <= q7) {
		b = p
		c = C
		d = eX
		e = 0
		goto a
	}
	eZ = 0
	e0 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[49])))
	q9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[107])))
	ra = m.Env.PyDict_SetItem(m, p, q8, q9)
	a = m.M
	if !(eZ <= ra) {
		b = p
		c = C
		d = eZ
		e = 0
		goto a
	}
	e1 = 0
	e2 = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[108])))
	rc = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[109])))
	rd = m.Env.PyDict_SetItem(m, p, rb, rc)
	a = m.M
	if !(e1 <= rd) {
		b = p
		c = C
		d = e1
		e = 0
		goto a
	}
	e3 = 0
	e4 = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[110])))
	rf = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[111])))
	rg = m.Env.PyDict_SetItem(m, p, re, rf)
	a = m.M
	if !(e3 <= rg) {
		b = p
		c = C
		d = e3
		e = 0
		goto a
	}
	bE = 0
	e5 = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[112])))
	ri = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[34])))
	rj = m.Env.PyDict_SetItem(m, p, rh, ri)
	a = m.M
	if !(bE <= rj) {
		b = p
		c = C
		d = bE
		e = 0
		goto a
	}
	aK = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[113])))
	rl = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[114])))
	rm = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	rn = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[115])))
	w = Fn3015(m, aK+677792, rk, rl, rm, rn)
	a = m.M
	if w == 0 {
		b = p
		c = C
		d = bE
		e = 0
		goto a
	}
	ro = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	O = 0
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[116])))
	e6 = m.Env.PyObject_CallObject(m, rq, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = e6
	if e6 == O {
		b = p
		c = C
		d = O
		e = w
		goto a
	}
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[41])))
	e7 = Fn3016(m, rs)
	a = m.M
	if e7 == 0 {
		b = p
		c = 37
		d = O
		e = w
		goto a
	}
	rt = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rt)+8)) = e7
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[41])))
	e8 = Fn3016(m, rv)
	a = m.M
	if e8 == 0 {
		b = p
		c = 49
		d = O
		e = w
		goto a
	}
	rw = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rw)+12)) = e8
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[41])))
	e9 = Fn3016(m, ry)
	a = m.M
	if e9 == 0 {
		b = p
		c = 57
		d = O
		e = w
		goto a
	}
	rz = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rz)+16)) = e9
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[41])))
	fa = Fn3016(m, rB)
	a = m.M
	if fa == 0 {
		b = p
		c = 66
		d = O
		e = w
		goto a
	}
	rC = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rC)+20)) = fa
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[41])))
	fb = Fn3016(m, rE)
	a = m.M
	if fb == 0 {
		b = p
		c = 76
		d = O
		e = w
		goto a
	}
	rF = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rF)+24)) = fb
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[41])))
	fc = Fn3016(m, rH)
	a = m.M
	if fc == 0 {
		b = p
		c = 87
		d = O
		e = w
		goto a
	}
	rI = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rI)+28)) = fc
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[41])))
	fd = Fn3016(m, rK)
	a = m.M
	if fd == 0 {
		b = p
		c = 95
		d = O
		e = w
		goto a
	}
	rL = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rL)+32)) = fd
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[41])))
	fe = Fn3016(m, rN)
	a = m.M
	if fe == 0 {
		b = p
		c = 185
		d = O
		e = w
		goto a
	}
	rO = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rO)+36)) = fe
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[41])))
	ff = Fn3016(m, rQ)
	a = m.M
	if ff == 0 {
		b = p
		c = 193
		d = O
		e = w
		goto a
	}
	rR = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rR)+40)) = ff
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[41])))
	fg = Fn3016(m, rT)
	a = m.M
	if fg == 0 {
		b = p
		c = 203
		d = O
		e = w
		goto a
	}
	rU = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rU)+44)) = fg
	rV = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[41])))
	fh = Fn3016(m, rW)
	a = m.M
	if fh == 0 {
		b = p
		c = 212
		d = O
		e = w
		goto a
	}
	rX = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(rX)+48)) = fh
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[41])))
	fi = Fn3016(m, rZ)
	a = m.M
	if fi == 0 {
		b = p
		c = 221
		d = O
		e = w
		goto a
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(r0)+52)) = fi
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[41])))
	fj = Fn3016(m, r2)
	a = m.M
	if fj == 0 {
		b = p
		c = 229
		d = O
		e = w
		goto a
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(r3)+56)) = fj
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[41])))
	fk = Fn3016(m, r5)
	a = m.M
	if fk == 0 {
		b = p
		c = 237
		d = O
		e = w
		goto a
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(r6)+60)) = fk
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[41])))
	fl = Fn3016(m, r8)
	a = m.M
	if fl == 0 {
		b = p
		c = 245
		d = O
		e = w
		goto a
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(r9)+64)) = fl
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[41])))
	fm = Fn3016(m, sb)
	a = m.M
	if fm == 0 {
		b = p
		c = 253
		d = O
		e = w
		goto a
	}
	sc = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(sc)+68)) = fm
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[41])))
	fn = Fn3016(m, se)
	a = m.M
	if fn == 0 {
		b = p
		c = 264
		d = O
		e = w
		goto a
	}
	sf = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(sf)+72)) = fn
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[41])))
	fo = Fn3016(m, sh)
	a = m.M
	if fo == 0 {
		b = p
		c = 271
		d = O
		e = w
		goto a
	}
	si = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(si)+76)) = fo
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[41])))
	fp = Fn3016(m, sk)
	a = m.M
	if fp == 0 {
		b = p
		c = 298
		d = O
		e = w
		goto a
	}
	sl = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(sl)+80)) = fp
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[41])))
	fq = Fn3016(m, sn)
	a = m.M
	if fq == 0 {
		b = p
		c = 317
		d = O
		e = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = p
	so = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(so)+84)) = fq
	sp = m.G2
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = sp + 1572
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL + 1
	if aL == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	fr = 0
	fs = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[3])))
	sr = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[113])))
	ss = m.Env.PyDict_SetItem(m, sq, sr, w)
	a = m.M
	if !(fr <= ss) {
		f = 14
		g = fr
		h = w
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ft {
		goto V
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fu
	if fu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	n = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if n == 0 {
		x = Y
		y = 375
		goto c
	}
	F = 375
	fv = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[51])))
	su = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[117])))
	sv = m.Env.PyDict_SetItem(m, n, st, su)
	a = m.M
	if !(0 <= sv) {
		f = F
		g = 0
		h = n
		goto b
	}
	fw = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[53])))
	sx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[54])))
	sy = m.Env.PyDict_SetItem(m, n, sw, sx)
	a = m.M
	if !(0 <= sy) {
		f = F
		g = 0
		h = n
		goto b
	}
	fx = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[55])))
	sA = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[118])))
	sB = m.Env.PyDict_SetItem(m, n, sz, sA)
	a = m.M
	if !(0 <= sB) {
		f = F
		g = 0
		h = n
		goto b
	}
	fy = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[57])))
	sD = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[58])))
	sE = m.Env.PyDict_SetItem(m, n, sC, sD)
	a = m.M
	if !(0 <= sE) {
		f = F
		g = 0
		h = n
		goto b
	}
	fz = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[59])))
	sG = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[60])))
	sH = m.Env.PyDict_SetItem(m, n, sF, sG)
	a = m.M
	if !(0 <= sH) {
		f = F
		g = 0
		h = n
		goto b
	}
	fA = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[61])))
	sJ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[62])))
	sK = m.Env.PyDict_SetItem(m, n, sI, sJ)
	a = m.M
	if !(0 <= sK) {
		f = F
		g = 0
		h = n
		goto b
	}
	fB = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[63])))
	sM = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[119])))
	sN = m.Env.PyDict_SetItem(m, n, sL, sM)
	a = m.M
	if !(0 <= sN) {
		f = F
		g = 0
		h = n
		goto b
	}
	fC = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[65])))
	sP = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[120])))
	sQ = m.Env.PyDict_SetItem(m, n, sO, sP)
	a = m.M
	if !(0 <= sQ) {
		f = F
		g = 0
		h = n
		goto b
	}
	fD = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[67])))
	sS = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[68])))
	sT = m.Env.PyDict_SetItem(m, n, sR, sS)
	a = m.M
	if !(0 <= sT) {
		f = F
		g = 0
		h = n
		goto b
	}
	fE = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[69])))
	sV = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[70])))
	sW = m.Env.PyDict_SetItem(m, n, sU, sV)
	a = m.M
	if !(0 <= sW) {
		f = F
		g = 0
		h = n
		goto b
	}
	fF = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[71])))
	sY = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[72])))
	sZ = m.Env.PyDict_SetItem(m, n, sX, sY)
	a = m.M
	if !(0 <= sZ) {
		f = F
		g = 0
		h = n
		goto b
	}
	fG = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[73])))
	s1 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[74])))
	s2 = m.Env.PyDict_SetItem(m, n, s0, s1)
	a = m.M
	if !(0 <= s2) {
		f = F
		g = 0
		h = n
		goto b
	}
	fH = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[75])))
	s4 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[121])))
	s5 = m.Env.PyDict_SetItem(m, n, s3, s4)
	a = m.M
	if !(0 <= s5) {
		f = F
		g = 0
		h = n
		goto b
	}
	fI = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[77])))
	s7 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[122])))
	s8 = m.Env.PyDict_SetItem(m, n, s6, s7)
	a = m.M
	if !(0 <= s8) {
		f = F
		g = 0
		h = n
		goto b
	}
	fJ = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[79])))
	ta = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[123])))
	tb = m.Env.PyDict_SetItem(m, n, s9, ta)
	a = m.M
	if !(0 <= tb) {
		f = F
		g = 0
		h = n
		goto b
	}
	fK = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[81])))
	td = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[82])))
	te = m.Env.PyDict_SetItem(m, n, tc, td)
	a = m.M
	if !(0 <= te) {
		f = F
		g = 0
		h = n
		goto b
	}
	fL = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[83])))
	tg = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[84])))
	th = m.Env.PyDict_SetItem(m, n, tf, tg)
	a = m.M
	if !(0 <= th) {
		f = F
		g = 0
		h = n
		goto b
	}
	fM = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[85])))
	tj = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[86])))
	tk = m.Env.PyDict_SetItem(m, n, ti, tj)
	a = m.M
	if !(0 <= tk) {
		f = F
		g = 0
		h = n
		goto b
	}
	fN = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[87])))
	tm = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[124])))
	tn = m.Env.PyDict_SetItem(m, n, tl, tm)
	a = m.M
	if !(0 <= tn) {
		f = F
		g = 0
		h = n
		goto b
	}
	fO = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[89])))
	tp = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[90])))
	tq = m.Env.PyDict_SetItem(m, n, to, tp)
	a = m.M
	if !(0 <= tq) {
		f = F
		g = 0
		h = n
		goto b
	}
	fP = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[91])))
	ts = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[92])))
	tt = m.Env.PyDict_SetItem(m, n, tr, ts)
	a = m.M
	if !(0 <= tt) {
		f = F
		g = 0
		h = n
		goto b
	}
	fQ = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[93])))
	tv = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[94])))
	tw = m.Env.PyDict_SetItem(m, n, tu, tv)
	a = m.M
	if !(0 <= tw) {
		f = F
		g = 0
		h = n
		goto b
	}
	fR = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[95])))
	ty = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[96])))
	tz = m.Env.PyDict_SetItem(m, n, tx, ty)
	a = m.M
	if !(0 <= tz) {
		f = F
		g = 0
		h = n
		goto b
	}
	fS = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[97])))
	tB = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[98])))
	tC = m.Env.PyDict_SetItem(m, n, tA, tB)
	a = m.M
	if !(0 <= tC) {
		f = F
		g = 0
		h = n
		goto b
	}
	fT = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[99])))
	tE = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[100])))
	tF = m.Env.PyDict_SetItem(m, n, tD, tE)
	a = m.M
	if !(0 <= tF) {
		f = F
		g = 0
		h = n
		goto b
	}
	fU = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[101])))
	tH = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[102])))
	tI = m.Env.PyDict_SetItem(m, n, tG, tH)
	a = m.M
	if !(0 <= tI) {
		f = F
		g = 0
		h = n
		goto b
	}
	fV = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[103])))
	tK = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[104])))
	tL = m.Env.PyDict_SetItem(m, n, tJ, tK)
	a = m.M
	if !(0 <= tL) {
		f = F
		g = 0
		h = n
		goto b
	}
	fW = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[105])))
	tN = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[106])))
	tO = m.Env.PyDict_SetItem(m, n, tM, tN)
	a = m.M
	if !(0 <= tO) {
		f = F
		g = 0
		h = n
		goto b
	}
	fX = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[49])))
	tQ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[125])))
	tR = m.Env.PyDict_SetItem(m, n, tP, tQ)
	a = m.M
	if !(0 <= tR) {
		f = F
		g = 0
		h = n
		goto b
	}
	fY = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[108])))
	tT = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[126])))
	tU = m.Env.PyDict_SetItem(m, n, tS, tT)
	a = m.M
	if !(0 <= tU) {
		f = F
		g = 0
		h = n
		goto b
	}
	fZ = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[110])))
	tW = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[111])))
	tX = m.Env.PyDict_SetItem(m, n, tV, tW)
	a = m.M
	if !(0 <= tX) {
		f = F
		g = 0
		h = n
		goto b
	}
	f0 = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[112])))
	tZ = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[34])))
	t0 = m.Env.PyDict_SetItem(m, n, tY, tZ)
	a = m.M
	if !(0 <= t0) {
		f = F
		g = 0
		h = n
		goto b
	}
	aM = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[127])))
	t2 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[114])))
	t3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3])))
	t4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[128])))
	q = Fn3015(m, aM+677808, t1, t2, t3, t4)
	a = m.M
	if q == 0 {
		f = F
		g = 0
		h = n
		goto b
	}
	t5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	H = 0
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[129])))
	f1 = m.Env.PyObject_CallObject(m, t7, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = f1
	f2 = 375
	if f1 == H {
		b = q
		c = f2
		d = H
		e = n
		goto a
	}
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[39])))
	f3 = Fn3016(m, t9)
	a = m.M
	if f3 == 0 {
		b = q
		c = 386
		d = H
		e = n
		goto a
	}
	ua = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(ua)+8)) = f3
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[41])))
	f4 = Fn3016(m, uc)
	a = m.M
	if f4 == 0 {
		b = q
		c = 398
		d = H
		e = n
		goto a
	}
	ud = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(ud)+12)) = f4
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[41])))
	f5 = Fn3016(m, uf)
	a = m.M
	if f5 == 0 {
		b = q
		c = 413
		d = H
		e = n
		goto a
	}
	ug = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(ug)+16)) = f5
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[41])))
	f6 = Fn3016(m, ui)
	a = m.M
	if f6 == 0 {
		b = q
		c = 421
		d = H
		e = n
		goto a
	}
	uj = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uj)+20)) = f6
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[41])))
	f7 = Fn3016(m, ul)
	a = m.M
	if f7 == 0 {
		b = q
		c = 430
		d = H
		e = n
		goto a
	}
	um = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(um)+24)) = f7
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[41])))
	f8 = Fn3016(m, uo)
	a = m.M
	if f8 == 0 {
		b = q
		c = 440
		d = H
		e = n
		goto a
	}
	up = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(up)+28)) = f8
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[41])))
	f9 = Fn3016(m, ur)
	a = m.M
	if f9 == 0 {
		b = q
		c = 451
		d = H
		e = n
		goto a
	}
	us = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(us)+32)) = f9
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[41])))
	ga = Fn3016(m, uu)
	a = m.M
	if ga == 0 {
		b = q
		c = 462
		d = H
		e = n
		goto a
	}
	uv = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uv)+36)) = ga
	uw = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[41])))
	gb = Fn3016(m, ux)
	a = m.M
	if gb == 0 {
		b = q
		c = 561
		d = H
		e = n
		goto a
	}
	uy = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uy)+40)) = gb
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[41])))
	gc = Fn3016(m, uA)
	a = m.M
	if gc == 0 {
		b = q
		c = 569
		d = H
		e = n
		goto a
	}
	uB = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uB)+44)) = gc
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[41])))
	gd = Fn3016(m, uD)
	a = m.M
	if gd == 0 {
		b = q
		c = 577
		d = H
		e = n
		goto a
	}
	uE = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uE)+48)) = gd
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[41])))
	ge = Fn3016(m, uG)
	a = m.M
	if ge == 0 {
		b = q
		c = 586
		d = H
		e = n
		goto a
	}
	uH = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uH)+52)) = ge
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[41])))
	gf = Fn3016(m, uJ)
	a = m.M
	if gf == 0 {
		b = q
		c = 595
		d = H
		e = n
		goto a
	}
	uK = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uK)+56)) = gf
	uL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[41])))
	gg = Fn3016(m, uM)
	a = m.M
	if gg == 0 {
		b = q
		c = 603
		d = H
		e = n
		goto a
	}
	uN = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uN)+60)) = gg
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[41])))
	gh = Fn3016(m, uP)
	a = m.M
	if gh == 0 {
		b = q
		c = 611
		d = H
		e = n
		goto a
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uQ)+64)) = gh
	uR = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[41])))
	gi = Fn3016(m, uS)
	a = m.M
	if gi == 0 {
		b = q
		c = 619
		d = H
		e = n
		goto a
	}
	uT = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uT)+68)) = gi
	uU = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[41])))
	gj = Fn3016(m, uV)
	a = m.M
	if gj == 0 {
		b = q
		c = 627
		d = H
		e = n
		goto a
	}
	uW = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uW)+72)) = gj
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[41])))
	gk = Fn3016(m, uY)
	a = m.M
	if gk == 0 {
		b = q
		c = 638
		d = H
		e = n
		goto a
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(uZ)+76)) = gk
	u0 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[41])))
	gl = Fn3016(m, u1)
	a = m.M
	if gl == 0 {
		b = q
		c = 645
		d = H
		e = n
		goto a
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(u2)+80)) = gl
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[41])))
	gm = Fn3016(m, u4)
	a = m.M
	if gm == 0 {
		b = q
		c = 675
		d = H
		e = n
		goto a
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(u5)+84)) = gm
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[41])))
	gn = Fn3016(m, u7)
	a = m.M
	if gn == 0 {
		b = q
		c = 697
		d = H
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = n
	u8 = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(u8)+88)) = gn
	u9 = m.G2
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = u9 + 1573
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 1
	if aN == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	gp = 0
	gq = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[3])))
	vb = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[127])))
	vc = m.Env.PyDict_SetItem(m, va, vb, q)
	a = m.M
	if !(gp <= vc) {
		b = q
		c = f2
		d = 0
		e = gp
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gr {
		goto W
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gs
	if gs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	j = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if j == 0 {
		x = Y
		y = 734
		goto c
	}
	gt = 0
	B = 734
	gu = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[51])))
	ve = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[130])))
	vf = m.Env.PyDict_SetItem(m, j, vd, ve)
	a = m.M
	if !(gt <= vf) {
		b = j
		c = B
		d = gt
		e = 0
		goto a
	}
	gv = 0
	gw = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[53])))
	vh = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[54])))
	vi = m.Env.PyDict_SetItem(m, j, vg, vh)
	a = m.M
	if !(gv <= vi) {
		b = j
		c = B
		d = gv
		e = 0
		goto a
	}
	gx = 0
	gy = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[55])))
	vk = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[56])))
	vl = m.Env.PyDict_SetItem(m, j, vj, vk)
	a = m.M
	if !(gx <= vl) {
		b = j
		c = B
		d = gx
		e = 0
		goto a
	}
	gz = 0
	gA = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[57])))
	vn = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[58])))
	vo = m.Env.PyDict_SetItem(m, j, vm, vn)
	a = m.M
	if !(gz <= vo) {
		b = j
		c = B
		d = gz
		e = 0
		goto a
	}
	gB = 0
	gC = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[59])))
	vq = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[60])))
	vr = m.Env.PyDict_SetItem(m, j, vp, vq)
	a = m.M
	if !(gB <= vr) {
		b = j
		c = B
		d = gB
		e = 0
		goto a
	}
	gD = 0
	gE = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[61])))
	vt = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[62])))
	vu = m.Env.PyDict_SetItem(m, j, vs, vt)
	a = m.M
	if !(gD <= vu) {
		b = j
		c = B
		d = gD
		e = 0
		goto a
	}
	gF = 0
	gG = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[131])))
	vw = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[132])))
	vx = m.Env.PyDict_SetItem(m, j, vv, vw)
	a = m.M
	if !(gF <= vx) {
		b = j
		c = B
		d = gF
		e = 0
		goto a
	}
	gH = 0
	gI = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[63])))
	vz = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[133])))
	vA = m.Env.PyDict_SetItem(m, j, vy, vz)
	a = m.M
	if !(gH <= vA) {
		b = j
		c = B
		d = gH
		e = 0
		goto a
	}
	gJ = 0
	gK = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[65])))
	vC = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[66])))
	vD = m.Env.PyDict_SetItem(m, j, vB, vC)
	a = m.M
	if !(gJ <= vD) {
		b = j
		c = B
		d = gJ
		e = 0
		goto a
	}
	gL = 0
	gM = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[67])))
	vF = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[134])))
	vG = m.Env.PyDict_SetItem(m, j, vE, vF)
	a = m.M
	if !(gL <= vG) {
		b = j
		c = B
		d = gL
		e = 0
		goto a
	}
	gN = 0
	gO = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[69])))
	vI = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[135])))
	vJ = m.Env.PyDict_SetItem(m, j, vH, vI)
	a = m.M
	if !(gN <= vJ) {
		b = j
		c = B
		d = gN
		e = 0
		goto a
	}
	gP = 0
	gQ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[71])))
	vL = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[136])))
	vM = m.Env.PyDict_SetItem(m, j, vK, vL)
	a = m.M
	if !(gP <= vM) {
		b = j
		c = B
		d = gP
		e = 0
		goto a
	}
	gR = 0
	gS = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[73])))
	vO = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[137])))
	vP = m.Env.PyDict_SetItem(m, j, vN, vO)
	a = m.M
	if !(gR <= vP) {
		b = j
		c = B
		d = gR
		e = 0
		goto a
	}
	gT = 0
	gU = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[75])))
	vR = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[76])))
	vS = m.Env.PyDict_SetItem(m, j, vQ, vR)
	a = m.M
	if !(gT <= vS) {
		b = j
		c = B
		d = gT
		e = 0
		goto a
	}
	gV = 0
	gW = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[77])))
	vU = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[78])))
	vV = m.Env.PyDict_SetItem(m, j, vT, vU)
	a = m.M
	if !(gV <= vV) {
		b = j
		c = B
		d = gV
		e = 0
		goto a
	}
	gX = 0
	gY = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[79])))
	vX = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[80])))
	vY = m.Env.PyDict_SetItem(m, j, vW, vX)
	a = m.M
	if !(gX <= vY) {
		b = j
		c = B
		d = gX
		e = 0
		goto a
	}
	gZ = 0
	g0 = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[81])))
	v0 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[82])))
	v1 = m.Env.PyDict_SetItem(m, j, vZ, v0)
	a = m.M
	if !(gZ <= v1) {
		b = j
		c = B
		d = gZ
		e = 0
		goto a
	}
	g1 = 0
	g2 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[83])))
	v3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[84])))
	v4 = m.Env.PyDict_SetItem(m, j, v2, v3)
	a = m.M
	if !(g1 <= v4) {
		b = j
		c = B
		d = g1
		e = 0
		goto a
	}
	g3 = 0
	g4 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[85])))
	v6 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[86])))
	v7 = m.Env.PyDict_SetItem(m, j, v5, v6)
	a = m.M
	if !(g3 <= v7) {
		b = j
		c = B
		d = g3
		e = 0
		goto a
	}
	g5 = 0
	g6 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[87])))
	v9 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[124])))
	wa = m.Env.PyDict_SetItem(m, j, v8, v9)
	a = m.M
	if !(g5 <= wa) {
		b = j
		c = B
		d = g5
		e = 0
		goto a
	}
	g7 = 0
	g8 = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[89])))
	wc = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[90])))
	wd = m.Env.PyDict_SetItem(m, j, wb, wc)
	a = m.M
	if !(g7 <= wd) {
		b = j
		c = B
		d = g7
		e = 0
		goto a
	}
	g9 = 0
	ha = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[91])))
	wf = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[92])))
	wg = m.Env.PyDict_SetItem(m, j, we, wf)
	a = m.M
	if !(g9 <= wg) {
		b = j
		c = B
		d = g9
		e = 0
		goto a
	}
	hb = 0
	hc = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[93])))
	wi = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[94])))
	wj = m.Env.PyDict_SetItem(m, j, wh, wi)
	a = m.M
	if !(hb <= wj) {
		b = j
		c = B
		d = hb
		e = 0
		goto a
	}
	hd = 0
	he = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[95])))
	wl = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[96])))
	wm = m.Env.PyDict_SetItem(m, j, wk, wl)
	a = m.M
	if !(hd <= wm) {
		b = j
		c = B
		d = hd
		e = 0
		goto a
	}
	hf = 0
	hg = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[97])))
	wo = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[98])))
	wp = m.Env.PyDict_SetItem(m, j, wn, wo)
	a = m.M
	if !(hf <= wp) {
		b = j
		c = B
		d = hf
		e = 0
		goto a
	}
	hh = 0
	hi = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[99])))
	wr = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[100])))
	ws = m.Env.PyDict_SetItem(m, j, wq, wr)
	a = m.M
	if !(hh <= ws) {
		b = j
		c = B
		d = hh
		e = 0
		goto a
	}
	hj = 0
	hk = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[101])))
	wu = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[102])))
	wv = m.Env.PyDict_SetItem(m, j, wt, wu)
	a = m.M
	if !(hj <= wv) {
		b = j
		c = B
		d = hj
		e = 0
		goto a
	}
	hl = 0
	hm = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[103])))
	wx = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[104])))
	wy = m.Env.PyDict_SetItem(m, j, ww, wx)
	a = m.M
	if !(hl <= wy) {
		b = j
		c = B
		d = hl
		e = 0
		goto a
	}
	hn = 0
	ho = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[105])))
	wA = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[106])))
	wB = m.Env.PyDict_SetItem(m, j, wz, wA)
	a = m.M
	if !(hn <= wB) {
		b = j
		c = B
		d = hn
		e = 0
		goto a
	}
	hp = 0
	hq = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[49])))
	wD = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[107])))
	wE = m.Env.PyDict_SetItem(m, j, wC, wD)
	a = m.M
	if !(hp <= wE) {
		b = j
		c = B
		d = hp
		e = 0
		goto a
	}
	hr = 0
	hs = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[108])))
	wG = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[109])))
	wH = m.Env.PyDict_SetItem(m, j, wF, wG)
	a = m.M
	if !(hr <= wH) {
		b = j
		c = B
		d = hr
		e = 0
		goto a
	}
	ht = 0
	hu = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[110])))
	wJ = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[111])))
	wK = m.Env.PyDict_SetItem(m, j, wI, wJ)
	a = m.M
	if !(ht <= wK) {
		b = j
		c = B
		d = ht
		e = 0
		goto a
	}
	bF = 0
	hv = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[112])))
	wM = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[34])))
	wN = m.Env.PyDict_SetItem(m, j, wL, wM)
	a = m.M
	if !(bF <= wN) {
		b = j
		c = B
		d = bF
		e = 0
		goto a
	}
	aO = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[138])))
	wP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[114])))
	wQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	wR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[139])))
	r = Fn3015(m, aO+677824, wO, wP, wQ, wR)
	a = m.M
	if r == 0 {
		b = j
		c = B
		d = bF
		e = 0
		goto a
	}
	wS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	I = 0
	wT = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[129])))
	hw = m.Env.PyObject_CallObject(m, wU, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = hw
	if hw == I {
		b = j
		c = B
		d = I
		e = r
		goto a
	}
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[39])))
	hx = Fn3016(m, wW)
	a = m.M
	if hx == 0 {
		b = j
		c = 742
		d = I
		e = r
		goto a
	}
	wX = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(wX)+8)) = hx
	wY = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[41])))
	hy = Fn3016(m, wZ)
	a = m.M
	if hy == 0 {
		b = j
		c = 754
		d = I
		e = r
		goto a
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(w0)+12)) = hy
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[41])))
	hz = Fn3016(m, w2)
	a = m.M
	if hz == 0 {
		b = j
		c = 766
		d = I
		e = r
		goto a
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(w3)+16)) = hz
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[41])))
	hA = Fn3016(m, w5)
	a = m.M
	if hA == 0 {
		b = j
		c = 774
		d = I
		e = r
		goto a
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(w6)+20)) = hA
	w7 = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[41])))
	hB = Fn3016(m, w8)
	a = m.M
	if hB == 0 {
		b = j
		c = 783
		d = I
		e = r
		goto a
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(w9)+24)) = hB
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[41])))
	hC = Fn3016(m, xb)
	a = m.M
	if hC == 0 {
		b = j
		c = 793
		d = I
		e = r
		goto a
	}
	xc = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xc)+28)) = hC
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[41])))
	hD = Fn3016(m, xe)
	a = m.M
	if hD == 0 {
		b = j
		c = 812
		d = I
		e = r
		goto a
	}
	xf = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xf)+32)) = hD
	xg = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[41])))
	hE = Fn3016(m, xh)
	a = m.M
	if hE == 0 {
		b = j
		c = 820
		d = I
		e = r
		goto a
	}
	xi = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xi)+36)) = hE
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[41])))
	hF = Fn3016(m, xk)
	a = m.M
	if hF == 0 {
		b = j
		c = 898
		d = I
		e = r
		goto a
	}
	xl = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xl)+40)) = hF
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[41])))
	hG = Fn3016(m, xn)
	a = m.M
	if hG == 0 {
		b = j
		c = 906
		d = I
		e = r
		goto a
	}
	xo = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xo)+44)) = hG
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[41])))
	hH = Fn3016(m, xq)
	a = m.M
	if hH == 0 {
		b = j
		c = 914
		d = I
		e = r
		goto a
	}
	xr = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xr)+48)) = hH
	xs = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[41])))
	hI = Fn3016(m, xt)
	a = m.M
	if hI == 0 {
		b = j
		c = 923
		d = I
		e = r
		goto a
	}
	xu = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xu)+52)) = hI
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[41])))
	hJ = Fn3016(m, xw)
	a = m.M
	if hJ == 0 {
		b = j
		c = 932
		d = I
		e = r
		goto a
	}
	xx = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xx)+56)) = hJ
	xy = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[41])))
	hK = Fn3016(m, xz)
	a = m.M
	if hK == 0 {
		b = j
		c = 940
		d = I
		e = r
		goto a
	}
	xA = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xA)+60)) = hK
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[41])))
	hL = Fn3016(m, xC)
	a = m.M
	if hL == 0 {
		b = j
		c = 948
		d = I
		e = r
		goto a
	}
	xD = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xD)+64)) = hL
	xE = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[41])))
	hM = Fn3016(m, xF)
	a = m.M
	if hM == 0 {
		b = j
		c = 956
		d = I
		e = r
		goto a
	}
	xG = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xG)+68)) = hM
	xH = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[41])))
	hN = Fn3016(m, xI)
	a = m.M
	if hN == 0 {
		b = j
		c = 964
		d = I
		e = r
		goto a
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xJ)+72)) = hN
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[41])))
	hO = Fn3016(m, xL)
	a = m.M
	if hO == 0 {
		b = j
		c = 975
		d = I
		e = r
		goto a
	}
	xM = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xM)+76)) = hO
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[41])))
	hP = Fn3016(m, xO)
	a = m.M
	if hP == 0 {
		b = j
		c = 982
		d = I
		e = r
		goto a
	}
	xP = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xP)+80)) = hP
	xQ = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[41])))
	hQ = Fn3016(m, xR)
	a = m.M
	if hQ == 0 {
		b = j
		c = 1009
		d = I
		e = r
		goto a
	}
	xS = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xS)+84)) = hQ
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[41])))
	hR = Fn3016(m, xU)
	a = m.M
	if hR == 0 {
		b = j
		c = 1028
		d = I
		e = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = j
	xV = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(xV)+88)) = hR
	xW = m.G2
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = xW + 1574
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aP + 1
	if aP == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	hS = 0
	hT = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[3])))
	xY = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[138])))
	xZ = m.Env.PyDict_SetItem(m, xX, xY, r)
	a = m.M
	if !(hS <= xZ) {
		f = 734
		g = hS
		h = r
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hU {
		goto X
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hV
	if hV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	o = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if o == 0 {
		x = Y
		y = 1066
		goto c
	}
	G = 1066
	hW = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[51])))
	x1 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[130])))
	x2 = m.Env.PyDict_SetItem(m, o, x0, x1)
	a = m.M
	if !(0 <= x2) {
		f = G
		g = 0
		h = o
		goto b
	}
	hX = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[53])))
	x4 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[54])))
	x5 = m.Env.PyDict_SetItem(m, o, x3, x4)
	a = m.M
	if !(0 <= x5) {
		f = G
		g = 0
		h = o
		goto b
	}
	hY = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[55])))
	x7 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[56])))
	x8 = m.Env.PyDict_SetItem(m, o, x6, x7)
	a = m.M
	if !(0 <= x8) {
		f = G
		g = 0
		h = o
		goto b
	}
	hZ = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[57])))
	ya = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[58])))
	yb = m.Env.PyDict_SetItem(m, o, x9, ya)
	a = m.M
	if !(0 <= yb) {
		f = G
		g = 0
		h = o
		goto b
	}
	h0 = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[59])))
	yd = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[60])))
	ye = m.Env.PyDict_SetItem(m, o, yc, yd)
	a = m.M
	if !(0 <= ye) {
		f = G
		g = 0
		h = o
		goto b
	}
	h1 = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[61])))
	yg = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[62])))
	yh = m.Env.PyDict_SetItem(m, o, yf, yg)
	a = m.M
	if !(0 <= yh) {
		f = G
		g = 0
		h = o
		goto b
	}
	h2 = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[63])))
	yj = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[133])))
	yk = m.Env.PyDict_SetItem(m, o, yi, yj)
	a = m.M
	if !(0 <= yk) {
		f = G
		g = 0
		h = o
		goto b
	}
	h3 = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[65])))
	ym = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[66])))
	yn = m.Env.PyDict_SetItem(m, o, yl, ym)
	a = m.M
	if !(0 <= yn) {
		f = G
		g = 0
		h = o
		goto b
	}
	h4 = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[67])))
	yp = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[134])))
	yq = m.Env.PyDict_SetItem(m, o, yo, yp)
	a = m.M
	if !(0 <= yq) {
		f = G
		g = 0
		h = o
		goto b
	}
	h5 = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[69])))
	ys = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[135])))
	yt = m.Env.PyDict_SetItem(m, o, yr, ys)
	a = m.M
	if !(0 <= yt) {
		f = G
		g = 0
		h = o
		goto b
	}
	h6 = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[71])))
	yv = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[136])))
	yw = m.Env.PyDict_SetItem(m, o, yu, yv)
	a = m.M
	if !(0 <= yw) {
		f = G
		g = 0
		h = o
		goto b
	}
	h7 = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[73])))
	yy = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[137])))
	yz = m.Env.PyDict_SetItem(m, o, yx, yy)
	a = m.M
	if !(0 <= yz) {
		f = G
		g = 0
		h = o
		goto b
	}
	h8 = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[75])))
	yB = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[76])))
	yC = m.Env.PyDict_SetItem(m, o, yA, yB)
	a = m.M
	if !(0 <= yC) {
		f = G
		g = 0
		h = o
		goto b
	}
	h9 = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[77])))
	yE = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[78])))
	yF = m.Env.PyDict_SetItem(m, o, yD, yE)
	a = m.M
	if !(0 <= yF) {
		f = G
		g = 0
		h = o
		goto b
	}
	ia = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[79])))
	yH = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[80])))
	yI = m.Env.PyDict_SetItem(m, o, yG, yH)
	a = m.M
	if !(0 <= yI) {
		f = G
		g = 0
		h = o
		goto b
	}
	ib = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[81])))
	yK = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[82])))
	yL = m.Env.PyDict_SetItem(m, o, yJ, yK)
	a = m.M
	if !(0 <= yL) {
		f = G
		g = 0
		h = o
		goto b
	}
	ic = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[83])))
	yN = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[84])))
	yO = m.Env.PyDict_SetItem(m, o, yM, yN)
	a = m.M
	if !(0 <= yO) {
		f = G
		g = 0
		h = o
		goto b
	}
	id = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[85])))
	yQ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[86])))
	yR = m.Env.PyDict_SetItem(m, o, yP, yQ)
	a = m.M
	if !(0 <= yR) {
		f = G
		g = 0
		h = o
		goto b
	}
	ie = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[87])))
	yT = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[124])))
	yU = m.Env.PyDict_SetItem(m, o, yS, yT)
	a = m.M
	if !(0 <= yU) {
		f = G
		g = 0
		h = o
		goto b
	}
	ig = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[89])))
	yW = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[90])))
	yX = m.Env.PyDict_SetItem(m, o, yV, yW)
	a = m.M
	if !(0 <= yX) {
		f = G
		g = 0
		h = o
		goto b
	}
	ih = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[91])))
	yZ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[92])))
	y0 = m.Env.PyDict_SetItem(m, o, yY, yZ)
	a = m.M
	if !(0 <= y0) {
		f = G
		g = 0
		h = o
		goto b
	}
	ii = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[93])))
	y2 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[94])))
	y3 = m.Env.PyDict_SetItem(m, o, y1, y2)
	a = m.M
	if !(0 <= y3) {
		f = G
		g = 0
		h = o
		goto b
	}
	ij = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[95])))
	y5 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[96])))
	y6 = m.Env.PyDict_SetItem(m, o, y4, y5)
	a = m.M
	if !(0 <= y6) {
		f = G
		g = 0
		h = o
		goto b
	}
	ik = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[97])))
	y8 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[98])))
	y9 = m.Env.PyDict_SetItem(m, o, y7, y8)
	a = m.M
	if !(0 <= y9) {
		f = G
		g = 0
		h = o
		goto b
	}
	il = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[99])))
	zb = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[100])))
	zc = m.Env.PyDict_SetItem(m, o, za, zb)
	a = m.M
	if !(0 <= zc) {
		f = G
		g = 0
		h = o
		goto b
	}
	im = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[101])))
	ze = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[102])))
	zf = m.Env.PyDict_SetItem(m, o, zd, ze)
	a = m.M
	if !(0 <= zf) {
		f = G
		g = 0
		h = o
		goto b
	}
	in = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[103])))
	zh = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[104])))
	zi = m.Env.PyDict_SetItem(m, o, zg, zh)
	a = m.M
	if !(0 <= zi) {
		f = G
		g = 0
		h = o
		goto b
	}
	io = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[105])))
	zk = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[106])))
	zl = m.Env.PyDict_SetItem(m, o, zj, zk)
	a = m.M
	if !(0 <= zl) {
		f = G
		g = 0
		h = o
		goto b
	}
	ip = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[49])))
	zn = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[107])))
	zo = m.Env.PyDict_SetItem(m, o, zm, zn)
	a = m.M
	if !(0 <= zo) {
		f = G
		g = 0
		h = o
		goto b
	}
	iq = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[108])))
	zq = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[109])))
	zr = m.Env.PyDict_SetItem(m, o, zp, zq)
	a = m.M
	if !(0 <= zr) {
		f = G
		g = 0
		h = o
		goto b
	}
	ir = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[110])))
	zt = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[111])))
	zu = m.Env.PyDict_SetItem(m, o, zs, zt)
	a = m.M
	if !(0 <= zu) {
		f = G
		g = 0
		h = o
		goto b
	}
	is = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[112])))
	zw = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[34])))
	zx = m.Env.PyDict_SetItem(m, o, zv, zw)
	a = m.M
	if !(0 <= zx) {
		f = G
		g = 0
		h = o
		goto b
	}
	aQ = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[140])))
	zz = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[114])))
	zA = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3])))
	zB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[141])))
	s = Fn3015(m, aQ+677840, zy, zz, zA, zB)
	a = m.M
	if s == 0 {
		f = G
		g = 0
		h = o
		goto b
	}
	zC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	J = 0
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[129])))
	it = m.Env.PyObject_CallObject(m, zE, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = it
	iu = 1066
	if it == J {
		b = s
		c = iu
		d = J
		e = o
		goto a
	}
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[39])))
	iv = Fn3016(m, zG)
	a = m.M
	if iv == 0 {
		b = s
		c = 1074
		d = J
		e = o
		goto a
	}
	zH = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zH)+8)) = iv
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[41])))
	iw = Fn3016(m, zJ)
	a = m.M
	if iw == 0 {
		b = s
		c = 1086
		d = J
		e = o
		goto a
	}
	zK = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zK)+12)) = iw
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[41])))
	ix = Fn3016(m, zM)
	a = m.M
	if ix == 0 {
		b = s
		c = 1098
		d = J
		e = o
		goto a
	}
	zN = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zN)+16)) = ix
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[41])))
	iy = Fn3016(m, zP)
	a = m.M
	if iy == 0 {
		b = s
		c = 1106
		d = J
		e = o
		goto a
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zQ)+20)) = iy
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[41])))
	iz = Fn3016(m, zS)
	a = m.M
	if iz == 0 {
		b = s
		c = 1115
		d = J
		e = o
		goto a
	}
	zT = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zT)+24)) = iz
	zU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[41])))
	iA = Fn3016(m, zV)
	a = m.M
	if iA == 0 {
		b = s
		c = 1125
		d = J
		e = o
		goto a
	}
	zW = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zW)+28)) = iA
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[41])))
	iB = Fn3016(m, zY)
	a = m.M
	if iB == 0 {
		b = s
		c = 1133
		d = J
		e = o
		goto a
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(zZ)+32)) = iB
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[41])))
	iC = Fn3016(m, z1)
	a = m.M
	if iC == 0 {
		b = s
		c = 1141
		d = J
		e = o
		goto a
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(z2)+36)) = iC
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[41])))
	iD = Fn3016(m, z4)
	a = m.M
	if iD == 0 {
		b = s
		c = 1219
		d = J
		e = o
		goto a
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(z5)+40)) = iD
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[41])))
	iE = Fn3016(m, z7)
	a = m.M
	if iE == 0 {
		b = s
		c = 1227
		d = J
		e = o
		goto a
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(z8)+44)) = iE
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[41])))
	iF = Fn3016(m, Aa)
	a = m.M
	if iF == 0 {
		b = s
		c = 1235
		d = J
		e = o
		goto a
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Ab)+48)) = iF
	Ac = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[41])))
	iG = Fn3016(m, Ad)
	a = m.M
	if iG == 0 {
		b = s
		c = 1244
		d = J
		e = o
		goto a
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Ae)+52)) = iG
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[41])))
	iH = Fn3016(m, Ag)
	a = m.M
	if iH == 0 {
		b = s
		c = 1253
		d = J
		e = o
		goto a
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Ah)+56)) = iH
	Ai = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[41])))
	iI = Fn3016(m, Aj)
	a = m.M
	if iI == 0 {
		b = s
		c = 1261
		d = J
		e = o
		goto a
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Ak)+60)) = iI
	Al = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[41])))
	iJ = Fn3016(m, Am)
	a = m.M
	if iJ == 0 {
		b = s
		c = 1269
		d = J
		e = o
		goto a
	}
	An = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(An)+64)) = iJ
	Ao = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[41])))
	iK = Fn3016(m, Ap)
	a = m.M
	if iK == 0 {
		b = s
		c = 1277
		d = J
		e = o
		goto a
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Aq)+68)) = iK
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[41])))
	iL = Fn3016(m, As)
	a = m.M
	if iL == 0 {
		b = s
		c = 1285
		d = J
		e = o
		goto a
	}
	At = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(At)+72)) = iL
	Au = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[41])))
	iM = Fn3016(m, Av)
	a = m.M
	if iM == 0 {
		b = s
		c = 1296
		d = J
		e = o
		goto a
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Aw)+76)) = iM
	Ax = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[41])))
	iN = Fn3016(m, Ay)
	a = m.M
	if iN == 0 {
		b = s
		c = 1303
		d = J
		e = o
		goto a
	}
	Az = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(Az)+80)) = iN
	AA = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[41])))
	iO = Fn3016(m, AB)
	a = m.M
	if iO == 0 {
		b = s
		c = 1330
		d = J
		e = o
		goto a
	}
	AC = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(AC)+84)) = iO
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[41])))
	iP = Fn3016(m, AE)
	a = m.M
	if iP == 0 {
		b = s
		c = 1349
		d = J
		e = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = o
	AF = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(AF)+88)) = iP
	AG = m.G2
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = AG + 1575
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aR + 1
	if aR == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	iQ = 0
	iR = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[3])))
	AI = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[140])))
	AJ = m.Env.PyDict_SetItem(m, AH, AI, s)
	a = m.M
	if !(iQ <= AJ) {
		b = s
		c = iu
		d = 0
		e = iQ
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iS {
		goto Y
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iT
	if iT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	i = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if i == 0 {
		x = Y
		y = 1386
		goto c
	}
	iU = 0
	z = 1386
	iV = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[51])))
	AL = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[130])))
	AM = m.Env.PyDict_SetItem(m, i, AK, AL)
	a = m.M
	if !(iU <= AM) {
		b = i
		c = z
		d = iU
		e = 0
		goto a
	}
	iW = 0
	iX = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[53])))
	AO = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[54])))
	AP = m.Env.PyDict_SetItem(m, i, AN, AO)
	a = m.M
	if !(iW <= AP) {
		b = i
		c = z
		d = iW
		e = 0
		goto a
	}
	iY = 0
	iZ = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[142])))
	AR = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[143])))
	AS = m.Env.PyDict_SetItem(m, i, AQ, AR)
	a = m.M
	if !(iY <= AS) {
		b = i
		c = z
		d = iY
		e = 0
		goto a
	}
	i0 = 0
	i1 = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[144])))
	AU = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[145])))
	AV = m.Env.PyDict_SetItem(m, i, AT, AU)
	a = m.M
	if !(i0 <= AV) {
		b = i
		c = z
		d = i0
		e = 0
		goto a
	}
	i2 = 0
	i3 = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[55])))
	AX = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[56])))
	AY = m.Env.PyDict_SetItem(m, i, AW, AX)
	a = m.M
	if !(i2 <= AY) {
		b = i
		c = z
		d = i2
		e = 0
		goto a
	}
	i4 = 0
	i5 = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[57])))
	A0 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[58])))
	A1 = m.Env.PyDict_SetItem(m, i, AZ, A0)
	a = m.M
	if !(i4 <= A1) {
		b = i
		c = z
		d = i4
		e = 0
		goto a
	}
	i6 = 0
	i7 = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[59])))
	A3 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[60])))
	A4 = m.Env.PyDict_SetItem(m, i, A2, A3)
	a = m.M
	if !(i6 <= A4) {
		b = i
		c = z
		d = i6
		e = 0
		goto a
	}
	i8 = 0
	i9 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[61])))
	A6 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[62])))
	A7 = m.Env.PyDict_SetItem(m, i, A5, A6)
	a = m.M
	if !(i8 <= A7) {
		b = i
		c = z
		d = i8
		e = 0
		goto a
	}
	ja = 0
	jb = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[63])))
	A9 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[133])))
	Ba = m.Env.PyDict_SetItem(m, i, A8, A9)
	a = m.M
	if !(ja <= Ba) {
		b = i
		c = z
		d = ja
		e = 0
		goto a
	}
	jc = 0
	jd = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[65])))
	Bc = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[66])))
	Bd = m.Env.PyDict_SetItem(m, i, Bb, Bc)
	a = m.M
	if !(jc <= Bd) {
		b = i
		c = z
		d = jc
		e = 0
		goto a
	}
	je = 0
	jf = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[67])))
	Bf = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[134])))
	Bg = m.Env.PyDict_SetItem(m, i, Be, Bf)
	a = m.M
	if !(je <= Bg) {
		b = i
		c = z
		d = je
		e = 0
		goto a
	}
	jg = 0
	jh = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[69])))
	Bi = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[135])))
	Bj = m.Env.PyDict_SetItem(m, i, Bh, Bi)
	a = m.M
	if !(jg <= Bj) {
		b = i
		c = z
		d = jg
		e = 0
		goto a
	}
	ji = 0
	jj = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[71])))
	Bl = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[136])))
	Bm = m.Env.PyDict_SetItem(m, i, Bk, Bl)
	a = m.M
	if !(ji <= Bm) {
		b = i
		c = z
		d = ji
		e = 0
		goto a
	}
	jk = 0
	jl = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[73])))
	Bo = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[137])))
	Bp = m.Env.PyDict_SetItem(m, i, Bn, Bo)
	a = m.M
	if !(jk <= Bp) {
		b = i
		c = z
		d = jk
		e = 0
		goto a
	}
	jm = 0
	jn = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[75])))
	Br = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[76])))
	Bs = m.Env.PyDict_SetItem(m, i, Bq, Br)
	a = m.M
	if !(jm <= Bs) {
		b = i
		c = z
		d = jm
		e = 0
		goto a
	}
	jo = 0
	jp = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[77])))
	Bu = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[78])))
	Bv = m.Env.PyDict_SetItem(m, i, Bt, Bu)
	a = m.M
	if !(jo <= Bv) {
		b = i
		c = z
		d = jo
		e = 0
		goto a
	}
	jq = 0
	jr = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[79])))
	Bx = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[80])))
	By = m.Env.PyDict_SetItem(m, i, Bw, Bx)
	a = m.M
	if !(jq <= By) {
		b = i
		c = z
		d = jq
		e = 0
		goto a
	}
	js = 0
	jt = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[81])))
	BA = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[82])))
	BB = m.Env.PyDict_SetItem(m, i, Bz, BA)
	a = m.M
	if !(js <= BB) {
		b = i
		c = z
		d = js
		e = 0
		goto a
	}
	ju = 0
	jv = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[83])))
	BD = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[84])))
	BE = m.Env.PyDict_SetItem(m, i, BC, BD)
	a = m.M
	if !(ju <= BE) {
		b = i
		c = z
		d = ju
		e = 0
		goto a
	}
	jw = 0
	jx = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[85])))
	BG = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[86])))
	BH = m.Env.PyDict_SetItem(m, i, BF, BG)
	a = m.M
	if !(jw <= BH) {
		b = i
		c = z
		d = jw
		e = 0
		goto a
	}
	jy = 0
	jz = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[87])))
	BJ = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[124])))
	BK = m.Env.PyDict_SetItem(m, i, BI, BJ)
	a = m.M
	if !(jy <= BK) {
		b = i
		c = z
		d = jy
		e = 0
		goto a
	}
	jA = 0
	jB = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[89])))
	BM = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[90])))
	BN = m.Env.PyDict_SetItem(m, i, BL, BM)
	a = m.M
	if !(jA <= BN) {
		b = i
		c = z
		d = jA
		e = 0
		goto a
	}
	jC = 0
	jD = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[91])))
	BP = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[92])))
	BQ = m.Env.PyDict_SetItem(m, i, BO, BP)
	a = m.M
	if !(jC <= BQ) {
		b = i
		c = z
		d = jC
		e = 0
		goto a
	}
	jE = 0
	jF = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[93])))
	BS = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[94])))
	BT = m.Env.PyDict_SetItem(m, i, BR, BS)
	a = m.M
	if !(jE <= BT) {
		b = i
		c = z
		d = jE
		e = 0
		goto a
	}
	jG = 0
	jH = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[95])))
	BV = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[96])))
	BW = m.Env.PyDict_SetItem(m, i, BU, BV)
	a = m.M
	if !(jG <= BW) {
		b = i
		c = z
		d = jG
		e = 0
		goto a
	}
	jI = 0
	jJ = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[97])))
	BY = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[98])))
	BZ = m.Env.PyDict_SetItem(m, i, BX, BY)
	a = m.M
	if !(jI <= BZ) {
		b = i
		c = z
		d = jI
		e = 0
		goto a
	}
	jK = 0
	jL = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[99])))
	B1 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[100])))
	B2 = m.Env.PyDict_SetItem(m, i, B0, B1)
	a = m.M
	if !(jK <= B2) {
		b = i
		c = z
		d = jK
		e = 0
		goto a
	}
	jM = 0
	jN = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[101])))
	B4 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[102])))
	B5 = m.Env.PyDict_SetItem(m, i, B3, B4)
	a = m.M
	if !(jM <= B5) {
		b = i
		c = z
		d = jM
		e = 0
		goto a
	}
	jO = 0
	jP = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[103])))
	B7 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[104])))
	B8 = m.Env.PyDict_SetItem(m, i, B6, B7)
	a = m.M
	if !(jO <= B8) {
		b = i
		c = z
		d = jO
		e = 0
		goto a
	}
	jQ = 0
	jR = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[105])))
	Ca = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[106])))
	Cb = m.Env.PyDict_SetItem(m, i, B9, Ca)
	a = m.M
	if !(jQ <= Cb) {
		b = i
		c = z
		d = jQ
		e = 0
		goto a
	}
	jS = 0
	jT = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[49])))
	Cd = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[107])))
	Ce = m.Env.PyDict_SetItem(m, i, Cc, Cd)
	a = m.M
	if !(jS <= Ce) {
		b = i
		c = z
		d = jS
		e = 0
		goto a
	}
	jU = 0
	jV = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[108])))
	Cg = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[109])))
	Ch = m.Env.PyDict_SetItem(m, i, Cf, Cg)
	a = m.M
	if !(jU <= Ch) {
		b = i
		c = z
		d = jU
		e = 0
		goto a
	}
	jW = 0
	jX = m.G1
	Ci = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[110])))
	Cj = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[111])))
	Ck = m.Env.PyDict_SetItem(m, i, Ci, Cj)
	a = m.M
	if !(jW <= Ck) {
		b = i
		c = z
		d = jW
		e = 0
		goto a
	}
	bG = 0
	jY = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[112])))
	Cm = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[34])))
	Cn = m.Env.PyDict_SetItem(m, i, Cl, Cm)
	a = m.M
	if !(bG <= Cn) {
		b = i
		c = z
		d = bG
		e = 0
		goto a
	}
	aS = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[146])))
	Cp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[114])))
	Cq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3])))
	Cr = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[147])))
	t = Fn3015(m, aS+677856, Co, Cp, Cq, Cr)
	a = m.M
	if t == 0 {
		b = i
		c = z
		d = bG
		e = 0
		goto a
	}
	Cs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	K = 0
	Ct = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[129])))
	jZ = m.Env.PyObject_CallObject(m, Cu, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = jZ
	if jZ == K {
		b = i
		c = z
		d = K
		e = t
		goto a
	}
	Cv = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[39])))
	j0 = Fn3016(m, Cw)
	a = m.M
	if j0 == 0 {
		b = i
		c = 1394
		d = K
		e = t
		goto a
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Cx)+8)) = j0
	Cy = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[41])))
	j1 = Fn3016(m, Cz)
	a = m.M
	if j1 == 0 {
		b = i
		c = 1406
		d = K
		e = t
		goto a
	}
	CA = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CA)+12)) = j1
	CB = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[41])))
	j2 = Fn3016(m, CC)
	a = m.M
	if j2 == 0 {
		b = i
		c = 1441
		d = K
		e = t
		goto a
	}
	CD = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CD)+16)) = j2
	CE = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[41])))
	j3 = Fn3016(m, CF)
	a = m.M
	if j3 == 0 {
		b = i
		c = 1449
		d = K
		e = t
		goto a
	}
	CG = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CG)+20)) = j3
	CH = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[41])))
	j4 = Fn3016(m, CI)
	a = m.M
	if j4 == 0 {
		b = i
		c = 1458
		d = K
		e = t
		goto a
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CJ)+24)) = j4
	CK = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[41])))
	j5 = Fn3016(m, CL)
	a = m.M
	if j5 == 0 {
		b = i
		c = 1468
		d = K
		e = t
		goto a
	}
	CM = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CM)+28)) = j5
	CN = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[41])))
	j6 = Fn3016(m, CO)
	a = m.M
	if j6 == 0 {
		b = i
		c = 1476
		d = K
		e = t
		goto a
	}
	CP = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CP)+32)) = j6
	CQ = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[41])))
	j7 = Fn3016(m, CR)
	a = m.M
	if j7 == 0 {
		b = i
		c = 1484
		d = K
		e = t
		goto a
	}
	CS = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CS)+36)) = j7
	CT = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[41])))
	j8 = Fn3016(m, CU)
	a = m.M
	if j8 == 0 {
		b = i
		c = 1562
		d = K
		e = t
		goto a
	}
	CV = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CV)+40)) = j8
	CW = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[41])))
	j9 = Fn3016(m, CX)
	a = m.M
	if j9 == 0 {
		b = i
		c = 1570
		d = K
		e = t
		goto a
	}
	CY = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(CY)+44)) = j9
	CZ = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[41])))
	ka = Fn3016(m, C0)
	a = m.M
	if ka == 0 {
		b = i
		c = 1578
		d = K
		e = t
		goto a
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(C1)+48)) = ka
	C2 = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[41])))
	kb = Fn3016(m, C3)
	a = m.M
	if kb == 0 {
		b = i
		c = 1587
		d = K
		e = t
		goto a
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(C4)+52)) = kb
	C5 = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[41])))
	kc = Fn3016(m, C6)
	a = m.M
	if kc == 0 {
		b = i
		c = 1596
		d = K
		e = t
		goto a
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(C7)+56)) = kc
	C8 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[41])))
	kd = Fn3016(m, C9)
	a = m.M
	if kd == 0 {
		b = i
		c = 1604
		d = K
		e = t
		goto a
	}
	Da = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Da)+60)) = kd
	Db = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[41])))
	ke = Fn3016(m, Dc)
	a = m.M
	if ke == 0 {
		b = i
		c = 1612
		d = K
		e = t
		goto a
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Dd)+64)) = ke
	De = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[41])))
	kf = Fn3016(m, Df)
	a = m.M
	if kf == 0 {
		b = i
		c = 1620
		d = K
		e = t
		goto a
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Dg)+68)) = kf
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[41])))
	kg = Fn3016(m, Di)
	a = m.M
	if kg == 0 {
		b = i
		c = 1628
		d = K
		e = t
		goto a
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Dj)+72)) = kg
	Dk = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[41])))
	kh = Fn3016(m, Dl)
	a = m.M
	if kh == 0 {
		b = i
		c = 1639
		d = K
		e = t
		goto a
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Dm)+76)) = kh
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[41])))
	ki = Fn3016(m, Do)
	a = m.M
	if ki == 0 {
		b = i
		c = 1646
		d = K
		e = t
		goto a
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Dp)+80)) = ki
	Dq = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[41])))
	kj = Fn3016(m, Dr)
	a = m.M
	if kj == 0 {
		b = i
		c = 1673
		d = K
		e = t
		goto a
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Ds)+84)) = kj
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[41])))
	kk = Fn3016(m, Du)
	a = m.M
	if kk == 0 {
		b = i
		c = 1692
		d = K
		e = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = i
	Dv = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(Dv)+88)) = kk
	Dw = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = Dw + 1576
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
	if aT == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	kl = 0
	km = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[3])))
	Dy = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[146])))
	Dz = m.Env.PyDict_SetItem(m, Dx, Dy, t)
	a = m.M
	if !(kl <= Dz) {
		f = 1386
		g = kl
		h = t
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kn {
		goto Z
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ko
	if ko != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	k = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if k == 0 {
		x = Y
		y = 1731
		goto c
	}
	D = 1731
	kp = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[51])))
	DB = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[130])))
	DC = m.Env.PyDict_SetItem(m, k, DA, DB)
	a = m.M
	if !(0 <= DC) {
		f = D
		g = 0
		h = k
		goto b
	}
	kq = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[53])))
	DE = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[54])))
	DF = m.Env.PyDict_SetItem(m, k, DD, DE)
	a = m.M
	if !(0 <= DF) {
		f = D
		g = 0
		h = k
		goto b
	}
	kr = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[144])))
	DH = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[145])))
	DI = m.Env.PyDict_SetItem(m, k, DG, DH)
	a = m.M
	if !(0 <= DI) {
		f = D
		g = 0
		h = k
		goto b
	}
	ks = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[55])))
	DK = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[56])))
	DL = m.Env.PyDict_SetItem(m, k, DJ, DK)
	a = m.M
	if !(0 <= DL) {
		f = D
		g = 0
		h = k
		goto b
	}
	kt = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[57])))
	DN = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[58])))
	DO = m.Env.PyDict_SetItem(m, k, DM, DN)
	a = m.M
	if !(0 <= DO) {
		f = D
		g = 0
		h = k
		goto b
	}
	ku = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[59])))
	DQ = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[60])))
	DR = m.Env.PyDict_SetItem(m, k, DP, DQ)
	a = m.M
	if !(0 <= DR) {
		f = D
		g = 0
		h = k
		goto b
	}
	kv = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[61])))
	DT = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[62])))
	DU = m.Env.PyDict_SetItem(m, k, DS, DT)
	a = m.M
	if !(0 <= DU) {
		f = D
		g = 0
		h = k
		goto b
	}
	kw = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[63])))
	DW = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[133])))
	DX = m.Env.PyDict_SetItem(m, k, DV, DW)
	a = m.M
	if !(0 <= DX) {
		f = D
		g = 0
		h = k
		goto b
	}
	kx = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[65])))
	DZ = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[66])))
	D0 = m.Env.PyDict_SetItem(m, k, DY, DZ)
	a = m.M
	if !(0 <= D0) {
		f = D
		g = 0
		h = k
		goto b
	}
	ky = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[67])))
	D2 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[134])))
	D3 = m.Env.PyDict_SetItem(m, k, D1, D2)
	a = m.M
	if !(0 <= D3) {
		f = D
		g = 0
		h = k
		goto b
	}
	kz = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[69])))
	D5 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[135])))
	D6 = m.Env.PyDict_SetItem(m, k, D4, D5)
	a = m.M
	if !(0 <= D6) {
		f = D
		g = 0
		h = k
		goto b
	}
	kA = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[71])))
	D8 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[136])))
	D9 = m.Env.PyDict_SetItem(m, k, D7, D8)
	a = m.M
	if !(0 <= D9) {
		f = D
		g = 0
		h = k
		goto b
	}
	kB = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[73])))
	Eb = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[137])))
	Ec = m.Env.PyDict_SetItem(m, k, Ea, Eb)
	a = m.M
	if !(0 <= Ec) {
		f = D
		g = 0
		h = k
		goto b
	}
	kC = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[75])))
	Ee = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[76])))
	Ef = m.Env.PyDict_SetItem(m, k, Ed, Ee)
	a = m.M
	if !(0 <= Ef) {
		f = D
		g = 0
		h = k
		goto b
	}
	kD = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[77])))
	Eh = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[78])))
	Ei = m.Env.PyDict_SetItem(m, k, Eg, Eh)
	a = m.M
	if !(0 <= Ei) {
		f = D
		g = 0
		h = k
		goto b
	}
	kE = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[79])))
	Ek = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[80])))
	El = m.Env.PyDict_SetItem(m, k, Ej, Ek)
	a = m.M
	if !(0 <= El) {
		f = D
		g = 0
		h = k
		goto b
	}
	kF = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[81])))
	En = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[82])))
	Eo = m.Env.PyDict_SetItem(m, k, Em, En)
	a = m.M
	if !(0 <= Eo) {
		f = D
		g = 0
		h = k
		goto b
	}
	kG = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[83])))
	Eq = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[84])))
	Er = m.Env.PyDict_SetItem(m, k, Ep, Eq)
	a = m.M
	if !(0 <= Er) {
		f = D
		g = 0
		h = k
		goto b
	}
	kH = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[85])))
	Et = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[86])))
	Eu = m.Env.PyDict_SetItem(m, k, Es, Et)
	a = m.M
	if !(0 <= Eu) {
		f = D
		g = 0
		h = k
		goto b
	}
	kI = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[87])))
	Ew = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[124])))
	Ex = m.Env.PyDict_SetItem(m, k, Ev, Ew)
	a = m.M
	if !(0 <= Ex) {
		f = D
		g = 0
		h = k
		goto b
	}
	kJ = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[89])))
	Ez = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[90])))
	EA = m.Env.PyDict_SetItem(m, k, Ey, Ez)
	a = m.M
	if !(0 <= EA) {
		f = D
		g = 0
		h = k
		goto b
	}
	kK = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[91])))
	EC = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[92])))
	ED = m.Env.PyDict_SetItem(m, k, EB, EC)
	a = m.M
	if !(0 <= ED) {
		f = D
		g = 0
		h = k
		goto b
	}
	kL = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[93])))
	EF = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[94])))
	EG = m.Env.PyDict_SetItem(m, k, EE, EF)
	a = m.M
	if !(0 <= EG) {
		f = D
		g = 0
		h = k
		goto b
	}
	kM = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[95])))
	EI = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[96])))
	EJ = m.Env.PyDict_SetItem(m, k, EH, EI)
	a = m.M
	if !(0 <= EJ) {
		f = D
		g = 0
		h = k
		goto b
	}
	kN = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[97])))
	EL = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[98])))
	EM = m.Env.PyDict_SetItem(m, k, EK, EL)
	a = m.M
	if !(0 <= EM) {
		f = D
		g = 0
		h = k
		goto b
	}
	kO = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[99])))
	EO = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[100])))
	EP = m.Env.PyDict_SetItem(m, k, EN, EO)
	a = m.M
	if !(0 <= EP) {
		f = D
		g = 0
		h = k
		goto b
	}
	kP = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[101])))
	ER = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[102])))
	ES = m.Env.PyDict_SetItem(m, k, EQ, ER)
	a = m.M
	if !(0 <= ES) {
		f = D
		g = 0
		h = k
		goto b
	}
	kQ = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[103])))
	EU = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[104])))
	EV = m.Env.PyDict_SetItem(m, k, ET, EU)
	a = m.M
	if !(0 <= EV) {
		f = D
		g = 0
		h = k
		goto b
	}
	kR = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[105])))
	EX = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[106])))
	EY = m.Env.PyDict_SetItem(m, k, EW, EX)
	a = m.M
	if !(0 <= EY) {
		f = D
		g = 0
		h = k
		goto b
	}
	kS = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[49])))
	E0 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[107])))
	E1 = m.Env.PyDict_SetItem(m, k, EZ, E0)
	a = m.M
	if !(0 <= E1) {
		f = D
		g = 0
		h = k
		goto b
	}
	kT = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[108])))
	E3 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[109])))
	E4 = m.Env.PyDict_SetItem(m, k, E2, E3)
	a = m.M
	if !(0 <= E4) {
		f = D
		g = 0
		h = k
		goto b
	}
	kU = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[110])))
	E6 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[111])))
	E7 = m.Env.PyDict_SetItem(m, k, E5, E6)
	a = m.M
	if !(0 <= E7) {
		f = D
		g = 0
		h = k
		goto b
	}
	kV = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[112])))
	E9 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[34])))
	Fa = m.Env.PyDict_SetItem(m, k, E8, E9)
	a = m.M
	if !(0 <= Fa) {
		f = D
		g = 0
		h = k
		goto b
	}
	aU = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[148])))
	Fc = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[114])))
	Fd = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[3])))
	Fe = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[149])))
	u = Fn3015(m, aU+677872, Fb, Fc, Fd, Fe)
	a = m.M
	if u == 0 {
		f = D
		g = 0
		h = k
		goto b
	}
	Ff = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	L = 0
	Fg = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[129])))
	kW = m.Env.PyObject_CallObject(m, Fh, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = kW
	kX = 1731
	if kW == L {
		b = u
		c = kX
		d = L
		e = k
		goto a
	}
	Fi = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[39])))
	kY = Fn3016(m, Fj)
	a = m.M
	if kY == 0 {
		b = u
		c = 1739
		d = L
		e = k
		goto a
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Fk)+8)) = kY
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[41])))
	kZ = Fn3016(m, Fm)
	a = m.M
	if kZ == 0 {
		b = u
		c = 1751
		d = L
		e = k
		goto a
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Fn)+12)) = kZ
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[41])))
	k0 = Fn3016(m, Fp)
	a = m.M
	if k0 == 0 {
		b = u
		c = 1772
		d = L
		e = k
		goto a
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Fq)+16)) = k0
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[41])))
	k1 = Fn3016(m, Fs)
	a = m.M
	if k1 == 0 {
		b = u
		c = 1780
		d = L
		e = k
		goto a
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Ft)+20)) = k1
	Fu = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[41])))
	k2 = Fn3016(m, Fv)
	a = m.M
	if k2 == 0 {
		b = u
		c = 1789
		d = L
		e = k
		goto a
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Fw)+24)) = k2
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[41])))
	k3 = Fn3016(m, Fy)
	a = m.M
	if k3 == 0 {
		b = u
		c = 1799
		d = L
		e = k
		goto a
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Fz)+28)) = k3
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[41])))
	k4 = Fn3016(m, FB)
	a = m.M
	if k4 == 0 {
		b = u
		c = 1807
		d = L
		e = k
		goto a
	}
	FC = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FC)+32)) = k4
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[41])))
	k5 = Fn3016(m, FE)
	a = m.M
	if k5 == 0 {
		b = u
		c = 1815
		d = L
		e = k
		goto a
	}
	FF = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FF)+36)) = k5
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[41])))
	k6 = Fn3016(m, FH)
	a = m.M
	if k6 == 0 {
		b = u
		c = 1893
		d = L
		e = k
		goto a
	}
	FI = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FI)+40)) = k6
	FJ = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[41])))
	k7 = Fn3016(m, FK)
	a = m.M
	if k7 == 0 {
		b = u
		c = 1901
		d = L
		e = k
		goto a
	}
	FL = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FL)+44)) = k7
	FM = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[41])))
	k8 = Fn3016(m, FN)
	a = m.M
	if k8 == 0 {
		b = u
		c = 1909
		d = L
		e = k
		goto a
	}
	FO = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FO)+48)) = k8
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[41])))
	k9 = Fn3016(m, FQ)
	a = m.M
	if k9 == 0 {
		b = u
		c = 1918
		d = L
		e = k
		goto a
	}
	FR = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FR)+52)) = k9
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[41])))
	la = Fn3016(m, FT)
	a = m.M
	if la == 0 {
		b = u
		c = 1927
		d = L
		e = k
		goto a
	}
	FU = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FU)+56)) = la
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[41])))
	lb = Fn3016(m, FW)
	a = m.M
	if lb == 0 {
		b = u
		c = 1935
		d = L
		e = k
		goto a
	}
	FX = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(FX)+60)) = lb
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[41])))
	lc = Fn3016(m, FZ)
	a = m.M
	if lc == 0 {
		b = u
		c = 1943
		d = L
		e = k
		goto a
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(F0)+64)) = lc
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[41])))
	ld = Fn3016(m, F2)
	a = m.M
	if ld == 0 {
		b = u
		c = 1951
		d = L
		e = k
		goto a
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(F3)+68)) = ld
	F4 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[41])))
	le = Fn3016(m, F5)
	a = m.M
	if le == 0 {
		b = u
		c = 1959
		d = L
		e = k
		goto a
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(F6)+72)) = le
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[41])))
	lf = Fn3016(m, F8)
	a = m.M
	if lf == 0 {
		b = u
		c = 1970
		d = L
		e = k
		goto a
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(F9)+76)) = lf
	Ga = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[41])))
	lg = Fn3016(m, Gb)
	a = m.M
	if lg == 0 {
		b = u
		c = 1977
		d = L
		e = k
		goto a
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Gc)+80)) = lg
	Gd = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[41])))
	lh = Fn3016(m, Ge)
	a = m.M
	if lh == 0 {
		b = u
		c = 2004
		d = L
		e = k
		goto a
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Gf)+84)) = lh
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[41])))
	li = Fn3016(m, Gh)
	a = m.M
	if li == 0 {
		b = u
		c = 2023
		d = L
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = k
	Gi = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(Gi)+88)) = li
	Gj = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = Gj + 1577
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV + 1
	if aV == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	lj = 0
	lk = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[3])))
	Gl = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[148])))
	Gm = m.Env.PyDict_SetItem(m, Gk, Gl, u)
	a = m.M
	if !(lj <= Gm) {
		b = u
		c = kX
		d = 0
		e = lj
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ll {
		goto aa
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lm
	if lm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	l = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if l == 0 {
		x = Y
		y = 2061
		goto c
	}
	ln = 0
	E = 2061
	lo = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[51])))
	Go = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[130])))
	Gp = m.Env.PyDict_SetItem(m, l, Gn, Go)
	a = m.M
	if !(ln <= Gp) {
		b = l
		c = E
		d = ln
		e = 0
		goto a
	}
	lp = 0
	lq = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[53])))
	Gr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[54])))
	Gs = m.Env.PyDict_SetItem(m, l, Gq, Gr)
	a = m.M
	if !(lp <= Gs) {
		b = l
		c = E
		d = lp
		e = 0
		goto a
	}
	lr = 0
	ls = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[144])))
	Gu = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[145])))
	Gv = m.Env.PyDict_SetItem(m, l, Gt, Gu)
	a = m.M
	if !(lr <= Gv) {
		b = l
		c = E
		d = lr
		e = 0
		goto a
	}
	lt = 0
	lu = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[55])))
	Gx = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[56])))
	Gy = m.Env.PyDict_SetItem(m, l, Gw, Gx)
	a = m.M
	if !(lt <= Gy) {
		b = l
		c = E
		d = 0
		e = lt
		goto a
	}
	lv = 0
	lw = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[57])))
	GA = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[58])))
	GB = m.Env.PyDict_SetItem(m, l, Gz, GA)
	a = m.M
	if !(lv <= GB) {
		b = l
		c = E
		d = 0
		e = lv
		goto a
	}
	lx = 0
	ly = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[59])))
	GD = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[60])))
	GE = m.Env.PyDict_SetItem(m, l, GC, GD)
	a = m.M
	if !(lx <= GE) {
		b = l
		c = E
		d = 0
		e = lx
		goto a
	}
	lz = 0
	lA = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[61])))
	GG = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[62])))
	GH = m.Env.PyDict_SetItem(m, l, GF, GG)
	a = m.M
	if !(lz <= GH) {
		b = l
		c = E
		d = 0
		e = lz
		goto a
	}
	lB = 0
	lC = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[63])))
	GJ = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[133])))
	GK = m.Env.PyDict_SetItem(m, l, GI, GJ)
	a = m.M
	if !(lB <= GK) {
		b = l
		c = E
		d = 0
		e = lB
		goto a
	}
	lD = 0
	lE = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[65])))
	GM = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[66])))
	GN = m.Env.PyDict_SetItem(m, l, GL, GM)
	a = m.M
	if !(lD <= GN) {
		b = l
		c = E
		d = 0
		e = lD
		goto a
	}
	lF = 0
	lG = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[67])))
	GP = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[134])))
	GQ = m.Env.PyDict_SetItem(m, l, GO, GP)
	a = m.M
	if !(lF <= GQ) {
		b = l
		c = E
		d = 0
		e = lF
		goto a
	}
	lH = 0
	lI = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[69])))
	GS = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[135])))
	GT = m.Env.PyDict_SetItem(m, l, GR, GS)
	a = m.M
	if !(lH <= GT) {
		b = l
		c = E
		d = 0
		e = lH
		goto a
	}
	lJ = 0
	lK = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[71])))
	GV = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[136])))
	GW = m.Env.PyDict_SetItem(m, l, GU, GV)
	a = m.M
	if !(lJ <= GW) {
		b = l
		c = E
		d = 0
		e = lJ
		goto a
	}
	lL = 0
	lM = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[73])))
	GY = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[137])))
	GZ = m.Env.PyDict_SetItem(m, l, GX, GY)
	a = m.M
	if !(lL <= GZ) {
		b = l
		c = E
		d = 0
		e = lL
		goto a
	}
	lN = 0
	lO = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[75])))
	Ha = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[76])))
	Hb = m.Env.PyDict_SetItem(m, l, G4, Ha)
	a = m.M
	if !(lN <= Hb) {
		b = l
		c = E
		d = 0
		e = lN
		goto a
	}
	lP = 0
	lQ = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[77])))
	Hd = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[78])))
	He = m.Env.PyDict_SetItem(m, l, Hc, Hd)
	a = m.M
	if !(lP <= He) {
		b = l
		c = E
		d = 0
		e = lP
		goto a
	}
	lR = 0
	lS = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[79])))
	Hg = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[80])))
	Hh = m.Env.PyDict_SetItem(m, l, Hf, Hg)
	a = m.M
	if !(lR <= Hh) {
		b = l
		c = E
		d = 0
		e = lR
		goto a
	}
	lT = 0
	lU = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[81])))
	Hj = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[82])))
	Hk = m.Env.PyDict_SetItem(m, l, Hi, Hj)
	a = m.M
	if !(lT <= Hk) {
		b = l
		c = E
		d = 0
		e = lT
		goto a
	}
	lV = 0
	lW = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[83])))
	Hm = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[84])))
	Hn = m.Env.PyDict_SetItem(m, l, Hl, Hm)
	a = m.M
	if !(lV <= Hn) {
		b = l
		c = E
		d = 0
		e = lV
		goto a
	}
	lX = 0
	lY = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[85])))
	Hp = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[86])))
	Hq = m.Env.PyDict_SetItem(m, l, Ho, Hp)
	a = m.M
	if !(lX <= Hq) {
		b = l
		c = E
		d = 0
		e = lX
		goto a
	}
	lZ = 0
	l1 = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[87])))
	Hs = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[124])))
	Ht = m.Env.PyDict_SetItem(m, l, Hr, Hs)
	a = m.M
	if !(lZ <= Ht) {
		b = l
		c = E
		d = 0
		e = lZ
		goto a
	}
	l2 = 0
	l3 = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[89])))
	Hv = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[90])))
	Hw = m.Env.PyDict_SetItem(m, l, Hu, Hv)
	a = m.M
	if !(l2 <= Hw) {
		b = l
		c = E
		d = 0
		e = l2
		goto a
	}
	l4 = 0
	l5 = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[91])))
	Hy = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[92])))
	Hz = m.Env.PyDict_SetItem(m, l, Hx, Hy)
	a = m.M
	if !(l4 <= Hz) {
		b = l
		c = E
		d = 0
		e = l4
		goto a
	}
	l6 = 0
	l7 = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[93])))
	HB = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[94])))
	HC = m.Env.PyDict_SetItem(m, l, HA, HB)
	a = m.M
	if !(l6 <= HC) {
		b = l
		c = E
		d = 0
		e = l6
		goto a
	}
	l8 = 0
	l9 = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[95])))
	HE = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[96])))
	HF = m.Env.PyDict_SetItem(m, l, HD, HE)
	a = m.M
	if !(l8 <= HF) {
		b = l
		c = E
		d = 0
		e = l8
		goto a
	}
	ma = 0
	mb = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[97])))
	HH = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[98])))
	HI = m.Env.PyDict_SetItem(m, l, HG, HH)
	a = m.M
	if !(ma <= HI) {
		b = l
		c = E
		d = 0
		e = ma
		goto a
	}
	mc = 0
	md = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[99])))
	HK = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[100])))
	HL = m.Env.PyDict_SetItem(m, l, HJ, HK)
	a = m.M
	if !(mc <= HL) {
		b = l
		c = E
		d = 0
		e = mc
		goto a
	}
	me = 0
	mf = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[101])))
	HN = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[102])))
	HO = m.Env.PyDict_SetItem(m, l, HM, HN)
	a = m.M
	if !(me <= HO) {
		b = l
		c = E
		d = 0
		e = me
		goto a
	}
	mg = 0
	mh = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[103])))
	HQ = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[104])))
	HR = m.Env.PyDict_SetItem(m, l, HP, HQ)
	a = m.M
	if !(mg <= HR) {
		b = l
		c = E
		d = 0
		e = mg
		goto a
	}
	mi = 0
	mj = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[105])))
	HT = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[106])))
	HU = m.Env.PyDict_SetItem(m, l, HS, HT)
	a = m.M
	if !(mi <= HU) {
		b = l
		c = E
		d = 0
		e = mi
		goto a
	}
	mk = 0
	ml = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[49])))
	HW = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[107])))
	HX = m.Env.PyDict_SetItem(m, l, HV, HW)
	a = m.M
	if !(mk <= HX) {
		b = l
		c = E
		d = 0
		e = mk
		goto a
	}
	mm = 0
	mn = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[108])))
	HZ = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[109])))
	H0 = m.Env.PyDict_SetItem(m, l, HY, HZ)
	a = m.M
	if !(mm <= H0) {
		b = l
		c = E
		d = 0
		e = mm
		goto a
	}
	mo = 0
	mp = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[110])))
	H2 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[111])))
	H3 = m.Env.PyDict_SetItem(m, l, H1, H2)
	a = m.M
	if !(mo <= H3) {
		b = l
		c = E
		d = 0
		e = mo
		goto a
	}
	mq = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[112])))
	H5 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[34])))
	H6 = m.Env.PyDict_SetItem(m, l, H4, H5)
	a = m.M
	if H6 < 0 {
		goto ab
	}
	aW = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[150])))
	H8 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[114])))
	H9 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[3])))
	Ia = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[151])))
	v = Fn3015(m, aW+677888, H7, H8, H9, Ia)
	a = m.M
	if v == 0 {
		goto ab
	}
	Ib = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	N = 0
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[129])))
	mr = m.Env.PyObject_CallObject(m, Id, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = mr
	if mr == N {
		b = l
		c = E
		d = N
		e = v
		goto a
	}
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[39])))
	ms = Fn3016(m, If)
	a = m.M
	if ms != 0 {
		goto aO
	}
	b = l
	c = 2069
	d = N
	e = v
	goto a
ab:
	ns = 0
	b = l
	c = E
	d = ns
	e = ns
	goto a
aO:
	Ig = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Ig)+8)) = ms
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[41])))
	mt = Fn3016(m, Ii)
	a = m.M
	if mt == 0 {
		b = l
		c = 2081
		d = N
		e = v
		goto a
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Ij)+12)) = mt
	Ik = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[41])))
	mu = Fn3016(m, Il)
	a = m.M
	if mu == 0 {
		b = l
		c = 2102
		d = N
		e = v
		goto a
	}
	Im = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Im)+16)) = mu
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[41])))
	mv = Fn3016(m, Io)
	a = m.M
	if mv == 0 {
		b = l
		c = 2110
		d = N
		e = v
		goto a
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Ip)+20)) = mv
	Iq = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[41])))
	mw = Fn3016(m, Ir)
	a = m.M
	if mw == 0 {
		b = l
		c = 2119
		d = N
		e = v
		goto a
	}
	Is = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Is)+24)) = mw
	It = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[41])))
	mx = Fn3016(m, Iu)
	a = m.M
	if mx == 0 {
		b = l
		c = 2129
		d = N
		e = v
		goto a
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Iv)+28)) = mx
	Iw = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[41])))
	my = Fn3016(m, Ix)
	a = m.M
	if my == 0 {
		b = l
		c = 2137
		d = N
		e = v
		goto a
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Iy)+32)) = my
	Iz = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[41])))
	mz = Fn3016(m, IA)
	a = m.M
	if mz == 0 {
		b = l
		c = 2145
		d = N
		e = v
		goto a
	}
	IB = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IB)+36)) = mz
	IC = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[41])))
	mA = Fn3016(m, ID)
	a = m.M
	if mA == 0 {
		b = l
		c = 2223
		d = N
		e = v
		goto a
	}
	IE = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IE)+40)) = mA
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[41])))
	mB = Fn3016(m, IG)
	a = m.M
	if mB == 0 {
		b = l
		c = 2231
		d = N
		e = v
		goto a
	}
	IH = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IH)+44)) = mB
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[41])))
	mC = Fn3016(m, IJ)
	a = m.M
	if mC == 0 {
		b = l
		c = 2239
		d = N
		e = v
		goto a
	}
	IK = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IK)+48)) = mC
	IL = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[41])))
	mD = Fn3016(m, IM)
	a = m.M
	if mD == 0 {
		b = l
		c = 2248
		d = N
		e = v
		goto a
	}
	IN = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IN)+52)) = mD
	IO = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[41])))
	mE = Fn3016(m, IP)
	a = m.M
	if mE == 0 {
		b = l
		c = 2257
		d = N
		e = v
		goto a
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IQ)+56)) = mE
	IR = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[41])))
	mF = Fn3016(m, IS)
	a = m.M
	if mF == 0 {
		b = l
		c = 2265
		d = N
		e = v
		goto a
	}
	IT = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IT)+60)) = mF
	IU = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[41])))
	mG = Fn3016(m, IV)
	a = m.M
	if mG == 0 {
		b = l
		c = 2273
		d = N
		e = v
		goto a
	}
	IW = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IW)+64)) = mG
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[41])))
	mH = Fn3016(m, IY)
	a = m.M
	if mH == 0 {
		b = l
		c = 2281
		d = N
		e = v
		goto a
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(IZ)+68)) = mH
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[41])))
	mI = Fn3016(m, I1)
	a = m.M
	if mI == 0 {
		b = l
		c = 2289
		d = N
		e = v
		goto a
	}
	I2 = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(I2)+72)) = mI
	I3 = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[41])))
	mJ = Fn3016(m, I4)
	a = m.M
	if mJ == 0 {
		b = l
		c = 2300
		d = N
		e = v
		goto a
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(I5)+76)) = mJ
	I6 = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[41])))
	mK = Fn3016(m, I7)
	a = m.M
	if mK == 0 {
		b = l
		c = 2307
		d = N
		e = v
		goto a
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(I8)+80)) = mK
	I9 = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[41])))
	mL = Fn3016(m, Ja)
	a = m.M
	if mL == 0 {
		b = l
		c = 2334
		d = N
		e = v
		goto a
	}
	Jb = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Jb)+84)) = mL
	Jc = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[41])))
	mM = Fn3016(m, Jd)
	a = m.M
	if mM == 0 {
		b = l
		c = 2353
		d = N
		e = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = l
	Je = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(Je)+88)) = mM
	Jf = m.G2
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = Jf + 1578
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aX + 1
	if aX == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	mN = 0
	mO = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[3])))
	Jh = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[150])))
	Ji = m.Env.PyDict_SetItem(m, Jg, Jh, v)
	a = m.M
	if !(mN <= Ji) {
		f = 2061
		g = mN
		h = v
		goto b
	}
	mP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < mP {
		goto ac
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mQ
	if mQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		x = Y
		y = 2391
		goto c
	}
	bb = 2391
	Jj = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[152])))
	Jl = m.G12
	Jm = m.Env.PyDict_SetItem(m, P, Jk, Jl)
	a = m.M
	if !(0 <= Jm) {
		f = bb
		g = 0
		h = P
		goto b
	}
	Jn = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[153])))
	Jp = m.G5
	Jq = m.Env.PyDict_SetItem(m, P, Jo, Jp)
	a = m.M
	if !(0 <= Jq) {
		f = bb
		g = 0
		h = P
		goto b
	}
	Jr = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[154])))
	Jt = m.G5
	Ju = m.Env.PyDict_SetItem(m, P, Js, Jt)
	a = m.M
	if !(0 <= Ju) {
		f = bb
		g = 0
		h = P
		goto b
	}
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		f = bb
		g = 0
		h = P
		goto b
	}
	aF = 2391
	mR = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[155])))
	Jw = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[156])))
	Jx = m.Env.PyDict_SetItem(m, Q, Jv, Jw)
	a = m.M
	if !(0 <= Jx) {
		b = Q
		c = aF
		d = 0
		e = P
		goto a
	}
	mS = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[152])))
	Jz = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[157])))
	JA = m.Env.PyDict_SetItem(m, Q, Jy, Jz)
	a = m.M
	if !(0 <= JA) {
		b = Q
		c = aF
		d = 0
		e = P
		goto a
	}
	mT = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[153])))
	JC = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[158])))
	JD = m.Env.PyDict_SetItem(m, Q, JB, JC)
	a = m.M
	if !(0 <= JD) {
		b = Q
		c = aF
		d = 0
		e = P
		goto a
	}
	mU = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[154])))
	JF = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[159])))
	JG = m.Env.PyDict_SetItem(m, Q, JE, JF)
	a = m.M
	if !(0 <= JG) {
		b = Q
		c = aF
		d = 0
		e = P
		goto a
	}
	mV = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[112])))
	JI = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[34])))
	JJ = m.Env.PyDict_SetItem(m, Q, JH, JI)
	a = m.M
	if !(0 <= JJ) {
		b = Q
		c = aF
		d = 0
		e = P
		goto a
	}
	aY = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[160])))
	JL = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[114])))
	JM = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[3])))
	JN = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[161])))
	aa = Fn3015(m, aY+677904, JK, JL, JM, JN)
	a = m.M
	if aa == 0 {
		b = Q
		c = aF
		d = 0
		e = P
		goto a
	}
	JO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	JP = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = bH
	mW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < mW {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = mW + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = P
	mX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = mX + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = Q
	mY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = mY + 1
aR:
	mZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mZ {
		goto ad
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = m0
	if m0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ad:
	m1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < m1 {
		goto ae
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = m2
	if m2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	m3 = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[3])))
	JR = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[160])))
	JS = m.Env.PyDict_SetItem(m, JQ, JR, aa)
	a = m.M
	if !(0 <= JS) {
		al = 2391
		am = aa
		goto h
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m4 {
		goto af
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = m5
	if m5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
af:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		x = Y
		y = 2522
		goto c
	}
	bI = 2522
	JT = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[163])))
	JV = m.G5
	JW = m.Env.PyDict_SetItem(m, R, JU, JV)
	a = m.M
	if JW < 0 {
		al = bI
		am = R
		goto h
	}
	JX = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[152])))
	JZ = m.G12
	J0 = m.Env.PyDict_SetItem(m, R, JY, JZ)
	a = m.M
	if J0 < 0 {
		al = bI
		am = R
		goto h
	}
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		al = bI
		am = R
		goto h
	}
	m6 = 0
	bc = 2522
	m7 = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[155])))
	J2 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[156])))
	J3 = m.Env.PyDict_SetItem(m, S, J1, J2)
	a = m.M
	if !(m6 <= J3) {
		b = S
		c = bc
		d = R
		e = m6
		goto a
	}
	m8 = 0
	m9 = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[163])))
	J5 = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[164])))
	J6 = m.Env.PyDict_SetItem(m, S, J4, J5)
	a = m.M
	if !(m8 <= J6) {
		b = S
		c = bc
		d = R
		e = m8
		goto a
	}
	na = 0
	nb = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[152])))
	J8 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[165])))
	J9 = m.Env.PyDict_SetItem(m, S, J7, J8)
	a = m.M
	if !(na <= J9) {
		b = S
		c = bc
		d = R
		e = na
		goto a
	}
	nc = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[112])))
	Kb = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[34])))
	Kc = m.Env.PyDict_SetItem(m, S, Ka, Kb)
	a = m.M
	if Kc < 0 {
		goto ag
	}
	aZ = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[166])))
	Ke = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[114])))
	Kf = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3])))
	Kg = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[167])))
	ab = Fn3015(m, aZ+677920, Kd, Ke, Kf, Kg)
	a = m.M
	if ab == 0 {
		goto ag
	}
	Kh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	Ki = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = bJ
	nd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < nd {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = nd + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = R
	ne = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ne {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ne + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = S
	nf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nf {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = nf + 1
aU:
	ng = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ng {
		goto ah
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = nh
	if nh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	ni = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ni {
		goto ai
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = nj
	if nj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	nk = 0
	nl = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[3])))
	Kk = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[166])))
	Kl = m.Env.PyDict_SetItem(m, Kj, Kk, ab)
	a = m.M
	if nk <= Kl {
		goto aV
	}
	f = 2522
	g = nk
	h = ab
	goto b
ag:
	b = S
	c = bc
	d = R
	e = 0
	goto a
aV:
	nm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nm {
		goto aj
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nn
	if nn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		goto e
	}
	no = 0
	np = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[3])))
	Kn = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[168])))
	Ko = m.Env.PyDict_SetItem(m, Km, Kn, aG)
	a = m.M
	if !(no <= Ko) {
		f = 1
		g = no
		h = aG
		goto b
	}
	nq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nq {
		goto f
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nr
	if nr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto f
ao:
	Kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Kw != 0 {
		goto f
	}
	Kx = m.G1
	Ky = m.G3
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)))
	m.Env.PyErr_SetString(m, Kz, Kx+17978)
	a = m.M
	goto f
aq:
	nJ = 0
	goto ar
}
func Fn4677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, jw, b, e, jx, jy, dj, jz, jA, jB, dk, jC, cf, jD, aA, dl int32
	var dm, jE, jF, jG, dn, do, H, dp, dq, h, dr, ds, jH, jI, jJ, f int32
	var jK, dt, jL, du, dv, dw, dx, jM, dy, dz, jN, jO, dA, jP, dB, dC int32
	var jQ, jR, dD, dE, jS, dF, jT, dG, jU, dH, jV, jW, jX, jY, jZ, j0 int32
	var j1, j2, j3, j4, r, j5, cg, bq, dI, br, dJ, j6, ch, j7, aB, dK int32
	var dL, j8, j9, ka, dM, kb, kc, kd, ke, kf, s, kg, dN, kh, dO, ki int32
	var kj, t, ci, dP, dQ, kk, kl, cj, ck, dR, dS, dT, dU, aC, aa, dV int32
	var dW, cl, p, dX, dY, dZ, d0, d1, d2, d3, km, kn, u, d4, cm, d5 int32
	var d6, d7, d8, ko, cn, kp, aD, d9, ea, kq, kr, ks, eb, S, kt, ku int32
	var ec, ed, ee, ef, eg, eh, kv, co, kw, aE, ei, ej, kx, ky, kz, ek int32
	var i, ab, k, aF, kA, kB, kC, kD, el, kE, cp, kF, aG, em, en, kG int32
	var kH, kI, eo, v, kJ, ep, kK, eq, kL, kM, w, er, es, kN, kO, cq int32
	var cr, et, eu, ev, ew, aH, ac, ex, ey, cs, ad, ez, eA, eB, eC, eD int32
	var kP, kQ, kR, eE, eF, eG, eH, kS, ct, kT, aI, eI, eJ, kU, kV, kW int32
	var eK, x, kX, eL, kY, eM, kZ, k0, y, eN, eO, eP, k1, k2, cu, cv int32
	var eQ, eR, eS, eT, ae, T, eU, eV, k3, k4, k5, U, eW, aJ, eX, eY int32
	var eZ, e0, e1, e2, bs, k6, k7, cw, cx, e3, e4, e5, e6, aK, e7, e8 int32
	var cy, k8, k9, la, bt, e9, fa, fb, fc, fd, fe, ff, fg, lb, fh, cz int32
	var lc, g, fi, ld, le, fj, fk, bu, fl, lf, fm, cA, fn, fo, aL, lg int32
	var lh, li, lj, cB, fp, fq, lk, ll, lm, bv, fr, cC, fs, cD, ft, fu int32
	var aM, aN, fv, fw, l, fx, fy, ln, cE, I, aO, fz, lo, lp, fA, fB int32
	var fC, fD, fE, aP, aQ, fF, lq, cF, lr, aR, fG, fH, ls, lt, lu, fI int32
	var z, lv, fJ, lw, fK, lx, ly, A, fL, fM, lz, lA, cG, cH, fN, fO int32
	var fP, fQ, af, aS, fR, fS, lB, lC, fT, bw, fU, fV, fW, fX, fY, fZ int32
	var ag, f0, f1, lD, lE, J, f2, f3, f4, f5, f6, lF, lG, lH, K, lI int32
	var f7, lJ, f8, lK, lL, n, f9, ga, gb, cI, gc, lM, lN, gd, lO, lP int32
	var lQ, L, ge, bx, gf, gg, lR, gh, lS, ah, gi, by, gj, gk, lT, gl int32
	var lU, aT, lV, lW, cJ, cK, gm, gn, gp, gq, gr, gs, cL, aU, aV, gt int32
	var gu, gv, gw, gx, gy, gz, gA, bz, gB, gC, gD, ai, gE, gF, lX, lY int32
	var N, gG, gH, gI, gJ, gK, lZ, aW, l3, l4, O, l5, l6, cM, cN, gL int32
	var gM, gN, gO, aX, cO, gP, gQ, l7, aY, gR, gS, gT, gU, gV, aj, gW int32
	var gX, l8, l9, P, gY, gZ, g0, g1, g2, ma, mb, mc, Q, md, g3, me int32
	var g4, mf, mg, q, g5, g6, cP, g7, mh, mi, g8, mj, mk, ml, ak, mm int32
	var mn, cQ, cR, g9, ha, hb, hc, aZ, cS, hd, he, mo, a0, hf, hg, hh int32
	var hi, mp, hj, mq, hk, mr, ms, j, hl, cT, hm, mt, mu, hn, mv, mw int32
	var mx, V, ho, hp, a1, hq, hr, my, mz, bA, hs, ht, hu, hv, hw, hx int32
	var hy, hz, mA, cU, hA, mB, hB, a2, mC, mD, mE, mF, hC, hD, mG, mH int32
	var R, mI, hE, mJ, hF, mK, mL, B, hG, hH, mM, mN, cV, cW, hI, hJ int32
	var hK, hL, hM, a3, hN, cX, mO, hO, hP, hQ, hR, hS, hT, cY, mP, hU int32
	var hV, hW, cZ, hX, hY, hZ, c0, mQ, h0, h1, mR, mS, mT, bB, h2, c1 int32
	var c2, c3, al, am, an, ao, o, bC, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, C, c4, mU, ic, id, c5, ie, a4, ig, c6, ih, D, E, c7, ii int32
	var mV, c8, mW, a5, ij, ik, mX, mY, mZ, il, F, m0, im, m1, in, m2 int32
	var m3, G, io, ip, m4, m5, c9, da, iq, ir, is, it, a6, ap, iu, iv int32
	var m6, m7, iw, bD, ix, iy, iz, iA, iB, iC, iD, bE, iE, iF, iG, iH int32
	var iI, iJ, aq, bF, bG, m8, m9, bH, iK, iL, iM, iN, bI, iO, iP, iQ int32
	var iR, bJ, iS, iT, iU, iV, iW, iX, bK, iY, iZ, i0, bL, i1, i2, i3 int32
	var bM, i4, i5, a7, db, dc, dd, i6, bN, bO, bP, bQ, bR, i7, i8, i9 int32
	var ja, jb, jc, bS, bT, bU, bV, bW, bX, bY, jd, je, jf, de, bZ, df int32
	var jg, jh, dg, dh, di, ar, b0, b1, b2, b3, ji, jj, as, at, au, av int32
	var aw, ax, ay, a8, a9, ba, bb, bc, bd, be, jk, jl, bf, bg, bh, bi int32
	var bj, bk, b4, b5, b6, b7, b8, b9, jm, jn, bl, bm, bn, bo, bp, ca int32
	var cb, cc, cd, ce, jo, jp, W, X, Y, Z, jq, jr, js, jt, c, d int32
	var na, ju, nb, jv int32
	_, _, _, _, _, _ = j3, kf, lj, lm, mT, m9
	az = 0
	jw = m.G0
	b = jw - 128
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jx {
	case 0:
		goto bz
	case 1:
		goto bA
	default:
		jv = az
	}
bB:
	m.G0 = b + 128
	return jv
X:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jv = nb
	goto bB
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4481(m, l0)
	a = m.M
	goto X
a:
	na = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if na == 0 {
		goto d
	}
	ju = m.G1
	Fn4648(m)
	a = m.M
	Fn4470(m, ju+40731, d, ju+1187)
	a = m.M
	goto d
e:
	if Y == 0 {
		goto o
	}
	jq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jq {
		goto o
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jr
	if jr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	if Z == 0 {
		c = W
		d = X
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < js {
		c = W
		d = X
		goto a
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jt
	if jt != 0 {
		c = W
		d = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	c = W
	d = X
	goto a
Y:
	jo = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jo {
		W = ca
		X = cb
		Y = cc
		Z = cd
		goto e
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jp
	if jp != 0 {
		W = ca
		X = cb
		Y = cc
		Z = cd
		goto e
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	W = ca
	X = cb
	Y = cc
	Z = cd
	goto e
f:
	if bp == 0 {
		W = bl
		X = bm
		Y = bn
		Z = bo
		goto e
	}
	ca = bl
	cb = bm
	cc = bn
	cd = bo
	ce = bp
	goto Y
Z:
	jm = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jm {
		bl = b4
		bm = b6
		bn = b7
		bo = b8
		bp = b9
		goto f
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jn
	if jn != 0 {
		bl = b4
		bm = b6
		bn = b7
		bo = b8
		bp = b9
		goto f
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bl = b4
	bm = b6
	bn = b7
	bo = b8
	bp = b9
	goto f
g:
	if bg == 0 {
		bl = bf
		bm = bh
		bn = bi
		bo = bj
		bp = bk
		goto f
	}
	b4 = bf
	b5 = bg
	b6 = bh
	b7 = bi
	b8 = bj
	b9 = bk
	goto Z
p:
	jk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jk {
		bf = a8
		bg = a9
		bh = ba
		bi = bb
		bj = bc
		bk = bd
		goto g
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jl
	if jl != 0 {
		bf = a8
		bg = a9
		bh = ba
		bi = bb
		bj = bc
		bk = bd
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	bf = a8
	bg = a9
	bh = ba
	bi = bb
	bj = bc
	bk = bd
	goto g
c:
	if ay == 0 {
		bf = as
		bg = at
		bh = au
		bi = av
		bj = aw
		bk = ax
		goto g
	}
	a8 = as
	a9 = at
	ba = au
	bb = av
	bc = aw
	bd = ax
	be = ay
	goto p
h:
	ji = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ji {
		goto aa
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jj
	if jj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	as = l1
	at = 0
	au = b0
	av = b1
	aw = 0
	ax = b2
	ay = b3
	goto c
q:
	di = 0
	ar = dg
	b0 = dh
	b1 = di
	b2 = di
	b3 = di
	goto h
ab:
	jg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jg {
		goto ac
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jh
	if jh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ac:
	if de == 0 {
		c = l1
		d = df
		goto a
	}
	dg = de
	dh = df
	goto q
ad:
	de = 0
	bZ = H
	df = 250
	goto ab
ae:
	de = jf
	bZ = u
	df = 251
	goto ab
af:
	jf = 0
	goto ae
ag:
	jd = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jd {
		as = l1
		at = bT
		au = bU
		av = bV
		aw = bW
		ax = bX
		ay = bY
		goto c
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = je
	if je != 0 {
		as = l1
		at = bT
		au = bU
		av = bV
		aw = bW
		ax = bX
		ay = bY
		goto c
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	as = l1
	at = bT
	au = bU
	av = bV
	aw = bW
	ax = bX
	ay = bY
	goto c
ah:
	bS = i7
	bT = i8
	bU = i9
	bV = ja
	bW = jb
	bX = jc
	bY = 0
	goto ag
i:
	i7 = bN
	i8 = 0
	i9 = bO
	ja = bP
	jb = bQ
	jc = bR
	goto ah
r:
	i6 = 0
	bN = db
	bO = dc
	bP = i6
	bQ = dd
	bR = i6
	goto i
s:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	if al == bC {
		goto t
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h3 {
		goto t
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h4
	if h4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if ao == 0 {
		goto u
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h5 {
		goto u
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = h6
	if h6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	if am == 0 {
		goto v
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < h7 {
		goto v
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h8
	if h8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h9 {
		goto w
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ia
	if ia != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	ib = *(*int32)(unsafe.Add(a, uint32(o)+92))
	C = *(*int32)(unsafe.Add(a, uint32(ib)))
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(ib))) = c4
	if C == c4 {
		goto bC
	}
	mU = m.G5
	if C != mU {
		goto bD
	}
bC:
	if C == 0 {
		goto x
	}
	ic = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ic {
		goto x
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = id
	if id != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	ih = 0
	D = ih
	E = ih
	c7 = c4
bE:
	Fn4633(m, o, b+120, b+116, b+112)
	a = m.M
	ii = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[169])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[174])))
	mW = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, mV, c8, mW)
	a = m.M
	if a5 == 0 {
		goto bF
	}
	ij = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ij {
		F = a5
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ij + 1
	F = a5
ai:
	m0 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[175])))
	m1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	in = *(*int32)(unsafe.Add(a, uint32(m1)+72))
	if in == 0 {
		goto bG
	}
	m2 = m.T0[in].(func(*base.Module, int32, int32) int32)(m, F, im)
	a = m.M
	G = m2
bH:
	if G == 0 {
		iQ = F
		goto aj
	}
	io = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < io {
		goto ak
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ip
	if ip != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	m4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m5 = m.G21
	if m4 == m5 {
		goto bI
	}
	a6 = G
	ap = 0
	iu = -2147483646
	iv = b + 84
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	m6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m7
	iw = 0
	bD = Fn4463(m, a6, iv, iu, iw)
	a = m.M
	if ap == iw {
		goto y
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ix {
		goto y
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iy
	if iy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
y:
	iz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iz {
		goto al
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iA
	if iA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
al:
	if bD == 0 {
		goto z
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iB {
		goto am
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iC
	if iC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
am:
	iD = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = c7
	if bE == 0 {
		goto A
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iE {
		goto A
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iF
	if iF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	if D == 0 {
		goto B
	}
	iG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iG {
		goto B
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iH
	if iH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if E == 0 {
		goto C
	}
	iI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iI {
		goto C
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iJ
	if iJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bG == 0 {
		goto an
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if m8 == aq {
		goto an
	}
	m9 = m.Env.PyException_SetTraceback(m, bG, aq)
	a = m.M
an:
	bH = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = bG
	if bH == 0 {
		goto D
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iK {
		goto D
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iL
	if iL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	if bF == 0 {
		goto E
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iM {
		goto E
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = iN
	if iN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
E:
	bI = 254
	if aq == 0 {
		c = o
		d = bI
		goto a
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iO {
		c = o
		d = bI
		goto a
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iP
	if iP != 0 {
		c = o
		d = bI
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	c = o
	d = bI
	goto a
F:
	al = 0
	am = c1
	an = c2
	ao = c3
	goto s
G:
	fi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ld = m.G31
	if fi == ld {
		goto bK
	}
	le = m.G30
	if fi != le {
		goto bL
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fj != 2 {
		aL = fj
		goto ao
	}
	fk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fl {
		fm = fk
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fl + 1
	lf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fm = lf
bM:
	cA = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(cA)))
	if fn <= 1073741823 {
		cD = cA
		ft = fn
		fu = bu
		goto ap
	}
	aM = cA
	aN = bu
aq:
	fv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fv {
		aP = aM
		aQ = aN
		goto j
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fw
	if fw == 0 {
		fC = g
		fD = aM
		fE = aN
		goto ar
	}
	aP = aM
	aQ = aN
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aQ
	fF = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[169])))
	cF = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[174])))
	lr = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, lq, cF, lr)
	a = m.M
	if aR == 0 {
		goto bN
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fG {
		z = aR
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fG + 1
	z = aR
as:
	lv = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[175])))
	lw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fK == 0 {
		goto bO
	}
	lx = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, z, fJ)
	a = m.M
	A = lx
bP:
	if A != 0 {
		goto bQ
	}
	db = z
	dc = 256
	dd = 0
	goto r
bR:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g = lc
	goto G
bS:
	Fn4491(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto X
at:
	cz = 0
	c1 = cz
	c2 = cz
	c3 = cz
	goto F
H:
	dp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+112))
	if dq == 0 {
		goto bT
	}
	h = m.T0[dq].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if h != 0 {
		goto bU
	}
	Fn4678(m)
	a = m.M
	goto ad
bA:
	if l2 == 0 {
		goto at
	}
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < do {
		g = l2
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = do + 1
	g = l2
	goto G
bz:
	jy = m.G5
	if l2 == jy {
		goto bV
	}
	dj = 249
	if l2 == 0 {
		c = l1
		d = dj
		goto a
	}
	jz = m.G1
	jA = m.G10
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	m.Env.PyErr_SetString(m, jB, jz+56311)
	a = m.M
	c = l1
	d = dj
	goto a
bV:
	dk = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[169])))
	cf = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[170])))
	jD = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jC, cf, jD)
	a = m.M
	if aA == 0 {
		goto bW
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dl {
		H = aA
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl + 1
	H = aA
	goto H
bW:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto au
	}
	jE = m.G15
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, dm, jF)
	a = m.M
	if jG != 0 {
		goto bX
	}
	c = l1
	d = 250
	goto a
au:
	dn = Fn4473(m, cf)
	a = m.M
	if dn != 0 {
		H = dn
		goto H
	}
	c = l1
	d = 250
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
I:
	kg = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[173])))
	kh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if dO == 0 {
		goto bY
	}
	ki = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, s, dN)
	a = m.M
	t = ki
bZ:
	if t != 0 {
		goto b0
	}
	ci = 0
	b4 = l1
	b5 = s
	b6 = 251
	b7 = ci
	b8 = ci
	b9 = ci
	goto Z
bT:
	kb = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = kb
	kc = m.G1
	kd = m.G10
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, kc+32630, b)
	a = m.M
	goto ad
bU:
	dr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dr {
		goto av
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ds
	if ds != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	jH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jI = m.G34
	jJ = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[171])))
	if jH != jI {
		goto b1
	}
	jK = m.G5
	if f == jK {
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(dt) {
		goto b2
	}
	jL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	du = jL * (1 - dt&3)
	if du != 0 {
		goto b3
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	if dv <= 1073741823 {
		goto b4
	}
	br = h
K:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = br
	dJ = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[169])))
	ch = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[172])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, j6, ch, j7)
	a = m.M
	if aB == 0 {
		goto b5
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dK {
		s = aB
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dK + 1
	s = aB
	goto I
aw:
	if 1073741823 < cg {
		br = bq
		goto K
	}
	dI = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dI
	if dI != 0 {
		br = bq
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	br = bq
	goto K
b6:
	j5 = *(*int32)(unsafe.Add(a, uint32(h)))
	cg = j5
	bq = r
	goto aw
ax:
	db = h
	dc = 250
	dd = 0
	goto r
b:
	if r != 0 {
		goto b6
	}
	goto ax
b1:
	j4 = m.Env.PyNumber_And(m, h, f)
	a = m.M
	r = j4
	goto b
J:
	jR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(jR)+48))
	if dD == 0 {
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+52))
	if dE == 0 {
		goto k
	}
	jS = m.G38
	dF = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, h, f)
	a = m.M
	if jS != dF {
		r = dF
		goto b
	}
	jT = m.G38
	dG = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < dG {
		goto k
	}
	jU = m.G38
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = dH
	if dH != 0 {
		goto k
	}
	jV = m.G38
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 38
	jW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jZ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jX
	j0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 80
	j1 = m.G10
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_Format(m, j2, j0+95158, b+16)
	a = m.M
	goto ax
ay:
	jP = m.G34
	dB = *(*int32)(unsafe.Add(a, uint32(jP)+48))
	if dB == 0 {
		goto J
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+52))
	if dC == 0 {
		goto J
	}
	jQ = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, h, f)
	a = m.M
	r = jQ
	goto b
b2:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if jO&1 == 0 {
		goto ay
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if dA <= 1073741823 {
		goto b7
	}
	r = f
	goto b
b3:
	dx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dx) {
		goto ay
	}
	jM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dy = jM * (1 - dx&3)
	if dy != 0 {
		goto b8
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if dz <= 1073741823 {
		goto b9
	}
	r = f
	goto b
b4:
	dw = dv + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dw
	cg = dw
	bq = h
	goto aw
b8:
	jN = m.Env.PyLong_FromSsize_t(m, dy&du)
	a = m.M
	r = jN
	goto b
b9:
	*(*int32)(unsafe.Add(a, uint32(f))) = dz + 1
	r = f
	goto b
b7:
	*(*int32)(unsafe.Add(a, uint32(f))) = dA + 1
	r = f
	goto b
b5:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto az
	}
	j8 = m.G15
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, dL, j9)
	a = m.M
	if ka != 0 {
		goto ca
	}
	c = l1
	d = 251
	goto a
az:
	dM = Fn4473(m, ch)
	a = m.M
	if dM != 0 {
		s = dM
		goto I
	}
	c = l1
	d = 251
	goto a
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bY:
	kj = m.Env.PyObject_GetAttr(m, s, dN)
	a = m.M
	t = kj
	goto bZ
b0:
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		goto aA
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	kk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kl = m.G21
	if kk == kl {
		goto cb
	}
	aC = t
	aa = 0
	dV = -2147483648
	dW = b + 84
cc:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	p = Fn4463(m, aC, dW, dV, cl)
	a = m.M
	if aa == cl {
		goto L
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dX {
		goto L
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dY
	if dY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	dZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dZ {
		goto aB
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d0
	if d0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	d1 = 251
	if p == 0 {
		c = l1
		d = d1
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d2 + 1
cd:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d3
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	u = m.Env.PyObject_VectorcallMethod(m, kn, b+80, int32(-2147483647), d3)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d4 {
		goto M
	}
	cm = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		d6 = cm
		goto ce
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto M
	}
	d6 = d5
ce:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d7
	if d7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	if u == 0 {
		c = l1
		d = d1
		goto a
	}
	d8 = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[169])))
	cn = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[174])))
	kp = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cn, kp)
	a = m.M
	if aD == 0 {
		goto cf
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d9 {
		S = aD
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = d9 + 1
	S = aD
aC:
	kt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ku = m.Env.PyObject_SetItem(m, S, kt, u)
	a = m.M
	if ku < 0 {
		jf = S
		goto ae
	}
	ec = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ec {
		goto aD
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ed
	if ed != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ee {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ee + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	ef = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ef {
		goto aE
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eg
	if eg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	eh = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[169])))
	co = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[177])))
	kw = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, kv, co, kw)
	a = m.M
	if aE == 0 {
		goto ch
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ei {
		i = aE
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ei + 1
	i = aE
aF:
	ab = 252
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto ci
	}
	db = i
	dc = ab
	dd = 0
	goto r
cb:
	cj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dR {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dR + 1
cj:
	dS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dS {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dS + 1
ck:
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dT {
		goto aG
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dU
	if dU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	aC = cj
	aa = ck
	dV = 1
	dW = b + 80
	goto cc
cf:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cl
	}
	kq = m.G15
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, ea, kr)
	a = m.M
	if ks == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	eb = Fn4473(m, cn)
	a = m.M
	if eb == 0 {
		goto af
	}
	S = eb
	goto aC
ch:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto aH
	}
	kx = m.G15
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_GivenExceptionMatches(m, ej, ky)
	a = m.M
	if kz != 0 {
		goto cm
	}
	c = l1
	d = 252
	goto a
aH:
	ek = Fn4473(m, co)
	a = m.M
	if ek != 0 {
		i = ek
		goto aF
	}
	c = l1
	d = 252
	goto a
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
ci:
	aF = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[178])))
	kC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kD = m.Env.PyDict_SetItem(m, k, kB, kC)
	a = m.M
	if kD < aF {
		bs = aF
		goto l
	}
	el = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[169])))
	cp = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[179])))
	kF = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, kE, cp, kF)
	a = m.M
	if aG == 0 {
		goto cn
	}
	em = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < em {
		v = aG
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = em + 1
	v = aG
aI:
	kJ = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[180])))
	kK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if eq == 0 {
		goto co
	}
	kL = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, v, ep)
	a = m.M
	w = kL
cp:
	if w == 0 {
		bN = i
		bO = ab
		bP = v
		bQ = aF
		bR = k
		goto i
	}
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < er {
		goto aJ
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	kN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kO = m.G21
	if kN == kO {
		goto cq
	}
	aH = w
	ac = 0
	ex = -2147483648
	ey = b + 84
cr:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = Fn4463(m, aH, ey, ex, cs)
	a = m.M
	if ac == cs {
		goto N
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ez {
		goto N
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eA
	if eA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	eB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eB {
		goto aK
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eC
	if eC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	if ad == 0 {
		goto m
	}
	eD = 0
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[181])))
	kR = m.Env.PyDict_SetItem(m, k, kQ, ad)
	a = m.M
	if eD <= kR {
		goto cs
	}
	eE = 0
	bS = i
	bT = eE
	bU = ab
	bV = eE
	bW = eD
	bX = k
	bY = ad
	goto ag
ct:
	k6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k7 = m.G21
	if k6 == k7 {
		goto cu
	}
	aK = i
	e7 = b + 80 | 4
	e8 = -2147483644
	cy = 0
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k8
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = la
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	bt = Fn4463(m, aK, e7, e8, 0)
	a = m.M
	Fn4440(m, cy)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e9 {
		goto aL
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fa
	if fa != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aL:
	fb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fb {
		goto aM
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fc
	if fc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aM:
	fd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fd {
		goto aN
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fe
	if fe != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aN:
	if bt != 0 {
		goto cw
	}
	c = l1
	d = 252
	goto a
l:
	bN = i
	bO = ab
	bP = 0
	bQ = bs
	bR = k
	goto i
cn:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto cx
	}
	kG = m.G15
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_GivenExceptionMatches(m, en, kH)
	a = m.M
	if kI == 0 {
		bs = aF
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	eo = Fn4473(m, cp)
	a = m.M
	if eo == 0 {
		bs = aF
		goto l
	}
	v = eo
	goto aI
co:
	kM = m.Env.PyObject_GetAttr(m, v, ep)
	a = m.M
	w = kM
	goto cp
cq:
	cq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(w)+12))
	et = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < et {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = et + 1
cy:
	eu = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eu {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eu + 1
cz:
	ev = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ev {
		goto aO
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ew
	if ew != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	aH = cq
	ac = cr
	ex = 1
	ey = b + 80
	goto cr
m:
	bs = 0
	goto l
cs:
	eF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eF {
		goto aP
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eG
	if eG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aP:
	eH = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[169])))
	ct = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[183])))
	kT = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, kS, ct, kT)
	a = m.M
	if aI == 0 {
		goto cA
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eI {
		x = aI
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eI + 1
	x = aI
aQ:
	kX = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[184])))
	kY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if eM == 0 {
		goto cB
	}
	kZ = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, x, eL)
	a = m.M
	y = kZ
cC:
	if y != 0 {
		goto cD
	}
	eN = 0
	i7 = i
	i8 = x
	i9 = ab
	ja = eN
	jb = eN
	jc = k
	goto ah
cA:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cE
	}
	kU = m.G15
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, eJ, kV)
	a = m.M
	if kW == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	eK = Fn4473(m, ct)
	a = m.M
	if eK == 0 {
		goto m
	}
	x = eK
	goto aQ
cB:
	k0 = m.Env.PyObject_GetAttr(m, x, eL)
	a = m.M
	y = k0
	goto cC
cD:
	eO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eO {
		goto aR
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eP
	if eP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aR:
	k1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k2 = m.G21
	if k1 == k2 {
		goto cF
	}
	ae = y
	T = 0
	eU = b + 84
	eV = -2147483647
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	k3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k4
	k5 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[185])))
	if U == 0 {
		bN = i
		bO = ab
		bP = ae
		bQ = T
		bR = k
		goto i
	}
	eW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eW {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eW + 1
cH:
	aJ = m.Env.PyObject_Vectorcall(m, ae, eU, eV, U)
	a = m.M
	if T == 0 {
		goto O
	}
	eX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eX {
		goto O
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eY
	if eY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	eZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eZ {
		goto aS
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e0
	if e0 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	e1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e1 {
		goto aT
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e2
	if e2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aT:
	if aJ != 0 {
		goto ct
	}
	goto m
cF:
	cu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eQ {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eQ + 1
cI:
	eR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eR {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = eR + 1
cJ:
	eS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eS {
		goto aU
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eT
	if eT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	ae = cu
	T = cv
	eU = b + 80
	eV = 2
	goto cG
cu:
	cw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e3 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e3 + 1
cK:
	e4 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e4 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e4 + 1
cL:
	e5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e5 {
		goto aV
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e6
	if e6 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aV:
	aK = cw
	e7 = b + 80
	e8 = 5
	cy = cx
	goto cv
cw:
	ff = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ff {
		goto aW
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fg
	if fg != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aW:
	lb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fh = Fn4647(m, l0, lb, b+124)
	a = m.M
	if fh == 1 {
		goto bS
	}
	if fh == 0 {
		goto bR
	}
	goto at
n:
	h2 = 0
	al = g
	am = h2
	an = bB
	ao = h2
	goto s
aX:
	hY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hY {
		goto aY
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hZ
	if hZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aY:
	c0 = 0
	mQ = Fn4656(m)
	a = m.M
	if mQ == c0 {
		goto cM
	}
	c1 = 0
	c2 = c0
	c3 = I
	goto F
ar:
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	aP = fD
	aQ = fE
	goto j
bL:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if l != 0 {
		goto cN
	}
	bB = 0
	goto n
ap:
	*(*int32)(unsafe.Add(a, uint32(cD))) = ft + 1
	aM = cD
	aN = fu
	goto aq
cO:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fr {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fr + 1
cP:
	cC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741824 <= fs {
		aM = cC
		aN = bv
		goto aq
	}
	cD = cC
	ft = fs
	fu = bv
	goto ap
ao:
	if aL < 3 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	lg = m.G1
	lh = m.G24
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_Format(m, li, lg+94881, b+32)
	a = m.M
	bB = 0
	goto n
bK:
	fo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fo == 2 {
		goto cO
	}
	aL = fo
	goto ao
cQ:
	cB = 0
	if aL < cB {
		bB = cB
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	fp = m.G1
	if aL == 1 {
		goto cR
	}
	fq = 24961
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fp + fq
	lk = m.G24
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, fp+48057, b+48)
	a = m.M
	bB = cB
	goto n
cR:
	fq = 95378
	goto cS
cN:
	fx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fx {
		goto aZ
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fy
	if fy != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aZ:
	ln = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ln)+112))
	I = m.T0[cE].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if I == 0 {
		hX = 0
		goto aX
	}
	aO = m.T0[cE].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aO == 0 {
		hX = 1
		goto aX
	}
	fz = 0
	lo = m.T0[cE].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	lp = Fn4653(m, lo, 2)
	a = m.M
	if lp < fz {
		al = fz
		am = aO
		an = l
		ao = I
		goto s
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		aP = aO
		aQ = I
		goto j
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		aP = aO
		aQ = I
		goto j
	}
	fC = l
	fD = aO
	fE = I
	goto ar
bN:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto a0
	}
	ls = m.G15
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fH, lt)
	a = m.M
	if lu != 0 {
		goto cT
	}
	c = l1
	d = 256
	goto a
a0:
	fI = Fn4473(m, cF)
	a = m.M
	if fI != 0 {
		z = fI
		goto as
	}
	c = l1
	d = 256
	goto a
cT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
bO:
	ly = m.Env.PyObject_GetAttr(m, z, fJ)
	a = m.M
	A = ly
	goto bP
bQ:
	fL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fL {
		goto a1
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fM
	if fM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	lz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lA = m.G21
	if lz == lA {
		goto cU
	}
	af = 0
	aS = A
	fR = -2147483646
	fS = b + 84
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	lB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lC
	fT = 0
	bw = Fn4463(m, aS, fS, fR, fT)
	a = m.M
	if af == fT {
		goto P
	}
	fU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fU {
		goto P
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fV
	if fV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
P:
	fW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fW {
		goto a2
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fX
	if fX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a2:
	if bw != 0 {
		goto cW
	}
	c = l1
	d = 256
	goto a
cU:
	cG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fN {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fN + 1
cX:
	fO = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fO {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fO + 1
cY:
	fP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fP {
		goto a3
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fQ
	if fQ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	af = cH
	aS = cG
	fR = 3
	fS = b + 80
	goto cV
cW:
	fY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fY {
		goto a4
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fZ
	if fZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a4:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+40))
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = f0 + 1
cZ:
	f1 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	J = m.Env.PyObject_VectorcallMethod(m, lE, b+80, int32(-2147483646), int32(0))
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f2 {
		goto a5
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f3
	if f3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a5:
	if J == 0 {
		c = l1
		d = 257
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f4 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = f4 + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	f5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f5 {
		goto a6
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f6
	if f6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a6:
	lF = m.G5
	if J == lF {
		goto c1
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[187])))
	K = Fn4462(m, lH)
	a = m.M
	if K != 0 {
		goto c2
	}
	c = l1
	d = 258
	goto a
a7:
	cZ = 0
	a8 = l1
	a9 = cZ
	ba = hU
	bb = cZ
	bc = hV
	bd = cZ
	be = hW
	goto p
c1:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+40))
	gE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gE {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gE + 1
c3:
	gF = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	N = m.Env.PyObject_VectorcallMethod(m, lY, b+80, int32(-2147483646), int32(0))
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gG {
		goto a8
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gH
	if gH != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a8:
	if N != 0 {
		goto c4
	}
	c = l1
	d = 259
	goto a
c2:
	lI = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[189])))
	lJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if f8 == 0 {
		goto c5
	}
	lK = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, K, f7)
	a = m.M
	n = lK
c6:
	if n != 0 {
		goto c7
	}
	f9 = 0
	ca = l1
	cb = 258
	cc = f9
	cd = f9
	ce = K
	goto Y
c5:
	lL = m.Env.PyObject_GetAttr(m, K, f7)
	a = m.M
	n = lL
	goto c6
c7:
	ga = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ga {
		goto a9
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gb
	if gb != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a9:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	lM = m.G9
	lN = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[190])))
	if gc == lM {
		goto c8
	}
	lO = m.G32
	if gc != lO {
		goto c9
	}
c8:
	lP = Fn4655(m, cI, gd)
	a = m.M
	L = lP
da:
	ge = 258
	if L != 0 {
		goto db
	}
	hU = ge
	hV = 0
	hW = n
	goto a7
c9:
	lQ = m.Env.PyObject_GetItem(m, cI, gd)
	a = m.M
	L = lQ
	goto da
db:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	gf = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gf {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gf + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	gg = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lR
	gh = 0
	lS = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[180])))
	ah = m.Env.PyObject_VectorcallMethod(m, lS, b+80, int32(-2147483646), gh)
	a = m.M
	Fn4440(m, bx)
	a = m.M
	if ah == 0 {
		gi = 0
		a8 = l1
		a9 = gi
		ba = ge
		bb = gh
		bc = gi
		bd = L
		be = n
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+32))
	gj = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gj {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gj + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	gk = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lT
	gl = 0
	lU = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[180])))
	aT = m.Env.PyObject_VectorcallMethod(m, lU, b+80, int32(-2147483646), gl)
	a = m.M
	Fn4440(m, by)
	a = m.M
	if aT == 0 {
		ar = ah
		b0 = 258
		b1 = gl
		b2 = L
		b3 = n
		goto h
	}
	lV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lW = m.G21
	if lV == lW {
		goto de
	}
	gr = b + 80 | 4
	gs = -2147483645
	cL = 0
	aU = n
df:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	aV = Fn4463(m, aU, gr, gs, 0)
	a = m.M
	Fn4440(m, cL)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gt {
		goto ba
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gu
	if gu != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ba:
	gv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gv {
		goto bb
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gw
	if gw != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bb:
	gx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gx {
		goto bc
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gy
	if gy != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bc:
	gz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gz {
		goto bd
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gA
	if gA != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bd:
	bz = 258
	if aV == 0 {
		c = l1
		d = bz
		goto a
	}
	gB = 0
	Fn4503(m, aV, gB, gB)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gC {
		c = l1
		d = bz
		goto a
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gD
	if gD != 0 {
		c = l1
		d = bz
		goto a
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	c = l1
	d = bz
	goto a
de:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gm {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gm + 1
dg:
	gn = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gn {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gn + 1
dh:
	gp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gp {
		goto be
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gq
	if gq != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
be:
	gr = b + 80
	gs = 4
	cL = cK
	aU = cJ
	goto df
c4:
	gI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gI {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gI + 1
di:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	gJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gJ {
		goto bf
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gK
	if gK != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bf:
	lZ = m.G5
	if N == lZ {
		goto dj
	}
	aW = 260
	l3 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[193])))
	O = Fn4462(m, l4)
	a = m.M
	if O == 0 {
		c = l1
		d = aW
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l6 = m.G21
	if l5 == l6 {
		goto dk
	}
	aX = O
	cO = 0
	gP = b + 84
	gQ = -2147483647
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cO
	l7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l7
	aY = Fn4463(m, aX, gP, gQ, 0)
	a = m.M
	Fn4440(m, cO)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gR {
		goto bg
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gS
	if gS != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bg:
	if aY == 0 {
		c = l1
		d = aW
		goto a
	}
	gT = 0
	Fn4503(m, aY, gT, gT)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gU {
		c = l1
		d = aW
		goto a
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gV
	if gV != 0 {
		c = l1
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	c = l1
	d = aW
	goto a
dj:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+40))
	gW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gW {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gW + 1
dm:
	gX = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	P = m.Env.PyObject_VectorcallMethod(m, l9, b+80, int32(-2147483646), int32(0))
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gY {
		goto bh
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gZ
	if gZ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bh:
	if P != 0 {
		goto dn
	}
	c = l1
	d = 261
	goto a
dk:
	cM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gL {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gL + 1
do:
	gM = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gM {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gM + 1
dp:
	gN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gN {
		goto bi
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gO
	if gO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bi:
	aX = cM
	cO = cN
	gP = b + 80
	gQ = 2
	goto dl
dn:
	g0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = g0 + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = P
	g1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g1 {
		goto bj
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g2
	if g2 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bj:
	ma = m.G5
	if P == ma {
		goto dr
	}
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[187])))
	Q = Fn4462(m, mc)
	a = m.M
	if Q != 0 {
		goto ds
	}
	c = l1
	d = 262
	goto a
dr:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	mC = m.G12
	if a2 == mC {
		goto bk
	}
	mD = m.G11
	if a2 == mD {
		goto bk
	}
	mE = m.G5
	if a2 != mE {
		goto dt
	}
bk:
	mF = m.G12
	hD = base.B2i32(a2 == mF)
du:
	if hD == 0 {
		goto dv
	}
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[183])))
	R = Fn4462(m, mH)
	a = m.M
	if R != 0 {
		goto dw
	}
	c = l1
	d = 265
	goto a
ds:
	md = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[195])))
	me = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if g4 == 0 {
		goto dx
	}
	mf = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, Q, g3)
	a = m.M
	q = mf
dy:
	if q != 0 {
		goto dz
	}
	hU = 262
	hV = 0
	hW = Q
	goto a7
dx:
	mg = m.Env.PyObject_GetAttr(m, Q, g3)
	a = m.M
	q = mg
	goto dy
dz:
	g5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g5 {
		goto bl
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g6
	if g6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bl:
	cP = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g7 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	mh = m.G9
	mi = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[190])))
	if g7 == mh {
		goto dA
	}
	mj = m.G32
	if g7 != mj {
		goto dB
	}
dA:
	mk = Fn4655(m, cP, g8)
	a = m.M
	ak = mk
dC:
	if ak != 0 {
		goto dD
	}
	dg = q
	dh = 262
	goto q
dB:
	ml = m.Env.PyObject_GetItem(m, cP, g8)
	a = m.M
	ak = ml
	goto dC
dD:
	mm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mn = m.G21
	if mm == mn {
		goto dE
	}
	aZ = q
	cS = 0
	hd = b + 84
	he = -2147483646
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	mo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mo
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	a0 = Fn4463(m, aZ, hd, he, 0)
	a = m.M
	Fn4440(m, cS)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hf {
		goto bm
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hg
	if hg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bm:
	hh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hh {
		goto bn
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hi
	if hi != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bn:
	if a0 != 0 {
		goto dG
	}
	c = l1
	d = 262
	goto a
dE:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < g9 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = g9 + 1
dH:
	ha = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ha {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ha + 1
dI:
	hb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hb {
		goto bo
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hc
	if hc != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bo:
	aZ = cQ
	cS = cR
	hd = b + 80
	he = 3
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a0
	mp = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[196])))
	mq = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if hk == 0 {
		goto dJ
	}
	mr = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, a0, hj)
	a = m.M
	j = mr
dK:
	if j != 0 {
		goto dL
	}
	c = l1
	d = 263
	goto a
dJ:
	ms = m.Env.PyObject_GetAttr(m, a0, hj)
	a = m.M
	j = ms
	goto dK
dL:
	hl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hl {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hl + 1
dM:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+44))
	hm = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	mt = m.G9
	mu = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[192])))
	if hm == mt {
		goto dN
	}
	mv = m.G32
	if hm != mv {
		goto dO
	}
dN:
	mw = Fn4655(m, cT, hn)
	a = m.M
	V = mw
dP:
	ho = 263
	hp = 0
	if V != 0 {
		goto dQ
	}
	ar = j
	b0 = ho
	b1 = 0
	b2 = hp
	b3 = j
	goto h
dO:
	mx = m.Env.PyObject_GetItem(m, cT, hn)
	a = m.M
	V = mx
	goto dP
dQ:
	a1 = Fn4679(m, V)
	a = m.M
	if a1 == 0 {
		ar = j
		b0 = ho
		b1 = V
		b2 = hp
		b3 = j
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hq {
		goto bp
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hr
	if hr != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	bA = m.Env.PyObject_VectorcallMethod(m, mz, b+80, int32(-2147483646), int32(0))
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hs {
		goto bq
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ht
	if ht != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bq:
	hu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hu {
		goto br
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hv
	if hv != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
br:
	hw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hw {
		goto bs
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hx
	if hx != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bs:
	if bA == 0 {
		c = l1
		d = 263
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hy {
		goto bt
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hz
	if hz != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bt:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+48))
	hA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hA {
		hB = cU
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hA + 1
	mB = *(*int32)(unsafe.Add(a, uint32(e)+48))
	hB = mB
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hB
	Fn4440(m, mA)
	a = m.M
	goto d
dt:
	hC = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if 0 <= hC {
		hD = hC
		goto du
	}
	c = l1
	d = 265
	goto a
Q:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cY
	Fn4440(m, mP)
	a = m.M
	goto d
dv:
	hR = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < hS {
		cY = hR
		goto Q
	}
	hT = m.G5
	*(*int32)(unsafe.Add(a, uint32(hT))) = hS + 1
	cY = hT
	goto Q
dw:
	mI = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[198])))
	mJ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(mJ)+72))
	if hF == 0 {
		goto dS
	}
	mK = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, R, hE)
	a = m.M
	B = mK
dT:
	if B != 0 {
		goto dU
	}
	dg = R
	dh = 265
	goto q
dS:
	mL = m.Env.PyObject_GetAttr(m, R, hE)
	a = m.M
	B = mL
	goto dT
dU:
	hG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hG {
		goto bu
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hH
	if hH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bu:
	mM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mN = m.G21
	if mM == mN {
		goto dV
	}
	hM = b + 84
	a3 = B
	hN = -2147483647
	cX = 0
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	mO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mO
	hO = Fn4463(m, a3, hM, hN, 0)
	a = m.M
	Fn4440(m, cX)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hP {
		goto bv
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hQ
	if hQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bv:
	if hO != 0 {
		cY = hO
		goto Q
	}
	c = l1
	d = 265
	goto a
dV:
	cV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hI {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hI + 1
dX:
	hJ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hJ {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = hJ + 1
dY:
	hK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hK {
		goto bw
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hL
	if hL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bw:
	hM = b + 80
	a3 = cV
	hN = 2
	cX = cW
	goto dW
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hX
	h0 = m.G1
	if I != 0 {
		goto dZ
	}
	h1 = 24961
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0 + h1
	mR = m.G24
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_Format(m, mS, h0+48057, b+64)
	a = m.M
	c1 = 0
	c2 = c0
	c3 = I
	goto F
dZ:
	h1 = 95378
	goto d0
bD:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ie {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ie + 1
d1:
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if a4 != 0 {
		goto d2
	}
	c6 = 0
bx:
	D = c5
	E = c6
	c7 = C
	goto bE
d2:
	ig = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ig {
		c6 = a4
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ig + 1
	c6 = a4
	goto bx
aj:
	iR = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = c7
	if bJ == 0 {
		goto R
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iS {
		goto R
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iT
	if iT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	if D == 0 {
		goto S
	}
	iU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iU {
		goto S
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iV
	if iV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	if E == 0 {
		goto T
	}
	iW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iW {
		goto T
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iX
	if iX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bK == 0 {
		goto U
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iY {
		goto U
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iZ
	if iZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
U:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i0
	bL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bL == i0 {
		goto V
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < i1 {
		goto V
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = i2
	if i2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
V:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i3
	bM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bM == i3 {
		goto W
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < i4 {
		goto W
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = i5
	if i5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
W:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	as = o
	at = a7
	au = 256
	av = a7
	aw = a7
	ax = a7
	ay = iQ
	goto c
z:
	iQ = 0
	goto aj
bF:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto d3
	}
	mX = m.G15
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_GivenExceptionMatches(m, ik, mY)
	a = m.M
	if mZ == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	il = Fn4473(m, c8)
	a = m.M
	if il == 0 {
		goto z
	}
	F = il
	goto ai
bG:
	m3 = m.Env.PyObject_GetAttr(m, F, im)
	a = m.M
	G = m3
	goto bH
bI:
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	da = *(*int32)(unsafe.Add(a, uint32(G)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iq {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = iq + 1
d4:
	ir = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ir {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ir + 1
d5:
	is = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < is {
		goto by
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = it
	if it != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
by:
	a6 = c9
	ap = da
	iu = 3
	iv = b + 80
	goto bJ
}
func Fn5025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ft, yN, b, iT, ed, iU, yO, iV, iW, cd, yP, yQ, iX, iY, iZ, i0 int32
	var i1, i2, I, i3, yR, yS, i4, yT, yU, yV, av, i5, yW, yX, yY, yZ int32
	var i6, i7, ee, i8, ef, i9, y0, fu, ja, y1, y2, jb, jc, y3, k, jd int32
	var y4, y5, je, y6, y7, y8, aw, ce, y9, za, zb, zc, jf, jg, eg, jh int32
	var ji, jj, jk, jl, jm, J, jn, eh, jo, zd, fv, jp, ze, zf, jq, jr int32
	var zg, l, js, zh, zi, jt, zj, zk, zl, an, fw, zm, ju, fx, zn, zo int32
	var zp, zq, cZ, fy, jv, jw, zr, jx, zs, zt, zu, zv, zw, jy, zx, jz int32
	var zy, c0, jA, zz, jB, ei, c1, jC, jD, zA, fz, jE, zB, zC, jF, zD int32
	var zE, jG, zF, zG, zH, fA, aA, jH, zI, zJ, jI, zK, zL, zM, aX, jJ int32
	var zN, zO, zP, zQ, jK, jL, jM, jN, jO, jP, zR, zS, jQ, zT, zU, zV int32
	var aY, jR, zW, zX, zY, zZ, jS, jT, fB, jU, jV, jW, z0, z1, jX, z2 int32
	var z3, z4, aZ, jY, z5, z6, z7, z8, jZ, j0, cf, j1, j2, j3, z9, Aa int32
	var j4, Ab, Ac, Ad, aB, fC, j5, fD, fE, fF, Ae, Af, Ag, Ah, j6, j7 int32
	var ej, j8, ek, j9, Ai, fG, ka, Aj, Ak, kb, kc, kd, bT, Al, Am, ke int32
	var kf, An, el, em, kg, kh, aC, ki, Ao, Ap, kj, Aq, Ar, As, fH, kk int32
	var kl, At, Au, km, Av, Aw, Ax, aP, fI, kn, fJ, Ay, Az, AA, AB, ko int32
	var kp, fK, kq, en, kr, AC, fL, ks, AD, AE, cg, kt, ku, eo, a0, AF int32
	var AG, kv, kw, ep, kx, ky, e, kz, AH, AI, kA, AJ, AK, AL, aD, kB int32
	var c2, AM, AN, AO, AP, kC, kD, eq, kE, kF, kG, kH, kI, kJ, aE, kK int32
	var er, kL, AQ, fM, kM, AR, AS, kN, kO, kP, kQ, AT, AU, kR, a1, AV int32
	var AW, AX, h, K, kS, AY, kT, kU, al, fN, kV, AZ, A0, es, kW, kX int32
	var fO, a2, kY, A1, kZ, k0, ao, k1, fP, k2, k3, fQ, k4, k5, k6, k7 int32
	var A2, a7, A3, k8, A4, A5, A6, A7, c3, fR, k9, la, A8, lb, A9, Ba int32
	var Bb, Bc, Bd, lc, Be, ld, Bf, c4, le, Bg, lf, Bh, lg, fS, Bi, Bj int32
	var Bk, Bl, c5, fT, lh, li, Bm, lj, Bn, Bo, Bp, Bq, Br, lk, Bs, ll int32
	var Bt, c6, lm, Bu, ln, ch, c7, Bv, lo, fU, lp, ap, Bw, lq, Bx, By int32
	var Bz, BA, c8, fV, lr, ls, BB, lt, BC, BD, BE, BF, BG, lu, BH, lv int32
	var BI, c9, lw, BJ, lx, ly, BK, BL, lz, fW, BM, lA, lB, BN, BO, BP int32
	var BQ, BR, BS, BT, BU, BV, lC, fX, lD, lE, a3, BW, BX, fY, da, fZ int32
	var lF, f0, lG, lH, lI, lJ, db, lK, f1, f2, f3, BY, BZ, f4, lL, lM int32
	var B0, lN, lO, B1, B2, ci, f5, lP, lQ, lR, B3, B4, B5, B6, B7, B8 int32
	var B9, Ca, lS, lT, Cb, Cc, Cd, lU, lV, Ce, bU, f6, dc, lW, et, dd int32
	var lX, lY, eu, Cf, Cg, lZ, Ch, Ci, l2, l3, f7, l4, l5, l6, f8, l7 int32
	var Cj, de, l8, l9, f9, aJ, ma, Ck, ga, Cl, df, mb, mc, Cm, Cn, Co int32
	var md, gb, bj, Cp, me, Cq, mf, Cr, Cs, bV, mg, mh, gc, Ct, mi, Cu int32
	var mj, Cv, Cw, cj, ck, Cx, Cy, gd, ev, mk, ml, mm, mn, dg, mo, mp int32
	var Cz, CA, ew, mq, mr, ms, mt, mu, mv, mw, mx, dh, bW, a4, my, CB int32
	var CC, mz, mA, di, mB, CD, ge, ex, mC, CE, mD, gf, mE, mF, dj, CF int32
	var CG, CH, CI, gg, mG, mH, CJ, CK, CL, dk, mI, ey, mJ, gh, mK, mL int32
	var mM, mN, gi, dl, dm, dn, gj, mO, mP, gk, mQ, mR, mS, mT, CM, ez int32
	var do, CN, CO, CP, cl, CQ, CR, dp, mU, CS, CT, CU, dq, gl, mV, mW int32
	var mX, mY, mZ, m0, m1, m2, m3, m4, dr, bk, bl, ax, eA, CV, m5, m6 int32
	var CW, m7, CX, CY, CZ, bm, C0, C1, m8, C2, gm, m9, C3, C4, C5, na int32
	var nb, C6, C7, C8, ds, gn, nc, gp, nd, C9, ne, nf, ng, dt, nh, gq int32
	var gr, gs, Da, Db, gt, ni, Dc, Dd, du, nj, nk, De, Df, cm, nl, nm int32
	var aS, nn, gu, Dg, Dh, no, np, nq, Di, ay, a8, eB, nr, ns, cn, gv int32
	var bX, nt, nu, Dj, Dk, bY, nv, nw, nx, ny, nz, nA, eC, nB, nC, nD int32
	var nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT int32
	var nU, nV, nW, nX, nY, co, nZ, n0, n1, n2, n3, bZ, Dl, Dm, Dn, Do int32
	var n4, n5, n6, n7, n8, Dp, Dq, n9, gw, Dr, oa, ob, Ds, Dt, Du, Dv int32
	var Dw, Dx, Dy, Dz, oc, od, oe, DA, b0, gx, of, og, oh, oi, oj, a9 int32
	var gy, gz, gA, gB, ok, ol, om, DB, DC, DD, DE, DF, dv, b1, b2, gC int32
	var on, oo, op, oq, or, gD, os, ot, ou, ov, ow, ox, oy, oz, gE, gF int32
	var gG, gH, gI, gJ, gK, gL, gM, eD, gN, oA, oB, oC, oD, dw, bn, oE int32
	var oF, oG, b3, oH, DG, gO, DH, dx, oI, oJ, DI, DJ, DK, oK, gP, bo int32
	var DL, oL, DM, oM, DN, DO, b4, oN, oO, gQ, DP, oP, DQ, oQ, DR, DS int32
	var cp, dy, DT, DU, eE, oR, DV, DW, eF, gR, oS, oT, oU, oV, oW, dz int32
	var cq, oX, DX, DY, oY, oZ, o0, o1, o2, o3, gS, o4, o5, eG, o6, o7 int32
	var o8, bp, bd, o9, DZ, D0, pa, pb, eH, pc, D1, pd, gT, pe, pf, dA int32
	var D2, D3, D4, D5, gU, pg, ph, D6, D7, D8, dB, pi, gV, pj, gW, gX int32
	var pk, pl, aT, gY, pm, pn, gZ, D9, g0, cr, po, pp, pq, pr, ps, Ea int32
	var pt, pu, Eb, Ec, Ed, pv, Ee, Ef, cs, pw, px, eI, g1, Eg, Eh, py int32
	var Ei, pz, Ej, Ek, pA, i, c, f, aU, d, a5, aF, aV, aG, aW, aQ int32
	var aK, x, y, a6, aR, aL, El, eJ, Em, En, Eo, Ep, dC, g2, pB, pC int32
	var Eq, pD, Er, Es, Et, Eu, Ev, pE, Ew, pF, Ex, dD, pG, Ey, pH, Ez int32
	var EA, dE, pI, EB, EC, ED, EE, EF, EG, pJ, pK, pL, pM, g3, pN, EH int32
	var EI, EJ, eK, pO, g4, g5, ct, g6, pP, pQ, pR, pS, pT, g7, EK, EL int32
	var cu, dF, pU, pV, eL, cv, g8, pW, pX, pY, pZ, EM, g9, p0, EN, EO int32
	var aH, p1, EP, EQ, cw, ha, p2, p3, p4, ER, ES, ET, EU, EV, EW, EX int32
	var EY, p5, p6, EZ, cx, b5, aN, hb, E0, p7, p8, E1, E2, E3, E4, E5 int32
	var E6, E7, E8, E9, Fa, Fb, eM, Fc, eN, hc, p9, ba, qa, Fd, Fe, qb int32
	var Ff, qc, qd, cy, b6, qe, qf, w, qg, qh, cz, qi, qj, qk, ql, qm int32
	var qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, hd, qz, qA, Fg int32
	var Fh, Fi, Fj, qB, qC, be, qD, Fk, he, qE, Fl, Fm, qF, aI, dG, eO int32
	var qG, aq, Fn, Fo, Fp, qH, qI, Fq, qJ, qK, Fr, Fs, Ft, qL, Fu, qM int32
	var qN, Fv, Fw, Fx, Fy, ar, eP, qO, qP, Fz, FA, FB, qQ, qR, qS, qT int32
	var FC, dH, hf, qU, qV, cA, FD, b7, qW, qX, eQ, qY, eR, FE, hg, qZ int32
	var q0, hh, q1, FF, q2, q3, q4, hi, eS, dI, hj, q5, as, FG, FH, FI int32
	var q6, q7, FJ, q8, q9, FK, FL, FM, ra, FN, rb, rc, FO, FP, FQ, FR int32
	var at, rd, re, FS, FT, FU, rf, rg, rh, ri, FV, dJ, hk, rj, rk, cB int32
	var FW, cC, rl, rm, hl, rn, ro, rp, dK, FX, hm, rq, rr, hn, rs, rt int32
	var FY, ru, rv, rw, ho, eT, FZ, F0, F1, rx, ry, rz, rA, hp, rB, F2 int32
	var F3, eU, rC, F4, rD, F5, F6, F7, F8, hq, rE, rF, dL, F9, Ga, Gb int32
	var Gc, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, hr int32
	var Gd, g, Ge, Gf, Gg, rU, rV, rW, rX, eV, rY, rZ, Gh, r0, r1, hs int32
	var r2, r3, ht, hu, hv, Gi, Gj, r4, Gk, Gl, hw, Gm, Gn, r5, Go, r6 int32
	var Gp, Gq, Gr, Gs, hx, r7, hy, r8, r9, Gt, dM, sa, sb, eW, sc, Gu int32
	var sd, se, b8, Gv, Gw, sf, sg, sh, si, bq, sj, sk, Gx, dN, Gy, Gz int32
	var GA, GB, GC, sl, sm, sn, hz, so, sp, sq, GD, GE, GF, sr, ss, st int32
	var hA, su, sv, sw, dO, sx, sy, sz, sA, eX, eY, sB, sC, sD, hB, sE int32
	var sF, sG, sH, GG, cD, dP, sI, hC, sJ, sK, j, hD, sL, sM, hE, cE int32
	var hF, sN, sO, sP, sQ, hG, F, sR, sS, hH, sT, sU, dQ, GH, GI, GJ int32
	var GK, sV, sW, hI, sX, sY, GL, GM, sZ, hJ, s0, GN, GO, s1, s2, GP int32
	var GQ, GR, GS, GT, GU, GV, GW, br, GX, GY, GZ, s3, bb, s4, hK, s5 int32
	var s6, s7, G3, G4, G6, G7, G8, Ha, s8, s9, hL, ta, Hb, dR, aO, hM int32
	var tb, tc, td, Hc, Hd, dS, hN, te, tf, tg, He, Hf, Hg, Hh, Hi, Hj int32
	var Hk, Hl, th, ti, Hm, cF, hO, tj, tk, Hn, b9, Ho, Hp, tl, tm, hP int32
	var tn, to, tp, tq, Hq, tr, Hr, Hs, Ht, Hu, eZ, hQ, ts, tt, v, dT int32
	var Hv, Hw, Hx, Hy, tu, tv, hR, tw, e0, tx, Hz, dU, ty, e1, tz, tA int32
	var ca, e2, tB, tC, tD, e3, tE, e4, HA, hS, tF, tG, hT, tH, HB, tI int32
	var tJ, e5, hU, tK, hV, tL, e6, e7, cG, hW, tM, hX, tN, tO, cH, HC int32
	var tP, HD, tQ, HE, HF, hY, HG, HH, tR, HI, tS, HJ, HK, HL, HM, bc int32
	var hZ, tT, tU, tV, tW, tX, tY, tZ, e8, t0, HN, t1, t2, cI, HO, HP int32
	var t3, t4, t5, t6, bs, t7, t8, HQ, dV, HR, HS, HT, HU, HV, bf, t9 int32
	var ua, ub, uc, HW, HX, h0, HY, HZ, H0, h1, dW, h2, ud, ue, uf, e9 int32
	var fa, H1, H2, dX, h3, cJ, ug, uh, H3, H4, cK, ui, uj, uk, ul, h4 int32
	var um, un, uo, up, h5, uq, ur, cL, H5, E, h6, us, ut, cM, cN, uu int32
	var uv, uw, cO, ux, uy, uz, uA, uB, uC, H6, G, h7, uD, uE, h8, H7 int32
	var uF, H8, H9, Ia, Ib, dY, h9, uG, uH, Ic, uI, Id, Ie, If, Ig, Ih int32
	var uJ, Ii, uK, Ij, dZ, uL, Ik, uM, uN, cP, uO, uP, uQ, uR, Il, Im int32
	var In, Io, Ip, Iq, Ir, Is, uS, It, Iu, Iv, d0, ia, uT, uU, Iw, uV int32
	var Ix, Iy, Iz, IA, IB, uW, IC, uX, ID, d1, uY, uZ, IE, u0, u1, IF int32
	var u2, IG, IH, II, d2, ib, u3, u4, IJ, u5, IK, IL, IM, IN, IO, u6 int32
	var IP, u7, IQ, d3, u8, u9, IR, va, vb, cQ, vc, ic, vd, ve, vf, vg int32
	var IS, id, vh, d4, bt, vi, vj, vk, cR, vl, vm, vn, IT, cb, ie, vo int32
	var vp, bu, ig, ih, vq, vr, ii, vs, vt, vu, ij, vv, ik, vw, il, vx int32
	var vy, cS, cT, vz, d5, vA, cU, cV, im, fb, in, fc, vB, vC, d6, io int32
	var ip, vD, vE, vF, vG, vH, vI, vJ, vK, fd, fe, ff, fg, fh, fi, fj int32
	var fk, iq, ir, is, it, iu, iv, iw, ix, vL, vM, fl, fm, cW, vN, vO int32
	var vP, d7, fn, fo, cX, n, o, p, q, r, s, t, u, vQ, vR, vS int32
	var vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7, fp int32
	var bg, bh, iy, v8, v9, wa, wb, wc, iz, wd, we, wf, wg, wh, wi, wj int32
	var wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, bi, wu, wv, ww, aM, wx int32
	var iA, iB, iC, iD, iE, bv, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH int32
	var wI, iF, wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW int32
	var d8, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, az, xa int32
	var xb, iG, iH, iI, iJ, iK, iL, iM, iN, xc, xd, xe, xf, xg, xh, xi int32
	var xj, au, d9, xk, xl, xm, xn, xo, xp, am, iO, iP, iQ, ea, xq, xr int32
	var xs, xt, xu, xv, xw, xx, H, L, z, A, B, C, N, O, P, Q int32
	var R, S, T, U, V, W, D, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, fq, xy, xz, xA, xB, fr, xC, xD, xE, xF, xG int32
	var xH, fs, xI, xJ, xK, xL, xM, bw, eb, ec, cc, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1 int32
	var x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc, yd, ye, yf, yg, yh int32
	var yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu, yv, yw, yx int32
	var yy int32
	var yz, IU, IV, yA, yB, IW, IX, yC, yD, IY, IZ, yE, yF, I0, I1, yG int64
	var yH, iR, I2, I3, yI, iS, yJ, I4, I5, yK, yL, yM int64
	var I6, I7, cY, I8, I9, Ja, Jb float64
	_, _, _, _, _, _, _, _, _, _, _, _ = yP, CI, CL, DF, D5, D8, Ed, F8, Gv, Hu, HO, H2
	ft = 0
	yN = m.G0
	b = yN - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ft
	iT = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[199])))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[200])))
	if iU < 1 {
		goto a9
	}
	yO = *(*int32)(unsafe.Add(a, uint32(ed)+16))
	if yO != 20 {
		goto a9
	}
	iV = m.G1
	iW = iU + -1
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[200]))) = iW
	cd = *(*int32)(unsafe.Add(a, uint32(iV+853604+iW<<2)+1980))
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = 0
	yz = 0
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = yz
	*(*int64)(unsafe.Add(a, uint32(cd))) = yz
	yP = m.Env.PyObject_Init(m, cd, ed)
	a = m.M
	m.Env.PyObject_GC_Track(m, cd)
	a = m.M
	I = cd
dL:
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	yR = m.G9
	yS = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[201])))
	if i3 == yR {
		goto dM
	}
	yT = m.G32
	if i3 != yT {
		goto dN
	}
dM:
	yU = Fn5019(m, l1, i4)
	a = m.M
	av = yU
dO:
	i5 = 497
	if av != 0 {
		goto dP
	}
	iO = i5
	iP = I
	iQ = 0
ba:
	ea = 0
	xq = ea
	xr = iO
	xs = iP
	xt = iQ
	xu = ea
	xv = ea
	xw = ea
	xx = ea
dQ:
	H = 0
	L = H
	z = H
	A = b
	B = H
	C = xq
	N = xr
	O = xs
	P = xt
	Q = H
	R = xu
	S = xv
	T = xw
	U = xx
	V = H
	W = H
	D = H
	X = H
	Y = H
	Z = H
	aa = H
	ab = H
	ac = H
	ad = H
	ae = H
	af = H
	ag = H
	ah = H
	ai = H
	aj = H
	ak = H
b:
	fq = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if fq == 0 {
		goto S
	}
	xy = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < xy {
		goto S
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = xz
	if xz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
S:
	if C == 0 {
		goto T
	}
	xA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < xA {
		goto T
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = xB
	if xB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	fr = *(*int32)(unsafe.Add(a, uint32(A)+168))
	if fr == 0 {
		goto U
	}
	xC = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < xC {
		goto U
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = xD
	if xD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
U:
	if z == 0 {
		goto V
	}
	xE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < xE {
		goto V
	}
	xF = xE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = xF
	if xF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	if B == 0 {
		goto W
	}
	xG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < xG {
		goto W
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = xH
	if xH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	fs = *(*int32)(unsafe.Add(a, uint32(A)+164))
	if fs == 0 {
		goto X
	}
	xI = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < xI {
		goto X
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = xJ
	if xJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
X:
	if D == 0 {
		goto Y
	}
	xK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < xK {
		goto Y
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = xL
	if xL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	xM = m.G1
	Fn4859(m, xM+57572, N, xM+1878)
	a = m.M
	bw = L
	eb = A
	ec = 0
	cc = O
	bx = P
	by = Q
	bz = R
	bA = S
	bB = T
	bC = U
	bD = V
	bE = W
	bF = X
	bG = Y
	bH = Z
	bI = aa
	bJ = ab
	bK = ac
	bL = ad
	bM = ae
	bN = af
	bO = ag
	bP = ah
	bQ = ai
	bR = aj
	bS = ak
u:
	if by == 0 {
		goto Z
	}
	xN = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < xN {
		goto Z
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = xO
	if xO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
Z:
	if bD == 0 {
		goto aa
	}
	xP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < xP {
		goto aa
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = xQ
	if xQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aa:
	if bS == 0 {
		goto ab
	}
	xR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < xR {
		goto ab
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = xS
	if xS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ab:
	if bR == 0 {
		goto ac
	}
	xT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < xT {
		goto ac
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = xU
	if xU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ac:
	if bQ == 0 {
		goto ad
	}
	xV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < xV {
		goto ad
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = xW
	if xW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ad:
	if bP == 0 {
		goto ae
	}
	xX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < xX {
		goto ae
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = xY
	if xY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ae:
	if bO == 0 {
		goto af
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < xZ {
		goto af
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = x0
	if x0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
af:
	if bN == 0 {
		goto ag
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < x1 {
		goto ag
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = x2
	if x2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ag:
	if bM == 0 {
		goto ah
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < x3 {
		goto ah
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = x4
	if x4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ah:
	if bL == 0 {
		goto ai
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < x5 {
		goto ai
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = x6
	if x6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ai:
	if bK == 0 {
		goto aj
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < x7 {
		goto aj
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = x8
	if x8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aj:
	if bJ == 0 {
		goto ak
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < x9 {
		goto ak
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ya
	if ya != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ak:
	if bI == 0 {
		goto al
	}
	yb = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < yb {
		goto al
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = yc
	if yc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
al:
	if bw == 0 {
		goto am
	}
	yd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < yd {
		goto am
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ye
	if ye != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
am:
	if bH == 0 {
		goto an
	}
	yf = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < yf {
		goto an
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = yg
	if yg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
an:
	if bG == 0 {
		goto ao
	}
	yh = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < yh {
		goto ao
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = yi
	if yi != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ao:
	if bF == 0 {
		goto ap
	}
	yj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < yj {
		goto ap
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = yk
	if yk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ap:
	if bE == 0 {
		goto aq
	}
	yl = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < yl {
		goto aq
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ym
	if ym != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aq:
	if bC == 0 {
		goto ar
	}
	yn = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < yn {
		goto ar
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = yo
	if yo != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ar:
	if bz == 0 {
		goto as
	}
	yp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < yp {
		goto as
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = yq
	if yq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
as:
	if bB == 0 {
		goto at
	}
	yr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < yr {
		goto at
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ys
	if ys != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
at:
	if bx == 0 {
		goto au
	}
	yt = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < yt {
		goto au
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = yu
	if yu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
au:
	if bA == 0 {
		goto av
	}
	yv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < yv {
		goto av
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = yw
	if yw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
av:
	yx = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < yx {
		goto bb
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = yy
	if yy != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bb:
	m.G0 = eb + 176
	return ec
a9:
	yQ = *(*int32)(unsafe.Add(a, uint32(ed)+152))
	iX = m.T0[yQ].(func(*base.Module, int32, int32) int32)(m, ed, 0)
	a = m.M
	if iX != 0 {
		I = iX
		goto dL
	}
	iY = 495
	iZ = 0
	i0 = m.G5
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < i1 {
		iO = iY
		iP = i0
		iQ = iZ
		goto ba
	}
	i2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i2))) = i1 + 1
	iO = iY
	iP = i2
	iQ = iZ
	goto ba
dN:
	yV = m.Env.PyObject_GetItem(m, l1, i4)
	a = m.M
	av = yV
	goto dO
dP:
	yW = m.G12
	if av == yW {
		goto bc
	}
	yX = m.G11
	if av == yX {
		goto bc
	}
	yY = m.G5
	if av != yY {
		goto dR
	}
bc:
	yZ = m.G12
	i8 = base.B2i32(av == yZ)
dS:
	ef = *(*int32)(unsafe.Add(a, uint32(av)))
	if i8 != 0 {
		goto dT
	}
	if 1073741823 < ef {
		goto bd
	}
	i9 = ef + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i9
	if i9 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bd:
	y0 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[202])))
	ja = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ja {
		k = fu
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = ja + 1
	y1 = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[202])))
	k = y2
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y4 = m.G9
	y5 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[203])))
	if jd == y4 {
		goto dU
	}
	y6 = m.G32
	if jd != y6 {
		goto dV
	}
dU:
	y7 = Fn5019(m, l1, je)
	a = m.M
	aw = y7
dW:
	if aw != 0 {
		goto dX
	}
	ce = 0
	jh = ce
	ji = ce
	jj = ce
	jk = ce
	jl = ce
	jm = ce
dY:
	J = 0
	L = J
	z = J
	A = b
	B = J
	C = jh
	N = 498
	O = I
	P = ji
	Q = k
	R = jj
	S = jk
	T = jl
	U = jm
	V = J
	W = J
	D = J
	X = J
	Y = J
	Z = J
	aa = J
	ab = J
	ac = J
	ad = J
	ae = J
	af = J
	ag = J
	ah = J
	ai = J
	aj = J
	ak = J
	goto b
dR:
	i6 = 0
	i7 = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if i6 <= i7 {
		i8 = i7
		goto dS
	}
	ee = 0
	xq = av
	xr = i5
	xs = I
	xt = ee
	xu = i6
	xv = ee
	xw = ee
	xx = ee
	goto dQ
dT:
	if 1073741823 < ef {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ef + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	jb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jb {
		k = av
		goto aw
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jc
	if jc != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
d0:
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	k = y3
	goto aw
dV:
	y8 = m.Env.PyObject_GetItem(m, l1, je)
	a = m.M
	aw = y8
	goto dW
be:
	eh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if jn != 0 {
		goto d1
	}
	if 1073741823 < eh {
		goto bf
	}
	jo = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jo
	if jo != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bf:
	zd = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[204])))
	jp = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < jp {
		l = fv
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = jp + 1
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[204])))
	l = zf
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	js = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zh = m.G9
	zi = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[205])))
	if js == zh {
		goto d2
	}
	zj = m.G32
	if js != zj {
		goto d3
	}
d2:
	zk = Fn5019(m, l1, jt)
	a = m.M
	an = zk
d4:
	fw = 0
	if an == fw {
		goto bg
	}
	zm = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[206])))
	if an == ju {
		goto bh
	}
	fx = 0
	zn = m.G5
	if an == zn {
		c1 = fx
		goto v
	}
	zo = *(*int32)(unsafe.Add(a, uint32(an)+4))
	zp = m.G20
	if zo != zp {
		goto d5
	}
	zq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if zq != 1 {
		c1 = fx
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)+16))
	fy = cZ & 32
	jv = int32(uint32(cZ)>>2) & 7
	if jv == 1 {
		goto d6
	}
	if jv != 2 {
		goto d7
	}
	if fy == 0 {
		goto d8
	}
	if cZ&64 != 0 {
		goto d9
	}
	jw = 28
ea:
	zr = int32(*(*uint16)(unsafe.Add(a, uint32(an+jw))))
	c0 = zr
w:
	if c0 == 45 {
		goto bh
	}
	c1 = fx
v:
	jC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jC {
		goto bi
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jD
	if jD != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bi:
	if c1 == 0 {
		goto eb
	}
	zA = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[207])))
	jE = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < jE {
		aA = fz
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = jE + 1
	zB = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[207])))
	aA = zC
bj:
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zI = m.G9
	zJ = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[208])))
	if jH == zI {
		goto ec
	}
	zK = m.G32
	if jH != zK {
		goto ed
	}
ec:
	zL = Fn5019(m, l1, jI)
	a = m.M
	aX = zL
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	jJ = 500
	if aX == 0 {
		iH = jJ
		goto ay
	}
	zN = m.G12
	if aX == zN {
		goto bk
	}
	zO = m.G11
	if aX == zO {
		goto bk
	}
	zP = m.G5
	if aX != zP {
		goto ef
	}
bk:
	zQ = m.G12
	jM = base.B2i32(aX == zQ)
eg:
	jN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jN {
		goto bl
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jO
	if jO != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bl:
	jP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zR = m.G9
	zS = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[209])))
	if jP == zR {
		goto eh
	}
	zT = m.G32
	if jP != zT {
		goto ei
	}
eh:
	zU = Fn5019(m, l1, jQ)
	a = m.M
	aY = zU
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	jR = 501
	if aY == 0 {
		iH = jR
		goto ay
	}
	zW = m.G12
	if aY == zW {
		goto bm
	}
	zX = m.G11
	if aY == zX {
		goto bm
	}
	zY = m.G5
	if aY != zY {
		goto ek
	}
bm:
	zZ = m.G12
	fB = base.B2i32(aY == zZ)
el:
	jU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jU {
		goto bn
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jV
	if jV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bn:
	jW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z0 = m.G9
	z1 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[210])))
	if jW == z0 {
		goto em
	}
	z2 = m.G32
	if jW != z2 {
		goto en
	}
em:
	z3 = Fn5019(m, l1, jX)
	a = m.M
	aZ = z3
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	jY = 502
	if aZ == 0 {
		iH = jY
		goto ay
	}
	z5 = m.G12
	if aZ == z5 {
		goto bo
	}
	z6 = m.G11
	if aZ == z6 {
		goto bo
	}
	z7 = m.G5
	if aZ != z7 {
		goto ep
	}
bo:
	z8 = m.G12
	cf = base.B2i32(aZ == z8)
eq:
	j1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < j1 {
		goto bp
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j2
	if j2 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z9 = m.G9
	Aa = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[211])))
	if j3 == z9 {
		goto er
	}
	Ab = m.G32
	if j3 != Ab {
		goto es
	}
er:
	Ac = Fn5019(m, l1, j4)
	a = m.M
	aB = Ac
et:
	fC = 503
	j5 = 0
	if aB != 0 {
		goto eu
	}
	fD = fC
	fE = j5
bq:
	fF = 0
	iJ = fD
	iK = fF
	iL = fE
	iM = fF
	iN = fF
br:
	xc = 0
	xd = xc
	xe = iJ
	xf = iK
	xg = iL
	xh = iM
	xi = iN
	xj = xc
ev:
	au = 0
	L = au
	z = au
	A = b
	B = au
	C = xd
	N = xe
	O = I
	P = xf
	Q = k
	R = xg
	S = xh
	T = xi
	U = xj
	V = l
	W = au
	D = au
	X = au
	Y = au
	Z = au
	aa = au
	ab = au
	ac = au
	ad = au
	ae = au
	af = au
	ag = au
	ah = au
	ai = au
	aj = au
	ak = aA
	goto b
dX:
	y9 = m.G12
	if aw == y9 {
		goto bs
	}
	za = m.G11
	if aw == za {
		goto bs
	}
	zb = m.G5
	if aw != zb {
		goto ew
	}
bs:
	zc = m.G12
	jn = base.B2i32(aw == zc)
	goto be
ew:
	jf = 0
	jg = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	if jf <= jg {
		jn = jg
		goto be
	}
	eg = 0
	jh = aw
	ji = eg
	jj = jf
	jk = eg
	jl = eg
	jm = eg
	goto dY
d1:
	if 1073741823 < eh {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eh + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aw
	jq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jq {
		l = aw
		goto ax
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jr
	if jr != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ey:
	zg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	l = zg
	goto ax
d3:
	zl = m.Env.PyObject_GetItem(m, l1, jt)
	a = m.M
	an = zl
	goto d4
bt:
	am = 0
	L = am
	z = am
	A = b
	B = am
	C = xk
	N = 499
	O = I
	P = xl
	Q = k
	R = xm
	S = xn
	T = xo
	U = xp
	V = l
	W = am
	D = am
	X = am
	Y = am
	Z = am
	aa = am
	ab = am
	ac = am
	ad = am
	ae = am
	af = am
	ag = am
	ah = am
	ai = am
	aj = am
	ak = am
	goto b
bg:
	d9 = 0
	xk = d9
	xl = d9
	xm = d9
	xn = d9
	xo = fw
	xp = d9
	goto bt
bh:
	c1 = 1
	goto v
d5:
	jA = 0
	zz = m.Env.PyObject_RichCompare(m, an, ju, int32(2))
	a = m.M
	jB = Fn4966(m, zz)
	a = m.M
	if jA <= jB {
		c1 = jB
		goto v
	}
	ei = 0
	xk = an
	xl = ei
	xm = jA
	xn = ei
	xo = ei
	xp = ei
	goto bt
d7:
	if fy == 0 {
		goto ez
	}
	if cZ&64 != 0 {
		goto eA
	}
	jy = 28
eB:
	jz = an + jy
eC:
	zy = *(*int32)(unsafe.Add(a, uint32(jz)))
	c0 = zy
	goto w
d8:
	zv = *(*int32)(unsafe.Add(a, uint32(an)+28))
	zw = int32(*(*uint16)(unsafe.Add(a, uint32(zv))))
	c0 = zw
	goto w
d6:
	if fy == 0 {
		goto eD
	}
	if cZ&64 != 0 {
		goto eE
	}
	jx = 28
eF:
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(an+jx))))
	c0 = zs
	goto w
d9:
	jw = 20
	goto ea
eD:
	zt = *(*int32)(unsafe.Add(a, uint32(an)+28))
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(zt))))
	c0 = zu
	goto w
eE:
	jx = 20
	goto eF
ez:
	zx = *(*int32)(unsafe.Add(a, uint32(an)+28))
	jz = zx
	goto eC
eA:
	jy = 20
	goto eB
eb:
	jF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zD = m.G9
	zE = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[205])))
	if jF == zD {
		goto eG
	}
	zF = m.G32
	if jF != zF {
		goto eH
	}
eG:
	zG = Fn5019(m, l1, jG)
	a = m.M
	fA = zG
eI:
	if fA == 0 {
		goto bg
	}
	aA = fA
	goto bj
eH:
	zH = m.Env.PyObject_GetItem(m, l1, jG)
	a = m.M
	fA = zH
	goto eI
ed:
	zM = m.Env.PyObject_GetItem(m, l1, jI)
	a = m.M
	aX = zM
	goto ee
ay:
	iI = 0
	iJ = iH
	iK = iI
	iL = iI
	iM = iI
	iN = fw
	goto br
bu:
	iG = 0
	iJ = xa
	iK = iG
	iL = xb
	iM = iG
	iN = iG
	goto br
eu:
	Ae = m.G12
	if aB == Ae {
		goto bv
	}
	Af = m.G11
	if aB == Af {
		goto bv
	}
	Ag = m.G5
	if aB != Ag {
		goto eJ
	}
bv:
	Ah = m.G12
	j8 = base.B2i32(aB == Ah)
eK:
	ek = *(*int32)(unsafe.Add(a, uint32(aB)))
	if j8 != 0 {
		goto eL
	}
	if 1073741823 < ek {
		goto bw
	}
	j9 = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j9
	if j9 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bw:
	Ai = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[212])))
	ka = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < ka {
		kb = fG
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = ka + 1
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[212])))
	kb = Ak
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kb
az:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Al = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	Am = m.G34
	if Al != Am {
		goto eN
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bT)))
	if ke <= 1073741823 {
		goto eO
	}
	aC = bT
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Ao = m.G9
	Ap = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[213])))
	if ki == Ao {
		goto eP
	}
	Aq = m.G32
	if ki != Aq {
		goto eQ
	}
eP:
	Ar = Fn5019(m, l1, kj)
	a = m.M
	fH = Ar
eR:
	kk = 0
	if fH != 0 {
		goto eS
	}
	kn = 504
eT:
	fJ = 0
	wX = kn
	wY = kk
	wZ = fJ
	w0 = fJ
	w1 = fJ
eU:
	w2 = 0
	w3 = w2
	w4 = wX
	w5 = wY
	w6 = wZ
	w7 = w0
	w8 = w1
	w9 = w2
eV:
	az = 0
	L = az
	z = az
	A = b
	B = az
	C = w3
	N = w4
	O = I
	P = w5
	Q = k
	R = w6
	S = w7
	T = w8
	U = w9
	V = l
	W = az
	D = az
	X = az
	Y = az
	Z = az
	aa = az
	ab = az
	ac = az
	ad = az
	ae = az
	af = az
	ag = az
	ah = az
	ai = az
	aj = aC
	ak = aA
	goto b
ef:
	jK = 0
	jL = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if jL < jK {
		fD = jJ
		fE = jK
		goto bq
	}
	jM = jL
	goto eg
ei:
	zV = m.Env.PyObject_GetItem(m, l1, jQ)
	a = m.M
	aY = zV
	goto ej
ek:
	jS = 0
	jT = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	if jT < jS {
		fD = jR
		fE = jS
		goto bq
	}
	fB = jT
	goto el
en:
	z4 = m.Env.PyObject_GetItem(m, l1, jX)
	a = m.M
	aZ = z4
	goto eo
ep:
	jZ = 0
	j0 = m.Env.PyObject_IsTrue(m, aZ)
	a = m.M
	if j0 < jZ {
		xa = jY
		xb = jZ
		goto bu
	}
	cf = j0
	goto eq
es:
	Ad = m.Env.PyObject_GetItem(m, l1, j4)
	a = m.M
	aB = Ad
	goto et
eJ:
	j6 = 0
	j7 = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	if j6 <= j7 {
		j8 = j7
		goto eK
	}
	ej = 0
	xd = aB
	xe = fC
	xf = ej
	xg = ej
	xh = ej
	xi = ej
	xj = j6
	goto ev
eL:
	if 1073741823 < ek {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ek + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aB
	kc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kc {
		goto az
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kd
	if kd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto az
bx:
	kg = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < kg {
		aC = em
		goto aA
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = kh
	if kh != 0 {
		aC = em
		goto aA
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	aC = em
	goto aA
eO:
	*(*int32)(unsafe.Add(a, uint32(bT))) = ke + 1
	An = *(*int32)(unsafe.Add(a, uint32(b)+172))
	el = An
	em = bT
	goto bx
eN:
	kf = m.Env.PyNumber_Long(m, bT)
	a = m.M
	if kf == 0 {
		xa = fC
		xb = j5
		goto bu
	}
	el = bT
	em = kf
	goto bx
eQ:
	As = m.Env.PyObject_GetItem(m, l1, kj)
	a = m.M
	fH = As
	goto eR
eX:
	Ay = m.G12
	if aP == Ay {
		goto by
	}
	Az = m.G11
	if aP == Az {
		goto by
	}
	AA = m.G5
	if aP != AA {
		goto eY
	}
by:
	AB = m.G12
	kq = base.B2i32(aP == AB)
eZ:
	en = *(*int32)(unsafe.Add(a, uint32(aP)))
	if kq != 0 {
		goto e0
	}
	if 1073741823 < en {
		goto bz
	}
	kr = en + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kr
	if kr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	AC = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[214])))
	ks = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < ks {
		a0 = fL
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = ks + 1
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[214])))
	a0 = AE
bA:
	AF = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	AG = m.G34
	if AF != AG {
		goto e1
	}
	kv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kv {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = kv + 1
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
e3:
	kx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kx {
		goto bB
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ky
	if ky != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bB:
	e = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	AH = m.G9
	AI = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[215])))
	if kz == AH {
		goto e4
	}
	AJ = m.G32
	if kz != AJ {
		goto e5
	}
e4:
	AK = Fn5019(m, l1, kA)
	a = m.M
	aD = AK
e6:
	kB = 0
	if aD != 0 {
		goto e7
	}
	c2 = 0
	kE = c2
	kF = kB
	kG = c2
	kH = c2
	kI = c2
	kJ = c2
e8:
	aE = 0
	L = aE
	z = aE
	A = b
	B = aE
	C = kE
	N = 506
	O = I
	P = kF
	Q = k
	R = kG
	S = kH
	T = kI
	U = kJ
	V = l
	W = aE
	D = aE
	X = aE
	Y = aE
	Z = aE
	aa = aE
	ab = aE
	ac = aE
	ad = aE
	ae = aE
	af = aE
	ag = aE
	ah = aE
	ai = e
	aj = aC
	ak = aA
	goto b
eS:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = fH
	kl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	At = m.G9
	Au = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[216])))
	if kl == At {
		goto e9
	}
	Av = m.G32
	if kl != Av {
		goto fa
	}
e9:
	Aw = Fn5019(m, l1, km)
	a = m.M
	aP = Aw
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	fI = 505
	if aP != 0 {
		goto eX
	}
	kn = fI
	goto eT
fa:
	Ax = m.Env.PyObject_GetItem(m, l1, km)
	a = m.M
	aP = Ax
	goto fb
eY:
	ko = 0
	kp = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if ko <= kp {
		kq = kp
		goto eZ
	}
	fK = 0
	wX = fI
	wY = fK
	wZ = ko
	w0 = fK
	w1 = fK
	goto eU
e0:
	if 1073741823 < en {
		eo = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = en + 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kt = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kt {
		eo = cg
		goto aB
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ku
	if ku != 0 {
		eo = cg
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	eo = cg
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	a0 = eo
	goto bA
e1:
	kw = m.Env.PyNumber_Long(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kw
	if kw != 0 {
		goto e3
	}
	ep = 0
	w3 = a0
	w4 = fI
	w5 = kk
	w6 = ep
	w7 = ep
	w8 = ep
	w9 = ep
	goto eV
e5:
	AL = m.Env.PyObject_GetItem(m, l1, kA)
	a = m.M
	aD = AL
	goto e6
bC:
	er = *(*int32)(unsafe.Add(a, uint32(aD)))
	if kK != 0 {
		goto fc
	}
	if 1073741823 < er {
		goto bD
	}
	kL = er + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kL
	if kL != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bD:
	AQ = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[207])))
	kM = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < kM {
		kN = fM
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = kM + 1
	AR = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[207])))
	kN = AS
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kN
aC:
	kQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	AT = m.G9
	AU = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[217])))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if kQ == AT {
		goto fe
	}
	AV = m.G32
	if kQ != AV {
		goto ff
	}
fe:
	AW = Fn5019(m, l1, kR)
	a = m.M
	h = AW
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	if h != 0 {
		goto fh
	}
	K = 0
	L = K
	z = K
	A = b
	B = K
	C = K
	N = 507
	O = I
	P = kB
	Q = k
	R = K
	S = K
	T = K
	U = K
	V = l
	W = K
	D = K
	X = K
	Y = K
	Z = K
	aa = K
	ab = K
	ac = K
	ad = K
	ae = K
	af = K
	ag = K
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
e7:
	AM = m.G12
	if aD == AM {
		goto bE
	}
	AN = m.G11
	if aD == AN {
		goto bE
	}
	AO = m.G5
	if aD != AO {
		goto fi
	}
bE:
	AP = m.G12
	kK = base.B2i32(aD == AP)
	goto bC
fi:
	kC = 0
	kD = m.Env.PyObject_IsTrue(m, aD)
	a = m.M
	if kC <= kD {
		kK = kD
		goto bC
	}
	eq = 0
	kE = aD
	kF = eq
	kG = kC
	kH = eq
	kI = eq
	kJ = eq
	goto e8
fc:
	if 1073741823 < er {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = er + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	kO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kO {
		goto aC
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kP
	if kP != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto aC
ff:
	AX = m.Env.PyObject_GetItem(m, l1, kR)
	a = m.M
	h = AX
	goto fg
fh:
	kS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kS
	AY = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[218])))
	if h == kT {
		goto bF
	}
	kU = m.Env.PyUnicode_Contains(m, kT, h)
	a = m.M
	if 0 <= kU {
		goto fk
	}
	al = 0
	L = al
	z = al
	A = b
	B = al
	C = al
	N = 508
	O = I
	P = kS
	Q = k
	R = al
	S = al
	T = al
	U = al
	V = l
	W = al
	D = al
	X = al
	Y = al
	Z = al
	aa = al
	ab = al
	ac = al
	ad = al
	ae = al
	af = al
	ag = h
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
aD:
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kY
	A1 = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[219])))
	if h == kZ {
		goto bG
	}
	k0 = m.Env.PyUnicode_Contains(m, kZ, h)
	a = m.M
	if 0 <= k0 {
		goto fl
	}
	ao = 0
	L = ao
	z = ao
	A = b
	B = ao
	C = ao
	N = 510
	O = I
	P = kY
	Q = k
	R = ao
	S = ao
	T = ao
	U = ao
	V = l
	W = ao
	D = ao
	X = ao
	Y = ao
	Z = ao
	aa = ao
	ab = ao
	ac = ao
	ad = ao
	ae = ao
	af = a2
	ag = h
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
bH:
	*(*int32)(unsafe.Add(a, uint32(fO))) = kX + 1
	a2 = fO
	goto aD
bF:
	AZ = m.G12
	A0 = m.G11
	if fB != 0 {
		goto fm
	}
	es = AZ
fn:
	kW = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < kW {
		a2 = es
		goto aD
	}
	kX = kW
	fO = es
	goto bH
fk:
	if kU == 1 {
		goto bF
	}
	fN = m.G11
	kV = *(*int32)(unsafe.Add(a, uint32(fN)))
	if kV < 1073741824 {
		kX = kV
		fO = fN
		goto bH
	}
	a2 = fN
	goto aD
fm:
	es = A0
	goto fn
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	A3 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[220])))
	if l == k8 {
		goto aF
	}
	A4 = m.G5
	if l == A4 {
		c7 = cf
		goto x
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A6 = m.G20
	if A5 != A6 {
		goto fo
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A7 != 1 {
		c7 = cf
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fR = c3 & 32
	k9 = int32(uint32(c3)>>2) & 7
	if k9 == 1 {
		goto fp
	}
	if k9 != 2 {
		goto fq
	}
	if fR == 0 {
		goto fr
	}
	if c3&64 != 0 {
		goto fs
	}
	la = 28
ft:
	A8 = int32(*(*uint16)(unsafe.Add(a, uint32(l+la))))
	c4 = A8
y:
	if c4 == 61 {
		goto aF
	}
	c7 = cf
x:
	Bv = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[221])))
	if h == lo {
		goto bI
	}
	fU = 0
	lp = m.Env.PyUnicode_Contains(m, lo, h)
	a = m.M
	if fU <= lp {
		goto fu
	}
	iA = 519
	iB = fU
bJ:
	iC = iA
	iD = iB
	iE = 0
bK:
	bv = 0
	wy = bv
	wz = bv
	wA = bv
	wB = iC
	wC = iD
	wD = bv
	wE = iE
	wF = bv
	wG = bv
	wH = bv
	wI = bv
fv:
	iF = 0
	wJ = wy
	wK = wz
	wL = wA
	wM = wB
	wN = wC
	wO = wD
	wP = wE
	wQ = wF
	wR = wG
	wS = wH
	wT = wI
	wU = iF
	wV = iF
	wW = iF
fw:
	d8 = 0
	L = d8
	z = wJ
	A = b
	B = wK
	C = wL
	N = wM
	O = I
	P = wN
	Q = k
	R = wO
	S = wP
	T = wQ
	U = wR
	V = l
	W = wS
	D = wT
	X = wU
	Y = wV
	Z = wW
	aa = d8
	ab = d8
	ac = d8
	ad = d8
	ae = a7
	af = a2
	ag = h
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
bL:
	*(*int32)(unsafe.Add(a, uint32(k7))) = k6 + 1
	A2 = *(*int32)(unsafe.Add(a, uint32(k5)))
	a7 = A2
	goto aE
fx:
	k3 = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[222])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < k4 {
		a7 = fQ
		goto aE
	}
	k5 = k3 + 854828
	k6 = k4
	k7 = fQ
	goto bL
bG:
	k1 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[223])))
	k2 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741824 <= k2 {
		a7 = fP
		goto aE
	}
	k5 = k1 + 854188
	k6 = k2
	k7 = fP
	goto bL
fl:
	if k0 != 1 {
		goto fx
	}
	goto bG
bM:
	iA = 512
	iB = wx
	goto bJ
aF:
	Bh = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[212])))
	if k != lg {
		goto fy
	}
	ch = 1
m:
	c7 = ch | cf
	goto x
fo:
	le = 0
	Bg = m.Env.PyObject_RichCompare(m, l, k8, int32(2))
	a = m.M
	lf = Fn4966(m, Bg)
	a = m.M
	if lf < le {
		wx = le
		goto bM
	}
	if lf == 0 {
		c7 = cf
		goto x
	}
	goto aF
fq:
	if fR == 0 {
		goto fz
	}
	if c3&64 != 0 {
		goto fA
	}
	lc = 28
fB:
	ld = l + lc
fC:
	Bf = *(*int32)(unsafe.Add(a, uint32(ld)))
	c4 = Bf
	goto y
fr:
	Bc = *(*int32)(unsafe.Add(a, uint32(l)+28))
	Bd = int32(*(*uint16)(unsafe.Add(a, uint32(Bc))))
	c4 = Bd
	goto y
fp:
	if fR == 0 {
		goto fD
	}
	if c3&64 != 0 {
		goto fE
	}
	lb = 28
fF:
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(l+lb))))
	c4 = A9
	goto y
fs:
	la = 20
	goto ft
fD:
	Ba = *(*int32)(unsafe.Add(a, uint32(l)+28))
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(Ba))))
	c4 = Bb
	goto y
fE:
	lb = 20
	goto fF
fz:
	Be = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ld = Be
	goto fC
fA:
	lc = 20
	goto fB
fy:
	fS = 0
	Bi = m.G5
	if k == Bi {
		ch = fS
		goto m
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Bk = m.G20
	if Bj != Bk {
		goto fG
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if Bl != 1 {
		ch = fS
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fT = c5 & 32
	lh = int32(uint32(c5)>>2) & 7
	if lh == 1 {
		goto fH
	}
	if lh != 2 {
		goto fI
	}
	if fT == 0 {
		goto fJ
	}
	if c5&64 != 0 {
		goto fK
	}
	li = 28
fL:
	Bm = int32(*(*uint16)(unsafe.Add(a, uint32(k+li))))
	c6 = Bm
z:
	if c6 != 48 {
		ch = fS
		goto m
	}
	ch = 1
	goto m
fG:
	lm = 0
	Bu = m.Env.PyObject_RichCompare(m, k, lg, int32(2))
	a = m.M
	ln = Fn4966(m, Bu)
	a = m.M
	if ln < lm {
		wx = lm
		goto bM
	}
	ch = ln
	goto m
fI:
	if fT == 0 {
		goto fM
	}
	if c5&64 != 0 {
		goto fN
	}
	lk = 28
fO:
	ll = k + lk
fP:
	Bt = *(*int32)(unsafe.Add(a, uint32(ll)))
	c6 = Bt
	goto z
fJ:
	Bq = *(*int32)(unsafe.Add(a, uint32(k)+28))
	Br = int32(*(*uint16)(unsafe.Add(a, uint32(Bq))))
	c6 = Br
	goto z
fH:
	if fT == 0 {
		goto fQ
	}
	if c5&64 != 0 {
		goto fR
	}
	lj = 28
fS:
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(k+lj))))
	c6 = Bn
	goto z
fK:
	li = 20
	goto fL
fQ:
	Bo = *(*int32)(unsafe.Add(a, uint32(k)+28))
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(Bo))))
	c6 = Bp
	goto z
fR:
	lj = 20
	goto fS
fM:
	Bs = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ll = Bs
	goto fP
fN:
	lk = 20
	goto fO
bN:
	aM = 0
	L = aM
	z = aM
	A = b
	B = aM
	C = aM
	N = wu
	O = I
	P = wv
	Q = k
	R = aM
	S = ww
	T = aM
	U = aM
	V = l
	W = aM
	D = aM
	X = aM
	Y = aM
	Z = aM
	aa = aM
	ab = aM
	ac = aM
	ad = ap
	ae = a7
	af = a2
	ag = h
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
bO:
	bi = 0
	L = bi
	z = wl
	A = b
	B = wm
	C = wn
	N = wo
	O = I
	P = wp
	Q = k
	R = wq
	S = wr
	T = ws
	U = wt
	V = l
	W = bi
	D = bi
	X = bi
	Y = bi
	Z = bi
	aa = bi
	ab = bi
	ac = bi
	ad = b3
	ae = a7
	af = a2
	ag = h
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
bP:
	wl = wd
	wm = 0
	wn = we
	wo = wf
	wp = wg
	wq = wh
	wr = wi
	ws = wj
	wt = wk
	goto bO
bQ:
	iz = 0
	wd = iz
	we = iz
	wf = v8
	wg = v9
	wh = wa
	wi = wb
	wj = wc
	wk = iz
	goto bP
c:
	iy = 0
	v8 = bg
	v9 = iy
	wa = iy
	wb = bh
	wc = iy
	goto bQ
bR:
	El = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[224])))
	if x == eJ {
		dE = eJ
		goto aG
	}
	Em = m.G5
	if x == Em {
		goto aH
	}
	En = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Eo = m.G20
	if En != Eo {
		goto fT
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if Ep != 1 {
		goto aH
	}
	dC = *(*int32)(unsafe.Add(a, uint32(x)+16))
	g2 = dC & 32
	pB = int32(uint32(dC)>>2) & 7
	if pB == 1 {
		goto fU
	}
	if pB != 2 {
		goto fV
	}
	if g2 == 0 {
		goto fW
	}
	if dC&64 != 0 {
		goto fX
	}
	pC = 28
fY:
	Eq = int32(*(*uint16)(unsafe.Add(a, uint32(x+pC))))
	dD = Eq
A:
	if dD == 37 {
		dE = eJ
		goto aG
	}
aH:
	ED = m.G12
	if aF == ED {
		goto bS
	}
	EE = m.G11
	if aF == EE {
		goto bS
	}
	EF = m.G5
	if aF != EF {
		goto fZ
	}
bS:
	EG = m.G12
	pN = base.B2i32(aF == EG)
f0:
	if pN == 0 {
		goto f1
	}
	EH = m.G5
	if aQ != EH {
		eK = aQ
		goto f2
	}
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[225])))
	eK = EJ
f2:
	pO = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < pO {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = pO + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = eK
	g4 = 546
	g5 = 0
	ct = Fn4976(m, aW, i)
	a = m.M
	if ct != 0 {
		goto f4
	}
	g6 = 0
	pP = g4
	pQ = g6
	pR = g5
	pS = g6
	pT = g6
f5:
	g7 = 0
	vR = g7
	vS = g7
	vT = pP
	vU = pQ
	vV = pR
	vW = pS
	vX = pT
	vY = g7
f6:
	vZ = vR
	v0 = 0
	v1 = vS
	v2 = vT
	v3 = vU
	v4 = vV
	v5 = vW
	v6 = vX
	v7 = vY
f7:
	fp = 0
	L = i
	z = vZ
	A = c
	B = v0
	C = v1
	N = v2
	O = f
	P = v3
	Q = aU
	R = v4
	S = v5
	T = v6
	U = v7
	V = d
	W = fp
	D = fp
	X = fp
	Y = fp
	Z = a5
	aa = aF
	ab = aV
	ac = aG
	ad = aW
	ae = aQ
	af = aK
	ag = x
	ah = y
	ai = a6
	aj = aR
	ak = aL
	goto b
n:
	oH = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[226])))
	gO = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[227])))
	DH = *(*int32)(unsafe.Add(a, uint32(gO)+12))
	dx = m.Env.X_PyDict_GetItem_KnownHash(m, DG, gO, DH)
	a = m.M
	if dx == 0 {
		goto f8
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < oI {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = oI + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dx
	bo = dx
ga:
	DL = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[228])))
	DM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(DM)+72))
	if oM == 0 {
		goto gb
	}
	DN = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, l0, oL)
	a = m.M
	b4 = DN
gc:
	oN = 524
	oO = 0
	if b4 != 0 {
		goto gd
	}
	gQ = 0
	v8 = oN
	v9 = gQ
	wa = oO
	wb = gQ
	wc = gQ
	goto bQ
j:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn
	if bn != 0 {
		goto ge
	}
	oE = 0
	wu = 522
	wv = oE
	ww = oE
	goto bN
bT:
	dw = 0
	wy = dw
	wz = dw
	wA = dw
	wB = 529
	wC = oA
	wD = oB
	wE = oC
	wF = oD
	wG = dw
	wH = dw
	wI = e
	goto fv
bU:
	gN = 0
	oA = fU
	oB = gN
	oC = gN
	oD = gN
	goto bT
B:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f9
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f9
	ma = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[226])))
	ga = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[229])))
	Cl = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	df = m.Env.X_PyDict_GetItem_KnownHash(m, Ck, ga, Cl)
	a = m.M
	if df == f9 {
		goto gf
	}
	mb = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < mb {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = mb + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = df
	bj = df
gh:
	Cp = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[228])))
	Cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(Cq)+72))
	if mf == 0 {
		goto gi
	}
	Cr = m.T0[mf].(func(*base.Module, int32, int32) int32)(m, l0, me)
	a = m.M
	bV = Cr
gj:
	mg = 534
	mh = 0
	if bV != 0 {
		goto gk
	}
	gc = 0
	on = mg
	oo = gc
	op = mh
	oq = gc
	or = gc
gl:
	gD = 0
	os = gD
	ot = gD
	ou = on
	ov = oo
	ow = op
	ox = oq
	oy = or
	oz = gD
gm:
	gE = os
	gF = 0
	gG = ot
	gH = ou
	gI = ov
	gJ = ow
	gK = ox
	gL = oy
	gM = oz
bV:
	eD = 0
	wJ = gE
	wK = gF
	wL = gG
	wM = gH
	wN = gI
	wO = gJ
	wP = gK
	wQ = gL
	wR = gM
	wS = eD
	wT = eD
	wU = eD
	wV = eD
	wW = aJ
	goto fw
bW:
	l5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l5 {
		goto bX
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l6
	if l6 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bX:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	l7 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < l7 {
		de = f8
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = l7 + 1
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	de = Cj
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = de
	l8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < l8 {
		goto B
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = l9
	if l9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	goto B
gp:
	l4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l4 {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l4 + 1
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	goto bW
bY:
	f7 = 0
	oA = f7
	oB = l3
	oC = f7
	oD = f7
	goto bT
o:
	lX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lX {
		goto bZ
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lY
	if lY != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bZ:
	if dd == 0 {
		goto gp
	}
	eu = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eu
	if eu == 0 {
		goto bU
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	Cg = m.G34
	if Cf == Cg {
		l2 = eu
		goto gr
	}
	lZ = 0
	Ch = Fn5026(m, b+168)
	a = m.M
	if Ch < lZ {
		l3 = lZ
		goto bY
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+168))
	l2 = Ci
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l2
	goto bW
C:
	dd = base.B2i32(0 < et)
	goto o
aI:
	if dc == 0 {
		dd = fY
		goto o
	}
	if da&2 != 0 {
		goto gs
	}
	lW = dc
gt:
	et = lW
	goto C
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f6
	goto B
p:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU
	if bU != 0 {
		f6 = bU
		goto aJ
	}
	iC = 531
	iD = 0
	iE = fX
	goto bK
gu:
	lU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if lQ != 0 {
		goto gv
	}
	lV = lU
gw:
	Ce = m.Env.PyLong_FromLong(m, lV+1)
	a = m.M
	bU = Ce
	goto p
gx:
	Cc = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dc = Cc - Cd
	goto aI
gy:
	lS = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if lA != 0 {
		goto gz
	}
	lT = lS
gA:
	Cb = m.Env.PyLong_FromLong(m, lT+-2)
	a = m.M
	bn = Cb
	goto j
gB:
	BV = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[218])))
	if h == lC {
		goto b0
	}
	fX = 0
	lD = m.Env.PyUnicode_Contains(m, lC, h)
	a = m.M
	if fX <= lD {
		goto gC
	}
	iC = 530
	iD = 0
	iE = fX
	goto bK
bI:
	ap = m.Env.PyNumber_Negative(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	if ap != 0 {
		goto gD
	}
	iA = 520
	iB = 0
	goto bJ
fu:
	if lp != 1 {
		goto gB
	}
	goto bI
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Bw = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[224])))
	if h == lq {
		goto aK
	}
	Bx = m.G5
	if h != Bx {
		goto gE
	}
	b3 = ap
	goto n
aK:
	ly = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	BK = m.G34
	BL = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[230])))
	if ly != BK {
		goto gF
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if fW&1 == 0 {
		goto gG
	}
	BM = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	bn = BM
	goto j
gE:
	By = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Bz = m.G20
	if By != Bz {
		goto gH
	}
	BA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if BA == 1 {
		goto gI
	}
	b3 = ap
	goto n
gH:
	lw = 0
	BJ = m.Env.PyObject_RichCompare(m, h, lq, int32(2))
	a = m.M
	lx = Fn4966(m, BJ)
	a = m.M
	if lw <= lx {
		goto gJ
	}
	wu = 521
	wv = lw
	ww = 0
	goto bN
gI:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fV = c8 & 32
	lr = int32(uint32(c8)>>2) & 7
	if lr == 1 {
		goto gK
	}
	if lr != 2 {
		goto gL
	}
	if fV == 0 {
		goto gM
	}
	if c8&64 != 0 {
		goto gN
	}
	ls = 28
gO:
	BB = int32(*(*uint16)(unsafe.Add(a, uint32(h+ls))))
	c9 = BB
D:
	if c9 == 37 {
		goto aK
	}
	b3 = ap
	goto n
gL:
	if fV == 0 {
		goto gP
	}
	if c8&64 != 0 {
		goto gQ
	}
	lu = 28
gR:
	lv = h + lu
gS:
	BI = *(*int32)(unsafe.Add(a, uint32(lv)))
	c9 = BI
	goto D
gM:
	BF = *(*int32)(unsafe.Add(a, uint32(h)+28))
	BG = int32(*(*uint16)(unsafe.Add(a, uint32(BF))))
	c9 = BG
	goto D
gK:
	if fV == 0 {
		goto gT
	}
	if c8&64 != 0 {
		goto gU
	}
	lt = 28
gV:
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(h+lt))))
	c9 = BC
	goto D
gN:
	ls = 20
	goto gO
gT:
	BD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(BD))))
	c9 = BE
	goto D
gU:
	lt = 20
	goto gV
gP:
	BH = *(*int32)(unsafe.Add(a, uint32(h)+28))
	lv = BH
	goto gS
gQ:
	lu = 20
	goto gR
gJ:
	if lx != 0 {
		goto aK
	}
	b3 = ap
	goto n
gF:
	BS = m.G33
	if ly != BS {
		goto gW
	}
	I6 = *(*float64)(unsafe.Add(a, uint32(ap)+8))
	BT = m.Env.PyFloat_FromDouble(m, base.F64_add(I6, float64(-2)))
	a = m.M
	bn = BT
	goto j
gG:
	lA = fW & 2
	lB = int32(uint32(fW) >> 3)
	if lB == 1 {
		goto gy
	}
	if lB != 2 {
		goto gX
	}
	IU = int64(*(*uint32)(unsafe.Add(a, uint32(ap)+16)))
	IV = int64(*(*uint32)(unsafe.Add(a, uint32(ap)+12)))
	yA = IU<<30 | IV
	if lA != 0 {
		goto gY
	}
	yB = yA
gZ:
	BN = m.Env.PyLong_FromLongLong(m, yB+-2)
	a = m.M
	bn = BN
	goto j
gX:
	BO = m.G34
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+48))
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+4))
	BR = m.T0[BQ].(func(*base.Module, int32, int32) int32)(m, ap, lz)
	a = m.M
	bn = BR
	goto j
gY:
	yB = 0 - yA
	goto gZ
gW:
	BU = m.Env.PyNumber_InPlaceSubtract(m, ap, lz)
	a = m.M
	bn = BU
	goto j
g0:
	lO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B1 = m.G34
	B2 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[231])))
	if lO != B1 {
		goto g1
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f5&1 == 0 {
		goto g2
	}
	lP = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lP {
		f6 = ci
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = lP + 1
	f6 = ci
	goto aJ
b0:
	lE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lE {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lE + 1
g3:
	a3 = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a3
	if a3 == 0 {
		goto bU
	}
	BW = m.G5
	if e == BW {
		goto b1
	}
	BX = m.G5
	if a3 == BX {
		goto b1
	}
	fY = 0
	if a3 == e {
		dd = fY
		goto o
	}
	da = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if da != fZ {
		goto g4
	}
	db = int32(uint32(da) >> 3)
g5:
	if db == 0 {
		dd = fY
		goto o
	}
	if db == 1 {
		goto gx
	}
	lK = db<<2 + 8
	f1 = a3 + lK
	f2 = e + lK
	f3 = db
g6:
	BY = *(*int32)(unsafe.Add(a, uint32(f1)))
	BZ = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = BY - BZ
	if uint32(f3) < 2 {
		dc = f4
		goto aI
	}
	lL = -4
	if f4 == 0 {
		f1 = f1 + lL
		f2 = f2 + lL
		f3 = f3 + -1
		goto g6
	}
	dc = f4
	goto aI
gC:
	if lD != 1 {
		goto g0
	}
	goto b0
b1:
	lM = 0
	B0 = m.Env.PyObject_RichCompare(m, a3, e, int32(4))
	a = m.M
	lN = Fn4966(m, B0)
	a = m.M
	if lM <= lN {
		dd = lN
		goto o
	}
	l3 = lM
	goto bY
g4:
	lF = 3
	f0 = da & lF
	lG = fZ & lF
	if !(uint32(f0) <= uint32(lG)) {
		et = -1
		goto C
	}
	if !(uint32(lG) <= uint32(f0)) {
		et = 1
		goto C
	}
	lH = 3
	lI = int32(uint32(da) >> (uint(lH) % 32))
	lJ = (lI - int32(uint32(fZ)>>(uint(lH)%32))) * (1 - f0)
	if lJ != 0 {
		et = lJ
		goto C
	}
	db = lI
	goto g5
g1:
	B8 = m.G33
	if lO != B8 {
		goto g7
	}
	I7 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	B9 = m.Env.PyFloat_FromDouble(m, base.F64_add(I7, float64(1)))
	a = m.M
	bU = B9
	goto p
g2:
	lQ = f5 & 2
	lR = int32(uint32(f5) >> 3)
	if lR == 1 {
		goto gu
	}
	if lR != 2 {
		goto g8
	}
	IW = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	IX = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	yC = IW<<30 | IX
	if lQ != 0 {
		goto g9
	}
	yD = yC
ha:
	B3 = m.Env.PyLong_FromLongLong(m, yD+1)
	a = m.M
	bU = B3
	goto p
g8:
	B4 = m.G34
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)+48))
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	B7 = m.T0[B6].(func(*base.Module, int32, int32) int32)(m, e, ci)
	a = m.M
	bU = B7
	goto p
g9:
	yD = 0 - yC
	goto ha
g7:
	Ca = m.Env.PyNumber_Add(m, e, ci)
	a = m.M
	bU = Ca
	goto p
gz:
	lT = 0 - lS
	goto gA
gv:
	lV = 0 - lU
	goto gw
gs:
	lW = 0 - dc
	goto gt
e:
	gC = 0
	on = b1
	oo = gC
	op = gC
	oq = b2
	or = gC
	goto gl
gf:
	mc = m.Env.PyErr_Occurred(m)
	a = m.M
	if mc == 0 {
		goto b2
	}
	Cm = m.G15
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)))
	Co = m.Env.PyErr_GivenExceptionMatches(m, mc, Cn)
	a = m.M
	if Co != 0 {
		goto hb
	}
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = md
	b1 = 533
	b2 = md
	goto e
b2:
	gb = Fn4855(m, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gb
	if gb != 0 {
		bj = gb
		goto gh
	}
	b1 = 533
	b2 = 0
	goto e
hb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b2
gi:
	Cs = m.Env.PyObject_GetAttr(m, l0, me)
	a = m.M
	bV = Cs
	goto gj
gk:
	Ct = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[232])))
	Cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(Cu)+72))
	if mj == 0 {
		goto hc
	}
	Cv = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, l0, mi)
	a = m.M
	cj = Cv
hd:
	if cj != 0 {
		goto he
	}
	ck = 0
	gE = ck
	gF = bV
	gG = ck
	gH = mg
	gI = ck
	gJ = mh
	gK = ck
	gL = ck
	gM = ck
	goto bV
hc:
	Cw = m.Env.PyObject_GetAttr(m, l0, mi)
	a = m.M
	cj = Cw
	goto hd
he:
	Cx = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	Cy = m.G21
	if Cx == Cy {
		goto hf
	}
	dg = bj
	mo = b + 128 | 4
	mp = -2147483645
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Cz
	CA = Fn4845(m, dg, mo, mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = CA
	ew = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ew == 0 {
		goto aL
	}
	mq = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < mq {
		goto aL
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = mr
	if mr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	ms = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ms {
		goto b3
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = mt
	if mt != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
b3:
	mu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mu {
		goto b4
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mv
	if mv != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b4:
	mw = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mw {
		goto b5
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mx
	if mx != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
b5:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dh
	bW = 533
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a4 == dh {
		b1 = bW
		b2 = dh
		goto e
	}
	my = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	CB = m.G31
	if my == CB {
		goto hh
	}
	CC = m.G30
	if my != CC {
		goto hi
	}
	mz = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if mz != 3 {
		dj = mz
		goto b6
	}
	mA = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	di = *(*int32)(unsafe.Add(a, uint32(mA)))
	mB = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < mB {
		ge = mA
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = mB + 1
	CD = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ge = CD
hj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = di
	ex = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < mC {
		mD = ge
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = mC + 1
	CE = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	mD = CE
hk:
	gf = *(*int32)(unsafe.Add(a, uint32(mD)+8))
	mE = *(*int32)(unsafe.Add(a, uint32(gf)))
	if mE <= 1073741823 {
		mL = mE
		mM = ex
		mN = di
		gi = gf
		goto b7
	}
	dl = ex
	dm = di
	dn = gf
b8:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mO = *(*int32)(unsafe.Add(a, uint32(gj)))
	if mO <= 1073741823 {
		goto hl
	}
	dr = b + 172
	bk = dl
	bl = dm
	ax = dn
E:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(dr))) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eA
	CV = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[233])))
	if h == m5 {
		goto b9
	}
	m6 = m.Env.PyUnicode_Contains(m, m5, h)
	a = m.M
	if 0 <= m6 {
		goto hm
	}
	gv = 536
ca:
	bX = 0
	nB = bX
	nC = b
	nD = bX
	nE = bX
	nF = gv
	nG = I
	nH = bX
	nI = k
	nJ = bX
	nK = eA
	nL = bX
	nM = bX
	nN = l
	nO = aJ
	nP = bk
	nQ = bl
	nR = ax
	nS = a7
	nT = a2
	nU = h
	nV = a1
	nW = e
	nX = aC
	nY = aA
hn:
	co = 0
	L = co
	z = nB
	A = nC
	B = nD
	C = nE
	N = nF
	O = nG
	P = nH
	Q = nI
	R = nJ
	S = nK
	T = nL
	U = nM
	V = nN
	W = co
	D = co
	X = co
	Y = co
	Z = nO
	aa = co
	ab = nP
	ac = nQ
	ad = nR
	ae = nS
	af = nT
	ag = nU
	ah = nV
	ai = nW
	aj = nX
	ak = nY
	goto b
hf:
	gd = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gd
	ev = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < mk {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = mk + 1
ho:
	ml = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ml {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = ml + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ev
	mm = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mm {
		goto cb
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mn
	if mn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cb:
	dg = ev
	mo = b + 128
	mp = 4
	goto hg
aM:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ok = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < ok {
		goto cc
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = ol
	if ol != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
cc:
	om = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = om
	DB = Fn4858(m)
	a = m.M
	if DB != 0 {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gy
	DC = m.G1
	DD = m.G24
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	DF = m.Env.PyErr_Format(m, DE, DC+48057, b+112)
	a = m.M
hq:
	dv = 0
	os = gA
	ot = dv
	ou = bW
	ov = dv
	ow = dv
	ox = om
	oy = dv
	oz = dv
	goto gm
cd:
	m.Env.X_Py_Dealloc(m, m0)
	a = m.M
	dr = m1
	bk = m2
	bl = m3
	ax = m4
	goto E
hl:
	mY = mO + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = mY
	mZ = b + 172
	if mY != 0 {
		dr = mZ
		bk = dl
		bl = dm
		ax = dn
		goto E
	}
	m0 = gj
	m1 = mZ
	m2 = dl
	m3 = dm
	m4 = dn
	goto cd
hi:
	mP = m.Env.PyObject_GetIter(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mP
	if mP == 0 {
		b1 = bW
		b2 = dh
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mQ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < mQ {
		goto ce
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = mR
	if mR != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
ce:
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	CM = *(*int32)(unsafe.Add(a, uint32(mT)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(CM)+112))
	do = m.T0[ez].(func(*base.Module, int32) int32)(m, mT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = do
	CN = m.G1
	if do != 0 {
		goto hr
	}
	gy = CN + 24961
	gz = 0
	gA = mS
	goto aM
b7:
	*(*int32)(unsafe.Add(a, uint32(gi))) = mL + 1
	dl = mM
	dm = mN
	dn = gi
	goto b8
hs:
	dk = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	mI = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < mI {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = mI + 1
ht:
	ey = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	mJ = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < mJ {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = mJ + 1
hu:
	gh = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	mK = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741824 <= mK {
		dl = ey
		dm = dk
		dn = gh
		goto b8
	}
	mL = mK
	mM = ey
	mN = dk
	gi = gh
	goto b7
b6:
	if dj < 4 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	CF = m.G1
	CG = m.G24
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	CI = m.Env.PyErr_Format(m, CH, CF+94881, b+80)
	a = m.M
	b1 = bW
	b2 = dh
	goto e
hh:
	mF = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if mF == 3 {
		goto hs
	}
	dj = mF
	goto b6
hv:
	gg = 0
	if dj < gg {
		b1 = bW
		b2 = gg
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dj
	mG = m.G1
	if dj == 1 {
		goto hw
	}
	mH = 24961
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mG + mH
	CJ = m.G24
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	CL = m.Env.PyErr_Format(m, CK, mG+48057, b+96)
	a = m.M
	b1 = bW
	b2 = gg
	goto e
hw:
	mH = 95378
	goto hx
hr:
	CO = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cl = m.T0[ez].(func(*base.Module, int32) int32)(m, CP)
	a = m.M
	if cl == 0 {
		gy = CO + 95378
		gz = 1
		gA = 0
		goto aM
	}
	CQ = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dp = m.T0[ez].(func(*base.Module, int32) int32)(m, CR)
	a = m.M
	if dp == 0 {
		gy = CQ + 24961
		gz = 2
		gA = cl
		goto aM
	}
	mU = 0
	CS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	CT = m.T0[ez].(func(*base.Module, int32) int32)(m, CS)
	a = m.M
	CU = Fn4853(m, CT, 3)
	a = m.M
	if !(mU <= CU) {
		dq = 0
		gE = cl
		gF = dp
		gG = dq
		gH = bW
		gI = dq
		gJ = mU
		gK = dq
		gL = dq
		gM = dq
		goto bV
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mV = *(*int32)(unsafe.Add(a, uint32(gl)))
	if !(mV <= 1073741823) {
		dr = b + 164
		bk = cl
		bl = do
		ax = dp
		goto E
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = mW
	mX = b + 164
	if mW == 0 {
		m0 = gl
		m1 = mX
		m2 = cl
		m3 = do
		m4 = dp
		goto cd
	}
	dr = mX
	bk = cl
	bl = do
	ax = dp
	goto E
f:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Dl = m.G12
	if bZ == Dl {
		goto cf
	}
	Dm = m.G11
	if bZ == Dm {
		goto cf
	}
	Dn = m.G5
	if bZ != Dn {
		goto hy
	}
cf:
	Do = m.G12
	n7 = base.B2i32(bZ == Do)
hz:
	if n7 == 0 {
		goto hA
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	Dp = m.G34
	Dq = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[231])))
	if n8 != Dp {
		goto hB
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if gw&1 == 0 {
		goto hC
	}
	Dr = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	b0 = Dr
q:
	if b0 != 0 {
		of = b0
		goto cg
	}
hD:
	gx = 0
	og = 540
	oh = gx
	oi = gx
	oj = gx
hE:
	a9 = 0
	L = a9
	z = a9
	A = b
	B = a9
	C = a9
	N = og
	O = I
	P = oh
	Q = k
	R = a9
	S = oi
	T = oj
	U = a9
	V = l
	W = a9
	D = a9
	X = a9
	Y = a9
	Z = aJ
	aa = bZ
	ab = bk
	ac = bl
	ad = ax
	ae = a7
	af = a2
	ag = h
	ah = a1
	ai = e
	aj = aC
	ak = aA
	goto b
hF:
	nZ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nZ {
		goto ch
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = n0
	if n0 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ch:
	n1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < n1 {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = n1 + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bY
	n2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < n2 {
		goto f
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = n3
	if n3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto f
ci:
	eC = 0
	nB = eC
	nC = b
	nD = nw
	nE = eC
	nF = nx
	nG = I
	nH = ny
	nI = k
	nJ = eC
	nK = nz
	nL = nA
	nM = eC
	nN = l
	nO = aJ
	nP = bk
	nQ = bl
	nR = ax
	nS = a7
	nT = a2
	nU = h
	nV = a1
	nW = e
	nX = aC
	nY = aA
	goto hn
hH:
	Dj = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[234])))
	bY = Fn5027(m, cn, Dk)
	a = m.M
	if bY != 0 {
		goto hF
	}
	nv = 0
	nw = cn
	nx = ns
	ny = nv
	nz = eA
	nA = nv
	goto ci
hI:
	if 1073741823 < eB {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eB + 1
hJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ay
	nt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < nt {
		goto f
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nu
	if nu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
hK:
	CZ = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[235])))
	C0 = m.G5
	if bm == C0 {
		goto F
	}
	C1 = m.G11
	if ax == bm {
		ay = C1
		a8 = 0
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	C2 = m.G33
	if m8 != C2 {
		goto hL
	}
	cY = *(*float64)(unsafe.Add(a, uint32(ax)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if 15 < uint32(gm) {
		goto hM
	}
	m9 = 1
	C3 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	C4 = m.G12
	if base.F64_gt(cY, base.F64_convert_i32_s(C3*(m9-gm&3))) != 0 {
		ay = C4
		a8 = m9
		goto d
	}
aN:
	Di = m.G11
	ay = Di
	a8 = 0
d:
	eB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if a8 != 0 {
		goto hI
	}
	if 1073741823 < eB {
		goto cj
	}
	nr = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nr
	if nr != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cj:
	ns = 538
	cn = Fn4987(m, ax, aJ)
	a = m.M
	if cn != 0 {
		goto hH
	}
	gv = ns
	goto ca
b9:
	CW = m.G12
	m7 = *(*int32)(unsafe.Add(a, uint32(CW)))
	if 1073741823 < m7 {
		goto hN
	}
	CX = m.G12
	*(*int32)(unsafe.Add(a, uint32(CX))) = m7 + 1
hN:
	CY = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = CY
	goto f
hm:
	if m6 != 1 {
		goto hK
	}
	goto b9
aO:
	nn = m.G12
	gu = base.B2i32(aS == nn)
	if aS == nn {
		ay = aS
		a8 = gu
		goto d
	}
	Dg = m.G11
	if aS == Dg {
		ay = aS
		a8 = gu
		goto d
	}
	Dh = m.G5
	if aS == Dh {
		ay = aS
		a8 = gu
		goto d
	}
	no = 0
	np = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if no <= np {
		ay = aS
		a8 = np
		goto d
	}
	nq = 0
	nw = aS
	nx = 537
	ny = nq
	nz = nq
	nA = no
	goto ci
F:
	nm = m.Env.PyObject_RichCompare(m, ax, bm, int32(4))
	a = m.M
	if nm != 0 {
		aS = nm
		goto aO
	}
	gv = 537
	goto ca
hL:
	C8 = m.G34
	if m8 != C8 {
		goto F
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if ds != gn {
		goto hO
	}
	dt = int32(uint32(ds) >> 3)
hP:
	if dt == 0 {
		goto aP
	}
	if dt == 1 {
		goto hQ
	}
	nh = dt<<2 + 8
	gq = ax + nh
	gr = bm + nh
	gs = dt
hR:
	Da = *(*int32)(unsafe.Add(a, uint32(gq)))
	Db = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = Da - Db
	if uint32(gs) < 2 {
		du = gt
		goto ck
	}
	ni = -4
	if gt == 0 {
		gq = gq + ni
		gr = gr + ni
		gs = gs + -1
		goto hR
	}
	du = gt
ck:
	if du == 0 {
		goto aP
	}
	if ds&2 != 0 {
		goto hS
	}
	nj = du
hT:
	nk = nj
hU:
	De = m.G12
	if 0 < nk {
		cm = De
		goto cl
	}
aP:
	Df = m.G11
	cm = Df
cl:
	nl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < nl {
		aS = cm
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = nl + 1
	aS = cm
	goto aO
hM:
	if uint64(base.I64_reinterpret_f64(cY)<<1) < 18437736874454810624 {
		goto hV
	}
	C5 = m.G12
	if base.F64_gt(cY, float64(0)) == 0 {
		goto aN
	}
	ay = C5
	a8 = 1
	goto d
hV:
	na = gm & 3
	if base.F64_ge(cY, float64(0)) == 0 {
		goto hW
	}
	nb = 1
	C6 = m.G12
	if uint32(nb) < uint32(na) {
		ay = C6
		a8 = nb
		goto d
	}
	if base.F64_lt(cY, float64(1.073741824e+09)) != 0 {
		goto aN
	}
	goto F
hW:
	if na == 0 {
		goto aN
	}
	C7 = m.G12
	if base.F64_gt(cY, float64(-1.073741824e+09)) == 0 {
		goto F
	}
	ay = C7
	a8 = 1
	goto d
hO:
	nc = 3
	gp = ds & nc
	nd = gn & nc
	if uint32(nd) < uint32(gp) {
		goto aP
	}
	C9 = m.G12
	if uint32(gp) < uint32(nd) {
		cm = C9
		goto cl
	}
	ne = 3
	nf = int32(uint32(ds) >> (uint(ne) % 32))
	ng = (nf - int32(uint32(gn)>>(uint(ne)%32))) * (1 - gp)
	if ng != 0 {
		nk = ng
		goto hU
	}
	dt = nf
	goto hP
hQ:
	Dc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Dd = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	du = Dc - Dd
	goto ck
hS:
	nj = 0 - du
	goto hT
hy:
	n4 = 0
	n5 = m.Env.PyObject_IsTrue(m, bZ)
	a = m.M
	if n4 <= n5 {
		n7 = n5
		goto hz
	}
	n6 = 0
	og = 540
	oh = n6
	oi = n4
	oj = n6
	goto hE
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	i = of
	c = b
	f = I
	aU = k
	d = l
	a5 = aJ
	aF = bZ
	aV = bk
	aG = bl
	aW = ax
	aQ = a7
	aK = a2
	x = h
	y = a1
	a6 = e
	aR = aC
	aL = aA
	goto bR
hX:
	od = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if oa != 0 {
		goto hY
	}
	oe = od
hZ:
	DA = m.Env.PyLong_FromLong(m, oe+-1)
	a = m.M
	b0 = DA
	goto q
hA:
	oc = m.Env.PyNumber_Negative(m, ax)
	a = m.M
	if oc == 0 {
		goto hD
	}
	of = oc
	goto cg
hB:
	Dx = m.G33
	if n8 != Dx {
		goto h0
	}
	I8 = *(*float64)(unsafe.Add(a, uint32(aJ)+8))
	Dy = m.Env.PyFloat_FromDouble(m, base.F64_add(I8, float64(-1)))
	a = m.M
	b0 = Dy
	goto q
hC:
	oa = gw & 2
	ob = int32(uint32(gw) >> 3)
	if ob == 1 {
		goto hX
	}
	if ob != 2 {
		goto h1
	}
	IY = int64(*(*uint32)(unsafe.Add(a, uint32(aJ)+16)))
	IZ = int64(*(*uint32)(unsafe.Add(a, uint32(aJ)+12)))
	yE = IY<<30 | IZ
	if oa != 0 {
		goto h2
	}
	yF = yE
h3:
	Ds = m.Env.PyLong_FromLongLong(m, yF+-1)
	a = m.M
	b0 = Ds
	goto q
h1:
	Dt = m.G34
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+48))
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)+4))
	Dw = m.T0[Dv].(func(*base.Module, int32, int32) int32)(m, aJ, n9)
	a = m.M
	b0 = Dw
	goto q
h2:
	yF = 0 - yE
	goto h3
h0:
	Dz = m.Env.PyNumber_Subtract(m, aJ, n9)
	a = m.M
	b0 = Dz
	goto q
hY:
	oe = 0 - od
	goto hZ
ge:
	oF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < oF {
		goto cm
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = oG
	if oG != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	b3 = bn
	goto n
f8:
	oJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if oJ == 0 {
		goto cn
	}
	DI = m.G15
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	DK = m.Env.PyErr_GivenExceptionMatches(m, oJ, DJ)
	a = m.M
	if DK != 0 {
		goto h4
	}
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oK
	bg = 523
	bh = oK
	goto c
cn:
	gP = Fn4855(m, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gP
	if gP != 0 {
		bo = gP
		goto ga
	}
	bg = 523
	bh = 0
	goto c
h4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cn
gb:
	DO = m.Env.PyObject_GetAttr(m, l0, oL)
	a = m.M
	b4 = DO
	goto gc
gd:
	DP = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[232])))
	DQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(DQ)+72))
	if oQ == 0 {
		goto h5
	}
	DR = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, l0, oP)
	a = m.M
	cp = DR
h6:
	if cp != 0 {
		goto h7
	}
	dy = 0
	wd = b4
	we = dy
	wf = oN
	wg = dy
	wh = oO
	wi = dy
	wj = dy
	wk = dy
	goto bP
h5:
	DS = m.Env.PyObject_GetAttr(m, l0, oP)
	a = m.M
	cp = DS
	goto h6
h7:
	DT = m.G11
	DU = m.G12
	if jM != 0 {
		goto h8
	}
	eE = DT
h9:
	oR = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < oR {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = oR + 1
ia:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eE
	DV = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	DW = m.G21
	if DV == DW {
		goto ib
	}
	oW = -2147483644
	dz = bo
	cq = 0
	oX = b + 128 | 4
ic:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	DX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = DX
	DY = Fn4845(m, dz, oX, oW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = DY
	if cq == 0 {
		goto aQ
	}
	oY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < oY {
		goto aQ
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = oZ
	if oZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aQ:
	o0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < o0 {
		goto co
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = o1
	if o1 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
co:
	o2 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < o2 {
		goto cp
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = o3
	if o3 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cp:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	o4 = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < o4 {
		goto cq
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = o5
	if o5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
cq:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eG
	o6 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < o6 {
		goto cr
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = o7
	if o7 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cr:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o8
	bp = 523
	bd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bd == o8 {
		bg = bp
		bh = eG
		goto c
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	DZ = m.G31
	if o9 == DZ {
		goto id
	}
	D0 = m.G30
	if o9 != D0 {
		goto ie
	}
	pa = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if pa != 2 {
		dA = pa
		goto cs
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(pb)))
	pc = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < pc {
		pd = pb
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = pc + 1
	D1 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	pd = D1
ig:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eH
	gT = *(*int32)(unsafe.Add(a, uint32(pd)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < pe {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = pe + 1
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gT
	gW = eH
ct:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pk = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < pk {
		goto cu
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = pl
	if pl != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eI = gW
aR:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g1
	Eg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g1
	Eh = m.G11
	py = *(*int32)(unsafe.Add(a, uint32(Eh)))
	if 1073741823 < py {
		goto ii
	}
	Ei = m.G11
	*(*int32)(unsafe.Add(a, uint32(Ei))) = py + 1
ii:
	pz = *(*int32)(unsafe.Add(a, uint32(e)))
	Ej = m.G11
	if 1073741823 < pz {
		pA = Ej
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = pz + 1
	Ek = m.G11
	pA = Ek
ij:
	i = e
	c = b
	f = I
	aU = k
	d = l
	a5 = g1
	aF = pA
	aV = Eg
	aG = eI
	aW = b3
	aQ = a7
	aK = a2
	x = h
	y = a1
	a6 = e
	aR = aC
	aL = aA
	goto bR
h8:
	eE = DU
	goto h9
ib:
	eF = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	oS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < oS {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = oS + 1
ik:
	oT = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < oT {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = oT + 1
il:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eF
	oU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < oU {
		goto cv
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = oV
	if oV != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cv:
	oW = 5
	dz = eF
	cq = gR
	oX = b + 128
	goto ic
ie:
	aT = m.Env.PyObject_GetIter(m, bd)
	a = m.M
	if aT == 0 {
		bg = bp
		bh = eG
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pm = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < pm {
		goto cw
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = pn
	if pn != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
cw:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gZ
	D9 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(D9)+112))
	cr = m.T0[g0].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cr
	if cr == gZ {
		pp = gZ
		goto im
	}
	po = m.T0[g0].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = po
	if po != 0 {
		goto in
	}
	pp = 1
im:
	pq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pq {
		goto cx
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = pr
	if pr != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cx:
	ps = 0
	Ea = Fn4858(m)
	a = m.M
	if Ea != 0 {
		bg = bp
		bh = ps
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pp
	pt = m.G1
	if cr != 0 {
		goto io
	}
	pu = 24961
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pt + pu
	Eb = m.G24
	Ec = *(*int32)(unsafe.Add(a, uint32(Eb)))
	Ed = m.Env.PyErr_Format(m, Ec, pt+48057, b+64)
	a = m.M
	bg = bp
	bh = ps
	goto c
iq:
	dB = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dB
	pi = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < pi {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = pi + 1
ir:
	gV = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gV
	pj = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < pj {
		gW = dB
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = pj + 1
	gW = dB
	goto ct
cs:
	if dA < 3 {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	D2 = m.G1
	D3 = m.G24
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)))
	D5 = m.Env.PyErr_Format(m, D4, D2+94881, b+32)
	a = m.M
	bg = bp
	bh = eG
	goto c
id:
	pf = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if pf == 2 {
		goto iq
	}
	dA = pf
	goto cs
is:
	gU = 0
	if dA < gU {
		bg = bp
		bh = gU
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dA
	pg = m.G1
	if dA == 1 {
		goto it
	}
	ph = 24961
iu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pg + ph
	D6 = m.G24
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)))
	D8 = m.Env.PyErr_Format(m, D7, pg+48057, b+48)
	a = m.M
	bg = bp
	bh = gU
	goto c
it:
	ph = 95378
	goto iu
in:
	pv = 0
	Ee = m.T0[g0].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	Ef = Fn4853(m, Ee, 2)
	a = m.M
	if pv <= Ef {
		goto iv
	}
	cs = 0
	wl = cs
	wm = aT
	wn = cs
	wo = bp
	wp = cs
	wq = pv
	wr = cs
	ws = cs
	wt = cs
	goto bO
io:
	pu = 95378
	goto ip
iv:
	pw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pw {
		eI = cr
		goto aR
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = px
	if px != 0 {
		eI = cr
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	eI = cr
	goto aR
g:
	p1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	EP = m.G34
	EQ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[231])))
	if p1 != EP {
		goto iw
	}
	ha = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ha&1 == 0 {
		goto ix
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < p2 {
		aN = cw
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = p2 + 1
	aN = cw
cy:
	hb = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	E0 = m.G20
	if hb != E0 {
		goto iy
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if p7 <= 1073741823 {
		goto iz
	}
	ba = aN
aS:
	qa = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = Fd
	Fe = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = Fe
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ba
	qb = 552
	Ff = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	qc = 2
	qd = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	cy = Fn4996(m, c+152, 3, Ff+qc, qd<<25>>31+int32(uint32(qd)>>(uint(qc)%32))&7)
	a = m.M
	if cy != 0 {
		goto iA
	}
	b6 = 0
	qq = b6
	qr = ba
	qs = b6
	qt = qb
	qu = b6
	qv = b6
	qw = b6
	qx = b6
	qy = b6
iB:
	hd = 0
	L = i
	z = qq
	A = c
	B = qr
	C = qs
	N = qt
	O = f
	P = qu
	Q = aU
	R = qv
	S = qw
	T = qx
	U = qy
	V = d
	W = hd
	D = hd
	X = hd
	Y = aH
	Z = a5
	aa = aF
	ab = aV
	ac = aG
	ad = aW
	ae = aQ
	af = aK
	ag = x
	ah = y
	ai = a6
	aj = aR
	ak = aL
	goto b
f1:
	EM = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[207])))
	p0 = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < p0 {
		aH = g9
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = p0 + 1
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[207])))
	aH = EO
	goto g
f4:
	EK = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[237])))
	cu = m.Env.PyObject_Format(m, ct, EL)
	a = m.M
	if cu != 0 {
		goto iC
	}
	dF = 0
	vR = ct
	vS = dF
	vT = g4
	vU = dF
	vV = g5
	vW = dF
	vX = dF
	vY = dF
	goto f6
cz:
	g3 = 0
	pP = pL
	pQ = g3
	pR = g3
	pS = g3
	pT = pM
	goto f5
aG:
	pI = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pI {
		aH = dE
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = pI + 1
	EB = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[224])))
	aH = EC
	goto g
fT:
	pG = 0
	Ey = m.Env.PyObject_RichCompare(m, x, eJ, int32(2))
	a = m.M
	pH = Fn4966(m, Ey)
	a = m.M
	if pG <= pH {
		goto iD
	}
	pL = 543
	pM = pG
	goto cz
fV:
	if g2 == 0 {
		goto iE
	}
	if dC&64 != 0 {
		goto iF
	}
	pE = 28
iG:
	pF = x + pE
iH:
	Ex = *(*int32)(unsafe.Add(a, uint32(pF)))
	dD = Ex
	goto A
fW:
	Eu = *(*int32)(unsafe.Add(a, uint32(x)+28))
	Ev = int32(*(*uint16)(unsafe.Add(a, uint32(Eu))))
	dD = Ev
	goto A
fU:
	if g2 == 0 {
		goto iI
	}
	if dC&64 != 0 {
		goto iJ
	}
	pD = 28
iK:
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(x+pD))))
	dD = Er
	goto A
fX:
	pC = 20
	goto fY
iI:
	Es = *(*int32)(unsafe.Add(a, uint32(x)+28))
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(Es))))
	dD = Et
	goto A
iJ:
	pD = 20
	goto iK
iE:
	Ew = *(*int32)(unsafe.Add(a, uint32(x)+28))
	pF = Ew
	goto iH
iF:
	pE = 20
	goto iG
iD:
	if pH == 0 {
		goto aH
	}
	Ez = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[224])))
	dE = EA
	goto aG
fZ:
	pJ = 0
	pK = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	if pJ <= pK {
		pN = pK
		goto f0
	}
	pL = 545
	pM = pJ
	goto cz
iC:
	pU = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < pU {
		goto cA
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = pV
	if pV != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cA:
	eL = Fn5028(m, c+172, cu)
	a = m.M
	if eL == 0 {
		cv = 0
		vZ = cv
		v0 = cu
		v1 = cv
		v2 = g4
		v3 = cv
		v4 = g5
		v5 = cv
		v6 = cv
		v7 = cv
		goto f7
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	pW = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < pW {
		goto cB
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = pX
	if pX != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 0
	pY = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < pY {
		aH = eL
		goto g
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = pZ
	if pZ != 0 {
		aH = eL
		goto g
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	aH = eL
	goto g
iL:
	qz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qz {
		goto cC
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qA
	if qA != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cC:
	Fg = m.G12
	if aG == Fg {
		goto cD
	}
	Fh = m.G11
	if aG == Fh {
		goto cD
	}
	Fi = m.G5
	if aG != Fi {
		goto iM
	}
cD:
	Fj = m.G12
	qD = base.B2i32(aG == Fj)
iN:
	if qD == 0 {
		goto iO
	}
	Fk = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[206])))
	qE = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < qE {
		aI = he
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = qE + 1
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[206])))
	aI = Fm
aT:
	dG = 558
	eO = 0
	qG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if qG == -1 {
		fn = dG
		fo = eO
		goto G
	}
	aq = m.Env.PyLong_FromSsize_t(m, qG)
	a = m.M
	if aq == 0 {
		fn = dG
		fo = eO
		goto G
	}
	Fn = m.G5
	if aq == Fn {
		goto iP
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fp = m.G34
	if Fo != Fp {
		goto aU
	}
	qH = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if 15 < uint32(qH) {
		goto iQ
	}
	qI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(qI) {
		goto cE
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	qJ = Fq * (1 - qI&3)
	if qJ != 0 {
		goto iR
	}
	qK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < qK {
		ar = aq
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = qK + 1
	ar = aq
h:
	if ar != 0 {
		goto iS
	}
	eP = 0
	fe = aq
	ff = dG
	fg = eP
	fh = eO
	fi = eP
	fj = eP
	fk = eP
aV:
	iq = fe
	ir = 0
	is = ff
	it = fg
	iu = fh
	iv = fi
	iw = fj
	ix = fk
cF:
	vL = 0
	L = i
	z = vL
	A = c
	B = iq
	C = ir
	N = is
	O = f
	P = it
	Q = aU
	R = iu
	S = iv
	T = iw
	U = ix
	V = d
	W = aI
	D = vL
	X = w
	Y = aH
	Z = a5
	aa = aF
	ab = aV
	ac = aG
	ad = aW
	ae = aQ
	af = aK
	ag = x
	ah = y
	ai = a6
	aj = aR
	ak = aL
	goto b
cG:
	qq = qi
	qr = 0
	qs = qj
	qt = qk
	qu = ql
	qv = qm
	qw = qn
	qx = qo
	qy = qp
	goto iB
r:
	if cx != 0 {
		aN = cx
		goto cy
	}
	b5 = 0
	qi = b5
	qj = b5
	qk = 552
	ql = b5
	qm = b5
	qn = b5
	qo = b5
	qp = b5
	goto cG
iT:
	p5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if p3 != 0 {
		goto iU
	}
	p6 = p5
iV:
	EZ = m.Env.PyLong_FromLong(m, p6+1)
	a = m.M
	cx = EZ
	goto r
iw:
	EW = m.G33
	if p1 != EW {
		goto iW
	}
	I9 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	EX = m.Env.PyFloat_FromDouble(m, base.F64_add(I9, float64(1)))
	a = m.M
	cx = EX
	goto r
ix:
	p3 = ha & 2
	p4 = int32(uint32(ha) >> 3)
	if p4 == 1 {
		goto iT
	}
	if p4 != 2 {
		goto iX
	}
	I0 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	I1 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	yG = I0<<30 | I1
	if p3 != 0 {
		goto iY
	}
	yH = yG
iZ:
	ER = m.Env.PyLong_FromLongLong(m, yH+1)
	a = m.M
	cx = ER
	goto r
iX:
	ES = m.G34
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+48))
	EU = *(*int32)(unsafe.Add(a, uint32(ET)))
	EV = m.T0[EU].(func(*base.Module, int32, int32) int32)(m, i, cw)
	a = m.M
	cx = EV
	goto r
iY:
	yH = 0 - yG
	goto iZ
iW:
	EY = m.Env.PyNumber_Add(m, i, cw)
	a = m.M
	cx = EY
	goto r
iU:
	p6 = 0 - p5
	goto iV
cH:
	cz = 0
	qi = qg
	qj = cz
	qk = qh
	ql = cz
	qm = cz
	qn = cz
	qo = cz
	qp = cz
	goto cG
cI:
	if 1073741823 < hc {
		ba = eN
		goto aS
	}
	p9 = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = p9
	if p9 != 0 {
		ba = eN
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ba = eN
	goto aS
iy:
	E1 = m.G34
	if hb != E1 {
		goto i0
	}
	E2 = m.G34
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+44))
	E4 = m.T0[E3].(func(*base.Module, int32) int32)(m, aN)
	a = m.M
	eM = E4
cJ:
	if eM != 0 {
		goto i1
	}
	qg = aN
	qh = 552
	goto cH
iz:
	p8 = p7 + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = p8
	eN = aN
	hc = p8
	goto cI
i0:
	E5 = m.G33
	if hb == E5 {
		E6 = m.G33
		E7 = *(*int32)(unsafe.Add(a, uint32(E6)+44))
		E8 = m.T0[E7].(func(*base.Module, int32) int32)(m, aN)
		a = m.M
		eM = E8
		goto cJ
	}
	E9 = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[238])))
	Fb = m.Env.PyObject_Format(m, aN, Fa)
	a = m.M
	eM = Fb
	goto cJ
i1:
	Fc = *(*int32)(unsafe.Add(a, uint32(aN)))
	eN = eM
	hc = Fc
	goto cI
iA:
	qe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < qe {
		goto cK
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = qf
	if qf != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cK:
	w = m.Env.PyObject_Format(m, aV, cy)
	a = m.M
	if w != 0 {
		goto iL
	}
	qg = cy
	qh = qb
	goto cH
iM:
	qB = 0
	qC = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	if qB <= qC {
		qD = qC
		goto iN
	}
	be = 0
	L = i
	z = be
	A = c
	B = be
	C = be
	N = 557
	O = f
	P = be
	Q = aU
	R = be
	S = be
	T = qB
	U = be
	V = d
	W = be
	D = be
	X = w
	Y = aH
	Z = a5
	aa = aF
	ab = aV
	ac = aG
	ad = aW
	ae = aQ
	af = aK
	ag = x
	ah = y
	ai = a6
	aj = aR
	ak = aL
	goto b
iO:
	qF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qF {
		aI = aL
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = qF + 1
	aI = aL
	goto aT
a:
	vQ = 0
	L = i
	z = n
	A = c
	B = vQ
	C = o
	N = p
	O = f
	P = q
	Q = aU
	R = r
	S = s
	T = t
	U = u
	V = d
	W = aI
	D = vQ
	X = w
	Y = aH
	Z = a5
	aa = aF
	ab = aV
	ac = aG
	ad = aW
	ae = aQ
	af = aK
	ag = x
	ah = y
	ai = a6
	aj = aR
	ak = aL
	goto b
G:
	cX = 0
	n = cX
	o = cX
	p = fn
	q = cX
	r = fo
	s = cX
	t = cX
	u = cX
	goto a
iP:
	Fx = m.G5
	Fy = m.Env.PyNumber_Subtract(m, Fx, i)
	a = m.M
	ar = Fy
	goto h
aU:
	Fw = Fn4983(m, aq, i)
	a = m.M
	ar = Fw
	goto h
cE:
	Fu = m.G34
	qM = *(*int32)(unsafe.Add(a, uint32(Fu)+48))
	if qM == 0 {
		goto aU
	}
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+4))
	if qN == 0 {
		goto aU
	}
	Fv = m.T0[qN].(func(*base.Module, int32, int32) int32)(m, aq, i)
	a = m.M
	ar = Fv
	goto h
iQ:
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if Ft&1 == 0 {
		goto cE
	}
	qL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < qL {
		ar = aq
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = qL + 1
	ar = aq
	goto h
iR:
	Fr = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	Fs = m.Env.PyLong_FromSsize_t(m, Fr*(1-qH&3)-qJ)
	a = m.M
	ar = Fs
	goto h
cL:
	d7 = 0
	n = vN
	o = d7
	p = vO
	q = d7
	r = vP
	s = d7
	t = d7
	u = d7
	goto a
H:
	cW = 0
	n = cW
	o = cW
	p = fl
	q = cW
	r = cW
	s = cW
	t = fm
	u = cW
	goto a
cM:
	fl = vM
	fm = 0
	goto H
iS:
	qO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < qO {
		goto cN
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = qP
	if qP != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cN:
	Fz = m.G5
	if ar != Fz {
		goto i2
	}
	b7 = 2147483647
aW:
	qW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qW {
		goto cO
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = qX
	if qX != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cO:
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if b7 < eQ {
		goto i3
	}
	qY = eQ
i4:
	if b7 < 0 {
		goto i5
	}
	eR = qY
i6:
	if 0 < eR {
		goto i7
	}
	FE = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[238])))
	qZ = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741824 <= qZ {
		eS = hg
		goto aX
	}
	q4 = qZ
	hi = hg
i8:
	*(*int32)(unsafe.Add(a, uint32(hi))) = q4 + 1
	eS = hi
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eS
	dI = 559
	hj = 0
	q5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if q5 == -1 {
		fn = dI
		fo = hj
		goto G
	}
	as = m.Env.PyLong_FromSsize_t(m, q5)
	a = m.M
	if as == 0 {
		fn = dI
		fo = hj
		goto G
	}
	FG = m.G5
	if as == FG {
		goto i9
	}
	FH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	FI = m.G34
	if FH != FI {
		goto aY
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if 15 < uint32(q6) {
		goto ja
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(q7) {
		goto cP
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q8 = FJ * (1 - q7&3)
	if q8 != 0 {
		goto jb
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < q9 {
		at = as
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = q9 + 1
	at = as
i:
	if at == 0 {
		vN = as
		vO = dI
		vP = hj
		goto cL
	}
	rd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < rd {
		goto cQ
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = re
	if re != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cQ:
	FS = m.G5
	if at != FS {
		goto jc
	}
	cC = 0
aZ:
	rl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < rl {
		goto cR
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = rm
	if rm != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cR:
	hl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	rn = hl + cC
	ro = 0
	if ro < rn {
		goto jd
	}
	rp = ro
je:
	if cC < 0 {
		goto jf
	}
	dK = cC
jg:
	if dK < hl {
		goto jh
	}
	FX = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[238])))
	rq = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741824 <= rq {
		eT = hm
		goto a0
	}
	rw = rq
	ho = hm
ji:
	*(*int32)(unsafe.Add(a, uint32(ho))) = rw + 1
	eT = ho
a0:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eT
	FZ = m.G12
	if aK == FZ {
		goto jj
	}
	F0 = m.G11
	if aK != F0 {
		goto jk
	}
jj:
	F1 = m.G12
	rz = base.B2i32(aK == F1)
jl:
	if rz == 0 {
		goto I
	}
	rA = 561
	hp = 0
	rB = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F3 = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[212])))
	eU = Fn5030(m, rB+853728, F2, F3)
	a = m.M
	if eU == hp {
		fl = rA
		fm = hp
		goto H
	}
	rC = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	F4 = m.G20
	if rC == F4 {
		goto jm
	}
	rD = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(rC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = rD + 25192
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F5
	F6 = m.G10
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)))
	F8 = m.Env.PyErr_Format(m, F7, rD+24732, c+16)
	a = m.M
	vI = eU
	vJ = rA
	vK = hp
jn:
	fd = 0
	fe = vI
	ff = vJ
	fg = fd
	fh = fd
	fi = fd
	fj = vK
	fk = fd
	goto aV
i2:
	FA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	FB = int32(*(*uint8)(unsafe.Add(a, uint32(FA)+87)))
	if FB&1 == 0 {
		goto jo
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	qR = int32(uint32(qQ) >> 3)
	switch qR {
	case 0:
		b7 = qR
		goto aW
	case 1:
		goto jp
	default:
	}
	FC = m.Env.PyLong_AsSsize_t(m, ar)
	a = m.M
	cA = FC
J:
	if cA != -1 {
		b7 = cA
		goto aW
	}
jq:
	FD = m.Env.PyErr_Occurred(m)
	a = m.M
	if FD != 0 {
		vN = ar
		vO = dG
		vP = eO
		goto cL
	}
	b7 = -1
	goto aW
jo:
	dH = m.Env.PyNumber_Index(m, ar)
	a = m.M
	if dH == 0 {
		goto jq
	}
	hf = Fn5029(m, dH)
	a = m.M
	qU = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < qU {
		cA = hf
		goto J
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = qV
	if qV != 0 {
		cA = hf
		goto J
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	cA = hf
	goto J
jp:
	qS = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if qQ&2 != 0 {
		goto jr
	}
	qT = qS
js:
	cA = qT
	goto J
jr:
	qT = 0 - qS
	goto js
i7:
	if eR != eQ {
		goto jt
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if q0 < 1073741824 {
		q4 = q0
		hi = w
		goto i8
	}
	eS = w
	goto aX
i3:
	qY = b7
	goto i4
i5:
	eR = eQ + b7
	goto i6
jt:
	hh = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if hh&32 == 0 {
		goto ju
	}
	if hh&64 != 0 {
		goto jv
	}
	q1 = 28
jw:
	q2 = w + q1
jx:
	q3 = m.Env.PyUnicode_FromKindAndData(m, int32(uint32(hh)>>2)&7, q2, eR)
	a = m.M
	if q3 != 0 {
		eS = q3
		goto aX
	}
	vM = dG
	goto cM
ju:
	FF = *(*int32)(unsafe.Add(a, uint32(w)+28))
	q2 = FF
	goto jx
jv:
	q1 = 20
	goto jw
i9:
	FQ = m.G5
	FR = m.Env.PyNumber_Subtract(m, FQ, i)
	a = m.M
	at = FR
	goto i
aY:
	FP = Fn4983(m, as, i)
	a = m.M
	at = FP
	goto i
cP:
	FN = m.G34
	rb = *(*int32)(unsafe.Add(a, uint32(FN)+48))
	if rb == 0 {
		goto aY
	}
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+4))
	if rc == 0 {
		goto aY
	}
	FO = m.T0[rc].(func(*base.Module, int32, int32) int32)(m, as, i)
	a = m.M
	at = FO
	goto i
ja:
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if FM&1 == 0 {
		goto cP
	}
	ra = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ra {
		at = as
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ra + 1
	at = as
	goto i
jb:
	FK = *(*int32)(unsafe.Add(a, uint32(as)+12))
	FL = m.Env.PyLong_FromSsize_t(m, FK*(1-q6&3)-q8)
	a = m.M
	at = FL
	goto i
jc:
	FT = *(*int32)(unsafe.Add(a, uint32(at)+4))
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(FT)+87)))
	if FU&1 == 0 {
		goto jy
	}
	rf = *(*int32)(unsafe.Add(a, uint32(at)+8))
	rg = int32(uint32(rf) >> 3)
	switch rg {
	case 0:
		cC = rg
		goto aZ
	case 1:
		goto jz
	default:
	}
	FV = m.Env.PyLong_AsSsize_t(m, at)
	a = m.M
	cB = FV
K:
	if cB != -1 {
		cC = cB
		goto aZ
	}
jA:
	FW = m.Env.PyErr_Occurred(m)
	a = m.M
	if FW == 0 {
		goto jB
	}
	vI = at
	vJ = dI
	vK = 0
	goto jn
jy:
	dJ = m.Env.PyNumber_Index(m, at)
	a = m.M
	if dJ == 0 {
		goto jA
	}
	hk = Fn5029(m, dJ)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < rj {
		cB = hk
		goto K
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = rk
	if rk != 0 {
		cB = hk
		goto K
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	cB = hk
	goto K
jz:
	rh = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if rf&2 != 0 {
		goto jC
	}
	ri = rh
jD:
	cB = ri
	goto K
jC:
	ri = 0 - rh
	goto jD
jB:
	cC = -1
	goto aZ
jh:
	if dK != 0 {
		goto jE
	}
	rr = *(*int32)(unsafe.Add(a, uint32(w)))
	if rr < 1073741824 {
		rw = rr
		ho = w
		goto ji
	}
	eT = w
	goto a0
jd:
	rp = rn
	goto je
jf:
	dK = rp
	goto jg
jE:
	hn = *(*int32)(unsafe.Add(a, uint32(w)+16))
	rs = int32(uint32(hn)>>2) & 7
	if hn&32 == 0 {
		goto jF
	}
	if hn&64 != 0 {
		goto jG
	}
	rt = 28
jH:
	ru = w + rt
jI:
	rv = m.Env.PyUnicode_FromKindAndData(m, rs, ru+rs*dK, hl-dK)
	a = m.M
	if rv == 0 {
		vM = dI
		goto cM
	}
	eT = rv
	goto a0
jF:
	FY = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ru = FY
	goto jI
jG:
	rt = 20
	goto jH
jk:
	rx = 0
	ry = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if rx <= ry {
		rz = ry
		goto jl
	}
	fl = 560
	fm = rx
	goto H
I:
	if fB != 0 {
		goto cS
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F9 = m.G12
	if dL == F9 {
		goto cT
	}
	Ga = m.G11
	if dL == Ga {
		goto cT
	}
	Gb = m.G5
	if dL != Gb {
		goto jJ
	}
cT:
	Gc = m.G12
	rI = base.B2i32(dL == Gc)
jK:
	if rI != 0 {
		goto cS
	}
	rJ = m.G1
	rK = rJ + 854004
	rL = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[207])))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	if rM < 1073741824 {
		rR = rL
		rS = rM
		rT = rK
		goto cU
	}
	hr = rK
cV:
	Gd = m.G12
	g = *(*int32)(unsafe.Add(a, uint32(hr)))
	if y == Gd {
		goto cW
	}
	Ge = m.G11
	if y == Ge {
		goto cW
	}
	Gf = m.G5
	if y != Gf {
		goto jL
	}
cW:
	Gg = m.G12
	rW = base.B2i32(y == Gg)
jM:
	if rW == 0 {
		goto L
	}
	rX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < rX {
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = rX + 1
jN:
	eV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = eV
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < rZ {
		r0 = eV
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = rZ + 1
	Gh = *(*int32)(unsafe.Add(a, uint32(c)+164))
	r0 = Gh
jO:
	r1 = m.Env.PyObject_Size(m, r0)
	a = m.M
	if r1 == -1 {
		io = rY
		goto a1
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+164))
	r2 = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < r2 {
		goto cX
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = r3
	if r3 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
cX:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ht
	hu = m.Env.PyLong_FromSsize_t(m, r1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hu
	if hu == ht {
		io = ht
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = hu
	hv = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = Gi
	Gj = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = Gj
	r4 = c + 128 | 4
	Gk = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[240])))
	Gl = m.G62
	hw = *(*int32)(unsafe.Add(a, uint32(Gl)+4))
	if Gk != hw {
		goto jP
	}
	r5 = 24
jQ:
	Go = m.G62
	r6 = *(*int32)(unsafe.Add(a, uint32(Go+r5)))
	if r6 == 0 {
		goto cY
	}
	Gp = m.G62
	Gq = m.T0[r6].(func(*base.Module, int32, int32, int32, int32) int32)(m, Gp, r4, -2147483645, 0)
	a = m.M
	hx = Gq
jR:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = hx
	r7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = r7
	hy = *(*int32)(unsafe.Add(a, uint32(c)+164))
	r8 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < r8 {
		dM = hx
		goto jS
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = r9
	if r9 != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
jT:
	Gt = *(*int32)(unsafe.Add(a, uint32(c)+172))
	dM = Gt
jS:
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = sa
	if dM == sa {
		io = r7
		goto a1
	}
	sb = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[241])))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[242])))
	if sc < 1 {
		goto cZ
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	if Gu != 28 {
		goto cZ
	}
	sd = m.G1
	se = sc + -1
	*(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[242]))) = se
	b8 = *(*int32)(unsafe.Add(a, uint32(sd+853604+se<<2)+2016))
	*(*int32)(unsafe.Add(a, uint32(b8)+24)) = 0
	iR = 0
	*(*int64)(unsafe.Add(a, uint32(b8)+16)) = iR
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = iR
	*(*int64)(unsafe.Add(a, uint32(b8))) = iR
	Gv = m.Env.PyObject_Init(m, b8, eW)
	a = m.M
	m.Env.PyObject_GC_Track(m, b8)
	a = m.M
	bq = b8
jU:
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = f
	sj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < sj {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = sj + 1
jV:
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = dM
	sk = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < sk {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = sk + 1
jW:
	Gx = m.G2
	dN = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[243])))
	Gz = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[244])))
	GA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[245])))
	GB = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[246])))
	GC = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[247])))
	sl = Fn5032(m, Gy, Gx+2612, Gz, bq, GA, GB, GC)
	a = m.M
	if sl == 0 {
		dO = bq
		goto a2
	}
	sm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < sm {
		goto c0
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = sn
	if sn != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = sl
	hz = *(*int32)(unsafe.Add(a, uint32(c)+172))
	so = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < so {
		goto c1
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = sp
	if sp != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
c1:
	sq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = sq
	GD = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = GD
	GE = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = y
	sr = m.Env.PyObject_VectorcallMethod(m, GF, c+128, int32(-2147483646), sq)
	a = m.M
	ss = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ss {
		goto c2
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = st
	if st != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c2:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+164))
	su = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < su {
		goto c3
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = sv
	if sv != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
c3:
	sw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = sw
	if sr != 0 {
		goto jX
	}
	vB = 564
	vC = sw
jY:
	d6 = 0
	n = d6
	o = d6
	p = vB
	q = d6
	r = d6
	s = d6
	t = vC
	u = g
	goto a
jm:
	hq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eU
	rE = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < rE {
		goto I
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = rF
	if rF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
	goto I
cU:
	*(*int32)(unsafe.Add(a, uint32(rR))) = rS + 1
	hr = rT
	goto cV
cS:
	rN = m.G1
	rO = rN + 854056
	rP = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[249])))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	if 1073741823 < rQ {
		hr = rO
		goto cV
	}
	rR = rP
	rS = rQ
	rT = rO
	goto cU
jJ:
	rG = 0
	rH = m.Env.PyObject_IsTrue(m, dL)
	a = m.M
	if rG <= rH {
		rI = rH
		goto jK
	}
	fl = 562
	fm = rG
	goto H
c4:
	n = y
	o = 0
	p = vD
	q = vE
	r = vF
	s = vG
	t = vH
	u = g
	goto a
a1:
	ip = 0
	vD = 565
	vE = ip
	vF = io
	vG = ip
	vH = ip
	goto c4
jL:
	rU = 0
	rV = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if rU <= rV {
		rW = rV
		goto jM
	}
	vB = 563
	vC = rU
	goto jY
L:
	sG = 566
	sH = 0
	GG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cD = m.Env.PyNumber_Add(m, g, GG)
	a = m.M
	if cD != 0 {
		goto jZ
	}
	dP = 0
	n = dP
	o = dP
	p = sG
	q = dP
	r = sH
	s = dP
	t = dP
	u = g
	goto a
cY:
	Gr = m.G62
	Gs = m.Env.PyObject_VectorcallDict(m, Gr, r4, int32(-2147483645), int32(0))
	a = m.M
	hx = Gs
	goto jR
jP:
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+85)))
	if Gm&8 == 0 {
		goto cY
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(hw)+28))
	r5 = Gn
	goto jQ
jX:
	hB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = sr
	sE = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < sE {
		goto L
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = sF
	if sF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
	goto L
a2:
	sx = 564
	sy = m.G1
	Fn4859(m, sy+31199, sx, sy+1878)
	a = m.M
	sz = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < sz {
		goto c5
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = sA
	if sA != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = eX
	sB = eX
	sC = eX
	sD = eX
j0:
	vD = sx
	vE = sB
	vF = 0
	vG = sC
	vH = sD
	goto c4
cZ:
	Gw = *(*int32)(unsafe.Add(a, uint32(eW)+152))
	sf = m.T0[Gw].(func(*base.Module, int32, int32) int32)(m, eW, 0)
	a = m.M
	if sf != 0 {
		bq = sf
		goto jU
	}
	sg = m.G5
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	if 1073741823 < sh {
		dO = sg
		goto a2
	}
	si = m.G5
	*(*int32)(unsafe.Add(a, uint32(si))) = sh + 1
	dO = si
	goto a2
c5:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = eY
	sB = eY
	sC = eY
	sD = eY
	goto j0
jZ:
	sI = m.Env.PyNumber_Add(m, cD, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = sI
	if sI == 0 {
		hC = 0
		fe = cD
		ff = sG
		fg = hC
		fh = sH
		fi = hC
		fj = hC
		fk = g
		goto aV
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < sJ {
		goto c6
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = sK
	if sK != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
c6:
	j = *(*int32)(unsafe.Add(a, uint32(c)+164))
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hD
	if c7 == hD {
		v = hD
		goto c7
	}
	sL = 570
	sM = m.Env.PyObject_Size(m, aI)
	a = m.M
	if sM == -1 {
		goto a3
	}
	hE = m.Env.PyLong_FromSsize_t(m, sM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hE
	if hE == 0 {
		goto a3
	}
	cE = Fn5021(m, aR, hE)
	a = m.M
	if cE == 0 {
		goto a3
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+164))
	sN = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < sN {
		goto c8
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = sO
	if sO != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
c8:
	sP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = sP
	sQ = m.Env.PyObject_Size(m, j)
	a = m.M
	if sQ == -1 {
		goto a4
	}
	hG = m.Env.PyLong_FromSsize_t(m, sQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hG
	if hG == 0 {
		goto a4
	}
	F = Fn5021(m, cE, hG)
	a = m.M
	if F == 0 {
		goto a4
	}
	sR = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < sR {
		goto c9
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = sS
	if sS != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
c9:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+164))
	sT = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < sT {
		goto da
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = sU
	if sU != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	GH = m.G12
	if dQ == GH {
		goto db
	}
	GI = m.G11
	if dQ == GI {
		goto db
	}
	GJ = m.G5
	if dQ != GJ {
		goto j1
	}
db:
	GK = m.G12
	sX = base.B2i32(dQ == GK)
j2:
	if sX == 0 {
		goto j3
	}
	sY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	GL = m.G34
	GM = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[239])))
	if sY != GL {
		goto j4
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if hJ&1 == 0 {
		goto j5
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < s0 {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = s0 + 1
j6:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = F
	GN = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[250])))
	bb = F
	s4 = GO
j7:
	hK = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if hK&1 == 0 {
		goto j8
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < s5 {
		aO = bb
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = s5 + 1
	aO = bb
dc:
	hM = *(*int32)(unsafe.Add(a, uint32(c)+164))
	tb = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < tb {
		goto dd
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = tc
	if tc != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	td = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Hc = m.G34
	Hd = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[231])))
	if td != Hc {
		goto j9
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if hN&1 == 0 {
		goto ka
	}
	te = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < te {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = te + 1
kb:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = dS
kc:
	tj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < tj {
		goto de
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = tk
	if tk != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
de:
	Hn = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	b9 = Hn
df:
	Ho = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	tl = Fn5030(m, Ho+853748, Hp, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = tl
	tm = 573
	if tl != 0 {
		goto kd
	}
	hP = 0
	n = b9
	o = hP
	p = tm
	q = hP
	r = j
	s = hP
	t = F
	u = g
	goto a
a3:
	fc = 0
	n = fc
	o = 0
	p = sL
	q = fc
	r = j
	s = fc
	t = fc
	u = g
	goto a
a4:
	in = 0
	iq = cE
	ir = sP
	is = sL
	it = in
	iu = j
	iv = in
	iw = in
	ix = g
	goto cF
dg:
	fb = 0
	n = fb
	o = fb
	p = 574
	q = fb
	r = j
	s = fb
	t = F
	u = g
	goto a
c7:
	dT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Hv = m.G12
	if dT == Hv {
		goto dh
	}
	Hw = m.G11
	if dT == Hw {
		goto dh
	}
	Hx = m.G5
	if dT != Hx {
		goto ke
	}
dh:
	Hy = m.G12
	tw = base.B2i32(dT == Hy)
kf:
	if tw == 0 {
		goto M
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = e0
	tx = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < tx {
		dU = e0
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = tx + 1
	Hz = *(*int32)(unsafe.Add(a, uint32(c)+164))
	dU = Hz
kg:
	ty = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if ty != -1 {
		goto kh
	}
	e1 = 0
	n = e1
	o = e1
	p = 579
	q = e1
	r = j
	s = e1
	t = v
	u = g
	goto a
j1:
	sV = 0
	sW = m.Env.PyObject_IsTrue(m, dQ)
	a = m.M
	if sV <= sW {
		sX = sW
		goto j2
	}
	hI = 0
	n = hI
	o = sV
	p = 574
	q = hI
	r = j
	s = hI
	t = F
	u = g
	goto a
N:
	if dR == 0 {
		goto dg
	}
	aO = dR
	goto dc
ki:
	s9 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if s6 != 0 {
		goto kj
	}
	hL = s9
kk:
	ta = base.I32_div_s(hL, int32(4))
	Hb = m.Env.PyLong_FromLong(m, ta-base.B2i32(hL < ta<<2))
	a = m.M
	dR = Hb
	goto N
j3:
	s8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < s8 {
		b9 = F
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = s8 + 1
	b9 = F
	goto df
kl:
	Ha = m.Env.PyNumber_FloorDivide(m, br, s3)
	a = m.M
	dR = Ha
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = br
	if br == 0 {
		goto dg
	}
	GX = *(*int32)(unsafe.Add(a, uint32(br)+4))
	GY = m.G34
	GZ = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[250])))
	if GX != GY {
		goto kl
	}
	bb = br
	s4 = s3
	goto j7
km:
	GT = m.G34
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+48))
	GV = *(*int32)(unsafe.Add(a, uint32(GU)+8))
	GW = m.T0[GV].(func(*base.Module, int32, int32) int32)(m, sZ, F)
	a = m.M
	br = GW
	goto O
j4:
	GQ = m.G33
	if sY != GQ {
		goto kn
	}
	Ja = *(*float64)(unsafe.Add(a, uint32(F)+8))
	GR = m.Env.PyFloat_FromDouble(m, base.F64_mul(Ja, float64(3)))
	a = m.M
	br = GR
	goto O
j5:
	if hJ&-8 != 8 {
		goto km
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if hJ&2 != 0 {
		goto ko
	}
	s2 = s1
kp:
	GP = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(s2)*3)
	a = m.M
	br = GP
	goto O
ko:
	s2 = 0 - s1
	goto kp
kn:
	GS = m.Env.PyNumber_Multiply(m, sZ, F)
	a = m.M
	br = GS
	goto O
j8:
	s6 = hK & 2
	s7 = int32(uint32(hK) >> 3)
	if s7 == 1 {
		goto ki
	}
	if s7 != 2 {
		goto kq
	}
	I2 = int64(*(*uint32)(unsafe.Add(a, uint32(bb)+16)))
	I3 = int64(*(*uint32)(unsafe.Add(a, uint32(bb)+12)))
	yI = I2<<30 | I3
	if s6 != 0 {
		goto kr
	}
	iS = yI
ks:
	yJ = base.I64_div_s(iS, int64(4))
	G3 = m.Env.PyLong_FromLongLong(m, yJ-base.I64_extend_i32_u(base.B2i32(iS < yJ<<2)))
	a = m.M
	dR = G3
	goto N
kq:
	G4 = m.G34
	G6 = *(*int32)(unsafe.Add(a, uint32(G4)+48))
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)+116))
	G8 = m.T0[G7].(func(*base.Module, int32, int32) int32)(m, bb, s4)
	a = m.M
	dR = G8
	goto N
kr:
	iS = 0 - yI
	goto ks
kj:
	hL = 0 - s9
	goto kk
s:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = cF
	if cF != 0 {
		goto kc
	}
	hO = 0
	iq = aO
	ir = hO
	is = 574
	it = hO
	iu = j
	iv = hO
	iw = F
	ix = g
	goto cF
kt:
	th = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if tf != 0 {
		goto ku
	}
	ti = th
kv:
	Hm = m.Env.PyLong_FromLong(m, ti+1)
	a = m.M
	cF = Hm
	goto s
j9:
	Hj = m.G33
	if td != Hj {
		goto kw
	}
	Jb = *(*float64)(unsafe.Add(a, uint32(aO)+8))
	Hk = m.Env.PyFloat_FromDouble(m, base.F64_add(Jb, float64(1)))
	a = m.M
	cF = Hk
	goto s
ka:
	tf = hN & 2
	tg = int32(uint32(hN) >> 3)
	if tg == 1 {
		goto kt
	}
	if tg != 2 {
		goto kx
	}
	I4 = int64(*(*uint32)(unsafe.Add(a, uint32(aO)+16)))
	I5 = int64(*(*uint32)(unsafe.Add(a, uint32(aO)+12)))
	yK = I4<<30 | I5
	if tf != 0 {
		goto ky
	}
	yL = yK
kz:
	He = m.Env.PyLong_FromLongLong(m, yL+1)
	a = m.M
	cF = He
	goto s
kx:
	Hf = m.G34
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+48))
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)))
	Hi = m.T0[Hh].(func(*base.Module, int32, int32) int32)(m, aO, dS)
	a = m.M
	cF = Hi
	goto s
ky:
	yL = 0 - yK
	goto kz
kw:
	Hl = m.Env.PyNumber_Add(m, aO, dS)
	a = m.M
	cF = Hl
	goto s
ku:
	ti = 0 - th
	goto kv
kd:
	tn = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < tn {
		goto di
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = to
	if to != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
di:
	tp = *(*int32)(unsafe.Add(a, uint32(c)+164))
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+4))
	Hq = m.G20
	if tq != Hq {
		tr = m.G1
		Hr = *(*int32)(unsafe.Add(a, uint32(tq)+12))
		*(*int32)(unsafe.Add(a, uint32(c))) = tr + 25192
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = Hr
		Hs = m.G10
		Ht = *(*int32)(unsafe.Add(a, uint32(Hs)))
		Hu = m.Env.PyErr_Format(m, Ht, tr+24732, c)
		a = m.M
		eZ = 0
		n = eZ
		o = eZ
		p = tm
		q = eZ
		r = j
		s = eZ
		t = F
		u = g
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = tp
	ts = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < ts {
		goto dj
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = tt
	if tt != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	v = F
	goto c7
ke:
	tu = 0
	tv = m.Env.PyObject_IsTrue(m, dT)
	a = m.M
	if tu <= tv {
		tw = tv
		goto kf
	}
	hR = 0
	n = hR
	o = tu
	p = 578
	q = hR
	r = j
	s = hR
	t = v
	u = g
	goto a
k:
	im = 0
	n = im
	o = cU
	p = cV
	q = im
	r = j
	s = im
	t = v
	u = g
	goto a
M:
	cL = 0
	H5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = m.Env.PyNumber_Add(m, H5, j)
	a = m.M
	if E != 0 {
		goto kA
	}
	h6 = 0
	n = h6
	o = cL
	p = 587
	q = h6
	r = j
	s = h6
	t = v
	u = g
	goto a
kh:
	tz = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < tz {
		goto dk
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = tA
	if tA != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
dk:
	ca = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	tB = 3
	tC = base.I32_rem_s(ty+-1, tB)
	tD = tC>>31&tB + tC
	e3 = tD + 1
	if e3 < e2 {
		goto kB
	}
	tE = e2
kC:
	if tD < -1 {
		goto kD
	}
	e4 = tE
kE:
	if 0 < e4 {
		goto kF
	}
	HA = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[238])))
	tF = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741824 <= tF {
		hV = hS
		goto dl
	}
	hU = hS
	tK = tF
kG:
	*(*int32)(unsafe.Add(a, uint32(hU))) = tK + 1
	hV = hU
dl:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hV
kH:
	tL = m.Env.PyLong_FromSsize_t(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = tL
	e6 = 582
	e7 = 0
	if tL == e7 {
		cU = e7
		cV = e6
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cG
	hW = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hW {
		hX = hW
		goto kI
	}
	tM = hW + 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = tM
	hX = tM
kI:
	tN = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if tN == -1 {
		cU = e7
		cV = e6
		goto k
	}
	if 1073741823 < hX {
		goto dm
	}
	tO = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = tO
	if tO != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
dm:
	cH = m.Env.PyLong_FromSsize_t(m, tN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cH
	if cH == 0 {
		cU = e7
		cV = e6
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cH
	HC = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = HC
	tP = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = HD
	tQ = c + 128 | 4
	HE = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[240])))
	HF = m.G62
	hY = *(*int32)(unsafe.Add(a, uint32(HF)+4))
	if HE != hY {
		goto kJ
	}
	tR = 24
kK:
	HI = m.G62
	tS = *(*int32)(unsafe.Add(a, uint32(HI+tR)))
	if tS == 0 {
		goto dn
	}
	HJ = m.G62
	HK = m.T0[tS].(func(*base.Module, int32, int32, int32, int32) int32)(m, HJ, tQ, -2147483645, 0)
	a = m.M
	bc = HK
kL:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	tT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < tT {
		goto do
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = tU
	if tU != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
do:
	tV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < tW {
		goto dp
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = tX
	if tX != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
dp:
	tY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = tY
	if bc == tY {
		cU = tV
		cV = e6
		goto k
	}
	tZ = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[251])))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[252])))
	if t0 < 1 {
		goto dq
	}
	HN = *(*int32)(unsafe.Add(a, uint32(e8)+16))
	if HN != 20 {
		goto dq
	}
	t1 = m.G1
	t2 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[252]))) = t2
	cI = *(*int32)(unsafe.Add(a, uint32(t1+853604+t2<<2)+2052))
	*(*int32)(unsafe.Add(a, uint32(cI)+16)) = 0
	yM = 0
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = yM
	*(*int64)(unsafe.Add(a, uint32(cI))) = yM
	HO = m.Env.PyObject_Init(m, cI, e8)
	a = m.M
	m.Env.PyObject_GC_Track(m, cI)
	a = m.M
	bs = cI
kM:
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = f
	t7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t7 {
		goto kN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t7 + 1
kN:
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = bc
	t8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < t8 {
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = t8 + 1
kO:
	HQ = m.G2
	dV = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[243])))
	HS = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[253])))
	HT = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[245])))
	HU = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[246])))
	HV = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[247])))
	bf = Fn5032(m, HR, HQ+2613, HS, bs, HT, HU, HV)
	a = m.M
	if bf == 0 {
		dW = bs
		goto a5
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < t9 {
		goto dr
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ua
	if ua != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bf
	ub = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ub {
		goto ds
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = uc
	if uc != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ds:
	HW = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+60)))
	HX = 1
	*(*uint8)(unsafe.Add(a, uint32(bf)+60)) = uint8(HX)
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = h0
	if HW == h0 {
		goto kP
	}
	HY = m.G1
	HZ = m.G24
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)))
	m.Env.PyErr_SetString(m, H0, HY+49784)
	a = m.M
	h1 = 0
	n = h1
	o = h0
	p = 580
	q = h1
	r = j
	s = h1
	t = v
	u = g
	goto a
kF:
	if e4 != e2 {
		goto kQ
	}
	tG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if tG < 1073741824 {
		hU = ca
		tK = tG
		goto kG
	}
	hV = ca
	goto dl
kB:
	tE = e3
	goto kC
kD:
	e4 = e2 + e3
	goto kE
kQ:
	hT = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if hT&32 == 0 {
		goto kR
	}
	if hT&64 != 0 {
		goto kS
	}
	tH = 28
kT:
	tI = ca + tH
kU:
	tJ = m.Env.PyUnicode_FromKindAndData(m, int32(uint32(hT)>>2)&7, tI, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = tJ
	if tJ != 0 {
		goto kH
	}
	e5 = 0
	n = e5
	o = e5
	p = 580
	q = e5
	r = j
	s = e5
	t = v
	u = g
	goto a
kR:
	HB = *(*int32)(unsafe.Add(a, uint32(ca)+28))
	tI = HB
	goto kU
kS:
	tH = 20
	goto kT
dn:
	HL = m.G62
	HM = m.Env.PyObject_VectorcallDict(m, HL, tQ, int32(-2147483645), int32(0))
	a = m.M
	bc = HM
	goto kL
kJ:
	HG = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+85)))
	if HG&8 == 0 {
		goto dn
	}
	HH = *(*int32)(unsafe.Add(a, uint32(hY)+28))
	tR = HH
	goto kK
kP:
	H1 = m.G5
	H2 = Fn4875(m, bf, H1, c+128)
	a = m.M
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(bf)+60)) = uint8(dX)
	h3 = 580
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if cJ == dX {
		cU = dX
		cV = h3
		goto k
	}
	ug = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ug {
		goto dt
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = uh
	if uh != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
dt:
	H3 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[207])))
	cK = m.Env.PyUnicode_Join(m, H4, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cK
	if cK != 0 {
		goto kV
	}
	ui = 0
	n = cJ
	o = dX
	p = h3
	q = ui
	r = j
	s = ui
	t = v
	u = g
	goto a
a5:
	h2 = 581
	ud = m.G1
	Fn4859(m, ud+31199, h2, ud+1878)
	a = m.M
	ue = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < ue {
		goto du
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = uf
	if uf != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = e9
	n = bc
	o = e9
	p = h2
	q = e9
	r = j
	s = e9
	t = v
	u = g
	goto a
dq:
	HP = *(*int32)(unsafe.Add(a, uint32(e8)+152))
	t3 = m.T0[HP].(func(*base.Module, int32, int32) int32)(m, e8, 0)
	a = m.M
	if t3 != 0 {
		bs = t3
		goto kM
	}
	t4 = m.G5
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	if 1073741823 < t5 {
		dW = t4
		goto a5
	}
	t6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(t6))) = t5 + 1
	dW = t6
	goto a5
du:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = fa
	n = bc
	o = fa
	p = h2
	q = fa
	r = j
	s = fa
	t = v
	u = g
	goto a
kV:
	uj = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < uj {
		goto dv
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = uk
	if uk != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
dv:
	ul = Fn5028(m, c+164, cK)
	a = m.M
	if ul == 0 {
		cU = dX
		cV = h3
		goto k
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	um = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < um {
		goto dw
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = un
	if un != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
dw:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	uo = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < uo {
		goto dx
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = up
	if up != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
dx:
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ul
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 0
	uq = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < uq {
		goto M
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = ur
	if ur != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
	goto M
kA:
	us = 588
	ut = m.Env.PyObject_Size(m, aI)
	a = m.M
	if ut == -1 {
		d5 = cL
		goto t
	}
	cM = m.Env.PyLong_FromSsize_t(m, ut)
	a = m.M
	if cM == 0 {
		d5 = cL
		goto t
	}
	cN = Fn5021(m, aR, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cN
	if cN == 0 {
		vz = cM
		goto dy
	}
	uu = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < uu {
		goto dz
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = uv
	if uv != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
dz:
	uw = m.Env.PyObject_Size(m, E)
	a = m.M
	if uw == -1 {
		d5 = cL
		goto t
	}
	cO = m.Env.PyLong_FromSsize_t(m, uw)
	a = m.M
	if cO == 0 {
		d5 = cL
		goto t
	}
	ux = Fn5021(m, cN, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ux
	if ux == 0 {
		vz = cO
		goto dy
	}
	uy = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < uy {
		goto dA
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = uz
	if uz != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
dA:
	uA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = uA
	uB = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < uB {
		goto dB
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = uC
	if uC != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dB:
	H6 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	G = Fn5022(m, aU, H6)
	a = m.M
	if G == 0 {
		d5 = uA
		goto t
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	uD = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < uD {
		goto dC
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = uE
	if uE != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
dC:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = h8
	H7 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[204])))
	if d == uF {
		goto a6
	}
	H8 = m.G5
	if d == H8 {
		goto kW
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ia = m.G20
	if H9 != Ia {
		goto kX
	}
	Ib = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Ib != 1 {
		goto dD
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h9 = dY & 32
	uG = int32(uint32(dY)>>2) & 7
	if uG == 1 {
		goto kY
	}
	if uG != 2 {
		goto kZ
	}
	if h9 == 0 {
		goto k0
	}
	if dY&64 != 0 {
		goto k1
	}
	uH = 28
k2:
	Ic = int32(*(*uint16)(unsafe.Add(a, uint32(d+uH))))
	dZ = Ic
P:
	if dZ == 62 {
		goto a6
	}
dD:
	Is = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[254])))
	if d == uS {
		goto a7
	}
	It = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Iu = m.G20
	if It != Iu {
		goto k3
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Iv != 1 {
		goto k4
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ia = d0 & 32
	uT = int32(uint32(d0)>>2) & 7
	if uT == 1 {
		goto k5
	}
	if uT != 2 {
		goto k6
	}
	if ia == 0 {
		goto k7
	}
	if d0&64 != 0 {
		goto k8
	}
	uU = 28
k9:
	Iw = int32(*(*uint16)(unsafe.Add(a, uint32(d+uU))))
	d1 = Iw
Q:
	if d1 == 60 {
		uY = 1
		goto la
	}
k4:
	uY = 0
la:
	u1 = uY
lb:
	if u1 != 0 {
		goto a7
	}
	IF = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[255])))
	if d == u2 {
		goto a8
	}
	IG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IH = m.G20
	if IG != IH {
		goto lc
	}
	II = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if II != 1 {
		goto ld
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ib = d2 & 32
	u3 = int32(uint32(d2)>>2) & 7
	if u3 == 1 {
		goto le
	}
	if u3 != 2 {
		goto lf
	}
	if ib == 0 {
		goto lg
	}
	if d2&64 != 0 {
		goto lh
	}
	u4 = 28
li:
	IJ = int32(*(*uint16)(unsafe.Add(a, uint32(d+u4))))
	d3 = IJ
R:
	if d3 == 94 {
		u8 = 1
		goto lj
	}
ld:
	u8 = 0
lj:
	vb = u8
lk:
	if vb != 0 {
		goto a8
	}
ll:
	cQ = Fn4976(m, aI, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cQ
	vc = 597
	ic = 0
	if cQ == ic {
		cS = ic
		cT = vc
		goto l
	}
	vd = Fn4976(m, cQ, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = vd
	if vd == 0 {
		cS = ic
		cT = vc
		goto l
	}
	ve = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ve {
		goto dE
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = vf
	if vf != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dE:
	vg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = vg
	IS = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = vg
	bw = i
	eb = c
	ec = IS
	cc = f
	bx = E
	by = aU
	bz = j
	bA = G
	bB = v
	bC = g
	bD = d
	bE = aI
	bF = w
	bG = aH
	bH = a5
	bI = aF
	bJ = aV
	bK = aG
	bL = aW
	bM = aQ
	bN = aK
	bO = x
	bP = y
	bQ = a6
	bR = aR
	bS = aL
	goto u
t:
	vA = 0
	n = vA
	o = d5
	p = us
	q = E
	r = j
	s = vA
	t = v
	u = g
	goto a
dy:
	n = vz
	o = cL
	p = us
	q = E
	r = j
	s = 0
	t = v
	u = g
	goto a
l:
	n = 0
	o = cS
	p = cT
	q = E
	r = j
	s = G
	t = v
	u = g
	goto a
a7:
	ij = Fn4976(m, aI, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ij
	vv = 592
	ik = 0
	if ij == ik {
		cS = ik
		cT = vv
		goto l
	}
	vw = Fn4976(m, ij, G)
	a = m.M
	if vw == 0 {
		cS = ik
		cT = vv
		goto l
	}
	il = *(*int32)(unsafe.Add(a, uint32(c)+164))
	vx = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < vx {
		goto dF
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = vy
	if vy != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	bw = i
	eb = c
	ec = vw
	cc = f
	bx = E
	by = aU
	bz = j
	bA = G
	bB = v
	bC = g
	bD = d
	bE = aI
	bF = w
	bG = aH
	bH = a5
	bI = aF
	bJ = aV
	bK = aG
	bL = aW
	bM = aQ
	bN = aK
	bO = x
	bP = y
	bQ = a6
	bR = aR
	bS = aL
	goto u
a8:
	id = m.Env.PyObject_Size(m, G)
	a = m.M
	if id != -1 {
		goto lm
	}
	vh = 0
	n = vh
	o = vh
	p = 594
	q = E
	r = j
	s = G
	t = v
	u = g
	goto a
kW:
	Im = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[254])))
	Io = m.G5
	if In == Io {
		goto a7
	}
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[255])))
	Ir = m.G5
	if Iq == Ir {
		goto a8
	}
	goto ll
a6:
	uN = 590
	cP = Fn4976(m, G, aI)
	a = m.M
	if cP == 0 {
		fe = h8
		ff = uN
		fg = E
		fh = j
		fi = G
		fj = v
		fk = g
		goto aV
	}
	uO = Fn4976(m, cP, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = uO
	if uO != 0 {
		goto ln
	}
	uP = 0
	L = i
	z = cP
	A = c
	B = h8
	C = uP
	N = uN
	O = f
	P = E
	Q = aU
	R = j
	S = G
	T = v
	U = g
	V = d
	W = aI
	D = uP
	X = w
	Y = aH
	Z = a5
	aa = aF
	ab = aV
	ac = aG
	ad = aW
	ae = aQ
	af = aK
	ag = x
	ah = y
	ai = a6
	aj = aR
	ak = aL
	goto b
kX:
	uL = 0
	Ik = m.Env.PyObject_RichCompare(m, d, uF, int32(2))
	a = m.M
	uM = Fn4966(m, Ik)
	a = m.M
	if uL <= uM {
		goto lo
	}
	n = 0
	o = uL
	p = 589
	q = E
	r = j
	s = G
	t = v
	u = g
	goto a
kZ:
	if h9 == 0 {
		goto lp
	}
	if dY&64 != 0 {
		goto lq
	}
	uJ = 28
lr:
	uK = d + uJ
ls:
	Ij = *(*int32)(unsafe.Add(a, uint32(uK)))
	dZ = Ij
	goto P
k0:
	Ig = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Ih = int32(*(*uint16)(unsafe.Add(a, uint32(Ig))))
	dZ = Ih
	goto P
kY:
	if h9 == 0 {
		goto lt
	}
	if dY&64 != 0 {
		goto lu
	}
	uI = 28
lv:
	Id = int32(*(*uint8)(unsafe.Add(a, uint32(d+uI))))
	dZ = Id
	goto P
k1:
	uH = 20
	goto k2
lt:
	Ie = *(*int32)(unsafe.Add(a, uint32(d)+28))
	If = int32(*(*uint8)(unsafe.Add(a, uint32(Ie))))
	dZ = If
	goto P
lu:
	uI = 20
	goto lv
lp:
	Ii = *(*int32)(unsafe.Add(a, uint32(d)+28))
	uK = Ii
	goto ls
lq:
	uJ = 20
	goto lr
lo:
	if uM == 0 {
		goto dD
	}
	goto a6
ln:
	uQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < uQ {
		goto dG
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = uR
	if uR != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dG:
	Il = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	bw = i
	eb = c
	ec = Il
	cc = f
	bx = E
	by = aU
	bz = j
	bA = G
	bB = v
	bC = g
	bD = d
	bE = aI
	bF = w
	bG = aH
	bH = a5
	bI = aF
	bJ = aV
	bK = aG
	bL = aW
	bM = aQ
	bN = aK
	bO = x
	bP = y
	bQ = a6
	bR = aR
	bS = aL
	goto u
k3:
	uZ = 0
	IE = m.Env.PyObject_RichCompare(m, d, uS, int32(2))
	a = m.M
	u0 = Fn4966(m, IE)
	a = m.M
	if uZ <= u0 {
		u1 = u0
		goto lb
	}
	n = 0
	o = uZ
	p = 591
	q = E
	r = j
	s = G
	t = v
	u = g
	goto a
k6:
	if ia == 0 {
		goto lw
	}
	if d0&64 != 0 {
		goto lx
	}
	uW = 28
ly:
	uX = d + uW
lz:
	ID = *(*int32)(unsafe.Add(a, uint32(uX)))
	d1 = ID
	goto Q
k7:
	IA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	IB = int32(*(*uint16)(unsafe.Add(a, uint32(IA))))
	d1 = IB
	goto Q
k5:
	if ia == 0 {
		goto lA
	}
	if d0&64 != 0 {
		goto lB
	}
	uV = 28
lC:
	Ix = int32(*(*uint8)(unsafe.Add(a, uint32(d+uV))))
	d1 = Ix
	goto Q
k8:
	uU = 20
	goto k9
lA:
	Iy = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Iz = int32(*(*uint8)(unsafe.Add(a, uint32(Iy))))
	d1 = Iz
	goto Q
lB:
	uV = 20
	goto lC
lw:
	IC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	uX = IC
	goto lz
lx:
	uW = 20
	goto ly
lc:
	u9 = 0
	IR = m.Env.PyObject_RichCompare(m, d, u2, int32(2))
	a = m.M
	va = Fn4966(m, IR)
	a = m.M
	if u9 <= va {
		vb = va
		goto lk
	}
	n = 0
	o = u9
	p = 593
	q = E
	r = j
	s = G
	t = v
	u = g
	goto a
lf:
	if ib == 0 {
		goto lD
	}
	if d2&64 != 0 {
		goto lE
	}
	u6 = 28
lF:
	u7 = d + u6
lG:
	IQ = *(*int32)(unsafe.Add(a, uint32(u7)))
	d3 = IQ
	goto R
lg:
	IN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	IO = int32(*(*uint16)(unsafe.Add(a, uint32(IN))))
	d3 = IO
	goto R
le:
	if ib == 0 {
		goto lH
	}
	if d2&64 != 0 {
		goto lI
	}
	u5 = 28
lJ:
	IK = int32(*(*uint8)(unsafe.Add(a, uint32(d+u5))))
	d3 = IK
	goto R
lh:
	u4 = 20
	goto li
lH:
	IL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	IM = int32(*(*uint8)(unsafe.Add(a, uint32(IL))))
	d3 = IM
	goto R
lI:
	u5 = 20
	goto lJ
lD:
	IP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	u7 = IP
	goto lG
lE:
	u6 = 20
	goto lF
lm:
	d4 = 595
	bt = 0
	vi = base.I32_div_s(id, int32(2))
	vj = 1
	vk = vi - base.B2i32(id < vi<<(uint(vj)%32))
	cR = Fn5023(m, G, bt, vk, bt, bt, bt, vj)
	a = m.M
	if cR == bt {
		cS = bt
		cT = d4
		goto l
	}
	vl = Fn4976(m, cR, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = vl
	if vl == 0 {
		n = cR
		o = bt
		p = d4
		q = E
		r = j
		s = G
		t = v
		u = g
		goto a
	}
	vm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < vm {
		goto dH
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = vn
	if vn != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dH:
	IT = *(*int32)(unsafe.Add(a, uint32(c)+164))
	cb = Fn4976(m, IT, E)
	a = m.M
	if cb == 0 {
		cS = bt
		cT = d4
		goto l
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)+164))
	vo = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < vo {
		goto dI
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = vp
	if vp != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
dI:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bu
	ig = Fn5023(m, G, vk, bu, bu, bu, 1, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ig
	if ig == bu {
		n = cb
		o = bu
		p = d4
		q = E
		r = j
		s = G
		t = v
		u = g
		goto a
	}
	ih = Fn4976(m, cb, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ih
	if ih == 0 {
		n = cb
		o = bu
		p = d4
		q = E
		r = j
		s = G
		t = v
		u = g
		goto a
	}
	vq = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < vq {
		goto dJ
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = vr
	if vr != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
dJ:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+164))
	vs = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < vs {
		goto dK
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = vt
	if vt != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
dK:
	vu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = vu
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = vu
	bw = i
	eb = c
	ec = ih
	cc = f
	bx = E
	by = aU
	bz = j
	bA = G
	bB = v
	bC = g
	bD = d
	bE = aI
	bF = w
	bG = aH
	bH = a5
	bI = aF
	bJ = aV
	bK = aG
	bL = aW
	bM = aQ
	bN = aK
	bO = x
	bP = y
	bQ = a6
	bR = aR
	bS = aL
	goto u
}
